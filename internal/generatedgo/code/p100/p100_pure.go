package p100

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p99"
	"sync/atomic"
	p "unsafe"
)

func Fn982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, bs, b, aD, s, bt, P, Q, bu, bv, bw, aE, bx, by, bz, R i
	var bA, bB, S, aF, T, bC, U, bD, bE, bF, V, bG, aG, aH, aI, bH i
	var bI, bJ, W, bK, bL, bM, aJ, bN, bO, bP, X, bQ, t, n, bR, bS i
	var bT, bU, bV, bW, aK, bX, bY, bZ, b0, Y, b1, aL, b2, b3, b4, Z i
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aa, ci, cj i
	var ck, cl, ab, cm, F, cn, co, cp, ac, cq, cr, ad, cs, aM, ct, cu i
	var cv, ae, cw, cx, cy, af, cz, l, aN, aO, cA, cB, cC, cD, ag, cE i
	var g, w, ah, cF, cG, cH, x, ai, y, cI, aP, aQ, aR, G, o, aj i
	var ak, aS, cJ, al, cK, cL, cM, aT, aU, cN, cO, cP, am, z, an, A i
	var cQ, aV, aW, aX, K, q, ao, ap, aY, cR, aq, cS, cT, cU, aZ, a0 i
	var cV, cW, cX, ar, a1, cY, cZ, L, c0, c1, c2, a2, C, as, D, c3 i
	var a3, a4, a5, N, r, at, au, a6, c4, av, c5, c6, c7, a7, a8, c8 i
	var c9, da, aw, db, dc, dd, de, df, O, dg, dh, ax, di, dj, dk, dl i
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, ay, dx, dy, dz, dA i
	var a9, ba, E, bb, bc, dB, dC, bd, be, bf, bg, az, bh, dD, dE, aA i
	var dF, dG, dH, dI, dJ, bi, bj, dK, dL, bk, dM, dN, dO, dP, dQ, bl i
	var bm, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aB, d1, d2, d3, d4 i
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, h, k i
	var ej, ek, bn, el, c, bo, em, en, d, e, f, eo, ep, eq, er, es i
	var et, eu, ev, ew, ex, ey, ez i
	var bp, bq, br, eA j
	_, _, _, _ = cJ, cR, c4, dl
	aC = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	s = Fn2607(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 0
	P = *I(p.Add(a, v(u(l0))+4))
	Q = b + 20
	if Q != 0 {
		goto u
	}
v:
	if Q != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn2573(m, 523954, 2615, 424829)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aE = 0
	Fn863(m, l0, 80, 786691, aE, aE)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c = aC
b:
	bo = 0
	d = bo
	e = c
	f = bo
c:
	Fn3229(m, f)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *I(p.Add(a, v(u(b))+60))
	Fn3734(m, ep, 523954, 2896)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn2608(m, s)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	es = *I(p.Add(a, v(u(b))+32))
	Fn1363(m, es)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *I(p.Add(a, v(u(b))+36))
	Fn1363(m, eu)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *I(p.Add(a, v(u(b))+40))
	Fn1363(m, ew)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *I(p.Add(a, v(u(b))+44))
	Fn1363(m, ey)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
x:
	m.G0 = b + 64
	return d
a:
	return 0
n:
	d = 1
	e = l
	f = 0
	goto c
y:
	em = *I(p.Add(a, v(u(b))+4))
	Fn3734(m, em, 523954, 2890)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto n
w:
	if s != 0 {
		goto z
	}
	Fn2571(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn2573(m, 523954, 2620, 424829)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	R = 0
	Fn863(m, l0, 80, 524294, R, R)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = R
	goto b
u:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = bu
	goto v
z:
	bp = 0
	*J(p.Add(a, v(u(b))+32)) = bp
	*J(p.Add(a, v(u(b))+40)) = bp
	bB = *I(p.Add(a, v(u(l0))+604))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 16, 4)))
	aF = S & 258
	if aF == 0 {
		goto A
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	if bC == 0 {
		goto B
	}
	U = Fn563(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if U != 0 {
		t = U
		n = U
		goto g
	}
	Fn2571(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn2573(m, 523954, 2639, 424829)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	V = 0
	Fn863(m, l0, 80, 786691, V, V)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c = V
	goto b
o:
	aO = *I(p.Add(a, v(u(l0))+604))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 20, 1))))
	if cA&68 != 0 {
		g = 0
		goto h
	}
	cB = i(*H(p.Add(a, v(u(aO))+16)))
	if cB&456 != 0 {
		g = 0
		goto h
	}
	if aD != 0 {
		g = aD
		goto h
	}
	Fn2571(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn2573(m, 523954, 2752, 424829)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ag = 0
	Fn863(m, l0, 50, 786691, ag, ag)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	d = ag
	e = l
	f = 0
	goto c
A:
	if S&132 == 0 {
		goto C
	}
	cj = *I(p.Add(a, v(u(l0))+608))
	if cj == 0 {
		goto D
	}
	Fn2571(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn2573(m, 523954, 2694, 424829)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ab = 0
	Fn863(m, l0, 80, 786691, ab, ab)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	c = ab
	goto b
g:
	bR = Fn3221(m, t)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn218(m, l0, 262151, bR, 0, t)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto E
	}
	Fn2571(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn2573(m, 523954, 2663, 424829)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = 0
	Fn863(m, l0, 40, 394, aK, aK)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = 0
	e = 0
	f = n
	goto c
B:
	aG = *I(p.Add(a, v(u(T))+4))
	if aG != 0 {
		t = aG
		n = 0
		goto g
	}
	aH = *I(p.Add(a, v(u(T))+8))
	if aH == 0 {
		goto F
	}
	aI = 0
	bH = *I(p.Add(a, v(u(l0))+32))
	bI = m.T0[aH].(func(*base.Module, i, i, i) i)(m, bH, aI, 1024)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	W = Fn599(m, bI)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if W != 0 {
		t = W
		n = W
		goto g
	}
	Fn2571(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn2573(m, 523954, 2651, 424829)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aJ = 0
	Fn863(m, l0, 80, 786691, aJ, aJ)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = aI
	goto b
F:
	Fn2571(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn2573(m, 523954, 2658, 424829)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	X = 0
	Fn863(m, l0, 80, 171, X, X)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c = X
	goto b
E:
	bY = *I(p.Add(a, v(u(l0))+608))
	if bY == 0 {
		goto G
	}
	Fn2571(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn2573(m, 523954, 2667, 424829)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Y = 0
	Fn863(m, l0, 80, 786691, Y, Y)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = 0
	e = Y
	f = n
	goto c
G:
	aL = Fn170(m, l0, t)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+608)) = aL
	if aL != 0 {
		goto H
	}
	Fn2571(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn2573(m, 523954, 2673, 424829)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Z = 0
	Fn863(m, l0, 80, 786691, Z, Z)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	d = 0
	e = Z
	f = n
	goto c
H:
	Fn3229(m, n)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, v(u(l0))+608))
	b8 = Fn3276(m, b7, 253066, b+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto p
	}
	ca = *I(p.Add(a, v(u(l0))+608))
	cb = Fn3276(m, ca, 356819, b+32|4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto p
	}
	cd = *I(p.Add(a, v(u(l0))+608))
	ce = Fn3276(m, cd, 532576, b+32|8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		l = 1
		aN = 0
		br = 0
		goto o
	}
p:
	Fn2571(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn2573(m, 523954, 2688, 424829)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aa = 0
	Fn863(m, l0, 80, 786691, aa, aa)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = aa
	e = 1
	f = 0
	goto c
I:
	bq = 0
	*J(p.Add(a, v(u(b))+40)) = bq
	*J(p.Add(a, v(u(b))+32)) = bq
	l = 0
	aN = aM
	br = base.I64_extend_i32_u(F)
	goto o
C:
	Fn2571(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn2573(m, 523954, 2744, 424829)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	af = 0
	Fn863(m, l0, 80, 250, af, af)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	c = af
	goto b
D:
	F = Fn506(m, l0, -2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if F != 0 {
		goto J
	}
	Fn2571(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn2573(m, 523954, 2702, 424829)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ac = 0
	Fn863(m, l0, 40, 315, ac, ac)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	c = ac
	goto b
J:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cr)), 716, 4))) = F
	ad = Fn171(m, l0, F)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+608)) = ad
	if ad == 0 {
		c = 0
		goto b
	}
	aM = Fn3271(m, ad, b+60)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aM != 0 {
		goto I
	}
	Fn2571(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn2573(m, 523954, 2718, 424829)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ae = 0
	Fn863(m, l0, 80, 524304, ae, ae)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	c = ae
	goto b
h:
	w = 0
K:
	if w == 16 {
		goto q
	}
	ah = b + 32 + w
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if cF == 0 {
		goto q
	}
	cG = Fn3774(m, l1, 2)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		goto L
	}
	O = 2787
i:
	Fn2571(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn2573(m, 523954, O, 424829)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ax = 0
	Fn863(m, l0, 80, 786691, ax, ax)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	d = ax
	e = l
	f = 0
	goto c
q:
	if S&132 == 0 {
		goto r
	}
	dm = Fn3788(m, l1, 3, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == 0 {
		goto j
	}
	do = Fn3788(m, l1, 0, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == 0 {
		goto j
	}
	dq = Fn3788(m, l1, br, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		goto j
	}
	ds = *I(p.Add(a, v(u(b))+60))
	dt = Fn3793(m, l1, ds, aN, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		goto M
	}
j:
	Fn2571(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn2573(m, 523954, 2828, 424829)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ay = 0
	Fn863(m, l0, 80, 786691, ay, ay)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	d = ay
	e = l
	f = 0
	goto c
N:
	dj = *I(p.Add(a, u(ah)))
	dk = *I(p.Add(a, v(u(b))+24))
	dl = Fn1378(m, dj, dk, -1, 0, 1)
	a = m.M
	w = w + 4
	goto K
L:
	if aF == 0 {
		goto e
	}
	if w != 8 {
		goto e
	}
	x = *I(p.Add(a, v(u(b))+32))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = ai + -1
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if cI&4 == 0 {
		goto O
	}
	aP = *I(p.Add(a, v(u(x))+8))
	aQ = 0
	if aQ < aP {
		goto P
	}
	aR = aQ
Q:
	G = 0
	o = G
	aj = G
	ak = G
	aS = G
R:
	if aR == o {
		goto S
	}
	cJ = base.B2i32(y == o)
	if y == o {
		goto T
	}
	al = aS
U:
	cK = *I(p.Add(a, u(x)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK+aj)), 0, 4)))
	cM = Fn1357(m, cL)
	a = m.M
	if y == o {
		goto V
	}
	aT = 0
W:
	o = o + 1
	aj = aj + 4
	ak = (al^-1)&32 + ak + aT
	aS = al
	goto R
e:
	a2 = 2810
	C = *I(p.Add(a, u(ah)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = as + -1
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 1))))
	if c3&4 == 0 {
		goto X
	}
	a3 = *I(p.Add(a, v(u(C))+8))
	a4 = 0
	if a4 < a3 {
		goto Y
	}
	a5 = a4
Z:
	N = 0
	r = N
	at = N
	au = N
	a6 = N
aa:
	if a5 == r {
		goto ab
	}
	c4 = base.B2i32(D == r)
	if D == r {
		goto ac
	}
	av = a6
ad:
	c5 = *I(p.Add(a, u(C)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5+at)), 0, 4)))
	c7 = Fn1357(m, c6)
	a = m.M
	if D == r {
		goto ae
	}
	a7 = 0
af:
	r = r + 1
	at = at + 4
	au = (av^-1)&32 + au + a7
	a6 = av
	goto aa
k:
	z = *I(p.Add(a, v(u(b))+40))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = an + -1
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 1))))
	if cQ&4 == 0 {
		goto ag
	}
	aV = *I(p.Add(a, v(u(z))+8))
	aW = 0
	if aW < aV {
		goto ah
	}
	aX = aW
ai:
	K = 0
	q = K
	ao = K
	ap = K
	aY = K
aj:
	if aX == q {
		goto ak
	}
	cR = base.B2i32(A == q)
	if A == q {
		goto al
	}
	aq = aY
am:
	cS = *I(p.Add(a, u(z)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS+ao)), 0, 4)))
	cU = Fn1357(m, cT)
	a = m.M
	if A == q {
		goto an
	}
	aZ = 0
ao:
	q = q + 1
	ao = ao + 4
	ap = (aq^-1)&32 + ap + aZ
	aY = aq
	goto aj
O:
	if ai != 0 {
		goto ap
	}
	am = 0
	goto k
P:
	aR = aP
	goto Q
S:
	if ai != 0 {
		goto aq
	}
	aU = 0
ar:
	am = aU
	goto k
T:
	al = -1
	goto U
V:
	aT = cM
	goto W
aq:
	aU = ak
	goto ar
ap:
	cN = *I(p.Add(a, u(x)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN+y<<2)), 0, 4)))
	cP = Fn1357(m, cO)
	a = m.M
	am = cP + y<<5
	goto k
l:
	a1 = 7
	cY = base.I32_div_s(ar+a1, i(-8))
	cZ = base.I32_div_s(am+a1, i(8))
	L = cY + cZ
	if L == 0 {
		goto e
	}
	c0 = Fn3770(m, l1, L, b+24)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 0 {
		goto as
	}
	O = 2801
	goto i
ag:
	if an != 0 {
		goto at
	}
	ar = 0
	goto l
ah:
	aX = aV
	goto ai
ak:
	if an != 0 {
		goto au
	}
	a0 = 0
av:
	ar = a0
	goto l
al:
	aq = -1
	goto am
an:
	aZ = cU
	goto ao
au:
	a0 = ap
	goto av
at:
	cV = *I(p.Add(a, u(z)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV+A<<2)), 0, 4)))
	cX = Fn1357(m, cW)
	a = m.M
	ar = cX + A<<5
	goto l
as:
	if L == 0 {
		goto e
	}
	c2 = *I(p.Add(a, v(u(b))+24))
	base.MemoryFill(m, c2, i(0), L)
	goto e
m:
	db = base.I32_div_s(aw+7, i(8))
	dc = Fn3770(m, l1, db, b+24)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 0 {
		O = a2
		goto i
	}
	de = Fn3775(m, l1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		goto N
	}
	O = a2
	goto i
X:
	if as != 0 {
		goto aw
	}
	aw = 0
	goto m
Y:
	a5 = a3
	goto Z
ab:
	if as != 0 {
		goto ax
	}
	a8 = 0
ay:
	aw = a8
	goto m
ac:
	av = -1
	goto ad
ae:
	a7 = c7
	goto af
ax:
	a8 = au
	goto ay
aw:
	c8 = *I(p.Add(a, u(C)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8+D<<2)), 0, 4)))
	da = Fn1357(m, c9)
	a = m.M
	aw = da + D<<5
	goto m
r:
	if g == 0 {
		goto n
	}
	dA = *I(p.Add(a, v(u(l0))+708))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 4, 4)))
	ba = 0
	*I(p.Add(a, u(b))) = ba
	E = 786691
	bb = 2844
	if a9 == ba {
		h = E
		k = bb
		goto d
	}
	bc = b + 16
	if g == 0 {
		goto s
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if dB != 0 {
		goto az
	}
	be = 0
aA:
	if bc == 0 {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4))) = be
aB:
	bf = 1
aC:
	if bf == 0 {
		h = E
		k = bb
		goto d
	}
	bg = b + 24
	az = 0
	if bg == az {
		aA = az
		goto t
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if bh == 0 {
		aA = az
		goto t
	}
	dD = *I(p.Add(a, v(u(l1))+12))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4))) = dD - dE
	aA = 1
t:
	if aA != 0 {
		goto aD
	}
	h = E
	k = 2849
d:
	Fn2571(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn2573(m, 523954, k, 424829)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bn = 0
	Fn863(m, l0, 80, h, bn, bn)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	c = l
	goto b
M:
	dy = *I(p.Add(a, v(u(b))+60))
	Fn3734(m, dy, 523954, 2831)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+60)) = 0
	goto r
s:
	bf = 0
	goto aC
az:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	bd = Fn230(m, P, dC)
	a = m.M
	if bd == 0 {
		goto s
	}
	be = bd
	goto aA
aD:
	dF = *I(p.Add(a, v(u(l0))+12))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 116, 4)))
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(dG)), 40, 1))))
	if dH&2 == 0 {
		goto aE
	}
	eA = j(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 2))))
	dI = Fn3788(m, l1, eA, 2)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		h = E
		k = 2854
		goto d
	}
aE:
	bi = 0
	bj = *I(p.Add(a, v(u(b))+16))
	if bj == bi {
		bk = bi
		goto aF
	}
	dK = Fn2817(m, bj)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bk = dK
aF:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 560, 4)))
	dO = Fn3053(m, s, b+28, bk, dM, dN, a9, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if !(1 <= dO) {
		h = E
		k = 2863
		goto d
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if dQ != 912 {
		goto aG
	}
	bl = 524294
	bm = 2869
	dR = *I(p.Add(a, v(u(b))+28))
	dS = Fn4637(m, dR, 6)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS < 1 {
		h = bl
		k = bm
		goto d
	}
	dU = *I(p.Add(a, v(u(b))+28))
	dV = Fn4642(m, dU, -1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV < 1 {
		h = bl
		k = bm
		goto d
	}
aG:
	dX = *I(p.Add(a, v(u(l0))+168))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 4, 4)))
	dZ = *I(p.Add(a, v(u(b))+20))
	d0 = *I(p.Add(a, v(u(b))+24))
	aB = Fn971(m, l0, b+4, dY+dZ, d0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if aB == 0 {
		c = l
		goto b
	}
	d2 = *I(p.Add(a, v(u(b))+4))
	d3 = Fn3063(m, s, 0, b, d2, aB)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 < 1 {
		goto f
	}
	d5 = *I(p.Add(a, u(b)))
	d6 = Fn3777(m, l1, d5, b+12, 2)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 == 0 {
		goto f
	}
	d8 = *I(p.Add(a, v(u(b))+12))
	d9 = *I(p.Add(a, v(u(b))+4))
	ea = Fn3063(m, s, d8, b, d9, aB)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea < 1 {
		goto f
	}
	ec = *I(p.Add(a, u(b)))
	ed = Fn3773(m, l1, ec, b+8, 2)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed == 0 {
		goto f
	}
	ef = *I(p.Add(a, v(u(b))+12))
	eg = *I(p.Add(a, v(u(b))+8))
	if ef == eg {
		goto y
	}
f:
	eh = *I(p.Add(a, v(u(b))+4))
	Fn3734(m, eh, 523954, 2886)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	h = 786691
	k = 2887
	goto d
}
func Fn4598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cy, U, bs, bt, cz, cA, bu, cB, cC, ax, K, cD, bv, bw, bx, V i
	var C, ay, az, by, cE, aA, cF, cG, cH, bz, bA, cI, cJ, cK, aB, cL i
	var cM, cN, cO, aC, cP, cQ, cR, aD, cS, cT, cU, cV, bB, cW, cX, aE i
	var cY, bC, aF, cZ, c0, aG, c1, w, c2, L, bD, o, c3, e, c4, c5 i
	var d, c6, c7, D, c8, z, c9, s, da, bE, W, aH, bF, db, dc, bG i
	var dd, bH, aI, de, aJ, df, dg, bI, dh, x, bJ, aK, di, aL, dj, y i
	var bK, aM, dk, aN, dl, bL, aO, X, dm, bM, dn, aP, bN, aQ, do, dp i
	var dq, bO, l, dr, ds, dt, aR, b, aS, bP, bQ, r, aT, aU, du, dv i
	var dw, N, aV, Y, q, dx, aW, bR, bS, aX, aY, bT, bU, E, Z, F i
	var k, n, aZ, dy, dz, O, a0, a1, dA, dB, dC, aa, a2, P, bV, a3 i
	var ab, dD, ac, bW, bX, ad, bY, bZ, dE, b0, dF, b1, ae, a4, dG, dH i
	var dI, dJ, dK, dL, dM, dN, dO, dP, b2, dQ, dR, dS, dT, dU, dV, dW i
	var dX, dY, dZ, d0, d1, d2, a5, d3, d4, b3, d5, d6, d7, d8, b4, d9 i
	var ea, af, b5, eb, ec, b6, ed, b7, ee, a6, ef, eg, eh, ei, ej, ek i
	var el, em, en, a7, eo, ep, b8, eq, er, b9, ca, cb, cc, cd, ce, cf i
	var cg, A, Q, R, ch, a8, ag, es, ah, ci, cj, ai, ck, cl, et, cm i
	var eu, cn, aj, a9, ev, ew, ak, ex, ey, ba, ez, eA, G, eB, eC, eD i
	var eE, eF, eG, eH, eI, bb, bc, bd, be, eJ, eK, eL, H, eM, eN, eO i
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, al, e0, e1, bf, e2 i
	var am, e3, e4, bg, e5, an, e6, e7, bh, ao, e8, e9, bi, ap, fa, fb i
	var bj, aq, bk, co, bl, bm, bn, fc, fd, fe, J, ar, ff, fg, as, fh i
	var fi, fj, fk, at, fl, fm, au, fn, fo, fp, fq, av, fr, fs, aw, ft i
	var fu, fv, fw, cp, fx, S, T, cq, f, g, h, j, c, fy, fz, fA i
	var fB, fC, bo, fD, cr, cs, fE, ct, fF, bp, cu, cv, cw, bq, br, fG i
	var fH, cx, fI, t i
	_, _, _, _, _ = cE, dp, dI, dQ, fi
	cy = m.G0
	U = cy - 32
	m.G0 = U
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 56, 4)))
	if bt == 0 {
		goto Q
	}
	cz = m.T0[bt].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	t = cz
c:
	m.G0 = U + 32
	return t
Q:
	bu = *I(p.Add(a, v(u(bs))+52))
	if bu == 0 {
		goto R
	}
	if l2 != 2 {
		t = 0
		goto c
	}
	cB = m.T0[bu].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l3, l4)
	a = m.M
	cC = m.ExcPending
	if cC == 0 {
		t = cB
		goto c
	}
a:
	return 0
R:
	if l1 < 2048 {
		goto m
	}
	if l2 != 2 {
		goto m
	}
	if l3 == 0 {
		goto n
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	K = ax + -1
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))))
	if cD&4 == 0 {
		goto S
	}
	bv = *I(p.Add(a, v(u(l3))+8))
	bw = 0
	if bw < bv {
		goto T
	}
	bx = bw
U:
	V = 0
	C = V
	ay = V
	az = V
	by = V
V:
	if bx == C {
		goto W
	}
	cE = base.B2i32(K == C)
	if K == C {
		goto X
	}
	aA = by
Y:
	cF = *I(p.Add(a, u(l3)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF+ay)), 0, 4)))
	cH = Fn1357(m, cG)
	a = m.M
	if K == C {
		goto Z
	}
	bz = 0
aa:
	C = C + 1
	ay = ay + 4
	az = (aA^-1)&32 + az + bz
	by = aA
	goto V
o:
	cT = Fn1406(m, l3)
	a = m.M
	if cT != 0 {
		goto ab
	}
	bB = 0
ac:
	if bB != 0 {
		goto ad
	}
	Fn2571(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn2573(m, 525441, 291, 295732)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aE = 0
	Fn2574(m, 4, 178, aE, aE)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	t = aE
	goto c
m:
	if 511 < l1 {
		goto ae
	}
	Fn2571(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn2573(m, 525441, 282, 295732)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aC = 0
	Fn2574(m, 4, 120, aC, aC)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	t = aC
	goto c
n:
	cL = Fn4734(m, l0, l1, l3, l4)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	t = cL
	goto c
h:
	if aB <= 16 {
		goto o
	}
	goto n
S:
	if ax != 0 {
		goto af
	}
	aB = 0
	goto h
T:
	bx = bv
	goto U
W:
	if ax != 0 {
		goto ag
	}
	bA = 0
ah:
	aB = bA
	goto h
X:
	aA = -1
	goto Y
Z:
	bz = cH
	goto aa
ag:
	bA = az
	goto ah
af:
	cI = *I(p.Add(a, u(l3)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI+K<<2)), 0, 4)))
	cK = Fn1357(m, cJ)
	a = m.M
	aB = cK + K<<5
	goto h
ae:
	if l3 != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn2573(m, 525441, 286, 295732)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aD = 0
	Fn2574(m, 4, 101, aD, aD)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	t = aD
	goto c
ad:
	if l2 < 2 {
		goto ai
	}
	if 1024 <= l1 {
		goto aj
	}
	aF = 2
p:
	if l2 <= aF {
		goto ak
	}
ai:
	Fn2571(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn2573(m, 525441, 296, 295732)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aG = 0
	Fn2574(m, 4, 165, aG, aG)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	t = aG
	goto c
ab:
	cU = Fn1356(m)
	a = m.M
	cV = Fn1390(m, l3, cU)
	a = m.M
	bB = base.B2i32(0 < cV)
	goto ac
ak:
	w = Fn4780(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if w != 0 {
		goto al
	}
	t = 0
	goto c
aj:
	if !(4096 <= u(l1)) {
		aF = 3
		goto p
	}
	if u(l1) < 8192 {
		goto am
	}
	bC = 5
an:
	aF = bC
	goto p
am:
	bC = 4
	goto an
al:
	L = -1
	bD = 1
	o = Fn4780(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if o == 0 {
		goto q
	}
	e = Fn4780(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if e == 0 {
		goto q
	}
	c5 = *I(p.Add(a, v(u(l0))+4))
	d = Fn1416(m, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if d == 0 {
		cq = e
		goto r
	}
	Fn1421(m, d)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	D = Fn1423(m, d)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	z = Fn1423(m, d)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	s = Fn1423(m, d)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if s == 0 {
		f = L
		g = w
		h = bD
		j = e
		c = d
		goto b
	}
	bE = base.I32_div_u_s(l1, l2)
	W = 0
	aH = U
ao:
	if l2 == W {
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = bE + base.B2i32(W < l1-bE*l2)
	W = W + 1
	aH = aH + 4
	goto ao
b:
	Fn4778(m, g)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	Fn4778(m, o)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	Fn4778(m, j)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if h == 0 {
		cr = f
		goto aq
	}
	Fn2571(m)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	Fn2573(m, 525441, 606, 295732)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	bo = 0
	Fn2574(m, 4, 524291, bo, bo)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cr = bo
aq:
	if c == 0 {
		goto s
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if cs == 0 {
		goto ar
	}
	*I(p.Add(a, v(u(c))+36)) = cs + -1
as:
	Fn1420(m, c)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	t = cr
	goto c
r:
	f = L
	g = w
	h = bD
	j = cq
	c = 0
	goto b
q:
	cq = 0
	goto r
ap:
	bF = 1
	db = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = db + bF
	dc = *I(p.Add(a, v(u(l0))+20))
	if dc != 0 {
		goto at
	}
	bG = Fn1365(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = bG
	if bG == 0 {
		f = L
		g = w
		h = bF
		j = e
		c = d
		goto b
	}
at:
	bH = *I(p.Add(a, v(u(l0))+28))
	if bH != 0 {
		aJ = bH
		goto au
	}
	aI = Fn1366(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = aI
	if aI == 0 {
		goto d
	}
	aJ = aI
au:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	*I(p.Add(a, v(u(aJ))+16)) = df | 4
	dg = *I(p.Add(a, v(u(l0))+24))
	if dg != 0 {
		goto av
	}
	bI = Fn1365(m)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = bI
	if bI == 0 {
		goto d
	}
av:
	x = l0 + 32
	bJ = *I(p.Add(a, v(u(l0))+32))
	if bJ != 0 {
		aL = bJ
		goto aw
	}
	aK = Fn1366(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = aK
	if aK == 0 {
		goto d
	}
	aL = aK
aw:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	*I(p.Add(a, v(u(aL))+16)) = dj | 4
	y = l0 + 36
	bK = *I(p.Add(a, v(u(l0))+36))
	if bK != 0 {
		aN = bK
		goto ax
	}
	aM = Fn1366(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aM
	if aM == 0 {
		goto d
	}
	aN = aM
ax:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	*I(p.Add(a, v(u(aN))+16)) = dl | 4
	bL = 0
	if l2 == 2 {
		bO = bL
		l = bL
		goto t
	}
	aO = 1
	*I(p.Add(a, v(u(l0))+8)) = aO
	X = Fn4781(m, 0, l2+-2)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if X == 0 {
		f = L
		g = w
		h = aO
		j = e
		c = d
		goto b
	}
	bM = *I(p.Add(a, v(u(l0))+76))
	if bM == 0 {
		goto ay
	}
	Fn4796(m, bM, 1345)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
ay:
	*I(p.Add(a, v(u(l0))+76)) = X
	aP = l2 + -2
	bN = 0
az:
	if aP == 0 {
		bO = bN
		l = X
		goto t
	}
	aQ = Fn4650(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if aQ == 0 {
		S = w
		T = aO
		goto e
	}
	dp = Fn4792(m, X, aQ)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aP = aP + -1
	bN = aQ
	goto az
d:
	f = L
	g = w
	h = 1
	j = e
	c = d
	goto b
e:
	f = -1
	g = S
	h = T
	j = e
	c = d
	goto b
t:
	dr = *I(p.Add(a, v(u(l0))+24))
	ds = Fn1369(m, dr, l3)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == 0 {
		goto d
	}
	aR = 0
	b = w
	aS = bO
	bP = aR
	bQ = aR
	r = aR
aA:
	if l2 <= r {
		goto aB
	}
	switch r {
	case 0:
		aV = x
		Y = aS
		goto u
	case 1:
		goto aC
	default:
	}
	aT = r + -2
	aU = 0
	if l == aU {
		N = aU
		goto i
	}
	if aT < 0 {
		N = aU
		goto i
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if du <= aT {
		N = 0
		goto i
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv+aT<<2)), 0, 4)))
	N = dw
i:
	aV = N
	Y = N
u:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	*I(p.Add(a, v(u(q))+16)) = dx | 4
	aW = 0
	if aW < r {
		goto aD
	}
	bR = aW
aE:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(U+r<<2)), 0, 4)))
	aX = bS + bQ
	aY = bP
	bT = aW
	bU = 0
aF:
	E = bT
	Z = bU
	F = aY
v:
	k = -1
	n = 1
	aZ = 0
	dy = Fn1684(m, q, E+bS, aZ, aZ, aZ, l4, d)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	O = 0
aG:
	if bR == O {
		goto aH
	}
	switch O {
	case 0:
		a2 = x
		goto w
	case 1:
		goto aI
	default:
	}
	a0 = O + -2
	a1 = 0
	if l == a1 {
		aa = a1
		goto j
	}
	if a0 < 0 {
		aa = a1
		goto j
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if dA <= a0 {
		aa = 0
		goto j
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB+a0<<2)), 0, 4)))
	aa = dC
j:
	a2 = aa
w:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if q == 0 {
		goto aJ
	}
	if P != 0 {
		goto aK
	}
aJ:
	if q != 0 {
		goto aL
	}
	bV = base.B2i32(P != 0)
aM:
	a4 = bV
x:
	if a4 == 0 {
		goto v
	}
	O = O + 1
	goto aG
y:
	Fn1360(m, cp)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	f = k
	g = b
	h = n
	j = e
	c = d
	goto b
aB:
	A = -1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if Q == 0 {
		goto aN
	}
	if R != 0 {
		goto aO
	}
aN:
	if Q != 0 {
		goto aP
	}
	ch = base.B2i32(R != 0)
aQ:
	a9 = ch
z:
	if -1 < a9 {
		goto aR
	}
	ev = *I(p.Add(a, u(x)))
	ew = *I(p.Add(a, u(y)))
	*I(p.Add(a, u(x))) = ew
	*I(p.Add(a, u(y))) = ev
	ak = 0
	if b == ak {
		ba = ak
		goto A
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ex <= ak {
		ba = 0
		goto A
	}
	ey = Fn4787(m, b, ak)
	a = m.M
	ba = ey
A:
	ez = Fn4785(m, b, ba, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		f = A
		g = b
		h = 1
		j = e
		c = d
		goto b
	}
aR:
	G = 1
	eB = *I(p.Add(a, u(x)))
	eC = Fn1439(m, z, eB, 9391864)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		f = A
		g = b
		h = G
		j = e
		c = d
		goto b
	}
	eE = *I(p.Add(a, u(y)))
	eF = Fn1439(m, s, eE, 9391864)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		f = A
		g = b
		h = G
		j = e
		c = d
		goto b
	}
	eH = Fn1471(m, D, z, s, d)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		f = A
		g = b
		h = G
		j = e
		c = d
		goto b
	}
	bb = l2 + -2
	bc = 2
aS:
	if bb == 0 {
		goto aT
	}
	bd = bc + -2
	be = 0
	if l == be {
		H = be
		goto k
	}
	if bd < 0 {
		H = be
		goto k
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if eJ <= bd {
		H = 0
		goto k
	}
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(eK+bd<<2)), 0, 4)))
	H = eL
k:
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	eN = *I(p.Add(a, u(H)))
	eO = Fn1439(m, eM, eN, 9391864)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO == 0 {
		f = A
		g = b
		h = G
		j = e
		c = d
		goto b
	}
	eQ = *I(p.Add(a, v(u(H))+4))
	eR = Fn1471(m, D, D, eQ, d)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		bb = bb + -1
		bc = bc + 1
		goto aS
	}
	S = b
	T = 1
	goto e
aC:
	aV = y
	Y = aS
	goto u
aD:
	bR = r
	goto aE
B:
	b = cd
	aS = Y
	bP = ce
	bQ = cf
	r = cg + 1
	goto aA
C:
	cd = b9
	ce = cc
	cf = ca
	cg = cb
	goto B
aU:
	if r < 2 {
		goto aV
	}
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	eg = *I(p.Add(a, v(u(l0))+20))
	eh = Fn1369(m, ef, eg)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
aV:
	ej = *I(p.Add(a, v(u(l0))+20))
	ek = Fn1369(m, ej, z)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	em = Fn1683(m, l4, 3, r)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	a7 = Fn1368(m, q)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if a7 == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	if b != 0 {
		goto aW
	}
	b8 = -1
aX:
	eq = Fn4785(m, b, a7, b8)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		cp = a7
		goto y
	}
	b9 = b
	ca = aX
	cb = r
	cc = F
	goto C
aH:
	dG = Fn1439(m, s, q, 9391864)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	dI = Fn2576(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	*I(p.Add(a, v(u(s))+16)) = dK | 4
	dL = *I(p.Add(a, v(u(l0))+24))
	dM = Fn1452(m, z, s, dL, d)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != 0 {
		goto aY
	}
	dO = Fn2557(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO != 25165932 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	b2 = 1
	dQ = Fn2578(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = Fn1683(m, l4, 2, F)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		aY = F + b2
		bT = E
		bU = Z
		goto aF
	}
	f = k
	g = b
	h = b2
	j = e
	c = d
	goto b
aI:
	a2 = y
	goto w
aK:
	a3 = *I(p.Add(a, v(u(q))+12))
	if a3 != 0 {
		goto aZ
	}
	ab = 1
a0:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	if a3 != dD {
		ae = ab
		goto f
	}
	ac = *I(p.Add(a, v(u(q))+4))
	bW = *I(p.Add(a, v(u(P))+4))
	if bW < ac {
		ae = ab
		goto f
	}
	if a3 != 0 {
		goto a1
	}
	bX = -1
a2:
	if ac < bW {
		goto D
	}
	ad = ac<<2 + -4
	bY = ac + 1
a3:
	bZ = bY + -1
	if 1 <= bZ {
		goto a4
	}
	a4 = 0
	goto x
aL:
	bV = -1
	goto aM
aZ:
	ab = -1
	goto a0
f:
	a4 = ae
	goto x
a1:
	bX = 1
	goto a2
D:
	ae = bX
	goto f
a4:
	dE = *I(p.Add(a, u(q)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(dE+ad)), 0, 4)))
	dF = *I(p.Add(a, u(P)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(dF+ad)), 0, 4)))
	if u(b1) < u(b0) {
		ae = ab
		goto f
	}
	if u(b1) <= u(b0) {
		ad = ad + -4
		bY = bZ
		goto a3
	}
	goto D
aY:
	switch r {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	dY = *I(p.Add(a, v(u(l0))+20))
	dZ = Fn1471(m, z, dY, q, d)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
a7:
	d7 = Fn1477(m, s, z, aX+-4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	b4 = *I(p.Add(a, v(u(s))+4))
	if b4 <= 1 {
		goto a8
	}
	af = -1
E:
	if 4294967288 < u(af+-16) {
		goto aU
	}
	b5 = 1
	eb = Fn1683(m, l4, 2, F)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == 0 {
		f = k
		g = b
		h = b5
		j = e
		c = d
		goto b
	}
	b6 = F + 1
	if l2 < 5 {
		goto a9
	}
	if 8 < u(af) {
		goto ba
	}
	a6 = E + 1
F:
	E = a6
	Z = Z + 1
	F = b6
	goto v
a5:
	d1 = Fn1683(m, l4, 3, 0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	a5 = Fn1368(m, q)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if a5 == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	if b != 0 {
		goto bb
	}
	b3 = -1
bc:
	d5 = Fn4785(m, b, a5, b3)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		cd = b
		ce = aY
		cf = aX
		cg = 0
		goto B
	}
	cp = a5
	goto y
a6:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	dW = Fn1471(m, z, dU, dV, d)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		f = k
		g = b
		h = n
		j = e
		c = d
		goto b
	}
	goto a7
bb:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	b3 = d4
	goto bc
a8:
	if b4 != 1 {
		af = 0
		goto E
	}
	d9 = *I(p.Add(a, u(s)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	af = ea
	goto E
ba:
	a6 = E + -1
	goto F
a9:
	if Z != 4 {
		a6 = E
		goto F
	}
	Fn4796(m, b, 1344)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	b7 = Fn4780(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if b7 != 0 {
		b9 = b7
		ca = 0
		cb = -1
		cc = b6
		goto C
	}
	S = 0
	T = b5
	goto e
aW:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	b8 = ep
	goto aX
aO:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	if a8 != 0 {
		goto bd
	}
	ag = 1
be:
	es = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	if a8 != es {
		aj = ag
		goto g
	}
	ah = *I(p.Add(a, v(u(Q))+4))
	ci = *I(p.Add(a, v(u(R))+4))
	if ci < ah {
		aj = ag
		goto g
	}
	if a8 != 0 {
		goto bf
	}
	cj = -1
bg:
	if ah < ci {
		goto G
	}
	ai = ah<<2 + -4
	ck = ah + 1
bh:
	cl = ck + -1
	if 1 <= cl {
		goto bi
	}
	a9 = 0
	goto z
aP:
	ch = -1
	goto aQ
bd:
	ag = -1
	goto be
g:
	a9 = aj
	goto z
bf:
	cj = 1
	goto bg
G:
	aj = cj
	goto g
bi:
	et = *I(p.Add(a, u(Q)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(et+ai)), 0, 4)))
	eu = *I(p.Add(a, u(R)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(eu+ai)), 0, 4)))
	if u(cn) < u(cm) {
		aj = ag
		goto g
	}
	if u(cn) <= u(cm) {
		ai = ai + -4
		ck = cl
		goto bh
	}
	goto G
aT:
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	*I(p.Add(a, v(u(D))+16)) = eT | 4
	eU = *I(p.Add(a, v(u(l0))+28))
	eV = *I(p.Add(a, v(u(l0))+24))
	eW = Fn1452(m, eU, eV, D, d)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		f = A
		g = b
		h = G
		j = e
		c = d
		goto b
	}
	eY = Fn4599(m, l0, l0, l0, l0, b, o, e)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		f = A
		g = b
		h = G
		j = e
		c = d
		goto b
	}
	al = 0
	if b == al {
		bf = al
		goto H
	}
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e0 <= al {
		bf = 0
		goto H
	}
	e1 = Fn4787(m, b, al)
	a = m.M
	bf = e1
H:
	Fn1360(m, bf)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	am = 0
	if b == am {
		bg = am
		goto I
	}
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e3 <= am {
		bg = 0
		goto I
	}
	e4 = Fn4787(m, b, am)
	a = m.M
	bg = e4
I:
	Fn1360(m, bg)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	an = 0
	if o == an {
		bh = an
		goto J
	}
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if e6 <= an {
		bh = 0
		goto J
	}
	e7 = Fn4787(m, o, an)
	a = m.M
	bh = e7
J:
	*I(p.Add(a, v(u(l0))+40)) = bh
	ao = 0
	if o == ao {
		bi = ao
		goto K
	}
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if e8 <= ao {
		bi = 0
		goto K
	}
	e9 = Fn4787(m, o, ao)
	a = m.M
	bi = e9
K:
	*I(p.Add(a, v(u(l0))+44)) = bi
	ap = 0
	if e == ap {
		bj = ap
		goto L
	}
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if fa <= ap {
		bj = 0
		goto L
	}
	fb = Fn4787(m, e, ap)
	a = m.M
	bj = fb
L:
	*I(p.Add(a, v(u(l0))+48)) = bj
	aq = l2 + -2
	bk = 2
bj:
	co = 0
	bl = base.B2i32(aq != co)
	if aq == co {
		f = 1
		g = b
		h = bl
		j = e
		c = d
		goto b
	}
	bm = bk + -2
	bn = 0
	if l == bn {
		J = bn
		goto l
	}
	if bm < 0 {
		J = bn
		goto l
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if fc <= bm {
		J = 0
		goto l
	}
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(fd+bm<<2)), 0, 4)))
	J = fe
l:
	ar = 0
	if b == ar {
		as = ar
		goto M
	}
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ff <= ar {
		as = 0
		goto M
	}
	fg = Fn4787(m, b, ar)
	a = m.M
	as = fg
M:
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	fi = Fn1369(m, fh, as)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Fn1360(m, as)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	at = 0
	if o == at {
		au = at
		goto N
	}
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if fl <= at {
		au = 0
		goto N
	}
	fm = Fn4787(m, o, at)
	a = m.M
	au = fm
N:
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	fo = Fn1369(m, fn, au)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn1360(m, au)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if fo == 0 {
		S = b
		T = bl
		goto e
	}
	av = 0
	if e == av {
		aw = av
		goto O
	}
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if fr <= av {
		aw = 0
		goto O
	}
	fs = Fn4787(m, e, av)
	a = m.M
	aw = fs
O:
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	fu = Fn1369(m, ft, aw)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	Fn1360(m, aw)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fu == 0 {
		S = b
		T = bl
		goto e
	}
	aq = aq + -1
	bk = bk + 1
	goto bj
s:
	goto as
ar:
	fE = *I(p.Add(a, v(u(c))+24))
	ct = fE + -1
	*I(p.Add(a, v(u(c))+24)) = ct
	fF = *I(p.Add(a, v(u(c))+20))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(fF+ct<<2)), 0, 4)))
	cu = *I(p.Add(a, v(u(c))+32))
	if u(cu) <= u(bp) {
		goto P
	}
	cv = *I(p.Add(a, v(u(c))+12))
	cw = bp - cu
	*I(p.Add(a, v(u(c))+12)) = cv + cw
	bq = cw
	br = (cv + -1) & 15
bk:
	if bq == 0 {
		goto P
	}
	if br != 0 {
		goto bl
	}
	fG = *I(p.Add(a, v(u(c))+4))
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(fG)), 320, 4)))
	*I(p.Add(a, v(u(c))+4)) = fH
	cx = 15
bm:
	bq = bq + 1
	br = cx
	goto bk
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*I(p.Add(a, v(u(c))+32)) = bp
	goto s
bl:
	cx = br + -1
	goto bm
}
func Fn8533(m *base.Module) {
	a := m.M
	var N, O, P, Q, R, T, U, V, W, X, c, Y, Z, aa, ab, ac i
	var ad, ae, E, af, ag, ah, ai, aj, d, ak, al, am, an, ao, ap, aq i
	var e, ar, as, at, au, av, aw, ax, f, ay, az, aA, aB, aC, aD, aE i
	var F, aF, aG, aH, aI, aJ, G, aK, aL, aM, aN, aO, g, aP, aQ, aR i
	var aS, aT, aU, aV, l, aW, aX, aY, aZ, a0, a1, n, a2, a3, a4, a5 i
	var a6, a7, a8, K, a9, ba, bb, bc, bd, L, be, bf, bg, bh, bi, o i
	var bj, bk, bl, bm, bn, bo, bp, q, bq, br, bs, bt, bu, bv, bw, r i
	var bx, by, bz, bA, bB, bC, bD, s, bE, bF, bG, bH, bI, bJ, bK, t i
	var bL, bM, bN, bO, bP, bQ, bR, w, bS, bT, bU, bV, bW, bX, bY, x i
	var bZ, b0, b1, b2, b3, b4, b5, y, b6, b7, b8, b9, ca, cb, cc, z i
	var cd, ce, cf, cg, ch, ci, cj, A, ck, cl, cm, cn, co, cp, cq, C i
	var cr, cs, ct, cu, cv, cw, cx, D, cy, cz, cA i
	var cB j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q, V, ac, ah, ao, av, aC, aH, aM, aT, aZ, a6, bb, bg, bn, bu
	_, _, _, _, _, _, _, _, _ = bB, bI, bP, bW, b3, ca, ch, co, cv
	N = base.AtomicLoad32_8u(m, i(0), i(17641280))
	if N&1 != 0 {
		goto b
	}
	O = Fn8947(m, 17641280)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	Q = Fn9255(m, 3647, 0, 1024)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn8949(m, 17641280)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	U = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641003, 1))))
	if -1 < U {
		goto c
	}
	V = 0
	*I(p.Add(a, k[1])) = 7
	W = *I(p.Add(a, k[2]))
	c = W
d:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(Y)
	Z = *I(p.Add(a, k[3]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 4))) = Z
	aa = *I(p.Add(a, k[4]))
	*I(p.Add(a, u(c))) = aa
	ab = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641015, 1))))
	if -1 < ab {
		goto e
	}
	ac = 0
	*I(p.Add(a, k[6])) = 8
	ad = *I(p.Add(a, k[7]))
	E = ad
f:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 1))) = b(af)
	*J(p.Add(a, u(E))) = 8751164182992414022
	ag = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641027, 1))))
	if -1 < ag {
		goto g
	}
	ah = 0
	*I(p.Add(a, k[9])) = 5
	ai = *I(p.Add(a, k[10]))
	d = ai
h:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(ak)
	al = i(*B(p.Add(a, k[11])))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))) = b(al)
	am = *I(p.Add(a, k[12]))
	*I(p.Add(a, u(d))) = am
	an = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641039, 1))))
	if -1 < an {
		goto i
	}
	ao = 0
	*I(p.Add(a, k[14])) = 5
	ap = *I(p.Add(a, k[15]))
	e = ap
j:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(ar)
	as = i(*B(p.Add(a, k[16])))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 1))) = b(as)
	at = *I(p.Add(a, k[17]))
	*I(p.Add(a, u(e))) = at
	au = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641051, 1))))
	if -1 < au {
		goto k
	}
	av = 0
	*I(p.Add(a, k[19])) = 3
	aw = *I(p.Add(a, k[20]))
	f = aw
l:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(ay)
	az = i(*B(p.Add(a, k[21])))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))) = b(az)
	aA = i(*H(p.Add(a, k[22])))
	*H(p.Add(a, u(f))) = h(aA)
	aB = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641063, 1))))
	if -1 < aB {
		goto m
	}
	aC = 0
	*I(p.Add(a, k[24])) = 4
	aD = *I(p.Add(a, k[25]))
	F = aD
n:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 1))) = b(aF)
	*I(p.Add(a, u(F))) = 1701737802
	aG = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641075, 1))))
	if -1 < aG {
		goto o
	}
	aH = 0
	*I(p.Add(a, k[27])) = 4
	aI = *I(p.Add(a, k[28]))
	G = aI
p:
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 1))) = b(aK)
	*I(p.Add(a, u(G))) = 2037151050
	aL = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641087, 1))))
	if -1 < aL {
		goto q
	}
	aM = 0
	*I(p.Add(a, k[30])) = 6
	aN = *I(p.Add(a, k[31]))
	g = aN
r:
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))) = b(aP)
	aQ = i(*H(p.Add(a, k[32])))
	*H(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 2))) = h(aQ)
	aR = *I(p.Add(a, k[33]))
	*I(p.Add(a, u(g))) = aR
	aS = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641099, 1))))
	if -1 < aS {
		goto s
	}
	aT = 0
	*I(p.Add(a, k[35])) = 9
	aU = *I(p.Add(a, k[36]))
	l = aU
t:
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))) = b(aW)
	aX = i(*B(p.Add(a, k[37])))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 1))) = b(aX)
	cB = *J(p.Add(a, k[38]))
	*J(p.Add(a, u(l))) = cB
	aY = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641111, 1))))
	if -1 < aY {
		goto u
	}
	aZ = 0
	*I(p.Add(a, k[40])) = 7
	a0 = *I(p.Add(a, k[41]))
	n = a0
v:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 7, 1))) = b(a2)
	a3 = *I(p.Add(a, k[42]))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+3)), 0, 4))) = a3
	a4 = *I(p.Add(a, k[43]))
	*I(p.Add(a, u(n))) = a4
	a5 = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641123, 1))))
	if -1 < a5 {
		goto w
	}
	a6 = 0
	*I(p.Add(a, k[45])) = 8
	a7 = *I(p.Add(a, k[46]))
	K = a7
x:
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 1))) = b(a9)
	*J(p.Add(a, u(K))) = 8243102914964778830
	ba = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641135, 1))))
	if -1 < ba {
		goto y
	}
	bb = 0
	*I(p.Add(a, k[48])) = 8
	bc = *I(p.Add(a, k[49]))
	L = bc
z:
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 1))) = b(be)
	*J(p.Add(a, u(L))) = 8243102914963531076
	bf = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641147, 1))))
	if -1 < bf {
		goto A
	}
	bg = 0
	*I(p.Add(a, k[51])) = 3
	bh = *I(p.Add(a, k[52]))
	o = bh
B:
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))) = b(bj)
	bk = i(*B(p.Add(a, k[53])))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+2)), 0, 1))) = b(bk)
	bl = i(*H(p.Add(a, k[54])))
	*H(p.Add(a, u(o))) = h(bl)
	bm = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641159, 1))))
	if -1 < bm {
		goto C
	}
	bn = 0
	*I(p.Add(a, k[56])) = 3
	bo = *I(p.Add(a, k[57]))
	q = bo
D:
	bq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))) = b(bq)
	br = i(*B(p.Add(a, k[58])))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+2)), 0, 1))) = b(br)
	bs = i(*H(p.Add(a, k[59])))
	*H(p.Add(a, u(q))) = h(bs)
	bt = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641171, 1))))
	if -1 < bt {
		goto E
	}
	bu = 0
	*I(p.Add(a, k[61])) = 3
	bv = *I(p.Add(a, k[62]))
	r = bv
F:
	bx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))) = b(bx)
	by = i(*B(p.Add(a, k[63])))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+2)), 0, 1))) = b(by)
	bz = i(*H(p.Add(a, k[64])))
	*H(p.Add(a, u(r))) = h(bz)
	bA = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641183, 1))))
	if -1 < bA {
		goto G
	}
	bB = 0
	*I(p.Add(a, k[66])) = 3
	bC = *I(p.Add(a, k[67]))
	s = bC
H:
	bE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 3, 1))) = b(bE)
	bF = i(*B(p.Add(a, k[68])))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+2)), 0, 1))) = b(bF)
	bG = i(*H(p.Add(a, k[69])))
	*H(p.Add(a, u(s))) = h(bG)
	bH = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641195, 1))))
	if -1 < bH {
		goto I
	}
	bI = 0
	*I(p.Add(a, k[71])) = 3
	bJ = *I(p.Add(a, k[72]))
	t = bJ
J:
	bL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))) = b(bL)
	bM = i(*B(p.Add(a, k[21])))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+2)), 0, 1))) = b(bM)
	bN = i(*H(p.Add(a, k[22])))
	*H(p.Add(a, u(t))) = h(bN)
	bO = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641207, 1))))
	if -1 < bO {
		goto K
	}
	bP = 0
	*I(p.Add(a, k[74])) = 3
	bQ = *I(p.Add(a, k[75]))
	w = bQ
L:
	bS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))) = b(bS)
	bT = i(*B(p.Add(a, k[76])))
	*B(p.Add(a, base.MemoryEA(m, v(u(w+2)), 0, 1))) = b(bT)
	bU = i(*H(p.Add(a, k[77])))
	*H(p.Add(a, u(w))) = h(bU)
	bV = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641219, 1))))
	if -1 < bV {
		goto M
	}
	bW = 0
	*I(p.Add(a, k[79])) = 3
	bX = *I(p.Add(a, k[80]))
	x = bX
N:
	bZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 3, 1))) = b(bZ)
	b0 = i(*B(p.Add(a, k[81])))
	*B(p.Add(a, base.MemoryEA(m, v(u(x+2)), 0, 1))) = b(b0)
	b1 = i(*H(p.Add(a, k[82])))
	*H(p.Add(a, u(x))) = h(b1)
	b2 = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641231, 1))))
	if -1 < b2 {
		goto O
	}
	b3 = 0
	*I(p.Add(a, k[84])) = 3
	b4 = *I(p.Add(a, k[85]))
	y = b4
P:
	b6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 3, 1))) = b(b6)
	b7 = i(*B(p.Add(a, k[86])))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+2)), 0, 1))) = b(b7)
	b8 = i(*H(p.Add(a, k[87])))
	*H(p.Add(a, u(y))) = h(b8)
	b9 = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641243, 1))))
	if -1 < b9 {
		goto Q
	}
	ca = 0
	*I(p.Add(a, k[89])) = 3
	cb = *I(p.Add(a, k[90]))
	z = cb
R:
	cd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 3, 1))) = b(cd)
	ce = i(*B(p.Add(a, k[91])))
	*B(p.Add(a, base.MemoryEA(m, v(u(z+2)), 0, 1))) = b(ce)
	cf = i(*H(p.Add(a, k[92])))
	*H(p.Add(a, u(z))) = h(cf)
	cg = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641255, 1))))
	if -1 < cg {
		goto S
	}
	ch = 0
	*I(p.Add(a, k[94])) = 3
	ci = *I(p.Add(a, k[95]))
	A = ci
T:
	ck = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 3, 1))) = b(ck)
	cl = i(*B(p.Add(a, k[96])))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+2)), 0, 1))) = b(cl)
	cm = i(*H(p.Add(a, k[97])))
	*H(p.Add(a, u(A))) = h(cm)
	cn = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641267, 1))))
	if -1 < cn {
		goto U
	}
	co = 0
	*I(p.Add(a, k[99])) = 3
	cp = *I(p.Add(a, k[100]))
	C = cp
V:
	cr = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 3, 1))) = b(cr)
	cs = i(*B(p.Add(a, k[101])))
	*B(p.Add(a, base.MemoryEA(m, v(u(C+2)), 0, 1))) = b(cs)
	ct = i(*H(p.Add(a, k[102])))
	*H(p.Add(a, u(C))) = h(ct)
	cu = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641279, 1))))
	if -1 < cu {
		goto W
	}
	cv = 0
	*I(p.Add(a, k[104])) = 3
	cw = *I(p.Add(a, k[105]))
	D = cw
X:
	cy = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 3, 1))) = b(cy)
	cz = i(*B(p.Add(a, k[106])))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+2)), 0, 1))) = b(cz)
	cA = i(*H(p.Add(a, k[107])))
	*H(p.Add(a, u(D))) = h(cA)
	return
a:
	return
c:
	X = 7
	*B(p.Add(a, k[0])) = b(X)
	c = 17640992
	goto d
e:
	ae = 8
	*B(p.Add(a, k[5])) = b(ae)
	E = 17641004
	goto f
g:
	aj = 5
	*B(p.Add(a, k[8])) = b(aj)
	d = 17641016
	goto h
i:
	aq = 5
	*B(p.Add(a, k[13])) = b(aq)
	e = 17641028
	goto j
k:
	ax = 3
	*B(p.Add(a, k[18])) = b(ax)
	f = 17641040
	goto l
m:
	aE = 4
	*B(p.Add(a, k[23])) = b(aE)
	F = 17641052
	goto n
o:
	aJ = 4
	*B(p.Add(a, k[26])) = b(aJ)
	G = 17641064
	goto p
q:
	aO = 6
	*B(p.Add(a, k[29])) = b(aO)
	g = 17641076
	goto r
s:
	aV = 9
	*B(p.Add(a, k[34])) = b(aV)
	l = 17641088
	goto t
u:
	a1 = 7
	*B(p.Add(a, k[39])) = b(a1)
	n = 17641100
	goto v
w:
	a8 = 8
	*B(p.Add(a, k[44])) = b(a8)
	K = 17641112
	goto x
y:
	bd = 8
	*B(p.Add(a, k[47])) = b(bd)
	L = 17641124
	goto z
A:
	bi = 3
	*B(p.Add(a, k[50])) = b(bi)
	o = 17641136
	goto B
C:
	bp = 3
	*B(p.Add(a, k[55])) = b(bp)
	q = 17641148
	goto D
E:
	bw = 3
	*B(p.Add(a, k[60])) = b(bw)
	r = 17641160
	goto F
G:
	bD = 3
	*B(p.Add(a, k[65])) = b(bD)
	s = 17641172
	goto H
I:
	bK = 3
	*B(p.Add(a, k[70])) = b(bK)
	t = 17641184
	goto J
K:
	bR = 3
	*B(p.Add(a, k[73])) = b(bR)
	w = 17641196
	goto L
M:
	bY = 3
	*B(p.Add(a, k[78])) = b(bY)
	x = 17641208
	goto N
O:
	b5 = 3
	*B(p.Add(a, k[83])) = b(b5)
	y = 17641220
	goto P
Q:
	cc = 3
	*B(p.Add(a, k[88])) = b(cc)
	z = 17641232
	goto R
S:
	cj = 3
	*B(p.Add(a, k[93])) = b(cj)
	A = 17641244
	goto T
U:
	cq = 3
	*B(p.Add(a, k[98])) = b(cq)
	C = 17641256
	goto V
W:
	cx = 3
	*B(p.Add(a, k[103])) = b(cx)
	D = 17641268
	goto X
}
func Fn9580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, ag, A, B, C, D, l, E, n, F, G, o, H, K j
	var q, L, N, d, O, ah, e, r, P, ai, f, s, Q, aj, g, R i
	var b, t, T, U, V, w, W, c, X, ak, x, Y, Z, aa, ab, h i
	var al, ac, ad, am, ae, y, an, af i
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(z+-67908586878892801) < 18310926899920143615 {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, 0, 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 4))) = 9722255
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 0, 4))) = q
	ag = j(*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))))
	A = z + ag
	L = -1
	if v(A+-67908586878892801) < 18310926899920143615 {
		y = L
		goto a
	}
	B = A + -951868800
	C = 86400
	D = base.I64_div_s(B, C)
	l = B - D*C
	E = 63
	n = l>>(uint(E)%64) + D
	F = 146097
	G = base.I64_div_s(n, F)
	o = n - G*F
	N = base.I32_wrap_i64(o)
	if o < 0 {
		goto c
	}
	d = N
d:
	O = 36524
	ah = base.I32_div_u_s(d, O)
	if u(d+-146096) < u(O) {
		goto e
	}
	e = ah
f:
	r = e*-36524 + d
	P = 1461
	ai = base.I32_div_s(r, P)
	if u(r+-36525) < u(P) {
		goto g
	}
	f = ai
h:
	s = f*-1461 + r
	Q = 365
	aj = base.I32_div_s(s, Q)
	if u(s+-1460) < u(Q) {
		goto i
	}
	g = aj
j:
	R = 31
	H = base.I64_rem_s(n+3, j(7))
	b = g*-365 + s
	if b < R {
		c = 0
		X = b
		goto k
	}
	t = 0
	T = R
	U = b
l:
	V = t + 1
	w = U - T
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(t+i(k[108]))), 0, 1))))
	if W <= w {
		t = V
		T = W
		U = w
		goto l
	}
	c = V
	X = w
k:
	ak = base.B2i32(9 < u(c))
	K = (o>>(uint(E)%64)+G)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ak)
	if v(K+-2147483548) < 18446744069414584320 {
		y = L
		goto a
	}
	x = 0
	if b < 306 {
		goto m
	}
	Y = b + -306
n:
	*I(p.Add(a, v(u(l1))+28)) = Y
	Z = base.I32_wrap_i64(H)
	if H < 0 {
		goto o
	}
	aa = Z
p:
	*I(p.Add(a, v(u(l1))+24)) = aa
	*I(p.Add(a, v(u(l1))+12)) = X + 1
	ab = base.I32_wrap_i64(l)
	if l < 0 {
		goto q
	}
	h = ab
r:
	al = base.I32_div_u_s(h, i(3600))
	*I(p.Add(a, v(u(l1))+8)) = al
	*I(p.Add(a, v(u(l1))+20)) = base.I32_wrap_i64(K) + 100
	ac = 60
	ad = base.I32_div_u_s(h, ac)
	am = base.I32_rem_u_s(ad, ac)
	*I(p.Add(a, v(u(l1))+4)) = am
	if 9 < u(c) {
		goto s
	}
	ae = c
t:
	*I(p.Add(a, v(u(l1))+16)) = ae + 2
	*I(p.Add(a, u(l1))) = h - ad*60
	y = 0
a:
	if -1 < y {
		af = l1
		goto u
	}
b:
	an = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(an+28)), 0, 4))) = 61
	af = 0
u:
	return af
c:
	d = N + 146097
	goto d
e:
	e = 3
	goto f
g:
	f = 24
	goto h
i:
	g = 3
	goto j
m:
	Y = b + base.B2i32(g == x)&(base.B2i32(e == x)|base.B2i32(f != x)) + 59
	goto n
o:
	aa = Z + 7
	goto p
q:
	h = ab + 86400
	goto r
s:
	ae = c + -12
	goto t
}
func Fn16018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bg, d, av, ae, bh, G, bi, bj, bk, aw, bl, ax, bm, bn, bo, bp i
	var bq, s, br, ay, bs, bt, bu, bv, bw, bx, by, bz, bA, H, r, af i
	var az, aA, ag, q, bB, bC, aB, aC, n, aD, aE, aF, K, bD, aG, bE i
	var aH, ah, bF, aI, aJ, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, bY, c, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB i
	var cC, cD, cE, cF, ai, cG, cH, t, cI, cJ, w, cK, o, cL, cM, cN i
	var cO, cP, R, T, l, V, cQ, z, aK, aL, cR, A, aM, W, cS, aj i
	var L, cT, ak, cU, X, cV, N, aN, cW, Y, cX, al, aO, cY, aP, cZ i
	var c0, c1, c2, c3, c4, c5, aQ, am, O, aR, aS, c6, aT, c7, C, D i
	var c8, aU, c9, g, e, da, aV, db, dc, dd, an, x, de, df, dg, dh i
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, E, ds, h, aW, dt, Z i
	var du, aX, aY, aa, P, dv, ao, ab, aZ, dw, ap, aq, dx, ar, a0, dy i
	var a1, dz, a2, dA, a3, a4, dB, a5, a6, a7, dC, dD, dE, dF, dG, dH i
	var dI, dJ, dK, dL, dM, dN, dO, ac, y, a8, dP, as, a9, ba, at, dQ i
	var bb, ad, dR, au, dS, dT, bc, dU i
	var dV, dW, dX, dY, Q, bd, dZ, d0, d1, d2, d3, d4 j
	var be, bf f
	_, _, _, _, _, _, _, _ = bi, bn, bC, cF, de, dh, dJ, dU
	bg = m.G0
	d = bg - 48
	m.G0 = d
	av = 16
	ae = d + av
	bh = m.G0
	G = bh - av
	m.G0 = G
	if ae == 0 {
		goto y
	}
	bi = Fn9092(m, 0, G)
	a = m.M
	dV = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = dV
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	bk = base.I32_div_s(bj, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8))) = base.I64_extend_i32_s(bk)
y:
	m.G0 = G + 16
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	dX = *J(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+12)) = 338
	*I(p.Add(a, v(u(d))+8)) = 515595
	*I(p.Add(a, v(u(d))+4)) = 17822468
	aw = 17822468
	bl = i(*B(p.Add(a, base.MemoryEA(m, 17822468, 0, 1))))
	if bl&15 != 0 {
		goto z
	}
	ax = 0
	bm = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aw, i(4), 4))), base.Ui32(ax), base.Ui32(i(10))))
	if bm == ax {
		goto A
	}
z:
	bn = Fn9547(m, aw, 0)
	a = m.M
A:
	bo = 0
	bp = *I(p.Add(a, base.MemoryEA(m, 0, 17822504, 4)))
	if bp == bo {
		goto c
	}
	bq = *I(p.Add(a, k[109]))
	s = Fn9646(m, d+16, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	ay = Fn16015(m, bq, s)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto B
	}
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bx {
		goto C
	}
	by = *I(p.Add(a, u(s)))
	bz = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
C:
	Q = dX*1000000 + dW
	if ay == 0 {
		goto D
	}
	bA = *I(p.Add(a, k[110]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 20, 4)))
	if H == r {
		goto f
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if H == af {
		goto f
	}
	az = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = af
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4))) = r
	*I(p.Add(a, u(r))) = aA
	*I(p.Add(a, v(u(r))+4)) = H
	*I(p.Add(a, u(H))) = r
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if ag != 0 {
		goto E
	}
D:
	q = Fn9013(m, 432, 9685386)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if q == 0 {
		goto c
	}
	bC = Fn9465(m, q, l0)
	a = m.M
	base.MemoryFill(m, q+344, i(0), i(84))
	bd = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 328, 8))) = bd
	*J(p.Add(a, v(u(q))+320)) = Q
	*J(p.Add(a, v(u(q))+312)) = Q
	aB = 0
	*B(p.Add(a, v(u(q))+308)) = b(aB)
	*I(p.Add(a, v(u(q))+304)) = aB
	*J(p.Add(a, base.MemoryEA(m, v(u(q+336)), 0, 8))) = bd
	aC = 1
	n = q
F:
	if l2 == 0 {
		goto G
	}
	if l1 != 0 {
		goto H
	}
	aG = 0
I:
	bE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 308, 1))) = b(bE)
	*I(p.Add(a, v(u(n))+304)) = aG
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 4)))
	aI = aH
	aJ = aH
J:
	*I(p.Add(a, u(l3))) = aJ
	bG = *I(p.Add(a, v(u(l3))+4))
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, v(u(l3))+8))
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, v(u(l3))+12))
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, v(u(l3))+16))
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, v(u(l3))+20))
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, v(u(l3))+24))
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, v(u(l3))+28))
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(l3))+32))
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, v(u(l3))+36))
	if bO != 0 {
		goto a
	}
	bP = *I(p.Add(a, v(u(l3))+40))
	if bP != 0 {
		goto a
	}
	if aI != 0 {
		goto a
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 4)))
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 68, 4)))
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 72, 4)))
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 76, 4)))
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 80, 4)))
	if bY == 0 {
		goto K
	}
a:
	dZ = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 328, 8)))
	if dZ != 0 {
		goto L
	}
	*J(p.Add(a, v(u(n))+328)) = Q
L:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 336, 8))) = Q
K:
	c = n + 344
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	b0 = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(c))) = bZ + b0
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	b2 = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, v(u(c))+4)) = b1 + b2
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	b4 = *I(p.Add(a, v(u(l3))+8))
	*I(p.Add(a, v(u(c))+8)) = b3 + b4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	b6 = *I(p.Add(a, v(u(l3))+12))
	*I(p.Add(a, v(u(c))+12)) = b5 + b6
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	b8 = *I(p.Add(a, v(u(l3))+16))
	*I(p.Add(a, v(u(c))+16)) = b7 + b8
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	ca = *I(p.Add(a, v(u(l3))+20))
	*I(p.Add(a, v(u(c))+20)) = b9 + ca
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	cc = *I(p.Add(a, v(u(l3))+24))
	*I(p.Add(a, v(u(c))+24)) = cb + cc
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ce = *I(p.Add(a, v(u(l3))+28))
	*I(p.Add(a, v(u(c))+28)) = cd + ce
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	cg = *I(p.Add(a, v(u(l3))+32))
	*I(p.Add(a, v(u(c))+32)) = cf + cg
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	ci = *I(p.Add(a, v(u(l3))+36))
	*I(p.Add(a, v(u(c))+36)) = ch + ci
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	ck = *I(p.Add(a, v(u(l3))+40))
	*I(p.Add(a, v(u(c))+40)) = cj + ck
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	cm = *I(p.Add(a, v(u(l3))+44))
	*I(p.Add(a, v(u(c))+44)) = cl + cm
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	*I(p.Add(a, v(u(c))+48)) = cn + co
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	*I(p.Add(a, v(u(c))+52)) = cp + cq
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	*I(p.Add(a, v(u(c))+56)) = cr + cs
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	*I(p.Add(a, v(u(c))+60)) = ct + cu
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 4)))
	*I(p.Add(a, v(u(c))+64)) = cv + cw
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 68, 4)))
	*I(p.Add(a, v(u(c))+68)) = cx + cy
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 72, 4)))
	*I(p.Add(a, v(u(c))+72)) = cz + cA
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 76, 4)))
	*I(p.Add(a, v(u(c))+76)) = cB + cC
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 80, 4)))
	*I(p.Add(a, v(u(c))+80)) = cD + cE
	if aC == 0 {
		goto c
	}
	cF = 0
	ai = *I(p.Add(a, k[110]))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	cH = *I(p.Add(a, k[111]))
	if u(cG) < u(cH) {
		C = ai
		goto M
	}
	t = *I(p.Add(a, k[109]))
	cI = *I(p.Add(a, v(u(ai))+4))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 8, 4)))
	w = Fn9646(m, d+36, cJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	o = Fn16015(m, t, w)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto N
	}
	if o == 0 {
		goto O
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	T = *I(p.Add(a, u(o)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	V = base.I32_popcnt(l)
	if 1 < u(V) {
		goto P
	}
	z = (l + -1) & R
g:
	aK = *I(p.Add(a, u(t)))
	aL = aK + z<<2
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	A = cR
Q:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if aM != o {
		A = aM
		goto Q
	}
	if A == t+12 {
		goto R
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(V) {
		goto S
	}
	aj = W & (l + -1)
h:
	if aj == z {
		X = T
		goto T
	}
R:
	if T == 0 {
		goto U
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if 1 < u(V) {
		goto V
	}
	ak = L & (l + -1)
i:
	if ak == z {
		N = L
		aN = T
		goto j
	}
U:
	*I(p.Add(a, u(aL))) = 0
	cU = *I(p.Add(a, u(o)))
	X = cU
T:
	if X != 0 {
		goto W
	}
	al = 0
k:
	*I(p.Add(a, u(A))) = al
	aO = 0
	*I(p.Add(a, u(o))) = aO
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	*I(p.Add(a, v(u(t))+20)) = cY + -1
	aP = 1
	*B(p.Add(a, v(u(d))+24)) = b(aP)
	*I(p.Add(a, v(u(d))+16)) = aO
	*I(p.Add(a, v(u(d))+20)) = t + 16
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+20)), 4, 1))))
	if cZ != aP {
		goto l
	}
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 19, 1))))
	if -1 < c0 {
		goto l
	}
	c1 = *I(p.Add(a, v(u(o))+8))
	c2 = *I(p.Add(a, v(u(o))+16))
	Fn9018(m, c1, c2&2147483647)
	a = m.M
l:
	Fn9058(m, o)
	a = m.M
O:
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < c3 {
		goto X
	}
	c4 = *I(p.Add(a, u(w)))
	c5 = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
X:
	aQ = 0
	am = *I(p.Add(a, k[110]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = aR
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	*I(p.Add(a, v(u(am))+8)) = c6 + -1
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, v(u(O))+8)) = aQ
	if aT == aQ {
		goto Y
	}
	Fn9018(m, aT, 432)
	a = m.M
Y:
	Fn9018(m, O, 12)
	a = m.M
	c7 = *I(p.Add(a, k[110]))
	C = c7
M:
	D = Fn9012(m, 12)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = C
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = aU
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = D
	*I(p.Add(a, v(u(C))+4)) = D
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(C))+8)) = c9 + 1
	g = *I(p.Add(a, k[109]))
	e = Fn52206(m, 24, 1040)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	if e != 0 {
		goto Z
	}
	aV = Fn9036(m, 4)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = 9706628
	Fn9040(m, aV, 9706744, 3542)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bc = *I(p.Add(a, v(u(d))+4))
	if bc == 0 {
		goto aa
	}
	dU = Fn9550(m, bc)
	a = m.M
aa:
	m.G0 = d + 48
	return
n:
	ac = *I(p.Add(a, v(u(e))+4))
	y = *I(p.Add(a, v(u(g))+4))
	a8 = base.I32_popcnt(y)
	if 1 < u(a8) {
		goto ab
	}
	as = (y + -1) & ac
o:
	a9 = *I(p.Add(a, u(g)))
	ba = a9 + as<<2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if at != 0 {
		goto ac
	}
	dQ = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, u(e))) = dQ
	*I(p.Add(a, v(u(g))+12)) = e
	*I(p.Add(a, u(ba))) = g + 12
	bb = *I(p.Add(a, u(e)))
	if bb == 0 {
		goto p
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	if 1 < u(a8) {
		goto ad
	}
	au = ad & (y + -1)
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+au<<2)), 0, 4))) = e
p:
	dT = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = dT + 1
	goto c
ae:
	*I(p.Add(a, v(u(d))+16)) = 0
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 1))))
	if dL != 1 {
		goto r
	}
	dM = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < dM {
		goto r
	}
	dN = *I(p.Add(a, v(u(e))+8))
	dO = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, dN, dO&2147483647)
	a = m.M
r:
	Fn9058(m, e)
	a = m.M
	goto c
b:
	dI = i(m.ExcTag)
	d4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	dJ = Fn12971(m, d+4)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto m
	}
	{
		m.ExcTag = u(dI)
		m.ExcVals[0] = v(d4)
		m.ExcPending = 1
	}
m:
	return
B:
	bt = i(m.ExcTag)
	dY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bu {
		goto af
	}
	bv = *I(p.Add(a, u(s)))
	bw = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
af:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(dY)
		m.ExcPending = 1
	}
	goto b
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 320, 8))) = Q
	aC = 0
	n = ag
	goto F
G:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 308, 1))) = b(ah)
	*I(p.Add(a, v(u(n))+304)) = ah
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 4)))
	aI = bF
	aJ = ah
	goto J
H:
	aD = n + 46
	aE = Fn9478(m, l1)
	a = m.M
	aF = 255
	if u(aE) < u(aF) {
		goto ag
	}
	K = aF
ah:
	if K == 0 {
		goto ai
	}
	base.MemoryCopy(m, aD, l1, K)
ai:
	bD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aD+K)), 0, 1))) = b(bD)
	aG = K
	goto I
ag:
	K = aE
	goto ah
N:
	cM = i(m.ExcTag)
	d0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < cN {
		goto aj
	}
	cO = *I(p.Add(a, u(w)))
	cP = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, cO, cP&2147483647)
	a = m.M
aj:
	{
		m.ExcTag = u(cM)
		m.ExcVals[0] = v(d0)
		m.ExcPending = 1
	}
	goto b
P:
	if u(R) < u(l) {
		z = R
		goto g
	}
	cQ = base.I32_rem_u_s(R, l)
	z = cQ
	goto g
j:
	if 1 < u(V) {
		goto ak
	}
	Y = N & (l + -1)
s:
	if Y == z {
		al = aN
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aK+Y<<2)), 0, 4))) = A
	cX = *I(p.Add(a, u(o)))
	al = cX
	goto k
S:
	if u(W) < u(l) {
		aj = W
		goto h
	}
	cS = base.I32_rem_u_s(W, l)
	aj = cS
	goto h
V:
	if u(L) < u(l) {
		ak = L
		goto i
	}
	cT = base.I32_rem_u_s(L, l)
	ak = cT
	goto i
W:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	N = cV
	aN = X
	goto j
ak:
	if u(N) < u(l) {
		Y = N
		goto s
	}
	cW = base.I32_rem_u_s(N, l)
	Y = cW
	goto s
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	dd = 0
	*B(p.Add(a, v(u(d))+24)) = b(dd)
	*I(p.Add(a, v(u(d))+16)) = e
	*I(p.Add(a, v(u(d))+20)) = g + 16
	an = d + 20
	x = e + 8
	de = Fn9646(m, x, n)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = D
am:
	dp = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))) = b(dp)
	dq = Fn12247(m, g, x)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = dq
	E = Fn12247(m, g, x)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = E
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == 0 {
		goto d
	}
	aW = base.I32_popcnt(h)
	if 1 < u(aW) {
		goto an
	}
	Z = (h + -1) & E
t:
	du = *I(p.Add(a, u(g)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(du+Z<<2)), 0, 4)))
	if aX == 0 {
		goto d
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if aY == 0 {
		goto d
	}
	aa = aY
ao:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if P == E {
		goto ap
	}
	if 1 < u(aW) {
		goto aq
	}
	ao = P & (h + -1)
u:
	if ao == Z {
		goto v
	}
d:
	be = *F(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	dB = *I(p.Add(a, v(u(g))+20))
	bf = base.F32_convert_i32_u(dB + 1)
	if h == 0 {
		goto ar
	}
	if base.F32_lt(base.F32_mul(be, base.F32_convert_i32_u(h)), bf) == 0 {
		goto n
	}
ar:
	a5 = h<<1 | (base.B2i32(u(h) < 3) | base.B2i32(h&(h+-1) != 0))
	a6 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(bf, be)))
	if u(a6) < u(a5) {
		goto as
	}
	a7 = a6
at:
	Fn16021(m, g, a7)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto au
	}
	goto n
e:
	dk = i(m.ExcTag)
	d2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 0
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 1))))
	if dl != 1 {
		goto w
	}
	dm = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < dm {
		goto w
	}
	dn = *I(p.Add(a, v(u(e))+8))
	do = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, dn, do&2147483647)
	a = m.M
w:
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(d2)
		m.ExcPending = 1
	}
	goto b
al:
	dg = i(m.ExcTag)
	d1 = j(m.ExcVals[0])
	m.ExcPending = 0
	if dg != 0 {
		m.ExcPending = 1
		goto e
	}
	m.G0 = d
	dh = Fn9042(m, i(d1))
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto e
	}
	Fn9043(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto e
	}
	goto am
an:
	if u(E) < u(h) {
		Z = E
		goto t
	}
	dt = base.I32_rem_u_s(E, h)
	Z = dt
	goto t
v:
	a4 = *I(p.Add(a, u(aa)))
	if a4 != 0 {
		aa = a4
		goto ao
	}
	goto d
ap:
	ab = aa + 8
	aZ = 0
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	if ap < aZ {
		goto av
	}
	aq = ap
aw:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if ar < 0 {
		goto ax
	}
	a0 = ar
ay:
	if aq != a0 {
		a3 = aZ
		goto az
	}
	dy = *I(p.Add(a, u(ab)))
	if ap < 0 {
		goto aA
	}
	a1 = ab
aB:
	dz = *I(p.Add(a, u(x)))
	if ar < 0 {
		goto aC
	}
	a2 = x
aD:
	dA = Fn9463(m, a1, a2, aq)
	a = m.M
	a3 = base.B2i32(dA == 0)
az:
	if a3 != 0 {
		goto ae
	}
	goto v
aq:
	if u(P) < u(h) {
		ao = P
		goto u
	}
	dv = base.I32_rem_u_s(P, h)
	ao = dv
	goto u
av:
	aq = dw
	goto aw
ax:
	a0 = dx
	goto ay
aA:
	a1 = dy
	goto aB
aC:
	a2 = dz
	goto aD
au:
	dD = i(m.ExcTag)
	d3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 0
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 1))))
	if dE != 1 {
		goto x
	}
	dF = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < dF {
		goto x
	}
	dG = *I(p.Add(a, v(u(e))+8))
	dH = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, dG, dH&2147483647)
	a = m.M
x:
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(dD)
		m.ExcVals[0] = v(d3)
		m.ExcPending = 1
	}
	goto b
as:
	a7 = a5
	goto at
ab:
	if u(ac) < u(y) {
		as = ac
		goto o
	}
	dP = base.I32_rem_u_s(ac, y)
	as = dP
	goto o
ac:
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(e))) = dS
	*I(p.Add(a, u(at))) = e
	goto p
ad:
	if u(ad) < u(y) {
		au = ad
		goto q
	}
	dR = base.I32_rem_u_s(ad, y)
	au = dR
	goto q
}
func Fn23545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bt, r, ad, ae, f, af, e, x, bu, y, bv, ag, bw, z, bx, ah i
	var ai, aj, b, ak, al, by, A, bz, am, bA, s, B, bB, an, bC, C i
	var bD, ao, bE, E, bF, ap, g, bG, F, bH, aq, bI, G, bJ, ar, bK i
	var H, bL, as, bM, K, bN, at, au, av, h, k, bO, L, bP, aw, bQ i
	var N, bR, ax, bS, O, bT, ay, bU, P, bV, az, aA, aB, bW, Q, bX i
	var aC, bY, R, bZ, aD, b0, S, b1, aE, b2, T, b3, aF, b4, U, b5 i
	var aG, b6, V, b7, aH, b8, W, b9, aI, ca, X, cb, aJ, t, aK, aL i
	var aM, Y, aN, l, n, aO, aP, aQ, aR, aS, c i
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr j
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH j
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aT, cW j
	var aU, cX j
	var aV, w, Z, aW, cY, o, cZ, q, aX, aa, ab, aY, c0, aZ, c1, a0 d
	var a1, c2, a2, c3, a3, a4, c4, a5, c5, a6, a7, c6, a8, c7, a9, ba d
	var c8, bb, c9, bc, bd, da, be, db, bf, bg, dc, bh, dd, bi, bj, de d
	var bk, df, bl, bm, dg, bn, dh, bo, bp, di, bq, dj, br, ac, bs d
	bt = m.G0
	r = bt - 16
	m.G0 = r
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cc | 2199023255552
	ad = 1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if ae == 0 {
		c = ad
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	if u(f) < 3 {
		c = ad
		goto b
	}
	aV = d(1.7976931348623157e+308)
	af = 0
	e = af
	w = aV
	x = af
	Z = aV
f:
	cd = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cd | 2199023255552
	bu = *I(p.Add(a, v(u(l0))+28))
	y = Fn23546(m, bu, e)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	*J(p.Add(a, v(u(y))+16)) = ce | 2199023255552
	aW = d(0)
	ag = *I(p.Add(a, v(u(y))+8))
	if ag == 0 {
		o = aW
		goto g
	}
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	o = cY
g:
	cf = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cf | 2199023255552
	bw = *I(p.Add(a, v(u(l0))+28))
	z = Fn23546(m, bw, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	*J(p.Add(a, v(u(z))+16)) = cg | 2199023255552
	ah = *I(p.Add(a, v(u(z))+8))
	if ah == 0 {
		q = aW
		goto h
	}
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	q = cZ
h:
	if e != 0 {
		goto i
	}
	aa = o
	b = x
	ab = q
d:
	ak = e + 1
	if f != ak {
		e = ak
		w = aa
		x = b
		Z = ab
		goto f
	}
	al = 1
	if b != 0 {
		goto j
	}
	ch = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = ch | 2199023255552
	by = *I(p.Add(a, v(u(l0))+28))
	A = Fn23546(m, by, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*J(p.Add(a, v(u(A))+16)) = ci | 2199023255552
	aY = d(0)
	am = *I(p.Add(a, v(u(A))+8))
	if am == 0 {
		aZ = aY
		goto k
	}
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	aZ = c0
k:
	cj = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cj | 2199023255552
	bA = *I(p.Add(a, v(u(l0))+28))
	s = f + -1
	B = Fn23546(m, bA, s)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 8)))
	*J(p.Add(a, v(u(B))+16)) = ck | 2199023255552
	an = *I(p.Add(a, v(u(B))+8))
	if an == 0 {
		a0 = aY
		goto l
	}
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	a0 = c1
l:
	if base.F64_ne(aZ, a0) != 0 {
		h = s
		goto c
	}
	cl = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cl | 2199023255552
	bC = *I(p.Add(a, v(u(l0))+28))
	C = Fn23546(m, bC, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	*J(p.Add(a, v(u(C))+16)) = cm | 2199023255552
	a1 = d(0)
	ao = *I(p.Add(a, v(u(C))+8))
	if ao == 0 {
		a2 = a1
		goto m
	}
	c2 = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	a2 = c2
m:
	cn = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cn | 2199023255552
	bE = *I(p.Add(a, v(u(l0))+28))
	E = Fn23546(m, bE, s)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	*J(p.Add(a, v(u(E))+16)) = co | 2199023255552
	ap = *I(p.Add(a, v(u(E))+8))
	if ap == 0 {
		a3 = a1
		goto n
	}
	c3 = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	a3 = c3
n:
	if base.F64_ne(a2, a3) != 0 {
		h = s
		goto c
	}
	g = f + -2
o:
	cp = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cp | 2199023255552
	bG = *I(p.Add(a, v(u(l0))+28))
	F = Fn23546(m, bG, g)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	*J(p.Add(a, v(u(F))+16)) = cq | 2199023255552
	a4 = d(0)
	aq = *I(p.Add(a, v(u(F))+8))
	if aq == 0 {
		a5 = a4
		goto p
	}
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	a5 = c4
p:
	cr = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cr | 2199023255552
	bI = *I(p.Add(a, v(u(l0))+28))
	G = Fn23546(m, bI, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	*J(p.Add(a, v(u(G))+16)) = cs | 2199023255552
	ar = *I(p.Add(a, v(u(G))+8))
	if ar == 0 {
		a6 = a4
		goto q
	}
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	a6 = c5
q:
	if base.F64_ne(a5, a6) != 0 {
		h = g
		goto c
	}
	ct = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = ct | 2199023255552
	bK = *I(p.Add(a, v(u(l0))+28))
	H = Fn23546(m, bK, g)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 8)))
	*J(p.Add(a, v(u(H))+16)) = cu | 2199023255552
	a7 = d(0)
	as = *I(p.Add(a, v(u(H))+8))
	if as == 0 {
		a8 = a7
		goto r
	}
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 8)))
	a8 = c6
r:
	cv = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cv | 2199023255552
	bM = *I(p.Add(a, v(u(l0))+28))
	K = Fn23546(m, bM, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	*J(p.Add(a, v(u(K))+16)) = cw | 2199023255552
	at = *I(p.Add(a, v(u(K))+8))
	if at == 0 {
		a9 = a7
		goto s
	}
	c7 = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 8)))
	a9 = c7
s:
	if base.F64_ne(a8, a9) != 0 {
		h = g
		goto c
	}
	au = -1
	av = g + au
	if av != au {
		g = av
		goto o
	}
	c = al
b:
	m.G0 = r + 16
	return c
a:
	return 0
i:
	if base.F64_lt(o, w) != 0 {
		aa = o
		b = e
		ab = q
		goto d
	}
	ai = base.F64_eq(o, w) & base.F64_lt(q, Z)
	if ai != 0 {
		goto t
	}
	aj = x
u:
	if ai != 0 {
		goto v
	}
	aX = Z
w:
	aa = w
	b = aj
	ab = aX
	goto d
t:
	aj = e
	goto u
v:
	aX = q
	goto w
c:
	k = b + 1
x:
	cx = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cx | 2199023255552
	bO = *I(p.Add(a, v(u(l0))+28))
	L = Fn23546(m, bO, k)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*J(p.Add(a, v(u(L))+16)) = cy | 2199023255552
	ba = d(0)
	aw = *I(p.Add(a, v(u(L))+8))
	if aw == 0 {
		bb = ba
		goto y
	}
	c8 = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	bb = c8
y:
	cz = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cz | 2199023255552
	bQ = *I(p.Add(a, v(u(l0))+28))
	N = Fn23546(m, bQ, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*J(p.Add(a, v(u(N))+16)) = cA | 2199023255552
	ax = *I(p.Add(a, v(u(N))+8))
	if ax == 0 {
		bc = ba
		goto z
	}
	c9 = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	bc = c9
z:
	if base.F64_ne(bb, bc) != 0 {
		goto e
	}
	cB = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cB | 2199023255552
	bS = *I(p.Add(a, v(u(l0))+28))
	O = Fn23546(m, bS, k)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	*J(p.Add(a, v(u(O))+16)) = cC | 2199023255552
	bd = d(0)
	ay = *I(p.Add(a, v(u(O))+8))
	if ay == 0 {
		be = bd
		goto A
	}
	da = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8)))
	be = da
A:
	cD = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cD | 2199023255552
	bU = *I(p.Add(a, v(u(l0))+28))
	P = Fn23546(m, bU, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	*J(p.Add(a, v(u(P))+16)) = cE | 2199023255552
	az = *I(p.Add(a, v(u(P))+8))
	if az == 0 {
		bf = bd
		goto B
	}
	db = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 8)))
	bf = db
B:
	if base.F64_ne(be, bf) != 0 {
		goto e
	}
	aA = 1
	aB = k + aA
	if f != aB {
		k = aB
		goto x
	}
	c = aA
	goto b
j:
	if b == f+-1 {
		c = al
		goto b
	}
	h = b + -1
	goto c
C:
	cF = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cF | 2199023255552
	bW = *I(p.Add(a, v(u(l0))+28))
	Q = Fn23546(m, bW, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	*J(p.Add(a, v(u(Q))+16)) = cG | 2199023255552
	bg = d(0)
	aC = *I(p.Add(a, v(u(Q))+8))
	if aC == 0 {
		bh = bg
		goto D
	}
	dc = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	bh = dc
D:
	cH = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cH | 2199023255552
	bY = *I(p.Add(a, v(u(l0))+28))
	R = Fn23546(m, bY, h)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	*J(p.Add(a, v(u(R))+16)) = cI | 2199023255552
	aD = *I(p.Add(a, v(u(R))+8))
	if aD == 0 {
		bi = bg
		goto E
	}
	dd = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	bi = dd
E:
	cJ = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cJ | 2199023255552
	b0 = *I(p.Add(a, v(u(l0))+28))
	S = Fn23546(m, b0, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 8)))
	*J(p.Add(a, v(u(S))+16)) = cK | 2199023255552
	bj = d(0)
	aE = *I(p.Add(a, v(u(S))+8))
	if aE == 0 {
		bk = bj
		goto F
	}
	de = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8)))
	bk = de
F:
	cL = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cL | 2199023255552
	b2 = *I(p.Add(a, v(u(l0))+28))
	T = Fn23546(m, b2, h)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 8)))
	*J(p.Add(a, v(u(T))+16)) = cM | 2199023255552
	aF = *I(p.Add(a, v(u(T))+8))
	if aF == 0 {
		bl = bj
		goto G
	}
	df = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 8)))
	bl = df
G:
	cN = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cN | 2199023255552
	b4 = *I(p.Add(a, v(u(l0))+28))
	U = Fn23546(m, b4, k)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	*J(p.Add(a, v(u(U))+16)) = cO | 2199023255552
	bm = d(0)
	aG = *I(p.Add(a, v(u(U))+8))
	if aG == 0 {
		bn = bm
		goto H
	}
	dg = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	bn = dg
H:
	cP = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cP | 2199023255552
	b6 = *I(p.Add(a, v(u(l0))+28))
	V = Fn23546(m, b6, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	*J(p.Add(a, v(u(V))+16)) = cQ | 2199023255552
	aH = *I(p.Add(a, v(u(V))+8))
	if aH == 0 {
		bo = bm
		goto I
	}
	dh = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	bo = dh
I:
	cR = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cR | 2199023255552
	b8 = *I(p.Add(a, v(u(l0))+28))
	W = Fn23546(m, b8, k)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 8)))
	*J(p.Add(a, v(u(W))+16)) = cS | 2199023255552
	bp = d(0)
	aI = *I(p.Add(a, v(u(W))+8))
	if aI == 0 {
		bq = bp
		goto J
	}
	di = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 8)))
	bq = di
J:
	cT = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cT | 2199023255552
	ca = *I(p.Add(a, v(u(l0))+28))
	X = Fn23546(m, ca, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	*J(p.Add(a, v(u(X))+16)) = cU | 2199023255552
	aJ = *I(p.Add(a, v(u(X))+8))
	if aJ == 0 {
		br = bp
		goto K
	}
	dj = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 8)))
	br = dj
K:
	ac = base.F64_sub(base.F64_mul(base.F64_sub(bh, bi), base.F64_sub(bq, br)), base.F64_mul(base.F64_sub(bn, bo), base.F64_sub(bk, bl)))
	if base.F64_eq(ac, d(0)) != 0 {
		c = 1
		goto b
	}
	t = 0
	bs = d(0)
	if l1 != 0 {
		goto L
	}
	aK = base.F64_gt(ac, bs)
M:
	if aK != 1 {
		c = t
		goto b
	}
	aL = *I(p.Add(a, v(u(l0))+8))
	cV = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cV | 2199023255552
	aM = *I(p.Add(a, v(u(l0))+28))
	if aM == 0 {
		c = t
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 4)))
	if u(Y) < 2 {
		c = t
		goto b
	}
	aN = 4
	l = aL + aN
	n = Y<<(uint(aN)%32) + aL + -12
	aO = i(u(Y) >> 1)
N:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l))) = cW
	aP = 8
	aQ = l + aP
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	aR = n + aP
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	*J(p.Add(a, u(aQ))) = cX
	*J(p.Add(a, u(aR))) = aU
	*J(p.Add(a, u(n))) = aT
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = aT
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = aU
	aS = aO + -1
	if aS != 0 {
		l = l + 16
		n = n + -16
		aO = aS
		goto N
	}
	c = t
	goto b
e:
	goto C
L:
	aK = base.F64_lt(ac, bs)
	goto M
}
func Fn25891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, aa, b, q, s, ab, t, ac, ad, ae, af, c, ag, w, ah, x i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, d, as, y, at, z, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, A, aM, aN, e, aO, B, aP, C, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1, D, a2, f, a3, a4, a5, g, a6, E, a7, F i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, G, bi, bj, bk, bl, bm i
	var bn, bo, H, K, bp, bq, h, br, L, bs, N, bt, bu, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, O, bK, bL, k i
	var bM, P, bN, Q, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, b1, R, b2, b3, l, b4, T, b5, U, b6, b7, b8, b9, ca, cb i
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr i
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, V, cF, cG i
	var n, cH, W, cI, X, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT i
	var cU, o, cV, Y, cW, Z, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 i
	var c7, c8, c9, da, db, dc, dd, de, df i
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ai, as, au, aA, aC, aE, aG, aI, aK, aO, aQ, a0, a6, a8, br
	_, _, _, _, _, _, _, _, _, _ = bt, bM, bO, b4, b6, cg, cH, cJ, cV, cX
	r = 0
	aa = m.G0
	b = aa - 128
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = r
	q = r
k:
	if q < l2<<1 {
		goto l
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch s {
	case 0:
		goto e
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	}
	switch s + -100 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto e
	default:
	}
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if A == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = A
	Fn18676(m, b+116, 558312, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	aO = base.B2i32(e < 0)
	if e < 0 {
		goto s
	}
	B = b + 116
t:
	aP = *I(p.Add(a, v(u(b))+120))
	if e < 0 {
		goto u
	}
	C = e
v:
	aQ = Fn7953(m, l0, B, C)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto w
	}
	aW = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < aW {
		goto f
	}
	aX = *I(p.Add(a, v(u(b))+116))
	aY = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
f:
	aZ = *I(p.Add(a, u(l1)))
	if aZ != 102 {
		goto x
	}
	a0 = Fn7953(m, l0, 9331293, 13)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	f = D
y:
	if f == D+a2<<2 {
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25891(m, b+116, a3, l2+1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	a6 = base.B2i32(g < 0)
	if g < 0 {
		goto z
	}
	E = b + 116
A:
	a7 = *I(p.Add(a, v(u(b))+120))
	if g < 0 {
		goto B
	}
	F = g
C:
	a8 = Fn7953(m, l0, E, F)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto D
	}
	be = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < be {
		goto E
	}
	bf = *I(p.Add(a, v(u(b))+116))
	bg = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
E:
	f = f + 4
	goto y
b:
	m.G0 = b + 128
	return
F:
	dd = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < dd {
		goto b
	}
	de = *I(p.Add(a, v(u(b))+116))
	df = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, de, df&2147483647)
	a = m.M
	goto b
G:
	da = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < da {
		goto b
	}
	db = *I(p.Add(a, v(u(b))+116))
	dc = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, db, dc&2147483647)
	a = m.M
	goto b
H:
	c7 = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < c7 {
		goto b
	}
	c8 = *I(p.Add(a, v(u(b))+116))
	c9 = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, c8, c9&2147483647)
	a = m.M
	goto b
a:
	c3 = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < c4 {
		goto I
	}
	c5 = *I(p.Add(a, u(l0)))
	c6 = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, c5, c6&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(c3)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	return
p:
	aK = Fn7953(m, l0, 287624, 17)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
n:
	aI = Fn7953(m, l0, 287432, 10)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
o:
	aG = Fn7953(m, l0, 287457, 10)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
m:
	aE = Fn7953(m, l0, 287612, 11)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
r:
	aC = Fn7953(m, l0, 559569, 36)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
e:
	aA = Fn7953(m, l0, 287653, 12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
q:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if t == 0 {
		goto J
	}
	ac = *I(p.Add(a, v(u(l1))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = t
	*I(p.Add(a, v(u(b))+80)) = ad
	Fn18676(m, b+116, 1573483, b+80)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	ag = base.B2i32(c < 0)
	if c < 0 {
		goto K
	}
	w = b + 116
L:
	ah = *I(p.Add(a, v(u(b))+120))
	if c < 0 {
		goto M
	}
	x = c
N:
	ai = Fn7953(m, l0, w, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto O
	}
	goto F
l:
	Fn7959(m, l0, 32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = q + 1
	goto k
J:
	ao = *I(p.Add(a, v(u(l1))+24))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = ap
	Fn18676(m, b+116, 1562836, b+64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	as = base.B2i32(d < 0)
	if d < 0 {
		goto P
	}
	y = b + 116
Q:
	at = *I(p.Add(a, v(u(b))+120))
	if d < 0 {
		goto R
	}
	z = d
S:
	au = Fn7953(m, l0, y, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto T
	}
	goto G
O:
	ak = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	if -1 < al {
		goto U
	}
	am = *I(p.Add(a, v(u(b))+116))
	an = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, am, an&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
K:
	w = af
	goto L
M:
	x = ah
	goto N
T:
	aw = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	if -1 < ax {
		goto V
	}
	ay = *I(p.Add(a, v(u(b))+116))
	az = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, ay, az&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto a
P:
	y = ar
	goto Q
R:
	z = at
	goto S
w:
	aS = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	if -1 < aT {
		goto W
	}
	aU = *I(p.Add(a, v(u(b))+116))
	aV = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto a
s:
	B = aN
	goto t
u:
	C = aP
	goto v
x:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if bh == 0 {
		goto X
	}
	G = l1 + 72
	bi = *I(p.Add(a, v(u(l1))+64))
	if bi == 0 {
		goto Y
	}
	Fn25919(m, b+104, G)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	Fn25905(m, b+92, l1+56)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto g
	}
	bn = *I(p.Add(a, v(u(b))+92))
	bo = i(*S(p.Add(a, v(u(b))+103)))
	if bo < 0 {
		goto Z
	}
	H = b + 92
aa:
	*I(p.Add(a, v(u(b))+36)) = H
	if bl < 0 {
		goto ab
	}
	K = b + 104
ac:
	*I(p.Add(a, v(u(b))+32)) = K
	Fn18676(m, b+116, 1422564, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto h
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	br = base.B2i32(h < 0)
	if h < 0 {
		goto ad
	}
	L = b + 116
ae:
	bs = *I(p.Add(a, v(u(b))+120))
	if h < 0 {
		goto af
	}
	N = h
ag:
	bt = Fn7953(m, l0, L, N)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto ah
	}
	cu = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < cu {
		goto ai
	}
	cv = *I(p.Add(a, v(u(b))+116))
	cw = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, cv, cw&2147483647)
	a = m.M
ai:
	cx = i(*S(p.Add(a, v(u(b))+103)))
	if -1 < cx {
		goto aj
	}
	cy = *I(p.Add(a, v(u(b))+92))
	cz = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, cy, cz&2147483647)
	a = m.M
aj:
	cA = i(*S(p.Add(a, v(u(b))+115)))
	if -1 < cA {
		goto d
	}
	cB = *I(p.Add(a, v(u(b))+104))
	cC = *I(p.Add(a, v(u(b))+112))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
d:
	Fn7959(m, l0, 10)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *I(p.Add(a, v(u(l1))+32))
	V = l2 + 1
	Fn25891(m, b+116, cE, V)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	cH = base.B2i32(n < 0)
	if n < 0 {
		goto ak
	}
	W = b + 116
al:
	cI = *I(p.Add(a, v(u(b))+120))
	if n < 0 {
		goto am
	}
	X = n
an:
	cJ = Fn7953(m, l0, W, X)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto ao
	}
	cP = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < cP {
		goto ap
	}
	cQ = *I(p.Add(a, v(u(b))+116))
	cR = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, cQ, cR&2147483647)
	a = m.M
ap:
	cS = *I(p.Add(a, v(u(l1))+36))
	Fn25891(m, b+116, cS, V)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *I(p.Add(a, v(u(b))+116))
	o = i(*S(p.Add(a, v(u(b))+127)))
	cV = base.B2i32(o < 0)
	if o < 0 {
		goto aq
	}
	Y = b + 116
ar:
	cW = *I(p.Add(a, v(u(b))+120))
	if o < 0 {
		goto as
	}
	Z = o
at:
	cX = Fn7953(m, l0, Y, Z)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto au
	}
	goto H
D:
	ba = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	if -1 < bb {
		goto av
	}
	bc = *I(p.Add(a, v(u(b))+116))
	bd = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
av:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto a
z:
	E = a5
	goto A
B:
	F = a7
	goto C
aw:
	co = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < co {
		goto ax
	}
	cp = *I(p.Add(a, v(u(b))+116))
	cq = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, cp, cq&2147483647)
	a = m.M
ax:
	cr = i(*S(p.Add(a, v(u(b))+115)))
	if -1 < cr {
		goto d
	}
	cs = *I(p.Add(a, v(u(b))+104))
	ct = *I(p.Add(a, v(u(b))+112))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
	goto d
X:
	bY = *I(p.Add(a, v(u(l1))+64))
	if bY == 0 {
		goto ay
	}
	Fn25905(m, b+104, l1+56)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	if b1 < 0 {
		goto az
	}
	R = b + 104
aA:
	*I(p.Add(a, u(b))) = R
	Fn18676(m, b+116, 1422535, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto i
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	b4 = base.B2i32(l < 0)
	if l < 0 {
		goto aB
	}
	T = b + 116
aC:
	b5 = *I(p.Add(a, v(u(b))+120))
	if l < 0 {
		goto aD
	}
	U = l
aE:
	b6 = Fn7953(m, l0, T, U)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto aF
	}
	ci = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < ci {
		goto aG
	}
	cj = *I(p.Add(a, v(u(b))+116))
	ck = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
aG:
	cl = i(*S(p.Add(a, v(u(b))+115)))
	if -1 < cl {
		goto d
	}
	cm = *I(p.Add(a, v(u(b))+104))
	cn = *I(p.Add(a, v(u(b))+112))
	Fn9018(m, cm, cn&2147483647)
	a = m.M
	goto d
Y:
	Fn25919(m, b+104, G)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	if bJ < 0 {
		goto aH
	}
	O = b + 104
aI:
	*I(p.Add(a, v(u(b))+16)) = O
	Fn18676(m, b+116, 1422508, b+16)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto j
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	bM = base.B2i32(k < 0)
	if k < 0 {
		goto aJ
	}
	P = b + 116
aK:
	bN = *I(p.Add(a, v(u(b))+120))
	if k < 0 {
		goto aL
	}
	Q = k
aM:
	bO = Fn7953(m, l0, P, Q)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto aN
	}
	goto aw
g:
	bD = i(m.ExcTag)
	dm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	if -1 < bE {
		goto aO
	}
	bF = *I(p.Add(a, v(u(b))+104))
	bG = *I(p.Add(a, v(u(b))+112))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
aO:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(dm)
		m.ExcPending = 1
	}
	goto a
Z:
	H = bn
	goto aa
ab:
	K = bk
	goto ac
h:
	bz = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 103, 1))))
	if -1 < bA {
		goto aP
	}
	bB = *I(p.Add(a, v(u(b))+92))
	bC = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
aP:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
	goto g
ah:
	bv = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	if -1 < bw {
		goto aQ
	}
	bx = *I(p.Add(a, v(u(b))+116))
	by = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, bx, by&2147483647)
	a = m.M
aQ:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto h
ad:
	L = bq
	goto ae
af:
	N = bs
	goto ag
aH:
	O = bI
	goto aI
j:
	bU = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	if -1 < bV {
		goto aR
	}
	bW = *I(p.Add(a, v(u(b))+104))
	bX = *I(p.Add(a, v(u(b))+112))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
aR:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto a
aN:
	bQ = i(m.ExcTag)
	dn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	if -1 < bR {
		goto aS
	}
	bS = *I(p.Add(a, v(u(b))+116))
	bT = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
aS:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(dn)
		m.ExcPending = 1
	}
	goto j
aJ:
	P = bL
	goto aK
aL:
	Q = bN
	goto aM
ay:
	cg = Fn7953(m, l0, 1418411, 21)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto d
az:
	R = b0
	goto aA
i:
	cc = i(m.ExcTag)
	dq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	if -1 < cd {
		goto aT
	}
	ce = *I(p.Add(a, v(u(b))+104))
	cf = *I(p.Add(a, v(u(b))+112))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
aT:
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(dq)
		m.ExcPending = 1
	}
	goto a
aF:
	b8 = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	if -1 < b9 {
		goto aU
	}
	ca = *I(p.Add(a, v(u(b))+116))
	cb = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
aU:
	{
		m.ExcTag = u(b8)
		m.ExcVals[0] = v(dp)
		m.ExcPending = 1
	}
	goto i
aB:
	T = b3
	goto aC
aD:
	U = b5
	goto aE
ao:
	cL = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cM = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	if -1 < cM {
		goto aV
	}
	cN = *I(p.Add(a, v(u(b))+116))
	cO = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, cN, cO&2147483647)
	a = m.M
aV:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto a
ak:
	W = cG
	goto al
am:
	X = cI
	goto an
au:
	cZ = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 127, 1))))
	if -1 < c0 {
		goto aW
	}
	c1 = *I(p.Add(a, v(u(b))+116))
	c2 = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, c1, c2&2147483647)
	a = m.M
aW:
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto a
aq:
	Y = cU
	goto ar
as:
	Z = cW
	goto at
}
func Fn26367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, aK, c, W, s, y, aL, X, aM, aN, aO, aP, aQ, Y, aR, aS i
	var aT, z, aU, d, aV, aW, aX, Z, aY, aZ, a0, a1, a2, aa, a3, a4 i
	var a5, ab, a6, a7, a8, q, a9, ba, bb, bc, bd, be, ac, bf, bg, bh i
	var bi, bj, bk, ad, bl, ae, bm, af, bn, bo, bp, E, bq, br, bs, bt i
	var bu, ag, bv, ah, bw, bx, h, by, r, ai, bz, bA, bB, bC, aj, bD i
	var bE, bF, bG, ak, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, al i
	var bS, am, bT, bU, bV, bW, bX, A, an, bY, bZ, F, C, ao, G, b0 i
	var ap, b1, aq, ar, b2, b3, b4, b5, b6, b7, as, b8, b9, at, ca, cb i
	var cc, cd, ce, au, H, cf, cg, ch, ci, cj, av, ck, cl, cm, cn, co i
	var cp, aw, cq, cr, cs, ct, ax, K, cu, cv, cw, cx, cy, cz, L, cA i
	var cB, n, cC, cD, cE, cF, t, ay, cG, az, cH, cI, cJ, cK, cL, cM i
	var w, cN, aA, cO, aB, l, cP, cQ, cR, cS, cT, cU, cV, cW, aC, cX i
	var cY, cZ, c0, aD, N, c1, c2, c3, c4, c5, c6, aE, c7, O, c8, c9 i
	var P, da, db, f, dc, dd, de, df, x, dg, dh, di, dj, D, dk, dl i
	var dm, dn, do, dp, dq, dr, o, ds, Q, dt, R i
	var aF, T, e, du, dv, aG, aH, dw, dx, dy, dz, aI, dA, g, dB, dC j
	var aJ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ba, bc, bh, bj, bo, bt, bx, bz, bC, bF, bI, bN, bU, bV, b2, cd
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cn, cA, cD, cI, cN, c3, c5, c8, dd, di, dk, do, dq
	V = 0
	aF = 0
	aK = m.G0
	c = aK - 5600
	m.G0 = c
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 5596, 4))) = V
	*I(p.Add(a, v(u(c))+v(k[112]))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[113]))), 0, 4))) = V
	*J(p.Add(a, v(u(c))+v(k[114]))) = aF
	W = 289209
	s = Fn15140(m, c+4376, 305464, 5, W, 6, W, 11)
	a = m.M
	y = 0
	aL = i(*B(p.Add(a, base.MemoryEA(m, 0, 17820752, 1))))
	if aL != 0 {
		goto q
	}
	X = 0
	aM = Fn15133(m, l1, 8, s, X, 1, X)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto r
	}
	if aM != 0 {
		L = y
		goto e
	}
q:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4)))
	aP = Fn23148(m, l1, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto s
	}
	if aP != 0 {
		L = y
		goto e
	}
	Y = 0
	aR = *I(p.Add(a, v(u(l1))+1500))
	aS = Fn23878(m, l1, 0, 1, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto t
	}
	if aS != 0 {
		L = Y
		goto e
	}
	e = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = e&-524545 | 524288
	z = *I(p.Add(a, v(u(l1))+1028))
	*I(p.Add(a, v(u(c))+v(k[115]))) = z
	base.MemoryFill(m, c+4332, i(0), i(40))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 184, 4)))
	*I(p.Add(a, v(u(c))+v(k[116]))) = aU
	*I(p.Add(a, v(u(z))+184)) = c + 4328
	d = Fn23976(m, l1, s, 11, 2048)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		f = z
		g = e
		goto a
	}
	if d == 0 {
		goto u
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 32, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 224, 4)))
	if Z == 0 {
		goto j
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	a0 = m.T0[Z].(func(*base.Module, i, i, i) i)(m, aY, aZ, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		f = d
		g = e
		goto a
	}
	if a0 != 0 {
		goto j
	}
	a2 = *I(p.Add(a, v(u(d))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 32, 4)))
	if aa != 0 {
		goto v
	}
	q = 842672
w:
	du = *J(p.Add(a, v(u(s))+12))
	*J(p.Add(a, v(u(c))+132)) = du
	*I(p.Add(a, v(u(c))+128)) = q
	Fn52178(m, 1726, 0, c+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		f = q
		g = e
		goto a
	}
	ba = Fn28317(m, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		f = q
		g = e
		goto a
	}
	bc = Fn28314(m, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		f = q
		g = e
		goto a
	}
	Fn23920(m, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		f = q
		g = e
		goto a
	}
u:
	D = 1
k:
	dk = Fn46843(m, c+4328)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto d
	}
	*J(p.Add(a, v(u(l1))+1440)) = e
	dm = i(*S(p.Add(a, v(u(c))+v(k[117]))))
	if -1 < dm {
		goto x
	}
	dn = *I(p.Add(a, v(u(c))+v(k[114])))
	Fn9058(m, dn)
	a = m.M
	do = Fn46335(m, c+5592)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto d
	}
	if D != 0 {
		goto f
	}
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 4)))
	if 2 <= u(ds+-3) {
		goto z
	}
	R = 0
l:
	m.G0 = c + 5600
	return R
f:
	R = 1
	goto l
c:
	dg = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(x) {
		goto A
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5576, 4)))
	Fn9058(m, dh)
	a = m.M
A:
	di = Fn46335(m, c+5592)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto d
	}
	{
		m.ExcTag = u(dg)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
d:
	return 0
a:
	dc = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dd = Fn46843(m, c+4328)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		x = f
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8))) = g
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5587, 1))))
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	x = df
	goto c
g:
	c8 = Fn9550(m, 17906024)
	a = m.M
	if O != 0 {
		P = 1
		goto B
	}
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6324, 1))))
	P = c9
B:
	da = Fn26350(m, l1, P&1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		f = P
		g = e
		goto a
	}
	D = da
	goto k
b:
	O = 1
	goto g
h:
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6324, 1))))
	if (cL^-1)&as&1 != 0 {
		goto C
	}
	O = 0
	goto g
m:
	n = c + 160
	cC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(cC)
	cD = Fn9475(m, 1, n, 512)
	a = m.M
	cE = i(*B(p.Add(a, u(n))))
	if cE == 0 {
		goto D
	}
	cF = Fn9471(m, n, 276951)
	a = m.M
	if cF != 0 {
		goto n
	}
D:
	t = 0
E:
	ay = n + t
	if 511 == t {
		goto F
	}
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[118]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(cG)
	az = t + 1
	if az != 14 {
		t = az
		goto E
	}
n:
	*I(p.Add(a, v(u(c))+64)) = n
	cI = Fn9423(m, c+672, 546, 10809408, c+64)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		f = n
		g = e
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = r
	*I(p.Add(a, v(u(c))+52)) = c + 672
	Fn26366(m, 2, 13239, c+48)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		f = n
		g = e
		goto a
	}
	goto b
G:
	if base.I32_wrap_i64(aH)&1 == 0 {
		goto H
	}
	dy = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = dy | 262144
H:
	if cx == 0 {
		goto h
	}
	goto m
e:
	cA = Fn46335(m, c+5592)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		f = L
		g = aF
		goto a
	}
	goto f
r:
	x = y
	goto c
s:
	x = y
	goto c
t:
	x = Y
	goto c
j:
	ac = 1
	*I(p.Add(a, v(u(c))+v(k[119]))) = ac
	*I(p.Add(a, v(u(c))+v(k[120]))) = l1
	*I(p.Add(a, v(u(c))+v(k[121]))) = 10809340
	*B(p.Add(a, v(u(c))+v(k[122]))) = b(ac)
	bf = Fn28112(m, c+4312, l1, d, 10809280)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		f = d
		g = e
		goto a
	}
	if bf == 0 {
		goto I
	}
	bh = Fn28317(m, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		f = d
		g = e
		goto a
	}
	bj = Fn28314(m, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		f = d
		g = e
		goto a
	}
	ad = 1
	Fn23920(m, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		f = ad
		g = e
		goto a
	}
	D = ad
	goto k
v:
	a3 = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	a5 = *I(p.Add(a, k[123]))
	if a5 < a3 {
		goto J
	}
	ab = 17821000
K:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ab+a6<<2)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	q = a8
	goto w
J:
	ab = a4
	goto K
I:
	ae = 17906024
	bm = i(*B(p.Add(a, base.MemoryEA(m, 17906024, 0, 1))))
	if bm&15 != 0 {
		goto L
	}
	af = 0
	bn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ae, i(4), 4))), base.Ui32(af), base.Ui32(i(10))))
	if bn == af {
		goto M
	}
L:
	bo = Fn9547(m, ae, 0)
	a = m.M
M:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	if bp != 0 {
		goto N
	}
	E = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 196, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 204, 4)))
	*I(p.Add(a, v(u(c))+4)) = br
	*I(p.Add(a, u(c))) = bq
	Fn52178(m, 1886, 0, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		f = E
		g = e
		goto a
	}
	goto b
N:
	bt = Fn29135(m, l1, 0, 15, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		f = d
		g = e
		goto a
	}
	ag = 17906692
	bv = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if bv&15 != 0 {
		goto O
	}
	ah = 0
	bw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ag, i(4), 4))), base.Ui32(ah), base.Ui32(i(10))))
	if bw == ah {
		goto P
	}
O:
	bx = Fn9547(m, ag, 0)
	a = m.M
P:
	h = Fn26317(m, c+152, -1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		f = d
		g = e
		goto a
	}
	r = base.I32_wrap_i64(T)
	if h == 0 {
		goto Q
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if ai&20 == 0 {
		goto R
	}
Q:
	bz = Fn9550(m, 17906692)
	a = m.M
	*I(p.Add(a, v(u(c))+20)) = r
	*I(p.Add(a, v(u(c))+16)) = 860078
	Fn52178(m, 1305, 0, c+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		f = d
		g = e
		goto a
	}
	goto b
R:
	bB = *I(p.Add(a, v(u(h))+12))
	if bB != 0 {
		goto S
	}
	bC = Fn9550(m, 17906692)
	a = m.M
	aj = 0
	Fn52178(m, 1619, aj, aj)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		f = d
		g = e
		goto a
	}
	goto b
S:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	if bE != 3 {
		goto T
	}
	bF = Fn9550(m, 17906692)
	a = m.M
	*I(p.Add(a, v(u(c))+32)) = r
	Fn52178(m, 1702, 0, c+32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		f = d
		g = e
		goto a
	}
	goto b
T:
	ak = *I(p.Add(a, v(u(h))+8))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 1))))
	if bH&2 == 0 {
		goto U
	}
	bI = Fn9550(m, 17906692)
	a = m.M
	bJ = *I(p.Add(a, v(u(h))+8))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 4)))
	*I(p.Add(a, v(u(c))+112)) = bK
	Fn52178(m, 1720, 0, c+112)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		f = d
		g = e
		goto a
	}
	goto b
U:
	if ai != 8 {
		goto i
	}
	bM = *I(p.Add(a, v(u(ak))+28))
	if bM == 0 {
		goto i
	}
	*I(p.Add(a, v(u(h))+16)) = 16
	bN = Fn9550(m, 17906692)
	a = m.M
	bO = *I(p.Add(a, v(u(h))+8))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 28, 4)))
	bQ = m.T0[bP].(func(*base.Module, i) i)(m, h)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		f = d
		g = e
		goto a
	}
	al = 17906692
	bS = i(*B(p.Add(a, k[124])))
	if bS&15 != 0 {
		goto V
	}
	am = 0
	bT = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, al, i(4), 4))), base.Ui32(am), base.Ui32(i(10))))
	if bT == am {
		goto W
	}
V:
	bU = Fn9547(m, al, 0)
	a = m.M
W:
	if bQ == 0 {
		goto i
	}
	*I(p.Add(a, v(u(h))+16)) = 8
	bV = Fn9550(m, 17906692)
	a = m.M
	*I(p.Add(a, v(u(c))+100)) = 1267060
	*I(p.Add(a, v(u(c))+96)) = r
	Fn52178(m, 1883, 0, c+96)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		f = d
		g = e
		goto a
	}
	goto b
i:
	*I(p.Add(a, v(u(h))+16)) = 2
	bX = *I(p.Add(a, v(u(h))+20))
	if bX == 0 {
		goto X
	}
	A = 1620
	an = 0
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 52, 4)))
	F = an
	C = -40
Y:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[125]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[126]))), 0, 4)))
	if A < G {
		goto o
	}
	if ao+G <= A {
		goto o
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	ap = 2
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0+(A-G)<<(uint(ap)%32)+F<<(uint(ap)%32))), 0, 4)))
	ar = b1
Z:
	b2 = Fn24115(m, l1, A, an, 1, ar, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		f = d
		g = e
		goto a
	}
aa:
	b5 = *I(p.Add(a, v(u(h))+8))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	if b6 != 4 {
		as = 0
		goto ab
	}
	b7 = *I(p.Add(a, v(u(h))+72))
	as = base.B2i32(b7 != 0)
ab:
	b8 = *I(p.Add(a, u(h)))
	b9 = *I(p.Add(a, v(u(h))+4))
	at = Fn18321(m, c+672, b8, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		f = d
		g = e
		goto a
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(at+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[113]))), 0, 4))) = cb
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, v(u(c))+v(k[114]))) = dv
	Fn26326(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		f = d
		g = e
		goto a
	}
	cd = Fn9550(m, 17906692)
	a = m.M
	ce = *I(p.Add(a, u(d)))
	au = ce + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4))) = au
	*I(p.Add(a, v(u(d))+340)) = au
	H = *I(p.Add(a, v(u(d))+4))
	if H == 0 {
		goto p
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if cf&1 == 0 {
		goto p
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 152, 4)))
	m.T0[ch].(func(*base.Module, i))(m, H)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		f = d
		g = e
		goto a
	}
p:
	cj = *I(p.Add(a, v(u(d))+48))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 24, 4)))
	cn = m.T0[cm].(func(*base.Module, i, i, i, i) i)(m, av, r, base.I32_wrap_i64(j(v(T)>>32)), ck)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		f = d
		g = e
		goto a
	}
	cp = *I(p.Add(a, v(u(d))+56))
	aw = *I(p.Add(a, v(u(d))+160))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	Fn16211(m, c+1232, cp, aw, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		f = d
		g = e
		goto a
	}
	cs = *I(p.Add(a, v(u(d))+4))
	ct = *I(p.Add(a, v(u(d))+56))
	ax = 0
	K = Fn14721(m, cs, ct, ax, c+1232, -1, ax)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		f = d
		g = e
		goto a
	}
	if K == 137 {
		goto h
	}
	if K == 120 {
		goto h
	}
	if K != 0 {
		goto m
	}
	aG = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = aG & -262145
	aH = j(v(aG) >> 18)
	cv = *I(p.Add(a, v(u(d))+4))
	cw = *I(p.Add(a, v(u(d))+56))
	cx = Fn14822(m, cv, cw)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto ac
	}
	goto G
X:
	b4 = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17906096, 1))) = b(b4)
	goto aa
ad:
	ar = 433701
	goto Z
o:
	aq = C + 4
	if aq != 0 {
		F = ao + F
		C = aq
		goto Y
	}
	goto ad
ac:
	cz = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if base.I32_wrap_i64(aH)&1 == 0 {
		goto ae
	}
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = dx | 262144
ae:
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	f = d
	g = e
	goto a
F:
	cH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(cH)
	goto n
C:
	cM = *I(p.Add(a, v(u(c))+v(k[114])))
	w = i(*S(p.Add(a, v(u(c))+v(k[117]))))
	cN = base.B2i32(w < 0)
	if w < 0 {
		goto af
	}
	aA = c + 5576
ag:
	cO = *I(p.Add(a, v(u(c))+v(k[127])))
	if w < 0 {
		goto ah
	}
	aB = w
ai:
	l = Fn18321(m, c+672, aA, aB)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		f = w
		g = e
		goto a
	}
	cQ = Fn51951(m, l1, l)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto aj
	}
	cV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < cV {
		goto ak
	}
	cW = *I(p.Add(a, u(l)))
	Fn9058(m, cW)
	a = m.M
ak:
	if cQ != 0 {
		aE = l
		goto al
	}
	aI = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+684)), 0, 8))) = aI
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+692)), 0, 4))) = aC
	*J(p.Add(a, v(u(c))+676)) = aI
	*I(p.Add(a, v(u(c))+672)) = l1
	cX = 0
	cY = *I(p.Add(a, k[128]))
	cZ = *I(p.Add(a, v(u(c))+v(k[114])))
	c0 = i(*S(p.Add(a, v(u(c))+v(k[117]))))
	if c0 < cX {
		goto am
	}
	aD = c + 5576
an:
	N = Fn18583(m, l1, cY, aD, 0, c+672)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto ao
	}
	c5 = Fn18578(m, c+672)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		f = N
		g = e
		goto a
	}
	if N == 0 {
		O = aC
		goto g
	}
	aE = N
al:
	*I(p.Add(a, v(u(c))+84)) = 536988
	*I(p.Add(a, v(u(c))+80)) = r
	Fn26366(m, 2, 13239, c+80)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		f = aE
		g = e
		goto a
	}
	goto b
af:
	aA = cM
	goto ag
ah:
	aB = cO
	goto ai
aj:
	cS = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < cT {
		goto ap
	}
	cU = *I(p.Add(a, u(l)))
	Fn9058(m, cU)
	a = m.M
ap:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	f = l
	g = e
	goto a
ao:
	c2 = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c3 = Fn18578(m, c+672)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		f = l
		g = e
		goto a
	}
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	f = l
	g = e
	goto a
am:
	aD = cZ
	goto an
x:
	dq = Fn46335(m, c+5592)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto d
	}
	if D != 0 {
		goto f
	}
	goto y
z:
	aJ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 608, 8))) = aJ
	Q = 0
	*I(p.Add(a, v(u(o))+588)) = Q
	*B(p.Add(a, v(u(o))+76)) = b(Q)
	*I(p.Add(a, v(u(o))+72)) = 1
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 628, 4)))
	*I(p.Add(a, v(u(o))+624)) = dt
	*J(p.Add(a, base.MemoryEA(m, v(u(o+616)), 0, 8))) = aJ
	R = Q
	goto l
}
func Fn39936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, am, b, k, G, H, an, ao, K, L, ap, aq, c, N, O, ar i
	var as, l, at, au, av, P, Q, aw, ax, ay, R, e, S, az, aA, aB i
	var aC, aD, aE, T, U, aF, aG, aH, V, f, W, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, X, n, a0 i
	var Y, o, a1, Z, q, a2, aa, r, a3, ab, s, a4, ac, t, a5, ad i
	var w, a6, ae, x, a7, af, y, a8, ag, z, a9, ah, A, ba, ai, B i
	var h, bb, bc, aj, ak, C, E, F, bd j
	var be, bf, al d
	g = 0
	h = 0
	am = m.G0
	b = am - 224
	m.G0 = b
	k = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4))) = k
	*I(p.Add(a, v(u(b))+176)) = k
	G = l0 + 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = bb
	H = l0 + 40
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = bc
	*I(p.Add(a, v(u(b))+152)) = k
	*I(p.Add(a, v(u(b))+128)) = k
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+184)) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = ak
	*J(p.Add(a, v(u(b))+136)) = aj
	*J(p.Add(a, v(u(b))+160)) = ak
	be = *D(p.Add(a, u(G)))
	bf = *D(p.Add(a, u(H)))
	al = base.F64_mul(base.F64_add(be, bf), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8))) = al
	*D(p.Add(a, v(u(b))+144)) = al
	*I(p.Add(a, v(u(b))+124)) = g
	*J(p.Add(a, v(u(b))+116)) = h
	*I(p.Add(a, v(u(b))+112)) = g
	*J(p.Add(a, v(u(b))+104)) = h
	*I(p.Add(a, v(u(b))+100)) = g
	*J(p.Add(a, v(u(b))+92)) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*J(p.Add(a, v(u(b))+80)) = h
	*I(p.Add(a, v(u(b))+76)) = g
	*J(p.Add(a, v(u(b))+68)) = h
	*I(p.Add(a, v(u(b))+64)) = g
	*J(p.Add(a, v(u(b))+56)) = h
	Fn39909(m, b+176, b+128, l1, b+116, b+104, b+92)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn39909(m, b+176, b+128, l2, b+80, b+68, b+56)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+92))
	L = *I(p.Add(a, v(u(b))+96))
	if K == L {
		goto e
	}
	if u(L-K) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	ap = *I(p.Add(a, v(u(b))+60))
	aq = *I(p.Add(a, v(u(b))+56))
	if u(ap-aq) < 61 {
		goto b
	}
	c = b + 8
	C = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = C
	*J(p.Add(a, v(u(c))+8)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = C
	*J(p.Add(a, v(u(c))+32)) = C
	N = 10841320
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+24)) = N
	Fn30813(m, c)
	a = m.M
	Fn39910(m, c, b+92)
	a = m.M
	O = b + 56
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	as = *I(p.Add(a, u(O)))
	l = as
h:
	if l != ar {
		goto i
	}
	Fn39942(m, b+8, b+92, b+56, l3, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
	P = b + 80
	Q = 16
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	ax = *I(p.Add(a, u(P)))
	if u((aw-ax)>>2) < u(Q) {
		R = 0
		goto k
	}
	ay = Fn30863(m, b+68, b+92, Q, l3)
	a = m.M
	R = ay
k:
	if R == 0 {
		goto l
	}
	e = b + 8
	E = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = E
	*J(p.Add(a, v(u(e))+8)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = E
	*J(p.Add(a, v(u(e))+32)) = E
	S = 10841320
	*I(p.Add(a, u(e))) = S
	*I(p.Add(a, v(u(e))+24)) = S
	Fn30813(m, e)
	a = m.M
	Fn39910(m, e, b+92)
	a = m.M
	Fn39942(m, b+8, b+92, b+80, l3, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn39942(m, b+8, b+92, b+68, l3, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aD = *I(p.Add(a, v(u(b))+56))
	aE = *I(p.Add(a, v(u(b))+60))
	if aD == aE {
		goto f
	}
	T = b + 116
	U = 16
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	aG = *I(p.Add(a, u(T)))
	if u((aF-aG)>>2) < u(U) {
		V = 0
		goto m
	}
	aH = Fn30863(m, b+104, b+56, U, l3)
	a = m.M
	V = aH
m:
	if V == 0 {
		goto n
	}
	f = b + 8
	F = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = F
	*J(p.Add(a, v(u(f))+8)) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = F
	*J(p.Add(a, v(u(f))+32)) = F
	W = 10841320
	*I(p.Add(a, u(f))) = W
	*I(p.Add(a, v(u(f))+24)) = W
	Fn30813(m, f)
	a = m.M
	Fn39910(m, f, b+56)
	a = m.M
	Fn39942(m, b+8, b+116, b+56, l3, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn39942(m, b+8, b+104, b+56, l3, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aM = *I(p.Add(a, v(u(b))+120))
	aN = *I(p.Add(a, v(u(b))+116))
	if u(aM-aN) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aO = *I(p.Add(a, v(u(b))+84))
	aP = *I(p.Add(a, v(u(b))+80))
	if u(aO-aP) < 61 {
		goto c
	}
	Fn39942(m, b+176, b+116, b+80, l3, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
o:
	aS = *I(p.Add(a, v(u(b))+108))
	aT = *I(p.Add(a, v(u(b))+104))
	if u(aS-aT) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aU = *I(p.Add(a, v(u(b))+72))
	aV = *I(p.Add(a, v(u(b))+68))
	if u(aU-aV) < 61 {
		goto d
	}
	Fn39942(m, b+128, b+104, b+68, l3, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	a5 = m.G0
	ad = 16
	w = a5 - ad
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = b + 56
	Fn30847(m, w+12)
	a = m.M
	m.G0 = w + ad
	a6 = m.G0
	ae = 16
	x = a6 - ae
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 68
	Fn30847(m, x+12)
	a = m.M
	m.G0 = x + ae
	a7 = m.G0
	af = 16
	y = a7 - af
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 80
	Fn30847(m, y+12)
	a = m.M
	m.G0 = y + af
	a8 = m.G0
	ag = 16
	z = a8 - ag
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = b + 92
	Fn30847(m, z+12)
	a = m.M
	m.G0 = z + ag
	a9 = m.G0
	ah = 16
	A = a9 - ah
	m.G0 = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = b + 104
	Fn30847(m, A+12)
	a = m.M
	m.G0 = A + ah
	ba = m.G0
	ai = 16
	B = ba - ai
	m.G0 = B
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4))) = b + 116
	Fn30847(m, B+12)
	a = m.M
	m.G0 = B + ai
	m.G0 = b + 224
	return
a:
	aY = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = m.G0
	X = 16
	n = aZ - X
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 56
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + X
	a0 = m.G0
	Y = 16
	o = a0 - Y
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 68
	Fn30847(m, o+12)
	a = m.M
	m.G0 = o + Y
	a1 = m.G0
	Z = 16
	q = a1 - Z
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b + 80
	Fn30847(m, q+12)
	a = m.M
	m.G0 = q + Z
	a2 = m.G0
	aa = 16
	r = a2 - aa
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b + 92
	Fn30847(m, r+12)
	a = m.M
	m.G0 = r + aa
	a3 = m.G0
	ab = 16
	s = a3 - ab
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = b + 104
	Fn30847(m, s+12)
	a = m.M
	m.G0 = s + ab
	a4 = m.G0
	ac = 16
	t = a4 - ac
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = b + 116
	Fn30847(m, t+12)
	a = m.M
	m.G0 = t + ac
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	return
b:
	Fn39937(m, b+92, b+56, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
i:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn30839(m, b+8, at+24)
	a = m.M
	l = l + 4
	goto h
l:
	Fn39937(m, b+92, b+80, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn39937(m, b+92, b+68, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
n:
	Fn39937(m, b+116, b+56, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn39937(m, b+104, b+56, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
c:
	Fn39937(m, b+116, b+80, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto o
d:
	Fn39937(m, b+104, b+68, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn39938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, ak, b, k, al, am, G, H, an, ao, c, K, L, ap, aq, l i
	var ar, as, at, N, O, au, av, aw, P, e, Q, ax, ay, az, aA, aB i
	var aC, R, S, aD, aE, aF, T, f, U, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, V, n, aY, W, o i
	var aZ, X, q, a0, Y, r, a1, Z, s, a2, aa, t, a3, ab, w, a4 i
	var ac, x, a5, ad, y, a6, ae, z, a7, af, A, a8, ag, B i
	var h, ah, ai, a9, ba, C, E, F, bb j
	var bc, bd, aj d
	g = 0
	h = 0
	ak = m.G0
	b = ak - 224
	m.G0 = b
	k = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4))) = k
	*I(p.Add(a, v(u(b))+176)) = k
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+152)) = k
	*I(p.Add(a, v(u(b))+128)) = k
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+184)) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+160)) = ba
	bc = *D(p.Add(a, v(u(l0))+8))
	bd = *D(p.Add(a, v(u(l0))+32))
	aj = base.F64_mul(base.F64_add(bc, bd), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = aj
	*D(p.Add(a, v(u(b))+136)) = aj
	*I(p.Add(a, v(u(b))+124)) = g
	*J(p.Add(a, v(u(b))+116)) = h
	*I(p.Add(a, v(u(b))+112)) = g
	*J(p.Add(a, v(u(b))+104)) = h
	*I(p.Add(a, v(u(b))+100)) = g
	*J(p.Add(a, v(u(b))+92)) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*J(p.Add(a, v(u(b))+80)) = h
	*I(p.Add(a, v(u(b))+76)) = g
	*J(p.Add(a, v(u(b))+68)) = h
	*I(p.Add(a, v(u(b))+64)) = g
	*J(p.Add(a, v(u(b))+56)) = h
	Fn39909(m, b+176, b+128, l1, b+116, b+104, b+92)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn39909(m, b+176, b+128, l2, b+80, b+68, b+56)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+92))
	H = *I(p.Add(a, v(u(b))+96))
	if G == H {
		goto e
	}
	if u(H-G) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	an = *I(p.Add(a, v(u(b))+60))
	ao = *I(p.Add(a, v(u(b))+56))
	if u(an-ao) < 61 {
		goto b
	}
	c = b + 8
	C = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = C
	*J(p.Add(a, v(u(c))+8)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = C
	*J(p.Add(a, v(u(c))+32)) = C
	K = 10841320
	*I(p.Add(a, u(c))) = K
	*I(p.Add(a, v(u(c))+24)) = K
	Fn30813(m, c)
	a = m.M
	Fn39910(m, c, b+92)
	a = m.M
	L = b + 56
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aq = *I(p.Add(a, u(L)))
	l = aq
h:
	if l != ap {
		goto i
	}
	Fn39940(m, b+8, b+92, b+56, l3, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
j:
	N = b + 80
	O = 16
	au = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	av = *I(p.Add(a, u(N)))
	if u((au-av)>>2) < u(O) {
		P = 0
		goto k
	}
	aw = Fn30863(m, b+68, b+92, O, l3)
	a = m.M
	P = aw
k:
	if P == 0 {
		goto l
	}
	e = b + 8
	E = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = E
	*J(p.Add(a, v(u(e))+8)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = E
	*J(p.Add(a, v(u(e))+32)) = E
	Q = 10841320
	*I(p.Add(a, u(e))) = Q
	*I(p.Add(a, v(u(e))+24)) = Q
	Fn30813(m, e)
	a = m.M
	Fn39910(m, e, b+92)
	a = m.M
	Fn39940(m, b+8, b+92, b+80, l3, l4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn39940(m, b+8, b+92, b+68, l3, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	aB = *I(p.Add(a, v(u(b))+56))
	aC = *I(p.Add(a, v(u(b))+60))
	if aB == aC {
		goto f
	}
	R = b + 116
	S = 16
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	aE = *I(p.Add(a, u(R)))
	if u((aD-aE)>>2) < u(S) {
		T = 0
		goto m
	}
	aF = Fn30863(m, b+104, b+56, S, l3)
	a = m.M
	T = aF
m:
	if T == 0 {
		goto n
	}
	f = b + 8
	F = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = F
	*J(p.Add(a, v(u(f))+8)) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = F
	*J(p.Add(a, v(u(f))+32)) = F
	U = 10841320
	*I(p.Add(a, u(f))) = U
	*I(p.Add(a, v(u(f))+24)) = U
	Fn30813(m, f)
	a = m.M
	Fn39910(m, f, b+56)
	a = m.M
	Fn39940(m, b+8, b+116, b+56, l3, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn39940(m, b+8, b+104, b+56, l3, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	aK = *I(p.Add(a, v(u(b))+120))
	aL = *I(p.Add(a, v(u(b))+116))
	if u(aK-aL) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aM = *I(p.Add(a, v(u(b))+84))
	aN = *I(p.Add(a, v(u(b))+80))
	if u(aM-aN) < 61 {
		goto c
	}
	Fn39940(m, b+176, b+116, b+80, l3, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
o:
	aQ = *I(p.Add(a, v(u(b))+108))
	aR = *I(p.Add(a, v(u(b))+104))
	if u(aQ-aR) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aS = *I(p.Add(a, v(u(b))+72))
	aT = *I(p.Add(a, v(u(b))+68))
	if u(aS-aT) < 61 {
		goto d
	}
	Fn39940(m, b+128, b+104, b+68, l3, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	a3 = m.G0
	ab = 16
	w = a3 - ab
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = b + 56
	Fn30847(m, w+12)
	a = m.M
	m.G0 = w + ab
	a4 = m.G0
	ac = 16
	x = a4 - ac
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 68
	Fn30847(m, x+12)
	a = m.M
	m.G0 = x + ac
	a5 = m.G0
	ad = 16
	y = a5 - ad
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 80
	Fn30847(m, y+12)
	a = m.M
	m.G0 = y + ad
	a6 = m.G0
	ae = 16
	z = a6 - ae
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = b + 92
	Fn30847(m, z+12)
	a = m.M
	m.G0 = z + ae
	a7 = m.G0
	af = 16
	A = a7 - af
	m.G0 = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = b + 104
	Fn30847(m, A+12)
	a = m.M
	m.G0 = A + af
	a8 = m.G0
	ag = 16
	B = a8 - ag
	m.G0 = B
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4))) = b + 116
	Fn30847(m, B+12)
	a = m.M
	m.G0 = B + ag
	m.G0 = b + 224
	return
a:
	aW = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = m.G0
	V = 16
	n = aX - V
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 56
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + V
	aY = m.G0
	W = 16
	o = aY - W
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 68
	Fn30847(m, o+12)
	a = m.M
	m.G0 = o + W
	aZ = m.G0
	X = 16
	q = aZ - X
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b + 80
	Fn30847(m, q+12)
	a = m.M
	m.G0 = q + X
	a0 = m.G0
	Y = 16
	r = a0 - Y
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b + 92
	Fn30847(m, r+12)
	a = m.M
	m.G0 = r + Y
	a1 = m.G0
	Z = 16
	s = a1 - Z
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = b + 104
	Fn30847(m, s+12)
	a = m.M
	m.G0 = s + Z
	a2 = m.G0
	aa = 16
	t = a2 - aa
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = b + 116
	Fn30847(m, t+12)
	a = m.M
	m.G0 = t + aa
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	return
b:
	Fn39937(m, b+92, b+56, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
i:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn30839(m, b+8, ar+24)
	a = m.M
	l = l + 4
	goto h
l:
	Fn39937(m, b+92, b+80, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn39937(m, b+92, b+68, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
n:
	Fn39937(m, b+116, b+56, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn39937(m, b+104, b+56, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto f
c:
	Fn39937(m, b+116, b+80, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto o
d:
	Fn39937(m, b+104, b+68, l4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn39940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn39936(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn39942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn39938(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn40013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, am, b, k, G, H, an, ao, K, L, ap, aq, c, N, O, ar i
	var as, l, at, au, av, P, Q, aw, ax, ay, R, e, S, az, aA, aB i
	var aC, aD, aE, T, U, aF, aG, aH, V, f, W, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, X, n, a0 i
	var Y, o, a1, Z, q, a2, aa, r, a3, ab, s, a4, ac, t, a5, ad i
	var w, a6, ae, x, a7, af, y, a8, ag, z, a9, ah, A, ba, ai, B i
	var h, bb, bc, aj, ak, C, E, F, bd j
	var be, bf, al d
	g = 0
	h = 0
	am = m.G0
	b = am - 224
	m.G0 = b
	k = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4))) = k
	*I(p.Add(a, v(u(b))+176)) = k
	G = l0 + 16
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = bb
	H = l0 + 40
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = bc
	*I(p.Add(a, v(u(b))+152)) = k
	*I(p.Add(a, v(u(b))+128)) = k
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+184)) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = ak
	*J(p.Add(a, v(u(b))+136)) = aj
	*J(p.Add(a, v(u(b))+160)) = ak
	be = *D(p.Add(a, u(G)))
	bf = *D(p.Add(a, u(H)))
	al = base.F64_mul(base.F64_add(be, bf), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 8))) = al
	*D(p.Add(a, v(u(b))+144)) = al
	*I(p.Add(a, v(u(b))+124)) = g
	*J(p.Add(a, v(u(b))+116)) = h
	*I(p.Add(a, v(u(b))+112)) = g
	*J(p.Add(a, v(u(b))+104)) = h
	*I(p.Add(a, v(u(b))+100)) = g
	*J(p.Add(a, v(u(b))+92)) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*J(p.Add(a, v(u(b))+80)) = h
	*I(p.Add(a, v(u(b))+76)) = g
	*J(p.Add(a, v(u(b))+68)) = h
	*I(p.Add(a, v(u(b))+64)) = g
	*J(p.Add(a, v(u(b))+56)) = h
	Fn40003(m, b+176, b+128, l1, b+116, b+104, b+92)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn40003(m, b+176, b+128, l2, b+80, b+68, b+56)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+92))
	L = *I(p.Add(a, v(u(b))+96))
	if K == L {
		goto e
	}
	if u(L-K) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	ap = *I(p.Add(a, v(u(b))+60))
	aq = *I(p.Add(a, v(u(b))+56))
	if u(ap-aq) < 61 {
		goto b
	}
	c = b + 8
	C = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = C
	*J(p.Add(a, v(u(c))+8)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = C
	*J(p.Add(a, v(u(c))+32)) = C
	N = 10841320
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+24)) = N
	Fn30813(m, c)
	a = m.M
	Fn40004(m, c, b+92)
	a = m.M
	O = b + 56
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	as = *I(p.Add(a, u(O)))
	l = as
h:
	if l != ar {
		goto i
	}
	Fn40019(m, b+8, b+92, b+56, l3, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
	P = b + 80
	Q = 16
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	ax = *I(p.Add(a, u(P)))
	if u((aw-ax)>>2) < u(Q) {
		R = 0
		goto k
	}
	ay = Fn31872(m, b+68, b+92, Q, l3)
	a = m.M
	R = ay
k:
	if R == 0 {
		goto l
	}
	e = b + 8
	E = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = E
	*J(p.Add(a, v(u(e))+8)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = E
	*J(p.Add(a, v(u(e))+32)) = E
	S = 10841320
	*I(p.Add(a, u(e))) = S
	*I(p.Add(a, v(u(e))+24)) = S
	Fn30813(m, e)
	a = m.M
	Fn40004(m, e, b+92)
	a = m.M
	Fn40019(m, b+8, b+92, b+80, l3, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn40019(m, b+8, b+92, b+68, l3, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
e:
	aD = *I(p.Add(a, v(u(b))+56))
	aE = *I(p.Add(a, v(u(b))+60))
	if aD == aE {
		goto f
	}
	T = b + 116
	U = 16
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	aG = *I(p.Add(a, u(T)))
	if u((aF-aG)>>2) < u(U) {
		V = 0
		goto m
	}
	aH = Fn31872(m, b+104, b+56, U, l3)
	a = m.M
	V = aH
m:
	if V == 0 {
		goto n
	}
	f = b + 8
	F = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = F
	*J(p.Add(a, v(u(f))+8)) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = F
	*J(p.Add(a, v(u(f))+32)) = F
	W = 10841320
	*I(p.Add(a, u(f))) = W
	*I(p.Add(a, v(u(f))+24)) = W
	Fn30813(m, f)
	a = m.M
	Fn40004(m, f, b+56)
	a = m.M
	Fn40019(m, b+8, b+116, b+56, l3, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn40019(m, b+8, b+104, b+56, l3, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aM = *I(p.Add(a, v(u(b))+120))
	aN = *I(p.Add(a, v(u(b))+116))
	if u(aM-aN) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aO = *I(p.Add(a, v(u(b))+84))
	aP = *I(p.Add(a, v(u(b))+80))
	if u(aO-aP) < 61 {
		goto c
	}
	Fn40019(m, b+176, b+116, b+80, l3, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
o:
	aS = *I(p.Add(a, v(u(b))+108))
	aT = *I(p.Add(a, v(u(b))+104))
	if u(aS-aT) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aU = *I(p.Add(a, v(u(b))+72))
	aV = *I(p.Add(a, v(u(b))+68))
	if u(aU-aV) < 61 {
		goto d
	}
	Fn40019(m, b+128, b+104, b+68, l3, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	a5 = m.G0
	ad = 16
	w = a5 - ad
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = b + 56
	Fn31855(m, w+12)
	a = m.M
	m.G0 = w + ad
	a6 = m.G0
	ae = 16
	x = a6 - ae
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 68
	Fn31855(m, x+12)
	a = m.M
	m.G0 = x + ae
	a7 = m.G0
	af = 16
	y = a7 - af
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 80
	Fn31855(m, y+12)
	a = m.M
	m.G0 = y + af
	a8 = m.G0
	ag = 16
	z = a8 - ag
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = b + 92
	Fn31855(m, z+12)
	a = m.M
	m.G0 = z + ag
	a9 = m.G0
	ah = 16
	A = a9 - ah
	m.G0 = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = b + 104
	Fn31855(m, A+12)
	a = m.M
	m.G0 = A + ah
	ba = m.G0
	ai = 16
	B = ba - ai
	m.G0 = B
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4))) = b + 116
	Fn31855(m, B+12)
	a = m.M
	m.G0 = B + ai
	m.G0 = b + 224
	return
a:
	aY = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = m.G0
	X = 16
	n = aZ - X
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 56
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + X
	a0 = m.G0
	Y = 16
	o = a0 - Y
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 68
	Fn31855(m, o+12)
	a = m.M
	m.G0 = o + Y
	a1 = m.G0
	Z = 16
	q = a1 - Z
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b + 80
	Fn31855(m, q+12)
	a = m.M
	m.G0 = q + Z
	a2 = m.G0
	aa = 16
	r = a2 - aa
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b + 92
	Fn31855(m, r+12)
	a = m.M
	m.G0 = r + aa
	a3 = m.G0
	ab = 16
	s = a3 - ab
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = b + 104
	Fn31855(m, s+12)
	a = m.M
	m.G0 = s + ab
	a4 = m.G0
	ac = 16
	t = a4 - ac
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = b + 116
	Fn31855(m, t+12)
	a = m.M
	m.G0 = t + ac
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	return
b:
	Fn40014(m, b+92, b+56, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
i:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn30839(m, b+8, at+32)
	a = m.M
	l = l + 4
	goto h
l:
	Fn40014(m, b+92, b+80, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn40014(m, b+92, b+68, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
n:
	Fn40014(m, b+116, b+56, l4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn40014(m, b+104, b+56, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
c:
	Fn40014(m, b+116, b+80, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto o
d:
	Fn40014(m, b+104, b+68, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn40015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, ak, b, k, al, am, G, H, an, ao, c, K, L, ap, aq, l i
	var ar, as, at, N, O, au, av, aw, P, e, Q, ax, ay, az, aA, aB i
	var aC, R, S, aD, aE, aF, T, f, U, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, V, n, aY, W, o i
	var aZ, X, q, a0, Y, r, a1, Z, s, a2, aa, t, a3, ab, w, a4 i
	var ac, x, a5, ad, y, a6, ae, z, a7, af, A, a8, ag, B i
	var h, ah, ai, a9, ba, C, E, F, bb j
	var bc, bd, aj d
	g = 0
	h = 0
	ak = m.G0
	b = ak - 224
	m.G0 = b
	k = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4))) = k
	*I(p.Add(a, v(u(b))+176)) = k
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+152)) = k
	*I(p.Add(a, v(u(b))+128)) = k
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+184)) = a9
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+160)) = ba
	bc = *D(p.Add(a, v(u(l0))+8))
	bd = *D(p.Add(a, v(u(l0))+32))
	aj = base.F64_mul(base.F64_add(bc, bd), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = aj
	*D(p.Add(a, v(u(b))+136)) = aj
	*I(p.Add(a, v(u(b))+124)) = g
	*J(p.Add(a, v(u(b))+116)) = h
	*I(p.Add(a, v(u(b))+112)) = g
	*J(p.Add(a, v(u(b))+104)) = h
	*I(p.Add(a, v(u(b))+100)) = g
	*J(p.Add(a, v(u(b))+92)) = h
	*I(p.Add(a, v(u(b))+88)) = g
	*J(p.Add(a, v(u(b))+80)) = h
	*I(p.Add(a, v(u(b))+76)) = g
	*J(p.Add(a, v(u(b))+68)) = h
	*I(p.Add(a, v(u(b))+64)) = g
	*J(p.Add(a, v(u(b))+56)) = h
	Fn40003(m, b+176, b+128, l1, b+116, b+104, b+92)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn40003(m, b+176, b+128, l2, b+80, b+68, b+56)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+92))
	H = *I(p.Add(a, v(u(b))+96))
	if G == H {
		goto e
	}
	if u(H-G) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	an = *I(p.Add(a, v(u(b))+60))
	ao = *I(p.Add(a, v(u(b))+56))
	if u(an-ao) < 61 {
		goto b
	}
	c = b + 8
	C = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = C
	*J(p.Add(a, v(u(c))+8)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = C
	*J(p.Add(a, v(u(c))+32)) = C
	K = 10841320
	*I(p.Add(a, u(c))) = K
	*I(p.Add(a, v(u(c))+24)) = K
	Fn30813(m, c)
	a = m.M
	Fn40004(m, c, b+92)
	a = m.M
	L = b + 56
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aq = *I(p.Add(a, u(L)))
	l = aq
h:
	if l != ap {
		goto i
	}
	Fn40017(m, b+8, b+92, b+56, l3, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
j:
	N = b + 80
	O = 16
	au = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	av = *I(p.Add(a, u(N)))
	if u((au-av)>>2) < u(O) {
		P = 0
		goto k
	}
	aw = Fn31872(m, b+68, b+92, O, l3)
	a = m.M
	P = aw
k:
	if P == 0 {
		goto l
	}
	e = b + 8
	E = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = E
	*J(p.Add(a, v(u(e))+8)) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = E
	*J(p.Add(a, v(u(e))+32)) = E
	Q = 10841320
	*I(p.Add(a, u(e))) = Q
	*I(p.Add(a, v(u(e))+24)) = Q
	Fn30813(m, e)
	a = m.M
	Fn40004(m, e, b+92)
	a = m.M
	Fn40017(m, b+8, b+92, b+80, l3, l4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn40017(m, b+8, b+92, b+68, l3, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	aB = *I(p.Add(a, v(u(b))+56))
	aC = *I(p.Add(a, v(u(b))+60))
	if aB == aC {
		goto f
	}
	R = b + 116
	S = 16
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	aE = *I(p.Add(a, u(R)))
	if u((aD-aE)>>2) < u(S) {
		T = 0
		goto m
	}
	aF = Fn31872(m, b+104, b+56, S, l3)
	a = m.M
	T = aF
m:
	if T == 0 {
		goto n
	}
	f = b + 8
	F = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = F
	*J(p.Add(a, v(u(f))+8)) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = F
	*J(p.Add(a, v(u(f))+32)) = F
	U = 10841320
	*I(p.Add(a, u(f))) = U
	*I(p.Add(a, v(u(f))+24)) = U
	Fn30813(m, f)
	a = m.M
	Fn40004(m, f, b+56)
	a = m.M
	Fn40017(m, b+8, b+116, b+56, l3, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn40017(m, b+8, b+104, b+56, l3, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	aK = *I(p.Add(a, v(u(b))+120))
	aL = *I(p.Add(a, v(u(b))+116))
	if u(aK-aL) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aM = *I(p.Add(a, v(u(b))+84))
	aN = *I(p.Add(a, v(u(b))+80))
	if u(aM-aN) < 61 {
		goto c
	}
	Fn40017(m, b+176, b+116, b+80, l3, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
o:
	aQ = *I(p.Add(a, v(u(b))+108))
	aR = *I(p.Add(a, v(u(b))+104))
	if u(aQ-aR) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aS = *I(p.Add(a, v(u(b))+72))
	aT = *I(p.Add(a, v(u(b))+68))
	if u(aS-aT) < 61 {
		goto d
	}
	Fn40017(m, b+128, b+104, b+68, l3, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	a3 = m.G0
	ab = 16
	w = a3 - ab
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = b + 56
	Fn31855(m, w+12)
	a = m.M
	m.G0 = w + ab
	a4 = m.G0
	ac = 16
	x = a4 - ac
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = b + 68
	Fn31855(m, x+12)
	a = m.M
	m.G0 = x + ac
	a5 = m.G0
	ad = 16
	y = a5 - ad
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = b + 80
	Fn31855(m, y+12)
	a = m.M
	m.G0 = y + ad
	a6 = m.G0
	ae = 16
	z = a6 - ae
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = b + 92
	Fn31855(m, z+12)
	a = m.M
	m.G0 = z + ae
	a7 = m.G0
	af = 16
	A = a7 - af
	m.G0 = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = b + 104
	Fn31855(m, A+12)
	a = m.M
	m.G0 = A + af
	a8 = m.G0
	ag = 16
	B = a8 - ag
	m.G0 = B
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4))) = b + 116
	Fn31855(m, B+12)
	a = m.M
	m.G0 = B + ag
	m.G0 = b + 224
	return
a:
	aW = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = m.G0
	V = 16
	n = aX - V
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 56
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + V
	aY = m.G0
	W = 16
	o = aY - W
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 68
	Fn31855(m, o+12)
	a = m.M
	m.G0 = o + W
	aZ = m.G0
	X = 16
	q = aZ - X
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b + 80
	Fn31855(m, q+12)
	a = m.M
	m.G0 = q + X
	a0 = m.G0
	Y = 16
	r = a0 - Y
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b + 92
	Fn31855(m, r+12)
	a = m.M
	m.G0 = r + Y
	a1 = m.G0
	Z = 16
	s = a1 - Z
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = b + 104
	Fn31855(m, s+12)
	a = m.M
	m.G0 = s + Z
	a2 = m.G0
	aa = 16
	t = a2 - aa
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = b + 116
	Fn31855(m, t+12)
	a = m.M
	m.G0 = t + aa
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	return
b:
	Fn40014(m, b+92, b+56, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
i:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn30839(m, b+8, ar+32)
	a = m.M
	l = l + 4
	goto h
l:
	Fn40014(m, b+92, b+80, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn40014(m, b+92, b+68, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
n:
	Fn40014(m, b+116, b+56, l4)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn40014(m, b+104, b+56, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto f
c:
	Fn40014(m, b+116, b+80, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto o
d:
	Fn40014(m, b+104, b+68, l4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn40017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn40013(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn40019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn40015(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn40187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, ab, a, f, y, z, ac, ad, A, B, ae, af, ag, ah, ai, aj i
	var C, E, ak, al, am, F, an, ao, ap, aq, ar, as, at, G, H, au i
	var av, aw, K, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, L, g, aQ, N, h, aR, O, k, aS, P i
	var l, aT, Q, n, aU, R, o, aV, S, q, aW, T, r, aX, U, s i
	var aY, V, t, aZ, W, w, a0, X, x i
	var e, a1, a2, Y, Z, a3 j
	var a4, a5, aa d
	c = 0
	e = 0
	ab = m.G0
	a = ab - 224
	m.G0 = a
	f = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = f
	*I(p.Add(b, v(u(a))+176)) = f
	y = l0 + 16
	a1 = *J(p.Add(b, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = a1
	z = l0 + 40
	a2 = *J(p.Add(b, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = a2
	*I(p.Add(b, v(u(a))+152)) = f
	*I(p.Add(b, v(u(a))+128)) = f
	Y = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = Y
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = Z
	*J(p.Add(b, v(u(a))+136)) = Y
	*J(p.Add(b, v(u(a))+160)) = Z
	a4 = *D(p.Add(b, u(y)))
	a5 = *D(p.Add(b, u(z)))
	aa = base.F64_mul(base.F64_add(a4, a5), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = aa
	*D(p.Add(b, v(u(a))+144)) = aa
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = e
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = e
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = e
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = e
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = e
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = e
	Fn40163(m, a+176, a+128, l1, a+116, a+104, a+92)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn40163(m, a+176, a+128, l2, a+80, a+68, a+56)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = *I(p.Add(b, v(u(a))+92))
	B = *I(p.Add(b, v(u(a))+96))
	if A == B {
		goto e
	}
	if u(B-A) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	ae = *I(p.Add(b, v(u(a))+60))
	af = *I(p.Add(b, v(u(a))+56))
	if u(ae-af) < 61 {
		goto b
	}
	Fn40192(m, a+8, a+92)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn40164(m, a+8, a+56)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn40193(m, a+8, a+92, a+56, l3, l4)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	C = a + 80
	E = 16
	ak = *I(p.Add(b, base.MemoryEA(m, v(u(C)), 4, 4)))
	al = *I(p.Add(b, u(C)))
	if u((ak-al)>>2) < u(E) {
		F = 0
		goto i
	}
	am = Fn32914(m, a+68, a+92, E, l3)
	b = m.M
	F = am
i:
	if F == 0 {
		goto j
	}
	Fn40192(m, a+8, a+92)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn40193(m, a+8, a+92, a+80, l3, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn40193(m, a+8, a+92, a+68, l3, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	as = *I(p.Add(b, v(u(a))+56))
	at = *I(p.Add(b, v(u(a))+60))
	if as == at {
		goto f
	}
	G = a + 116
	H = 16
	au = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	av = *I(p.Add(b, u(G)))
	if u((au-av)>>2) < u(H) {
		K = 0
		goto k
	}
	aw = Fn32914(m, a+104, a+56, H, l3)
	b = m.M
	K = aw
k:
	if K == 0 {
		goto l
	}
	Fn40192(m, a+8, a+56)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn40193(m, a+8, a+116, a+56, l3, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn40193(m, a+8, a+104, a+56, l3, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aC = *I(p.Add(b, v(u(a))+120))
	aD = *I(p.Add(b, v(u(a))+116))
	if u(aC-aD) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aE = *I(p.Add(b, v(u(a))+84))
	aF = *I(p.Add(b, v(u(a))+80))
	if u(aE-aF) < 61 {
		goto c
	}
	Fn40193(m, a+176, a+116, a+80, l3, l4)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
m:
	aI = *I(p.Add(b, v(u(a))+108))
	aJ = *I(p.Add(b, v(u(a))+104))
	if u(aI-aJ) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aK = *I(p.Add(b, v(u(a))+72))
	aL = *I(p.Add(b, v(u(a))+68))
	if u(aK-aL) < 61 {
		goto d
	}
	Fn40193(m, a+128, a+104, a+68, l3, l4)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	aV = m.G0
	S = 16
	q = aV - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 56
	Fn32902(m, q+12)
	b = m.M
	m.G0 = q + S
	aW = m.G0
	T = 16
	r = aW - T
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 68
	Fn32902(m, r+12)
	b = m.M
	m.G0 = r + T
	aX = m.G0
	U = 16
	s = aX - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 80
	Fn32902(m, s+12)
	b = m.M
	m.G0 = s + U
	aY = m.G0
	V = 16
	t = aY - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 92
	Fn32902(m, t+12)
	b = m.M
	m.G0 = t + V
	aZ = m.G0
	W = 16
	w = aZ - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 104
	Fn32902(m, w+12)
	b = m.M
	m.G0 = w + W
	a0 = m.G0
	X = 16
	x = a0 - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 116
	Fn32902(m, x+12)
	b = m.M
	m.G0 = x + X
	m.G0 = a + 224
	return
a:
	aO = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aP = m.G0
	L = 16
	g = aP - L
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 56
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + L
	aQ = m.G0
	N = 16
	h = aQ - N
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 68
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + N
	aR = m.G0
	O = 16
	k = aR - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 80
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + O
	aS = m.G0
	P = 16
	l = aS - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 92
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + P
	aT = m.G0
	Q = 16
	n = aT - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 104
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + Q
	aU = m.G0
	R = 16
	o = aU - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 116
	Fn32902(m, o+12)
	b = m.M
	m.G0 = o + R
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	return
b:
	Fn40188(m, a+92, a+56, l4)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
j:
	Fn40188(m, a+92, a+80, l4)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn40188(m, a+92, a+68, l4)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
l:
	Fn40188(m, a+116, a+56, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn40188(m, a+104, a+56, l4)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
c:
	Fn40188(m, a+116, a+80, l4)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto m
d:
	Fn40188(m, a+104, a+68, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn40189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, Z, a, f, aa, ab, y, z, ac, ad, ae, af, ag, ah, A, B i
	var ai, aj, ak, C, al, am, an, ao, ap, aq, ar, E, F, as, at, au i
	var G, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, H, g, aO, K, h, aP, L, k, aQ, N, l, aR i
	var O, n, aS, P, o, aT, Q, q, aU, R, r, aV, S, s, aW, T i
	var t, aX, U, w, aY, V, x i
	var e, W, X, aZ, a0, a1 j
	var a2, a3, Y d
	c = 0
	e = 0
	Z = m.G0
	a = Z - 224
	m.G0 = a
	f = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = f
	*I(p.Add(b, v(u(a))+176)) = f
	W = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = W
	X = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = X
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = W
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = X
	*I(p.Add(b, v(u(a))+152)) = f
	*I(p.Add(b, v(u(a))+128)) = f
	aZ = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = aZ
	a0 = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = a0
	a2 = *D(p.Add(b, v(u(l0))+8))
	a3 = *D(p.Add(b, v(u(l0))+32))
	Y = base.F64_mul(base.F64_add(a2, a3), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = Y
	*D(p.Add(b, v(u(a))+136)) = Y
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = e
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = e
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = e
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = e
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = e
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = e
	Fn40163(m, a+176, a+128, l1, a+116, a+104, a+92)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn40163(m, a+176, a+128, l2, a+80, a+68, a+56)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = *I(p.Add(b, v(u(a))+92))
	z = *I(p.Add(b, v(u(a))+96))
	if y == z {
		goto e
	}
	if u(z-y) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	ac = *I(p.Add(b, v(u(a))+60))
	ad = *I(p.Add(b, v(u(a))+56))
	if u(ac-ad) < 61 {
		goto b
	}
	Fn40190(m, a+8, a+92)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn40164(m, a+8, a+56)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn40191(m, a+8, a+92, a+56, l3, l4)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	A = a + 80
	B = 16
	ai = *I(p.Add(b, base.MemoryEA(m, v(u(A)), 4, 4)))
	aj = *I(p.Add(b, u(A)))
	if u((ai-aj)>>2) < u(B) {
		C = 0
		goto i
	}
	ak = Fn32914(m, a+68, a+92, B, l3)
	b = m.M
	C = ak
i:
	if C == 0 {
		goto j
	}
	Fn40190(m, a+8, a+92)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn40191(m, a+8, a+92, a+80, l3, l4)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn40191(m, a+8, a+92, a+68, l3, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	aq = *I(p.Add(b, v(u(a))+56))
	ar = *I(p.Add(b, v(u(a))+60))
	if aq == ar {
		goto f
	}
	E = a + 116
	F = 16
	as = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	at = *I(p.Add(b, u(E)))
	if u((as-at)>>2) < u(F) {
		G = 0
		goto k
	}
	au = Fn32914(m, a+104, a+56, F, l3)
	b = m.M
	G = au
k:
	if G == 0 {
		goto l
	}
	Fn40190(m, a+8, a+56)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn40191(m, a+8, a+116, a+56, l3, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn40191(m, a+8, a+104, a+56, l3, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	aA = *I(p.Add(b, v(u(a))+120))
	aB = *I(p.Add(b, v(u(a))+116))
	if u(aA-aB) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aC = *I(p.Add(b, v(u(a))+84))
	aD = *I(p.Add(b, v(u(a))+80))
	if u(aC-aD) < 61 {
		goto c
	}
	Fn40191(m, a+176, a+116, a+80, l3, l4)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
m:
	aG = *I(p.Add(b, v(u(a))+108))
	aH = *I(p.Add(b, v(u(a))+104))
	if u(aG-aH) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aI = *I(p.Add(b, v(u(a))+72))
	aJ = *I(p.Add(b, v(u(a))+68))
	if u(aI-aJ) < 61 {
		goto d
	}
	Fn40191(m, a+128, a+104, a+68, l3, l4)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	aT = m.G0
	Q = 16
	q = aT - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 56
	Fn32902(m, q+12)
	b = m.M
	m.G0 = q + Q
	aU = m.G0
	R = 16
	r = aU - R
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 68
	Fn32902(m, r+12)
	b = m.M
	m.G0 = r + R
	aV = m.G0
	S = 16
	s = aV - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 80
	Fn32902(m, s+12)
	b = m.M
	m.G0 = s + S
	aW = m.G0
	T = 16
	t = aW - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 92
	Fn32902(m, t+12)
	b = m.M
	m.G0 = t + T
	aX = m.G0
	U = 16
	w = aX - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 104
	Fn32902(m, w+12)
	b = m.M
	m.G0 = w + U
	aY = m.G0
	V = 16
	x = aY - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 116
	Fn32902(m, x+12)
	b = m.M
	m.G0 = x + V
	m.G0 = a + 224
	return
a:
	aM = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aN = m.G0
	H = 16
	g = aN - H
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 56
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + H
	aO = m.G0
	K = 16
	h = aO - K
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 68
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + K
	aP = m.G0
	L = 16
	k = aP - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 80
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + L
	aQ = m.G0
	N = 16
	l = aQ - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 92
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + N
	aR = m.G0
	O = 16
	n = aR - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 104
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + O
	aS = m.G0
	P = 16
	o = aS - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 116
	Fn32902(m, o+12)
	b = m.M
	m.G0 = o + P
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	return
b:
	Fn40188(m, a+92, a+56, l4)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
j:
	Fn40188(m, a+92, a+80, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn40188(m, a+92, a+68, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
l:
	Fn40188(m, a+116, a+56, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn40188(m, a+104, a+56, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
c:
	Fn40188(m, a+116, a+80, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto m
d:
	Fn40188(m, a+104, a+68, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn40191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn40187(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn40193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn40189(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn40270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, ab, a, f, y, z, ac, ad, A, B, ae, af, ag, ah, ai, aj i
	var C, E, ak, al, am, F, an, ao, ap, aq, ar, as, at, G, H, au i
	var av, aw, K, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, L, g, aQ, N, h, aR, O, k, aS, P i
	var l, aT, Q, n, aU, R, o, aV, S, q, aW, T, r, aX, U, s i
	var aY, V, t, aZ, W, w, a0, X, x i
	var e, a1, a2, Y, Z, a3 j
	var a4, a5, aa d
	c = 0
	e = 0
	ab = m.G0
	a = ab - 224
	m.G0 = a
	f = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = f
	*I(p.Add(b, v(u(a))+176)) = f
	y = l0 + 16
	a1 = *J(p.Add(b, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = a1
	z = l0 + 40
	a2 = *J(p.Add(b, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = a2
	*I(p.Add(b, v(u(a))+152)) = f
	*I(p.Add(b, v(u(a))+128)) = f
	Y = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = Y
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = Z
	*J(p.Add(b, v(u(a))+136)) = Y
	*J(p.Add(b, v(u(a))+160)) = Z
	a4 = *D(p.Add(b, u(y)))
	a5 = *D(p.Add(b, u(z)))
	aa = base.F64_mul(base.F64_add(a4, a5), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = aa
	*D(p.Add(b, v(u(a))+144)) = aa
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = e
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = e
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = e
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = e
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = e
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = e
	Fn40260(m, a+176, a+128, l1, a+116, a+104, a+92)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn40260(m, a+176, a+128, l2, a+80, a+68, a+56)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = *I(p.Add(b, v(u(a))+92))
	B = *I(p.Add(b, v(u(a))+96))
	if A == B {
		goto e
	}
	if u(B-A) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	ae = *I(p.Add(b, v(u(a))+60))
	af = *I(p.Add(b, v(u(a))+56))
	if u(ae-af) < 61 {
		goto b
	}
	Fn40275(m, a+8, a+92)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn40261(m, a+8, a+56)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn40276(m, a+8, a+92, a+56, l3, l4)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	C = a + 80
	E = 16
	ak = *I(p.Add(b, base.MemoryEA(m, v(u(C)), 4, 4)))
	al = *I(p.Add(b, u(C)))
	if u((ak-al)>>2) < u(E) {
		F = 0
		goto i
	}
	am = Fn33841(m, a+68, a+92, E, l3)
	b = m.M
	F = am
i:
	if F == 0 {
		goto j
	}
	Fn40275(m, a+8, a+92)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn40276(m, a+8, a+92, a+80, l3, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn40276(m, a+8, a+92, a+68, l3, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	as = *I(p.Add(b, v(u(a))+56))
	at = *I(p.Add(b, v(u(a))+60))
	if as == at {
		goto f
	}
	G = a + 116
	H = 16
	au = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	av = *I(p.Add(b, u(G)))
	if u((au-av)>>2) < u(H) {
		K = 0
		goto k
	}
	aw = Fn33841(m, a+104, a+56, H, l3)
	b = m.M
	K = aw
k:
	if K == 0 {
		goto l
	}
	Fn40275(m, a+8, a+56)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn40276(m, a+8, a+116, a+56, l3, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn40276(m, a+8, a+104, a+56, l3, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aC = *I(p.Add(b, v(u(a))+120))
	aD = *I(p.Add(b, v(u(a))+116))
	if u(aC-aD) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aE = *I(p.Add(b, v(u(a))+84))
	aF = *I(p.Add(b, v(u(a))+80))
	if u(aE-aF) < 61 {
		goto c
	}
	Fn40276(m, a+176, a+116, a+80, l3, l4)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
m:
	aI = *I(p.Add(b, v(u(a))+108))
	aJ = *I(p.Add(b, v(u(a))+104))
	if u(aI-aJ) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aK = *I(p.Add(b, v(u(a))+72))
	aL = *I(p.Add(b, v(u(a))+68))
	if u(aK-aL) < 61 {
		goto d
	}
	Fn40276(m, a+128, a+104, a+68, l3, l4)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	aV = m.G0
	S = 16
	q = aV - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 56
	Fn33826(m, q+12)
	b = m.M
	m.G0 = q + S
	aW = m.G0
	T = 16
	r = aW - T
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 68
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + T
	aX = m.G0
	U = 16
	s = aX - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 80
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + U
	aY = m.G0
	V = 16
	t = aY - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 92
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + V
	aZ = m.G0
	W = 16
	w = aZ - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 104
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + W
	a0 = m.G0
	X = 16
	x = a0 - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 116
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + X
	m.G0 = a + 224
	return
a:
	aO = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aP = m.G0
	L = 16
	g = aP - L
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 56
	Fn33826(m, g+12)
	b = m.M
	m.G0 = g + L
	aQ = m.G0
	N = 16
	h = aQ - N
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 68
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + N
	aR = m.G0
	O = 16
	k = aR - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 80
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + O
	aS = m.G0
	P = 16
	l = aS - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 92
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + P
	aT = m.G0
	Q = 16
	n = aT - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 104
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + Q
	aU = m.G0
	R = 16
	o = aU - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 116
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + R
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	return
b:
	Fn40271(m, a+92, a+56, l4)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
j:
	Fn40271(m, a+92, a+80, l4)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn40271(m, a+92, a+68, l4)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
l:
	Fn40271(m, a+116, a+56, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn40271(m, a+104, a+56, l4)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
c:
	Fn40271(m, a+116, a+80, l4)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto m
d:
	Fn40271(m, a+104, a+68, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn40272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var c, Z, a, f, aa, ab, y, z, ac, ad, ae, af, ag, ah, A, B i
	var ai, aj, ak, C, al, am, an, ao, ap, aq, ar, E, F, as, at, au i
	var G, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, H, g, aO, K, h, aP, L, k, aQ, N, l, aR i
	var O, n, aS, P, o, aT, Q, q, aU, R, r, aV, S, s, aW, T i
	var t, aX, U, w, aY, V, x i
	var e, W, X, aZ, a0, a1 j
	var a2, a3, Y d
	c = 0
	e = 0
	Z = m.G0
	a = Z - 224
	m.G0 = a
	f = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = f
	*I(p.Add(b, v(u(a))+176)) = f
	W = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = W
	X = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = X
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = W
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = X
	*I(p.Add(b, v(u(a))+152)) = f
	*I(p.Add(b, v(u(a))+128)) = f
	aZ = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = aZ
	a0 = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = a0
	a2 = *D(p.Add(b, v(u(l0))+8))
	a3 = *D(p.Add(b, v(u(l0))+32))
	Y = base.F64_mul(base.F64_add(a2, a3), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = Y
	*D(p.Add(b, v(u(a))+136)) = Y
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = e
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = e
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = e
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = e
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = e
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = e
	Fn40260(m, a+176, a+128, l1, a+116, a+104, a+92)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn40260(m, a+176, a+128, l2, a+80, a+68, a+56)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	y = *I(p.Add(b, v(u(a))+92))
	z = *I(p.Add(b, v(u(a))+96))
	if y == z {
		goto e
	}
	if u(z-y) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	ac = *I(p.Add(b, v(u(a))+60))
	ad = *I(p.Add(b, v(u(a))+56))
	if u(ac-ad) < 61 {
		goto b
	}
	Fn40273(m, a+8, a+92)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn40261(m, a+8, a+56)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn40274(m, a+8, a+92, a+56, l3, l4)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	A = a + 80
	B = 16
	ai = *I(p.Add(b, base.MemoryEA(m, v(u(A)), 4, 4)))
	aj = *I(p.Add(b, u(A)))
	if u((ai-aj)>>2) < u(B) {
		C = 0
		goto i
	}
	ak = Fn33841(m, a+68, a+92, B, l3)
	b = m.M
	C = ak
i:
	if C == 0 {
		goto j
	}
	Fn40273(m, a+8, a+92)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn40274(m, a+8, a+92, a+80, l3, l4)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn40274(m, a+8, a+92, a+68, l3, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	aq = *I(p.Add(b, v(u(a))+56))
	ar = *I(p.Add(b, v(u(a))+60))
	if aq == ar {
		goto f
	}
	E = a + 116
	F = 16
	as = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	at = *I(p.Add(b, u(E)))
	if u((as-at)>>2) < u(F) {
		G = 0
		goto k
	}
	au = Fn33841(m, a+104, a+56, F, l3)
	b = m.M
	G = au
k:
	if G == 0 {
		goto l
	}
	Fn40273(m, a+8, a+56)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn40274(m, a+8, a+116, a+56, l3, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn40274(m, a+8, a+104, a+56, l3, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	aA = *I(p.Add(b, v(u(a))+120))
	aB = *I(p.Add(b, v(u(a))+116))
	if u(aA-aB) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aC = *I(p.Add(b, v(u(a))+84))
	aD = *I(p.Add(b, v(u(a))+80))
	if u(aC-aD) < 61 {
		goto c
	}
	Fn40274(m, a+176, a+116, a+80, l3, l4)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
m:
	aG = *I(p.Add(b, v(u(a))+108))
	aH = *I(p.Add(b, v(u(a))+104))
	if u(aG-aH) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aI = *I(p.Add(b, v(u(a))+72))
	aJ = *I(p.Add(b, v(u(a))+68))
	if u(aI-aJ) < 61 {
		goto d
	}
	Fn40274(m, a+128, a+104, a+68, l3, l4)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
g:
	aT = m.G0
	Q = 16
	q = aT - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 56
	Fn33826(m, q+12)
	b = m.M
	m.G0 = q + Q
	aU = m.G0
	R = 16
	r = aU - R
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 68
	Fn33826(m, r+12)
	b = m.M
	m.G0 = r + R
	aV = m.G0
	S = 16
	s = aV - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 80
	Fn33826(m, s+12)
	b = m.M
	m.G0 = s + S
	aW = m.G0
	T = 16
	t = aW - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 92
	Fn33826(m, t+12)
	b = m.M
	m.G0 = t + T
	aX = m.G0
	U = 16
	w = aX - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 104
	Fn33826(m, w+12)
	b = m.M
	m.G0 = w + U
	aY = m.G0
	V = 16
	x = aY - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 116
	Fn33826(m, x+12)
	b = m.M
	m.G0 = x + V
	m.G0 = a + 224
	return
a:
	aM = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aN = m.G0
	H = 16
	g = aN - H
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 56
	Fn33826(m, g+12)
	b = m.M
	m.G0 = g + H
	aO = m.G0
	K = 16
	h = aO - K
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 68
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + K
	aP = m.G0
	L = 16
	k = aP - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 80
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + L
	aQ = m.G0
	N = 16
	l = aQ - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 92
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + N
	aR = m.G0
	O = 16
	n = aR - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 104
	Fn33826(m, n+12)
	b = m.M
	m.G0 = n + O
	aS = m.G0
	P = 16
	o = aS - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 116
	Fn33826(m, o+12)
	b = m.M
	m.G0 = o + P
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	return
b:
	Fn40271(m, a+92, a+56, l4)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
j:
	Fn40271(m, a+92, a+80, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn40271(m, a+92, a+68, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
l:
	Fn40271(m, a+116, a+56, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn40271(m, a+104, a+56, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
c:
	Fn40271(m, a+116, a+80, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto m
d:
	Fn40271(m, a+104, a+68, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn40274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn40270(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn40276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn40272(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn40410(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var K, aS, c, aT, aU, W, X, aV, aW, aX, aY, Y, aZ, Z, e, a0 i
	var a1, a2, a3, a4, a5, a6, n, aa, a7, o, a8, a9, ba, bb, bc, bd i
	var ab, q, be, ac, r, s, bf, bg, t, bh, bi, bj, bk, bl, ad, w i
	var bm, ae, x, bn, y, bo, bp, z, bq, br, bs, h, bt, L, bu, bv i
	var bw, bx, by, N, bz, bA, bB, bC, O, bD, af, A, bE, bF, ag, bG i
	var bH, ah, ai, bI, bJ, bK, aj, bL, ak, bM, bN, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW, al, bX, bY, bZ, b0, C, P, b1, am, b2, b3, Q i
	var an, b4, b5, ao, k, ap, b6, b7, b8, b9, aq, ca, ar, cb, as, cc i
	var at, cd, au, ce, cf, av, R, cg, ch, ci, E, aw, F, ax, cj, ay i
	var S, az, aA, ck, cl, aB, cm, aC, cn, co, cp, f, cq, aD, cr, cs i
	var G, T, ct, H, aE, cu, aF, aG, aH, cv, cw, cx, aI, U, cy, cz i
	var cA, aJ, aK i
	var l, aL, cB, cC, cD, cE, cF, cG, cH, cI, V, cJ, cK, cL, aM, cM j
	var aN, cN, aO, cO, cP, cQ, cR, cS, cT, cU j
	var aP, cV, cW, cX, cY, cZ, aQ, c0, c1, aR, c2, c3, g d
	_, _, _, _, _, _, _, _, _ = a2, a5, a6, bi, bj, bk, br, b1, ct
	K = 0
	l = 0
	aS = m.G0
	c = aS - 400
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 1))) = b(K)
	*I(p.Add(a, v(u(c))+240)) = K
	*J(p.Add(a, v(u(c))+232)) = l
	*I(p.Add(a, v(u(c))+176)) = K
	*J(p.Add(a, v(u(c))+168)) = l
	Fn40962(m, l0, c+232, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	Fn40395(m, l1, c+168, l2, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+288)) = l2
	*I(p.Add(a, v(u(c))+284)) = l1
	*I(p.Add(a, v(u(c))+280)) = 1
	*I(p.Add(a, v(u(c))+276)) = l0
	*I(p.Add(a, v(u(c))+272)) = 0
	W = *I(p.Add(a, v(u(c))+232))
	X = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+300)) = c + 392
	*I(p.Add(a, v(u(c))+296)) = c + 184
	*I(p.Add(a, v(u(c))+292)) = c + 368
	aV = base.I32_div_s(X-W, i(88))
	if u(aV) < 17 {
		goto h
	}
	aW = *I(p.Add(a, v(u(c))+172))
	aX = *I(p.Add(a, v(u(c))+168))
	aY = base.I32_div_s(aW-aX, i(88))
	if u(aY) < 17 {
		goto h
	}
	Y = 0
	*I(p.Add(a, v(u(c))+384)) = Y
	aL = 0
	*J(p.Add(a, v(u(c))+376)) = aL
	*I(p.Add(a, v(u(c))+256)) = Y
	*J(p.Add(a, v(u(c))+248)) = aL
	aZ = m.G0
	Z = 32
	e = aZ - Z
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(e))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + 320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = e
	*I(p.Add(a, v(u(e))+20)) = e + 8
	Fn29865(m, e+16)
	a = m.M
	m.G0 = e + Z
	Fn40396(m, c+232, c+320, c+376)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	Fn40396(m, c+168, c+320, c+248)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	a2 = Fn40963(m, c+320, c+376, c+248, 0, c+272)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	bj = Fn29303(m, c+248)
	a = m.M
	bk = Fn29303(m, c+376)
	a = m.M
i:
	bl = m.G0
	ad = 16
	w = bl - ad
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = c + 168
	Fn29851(m, w+12)
	a = m.M
	m.G0 = w + ad
	bm = m.G0
	ae = 16
	x = bm - ae
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = c + 232
	Fn29851(m, x+12)
	a = m.M
	m.G0 = x + ae
	bn = i(*B(p.Add(a, v(u(c))+392)))
	y = c + 184
	Fn35728(m, y)
	a = m.M
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	bp = *I(p.Add(a, v(u(y))+4))
	z = bp
m:
	if z == bo {
		goto n
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9018(m, bq, 4000)
	a = m.M
	z = z + 4
	goto m
c:
	bc = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = m.G0
	ab = 16
	q = bd - ab
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c + 168
	Fn29851(m, q+12)
	a = m.M
	m.G0 = q + ab
	be = m.G0
	ac = 16
	r = be - ac
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = c + 232
	Fn29851(m, r+12)
	a = m.M
	m.G0 = r + ac
	s = c + 184
	Fn35728(m, s)
	a = m.M
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	bg = *I(p.Add(a, v(u(s))+4))
	t = bg
o:
	if t == bf {
		goto p
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9018(m, bh, 4000)
	a = m.M
	t = t + 4
	goto o
h:
	n = W
	aa = X
q:
	if n == aa {
		goto i
	}
	a7 = *I(p.Add(a, v(u(c))+168))
	o = a7
r:
	a8 = *I(p.Add(a, v(u(c))+172))
	if o == a8 {
		goto s
	}
	a9 = Fn40964(m, c+272, n, o)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if a9 != 0 {
		o = o + 88
		goto r
	}
	goto i
e:
	a4 = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn29303(m, c+248)
	a = m.M
	a6 = Fn29303(m, c+376)
	a = m.M
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto c
s:
	bb = *I(p.Add(a, v(u(c))+236))
	n = n + 88
	aa = bb
	goto q
t:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
a:
	return d(0)
p:
	bi = Fn35729(m, s)
	a = m.M
	goto t
u:
	aP = d(0)
	if bn != 0 {
		g = aP
		goto b
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = bs
v:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == bt {
		goto w
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4)))
	if L == bu {
		goto x
	}
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	*D(p.Add(a, v(u(c))+320)) = cV
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*D(p.Add(a, v(u(c))+328)) = cW
x:
	bv = Fn40830(m, c+320, l1, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		h = h + 20
		goto v
	}
	g = aP
b:
	m.G0 = c + 400
	return g
n:
	br = Fn35729(m, y)
	a = m.M
	goto u
w:
	bx = Fn40412(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 1 {
		goto y
	}
	N = c + 320
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4))) = 0
	cD = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, u(N))) = cD
	Fn40919(m, N)
	a = m.M
	bz = *I(p.Add(a, v(u(c))+328))
	cX = Fn40385(m, bz, l1, l2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	g = cX
	goto b
y:
	bB = Fn33130(m, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 1 {
		goto z
	}
	O = c + 320
	bD = m.G0
	af = 32
	A = bD - af
	m.G0 = A
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ag = Fn33718(m, A+4, bE, bF)
	a = m.M
	bG = *I(p.Add(a, v(u(l1))+28))
	bH = *I(p.Add(a, v(u(l1))+32))
	ah = Fn33718(m, A+16, bG, bH)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = cE
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = cF
	ai = 8
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ag+ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 4))) = bI
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 8))) = cG
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ah+ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+348)), 0, 4))) = bJ
	m.G0 = A + af
	bK = *I(p.Add(a, v(u(c))+348))
	aj = *I(p.Add(a, v(u(c))+320))
	bL = *I(p.Add(a, v(u(c))+324))
	if aj == bL {
		goto A
	}
	ak = aj
B:
	cY = Fn40387(m, ak, l0, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = cY
	goto b
z:
	bN = Fn40439(m, l1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn40414(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if u(bP) <= u(bN) {
		goto C
	}
	Fn40440(m, c+184, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn40441(m, c+272, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.MemoryCopy(m, c+320, c+184, i(48))
	bT = Fn40752(m, c+184, c+272)
	a = m.M
	if bT^1 == 0 {
		goto d
	}
	Fn40751(m, c+320)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, v(u(c))+320))
	bW = *I(p.Add(a, v(u(c))+272))
	if bV != bW {
		goto d
	}
	al = *I(p.Add(a, v(u(c))+352))
	bX = *I(p.Add(a, v(u(c))+304))
	if al != bX {
		goto d
	}
	bY = *I(p.Add(a, v(u(c))+356))
	if al == bY {
		goto D
	}
	bZ = *I(p.Add(a, v(u(c))+360))
	b0 = *I(p.Add(a, v(u(c))+312))
	if bZ != b0 {
		goto d
	}
D:
	C = *I(p.Add(a, v(u(c))+184))
	P = *I(p.Add(a, v(u(c))+192))
	b1 = base.B2i32(C == P)
	if C == P {
		goto E
	}
	am = c + 184 | 4
F:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	b3 = *I(p.Add(a, v(u(c))+224))
	if C == P {
		goto G
	}
	Q = C
H:
	*I(p.Add(a, v(u(c))+320)) = Q
	if b2&1 != 0 {
		goto I
	}
	an = 24
J:
	*I(p.Add(a, v(u(c))+324)) = Q + an
	cZ = Fn40918(m, c+320, l0, l2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	g = cZ
	goto b
A:
	ak = bK
	goto B
j:
	c3 = *D(p.Add(a, v(u(c))+264))
	g = c3
	goto b
C:
	Fn34223(m, c+168, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l0))+8))
	S = c + 256
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = az
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = aM
	aA = c + 240
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = aM
	*B(p.Add(a, v(u(c))+260)) = b(az)
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = cM
	*I(p.Add(a, v(u(c))+252)) = ay
	*I(p.Add(a, v(u(c))+248)) = ay
	aN = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+152)) = aN
	*J(p.Add(a, v(u(c))+232)) = aN
	cN = *J(p.Add(a, v(u(c))+248))
	*J(p.Add(a, v(u(c))+136)) = cN
	ck = Fn40916(m, c+152, c+136)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto K
	}
	aB = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+320)) = aB
	cm = i(*B(p.Add(a, v(u(c))+244)))
	if cm != 0 {
		goto L
	}
	aC = 24
M:
	*I(p.Add(a, v(u(c))+324)) = aB + aC
	c1 = Fn40833(m, c+320, l1, l2)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	g = c1
	goto b
d:
	Fn34223(m, c+232, l0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+8))
	k = 0
	*B(p.Add(a, v(u(c))+260)) = b(k)
	*I(p.Add(a, v(u(c))+256)) = k
	*I(p.Add(a, v(u(c))+252)) = ao
	*I(p.Add(a, v(u(c))+248)) = ao
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 8))) = cH
	cI = *J(p.Add(a, v(u(c))+232))
	*J(p.Add(a, v(u(c))+376)) = cI
	V = 0
	*J(p.Add(a, v(u(c))+264)) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 8))) = V
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cJ
	*I(p.Add(a, v(u(c))+344)) = k
	*J(p.Add(a, v(u(c))+336)) = V
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+320)) = cK
	*I(p.Add(a, v(u(c))+168)) = k
	*I(p.Add(a, v(u(c))+368)) = k
	base.MemoryCopy(m, c+56, c+184, i(48))
	base.MemoryCopy(m, c+8, c+272, i(48))
	ap = c + 320
	b6 = Fn40832(m, c+56, c+8, c+168, c+368, ap, ap)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+344)) = b6
	b8 = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+336)) = b8
	b9 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+340)) = b9
	*J(p.Add(a, v(u(c))+368)) = 0
	aq = 1
N:
	ca = Fn34202(m, c+376, c+248)
	a = m.M
	if ca^1 == 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+176)) = 1
	ar = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+168)) = ar
	cb = i(*B(p.Add(a, v(u(c))+388)))
	if cb != 0 {
		goto O
	}
	as = 24
P:
	*I(p.Add(a, v(u(c))+172)) = ar + as
	Fn40758(m, c+320, c+168, c+368)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto f
	}
	at = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+168)) = at
	cd = i(*B(p.Add(a, v(u(c))+388)))
	if cd != 0 {
		goto Q
	}
	au = 24
R:
	*I(p.Add(a, v(u(c))+172)) = at + au
	aQ = Fn40759(m, c+368, c+168, l2)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto f
	}
	c0 = *D(p.Add(a, v(u(c))+264))
	if (aq|base.F64_lt(aQ, c0))&1 == 0 {
		goto S
	}
	*D(p.Add(a, v(u(c))+264)) = aQ
	cf = m.G0
	av = 16
	R = cf - av
	m.G0 = R
	cg = Fn29441(m, c+264, c+392, R+15)
	a = m.M
	m.G0 = R + av
	if cg != 0 {
		goto k
	}
S:
	Fn34189(m, c+376)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto f
	}
	aq = 0
	goto N
E:
	am = c + 228
	goto F
G:
	Q = b3
	goto H
I:
	an = 0
	goto J
k:
	F = c + 320
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	if ax == 0 {
		goto T
	}
	Fn40786(m, ax, F)
	a = m.M
	*I(p.Add(a, v(u(F))+24)) = 0
T:
	*J(p.Add(a, v(u(F))+16)) = 0
	goto j
f:
	ci = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = c + 320
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	if aw == 0 {
		goto U
	}
	Fn40786(m, aw, E)
	a = m.M
	*I(p.Add(a, v(u(E))+24)) = 0
U:
	*J(p.Add(a, v(u(E))+16)) = 0
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto a
O:
	as = 0
	goto P
Q:
	au = 0
	goto R
K:
	Fn40440(m, c+320, l1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn40441(m, c+272, l1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aO = 0
	*J(p.Add(a, v(u(c))+264)) = aO
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 8))) = aO
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 8))) = cO
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	cQ = *J(p.Add(a, u(aA)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = cQ
	cR = *J(p.Add(a, u(S)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = cR
	*J(p.Add(a, v(u(c))+376)) = cP
	cS = *J(p.Add(a, v(u(c))+232))
	*J(p.Add(a, v(u(c))+120)) = cS
	cT = *J(p.Add(a, v(u(c))+248))
	*J(p.Add(a, v(u(c))+104)) = cT
	f = Fn40917(m, c+184, c+120, c+104, c+376)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+368)) = 0
	aD = 1
V:
	cr = Fn40752(m, c+320, c+272)
	a = m.M
	if cr^1 == 0 {
		goto l
	}
	cs = *I(p.Add(a, v(u(c))+360))
	G = *I(p.Add(a, v(u(c))+320))
	T = *I(p.Add(a, v(u(c))+328))
	ct = base.B2i32(G == T)
	if G == T {
		goto W
	}
	H = G
X:
	*I(p.Add(a, v(u(c))+376)) = H
	if G == T {
		goto Y
	}
	aE = c + 320 | 4
Z:
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	aF = 1
	*I(p.Add(a, v(u(c))+384)) = aF
	if cu&aF != 0 {
		goto aa
	}
	aG = 24
ab:
	aH = H + aG
	*I(p.Add(a, v(u(c))+380)) = aH
	Fn40758(m, f, c+376, c+368)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+380)) = aH
	*I(p.Add(a, v(u(c))+376)) = H
	aR = Fn40759(m, c+368, c+376, l2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto g
	}
	c2 = *D(p.Add(a, v(u(c))+264))
	if (aD|base.F64_lt(aR, c2))&1 == 0 {
		goto ac
	}
	*D(p.Add(a, v(u(c))+264)) = aR
	cx = m.G0
	aI = 16
	U = cx - aI
	m.G0 = U
	cy = Fn29441(m, c+264, c+392, U+15)
	a = m.M
	m.G0 = U + aI
	if cy != 0 {
		goto l
	}
ac:
	Fn40751(m, c+320)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto g
	}
	aD = 0
	goto V
L:
	aC = 0
	goto M
l:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if aK == 0 {
		goto ad
	}
	Fn40786(m, aK, f)
	a = m.M
	*I(p.Add(a, v(u(f))+24)) = 0
ad:
	*J(p.Add(a, v(u(f))+16)) = 0
	goto j
g:
	cA = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if aJ == 0 {
		goto ae
	}
	Fn40786(m, aJ, f)
	a = m.M
	*I(p.Add(a, v(u(f))+24)) = 0
ae:
	*J(p.Add(a, v(u(f))+16)) = 0
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto a
W:
	H = cs
	goto X
Y:
	aE = c + 364
	goto Z
aa:
	aG = 0
	goto ab
}
func Fn41124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var c, ac, a, x, ad, ae, y, z, af, ag, A, ah, ai, B, C, aj i
	var ak, al, E, F, am, an, ao, ap, aq, ar, G, H, as, at, au, K i
	var L, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, N, f, aN, O, g, aO, P, h, aP, Q, k, aQ, R i
	var l, aR, S, n, aS, T, o, aT, U, q, aU, V, r, aV, W, s i
	var aW, X, t, aX, Y, w i
	var e, Z, aa, aY, aZ, a0 j
	var a1, a2, ab d
	c = 0
	e = 0
	ac = m.G0
	a = ac - 176
	m.G0 = a
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = Z
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = aa
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = Z
	x = l0 + 16
	aY = *J(p.Add(b, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aY
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aa
	a1 = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a2 = *D(p.Add(b, u(x)))
	ab = base.F64_mul(base.F64_add(a1, a2), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	aZ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aZ
	*D(p.Add(b, v(u(a))+112)) = ab
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = e
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = e
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = e
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = e
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = e
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = e
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *I(p.Add(b, v(u(a))+76))
	z = *I(p.Add(b, v(u(a))+80))
	if y == z {
		goto e
	}
	if u(z-y) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	af = *I(p.Add(b, v(u(a))+44))
	ag = *I(p.Add(b, v(u(a))+40))
	if u(af-ag) < 61 {
		goto b
	}
	A = a + 8
	Fn29484(m, A, a+76, l5)
	b = m.M
	Fn29506(m, A, a+40, l7)
	b = m.M
	Fn41326(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	B = a + 64
	C = 16
	aj = *I(p.Add(b, base.MemoryEA(m, v(u(B)), 4, 4)))
	ak = *I(p.Add(b, u(B)))
	if u((aj-ak)>>2) < u(C) {
		E = 0
		goto i
	}
	al = Fn29505(m, a+52, a+76, C, l3)
	b = m.M
	E = al
i:
	if E == 0 {
		goto j
	}
	F = a + 8
	Fn29288(m, F)
	b = m.M
	Fn29506(m, F, a+76, l5)
	b = m.M
	Fn41326(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn41326(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	aq = *I(p.Add(b, v(u(a))+40))
	ar = *I(p.Add(b, v(u(a))+44))
	if aq == ar {
		goto f
	}
	G = a + 100
	H = 16
	as = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	at = *I(p.Add(b, u(G)))
	if u((as-at)>>2) < u(H) {
		K = 0
		goto k
	}
	au = Fn29505(m, a+88, a+40, H, l3)
	b = m.M
	K = au
k:
	if K == 0 {
		goto l
	}
	L = a + 8
	Fn29288(m, L)
	b = m.M
	Fn29506(m, L, a+40, l7)
	b = m.M
	Fn41326(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn41326(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	az = *I(p.Add(b, v(u(a))+104))
	aA = *I(p.Add(b, v(u(a))+100))
	if u(az-aA) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aB = *I(p.Add(b, v(u(a))+68))
	aC = *I(p.Add(b, v(u(a))+64))
	if u(aB-aC) < 61 {
		goto c
	}
	Fn41326(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
	aF = *I(p.Add(b, v(u(a))+92))
	aG = *I(p.Add(b, v(u(a))+88))
	if u(aF-aG) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aH = *I(p.Add(b, v(u(a))+56))
	aI = *I(p.Add(b, v(u(a))+52))
	if u(aH-aI) < 61 {
		goto d
	}
	Fn41326(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	aS = m.G0
	T = 16
	o = aS - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 40
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	aT = m.G0
	U = 16
	q = aT - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 52
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	aU = m.G0
	V = 16
	r = aU - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 64
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	aV = m.G0
	W = 16
	s = aV - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 76
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	aW = m.G0
	X = 16
	t = aW - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 88
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	aX = m.G0
	Y = 16
	w = aX - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 100
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	m.G0 = a + 176
	return
a:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aM = m.G0
	N = 16
	f = aM - N
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 40
	Fn29485(m, f+12)
	b = m.M
	m.G0 = f + N
	aN = m.G0
	O = 16
	g = aN - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 52
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	aO = m.G0
	P = 16
	h = aO - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 64
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	aP = m.G0
	Q = 16
	k = aP - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 76
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	aQ = m.G0
	R = 16
	l = aQ - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 88
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	aR = m.G0
	S = 16
	n = aR - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 100
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	return
b:
	Fn41327(m, a+76, a+40, l4)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
j:
	Fn41327(m, a+76, a+64, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41327(m, a+76, a+52, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
l:
	Fn41327(m, a+100, a+40, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41327(m, a+88, a+40, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
c:
	Fn41327(m, a+100, a+64, l4)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto m
d:
	Fn41327(m, a+88, a+52, l4)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var c, ac, a, x, ad, ae, y, z, af, ag, A, ah, ai, B, C, aj i
	var ak, al, E, F, am, an, ao, ap, aq, ar, G, H, as, at, au, K i
	var L, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, N, f, aN, O, g, aO, P, h, aP, Q, k, aQ, R i
	var l, aR, S, n, aS, T, o, aT, U, q, aU, V, r, aV, W, s i
	var aW, X, t, aX, Y, w i
	var e, Z, aa, aY, aZ, a0 j
	var a1, a2, ab d
	c = 0
	e = 0
	ac = m.G0
	a = ac - 176
	m.G0 = a
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = Z
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = aa
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = Z
	x = l0 + 16
	aY = *J(p.Add(b, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aY
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aa
	a1 = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a2 = *D(p.Add(b, u(x)))
	ab = base.F64_mul(base.F64_add(a1, a2), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	aZ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aZ
	*D(p.Add(b, v(u(a))+112)) = ab
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = e
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = e
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = e
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = e
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = e
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = e
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *I(p.Add(b, v(u(a))+76))
	z = *I(p.Add(b, v(u(a))+80))
	if y == z {
		goto e
	}
	if u(z-y) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	af = *I(p.Add(b, v(u(a))+44))
	ag = *I(p.Add(b, v(u(a))+40))
	if u(af-ag) < 61 {
		goto b
	}
	A = a + 8
	Fn29484(m, A, a+76, l5)
	b = m.M
	Fn29506(m, A, a+40, l7)
	b = m.M
	Fn41301(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	B = a + 64
	C = 16
	aj = *I(p.Add(b, base.MemoryEA(m, v(u(B)), 4, 4)))
	ak = *I(p.Add(b, u(B)))
	if u((aj-ak)>>2) < u(C) {
		E = 0
		goto i
	}
	al = Fn29505(m, a+52, a+76, C, l3)
	b = m.M
	E = al
i:
	if E == 0 {
		goto j
	}
	F = a + 8
	Fn29288(m, F)
	b = m.M
	Fn29506(m, F, a+76, l5)
	b = m.M
	Fn41301(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn41301(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	aq = *I(p.Add(b, v(u(a))+40))
	ar = *I(p.Add(b, v(u(a))+44))
	if aq == ar {
		goto f
	}
	G = a + 100
	H = 16
	as = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	at = *I(p.Add(b, u(G)))
	if u((as-at)>>2) < u(H) {
		K = 0
		goto k
	}
	au = Fn29505(m, a+88, a+40, H, l3)
	b = m.M
	K = au
k:
	if K == 0 {
		goto l
	}
	L = a + 8
	Fn29288(m, L)
	b = m.M
	Fn29506(m, L, a+40, l7)
	b = m.M
	Fn41301(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn41301(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	az = *I(p.Add(b, v(u(a))+104))
	aA = *I(p.Add(b, v(u(a))+100))
	if u(az-aA) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aB = *I(p.Add(b, v(u(a))+68))
	aC = *I(p.Add(b, v(u(a))+64))
	if u(aB-aC) < 61 {
		goto c
	}
	Fn41301(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
	aF = *I(p.Add(b, v(u(a))+92))
	aG = *I(p.Add(b, v(u(a))+88))
	if u(aF-aG) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aH = *I(p.Add(b, v(u(a))+56))
	aI = *I(p.Add(b, v(u(a))+52))
	if u(aH-aI) < 61 {
		goto d
	}
	Fn41301(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	aS = m.G0
	T = 16
	o = aS - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 40
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	aT = m.G0
	U = 16
	q = aT - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 52
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	aU = m.G0
	V = 16
	r = aU - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 64
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	aV = m.G0
	W = 16
	s = aV - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 76
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	aW = m.G0
	X = 16
	t = aW - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 88
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	aX = m.G0
	Y = 16
	w = aX - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 100
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	m.G0 = a + 176
	return
a:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aM = m.G0
	N = 16
	f = aM - N
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 40
	Fn29485(m, f+12)
	b = m.M
	m.G0 = f + N
	aN = m.G0
	O = 16
	g = aN - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 52
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	aO = m.G0
	P = 16
	h = aO - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 64
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	aP = m.G0
	Q = 16
	k = aP - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 76
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	aQ = m.G0
	R = 16
	l = aQ - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 88
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	aR = m.G0
	S = 16
	n = aR - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 100
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	return
b:
	Fn41302(m, a+76, a+40, l4)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
j:
	Fn41302(m, a+76, a+64, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41302(m, a+76, a+52, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
l:
	Fn41302(m, a+100, a+40, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41302(m, a+88, a+40, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
c:
	Fn41302(m, a+100, a+64, l4)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto m
d:
	Fn41302(m, a+88, a+52, l4)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var c, ac, a, x, ad, ae, y, z, af, ag, A, ah, ai, B, C, aj i
	var ak, al, E, F, am, an, ao, ap, aq, ar, G, H, as, at, au, K i
	var L, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, N, f, aN, O, g, aO, P, h, aP, Q, k, aQ, R i
	var l, aR, S, n, aS, T, o, aT, U, q, aU, V, r, aV, W, s i
	var aW, X, t, aX, Y, w i
	var e, Z, aa, aY, aZ, a0 j
	var a1, a2, ab d
	c = 0
	e = 0
	ac = m.G0
	a = ac - 176
	m.G0 = a
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = Z
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = aa
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = Z
	x = l0 + 16
	aY = *J(p.Add(b, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aY
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aa
	a1 = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a2 = *D(p.Add(b, u(x)))
	ab = base.F64_mul(base.F64_add(a1, a2), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	aZ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aZ
	*D(p.Add(b, v(u(a))+112)) = ab
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = e
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = e
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = e
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = e
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = e
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = e
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *I(p.Add(b, v(u(a))+76))
	z = *I(p.Add(b, v(u(a))+80))
	if y == z {
		goto e
	}
	if u(z-y) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	af = *I(p.Add(b, v(u(a))+44))
	ag = *I(p.Add(b, v(u(a))+40))
	if u(af-ag) < 61 {
		goto b
	}
	A = a + 8
	Fn29484(m, A, a+76, l5)
	b = m.M
	Fn29506(m, A, a+40, l7)
	b = m.M
	Fn41254(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	B = a + 64
	C = 16
	aj = *I(p.Add(b, base.MemoryEA(m, v(u(B)), 4, 4)))
	ak = *I(p.Add(b, u(B)))
	if u((aj-ak)>>2) < u(C) {
		E = 0
		goto i
	}
	al = Fn29505(m, a+52, a+76, C, l3)
	b = m.M
	E = al
i:
	if E == 0 {
		goto j
	}
	F = a + 8
	Fn29288(m, F)
	b = m.M
	Fn29506(m, F, a+76, l5)
	b = m.M
	Fn41254(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn41254(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	aq = *I(p.Add(b, v(u(a))+40))
	ar = *I(p.Add(b, v(u(a))+44))
	if aq == ar {
		goto f
	}
	G = a + 100
	H = 16
	as = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	at = *I(p.Add(b, u(G)))
	if u((as-at)>>2) < u(H) {
		K = 0
		goto k
	}
	au = Fn29505(m, a+88, a+40, H, l3)
	b = m.M
	K = au
k:
	if K == 0 {
		goto l
	}
	L = a + 8
	Fn29288(m, L)
	b = m.M
	Fn29506(m, L, a+40, l7)
	b = m.M
	Fn41254(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn41254(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	az = *I(p.Add(b, v(u(a))+104))
	aA = *I(p.Add(b, v(u(a))+100))
	if u(az-aA) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aB = *I(p.Add(b, v(u(a))+68))
	aC = *I(p.Add(b, v(u(a))+64))
	if u(aB-aC) < 61 {
		goto c
	}
	Fn41254(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
	aF = *I(p.Add(b, v(u(a))+92))
	aG = *I(p.Add(b, v(u(a))+88))
	if u(aF-aG) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aH = *I(p.Add(b, v(u(a))+56))
	aI = *I(p.Add(b, v(u(a))+52))
	if u(aH-aI) < 61 {
		goto d
	}
	Fn41254(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	aS = m.G0
	T = 16
	o = aS - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 40
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	aT = m.G0
	U = 16
	q = aT - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 52
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	aU = m.G0
	V = 16
	r = aU - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 64
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	aV = m.G0
	W = 16
	s = aV - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 76
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	aW = m.G0
	X = 16
	t = aW - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 88
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	aX = m.G0
	Y = 16
	w = aX - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 100
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	m.G0 = a + 176
	return
a:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aM = m.G0
	N = 16
	f = aM - N
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 40
	Fn29485(m, f+12)
	b = m.M
	m.G0 = f + N
	aN = m.G0
	O = 16
	g = aN - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 52
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	aO = m.G0
	P = 16
	h = aO - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 64
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	aP = m.G0
	Q = 16
	k = aP - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 76
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	aQ = m.G0
	R = 16
	l = aQ - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 88
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	aR = m.G0
	S = 16
	n = aR - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 100
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	return
b:
	Fn41255(m, a+76, a+40, l4)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
j:
	Fn41255(m, a+76, a+64, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41255(m, a+76, a+52, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
l:
	Fn41255(m, a+100, a+40, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41255(m, a+88, a+40, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
c:
	Fn41255(m, a+100, a+64, l4)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto m
d:
	Fn41255(m, a+88, a+52, l4)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var c, ac, a, x, ad, ae, y, z, af, ag, A, ah, ai, B, C, aj i
	var ak, al, E, F, am, an, ao, ap, aq, ar, G, H, as, at, au, K i
	var L, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, N, f, aN, O, g, aO, P, h, aP, Q, k, aQ, R i
	var l, aR, S, n, aS, T, o, aT, U, q, aU, V, r, aV, W, s i
	var aW, X, t, aX, Y, w i
	var e, Z, aa, aY, aZ, a0 j
	var a1, a2, ab d
	c = 0
	e = 0
	ac = m.G0
	a = ac - 176
	m.G0 = a
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = Z
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = aa
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = Z
	x = l0 + 16
	aY = *J(p.Add(b, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aY
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aa
	a1 = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a2 = *D(p.Add(b, u(x)))
	ab = base.F64_mul(base.F64_add(a1, a2), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	aZ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aZ
	*D(p.Add(b, v(u(a))+112)) = ab
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = e
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = e
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = e
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = e
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = e
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = e
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *I(p.Add(b, v(u(a))+76))
	z = *I(p.Add(b, v(u(a))+80))
	if y == z {
		goto e
	}
	if u(z-y) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	af = *I(p.Add(b, v(u(a))+44))
	ag = *I(p.Add(b, v(u(a))+40))
	if u(af-ag) < 61 {
		goto b
	}
	A = a + 8
	Fn29484(m, A, a+76, l5)
	b = m.M
	Fn29506(m, A, a+40, l7)
	b = m.M
	Fn41187(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	B = a + 64
	C = 16
	aj = *I(p.Add(b, base.MemoryEA(m, v(u(B)), 4, 4)))
	ak = *I(p.Add(b, u(B)))
	if u((aj-ak)>>2) < u(C) {
		E = 0
		goto i
	}
	al = Fn29505(m, a+52, a+76, C, l3)
	b = m.M
	E = al
i:
	if E == 0 {
		goto j
	}
	F = a + 8
	Fn29288(m, F)
	b = m.M
	Fn29506(m, F, a+76, l5)
	b = m.M
	Fn41187(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn41187(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	aq = *I(p.Add(b, v(u(a))+40))
	ar = *I(p.Add(b, v(u(a))+44))
	if aq == ar {
		goto f
	}
	G = a + 100
	H = 16
	as = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	at = *I(p.Add(b, u(G)))
	if u((as-at)>>2) < u(H) {
		K = 0
		goto k
	}
	au = Fn29505(m, a+88, a+40, H, l3)
	b = m.M
	K = au
k:
	if K == 0 {
		goto l
	}
	L = a + 8
	Fn29288(m, L)
	b = m.M
	Fn29506(m, L, a+40, l7)
	b = m.M
	Fn41187(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn41187(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	az = *I(p.Add(b, v(u(a))+104))
	aA = *I(p.Add(b, v(u(a))+100))
	if u(az-aA) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aB = *I(p.Add(b, v(u(a))+68))
	aC = *I(p.Add(b, v(u(a))+64))
	if u(aB-aC) < 61 {
		goto c
	}
	Fn41187(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
	aF = *I(p.Add(b, v(u(a))+92))
	aG = *I(p.Add(b, v(u(a))+88))
	if u(aF-aG) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aH = *I(p.Add(b, v(u(a))+56))
	aI = *I(p.Add(b, v(u(a))+52))
	if u(aH-aI) < 61 {
		goto d
	}
	Fn41187(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	aS = m.G0
	T = 16
	o = aS - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 40
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	aT = m.G0
	U = 16
	q = aT - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 52
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	aU = m.G0
	V = 16
	r = aU - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 64
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	aV = m.G0
	W = 16
	s = aV - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 76
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	aW = m.G0
	X = 16
	t = aW - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 88
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	aX = m.G0
	Y = 16
	w = aX - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 100
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	m.G0 = a + 176
	return
a:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aM = m.G0
	N = 16
	f = aM - N
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 40
	Fn29485(m, f+12)
	b = m.M
	m.G0 = f + N
	aN = m.G0
	O = 16
	g = aN - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 52
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	aO = m.G0
	P = 16
	h = aO - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 64
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	aP = m.G0
	Q = 16
	k = aP - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 76
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	aQ = m.G0
	R = 16
	l = aQ - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 88
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	aR = m.G0
	S = 16
	n = aR - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 100
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	return
b:
	Fn41188(m, a+76, a+40, l4)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
j:
	Fn41188(m, a+76, a+64, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41188(m, a+76, a+52, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
l:
	Fn41188(m, a+100, a+40, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41188(m, a+88, a+40, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
c:
	Fn41188(m, a+100, a+64, l4)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto m
d:
	Fn41188(m, a+88, a+52, l4)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var c, ac, a, x, ad, ae, y, z, af, ag, A, ah, ai, B, C, aj i
	var ak, al, E, F, am, an, ao, ap, aq, ar, G, H, as, at, au, K i
	var L, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, N, f, aN, O, g, aO, P, h, aP, Q, k, aQ, R i
	var l, aR, S, n, aS, T, o, aT, U, q, aU, V, r, aV, W, s i
	var aW, X, t, aX, Y, w i
	var e, Z, aa, aY, aZ, a0 j
	var a1, a2, ab d
	c = 0
	e = 0
	ac = m.G0
	a = ac - 176
	m.G0 = a
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = Z
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = aa
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = Z
	x = l0 + 16
	aY = *J(p.Add(b, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aY
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aa
	a1 = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a2 = *D(p.Add(b, u(x)))
	ab = base.F64_mul(base.F64_add(a1, a2), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	aZ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aZ
	*D(p.Add(b, v(u(a))+112)) = ab
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = e
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = e
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = e
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = e
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = e
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = e
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *I(p.Add(b, v(u(a))+76))
	z = *I(p.Add(b, v(u(a))+80))
	if y == z {
		goto e
	}
	if u(z-y) < 64 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	af = *I(p.Add(b, v(u(a))+44))
	ag = *I(p.Add(b, v(u(a))+40))
	if u(af-ag) < 61 {
		goto b
	}
	A = a + 8
	Fn29484(m, A, a+76, l5)
	b = m.M
	Fn29506(m, A, a+40, l7)
	b = m.M
	Fn41223(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	B = a + 64
	C = 16
	aj = *I(p.Add(b, base.MemoryEA(m, v(u(B)), 4, 4)))
	ak = *I(p.Add(b, u(B)))
	if u((aj-ak)>>2) < u(C) {
		E = 0
		goto i
	}
	al = Fn29505(m, a+52, a+76, C, l3)
	b = m.M
	E = al
i:
	if E == 0 {
		goto j
	}
	F = a + 8
	Fn29288(m, F)
	b = m.M
	Fn29506(m, F, a+76, l5)
	b = m.M
	Fn41223(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn41223(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	aq = *I(p.Add(b, v(u(a))+40))
	ar = *I(p.Add(b, v(u(a))+44))
	if aq == ar {
		goto f
	}
	G = a + 100
	H = 16
	as = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	at = *I(p.Add(b, u(G)))
	if u((as-at)>>2) < u(H) {
		K = 0
		goto k
	}
	au = Fn29505(m, a+88, a+40, H, l3)
	b = m.M
	K = au
k:
	if K == 0 {
		goto l
	}
	L = a + 8
	Fn29288(m, L)
	b = m.M
	Fn29506(m, L, a+40, l7)
	b = m.M
	Fn41223(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn41223(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	az = *I(p.Add(b, v(u(a))+104))
	aA = *I(p.Add(b, v(u(a))+100))
	if u(az-aA) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	aB = *I(p.Add(b, v(u(a))+68))
	aC = *I(p.Add(b, v(u(a))+64))
	if u(aB-aC) < 61 {
		goto c
	}
	Fn41223(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
m:
	aF = *I(p.Add(b, v(u(a))+92))
	aG = *I(p.Add(b, v(u(a))+88))
	if u(aF-aG) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	aH = *I(p.Add(b, v(u(a))+56))
	aI = *I(p.Add(b, v(u(a))+52))
	if u(aH-aI) < 61 {
		goto d
	}
	Fn41223(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
g:
	aS = m.G0
	T = 16
	o = aS - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 40
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	aT = m.G0
	U = 16
	q = aT - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 52
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	aU = m.G0
	V = 16
	r = aU - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 64
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	aV = m.G0
	W = 16
	s = aV - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 76
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	aW = m.G0
	X = 16
	t = aW - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 88
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	aX = m.G0
	Y = 16
	w = aX - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 100
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	m.G0 = a + 176
	return
a:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aM = m.G0
	N = 16
	f = aM - N
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 40
	Fn29485(m, f+12)
	b = m.M
	m.G0 = f + N
	aN = m.G0
	O = 16
	g = aN - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 52
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	aO = m.G0
	P = 16
	h = aO - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 64
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	aP = m.G0
	Q = 16
	k = aP - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 76
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	aQ = m.G0
	R = 16
	l = aQ - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 88
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	aR = m.G0
	S = 16
	n = aR - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 100
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	return
b:
	Fn41224(m, a+76, a+40, l4)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
j:
	Fn41224(m, a+76, a+64, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41224(m, a+76, a+52, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
l:
	Fn41224(m, a+100, a+40, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41224(m, a+88, a+40, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
c:
	Fn41224(m, a+100, a+64, l4)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto m
d:
	Fn41224(m, a+88, a+52, l4)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var e, ae, a, y, z, af, ag, c, A, B, ah, ai, C, aj, ak, E i
	var F, al, am, an, G, H, ao, ap, aq, ar, as, at, K, L, au, av i
	var aw, N, O, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, P, g, aP, Q, h, aQ, R, k, aR, S, l i
	var aS, T, n, aT, U, o, aU, V, q, aV, W, r, aW, X, s, aX i
	var Y, t, aY, Z, w, aZ, aa, x i
	var f, a0, ab, a1, ac, a2 j
	var a3, a4, ad d
	e = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	y = l0 + 8
	a0 = *J(p.Add(b, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = a0
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	z = l0 + 24
	a1 = *J(p.Add(b, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = a1
	a3 = *D(p.Add(b, u(y)))
	a4 = *D(p.Add(b, u(z)))
	ad = base.F64_mul(base.F64_add(a3, a4), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = l3 + 1
	A = *I(p.Add(b, v(u(a))+76))
	B = *I(p.Add(b, v(u(a))+80))
	if A == B {
		goto e
	}
	if u(B-A) < 64 {
		goto b
	}
	if 99 < u(c) {
		goto b
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u(ah-ai) < 61 {
		goto b
	}
	C = a + 8
	Fn29509(m, C, a+76, l5)
	b = m.M
	Fn29506(m, C, a+40, l7)
	b = m.M
	Fn41193(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	E = a + 64
	F = 16
	al = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	am = *I(p.Add(b, u(E)))
	if u((al-am)>>2) < u(F) {
		G = 0
		goto i
	}
	an = Fn29505(m, a+52, a+76, F, c)
	b = m.M
	G = an
i:
	if G == 0 {
		goto j
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l5)
	b = m.M
	Fn41193(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41193(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	as = *I(p.Add(b, v(u(a))+40))
	at = *I(p.Add(b, v(u(a))+44))
	if as == at {
		goto f
	}
	K = a + 100
	L = 16
	au = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	av = *I(p.Add(b, u(K)))
	if u((au-av)>>2) < u(L) {
		N = 0
		goto k
	}
	aw = Fn29505(m, a+88, a+40, L, c)
	b = m.M
	N = aw
k:
	if N == 0 {
		goto l
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l7)
	b = m.M
	Fn41193(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41193(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	aB = *I(p.Add(b, v(u(a))+104))
	aC = *I(p.Add(b, v(u(a))+100))
	if u(aB-aC) < 64 {
		goto c
	}
	if 99 < u(c) {
		goto c
	}
	aD = *I(p.Add(b, v(u(a))+68))
	aE = *I(p.Add(b, v(u(a))+64))
	if u(aD-aE) < 61 {
		goto c
	}
	Fn41193(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	aH = *I(p.Add(b, v(u(a))+92))
	aI = *I(p.Add(b, v(u(a))+88))
	if u(aH-aI) < 64 {
		goto d
	}
	if 99 < u(c) {
		goto d
	}
	aJ = *I(p.Add(b, v(u(a))+56))
	aK = *I(p.Add(b, v(u(a))+52))
	if u(aJ-aK) < 61 {
		goto d
	}
	Fn41193(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
g:
	aU = m.G0
	V = 16
	q = aU - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	aV = m.G0
	W = 16
	r = aV - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	aW = m.G0
	X = 16
	s = aW - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	aX = m.G0
	Y = 16
	t = aX - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	aY = m.G0
	Z = 16
	w = aY - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	aZ = m.G0
	aa = 16
	x = aZ - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return
a:
	aN = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aO = m.G0
	P = 16
	g = aO - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	aP = m.G0
	Q = 16
	h = aP - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	aQ = m.G0
	R = 16
	k = aQ - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	aR = m.G0
	S = 16
	l = aR - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	aS = m.G0
	T = 16
	n = aS - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	aT = m.G0
	U = 16
	o = aT - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	return
b:
	Fn41188(m, a+76, a+40, l4)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto h
j:
	Fn41188(m, a+76, a+64, l4)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn41188(m, a+76, a+52, l4)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
l:
	Fn41188(m, a+100, a+40, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn41188(m, a+88, a+40, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
c:
	Fn41188(m, a+100, a+64, l4)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto m
d:
	Fn41188(m, a+88, a+52, l4)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	var a i
	Fn41173(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn41223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var e, ae, a, y, z, af, ag, c, A, B, ah, ai, C, aj, ak, E i
	var F, al, am, an, G, H, ao, ap, aq, ar, as, at, K, L, au, av i
	var aw, N, O, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, P, g, aP, Q, h, aQ, R, k, aR, S, l i
	var aS, T, n, aT, U, o, aU, V, q, aV, W, r, aW, X, s, aX i
	var Y, t, aY, Z, w, aZ, aa, x i
	var f, a0, ab, a1, ac, a2 j
	var a3, a4, ad d
	e = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	y = l0 + 8
	a0 = *J(p.Add(b, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = a0
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	z = l0 + 24
	a1 = *J(p.Add(b, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = a1
	a3 = *D(p.Add(b, u(y)))
	a4 = *D(p.Add(b, u(z)))
	ad = base.F64_mul(base.F64_add(a3, a4), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = l3 + 1
	A = *I(p.Add(b, v(u(a))+76))
	B = *I(p.Add(b, v(u(a))+80))
	if A == B {
		goto e
	}
	if u(B-A) < 64 {
		goto b
	}
	if 99 < u(c) {
		goto b
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u(ah-ai) < 61 {
		goto b
	}
	C = a + 8
	Fn29509(m, C, a+76, l5)
	b = m.M
	Fn29506(m, C, a+40, l7)
	b = m.M
	Fn41229(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	E = a + 64
	F = 16
	al = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	am = *I(p.Add(b, u(E)))
	if u((al-am)>>2) < u(F) {
		G = 0
		goto i
	}
	an = Fn29505(m, a+52, a+76, F, c)
	b = m.M
	G = an
i:
	if G == 0 {
		goto j
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l5)
	b = m.M
	Fn41229(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41229(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	as = *I(p.Add(b, v(u(a))+40))
	at = *I(p.Add(b, v(u(a))+44))
	if as == at {
		goto f
	}
	K = a + 100
	L = 16
	au = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	av = *I(p.Add(b, u(K)))
	if u((au-av)>>2) < u(L) {
		N = 0
		goto k
	}
	aw = Fn29505(m, a+88, a+40, L, c)
	b = m.M
	N = aw
k:
	if N == 0 {
		goto l
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l7)
	b = m.M
	Fn41229(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41229(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	aB = *I(p.Add(b, v(u(a))+104))
	aC = *I(p.Add(b, v(u(a))+100))
	if u(aB-aC) < 64 {
		goto c
	}
	if 99 < u(c) {
		goto c
	}
	aD = *I(p.Add(b, v(u(a))+68))
	aE = *I(p.Add(b, v(u(a))+64))
	if u(aD-aE) < 61 {
		goto c
	}
	Fn41229(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	aH = *I(p.Add(b, v(u(a))+92))
	aI = *I(p.Add(b, v(u(a))+88))
	if u(aH-aI) < 64 {
		goto d
	}
	if 99 < u(c) {
		goto d
	}
	aJ = *I(p.Add(b, v(u(a))+56))
	aK = *I(p.Add(b, v(u(a))+52))
	if u(aJ-aK) < 61 {
		goto d
	}
	Fn41229(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
g:
	aU = m.G0
	V = 16
	q = aU - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	aV = m.G0
	W = 16
	r = aV - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	aW = m.G0
	X = 16
	s = aW - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	aX = m.G0
	Y = 16
	t = aX - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	aY = m.G0
	Z = 16
	w = aY - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	aZ = m.G0
	aa = 16
	x = aZ - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return
a:
	aN = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aO = m.G0
	P = 16
	g = aO - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	aP = m.G0
	Q = 16
	h = aP - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	aQ = m.G0
	R = 16
	k = aQ - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	aR = m.G0
	S = 16
	l = aR - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	aS = m.G0
	T = 16
	n = aS - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	aT = m.G0
	U = 16
	o = aT - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	return
b:
	Fn41224(m, a+76, a+40, l4)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto h
j:
	Fn41224(m, a+76, a+64, l4)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn41224(m, a+76, a+52, l4)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
l:
	Fn41224(m, a+100, a+40, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn41224(m, a+88, a+40, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
c:
	Fn41224(m, a+100, a+64, l4)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto m
d:
	Fn41224(m, a+88, a+52, l4)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	var a i
	Fn41177(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn41254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var e, ae, a, y, z, af, ag, c, A, B, ah, ai, C, aj, ak, E i
	var F, al, am, an, G, H, ao, ap, aq, ar, as, at, K, L, au, av i
	var aw, N, O, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, P, g, aP, Q, h, aQ, R, k, aR, S, l i
	var aS, T, n, aT, U, o, aU, V, q, aV, W, r, aW, X, s, aX i
	var Y, t, aY, Z, w, aZ, aa, x i
	var f, a0, ab, a1, ac, a2 j
	var a3, a4, ad d
	e = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	y = l0 + 8
	a0 = *J(p.Add(b, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = a0
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	z = l0 + 24
	a1 = *J(p.Add(b, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = a1
	a3 = *D(p.Add(b, u(y)))
	a4 = *D(p.Add(b, u(z)))
	ad = base.F64_mul(base.F64_add(a3, a4), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = l3 + 1
	A = *I(p.Add(b, v(u(a))+76))
	B = *I(p.Add(b, v(u(a))+80))
	if A == B {
		goto e
	}
	if u(B-A) < 64 {
		goto b
	}
	if 99 < u(c) {
		goto b
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u(ah-ai) < 61 {
		goto b
	}
	C = a + 8
	Fn29509(m, C, a+76, l5)
	b = m.M
	Fn29506(m, C, a+40, l7)
	b = m.M
	Fn41260(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	E = a + 64
	F = 16
	al = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	am = *I(p.Add(b, u(E)))
	if u((al-am)>>2) < u(F) {
		G = 0
		goto i
	}
	an = Fn29505(m, a+52, a+76, F, c)
	b = m.M
	G = an
i:
	if G == 0 {
		goto j
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l5)
	b = m.M
	Fn41260(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41260(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	as = *I(p.Add(b, v(u(a))+40))
	at = *I(p.Add(b, v(u(a))+44))
	if as == at {
		goto f
	}
	K = a + 100
	L = 16
	au = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	av = *I(p.Add(b, u(K)))
	if u((au-av)>>2) < u(L) {
		N = 0
		goto k
	}
	aw = Fn29505(m, a+88, a+40, L, c)
	b = m.M
	N = aw
k:
	if N == 0 {
		goto l
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l7)
	b = m.M
	Fn41260(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41260(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	aB = *I(p.Add(b, v(u(a))+104))
	aC = *I(p.Add(b, v(u(a))+100))
	if u(aB-aC) < 64 {
		goto c
	}
	if 99 < u(c) {
		goto c
	}
	aD = *I(p.Add(b, v(u(a))+68))
	aE = *I(p.Add(b, v(u(a))+64))
	if u(aD-aE) < 61 {
		goto c
	}
	Fn41260(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	aH = *I(p.Add(b, v(u(a))+92))
	aI = *I(p.Add(b, v(u(a))+88))
	if u(aH-aI) < 64 {
		goto d
	}
	if 99 < u(c) {
		goto d
	}
	aJ = *I(p.Add(b, v(u(a))+56))
	aK = *I(p.Add(b, v(u(a))+52))
	if u(aJ-aK) < 61 {
		goto d
	}
	Fn41260(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
g:
	aU = m.G0
	V = 16
	q = aU - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	aV = m.G0
	W = 16
	r = aV - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	aW = m.G0
	X = 16
	s = aW - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	aX = m.G0
	Y = 16
	t = aX - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	aY = m.G0
	Z = 16
	w = aY - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	aZ = m.G0
	aa = 16
	x = aZ - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return
a:
	aN = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aO = m.G0
	P = 16
	g = aO - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	aP = m.G0
	Q = 16
	h = aP - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	aQ = m.G0
	R = 16
	k = aQ - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	aR = m.G0
	S = 16
	l = aR - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	aS = m.G0
	T = 16
	n = aS - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	aT = m.G0
	U = 16
	o = aT - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	return
b:
	Fn41255(m, a+76, a+40, l4)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto h
j:
	Fn41255(m, a+76, a+64, l4)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn41255(m, a+76, a+52, l4)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
l:
	Fn41255(m, a+100, a+40, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn41255(m, a+88, a+40, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
c:
	Fn41255(m, a+100, a+64, l4)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto m
d:
	Fn41255(m, a+88, a+52, l4)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	var a i
	Fn41166(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn41301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var e, ae, a, y, z, af, ag, c, A, B, ah, ai, C, aj, ak, E i
	var F, al, am, an, G, H, ao, ap, aq, ar, as, at, K, L, au, av i
	var aw, N, O, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, P, g, aP, Q, h, aQ, R, k, aR, S, l i
	var aS, T, n, aT, U, o, aU, V, q, aV, W, r, aW, X, s, aX i
	var Y, t, aY, Z, w, aZ, aa, x i
	var f, a0, ab, a1, ac, a2 j
	var a3, a4, ad d
	e = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	y = l0 + 8
	a0 = *J(p.Add(b, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = a0
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	z = l0 + 24
	a1 = *J(p.Add(b, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = a1
	a3 = *D(p.Add(b, u(y)))
	a4 = *D(p.Add(b, u(z)))
	ad = base.F64_mul(base.F64_add(a3, a4), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = l3 + 1
	A = *I(p.Add(b, v(u(a))+76))
	B = *I(p.Add(b, v(u(a))+80))
	if A == B {
		goto e
	}
	if u(B-A) < 64 {
		goto b
	}
	if 99 < u(c) {
		goto b
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u(ah-ai) < 61 {
		goto b
	}
	C = a + 8
	Fn29509(m, C, a+76, l5)
	b = m.M
	Fn29506(m, C, a+40, l7)
	b = m.M
	Fn41307(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	E = a + 64
	F = 16
	al = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	am = *I(p.Add(b, u(E)))
	if u((al-am)>>2) < u(F) {
		G = 0
		goto i
	}
	an = Fn29505(m, a+52, a+76, F, c)
	b = m.M
	G = an
i:
	if G == 0 {
		goto j
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l5)
	b = m.M
	Fn41307(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41307(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	as = *I(p.Add(b, v(u(a))+40))
	at = *I(p.Add(b, v(u(a))+44))
	if as == at {
		goto f
	}
	K = a + 100
	L = 16
	au = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	av = *I(p.Add(b, u(K)))
	if u((au-av)>>2) < u(L) {
		N = 0
		goto k
	}
	aw = Fn29505(m, a+88, a+40, L, c)
	b = m.M
	N = aw
k:
	if N == 0 {
		goto l
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l7)
	b = m.M
	Fn41307(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41307(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	aB = *I(p.Add(b, v(u(a))+104))
	aC = *I(p.Add(b, v(u(a))+100))
	if u(aB-aC) < 64 {
		goto c
	}
	if 99 < u(c) {
		goto c
	}
	aD = *I(p.Add(b, v(u(a))+68))
	aE = *I(p.Add(b, v(u(a))+64))
	if u(aD-aE) < 61 {
		goto c
	}
	Fn41307(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	aH = *I(p.Add(b, v(u(a))+92))
	aI = *I(p.Add(b, v(u(a))+88))
	if u(aH-aI) < 64 {
		goto d
	}
	if 99 < u(c) {
		goto d
	}
	aJ = *I(p.Add(b, v(u(a))+56))
	aK = *I(p.Add(b, v(u(a))+52))
	if u(aJ-aK) < 61 {
		goto d
	}
	Fn41307(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
g:
	aU = m.G0
	V = 16
	q = aU - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	aV = m.G0
	W = 16
	r = aV - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	aW = m.G0
	X = 16
	s = aW - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	aX = m.G0
	Y = 16
	t = aX - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	aY = m.G0
	Z = 16
	w = aY - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	aZ = m.G0
	aa = 16
	x = aZ - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return
a:
	aN = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aO = m.G0
	P = 16
	g = aO - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	aP = m.G0
	Q = 16
	h = aP - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	aQ = m.G0
	R = 16
	k = aQ - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	aR = m.G0
	S = 16
	l = aR - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	aS = m.G0
	T = 16
	n = aS - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	aT = m.G0
	U = 16
	o = aT - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	return
b:
	Fn41302(m, a+76, a+40, l4)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto h
j:
	Fn41302(m, a+76, a+64, l4)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn41302(m, a+76, a+52, l4)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
l:
	Fn41302(m, a+100, a+40, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn41302(m, a+88, a+40, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
c:
	Fn41302(m, a+100, a+64, l4)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto m
d:
	Fn41302(m, a+88, a+52, l4)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	var a i
	Fn41154(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn41326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var e, ae, a, y, z, af, ag, c, A, B, ah, ai, C, aj, ak, E i
	var F, al, am, an, G, H, ao, ap, aq, ar, as, at, K, L, au, av i
	var aw, N, O, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, P, g, aP, Q, h, aQ, R, k, aR, S, l i
	var aS, T, n, aT, U, o, aU, V, q, aV, W, r, aW, X, s, aX i
	var Y, t, aY, Z, w, aZ, aa, x i
	var f, a0, ab, a1, ac, a2 j
	var a3, a4, ad d
	e = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	y = l0 + 8
	a0 = *J(p.Add(b, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = a0
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	z = l0 + 24
	a1 = *J(p.Add(b, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = a1
	a3 = *D(p.Add(b, u(y)))
	a4 = *D(p.Add(b, u(z)))
	ad = base.F64_mul(base.F64_add(a3, a4), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = l3 + 1
	A = *I(p.Add(b, v(u(a))+76))
	B = *I(p.Add(b, v(u(a))+80))
	if A == B {
		goto e
	}
	if u(B-A) < 64 {
		goto b
	}
	if 99 < u(c) {
		goto b
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u(ah-ai) < 61 {
		goto b
	}
	C = a + 8
	Fn29509(m, C, a+76, l5)
	b = m.M
	Fn29506(m, C, a+40, l7)
	b = m.M
	Fn41332(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	E = a + 64
	F = 16
	al = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	am = *I(p.Add(b, u(E)))
	if u((al-am)>>2) < u(F) {
		G = 0
		goto i
	}
	an = Fn29505(m, a+52, a+76, F, c)
	b = m.M
	G = an
i:
	if G == 0 {
		goto j
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l5)
	b = m.M
	Fn41332(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41332(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	as = *I(p.Add(b, v(u(a))+40))
	at = *I(p.Add(b, v(u(a))+44))
	if as == at {
		goto f
	}
	K = a + 100
	L = 16
	au = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	av = *I(p.Add(b, u(K)))
	if u((au-av)>>2) < u(L) {
		N = 0
		goto k
	}
	aw = Fn29505(m, a+88, a+40, L, c)
	b = m.M
	N = aw
k:
	if N == 0 {
		goto l
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l7)
	b = m.M
	Fn41332(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn41332(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
f:
	aB = *I(p.Add(b, v(u(a))+104))
	aC = *I(p.Add(b, v(u(a))+100))
	if u(aB-aC) < 64 {
		goto c
	}
	if 99 < u(c) {
		goto c
	}
	aD = *I(p.Add(b, v(u(a))+68))
	aE = *I(p.Add(b, v(u(a))+64))
	if u(aD-aE) < 61 {
		goto c
	}
	Fn41332(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
m:
	aH = *I(p.Add(b, v(u(a))+92))
	aI = *I(p.Add(b, v(u(a))+88))
	if u(aH-aI) < 64 {
		goto d
	}
	if 99 < u(c) {
		goto d
	}
	aJ = *I(p.Add(b, v(u(a))+56))
	aK = *I(p.Add(b, v(u(a))+52))
	if u(aJ-aK) < 61 {
		goto d
	}
	Fn41332(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
g:
	aU = m.G0
	V = 16
	q = aU - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	aV = m.G0
	W = 16
	r = aV - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	aW = m.G0
	X = 16
	s = aW - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	aX = m.G0
	Y = 16
	t = aX - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	aY = m.G0
	Z = 16
	w = aY - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	aZ = m.G0
	aa = 16
	x = aZ - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return
a:
	aN = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aO = m.G0
	P = 16
	g = aO - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	aP = m.G0
	Q = 16
	h = aP - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	aQ = m.G0
	R = 16
	k = aQ - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	aR = m.G0
	S = 16
	l = aR - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	aS = m.G0
	T = 16
	n = aS - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	aT = m.G0
	U = 16
	o = aT - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	return
b:
	Fn41327(m, a+76, a+40, l4)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto h
j:
	Fn41327(m, a+76, a+64, l4)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn41327(m, a+76, a+52, l4)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
l:
	Fn41327(m, a+100, a+40, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn41327(m, a+88, a+40, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
c:
	Fn41327(m, a+100, a+64, l4)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto m
d:
	Fn41327(m, a+88, a+52, l4)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	var a i
	Fn41124(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ce, b, F, cf, h, cg, G, ch, ci, bl, cj, ck, bm, cl, cm, cn i
	var co, cp, cq, cr, bQ, cs, bn, ct, cu, cv, bo, cw, cx, cy, cz, cA i
	var cB, cC, cD, bR, bS, aH, cE, cF, cG, cH, cI, cJ, cK, aI, cL, cM i
	var cN, cO, cP, cQ, cR, cS, cT, cU, c, cV, cW, cX, cY, cZ, c0, c1 i
	var aJ, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, H, de, df i
	var dg, dh, di, dj, dk, dl, dm, dn, K, do, dp, dq, dr, ds, dt, L i
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, N, dE, dF, dG, dH, dI i
	var dJ, O, dK, dL, dM, dN, dO, dP, dQ, dR, dS, P, dT, dU, dV, dW i
	var dX, dY, dZ, d0, d1, Q, d2, d3, d4, d5, d6, d7, d8, d9, ea, R i
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, aK, ek, el, em, en, eo, ep i
	var ak, bp, eq, er, al, bq, es, et, am, br, eu, ev, an, bs, ew, ex i
	var ao, bt, ey, ez, ap, bu, eA, eB, aq, bv, eC, eD, ar, bw, eE, bx i
	var bT, bU, aL, as, aM, eF, at, by, eG, eH, au, bz, eI, T, av, bV i
	var eJ, eK, eL, eM, eN, eO, V, eP, eQ, eR, eS, eT, eU, eV, eW, eX i
	var eY, aN, eZ, e0, e1, e2, e3, e4, aw, bA, e5, e6, ax, bB, e7, e8 i
	var ay, bC, e9, bD, bW, bX, aO, az, aP, fa, aA, bE, fb, fc, fd, aB i
	var bF, fe, ff, aC, bG, fg, bY, fh, y, fi, fj, bZ, fk, z, fl, fm i
	var fn, fo, fp, fq, fr, fs, ft, bH, fu, fv, bI, fw, b0, fx, fy, fz i
	var fA i
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ j
	var fR, b1, bJ, b2, fS, fT, b3, bK, fU, fV, fW, fX, fY, fZ, f0, f1 j
	var f2, f3 j
	var f4, f5, k, e, q, g, b4, b5, f6, aQ, aR, f7, f8, f9, ga, W d
	var gb, aS, aT, gc, gd, ge, gf, X, gg, aU, aV, gh, gi, gj, gk, Y d
	var gl, aW, aX, gm, gn, gp, gq, Z, gr, aY, aZ, gs, gt, gu, gv, aa d
	var gw, a0, a1, gx, gy, gz, gA, ab, gB, a2, a3, gC, gD, gE, gF, ac d
	var b6, gG, a4, a5, gH, gI, gJ, gK, ad, b7, w, aD, gL, gM, gN, aE d
	var gO, bL, l, aF, gP, a6, a7, gQ, gR, gS, gT, ae, gU, gV, gW, gX d
	var a8, A, B, s, bM, t, b8, b9, gY, gZ, ca, cb, bN, bO, g0, n d
	var g1, r, g2, a9, ba, g3, g4, g5, g6, C, g7, bb, bc, g8, g9, ha d
	var hb, af, hc, bd, be, hd, he, hf, hg, E, x, aj, hh, hi, hj, aG d
	var hk, bP, o, cc, cd, hl, bf, bg, hm, hn, ho, hp, ag, hq, f, hr d
	var bh, bi, hs, ht, hu, hv, ah, hw, bj, bk, hx, hy, hz, hA, ai d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cH, cI, cO, cP, cR, cS, cX, cY, cZ, c0, c5, c6, c8, en, eo, e2
	_, _, _, _, _, _, _, _, _ = e3, fo, fr, fs, fu, fw, fx, fz, fA
	ce = m.G0
	b = ce - 656
	m.G0 = b
	F = Fn41966(m, b+32, l2)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto A
	}
	h = Fn41966(m, b+320, F)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto d
	}
	G = Fn9646(m, b+624, 322760)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto e
	}
	Fn41878(m, b+608, l1, G)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto B
	}
	bl = Fn41879(m, b+640, b+608)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto K
	}
	bQ = h + 272
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4))) = cs
	Fn29413(m, h+276, bl+4)
	a = m.M
	bn = bl + 4
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(bn)), 11, 1))))
	if -1 < ct {
		goto L
	}
	cu = *I(p.Add(a, u(bn)))
	cv = *I(p.Add(a, v(u(bn))+8))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
L:
	bo = b + 608
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(bo)), 11, 1))))
	if -1 < cw {
		goto M
	}
	cx = *I(p.Add(a, u(bo)))
	cy = *I(p.Add(a, v(u(bo))+8))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
M:
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cz {
		goto N
	}
	cA = *I(p.Add(a, u(G)))
	cB = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
N:
	cC = *I(p.Add(a, u(bQ)))
	if cC != 0 {
		goto C
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 280, 4)))
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 287, 1))))
	if bR < 0 {
		goto O
	}
	bS = bR
P:
	if bS != 0 {
		goto C
	}
	aH = Fn41819(m, b+640, -26)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 616, 8))) = 382252089436
	*I(p.Add(a, v(u(b))+612)) = 569070
	*I(p.Add(a, v(u(b))+608)) = 244392
	Fn41820(m, aH, b+608)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto Q
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	fx = Fn41816(m, c)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto A
	}
	fz = Fn7946(m, F+276)
	a = m.M
	fA = Fn41889(m, F+216)
	a = m.M
	m.G0 = b + 656
	return b0
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 10949320
	fv = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 296, 4))) = fv
	bI = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 300, 4))) = bI
	if bI == 0 {
		goto S
	}
	fw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bI, i(4), 4))), base.Ui32(i(1))))
S:
	*I(p.Add(a, u(y))) = 10948848
	f1 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 304, 8))) = f1
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+320)), 0, 8))) = f2
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+312)), 0, 8))) = f3
	b0 = y
	goto D
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10949828
	ft = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 296, 4))) = ft
	bH = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 300, 4))) = bH
	if bH == 0 {
		goto U
	}
	fu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bH, i(4), 4))), base.Ui32(i(1))))
U:
	*I(p.Add(a, u(z))) = 10949344
	fY = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 304, 8))) = fY
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+320)), 0, 8))) = fZ
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+312)), 0, 8))) = f0
	b0 = z
	goto D
d:
	fq = i(m.ExcTag)
	fX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	fr = Fn7946(m, F+276)
	a = m.M
	fs = Fn41889(m, F+216)
	a = m.M
	{
		m.ExcTag = u(fq)
		m.ExcVals[0] = v(fX)
		m.ExcPending = 1
	}
A:
	return 0
V:
	cT = Fn41869(m, l1, h)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto E
	}
	c = Fn41873(m, b, cT)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto E
	}
	cZ = Fn7946(m, h+276)
	a = m.M
	c0 = Fn41889(m, h+216)
	a = m.M
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if c1 != 0 {
		goto W
	}
	aJ = Fn41819(m, b+320, -5)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 8))) = 420906795196
	*I(p.Add(a, v(u(b))+644)) = 550692
	*I(p.Add(a, v(u(b))+640)) = 244392
	Fn41820(m, aJ, b+640)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto X
	}
	goto v
e:
	cQ = i(m.ExcTag)
	fF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cR = Fn7946(m, h+276)
	a = m.M
	cS = Fn41889(m, h+216)
	a = m.M
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(fF)
		m.ExcPending = 1
	}
	goto d
B:
	co = i(m.ExcTag)
	fC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cp {
		goto Y
	}
	cq = *I(p.Add(a, u(G)))
	cr = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(fC)
		m.ExcPending = 1
	}
	goto e
K:
	ck = i(m.ExcTag)
	fB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = b + 608
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(bm)), 11, 1))))
	if -1 < cl {
		goto Z
	}
	cm = *I(p.Add(a, u(bm)))
	cn = *I(p.Add(a, v(u(bm))+8))
	Fn9018(m, cm, cn&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(fB)
		m.ExcPending = 1
	}
	goto B
C:
	cJ = Fn18153(m, h+276, 296297)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto e
	}
	if cJ == 0 {
		goto V
	}
	aI = Fn41819(m, b+640, -37)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 616, 8))) = 395136991328
	*I(p.Add(a, v(u(b))+612)) = 569070
	*I(p.Add(a, v(u(b))+608)) = 244392
	Fn41820(m, aI, b+608)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto aa
	}
	goto v
O:
	bS = cD
	goto P
Q:
	cG = i(m.ExcTag)
	fD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = 10891920
	cH = Fn8971(m, aH+8)
	a = m.M
	cI = Fn8959(m, aH)
	a = m.M
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(fD)
		m.ExcPending = 1
	}
	goto e
aa:
	cN = i(m.ExcTag)
	fE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = 10891920
	cO = Fn8971(m, aI+8)
	a = m.M
	cP = Fn8959(m, aI)
	a = m.M
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(fE)
		m.ExcPending = 1
	}
	goto e
E:
	cW = i(m.ExcTag)
	fG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cX = Fn7946(m, h+276)
	a = m.M
	cY = Fn41889(m, h+216)
	a = m.M
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(fG)
		m.ExcPending = 1
	}
	goto d
W:
	da = base.AtomicLoad32_8u(m, i(0), i(18375408))
	if da&1 != 0 {
		goto G
	}
	db = Fn8947(m, 18375408)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto d
	}
	if db == 0 {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375400, 8))) = 4609753056924675352
	Fn8949(m, 18375408)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto d
	}
G:
	H = Fn9646(m, b+320, 543481)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = Fn41899(m, l1, H, b+624)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto ab
	}
	dl = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < dl {
		goto ac
	}
	dm = *I(p.Add(a, u(H)))
	dn = *I(p.Add(a, v(u(H))+8))
	Fn9018(m, dm, dn&2147483647)
	a = m.M
ac:
	if df == 0 {
		goto ad
	}
	K = Fn9646(m, b+320, 520228)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	f4 = Fn41900(m, l1, K)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto ae
	}
	eM = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < eM {
		goto af
	}
	eN = *I(p.Add(a, u(K)))
	eO = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, eN, eO&2147483647)
	a = m.M
af:
	V = Fn9646(m, b+320, 520220)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	n = Fn41900(m, l1, V)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto ag
	}
	eV = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if -1 < eV {
		goto ah
	}
	eW = *I(p.Add(a, u(V)))
	eX = *I(p.Add(a, v(u(V))+8))
	Fn9018(m, eW, eX&2147483647)
	a = m.M
ah:
	eY = 0
	g1 = *D(p.Add(a, base.MemoryEA(m, 0, 18375400, 8)))
	if base.F64_le(base.F64_abs(base.F64_sub(base.F64_abs(n), g1)), d(1e-10)) == eY {
		goto ai
	}
	aN = Fn41819(m, b+320, -33)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 8))) = 416611828042
	*I(p.Add(a, v(u(b))+644)) = 634416
	*I(p.Add(a, v(u(b))+640)) = 244392
	Fn41820(m, aN, b+640)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto aj
	}
	goto v
F:
	c7 = i(m.ExcTag)
	fI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c8 = Fn41816(m, c)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto d
	}
	{
		m.ExcTag = u(c7)
		m.ExcVals[0] = v(fI)
		m.ExcPending = 1
	}
	goto d
X:
	c4 = i(m.ExcTag)
	fH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = 10891920
	c5 = Fn8971(m, aJ+8)
	a = m.M
	c6 = Fn8959(m, aJ)
	a = m.M
	{
		m.ExcTag = u(c4)
		m.ExcVals[0] = v(fH)
		m.ExcPending = 1
	}
	goto F
a:
	fn = i(m.ExcTag)
	fW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	fo = Fn41816(m, c)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto d
	}
	{
		m.ExcTag = u(fn)
		m.ExcVals[0] = v(fW)
		m.ExcPending = 1
	}
	goto d
ab:
	dh = i(m.ExcTag)
	fJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	di = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < di {
		goto ak
	}
	dj = *I(p.Add(a, u(H)))
	dk = *I(p.Add(a, v(u(H))+8))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(dh)
		m.ExcVals[0] = v(fJ)
		m.ExcPending = 1
	}
	goto a
w:
	if base.F64_gt(base.F64_abs(f), d(1e-10)) == 0 {
		goto al
	}
	fd = m.G0
	aB = fd - 16
	m.G0 = aB
	bF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(bF) {
		goto am
	}
	if u(bF) < 1045430272 {
		ah = f
		goto f
	}
	hr = Fn11985(m, f, d(0), 0)
	a = m.M
	ah = hr
f:
	m.G0 = aB + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = ah
	ff = m.G0
	aC = ff - 16
	m.G0 = aC
	bG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(bG) {
		goto an
	}
	if u(bG) < 1044816030 {
		ai = d(1)
		goto g
	}
	hw = Fn11982(m, f, d(0))
	a = m.M
	ai = hw
g:
	m.G0 = aC + 16
	*D(p.Add(a, v(u(c))+16)) = ai
	bY = Fn9012(m, 328)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	y = Fn41958(m, bY, F)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto ao
	}
	goto R
ad:
	L = Fn9646(m, b+320, 252496)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = Fn41899(m, l1, L, b+608)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto ap
	}
	dB = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < dB {
		goto aq
	}
	dC = *I(p.Add(a, u(L)))
	dD = *I(p.Add(a, v(u(L))+8))
	Fn9018(m, dC, dD&2147483647)
	a = m.M
aq:
	if dv == 0 {
		goto ar
	}
	N = Fn9646(m, b+320, 252504)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	f5 = Fn41900(m, l1, N)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto as
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f5
	eJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < eJ {
		goto at
	}
	eK = *I(p.Add(a, u(N)))
	eL = *I(p.Add(a, v(u(N))+8))
	Fn9018(m, eK, eL&2147483647)
	a = m.M
at:
	g0 = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 608, 8)))
	f = g0
	goto w
ae:
	dq = i(m.ExcTag)
	fK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dr = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < dr {
		goto au
	}
	ds = *I(p.Add(a, u(K)))
	dt = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, ds, dt&2147483647)
	a = m.M
au:
	{
		m.ExcTag = u(dq)
		m.ExcVals[0] = v(fK)
		m.ExcPending = 1
	}
	goto a
ap:
	dx = i(m.ExcTag)
	fL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dy = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < dy {
		goto av
	}
	dz = *I(p.Add(a, u(L)))
	dA = *I(p.Add(a, v(u(L))+8))
	Fn9018(m, dz, dA&2147483647)
	a = m.M
av:
	{
		m.ExcTag = u(dx)
		m.ExcVals[0] = v(fL)
		m.ExcPending = 1
	}
	goto a
ar:
	O = Fn9646(m, b+320, 1071264)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	k = Fn41900(m, l1, O)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto aw
	}
	dQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	if -1 < dQ {
		goto ax
	}
	dR = *I(p.Add(a, u(O)))
	dS = *I(p.Add(a, v(u(O))+8))
	Fn9018(m, dR, dS&2147483647)
	a = m.M
ax:
	P = Fn9646(m, b+320, 1071256)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	e = Fn41900(m, l1, P)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto ay
	}
	dZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if -1 < dZ {
		goto az
	}
	d0 = *I(p.Add(a, u(P)))
	d1 = *I(p.Add(a, v(u(P))+8))
	Fn9018(m, d0, d1&2147483647)
	a = m.M
az:
	Q = Fn9646(m, b+320, 1062910)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	q = Fn41900(m, l1, Q)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto aA
	}
	d8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if -1 < d8 {
		goto aB
	}
	d9 = *I(p.Add(a, u(Q)))
	ea = *I(p.Add(a, v(u(Q))+8))
	Fn9018(m, d9, ea&2147483647)
	a = m.M
aB:
	R = Fn9646(m, b+320, 1062881)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	g = Fn41900(m, l1, R)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto aC
	}
	eh = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < eh {
		goto aD
	}
	ei = *I(p.Add(a, u(R)))
	ej = *I(p.Add(a, v(u(R))+8))
	Fn9018(m, ei, ej&2147483647)
	a = m.M
aD:
	if base.F64_le(base.F64_abs(base.F64_sub(e, g)), d(1e-10)) != 0 {
		goto x
	}
	b4 = base.F64_abs(e)
	if base.F64_le(b4, d(1e-10)) != 0 {
		goto x
	}
	b5 = *D(p.Add(a, base.MemoryEA(m, 0, 18375400, 8)))
	if base.F64_le(base.F64_abs(base.F64_sub(b4, b5)), d(1e-10)) != 0 {
		goto x
	}
	if base.F64_le(base.F64_abs(base.F64_sub(base.F64_abs(g), b5)), d(1e-10)) == 0 {
		goto aE
	}
x:
	aK = Fn41819(m, b+320, -32)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 8))) = 420906795354
	*I(p.Add(a, v(u(b))+644)) = 634416
	*I(p.Add(a, v(u(b))+640)) = 244392
	Fn41820(m, aK, b+640)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto aF
	}
	goto v
as:
	dG = i(m.ExcTag)
	fM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dH = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < dH {
		goto aG
	}
	dI = *I(p.Add(a, u(N)))
	dJ = *I(p.Add(a, v(u(N))+8))
	Fn9018(m, dI, dJ&2147483647)
	a = m.M
aG:
	{
		m.ExcTag = u(dG)
		m.ExcVals[0] = v(fM)
		m.ExcPending = 1
	}
	goto a
aw:
	dM = i(m.ExcTag)
	fN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dN = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	if -1 < dN {
		goto aH
	}
	dO = *I(p.Add(a, u(O)))
	dP = *I(p.Add(a, v(u(O))+8))
	Fn9018(m, dO, dP&2147483647)
	a = m.M
aH:
	{
		m.ExcTag = u(dM)
		m.ExcVals[0] = v(fN)
		m.ExcPending = 1
	}
	goto a
ay:
	dV = i(m.ExcTag)
	fO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dW = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if -1 < dW {
		goto aI
	}
	dX = *I(p.Add(a, u(P)))
	dY = *I(p.Add(a, v(u(P))+8))
	Fn9018(m, dX, dY&2147483647)
	a = m.M
aI:
	{
		m.ExcTag = u(dV)
		m.ExcVals[0] = v(fO)
		m.ExcPending = 1
	}
	goto a
aA:
	d4 = i(m.ExcTag)
	fP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if -1 < d5 {
		goto aJ
	}
	d6 = *I(p.Add(a, u(Q)))
	d7 = *I(p.Add(a, v(u(Q))+8))
	Fn9018(m, d6, d7&2147483647)
	a = m.M
aJ:
	{
		m.ExcTag = u(d4)
		m.ExcVals[0] = v(fP)
		m.ExcPending = 1
	}
	goto a
aC:
	ed = i(m.ExcTag)
	fQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ee = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < ee {
		goto aK
	}
	ef = *I(p.Add(a, u(R)))
	eg = *I(p.Add(a, v(u(R))+8))
	Fn9018(m, ef, eg&2147483647)
	a = m.M
aK:
	{
		m.ExcTag = u(ed)
		m.ExcVals[0] = v(fQ)
		m.ExcPending = 1
	}
	goto a
aE:
	ep = m.G0
	ak = ep - 16
	m.G0 = ak
	bp = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bp) {
		goto aL
	}
	if u(bp) < 1044816030 {
		W = d(1)
		goto h
	}
	f6 = Fn11982(m, e, d(0))
	a = m.M
	W = f6
h:
	m.G0 = ak + 16
	er = m.G0
	al = er - 16
	m.G0 = al
	bq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(bq) {
		goto aM
	}
	if u(bq) < 1045430272 {
		X = g
		goto i
	}
	gb = Fn11985(m, g, d(0), 0)
	a = m.M
	X = gb
i:
	m.G0 = al + 16
	et = m.G0
	am = et - 16
	m.G0 = am
	br = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(br) {
		goto aN
	}
	if u(br) < 1045430272 {
		Y = k
		goto j
	}
	gg = Fn11985(m, k, d(0), 0)
	a = m.M
	Y = gg
j:
	m.G0 = am + 16
	ev = m.G0
	an = ev - 16
	m.G0 = an
	bs = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bs) {
		goto aO
	}
	if u(bs) < 1045430272 {
		Z = e
		goto k
	}
	gl = Fn11985(m, e, d(0), 0)
	a = m.M
	Z = gl
k:
	m.G0 = an + 16
	ex = m.G0
	ao = ex - 16
	m.G0 = ao
	bt = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(bt) {
		goto aP
	}
	if u(bt) < 1044816030 {
		aa = d(1)
		goto l
	}
	gr = Fn11982(m, g, d(0))
	a = m.M
	aa = gr
l:
	m.G0 = ao + 16
	ez = m.G0
	ap = ez - 16
	m.G0 = ap
	bu = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(bu) {
		goto aQ
	}
	if u(bu) < 1045430272 {
		ab = q
		goto m
	}
	gw = Fn11985(m, q, d(0), 0)
	a = m.M
	ab = gw
m:
	m.G0 = ap + 16
	eB = m.G0
	aq = eB - 16
	m.G0 = aq
	bv = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(bv) {
		goto aR
	}
	if u(bv) < 1044816030 {
		ac = d(1)
		goto n
	}
	gB = Fn11982(m, q, d(0))
	a = m.M
	ac = gB
n:
	m.G0 = aq + 16
	b6 = base.F64_mul(W, X)
	eD = m.G0
	ar = eD - 16
	m.G0 = ar
	bw = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(bw) {
		goto aS
	}
	if u(bw) < 1044816030 {
		ad = d(1)
		goto o
	}
	gG = Fn11982(m, k, d(0))
	a = m.M
	ad = gG
o:
	m.G0 = ar + 16
	b7 = base.F64_mul(Z, aa)
	w = base.F64_sub(base.F64_mul(b6, ad), base.F64_mul(ac, b7))
	aD = base.F64_sub(base.F64_mul(b7, ab), base.F64_mul(b6, Y))
	if base.F64_eq(aD, aD)&base.F64_eq(w, w) != 0 {
		goto aT
	}
	l = base.F64_add(w, aD)
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	aF = base.F64_sub(l, k)
	eF = m.G0
	at = eF - 16
	m.G0 = at
	by = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(aF))>>32)) & 2147483647
	if 1072243195 < u(by) {
		goto aU
	}
	if u(by) < 1044816030 {
		ae = d(1)
		goto p
	}
	gP = Fn11982(m, aF, d(0))
	a = m.M
	ae = gP
p:
	m.G0 = at + 16
	eH = m.G0
	au = eH - 16
	m.G0 = au
	bz = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bz) {
		goto aV
	}
	if u(bz) < 1044381696 {
		a8 = e
		goto y
	}
	gU = Fn11988(m, e, d(0), 0)
	a = m.M
	a8 = gU
y:
	m.G0 = au + 16
	A = base.F64_div(base.F64_neg(ae), a8)
	b2 = base.I64_reinterpret_f64(A)
	T = base.I32_wrap_i64(j(v(b2)>>32)) & 2147483647
	if u(T) < 1141899264 {
		goto aW
	}
	if base.F64_ne(A, A) != 0 {
		bN = A
		goto z
	}
	bO = base.F64_copysign(d(1.5707963267948966), A)
H:
	f = bO
	goto w
aF:
	em = i(m.ExcTag)
	fR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = 10891920
	en = Fn8971(m, aK+8)
	a = m.M
	eo = Fn8959(m, aK)
	a = m.M
	{
		m.ExcTag = u(em)
		m.ExcVals[0] = v(fR)
		m.ExcPending = 1
	}
	goto a
aL:
	if !(u(bp) < 2146435072) {
		W = base.F64_sub(e, e)
		goto h
	}
	eq = Fn11984(m, e, ak)
	a = m.M
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	aR = *D(p.Add(a, u(ak)))
	switch eq & 3 {
	default:
	case 1:
		goto aX
	case 2:
		goto aY
	case 3:
		goto aZ
	}
	f7 = Fn11982(m, aR, aQ)
	a = m.M
	W = f7
	goto h
aZ:
	ga = Fn11985(m, aR, aQ, 1)
	a = m.M
	W = ga
	goto h
aY:
	f9 = Fn11982(m, aR, aQ)
	a = m.M
	W = base.F64_neg(f9)
	goto h
aX:
	f8 = Fn11985(m, aR, aQ, 1)
	a = m.M
	W = base.F64_neg(f8)
	goto h
aM:
	if !(u(bq) < 2146435072) {
		X = base.F64_sub(g, g)
		goto i
	}
	es = Fn11984(m, g, al)
	a = m.M
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	aT = *D(p.Add(a, u(al)))
	switch es & 3 {
	default:
	case 1:
		goto a0
	case 2:
		goto a1
	case 3:
		goto a2
	}
	gc = Fn11985(m, aT, aS, 1)
	a = m.M
	X = gc
	goto i
a2:
	gf = Fn11982(m, aT, aS)
	a = m.M
	X = base.F64_neg(gf)
	goto i
a1:
	ge = Fn11985(m, aT, aS, 1)
	a = m.M
	X = base.F64_neg(ge)
	goto i
a0:
	gd = Fn11982(m, aT, aS)
	a = m.M
	X = gd
	goto i
aN:
	if !(u(br) < 2146435072) {
		Y = base.F64_sub(k, k)
		goto j
	}
	eu = Fn11984(m, k, am)
	a = m.M
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	aV = *D(p.Add(a, u(am)))
	switch eu & 3 {
	default:
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
		goto a5
	}
	gh = Fn11985(m, aV, aU, 1)
	a = m.M
	Y = gh
	goto j
a5:
	gk = Fn11982(m, aV, aU)
	a = m.M
	Y = base.F64_neg(gk)
	goto j
a4:
	gj = Fn11985(m, aV, aU, 1)
	a = m.M
	Y = base.F64_neg(gj)
	goto j
a3:
	gi = Fn11982(m, aV, aU)
	a = m.M
	Y = gi
	goto j
aO:
	if !(u(bs) < 2146435072) {
		Z = base.F64_sub(e, e)
		goto k
	}
	ew = Fn11984(m, e, an)
	a = m.M
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8)))
	aX = *D(p.Add(a, u(an)))
	switch ew & 3 {
	default:
	case 1:
		goto a6
	case 2:
		goto a7
	case 3:
		goto a8
	}
	gm = Fn11985(m, aX, aW, 1)
	a = m.M
	Z = gm
	goto k
a8:
	gq = Fn11982(m, aX, aW)
	a = m.M
	Z = base.F64_neg(gq)
	goto k
a7:
	gp = Fn11985(m, aX, aW, 1)
	a = m.M
	Z = base.F64_neg(gp)
	goto k
a6:
	gn = Fn11982(m, aX, aW)
	a = m.M
	Z = gn
	goto k
aP:
	if !(u(bt) < 2146435072) {
		aa = base.F64_sub(g, g)
		goto l
	}
	ey = Fn11984(m, g, ao)
	a = m.M
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	aZ = *D(p.Add(a, u(ao)))
	switch ey & 3 {
	default:
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	}
	gs = Fn11982(m, aZ, aY)
	a = m.M
	aa = gs
	goto l
bb:
	gv = Fn11985(m, aZ, aY, 1)
	a = m.M
	aa = gv
	goto l
ba:
	gu = Fn11982(m, aZ, aY)
	a = m.M
	aa = base.F64_neg(gu)
	goto l
a9:
	gt = Fn11985(m, aZ, aY, 1)
	a = m.M
	aa = base.F64_neg(gt)
	goto l
aQ:
	if !(u(bu) < 2146435072) {
		ab = base.F64_sub(q, q)
		goto m
	}
	eA = Fn11984(m, q, ap)
	a = m.M
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	a1 = *D(p.Add(a, u(ap)))
	switch eA & 3 {
	default:
	case 1:
		goto bc
	case 2:
		goto bd
	case 3:
		goto be
	}
	gx = Fn11985(m, a1, a0, 1)
	a = m.M
	ab = gx
	goto m
be:
	gA = Fn11982(m, a1, a0)
	a = m.M
	ab = base.F64_neg(gA)
	goto m
bd:
	gz = Fn11985(m, a1, a0, 1)
	a = m.M
	ab = base.F64_neg(gz)
	goto m
bc:
	gy = Fn11982(m, a1, a0)
	a = m.M
	ab = gy
	goto m
aR:
	if !(u(bv) < 2146435072) {
		ac = base.F64_sub(q, q)
		goto n
	}
	eC = Fn11984(m, q, aq)
	a = m.M
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8)))
	a3 = *D(p.Add(a, u(aq)))
	switch eC & 3 {
	default:
	case 1:
		goto bf
	case 2:
		goto bg
	case 3:
		goto bh
	}
	gC = Fn11982(m, a3, a2)
	a = m.M
	ac = gC
	goto n
bh:
	gF = Fn11985(m, a3, a2, 1)
	a = m.M
	ac = gF
	goto n
bg:
	gE = Fn11982(m, a3, a2)
	a = m.M
	ac = base.F64_neg(gE)
	goto n
bf:
	gD = Fn11985(m, a3, a2, 1)
	a = m.M
	ac = base.F64_neg(gD)
	goto n
aS:
	if !(u(bw) < 2146435072) {
		ad = base.F64_sub(k, k)
		goto o
	}
	eE = Fn11984(m, k, ar)
	a = m.M
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	a5 = *D(p.Add(a, u(ar)))
	switch eE & 3 {
	default:
	case 1:
		goto bi
	case 2:
		goto bj
	case 3:
		goto bk
	}
	gH = Fn11982(m, a5, a4)
	a = m.M
	ad = gH
	goto o
bk:
	gK = Fn11985(m, a5, a4, 1)
	a = m.M
	ad = gK
	goto o
bj:
	gJ = Fn11982(m, a5, a4)
	a = m.M
	ad = base.F64_neg(gJ)
	goto o
bi:
	gI = Fn11985(m, a5, a4, 1)
	a = m.M
	ad = base.F64_neg(gI)
	goto o
aT:
	b1 = base.I64_reinterpret_f64(aD)
	bx = base.I32_wrap_i64(j(v(b1) >> 32))
	bT = base.I32_wrap_i64(b1)
	if bx+-1072693248|bT == 0 {
		gL = Fn11980(m, w)
		a = m.M
		l = gL
		goto b
	}
	bU = i(u(bx)>>30) & 2
	bJ = base.I64_reinterpret_f64(w)
	aL = bU | base.I32_wrap_i64(j(v(bJ)>>63))
	as = base.I32_wrap_i64(j(v(bJ)>>32)) & 2147483647
	if as|base.I32_wrap_i64(bJ) != 0 {
		goto bl
	}
	switch aL {
	default:
		bL = w
	case 2:
		goto bm
	case 3:
		goto bn
	}
I:
	l = bL
	goto b
bl:
	aM = bx & 2147483647
	if aM|bT != 0 {
		goto bo
	}
	l = base.F64_copysign(d(1.5707963267948966), w)
	goto b
bn:
	l = d(-3.141592653589793)
	goto b
bm:
	l = d(3.141592653589793)
	goto b
bo:
	if aM != 2146435072 {
		goto bp
	}
	if as == 2146435072 {
		gM = *D(p.Add(a, base.MemoryEA(m, v(u(aL<<3)), 9826144, 8)))
		l = gM
		goto b
	}
	gO = *D(p.Add(a, base.MemoryEA(m, v(u(aL<<3)), 9826176, 8)))
	bL = gO
	goto I
bp:
	if as == 2146435072 {
		goto bq
	}
	if u(as) <= u(aM+67108864) {
		goto br
	}
bq:
	l = base.F64_copysign(d(1.5707963267948966), w)
	goto b
br:
	if bU == 0 {
		goto bs
	}
	if u(as+67108864) < u(aM) {
		aE = d(0)
		goto bt
	}
bs:
	gN = Fn11980(m, base.F64_abs(base.F64_div(w, aD)))
	a = m.M
	aE = gN
bt:
	switch aL {
	default:
		bL = aE
		goto I
	case 1:
		goto bu
	case 2:
		goto bv
	case 3:
	}
	l = base.F64_add(base.F64_add(aE, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
bv:
	l = base.F64_sub(d(3.141592653589793), base.F64_add(aE, d(-1.2246467991473532e-16)))
	goto b
bu:
	l = base.F64_neg(aE)
	goto b
aU:
	if !(u(by) < 2146435072) {
		ae = base.F64_sub(aF, aF)
		goto p
	}
	eG = Fn11984(m, aF, at)
	a = m.M
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 8)))
	a7 = *D(p.Add(a, u(at)))
	switch eG & 3 {
	default:
	case 1:
		goto bw
	case 2:
		goto bx
	case 3:
		goto by
	}
	gQ = Fn11982(m, a7, a6)
	a = m.M
	ae = gQ
	goto p
by:
	gT = Fn11985(m, a7, a6, 1)
	a = m.M
	ae = gT
	goto p
bx:
	gS = Fn11982(m, a7, a6)
	a = m.M
	ae = base.F64_neg(gS)
	goto p
bw:
	gR = Fn11985(m, a7, a6, 1)
	a = m.M
	ae = base.F64_neg(gR)
	goto p
aV:
	if !(u(bz) < 2146435072) {
		a8 = base.F64_sub(e, e)
		goto y
	}
	eI = Fn11984(m, e, au)
	a = m.M
	gV = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	gW = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	gX = Fn11988(m, gV, gW, eI&1)
	a = m.M
	a8 = gX
	goto y
z:
	bO = bN
	goto H
aW:
	if 1071382527 < u(T) {
		goto bz
	}
	if 1044381696 <= u(T) {
		s = A
		av = -1
		goto u
	}
	bN = A
	goto z
u:
	bM = base.F64_mul(s, s)
	t = base.F64_mul(bM, bM)
	b8 = base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	b9 = base.F64_mul(bM, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(T) {
		goto bA
	}
	bO = base.F64_sub(s, base.F64_mul(s, base.F64_add(b8, b9)))
	goto H
bz:
	B = base.F64_abs(A)
	if 1072889855 < u(T) {
		goto bB
	}
	if 1072037887 < u(T) {
		goto bC
	}
	s = base.F64_div(base.F64_add(base.F64_add(B, B), d(-1)), base.F64_add(B, d(2)))
	av = 0
	goto u
bB:
	if 1073971199 < u(T) {
		goto bD
	}
	s = base.F64_div(base.F64_add(B, d(-1.5)), base.F64_add(base.F64_mul(B, d(1.5)), d(1)))
	av = 2
	goto u
bC:
	s = base.F64_div(base.F64_add(B, d(-1)), base.F64_add(B, d(1)))
	av = 1
	goto u
bD:
	s = base.F64_div(d(-1), B)
	av = 3
	goto u
bA:
	bV = av << 3
	gY = *D(p.Add(a, base.MemoryEA(m, v(u(bV)), 9826080, 8)))
	gZ = *D(p.Add(a, base.MemoryEA(m, v(u(bV)), 9826112, 8)))
	ca = base.F64_sub(gY, base.F64_sub(base.F64_sub(base.F64_mul(s, base.F64_add(b8, b9)), gZ), s))
	if b2 < 0 {
		goto bE
	}
	cb = ca
bF:
	bN = cb
	goto z
bE:
	cb = base.F64_neg(ca)
	goto bF
ag:
	eR = i(m.ExcTag)
	fS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eS = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if -1 < eS {
		goto bG
	}
	eT = *I(p.Add(a, u(V)))
	eU = *I(p.Add(a, v(u(V))+8))
	Fn9018(m, eT, eU&2147483647)
	a = m.M
bG:
	{
		m.ExcTag = u(eR)
		m.ExcVals[0] = v(fS)
		m.ExcPending = 1
	}
	goto a
ai:
	r = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 624, 8)))
	e4 = m.G0
	aw = e4 - 16
	m.G0 = aw
	bA = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(bA) {
		goto bH
	}
	if u(bA) < 1045430272 {
		C = r
		goto q
	}
	g2 = Fn11985(m, r, d(0), 0)
	a = m.M
	C = g2
q:
	m.G0 = aw + 16
	e6 = m.G0
	ax = e6 - 16
	m.G0 = ax
	bB = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(bB) {
		goto bI
	}
	if u(bB) < 1045430272 {
		af = n
		goto r
	}
	g7 = Fn11985(m, n, d(0), 0)
	a = m.M
	af = g7
r:
	m.G0 = ax + 16
	e8 = m.G0
	ay = e8 - 16
	m.G0 = ay
	bC = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(bC) {
		goto bJ
	}
	if u(bC) < 1044816030 {
		E = d(1)
		goto s
	}
	hc = Fn11982(m, r, d(0))
	a = m.M
	E = hc
s:
	m.G0 = ay + 16
	x = base.F64_neg(E)
	aj = base.F64_mul(af, base.F64_neg(C))
	if base.F64_eq(aj, aj)&base.F64_eq(x, x) != 0 {
		goto bK
	}
	o = base.F64_add(x, aj)
c:
	if base.F64_lt(base.F64_abs(aj), d(1e-50)) != 0 {
		goto bL
	}
	cc = o
bM:
	if base.F64_lt(base.F64_abs(E), d(1e-50)) != 0 {
		goto bN
	}
	cd = o
bO:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_add(f4, cd)
	fa = m.G0
	aA = fa - 16
	m.G0 = aA
	bE = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(bE) {
		goto bP
	}
	if u(bE) < 1044816030 {
		ag = d(1)
		goto t
	}
	hl = Fn11982(m, n, d(0))
	a = m.M
	ag = hl
t:
	m.G0 = aA + 16
	*D(p.Add(a, v(u(b))+320)) = base.F64_mul(C, ag)
	hq = Fn42012(m, b+320)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	f = hq
	goto w
aj:
	e1 = i(m.ExcTag)
	fT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = 10891920
	e2 = Fn8971(m, aN+8)
	a = m.M
	e3 = Fn8959(m, aN)
	a = m.M
	{
		m.ExcTag = u(e1)
		m.ExcVals[0] = v(fT)
		m.ExcPending = 1
	}
	goto a
bH:
	if !(u(bA) < 2146435072) {
		C = base.F64_sub(r, r)
		goto q
	}
	e5 = Fn11984(m, r, aw)
	a = m.M
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	ba = *D(p.Add(a, u(aw)))
	switch e5 & 3 {
	default:
	case 1:
		goto bQ
	case 2:
		goto bR
	case 3:
		goto bS
	}
	g3 = Fn11985(m, ba, a9, 1)
	a = m.M
	C = g3
	goto q
bS:
	g6 = Fn11982(m, ba, a9)
	a = m.M
	C = base.F64_neg(g6)
	goto q
bR:
	g5 = Fn11985(m, ba, a9, 1)
	a = m.M
	C = base.F64_neg(g5)
	goto q
bQ:
	g4 = Fn11982(m, ba, a9)
	a = m.M
	C = g4
	goto q
bI:
	if !(u(bB) < 2146435072) {
		af = base.F64_sub(n, n)
		goto r
	}
	e7 = Fn11984(m, n, ax)
	a = m.M
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	bc = *D(p.Add(a, u(ax)))
	switch e7 & 3 {
	default:
	case 1:
		goto bT
	case 2:
		goto bU
	case 3:
		goto bV
	}
	g8 = Fn11985(m, bc, bb, 1)
	a = m.M
	af = g8
	goto r
bV:
	hb = Fn11982(m, bc, bb)
	a = m.M
	af = base.F64_neg(hb)
	goto r
bU:
	ha = Fn11985(m, bc, bb, 1)
	a = m.M
	af = base.F64_neg(ha)
	goto r
bT:
	g9 = Fn11982(m, bc, bb)
	a = m.M
	af = g9
	goto r
bJ:
	if !(u(bC) < 2146435072) {
		E = base.F64_sub(r, r)
		goto s
	}
	e9 = Fn11984(m, r, ay)
	a = m.M
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8)))
	be = *D(p.Add(a, u(ay)))
	switch e9 & 3 {
	default:
	case 1:
		goto bW
	case 2:
		goto bX
	case 3:
		goto bY
	}
	hd = Fn11982(m, be, bd)
	a = m.M
	E = hd
	goto s
bY:
	hg = Fn11985(m, be, bd, 1)
	a = m.M
	E = hg
	goto s
bX:
	hf = Fn11982(m, be, bd)
	a = m.M
	E = base.F64_neg(hf)
	goto s
bW:
	he = Fn11985(m, be, bd, 1)
	a = m.M
	E = base.F64_neg(he)
	goto s
bK:
	b3 = base.I64_reinterpret_f64(aj)
	bD = base.I32_wrap_i64(j(v(b3) >> 32))
	bW = base.I32_wrap_i64(b3)
	if bD+-1072693248|bW == 0 {
		hh = Fn11980(m, x)
		a = m.M
		o = hh
		goto c
	}
	bX = i(u(bD)>>30) & 2
	bK = base.I64_reinterpret_f64(x)
	aO = bX | base.I32_wrap_i64(j(v(bK)>>63))
	az = base.I32_wrap_i64(j(v(bK)>>32)) & 2147483647
	if az|base.I32_wrap_i64(bK) != 0 {
		goto bZ
	}
	switch aO {
	default:
		bP = x
	case 2:
		goto b0
	case 3:
		goto b1
	}
J:
	o = bP
	goto c
bZ:
	aP = bD & 2147483647
	if aP|bW != 0 {
		goto b2
	}
	o = base.F64_copysign(d(1.5707963267948966), x)
	goto c
b1:
	o = d(-3.141592653589793)
	goto c
b0:
	o = d(3.141592653589793)
	goto c
b2:
	if aP != 2146435072 {
		goto b3
	}
	if az == 2146435072 {
		hi = *D(p.Add(a, base.MemoryEA(m, v(u(aO<<3)), 9826144, 8)))
		o = hi
		goto c
	}
	hk = *D(p.Add(a, base.MemoryEA(m, v(u(aO<<3)), 9826176, 8)))
	bP = hk
	goto J
b3:
	if az == 2146435072 {
		goto b4
	}
	if u(az) <= u(aP+67108864) {
		goto b5
	}
b4:
	o = base.F64_copysign(d(1.5707963267948966), x)
	goto c
b5:
	if bX == 0 {
		goto b6
	}
	if u(az+67108864) < u(aP) {
		aG = d(0)
		goto b7
	}
b6:
	hj = Fn11980(m, base.F64_abs(base.F64_div(x, aj)))
	a = m.M
	aG = hj
b7:
	switch aO {
	default:
		bP = aG
		goto J
	case 1:
		goto b8
	case 2:
		goto b9
	case 3:
	}
	o = base.F64_add(base.F64_add(aG, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
b9:
	o = base.F64_sub(d(3.141592653589793), base.F64_add(aG, d(-1.2246467991473532e-16)))
	goto c
b8:
	o = base.F64_neg(aG)
	goto c
bL:
	cc = d(0)
	goto bM
bN:
	cd = cc
	goto bO
bP:
	if !(u(bE) < 2146435072) {
		ag = base.F64_sub(n, n)
		goto t
	}
	fb = Fn11984(m, n, aA)
	a = m.M
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 8)))
	bg = *D(p.Add(a, u(aA)))
	switch fb & 3 {
	default:
	case 1:
		goto ca
	case 2:
		goto cb
	case 3:
		goto cc
	}
	hm = Fn11982(m, bg, bf)
	a = m.M
	ag = hm
	goto t
cc:
	hp = Fn11985(m, bg, bf, 1)
	a = m.M
	ag = hp
	goto t
cb:
	ho = Fn11982(m, bg, bf)
	a = m.M
	ag = base.F64_neg(ho)
	goto t
ca:
	hn = Fn11985(m, bg, bf, 1)
	a = m.M
	ag = base.F64_neg(hn)
	goto t
al:
	bZ = Fn9012(m, 328)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	z = Fn41958(m, bZ, F)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto cd
	}
	goto T
am:
	if !(u(bF) < 2146435072) {
		ah = base.F64_sub(f, f)
		goto f
	}
	fe = Fn11984(m, f, aB)
	a = m.M
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 8)))
	bi = *D(p.Add(a, u(aB)))
	switch fe & 3 {
	default:
	case 1:
		goto ce
	case 2:
		goto cf
	case 3:
		goto cg
	}
	hs = Fn11985(m, bi, bh, 1)
	a = m.M
	ah = hs
	goto f
cg:
	hv = Fn11982(m, bi, bh)
	a = m.M
	ah = base.F64_neg(hv)
	goto f
cf:
	hu = Fn11985(m, bi, bh, 1)
	a = m.M
	ah = base.F64_neg(hu)
	goto f
ce:
	ht = Fn11982(m, bi, bh)
	a = m.M
	ah = ht
	goto f
an:
	if !(u(bG) < 2146435072) {
		ai = base.F64_sub(f, f)
		goto g
	}
	fg = Fn11984(m, f, aC)
	a = m.M
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 8)))
	bk = *D(p.Add(a, u(aC)))
	switch fg & 3 {
	default:
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	}
	hx = Fn11982(m, bk, bj)
	a = m.M
	ai = hx
	goto g
cj:
	hA = Fn11985(m, bk, bj, 1)
	a = m.M
	ai = hA
	goto g
ci:
	hz = Fn11982(m, bk, bj)
	a = m.M
	ai = base.F64_neg(hz)
	goto g
ch:
	hy = Fn11985(m, bk, bj, 1)
	a = m.M
	ai = base.F64_neg(hy)
	goto g
ao:
	fj = i(m.ExcTag)
	fU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, bY, 328)
	a = m.M
	{
		m.ExcTag = u(fj)
		m.ExcVals[0] = v(fU)
		m.ExcPending = 1
	}
	goto a
cd:
	fm = i(m.ExcTag)
	fV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, bZ, 328)
	a = m.M
	{
		m.ExcTag = u(fm)
		m.ExcVals[0] = v(fV)
		m.ExcPending = 1
	}
	goto a
}
func Fn45566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, aM, c, e, aN, aO, aP, aQ, z, aR, aS, ag, aT, A, aU, aV i
	var aW, aX, aY, f, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, ah, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, w, bS, bT, bU i
	var bV, bW, l, bX, C, n, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, g, cf, cg, D, ai, ch, E, aj, o i
	var ak, F, ci, cj, ck, al, s, cl, G, H, cm, cn, K, am, x, an i
	var L, ao, ap, aq, N, co, O, P, cp, ar, Q, cq, R, cr, cs, ct i
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, as, h, cD, cE, T, at, cF i
	var V, au, q, av, W, cG, cH, cI, aw, t, cJ, X, Y, cK, cL, Z i
	var ax, y, ay, aa, az, aA, aB, ab, cM, ac, ad, cN, aC, ae, cO, af i
	var cP, aD, cQ, cR, cS, cT, cU, cV, cW, aE, cX, cY, cZ, c0, c1, aF i
	var aG, c2, c3, c4, aH, c5, c6, c7, aI, c8, c9, da, aJ, db, dc, aK i
	var aL, d i
	var dd, de, df, dg, dh, di, dj j
	_, _, _, _, _, _, _, _, _ = cs, cv, cx, cy, cA, cQ, cT, cV, c3
	r = 0
	aM = m.G0
	c = aM - 4096
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4092, 4))) = r
	*I(p.Add(a, v(u(c))+4088)) = r
	*I(p.Add(a, v(u(c))+4084)) = r
	*I(p.Add(a, v(u(c))+4080)) = r
	*I(p.Add(a, v(u(c))+4076)) = r
	*I(p.Add(a, v(u(c))+4072)) = r
	e = 1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		d = e
		goto b
	}
	z = l0 + 9146
	aR = Fn45567(m, l1, z, 512, 9359917)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		d = e
		goto b
	}
	ag = Fn9460(m, z, c+4092, 10)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	A = 7
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[129]))), 0, 1))))
	if aU == 0 {
		f = A
		goto f
	}
	aV = *I(p.Add(a, v(u(c))+4092))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if aW != 0 {
		f = A
		goto f
	}
	if ag < 14 {
		f = A
		goto f
	}
	aX = Fn45567(m, l1, z, 512, 9359917)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		d = e
		goto b
	}
	f = ag
f:
	aZ = Fn45568(m, l1, c+4088, 4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		d = e
		goto b
	}
	a1 = Fn45567(m, l1, l0+1710, 256, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		d = e
		goto b
	}
	a3 = Fn45567(m, l1, l0+1967, 97, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		d = e
		goto b
	}
	a5 = Fn45567(m, l1, l0+2064, 33, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		d = e
		goto b
	}
	a7 = Fn45569(m, l1, l0+7992, 3306)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		d = e
		goto b
	}
	a9 = Fn45569(m, l1, l0+7996, 60)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		d = e
		goto b
	}
	if u(f) < 14 {
		goto d
	}
	bb = Fn45569(m, l1, c+4084, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		d = e
		goto b
	}
	bd = Fn45567(m, l1, l0+3350, 512, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		d = e
		goto b
	}
	bf = Fn45567(m, l1, l0+3862, 512, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		d = e
		goto b
	}
	bh = Fn45567(m, l1, l0+4374, 512, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		d = e
		goto b
	}
	bj = Fn45567(m, l1, l0+4886, 512, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		d = e
		goto b
	}
	bl = Fn45567(m, l1, l0+5398, 512, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		d = e
		goto b
	}
	if f == 14 {
		goto d
	}
	bn = Fn45569(m, l1, c+4080, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		d = e
		goto b
	}
	if u(f) < 16 {
		goto d
	}
	bp = Fn45570(m, l1, l0+8004)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		d = e
		goto b
	}
	if f == 16 {
		goto d
	}
	br = Fn45567(m, l1, l0+8077, 256, 9359917)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		d = e
		goto b
	}
	if u(f) < 18 {
		goto d
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8024, 4)))
	bu = Fn45571(m, l1, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		d = e
		goto b
	}
	if f == 18 {
		goto d
	}
	bw = Fn45567(m, l1, l0+8040, 37, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		d = e
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17697192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8036, 4))) = ah
	if u(f) < 20 {
		goto c
	}
	by = Fn45568(m, l1, l0+8036, ah)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		d = e
		goto b
	}
	if u(f) < 22 {
		goto c
	}
	bA = Fn45567(m, l1, l0+6440, 512, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		d = e
		goto b
	}
	bC = Fn45567(m, l1, l0+6952, 512, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		d = e
		goto b
	}
	if f == 22 {
		goto c
	}
	bE = Fn45569(m, l1, c+4076, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		d = e
		goto b
	}
	if u(f) < 24 {
		goto c
	}
	bG = Fn45567(m, l1, l0+1516, 193, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		d = e
		goto b
	}
	if f == 24 {
		goto c
	}
	bI = Fn45567(m, l1, l0+5910, 512, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		d = e
		goto b
	}
	if u(f) < 26 {
		goto c
	}
	bK = Fn45567(m, l1, l0+7464, 512, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		d = e
		goto b
	}
	if f == 26 {
		goto c
	}
	bM = Fn45569(m, l1, c+4072, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		d = e
		goto b
	}
	if u(f) < 28 {
		goto c
	}
	bO = Fn45567(m, l1, l0+8333, 192, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto c
	}
	d = e
b:
	m.G0 = c + 4096
	return d
a:
	return 0
c:
	dd = j(*U(p.Add(a, v(u(c))+4088)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 9664, 8))) = dd
	bR = *I(p.Add(a, v(u(c))+4084))
	w = 0
	*B(p.Add(a, v(u(l0))+3349)) = b(base.B2i32(bR != w))
	bS = *I(p.Add(a, v(u(c))+4080))
	*B(p.Add(a, v(u(l0))+v(k[130]))) = b(base.B2i32(bS != w))
	bT = *I(p.Add(a, v(u(c))+4076))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9676, 1))) = b(base.B2i32(bT != w))
	bU = *I(p.Add(a, v(u(c))+4072))
	*B(p.Add(a, v(u(l0))+v(k[131]))) = b(base.B2i32(bU != w))
	if u(f) < 29 {
		goto e
	}
	bV = Fn45567(m, l1, c+32, 99, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		d = e
		goto b
	}
	l = Fn9646(m, c+4060, c+32)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	C = l0 + 1516
	n = Fn9646(m, c+4048, C)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto j
	}
	bZ = Fn28726(m, l, n, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto u
	}
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < b9 {
		goto v
	}
	ca = *I(p.Add(a, u(n)))
	cb = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
v:
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < cc {
		goto w
	}
	cd = *I(p.Add(a, u(l)))
	ce = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, cd, ce&2147483647)
	a = m.M
w:
	if bZ == 0 {
		goto x
	}
	g = Fn9626(m, c+4032)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = 0
	ai = Fn64572(m, cg, 65536, D, D)
	a = m.M
	if ai == D {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 2
y:
	ch = *I(p.Add(a, u(g)))
	E = 0
	aj = Fn64572(m, ch, 2, E, E)
	a = m.M
	if aj == E {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 13488
z:
	o = 0
A:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[132]))), 0, 1))))
	if ak == 47 {
		goto k
	}
	if ak == 92 {
		goto k
	}
	o = o + -1
	goto A
d:
	bQ = *I(p.Add(a, base.MemoryEA(m, 0, 17697192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8036, 4))) = bQ
	goto c
g:
	d = 1
	goto b
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10272, 1))) = b(aL)
	d = 0
	goto b
e:
	aJ = l0 + 1516
	db = Fn9471(m, aJ, 230721)
	a = m.M
	if db != 0 {
		goto B
	}
	aK = 1
C:
	aL = aK
	goto l
j:
	b5 = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < b6 {
		goto D
	}
	b7 = *I(p.Add(a, u(l)))
	b8 = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
u:
	b1 = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < b2 {
		goto E
	}
	b3 = *I(p.Add(a, u(n)))
	b4 = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto j
m:
	if f < 30 {
		goto e
	}
	cB = Fn45569(m, l1, c+4032, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto g
	}
	as = *I(p.Add(a, v(u(c))+4032))
	if u(as+-1) < 22 {
		aE = as
		goto n
	}
	h = Fn9626(m, c+32)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = 0
	at = Fn64572(m, cE, 65536, T, T)
	a = m.M
	if at == T {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 2
F:
	cF = *I(p.Add(a, u(h)))
	V = 0
	au = Fn64572(m, cF, 2, V, V)
	a = m.M
	if au == V {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 13489
G:
	q = 0
H:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[132]))), 0, 1))))
	if av == 47 {
		goto o
	}
	if av == 92 {
		goto o
	}
	q = q + -1
	goto H
I:
	cy = Fn9629(m, g)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = 0
	dh = *J(p.Add(a, k[133]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[134]))), 0, 8))) = dh
	di = *J(p.Add(a, k[135]))
	*J(p.Add(a, v(u(l0))+v(k[136]))) = di
	goto m
x:
	cx = Fn9465(m, l0+8525, c+32)
	a = m.M
	goto m
k:
	F = 0
	if o != -10 {
		s = F
		goto h
	}
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[137]))), 0, 1))))
	if ci != 112 {
		s = F
		goto h
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[138]))), 0, 1))))
	if cj != 108 {
		s = F
		goto h
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[139]))), 0, 1))))
	if ck == 95 {
		goto J
	}
	al = 0
K:
	s = al
h:
	if s == 0 {
		goto p
	}
	cl = *I(p.Add(a, u(g)))
	G = 0
	H = Fn64572(m, cl, 512, G, G)
	a = m.M
	if H == G {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = s
	cm = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = cm
p:
	cn = *I(p.Add(a, u(g)))
	K = 0
	am = Fn64572(m, cn, 128, K, K)
	a = m.M
	if am == K {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 619
L:
	x = 26
M:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[140]))), 0, 1))))
	if an == 47 {
		goto q
	}
	if an == 92 {
		goto q
	}
	L = -1
	ao = x + L
	if ao != L {
		x = ao
		goto M
	}
	ap = L
N:
	aq = ap + 513078
	N = 0
	co = *I(p.Add(a, u(g)))
	O = Fn64572(m, co, 64, N, N)
	a = m.M
	if O == N {
		goto O
	}
	if aq != 0 {
		goto P
	}
	P = 9359917
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	cp = Fn9478(m, P)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = cp
O:
	ar = 256004
	Q = 0
	cq = *I(p.Add(a, u(g)))
	R = Fn64572(m, cq, 256, Q, Q)
	a = m.M
	if R == Q {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = ar
	cr = Fn9478(m, ar)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = cr
R:
	*I(p.Add(a, v(u(c))+20)) = C
	*I(p.Add(a, v(u(c))+16)) = c + 32
	cs = Fn9627(m, g, 13488, c+16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto S
	}
	goto I
J:
	al = 305676
	goto K
S:
	cu = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = Fn9629(m, g)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
q:
	ap = x
	goto N
P:
	P = aq
	goto Q
n:
	*I(p.Add(a, v(u(l0))+v(k[141]))) = aE
	if f == 30 {
		goto e
	}
	base.MemoryFill(m, c+32, i(0), i(4000))
	cX = Fn45567(m, l1, c+32, 4000, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	switch cX + -1 {
	case 0:
		goto T
	case 1:
		goto g
	default:
	}
	c2 = 0
	*B(p.Add(a, v(u(l0))+v(k[142]))) = b(c2)
	c3 = Fn7951(m, l0+6428, c+32)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
r:
	if u(f) < 32 {
		goto e
	}
	aH = 0
	*I(p.Add(a, v(u(c))+32)) = aH
	c5 = Fn45569(m, l1, c+32, aH)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		goto g
	}
	c7 = *I(p.Add(a, v(u(c))+32))
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9677, 1))) = b(base.B2i32(c7 != aI))
	*I(p.Add(a, v(u(c))+32)) = aI
	if f == 32 {
		goto e
	}
	c8 = Fn45569(m, l1, c+32, 0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		d = 1
		goto b
	}
	da = *I(p.Add(a, v(u(c))+32))
	aL = base.B2i32(da != 0)
	goto l
o:
	W = 0
	if q != -10 {
		t = W
		goto i
	}
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[137]))), 0, 1))))
	if cG != 112 {
		t = W
		goto i
	}
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[138]))), 0, 1))))
	if cH != 108 {
		t = W
		goto i
	}
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[139]))), 0, 1))))
	if cI == 95 {
		goto U
	}
	aw = 0
V:
	t = aw
i:
	if t == 0 {
		goto s
	}
	cJ = *I(p.Add(a, u(h)))
	X = 0
	Y = Fn64572(m, cJ, 512, X, X)
	a = m.M
	if Y == X {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = t
	cK = Fn9478(m, t)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = cK
s:
	cL = *I(p.Add(a, u(h)))
	Z = 0
	ax = Fn64572(m, cL, 128, Z, Z)
	a = m.M
	if ax == Z {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 636
W:
	y = 26
X:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[140]))), 0, 1))))
	if ay == 47 {
		goto t
	}
	if ay == 92 {
		goto t
	}
	aa = -1
	az = y + aa
	if az != aa {
		y = az
		goto X
	}
	aA = aa
Y:
	aB = aA + 513078
	ab = 0
	cM = *I(p.Add(a, u(h)))
	ac = Fn64572(m, cM, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto Z
	}
	if aB != 0 {
		goto aa
	}
	ad = 9359917
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = ad
	cN = Fn9478(m, ad)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = cN
Z:
	aC = 256004
	ae = 0
	cO = *I(p.Add(a, u(h)))
	af = Fn64572(m, cO, 256, ae, ae)
	a = m.M
	if af == ae {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = aC
	cP = Fn9478(m, aC)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = cP
ac:
	aD = 3
	*I(p.Add(a, v(u(c))+4)) = aD
	*I(p.Add(a, u(c))) = C
	cQ = Fn9627(m, h, 13489, c)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto ad
	}
	cV = Fn9629(m, h)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aE = aD
	goto n
U:
	aw = 305676
	goto V
ad:
	cS = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = Fn9629(m, h)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto a
t:
	aA = y
	goto Y
aa:
	ad = aB
	goto ab
T:
	cZ = 1
	*B(p.Add(a, v(u(l0))+v(k[142]))) = b(cZ)
	c0 = i(*S(p.Add(a, v(u(l0))+v(k[143]))))
	if !(-1 < c0) {
		c1 = *I(p.Add(a, v(u(l0))+v(k[144])))
		aF = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 1))) = b(aF)
		*I(p.Add(a, v(u(l0))+v(k[145]))) = aF
		goto r
	}
	aG = 0
	*B(p.Add(a, v(u(l0))+v(k[143]))) = b(aG)
	*B(p.Add(a, v(u(l0))+v(k[144]))) = b(aG)
	goto r
B:
	dc = Fn9471(m, aJ, 20821)
	a = m.M
	aK = base.B2i32(dc == 0)
	goto C
}
func Fn53554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bs, b, bt, aj, aE, aF, T, ak, al, aG, aH, bu, aI, am, aJ, bv i
	var bw, aK, aL, V, bx, aM, by, bz, bA, W, bB, aN, bC, aO, bD, bE i
	var bF, bG, bH, bI, bJ, bK, h, an, d, c, aP, bL, o, bM, aQ, aR i
	var X, H, bN, ao, bO, aS, K, l, bP, aT, bQ, aU, aV, aW, bR, bS i
	var bT, bU, bV, q, bW, w, Y, aX, aY, ap, bX, aZ, Z, a0, bY, aq i
	var bZ, b0, b1, b2, y, a1, ar, z, r, A, a2, b3, aa, b4, a3, a4 i
	var L, N, b5, as, b6, a5, e, ab, ac, g, ad, b7, B, a6, a7, b8 i
	var C, a8, ae, b9, at, O, ca, au, cb, af, cc, P, a9, cd, ag, ce i
	var av, cf, aw, cg, ch, ci, ax, cj, ck, cl, ay, n, cm, ah, cn, az i
	var aA, ba, bb, co, bc, bd, be, bf, aB, s, cp, cq, bg, D, t, E i
	var bh, cr, ai, cs, bi, bj, Q, R, ct, aC, cu, bk, x, cv, G, cw i
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, bl, bm, bn, cI, aD i
	var cJ, bo, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX i
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd i
	var bp, de, df, dg, dh, di j
	var bq, br f
	_, _, _, _, _, _, _ = by, bB, bD, bG, ck, cD, c6
	bs = m.G0
	b = bs - 208
	m.G0 = b
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if bt != 0 {
		goto I
	}
	aj = *I(p.Add(a, u(l2)))
	if aj == 0 {
		goto J
	}
	if l3 == -1 {
		goto K
	}
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+200)), 0, 4))) = aE
	bp = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8))) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 4))) = aE
	*J(p.Add(a, v(u(b))+176)) = bp
	if u(aj+50800016) < 50800000 {
		am = 1
		goto l
	}
	aF = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if T == aF {
		am = aF
		goto l
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	al = *I(p.Add(a, u(T)))
	if ak != al {
		goto L
	}
	aI = 0
M:
	am = aI
l:
	aJ = Fn53551(m, l0, l1, am^1, b+192, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if aJ != 0 {
		goto N
	}
	bw = *I(p.Add(a, v(u(b))+180))
	aK = i(*S(p.Add(a, v(u(b))+187)))
	if aK < 0 {
		goto O
	}
	aL = aK
P:
	if aL == 0 {
		goto f
	}
	V = Fn52838(m, b+24, 3, 12187)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = 11150376
	aM = V + 4
	by = Fn9639(m, aM, 1544868, 37)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto m
	}
	bA = *I(p.Add(a, v(u(b))+176))
	W = i(*S(p.Add(a, v(u(b))+187)))
	bB = base.B2i32(W < 0)
	if W < 0 {
		goto Q
	}
	aN = b + 176
R:
	bC = *I(p.Add(a, v(u(b))+180))
	if W < 0 {
		goto S
	}
	aO = W
T:
	bD = Fn9639(m, aM, aN, aO)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto m
	}
	c6 = Fn59015(m, V)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto g
	}
f:
	c8 = i(*S(p.Add(a, v(u(b))+187)))
	if -1 < c8 {
		goto U
	}
	c9 = *I(p.Add(a, v(u(b))+176))
	da = *I(p.Add(a, v(u(b))+184))
	Fn9018(m, c9, da&2147483647)
	a = m.M
U:
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 203, 1))))
	if -1 < db {
		goto V
	}
	dc = *I(p.Add(a, v(u(b))+192))
	dd = *I(p.Add(a, v(u(b))+200))
	Fn9018(m, dc, dd&2147483647)
	a = m.M
V:
	m.G0 = b + 208
	return aJ
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cZ = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 187, 1))))
	if -1 < c0 {
		goto W
	}
	c1 = *I(p.Add(a, v(u(b))+176))
	c2 = *I(p.Add(a, v(u(b))+184))
	Fn9018(m, c1, c2&2147483647)
	a = m.M
W:
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 203, 1))))
	if -1 < c3 {
		goto X
	}
	c4 = *I(p.Add(a, v(u(b))+192))
	c5 = *I(p.Add(a, v(u(b))+200))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
g:
	return 0
c:
	cV = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cW = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < cW {
		goto Y
	}
	cX = *I(p.Add(a, v(u(b))+24))
	cY = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, cX, cY&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(cV)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto b
n:
	*I(p.Add(a, v(u(b))+8)) = a1
	ar = y + 180
	z = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if r == z {
		e = z
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	a2 = base.I32_popcnt(r)
	if 1 < u(a2) {
		goto Z
	}
	aa = (r + -1) & A
o:
	b4 = *I(p.Add(a, u(ar)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b4+aa<<2)), 0, 4)))
	if a3 == 0 {
		e = z
		goto d
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if a4 == 0 {
		e = z
		goto d
	}
	L = a4
aa:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if N == A {
		goto ab
	}
	if 1 < u(a2) {
		goto ac
	}
	as = N & (r + -1)
p:
	if as != aa {
		e = z
		goto d
	}
ad:
	a5 = *I(p.Add(a, u(L)))
	if a5 != 0 {
		L = a5
		goto aa
	}
	e = z
d:
	if e == 0 {
		goto ae
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ac = *I(p.Add(a, u(e)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	ad = base.I32_popcnt(g)
	if 1 < u(ad) {
		goto af
	}
	B = (g + -1) & ab
q:
	a6 = *I(p.Add(a, u(ar)))
	a7 = a6 + B<<2
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	C = b8
ag:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if a8 != e {
		C = a8
		goto ag
	}
	if C == y+188 {
		goto ah
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if 1 < u(ad) {
		goto ai
	}
	at = ae & (g + -1)
r:
	if at == B {
		af = ac
		goto aj
	}
ah:
	if ac == 0 {
		goto ak
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if 1 < u(ad) {
		goto al
	}
	au = O & (g + -1)
s:
	if au == B {
		P = O
		a9 = ac
		goto t
	}
ak:
	*I(p.Add(a, u(a7))) = 0
	cb = *I(p.Add(a, u(e)))
	af = cb
aj:
	if af != 0 {
		goto am
	}
	av = 0
u:
	*I(p.Add(a, u(C))) = av
	*I(p.Add(a, u(e))) = 0
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 192, 4)))
	*I(p.Add(a, v(u(y))+192)) = cf + -1
	Fn9018(m, e, 12)
	a = m.M
ae:
	aw = *I(p.Add(a, v(u(b))+36))
	if aw == 0 {
		goto k
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	ch = *I(p.Add(a, u(aw)))
	if cg-ch == 12 {
		goto an
	}
	Fn58989(m, 1076670, 512239, 10693)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	goto j
h:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	aY = aX + Y<<2
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	if ap != 0 {
		goto ao
	}
	bX = *I(p.Add(a, v(u(h))+208))
	*I(p.Add(a, u(l))) = bX
	*I(p.Add(a, v(u(h))+208)) = l
	*I(p.Add(a, u(aY))) = h + 208
	aZ = *I(p.Add(a, u(l)))
	if aZ == 0 {
		goto v
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	a0 = w + -1
	if w&a0 != 0 {
		goto ap
	}
	aq = Z & a0
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(aX+aq<<2)), 0, 4))) = l
v:
	b0 = *I(p.Add(a, v(u(h))+212))
	*I(p.Add(a, v(u(h))+212)) = b0 + 1
	b1 = *I(p.Add(a, u(l2)))
	b2 = *I(p.Add(a, k[146]))
	y = b2
	a1 = b1
	goto n
aq:
	q = *I(p.Add(a, v(u(h))+204))
	if q&(q+-1) != 0 {
		goto ar
	}
	w = q
	Y = (q + -1) & d
	goto h
K:
	Fn58989(m, 983075, 512239, 10656)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn58989(m, 951427, 512239, 10654)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn58989(m, 1088371, 512239, 10651)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aG = Fn9494(m, al, aj, (ak-al)>>2)
	a = m.M
	if aG != 0 {
		goto as
	}
	aH = ak
at:
	bu = *I(p.Add(a, v(u(T))+4))
	aI = base.B2i32(aH != bu)
	goto M
as:
	aH = aG
	goto at
N:
	if l4 != 0 {
		goto f
	}
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	bJ = *I(p.Add(a, u(l2)))
	Fn53443(m, b+24, bI+72, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	an = h + 200
	d = *I(p.Add(a, u(l2)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 204, 4)))
	if c != 0 {
		goto au
	}
	K = 0
i:
	l = Fn9012(m, 12)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = d
	aT = 0
	*I(p.Add(a, u(l))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = d
	bq = *F(p.Add(a, base.MemoryEA(m, v(u(h)), 216, 4)))
	bQ = *I(p.Add(a, v(u(h))+212))
	br = base.F32_convert_i32_u(bQ + 1)
	if c == aT {
		goto av
	}
	if base.F32_lt(base.F32_mul(bq, base.F32_convert_i32_u(c)), br) == 0 {
		w = c
		Y = K
		goto h
	}
av:
	aU = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	aV = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(br, bq)))
	if u(aV) < u(aU) {
		goto aw
	}
	aW = aV
ax:
	Fn13867(m, an, aW)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto ay
	}
	goto aq
O:
	aL = bw
	goto P
m:
	bF = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bG = Fn59015(m, V)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto b
Q:
	aN = bA
	goto R
S:
	aO = bC
	goto T
au:
	aP = base.I32_popcnt(c)
	if 1 < u(aP) {
		goto az
	}
	o = (c + -1) & d
x:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(bM+o<<2)), 0, 4)))
	if aQ == 0 {
		K = o
		goto i
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if aR == 0 {
		K = o
		goto i
	}
	X = aR
aA:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if H == d {
		goto aB
	}
	if 1 < u(aP) {
		goto aC
	}
	ao = H & (c + -1)
y:
	if ao == o {
		goto z
	}
	K = o
	goto i
az:
	if u(d) < u(c) {
		o = d
		goto x
	}
	bL = base.I32_rem_u_s(d, c)
	o = bL
	goto x
aD:
	K = o
	goto i
z:
	aS = *I(p.Add(a, u(X)))
	if aS != 0 {
		X = aS
		goto aA
	}
	goto aD
aB:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	if bO == d {
		y = h
		a1 = d
		goto n
	}
	goto z
aC:
	if u(H) < u(c) {
		ao = H
		goto y
	}
	bN = base.I32_rem_u_s(H, c)
	ao = bN
	goto y
ay:
	bS = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, l, 12)
	a = m.M
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto c
aw:
	aW = aU
	goto ax
ar:
	if !(u(q) <= u(d)) {
		w = q
		Y = d
		goto h
	}
	bW = base.I32_rem_u_s(d, q)
	w = q
	Y = bW
	goto h
ao:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(l))) = bZ
	*I(p.Add(a, u(ap))) = l
	goto v
ap:
	if u(Z) < u(w) {
		aq = Z
		goto w
	}
	bY = base.I32_rem_u_s(Z, w)
	aq = bY
	goto w
Z:
	if u(A) < u(r) {
		aa = A
		goto o
	}
	b3 = base.I32_rem_u_s(A, r)
	aa = b3
	goto o
ab:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if b6 != A {
		goto ad
	}
	e = L
	goto d
ac:
	if u(N) < u(r) {
		as = N
		goto p
	}
	b5 = base.I32_rem_u_s(N, r)
	as = b5
	goto p
af:
	if u(ab) < u(g) {
		B = ab
		goto q
	}
	b7 = base.I32_rem_u_s(ab, g)
	B = b7
	goto q
t:
	if 1 < u(ad) {
		goto aE
	}
	ag = P & (g + -1)
A:
	if ag == B {
		av = a9
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a6+ag<<2)), 0, 4))) = C
	ce = *I(p.Add(a, u(e)))
	av = ce
	goto u
ai:
	if u(ae) < u(g) {
		at = ae
		goto r
	}
	b9 = base.I32_rem_u_s(ae, g)
	at = b9
	goto r
al:
	if u(O) < u(g) {
		au = O
		goto s
	}
	ca = base.I32_rem_u_s(O, g)
	au = ca
	goto s
am:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	P = cc
	a9 = af
	goto t
aE:
	if u(P) < u(g) {
		ag = P
		goto A
	}
	cd = base.I32_rem_u_s(P, g)
	ag = cd
	goto A
a:
	cR = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cS = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < cS {
		goto aF
	}
	cT = *I(p.Add(a, v(u(b))+8))
	cU = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, cT, cU&2147483647)
	a = m.M
aF:
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto c
B:
	Fn58989(m, 116002, 512239, 10702)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto j
k:
	cN = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < cN {
		goto f
	}
	cO = *I(p.Add(a, v(u(b))+24))
	cP = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, cO, cP&2147483647)
	a = m.M
	goto f
an:
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = ax
	*J(p.Add(a, v(u(b))+8)) = 0
	cj = *I(p.Add(a, u(l2)))
	ck = Fn53548(m, cj, ax, ax, b+8, b+192)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ay = *I(p.Add(a, k[147]))
	n = *I(p.Add(a, u(l2)))
	if 50799999 < u(n+50800016) {
		goto aG
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aB = cm + n&3<<2 + 256
C:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	Fn53366(m, s, 3173)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if n != 0 {
		goto aH
	}
	cq = *I(p.Add(a, k[148]))
	G = cq
D:
	if G == 0 {
		goto aI
	}
	Fn53392(m, s, G)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn53394(m, s, n)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
aI:
	cy = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(88), 4))), u(cy))
	cz = base.AtomicLoad32_8u(m, s, i(116))
	if cz != 1 {
		goto aJ
	}
	cA = 0
	base.AtomicStore32_8(m, s, i(116), cA)
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 4)))
	Fn57688(m, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = 0
	cE = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[149])) = cE + 1
aJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4))) = G
	if G == 0 {
		goto E
	}
	Fn53393(m, b+204)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *I(p.Add(a, v(u(b))+204))
	if cG == 0 {
		goto E
	}
	Fn58989(m, 204609, 512239, 3209)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto j
aG:
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if ah == 0 {
		cn = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
		aB = cn + n&63<<2
		goto C
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	aA = *I(p.Add(a, u(ah)))
	if az != aA {
		goto aK
	}
	bc = 0
aL:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	be = 2
	if bc != 0 {
		goto aM
	}
	bf = bd + n&63<<(uint(be)%32)
aN:
	aB = bf
	goto C
aK:
	ba = Fn9494(m, aA, n, (az-aA)>>2)
	a = m.M
	if ba != 0 {
		goto aO
	}
	bb = az
aP:
	co = *I(p.Add(a, v(u(ah))+4))
	bc = base.B2i32(bb != co)
	goto aL
aO:
	bb = ba
	goto aP
aM:
	bf = bd + n&3<<(uint(be)%32) + 256
	goto aN
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 204, 4))) = n
	bg = s + 4
	D = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	if t == D {
		x = D
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+204)), 0, 4)))
	bh = base.I32_popcnt(t)
	if 1 < u(bh) {
		goto aQ
	}
	ai = (t + -1) & E
F:
	cs = *I(p.Add(a, u(bg)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(cs+ai<<2)), 0, 4)))
	if bi == 0 {
		x = D
		goto e
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	if bj == 0 {
		x = D
		goto e
	}
	Q = bj
aR:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if E == R {
		goto aS
	}
	if 1 < u(bh) {
		goto aT
	}
	aC = R & (t + -1)
G:
	if aC != ai {
		x = D
		goto e
	}
aU:
	bk = *I(p.Add(a, u(Q)))
	if bk != 0 {
		Q = bk
		goto aR
	}
	x = D
e:
	if x != 0 {
		goto aV
	}
	G = 0
	goto D
aQ:
	if u(E) < u(t) {
		ai = E
		goto F
	}
	cr = base.I32_rem_u_s(E, t)
	ai = cr
	goto F
aS:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	if cu != E {
		goto aU
	}
	x = Q
	goto e
aT:
	if u(R) < u(t) {
		aC = R
		goto G
	}
	ct = base.I32_rem_u_s(R, t)
	aC = ct
	goto G
aV:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	G = cv
	goto D
E:
	bl = *I(p.Add(a, k[147]))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 72, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 76, 4)))
	if bm == bn {
		goto B
	}
	cI = *I(p.Add(a, u(l2)))
	aD = bm
aW:
	cJ = Fn53535(m, aD, cI)
	a = m.M
	if cJ != 0 {
		goto H
	}
	bo = aD + 84
	if bo == bn {
		goto B
	}
	aD = bo
	goto aW
H:
	cK = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < cK {
		goto k
	}
	cL = *I(p.Add(a, v(u(b))+8))
	cM = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, cL, cM&2147483647)
	a = m.M
	goto k
	goto H
}
func Fn54466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bv, bw, b, g, V, bx, by, f, c, bz, ao, bA, bB, bC, C, ap i
	var aq, ar, as, bD, bE, w, e, bF, at, W, X, l, au, av, aw, ax i
	var bG, Y, bH, bI, bJ, ay, bK, Z, bL, bM, bN, az, bO, bP, bQ, bR i
	var aa, ab, bS, aA, bT, bU, bV, aB, bW, bX, bY, bZ, aC, b0, b1, b2 i
	var b3, aD, b4, b5, b6, b7, aE, aF, n, b8, aG, ac, b9, ca, cb, ad i
	var aH, cc, aI, x, aJ, aK, aL, aM, cd, o, aN, E, ce, r, ae, aO i
	var cf, aP, cg, aQ, y, aR, aS, aT, aU, F, ch, s, af, ci, cj, ck i
	var cl, ag, ah, q, aV, aW, cm, aX, cn, ai, co, aj, G, aY, z, aZ i
	var a0, a1, a2, A, cp, t, a3, cq, cr, cs, ct, cu, K, a4, cv, cw i
	var cx, L, ak, cy, cz, cA, cB, al, cC, cD, cE, a5, cF, cG, cH, a6 i
	var cI, a7, cJ, cK, cL, cM, cN, cO, am, cP, cQ, cR, cS, cT, cU, an i
	var cV, cW, cX, cY, N, a8, a9, ba, O, bb, bc, bd, cZ, c0, c1, c2 i
	var P, be, bf, bg, Q, bh, bi, bj, c3, c4, c5, c6, R, bk, bl, bm i
	var T, bn, bo, bp, c7, c8, c9, da, db i
	var bq, br, bs, dc j
	var bt, dd, bu, de d
	_, _, _ = c0, c4, c8
	bv = 0
	bw = m.G0
	b = bw - 144
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	by = *I(p.Add(a, v(u(l1))+8))
	f = (bv - bx) & by
	c = *I(p.Add(a, u(l1)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if bz&2 != 0 {
		goto m
	}
	ao = *I(p.Add(a, v(u(c))+24))
	Fn54444(m, f+74, ao)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn54444(m, f+84, ao)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
m:
	bC = *I(p.Add(a, v(u(c))+28))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ap = 24
	aq = 65280
	ar = 8
	if bC != C<<(uint(ap)%32)|C&aq<<(uint(ar)%32)|(i(u(C)>>(uint(ar)%32))&aq|i(u(C)>>(uint(ap)%32))) {
		goto n
	}
	as = 0
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 65, 1))))
	w = bD<<8 | bE
	e = Fn54450(m, c, as, 113, w, l5, l5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if e == 0 {
		an = as
		goto b
	}
	at = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	if base.B2i32(V != at) != base.B2i32(W != at) {
		goto o
	}
	X = e + 64
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	if W == 0 {
		goto p
	}
	au = i(*B(p.Add(a, v(u(e))+73)))
	if au != 0 {
		goto q
	}
	av = 0
r:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 73, 1))))
	if aw != 0 {
		goto s
	}
	ax = 0
t:
	if av != ax {
		goto u
	}
	Fn54448(m, e, X, c, w, l5)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Y = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = Y
	bH = *I(p.Add(a, v(u(e))+64))
	bI = 0
	bJ = *I(p.Add(a, k[150]))
	ay = l + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(bH+(bJ+Y)&ay)), 0, 4))) = Y
	if l5 == bI {
		goto v
	}
	Fn57774(m, ay, 4, l5)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
v:
	Z = -1
	*I(p.Add(a, v(u(l))+8)) = Z
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bM = 0
	bN = *I(p.Add(a, k[150]))
	az = l + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(bL+(bN+Z)&az)), 0, 4))) = Z
	if l5 == bM {
		goto c
	}
	Fn57774(m, az, 4, l5)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
c:
	aa = g + 64
	if V != 0 {
		goto w
	}
	ab = 0
x:
	bS = i(*S(p.Add(a, v(u(f))+42)))
	if bS < 0 {
		goto y
	}
	aA = 101
z:
	bT = Fn57727(m, e, g, f+aA, c, l5)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto A
	}
	if W == 0 {
		goto B
	}
	Fn57776(m, X, l, ab, f, c, l5)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(c))+20))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 49, 1))))
	if bW&128 != 0 {
		goto d
	}
	bX = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 84, 4)))
	if aB == bY {
		goto d
	}
	bZ = i(*S(p.Add(a, v(u(f))+42)))
	if bZ < 0 {
		goto C
	}
	aC = 101
D:
	Fn56966(m, e, g, f+aC)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
d:
	b1 = i(*B(p.Add(a, v(u(c))+33)))
	if b1&16 == 0 {
		goto E
	}
	Fn56906(m, e, g)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
E:
	Fn53847(m, e, g, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
A:
	aD = *I(p.Add(a, v(u(c))+20))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 49, 1))))
	if b4&128 != 0 {
		goto e
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 84, 4)))
	if aD == b6 {
		goto e
	}
	Fn56974(m, e, g)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
e:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if aE != 0 {
		ad = aE
		goto F
	}
	aF = 0
	n = Fn59055(m, aF, 100, aF)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if n == 0 {
		goto G
	}
	aG = n + 16
	bq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = bq
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bq
	ac = n + 24
	b9 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = b9
	*I(p.Add(a, u(aG))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = n
	ca = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4)))))
	cb = ca + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4))), u(cb))
G:
	*I(p.Add(a, u(l3))) = n
	ad = n
F:
	aH = 0
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	if cc < aH {
		goto H
	}
	aI = 101
I:
	x = l + aI
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+-2)), 0, 2))))
	aK = 8
	aL = aJ<<(uint(aK)%32) | i(u(aJ)>>(uint(aK)%32))
	aM = aL & 65535
	cd = 0
	o = *I(p.Add(a, k[150]))
	aN = cd - o
	E = x & aN
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 42, 1))))
	if ce <= -1 {
		goto J
	}
	r = aM
f:
	if u(o) <= u(r) {
		goto K
	}
	if r != 0 {
		goto L
	}
	ae = 0
M:
	aO = *I(p.Add(a, v(u(e))+4))
	cf = i(*B(p.Add(a, v(u(c))+33)))
	if cf&16 == 0 {
		goto N
	}
	br = 9218868437227405311
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = br
	*J(p.Add(a, v(u(b))+96)) = br
	bs = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = bs
	*J(p.Add(a, v(u(b))+104)) = bs
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = ad
	aP = *I(p.Add(a, v(u(e))+184))
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(aP)), 42, 1))))
	if cg < 0 {
		goto O
	}
	aQ = 101
P:
	y = aP + aQ
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+-2)), 0, 2))))
	aS = 8
	aT = aR<<(uint(aS)%32) | i(u(aR)>>(uint(aS)%32))
	aU = aT & 65535
	F = y & aN
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 42, 1))))
	if -1 < ch {
		s = aU
		goto g
	}
	if aT&65535 != 0 {
		goto Q
	}
	s = 0
g:
	if u(o) <= u(s) {
		goto R
	}
	*I(p.Add(a, v(u(b))+136)) = 64
	*I(p.Add(a, v(u(b))+132)) = 501571
	dc = *J(p.Add(a, v(u(b))+132))
	*J(p.Add(a, v(u(b))+24)) = dc
	if s != 0 {
		goto S
	}
	af = 0
T:
	ci = Fn59087(m, af, c, 0, -1, b+24, b+140)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	cl = 0
	ag = *I(p.Add(a, k[150]))
	ah = ag + -1
	q = af
U:
	aV = 0
	if ck&67108864 == aV {
		aj = aV
		goto h
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 16, 4)))
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 2))))
	if cn&4095 != 0 {
		goto V
	}
	ai = aX & 32767
W:
	if ai == 0 {
		aj = 0
		goto h
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(ci+8+ai<<2)), 0, 4)))
	aj = co & 268435455
h:
	G = q + aj
	aY = 1
	z = b + 96
X:
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(G+8)), 0, 8)))
	dd = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	if base.F64_gt(dd, bu) == 0 {
		goto Y
	}
	*D(p.Add(a, u(z))) = bu
Y:
	de = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	if base.F64_lt(de, bt) == 0 {
		goto Z
	}
	*D(p.Add(a, v(u(z))+8)) = bt
Z:
	if aY&1 != 0 {
		G = G + 16
		aY = 0
		z = b + 112
		goto X
	}
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+-2)), 0, 2))))
	a0 = 8
	a1 = aZ<<(uint(a0)%32) | i(u(aZ)>>(uint(a0)%32))
	a2 = a1 & 65535
	A = q & (cl - ag)
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 42, 1))))
	if -1 < cp {
		t = a2
		goto i
	}
	if a1&65535 != 0 {
		goto aa
	}
	t = 0
i:
	if u(ag) <= u(t) {
		goto ab
	}
	if A == 0 {
		goto j
	}
	if t == 0 {
		goto j
	}
	a3 = A + t
	if ah&-5&a3 != 112 {
		q = a3
		goto U
	}
j:
	cq = *I(p.Add(a, u(l3)))
	cr = Fn54422(m, c, b+96, ae, aO, cq)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	K = cr
ac:
	a4 = l1 + 4
	cv = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	cw = cv | 16
	*H(p.Add(a, u(K))) = h(cw)
	Fn54467(m, g, ab, c, w+1, l5)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	L = f + 12
	if V == 0 {
		goto ad
	}
	ak = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ak
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cz = 0
	cA = *I(p.Add(a, k[150]))
	*I(p.Add(a, base.MemoryEA(m, v(u(cy+(cA+ak)&L)), 0, 4))) = ak
	if l5 == cz {
		goto ae
	}
	Fn57774(m, L, 4, l5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
ae:
	al = -1
	*I(p.Add(a, v(u(f))+8)) = al
	cC = *I(p.Add(a, u(aa)))
	cD = 0
	cE = *I(p.Add(a, k[150]))
	a5 = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(cC+(cE+al)&a5)), 0, 4))) = al
	if l5 == cD {
		goto k
	}
	Fn57774(m, a5, 4, l5)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
k:
	*I(p.Add(a, v(u(l1))+16)) = g
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(a6)), 42, 1))))
	if cI < 0 {
		goto af
	}
	a7 = 101
ag:
	*I(p.Add(a, v(u(l1))+8)) = a6 + a7
	cJ = Fn54468(m, a4, K, c, l2, l3, l5)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto ah
	}
	cL = i(*B(p.Add(a, v(u(c))+32)))
	if cL&64 != 0 {
		goto l
	}
	cM = *I(p.Add(a, v(u(c))+20))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(cM)), 49, 1))))
	if cN&1 != 0 {
		goto l
	}
	Fn56592(m, e, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
l:
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = am
	Fn57696(m, e, c, l4, 4, b+132, b+96, a4, am)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = i(*B(p.Add(a, v(u(c))+33)))
	if cQ&16 == 0 {
		goto ai
	}
	cR = Fn54426(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	an = cR
b:
	m.G0 = b + 144
	return an
a:
	return 0
ah:
	Fn58989(m, 502169, 507366, 1641)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	R = *I(p.Add(a, v(u(A))+34))
	bk = 24
	bl = 65280
	bm = 8
	T = *I(p.Add(a, v(u(A))+4))
	bn = 24
	bo = 65280
	bp = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = T<<(uint(bn)%32) | T&bo<<(uint(bp)%32) | (i(u(T)>>(uint(bp)%32))&bo | i(u(T)>>(uint(bn)%32)))
	*I(p.Add(a, v(u(b))+12)) = R<<(uint(bk)%32) | R&bl<<(uint(bm)%32) | (i(u(R)>>(uint(bm)%32))&bl | i(u(R)>>(uint(bk)%32)))
	*I(p.Add(a, u(b))) = t
	*I(p.Add(a, v(u(b))+8)) = q
	*I(p.Add(a, v(u(b))+4)) = ah & q
	c7 = *I(p.Add(a, k[151]))
	c8 = Fn9386(m, c7, 1557723, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	P = *I(p.Add(a, v(u(F))+34))
	be = 24
	bf = 65280
	bg = 8
	Q = *I(p.Add(a, v(u(F))+4))
	bh = 24
	bi = 65280
	bj = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = Q<<(uint(bh)%32) | Q&bi<<(uint(bj)%32) | (i(u(Q)>>(uint(bj)%32))&bi | i(u(Q)>>(uint(bh)%32)))
	*I(p.Add(a, v(u(b))+44)) = P<<(uint(be)%32) | P&bf<<(uint(bg)%32) | (i(u(P)>>(uint(bg)%32))&bf | i(u(P)>>(uint(be)%32)))
	*I(p.Add(a, v(u(b))+32)) = s
	*I(p.Add(a, v(u(b))+40)) = y
	*I(p.Add(a, v(u(b))+36)) = (o + -1) & y
	c3 = *I(p.Add(a, k[151]))
	c4 = Fn9386(m, c3, 1557723, b+32)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	N = *I(p.Add(a, v(u(E))+34))
	a8 = 24
	a9 = 65280
	ba = 8
	O = *I(p.Add(a, v(u(E))+4))
	bb = 24
	bc = 65280
	bd = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = O<<(uint(bb)%32) | O&bc<<(uint(bd)%32) | (i(u(O)>>(uint(bd)%32))&bc | i(u(O)>>(uint(bb)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = N<<(uint(a8)%32) | N&a9<<(uint(ba)%32) | (i(u(N)>>(uint(ba)%32))&a9 | i(u(N)>>(uint(a8)%32)))
	*I(p.Add(a, v(u(b))+64)) = r
	*I(p.Add(a, v(u(b))+72)) = x
	*I(p.Add(a, v(u(b))+68)) = (o + -1) & x
	cZ = *I(p.Add(a, k[151]))
	c0 = Fn9386(m, cZ, 1557723, b+64)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn58989(m, 250243, 507366, 1566)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 1426263, 507366, 1550)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 250256, 507366, 1548)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1415337, 507366, 1526)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn54448(m, e, 0, c, w, l5)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn57541(m, l+12, -1, 4, l5)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn57541(m, l+8, -1, 4, l5)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto c
q:
	av = i(512) << (uint(au) % 32)
	goto r
s:
	ax = i(512) << (uint(aw) % 32)
	goto t
w:
	ab = aa
	goto x
y:
	aA = 99
	goto z
C:
	aC = 99
	goto D
H:
	aI = 99
	goto I
J:
	if aL&65535 == 0 {
		r = aH
		goto f
	}
	r = (o + -1) & (x + aM)
	goto f
L:
	ae = E + r
	goto M
N:
	ct = Fn53958(m, c, ae, aO, ad, w)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	K = ct
	goto ac
O:
	aQ = 99
	goto P
Q:
	s = (o + -1) & (y + aU)
	goto g
S:
	af = F + s
	goto T
V:
	ai = i(u(aX) >> 16)
	goto W
aa:
	t = ah & (q + a2)
	goto i
ad:
	Fn57541(m, L, -1, 4, l5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn57541(m, f+8, -1, 4, l5)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto k
af:
	a7 = 99
	goto ag
ai:
	cT = Fn54469(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	an = cT
	goto b
}
func Fn54641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, aV, am, an, aW, e, aX, l, aY, aZ, a0, y, ao, N, d i
	var ap, O, aq, P, ar, as, Q, n, R, at, a1, a2, a3, a4, a5, F i
	var a6, T, a7, a8, U, a9, ba, au, av, bb, bc, z, bd, aw, be, V i
	var bf, bg, bh, bi, bj, ax, bk, bl, bm, bn, bo, bp, bq, br, bs, bt i
	var ay, az, aA, o, W, X, bu, bv, bw, bx, by, aB, bz, G, bA, Y i
	var bB, aC, bC, bD, bE, bF, bG, bH, Z, aa, ab, ac, aD, bI, ad, bJ i
	var A, ae, aE, bK, bL, q, af, aF, r, bM, bN, bO, bP, bQ, bR, bS i
	var bT, g, s, C, bU, t, aG, aH, bV, aI, aJ, bW, bX, bY, bZ, aK i
	var b0, b1, ag, b2, f, aL, D, b3, ah, E, b4, b5, b6, b7, b8, aM i
	var b9, ca, cb, cc, cd, w, ce, aN, cf, aO, cg, ch, ci, ai, cj, ck i
	var cl, cm, x, cn, aP, co, aQ, cp, cq, cr, aj, cs, ct, cu, aR, cv i
	var cw, H, cx, aS, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ i
	var c0, c1, c2, c3, c4, c5, h, c6, K, ak, c7, c8, k, c9, da, L i
	var db, al, dc i
	var dd, de, df, dg, aT, dh, di, dj, dk j
	_, _, _, _, _, _, _ = a6, bd, bA, bE, bJ, ce, cn
	aU = m.G0
	c = aU - 80
	m.G0 = c
	if l1 == l2 {
		al = l1
		goto s
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aV != 91 {
		al = l1
		goto s
	}
	am = l1 + 1
	if am == l2 {
		goto c
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	aW = base.B2i32(an == 94)
	e = Fn17825(m, l0, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	if an == 94 {
		goto z
	}
	l = am
A:
	if l == l2 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if aY&1008 == 512 {
		y = l
		goto t
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aZ != 93 {
		y = l
		goto t
	}
	Fn17826(m, e, 93)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	y = l + 1
t:
	if y != l2 {
		goto B
	}
	k = y
j:
	if k == l2 {
		goto c
	}
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if c9 != 45 {
		L = k
		goto C
	}
	Fn17826(m, e, 45)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto d
	}
	L = k + 1
C:
	if L == l2 {
		goto c
	}
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if db != 93 {
		goto c
	}
	al = L + 1
s:
	m.G0 = c + 80
	return al
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn17828(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
z:
	l = l1 + 2
	goto A
B:
	ao = l2 + -4
	N = c + 48
	d = y
D:
	if d == l2 {
		k = d
		goto j
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ap == 93 {
		k = d
		goto j
	}
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 0
	aq = d + 1
	if aq != l2 {
		goto E
	}
	g = d
	s = 0
	C = O
f:
	bU = *I(p.Add(a, v(u(l0))+12))
	t = bU & 1008
	aG = base.I32_extend8_s(s)
	if aG < 0 {
		goto F
	}
	aH = s & 255
G:
	if aH != 0 {
		f = g
		goto k
	}
	if t == 64 {
		goto u
	}
	if t == 512 {
		goto u
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aK = bV
H:
	if -1 < aG {
		goto I
	}
	*I(p.Add(a, v(u(c))+44)) = 1
	b0 = *I(p.Add(a, v(u(c))+40))
	ag = b0
J:
	b2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 1, 1))) = b(b2)
	*B(p.Add(a, u(ag))) = b(aK)
	f = g + 1
k:
	if f == l2 {
		goto v
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aL == 93 {
		goto v
	}
	D = f + 1
	if D == l2 {
		goto l
	}
	if aL != 45 {
		goto l
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if b3 == 93 {
		goto l
	}
	ah = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	E = f + 2
	if E == l2 {
		goto m
	}
	b4 = i(*B(p.Add(a, u(D))))
	if b4 != 91 {
		goto m
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if b5 != 46 {
		goto m
	}
	b6 = Fn54645(m, l0, f+3, l2, c+64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto g
	}
	H = b6
n:
	cx = *I(p.Add(a, u(N)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = cx
	aS = 0
	*I(p.Add(a, u(N))) = aS
	cy = *I(p.Add(a, u(ah)))
	*I(p.Add(a, u(ah))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = cy
	dg = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = dg
	aT = 0
	*J(p.Add(a, v(u(c))+40)) = aT
	dh = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+64)) = aT
	*J(p.Add(a, v(u(c))+8)) = dh
	Fn17866(m, e, c+24, c+8)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto K
	}
	cL = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < cL {
		goto L
	}
	cM = *I(p.Add(a, v(u(c))+8))
	cN = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cM, cN&2147483647)
	a = m.M
L:
	cO = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < cO {
		goto M
	}
	cP = *I(p.Add(a, v(u(c))+24))
	cQ = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, cP, cQ&2147483647)
	a = m.M
M:
	h = H
b:
	c6 = i(*B(p.Add(a, v(u(c))+51)))
	K = h
	ak = c6
w:
	if -1 < base.I32_extend8_s(ak) {
		goto N
	}
	c7 = *I(p.Add(a, v(u(c))+40))
	c8 = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, c7, c8&2147483647)
	a = m.M
N:
	if K != d {
		d = K
		goto D
	}
	k = d
	goto j
o:
	c0 = i(*S(p.Add(a, v(u(c))+63)))
	if -1 < c0 {
		goto O
	}
	c1 = *I(p.Add(a, v(u(c))+52))
	c2 = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, c1, c2&2147483647)
	a = m.M
O:
	c3 = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < c3 {
		goto P
	}
	c4 = *I(p.Add(a, v(u(c))+64))
	c5 = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
P:
	h = n + 2
	goto b
Q:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	*I(p.Add(a, v(u(e))+80)) = cZ | r
	h = W + 4
	goto b
a:
	cV = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < cW {
		goto R
	}
	cX = *I(p.Add(a, v(u(c))+40))
	cY = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cX, cY&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(cV)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto d
S:
	cR = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < cR {
		goto T
	}
	cS = *I(p.Add(a, v(u(c))+64))
	cT = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, cS, cT&2147483647)
	a = m.M
T:
	if r != 0 {
		goto Q
	}
	Fn17871(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto e
E:
	if ap != 91 {
		g = d
		s = 0
		C = O
		goto f
	}
	P = 0
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	switch ar + -58 {
	case 0:
		goto U
	case 1, 2:
		g = d
		s = P
		C = P
		goto f
	case 3:
		goto V
	default:
	}
	if ar != 46 {
		g = d
		s = 0
		C = P
		goto f
	}
	bQ = Fn54645(m, l0, d+2, l2, c+40)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, v(u(c))+44))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	g = bQ
	s = bT
	C = bS
	goto f
U:
	ay = 2
	az = d + ay
	if l2-az < ay {
		goto p
	}
	aA = ao - d
	o = 0
W:
	W = d + o
	X = W + 2
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if bu != 58 {
		goto X
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+3)), 0, 1))))
	if bv == 93 {
		goto Y
	}
	if aA != o {
		goto x
	}
p:
	Fn17828(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto e
V:
	as = 2
	Q = d + as
	if l2-Q < as {
		goto q
	}
	n = Q
	R = ao - d
Z:
	at = n + 1
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if a1 != 61 {
		goto aa
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if a2 == 93 {
		goto ab
	}
aa:
	if R == 0 {
		goto q
	}
	n = at
	R = R + -1
	goto Z
ac:
	Fn54644(m, c+64, l0, Q, n)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	a6 = base.B2i32(F < 0)
	if F < 0 {
		goto ad
	}
	T = F
ae:
	if T != 0 {
		goto af
	}
	Fn17868(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto r
	}
	goto e
q:
	Fn17828(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto e
ab:
	if n != l2 {
		goto ac
	}
	goto q
r:
	bq = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < br {
		goto ag
	}
	bs = *I(p.Add(a, v(u(c))+64))
	bt = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto a
af:
	a8 = *I(p.Add(a, v(u(c))+64))
	if F < 0 {
		goto ah
	}
	U = c + 64
ai:
	Fn17869(m, c+52, l0, U, U+T, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto r
	}
	ba = *I(p.Add(a, v(u(c))+56))
	au = i(*S(p.Add(a, v(u(c))+63)))
	if au < 0 {
		goto aj
	}
	av = au
ak:
	if av == 0 {
		goto al
	}
	Fn15182(m, e+68, c+52)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto h
	}
	goto o
ad:
	T = a5
	goto ae
ah:
	U = a8
	goto ai
h:
	bm = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < bn {
		goto am
	}
	bo = *I(p.Add(a, v(u(c))+52))
	bp = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto r
al:
	bc = *I(p.Add(a, v(u(c))+68))
	z = i(*S(p.Add(a, v(u(c))+75)))
	bd = base.B2i32(z < 0)
	if z < 0 {
		goto an
	}
	aw = z
ao:
	switch aw + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	Fn17868(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto h
	}
	goto e
aj:
	av = ba
	goto ak
ap:
	bj = *I(p.Add(a, v(u(c))+64))
	if z < 0 {
		goto ar
	}
	ax = c + 64
as:
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	Fn17826(m, e, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto h
	}
	goto o
aq:
	be = *I(p.Add(a, v(u(c))+64))
	if z < 0 {
		goto at
	}
	V = c + 64
au:
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 1, 1))))
	Fn17865(m, e, bf, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto h
	}
	goto o
an:
	aw = bc
	goto ao
at:
	V = be
	goto au
ar:
	ax = bj
	goto as
av:
	bx = *I(p.Add(a, v(u(l0))+12))
	Fn41861(m, c+64, az, X, o)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+4))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	bA = base.B2i32(G < 0)
	if G < 0 {
		goto aw
	}
	Y = c + 64
ax:
	bB = *I(p.Add(a, v(u(c))+68))
	if G < 0 {
		goto ay
	}
	aC = G
az:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 24, 4)))
	bE = m.T0[bD].(func(*base.Module, i, i, i) i)(m, aB, Y, Y+aC)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto aA
	}
	bG = *I(p.Add(a, v(u(c))+64))
	bH = i(*S(p.Add(a, v(u(c))+75)))
	if bH < 0 {
		goto aB
	}
	Z = c + 64
aC:
	aa = 15
	ab = 9695792
aD:
	ac = i(u(aa) >> 1)
	aD = ab + ac<<3
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	ad = Fn9471(m, bI, Z)
	a = m.M
	bJ = base.B2i32(ad < 0)
	if ad < 0 {
		goto aE
	}
	A = ab
aF:
	if ad < 0 {
		goto aG
	}
	ae = ac
aH:
	if ae != 0 {
		aa = ae
		ab = A
		goto aD
	}
	aE = 0
	if A == 9695912 {
		r = aE
		goto i
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bL = Fn9471(m, Z, bK)
	a = m.M
	if bL != 0 {
		r = aE
		goto i
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if q != 1024 {
		goto aI
	}
	af = 1144
aJ:
	if bx&1 == 0 {
		r = af
		goto i
	}
	if q == 1024 {
		r = af
		goto i
	}
	if q&24 != 0 {
		goto aK
	}
	aF = q
aL:
	r = aF
i:
	goto S
Y:
	if X != l2 {
		goto av
	}
	goto p
x:
	o = o + 1
	goto W
X:
	if aA == o {
		goto p
	}
	goto x
aA:
	bM = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bN {
		goto aM
	}
	bO = *I(p.Add(a, v(u(c))+64))
	bP = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
aM:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
aw:
	Y = bz
	goto ax
ay:
	aC = bB
	goto az
aB:
	Z = bG
	goto aC
aE:
	A = aD + 8
	goto aF
aG:
	ae = aa + (ac ^ -1)
	goto aH
aI:
	af = q
	goto aJ
aK:
	aF = q | 32
	goto aL
F:
	aH = C
	goto G
u:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aI != 92 {
		aK = aI
		goto H
	}
	aJ = g + 1
	if t != 512 {
		goto aN
	}
	bW = Fn54646(m, l0, aJ, l2, c+40, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	f = bW
	goto k
aN:
	bY = Fn54647(m, l0, aJ, l2, c+40)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	f = bY
	goto k
I:
	b1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))) = b(b1)
	ag = c + 40
	goto J
g:
	cH = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < cI {
		goto aO
	}
	cJ = *I(p.Add(a, v(u(c))+64))
	cK = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, cJ, cK&2147483647)
	a = m.M
aO:
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto a
y:
	cv = 0
	*B(p.Add(a, v(u(c))+65)) = b(cv)
	*B(p.Add(a, v(u(c))+64)) = b(aR)
	cw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))) = b(cw)
	H = E
	goto n
v:
	cm = *I(p.Add(a, v(u(c))+44))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	cn = base.B2i32(x < 0)
	if x < 0 {
		goto aP
	}
	aP = x
aQ:
	switch aP {
	case 0:
		K = f
		ak = x
		goto w
	case 1:
		goto aR
	default:
	}
	cr = *I(p.Add(a, v(u(c))+40))
	if x < 0 {
		goto aS
	}
	aj = c + 40
aT:
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 1, 1))))
	Fn17865(m, e, cs, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	h = f
	goto b
l:
	cd = *I(p.Add(a, v(u(c))+44))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	ce = base.B2i32(w < 0)
	if w < 0 {
		goto aU
	}
	aN = w
aV:
	switch aN {
	case 0:
		K = f
		ak = w
		goto w
	case 1:
		goto aW
	default:
	}
	ci = *I(p.Add(a, v(u(c))+40))
	if w < 0 {
		goto aX
	}
	ai = c + 40
aY:
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 1, 1))))
	Fn17865(m, e, cj, ck)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	h = f
	goto b
m:
	if t == 64 {
		goto aZ
	}
	if t != 512 {
		b8 = i(*B(p.Add(a, u(D))))
		aR = b8
		goto y
	}
aZ:
	aM = i(*B(p.Add(a, u(D))))
	if aM != 92 {
		aR = aM
		goto y
	}
	if t != 512 {
		goto a0
	}
	b9 = Fn54646(m, l0, E, l2, c+64, e)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto g
	}
	H = b9
	goto n
a0:
	cb = Fn54647(m, l0, E, l2, c+64)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto g
	}
	H = cb
	goto n
aW:
	cf = *I(p.Add(a, v(u(c))+40))
	if w < 0 {
		goto a1
	}
	aO = c + 40
a2:
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	Fn17826(m, e, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	h = f
	goto b
aU:
	aN = cd
	goto aV
a1:
	aO = cf
	goto a2
aX:
	ai = ci
	goto aY
aR:
	co = *I(p.Add(a, v(u(c))+40))
	if x < 0 {
		goto a3
	}
	aQ = c + 40
a4:
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	Fn17826(m, e, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	h = f
	goto b
aP:
	aP = cm
	goto aQ
a3:
	aQ = co
	goto a4
aS:
	aj = cr
	goto aT
K:
	cA = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < cB {
		goto a5
	}
	cC = *I(p.Add(a, v(u(c))+8))
	cD = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
a5:
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < cE {
		goto a6
	}
	cF = *I(p.Add(a, v(u(c))+24))
	cG = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, cF, cG&2147483647)
	a = m.M
a6:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto g
}
func Fn56492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var cy u
	a := m.M
	var cz, d, cA, cB, bk, cC, bl, cD, cE, bm, cF, bn, cG, cH, cI, K i
	var cJ, bo, T, at, cK, cL, cM, cN, cO, au, V, cP, av, cQ, cR, cS i
	var cT, cU, cV, cW, cX, bp, aw, ax, ay, az, Q, aA, cY, bq, g, cZ i
	var br, aB, c0, c1, c2, W, bs, bt, c3, c4, bu, aC, aD, aE, F, bv i
	var aF, c5, c6, aG, aH, L, c7, c8, c9, da, db, dc, dd, bw, de, df i
	var bx, by, bz, bA, bB, bC, bD, bE, aI, bF, bG, bH, bI, o, q, c i
	var l, s, n, e, r, aJ, R, X, f, Y, aK, aL, Z, dg, t, dh i
	var di, dj, bJ, dk, aM, dl, dm, dn, aN, do, bK, dp, aa, dq, dr, aO i
	var ds, dt, du, dv, dw, dx, aP, dy, dz, dA, bL, dB, dC, dD, dE, dF i
	var dG, dH, dI, dJ, dK, dL, bM, dM, dN, dO, bN, dP, dQ, dR, dS, dT i
	var dU, aQ, bO, aR, bP, dV, dW, ab, aS, bQ, bR, dX, dY, dZ, aT, aU i
	var aV, aW, d0, bS, d1, aX, aY, aZ, d2, bT, bU, N, ac, d3, d4, d5 i
	var O, d6, d7, d8, bV, d9, bW, ea, eb, ec, ed, ee, bX, bY, ef, ad i
	var a0, eg, eh, G, ei, ej, bZ, a1, b0, b1, a2, ae, a3, a4, b2, b3 i
	var b4, ek, el, em, b5, en, eo, ep, eq, b6, er, es, et, eu, b7, ev i
	var ew, ex, ey, b8, ez, eA, eB, eC, b9, eD, eE, eF, eG, eH, eI, eJ i
	var eK, eL, a5, ca, eM, cb, af, ag, ah, ai, aj, ak, al, am, a6, a7 i
	var a8, an, cc, cd, ce, eN, cf, eO, eP, w, x, y, z, A, C, D i
	var E, eQ, a9, ba, bb, ao, bc, bd, be, cg, ch, eR, bf, ci, eS, ap i
	var bg, aq, ar, bh, bi, cj, ck, as, cl, eT, bj, eU, eV, eW, eX, eY i
	var eZ, e0, e1, P i
	var cm, cn, co, e2, cp, e3, e4, e5, e6, e7, cq, cr, cs, ct, cu, cv j
	var cw, cx, e8, e9, fa j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cE, cF, cG, cH, cI, cJ, cO, cS, cW, dt, dw, dz, dD, dG, dI, dK
	_, _, _ = dN, eW, e0
	cz = m.G0
	d = cz - 1552
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 676, 4))) = 0
	cA = Fn15245(m, l0, 256)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		P = d
		goto c
	}
	bk = 17820852
	cC = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if cC&15 != 0 {
		goto j
	}
	bl = 0
	cD = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bk, i(4), 4))), base.Ui32(bl), base.Ui32(i(10))))
	if cD == bl {
		goto k
	}
j:
	cE = Fn9547(m, bk, 0)
	a = m.M
k:
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 18408208, 4)))
	if bm != 0 {
		goto l
	}
	cF = Fn9550(m, 17820852)
	a = m.M
	P = d
c:
	m.G0 = P + 1552
	return 0
a:
	return 0
l:
	bn = d + 16
	cG = Fn9465(m, bn, bm)
	a = m.M
	cH = Fn9550(m, 17820852)
	a = m.M
	cI = 0
	K = *I(p.Add(a, k[152]))
	cJ = base.AtomicFence(m)
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4)))))
	if bo < 1 {
		goto m
	}
	T = bo
n:
	cy++
	if cy&16383 == 0 {
		base.SpinRelax()
	}
	at = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), base.Ui32(T), base.Ui32(T+-1)))
	if at == T {
		goto o
	}
	if 0 < at {
		T = at
		goto n
	}
m:
	cm = base.I64_extend_i32_u(i(507062)) | 13748190314496
	*J(p.Add(a, v(u(d))+8)) = cm
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 832, 8))) = cm
	Fn58609(m, K, 0, d+8)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
p:
	au = 0
	V = Fn54127(m, l0, d+676, bn, au, au, au)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if V != 0 {
		goto q
	}
	av = *I(p.Add(a, k[152]))
	cQ = m.G1
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ+376)), 0, 4)))
	cS = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, av, i(20), 4))), base.Ui32(cR)))
	cT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, av, i(0), 4))), base.Ui32(i(1))))
	if cT|268435456 != -1 {
		P = d
		goto c
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 28, 4)))
	Fn57688(m, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = 0
	cX = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[149])) = cX + 1
	P = d
	goto c
o:
	cL = 3201
	*H(p.Add(a, base.MemoryEA(m, v(u(K)), 50, 2))) = h(cL)
	*I(p.Add(a, v(u(K))+40)) = 507062
	cM = m.G1
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM+376)), 0, 4)))
	cO = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, K, i(20), 4))), base.Ui32(cN)))
	goto p
q:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 100, 4)))
	if bp == 0 {
		ck = l0
		as = d
		cl = V
		goto r
	}
	aw = l0
	ax = l1
	ay = d
	az = V
	Q = bp
	aA = d + 684
s:
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 33, 1))))
	if cY&8 == 0 {
		ap = aw
		bg = ax
		aq = ay
		ar = az
		bh = Q
		bi = aA
		goto e
	}
	bq = 0
	g = Fn59055(m, bq, 1024, bq)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if g == 0 {
		goto t
	}
	br = g + 16
	cn = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8))) = cn
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = cn
	aB = g + 24
	c0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = c0
	*I(p.Add(a, u(br))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = g
	c1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aB, i(0), 4)))))
	c2 = c1 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(0), 4))), u(c2))
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	co = j(*U(p.Add(a, v(u(W))+28)))
	if v(base.I64_extend_i32_u(bs)+16) <= v(co) {
		aC = W
		aD = bs
		aE = W
		cp = co
		goto u
	}
	bt = Fn59052(m, g, 16)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 40, 4)))
	bu = *I(p.Add(a, v(u(g))+20))
	e2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(bu)), 28, 4))))
	aC = bt
	aD = c4
	aE = bu
	cp = e2
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 40, 4))) = aD + 16
	F = aC + aD
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4))) = g
	*I(p.Add(a, v(u(F))+4)) = 23775
	*I(p.Add(a, v(u(F))+8)) = 23776
	*I(p.Add(a, u(F))) = 23777
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 40, 4)))
	if v(base.I64_extend_i32_u(bv)+24) <= v(cp) {
		aG = bv
		aH = aE
		goto f
	}
	aF = Fn59052(m, g, 20)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if aF != 0 {
		goto v
	}
	L = 0
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4))) = 20
	*I(p.Add(a, u(L))) = F
	*J(p.Add(a, v(u(L))+8)) = 1099511627776
	c7 = *I(p.Add(a, u(F)))
	c8 = m.T0[c7].(func(*base.Module, i, i) i)(m, F, 5120)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(L))+4)) = c8
	da = Fn54724(m, Q)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *I(p.Add(a, k[153]))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 88, 4)))
	bw = dd * 84
	de = Fn9055(m, bw)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bx = aw
	by = ax
	bz = ay
	bA = g
	bB = az
	bC = Q
	bD = aA
	bE = L
	aI = 0
	bF = da
	bG = bw
	bH = de
x:
	bI = 0
	o = bx
	q = by
	c = bz
	l = bA
	s = bB
	n = bC
	e = bD
	r = bE
	aJ = aI
	R = bF
	X = bG
	f = bH
	Y = aI<<3 + 11156628
	aK = bI
	aL = bI
y:
	Z = Fn57816(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1508, 4))) = 0
	*I(p.Add(a, v(u(c))+1504)) = 23231
	*I(p.Add(a, v(u(c))+1500)) = r
	t = Fn58867(m)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 216, 4))) = 159976
	Fn57828(m, Z, 498966, 23231, c+1500)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn57823(m, Z, 442081, aL, aK)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1516, 4))) = bJ
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1536, 4))) = dk
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1540, 4))) = aM
	e3 = *J(p.Add(a, u(n)))
	*J(p.Add(a, v(u(c))+1528)) = e3
	e4 = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 8)))
	*J(p.Add(a, v(u(c))+1520)) = e4
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	*I(p.Add(a, v(u(c))+1512)) = dl
	Fn54699(m, c+1512, c+832, bJ)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn57829(m, Z, 1, 404565, c+832)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aN = Fn54700(m, c+1512, Z, 1023103)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bK = Fn54701(m, t, aN)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if bK == 10 {
		goto z
	}
	aa = bK
A:
	Fn58913(m, t, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn58777(m, t, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if aa != 35 {
		goto B
	}
	aO = Fn52838(m, c+680, 2, 12426)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = 11150336
	dt = Fn9639(m, e, 1504692, 46)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto C
	}
	dK = Fn59015(m, aO)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 296, 4))) = 10
	bM = Fn54701(m, t, aN)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if bM != 10 {
		aa = bM
		goto A
	}
z:
	dN = Fn54703(m, t)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bN = 10
D:
	Fn57887(m, aN)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+680)) = t
	Fn58874(m, t)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn58876(m, c+680)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = 0
	dT = *I(p.Add(a, v(u(c))+1508))
	dU = *I(p.Add(a, k[154]))
	if u(dT) < u(dU) {
		goto E
	}
	aQ = 62
F:
	if aQ == 10 {
		aX = aK
		aY = aL
		aZ = dS
		goto G
	}
	if aQ != 62 {
		w = o
		x = q
		y = c
		z = l
		A = s
		C = n
		D = e
		E = f
		goto b
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if bO == 0 {
		goto H
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 4)))
	dV = *I(p.Add(a, v(u(r))+4))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	ab = dV + dW*(bO+-1)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	bQ = aS&-8 + 8
	e7 = j(*U(p.Add(a, v(u(aR))+28)))
	if v(base.I64_extend_i32_u(bP)+base.I64_extend_i32_u(bQ)) <= v(e7) {
		aT = aR
		aU = bP
		aV = aS
		goto I
	}
	bR = Fn59052(m, l, aS+1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 40, 4)))
	dZ = *I(p.Add(a, v(u(ab))+4))
	aT = bR
	aU = dY
	aV = dZ
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 40, 4))) = aU + bQ
	aW = aT + aU
	if aV == 0 {
		goto J
	}
	d0 = *I(p.Add(a, u(ab)))
	base.MemoryCopy(m, aW, d0, aV)
J:
	bS = *I(p.Add(a, v(u(ab))+4))
	d1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aW+bS)), 0, 1))) = b(d1)
	aX = bS
	aY = aW
	aZ = 1
G:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	bT = d2 - aZ
	if bT == 0 {
		af = o
		ag = q
		ah = c
		ai = l
		aj = s
		ak = n
		al = e
		am = r
		a6 = aJ
		a7 = R
		a8 = X
		an = f
		cc = Y
		cd = aX
		ce = aY
		goto g
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 100, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 48, 4)))
	ac = 0
K:
	d3 = *I(p.Add(a, v(u(r))+8))
	if u(d3) <= u(ac) {
		goto L
	}
	d4 = *I(p.Add(a, v(u(r))+4))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	O = d4 + d5*ac
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	d8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d6+d7)), 0, 1))) = b(d8)
	bV = *I(p.Add(a, u(O)))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 108, 4)))
	bW = *I(p.Add(a, k[153]))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 108, 4)))
	if d9 == ea {
		bX = bV
		goto M
	}
	eb = *I(p.Add(a, v(u(O))+4))
	ec = Fn65624(m, f, X, bW, bV, eb, R, c+832)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+ec)), 0, 1))) = b(ee)
	bX = f
M:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 8, 4)))
	if ef == 0 {
		goto h
	}
	ad = bY
	a0 = 0
N:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	G = eg + eh*a0
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	if ei == 0 {
		a5 = ad
		goto i
	}
	ej = *I(p.Add(a, v(u(G))+16))
	bZ = ej
	cq = 0
O:
	a1 = bZ
	cr = 0
P:
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	cs = cr | base.I64_extend_i32_u(b0&127)
	b1 = a1 + 1
	if -1 < b0 {
		a1 = b1
		cr = cs << 7
		goto P
	}
	ct = cs + cq
	a2 = b1
Q:
	ae = a2 + 1
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	if a3 == 0 {
		goto R
	}
	cu = base.I64_extend_i32_u(a3) & 127
	if 0 <= a3 {
		goto S
	}
	b4 = ae
	cx = cu
T:
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	el = Fn56519(m, ek, bX)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el != 0 {
		w = o
		x = q
		y = c
		z = l
		A = s
		C = n
		D = e
		E = f
		goto b
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	e8 = *J(p.Add(a, u(G)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 32, 4)))
	ep = m.T0[eo].(func(*base.Module, i, j, i) i)(m, b5, e8, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != 0 {
		w = o
		x = q
		y = c
		z = l
		A = s
		C = n
		D = e
		E = f
		goto b
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	e9 = *J(p.Add(a, v(u(G))+8))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 32, 4)))
	et = m.T0[es].(func(*base.Module, i, j, i) i)(m, b6, e9, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et != 0 {
		w = o
		x = q
		y = c
		z = l
		A = s
		C = n
		D = e
		E = f
		goto b
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	fa = j(*U(p.Add(a, v(u(G))+20)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ev)), 32, 4)))
	ex = m.T0[ew].(func(*base.Module, i, j, i) i)(m, b7, fa, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex != 0 {
		w = o
		x = q
		y = c
		z = l
		A = s
		C = n
		D = e
		E = f
		goto b
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ez)), 32, 4)))
	eB = m.T0[eA].(func(*base.Module, i, j, i) i)(m, b8, ct, 1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB != 0 {
		w = o
		x = q
		y = c
		z = l
		A = s
		C = n
		D = e
		E = f
		goto b
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 32, 4)))
	eF = m.T0[eE].(func(*base.Module, i, j, i) i)(m, b9, cx&4294967295, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		w = o
		x = q
		y = c
		z = l
		A = s
		C = n
		D = e
		E = f
		goto b
	}
	eH = Fn26892(m, o, bU)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		a2 = b4
		goto Q
	}
	w = o
	x = q
	y = c
	z = l
	A = s
	C = n
	D = e
	E = f
b:
	Fn56534(m, r)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	a9 = w
	ba = x
	bb = y
	ao = z
	bc = A
	bd = C
	be = D
	cg = E
U:
	Fn9058(m, cg)
	a = m.M
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	Fn59059(m, ao)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if ch == 0 {
		ap = a9
		bg = ba
		aq = bb
		ar = bc
		bh = bd
		bi = be
		goto e
	}
	bf = ch
V:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 8, 4)))
	Fn59057(m, ao, bf)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if ci != 0 {
		bf = ci
		goto V
	}
	ap = a9
	bg = ba
	aq = bb
	ar = bc
	bh = bd
	bi = be
e:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 348, 4)))
	if cj != 0 {
		aw = ap
		ax = bg
		ay = aq
		az = ar
		Q = cj
		aA = bi
		goto s
	}
	ck = ap
	as = aq
	cl = ar
r:
	Fn54131(m, cl, ck, as+676, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bj = *I(p.Add(a, k[152]))
	eU = m.G1
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(eU+376)), 0, 4)))
	eW = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, bj, i(20), 4))), base.Ui32(eV)))
	eX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bj, i(0), 4))), base.Ui32(i(1))))
	if eX|268435456 != -1 {
		P = as
		goto c
	}
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 28, 4)))
	Fn57688(m, eY)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = 0
	e1 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[149])) = e1 + 1
	P = as
	goto c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4))) = aG + 24
	L = aH + aG
	goto w
v:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 40, 4)))
	aG = c6
	aH = aF
	goto f
L:
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn58989(m, 1084660, 501720, 169)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto W
X:
	cf = a6 + 1
	if cf != 6 {
		bx = af
		by = ag
		bz = ah
		bA = ai
		bB = aj
		bC = ak
		bD = al
		bE = am
		aI = cf
		bF = a7
		bG = a8
		bH = an
		goto x
	}
	a9 = af
	ba = ag
	bb = ah
	ao = ai
	bc = aj
	bd = ak
	be = al
	cg = an
	goto U
B:
	aP = Fn52838(m, c+680, 1, 12427)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = 11150416
	dz = Fn9639(m, e, 1537169, 40)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto d
	}
	bL = Fn59013(m, aa)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto d
	}
	dC = Fn9478(m, bL)
	a = m.M
	dD = Fn9639(m, e, bL, dC)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto d
	}
	dI = Fn59015(m, aP)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bN = aa
	goto D
C:
	dv = i(m.ExcTag)
	e5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dw = Fn59015(m, aO)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(e5)
		m.ExcPending = 1
	}
	goto a
d:
	dF = i(m.ExcTag)
	e6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dG = Fn59015(m, aP)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	{
		m.ExcTag = u(dF)
		m.ExcVals[0] = v(e6)
		m.ExcPending = 1
	}
	goto a
E:
	aQ = bN
	goto F
g:
	Fn56534(m, am)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if aZ != 0 {
		o = af
		q = ag
		c = ah
		l = ai
		s = aj
		n = ak
		e = al
		r = am
		aJ = a6
		R = a7
		X = a8
		f = an
		Y = cc
		aK = cd
		aL = ce
		goto y
	}
	goto X
Y:
	af = o
	ag = q
	ah = c
	ai = l
	aj = s
	ak = n
	al = e
	am = r
	a6 = aJ
	a7 = R
	a8 = X
	an = f
	cc = Y
	cd = aX
	ce = aY
	goto g
h:
	cb = ac + 1
	if cb != bT {
		ac = cb
		goto K
	}
	goto Y
i:
	ca = a0 + 1
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 4)))
	if u(ca) < u(eM) {
		ad = a5
		a0 = ca
		goto N
	}
	goto h
Z:
	eL = *I(p.Add(a, v(u(O))+12))
	a5 = eL
	goto i
R:
	eJ = *I(p.Add(a, v(u(G))+16))
	eK = *I(p.Add(a, v(u(G))+24))
	if u(ae-eJ) < u(eK) {
		bZ = ae
		cq = ct
		goto O
	}
	goto Z
S:
	a4 = ae
	cv = cu
aa:
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	cw = cv<<7 | base.I64_extend_i32_u(b2&127)
	b3 = a4 + 1
	if -1 < b2 {
		a4 = b3
		cv = cw
		goto aa
	}
	b4 = b3
	cx = cw
	goto T
}
func Fn57080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bR, s, e, bS, Y, bT, bU, ao, ap, aq, ar, l, n, as, Z, bV i
	var w, at, x, au, bW, bX, av, aw, ax, ay, az, aA, y, aB, z, aC i
	var bY, bZ, aD, aE, aa, g, f, ab, ac, aF, aG, A, aH, B, b0, aI i
	var aJ, aK, aL, aM, aN, C, aO, D, aP, b1, aQ, aR, b2, b3, E, aS i
	var F, aT, b4, b5, aU, aV, b6, b7, aW, aX, aY, aZ, b, c, h, ad i
	var b8, a0, a1, ae, b9, G, a2, H, a3, ca, cb, a4, a5, a6, a7, a8 i
	var a9, ba, K, bb, L, cc, cd, bc, bd, ce, cf, N, be, O, bf, cg i
	var ch, bg, bh, ci, cj, bi, bj, bk, bl, ck, cl, P, bm, Q, bn, cm i
	var cn, bo, bp, co, cp, R, bq, S, br, cq, cr, bs, bt, k, q, af i
	var ag, bu, bv, T, bw, U, cs, bx, by, bz, bA, bB, bC, V, bD, W i
	var bE, ct, bF, bG, bH, bI, bJ, bK, bL, ah, o, ai, aj, ak, al, am i
	var an, cu, cv, X, r, bM, cw, t, cx, bN, bO, bP, bQ, d i
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN j
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 j
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj j
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz j
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP j
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 j
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el j
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB j
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR j
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 j
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn j
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD j
	var fE j
	bR = m.G0
	s = bR - 480
	m.G0 = s
	e = 1
	bS = base.I32_div_s(l1-l0, i(24))
	switch bS {
	case 0, 1:
		d = e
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
	k = l0 + 24
	q = l0 + 48
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ag = *I(p.Add(a, v(u(l0))+24))
	bu = *I(p.Add(a, u(l0)))
	if u(ag) < u(bu) {
		goto m
	}
	if u(ag) <= u(af) {
		goto b
	}
	e4 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	e5 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(q))) = e5
	*J(p.Add(a, u(k))) = e4
	bv = l0 + 56
	e6 = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8)))
	T = l0 + 32
	e7 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(bv))) = e7
	*J(p.Add(a, u(T))) = e6
	bw = l0 + 64
	e8 = *J(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8)))
	U = l0 + 40
	e9 = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, u(bw))) = e9
	*J(p.Add(a, u(U))) = e8
	cs = *I(p.Add(a, u(k)))
	if u(bu) <= u(cs) {
		goto b
	}
	fa = *J(p.Add(a, u(k)))
	fb = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(k))) = fb
	*J(p.Add(a, u(l0))) = fa
	fc = *J(p.Add(a, u(T)))
	bx = l0 + 8
	fd = *J(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8)))
	*J(p.Add(a, u(T))) = fd
	*J(p.Add(a, u(bx))) = fc
	fe = *J(p.Add(a, u(U)))
	by = l0 + 16
	ff = *J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8)))
	*J(p.Add(a, u(U))) = ff
	*J(p.Add(a, u(by))) = fe
b:
	bH = l0 + 72
	if bH == l1 {
		d = e
		goto a
	}
	bI = 0
	bJ = s + 16
	bK = s + 8
	ah = q
	ai = bH
	ak = bI
	am = bI
	bL = ah
	o = ai
	aj = ak
	al = am
n:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	if u(cu) <= u(an) {
		bO = al
		goto g
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(o+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = cv
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = fy
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = fz
	X = aj
o:
	r = l0 + X
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(r+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+88)), 0, 8))) = fA
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(r+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+80)), 0, 8))) = fB
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(r+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+72)), 0, 8))) = fC
	if X != -48 {
		goto p
	}
	t = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = an
	fD = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 8))) = fD
	fE = *J(p.Add(a, u(bK)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 8))) = fE
	cx = *I(p.Add(a, u(bJ)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 4))) = cx
	bN = al + 1
	if bN != 8 {
		bO = bN
		goto g
	}
	d = base.B2i32(o+24 == l1)
a:
	m.G0 = s + 480
	return d
l:
	b = l0 + 24
	c = l0 + 48
	h = l0 + 72
	ad = l1 + -24
	b8 = m.G0
	a0 = b8 - 288
	m.G0 = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(ae) < u(b9) {
		goto r
	}
	if u(ae) <= u(a1) {
		goto c
	}
	dU = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	dV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = dV
	G = l0 + 40
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	a2 = l0 + 64
	dX = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	*J(p.Add(a, u(G))) = dX
	H = l0 + 32
	dY = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	a3 = l0 + 56
	dZ = *J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8)))
	*J(p.Add(a, u(H))) = dZ
	*J(p.Add(a, u(c))) = dU
	*J(p.Add(a, u(a2))) = dW
	*J(p.Add(a, u(a3))) = dY
	ca = *I(p.Add(a, u(b)))
	cb = *I(p.Add(a, u(l0)))
	if u(cb) <= u(ca) {
		goto c
	}
	d0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	d1 = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = d1
	a4 = l0 + 16
	d2 = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	d3 = *J(p.Add(a, u(G)))
	*J(p.Add(a, u(a4))) = d3
	a5 = l0 + 8
	d4 = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	d5 = *J(p.Add(a, u(H)))
	*J(p.Add(a, u(a5))) = d5
	*J(p.Add(a, u(b))) = d0
	*J(p.Add(a, u(G))) = d2
	*J(p.Add(a, u(H))) = d4
c:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cf = *I(p.Add(a, u(c)))
	if u(cf) <= u(ce) {
		goto f
	}
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(c))) = ep
	N = l0 + 64
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	be = l0 + 88
	er = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	*J(p.Add(a, u(N))) = er
	O = l0 + 56
	es = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	bf = l0 + 80
	et = *J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	*J(p.Add(a, u(O))) = et
	*J(p.Add(a, u(h))) = eo
	*J(p.Add(a, u(be))) = eq
	*J(p.Add(a, u(bf))) = es
	cg = *I(p.Add(a, u(c)))
	ch = *I(p.Add(a, u(b)))
	if u(ch) <= u(cg) {
		goto f
	}
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	ev = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = ev
	bg = l0 + 40
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 8)))
	ex = *J(p.Add(a, u(N)))
	*J(p.Add(a, u(bg))) = ex
	bh = l0 + 32
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8)))
	ez = *J(p.Add(a, u(O)))
	*J(p.Add(a, u(bh))) = ez
	*J(p.Add(a, u(c))) = eu
	*J(p.Add(a, u(N))) = ew
	*J(p.Add(a, u(O))) = ey
	ci = *I(p.Add(a, u(b)))
	cj = *I(p.Add(a, u(l0)))
	if u(cj) <= u(ci) {
		goto f
	}
	eA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	eB = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = eB
	bi = l0 + 16
	eC = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	bj = l0 + 40
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	*J(p.Add(a, u(bi))) = eD
	bk = l0 + 8
	eE = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	bl = l0 + 32
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	*J(p.Add(a, u(bk))) = eF
	*J(p.Add(a, u(b))) = eA
	*J(p.Add(a, u(bj))) = eC
	*J(p.Add(a, u(bl))) = eE
f:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cl = *I(p.Add(a, u(h)))
	if u(cl) <= u(ck) {
		goto e
	}
	eG = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, u(h))) = eH
	P = l0 + 88
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	bm = l1 + -8
	eJ = *J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8)))
	*J(p.Add(a, u(P))) = eJ
	Q = l0 + 80
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	bn = l1 + -16
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8)))
	*J(p.Add(a, u(Q))) = eL
	*J(p.Add(a, u(ad))) = eG
	*J(p.Add(a, u(bm))) = eI
	*J(p.Add(a, u(bn))) = eK
	cm = *I(p.Add(a, u(h)))
	cn = *I(p.Add(a, u(c)))
	if u(cn) <= u(cm) {
		goto e
	}
	eM = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	eN = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = eN
	bo = l0 + 64
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 8)))
	eP = *J(p.Add(a, u(P)))
	*J(p.Add(a, u(bo))) = eP
	bp = l0 + 56
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8)))
	eR = *J(p.Add(a, u(Q)))
	*J(p.Add(a, u(bp))) = eR
	*J(p.Add(a, u(h))) = eM
	*J(p.Add(a, u(P))) = eO
	*J(p.Add(a, u(Q))) = eQ
	co = *I(p.Add(a, u(c)))
	cp = *I(p.Add(a, u(b)))
	if u(cp) <= u(co) {
		goto e
	}
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	eT = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = eT
	R = l0 + 40
	eU = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	bq = l0 + 64
	eV = *J(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 8)))
	*J(p.Add(a, u(R))) = eV
	S = l0 + 32
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	br = l0 + 56
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8)))
	*J(p.Add(a, u(S))) = eX
	*J(p.Add(a, u(c))) = eS
	*J(p.Add(a, u(bq))) = eU
	*J(p.Add(a, u(br))) = eW
	cq = *I(p.Add(a, u(b)))
	cr = *I(p.Add(a, u(l0)))
	if u(cr) <= u(cq) {
		goto e
	}
	eY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	eZ = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = eZ
	bs = l0 + 16
	e0 = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8)))
	e1 = *J(p.Add(a, u(R)))
	*J(p.Add(a, u(bs))) = e1
	bt = l0 + 8
	e2 = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8)))
	e3 = *J(p.Add(a, u(S)))
	*J(p.Add(a, u(bt))) = e3
	*J(p.Add(a, u(b))) = eY
	*J(p.Add(a, u(R))) = e0
	*J(p.Add(a, u(S))) = e2
e:
	m.G0 = a0 + 288
	d = e
	goto a
k:
	aa = l1 + -24
	g = l0 + 48
	f = l0 + 24
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ac = *I(p.Add(a, v(u(l0))+24))
	aF = *I(p.Add(a, u(l0)))
	if u(ac) < u(aF) {
		goto s
	}
	if u(ac) <= u(ab) {
		goto d
	}
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(g))) = c9
	*J(p.Add(a, u(f))) = c8
	aG = l0 + 56
	da = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	A = l0 + 32
	db = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(aG))) = db
	*J(p.Add(a, u(A))) = da
	aH = l0 + 64
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	B = l0 + 40
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(aH))) = dd
	*J(p.Add(a, u(B))) = dc
	b0 = *I(p.Add(a, u(f)))
	if u(aF) <= u(b0) {
		goto d
	}
	de = *J(p.Add(a, u(f)))
	df = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(f))) = df
	*J(p.Add(a, u(l0))) = de
	dg = *J(p.Add(a, u(A)))
	aI = l0 + 8
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	*J(p.Add(a, u(A))) = dh
	*J(p.Add(a, u(aI))) = dg
	di = *J(p.Add(a, u(B)))
	aJ = l0 + 16
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	*J(p.Add(a, u(B))) = dj
	*J(p.Add(a, u(aJ))) = di
d:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(b3) <= u(b2) {
		d = e
		goto a
	}
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, u(g))) = dD
	E = l0 + 64
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	aS = l1 + -8
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	*J(p.Add(a, u(E))) = dF
	F = l0 + 56
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	aT = l1 + -16
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	*J(p.Add(a, u(F))) = dH
	*J(p.Add(a, u(aa))) = dC
	*J(p.Add(a, u(aS))) = dE
	*J(p.Add(a, u(aT))) = dG
	b4 = *I(p.Add(a, u(g)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if u(b5) <= u(b4) {
		d = e
		goto a
	}
	dI = *J(p.Add(a, u(g)))
	dJ = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(g))) = dJ
	*J(p.Add(a, u(f))) = dI
	dK = *J(p.Add(a, u(F)))
	aU = l0 + 32
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	*J(p.Add(a, u(F))) = dL
	*J(p.Add(a, u(aU))) = dK
	dM = *J(p.Add(a, u(E)))
	aV = l0 + 40
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, u(E))) = dN
	*J(p.Add(a, u(aV))) = dM
	b6 = *I(p.Add(a, v(u(l0))+24))
	b7 = *I(p.Add(a, u(l0)))
	if u(b7) <= u(b6) {
		d = e
		goto a
	}
	dO = *J(p.Add(a, u(f)))
	dP = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(f))) = dP
	*J(p.Add(a, u(l0))) = dO
	aW = l0 + 32
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	aX = l0 + 8
	dR = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	*J(p.Add(a, u(aW))) = dR
	*J(p.Add(a, u(aX))) = dQ
	aY = l0 + 40
	dS = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	aZ = l0 + 16
	dT = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	*J(p.Add(a, u(aY))) = dT
	*J(p.Add(a, u(aZ))) = dS
	d = e
	goto a
j:
	l = l0 + 24
	n = l1 + -24
	as = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bV = *I(p.Add(a, u(l0)))
	if u(Z) < u(bV) {
		goto t
	}
	if u(Z) <= u(as) {
		d = e
		goto a
	}
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l))) = cF
	w = l0 + 40
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	at = l1 + -8
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(w))) = cH
	x = l0 + 32
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	au = l1 + -16
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, u(x))) = cJ
	*J(p.Add(a, u(n))) = cE
	*J(p.Add(a, u(at))) = cG
	*J(p.Add(a, u(au))) = cI
	bW = *I(p.Add(a, v(u(l0))+24))
	bX = *I(p.Add(a, u(l0)))
	if u(bX) <= u(bW) {
		d = e
		goto a
	}
	cK = *J(p.Add(a, u(l)))
	cL = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l))) = cL
	*J(p.Add(a, u(l0))) = cK
	cM = *J(p.Add(a, u(x)))
	av = l0 + 8
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	*J(p.Add(a, u(x))) = cN
	*J(p.Add(a, u(av))) = cM
	cO = *J(p.Add(a, u(w)))
	aw = l0 + 16
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(w))) = cP
	*J(p.Add(a, u(aw))) = cO
	d = e
	goto a
i:
	Y = l1 + -24
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(bU) <= u(bT) {
		d = e
		goto a
	}
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, u(l0))) = cz
	ao = l0 + 16
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	ap = l1 + -8
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(ao))) = cB
	aq = l0 + 8
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l1 + -16
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aq))) = cD
	*J(p.Add(a, u(Y))) = cy
	*J(p.Add(a, u(ap))) = cA
	*J(p.Add(a, u(ar))) = cC
	d = e
	goto a
t:
	if !(u(Z) <= u(as)) {
		cQ = *J(p.Add(a, u(l0)))
		cR = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
		*J(p.Add(a, u(l0))) = cR
		ax = l0 + 16
		cS = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
		ay = l1 + -8
		cT = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
		*J(p.Add(a, u(ax))) = cT
		az = l0 + 8
		cU = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
		aA = l1 + -16
		cV = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
		*J(p.Add(a, u(az))) = cV
		*J(p.Add(a, u(n))) = cQ
		*J(p.Add(a, u(ay))) = cS
		*J(p.Add(a, u(aA))) = cU
		d = e
		goto a
	}
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	cX = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l))) = cX
	*J(p.Add(a, u(l0))) = cW
	y = l0 + 32
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	aB = l0 + 8
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, u(y))) = cZ
	*J(p.Add(a, u(aB))) = cY
	z = l0 + 40
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	aC = l0 + 16
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	*J(p.Add(a, u(z))) = c1
	*J(p.Add(a, u(aC))) = c0
	bY = *I(p.Add(a, u(n)))
	bZ = *I(p.Add(a, v(u(l0))+24))
	if u(bZ) <= u(bY) {
		d = e
		goto a
	}
	c2 = *J(p.Add(a, u(l)))
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(l))) = c3
	c4 = *J(p.Add(a, u(z)))
	aD = l1 + -8
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(z))) = c5
	c6 = *J(p.Add(a, u(y)))
	aE = l1 + -16
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*J(p.Add(a, u(y))) = c7
	*J(p.Add(a, u(n))) = c2
	*J(p.Add(a, u(aD))) = c4
	*J(p.Add(a, u(aE))) = c6
	d = e
	goto a
s:
	if !(u(ac) <= u(ab)) {
		dk = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		dl = *J(p.Add(a, u(l0)))
		*J(p.Add(a, u(g))) = dl
		*J(p.Add(a, u(l0))) = dk
		aK = l0 + 56
		dm = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
		aL = l0 + 8
		dn = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
		*J(p.Add(a, u(aK))) = dn
		*J(p.Add(a, u(aL))) = dm
		aM = l0 + 64
		do = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
		aN = l0 + 16
		dp = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
		*J(p.Add(a, u(aM))) = dp
		*J(p.Add(a, u(aN))) = do
		goto d
	}
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	dr = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(f))) = dr
	*J(p.Add(a, u(l0))) = dq
	C = l0 + 32
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	aO = l0 + 8
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	*J(p.Add(a, u(C))) = dt
	*J(p.Add(a, u(aO))) = ds
	D = l0 + 40
	du = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	aP = l0 + 16
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	*J(p.Add(a, u(D))) = dv
	*J(p.Add(a, u(aP))) = du
	b1 = *I(p.Add(a, v(u(l0))+24))
	if u(b1) <= u(ab) {
		goto d
	}
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	dx = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(g))) = dx
	*J(p.Add(a, u(f))) = dw
	aQ = l0 + 56
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	dz = *J(p.Add(a, u(C)))
	*J(p.Add(a, u(aQ))) = dz
	*J(p.Add(a, u(C))) = dy
	aR = l0 + 64
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	dB = *J(p.Add(a, u(D)))
	*J(p.Add(a, u(aR))) = dB
	*J(p.Add(a, u(D))) = dA
	goto d
r:
	if !(u(ae) <= u(a1)) {
		d6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		d7 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		*J(p.Add(a, u(l0))) = d7
		a6 = l0 + 16
		d8 = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8)))
		a7 = l0 + 64
		d9 = *J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8)))
		*J(p.Add(a, u(a6))) = d9
		a8 = l0 + 8
		ea = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8)))
		a9 = l0 + 56
		eb = *J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8)))
		*J(p.Add(a, u(a8))) = eb
		*J(p.Add(a, u(c))) = d6
		*J(p.Add(a, u(a7))) = d8
		*J(p.Add(a, u(a9))) = ea
		goto c
	}
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = ed
	ba = l0 + 16
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8)))
	K = l0 + 40
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(ba))) = ef
	bb = l0 + 8
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8)))
	L = l0 + 32
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(bb))) = eh
	*J(p.Add(a, u(b))) = ec
	*J(p.Add(a, u(K))) = ee
	*J(p.Add(a, u(L))) = eg
	cc = *I(p.Add(a, u(c)))
	cd = *I(p.Add(a, u(b)))
	if u(cd) <= u(cc) {
		goto c
	}
	ei = *J(p.Add(a, u(b)))
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = ej
	ek = *J(p.Add(a, u(K)))
	bc = l0 + 64
	el = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8)))
	*J(p.Add(a, u(K))) = el
	em = *J(p.Add(a, u(L)))
	bd = l0 + 56
	en = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8)))
	*J(p.Add(a, u(L))) = en
	*J(p.Add(a, u(c))) = ei
	*J(p.Add(a, u(bc))) = ek
	*J(p.Add(a, u(bd))) = em
	goto c
m:
	if !(u(ag) <= u(af)) {
		fg = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		fh = *J(p.Add(a, u(l0)))
		*J(p.Add(a, u(q))) = fh
		*J(p.Add(a, u(l0))) = fg
		bz = l0 + 56
		fi = *J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8)))
		bA = l0 + 8
		fj = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
		*J(p.Add(a, u(bz))) = fj
		*J(p.Add(a, u(bA))) = fi
		bB = l0 + 64
		fk = *J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
		bC = l0 + 16
		fl = *J(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8)))
		*J(p.Add(a, u(bB))) = fl
		*J(p.Add(a, u(bC))) = fk
		goto b
	}
	fm = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	fn = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(k))) = fn
	*J(p.Add(a, u(l0))) = fm
	V = l0 + 32
	fo = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	bD = l0 + 8
	fp = *J(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8)))
	*J(p.Add(a, u(V))) = fp
	*J(p.Add(a, u(bD))) = fo
	W = l0 + 40
	fq = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	bE = l0 + 16
	fr = *J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8)))
	*J(p.Add(a, u(W))) = fr
	*J(p.Add(a, u(bE))) = fq
	ct = *I(p.Add(a, v(u(l0))+24))
	if u(ct) <= u(af) {
		goto b
	}
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	ft = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(q))) = ft
	*J(p.Add(a, u(k))) = fs
	bF = l0 + 56
	fu = *J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	fv = *J(p.Add(a, u(V)))
	*J(p.Add(a, u(bF))) = fv
	*J(p.Add(a, u(V))) = fu
	bG = l0 + 64
	fw = *J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	fx = *J(p.Add(a, u(W)))
	*J(p.Add(a, u(bG))) = fx
	*J(p.Add(a, u(W))) = fw
	goto b
u:
	d = 1
	goto a
g:
	bP = 24
	bQ = o + bP
	if bQ != l1 {
		ah = o
		ai = bQ
		ak = aj + bP
		am = bO
		bL = ah
		o = ai
		aj = ak
		al = am
		goto n
	}
	goto u
h:
	t = l0 + bM + 72
	goto q
p:
	bM = X + -24
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 4)))
	if u(an) < u(cw) {
		X = bM
		goto o
	}
	goto h
	goto h
}
func Fn58889(m *base.Module, l0 int32) {
	a := m.M
	var C, az, c, L, z, g, e, aA, aB, aC, aD, N, h, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var O, P, D, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, Q, bd, E, be, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, r, bq, R, br, bs, bt, bu, S, bv, bw, bx, by, T, bz i
	var W, bA, bB, bC, X, F, f, bD, Y, s, bE, Z, q, n, t, aa i
	var bF, A, bG, ab, ac, w, x, bH, G, ad, o, bI, H, bJ, bK, bL i
	var bM, bN, bO, bP, bQ, bR, bS, d, ae, bT, bU, bV, bW, bX, bY, bZ i
	var af, l, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd i
	var ce, cf, cg, ch, ci, cj, ck, cl, ag, K, cm, cn, co, cp, cq, cr i
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, ah, cC, cD, cE, cF, cG i
	var y, cH, ai, cI, cJ, cK, cL, aj, cM, cN, cO, cP, ak, cQ, al, cR i
	var cS, cT i
	var am, cU, cV, an, ao, cW, cX, cY, ap, aq, cZ, c0, c1, c2, c3, ar j
	var c4, as, c5, at, c6, c7, au, av, c8, c9, aw, ax, da, db, dc, ay j
	var dd, de j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aN, aV, aY, a0, a2, a5, a9, bf, bi, bk, bq, bw, bB, bP, bX
	_, _, _, _, _, _, _, _, _, _ = b9, ci, cn, cp, cr, cu, cz, cH, cN, cS
	C = 0
	az = m.G0
	c = az - 800
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = C
	*I(p.Add(a, v(u(c))+640)) = C
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if L == C {
		goto f
	}
	z = c + 652
	g = L
k:
	e = Fn58867(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), base.Ui32(i(1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 384, 4))) = l0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 472, 4)))
	base.MemoryCopy(m, aC, g+24, i(140))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, v(u(e))+48)) = am
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = 309
	*I(p.Add(a, v(u(c))+648)) = 500776
	cU = *J(p.Add(a, v(u(c))+648))
	*J(p.Add(a, v(u(c))+24)) = cU
	N = aD + base.I32_wrap_i64(am)&255*192
	h = N + 704
	Fn52839(m, h, c+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn58891(m, N+800, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto l
	}
	aP = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(aP))
	aQ = base.AtomicLoad32_8u(m, h, i(28))
	if aQ != 1 {
		goto m
	}
	aR = 0
	base.AtomicStore32_8(m, h, i(28), aR)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto n
	}
	aV = 0
	aW = *I(p.Add(a, k[149]))
	*I(p.Add(a, k[149])) = aW + 1
m:
	O = 1
	*B(p.Add(a, v(u(e))+208)) = b(O)
	*I(p.Add(a, v(u(e))+388)) = g
	P = *I(p.Add(a, v(u(g))+8))
	if P == O {
		goto o
	}
	if 2 < u(P+-5) {
		goto p
	}
	D = Fn52838(m, c+648, 3, 13029)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150376
	aY = Fn9639(m, z, 1516539, 12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	an = *J(p.Add(a, v(u(e))+48))
	if an == 0 {
		goto q
	}
	ao = an
r:
	a0 = Fn8127(m, z, ao)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	a2 = Fn9639(m, z, 1264932, 30)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	a9 = Fn59015(m, D)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, k[155]))
	if bb != 0 {
		goto s
	}
	bc = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(64), 4))), u(bc))
	Q = *I(p.Add(a, k[156]))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 49856, 4)))
	*I(p.Add(a, v(u(Q))+v(k[157]))) = bd + 1
g:
	cY = *J(p.Add(a, v(u(e))+48))
	ap = cY
t:
	*J(p.Add(a, v(u(e))+56)) = ap
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(64), 4)))))
	if bn == 2 {
		goto u
	}
	bo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(64), 4)))))
	if bo != 3 {
		goto v
	}
u:
	bp = m.G0
	r = bp - 16
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = 0
	aq = 1000000000
	bq = Fn9115(m, 0, aq, r+8)
	a = m.M
	cZ = *J(p.Add(a, v(u(r))+8))
	c0 = base.I64_div_u_s(cZ, aq)
	m.G0 = r + 16
	c1 = c0 * 1000000
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(248), 8))), v(c1))
v:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 1))))
	*B(p.Add(a, v(u(e))+236)) = b(R)
	if R != 1 {
		goto w
	}
	*I(p.Add(a, v(u(e))+232)) = 1
w:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 208, 4)))
	if br != 0 {
		goto x
	}
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 224, 8)))
	*J(p.Add(a, v(u(e))+360)) = c2 + 1
	bs = *I(p.Add(a, v(u(g))+176))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 36, 4)))
	*I(p.Add(a, v(u(e))+368)) = bt
x:
	bu = *I(p.Add(a, v(u(c))+644))
	*I(p.Add(a, v(u(c))+644)) = bu + 1
	c3 = *J(p.Add(a, v(u(e))+48))
	*U(p.Add(a, v(u(c))+648)) = u(c3)
	S = Fn53425(m, c+488, 3, 14016, c+648)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 11150376
	bw = Fn59015(m, S)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn58892(m, e, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 240, 4)))
	if T != 0 {
		g = T
		goto k
	}
	bz = *I(p.Add(a, v(u(c))+644))
	if bz == 0 {
		goto f
	}
	W = Fn53229(m, c+336, 3, 14022, c+644)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 11150376
	bB = Fn59015(m, W)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
f:
	X = *I(p.Add(a, v(u(l0))+60))
	if X == 0 {
		goto y
	}
	F = c + 652
	f = X
z:
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = 1039
	*I(p.Add(a, v(u(c))+648)) = 503479
	c4 = *J(p.Add(a, v(u(c))+648))
	*J(p.Add(a, v(u(c))+16)) = c4
	Y = bD + base.I32_wrap_i64(ar)&255*192
	s = Y + 704
	Fn52839(m, s, c+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+648)) = ar
	Z = Y + 800
	q = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if n == q {
		o = q
		goto b
	}
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 8)))
	t = base.I32_wrap_i64(j(v(as) >> 8))
	aa = base.I32_popcnt(n)
	if 1 < u(aa) {
		goto A
	}
	A = (n + -1) & t
h:
	bG = *I(p.Add(a, u(Z)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bG+A<<2)), 0, 4)))
	if ab == 0 {
		o = q
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac == 0 {
		o = q
		goto b
	}
	w = ac
B:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x == t {
		goto C
	}
	if 1 < u(aa) {
		goto D
	}
	G = x & (n + -1)
i:
	if G != A {
		o = q
		goto b
	}
E:
	ad = *I(p.Add(a, u(w)))
	if ad != 0 {
		w = ad
		goto B
	}
	o = q
b:
	if o != 0 {
		goto F
	}
	H = 0
G:
	bJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), u(bJ))
	bK = base.AtomicLoad32_8u(m, s, i(28))
	if bK != 1 {
		goto H
	}
	bL = 0
	base.AtomicStore32_8(m, s, i(28), bL)
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Fn57688(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto I
	}
	bP = 0
	bQ = *I(p.Add(a, k[149]))
	*I(p.Add(a, k[149])) = bQ + 1
H:
	if H != 0 {
		d = H
		goto J
	}
	bR = Fn58867(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = bR
J:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 384, 4)))
	if ae == 0 {
		goto K
	}
	if ae != l0 {
		goto L
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 208, 4)))
	if bT == 0 {
		goto d
	}
	bU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if bU != 3 {
		goto d
	}
	*I(p.Add(a, v(u(f))+8)) = 6
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 4)))
	base.MemoryCopy(m, f+24, bV, i(140))
	bW = *I(p.Add(a, v(u(f))+164))
	*I(p.Add(a, v(u(f))+164)) = bW | 1
d:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 4)))
	if cl != 0 {
		goto M
	}
	*I(p.Add(a, v(u(d))+392)) = f
	ag = *I(p.Add(a, v(u(f))+8))
	if ag == 1 {
		goto N
	}
	if 2 < u(ag+-5) {
		goto O
	}
	K = Fn52838(m, c+648, 3, 13031)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 11150376
	cn = Fn9639(m, F, 1516539, 12)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto e
	}
	au = *J(p.Add(a, v(u(d))+48))
	if au == 0 {
		goto P
	}
	av = au
Q:
	cp = Fn8127(m, F, av)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto e
	}
	cr = Fn9639(m, F, 1264932, 30)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto e
	}
	cz = Fn59015(m, K)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if cB != 0 {
		goto R
	}
	ah = *I(p.Add(a, k[156]))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 49856, 4)))
	*I(p.Add(a, v(u(ah))+v(k[157]))) = cC + 1
R:
	cD = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4))), u(cD))
S:
	c9 = *J(p.Add(a, v(u(d))+48))
	aw = c9
T:
	*J(p.Add(a, v(u(d))+56)) = aw
	cE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if cE == 2 {
		goto U
	}
	cF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if cF != 3 {
		goto V
	}
U:
	cG = m.G0
	y = cG - 16
	m.G0 = y
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = 0
	ax = 1000000000
	cH = Fn9115(m, 0, ax, y+8)
	a = m.M
	da = *J(p.Add(a, v(u(y))+8))
	db = base.I64_div_u_s(da, ax)
	m.G0 = y + 16
	dc = db * 1000000
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(248), 8))), v(dc))
V:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 1))))
	*B(p.Add(a, v(u(d))+236)) = b(ai)
	if ai != 1 {
		goto W
	}
	*I(p.Add(a, v(u(d))+232)) = 1
W:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 208, 4)))
	if cI != 0 {
		goto j
	}
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 224, 8)))
	dd = *J(p.Add(a, v(u(d))+360))
	if v(ay) < v(dd) {
		goto j
	}
	*J(p.Add(a, v(u(d))+360)) = ay + 1
	cJ = *I(p.Add(a, v(u(f))+176))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 36, 4)))
	*I(p.Add(a, v(u(d))+368)) = cK
j:
	cL = *I(p.Add(a, v(u(c))+640))
	*I(p.Add(a, v(u(c))+640)) = cL + 1
	de = *J(p.Add(a, v(u(d))+48))
	*U(p.Add(a, v(u(c))+648)) = u(de)
	aj = Fn53425(m, c+184, 3, 14017, c+648)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 11150376
	cN = Fn59015(m, aj)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn58892(m, d, f)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 240, 4)))
	if ak != 0 {
		f = ak
		goto z
	}
y:
	cQ = *I(p.Add(a, v(u(c))+640))
	if cQ == 0 {
		goto X
	}
	al = Fn53229(m, c+32, 3, 14023, c+640)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 11150376
	cS = Fn59015(m, al)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
X:
	m.G0 = c + 800
	return
a:
	return
l:
	aG = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(aH))
	aI = base.AtomicLoad32_8u(m, h, i(28))
	if aI != 1 {
		goto Y
	}
	aJ = 0
	base.AtomicStore32_8(m, h, i(28), aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto Z
	}
	aN = 0
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[149])) = aO + 1
Y:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto a
Z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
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
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a8 = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(64), 4))), u(a8))
	ap = -1
	goto t
p:
	a7 = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(64), 4))), u(a7))
	goto g
c:
	a4 = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn59015(m, D)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
q:
	ao = base.I64_extend_i32_u(e) | 281474976710656
	goto r
s:
	E = Fn52838(m, c+648, 3, 13030)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 11150376
	bf = Fn9639(m, z, 1239824, 58)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto aa
	}
	bk = Fn59015(m, E)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(64), 4))), u(bm))
	goto g
aa:
	bh = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = Fn59015(m, E)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto a
A:
	if u(t) < u(n) {
		A = t
		goto h
	}
	bF = base.I32_rem_u_s(t, n)
	A = bF
	goto h
C:
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	if c5 != as {
		goto E
	}
	o = w
	goto b
D:
	if u(x) < u(n) {
		G = x
		goto i
	}
	bH = base.I32_rem_u_s(x, n)
	G = bH
	goto i
F:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	H = bI
	goto G
I:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cc = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(cc))
	cd = base.AtomicLoad32_8u(m, l, i(28))
	if cd != 1 {
		goto ac
	}
	ce = 0
	base.AtomicStore32_8(m, l, i(28), ce)
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto ad
	}
	ci = 0
	cj = *I(p.Add(a, k[149]))
	*I(p.Add(a, k[149])) = cj + 1
ac:
	ck = 1
	*B(p.Add(a, v(u(d))+208)) = b(ck)
	goto d
L:
	Fn58989(m, 355702, 503479, 956)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(d))+384)) = l0
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 4)))
	base.MemoryCopy(m, bY, f+24, i(140))
	at = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(d))+48)) = at
	bZ = *I(p.Add(a, k[156]))
	*I(p.Add(a, v(u(c))+652)) = 309
	*I(p.Add(a, v(u(c))+648)) = 500776
	c6 = *J(p.Add(a, v(u(c))+648))
	*J(p.Add(a, v(u(c))+8)) = c6
	af = bZ + base.I32_wrap_i64(at)&255*192
	l = af + 704
	Fn52839(m, l, c+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn58891(m, af+800, d)
	a = m.M
	b1 = m.ExcPending
	if b1 == 0 {
		goto ab
	}
	b2 = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(b3))
	b4 = base.AtomicLoad32_8u(m, l, i(28))
	if b4 != 1 {
		goto ae
	}
	b5 = 0
	base.AtomicStore32_8(m, l, i(28), b5)
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto af
	}
	b9 = 0
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[149])) = ca + 1
ae:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto a
af:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cy = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4))), u(cy))
	goto S
N:
	cx = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4))), u(cx))
	aw = -1
	goto T
M:
	Fn58989(m, 204229, 503479, 975)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ct = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cu = Fn59015(m, K)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto a
P:
	av = base.I64_extend_i32_u(d) | 281474976710656
	goto Q
}
func Fn59087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aq, ar, bS, bT, as, bU, bV, at, au, bW, bX, bY, av, aw, ax, bZ i
	var ay, r, az, aA, b0, b1, b2, aB, b3, aC, k, n, N, b4, aD, aE i
	var aF, l, b5, aG, O, b6, b7, b8, aH, aI, b9, ca, b, aJ, cb, cc i
	var aK, aL, cd, aM, ce, cf, cg, aN, aO, aP, aQ, aR, A, ch, P, aS i
	var Q, R, S, s, t, x, y, ci, T, aT, cj, C, V, aU, ck, W i
	var X, cl, cm, aV, D, w, aW, aX, cn, E, F, aY, aZ, a0, Y, a1 i
	var a2, a3, a4, Z, a5, a6, a7, a8, z, co, cp, aa, ab, ac, cq, a9 i
	var ad, ae, af, ba, bb, bc, bd, G, c, e, cr, be, ag, cs, ct, bf i
	var ah, cu, bg, bh, cv, cw, bi, bj, cx, bk, cy, bl, bm, cz, cA, cB i
	var cC, cD, bn, bo, cE, bp, cF, bq, cG, cH, br, cI, f, o, ai, aj i
	var ak, bs, bt, bu, bv, bw, K, d, al, g, cJ, bx, am, cK, cL, by i
	var an, cM, bz, bA, cN, cO, bB, bC, cP, bD, cQ, bE, bF, bG, cR, cS i
	var cT, cU, cV, cW, bH, bI, cX, bJ, cY, bK, bL, cZ, c0, c1, bM, bN i
	var c2, c3, h, q, L, bO, bP, ao, bQ, ap, c4 i
	var bR j
	aq = 1
	ar = *I(p.Add(a, base.MemoryEA32(m, u(l1), 20, 24)))
	bS = i(*B(p.Add(a, base.MemoryEA32(m, u(ar), 48, 49))))
	if bS&aq == 0 {
		goto p
	}
	bT = i(*B(p.Add(a, base.MemoryEA32(m, u(l0+-3), 0, 1))))
	as = bT & 7
	if as == 0 {
		goto q
	}
	switch as + -1 {
	case 0:
		goto r
	case 1, 2:
		k = aq
		goto a
	default:
	}
	Fn58989(m, 0, 518123, 385)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if u(k) <= u(l3) {
		n = k
		goto s
	}
	n = l3
s:
	N = n + 3
	if l2 == 0 {
		goto t
	}
	b4 = *I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4)))
	if u(N) <= u(b4) {
		b = l2
		aJ = ar
		goto u
	}
t:
	aD = N << 2
	aE = *I(p.Add(a, base.MemoryEA32(m, u(l5), 0, 4)))
	if aE != 0 {
		aH = aE
		goto v
	}
	aF = 0
	l = Fn59055(m, aF, aD, aF)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto d
	}
	if l == 0 {
		goto w
	}
	aG = l + 16
	bR = 0
	*J(p.Add(a, base.MemoryEA32(m, u(aG), 0, 8))) = bR
	*J(p.Add(a, base.MemoryEA32(m, u(l), 8, 16))) = bR
	O = l + 24
	b6 = 0
	*I(p.Add(a, base.MemoryEA32(m, u(O), 0, 4))) = b6
	*I(p.Add(a, u(aG))) = l
	*I(p.Add(a, base.MemoryEA32(m, u(l), 20, 24))) = l
	b7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4)))))
	b8 = b7 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), u(b8))
w:
	*I(p.Add(a, u(l5))) = l
	aH = l
v:
	aI = Fn59089(m, aH, aD)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aI), 0, 4))) = N
	ca = *I(p.Add(a, v(u(l1))+20))
	b = aI
	aJ = ca
u:
	*I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8))) = n
	cb = i(*B(p.Add(a, base.MemoryEA32(m, u(aJ), 48, 49))))
	if cb&1 == 0 {
		goto x
	}
	cc = i(*B(p.Add(a, base.MemoryEA32(m, u(l0+-3), 0, 1))))
	aK = cc & 7
	if aK == 0 {
		goto y
	}
	aL = -1
	switch aK + aL {
	case 0:
		goto z
	case 1, 2:
		goto A
	default:
		aQ = aL
	}
B:
	aR = l0 + -6
	A = *I(p.Add(a, base.MemoryEA32(m, u(l1), 44, 48)))
	if A&33554432 == 0 {
		goto C
	}
	P = i(u(A)>>10) & 1023
f:
	aS = 0
	Q = b + 12
	R = 8
	S = aS
	s = aS
	t = aR - i(u(P+7)>>3)
	x = aR
	y = 1
D:
	if aQ != S {
		goto E
	}
	aY = s + 4
	aZ = x
	a0 = y
F:
	Y = aY
	a1 = t
	a2 = aZ
	a3 = a0
G:
	a4 = Y
	Z = a1
	a5 = a2
	a6 = a3
	a7 = Y
H:
	*I(p.Add(a, base.MemoryEA32(m, u(Q), 0, 4))) = a7
	a8 = S + 1
	if u(a8) < u(n) {
		Q = Q + 4
		R = R + 12
		S = a8
		s = a4
		t = Z
		x = a5
		y = a6
		goto D
	}
	*I(p.Add(a, base.MemoryEA32(m, u(b), 8, 12))) = Z ^ -1 + l0 | -2147483648
	return b
p:
	ay = i(*H(p.Add(a, base.MemoryEA32(m, u(l0+-4), 0, 2))))
	r = (i(u(ay)>>9) | ay<<7) & 1023
	az = *I(p.Add(a, base.MemoryEA32(m, u(l1), 32, 36)))
	if az&64 == 0 {
		k = r
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA32(m, u(l1), 44, 48)))
	if aA&100663296 == 0 {
		k = r
		goto a
	}
	b0 = *I(p.Add(a, v(u(l1))+12))
	b1 = Fn9471(m, b0, 11201340)
	a = m.M
	if b1 != 0 {
		goto I
	}
	if 1 < u(r) {
		goto g
	}
	k = r
	goto a
r:
	au = *I(p.Add(a, base.MemoryEA32(m, u(l1), 32, 36)))
	if au&4096 != 0 {
		ax = 1
		goto J
	}
	if au&64 == 0 {
		goto K
	}
	bW = *I(p.Add(a, base.MemoryEA32(m, u(l1), 36, 40)))
	aw = i(u(bW) >> 13)
L:
	ax = aw & 1023
J:
	k = ax + 1
	goto a
q:
	bU = *I(p.Add(a, base.MemoryEA32(m, u(l1), 40, 44)))
	bV = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 47, 48))))
	if bV&4 != 0 {
		goto M
	}
	at = 10
N:
	k = i(u(bU)>>(uint(at)%32)) & 1023
	goto a
M:
	at = 20
	goto N
K:
	bX = *I(p.Add(a, base.MemoryEA32(m, u(l1), 40, 44)))
	bY = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 47, 48))))
	if bY&4 != 0 {
		goto O
	}
	av = 10
P:
	aw = i(u(bX) >> (uint(av) % 32))
	goto L
O:
	av = 20
	goto P
d:
	return 0
g:
	b3 = *I(p.Add(a, v(u(l1))+40))
	if aA&67108864 != 0 {
		goto Q
	}
	aC = 10
R:
	k = i(u(b3)>>(uint(aC)%32)) & 1023
	goto a
I:
	if az&4096 != 0 {
		aB = 2
		goto S
	}
	b2 = *I(p.Add(a, v(u(l1))+36))
	aB = i(u(b2)>>13)&1023 + 1
S:
	if u(r) <= u(aB) {
		k = r
		goto a
	}
	goto g
Q:
	aC = 20
	goto R
T:
	Fn58989(m, 1454613, 518123, 138)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	z = l0 + -6
	co = i(*B(p.Add(a, base.MemoryEA32(m, u(z), 0, 1))))
	if co&64 != 0 {
		goto U
	}
	aa = 6
	ab = 0
V:
	ac = l0 + -4
	cq = i(*B(p.Add(a, base.MemoryEA32(m, u(ac), 0, 1))))
	a9 = cq << 8
	ad = l0 + -3
	ae = i(*B(p.Add(a, base.MemoryEA32(m, u(ad), 0, 1))))
	if ae&1 == 0 {
		goto W
	}
	af = 1
	ba = i(u(a9|ae)>>(uint(af)%32))&1023 + aa
	*I(p.Add(a, base.MemoryEA32(m, u(b), 8, 12))) = ba
	if u(af) < u(n) {
		goto X
	}
	bb = af
Y:
	bc = 0
	bd = ab & 255
	G = ba
	c = bc
	e = bc
Z:
	cr = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 32, 33))))
	if cr&64 == 0 {
		goto h
	}
	be = *I(p.Add(a, base.MemoryEA32(m, u(l1), 44, 48)))
	if be&100663296 == 0 {
		goto h
	}
	ag = be & 67108864
	if ag == 0 {
		bf = c
		goto aa
	}
	cs = *I(p.Add(a, base.MemoryEA32(m, u(l1), 64, 68)))
	ct = i(*H(p.Add(a, base.MemoryEA32(m, u(cs+c<<1), 0, 2))))
	bf = ct
aa:
	ah = *I(p.Add(a, base.MemoryEA32(m, u(l1), 60, 64)))
	cu = i(*B(p.Add(a, u(z))))
	if cu&64 == 0 {
		goto ab
	}
	bg = *I(p.Add(a, base.MemoryEA32(m, u(ah+bf*12), 0, 4)))
	bh = i(*B(p.Add(a, base.MemoryEA32(m, u(bg), 20, 21))))
	if u(bh) <= u(bd) {
		goto i
	}
	if 253 < u((bh+-1)&255) {
		goto i
	}
	if ag == 0 {
		bi = c
		goto ac
	}
	cv = *I(p.Add(a, base.MemoryEA32(m, u(l1), 64, 68)))
	cw = i(*H(p.Add(a, base.MemoryEA32(m, u(cv+c<<1), 0, 2))))
	bi = cw
ac:
	bj = G & 2147483647
	cx = *I(p.Add(a, base.MemoryEA32(m, u(ah+bi*12), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA32(m, u(cx), 0, 4)))
	if bk != 0 {
		goto ad
	}
	f = bj | 536870912
	o = e
b:
	ai = c + 1
	if f&128 != 0 {
		goto ae
	}
	aj = f
af:
	*I(p.Add(a, base.MemoryEA32(m, u(b+8+ai<<2), 0, 4))) = aj
	if ai != bb {
		G = aj
		c = ai
		e = o
		goto Z
	}
ag:
	return b
z:
	aM = *I(p.Add(a, base.MemoryEA32(m, u(l1), 32, 36)))
	if aM&4096 != 0 {
		aP = 1
		goto ah
	}
	if aM&64 == 0 {
		goto ai
	}
	ce = *I(p.Add(a, base.MemoryEA32(m, u(l1), 36, 40)))
	aO = i(u(ce) >> 13)
aj:
	aP = aO & 1023
ah:
	aQ = aP
	goto B
y:
	Fn53973(m, l0, 0, l1, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto d
	}
	return b
A:
	*J(p.Add(a, base.MemoryEA32(m, u(b), 8, 16))) = 36507222021
	return b
ai:
	cf = *I(p.Add(a, base.MemoryEA32(m, u(l1), 40, 44)))
	cg = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 47, 48))))
	if cg&4 != 0 {
		goto ak
	}
	aN = 10
al:
	aO = i(u(cf) >> (uint(aN) % 32))
	goto aj
ak:
	aN = 20
	goto al
C:
	if A&67108864 != 0 {
		ch = i(*H(p.Add(a, base.MemoryEA32(m, u(l1), 76, 78))))
		P = ch
		goto f
	}
	P = A & 1023
	goto f
E:
	ci = *I(p.Add(a, base.MemoryEA32(m, u(l1), 60, 64)))
	T = ci + R
	aT = *I(p.Add(a, base.MemoryEA32(m, u(T+-8), 0, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA32(m, u(aT), 5, 6))))
	if cj&1 != 0 {
		W = x
		X = y
		goto j
	}
	if y&255 == 0 {
		goto am
	}
	C = x
	V = y
an:
	aU = V << 1
	ck = i(*B(p.Add(a, base.MemoryEA32(m, u(C), 0, 1))))
	if V&ck == 0 {
		W = C
		X = aU
		goto j
	}
	a4 = s
	Z = t
	a5 = C
	a6 = aU
	a7 = s | -2147483648
	goto H
j:
	cl = i(*H(p.Add(a, base.MemoryEA32(m, u(T), 0, 2))))
	cm = i(*B(p.Add(a, base.MemoryEA32(m, u(T+2), 0, 1))))
	aV = i(u(cl|cm<<16)>>12) & 1023
	if aV != 0 {
		goto ao
	}
	D = t + -1
	w = i(*B(p.Add(a, base.MemoryEA32(m, u(t), 0, 1))))
	aW = *I(p.Add(a, base.MemoryEA32(m, u(aT), 8, 12)))
	if aW&16711680 != 0 {
		goto k
	}
	aX = aW & 255
	switch aX + -14 {
	case 0, 2:
		goto k
	case 1:
		E = D
		F = w
		goto e
	default:
	}
	if aX != 5 {
		E = D
		F = w
		goto e
	}
k:
	if -1 < base.I32_extend8_s(w) {
		E = D
		F = w
		goto e
	}
	if w&64 != 0 {
		goto T
	}
	cn = i(*B(p.Add(a, base.MemoryEA32(m, u(D), 0, 1))))
	E = t + -2
	F = w<<8&16128 | cn
e:
	Y = F + s
	a1 = E
	a2 = W
	a3 = X
	goto G
am:
	C = x + -1
	V = 1
	goto an
ao:
	aY = s + aV
	aZ = W
	a0 = X
	goto F
U:
	cp = i(*B(p.Add(a, base.MemoryEA32(m, u(l0+-7), 0, 1))))
	aa = 7
	ab = cp
	goto V
W:
	ak = a9&1792 | ae + aa
	*I(p.Add(a, base.MemoryEA32(m, u(b), 8, 12))) = ak
	bs = 1
	if u(bs) < u(n) {
		goto ap
	}
	bt = bs
aq:
	bu = b + 8
	bv = 0
	bw = ab & 255
	K = ak
	d = bv
	al = ak
	g = bv
ar:
	cJ = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 32, 33))))
	if cJ&64 == 0 {
		goto l
	}
	bx = *I(p.Add(a, base.MemoryEA32(m, u(l1), 44, 48)))
	if bx&100663296 == 0 {
		goto l
	}
	am = bx & 67108864
	if am == 0 {
		by = d
		goto as
	}
	cK = *I(p.Add(a, base.MemoryEA32(m, u(l1), 64, 68)))
	cL = i(*H(p.Add(a, base.MemoryEA32(m, u(cK+d<<1), 0, 2))))
	by = cL
as:
	an = *I(p.Add(a, base.MemoryEA32(m, u(l1), 60, 64)))
	cM = i(*B(p.Add(a, u(z))))
	if cM&64 == 0 {
		goto at
	}
	bz = *I(p.Add(a, base.MemoryEA32(m, u(an+by*12), 0, 4)))
	bA = i(*B(p.Add(a, base.MemoryEA32(m, u(bz), 20, 21))))
	if u(bA) <= u(bw) {
		goto m
	}
	if 253 < u((bA+-1)&255) {
		goto m
	}
	if am == 0 {
		bB = d
		goto au
	}
	cN = *I(p.Add(a, base.MemoryEA32(m, u(l1), 64, 68)))
	cO = i(*H(p.Add(a, base.MemoryEA32(m, u(cN+d<<1), 0, 2))))
	bB = cO
au:
	bC = K & 1073741823
	cP = *I(p.Add(a, base.MemoryEA32(m, u(an+bB*12), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA32(m, u(cP), 0, 4)))
	if bD != 0 {
		goto av
	}
	h = bC | 536870912
	q = g
c:
	if h&32768 != 0 {
		goto aw
	}
	L = h
ax:
	if L&16384 == 0 {
		ao = L
		bQ = al
		goto ay
	}
	bO = 1073741824
	bP = al | bO
	*I(p.Add(a, base.MemoryEA32(m, u(bu), 0, 4))) = bP
	ao = L&-1073758209 | bO
	bQ = bP
ay:
	ap = d + 1
	*I(p.Add(a, base.MemoryEA32(m, u(bu+ap<<2), 0, 4))) = ao
	if ap != bt {
		K = ao
		d = ap
		al = bQ
		g = q
		goto ar
	}
	goto ag
X:
	bb = n
	goto Y
h:
	cH = i(*B(p.Add(a, u(z))))
	if cH&64 != 0 {
		goto az
	}
	br = -7
aA:
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+(br-c))), 0, 1))))
	f = cI
	o = e
	goto b
ab:
	cA = i(*B(p.Add(a, u(ac))))
	cB = i(*B(p.Add(a, u(ad))))
	if u(c) < u(i(u(cA<<8|cB)>>1)&1023) {
		goto aB
	}
	if ag == 0 {
		bn = c
		goto aC
	}
	cC = *I(p.Add(a, base.MemoryEA32(m, u(l1), 64, 68)))
	cD = i(*H(p.Add(a, base.MemoryEA32(m, u(cC+c<<1), 0, 2))))
	bn = cD
aC:
	bo = G & 2147483647
	cE = *I(p.Add(a, base.MemoryEA32(m, u(ah+bn*12), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA32(m, u(cE), 0, 4)))
	if bp != 0 {
		goto aD
	}
	f = bo | 536870912
	o = e
	goto b
i:
	bm = i(*B(p.Add(a, base.MemoryEA32(m, u(bg), 21, 22))))
	if u(bd) < u(bm) {
		goto n
	}
	if 253 < u((bm+-1)&255) {
		goto n
	}
	f = G&1879048191 | 268435456
	o = e + 1
	goto b
ad:
	cy = *I(p.Add(a, base.MemoryEA32(m, u(bk), 8, 12)))
	if cy == -1 {
		goto aE
	}
	bl = 536870912
aF:
	f = bl | bj
	o = e
	goto b
aE:
	bl = -1610612736
	goto aF
n:
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-8+(e-c))), 0, 1))))
	f = cz
	o = e
	goto b
aB:
	cG = i(*B(p.Add(a, base.MemoryEA32(m, u(l0-c+-7), 0, 1))))
	f = cG
	o = e
	goto b
aD:
	cF = *I(p.Add(a, base.MemoryEA32(m, u(bp), 8, 12)))
	if cF == -1 {
		goto aG
	}
	bq = 536870912
aH:
	f = bq | bo
	o = e
	goto b
aG:
	bq = -1610612736
	goto aH
az:
	br = -8
	goto aA
ae:
	aj = f&2147483519 | -2147483648
	goto af
ap:
	bt = n
	goto aq
l:
	c1 = i(*B(p.Add(a, u(z))))
	if c1&64 != 0 {
		goto aI
	}
	bM = -6
aJ:
	bN = l0 + (bM - d<<1)
	c2 = i(*B(p.Add(a, base.MemoryEA32(m, u(bN+-2), 0, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA32(m, u(bN+-1), 0, 1))))
	h = c2<<8 | c3
	q = g
	goto c
at:
	cT = i(*B(p.Add(a, u(ac))))
	cU = i(*B(p.Add(a, u(ad))))
	if u(d) < u(i(u(cT<<8|cU)>>1)&1023) {
		goto aK
	}
	if am == 0 {
		bH = d
		goto aL
	}
	cV = *I(p.Add(a, base.MemoryEA32(m, u(l1), 64, 68)))
	cW = i(*H(p.Add(a, base.MemoryEA32(m, u(cV+d<<1), 0, 2))))
	bH = cW
aL:
	bI = K & 1073741823
	cX = *I(p.Add(a, base.MemoryEA32(m, u(an+bH*12), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA32(m, u(cX), 0, 4)))
	if bJ != 0 {
		goto aM
	}
	h = bI | 536870912
	q = g
	goto c
m:
	bF = i(*B(p.Add(a, base.MemoryEA32(m, u(bz), 21, 22))))
	if u(bw) < u(bF) {
		goto o
	}
	if 253 < u((bF+-1)&255) {
		goto o
	}
	h = K&805306367 | 268435456
	q = g + 1
	goto c
av:
	cQ = *I(p.Add(a, base.MemoryEA32(m, u(bD), 8, 12)))
	if cQ == -1 {
		goto aN
	}
	bE = 536870912
aO:
	h = bE | bC
	q = g
	goto c
aN:
	bE = -1610612736
	goto aO
o:
	bG = l0 + (g-d)<<1
	cR = i(*B(p.Add(a, base.MemoryEA32(m, u(bG+-9), 0, 1))))
	cS = i(*B(p.Add(a, base.MemoryEA32(m, u(bG+-8), 0, 1))))
	h = cR<<8 | cS
	q = g
	goto c
aK:
	bL = l0 - d<<1
	cZ = i(*B(p.Add(a, base.MemoryEA32(m, u(bL+-8), 0, 1))))
	c0 = i(*B(p.Add(a, base.MemoryEA32(m, u(bL+-7), 0, 1))))
	h = cZ<<8 | c0
	q = g
	goto c
aM:
	cY = *I(p.Add(a, base.MemoryEA32(m, u(bJ), 8, 12)))
	if cY == -1 {
		goto aP
	}
	bK = 536870912
aQ:
	h = bK | bI
	q = g
	goto c
aP:
	bK = -1610612736
	goto aQ
aI:
	bM = -7
	goto aJ
aw:
	L = h&2147450879 | -2147483648
	goto ax
}
func Fn61024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var aV, c, aW, aj, ak, al, aX, aY, aZ, O, am, k, l, a0, a1, a2 i
	var o, q, d, P, a3, a4, an, a5, Q, a6, a7, a8, a9, ba, bb, ao i
	var r, e, bc, bd, ap, be, bf, bg, bh, bi, bj, bk, bl, aq, R, T i
	var bm, ar, bn, as, E, bo, bp, x, F, bq, at, br, y, U, bs, bt i
	var bu, bv, bw, bx, by, au, bz, V, G, bA, bB, bC, bD, av, W, bE i
	var z, bF, aw, ax, bG, bH, X, bI, bJ, bK, bL, bM, Y, bN, ay, bO i
	var bP, bQ, az, Z, bR, bS, aA, bT, bU, bV, aB, bW, bX, bY, bZ, aC i
	var s, n, b0, f, b1, b2, aD, b3, b4, b5, b6, b7, b8, aE, J, b9 i
	var ca, aF, K, cb, aG, aa, cc, A, cd, aH, ab, aI, ac, ce, cf, L i
	var N, cg, aJ, ch, C, ad, ci, cj, ck, cl, cm, cn, ae, aK, co, cp i
	var cq, af, aL, cr, D, cs, aM, aN, ct, cu, ag, cv, cw, cx, cy, cz i
	var ah, cA, aO, cB, aP, ai, cC, cD, aQ, cE, cF, cG, aR, cH, aS, cI i
	var cJ, cK, g i
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 j
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aT, t, dd, de j
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du j
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, aU, w j
	_, _ = bw, cb
	aV = m.G0
	c = aV - 2304
	m.G0 = c
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))) = b(aW)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l5
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	ak = 8
	al = 32512
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 1, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	O = aY<<(uint(ak)%32)&al | aZ
	am = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 300, 4)))
	if -1 < aj {
		goto m
	}
	l = k
n:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 412, 4)))
	a1 = *I(p.Add(a, v(u(l0))+304))
	if a0+a1*68 != l1 {
		goto o
	}
	a2 = 1
	*B(p.Add(a, v(u(l0))+563)) = b(a2)
o:
	o = aj<<(uint(ak)%32)&al | aX
	q = l + 2
	d = *I(p.Add(a, v(u(l0))+164))
	P = l2 + O
	if u(P) <= u(l5) {
		goto p
	}
	a3 = *I(p.Add(a, v(u(l0))+4))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	if a4&1 != 0 {
		goto q
	}
p:
	an = l2 + k + 2
	if l5 != an {
		goto r
	}
q:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if a5&32 == 0 {
		goto s
	}
	Q = Fn61163(m, l0, l1, l2, d, l5, c+2300)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = Q
	if Q != 0 {
		ao = Q
		goto g
	}
t:
	g = -1
b:
	m.G0 = c + 2304
	return g
m:
	l = 0
	goto n
r:
	s = -1
	n = Fn61164(m, l0, l1, l2, c+1184, l5, c+2300)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if n == 0 {
		g = s
		goto b
	}
	f = n - k
	switch k + -1 {
	case 0:
		goto u
	case 1:
		goto v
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
	default:
		aU = -1
	}
B:
	w = aU
c:
	b1 = Fn61133(m, l0, l1, w, 3, d, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		g = s
		goto b
	}
	aD = l4 + 2
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	b4 = i(*B(p.Add(a, u(d))))
	if k == 0 {
		goto C
	}
	b5 = *I(p.Add(a, v(u(c))+60))
	base.MemoryCopy(m, b5-k, aD, k)
C:
	*I(p.Add(a, v(u(c))+60)) = n
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	b7 = m.T0[b6].(func(*base.Module, i, i, i, i) i)(m, l1, k, c+60, c+1184)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		g = s
		goto b
	}
	aE = b4<<8&32512 | b3
	J = d + aE
	b9 = Fn61164(m, l0, l1, d, c+64, J, c+2300)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		g = s
		goto b
	}
	aF = -2 - l
	K = l4 + q
	cb = base.B2i32(o == q)
	if o == q {
		goto D
	}
	aG = K
E:
	if o == q {
		goto F
	}
	aa = c + 64
G:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	A = m.T0[cc].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, l, aG, aa, aa, c+1184, c+4)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if A < 0 {
		goto H
	}
	aH = o - q
	if aH == 0 {
		goto I
	}
	base.MemoryCopy(m, J+A, K, aH)
I:
	ac = o + aF
h:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	m.T0[ce].(func(*base.Module, i, i, i))(m, l1, J, c+4)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	L = A + aE + ac
	*B(p.Add(a, v(u(d))+1)) = b(L)
	if l != 0 {
		goto J
	}
	N = 0
K:
	cg = i(u(L+N) >> 8)
	*B(p.Add(a, u(d))) = b(cg)
	aJ = Fn61022(m, l1, k, n, c+1184, P, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aJ == 0 {
		g = s
		goto b
	}
	C = O - aJ
	*B(p.Add(a, v(u(l2))+1)) = b(C)
	if k != 0 {
		goto L
	}
	ad = 0
M:
	ci = i(u(C+ad) >> 8)
	*B(p.Add(a, u(l2))) = b(ci)
	cj = i(*H(p.Add(a, v(u(l1))+10)))
	if u(cj) < u(L) {
		goto N
	}
	ck = Fn61135(m, l0, l1, l3, 3)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		aS = C
		goto i
	}
	g = s
	goto b
g:
	r = -1
	e = ao - k
	switch k + r {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	default:
		aT = -1
	}
V:
	t = aT
d:
	bc = Fn61133(m, l0, l1, t, 3, d, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		g = r
		goto b
	}
	ap = d + 2
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bf = i(*B(p.Add(a, u(d))))
	if k == 0 {
		goto W
	}
	bg = *I(p.Add(a, v(u(c))+60))
	base.MemoryCopy(m, bg-k, ap, k)
W:
	bh = *I(p.Add(a, v(u(c))+60))
	bi = Fn61164(m, l0, l1, l2, c+1184, bh, c+2300)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		g = r
		goto b
	}
	bk = Fn61164(m, l0, l1, l4, c+64, l4+o, c+2300)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		g = r
		goto b
	}
	aq = d + o
	R = d + q
	if o == q {
		goto X
	}
	T = c + 64
Y:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ar = m.T0[bm].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, l, R, T, T, c+1184, c+4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	as = bf<<8&32512 | be
	E = as - q
	if E == 0 {
		goto Z
	}
	base.MemoryCopy(m, ar+aq, d+as-E, E)
Z:
	if o == 0 {
		goto aa
	}
	base.MemoryCopy(m, d, l4, o)
aa:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	m.T0[bo].(func(*base.Module, i, i, i))(m, l1, aq, c+4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = E + o + ar
	if l != 0 {
		goto ab
	}
	F = 0
ac:
	bq = i(u(x+F) >> 8)
	*B(p.Add(a, u(d))) = b(bq)
	*B(p.Add(a, v(u(d))+1)) = b(x)
	at = Fn61022(m, l1, k, l5, c+1184, P, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if at == 0 {
		g = r
		goto b
	}
	y = O - at
	*B(p.Add(a, v(u(l2))+1)) = b(y)
	if k != 0 {
		goto ad
	}
	U = 0
ae:
	bs = i(u(y+U) >> 8)
	*B(p.Add(a, u(l2))) = b(bs)
	bt = i(*H(p.Add(a, v(u(l1))+10)))
	if u(bt) < u(x) {
		goto af
	}
	if x == 0 {
		goto ag
	}
	base.MemoryCopy(m, l4, d, x)
ag:
	bu = Fn61135(m, l0, l1, t, 3)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		aB = y
		goto j
	}
	g = r
	goto b
s:
	a7 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(a7)
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i, i, i) i)(m, l1, k, c+60, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto t
	}
	bb = *I(p.Add(a, v(u(c))+60))
	ao = bb
	goto g
a:
	return 0
O:
	dc = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	aT = dc << 10
	goto V
P:
	da = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	db = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	t = da<<18 | db<<10
	goto d
Q:
	c7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	c8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	c9 = j(*B(p.Add(a, u(e))))
	t = c7<<18 | c8<<10 | c9<<26
	goto d
R:
	c3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	c4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	c5 = j(*B(p.Add(a, v(u(e))+1)))
	c6 = j(*B(p.Add(a, u(e))))
	t = c3<<18 | c4<<10 | c5<<26 | c6<<34
	goto d
S:
	cY = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	cZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	c0 = j(*B(p.Add(a, v(u(e))+2)))
	c1 = j(*B(p.Add(a, v(u(e))+1)))
	c2 = j(*B(p.Add(a, u(e))))
	t = cY<<18 | cZ<<10 | c0<<26 | c1<<34 | c2<<42
	goto d
T:
	cS = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	cT = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	cU = j(*B(p.Add(a, v(u(e))+3)))
	cV = j(*B(p.Add(a, v(u(e))+2)))
	cW = j(*B(p.Add(a, v(u(e))+1)))
	cX = j(*B(p.Add(a, u(e))))
	t = cS<<18 | cT<<10 | cU<<26 | cV<<34 | cW<<42 | cX<<50
	goto d
U:
	cL = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	cM = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	cN = j(*B(p.Add(a, v(u(e))+4)))
	cO = j(*B(p.Add(a, v(u(e))+3)))
	cP = j(*B(p.Add(a, v(u(e))+2)))
	cQ = j(*B(p.Add(a, v(u(e))+1)))
	cR = j(*B(p.Add(a, u(e))))
	t = cL<<18 | cM<<10 | cN<<26 | cO<<34 | cP<<42 | cQ<<50 | cR<<58
	goto d
X:
	T = 0
	goto Y
ab:
	F = 32768
	goto ac
ad:
	U = 32768
	goto ae
j:
	bW = Fn61134(m, l0, l1, l3, 3, l4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		g = r
		goto b
	}
	bY = i(*B(p.Add(a, v(u(l0))+562)))
	if bY != 0 {
		aC = 20
		goto ah
	}
	bZ = i(*H(p.Add(a, v(u(l1))+12)))
	aC = bZ
ah:
	g = base.B2i32(u(aB) <= u(aC))
	goto b
af:
	bw = base.B2i32(l5 == l2+k+2)
	if l5 == l2+k+2 {
		goto ai
	}
	bx = Fn61164(m, l0, l1, l2, c+1184, l5, c+2300)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		g = r
		goto b
	}
ai:
	au = Fn61197(m, l, l1, d, c+64, c+2296, c+52)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if au == 0 {
		g = r
		goto b
	}
	V = l2 + y
	G = au - d
	if G == 0 {
		goto aj
	}
	base.MemoryCopy(m, l4, d, G)
aj:
	*B(p.Add(a, v(u(l4))+1)) = b(G)
	bA = i(u(G+F) >> 8)
	*B(p.Add(a, u(l4))) = b(bA)
	bB = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, v(u(c))+56)) = bB
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2296, 4)))
	Fn61157(m, l0, c+64+bC, t)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if l5 == V {
		goto ak
	}
	av = l5
al:
	if l5 == l2+k+2 {
		goto am
	}
	W = c + 1184
an:
	bE = *I(p.Add(a, v(u(l1))+52))
	z = m.T0[bE].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, k, av, W, W, c+64, c+4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if z < 0 {
		goto ao
	}
	aw = V - l5
	if aw == 0 {
		goto e
	}
	base.MemoryCopy(m, l5+z, l5, aw)
e:
	bG = *I(p.Add(a, v(u(l1))+56))
	m.T0[bG].(func(*base.Module, i, i, i))(m, l1, l5, c+4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	X = z + y
	*B(p.Add(a, v(u(l2))+1)) = b(X)
	bI = i(u(X+U) >> 8)
	*B(p.Add(a, u(l2))) = b(bI)
	if l == 0 {
		goto k
	}
	if l == 0 {
		goto k
	}
	bJ = *I(p.Add(a, v(u(c))+56))
	base.MemoryCopy(m, ap, bJ-l, l)
k:
	bK = *I(p.Add(a, v(u(l1))+48))
	bL = m.T0[bK].(func(*base.Module, i, i, i, i) i)(m, l1, l, c+56, c+64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		g = r
		goto b
	}
	Y = 0
	bN = *I(p.Add(a, v(u(l1))+52))
	ay = m.T0[bN].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, l, Y, Y, Y, c+64, c+4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = i(*B(p.Add(a, u(d))))
	bQ = i(*B(p.Add(a, v(u(d))+1)))
	az = *I(p.Add(a, v(u(c))+56))
	Z = d + bP<<8&32512 + bQ - az
	if Z == 0 {
		goto ap
	}
	base.MemoryCopy(m, R+ay, az, Z)
ap:
	bR = *I(p.Add(a, v(u(l1))+56))
	m.T0[bR].(func(*base.Module, i, i, i))(m, l1, R, c+4)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aA = ay + q + Z
	bT = i(u(aA+F) >> 8)
	*B(p.Add(a, u(d))) = b(bT)
	*B(p.Add(a, v(u(d))+1)) = b(aA)
	bU = Fn61134(m, l0, l1, t, 3, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		g = r
		goto b
	}
	aB = X
	goto j
ao:
	ax = V - l5 + z
	if ax == 0 {
		goto e
	}
	base.MemoryCopy(m, l5, l5-z, ax)
	goto e
ak:
	av = 0
	goto al
am:
	W = 0
	goto an
u:
	dE = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	aU = dE << 10
	goto B
v:
	dC = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	dD = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	w = dC<<18 | dD<<10
	goto c
w:
	dz = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	dA = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	dB = j(*B(p.Add(a, u(f))))
	w = dz<<18 | dA<<10 | dB<<26
	goto c
x:
	dv = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	dw = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	dx = j(*B(p.Add(a, v(u(f))+1)))
	dy = j(*B(p.Add(a, u(f))))
	w = dv<<18 | dw<<10 | dx<<26 | dy<<34
	goto c
y:
	dq = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	dr = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	ds = j(*B(p.Add(a, v(u(f))+2)))
	dt = j(*B(p.Add(a, v(u(f))+1)))
	du = j(*B(p.Add(a, u(f))))
	w = dq<<18 | dr<<10 | ds<<26 | dt<<34 | du<<42
	goto c
z:
	dk = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	dl = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))))
	dm = j(*B(p.Add(a, v(u(f))+3)))
	dn = j(*B(p.Add(a, v(u(f))+2)))
	do = j(*B(p.Add(a, v(u(f))+1)))
	dp = j(*B(p.Add(a, u(f))))
	w = dk<<18 | dl<<10 | dm<<26 | dn<<34 | do<<42 | dp<<50
	goto c
A:
	dd = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))))
	de = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))))
	df = j(*B(p.Add(a, v(u(f))+4)))
	dg = j(*B(p.Add(a, v(u(f))+3)))
	dh = j(*B(p.Add(a, v(u(f))+2)))
	di = j(*B(p.Add(a, v(u(f))+1)))
	dj = j(*B(p.Add(a, u(f))))
	w = dd<<18 | de<<10 | df<<26 | dg<<34 | dh<<42 | di<<50 | dj<<58
	goto c
H:
	ab = o + aF
	aI = A + ab
	if aI == 0 {
		ac = ab
		goto h
	}
	base.MemoryCopy(m, J, l4+(q-A), aI)
	ac = ab
	goto h
D:
	aG = 0
	goto E
F:
	aa = 0
	goto G
J:
	N = 32768
	goto K
L:
	ad = 32768
	goto M
i:
	cI = Fn61134(m, l0, l1, w, 3, d)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		g = s
		goto b
	}
	cK = i(*H(p.Add(a, v(u(l1))+10)))
	g = base.B2i32(u(aS) <= u(i(u(cK)>>1)))
	goto b
N:
	if n != an {
		goto aq
	}
	ae = 0
ar:
	aK = Fn61197(m, l, l1, d, c+64, c+2296, c+56)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aK == 0 {
		g = s
		goto b
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2296, 4)))
	Fn61157(m, l0, c+64+cp, l3)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	af = l2 + C
	if n == af {
		goto as
	}
	aL = n
at:
	cr = *I(p.Add(a, v(u(l1))+52))
	D = m.T0[cr].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, k, aL, ae, ae, c+64, c+4)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if D < 1 {
		goto au
	}
	aM = af - n
	if aM == 0 {
		goto f
	}
	base.MemoryCopy(m, n+D, n, aM)
f:
	ct = *I(p.Add(a, v(u(l1))+56))
	m.T0[ct].(func(*base.Module, i, i, i))(m, l1, n, c+4)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ag = D + C
	*B(p.Add(a, v(u(l2))+1)) = b(ag)
	cv = i(u(ag+ad) >> 8)
	*B(p.Add(a, u(l2))) = b(cv)
	if l == 0 {
		goto l
	}
	if l == 0 {
		goto l
	}
	cw = *I(p.Add(a, v(u(c))+56))
	base.MemoryCopy(m, aD, cw-l, l)
l:
	cx = *I(p.Add(a, v(u(l1))+48))
	cy = m.T0[cx].(func(*base.Module, i, i, i, i) i)(m, l1, l, c+56, c+64)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		g = s
		goto b
	}
	ah = 0
	cA = *I(p.Add(a, v(u(l1))+52))
	aO = m.T0[cA].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, l, ah, ah, ah, c+64, c+4)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(c))+56))
	ai = d + L - aP
	if ai == 0 {
		goto av
	}
	base.MemoryCopy(m, K+aO, aP, ai)
av:
	cC = *I(p.Add(a, v(u(l1))+56))
	m.T0[cC].(func(*base.Module, i, i, i))(m, l1, K, c+4)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aQ = aO + q + ai
	cE = i(u(aQ+N) >> 8)
	*B(p.Add(a, u(l4))) = b(cE)
	*B(p.Add(a, v(u(l4))+1)) = b(aQ)
	cF = Fn61134(m, l0, l1, l3, 3, l4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		g = s
		goto b
	}
	aR = aK - d
	*B(p.Add(a, v(u(d))+1)) = b(aR)
	cH = i(u(aR+N) >> 8)
	*B(p.Add(a, u(d))) = b(cH)
	aS = ag
	goto i
aq:
	cm = Fn61164(m, l0, l1, l2, c+1184, n, c+2300)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		g = s
		goto b
	}
	ae = c + 1184
	goto ar
au:
	aN = af - n + D
	if aN == 0 {
		goto f
	}
	base.MemoryCopy(m, n, n-D, aN)
	goto f
as:
	aL = 0
	goto at
}
