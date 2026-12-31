package p114

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p113"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, ba, b, ai, bb, aj, bc, bd, be, bf, bg, bh, bi, G, bj, c i
	var bk, bl, bm, H, bn, ak, bo, bp, al, am, K, an, ao, ap, n, aq i
	var ar, L, as, bq, at, au, br, bs, bt, av, bu, bv, N, bw, f, O i
	var bx, o, by, aw, bz, ax, bA, bB, ay, az, g, aA, bC, bD, P, bE i
	var aB, q, h, Q, bF, r, bG, aC, bH, aD, bI, bJ, aE, aF, s, bK i
	var bL, R, bM, aG, t, aH, bN, bO, aI, bP, bQ, bR, S, bS, bT, bU i
	var bV, bW, T, bX, bY, bZ, b0, U, b1, aJ, b2, b3, aK, V, w, aL i
	var aM, aN, W, b4, b5, x, aO, X, b6, b7, aP, b8, aQ, b9, ca, cb i
	var cc, aR, cd, ce, cf, cg, ch, ci, y, cj, ck, cl, cm, cn, Y, co i
	var cp, aS, cq, cr, cs, Z, ct, cu, aT, cv, cw, aa, cx, cy, aU, cz i
	var cA, cB, cC, cD, cE, cF, ab, aV, aW, cG, aX, cH, z, cI, cJ, cK i
	var ac, cL, cM, cN, cO, aY, cP, aZ, cQ, a0, ad, cR, cS, cT, a1, cU i
	var cV, cW, a2, cX, cY, ae, cZ, c0, af, ag, c1, c2, c3, a3, c4, c5 i
	var A, c6, k, c7, C, a4, c8, c9, a5, da, db, D, E, F, a6, dc i
	var dd, a7, l, d, e, de, df, dg, a8 i
	var dh, a9 j
	ah = 0
	ba = m.G0
	b = ba - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2324, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 52, 4)))
	if aj == ah {
		goto p
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	m.T0[aj].(func(*base.Module, i, i))(m, bc, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
p:
	be = i(*B(p.Add(a, v(u(l0))+2252)))
	switch be {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	Fn2571(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2573(m, 523954, 3712, 378417)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	G = 0
	Fn863(m, l0, 43, 247, G, G)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	l = G
c:
	d = 0
	e = l
b:
	de = *I(p.Add(a, v(u(b))+28))
	Fn5659(m, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn4942(m, e)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	a8 = d
s:
	m.G0 = b + 48
	return a8
a:
	return 0
q:
	c = Fn4780(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if c != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn2573(m, 523954, 3717, 378417)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	H = 0
	Fn863(m, l0, 80, 524303, H, H)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	l = H
	goto c
r:
	bf = Fn1003(m, l0, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	a8 = bf
	goto s
t:
	ak = *I(p.Add(a, v(u(l0))+12))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 116, 4)))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 40, 1))))
	if bp&8 != 0 {
		goto d
	}
	al = *I(p.Add(a, u(ak)))
	if al < 772 {
		goto d
	}
	if al == 65536 {
		goto d
	}
	am = b + 8
	K = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if an == K {
		L = K
		goto j
	}
	ao = an + -1
	ap = *I(p.Add(a, u(l1)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if u(ao) < u(n) {
		L = K
		goto j
	}
	*I(p.Add(a, v(u(l1))+4)) = ao - n
	aq = 1
	ar = ap + aq
	*I(p.Add(a, u(l1))) = ar + n
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = n
	*I(p.Add(a, u(am))) = ar
	L = aq
j:
	if L == 0 {
		goto f
	}
	as = *I(p.Add(a, v(u(l0))+2292))
	if as != 0 {
		goto u
	}
	bq = *I(p.Add(a, v(u(b))+12))
	if bq != 0 {
		goto f
	}
d:
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = dh
	f = b + 32
	O = b + 44
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(bx) < 3 {
		ay = 0
		goto v
	}
	o = *I(p.Add(a, u(f)))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aw = by << 16
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = aw
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	ax = bz<<8 | aw
	*I(p.Add(a, u(O))) = ax
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	*I(p.Add(a, u(O))) = ax | bA
	*I(p.Add(a, u(f))) = o + 3
	bB = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(f))+4)) = bB + -3
	ay = 1
v:
	if ay == 0 {
		goto g
	}
	az = *I(p.Add(a, v(u(b))+36))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if u(az) < u(g) {
		goto g
	}
	*I(p.Add(a, v(u(b))+20)) = g
	*I(p.Add(a, v(u(b))+36)) = az - g
	aA = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(b))+32)) = aA + g
	a9 = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, u(l1))) = a9
	*I(p.Add(a, v(u(b))+16)) = aA
	if 4294967295 < v(a9) {
		goto g
	}
	aB = g
	q = 0
w:
	if aB == 0 {
		goto x
	}
	h = b + 16
	Q = b + 44
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if u(bF) < 3 {
		aE = 0
		goto y
	}
	r = *I(p.Add(a, u(h)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	aC = bG << 16
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = aC
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	aD = bH<<8 | aC
	*I(p.Add(a, u(Q))) = aD
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	*I(p.Add(a, u(Q))) = aD | bI
	*I(p.Add(a, u(h))) = r + 3
	bJ = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, v(u(h))+4)) = bJ + -3
	aE = 1
y:
	if aE == 0 {
		goto z
	}
	aF = *I(p.Add(a, v(u(b))+20))
	s = *I(p.Add(a, v(u(b))+44))
	if u(s) <= u(aF) {
		goto A
	}
z:
	Fn2571(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn2573(m, 523954, 3740, 378417)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	R = 0
	Fn863(m, l0, 50, 135, R, R)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d = R
	e = c
	goto b
f:
	Fn2571(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn2573(m, 523954, 3727, 378417)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	N = 0
	Fn863(m, l0, 50, 282, N, N)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	d = N
	e = c
	goto b
u:
	at = b + 8
	au = *I(p.Add(a, v(u(l0))+2296))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if br != au {
		av = 0
		goto B
	}
	bs = *I(p.Add(a, u(at)))
	bt = Fn3549(m, bs, as, au)
	a = m.M
	av = base.B2i32(bt == 0)
B:
	if av != 0 {
		goto d
	}
	goto f
g:
	Fn2571(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn2573(m, 523954, 3733, 378417)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 50, 159, P, P)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d = P
	e = c
	goto b
x:
	if c != 0 {
		goto C
	}
	aS = -1
D:
	if 0 < aS {
		goto E
	}
	cq = *I(p.Add(a, v(u(l0))+36))
	if cq != 768 {
		goto F
	}
	Fn2571(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn2573(m, 523954, 3791, 378417)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Z = 0
	Fn863(m, l0, 40, 176, Z, Z)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	d = Z
	e = c
	goto b
G:
	Fn2571(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn2573(m, 523954, 3781, 378417)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Y = 0
	Fn863(m, l0, 80, 524303, Y, Y)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	d = Y
	e = c
	goto b
A:
	aG = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+24)) = aG
	t = aF - s
	*I(p.Add(a, v(u(b))+20)) = t
	aH = aG + s
	*I(p.Add(a, v(u(b))+16)) = aH
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 560, 4)))
	aI = Fn5661(m, bN, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = aI
	if aI != 0 {
		goto H
	}
	Fn2571(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn2573(m, 523954, 3747, 378417)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	S = 0
	Fn863(m, l0, 50, 524299, S, S)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = S
	e = c
	goto b
H:
	bT = Fn5656(m, b+28, b+24, s)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto I
	}
	Fn2571(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn2573(m, 523954, 3751, 378417)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	T = 0
	Fn863(m, l0, 50, 524301, T, T)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = T
	e = c
	goto b
I:
	bY = *I(p.Add(a, v(u(b))+24))
	if bY == aH {
		goto J
	}
	Fn2571(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn2573(m, 523954, 3756, 378417)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	U = 0
	Fn863(m, l0, 50, 135, U, U)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = U
	e = c
	goto b
J:
	aJ = *I(p.Add(a, v(u(l0))+12))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 116, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 40, 1))))
	if b3&8 != 0 {
		y = t
		goto e
	}
	aK = *I(p.Add(a, u(aJ)))
	if aK < 772 {
		y = t
		goto e
	}
	if aK == 65536 {
		y = t
		goto e
	}
	V = 0
	*I(p.Add(a, v(u(b))+4)) = V
	w = b + 16
	aL = b + 32
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if u(aM) < 2 {
		X = V
		goto k
	}
	aN = aM + -2
	W = *I(p.Add(a, u(w)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))))
	x = b4<<8 | b5
	if u(aN) < u(x) {
		X = V
		goto k
	}
	*I(p.Add(a, v(u(w))+4)) = aN - x
	aO = W + 2
	*I(p.Add(a, u(w))) = aO + x
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4))) = x
	*I(p.Add(a, u(aL))) = aO
	X = 1
k:
	if X != 0 {
		goto K
	}
	Fn2571(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn2573(m, 523954, 3765, 378417)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aP = 0
	Fn863(m, l0, 50, 271, aP, aP)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	l = c
	goto c
e:
	cj = *I(p.Add(a, v(u(b))+28))
	ck = Fn4792(m, c, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto G
	}
	*I(p.Add(a, v(u(b))+28)) = 0
	aB = y
	q = q + 1
	goto w
K:
	aQ = 0
	b9 = Fn715(m, l0, b+32, 4096, b+4, aQ, base.B2i32(q == aQ))
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto L
	}
	cb = *I(p.Add(a, v(u(b))+4))
	cc = *I(p.Add(a, v(u(b))+28))
	aR = *I(p.Add(a, v(u(b))+20))
	cd = Fn717(m, l0, 4096, cb, cc, q, base.B2i32(aR == 0))
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto M
	}
L:
	cf = *I(p.Add(a, v(u(b))+4))
	Fn3734(m, cf, 523954, 3774)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	l = c
	goto c
M:
	ch = *I(p.Add(a, v(u(b))+4))
	Fn3734(m, ch, 523954, 3777)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	y = aR
	goto e
h:
	aZ = *I(p.Add(a, v(u(l0))+1880))
	cQ = *I(p.Add(a, v(u(l0))+2284))
	if cQ != 4 {
		a2 = aZ
		goto l
	}
	a0 = 0
	ad = Fn457(m, aZ, a0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if ad != 0 {
		goto N
	}
	Fn2571(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn2573(m, 523954, 3831, 378417)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a1 = 0
	Fn863(m, l0, 80, 524308, a1, a1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	d = a0
	e = c
	goto b
E:
	cB = Fn196(m, l0, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if 0 < cB {
		goto O
	}
	Fn2571(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn2573(m, 523954, 3810, 378417)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *I(p.Add(a, v(u(l0))+1968))
	ab = 9374796
P:
	aV = ab + 8
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ab+4)), 0, 4)))
	if aW == 0 {
		goto Q
	}
	if aW != cF {
		ab = aV
		goto P
	}
Q:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aX = 0
	Fn863(m, l0, cG, 134, aX, aX)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d = 0
	e = c
	goto b
C:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aS = cp
	goto D
F:
	cu = *I(p.Add(a, v(u(l0))+1936))
	aT = 3
	if cu&aT != aT {
		goto R
	}
	Fn2571(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn2573(m, 523954, 3797, 378417)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aa = 0
	Fn863(m, l0, 116, 199, aa, aa)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d = aa
	e = c
	goto b
R:
	cy = *I(p.Add(a, v(u(l0))+288))
	if cy == 0 {
		goto h
	}
	aU = 0
	cz = Fn139(m, l0, aU)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		d = aU
		e = c
		goto b
	}
	goto h
O:
	z = 0
	if c == z {
		ac = z
		goto m
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if cI <= z {
		ac = 0
		goto m
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+0)), 0, 4)))
	ac = cK
m:
	cL = Fn5349(m, ac)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn2573(m, 523954, 3816, 378417)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aY = 0
	Fn863(m, l0, 40, 247, aY, aY)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	d = z
	e = c
	goto b
l:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 664, 4)))
	Fn5659(m, cX)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ae = 0
	if c == ae {
		af = ae
		goto n
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if cZ == 0 {
		af = ae
		goto n
	}
	c0 = Fn4787(m, c, 0)
	a = m.M
	af = c0
n:
	ag = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 664, 4))) = af
	c1 = *I(p.Add(a, v(u(l0))+1968))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 672, 4))) = c1
	c2 = *I(p.Add(a, v(u(ag))+668))
	Fn4942(m, c2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 668, 4))) = c
	c4 = *I(p.Add(a, v(u(a3))+660))
	Fn3229(m, c4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	A = 0
	c6 = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(c6)), 660, 4))) = A
	k = *I(p.Add(a, v(u(l0))+12))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 40, 4)))
	if C&8 != 0 {
		D = k
		E = C
		goto i
	}
	a4 = *I(p.Add(a, u(k)))
	if a4 < 772 {
		D = k
		E = C
		goto i
	}
	if a4 == 65536 {
		D = k
		E = C
		goto i
	}
	c8 = Fn139(m, l0, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		goto o
	}
	a5 = *I(p.Add(a, v(u(l0))+12))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 116, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 40, 4)))
	D = a5
	E = db
i:
	F = 3
	if E&8 != 0 {
		d = F
		e = A
		goto b
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if a6 < 772 {
		d = F
		e = A
		goto b
	}
	if a6 == 65536 {
		d = F
		e = A
		goto b
	}
	dc = Fn359(m, l0, l0+1772, 64, l0+1836)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 0 {
		goto o
	}
	a7 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3724, 4))) = a7
	d = F
	e = a7
	goto b
N:
	cV = *I(p.Add(a, v(u(l0))+1880))
	Fn456(m, cV)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+1880)) = ad
	a2 = ad
	goto l
o:
	l = 0
	goto c
}
func Fn8301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aj, c, ak, w, al, am, an, x, ao, y, d, ap, aq, ar, as, at i
	var au, av, aw, o, ax, ay, az, z, aA, aB, aC, aD, q, aE, aF, aG i
	var A, C, aH, aI, aJ, aK, g, aL, aM, aN, h, aO, r, aP, D, aQ i
	var aR, E, aS, F, aT, aU, aV, aW, aX, aY, G, aZ, H, K, a0, L i
	var N, a1, O, a2, a3, P, Q, R, a4, T, a5, a6, a7, e, a8, a9 i
	var V, W, X, ba, Y, Z, bb, aa, bc, s, bd, be, bf, bg, bh, bi i
	var bj, bk, bl, bm, bn, ab, bo, ac, bp, bq, br, ad, bs, ae, bt, bu i
	var bv, bw, bx, by, bz, l, bA, bB, bC, n, bD, t, bE, af, bF, bG i
	var f, bH, bI, ag, ah, bJ, bK, bL, bM, bN, bO, ai i
	var bP, bQ j
	_, _, _, _, _, _, _ = ak, ar, at, aO, bd, bi, bD
	aj = m.G0
	c = aj - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l1
	ak = Fn8422(m, c+16, l3+28)
	a = m.M
	w = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 17640416
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if al == -1 {
		goto m
	}
	*I(p.Add(a, u(c))) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c
	Fn7918(m, 17640416, c+28, 3642)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
m:
	an = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	x = an + -1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = *I(p.Add(a, v(u(w))+8))
	if u((ao-y)>>2) <= u(x) {
		goto n
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y+x<<2)), 0, 4)))
	if d != 0 {
		goto o
	}
n:
	Fn8163(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	at = Fn8423(m, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	switch l6 + -37 {
	case 0:
		goto p
	default:
	case 28, 60:
		goto q
	case 29, 61, 67:
		goto r
	case 31:
		goto s
	case 33:
		goto t
	case 35:
		goto u
	case 36:
		goto v
	case 40:
		goto w
	case 45:
		goto x
	case 46:
		goto y
	case 47:
		goto z
	case 51:
		goto A
	case 52:
		goto B
	case 62:
		goto C
	case 63, 64:
		goto D
	case 69:
		goto E
	case 72:
		goto F
	case 73, 79:
		goto G
	case 75:
		goto H
	case 77:
		goto I
	case 82:
		goto J
	case 83:
		goto K
	case 84:
		goto L
	}
	bN = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = bN | 4
a:
	bO = *I(p.Add(a, v(u(c))+20))
	ai = bO
M:
	m.G0 = c + 32
	return ai
c:
	aq = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn8423(m, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
b:
	return 0
p:
	Fn8303(m, l0, c+20, l2, l4, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto a
B:
	bJ = Fn8300(m, c+20, l2, l4, d, 4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	bL = i(*B(p.Add(a, u(l4))))
	if bL&4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))) = bJ + -1900
	goto a
L:
	f = Fn8300(m, c+20, l2, l4, d, 4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = i(*B(p.Add(a, u(l4))))
	if bI&4 != 0 {
		goto a
	}
	if u(f) < 100 {
		goto N
	}
	ag = f
O:
	if f < 69 {
		goto P
	}
	ah = ag
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))) = ah + -1900
	goto a
A:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 24, 4)))
	l = m.T0[bz].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	bB = *I(p.Add(a, v(u(c))+20))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	bD = base.B2i32(n < 0)
	if n < 0 {
		goto R
	}
	t = l
S:
	bE = *I(p.Add(a, v(u(l))+4))
	if n < 0 {
		goto T
	}
	af = n
U:
	bF = Fn8293(m, l0, bB, l2, l3, l4, l5, t, t+af)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = bF
	goto a
K:
	bt = *I(p.Add(a, v(u(c))+20))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 20, 4)))
	bw = m.T0[bv].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, bt, l2, l3, l4, l5)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	ai = bw
	goto M
J:
	ad = Fn8300(m, c+20, l2, l4, d, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	ae = *I(p.Add(a, u(l4)))
	if 6 < ad {
		goto d
	}
	if ae&4 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 4))) = ad
	goto a
z:
	*J(p.Add(a, u(c))) = 5991258982297782309
	bp = *I(p.Add(a, v(u(c))+20))
	bq = Fn8293(m, l0, bp, l2, l3, l4, l5, c, c+8)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = bq
	goto a
y:
	ab = Fn8300(m, c+20, l2, l4, d, 2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	ac = *I(p.Add(a, u(l4)))
	if 60 < ab {
		goto e
	}
	if ac&4 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = ab
	goto a
x:
	bi = 0
	bj = i(*B(p.Add(a, base.MemoryEA(m, 0, 9688064, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(bj)
	bk = *I(p.Add(a, k[0]))
	*I(p.Add(a, u(c))) = bk
	bl = *I(p.Add(a, v(u(c))+20))
	bm = Fn8293(m, l0, bl, l2, l3, l4, l5, c, c+5)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = bm
	goto a
I:
	bd = 0
	be = *I(p.Add(a, base.MemoryEA(m, 0, 9688056, 4)))
	*I(p.Add(a, v(u(c))+7)) = be
	bQ = *J(p.Add(a, k[1]))
	*J(p.Add(a, u(c))) = bQ
	bf = *I(p.Add(a, v(u(c))+20))
	bg = Fn8293(m, l0, bf, l2, l3, l4, l5, c, c+11)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = bg
	goto a
H:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	e = m.T0[a7].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if V < 0 {
		goto V
	}
	W = V
W:
	X = 0
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if Y < X {
		goto X
	}
	Z = Y
Y:
	if W != X-Z {
		goto Z
	}
	bb = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = bb | 4
	goto a
G:
	Fn8302(m, l0, c+20, l2, l4, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	goto a
w:
	R = Fn8300(m, c+20, l2, l4, d, 2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	T = *I(p.Add(a, u(l4)))
	if 59 < R {
		goto f
	}
	if T&4 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4))) = R
	goto a
F:
	a2 = Fn8300(m, c+20, l2, l4, d, 2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	P = *I(p.Add(a, u(l4)))
	Q = a2 + -1
	if 11 < u(Q) {
		goto g
	}
	if P&4 != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4))) = Q
	goto a
E:
	N = Fn8300(m, c+20, l2, l4, d, 3)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	O = *I(p.Add(a, u(l4)))
	if 365 < N {
		goto h
	}
	if O&4 != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 28, 4))) = N
	goto a
v:
	K = Fn8300(m, c+20, l2, l4, d, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	L = *I(p.Add(a, u(l4)))
	if 11 < u(K+-1) {
		goto i
	}
	if L&4 != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4))) = K
	goto a
u:
	G = Fn8300(m, c+20, l2, l4, d, 2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	H = *I(p.Add(a, u(l4)))
	if 23 < G {
		goto j
	}
	if H&4 != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4))) = G
	goto a
t:
	*J(p.Add(a, u(c))) = 7216223924729501989
	aW = *I(p.Add(a, v(u(c))+20))
	aX = Fn8293(m, l0, aW, l2, l3, l4, l5, c, c+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = aX
	goto a
s:
	*J(p.Add(a, u(c))) = 8729435559894674725
	aT = *I(p.Add(a, v(u(c))+20))
	aU = Fn8293(m, l0, aT, l2, l3, l4, l5, c, c+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = aU
	goto a
D:
	E = Fn8300(m, c+20, l2, l4, d, 2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	F = *I(p.Add(a, u(l4)))
	if 30 < u(E+-1) {
		goto k
	}
	if F&4 != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4))) = E
	goto a
C:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	g = m.T0[aK].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *I(p.Add(a, v(u(c))+20))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	aO = base.B2i32(h < 0)
	if h < 0 {
		goto aa
	}
	r = g
ab:
	aP = *I(p.Add(a, v(u(g))+4))
	if h < 0 {
		goto ac
	}
	D = h
ad:
	aQ = Fn8293(m, l0, aM, l2, l3, l4, l5, r, r+D)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+20)) = aQ
	goto a
r:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	q = m.T0[aD].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = Fn8198(m, c+20, l2, q, q+288, d, l4, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	A = aF - q
	if 287 < A {
		goto a
	}
	C = 12
	aH = base.I32_div_s(A, C)
	aI = base.I32_rem_s(aH, C)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4))) = aI
	goto a
q:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	o = m.T0[aw].(func(*base.Module, i) i)(m, l0+8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = Fn8198(m, c+20, l2, o, o+168, d, l4, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	z = ay - o
	if 167 < z {
		goto a
	}
	aA = base.I32_div_s(z, i(12))
	aB = base.I32_rem_s(aA, i(7))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 4))) = aB
	goto a
aa:
	r = aN
	goto ab
ac:
	D = aP
	goto ad
k:
	*I(p.Add(a, u(l4))) = F | 4
	goto a
j:
	*I(p.Add(a, u(l4))) = H | 4
	goto a
i:
	*I(p.Add(a, u(l4))) = L | 4
	goto a
h:
	*I(p.Add(a, u(l4))) = O | 4
	goto a
g:
	*I(p.Add(a, u(l4))) = P | 4
	goto a
f:
	*I(p.Add(a, u(l4))) = T | 4
	goto a
Z:
	aa = Fn8198(m, c+20, l2, e, e+24, d, l4, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if aa != e {
		goto l
	}
	if s != 12 {
		goto l
	}
	*I(p.Add(a, v(u(l5))+8)) = 0
	goto a
V:
	W = a9
	goto W
X:
	Z = ba
	goto Y
l:
	if aa-e != 12 {
		goto a
	}
	if 11 < s {
		goto a
	}
	*I(p.Add(a, v(u(l5))+8)) = s + 12
	goto a
e:
	*I(p.Add(a, u(l4))) = ac | 4
	goto a
d:
	*I(p.Add(a, u(l4))) = ae | 4
	goto a
R:
	t = bC
	goto S
T:
	af = bE
	goto U
N:
	ag = f + 1900
	goto O
P:
	ah = f + 2000
	goto Q
}
func Fn13018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, N, O, bL, bM, aq, q, P, bN, ar, bO, as, r, at, au, y i
	var f, z, Q, av, bP, A, bQ, R, aw, bR, ax, S, ay, bS, az, bT i
	var aA, aB, aC, bU, d, e, T, aD, V, aE, aF, aG, bV, aH, W, aI i
	var aJ, aK, aL, bW, aM, s, c, g, h, aN, aO, bX, aP, aQ, bY, t i
	var w, x, bZ, b0, aR, b1, aS, aT, X, aU, aV, C, aW, D, Y, aX i
	var b2, aY, aZ, Z, aa, a0, E, ab, b3, b4, a1, a2, a3, a4, a5, a6 i
	var a7, ac, a8, a9, ba, b5, bb, ad, bc, F, b6, bd, be, ae, bf, bg i
	var bh, b7, bi, af, bj, G, b8, bk, bl, ag, bm, bn, bo, b9, bp, ah i
	var bq, H, ca, br, cb, cc, cd, bs, bt, bu, ai, bv, aj, ce, bw, ak i
	var bx, by, cf, cg, ch, ci, cj, bz, ck, cl, cm, bA, bB, bC, bD, cn i
	var co, cp, al, bE, am, l, cq, cr, cs, an, ct, cu, cv, cw, cx, cy i
	var cz, K, ao, bF, n, bG, o, cA, cB, cC, cD, cE, cF, cG, cH, cI i
	var bH, cJ, cK, cL, ap, cM, cN, cO, bI i
	var cP, bJ, cQ, bK j
	L = 0
	if l3 == L {
		q = L
		goto e
	}
	N = L
	O = l2
l:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 98, 1))))
	if bM != 6 {
		q = N
		goto e
	}
	aq = N + 1
	if l3 != aq {
		N = aq
		O = O + 4
		goto l
	}
m:
	aK = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = aK
	*I(p.Add(a, v(u(l0))+44)) = 15060140
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(aK)
	aL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(aL)
	*I(p.Add(a, v(u(l0))+80)) = 0
	bW = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bW&4096 != 0 {
		goto n
	}
	aM = 3
o:
	*I(p.Add(a, v(u(l0))+52)) = aM
	return 0
f:
	return bI
a:
	bI = 0
	goto f
p:
	cJ = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(cJ)
	cK = *I(p.Add(a, v(u(l0))+44))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 88, 4)))
	ap = cL * n
	*I(p.Add(a, v(u(l0))+80)) = ap
	if 65535 < u(ap) {
		goto q
	}
	cM = 15
	*B(p.Add(a, v(u(l0))+98)) = b(cM)
	goto a
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(c)
	goto a
g:
	bB = 1
	bC = 0
	bD = l0 + 44
	cn = Fn13022(m, bD, l1, l2, l3, 11, bB, bC)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto c
	}
	if cn != 0 {
		bI = bB
		goto f
	}
	if l3 == 0 {
		n = bC
		goto s
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	al = l2
	bE = l3
	am = 0
t:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if cp != 15060140 {
		goto u
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 4)))
	K = cq
h:
	if u(K) < u(am) {
		goto v
	}
	ao = K
w:
	bF = bE + -1
	if bF != 0 {
		al = al + 4
		bE = bF
		am = ao
		goto t
	}
	n = ao
s:
	if 255 < u(n) {
		goto x
	}
	bG = c
y:
	if c == 254 {
		goto z
	}
	o = c
A:
	switch o + -247 {
	case 0, 1:
		goto B
	case 2, 3, 4, 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	default:
	}
	if o == 15 {
		goto p
	}
D:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(o)
	goto a
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 2
	*I(p.Add(a, v(u(l0))+44)) = 16044356
	ck = 245
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(ck)
	cl = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(cl)
	*I(p.Add(a, v(u(l0))+80)) = -1
	cm = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if cm&4096 != 0 {
		goto G
	}
	bA = 3
H:
	*I(p.Add(a, v(u(l0))+52)) = bA
	goto a
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 2
	*I(p.Add(a, v(u(l0))+44)) = 15060140
	ch = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(ch)
	ci = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ci)
	*I(p.Add(a, v(u(l0))+80)) = 16777216
	cj = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if cj&4096 != 0 {
		goto J
	}
	bz = 3
K:
	*I(p.Add(a, v(u(l0))+52)) = bz
	goto a
L:
	bu = 0
	if l3 == bu {
		by = bu
		goto M
	}
	ai = l2
	bv = l3
	aj = 0
N:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 80, 4)))
	if u(bw) < u(aj) {
		goto O
	}
	ak = bw
P:
	bx = bv + -1
	if bx != 0 {
		ai = ai + 4
		bv = bx
		aj = ak
		goto N
	}
	by = ak
M:
	cf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(cf)
	*I(p.Add(a, v(u(l0))+80)) = by
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	cg = 16
	*B(p.Add(a, v(u(l0))+98)) = b(cg)
	return 0
Q:
	cb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(cb)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	cc = 13
	*B(p.Add(a, v(u(l0))+98)) = b(cc)
	cd = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(cd)
	bs = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
	if 1073741823 < u(bs) {
		goto R
	}
	bt = bs << 2
S:
	*I(p.Add(a, v(u(l0))+80)) = bt
	return 0
T:
	bl = 0
	if l3 == bl {
		H = bl
		goto U
	}
	ag = l2
	bm = l3
	bn = 0
V:
	bo = bn & 255
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 104, 1))))
	if u(bp) < u(bo) {
		goto W
	}
	ah = bp
X:
	bq = bm + -1
	if bq != 0 {
		ag = ag + 4
		bm = bq
		bn = ah
		goto V
	}
	H = ah
U:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(H)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	ca = 7
	*B(p.Add(a, v(u(l0))+98)) = b(ca)
	br = 0
	*I(p.Add(a, v(u(l0))+80)) = H + base.B2i32(H != br) + 19
	return br
Y:
	be = 0
	if l3 == be {
		G = be
		goto Z
	}
	ae = l2
	bf = l3
	bg = 0
aa:
	bh = bg & 255
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 104, 1))))
	if u(bi) < u(bh) {
		goto ab
	}
	af = bi
ac:
	bj = bf + -1
	if bj != 0 {
		ae = ae + 4
		bf = bj
		bg = af
		goto aa
	}
	G = af
Z:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(G)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	b8 = 12
	*B(p.Add(a, v(u(l0))+98)) = b(b8)
	bk = 0
	*I(p.Add(a, v(u(l0))+80)) = G + base.B2i32(G != bk) + 19
	return bk
ad:
	a7 = 0
	if l3 == a7 {
		F = a7
		goto ae
	}
	ac = l2
	a8 = l3
	a9 = 0
af:
	ba = a9 & 255
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 104, 1))))
	if u(bb) < u(ba) {
		goto ag
	}
	ad = bb
ah:
	bc = a8 + -1
	if bc != 0 {
		ac = ac + 4
		a8 = bc
		a9 = ad
		goto af
	}
	F = ad
ae:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	b6 = 11
	*B(p.Add(a, v(u(l0))+98)) = b(b6)
	bd = 0
	*I(p.Add(a, v(u(l0))+80)) = F + base.B2i32(F != bd) + 10
	return bd
ai:
	a5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(a5)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	a6 = 10
	*B(p.Add(a, v(u(l0))+98)) = b(a6)
	*I(p.Add(a, v(u(l0))+80)) = a6
	return a5
aj:
	if l3 != 0 {
		goto ak
	}
	aS = 0
	E = aS
	ab = aS
al:
	b3 = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(b3)
	b4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(b4)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	a1 = 4
	if c == a1 {
		goto am
	}
	a2 = 5
an:
	*B(p.Add(a, v(u(l0))+98)) = b(a2)
	if E == 31 {
		goto ao
	}
	*B(p.Add(a, v(u(l0))+104)) = b(E)
	a3 = ab + E
	if u(a3) < u(ab) {
		goto ap
	}
	a4 = a3
aq:
	*I(p.Add(a, v(u(l0))+80)) = a4
ao:
	goto a
i:
	Fn13020(m, l0, l2, l3)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	goto a
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	bZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(bZ)
	b0 = x & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(b0)
	cP = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	bJ = base.I64_extend_i32_u(w) * cP
	if base.I32_wrap_i64(j(v(bJ)>>32)) != 0 {
		goto ar
	}
	aR = base.I32_wrap_i64(bJ)
as:
	*I(p.Add(a, v(u(l0))+80)) = aR
	return 0
b:
	switch c + -1 {
	case 0, 1, 2, 7, 8:
		t = c
		w = g
		x = h
		goto d
	case 3, 4:
		goto aj
	case 5:
		goto at
	case 6, 16:
		goto T
	case 9, 13:
		goto ai
	case 10, 18:
		goto ad
	case 11, 17:
		goto Y
	case 12:
		goto Q
	case 14:
		goto g
	case 15:
		goto L
	default:
	}
	switch c + -244 {
	case 0:
		goto au
	case 1:
		goto F
	case 2:
		goto i
	case 3, 4, 5, 6, 7, 8, 10:
		goto g
	default:
		goto r
	case 11:
		goto I
	}
av:
	s = 0
	switch d + -1 {
	case 0:
		t = 2
		w = e
		x = s
		goto d
	case 1:
		goto aw
	case 2:
		goto ax
	default:
		c = d
		g = e
		h = s
		goto b
	case 7:
		goto i
	case 8:
		goto ay
	}
e:
	if q == l3 {
		goto m
	}
	P = l2 + q<<2
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ar = Fn13019(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	as = *I(p.Add(a, u(P)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 107, 1))))
	at = *I(p.Add(a, v(u(as))+80))
	if u(l3) <= u(q+1) {
		c = ar
		g = at
		h = r
		goto b
	}
	au = q ^ -1 + l3
	y = P + 4
	f = ar
	z = at
	Q = 0
az:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 98, 1))))
	if bP == 6 {
		d = f
		e = z
		T = Q
		goto aA
	}
	A = Fn13019(m, av)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	R = f + -14
	if 5 < u(R) {
		goto aB
	}
	if i(base.Ui32(i(57))>>(uint(R&255)%32))&1 != 0 {
		goto aC
	}
aB:
	if f < 17 {
		goto aD
	}
	aw = f + -226
aE:
	ax = aw
aF:
	S = A + -14
	if 5 < u(S) {
		goto aG
	}
	if i(base.Ui32(i(57))>>(uint(S&255)%32))&1 != 0 {
		goto aH
	}
aG:
	if A < 17 {
		goto aI
	}
	ay = A + -226
aJ:
	az = ay
aK:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ax*120+az<<2+i(k[2]))), 0, 4)))
	aA = *I(p.Add(a, u(y)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 80, 4)))
	if u(aB) < u(z) {
		goto aL
	}
	aC = aB
aM:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 107, 1))))
	d = bT
	e = aC
	T = Q | base.B2i32(r&255 != bU)
aA:
	aD = au + -1
	if aD != 0 {
		au = aD
		y = y + 4
		f = d
		z = e
		Q = T
		goto az
	}
	if T&1 == 0 {
		c = d
		g = e
		h = r
		goto b
	}
	if 9 < u(d) {
		c = d
		g = e
		h = r
		goto b
	}
	if i(1)<<(uint(d)%32)&782 == 0 {
		c = d
		g = e
		h = r
		goto b
	}
	V = l2
	aE = l3
	aF = 0
aN:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 107, 1))))
	if bV != 1 {
		W = 0
		goto j
	}
	aH = i(*B(p.Add(a, v(u(aG))+98)))
	if d == aH {
		W = 1
		goto j
	}
	W = base.B2i32(aH == 16)
j:
	aI = W | aF&1
	aJ = aE + -1
	if aJ != 0 {
		V = V + 4
		aE = aJ
		aF = aI
		goto aN
	}
	if aI != 0 {
		goto av
	}
	c = d
	g = e
	h = 0
	goto b
c:
	return 0
aC:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(R<<2)), 9781176, 4)))
	ax = bR
	goto aF
aD:
	aw = f
	goto aE
aH:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 9781176, 4)))
	az = bS
	goto aK
aI:
	ay = A
	goto aJ
aL:
	aC = z
	goto aM
n:
	aM = aL
	goto o
aw:
	t = 9
	w = e
	x = s
	goto d
ax:
	t = 8
	w = e
	x = s
	goto d
ay:
	t = 3
	w = e
	x = s
	goto d
au:
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(aQ)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	bY = 8
	*B(p.Add(a, v(u(l0))+98)) = b(bY)
	*I(p.Add(a, v(u(l0))+80)) = 1
	return aQ
at:
	aN = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = aN
	*I(p.Add(a, v(u(l0))+44)) = 15060140
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(aN)
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(aO)
	*I(p.Add(a, v(u(l0))+80)) = 0
	bX = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bX&4096 != 0 {
		goto aO
	}
	aP = 3
aP:
	*I(p.Add(a, v(u(l0))+52)) = aP
	return 0
aO:
	aP = aO
	goto aP
ar:
	aR = -1
	goto as
ak:
	aT = 0
	X = l2
	aU = l3
	aV = aT
	C = aT
aQ:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 104, 1))))
	if D == 31 {
		goto k
	}
	Y = aV & 255
	if Y == 31 {
		goto k
	}
	if u(D) < u(Y) {
		goto aR
	}
	aX = D
aS:
	b2 = *I(p.Add(a, v(u(aW))+80))
	aY = b2 - D
	if u(aY) < u(C) {
		goto aT
	}
	aZ = aY
aU:
	Z = aX
	aa = aZ
aV:
	a0 = aU + -1
	if a0 != 0 {
		X = X + 4
		aU = a0
		aV = Z
		C = aa
		goto aQ
	}
	E = Z
	ab = aa
	goto al
k:
	Z = 31
	aa = C
	goto aV
aR:
	aX = Y
	goto aS
aT:
	aZ = C
	goto aU
am:
	a2 = a1
	goto an
ap:
	a4 = -1
	goto aq
ag:
	ad = ba
	goto ah
ab:
	af = bh
	goto ac
W:
	ah = bo
	goto X
R:
	bt = -1
	goto S
O:
	ak = aj
	goto P
J:
	bz = 1
	goto K
G:
	bA = 1
	goto H
u:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 4)))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
	if cs == 5 {
		goto aW
	}
	an = cr
aX:
	ct = *I(p.Add(a, u(l)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 84, 4)))
	cv = m.T0[cu].(func(*base.Module, i) i)(m, l)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	if cv != 0 {
		K = an
		goto h
	}
	cx = *I(p.Add(a, v(u(l))+44))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 88, 4)))
	cz = base.I32_div_u_s(an, cy)
	K = cz
	goto h
aW:
	an = 22
	goto aX
v:
	ao = am
	goto w
B:
	cH = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(cH)
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	cI = *I(p.Add(a, v(u(l0))+44))
	cQ = j(*U(p.Add(a, base.MemoryEA(m, v(u(cI)), 88, 4))))
	bK = base.I64_extend_i32_u(n) * cQ
	if base.I32_wrap_i64(j(v(bK)>>32)) != 0 {
		goto aY
	}
	bH = base.I32_wrap_i64(bK)
aZ:
	*I(p.Add(a, v(u(l0))+80)) = bH
	goto a
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(o)
	cE = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(cE)
	cF = *I(p.Add(a, v(u(l0))+44))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 88, 4)))
	*I(p.Add(a, v(u(l0))+80)) = cG * n
	goto a
E:
	cA = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(cA)
	cB = 254
	*B(p.Add(a, v(u(l0))+98)) = b(cB)
	cC = *I(p.Add(a, v(u(l0))+44))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 88, 4)))
	*I(p.Add(a, v(u(l0))+80)) = cD * n
	goto a
x:
	bG = 15
	goto y
z:
	o = bG
	goto A
aY:
	bH = -1
	goto aZ
q:
	if !(16777215 < u(ap)) {
		cN = 250
		*B(p.Add(a, v(u(l0))+98)) = b(cN)
		goto a
	}
	cO = 251
	*B(p.Add(a, v(u(l0))+98)) = b(cO)
	goto a
}
func Fn15975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, aR, aS, aT, aU, c, aV, aW, r, aq, aX, s, ar, aY, t i
	var w, aZ, x, as, l, at, y, au, z, a0, A, C, a1, D, E, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, d, bb, bc, F, av, bd, G, aw i
	var be, H, K, bf, L, ax, n, ay, N, az, O, bg, P, Q, bh, R i
	var T, bi, bj, bk, bl, bm, bn, g, bo, h, bp, aA, bq, br, bs, bt i
	var bu, bv, bw, bx, by, e, bz, bA, U, aB, bB, V, aC, bC, W, X i
	var bD, Y, aD, o, aE, Z, aF, aa, bE, ab, ac, bF, ad, ae, bG, bH i
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, f, bT, bU, af, aG i
	var bV, ag, aH, aI, bW, ah, ai, bX, bY, aj, aJ, q, aK, ak, aL, aM i
	var aN, al, bZ, am, an, b0, aO, ao, b1, ap, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, aP i
	var cj, ck, cl, cm, cn, co, cp j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a5, bi, bl, bG, bJ, bL, b3, b6, b9, cb, cd, cf, ch
	aQ = m.G0
	b = aQ - 400
	m.G0 = b
	if l0 == 0 {
		goto j
	}
	aR = Fn15950(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn9471(m, l1, 302508)
	a = m.M
	if aT != 0 {
		goto k
	}
	aU = Fn9471(m, l2, 302524)
	a = m.M
	if aU == 0 {
		goto l
	}
k:
	c = Fn9626(m, b+96)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = 0
	aq = Fn64572(m, aW, 65536, r, r)
	a = m.M
	if aq == r {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 3
m:
	aX = *I(p.Add(a, u(c)))
	s = 0
	ar = Fn64572(m, aX, 2, s, s)
	a = m.M
	if ar == s {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 10307
n:
	aY = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, aY, 1024, t, t)
	a = m.M
	if w == t {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 15
	*I(p.Add(a, u(w))) = 441699
o:
	aZ = *I(p.Add(a, u(c)))
	x = 0
	as = Fn64572(m, aZ, 128, x, x)
	a = m.M
	if as == x {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 5877
p:
	l = 43
q:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 1))))
	if at == 47 {
		goto c
	}
	if at == 92 {
		goto c
	}
	y = -1
	au = l + y
	if au != y {
		l = au
		goto q
	}
	z = y
r:
	a0 = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, a0, 64, A, A)
	a = m.M
	if C == A {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 42 - z
	*I(p.Add(a, u(C))) = z + 510906
s:
	a1 = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, a1, 256, D, D)
	a = m.M
	if E == D {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 17
	*I(p.Add(a, u(E))) = 101031
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l3
	a2 = Fn9627(m, c, 10307, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto u
	}
	ch = Fn9629(m, c)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
d:
	aP = 1
v:
	m.G0 = b + 400
	return aP
w:
	cf = Fn9629(m, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto d
e:
	cd = Fn15981(m, b+76)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aP = aA
	goto v
x:
	cb = Fn9629(m, f)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto e
b:
	b8 = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b9 = Fn15981(m, b+76)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
a:
	return 0
y:
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bN {
		goto z
	}
	bO = *I(p.Add(a, u(h)))
	bP = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
z:
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bQ {
		goto A
	}
	bR = *I(p.Add(a, u(g)))
	bS = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
A:
	if aA == 0 {
		goto e
	}
	f = Fn9626(m, b+96)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	af = 0
	aG = Fn64572(m, bU, 65536, af, af)
	a = m.M
	if aG == af {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 3
B:
	bV = *I(p.Add(a, u(f)))
	ag = 0
	aH = Fn64572(m, bV, 2, ag, ag)
	a = m.M
	if aH == ag {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 10309
C:
	aI = 441699
	bW = *I(p.Add(a, u(f)))
	ah = 0
	ai = Fn64572(m, bW, 1024, ah, ah)
	a = m.M
	if ai == ah {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = aI
	bX = Fn9478(m, aI)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = bX
D:
	bY = *I(p.Add(a, u(f)))
	aj = 0
	aJ = Fn64572(m, bY, 128, aj, aj)
	a = m.M
	if aJ == aj {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 5895
E:
	q = 43
F:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[3]))), 0, 1))))
	if aK == 47 {
		goto f
	}
	if aK == 92 {
		goto f
	}
	ak = -1
	aL = q + ak
	if aL != ak {
		q = aL
		goto F
	}
	aM = ak
G:
	aN = aM + 510906
	al = 0
	bZ = *I(p.Add(a, u(f)))
	am = Fn64572(m, bZ, 64, al, al)
	a = m.M
	if am == al {
		goto H
	}
	if aN != 0 {
		goto I
	}
	an = 9359917
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = an
	b0 = Fn9478(m, an)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = b0
H:
	aO = 101031
	ao = 0
	b1 = *I(p.Add(a, u(f)))
	ap = Fn64572(m, b1, 256, ao, ao)
	a = m.M
	if ap == ao {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = aO
	b2 = Fn9478(m, aO)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4))) = b2
K:
	*I(p.Add(a, u(b))) = l3
	b3 = Fn9627(m, f, 10309, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto L
	}
	goto x
j:
	e = Fn9626(m, b+256)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	U = 0
	aB = Fn64572(m, bA, 65536, U, U)
	a = m.M
	if aB == U {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 3
M:
	bB = *I(p.Add(a, u(e)))
	V = 0
	aC = Fn64572(m, bB, 2, V, V)
	a = m.M
	if aC == V {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = 10310
N:
	bC = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, bC, 1024, W, W)
	a = m.M
	if X == W {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 15
	*I(p.Add(a, u(X))) = 441699
O:
	bD = *I(p.Add(a, u(e)))
	Y = 0
	aD = Fn64572(m, bD, 128, Y, Y)
	a = m.M
	if aD == Y {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = 5899
P:
	o = 43
Q:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[3]))), 0, 1))))
	if aE == 47 {
		goto g
	}
	if aE == 92 {
		goto g
	}
	Z = -1
	aF = o + Z
	if aF != Z {
		o = aF
		goto Q
	}
	aa = Z
R:
	bE = *I(p.Add(a, u(e)))
	ab = 0
	ac = Fn64572(m, bE, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 42 - aa
	*I(p.Add(a, u(ac))) = aa + 510906
S:
	bF = *I(p.Add(a, u(e)))
	ad = 0
	ae = Fn64572(m, bF, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 17
	*I(p.Add(a, u(ae))) = 101031
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l3
	bG = Fn9627(m, e, 10310, b+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto U
	}
	bL = Fn9629(m, e)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	goto d
l:
	a7 = Fn52202(m, 302508, b+256, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto V
	}
	a9 = Fn52202(m, 302524, b+112, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto W
	}
V:
	d = Fn9626(m, b+96)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = 0
	av = Fn64572(m, bc, 65536, F, F)
	a = m.M
	if av == F {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 3
X:
	bd = *I(p.Add(a, u(d)))
	G = 0
	aw = Fn64572(m, bd, 2, G, G)
	a = m.M
	if aw == G {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 10308
Y:
	be = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, be, 1024, H, H)
	a = m.M
	if K == H {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 15
	*I(p.Add(a, u(K))) = 441699
Z:
	bf = *I(p.Add(a, u(d)))
	L = 0
	ax = Fn64572(m, bf, 128, L, L)
	a = m.M
	if ax == L {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 5882
aa:
	n = 43
ab:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[3]))), 0, 1))))
	if ay == 47 {
		goto h
	}
	if ay == 92 {
		goto h
	}
	N = -1
	az = n + N
	if az != N {
		n = az
		goto ab
	}
	O = N
ac:
	bg = *I(p.Add(a, u(d)))
	P = 0
	Q = Fn64572(m, bg, 64, P, P)
	a = m.M
	if Q == P {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 42 - O
	*I(p.Add(a, u(Q))) = O + 510906
ad:
	bh = *I(p.Add(a, u(d)))
	R = 0
	T = Fn64572(m, bh, 256, R, R)
	a = m.M
	if T == R {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 17
	*I(p.Add(a, u(T))) = 101031
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l3
	bi = Fn9627(m, d, 10308, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto af
	}
	goto w
c:
	z = l
	goto r
u:
	a4 = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = Fn9629(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto a
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 65537
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aR<<2)), 9969968, 4)))
	*I(p.Add(a, v(u(b))+88)) = bn
	*I(p.Add(a, v(u(b))+84)) = 0
	*J(p.Add(a, v(u(b))+76)) = 0
	g = Fn9646(m, b+64, 302508)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	h = Fn9646(m, b+52, 302524)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto i
	}
	aA = Fn16002(m, b+88, g, h, b+76)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto ag
	}
	goto y
h:
	O = n
	goto ac
af:
	bk = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = Fn9629(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
i:
	bv = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bw {
		goto ah
	}
	bx = *I(p.Add(a, u(g)))
	by = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bx, by&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto b
ag:
	br = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bs {
		goto ai
	}
	bt = *I(p.Add(a, u(h)))
	bu = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
ai:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto i
g:
	aa = o
	goto R
U:
	bI = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bJ = Fn9629(m, e)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
L:
	b5 = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b6 = Fn9629(m, f)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto b
f:
	aM = q
	goto G
I:
	an = aN
	goto J
}
func Fn16618(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, c, n, a3, L, a4, a5, a6, a7, N, a8, f, O, a9, af, ba i
	var P, ag, bb, ah, bc, ai, aj, ak, t, bd, al, be, Q, bf, am, an i
	var w, bg, ao, d, bh, bi, bj, bk, bl, x, ap, aq, bm, bn, bo, R i
	var bp, bq, br, bs, bt, S, bu, bv, bw, bx, by, bz, y, ar, bA, bB i
	var bC, bD, z, A, as, at, au, bE, T, av, aw, bF, bG, ax, bH, bI i
	var bJ, o, bK, ay, bL, bM, az, U, bN, bO, bP, bQ, bR, V, bS, aA i
	var bT, bU, bV, bW, bX, aB, g, aC, bY, bZ, b0, b1, aD, aE, b2, q i
	var b3, b4, aF, C, aG, aH, W, aI, D, b5, b6, aJ, r, b7, b8, b9 i
	var e, X, aK, ca, s, cb, cc, cd, Y, ce, cf, cg, Z, ch, ci, aL i
	var aa, cj, ab, ck, cl, ac, cm, cn, aM, co, E, cp, cq, aN, cr, cs i
	var ct, aO, cu, cv, cw, cx, ad, cy, cz, aP, aQ, aR, cA, cB, cC, cD i
	var aS, aT, aU, aV, F, cE, aW, aX, cF, cG, cH, cI, cJ, cK, cL, l i
	var cM, cN, aY, cO, cP, cQ, cR, ae i
	var cS, cT, cU, G, cV, K, aZ, a0, a1, cW, cX, cY, cZ, c0 j
	_, _, _, _, _, _ = br, bx, bC, cB, cK, cM
	a2 = m.G0
	c = a2 - 48
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1707, 1))))
	if a3 != 0 {
		Q = n
		goto n
	}
	L = *I(p.Add(a, v(u(n))+220))
	if L == 0 {
		f = n
		goto o
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	if a4 == 0 {
		f = n
		goto o
	}
	a5 = *I(p.Add(a, v(u(l0))+4))
	a6 = Fn25199(m, L, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto g
	}
	N = *I(p.Add(a, v(u(l0))+8))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1707, 1))))
	if a8 != 0 {
		Q = N
		goto n
	}
	f = N
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if O == 0 {
		d = f
		goto d
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if a9&1 != 0 {
		d = f
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	if af == 0 {
		d = f
		goto d
	}
	ba = *I(p.Add(a, v(u(O))+24))
	P = ba
	ag = af << 2
w:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 100, 4)))
	if ah == 0 {
		goto x
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 1707, 1))))
	if bc != 0 {
		goto y
	}
x:
	ai = ag + -4
	if ai != 0 {
		P = P + 4
		ag = ai
		goto w
	}
	d = f
d:
	bh = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1689, 2))) = h(bh)
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if bi != 0 {
		goto z
	}
	bj = *I(p.Add(a, v(u(l0))+4))
	bk = Fn27316(m, bj, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 304, 4)))
	if aq == 0 {
		goto A
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	bn = *I(p.Add(a, v(u(ap))+128))
	base.MemoryCopy(m, bm, bn, aq)
A:
	bo = *I(p.Add(a, u(x)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 356, 4)))
	if R == 0 {
		goto e
	}
	if R == 0 {
		goto e
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 236, 4)))
	base.MemoryFill(m, bp, i(255), R)
e:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if aw == 0 {
		goto B
	}
	bF = Fn27408(m, aw)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto g
	}
B:
	ax = *I(p.Add(a, v(u(l0))+32))
	if ax == 0 {
		goto C
	}
	bH = Fn27407(m, ax)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto g
	}
C:
	bJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(bJ)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	o = *I(p.Add(a, v(u(l0))+8))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	if bK == 0 {
		goto h
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 205, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	if bL != 1 {
		goto D
	}
	if ay&1 != 0 {
		goto h
	}
	Fn27324(m, o)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	az = 1
	U = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 205, 1))) = b(az)
	bN = *I(p.Add(a, u(U)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bN)), 372, 4))) = 0
	bO = *I(p.Add(a, v(u(l0))+4))
	bP = Fn27316(m, bO, U)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP == 0 {
		goto h
	}
	l = az
f:
	cM = Fn16620(m, c+16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ae = l
p:
	m.G0 = c + 48
	return ae
g:
	ae = 1
	goto p
j:
	aY = *I(p.Add(a, v(u(l0))+28))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 8, 4)))
	cQ = m.T0[cP].(func(*base.Module, i) i)(m, aY)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	ae = cQ
	goto p
n:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if bf != 0 {
		d = Q
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if am == 0 {
		goto j
	}
	an = *I(p.Add(a, v(u(l0))+68))
	w = an
E:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 8)))
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8)))
	if cT != cU {
		d = Q
		goto d
	}
	ao = w + 16
	if ao == an+am<<4 {
		goto j
	}
	w = ao
	goto E
a:
	return 0
y:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if aj == 0 {
		goto F
	}
	ak = *I(p.Add(a, v(u(l0))+68))
	t = ak
G:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8))) = cS
	al = t + 16
	if al != ak+aj<<4 {
		t = al
		goto G
	}
F:
	be = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1707, 1))) = b(be)
	goto j
z:
	bq = *I(p.Add(a, v(u(d))+4))
	br = Fn13846(m, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	Fn14698(m, S)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 572, 4)))
	bx = m.T0[bw].(func(*base.Module, i) i)(m, S)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	if bz != 1 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if y == 0 {
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if ar == 0 {
		goto H
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	Fn9018(m, ar, bA<<3)
	a = m.M
H:
	bB = Fn16576(m, y)
	a = m.M
	bC = Fn16566(m, bB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+92))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == 0 {
		goto q
	}
	as = A + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = as
	at = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	au = 0
	*I(p.Add(a, u(A))) = au
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4))) = bE - as
	if at == au {
		goto q
	}
	T = at
I:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, T)
	a = m.M
	if av != 0 {
		T = av
		goto I
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 0
	goto e
k:
	l = 1
	goto f
b:
	cJ = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cK = Fn16620(m, c+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	{
		m.ExcTag = u(cJ)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto a
c:
	aQ = *I(p.Add(a, v(u(l0))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 288, 4)))
	if cA != 1 {
		aS = aQ
		goto J
	}
	cB = Fn14703(m, aR)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	cD = *I(p.Add(a, v(u(l0))+8))
	aS = cD
J:
	aT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 1707, 1))) = b(aT)
	*B(p.Add(a, v(u(c))+16)) = b(aT)
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if aU == 0 {
		goto K
	}
	aV = *I(p.Add(a, v(u(l0))+68))
	F = aV
L:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(cE)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 8))) = cZ
	aW = F + 16
	if aW != aV+aU<<4 {
		F = aW
		goto L
	}
K:
	aX = *I(p.Add(a, v(u(l0))+28))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 8, 4)))
	cH = m.T0[cG].(func(*base.Module, i) i)(m, aX)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	l = cH
	goto f
M:
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = aP
	*B(p.Add(a, v(u(g))+177)) = b(aP)
	goto k
h:
	*J(p.Add(a, v(u(c))+8)) = 0
	aE = *I(p.Add(a, v(u(l0))+36))
	if aE == 0 {
		goto r
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 124, 4)))
	if b2 == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 9976296
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 4294967296
	q = *I(p.Add(a, v(u(l0))+4))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 1432, 8)))
	b3 = base.B2i32(G&6291456 == 0)
	if b3 == 0 {
		goto N
	}
	C = 0
O:
	*J(p.Add(a, v(u(c))+24)) = 0
	aG = *I(p.Add(a, v(u(l0))+20))
	aH = aG * 56
	W = *I(p.Add(a, v(u(l0))+16))
	if aG == 0 {
		goto P
	}
	aI = aH
	D = W + 44
Q:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+-4)), 0, 1))))
	if b5 != 1 {
		goto R
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b6)), 60, 4))) = c + 24
R:
	aJ = aI + -56
	if aJ != 0 {
		aI = aJ
		D = D + 56
		goto Q
	}
P:
	r = W
S:
	if r == W+aH {
		goto T
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 1))))
	if b7 != 0 {
		goto U
	}
	b8 = Fn16619(m, l0, r, c+24)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto s
	}
	if b8 != 0 {
		goto t
	}
U:
	r = r + 56
	goto S
D:
	if ay&1 == 0 {
		aB = o
		goto V
	}
	Fn27324(m, o)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+8))
	bS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 205, 1))) = b(bS)
	aA = 1
	bT = *I(p.Add(a, u(V)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bT)), 372, 4))) = aA
	bU = *I(p.Add(a, v(u(l0))+4))
	bV = Fn27316(m, bU, V)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV != 0 {
		l = aA
		goto f
	}
	bX = *I(p.Add(a, v(u(l0))+8))
	aB = bX
V:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	aC = 0
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 468, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i, i, i) i)(m, g, aC, aC)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	if b0 != 0 {
		goto M
	}
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = aD
	*B(p.Add(a, v(u(g))+177)) = b(aD)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 4))) = 1
	goto h
s:
	cx = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if G&6291456 == 0 {
		goto W
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 6244, 4))) = C
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 6944, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 4, 4)))
	*I(p.Add(a, v(u(ad))+v(k[4]))) = cz
W:
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto b
r:
	aM = *I(p.Add(a, v(u(l0))+16))
	co = *I(p.Add(a, v(u(l0))+20))
	E = aM
X:
	if E == aM+co*56 {
		goto c
	}
	cp = Fn16619(m, l0, E, c+8)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	aN = 1
	if cp != 0 {
		l = aN
		goto f
	}
	cr = *I(p.Add(a, v(u(l0))+8))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 200, 4)))
	if cs != 0 {
		goto Y
	}
	a1 = *J(p.Add(a, v(u(c))+8))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if ct != 1 {
		goto u
	}
	if v(a1) < 2 {
		goto u
	}
	aO = 0
	Fn52178(m, 1242, aO, aO)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	l = aN
	goto f
N:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 6244, 4)))
	*I(p.Add(a, v(u(q))+v(k[5]))) = 1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 6944, 4)))
	if aF == 0 {
		goto Z
	}
	*I(p.Add(a, v(u(c))+40)) = aF
Z:
	*I(p.Add(a, v(u(q))+v(k[4]))) = c + 36
	C = b4
	goto O
t:
	if G&6291456 == 0 {
		goto k
	}
	ac = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 6244, 4))) = C
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 6944, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 4, 4)))
	*I(p.Add(a, v(u(ac))+v(k[4]))) = cn
	goto k
T:
	e = *I(p.Add(a, v(u(l0))+4))
	cV = *J(p.Add(a, v(u(c))+24))
	X = 0
	K = cV
v:
	aK = *I(p.Add(a, v(u(l0))+16))
	ca = *I(p.Add(a, v(u(l0))+20))
	s = aK
aa:
	if s == aK+ca*56 {
		goto ab
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 1))))
	if cb != 1 {
		goto ac
	}
	cc = Fn16619(m, l0, s, c+24)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto s
	}
	if cc != 0 {
		goto t
	}
ac:
	s = s + 56
	goto aa
ad:
	if G&6291456 == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 6244, 4))) = C
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 6944, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 4, 4)))
	*I(p.Add(a, v(u(ab))+v(k[4]))) = cl
	goto c
ab:
	if X&1 != 0 {
		goto l
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6936, 4)))
	if Y != 0 {
		goto ae
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6940, 4)))
	*I(p.Add(a, v(u(e))+v(k[6]))) = ce + 1
l:
	aZ = *J(p.Add(a, v(u(c))+24))
	if v(K) < v(aZ) {
		X = 1
		K = aZ
		goto v
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6940, 4)))
	*I(p.Add(a, v(u(e))+v(k[6]))) = ci + -1
	aL = *I(p.Add(a, v(u(e))+v(k[7])))
	if aL == 0 {
		goto m
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if aa == 0 {
		goto m
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*I(p.Add(a, v(u(aa))+4)) = cj + -1
m:
	goto ad
af:
	a0 = *J(p.Add(a, v(u(c))+24))
	if v(K) < v(a0) {
		X = 0
		K = a0
		goto v
	}
	goto m
ae:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 224, 1))))
	if cf&8 != 0 {
		goto af
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6940, 4)))
	*I(p.Add(a, v(u(e))+v(k[6]))) = cg + 1
	Z = *I(p.Add(a, u(Y)))
	if Z == 0 {
		goto l
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	*I(p.Add(a, v(u(Z))+4)) = ch + 1
	goto l
i:
	E = E + 56
	goto X
u:
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if v(cX) <= v(a1) {
		goto c
	}
	goto i
Y:
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))))
	if cv != 1 {
		goto ag
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if cw != 0 {
		goto i
	}
	goto c
ag:
	cW = *J(p.Add(a, v(u(c))+8))
	if cW == 0 {
		goto c
	}
	goto i
	goto i
}
func Fn17308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, c, O, P, x, Q, R, T, U, V, W, d, X, Y, t i
	var Z, s, aa, ab, ac, ad, ae, f, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, g, ar, as, at, au, av, aw, h, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, k, aI, aJ, y, z, aK, aL, aM, aN i
	var aO, aP, aQ, l, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, n i
	var a2, a3, A, C, a4, a5, a6, a7, a8, a9, ba, o, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, q, bm, bn, D, E, bo, bp, bq, br i
	var bs, bt, bu, r, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, e, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, F, G, bS, bT i
	var bU, bV, bW, bX, w, bY, bZ, b0, H, b1, K, b2, b3, b4, b5, b6 i
	var b7, b8, b9, ca i
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp j
	_ = bU
	L = 0
	N = m.G0
	c = N - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))) = b(L)
	base.MemoryFill(m, c+40, i(0), i(36))
	O = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+384)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 940, 4)))
	U = Fn17300(m, P, Q, R, 67243, T, l0+106, c+79, c+40)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		goto k
	}
	W = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	K = 1
l:
	b2 = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < b2 {
		goto m
	}
	b3 = *I(p.Add(a, v(u(c))+64))
	b4 = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
m:
	b5 = i(*S(p.Add(a, v(u(c))+63)))
	if -1 < b5 {
		goto n
	}
	b6 = *I(p.Add(a, v(u(c))+52))
	b7 = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
n:
	b8 = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < b8 {
		goto o
	}
	b9 = *I(p.Add(a, v(u(c))+40))
	ca = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
o:
	m.G0 = c + 80
	return K
f:
	Fn16182(m, c+36, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	K = H
	goto l
b:
	H = 1
	goto f
g:
	F = *I(p.Add(a, v(u(c))+36))
	G = 0
	*I(p.Add(a, v(u(c))+36)) = G
	bS = 1
	*B(p.Add(a, v(u(c))+24)) = b(bS)
	*B(p.Add(a, v(u(c))+4)) = b(G)
	*I(p.Add(a, u(c))) = F
	if F != 0 {
		goto p
	}
	bT = 1
	*B(p.Add(a, v(u(c))+4)) = b(bT)
p:
	bU = Fn28887(m, l1, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto d
	}
	bW = i(*B(p.Add(a, v(u(c))+24)))
	if bW != 1 {
		goto e
	}
	bX = i(*B(p.Add(a, v(u(c))+4)))
	if bX&1 != 0 {
		goto e
	}
	w = *I(p.Add(a, u(c)))
	if w == 0 {
		goto e
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	m.T0[bZ].(func(*base.Module, i))(m, w)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto d
	}
e:
	H = 0
	goto f
q:
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bO {
		goto r
	}
	bP = *I(p.Add(a, u(r)))
	bQ = *I(p.Add(a, v(u(r))+8))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
r:
	if bw == 0 {
		goto g
	}
	bR = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bR)
	goto b
c:
	bE = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 40
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < bF {
		goto s
	}
	bG = *I(p.Add(a, v(u(e))+24))
	bH = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
s:
	bI = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < bI {
		goto t
	}
	bJ = *I(p.Add(a, v(u(e))+12))
	bK = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
t:
	bL = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bL {
		goto u
	}
	bM = *I(p.Add(a, u(e)))
	bN = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
d:
	return 0
k:
	d = Fn52206(m, 24, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto v
	}
	if d == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10836904
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = t
	*I(p.Add(a, v(u(d))+12)) = t
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(d))+16)) = Z
	*I(p.Add(a, v(u(d))+8)) = d + 12
	*I(p.Add(a, v(u(c))+36)) = d
	s = Fn52206(m, 12, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto x
	}
	if s == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 0
	ad = i(*B(p.Add(a, v(u(c))+79)))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 1))) = b(ad)
	*I(p.Add(a, u(s))) = 9755492
y:
	ae = *I(p.Add(a, v(u(c))+36))
	f = Fn9646(m, c, 453692)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn28845(m, ae, f, s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto z
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < am {
		goto A
	}
	an = *I(p.Add(a, u(f)))
	ao = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
A:
	if ag == 0 {
		goto B
	}
	ap = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ap)
	goto b
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	*I(p.Add(a, v(u(c))+36)) = 0
	goto b
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto q
a:
	bC = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn16182(m, c+36, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto c
z:
	ai = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aj {
		goto D
	}
	ak = *I(p.Add(a, u(f)))
	al = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto a
B:
	aq = i(*B(p.Add(a, v(u(c))+79)))
	if aq != 0 {
		goto g
	}
	g = Fn52206(m, 20, 16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto E
	}
	if g == 0 {
		goto F
	}
	Fn17615(m, c, c+40)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	cd = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = cd
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = av
F:
	aw = *I(p.Add(a, v(u(c))+36))
	h = Fn9646(m, c, 262110)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn28845(m, aw, h, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto H
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aE {
		goto I
	}
	aF = *I(p.Add(a, u(h)))
	aG = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
I:
	if ay == 0 {
		goto J
	}
	aH = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aH)
	goto b
E:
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
G:
	au = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, g)
	a = m.M
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
H:
	aA = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aB {
		goto K
	}
	aC = *I(p.Add(a, u(h)))
	aD = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
J:
	k = Fn52206(m, 20, 16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto L
	}
	if k == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 9823728
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = y
	z = k + 8
	aK = i(*S(p.Add(a, v(u(c))+51)))
	if aK < y {
		goto M
	}
	cf = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = cf
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 4))) = aL
h:
	aQ = *I(p.Add(a, v(u(c))+36))
	l = Fn9646(m, c, 278811)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn28845(m, aQ, l, k)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto N
	}
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aY {
		goto O
	}
	aZ = *I(p.Add(a, u(l)))
	a0 = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
O:
	if aS == 0 {
		goto P
	}
	a1 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a1)
	goto b
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aM = *I(p.Add(a, v(u(c))+40))
	aN = *I(p.Add(a, v(u(c))+44))
	Fn7948(m, z, aM, aN)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		goto h
	}
	aP = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, k)
	a = m.M
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto a
N:
	aU = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aV {
		goto Q
	}
	aW = *I(p.Add(a, u(l)))
	aX = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
P:
	n = Fn52206(m, 20, 16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto R
	}
	if n == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9823728
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = A
	C = n + 8
	a4 = i(*S(p.Add(a, v(u(c))+63)))
	if a4 < A {
		goto S
	}
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = ci
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 4))) = a5
i:
	ba = *I(p.Add(a, v(u(c))+36))
	o = Fn9646(m, c, 441497)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn28845(m, ba, o, n)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto T
	}
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bi {
		goto U
	}
	bj = *I(p.Add(a, u(o)))
	bk = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
U:
	if bc == 0 {
		goto V
	}
	bl = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bl)
	goto b
R:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	a6 = *I(p.Add(a, v(u(c))+52))
	a7 = *I(p.Add(a, v(u(c))+56))
	Fn7948(m, C, a6, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		goto i
	}
	a9 = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, n)
	a = m.M
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto a
T:
	be = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bf {
		goto W
	}
	bg = *I(p.Add(a, u(o)))
	bh = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
V:
	q = Fn52206(m, 20, 16)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto X
	}
	if q == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 9823728
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = D
	E = q + 8
	bo = i(*S(p.Add(a, v(u(c))+75)))
	if bo < D {
		goto Y
	}
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = cl
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 4))) = bp
j:
	bu = *I(p.Add(a, v(u(c))+36))
	r = Fn9646(m, c, 278793)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn28845(m, bu, r, q)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto Z
	}
	goto C
X:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bq = *I(p.Add(a, v(u(c))+64))
	br = *I(p.Add(a, v(u(c))+68))
	Fn7948(m, E, bq, br)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		goto j
	}
	bt = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, q)
	a = m.M
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
Z:
	by = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bz {
		goto aa
	}
	bA = *I(p.Add(a, u(r)))
	bB = *I(p.Add(a, v(u(r))+8))
	Fn9018(m, bA, bB&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
}
func Fn21534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, ao, c, ap, n, A, aq, ar, as, C, at, au, av, e, E, aw i
	var ax, ay, az, aA, aB, aC, h, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, a7, a8, G, H, a9, ba, bb, bc, K, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, o, L, bo, bp, bq, br, bs i
	var bt, g, N, bu, bv, bw, bx, by, bz, k, O, bA, bB, bC, bD, bE i
	var bF, bG, P, bH, q, Q, bI, R, T, bJ, bK, bL, r, bM, V, bN i
	var bO, bP, bQ, bR, W, X, bS, Y, bT, bU, bV, bW, bX, bY, s, Z i
	var bZ, aa, b0, b1, b2, b3, b4, b5, ab, b6, b7, b8, b9, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci, cj, ck, ac, cl, cm, cn, co, cp, t, ad i
	var cq, cr, cs, ct, w, ae, cu, cv, cw, cx, af, cy, cz, l, cA, cB i
	var cC, cD, cE, cF, cG, x, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ i
	var ag, cR, cS, cT, cU, cV, cW, ah, cX, cY, cZ, c0, c1, c2, ai, c3 i
	var c4, c5, c6, c7, c8, aj, c9, y, da, ak, db i
	var dc, dd, de, df, dg j
	var dh f
	var al, am, an d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = az, aI, aU, a6, bi, bq, bw, bB, bD, bN, bP, bT, bV, b0, b2, cb
	_, _, _ = ce, cE, cN
	z = 0
	ao = m.G0
	c = ao - 208
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(z)
	*I(p.Add(a, v(u(c))+136)) = 64
	*I(p.Add(a, v(u(c))+132)) = 15060140
	*I(p.Add(a, v(u(c))+128)) = z
	*I(p.Add(a, v(u(c))+124)) = c + 141
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ap+-16)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 300, 4)))
	if A == 0 {
		e = n
		goto d
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aq != 1 {
		e = n
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A<<2)), 10231232, 4)))
	C = 0
	Fn20661(m, ar, as, 369366, 4, C, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+-16)), 0, 4)))
	e = av
d:
	E = l0 + e
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 1))))
	if aw != 0 {
		h = e
		goto c
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if ax&1 != 0 {
		h = e
		goto c
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if ay != 1 {
		h = e
		goto c
	}
	dc = j(*U(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))))
	az = Fn20667(m, l2, 10231252, dc)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+-16)), 0, 4)))
	h = aC
c:
	aD = Fn21515(m, l0+h+20)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto j
	}
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+-16)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aG)), 20, 4)))
	aI = Fn21535(m, l2, 10231262, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	aK = *I(p.Add(a, u(l0)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+-16)), 0, 4)))
	Fn21536(m, l1, 10231273, l0+aL+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+-16)), 0, 4)))
	aP = Fn21515(m, l0+aO+44)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto k
	}
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+-16)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aS)), 44, 4)))
	aU = Fn14572(m, l2, 10231284, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+-16)), 0, 4)))
	Fn21536(m, l1, 10231296, l0+aX+56)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+-16)), 0, 4)))
	a1 = Fn21515(m, l0+a0+68)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto l
	}
	a3 = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+-16)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+a4)), 68, 4)))
	a6 = Fn21535(m, l2, 10231310, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
l:
	a8 = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(a8+-16)), 0, 4)))
	H = l0 + G
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 284, 4)))
	if a9 == 14814388 {
		K = G
		goto m
	}
	Fn21536(m, l1, 10231314, H+284)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, u(l0)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+-16)), 0, 4)))
	K = bc
m:
	bd = Fn21515(m, l0+K+80)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto n
	}
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+-16)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0+bg)), 80, 4)))
	bi = Fn14572(m, l2, 10231329, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
n:
	bk = *I(p.Add(a, u(l0)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+-16)), 0, 4)))
	Fn21536(m, l1, 10231340, l0+bl+92)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(bn+-16)), 0, 4)))
	L = l0 + o
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 152, 1))))
	if bo != 0 {
		g = o
		goto e
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if bp != 1 {
		g = o
		goto e
	}
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 160, 8)))
	bq = Fn20667(m, l2, 10231344, dd)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, u(l0)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+-16)), 0, 4)))
	g = bt
e:
	N = l0 + g
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 168, 1))))
	if bu != 0 {
		k = g
		goto f
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if bv != 1 {
		k = g
		goto f
	}
	de = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 176, 8)))
	bw = Fn20667(m, l2, 10231376, de)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, u(l0)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by+-16)), 0, 4)))
	k = bz
f:
	O = l0 + k
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 104, 1))))
	if bA != 0 {
		P = k
		goto o
	}
	dh = *F(p.Add(a, base.MemoryEA(m, v(u(O)), 108, 4)))
	*D(p.Add(a, v(u(c))+48)) = base.F64_promote_f32(dh)
	bB = Fn9423(m, c+80, 32, 359216, c+48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn21535(m, l2, 10231399, c+80)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, u(l0)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+-16)), 0, 4)))
	P = bG
o:
	Fn21537(m, l0+P, l2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q+-16)), 0, 4)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+Q)), 184, 1))))
	if bI != 0 {
		t = Q
		goto p
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = R
	*J(p.Add(a, v(u(c))+64)) = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if T == R {
		r = q
		goto g
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if bJ == 0 {
		r = q
		goto g
	}
	Fn20658(m, c+64, l1, 1, 10231408, 128)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, u(l0)))
	r = bL
g:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(r+-16)), 0, 4)))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l0+bM)), 192, 8)))
	*D(p.Add(a, v(u(c))+32)) = al
	if base.F64_lt(al, d(1e+14)) != 0 {
		goto q
	}
	V = 356752
r:
	bN = Fn9423(m, c+80, 32, V, c+32)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn21535(m, c+64, 10231418, c+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bR+-16)), 0, 4)))
	X = l0 + W
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 216, 1))))
	if bS != 0 {
		s = W
		goto s
	}
	am = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 224, 8)))
	*D(p.Add(a, v(u(c))+16)) = am
	if base.F64_lt(am, d(1e+14)) != 0 {
		goto t
	}
	Y = 356752
u:
	bT = Fn9423(m, c+80, 32, Y, c+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	bV = Fn21535(m, c+64, 10231428, c+80)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	bX = *I(p.Add(a, u(l0)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX+-16)), 0, 4)))
	s = bY
s:
	Z = l0 + s
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 200, 1))))
	if bZ != 0 {
		ab = s
		goto v
	}
	an = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 208, 8)))
	*D(p.Add(a, u(c))) = an
	if base.F64_lt(an, d(1e+14)) != 0 {
		goto w
	}
	aa = 356752
x:
	b0 = Fn9423(m, c+80, 32, aa, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	b2 = Fn21535(m, c+64, 10231438, c+80)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b4 = *I(p.Add(a, u(l0)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4+-16)), 0, 4)))
	ab = b5
v:
	b6 = Fn21515(m, l0+ab+232)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if b6 != 0 {
		goto y
	}
	b8 = *I(p.Add(a, u(l0)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8+-16)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l0+b9)), 232, 4)))
	cb = Fn21535(m, c+64, 10231456, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
y:
	cg = i(*B(p.Add(a, v(u(c))+64)))
	if cg&1 == 0 {
		goto z
	}
	ch = *I(p.Add(a, v(u(c))+68))
	ci = *I(p.Add(a, v(u(c))+72))
	cj = i(*B(p.Add(a, v(u(c))+66)))
	ck = i(*B(p.Add(a, v(u(c))+65)))
	if ck != 0 {
		goto A
	}
	ac = 2
B:
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 10214465, 1))))
	Fn20663(m, ch, ci, cj, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto C
	}
z:
	co = *I(p.Add(a, u(l0)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co+-16)), 0, 4)))
	t = cp
p:
	ad = l0 + t
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 244, 4)))
	if cq == 14814388 {
		w = t
		goto D
	}
	Fn21536(m, l1, 10231475, ad+244)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, u(l0)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs+-16)), 0, 4)))
	w = ct
D:
	ae = l0 + w
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 256, 4)))
	if cu == 14814388 {
		af = w
		goto E
	}
	Fn21536(m, l1, 130249, ae+256)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, u(l0)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw+-16)), 0, 4)))
	af = cx
E:
	cy = Fn21515(m, l0+af+124)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	if cy != 0 {
		x = l
		goto h
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l0+cA+4)), 0, 4)))
	if cB == 1 {
		x = l
		goto h
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+cC)), 124, 4)))
	cE = Fn14572(m, l2, 10231488, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *I(p.Add(a, u(l0)))
	x = cG
h:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(x+-16)), 0, 4)))
	cI = Fn21515(m, l0+cH+136)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto F
	}
	cK = *I(p.Add(a, u(l0)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK+-16)), 0, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l0+cL)), 136, 4)))
	cN = Fn21535(m, l2, 10231504, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
F:
	cP = *I(p.Add(a, u(l0)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP+-12)), 0, 4)))
	ag = l0 + cQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 80, 4)))
	cT = m.T0[cS].(func(*base.Module, i, i) i)(m, ag, l1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != 0 {
		y = 1
		goto i
	}
	cV = *I(p.Add(a, u(l0)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV+-12)), 0, 4)))
	ah = l0 + cW
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 76, 4)))
	cZ = m.T0[cY].(func(*base.Module, i, i) i)(m, ah, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		y = 1
		goto i
	}
	c1 = *I(p.Add(a, u(l0)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1+-12)), 0, 4)))
	ai = l0 + c2
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 84, 4)))
	c5 = m.T0[c4].(func(*base.Module, i, i) i)(m, ai, l1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	y = c5
i:
	da = i(*B(p.Add(a, v(u(c))+140)))
	if da != 1 {
		goto G
	}
	ak = 0
	*I(p.Add(a, v(u(c))+136)) = ak
	*B(p.Add(a, v(u(c))+140)) = b(ak)
	db = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, db)
	a = m.M
G:
	m.G0 = c + 208
	return y
a:
	c7 = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))))
	if c8 != 1 {
		goto H
	}
	aj = 0
	*I(p.Add(a, v(u(c))+136)) = aj
	*B(p.Add(a, v(u(c))+140)) = b(aj)
	c9 = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, c9)
	a = m.M
H:
	{
		m.ExcTag = u(c7)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	return 0
q:
	V = 359216
	goto r
b:
	cd = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = Fn10058(m, c+64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
t:
	Y = 359216
	goto u
w:
	aa = 359216
	goto x
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ac = 3
	goto B
}
func Fn25690(m *base.Module, l0 int32) int32 {
	a := m.M
	var aN, c, aO, aP, H, aQ, aR, aS, aT, n, o, aU, q, K, aV, aW i
	var L, N, O, P, Q, f, R, aX, T, U, aY, V, r, W, X, Y i
	var aZ, s, a0, a1, a2, t, g, w, a3, a4, Z, aa, ab, a5, a6, a7 i
	var ac, a8, ad, ae, a9, ba, bb, h, bc, x, af, bd, be, bf, l, bg i
	var bh, bi, y, bj, bk, bl, ag, z, bm, bn, ah, bo, bp, ai, aj, ak i
	var bq, br, al, am, an, bs, bt, bu, bv, bw, bx, by, ao, bz, bA, bB i
	var ap, bC, bD, bE, bF, bG, aq, bH, bI, bJ, bK, bL, bM, bN, ar, as i
	var bO, bP, bQ, at, bR, bS, bT, bU, au, bV, bW, av, bX, bY, aw, bZ i
	var b0, ax, b1, b2, b3, b4, b5, b6, ay, b7, b8, az, b9, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci, aA, cj, ck, cl, cm, cn, aB, co, cp, cq i
	var A, C, cr, cs, ct, cu, cv, aC, cw, cx, cy, cz, cA, cB, cC, cD i
	var aD, cE, cF, cG, aE, aF, cH, cI, cJ, cK, cL, cM, cN, cO, e, E i
	var aG, cP, aH, aI, aJ, cQ, cR, cS, cT j
	var F, G, cU, cV, cW, cX, cY, cZ, aK, aL, aM d
	_, _, _, _, _, _ = bv, bA, bK, cb, ce, ch
	aN = m.G0
	c = aN - 208
	m.G0 = c
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 524, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 112, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 672, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, H)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if u(aS+-2) <= 2 {
		goto s
	}
	e = 0
f:
	m.G0 = c + 208
	return e
s:
	n = 1
	o = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 112, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 172, 4)))
	if K != n {
		aE = K
		goto i
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, v(u(o))+72))
	if aW == 0 {
		goto t
	}
	f = 7
j:
	if f == 1 {
		goto u
	}
	if f == 6 {
		goto d
	}
	R = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 524, 4)))
	V = R
	r = aX
	W = base.B2i32(f != 1)
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 300, 4)))
	if Y == 0 {
		goto d
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 572, 1))))
	if aZ != 1 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	a0 = *I(p.Add(a, v(u(l0))+4))
	a1 = Fn26569(m, s, a0, V, X)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = 0
	E = t + i(k[7])
	g = t + 6936
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6936, 4)))
	if w != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+160)) = 0
g:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	F = *D(p.Add(a, v(u(l0))+192))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 216, 4)))
	if ac == 0 {
		goto k
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if a8 != 1 {
		goto k
	}
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ae == ad {
		goto l
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if a9 == 0 {
		goto l
	}
	Fn20658(m, c+192, g, 0, 123816, 128)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
l:
	bb = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 12, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	x = *I(p.Add(a, v(u(h))+4))
	af = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 104, 4)))
	be = *I(p.Add(a, v(u(af))+100))
	bf = *I(p.Add(a, v(u(l0))+68))
	aH = base.I64_extend_i32_u(bd-be+bf) * 176
	if base.I32_wrap_i64(j(v(aH)>>32)) != 0 {
		goto x
	}
	l = base.I32_wrap_i64(aH)
y:
	if u(bc-x) < u(l) {
		goto z
	}
	*I(p.Add(a, v(u(h))+4)) = x + l
	y = x
A:
	*I(p.Add(a, v(u(l0))+176)) = y
	if y == 0 {
		goto m
	}
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 573, 1))) = b(bj)
	bk = Fn25689(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto n
	}
	if bk != 0 {
		goto m
	}
	ag = 0
	*I(p.Add(a, v(u(c))+64)) = ag
	*I(p.Add(a, v(u(c))+81)) = ag
	*I(p.Add(a, v(u(c))+44)) = l0
	z = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(c))+40)) = z
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1556, 4)))
	*I(p.Add(a, v(u(c))+52)) = bm
	aI = 0
	*J(p.Add(a, v(u(c))+56)) = aI
	bn = i(*B(p.Add(a, v(u(l0))+573)))
	if bn != 0 {
		goto B
	}
	aJ = 4611686018427387904
C:
	*J(p.Add(a, v(u(c))+72)) = aJ
	ah = *I(p.Add(a, u(l0)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 104, 4)))
	bp = *I(p.Add(a, v(u(ah))+100))
	*B(p.Add(a, v(u(c))+80)) = b(base.B2i32(bo != bp))
	ai = 1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1560, 4)))
	ak = 7
	bq = *I(p.Add(a, v(u(l0))+68))
	br = *I(p.Add(a, v(u(l0))+76))
	al = bq - br
	if u(ak) < u(al) {
		goto D
	}
	am = al + ai
E:
	if aj != 0 {
		goto F
	}
	an = am
G:
	*I(p.Add(a, v(u(c))+48)) = an
	bs = Fn26294(m, c+40)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto n
	}
	bK = Fn10058(m, c+192)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bs != 0 {
		A = 6
		C = ai
		goto o
	}
H:
	base.MemoryFill(m, c+48, i(0), i(108))
	bM = *I(p.Add(a, v(u(l0))+72))
	Fn25720(m, l0, 0, bM, c+40)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = ar
	*J(p.Add(a, v(u(c))+24)) = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if as == ar {
		goto p
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if bO == 0 {
		goto p
	}
	Fn20658(m, c+24, g, 1, 285985, 128)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
p:
	G = Fn25721(m, s, g)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	cU = *D(p.Add(a, v(u(c))+88))
	cV = *D(p.Add(a, v(u(c))+96))
	cW = *D(p.Add(a, v(u(c))+104))
	cX = *D(p.Add(a, v(u(c))+56))
	cY = *D(p.Add(a, v(u(c))+64))
	cZ = *D(p.Add(a, v(u(c))+72))
	aK = base.F64_add(base.F64_add(cX, cY), cZ)
	aL = base.F64_add(base.F64_mul(G, base.F64_add(base.F64_add(cU, cV), cW)), aK)
	aM = base.F64_mul(F, G)
	at = W | base.F64_lt(aL, aM)
	bR = i(*B(p.Add(a, v(u(c))+24)))
	if bR&1 == 0 {
		goto e
	}
	*D(p.Add(a, v(u(c))+16)) = aK
	bS = Fn9423(m, c+192, 14, 356818, c+16)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	bU = *I(p.Add(a, v(u(c))+28))
	au = 0
	Fn20661(m, bU, 414714, c+192, bS, au, au)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	bW = i(*B(p.Add(a, v(u(c))+24)))
	if bW&1 == 0 {
		goto e
	}
	av = Fn20668(m, c+24, 791488, F)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if bY != 1 {
		goto e
	}
	aw = Fn20668(m, av, 128621, G)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if b0 != 1 {
		goto e
	}
	ax = Fn20668(m, aw, 273547, aL)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if b2 != 1 {
		goto e
	}
	b3 = Fn20668(m, ax, 791473, aM)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 1))))
	if b5 != 1 {
		goto e
	}
	b6 = *I(p.Add(a, v(u(c))+28))
	ay = at << 3
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 10214256, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 10214260, 4)))
	az = 0
	Fn20661(m, b6, 293540, b7, b8, az, az)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
e:
	if at != 0 {
		aA = 7
		goto I
	}
	*J(p.Add(a, v(u(l0))+200)) = cP
	*D(p.Add(a, v(u(l0))+192)) = F
	*I(p.Add(a, v(u(l0))+176)) = a7
	aA = 6
I:
	cj = i(*B(p.Add(a, v(u(c))+24)))
	if cj&1 == 0 {
		goto J
	}
	ck = *I(p.Add(a, v(u(c))+28))
	cl = *I(p.Add(a, v(u(c))+32))
	cm = i(*B(p.Add(a, v(u(c))+26)))
	cn = i(*B(p.Add(a, v(u(c))+25)))
	if cn != 0 {
		goto K
	}
	aB = 2
L:
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(aB)), 10214465, 1))))
	Fn20663(m, ck, cl, cm, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto M
	}
J:
	A = aA
	C = 0
o:
	cr = i(*B(p.Add(a, v(u(c))+160)))
	if cr&1 == 0 {
		goto N
	}
	cs = *I(p.Add(a, v(u(c))+164))
	ct = *I(p.Add(a, v(u(c))+168))
	cu = i(*B(p.Add(a, v(u(c))+162)))
	cv = i(*B(p.Add(a, v(u(c))+161)))
	if cv != 0 {
		goto O
	}
	aC = 2
P:
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(aC)), 10214465, 1))))
	Fn20663(m, cs, ct, cu, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto Q
	}
N:
	cz = i(*B(p.Add(a, v(u(c))+176)))
	if cz&1 == 0 {
		goto R
	}
	cA = *I(p.Add(a, v(u(c))+180))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	cC = i(*B(p.Add(a, v(u(c))+178)))
	cD = i(*B(p.Add(a, v(u(c))+177)))
	if cD != 0 {
		goto S
	}
	aD = 2
T:
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(aD)), 10214465, 1))))
	Fn20663(m, cA, cB, cC, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto U
	}
R:
	if C == 0 {
		aE = A
		goto i
	}
	e = 1
	goto f
b:
	return 0
V:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cN = Fn19076(m, q, cM, l0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	e = cN
	goto f
d:
	aF = *I(p.Add(a, u(l0)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 72, 4)))
	if cH == 0 {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 126591
	Fn52178(m, 1235, 0, c)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	e = n
	goto f
i:
	switch aE + -6 {
	case 0:
		goto d
	case 1:
		goto V
	default:
		e = n
		goto f
	}
u:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 524, 4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 56, 1))))
	if aY&2 != 0 {
		goto d
	}
	V = T
	r = U
	W = 0
	goto v
t:
	L = *I(p.Add(a, v(u(o))+224))
	if L == 0 {
		goto q
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 100, 4)))
	if N == 0 {
		goto q
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 36, 4)))
	if O != 0 {
		Q = O
		goto r
	}
q:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 1392, 8)))
	if base.B2i32(aG&1024 == 0) == 0 {
		goto X
	}
	f = 6
	goto j
r:
	f = Q
	goto j
X:
	if aG&32768 == 0 {
		goto Y
	}
	P = 1
Z:
	Q = P
	goto r
Y:
	P = 7
	goto Z
h:
	cg = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = Fn10058(m, c+176)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto b
w:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if a3 != 0 {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+160)) = 0
	ab = w
ab:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if a5 == 0 {
		goto g
	}
	Fn20658(m, c+160, g, 1, 273502, 128)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto h
	}
	goto g
aa:
	Fn20658(m, c+176, g, 1, 0, 128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = aa
	*J(p.Add(a, v(u(c))+160)) = 0
	if Z == aa {
		goto g
	}
	ab = Z
	goto ab
a:
	cd = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = Fn10058(m, c+160)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto h
	}
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto h
m:
	ap = 1
	bC = i(*B(p.Add(a, v(u(c))+192)))
	if bC&ap == 0 {
		goto ac
	}
	bD = *I(p.Add(a, v(u(c))+196))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	bF = i(*B(p.Add(a, v(u(c))+194)))
	bG = i(*B(p.Add(a, v(u(c))+193)))
	if bG != 0 {
		goto ad
	}
	aq = 2
ae:
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 10214465, 1))))
	Fn20663(m, bD, bE, bF, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto af
	}
ac:
	A = 6
	C = ap
	goto o
k:
	bx = i(*B(p.Add(a, v(u(c))+160)))
	if bx&1 == 0 {
		goto ag
	}
	by = *I(p.Add(a, v(u(c))+164))
	ao = 0
	Fn20661(m, by, 791446, 369366, 4, ao, ao)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
ag:
	bA = Fn14572(m, c+160, 381747, 922297)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto H
z:
	bg = Fn52150(m, h, l)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto ah
	}
	y = bg
	goto A
x:
	l = 0
	goto y
ah:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bu = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = Fn10058(m, c+192)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
B:
	aJ = aI
	goto C
D:
	am = ak
	goto E
F:
	an = aj
	goto G
af:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aq = 3
	goto ae
c:
	ca = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = Fn10058(m, c+24)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto a
M:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aB = 3
	goto L
Q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aC = 3
	goto P
U:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aD = 3
	goto T
W:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cK = Fn19073(m, q, cJ, aF)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	e = cK
	goto f
}
func Fn25870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ck, b, cl, cm, cn, aq, aT, co, cp, cq, aU, cr, ar, aV, cs, ct i
	var aW, as, cu, aX, aY, aZ, cv, cw, cx, at, cy, g, cz, cA, cB, a0 i
	var cC, cD, cE, cF, cG, cH, a1, cI, au, a2, a3, cJ, cK, cL, a4, a5 i
	var cM, av, a6, a7, cN, cO, cP, a8, cQ, cR, cS, cT, cU, s, cV, cW i
	var t, c, aw, ax, a9, K, ba, bb, L, bc, bd, be, h, bf, w, N i
	var bg, ay, bh, cX, cY, O, x, P, bi, az, cZ, y, c0, c1, z, e i
	var aA, aB, bj, Q, bk, bl, R, bm, bn, bo, l, bp, A, T, bq, aC i
	var br, c2, c3, V, C, W, bs, aD, c4, E, c5, c6, F, f, aE, aF i
	var bt, X, bu, bv, Y, bw, bx, by, n, bz, G, Z, bA, aG, bB, c7 i
	var c8, aa, H, ab, bC, aH, c9, da, db, dc, dd, de, df, dg, dh, di i
	var aI, dj, bD, dk, dl, dm, bE, dn, do, ac, dp, bF, dq, bG, dr, ds i
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, bH, dH i
	var dI, aJ, bI, dJ, dK, dL, dM, bJ, bK, dN, dO, aK, bL, dP, dQ, dR i
	var bM, aL, dS, bN, dT, dU, dV, dW, ad, dX, bO, dY, bP, dZ, d0, d1 i
	var d2, d3, d4, d5, d6, d7, d8, d9, ea i
	var aM, eb, ec, ed, ee, ef, eg, eh, ei, bQ, ej, bR, aN, bS, ek, bT j
	var bU, bV, bW, ae, bX, el, bY, bZ, aO, af, b0, ag, em, en, ah, b1 j
	var o, b2, eo, ep, ai, b3, b4, aj, b5, ak, eq, er, al, b6, q, b7 j
	var es, et, b8, am, b9, ca, an, cb, ao, eu, ev, ap, cc, r, cd, ew j
	var ex, ce, aP, ey, ez, eA, eB, eC, eD, cf, eE, aQ j
	var cg, eF, ch, aR, ci, eG, cj, aS d
	_, _, _, _, _ = cm, dp, dr, dX, dZ
	ck = m.G0
	b = ck - 96
	m.G0 = b
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if cl != 100 {
		goto i
	}
	cm = Fn25970(m, l2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = aM
	aq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = aM
	*I(p.Add(a, v(u(b))+44)) = aq
	*J(p.Add(a, v(u(b))+36)) = aM
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(b))+48)) = aT
	*I(p.Add(a, v(u(b))+32)) = aT
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(b))+28)) = co
	cp = *I(p.Add(a, v(u(l1))+24))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 100, 4)))
	*I(p.Add(a, v(u(b))+24)) = cq
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
	if aU == aq {
		goto j
	}
	cr = *I(p.Add(a, v(u(l1))+164))
	ar = cr
	aV = aU << 2
k:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	Fn25871(m, b+24, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aW = aV + -4
	if aW != 0 {
		ar = ar + 4
		aV = aW
		goto k
	}
j:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 292, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 296, 4)))
	if as != cu {
		at = as
		goto l
	}
	aX = as << 1
	aY = 20
	if u(aY) < u(aX) {
		goto m
	}
	aZ = aY
n:
	cv = Fn25872(m, l2+284, aZ)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto o
	}
	cx = *I(p.Add(a, v(u(l2))+292))
	at = cx
l:
	*I(p.Add(a, v(u(l2))+292)) = at + 1
	cy = *I(p.Add(a, v(u(l2))+288))
	g = cy + at*48
	eb = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = eb
	ec = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ec
	ed = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = ed
	ee = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = ee
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = ef
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = eg
o:
	cz = *I(p.Add(a, v(u(l1))+24))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 44, 4)))
	cB = *I(p.Add(a, v(u(l2))+8))
	a0 = cB + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+cA<<2)), 40, 4))) = a0
	*J(p.Add(a, v(u(l1))+16)) = j(1) << (uint(base.I64_extend_i32_u(a0)) % 64)
p:
	m.G0 = b + 96
	return
i:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	Fn25870(m, l0, cC, l2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	Fn25870(m, l0, cE, l2)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *I(p.Add(a, v(u(l1))+36))
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(cG)), 16, 8)))
	cH = *I(p.Add(a, v(u(l1))+32))
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(cH)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = eh | ei
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if a1 != 0 {
		goto q
	}
	aN = 0
r:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if a5 == 0 {
		bU = aN
		goto s
	}
	cM = *I(p.Add(a, v(u(l1))+76))
	av = cM
	a6 = a5 << 2
	bS = aN
t:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 188, 4)))
	ek = m.T0[cO].(func(*base.Module, i) j)(m, a7)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bT = ek | bS
	a8 = a6 + -4
	if a8 != 0 {
		av = av + 4
		a6 = a8
		bS = bT
		goto t
	}
	bU = bT
s:
	bV = 0
	bW = bU & 2305843009213693951
	if bW == bV {
		aO = bV
		goto u
	}
	ae = bW
	bX = 0
v:
	el = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2+40+base.I32_wrap_i64(base.I64_ctz(ae))<<2)), 0, 4))))
	bY = j(1)<<(uint(el)%64) | bX
	bZ = (ae + -1) & ae
	if bZ != 0 {
		ae = bZ
		bX = bY
		goto v
	}
	aO = bY
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 0
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(b))+24)) = cQ
	*J(p.Add(a, v(u(b))+28)) = 0
	cR = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = l2
	*I(p.Add(a, v(u(b))+84)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = b + 24
	Fn25873(m, cR, b+84)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(b))+88)) = l2
	*I(p.Add(a, v(u(b))+84)) = l1
	*I(p.Add(a, v(u(b))+92)) = b + 24
	Fn25874(m, cT, b+84)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	s = b + 24
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	cW = *I(p.Add(a, v(u(s))+4))
	af = aO
	t = cV
	c = cW
	b0 = aO
w:
	aw = t << 4
	ax = c + aw
	if t == 0 {
		o = b0
		h = c
		goto x
	}
	a9 = aw
	ag = af
	K = c
y:
	em = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	if em&ag == 0 {
		ah = ag
		goto z
	}
	en = *J(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 8)))
	ah = en | ag
z:
	ba = a9 + -16
	if ba != 0 {
		a9 = ba
		ag = ah
		K = K + 16
		goto y
	}
	bb = aw
	L = c
A:
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(L+8)), 0, 8)))
	if b1&ah == b1 {
		be = L
		goto B
	}
	bc = L + 16
	bd = bb + -16
	if bd != 0 {
		bb = bd
		L = bc
		goto A
	}
	be = bc
B:
	o = ah
	h = be
x:
	if h == ax {
		O = t
		x = c
		P = h
		goto d
	}
	bf = h + 16
	if bf == ax {
		O = t
		x = c
		P = h
		goto d
	}
	w = h
	N = bf
C:
	bg = N + 8
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	if b2&o == b2 {
		ay = w
		goto D
	}
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = eo
	ep = *J(p.Add(a, u(bg)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8))) = ep
	ay = w + 16
D:
	bh = N + 16
	if bh != ax {
		w = ay
		N = bh
		goto C
	}
	cX = *I(p.Add(a, v(u(s))+8))
	cY = *I(p.Add(a, v(u(s))+4))
	O = cX
	x = cY
	P = ay
d:
	if P == x+O<<4 {
		az = O
		goto E
	}
	bi = (P - x) >> 4
	*I(p.Add(a, v(u(s))+8)) = bi
	az = bi
E:
	if o == af {
		ai = af
		goto F
	}
	if az != 0 {
		af = o
		t = az
		c = x
		b0 = o
		goto w
	}
	ai = o
F:
	cZ = *I(p.Add(a, v(u(l1))+32))
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(cZ)), 16, 8)))
	if ai&b3 != 0 {
		am = ai
		goto G
	}
	b4 = b3 | ai
	y = b + 24
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	c1 = *I(p.Add(a, v(u(y))+4))
	aj = b4
	z = c0
	e = c1
	b5 = b4
H:
	aA = z << 4
	aB = e + aA
	if z == 0 {
		q = b5
		l = e
		goto I
	}
	bj = aA
	ak = aj
	Q = e
J:
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	if eq&ak == 0 {
		al = ak
		goto K
	}
	er = *J(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 8)))
	al = er | ak
K:
	bk = bj + -16
	if bk != 0 {
		bj = bk
		ak = al
		Q = Q + 16
		goto J
	}
	bl = aA
	R = e
L:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(R+8)), 0, 8)))
	if b6&al == b6 {
		bo = R
		goto M
	}
	bm = R + 16
	bn = bl + -16
	if bn != 0 {
		bl = bn
		R = bm
		goto L
	}
	bo = bm
M:
	q = al
	l = bo
I:
	if l == aB {
		V = z
		C = e
		W = l
		goto e
	}
	bp = l + 16
	if bp == aB {
		V = z
		C = e
		W = l
		goto e
	}
	A = l
	T = bp
N:
	bq = T + 8
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 8)))
	if b7&q == b7 {
		aC = A
		goto O
	}
	es = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = es
	et = *J(p.Add(a, u(bq)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 8))) = et
	aC = A + 16
O:
	br = T + 16
	if br != aB {
		A = aC
		T = br
		goto N
	}
	c2 = *I(p.Add(a, v(u(y))+8))
	c3 = *I(p.Add(a, v(u(y))+4))
	V = c2
	C = c3
	W = aC
e:
	if W == C+V<<4 {
		aD = V
		goto P
	}
	bs = (W - C) >> 4
	*I(p.Add(a, v(u(y))+8)) = bs
	aD = bs
P:
	if q == aj {
		b8 = aj
		goto Q
	}
	if aD != 0 {
		aj = q
		z = aD
		e = C
		b5 = q
		goto H
	}
	b8 = q
Q:
	am = b8
G:
	c4 = *I(p.Add(a, v(u(l1))+36))
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(c4)), 16, 8)))
	if b9&am != 0 {
		aP = am
		goto R
	}
	ca = b9 | am
	E = b + 24
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	c6 = *I(p.Add(a, v(u(E))+4))
	an = ca
	F = c5
	f = c6
	cb = ca
S:
	aE = F << 4
	aF = f + aE
	if F == 0 {
		r = cb
		n = f
		goto T
	}
	bt = aE
	ao = an
	X = f
U:
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	if eu&ao == 0 {
		ap = ao
		goto V
	}
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(X+8)), 0, 8)))
	ap = ev | ao
V:
	bu = bt + -16
	if bu != 0 {
		bt = bu
		ao = ap
		X = X + 16
		goto U
	}
	bv = aE
	Y = f
W:
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(Y+8)), 0, 8)))
	if cc&ap == cc {
		by = Y
		goto X
	}
	bw = Y + 16
	bx = bv + -16
	if bx != 0 {
		bv = bx
		Y = bw
		goto W
	}
	by = bw
X:
	r = ap
	n = by
T:
	if n == aF {
		aa = F
		H = f
		ab = n
		goto f
	}
	bz = n + 16
	if bz == aF {
		aa = F
		H = f
		ab = n
		goto f
	}
	G = n
	Z = bz
Y:
	bA = Z + 8
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	if cd&r == cd {
		aG = G
		goto Z
	}
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = ew
	ex = *J(p.Add(a, u(bA)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G+8)), 0, 8))) = ex
	aG = G + 16
Z:
	bB = Z + 16
	if bB != aF {
		G = aG
		Z = bB
		goto Y
	}
	c7 = *I(p.Add(a, v(u(E))+8))
	c8 = *I(p.Add(a, v(u(E))+4))
	aa = c7
	H = c8
	ab = aG
f:
	if ab == H+aa<<4 {
		aH = aa
		goto aa
	}
	bC = (ab - H) >> 4
	*I(p.Add(a, v(u(E))+8)) = bC
	aH = bC
aa:
	if r == an {
		ce = an
		goto ab
	}
	if aH != 0 {
		an = r
		F = aH
		f = H
		cb = r
		goto S
	}
	ce = r
ab:
	aP = ce
R:
	if l1+144 == b+24 {
		goto ac
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 4)))
	if c9 == 0 {
		goto ad
	}
	*I(p.Add(a, v(u(l1))+152)) = 0
ad:
	ey = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l1))+144)) = ey
	ez = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8))) = ez
ac:
	da = *I(p.Add(a, v(u(l1))+32))
	eA = *J(p.Add(a, base.MemoryEA(m, v(u(da)), 16, 8)))
	db = *I(p.Add(a, v(u(l1))+36))
	eB = *J(p.Add(a, base.MemoryEA(m, v(u(db)), 16, 8)))
	Fn25971(m, l2, eA&aP, eB&aP)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 344, 1))))
	if dd != 0 {
		goto g
	}
	de = *I(p.Add(a, u(l1)))
	if de != 1 {
		goto g
	}
	df = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(b))+28)) = l2
	*I(p.Add(a, v(u(b))+24)) = l1
	Fn25876(m, df, b+24)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(b))+28)) = l2
	*I(p.Add(a, v(u(b))+24)) = l1
	Fn25877(m, dh, b+24)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
g:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if aI == 0 {
		goto c
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if dj == 0 {
		goto c
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 244, 4)))
	if bD == 0 {
		goto c
	}
	Fn18677(m, b+84, l1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *I(p.Add(a, v(u(b))+84))
	dm = i(*S(p.Add(a, v(u(b))+95)))
	if dm < 0 {
		goto ae
	}
	bE = b + 84
af:
	*I(p.Add(a, v(u(b))+16)) = bE
	Fn18676(m, b+24, 9325024, b+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto h
	}
	do = *I(p.Add(a, v(u(b))+24))
	ac = i(*S(p.Add(a, v(u(b))+35)))
	dp = base.B2i32(ac < 0)
	if ac < 0 {
		goto ag
	}
	bF = b + 24
ah:
	dq = *I(p.Add(a, v(u(b))+28))
	if ac < 0 {
		goto ai
	}
	bG = ac
aj:
	dr = Fn9639(m, bD+56, bF, bG)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto ak
	}
	dB = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < dB {
		goto al
	}
	dC = *I(p.Add(a, v(u(b))+24))
	dD = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, dC, dD&2147483647)
	a = m.M
al:
	dE = i(*S(p.Add(a, v(u(b))+95)))
	if -1 < dE {
		goto c
	}
	dF = *I(p.Add(a, v(u(b))+84))
	dG = *I(p.Add(a, v(u(b))+92))
	Fn9018(m, dF, dG&2147483647)
	a = m.M
c:
	bH = *I(p.Add(a, v(u(l1))+80))
	if bH != 0 {
		goto am
	}
	aR = d(1)
an:
	bK = *I(p.Add(a, v(u(l1))+64))
	if bK == 0 {
		aS = aR
		goto ao
	}
	dN = *I(p.Add(a, v(u(l1))+60))
	dO = m.G1
	aK = dN
	bL = bK << 2
	ci = aR
ap:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dO+384)), 0, 4)))
	cf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = cf
	*J(p.Add(a, v(u(b))+24)) = cf
	eG = Fn19052(m, dQ, dP, b+24)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cj = base.F64_mul(ci, eG)
	bM = bL + -4
	if bM != 0 {
		aK = aK + 4
		bL = bM
		ci = cj
		goto ap
	}
	aS = cj
ao:
	aL = *I(p.Add(a, v(u(l0))+v(k[7])))
	if aL == 0 {
		goto b
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if dS == 0 {
		goto b
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 244, 4)))
	if bN == 0 {
		goto b
	}
	dT = *I(p.Add(a, v(u(l1))+64))
	dU = *I(p.Add(a, v(u(l1))+80))
	if u(dT+dU) < 2 {
		goto b
	}
	*D(p.Add(a, u(b))) = aS
	Fn18676(m, b+24, 1570540, b)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *I(p.Add(a, v(u(b))+24))
	ad = i(*S(p.Add(a, v(u(b))+35)))
	dX = base.B2i32(ad < 0)
	if ad < 0 {
		goto aq
	}
	bO = b + 24
ar:
	dY = *I(p.Add(a, v(u(b))+28))
	if ad < 0 {
		goto as
	}
	bP = ad
at:
	dZ = Fn9639(m, bN+56, bO, bP)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto au
	}
	d5 = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < d5 {
		goto b
	}
	d6 = *I(p.Add(a, v(u(b))+24))
	d7 = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, d6, d7&2147483647)
	a = m.M
b:
	d8 = Fn25878(m, l2, l1)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aQ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = aQ
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = aQ
	*J(p.Add(a, v(u(b))+44)) = aQ
	*I(p.Add(a, v(u(b))+40)) = d8
	*D(p.Add(a, v(u(b))+32)) = aS
	*I(p.Add(a, v(u(b))+24)) = l1
	*I(p.Add(a, v(u(b))+76)) = 0
	*J(p.Add(a, v(u(b))+68)) = 4294967295
	Fn25879(m, l2+300, b+24)
	a = m.M
	ea = m.ExcPending
	if ea == 0 {
		goto p
	}
a:
	return
m:
	aZ = aX
	goto n
q:
	cI = *I(p.Add(a, v(u(l1))+60))
	au = cI
	a2 = a1 << 2
	bQ = 0
av:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 188, 4)))
	ej = m.T0[cK].(func(*base.Module, i) j)(m, a3)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bR = ej | bQ
	a4 = a2 + -4
	if a4 != 0 {
		au = au + 4
		a2 = a4
		bQ = bR
		goto av
	}
	aN = bR
	goto r
ae:
	bE = dl
	goto af
h:
	dx = i(m.ExcTag)
	eD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dy = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 95, 1))))
	if -1 < dy {
		goto aw
	}
	dz = *I(p.Add(a, v(u(b))+84))
	dA = *I(p.Add(a, v(u(b))+92))
	Fn9018(m, dz, dA&2147483647)
	a = m.M
aw:
	{
		m.ExcTag = u(dx)
		m.ExcVals[0] = v(eD)
		m.ExcPending = 1
	}
	goto a
ak:
	dt = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	du = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < du {
		goto ax
	}
	dv = *I(p.Add(a, v(u(b))+24))
	dw = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, dv, dw&2147483647)
	a = m.M
ax:
	{
		m.ExcTag = u(dt)
		m.ExcVals[0] = v(eC)
		m.ExcPending = 1
	}
	goto h
ag:
	bF = do
	goto ah
ai:
	bG = dq
	goto aj
am:
	dH = *I(p.Add(a, v(u(l1))+76))
	dI = m.G1
	aJ = dH
	bI = bH << 2
	cg = d(1)
ay:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dI+384)), 0, 4)))
	dL = *I(p.Add(a, v(u(l1))+28))
	eF = Fn19052(m, dK, dJ, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	ch = base.F64_mul(cg, eF)
	bJ = bI + -4
	if bJ != 0 {
		aJ = aJ + 4
		bI = bJ
		cg = ch
		goto ay
	}
	aR = ch
	goto an
au:
	d1 = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < d2 {
		goto az
	}
	d3 = *I(p.Add(a, v(u(b))+24))
	d4 = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, d3, d4&2147483647)
	a = m.M
az:
	{
		m.ExcTag = u(d1)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto a
aq:
	bO = dW
	goto ar
as:
	bP = dY
	goto at
}
func Fn26265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, Q, c, r, R, f, T, l, y, q, U, z, V, W, n, X i
	var Y, Z, o, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var e, an, ao, A, ap, aq, ar, as, C, at, au, av, aw, D, s, ax i
	var ay, az, aA, aB, E, t, aC, aD, aE, aF, aG, aH, aI, aJ, aK, F i
	var aL, G, aM, aN, K, aO, aP, aQ, aR, aS, aT, L, aU, aV, aW, aX i
	var aY, N, aZ, a0, O, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, w, bk, bl, bm i
	var P, g, d, bn, bo, bp, bq, br, bs, bt, bu, bv, bw j
	_, _, _ = bg, bi, bk
	x = 0
	P = 0
	Q = m.G0
	c = Q - 4288
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4088)), 0, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4152, 4))) = x
	*J(p.Add(a, v(u(c))+v(k[8]))) = P
	*J(p.Add(a, v(u(c))+4080)) = P
	base.MemoryFill(m, c+4092, i(0), i(49))
	base.MemoryFill(m, c+4160, i(0), i(60))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 8))) = g
	r = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 2))) = h(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4272, 8))) = g
	*I(p.Add(a, v(u(c))+v(k[13]))) = c + 4216
	*J(p.Add(a, v(u(c))+v(k[14]))) = g
	*J(p.Add(a, v(u(c))+v(k[15]))) = g
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4280, 1))) = b(R)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3880)), 0, 1))) = b(r)
	*I(p.Add(a, v(u(c))+3944)) = r
	*J(p.Add(a, v(u(c))+3936)) = g
	*J(p.Add(a, v(u(c))+3872)) = g
	base.MemoryFill(m, c+3884, i(0), i(49))
	base.MemoryFill(m, c+3952, i(0), i(60))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+4024)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+4032)), 0, 8))) = d
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+4040)), 0, 2))) = h(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+4052)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+4064)) = d
	*I(p.Add(a, v(u(c))+4012)) = c + 4008
	*J(p.Add(a, v(u(c))+4016)) = d
	*J(p.Add(a, v(u(c))+4044)) = d
	T = 1
	*B(p.Add(a, v(u(c))+4072)) = b(T)
	*I(p.Add(a, v(u(c))+3800)) = f
	*I(p.Add(a, v(u(c))+3788)) = f
	*J(p.Add(a, v(u(c))+3780)) = d
	*I(p.Add(a, v(u(c))+3772)) = f
	*J(p.Add(a, v(u(c))+3764)) = d
	*I(p.Add(a, v(u(c))+3756)) = f
	*J(p.Add(a, v(u(c))+3748)) = d
	*I(p.Add(a, v(u(c))+3740)) = f
	*J(p.Add(a, v(u(c))+3732)) = d
	*I(p.Add(a, v(u(c))+3724)) = f
	*J(p.Add(a, v(u(c))+3716)) = d
	*I(p.Add(a, v(u(c))+3708)) = f
	*J(p.Add(a, v(u(c))+3700)) = d
	*I(p.Add(a, v(u(c))+3692)) = f
	*J(p.Add(a, v(u(c))+3684)) = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+3776)) = l
	*I(p.Add(a, v(u(c))+3760)) = l
	*I(p.Add(a, v(u(c))+3744)) = l
	*I(p.Add(a, v(u(c))+3728)) = l
	*I(p.Add(a, v(u(c))+3712)) = l
	*I(p.Add(a, v(u(c))+3696)) = l
	*I(p.Add(a, v(u(c))+3680)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3812)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3820)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3848)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3856)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3864)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+3836)) = f
	*I(p.Add(a, v(u(c))+3796)) = c + 3792
	y = 14814388
	*I(p.Add(a, v(u(c))+3792)) = y
	*J(p.Add(a, v(u(c))+3804)) = d
	*I(p.Add(a, v(u(c))+3828)) = y
	*I(p.Add(a, v(u(c))+3832)) = c + 3828
	*J(p.Add(a, v(u(c))+3840)) = d
	*J(p.Add(a, v(u(c))+1104)) = d
	base.MemoryFill(m, c+136, i(0), i(36))
	base.MemoryFill(m, c+252, i(0), i(425))
	base.MemoryFill(m, c+680, i(0), i(421))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(c))+88)) = q
	base.MemoryFill(m, c+92, i(0), i(40))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 184, 4)))
	*I(p.Add(a, v(u(c))+132)) = U
	*I(p.Add(a, v(u(q))+184)) = c + 88
	*I(p.Add(a, v(u(c))+84)) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 332, 4)))
	if V != 0 {
		goto h
	}
	W = *I(p.Add(a, v(u(z))+196))
	n = Fn11138(m, c+72, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 204, 4)))
	o = Fn11138(m, c+60, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	ab = Fn46957(m, q, n, o, c+84)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aj {
		goto j
	}
	ak = *I(p.Add(a, u(o)))
	Fn9058(m, ak)
	a = m.M
j:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(n)))
	Fn9058(m, am)
	a = m.M
k:
	if ab != 0 {
		w = 1
		goto e
	}
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 324, 4)))
	*I(p.Add(a, v(u(c))+v(k[16]))) = an
	bp = *J(p.Add(a, v(u(e))+132))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 500, 4)))
	*I(p.Add(a, v(u(c))+v(k[17]))) = ao
	A = 0
	*B(p.Add(a, v(u(c))+72)) = b(A)
	*I(p.Add(a, v(u(c))+4080)) = A
	bq = *J(p.Add(a, v(u(e))+288))
	*J(p.Add(a, v(u(c))+v(k[18]))) = bq
	br = *J(p.Add(a, v(u(e))+280))
	*J(p.Add(a, v(u(c))+v(k[19]))) = br
	ap = *I(p.Add(a, v(u(e))+432))
	*I(p.Add(a, v(u(c))+v(k[20]))) = ap
	aq = *I(p.Add(a, v(u(e))+296))
	*I(p.Add(a, v(u(c))+v(k[21]))) = aq
	ar = *I(p.Add(a, v(u(e))+168))
	*I(p.Add(a, v(u(c))+4084)) = ar
	*J(p.Add(a, v(u(c))+v(k[22]))) = bp
	bs = *J(p.Add(a, v(u(e))+140))
	*J(p.Add(a, v(u(c))+v(k[23]))) = bs
	bt = *J(p.Add(a, v(u(e))+148))
	*J(p.Add(a, v(u(c))+v(k[24]))) = bt
	bu = *J(p.Add(a, v(u(e))+156))
	*J(p.Add(a, v(u(c))+v(k[25]))) = bu
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 4)))
	*I(p.Add(a, v(u(c))+v(k[26]))) = as
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 300, 4)))
	m.T0[au].(func(*base.Module, i, i))(m, C, c+4080)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, u(l2)))
	D = aw + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 344, 4))) = D
	*I(p.Add(a, v(u(l2))+340)) = D
	s = *I(p.Add(a, v(u(l2))+4))
	if s == 0 {
		goto f
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1706, 1))))
	if ax&1 == 0 {
		goto f
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 152, 4)))
	m.T0[az].(func(*base.Module, i))(m, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	aB = *I(p.Add(a, u(l1)))
	E = aB + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4))) = E
	*I(p.Add(a, v(u(l1))+340)) = E
	t = *I(p.Add(a, v(u(l1))+4))
	if t == 0 {
		goto g
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1706, 1))))
	if aC&1 == 0 {
		goto g
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 152, 4)))
	m.T0[aE].(func(*base.Module, i))(m, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
g:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1800, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 240, 4)))
	*I(p.Add(a, v(u(c))+4016)) = aH
	aI = *I(p.Add(a, v(u(c))+84))
	aJ = Fn27093(m, l0, aI, l2, c+3872, c+3680, c+136)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto l
	}
	F = 0
	Fn52178(m, 1736, F, F)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	w = 1
e:
	bk = Fn46843(m, c+88)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+136)) = c + 3804
	Fn20794(m, c+136)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	m.G0 = c + 4288
	return w
a:
	bf = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = Fn46843(m, c+88)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	bi = Fn23857(m, c+3680)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
c:
	return 0
d:
	ag = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ah {
		goto m
	}
	ai = *I(p.Add(a, u(n)))
	Fn9058(m, ai)
	a = m.M
m:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
i:
	ad = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ae {
		goto n
	}
	af = *I(p.Add(a, u(o)))
	Fn9058(m, af)
	a = m.M
n:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto d
l:
	bv = *J(p.Add(a, v(u(c))+v(k[27])))
	*J(p.Add(a, v(u(c))+3968)) = bv
	G = *I(p.Add(a, v(u(l2))+4))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 624, 4)))
	K = m.T0[aN].(func(*base.Module, i) i)(m, G)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(c))+84))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 32, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i) i)(m, K, aP, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	L = *I(p.Add(a, u(l1)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 328, 4)))
	if aS == aU {
		goto o
	}
	*I(p.Add(a, v(u(c))+48)) = 788738
	Fn52178(m, 1731, 0, c+48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
o:
	aW = *I(p.Add(a, v(u(L))+324))
	*I(p.Add(a, v(u(c))+4020)) = aW
	aX = Fn27113(m, l0, l1, c+3680, c+3872, c+72)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto p
	}
	N = 0
	Fn52178(m, 1736, N, N)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
p:
	a0 = i(*B(p.Add(a, v(u(c))+72)))
	if a0 != 0 {
		goto q
	}
	O = 0
	Fn52178(m, 1736, O, O)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
q:
	a2 = *I(p.Add(a, v(u(c))+v(k[21])))
	a3 = *I(p.Add(a, v(u(c))+3980))
	if a2 == a3 {
		goto r
	}
	*I(p.Add(a, v(u(c))+32)) = 887508
	Fn52178(m, 1731, 0, c+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
r:
	a5 = *I(p.Add(a, v(u(c))+v(k[20])))
	a6 = *I(p.Add(a, v(u(c))+3976))
	if a5 == a6 {
		goto s
	}
	*I(p.Add(a, v(u(c))+16)) = 846876
	Fn52178(m, 1731, 0, c+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
s:
	a8 = *I(p.Add(a, u(l1)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 168, 4)))
	ba = *I(p.Add(a, u(l2)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 168, 4)))
	if a9 == bb {
		goto t
	}
	*I(p.Add(a, u(c))) = 785439
	Fn52178(m, 1731, 0, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
t:
	bd = Fn26241(m, c+4080, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	w = bd
	goto e
}
func Fn26342(m *base.Module, l0 int32, l1 int32) int32 {
	var D u
	a := m.M
	var E, bi, c, ag, bj, ah, bk, ai, bl, bm, aj, ak, F, G, H, al i
	var am, an, K, ao, e, r, bn, ap, L, aq, N, bo, bp, bq, ar, br i
	var w, x, as, at, au, bs, O, av, aw, ax, bt, bu, ay, az, bv, bw i
	var bx, by, bz, P, bA, bB, bC, d, l, aA, aB, aC, bD, aD, g, f i
	var aE, aF, bE, bF, bG, aG, Q, y, bH, z, bI, aH, bJ, aI, aJ, bK i
	var bL, bM, bN, A, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, n i
	var bZ, b0, b1, b2, b3, b4, b5, b6, R, b7, b8, b9, ca, cb, cc, cd i
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aK, co, cp, cq, cr, aL i
	var cs, ct, aM, aN, cu, aO, T, aP, aQ, aR, cv, cw, aS, cx, V, cy i
	var o, h, aT, aU, cz, aV, W, aW, cA, aX, s, cB, aY, X, aZ, Y i
	var cC, cD, a0, a1, Z, a2, cE, aa, cF, cG, a3, t, cH, a4, ab, a5 i
	var ac, cI, cJ, cK, a6, ad, a7, ae, a8, af, a9, C i
	var q, ba, bb, bc, bd, be, bf, bg, bh, cL, cM, cN, cO, cP, cQ, cR j
	var cS, cT, cU, cV j
	_, _, _, _, _, _, _, _, _ = bj, bm, by, bI, cd, cA, cD, cG, cJ
	E = 0
	bi = m.G0
	c = bi - 176
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 1))) = b(E)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 8))) = 0
	*J(p.Add(a, v(u(c))+124)) = 17592186048512
	ag = 18399584
	*I(p.Add(a, v(u(c))+120)) = ag
	*I(p.Add(a, v(u(c))+116)) = ag
	*I(p.Add(a, v(u(c))+112)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = E
	*I(p.Add(a, v(u(c))+144)) = 4192
	bj = Fn9563(m, 17820816, 0)
	a = m.M
	ah = 17906692
	bk = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if bk&15 != 0 {
		goto l
	}
	ai = 0
	bl = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(4), 4))), base.Ui32(ai), base.Ui32(i(10))))
	if bl == ai {
		goto m
	}
l:
	bm = Fn9547(m, ah, 0)
	a = m.M
m:
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906097, 1))) = b(aj)
	ak = c + 48
	F = 14836496
	G = aj
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if H != 0 {
		goto o
	}
	if G&1 == 0 {
		goto e
	}
o:
	if H != 0 {
		an = F
		K = G
		ao = H
		goto p
	}
	al = 0
	am = *I(p.Add(a, k[28]))
	if am == al {
		goto e
	}
	an = 14836484
	K = al
	ao = am
p:
	e = ao
	r = 0
q:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if bn == 0 {
		goto r
	}
	ap = c + 40
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = q
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(L)
	*I(p.Add(a, u(ap))) = e
	*J(p.Add(a, v(u(c))+32)) = q
	*J(p.Add(a, v(u(c))+72)) = 2199023256064
	aq = 18399584
	*I(p.Add(a, v(u(c))+68)) = aq
	*I(p.Add(a, v(u(c))+64)) = aq
	*I(p.Add(a, v(u(c))+96)) = L
	*J(p.Add(a, v(u(c))+100)) = q
	*I(p.Add(a, v(u(c))+92)) = 4192
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(c))+32)) = N
	bo = Fn9478(m, N)
	a = m.M
	*I(p.Add(a, u(ak))) = L
	*I(p.Add(a, v(u(c))+36)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 32, 4)))
	ar = m.T0[bq].(func(*base.Module, i, i, i) i)(m, 15078284, N, 1011898)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	w = c + 112
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x == 0 {
		goto f
	}
	as = x + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = as
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	au = 0
	*I(p.Add(a, u(x))) = au
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4))) = bs - as
	if at == au {
		goto f
	}
	O = at
s:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn9058(m, O)
	a = m.M
	if av != 0 {
		O = av
		goto s
	}
f:
	ba = 0
	aw = K & 1
	if aw != 0 {
		goto t
	}
	bb = ba
u:
	if ar != 0 {
		goto v
	}
	bc = 2
w:
	ax = r & 1
	if ax != 0 {
		goto x
	}
	bd = bc
y:
	be = 4294967296
	if aw != 0 {
		goto z
	}
	bf = 0
A:
	if ar != 0 {
		goto B
	}
	bg = 4294967296
C:
	if ax != 0 {
		goto D
	}
	bh = bg
E:
	*J(p.Add(a, v(u(c))+24)) = bd | bh
	cL = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = cL
	bt = Fn26343(m, c+112, c+32, l0, l1, c+8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto F
	}
	ay = 4
G:
	*I(p.Add(a, v(u(c))+48)) = ay
	az = 0
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+44)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = c + 32
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 17906100, 4)))
	bw = Fn26319(m, bv, c+164)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto H
	}
	o = r
	h = 10
b:
	aT = *I(p.Add(a, v(u(c))+60))
	if aT == 0 {
		goto I
	}
	aU = 0
	*I(p.Add(a, v(u(c))+60)) = aU
	cz = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+72)) = cz
	*I(p.Add(a, v(u(c))+84)) = aU
	aV = 18399584
	*I(p.Add(a, v(u(c))+68)) = aV
	*I(p.Add(a, v(u(c))+64)) = aV
	W = aT
J:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9058(m, W)
	a = m.M
	if aW != 0 {
		W = aW
		goto J
	}
I:
	switch h + -9 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	if h != 0 {
		goto M
	}
K:
	e = e + 56
	r = o
	goto q
c:
	m.G0 = c + 176
	return C
N:
	ae = 0
	a8 = *I(p.Add(a, v(u(c))+112))
	if a8 == ae {
		C = ae
		goto c
	}
	af = a8
O:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn9058(m, af)
	a = m.M
	if a9 != 0 {
		af = a9
		goto O
	}
	C = ae
	goto c
P:
	cK = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	if a6 == 0 {
		goto Q
	}
	ad = a6
R:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	Fn9058(m, ad)
	a = m.M
	if a7 != 0 {
		ad = a7
		goto R
	}
Q:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	return 0
e:
	cG = Fn9550(m, 17906692)
	a = m.M
	a3 = 17820816
S:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	a4 = 0
	ab = t & 2147483647
	if ab == 1 {
		goto T
	}
	a5 = t + -1
U:
	if ab == 2147483647 {
		goto V
	}
	ac = a5
W:
	cI = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, a3, i(0), 4))), base.Ui32(t), base.Ui32(ac)))
	if t != cI {
		goto S
	}
	if ac != 0 {
		goto g
	}
	if cH != 0 {
		goto X
	}
	if -1 < t {
		goto g
	}
X:
	cJ = Fn9368(m, a3, ab)
	a = m.M
g:
	goto N
M:
	cE = *I(p.Add(a, v(u(c))+112))
	aa = cE
Y:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, aa)
	a = m.M
	aa = cF
	goto Y
L:
	cA = Fn9550(m, 17906692)
	a = m.M
	aX = 17820816
Z:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	aY = 0
	X = s & 2147483647
	if X == 1 {
		goto aa
	}
	aZ = s + -1
ab:
	if X == 2147483647 {
		goto ac
	}
	Y = aZ
ad:
	cC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aX, i(0), 4))), base.Ui32(s), base.Ui32(Y)))
	if s != cC {
		goto Z
	}
	if Y != 0 {
		goto h
	}
	if cB != 0 {
		goto ae
	}
	if -1 < s {
		goto h
	}
ae:
	cD = Fn9368(m, aX, X)
	a = m.M
h:
	a0 = 1
	a1 = *I(p.Add(a, v(u(c))+112))
	if a1 == 0 {
		C = a0
		goto c
	}
	Z = a1
af:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	Fn9058(m, Z)
	a = m.M
	if a2 != 0 {
		Z = a2
		goto af
	}
	C = a0
	goto c
ag:
	aQ = 0
	if base.B2i32(R != aQ)|aL == aQ {
		goto ah
	}
	if aL != 0 {
		goto ai
	}
	aR = 0
aj:
	o = n
	h = aR
	goto b
a:
	ct = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if aM == 0 {
		goto ak
	}
	aN = 0
	*I(p.Add(a, v(u(c))+60)) = aN
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*I(p.Add(a, v(u(c))+72)) = cu
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = aN
	aO = 18399584
	*I(p.Add(a, v(u(c))+68)) = aO
	*I(p.Add(a, v(u(c))+64)) = aO
	T = aM
al:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, T)
	a = m.M
	if aP != 0 {
		T = aP
		goto al
	}
ak:
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto P
am:
	bU = i(*S(p.Add(a, v(u(c))+163)))
	if -1 < bU {
		goto an
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bW = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
an:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 1))))
	if bX&16 == 0 {
		n = r
		goto ao
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	n = base.B2i32(bY == 32) | r
ao:
	bZ = *I(p.Add(a, v(u(e))+8))
	b0 = *I(p.Add(a, k[29]))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 32, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, i, i) i)(m, 15078284, bZ, 287925)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *I(p.Add(a, v(u(e))+8))
	b5 = *I(p.Add(a, k[29]))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 32, 4)))
	R = m.T0[b6].(func(*base.Module, i, i, i) i)(m, 15078284, b4, 866771)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(e))+8))
	b9 = *I(p.Add(a, k[29]))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 32, 4)))
	cb = m.T0[ca].(func(*base.Module, i, i, i) i)(m, 15078284, b8, 1007706)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if b2 != 0 {
		goto ap
	}
	if R == 0 {
		goto d
	}
	cd = 0
	ce = i(*B(p.Add(a, k[30])))
	cf = i(*B(p.Add(a, k[31])))
	if (ce|cf)&1 != 0 {
		goto i
	}
d:
	aK = 10
	co = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if co != 4 {
		o = n
		h = aK
		goto b
	}
	cp = Fn26340(m, d)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		o = n
		h = aK
		goto b
	}
	cr = *I(p.Add(a, v(u(e))+8))
	aL = Fn26341(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ag
r:
	F = an + 4
	G = K
	goto n
t:
	bb = 2
	goto u
v:
	bc = bb
	goto w
x:
	bd = ba
	goto y
z:
	bf = be
	goto A
B:
	bg = bf
	goto C
D:
	bh = be
	goto E
F:
	ay = 32
	goto G
H:
	by = 0
	bz = *I(p.Add(a, k[32]))
	P = *I(p.Add(a, k[33]))
	if u(bz-P) < 80 {
		goto aq
	}
	*I(p.Add(a, k[33])) = P + 80
	d = P
ar:
	if d == 0 {
		goto as
	}
	l = *I(p.Add(a, v(u(c))+164))
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = cM
	aA = 8
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(l+aA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aA)), 0, 8))) = cN
	aB = 16
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(l+aB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aB)), 0, 8))) = cO
	aC = 24
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aC)), 0, 4))) = bD
	aD = 28
	g = d + aD
	f = l + aD
	aE = 0
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = cP
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = cQ
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8))) = cR
	aF = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(g))+16)) = aF
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))) = b(bE)
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = bF
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))) = bG
	aG = 18399584
	*I(p.Add(a, v(u(f))+4)) = aG
	*I(p.Add(a, v(u(f))+12)) = aF
	*I(p.Add(a, v(u(f))+24)) = aE
	*I(p.Add(a, u(f))) = aE
	*I(p.Add(a, v(u(f))+8)) = aG
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 8))) = cS
as:
	Q = 0
	y = *I(p.Add(a, k[34]))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	z = *I(p.Add(a, v(u(y))+4))
	bI = base.B2i32(z < Q)
	if z < Q {
		goto at
	}
	aH = y + 8
au:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if z < Q {
		goto av
	}
	aI = z
aw:
	aJ = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aH+aI<<(uint(aJ)%32)+-4)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+20)) = d
	bK = *I(p.Add(a, u(e)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK<<(uint(aJ)%32)+i(k[35]))), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	A = Fn9782(m, c+152, bM, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn26344(m, c+168, bL, A, A, c+20)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto ax
	}
	goto am
aq:
	bA = Fn52150(m, 17906052, 80)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		d = bA
		goto ar
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aH = bH
	goto au
av:
	aI = bJ
	goto aw
ax:
	bQ = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if -1 < bR {
		goto ay
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bT = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
ay:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
i:
	if cb != 0 {
		goto j
	}
	cg = i(*B(p.Add(a, k[30])))
	if cg != 0 {
		goto j
	}
	ch = 0
	ci = i(*B(p.Add(a, k[31])))
	if ci&1 == ch {
		goto d
	}
j:
	cj = *I(p.Add(a, v(u(e))+8))
	ck = *I(p.Add(a, k[29]))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 32, 4)))
	cm = m.T0[cl].(func(*base.Module, i, i, i) i)(m, 15078284, cj, 765173)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		o = n
		h = 9
		goto b
	}
	goto d
ap:
	if R == 0 {
		goto d
	}
	goto i
ah:
	cv = i(*B(p.Add(a, v(u(d))+16)))
	if cv&12 == 0 {
		goto az
	}
	cw = *I(p.Add(a, v(u(d))+12))
	if cw != 0 {
		goto aA
	}
	*I(p.Add(a, k[36])) = d
	V = d
k:
	cy = 0
	*I(p.Add(a, k[37])) = V
	o = n
	h = cy
	goto b
ai:
	aR = 10
	goto aj
aA:
	*I(p.Add(a, k[36])) = d
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(d))+20)) = cx + 2
	V = d
	goto k
az:
	aS = 0
	*I(p.Add(a, k[36])) = aS
	V = aS
	goto k
aa:
	aZ = aY
	goto ab
ac:
	Y = aY
	goto ad
T:
	a5 = a4
	goto U
V:
	ac = a4
	goto W
}
func Fn26527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aX, c, aY, d, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, y i
	var V, W, ba, bb, X, r, bc, bd, be, Y, Z, aa, ab, bf, bg, bh i
	var bi, bj, bk, ac, bl, ad, ae, bm, bn, bo, bp, af, bq, br, bs, bt i
	var bu, bv, bw, bx, by, ag, bz, ah, ai, z, bA, bB, bC, bD, bE, aj i
	var bF, bG, ak, bH, bI, bJ, al, bK, bL, bM, bN, am, bO, bP, bQ, bR i
	var bS, bT, bU, bV, bW, A, bX, an, bY, bZ, b0, b1, b2, ao, b3, b4 i
	var b5, b6, b7, b8, b9, ap, ca, cb, cc, cd, C, ce, cf, aq, ar, D i
	var cg, as, ch, ci, cj, ck, E, F, s, at, G, cl, au, cm, av, aw i
	var cn, co, cp, H, o, t, g, cq, cr, ax, ay, cs, ct, cu, h, az i
	var cv, cw, cx, K, aA, aB, cy, L, N, cz, cA, aC, cB, l, cC, cD i
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aD, cS i
	var cT, aE, aF, cU, cV, O, aG, n, cW, cX, aH, cY, cZ, c0, q, c1 i
	var c2, aI, aJ, aK, P, Q, c3, c4, c5, c6, c7, c8, c9, da, db, dc i
	var w, aL, dd, de, df, dg, aM, dh, di, R, f, aN, dj, S, dk, dl i
	var dm, x, aO, dn, do, dp, aP, dq, dr, ds, dt, aQ, T, du, dv, dw i
	var dx, U, dy, dz, aR, aS, dA, aT, dB, dC, dD, dE, e i
	var dF, aU, aV, aW, dG, dH j
	_, _ = cc, dr
	aX = m.G0
	c = aX - 80
	m.G0 = c
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = d
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 116, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 6 {
		goto g
	}
	a3 = *I(p.Add(a, u(d)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 196, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto g
	}
	a7 = *I(p.Add(a, u(d)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 132, 4)))
	dF = m.T0[a8].(func(*base.Module, i) j)(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	y = base.I32_wrap_i64(dF)
	if y == 0 {
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if V == W {
		ab = 0
		goto o
	}
	ba = *I(p.Add(a, u(l4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	X = 0
	r = V
p:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ba+bb<<2+i(u(r)>>6)&67108860)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+r&255<<2)), 0, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 109, 1))))
	Y = 1
	Z = X + (be ^ Y)
	aa = r + Y
	if W != aa {
		X = Z
		r = aa
		goto p
	}
	ab = Z
o:
	if u(y) <= u(ab) {
		goto q
	}
n:
	bf = *I(p.Add(a, u(d)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 184, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4324, 4)))
	*I(p.Add(a, v(u(c))+4)) = bj
	*I(p.Add(a, u(c))) = bh
	Fn52178(m, 1054, 0, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 80
	return e
g:
	bn = Fn23985(m, l0, d, l4, c+72, c+68, c+64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		e = 1
		goto b
	}
	bp = *I(p.Add(a, v(u(c))+72))
	if bp == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+60)) = 0
	af = 1
	bq = *I(p.Add(a, v(u(c))+64))
	if bq != af {
		goto h
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 103, 1))))
	if br != 0 {
		goto h
	}
	bs = *I(p.Add(a, v(u(l3))+12))
	bt = *I(p.Add(a, u(d)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 44, 4)))
	bv = m.T0[bu].(func(*base.Module, i, i, i) i)(m, d, l0, bs)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		e = 1
		goto b
	}
h:
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 116, 4)))
	ag = m.T0[by].(func(*base.Module, i) i)(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ag == 13 {
		goto r
	}
	if (l5|l6)&base.B2i32(ag == 1) == 0 {
		A = af
		goto i
	}
r:
	ah = 1
	ai = 0
	z = Fn23984(m, l0, d, l2, ai, c+60, 2, ah, ai)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 72, 4)))
	if bC == 3 {
		e = ah
		goto b
	}
	if 2 <= u(z) {
		goto s
	}
	A = 1
i:
	bX = *I(p.Add(a, v(u(l3))+12))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 280, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i) i)(m, an)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, v(u(c))+72))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 280, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, ao)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b0 == b5 {
		goto t
	}
	*I(p.Add(a, v(u(c))+36)) = 0
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 76, 4)))
	*I(p.Add(a, v(u(c))+40)) = b8
	b9 = *I(p.Add(a, v(u(l3))+12))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	aU = 4294967692
	*J(p.Add(a, v(u(c))+52)) = aU
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 300, 4)))
	*J(p.Add(a, v(u(c))+8)) = aU
	cc = m.T0[cb].(func(*base.Module, i, i, i, i) i)(m, ap, c+8, 7, c+36)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
t:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 1))) = b(C)
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cf = *I(p.Add(a, v(u(c))+68))
	aq = 2
	ar = ce + cf<<(uint(aq)%32)
	*I(p.Add(a, v(u(l3))+12)) = ar
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 92, 4)))
	*I(p.Add(a, v(u(D))+92)) = cg + C
	as = 0
	ch = *I(p.Add(a, v(u(c))+64))
	if A^C|base.B2i32(ch != aq) != 0 {
		e = as
		goto b
	}
	ci = *I(p.Add(a, v(u(D))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4))) = ci
	e = as
	goto b
a:
	return 0
q:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 1))) = b(ac)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ad = bl + y<<2 + -4
	*I(p.Add(a, v(u(l3))+12)) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 92, 4)))
	*I(p.Add(a, v(u(ae))+92)) = bm + ac
	e = 0
	goto b
e:
	*I(p.Add(a, v(u(c))+68)) = 0
	*I(p.Add(a, v(u(c))+52)) = l4
	H = c + 36
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	aV = 32
	aW = base.I64_extend_i32_u(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = base.I64_extend_i32_u(t)<<(uint(aV)%64) | aW
	g = *I(p.Add(a, v(u(o))+4))
	*J(p.Add(a, u(H))) = base.I64_extend_i32_u(g)<<(uint(aV)%64) | aW
	if g == t {
		goto j
	}
	cq = *I(p.Add(a, u(o)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	ax = 2
	ay = cq + cr<<(uint(ax)%32)
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(g)>>6)&67108860)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs+g&255<<(uint(ax)%32))), 0, 4)))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 109, 1))))
	if cu != 1 {
		K = g
		goto f
	}
	h = g + 1
u:
	if t == h {
		goto v
	}
	az = 1
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(h)>>6)&67108860)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv+h&255<<2)), 0, 4)))
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(cw)), 109, 1))))
	if cx != az {
		goto w
	}
	h = h + az
	goto u
c:
	if l6 != 0 {
		goto e
	}
	cj = *I(p.Add(a, v(u(l0))+1756))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 52, 4)))
	E = 1052
	F = 0
	s = -40
x:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[38]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[39]))), 0, 4)))
	if E < G {
		goto k
	}
	if at+G <= E {
		goto k
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 4, 4)))
	au = 2
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl+(E-G)<<(uint(au)%32)+F<<(uint(au)%32))), 0, 4)))
	aw = cm
y:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4)))
	co = *I(p.Add(a, v(u(l0))+v(k[40])))
	*I(p.Add(a, v(u(c))+20)) = co
	*I(p.Add(a, v(u(c))+16)) = cn
	Fn25222(m, l0, 1, 1052, aw, c+16)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto e
s:
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 14776696, 4)))
	bE = *I(p.Add(a, v(u(c))+72))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 116, 4)))
	ak = m.T0[bG].(func(*base.Module, i) i)(m, aj)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if z == bD {
		goto z
	}
	if ak != 1 {
		goto c
	}
	bI = *I(p.Add(a, v(u(c))+72))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 156, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 100, 4)))
	bM = m.T0[bL].(func(*base.Module, i, i) i)(m, al, z)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto c
	}
A:
	A = 0
	goto i
z:
	if ak != 13 {
		goto c
	}
	am = *I(p.Add(a, v(u(c))+60))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 116, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, am)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 13 {
		goto c
	}
	bS = *I(p.Add(a, v(u(c))+72))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 160, 4)))
	bV = *I(p.Add(a, v(u(c))+60))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 160, 4)))
	if bU != bW {
		goto c
	}
	goto A
B:
	aw = 433701
	goto y
k:
	av = s + 4
	if av != 0 {
		F = at + F
		s = av
		goto x
	}
	goto B
C:
	aA = *I(p.Add(a, v(u(c))+40))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if aA == aB {
		aI = aB
		goto l
	}
	cy = *I(p.Add(a, v(u(c))+36))
	L = cy
	N = aA
D:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	aC = 2
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cz+cA<<(uint(aC)%32)+i(u(N)>>6)&67108860)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(cB+N&255<<(uint(aC)%32))), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 116, 4)))
	cE = m.T0[cD].(func(*base.Module, i) i)(m, l)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 13 {
		goto d
	}
	cG = *I(p.Add(a, u(l)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 664, 4)))
	cI = m.T0[cH].(func(*base.Module, i) i)(m, l)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 1 {
		goto d
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 432, 4)))
	if cL != 2 {
		goto d
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	cO = *I(p.Add(a, u(d)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 80, 4)))
	cQ = m.T0[cP].(func(*base.Module, i, i, i) i)(m, d, cN, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto d
	}
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 1))) = b(aD)
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cT = *I(p.Add(a, v(u(c))+68))
	aE = cS + cT<<2
	*I(p.Add(a, v(u(l3))+12)) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 92, 4)))
	*I(p.Add(a, v(u(aF))+92)) = cU + aD
	e = 0
	goto b
j:
	goto C
f:
	*I(p.Add(a, v(u(H))+4)) = K
	goto j
w:
	K = h + 0
	goto f
v:
	K = t
	goto f
l:
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 1))) = b(aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 76, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 495, 1))))
	if l5 == aJ {
		goto E
	}
	c3 = 1
	*B(p.Add(a, v(u(P))+495)) = b(c3)
E:
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 103, 1))))
	if c4 != 1 {
		goto F
	}
	*B(p.Add(a, v(u(P))+495)) = b(Q)
	R = aK
	f = d
	aN = aI
G:
	dj = *I(p.Add(a, v(u(l4))+4))
	S = 0
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 1168, 4)))
	if dk == S {
		x = S
		goto m
	}
	dl = i(*B(p.Add(a, v(u(R))+96)))
	if dl != 0 {
		x = S
		goto m
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 111, 1))))
	x = i(u(dm&2) >> 1)
m:
	aO = aN - dj
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 188, 4)))
	dG = m.T0[do].(func(*base.Module, i) j)(m, f)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if x != 0 {
		goto H
	}
	if dG&-2305843009213693953 == 0 {
		T = f
		goto I
	}
H:
	aP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 109, 1))) = b(aP)
	dq = *I(p.Add(a, v(u(f))+92))
	*I(p.Add(a, v(u(f))+92)) = dq + aP
	dr = Fn9897(m, l4, c+76)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aQ = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(dt+aO<<2)), 0, 4))) = aQ
	T = aQ
I:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 116, 4)))
	dw = m.T0[dv].(func(*base.Module, i) i)(m, T)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(c))+76))
	if dw != 3 {
		goto J
	}
	dy = *I(p.Add(a, u(l4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	aR = 2
	aS = *I(p.Add(a, v(u(l4))+4))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dy+dz<<(uint(aR)%32)+i(u(aS)>>6)&67108860)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 172, 4))) = dA + aS&255<<(uint(aR)%32)
J:
	aT = 0
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 188, 4)))
	dH = m.T0[dC].(func(*base.Module, i) j)(m, U)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if (x^-1)&base.B2i32(dH&-2305843009213693953 == 0) != 0 {
		e = aT
		goto b
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l3))+12)) = dE + aO<<2
	e = aT
	goto b
K:
	aI = q
	goto l
d:
	cV = *I(p.Add(a, v(u(c))+40))
	O = *I(p.Add(a, v(u(c))+36))
	aG = *I(p.Add(a, v(u(c))+48))
	n = cV + 1
L:
	if aG != n {
		goto M
	}
	q = aG
N:
	c1 = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(c))+68)) = c1 + 1
	*I(p.Add(a, v(u(c))+40)) = q
	c2 = *I(p.Add(a, v(u(l4))+8))
	if q != c2 {
		L = O
		N = q
		goto D
	}
	goto K
O:
	q = n
	goto N
M:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	aH = 2
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cW+cX<<(uint(aH)%32)+i(u(n)>>6)&67108860)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY+n&255<<(uint(aH)%32))), 0, 4)))
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cZ)), 109, 1))))
	if c0 != 0 {
		n = n + 1
		goto L
	}
	goto O
F:
	c5 = *I(p.Add(a, v(u(l3))+12))
	c6 = *I(p.Add(a, u(d)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 44, 4)))
	c8 = m.T0[c7].(func(*base.Module, i, i, i) i)(m, d, l0, c5)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		da = *I(p.Add(a, v(u(l0))+1024))
		db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 76, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(db)), 495, 1))) = b(Q)
		e = 1
		goto b
	}
	dc = *I(p.Add(a, v(u(l3))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	*I(p.Add(a, v(u(c))+76)) = w
	aL = 1
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 544, 4)))
	df = m.T0[de].(func(*base.Module, i, i) i)(m, w, aL)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+1024))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 76, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 495, 1))) = b(Q)
	if df != 0 {
		e = aL
		goto b
	}
	di = *I(p.Add(a, v(u(l4))+8))
	R = aM
	f = w
	aN = di
	goto G
}
func Fn26689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, aJ, c, x, ac, aK, aL, aM, aN, ad, ae, af, ag, aO, aP, ah i
	var aQ, ai, aR, aj, aS, aT, ak, aU, aV, f, aW, aX, aY, aZ, y, a0 i
	var al, am, a1, a2, a3, an, o, ao, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, ap, bh, N, O, aq, bi, ar, z, g, q, bj i
	var P, bk, Q, bl, bm, bn, bo, bp, bq, br, bs, bt, A, C, as, at i
	var au, E, bu, bv, bw, e, r, s, t, av, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, aw, bG, bH, bI, bJ, bK, bL, bM, R, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, ax, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc, cd, S, ce, cf, cg, ch, ay, ci, cj i
	var ck, az, l, F, cl, cm, cn, T, W, co, cp, cq, cr, G, X, cs i
	var ct, cu, aA, cv, cw, cx, Y, cy, cz, cA, cB, aB, cC, cD, cE, aC i
	var n, K, cF, cG, cH, Z, aa, cI, cJ, cK, cL, aD, ab, cM, cN, cO i
	var aE, cP, cQ, cR, cS, cT, aF, cU, cV, cW, cX, L i
	var cY, cZ, c0, aG, c1, c2, c3, c4, c5, aH, c6, aI, c7, c8, c9, da j
	var db, dc j
	var dd, de d
	_, _, _, _ = cq, cK, c0, c7
	w = 0
	aJ = m.G0
	c = aJ - 32
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA32(m, u(l1), 1024, 1028)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 16, 20))) = x
	ac = *I(p.Add(a, base.MemoryEA32(m, u(x), 64, 68)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 24, 28))) = 9976000
	*I(p.Add(a, base.MemoryEA32(m, u(c), 28, 32))) = w
	*I(p.Add(a, v(u(c))+12)) = 9976296
	*J(p.Add(a, v(u(c))+16)) = 0
	aK = *I(p.Add(a, v(u(x))+4))
	aL = *I(p.Add(a, base.MemoryEA32(m, 0, 14770592, 14770596)))
	if aK|aL != 0 {
		f = w
		goto c
	}
	aM = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 6321, 6322))))
	if aM != 0 {
		f = 0
		goto c
	}
	aN = *I(p.Add(a, v(u(l1))+v(k[41])))
	if aN != 0 {
		f = 0
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA32(m, u(x), 1172, 1176)))
	if ad != 0 {
		goto m
	}
	ae = 0
	af = *I(p.Add(a, v(u(l1))+1868))
	if af == ae {
		f = ae
		goto c
	}
	ag = 0
	aO = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6340, 6344)))
	if aO == ag {
		ah = af
		goto g
	}
	f = ag
c:
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA32(m, u(aW), 48, 52)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		o = w
		goto d
	}
	y = *I(p.Add(a, v(u(l0))+16))
	a0 = i(*B(p.Add(a, base.MemoryEA32(m, u(y), 1042, 1043))))
	if a0 != 1 {
		goto n
	}
	al = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6944, 6948)))
	if al == 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+28)) = al
o:
	*I(p.Add(a, v(u(l1))+v(k[4]))) = c + 24
	am = 1
	a1 = *I(p.Add(a, v(u(y))+4))
	if a1 != 4 {
		o = am
		goto d
	}
	a2 = *I(p.Add(a, v(u(y))+52))
	*I(p.Add(a, v(u(y))+52)) = a2 | 65536
	o = am
d:
	ao = *I(p.Add(a, u(l0)))
	a4 = i(*B(p.Add(a, v(u(l0))+9)))
	if a4 != 0 {
		goto p
	}
	a5 = *I(p.Add(a, base.MemoryEA32(m, u(ao), 4, 8)))
	a6 = m.T0[a5].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto b
	}
e:
	bH = *I(p.Add(a, v(u(l0))+16))
	bI = Fn26683(m, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto b
	}
	bK = *I(p.Add(a, v(u(l0))+16))
	bL = 1
	*B(p.Add(a, base.MemoryEA32(m, u(bK), 1105, 1106))) = b(bL)
	bM = 0
	c5 = *J(p.Add(a, k[42]))
	*J(p.Add(a, base.MemoryEA32(m, u(l1), 4316, 4324))) = c5
	R = *I(p.Add(a, v(u(l1))+v(k[43])))
	if R == bM {
		goto q
	}
	bN = *I(p.Add(a, base.MemoryEA32(m, u(R), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA32(m, u(bN), 108, 112)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, R)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(bP))
q:
	aH = 0
	*J(p.Add(a, v(u(l1))+3104)) = aH
	*J(p.Add(a, base.MemoryEA32(m, u(l1+3112), 0, 8))) = aH
	*I(p.Add(a, base.MemoryEA32(m, u(l1), 6096, 6100))) = 0
	bR = *I(p.Add(a, u(l0)))
	bS = *I(p.Add(a, base.MemoryEA32(m, u(bR), 48, 52)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto r
	}
	bV = Fn23955(m, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto b
	}
r:
	bX = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 24, 25))))
	if bX != 0 {
		goto s
	}
	ax = *I(p.Add(a, v(u(l0))+16))
	bY = *I(p.Add(a, base.MemoryEA32(m, u(ax), 8, 12)))
	bZ = *I(p.Add(a, base.MemoryEA32(m, u(ax), 48, 52)))
	b0 = Fn23975(m, l1, bY, bZ, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto b
	}
s:
	b2 = *I(p.Add(a, u(l0)))
	b3 = *I(p.Add(a, base.MemoryEA32(m, u(b2), 68, 72)))
	b4 = m.T0[b3].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto b
	}
	b6 = *I(p.Add(a, v(u(l0))+12))
	if b6 == 0 {
		goto h
	}
	b7 = *I(p.Add(a, v(u(l0))+16))
	b8 = *I(p.Add(a, base.MemoryEA32(m, u(b7), 64, 68)))
	b9 = i(*B(p.Add(a, base.MemoryEA32(m, u(b8), 26, 27))))
	if b9 != 1 {
		goto h
	}
	c6 = *J(p.Add(a, v(u(l1))+2408))
	aI = 1
	*J(p.Add(a, v(u(l1))+2408)) = c6 + aI
	ca = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6208, 6212)))
	c7 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, ca&63*1680, i(17712648), 8))), base.Ui64(aI)))
h:
	if o == 0 {
		goto t
	}
	cb = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6944, 6948)))
	cc = *I(p.Add(a, base.MemoryEA32(m, u(cb), 4, 8)))
	*I(p.Add(a, v(u(l1))+v(k[4]))) = cc
t:
	cd = 0
	c8 = *J(p.Add(a, k[44]))
	*J(p.Add(a, v(u(l1))+v(k[45]))) = c8
	S = *I(p.Add(a, v(u(l1))+v(k[43])))
	if S == cd {
		goto u
	}
	ce = *I(p.Add(a, base.MemoryEA32(m, u(S), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA32(m, u(ce), 108, 112)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, S)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(cg))
u:
	ay = 0
	*I(p.Add(a, v(u(l1))+v(k[46]))) = ay
	ci = *I(p.Add(a, v(u(l0))+16))
	cj = *I(p.Add(a, base.MemoryEA32(m, u(ci), 64, 68)))
	Fn27414(m, cj, ay)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, base.MemoryEA32(m, u(az), 444, 448)))
	if l == 0 {
		T = az
		goto v
	}
	F = *I(p.Add(a, base.MemoryEA32(m, u(l), 4, 8)))
	if F == 0 {
		goto w
	}
	cl = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	Fn18610(m, l, cl)
	a = m.M
	cm = *I(p.Add(a, base.MemoryEA32(m, u(F), 4, 8)))
	Fn18610(m, l, cm)
	a = m.M
	Fn9018(m, F, 24)
	a = m.M
w:
	*I(p.Add(a, u(l))) = l + 4
	*J(p.Add(a, base.MemoryEA32(m, u(l), 4, 12))) = 0
	cn = *I(p.Add(a, v(u(l0))+16))
	T = cn
v:
	W = *I(p.Add(a, base.MemoryEA32(m, u(T), 1488, 1492)))
	if W == 0 {
		goto x
	}
	co = *I(p.Add(a, base.MemoryEA32(m, u(W), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA32(m, u(co), 0, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, W)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
x:
	G = 0
	*I(p.Add(a, v(u(T))+1488)) = G
	X = *I(p.Add(a, v(u(l0))+20))
	if X == G {
		goto y
	}
	cs = *I(p.Add(a, base.MemoryEA32(m, u(X), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA32(m, u(cs), 60, 64)))
	m.T0[ct].(func(*base.Module, i))(m, X)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
y:
	dd = *D(p.Add(a, v(u(l1))+3104))
	*D(p.Add(a, v(u(l1))+3064)) = dd
	c9 = *J(p.Add(a, v(u(l1))+3112))
	*J(p.Add(a, v(u(l1))+3072)) = c9
	da = *J(p.Add(a, v(u(l1))+v(k[47])))
	*J(p.Add(a, v(u(l1))+v(k[48]))) = da
	if f == 0 {
		L = G
		goto f
	}
	aA = *I(p.Add(a, v(u(l1))+v(k[41])))
	if aA == 0 {
		L = G
		goto f
	}
	cv = Fn27299(m, aA)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+v(k[41]))) = 0
	*I(p.Add(a, v(u(l1))+v(k[49]))) = cv
	L = 0
f:
	m.G0 = c + 32
	return L
g:
	aQ = *I(p.Add(a, v(u(l1))+v(k[49])))
	ai = Fn27297(m, l1, aQ, ah)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aj = 0
	*I(p.Add(a, v(u(l1))+v(k[49]))) = aj
	*I(p.Add(a, v(u(l1))+v(k[41]))) = ai
	if ai == aj {
		goto z
	}
	cY = *J(p.Add(a, v(u(l1))+2384))
	*J(p.Add(a, v(u(l1))+2384)) = cY + 1
	aS = *I(p.Add(a, v(u(l1))+v(k[50])))
	ak = aS&63*1680 + 17712608
A:
	aU = 0
	c0 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, ak, i(0), 8))), base.Ui64(j(1))))
	aV = *I(p.Add(a, v(u(l1))+v(k[41])))
	f = base.B2i32(aV != aU)
	goto c
m:
	aP = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6340, 6344)))
	if aP != 0 {
		f = 0
		goto c
	}
	ah = ad
	goto g
a:
	return 0
z:
	cZ = *J(p.Add(a, v(u(l1))+2392))
	*J(p.Add(a, v(u(l1))+2392)) = cZ + 1
	aT = *I(p.Add(a, v(u(l1))+v(k[50])))
	ak = aT&63*1680 + 17712616
	goto A
n:
	a3 = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 1434, 1435))))
	if a3&96 == 0 {
		o = w
		goto d
	}
	an = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6944, 6948)))
	if an == 0 {
		goto B
	}
	*I(p.Add(a, v(u(c))+16)) = an
B:
	*I(p.Add(a, v(u(l1))+v(k[4]))) = c + 12
	o = 1
	goto d
b:
	cx = 0
	db = *J(p.Add(a, k[44]))
	*J(p.Add(a, base.MemoryEA32(m, u(l1), 4316, 4324))) = db
	Y = *I(p.Add(a, v(u(l1))+v(k[43])))
	if Y == cx {
		goto C
	}
	cy = *I(p.Add(a, base.MemoryEA32(m, u(Y), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA32(m, u(cy), 108, 112)))
	cA = m.T0[cz].(func(*base.Module, i) i)(m, Y)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(cA))
C:
	aB = 0
	*I(p.Add(a, base.MemoryEA32(m, u(l1), 6096, 6100))) = aB
	cC = *I(p.Add(a, v(u(l0))+16))
	cD = *I(p.Add(a, base.MemoryEA32(m, u(cC), 64, 68)))
	Fn27414(m, cD, aB)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, base.MemoryEA32(m, u(aC), 444, 448)))
	if n == 0 {
		Z = aC
		goto D
	}
	K = *I(p.Add(a, base.MemoryEA32(m, u(n), 4, 8)))
	if K == 0 {
		goto E
	}
	cF = *I(p.Add(a, base.MemoryEA32(m, u(K), 0, 4)))
	Fn18610(m, n, cF)
	a = m.M
	cG = *I(p.Add(a, base.MemoryEA32(m, u(K), 4, 8)))
	Fn18610(m, n, cG)
	a = m.M
	Fn9018(m, K, 24)
	a = m.M
E:
	*I(p.Add(a, u(n))) = n + 4
	*J(p.Add(a, base.MemoryEA32(m, u(n), 4, 12))) = 0
	cH = *I(p.Add(a, v(u(l0))+16))
	Z = cH
D:
	aa = *I(p.Add(a, base.MemoryEA32(m, u(Z), 1488, 1492)))
	if aa == 0 {
		goto F
	}
	cI = *I(p.Add(a, base.MemoryEA32(m, u(aa), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA32(m, u(cI), 0, 4)))
	cK = m.T0[cJ].(func(*base.Module, i) i)(m, aa)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
F:
	aD = 0
	*I(p.Add(a, v(u(Z))+1488)) = aD
	ab = *I(p.Add(a, base.MemoryEA32(m, u(l0), 20, 24)))
	if ab == aD {
		goto G
	}
	cM = *I(p.Add(a, base.MemoryEA32(m, u(ab), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA32(m, u(cM), 52, 56)))
	m.T0[cN].(func(*base.Module, i, i))(m, ab, l1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(l0))+20))
	cP = *I(p.Add(a, base.MemoryEA32(m, u(aE), 0, 4)))
	cQ = *I(p.Add(a, base.MemoryEA32(m, u(cP), 60, 64)))
	m.T0[cQ].(func(*base.Module, i))(m, aE)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
G:
	if o == 0 {
		goto H
	}
	cS = *I(p.Add(a, base.MemoryEA32(m, u(l1), 6944, 6948)))
	cT = *I(p.Add(a, base.MemoryEA32(m, u(cS), 4, 8)))
	*I(p.Add(a, v(u(l1))+v(k[4]))) = cT
H:
	if f == 0 {
		goto i
	}
	aF = *I(p.Add(a, v(u(l1))+v(k[41])))
	if aF == 0 {
		goto i
	}
	cU = Fn27299(m, aF)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+v(k[41]))) = 0
	*I(p.Add(a, v(u(l1))+v(k[49]))) = cU
i:
	de = *D(p.Add(a, v(u(l1))+3104))
	*D(p.Add(a, v(u(l1))+3064)) = de
	dc = *J(p.Add(a, v(u(l1))+3112))
	*J(p.Add(a, v(u(l1))+3072)) = dc
	cW = *I(p.Add(a, base.MemoryEA32(m, u(l1), 8964, 8968)))
	cX = *I(p.Add(a, base.MemoryEA32(m, u(cW), 72, 76)))
	L = base.B2i32(cX == 3)
	goto f
p:
	a8 = *I(p.Add(a, base.MemoryEA32(m, u(ao), 16, 20)))
	m.T0[a8].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l0))+16))
	bb = *I(p.Add(a, base.MemoryEA32(m, u(ba), 8, 12)))
	bc = Fn23978(m, l1, bb, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto b
	}
	be = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 1395, 1396))))
	bf = *I(p.Add(a, v(u(l0))+16))
	bg = i(*B(p.Add(a, base.MemoryEA32(m, u(bf), 97, 98))))
	if be&1 == bg {
		goto I
	}
	ap = 0
	bh = *I(p.Add(a, v(u(l1))+36))
	N = *I(p.Add(a, v(u(l1))+28))
	if N < ap {
		goto J
	}
	O = N
K:
	if O == 0 {
		Q = ap
		goto j
	}
	aq = 0
	bi = *I(p.Add(a, v(u(l1))+32))
	if N < aq {
		goto L
	}
	ar = l1 + 32
M:
	z = *I(p.Add(a, base.MemoryEA32(m, u(ar+O<<2+-4), 0, 4)))
	if z == 0 {
		Q = aq
		goto j
	}
	g = *I(p.Add(a, base.MemoryEA32(m, u(l1), 8964, 8968)))
	aG = 0
	*J(p.Add(a, base.MemoryEA32(m, u(g), 608, 616))) = aG
	q = 0
	*B(p.Add(a, v(u(g))+76)) = b(q)
	*H(p.Add(a, v(u(g))+68)) = h(q)
	*J(p.Add(a, base.MemoryEA32(m, u(g+616), 0, 8))) = aG
	*I(p.Add(a, base.MemoryEA32(m, u(g+624), 0, 4))) = q
	*I(p.Add(a, v(u(g))+600)) = q
	*I(p.Add(a, v(u(g))+588)) = q
	*I(p.Add(a, v(u(g))+72)) = q
	bj = *I(p.Add(a, v(u(l1))+v(k[51])))
	Fn25212(m, bj, l1, 1615)
	a = m.M
	P = 1
	*B(p.Add(a, base.MemoryEA32(m, u(z), 0, 1))) = b(P)
	bk = *I(p.Add(a, base.MemoryEA32(m, u(z), 4, 8)))
	*I(p.Add(a, v(u(z))+4)) = bk + P
	Q = P
j:
	if Q != 0 {
		goto b
	}
I:
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, base.MemoryEA32(m, u(bl), 72, 76)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto b
	}
	bp = *I(p.Add(a, u(l0)))
	bq = *I(p.Add(a, base.MemoryEA32(m, u(bp), 60, 64)))
	br = m.T0[bq].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto b
	}
	bt = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 25, 26))))
	if bt != 1 {
		goto e
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA32(m, u(l1), 5884, 5888)))
	as = *I(p.Add(a, base.MemoryEA32(m, u(C), 16, 20)))
	if as == 3 {
		e = A
		r = A
		s = A
		t = A
		goto k
	}
	at = *I(p.Add(a, v(u(l1))+12))
	au = *I(p.Add(a, v(u(C))+8))
	if at != au {
		goto N
	}
	E = 0
	e = E
	r = E
	s = E
	t = E
k:
	av = *I(p.Add(a, v(u(l0))+20))
	bx = Fn27391(m, ac)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto l
	}
	bz = *I(p.Add(a, base.MemoryEA32(m, u(av), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA32(m, u(bz), 20, 24)))
	bB = m.T0[bA].(func(*base.Module, i, i, i, i) i)(m, av, l1, bx, ac)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto l
	}
	if bB == 0 {
		goto O
	}
	if e == 0 {
		goto b
	}
	c3 = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA32(m, u(e), 4, 12))) = c3
	bF = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA32(m, u(e), 16, 20))) = bF
	*I(p.Add(a, v(u(l1))+8)) = t
	*I(p.Add(a, v(u(l1))+20)) = r
	*I(p.Add(a, v(u(l1))+12)) = s
	goto b
J:
	O = bh
	goto K
L:
	ar = bi
	goto M
N:
	*I(p.Add(a, v(u(l1))+12)) = au
	bu = *I(p.Add(a, v(u(l1))+8))
	bv = *I(p.Add(a, v(u(C))+4))
	*I(p.Add(a, v(u(l1))+8)) = bv
	bw = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = as
	e = C
	r = bw
	s = at
	t = bu
	goto k
l:
	bD = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto P
	}
	c2 = *J(p.Add(a, base.MemoryEA32(m, u(l1), 8, 16)))
	*J(p.Add(a, base.MemoryEA32(m, u(e), 4, 12))) = c2
	bE = *I(p.Add(a, base.MemoryEA32(m, u(l1), 20, 24)))
	*I(p.Add(a, base.MemoryEA32(m, u(e), 16, 20))) = bE
	*I(p.Add(a, v(u(l1))+8)) = t
	*I(p.Add(a, v(u(l1))+20)) = r
	*I(p.Add(a, v(u(l1))+12)) = s
P:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto a
O:
	aw = 0
	*B(p.Add(a, v(u(l0))+25)) = b(aw)
	if e == aw {
		goto e
	}
	c4 = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA32(m, u(e), 4, 12))) = c4
	bG = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA32(m, u(e), 16, 20))) = bG
	*I(p.Add(a, v(u(l1))+8)) = t
	*I(p.Add(a, v(u(l1))+20)) = r
	*I(p.Add(a, v(u(l1))+12)) = s
	goto e
}
func Fn28847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, ac, A, ad, e, C, ae, af, h, ag, D, E, ah, ai, k i
	var aj, l, F, G, H, ak, K, L, N, n, f, O, al, am, an, ao i
	var ap, o, q, d, aq, P, g, c, ar, as, Q, r, s, t, at, w i
	var au, av, R, aw, ax, ay, T, az, U, aA, aB, V, W, aC, X, aD i
	var Y, aE, aF, aG, aH, aI, aJ, x, Z, aK, aL, aM i
	var y, z, aN, aa, aO j
	_ = aA
	ab = m.G0
	b = ab - 112
	m.G0 = b
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	A = *I(p.Add(a, u(l3)))
	ad = *I(p.Add(a, v(u(l3))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if C == 0 {
		h = A
		goto h
	}
	ae = m.T0[C].(func(*base.Module, i) i)(m, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = ae
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 0
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = ac
	*I(p.Add(a, v(u(b))+96)) = ad
	*I(p.Add(a, v(u(b))+92)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = e
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ag != 0 {
		goto i
	}
	D = e
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if E == 0 {
		goto k
	}
	m.T0[E].(func(*base.Module, i))(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto l
	}
k:
	*I(p.Add(a, v(u(b))+60)) = l1
	*I(p.Add(a, v(u(b))+52)) = l0
	*I(p.Add(a, v(u(b))+48)) = l0
	k = l0 + l1
	*I(p.Add(a, v(u(b))+56)) = k
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = 1099511627776
	*J(p.Add(a, v(u(b))+8)) = z
	*I(p.Add(a, v(u(b))+40)) = 2
	*J(p.Add(a, v(u(b))+32)) = z
	if l1 == 0 {
		f = l0
		goto d
	}
	aj = *I(p.Add(a, v(u(b))+48))
	l = 0
	F = l0
	G = aj
m:
	H = l0 + l
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	K = ak + -9
	if 23 < u(K) {
		goto e
	}
	if i(1)<<(uint(K)%32)&8388627 == 0 {
		goto e
	}
	L = 1
	N = F + L
	n = l + L
	if l1 != n {
		l = n
		F = N
		G = N
		goto m
	}
	*I(p.Add(a, v(u(b))+48)) = l0 + n
	Q = 1
n:
	r = l0
	s = k
	t = Q
f:
	*I(p.Add(a, v(u(b))+32)) = t
	*I(p.Add(a, v(u(b))+36)) = s - r
b:
	at = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+20)) = at
	aa = *J(p.Add(a, v(u(b))+32))
	w = base.I32_wrap_i64(aa)
	if w != 0 {
		goto o
	}
	au = *I(p.Add(a, v(u(b))+68))
	*I(p.Add(a, v(u(b))+68)) = 0
	V = au
p:
	W = b + 8
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Fn9058(m, aC)
	a = m.M
	X = *I(p.Add(a, v(u(W))+4))
	if X == 0 {
		goto q
	}
	Fn9018(m, X, 1)
	a = m.M
q:
	aD = *I(p.Add(a, v(u(b))+104))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	if Y == 0 {
		goto r
	}
	aE = *I(p.Add(a, v(u(b))+92))
	m.T0[Y].(func(*base.Module, i))(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto s
	}
r:
	aH = i(*S(p.Add(a, v(u(b))+91)))
	if -1 < aH {
		goto t
	}
	aI = *I(p.Add(a, v(u(b))+80))
	aJ = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
t:
	x = *I(p.Add(a, v(u(b))+68))
	Z = 0
	*I(p.Add(a, v(u(b))+68)) = Z
	if x == Z {
		goto u
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	m.T0[aL].(func(*base.Module, i))(m, x)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
u:
	m.G0 = b + 112
	return V
a:
	return 0
i:
	D = 9916788
	goto j
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ay = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = b + 8
	az = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	Fn9058(m, az)
	a = m.M
	U = *I(p.Add(a, v(u(T))+4))
	if U == 0 {
		goto v
	}
	Fn9018(m, U, 1)
	a = m.M
v:
	aA = Fn28849(m, b+64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
d:
	O = 1
	if f == k {
		Q = O
		goto n
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if al == 0 {
		r = l0
		s = f
		t = O
		goto f
	}
	Fn28848(m, b+8, b+48, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto w
	}
	ap = *I(p.Add(a, v(u(b))+32))
	if ap != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(b))+48))
	q = *I(p.Add(a, v(u(b))+56))
	if o == q {
		c = o
		goto c
	}
	d = o
x:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	P = aq + -9
	if 23 < u(P) {
		c = d
		goto c
	}
	if i(1)<<(uint(P)%32)&8388627 == 0 {
		c = d
		goto c
	}
	g = d + 1
	*I(p.Add(a, v(u(b))+48)) = g
	if g != q {
		d = g
		goto x
	}
	c = g
c:
	if c == q {
		goto b
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ar == 0 {
		goto b
	}
	as = *I(p.Add(a, v(u(b))+52))
	r = as
	s = c
	t = 2
	goto f
e:
	*I(p.Add(a, v(u(b))+48)) = G
	f = H
	goto d
w:
	an = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = ao
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto g
o:
	if 17 < u(w) {
		R = 1182752
		goto y
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 10839032, 4)))
	R = av
y:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	m.T0[aw].(func(*base.Module, i, i, i))(m, l2, R, base.I32_wrap_i64(j(v(aa)>>32)))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto g
	}
	V = 0
	goto p
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn36794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, bd, c, X, be, bf, ar, bg, as, A, C, at, bh, au, bi, bj i
	var av, bk, bl, Y, bm, bn, aw, bo, bp, bq, E, g, h, s, e, br i
	var ax, ay, bs, bt, bu, az, bv, F, aA, Z, bw, aa, aB, aC, t, bx i
	var by, bz, ab, ac, ad, aD, aE, ae, aF, aG, bA, aH, aI, aJ, aK, aL i
	var bB, bC, bD, bE, bF, bG, bH, bI, aM, bJ, aN, bK, bL, bM, bN, bO i
	var aO, bP, aP, aQ, w, bQ, bR, bS, G, bT, bU, bV, bW, bX, aR, bY i
	var bZ, b0, aS, b1, aT, H, k, f, l, K, n, af, b2, aU, b3, aV i
	var ag, aW, aX, aY, aZ, ah, L, ai, aj, N, O, P, Q, b4, b5, b6 i
	var b7, b8, a0, b9, a1, ca, a2, cb, cc, cd, ce, cf, cg, a3, ch, ak i
	var a4, ci, al, cj, ck, a5, cl, a6, cm, am, cn, co, cp, x, cq, cr i
	var cs, ct, y, cu, a7, cv, cw, cx, cy, an, R, cz, cA, a8, S, ao i
	var T, cB, cC, cD, z, cE, cF, ap, a9, cG, cH, cI, q, aq, U, cJ i
	var cK, ba, V i
	var bb, cL, cM, cN, cO, cP j
	var W, bc, o d
	_, _ = cr, cE
	r = 0
	bd = m.G0
	c = bd - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+119)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = r
	*J(p.Add(a, v(u(c))+104)) = 4617315517961601024
	*I(p.Add(a, v(u(c))+96)) = 32
	*J(p.Add(a, v(u(c))+88)) = 137438953504
	bb = 0
	*J(p.Add(a, v(u(c))+112)) = bb
	*I(p.Add(a, v(u(c))+84)) = r
	*J(p.Add(a, v(u(c))+76)) = bb
	*B(p.Add(a, v(u(c))+68)) = b(r)
	*I(p.Add(a, v(u(c))+64)) = c + 76
	X = Fn9012(m, 60)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+76)) = X
	as = X + 60
	*I(p.Add(a, v(u(c))+84)) = as
	A = 0
n:
	if A == 60 {
		goto o
	}
	C = X + A
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 0
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C+16)), 0, 1))) = b(at)
	*I(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 4))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 4))) = 15060140
	A = A + 20
	goto n
m:
	bf = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = c + 64
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 1))))
	if bg != 0 {
		goto p
	}
	Fn36799(m, ar)
	a = m.M
p:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
c:
	return 0
o:
	bh = 1
	*B(p.Add(a, v(u(c))+68)) = b(bh)
	*I(p.Add(a, v(u(c))+80)) = as
	au = c + 64
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 1))))
	if bi != 0 {
		goto q
	}
	Fn36799(m, au)
	a = m.M
q:
	*I(p.Add(a, v(u(c))+72)) = 0
	*J(p.Add(a, v(u(c))+64)) = 0
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 144, 4)))
	Y = m.T0[bl].(func(*base.Module, i, i) i)(m, av, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(l0))+116))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 128, 4)))
	W = m.T0[bp].(func(*base.Module, i) d)(m, aw)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+112)) = W
	E = 0
	g = E
	h = E
	s = E
	e = E
r:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(br) <= u(h) {
		goto s
	}
	ax = *I(p.Add(a, v(u(l0))+116))
	if u(h) < 2 {
		aH = g
		aI = ax
		aJ = s
		aK = e
		goto t
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+h<<2)), 0, 4)))
	bs = *I(p.Add(a, v(u(c))+76))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 144, 4)))
	az = m.T0[bu].(func(*base.Module, i, i) i)(m, ay, bs+h*20+-40)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if u(s) <= u(g) {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = az
	ae = g + 4
	aF = s
	aG = e
v:
	*I(p.Add(a, v(u(c))+68)) = ae
	bA = *I(p.Add(a, v(u(l0))+116))
	aH = ae
	aI = bA
	aJ = aF
	aK = aG
t:
	aL = 1
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aI+h<<2)), 0, 4)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 106, 1))))
	if bC != aL {
		g = aH
		h = h + aL
		s = aJ
		e = aK
		goto r
	}
	bD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bD)
	q = 0
d:
	aq = c + 64
	U = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if U == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = U
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	Fn9018(m, U, cJ-U)
	a = m.M
w:
	cK = m.G0
	ba = 16
	V = cK - ba
	m.G0 = V
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = c + 76
	Fn36799(m, V+12)
	a = m.M
	m.G0 = V + ba
	m.G0 = c + 128
	return q
l:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cE = Fn35208(m, c+52)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	ap = *I(p.Add(a, v(u(c))+56))
	a9 = 0
	*I(p.Add(a, v(u(c))+56)) = a9
	if ap == a9 {
		q = z
		goto d
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 4, 4)))
	m.T0[cH].(func(*base.Module, i))(m, ap)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	q = z
	goto d
h:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 4, 4)))
	m.T0[cC].(func(*base.Module, i))(m, T)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	z = ao
	goto f
a:
	cy = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = c + 64
	R = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if R == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = R
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	Fn9018(m, R, cz-R)
	a = m.M
x:
	cA = m.G0
	a8 = 16
	S = cA - a8
	m.G0 = S
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4))) = c + 76
	Fn36799(m, S+12)
	a = m.M
	m.G0 = S + a8
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto c
s:
	if Y != 0 {
		goto y
	}
	bE = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 664, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = bG
	Fn52178(m, 3037, 0, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aM = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aM)
	if aM != 0 {
		aN = 0
		goto z
	}
	bJ = Fn9923(m, l0)
	a = m.M
	aN = bJ
z:
	q = aN
	goto d
u:
	F = g - e
	aA = F >> 2
	Z = aA + 1
	if u(Z) < 1073741824 {
		goto A
	}
	Fn36796(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto l
A:
	aa = s - e
	aB = aa >> 1
	if u(Z) < u(aB) {
		goto B
	}
	aC = Z
C:
	if u(aa) < 2147483644 {
		goto D
	}
	t = 1073741823
E:
	if t != 0 {
		goto F
	}
	ab = 0
G:
	ac = ab + F
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = az
	ad = ac - aA<<2
	if F == 0 {
		goto H
	}
	base.MemoryCopy(m, ad, e, F)
H:
	aD = ab + t<<2
	*I(p.Add(a, v(u(c))+72)) = aD
	aE = ac + 4
	*I(p.Add(a, v(u(c))+68)) = aE
	*I(p.Add(a, v(u(c))+64)) = ad
	if e == 0 {
		goto I
	}
	Fn9018(m, e, aa)
	a = m.M
I:
	ae = aE
	aF = aD
	aG = ad
	goto v
F:
	if u(t) < 1073741824 {
		goto J
	}
	Fn9770(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto l
B:
	aC = aB
	goto C
D:
	t = aC
	goto E
J:
	by = Fn9012(m, t<<2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ab = by
	goto G
y:
	if base.F64_ne(W, W) != 0 {
		goto K
	}
	bc = base.F64_abs(W)
	if base.F64_ne(bc, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto L
	}
K:
	bK = *I(p.Add(a, u(l0)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 664, 4)))
	bM = m.T0[bL].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = bM
	Fn52178(m, 1210, 0, c+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aO = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aO)
	if aO != 0 {
		aP = 0
		goto M
	}
	bP = Fn9923(m, l0)
	a = m.M
	aP = bP
M:
	q = aP
	goto d
L:
	if base.F64_le(bc, d(1e-11)) != 0 {
		q = Y
		goto d
	}
	aQ = 0
	*I(p.Add(a, v(u(c))+56)) = aQ
	w = Fn9012(m, 48)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		y = aQ
		goto i
	}
	bR = m.G1
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = G
	base.MemoryFill(m, w+4, i(0), i(40))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4))) = bT
	*I(p.Add(a, v(u(G))+184)) = w
	*I(p.Add(a, v(u(c))+52)) = w
	bU = m.G1
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU+384)), 0, 4)))
	bW = *I(p.Add(a, u(l0)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 664, 4)))
	aR = m.T0[bX].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		x = G
		goto e
	}
	bZ = Fn36553(m, bV, aR, Y, c+60, c+56, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		x = aR
		goto e
	}
	if bZ == 0 {
		goto N
	}
	aS = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aS)
	if aS != 0 {
		aT = 0
		goto O
	}
	b1 = Fn9923(m, l0)
	a = m.M
	aT = b1
O:
	z = aT
	goto f
P:
	ao = a6
	T = al
	goto h
i:
	cu = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = a7
	if y == a7 {
		goto Q
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 4, 4)))
	m.T0[cw].(func(*base.Module, i))(m, y)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
Q:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
e:
	cq = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = Fn35208(m, c+52)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		y = x
		goto i
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	y = ct
	goto i
N:
	H = 0
	k = H
	f = H
	l = H
	K = e
	n = H
R:
	if K == g {
		goto S
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if af == 0 {
		goto b
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if u(b2) < 12 {
		goto b
	}
	aU = *I(p.Add(a, u(af)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 8)))
	b3 = *I(p.Add(a, u(aU)))
	switch b3 + -1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	default:
	}
b:
	b4 = *I(p.Add(a, u(l0)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 664, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		x = f
		goto e
	}
	*I(p.Add(a, v(u(c))+32)) = b6
	Fn52178(m, 1210, 0, c+32)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		x = f
		goto e
	}
	a0 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a0)
	if a0 != 0 {
		a1 = 0
		goto Z
	}
	b9 = Fn9923(m, l0)
	a = m.M
	a1 = b9
Z:
	z = a1
	goto f
S:
	*I(p.Add(a, v(u(c))+48)) = 0
	ca = *I(p.Add(a, v(u(c))+56))
	a2 = *I(p.Add(a, v(u(c))+60))
	cb = *I(p.Add(a, u(l0)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 664, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto j
	}
	cf = Fn39846(m, a2, ca, c+88, cd, c+48)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto j
	}
	if cf == 0 {
		goto aa
	}
	a3 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a3)
	if a3 != 0 {
		ak = 0
		goto ab
	}
	ch = Fn9923(m, l0)
	a = m.M
	ak = ch
ab:
	a4 = *I(p.Add(a, v(u(c))+48))
	if a4 == 0 {
		z = ak
		goto f
	}
	ao = ak
	T = a4
	goto h
g:
	k = N
	f = O
	l = P
	K = K + 4
	n = Q
	goto R
k:
	*I(p.Add(a, v(u(c))+124)) = L
	N = ah
	O = L
	P = ai
	Q = aj
	goto g
Y:
	if n&1 != 0 {
		goto b
	}
	aZ = 1
	*B(p.Add(a, v(u(c))+122)) = b(aZ)
	ah = k
	L = f | 4
	ai = l
	aj = aZ
	goto k
X:
	if (base.F64_ge(o, d(4.294967295e+09))|n)&1 != 0 {
		goto b
	}
	aY = 1
	*B(p.Add(a, v(u(c))+122)) = b(aY)
	*I(p.Add(a, v(u(c))+96)) = base.I32_trunc_sat_f64_u(o)
	N = k
	O = f
	P = l
	Q = aY
	goto g
W:
	if l&1 != 0 {
		goto b
	}
	aX = 1
	*B(p.Add(a, v(u(c))+120)) = b(aX)
	*D(p.Add(a, v(u(c))+104)) = o
	ah = k
	L = f | 2
	ai = aX
	aj = n
	goto k
V:
	if (base.F64_ge(o, d(4.294967295e+09))|l)&1 != 0 {
		goto b
	}
	aW = 1
	*B(p.Add(a, v(u(c))+120)) = b(aW)
	*I(p.Add(a, v(u(c))+88)) = base.I32_trunc_sat_f64_u(o)
	N = k
	O = f
	P = aW
	Q = n
	goto g
U:
	if k&1 != 0 {
		goto b
	}
	ag = 1
	*B(p.Add(a, v(u(c))+121)) = b(ag)
	ah = ag
	L = f | ag
	ai = l
	aj = n
	goto k
T:
	if (base.F64_ge(o, d(4.294967295e+09))|k)&1 != 0 {
		goto b
	}
	aV = 1
	*B(p.Add(a, v(u(c))+121)) = b(aV)
	*I(p.Add(a, v(u(c))+92)) = base.I32_trunc_sat_f64_u(o)
	N = aV
	O = f
	P = l
	Q = n
	goto g
j:
	cm = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if am == 0 {
		goto ac
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 4, 4)))
	m.T0[co].(func(*base.Module, i))(m, am)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
ac:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	x = a2
	goto e
aa:
	ci = *I(p.Add(a, v(u(c))+60))
	al = *I(p.Add(a, v(u(c))+48))
	cj = Fn36558(m, ci, al, l1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto j
	}
	if cj == 0 {
		ao = l1
		T = al
		goto h
	}
	a5 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a5)
	if a5 != 0 {
		a6 = 0
		goto ad
	}
	cl = Fn9923(m, l0)
	a = m.M
	a6 = cl
ad:
	goto P
	goto c
}
func Fn43652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, a1, f, a2, C, a3, af, a4, a5, L, a6, ag, a7, a8, a9, ba i
	var N, D, bb, bc, bd, ah, be, bf, bg, O, P, c, Q, w, E, bh i
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, F, ai, aj, bt, ak i
	var al, bu, bv, bw, bx, by, bz, am, R, bA, G, an, ao, bB, bC, y i
	var bD, bE, T, ap, U, bF, bG, bH, bI, bJ, bK, aq, W, bL, ar, bM i
	var bN, as, bO, bP, bQ, bR, bS, at, e, bT, bU, bV, g, bW, bX, bY i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, au, b8, b9, ca, cb, X, cc i
	var cd, ce, cf, av, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, K, cq i
	var aw, cr, ax, Y, ay, d, cs, az, ct, cu, cv, cw, cx, cy, cz, cA i
	var aA, cB, cC, aB, aC, cD, cE, cF, cG, cH, Z, cI, aD, cJ, cK, aE i
	var aF, cL, cM, cN, cO, aa, cP, ab, ac, aG, cQ, aH, aI, z, aJ, cR i
	var cS, cT, aK, cU, cV, cW, aL, cX, cY, aM, n, cZ, x, c0, aN, c1 i
	var c2, c3, aO, aP, c4, c5, c6, q, r, aQ, c7, A, c8, s, l, t i
	var aR, c9, da, db, dc, dd, de, df, dg, dh, di, aS, dj, dk, dl, aT i
	var dm, dn, do, o, dp, dq, dr, ad i
	var ds, aU, dt, aV, du, aW, dv, dw, dx, dy, dz, aX, aY, aZ, a0 j
	_, _, _, _, _, _, _, _, _, _ = b1, b5, cl, cn, cq, cA, cI, cU, c5, dn
	ae = 0
	a1 = m.G0
	f = a1 - 3488
	m.G0 = f
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4604, 4)))
	C = l1 + 4604
	a3 = *I(p.Add(a, v(u(l1))+v(k[52])))
	if a3 < ae {
		goto t
	}
	af = C
u:
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(af+a5*36)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l1))+1024))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	if ag != 53 {
		goto v
	}
	O = L
	P = 0
w:
	if O == 0 {
		goto x
	}
	c = O
	Q = 0
	w = P
y:
	E = 0
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	if bh != 0 {
		F = E
		goto i
	}
	bi = *I(p.Add(a, v(u(c))+168))
	if bi != 2 {
		goto z
	}
	bj = *I(p.Add(a, v(u(c))+120))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	bl = *I(p.Add(a, v(u(c))+72))
	bm = *I(p.Add(a, v(u(c))+100))
	aU = base.I64_extend_i32_s(bk + bl - bm)
A:
	if aU != 0 {
		F = E
		goto i
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4)))
	if bn != 0 {
		F = E
		goto i
	}
	bo = *I(p.Add(a, v(u(c))+432))
	if bo != 2 {
		goto B
	}
	bp = *I(p.Add(a, v(u(c))+384))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	br = *I(p.Add(a, v(u(c))+336))
	bs = *I(p.Add(a, v(u(c))+364))
	aV = base.I64_extend_i32_s(bq + br - bs)
C:
	F = base.B2i32(aV == 0)
i:
	if F != 0 {
		s = E
		l = Q
		t = w
		goto b
	}
	ai = 0
	aj = *I(p.Add(a, v(u(c))+52))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 11, 1))))
	if ak < ai {
		goto D
	}
	al = ak
E:
	if al != 0 {
		goto l
	}
	bu = *I(p.Add(a, v(u(c))+264))
	if bu != 0 {
		goto F
	}
	bv = *I(p.Add(a, v(u(c))+168))
	if bv != 2 {
		goto G
	}
	bw = *I(p.Add(a, v(u(c))+120))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	by = *I(p.Add(a, v(u(c))+72))
	bz = *I(p.Add(a, v(u(c))+100))
	aW = base.I64_extend_i32_s(bx + by - bz)
H:
	if aW == 0 {
		goto l
	}
F:
	am = c + 16
	R = *I(p.Add(a, v(u(l1))+1024))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if bA != 1 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 68, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	if an == ao {
		U = 1
		goto m
	}
	bB = *I(p.Add(a, v(u(G))+32))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 52, 4)))
	y = an
I:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bB+bC<<2+i(u(y)>>6)&67108860)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+y&255<<2)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 109, 1))))
	if ao+-1 == y {
		U = T
		goto m
	}
	ap = 1
	if T&ap != 0 {
		y = y + ap
		goto I
	}
	U = T
m:
	if U&1 != 0 {
		goto f
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 524, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 156, 1))))
	if bG&1 != 0 {
		goto f
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5180, 4)))
	if bH != 2 {
		goto f
	}
	Fn43641(m, am)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
l:
	aq = ai
	W = Q
J:
	if l2 != 0 {
		goto K
	}
	bL = i(*B(p.Add(a, v(u(l1))+1442)))
	if bL&24 != 0 {
		goto L
	}
K:
	ar = 0
	bM = *I(p.Add(a, v(u(l1))+v(k[53])))
	bN = *I(p.Add(a, v(u(l1))+v(k[52])))
	if bN < ar {
		goto M
	}
	as = C
N:
	bO = *I(p.Add(a, k[54]))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(as+bP*36)), 0, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 540, 1))))
	if bR != 1 {
		goto O
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	at = bS + 40
	e = Fn9646(m, f+3472, 886421)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, v(u(l1))+1024))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	if bV != 110 {
		goto P
	}
	g = Fn15420(m, f+8)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto d
	}
	bX = Fn9639(m, g, 1533486, 12)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto g
	}
	bZ = Fn28425(m, bX, at)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto g
	}
	b1 = Fn8097(m, bZ)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto g
	}
	Fn15195(m, f+3460, g+4, f+3487)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto g
	}
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < cc {
		goto Q
	}
	cd = *I(p.Add(a, u(e)))
	ce = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
Q:
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 3460, 8)))
	*J(p.Add(a, u(e))) = dw
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(f+3468)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))) = cf
	av = *I(p.Add(a, k[55]))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = av
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(av+-12)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+cg)), 0, 4))) = ch
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 9686584
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 47, 1))))
	if -1 < ci {
		goto R
	}
	cj = *I(p.Add(a, v(u(g))+36))
	ck = *I(p.Add(a, v(u(g))+44))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
R:
	*I(p.Add(a, v(u(g))+4)) = 9686480
	cl = Fn8423(m, g+8)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto d
	}
	cn = Fn8075(m, g+56)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto d
	}
P:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	cq = base.B2i32(K < 0)
	if K < 0 {
		goto S
	}
	aw = e
T:
	cr = *I(p.Add(a, v(u(e))+4))
	if K < 0 {
		goto U
	}
	ax = K
V:
	Y = 1
	ay = 0
	d = Fn44047(m, f+8, l1, aw, ax, Y, ay, Y, ay, Y)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	az = c + 280
	ct = *I(p.Add(a, v(u(l1))+1024))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 4, 4)))
	if cu == 110 {
		goto W
	}
	cv = Fn43606(m, az, l1, d)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto n
	}
	Z = cv
X:
	cI = 11010312
	aD = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aD
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aD+-12)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+cJ)), 0, 4))) = cK
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if aE == 0 {
		goto Y
	}
	Fn9058(m, aE)
	a = m.M
Y:
	*I(p.Add(a, u(d))) = 11011844
	aF = *I(p.Add(a, v(u(d))+4))
	if aF == 0 {
		goto Z
	}
	cL = i(*B(p.Add(a, v(u(d))+8)))
	if cL != 1 {
		goto aa
	}
	Fn9058(m, aF)
	a = m.M
aa:
	*I(p.Add(a, v(u(d))+4)) = 0
Z:
	cM = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < cM {
		aa = Z
		goto o
	}
	cN = *I(p.Add(a, u(e)))
	cO = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cN, cO&2147483647)
	a = m.M
	aa = Z
o:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	dz = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(3296), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(cP)), 272, 8))) = dz
	ab = 1
	if aa == 0 {
		z = ab
		goto ab
	}
	ac = ab
	aG = ab
ac:
	cQ = *I(p.Add(a, v(u(c))+4))
	aH = i(*S(p.Add(a, v(u(c))+11)))
	if aH < 0 {
		goto ad
	}
	aI = aH
ae:
	if aI == 0 {
		q = ac
		r = aG
		goto e
	}
	z = ac
ab:
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18380744, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	if cR == 14814388 {
		goto p
	}
	cS = *I(p.Add(a, v(u(l1))+v(k[53])))
	cT = *I(p.Add(a, v(u(l1))+v(k[52])))
	if cT < 0 {
		goto af
	}
	aK = C
ag:
	cU = 0
	cV = *I(p.Add(a, k[54]))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+cW*36)), 0, 4)))
	aX = *J(p.Add(a, k[56]))
	aY = *J(p.Add(a, k[57]))
	if v(aY) < v(aX) {
		goto ah
	}
	aZ = aY
ai:
	cX = Fn45120(m, aJ, l1, l2, aL+320, aL+56, aZ, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto p
	}
	aM = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4)))
	if cZ != aM {
		goto aj
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 600, 4))) = x
	*I(p.Add(a, v(u(n))+588)) = x
	*B(p.Add(a, v(u(n))+76)) = b(x)
	*H(p.Add(a, v(u(n))+68)) = h(x)
	a0 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 608, 8))) = a0
	*I(p.Add(a, v(u(n))+72)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(n+616)), 0, 8))) = a0
	*I(p.Add(a, base.MemoryEA(m, v(u(n+624)), 0, 4))) = x
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 86303
	Fn52178(m, 3100, 0, f)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	ad = aM
q:
	m.G0 = f + 3488
	return ad
t:
	af = a2
	goto u
c:
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if dp&1 != 0 {
		ad = o
		goto q
	}
	dq = *I(p.Add(a, k[58]))
	Fn44975(m, dq, l1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ad = o
	goto q
j:
	o = 1
	goto c
b:
	if s != 0 {
		o = l
		goto c
	}
	if l != 0 {
		o = l
		goto c
	}
	aR = 0
	c9 = *I(p.Add(a, v(u(l1))+1024))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 4, 4)))
	if da != 110 {
		o = aR
		goto c
	}
	db = Fn28284(m, l1, l2)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto j
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 72, 4)))
	if de == 3 {
		o = aR
		goto c
	}
	if t&1 == 0 {
		goto r
	}
	df = i(*B(p.Add(a, v(u(l1))+v(k[59]))))
	if df != 0 {
		goto r
	}
	dg = 0
	dh = *I(p.Add(a, k[58]))
	Fn44975(m, dh, l1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	o = dg
	goto c
ak:
	if D != 0 {
		s = 0
		l = D
		t = N
		goto b
	}
	c = L
	Q = D
	w = N
	goto y
v:
	if ag != 110 {
		goto al
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 216, 1))))
	a9 = Fn43624(m, l0, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto j
	}
	bc = *I(p.Add(a, v(u(l1))+v(k[53])))
	bd = *I(p.Add(a, v(u(l1))+v(k[52])))
	if bd < 0 {
		goto am
	}
	ah = C
an:
	be = *I(p.Add(a, k[54]))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ah+bf*36)), 0, 4)))
	O = bg
	P = a8 ^ 1
	goto w
al:
	N = 0
	D = Fn28284(m, l1, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if L != 0 {
		goto ak
	}
	s = 0
	l = D
	t = N
	goto b
a:
	return 0
am:
	ah = bc
	goto an
x:
	s = ae
	l = 0
	t = P
	goto b
z:
	ds = *J(p.Add(a, v(u(c))+80))
	aU = ds
	goto A
B:
	dt = *J(p.Add(a, v(u(c))+344))
	aV = dt
	goto C
D:
	al = bt
	goto E
G:
	du = *J(p.Add(a, v(u(c))+80))
	aW = du
	goto H
f:
	bJ = Fn43605(m, am, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto j
	}
	aq = 1
	W = 0
	goto J
e:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 72, 4)))
	if c7 != 3 {
		s = q
		l = r
		t = w
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 600, 4)))
	if 1597 < A {
		goto ao
	}
	if A == 1026 {
		goto h
	}
	if A == 1197 {
		goto h
	}
	s = q
	l = r
	t = w
	goto b
d:
	cE = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < cF {
		goto ap
	}
	cG = *I(p.Add(a, u(e)))
	cH = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cG, cH&2147483647)
	a = m.M
ap:
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto a
k:
	if aq == 0 {
		ac = X
		aG = W
		goto ac
	}
	aa = W
	goto o
O:
	Fn43646(m, c+280, l1, l2)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	X = ar
	goto k
L:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 20, 4)))
	if au&6 != 0 {
		goto aq
	}
	if au&1 == 0 {
		goto s
	}
	b8 = *I(p.Add(a, v(u(l1))+1640))
	if b8 != 1 {
		goto s
	}
aq:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = -1
	Fn43627(m, c+280, -1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	X = 0
	goto k
M:
	as = bM
	goto N
g:
	b4 = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	b5 = Fn15421(m, g)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto d
	}
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto d
s:
	Fn43646(m, c+280, l1, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	X = 0
	goto k
S:
	aw = cp
	goto T
U:
	ax = cr
	goto V
ar:
	Z = cx
	goto X
n:
	cz = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	cA = 11010312
	aA = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aA
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+-12)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+cB)), 0, 4))) = cC
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if aB == 0 {
		goto as
	}
	Fn9058(m, aB)
	a = m.M
as:
	*I(p.Add(a, u(d))) = 11011844
	aC = *I(p.Add(a, v(u(d))+4))
	if aC == 0 {
		goto at
	}
	cD = i(*B(p.Add(a, v(u(d))+8)))
	if cD != 1 {
		goto au
	}
	Fn9058(m, aC)
	a = m.M
au:
	*I(p.Add(a, v(u(d))+4)) = 0
at:
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	goto d
W:
	cx = Fn43626(m, az, l1, d, at)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto n
	}
	goto ar
ad:
	aI = cQ
	goto ae
p:
	aN = Fn43629(m, l0, l1, l2, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if aN != 0 {
		q = z
		r = aN
		goto e
	}
	c2 = *I(p.Add(a, v(u(l1))+1024))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 4, 4)))
	if c3 != 110 {
		q = z
		r = 0
		goto e
	}
	aO = 0
	aP = *I(p.Add(a, k[60]))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	if c4 == 14814388 {
		q = z
		r = aO
		goto e
	}
	c5 = Fn45129(m, aP, l1, l2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	q = z
	r = aO
	goto e
af:
	aK = cS
	goto ag
ah:
	aZ = aX
	goto ai
h:
	Fn43646(m, c+280, l1, l2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	s = q
	l = r
	t = w
	goto b
ao:
	if A == 1705 {
		goto h
	}
	if A != 1598 {
		s = q
		l = r
		t = w
		goto b
	}
	goto h
r:
	aS = 0
	dj = *I(p.Add(a, k[58]))
	Fn28456(m, l1, 1)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn44974(m, dj, l1, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18380744, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	if dm == 14814388 {
		o = aS
		goto c
	}
	dn = Fn45129(m, aT, l1, l2)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	o = aS
	goto c
}
func Fn45658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, aS, c, aT, f, aU, aV, aW, aX, C, aY, aZ, e, a0, a1, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, D i
	var bi, bj, bk, bl, E, bm, bn, t, an, F, bo, bp, w, bq, br, bs i
	var bt, bu, G, H, ao, bv, bw, ap, bx, aq, ar, x, y, as, K, L i
	var by, bz, at, g, bA, bB, N, au, bC, O, av, n, aw, P, bD, bE i
	var bF, ax, q, bG, Q, R, bH, bI, S, ay, z, az, T, aA, aB, aC i
	var V, bJ, W, X, bK, aD, Y, bL, Z, bM, bN, bO, bP, bQ, bR, l i
	var bS, bT, aa, aE, bU, bV, bW, bX, h, bY, bZ, ab, aF, b0, ac, aG i
	var o, aH, ad, b1, b2, b3, aI, r, b4, ae, af, b5, b6, ag, aJ, A i
	var aK, ah, aL, aM, aN, ai, b7, aj, ak, b8, aO, al, b9, am, ca, cb i
	var cc, cd, ce, cf, cg, aP, ch, aQ, ci, cj, ck, cl, cm, d, aR i
	var cn, co, cp, cq, cr j
	_, _, _, _, _, _ = bN, bQ, cb, ce, cj, cl
	s = 0
	aS = m.G0
	c = aS - 432
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 428, 4))) = s
	*I(p.Add(a, v(u(c))+424)) = s
	*I(p.Add(a, v(u(c))+420)) = s
	*I(p.Add(a, v(u(c))+416)) = s
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1512, 4)))
	*I(p.Add(a, v(u(c))+412)) = aT
	*I(p.Add(a, v(u(c))+408)) = s
	f = 1
	*I(p.Add(a, v(u(c))+404)) = f
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		d = f
		goto b
	}
	aR = l0 + i(k[61])
	C = l0 + 5284
	aY = Fn45567(m, l1, C, 512, 9359917)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		d = f
		goto b
	}
	e = Fn9460(m, C, c+428, 10)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if a1 == 0 {
		goto c
	}
	a2 = *I(p.Add(a, v(u(c))+428))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	if a3 != 0 {
		goto c
	}
	if e < 5 {
		goto c
	}
	a4 = Fn45567(m, l1, C, 512, 9359917)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 + -1 {
	case 0:
		goto s
	case 1:
		d = f
		goto b
	default:
	}
c:
	a7 = Fn45568(m, l1, c+424, 4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 2 {
		d = f
		goto b
	}
	a9 = Fn45567(m, l1, l0+6368, 512, 9359917)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	switch a9 + -1 {
	case 0:
		goto t
	case 1:
		d = f
		goto b
	default:
	}
u:
	bc = Fn45568(m, l1, c+420, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 2 {
		d = f
		goto b
	}
	if e < 5 {
		goto d
	}
	be = Fn45569(m, l1, c+416, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 2 {
		d = f
		goto b
	}
	if e == 5 {
		goto d
	}
	bg = Fn45568(m, l1, l0+12928, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 2 {
		d = f
		goto b
	}
	if u(e) < 7 {
		goto d
	}
	D = 1
	bi = Fn45569(m, l1, c+412, D)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 2 {
		d = D
		goto b
	}
	if e == 7 {
		goto d
	}
	bk = Fn45567(m, l1, l0+1516, 193, 9359917)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		d = D
		goto b
	}
	base.MemoryFill(m, c+368, i(0), i(36))
	if u(e) < 9 {
		goto i
	}
	E = 0
	bm = Fn45567(m, l1, c+368, 33, E)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	switch bm {
	case 0:
		goto v
	default:
		t = E
	case 2:
		d = 1
		goto b
	}
w:
	base.MemoryFill(m, c+96, i(0), i(259))
	if e == 9 {
		G = E
		H = t
		goto e
	}
	an = 0
	F = 1
	bo = Fn45567(m, l1, c+96, 256, an)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	switch bo {
	case 0:
		goto x
	default:
		w = an
	case 2:
		d = F
		goto b
	}
y:
	if u(e) < 11 {
		G = w
		H = t
		goto e
	}
	bq = Fn45569(m, l1, c+408, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		d = F
		goto b
	}
	bs = *I(p.Add(a, v(u(c))+408))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6929, 1))) = b(base.B2i32(bs != 0))
	if e == 11 {
		x = w
		y = t
		goto f
	}
	bt = Fn45659(m, l1, c+404)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		x = w
		y = t
		goto f
	}
	d = F
b:
	m.G0 = c + 432
	return d
a:
	return 0
s:
	a6 = 0
	*B(p.Add(a, u(aR))) = b(a6)
	goto c
t:
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[62]))), 0, 1))) = b(bb)
	goto u
f:
	as = 1
	K = *I(p.Add(a, v(u(c))+404))
	if u(K+-5) < 4294967292 {
		d = as
		goto b
	}
	if K != 4 {
		goto j
	}
	L = l0 + 1516
	by = Fn9471(m, L, 230721)
	a = m.M
	if by != 0 {
		goto z
	}
	at = 1
A:
	if at == 0 {
		goto j
	}
	g = Fn9626(m, c+48)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = 0
	au = Fn64572(m, bB, 65536, N, N)
	a = m.M
	if au == N {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 1
B:
	bC = *I(p.Add(a, u(g)))
	O = 0
	av = Fn64572(m, bC, 2, O, O)
	a = m.M
	if av == O {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 13988
C:
	n = 31
D:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[63]))), 0, 1))))
	if aw == 47 {
		goto k
	}
	if aw == 92 {
		goto k
	}
	n = n + -1
	goto D
e:
	ao = l0 + 1516
	bv = Fn9471(m, ao, 230721)
	a = m.M
	if bv != 0 {
		goto E
	}
	ap = 1
F:
	if ap != 0 {
		goto G
	}
	bx = *I(p.Add(a, v(u(c))+408))
	ar = base.B2i32(bx != 0)
H:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6929, 1))) = b(ar)
	x = G
	y = H
	goto f
I:
	G = 0
	H = 0
	goto e
v:
	t = c + 368
	goto w
i:
	base.MemoryFill(m, c+96, i(0), i(259))
	goto I
d:
	base.MemoryFill(m, c+368, i(0), i(36))
	goto i
x:
	w = c + 96
	goto y
G:
	aq = 1
	*I(p.Add(a, v(u(c))+408)) = aq
	ar = aq
	goto H
E:
	bw = Fn9471(m, ao, 20821)
	a = m.M
	ap = base.B2i32(bw == 0)
	goto F
J:
	cl = Fn9629(m, g)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d = as
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6932, 4))) = K
	if e < 13 {
		goto l
	}
	l = 1
	*I(p.Add(a, v(u(c))+48)) = l
	bS = Fn45659(m, l1, c+48)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		d = l
		goto b
	}
	aa = *I(p.Add(a, v(u(c))+48))
	if 2 < u(aa+-1) {
		d = l
		goto b
	}
	if e == 13 {
		d = l
		goto b
	}
	base.MemoryFill(m, c+48, i(0), i(37))
	aE = Fn45567(m, l1, c+48, 37, 9359917)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if aE == 2 {
		d = l
		goto b
	}
	if u(aa) < 2 {
		goto K
	}
	if aE != 1 {
		goto m
	}
	d = l
	goto b
z:
	bz = Fn9471(m, L, 20821)
	a = m.M
	at = base.B2i32(bz == 0)
	goto A
k:
	P = 0
	if (n+-3)&-5 != 17 {
		q = P
		goto g
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[64]))), 0, 1))))
	if bD != 112 {
		q = P
		goto g
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[65]))), 0, 1))))
	if bE != 108 {
		q = P
		goto g
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[66]))), 0, 1))))
	if bF == 95 {
		goto L
	}
	ax = 0
M:
	q = ax
g:
	if q == 0 {
		goto n
	}
	bG = *I(p.Add(a, u(g)))
	Q = 0
	R = Fn64572(m, bG, 512, Q, Q)
	a = m.M
	if R == Q {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = q
	bH = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = bH
n:
	bI = *I(p.Add(a, u(g)))
	S = 0
	ay = Fn64572(m, bI, 128, S, S)
	a = m.M
	if ay == S {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 2235
N:
	z = 27
O:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[66]))), 0, 1))))
	if az == 47 {
		goto o
	}
	if az == 92 {
		goto o
	}
	T = -1
	aA = z + T
	if aA != T {
		z = aA
		goto O
	}
	aB = T
P:
	aC = aB + 513105
	V = 0
	bJ = *I(p.Add(a, u(g)))
	W = Fn64572(m, bJ, 64, V, V)
	a = m.M
	if W == V {
		goto Q
	}
	if aC != 0 {
		goto R
	}
	X = 9359917
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = X
	bK = Fn9478(m, X)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = bK
Q:
	aD = 256004
	Y = 0
	bL = *I(p.Add(a, u(g)))
	Z = Fn64572(m, bL, 256, Y, Y)
	a = m.M
	if Z == Y {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aD
	bM = Fn9478(m, aD)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = bM
T:
	*I(p.Add(a, u(c))) = L
	bN = Fn9627(m, g, 13988, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto U
	}
	goto J
L:
	ax = 305676
	goto M
U:
	bP = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = Fn9629(m, g)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
o:
	aB = z
	goto P
R:
	X = aC
	goto S
V:
	cj = Fn9629(m, h)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d = l
	goto b
l:
	cp = j(*U(p.Add(a, v(u(c))+424)))
	*J(p.Add(a, v(u(l0))+v(k[67]))) = cp
	cq = j(*U(p.Add(a, v(u(c))+420)))
	*J(p.Add(a, v(u(l0))+v(k[68]))) = cq
	cr = j(*I(p.Add(a, v(u(c))+416)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 14184, 8))) = cr
	cg = *I(p.Add(a, v(u(c))+412))
	*I(p.Add(a, v(u(l0))+1512)) = cg
	aP = Fn45661(m, l0, y, x)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aP != 0 {
		goto W
	}
	d = 0
	goto b
m:
	bW = Fn45660(m, l0+1716, aa, c+48)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto l
	}
	h = Fn9626(m, c+32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ab = 0
	aF = Fn64572(m, bZ, 65536, ab, ab)
	a = m.M
	if aF == ab {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 1
X:
	b0 = *I(p.Add(a, u(h)))
	ac = 0
	aG = Fn64572(m, b0, 2, ac, ac)
	a = m.M
	if aG == ac {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 13227
Y:
	o = 31
Z:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[63]))), 0, 1))))
	if aH == 47 {
		goto p
	}
	if aH == 92 {
		goto p
	}
	o = o + -1
	goto Z
K:
	bV = i(*B(p.Add(a, v(u(c))+48)))
	if bV != 0 {
		d = l
		goto b
	}
	goto m
p:
	ad = 0
	if (o+-3)&-5 != 17 {
		r = ad
		goto h
	}
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[64]))), 0, 1))))
	if b1 != 112 {
		r = ad
		goto h
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[65]))), 0, 1))))
	if b2 != 108 {
		r = ad
		goto h
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[66]))), 0, 1))))
	if b3 == 95 {
		goto aa
	}
	aI = 0
ab:
	r = aI
h:
	if r == 0 {
		goto q
	}
	b4 = *I(p.Add(a, u(h)))
	ae = 0
	af = Fn64572(m, b4, 512, ae, ae)
	a = m.M
	if af == ae {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = r
	b5 = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = b5
q:
	b6 = *I(p.Add(a, u(h)))
	ag = 0
	aJ = Fn64572(m, b6, 128, ag, ag)
	a = m.M
	if aJ == ag {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 2287
ac:
	A = 27
ad:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[66]))), 0, 1))))
	if aK == 47 {
		goto r
	}
	if aK == 92 {
		goto r
	}
	ah = -1
	aL = A + ah
	if aL != ah {
		A = aL
		goto ad
	}
	aM = ah
ae:
	aN = aM + 513105
	ai = 0
	b7 = *I(p.Add(a, u(h)))
	aj = Fn64572(m, b7, 64, ai, ai)
	a = m.M
	if aj == ai {
		goto af
	}
	if aN != 0 {
		goto ag
	}
	ak = 9359917
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = ak
	b8 = Fn9478(m, ak)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = b8
af:
	aO = 256004
	al = 0
	b9 = *I(p.Add(a, u(h)))
	am = Fn64572(m, b9, 256, al, al)
	a = m.M
	if am == al {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = aO
	ca = Fn9478(m, aO)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = ca
ai:
	*I(p.Add(a, v(u(c))+16)) = 798784
	*I(p.Add(a, v(u(c))+20)) = c + 48
	cb = Fn9627(m, h, 13227, c+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto aj
	}
	goto V
aa:
	aI = 305676
	goto ab
aj:
	cd = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = Fn9629(m, h)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto a
r:
	aM = A
	goto ae
ag:
	ak = aN
	goto ah
W:
	aQ = 1
	*B(p.Add(a, v(u(l0))+v(k[69]))) = b(aQ)
	Fn45662(m, l0, 2, aP, 0, l0+1516, y, x)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = aQ
	goto b
}
func Fn46328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, c, y, ag, ah, d, ai, aj, ak, al, am, an, ao, z, q, g i
	var n, A, o, C, ap, aq, ar, as, at, au, av, aw, ax, f, ay, az i
	var aA, D, E, aB, aC, aD, aE, aF, aG, aH, aI, aJ, F, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, G, K, L, a8, a9, r, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, N, O, bo, P, s, Q, bp i
	var bq, R, T, br, V, t, W, X, Y, Z, aa, bs, ab, w, ac, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ i
	var bK, x i
	var e, ad, ae, l, bL, bM, bN, bO, bP j
	_ = bp
	af = m.G0
	c = af - 2448
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if ag != 1 {
		goto i
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 124, 4)))
	d = m.T0[ah].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ak = Fn46339(m, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 208, 4)))
	m.T0[an].(func(*base.Module, i, i))(m, d, ak)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 1))) = b(z)
	*I(p.Add(a, v(u(c))+704)) = z
	*J(p.Add(a, v(u(c))+696)) = 0
	base.MemoryFill(m, c+608, i(0), i(84))
	base.MemoryFill(m, c+712, i(0), i(84))
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2332, 4))) = q
	*H(p.Add(a, v(u(c))+812)) = h(q)
	*I(p.Add(a, v(u(c))+808)) = q
	*J(p.Add(a, v(u(c))+800)) = -1
	base.MemoryFill(m, c+816, i(0), i(1514))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2360)), 0, 1))) = b(g)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2380)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2388)), 0, 1))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2400)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2405)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2424)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2432)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2440)), 0, 1))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2352, 8))) = e
	ad = 2199023256064
	*J(p.Add(a, v(u(c))+2344)) = ad
	n = 18399584
	*I(p.Add(a, v(u(c))+2340)) = n
	*I(p.Add(a, v(u(c))+2336)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2368, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2372, 8))) = e
	A = 4192
	*I(p.Add(a, v(u(c))+2364)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2392, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2416, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+44)) = e
	*J(p.Add(a, v(u(c))+36)) = ad
	*I(p.Add(a, v(u(c))+32)) = n
	*I(p.Add(a, v(u(c))+28)) = n
	*I(p.Add(a, v(u(c))+24)) = g
	*J(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+60)) = g
	*J(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+56)) = A
	base.MemoryFill(m, c+112, i(0), i(69))
	base.MemoryFill(m, c+184, i(0), i(68))
	ae = *J(p.Add(a, base.MemoryEA(m, 0, 11021384, 8)))
	*J(p.Add(a, v(u(c))+260)) = ae
	*J(p.Add(a, v(u(c))+252)) = ae
	base.MemoryFill(m, c+272, i(0), i(137))
	base.MemoryFill(m, c+412, i(0), i(65))
	o = l2 + 12
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+496)), 0, 1))) = b(C)
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+488)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c+528)), 0, 1))) = b(C)
	*J(p.Add(a, v(u(c))+480)) = l
	*J(p.Add(a, v(u(c))+504)) = l
	base.MemoryFill(m, c+532, i(0), i(69))
	*I(p.Add(a, v(u(c))+652)) = l0
	ap = 1
	*B(p.Add(a, v(u(c))+493)) = b(ap)
	*I(p.Add(a, v(u(c))+608)) = c + 16
	Fn46340(m, c+4, c+608, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 224, 4)))
	m.T0[as].(func(*base.Module, i, i))(m, d, c+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto j
	}
	aN = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < aN {
		goto k
	}
	aO = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aO)
	a = m.M
k:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 93, 1))))
	aQ = *I(p.Add(a, u(d)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 232, 4)))
	m.T0[aR].(func(*base.Module, i, i))(m, d, aP)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 94, 1))))
	aU = *I(p.Add(a, u(d)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 240, 4)))
	m.T0[aV].(func(*base.Module, i, i))(m, d, aT)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn16374(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, u(d)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 248, 4)))
	m.T0[a0].(func(*base.Module, i, i))(m, d, aX)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	a2 = Fn46341(m, o, c+4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto l
	}
	a4 = *I(p.Add(a, v(u(c))+4))
	a5 = *I(p.Add(a, u(d)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 256, 4)))
	m.T0[a6].(func(*base.Module, i, i))(m, d, a4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
l:
	G = *I(p.Add(a, v(u(l2))+40))
	switch G {
	case 0:
		goto d
	case 1, 2, 3:
		goto e
	case 4, 5:
		goto m
	default:
	}
	if G == 246 {
		goto d
	}
e:
	L = 0
	a8 = *I(p.Add(a, v(u(c))+4))
	if a8 == L {
		goto n
	}
	r = L
f:
	ba = *I(p.Add(a, u(d)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 264, 4)))
	m.T0[bb].(func(*base.Module, i, i))(m, d, r)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
n:
	*I(p.Add(a, u(c))) = 0
	bd = Fn46342(m, o, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto o
	}
	bf = *I(p.Add(a, u(c)))
	bg = *I(p.Add(a, u(d)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 280, 4)))
	m.T0[bh].(func(*base.Module, i, i))(m, d, bf)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
o:
	bj = *I(p.Add(a, v(u(l2))+72))
	bN = j(*U(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4))))
	bk = *I(p.Add(a, u(d)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 288, 4)))
	m.T0[bl].(func(*base.Module, i, j))(m, d, bN)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+24))
	if R == 0 {
		goto p
	}
	T = 0
	*I(p.Add(a, v(u(c))+24)) = T
	br = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+36)) = br
	*I(p.Add(a, v(u(c))+48)) = T
	V = 18399584
	*I(p.Add(a, v(u(c))+32)) = V
	*I(p.Add(a, v(u(c))+28)) = V
	t = R
q:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, t)
	a = m.M
	if W != 0 {
		t = W
		goto q
	}
p:
	X = *I(p.Add(a, v(u(c))+2392))
	Y = 0
	*I(p.Add(a, v(u(c))+2392)) = Y
	if X == Y {
		goto r
	}
	Fn9058(m, X)
	a = m.M
r:
	Z = *I(p.Add(a, v(u(c))+2332))
	if Z == 0 {
		goto s
	}
	aa = 0
	*I(p.Add(a, v(u(c))+2332)) = aa
	bs = *I(p.Add(a, v(u(c))+2348))
	*I(p.Add(a, v(u(c))+2344)) = bs
	*I(p.Add(a, v(u(c))+2356)) = aa
	ab = 18399584
	*I(p.Add(a, v(u(c))+2340)) = ab
	*I(p.Add(a, v(u(c))+2336)) = ab
	w = Z
t:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, w)
	a = m.M
	if ac != 0 {
		w = ac
		goto t
	}
s:
	bt = *I(p.Add(a, u(d)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt+-220)), 0, 4)))
	bv = Fn46329(m, l0, l1, l2, d+bu, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	if bv == 0 {
		goto u
	}
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 4)))
	m.T0[by].(func(*base.Module, i))(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	x = 1
g:
	m.G0 = c + 2448
	return x
v:
	*I(p.Add(a, v(u(l0))+v(k[5]))) = bA
	bI = *I(p.Add(a, u(d)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	m.T0[bJ].(func(*base.Module, i))(m, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	x = bC
	goto g
c:
	bE = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto w
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 4)))
	m.T0[bG].(func(*base.Module, i))(m, d)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
b:
	return 0
a:
	bn = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if N == 0 {
		goto x
	}
	O = 0
	*I(p.Add(a, v(u(c))+24)) = O
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(c))+36)) = bo
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = O
	P = 18399584
	*I(p.Add(a, v(u(c))+32)) = P
	*I(p.Add(a, v(u(c))+28)) = P
	s = N
y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, s)
	a = m.M
	if Q != 0 {
		s = Q
		goto y
	}
x:
	bp = Fn14699(m, c+608)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto c
i:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 128, 4)))
	f = m.T0[ax].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if f != 0 {
		goto z
	}
	D = 0
A:
	E = Fn46329(m, l0, l1, l2, D, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto h
	}
	if E != 0 {
		F = 0
		goto B
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4)))
	*I(p.Add(a, v(u(l0))+v(k[5]))) = 1
	aD = *I(p.Add(a, v(u(l0))+1028))
	aE = Fn47039(m, aD, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+v(k[5]))) = aC
	F = aE
B:
	if f == 0 {
		goto C
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	m.T0[aL].(func(*base.Module, i))(m, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
C:
	x = E | F
	goto g
j:
	au = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < av {
		goto D
	}
	aw = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aw)
	a = m.M
D:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto a
z:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+-220)), 0, 4)))
	D = f + aA
	goto A
h:
	aG = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto E
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	m.T0[aI].(func(*base.Module, i))(m, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
E:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto b
d:
	a9 = *I(p.Add(a, v(u(l2))+44))
	r = a9
	goto f
m:
	K = *I(p.Add(a, v(u(l2))+44))
	if K == 31 {
		goto e
	}
	r = K
	goto f
u:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4)))
	*I(p.Add(a, v(u(l0))+v(k[5]))) = 1
	bB = *I(p.Add(a, v(u(l0))+1028))
	bC = Fn47033(m, bB, d)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	goto v
	goto b
}
func Fn48401(m *base.Module, l0 int32) int32 {
	a := m.M
	var bV, c, d, bW, aG, Z, y, bX, bY, bZ, b0, b1, b2, b3, b4, z i
	var b5, A, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, C, ci i
	var cj, ck, cl, cm, cn, co, e, cp, aH, aI, cq, cr, aJ, aK, cs, ct i
	var aL, aM, cu, cv, aN, aO, cw, cx, aP, aQ, cy, cz, aR, aS, cA, cB i
	var aT, aU, cC, cD, aV, aW, cE, cF, aX, aY, cG, cH, D, aZ, cI, cJ i
	var a0, cK, cL, a1, cM, cN, a2, cO, cP, aa, a3, cQ, cR, a4, cS, cT i
	var a5, a6, cU, cV, h, a7, cW, a8, cX, a9, ba, r, ab, cY, ac, bb i
	var Q, bc, bd, t, ad, ae, be, af, bf, bg, E, bh, bi, ag, ah, R i
	var s, n, bj, ai, aj, bk, ak, F, k, G, bl, cZ, bm, c0, bn, bo i
	var T, H, c1, c2, c3, c4, al, c5, am, bp, U, bq, br, c6, c7, c8 i
	var bs, c9, da, bt, w, an, ao, bu, ap, bv, bw, K, bx, by, aq, bz i
	var ar, as, bA, at, bB, bC, au, db, av, bD, V, bE, bF, aw, ax, o i
	var ay, bG, az, L, l, N, bH, dc, bI, dd, bJ, bK, W, O, de, q i
	var df, bL, bM, dg, dh, di, dj, dk, dl, aA, bN, X, dm, dn, do, dp i
	var dq, dr, ds, bO, dt, du, aB, aC, Y, dv, dw, dx, bP, aD, bQ, dy i
	var dz, bR, dA, aE, bS, dB, dC, bT, f, g, dD, P, dE, dF, dG, x i
	var dH, dI, dJ, dK, dL, dM, dN, bU, dO, dP, dQ, dR i
	var aF, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bY, cq, cs, cu, cw, cy, cA, cC, cE, cG, cI, cK, cM, cO, cQ, cS
	_, _, _, _ = c2, dN, dQ, dR
	bV = m.G0
	c = bV - 304
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	d = Fn49950(m, l0, 11045468)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto h
	}
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 320, 8))) = aF
	*I(p.Add(a, v(u(d))+312)) = 11021644
	*I(p.Add(a, u(d))) = 11045408
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 332, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 8))) = aF
	*I(p.Add(a, v(u(d))+340)) = 0
	*I(p.Add(a, v(u(d))+316)) = d + 320
	*I(p.Add(a, v(u(d))+328)) = d + 332
	aG = d + 348
	*I(p.Add(a, v(u(d))+344)) = aG
	Z = d + 312
	y = Fn11138(m, c+4, 155357)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	bY = Fn12400(m, d+24, y)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto t
	}
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < b3 {
		goto u
	}
	b4 = *I(p.Add(a, u(y)))
	Fn9058(m, b4)
	a = m.M
u:
	z = Fn11138(m, c+4, 805290)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	A = Fn11138(m, c+276, 1006445)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto i
	}
	Fn46625(m, d+8, 0, z, A, d+48, d+60)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto v
	}
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < ce {
		goto w
	}
	cf = *I(p.Add(a, u(A)))
	Fn9058(m, cf)
	a = m.M
w:
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < cg {
		goto x
	}
	ch = *I(p.Add(a, u(z)))
	Fn9058(m, ch)
	a = m.M
x:
	C = Fn11138(m, c+4, 1474533)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	Fn25388(m, d+144, C)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto y
	}
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < cn {
		goto z
	}
	co = *I(p.Add(a, u(C)))
	Fn9058(m, co)
	a = m.M
z:
	e = Fn11138(m, c+4, 855457)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		f = c + 4
		g = 0
		goto a
	}
	aH = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aH
	aI = e + 16
	cq = Fn11138(m, aI, 855054)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		f = aI
		g = aH
		goto a
	}
	aJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = aJ
	aK = e + 32
	cs = Fn11138(m, aK, 855001)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		f = aK
		g = aJ
		goto a
	}
	aL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = aL
	aM = e + 48
	cu = Fn11138(m, aM, 855122)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		f = aM
		g = aL
		goto a
	}
	aN = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4))) = aN
	aO = e + 64
	cw = Fn11138(m, aO, 855279)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		f = aO
		g = aN
		goto a
	}
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4))) = aP
	aQ = e + 80
	cy = Fn11138(m, aQ, 843670)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		f = aQ
		g = aP
		goto a
	}
	aR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4))) = aR
	aS = e + 96
	cA = Fn11138(m, aS, 838784)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		f = aS
		g = aR
		goto a
	}
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4))) = aT
	aU = e + 112
	cC = Fn11138(m, aU, 886961)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		f = aU
		g = aT
		goto a
	}
	aV = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4))) = aV
	aW = e + 128
	cE = Fn11138(m, aW, 855422)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		f = aW
		g = aV
		goto a
	}
	aX = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 4))) = aX
	aY = e + 144
	cG = Fn11138(m, aY, 963605)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		f = aY
		g = aX
		goto a
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4))) = D
	aZ = e + 160
	cI = Fn11138(m, aZ, 804226)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		f = aZ
		g = D
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4))) = 2
	a0 = e + 176
	cK = Fn11138(m, a0, 1011277)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		f = a0
		g = D
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 188, 4))) = 1
	a1 = e + 192
	cM = Fn11138(m, a1, 1011626)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		f = a1
		g = D
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 204, 4))) = 1
	a2 = e + 208
	cO = Fn11138(m, a2, 999524)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		f = a2
		g = D
		goto a
	}
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4))) = aa
	a3 = e + 224
	cQ = Fn11138(m, a3, 749361)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		f = a3
		g = aa
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4))) = 1
	a4 = e + 240
	cS = Fn11138(m, a4, 963641)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		f = a4
		g = aa
		goto a
	}
	a5 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 252, 4))) = a5
	a6 = e + 256
	cU = Fn11138(m, a6, 963580)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		f = a6
		g = a5
		goto a
	}
	h = d + 344
	a7 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 268, 4))) = a7
	cW = *I(p.Add(a, v(u(d))+352))
	if cW == 0 {
		aw = a7
		goto j
	}
	a8 = *I(p.Add(a, v(u(d))+344))
	*I(p.Add(a, v(u(d))+344)) = aG
	cX = *I(p.Add(a, v(u(d))+348))
	*J(p.Add(a, v(u(d))+348)) = 0
	a9 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(cX)), 8, 4))) = a9
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = h
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	if ba != 0 {
		goto A
	}
	r = a8
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4))) = r
	*I(p.Add(a, v(u(c))+292)) = r
	if r != 0 {
		goto C
	}
	ab = c + 288
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	Fn48407(m, cY)
	a = m.M
	ac = *I(p.Add(a, v(u(ab))+4))
	if ac == 0 {
		goto D
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	if bb == 0 {
		bd = ac
		goto E
	}
	Q = bb
F:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if bc != 0 {
		Q = bc
		goto F
	}
	*I(p.Add(a, v(u(ab))+4)) = Q
	bd = Q
E:
	Fn48407(m, bd)
	a = m.M
D:
	aw = a9
j:
	ax = aw
G:
	o = e + ax
	ay = d + 348
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if bG != 0 {
		goto H
	}
	W = ay
	O = ay
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 4))) = W
	de = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if de != 0 {
		goto k
	}
	q = Fn9012(m, 32)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = h
	*I(p.Add(a, v(u(c))+288)) = q
	bL = q + 16
	bM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 1))) = b(bM)
	dg = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if dg < bM {
		goto I
	}
	dX = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 8))) = dX
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+24)), 0, 4))) = dh
J:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4))) = dp
	dq = 1
	*B(p.Add(a, v(u(c))+296)) = b(dq)
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	*J(p.Add(a, u(q))) = 0
	*I(p.Add(a, v(u(q))+8)) = dr
	*I(p.Add(a, u(O))) = q
	ds = *I(p.Add(a, u(h)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 4)))
	if bO == 0 {
		goto K
	}
	*I(p.Add(a, u(h))) = bO
K:
	dt = *I(p.Add(a, v(u(h))+4))
	Fn13373(m, dt, q)
	a = m.M
	du = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, v(u(h))+8)) = du + 1
	aB = 0
	*I(p.Add(a, v(u(c))+288)) = aB
	aC = c + 288
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, u(aC))) = aB
	if Y == aB {
		goto k
	}
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 1))))
	if dv != 1 {
		goto l
	}
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 27, 1))))
	if -1 < dw {
		goto l
	}
	dx = *I(p.Add(a, v(u(Y))+16))
	Fn9058(m, dx)
	a = m.M
l:
	Fn9018(m, Y, 32)
	a = m.M
k:
	bP = ax + 16
	if bP != 272 {
		ax = bP
		goto G
	}
L:
	aD = 272
M:
	bQ = c + 4 + aD
	dy = i(*S(p.Add(a, base.MemoryEA(m, v(u(bQ+-5)), 0, 1))))
	if -1 < dy {
		goto N
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+-16)), 0, 4)))
	Fn9058(m, dz)
	a = m.M
N:
	bR = aD + -16
	if bR != 0 {
		aD = bR
		goto M
	}
	m.G0 = c + 304
	return d
h:
	return 0
b:
	dG = i(m.ExcTag)
	d1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 4)))
	if x == 0 {
		goto O
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn48407(m, dH)
	a = m.M
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Fn48407(m, dI)
	a = m.M
	dJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 27, 1))))
	if -1 < dJ {
		goto P
	}
	dK = *I(p.Add(a, v(u(x))+16))
	Fn9058(m, dK)
	a = m.M
P:
	Fn9018(m, x, 32)
	a = m.M
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 11021644
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	Fn46572(m, d+328, dL)
	a = m.M
	dM = *I(p.Add(a, v(u(Z))+8))
	Fn46564(m, d+316, dM)
	a = m.M
	dN = 11045468
	bU = *I(p.Add(a, base.MemoryEA(m, 11045468, 0, 4)))
	*I(p.Add(a, u(d))) = bU
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bU+-60)), 0, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, 11045468, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+dO)), 0, 4))) = dP
	dQ = Fn46627(m, d+160)
	a = m.M
	dR = Fn46627(m, d+8)
	a = m.M
	{
		m.ExcTag = u(dG)
		m.ExcVals[0] = v(d1)
		m.ExcPending = 1
	}
	goto h
t:
	b0 = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < b1 {
		goto Q
	}
	b2 = *I(p.Add(a, u(y)))
	Fn9058(m, b2)
	a = m.M
Q:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
	goto b
i:
	cb = i(m.ExcTag)
	dU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < cc {
		goto R
	}
	cd = *I(p.Add(a, u(z)))
	Fn9058(m, cd)
	a = m.M
R:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(dU)
		m.ExcPending = 1
	}
	goto b
v:
	b8 = i(m.ExcTag)
	dT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < b9 {
		goto S
	}
	ca = *I(p.Add(a, u(A)))
	Fn9058(m, ca)
	a = m.M
S:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(dT)
		m.ExcPending = 1
	}
	goto i
y:
	ck = i(m.ExcTag)
	dV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < cl {
		goto T
	}
	cm = *I(p.Add(a, u(C)))
	Fn9058(m, cm)
	a = m.M
T:
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(dV)
		m.ExcPending = 1
	}
	goto b
a:
	dD = i(m.ExcTag)
	d0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if g != 0 {
		goto m
	}
	if c+4 == f {
		goto m
	}
	P = f + -16
U:
	dE = i(*S(p.Add(a, base.MemoryEA(m, v(u(P+11)), 0, 1))))
	if -1 < dE {
		goto V
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, dF)
	a = m.M
V:
	if P != c+4 {
		P = P + -16
		goto U
	}
m:
	{
		m.ExcTag = u(dD)
		m.ExcVals[0] = v(d0)
		m.ExcPending = 1
	}
	goto b
d:
	dA = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = 272
W:
	bS = c + 4 + aE
	dB = i(*S(p.Add(a, base.MemoryEA(m, v(u(bS+-5)), 0, 1))))
	if -1 < dB {
		goto X
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(bS+-16)), 0, 4)))
	Fn9058(m, dC)
	a = m.M
X:
	bT = aE + -16
	if bT != 0 {
		aE = bT
		goto W
	}
	{
		m.ExcTag = u(dA)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
	f = cU
	g = 1
	goto a
A:
	r = ba
	goto B
C:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if t != 0 {
		goto Y
	}
	ah = 0
Z:
	*I(p.Add(a, v(u(c))+292)) = ah
	R = 16
	s = ah
	n = r
aa:
	bj = c + 4 + R
	ai = bj + -16
	aj = d + 348
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if bk != 0 {
		goto ab
	}
	T = aj
	H = aj
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 4))) = T
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if c1 != 0 {
		ar = s
		as = n
		goto n
	}
	c2 = Fn12400(m, n+16, ai)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto ac
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(bj+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4))) = c6
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	*J(p.Add(a, u(n))) = 0
	*I(p.Add(a, v(u(n))+8)) = c7
	*I(p.Add(a, u(H))) = n
	c8 = *I(p.Add(a, u(h)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	if bs == 0 {
		goto ad
	}
	*I(p.Add(a, u(h))) = bs
ad:
	c9 = *I(p.Add(a, v(u(h))+4))
	Fn13373(m, c9, n)
	a = m.M
	da = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, v(u(h))+8)) = da + 1
	if s != 0 {
		goto ae
	}
	bt = 0
	at = R
	bB = bt
	bC = bt
af:
	*I(p.Add(a, v(u(c))+296)) = bC
	*I(p.Add(a, v(u(c))+292)) = bB
	au = c + 288
	db = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	Fn48407(m, db)
	a = m.M
	av = *I(p.Add(a, v(u(au))+4))
	if av == 0 {
		goto ag
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	if bD == 0 {
		bF = av
		goto ah
	}
	V = bD
ai:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if bE != 0 {
		V = bE
		goto ai
	}
	*I(p.Add(a, v(u(au))+4)) = V
	bF = V
ah:
	Fn48407(m, bF)
	a = m.M
ag:
	if at == 272 {
		goto L
	}
	aw = at
	goto j
Y:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if r != ad {
		goto aj
	}
	*I(p.Add(a, u(t))) = 0
	ae = t
ak:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if be == 0 {
		ag = ae
		goto f
	}
	af = be
al:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if bf != 0 {
		af = bf
		goto al
	}
	ae = af
	goto ak
f:
	ah = ag
	goto Z
aj:
	bg = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = bg
	if ad == bg {
		ag = t
		goto f
	}
	E = ad
o:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if bh != 0 {
		E = bh
		goto o
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if bi != 0 {
		E = bi
		goto o
	}
	ag = E
	goto f
am:
	at = 272
	bB = ar
	bC = as
	goto af
n:
	bA = R + 16
	if bA != 288 {
		R = bA
		s = ar
		n = as
		goto aa
	}
	goto am
ab:
	F = aj
	G = bk
	ak = F
	k = G
p:
	bl = k + 16
	cZ = Fn25398(m, ai, bl)
	a = m.M
	if -1 < base.I32_extend8_s(cZ) {
		goto an
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bm != 0 {
		F = k
		G = bm
		ak = F
		k = G
		goto p
	}
	T = k
	H = k
	goto e
ao:
	T = k
	H = bn
	goto e
an:
	c0 = Fn25398(m, bl, ai)
	a = m.M
	if -1 < base.I32_extend8_s(c0) {
		T = k
		H = ak
		goto e
	}
	bn = k + 4
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if bo != 0 {
		F = bn
		G = bo
		ak = F
		k = G
		goto p
	}
	goto ao
ac:
	c4 = i(m.ExcTag)
	dW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4))) = n
	*I(p.Add(a, v(u(c))+292)) = s
	al = c + 288
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	Fn48407(m, c5)
	a = m.M
	am = *I(p.Add(a, v(u(al))+4))
	if am == 0 {
		goto ap
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	if bp == 0 {
		br = am
		goto aq
	}
	U = bp
ar:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if bq != 0 {
		U = bq
		goto ar
	}
	*I(p.Add(a, v(u(al))+4)) = U
	br = U
aq:
	Fn48407(m, br)
	a = m.M
ap:
	{
		m.ExcTag = u(c4)
		m.ExcVals[0] = v(dW)
		m.ExcPending = 1
	}
	goto d
ae:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if w != 0 {
		goto as
	}
	bz = 0
at:
	ar = bz
	as = s
	goto n
as:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if s != an {
		goto au
	}
	*I(p.Add(a, u(w))) = 0
	ao = w
av:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if bu == 0 {
		aq = ao
		goto g
	}
	ap = bu
aw:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if bv != 0 {
		ap = bv
		goto aw
	}
	ao = ap
	goto av
g:
	bz = aq
	goto at
au:
	bw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = bw
	if an == bw {
		aq = w
		goto g
	}
	K = an
q:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if bx != 0 {
		K = bx
		goto q
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if by != 0 {
		K = by
		goto q
	}
	aq = K
	goto g
H:
	L = ay
	N = bG
	az = L
	l = N
r:
	bH = l + 16
	dc = Fn25398(m, o, bH)
	a = m.M
	if -1 < base.I32_extend8_s(dc) {
		goto ax
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bI != 0 {
		L = l
		N = bI
		az = L
		l = N
		goto r
	}
	W = l
	O = l
	goto c
ay:
	W = l
	O = bJ
	goto c
ax:
	dd = Fn25398(m, bH, o)
	a = m.M
	if -1 < base.I32_extend8_s(dd) {
		W = l
		O = az
		goto c
	}
	bJ = l + 4
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if bK != 0 {
		L = bJ
		N = bK
		az = L
		l = N
		goto r
	}
	goto ay
I:
	di = *I(p.Add(a, u(o)))
	dj = *I(p.Add(a, v(u(o))+4))
	Fn16351(m, bL, di, dj)
	a = m.M
	dk = m.ExcPending
	if dk == 0 {
		goto J
	}
	dl = i(m.ExcTag)
	dY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = c + 288
	bN = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	*I(p.Add(a, u(aA))) = bN
	if X == bN {
		goto az
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 1))))
	if dm != 1 {
		goto s
	}
	dn = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 27, 1))))
	if -1 < dn {
		goto s
	}
	do = *I(p.Add(a, v(u(X))+16))
	Fn9058(m, do)
	a = m.M
s:
	Fn9018(m, X, 32)
	a = m.M
az:
	{
		m.ExcTag = u(dl)
		m.ExcVals[0] = v(dY)
		m.ExcPending = 1
	}
	goto d
}
func Fn49858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, b, c, ab, e, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, x, ap, aq, ar, as, at, au, av, aw, ax, ay, az, f, aA i
	var aB, g, aC, y, aD, z, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var h, bk, A, bl, C, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw i
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, k, bI, D, bJ, E i
	var bK, bL, bM, bN, bO, bP, bQ, bR, l, bS, F, bT, G, bU, bV, bW i
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, n, b7, H, b8, K, b9 i
	var ca, cb, cc, cd, ce, cf, o, cg, L, ch, N, ci, cj, ck, cl, cm i
	var cn, co, q, cp, O, cq, P, cr, cs, ct, cu, cv, cw, cx, cy, cz i
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, t i
	var cP, Q, R, d, w, T, cQ, cR, U, cS, cT, cU, cV, r, cW, V i
	var cX, W, cY, cZ, c0, c1, c2, c3, c4, X, s, c5, Y, Z, c6, c7 i
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm i
	var dn, do, dp, dq, dr, ds, dt, du j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aC, bk, bI, bS, b7, cg, cp, cB, cW, cY, c5, c6, c8, dc, dj, dl
	aa = m.G0
	b = aa - 176
	m.G0 = b
	c = Fn23158(m, b+28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	e = c + 8
	ac = Fn9639(m, e, 1509381, 16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9639(m, ac, 1548018, 10)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 60, 4)))
	dn = m.T0[ah].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn8127(m, ae, dn)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9639(m, aj, 1536637, 3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9639(m, al, 1547852, 15)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 60, 4)))
	do = m.T0[aq].(func(*base.Module, i) j)(m, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn8127(m, an, do)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9639(m, as, 1536637, 3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9639(m, au, 1544644, 8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, u(l0)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 68, 4)))
	f = m.T0[az].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aC = base.B2i32(g < 0)
	if g < 0 {
		goto f
	}
	y = f
g:
	aD = *I(p.Add(a, v(u(f))+4))
	if g < 0 {
		goto h
	}
	z = g
i:
	aE = Fn9639(m, aw, y, z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn9639(m, aE, 1536772, 2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9639(m, aG, 1544000, 8)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l0))+120))
	aL = Fn8117(m, aI, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn9639(m, aL, 1536772, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn9639(m, aN, 1541247, 13)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(l0))+124))
	aS = Fn8117(m, aP, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9639(m, aS, 1536772, 2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9639(m, aU, 1537836, 25)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = i(*B(p.Add(a, v(u(l0))+128)))
	aZ = Fn8113(m, aW, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn9639(m, aZ, 1536772, 2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn9639(m, a1, 1545217, 14)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = i(*B(p.Add(a, v(u(l0))+129)))
	a6 = Fn8113(m, a3, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9639(m, a6, 1536772, 2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn9639(m, a8, 1546574, 16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = i(*B(p.Add(a, v(u(l0))+37)))
	bd = Fn8113(m, ba, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn9639(m, bd, 1536772, 2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn9639(m, bf, 1537651, 11)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(l0))+44))
	h = i(*S(p.Add(a, v(u(l0))+55)))
	bk = base.B2i32(h < 0)
	if h < 0 {
		goto j
	}
	A = l0 + 44
k:
	bl = *I(p.Add(a, v(u(l0))+48))
	if h < 0 {
		goto l
	}
	C = h
m:
	bm = Fn9639(m, bh, A, C)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn9639(m, bm, 1536772, 2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn9639(m, bo, 1541099, 10)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = i(*B(p.Add(a, v(u(l0))+36)))
	bt = Fn8113(m, bq, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn9639(m, bt, 1536772, 2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn9639(m, bv, 1540746, 20)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, v(u(l0))+40))
	bA = Fn8119(m, bx, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn9639(m, bA, 1536772, 2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn9639(m, bC, 1512649, 10)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn46547(m, b+16, l0+56)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	bI = base.B2i32(k < 0)
	if k < 0 {
		goto n
	}
	D = b + 16
o:
	bJ = *I(p.Add(a, v(u(b))+20))
	if k < 0 {
		goto p
	}
	E = k
q:
	bK = Fn9639(m, bE, D, E)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
	bM = Fn9639(m, bK, 1536772, 2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	bO = Fn9639(m, bM, 1528814, 18)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	Fn46547(m, b+4, l0+88)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	bR = *I(p.Add(a, v(u(b))+4))
	l = i(*S(p.Add(a, v(u(b))+15)))
	bS = base.B2i32(l < 0)
	if l < 0 {
		goto r
	}
	F = b + 4
s:
	bT = *I(p.Add(a, v(u(b))+8))
	if l < 0 {
		goto t
	}
	G = l
u:
	bU = Fn9639(m, bO, F, G)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	bW = Fn9639(m, bU, 1536772, 2)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	bY = Fn9639(m, bW, 1547664, 19)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	b0 = Fn8127(m, bY, dp)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	b2 = Fn9639(m, b0, 1536637, 3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b4 = Fn9639(m, b2, 1544430, 10)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	b6 = *I(p.Add(a, v(u(l0))+132))
	n = i(*S(p.Add(a, v(u(l0))+143)))
	b7 = base.B2i32(n < 0)
	if n < 0 {
		goto v
	}
	H = l0 + 132
w:
	b8 = *I(p.Add(a, v(u(l0))+136))
	if n < 0 {
		goto x
	}
	K = n
y:
	b9 = Fn9639(m, b4, H, K)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	cb = Fn9639(m, b9, 1536772, 2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	cd = Fn9639(m, cb, 1543474, 20)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	cf = *I(p.Add(a, v(u(l0))+144))
	o = i(*S(p.Add(a, v(u(l0))+155)))
	cg = base.B2i32(o < 0)
	if o < 0 {
		goto z
	}
	L = l0 + 144
A:
	ch = *I(p.Add(a, v(u(l0))+148))
	if o < 0 {
		goto B
	}
	N = o
C:
	ci = Fn9639(m, cd, L, N)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	ck = Fn9639(m, ci, 1536772, 2)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	cm = Fn9639(m, ck, 1543443, 30)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	co = *I(p.Add(a, v(u(l0))+156))
	q = i(*S(p.Add(a, v(u(l0))+167)))
	cp = base.B2i32(q < 0)
	if q < 0 {
		goto D
	}
	O = l0 + 156
E:
	cq = *I(p.Add(a, v(u(l0))+160))
	if q < 0 {
		goto F
	}
	P = q
G:
	cr = Fn9639(m, cm, O, P)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	ct = Fn9639(m, cr, 1536772, 2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	cv = Fn9639(m, ct, 1538113, 12)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	cx = *I(p.Add(a, v(u(l0))+176))
	cy = *I(p.Add(a, v(u(l0))+172))
	cz = Fn8123(m, cv, (cx-cy)>>2)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	cB = Fn9639(m, cz, 1529200, 3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	cJ = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < cJ {
		goto H
	}
	cK = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, cK)
	a = m.M
H:
	cL = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < cL {
		goto I
	}
	cM = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, cM)
	a = m.M
I:
	cN = *I(p.Add(a, u(l0)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 232, 4)))
	t = m.T0[cO].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if Q == R {
		goto J
	}
	d = Q
K:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	if w != 0 {
		goto L
	}
	T = 0
M:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ+-20)), 0, 4)))
	U = T + cR
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	m.T0[cT].(func(*base.Module, i, i))(m, U, b+16)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto e
	}
	cV = *I(p.Add(a, v(u(b))+16))
	r = i(*S(p.Add(a, v(u(b))+27)))
	cW = base.B2i32(r < 0)
	if r < 0 {
		goto N
	}
	V = b + 16
O:
	cX = *I(p.Add(a, v(u(b))+20))
	if r < 0 {
		goto P
	}
	W = r
Q:
	cY = Fn9639(m, e, V, W)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto e
	}
	c3 = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < c3 {
		goto R
	}
	c4 = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, c4)
	a = m.M
R:
	X = d + 4
	s = *I(p.Add(a, v(u(t))+4))
	c5 = base.B2i32(d == s)
	if d == s {
		goto S
	}
	Y = X
T:
	if d == s {
		goto U
	}
	Z = X
V:
	if Z != R {
		d = Y
		goto K
	}
J:
	c6 = Fn9639(m, e, 1529186, 2)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = Fn9639(m, e, 10484, 2)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn23159(m, b+16, c+12, b+4)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	de = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < de {
		goto W
	}
	df = *I(p.Add(a, u(l1)))
	Fn9058(m, df)
	a = m.M
W:
	du = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(l1))) = du
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = dg
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	dh = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < dh {
		goto X
	}
	di = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, di)
	a = m.M
X:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	dj = Fn8423(m, c+16)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto d
	}
	dl = Fn8075(m, c+64)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto d
	}
	m.G0 = b + 176
	return
a:
	db = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dc = Fn23160(m, c)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto d
	}
	{
		m.ExcTag = u(db)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
d:
	return
f:
	y = aB
	goto g
h:
	z = aD
	goto i
j:
	A = bj
	goto k
l:
	C = bl
	goto m
c:
	cG = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < cH {
		goto Y
	}
	cI = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, cI)
	a = m.M
Y:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto a
n:
	D = bH
	goto o
p:
	E = bJ
	goto q
b:
	cD = i(m.ExcTag)
	dq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < cE {
		goto Z
	}
	cF = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, cF)
	a = m.M
Z:
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(dq)
		m.ExcPending = 1
	}
	goto c
r:
	F = bR
	goto s
t:
	G = bT
	goto u
v:
	H = b6
	goto w
x:
	K = b8
	goto y
z:
	L = cf
	goto A
B:
	N = ch
	goto C
D:
	O = co
	goto E
F:
	P = cq
	goto G
e:
	c0 = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < c1 {
		goto aa
	}
	c2 = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, c2)
	a = m.M
aa:
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto a
L:
	T = w + 4
	goto M
N:
	V = cV
	goto O
P:
	W = cX
	goto Q
S:
	Y = d
	goto T
U:
	Z = s
	goto V
}
func Fn51696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, b, c, an, ao, d, ap, aq, ar, g, as, A, at, C, au, av i
	var aw, ax, ay, h, az, D, aA, E, aB, aC, aD, aE, aF, aG, aH, k i
	var aI, F, aJ, G, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, H, K, L, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh, l, bi, N, bj, O, bk, bl i
	var bm, bn, bo, bp, bq, n, br, P, bs, Q, bt, bu, bv, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, o, bN i
	var R, bO, T, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 i
	var b2, b3, b4, b5, b6, b7, w, b8, U, V, e, x, W, b9, ca, X i
	var cb, cc, cd, ce, q, cf, Y, cg, Z, ch, ci, cj, ck, cl, cm, cn i
	var aa, r, co, ab, ac, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz i
	var cA, y, cB, ad, ae, f, z, af, cC, cD, ag, cE, cF, cG, cH, s i
	var cI, ah, cJ, ai, cK, cL, cM, cN, cO, cP, cQ, aj, t, cR, ak, al i
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 i
	var c8, c9, da, db, dc i
	var dd, de, df, dg, dh, di, dj j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = as, az, aI, bi, br, bN, bZ, cf, ch, co, cp, cx, cI, cK, cR, cS
	_, _, _, _ = cU, c0, c9, db
	am = m.G0
	b = am - 192
	m.G0 = b
	c = Fn23158(m, b+40)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	Fn48778(m, l0, b+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = c + 8
	ap = Fn9639(m, d, 1509398, 15)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(b))+24))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	as = base.B2i32(g < 0)
	if g < 0 {
		goto f
	}
	A = b + 24
g:
	at = *I(p.Add(a, v(u(b))+28))
	if g < 0 {
		goto h
	}
	C = g
i:
	au = Fn9639(m, ap, A, C)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9639(m, au, 1540786, 14)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 163, 1))))
	az = base.B2i32(h < 0)
	if h < 0 {
		goto j
	}
	D = l0 + 152
k:
	aA = *I(p.Add(a, v(u(l0))+156))
	if h < 0 {
		goto l
	}
	E = h
m:
	aB = Fn9639(m, aw, D, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9639(m, aB, 1536772, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn9639(m, aD, 1548362, 19)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 175, 1))))
	aI = base.B2i32(k < 0)
	if k < 0 {
		goto n
	}
	F = l0 + 164
o:
	aJ = *I(p.Add(a, v(u(l0))+168))
	if k < 0 {
		goto p
	}
	G = k
q:
	aK = Fn9639(m, aF, F, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn9639(m, aK, 1536772, 2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9639(m, aM, 1540612, 16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(l0))+140))
	aR = Fn8117(m, aO, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn9639(m, aR, 1536772, 2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn9639(m, aT, 1545232, 16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	H = i(*B(p.Add(a, v(u(l0))+136)))
	if H != 0 {
		goto r
	}
	K = 254631
s:
	if H != 0 {
		goto t
	}
	L = 2
u:
	aX = Fn9639(m, aV, K, L)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn9639(m, aX, 1536772, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn9639(m, aZ, 1541247, 13)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(l0))+144))
	a4 = Fn8117(m, a1, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9639(m, a4, 1536772, 2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9639(m, a6, 1543967, 17)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l0))+148))
	bb = Fn8117(m, a8, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn9639(m, bb, 1536772, 2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn9639(m, bd, 1539690, 16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 187, 1))))
	bi = base.B2i32(l < 0)
	if l < 0 {
		goto v
	}
	N = l0 + 176
w:
	bj = *I(p.Add(a, v(u(l0))+180))
	if l < 0 {
		goto x
	}
	O = l
y:
	bk = Fn9639(m, bf, N, O)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9639(m, bk, 1536772, 2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn9639(m, bm, 1537282, 16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 199, 1))))
	br = base.B2i32(n < 0)
	if n < 0 {
		goto z
	}
	P = l0 + 188
A:
	bs = *I(p.Add(a, v(u(l0))+192))
	if n < 0 {
		goto B
	}
	Q = n
C:
	bt = Fn9639(m, bo, P, Q)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn9639(m, bt, 1536772, 2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn9639(m, bv, 1547757, 26)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8)))
	bz = Fn8127(m, bx, dd)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn9639(m, bz, 1536637, 3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn9639(m, bB, 1547784, 30)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 8)))
	bF = Fn8127(m, bD, de)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn9639(m, bF, 1536637, 3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn9639(m, bH, 1538677, 16)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn46547(m, b+8, l0+200)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, v(u(b))+8))
	o = i(*S(p.Add(a, v(u(b))+19)))
	bN = base.B2i32(o < 0)
	if o < 0 {
		goto D
	}
	R = b + 8
E:
	bO = *I(p.Add(a, v(u(b))+12))
	if o < 0 {
		goto F
	}
	T = o
G:
	bP = Fn9639(m, bJ, R, T)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = Fn9639(m, bP, 1536772, 2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	bT = Fn9639(m, bR, 1538732, 10)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	bV = *I(p.Add(a, v(u(l0))+236))
	bW = *I(p.Add(a, v(u(l0))+232))
	bX = Fn8123(m, bT, (bV-bW)>>2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	bZ = Fn9639(m, bX, 1529200, 3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	b4 = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < b4 {
		goto H
	}
	b5 = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, b5)
	a = m.M
H:
	b6 = *I(p.Add(a, u(l0)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 256, 4)))
	w = m.T0[b7].(func(*base.Module, i) i)(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if U == V {
		goto I
	}
	e = U
J:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+8)) = 0
	if x != 0 {
		goto K
	}
	W = 0
L:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9+-20)), 0, 4)))
	X = W + ca
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	m.T0[cc].(func(*base.Module, i, i))(m, X, b+8)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto d
	}
	ce = *I(p.Add(a, v(u(b))+8))
	q = i(*S(p.Add(a, v(u(b))+19)))
	cf = base.B2i32(q < 0)
	if q < 0 {
		goto M
	}
	Y = b + 8
N:
	cg = *I(p.Add(a, v(u(b))+12))
	if q < 0 {
		goto O
	}
	Z = q
P:
	ch = Fn9639(m, d, Y, Z)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto d
	}
	cm = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < cm {
		goto Q
	}
	cn = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, cn)
	a = m.M
Q:
	aa = e + 4
	r = *I(p.Add(a, v(u(w))+4))
	co = base.B2i32(e == r)
	if e == r {
		goto R
	}
	ab = aa
S:
	if e == r {
		goto T
	}
	ac = aa
U:
	if ac != V {
		e = ab
		goto J
	}
I:
	cp = Fn9639(m, d, 1529186, 2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn9639(m, d, 1027194, 11)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *I(p.Add(a, v(u(l0))+260))
	cu = *I(p.Add(a, v(u(l0))+256))
	cv = Fn8123(m, cr, (ct-cu)>>2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn9639(m, cv, 1529200, 3)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *I(p.Add(a, u(l0)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 264, 4)))
	y = m.T0[cA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if ad == ae {
		goto V
	}
	f = ad
W:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+8)) = 0
	if z != 0 {
		goto X
	}
	af = 0
Y:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC+-20)), 0, 4)))
	ag = af + cD
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 4)))
	m.T0[cF].(func(*base.Module, i, i))(m, ag, b+8)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto e
	}
	cH = *I(p.Add(a, v(u(b))+8))
	s = i(*S(p.Add(a, v(u(b))+19)))
	cI = base.B2i32(s < 0)
	if s < 0 {
		goto Z
	}
	ah = b + 8
aa:
	cJ = *I(p.Add(a, v(u(b))+12))
	if s < 0 {
		goto ab
	}
	ai = s
ac:
	cK = Fn9639(m, d, ah, ai)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto e
	}
	cP = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < cP {
		goto ad
	}
	cQ = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, cQ)
	a = m.M
ad:
	aj = f + 4
	t = *I(p.Add(a, v(u(y))+4))
	cR = base.B2i32(f == t)
	if f == t {
		goto ae
	}
	ak = aj
af:
	if f == t {
		goto ag
	}
	al = aj
ah:
	if al != ae {
		f = ak
		goto W
	}
V:
	cS = Fn9639(m, d, 1529186, 2)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn9639(m, d, 10484, 2)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn23159(m, b+8, c+12, b+191)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < c2 {
		goto ai
	}
	c3 = *I(p.Add(a, u(l1)))
	Fn9058(m, c3)
	a = m.M
ai:
	dj = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(l1))) = dj
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = c4
	c5 = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < c5 {
		goto aj
	}
	c6 = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, c6)
	a = m.M
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	c7 = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < c7 {
		goto ak
	}
	c8 = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, c8)
	a = m.M
ak:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	c9 = Fn8423(m, c+16)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto c
	}
	db = Fn8075(m, c+64)
	a = m.M
	dc = m.ExcPending
	if dc == 0 {
		m.G0 = b + 192
		return
	}
c:
	return
a:
	cX = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < cY {
		goto al
	}
	cZ = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, cZ)
	a = m.M
al:
	c0 = Fn23160(m, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto c
	}
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto c
f:
	A = ar
	goto g
h:
	C = at
	goto i
j:
	D = ay
	goto k
l:
	E = aA
	goto m
n:
	F = aH
	goto o
p:
	G = aJ
	goto q
r:
	K = 141149
	goto s
t:
	L = 3
	goto u
v:
	N = bh
	goto w
x:
	O = bj
	goto y
z:
	P = bq
	goto A
B:
	Q = bs
	goto C
b:
	b1 = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < b2 {
		goto am
	}
	b3 = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, b3)
	a = m.M
am:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
D:
	R = bM
	goto E
F:
	T = bO
	goto G
d:
	cj = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < ck {
		goto an
	}
	cl = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, cl)
	a = m.M
an:
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
K:
	W = x + 4
	goto L
M:
	Y = ce
	goto N
O:
	Z = cg
	goto P
R:
	ab = e
	goto S
T:
	ac = r
	goto U
e:
	cM = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < cN {
		goto ao
	}
	cO = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, cO)
	a = m.M
ao:
	{
		m.ExcTag = u(cM)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto a
X:
	af = z + 4
	goto Y
Z:
	ah = cH
	goto aa
ab:
	ai = cJ
	goto ac
ae:
	ak = f
	goto af
ag:
	al = t
	goto ah
}
func Fn54106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aP, c, w, aQ, N, aR, aS, x, aT, aU, aV, O, aW, aX, aY, e i
	var aZ, a0, a1, P, a2, a3, q, a4, a5, a6, a7, a8, a9, Q, ba, bb i
	var bc, bd, be, R, y, T, W, X, z, r, Y, Z, bf, bg, bh, aa i
	var bi, bj, bk, bl, bm, ab, bn, bo, ac, bp, bq, A, br, bs, bt, bu i
	var bv, ad, bw, bx, C, by, ae, bz, bA, af, ag, bB, bC, bD, ah, bE i
	var bF, ai, bG, aj, bH, bI, ak, bJ, bK, bL, bM, bN, bO, al, am, bP i
	var an, D, ao, f, ap, aq, ar, as, bQ, at, E, au, av, aw, bR, ax i
	var F, ay, s i
	var az, G, aA, bS, l, aB, bT, K, aC, g, aD, aE, t, aF, aG, aH j
	var aI, aJ, L, bU, aK, aL, bV, aM, aN, bW, bX, n, aO, o, d, bY j
	var bZ j
	_, _, _, _, _, _ = a2, a8, bB, bJ, bN, bX
	aP = m.G0
	c = aP - 3520
	m.G0 = c
	if l3 != 0 {
		goto h
	}
	w = l2
i:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if l3 != 0 {
		goto j
	}
	N = 208
k:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+N)), 0, 4)))
	az = m.T0[aR].(func(*base.Module, i) j)(m, w)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	G = 0
	x = 14870720
	aA = 0
l:
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(x+base.I32_wrap_i64(j(v(az)>>(uint(G)%64)))&255<<6)), 0, 8)))
	l = bS ^ aA
	aB = G + 8
	if aB != 64 {
		G = aB
		x = x + 8
		aA = l
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3516, 4))) = 399
	*I(p.Add(a, v(u(c))+3512)) = 517148
	bT = *J(p.Add(a, v(u(c))+3512))
	*J(p.Add(a, v(u(c))+24)) = bT
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, aT, c+24)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *I(p.Add(a, k[70]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 44, 4)))
	Fn52871(m, c+1080, O+16, c+2920)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	K = *J(p.Add(a, v(u(c))+1088))
	aC = 0
	g = 32
	aD = j(v(l) >> (uint(g) % 64))
	aE = j(v(K) >> (uint(g) % 64))
	t = 4294967295
	aF = l & t
	aG = K & t
	aH = aF * aG
	aI = j(v(aH)>>(uint(g)%64)) + aF*aE
	aJ = aI&t + aD*aG
	*J(p.Add(a, v(u(c))+8)) = aC*K + aC*l + aD*aE + j(v(aI)>>(uint(g)%64)) + j(v(aJ)>>(uint(g)%64))
	*J(p.Add(a, u(c))) = aJ<<(uint(g)%64) | aH&t
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	L = *J(p.Add(a, v(u(c))+1080))
	bU = *J(p.Add(a, v(u(c))+8))
	aK = l - L*bU
	if v(aK) < v(L) {
		goto m
	}
	aL = L
n:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+base.I32_wrap_i64(aK-aL)<<2)), 0, 4)))
	e = aY
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = e
	if e == 0 {
		goto e
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if bV == az {
		goto p
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4)))
	e = aZ
	goto o
h:
	w = l3
	goto i
j:
	N = 116
	goto k
b:
	return 0
m:
	aL = 0
	goto n
e:
	a3 = 0
	q = *I(p.Add(a, k[70]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(a3))
	a4 = base.AtomicLoad32_8u(m, q, i(28))
	if a4 != 1 {
		goto q
	}
	a5 = 0
	base.AtomicStore32_8(m, q, i(28), a5)
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn57688(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[71])) = a9 + 1
q:
	Q = 0
	ba = *I(p.Add(a, u(l5)))
	if ba != 0 {
		s = Q
		goto d
	}
	if l6 == 0 {
		goto r
	}
	if l3 == 0 {
		goto s
	}
	bb = Fn54107(m, l1, l6, l4, l3, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	R = bb
t:
	*I(p.Add(a, u(l5))) = R
	s = Q
d:
	m.G0 = c + 3520
	return s
p:
	a0 = 0
	a1 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if a1&16 == a0 {
		goto f
	}
	P = 0
	a2 = 18427480
	aM = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, P, i(18427480), 8)))))
	aN = aM + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, P, i(18427480), 8))), v(aN))
	bW = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if aM < bW {
		goto f
	}
	*J(p.Add(a, k[72])) = aN
f:
	bX = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, e, i(336), 8))), base.Ui64(j(1))))
	goto e
r:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2956)), 0, 1))) = b(y)
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2976)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2984)), 0, 8))) = n
	*J(p.Add(a, v(u(c))+2948)) = n
	*J(p.Add(a, v(u(c))+2940)) = 2199023256064
	T = 18399584
	*I(p.Add(a, v(u(c))+2936)) = T
	*I(p.Add(a, v(u(c))+2932)) = T
	*I(p.Add(a, v(u(c))+2928)) = y
	*J(p.Add(a, v(u(c))+2920)) = n
	*I(p.Add(a, v(u(c))+2964)) = y
	*J(p.Add(a, v(u(c))+2968)) = n
	*I(p.Add(a, v(u(c))+2960)) = 4192
	base.MemoryFill(m, c+3016, i(0), i(69))
	base.MemoryFill(m, c+3088, i(0), i(68))
	aO = *J(p.Add(a, k[73]))
	*J(p.Add(a, v(u(c))+3164)) = aO
	*J(p.Add(a, v(u(c))+3156)) = aO
	base.MemoryFill(m, c+3176, i(0), i(137))
	base.MemoryFill(m, c+3316, i(0), i(65))
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3400)), 0, 1))) = b(W)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3392)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3416)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3424)), 0, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3432)), 0, 1))) = b(W)
	*J(p.Add(a, v(u(c))+3384)) = o
	*J(p.Add(a, v(u(c))+3408)) = o
	base.MemoryFill(m, c+3436, i(0), i(69))
	X = 0
	*B(p.Add(a, v(u(c))+1180)) = b(X)
	*I(p.Add(a, v(u(c))+1176)) = X
	*J(p.Add(a, v(u(c))+1168)) = 0
	base.MemoryFill(m, c+1080, i(0), i(84))
	base.MemoryFill(m, c+1184, i(0), i(84))
	z = 0
	*I(p.Add(a, v(u(c))+2804)) = z
	*H(p.Add(a, v(u(c))+1284)) = h(z)
	*I(p.Add(a, v(u(c))+1280)) = z
	*J(p.Add(a, v(u(c))+1272)) = -1
	base.MemoryFill(m, c+1288, i(0), i(1514))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2832)), 0, 1))) = b(r)
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2852)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2860)), 0, 1))) = b(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2872)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2877)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2896)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2904)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2912)), 0, 1))) = b(r)
	*J(p.Add(a, v(u(c))+2824)) = d
	*J(p.Add(a, v(u(c))+2816)) = 2199023256064
	Y = 18399584
	*I(p.Add(a, v(u(c))+2812)) = Y
	*I(p.Add(a, v(u(c))+2808)) = Y
	*I(p.Add(a, v(u(c))+2840)) = r
	*J(p.Add(a, v(u(c))+2844)) = d
	*I(p.Add(a, v(u(c))+2836)) = 4192
	*J(p.Add(a, v(u(c))+2864)) = d
	*J(p.Add(a, v(u(c))+2888)) = d
	Z = Fn54105(m, l0, l1, l2, l4, c+2920, c+1080)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if Z != 0 {
		f = Z
		goto c
	}
	if l4 != 0 {
		ah = l4
		goto g
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+-148)), 0, 4)))
	aa = l2 + bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 48, 4)))
	bY = m.T0[bj].(func(*base.Module, i) j)(m, aa)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn46900(m, l1, bY, c+32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto u
	}
	f = 1
c:
	ap = *I(p.Add(a, v(u(c))+2864))
	aq = 0
	*I(p.Add(a, v(u(c))+2864)) = aq
	if ap == aq {
		goto v
	}
	Fn9058(m, ap)
	a = m.M
v:
	ar = *I(p.Add(a, v(u(c))+2804))
	if ar == 0 {
		goto w
	}
	as = 0
	*I(p.Add(a, v(u(c))+2804)) = as
	bQ = *I(p.Add(a, v(u(c))+2820))
	*I(p.Add(a, v(u(c))+2816)) = bQ
	*I(p.Add(a, v(u(c))+2828)) = as
	at = 18399584
	*I(p.Add(a, v(u(c))+2812)) = at
	*I(p.Add(a, v(u(c))+2808)) = at
	E = ar
x:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, E)
	a = m.M
	if au != 0 {
		E = au
		goto x
	}
w:
	av = *I(p.Add(a, v(u(c))+2928))
	if av == 0 {
		s = f
		goto d
	}
	aw = 0
	*I(p.Add(a, v(u(c))+2928)) = aw
	bR = *I(p.Add(a, v(u(c))+2944))
	*I(p.Add(a, v(u(c))+2940)) = bR
	*I(p.Add(a, v(u(c))+2952)) = aw
	ax = 18399584
	*I(p.Add(a, v(u(c))+2936)) = ax
	*I(p.Add(a, v(u(c))+2932)) = ax
	F = av
y:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, F)
	a = m.M
	if ay != 0 {
		F = ay
		goto y
	}
	s = f
	goto d
s:
	bd = Fn54108(m, l1, l6, l4, l2, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	R = bd
	goto t
a:
	bM = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = Fn14699(m, c+1080)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2928, 4)))
	if al == 0 {
		goto z
	}
	am = 0
	*I(p.Add(a, v(u(c))+2928)) = am
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2944, 4)))
	*I(p.Add(a, v(u(c))+2940)) = bP
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2952, 4))) = am
	an = 18399584
	*I(p.Add(a, v(u(c))+2936)) = an
	*I(p.Add(a, v(u(c))+2932)) = an
	D = al
A:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, D)
	a = m.M
	if ao != 0 {
		D = ao
		goto A
	}
z:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto b
g:
	bE = Fn52861(m, c+32, ah)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		f = 68
		goto c
	}
	if l3 != 0 {
		goto B
	}
	ai = Fn54108(m, l1, c+1080, c+32, l2, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*I(p.Add(a, u(l5))) = ai
	if ai != 0 {
		goto C
	}
	aj = 168
D:
	ak = aj
E:
	bJ = Fn28100(m, c+1080, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn28089(m, c+2920)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	f = ak
	goto c
u:
	ab = *I(p.Add(a, v(u(c))+32))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+-48)), 0, 4)))
	ac = ab + bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 20, 4)))
	A = m.T0[bq].(func(*base.Module, i) i)(m, ac)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	bu = *I(p.Add(a, u(l2)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu+-48)), 0, 4)))
	ad = l2 + bv
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 20, 4)))
	C = m.T0[bx].(func(*base.Module, i) i)(m, ad)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bt < 0 {
		goto F
	}
	ae = A
G:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if bA < 0 {
		goto H
	}
	af = C
I:
	ag = 0
	bB = Fn26991(m, c+560, 512, ae, af, ag, ag, c+559)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = i(*B(p.Add(a, v(u(c))+559)))
	if bD != 0 {
		f = 68
		goto c
	}
	ah = c + 560
	goto g
F:
	ae = bs
	goto G
H:
	af = bz
	goto I
B:
	bH = Fn54107(m, l1, c+1080, c+32, l3, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*I(p.Add(a, u(l5))) = bH
	ak = 0
	goto E
C:
	aj = 0
	goto D
}
func Fn54996(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int64 {
	a := m.M
	var f7, b, f8, f9, b7, ga, gb, gc, d, f, g, as, gd, b8, b9, ca i
	var aW, cb, ge, cc, gf, cd, aX, gg, aY, gh, ce, aZ, h, at, gi, a0 i
	var gj, au, cf, cg, gk, ch, ci, cj, ck, gl, cl, cm, cn, co, a1, gm i
	var gn, a2, k, cp, cq, cr, cs, gp, ct, gq, gr, cu, a3, gs, cv, cw i
	var a4, cx, a5, S, a6, l, gt, gu, gv, a7, a8, n, gw, cy, gx, o i
	var gy, a9, gz, F, c, T, gA, ba, gB, av, cz, cA, gC, cB, cC, cD i
	var cE, gD, cF, cG, cH, G, U, gE, bb, gF, aw, cI, cJ, gG, cK, cL i
	var cM, cN, gH, cO, cP, bc, V, cQ, cR, gI, ax, ay, H, cS, cT, cU i
	var cV, cW, cX, cY, cZ, q, W, c0, c1, bd, c2, c3, c4, gJ, be, c5 i
	var bf, gK, c6, c7, gL, c8, c9, az, X, da, db, gM, aA, aB, K, dc i
	var dd, de, df, dg, dh, di, dj, r, Y, dk, dl, bg, dm, dn, do, gN i
	var bh, dp, bi, gO, dq, dr, gP, ds, dt, bj, bk, Z, aa, bl, du, dv i
	var gQ, aC, aD, L, dw, dx, dy, dz, dA, dB, dC, dD, s, ab, dE, dF i
	var bm, dG, dH, dI, gR, bn, dJ, bo, gS, dK, dL, gT, dM, dN, bp, dO i
	var gU, ac, bq, dP, dQ, gV, aE, aF, N, dR, dS, dT, dU, dV, dW, dX i
	var dY, t, ad, dZ, d0, br, d1, d2, d3, gW, bs, d4, bt, gX, d5, d6 i
	var gY, d7, d8, aG, gZ, g0, g1, bu, d9, g2, g3, ea, g4, eb, ec, aH i
	var ae, g5, bv, g6, aI, ed, ee, g7, ef, eg, eh, ei, g8, ej, ek, g9 i
	var w, bw, af, bx, el, ha, ag, aJ, x, em, en, eo, ep, by, eq, y i
	var O, er, es, et, eu, ev, ew, hb, bz, ex, ey, ez, aK, bA, hc, hd i
	var eA, eB, eC, he, ah, bB, bC, eD, eE, hf, ai, aL, z, eF, eG, eH i
	var eI, bD, eJ, A, P, eK, eL, eM, eN, eO, eP, hg, bE, eQ, eR, eS i
	var aM, bF, hh, hi, eT, eU, eV, bG, bH, aN, aj, bI, eW, eX, hj, ak i
	var aO, B, eY, eZ, e0, e1, bJ, e2, C, Q, e3, e4, e5, e6, e7, e8 i
	var hk, bK, e9, fa, fb, aP, bL, hl, hm, fc, fd, fe, bM, ff, bN, al i
	var fg, fh, hn, am, aQ, D, fi, fj, fk, fl, bO, fm, E, R, fn, fo i
	var fp, fq, fr, fs, ho, bP, ft, fu, fv, aR, bQ, hp, hq, fw, fx, fy i
	var bR, aS, hr, fz, fA, bS, bT, fB, fC, fD, hs, ht, hu, hv, an, ao i
	var fE, hw, hx, fF, ap, hy, bU, hz, aT, fG, fH, hA, fI, fJ, fK, fL i
	var hB, fM, fN, hC, fO, bV, hD, bW, hE, hF, fP, hG i
	var aU, fQ, fR, bX, bY, bZ, fS, b0, hH, hI, b1, aq, hJ, hK, e, aV j
	var hL, fT, hM, hN, hO, hP, fU, hQ, hR, hS, fV, b2, hT, fW, hU, hV j
	var hW, fX, b3, hX, fY, hY, hZ, h0, fZ, f0, h1, f1, h2, h3, h4, h5 j
	var f2, h6, h7, h8, f3, b4, h9, f4, ia, ib, ic, f5, b5, id, f6, ie j
	var ig, ih, ii, ij, b6, ar j
	_, _, _ = gb, gd, hE
	f7 = m.G0
	b = f7 - 272
	m.G0 = b
	aU = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8))) = aU
	f8 = Fn54991(m, l0, l3, b+216)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	if f8 == 0 {
		goto n
	}
	fQ = *J(p.Add(a, v(u(b))+216))
	if fQ != l1 {
		goto o
	}
n:
	b7 = Fn52838(m, b+64, 3, 13578)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4))) = 11150376
	gb = Fn59015(m, b7)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	ar = aU
b:
	m.G0 = b + 272
	return ar
o:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	g = d + i(u(f)>>5)&134217724
	as = *I(p.Add(a, v(u(l0))+64))
	gd = base.B2i32(as != d)
	if as != d {
		goto p
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	fR = 0
	cd = b8
	aX = d + i(u(b8+f)>>5)&134217724
	bX = fR
	bY = fR
q:
	bZ = bX | base.I64_extend_i32_u(g)
	fS = j(v(bX) >> 32)
	if bY == fS {
		aq = bZ
		goto d
	}
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	aY = 5
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ce = (base.I32_wrap_i64(bY)-gg)>>(uint(aY)%32) + (aX-g)<<(uint(aY)%32) - (base.I32_wrap_i64(fS)-gh)>>(uint(aY)%32)
	if ce == 0 {
		aq = bZ
		goto d
	}
	aZ = ce
	b0 = bZ
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 256, 8))) = b0
	h = b + 256
	at = i(u(aZ) >> 1)
	if at == 0 {
		goto s
	}
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	a0 = *I(p.Add(a, u(h)))
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	au = (gi-gj)>>5 + at
	if au < 1 {
		goto t
	}
	cf = 5
	cg = a0 + i(u(au)>>(uint(cf)%32))&134217724
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	cl = gk + au&127<<(uint(cf)%32)
	cm = cg
u:
	*I(p.Add(a, v(u(h))+4)) = cl
	*I(p.Add(a, u(h))) = cm
s:
	cn = *I(p.Add(a, v(u(b))+260))
	hH = *J(p.Add(a, base.MemoryEA(m, v(u(cn)), 8, 8)))
	if v(hH) < v(fQ) {
		goto v
	}
	a2 = at
	b1 = b0
w:
	if a2 != 0 {
		aZ = a2
		b0 = b1
		goto r
	}
	aq = b1
d:
	k = base.I32_wrap_i64(j(v(aq) >> 32))
	if as != d {
		goto x
	}
	if 4294967296 <= v(aq) {
		goto e
	}
	ar = aU
	goto b
a:
	return 0
p:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	ca = b9 + f
	aW = 5
	cb = d + i(u(ca)>>(uint(aW)%32))&134217724
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	cc = 127
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cd = b9
	aX = cb
	bX = base.I64_extend_i32_u(gf+f&cc<<(uint(aW)%32)) << 32
	bY = base.I64_extend_i32_u(ge + ca&cc<<(uint(aW)%32))
	goto q
t:
	ch = 127
	ci = ch - au
	cj = 5
	ck = a0 - i(u(ci)>>(uint(cj)%32))&134217724
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	cl = gl + (ci^-1)&ch<<(uint(cj)%32)
	cm = ck
	goto u
v:
	co = cn + 32
	*I(p.Add(a, v(u(b))+260)) = co
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if co-gm != 4096 {
		goto y
	}
	*I(p.Add(a, u(h))) = a1 + 4
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	*I(p.Add(a, v(u(b))+260)) = gn
y:
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	a2 = aZ + (at ^ -1)
	b1 = hI
	goto w
f:
	hK = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	if a5 == S {
		goto g
	}
	a6 = g
	l = a5
z:
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	gu = Fn55072(m, l0, gt, l1)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu == 0 {
		goto A
	}
	a7 = *I(p.Add(a, v(u(l0))+60))
	a8 = *I(p.Add(a, v(u(l0))+72))
	n = a7 + i(u(a8)>>5)&134217724
	gw = *I(p.Add(a, v(u(l0))+64))
	cy = base.B2i32(gw == a7)
	if cy == 0 {
		goto B
	}
	o = 0
C:
	if l != o {
		goto D
	}
	F = 0
	c = l
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4))) = c
	*I(p.Add(a, v(u(b))+240)) = n
	T = b + 240
	if F == 0 {
		goto F
	}
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	ba = *I(p.Add(a, u(T)))
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	av = (gA-gB)>>5 + F
	if av < 1 {
		goto G
	}
	cz = 5
	cA = ba + i(u(av)>>(uint(cz)%32))&134217724
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	cF = gC + av&127<<(uint(cz)%32)
	cG = cA
H:
	*I(p.Add(a, v(u(T))+4)) = cF
	*I(p.Add(a, u(T))) = cG
F:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	cH = *I(p.Add(a, v(u(l0))+76))
	if u(i(u(cH+-1)>>1)) < u(F) {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 256, 8))) = e
	G = base.I32_wrap_i64(j(v(e) >> 32))
	U = b + 256
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	bb = *I(p.Add(a, u(U)))
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	aw = (gE-gF)>>5 + 1
	if aw < 1 {
		goto J
	}
	cI = 5
	cJ = bb + i(u(aw)>>(uint(cI)%32))&134217724
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	cO = gG + aw&127<<(uint(cI)%32)
	cP = cJ
K:
	*I(p.Add(a, v(u(U))+4)) = cO
	*I(p.Add(a, u(U))) = cP
	aV = *J(p.Add(a, u(U)))
	bc = base.I32_wrap_i64(e)
	if n != bc {
		goto L
	}
	*J(p.Add(a, v(u(b))+248)) = aV
	*J(p.Add(a, v(u(b))+32)) = aV
	V = b + 256
	cQ = b + 32
	if c != G {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = c
	hL = *J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 8))) = hL
h:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if aG == 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = aG
	gZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	Fn9018(m, aG, gZ-aG)
	a = m.M
N:
	g0 = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+76)) = g0 + -1
	g1 = *I(p.Add(a, v(u(l0))+72))
	bu = g1 + 1
	*I(p.Add(a, v(u(l0))+72)) = bu
	d9 = *I(p.Add(a, v(u(l0))+60))
	if u(bu) < 256 {
		an = d9
		ao = bu
		goto c
	}
	g2 = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	Fn9018(m, g2, 4096)
	a = m.M
	g3 = *I(p.Add(a, v(u(l0))+60))
	ea = g3 + 4
	*I(p.Add(a, v(u(l0))+60)) = ea
	g4 = *I(p.Add(a, v(u(l0))+72))
	eb = g4 + -128
	*I(p.Add(a, v(u(l0))+72)) = eb
	an = ea
	ao = eb
c:
	fE = an + i(u(ao)>>5)&134217724
	hw = *I(p.Add(a, v(u(l0))+64))
	if hw != an {
		goto O
	}
	fF = 0
P:
	*I(p.Add(a, v(u(b))+260)) = fF
	*I(p.Add(a, v(u(b))+256)) = fE
	ap = b + 256
	if F == 0 {
		goto Q
	}
	hy = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	bU = *I(p.Add(a, u(ap)))
	hz = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	aT = (hy-hz)>>5 + F
	if aT < 1 {
		goto R
	}
	fG = 5
	fH = bU + i(u(aT)>>(uint(fG)%32))&134217724
	hA = *I(p.Add(a, base.MemoryEA(m, v(u(fH)), 0, 4)))
	fM = hA + aT&127<<(uint(fG)%32)
	fN = fH
S:
	*I(p.Add(a, v(u(ap))+4)) = fM
	*I(p.Add(a, u(ap))) = fN
Q:
	hC = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	fO = *I(p.Add(a, v(u(b))+260))
	if S == fO {
		goto g
	}
	a6 = hC
	l = fO
	goto z
i:
	cx = cv + cw<<5
	if a4 == cx {
		ar = aU
		goto b
	}
	a5 = cx
	S = a4
	goto f
j:
	if as != d {
		goto T
	}
	a5 = 0
	S = a3
	goto f
k:
	ct = base.I32_wrap_i64(aq)
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4)))
	if gq != k {
		cu = k
		goto U
	}
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(ct+-4)), 0, 4)))
	cu = gr + 4096
U:
	a3 = cu + -32
	goto j
e:
	hJ = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if hJ == l3 {
		a3 = k
		goto j
	}
	goto k
x:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cq = f & 127
	if cp+cq<<5 == k {
		cv = cp
		cw = cq
		a4 = k
		goto i
	}
	cr = cd + f
	cs = 5
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(cr)>>(uint(cs)%32))&134217724)), 0, 4)))
	if gp+cr&127<<(uint(cs)%32) == k {
		goto k
	}
	goto e
T:
	gs = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cv = gs
	cw = f & 127
	a4 = a3
	goto i
l:
	hD = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	if hD == 0 {
		ar = b6
		goto b
	}
	bW = 0
V:
	hE = Fn55072(m, l0, bW, l1)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	fP = bW + 1
	hG = *I(p.Add(a, u(bV)))
	if u(fP) < u(hG) {
		bW = fP
		goto V
	}
	ar = b6
	goto b
g:
	b6 = hK
	bV = S
	goto l
A:
	ij = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	b6 = ij
	bV = l
	goto l
B:
	gx = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = gx + a8&127<<5
	goto C
D:
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a9 = 5
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = (l-gy)>>(uint(a9)%32) + (a6-n)<<(uint(a9)%32) - (o-gz)>>(uint(a9)%32)
	c = o
	goto E
G:
	cB = 127
	cC = cB - av
	cD = 5
	cE = ba - i(u(cC)>>(uint(cD)%32))&134217724
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 4)))
	cF = gD + (cC^-1)&cB<<(uint(cD)%32)
	cG = cE
	goto H
I:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 256, 8))) = e
	ec = cH + a8
	aH = a7 + i(u(ec)>>5)&134217724
	ae = b + 256
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	bv = *I(p.Add(a, u(ae)))
	g6 = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	aI = (g5-g6)>>5 + 1
	if aI < 1 {
		goto W
	}
	ed = 5
	ee = bv + i(u(aI)>>(uint(ed)%32))&134217724
	g7 = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 4)))
	ej = g7 + aI&127<<(uint(ed)%32)
	ek = ee
X:
	*I(p.Add(a, v(u(ae))+4)) = ej
	*I(p.Add(a, u(ae))) = ek
	fZ = *J(p.Add(a, u(ae)))
	if cy == 0 {
		goto Y
	}
	w = 0
Z:
	f0 = j(v(fZ) >> 32)
	bw = base.I32_wrap_i64(fZ)
	if bw != aH {
		goto aa
	}
	*J(p.Add(a, v(u(b))+248)) = e
	*J(p.Add(a, u(b))) = e
	af = b + 256
	bx = base.I32_wrap_i64(f0)
	if bx != w {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = bx
	h1 = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 8))) = h1
m:
	ii = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 8)))
	bR = base.I32_wrap_i64(j(v(ii) >> 32))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 16, 4)))
	if aS == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bR)), 20, 4))) = aS
	hr = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 24, 4)))
	Fn9018(m, aS, hr-aS)
	a = m.M
ac:
	fz = *I(p.Add(a, v(u(l0))+76))
	fA = -1
	*I(p.Add(a, v(u(l0))+76)) = fz + fA
	bS = *I(p.Add(a, v(u(l0))+64))
	bT = *I(p.Add(a, v(u(l0))+60))
	if bS == bT {
		goto ad
	}
	fB = (bS-bT)<<5 + fA
ae:
	fC = *I(p.Add(a, v(u(l0))+72))
	if 4294967039 < u(fB-(fz+fC)+-255) {
		an = bT
		ao = fC
		goto c
	}
	fD = -4
	hs = *I(p.Add(a, base.MemoryEA(m, v(u(bS+fD)), 0, 4)))
	Fn9018(m, hs, 4096)
	a = m.M
	ht = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = ht + fD
	hu = *I(p.Add(a, v(u(l0))+72))
	hv = *I(p.Add(a, v(u(l0))+60))
	an = hv
	ao = hu
	goto c
J:
	cK = 127
	cL = cK - aw
	cM = 5
	cN = bb - i(u(cL)>>(uint(cM)%32))&134217724
	gH = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	cO = gH + (cL^-1)&cK<<(uint(cM)%32)
	cP = cN
	goto K
L:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	*J(p.Add(a, v(u(b))+56)) = aV
	*J(p.Add(a, v(u(b))+248)) = aV
	X = b + 256
	da = b + 56
	if az != G {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = az
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 8))) = hP
ag:
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 8)))
	bj = bc + -4
	if bj == n {
		dO = bj
		b3 = fV
		goto ah
	}
	bk = bj
	b2 = fV
ai:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	*J(p.Add(a, v(u(b))+48)) = b2
	*J(p.Add(a, v(u(b))+248)) = b2
	aa = b + 256
	bl = Z + 4096
	du = b + 48
	if Z != bl {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = Z
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 8))) = hT
ak:
	fX = *J(p.Add(a, v(u(b))+260))
	bp = bk + -4
	if bp != n {
		bk = bp
		b2 = fX
		goto ai
	}
	dO = bp
	b3 = fX
ah:
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 4)))
	*J(p.Add(a, v(u(b))+40)) = b3
	*J(p.Add(a, v(u(b))+248)) = b3
	ac = b + 256
	bq = gU + 4096
	dP = b + 40
	if c != bq {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = c
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 8))) = hX
am:
	goto h
M:
	fT = *J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 8)))
	cR = base.I32_wrap_i64(fT)
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	ax = G
	ay = base.I32_wrap_i64(j(v(fT) >> 32))
	H = cR
	cS = gI
an:
	cT = 5
	cU = (ax - c) >> (uint(cT) % 32)
	cV = (ay - cS) >> (uint(cT) % 32)
	if cU < cV {
		goto ao
	}
	cW = cV
ap:
	cX = cW << 5
	cY = ax - cX
	cZ = 0 - cX
	if cZ != 0 {
		goto aq
	}
	bf = ay
ar:
	if c != cY {
		goto as
	}
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if bf == gK+4096 {
		goto at
	}
	c8 = H
	c9 = bf
au:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4))) = c9
	*I(p.Add(a, v(u(V))+4)) = c8
	*I(p.Add(a, u(V))) = G
	goto h
at:
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	c8 = H + 4
	c9 = gL
	goto au
ao:
	cW = cU
	goto ap
aq:
	q = ax + -32
	W = ay
	c0 = cZ
av:
	c1 = -32
	bd = W + c1
	hM = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = hM
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W+-24)), 0, 8))) = hN
	c2 = W + -16
	Fn55043(m, c2)
	a = m.M
	c3 = q + 16
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 8))) = hO
	c4 = q + 24
	gJ = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W+-8)), 0, 4))) = gJ
	be = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q+20)), 0, 4))) = be
	*I(p.Add(a, u(c4))) = be
	*I(p.Add(a, u(c3))) = be
	c5 = c0 + 32
	if c5 != 0 {
		q = q + c1
		W = bd
		c0 = c5
		goto av
	}
	bf = bd
	goto ar
as:
	c6 = H + -4
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 4)))
	ax = cY
	ay = c7 + 4096
	H = c6
	cS = c7
	goto an
af:
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 8)))
	db = base.I32_wrap_i64(fU)
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 4)))
	aA = G
	aB = base.I32_wrap_i64(j(v(fU) >> 32))
	K = db
	dc = gM
aw:
	dd = 5
	de = (aA - az) >> (uint(dd) % 32)
	df = (aB - dc) >> (uint(dd) % 32)
	if de < df {
		goto ax
	}
	dg = df
ay:
	dh = dg << 5
	di = aA - dh
	dj = 0 - dh
	if dj != 0 {
		goto az
	}
	bi = aB
aA:
	if az != di {
		goto aB
	}
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if bi == gO+4096 {
		goto aC
	}
	ds = K
	dt = bi
aD:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = dt
	*I(p.Add(a, v(u(X))+4)) = ds
	*I(p.Add(a, u(X))) = G
	goto ag
aC:
	gP = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	ds = K + 4
	dt = gP
	goto aD
ax:
	dg = de
	goto ay
az:
	r = aA + -32
	Y = aB
	dk = dj
aE:
	dl = -32
	bg = Y + dl
	hQ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8))) = hQ
	hR = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y+-24)), 0, 8))) = hR
	dm = Y + -16
	Fn55043(m, dm)
	a = m.M
	dn = r + 16
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 8))) = hS
	do = r + 24
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+-8)), 0, 4))) = gN
	bh = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r+20)), 0, 4))) = bh
	*I(p.Add(a, u(do))) = bh
	*I(p.Add(a, u(dn))) = bh
	dp = dk + 32
	if dp != 0 {
		r = r + dl
		Y = bg
		dk = dp
		goto aE
	}
	bi = bg
	goto aA
aB:
	dq = K + -4
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 4)))
	aA = di
	aB = dr + 4096
	K = dq
	dc = dr
	goto aw
aj:
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 8)))
	dv = base.I32_wrap_i64(fW)
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 4)))
	aC = bl
	aD = base.I32_wrap_i64(j(v(fW) >> 32))
	L = dv
	dw = gQ
aF:
	dx = 5
	dy = (aC - Z) >> (uint(dx) % 32)
	dz = (aD - dw) >> (uint(dx) % 32)
	if dy < dz {
		goto aG
	}
	dA = dz
aH:
	dB = dA << 5
	dC = aC - dB
	dD = 0 - dB
	if dD != 0 {
		goto aI
	}
	bo = aD
aJ:
	if Z != dC {
		goto aK
	}
	gS = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if bo == gS+4096 {
		goto aL
	}
	dM = L
	dN = bo
aM:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4))) = dN
	*I(p.Add(a, v(u(aa))+4)) = dM
	*I(p.Add(a, u(aa))) = bl
	goto ak
aL:
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	dM = L + 4
	dN = gT
	goto aM
aG:
	dA = dy
	goto aH
aI:
	s = aC + -32
	ab = aD
	dE = dD
aN:
	dF = -32
	bm = ab + dF
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = hU
	hV = *J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab+-24)), 0, 8))) = hV
	dG = ab + -16
	Fn55043(m, dG)
	a = m.M
	dH = s + 16
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 8))) = hW
	dI = s + 24
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+-8)), 0, 4))) = gR
	bn = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s+20)), 0, 4))) = bn
	*I(p.Add(a, u(dI))) = bn
	*I(p.Add(a, u(dH))) = bn
	dJ = dE + 32
	if dJ != 0 {
		s = s + dF
		ab = bm
		dE = dJ
		goto aN
	}
	bo = bm
	goto aJ
aK:
	dK = L + -4
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 4)))
	aC = dC
	aD = dL + 4096
	L = dK
	dw = dL
	goto aF
al:
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 8)))
	dQ = base.I32_wrap_i64(fY)
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 4)))
	aE = bq
	aF = base.I32_wrap_i64(j(v(fY) >> 32))
	N = dQ
	dR = gV
aO:
	dS = 5
	dT = (aE - c) >> (uint(dS) % 32)
	dU = (aF - dR) >> (uint(dS) % 32)
	if dT < dU {
		goto aP
	}
	dV = dU
aQ:
	dW = dV << 5
	dX = aE - dW
	dY = 0 - dW
	if dY != 0 {
		goto aR
	}
	bt = aF
aS:
	if c != dX {
		goto aT
	}
	gX = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if bt == gX+4096 {
		goto aU
	}
	d7 = N
	d8 = bt
aV:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = d8
	*I(p.Add(a, v(u(ac))+4)) = d7
	*I(p.Add(a, u(ac))) = bq
	goto am
aU:
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	d7 = N + 4
	d8 = gY
	goto aV
aP:
	dV = dT
	goto aQ
aR:
	t = aE + -32
	ad = aF
	dZ = dY
aW:
	d0 = -32
	br = ad + d0
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8))) = hY
	hZ = *J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad+-24)), 0, 8))) = hZ
	d1 = ad + -16
	Fn55043(m, d1)
	a = m.M
	d2 = t + 16
	h0 = *J(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 8))) = h0
	d3 = t + 24
	gW = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+-8)), 0, 4))) = gW
	bs = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 4))) = bs
	*I(p.Add(a, u(d3))) = bs
	*I(p.Add(a, u(d2))) = bs
	d4 = dZ + 32
	if d4 != 0 {
		t = t + d0
		ad = br
		dZ = d4
		goto aW
	}
	bt = br
	goto aS
aT:
	d5 = N + -4
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 4)))
	aE = dX
	aF = d6 + 4096
	N = d5
	dR = d6
	goto aO
W:
	ef = 127
	eg = ef - aI
	eh = 5
	ei = bv - i(u(eg)>>(uint(eh)%32))&134217724
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4)))
	ej = g8 + (eg^-1)&ef<<(uint(eh)%32)
	ek = ei
	goto X
Y:
	g9 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	w = g9 + ec&127<<5
	goto Z
aa:
	he = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	*J(p.Add(a, v(u(b))+24)) = e
	*J(p.Add(a, v(u(b))+248)) = e
	ah = b + 256
	bB = base.I32_wrap_i64(f0)
	bC = he + 4096
	eD = b + 24
	if bB != bC {
		goto aX
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = bB
	h5 = *J(p.Add(a, base.MemoryEA(m, v(u(eD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 8))) = h5
aY:
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 8)))
	bG = bw + 4
	if bG == aH {
		ff = bG
		b5 = f3
		goto aZ
	}
	bH = bG
	b4 = f3
a0:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	*J(p.Add(a, v(u(b))+16)) = b4
	*J(p.Add(a, v(u(b))+248)) = b4
	aj = b + 256
	bI = aN + 4096
	eW = b + 16
	if aN != bI {
		goto a1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = aN
	h9 = *J(p.Add(a, base.MemoryEA(m, v(u(eW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 8))) = h9
a2:
	f5 = *J(p.Add(a, v(u(b))+260))
	bM = bH + 4
	if bM != aH {
		bH = bM
		b4 = f5
		goto a0
	}
	ff = bM
	b5 = f5
aZ:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ff)), 0, 4)))
	*J(p.Add(a, v(u(b))+8)) = b5
	*J(p.Add(a, v(u(b))+248)) = b5
	al = b + 256
	fg = b + 8
	if bN != w {
		goto a3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bN
	id = *J(p.Add(a, base.MemoryEA(m, v(u(fg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 8))) = id
a4:
	goto m
ab:
	f1 = *J(p.Add(a, u(b)))
	el = base.I32_wrap_i64(f1)
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 0, 4)))
	ag = bx
	aJ = base.I32_wrap_i64(j(v(f1) >> 32))
	x = el
	em = ha
a5:
	en = 5
	eo = (w - ag) >> (uint(en) % 32)
	ep = (em - aJ + 4096) >> (uint(en) % 32)
	if eo < ep {
		goto a6
	}
	by = ep
a7:
	if by == 0 {
		aK = ag
		bA = aJ
		goto a8
	}
	eq = ag + by<<5
	y = ag
	O = aJ
a9:
	h2 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = h2
	er = 8
	h3 = *J(p.Add(a, base.MemoryEA(m, v(u(y+er)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+er)), 0, 8))) = h3
	es = 16
	et = O + es
	Fn55043(m, et)
	a = m.M
	eu = y + es
	h4 = *J(p.Add(a, base.MemoryEA(m, v(u(eu)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 8))) = h4
	ev = 24
	ew = y + ev
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+ev)), 0, 4))) = hb
	bz = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y+20)), 0, 4))) = bz
	*I(p.Add(a, u(ew))) = bz
	*I(p.Add(a, u(eu))) = bz
	ex = 32
	ey = O + ex
	ez = y + ex
	if ez != eq {
		y = ez
		O = ey
		goto a9
	}
	aK = eq
	bA = ey
a8:
	if aK != w {
		goto ba
	}
	hc = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if bA == hc+4096 {
		goto bb
	}
	eA = bA
	eB = x
bc:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4))) = eA
	*I(p.Add(a, v(u(af))+4)) = eB
	*I(p.Add(a, u(af))) = aK
	goto m
a6:
	by = eo
	goto a7
ba:
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ag = aK
	aJ = eC
	x = x + 4
	em = eC
	goto a5
bb:
	hd = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	eA = hd
	eB = x + 4
	goto bc
aX:
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(eD)), 0, 8)))
	eE = base.I32_wrap_i64(f2)
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 0, 4)))
	ai = bB
	aL = base.I32_wrap_i64(j(v(f2) >> 32))
	z = eE
	eF = hf
bd:
	eG = 5
	eH = (bC - ai) >> (uint(eG) % 32)
	eI = (eF - aL + 4096) >> (uint(eG) % 32)
	if eH < eI {
		goto be
	}
	bD = eI
bf:
	if bD == 0 {
		aM = ai
		bF = aL
		goto bg
	}
	eJ = ai + bD<<5
	A = ai
	P = aL
bh:
	h6 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = h6
	eK = 8
	h7 = *J(p.Add(a, base.MemoryEA(m, v(u(A+eK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+eK)), 0, 8))) = h7
	eL = 16
	eM = P + eL
	Fn55043(m, eM)
	a = m.M
	eN = A + eL
	h8 = *J(p.Add(a, base.MemoryEA(m, v(u(eN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(eM)), 0, 8))) = h8
	eO = 24
	eP = A + eO
	hg = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P+eO)), 0, 4))) = hg
	bE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A+20)), 0, 4))) = bE
	*I(p.Add(a, u(eP))) = bE
	*I(p.Add(a, u(eN))) = bE
	eQ = 32
	eR = P + eQ
	eS = A + eQ
	if eS != eJ {
		A = eS
		P = eR
		goto bh
	}
	aM = eJ
	bF = eR
bg:
	if aM != bC {
		goto bi
	}
	hh = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if bF == hh+4096 {
		goto bj
	}
	eT = bF
	eU = z
bk:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4))) = eT
	*I(p.Add(a, v(u(ah))+4)) = eU
	*I(p.Add(a, u(ah))) = aM
	goto aY
be:
	bD = eH
	goto bf
bi:
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ai = aM
	aL = eV
	z = z + 4
	eF = eV
	goto bd
bj:
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	eT = hi
	eU = z + 4
	goto bk
a1:
	f4 = *J(p.Add(a, base.MemoryEA(m, v(u(eW)), 0, 8)))
	eX = base.I32_wrap_i64(f4)
	hj = *I(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 4)))
	ak = aN
	aO = base.I32_wrap_i64(j(v(f4) >> 32))
	B = eX
	eY = hj
bl:
	eZ = 5
	e0 = (bI - ak) >> (uint(eZ) % 32)
	e1 = (eY - aO + 4096) >> (uint(eZ) % 32)
	if e0 < e1 {
		goto bm
	}
	bJ = e1
bn:
	if bJ == 0 {
		aP = ak
		bL = aO
		goto bo
	}
	e2 = ak + bJ<<5
	C = ak
	Q = aO
bp:
	ia = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = ia
	e3 = 8
	ib = *J(p.Add(a, base.MemoryEA(m, v(u(C+e3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q+e3)), 0, 8))) = ib
	e4 = 16
	e5 = Q + e4
	Fn55043(m, e5)
	a = m.M
	e6 = C + e4
	ic = *J(p.Add(a, base.MemoryEA(m, v(u(e6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e5)), 0, 8))) = ic
	e7 = 24
	e8 = C + e7
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+e7)), 0, 4))) = hk
	bK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C+20)), 0, 4))) = bK
	*I(p.Add(a, u(e8))) = bK
	*I(p.Add(a, u(e6))) = bK
	e9 = 32
	fa = Q + e9
	fb = C + e9
	if fb != e2 {
		C = fb
		Q = fa
		goto bp
	}
	aP = e2
	bL = fa
bo:
	if aP != bI {
		goto bq
	}
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if bL == hl+4096 {
		goto br
	}
	fc = bL
	fd = B
bs:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = fc
	*I(p.Add(a, v(u(aj))+4)) = fd
	*I(p.Add(a, u(aj))) = aP
	goto a2
bm:
	bJ = e0
	goto bn
bq:
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	ak = aP
	aO = fe
	B = B + 4
	eY = fe
	goto bl
br:
	hm = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	fc = hm
	fd = B + 4
	goto bs
a3:
	f6 = *J(p.Add(a, base.MemoryEA(m, v(u(fg)), 0, 8)))
	fh = base.I32_wrap_i64(f6)
	hn = *I(p.Add(a, base.MemoryEA(m, v(u(fh)), 0, 4)))
	am = bN
	aQ = base.I32_wrap_i64(j(v(f6) >> 32))
	D = fh
	fi = hn
bt:
	fj = 5
	fk = (w - am) >> (uint(fj) % 32)
	fl = (fi - aQ + 4096) >> (uint(fj) % 32)
	if fk < fl {
		goto bu
	}
	bO = fl
bv:
	if bO == 0 {
		aR = am
		bQ = aQ
		goto bw
	}
	fm = am + bO<<5
	E = am
	R = aQ
bx:
	ie = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = ie
	fn = 8
	ig = *J(p.Add(a, base.MemoryEA(m, v(u(E+fn)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R+fn)), 0, 8))) = ig
	fo = 16
	fp = R + fo
	Fn55043(m, fp)
	a = m.M
	fq = E + fo
	ih = *J(p.Add(a, base.MemoryEA(m, v(u(fq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(fp)), 0, 8))) = ih
	fr = 24
	fs = E + fr
	ho = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R+fr)), 0, 4))) = ho
	bP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E+20)), 0, 4))) = bP
	*I(p.Add(a, u(fs))) = bP
	*I(p.Add(a, u(fq))) = bP
	ft = 32
	fu = R + ft
	fv = E + ft
	if fv != fm {
		E = fv
		R = fu
		goto bx
	}
	aR = fm
	bQ = fu
bw:
	if aR != w {
		goto by
	}
	hp = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if bQ == hp+4096 {
		goto bz
	}
	fw = bQ
	fx = D
bA:
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4))) = fw
	*I(p.Add(a, v(u(al))+4)) = fx
	*I(p.Add(a, u(al))) = aR
	goto a4
bu:
	bO = fk
	goto bv
by:
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	am = aR
	aQ = fy
	D = D + 4
	fi = fy
	goto bt
bz:
	hq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	fw = hq
	fx = D + 4
	goto bA
ad:
	fB = 0
	goto ae
O:
	hx = *I(p.Add(a, base.MemoryEA(m, v(u(fE)), 0, 4)))
	fF = hx + ao&127<<5
	goto P
R:
	fI = 127
	fJ = fI - aT
	fK = 5
	fL = bU - i(u(fJ)>>(uint(fK)%32))&134217724
	hB = *I(p.Add(a, base.MemoryEA(m, v(u(fL)), 0, 4)))
	fM = hB + (fJ^-1)&fI<<(uint(fK)%32)
	fN = fL
	goto S
}
func Fn55103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aT, c, Q, d, R, n, o, q, S, r, E, aU, aV, aW, T, aX i
	var aY, aZ, a0, U, a1, a2, a3, V, a4, a5, a6, W, X, a7, a8, F i
	var a9, ba, G, bb, bc, Y, bd, s, be, bf, H, bg, Z, w, x, bh i
	var bi, K, bj, bk, bl, bm, bn, bo, bp, bq, y, aa, br, bs, bt, z i
	var bu, bv, t, bw, bx, by, bz, L, bA, bB, ab, bC, bD, bE, bF, bG i
	var bH, A, bI, bJ, bK, bL, bM, bN, C, ac i
	var bO, ad, ae, bP, D, e, af, ag, ah, ai, aj, ak, al, am, an, f j
	var ao, ap, aq, ar, as, at, au, bQ, bR, N, av, g, aw, ax, ay, az j
	var aA, aB, aC, aD, bS, bT, bU, aE, O, P, h, aF, aG, aH, aI, aJ j
	var aK, aL, bV, bW, l, aM, aN, aO, aP, aQ, aR, aS j
	_, _, _ = bF, bI, bM
	aT = m.G0
	c = aT - 32912
	m.G0 = c
	Q = 10
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4)))
	if R == 0 {
		C = Q
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = n + R
	if u(o) <= u(n) {
		C = Q
		goto e
	}
	q = d + 88
	S = l1 + 56
	r = n
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 11159276
	*I(p.Add(a, v(u(c))+16)) = 23333
	*I(p.Add(a, v(u(c))+8)) = q
	E = Fn55098(m, c+24, c+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto k
	}
	a0 = *I(p.Add(a, v(u(c))+20))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	if U == 0 {
		goto l
	}
	a1 = *I(p.Add(a, v(u(c))+8))
	m.T0[U].(func(*base.Module, i))(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto m
	}
l:
	V = *I(p.Add(a, u(l0)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 72, 8)))
	ae = *J(p.Add(a, v(u(V))+32))
	if r != n {
		goto n
	}
	a4 = Fn55069(m, q, 1, ae, n, 0, ad)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	F = a4
o:
	if F != 10 {
		A = F
		goto c
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn57606(m, c+16528, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16528, 8)))
	if v(bP) < 16384 {
		goto f
	}
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[74]))), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[75]))), 0, 8))) = D
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16564, 4))) = G
	*J(p.Add(a, v(u(c))+v(k[76]))) = D
	*B(p.Add(a, v(u(c))+v(k[77]))) = b(G)
	*J(p.Add(a, v(u(c))+v(k[78]))) = 2203318223360
	bb = *I(p.Add(a, v(u(d))+100))
	bc = *I(p.Add(a, v(u(d))+112))
	Y = Fn57617(m, c+16528, bb, bc, c+96, D, 16384, G, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if Y != 10 {
		A = Y
		goto c
	}
	s = r + 1
	e = *J(p.Add(a, v(u(c))+120))
	af = 56
	ag = 65280
	ah = 40
	ai = 16711680
	aj = 24
	ak = 4278190080
	al = 8
	am = e<<(uint(af)%64) | e&ag<<(uint(ah)%64) | (e&ai<<(uint(aj)%64) | e&ak<<(uint(al)%64)) | (j(v(e)>>(uint(al)%64))&ak | j(v(e)>>(uint(aj)%64))&ai | (j(v(e)>>(uint(ah)%64))&ag | j(v(e)>>(uint(af)%64))))
	an = base.I64_extend_i32_u(r)
	if am == an {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 32
g:
	bx = *I(p.Add(a, u(q)))
	Fn57606(m, c+96, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aE = *J(p.Add(a, v(u(c))+96))
	bz = base.B2i32(s == o)
	if s == o {
		goto q
	}
	O = 33472512
r:
	if v(aE) < v(O+16384) {
		goto f
	}
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 8))) = P
	L = 0
	*I(p.Add(a, v(u(c))+132)) = L
	*J(p.Add(a, v(u(c))+124)) = P
	*B(p.Add(a, v(u(c))+104)) = b(L)
	*J(p.Add(a, v(u(c))+96)) = 2203318223360
	bA = *I(p.Add(a, v(u(d))+100))
	bB = *I(p.Add(a, v(u(d))+112))
	ab = Fn57617(m, c+96, bA, bB, c+16528, O, 16384, L, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ab != 10 {
		A = ab
		goto c
	}
	h = *J(p.Add(a, v(u(c))+v(k[77])))
	aF = 56
	aG = 65280
	aH = 40
	aI = 16711680
	aJ = 24
	aK = 4278190080
	aL = 8
	*J(p.Add(a, v(u(c))+96)) = h<<(uint(aF)%64) | h&aG<<(uint(aH)%64) | (h&aI<<(uint(aJ)%64) | h&aK<<(uint(aL)%64)) | (j(v(h)>>(uint(aL)%64))&aK | j(v(h)>>(uint(aJ)%64))&aI | (j(v(h)>>(uint(aH)%64))&aG | j(v(h)>>(uint(aF)%64))))
	Fn22829(m, d+168, c+96)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if s != o {
		goto s
	}
	bW = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8))) = bW
	bH = *I(p.Add(a, v(u(l1))+52))
	base.MemoryCopy(m, bH, c+16528, i(16384))
s:
	bK = i(*B(p.Add(a, v(u(c))+v(k[79]))))
	bL = i(*B(p.Add(a, v(u(c))+v(k[80]))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = bK<<8 | bL + 32
	l = *J(p.Add(a, v(u(c))+v(k[81])))
	aM = 56
	aN = 65280
	aO = 40
	aP = 16711680
	aQ = 24
	aR = 4278190080
	aS = 8
	*J(p.Add(a, v(u(l1))+32)) = l<<(uint(aM)%64) | l&aN<<(uint(aO)%64) | (l&aP<<(uint(aQ)%64) | l&aR<<(uint(aS)%64)) | (j(v(l)>>(uint(aS)%64))&aR | j(v(l)>>(uint(aQ)%64))&aP | (j(v(l)>>(uint(aO)%64))&aN | j(v(l)>>(uint(aM)%64))))
	bM = Fn55100(m, E)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	if bz == 0 {
		r = s
		goto j
	}
	C = 10
e:
	m.G0 = c + 32912
	return C
k:
	aV = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	if T == 0 {
		goto t
	}
	aX = *I(p.Add(a, v(u(c))+8))
	m.T0[T].(func(*base.Module, i))(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto u
	}
t:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
b:
	return 0
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bI = Fn55100(m, E)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	C = A
	goto e
f:
	A = 124
	goto c
a:
	bE = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bF = Fn55100(m, E)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto b
n:
	a6 = *I(p.Add(a, v(u(d))+116))
	W = 1
	X = a6 + W
	*I(p.Add(a, v(u(d))+116)) = X
	a7 = Fn55069(m, q, W, ae, X, 0, ad)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	F = a7
	goto o
p:
	be = i(*B(p.Add(a, v(u(c))+102)))
	bf = i(*B(p.Add(a, v(u(c))+103)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = am
	H = bf | be<<8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = H + 32
	if s != o {
		goto v
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	base.MemoryCopy(m, bg, c+96, i(16384))
v:
	Z = 0
	*I(p.Add(a, v(u(c))+88)) = Z
	*J(p.Add(a, v(u(c))+80)) = 0
	*J(p.Add(a, v(u(c))+72)) = 9223372036854775807
	*I(p.Add(a, v(u(c))+64)) = r
	if H == 0 {
		y = Z
		goto h
	}
	f = *J(p.Add(a, v(u(c))+128))
	ao = 56
	ap = 65280
	aq = 40
	ar = 16711680
	as = 24
	at = 4278190080
	au = 8
	*J(p.Add(a, v(u(c))+72)) = f<<(uint(ao)%64) | f&ap<<(uint(aq)%64) | (f&ar<<(uint(as)%64) | f&at<<(uint(au)%64)) | (j(v(f)>>(uint(au)%64))&at | j(v(f)>>(uint(as)%64))&ar | (j(v(f)>>(uint(aq)%64))&ap | j(v(f)>>(uint(ao)%64))))
	*J(p.Add(a, v(u(c))+40)) = 9223372036854775807
	w = 8
w:
	if w == H {
		goto x
	}
	x = c + 128 + w
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+3)), 0, 1))))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+2)), 0, 1))))
	bQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	bR = j(*B(p.Add(a, u(x))))
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[82]))), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[83]))), 0, 8))) = N
	K = 0
	*I(p.Add(a, v(u(c))+v(k[84]))) = K
	*J(p.Add(a, v(u(c))+v(k[85]))) = N
	*B(p.Add(a, v(u(c))+v(k[86]))) = b(K)
	*J(p.Add(a, v(u(c))+v(k[87]))) = 2203318223360
	bj = *I(p.Add(a, v(u(d))+100))
	bk = *I(p.Add(a, v(u(d))+112))
	av = bQ | bR<<8
	bl = base.I32_rem_u_s(base.I32_wrap_i64(av), i(2043))
	bm = Fn57617(m, c+16488, bj, bk, c+16528, base.I64_extend_i32_u(bl)<<14+16384, 32, K, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	if bm != 10 {
		aD = 9223372036854775807
		goto y
	}
	g = *J(p.Add(a, v(u(c))+v(k[88])))
	aw = 56
	ax = 65280
	ay = 40
	az = 16711680
	aA = 24
	aB = 4278190080
	aC = 8
	aD = g<<(uint(aw)%64) | g&ax<<(uint(ay)%64) | (g&az<<(uint(aA)%64) | g&aB<<(uint(aC)%64)) | (j(v(g)>>(uint(aC)%64))&aB | j(v(g)>>(uint(aA)%64))&az | (j(v(g)>>(uint(ay)%64))&ax | j(v(g)>>(uint(aw)%64))))
y:
	*J(p.Add(a, v(u(c))+48)) = av
	*J(p.Add(a, v(u(c))+40)) = aD
	*I(p.Add(a, v(u(c))+56)) = bi<<8 | bh
	Fn54986(m, c+80, c+40)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto d
	}
	w = w + 4
	goto w
i:
	if t == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+84)) = t
	bw = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, t, bw-t)
	a = m.M
	goto g
z:
	bv = *I(p.Add(a, v(u(c))+80))
	t = bv
	goto i
d:
	bt = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if z == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = z
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	Fn9018(m, z, bu-z)
	a = m.M
A:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
h:
	bS = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = bS
	ac = 64
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+ac)), 0, 8))) = bT
	if S == c+ac {
		t = y
		goto i
	}
	aa = *I(p.Add(a, v(u(c))+84))
	br = base.I32_div_s(aa-y, i(24))
	Fn55007(m, l1+72, y, aa, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	goto z
x:
	Fn54989(m, d+144, c+64)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	bq = *I(p.Add(a, v(u(c))+80))
	y = bq
	goto h
q:
	O = aE + -16384
	goto r
}
func Fn55217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, d, aC, aD, Z, aE, q, aa, c, aF, ab, aG, aH, aI, e, ac i
	var A, C, ad, D, r, ae, o, s, af, E, aJ, ag, ah, ai, F, aj i
	var aK, aL, ak, G, aM, al, aN, aO, K, am, L, N, l, aP, an, aQ i
	var aR, ao, aS, O, P, Q, ap, t, aq, aT, aU, aV, k, aW, ar, aX i
	var aY, aZ, a0, as, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, R, S, bf, at, au, bg, bh, w, bi, f, bj, av, bk, bl i
	var bm, T, bn, bo, x, g, aw, bp, bq, br, bs, ax, bt, bu, bv, bw i
	var bx, by, bz, ay, bA, V, W, bB, az, bC, X, y, bD, bE, bF, aA i
	var bG, bH i
	var n, Y, z, bI, bJ j
	_, _, _, _ = a4, ba, bn, bw
	aB = m.G0
	d = aB - 32
	m.G0 = d
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aC != aD {
		goto i
	}
	Z = l0 + 20
	q = 0
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(l1) <= u(q) {
		goto k
	}
	c = Fn9055(m, 824)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	ab = Fn9036(m, 4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 9706628
	Fn9040(m, ab, 9706744, 3542)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1464452, 505913, 1485)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	goto d
m:
	q = q + 1
	goto j
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = d + 32
	return aA
g:
	*I(p.Add(a, v(u(c))+804)) = 23362
	a0 = *I(p.Add(a, v(u(c))+808))
	*I(p.Add(a, v(u(c))+808)) = 9916788
	as = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	if as == 0 {
		goto n
	}
	a1 = *I(p.Add(a, v(u(c))+796))
	m.T0[as].(func(*base.Module, i))(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto o
	}
n:
	*I(p.Add(a, v(u(c))+808)) = 11160108
	*I(p.Add(a, v(u(c))+804)) = 23363
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 9916788
	*I(p.Add(a, v(u(d))+24)) = 23362
	a4 = Fn55185(m, d+12)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(c))+792))
	if a6 == 0 {
		goto e
	}
	a7 = *I(p.Add(a, v(u(c))+664))
	a8 = Fn55156(m, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 0
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 14845372, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 14845380, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, a8, bb)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if S == R {
		au = R
		goto p
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if bf != 0 {
		goto q
	}
	at = 0
r:
	au = at
p:
	bg = *I(p.Add(a, v(u(c))+664))
	Fn55157(m, d+4, bg, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	w = R
s:
	if 5 < u(w) {
		goto m
	}
	bi = *I(p.Add(a, v(u(c))+660))
	f = Fn9055(m, 120)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if f != 0 {
		goto t
	}
	av = Fn9036(m, 4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = 9706628
	Fn9040(m, av, 9706744, 3542)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
k:
	k = Fn9055(m, 108)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if k != 0 {
		goto u
	}
	ar = Fn9036(m, 4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = 9706628
	Fn9040(m, ar, 9706744, 3542)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	goto d
l:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	e = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = n
	*J(p.Add(a, v(u(c))+16)) = 8796093024256
	ac = 18399584
	*I(p.Add(a, v(u(c))+12)) = ac
	*I(p.Add(a, v(u(c))+8)) = ac
	*J(p.Add(a, u(c))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = e
	*I(p.Add(a, v(u(c))+36)) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = e
	*I(p.Add(a, v(u(c))+72)) = e
	*B(p.Add(a, v(u(c))+70)) = b(e)
	*H(p.Add(a, v(u(c))+68)) = h(e)
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(e)
	*I(p.Add(a, v(u(c))+60)) = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = e
	*J(p.Add(a, v(u(c))+644)) = 1
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, v(u(c))+44)) = e
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*J(p.Add(a, v(u(c))+632)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 4))) = e
	*I(p.Add(a, v(u(c))+588)) = e
	*B(p.Add(a, v(u(c))+76)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 664, 4))) = aa
	*I(p.Add(a, v(u(c))+660)) = Z
	*I(p.Add(a, v(u(c))+656)) = q
	A = e
v:
	C = c + A
	*I(p.Add(a, base.MemoryEA(m, v(u(C+684)), 0, 4))) = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(C+680)), 0, 4))) = 23361
	*I(p.Add(a, base.MemoryEA(m, v(u(C+668)), 0, 4))) = 0
	ad = A + 20
	if ad != 120 {
		A = ad
		goto v
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 816, 1))) = b(D)
	*I(p.Add(a, v(u(c))+812)) = D
	*I(p.Add(a, v(u(c))+808)) = 9916788
	*I(p.Add(a, v(u(c))+804)) = 23362
	*I(p.Add(a, v(u(c))+792)) = D
	*B(p.Add(a, v(u(c))+788)) = b(aI)
	r = *I(p.Add(a, v(u(l0))+4))
	ae = *I(p.Add(a, v(u(l0))+8))
	if u(ae) <= u(r) {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = c
	N = r + 4
h:
	*I(p.Add(a, v(u(l0))+4)) = N
	l = Fn9055(m, 272)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if l != 0 {
		goto x
	}
	an = Fn9036(m, 4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = 9706628
	Fn9040(m, an, 9706744, 3542)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
b:
	return 0
w:
	o = *I(p.Add(a, u(l0)))
	s = r - o
	af = s >> 2
	E = af + 1
	if u(E) < 1073741824 {
		goto y
	}
	Fn55220(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	goto d
y:
	ag = ae - o
	ah = ag >> 1
	if u(E) < u(ah) {
		goto z
	}
	ai = E
A:
	if u(ag) < 2147483644 {
		goto B
	}
	F = 1073741823
C:
	if u(F) < 1073741824 {
		goto D
	}
	aj = Fn9036(m, 4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 9706648
	Fn9040(m, aj, 9706704, 3542)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	goto d
D:
	ak = F << 2
	G = Fn9055(m, ak)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if G != 0 {
		goto E
	}
	al = Fn9036(m, 4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 9706628
	Fn9040(m, al, 9706744, 3542)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	goto d
z:
	ai = ah
	goto A
B:
	F = ai
	goto C
E:
	K = G + s
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = c
	am = K - af<<2
	if s == 0 {
		goto F
	}
	base.MemoryCopy(m, am, o, s)
F:
	*I(p.Add(a, v(u(l0))+8)) = G + ak
	L = K + 4
	*I(p.Add(a, v(u(l0))+4)) = L
	*I(p.Add(a, u(l0))) = am
	if o == 0 {
		N = L
		goto h
	}
	Fn9058(m, o)
	a = m.M
	N = L
	goto h
x:
	ao = Fn9055(m, 528)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 512
	O = ao + 16
	base.MemoryFill(m, O, i(0), i(512))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 68, 4))) = 63
	*I(p.Add(a, v(u(l))+64)) = O
	P = 0
	Q = O
G:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4))), u(P))
	ap = P + 1
	if ap != 64 {
		P = ap
		Q = Q + 8
		goto G
	}
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(136), 4))), u(t))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(204), 4))), u(t))
	aq = *I(p.Add(a, v(u(c))+792))
	*I(p.Add(a, v(u(c))+792)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = t
	if aq == t {
		goto g
	}
	aT = *I(p.Add(a, v(u(c))+804))
	m.T0[aT].(func(*base.Module, i, i))(m, c+796, aq)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		goto g
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = aa
	*I(p.Add(a, u(k))) = Z
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 1))) = b(aZ)
	base.MemoryFill(m, k+12, i(0), i(96))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 92, 4))) = 5
	*I(p.Add(a, v(u(k))+76)) = 4
	*I(p.Add(a, v(u(k))+60)) = 3
	*I(p.Add(a, v(u(k))+44)) = 2
	*I(p.Add(a, v(u(k))+28)) = 1
	*I(p.Add(a, v(u(l0))+12)) = k
	aA = 10
	goto f
o:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn55214(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aA = 13
	goto f
q:
	at = S
	goto r
t:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = Y
	*I(p.Add(a, u(f))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = Y
	*I(p.Add(a, v(u(f))+8)) = -1
	T = *I(p.Add(a, v(u(d))+4))
	bn = Fn55249(m, f+32, bm, T)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8))) = z
	x = 0
	*I(p.Add(a, v(u(f))+72)) = x
	*I(p.Add(a, v(u(f))+64)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 8))) = z
	g = c + 668 + w*20
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = f
	*I(p.Add(a, v(u(d))+28)) = 11160164
	*I(p.Add(a, v(u(d))+24)) = 23364
	*I(p.Add(a, v(u(d))+12)) = x
	if aw == x {
		goto H
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	m.T0[bp].(func(*base.Module, i, i))(m, g+4, aw)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto I
	}
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 23361
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, v(u(g))+16)) = 9916788
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	if ax == 0 {
		goto J
	}
	bt = *I(p.Add(a, v(u(g))+4))
	m.T0[ax].(func(*base.Module, i))(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto K
	}
J:
	bI = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(g))+4)) = bI
	bJ = *J(p.Add(a, v(u(d))+24))
	*J(p.Add(a, v(u(g))+12)) = bJ
	*I(p.Add(a, v(u(d))+24)) = 23361
	*I(p.Add(a, v(u(d))+28)) = 9916788
	bw = Fn55186(m, d+12)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, u(g)))
	if by == 0 {
		goto e
	}
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 18516956, 4)))
	ay = Fn55187(m, bz, 512, T)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	V = *I(p.Add(a, u(g)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 4)))
	*I(p.Add(a, v(u(V))+64)) = ay
	if W == 0 {
		X = ay
		y = V
		goto L
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(W+-4)), 0, 4)))
	Fn9058(m, W-bB)
	a = m.M
	az = *I(p.Add(a, u(g)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 64, 4)))
	X = bC
	y = az
L:
	if X == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 72, 4))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 80, 8))) = base.I64_extend_i32_u(T)
	bD = Fn54050(m, y+8, au)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		w = w + 1
		goto s
	}
	goto e
I:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55262(m *base.Module, l0 int32) int32 {
	a := m.M
	var be, d, af, r, bf, ag, V, bg, bh, bi, W, ah, X, bj, bk, Y i
	var Z, c, D, n, E, ai, bl, bm, A, bn, F, aj, G, bo, bp, bq i
	var br, bs, bt, bu, ak, bv, al, bw, am, bx, an, by, bz, bA, ao, bB i
	var bC, ap, K, aq, o, L, bD, bE, C, bF, N, ar, O, bG, bH, bI i
	var e, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX i
	var bY, s, bZ, as, b0, b1, b2, b3, w, P, at, au, b4, b5, b6, b7 i
	var b8, av, aw, b9, ax, f, ca, cb, cc, cd, ce, cf, cg, ay, aa, az i
	var aA, ch, ci, aB, aC, cj, ck, cl, cm, cn, co, cp, aD, aE, aF, aG i
	var cq, cr, aH, cs, ct, cu, aI, cv, cw, cx, aJ, ab, cy, aK, cz, ac i
	var Q, cA, cB, x, cC, cD, cE, cF, cG, cH, aL, ad, q, aM, aN, y i
	var cI, cJ, cK, cL, aO, cM, cN, cO, z, cP, cQ, aP, cR, R, aQ, aR i
	var cS, aS, cT, aT, cU, T, cV, cW, cX, aU, aV, aW, cY, aX, aY, aZ i
	var cZ, c0, c1, a0, a1, c2, c3, c4, c5, a2, a3, a4 i
	var a5, c6, g, c7, l, c8, ae, c9, da, db, dc, dd, de, df, dg, dh j
	var di, t, a6, a7, a8, a9, ba, bb, bc, bd j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bl, bo, bD, bG, bJ, bM, bV, b5, ce, cg, cq, cv, cX
	be = m.G0
	d = be - 1168
	m.G0 = d
	af = 0
	r = Fn59055(m, af, 1024, af)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	ag = r + 16
	a5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = a5
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = a5
	V = r + 24
	bg = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = bg
	*I(p.Add(a, u(ag))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4))) = r
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	bi = bh + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), u(bi))
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = r
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	c6 = j(*U(p.Add(a, v(u(W))+28)))
	if v(base.I64_extend_i32_u(ah)+1136) <= v(c6) {
		Y = ah
		Z = W
		goto c
	}
	X = Fn59052(m, r, 1136)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if X != 0 {
		goto h
	}
	c = 0
i:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	D = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = g
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = n
	*J(p.Add(a, v(u(c))+532)) = g
	E = c + 20
	*I(p.Add(a, v(u(c))+4)) = E
	ai = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = n
	*I(p.Add(a, u(D))) = E
	bl = 12
	bm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	A = 1
	bn = bm + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(bn))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = g
	F = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = n
	*J(p.Add(a, v(u(c))+1076)) = g
	aj = c + 560
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = n
	G = c + 564
	*I(p.Add(a, v(u(c))+548)) = G
	*I(p.Add(a, u(F))) = G
	bo = 556
	bp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	bq = bp + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(bq))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = n
	*B(p.Add(a, v(u(c))+1090)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = n
	*J(p.Add(a, v(u(c))+544)) = g
	*J(p.Add(a, u(F))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(A)
	*I(p.Add(a, v(u(c))+1084)) = n
	*J(p.Add(a, v(u(c))+1076)) = g
	*I(p.Add(a, v(u(c))+548)) = G
	*I(p.Add(a, u(aj))) = n
	*I(p.Add(a, u(F))) = G
	br = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	bs = br + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(bs))
	*J(p.Add(a, u(c))) = g
	*J(p.Add(a, u(D))) = g
	*I(p.Add(a, v(u(c))+540)) = n
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, u(ai))) = n
	*I(p.Add(a, v(u(c))+4)) = E
	*I(p.Add(a, u(D))) = E
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	bu = bt + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(bu))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = g
	*H(p.Add(a, v(u(c))+1088)) = h(n)
	*B(p.Add(a, v(u(c))+1090)) = b(n)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 46, 1))))
	if bv&192 != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = 314
	*I(p.Add(a, v(u(d))+32)) = 517310
	c7 = *J(p.Add(a, v(u(d))+32))
	*J(p.Add(a, v(u(d))+8)) = c7
	al = ak + 472
	Fn58611(m, al, 0, d+8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = Fn53755(m, c, 8)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = 128
j:
	an = *I(p.Add(a, v(u(c))+1100))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(an<<2)), 14862258, 1))))
	if by != 1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+1100)) = 2
k:
	if an != 2 {
		goto l
	}
	bz = i(*B(p.Add(a, v(u(c))+1090)))
	if bz != 1 {
		goto d
	}
	bA = *I(p.Add(a, v(u(c))+1092))
	Fn57557(m, 18416520, bA)
	a = m.M
	ao = 0
	*I(p.Add(a, v(u(c))+1092)) = ao
	*B(p.Add(a, v(u(c))+1090)) = b(ao)
	bB = *I(p.Add(a, v(u(c))+1100))
	if bB != 2 {
		goto d
	}
	*I(p.Add(a, v(u(c))+1100)) = 0
d:
	*I(p.Add(a, v(u(c))+1100)) = 2
l:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, v(u(c))+1108)) = bC
	ap = *I(p.Add(a, v(u(l0))+40))
	if ap != -1 {
		goto m
	}
	K = d + 40
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = l
	aq = d + 48
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = o
	L = d + 52
	*I(p.Add(a, u(K))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 572, 4))) = o
	*J(p.Add(a, v(u(d))+564)) = l
	*I(p.Add(a, v(u(d))+36)) = L
	bD = 44
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(44), 4)))))
	C = 1
	bF = bE + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(44), 4))), u(bF))
	N = d + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = l
	ar = d + 592
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = o
	O = d + 596
	*I(p.Add(a, u(N))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 576, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1116, 4))) = o
	*J(p.Add(a, v(u(d))+1108)) = l
	*I(p.Add(a, v(u(d))+580)) = O
	bG = 588
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(588), 4)))))
	bI = bH + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(588), 4))), u(bI))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1124, 4))) = o
	*B(p.Add(a, v(u(d))+1122)) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1136, 4))) = o
	e = d + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = l
	*J(p.Add(a, u(N))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(C)
	*I(p.Add(a, v(u(e))+1084)) = o
	*J(p.Add(a, v(u(e))+1076)) = l
	*I(p.Add(a, v(u(e))+548)) = O
	*I(p.Add(a, u(ar))) = o
	*I(p.Add(a, u(N))) = O
	bJ = 556
	bK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	bL = bK + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(bL))
	*J(p.Add(a, u(e))) = l
	*J(p.Add(a, u(K))) = l
	*I(p.Add(a, v(u(e))+540)) = o
	*J(p.Add(a, v(u(e))+532)) = l
	*I(p.Add(a, u(aq))) = o
	*I(p.Add(a, v(u(e))+4)) = L
	*I(p.Add(a, u(K))) = L
	bM = 12
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	bO = bN + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(bO))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = l
	*H(p.Add(a, v(u(e))+1088)) = h(o)
	*B(p.Add(a, v(u(e))+1090)) = b(o)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	bP = *I(p.Add(a, v(u(l0))+4))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 24, 4)))
	bR = Fn53299(m, d+24, bQ, 1, 0, d+32, 2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto n
	}
	Fn57561(m, d+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn57561(m, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn53157(m, d+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	a4 = 14
o:
	m.G0 = d + 1168
	return a4
b:
	*I(p.Add(a, v(u(l0))+40)) = aM
	*I(p.Add(a, v(u(l0))+32)) = aN
	*I(p.Add(a, v(u(l0))+28)) = q
	*I(p.Add(a, v(u(l0))+24)) = ad
	*I(p.Add(a, v(u(l0))+8)) = c
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 42, 1))))
	cQ = i(*B(p.Add(a, v(u(l0))+48)))
	if cQ != 0 {
		goto p
	}
	aP = -137
q:
	cR = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*I(p.Add(a, v(u(l0))+60)) = aP + R
	if cP < cR {
		goto r
	}
	aQ = 101
s:
	*I(p.Add(a, v(u(l0))+36)) = q + aQ
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18409292, 4)))
	if aR != 100 {
		goto e
	}
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 1))))
	if cS&64 == 0 {
		goto e
	}
	aT = i(u(R) >> 4)
t:
	*I(p.Add(a, v(u(l0))+64)) = aT
	cU = m.G0
	T = cU - 16
	cV = *I(p.Add(a, k[89]))
	if cV != 0 {
		goto u
	}
	aZ = 14870640
v:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	*I(p.Add(a, v(u(l0))+68)) = R - cZ
	c0 = i(*B(p.Add(a, v(u(q))+40)))
	c1 = i(*B(p.Add(a, v(u(q))+41)))
	a0 = c0<<8 | c1
	if a0 != 0 {
		goto w
	}
	a1 = 0
x:
	*I(p.Add(a, v(u(l0))+52)) = a1
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 54, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 55, 1))))
	*I(p.Add(a, v(u(l0))+56)) = c2<<8 | c3
	c4 = i(*S(p.Add(a, v(u(q))+42)))
	c5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(c5)
	a2 = 0
	*I(p.Add(a, v(u(l0))+88)) = a2
	if c4 < a2 {
		goto y
	}
	a3 = 101
z:
	*I(p.Add(a, v(u(l0))+84)) = q + a3
	a4 = 10
	goto o
A:
	cO = *I(p.Add(a, v(u(l0))+4))
	z = cO
	goto b
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4))) = Y + 1136
	c = Z + Y
	goto i
h:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	Y = bk
	Z = X
	goto c
f:
	y = *I(p.Add(a, v(u(l0))+4))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	if cI&576 == 64 {
		z = y
		goto b
	}
	cJ = *I(p.Add(a, v(u(y))+20))
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 49, 1))))
	if cK&1 != 0 {
		z = y
		goto b
	}
	cL = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 64, 2))))
	if cL != 0 {
		z = y
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 184, 4)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 56, 8)))
	a6 = 56
	a7 = 65280
	a8 = 40
	a9 = 16711680
	ba = 24
	bb = 4278190080
	bc = 8
	bd = *J(p.Add(a, v(u(l0))+16))
	if v(bd) <= v(t<<(uint(a6)%64)|t&a7<<(uint(a8)%64)|(t&a9<<(uint(ba)%64)|t&bb<<(uint(bc)%64))|(j(v(t)>>(uint(bc)%64))&bb|j(v(t)>>(uint(ba)%64))&a9|(j(v(t)>>(uint(a8)%64))&a7|j(v(t)>>(uint(a6)%64))))) {
		z = y
		goto b
	}
	Fn57542(m, aO+56, bd, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto A
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ap
	aH = *I(p.Add(a, v(u(l0))+4))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 24, 4)))
	*I(p.Add(a, v(u(d))+24)) = cs
	ct = *I(p.Add(a, v(u(aH))+20))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 48, 4)))
	aI = i(u(cu)>>1) & 15
	if aI != 0 {
		goto C
	}
	dh = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(d))+16)) = dh
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = 371
	*I(p.Add(a, v(u(d))+32)) = 517310
	di = *J(p.Add(a, v(u(d))+32))
	*J(p.Add(a, u(d))) = di
	ac = 0
	Q = Fn53750(m, d+24, d+16, 2, ac, ac, d, c, ac)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 184, 4)))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 7, 1))))
	cD = i(*B(p.Add(a, v(u(x))+6)))
	cE = i(*B(p.Add(a, v(u(x))+5)))
	cF = i(*B(p.Add(a, v(u(x))+4)))
	cG = *I(p.Add(a, v(u(l0))+44))
	Fn57541(m, x+64, cG, 2, c)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cB != 0 {
		goto E
	}
	aL = 0
F:
	ad = Q
	q = x
	aM = cE<<16 | cF<<24 | cD<<8 | cC
	aN = aL
	goto f
n:
	bX = *I(p.Add(a, v(u(l0))+4))
	bY = *I(p.Add(a, v(u(l0))+44))
	s = Fn54450(m, bX, 0, 111, bY, d+32, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(d))+24))
	if as == 0 {
		goto G
	}
	b0 = *I(p.Add(a, v(u(l0))+4))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 24, 4)))
	Fn53483(m, b1, as)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
G:
	Fn57561(m, d+32)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, v(u(s))+64))
	if au == 0 {
		goto H
	}
	b4 = *I(p.Add(a, v(u(l0))+44))
	b5 = Fn57722(m, s, at, b4, 0, c, 17855)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
I:
	Fn57541(m, w+12, -1, 4, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn57541(m, w+8, -1, 4, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, v(u(l0))+4))
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8)))
	Fn57542(m, w+66, dg, c)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aD = 24
	aE = 65280
	aF = 8
	if au != 0 {
		goto J
	}
	aG = 0
K:
	cq = Fn53157(m, d+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ad = s
	q = w
	aM = P<<(uint(aD)%32) | P&aE<<(uint(aF)%32) | (i(u(P)>>(uint(aF)%32))&aE | i(u(P)>>(uint(aD)%32)))
	aN = aG
	goto f
H:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 20, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 48, 4)))
	av = b8 & 1
	if av != 0 {
		goto L
	}
	aw = 19
M:
	Fn57536(m, w, aw, c)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ax = 0
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 232, 8)))
	*J(p.Add(a, v(u(s))+232)) = c8 + 1
	f = *I(p.Add(a, v(u(s))+184))
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+46)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 38, 8))) = ae
	ca = 4570949
	*H(p.Add(a, v(u(f))+24)) = h(ca)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+54)), 0, 8))) = ae
	*H(p.Add(a, base.MemoryEA(m, v(u(f+62)), 0, 2))) = h(ax)
	cb = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 51, 1))) = b(cb)
	cc = 2
	*B(p.Add(a, v(u(f))+39)) = b(cc)
	if av == ax {
		goto N
	}
	cd = 128
	*B(p.Add(a, v(u(f))+42)) = b(cd)
	ce = 0
	c9 = *J(p.Add(a, base.MemoryEA(m, 0, 11179680, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 94, 8))) = c9
	da = *J(p.Add(a, base.MemoryEA(m, 0, 11179688, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+102)), 0, 8))) = da
	db = *J(p.Add(a, base.MemoryEA(m, 0, 11179696, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+110)), 0, 8))) = db
	cf = i(*H(p.Add(a, base.MemoryEA(m, 0, 11179704, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f+118)), 0, 2))) = h(cf)
	ay = 99
	aa = 120
	az = 112
	aA = -128
O:
	*B(p.Add(a, v(u(f))+41)) = b(aa)
	ch = 2
	*B(p.Add(a, v(u(f))+43)) = b(ch)
	ci = 0
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aC = aB + aA
	if aC == ci {
		goto P
	}
	base.MemoryFill(m, f+aa, i(0), aC)
P:
	*B(p.Add(a, base.MemoryEA(m, v(u(f+aB+-11)), 0, 1))) = b(az)
	cj = *I(p.Add(a, k[90]))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+cj+-9)), 0, 1))) = b(ay)
	ck = *I(p.Add(a, v(u(l0))+44))
	Fn57541(m, w+64, ck, 2, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto I
L:
	aw = 37
	goto M
N:
	cg = 0
	dc = *J(p.Add(a, base.MemoryEA(m, 0, 11179735, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+117)), 0, 8))) = dc
	dd = *J(p.Add(a, k[91]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+110)), 0, 8))) = dd
	de = *J(p.Add(a, k[92]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+102)), 0, 8))) = de
	df = *J(p.Add(a, k[93]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 94, 8))) = df
	ay = 101
	aa = 125
	az = 116
	aA = -133
	goto O
J:
	aG = s + 64
	goto K
C:
	*I(p.Add(a, v(u(d))+16)) = i(512) << (uint(aI) % 32) & 130048
	cv = 0
	cw = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	cx = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aJ = (cw | cx<<16) & 131071
	if aJ != 0 {
		goto Q
	}
	ab = 147456
R:
	*H(p.Add(a, v(u(d))+20)) = h(ab)
	cy = i(*B(p.Add(a, v(u(d))+22)))
	aK = 16
	cz = i(u(cy<<(uint(aK)%32)&16515072|ab) >> (uint(aK) % 32))
	*B(p.Add(a, v(u(d))+22)) = b(cz)
	goto D
Q:
	ab = aJ | 131072
	goto R
E:
	aL = Q + 64
	goto F
B:
	return 0
p:
	aP = -132
	goto q
r:
	aQ = 99
	goto s
e:
	aS = 100
	cT = base.I32_div_u_s((aS-aR)*R, aS)
	aT = cT
	goto t
u:
	cW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(452), 4)))))
	cX = 0
	aU = *I(p.Add(a, k[90]))
	aV = aU - cW
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4))) = aV
	aW = 100
	cY = *I(p.Add(a, k[94]))
	aX = base.I32_div_u_s(aU*(aW-cY), aW)
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4))) = aX
	if u(aV) < u(aX) {
		goto S
	}
	aY = T + 8
T:
	aZ = aY
	goto v
S:
	aY = T + 12
	goto T
w:
	a1 = q + a0
	goto x
y:
	a3 = 99
	goto z
}
func Fn55781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var br, d, aw, Y, Z, n, o, s, t, aa, F, k, bs, ax, D, bt i
	var ay, bu, ab, ac, ad, az, aA, aB, aC, aD, ae, aE, bv, bw, bx, by i
	var bz, e, c, g, aF, aG, aH, af, x, ag, ah, G, ai, bA, bB, aI i
	var aJ, aK, aL, H, K, bC, bD, bE, bF, aM, aj, y, ak, al, L, am i
	var bG, bH, aN, aO, aP, aQ, N, O, bI, bJ, bK, bL, aR, an, z, ao i
	var ap, P, aq, bM, bN, aS, aT, aU, aV, Q, R, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var aW, ar, A, as, at, S, au, b9, ca, aX, aY, aZ, a0, T, V, cb i
	var cc, cd, a1, a2, ce, cf, W, cg, h, ch, ci, cj, ck, cl, cm, a3 i
	var cn, co, cp, cq, cr, a4, cs, ct, cu, cv, cw, a5, cx, cy, cz, cA i
	var cB, cC, cD, cE, cF, cG, cH, cI, a6, cJ, a7, cK, cL, X, cM, f i
	var cN, cO, cP, cQ, cR, cS, a8, cT, cU, cV, cW, cX, a9, cY, cZ, c0 i
	var c1, c2, ba, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df i
	var dg, dh, di, dj, av, dk, dl, dm, dn, do, dp, dq i
	var bb, C, E, q, bc, bd, be, bf, bg, bh, bi, r, bj, bk, bl, bm j
	var bn, bo, bp, l, w, dr, ds, bq j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, ch, cj, cl, co, cq, ct, cv, cy, cA, cC, cE, cH, cN, cP, cR
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cU, cW, cZ, c1, c4, c6, c8, da, dc, de, dh, dn, dp
	br = m.G0
	d = br - 960
	m.G0 = d
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if aw == 0 {
		goto k
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Z = 0
	bb = -1
	n = Z
	o = aw
	s = Z
	t = -1
	C = bb
	aa = Z
	E = bb
o:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	switch aa {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	default:
	}
	Fn58989(m, 0, 506096, 2580)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = d + 960
	return 1
t:
	dp = Fn59015(m, W)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto c
u:
	a6 = base.I32_extend8_s(a1*10) + (a2+-48)&255 + 31
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	a7 = i(u(cJ)>>13) & 1023
	if u(a6) < u(a7) {
		goto v
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	Fn53983(m, cK, d+752, 193, d+160, 584)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	X = Fn52838(m, d+8, 3, 13044)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 11150376
	f = X + 4
	cN = Fn9639(m, f, 1518384, 26)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	cP = Fn9639(m, f, 114175, 24)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	cR = Fn9639(m, f, 1498376, 24)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	a8 = d + 752
	cT = Fn9478(m, a8)
	a = m.M
	cU = Fn9639(m, f, a8, cT)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	cW = Fn9639(m, f, 1498401, 20)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	a9 = d + 160
	cY = Fn9478(m, a9)
	a = m.M
	cZ = Fn9639(m, f, a9, cY)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c1 = Fn9639(m, f, 1498335, 20)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	ba = *I(p.Add(a, v(u(e))+12))
	c3 = Fn9478(m, ba)
	a = m.M
	c4 = Fn9639(m, f, ba, c3)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	c6 = Fn9639(m, f, 1498356, 19)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	c8 = Fn8136(m, f, c, 12)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	da = Fn9639(m, f, 1513924, 52)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	dc = Fn8123(m, f, a7)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	de = Fn9639(m, f, 130797, 15)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	dn = Fn59015(m, X)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto c
f:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	Fn53983(m, ce, d+752, 193, d+160, 584)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	W = Fn52838(m, d+8, 3, 13043)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 11150376
	h = W + 4
	ch = Fn9639(m, h, 1518384, 26)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto d
	}
	cj = Fn9639(m, h, 114175, 24)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto d
	}
	cl = Fn9639(m, h, 1498376, 24)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto d
	}
	a3 = d + 752
	cn = Fn9478(m, a3)
	a = m.M
	co = Fn9639(m, h, a3, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto d
	}
	cq = Fn9639(m, h, 1498401, 20)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto d
	}
	a4 = d + 160
	cs = Fn9478(m, a4)
	a = m.M
	ct = Fn9639(m, h, a4, cs)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto d
	}
	cv = Fn9639(m, h, 1498335, 20)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto d
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	cx = Fn9478(m, a5)
	a = m.M
	cy = Fn9639(m, h, a5, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto d
	}
	cA = Fn9639(m, h, 1498356, 19)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto d
	}
	cC = Fn8136(m, h, c, g)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto d
	}
	cE = Fn9639(m, h, 475660, 33)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto d
	}
	goto t
l:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 1))))
	if u((a1+-58)&255) < 246 {
		goto f
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if 245 < u((a2+-58)&255) {
		goto u
	}
	goto f
w:
	aW = i(*B(p.Add(a, base.MemoryEA(m, 34900, 0, 1))))
	if aW == 0 {
		a0 = c
		goto x
	}
	ar = 34901
	A = c
	as = 9
	at = aW
y:
	S = at & 255
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if au == 0 {
		T = A
		V = S
		goto g
	}
	if as == 0 {
		T = A
		V = S
		goto g
	}
	if at&255 == au {
		goto z
	}
	b9 = Fn9245(m, S)
	a = m.M
	ca = Fn9245(m, au)
	a = m.M
	if b9 != ca {
		T = A
		V = S
		goto g
	}
z:
	aX = 1
	aY = A + aX
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if aZ != 0 {
		ar = ar + aX
		A = aY
		as = as + -1
		at = aZ
		goto y
	}
	a0 = aY
x:
	T = a0
	V = 0
g:
	cb = Fn9245(m, V)
	a = m.M
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	cd = Fn9245(m, cc)
	a = m.M
	if cb-cd != 0 {
		goto c
	}
	goto l
A:
	Fn58989(m, 983349, 506096, 2593)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn58989(m, 983152, 506096, 2592)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn58989(m, 206387, 506096, 2591)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1056926, 506096, 2588)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn58989(m, 983349, 506096, 2563)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn58989(m, 983152, 506096, 2562)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn58989(m, 206387, 506096, 2561)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn58989(m, 205156, 506096, 2560)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn58989(m, 869499, 506096, 2558)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn58989(m, 774251, 506096, 2557)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn58989(m, 983152, 506096, 2549)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn58989(m, 206387, 506096, 2548)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn58989(m, 205156, 506096, 2547)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn58989(m, 1036513, 506096, 2545)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn58989(m, 774251, 506096, 2544)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn58989(m, 868250, 506096, 2533)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn58989(m, 868250, 506096, 2504)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if aF != 4 {
		goto k
	}
	if c == 0 {
		goto C
	}
	if g == -1 {
		goto B
	}
	if l == -1 {
		goto A
	}
	if g == 12 {
		goto R
	}
	if g != 4 {
		goto S
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, 366773, 0, 1))))
	if aH == 0 {
		aL = c
		goto T
	}
	af = 366774
	x = c
	ag = 3
	ah = aH
U:
	G = ah & 255
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ai == 0 {
		H = x
		K = G
		goto h
	}
	if ag == 0 {
		H = x
		K = G
		goto h
	}
	if ah&255 == ai {
		goto V
	}
	bA = Fn9245(m, G)
	a = m.M
	bB = Fn9245(m, ai)
	a = m.M
	if bA != bB {
		H = x
		K = G
		goto h
	}
V:
	aI = 1
	aJ = x + aI
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if aK != 0 {
		af = af + aI
		x = aJ
		ag = ag + -1
		ah = aK
		goto U
	}
	aL = aJ
T:
	H = aL
	K = 0
h:
	bC = Fn9245(m, K)
	a = m.M
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	bE = Fn9245(m, bD)
	a = m.M
	if bC-bE != 0 {
		goto c
	}
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(bF)
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 372, 4))) = u(l)
	goto c
e:
	aF = aa + 1
	aG = *I(p.Add(a, v(u(o))+8))
	if aG != 0 {
		n = e
		o = aG
		s = c
		t = g
		C = l
		aa = aF
		E = w
		goto o
	}
	goto Q
s:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 1))))
	if by != 6 {
		goto I
	}
	bz = base.B2i32(k == -1)
	if k == -1 {
		goto W
	}
	if k != 8 {
		goto H
	}
W:
	if n == 0 {
		goto G
	}
	if s == 0 {
		goto F
	}
	if t == -1 {
		goto E
	}
	if C == -1 {
		goto D
	}
	if k == -1 {
		e = n
		c = s
		g = t
		l = C
		w = E
		goto e
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	bj = 56
	bk = 65280
	bl = 40
	bm = 16711680
	bn = 24
	bo = 4278190080
	bp = 8
	e = n
	c = s
	g = t
	l = C
	w = r<<(uint(bj)%64) | r&bk<<(uint(bl)%64) | (r&bm<<(uint(bn)%64) | r&bo<<(uint(bp)%64)) | (j(v(r)>>(uint(bp)%64))&bo | j(v(r)>>(uint(bn)%64))&bm | (j(v(r)>>(uint(bl)%64))&bk | j(v(r)>>(uint(bj)%64))))
	goto e
r:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 1))))
	if bx != 6 {
		goto N
	}
	if k != 8 {
		goto M
	}
	if n == 0 {
		goto L
	}
	if s == 0 {
		goto K
	}
	if t == -1 {
		goto J
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	bc = 56
	bd = 65280
	be = 40
	bf = 16711680
	bg = 24
	bh = 4278190080
	bi = 8
	e = n
	c = s
	g = t
	l = q<<(uint(bc)%64) | q&bd<<(uint(be)%64) | (q&bf<<(uint(bg)%64) | q&bh<<(uint(bi)%64)) | (j(v(q)>>(uint(bi)%64))&bh | j(v(q)>>(uint(bg)%64))&bf | (j(v(q)>>(uint(be)%64))&bd | j(v(q)>>(uint(bc)%64))))
	w = E
	goto e
q:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 1))))
	if bv != 12 {
		goto O
	}
	if n != 0 {
		e = n
		c = F
		g = k
		l = C
		w = E
		goto e
	}
	Fn58989(m, 205156, 506096, 2535)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 1))))
	if bs != 12 {
		goto P
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 100, 4)))
	if ax == 0 {
		goto c
	}
	D = ax
X:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 47, 1))))
	if bt&1 != 0 {
		goto m
	}
	ay = *I(p.Add(a, v(u(D))+12))
	bu = Fn9478(m, ay)
	a = m.M
	if bu != k {
		goto m
	}
	ab = 0
	if k == ab {
		ae = ab
		goto n
	}
	ac = ay
	ad = F
	az = k
Y:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aA != aB {
		goto Z
	}
	aC = 1
	aD = az + -1
	if aD != 0 {
		ac = ac + aC
		ad = ad + aC
		az = aD
		goto Y
	}
	ae = ab
n:
	if ae == 0 {
		e = D
		c = s
		g = t
		l = C
		w = E
		goto e
	}
m:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 348, 4)))
	if aE != 0 {
		D = aE
		goto X
	}
	goto c
Z:
	ae = aA - aB
	goto n
a:
	return 0
S:
	if u(g) < 11 {
		goto c
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, 34900, 0, 1))))
	if aR == 0 {
		aV = c
		goto aa
	}
	an = 34901
	z = c
	ao = 9
	ap = aR
ab:
	P = ap & 255
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aq == 0 {
		Q = z
		R = P
		goto i
	}
	if ao == 0 {
		Q = z
		R = P
		goto i
	}
	if ap&255 == aq {
		goto ac
	}
	bM = Fn9245(m, P)
	a = m.M
	bN = Fn9245(m, aq)
	a = m.M
	if bM != bN {
		Q = z
		R = P
		goto i
	}
ac:
	aS = 1
	aT = z + aS
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if aU != 0 {
		an = an + aS
		z = aT
		ao = ao + -1
		ap = aU
		goto ab
	}
	aV = aT
aa:
	Q = aV
	R = 0
i:
	bO = Fn9245(m, R)
	a = m.M
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	bQ = Fn9245(m, bP)
	a = m.M
	if bO-bQ != 0 {
		goto c
	}
	if g != 12 {
		goto f
	}
	goto l
R:
	aM = i(*B(p.Add(a, base.MemoryEA(m, 159096, 0, 1))))
	if aM == 0 {
		aQ = c
		goto ad
	}
	aj = 159097
	y = c
	ak = 11
	al = aM
ae:
	L = al & 255
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if am == 0 {
		N = y
		O = L
		goto j
	}
	if ak == 0 {
		N = y
		O = L
		goto j
	}
	if al&255 == am {
		goto af
	}
	bG = Fn9245(m, L)
	a = m.M
	bH = Fn9245(m, am)
	a = m.M
	if bG != bH {
		N = y
		O = L
		goto j
	}
af:
	aN = 1
	aO = y + aN
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if aP != 0 {
		aj = aj + aN
		y = aO
		ak = ak + -1
		al = aP
		goto ae
	}
	aQ = aO
ad:
	N = aQ
	O = 0
j:
	bI = Fn9245(m, O)
	a = m.M
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bK = Fn9245(m, bJ)
	a = m.M
	if bI-bK != 0 {
		goto w
	}
	bL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(bL)
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 376, 4))) = u(l)
	goto c
d:
	cG = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cH = Fn59015(m, W)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto a
v:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 360, 4)))
	av = a6 << 3
	*J(p.Add(a, base.MemoryEA(m, v(u(dj+av)), 0, 8))) = l
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 364, 4)))
	if w == -1 {
		goto ag
	}
	bq = w
ah:
	*J(p.Add(a, base.MemoryEA(m, v(u(dk+av)), 0, 8))) = bq
	dl = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(dl)
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 368, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dm+av)), 0, 8))) = 0
	goto c
b:
	dg = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	dh = Fn59015(m, X)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	{
		m.ExcTag = u(dg)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto a
ag:
	bq = 0
	goto ah
}
func Fn56504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, aV, aW, af, r, ag, aX, aY, ah, aZ, ai, aj, a0, a1, a2 i
	var a3, a4, ak, d, a5, al, R, a6, a7, a8, a9, ba, e, T, C, am i
	var an, bb, bc, bd, ao, ap, be, bf, bg, bh, bi, bj, aq, bk, bl, V i
	var bm, bn, bo, bp, K, bq, br, bs, bt, bu, bv, ar, bw, bx, by, L i
	var W, as, y, bz, at, bA, n, bB, au, bC, bD, bE, bF, bG, av, bH i
	var f, X, D, aw, ax, bI, bJ, bK, ay, az, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, N, Y, aA, z, bW, aB, bX, o, bY, aC, bZ i
	var b0, b1, g, Z, E, aD, aE, b2, b3, b4, aF, aG, b5, b6, b7, b8 i
	var b9, ca, aH, cb, cc, aa, cd, ce, cf, cg, O, ch, ci, cj, ck, cl i
	var cm, aI, cn, co, cp, P, ab, aJ, A, cq, aK, cr, q, cs, aL, ct i
	var cu, cv, cw, cx, aM, cy, l, ac, F, aN, aO, cz, cA, cB, aP, aQ i
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, Q, cN, cO, cP, cQ i
	var cR, cS, aR, cT, ad, aS, cU, cV, cW, cX, cY, cZ i
	var ae, G, aT, c0, s, c1, t, c2, w, c3, x, c4, c5 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aX, a0, bb, be, bn, bu, bI, bL, bO, b2, b5, ce, cl, cz, cC, cF
	_, _, _ = cR, cV, cY
	aU = m.G0
	c = aU - 1392
	m.G0 = c
	base.MemoryFill(m, c+1224, i(0), i(63))
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1296)), 0, 8))) = ae
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1316)), 0, 1))) = b(aV)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1288, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1308, 8))) = ae
	aW = 1
	*B(p.Add(a, v(u(c))+1304)) = b(aW)
	base.MemoryFill(m, c+1320, i(0), i(60))
	af = c + 96
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = G
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = r
	ag = c + 108
	*I(p.Add(a, u(af))) = ag
	*J(p.Add(a, v(u(c))+88)) = G
	*I(p.Add(a, v(u(c))+628)) = r
	*J(p.Add(a, v(u(c))+620)) = G
	*I(p.Add(a, v(u(c))+92)) = ag
	aX = 100
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(100), 4)))))
	ah = 1
	aZ = aY + ah
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(100), 4))), u(aZ))
	ai = c + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 4))) = r
	aj = c + 652
	*I(p.Add(a, u(ai))) = aj
	*J(p.Add(a, v(u(c))+632)) = G
	*I(p.Add(a, v(u(c))+1172)) = r
	*J(p.Add(a, v(u(c))+1164)) = G
	*I(p.Add(a, v(u(c))+636)) = aj
	a0 = 644
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(644), 4)))))
	a2 = a1 + ah
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(644), 4))), u(a2))
	*I(p.Add(a, v(u(c))+1180)) = r
	*B(p.Add(a, v(u(c))+1178)) = b(r)
	*I(p.Add(a, v(u(c))+1192)) = r
	*I(p.Add(a, v(u(c))+84)) = r
	a3 = Fn15245(m, l0, 256)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto b
	}
	ak = 0
	d = Fn59055(m, ak, 100, ak)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	al = d + 16
	aT = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = aT
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = aT
	R = d + 24
	a6 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = a6
	*I(p.Add(a, u(al))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	a7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4)))))
	a8 = a7 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), u(a8))
m:
	*I(p.Add(a, v(u(c))+76)) = 5417
	*I(p.Add(a, v(u(c))+72)) = 507062
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	c0 = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+40)) = c0
	Fn52839(m, a9, c+40)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = c + 88
	T = 1
	C = 0
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = s
	am = c + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(T)
	*I(p.Add(a, v(u(e))+1084)) = C
	*J(p.Add(a, v(u(e))+1076)) = s
	an = c + 652
	*I(p.Add(a, v(u(e))+548)) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 4))) = C
	*I(p.Add(a, u(am))) = an
	bb = 556
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	bd = bc + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(bd))
	*J(p.Add(a, u(e))) = s
	ao = c + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = s
	*I(p.Add(a, v(u(e))+540)) = C
	*J(p.Add(a, v(u(e))+532)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = C
	ap = c + 108
	*I(p.Add(a, v(u(e))+4)) = ap
	*I(p.Add(a, u(ao))) = ap
	be = 12
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	bg = bf + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(bg))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = s
	*H(p.Add(a, v(u(e))+1088)) = h(C)
	*B(p.Add(a, v(u(e))+1090)) = b(C)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	bh = 0
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18410556, 4)))
	bj = i(*S(p.Add(a, base.MemoryEA(m, 0, 18410567, 1))))
	if bj < bh {
		goto n
	}
	aq = 18410556
o:
	bk = Fn54207(m, l0, c+84, c+1224, c+88, aq, c+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	V = bk
p:
	if V == 0 {
		goto q
	}
	*I(p.Add(a, v(u(c))+64)) = 0
	bm = *I(p.Add(a, v(u(c))+80))
	bn = Fn54208(m, d, V, c+68, bm, c+64, c+88)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 0
	K = *I(p.Add(a, k[70]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(bp))
	bq = base.AtomicLoad32_8u(m, K, i(28))
	if bq != 1 {
		goto r
	}
	br = 0
	base.AtomicStore32_8(m, K, i(28), br)
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Fn57688(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 0
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[71])) = bv + 1
r:
	ar = *I(p.Add(a, v(u(c))+68))
	if ar == 0 {
		goto s
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	Fn56539(m, l0, ar, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
s:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	L = d + by
	W = 0
	as = *I(p.Add(a, v(u(d))+20))
	if as == W {
		n = W
		goto f
	}
	y = as
t:
	if u(L) < u(y) {
		goto g
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	if u(y+bz) < u(L) {
		goto g
	}
	n = y
f:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if L == n+bB {
		goto c
	}
	au = L - n
	*I(p.Add(a, v(u(n))+40)) = au
	if d == n {
		goto c
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if au != bC {
		goto c
	}
	Fn59057(m, d, n)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
c:
	Fn59059(m, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = 5440
	*I(p.Add(a, v(u(c))+56)) = 507062
	bF = *I(p.Add(a, k[70]))
	c1 = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+32)) = c1
	Fn52839(m, bF, c+32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(c))+68))
	if av == 0 {
		goto u
	}
	Fn54131(m, av, l0, c+64, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
u:
	f = c + 88
	X = 1
	D = 0
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = t
	aw = c + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(X)
	*I(p.Add(a, v(u(f))+1084)) = D
	*J(p.Add(a, v(u(f))+1076)) = t
	ax = c + 652
	*I(p.Add(a, v(u(f))+548)) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 4))) = D
	*I(p.Add(a, u(aw))) = ax
	bI = 556
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	bK = bJ + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(bK))
	*J(p.Add(a, u(f))) = t
	ay = c + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = t
	*I(p.Add(a, v(u(f))+540)) = D
	*J(p.Add(a, v(u(f))+532)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = D
	az = c + 108
	*I(p.Add(a, v(u(f))+4)) = az
	*I(p.Add(a, u(ay))) = az
	bL = 12
	bM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	bN = bM + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(bN))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = t
	*H(p.Add(a, v(u(f))+1088)) = h(D)
	*B(p.Add(a, v(u(f))+1090)) = b(D)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1388, 4))) = 5480
	*I(p.Add(a, v(u(c))+1384)) = 517148
	c2 = *J(p.Add(a, v(u(c))+1384))
	*J(p.Add(a, v(u(c))+24)) = c2
	bO = Fn54335(m, c+1224, 1, c+88, c+24)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn54205(m, c+1224, c+88)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		V = bQ
		goto p
	}
a:
	cX = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cY = Fn53157(m, c+88)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto v
	}
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
v:
	return 0
b:
	cV = Fn53157(m, c+88)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.G0 = c + 1392
	return 0
n:
	aq = bi
	goto o
q:
	Fn57561(m, c+88)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, v(u(c))+80))
	Fn54131(m, bT, l0, c+84, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	N = d + bV
	Y = 0
	aA = *I(p.Add(a, v(u(d))+20))
	if aA == Y {
		o = Y
		goto h
	}
	z = aA
w:
	if u(N) < u(z) {
		goto i
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	if u(z+bW) < u(N) {
		goto i
	}
	o = z
h:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if N == o+bY {
		goto d
	}
	aC = N - o
	*I(p.Add(a, v(u(o))+40)) = aC
	if d == o {
		goto d
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	if aC != bZ {
		goto d
	}
	Fn59057(m, d, o)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
d:
	Fn59059(m, d)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	g = c + 88
	Z = 1
	E = 0
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 544, 8))) = w
	aD = c + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1120, 8))) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1128, 1))) = b(Z)
	*I(p.Add(a, v(u(g))+1084)) = E
	*J(p.Add(a, v(u(g))+1076)) = w
	aE = c + 652
	*I(p.Add(a, v(u(g))+548)) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 4))) = E
	*I(p.Add(a, u(aD))) = aE
	b2 = 556
	b3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4)))))
	b4 = b3 + Z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4))), u(b4))
	*J(p.Add(a, u(g))) = w
	aF = c + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = w
	*I(p.Add(a, v(u(g))+540)) = E
	*J(p.Add(a, v(u(g))+532)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = E
	aG = c + 108
	*I(p.Add(a, v(u(g))+4)) = aG
	*I(p.Add(a, u(aF))) = aG
	b5 = 12
	b6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4)))))
	b7 = b6 + Z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), u(b7))
	*J(p.Add(a, v(u(g))+1104)) = 12231
	*J(p.Add(a, v(u(g))+1096)) = w
	*H(p.Add(a, v(u(g))+1088)) = h(E)
	*B(p.Add(a, v(u(g))+1090)) = b(E)
	*I(p.Add(a, v(u(g))+1112)) = g
	Fn57559(m, g)
	a = m.M
	b8 = 0
	b9 = *I(p.Add(a, base.MemoryEA(m, 0, 18410568, 4)))
	ca = i(*S(p.Add(a, base.MemoryEA(m, 0, 18410579, 1))))
	if ca < b8 {
		goto x
	}
	aH = 18410568
y:
	cb = Fn54207(m, l0, c+84, c+1224, c+88, aH, c+80)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aa = cb
z:
	if aa == 0 {
		goto A
	}
	*I(p.Add(a, v(u(c))+64)) = 0
	cd = *I(p.Add(a, v(u(c))+80))
	ce = Fn54209(m, d, aa, c+68, cd, c+64, c+88)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 0
	O = *I(p.Add(a, k[70]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), u(cg))
	ch = base.AtomicLoad32_8u(m, O, i(28))
	if ch != 1 {
		goto B
	}
	ci = 0
	base.AtomicStore32_8(m, O, i(28), ci)
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Fn57688(m, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = 0
	cm = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[71])) = cm + 1
B:
	aI = *I(p.Add(a, v(u(c))+68))
	if aI == 0 {
		goto C
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	Fn56539(m, l0, aI, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
C:
	cp = *I(p.Add(a, v(u(d))+44))
	P = d + cp
	ab = 0
	aJ = *I(p.Add(a, v(u(d))+20))
	if aJ == ab {
		q = ab
		goto j
	}
	A = aJ
D:
	if u(P) < u(A) {
		goto k
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	if u(A+cq) < u(P) {
		goto k
	}
	q = A
j:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if P == q+cs {
		goto e
	}
	aL = P - q
	*I(p.Add(a, v(u(q))+40)) = aL
	if d == q {
		goto e
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	if aL != ct {
		goto e
	}
	Fn59057(m, d, q)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
e:
	Fn59059(m, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+52)) = 5477
	*I(p.Add(a, v(u(c))+48)) = 507062
	cw = *I(p.Add(a, k[70]))
	c3 = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = c3
	Fn52839(m, cw, c+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(c))+68))
	if aM == 0 {
		goto E
	}
	Fn54131(m, aM, l0, c+64, 1)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
E:
	l = c + 88
	ac = 1
	F = 0
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 544, 8))) = x
	aN = c + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 1120, 8))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1128, 1))) = b(ac)
	*I(p.Add(a, v(u(l))+1084)) = F
	*J(p.Add(a, v(u(l))+1076)) = x
	aO = c + 652
	*I(p.Add(a, v(u(l))+548)) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 4))) = F
	*I(p.Add(a, u(aN))) = aO
	cz = 556
	cA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(556), 4)))))
	cB = cA + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(556), 4))), u(cB))
	*J(p.Add(a, u(l))) = x
	aP = c + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = x
	*I(p.Add(a, v(u(l))+540)) = F
	*J(p.Add(a, v(u(l))+532)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = F
	aQ = c + 108
	*I(p.Add(a, v(u(l))+4)) = aQ
	*I(p.Add(a, u(aP))) = aQ
	cC = 12
	cD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(12), 4)))))
	cE = cD + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(12), 4))), u(cE))
	*J(p.Add(a, v(u(l))+1104)) = 12231
	*J(p.Add(a, v(u(l))+1096)) = x
	*H(p.Add(a, v(u(l))+1088)) = h(F)
	*B(p.Add(a, v(u(l))+1090)) = b(F)
	*I(p.Add(a, v(u(l))+1112)) = l
	Fn57559(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1388, 4))) = 5480
	*I(p.Add(a, v(u(c))+1384)) = 517148
	c4 = *J(p.Add(a, v(u(c))+1384))
	*J(p.Add(a, v(u(c))+8)) = c4
	cF = Fn54335(m, c+1224, 1, c+88, c+8)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn54205(m, c+1224, c+88)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aa = cH
	goto z
F:
	n = W
	goto f
g:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn59057(m, d, y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if at != 0 {
		y = at
		goto t
	}
	goto F
G:
	o = Y
	goto h
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn59057(m, d, z)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aB != 0 {
		z = aB
		goto w
	}
	goto G
x:
	aH = b9
	goto y
A:
	Fn57561(m, c+88)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *I(p.Add(a, v(u(c))+80))
	Fn54131(m, cK, l0, c+84, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = 0
	Q = *I(p.Add(a, k[70]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4))), u(cM))
	cN = base.AtomicLoad32_8u(m, Q, i(28))
	if cN != 1 {
		goto H
	}
	cO = 0
	base.AtomicStore32_8(m, Q, i(28), cO)
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	Fn57688(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = 0
	cS = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[71])) = cS + 1
H:
	aR = *I(p.Add(a, v(u(d))+20))
	Fn59059(m, d)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	ad = aR
I:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	Fn59057(m, d, ad)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if aS != 0 {
		ad = aS
		goto I
	}
	goto b
l:
	q = ab
	goto j
k:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn59057(m, d, A)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aK != 0 {
		A = aK
		goto D
	}
	goto l
	goto l
}
func Fn57381(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, b, av, aw, ax, ay, h, c, az, aA, o, Y, aB, q, Z, aC i
	var r, s, aD, t, aa, l, ab, w, ac, x, aE, y, z, aF, A, C i
	var e, aG, D, aH, ad, aI, ae, aJ, aK, af, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, ag, E, ah, a1, a2, a3 i
	var a4, d, a5, a6, F, ai, a7, G, aj, a8, H, K, a9, L, ak, n i
	var al, N, am, O, ba, P, Q, bb, R, T, f, bc, U, bd, an, be i
	var bf, V, bg, ao, bh, W, bi, ap, bj, aq, bk, bl, ar, bm, bn, bo i
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU i
	var g, bV, bW, bX, bY, bZ, as, b0, b1, b2, b3, b4, at, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, X i
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu j
	_, _, _, _, _, _, _, _, _ = aL, aW, bm, bF, bT, bX, b2, b7, cg
	au = m.G0
	b = au - 112
	m.G0 = b
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i) i)(m, 13504, b+96)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto m
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if h != 0 {
		goto n
	}
m:
	c = Fn9626(m, b+96)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	Y = Fn64572(m, aA, 65536, o, o)
	a = m.M
	if Y == o {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 1
o:
	aB = *I(p.Add(a, u(c)))
	q = 0
	Z = Fn64572(m, aB, 2, q, q)
	a = m.M
	if Z == q {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 11066
p:
	aC = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, aC, 512, r, r)
	a = m.M
	if s == r {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = 6
	*I(p.Add(a, u(s))) = 1007706
q:
	aD = *I(p.Add(a, u(c)))
	t = 0
	aa = Fn64572(m, aD, 128, t, t)
	a = m.M
	if aa == t {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 523
r:
	l = 44
s:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[95]))), 0, 1))))
	if ab == 47 {
		goto d
	}
	if ab == 92 {
		goto d
	}
	w = -1
	ac = l + w
	if ac != w {
		l = ac
		goto s
	}
	x = w
t:
	aE = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, aE, 64, y, y)
	a = m.M
	if z == y {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 43 - x
	*I(p.Add(a, u(z))) = x + 518256
u:
	aF = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aF, 256, A, A)
	a = m.M
	if C == A {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 18
	*I(p.Add(a, u(C))) = 425167
v:
	e = Fn9646(m, b+64, 1543295)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	D = Fn7953(m, e, 870301, 44)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	ad = D + 8
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = aI
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = ci
	*J(p.Add(a, u(D))) = 0
	ae = 0
	*I(p.Add(a, u(ad))) = ae
	aJ = *I(p.Add(a, v(u(b))+80))
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if aK < ae {
		goto w
	}
	af = b + 80
x:
	*I(p.Add(a, u(b))) = af
	aL = Fn9627(m, c, 11066, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto y
	}
	ca = i(*S(p.Add(a, v(u(b))+91)))
	if -1 < ca {
		goto z
	}
	cb = *I(p.Add(a, v(u(b))+80))
	cc = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
z:
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < cd {
		goto A
	}
	ce = *I(p.Add(a, u(e)))
	cf = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
A:
	cg = Fn9629(m, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	X = 1
g:
	m.G0 = b + 112
	return X
n:
	*I(p.Add(a, v(u(b))+60)) = h
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i) i)(m, 226036, b+56)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto B
	}
	ag = 0
	*I(p.Add(a, v(u(b))+56)) = ag
	g = ag
c:
	bV = *I(p.Add(a, k[96]))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, h)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(b))+56))
	if at == 0 {
		X = g
		goto g
	}
	b5 = *I(p.Add(a, v(u(b))+60))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, at)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto C
	}
	X = g
	goto g
a:
	return 0
d:
	x = l
	goto t
e:
	aV = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = Fn9629(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
f:
	aR = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aS {
		goto D
	}
	aT = *I(p.Add(a, u(e)))
	aU = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto e
w:
	af = aJ
	goto x
y:
	aN = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < aO {
		goto E
	}
	aP = *I(p.Add(a, v(u(b))+80))
	aQ = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto f
b:
	bZ = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if as == 0 {
		goto F
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 8, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, as)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto G
	}
F:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
B:
	E = 0
	ah = *I(p.Add(a, v(u(b))+56))
	if ah == E {
		g = E
		goto c
	}
	a1 = Fn9478(m, l0)
	a = m.M
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i) i)(m, l0, a1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if a3 == 0 {
		g = E
		goto c
	}
	d = Fn9626(m, b+96)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = 0
	ai = Fn64572(m, a6, 65536, F, F)
	a = m.M
	if ai == F {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1
H:
	a7 = *I(p.Add(a, u(d)))
	G = 0
	aj = Fn64572(m, a7, 2, G, G)
	a = m.M
	if aj == G {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 11066
I:
	a8 = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, a8, 512, H, H)
	a = m.M
	if K == H {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 6
	*I(p.Add(a, u(K))) = 1007706
J:
	a9 = *I(p.Add(a, u(d)))
	L = 0
	ak = Fn64572(m, a9, 128, L, L)
	a = m.M
	if ak == L {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 538
K:
	n = 44
L:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[95]))), 0, 1))))
	if al == 47 {
		goto h
	}
	if al == 92 {
		goto h
	}
	N = -1
	am = n + N
	if am != N {
		n = am
		goto L
	}
	O = N
M:
	ba = *I(p.Add(a, u(d)))
	P = 0
	Q = Fn64572(m, ba, 64, P, P)
	a = m.M
	if Q == P {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 43 - O
	*I(p.Add(a, u(Q))) = O + 518256
N:
	bb = *I(p.Add(a, u(d)))
	R = 0
	T = Fn64572(m, bb, 256, R, R)
	a = m.M
	if T == R {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 18
	*I(p.Add(a, u(T))) = 425167
O:
	f = Fn9646(m, b+28, 1543295)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto i
	}
	U = Fn7953(m, f, 1497875, 27)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto j
	}
	an = U + 8
	be = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = be
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = cm
	*J(p.Add(a, u(U))) = 0
	*I(p.Add(a, u(an))) = 0
	bf = Fn9478(m, l0)
	a = m.M
	V = Fn7953(m, b+40, l0, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto k
	}
	ao = V + 8
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = bh
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, v(u(b))+64)) = cn
	*J(p.Add(a, u(V))) = 0
	*I(p.Add(a, u(ao))) = 0
	W = Fn7953(m, b+64, 1498852, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto l
	}
	ap = W + 8
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = bj
	co = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, v(u(b))+80)) = co
	*J(p.Add(a, u(W))) = 0
	aq = 0
	*I(p.Add(a, u(ap))) = aq
	bk = *I(p.Add(a, v(u(b))+80))
	bl = i(*S(p.Add(a, v(u(b))+91)))
	if bl < aq {
		goto P
	}
	ar = b + 80
Q:
	*I(p.Add(a, v(u(b))+16)) = ar
	bm = Fn9627(m, d, 11066, b+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto R
	}
	bH = i(*S(p.Add(a, v(u(b))+91)))
	if -1 < bH {
		goto S
	}
	bI = *I(p.Add(a, v(u(b))+80))
	bJ = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
S:
	bK = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < bK {
		goto T
	}
	bL = *I(p.Add(a, v(u(b))+64))
	bM = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
T:
	bN = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < bN {
		goto U
	}
	bO = *I(p.Add(a, v(u(b))+40))
	bP = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
U:
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bQ {
		goto V
	}
	bR = *I(p.Add(a, u(f)))
	bS = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
V:
	bT = Fn9629(m, d)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	g = 1
	goto c
h:
	O = n
	goto M
i:
	bE = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bF = Fn9629(m, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto b
j:
	bA = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bB {
		goto W
	}
	bC = *I(p.Add(a, u(f)))
	bD = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto i
k:
	bw = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < bx {
		goto X
	}
	by = *I(p.Add(a, v(u(b))+40))
	bz = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, by, bz&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto j
l:
	bs = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < bt {
		goto Y
	}
	bu = *I(p.Add(a, v(u(b))+64))
	bv = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto k
P:
	ar = bk
	goto Q
R:
	bo = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 91, 1))))
	if -1 < bp {
		goto Z
	}
	bq = *I(p.Add(a, v(u(b))+80))
	br = *I(p.Add(a, v(u(b))+88))
	Fn9018(m, bq, br&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto l
G:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, c, X, Y, Z, Q, aa, ab, ac, n, d, ad, ae, af, ag i
	var ah, ai, o, e, aj, ak, al, am, an, ao, q, f, ap, aq, ar, as i
	var at, au, r, g, av, aw, ax, ay, az, aA, s, h, aB, aC, aD, aE i
	var aF, aG, t, k, aH, aI, aJ, aK, aL, aM, aN, aO, w, x, aP, aQ i
	var aR, R, T, aS, aT, aU, aV, y, z, aW, aX, aY, aZ, A, B, a0 i
	var a1, a2, a3, C, D, a4, a5, a6, a7, E, F, a8, a9, ba, bb, G i
	var H, bc, bd, be, bf, K, L, bg, bh, bi, bj, U, N, bk, l, bl i
	var bm, bn, O, P, bo, bp, bq, V, br, bs, bt, bu, bv, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL i
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 j
	W = m.G0
	b = W - 288
	m.G0 = b
	c = Fn9646(m, b+76, 69577)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		U = 1
		N = b + 88
		goto g
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if Y < 0 {
		goto j
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = Z
	bM = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = bM
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = 23954
	*I(p.Add(a, v(u(b))+108)) = 23955
	*I(p.Add(a, v(u(b))+104)) = 23956
	*I(p.Add(a, v(u(b))+100)) = 2
	n = b + 116
	d = Fn9646(m, b+64, 248476)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		K = 1
		L = n
		goto a
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if ae < 0 {
		goto l
	}
	bN = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bN
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 4))) = af
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = 23957
	*I(p.Add(a, v(u(b))+136)) = 23958
	*I(p.Add(a, v(u(b))+132)) = 23959
	*I(p.Add(a, v(u(b))+128)) = 2
	o = b + 144
	e = Fn9646(m, b+52, 332799)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		G = 1
		H = o
		goto b
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if ak < 0 {
		goto n
	}
	bO = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bO
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 4))) = al
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = 23960
	*I(p.Add(a, v(u(b))+164)) = 23961
	*I(p.Add(a, v(u(b))+160)) = 23962
	*I(p.Add(a, v(u(b))+156)) = 2
	q = b + 172
	f = Fn9646(m, b+40, 76070)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		E = 1
		F = q
		goto c
	}
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if aq < 0 {
		goto p
	}
	bP = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bP
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+180)), 0, 4))) = ar
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4))) = 23963
	*I(p.Add(a, v(u(b))+192)) = 23964
	*I(p.Add(a, v(u(b))+188)) = 23965
	*I(p.Add(a, v(u(b))+184)) = 2
	r = b + 200
	g = Fn9646(m, b+28, 436368)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		C = 1
		D = r
		goto d
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if aw < 0 {
		goto r
	}
	bQ = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = bQ
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 4))) = ax
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 4))) = 23966
	*I(p.Add(a, v(u(b))+220)) = 23967
	*I(p.Add(a, v(u(b))+216)) = 23968
	*I(p.Add(a, v(u(b))+212)) = 2
	s = b + 228
	h = Fn9646(m, b+16, 225948)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		A = 1
		B = s
		goto e
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if aC < 0 {
		goto t
	}
	bR = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = bR
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+236)), 0, 4))) = aD
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 252, 4))) = 23969
	*I(p.Add(a, v(u(b))+248)) = 23970
	*I(p.Add(a, v(u(b))+244)) = 23971
	*I(p.Add(a, v(u(b))+240)) = 2
	t = b + 256
	k = Fn9646(m, b+4, 225901)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		y = 1
		z = t
		goto f
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if aI < 0 {
		goto v
	}
	bS = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bS
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+264)), 0, 4))) = aJ
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 4))) = 23972
	*I(p.Add(a, v(u(b))+276)) = 23973
	*I(p.Add(a, v(u(b))+272)) = 23974
	*I(p.Add(a, v(u(b))+268)) = 2
	Fn53603(m, l0, b+88, b+284, 7)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto x
	}
	O = 196
y:
	P = b + 88 + O
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(P+-17)), 0, 1))))
	if -1 < bo {
		goto z
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(P+-28)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(P+-20)), 0, 4)))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
z:
	V = O + -28
	if V != 0 {
		O = V
		goto y
	}
	br = i(*S(p.Add(a, v(u(k))+11)))
	if -1 < br {
		goto A
	}
	bs = *I(p.Add(a, u(k)))
	bt = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
A:
	bu = i(*S(p.Add(a, v(u(h))+11)))
	if -1 < bu {
		goto B
	}
	bv = *I(p.Add(a, u(h)))
	bw = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
B:
	bx = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < bx {
		goto C
	}
	by = *I(p.Add(a, u(g)))
	bz = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
C:
	bA = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < bA {
		goto D
	}
	bB = *I(p.Add(a, u(f)))
	bC = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
D:
	bD = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bD {
		goto E
	}
	bE = *I(p.Add(a, u(e)))
	bF = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
E:
	bG = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bG {
		goto F
	}
	bH = *I(p.Add(a, u(d)))
	bI = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
F:
	bJ = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bJ {
		goto G
	}
	bK = *I(p.Add(a, u(c)))
	bL = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
G:
	m.G0 = b + 288
	return
g:
	bk = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if U == 0 {
		goto h
	}
	if b+88 == N {
		goto h
	}
	l = N + -28
H:
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+11)), 0, 1))))
	if -1 < bl {
		goto I
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
I:
	if l != b+88 {
		l = l + -28
		goto H
	}
h:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	return
a:
	bg = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bh {
		goto J
	}
	bi = *I(p.Add(a, u(c)))
	bj = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	U = K
	N = L
	goto g
j:
	Q = b + 88
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, Q, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		K = 1
		L = Q
		goto a
	}
	goto k
b:
	bc = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bd {
		goto K
	}
	be = *I(p.Add(a, u(d)))
	bf = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, be, bf&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	K = G
	L = H
	goto a
l:
	ag = *I(p.Add(a, u(d)))
	ah = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, n, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		G = 1
		H = n
		goto b
	}
	goto m
c:
	a8 = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < a9 {
		goto L
	}
	ba = *I(p.Add(a, u(e)))
	bb = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	G = E
	H = F
	goto b
n:
	am = *I(p.Add(a, u(e)))
	an = *I(p.Add(a, v(u(e))+4))
	Fn7948(m, o, am, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		E = 1
		F = o
		goto c
	}
	goto o
d:
	a4 = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a5 {
		goto M
	}
	a6 = *I(p.Add(a, u(f)))
	a7 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	E = C
	F = D
	goto c
p:
	as = *I(p.Add(a, u(f)))
	at = *I(p.Add(a, v(u(f))+4))
	Fn7948(m, q, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		C = 1
		D = q
		goto d
	}
	goto q
e:
	a0 = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a1 {
		goto N
	}
	a2 = *I(p.Add(a, u(g)))
	a3 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	C = A
	D = B
	goto d
r:
	ay = *I(p.Add(a, u(g)))
	az = *I(p.Add(a, v(u(g))+4))
	Fn7948(m, r, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		A = 1
		B = r
		goto e
	}
	goto s
f:
	aW = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aX {
		goto O
	}
	aY = *I(p.Add(a, u(h)))
	aZ = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	A = y
	B = z
	goto e
t:
	aE = *I(p.Add(a, u(h)))
	aF = *I(p.Add(a, v(u(h))+4))
	Fn7948(m, s, aE, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		y = 1
		z = s
		goto f
	}
	goto u
i:
	aS = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aT {
		goto P
	}
	aU = *I(p.Add(a, u(k)))
	aV = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	y = T
	z = t
	goto f
v:
	aK = *I(p.Add(a, u(k)))
	aL = *I(p.Add(a, v(u(k))+4))
	Fn7948(m, t, aK, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		T = 1
		goto i
	}
	goto w
x:
	aO = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = 196
Q:
	x = b + 88 + w
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(x+-17)), 0, 1))))
	if -1 < aP {
		goto R
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x+-28)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(x+-20)), 0, 4)))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
R:
	R = w + -28
	if R != 0 {
		w = R
		goto Q
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	T = 0
	goto i
}
func Fn59894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, E, ad, ae, af, j, l, s, t, f, F, d, ag, ah, G, ai i
	var aj, ak, n, w, al, x, J, K, b, am, an, L, ao, ap, aq, o i
	var y, ar, N, z, O, c, as, at, P, au, av, aw, q, A, ax, Q i
	var R, e, ay, az, S, aA, aB, aC, r, aD, T, aE, aF, U, V, C i
	var aG, W, aH, X, aI, Y, aJ, aK, D, Z, aL, aM, g, aa, h, ab i
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	if 55295 < u(l0) {
		goto v
	}
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&268435454)), 11302144, 2))))
	j = ac<<2 + l0&31
d:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(j<<1)), 11302144, 2))))
	if l&8 != 0 {
		goto w
	}
	if l&2 == 0 {
		g = l0
		goto e
	}
	g = l0 + base.I32_extend16_s(l)>>7
e:
	if g == l0 {
		goto x
	}
	aa = 0
y:
	h = g ^ aa
b:
	return h
v:
	if 65535 < u(l0) {
		goto z
	}
	if u(l0) < 56320 {
		goto A
	}
	E = 0
B:
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+i(u(l0)>>4)&268435454)), 11302144, 2))))
	j = ad<<2 + l0&31
	goto d
z:
	if u(l0) <= 1114111 {
		goto C
	}
	j = 3596
	goto d
A:
	E = 640
	goto B
C:
	if !(u(l0) <= 919551) {
		j = 13368
		goto d
	}
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>10)&4194302)), 11306304, 2))))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>4)&126+ae<<1)), 11302144, 2))))
	j = af<<2 + l0&31
	goto d
w:
	s = i(u(l)>>3) & 8190
	t = s + 11298050
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 11298048, 2))))
	if f&16384 == 0 {
		goto D
	}
	if l4 != 3 {
		goto n
	}
	if 295 < l0 {
		goto E
	}
	if u(l0+-73) < 2 {
		goto o
	}
	switch l0 + -204 {
	case 0:
		goto p
	case 1:
		goto k
	default:
	}
a:
	if l&2 == 0 {
		goto F
	}
	if f&16 != 0 {
		goto G
	}
F:
	if f&1 == 0 {
		g = l0
		goto e
	}
	if f&256 != 0 {
		goto H
	}
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+i(k[97]))), 0, 2))))
	g = aH
	goto e
l:
	*I(p.Add(a, u(l3))) = 11297974
	return 3
D:
	if f&128 == 0 {
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(f&127)), 11296144, 1))))
	V = 2
	if f&256 != 0 {
		goto I
	}
	C = t + U<<1
J:
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	W = aG & 15
	if W == 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = C + 2
	return W
q:
	if l1 == 0 {
		goto r
	}
	R = 1
K:
	e = m.T0[l1].(func(*base.Module, i, i) i)(m, l2, base.I32_extend8_s(R))
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	if e < 0 {
		goto r
	}
	if 55295 < u(e) {
		goto L
	}
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>4)&268435454)), 11302144, 2))))
	r = az<<2 + e&31
f:
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(r<<1)), 11302144, 2))))
	T = aD & 7
	if 3 < u(T) {
		R = 0
		goto K
	}
	if T != 0 {
		goto a
	}
r:
	aE = Fn59895(m, l1, l2, -1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if aE == 0 {
		goto a
	}
	return 962
M:
	if l0 != 931 {
		goto a
	}
	goto q
s:
	*I(p.Add(a, u(l3))) = 11296400
	return 2
n:
	if l0 != 304 {
		goto t
	}
	if l4 != 2 {
		goto t
	}
	return 105
k:
	*I(p.Add(a, u(l3))) = 11297968
	return 3
p:
	*I(p.Add(a, u(l3))) = 11297962
	return 3
o:
	if l1 == 0 {
		goto u
	}
	F = 1
N:
	d = m.T0[l1].(func(*base.Module, i, i) i)(m, l2, base.I32_extend8_s(F))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if d < 0 {
		goto u
	}
	if 55295 < u(d) {
		goto O
	}
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>4)&268435454)), 11302144, 2))))
	n = ah<<2 + d&31
g:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(n<<1)), 11302144, 2))))
	if w&8 != 0 {
		goto P
	}
	x = w & 96
Q:
	if x == 96 {
		F = 0
		goto N
	}
	if x == 64 {
		goto R
	}
u:
	if l0 == 205 {
		goto k
	}
	if l0 != 296 {
		goto n
	}
	goto l
E:
	switch l0 + -302 {
	case 0:
		goto o
	case 1:
		goto a
	case 2:
		goto s
	default:
	}
	if l0 == 296 {
		goto l
	}
	if l0 == 931 {
		goto q
	}
	goto a
R:
	J = 0
	if 295 < l0 {
		goto S
	}
	switch l0 + -73 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	switch l0 + -204 {
	case 0:
		goto p
	case 1:
		goto k
	default:
		h = J
		goto b
	}
c:
	return 0
O:
	if 65535 < u(d) {
		goto V
	}
	if u(d) < 56320 {
		goto W
	}
	G = 0
X:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+i(u(d)>>4)&268435454)), 11302144, 2))))
	n = ai<<2 + d&31
	goto g
V:
	if u(d) <= 1114111 {
		goto Y
	}
	n = 3596
	goto g
W:
	G = 640
	goto X
Y:
	if !(u(d) <= 919551) {
		n = 13368
		goto g
	}
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>10)&4194302)), 11306304, 2))))
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>4)&126+aj<<1)), 11302144, 2))))
	n = ak<<2 + d&31
	goto g
P:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(w)>>3)&8190)), 11298048, 2))))
	x = i(u(al)>>7) & 96
	goto Q
U:
	*I(p.Add(a, u(l3))) = 11297952
	return 2
T:
	*I(p.Add(a, u(l3))) = 11296400
	return 2
S:
	if l0 == 296 {
		goto l
	}
	if l0 != 302 {
		h = J
		goto b
	}
	*I(p.Add(a, u(l3))) = 11297956
	return 2
t:
	if l0 != 775 {
		goto h
	}
	if l4 != 2 {
		goto h
	}
	if l1 == 0 {
		goto a
	}
	K = 255
Z:
	b = m.T0[l1].(func(*base.Module, i, i) i)(m, l2, base.I32_extend8_s(K))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if b < 0 {
		goto h
	}
	if b != 73 {
		goto aa
	}
	return 0
h:
	if l0 != 73 {
		goto m
	}
	if l4 != 2 {
		goto m
	}
	z = 305
	if l1 == 0 {
		h = z
		goto b
	}
	O = 1
ab:
	c = m.T0[l1].(func(*base.Module, i, i) i)(m, l2, base.I32_extend8_s(O))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if c < 0 {
		h = z
		goto b
	}
	if c == 775 {
		goto m
	}
	if 55295 < u(c) {
		goto ac
	}
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&268435454)), 11302144, 2))))
	q = at<<2 + c&31
i:
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(q<<1)), 11302144, 2))))
	if A&8 != 0 {
		goto ad
	}
	Q = A & 96
ae:
	if Q == 96 {
		O = 0
		goto ab
	}
	h = z
	goto b
aa:
	if 55295 < u(b) {
		goto af
	}
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&268435454)), 11302144, 2))))
	o = an<<2 + b&31
j:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(o<<1)), 11302144, 2))))
	if y&8 != 0 {
		goto ag
	}
	N = y & 96
ah:
	if N == 96 {
		K = 0
		goto Z
	}
	goto h
af:
	if 65535 < u(b) {
		goto ai
	}
	if u(b) < 56320 {
		goto aj
	}
	L = 0
ak:
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+i(u(b)>>4)&268435454)), 11302144, 2))))
	o = ao<<2 + b&31
	goto j
ai:
	if u(b) <= 1114111 {
		goto al
	}
	o = 3596
	goto j
aj:
	L = 640
	goto ak
al:
	if !(u(b) <= 919551) {
		o = 13368
		goto j
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>10)&4194302)), 11306304, 2))))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&126+ap<<1)), 11302144, 2))))
	o = aq<<2 + b&31
	goto j
ag:
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(y)>>3)&8190)), 11298048, 2))))
	N = i(u(ar)>>7) & 96
	goto ah
m:
	if l0 != 304 {
		goto M
	}
	goto s
ac:
	if 65535 < u(c) {
		goto am
	}
	if u(c) < 56320 {
		goto an
	}
	P = 0
ao:
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+i(u(c)>>4)&268435454)), 11302144, 2))))
	q = au<<2 + c&31
	goto i
am:
	if u(c) <= 1114111 {
		goto ap
	}
	q = 3596
	goto i
an:
	P = 640
	goto ao
ap:
	if !(u(c) <= 919551) {
		q = 13368
		goto i
	}
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>10)&4194302)), 11306304, 2))))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&126+av<<1)), 11302144, 2))))
	q = aw<<2 + c&31
	goto i
ad:
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(A)>>3)&8190)), 11298048, 2))))
	Q = i(u(ax)>>7) & 96
	goto ae
L:
	if 65535 < u(e) {
		goto aq
	}
	if u(e) < 56320 {
		goto ar
	}
	S = 0
as:
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(S+i(u(e)>>4)&268435454)), 11302144, 2))))
	r = aA<<2 + e&31
	goto f
aq:
	if u(e) <= 1114111 {
		goto at
	}
	r = 3596
	goto f
ar:
	S = 640
	goto as
at:
	if !(u(e) <= 919551) {
		r = 13368
		goto f
	}
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>10)&4194302)), 11306304, 2))))
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>4)&126+aB<<1)), 11302144, 2))))
	r = aC<<2 + e&31
	goto f
I:
	C = t + U<<(uint(V)%32) + V
	goto J
H:
	ab = s + i(k[98])
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 2, 2))))
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 2))))
	g = aL<<16 | aM
	goto e
G:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(f&15)), 11296144, 1))))
	if f&256 != 0 {
		goto au
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+X<<1)), 0, 2))))
	D = aI
av:
	if f&1024 != 0 {
		goto aw
	}
	Z = D
ax:
	return Z + l0
au:
	Y = t + X<<2
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 2, 2))))
	D = aJ<<16 | aK
	goto av
aw:
	Z = 0 - D
	goto ax
x:
	aa = -1
	goto y
}
func Fn65780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var al, bc, am, bd, K, L, be, an, ao, ap, o, aq, bf, bg, bh, N i
	var ar, as, d, at, au, q, O, bi, av, aw, ax, r, y, P, Q, bj i
	var z, ay, R, bk, S, az, A, aA, aB, T, bl, e, V, bm, C, aC i
	var bn, bo, s, aD, W, bp, X, D, Y, Z, aE, aF, aG, t, aH, bq i
	var c, br, bs, aI, aJ, aa, E, ab, bt, aK, aL, ac, bu, w, bv, bw i
	var aM, aN, ad, aO, aP, bx, aQ, F, aR, aS, aT, aU, G, aV, f, g i
	var by, bz, aW, ae, h, bA, bB, af, aX, k, bC, bD, ag, aY, l, bE i
	var bF, ah, aZ, n, bG, bH, a0, a1, x, bI, bJ, ai, bK, bL, a2, a3 i
	var aj, a4, a5, H, a6, a7, a8, ak, a9, ba, bb, bM, bN, bO j
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if l6 != 0 {
		goto l
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if bc != 0 {
		goto b
	}
l:
	am = 0
	if al == 1 {
		K = am
		goto c
	}
	if l3 != 1 {
		goto b
	}
	if u(al+-3) < 3 {
		K = am
		goto c
	}
b:
	bd = *I(p.Add(a, v(u(l2))+4))
	K = i(4) << (uint(bd) % 32)
c:
	L = 0
	if l6 == L {
		o = L
		goto d
	}
	be = *I(p.Add(a, v(u(l2))+16))
	if be != 3 {
		o = L
		goto d
	}
	an = *I(p.Add(a, u(l2)))
	ao = 17
	if u(an) < u(ao) {
		goto m
	}
	ap = ao
n:
	o = ap
d:
	aq = *I(p.Add(a, v(u(l2))+8))
	if l5 != 0 {
		goto o
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bh = *I(p.Add(a, u(l0)))
	d = bf
	at = bg
	au = bh
p:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = q
	*I(p.Add(a, v(u(l0))+32)) = o
	*I(p.Add(a, v(u(l0))+180)) = q
	*I(p.Add(a, v(u(l0))+140)) = q
	*I(p.Add(a, v(u(l0))+24)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = d
	O = au - at
	*I(p.Add(a, v(u(l0))+16)) = O
	*I(p.Add(a, v(u(l0))+28)) = O
	*I(p.Add(a, v(u(l0))+12)) = O
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if bi == q {
		goto q
	}
	y = d
r:
	P = i(j(y) + j(i(4)<<(uint(aq)%32)))
	Q = *I(p.Add(a, v(u(l1))+20))
	if u(P) <= u(Q) {
		goto s
	}
	bj = 1
	*B(p.Add(a, v(u(l1))+28)) = b(bj)
	z = y
	ay = 0
t:
	*I(p.Add(a, v(u(l0))+92)) = ay
	R = z + K
	if u(R) <= u(Q) {
		goto u
	}
	bk = 1
	*B(p.Add(a, v(u(l1))+28)) = b(bk)
	az = 0
	A = z
v:
	*I(p.Add(a, v(u(l0))+100)) = az
	aA = 0
	if o != 0 {
		goto w
	}
	aB = aA
x:
	T = A + aB
	if u(T) <= u(Q) {
		goto y
	}
	bl = 1
	*B(p.Add(a, v(u(l1))+28)) = b(bl)
	e = A
	V = aA
e:
	*I(p.Add(a, v(u(l0))+96)) = V
	bm = i(*B(p.Add(a, v(u(l1))+28)))
	if bm != 0 {
		a3 = -64
		goto z
	}
	if l4 != 0 {
		W = e
		goto f
	}
	C = *I(p.Add(a, v(u(l1))+16))
	if u(e) <= u(C) {
		s = e
		aD = C
		goto A
	}
	aC = e - C
	if aC == 0 {
		goto B
	}
	base.MemoryFill(m, C, i(0), aC)
B:
	bn = *I(p.Add(a, v(u(l1))+12))
	bo = *I(p.Add(a, v(u(l1))+16))
	s = bn
	aD = bo
A:
	if u(s) <= u(aD) {
		W = s
		goto f
	}
	*I(p.Add(a, v(u(l1))+16)) = s
	W = s
f:
	if l3 != 1 {
		goto g
	}
	bp = *I(p.Add(a, v(u(l2))+24))
	if u(bp+-6) < 4294967293 {
		goto g
	}
	X = i(1) << (uint(aq) % 32)
	D = i(j(X)+j(i(63))) & -64
	Y = *I(p.Add(a, v(u(l1))+36))
	if l6 == 0 {
		goto C
	}
	if Y != 0 {
		aH = W
		goto D
	}
	Z = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+16)) = Z
	aE = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+24)) = aE & -64
	aF = 0
	aG = (aF - Z) & 63
	t = Z + aG
	if u(aE) < u(t) {
		E = aF
		goto a
	}
	*I(p.Add(a, v(u(l1))+12)) = t
	*I(p.Add(a, v(u(l1))+8)) = t
	if aG == 0 {
		goto E
	}
	*I(p.Add(a, v(u(l1))+16)) = t
E:
	*I(p.Add(a, v(u(l1))+36)) = 1
	aH = t
D:
	bq = *I(p.Add(a, v(u(l1))+20))
	c = bq - D
	if u(aH) <= u(c) {
		goto F
	}
	br = 1
	*B(p.Add(a, v(u(l1))+28)) = b(br)
	E = 0
a:
	*I(p.Add(a, v(u(l0))+40)) = E
	aj = *J(p.Add(a, v(u(l0))+80))
	a4 = 15
	a5 = 40
	H = -6939452855193903323
	a6 = (base.I64_rotl(aj, a4) ^ base.I64_rotl(aj, a5) ^ aj) * H
	a7 = 35
	a8 = (j(v(a6)>>(uint(a7)%64)) + 8 ^ a6) * H
	ak = j(*U(p.Add(a, v(u(l0))+88)))
	a9 = (ak<<(uint(a4)%64) ^ base.I64_rotl(ak, a5) ^ ak) * H
	ba = (j(v(a9)>>(uint(a7)%64)) + 4 ^ a9) * H
	*J(p.Add(a, v(u(l0))+80)) = a8 ^ j(v(a8^ba)>>28) ^ ba
G:
	bw = *I(p.Add(a, v(u(l2))+8))
	aM = *I(p.Add(a, v(u(l2))+12))
	aN = 4
	if u(aN) < u(aM) {
		goto H
	}
	ad = aN
I:
	aO = 6
	if u(ad) < u(aO) {
		goto J
	}
	aP = aO
K:
	*I(p.Add(a, v(u(l0))+36)) = bw - aP
g:
	if l6 == 0 {
		goto h
	}
	bx = *I(p.Add(a, v(u(l2))+24))
	if u(bx) < 7 {
		goto h
	}
	aQ = *I(p.Add(a, v(u(l1))+36))
	if 1 < u(aQ) {
		goto L
	}
	if aQ != 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+16)) = F
	aR = *I(p.Add(a, v(u(l1))+4))
	aS = aR & -64
	*I(p.Add(a, v(u(l1))+24)) = aS
	aT = 0
	aU = (aT - F) & 63
	G = F + aU
	if u(aR) < u(G) {
		goto M
	}
	*I(p.Add(a, v(u(l1))+12)) = G
	*I(p.Add(a, v(u(l1))+8)) = G
	if aU == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l1))+16)) = G
i:
	*I(p.Add(a, v(u(l1))+36)) = 2
L:
	aV = *I(p.Add(a, v(u(l1))+20))
	f = aV + -1024
	g = *I(p.Add(a, v(u(l1))+12))
	if u(g) <= u(f) {
		goto N
	}
	by = 1
	*B(p.Add(a, v(u(l1))+28)) = b(by)
	aW = 0
	ae = aV
O:
	*I(p.Add(a, v(u(l0))+112)) = aW
	h = ae + -192
	if u(g) <= u(h) {
		goto P
	}
	bA = 1
	*B(p.Add(a, v(u(l1))+28)) = b(bA)
	af = ae
	aX = 0
Q:
	*I(p.Add(a, v(u(l0))+116)) = aX
	k = af + -256
	if u(g) <= u(k) {
		goto R
	}
	bC = 1
	*B(p.Add(a, v(u(l1))+28)) = b(bC)
	ag = af
	aY = 0
S:
	*I(p.Add(a, v(u(l0))+120)) = aY
	l = ag + -128
	if u(g) <= u(l) {
		goto T
	}
	bE = 1
	*B(p.Add(a, v(u(l1))+28)) = b(bE)
	ah = ag
	aZ = 0
U:
	*I(p.Add(a, v(u(l0))+124)) = aZ
	n = ah + -32832
	if u(g) <= u(n) {
		goto V
	}
	bG = 1
	*B(p.Add(a, v(u(l1))+28)) = b(bG)
	a0 = ah
	a1 = 0
W:
	*I(p.Add(a, v(u(l0))+128)) = a1
	x = a0 + -114816
	if u(g) <= u(x) {
		goto X
	}
	bI = 1
	*B(p.Add(a, v(u(l1))+28)) = b(bI)
	ai = 0
j:
	*I(p.Add(a, v(u(l0))+132)) = ai
h:
	bM = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(l0))+184)) = bM
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 4))) = bK
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = bO
	bL = i(*B(p.Add(a, v(u(l1))+28)))
	if bL != 0 {
		goto Y
	}
	a2 = 0
Z:
	a3 = a2
z:
	return a3
m:
	ap = an
	goto n
o:
	N = 1555618
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = N
	*I(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 0
	ar = 1555620
	*I(p.Add(a, u(l0))) = ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = as
	d = as
	at = N
	au = ar
	goto p
u:
	*I(p.Add(a, v(u(l1))+12)) = R
	az = z
	A = R
	goto v
aa:
	S = 0
	*I(p.Add(a, v(u(l0))+100)) = S
	*I(p.Add(a, v(u(l0))+92)) = S
	*I(p.Add(a, v(u(l1))+24)) = aw
	*I(p.Add(a, v(u(l1))+16)) = d
	e = d
	V = S
	goto e
q:
	*I(p.Add(a, v(u(l1))+16)) = d
	av = *I(p.Add(a, v(u(l1))+4))
	aw = av & -64
	*I(p.Add(a, v(u(l1))+24)) = aw
	ax = (0 - d) & 63
	r = d + ax
	if u(av) < u(r) {
		goto aa
	}
	*I(p.Add(a, v(u(l1))+12)) = r
	*I(p.Add(a, v(u(l1))+8)) = r
	if ax == 0 {
		goto ab
	}
	*I(p.Add(a, v(u(l1))+16)) = r
ab:
	*I(p.Add(a, v(u(l1))+36)) = 1
	y = r
	goto r
s:
	*I(p.Add(a, v(u(l1))+12)) = P
	z = P
	ay = y
	goto t
y:
	*I(p.Add(a, v(u(l1))+12)) = T
	e = T
	V = A
	goto e
w:
	aB = i(4) << (uint(o) % 32)
	goto x
C:
	if 1 < u(Y) {
		goto ac
	}
	if Y != 0 {
		goto k
	}
	ab = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+16)) = ab
	bt = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+24)) = bt & -64
	aK = 0
	aL = (aK - ab) & 63
	ac = ab + aL
	*I(p.Add(a, v(u(l1))+12)) = ac
	*I(p.Add(a, v(u(l1))+8)) = ac
	if aL == aK {
		goto k
	}
	*I(p.Add(a, v(u(l1))+16)) = ac
k:
	*I(p.Add(a, v(u(l1))+36)) = 2
ac:
	bu = *I(p.Add(a, v(u(l1))+20))
	w = bu - D
	bv = *I(p.Add(a, v(u(l1))+16))
	if u(bv) <= u(w) {
		goto ad
	}
	*I(p.Add(a, v(u(l1))+16)) = w
ad:
	*I(p.Add(a, v(u(l0))+40)) = w
	*I(p.Add(a, v(u(l1))+20)) = w
	if X == 0 {
		goto ae
	}
	base.MemoryFill(m, w, i(0), X)
ae:
	*J(p.Add(a, v(u(l0))+80)) = 0
	goto G
F:
	bs = *I(p.Add(a, v(u(l1))+16))
	if u(bs) <= u(c) {
		goto af
	}
	*I(p.Add(a, v(u(l1))+16)) = c
af:
	*I(p.Add(a, v(u(l1))+20)) = c
	aI = *I(p.Add(a, v(u(l1))+24))
	if u(aI) <= u(c) {
		E = c
		goto a
	}
	aJ = aI - c
	if u(aJ) < u(D) {
		goto ag
	}
	aa = D
ah:
	if aa == 0 {
		goto ai
	}
	base.MemoryFill(m, c, i(0), aa)
ai:
	*I(p.Add(a, v(u(l1))+24)) = c
	E = c
	goto a
ag:
	aa = aJ
	goto ah
H:
	ad = aM
	goto I
J:
	aP = ad
	goto K
M:
	*I(p.Add(a, v(u(l0))+128)) = 0
	bb = 0
	*J(p.Add(a, v(u(l0))+120)) = bb
	*J(p.Add(a, v(u(l0))+112)) = bb
	*I(p.Add(a, v(u(l1))+24)) = aS
	*I(p.Add(a, v(u(l1))+16)) = F
	ai = aT
	goto j
N:
	bz = *I(p.Add(a, v(u(l1))+16))
	if u(bz) <= u(f) {
		goto aj
	}
	*I(p.Add(a, v(u(l1))+16)) = f
aj:
	*I(p.Add(a, v(u(l1))+20)) = f
	aW = f
	ae = f
	goto O
P:
	bB = *I(p.Add(a, v(u(l1))+16))
	if u(bB) <= u(h) {
		goto ak
	}
	*I(p.Add(a, v(u(l1))+16)) = h
ak:
	*I(p.Add(a, v(u(l1))+20)) = h
	af = h
	aX = h
	goto Q
R:
	bD = *I(p.Add(a, v(u(l1))+16))
	if u(bD) <= u(k) {
		goto al
	}
	*I(p.Add(a, v(u(l1))+16)) = k
al:
	*I(p.Add(a, v(u(l1))+20)) = k
	ag = k
	aY = k
	goto S
T:
	bF = *I(p.Add(a, v(u(l1))+16))
	if u(bF) <= u(l) {
		goto am
	}
	*I(p.Add(a, v(u(l1))+16)) = l
am:
	*I(p.Add(a, v(u(l1))+20)) = l
	ah = l
	aZ = l
	goto U
V:
	bH = *I(p.Add(a, v(u(l1))+16))
	if u(bH) <= u(n) {
		goto an
	}
	*I(p.Add(a, v(u(l1))+16)) = n
an:
	*I(p.Add(a, v(u(l1))+20)) = n
	a0 = n
	a1 = n
	goto W
X:
	bJ = *I(p.Add(a, v(u(l1))+16))
	if u(bJ) <= u(x) {
		goto ao
	}
	*I(p.Add(a, v(u(l1))+16)) = x
ao:
	*I(p.Add(a, v(u(l1))+20)) = x
	ai = x
	goto j
Y:
	a2 = -64
	goto Z
}
func Fn65867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, g, d, c, cy, aS, ap, aT, cz, h, cA, cB, aU, aV, cC, aW i
	var aX, aY, aZ, aq, V, W, cD, X, A, Y, a0, a1, a2, a3, ar, a4 i
	var a5, a6, as, a7, a8, cE, cF, at, au, k, a9, ba, bb, bc, bd, be i
	var av, cG, Z, bf, bg, aa, aw, ax, cH, cI, C, bh, bi, bj, ay, bk i
	var bl, bm, az, bn, bo, bp, cJ, D, bq, br, ab, bs, cK, bt, ac, ad i
	var aA, bu, cL, bv, bw, aB, bx, by, E, ae, bz, bA, bB, af, F, G i
	var K, bC, bD, aC, bE, bF, bG, bH, bI, aD, l, aE, aF, cM, cN, bJ i
	var bK, ag, bL, aG, bM, bN, bO, n, L, cO, cP, bP, o, aH, cQ, cR i
	var bQ, q, ah, bR, r, bS, aI, bT, cS, aJ, bU, cT, bV, bW, aK, bX i
	var N, aL, bY, bZ, b0, ai, aM, aj, e, cU, b1, aN, ak, b2, aO, cV i
	var O, b3, al, b4, b5, b6, s, b7, b8, b9, ca, cb, P, t, cW, cX i
	var cc, aP, w, cY, cZ, cd, f, am, ce, cf, cg, ch, ci, x, cj, ck i
	var cl, cm, cn, Q, y, c0, c1, co, aQ, z, c2, c3, cp, aR, cq, an i
	var ao, cr, R, cs i
	var c4, ct, cu, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, S, cv j
	var T, cw j
	cx = m.G0
	g = cx - 256
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aS = i(1) << (uint(cy) % 32)
	ap = *I(p.Add(a, v(u(l0))+16))
	if u(aS) < u(c-ap) {
		goto o
	}
	aT = ap
p:
	cz = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+180))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ct = c4 * -3523014627271114752
	cB = *I(p.Add(a, v(u(h))+36))
	aU = base.I32_wrap_i64(j(v(ct) >> (uint(base.I64_extend_i32_u(56-cB)) % 64)))
	aV = i(u(aU)>>3) & 536870880
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	aW = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aY = 5
	if u(aX) < u(aY) {
		goto q
	}
	aZ = aY
r:
	cu = *J(p.Add(a, v(u(l0))+80))
	aq = *I(p.Add(a, v(u(l0))+36))
	V = *I(p.Add(a, v(u(l0))+40))
	W = *I(p.Add(a, v(u(l0))+92))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if cD != 0 {
		goto s
	}
	X = l0 + 44
	A = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-A) {
		goto t
	}
	aa = A
	aw = V
	ax = W
c:
	if u(c) <= u(aa) {
		goto u
	}
	cH = *I(p.Add(a, v(u(l0))+4))
	cI = *I(p.Add(a, v(u(l0))+36))
	C = aa
v:
	bh = X + C&7<<2
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	db = *J(p.Add(a, base.MemoryEA(m, v(u(cH+8+C)), 0, 8)))
	dc = *J(p.Add(a, v(u(l0))+80))
	dd = j(v(db*-3523014627271114752^dc) >> (uint(base.I64_extend_i32_u(56-cI)) % 64))
	*U(p.Add(a, u(bh))) = u(dd)
	bj = i(u(bi)>>3) & 536870880
	ay = aw + bj
	bk = 31
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if bl&bk == 1 {
		goto w
	}
	bm = 0
x:
	az = bm + (bl+-1)&31
	*B(p.Add(a, u(ay))) = b(az)
	*B(p.Add(a, base.MemoryEA(m, v(u(ay+az)), 0, 1))) = b(bi)
	bn = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ax+bj<<(uint(bn)%32)+az<<(uint(bn)%32))), 0, 4))) = C
	bo = C + 1
	if u(bo) < u(c) {
		C = bo
		goto v
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = c
	bp = X + c&7<<2
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	de = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	df = j(v(de*-3523014627271114752^cu) >> (uint(base.I64_extend_i32_u(56-aq)) % 64))
	*U(p.Add(a, u(bp))) = u(df)
	D = cJ
y:
	if cz != 0 {
		goto z
	}
	bq = aT
A:
	br = cA + aV
	ab = d + aW
	bs = i(1) << (uint(aZ) % 32)
	cK = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cK + D
	bt = i(u(D)>>3) & 536870880
	ac = V + bt
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aA = 36
	bu = 0
B:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aA+-8)), 0, 4)))
	bv = cL ^ D&255*16843009
	bw = -2139062144
	aB = bu<<4 | i(u((bv|bw+-16843009|bv)&bw*2113665)>>28)
	bx = aA + -4
	if 7 < u(bx) {
		aA = bx
		bu = aB
		goto B
	}
	by = W + bt<<2
	if aB != -1 {
		goto C
	}
	G = 0
	K = bs
b:
	bC = 31
	if ad&bC == 1 {
		goto D
	}
	bD = 0
E:
	aC = bD + (ad+-1)&31
	*B(p.Add(a, u(ac))) = b(aC)
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+aC)), 0, 1))) = b(D)
	bE = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bE + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(by+aC<<2)), 0, 4))) = bE
	if G != 0 {
		goto F
	}
	r = 3
d:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 1))))
	aI = *I(p.Add(a, u(h)))
	bT = *I(p.Add(a, v(u(h))+4))
	cS = *I(p.Add(a, v(u(h))+12))
	aJ = 36
	bU = 0
G:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(br+aJ+-8)), 0, 4)))
	bV = cT ^ aU&255*16843009
	bW = -2139062144
	aK = bU<<4 | i(u((bV|bW+-16843009|bV)&bW*2113665)>>28)
	bX = aJ + -4
	if 7 < u(bX) {
		aJ = bX
		bU = aK
		goto G
	}
	if aK == -1 {
		R = r
		goto a
	}
	if K == 0 {
		R = r
		goto a
	}
	N = 0
	T = base.I64_extend_i32_u(base.I32_rotr(aK^-1, bS))
	aL = K
H:
	if T == 0 {
		goto I
	}
	bY = base.I32_ctz(base.I32_wrap_i64(T))
J:
	bZ = (bY + bS) & 31
	if bZ == 0 {
		ai = N
		aM = aL
		goto K
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(cC+aV<<2+bZ<<2)), 0, 4)))
	if u(b0) < u(cS) {
		aj = N
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N<<2)), 0, 4))) = b0
	ai = N + 1
	aM = aL + -1
K:
	cw = (T + -1) & T
	if cw == 0 {
		aj = ai
		goto e
	}
	if aM != 0 {
		N = ai
		T = cw
		aL = aM
		goto H
	}
	aj = ai
e:
	if aj == 0 {
		R = r
		goto a
	}
	e = l1 + 4
	cU = *I(p.Add(a, u(l1)))
	b1 = aj
	aN = g
	ak = r
L:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = bT + b2
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if cV != cU {
		ao = ak
		goto f
	}
	O = aO + 4
	b3 = e + (aI - O)
	if u(b3) < u(l2) {
		goto M
	}
	al = l2
N:
	b4 = al + -3
	if u(b4) <= u(e) {
		P = O
		t = e
		goto g
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b5 != b6 {
		goto O
	}
	cs = 8
	s = 0
P:
	b7 = l1 + cs + s
	if u(b4) <= u(b7) {
		goto Q
	}
	b8 = s + 4
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aO+cs+s)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if b9 == ca {
		s = b8
		goto P
	}
	f = i(u(base.I32_ctz(ca^b9))>>3) + b8
h:
	if O+f != aI {
		cq = f
		goto R
	}
	am = e + f
	ce = l2 + -3
	if u(am) < u(ce) {
		goto S
	}
	Q = ab
	y = am
T:
	if u(l2+-1) <= u(y) {
		aQ = Q
		z = y
		goto i
	}
	c0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	c1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if c0 != c1 {
		aQ = Q
		z = y
		goto i
	}
	co = 2
	aQ = Q + co
	z = y + co
i:
	if u(l2) <= u(z) {
		cp = z
		goto U
	}
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cp = z + base.B2i32(c2 == c3)
U:
	aR = cp - am
j:
	cq = aR + f
R:
	an = cq + 4
	if u(an) <= u(ak) {
		ao = ak
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + aI + 3 - (aW + bT + b2)
	if l1+an == l2 {
		R = an
		goto a
	}
	ao = an
f:
	cr = b1 + -1
	if cr != 0 {
		b1 = cr
		aN = aN + 4
		ak = ao
		goto L
	}
	R = ao
a:
	m.G0 = g + 256
	return R
o:
	aT = c - aS
	goto p
q:
	aZ = aX
	goto r
s:
	*I(p.Add(a, v(u(l0))+28)) = c
	D = base.I32_wrap_i64(j(v(ct^cu) >> (uint(base.I64_extend_i32_u(56-aq)) % 64)))
	goto y
t:
	if 4294967199 < u(A) {
		at = V
		au = W
		goto V
	}
	Y = 0
W:
	a0 = A + Y
	a1 = X + a0&7<<2
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+A+Y)), 0, 8)))
	c6 = *J(p.Add(a, v(u(l0))+80))
	c7 = j(v(c5*-3523014627271114752^c6) >> (uint(base.I64_extend_i32_u(56-aq)) % 64))
	*U(p.Add(a, u(a1))) = u(c7)
	a3 = i(u(a2)>>3) & 536870880
	ar = V + a3
	a4 = 31
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if a5&a4 == 1 {
		goto X
	}
	a6 = 0
Y:
	as = a6 + (a5+-1)&31
	*B(p.Add(a, u(ar))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+as)), 0, 1))) = b(a2)
	a7 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(W+a3<<(uint(a7)%32)+as<<(uint(a7)%32))), 0, 4))) = a0
	a8 = Y + 1
	if a8 != 96 {
		Y = a8
		goto W
	}
	cE = *I(p.Add(a, v(u(l0))+40))
	cF = *I(p.Add(a, v(u(l0))+92))
	at = cE
	au = cF
V:
	k = c + -32
	a9 = 1
	ba = l1 + a9
	bb = d + k
	bc = ba - bb + a9
	bd = 8
	if u(bc) < u(bd) {
		goto Z
	}
	be = bd
aa:
	if u(ba) < u(bb) {
		goto ab
	}
	av = be
ac:
	if u(k+av) <= u(k) {
		aa = k
		aw = at
		ax = au
		goto c
	}
	cG = *I(p.Add(a, v(u(l0))+36))
	c8 = *J(p.Add(a, v(u(l0))+80))
	Z = k
	bf = av
ad:
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8)))
	da = j(v(c9*-3523014627271114752^c8) >> (uint(base.I64_extend_i32_u(56-cG)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(X+Z&7<<2)), 0, 4))) = u(da)
	bg = bf + -1
	if bg != 0 {
		Z = Z + 1
		bf = bg
		goto ad
	}
	aa = k
	aw = at
	ax = au
	goto c
X:
	a6 = a4
	goto Y
Z:
	be = bc
	goto aa
ab:
	av = 0
	goto ac
w:
	bm = bk
	goto x
z:
	bq = ap
	goto A
C:
	S = base.I64_extend_i32_u(base.I32_rotr(aB^-1, ad))
	E = 0
	ae = bs
ae:
	if S == 0 {
		goto af
	}
	bz = base.I32_ctz(base.I32_wrap_i64(S))
ag:
	bA = (bz + ad) & 31
	if bA == 0 {
		af = E
		F = ae
		goto ah
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(by+bA<<2)), 0, 4)))
	if u(bB) < u(bq) {
		G = E
		K = ae
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+E<<2)), 0, 4))) = bB
	af = E + 1
	F = ae + -1
ah:
	cv = (S + -1) & S
	if cv == 0 {
		G = af
		K = F
		goto b
	}
	if F != 0 {
		S = cv
		E = af
		ae = F
		goto ae
	}
	G = af
	K = F
	goto b
af:
	bz = 0
	goto ag
D:
	bD = bC
	goto E
F:
	bF = -3
	bG = 4
	bH = 3
	bI = l2 + bF
	aD = 0
	l = bH
ai:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g+aD<<2)), 0, 4)))
	aF = d + aE
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(aF+l+-3)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bF+l)), 0, 4)))
	if cM != cN {
		ah = l
		goto k
	}
	if u(l1) < u(bI) {
		goto aj
	}
	n = l1
	L = aF
ak:
	if u(l2+-1) <= u(n) {
		o = n
		aH = L
		goto l
	}
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	cP = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if cO != cP {
		o = n
		aH = L
		goto l
	}
	bP = 2
	o = n + bP
	aH = L + bP
l:
	if u(l2) <= u(o) {
		bQ = o
		goto al
	}
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bQ = o + base.B2i32(cQ == cR)
al:
	q = bQ - l1
m:
	if u(q) <= u(l) {
		ah = l
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bH - aE
	if l1+q == l2 {
		r = q
		goto d
	}
	ah = q
k:
	bR = aD + 1
	if bR != G {
		aD = bR
		l = ah
		goto ai
	}
	r = ah
	goto d
aj:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bK = *I(p.Add(a, u(l1)))
	if bJ != bK {
		goto am
	}
	ag = 0
an:
	bL = d + bG + aE + ag
	aG = l1 + bG + ag
	if u(bI) <= u(aG) {
		n = aG
		L = bL
		goto ak
	}
	bM = ag + 4
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if bN == bO {
		ag = bM
		goto an
	}
	q = i(u(base.I32_ctz(bO^bN))>>3) + bM
	goto m
am:
	q = i(u(base.I32_ctz(bK^bJ)) >> 3)
	goto m
I:
	bY = 0
	goto J
O:
	f = i(u(base.I32_ctz(b6^b5)) >> 3)
	goto h
g:
	if u(al+-1) <= u(t) {
		aP = P
		w = t
		goto n
	}
	cW = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	cX = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if cW != cX {
		aP = P
		w = t
		goto n
	}
	cc = 2
	aP = P + cc
	w = t + cc
n:
	if u(al) <= u(w) {
		cd = w
		goto ao
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cd = w + base.B2i32(cY == cZ)
ao:
	f = cd - e
	goto h
M:
	al = b3
	goto N
Q:
	cb = 4
	P = O + s + cb
	t = e + s + cb
	goto g
ap:
	aR = i(u(base.I32_ctz(cg^cf)) >> 3)
	goto j
S:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if cf != cg {
		goto ap
	}
	ch = 4
	ci = e + f
	x = 0
aq:
	cj = ci + ch + x
	if u(ce) <= u(cj) {
		goto ar
	}
	ck = x + 4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ch+x)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	if cl == cm {
		x = ck
		goto aq
	}
	aR = i(u(base.I32_ctz(cm^cl))>>3) + ck
	goto j
ar:
	cn = 4
	Q = ab + x + cn
	y = ci + x + cn
	goto T
}
func Fn65870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, g, d, c, cy, aS, ap, aT, cz, h, cA, cB, aU, aV, cC, aW i
	var aX, aY, aZ, aq, V, W, cD, X, A, Y, a0, a1, a2, a3, ar, a4 i
	var a5, a6, as, a7, a8, cE, cF, at, au, k, a9, ba, bb, bc, bd, be i
	var av, cG, Z, bf, bg, aa, aw, ax, cH, cI, C, bh, bi, bj, ay, bk i
	var bl, bm, az, bn, bo, bp, cJ, D, bq, br, ab, bs, cK, bt, ac, ad i
	var aA, bu, cL, bv, bw, aB, bx, by, E, ae, bz, bA, bB, af, F, G i
	var K, bC, bD, aC, bE, bF, bG, bH, bI, aD, l, aE, aF, cM, cN, bJ i
	var bK, ag, bL, aG, bM, bN, bO, n, L, cO, cP, bP, o, aH, cQ, cR i
	var bQ, q, ah, bR, r, bS, aI, bT, cS, aJ, bU, cT, bV, bW, aK, bX i
	var N, aL, bY, bZ, b0, ai, aM, aj, e, cU, b1, aN, ak, b2, aO, cV i
	var O, b3, al, b4, b5, b6, s, b7, b8, b9, ca, cb, P, t, cW, cX i
	var cc, aP, w, cY, cZ, cd, f, am, ce, cf, cg, ch, ci, x, cj, ck i
	var cl, cm, cn, Q, y, c0, c1, co, aQ, z, c2, c3, cp, aR, cq, an i
	var ao, cr, R, cs i
	var c4, ct, cu, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, S, cv j
	var T, cw j
	cx = m.G0
	g = cx - 256
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aS = i(1) << (uint(cy) % 32)
	ap = *I(p.Add(a, v(u(l0))+16))
	if u(aS) < u(c-ap) {
		goto o
	}
	aT = ap
p:
	cz = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+180))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ct = c4 * -3523014627193847808
	cB = *I(p.Add(a, v(u(h))+36))
	aU = base.I32_wrap_i64(j(v(ct) >> (uint(base.I64_extend_i32_u(56-cB)) % 64)))
	aV = i(u(aU)>>3) & 536870880
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	aW = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aY = 5
	if u(aX) < u(aY) {
		goto q
	}
	aZ = aY
r:
	cu = *J(p.Add(a, v(u(l0))+80))
	aq = *I(p.Add(a, v(u(l0))+36))
	V = *I(p.Add(a, v(u(l0))+40))
	W = *I(p.Add(a, v(u(l0))+92))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if cD != 0 {
		goto s
	}
	X = l0 + 44
	A = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-A) {
		goto t
	}
	aa = A
	aw = V
	ax = W
c:
	if u(c) <= u(aa) {
		goto u
	}
	cH = *I(p.Add(a, v(u(l0))+4))
	cI = *I(p.Add(a, v(u(l0))+36))
	C = aa
v:
	bh = X + C&7<<2
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	db = *J(p.Add(a, base.MemoryEA(m, v(u(cH+8+C)), 0, 8)))
	dc = *J(p.Add(a, v(u(l0))+80))
	dd = j(v(db*-3523014627193847808^dc) >> (uint(base.I64_extend_i32_u(56-cI)) % 64))
	*U(p.Add(a, u(bh))) = u(dd)
	bj = i(u(bi)>>3) & 536870880
	ay = aw + bj
	bk = 31
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if bl&bk == 1 {
		goto w
	}
	bm = 0
x:
	az = bm + (bl+-1)&31
	*B(p.Add(a, u(ay))) = b(az)
	*B(p.Add(a, base.MemoryEA(m, v(u(ay+az)), 0, 1))) = b(bi)
	bn = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ax+bj<<(uint(bn)%32)+az<<(uint(bn)%32))), 0, 4))) = C
	bo = C + 1
	if u(bo) < u(c) {
		C = bo
		goto v
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = c
	bp = X + c&7<<2
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	de = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	df = j(v(de*-3523014627193847808^cu) >> (uint(base.I64_extend_i32_u(56-aq)) % 64))
	*U(p.Add(a, u(bp))) = u(df)
	D = cJ
y:
	if cz != 0 {
		goto z
	}
	bq = aT
A:
	br = cA + aV
	ab = d + aW
	bs = i(1) << (uint(aZ) % 32)
	cK = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cK + D
	bt = i(u(D)>>3) & 536870880
	ac = V + bt
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aA = 36
	bu = 0
B:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aA+-8)), 0, 4)))
	bv = cL ^ D&255*16843009
	bw = -2139062144
	aB = bu<<4 | i(u((bv|bw+-16843009|bv)&bw*2113665)>>28)
	bx = aA + -4
	if 7 < u(bx) {
		aA = bx
		bu = aB
		goto B
	}
	by = W + bt<<2
	if aB != -1 {
		goto C
	}
	G = 0
	K = bs
b:
	bC = 31
	if ad&bC == 1 {
		goto D
	}
	bD = 0
E:
	aC = bD + (ad+-1)&31
	*B(p.Add(a, u(ac))) = b(aC)
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+aC)), 0, 1))) = b(D)
	bE = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bE + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(by+aC<<2)), 0, 4))) = bE
	if G != 0 {
		goto F
	}
	r = 3
d:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 1))))
	aI = *I(p.Add(a, u(h)))
	bT = *I(p.Add(a, v(u(h))+4))
	cS = *I(p.Add(a, v(u(h))+12))
	aJ = 36
	bU = 0
G:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(br+aJ+-8)), 0, 4)))
	bV = cT ^ aU&255*16843009
	bW = -2139062144
	aK = bU<<4 | i(u((bV|bW+-16843009|bV)&bW*2113665)>>28)
	bX = aJ + -4
	if 7 < u(bX) {
		aJ = bX
		bU = aK
		goto G
	}
	if aK == -1 {
		R = r
		goto a
	}
	if K == 0 {
		R = r
		goto a
	}
	N = 0
	T = base.I64_extend_i32_u(base.I32_rotr(aK^-1, bS))
	aL = K
H:
	if T == 0 {
		goto I
	}
	bY = base.I32_ctz(base.I32_wrap_i64(T))
J:
	bZ = (bY + bS) & 31
	if bZ == 0 {
		ai = N
		aM = aL
		goto K
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(cC+aV<<2+bZ<<2)), 0, 4)))
	if u(b0) < u(cS) {
		aj = N
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N<<2)), 0, 4))) = b0
	ai = N + 1
	aM = aL + -1
K:
	cw = (T + -1) & T
	if cw == 0 {
		aj = ai
		goto e
	}
	if aM != 0 {
		N = ai
		T = cw
		aL = aM
		goto H
	}
	aj = ai
e:
	if aj == 0 {
		R = r
		goto a
	}
	e = l1 + 4
	cU = *I(p.Add(a, u(l1)))
	b1 = aj
	aN = g
	ak = r
L:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = bT + b2
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if cV != cU {
		ao = ak
		goto f
	}
	O = aO + 4
	b3 = e + (aI - O)
	if u(b3) < u(l2) {
		goto M
	}
	al = l2
N:
	b4 = al + -3
	if u(b4) <= u(e) {
		P = O
		t = e
		goto g
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b5 != b6 {
		goto O
	}
	cs = 8
	s = 0
P:
	b7 = l1 + cs + s
	if u(b4) <= u(b7) {
		goto Q
	}
	b8 = s + 4
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aO+cs+s)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if b9 == ca {
		s = b8
		goto P
	}
	f = i(u(base.I32_ctz(ca^b9))>>3) + b8
h:
	if O+f != aI {
		cq = f
		goto R
	}
	am = e + f
	ce = l2 + -3
	if u(am) < u(ce) {
		goto S
	}
	Q = ab
	y = am
T:
	if u(l2+-1) <= u(y) {
		aQ = Q
		z = y
		goto i
	}
	c0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	c1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if c0 != c1 {
		aQ = Q
		z = y
		goto i
	}
	co = 2
	aQ = Q + co
	z = y + co
i:
	if u(l2) <= u(z) {
		cp = z
		goto U
	}
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cp = z + base.B2i32(c2 == c3)
U:
	aR = cp - am
j:
	cq = aR + f
R:
	an = cq + 4
	if u(an) <= u(ak) {
		ao = ak
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + aI + 3 - (aW + bT + b2)
	if l1+an == l2 {
		R = an
		goto a
	}
	ao = an
f:
	cr = b1 + -1
	if cr != 0 {
		b1 = cr
		aN = aN + 4
		ak = ao
		goto L
	}
	R = ao
a:
	m.G0 = g + 256
	return R
o:
	aT = c - aS
	goto p
q:
	aZ = aX
	goto r
s:
	*I(p.Add(a, v(u(l0))+28)) = c
	D = base.I32_wrap_i64(j(v(ct^cu) >> (uint(base.I64_extend_i32_u(56-aq)) % 64)))
	goto y
t:
	if 4294967199 < u(A) {
		at = V
		au = W
		goto V
	}
	Y = 0
W:
	a0 = A + Y
	a1 = X + a0&7<<2
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+A+Y)), 0, 8)))
	c6 = *J(p.Add(a, v(u(l0))+80))
	c7 = j(v(c5*-3523014627193847808^c6) >> (uint(base.I64_extend_i32_u(56-aq)) % 64))
	*U(p.Add(a, u(a1))) = u(c7)
	a3 = i(u(a2)>>3) & 536870880
	ar = V + a3
	a4 = 31
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if a5&a4 == 1 {
		goto X
	}
	a6 = 0
Y:
	as = a6 + (a5+-1)&31
	*B(p.Add(a, u(ar))) = b(as)
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+as)), 0, 1))) = b(a2)
	a7 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(W+a3<<(uint(a7)%32)+as<<(uint(a7)%32))), 0, 4))) = a0
	a8 = Y + 1
	if a8 != 96 {
		Y = a8
		goto W
	}
	cE = *I(p.Add(a, v(u(l0))+40))
	cF = *I(p.Add(a, v(u(l0))+92))
	at = cE
	au = cF
V:
	k = c + -32
	a9 = 1
	ba = l1 + a9
	bb = d + k
	bc = ba - bb + a9
	bd = 8
	if u(bc) < u(bd) {
		goto Z
	}
	be = bd
aa:
	if u(ba) < u(bb) {
		goto ab
	}
	av = be
ac:
	if u(k+av) <= u(k) {
		aa = k
		aw = at
		ax = au
		goto c
	}
	cG = *I(p.Add(a, v(u(l0))+36))
	c8 = *J(p.Add(a, v(u(l0))+80))
	Z = k
	bf = av
ad:
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8)))
	da = j(v(c9*-3523014627193847808^c8) >> (uint(base.I64_extend_i32_u(56-cG)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(X+Z&7<<2)), 0, 4))) = u(da)
	bg = bf + -1
	if bg != 0 {
		Z = Z + 1
		bf = bg
		goto ad
	}
	aa = k
	aw = at
	ax = au
	goto c
X:
	a6 = a4
	goto Y
Z:
	be = bc
	goto aa
ab:
	av = 0
	goto ac
w:
	bm = bk
	goto x
z:
	bq = ap
	goto A
C:
	S = base.I64_extend_i32_u(base.I32_rotr(aB^-1, ad))
	E = 0
	ae = bs
ae:
	if S == 0 {
		goto af
	}
	bz = base.I32_ctz(base.I32_wrap_i64(S))
ag:
	bA = (bz + ad) & 31
	if bA == 0 {
		af = E
		F = ae
		goto ah
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(by+bA<<2)), 0, 4)))
	if u(bB) < u(bq) {
		G = E
		K = ae
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+E<<2)), 0, 4))) = bB
	af = E + 1
	F = ae + -1
ah:
	cv = (S + -1) & S
	if cv == 0 {
		G = af
		K = F
		goto b
	}
	if F != 0 {
		S = cv
		E = af
		ae = F
		goto ae
	}
	G = af
	K = F
	goto b
af:
	bz = 0
	goto ag
D:
	bD = bC
	goto E
F:
	bF = -3
	bG = 4
	bH = 3
	bI = l2 + bF
	aD = 0
	l = bH
ai:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g+aD<<2)), 0, 4)))
	aF = d + aE
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(aF+l+-3)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bF+l)), 0, 4)))
	if cM != cN {
		ah = l
		goto k
	}
	if u(l1) < u(bI) {
		goto aj
	}
	n = l1
	L = aF
ak:
	if u(l2+-1) <= u(n) {
		o = n
		aH = L
		goto l
	}
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	cP = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if cO != cP {
		o = n
		aH = L
		goto l
	}
	bP = 2
	o = n + bP
	aH = L + bP
l:
	if u(l2) <= u(o) {
		bQ = o
		goto al
	}
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bQ = o + base.B2i32(cQ == cR)
al:
	q = bQ - l1
m:
	if u(q) <= u(l) {
		ah = l
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bH - aE
	if l1+q == l2 {
		r = q
		goto d
	}
	ah = q
k:
	bR = aD + 1
	if bR != G {
		aD = bR
		l = ah
		goto ai
	}
	r = ah
	goto d
aj:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bK = *I(p.Add(a, u(l1)))
	if bJ != bK {
		goto am
	}
	ag = 0
an:
	bL = d + bG + aE + ag
	aG = l1 + bG + ag
	if u(bI) <= u(aG) {
		n = aG
		L = bL
		goto ak
	}
	bM = ag + 4
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if bN == bO {
		ag = bM
		goto an
	}
	q = i(u(base.I32_ctz(bO^bN))>>3) + bM
	goto m
am:
	q = i(u(base.I32_ctz(bK^bJ)) >> 3)
	goto m
I:
	bY = 0
	goto J
O:
	f = i(u(base.I32_ctz(b6^b5)) >> 3)
	goto h
g:
	if u(al+-1) <= u(t) {
		aP = P
		w = t
		goto n
	}
	cW = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	cX = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if cW != cX {
		aP = P
		w = t
		goto n
	}
	cc = 2
	aP = P + cc
	w = t + cc
n:
	if u(al) <= u(w) {
		cd = w
		goto ao
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cd = w + base.B2i32(cY == cZ)
ao:
	f = cd - e
	goto h
M:
	al = b3
	goto N
Q:
	cb = 4
	P = O + s + cb
	t = e + s + cb
	goto g
ap:
	aR = i(u(base.I32_ctz(cg^cf)) >> 3)
	goto j
S:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if cf != cg {
		goto ap
	}
	ch = 4
	ci = e + f
	x = 0
aq:
	cj = ci + ch + x
	if u(ce) <= u(cj) {
		goto ar
	}
	ck = x + 4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ch+x)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	if cl == cm {
		x = ck
		goto aq
	}
	aR = i(u(base.I32_ctz(cm^cl))>>3) + ck
	goto j
ar:
	cn = 4
	Q = ab + x + cn
	y = ci + x + cn
	goto T
}
