package p101

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p100"
	"sync/atomic"
	p "unsafe"
)

func Fn2081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, bt, b, C, aA, bu, Q, bv, bw, bx, D, aB, E, aC, by, bz i
	var bA, aD, R, bB, bC, aE, bD, q, bE, bF, bG, aF, bH, bI, bJ, aG i
	var d, bK, bL, bM, T, bN, bO, bP, bQ, bR, bS, bT, bU, aH, bV, bW i
	var bX, U, bY, F, bZ, b0, b1, V, b2, b3, G, W, b4, X, b5, aI i
	var aJ, b6, aK, aL, b7, H, Y, b8, Z, b9, aM, aN, ca, aO, cb, cc i
	var aa, cd, ce, cf, cg, ch, ci, ab, cj, ck, cl, cm, cn, co, ac, cp i
	var cq, cr, cs, ct, cu, ad, cv, aP, cw, cx, cy, cz, cA, ae, cB, r i
	var af, s, cC, aQ, aR, aS, J, l, ag, ah, aT, cD, ai, cE, cF, cG i
	var aU, aV, cH, cI, cJ, K, cK, cL, aj, cM, cN, cO, L, cP, aW, cQ i
	var cR, cS, ak, cT, cU, cV, cW, aX, cX, cY, cZ, al, c0, c, aY, N i
	var c1, c2, c3, am, c4, c5, c6, c7, c8, t, c9, da, db, dc, an, dd i
	var aZ, e, de, df, dg, dh, di, dj, dk, a0, dl, dm, dn, do, dp, dq i
	var dr, ds, w, ao, x, dt, a1, a2, a3, O, n, ap, aq, a4, du, ar i
	var dv, dw, dx, a5, a6, dy, dz, dA, as, dB, dC, a7, dD, a8, a9, dE i
	var dF, dG, dH, ba, dI, dJ, dK, dL, dM, bb, dN, dO, dP, dQ, bc, j i
	var dR, at, dS, dT, au, dU, dV, bd, dW, y, dX, be, dY, dZ, z, d0 i
	var d1, d2, bf, d3, d4, d5, bg, d6, A, av, d7, d8, d9, bh, ea, bi i
	var eb, ec, ed, ee, bj, ef, eg, eh, ei, bk, ej, ek, aw, f, g, h i
	var el, bl, bm, em, bn, en, bo, eo, ax, bp, bq, br, ay, az, ep, eq i
	var bs, er, es, P i
	_, _ = cD, du
	o = 0
	bt = m.G0
	b = bt - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = o
	*I(p.Add(a, v(u(b))+20)) = o
	*I(p.Add(a, v(u(b))+16)) = o
	*I(p.Add(a, v(u(b))+12)) = o
	*I(p.Add(a, v(u(b))+8)) = o
	*I(p.Add(a, v(u(b))+4)) = -1
	C = Fn3819(m, l0, 240467)
	a = m.M
	if C == 0 {
		goto z
	}
	aA = 0
	*I(p.Add(a, u(b))) = aA
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = aA
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	switch bu + -4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
d:
	P = 0
g:
	m.G0 = b + 32
	return P
k:
	Fn2032(m, q)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto d
l:
	Fn2033(m, bm)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if bn == 0 {
		goto C
	}
	*I(p.Add(a, v(u(d))+36)) = bn + -1
D:
	Fn1420(m, d)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	P = bl
	goto g
b:
	Fn2032(m, g)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bl = 0
	bm = h
	goto l
c:
	g = f
	h = 0
	goto b
h:
	Fn2032(m, av)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if A != 0 {
		goto E
	}
	Fn2571(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn2573(m, 531602, 1735, 133620)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bh = 0
	Fn2574(m, 16, 174, bh, bh)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	g = c
	h = e
	goto b
n:
	A = y
	av = j
	goto h
F:
	Fn2571(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn2573(m, 531602, 1581, 133620)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bg = 0
	Fn2574(m, 16, 145, bg, bg)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto k
z:
	d = Fn1416(m, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if d != 0 {
		goto G
	}
	Fn2571(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn2573(m, 531602, 1595, 133620)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 16, 524291, T, T)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	P = T
	goto g
o:
	if D == 0 {
		goto p
	}
	aB = Fn2706(m, D)
	a = m.M
	if aB != 0 {
		aD = aB
		goto H
	}
	E = -664
I:
	aC = E + 8
	if aC == 0 {
		goto p
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(k[0]))), 0, 4)))
	bz = Fn3764(m, by, D)
	a = m.M
	if bz != 0 {
		E = aC
		goto I
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(k[1]))), 0, 4)))
	aD = bA
H:
	R = aD
J:
	if R != 0 {
		goto K
	}
	Fn2571(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn2573(m, 531602, 1502, 404096)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aE = 0
	Fn2574(m, 16, 141, aE, aE)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
B:
	bv = Fn3864(m, C, b+28)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto d
	}
	bx = *I(p.Add(a, v(u(b))+28))
	D = bx
	goto o
A:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(b))+28)) = Q
	if Q != 0 {
		D = Q
		goto o
	}
	goto d
a:
	return 0
K:
	q = Fn1921(m, l1, l2, R)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	bF = Fn2080(m, q, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto k
	}
	aF = Fn3819(m, l0, 87509)
	a = m.M
	if aF != 0 {
		goto L
	}
	aG = 0
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4))) = aG
	P = q
	goto g
p:
	R = 0
	goto J
L:
	bH = Fn3822(m, aF, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto F
	}
	bJ = *I(p.Add(a, u(b)))
	aG = base.B2i32(0 < bJ)
	goto M
G:
	Fn1421(m, d)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn1423(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = bP
	bR = Fn1423(m, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = bR
	bT = Fn1423(m, d)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = bT
	aH = Fn1423(m, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = aH
	if aH != 0 {
		goto N
	}
	Fn2571(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn2573(m, 531602, 1605, 133620)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 16, 524291, U, U)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = U
	goto c
N:
	F = Fn3819(m, l0, 390052)
	a = m.M
	if F == 0 {
		goto O
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if bZ == 4 {
		goto P
	}
O:
	Fn2571(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn2573(m, 531602, 1611, 133620)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 16, 103, V, V)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	f = V
	goto c
P:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	G = b3
	W = 449148
Q:
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	X = Fn3556(m, b4)
	a = m.M
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	aI = Fn3556(m, b5)
	a = m.M
	if X != aI {
		aK = aI
		goto R
	}
	aJ = 1
	b6 = i(*B(p.Add(a, u(G))))
	if b6 != 0 {
		G = G + aJ
		W = W + aJ
		goto Q
	}
	aK = X
R:
	aL = X - aK
	if aL == 0 {
		goto q
	}
	b7 = *I(p.Add(a, v(u(F))+8))
	H = b7
	Y = 449123
S:
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	Z = Fn3556(m, b8)
	a = m.M
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aM = Fn3556(m, b9)
	a = m.M
	if Z != aM {
		aO = aM
		goto T
	}
	aN = 1
	ca = i(*B(p.Add(a, u(H))))
	if ca != 0 {
		H = H + aN
		Y = Y + aN
		goto S
	}
	aO = Z
T:
	if Z-aO == 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn2573(m, 531602, 1622, 133620)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 16, 131, aa, aa)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	f = aa
	goto c
q:
	ce = Fn3819(m, l0, 544487)
	a = m.M
	cf = Fn3853(m, ce, b+20)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto U
	}
	Fn2571(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn2573(m, 531602, 1628, 133620)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ab = 0
	Fn2574(m, 16, 168, ab, ab)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	f = ab
	goto c
U:
	ck = Fn3819(m, l0, 535591)
	a = m.M
	cl = Fn3853(m, ck, b+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto V
	}
	Fn2571(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn2573(m, 531602, 1633, 133620)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ac = 0
	Fn2574(m, 16, 169, ac, ac)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	f = ac
	goto c
V:
	cq = Fn3819(m, l0, 253066)
	a = m.M
	cr = Fn3853(m, cq, b+24)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto W
	}
	Fn2571(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn2573(m, 531602, 1640, 133620)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ad = 0
	Fn2574(m, 16, 172, ad, ad)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	f = ad
	goto c
W:
	aP = *I(p.Add(a, v(u(b))+24))
	if aL != 0 {
		goto X
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	if cw != 0 {
		goto Y
	}
	cx = *I(p.Add(a, v(u(b))+24))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4, 4)))
	if base.B2i32(cy == 0) == 0 {
		goto Z
	}
Y:
	Fn2571(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn2573(m, 531602, 1646, 133620)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ae = 0
	Fn2574(m, 16, 172, ae, ae)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	f = ae
	goto c
r:
	N = Fn3819(m, l0, 484675)
	a = m.M
	if N == 0 {
		goto s
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if c1 == 5 {
		goto aa
	}
	Fn2571(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn2573(m, 531602, 1683, 133620)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	am = 0
	Fn2574(m, 16, 175, am, am)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	g = c
	h = am
	goto b
t:
	Fn2571(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn2573(m, 531602, 1675, 133620)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	al = 0
	Fn2574(m, 16, 524304, al, al)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	f = al
	goto c
ab:
	cU = *I(p.Add(a, v(u(b))+24))
	cV = *I(p.Add(a, v(u(b))+20))
	cW = *I(p.Add(a, v(u(b))+16))
	aX = Fn1983(m, cU, cV, cW, d)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if aX != 0 {
		c = aX
		aY = K
		goto r
	}
	goto t
X:
	cN = *I(p.Add(a, v(u(b))+20))
	cO = *I(p.Add(a, v(u(b))+16))
	L = Fn1984(m, aP, cN, cO, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if L == 0 {
		goto t
	}
	aW = Fn2058(m, L)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if aW < 662 {
		c = L
		aY = aW
		goto r
	}
	Fn2571(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn2573(m, 531602, 1667, 133620)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ak = 0
	Fn2574(m, 16, 143, ak, ak)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	g = L
	h = ak
	goto b
Z:
	r = *I(p.Add(a, v(u(b))+24))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = af + -1
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if cC&4 == 0 {
		goto ac
	}
	aQ = *I(p.Add(a, v(u(r))+8))
	aR = 0
	if aR < aQ {
		goto ad
	}
	aS = aR
ae:
	J = 0
	l = J
	ag = J
	ah = J
	aT = J
af:
	if aS == l {
		goto ag
	}
	cD = base.B2i32(s == l)
	if s == l {
		goto ah
	}
	ai = aT
ai:
	cE = *I(p.Add(a, u(r)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE+ag)), 0, 4)))
	cG = Fn1357(m, cF)
	a = m.M
	if s == l {
		goto aj
	}
	aU = 0
ak:
	l = l + 1
	ag = ag + 4
	ah = (ai^-1)&32 + ah + aU
	aT = ai
	goto af
i:
	if K < 662 {
		goto ab
	}
	Fn2571(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn2573(m, 531602, 1651, 133620)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aj = 0
	Fn2574(m, 16, 143, aj, aj)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	f = aj
	goto c
ac:
	if af != 0 {
		goto al
	}
	K = 0
	goto i
ad:
	aS = aQ
	goto ae
ag:
	if af != 0 {
		goto am
	}
	aV = 0
an:
	K = aV
	goto i
ah:
	ai = -1
	goto ai
aj:
	aU = cG
	goto ak
am:
	aV = ah
	goto an
al:
	cH = *I(p.Add(a, u(r)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH+s<<2)), 0, 4)))
	cJ = Fn1357(m, cI)
	a = m.M
	K = cJ + s<<5
	goto i
s:
	t = Fn3819(m, l0, 209019)
	a = m.M
	if t == 0 {
		goto u
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if c9 != 5 {
		goto u
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if da != 0 {
		goto ao
	}
u:
	Fn2571(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn2573(m, 531602, 1695, 133620)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	an = 0
	Fn2574(m, 16, 173, an, an)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	g = c
	h = an
	goto b
aa:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	c7 = Fn2053(m, c, c5, c6)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 0 {
		f = c
		goto c
	}
	goto s
ao:
	aZ = *I(p.Add(a, v(u(t))+8))
	e = Fn2036(m, c)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if e == 0 {
		f = c
		goto c
	}
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = df & 254
	dg = *I(p.Add(a, v(u(t))+12))
	dh = Fn2092(m, c, e, aZ, dg, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh != 0 {
		goto ap
	}
	Fn2571(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn2573(m, 531602, 1704, 133620)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a0 = 0
	Fn2574(m, 16, 173, a0, a0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g = c
	h = e
	goto b
ap:
	dm = Fn3819(m, l0, 235213)
	a = m.M
	dn = Fn3853(m, dm, b+12)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		goto f
	}
	dp = *I(p.Add(a, v(u(b))+12))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 12, 4)))
	if dq != 0 {
		goto f
	}
	dr = *I(p.Add(a, v(u(b))+12))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 4, 4)))
	if ds == 0 {
		goto f
	}
	w = *I(p.Add(a, v(u(b))+12))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = ao + -1
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if dt&4 == 0 {
		goto aq
	}
	a1 = *I(p.Add(a, v(u(w))+8))
	a2 = 0
	if a2 < a1 {
		goto ar
	}
	a3 = a2
as:
	O = 0
	n = O
	ap = O
	aq = O
	a4 = O
at:
	if a3 == n {
		goto au
	}
	du = base.B2i32(x == n)
	if x == n {
		goto av
	}
	ar = a4
aw:
	dv = *I(p.Add(a, u(w)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv+ap)), 0, 4)))
	dx = Fn1357(m, dw)
	a = m.M
	if x == n {
		goto ax
	}
	a5 = 0
ay:
	n = n + 1
	ap = ap + 4
	aq = (ar^-1)&32 + aq + a5
	a4 = ar
	goto at
az:
	a8 = Fn3819(m, l0, 208482)
	a = m.M
	if a8 != 0 {
		goto aA
	}
	ba = 0
aB:
	dI = *I(p.Add(a, v(u(b))+12))
	dJ = Fn2039(m, c, e, dI, ba)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != 0 {
		goto aC
	}
	Fn2571(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn2573(m, 531602, 1729, 133620)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bb = 0
	Fn2574(m, 16, 173, bb, bb)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	g = c
	h = e
	goto b
f:
	Fn2571(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn2573(m, 531602, 1713, 133620)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	a7 = 0
	Fn2574(m, 16, 122, a7, a7)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	g = c
	h = e
	goto b
j:
	if as <= aY+1 {
		goto az
	}
	goto f
aq:
	if ao != 0 {
		goto aD
	}
	as = 0
	goto j
ar:
	a3 = a1
	goto as
au:
	if ao != 0 {
		goto aE
	}
	a6 = 0
aF:
	as = a6
	goto j
av:
	ar = -1
	goto aw
ax:
	a5 = dx
	goto ay
aE:
	a6 = aq
	goto aF
aD:
	dy = *I(p.Add(a, u(w)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy+x<<2)), 0, 4)))
	dA = Fn1357(m, dz)
	a = m.M
	as = dA + x<<5
	goto j
v:
	Fn2571(m)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Fn2573(m, 531602, 1722, 133620)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bf = 0
	Fn2574(m, 16, 171, bf, bf)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	g = c
	h = e
	goto b
aA:
	a9 = Fn1423(m, d)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = a9
	if a9 == 0 {
		goto v
	}
	dF = Fn3853(m, a8, b+8)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		goto v
	}
	dH = *I(p.Add(a, v(u(b))+8))
	ba = dH
	goto aB
aC:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	dP = *I(p.Add(a, v(u(c))+8))
	dQ = *I(p.Add(a, v(u(c))+4))
	bc = 0
	j = Fn2038(m, c)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if j == 0 {
		z = bc
		goto e
	}
	at = 0
	dS = Fn2053(m, j, at, at)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 1 {
		z = at
		goto e
	}
	au = 0
	dU = Fn2039(m, j, dQ, dP, au)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		z = au
		goto e
	}
	bd = Fn1925(m, j, d)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bd != 0 {
		goto aG
	}
	A = c
	av = j
	goto h
e:
	Fn2032(m, j)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	A = bc
	av = z
	goto h
aG:
	y = Fn1921(m, l1, l2, bd)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if y == 0 {
		z = au
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4))) = 0
	if dO != 0 {
		goto n
	}
	be = 0
	dY = Fn2053(m, y, be, be)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 1 {
		goto n
	}
	z = y
	goto e
E:
	if A != c {
		goto aH
	}
	bi = Fn3819(m, l0, 353921)
	a = m.M
	if bi == 0 {
		goto w
	}
	eb = Fn1915(m, bi, b+4)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn2573(m, 531602, 1746, 133620)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bj = 0
	Fn2574(m, 16, 102, bj, bj)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g = c
	h = e
	goto b
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 24, 4))) = 1
	bl = aw
	bm = e
	goto l
aH:
	Fn2032(m, c)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	aw = A
	goto x
w:
	eg = *I(p.Add(a, v(u(b))+4))
	if eg != 1 {
		goto aI
	}
	Fn2571(m)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Fn2573(m, 531602, 1750, 133620)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bk = 0
	Fn2574(m, 16, 102, bk, bk)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	g = c
	h = e
	goto b
aI:
	*I(p.Add(a, v(u(c))+20)) = 0
	aw = c
	goto x
m:
	goto D
C:
	en = *I(p.Add(a, v(u(d))+24))
	bo = en + -1
	*I(p.Add(a, v(u(d))+24)) = bo
	eo = *I(p.Add(a, v(u(d))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(eo+bo<<2)), 0, 4)))
	bp = *I(p.Add(a, v(u(d))+32))
	if u(bp) <= u(ax) {
		goto y
	}
	bq = *I(p.Add(a, v(u(d))+12))
	br = ax - bp
	*I(p.Add(a, v(u(d))+12)) = bq + br
	ay = br
	az = (bq + -1) & 15
aJ:
	if ay == 0 {
		goto y
	}
	if az != 0 {
		goto aK
	}
	ep = *I(p.Add(a, v(u(d))+4))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 320, 4)))
	*I(p.Add(a, v(u(d))+4)) = eq
	bs = 15
aL:
	ay = ay + 1
	az = bs
	goto aJ
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 0
	*I(p.Add(a, v(u(d))+32)) = ax
	goto m
aK:
	bs = az + -1
	goto aL
}
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aF, ch, h, ci, S, a7, a8, P, U, ak, cj, d, ck, V, aG, cl i
	var a9, y, cm, cn, ba, co, cp, cq, cr, cs, ct, bb, cu, g, cv, c i
	var cw, aH, cx, o, cy, aI, cz, aJ, cA, cB, cC, W, cD, bc, bd, Q i
	var aK, cE, cF, aL, cG, cH, aM, C, be, cI, R, cJ, D, cK, z, cL i
	var bf, cM, bg, bh, f, al, bi, cN, cO, cP, bj, T, cQ, bk, aN, X i
	var cR, cS, bl, bm, bn, Y, bo, bp, am, cT, cU, cV, cW, bq, cX, cY i
	var cZ, c0, c1, c2, c3, c4, br, c5, c6, Z, bs, aO, an, c7, ao, bt i
	var bu, ap, bv, bw, c8, bx, c9, by, aq, aP, bz, da, db, bA, dc, dd i
	var bB, de, bC, bD, df, dg, dh, bE, aa, bF, aQ, ar, di, as, bG, bH i
	var at, bI, bJ, dj, bK, dk, bL, au, aR, aS, j, n, L, ab, av, l i
	var dl, dm, dn, aT, do, dp, dq, dr, ds, N, dt, du, bM, bN, dv, O i
	var dw, ac, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK i
	var dL, dM, bO, aU, aw, dN, ax, bP, bQ, ay, bR, bS, dO, bT, dP, bU i
	var az, aV, dQ, bV, ad, bW, aW, aA, dR, aB, bX, bY, aC, bZ, b0, dS i
	var b1, dT, b2, aD, aX, dU, aY, dV, dW, ae, dX, dY, b3, dZ, d0, d1 i
	var b4, d2, d3, d4, b5, d5, b6, d6, b7, d7, d8, d9, ea, eb, ec, aZ i
	var a0, a1, a2, a3, b8, b9, A, ca, aE, af, ag, ah, ai, aj, E, F i
	var G, H, J, K, q, r, s, e, t, w, x, ed, ee, ef, cb, eg i
	var cc, eh, a4, cd, ce, cf, a5, a6, ei, ej, cg, ek, el, em, en i
	_ = dM
	aF = 0
	ch = m.G0
	h = ch - 80
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = aF
	*I(p.Add(a, v(u(h))+8)) = aF
	if l2 != 0 {
		S = aF
		goto L
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	S = ci
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if a7 != 0 {
		U = l5
		ak = a7
		goto o
	}
	if 2047 < u(l4) {
		goto M
	}
	a8 = 160
N:
	if l5 != 0 {
		goto O
	}
	P = a8
P:
	if P != 160 {
		goto Q
	}
	U = P
	ak = 1072115
o:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	d = Fn2612(m, l0, ak, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if d != 0 {
		goto R
	}
S:
	V = 0
	af = V
	ag = V
	ah = V
	ai = V
	aj = V
h:
	E = 0
	F = af
	G = ag
	H = ah
	J = ai
	K = aj
d:
	q = E
	r = F
	s = 0
	e = G
	t = H
	w = J
	x = K
b:
	ed = *I(p.Add(a, v(u(l1))+16))
	if q == ed {
		goto T
	}
	Fn3734(m, q, 529155, 804)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
T:
	Fn3734(m, x, 529155, 805)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if e == 0 {
		goto s
	}
	if e == 0 {
		goto t
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if cb == 0 {
		goto U
	}
	*I(p.Add(a, v(u(e))+36)) = cb + -1
s:
	Fn1420(m, e)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn1463(m, w)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	Fn2608(m, r)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	Fn2603(m, t)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	m.G0 = h + 80
	return s
R:
	aG = Fn2821(m, d)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if aG < 1 {
		goto u
	}
	a9 = aG << 3
	if U != 0 {
		goto V
	}
	y = a9
W:
	if u(l4) <= u(y) {
		goto i
	}
	switch l3 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
i:
	*I(p.Add(a, u(l6))) = 131072
u:
	aE = 0
	af = aE
	ag = aE
	ah = d
	ai = aE
	aj = aE
	goto h
Q:
	if P == 256 {
		goto Z
	}
	if P != 224 {
		goto aa
	}
	U = P
	ak = 1055631
	goto o
M:
	a8 = 256
	goto N
O:
	P = l5
	goto P
Z:
	U = P
	ak = 1045053
	goto o
aa:
	*I(p.Add(a, u(l6))) = 32
	goto S
a:
	return 0
f:
	g = Fn2607(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if g == 0 {
		goto u
	}
	c = Fn1416(m, l0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if c != 0 {
		goto ab
	}
	aH = 0
	af = g
	ag = aH
	ah = d
	ai = aH
	aj = aH
	goto h
V:
	y = U
	goto W
X:
	if u(y) < 513 {
		goto ac
	}
	Fn2571(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn2573(m, 529155, 82, 857899)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*I(p.Add(a, u(h))) = y
	Fn2574(m, 10, 114, 1067634, h)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto i
Y:
	if l4 != 1024 {
		goto ad
	}
	if y == 160 {
		goto f
	}
ad:
	if l4 != 2048 {
		goto ae
	}
	if y == 224 {
		goto f
	}
	if y == 256 {
		goto f
	}
ae:
	Fn2571(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn2573(m, 529155, 77, 857899)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ba = 0
	Fn2574(m, 5, 127, ba, ba)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto i
ac:
	if u(l4) < 3072 {
		goto af
	}
	if 255 < u(y) {
		goto f
	}
af:
	if u(l4) < 2048 {
		goto ag
	}
	if 223 < u(y) {
		goto f
	}
ag:
	if u(l4) < 1024 {
		goto ah
	}
	if 159 < u(y) {
		goto f
	}
ah:
	Fn2571(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn2573(m, 529155, 94, 857899)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	bb = 0
	Fn2574(m, 10, 114, bb, bb)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto i
ab:
	Fn1421(m, c)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	o = Fn1423(m, c)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aI = Fn1423(m, c)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aJ = Fn1423(m, c)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn1423(m, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	W = Fn1423(m, c)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if W == 0 {
		bc = 0
		af = g
		ag = c
		ah = d
		ai = bc
		aj = bc
		goto h
	}
	bd = *I(p.Add(a, v(u(l1))+20))
	Q = *I(p.Add(a, v(u(l1))+16))
	if l2 == 0 {
		goto ai
	}
	aK = 0
	cE = *I(p.Add(a, u(l1)))
	cF = *I(p.Add(a, v(u(l1))+4))
	if base.B2i32(cE == aK) == base.B2i32(cF != aK) {
		goto aj
	}
	aM = S & 1
v:
	if bd != 0 {
		goto ak
	}
	C = aG
al:
	be = *I(p.Add(a, u(l1)))
	if be == 0 {
		goto w
	}
	if aM != 0 {
		goto w
	}
	cI = *I(p.Add(a, v(u(l1))+4))
	j = Q
	n = 0
	L = be
	ab = cI
am:
	av = 0
	l = Fn1461(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if l != 0 {
		goto an
	}
	q = j
	r = g
	s = av
	e = c
	t = d
	w = 0
	x = n
	goto b
x:
	E = Q
	F = g
	G = c
	H = d
	J = ca
	K = 0
	goto d
g:
	ca = 0
	goto x
ai:
	aL = S & 1
	if aL == 0 {
		goto y
	}
	if Q == 0 {
		goto ao
	}
	cG = *I(p.Add(a, v(u(l1))+24))
	if -1 < cG {
		goto y
	}
ao:
	*I(p.Add(a, u(l6))) = 512
	goto g
aj:
	*I(p.Add(a, u(l6))) = 2048
	ca = aK
	goto x
y:
	if S&2 == 0 {
		aM = aL
		goto v
	}
	cH = *I(p.Add(a, v(u(l1))+8))
	if cH != 0 {
		aM = aL
		goto v
	}
	*I(p.Add(a, u(l6))) = 1024
	goto g
ak:
	C = bd
	goto al
c:
	E = A
	F = g
	G = c
	H = d
	J = 0
	K = z
	goto d
p:
	if a2 != 0 {
		goto ap
	}
	b8 = 2
aq:
	if a3 != 0 {
		goto ar
	}
	b9 = 1
as:
	q = aZ
	r = g
	s = b9
	e = c
	t = d
	w = a0
	x = a1
	goto b
w:
	R = Fn1423(m, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	D = Fn1423(m, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if D == 0 {
		goto g
	}
	if !(u(y) <= u(C<<3)) {
		*I(p.Add(a, u(l6))) = 262144
		goto g
	}
	z = Fn3730(m, C, 529155, 653)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	if Q != 0 {
		goto at
	}
	if l2 != 0 {
		goto au
	}
	*I(p.Add(a, u(l6))) = 512
av:
	af = g
	ag = c
	ah = d
	ai = 0
	aj = z
	goto h
q:
	bi = l4 + -1
	cN = base.I32_div_u_s(bi, a9)
	cO = Fn1475(m, cB, 9391864, bi)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 0 {
		A = f
		goto c
	}
	bj = 0
	T = i(u(y) >> 3)
	cQ = *I(p.Add(a, v(u(l1))+16))
	bk = bj
	aN = cQ
aw:
	X = Fn2821(m, d)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if c != 0 {
		goto ax
	}
	bl = 0
ay:
	if X < 1 {
		A = f
		goto c
	}
	bm = h + 16
	bn = bm + X
	if u(T) < u(X) {
		goto az
	}
	Y = bm
aA:
	bo = Y + T + -1
	bp = T - X
	am = bk
aB:
	cT = Fn1683(m, l7, 0, am)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		A = f
		goto c
	}
	if f == aN {
		goto aC
	}
	cV = Fn4483(m, bl, f, C, 0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV < 1 {
		A = f
		goto c
	}
aC:
	bq = 0
	cX = Fn2624(m, f, C, h+16, bq, d, bq)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		A = f
		goto c
	}
	if u(T) <= u(X) {
		goto z
	}
	if bp == 0 {
		goto z
	}
	base.MemoryFill(m, bn, i(0), bp)
z:
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	c0 = cZ | 128
	*B(p.Add(a, u(Y))) = b(c0)
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	c2 = c1 | 1
	*B(p.Add(a, u(bo))) = b(c2)
	c3 = Fn1374(m, Y, T, D)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		A = f
		goto c
	}
	br = Fn1690(m, D, c, l7)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if 0 < br {
		goto aD
	}
	if f != aN {
		goto aE
	}
	c6 = *I(p.Add(a, u(l6)))
	*I(p.Add(a, u(l6))) = c6 | 16
	A = f
	goto c
aF:
	f = bf
	al = l4<<2 + -1
	goto q
at:
	bg = l4<<2 + -1
	if l2 != 0 {
		f = Q
		al = bg
		goto q
	}
	bh = *I(p.Add(a, v(u(l1))+24))
	if bg < bh {
		goto aG
	}
	f = Q
	al = bh
	goto q
au:
	bf = Fn3730(m, C, 529155, 664)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if bf != 0 {
		goto aF
	}
	goto av
aG:
	*I(p.Add(a, u(l6))) = 4096
	A = Q
	goto c
aH:
	df = Fn1683(m, l7, 2, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		A = f
		goto c
	}
	if l2 != 0 {
		goto aI
	}
	dh = *I(p.Add(a, v(u(h))+12))
	if dh != al {
		E = f
		F = g
		G = c
		H = d
		J = 0
		K = z
		goto d
	}
	bE = 0
	aa = *I(p.Add(a, u(l1)))
	if R == bE {
		goto aJ
	}
	if aa != 0 {
		goto aK
	}
aJ:
	if R != 0 {
		goto aL
	}
	bF = base.B2i32(aa != 0)
aM:
	aR = bF
A:
	if aR != 0 {
		E = f
		F = g
		G = c
		H = d
		J = bE
		K = z
		goto d
	}
aI:
	aS = 0
	if S&3 == 1 {
		aZ = f
		a0 = aS
		a1 = z
		a2 = aS
		a3 = aS
		goto p
	}
	j = f
	n = z
	L = R
	ab = D
	goto am
aN:
	*I(p.Add(a, u(l6))) = 1
	A = f
	goto c
ax:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	bl = cS
	goto ay
az:
	Y = bn + (bj - T)
	goto aA
aD:
	if l2 != 0 {
		goto B
	}
	Z = *I(p.Add(a, v(u(l1))+4))
	if D == 0 {
		goto aO
	}
	if Z != 0 {
		goto aP
	}
aO:
	if D != 0 {
		goto aQ
	}
	bs = base.B2i32(Z != 0)
aR:
	aP = bs
C:
	if aP == 0 {
		goto B
	}
	*I(p.Add(a, u(l6))) = 16384
	A = f
	goto c
aE:
	if br != 0 {
		A = f
		goto c
	}
	am = am + 1
	goto aB
B:
	bz = 0
	da = Fn1683(m, l7, 2, bz)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		E = f
		F = g
		G = c
		H = d
		J = bz
		K = z
		goto d
	}
	bA = 0
	dc = Fn1683(m, l7, 3, bA)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 0 {
		E = f
		F = g
		G = c
		H = d
		J = bA
		K = z
		goto d
	}
	if C == 0 {
		goto aS
	}
	base.MemoryCopy(m, z, f, C)
aS:
	bB = Fn3430(m, c, d, al, cN, z, C, D, R, l4, l7, h+12, l6)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if 0 < bB {
		goto aH
	}
	bC = 0
	if bB < bC {
		E = f
		F = g
		G = c
		H = d
		J = bC
		K = z
		goto d
	}
	bD = *I(p.Add(a, v(u(l1))+16))
	if f != bD {
		bk = am + 1
		aN = bD
		goto aw
	}
	goto aN
aP:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if aO != 0 {
		goto aT
	}
	an = 1
aU:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	if aO != c7 {
		aq = an
		goto j
	}
	ao = *I(p.Add(a, v(u(D))+4))
	bt = *I(p.Add(a, v(u(Z))+4))
	if bt < ao {
		aq = an
		goto j
	}
	if aO != 0 {
		goto aV
	}
	bu = -1
aW:
	if ao < bt {
		goto D
	}
	ap = ao<<2 + -4
	bv = ao + 1
aX:
	bw = bv + -1
	if 1 <= bw {
		goto aY
	}
	aP = 0
	goto C
aQ:
	bs = -1
	goto aR
aT:
	an = -1
	goto aU
j:
	aP = aq
	goto C
aV:
	bu = 1
	goto aW
D:
	aq = bu
	goto j
aY:
	c8 = *I(p.Add(a, u(D)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(c8+ap)), 0, 4)))
	c9 = *I(p.Add(a, u(Z)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c9+ap)), 0, 4)))
	if u(by) < u(bx) {
		aq = an
		goto j
	}
	if u(by) <= u(bx) {
		ap = ap + -4
		bv = bw
		goto aX
	}
	goto D
aK:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	if aQ != 0 {
		goto aZ
	}
	ar = 1
a0:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	if aQ != di {
		au = ar
		goto k
	}
	as = *I(p.Add(a, v(u(R))+4))
	bG = *I(p.Add(a, v(u(aa))+4))
	if bG < as {
		au = ar
		goto k
	}
	if aQ != 0 {
		goto a1
	}
	bH = -1
a2:
	if as < bG {
		goto E
	}
	at = as<<2 + -4
	bI = as + 1
a3:
	bJ = bI + -1
	if 1 <= bJ {
		goto a4
	}
	aR = 0
	goto A
aL:
	bF = -1
	goto aM
aZ:
	ar = -1
	goto a0
k:
	aR = au
	goto A
a1:
	bH = 1
	goto a2
E:
	au = bH
	goto k
a4:
	dj = *I(p.Add(a, u(R)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(dj+at)), 0, 4)))
	dk = *I(p.Add(a, u(aa)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(dk+at)), 0, 4)))
	if u(bL) < u(bK) {
		au = ar
		goto k
	}
	if u(bL) <= u(bK) {
		at = at + -4
		bI = bJ
		goto a3
	}
	goto E
an:
	dm = Fn1464(m, l, L, c)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == 0 {
		q = j
		r = g
		s = av
		e = c
		t = d
		w = l
		x = n
		goto b
	}
	aT = S & 2
	if aT == 0 {
		goto a5
	}
	do = *I(p.Add(a, v(u(l1))+8))
	dp = Fn3435(m, c, l, L, ab, do, W, l6)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		q = j
		r = g
		s = av
		e = c
		t = d
		w = l
		x = n
		goto b
	}
a5:
	dr = Fn1439(m, aI, L, 9391864)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		q = j
		r = g
		s = av
		e = c
		t = d
		w = l
		x = n
		goto b
	}
	N = 0
	dt = Fn1434(m, aJ, N, aI, ab, c)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		q = j
		r = g
		s = N
		e = c
		t = d
		w = l
		x = n
		goto b
	}
	if j == 0 {
		goto F
	}
	bM = *I(p.Add(a, v(u(l1))+32))
	if bM == -1 {
		goto F
	}
	bN = Fn2821(m, d)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if bN < 1 {
		goto r
	}
	O = Fn2607(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if O == 0 {
		goto r
	}
	ac = 1
a6:
	if ac == 65536 {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))) = b(bM)
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 18, 1))) = b(ac)
	dx = i(u(ac) >> 8)
	*B(p.Add(a, v(u(h))+17)) = b(dx)
	dy = Fn2614(m, O, d, 0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		goto e
	}
	dA = Fn2615(m, O, j, C)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		goto e
	}
	dC = Fn2615(m, O, 9500200, 4)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		goto e
	}
	dE = Fn2615(m, O, h+16, 3)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE == 0 {
		goto e
	}
	dG = Fn2617(m, O, h+16, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG == 0 {
		goto e
	}
	dI = Fn1374(m, h+16, bN, W)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		goto e
	}
	dK = Fn1667(m, o, W, aJ, L, c, l)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK == 0 {
		goto e
	}
	dM = 9391864
	if o == 0 {
		goto a7
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if aU != 0 {
		goto a8
	}
	aw = 1
a9:
	dN = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if aU != dN {
		az = aw
		goto l
	}
	ax = *I(p.Add(a, v(u(o))+4))
	bP = *I(p.Add(a, k[2]))
	if bP < ax {
		az = aw
		goto l
	}
	if aU != 0 {
		goto ba
	}
	bQ = -1
bb:
	if ax < bP {
		goto G
	}
	ay = ax<<2 + -4
	bR = ax + 1
bc:
	bS = bR + -1
	if 1 <= bS {
		goto bd
	}
	aV = 0
H:
	if aV < 1 {
		ac = ac + 1
		goto a6
	}
	Fn2608(m, O)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bV = 1
	if l2 != 0 {
		ae = bV
		goto m
	}
	ad = *I(p.Add(a, v(u(l1))+8))
	if o == 0 {
		goto be
	}
	if ad != 0 {
		goto bf
	}
be:
	if o != 0 {
		goto bg
	}
	bW = base.B2i32(ad != 0)
bh:
	aX = bW
I:
	if aX == 0 {
		ae = bV
		goto m
	}
	*I(p.Add(a, u(l6))) = 32768
	E = j
	F = g
	G = c
	H = d
	J = l
	K = n
	goto d
m:
	dX = Fn1683(m, l7, 3, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		q = j
		r = g
		s = N
		e = c
		t = d
		w = l
		x = n
		goto b
	}
	if l2 == 0 {
		aZ = j
		a0 = l
		a1 = n
		a2 = ae
		a3 = aT
		goto p
	}
	b3 = *I(p.Add(a, u(l1)))
	if L == b3 {
		goto bi
	}
	Fn1363(m, b3)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = Fn1368(m, L)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = d0
bi:
	b4 = *I(p.Add(a, v(u(l1))+4))
	if ab == b4 {
		goto bj
	}
	Fn1363(m, b4)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = Fn1368(m, ab)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = d3
bj:
	b5 = *I(p.Add(a, v(u(l1))+8))
	if o == b5 {
		b7 = o
		goto bk
	}
	Fn1363(m, b5)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	b6 = Fn1368(m, o)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+8)) = b6
	b7 = b6
bk:
	d7 = *I(p.Add(a, u(l1)))
	if d7 == 0 {
		q = j
		r = g
		s = N
		e = c
		t = d
		w = l
		x = n
		goto b
	}
	d8 = *I(p.Add(a, v(u(l1))+4))
	if d8 == 0 {
		q = j
		r = g
		s = N
		e = c
		t = d
		w = l
		x = n
		goto b
	}
	if b7 == 0 {
		q = j
		r = g
		s = N
		e = c
		t = d
		w = l
		x = n
		goto b
	}
	d9 = *I(p.Add(a, v(u(h))+12))
	ea = Fn3422(m, l1, j, C, d9)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		q = j
		r = g
		s = N
		e = c
		t = d
		w = l
		x = n
		goto b
	}
	ec = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, v(u(l1))+36)) = ec
	aZ = j
	a0 = l
	a1 = n
	a2 = ae
	a3 = aT
	goto p
F:
	aY = 0
	if l2 == aY {
		ae = aY
		goto m
	}
	dV = Fn3431(m, c, l, o, W, L, aJ, aI, h+8)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		E = j
		F = g
		G = c
		H = d
		J = l
		K = n
		goto d
	}
	ae = aY
	goto m
r:
	*I(p.Add(a, u(l6))) = 1024
	q = j
	r = g
	s = N
	e = c
	t = d
	w = l
	x = n
	goto b
e:
	Fn2608(m, O)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto r
a7:
	if o != 0 {
		goto bl
	}
	bO = 1
bm:
	aV = bO
	goto H
bl:
	bO = -1
	goto bm
a8:
	aw = -1
	goto a9
l:
	aV = az
	goto H
ba:
	bQ = 1
	goto bb
G:
	az = bQ
	goto l
bd:
	dO = *I(p.Add(a, u(o)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(dO+ay)), 0, 4)))
	dP = *I(p.Add(a, k[3]))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(dP+ay)), 0, 4)))
	if u(bU) < u(bT) {
		az = aw
		goto l
	}
	if u(bU) <= u(bT) {
		ay = ay + -4
		bR = bS
		goto bc
	}
	goto G
bf:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if aW != 0 {
		goto bn
	}
	aA = 1
bo:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	if aW != dR {
		aD = aA
		goto n
	}
	aB = *I(p.Add(a, v(u(o))+4))
	bX = *I(p.Add(a, v(u(ad))+4))
	if bX < aB {
		aD = aA
		goto n
	}
	if aW != 0 {
		goto bp
	}
	bY = -1
bq:
	if aB < bX {
		goto J
	}
	aC = aB<<2 + -4
	bZ = aB + 1
br:
	b0 = bZ + -1
	if 1 <= b0 {
		goto bs
	}
	aX = 0
	goto I
bg:
	bW = -1
	goto bh
bn:
	aA = -1
	goto bo
n:
	aX = aD
	goto I
bp:
	bY = 1
	goto bq
J:
	aD = bY
	goto n
bs:
	dS = *I(p.Add(a, u(o)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(dS+aC)), 0, 4)))
	dT = *I(p.Add(a, u(ad)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(dT+aC)), 0, 4)))
	if u(b2) < u(b1) {
		aD = aA
		goto n
	}
	if u(b2) <= u(b1) {
		aC = aC + -4
		bZ = b0
		goto br
	}
	goto J
ap:
	b8 = 1
	goto aq
ar:
	b9 = b8
	goto as
t:
	goto s
U:
	eg = *I(p.Add(a, v(u(e))+24))
	cc = eg + -1
	*I(p.Add(a, v(u(e))+24)) = cc
	eh = *I(p.Add(a, v(u(e))+20))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(eh+cc<<2)), 0, 4)))
	cd = *I(p.Add(a, v(u(e))+32))
	if u(cd) <= u(a4) {
		goto K
	}
	ce = *I(p.Add(a, v(u(e))+12))
	cf = a4 - cd
	*I(p.Add(a, v(u(e))+12)) = ce + cf
	a5 = cf
	a6 = (ce + -1) & 15
bt:
	if a5 == 0 {
		goto K
	}
	if a6 != 0 {
		goto bu
	}
	ei = *I(p.Add(a, v(u(e))+4))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 320, 4)))
	*I(p.Add(a, v(u(e))+4)) = ej
	cg = 15
bv:
	a5 = a5 + 1
	a6 = cg
	goto bt
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = 0
	*I(p.Add(a, v(u(e))+32)) = a4
	goto t
bu:
	cg = a6 + -1
	goto bv
}
func Fn5467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, bZ, j, b0, e, a4, a5, a6, ao, y, z, A, r, ap, b1, b2 i
	var b3, N, a7, b4, a8, b5, b6, a9, ba, aq, ar, bb, bc, bd, O, be i
	var k, b7, ab, b8, b9, bf, ca, cb, as, cc, cd, ce, f, at, au, s i
	var av, cf, cg, ch, t, aw, ci, ax, cj, ck, cl, cm, ay, cn, az, aA i
	var bg, bh, aB, co, aC, aD, bi, bj, bk, cp, cq, b, aE, bl, aF, aG i
	var c, bm, g, cr, P, cs, C, bn, ct, bo, ac, aH, cu, cv, cw, D i
	var E, aI, bp, cx, bq, aJ, aK, cy, cz, cA, Q, br, ad, cB, cC, ae i
	var cD, cE, cF, cG, cH, cI, cJ, aL, cK, cL, bs, bt, cM, cN, cO, F i
	var bu, cP, bv, aM, aN, cQ, cR, cS, h, cT, bw, cU, cV, cW, cX, cY i
	var w, cZ, bx, G, c0, by, aO, c1, c2, c3, R, af, c4, c5, c6, aP i
	var c7, c8, c9, da, bz, db, dc, bA, dd, de, df, aQ, bB, dg, dh, di i
	var bC, S, T, aR, dj, bD, H, bE, dk, bF, aS, aT, dl, dm, dn, V i
	var do, dp, dq, dr, ds, bG, bH, aU, dt, du, bI, dv, dw, ag, J, dx i
	var bJ, x, dy, aV, bK, aW, dz, dA, dB, W, bL, dC, dD, dE, X, dF i
	var dG, dH, dI, bM, dJ, dK, aX, bN, aY, dL, bO, dM, dN, dO, aZ, dP i
	var dQ, dR, ah, dS, dT, dU, ai, dV, dW, bP, dX, a0, dY, bQ, dZ, d0 i
	var l, d1, bR, aj, n, a1, d2, d3, d4, K, d5, d6, bS, d7, d8, d9 i
	var ea, Y, o, eb, bT, ak, q, a2, ec, ed, ee, L, ef, bU, eg, eh i
	var ei, ej, al, bV, am, ek, a3, el, em, en, eo, bW, bX, an, ep, eq i
	var er, Z, es, et, eu, ev, ew, bY, ex, d i
	_, _, _ = ea, ej, es
	aa = 0
	bZ = m.G0
	j = bZ - 16
	m.G0 = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = aa
	if l2 != 0 {
		goto N
	}
	e = -1
O:
	if e < 1 {
		d = aa
		goto b
	}
	if e == 1 {
		bY = 0
		goto v
	}
	if l4&1024 != 0 {
		goto P
	}
	a4 = e
Q:
	if l4&512 != 0 {
		goto R
	}
	a5 = e
S:
	if l4&256 != 0 {
		goto T
	}
	a6 = e
U:
	ao = e + -2
	y = ao
V:
	if -1 < y {
		goto W
	}
	z = ao
	A = a6
	r = 1
X:
	if z < 0 {
		goto w
	}
	if 0 < A {
		goto Y
	}
	if r&2 != 0 {
		goto w
	}
Y:
	ap = 0
	if l2 == ap {
		N = ap
		goto d
	}
	if z < 0 {
		N = ap
		goto d
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if b1 <= z {
		N = 0
		goto d
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+z<<2)), 0, 4)))
	N = b3
d:
	a7 = Fn5218(m, N)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if a7&2048 == 0 {
		goto Z
	}
	d = -1
b:
	m.G0 = j + 16
	return d
N:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = b0
	goto O
v:
	Fn5465(m, bY)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	d = 1
	goto b
P:
	a4 = 0
	goto Q
R:
	a5 = 0
	goto S
T:
	a6 = 0
	goto U
x:
	Fn5465(m, b)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	d = -2
	goto b
W:
	an = 0
	if l2 == an {
		Z = an
		goto e
	}
	if y < 0 {
		Z = an
		goto e
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if ep <= y {
		Z = 0
		goto e
	}
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq+y<<2)), 0, 4)))
	Z = er
e:
	es = Fn5205(m, Z, -1, 0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = Fn5460(m, Z)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu != 0 {
		y = y + -1
		goto V
	}
	d = an
	goto b
w:
	if A != 0 {
		goto aa
	}
	O = r | 4
ab:
	if O&1 == 0 {
		b = 0
		goto y
	}
	be = 0
	k = Fn3731(m, 32, 529844, 177)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if k == 0 {
		d = be
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 1000
	ab = Fn3731(m, e<<4, 529844, 190)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = ab
	if ab != 0 {
		goto ac
	}
	Fn3734(m, k, 529844, 191)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d = be
	goto b
Z:
	a8 = Fn5460(m, N)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if r&1 == 0 {
		ba = r
		goto ad
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	if b6 != 0 {
		goto ae
	}
	a9 = 2
af:
	ba = a9
ad:
	if A < 1 {
		bd = A
		goto ag
	}
	aq = A + i(u(a7)>>5)&1 + -1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 12, 4)))
	if ar < aq {
		goto ah
	}
	bb = aq
ai:
	if ar < 0 {
		goto aj
	}
	bc = bb
ak:
	bd = bc
ag:
	z = z + -1
	A = bd
	r = ba
	goto X
a:
	return 0
ae:
	a9 = r
	goto af
ah:
	bb = ar
	goto ai
aj:
	bc = aq
	goto ak
y:
	aE = O & 4
	if aE != 0 {
		goto al
	}
	if O&2 == 0 {
		goto z
	}
	bY = b
	goto v
aa:
	O = r
	goto ab
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = e
	bf = 0
	ca = Fn4136(m, 746)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	as = Fn5457(m, bf, ca, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if as == 0 {
		goto f
	}
	cd = Fn5453(m, ab, as, 0, k, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto am
	}
	f = ab + 28
	at = a4
	au = a5
	s = ao
an:
	if s < 0 {
		b = k
		goto y
	}
	av = 0
	if l2 == av {
		t = av
		goto g
	}
	if s < 0 {
		t = av
		goto g
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if cf <= s {
		t = 0
		goto g
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg+s<<2)), 0, 4)))
	t = ch
g:
	aw = Fn5218(m, t)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ax = Fn5460(m, t)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(112), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < ck) == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f+-12)), 0, 4))) = t
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if cl != 0 {
		goto ao
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = cm | 512
ao:
	if au != 0 {
		goto ap
	}
	ay = 0
	if s == ay {
		goto aq
	}
	if aw&32 != 0 {
		aB = ay
		goto A
	}
aq:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = cn | 512
	aB = ay
A:
	if at != 0 {
		goto ar
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = co | 1024
	bk = 0
as:
	f = f + 16
	at = bk
	au = aB
	s = s + -1
	goto an
f:
	Fn5465(m, k)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d = bf
	goto b
am:
	Fn5456(m, as)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto f
ap:
	az = au + i(u(aw)>>5)&1 + -1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	if aA < az {
		goto at
	}
	bg = az
au:
	if aA < 0 {
		goto av
	}
	bh = bg
aw:
	aB = bh
	goto A
at:
	bg = aA
	goto au
av:
	bh = az
	goto aw
ar:
	aC = at + i(u(aw)>>5)&1 + -1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 4)))
	if aD < aC {
		goto ax
	}
	bi = aC
ay:
	if aD < 0 {
		goto az
	}
	bj = bi
aA:
	bk = bj
	goto as
ax:
	bi = aD
	goto ay
az:
	bj = aC
	goto aA
z:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aF = bl
	aG = 1
	c = bl
aB:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if bm <= aG {
		goto aC
	}
	g = c + 16
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	P = Fn5460(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	C = 0
aD:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if bn != 0 {
		goto aE
	}
	bo = -1
aF:
	if bo <= C {
		goto aG
	}
	ac = 0
	aH = *I(p.Add(a, v(u(P))+4))
	if aH == ac {
		D = ac
		goto h
	}
	if C < 0 {
		D = ac
		goto h
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if cu <= C {
		D = 0
		goto h
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv+C<<2)), 0, 4)))
	D = cw
h:
	E = ac
	aI = 0
aH:
	bp = *I(p.Add(a, v(u(c))+4))
	if bp != 0 {
		goto aI
	}
	bq = -1
aJ:
	if bq <= E {
		goto aK
	}
	aJ = *I(p.Add(a, v(u(c))+4))
	aK = 0
	if aJ == aK {
		Q = aK
		goto i
	}
	if E < 0 {
		Q = aK
		goto i
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if cy <= E {
		Q = 0
		goto i
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz+E<<2)), 0, 4)))
	Q = cA
i:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	cB = i(*B(p.Add(a, v(u(c))+13)))
	if cB&4 != 0 {
		goto B
	}
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if cC&3 == 0 {
		goto B
	}
	ae = 0
aL:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	cE = Fn4797(m, cD)
	a = m.M
	if ae < cE {
		goto aM
	}
	aL = 0
C:
	if aL == 0 {
		bs = aI
		goto aN
	}
	cK = Fn5453(m, g, D, Q, b, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto c
	}
	bs = 1
aN:
	E = E + 1
	aI = bs
	goto aH
al:
	*I(p.Add(a, u(l1))) = 1
	if O&2 != 0 {
		goto x
	}
	goto z
j:
	d0 = i(*B(p.Add(a, v(u(c))+29)))
	if d0&4 == 0 {
		goto aO
	}
	l = *I(p.Add(a, v(u(c))+20))
	if l != 0 {
		goto aP
	}
	bR = -1
aQ:
	aj = bR
D:
	if 1 <= aj {
		goto aR
	}
aO:
	Y = g
E:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-12)), 0, 4)))
	if o != 0 {
		goto aS
	}
	bT = -1
aT:
	ak = bT
F:
	if ak < 1 {
		goto aU
	}
	q = ak + -1
	a2 = 0
	if o == a2 {
		L = a2
		goto k
	}
	if q < 0 {
		L = a2
		goto k
	}
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if ec <= q {
		L = 0
		goto k
	}
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ed+q<<2)), 0, 4)))
	L = ee
k:
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if ef != 0 {
		ak = q
		goto F
	}
	bU = *I(p.Add(a, v(u(L))+4))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 8, 4)))
	*I(p.Add(a, v(u(bU))+8)) = eg + -1
	Fn3734(m, L, 529844, 431)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
	if q < 0 {
		goto l
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if ei <= q {
		goto l
	}
	ej = Fn4787(m, o, q)
	a = m.M
l:
	ak = q
	goto F
c:
	Fn5465(m, b)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d = 0
	goto b
aC:
	aQ = b + 20
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aF+bm<<4+-8)), 0, 4)))
	if bB == 0 {
		bC = aF
		S = aQ
		goto aV
	}
	dg = Fn5469(m, aQ, bB)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto c
	}
	di = *I(p.Add(a, v(u(b))+8))
	bC = di
	S = j + 12
aV:
	T = bC
	aR = 1
aW:
	dj = *I(p.Add(a, v(u(b))+12))
	if dj <= aR {
		goto G
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if bD == 0 {
		goto G
	}
	H = 0
aX:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	if bE != 0 {
		goto aY
	}
	bF = -1
aZ:
	if bF <= H {
		goto a0
	}
	aS = *I(p.Add(a, v(u(T))+20))
	aT = 0
	if aS == aT {
		V = aT
		goto m
	}
	if H < 0 {
		V = aT
		goto m
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if dl <= H {
		V = 0
		goto m
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm+H<<2)), 0, 4)))
	V = dn
m:
	do = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if do != bD {
		goto H
	}
	dp = Fn5469(m, S, V)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		goto H
	}
	if S != j+12 {
		goto c
	}
	dr = *I(p.Add(a, v(u(j))+12))
	Fn4778(m, dr)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto c
aG:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 29, 1))))
	if cO&2 != 0 {
		goto j
	}
	F = 0
a1:
	bu = *I(p.Add(a, v(u(c))+4))
	if bu != 0 {
		goto a2
	}
	bv = -1
a3:
	if bv <= F {
		goto a4
	}
	aM = *I(p.Add(a, v(u(c))+4))
	aN = 0
	if aM == aN {
		h = aN
		goto n
	}
	if F < 0 {
		h = aN
		goto n
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if cQ <= F {
		h = 0
		goto n
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR+F<<2)), 0, 4)))
	h = cS
n:
	cT = i(*B(p.Add(a, v(u(c))+13)))
	if cT&4 != 0 {
		goto a5
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	if cU&1 != 0 {
		goto a6
	}
a5:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if cV != 0 {
		goto o
	}
	cW = Fn5468(m, g, P, 0, h, b)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto c
	}
o:
	F = F + 1
	goto a1
aE:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	bo = ct
	goto aF
aK:
	if aI != 0 {
		goto I
	}
	bt = *I(p.Add(a, v(u(c))+8))
	if bt == 0 {
		goto I
	}
	cM = Fn5453(m, g, D, bt, b, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto c
	}
I:
	C = C + 1
	goto aD
aI:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	bq = cx
	goto aJ
B:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	cJ = Fn4167(m, cI, br)
	a = m.M
	aL = base.B2i32(cJ == 0)
	goto C
a7:
	aL = 1
	goto C
aM:
	cF = *I(p.Add(a, v(u(ad))+12))
	cG = Fn4798(m, cF, ae)
	a = m.M
	cH = Fn4167(m, cG, br)
	a = m.M
	if cH != 0 {
		ae = ae + 1
		goto aL
	}
	goto a7
a4:
	bA = *I(p.Add(a, v(u(c))+8))
	if bA == 0 {
		goto j
	}
	dd = *I(p.Add(a, u(P)))
	de = Fn5453(m, g, dd, bA, b, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		goto c
	}
	goto j
a2:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	bv = cP
	goto a3
a6:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 12, 4)))
	if w != 0 {
		goto a8
	}
	bx = -1
a9:
	if cY == bx {
		goto o
	}
	G = 0
ba:
	if w != 0 {
		goto bb
	}
	by = -1
bc:
	if by <= G {
		goto o
	}
	aO = 0
	if w == aO {
		R = aO
		goto p
	}
	if G < 0 {
		R = aO
		goto p
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if c1 <= G {
		R = 0
		goto p
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2+G<<2)), 0, 4)))
	R = c3
p:
	af = 0
bd:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	c5 = Fn4797(m, c4)
	a = m.M
	if af < c5 {
		goto be
	}
	bz = 0
bf:
	if bz != 0 {
		goto bg
	}
	db = Fn5468(m, g, P, R, h, b)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		goto c
	}
bg:
	G = G + 1
	goto ba
a8:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bx = cZ
	goto a9
bb:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	by = c0
	goto bc
be:
	c6 = *I(p.Add(a, v(u(g))+4))
	aP = Fn4798(m, c6, af)
	a = m.M
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	if c7 != h {
		goto bh
	}
	c8 = *I(p.Add(a, u(aP)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 4, 4)))
	da = Fn4167(m, c9, R)
	a = m.M
	if da == 0 {
		bz = aP
		goto bf
	}
bh:
	af = af + 1
	goto bd
G:
	bG = j + 12
	if S == bG {
		goto bi
	}
	bH = aQ
bj:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	Fn4800(m, aU)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if l3 != 0 {
		goto bk
	}
	bI = -1
bl:
	if bI < 1 {
		goto J
	}
	dv = *I(p.Add(a, v(u(b))+8))
	dw = *I(p.Add(a, v(u(b))+12))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(dv+dw<<4+-8)), 0, 4)))
	J = 0
bm:
	if l3 != 0 {
		goto bn
	}
	bJ = -1
bo:
	if J < bJ {
		goto bp
	}
	x = 0
bq:
	if l3 != 0 {
		goto br
	}
	aV = -1
bs:
	bK = base.B2i32(x < aV)
	if aV <= x {
		ai = bK
		goto q
	}
	aW = 0
	if l3 == aW {
		W = aW
		goto r
	}
	if x < 0 {
		W = aW
		goto r
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if dz <= x {
		W = 0
		goto r
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA+x<<2)), 0, 4)))
	W = dB
r:
	bL = Fn5451(m, aU, W)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if bL != 0 {
		aX = bL
		goto K
	}
	if ag == 0 {
		goto L
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 4)))
	X = Fn5457(m, 0, W, dE&16)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if X == 0 {
		ai = bK
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 12
	dG = *I(p.Add(a, u(ag)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = dH
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	bM = Fn5453(m, 0, X, dI, b, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if bM != 0 {
		aX = bM
		goto K
	}
	Fn5456(m, X)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
bt:
	ai = 1
q:
	if S != j+12 {
		goto bu
	}
	Fn4778(m, aU)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
bu:
	if ai != 0 {
		goto c
	}
	if aE == 0 {
		goto bv
	}
	if b != 0 {
		goto bw
	}
	a0 = 0
bx:
	if a0 != 0 {
		goto by
	}
	bQ = -1
bz:
	if bQ <= 0 {
		goto x
	}
bv:
	*I(p.Add(a, u(l0))) = b
	d = 1
	goto b
a0:
	T = T + 16
	aR = aR + 1
	goto aW
aY:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	bF = dk
	goto aZ
H:
	H = H + 1
	goto aX
bi:
	bH = bG
	goto bj
J:
	ai = 0
	goto q
bk:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bI = du
	goto bl
bA:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, v(u(b))+28)) = dU | 2
	goto J
bp:
	aZ = 0
	if l3 == aZ {
		ah = aZ
		goto s
	}
	if J < 0 {
		ah = aZ
		goto s
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if dP <= J {
		ah = 0
		goto s
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ+J<<2)), 0, 4)))
	ah = dR
s:
	dS = Fn4149(m, ah)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 746 {
		J = J + 1
		goto bm
	}
	goto bA
bn:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bJ = dx
	goto bo
bB:
	Fn5466(m, aX)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto bt
br:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aV = dy
	goto bs
M:
	goto bB
L:
	x = x + 1
	goto bq
K:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if bN != 0 {
		bO = bN
		goto bC
	}
	aY = Fn4780(m)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = aY
	if aY == 0 {
		goto M
	}
	bO = aY
bC:
	dM = Fn4792(m, bO, aX)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		goto M
	}
	goto L
bw:
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	if dW&2 != 0 {
		goto bD
	}
	bP = 24
bE:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(b+bP)), 0, 4)))
	a0 = dX
	goto bx
bD:
	bP = 20
	goto bE
by:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	bQ = dY
	goto bz
aP:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bR = d1
	goto aQ
aR:
	n = aj + -1
	a1 = 0
	if l == a1 {
		K = a1
		goto t
	}
	if n < 0 {
		K = a1
		goto t
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d2 <= n {
		K = 0
		goto t
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d3+n<<2)), 0, 4)))
	K = d4
t:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 1))))
	if d6&3 == 0 {
		aj = n
		goto D
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 8, 4)))
	*I(p.Add(a, v(u(bS))+8)) = d7 + -1
	Fn3734(m, K, 529844, 418)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if l == 0 {
		goto u
	}
	if n < 0 {
		goto u
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d9 <= n {
		goto u
	}
	ea = Fn4787(m, l, n)
	a = m.M
u:
	aj = n
	goto D
bF:
	aF = bX
	aG = aG + 1
	c = g
	goto aB
aS:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bT = eb
	goto aT
aU:
	al = Y + -16
	bV = Y + -8
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	if am == 0 {
		goto bG
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	if ek != 0 {
		goto bH
	}
	a3 = *I(p.Add(a, v(u(am))+4))
	if a3 == 0 {
		goto bI
	}
	el = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	*I(p.Add(a, v(u(a3))+8)) = el + -1
bI:
	Fn3734(m, am, 529844, 438)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*I(p.Add(a, u(bV))) = 0
bG:
	en = *I(p.Add(a, v(u(b))+8))
	if al != en {
		Y = al
		goto E
	}
	Fn5465(m, b)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if aE != 0 {
		goto bJ
	}
	bW = 1
bK:
	d = bW
	goto b
bH:
	bX = *I(p.Add(a, v(u(b))+8))
	if al != bX {
		Y = al
		goto E
	}
	goto bF
bJ:
	bW = -2
	goto bK
}
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, e, B, Y, Z, aa, ab, ac, ad, C, ae, k, D, af, ag, ah i
	var ai, aj, ak, s, al, E, F, l, G, am, an, ao, ap, aq, ar, t i
	var as, at, au, av, aw, ax, ay, az, f, H, aA, aB, aC, aD, aE, c i
	var w, J, K, g, L, aF, aG, aH, aI, aJ, aK, N, aL, x, O, aM i
	var aN, aO, aP, aQ, aR, y, aS, P, d, Q, h, b, R, aT, aU, aV i
	var aW, aX, aY, z, aZ, a0, a1, a2, a3, a4, a5, a6, j, S, a7, a8 i
	var a9, ba, bb, T, U, bc, bd, be, bf, bg, bh, V, bi, n, W, bj i
	var bk, bl, bm, bn, bo, X, o, q, bp, r i
	_, _ = aD, ba
	A = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		k = A
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if B != Y {
		goto i
	}
	Z = *I(p.Add(a, u(e)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = ab
j:
	if C == -1 {
		goto k
	}
	ae = *I(p.Add(a, u(l0)))
	k = base.B2i32(ae == 0)
d:
	if l1 != 0 {
		goto l
	}
	if k != 0 {
		goto m
	}
	F = 0
n:
	l = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if G != am {
		goto o
	}
	an = *I(p.Add(a, u(l)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 36, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	t = ap
p:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, l3, 64, t)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto q
	}
	o = 4
	q = 0
b:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = bp | o
	r = q
c:
	return r
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = ad
	goto j
a:
	return 0
k:
	*I(p.Add(a, u(l0))) = 0
	k = A
	goto d
r:
	o = 6
	q = 0
	goto b
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if D != af {
		goto s
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 36, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = ai
t:
	al = base.B2i32(s == -1)
	if k == al {
		goto r
	}
	if s == -1 {
		goto u
	}
	E = l1
v:
	F = E
	goto n
m:
	o = 6
	q = 0
	goto b
s:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	s = ak
	goto t
u:
	E = 0
	goto v
o:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	t = ar
	goto p
q:
	aw = *I(p.Add(a, u(l3)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 52, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i) i)(m, l3, t, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if H != aA {
		goto w
	}
	aB = *I(p.Add(a, u(f)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 40, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
x:
	c = F
	w = l4
	J = ay
y:
	K = 1
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		x = K
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if L != aF {
		goto z
	}
	aG = *I(p.Add(a, u(g)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 36, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	N = aI
A:
	if N == -1 {
		goto B
	}
	aL = *I(p.Add(a, u(l0)))
	x = base.B2i32(aL == 0)
e:
	if c != 0 {
		goto C
	}
	d = 0
	Q = K
D:
	h = J + -48
	b = *I(p.Add(a, u(l0)))
	if x == Q {
		goto f
	}
	if w < 2 {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if R != aT {
		goto E
	}
	aU = *I(p.Add(a, u(b)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 36, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = aW
F:
	aZ = *I(p.Add(a, u(l3)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 12, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i) i)(m, l3, 64, z)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		r = h
		goto c
	}
	a3 = *I(p.Add(a, u(l3)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 52, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i, i) i)(m, l3, z, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if S != a7 {
		goto G
	}
	a8 = *I(p.Add(a, u(j)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 40, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, j)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
H:
	c = d
	w = w + -1
	J = h*10 + a5
	goto y
w:
	*I(p.Add(a, v(u(f))+12)) = H + 4
	goto x
z:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = aK
	goto A
B:
	*I(p.Add(a, u(l0))) = 0
	x = 1
	goto e
C:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if O != aM {
		goto I
	}
	aN = *I(p.Add(a, u(c)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 36, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	y = aP
J:
	aS = base.B2i32(y == -1)
	if y == -1 {
		goto K
	}
	P = c
L:
	d = P
	Q = aS
	goto D
I:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	y = aR
	goto J
K:
	P = 0
	goto L
f:
	T = 1
	if b == 0 {
		n = T
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if U != bc {
		goto M
	}
	bd = *I(p.Add(a, u(b)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 36, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	V = bf
N:
	if V == -1 {
		goto O
	}
	bi = *I(p.Add(a, u(l0)))
	n = base.B2i32(bi == 0)
g:
	if d != 0 {
		goto P
	}
	if n != 0 {
		goto h
	}
	r = h
	goto c
E:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	z = aY
	goto F
G:
	*I(p.Add(a, v(u(j))+12)) = S + 4
	goto H
M:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	V = bh
	goto N
O:
	*I(p.Add(a, u(l0))) = 0
	n = T
	goto g
h:
	o = 2
	q = h
	goto b
P:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if W != bj {
		goto Q
	}
	bk = *I(p.Add(a, u(d)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 36, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	X = bm
R:
	if n^base.B2i32(X == -1) != 0 {
		r = h
		goto c
	}
	goto h
Q:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = bo
	goto R
}
func Fn13245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, Q, ad, aV, ae, h, aW, E, aX, aY, aZ, a0, af, a1, a2 i
	var a3, a4, ag, a5, F, a6, a7, a8, a9, ah, ai, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, aj, bk, ak, bl, bm, bn, bo, R, bp, bq, br i
	var bs, bt, e, T, al, o, q, d, l, U, V, bu, bv, bw, bx, am i
	var an, by, bz, bA, w, bB, bC, bD, bE, bF, bG, r, bH, W, bI, ao i
	var bJ, bK, ap, bL, aq, bM, bN, bO, x, bP, bQ, bR, bS, ar, bT, as i
	var X, at, Y, G, au, bU, bV, n, s, bW, bX, y, z, t, av, H i
	var K, aw, ax, ay, L, bY, bZ, b0, g, A, C, D, az, b1, b2, b3 i
	var b4, b5, aA, b6, b7, b8, b9, ca, cb, cc, cd, N, ce, O, cf, cg i
	var ch, aB, aC, aD, aE, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs i
	var ct, P, cu, cv, cw, aF, aG, aH, aI, cx, Z, cy, cz, aJ, cA, cB i
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aK, cO, cP, cQ i
	var cR, cS, cT, aL, cU, cV, f, cW, aM, cX, cY i
	var cZ, aN, c0, aO, aa, c1, c2, aP, ab, c3, c4, aQ, ac, c5, c6, aR j
	var c7, aS, c8, aT, c9, da, db, dc, dd, de j
	aU = m.G0
	c = aU - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = 0
	*I(p.Add(a, v(u(c))+60)) = l1
	*I(p.Add(a, v(u(c))+68)) = 9975944
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 1))))
	*B(p.Add(a, v(u(c))+64)) = b(ad)
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = aV
	if ad != 1 {
		goto r
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if ae == 0 {
		goto s
	}
	*I(p.Add(a, v(u(c))+72)) = ae
s:
	*I(p.Add(a, v(u(l1))+v(k[4]))) = c + 68
r:
	h = l0 + 160
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if aW != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(Q))+20))
	aX = Fn13241(m, l1, l0, E, h)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		f = 1
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aZ != 0 {
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 396, 4)))
	if a0 != 4 {
		goto t
	}
	af = *I(p.Add(a, v(u(l0))+128))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 1164, 1))))
	if a4 != 0 {
		goto u
	}
	ag = 4
v:
	a5 = *I(p.Add(a, v(u(l1))+1016))
	F = Fn23984(m, l1, l0, a1, a2, l2, ag, a5, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 72, 4)))
	if a8 == 3 {
		f = 1
		goto b
	}
	if 1 < u(F) {
		goto w
	}
	a9 = *I(p.Add(a, u(h)))
	if a9 != 0 {
		goto c
	}
t:
	ah = *I(p.Add(a, v(u(l0))+128))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ai != 0 {
		goto x
	}
	ba = *I(p.Add(a, u(l0)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 184, 4)))
	bc = m.T0[bb].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4)))
	*I(p.Add(a, v(u(c))+4)) = be
	*I(p.Add(a, u(c))) = bc
	Fn52178(m, 1054, 0, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = 1
b:
	cW = i(*B(p.Add(a, v(u(c))+64)))
	if cW != 1 {
		goto y
	}
	aM = *I(p.Add(a, v(u(c))+60))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 6944, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 4, 4)))
	*I(p.Add(a, v(u(aM))+v(k[4]))) = cY
y:
	m.G0 = c + 80
	return f
f:
	f = 1
	goto b
a:
	cS = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if cT != 1 {
		goto z
	}
	aL = *I(p.Add(a, v(u(c))+60))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 6944, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 4, 4)))
	*I(p.Add(a, v(u(aL))+v(k[4]))) = cV
z:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	return 0
c:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 92, 4)))
	*I(p.Add(a, v(u(Z))+92)) = cy + 1
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 76, 4)))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 494, 1))))
	if cA != 0 {
		goto k
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 111, 1))))
	if cB&4 == 0 {
		goto k
	}
	cC = *I(p.Add(a, v(u(aJ))+396))
	if cC != 4 {
		goto A
	}
k:
	*J(p.Add(a, v(u(c))+52)) = 4294967732
	cD = *I(p.Add(a, u(l0)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 300, 4)))
	dd = *J(p.Add(a, v(u(c))+52))
	*J(p.Add(a, v(u(c))+40)) = dd
	cF = m.T0[cE].(func(*base.Module, i, i, i, i) i)(m, l0, c+40, 6, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto B
	}
A:
	cH = *I(p.Add(a, u(l0)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 184, 4)))
	cJ = m.T0[cI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = 268160
	*I(p.Add(a, v(u(c))+32)) = cJ
	Fn52178(m, 1247, 0, c+32)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto f
x:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	e = ai
	T = bt
C:
	al = 0
	if T == al {
		t = al
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	q = T
D:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 524, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	U = *I(p.Add(a, v(u(d))+8))
	if U == o {
		goto E
	}
	if l == 0 {
		goto F
	}
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 136, 8)))
	aN = 4611686018427387904
	*J(p.Add(a, v(u(l))+136)) = cZ | aN
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 8)))
	*J(p.Add(a, v(u(l))+144)) = c0 | aN
l:
	if U != 0 {
		q = U
		goto D
	}
	t = 0
d:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if av != 0 {
		e = av
		T = t
		goto C
	}
i:
	ci = *I(p.Add(a, u(h)))
	if ci != 0 {
		goto G
	}
	cj = *I(p.Add(a, u(l0)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 184, 4)))
	cl = m.T0[ck].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4)))
	*I(p.Add(a, v(u(c))+20)) = cn
	*I(p.Add(a, v(u(c))+16)) = cl
	Fn52178(m, 1054, 0, c+16)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto f
w:
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 14776696, 4)))
	if F != bg {
		goto H
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bi = Fn26518(m, E, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+160)) = bi
	aj = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = l0
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 92, 4)))
	*I(p.Add(a, v(u(aj))+92)) = bk + 1
	goto c
u:
	ag = 0
	goto v
H:
	ak = Fn9798(m, 212)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ak == 0 {
		goto f
	}
	bm = *I(p.Add(a, v(u(l0))+128))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 220, 4)))
	R = Fn13122(m, ak, l1, bm, bo, F)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn26518(m, E, R)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, u(h))) = bq
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 92, 4)))
	*I(p.Add(a, v(u(R))+92)) = bs + 1
	goto c
j:
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	if aw == 3 {
		g = H
		A = H
		C = H
		D = H
		goto m
	}
	ax = *I(p.Add(a, v(u(l1))+12))
	ay = *I(p.Add(a, v(u(K))+8))
	if ax != ay {
		goto I
	}
	L = 0
	g = L
	A = L
	C = L
	D = L
m:
	az = Fn9798(m, 212)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if az != 0 {
		goto J
	}
	if g == 0 {
		f = W
		goto b
	}
	c9 = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = c9
	b2 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = b2
	*I(p.Add(a, v(u(l1))+8)) = D
	*I(p.Add(a, v(u(l1))+20)) = A
	*I(p.Add(a, v(u(l1))+12)) = C
	f = W
	goto b
E:
	if l == 0 {
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 156, 4)))
	switch V + -11 {
	case 0:
		goto n
	case 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		goto K
	default:
	}
	if V != 3 {
		goto e
	}
K:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))))
	if bv != 1 {
		goto o
	}
	bw = Fn13241(m, l1, l0, o, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto f
	}
	am = *I(p.Add(a, u(h)))
	if am == 0 {
		goto o
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 188, 4)))
	aa = m.T0[bz].(func(*base.Module, i) j)(m, an)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(d))+112))
	if w == 0 {
		goto L
	}
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 136, 8)))
	*J(p.Add(a, v(u(w))+136)) = c1 | aa
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 8)))
	*J(p.Add(a, v(u(w))+144)) = c2 | aa
	goto i
F:
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	if aO == 0 {
		goto l
	}
	*J(p.Add(a, v(u(d))+128)) = aO | 4611686018427387904
	goto l
g:
	z = *I(p.Add(a, v(u(d))+112))
	if z == 0 {
		goto M
	}
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 136, 8)))
	aS = 4611686018427387904
	*J(p.Add(a, v(u(z))+136)) = c7 | aS
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 8)))
	*J(p.Add(a, v(u(z))+144)) = c8 | aS
	t = q
	goto d
e:
	bE = *I(p.Add(a, v(u(e))+12))
	bF = *I(p.Add(a, v(u(e))+16))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1016, 4)))
	r = Fn23984(m, l1, l0, bE, bF, l2, 4, bG, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	W = 1
	if r == 0 {
		f = W
		goto b
	}
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 14776696, 4)))
	if r != bI {
		goto N
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 116, 4)))
	ap = m.T0[bK].(func(*base.Module, i) i)(m, ao)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(l2)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 188, 4)))
	ab = m.T0[bN].(func(*base.Module, i) j)(m, aq)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(d))+112))
	if x == 0 {
		goto O
	}
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 136, 8)))
	*J(p.Add(a, v(u(x))+136)) = c3 | ab
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 8)))
	*J(p.Add(a, v(u(x))+144)) = c4 | ab
p:
	bP = *I(p.Add(a, v(u(e))+20))
	bQ = *I(p.Add(a, v(u(l0))+128))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 20, 4)))
	if ap == 13 {
		goto P
	}
	if ap != 1 {
		ar = 0
		goto Q
	}
P:
	bS = *I(p.Add(a, u(l2)))
	ar = bS
Q:
	Fn13244(m, l1, bP, bR, l0, ar)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = 0
	goto b
n:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 348, 4)))
	if bu != 0 {
		goto e
	}
	t = q
	goto d
o:
	if V != 15 {
		goto e
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 496, 1))))
	if bB != 0 {
		goto g
	}
	bC = *I(p.Add(a, v(u(o))+156))
	if bC != 0 {
		goto g
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 552, 1))))
	if bD&1 != 0 {
		goto g
	}
	goto e
L:
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	if aP == 0 {
		goto i
	}
	*J(p.Add(a, v(u(d))+128)) = aP | aa
	goto i
N:
	if r == 1 {
		goto g
	}
	as = *I(p.Add(a, v(u(l0))+144))
	if as == 0 {
		n = d
		s = e
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 168, 4)))
	if X == 0 {
		n = d
		s = e
		goto h
	}
	at = *I(p.Add(a, v(u(e))+20))
	if at == 0 {
		n = d
		s = e
		goto h
	}
	if X == at {
		n = d
		s = e
		goto h
	}
	Y = e
R:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if G == 0 {
		goto q
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if au == 0 {
		goto q
	}
	if X != au {
		Y = G
		goto R
	}
q:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 524, 4)))
	n = bV
	s = G
h:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 220, 4)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(bX)), 48, 8)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	if y == 0 {
		goto S
	}
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 136, 8)))
	*J(p.Add(a, v(u(y))+136)) = c5 | ac
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 8)))
	*J(p.Add(a, v(u(y))+144)) = c6 | ac
	goto j
O:
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	if aQ == 0 {
		goto p
	}
	*J(p.Add(a, v(u(d))+128)) = aQ | ab
	goto p
S:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 8)))
	if aR == 0 {
		goto j
	}
	*J(p.Add(a, v(u(n))+128)) = aR | ac
	goto j
M:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
	if aT == 0 {
		t = q
		goto d
	}
	*J(p.Add(a, v(u(d))+128)) = aT | 4611686018427387904
	t = q
	goto d
I:
	*I(p.Add(a, v(u(l1))+12)) = ay
	bY = *I(p.Add(a, v(u(l1))+8))
	bZ = *I(p.Add(a, v(u(K))+4))
	*I(p.Add(a, v(u(l1))+8)) = bZ
	b0 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aw
	g = K
	A = b0
	C = ax
	D = bY
	goto m
J:
	b3 = *I(p.Add(a, v(u(l0))+128))
	b4 = *I(p.Add(a, v(u(r))+24))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 220, 4)))
	aA = Fn13122(m, az, l1, b3, b5, r)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto T
	}
	if g == 0 {
		goto U
	}
	dc = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = dc
	b9 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = b9
	*I(p.Add(a, v(u(l1))+8)) = D
	*I(p.Add(a, v(u(l1))+20)) = A
	*I(p.Add(a, v(u(l1))+12)) = C
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aA
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	cb = *I(p.Add(a, v(u(l0))+128))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 20, 4)))
	Fn13244(m, l1, ca, cc, l0, aA)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	N = 0
	ce = *I(p.Add(a, v(u(l1))+1024))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 460, 4)))
	if O == N {
		f = N
		goto b
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 188, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 468, 4)))
	ch = *I(p.Add(a, v(u(s))+20))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 468, 4)))
	if cg < aB {
		f = N
		goto b
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 196, 1))))
	aD = base.I32_extend8_s(aB)
	if aD < aC {
		goto V
	}
	aE = aD
W:
	*B(p.Add(a, v(u(O))+196)) = b(aE)
	f = N
	goto b
T:
	b7 = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if g == 0 {
		goto X
	}
	db = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 8))) = db
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = b8
	*I(p.Add(a, v(u(l1))+8)) = D
	*I(p.Add(a, v(u(l1))+20)) = A
	*I(p.Add(a, v(u(l1))+12)) = C
X:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto a
V:
	aE = aC
	goto W
G:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	cq = *I(p.Add(a, v(u(l0))+128))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 20, 4)))
	Fn13244(m, l1, cp, cr, l0, l0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 460, 4)))
	if P == 0 {
		goto c
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 188, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 468, 4)))
	cw = *I(p.Add(a, v(u(e))+20))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 468, 4)))
	if cv < aF {
		goto c
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 196, 1))))
	aH = base.I32_extend8_s(aF)
	if aH < aG {
		goto Y
	}
	aI = aH
Z:
	*B(p.Add(a, v(u(P))+196)) = b(aI)
	goto c
Y:
	aI = aG
	goto Z
B:
	Fn13246(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *I(p.Add(a, u(h)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 544, 4)))
	cQ = m.T0[cP].(func(*base.Module, i, i) i)(m, aK, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	f = cQ
	goto b
}
func Fn13802(m *base.Module, l0 int32) int32 {
	a := m.M
	var aU, aV, t, aW, aX, aY, aZ, w, a0, a1, a2, a3, a4, a5, a6, g i
	var h, a7, a8, k, a9, ba, bb, bc, c, x, bd, be, bf, bg, d, bh i
	var y, e, bi, bj, bk, bl, bm, z, A, l, n, o, bn, q, r, bo i
	var bp, bq, br, bs, C, bt, bu, bv, bw, D, bx, by, bz, bA, E, bB i
	var bC, bD, bE, F, bF, bG, bH, bI, G, K, bJ, bK, bL, bM, L, f i
	var bN, bO, bP, bQ, N, bR, bS, bT, bU, O, bV, bW, bX, bY, P, bZ i
	var b0, b1, b2, Q, b3, b4, R, b5, S, b6, b7, b8, b9, T, ca, cb i
	var U, cc, V, cd, ce, cf, cg, W, ch, ci, cj, ck, X, cl, cm, cn i
	var co, Y, cp, cq, cr, cs, Z, ct, cu, cv, cw, aa, cx, cy, cz, cA i
	var ab, cB, cC, cD, cE, ac, cF, cG, cH, cI, ad, cJ, cK, cL, cM, ae i
	var cN, cO, cP, cQ, af, cR, cS, cT, cU, ag, cV, ah, cW, cX, cY, cZ i
	var ai, c0, c1, c2, c3, aj, c4, c5, c6, c7, ak, c8, c9, da, db, al i
	var dc, dd, de, df, am, dg, dh, di, dj, an, dk, dl, dm, dn, ao, do i
	var dp, dq, dr, ds, ap, dt, du, dv, dw, aq, dx, dy, dz, dA, ar, dB i
	var dC, dD, dE, as, dF, dG, dH, dI, at, dJ, dK, dL, dM, s, au, dN i
	var dO, dP, av, dQ, dR, dS, dT, aw, dU, dV, dW, ax, dX, dY, dZ, d0 i
	var ay, d1, d2, d3, d4, d5, az, aA, d6, d7, d8, d9, aB, ea, eb, ec i
	var ed, aC, ee, ef, eg, eh, aD, aE, ei, ej, ek, el, aF, em, en, eo i
	var ep, aG, eq, er, es, et, aH, eu, ev, ew, ex, aI, aJ, aK, ey, ez i
	var eA, eB, aL, eC, eD, eE, eF, aM, eG, eH, eI, eJ, aN, aO, eK, eL i
	var eM, eN, eO, aP, eP, eQ, eR, eS, aQ, eT, eU, eV, eW, aR, b i
	var aS, aT j
	aU = m.G1
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 376, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto j
	}
	w = *I(p.Add(a, v(u(l0))+28))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 376, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, w)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		return 7792
	}
j:
	a4 = *I(p.Add(a, v(u(l0))+28))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 24, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 477, 1))))
	h = *I(p.Add(a, v(u(l0))+32))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 477, 1))))
	a9 = *I(p.Add(a, u(h)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 168, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 255 {
		goto k
	}
	c = 7793
	x = *I(p.Add(a, v(u(l0))+28))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 168, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, x)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 255 {
		b = c
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+32))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	y = 0
	e = *I(p.Add(a, v(u(l0))+28))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if base.B2i32(bh != y)^base.B2i32(bi != y) != 0 {
		b = c
		goto b
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 1688, 1))))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 1688, 1))))
	if bk != bm {
		b = c
		goto b
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 8)))
	z = base.I32_wrap_i64(j(v(aS) >> 32))
	if z&1 == 0 {
		goto l
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 8)))
	if base.I32_wrap_i64(aS) != base.I32_wrap_i64(aT) {
		b = c
		goto b
	}
	A = 255
	if z&A != base.I32_wrap_i64(j(v(aT)>>32))&A {
		b = c
		goto b
	}
l:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 232, 4)))
	if l == n {
		goto c
	}
	if l == 0 {
		goto c
	}
	if l != 7 {
		b = c
		goto b
	}
	if base.B2i32(n != 6)&base.B2i32(n&-2 != 4) == 0 {
		goto c
	}
	b = c
b:
	return b
a:
	return 0
c:
	return 7806
d:
	return 7801
k:
	o = *I(p.Add(a, v(u(l0))+32))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 1))))
	if bn&16 == 0 {
		goto m
	}
	q = 7793
	r = *I(p.Add(a, v(u(l0))+28))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 1))))
	if bo&16 == 0 {
		b = q
		goto b
	}
	bp = *I(p.Add(a, u(r)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 308, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, r)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+32))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 308, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, C)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if br != bv {
		b = q
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+32))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 168, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, D)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+28))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 168, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, E)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if base.B2i32(bz == 245) == base.B2i32(bD != 245) {
		b = q
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+28))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 108, 4)))
	bH = m.T0[bG].(func(*base.Module, i) i)(m, F)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	G = 7792
	K = *I(p.Add(a, v(u(l0))+32))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 108, 4)))
	bL = m.T0[bK].(func(*base.Module, i) i)(m, K)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	L = 255
	if k&L != g&L {
		b = G
		goto b
	}
	if bH != bL {
		b = G
		goto b
	}
	goto c
m:
	f = 7794
	bN = *I(p.Add(a, u(o)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 172, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, o)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 16 {
		b = f
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+28))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 172, 4)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, N)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 16 {
		b = f
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+32))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 84, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, O)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 4 {
		return 7795
	}
	P = *I(p.Add(a, v(u(l0))+28))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 84, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, P)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto n
	}
	Q = *I(p.Add(a, v(u(l0))+28))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 168, 4)))
	R = m.T0[b4].(func(*base.Module, i) i)(m, Q)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if u(R+-10) < 5 {
		goto o
	}
	if R != 7 {
		goto g
	}
o:
	S = *I(p.Add(a, v(u(l0))+28))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 168, 4)))
	b8 = m.T0[b7].(func(*base.Module, i) i)(m, S)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 13 {
		goto g
	}
	T = *I(p.Add(a, v(u(l0))+32))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 168, 4)))
	U = m.T0[cb].(func(*base.Module, i) i)(m, T)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if u(U+-10) < 5 {
		goto p
	}
	if U != 7 {
		goto h
	}
p:
	V = *I(p.Add(a, v(u(l0))+32))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 168, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, V)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 13 {
		goto h
	}
	return 7796
n:
	aE = *I(p.Add(a, v(u(l0))+32))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 172, 4)))
	ek = m.T0[ej].(func(*base.Module, i) i)(m, aE)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(l0))+28))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 172, 4)))
	eo = m.T0[en].(func(*base.Module, i) i)(m, aF)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if ek != eo {
		goto i
	}
	aG = *I(p.Add(a, v(u(l0))+32))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 108, 4)))
	es = m.T0[er].(func(*base.Module, i) i)(m, aG)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(l0))+28))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 108, 4)))
	ew = m.T0[ev].(func(*base.Module, i) i)(m, aH)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aI = 255
	if k&aI != g&aI {
		goto i
	}
	if es == ew {
		goto q
	}
i:
	aJ = 7801
	aK = *I(p.Add(a, v(u(l0))+32))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 172, 4)))
	eA = m.T0[ez].(func(*base.Module, i) i)(m, aK)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		b = aJ
		goto b
	}
	aL = *I(p.Add(a, v(u(l0))+32))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 84, 4)))
	eE = m.T0[eD].(func(*base.Module, i) i)(m, aL)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		b = aJ
		goto b
	}
	aM = *I(p.Add(a, v(u(l0))+32))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(eG)), 84, 4)))
	eI = m.T0[eH].(func(*base.Module, i) i)(m, aM)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == 2 {
		goto r
	}
	aN = 7797
s:
	return aN
g:
	Y = *I(p.Add(a, v(u(l0))+28))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 168, 4)))
	cr = m.T0[cq].(func(*base.Module, i) i)(m, Y)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 253 {
		goto e
	}
	Z = *I(p.Add(a, v(u(l0))+28))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 316, 4)))
	cv = m.T0[cu].(func(*base.Module, i) i)(m, Z)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto e
	}
	aa = *I(p.Add(a, v(u(l0))+32))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 168, 4)))
	cz = m.T0[cy].(func(*base.Module, i) i)(m, aa)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 15 {
		goto e
	}
	ab = *I(p.Add(a, v(u(l0))+32))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 316, 4)))
	cD = m.T0[cC].(func(*base.Module, i) i)(m, ab)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto e
	}
	return 7798
h:
	W = *I(p.Add(a, v(u(l0))+32))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 84, 4)))
	cj = m.T0[ci].(func(*base.Module, i) i)(m, W)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 2 {
		b = f
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+32))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 84, 4)))
	cn = m.T0[cm].(func(*base.Module, i) i)(m, X)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 1 {
		goto g
	}
	return 7797
e:
	ac = *I(p.Add(a, v(u(l0))+32))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 172, 4)))
	cH = m.T0[cG].(func(*base.Module, i) i)(m, ac)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+28))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 172, 4)))
	cL = m.T0[cK].(func(*base.Module, i) i)(m, ad)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cH != cL {
		goto f
	}
	ae = *I(p.Add(a, v(u(l0))+32))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 208, 4)))
	cP = m.T0[cO].(func(*base.Module, i) i)(m, ae)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+28))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 208, 4)))
	cT = m.T0[cS].(func(*base.Module, i) i)(m, af)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ag = 255
	if k&ag != g&ag {
		goto f
	}
	if cP != cT {
		goto f
	}
	cV = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV)), 1434, 2))))
	if cV&896 == 0 {
		goto t
	}
	ah = *I(p.Add(a, v(u(l0))+32))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 168, 4)))
	cY = m.T0[cX].(func(*base.Module, i) i)(m, ah)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 10 {
		goto f
	}
t:
	ai = *I(p.Add(a, v(u(l0))+32))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 168, 4)))
	c2 = m.T0[c1].(func(*base.Module, i) i)(m, ai)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 12 {
		goto u
	}
f:
	aj = *I(p.Add(a, v(u(l0))+28))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 172, 4)))
	c6 = m.T0[c5].(func(*base.Module, i) i)(m, aj)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 247 {
		goto v
	}
	ak = *I(p.Add(a, v(u(l0))+28))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 172, 4)))
	da = m.T0[c9].(func(*base.Module, i) i)(m, ak)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 248 {
		goto d
	}
v:
	al = *I(p.Add(a, v(u(l0))+32))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 84, 4)))
	de = m.T0[dd].(func(*base.Module, i) i)(m, al)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		b = f
		goto b
	}
	goto d
u:
	am = *I(p.Add(a, v(u(l0))+32))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 172, 4)))
	di = m.T0[dh].(func(*base.Module, i) i)(m, am)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 247 {
		goto w
	}
	an = *I(p.Add(a, v(u(l0))+32))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 172, 4)))
	dm = m.T0[dl].(func(*base.Module, i) i)(m, an)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 248 {
		goto x
	}
w:
	ao = *I(p.Add(a, v(u(l0))+32))
	do = *I(p.Add(a, v(u(l0))+28))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 104, 4)))
	dr = m.T0[dq].(func(*base.Module, i, i) i)(m, ao, do)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 0 {
		goto c
	}
	ap = *I(p.Add(a, v(u(l0))+28))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 172, 4)))
	dv = m.T0[du].(func(*base.Module, i) i)(m, ap)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 247 {
		goto d
	}
	aq = *I(p.Add(a, v(u(l0))+32))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 172, 4)))
	dz = m.T0[dy].(func(*base.Module, i) i)(m, aq)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 247 {
		goto d
	}
	return 7799
x:
	ar = *I(p.Add(a, v(u(l0))+32))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 308, 4)))
	dD = m.T0[dC].(func(*base.Module, i) i)(m, ar)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+28))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 308, 4)))
	dH = m.T0[dG].(func(*base.Module, i) i)(m, as)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dD != dH {
		goto d
	}
	at = *I(p.Add(a, v(u(l0))+32))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 172, 4)))
	dL = m.T0[dK].(func(*base.Module, i) i)(m, at)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+32))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if dL != 15 {
		goto y
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 380, 4)))
	dO = m.T0[dN].(func(*base.Module, i) i)(m, s)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+28))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 380, 4)))
	dS = m.T0[dR].(func(*base.Module, i) i)(m, av)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dO == dS {
		goto z
	}
	aw = 7801
A:
	return aw
y:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 108, 4)))
	dV = m.T0[dU].(func(*base.Module, i) i)(m, s)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+28))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 108, 4)))
	dZ = m.T0[dY].(func(*base.Module, i) i)(m, ax)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if u(dZ) <= u(dV) {
		goto B
	}
	ay = *I(p.Add(a, v(u(l0))+28))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 308, 4)))
	d3 = m.T0[d2].(func(*base.Module, i) i)(m, ay)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 88, 4)))
	if d5 == 1 {
		goto C
	}
	az = 7803
D:
	return az
z:
	aw = 7800
	goto A
B:
	aA = *I(p.Add(a, v(u(l0))+32))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 108, 4)))
	d8 = m.T0[d7].(func(*base.Module, i) i)(m, aA)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+28))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 108, 4)))
	ec = m.T0[eb].(func(*base.Module, i) i)(m, aB)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if u(d8) <= u(ec) {
		goto c
	}
	aC = *I(p.Add(a, v(u(l0))+32))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 308, 4)))
	eg = m.T0[ef].(func(*base.Module, i) i)(m, aC)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 15060140 {
		goto E
	}
	aD = 7805
F:
	return aD
C:
	az = 7802
	goto D
E:
	aD = 7804
	goto F
q:
	aO = *I(p.Add(a, v(u(l0))+32))
	eK = *I(p.Add(a, v(u(l0))+28))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 104, 4)))
	eN = m.T0[eM].(func(*base.Module, i, i) i)(m, aO, eK)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		goto c
	}
	aP = *I(p.Add(a, v(u(l0))+32))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 172, 4)))
	eR = m.T0[eQ].(func(*base.Module, i) i)(m, aP)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR == 0 {
		goto d
	}
	aQ = *I(p.Add(a, v(u(l0))+32))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 84, 4)))
	eV = m.T0[eU].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV == 2 {
		goto G
	}
	aR = 7797
H:
	b = aR
	goto b
r:
	aN = 7794
	goto s
G:
	aR = 7794
	goto H
}
func Fn15081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, cC, c, cD, bh, cE, O, cF, au, bi, bj, cG, cH, av, aw, cI i
	var bk, bl, cJ, cK, bm, cL, X, e, d, ax, w, s, cM, cN, cO, Y i
	var bn, ay, cP, bo, bp, cQ, cR, cS, cT, P, cU, az, cV, bq, br, bs i
	var bt, Q, cW, cX, cY, aA, aB, cZ, bu, bv, aC, aD, aE, bw, bx, aF i
	var by, aG, aH, c0, c1, c2, c3, bz, c4, aI, x, bA, c5, c6, c7, aJ i
	var aK, c8, bB, bC, c9, da, db, dc, bD, bE, aL, bF, aM, aN, dd, n i
	var bG, Z, bH, bI, bJ, bK, R, de, df, bL, bM, bN, bO, aa, bP, bQ i
	var ab, aO, dg, y, bR, bS, dh, aP, bT, bU, di, bV, aQ, bW, aR, aS i
	var dj, aT, dk, aU, bX, bY, bZ, T, dl, dm, b0, aV, b1, ac, b2, b3 i
	var ad, aW, dn, z, b4, b5, do, aX, b6, b7, dp, b8, aY, b9, aZ, a0 i
	var dq, a1, dr, ca, cb, A, ae, ds, dt, du, V, cc, af, dv, dw, C i
	var dx, dy, cd, dz, dA, dB, dC, dD, dE, dF, dG, ce, cf, dH, dI, dJ i
	var dK, dL, dM, dN, dO, ag, D, cg, dP, dQ, a2, dR, a3, a4, f, E i
	var a5, F, o, G, dS, dT, dU, q, dV, ah, dW, ch, dX, ci, dY, ai i
	var dZ, cj, d0, ck, r, d1, aj, d2, cl, d3, cm, d4, ak, d5, cn, d6 i
	var co, d7, d8, H, t, d9, K, al, am, g, an, ea, L, cp, cq, eb i
	var N, cr, ao, ec, a6, ap, ed, a7, ee, a8, a9, aq, ef, ar, eg, ba i
	var cs, eh, ei, ej, ek, as, ct, bb, el, bc, cu, cv, W, em, en, eo i
	var ep, bd, be, bf, cw, cx, h, l, eq, er, es, et, cy, at, eu i
	var cz, ev, cA, ew, cB, ex, ey, ez, eA, eB j
	_, _, _, _, _, _, _, _ = dg, dn, dP, dW, dZ, d2, d5, d7
	bg = 0
	cC = m.G0
	c = cC - 288
	m.G0 = c
	Fn15082(m, c+260, l3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		cy = bg
		at = bg
		goto f
	}
	bh = 0
	cE = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	O = Fn15069(m, cE, c+260)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		h = bh
		l = bh
		goto a
	}
	if O != 0 {
		goto r
	}
	au = 0
	ag = au
	D = au
	cg = au
s:
	dP = Fn15086(m, l0, l2, l3, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		h = ag
		l = D
		goto a
	}
	a2 = 0
	dR = *I(p.Add(a, base.MemoryEA(m, 0, 17822320, 4)))
	a3 = dR + 8
	a4 = a2
	f = a2
	E = a2
g:
	a5 = a3
	F = a4
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if o != 0 {
		goto t
	}
	G = f
u:
	if G != F {
		goto v
	}
	if f == 0 {
		goto w
	}
	Fn9018(m, f, E-f)
	a = m.M
w:
	dS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 271, 1))))
	if -1 < dS {
		goto x
	}
	dT = *I(p.Add(a, v(u(c))+260))
	dU = *I(p.Add(a, v(u(c))+268))
	Fn9018(m, dT, dU&2147483647)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	Fn9018(m, D, ag-D)
	a = m.M
y:
	m.G0 = c + 288
	return cg & 1
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eu = i(m.ExcTag)
	eB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if at == 0 {
		goto z
	}
	Fn9018(m, at, cy-at)
	a = m.M
z:
	{
		m.ExcTag = u(eu)
		m.ExcVals[0] = v(eB)
		m.ExcPending = 1
	}
	return 0
a:
	eq = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	er = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 271, 1))))
	if -1 < er {
		goto A
	}
	es = *I(p.Add(a, v(u(c))+260))
	et = *I(p.Add(a, v(u(c))+268))
	Fn9018(m, es, et&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(eq)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	cy = h
	at = l
	goto f
r:
	bi = c + 244
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	av = cG + cH*272 + 24
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 48, 4)))
	if aw != 0 {
		goto B
	}
	cz = 0
C:
	*J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8))) = cz | base.I64_extend_i32_u(aw)
	ev = j(*U(p.Add(a, v(u(av))+4)))
	bk = *I(p.Add(a, u(av)))
	if bk != 0 {
		goto D
	}
	bl = 9359917
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 8))) = ev<<32 | base.I64_extend_i32_u(bl)
	cJ = *I(p.Add(a, v(u(bj))+12))
	cK = *I(p.Add(a, v(u(O))+20))
	bm = cJ + cK*272
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	X = 0
	e = X
	d = X
	ax = X
	w = cL
	s = X
i:
	if w == bm+4 {
		goto F
	}
	cM = *I(p.Add(a, k[5]))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 12, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	Y = cN + cO*272 + 24
	base.MemoryCopy(m, c+8, Y, i(232))
	bn = c + 272
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	if ay != 0 {
		goto G
	}
	cA = 0
H:
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = cA | base.I64_extend_i32_u(ay)
	ew = j(*U(p.Add(a, v(u(Y))+4)))
	bo = *I(p.Add(a, u(Y)))
	if bo != 0 {
		goto I
	}
	bp = 9359917
J:
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 8))) = ew<<32 | base.I64_extend_i32_u(bp)
	cQ = Fn16262(m, l0, l1, c+244, c+272, 0, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		h = e
		l = d
		goto a
	}
	cS = Fn16262(m, l0, l1, c+272, c+244, 0, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		h = e
		l = d
		goto a
	}
	if u(e) <= u(s) {
		goto K
	}
	base.MemoryCopy(m, s, c+8, i(232))
	aC = e
	aD = d
	aE = s + 232
L:
	bw = cQ | cS
	bx = *I(p.Add(a, v(u(w))+4))
	if bx == 0 {
		goto M
	}
	aF = bx
N:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if by != 0 {
		aF = by
		goto N
	}
	e = aC
	d = aD
	ax = bw
	w = aF
	s = aE
	goto i
B:
	cI = Fn9478(m, aw)
	a = m.M
	cz = base.I64_extend_i32_u(cI) << 32
	goto C
D:
	bl = bk
	goto E
F:
	c1 = *I(p.Add(a, k[5]))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 12, 4)))
	c3 = *I(p.Add(a, v(u(O))+20))
	bz = c2 + c3*272
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 12, 4)))
	aI = ax
	x = c4
j:
	if x == bz+16 {
		goto O
	}
	bA = c + 8
	c5 = *I(p.Add(a, k[5]))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 12, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	aJ = c6 + c7*272 + 24
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 48, 4)))
	if aK != 0 {
		goto P
	}
	cB = 0
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8))) = cB | base.I64_extend_i32_u(aK)
	ex = j(*U(p.Add(a, v(u(aJ))+4)))
	bB = *I(p.Add(a, u(aJ)))
	if bB != 0 {
		goto R
	}
	bC = 9359917
S:
	*J(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 8))) = ex<<32 | base.I64_extend_i32_u(bC)
	c9 = Fn16262(m, l0, l1, c+244, c+8, 0, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		h = e
		l = d
		goto a
	}
	db = Fn16262(m, l0, l1, c+8, c+244, 0, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		h = e
		l = d
		goto a
	}
	bD = c9 | db
	bE = *I(p.Add(a, v(u(x))+4))
	if bE == 0 {
		goto T
	}
	aL = bE
U:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if bF != 0 {
		aL = bF
		goto U
	}
	aI = bD
	x = aL
	goto j
G:
	cP = Fn9478(m, ay)
	a = m.M
	cA = base.I64_extend_i32_u(cP) << 32
	goto H
I:
	bp = bo
	goto J
K:
	P = s - d
	cU = base.I32_div_s(P, i(232))
	az = cU + 1
	if u(az) < 18512791 {
		goto V
	}
	Fn15084(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		h = e
		l = d
		goto a
	}
	goto c
V:
	bq = e - d
	br = base.I32_div_s(bq, i(232))
	bs = br << 1
	if u(az) < u(bs) {
		goto W
	}
	bt = az
X:
	if u(br) < 9256395 {
		goto Y
	}
	Q = 18512790
Z:
	if Q != 0 {
		goto aa
	}
	aA = 0
ab:
	aB = aA + P
	base.MemoryCopy(m, aB, c+8, i(232))
	cZ = base.I32_div_s(P, i(-232))
	bu = aB + cZ*232
	if P == 0 {
		goto ac
	}
	base.MemoryCopy(m, bu, d, P)
ac:
	bv = 232
	if d == 0 {
		goto ad
	}
	Fn9018(m, d, bq)
	a = m.M
ad:
	aC = aA + Q*bv
	aD = bu
	aE = aB + bv
	goto L
aa:
	if u(Q) < 18512791 {
		goto ae
	}
	Fn9770(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		h = e
		l = d
		goto a
	}
	goto c
W:
	bt = bs
	goto X
Y:
	Q = bt
	goto Z
ae:
	cX = Fn9012(m, Q*232)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		h = e
		l = d
		goto a
	}
	aA = cX
	goto ab
M:
	aG = w
af:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if base.B2i32(aG == c0) == 0 {
		aG = aH
		goto af
	}
	e = aC
	d = aD
	ax = bw
	w = aH
	s = aE
	goto i
O:
	n = *I(p.Add(a, k[5]))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	Z = *I(p.Add(a, v(u(O))+20))
	bH = Z * 272
	bI = bG + bH
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	bK = bI + 4
	if bJ == bK {
		aU = bG
		goto ag
	}
	R = bJ
ah:
	de = *I(p.Add(a, v(u(n))+12))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	bL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bL
	*I(p.Add(a, v(u(c))+8)) = Z
	bM = de + df*272
	bN = bM + 12
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 4)))
	if bO == bL {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	bP = bM + 16
	bQ = bP
	ab = bO
ai:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	dg = base.B2i32(u(aO) < u(aa))
	if u(aO) < u(aa) {
		goto aj
	}
	y = ab
ak:
	if u(aO) < u(aa) {
		goto al
	}
	bR = 0
am:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ab+bR)), 0, 4)))
	if bS != 0 {
		bQ = y
		ab = bS
		goto ai
	}
	if y == bP {
		goto d
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if u(aa) < u(dh) {
		goto d
	}
	Fn15070(m, bN, y)
	a = m.M
	Fn9018(m, y, 24)
	a = m.M
d:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4))) = bU
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4))) = bT
	di = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, v(u(n))+8)) = di + -1
	Fn9018(m, aP, 24)
	a = m.M
	bV = *I(p.Add(a, v(u(R))+4))
	if bV == 0 {
		goto an
	}
	aQ = bV
ao:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if bW != 0 {
		aQ = bW
		goto ao
	}
	aT = aQ
ap:
	if aT != bK {
		R = aT
		goto ah
	}
	dk = *I(p.Add(a, v(u(n))+12))
	aU = dk
ag:
	bX = aU + bH
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 12, 4)))
	bZ = bX + 16
	if bY == bZ {
		ca = aU
		goto aq
	}
	T = bY
ar:
	dl = *I(p.Add(a, v(u(n))+12))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	b0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b0
	*I(p.Add(a, v(u(c))+8)) = Z
	aV = dl + dm*272
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	if b1 == b0 {
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	b2 = aV + 4
	b3 = b2
	ad = b1
as:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	dn = base.B2i32(u(aW) < u(ac))
	if u(aW) < u(ac) {
		goto at
	}
	z = ad
au:
	if u(aW) < u(ac) {
		goto av
	}
	b4 = 0
aw:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad+b4)), 0, 4)))
	if b5 != 0 {
		b3 = z
		ad = b5
		goto as
	}
	if z == b2 {
		goto e
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	if u(ac) < u(do) {
		goto e
	}
	Fn15070(m, aV, z)
	a = m.M
	Fn9018(m, z, 24)
	a = m.M
e:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b6)), 4, 4))) = b7
	*I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4))) = b6
	dp = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, v(u(n))+8)) = dp + -1
	Fn9018(m, aX, 24)
	a = m.M
	b8 = *I(p.Add(a, v(u(T))+4))
	if b8 == 0 {
		goto ax
	}
	aY = b8
ay:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	if b9 != 0 {
		aY = b9
		goto ay
	}
	a1 = aY
az:
	if a1 != bZ {
		T = a1
		goto ar
	}
	dr = *I(p.Add(a, v(u(n))+12))
	ca = dr
aq:
	cb = Z * 272
	A = ca + cb
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if ae == 0 {
		goto aA
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	Fn15085(m, A, ds)
	a = m.M
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	Fn15085(m, A, dt)
	a = m.M
	Fn9018(m, ae, 24)
	a = m.M
aA:
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 8))) = 0
	*I(p.Add(a, u(A))) = A + 4
	du = *I(p.Add(a, v(u(n))+12))
	V = du + cb
	cc = V + 12
	af = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if af == 0 {
		goto aB
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn15085(m, cc, dv)
	a = m.M
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	Fn15085(m, cc, dw)
	a = m.M
	Fn9018(m, af, 24)
	a = m.M
aB:
	*I(p.Add(a, v(u(V))+12)) = V + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8))) = 0
	C = d
aC:
	if C == s {
		ag = e
		D = d
		cg = aI
		goto s
	}
	dx = *I(p.Add(a, k[6]))
	Fn15072(m, c+8, C)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		h = e
		l = d
		goto a
	}
	cd = Fn15069(m, dx, c+8)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto aD
	}
	dE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < dE {
		goto aE
	}
	dF = *I(p.Add(a, v(u(c))+8))
	dG = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, dF, dG&2147483647)
	a = m.M
aE:
	if cd == 0 {
		goto aF
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ce != 0 {
		goto aG
	}
	cf = 9359917
aH:
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	dI = Fn15790(m, cf, dH, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		h = e
		l = d
		goto a
	}
	dK = 0
	dL = *I(p.Add(a, k[5]))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 12, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 20, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(dM+dN*272)), 20, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(dI)), 126, 1))) = b(base.B2i32(dO != dK))
aF:
	C = C + 232
	goto aC
P:
	c8 = Fn9478(m, aK)
	a = m.M
	cB = base.I64_extend_i32_u(c8) << 32
	goto Q
R:
	bC = bB
	goto S
T:
	aM = x
aI:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if base.B2i32(aM == dd) == 0 {
		aM = aN
		goto aI
	}
	aI = bD
	x = aN
	goto j
aj:
	y = bQ
	goto ak
al:
	bR = 4
	goto am
an:
	aR = R
aJ:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if aR != dj {
		aR = aS
		goto aJ
	}
	aT = aS
	goto ap
at:
	z = b3
	goto au
av:
	b4 = 4
	goto aw
ax:
	aZ = T
aK:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if aZ != dq {
		aZ = a0
		goto aK
	}
	a1 = a0
	goto az
aD:
	dA = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < dB {
		goto aL
	}
	dC = *I(p.Add(a, v(u(c))+8))
	dD = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, dC, dD&2147483647)
	a = m.M
aL:
	{
		m.ExcTag = u(dA)
		m.ExcVals[0] = v(ey)
		m.ExcPending = 1
	}
	h = e
	l = d
	goto a
aG:
	cf = ce
	goto aH
k:
	be = bd + as
	*I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4))) = o
	bf = be - ct<<2
	if as == 0 {
		goto aM
	}
	base.MemoryCopy(m, bf, f, as)
aM:
	cw = be + 4
	cx = bd + W<<2
	if f == 0 {
		a3 = o
		a4 = cw
		f = bf
		E = cx
		goto g
	}
	Fn9018(m, f, bc)
	a = m.M
	a3 = o
	a4 = cw
	f = bf
	E = cx
	goto g
b:
	ep = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto aN
	}
	Fn9018(m, f, E-f)
	a = m.M
aN:
	{
		m.ExcTag = u(ep)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	h = ag
	l = D
	goto a
aO:
	as = F - f
	ct = as >> 2
	bb = ct + 1
	if u(bb) < 1073741824 {
		goto aP
	}
	Fn15088(m)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	goto c
t:
	ej = Fn15067(m, o+44, l3)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	if ej == 0 {
		a5 = o
		goto h
	}
	if u(E) <= u(F) {
		goto aO
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = o
	a5 = o
	F = F + 4
	goto h
v:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 31, 1))))
	dW = base.B2i32(ah < 0)
	if ah < 0 {
		goto aQ
	}
	ch = ah
aR:
	dX = *I(p.Add(a, v(u(q))+20))
	if ah < 0 {
		goto aS
	}
	ci = q + 20
aT:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.I64_extend_i32_u(ch)<<32 | base.I64_extend_i32_u(ci)
	dY = *I(p.Add(a, v(u(q))+12))
	ai = i(*S(p.Add(a, v(u(q))+19)))
	dZ = base.B2i32(ai < 0)
	if ai < 0 {
		goto aU
	}
	cj = ai
aV:
	d0 = *I(p.Add(a, v(u(q))+8))
	if ai < 0 {
		goto aW
	}
	ck = q + 8
aX:
	*J(p.Add(a, v(u(c))+8)) = base.I64_extend_i32_u(cj)<<32 | base.I64_extend_i32_u(ck)
	r = *I(p.Add(a, u(G)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 67, 1))))
	d2 = base.B2i32(aj < 0)
	if aj < 0 {
		goto aY
	}
	cl = aj
aZ:
	d3 = *I(p.Add(a, v(u(r))+56))
	if aj < 0 {
		goto a0
	}
	cm = r + 56
a1:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 8))) = base.I64_extend_i32_u(cl)<<32 | base.I64_extend_i32_u(cm)
	d4 = *I(p.Add(a, v(u(r))+48))
	ak = i(*S(p.Add(a, v(u(r))+55)))
	d5 = base.B2i32(ak < 0)
	if ak < 0 {
		goto a2
	}
	cn = ak
a3:
	d6 = *I(p.Add(a, v(u(r))+44))
	if ak < 0 {
		goto a4
	}
	co = r + 44
a5:
	*J(p.Add(a, v(u(c))+272)) = base.I64_extend_i32_u(cn)<<32 | base.I64_extend_i32_u(co)
	d7 = Fn16263(m, l0, l2, c+8, c+272, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	H = *I(p.Add(a, k[7]))
	t = *I(p.Add(a, u(G)))
	d9 = m.G0
	K = d9 - 16
	m.G0 = K
	al = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	am = *I(p.Add(a, u(t)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	an = base.I32_popcnt(g)
	if 1 < u(an) {
		goto a6
	}
	L = (g + -1) & al
l:
	cp = *I(p.Add(a, u(H)))
	cq = cp + L<<2
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 4)))
	N = eb
a7:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if cr != t {
		N = cr
		goto a7
	}
	if N == H+8 {
		goto a8
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if 1 < u(an) {
		goto a9
	}
	a6 = ao & (g + -1)
m:
	if a6 == L {
		a8 = am
		goto ba
	}
a8:
	if am == 0 {
		goto bb
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if 1 < u(an) {
		goto bc
	}
	a7 = ap & (g + -1)
n:
	if a7 == L {
		a9 = am
		goto o
	}
bb:
	*I(p.Add(a, u(cq))) = 0
	ee = *I(p.Add(a, u(t)))
	a8 = ee
ba:
	if a8 != 0 {
		a9 = a8
		goto o
	}
	ba = 0
p:
	*I(p.Add(a, u(N))) = ba
	cs = 0
	*I(p.Add(a, u(t))) = cs
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	*I(p.Add(a, v(u(H))+12)) = eh + -1
	ei = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))) = b(ei)
	*I(p.Add(a, v(u(K))+8)) = H
	*I(p.Add(a, v(u(K))+4)) = cs
	Fn15106(m, K+8, t)
	a = m.M
	m.G0 = K + 16
	G = G + 4
	goto u
aQ:
	ch = dV
	goto aR
aS:
	ci = dX
	goto aT
aU:
	cj = dY
	goto aV
aW:
	ck = d0
	goto aX
aY:
	cl = d1
	goto aZ
a0:
	cm = d3
	goto a1
a2:
	cn = d4
	goto a3
a4:
	co = d6
	goto a5
a6:
	if u(al) < u(g) {
		L = al
		goto l
	}
	ea = base.I32_rem_u_s(al, g)
	L = ea
	goto l
o:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	if 1 < u(an) {
		goto bd
	}
	ar = aq & (g + -1)
q:
	if ar == L {
		ba = a9
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cp+ar<<2)), 0, 4))) = N
	eg = *I(p.Add(a, u(t)))
	ba = eg
	goto p
a9:
	if u(ao) < u(g) {
		a6 = ao
		goto m
	}
	ec = base.I32_rem_u_s(ao, g)
	a6 = ec
	goto m
bc:
	if u(ap) < u(g) {
		a7 = ap
		goto n
	}
	ed = base.I32_rem_u_s(ap, g)
	a7 = ed
	goto n
bd:
	if u(aq) < u(g) {
		ar = aq
		goto q
	}
	ef = base.I32_rem_u_s(aq, g)
	ar = ef
	goto q
aP:
	bc = E - f
	cu = bc >> 1
	if u(bb) < u(cu) {
		goto be
	}
	cv = bb
bf:
	if u(bc) < 2147483644 {
		goto bg
	}
	W = 1073741823
bh:
	if W == 0 {
		bd = 0
		goto k
	}
	if u(W) < 1073741824 {
		goto bi
	}
	Fn9770(m)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto b
	}
	goto c
be:
	cv = cu
	goto bf
bg:
	W = cv
	goto bh
bi:
	en = Fn9012(m, W<<2)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto b
	}
	bd = en
	goto k
}
func Fn16149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, a5, c, H, a6, ae, af, a7, a8, ag, ah, ai, aj, a9, ba, bb i
	var bc, bd, be, ak, bf, al, bg, bh, bi, bj, am, an, f, K, r, s i
	var bk, bl, bm, bn, d, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ao, ap, bK, aq, ar i
	var bL, bM, bN, bO, e, bP, bQ, bR, bS, as, bT, bU, bV, bW, bX, bY i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, L, l, n, N, g, b8, b9 i
	var ca, cb, cc, at, cd, au, ce, av, cf, cg, ch, ci, cj, aw, ax, ay i
	var ck, cl, cm, az, cn, co, cp, O, P, t, aA, Q, cq, aB, cr, aC i
	var aD, cs, ct, cu, cv, cw, aE, cx, cy, cz, aF, cA, cB, cC, cD, cE i
	var w, aG, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aH, cP, cQ, cR i
	var cS, cT, cU, R, cV, cW, cX, h, cY, x, cZ, c0, c1, c2, aI, aJ i
	var aK, c3, c4, aL, aM, c5, c6, aN, T, aO, U, V, c7, c8, y, c9 i
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp i
	var dq, aP, W, X, z, dr, A, Y, aQ, ds, dt, du, dv, aR, dw, dx i
	var aS, C, o, aT, Z, dy, aU, dz, aa, aV, dA, dB, aW, D, dC, dD i
	var dE, dF, aX, dG, ab, E, q, aY, ac, dH, aZ, dI, ad, a0, dJ, a1 i
	var a2, F, dK, dL, dM, a3, dN, a4 i
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY j
	_, _, _, _, _, _ = a6, cb, cB, cD, cS, c5
	G = 0
	a5 = m.G0
	c = a5 - 12192
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12152, 1))) = b(G)
	*I(p.Add(a, v(u(c))+v(k[8]))) = G
	*I(p.Add(a, v(u(c))+v(k[9]))) = 15060140
	*J(p.Add(a, v(u(c))+v(k[10]))) = 0
	H = G
s:
	a6 = Fn12388(m, c+128+H)
	a = m.M
	ae = H + 1200
	if ae != 12000 {
		H = ae
		goto s
	}
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	af = c + 116
	*I(p.Add(a, v(u(c))+112)) = af
	*J(p.Add(a, v(u(c))+116)) = 0
	a7 = Fn16144(m, l0, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto i
	}
	if a7 != 0 {
		a1 = 1
		goto t
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4)))
	ah = 1
	*I(p.Add(a, v(u(l0))+1640)) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	*I(p.Add(a, v(u(l0))+v(k[11]))) = ah
	*I(p.Add(a, v(u(c))+108)) = 0
	*J(p.Add(a, v(u(c))+100)) = 0
	aj = Fn16234(m, l0, c+128, c+127)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if aj == 0 {
		goto u
	}
	ab = base.B2i32(aj != 1)
j:
	*I(p.Add(a, v(u(l0))+1640)) = ag
	if ai != 2 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+v(k[11]))) = 2
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12156, 4))) = c + 100
	a4 = c + i(k[12])
	E = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if q == 0 {
		goto w
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if q == aY {
		ad = q
		a0 = E
		goto x
	}
	ac = aY + -36
y:
	dH = Fn15513(m, ac)
	a = m.M
	if q != dH {
		ac = ac + -36
		goto y
	}
	aZ = *I(p.Add(a, u(a4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	ad = dI
	a0 = aZ
x:
	*I(p.Add(a, v(u(E))+4)) = q
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	Fn9018(m, ad, dJ-ad)
	a = m.M
w:
	a1 = ab
t:
	a2 = c + 112
	F = *I(p.Add(a, v(u(c))+116))
	if F == 0 {
		goto z
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn15163(m, a2, dK)
	a = m.M
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	Fn15163(m, a2, dL)
	a = m.M
	Fn9018(m, F, 20)
	a = m.M
z:
	dM = i(*B(p.Add(a, v(u(c))+v(k[13]))))
	if dM != 1 {
		goto A
	}
	a3 = 0
	*I(p.Add(a, v(u(c))+v(k[8]))) = a3
	*B(p.Add(a, v(u(c))+v(k[13]))) = b(a3)
	dN = *I(p.Add(a, v(u(c))+v(k[10])))
	Fn9058(m, dN)
	a = m.M
A:
	m.G0 = c + 12192
	return a1
k:
	*J(p.Add(a, v(u(l0))+1432)) = dO
	ab = A
	goto j
B:
	dE = i(m.ExcTag)
	dY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12152, 1))))
	if dF != 1 {
		goto C
	}
	aX = 0
	*I(p.Add(a, v(u(c))+v(k[8]))) = aX
	*B(p.Add(a, v(u(c))+v(k[13]))) = b(aX)
	dG = *I(p.Add(a, v(u(c))+v(k[10])))
	Fn9058(m, dG)
	a = m.M
C:
	{
		m.ExcTag = u(dE)
		m.ExcVals[0] = v(dY)
		m.ExcPending = 1
	}
	return 0
i:
	dB = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = c + 112
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if D == 0 {
		goto D
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn15163(m, aW, dC)
	a = m.M
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn15163(m, aW, dD)
	a = m.M
	Fn9018(m, D, 20)
	a = m.M
D:
	{
		m.ExcTag = u(dB)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
	goto B
b:
	dx = i(m.ExcTag)
	dW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = ag
	if ai != 2 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = c + 100
	aS = c + 76
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if o == 0 {
		goto F
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if o == aT {
		aa = o
		aV = C
		goto G
	}
	Z = aT + -36
H:
	dy = Fn15513(m, Z)
	a = m.M
	if o != dy {
		Z = Z + -36
		goto H
	}
	aU = *I(p.Add(a, u(aS)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aa = dz
	aV = aU
G:
	*I(p.Add(a, v(u(C))+4)) = o
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	Fn9018(m, aa, dA-aa)
	a = m.M
F:
	{
		m.ExcTag = u(dx)
		m.ExcVals[0] = v(dW)
		m.ExcPending = 1
	}
	goto i
u:
	ba = 0
	*B(p.Add(a, v(u(c))+96)) = b(ba)
	*I(p.Add(a, v(u(c))+92)) = 2
	*I(p.Add(a, v(u(c))+88)) = l0
	bb = Fn15792(m, c+88, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	if bb != 0 {
		goto I
	}
	Fn16220(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto e
	}
	A = 0
	Y = 0
l:
	aQ = 1
	ds = i(*B(p.Add(a, v(u(c))+96)))
	if ds != aQ {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12156, 4))) = 9969724
	dt = *I(p.Add(a, v(u(c))+88))
	Fn15035(m, dt+776, c+12156)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto K
	}
J:
	if Y == 0 {
		ab = aQ
		goto j
	}
	if A != 0 {
		goto k
	}
	aR = 0
	Fn16222(m, l0, 85, l1, aR, aR)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	goto k
m:
	z = *I(p.Add(a, v(u(c))+76))
	if z == 0 {
		A = W
		Y = X
		goto l
	}
	*I(p.Add(a, v(u(c))+80)) = z
	dr = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, z, dr-z)
	a = m.M
	A = W
	Y = X
	goto l
n:
	aP = 0
	W = aP
	X = aP
	goto m
L:
	df = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < df {
		goto M
	}
	dg = *I(p.Add(a, v(u(c))+48))
	dh = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, dg, dh&2147483647)
	a = m.M
M:
	di = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < di {
		goto N
	}
	dj = *I(p.Add(a, v(u(e))+24))
	dk = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
N:
	dl = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < dl {
		goto O
	}
	dm = *I(p.Add(a, v(u(e))+12))
	dn = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, dm, dn&2147483647)
	a = m.M
O:
	do = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < do {
		goto P
	}
	dp = *I(p.Add(a, u(e)))
	dq = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, dp, dq&2147483647)
	a = m.M
P:
	goto n
e:
	da = i(m.ExcTag)
	dV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))))
	if db != 1 {
		goto Q
	}
	*I(p.Add(a, v(u(c))+76)) = 9969724
	dc = *I(p.Add(a, v(u(c))+88))
	Fn15035(m, dc+776, c+76)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto R
	}
Q:
	{
		m.ExcTag = u(da)
		m.ExcVals[0] = v(dV)
		m.ExcPending = 1
	}
	goto b
I:
	*I(p.Add(a, v(u(c))+84)) = 0
	*J(p.Add(a, v(u(c))+76)) = 0
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+64)) = be
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+72)) = ak
	bf = *I(p.Add(a, v(u(l1))+4))
	if ak != 0 {
		goto S
	}
	al = c + 64
T:
	*I(p.Add(a, v(u(c))+68)) = al
	bg = Fn15059(m, l0, c+64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto U
	}
	Fn16220(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto n
S:
	al = bf
	goto T
a:
	c8 = i(m.ExcTag)
	dU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if y == 0 {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = y
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	Fn9018(m, y, c9-y)
	a = m.M
V:
	{
		m.ExcTag = u(c8)
		m.ExcVals[0] = v(dU)
		m.ExcPending = 1
	}
	goto e
U:
	Fn15062(m, c+100)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	am = l1
W:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if f == 0 {
		goto X
	}
	K = *I(p.Add(a, v(u(c))+100))
	r = *I(p.Add(a, v(u(c))+104))
	if K == r {
		aq = K
		ar = r
		goto Y
	}
	s = K
Z:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	d = Fn15509(m, c+12156, bk, bl, bm, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn15110(m, s, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto aa
	}
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bB {
		goto ab
	}
	bC = *I(p.Add(a, v(u(d))+24))
	bD = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
ab:
	bE = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bE {
		goto ac
	}
	bF = *I(p.Add(a, v(u(d))+12))
	bG = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
ac:
	bH = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bH {
		goto ad
	}
	bI = *I(p.Add(a, u(d)))
	bJ = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
ad:
	if bp != 0 {
		ap = s
		goto ae
	}
	ao = s + 36
	if ao != r {
		s = ao
		goto Z
	}
	ap = r
ae:
	bK = *I(p.Add(a, v(u(c))+104))
	aq = ap
	ar = bK
Y:
	if aq == ar {
		am = an
		goto W
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	e = Fn15509(m, c+12156, bL, bM, bN, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	Fn15514(m, e, c+48)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto f
	}
	bR = *I(p.Add(a, v(u(c))+48))
	bS = i(*S(p.Add(a, v(u(c))+59)))
	if bS < 0 {
		goto af
	}
	as = c + 48
ag:
	*I(p.Add(a, v(u(c))+32)) = as
	Fn52178(m, 3628, 0, c+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto f
	}
	Fn16220(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto f
	}
	goto L
X:
	dR = *J(p.Add(a, v(u(l0))+1432))
	*J(p.Add(a, v(u(l0))+1432)) = dR & -2147483649
	L = 0
	l = l1
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(c))+v(k[14]))) = N
	if N == 0 {
		av = L
		goto ah
	}
	g = Fn26123(m, l0, N)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if g == 0 {
		L = 1
		l = n
		goto c
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ca = *I(p.Add(a, u(g)))
	cb = Fn15843(m, b9, ca, c+76)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	at = c + 12132
	Fn15158(m, c+12156, c+112, at, at)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	au = Fn16145(m, l0, c+128, 1, g, 0, l3)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if 0 < au {
		l = n
		goto c
	}
	if 0 <= au {
		goto ai
	}
	av = 1
ah:
	Fn15799(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15782(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 17821836
	ci = *I(p.Add(a, base.MemoryEA(m, 17821836, 20, 4)))
	if ci == 0 {
		goto aj
	}
	cj = *I(p.Add(a, k[15]))
	Fn15744(m, ch, cj)
	a = m.M
	aw = 0
	*I(p.Add(a, k[15])) = aw
	ax = *I(p.Add(a, k[16]))
	if ax == aw {
		goto o
	}
	ay = ax << 2
	if ay == 0 {
		goto o
	}
	ck = *I(p.Add(a, k[17]))
	base.MemoryFill(m, ck, i(0), ay)
o:
	*I(p.Add(a, k[18])) = 0
aj:
	if av == 0 {
		goto g
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 72, 4)))
	if cm != 3 {
		goto ak
	}
g:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 72, 4)))
	if cR == 3 {
		goto al
	}
	cS = Fn16264(m, l0, c+7328)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
al:
	cU = i(*B(p.Add(a, v(u(c))+127)))
	R = 0
	cV = Fn16223(m, l0, cU, R, R, R, 1, c+76)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *I(p.Add(a, v(u(c))+112))
	h = cX
p:
	if h != af {
		goto am
	}
	W = cV
	X = 1
	goto m
aa:
	br = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bs {
		goto an
	}
	bt = *I(p.Add(a, v(u(d))+24))
	bu = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bt, bu&2147483647)
	a = m.M
an:
	bv = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bv {
		goto ao
	}
	bw = *I(p.Add(a, v(u(d))+12))
	bx = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
ao:
	by = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < by {
		goto ap
	}
	bz = *I(p.Add(a, u(d)))
	bA = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
ap:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto a
f:
	bV = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < bW {
		goto aq
	}
	bX = *I(p.Add(a, v(u(c))+48))
	bY = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bX, bY&2147483647)
	a = m.M
aq:
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < bZ {
		goto ar
	}
	b0 = *I(p.Add(a, v(u(e))+24))
	b1 = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
ar:
	b2 = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < b2 {
		goto as
	}
	b3 = *I(p.Add(a, v(u(e))+12))
	b4 = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
as:
	b5 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < b5 {
		goto at
	}
	b6 = *I(p.Add(a, u(e)))
	b7 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
at:
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	goto a
af:
	as = bR
	goto ag
au:
	cO = i(*B(p.Add(a, v(u(c))+v(k[19]))))
	if cO != 1 {
		goto av
	}
	aH = 0
	*I(p.Add(a, v(u(c))+v(k[20]))) = aH
	*B(p.Add(a, v(u(c))+v(k[19]))) = b(aH)
	cP = *I(p.Add(a, v(u(c))+v(k[12])))
	Fn9058(m, cP)
	a = m.M
av:
	l = n
	goto c
ak:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12172, 1))) = b(aF)
	*I(p.Add(a, v(u(c))+v(k[20]))) = aF
	*I(p.Add(a, v(u(c))+v(k[21]))) = 15060140
	*J(p.Add(a, v(u(c))+v(k[12]))) = 0
	cA = *I(p.Add(a, v(u(l0))+v(k[22])))
	if cA != 143 {
		goto aw
	}
	cB = Fn28764(m, c+12156, 932079, 9)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto d
	}
ax:
	w = *I(p.Add(a, v(u(c))+v(k[12])))
	if w == 0 {
		goto q
	}
	aG = *I(p.Add(a, v(u(c))+v(k[23])))
	cF = *I(p.Add(a, v(u(c))+v(k[20])))
	if u(cF) <= u(aG) {
		goto q
	}
	cG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+aG)), 0, 1))) = b(cG)
q:
	cH = Fn11009(m, c+12136)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = cH
	*I(p.Add(a, u(c))) = w
	Fn52178(m, 1396, 0, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto d
	}
	cN = i(*B(p.Add(a, v(u(c))+v(k[19]))))
	if cN != 1 {
		goto g
	}
	Fn9058(m, w)
	a = m.M
	goto g
ai:
	if l2 == 0 {
		goto ay
	}
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12172, 1))) = b(az)
	*I(p.Add(a, v(u(c))+v(k[20]))) = az
	*I(p.Add(a, v(u(c))+v(k[21]))) = 15060140
	*J(p.Add(a, v(u(c))+v(k[12]))) = 0
	Fn16127(m, l0, c+12156, g, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto h
	}
	co = *I(p.Add(a, v(u(l0))+1756))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 52, 4)))
	O = 3162
	P = 0
	t = -40
az:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[24]))), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[25]))), 0, 4)))
	if O < Q {
		goto r
	}
	if aA+Q <= O {
		goto r
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 4, 4)))
	aB = 2
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq+(O-Q)<<(uint(aB)%32)+P<<(uint(aB)%32))), 0, 4)))
	aD = cr
aA:
	cs = Fn11009(m, c+12156)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+16)) = cs
	Fn25222(m, l0, 0, 3162, aD, c+16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto h
	}
	goto au
ay:
	cy = *I(p.Add(a, v(u(c))+v(k[26])))
	Fn16127(m, l0, c+12136, g, base.B2i32(cy != 0))
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	L = 1
	l = n
	goto c
h:
	cv = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12172, 1))))
	if cw != 1 {
		goto aB
	}
	aE = 0
	*I(p.Add(a, v(u(c))+v(k[20]))) = aE
	*B(p.Add(a, v(u(c))+v(k[19]))) = b(aE)
	cx = *I(p.Add(a, v(u(c))+v(k[12])))
	Fn9058(m, cx)
	a = m.M
aB:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
	goto a
aC:
	aD = 433701
	goto aA
r:
	aC = t + 4
	if aC != 0 {
		P = aA + P
		t = aC
		goto az
	}
	goto aC
d:
	cK = i(m.ExcTag)
	dT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12172, 1))))
	if cL != 1 {
		goto aD
	}
	cM = *I(p.Add(a, v(u(c))+v(k[12])))
	Fn9058(m, cM)
	a = m.M
aD:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(dT)
		m.ExcPending = 1
	}
	goto a
aw:
	cD = Fn28764(m, c+12156, 827930, 9)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto d
	}
	goto ax
am:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	x = Fn26123(m, l0, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if x == 0 {
		goto aE
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	c1 = *I(p.Add(a, v(u(l0))+v(k[27])))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 72, 4)))
	aI = *I(p.Add(a, v(u(x))+8))
	aJ = *I(p.Add(a, u(x)))
	aK = Fn15790(m, aI, aJ, 1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if aK != 0 {
		goto aF
	}
	aL = 0
aG:
	aM = 0
	c5 = Fn29149(m, l0, 16, 835856, base.B2i32(c2 == 3), aJ, aI, c0, aL&1, aM, aM)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
aE:
	aN = *I(p.Add(a, v(u(h))+4))
	if aN == 0 {
		goto aH
	}
	T = aN
aI:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if aO != 0 {
		T = aO
		goto aI
	}
	h = T
	goto p
aF:
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 126, 1))))
	aL = c4
	goto aG
aH:
	U = h
aJ:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if base.B2i32(U == c7) == 0 {
		U = V
		goto aJ
	}
	h = V
	goto p
R:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ba, c, bb, bc, o, bd, be, an, bf, bg, bh, bi, bj, E, bk, ao i
	var bl, U, bm, ap, bn, bo, bp, aq, bq, br, V, bs, bt, bu, W, bv i
	var ar, bw, bx, by, bz, d, bA, q, bB, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, r, bL, bM, bN, bO, bP, bQ, bR, bS, s, bT, bU, bV, bW i
	var bX, bY, bZ, b0, b1, b2, t, b3, b4, b5, b6, b7, b8, b9, ca, w i
	var cb, cc, cd, ce, cf, cg, ch, ci, x, cj, ck, cl, cm, cn, co, cp i
	var cq, y, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, z, cB, cC, cD i
	var cE, cF, cG, cH, cI, cJ, as, at, cK, cL, cM, cN, cO, cP, cQ, cR i
	var cS, cT, au, g, cU, cV, cW, cX, cY, cZ, c0, X, c1, c2, c3, av i
	var c4, c5, c6, c7, Y, c8, c9, F, da, db, aw, ax, ay, Z, dc, dd i
	var de, aa, df, dg, G, dh, di, az, aA, dj, dk, dl, dm, dn, ab, do i
	var dp, aB, ac, aC, k, K, f, ad, ae, A, dq, af, L, dr, N, ds i
	var dt, ag, du, dv, aD, aE, l, aF, e, dw, dx, aG, dy, dz, aH, aI i
	var dA, dB, aJ, dC, dD, dE, dF, ah, dG, aK, aL, O, dH, dI, aM, dJ i
	var dK, dL, dM, ai, dN, dO, P, dP, dQ, aN, aO, aP, aj, dR, dS, dT i
	var ak, dU, dV, Q, dW, dX, aQ, aR, R, aS, dY, aT, aU, al, aV, dZ i
	var am, d0, d1, d2, n, d3, d4, d5, aW, aX, aY, C, d6, d7, aZ, d8 i
	var d9, ea, a0, eb, ec, a1, a2, ed, ee, ef, eg, eh, a3, a4, T, a5 i
	var ei, a6, a7, ej, ek, el, D, em, en i
	var eo, ep, eq, er, es, et, eu, ev, ew, a8, ex, a9, ey, ez j
	_, _, _, _, _, _, _ = bk, bM, b4, cC, dq, dY, ei
	ba = m.G0
	c = ba - 32
	m.G0 = c
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 76, 4)))
	o = m.T0[bc].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto e
	}
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if be < 0 {
		goto l
	}
	an = 8
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(o+an)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+an)), 0, 4))) = bf
	eo = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = eo
m:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	bk = base.B2i32(E < 0)
	if E < 0 {
		goto n
	}
	ao = E
o:
	if ao == 0 {
		goto p
	}
	bl = *I(p.Add(a, u(c)))
	if E < 0 {
		goto q
	}
	U = c
r:
	bm = Fn9478(m, U)
	a = m.M
	ap = Fn52155(m, l1, U, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4))) = ap
	if ap == 0 {
		goto b
	}
p:
	bo = *I(p.Add(a, u(l4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo+-48)), 0, 4)))
	aq = l4 + bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 20, 4)))
	V = m.T0[br].(func(*base.Module, i) i)(m, aq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if bu < 0 {
		goto s
	}
	W = V
t:
	bv = Fn9478(m, W)
	a = m.M
	ar = Fn52155(m, l1, W, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4))) = ar
	if ar == 0 {
		goto b
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 68, 4))) = bx
	by = *I(p.Add(a, u(l4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 84, 4)))
	d = m.T0[bz].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	q = Fn11138(m, c+20, 101519)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 40, 4)))
	bE = m.T0[bD].(func(*base.Module, i, i) i)(m, d, q)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto u
	}
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bJ {
		goto v
	}
	bK = *I(p.Add(a, u(q)))
	Fn9058(m, bK)
	a = m.M
v:
	if bE == 0 {
		goto f
	}
	r = Fn11138(m, c+20, 101519)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn46407(m, d, r, l3+24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto w
	}
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bR {
		goto f
	}
	bS = *I(p.Add(a, u(r)))
	Fn9058(m, bS)
	a = m.M
f:
	s = Fn11138(m, c+20, 101559)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, u(d)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 40, 4)))
	bW = m.T0[bV].(func(*base.Module, i, i) i)(m, d, s)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto x
	}
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < b1 {
		goto y
	}
	b2 = *I(p.Add(a, u(s)))
	Fn9058(m, b2)
	a = m.M
y:
	if bW == 0 {
		goto g
	}
	t = Fn11138(m, c+20, 101559)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn46407(m, d, t, l3+32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto z
	}
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < b9 {
		goto g
	}
	ca = *I(p.Add(a, u(t)))
	Fn9058(m, ca)
	a = m.M
g:
	w = Fn11138(m, c+20, 404450)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn16362(m, l1, d, w)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto A
	}
	*I(p.Add(a, v(u(l3))+60)) = cc
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < ch {
		goto B
	}
	ci = *I(p.Add(a, u(w)))
	Fn9058(m, ci)
	a = m.M
B:
	x = Fn11138(m, c+20, 404434)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn16362(m, l1, d, x)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto C
	}
	*I(p.Add(a, v(u(l3))+64)) = ck
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < cp {
		goto D
	}
	cq = *I(p.Add(a, u(x)))
	Fn9058(m, cq)
	a = m.M
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 65535
	y = Fn11138(m, c+20, 454617)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, u(d)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 40, 4)))
	cu = m.T0[ct].(func(*base.Module, i, i) i)(m, d, y)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto E
	}
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < cz {
		goto F
	}
	cA = *I(p.Add(a, u(y)))
	Fn9058(m, cA)
	a = m.M
F:
	if cu == 0 {
		as = 65535
		goto G
	}
	z = Fn11138(m, c+20, 454617)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn46405(m, d, z, c+16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto H
	}
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < cH {
		goto I
	}
	cI = *I(p.Add(a, u(z)))
	Fn9058(m, cI)
	a = m.M
I:
	cJ = *I(p.Add(a, v(u(c))+16))
	as = cJ
G:
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 76, 2))) = h(as)
	at = Fn46385(m, l0, l4, l3+52, l1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if l5|at != 0 {
		D = at
		goto d
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 244, 4)))
	switch cL + -1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
c:
	D = 0
d:
	em = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < em {
		goto L
	}
	en = *I(p.Add(a, u(c)))
	Fn9058(m, en)
	a = m.M
L:
	m.G0 = c + 32
	return D
l:
	bg = *I(p.Add(a, u(o)))
	bh = *I(p.Add(a, v(u(o))+4))
	Fn16351(m, c, bg, bh)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		goto m
	}
e:
	return 0
b:
	D = 1
	goto d
a:
	ej = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ek = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ek {
		goto M
	}
	el = *I(p.Add(a, u(c)))
	Fn9058(m, el)
	a = m.M
M:
	{
		m.ExcTag = u(ej)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto e
n:
	ao = bj
	goto o
q:
	U = bl
	goto r
s:
	W = bt
	goto t
u:
	bG = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bH {
		goto N
	}
	bI = *I(p.Add(a, u(q)))
	Fn9058(m, bI)
	a = m.M
N:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(ep)
		m.ExcPending = 1
	}
	goto a
w:
	bO = i(m.ExcTag)
	eq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bP {
		goto O
	}
	bQ = *I(p.Add(a, u(r)))
	Fn9058(m, bQ)
	a = m.M
O:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(eq)
		m.ExcPending = 1
	}
	goto a
x:
	bY = i(m.ExcTag)
	er = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bZ {
		goto P
	}
	b0 = *I(p.Add(a, u(s)))
	Fn9058(m, b0)
	a = m.M
P:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(er)
		m.ExcPending = 1
	}
	goto a
z:
	b6 = i(m.ExcTag)
	es = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < b7 {
		goto Q
	}
	b8 = *I(p.Add(a, u(t)))
	Fn9058(m, b8)
	a = m.M
Q:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(es)
		m.ExcPending = 1
	}
	goto a
A:
	ce = i(m.ExcTag)
	et = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < cf {
		goto R
	}
	cg = *I(p.Add(a, u(w)))
	Fn9058(m, cg)
	a = m.M
R:
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(et)
		m.ExcPending = 1
	}
	goto a
C:
	cm = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < cn {
		goto S
	}
	co = *I(p.Add(a, u(x)))
	Fn9058(m, co)
	a = m.M
S:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto a
E:
	cw = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cx = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < cx {
		goto T
	}
	cy = *I(p.Add(a, u(y)))
	Fn9058(m, cy)
	a = m.M
T:
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto a
H:
	cE = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < cF {
		goto U
	}
	cG = *I(p.Add(a, u(z)))
	Fn9058(m, cG)
	a = m.M
U:
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto a
K:
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 308, 1))))
	if dj != 1 {
		goto V
	}
	dk = Fn16363(m, l1, l2, l3, l4)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != 0 {
		goto b
	}
	goto c
J:
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 308, 1))))
	if cM != 1 {
		goto W
	}
	cN = Fn16363(m, l1, l2, l3, l4)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto b
	}
	goto c
W:
	cP = *I(p.Add(a, u(l4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 136, 4)))
	cR = m.T0[cQ].(func(*base.Module, i) i)(m, l4)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	g = au + 4
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 44, 4)))
	cW = m.T0[cV].(func(*base.Module, i) i)(m, g)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		cY = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 80, 1))) = b(cY)
		goto c
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 36, 4)))
	X = m.T0[c0].(func(*base.Module, i) i)(m, g)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	if c3 < 0 {
		goto X
	}
	av = X
Y:
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if c4 != 45 {
		goto Z
	}
	c5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 79, 1))) = b(c5)
	c6 = *I(p.Add(a, u(g)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 36, 4)))
	Y = m.T0[c7].(func(*base.Module, i) i)(m, g)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = m.G0
	F = c9 - 16
	m.G0 = F
	da = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 11, 1))))
	if db < 0 {
		goto aa
	}
	aw = Y
ab:
	a8 = Fn65659(m, aw, 0, F+12)
	a = m.M
	ax = 1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if u(ay+-1) < 4294967294 {
		Z = ax
		goto h
	}
	if -1 < a8 {
		goto ac
	}
	if ay == 0 {
		Z = ax
		goto h
	}
ac:
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+40)), 0, 8))) = a8
	Z = 0
h:
	m.G0 = F + 16
	if Z != 0 {
		goto b
	}
	goto c
Z:
	dc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 79, 1))) = b(dc)
	dd = *I(p.Add(a, u(g)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 36, 4)))
	aa = m.T0[de].(func(*base.Module, i) i)(m, g)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = m.G0
	G = dg - 16
	m.G0 = G
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	di = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	if di < 0 {
		goto ad
	}
	az = aa
ae:
	ex = Fn65659(m, az, 0, G+12)
	a = m.M
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if aA != 0 {
		goto af
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3+40)), 0, 8))) = ex
af:
	m.G0 = G + 16
	if aA != 0 {
		goto b
	}
	goto c
X:
	av = c2
	goto Y
aa:
	aw = da
	goto ab
ad:
	az = dh
	goto ae
V:
	dm = *I(p.Add(a, u(l4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 136, 4)))
	ab = m.T0[dn].(func(*base.Module, i) i)(m, l4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	aB = *I(p.Add(a, u(ab)))
	ac = 0
	aC = aB
	k = aB
	K = ac
	f = ac
	ad = ac
ag:
	if aC != dp {
		goto ah
	}
	ae = 1
	if f != K+ae {
		D = ae
		goto d
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 78, 1))))
	dq = base.B2i32(f == A)
	if f == A {
		N = 0
		goto i
	}
	af = (f - A) * 24
	L = Fn12210(m, l1, af)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if L == 0 {
		D = ae
		goto d
	}
	if af == 0 {
		N = L
		goto i
	}
	base.MemoryFill(m, L, i(0), af)
	N = L
i:
	ds = *I(p.Add(a, u(l4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 136, 4)))
	ag = m.T0[dt].(func(*base.Module, i) i)(m, l4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	aD = *I(p.Add(a, u(ag)))
	aE = aD
	l = aD
ai:
	if aE == dv {
		goto aj
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = aF + 4
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 36, 4)))
	aG = m.T0[dx].(func(*base.Module, i) i)(m, e)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(aG)), 11, 1))))
	if aH < 0 {
		goto ak
	}
	aI = aH
al:
	if aI == 0 {
		goto j
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 20, 4)))
	aJ = m.T0[dB].(func(*base.Module, i) i)(m, e)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = i(*B(p.Add(a, v(u(l3))+78)))
	dE = *I(p.Add(a, u(e)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 36, 4)))
	ah = m.T0[dF].(func(*base.Module, i) i)(m, e)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aK = 24
	aL = 0
	O = N + aJ*aK + (aL-dD&base.B2i32(u(ad) < u(aJ)))*aK
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	dI = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah)), 11, 1))))
	if dI < aL {
		goto am
	}
	aM = ah
an:
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if dJ != 45 {
		goto ao
	}
	dK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 13, 1))) = b(dK)
	dL = *I(p.Add(a, u(e)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 36, 4)))
	ai = m.T0[dM].(func(*base.Module, i) i)(m, e)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = m.G0
	P = dO - 16
	m.G0 = P
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	dQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 11, 1))))
	if dQ < 0 {
		goto ap
	}
	aN = ai
aq:
	a9 = Fn65659(m, aN, 0, P+12)
	a = m.M
	aO = 1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	if u(aP+-1) < 4294967294 {
		aj = aO
		goto k
	}
	if -1 < a9 {
		goto ar
	}
	if aP == 0 {
		aj = aO
		goto k
	}
ar:
	*J(p.Add(a, u(O))) = a9
	aj = 0
k:
	m.G0 = P + 16
	if aj != 0 {
		goto b
	}
j:
	R = *I(p.Add(a, v(u(ag))+4))
	aS = l + 4
	dY = base.B2i32(l == R)
	if l == R {
		goto as
	}
	aT = aS
at:
	if l == R {
		goto au
	}
	aU = aS
av:
	aE = aT
	l = aU
	goto ai
ah:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = aY + 4
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 20, 4)))
	aZ = m.T0[d7].(func(*base.Module, i) i)(m, C)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 36, 4)))
	a0 = m.T0[ea].(func(*base.Module, i) i)(m, C)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a0)), 11, 1))))
	if a1 < 0 {
		goto aw
	}
	a2 = a1
ax:
	if a2 != 0 {
		a3 = ad
		goto ay
	}
	ed = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 78, 1))) = b(ed)
	ee = *I(p.Add(a, u(C)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 20, 4)))
	eg = m.T0[ef].(func(*base.Module, i) i)(m, C)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	a3 = eg
ay:
	if u(aZ) < u(K) {
		goto az
	}
	a4 = aZ
aA:
	T = *I(p.Add(a, v(u(ab))+4))
	a5 = k + 4
	ei = base.B2i32(k == T)
	if k == T {
		goto aB
	}
	a6 = a5
aC:
	if k == T {
		goto aD
	}
	a7 = a5
aE:
	aC = a6
	k = a7
	K = a4
	f = f + 1
	ad = a3
	goto ag
aj:
	if f == A {
		goto c
	}
	al = N
	aV = A
aF:
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	am = *I(p.Add(a, v(u(l1))+4))
	if u(dZ-am) < 8 {
		goto aG
	}
	*I(p.Add(a, v(u(l1))+4)) = am + 8
	n = am
aH:
	if n != 0 {
		goto aI
	}
	d3 = *I(p.Add(a, v(u(l3))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 4))) = 0
	goto b
ak:
	aI = dz
	goto al
ao:
	dR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 13, 1))) = b(dR)
	dS = *I(p.Add(a, u(e)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 36, 4)))
	ak = m.T0[dT].(func(*base.Module, i) i)(m, e)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = m.G0
	Q = dV - 16
	m.G0 = Q
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	dX = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 11, 1))))
	if dX < 0 {
		goto aJ
	}
	aQ = ak
aK:
	ey = Fn65659(m, aQ, 0, Q+12)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	if aR != 0 {
		goto aL
	}
	*J(p.Add(a, u(O))) = ey
aL:
	m.G0 = Q + 16
	if aR != 0 {
		goto b
	}
	goto j
am:
	aM = dH
	goto an
ap:
	aN = dP
	goto aq
aJ:
	aQ = dW
	goto aK
as:
	aT = R
	goto at
au:
	aU = l
	goto av
aG:
	d0 = Fn52150(m, l1, 8)
	a = m.M
	d1 = m.ExcPending
	if d1 == 0 {
		n = d0
		goto aH
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = al
	d4 = *I(p.Add(a, v(u(l3))+16))
	*I(p.Add(a, v(u(l3))+16)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(d4)), 0, 4))) = n
	d5 = *I(p.Add(a, v(u(l3))+20))
	aW = 1
	*I(p.Add(a, v(u(l3))+20)) = d5 + aW
	aX = aV + aW
	if f != aX {
		al = al + 24
		aV = aX
		goto aF
	}
	goto c
aw:
	a2 = ec
	goto ax
az:
	a4 = K
	goto aA
aB:
	a6 = T
	goto aC
aD:
	a7 = k
	goto aE
}
func Fn18752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, c, x, as, d, at, e, X, Y, au, s, n, Z, aa, ab, av i
	var aw, ax, ay, az, aA, aB, o, aC, q, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, ac, y, aQ, aR, ad, aS, aT, z, aU, ae i
	var af, f, A, ag, C, ah, aV, aW, ai, aX, aY, D, aZ, a0, a1, g i
	var r, a2, E, a3, F, a4, G, a5, a6, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, K, bq, L, br i
	var N, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, O, bL, bM, P, bN, Q, bO, R, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aj i
	var T, b8, b9, ca, cb, cc, cd, ce, cf, cg, ak, V, ch, ci, cj, ck i
	var cl, cm, cn, co, cp, al, W, cq, cr, cs, ct, cu, cv, cw, cx, cy i
	var k, am, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, an i
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 i
	var c2, c3, c4, t, c5, c6, c7, c8, w, ao, c9, ap, aq, da, db, dc i
	var l, dd, de i
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du j
	var dv, dw, dx j
	_, _, _, _, _, _ = bo, c3, c7, c9, db, dd
	ar = m.G0
	c = ar - 992
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = x
	base.MemoryFill(m, c+448, i(0), i(40))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 488, 4))) = as
	*I(p.Add(a, v(u(x))+184)) = c + 444
	*J(p.Add(a, v(u(c))+436)) = 0
	base.MemoryFill(m, c+20, i(0), i(413))
	d = c + 40
	at = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(at)
	e = 0
o:
	X = d + e
	if e == 192 {
		goto p
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X+7)), 0, 1))) = b(Y)
	if Y != 0 {
		e = e + 1
		goto o
	}
q:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	s = 0
	n = e + 8
r:
	Z = d + n
	if s == 192 {
		goto s
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aa)
	ab = 1
	if aa != 0 {
		s = s + ab
		n = n + ab
		goto r
	}
t:
	aw = n + -5
	*H(p.Add(a, u(d))) = h(aw)
	ax = i(*H(p.Add(a, v(u(d))+2)))
	ay = n - ax + -8
	*H(p.Add(a, v(u(d))+4)) = h(ay)
	*I(p.Add(a, v(u(c))+440)) = 2094
	*I(p.Add(a, v(u(c))+436)) = 511465
	*I(p.Add(a, v(u(c))+36)) = 0
	*J(p.Add(a, v(u(c))+20)) = 4294967303
	df = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	az = Fn15017(m, l0+776, c+20, df)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		l = 1
		goto d
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	aB = *I(p.Add(a, v(u(l0))+1028))
	o = Fn11138(m, c+544, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	q = Fn11138(m, c+940, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
	aE = Fn46957(m, aB, o, q, c+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto u
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aM {
		goto v
	}
	aN = *I(p.Add(a, u(q)))
	Fn9058(m, aN)
	a = m.M
v:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aO {
		goto w
	}
	aP = *I(p.Add(a, u(o)))
	Fn9058(m, aP)
	a = m.M
w:
	ac = 0
	if aE != 0 {
		l = ac
		goto d
	}
	y = *I(p.Add(a, v(u(c))+16))
	if y == 0 {
		l = ac
		goto d
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+-148)), 0, 4)))
	ad = y + aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 112, 4)))
	z = m.T0[aT].(func(*base.Module, i) i)(m, ad)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	af = *I(p.Add(a, u(z)))
	f = af
	A = af
x:
	ag = base.B2i32(A != ae)
	if A == ae {
		l = ag
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if C != 0 {
		goto y
	}
	ah = 0
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+-48)), 0, 4)))
	ai = ah + aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 20, 4)))
	D = m.T0[aY].(func(*base.Module, i) i)(m, ai)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if a1 < 0 {
		goto A
	}
	g = D
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 988, 4))) = g
	r = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(c))+940)) = r
	base.MemoryFill(m, c+944, i(0), i(40))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, v(u(c))+984)) = a2
	*I(p.Add(a, v(u(r))+184)) = c + 940
	base.MemoryFill(m, c+544, i(0), i(393))
	E = Fn11138(m, c+532, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	F = Fn11138(m, c+520, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	G = Fn11138(m, c+508, g)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto h
	}
	Fn49205(m, E, F, G, c+544)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto C
	}
	bg = i(*S(p.Add(a, v(u(c))+519)))
	if -1 < bg {
		goto D
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, bh)
	a = m.M
D:
	bi = i(*S(p.Add(a, v(u(c))+531)))
	if -1 < bi {
		goto E
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, bj)
	a = m.M
E:
	bk = i(*S(p.Add(a, v(u(c))+543)))
	if -1 < bk {
		goto F
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, bl)
	a = m.M
F:
	bm = Fn18753(m, l0, c+544)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	if bm == 0 {
		goto G
	}
	bo = Fn46843(m, c+940)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	l = 1
d:
	dd = Fn46843(m, c+444)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto i
	}
	m.G0 = c + 992
	return l
b:
	da = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	db = Fn46843(m, c+444)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto i
	}
	{
		m.ExcTag = u(da)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
i:
	return 0
p:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X+7)), 0, 1))) = b(au)
	goto q
s:
	av = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(av)
	goto t
f:
	aJ = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aK {
		goto H
	}
	aL = *I(p.Add(a, u(o)))
	Fn9058(m, aL)
	a = m.M
H:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto b
u:
	aG = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aH {
		goto I
	}
	aI = *I(p.Add(a, u(q)))
	Fn9058(m, aI)
	a = m.M
I:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto f
y:
	ah = C + 32
	goto z
A:
	g = a0
	goto B
e:
	c5 = i(*S(p.Add(a, v(u(c))+543)))
	if -1 < c5 {
		goto J
	}
	c6 = *I(p.Add(a, v(u(c))+532))
	Fn9058(m, c6)
	a = m.M
J:
	c7 = Fn46843(m, c+940)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	if t != 0 {
		l = ag
		goto d
	}
	w = *I(p.Add(a, v(u(z))+4))
	ao = f + 4
	c9 = base.B2i32(f == w)
	if f == w {
		goto K
	}
	ap = ao
L:
	if f == w {
		goto M
	}
	aq = ao
N:
	f = aq
	A = ap
	goto x
j:
	t = 0
	goto e
c:
	c2 = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c3 = Fn46843(m, c+940)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	goto b
g:
	bd = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 543, 1))))
	if -1 < be {
		goto O
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, bf)
	a = m.M
O:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto c
h:
	ba = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 531, 1))))
	if -1 < bb {
		goto P
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, bc)
	a = m.M
P:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto g
C:
	a7 = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 519, 1))))
	if -1 < a8 {
		goto Q
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, a9)
	a = m.M
Q:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto h
G:
	K = Fn11138(m, c+520, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	L = Fn11138(m, c+508, l2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto k
	}
	N = Fn11138(m, c+496, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto l
	}
	Fn49204(m, c+532, K, L, N)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto R
	}
	bD = i(*S(p.Add(a, v(u(c))+507)))
	if -1 < bD {
		goto S
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Fn9058(m, bE)
	a = m.M
S:
	bF = i(*S(p.Add(a, v(u(c))+519)))
	if -1 < bF {
		goto T
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, bG)
	a = m.M
T:
	bH = i(*S(p.Add(a, v(u(c))+531)))
	if -1 < bH {
		goto U
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn9058(m, bI)
	a = m.M
U:
	*I(p.Add(a, v(u(c))+492)) = 0
	bJ = Fn46943(m, r, c+532, c+492)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	O = 1
	if bJ != 0 {
		t = O
		goto e
	}
	bL = *I(p.Add(a, v(u(c))+492))
	if bL != 0 {
		goto V
	}
	*I(p.Add(a, v(u(c))+508)) = 8
	Fn18729(m, c+520, l5, c+988, c+508)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto j
k:
	bA = i(m.ExcTag)
	dn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 531, 1))))
	if -1 < bB {
		goto W
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn9058(m, bC)
	a = m.M
W:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(dn)
		m.ExcPending = 1
	}
	goto c
l:
	bx = i(m.ExcTag)
	dm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 519, 1))))
	if -1 < by {
		goto X
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, bz)
	a = m.M
X:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(dm)
		m.ExcPending = 1
	}
	goto k
R:
	bu = i(m.ExcTag)
	dl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 507, 1))))
	if -1 < bv {
		goto Y
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	Fn9058(m, bw)
	a = m.M
Y:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(dl)
		m.ExcPending = 1
	}
	goto l
a:
	cZ = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 543, 1))))
	if -1 < c0 {
		goto Z
	}
	c1 = *I(p.Add(a, v(u(c))+532))
	Fn9058(m, c1)
	a = m.M
Z:
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto c
V:
	P = Fn11138(m, c+520, l3)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Q = Fn11138(m, c+508, l4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto m
	}
	R = Fn11138(m, c+496, g)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto n
	}
	Fn49205(m, P, Q, R, c+544)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto aa
	}
	b0 = i(*S(p.Add(a, v(u(c))+507)))
	if -1 < b0 {
		goto ab
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, b1)
	a = m.M
ab:
	b2 = i(*S(p.Add(a, v(u(c))+519)))
	if -1 < b2 {
		goto ac
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, b3)
	a = m.M
ac:
	b4 = i(*S(p.Add(a, v(u(c))+531)))
	if -1 < b4 {
		goto ad
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, b5)
	a = m.M
ad:
	b6 = Fn18753(m, l0, c+544)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		t = O
		goto e
	}
	aj = *I(p.Add(a, v(u(c))+492))
	T = Fn11138(m, c+520, l3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 40, 4)))
	m.T0[ca].(func(*base.Module, i, i))(m, aj, T)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto ae
	}
	cf = i(*S(p.Add(a, v(u(c))+531)))
	if -1 < cf {
		goto af
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, cg)
	a = m.M
af:
	ak = *I(p.Add(a, v(u(c))+492))
	V = Fn11138(m, c+520, l4)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 48, 4)))
	m.T0[cj].(func(*base.Module, i, i))(m, ak, V)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto ag
	}
	co = i(*S(p.Add(a, v(u(c))+531)))
	if -1 < co {
		goto ah
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Fn9058(m, cp)
	a = m.M
ah:
	al = *I(p.Add(a, v(u(c))+492))
	W = Fn11138(m, c+520, g)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 56, 4)))
	m.T0[cs].(func(*base.Module, i, i))(m, al, W)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto ai
	}
	cx = i(*S(p.Add(a, v(u(c))+531)))
	if -1 < cx {
		goto aj
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9058(m, cy)
	a = m.M
aj:
	k = *I(p.Add(a, v(u(c))+492))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(am+-48)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 36, 4)))
	cB = m.T0[cA].(func(*base.Module, i) i)(m, k)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, u(k)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 44, 4)))
	cF = m.T0[cE].(func(*base.Module, i) i)(m, k)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *I(p.Add(a, u(k)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 52, 4)))
	cJ = m.T0[cI].(func(*base.Module, i) i)(m, k)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn49204(m, c+520, cB, cF, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	an = k + cz
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 24, 4)))
	m.T0[cN].(func(*base.Module, i, i))(m, an, c+520)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto ak
	}
	cS = i(*S(p.Add(a, v(u(c))+531)))
	if -1 < cS {
		goto al
	}
	cT = *I(p.Add(a, v(u(c))+520))
	Fn9058(m, cT)
	a = m.M
al:
	cU = *I(p.Add(a, v(u(c))+492))
	cV = Fn46951(m, r, cU)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto am
	}
	*I(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = g
	Fn52178(m, 3625, 0, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	t = O
	goto e
m:
	bX = i(m.ExcTag)
	dq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 531, 1))))
	if -1 < bY {
		goto an
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, bZ)
	a = m.M
an:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(dq)
		m.ExcPending = 1
	}
	goto a
n:
	bU = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 519, 1))))
	if -1 < bV {
		goto ao
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, bW)
	a = m.M
ao:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(dp)
		m.ExcPending = 1
	}
	goto m
aa:
	bR = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 507, 1))))
	if -1 < bS {
		goto ap
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, bT)
	a = m.M
ap:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto n
ae:
	cc = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 531, 1))))
	if -1 < cd {
		goto aq
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, ce)
	a = m.M
aq:
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto a
ag:
	cl = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 531, 1))))
	if -1 < cm {
		goto ar
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Fn9058(m, cn)
	a = m.M
ar:
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto a
ai:
	cu = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 531, 1))))
	if -1 < cv {
		goto as
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9058(m, cw)
	a = m.M
as:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto a
ak:
	cP = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 531, 1))))
	if -1 < cQ {
		goto at
	}
	cR = *I(p.Add(a, v(u(c))+520))
	Fn9058(m, cR)
	a = m.M
at:
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto a
am:
	*I(p.Add(a, v(u(c))+508)) = 9
	Fn18729(m, c+520, l5, c+988, c+508)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto j
K:
	ap = w
	goto L
M:
	aq = f
	goto N
}
func Fn25794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, c, w, Q, be, as, bf, bg, bh, x, bi, bj, bk, bl, bm, k i
	var y, bn, at, bo, bp, bq, R, S, au, br, bs, av, z, bt, A, bu i
	var r, T, bv, bw, aw, ax, ay, U, V, bx, C, by, bz, E, bA, F i
	var bB, W, bC, X, az, aA, Y, g, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, G, bN, Z, bO, bP, bQ, e, bR, aB, bS, bT, aC, aD, bU i
	var aa, bV, bW, bX, bY, o, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aE i
	var b8, b9, K, ca, ab, aF, aG, cb, L, cc, ac, cd, ce, cf, f, cg i
	var s, ch, ci, aH, ad, cj, ck, aI, cl, cm, cn, co, cp, cq, cr, cs i
	var aJ, ae, N, ct, af, cu, cv, cw, cx, cy, O, cz, aK, cA, aL, aM i
	var aN, q, cB, aO, cC, cD, cE, ag, cF, ah, aP, aQ, cG, cH, cI, cJ i
	var cK, cL, cM, cN, cO, cP, aR, l, cQ, cR, cS, cT, cU, aS, cV, cW i
	var aT, aU, cX, cY, cZ, c0, c1, c2, c3, c4, aV, aW, c5, c6, c7 i
	var c8, ai, P, aX, aY, aZ, aj, n, c9, ak, a0, a1, a2, da, a3, a4 d
	var a5, db, al, dc, a6, dd, de, df d
	var dg, a7, dh, t, am, a8, an, di, dj, dk, dl, dm, ao, ap, a9, aq j
	var dn, do, dp, dq, ar, ba, bb, bc, dr, ds j
	_, _, _, _, _, _, _ = bf, bu, bB, bH, b0, cr, c3
	bd = m.G0
	c = bd - 224
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 6936, 4)))
	if Q == 0 {
		x = w
		goto e
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if be == 0 {
		x = w
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 244, 4)))
	if as == 0 {
		x = w
		goto e
	}
	bf = Fn9639(m, as+56, 1573963, 27)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *I(p.Add(a, u(l1)))
	x = bh
e:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Fn26035(m, c+52, x, bi, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *I(p.Add(a, u(l1)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	y = Fn11998(m, bm, k)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(c))+56))
	if at == 0 {
		goto n
	}
	bo = *I(p.Add(a, v(u(l1))+8))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	bq = *I(p.Add(a, v(u(c))+52))
	R = bq
	S = y
	au = at
o:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(bp+br*12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bs
	av = au + -1
	if av != 0 {
		R = R + 8
		S = S + 4
		au = av
		goto o
	}
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	A = *I(p.Add(a, v(u(z))+4))
	bu = base.B2i32(A < 0)
	if A < 0 {
		goto p
	}
	r = z + 8
q:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 2, 1))))
	if bv&2 == 0 {
		C = T
		goto f
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	if A < 0 {
		goto r
	}
	aw = A
s:
	ax = r + aw<<2 + -4
	if u(ax) <= u(r) {
		C = T
		goto f
	}
	ay = r
t:
	U = ay + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	if bx&2 == 0 {
		C = V
		goto f
	}
	if u(U) < u(ax) {
		ay = U
		goto t
	}
	C = V
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = k
	*I(p.Add(a, v(u(c))+72)) = y
	c8 = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 8)))
	by = *I(p.Add(a, u(l1)))
	dg = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+40)) = dg
	ai = Fn18663(m, by, c8, c+40)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	a7 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = a7
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = a7
	E = *I(p.Add(a, v(u(l1))+44))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	F = *I(p.Add(a, v(u(E))+4))
	bB = base.B2i32(F < 0)
	if F < 0 {
		goto u
	}
	W = F
v:
	if W == 0 {
		goto w
	}
	bC = *I(p.Add(a, v(u(E))+8))
	if F < 0 {
		goto x
	}
	X = E + 8
y:
	az = 2
	aA = k << (uint(az) % 32)
	Y = X
z:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	if bD&2 == 0 {
		goto h
	}
	bE = *I(p.Add(a, v(u(l1))+36))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 156, 4)))
	if bF != 0 {
		goto h
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = ai
	*J(p.Add(a, v(u(c))+72)) = 0
	bG = *I(p.Add(a, v(u(l1))+4))
	dh = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+32)) = dh
	bH = Fn25784(m, bG, g, l0, c+32, 485828)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
d:
	aW = Y + 4
	if aW != X+W<<(uint(az)%32) {
		Y = aW
		goto z
	}
w:
	m.G0 = c + 224
	return
b:
	return
p:
	r = bt
	goto q
r:
	aw = bw
	goto s
a:
	c5 = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < c6 {
		goto A
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9058(m, c7)
	a = m.M
A:
	{
		m.ExcTag = u(c5)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto b
u:
	W = bA
	goto v
x:
	X = bC
	goto y
h:
	if k != 0 {
		goto B
	}
	bJ = *I(p.Add(a, v(u(l1))+36))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 300, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 601, 1))))
	bM = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 12, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	Z = *I(p.Add(a, v(u(G))+4))
	if u(bN-Z) < 136 {
		goto C
	}
	*I(p.Add(a, v(u(G))+4)) = Z + 136
	e = Z
D:
	if e != 0 {
		goto E
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	aD = bR & -3
F:
	bU = 33
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(bU)
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4))) = aa
	*B(p.Add(a, v(u(e))+121)) = b(aa)
	*B(p.Add(a, v(u(e))+120)) = b(bL)
	*J(p.Add(a, v(u(e))+112)) = 0
	*J(p.Add(a, v(u(e))+104)) = 1
	*I(p.Add(a, v(u(e))+96)) = g
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	*B(p.Add(a, v(u(e))+3)) = b(bV)
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = bW
	bX = i(*B(p.Add(a, v(u(g))+2)))
	bY = bX&2 | aD
	*B(p.Add(a, v(u(e))+2)) = b(bY)
	o = *I(p.Add(a, v(u(e))+96))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8)))
	if base.F64_ge(P, d(0)) == aa {
		aj = d(-1)
		goto i
	}
	di = *J(p.Add(a, v(u(e))+112))
	aX = base.F64_convert_i64_u(di)
	if base.F64_le(P, aX) != 0 {
		aj = d(0)
		goto i
	}
	dj = *J(p.Add(a, v(u(e))+104))
	aY = base.F64_convert_i64_u(dj)
	if base.F64_gt(P, aY) != 0 {
		goto G
	}
	aZ = P
H:
	aj = base.F64_sub(aZ, aX)
i:
	*D(p.Add(a, v(u(e))+56)) = aj
	n = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 8)))
	if base.F64_lt(n, d(0)) == 0 {
		goto I
	}
	c9 = *D(p.Add(a, v(u(o))+64))
	*D(p.Add(a, v(u(e))+64)) = c9
	al = d(-1e+12)
j:
	*D(p.Add(a, v(u(e))+72)) = al
	*J(p.Add(a, v(u(c))+72)) = 0
	bZ = *I(p.Add(a, v(u(l1))+4))
	dm = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, u(c))) = dm
	b0 = Fn25784(m, bZ, e, l0, c, 9359917)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto d
B:
	b2 = i(*B(p.Add(a, v(u(l1))+12)))
	if b2 != 0 {
		goto k
	}
	b3 = *I(p.Add(a, v(u(l1))+8))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	b5 = *I(p.Add(a, v(u(l1))+20))
	b6 = Fn25818(m, b3, b4, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto k
	}
	if y != 0 {
		goto J
	}
	aE = 0
	aF = aE
	aG = aE
K:
	cb = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 12, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	ac = *I(p.Add(a, v(u(L))+4))
	if u(cc-ac) < 136 {
		goto L
	}
	*I(p.Add(a, v(u(L))+4)) = ac + 136
	f = ac
M:
	if f != 0 {
		goto N
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	ad = cg & -3
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4))) = aG
	*I(p.Add(a, v(u(f))+100)) = aF
	*I(p.Add(a, v(u(f))+96)) = g
	cj = 40
	*B(p.Add(a, u(f))) = b(cj)
	ck = i(*B(p.Add(a, v(u(g))+2)))
	aI = 2
	cl = ck&aI | ad
	*B(p.Add(a, v(u(f))+2)) = b(cl)
	dc = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	*D(p.Add(a, v(u(f))+56)) = dc
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 8)))
	*D(p.Add(a, v(u(f))+64)) = a6
	dd = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8)))
	*D(p.Add(a, v(u(f))+72)) = dd
	de = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8)))
	*D(p.Add(a, v(u(f))+80)) = de
	dn = *J(p.Add(a, v(u(g))+40))
	*J(p.Add(a, v(u(f))+40)) = dn
	cm = i(*B(p.Add(a, v(u(g))+1)))
	*B(p.Add(a, v(u(f))+1)) = b(cm)
	cn = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, v(u(f))+4)) = cn
	co = i(*B(p.Add(a, v(u(g))+2)))
	*D(p.Add(a, v(u(f))+56)) = ai
	cp = co&aI | ad
	*B(p.Add(a, v(u(f))+2)) = b(cp)
	df = *D(p.Add(a, v(u(g))+56))
	*D(p.Add(a, v(u(f))+64)) = base.F64_add(a6, base.F64_mul(df, d(0.1)))
	cq = *I(p.Add(a, v(u(l1))+4))
	*J(p.Add(a, v(u(c))+72)) = 0
	do = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+24)) = do
	cr = Fn25784(m, cq, f, l0, c+24, 485797)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto d
C:
	bO = Fn52150(m, G, 136)
	a = m.M
	bP = m.ExcPending
	if bP == 0 {
		e = bO
		goto D
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(aB)
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = t
	am = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = am
	*J(p.Add(a, v(u(e))+80)) = t
	*J(p.Add(a, v(u(e))+72)) = am
	*J(p.Add(a, v(u(e))+64)) = am
	a8 = -4616189618054758400
	*J(p.Add(a, v(u(e))+56)) = a8
	*I(p.Add(a, v(u(e))+48)) = aB
	*J(p.Add(a, v(u(e))+40)) = t
	an = 1
	*J(p.Add(a, v(u(e))+32)) = an
	*J(p.Add(a, v(u(e))+24)) = an
	*J(p.Add(a, v(u(e))+16)) = a8
	*J(p.Add(a, v(u(e))+4)) = t
	bS = 255
	*B(p.Add(a, v(u(e))+3)) = b(bS)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(e+102)), 0, 8))) = t
	bT = i(*B(p.Add(a, v(u(e))+2)))
	aC = bT & -4
	*B(p.Add(a, v(u(e))+2)) = b(aC)
	aD = aC
	goto F
G:
	aZ = aY
	goto H
I:
	ak = *D(p.Add(a, v(u(o))+56))
	if base.F64_lt(ak, d(1e-06)) != 0 {
		*D(p.Add(a, v(u(e))+64)) = n
		al = n
		goto j
	}
	dk = *J(p.Add(a, v(u(e))+104))
	a0 = base.F64_div(base.F64_convert_i64_u(dk), ak)
	a1 = d(1)
	if base.F64_lt(a0, a1) != 0 {
		goto P
	}
	a2 = a1
Q:
	da = *D(p.Add(a, v(u(o))+64))
	*D(p.Add(a, v(u(e))+64)) = base.F64_add(base.F64_mul(a2, base.F64_sub(da, n)), n)
	dl = *J(p.Add(a, v(u(e))+112))
	a3 = base.F64_div(base.F64_convert_i64_u(dl), ak)
	a4 = d(1)
	if base.F64_lt(a3, a4) != 0 {
		goto R
	}
	a5 = a4
S:
	db = *D(p.Add(a, v(u(o))+64))
	al = base.F64_add(base.F64_mul(a5, base.F64_sub(db, n)), n)
	goto j
P:
	a2 = a0
	goto Q
R:
	a5 = a3
	goto S
k:
	aJ = i(*B(p.Add(a, v(u(l1))+40)))
	ae = *I(p.Add(a, v(u(l1))+36))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 300, 4)))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 480, 1))))
	if ct != 0 {
		O = 1
		goto g
	}
	af = 0
	cu = *I(p.Add(a, v(u(ae))+156))
	if cu == af {
		O = af
		goto g
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 264, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	if cw != 0 {
		goto l
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 380, 4)))
	if cx != 0 {
		goto l
	}
	if aJ&1 == 0 {
		O = af
		goto g
	}
l:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 512, 4)))
	O = base.B2i32(cy == 14814388)
g:
	cz = *I(p.Add(a, u(l1)))
	aK = Fn25820(m, cz, N, g, aJ&1, O)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(l1))+24))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	if aM == 0 {
		goto d
	}
	aN = *I(p.Add(a, v(u(aL))+4))
	q = aN
T:
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 17, 1))))
	if cB != 0 {
		goto c
	}
	dp = *J(p.Add(a, v(u(l1))+28))
	*J(p.Add(a, v(u(c))+72)) = dp
	aO = *I(p.Add(a, v(u(l1))+8))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 36, 4)))
	cD = *I(p.Add(a, u(q)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cC+cD*40)), 32, 4)))
	dq = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+16)) = dq
	ag = Fn26021(m, aO, cE, c+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(q)))
	aP = *I(p.Add(a, v(u(l1))+20))
	if ah == aP {
		aR = ah
		goto U
	}
	aQ = *I(p.Add(a, v(u(l1))+8))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 36, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG+ah*40)), 4, 4)))
	if u(k) < u(cH) {
		goto c
	}
	cI = *I(p.Add(a, v(u(l1))+16))
	if cI == -1 {
		goto c
	}
	cJ = Fn25818(m, aQ, ag, aP)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto c
	}
	cL = *I(p.Add(a, v(u(l1))+8))
	cM = *I(p.Add(a, v(u(l1))+16))
	cN = Fn25818(m, cL, ag, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto c
	}
	cP = *I(p.Add(a, u(q)))
	aR = cP
U:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 4))) = l
	*H(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 2))) = h(l)
	ar = -4436860832214679552
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = ar
	ba = 0
	*J(p.Add(a, v(u(c))+152)) = ba
	*J(p.Add(a, v(u(c))+144)) = ar
	*J(p.Add(a, v(u(c))+136)) = ar
	bb = -4616189618054758400
	*J(p.Add(a, v(u(c))+128)) = bb
	*I(p.Add(a, v(u(c))+120)) = l
	*J(p.Add(a, v(u(c))+112)) = ba
	bc = 1
	*J(p.Add(a, v(u(c))+104)) = bc
	*J(p.Add(a, v(u(c))+96)) = bc
	*J(p.Add(a, v(u(c))+88)) = bb
	*I(p.Add(a, v(u(c))+80)) = l
	cQ = 255
	*B(p.Add(a, v(u(c))+75)) = b(cQ)
	cR = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 2))) = h(cR)
	*I(p.Add(a, v(u(c))+172)) = l
	cS = 30
	*H(p.Add(a, v(u(c))+72)) = h(cS)
	*I(p.Add(a, v(u(c))+168)) = aK
	cT = i(*B(p.Add(a, v(u(c))+74)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 202, 1))) = b(l)
	*J(p.Add(a, v(u(c))+192)) = -1
	cU = i(*B(p.Add(a, v(u(l1))+12)))
	if cU != 0 {
		goto V
	}
	aS = ag
W:
	*I(p.Add(a, v(u(c))+76)) = aS
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 2, 1))))
	cW = cV&2 | cT&252
	*B(p.Add(a, v(u(c))+74)) = b(cW)
	aT = *I(p.Add(a, u(l1)))
	aU = *I(p.Add(a, v(u(l1))+8))
	Fn26035(m, c+212, aT, aU, aR)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = Fn26034(m, aT, aU, c+212)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+184)) = cY
	c0 = *I(p.Add(a, u(l1)))
	Fn18662(m, c0, c+72, ai)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+64)) = 0
	c2 = *I(p.Add(a, v(u(l1))+4))
	dr = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = dr
	c3 = Fn25784(m, c2, c+72, l0, c+8, 9359917)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
c:
	aV = q + 24
	if aV != aN+aM*24 {
		q = aV
		goto T
	}
	goto d
J:
	b8 = *I(p.Add(a, u(l1)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 12, 4)))
	K = Fn11998(m, b9, k)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if K != 0 {
		goto X
	}
	ab = 0
m:
	aF = ab
	aG = k
	goto K
X:
	if aA == 0 {
		ab = K
		goto m
	}
	base.MemoryCopy(m, K, y, aA)
	ab = K
	goto m
L:
	cd = Fn52150(m, L, 136)
	a = m.M
	ce = m.ExcPending
	if ce == 0 {
		f = cd
		goto M
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4))) = s
	ao = -4436860832214679552
	*J(p.Add(a, v(u(f))+88)) = ao
	ap = 0
	*J(p.Add(a, v(u(f))+80)) = ap
	*J(p.Add(a, v(u(f))+72)) = ao
	*J(p.Add(a, v(u(f))+64)) = ao
	a9 = -4616189618054758400
	*J(p.Add(a, v(u(f))+56)) = a9
	*I(p.Add(a, v(u(f))+48)) = s
	*J(p.Add(a, v(u(f))+40)) = ap
	aq = 1
	*J(p.Add(a, v(u(f))+32)) = aq
	*J(p.Add(a, v(u(f))+24)) = aq
	*J(p.Add(a, v(u(f))+16)) = a9
	*J(p.Add(a, v(u(f))+4)) = ap
	ch = 255
	*B(p.Add(a, v(u(f))+3)) = b(ch)
	*I(p.Add(a, v(u(f))+104)) = s
	*H(p.Add(a, base.MemoryEA(m, v(u(f+108)), 0, 2))) = h(s)
	ci = i(*B(p.Add(a, v(u(f))+2)))
	aH = ci & -4
	*B(p.Add(a, v(u(f))+2)) = b(aH)
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = aq
	ad = aH
	goto O
V:
	aS = l
	goto W
}
func Fn25835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 float64, l8 int32, l9 int32) {
	a := m.M
	var L, bB, c, aq, bC, ar, e, bD, bE, bF, bG, bH, N, bI, as, A i
	var o, O, bJ, at, P, bK, bL, bM, bN, bO, Q, R, au, bP, bQ, bR i
	var bS, bT, bU, T, q, r, av, s, t, w, bV, bW, bX, bY, bZ, aw i
	var b0, ax, U, V, b1, ay, b2, b3, b4, b5, b6, b7, b8, b9, ca, az i
	var aA, cb, cc, x, cd, W, ce, cf, cg, k, aB, ch, aC, ci, cj, ck i
	var cl, cm, cn, aD, co, cp, aE, C, f, E, aF, cq, cr, aG, aH, cs i
	var X, Y, ct, Z, aI, aJ, cu, aa, aK, cv, cw, aL, aM, aN, aO, cx i
	var ab, ac, cy, ad, aP, aQ, aR, cz, cA, cB, g, aS, cC, cD, cE, aT i
	var cF, cG, cH, cI, aU, aV, aW, aX, ae, y, aY, cJ, cK, cL, cM, aZ i
	var af, cN, cO, cP, cQ, cR, a0, a1, a2, a3, a4, cS, a5, ag, ah, ai i
	var a6, a7, l, a8, a9, cT, F, cU, cV, cW, G, ba, cX, cY, cZ, bb i
	var bc, c0, c1, c2, c3, c4, c5, c6, c7, c8, aj, c9, ak, da, bd, db i
	var dc, K, dd, be, de, bf, df, dg, dh, di, dj, dk, dl, dm, dn, do i
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy i
	var z, bg, bh, dz, bi, dA, bj, n, al, bk, am, dB, dC, bl, dD, bm j
	var an, bn, bo, bp, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO j
	var bq, br, bs, bt, dP, bu, dQ, bv, bw, bx, dR, dS, dT, by, bz, bA d
	var ao, ap d
	_, _, _, _ = b9, cU, dd, df
	L = l2
	bB = m.G0
	c = bB - 576
	m.G0 = c
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	aq = base.I32_wrap_i64(z)
	if aq&1 != 0 {
		ar = 63
		goto o
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ar = bC << 6
o:
	e = Fn22613(m, c+464, l8, ar)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bg = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8))) = bg
	if 63 < u(l3) {
		goto p
	}
	bh = 1
	*J(p.Add(a, v(u(c))+456)) = bh
	*J(p.Add(a, v(u(c))+448)) = bh
	bj = bg
q:
	*J(p.Add(a, v(u(c))+440)) = 1
	*J(p.Add(a, v(u(c))+432)) = bj
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if bI != 0 {
		goto r
	}
	s = N
	t = 0
e:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+382)), 0, 8))) = n
	w = 0
	*B(p.Add(a, v(u(c))+281)) = b(w)
	*I(p.Add(a, v(u(c))+392)) = w
	al = -4436860832214679552
	*J(p.Add(a, v(u(c))+368)) = al
	*J(p.Add(a, v(u(c))+360)) = n
	*J(p.Add(a, v(u(c))+352)) = al
	*J(p.Add(a, v(u(c))+344)) = al
	bk = -4616189618054758400
	*J(p.Add(a, v(u(c))+336)) = bk
	*I(p.Add(a, v(u(c))+328)) = w
	*J(p.Add(a, v(u(c))+320)) = n
	am = 1
	*J(p.Add(a, v(u(c))+312)) = am
	*J(p.Add(a, v(u(c))+304)) = am
	*J(p.Add(a, v(u(c))+296)) = bk
	*J(p.Add(a, v(u(c))+284)) = n
	bV = 255
	*B(p.Add(a, v(u(c))+283)) = b(bV)
	*J(p.Add(a, v(u(c))+376)) = n
	*J(p.Add(a, v(u(c))+400)) = am
	bW = i(*B(p.Add(a, v(u(c))+282)))
	bX = bW & 252
	*B(p.Add(a, v(u(c))+282)) = b(bX)
	*B(p.Add(a, v(u(c))+390)) = b(w)
	bY = (s ^ -1) & 1
	*B(p.Add(a, v(u(c))+389)) = b(bY)
	*I(p.Add(a, v(u(c))+376)) = l1
	bZ = 14
	*B(p.Add(a, v(u(c))+280)) = b(bZ)
	*I(p.Add(a, v(u(c))+276)) = w
	*J(p.Add(a, v(u(c))+268)) = n
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4)))
	*I(p.Add(a, v(u(c))+264)) = aw
	b0 = *I(p.Add(a, v(u(e))+12))
	if b0 != 0 {
		goto s
	}
	bq = d(0)
	x = aw
	bw = bq
	bx = bq
t:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	W = *I(p.Add(a, v(u(x))+4))
	if u(cd-W) < 16 {
		goto u
	}
	*I(p.Add(a, v(u(x))+4)) = W + 16
	k = W
v:
	if k == 0 {
		goto w
	}
	dB = *J(p.Add(a, v(u(c))+264))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = dB
	aB = c + 272
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = dC
	bl = 0
	*J(p.Add(a, u(aB))) = bl
	*J(p.Add(a, v(u(c))+264)) = bl
	ch = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(c))+264)) = ch
w:
	*I(p.Add(a, v(u(c))+380)) = k
	aC = 0
	if t&1 == aC {
		aD = aC
		goto x
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 52, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ci+cj<<2)), 0, 4)))
	cl = *I(p.Add(a, v(u(l8))+16))
	cm = Fn22618(m, l6, l1, ck, 0, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aD = cm
x:
	*I(p.Add(a, v(u(c))+384)) = aD
	*D(p.Add(a, v(u(c))+360)) = bx
	*D(p.Add(a, v(u(c))+352)) = bw
	dR = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	dS = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	dT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	by = base.F64_add(base.F64_add(dR, dS), dT)
	*D(p.Add(a, v(u(c))+368)) = by
	*D(p.Add(a, v(u(c))+344)) = by
	bz = d(1)
	bA = *D(p.Add(a, v(u(e))+24))
	if base.F64_lt(bA, bz) != 0 {
		goto y
	}
	ao = bA
z:
	if base.F64_lt(l7, ao) != 0 {
		goto A
	}
	ap = ao
B:
	*D(p.Add(a, v(u(c))+336)) = ap
	*D(p.Add(a, v(u(c))+296)) = ap
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	bm = j(1) << (uint(base.I64_extend_i32_u(L)) % 64)
	if dD&bm == 0 {
		goto f
	}
	*B(p.Add(a, v(u(c))+283)) = b(L)
	co = *I(p.Add(a, u(l0)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 1024, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 4, 4)))
	if aE == 75 {
		goto C
	}
	if aE != 4 {
		goto f
	}
C:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	f = c + 280
D:
	E = 0
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aF == 14 {
		goto E
	}
	switch aF + -12 {
	case 0:
		goto F
	case 1:
		goto G
	default:
		g = E
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	}
b:
	aS = g
K:
	if aS == 0 {
		goto f
	}
	cC = 255
	*B(p.Add(a, v(u(c))+283)) = b(cC)
f:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 444, 4)))
	if cE == 64 {
		goto g
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 380, 4)))
	cH = m.T0[cG].(func(*base.Module, i) i)(m, aT)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto g
	}
	aU = *I(p.Add(a, v(u(l0))+48))
	aV = *I(p.Add(a, v(u(l0))+56))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	aX = aW * 20
	ae = *I(p.Add(a, v(u(aV))+4))
	if aW == 0 {
		af = ae
		goto h
	}
	y = ae
	aY = aX
L:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if cJ != l1 {
		goto M
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	cL = *I(p.Add(a, u(l1)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 444, 4)))
	if cK == cM {
		af = y
		goto h
	}
M:
	aZ = aY + -20
	if aZ != 0 {
		y = y + 20
		aY = aZ
		goto L
	}
N:
	a0 = 0
O:
	*I(p.Add(a, v(u(c))+284)) = a0
g:
	an = *J(p.Add(a, v(u(c))+304))
	if an == 1 {
		l = 0
		goto c
	}
	a1 = *I(p.Add(a, v(u(l0))+40))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 336, 8)))
	if bn == 1 {
		l = 0
		goto c
	}
	if an&1 == 0 {
		goto P
	}
	l = base.B2i32(bn&an != 1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+248)) = 0
	a8 = *I(p.Add(a, v(u(c))+380))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4)))
	F = a9
Q:
	if F != a9+cT<<2 {
		goto R
	}
	cU = Fn7953(m, c+248, 97108, 9)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto d
	}
	cW = 256
	*H(p.Add(a, v(u(c))+230)) = h(cW)
	dE = *J(p.Add(a, v(u(c))+432))
	dF = *J(p.Add(a, v(u(c))+448))
	G = 0
S:
	if G == 2 {
		goto T
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+230+G)), 0, 1))))
	base.MemoryCopy(m, c+88, c+280, i(136))
	*J(p.Add(a, v(u(c))+80)) = dF
	*J(p.Add(a, v(u(c))+72)) = dE
	*J(p.Add(a, v(u(c))+232)) = 0
	dG = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+32)) = dG
	dH = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+24)) = dH
	Fn25807(m, l0, L, c+32, c+24, ba, c+88, c+232)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto d
	}
	*D(p.Add(a, v(u(c))+144)) = l7
	dI = *J(p.Add(a, v(u(c))+232))
	*J(p.Add(a, v(u(c))+64)) = dI
	*J(p.Add(a, v(u(c))+56)) = 0
	cY = *I(p.Add(a, v(u(c))+248))
	cZ = i(*S(p.Add(a, v(u(c))+259)))
	dJ = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+16)) = dJ
	dK = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = dK
	if cZ < 0 {
		goto U
	}
	bb = c + 248
V:
	if ba != 0 {
		goto W
	}
	bc = bb
X:
	Fn25808(m, l0, bm, c+16, c+8, c+88, bc)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto d
	}
	if l != 0 {
		G = G + 1
		goto S
	}
T:
	c1 = i(*S(p.Add(a, v(u(c))+259)))
	if -1 < c1 {
		goto i
	}
	c2 = *I(p.Add(a, v(u(c))+248))
	c3 = *I(p.Add(a, v(u(c))+256))
	Fn9018(m, c2, c3&2147483647)
	a = m.M
i:
	m.G0 = c + 576
	return
a:
	return
p:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4)))
	Fn19048(m, c+456, bE, l3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dz = *J(p.Add(a, v(u(c))+456))
	bi = 1
	*J(p.Add(a, v(u(c))+456)) = bi
	*J(p.Add(a, v(u(c))+448)) = dz
	*J(p.Add(a, v(u(c))+440)) = bi
	bG = *I(p.Add(a, v(u(l8))+16))
	Fn19048(m, c+440, bG, l3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dA = *J(p.Add(a, v(u(c))+440))
	bj = dA
	goto q
r:
	if N&1 != 0 {
		s = N
		t = 0
		goto e
	}
	as = 0
	A = 1
	o = as
	O = as
Y:
	*J(p.Add(a, v(u(c))+424)) = z
	bJ = *I(p.Add(a, v(u(l5))+4))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+O)), 0, 4)))
	*J(p.Add(a, v(u(c))+48)) = z
	P = 0
	bK = Fn22617(m, e, c+48, at, P, P, P)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto i
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	Fn25850(m, bM, l4, l8, c+448, c+432)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = i(*B(p.Add(a, v(u(e))+20)))
	if bO == 0 {
		goto Z
	}
	s = 1
	t = o
	goto e
aa:
	s = q
	t = r
	goto e
Z:
	Q = *I(p.Add(a, v(u(l5))+8))
	R = 0
	if l6 == R {
		T = Q
		q = R
		r = o
		goto j
	}
	if A != Q {
		T = Q
		q = R
		r = o
		goto j
	}
	*J(p.Add(a, v(u(c))+40)) = z
	*J(p.Add(a, v(u(c))+416)) = z
	au = 1
	bP = Fn22617(m, e, c+40, l6, au, 0, au)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	Fn25850(m, bR, l4, l8, c+448, c+432)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = i(*B(p.Add(a, v(u(e))+20)))
	bU = *I(p.Add(a, v(u(l5))+8))
	T = bU
	q = bT
	r = bP | o
j:
	if u(T) <= u(A) {
		s = q
		t = r
		goto e
	}
	av = 1
	if q&av == 0 {
		A = A + av
		o = r
		O = O + 4
		goto Y
	}
	goto aa
s:
	br = d(0)
	ax = 0
	U = ax
	V = ax
	bs = br
	bt = br
ab:
	b1 = *I(p.Add(a, v(u(e))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b1+U)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 52, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+b3<<2)), 0, 4)))
	b5 = i(*B(p.Add(a, v(u(e))+20)))
	b6 = *I(p.Add(a, v(u(l8))+16))
	b7 = Fn22618(m, ay, l1, b4, base.B2i32(V == 0)&b5, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+88)) = b7
	b9 = Fn22493(m, c+264, c+88)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+88))
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 72, 8)))
	bu = base.F64_add(bs, dP)
	dQ = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 80, 8)))
	bv = base.F64_add(bt, dQ)
	aA = V + 1
	cb = *I(p.Add(a, v(u(e))+12))
	if u(aA) < u(cb) {
		U = U + 4
		V = aA
		bs = bu
		bt = bv
		goto ab
	}
	cc = *I(p.Add(a, v(u(l8))+16))
	x = cc
	bw = bu
	bx = bv
	goto t
u:
	ce = Fn52150(m, x, 16)
	a = m.M
	cf = m.ExcPending
	if cf == 0 {
		k = ce
		goto v
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ao = bz
	goto z
A:
	ap = l7
	goto B
k:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(f+aR)), 0, 4)))
	cB = Fn16216(m, cz, cA, C)
	a = m.M
	g = cB
	goto b
l:
	aQ = aP
	aR = 100
	goto k
J:
	aP = f + 96
	goto l
I:
	aP = f + 96
	goto l
H:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	if aO == 0 {
		g = E
		goto b
	}
	cx = *I(p.Add(a, v(u(aN))+4))
	ab = cx
	ac = aO<<2 + -4
ac:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ad = Fn25837(m, cy, C)
	a = m.M
	if ad != 0 {
		g = ad
		goto b
	}
	if ac != 0 {
		ab = ab + 4
		ac = ac + -4
		goto ac
	}
	g = ad
	goto b
E:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	if aJ == 0 {
		goto m
	}
	cu = *I(p.Add(a, v(u(aI))+4))
	aa = cu
	aK = aJ << 2
ad:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cw = Fn25837(m, cv, C)
	a = m.M
	if cw != 0 {
		goto ae
	}
	aL = aK + -4
	if aL == 0 {
		goto m
	}
	aa = aa + 4
	aK = aL
	goto ad
G:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	if aH == 0 {
		g = E
		goto b
	}
	cs = *I(p.Add(a, v(u(aG))+4))
	X = cs
	Y = aH<<2 + -4
af:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = Fn25837(m, ct, C)
	a = m.M
	if Z != 0 {
		g = Z
		goto b
	}
	if Y != 0 {
		X = X + 4
		Y = Y + -4
		goto af
	}
	g = Z
	goto b
F:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 12, 4)))
	aQ = cr + 24
	aR = 116
	goto k
m:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if aM != 0 {
		f = aM
		goto D
	}
	g = E
	goto b
ae:
	aS = 1
	goto K
h:
	if af == ae+aX {
		goto N
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 36, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 116, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cO+cP<<2)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cN+cQ*40)), 32, 4)))
	a0 = cR
	goto O
P:
	a2 = 0
	a3 = *I(p.Add(a, v(u(c))+304))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if a4 == a2 {
		l = a2
		goto c
	}
	cS = *I(p.Add(a, v(u(a1))+336))
	a5 = 8
	ag = a3 + a5
	ah = cS + a5
	ai = a4 + -1
ag:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	a6 = base.B2i32(bo&bp != 0)
	if bo&bp != 0 {
		l = a6
		goto c
	}
	a7 = 8
	if ai != 0 {
		ag = ag + a7
		ah = ah + a7
		ai = ai + -1
		goto ag
	}
	l = a6
	goto c
ah:
	dt = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < dt {
		goto ai
	}
	du = *I(p.Add(a, v(u(c))+88))
	dv = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, du, dv&2147483647)
	a = m.M
ai:
	dw = i(*S(p.Add(a, v(u(c))+243)))
	if -1 < dw {
		goto aj
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	dy = *I(p.Add(a, v(u(c))+240))
	Fn9018(m, dx, dy&2147483647)
	a = m.M
aj:
	F = F + 4
	goto Q
d:
	dp = i(m.ExcTag)
	dO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 259, 1))))
	if -1 < dq {
		goto ak
	}
	dr = *I(p.Add(a, v(u(c))+248))
	ds = *I(p.Add(a, v(u(c))+256))
	Fn9018(m, dr, ds&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(dp)
		m.ExcVals[0] = v(dO)
		m.ExcPending = 1
	}
	goto a
R:
	c4 = *I(p.Add(a, u(l8)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 160, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 116, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c5+c7*112)), 56, 4)))
	aj = Fn9646(m, c+232, c8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto d
	}
	ak = Fn7953(m, aj, 1555618, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto n
	}
	bd = ak + 8
	db = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = db
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, v(u(c))+88)) = dL
	*J(p.Add(a, u(ak))) = 0
	*I(p.Add(a, u(bd))) = 0
	dc = *I(p.Add(a, v(u(c))+88))
	K = i(*S(p.Add(a, v(u(c))+99)))
	dd = base.B2i32(K < 0)
	if K < 0 {
		goto al
	}
	be = c + 88
am:
	de = *I(p.Add(a, v(u(c))+92))
	if K < 0 {
		goto an
	}
	bf = K
ao:
	df = Fn7953(m, c+248, be, bf)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto ap
	}
	goto ah
U:
	bb = cY
	goto V
W:
	bc = 238906
	goto X
n:
	dl = i(m.ExcTag)
	dN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 243, 1))))
	if -1 < dm {
		goto aq
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	do = *I(p.Add(a, v(u(c))+240))
	Fn9018(m, dn, do&2147483647)
	a = m.M
aq:
	{
		m.ExcTag = u(dl)
		m.ExcVals[0] = v(dN)
		m.ExcPending = 1
	}
	goto d
ap:
	dh = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	di = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	if -1 < di {
		goto ar
	}
	dj = *I(p.Add(a, v(u(c))+88))
	dk = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
ar:
	{
		m.ExcTag = u(dh)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto n
al:
	be = dc
	goto am
an:
	bf = de
	goto ao
}
func Fn29059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, ao, c, N, O, ap, aq, s, q, ar, as, at, au, n, av, aw i
	var o, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, P, Q, R i
	var aJ, T, V, W, X, Y, aK, aL, aM, Z, aN, aO, d, aP, t, aQ i
	var aR, aS, aT, w, aU, aV, aW, aX, aY, aZ, a0, aa, x, a1, a2, a3 i
	var a4, a5, a6, ab, a7, a8, y, a9, z, ba, bb, bc, bd, be, bf, A i
	var bg, bh, bi, bj, bk, bl, C, bm, bn, bo, bp, bq, D, br, bs, bt i
	var bu, bv, E, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, ac, cb, cc, cd i
	var ce, cf, cg, ch, ci, ad, cj, ck, cl, cm, cn, co, cp, cq, ae, cr i
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, af, cE, cF, cG i
	var cH, cI, r, cJ, ag, cK, ah, F, ai, g, cL, aj, cM, l, cN, cO i
	var ak, al, cP, am, G, an, K i
	var e, cQ, cR, cS, cT, cU, cV, cW, L, cX, cY, cZ, c0 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aX, aZ, a3, a5, bc, be, bi, bk, bn, bp, bs, bu, bx, bz, bL
	_, _, _, _, _, _, _, _ = bR, bY, b7, cf, cn, cv, cG, cN
	f = 0
	ao = m.G0
	c = ao - 1968
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+904)), 0, 1))) = b(f)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+924)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+968)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+976)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+984)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 896, 8))) = e
	*J(p.Add(a, v(u(c))+888)) = 1099511628032
	N = 18399584
	*I(p.Add(a, v(u(c))+884)) = N
	*I(p.Add(a, v(u(c))+880)) = N
	*I(p.Add(a, v(u(c))+876)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 940, 4))) = f
	*I(p.Add(a, v(u(c))+908)) = 4192
	*J(p.Add(a, v(u(c))+916)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 960, 8))) = e
	*J(p.Add(a, v(u(c))+944)) = 4294967297
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 994, 1))) = b(O)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1000, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1012, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1016, 4))) = f
	ap = 257
	*H(p.Add(a, v(u(c))+992)) = h(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18367196, 4)))
	*I(p.Add(a, v(u(c))+912)) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1028)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1036)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1044)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1064)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1072)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1020, 8))) = e
	*I(p.Add(a, v(u(c))+872)) = 10839752
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1056, 8))) = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = 0
	ar = Fn15060(m, l0, 67108864, s, q, q, q, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		r = f
		goto e
	}
	if ar != 0 {
		K = O
		goto f
	}
	*I(p.Add(a, v(u(c))+868)) = 0
	*I(p.Add(a, v(u(c))+864)) = l0
	at = Fn46334(m, l0, s, 2, c+868)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		l = 1
		goto c
	}
	base.MemoryFill(m, c+470, i(0), i(393))
	n = Fn11138(m, c+1168, s)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = Fn11138(m, c+44, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto g
	}
	Fn49291(m, n, o, c+470)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto h
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aF {
		goto i
	}
	aG = *I(p.Add(a, u(o)))
	Fn9058(m, aG)
	a = m.M
i:
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aH {
		goto j
	}
	aI = *I(p.Add(a, u(n)))
	Fn9058(m, aI)
	a = m.M
j:
	base.MemoryFill(m, c+52, i(0), i(405))
	P = i(*B(p.Add(a, v(u(c))+476)))
	if u(P+-5) < 4 {
		goto k
	}
	if P != 15 {
		goto l
	}
k:
	Q = i(*H(p.Add(a, v(u(c))+470)))
	R = i(*H(p.Add(a, v(u(c))+474)))
	V = Q
	W = Q + R + 1
	X = R
m:
	Y = W & 65535
	if Y == 0 {
		goto n
	}
	base.MemoryCopy(m, c+70, c+476, Y)
n:
	*H(p.Add(a, v(u(c))+64)) = h(V)
	*H(p.Add(a, v(u(c))+68)) = h(X)
	*I(p.Add(a, v(u(c))+464)) = 877
	*I(p.Add(a, v(u(c))+460)) = 505841
	*I(p.Add(a, v(u(c))+60)) = 0
	*J(p.Add(a, v(u(c))+44)) = 4294967298
	aK = i(*H(p.Add(a, v(u(c))+472)))
	*H(p.Add(a, v(u(c))+66)) = h(aK)
	cS = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	aL = Fn15017(m, l0+776, c+44, cS)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	Z = 1
	if aL != 0 {
		l = Z
		goto c
	}
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = cT
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = cU
	cV = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+16)) = cV
	cW = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = cW
	aN = Fn29071(m, l0, c+16, c+8, c+872)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN != 0 {
		l = Z
		goto c
	}
	d = Fn24176(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 1))) = b(t)
	*I(p.Add(a, v(u(c))+1160)) = 800
	aQ = *I(p.Add(a, k[28]))
	*I(p.Add(a, v(u(c))+1156)) = aQ
	*I(p.Add(a, v(u(c))+1148)) = c + 1168
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1120)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1128)), 0, 8))) = L
	*H(p.Add(a, base.MemoryEA(m, v(u(c+1136)), 0, 2))) = h(t)
	*J(p.Add(a, v(u(c))+1112)) = L
	aR = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+1140)) = aR
	*I(p.Add(a, v(u(c))+1152)) = t
	aS = Fn29084(m, c+872, l0, c+1148)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		g = 1
		goto d
	}
	w = Fn9798(m, 128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if w == 0 {
		goto o
	}
	aV = Fn14813(m, w, 79223, 64, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
o:
	*I(p.Add(a, v(u(c))+1100)) = w
	aX = Fn12334(m, c+1112, c+1100)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	cX = *J(p.Add(a, v(u(c))+1072))
	aZ = Fn27607(m, l0, c+1104, cX, 14840416, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(c))+1104))
	if aa == 0 {
		g = 1
		goto d
	}
	x = Fn9798(m, 128)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if x == 0 {
		goto p
	}
	a2 = *I(p.Add(a, v(u(c))+1108))
	a3 = Fn14813(m, x, 428288, a2, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
p:
	*I(p.Add(a, v(u(c))+1100)) = x
	a5 = Fn12334(m, c+1112, c+1100)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(c))+940))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 4)))
	y = m.T0[a8].(func(*base.Module, i) i)(m, ab)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	z = Fn9798(m, 128)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	bc = Fn14813(m, z, 392827, bb, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
q:
	*I(p.Add(a, v(u(c))+1100)) = z
	be = Fn12334(m, c+1112, c+1100)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	A = Fn9798(m, 128)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if A == 0 {
		goto r
	}
	bh = *I(p.Add(a, v(u(c))+1152))
	bi = Fn14813(m, A, 79216, bh, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
r:
	*I(p.Add(a, v(u(c))+1100)) = A
	bk = Fn12334(m, c+1112, c+1100)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	C = Fn9798(m, 128)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if C == 0 {
		goto s
	}
	bn = Fn14813(m, C, 82633, 32, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
s:
	*I(p.Add(a, v(u(c))+1100)) = C
	bp = Fn12334(m, c+1112, c+1100)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	D = Fn9798(m, 128)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if D == 0 {
		goto t
	}
	bs = Fn14813(m, D, 269729, 32, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
t:
	*I(p.Add(a, v(u(c))+1100)) = D
	bu = Fn12334(m, c+1112, c+1100)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	E = Fn9798(m, 128)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if E == 0 {
		goto u
	}
	bx = Fn14813(m, E, 277950, 32, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
u:
	*I(p.Add(a, v(u(c))+1100)) = E
	bz = Fn12334(m, c+1112, c+1100)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn24164(m, l0, c+1112, 5)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		g = 1
		goto d
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 88, 4)))
	m.T0[bE].(func(*base.Module, i))(m, d)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, v(u(c))+924))
	bH = *I(p.Add(a, v(u(c))+928))
	bI = *I(p.Add(a, k[28]))
	bJ = *I(p.Add(a, u(d)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 48, 4)))
	bL = m.T0[bK].(func(*base.Module, i, i, i, i) i)(m, d, bG, bH, bI)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(c))+1108))
	bO = *I(p.Add(a, k[28]))
	bP = *I(p.Add(a, u(d)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 48, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i, i, i) i)(m, d, aa, bN, bO)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	bV = *I(p.Add(a, k[28]))
	bW = *I(p.Add(a, u(d)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 48, 4)))
	bY = m.T0[bX].(func(*base.Module, i, i, i, i) i)(m, d, bT, bU, bV)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn9694(m, c+1148)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, v(u(c))+1152))
	b3 = *I(p.Add(a, v(u(c))+1080))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	b5 = *I(p.Add(a, u(d)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 48, 4)))
	b7 = m.T0[b6].(func(*base.Module, i, i, i, i) i)(m, d, b0, b2, b4)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, v(u(c))+1080))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 16, 4)))
	cb = Fn9478(m, ac)
	a = m.M
	cc = *I(p.Add(a, k[28]))
	cd = *I(p.Add(a, u(d)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 48, 4)))
	cf = m.T0[ce].(func(*base.Module, i, i, i, i) i)(m, d, ac, cb, cc)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, v(u(c))+1080))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 20, 4)))
	cj = Fn9478(m, ad)
	a = m.M
	ck = *I(p.Add(a, k[28]))
	cl = *I(p.Add(a, u(d)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 48, 4)))
	cn = m.T0[cm].(func(*base.Module, i, i, i, i) i)(m, d, ad, cj, ck)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *I(p.Add(a, v(u(c))+1080))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 12, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 20, 4)))
	cr = Fn9478(m, ae)
	a = m.M
	cs = *I(p.Add(a, k[28]))
	ct = *I(p.Add(a, u(d)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 48, 4)))
	cv = m.T0[cu].(func(*base.Module, i, i, i, i) i)(m, d, ae, cr, cs)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *I(p.Add(a, u(d)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 92, 4)))
	cz = m.T0[cy].(func(*base.Module, i) i)(m, d)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		g = 1
		goto d
	}
	Fn24192(m, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	g = 0
d:
	cL = i(*B(p.Add(a, v(u(c))+1164)))
	if cL != 1 {
		l = g
		goto c
	}
	aj = 0
	*I(p.Add(a, v(u(c))+1160)) = aj
	*B(p.Add(a, v(u(c))+1164)) = b(aj)
	cM = *I(p.Add(a, v(u(c))+1148))
	Fn9058(m, cM)
	a = m.M
	l = g
c:
	cN = Fn46335(m, c+864)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto v
	}
	*I(p.Add(a, v(u(c))+872)) = 10839712
	ak = *I(p.Add(a, v(u(c))+876))
	if ak == 0 {
		K = l
		goto f
	}
	al = 0
	*I(p.Add(a, v(u(c))+876)) = al
	cP = *I(p.Add(a, v(u(c))+892))
	*I(p.Add(a, v(u(c))+888)) = cP
	*I(p.Add(a, v(u(c))+900)) = al
	am = 18399584
	*I(p.Add(a, v(u(c))+884)) = am
	*I(p.Add(a, v(u(c))+880)) = am
	G = ak
w:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	Fn9058(m, G)
	a = m.M
	if an != 0 {
		G = an
		goto w
	}
	K = l
f:
	m.G0 = c + 1968
	return K
e:
	cJ = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4))) = 10839712
	if r == 0 {
		goto x
	}
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4))) = ag
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 892, 4)))
	*I(p.Add(a, v(u(c))+888)) = cK
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 900, 4))) = ag
	ah = 18399584
	*I(p.Add(a, v(u(c))+884)) = ah
	*I(p.Add(a, v(u(c))+880)) = ah
	F = r
y:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, F)
	a = m.M
	if ai != 0 {
		F = ai
		goto y
	}
x:
	{
		m.ExcTag = u(cJ)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
v:
	return 0
b:
	cF = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cG = Fn46335(m, c+864)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		r = f
		goto e
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4)))
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	r = cI
	goto e
g:
	aC = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aD {
		goto z
	}
	aE = *I(p.Add(a, u(n)))
	Fn9058(m, aE)
	a = m.M
z:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto b
h:
	az = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aA {
		goto A
	}
	aB = *I(p.Add(a, u(o)))
	Fn9058(m, aB)
	a = m.M
A:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto g
l:
	aJ = i(*H(p.Add(a, v(u(c))+474)))
	T = i(*H(p.Add(a, v(u(c))+470)))
	V = T
	W = T
	X = aJ
	goto m
a:
	cC = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 1))))
	if cD != 1 {
		goto B
	}
	af = 0
	*I(p.Add(a, v(u(c))+1160)) = af
	*B(p.Add(a, v(u(c))+1164)) = b(af)
	cE = *I(p.Add(a, v(u(c))+1148))
	Fn9058(m, cE)
	a = m.M
B:
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto b
}
func Fn41358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn41364(m, a+176, a+128, l1, a+116, a+104, a+92)
	b = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn41364(m, a+176, a+128, l2, a+80, a+68, a+56)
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
	Fn41365(m, a+8, a+92)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn41366(m, a+8, a+56)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn41367(m, a+8, a+92, a+56, l3, l4)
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
	Fn41365(m, a+8, a+92)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn41367(m, a+8, a+92, a+80, l3, l4)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn41367(m, a+8, a+92, a+68, l3, l4)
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
	Fn41365(m, a+8, a+56)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn41367(m, a+8, a+116, a+56, l3, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn41367(m, a+8, a+104, a+56, l3, l4)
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
	Fn41367(m, a+176, a+116, a+80, l3, l4)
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
	Fn41367(m, a+128, a+104, a+68, l3, l4)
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
	Fn41368(m, a+92, a+56, l4)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
j:
	Fn41368(m, a+92, a+80, l4)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41368(m, a+92, a+68, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
l:
	Fn41368(m, a+116, a+56, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn41368(m, a+104, a+56, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
c:
	Fn41368(m, a+116, a+80, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto m
d:
	Fn41368(m, a+104, a+68, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var e, ac, a, g, z, A, ad, ae, c, B, C, af, ag, ah, ai, aj i
	var ak, E, F, al, am, an, G, ao, ap, aq, ar, as, at, au, H, K i
	var av, aw, ax, L, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, N, h, aR, O, k, aS, P, l, aT i
	var Q, n, aU, R, o, aV, S, q, aW, T, r, aX, U, s, aY, V i
	var t, aZ, W, w, a0, X, x, a1, Y, y i
	var f, a2, a3, Z, aa, a4 j
	var a5, a6, ab d
	e = 0
	f = 0
	ac = m.G0
	a = ac - 224
	m.G0 = a
	g = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = g
	*I(p.Add(b, v(u(a))+176)) = g
	z = l0 + 16
	a2 = *J(p.Add(b, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = a2
	A = l0 + 40
	a3 = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = a3
	*I(p.Add(b, v(u(a))+152)) = g
	*I(p.Add(b, v(u(a))+128)) = g
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = Z
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = aa
	*J(p.Add(b, v(u(a))+136)) = Z
	*J(p.Add(b, v(u(a))+160)) = aa
	a5 = *D(p.Add(b, u(z)))
	a6 = *D(p.Add(b, u(A)))
	ab = base.F64_mul(base.F64_add(a5, a6), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ab
	*D(p.Add(b, v(u(a))+144)) = ab
	*I(p.Add(b, v(u(a))+124)) = e
	*J(p.Add(b, v(u(a))+116)) = f
	*I(p.Add(b, v(u(a))+112)) = e
	*J(p.Add(b, v(u(a))+104)) = f
	*I(p.Add(b, v(u(a))+100)) = e
	*J(p.Add(b, v(u(a))+92)) = f
	*I(p.Add(b, v(u(a))+88)) = e
	*J(p.Add(b, v(u(a))+80)) = f
	*I(p.Add(b, v(u(a))+76)) = e
	*J(p.Add(b, v(u(a))+68)) = f
	*I(p.Add(b, v(u(a))+64)) = e
	*J(p.Add(b, v(u(a))+56)) = f
	Fn41364(m, a+176, a+128, l1, a+116, a+104, a+92)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn41364(m, a+176, a+128, l2, a+80, a+68, a+56)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = l3 + 1
	B = *I(p.Add(b, v(u(a))+92))
	C = *I(p.Add(b, v(u(a))+96))
	if B == C {
		goto e
	}
	if u(C-B) < 64 {
		goto b
	}
	if 99 < u(c) {
		goto b
	}
	af = *I(p.Add(b, v(u(a))+60))
	ag = *I(p.Add(b, v(u(a))+56))
	if u(af-ag) < 61 {
		goto b
	}
	Fn41382(m, a+8, a+92)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn41366(m, a+8, a+56)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn41383(m, a+8, a+92, a+56, c, l4)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
h:
	E = a + 80
	F = 16
	al = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	am = *I(p.Add(b, u(E)))
	if u((al-am)>>2) < u(F) {
		G = 0
		goto i
	}
	an = Fn32914(m, a+68, a+92, F, c)
	b = m.M
	G = an
i:
	if G == 0 {
		goto j
	}
	Fn41382(m, a+8, a+92)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn41383(m, a+8, a+92, a+80, c, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn41383(m, a+8, a+92, a+68, c, l4)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	at = *I(p.Add(b, v(u(a))+56))
	au = *I(p.Add(b, v(u(a))+60))
	if at == au {
		goto f
	}
	H = a + 116
	K = 16
	av = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	aw = *I(p.Add(b, u(H)))
	if u((av-aw)>>2) < u(K) {
		L = 0
		goto k
	}
	ax = Fn32914(m, a+104, a+56, K, c)
	b = m.M
	L = ax
k:
	if L == 0 {
		goto l
	}
	Fn41382(m, a+8, a+56)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn41383(m, a+8, a+116, a+56, c, l4)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn41383(m, a+8, a+104, a+56, c, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	aD = *I(p.Add(b, v(u(a))+120))
	aE = *I(p.Add(b, v(u(a))+116))
	if u(aD-aE) < 64 {
		goto c
	}
	if 99 < u(c) {
		goto c
	}
	aF = *I(p.Add(b, v(u(a))+84))
	aG = *I(p.Add(b, v(u(a))+80))
	if u(aF-aG) < 61 {
		goto c
	}
	Fn41383(m, a+176, a+116, a+80, c, l4)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
m:
	aJ = *I(p.Add(b, v(u(a))+108))
	aK = *I(p.Add(b, v(u(a))+104))
	if u(aJ-aK) < 64 {
		goto d
	}
	if 99 < u(c) {
		goto d
	}
	aL = *I(p.Add(b, v(u(a))+72))
	aM = *I(p.Add(b, v(u(a))+68))
	if u(aL-aM) < 61 {
		goto d
	}
	Fn41383(m, a+128, a+104, a+68, c, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	aW = m.G0
	T = 16
	r = aW - T
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 56
	Fn32902(m, r+12)
	b = m.M
	m.G0 = r + T
	aX = m.G0
	U = 16
	s = aX - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn32902(m, s+12)
	b = m.M
	m.G0 = s + U
	aY = m.G0
	V = 16
	t = aY - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn32902(m, t+12)
	b = m.M
	m.G0 = t + V
	aZ = m.G0
	W = 16
	w = aZ - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn32902(m, w+12)
	b = m.M
	m.G0 = w + W
	a0 = m.G0
	X = 16
	x = a0 - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn32902(m, x+12)
	b = m.M
	m.G0 = x + X
	a1 = m.G0
	Y = 16
	y = a1 - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn32902(m, y+12)
	b = m.M
	m.G0 = y + Y
	m.G0 = a + 224
	return
a:
	aP = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aQ = m.G0
	N = 16
	h = aQ - N
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 56
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + N
	aR = m.G0
	O = 16
	k = aR - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + O
	aS = m.G0
	P = 16
	l = aS - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + P
	aT = m.G0
	Q = 16
	n = aT - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + Q
	aU = m.G0
	R = 16
	o = aU - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn32902(m, o+12)
	b = m.M
	m.G0 = o + R
	aV = m.G0
	S = 16
	q = aV - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn32902(m, q+12)
	b = m.M
	m.G0 = q + S
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	return
b:
	Fn41368(m, a+92, a+56, l4)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto h
j:
	Fn41368(m, a+92, a+80, l4)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn41368(m, a+92, a+68, l4)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
l:
	Fn41368(m, a+116, a+56, l4)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn41368(m, a+104, a+56, l4)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto f
c:
	Fn41368(m, a+116, a+80, l4)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto m
d:
	Fn41368(m, a+104, a+68, l4)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn41383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a i
	Fn41358(m, l0, l1, l2, l3+1, l4)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn45547(m *base.Module, l0 int32, l1 int32) int32 {
	var b0 u
	a := m.M
	var aR, b1, c, aS, aT, K, b2, n, b3, b4, b5, d, b6, Z, b7, b8 i
	var b9, ca, cb, cc, cd, ce, cf, cg, w, o, aa, ab, ch, q, L, aU i
	var aV, ac, ad, ci, aW, aX, cj, ae, ck, cl, cm, h, x, aY, aZ, af i
	var cn, ag, co, cp, cq, cr, a0, a1, a2, ah, cs, a3, y, ct, cu, cv i
	var cw, ai, aj, cx, a4, a5, a6, cy, z, ak, a7, e, cz, cA, cB, cC i
	var cD, cE, cF, cG, cH, cI, cJ, cK, l, al, cL, a8, cM, cN, a9, N i
	var A, ba, bb, am, bc, cO, an, bd, cP, cQ, cR, cS, cT, cU, cV, cW i
	var cX, cY, cZ, be, O, C, bf, bg, ao, bh, c0, ap, bi, c1, c2, c3 i
	var c4, c5, c6, c7, c8, c9, da, P, r, db, dc, f, dd, de, aq, bj i
	var df, ar, bk, g, bl, as, dg, dh, di, bm, s, dj, at, au, dk, dl i
	var av, bn, Q, bo, aw, bp, ax, dm, ay, az, dn, aA, aB, do, dp, dq i
	var dr, ds, bq, br, aC, aD, aE, dt, du, dv, dw, dx, dy, dz, bs, bt i
	var t, dA, dB, dC, dD, dE, dF, bu, dG, dH, dI, R, dJ, bv, dK, dL i
	var dM, aF, dN, bw, dO, dP, bx, dQ, dR, by, D, bz, bA, dS, T, dT i
	var V, dU, bB, dV, bC, E, bD, bE, dW, aG, dX, dY, dZ, d0, d1, d2 i
	var bF, d3, d4, d5, bG, bH, aH, d6, d7, d8, aI, d9, ea, eb, bI, ec i
	var W, F, ed, bJ, aJ, bK, aK, ee, ef, eg, eh, ei, ej, ek, el, em i
	var en, eo, bL, X, G, bM, bN, aL, bO, ep, aM, bP, eq, bQ, er, es i
	var et, eu, ev, ew, ex, ey, ez, aN, bR, Y, H, bS, bT, aO, bU, eA i
	var aP, bV, eB i
	var aQ, bW, eC, eD, eE, eF, eG, eH, eI, eJ, eK, bX, bY, bZ, eL, eM j
	var eN j
	_, _, _, _, _, _, _, _, _, _, _, _ = dc, do, dr, dL, dP, dU, dY, d1, ea, eb, ef, ey
	aR = 0
	b1 = m.G0
	c = b1 - 160
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = aR
	*J(p.Add(a, v(u(c))+144)) = 0
	aS = l0 + 1516
	aT = c + 76
	K = aR
q:
	if K == 0 {
		goto r
	}
	*J(p.Add(a, v(u(c))+88)) = 500000000
	b2 = m.G0
	n = b2 - 16
	m.G0 = n
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
	if aQ < 1 {
		goto g
	}
	bW = base.I64_div_u_s(aQ, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bW
	eC = bW*3294967296 + aQ
	*U(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = u(eC)
	b3 = m.G1
s:
	b4 = Fn9094(m, n, n)
	a = m.M
	if b4 != -1 {
		goto g
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+28)), 0, 4)))
	if b5 == 27 {
		goto s
	}
g:
	m.G0 = n + 16
r:
	d = Fn45321(m, c+88, 2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	Z = Fn9646(m, c+60, aS)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	Fn45357(m, c+72, d, Z)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto t
	}
	cd = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < cd {
		goto u
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cf = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
u:
	cg = i(*B(p.Add(a, v(u(c))+72)))
	if cg != 0 {
		goto v
	}
	w = *I(p.Add(a, v(u(c))+80))
	o = *I(p.Add(a, v(u(c))+76))
	aa = w - o
	ab = base.I32_div_s(aa, i(56))
	ch = *I(p.Add(a, v(u(c))+152))
	q = *I(p.Add(a, v(u(c))+144))
	if u(ch-q) < u(aa) {
		goto w
	}
	L = *I(p.Add(a, v(u(c))+148))
	aU = L - q
	if u(aa) <= u(aU) {
		goto x
	}
	aV = o + aU
	if L == q {
		ae = L
		goto y
	}
	ac = q
	ad = o
z:
	Fn45548(m, ac, ad)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aW = 56
	aX = ad + aW
	if aX != aV {
		ac = ac + aW
		ad = aX
		goto z
	}
	cj = *I(p.Add(a, v(u(c))+148))
	ae = cj
y:
	ck = Fn45374(m, c+144, aV, w, ae)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto A
	}
	l = ck
d:
	*I(p.Add(a, v(u(c))+148)) = l
	al = *I(p.Add(a, v(u(c))+144))
	cL = base.I32_div_s(l-al, i(56))
	if l == al {
		goto B
	}
	a8 = 62 - base.I32_clz(cL)<<1
C:
	Fn45549(m, al, l, a8, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = aT
	be = c + 156
	O = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if C == 0 {
		goto D
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if C == bf {
		ap = C
		bi = O
		goto E
	}
	bg = bf
F:
	ao = bg + -56
	Fn45325(m, ao)
	a = m.M
	if ao != C {
		bg = ao
		goto F
	}
	bh = *I(p.Add(a, u(be)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	ap = c0
	bi = bh
E:
	*I(p.Add(a, v(u(O))+4)) = C
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 4)))
	Fn9018(m, ap, c1-ap)
	a = m.M
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < c2 {
		goto G
	}
	c3 = *I(p.Add(a, v(u(d))+36))
	c4 = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, c3, c4&2147483647)
	a = m.M
G:
	c5 = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < c5 {
		goto H
	}
	c6 = *I(p.Add(a, v(u(d))+20))
	c7 = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, c6, c7&2147483647)
	a = m.M
H:
	c8 = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < c8 {
		goto I
	}
	c9 = *I(p.Add(a, v(u(d))+8))
	da = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, c9, da&2147483647)
	a = m.M
I:
	P = *I(p.Add(a, v(u(c))+148))
	r = *I(p.Add(a, v(u(c))+144))
	db = base.I32_div_s(P-r, i(56))
	dc = base.B2i32(P != r)
	if P != r {
		goto J
	}
	if u(K) < 9 {
		K = K + 1
		goto q
	}
J:
	if P != r {
		goto K
	}
	f = Fn9626(m, c+88)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aq = 0
	bj = Fn64572(m, de, 65536, aq, aq)
	a = m.M
	if bj == aq {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = 0
L:
	df = *I(p.Add(a, u(f)))
	ar = 0
	bk = Fn64572(m, df, 2, ar, ar)
	a = m.M
	if bk == ar {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = 13660
M:
	g = 43
N:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[29]))), 0, 1))))
	if bl == 47 {
		goto h
	}
	if bl == 92 {
		goto h
	}
	g = g + -1
	goto N
e:
	*I(p.Add(a, v(u(c))+88)) = c + 144
	bR = c + 88
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if H == 0 {
		goto O
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if H == bS {
		aP = H
		bV = Y
		goto P
	}
	bT = bS
Q:
	aO = bT + -56
	Fn45325(m, aO)
	a = m.M
	if aO != H {
		bT = aO
		goto Q
	}
	bU = *I(p.Add(a, u(bR)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	aP = eA
	bV = bU
P:
	*I(p.Add(a, v(u(Y))+4)) = H
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 4)))
	Fn9018(m, aP, eB-aP)
	a = m.M
O:
	m.G0 = c + 160
	return aN
R:
	ey = Fn9629(m, f)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto S
	}
	aN = 2
	goto e
i:
	er = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < er {
		goto T
	}
	es = *I(p.Add(a, v(u(c))+32))
	et = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, es, et&2147483647)
	a = m.M
T:
	eu = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < eu {
		goto U
	}
	ev = *I(p.Add(a, v(u(c))+48))
	ew = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ev, ew&2147483647)
	a = m.M
U:
	if bQ != 0 {
		aN = 1
		goto e
	}
	ex = *I(p.Add(a, v(u(l0))+v(k[30])))
	*I(p.Add(a, v(u(l0))+v(k[30]))) = ex + 1
	aN = 0
	goto e
b:
	eo = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = c + 144
	bL = c + 72
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if G == 0 {
		goto V
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if G == bM {
		aM = G
		bP = X
		goto W
	}
	bN = bM
X:
	aL = bN + -56
	Fn45325(m, aL)
	a = m.M
	if aL != G {
		bN = aL
		goto X
	}
	bO = *I(p.Add(a, u(bL)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	aM = ep
	bP = bO
W:
	*I(p.Add(a, v(u(X))+4)) = G
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	Fn9018(m, aM, eq-aM)
	a = m.M
V:
	{
		m.ExcTag = u(eo)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
S:
	return 0
c:
	cQ = i(m.ExcTag)
	eH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < cR {
		goto Y
	}
	cS = *I(p.Add(a, v(u(d))+36))
	cT = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, cS, cT&2147483647)
	a = m.M
Y:
	cU = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < cU {
		goto Z
	}
	cV = *I(p.Add(a, v(u(d))+20))
	cW = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, cV, cW&2147483647)
	a = m.M
Z:
	cX = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < cX {
		goto aa
	}
	cY = *I(p.Add(a, v(u(d))+8))
	cZ = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, cY, cZ&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(eH)
		m.ExcPending = 1
	}
	goto b
t:
	b9 = i(m.ExcTag)
	eD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))))
	if -1 < ca {
		goto ab
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cc = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(eD)
		m.ExcPending = 1
	}
	goto c
a:
	cN = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = aT
	a9 = c + 156
	N = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if A == 0 {
		goto ac
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if A == ba {
		an = A
		bd = N
		goto ad
	}
	bb = ba
ae:
	am = bb + -56
	Fn45325(m, am)
	a = m.M
	if am != A {
		bb = am
		goto ae
	}
	bc = *I(p.Add(a, u(a9)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	an = cO
	bd = bc
ad:
	*I(p.Add(a, v(u(N))+4)) = A
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4)))
	Fn9018(m, an, cP-an)
	a = m.M
ac:
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	goto c
x:
	if o == w {
		z = q
		ak = L
		goto af
	}
	ai = q
	aj = o
ag:
	Fn45548(m, ai, aj)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a4 = 56
	a5 = ai + a4
	a6 = aj + a4
	if a6 != w {
		ai = a5
		aj = a6
		goto ag
	}
	cy = *I(p.Add(a, v(u(c))+148))
	z = a5
	ak = cy
af:
	if z == ak {
		l = z
		goto d
	}
	a7 = ak
ah:
	e = a7 + -56
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	if -1 < cz {
		goto ai
	}
	cA = *I(p.Add(a, v(u(e))+44))
	cB = *I(p.Add(a, v(u(e))+52))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
ai:
	cC = i(*S(p.Add(a, v(u(e))+39)))
	if -1 < cC {
		goto aj
	}
	cD = *I(p.Add(a, v(u(e))+28))
	cE = *I(p.Add(a, v(u(e))+36))
	Fn9018(m, cD, cE&2147483647)
	a = m.M
aj:
	cF = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < cF {
		goto ak
	}
	cG = *I(p.Add(a, v(u(e))+12))
	cH = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, cG, cH&2147483647)
	a = m.M
ak:
	cI = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < cI {
		goto al
	}
	cJ = *I(p.Add(a, u(e)))
	cK = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cJ, cK&2147483647)
	a = m.M
al:
	if e != z {
		a7 = e
		goto ah
	}
	l = z
	goto d
w:
	h = c + 144
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if x == 0 {
		goto am
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if x == aY {
		ag = x
		goto an
	}
	aZ = aY
ao:
	af = aZ + -56
	Fn45325(m, af)
	a = m.M
	if af != x {
		aZ = af
		goto ao
	}
	cn = *I(p.Add(a, u(h)))
	ag = cn
an:
	*I(p.Add(a, v(u(h))+4)) = x
	co = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn9018(m, ag, co-ag)
	a = m.M
	*I(p.Add(a, v(u(h))+8)) = 0
	*J(p.Add(a, u(h))) = 0
am:
	if u(ab) < 76695845 {
		goto ap
	}
	Fn45375(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cm = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = ae
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto a
ap:
	cq = *I(p.Add(a, v(u(c))+152))
	cr = *I(p.Add(a, v(u(c))+144))
	a0 = base.I32_div_s(cq-cr, i(56))
	a1 = a0 << 1
	if u(ab) < u(a1) {
		goto ar
	}
	a2 = ab
as:
	if u(a0) < 38347922 {
		goto at
	}
	ah = 76695844
au:
	if u(ah) < 76695845 {
		goto av
	}
	Fn45375(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto aq
av:
	a3 = ah * 56
	y = Fn9012(m, a3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+148)) = y
	*I(p.Add(a, v(u(c))+144)) = y
	*I(p.Add(a, v(u(c))+152)) = y + a3
	cu = Fn45374(m, c+144, o, w, y)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto aw
	}
	l = cu
	goto d
ar:
	a2 = a1
	goto as
at:
	ah = a2
	goto au
aw:
	cw = i(m.ExcTag)
	eF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = y
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(eF)
		m.ExcPending = 1
	}
	goto a
B:
	a8 = 0
	goto C
K:
	if l1 != 0 {
		goto ax
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9680, 4)))
	if u(bq) < u(db) {
		aC = bq
		goto ay
	}
ax:
	br = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9680, 4))) = br
	aC = br
ay:
	aD = r + aC*56
	aE = aD + 12
	dt = i(*S(p.Add(a, base.MemoryEA(m, v(u(aD)), 23, 1))))
	if dt < 0 {
		goto az
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aD+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = du
	eJ = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*J(p.Add(a, v(u(c))+48)) = eJ
	bs = r
	bt = aC
aA:
	t = bs + bt*56
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	dB = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 39, 1))))
	if dB < 0 {
		goto aB
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(t+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = dC
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = eK
aC:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9708, 4)))
	dG = 0
	dH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bu+4, i(0), 4))), base.Ui32(dG), base.Ui32(i(2147483647))))
	if dH != 0 {
		bQ = 1
		goto i
	}
	dI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))) = b(dI)
	R = l0 + 1168
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if dJ&15 != 0 {
		goto aD
	}
	bv = 0
	dK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, R, i(4), 4))), base.Ui32(bv), base.Ui32(i(10))))
	if dK == bv {
		goto aE
	}
aD:
	dL = Fn9547(m, R, 0)
	a = m.M
aE:
	dM = *I(p.Add(a, v(u(l0))+v(k[31])))
	aF = dM + 1168
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if dN&15 != 0 {
		goto aF
	}
	bw = 0
	dO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aF, i(4), 4))), base.Ui32(bw), base.Ui32(i(10))))
	if dO == bw {
		goto aG
	}
aF:
	dP = Fn9547(m, aF, 0)
	a = m.M
aG:
	bx = 0
	dQ = *I(p.Add(a, v(u(c))+48))
	dR = i(*S(p.Add(a, v(u(c))+59)))
	if dR < bx {
		goto aH
	}
	by = c + 48
aI:
	D = bx
aJ:
	bz = l0 + D
	if D == 255 {
		goto aK
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(by+D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bz+1710)), 0, 1))) = b(bA)
	if bA != 0 {
		D = D + 1
		goto aJ
	}
aL:
	*I(p.Add(a, v(u(l0))+v(k[32]))) = dA
	T = 0
	dT = *I(p.Add(a, v(u(c))+36))
	V = i(*S(p.Add(a, v(u(c))+43)))
	dU = base.B2i32(V < T)
	if V < T {
		goto aM
	}
	bB = V
aN:
	if bB == 0 {
		goto j
	}
	dV = *I(p.Add(a, v(u(c))+32))
	if V < T {
		goto aO
	}
	bC = c + 32
aP:
	E = T
aQ:
	bD = l0 + 8333 + E
	if E == 191 {
		goto aR
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC+E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))) = b(bE)
	if bE != 0 {
		E = E + 1
		goto aQ
	}
j:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10273, 1))) = b(aG)
	dX = *I(p.Add(a, v(u(l0))+v(k[31])))
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(dX)), 6880, 8)))
	*B(p.Add(a, v(u(l0))+v(k[33]))) = b(aG)
	bY = 4
	if v(bY) < v(bX) {
		goto aS
	}
	bZ = bY
aT:
	*J(p.Add(a, v(u(l0))+v(k[34]))) = bZ
	dY = 1500
	dZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1500), 4)))))
	d0 = *I(p.Add(a, v(u(l0))+v(k[31])))
	d1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d0, i(1500), 4)))))
	d2 = 0
	bF = base.B2i32(dZ != d2)
	d3 = *I(p.Add(a, base.MemoryEA(m, 0, 17703612, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 100, 4)))
	if u(d4+-4) < 4294967293 {
		bG = bF
		goto aU
	}
	d5 = i(*B(p.Add(a, v(u(l0))+v(k[35]))))
	bG = d5<<3&8 | bF
aU:
	if bG&1 != 0 {
		aI = aG
		goto k
	}
	bH = 0
	aH = 1
	d6 = Fn45810(m, l0, aH, aH, aH, bH)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto l
	}
	if d6 == 0 {
		aI = bH
		goto k
	}
	*I(p.Add(a, v(u(c))+16)) = 15340
	Fn52178(m, 1380, 0, c+16)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto l
	}
	aI = 1
k:
	d9 = *I(p.Add(a, v(u(l0))+v(k[31])))
	ea = Fn9550(m, d9+1168)
	a = m.M
	eb = Fn9550(m, R)
	a = m.M
	bI = *I(p.Add(a, v(u(l0))+v(k[36])))
	ec = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))) = b(ec)
	W = bI + 4
aV:
	b0++
	if b0&16383 == 0 {
		base.SpinRelax()
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	bJ = 0
	aJ = F & 2147483647
	if aJ == 1 {
		goto aW
	}
	bK = F + -1
aX:
	if aJ == 2147483647 {
		goto aY
	}
	aK = bK
aZ:
	ee = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), base.Ui32(F), base.Ui32(aK)))
	if F != ee {
		goto aV
	}
	if aK != 0 {
		goto m
	}
	if ed != 0 {
		goto a0
	}
	if -1 < F {
		goto m
	}
a0:
	ef = Fn9368(m, W, aJ)
	a = m.M
m:
	bQ = aI
	goto i
h:
	as = 0
	if g == 38 {
		goto a1
	}
	if g != 16 {
		s = as
		goto f
	}
a1:
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[37]))), 0, 1))))
	if dg != 112 {
		s = as
		goto f
	}
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[38]))), 0, 1))))
	if dh != 108 {
		s = as
		goto f
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[39]))), 0, 1))))
	if di == 95 {
		goto a2
	}
	bm = 0
a3:
	s = bm
f:
	if s == 0 {
		goto n
	}
	dj = *I(p.Add(a, u(f)))
	at = 0
	au = Fn64572(m, dj, 512, at, at)
	a = m.M
	if au == at {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = s
	dk = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = dk
n:
	dl = *I(p.Add(a, u(f)))
	av = 0
	bn = Fn64572(m, dl, 128, av, av)
	a = m.M
	if bn == av {
		goto a4
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = 153
a4:
	Q = 43
a5:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[29]))), 0, 1))))
	if bo == 47 {
		goto o
	}
	if bo == 92 {
		goto o
	}
	aw = -1
	bp = Q + aw
	if bp != aw {
		Q = bp
		goto a5
	}
	ax = aw
a6:
	dm = *I(p.Add(a, u(f)))
	ay = 0
	az = Fn64572(m, dm, 64, ay, ay)
	a = m.M
	if az == ay {
		goto a7
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = 42 - ax
	*I(p.Add(a, u(az))) = ax + 507898
a7:
	dn = *I(p.Add(a, u(f)))
	aA = 0
	aB = Fn64572(m, dn, 256, aA, aA)
	a = m.M
	if aB == aA {
		goto a8
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4))) = 21
	*I(p.Add(a, u(aB))) = 224886
a8:
	*I(p.Add(a, v(u(c))+8)) = 311421
	*I(p.Add(a, v(u(c))+4)) = 482798
	*I(p.Add(a, u(c))) = aS
	do = Fn9627(m, f, 13660, c)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a9
	}
	goto R
a2:
	bm = 305676
	goto a3
a9:
	dq = i(m.ExcTag)
	eI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dr = Fn9629(m, f)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	{
		m.ExcTag = u(dq)
		m.ExcVals[0] = v(eI)
		m.ExcPending = 1
	}
	goto b
o:
	ax = Q
	goto a6
az:
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	Fn7948(m, c+48, dv, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	dy = *I(p.Add(a, v(u(l0))+v(k[30])))
	dz = *I(p.Add(a, v(u(c))+144))
	bs = dz
	bt = dy
	goto aA
p:
	ek = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	el = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < el {
		goto ba
	}
	em = *I(p.Add(a, v(u(c))+48))
	en = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, em, en&2147483647)
	a = m.M
ba:
	{
		m.ExcTag = u(ek)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto b
aB:
	dD = *I(p.Add(a, v(u(t))+28))
	dE = *I(p.Add(a, v(u(t))+32))
	Fn7948(m, c+32, dD, dE)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto p
	}
	goto aC
l:
	eg = i(m.ExcTag)
	eL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < eh {
		goto bb
	}
	ei = *I(p.Add(a, v(u(c))+32))
	ej = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ei, ej&2147483647)
	a = m.M
bb:
	{
		m.ExcTag = u(eg)
		m.ExcVals[0] = v(eL)
		m.ExcPending = 1
	}
	goto p
aH:
	by = dQ
	goto aI
aK:
	dS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bz+1710)), 0, 1))) = b(dS)
	goto aL
aM:
	bB = dT
	goto aN
aO:
	bC = dV
	goto aP
aR:
	dW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))) = b(dW)
	goto j
aS:
	bZ = bX
	goto aT
aW:
	bK = bJ
	goto aX
aY:
	aK = bJ
	goto aZ
}
func Fn48247(m *base.Module, l0 int32) int32 {
	a := m.M
	var aO, c, ae, f, g, aP, z, aQ, aR, aS, aT, e, aU, aV, aW, aX i
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, n i
	var bd, o, be, af, bf, bg, bh, bi, bj, bk, bl, R, bm, A, bn, C i
	var h, bo, E, bp, ag, bq, ah, br, ai, T, U, V, aj, ak, al, am i
	var an, W, bs, bt, bu, F, bv, G, bw, H, bx, ao, by, ap, bz, aq i
	var X, Y, Z, ar, as, at, au, av, aa, bA, bB, bC, bD, bE, bF, k i
	var bG, bH, K, bI, ab, bJ, aw, ac, ax, ay, bK, bL, bM, bN, bO, bP i
	var bQ, az, bR, L, bS, aA, bT, aB, bU, bV, bW, bX, bY, bZ, b0, b1 i
	var aC, N, b2, b3, O, b4, aD, b5, aE, b6, b7, b8, b9, ca, cb, cc i
	var cd, P, ce, aF, cf, aG, cg, ch, ci, cj, aH, ck, cl, cm, cn, co i
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE i
	var cF, cG, cH, q, cI, r, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS i
	var cT, cU, s, cV, t, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 i
	var c7, w, c8, x, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk i
	var dl, dm, dn, do, dp, dq, Q, aI, dr, aJ, ds, dt, du, dv, dw, l i
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, y, dG, dH, aK, aL, dI, dJ i
	var dK, dL, dM, dN i
	var ad, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 j
	var aM, d3, d4, aN d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, a8, bb, bn, bp, bv, bx, bA, bC, bI, bK, bS, b4, ce, cn, dt
	_, _, _ = dH, dK, dM
	aO = m.G0
	c = aO - 576
	m.G0 = c
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = ad
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	ae = l0 + 44
	base.MemoryFill(m, ae, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11039608
	f = l0 + 4
	g = Fn23158(m, c+424)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	z = g + 8
	aQ = Fn9639(m, z, 747444, 13)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto f
	}
	Fn43003(m, c+380)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto f
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 4)))
	e = aT
p:
	if e != 0 {
		goto q
	}
	aU = Fn9639(m, z, 1493023, 69)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9639(m, aU, 1553880, 2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9639(m, aW, 1492974, 48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9639(m, aY, 1553880, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn9639(m, a0, 1492921, 52)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9639(m, a2, 1553880, 2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9639(m, a4, 1492874, 46)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9639(m, a6, 919950, 25)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn48248(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn12400(m, l0+8, 18389172)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	n = Fn11138(m, c+20, 928387)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	o = Fn11138(m, c+8, 928387)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto g
	}
	af = 0
	Fn48023(m, f, af, n, o, af)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto r
	}
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cE {
		goto s
	}
	cF = *I(p.Add(a, u(o)))
	Fn9058(m, cF)
	a = m.M
s:
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cG {
		goto t
	}
	cH = *I(p.Add(a, u(n)))
	Fn9058(m, cH)
	a = m.M
t:
	q = Fn11138(m, c+20, 923135)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	r = Fn11138(m, c+8, 923135)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto h
	}
	Fn48023(m, f, 1, q, r, 0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto u
	}
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < cR {
		goto v
	}
	cS = *I(p.Add(a, u(r)))
	Fn9058(m, cS)
	a = m.M
v:
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < cT {
		goto w
	}
	cU = *I(p.Add(a, u(q)))
	Fn9058(m, cU)
	a = m.M
w:
	s = Fn11138(m, c+20, 811945)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	t = Fn11138(m, c+8, 811945)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto i
	}
	Fn48023(m, f, 2, s, t, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto x
	}
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < c4 {
		goto y
	}
	c5 = *I(p.Add(a, u(t)))
	Fn9058(m, c5)
	a = m.M
y:
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < c6 {
		goto z
	}
	c7 = *I(p.Add(a, u(s)))
	Fn9058(m, c7)
	a = m.M
z:
	w = Fn11138(m, c+20, 846995)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	x = Fn11138(m, c+8, 846995)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto j
	}
	Fn48023(m, f, 3, w, x, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto A
	}
	dh = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < dh {
		goto B
	}
	di = *I(p.Add(a, u(x)))
	Fn9058(m, di)
	a = m.M
B:
	dj = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < dj {
		goto C
	}
	dk = *I(p.Add(a, u(w)))
	Fn9058(m, dk)
	a = m.M
C:
	Fn23159(m, c+20, g+12, c+8)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	Fn25388(m, ae, c+20)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto D
	}
	dD = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < dD {
		goto E
	}
	dE = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, dE)
	a = m.M
E:
	dF = *I(p.Add(a, v(u(c))+392))
	y = dF
F:
	if y == 0 {
		goto k
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	dH = Fn43015(m, y+8)
	a = m.M
	Fn9058(m, y)
	a = m.M
	y = dG
	goto F
e:
	dv = i(m.ExcTag)
	d2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11039656
	dw = m.G0
	l = dw - 16
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11028624
	dx = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 75, 1))))
	if -1 < dx {
		goto G
	}
	dy = *I(p.Add(a, v(u(f))+64))
	Fn9058(m, dy)
	a = m.M
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = l0 + 56
	Fn23093(m, l+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l0 + 44
	Fn23093(m, l+12)
	a = m.M
	dz = *I(p.Add(a, v(u(f))+32))
	Fn46651(m, l0+32, dz)
	a = m.M
	dA = *I(p.Add(a, v(u(f))+20))
	Fn46652(m, l0+20, dA)
	a = m.M
	*I(p.Add(a, u(f))) = 11028864
	dB = i(*S(p.Add(a, v(u(f))+15)))
	if -1 < dB {
		goto H
	}
	dC = *I(p.Add(a, v(u(f))+4))
	Fn9058(m, dC)
	a = m.M
H:
	m.G0 = l + 16
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(d2)
		m.ExcPending = 1
	}
l:
	return 0
f:
	ds = i(m.ExcTag)
	d1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dt = Fn23160(m, g)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto e
	}
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(d1)
		m.ExcPending = 1
	}
	goto e
a:
	dq = i(m.ExcTag)
	d0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = c + 380
	aI = 0
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	Fn43013(m, Q, dr)
	a = m.M
	aJ = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(Q))) = aI
	if aJ == aI {
		goto I
	}
	Fn9058(m, aJ)
	a = m.M
I:
	{
		m.ExcTag = u(dq)
		m.ExcVals[0] = v(d0)
		m.ExcPending = 1
	}
	goto f
q:
	R = e + 8
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	bn = base.B2i32(A < 0)
	if A < 0 {
		goto J
	}
	C = A
K:
	h = *I(p.Add(a, v(u(c))+392))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 19, 1))))
	bp = base.B2i32(E < 0)
	if E < 0 {
		goto L
	}
	ag = E
M:
	if C != ag {
		goto c
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if A < 0 {
		goto N
	}
	ah = R
O:
	br = *I(p.Add(a, v(u(h))+8))
	if E < 0 {
		goto P
	}
	ai = h + 8
Q:
	T = 0
	if C == T {
		W = T
		goto m
	}
	U = ah
	V = ai
	aj = C
R:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if ak != al {
		goto S
	}
	am = 1
	an = aj + -1
	if an != 0 {
		U = U + am
		V = V + am
		aj = an
		goto R
	}
	W = T
m:
	if W != 0 {
		goto c
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if bs != bt {
		goto c
	}
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	d3 = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	if base.F64_ne(aM, d3) != 0 {
		goto c
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 51, 1))))
	bv = base.B2i32(F < 0)
	if F < 0 {
		goto T
	}
	G = F
U:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 51, 1))))
	bx = base.B2i32(H < 0)
	if H < 0 {
		goto V
	}
	ao = H
W:
	if G != ao {
		goto c
	}
	by = *I(p.Add(a, v(u(e))+40))
	if F < 0 {
		goto X
	}
	ap = e + 40
Y:
	bz = *I(p.Add(a, v(u(h))+40))
	if H < 0 {
		goto Z
	}
	aq = h + 40
aa:
	X = 0
	if G == X {
		aa = X
		goto n
	}
	Y = ap
	Z = aq
	ar = G
ab:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if as != at {
		goto ac
	}
	au = 1
	av = ar + -1
	if av != 0 {
		Y = Y + au
		Z = Z + au
		ar = av
		goto ab
	}
	aa = X
n:
	if aa == 0 {
		aN = aM
		goto ad
	}
c:
	bA = Fn9639(m, z, 1409934, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d4 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	aN = d4
ad:
	bC = Fn65636(m, aN, 17, 1, c+32, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn9639(m, z, 1500058, 2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	k = Fn9646(m, c+20, 9359917)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, v(u(e))+12))
	K = i(*S(p.Add(a, v(u(e))+19)))
	bI = base.B2i32(K < 0)
	if K < 0 {
		goto ae
	}
	ab = K
af:
	if ab == 0 {
		goto ag
	}
	bJ = *I(p.Add(a, v(u(e))+8))
	if K < 0 {
		goto ah
	}
	aw = R
ai:
	ac = aw
	ax = ab
aj:
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if ay != 39 {
		goto ak
	}
	bK = Fn7953(m, k, 1493093, 2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto o
	}
al:
	az = ax + -1
	if az != 0 {
		ac = ac + 1
		ax = az
		goto aj
	}
ag:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	L = i(*S(p.Add(a, v(u(c))+31)))
	bS = base.B2i32(L < 0)
	if L < 0 {
		goto am
	}
	aA = k
an:
	bT = *I(p.Add(a, v(u(c))+24))
	if L < 0 {
		goto ao
	}
	aB = L
ap:
	bU = Fn9639(m, bE, aA, aB)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto d
	}
	bW = Fn9639(m, bU, 1409926, 2)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto d
	}
	bY = 34
	*B(p.Add(a, v(u(c))+8)) = b(bY)
	bZ = Fn9639(m, bW, c+8, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto d
	}
	b1 = *I(p.Add(a, v(u(e))+24))
	if b1 != 0 {
		goto aq
	}
	aC = 833249
ar:
	N = Fn9646(m, c+8, aC)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = i(*S(p.Add(a, v(u(c))+19)))
	b4 = base.B2i32(O < 0)
	if O < 0 {
		goto as
	}
	aD = N
at:
	b5 = *I(p.Add(a, v(u(c))+12))
	if O < 0 {
		goto au
	}
	aE = O
av:
	b6 = Fn9639(m, bZ, aD, aE)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	b8 = Fn9639(m, b6, 1409926, 2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ca = 34
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 575, 1))) = b(ca)
	cb = Fn9639(m, b8, c+575, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 51, 1))))
	ce = base.B2i32(P < 0)
	if P < 0 {
		goto aw
	}
	aF = e + 40
ax:
	cf = *I(p.Add(a, v(u(e))+44))
	if P < 0 {
		goto ay
	}
	aG = P
az:
	cg = Fn9639(m, cb, aF, aG)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	ci = Fn9639(m, cg, 1409926, 2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	aH = c + 32
	ck = Fn9478(m, aH)
	a = m.M
	cl = Fn9639(m, ci, aH, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	cn = Fn9639(m, cl, 747386, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	cx = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < cx {
		goto aA
	}
	cy = *I(p.Add(a, u(N)))
	cz = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cy, cz&2147483647)
	a = m.M
aA:
	cA = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < cA {
		goto aB
	}
	cB = *I(p.Add(a, u(k)))
	cC = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
aB:
	cD = *I(p.Add(a, u(e)))
	e = cD
	goto p
g:
	bj = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bk {
		goto aC
	}
	bl = *I(p.Add(a, u(n)))
	Fn9058(m, bl)
	a = m.M
aC:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto a
r:
	bg = i(m.ExcTag)
	dO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bh {
		goto aD
	}
	bi = *I(p.Add(a, u(o)))
	Fn9058(m, bi)
	a = m.M
aD:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(dO)
		m.ExcPending = 1
	}
	goto g
J:
	C = bm
	goto K
L:
	ag = bo
	goto M
N:
	ah = bq
	goto O
P:
	ai = br
	goto Q
S:
	W = ak - al
	goto m
T:
	G = bu
	goto U
V:
	ao = bw
	goto W
X:
	ap = by
	goto Y
Z:
	aq = bz
	goto aa
ac:
	aa = as - at
	goto n
ae:
	ab = bH
	goto af
ah:
	aw = bJ
	goto ai
o:
	bN = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < bO {
		goto aE
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bQ = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
aE:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	goto a
ak:
	Fn7959(m, k, ay)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto o
	}
	goto al
d:
	ct = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < cu {
		goto aF
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cw = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, cv, cw&2147483647)
	a = m.M
aF:
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
	goto a
am:
	aA = bR
	goto an
ao:
	aB = bT
	goto ap
aq:
	aC = 9359917
	goto ar
b:
	cp = i(m.ExcTag)
	dR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < cq {
		goto aG
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	cs = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, cr, cs&2147483647)
	a = m.M
aG:
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(dR)
		m.ExcPending = 1
	}
	goto d
as:
	aD = b3
	goto at
au:
	aE = b5
	goto av
aw:
	aF = cd
	goto ax
ay:
	aG = cf
	goto az
h:
	cO = i(m.ExcTag)
	dU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < cP {
		goto aH
	}
	cQ = *I(p.Add(a, u(q)))
	Fn9058(m, cQ)
	a = m.M
aH:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(dU)
		m.ExcPending = 1
	}
	goto a
u:
	cL = i(m.ExcTag)
	dT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cM = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < cM {
		goto aI
	}
	cN = *I(p.Add(a, u(r)))
	Fn9058(m, cN)
	a = m.M
aI:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(dT)
		m.ExcPending = 1
	}
	goto h
i:
	c1 = i(m.ExcTag)
	dW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < c2 {
		goto aJ
	}
	c3 = *I(p.Add(a, u(s)))
	Fn9058(m, c3)
	a = m.M
aJ:
	{
		m.ExcTag = u(c1)
		m.ExcVals[0] = v(dW)
		m.ExcPending = 1
	}
	goto a
x:
	cY = i(m.ExcTag)
	dV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < cZ {
		goto aK
	}
	c0 = *I(p.Add(a, u(t)))
	Fn9058(m, c0)
	a = m.M
aK:
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(dV)
		m.ExcPending = 1
	}
	goto i
j:
	de = i(m.ExcTag)
	dY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	df = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < df {
		goto aL
	}
	dg = *I(p.Add(a, u(w)))
	Fn9058(m, dg)
	a = m.M
aL:
	{
		m.ExcTag = u(de)
		m.ExcVals[0] = v(dY)
		m.ExcPending = 1
	}
	goto a
A:
	db = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dc = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < dc {
		goto aM
	}
	dd = *I(p.Add(a, u(x)))
	Fn9058(m, dd)
	a = m.M
aM:
	{
		m.ExcTag = u(db)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
	goto j
D:
	dn = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	do = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < do {
		goto aN
	}
	dp = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, dp)
	a = m.M
aN:
	{
		m.ExcTag = u(dn)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
	goto a
k:
	aK = *I(p.Add(a, v(u(c))+380))
	aL = 0
	*I(p.Add(a, v(u(c))+380)) = aL
	if aK == aL {
		goto aO
	}
	Fn9058(m, aK)
	a = m.M
aO:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4))) = 10274716
	*I(p.Add(a, u(g))) = 10274676
	*I(p.Add(a, v(u(g))+12)) = 10275044
	*I(p.Add(a, v(u(g))+8)) = 10274696
	dI = i(*S(p.Add(a, v(u(g))+55)))
	if -1 < dI {
		goto aP
	}
	dJ = *I(p.Add(a, v(u(g))+44))
	Fn9058(m, dJ)
	a = m.M
aP:
	*I(p.Add(a, v(u(g))+12)) = 9686480
	dK = Fn8423(m, g+16)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto l
	}
	dM = Fn8075(m, g+64)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto l
	}
	m.G0 = c + 576
	return l0
	goto k
}
func Fn48276(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, b, e, c, R, T, U, f, V, W, H, g, X, Y, K, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, h i
	var ap, aq, L, l, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, n, aJ, o, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, q, aW, aX, N, r, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, s, bg, bh, O i
	var t, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw i
	var bx, by, bz, w, bA, x, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, y, bN, z, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var bZ, A, b0, b1, b2, b3, b4, b5, b6, B, b7, b8, b9, ca, cb, cc i
	var cd, C, ce, cf, cg, ch, ci, cj, ck, D, cl, cm, cn, co, cp, cq i
	var cr, E, cs, P, ct, cu, cv, cw, cx, cy, F, cz, cA, cB, cC, cD i
	var cE, cF, d, cG, cH, cI, cJ, cK, cL, cM, cN i
	var G, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 j
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc j
	_ = T
	Q = m.G0
	b = Q - 48
	m.G0 = b
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = G
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	e = l0 + 44
	base.MemoryFill(m, e, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11040292
	c = l0 + 4
	Fn48277(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn12400(m, l0+8, 18389260)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = Fn11138(m, b+36, 895344)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if W != 0 {
		goto m
	}
	H = 9359917
n:
	g = Fn11138(m, b+12, H)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Fn48047(m, b+24, 405052, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	K = 0
	Fn48023(m, c, K, f, b+24, K)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto o
	}
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < aj {
		goto p
	}
	ak = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ak)
	a = m.M
p:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < al {
		goto q
	}
	am = *I(p.Add(a, u(g)))
	Fn9058(m, am)
	a = m.M
q:
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < an {
		goto r
	}
	ao = *I(p.Add(a, u(f)))
	Fn9058(m, ao)
	a = m.M
r:
	h = Fn11138(m, b+36, 1011216)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, k[40]))
	if aq != 0 {
		goto s
	}
	L = 9359917
t:
	l = Fn11138(m, b+12, L)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	Fn48047(m, b+24, 405256, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	Fn48023(m, c, 1, h, b+24, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto u
	}
	aD = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < aD {
		goto v
	}
	aE = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aE)
	a = m.M
v:
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aF {
		goto w
	}
	aG = *I(p.Add(a, u(l)))
	Fn9058(m, aG)
	a = m.M
w:
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aH {
		goto x
	}
	aI = *I(p.Add(a, u(h)))
	Fn9058(m, aI)
	a = m.M
x:
	n = Fn11138(m, b+36, 928345)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	o = Fn11138(m, b+24, 928333)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto f
	}
	Fn48023(m, c, 2, n, o, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto y
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aS {
		goto z
	}
	aT = *I(p.Add(a, u(o)))
	Fn9058(m, aT)
	a = m.M
z:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aU {
		goto A
	}
	aV = *I(p.Add(a, u(n)))
	Fn9058(m, aV)
	a = m.M
A:
	q = Fn11138(m, b+36, 1011877)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, k[40]))
	if aX != 0 {
		goto B
	}
	N = 9359917
C:
	r = Fn11138(m, b+12, N)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
	Fn48047(m, b+24, 405256, r)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	Fn48023(m, c, 3, q, b+24, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto D
	}
	ba = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < ba {
		goto E
	}
	bb = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bb)
	a = m.M
E:
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bc {
		goto F
	}
	bd = *I(p.Add(a, u(r)))
	Fn9058(m, bd)
	a = m.M
F:
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < be {
		goto G
	}
	bf = *I(p.Add(a, u(q)))
	Fn9058(m, bf)
	a = m.M
G:
	s = Fn11138(m, b+36, 930565)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, k[40]))
	if bh != 0 {
		goto H
	}
	O = 9359917
I:
	t = Fn11138(m, b+12, O)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto i
	}
	Fn48047(m, b+24, 405247, t)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto j
	}
	Fn48023(m, c, 4, s, b+24, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto J
	}
	bu = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < bu {
		goto K
	}
	bv = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bv)
	a = m.M
K:
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bw {
		goto L
	}
	bx = *I(p.Add(a, u(t)))
	Fn9058(m, bx)
	a = m.M
L:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < by {
		goto M
	}
	bz = *I(p.Add(a, u(s)))
	Fn9058(m, bz)
	a = m.M
M:
	w = Fn11138(m, b+36, 923012)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	x = Fn11138(m, b+24, 923000)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto k
	}
	Fn48023(m, c, 5, w, x, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto N
	}
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bJ {
		goto O
	}
	bK = *I(p.Add(a, u(x)))
	Fn9058(m, bK)
	a = m.M
O:
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bL {
		goto P
	}
	bM = *I(p.Add(a, u(w)))
	Fn9058(m, bM)
	a = m.M
P:
	y = Fn11138(m, b+36, 999847)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	z = Fn11138(m, b+24, 999835)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto l
	}
	Fn48023(m, c, 6, y, z, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto Q
	}
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bW {
		goto R
	}
	bX = *I(p.Add(a, u(z)))
	Fn9058(m, bX)
	a = m.M
R:
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bY {
		goto S
	}
	bZ = *I(p.Add(a, u(y)))
	Fn9058(m, bZ)
	a = m.M
S:
	A = Fn11138(m, b+36, 311907)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn25388(m, e, A)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto T
	}
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < b5 {
		goto U
	}
	b6 = *I(p.Add(a, u(A)))
	Fn9058(m, b6)
	a = m.M
U:
	B = Fn11138(m, b+36, 458956)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn25388(m, e, B)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto V
	}
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < cc {
		goto W
	}
	cd = *I(p.Add(a, u(B)))
	Fn9058(m, cd)
	a = m.M
W:
	C = Fn11138(m, b+36, 455946)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn25388(m, e, C)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto X
	}
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < cj {
		goto Y
	}
	ck = *I(p.Add(a, u(C)))
	Fn9058(m, ck)
	a = m.M
Y:
	D = Fn11138(m, b+36, 107109)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn25388(m, e, D)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto Z
	}
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cq {
		goto aa
	}
	cr = *I(p.Add(a, u(D)))
	Fn9058(m, cr)
	a = m.M
aa:
	E = Fn11138(m, b+36, 1433145)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	P = l0 + 56
	Fn25388(m, P, E)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto ab
	}
	cx = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < cx {
		goto ac
	}
	cy = *I(p.Add(a, u(E)))
	Fn9058(m, cy)
	a = m.M
ac:
	F = Fn11138(m, b+36, 1428477)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn25388(m, P, F)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto ad
	}
	cM = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cM {
		goto ae
	}
	cN = *I(p.Add(a, u(F)))
	Fn9058(m, cN)
	a = m.M
ae:
	m.G0 = b + 48
	return l0
a:
	cE = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11040340
	cF = m.G0
	d = cF - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < cG {
		goto af
	}
	cH = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, cH)
	a = m.M
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	cI = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, cI)
	a = m.M
	cJ = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, cJ)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	cK = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < cK {
		goto ag
	}
	cL = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, cL)
	a = m.M
ag:
	m.G0 = d + 16
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	return 0
b:
	ag = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ah {
		goto ah
	}
	ai = *I(p.Add(a, u(f)))
	Fn9058(m, ai)
	a = m.M
ah:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
m:
	H = 323968
	goto n
c:
	ad = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ae {
		goto ai
	}
	af = *I(p.Add(a, u(g)))
	Fn9058(m, af)
	a = m.M
ai:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto b
o:
	aa = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ab {
		goto aj
	}
	ac = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ac)
	a = m.M
aj:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto c
d:
	aA = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aB {
		goto ak
	}
	aC = *I(p.Add(a, u(h)))
	Fn9058(m, aC)
	a = m.M
ak:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
s:
	L = 323968
	goto t
e:
	ax = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ay {
		goto al
	}
	az = *I(p.Add(a, u(l)))
	Fn9058(m, az)
	a = m.M
al:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto d
u:
	au = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < av {
		goto am
	}
	aw = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aw)
	a = m.M
am:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto e
f:
	aP = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aQ {
		goto an
	}
	aR = *I(p.Add(a, u(n)))
	Fn9058(m, aR)
	a = m.M
an:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto a
y:
	aM = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aN {
		goto ao
	}
	aO = *I(p.Add(a, u(o)))
	Fn9058(m, aO)
	a = m.M
ao:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto f
g:
	a7 = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < a8 {
		goto ap
	}
	a9 = *I(p.Add(a, u(q)))
	Fn9058(m, a9)
	a = m.M
ap:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto a
B:
	N = 323968
	goto C
h:
	a4 = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a5 {
		goto aq
	}
	a6 = *I(p.Add(a, u(r)))
	Fn9058(m, a6)
	a = m.M
aq:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto g
D:
	a1 = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < a2 {
		goto ar
	}
	a3 = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, a3)
	a = m.M
ar:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto h
i:
	br = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bs {
		goto as
	}
	bt = *I(p.Add(a, u(s)))
	Fn9058(m, bt)
	a = m.M
as:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto a
H:
	O = 323968
	goto I
j:
	bo = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bp {
		goto at
	}
	bq = *I(p.Add(a, u(t)))
	Fn9058(m, bq)
	a = m.M
at:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto i
J:
	bl = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < bm {
		goto au
	}
	bn = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, bn)
	a = m.M
au:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto j
k:
	bG = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bH {
		goto av
	}
	bI = *I(p.Add(a, u(w)))
	Fn9058(m, bI)
	a = m.M
av:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto a
N:
	bD = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bE {
		goto aw
	}
	bF = *I(p.Add(a, u(x)))
	Fn9058(m, bF)
	a = m.M
aw:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto k
l:
	bT = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bU {
		goto ax
	}
	bV = *I(p.Add(a, u(y)))
	Fn9058(m, bV)
	a = m.M
ax:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto a
Q:
	bQ = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bR {
		goto ay
	}
	bS = *I(p.Add(a, u(z)))
	Fn9058(m, bS)
	a = m.M
ay:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto l
T:
	b2 = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < b3 {
		goto az
	}
	b4 = *I(p.Add(a, u(A)))
	Fn9058(m, b4)
	a = m.M
az:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
V:
	b9 = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < ca {
		goto aA
	}
	cb = *I(p.Add(a, u(B)))
	Fn9058(m, cb)
	a = m.M
aA:
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto a
X:
	cg = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < ch {
		goto aB
	}
	ci = *I(p.Add(a, u(C)))
	Fn9058(m, ci)
	a = m.M
aB:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto a
Z:
	cn = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < co {
		goto aC
	}
	cp = *I(p.Add(a, u(D)))
	Fn9058(m, cp)
	a = m.M
aC:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto a
ab:
	cu = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < cv {
		goto aD
	}
	cw = *I(p.Add(a, u(E)))
	Fn9058(m, cw)
	a = m.M
aD:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto a
ad:
	cB = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cC {
		goto aE
	}
	cD = *I(p.Add(a, u(F)))
	Fn9058(m, cD)
	a = m.M
aE:
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto a
}
func Fn53642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, c, a6, a7, e, E, a8, V, a9, ba, bb, bc, bd, be, F, W i
	var G, X, Y, K, Z, bf, aa, o, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, q, br, bs, bt, bu, bv, bw, r, bx, s, by, ab, bz i
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, t, bK, w, bL, bM, bN i
	var bO, bP, bQ, ac, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ad, b1 i
	var b2, ae, af, b3, L, N, b4, b5, d, b6, b7, b8, b9, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci, cj, ck, ag, cl, cm, cn, co, cp, cq, cr i
	var cs, ct, cu, cv, cw, cx, ah, cy, ai, aj, ak, al, am, an, ao, cz i
	var cA, cB, ap, cC, cD, cE, cF, cG, cH, cI, aq, cJ, cK, cL, cM, cN i
	var cO, cP, cQ, cR, cS, cT, cU, cV, x, cW, cX, cY, cZ, c0, c1, ar i
	var as, c2, at, au, av, aw, ax, ay, az, c3, c4, c5, aA, c6, aB, aC i
	var y, c7, c8, z, c9, da, db, dc, dd, de, df, O, dg, dh, di, P i
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw i
	var aD, Q, aE, n, g, A, aF, aG, aH, aI, aJ, aK, aL, R, dx, dy j
	var dz, f, aM, aN, aO, aP, aQ, aR, aS, dA, dB, dC, dD, dE, dF, S j
	var aT, C, l, aU, aV, D, aW, aX, aY, aZ, a0, T, dG, a1, a2, a3 j
	var a4, dH j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bv, bz, bD, bG, bI, bL, bN, bP, bS, bU, bX, bZ, ce, co, cr
	_, _, _, _, _, _, _, _, _, _, _ = cv, cw, cM, cP, cT, cU, c0, de, dn, dp, du
	a5 = m.G0
	c = a5 - 192
	m.G0 = c
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	e = a6 + a7*9120
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 252, 4)))
	Fn52871(m, c+32, E+16, c+191)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	V = c + 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	aE = 0
	n = 4294967295
	g = 32
	A = aD&n*1048577 + j(v(aD)>>(uint(g)%64)) ^ 1653893711
	aF = j(v(A) >> (uint(g) % 64))
	aG = j(v(Q) >> (uint(g) % 64))
	aH = A & n
	aI = Q & n
	aJ = aH * aI
	aK = j(v(aJ)>>(uint(g)%64)) + aH*aG
	aL = aK&n + aF*aI
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = aE*Q + aE*A + aF*aG + j(v(aK)>>(uint(g)%64)) + j(v(aL)>>(uint(g)%64))
	*J(p.Add(a, u(V))) = aL<<(uint(g)%64) | aJ&n
	R = *J(p.Add(a, v(u(c))+32))
	dx = *J(p.Add(a, v(u(c))+24))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	bb = base.AtomicLoad32_8u(m, l0, i(20))
	if bb != 0 {
		goto k
	}
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	if bc != 0 {
		goto l
	}
	Fn53656(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8916, 4)))
	*I(p.Add(a, v(u(e))+v(k[41]))) = be + 1
	F = i(*B(p.Add(a, v(u(l0))+21)))
	if 7 < u(F) {
		goto b
	}
	if F == 1 {
		goto d
	}
	if F != 5 {
		goto m
	}
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	*J(p.Add(a, v(u(l0))+232)) = dy + 1
	W = *I(p.Add(a, v(u(l0))+64))
	if W == 0 {
		goto n
	}
	G = *I(p.Add(a, v(u(l0))+184))
	if l1 == 0 {
		goto o
	}
	dz = *J(p.Add(a, v(u(l0))+48))
	if base.B2i32(dz == 0) == 0 {
		goto p
	}
o:
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 2))))
	Y = 8
	K = (X<<(uint(Y)%32) | i(u(X)>>(uint(Y)%32))) & 65535
	if 29 < u(K) {
		goto i
	}
	Z = i(1) << (uint(K) % 32)
	if Z&1040188201 != 0 {
		goto q
	}
	if Z&530432 == 0 {
		goto i
	}
b:
	r = Fn53661(m, e, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if l0 == r {
		goto j
	}
	s = Fn52838(m, c+32, 1, 11962)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150416
	ab = s + 4
	bz = Fn9639(m, ab, 1526015, 5)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto f
	}
	bB = Fn59032(m, ab, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto f
	}
	bD = Fn9639(m, bB, 416600, 28)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto f
	}
	bI = Fn59015(m, s)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if r == 0 {
		goto j
	}
	t = Fn52838(m, c+32, 1, 11963)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150416
	w = t + 4
	bL = Fn9639(m, w, 1519135, 28)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	bN = Fn8133(m, w, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	bP = Fn9639(m, w, 1520585, 4)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	ac = Fn59032(m, w, r)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	bS = Fn9639(m, ac, 1511614, 14)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	bU = Fn8133(m, ac, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	bZ = Fn59015(m, t)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
j:
	dE = j(*U(p.Add(a, v(u(l0))+4)))
	dF = j(*U(p.Add(a, u(l0))))
	ad = *I(p.Add(a, v(u(e))+252))
	Fn52871(m, c+32, ad+16, c+191)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	S = *J(p.Add(a, v(u(c))+40))
	aT = 0
	C = dE + dF*1048577 ^ 1653893711
	l = 32
	aU = j(v(C) >> (uint(l) % 64))
	aV = j(v(S) >> (uint(l) % 64))
	D = 4294967295
	aW = C & D
	aX = S & D
	aY = aW * aX
	aZ = j(v(aY)>>(uint(l)%64)) + aW*aV
	a0 = aZ&D + aU*aX
	*J(p.Add(a, v(u(c))+8)) = aT*S + aT*C + aU*aV + j(v(aZ)>>(uint(l)%64)) + j(v(a0)>>(uint(l)%64))
	*J(p.Add(a, u(c))) = a0<<(uint(l)%64) | aY&D
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	T = *J(p.Add(a, v(u(c))+32))
	dG = *J(p.Add(a, v(u(c))+8))
	a1 = C - T*dG
	if v(a1) < v(T) {
		goto r
	}
	a2 = T
s:
	ae = b2 + base.I32_wrap_i64(a1-a2)<<2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if af != l0 {
		goto t
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, u(ae))) = b3
u:
	a3 = A - R*dx
	if v(a3) < v(R) {
		goto v
	}
	a4 = R
w:
	d = ba + (a9+-1)&base.I32_wrap_i64(a3-a4)*72
	b6 = i(*B(p.Add(a, v(u(l0))+21)))
	switch b6 + -1 {
	case 0:
		goto x
	default:
	case 4:
		goto y
	}
	Fn58989(m, 0, 504031, 2301)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
z:
	de = Fn59015(m, q)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	O = *I(p.Add(a, k[42]))
	dg = i(*H(p.Add(a, v(u(l0))+12)))
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+14)), 0, 1))))
	Fn59095(m, O, G, (dg|dh<<16)&131071)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	P = Fn52838(m, c+32, 1, 11961)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 11150416
	dk = Fn53666(m, P)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto A
	}
	dp = Fn59015(m, dk)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *I(p.Add(a, v(u(l0))+64))
	ds = *I(p.Add(a, v(u(l0))+8))
	Fn59095(m, O, dr, ds&131071)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = Fn9415(m, 10, O)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn58989(m, 0, 504031, 2152)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if u(K+-17853) < 3 {
		goto b
	}
	q = Fn52838(m, c+32, 1, 11960)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150416
	bs = Fn9639(m, q+4, 1026868, 48)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto B
	}
	goto z
p:
	Fn58989(m, 1464097, 504031, 2107)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 1084947, 504031, 2091)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 925130, 504031, 2090)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 0, 504031, 2191)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if dA == 0 {
		goto b
	}
	Fn58989(m, 1464105, 504031, 2180)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if l2 != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+184))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 25, 1))))
	if (bg<<8|bh)&65534 != 17854 {
		goto d
	}
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 2))))
	if bi != 0 {
		goto d
	}
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, k[43]))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 66, 8)))
	aM = 56
	aN = 65280
	aO = 40
	aP = 16711680
	aQ = 24
	aR = 4278190080
	aS = 8
	*J(p.Add(a, v(u(c))+40)) = f<<(uint(aM)%64) | f&aN<<(uint(aO)%64) | (f&aP<<(uint(aQ)%64) | f&aR<<(uint(aS)%64)) | (j(v(f)>>(uint(aS)%64))&aR | j(v(f)>>(uint(aQ)%64))&aP | (j(v(f)>>(uint(aO)%64))&aN | j(v(f)>>(uint(aM)%64))))
	*I(p.Add(a, v(u(c))+32)) = bj
	Fn53665(m, bk, c+32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
q:
	if l1 != 0 {
		goto b
	}
	bf = *I(p.Add(a, v(u(l0))+8))
	aa = bf & 131071
	if aa == 0 {
		goto b
	}
	base.MemoryCopy(m, W, G, aa)
	goto b
B:
	bu = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = Fn59015(m, q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	goto a
f:
	bF = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = Fn59015(m, s)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	goto a
c:
	bW = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = Fn59015(m, t)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto a
t:
	L = af
C:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if N == l0 {
		goto D
	}
	if N != 0 {
		L = N
		goto C
	}
	Fn58989(m, 1059465, 504031, 2221)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a2 = 0
	goto s
D:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(L))+24)) = b5
	goto u
v:
	a4 = 0
	goto w
E:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn58989(m, 1470870, 504031, 2229)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn58989(m, 537776, 504031, 2228)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 192
	return z
y:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	ap = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(cB)), 4, 4))) = ap
	cC = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, base.MemoryEA(m, v(u(cC)), 34, 4))) = ap
	cD = 7
	*B(p.Add(a, v(u(l0))+21)) = b(cD)
	cE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if cE != 0 {
		goto I
	}
	cF = 0
	base.AtomicStore32_8(m, d, i(5), cF)
I:
	cG = 0
	cH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if cH == cG {
		goto J
	}
	cI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if cI != -268435456 {
		goto K
	}
J:
	aq = 536870912
	cJ = 0
	cK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(aq)))
	if cK+aq <= cJ {
		goto E
	}
	cL = base.AtomicLoad32_8u(m, d, i(4))
	if cL != 1 {
		goto g
	}
	cM = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn57688(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = 0
	cQ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[44])) = cQ + 1
g:
	cV = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(240), 4))), u(cV))
	x = 1
	cW = base.AtomicLoad32_8u(m, l0, i(256))
	if cW != x {
		goto L
	}
	cX = 0
	base.AtomicStore32_8(m, l0, i(256), cX)
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	Fn57688(m, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = 0
	c1 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[44])) = c1 + 1
L:
	if l1 == 0 {
		z = x
		goto e
	}
	ar = *I(p.Add(a, v(u(l0))+64))
	if ar == 0 {
		z = x
		goto e
	}
	as = 0
	*I(p.Add(a, v(u(l0))+64)) = as
	c2 = *I(p.Add(a, v(u(l0))+8))
	at = c2 & 131071
	if u(at) < 1025 {
		az = as
		goto M
	}
	au = 1024
	av = 0
N:
	aw = 1
	ax = av + aw
	ay = au << (uint(aw) % 32)
	if u(ay) < u(at) {
		au = ay
		av = ax
		goto N
	}
	az = ax
M:
	Fn55757(m, e, ar, az, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = 0
	*B(p.Add(a, v(u(l0))+73)) = b(c4)
	c5 = i(*H(p.Add(a, v(u(l0))+12)))
	aA = l0 + 14
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	aB = c6 << 16
	aC = (c5 | aB) & 131071
	if aC != 0 {
		goto O
	}
	y = 16384
P:
	*H(p.Add(a, v(u(l0))+12)) = h(y)
	c7 = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = c7&-131072 | y
	c8 = i(u(y|aB&16515072) >> 16)
	*B(p.Add(a, u(aA))) = b(c8)
	z = x
	goto e
x:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b7 == 0 {
		goto H
	}
	b8 = i(*B(p.Add(a, v(u(l0))+14)))
	if b8&2 == 0 {
		goto G
	}
	b9 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(192), 4))), u(b9))
	ca = base.AtomicLoad32_8u(m, e, i(208))
	if ca != 1 {
		goto Q
	}
	cb = 0
	base.AtomicStore32_8(m, e, i(208), cb)
	cc = *I(p.Add(a, v(u(e))+196))
	Fn57688(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 0
	cf = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[44])) = cf + 1
Q:
	cg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if cg != 0 {
		goto R
	}
	ch = 0
	base.AtomicStore32_8(m, d, i(5), ch)
R:
	ci = 0
	cj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if cj == ci {
		goto S
	}
	ck = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ck != -268435456 {
		goto T
	}
S:
	ag = 536870912
	cl = 0
	cm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(ag)))
	if cm+ag <= cl {
		goto F
	}
	cn = base.AtomicLoad32_8u(m, d, i(4))
	if cn != 1 {
		goto h
	}
	co = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, d, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn57688(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = 0
	cs = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[44])) = cs + 1
h:
	cx = *I(p.Add(a, v(u(l0))+64))
	ah = 0
	cy = *I(p.Add(a, v(u(l0))+8))
	ai = cy & 131071
	if u(ai) < 1025 {
		ao = ah
		goto U
	}
	aj = 1024
	ak = 0
V:
	al = 1
	am = ak + al
	an = aj << (uint(al) % 32)
	if u(an) < u(ai) {
		aj = an
		ak = am
		goto V
	}
	ao = am
U:
	Fn55757(m, e, cx, ao, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn53709(m, l0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	z = ah
	goto e
T:
	ct = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ct == -536870912 {
		goto W
	}
	cu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if cu != -805306368 {
		goto X
	}
W:
	cv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(536870912))))
	goto h
X:
	cw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(1))))
	goto h
K:
	cR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if cR == -536870912 {
		goto Y
	}
	cS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if cS != -805306368 {
		goto Z
	}
Y:
	cT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(536870912))))
	goto g
Z:
	cU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(1))))
	goto g
O:
	y = aC
	goto P
A:
	dm = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dn = Fn59015(m, P)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	{
		m.ExcTag = u(dm)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
	goto a
}
func Fn53761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, ay, b, az, aA, d, F, e, aB, aC, r, aD, G, aE, aF, K i
	var c, aG, f, aH, aI, aJ, L, aK, N, s, aL, aM, aN, O, aO, P i
	var aP, aQ, aR, aS, aT, Q, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, l, bg, bh, bi i
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, R, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, t, bJ, bK, S, bL i
	var bM, bN, w, bO, bP, bQ, bR, bS, bT, bU, bV, bW, T, W, bX, bY i
	var X, Y, bZ, b0, b1, b2, b3, b4, Z, b5, b6, b7, b8, b9, ca, cb i
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aa i
	var ab, ac, ad, ae, af, ag, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA i
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, x, cK, cL, o, y, z, ah i
	var ai, cM, aj, cN, A, cO, ak, cP, cQ, cR, cS, cT, cU, cV, cW i
	var cX, cY, cZ, c0, al, C, am, n, g, q, an, ao, ap, aq, ar, as j
	var at, D, c1, c2, au, av, E, aw, c3, c4, c5, c6, c7, c8, c9, da j
	var db, dc j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ax, aX, a0, a4, a5, bd, bo, by, bB, bF, bG, bN, bV, b8, cb, cf
	_, _, _, _, _ = cg, co, cA, cI, da
	ax = 0
	ay = m.G0
	b = ay - 144
	m.G0 = b
	az = *I(p.Add(a, base.MemoryEA32(m, 0, 18406540, 18406544)))
	cX = j(*U(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4))))
	aA = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	cY = j(*U(p.Add(a, base.MemoryEA32(m, 0, 18514296, 18514300))))
	cZ = base.I64_rem_u_s(cX*1048577+base.I64_extend_i32_u(i(u(aA)>>6))^1653893711, cY)
	d = az + base.I32_wrap_i64(cZ)*9120
	F = d + 32
	e = Fn53650(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	*I(p.Add(a, base.MemoryEA32(m, u(b), 116, 120))) = 5117
	*I(p.Add(a, v(u(b))+112)) = 513838
	c0 = *J(p.Add(a, v(u(b))+112))
	*J(p.Add(a, v(u(b))+80)) = c0
	Fn52839(m, F, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	al = *J(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA32(m, u(d), 252, 256)))
	Fn52871(m, b+120, r+16, b+143)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = b + 48
	C = *J(p.Add(a, base.MemoryEA32(m, u(b), 128, 136)))
	am = 0
	n = 4294967295
	g = 32
	q = al&n*1048577 + j(v(al)>>(uint(g)%64)) ^ 1653893711
	an = j(v(q) >> (uint(g) % 64))
	ao = j(v(C) >> (uint(g) % 64))
	ap = q & n
	aq = C & n
	ar = ap * aq
	as = j(v(ar)>>(uint(g)%64)) + ap*ao
	at = as&n + an*aq
	*J(p.Add(a, base.MemoryEA32(m, u(G), 8, 16))) = am*C + am*q + an*ao + j(v(as)>>(uint(g)%64)) + j(v(at)>>(uint(g)%64))
	*J(p.Add(a, u(G))) = at<<(uint(g)%64) | ar&n
	D = *J(p.Add(a, v(u(b))+120))
	aE = *I(p.Add(a, base.MemoryEA32(m, u(r), 48, 52)))
	aF = *I(p.Add(a, v(u(r))+44))
	*I(p.Add(a, v(u(b))+124)) = 5121
	*I(p.Add(a, v(u(b))+120)) = 513838
	c1 = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+72)) = c1
	c2 = *J(p.Add(a, v(u(b))+56))
	au = q - D*c2
	if v(au) < v(D) {
		goto k
	}
	av = D
l:
	K = 72
	c = aE + (aF+-1)&base.I32_wrap_i64(au-av)*K
	Fn58611(m, c, 0, b+K)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = Fn53734(m, d, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	aI = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 21, 22))))
	switch aI {
	case 0:
		goto m
	case 1, 2, 5:
		goto n
	default:
	}
g:
	*I(p.Add(a, v(u(b))+108)) = 5170
	*I(p.Add(a, v(u(b))+104)) = 513838
	c5 = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+32)) = c5
	S = e + 240
	Fn53641(m, S, b+32)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn53760(m, d, l0, l1, e)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(16), 4))), base.Ui32(i(1))))
	w = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 21, 22))))
	if u(w+-1) < 2 {
		goto h
	}
	if w == 5 {
		goto h
	}
	if w == 0 {
		goto o
	}
	Fn58989(m, 1434845, 501420, 575)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
p:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 946559, 501420, 692)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 144
	return ak
w:
	bj = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(bj))
	bk = base.AtomicLoad32_8u(m, d, i(60))
	if bk != 1 {
		goto x
	}
	bl = 0
	base.AtomicStore32_8(m, d, i(60), bl)
	bm = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 0
	bp = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[44])) = bp + 1
x:
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if bq != 0 {
		goto y
	}
	br = 0
	base.AtomicStore32_8(m, c, i(5), br)
y:
	bs = 0
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if bt == bs {
		goto z
	}
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if bu != -268435456 {
		goto A
	}
z:
	R = 536870912
	bv = 0
	bw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(R)))
	if bw+R <= bv {
		goto r
	}
	bx = base.AtomicLoad32_8u(m, c, i(4))
	if bx != 1 {
		goto b
	}
	by = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	bz = *I(p.Add(a, base.MemoryEA32(m, u(c), 24, 28)))
	Fn57688(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = 0
	bC = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[44])) = bC + 1
b:
	bH = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 21, 22))))
	if bH == 5 {
		goto q
	}
	Fn53643(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+124)) = 5159
	*I(p.Add(a, v(u(b))+120)) = 513838
	c4 = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+40)) = c4
	t = 0
	bJ = Fn53750(m, l0, l1, l2, t, t, b+40, l3, t)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ak = bJ
	goto i
k:
	av = 0
	goto l
n:
	L = *I(p.Add(a, base.MemoryEA32(m, u(d), 9112, 9116)))
	if u(f) < u(L) {
		goto B
	}
	aK = *I(p.Add(a, k[45]))
	N = 112
	if u(f) < u(L+aK*N+N) {
		goto g
	}
B:
	s = *I(p.Add(a, base.MemoryEA32(m, u(f), 80, 84)))
	if s == 0 {
		goto v
	}
	aL = *I(p.Add(a, u(f)))
	aM = *I(p.Add(a, base.MemoryEA32(m, u(s), 20, 24)))
	if aL != aM {
		goto u
	}
	aN = base.AtomicLoad32_8u(m, s, i(32))
	O = *I(p.Add(a, base.MemoryEA32(m, u(f), 88, 92)))
	aO = *I(p.Add(a, v(u(f))+80))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aO, i(24), 4)))))
	if O != P {
		goto C
	}
	if aN != 0 {
		goto t
	}
C:
	if O == P {
		goto D
	}
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aP != 0 {
		goto E
	}
	aQ = 0
	base.AtomicStore32_8(m, c, i(5), aQ)
E:
	aR = 0
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aS == aR {
		goto F
	}
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aT != -268435456 {
		goto G
	}
F:
	Q = 536870912
	aU = 0
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(Q)))
	if aV+Q <= aU {
		goto s
	}
	aW = base.AtomicLoad32_8u(m, c, i(4))
	if aW != 1 {
		goto c
	}
	aX = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	aY = *I(p.Add(a, base.MemoryEA32(m, u(c), 24, 28)))
	Fn57688(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	a1 = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[44])) = a1 + 1
c:
	a6 = Fn53745(m, b, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto f
	}
	a8 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(a8))
	a9 = base.AtomicLoad32_8u(m, d, i(60))
	if a9 != 1 {
		goto H
	}
	ba = 0
	base.AtomicStore32_8(m, d, i(60), ba)
	bb = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 0
	be = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[44])) = be + 1
H:
	*J(p.Add(a, v(u(b))+120)) = 100000
	bf = m.G0
	l = bf - 16
	m.G0 = l
	E = *J(p.Add(a, base.MemoryEA32(m, u(b+120), 0, 8)))
	if E < 1 {
		goto j
	}
	aw = base.I64_div_u_s(E, j(1000000000))
	*J(p.Add(a, base.MemoryEA32(m, u(l), 0, 8))) = aw
	c3 = aw*3294967296 + E
	*U(p.Add(a, base.MemoryEA32(m, u(l), 8, 12))) = u(c3)
	bg = m.G1
I:
	bh = Fn9094(m, l, l)
	a = m.M
	if bh != -1 {
		goto j
	}
	bi = *I(p.Add(a, base.MemoryEA32(m, u(bg+28), 0, 4)))
	if bi == 27 {
		goto I
	}
j:
	m.G0 = l + 16
	goto f
m:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto w
G:
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if a2 == -536870912 {
		goto J
	}
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if a3 != -805306368 {
		goto K
	}
J:
	a4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto c
K:
	a5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto c
A:
	bD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if bD == -536870912 {
		goto L
	}
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if bE != -805306368 {
		goto M
	}
L:
	bF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto b
M:
	bG = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto b
h:
	c6 = *J(p.Add(a, base.MemoryEA32(m, u(e), 96, 104)))
	if c6 != 0 {
		goto N
	}
	c7 = Fn7923(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*J(p.Add(a, v(u(e))+96)) = c7
N:
	bQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(240), 4))), u(bQ))
	bR = base.AtomicLoad32_8u(m, e, i(256))
	if bR != 1 {
		goto O
	}
	bS = 0
	base.AtomicStore32_8(m, e, i(256), bS)
	bT = *I(p.Add(a, base.MemoryEA32(m, u(e), 244, 248)))
	Fn57688(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 0
	bW = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[44])) = bW + 1
O:
	T = e + 112
	W = 2
	if l2 != W {
		goto P
	}
	*I(p.Add(a, v(u(b))+124)) = 5187
	*I(p.Add(a, v(u(b))+120)) = 513838
	c8 = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+16)) = c8
	Fn58611(m, T, 0, b+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	X = W
Q:
	Y = Fn53755(m, l3, 8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(Y), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA32(m, u(Y), 4, 8))) = X
	b0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if b0 != 0 {
		goto R
	}
	b1 = 0
	base.AtomicStore32_8(m, c, i(5), b1)
R:
	b2 = 0
	b3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if b3 == b2 {
		goto S
	}
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if b4 != -268435456 {
		goto T
	}
S:
	Z = 536870912
	b5 = 0
	b6 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(Z)))
	if b6+Z <= b5 {
		goto p
	}
	b7 = base.AtomicLoad32_8u(m, c, i(4))
	if b7 != 1 {
		goto d
	}
	b8 = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	b9 = *I(p.Add(a, base.MemoryEA32(m, u(c), 24, 28)))
	Fn57688(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 0
	cc = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[44])) = cc + 1
d:
	Fn53652(m, e, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	da = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, d, i(4568), 8))), base.Ui64(j(1))))
	ci = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 6, 7))))
	if ci&2 == 0 {
		goto U
	}
	cj = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(cj))
	ck = base.AtomicLoad32_8u(m, d, i(60))
	if ck != 1 {
		goto V
	}
	cl = 0
	base.AtomicStore32_8(m, d, i(60), cl)
	cm = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = 0
	cp = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[44])) = cp + 1
V:
	cq = *I(p.Add(a, u(l1)))
	aa = cq & 131071
	if u(aa) < 1025 {
		ag = 0
		goto W
	}
	ab = 0
	ac = 1024
X:
	ad = 1
	ae = ab + ad
	af = ac << (uint(ad) % 32)
	if u(af) < u(aa) {
		ab = ae
		ac = af
		goto X
	}
	ag = ae
W:
	cr = Fn55752(m, d, ag)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+100)) = 5207
	*I(p.Add(a, v(u(b))+96)) = 513838
	db = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, v(u(b))+8)) = db
	Fn52839(m, F, b+8)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+92)) = 5209
	*I(p.Add(a, v(u(b))+88)) = 513838
	dc = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, u(b))) = dc
	Fn53641(m, S, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+64)) = cr
	cv = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(240), 4))), u(cv))
	cw = base.AtomicLoad32_8u(m, e, i(256))
	if cw != 1 {
		goto Y
	}
	cx = 0
	base.AtomicStore32_8(m, e, i(256), cx)
	cy = *I(p.Add(a, base.MemoryEA32(m, u(e), 244, 248)))
	Fn57688(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = 0
	cB = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[44])) = cB + 1
Y:
	Fn53651(m, e, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
U:
	cD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(32), 4))), u(cD))
	cE = base.AtomicLoad32_8u(m, d, i(60))
	if cE != 1 {
		goto Z
	}
	cF = 0
	base.AtomicStore32_8(m, d, i(60), cF)
	cG = *I(p.Add(a, v(u(d))+36))
	Fn57688(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = 0
	cJ = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[44])) = cJ + 1
Z:
	x = *I(p.Add(a, u(l0)))
	if u(x+51200015) < 51199999 {
		goto e
	}
	cK = *I(p.Add(a, k[46]))
	if x == cK {
		goto e
	}
	cL = 0
	o = *I(p.Add(a, base.MemoryEA32(m, 0, 18516644, 18516648)))
	if o == cL {
		goto aa
	}
	y = *I(p.Add(a, base.MemoryEA32(m, u(o), 4, 8)))
	z = *I(p.Add(a, u(o)))
	if y != z {
		goto ab
	}
	aj = 0
ac:
	if aj != 0 {
		goto e
	}
aa:
	Fn56623(m, 0, l0, l1, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
e:
	A = *I(p.Add(a, base.MemoryEA32(m, u(e), 184, 188)))
	*J(p.Add(a, base.MemoryEA32(m, u(A), 26, 34))) = 0
	cO = 0
	*H(p.Add(a, v(u(A))+24)) = h(cO)
	*J(p.Add(a, v(u(A))+8)) = -1
	ak = e
	goto i
P:
	*I(p.Add(a, v(u(b))+124)) = 5190
	*I(p.Add(a, v(u(b))+120)) = 513838
	c9 = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+24)) = c9
	Fn58614(m, T, 0, b+24)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	X = 4
	goto Q
T:
	cd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if cd == -536870912 {
		goto ad
	}
	ce = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ce != -805306368 {
		goto ae
	}
ad:
	cf = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto d
ae:
	cg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto d
ab:
	ah = Fn9494(m, z, x, (y-z)>>2)
	a = m.M
	if ah != 0 {
		goto af
	}
	ai = y
ag:
	cM = *I(p.Add(a, v(u(o))+4))
	aj = base.B2i32(ai != cM)
	goto ac
af:
	ai = ah
	goto ag
}
func Fn53822(m *base.Module, l0 int32) {
	a := m.M
	var bW, c, d, q, at, bX, bY, bZ, au, w, r, e, av, aw, b0, ax i
	var E, ay, b1, F, az, x, b2, G, aA, b3, K, aB, aC, aD, aE, aF i
	var L, b4, aG, N, b5, b6, l, b7, b8, b9, ca, cb, cc, cd, ce, aH i
	var cf, cg, ch, ci, aI, cj, ck, cl, cm, cn, g, co, cp, O, P, Q i
	var aJ, aK, aL, cq, y, aM, aN, aO, cr, R, S, cs, ct, cu, cv, cw i
	var cx, cy, cz, cA, aP, cB, T, W, aQ, cC, cD, cE, aR, cF, cG, aS i
	var cH, cI, cJ, z, cK, cL, aT, cM, cN, cO, aU, X, Y, cP, cQ, cR i
	var f, aV, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 i
	var c6, c7, c8, c9, aW, aX, da, A, Z, aa, db, dc, dd, de, df, dg i
	var dh, di i
	var dj, ab, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx j
	var dy, aY, dz, dA, aZ, dB, dC, dD, dE, a0, dF, ac, dG, ad, a1, a2 j
	var dH, a3, dI, dJ, ae, a4, dK, a5, a6, a7, af, a8, dL, a9, ba, dM j
	var dN, dO, dP, bb, ag, bc, dQ, bd, be, bf, ah, bg, dR, bh, bi, ai j
	var bj, s, C, n, bk, bl, bm, bn, bo, bp, bq, aj, dS, br, bs, dT j
	var dU, bt, ak, bu, dV, bv, bw, bx, al, by, dW, bz, bA, am, bB, t j
	var D, o, bC, bD, bE, bF, bG, bH, bI, an, dX, bJ, bK, dY, ao, bL j
	var dZ, d0, ap, bM, d1, bN, bO, bP, aq, bQ, d2, bR, bS, d3, ar, bT j
	var as, d4, bU, bV j
	_, _, _, _, _, _, _, _, _, _, _ = cc, cu, cz, cC, cG, cP, c4, c6, db, dk, dl
	bW = m.G0
	c = bW - 464
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if at&512 != 0 {
		goto c
	}
	if at&64 == 0 {
		goto p
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	w = i(u(bX) >> 13)
q:
	r = w & 1023
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 352, 4)))
	dj = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(24), 8)))))
	if dj == 0 {
		goto h
	}
	ab = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(32), 8)))))
	av = base.I32_wrap_i64(j(v(ab) >> 32))
	aw = av & 65535
	if u(r) < u(aw) {
		goto r
	}
	if r == aw {
		goto s
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	F = b0
t:
	az = base.I32_wrap_i64(ab)
	x = av & 65535
	if u(x) < u(F) {
		G = 0
		goto u
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	G = base.B2i32(u(F) < u(x)) | base.B2i32(u(b2) < u(az))
u:
	aA = *I(p.Add(a, v(u(l0))+40))
	if u(x) < u(aA) {
		K = 1
		goto v
	}
	b3 = *I(p.Add(a, v(u(l0))+44))
	K = base.B2i32(u(x) <= u(aA)) & base.B2i32(u(az) <= u(b3))
v:
	if ab&281474976710656 == 0 {
		goto w
	}
	if G&K != 0 {
		goto i
	}
h:
	dm = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(8), 8))), v(dm))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if u(aB) < u(aC) {
		goto j
	}
	if u(aC) < u(aB) {
		goto k
	}
	aD = *I(p.Add(a, v(u(l0))+44))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if aD != aE {
		goto x
	}
	dn = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(24), 8))), v(dn))
	do = 281479271677952
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(32), 8))), v(do))
c:
	b6 = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 352, 4)))
	b7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))) = b(b7)
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if u((b8+-8)&255) <= 250 {
		goto y
	}
	b9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4)))))
	if b9 == 0 {
		goto e
	}
	dx = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(24), 8)))))
	if dx == 0 {
		goto e
	}
	dy = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(200), 8)))))
	aY = 72057594037927935
	dz = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(32), 8)))))
	if dy&aY != dz&aY {
		goto e
	}
	ca = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4)))))
	if ca == 0 {
		goto l
	}
	dA = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(208), 8)))))
	aZ = 72057594037927935
	dB = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(32), 8)))))
	if dA&aZ != dB&aZ {
		goto l
	}
	cb = 1
	*B(p.Add(a, v(u(l))+16)) = b(cb)
l:
	cc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), base.Ui32(i(1))))
z:
	dD = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(24), 8)))))
	if v(dD) < 100 {
		goto f
	}
	ce = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4)))))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 54, 1))))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 55, 1))))
	if u(ce) <= u(i(u(cf<<8|cg)>>4)) {
		goto f
	}
	ch = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4)))))
	if ch == 0 {
		goto m
	}
	ci = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4)))))
	aI = *I(p.Add(a, v(u(d))+184))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 55, 1))))
	ck = i(*B(p.Add(a, v(u(aI))+54)))
	if u(cj<<1|ck<<9) < u(ci) {
		goto m
	}
	dE = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(200), 8)))))
	a0 = 72057594037927935
	dF = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(208), 8)))))
	if dE&a0 == dF&a0 {
		goto f
	}
m:
	cl = *I(p.Add(a, u(l0)))
	Fn53823(m, cl, d, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
b:
	m.G0 = c + 464
	return
p:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 47, 1))))
	if bZ&4 != 0 {
		goto A
	}
	au = 10
B:
	w = i(u(bY) >> (uint(au) % 32))
	goto q
A:
	au = 20
	goto B
r:
	Fn58989(m, 369420, 518928, 441)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if u(E) < u(ax) {
		goto C
	}
	ay = E
D:
	if ay != r {
		F = E
		goto t
	}
	dk = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, e, i(24), 8))), base.Ui64(j(1))))
	goto c
C:
	ay = ax
	goto D
a:
	return
i:
	dl = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, e, i(24), 8))), base.Ui64(j(1))))
	goto c
w:
	if G|K != 0 {
		goto h
	}
	goto i
j:
	dt = 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(24), 8))), v(dt))
	aG = *I(p.Add(a, v(u(l0))+48))
	if aG != w&1023 {
		goto E
	}
	du = base.I64_extend_i32_u(r) << 32
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(32), 8))), v(du))
	goto c
k:
	dp = 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(24), 8))), v(dp))
	aF = *I(p.Add(a, v(u(l0))+40))
	if aF != w&1023 {
		goto F
	}
	dq = base.I64_extend_i32_u(r)<<32 | 281474976710656
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(32), 8))), v(dq))
	goto c
x:
	if u(aD) <= u(aE) {
		goto j
	}
	goto k
F:
	L = *I(p.Add(a, v(u(l0))+48))
	if !(u(aF) <= u(L)) {
		dr = base.I64_extend_i32_u((L+1)&65535)<<32 | 281474976710656
		atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(32), 8))), v(dr))
		goto c
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	ds = base.I64_extend_i32_u(L&65535)<<32 | base.I64_extend_i32_u(b4+1) | 281474976710656
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(32), 8))), v(ds))
	goto c
E:
	N = *I(p.Add(a, v(u(l0))+40))
	if !(u(aG) <= u(N)) {
		dv = base.I64_extend_i32_u((N+1)&65535) << 32
		atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(32), 8))), v(dv))
		goto c
	}
	b5 = *I(p.Add(a, v(u(l0))+44))
	dw = base.I64_extend_i32_u(N&65535)<<32 | base.I64_extend_i32_u(b5+1)
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(32), 8))), v(dw))
	goto c
G:
	Fn58989(m, 946559, 501420, 692)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cz = Fn53826(m, c+48)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aP = *I(p.Add(a, u(l0)))
	cB = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if cB != 1 {
		goto g
	}
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	dP = j(*U(p.Add(a, base.MemoryEA(m, v(u(aP)), 24, 4))))
	bb = 0
	T = 14870720
	ag = bb
	bc = bb
I:
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(T+base.I32_wrap_i64(j(v(dP)>>(uint(ag)%64)))&255<<6)), 0, 8)))
	bd = dQ ^ bc
	be = ag + 8
	if be != 64 {
		T = T + 8
		ag = be
		bc = bd
		goto I
	}
	bf = 0
	W = 14870720
	ah = bf
	bg = bf
J:
	dR = *J(p.Add(a, base.MemoryEA(m, v(u(W+base.I32_wrap_i64(j(v(bd^dO)>>(uint(ah)%64)))&255<<6)), 0, 8)))
	bh = dR ^ bg
	bi = ah + 8
	if bi != 64 {
		W = W + 8
		ah = bi
		bg = bh
		goto J
	}
	aQ = c + 16
	ai = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	bj = 0
	s = 4294967295
	C = bh & s
	n = 32
	bk = j(v(C) >> (uint(n) % 64))
	bl = j(v(ai) >> (uint(n) % 64))
	bm = C & s
	bn = ai & s
	bo = bm * bn
	bp = j(v(bo)>>(uint(n)%64)) + bm*bl
	bq = bp&s + bk*bn
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 8))) = bj*ai + bj*C + bk*bl + j(v(bp)>>(uint(n)%64)) + j(v(bq)>>(uint(n)%64))
	*J(p.Add(a, u(aQ))) = bq<<(uint(n)%64) | bo&s
	cC = 0
	cD = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	aj = *J(p.Add(a, k[47]))
	dS = *J(p.Add(a, v(u(c))+24))
	br = C - aj*dS
	if v(br) < v(aj) {
		goto K
	}
	bs = aj
L:
	aR = cE + base.I32_wrap_i64(br-bs)*192
	cF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aR, i(132), 4)))))
	if cF != 0 {
		goto g
	}
	cG = 0
	aS = *I(p.Add(a, k[48]))
	*I(p.Add(a, k[48])) = aS + 1
	cH = *I(p.Add(a, k[49]))
	cI = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	cJ = base.I32_rem_u_s(aS, cI)
	z = Fn53650(m, cH+cJ*9120)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 21, 1))) = b(cL)
	aT = 0
	cM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aR+132, i(0), 4))), base.Ui32(aT), base.Ui32(z)))
	if cM == aT {
		goto g
	}
	cN = i(*B(p.Add(a, v(u(z))+21)))
	if cN == 5 {
		goto G
	}
	Fn53643(m, z)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
g:
	aU = *I(p.Add(a, u(l0)))
	dT = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	dU = j(*U(p.Add(a, base.MemoryEA(m, v(u(aU)), 24, 4))))
	bt = 0
	X = 14870720
	ak = bt
	bu = bt
M:
	dV = *J(p.Add(a, base.MemoryEA(m, v(u(X+base.I32_wrap_i64(j(v(dU)>>(uint(ak)%64)))&255<<6)), 0, 8)))
	bv = dV ^ bu
	bw = ak + 8
	if bw != 64 {
		X = X + 8
		ak = bw
		bu = bv
		goto M
	}
	bx = 0
	Y = 14870720
	al = bx
	by = bx
N:
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(Y+base.I32_wrap_i64(j(v(bv^dT)>>(uint(al)%64)))&255<<6)), 0, 8)))
	bz = dW ^ by
	bA = al + 8
	if bA != 64 {
		Y = Y + 8
		al = bA
		by = bz
		goto N
	}
	am = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	bB = 0
	t = 4294967295
	D = bz & t
	o = 32
	bC = j(v(D) >> (uint(o) % 64))
	bD = j(v(am) >> (uint(o) % 64))
	bE = D & t
	bF = am & t
	bG = bE * bF
	bH = j(v(bG)>>(uint(o)%64)) + bE*bD
	bI = bH&t + bC*bF
	*J(p.Add(a, v(u(c))+8)) = bB*am + bB*D + bC*bD + j(v(bH)>>(uint(o)%64)) + j(v(bI)>>(uint(o)%64))
	*J(p.Add(a, u(c))) = bI<<(uint(o)%64) | bG&t
	cP = 0
	cQ = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	an = *J(p.Add(a, k[47]))
	dX = *J(p.Add(a, v(u(c))+8))
	bJ = D - an*dX
	if v(bJ) < v(an) {
		goto O
	}
	bK = an
P:
	f = cR + base.I32_wrap_i64(bJ-bK)*192
	aV = 536870912
	cS = 0
	cT = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(aV), base.Ui32(cS)))
	if cT != aV {
		goto Q
	}
	cU = m.G1
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU+376)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(16), 4))), u(cV))
	cW = 1
	base.AtomicStore32_8(m, f, i(5), cW)
n:
	c7 = 635
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 2))) = h(c7)
	*I(p.Add(a, v(u(f))+44)) = 518928
	c8 = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if c8 != 1 {
		goto d
	}
	c9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4)))))
	if c9 == 0 {
		goto d
	}
	dY = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, O, i(24), 8)))))
	if dY == 0 {
		goto d
	}
	ao = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(208), 8)))))
	if P != base.I32_wrap_i64(ao) {
		goto d
	}
	aW = 65535
	if Q&aW != base.I32_wrap_i64(j(v(ao)>>32))&aW {
		goto d
	}
	aX = 255
	if aK&aX != base.I32_wrap_i64(j(v(ao)>>48))&aX {
		goto d
	}
	bL = 0
	da = m.G0
	A = da - 16
	m.G0 = A
	dZ = *J(p.Add(a, u(g)))
	d0 = j(*U(p.Add(a, v(u(g))+24)))
	Z = 14870720
	ap = bL
	bM = bL
R:
	d1 = *J(p.Add(a, base.MemoryEA(m, v(u(Z+base.I32_wrap_i64(j(v(d0)>>(uint(ap)%64)))&255<<6)), 0, 8)))
	bN = d1 ^ bM
	bO = ap + 8
	if bO != 64 {
		Z = Z + 8
		ap = bO
		bM = bN
		goto R
	}
	bP = 0
	aa = 14870720
	aq = bP
	bQ = bP
S:
	d2 = *J(p.Add(a, base.MemoryEA(m, v(u(aa+base.I32_wrap_i64(j(v(bN^dZ)>>(uint(aq)%64)))&255<<6)), 0, 8)))
	bR = d2 ^ bQ
	bS = aq + 8
	if bS != 64 {
		aa = aa + 8
		aq = bS
		bQ = bR
		goto S
	}
	db = 0
	d3 = *J(p.Add(a, k[50]))
	ar = 0
	bT = bR & 4294967295
	Fn9611(m, A, d3, ar, bT, ar)
	a = m.M
	dc = *I(p.Add(a, k[51]))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	as = *J(p.Add(a, k[47]))
	d4 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	bU = bT - as*d4
	if v(bU) < v(as) {
		goto T
	}
	bV = as
U:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd+base.I32_wrap_i64(bU-bV)*192)), 128, 4)))
	m.G0 = A + 16
	Fn53828(m, de, dM, y)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
d:
	dg = *I(p.Add(a, u(l0)))
	Fn53829(m, dg)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto b
y:
	Fn58989(m, 1429134, 518928, 537)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(224), 4))), u(cd))
	dC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(32), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(200), 8))), v(dC))
	goto z
f:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if cn != 3 {
		goto b
	}
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(216), 4)))))
	ac = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(208), 8)))))
	if g == 0 {
		goto b
	}
	co = *I(p.Add(a, u(l0)))
	if co != g {
		goto V
	}
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 33, 1))))
	if cp&2 != 0 {
		goto W
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 352, 4)))
	dG = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, O, i(24), 8)))))
	if dG == 0 {
		goto b
	}
	P = base.I32_wrap_i64(ac)
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, O, i(32), 8)))))
	if P != base.I32_wrap_i64(ad) {
		goto b
	}
	a1 = 32
	Q = base.I32_wrap_i64(j(v(ac) >> (uint(a1) % 64)))
	aJ = 65535
	if Q&aJ != base.I32_wrap_i64(j(v(ad)>>(uint(a1)%64)))&aJ {
		goto b
	}
	a2 = 48
	aK = base.I32_wrap_i64(j(v(ac) >> (uint(a2) % 64)))
	aL = 255
	if aK&aL != base.I32_wrap_i64(j(v(ad)>>(uint(a2)%64)))&aL {
		goto b
	}
	cq = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = *I(p.Add(a, v(u(l0))+8))
	aM = (cq + -1) & y
	switch aM + -99 {
	case 0, 2:
		goto b
	case 1:
		goto X
	default:
	}
	switch aM + -112 {
	case 0, 4:
		goto b
	default:
	}
X:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 429496729600
	aN = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 452, 4))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = 321
	*I(p.Add(a, v(u(c))+456)) = 340902
	dH = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(c))+40)) = dH
	aO = Fn59087(m, y, g, aN, -1, c+40, c+48)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+452)) = aO
	a3 = 0
	dI = *J(p.Add(a, u(g)))
	dJ = j(*U(p.Add(a, v(u(g))+24)))
	R = 14870720
	ae = a3
	a4 = a3
Y:
	dK = *J(p.Add(a, base.MemoryEA(m, v(u(R+base.I32_wrap_i64(j(v(dJ)>>(uint(ae)%64)))&255<<6)), 0, 8)))
	a5 = dK ^ a4
	a6 = ae + 8
	if a6 != 64 {
		R = R + 8
		ae = a6
		a4 = a5
		goto Y
	}
	a7 = 0
	S = 14870720
	af = a7
	a8 = a7
Z:
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(S+base.I32_wrap_i64(j(v(a5^dI)>>(uint(af)%64)))&255<<6)), 0, 8)))
	a9 = dL ^ a8
	ba = af + 8
	if ba != 64 {
		S = S + 8
		af = ba
		a8 = a9
		goto Z
	}
	dM = Fn53825(m, y, aO, Q&65535, P, base.I64_extend_i32_u(base.I32_wrap_i64(a9)), g)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto o
	}
	goto H
V:
	Fn58989(m, 36176, 518928, 610)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn58989(m, 1411894, 518928, 611)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ct = i(m.ExcTag)
	dN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cu = Fn53826(m, c+48)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(dN)
		m.ExcPending = 1
	}
	goto a
K:
	bs = 0
	goto L
Q:
	cX = base.AtomicLoad32_8u(m, f, i(5))
	if cX != 1 {
		goto b
	}
	cY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(16), 4)))))
	cZ = m.G1
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+376)), 0, 4)))
	if cY != c0 {
		goto b
	}
	c1 = 0
	c2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if c2 == c1 {
		goto aa
	}
	c3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if c3 != -268435456 {
		goto ab
	}
aa:
	c4 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(i(536870912))))
	goto n
O:
	bK = 0
	goto P
ab:
	c5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if -536870912 < c5 {
		goto b
	}
	c6 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(i(1))))
	goto n
T:
	bV = ar
	goto U
}
func Fn54184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bp, c, bq, ax, F, ay, br, G, az, aA, aB, H, bs, f, bt, bu i
	var bv, bw, bx, by, bz, bA, bB, bC, bD, aC, n, bE, bF, bG, aD, o i
	var bH, q, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV i
	var bW, bX, bY, bZ, aE, b0, b1, b2, g, aF, r, e, b3, b4, b5, b6 i
	var b7, b8, b9, aG, ca, cb, aH, aI, cc, cd, ce, cf, cg, ch, aJ, ci i
	var cj, ck, cl, aK, cm, cn, co, cp, cq, cr, d, cs, ct, cu, cv, cw i
	var cx, aL, cy, K, cz, cA, cB, cC, cD, cE, cF, cG, h, s, aa, cH i
	var cI, cJ, aM, ab, cK, aN, cL, cM, aO, cN, aP, L, cO, cP, cQ, cR i
	var cS, cT, N, aQ, ac, aR, ad, ae, cU, cV, cW, aS, cX, cY, aT, af i
	var aU, cZ, c0, c1, ag, aV, ah, aW, l, aX, ai, c2, c3, aj, ak, O i
	var aY, c4, aZ, al, a0, c5, c6, c7, am, an, c8, t, a1, c9, da, db i
	var dc, dd, de, df, dg, dh, di, a2, ao, P, ap, aq, dj, dk, ar, dl i
	var dm, dn, do, dp, dq, a3, Q, w, a4, x, dr, ds, a5, dt, as, a6 i
	var du, a7, R, y, a8, z, dv, dw, a9, dx, at, ba, dy, T, dz, dA i
	var dB, dC, dD, dE, dF, bb, W, A, bc, C, dG, dH, bd, dI, au, be i
	var dJ, bf, X, D, bg, E, dK, dL, bh, dM, av, bi, dN i
	var Y, aw, dO, Z, dP, dQ, dR, dS, dT, dU, bj, bk, dV, dW, bl, bm j
	var dX, dY, bn, bo, dZ, d0, d1, d2, d3 j
	_, _, _, _, _, _, _, _, _, _, _, _ = br, cc, ck, co, cy, cE, cN, cX, dh, dW, dY, d0
	bp = m.G0
	c = bp - 1280
	m.G0 = c
	bq = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18406848, 4)))
	if ax == bq {
		goto e
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	F = ax
	ay = 18406848
v:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	br = base.B2i32(v(aw) < v(Y))
	if v(aw) < v(Y) {
		goto w
	}
	G = F
x:
	if v(aw) < v(Y) {
		goto y
	}
	az = 0
z:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(F+az)), 0, 4)))
	if aA != 0 {
		F = aA
		ay = G
		goto v
	}
	if G == 18406848 {
		goto e
	}
	aB = 10
	if l6 == 0 {
		T = aB
		goto c
	}
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	if v(dO) <= v(Y) {
		T = aB
		goto c
	}
A:
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 4))) = H
	Z = 0
	*J(p.Add(a, v(u(c))+1268)) = Z
	*I(p.Add(a, v(u(c))+1264)) = H
	*J(p.Add(a, v(u(c))+1256)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1248)), 0, 4))) = H
	*J(p.Add(a, v(u(c))+1240)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1232)), 0, 4))) = H
	*J(p.Add(a, v(u(c))+1224)) = Z
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	f = Fn9646(m, c+560, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	Fn54115(m, f, c+1240, c+1224)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto B
	}
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bz {
		goto C
	}
	bA = *I(p.Add(a, u(f)))
	bB = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bA, bB&2147483647)
	a = m.M
C:
	bC = *I(p.Add(a, v(u(c))+1240))
	bD = i(*S(p.Add(a, v(u(c))+1251)))
	if bD < 0 {
		goto D
	}
	aC = c + 1240
E:
	n = Fn11138(m, c+560, aC)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, v(u(c))+1224))
	bG = i(*S(p.Add(a, v(u(c))+1235)))
	if bG < 0 {
		goto F
	}
	aD = c + 1224
G:
	o = Fn11138(m, c+32, aD)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto f
	}
	q = Fn11138(m, c+1208, 11153792)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto g
	}
	bJ = Fn47113(m, l0, n, o, q, 0, c+1268, c+1256)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto H
	}
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bU {
		goto I
	}
	bV = *I(p.Add(a, u(q)))
	Fn9058(m, bV)
	a = m.M
I:
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bW {
		goto J
	}
	bX = *I(p.Add(a, u(o)))
	Fn9058(m, bX)
	a = m.M
J:
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bY {
		goto K
	}
	bZ = *I(p.Add(a, u(n)))
	Fn9058(m, bZ)
	a = m.M
K:
	aE = 11
	if bJ != 0 {
		ar = aE
		goto h
	}
	b0 = *I(p.Add(a, v(u(c))+1272))
	b1 = *I(p.Add(a, v(u(c))+1268))
	b2 = *I(p.Add(a, v(u(c))+1256))
	g = b1
	aF = aE
	r = 10
	e = b2
L:
	if g != b0 {
		goto M
	}
	ar = r
h:
	dl = i(*S(p.Add(a, v(u(c))+1235)))
	if -1 < dl {
		goto N
	}
	dm = *I(p.Add(a, v(u(c))+1224))
	dn = *I(p.Add(a, v(u(c))+1232))
	Fn9018(m, dm, dn&2147483647)
	a = m.M
N:
	do = i(*S(p.Add(a, v(u(c))+1251)))
	if -1 < do {
		goto O
	}
	dp = *I(p.Add(a, v(u(c))+1240))
	dq = *I(p.Add(a, v(u(c))+1248))
	Fn9018(m, dp, dq&2147483647)
	a = m.M
O:
	*I(p.Add(a, v(u(c))+560)) = c + 1256
	a3 = c + 560
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if w == 0 {
		goto P
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if w == a4 {
		as = w
		a6 = Q
		goto Q
	}
	x = a4 + -12
R:
	dr = i(*S(p.Add(a, base.MemoryEA(m, v(u(x+11)), 0, 1))))
	if -1 < dr {
		goto S
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, ds)
	a = m.M
S:
	if x != w {
		x = x + -12
		goto R
	}
	a5 = *I(p.Add(a, u(a3)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	as = dt
	a6 = a5
Q:
	*I(p.Add(a, v(u(Q))+4)) = w
	du = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	Fn9018(m, as, du-as)
	a = m.M
P:
	*I(p.Add(a, v(u(c))+560)) = c + 1268
	a7 = c + 560
	R = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if y == 0 {
		goto T
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if y == a8 {
		at = y
		ba = R
		goto U
	}
	z = a8 + -12
V:
	dv = i(*S(p.Add(a, base.MemoryEA(m, v(u(z+11)), 0, 1))))
	if -1 < dv {
		goto W
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, dw)
	a = m.M
W:
	if z != y {
		z = z + -12
		goto V
	}
	a9 = *I(p.Add(a, u(a7)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	at = dx
	ba = a9
U:
	*I(p.Add(a, v(u(R))+4)) = y
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4)))
	Fn9018(m, at, dy-at)
	a = m.M
T:
	T = ar
c:
	m.G0 = c + 1280
	return T
b:
	dz = i(m.ExcTag)
	d3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1235, 1))))
	if -1 < dA {
		goto X
	}
	dB = *I(p.Add(a, v(u(c))+1224))
	dC = *I(p.Add(a, v(u(c))+1232))
	Fn9018(m, dB, dC&2147483647)
	a = m.M
X:
	dD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1251, 1))))
	if -1 < dD {
		goto Y
	}
	dE = *I(p.Add(a, v(u(c))+1240))
	dF = *I(p.Add(a, v(u(c))+1248))
	Fn9018(m, dE, dF&2147483647)
	a = m.M
Y:
	*I(p.Add(a, v(u(c))+1240)) = c + 1256
	bb = c + 1240
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if A == 0 {
		goto Z
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if A == bc {
		au = A
		be = W
		goto aa
	}
	C = bc + -12
ab:
	dG = i(*S(p.Add(a, base.MemoryEA(m, v(u(C+11)), 0, 1))))
	if -1 < dG {
		goto ac
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, dH)
	a = m.M
ac:
	if C != A {
		C = C + -12
		goto ab
	}
	bd = *I(p.Add(a, u(bb)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	au = dI
	be = bd
aa:
	*I(p.Add(a, v(u(W))+4)) = A
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 4)))
	Fn9018(m, au, dJ-au)
	a = m.M
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1256, 4))) = c + 1268
	bf = c + 1256
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if D == 0 {
		goto ad
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if D == bg {
		av = D
		bi = X
		goto ae
	}
	E = bg + -12
af:
	dK = i(*S(p.Add(a, base.MemoryEA(m, v(u(E+11)), 0, 1))))
	if -1 < dK {
		goto ag
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, dL)
	a = m.M
ag:
	if E != D {
		E = E + -12
		goto af
	}
	bh = *I(p.Add(a, u(bf)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	av = dM
	bi = bh
ae:
	*I(p.Add(a, v(u(X))+4)) = D
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 4)))
	Fn9018(m, av, dN-av)
	a = m.M
ad:
	{
		m.ExcTag = u(dz)
		m.ExcVals[0] = v(d3)
		m.ExcPending = 1
	}
	return 0
e:
	if l6 != 0 {
		goto A
	}
	T = 10
	goto c
w:
	G = ay
	goto x
y:
	az = 4
	goto z
B:
	bv = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bw {
		goto ah
	}
	bx = *I(p.Add(a, u(f)))
	by = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bx, by&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto b
D:
	aC = bC
	goto E
f:
	bR = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bS {
		goto ai
	}
	bT = *I(p.Add(a, u(n)))
	Fn9058(m, bT)
	a = m.M
ai:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
	goto b
F:
	aD = bF
	goto G
g:
	bO = i(m.ExcTag)
	dR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bP {
		goto aj
	}
	bQ = *I(p.Add(a, u(o)))
	Fn9058(m, bQ)
	a = m.M
aj:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(dR)
		m.ExcPending = 1
	}
	goto f
H:
	bL = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bM {
		goto ak
	}
	bN = *I(p.Add(a, u(q)))
	Fn9058(m, bN)
	a = m.M
ak:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	goto g
al:
	ar = P
	goto h
M:
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if b3 < 0 {
		goto am
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1216)), 0, 4))) = b4
	dT = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+1208)) = dT
an:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if b9 < 0 {
		goto ao
	}
	aG = g
ap:
	ca = *I(p.Add(a, v(u(c))+1208))
	cb = i(*S(p.Add(a, v(u(c))+1219)))
	if cb < 0 {
		goto aq
	}
	aH = c + 1208
ar:
	aI = 0
	cc = Fn26991(m, c+560, 643, aG, aH, aI, aI, c+559)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = i(*B(p.Add(a, v(u(c))+559)))
	if ce != 0 {
		goto i
	}
	cf = Fn52861(m, c+32, c+560)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto i
	}
	ch = *I(p.Add(a, k[40]))
	switch ch + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
j:
	*I(p.Add(a, v(u(c))+28)) = 4550
	*I(p.Add(a, v(u(c))+24)) = 517148
	cq = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	dU = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = dU
	Fn52839(m, cq, c+8)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d = Fn54128(m, c+32)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if d == 0 {
		goto au
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 62, 1))))
	if ct&16 == 0 {
		goto av
	}
	Fn53909(m, d)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
av:
	Fn52872(m, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 0
	cx = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if cx&16 == cw {
		goto k
	}
	aL = 0
	cy = 18427480
	bj = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aL, i(18427480), 8)))))
	bk = bj + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aL, i(18427480), 8))), v(bk))
	dV = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if bj < dV {
		goto k
	}
	*J(p.Add(a, k[52])) = bk
k:
	dW = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, d, i(336), 8))), base.Ui64(j(1))))
	K = *I(p.Add(a, u(d)))
	cz = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(cz))
	cA = base.AtomicLoad32_8u(m, K, i(28))
	if cA != 1 {
		goto aw
	}
	cB = 0
	base.AtomicStore32_8(m, K, i(28), cB)
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Fn57688(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 0
	cF = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[44])) = cF + 1
aw:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4)))
	h = cG
	s = r
l:
	if h == d+180 {
		goto ax
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	cI = Fn9471(m, cH, l1)
	a = m.M
	if cI != 0 {
		N = s
		goto d
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 36, 4)))
	if cJ != 0 {
		N = s
		goto d
	}
	aM = 0
	ab = Fn53952(m, aa, l2, l4, aM, l5, aM)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aN = 10
	if ab == aN {
		N = aN
		goto d
	}
	cL = 0
	cM = i(*B(p.Add(a, k[53])))
	if cM&16 == cL {
		goto m
	}
	aO = 0
	cN = 18427480
	bl = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aO, i(18427480), 8)))))
	bm = bl + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aO, i(18427480), 8))), v(bm))
	dX = *J(p.Add(a, base.MemoryEA(m, 0, 18427496, 8)))
	if dX < bl {
		goto m
	}
	*J(p.Add(a, k[54])) = bm
m:
	dY = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, d, i(336), 8))), base.Ui64(j(1))))
	aP = 0
	L = *I(p.Add(a, k[55]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), u(aP))
	cO = base.AtomicLoad32_8u(m, L, i(28))
	if cO != 1 {
		a2 = aP
		goto ay
	}
	cP = 0
	base.AtomicStore32_8(m, L, i(28), cP)
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Fn57688(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = 0
	cT = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[44])) = cT + 1
	a2 = cS
ay:
	ao = a2
	P = ab
	ap = ab
	aq = e
n:
	dj = i(*S(p.Add(a, v(u(c))+1219)))
	if -1 < dj {
		goto az
	}
	dk = *I(p.Add(a, v(u(c))+1208))
	Fn9058(m, dk)
	a = m.M
az:
	if ao != 0 {
		g = g + 12
		aF = P
		r = ap
		e = aq
		goto L
	}
	goto al
am:
	b5 = *I(p.Add(a, u(e)))
	b6 = *I(p.Add(a, v(u(e))+4))
	Fn16351(m, c+1208, b5, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	goto an
i:
	ao = 0
	P = 68
	ap = r
	aq = e
	goto n
o:
	ao = 1
	P = aF
	ap = a1
	aq = e + 12
	goto n
aA:
	dh = 0
	di = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[44])) = di + 1
	goto o
a:
	de = i(m.ExcTag)
	d2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	df = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1219, 1))))
	if -1 < df {
		goto aB
	}
	dg = *I(p.Add(a, v(u(c))+1208))
	Fn9058(m, dg)
	a = m.M
aB:
	{
		m.ExcTag = u(de)
		m.ExcVals[0] = v(d2)
		m.ExcPending = 1
	}
	goto b
ao:
	aG = b8
	goto ap
aq:
	aH = ca
	goto ar
as:
	aK = *I(p.Add(a, k[28]))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 108, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 48, 4)))
	co = m.T0[cn].(func(*base.Module, i, i) i)(m, aK, c+32)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto j
at:
	aJ = *I(p.Add(a, k[28]))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 108, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 48, 4)))
	ck = m.T0[cj].(func(*base.Module, i, i) i)(m, aJ, c+32)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto j
p:
	c9 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), u(c9))
	da = base.AtomicLoad32_8u(m, t, i(28))
	if da != 1 {
		goto o
	}
	db = 0
	base.AtomicStore32_8(m, t, i(28), db)
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	Fn57688(m, dc)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto aA
au:
	aT = *I(p.Add(a, v(u(l3))+16))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 48, 4)))
	if aU == 0 {
		ag = af
		goto q
	}
	cZ = 0
	c0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aU, i(0), 4)))))
	if c0 == cZ {
		ag = af
		goto q
	}
	c1 = *I(p.Add(a, k[56]))
	ag = c1 + af
q:
	aV = *I(p.Add(a, v(u(l3))+16))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	l = Fn9478(m, c+32)
	a = m.M
	aX = l&-8 + 8
	d1 = j(*U(p.Add(a, v(u(ah))+28)))
	if v(base.I64_extend_i32_u(aW)+base.I64_extend_i32_u(aX)) <= v(d1) {
		aj = ah
		ak = aW
		goto r
	}
	ai = Fn59052(m, aV, l+1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if ai != 0 {
		goto aC
	}
	O = 0
aD:
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O+l)), 0, 1))) = b(aY)
	if l == aY {
		goto s
	}
	if l == 0 {
		goto s
	}
	base.MemoryCopy(m, O, c+32, l)
s:
	*I(p.Add(a, v(u(c))+20)) = O
	Fn54185(m, l6, c+20)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(l3))+16))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 32, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 48, 4)))
	if a0 == 0 {
		am = al
		goto t
	}
	c5 = 0
	c6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a0, i(0), 4)))))
	if c6 == c5 {
		am = al
		goto t
	}
	c7 = *I(p.Add(a, k[56]))
	am = c7 + al
t:
	an = *I(p.Add(a, k[55]))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 48, 4)))
	*I(p.Add(a, v(u(an))+48)) = am - ag + c8
	t = an
	a1 = r
	goto p
ax:
	cV = 0
	cW = i(*B(p.Add(a, k[53])))
	if cW&16 == cV {
		goto u
	}
	aS = 0
	cX = 18427480
	bn = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aS, i(18427480), 8)))))
	bo = bn + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aS, i(18427480), 8))), v(bo))
	dZ = *J(p.Add(a, base.MemoryEA(m, 0, 18427496, 8)))
	if dZ < bn {
		goto u
	}
	*J(p.Add(a, k[54])) = bo
u:
	d0 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, d, i(336), 8))), base.Ui64(j(1))))
	cY = *I(p.Add(a, k[55]))
	t = cY
	a1 = s
	goto p
d:
	aQ = *I(p.Add(a, v(u(h))+4))
	if aQ == 0 {
		goto aE
	}
	ac = aQ
aF:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if aR != 0 {
		ac = aR
		goto aF
	}
	h = ac
	s = N
	goto l
aE:
	ad = h
aG:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if base.B2i32(ad == cU) == 0 {
		ad = ae
		goto aG
	}
	h = ae
	s = N
	goto l
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4))) = ak + aX
	O = aj + ak
	goto aD
aC:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	aj = ai
	ak = c3
	goto r
}
func Fn54395(m *base.Module, l0 int32) int32 {
	a := m.M
	var bS, c, l, ak, aR, aS, bT, bU, bV, aT, aU, bW, bX, bY, bZ, b0 i
	var b1, aV, b2, aW, n, aX, aY, e, b3, aZ, al, b4, b5, b6, am, a0 i
	var f, an, b7, b8, ao, ap, C, G, b9, ca, a1, aq, a2, ar, cb, cc i
	var as, at, au, cd, a3, o, av, a4, D, K, L, N, aw, ax, ce, cf i
	var s, cg, a5, ay, a6, ch, a7, az, a8, ci, d, aA, t, a9, ba, cj i
	var ck, cl, bb, bc, cm, cn, co, bd, cp, cq, aB, be, cr, aC, bf, cs i
	var bg, E, bh, ct, O, cu, bi, F, bj, bk, bl, bm, P, cv, w, Q i
	var R, T, V, W, cw, cx, cy, cz, X, aD, cA, bn, cB, aE, aF, g i
	var aG, Y, aH, aI, aJ, x, aK, aL, aM, bo, bp, bq, br, bs, Z, cC i
	var y, aa, ab, ac, ad, ae, cD, cE, cF, cG, z, cH, cI, bt, cJ, cK i
	var aN, cL, bu, cM, bv, cN, cO, bw, cP, cQ, aO, af, bx, by, cR, cS i
	var cT, cU, cV, bz, bA, ag, bB, bC, bD, ah, bE, bF, bG, cW, bH, bI i
	var bJ, bK, cX, cY, cZ, ai, c0, c1 i
	var q, bL, bM, c2, c3, aP, bN, bO, A, aQ, aj, bP, bQ, bR, c4, c5 j
	var c6, c7, r, c8, c9, da, db, dc j
	_, _, _, _, _, _, _, _, _, _ = bT, bW, b9, cj, cm, cx, cE, cP, cY, c0
	bS = m.G0
	c = bS - 1328
	m.G0 = c
	base.MemoryFill(m, c+1240, i(0), i(63))
	q = 0
	*J(p.Add(a, base.MemoryEA32(m, u(c+1312), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA32(m, u(c), 1304, 1312))) = q
	l = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1324, 1328))) = l
	ak = 1
	*B(p.Add(a, v(u(c))+1320)) = b(ak)
	aR = c + 112
	*J(p.Add(a, base.MemoryEA32(m, u(aR), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c+120), 0, 4))) = l
	aS = c + 124
	*I(p.Add(a, u(aR))) = aS
	*J(p.Add(a, v(u(c))+104)) = q
	*I(p.Add(a, v(u(c))+644)) = l
	*J(p.Add(a, v(u(c))+636)) = q
	*I(p.Add(a, v(u(c))+108)) = aS
	bT = 116
	bU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(116), 4)))))
	bV = bU + ak
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(116), 4))), u(bV))
	aT = c + 656
	*J(p.Add(a, base.MemoryEA32(m, u(aT), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c+664), 0, 4))) = l
	aU = c + 668
	*I(p.Add(a, u(aT))) = aU
	*J(p.Add(a, v(u(c))+648)) = q
	*I(p.Add(a, v(u(c))+1188)) = l
	*J(p.Add(a, v(u(c))+1180)) = q
	*I(p.Add(a, v(u(c))+652)) = aU
	bW = 660
	bX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(660), 4)))))
	bY = bX + ak
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(660), 4))), u(bY))
	*I(p.Add(a, v(u(c))+1196)) = l
	*B(p.Add(a, v(u(c))+1194)) = b(l)
	*I(p.Add(a, v(u(c))+1208)) = l
	*I(p.Add(a, v(u(c))+100)) = l
	bZ = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 33, 34))))
	if bZ&16 != 0 {
		ai = 0
		goto b
	}
	b0 = *I(p.Add(a, base.MemoryEA32(m, u(l0), 40, 44)))
	b1 = *I(p.Add(a, base.MemoryEA32(m, u(l0), 44, 48)))
	if b1&67108864 != 0 {
		goto o
	}
	aV = 10
p:
	b2 = *I(p.Add(a, v(u(l0))+36))
	aW = i(u(b2) >> 13)
	n = aW & 1023
	aX = i(u(b0)>>(uint(aV)%32))<<3&8184 + n<<4
	if aX != 0 {
		goto q
	}
	aY = 64
r:
	e = Fn59055(m, 0, aY, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if e == 0 {
		goto s
	}
	aZ = e + 16
	bL = 0
	*J(p.Add(a, base.MemoryEA32(m, u(aZ), 0, 8))) = bL
	*J(p.Add(a, base.MemoryEA32(m, u(e), 8, 16))) = bL
	al = e + 24
	b4 = 0
	*I(p.Add(a, base.MemoryEA32(m, u(al), 0, 4))) = b4
	*I(p.Add(a, u(aZ))) = e
	*I(p.Add(a, base.MemoryEA32(m, u(e), 20, 24))) = e
	b5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, al, i(0), 4)))))
	b6 = b5 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, al, i(0), 4))), u(b6))
s:
	*I(p.Add(a, v(u(c))+100)) = e
	am = *I(p.Add(a, base.MemoryEA32(m, u(e), 20, 24)))
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(am), 40, 44)))
	f = n << 3
	bM = base.I64_extend_i32_u(f)
	c2 = j(*U(p.Add(a, v(u(am))+28)))
	if v(base.I64_extend_i32_u(a0)+bM) <= v(c2) {
		ao = a0
		ap = am
		goto d
	}
	an = Fn59052(m, e, f)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if an != 0 {
		goto t
	}
	C = 0
u:
	G = 0
	b9 = base.B2i32(f == G)
	if f == G {
		goto v
	}
	base.MemoryFill(m, C, i(0), f)
v:
	ca = *I(p.Add(a, base.MemoryEA32(m, 0, 18459580, 18459584)))
	switch ca {
	case 0:
		goto w
	case 1:
		o = G
		av = 1
		goto c
	case 2:
		goto x
	default:
	}
	Fn58989(m, 0, 507200, 5462)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c0 = Fn53157(m, c+104)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto f
	}
	m.G0 = c + 1328
	return ai
g:
	ai = 0
	goto b
a:
	cX = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cY = Fn53157(m, c+104)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto f
	}
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
f:
	return 0
o:
	aV = 20
	goto p
q:
	aY = aX
	goto r
d:
	*I(p.Add(a, base.MemoryEA32(m, u(ap), 40, 44))) = ao + f
	C = ap + ao
	goto u
t:
	b8 = *I(p.Add(a, base.MemoryEA32(m, u(an), 40, 44)))
	ao = b8
	ap = an
	goto d
c:
	aP = j(*U(p.Add(a, base.MemoryEA32(m, u(l0), 372, 376))))
	if aP == 0 {
		goto y
	}
	bN = aP
z:
	bO = *J(p.Add(a, k[57]))
	if v(aP) < v(bO) {
		goto A
	}
	A = bO
B:
	a4 = C + n<<3 + -8
	D = 0
	K = D
	L = D
	N = D
	aw = D
	ax = D
C:
	if v(base.I64_extend_i32_u(aw)) < v(A) {
		goto D
	}
	if n == 0 {
		goto E
	}
	aQ = j(*U(p.Add(a, base.MemoryEA32(m, u(l0), 376, 380))))
	aj = A + base.I64_extend_i32_u(N)
	bP = base.I64_div_u_s(aQ, aj*10)
	if v(bP) < v(A) {
		goto F
	}
	bQ = A
G:
	bR = base.I64_extend_i32_u(L) + aj + -1
	ce = *I(p.Add(a, v(u(l0))+364))
	cf = *I(p.Add(a, v(u(l0))+360))
	s = 0
H:
	c4 = *J(p.Add(a, base.MemoryEA32(m, u(C+s), 0, 8)))
	c5 = base.I64_div_u_s(c4*aQ+bR, aj)
	*J(p.Add(a, base.MemoryEA32(m, u(cf+s), 0, 8))) = c5 + bQ
	*J(p.Add(a, base.MemoryEA32(m, u(ce+s), 0, 8))) = A
	if o == 0 {
		goto I
	}
	cg = *I(p.Add(a, v(u(l0))+368))
	c6 = *J(p.Add(a, base.MemoryEA32(m, u(o+s), 0, 8)))
	c7 = base.I64_div_u_s(c6*aQ+bR, aj)
	*J(p.Add(a, base.MemoryEA32(m, u(cg+s), 0, 8))) = c7
I:
	a5 = s + 8
	if n<<3 != a5 {
		s = a5
		goto H
	}
E:
	ay = *I(p.Add(a, v(u(c))+100))
	a6 = *I(p.Add(a, base.MemoryEA32(m, u(ay), 20, 24)))
	Fn59059(m, ay)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a7 = 1
	if a6 == 0 {
		ai = a7
		goto b
	}
	az = a6
J:
	a8 = *I(p.Add(a, base.MemoryEA32(m, u(az), 8, 12)))
	Fn59057(m, ay, az)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if a8 != 0 {
		az = a8
		goto J
	}
	ai = a7
	goto b
w:
	a3 = 0
	o = a3
	av = a3
	goto c
x:
	a1 = *I(p.Add(a, v(u(c))+100))
	aq = *I(p.Add(a, base.MemoryEA32(m, u(a1), 20, 24)))
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(aq), 40, 44)))
	c3 = j(*U(p.Add(a, v(u(aq))+28)))
	if v(base.I64_extend_i32_u(a2)+bM) <= v(c3) {
		as = a2
		at = aq
		goto h
	}
	ar = Fn59052(m, a1, f)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ar != 0 {
		goto K
	}
	au = 0
L:
	if f == G {
		goto M
	}
	base.MemoryFill(m, au, i(0), f)
M:
	o = au
	av = 1
	goto c
h:
	*I(p.Add(a, base.MemoryEA32(m, u(at), 40, 44))) = as + f
	au = at + as
	goto L
K:
	cc = *I(p.Add(a, base.MemoryEA32(m, u(ar), 40, 44)))
	as = cc
	at = ar
	goto h
y:
	bN = 1
	goto z
A:
	A = bN
	goto B
D:
	d = c + 104
	aA = 1
	t = 0
	r = 0
	*J(p.Add(a, base.MemoryEA32(m, u(d), 544, 552))) = r
	a9 = c + 656
	*J(p.Add(a, base.MemoryEA32(m, u(a9), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA32(m, u(d), 1120, 1128))) = r
	*B(p.Add(a, base.MemoryEA32(m, u(d), 1128, 1129))) = b(aA)
	*I(p.Add(a, v(u(d))+1084)) = t
	*J(p.Add(a, v(u(d))+1076)) = r
	ba = c + 668
	*I(p.Add(a, v(u(d))+548)) = ba
	*I(p.Add(a, base.MemoryEA32(m, u(c+664), 0, 4))) = t
	*I(p.Add(a, u(a9))) = ba
	cj = 556
	ck = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	cl = ck + aA
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(cl))
	*J(p.Add(a, u(d))) = r
	bb = c + 112
	*J(p.Add(a, base.MemoryEA32(m, u(bb), 0, 8))) = r
	*I(p.Add(a, v(u(d))+540)) = t
	*J(p.Add(a, v(u(d))+532)) = r
	*I(p.Add(a, base.MemoryEA32(m, u(c+120), 0, 4))) = t
	bc = c + 124
	*I(p.Add(a, v(u(d))+4)) = bc
	*I(p.Add(a, u(bb))) = bc
	cm = 12
	cn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	co = cn + aA
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(co))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = r
	*H(p.Add(a, v(u(d))+1088)) = h(t)
	*B(p.Add(a, v(u(d))+1090)) = b(t)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bd = Fn54363(m, l0, 1, c+1240, 507200, 5485, c+104)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if bd != 0 {
		goto N
	}
	Fn57561(m, c+104)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(c))+100))
	be = *I(p.Add(a, base.MemoryEA32(m, u(aB), 20, 24)))
	Fn59059(m, aB)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if be == 0 {
		goto g
	}
	aC = be
O:
	bf = *I(p.Add(a, base.MemoryEA32(m, u(aC), 8, 12)))
	Fn59057(m, aB, aC)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if bf != 0 {
		aC = bf
		goto O
	}
	bH = K
	bI = L
	bJ = N
	bK = ax
P:
	if bd != 0 {
		K = bH
		L = bI
		N = bJ
		aw = aw + 1
		ax = bK
		goto C
	}
	goto g
F:
	bQ = bP
	goto G
N:
	bg = 0
	E = *I(p.Add(a, k[56]))
	bh = bg - E
	ct = *I(p.Add(a, v(u(c))+1248))
	O = bh & ct
	cu = i(*S(p.Add(a, base.MemoryEA32(m, u(O), 42, 43))))
	if cu < bg {
		goto Q
	}
	bi = 101
R:
	F = O + bi
	bj = i(*H(p.Add(a, base.MemoryEA32(m, u(F+-2), 0, 2))))
	bk = 8
	bl = bj<<(uint(bk)%32) | i(u(bj)>>(uint(bk)%32))
	bm = bl & 65535
	P = F & bh
	cv = i(*S(p.Add(a, base.MemoryEA32(m, u(P), 42, 43))))
	if -1 < cv {
		w = bm
		goto i
	}
	if bl&65535 != 0 {
		goto S
	}
	w = 0
i:
	if u(w) < u(E) {
		goto T
	}
	Q = *I(p.Add(a, v(u(P))+34))
	R = *I(p.Add(a, v(u(P))+4))
	T = 24
	V = 65280
	W = 8
	*I(p.Add(a, base.MemoryEA32(m, u(c+64), 0, 4))) = R<<(uint(T)%32) | R&V<<(uint(W)%32) | (i(u(R)>>(uint(W)%32))&V | i(u(R)>>(uint(T)%32)))
	*I(p.Add(a, v(u(c))+48)) = w
	*I(p.Add(a, v(u(c))+56)) = F
	*I(p.Add(a, v(u(c))+52)) = (E + -1) & F
	*I(p.Add(a, v(u(c))+60)) = Q<<(uint(T)%32) | Q&V<<(uint(W)%32) | (i(u(Q)>>(uint(W)%32))&V | i(u(Q)>>(uint(T)%32)))
	cw = *I(p.Add(a, k[42]))
	cx = Fn9386(m, cw, 1557723, c+48)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto e
Q:
	bi = 99
	goto R
S:
	w = (E + -1) & (F + bm)
	goto i
T:
	if w != 0 {
		goto U
	}
	X = 0
V:
	if (E+-1)&X&-5 != 112 {
		goto W
	}
	aE = L
	aF = K
j:
	aG = X
	aH = N
	aJ = ax
	aK = aF
	g = aG
	Y = aH
	aI = aJ
	x = aK
X:
	aL = *I(p.Add(a, k[56]))
	aM = aL + -1
	bo = aM & -5
	if bo&g == 112 {
		bt = Y
		goto k
	}
	bp = i(*H(p.Add(a, base.MemoryEA32(m, u(g+-2), 0, 2))))
	bq = 8
	br = bp<<(uint(bq)%32) | i(u(bp)>>(uint(bq)%32))
	bs = br & 65535
	Z = (0 - aL) & g
	cC = i(*S(p.Add(a, base.MemoryEA32(m, u(Z), 42, 43))))
	if -1 < cC {
		y = bs
		goto l
	}
	if br&65535 != 0 {
		goto Y
	}
	y = 0
l:
	if u(y) < u(aL) {
		goto Z
	}
	aa = *I(p.Add(a, v(u(Z))+34))
	ab = *I(p.Add(a, v(u(Z))+4))
	ac = 24
	ad = 65280
	ae = 8
	*I(p.Add(a, base.MemoryEA32(m, u(c+32), 0, 4))) = ab<<(uint(ac)%32) | ab&ad<<(uint(ae)%32) | (i(u(ab)>>(uint(ae)%32))&ad | i(u(ab)>>(uint(ac)%32)))
	*I(p.Add(a, v(u(c))+16)) = y
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+20)) = aM & g
	*I(p.Add(a, v(u(c))+28)) = aa<<(uint(ac)%32) | aa&ad<<(uint(ae)%32) | (i(u(aa)>>(uint(ae)%32))&ad | i(u(aa)>>(uint(ac)%32)))
	cD = *I(p.Add(a, k[42]))
	cE = Fn9386(m, cD, 1557723, c+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto e
W:
	*I(p.Add(a, v(u(c))+96)) = 5507
	*I(p.Add(a, v(u(c))+92)) = 507200
	c8 = *J(p.Add(a, v(u(c))+92))
	*J(p.Add(a, v(u(c))+40)) = c8
	aD = Fn59087(m, X, l0, K, -1, c+40, c+100)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bn = 1
	if o == 0 {
		aE = bn
		aF = aD
		goto j
	}
	Fn54396(m, l0, n, aD, o)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aE = bn
	aF = aD
	goto j
U:
	X = P + w
	goto V
m:
	if (bA^aW)&1023 != 0 {
		goto n
	}
	ag = *I(p.Add(a, v(u(O))+8))
	bB = 24
	bC = 65280
	bD = 8
	if ag<<(uint(bB)%32)|ag&bC<<(uint(bD)%32)|(i(u(ag)>>(uint(bD)%32))&bC|i(u(ag)>>(uint(bB)%32))) != -1 {
		goto aa
	}
	ah = *I(p.Add(a, v(u(O))+12))
	bE = 24
	bF = 65280
	bG = 8
	if ah<<(uint(bE)%32)|ah&bF<<(uint(bG)%32)|(i(u(ah)>>(uint(bG)%32))&bF|i(u(ah)>>(uint(bE)%32))) == -1 {
		goto n
	}
aa:
	db = *J(p.Add(a, base.MemoryEA32(m, u(a4), 0, 8)))
	*J(p.Add(a, u(a4))) = db + 1
n:
	Fn57561(m, c+104)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bH = x
	bI = aE
	bJ = bt
	bK = aI
	goto P
ab:
	cU = *I(p.Add(a, v(u(l0))+40))
	cV = i(*B(p.Add(a, v(u(l0))+47)))
	if cV&4 != 0 {
		goto ac
	}
	bz = 10
ad:
	bA = i(u(cU) >> (uint(bz) % 32))
	goto m
ae:
	*I(p.Add(a, v(u(c))+84)) = 5526
	*I(p.Add(a, v(u(c))+80)) = 507200
	c9 = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+8)) = c9
	aN = Fn59087(m, z, l0, aI, -1, c+8, c+100)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bu = 0
	cM = i(*B(p.Add(a, v(u(l0))+33)))
	if cM&16 == bu {
		bw = bu
		goto af
	}
	bv = 0
	cN = *I(p.Add(a, k[56]))
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u((bv-cN)&z)), 64, 2))))
	bw = base.B2i32(cO != bv)
af:
	cP = Fn57928(m, g, z, x, aN, l0, bw, av, c+88, 1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(c))+88))
	if u(n) <= u(aO) {
		goto ag
	}
	af = C + aO<<3
	bx = n - aO
ah:
	da = *J(p.Add(a, base.MemoryEA32(m, u(af), 0, 8)))
	*J(p.Add(a, u(af))) = da + 1
	by = bx + -1
	if by != 0 {
		af = af + 8
		bx = by
		goto ah
	}
ag:
	if o == 0 {
		goto ai
	}
	Fn54396(m, l0, n, aN, o)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
ai:
	cS = Fn56667(m, l0, g, x)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aG = z
	aH = cS + Y
	aJ = x
	aK = aN
	g = aG
	Y = aH
	aI = aJ
	x = aK
	goto X
k:
	cJ = i(*B(p.Add(a, v(u(l0))+32)))
	if cJ&64 == 0 {
		goto ab
	}
	cK = *I(p.Add(a, v(u(l0))+36))
	bA = i(u(cK) >> 13)
	goto m
Y:
	y = aM & (g + bs)
	goto l
Z:
	if y != 0 {
		goto aj
	}
	z = 0
ak:
	if bo&z != 112 {
		goto ae
	}
	cH = Fn56667(m, l0, g, x)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bt = cH + Y
	goto k
aj:
	z = Z + y
	goto ak
ac:
	bz = 20
	goto ad
}
func Fn55209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, c, a8, a9, ba, f, bb, bc, bd, ak, d, be, al, E, bf, bg i
	var bh, bi, F, bj, bk, G, am, K, bl, bm, L, N, g, an, O, ao i
	var P, bn, bo, Q, R, r, bp, bq, br, ap, aq, bs, bt, bu, bv, bw i
	var bx, x, ar, by, as, bz, s, bA, bB, bC, at, bD, au, bE, bF, l i
	var bG, bH, bI, av, S, aw, T, ax, V, ay, az, bJ, bK, W, X, k i
	var Y, bL, bM, aA, bN, Z, y, aa, aB, bO, bP, bQ, bR, bS, bT, bU i
	var aC, aD, z, aE, aF, bV, aG, bW, bX, ab, aH, bY, bZ, aI, b0, b1 i
	var b2, b3, aJ, b4, ac, aK, b5, aL, b6, b7, b8, aM, b9, ca, cb, cc i
	var aN, cd, ad, aO, ce, ae, e, cf, aP, af, cg, ch, ci, cj, t, ck i
	var cl, cm, cn, ag, aQ, co, cp, C, ah, aR, o, cq, aS, cr, n, cs i
	var aT, ct, cu, cv, cw, cx, aU, aV, cy, D, aW, cz, cA, aX, cB, ai i
	var aY, cC, cD, cE, aZ, a0, cF, cG, cH, cI, a1, cJ, aj, a2, cK, q i
	var cL, cM, cN i
	var a3, a4, cO, a5, cP, cQ, cR, cS, cT, A, w, cU, cV, cW, cX, cY j
	var cZ, c0, a6 j
	_, _, _, _ = bY, b7, cD, cL
	a7 = m.G0
	c = a7 - 768
	m.G0 = c
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if a8 != a9 {
		goto l
	}
	Fn58989(m, 1464655, 505913, 1302)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = Fn58867(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn58918(m, f, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 216, 4))) = 156018
	a3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 744, 8))) = a3
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 756, 8))) = a3
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	*B(p.Add(a, v(u(c))+752)) = b(bd)
	ak = 0
	d = Fn59055(m, ak, 512, ak)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	al = d + 16
	a4 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = a4
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = a4
	E = d + 24
	bf = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = bf
	*I(p.Add(a, u(al))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4)))))
	bh = bg + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), u(bh))
m:
	*I(p.Add(a, v(u(c))+748)) = d
	bi = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	bj = Fn54724(m, F)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+744)) = bj
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	cO = j(*U(p.Add(a, v(u(G))+28)))
	if v(base.I64_extend_i32_u(am)+16) <= v(cO) {
		L = G
		N = am
		goto f
	}
	K = Fn59052(m, d, 16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if K != 0 {
		goto n
	}
	g = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 23358
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	*I(p.Add(a, v(u(g))+8)) = 23359
	*I(p.Add(a, u(g))) = 23360
	a5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 8))) = a5
	*J(p.Add(a, v(u(c))+728)) = a5
	an = *I(p.Add(a, v(u(g))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	cP = j(*U(p.Add(a, v(u(O))+28)))
	if v(base.I64_extend_i32_u(ao)+24) <= v(cP) {
		Q = O
		R = ao
		goto g
	}
	P = Fn59052(m, an, 20)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if P != 0 {
		goto p
	}
	r = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = 40
	*I(p.Add(a, u(r))) = g
	*J(p.Add(a, v(u(r))+8)) = 17179869184
	bp = *I(p.Add(a, u(g)))
	bq = m.T0[bp].(func(*base.Module, i, i) i)(m, g, 160)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, v(u(r))+4)) = bq
	*I(p.Add(a, v(u(c))+740)) = r
	ap = 0
	*I(p.Add(a, v(u(c))+692)) = ap
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, v(u(c))+704)) = cQ
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	*I(p.Add(a, v(u(c))+716)) = aq
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	*I(p.Add(a, v(u(c))+688)) = bs
	bt = *I(p.Add(a, v(u(l0))+4))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 32, 4)))
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(bu)), 8, 8)))
	*J(p.Add(a, v(u(c))+696)) = cR
	bv = *I(p.Add(a, u(l2)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv<<3)), 11156628, 4)))
	*I(p.Add(a, v(u(c))+712)) = bw
	Fn54699(m, c+688, c+32, ap)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	x = 0
	ar = Fn54127(m, x, x, c+32, x, x, x)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	as = 0
	Fn53890(m, ar, as, as)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 100, 4)))
	bA = *I(p.Add(a, v(u(l0))+4))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 496, 4)))
	at = Fn9055(m, 48)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if at != 0 {
		goto r
	}
	au = Fn9036(m, 4)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = 9706628
	Fn9040(m, au, 9706744, 3542)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4))) = N + 16
	g = L + N
	goto o
n:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	L = K
	N = bm
	goto f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4))) = R + 24
	r = Q + R
	goto q
p:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	Q = P
	R = bo
	goto g
r:
	cS = *J(p.Add(a, v(u(f))+48))
	l = Fn55285(m, at, s, cS, bC)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+756)) = l
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 47, 1))))
	if bI&4 != 0 {
		goto s
	}
	av = 10
t:
	S = i(u(bH)>>(uint(av)%32)) & 1023
	aw = S * 20
	T = aw + 28
	ax = (aw + 35) & 65528
	V = *I(p.Add(a, v(u(d))+20))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	cT = j(*U(p.Add(a, v(u(V))+28)))
	if v(base.I64_extend_i32_u(ax)+base.I64_extend_i32_u(ay)) <= v(cT) {
		W = V
		X = ay
		goto u
	}
	az = Fn59052(m, d, T)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 40, 4)))
	W = az
	X = bK
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4))) = X + ax
	k = W + X
	if T == 0 {
		goto v
	}
	base.MemoryFill(m, k, i(0), T)
v:
	Y = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 2))) = h(Y)
	*H(p.Add(a, v(u(k))+2)) = h(S)
	*H(p.Add(a, u(k))) = h(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = Y
	*I(p.Add(a, v(u(k))+8)) = k + 28
	*H(p.Add(a, v(u(k))+4)) = h(S)
	*I(p.Add(a, v(u(c))+760)) = k
	bL = *I(p.Add(a, v(u(s))+40))
	bM = *I(p.Add(a, v(u(s))+44))
	if bM&67108864 != 0 {
		goto w
	}
	aA = 10
x:
	Fn53946(m, k, s, i(u(bL)>>(uint(aA)%32))&1023)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	A = 0
	*J(p.Add(a, v(u(c))+24)) = A
	Z = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4))) = 6
	y = 0
	*B(p.Add(a, v(u(Z))+44)) = b(y)
	w = *J(p.Add(a, v(u(f))+48))
	*B(p.Add(a, v(u(c))+23)) = b(w)
	cU = j(v(w) >> 8)
	*B(p.Add(a, v(u(c))+22)) = b(cU)
	cV = j(v(w) >> 16)
	*B(p.Add(a, v(u(c))+21)) = b(cV)
	cW = j(v(w) >> 24)
	*B(p.Add(a, v(u(c))+20)) = b(cW)
	cX = j(v(w) >> 32)
	*B(p.Add(a, v(u(c))+19)) = b(cX)
	cY = j(v(w) >> 40)
	*B(p.Add(a, v(u(c))+18)) = b(cY)
	aa = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 68, 4))) = 7
	*B(p.Add(a, v(u(aa))+64)) = b(y)
	*I(p.Add(a, v(u(Z))+40)) = c + 18
	aB = 24
	*I(p.Add(a, v(u(aa))+60)) = c + aB
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = y
	*I(p.Add(a, v(u(c))+48)) = y
	*J(p.Add(a, v(u(c))+36)) = 42949672960
	*I(p.Add(a, v(u(c))+32)) = 11160628
	*J(p.Add(a, v(u(c))+52)) = A
	*J(p.Add(a, v(u(c))+72)) = A
	*I(p.Add(a, v(u(c))+44)) = l1
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	*I(p.Add(a, v(u(c))+68)) = bO
	bP = *I(p.Add(a, v(u(l0))+4))
	bQ = *I(p.Add(a, v(u(l2))+8))
	bR = *I(p.Add(a, v(u(l2))+4))
	bS = base.I32_div_s(bQ-bR, aB)
	bT = Fn55158(m, bP, bS)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(l2))+4))
	aD = *I(p.Add(a, v(u(l2))+8))
	if aC == aD {
		goto h
	}
	z = aC
	aE = y
y:
	aF = z + 16
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	if cZ != 0 {
		goto z
	}
	Fn58989(m, 1083222, 505913, 1415)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
e:
	return 0
s:
	av = 20
	goto t
w:
	aA = 20
	goto x
b:
	cL = Fn55308(m, c+32)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.G0 = c + 768
	return q
A:
	aL = Fn55317(m, c+32)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aL == 10 {
		goto B
	}
	b7 = Fn54703(m, f)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+216)) = 9359917
	aM = Fn55289(m, l, aL)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+688)) = l + 32
	Fn55286(m, c+688)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	*I(p.Add(a, v(u(c))+688)) = f
	Fn58874(m, f)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn58876(m, c+688)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(d))+20))
	Fn59059(m, d)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aN == 0 {
		q = aM
		goto b
	}
	ad = aN
C:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	Fn59057(m, d, ad)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aO != 0 {
		ad = aO
		goto C
	}
	q = aM
	goto b
h:
	bY = Fn54703(m, f)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+216)) = 9359917
	aI = Fn55289(m, l, 10)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+688)) = l + 32
	Fn55286(m, c+688)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	*I(p.Add(a, v(u(c))+688)) = f
	Fn58874(m, f)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn58876(m, c+688)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(d))+20))
	Fn59059(m, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if aJ == 0 {
		q = aI
		goto b
	}
	ac = aJ
D:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	Fn59057(m, d, ac)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aK != 0 {
		ac = aK
		goto D
	}
	q = aI
	goto b
E:
	if ab != 0 {
		goto A
	}
	goto h
z:
	*J(p.Add(a, v(u(c))+688)) = 0
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 8)))
	*J(p.Add(a, v(u(c))+696)) = c0
	aG = Fn55311(m, c+32, z, bT, c+688)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aG != 10 {
		q = aG
		goto b
	}
	bX = *I(p.Add(a, u(aF)))
	ab = aE + bX
	aH = z + 24
	if aH != aD {
		z = aH
		aE = ab
		goto y
	}
	goto E
B:
	*J(p.Add(a, v(u(c))+688)) = 0
	ae = 0
	*I(p.Add(a, v(u(c))+12)) = ae
	e = Fn59055(m, ae, 1000, ae)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if e == 0 {
		goto F
	}
	aP = e + 16
	a6 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = a6
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = a6
	af = e + 24
	cg = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = cg
	*I(p.Add(a, u(aP))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	ch = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af, i(0), 4)))))
	ci = ch + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, af, i(0), 4))), u(ci))
F:
	cj = *I(p.Add(a, u(g)))
	t = m.T0[cj].(func(*base.Module, i, i) i)(m, g, 20)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4))) = 8
	*I(p.Add(a, u(t))) = g
	*J(p.Add(a, v(u(t))+8)) = 137438953472
	cl = *I(p.Add(a, u(g)))
	cm = m.T0[cl].(func(*base.Module, i, i) i)(m, g, 256)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(t))+4)) = cm
	ag = ab
G:
	aQ = Fn55320(m, c+32, c+12)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aQ != 10 {
		D = aQ
		aW = ag
		goto H
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	C = e + cp
	ah = 0
	aR = *I(p.Add(a, v(u(e))+20))
	if aR == ah {
		n = ah
		goto i
	}
	o = aR
I:
	if u(C) < u(o) {
		goto j
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if u(o+cq) < u(C) {
		goto j
	}
	n = o
i:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if C == n+cs {
		goto d
	}
	aT = C - n
	*I(p.Add(a, v(u(n))+40)) = aT
	if e == n {
		goto d
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if aT != ct {
		goto d
	}
	Fn59057(m, e, n)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
d:
	Fn59059(m, e)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, v(u(c))+12))
	Fn55208(m, c+744, c+728, t, c+688, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aU = ag + -1
	aV = Fn55323(m, c+32)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if aV == 10 {
		ag = aU
		goto G
	}
	D = aV
	aW = aU
H:
	if D != 1502 {
		goto k
	}
	if aW == 0 {
		goto J
	}
	Fn58989(m, 1085020, 505913, 1459)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
K:
	n = ah
	goto i
j:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn59057(m, e, o)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aS != 0 {
		o = aS
		goto I
	}
	goto K
k:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if aX == 0 {
		goto L
	}
	ai = aX
M:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	Fn59057(m, e, ai)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if aY != 0 {
		ai = aY
		goto M
	}
L:
	cD = Fn54703(m, f)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+216)) = 9359917
	if D == 1502 {
		goto N
	}
	aZ = D
O:
	a0 = Fn55289(m, l, aZ)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 764, 4))) = l + 32
	Fn55286(m, c+764)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	*I(p.Add(a, v(u(c))+764)) = f
	Fn58874(m, f)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn58876(m, c+764)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(d))+20))
	Fn59059(m, d)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if a1 == 0 {
		q = a0
		goto b
	}
	aj = a1
P:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	Fn59057(m, d, aj)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if a2 != 0 {
		aj = a2
		goto P
	}
	q = a0
	goto b
J:
	Fn55208(m, c+744, c+728, t, c+688, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto k
N:
	aZ = 10
	goto O
}
func Fn56165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, l, d, a7, a8, ab, a9, w, ba, x, bb, ac, bc, bd, be, bf i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, ad, bH, bI, y, bJ i
	var bK, bL, bM, z, bN, bO, ae, bP, bQ, bR, bS, bT, s, bU, n, bV i
	var af, ag, bW, ah, A, ai, bX, bY, aj, ak, al, bZ, am, b0, b1, b2 i
	var an, b3, b4, b5, b6, C, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg i
	var ch, ci, cj, ck, cl, cm, cn, co, cp, ao, cq, cr, cs, ct, cu, cv i
	var cw, ap, cx, aq, ar, as, g, D, cy, cz, cA, cB, cC, cD, cE, cF i
	var E, e, at, au, av, aw, ax, cG, f, cH, cI, cJ, cK, cL, cM, cN i
	var cO, cP, cQ, ay, cR, F, az, cS, aA, aB, cT, cU, cV, cW, cX, cY i
	var o, cZ, c0, c1, c2, G, K, c3, c4, c5, c6, c7, c8, c9, q, aC i
	var aD, da, db, dc, dd, L, N, O, aE, aF, aG, de, df, dg, aH, dh i
	var di, dj, dk, aI, dl, P, aJ, dm, aK, dn, aL, Q, aM, aN, do, dp i
	var dq, dr, ds, dt, du, aO, dv, dw, dx, dy, aP, aQ, R, S, dz, aR i
	var dA, dB, dC, dD, dE, dF, dG, aS, dH, aT, dI, aU, r, dJ, dK, dL i
	var dM, t, T, aV, U, dN, aW, aX, V, dO, aY, dP, dQ, dR, dS, dT i
	var W, aZ, dU, a0, dV, dW, dX, dY, dZ, d0, d1, d2, a1, d3, d4, a2 i
	var X, d5, d6, a3, d7, d8, d9, ea, c i
	var Y, h, a4, a5, Z, eb, aa j
	_, _ = a8, cp
	a6 = m.G0
	l = a6 - 32
	m.G0 = l
	d = 1
	a7 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18408304, 1))))
	if a7 != 0 {
		c = d
		goto b
	}
	a8 = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	a9 = i(*B(p.Add(a, k[58])))
	if a9 != 0 {
		goto u
	}
	if ab == 0 {
		goto v
	}
u:
	if ab == 0 {
		goto w
	}
	w = 0
	Fn52178(m, 1881, w, w)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = w
b:
	m.G0 = l + 32
	return c
v:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 364, 4)))
	if u(bc) < 1018 {
		goto x
	}
	bd = Fn52177(m, 1117)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = bd
	c = d
	goto b
w:
	x = 0
	Fn52178(m, 1836, x, x)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		c = x
		goto b
	}
a:
	return 0
x:
	bf = *I(p.Add(a, v(u(ac))+148))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 148, 4)))
	bj = Fn52808(m, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn52808(m, bf)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bj == bl {
		goto y
	}
	bn = Fn52177(m, 3187)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = bn
	c = d
	goto b
y:
	Fn52820(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 8)))
	if Y&-1067557336370944 == 0 {
		goto z
	}
	if Y&8192 == 0 {
		c = d
		goto b
	}
	bq = *I(p.Add(a, v(u(l2))+4))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 164, 4)))
	if br != 2 {
		goto A
	}
	bs = Fn52177(m, 4083)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = bs
	c = d
	goto b
z:
	if Y&4194304 == 0 {
		goto k
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 12, 4)))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 224, 1))))
	if by != 1 {
		goto k
	}
	bz = Fn52177(m, 1851)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = bz
	c = 1
	goto b
A:
	bu = Fn52177(m, 1850)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = bu
	c = d
	goto b
k:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 32, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if bC != bD {
		c = d
		goto b
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 4, 4)))
	bG = *I(p.Add(a, v(u(l0))+8))
	ad = Fn56166(m, l2, bF, bG, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = 0
	bI = *I(p.Add(a, v(u(l2))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 164, 4)))
	bJ = *I(p.Add(a, v(u(l0))+504))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 4, 4)))
	bL = Fn56167(m, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto c
	}
	switch ad + -1 {
	case 0, 1, 3:
		goto l
	case 2:
		goto B
	default:
	}
c:
	h = *J(p.Add(a, v(u(l2))+72))
	if h&262144 == 0 {
		goto m
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 1434, 1))))
	if ca&96 != 0 {
		goto m
	}
	cb = Fn52177(m, 1861)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = cb
	c = d
	goto b
l:
	*I(p.Add(a, v(u(l2))+88)) = ad
	c = 7
	goto b
B:
	z = *I(p.Add(a, v(u(l2))+4))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 164, 4)))
	switch bN {
	case 0:
		goto C
	case 1:
		goto c
	default:
		s = z
	}
n:
	bU = *I(p.Add(a, v(u(l0))+504))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	if ag == ah {
		al = af
		goto D
	}
	A = ag
	ai = af
E:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 72, 4)))
	aj = ai + base.B2i32(bY == 0)
	ak = *I(p.Add(a, u(A)))
	if ak != ah {
		A = ak
		ai = aj
		goto E
	}
	al = aj
D:
	if u(al+bV&1023) < 1021 {
		goto F
	}
	if y != 2 {
		goto c
	}
	bZ = *I(p.Add(a, v(u(n))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = bZ
	am = 0
	Fn52178(m, 4158, am, l+16)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	c = am
	goto b
C:
	bO = *I(p.Add(a, v(u(l0))+504))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 4, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 49, 1))))
	if bP&32 != 0 {
		s = z
		goto n
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 100, 4)))
	bR = Fn54483(m, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto c
	}
	bT = *I(p.Add(a, v(u(l2))+4))
	s = bT
	goto n
F:
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 1))))
	if u((b1+1)&255) < 65 {
		goto G
	}
	if y != 2 {
		goto c
	}
	b2 = *I(p.Add(a, v(u(n))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = b2
	an = 0
	Fn52178(m, 4092, an, l)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	c = an
	goto b
G:
	b4 = *I(p.Add(a, v(u(l0))+8))
	b5 = Fn56331(m, l2, b4, l1, n)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto H
	}
	if y != 2 {
		goto c
	}
	C = 0
	Fn52178(m, 4157, C, C)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	c = C
	goto b
H:
	b8 = i(*B(p.Add(a, v(u(l2))+8)))
	if b8 != 0 {
		goto c
	}
	goto l
m:
	if h&48 != 32 {
		goto I
	}
	cd = Fn52177(m, 1853)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = cd
	c = d
	goto b
I:
	if h&131072 == 0 {
		goto g
	}
	cf = *I(p.Add(a, u(l1)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 444, 4)))
	if u(cg) < 64 {
		goto g
	}
	ch = *I(p.Add(a, v(u(l0))+504))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 100, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 60, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 8, 1))))
	if cm == 8 {
		goto g
	}
	cn = Fn52177(m, 1171)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = cn
	c = d
	goto b
g:
	cp = base.B2i32(h&33344 == 0)
	if h&33344 == 0 {
		goto o
	}
	if h&-33348 != 0 {
		goto p
	}
	ao = *I(p.Add(a, u(l1)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 516, 4)))
	if cq == 0 {
		goto J
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 520, 4)))
	if cr != 0 {
		goto p
	}
J:
	cs = *I(p.Add(a, v(u(l0))+8))
	ct = Fn56168(m, cs, l1, l2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto o
	}
p:
	cv = Fn52177(m, 3103)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = cv
	c = d
	goto b
o:
	ap = *I(p.Add(a, v(u(l2))+16))
	if ap != 0 {
		goto K
	}
	aG = 1
L:
	de = i(*B(p.Add(a, v(u(l2))+76)))
	if de&64 == 0 {
		aH = aG
		goto M
	}
	df = Fn52177(m, 3060)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = df
	aH = 0
M:
	dh = *I(p.Add(a, v(u(l0))+504))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 4, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 320, 4)))
	if dj == 0 {
		goto d
	}
	dk = *I(p.Add(a, u(l1)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 372, 4)))
	if aI == 0 {
		goto d
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	P = dl + 4
	aJ = aI
N:
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if dm&128 != 0 {
		goto O
	}
	aK = aJ + -1
	if aK == 0 {
		goto d
	}
	P = P + 112
	aJ = aK
	goto N
h:
	c = 5
	goto b
P:
	d9 = Fn52177(m, 1855)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = d9
	c = 1
	goto b
K:
	cx = *I(p.Add(a, v(u(l2))+4))
	aq = *I(p.Add(a, v(u(l2))+12))
	ar = ap
	as = aq
	g = aq
	D = 1
Q:
	if h&33344 == 0 {
		goto i
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if cy&128 == 0 {
		goto i
	}
	cz = *I(p.Add(a, v(u(l0))+504))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 4, 4)))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 49, 1))))
	if cB&2 != 0 {
		goto i
	}
	cC = Fn52177(m, 3103)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = cC
	c = 1
	goto b
R:
	aG = O
	goto L
i:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if cE == 0 {
		L = ar
		N = as
		O = D
		goto q
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	E = D
	e = cF
S:
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 2))))
	au = cx + 112
	av = at + 1
T:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	ax = av + -1
	if ax != 0 {
		au = aw
		av = ax
		goto T
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(cG+at<<2)), 0, 4)))
	*I(p.Add(a, u(e))) = f
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))) = b(cH)
	cI = *I(p.Add(a, v(u(f))+12))
	cJ = *I(p.Add(a, v(u(f))+24))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 56, 4)))
	*I(p.Add(a, v(u(e))+8)) = cI - cK
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 72, 4)))
	if cM != 0 {
		q = E
		goto e
	}
	cN = *I(p.Add(a, v(u(l0))+504))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 4, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 320, 4)))
	if cP == 0 {
		o = f
		goto f
	}
	cQ = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 372, 4)))
	if ay == 0 {
		o = f
		goto f
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	F = cR + 4
	az = ay
U:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if cS&128 != 0 {
		goto V
	}
	aA = az + -1
	if aA == 0 {
		o = f
		goto f
	}
	F = F + 112
	az = aA
	goto U
q:
	aE = 112
	aF = g + aE
	if u(aF) < u(N+L*aE) {
		ar = L
		as = N
		g = aF
		D = O
		goto Q
	}
	goto R
W:
	dc = *I(p.Add(a, v(u(l2))+16))
	dd = *I(p.Add(a, v(u(l2))+12))
	L = dc
	N = dd
	O = q
	goto q
e:
	aC = 24
	aD = e + aC
	da = *I(p.Add(a, v(u(g))+52))
	db = *I(p.Add(a, v(u(g))+12))
	if u(aD) < u(da+db*aC) {
		E = q
		e = aD
		goto S
	}
	goto W
f:
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 101, 1))))
	if cZ&2 == 0 {
		G = o
		K = E
		goto X
	}
	c0 = Fn52177(m, 1854)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = c0
	c2 = *I(p.Add(a, u(e)))
	G = c2
	K = 0
X:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 132, 4)))
	if c3 == 0 {
		q = K
		goto e
	}
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 136, 1))))
	if c4&1 != 0 {
		q = K
		goto e
	}
	c5 = i(*B(p.Add(a, v(u(l2))+73)))
	if c5&2 == 0 {
		goto Y
	}
	c6 = Fn52177(m, 3103)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = c6
	c = 1
	goto b
V:
	aB = *I(p.Add(a, k[28]))
	cT = *I(p.Add(a, v(u(f))+40))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 112, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 32, 4)))
	cW = m.T0[cV].(func(*base.Module, i, i, i) i)(m, aB, cT, 967292)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto P
	}
	cY = *I(p.Add(a, u(e)))
	o = cY
	goto f
Y:
	c8 = Fn52177(m, 3178)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = c8
	q = 0
	goto e
d:
	dH = *I(p.Add(a, v(u(l0))+504))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 12, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 428, 4)))
	aU = 1
	*I(p.Add(a, v(u(aT))+428)) = dI + aU
	r = 3
	if aH&aU == 0 {
		c = r
		goto b
	}
	dJ = i(*B(p.Add(a, v(u(l2))+72)))
	if dJ&16 != 0 {
		goto Z
	}
	dK = Fn56169(m, l2)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK == 0 {
		goto j
	}
Z:
	dM = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 372, 4)))
	if t == 0 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	aV = t
	U = T + 4
aa:
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if dN&128 != 0 {
		goto r
	}
	aW = aV + -1
	if aW != 0 {
		aV = aW
		U = U + 112
		goto aa
	}
	aX = t
	V = T + 4
ab:
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1, 1))))
	if dO&4 != 0 {
		goto r
	}
	aY = aX + -1
	if aY == 0 {
		goto j
	}
	aX = aY
	V = V + 112
	goto ab
O:
	dn = *I(p.Add(a, v(u(l2))+20))
	if dn == 0 {
		goto ac
	}
	aL = 0
	Q = aL
	aM = aL
ad:
	aN = *I(p.Add(a, k[28]))
	do = *I(p.Add(a, v(u(l2))+24))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do+Q)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 56, 4)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 112, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 32, 4)))
	dt = m.T0[ds].(func(*base.Module, i, i, i) i)(m, aN, dq, 762230)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		goto ae
	}
	aO = aM + 1
	dv = *I(p.Add(a, v(u(l2))+20))
	if !(u(dv) <= u(aO)) {
		Q = Q + 4
		aM = aO
		goto ad
	}
ac:
	dy = *I(p.Add(a, v(u(l0))+8))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 48, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if aQ == 0 {
		goto d
	}
	R = aQ
	S = aP + 4
af:
	dz = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 102, 2))))
	if dz&1056 == 0 {
		goto s
	}
	aR = *I(p.Add(a, k[28]))
	dA = *I(p.Add(a, v(u(R))+40))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 112, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 32, 4)))
	dD = m.T0[dC].(func(*base.Module, i, i, i) i)(m, aR, dA, 967292)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD != 0 {
		goto s
	}
	dF = Fn52177(m, 1856)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = dF
	c = 1
	goto b
ae:
	dw = Fn52177(m, 1856)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = dw
	c = 1
	goto b
s:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if aS != 0 {
		R = aS
		S = S + 4
		goto af
	}
	goto d
j:
	a4 = *J(p.Add(a, v(u(l2))+72))
	if a4&16 != 0 {
		Z = a4
		goto ag
	}
	dZ = Fn56169(m, l2)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	a5 = *J(p.Add(a, v(u(l2))+72))
	if dZ == 0 {
		aa = a5
		goto t
	}
	Z = a5
ag:
	if Z&16384 == 0 {
		aa = Z
		goto t
	}
	d1 = Fn56170(m, l2)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		c = r
		goto b
	}
	eb = *J(p.Add(a, v(u(l2))+72))
	aa = eb
t:
	if aa&1 == 0 {
		goto h
	}
	a1 = *I(p.Add(a, v(u(l2))+28))
	if a1 == 0 {
		goto h
	}
	d3 = *I(p.Add(a, v(u(l2))+32))
	d4 = *I(p.Add(a, v(u(l2))+12))
	a2 = a1
	X = d3
ah:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d4+d5*112)), 4, 1))))
	if d6&128 != 0 {
		goto ai
	}
	a3 = a2 + -1
	if a3 == 0 {
		goto h
	}
	a2 = a3
	X = X + 4
	goto ah
r:
	dP = *I(p.Add(a, v(u(l0))+504))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 4, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 320, 4)))
	if dR != 0 {
		goto aj
	}
	W = T + 4
	aZ = t
ak:
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))))
	if dU&4 != 0 {
		goto al
	}
	a0 = aZ + -1
	if a0 == 0 {
		goto am
	}
	W = W + 112
	aZ = a0
	goto ak
aj:
	dS = Fn52177(m, 1795)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = dS
	c = 1
	goto b
am:
	dX = Fn52177(m, 1857)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = dX
	c = r
	goto b
al:
	dV = Fn52177(m, 3060)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = dV
	c = r
	goto b
ai:
	d7 = Fn52177(m, 1857)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4))) = d7
	c = r
	goto b
}
func Fn58349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var au, bB, e, d, D, f, bC, N, av, aw, Z, ax, ay, bD, bE, aa i
	var ab, k, r, az, aA, bF, bG, aB, bH, aC, aD, bI, bJ, bK, aE, ac i
	var aF, aG, bL, bM, ad, ae, l, s, aH, aI, bN, bO, aJ, bP, aK, aL i
	var bQ, bR, bS, bT, g, c, af, bU, bV, bW, G, aM, ag, bX, bY, x i
	var bZ, ah, aN, aO, b0, b1, b2, aP, aQ, b3, b4, b5, b6, b7, aR, b8 i
	var b9, ca, aS, cb, ai, cc, aT, cd, ce, cf, aU, O, P, cg, ch, ci i
	var aj, E, aV, aW, cj, ck, cl, aX, aY, cm, cn, co, cp, ak, cq, cr i
	var cs, aZ, ct, cu, cv, Q, cw, cx, a0, cy, al, F, a1, a2, cz, cA i
	var cB, a3, a4, cC, cD, cE, a5, cF, cG, cH, a6, cI, a7, n, cJ, a8 i
	var am, cK, cL, cM, cN, cO, a9, cP, ba, bb, cQ, cR, cS, cT, bc, bd i
	var cU, an, be, cV, cW, cX, bf, cY, cZ, bg, R, bh, bi, c0, c1, c2 i
	var c3, bj, y, z, c4, o, bk, c5, c6, c7, c8, ao, c9, da, db, dc i
	var dd, de, df, bl, bm, dg, bn, dh, di, dj, S, bo, dk, dl, dm, ap i
	var bp, bq, aq, dn, K, do, dp, dq, dr, br, bs, ds, T, bt, bu, bv i
	var ar, dt, du, dv, dw, bw, dx, bx, dy, dz, dA, dB, as, V, W, dC i
	var dD, dE, X, Y, by, dF, at, bz, dG, L i
	var dH, A, dI, C, q, dJ, t, dK, w, bA, dL, dM, dN, dO, dP, dQ j
	_, _, _, _, _, _, _, _, _, _, _ = bF, bI, bN, bQ, b0, b3, cj, cm, cs, cz, cC
	au = 0
	bB = m.G0
	e = bB - 496
	m.G0 = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 84, 4)))
	f = *I(p.Add(a, v(u(l2))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 480, 8))) = 0
	*I(p.Add(a, v(u(e))+476)) = au
	*I(p.Add(a, v(u(e))+472)) = au
	*I(p.Add(a, v(u(e))+64)) = 100
	*I(p.Add(a, v(u(e))+60)) = e + 64
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 100, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 384, 4)))
	if av != 0 {
		g = av
		goto n
	}
	aw = *I(p.Add(a, v(u(f))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	dH = j(*U(p.Add(a, v(u(Z))+28)))
	if v(base.I64_extend_i32_u(ax)+1152) <= v(dH) {
		aa = Z
		ab = ax
		goto o
	}
	ay = Fn59052(m, aw, 1152)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 40, 4)))
	aa = ay
	ab = bE
o:
	k = aa + ab
	*I(p.Add(a, v(u(f))+380)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4))) = ab + 1152
	r = 0
	az = k + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 548, 4))) = r
	*J(p.Add(a, v(u(k))+540)) = A
	*J(p.Add(a, u(k))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(k+24)), 0, 4))) = r
	aA = k + 28
	*I(p.Add(a, u(az))) = aA
	*I(p.Add(a, v(u(k))+12)) = aA
	bF = 20
	bG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(20), 4)))))
	aB = 1
	bH = bG + aB
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(20), 4))), u(bH))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 552, 8))) = A
	aC = k + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 1092, 4))) = r
	*J(p.Add(a, v(u(k))+1084)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(k+568)), 0, 4))) = r
	aD = k + 572
	*I(p.Add(a, v(u(k))+556)) = aD
	*I(p.Add(a, u(aC))) = aD
	bI = 564
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(564), 4)))))
	bK = bJ + aB
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(564), 4))), u(bK))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 1144, 2))) = h(r)
	*I(p.Add(a, v(u(k))+1100)) = r
	*B(p.Add(a, v(u(k))+1098)) = b(r)
	*I(p.Add(a, v(u(k))+1112)) = r
	aE = *I(p.Add(a, v(u(f))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 20, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 40, 4)))
	dI = j(*U(p.Add(a, v(u(ac))+28)))
	if v(base.I64_extend_i32_u(aF)+1152) <= v(dI) {
		ad = ac
		ae = aF
		goto p
	}
	aG = Fn59052(m, aE, 1152)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 40, 4)))
	ad = aG
	ae = bM
p:
	l = ad + ae
	*I(p.Add(a, v(u(f))+384)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4))) = ae + 1152
	s = 0
	aH = l + 16
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 548, 4))) = s
	*J(p.Add(a, v(u(l))+540)) = C
	*J(p.Add(a, u(l))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 4))) = s
	aI = l + 28
	*I(p.Add(a, u(aH))) = aI
	*I(p.Add(a, v(u(l))+12)) = aI
	bN = 20
	bO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(20), 4)))))
	aJ = 1
	bP = bO + aJ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(20), 4))), u(bP))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 552, 8))) = C
	aK = l + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1092, 4))) = s
	*J(p.Add(a, v(u(l))+1084)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l+568)), 0, 4))) = s
	aL = l + 572
	*I(p.Add(a, v(u(l))+556)) = aL
	*I(p.Add(a, u(aK))) = aL
	bQ = 564
	bR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(564), 4)))))
	bS = bR + aJ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(564), 4))), u(bS))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 1144, 2))) = h(s)
	*I(p.Add(a, v(u(l))+1100)) = s
	*B(p.Add(a, v(u(l))+1098)) = b(s)
	*I(p.Add(a, v(u(l))+1112)) = s
	bT = *I(p.Add(a, v(u(f))+384))
	g = bT
n:
	c = g + 8
	af = *I(p.Add(a, v(u(l2))+80))
	if l4 != 0 {
		goto q
	}
	if af != 0 {
		G = g
		aM = af
		goto r
	}
	Fn58094(m, l2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, v(u(f))+384))
	bW = *I(p.Add(a, v(u(l2))+80))
	G = bV
	aM = bW
r:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 60, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1112, 4)))
	if bX != 12231 {
		goto s
	}
	Fn57561(m, G+8)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
s:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1145, 1))) = b(x)
	q = 0
	*J(p.Add(a, u(G))) = q
	bZ = *I(p.Add(a, v(u(f))+20))
	dJ = *J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 392, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 440, 8))) = dJ
	ah = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = q
	aN = g + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(ah)
	*I(p.Add(a, v(u(c))+1084)) = x
	*J(p.Add(a, v(u(c))+1076)) = q
	aO = g + 572
	*I(p.Add(a, v(u(c))+548)) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(g+568)), 0, 4))) = x
	*I(p.Add(a, u(aN))) = aO
	b0 = 556
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	b2 = b1 + ah
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(b2))
	*J(p.Add(a, u(c))) = q
	aP = g + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = q
	*I(p.Add(a, v(u(c))+540)) = x
	*J(p.Add(a, v(u(c))+532)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = x
	aQ = g + 28
	*I(p.Add(a, v(u(c))+4)) = aQ
	*I(p.Add(a, u(aP))) = aQ
	b3 = 12
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	b5 = b4 + ah
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(b5))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = q
	*H(p.Add(a, v(u(c))+1088)) = h(x)
	*B(p.Add(a, v(u(c))+1090)) = b(x)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	b6 = *I(p.Add(a, v(u(f))+20))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 49, 1))))
	if b7&1 == 0 {
		goto g
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1108, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR<<2)), 14862258, 1))))
	if b8 != 1 {
		goto t
	}
	*I(p.Add(a, v(u(g))+1108)) = 2
t:
	if aR != 2 {
		goto g
	}
	b9 = i(*B(p.Add(a, v(u(c))+1090)))
	if b9 != 1 {
		goto h
	}
	ca = *I(p.Add(a, v(u(c))+1092))
	Fn57557(m, 18416520, ca)
	a = m.M
	aS = 0
	*I(p.Add(a, v(u(c))+1092)) = aS
	*B(p.Add(a, v(u(c))+1090)) = b(aS)
	cb = *I(p.Add(a, v(u(c))+1100))
	if cb != 2 {
		goto h
	}
	*I(p.Add(a, v(u(c))+1100)) = 0
h:
	*I(p.Add(a, v(u(g))+1108)) = 2
g:
	ai = base.B2i32(u(l1+-1) < 2)
	cc = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 2, 2))))
	if cc == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4))) = l1
	*I(p.Add(a, v(u(d))+88)) = 1
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	cd = *I(p.Add(a, v(u(f))+20))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(cd)), 49, 1))))
	if ce&128 == 0 {
		goto v
	}
	Fn54359(m, f, aT, D, l1, d, 512284, 4088, c, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
w:
	bg = 0
	*I(p.Add(a, v(u(d))+136)) = bg
	*B(p.Add(a, v(u(d))+92)) = b(bg)
	*I(p.Add(a, v(u(d))+128)) = 3
	y = ai
	z = ag
b:
	c4 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bk = (c4 + -1) & o
	switch bk + -99 {
	case 0, 2:
		goto c
	default:
	}
	if bk&-5 == 112 {
		goto c
	}
	c5 = *I(p.Add(a, v(u(f))+20))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 48, 4)))
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+c6&1+-6)), 0, 1))))
	if c7&32 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(e))+56)) = 4110
	*I(p.Add(a, v(u(e))+52)) = 512284
	dN = *J(p.Add(a, v(u(e))+52))
	*J(p.Add(a, v(u(e))+16)) = dN
	c8 = *I(p.Add(a, v(u(e))+60))
	ao = Fn59087(m, o, f, c8, -1, e+16, e+472)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+60)) = ao
	switch l3 + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
i:
	df = base.B2i32(f == N)
	if df == 0 {
		goto z
	}
	S = o
A:
	bo = *I(p.Add(a, v(u(l2))+16))
	if bo&2 == 0 {
		ap = bo
		goto B
	}
	dk = *I(p.Add(a, v(u(e))+60))
	Fn58351(m, l2, S, N, dk)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *I(p.Add(a, v(u(l2))+16))
	ap = dm
B:
	bp = 96
	if ap&bp != bp {
		goto C
	}
	*I(p.Add(a, v(u(e))+48)) = 4168
	*I(p.Add(a, v(u(e))+44)) = 512284
	dO = *J(p.Add(a, v(u(e))+44))
	*J(p.Add(a, v(u(e))+8)) = dO
	if ap&134217728 != 0 {
		goto D
	}
	bq = o
E:
	if f == N {
		goto F
	}
	aq = bq
G:
	dn = *I(p.Add(a, v(u(e))+60))
	K = Fn59087(m, aq, f, dn, -1, e+8, e+472)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+60)) = K
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(K+8+dp<<2)), 0, 4)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	br = dr & 1073741823
	bs = dq&268435455 + br
	if bs == 0 {
		goto H
	}
	base.MemoryCopy(m, l0+4, aq-br, bs)
H:
	ds = *I(p.Add(a, v(u(K))+8))
	T = ds&1073741823 + 4
	bt = 24
	bu = 65280
	bv = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = T<<(uint(bt)%32) | T&bu<<(uint(bv)%32) | (i(u(T)>>(uint(bv)%32))&bu | i(u(T)>>(uint(bt)%32)))
I:
	bx = *I(p.Add(a, v(u(f))+384))
	dy = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4))) = dy
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4))) = dz
	dA = Fn53959(m, f, o, d+100, d+140, d+144)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = dA
	as = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4))) = as
	dP = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = dP
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 232, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = dQ
	X = 10
J:
	Y = *I(p.Add(a, v(u(e))+472))
	if Y == 0 {
		L = X
		goto d
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	Fn59059(m, Y)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if by == 0 {
		L = X
		goto d
	}
	at = by
K:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	Fn59057(m, Y, at)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if bz != 0 {
		at = bz
		goto K
	}
	L = X
d:
	m.G0 = e + 496
	return L
a:
	return 0
u:
	switch l1 + -1 {
	case 0, 2:
		goto L
	default:
		y = ai
		z = ag
		goto b
	}
v:
	Fn54348(m, f, aT, D, l1, 1, d, 0, 512284, 4088, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto w
q:
	aU = 1
	O = base.B2i32(l4 == aU)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 60, 4)))
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 284, 1))))
	if cg != aU {
		goto j
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 285, 1))))
	if ch != 0 {
		goto j
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1112, 4)))
	if ci == 12231 {
		goto M
	}
	aj = 1
	E = 0
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = t
	aV = g + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(aj)
	*I(p.Add(a, v(u(c))+1084)) = E
	*J(p.Add(a, v(u(c))+1076)) = t
	aW = g + 572
	*I(p.Add(a, v(u(c))+548)) = aW
	*I(p.Add(a, base.MemoryEA(m, v(u(g+568)), 0, 4))) = E
	*I(p.Add(a, u(aV))) = aW
	cj = 556
	ck = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	cl = ck + aj
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(cl))
	*J(p.Add(a, u(c))) = t
	aX = g + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = t
	*I(p.Add(a, v(u(c))+540)) = E
	*J(p.Add(a, v(u(c))+532)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = E
	aY = g + 28
	*I(p.Add(a, v(u(c))+4)) = aY
	*I(p.Add(a, u(aX))) = aY
	cm = 12
	cn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	co = cn + aj
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(co))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = t
	*H(p.Add(a, v(u(c))+1088)) = h(E)
	*B(p.Add(a, v(u(c))+1090)) = b(E)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	Fn54342(m, d+108)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if ak == 0 {
		goto e
	}
	dK = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
	cq = Fn53756(m, 8, ak, dK, 0, 512284, 4020, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, ak, i(16), 4))), base.Ui32(i(1))))
	if cq == 0 {
		goto e
	}
M:
	aZ = Fn58350(m, base.B2i32(l4 == 1), l3, d, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aZ == 10 {
		y = O
		z = P
		goto b
	}
	L = aZ
	goto d
N:
	cW = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = cW
	cX = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = cX
	bf = Fn58350(m, base.B2i32(l4 == 1), l3, d, c)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if bf == 10 {
		y = O
		z = P
		goto b
	}
	L = bf
	goto d
e:
	Q = *I(p.Add(a, v(u(f))+384))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1112, 4)))
	if cw != 12231 {
		goto O
	}
	Fn57561(m, Q+8)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
O:
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1145, 1))) = b(a0)
	*J(p.Add(a, u(Q))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 285, 1))) = b(a0)
	if l4 != 1 {
		goto k
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if cy != 2 {
		goto k
	}
	*I(p.Add(a, v(u(d))+132)) = 1
k:
	al = 1
	F = 0
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = w
	a1 = g + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(al)
	*I(p.Add(a, v(u(c))+1084)) = F
	*J(p.Add(a, v(u(c))+1076)) = w
	a2 = g + 572
	*I(p.Add(a, v(u(c))+548)) = a2
	*I(p.Add(a, base.MemoryEA(m, v(u(g+568)), 0, 4))) = F
	*I(p.Add(a, u(a1))) = a2
	cz = 556
	cA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	cB = cA + al
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(cB))
	*J(p.Add(a, u(c))) = w
	a3 = g + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = w
	*I(p.Add(a, v(u(c))+540)) = F
	*J(p.Add(a, v(u(c))+532)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = F
	a4 = g + 28
	*I(p.Add(a, v(u(c))+4)) = a4
	*I(p.Add(a, u(a3))) = a4
	cC = 12
	cD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	cE = cD + al
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(cE))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = w
	*H(p.Add(a, v(u(c))+1088)) = h(F)
	*B(p.Add(a, v(u(c))+1090)) = b(F)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	a5 = *I(p.Add(a, v(u(g))+1108))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5<<2)), 14862258, 1))))
	if cF != 1 {
		goto P
	}
	*I(p.Add(a, v(u(g))+1108)) = 2
P:
	if a5 != 2 {
		goto Q
	}
	cG = i(*B(p.Add(a, v(u(c))+1090)))
	if cG != 1 {
		goto l
	}
	cH = *I(p.Add(a, v(u(c))+1092))
	Fn57557(m, 18416520, cH)
	a = m.M
	a6 = 0
	*I(p.Add(a, v(u(c))+1092)) = a6
	*B(p.Add(a, v(u(c))+1090)) = b(a6)
	cI = *I(p.Add(a, v(u(c))+1100))
	if cI != 2 {
		goto l
	}
	*I(p.Add(a, v(u(c))+1100)) = 0
l:
	*I(p.Add(a, v(u(g))+1108)) = 2
Q:
	a7 = 0
	n = Fn59055(m, a7, 256, a7)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if n == 0 {
		goto R
	}
	a8 = n + 16
	bA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = bA
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bA
	am = n + 24
	cK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = cK
	*I(p.Add(a, u(a8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = n
	cL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, am, i(0), 4)))))
	cM = cL + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, am, i(0), 4))), u(cM))
R:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	a9 = Fn53960(m, f, cN, cO, n)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+88)) = 1
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4)))
	bb = *I(p.Add(a, v(u(d))+132))
	cQ = *I(p.Add(a, v(u(f))+20))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(cQ)), 49, 1))))
	if cR&128 == 0 {
		goto S
	}
	Fn54359(m, f, ba, a9, bb, d, 512284, 4058, c, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
T:
	bc = 0
	*I(p.Add(a, v(u(d))+136)) = bc
	*B(p.Add(a, v(u(d))+92)) = b(bc)
	*I(p.Add(a, v(u(d))+128)) = 3
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	Fn59059(m, n)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if bd == 0 {
		y = O
		z = P
		goto b
	}
	an = bd
U:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	Fn59057(m, n, an)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if be != 0 {
		an = be
		goto U
	}
	y = O
	z = P
	goto b
j:
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1145, 1))))
	if cu != 0 {
		goto e
	}
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 285, 1))))
	if cv != 1 {
		goto N
	}
	goto e
S:
	Fn54348(m, f, ba, a9, bb, 1, d, 0, 512284, 4058, c)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto T
L:
	R = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = R
	bh = base.B2i32(l1 == R)
	if l1 == R {
		goto V
	}
	bi = 3
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4))) = bi
	c0 = *I(p.Add(a, v(u(f))+20))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 49, 1))))
	if c1&128 == 0 {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 492, 4))) = 565
	*I(p.Add(a, v(u(e))+488)) = 338747
	dL = *J(p.Add(a, v(u(e))+488))
	*J(p.Add(a, v(u(e))+32)) = dL
	Fn54362(m, bh, f, d, 0, e+32, c)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
Y:
	bj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 4))) = bj
	*B(p.Add(a, v(u(d))+92)) = b(bj)
	*I(p.Add(a, v(u(d))+128)) = 3
	y = ai
	z = ag
	goto b
V:
	bi = R
	goto W
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 492, 4))) = 568
	*I(p.Add(a, v(u(e))+488)) = 338747
	dM = *J(p.Add(a, v(u(e))+488))
	*J(p.Add(a, v(u(e))+24)) = dM
	Fn54360(m, bh, f, 1, d, 0, e+24, c)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto Y
f:
	W = *I(p.Add(a, v(u(f))+384))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 1112, 4)))
	if dC != 12231 {
		goto Z
	}
	Fn57561(m, W+8)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
Z:
	dE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1145, 1))) = b(dE)
	*J(p.Add(a, u(W))) = 0
	X = V
	goto J
m:
	V = 1500
	goto f
c:
	bw = Fn58350(m, y, l3, d, c)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if bw == 10 {
		goto b
	}
	V = bw
	goto f
y:
	dd = Fn57925(m, D, o, f, ao)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		goto m
	}
	goto i
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 488, 4))) = 0
	da = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 2))))
	db = Fn57923(m, D, o, f, ao, da, e+488)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		goto i
	}
	goto m
z:
	bl = 0
	bm = Fn58344(m, e+480, l2, f, o, z, e+476, e+60, e+472, bl, c, bl)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if bm != 10 {
		V = bm
		goto f
	}
	bn = *I(p.Add(a, v(u(e))+476))
	dh = *I(p.Add(a, v(u(f))+20))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 48, 4)))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn+di&1+-6)), 0, 1))))
	if dj&32 != 0 {
		goto c
	}
	S = bn
	goto A
C:
	ar = 0
	dt = *I(p.Add(a, v(u(l2))+8))
	du = *I(p.Add(a, v(u(e))+60))
	dv = Fn58339(m, l0, l2, S, ar, 1, N, dt, du, ar, ar, l2+184)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto I
	}
	V = 11
	goto f
D:
	bq = S
	goto E
F:
	aq = o
	goto G
}
func Fn58474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, bO, c, aM, aN, bP, bQ, aO, bR, aP, aQ, bS, bT, bU, d, ab i
	var w, aR, aS, bV, bW, bX, aT, aU, bY, bZ, b0, x, b1, e, aV, o i
	var b2, aW, ac, b3, b4, b5, ad, b6, b7, aX, ae, b8, af, b9, aY, ca i
	var aZ, cb, a0, cc, ag, cd, O, ah, ce, cf, a1, a2, cg, ai, aj, ch i
	var ci, a3, cj, a4, ck, a5, ak, cl, al, y, cm, cn, a6, co, a7, l i
	var cp, a8, z, q, F, a9, cq, P, cr, ba, bb, G, K, cs, am, bc i
	var t, g, ct, cu, cv, cw, bd, cx, cy, cz, cA, cB, cC, cD, cE, cF i
	var cG, cH, cI, cJ, cK, cL, cM, f, cN, cO, cP, cQ, cR, cS, cT, cU i
	var cV, cW, an, be, cX, ao, ap, bf, cY, bg, cZ, c0, aq, c1, ar, as i
	var bh, at, Q, n, c2, bi, au, c3, c4, c5, av, c6, c7, c8, bj, c9 i
	var aw, bk, da, A, R, db, dc, bl, ax, dd, ay, de, bm, df, bn, dg i
	var bo, dh, az, di, T, aA, dj, dk, bp, bq, dl, aB, aC, dm, dn, br i
	var do, bs, dp, bt, aD, dq, aE, C, dr, bu, aF, ds, W, X, dt, du i
	var bv, Y, dv, dw, aG, aH, dx, dy, aI, bw, dz, bx, by, dA, Z, dB i
	var bz, aJ, dC, L, dD, dE, dF, bA, dG, dH, dI, bB, dJ, dK, dL, bC i
	var bD, bE, dM, dN, dO, dP, dQ, dR, dS, dT, dU, aa, aK, bF, dV, aL i
	var bG, dW, N, dX, dY, dZ, d0, d1, d2 i
	var D, r, bH, d3, d4, d5, d6, d7, d8, d9, E, ea, eb, bI, ec, ed j
	var ee, bJ, bK, ef, eg, eh, ei, ej, ek, el, bL, em, en, bM, bN, eo j
	var ep j
	_, _, _, _, _, _, _, _, _, _, _, _ = bP, bS, bV, bY, cm, cJ, cL, cT, c7, dT, dZ, d1
	s = 0
	D = 0
	bO = m.G0
	c = bO - 1232
	m.G0 = c
	aM = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = s
	aN = c + 68
	*I(p.Add(a, u(aM))) = aN
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = s
	*J(p.Add(a, v(u(c))+580)) = D
	*I(p.Add(a, v(u(c))+52)) = aN
	bP = 60
	bQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4)))))
	aO = 1
	bR = bQ + aO
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4))), u(bR))
	aP = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = s
	aQ = c + 612
	*I(p.Add(a, u(aP))) = aQ
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 592, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 4))) = s
	*J(p.Add(a, v(u(c))+1124)) = D
	*I(p.Add(a, v(u(c))+596)) = aQ
	bS = 604
	bT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4)))))
	bU = bT + aO
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4))), u(bU))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1140, 4))) = s
	*B(p.Add(a, v(u(c))+1138)) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 4))) = s
	d = c + 48
	ab = 1
	w = 0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = r
	aR = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(ab)
	*I(p.Add(a, v(u(d))+1084)) = w
	*J(p.Add(a, v(u(d))+1076)) = r
	aS = c + 612
	*I(p.Add(a, v(u(d))+548)) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = w
	*I(p.Add(a, u(aR))) = aS
	bV = 556
	bW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bX = bW + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bX))
	*J(p.Add(a, u(d))) = r
	aT = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = r
	*I(p.Add(a, v(u(d))+540)) = w
	*J(p.Add(a, v(u(d))+532)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = w
	aU = c + 68
	*I(p.Add(a, v(u(d))+4)) = aU
	*I(p.Add(a, u(aT))) = aU
	bY = 12
	bZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	b0 = bZ + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(b0))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = r
	*H(p.Add(a, v(u(d))+1088)) = h(w)
	*B(p.Add(a, v(u(d))+1090)) = b(w)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	x = Fn58302(m, 1, l0, l1, c+44, c+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if x != 0 {
		goto s
	}
	N = 0
c:
	Fn57561(m, c+48)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	d1 = Fn53157(m, c+48)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto h
	}
	m.G0 = c + 1232
	return N
a:
	dY = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dZ = Fn53157(m, c+48)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto h
	}
	{
		m.ExcTag = u(dY)
		m.ExcVals[0] = v(ep)
		m.ExcPending = 1
	}
h:
	return 0
s:
	e = *I(p.Add(a, v(u(c))+44))
	aV = 0
	o = Fn59055(m, aV, 1024, aV)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if o == 0 {
		goto t
	}
	aW = o + 16
	bH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = bH
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bH
	ac = o + 24
	b3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = b3
	*I(p.Add(a, u(aW))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = o
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4)))))
	b5 = b4 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4))), u(b5))
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1192, 4))) = 494
	*I(p.Add(a, v(u(c))+1188)) = 506296
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1196, 4))) = o
	d3 = *J(p.Add(a, v(u(c))+1188))
	*J(p.Add(a, v(u(c))+32)) = d3
	ad = Fn59087(m, x, e, 0, -1, c+32, c+1196)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 34, 2))))
	aX = b7 & 4095
	if aX != 0 {
		al = aX
		goto i
	}
	ae = *I(p.Add(a, v(u(e))+20))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 49, 1))))
	if b8&128 != 0 {
		goto u
	}
	af = -3
v:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 52, 4)))
	aY = i(u(b9)>>10) & 1023
	ca = i(*B(p.Add(a, v(u(e))+32)))
	if ca&64 == 0 {
		goto w
	}
	aZ = -1
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	a0 = cb & 1023
	if a0 == 0 {
		ai = aZ
		goto d
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 64, 4)))
	ag = 24
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	O = cd
	ah = 0
x:
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+8)), 0, 2))))
	if ce&4095 != 0 {
		goto j
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if cf != cc+af*ag+aY*ag+ag {
		goto j
	}
	aj = ah
y:
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if ch&4 == 0 {
		ak = aj
		goto z
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	a3 = ci + aj*12
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 16, 4)))
	ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 2))))
	if ck&4095 != 0 {
		goto A
	}
	a5 = a4 & 32767
B:
	ak = a5
z:
	if ak != 0 {
		goto C
	}
	al = 0
i:
	y = x + al
	d4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	d5 = j(*B(p.Add(a, u(y))))
	d6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))))
	d7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 3, 1))))
	d8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 1))))
	d9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 5, 1))))
	E = d4<<32 | d5<<40 | d6<<24 | d7<<16 | d8<<8 | d9
	cm = 0
	cn = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	a6 = base.I32_wrap_i64(E) & 255 * 192
	ea = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, cn+a6+824, i(0), 8)))))
	if v(E) < v(ea) {
		goto k
	}
	co = *I(p.Add(a, k[59]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1220, 4))) = 226
	*I(p.Add(a, v(u(c))+1216)) = 500776
	eb = *J(p.Add(a, v(u(c))+1216))
	*J(p.Add(a, v(u(c))+24)) = eb
	a7 = co + a6
	l = a7 + 704
	Fn52839(m, l, c+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+1216)) = E
	a8 = a7 + 800
	z = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	if q == z {
		t = z
		goto b
	}
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(c+1216)), 0, 8)))
	F = base.I32_wrap_i64(j(v(bI) >> 8))
	a9 = base.I32_popcnt(q)
	if 1 < u(a9) {
		goto D
	}
	P = (q + -1) & F
l:
	cr = *I(p.Add(a, u(a8)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(cr+P<<2)), 0, 4)))
	if ba == 0 {
		t = z
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if bb == 0 {
		t = z
		goto b
	}
	G = bb
E:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if K == F {
		goto F
	}
	if 1 < u(a9) {
		goto G
	}
	am = K & (q + -1)
m:
	if am != P {
		t = z
		goto b
	}
H:
	bc = *I(p.Add(a, u(G)))
	if bc != 0 {
		G = bc
		goto E
	}
	t = z
b:
	if t == 0 {
		goto n
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if g == 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+1220)) = 220
	*I(p.Add(a, v(u(c))+1216)) = 500329
	ed = *J(p.Add(a, v(u(c))+1216))
	*J(p.Add(a, v(u(c))+16)) = ed
	Fn52839(m, g, c+16)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto e
	}
	cu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(64), 4)))))
	if cu != 4 {
		goto I
	}
	Fn58989(m, 1446336, 500329, 221)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	af = -2
	goto v
d:
	aj = ai
	goto y
w:
	a2 = 0
	cg = Fn54283(m, e, aY+1+af, a2, a2)
	a = m.M
	ai = cg
	goto d
j:
	a1 = ah + 1
	if a0 != a1 {
		O = O + 12
		ah = a1
		goto x
	}
	ai = aZ
	goto d
A:
	a5 = i(u(a4) >> 16)
	goto B
C:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ak<<2)), 8, 4)))
	al = cl & 268435455
	goto i
J:
	bg = 0
	cZ = *I(p.Add(a, k[56]))
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u((bg-cZ)&l0)), 42, 1))))
	if c0 < bg {
		goto K
	}
	aq = -6
L:
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+aq)), 0, 1))))
	ar = c1 & 32
	as = ad
	bh = x
M:
	at = *I(p.Add(a, v(u(c))+1196))
	Q = 0
	*I(p.Add(a, v(u(c))+1204)) = Q
	*I(p.Add(a, v(u(c))+1200)) = Q
	n = Fn59055(m, Q, 1024, Q)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if n == 0 {
		goto N
	}
	bi = n + 16
	bK = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8))) = bK
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bK
	au = n + 24
	c3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = c3
	*I(p.Add(a, u(bi))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = n
	c4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, au, i(0), 4)))))
	c5 = c4 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, au, i(0), 4))), u(c5))
N:
	*I(p.Add(a, v(u(c))+1196)) = n
	av = 0
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	c7 = Fn58762(m, x, c+48, bh, e, as, n, c+1200, av, c6<<18>>31&(c+1204), av, av)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 20, 4)))
	Fn59059(m, at)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bj == 0 {
		goto O
	}
	aw = bj
P:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	Fn59057(m, at, aw)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if bk != 0 {
		aw = bk
		goto P
	}
O:
	A = *I(p.Add(a, v(u(c))+1200))
	if A != 0 {
		goto Q
	}
	bD = as
	bM = 0
R:
	if ar == 0 {
		aa = f
		goto o
	}
	bE = bD
	bN = bM
S:
	if bN == E {
		as = bE
		bh = A
		goto M
	}
	*I(p.Add(a, v(u(c))+1220)) = 231
	*I(p.Add(a, v(u(c))+1216)) = 500329
	eo = *J(p.Add(a, v(u(c))+1216))
	*J(p.Add(a, u(c))) = eo
	Fn52839(m, f, c)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 456, 4)))
	*I(p.Add(a, v(u(f))+456)) = dN + -1
	dO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(dO))
	dP = base.AtomicLoad32_8u(m, f, i(28))
	if dP != 1 {
		goto T
	}
	dQ = 0
	base.AtomicStore32_8(m, f, i(28), dQ)
	dR = *I(p.Add(a, v(u(f))+4))
	Fn57688(m, dR)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = 0
	dU = *I(p.Add(a, k[44]))
	*I(p.Add(a, k[44])) = dU + 1
T:
	aa = 0
o:
	aK = *I(p.Add(a, v(u(c))+1196))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	Fn59059(m, aK)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if bF == 0 {
		N = aa
		goto c
	}
	aL = bF
U:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	Fn59057(m, aK, aL)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if bG != 0 {
		aL = bG
		goto U
	}
	N = aa
	goto c
k:
	cV = *I(p.Add(a, k[59]))
	bJ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, cV, i(184), 8)))))
	if v(E) < v(bJ) {
		goto V
	}
	Fn56922(m, E, x, e, ad, bJ)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
V:
	an = *I(p.Add(a, v(u(c))+1196))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4)))
	Fn59059(m, an)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ao = 0
	if be == ao {
		N = ao
		goto c
	}
	ap = be
W:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	Fn59057(m, an, ap)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if bf != 0 {
		ap = bf
		goto W
	}
	N = ao
	goto c
f:
	cN = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(cN))
	cO = base.AtomicLoad32_8u(m, l, i(28))
	if cO != 1 {
		goto X
	}
	cP = 0
	base.AtomicStore32_8(m, l, i(28), cP)
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto Y
	}
	cT = 0
	cU = *I(p.Add(a, k[44]))
	*I(p.Add(a, k[44])) = cU + 1
X:
	if f != 0 {
		goto J
	}
	goto k
n:
	f = 0
	goto f
Z:
	cL = 0
	cM = *I(p.Add(a, k[44]))
	*I(p.Add(a, k[44])) = cM + 1
	f = g
	goto f
e:
	cC = i(m.ExcTag)
	ee = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(cD))
	cE = base.AtomicLoad32_8u(m, l, i(28))
	if cE != 1 {
		goto aa
	}
	cF = 0
	base.AtomicStore32_8(m, l, i(28), cF)
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto ab
	}
	cJ = 0
	cK = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[44])) = cK + 1
aa:
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(ee)
		m.ExcPending = 1
	}
	goto a
D:
	if u(F) < u(q) {
		P = F
		goto l
	}
	cq = base.I32_rem_u_s(F, q)
	P = cq
	goto l
F:
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	if ec != bI {
		goto H
	}
	t = G
	goto b
G:
	if u(K) < u(q) {
		am = K
		goto m
	}
	cs = base.I32_rem_u_s(K, q)
	am = cs
	goto m
I:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 456, 4)))
	bd = 1
	*I(p.Add(a, v(u(g))+456)) = cw + bd
	cx = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(cx))
	cy = base.AtomicLoad32_8u(m, g, i(28))
	if cy != bd {
		f = g
		goto f
	}
	cz = 0
	base.AtomicStore32_8(m, g, i(28), cz)
	cA = *I(p.Add(a, v(u(g))+4))
	Fn57688(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto e
	}
	goto Z
ab:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aq = -5
	goto L
Q:
	*I(p.Add(a, v(u(c))+1220)) = 272
	*I(p.Add(a, v(u(c))+1216)) = 506296
	ef = *J(p.Add(a, v(u(c))+1216))
	*J(p.Add(a, v(u(c))+8)) = ef
	R = Fn59087(m, A, e, 0, -1, c+8, c+1196)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = i(*H(p.Add(a, v(u(e))+34)))
	bl = dc & 4095
	if bl != 0 {
		aE = bl
		goto p
	}
	ax = *I(p.Add(a, v(u(e))+20))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 49, 1))))
	if dd&128 != 0 {
		goto ac
	}
	ay = -3
ad:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 52, 4)))
	bm = i(u(de)>>10) & 1023
	df = i(*B(p.Add(a, v(u(e))+32)))
	if df&64 == 0 {
		goto ae
	}
	bn = -1
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	bo = dg & 1023
	if bo == 0 {
		aB = bn
		goto g
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 64, 4)))
	az = 24
	di = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	T = di
	aA = 0
af:
	dj = i(*H(p.Add(a, base.MemoryEA(m, v(u(T+8)), 0, 2))))
	if dj&4095 != 0 {
		goto q
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if dk != dh+ay*az+bm*az+az {
		goto q
	}
	aC = aA
ag:
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if dm&4 == 0 {
		aD = aC
		goto ah
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	br = dn + aC*12
	do = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 16, 4)))
	dp = i(*H(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 2))))
	if dp&4095 != 0 {
		goto ai
	}
	bt = bs & 32767
aj:
	aD = bt
ah:
	if aD != 0 {
		goto ak
	}
	aE = 0
p:
	C = A + aE
	eg = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))))
	eh = j(*B(p.Add(a, u(C))))
	ei = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 2, 1))))
	ej = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 3, 1))))
	ek = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 1))))
	el = j(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 5, 1))))
	bL = eg<<32 | eh<<40 | ei<<24 | ej<<16 | ek<<8 | el
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+aq)), 0, 1))))
	if dr&32 != 0 {
		bD = R
		bM = bL
		goto R
	}
	bu = *I(p.Add(a, v(u(c))+1196))
	aF = *I(p.Add(a, v(u(c))+1204))
	if aF != 0 {
		goto al
	}
	ds = *I(p.Add(a, v(u(l1))+32))
	if ds&8192 != 0 {
		bC = base.B2i32(ar == 0)
		goto am
	}
al:
	W = 0
	X = Fn58296(m, 2, e, A, R, W, W, W, W, c+1208, bu)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = i(*B(p.Add(a, v(u(l1))+33)))
	if du&32 == 0 {
		goto r
	}
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 2))))
	if bv == 0 {
		goto r
	}
	Y = 0
an:
	dv = *I(p.Add(a, v(u(X))+8))
	dw = i(*H(p.Add(a, v(u(X))+2)))
	aG = 20
	aH = dv + dw*aG + Y
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	dy = i(*H(p.Add(a, v(u(aF))+2)))
	aI = dx + dy*aG + Y
	em = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = em
	bw = 16
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(aI+bw)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aH+bw)), 0, 4))) = dz
	bx = 8
	en = *J(p.Add(a, base.MemoryEA(m, v(u(aI+bx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH+bx)), 0, 8))) = en
	by = Y + aG
	if bv*20 != by {
		Y = by
		goto an
	}
r:
	dA = *I(p.Add(a, v(u(c))+1208))
	Z = Fn58294(m, X, dA, l1, bu, 0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 2, 2))))
	if bz == 0 {
		goto ao
	}
	aJ = 0
ap:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	L = dC + aJ*20
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	*I(p.Add(a, v(u(L))+12)) = dD & 16384
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 19, 1))))
	*I(p.Add(a, v(u(L))+16)) = dE<<24 | 4
	Fn52803(m, 0, c+1228, c+1212)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bA = L + 12
	dG = *I(p.Add(a, v(u(c))+1212))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4, 4)))
	*I(p.Add(a, v(u(bA))+4)) = (dG*5+dH)<<24&520093696 | dI&-520093697
	bB = aJ + 1
	if bB != bz {
		aJ = bB
		goto ap
	}
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4))) = 0
	dJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 2))))
	dK = Fn57923(m, Z, l0, l1, l2, dJ, c+1228)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bC = base.B2i32(dK == 0)
am:
	if base.B2i32(ar != 0) == bC {
		aa = f
		goto o
	}
	bE = R
	bN = bL
	goto S
ac:
	ay = -2
	goto ad
g:
	aC = aB
	goto ag
ae:
	bq = 0
	dl = Fn54283(m, e, bm+1+ay, bq, bq)
	a = m.M
	aB = dl
	goto g
q:
	bp = aA + 1
	if bo != bp {
		T = T + 12
		aA = bp
		goto af
	}
	aB = bn
	goto g
ai:
	bt = i(u(bs) >> 16)
	goto aj
ak:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(R+aD<<2)), 8, 4)))
	aE = dq & 268435455
	goto p
}
func Fn61639(m *base.Module, l0 int32, l1 int32) int32 {
	var bj u
	a := m.M
	var am, c, bk, bl, bm, bn, bo, bp, bq, br, bs, H, K, bt, bu, bv i
	var bw, bx, L, by, bz, bA, l, bB, N, an, ao, bC, O, ap, bD, s i
	var aq, P, ar, as, bE, Q, at, bF, t, au, R, av, bG, S, aw, bH i
	var w, ax, T, ay, bI, V, az, bJ, f, aA, x, aB, bK, bL, bM, W i
	var y, aC, bN, n, aD, aE, bO, bP, X, bQ, aF, Y, aG, bR, z, aH i
	var bS, A, aI, Z, aJ, bT, aK, aa, bU, o, bV, aL, aM, aN, bW, aO i
	var aP, bX, C, aQ, bY, D, aR, bZ, aS, aT, b0, aU, aV, b1, aW, aX i
	var aY, b2, aZ, a0, b3, a1, a2, a3, b4, a4, a5, b5, a6, ab, e, b6 i
	var d, E, b7, b8, ac, b9, ca, cb, cc, cd, ce, cf, cg, ch, a7, a8 i
	var ci, cj, ck, cl, cm, cn, co, a9, cp, cq, cr, cs, ct, cu, ba, bb i
	var bc, ad, ae, af, cv, cw, cx, q, cy, cz, bd, be, bf, ag, ah, ai i
	var cA, cB, cC, r, cD, cE, bg, aj, h i
	var ak, al, bh, g, bi, F, G j
	_, _ = bA, cj
	am = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(72), 4)))))
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18695432, 4)))
	bl = *I(p.Add(a, k[60]))
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, 0, 18701452, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	br = *I(p.Add(a, k[61]))
	bs = *I(p.Add(a, k[62]))
	H = *I(p.Add(a, k[63]))
	K = *I(p.Add(a, k[64]))
	bt = *I(p.Add(a, k[65]))
	bu = *I(p.Add(a, k[66]))
	bv = *I(p.Add(a, k[67]))
	bw = *I(p.Add(a, k[68]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(am))
	bx = 1
	base.AtomicStore32_8(m, l1, am, bx)
	L = l1 + 80
	base.MemoryFill(m, L, i(0), i(64))
	if c == 0 {
		goto e
	}
	by = Fn61769(m, 18652800, c, 3904, 32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4))), u(by))
	l = 1
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	if bB == 0 {
		h = l
		goto c
	}
	N = bm * c
	if N == 0 {
		goto g
	}
	an = 32
	ao = Fn61769(m, 18653056, N, an, an)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = ao
	if ao == 0 {
		h = l
		goto c
	}
	O = 24
	ap = N
h:
	bD = *I(p.Add(a, u(L)))
	s = bD + O
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-24)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(s+-16)), 0, 8))) = ak
	aq = ap + -1
	if aq != 0 {
		O = O + 32
		ap = aq
		goto h
	}
g:
	P = bn * c
	if P == 0 {
		goto i
	}
	ar = 32
	as = Fn61769(m, 18653312, P, ar, ar)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4))) = as
	if as == 0 {
		h = l
		goto c
	}
	Q = 24
	at = P
j:
	bF = *I(p.Add(a, v(u(l1))+84))
	t = bF + Q
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-24)), 0, 8))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(t+-16)), 0, 8))) = al
	au = at + -1
	if au != 0 {
		Q = Q + 32
		at = au
		goto j
	}
i:
	R = bo * c
	if R == 0 {
		goto k
	}
	av = Fn61769(m, 18653568, R, 216, 32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = av
	if av == 0 {
		h = l
		goto c
	}
	S = 24
	aw = R
l:
	bH = *I(p.Add(a, v(u(l1))+88))
	w = bH + S
	bh = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w+-24)), 0, 8))) = bh
	*J(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(w+-16)), 0, 8))) = bh
	base.MemoryFill(m, w, i(0), i(192))
	ax = aw + -1
	if ax != 0 {
		S = S + 216
		aw = ax
		goto l
	}
k:
	T = bp * c
	if T == 0 {
		goto e
	}
	ay = Fn61769(m, 18653824, T, 88, 32)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4))) = ay
	if ay == 0 {
		h = l
		goto c
	}
	V = 56
	az = T
m:
	bJ = *I(p.Add(a, v(u(l1))+92))
	f = bJ + V
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+-56)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+-32)), 0, 8))) = g
	bi = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(f+-40)), 0, 8))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(f+-8)), 0, 8))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+-48)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+-24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f+-16)), 0, 8))) = g
	aA = az + -1
	if aA != 0 {
		V = V + 88
		az = aA
		goto m
	}
e:
	if bv != 0 {
		goto n
	}
	x = 0
o:
	if x == 0 {
		goto p
	}
	aB = Fn61769(m, 18654080, x, 8, 32)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = aB
	if aB == 0 {
		goto b
	}
	bL = 0
	bM = *I(p.Add(a, k[67]))
	W = bL
	y = bM
q:
	aC = 0
	if y == aC {
		A = aC
		goto d
	}
	bN = *I(p.Add(a, v(u(l1))+96))
	n = bN + W<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = y
	aD = 32
	aE = Fn61769(m, 18654080, y, aD, aD)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = aE
	bP = 0
	X = *I(p.Add(a, k[67]))
	if aE == bP {
		A = X
		goto d
	}
	bQ = *I(p.Add(a, u(n)))
	if bQ == 0 {
		A = X
		goto d
	}
	aF = 0
	Y = aF
	aG = aF
r:
	bR = *I(p.Add(a, v(u(n))+4))
	z = bR + Y
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(z+24)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(z+16)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 8))) = F
	aH = aG + 1
	bS = *I(p.Add(a, u(n)))
	if u(aH) < u(bS) {
		Y = Y + 32
		aG = aH
		goto r
	}
	A = X
d:
	aI = W + 1
	if aI != x {
		W = aI
		y = A
		goto q
	}
p:
	Z = bq * c
	if Z == 0 {
		goto s
	}
	aJ = Fn61769(m, 18654336, Z, 36, 32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4))) = aJ
	if aJ == 0 {
		goto b
	}
	aK = Z
	aa = 4
t:
	bU = *I(p.Add(a, v(u(l1))+100))
	o = bU + aa
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = G
	bV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 1))) = b(bV)
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 8))) = G
	aL = aK + -1
	if aL != 0 {
		aK = aL
		aa = aa + 36
		goto t
	}
s:
	aM = br * c
	if aM == 0 {
		goto u
	}
	aN = Fn61769(m, 18654592, aM, 136, 32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4))) = aN
	if aN == 0 {
		goto b
	}
u:
	aO = bs * c
	if aO == 0 {
		goto v
	}
	aP = Fn61769(m, 18654848, aO, 96, 32)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4))) = aP
	if aP == 0 {
		goto b
	}
v:
	C = H * c
	if C == 0 {
		goto w
	}
	aQ = Fn61769(m, 18655104, C, 1456, 32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4))) = aQ
	if aQ == 0 {
		goto b
	}
w:
	D = K * c
	if D == 0 {
		goto x
	}
	aR = Fn61769(m, 18655872, D, 1456, 32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4))) = aR
	if aR == 0 {
		goto b
	}
x:
	aS = bt * c
	if aS == 0 {
		goto y
	}
	aT = Fn61769(m, 18656640, aS, 400, 32)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4))) = aT
	if aT == 0 {
		goto b
	}
y:
	aU = bu * c
	if aU == 0 {
		goto z
	}
	aV = Fn61767(m, 18656896, aU, 32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4))) = aV
	if aV == 0 {
		goto b
	}
z:
	aW = bk * c
	aX = aW * K
	if aX == 0 {
		goto A
	}
	aY = Fn61767(m, 18656384, aX, 32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4))) = aY
	if aY == 0 {
		goto b
	}
A:
	aZ = aW * H
	if aZ == 0 {
		goto B
	}
	a0 = Fn61767(m, 18655616, aZ, 32)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4))) = a0
	if a0 == 0 {
		goto b
	}
B:
	a1 = bl * c
	a2 = a1 * K
	if a2 == 0 {
		goto C
	}
	a3 = Fn61767(m, 18656128, a2, 32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4))) = a3
	if a3 == 0 {
		goto b
	}
C:
	a4 = a1 * H
	if a4 == 0 {
		goto D
	}
	a5 = Fn61767(m, 18655360, a4, 32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4))) = a5
	if a5 == 0 {
		goto b
	}
D:
	if c == 0 {
		goto f
	}
	a6 = 0
	ab = a6
	e = a6
E:
	bj++
	if bj&2047 == 0 {
		base.SpinRelax()
	}
	b6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(68), 4)))))
	d = b6 + ab
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 4))) = E
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	b8 = *I(p.Add(a, k[69]))
	ac = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = b7 + b8*e<<(uint(ac)%32)
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	ca = *I(p.Add(a, k[70]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = b9 + ca*e<<(uint(ac)%32)
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	cc = *I(p.Add(a, k[71]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = cb + cc*e*216
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	ce = *I(p.Add(a, k[72]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = cd + ce*e*88
	cf = *I(p.Add(a, k[68]))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 1))) = b(E)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	ch = *I(p.Add(a, k[73]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+3840)), 0, 4))) = cg + ch*e*36
	a7 = *I(p.Add(a, v(u(l1))+96))
	if a7 != 0 {
		goto F
	}
	a8 = E
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = a8
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	cj = 0
	ck = *I(p.Add(a, k[61]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+1368)), 0, 4))) = ci + ck*e*136
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	cm = *I(p.Add(a, k[62]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+1380)), 0, 4))) = cl + cm*e*96
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	co = *I(p.Add(a, k[63]))
	a9 = 1456
	*I(p.Add(a, base.MemoryEA(m, v(u(d+1392)), 0, 4))) = cn + co*e*a9
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	cq = *I(p.Add(a, k[64]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+3348)), 0, 4))) = cp + cq*e*a9
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	cs = *I(p.Add(a, k[65]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+1404)), 0, 4))) = cr + cs*e*400
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	cu = *I(p.Add(a, k[66]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+3828)), 0, 4))) = ct + cu*e
	ba = e + 1
	if c != ba {
		ab = ab + 3904
		e = ba
		goto E
	}
	if D == 0 {
		goto H
	}
	bb = 0
	bc = *I(p.Add(a, k[60]))
	ad = bb
	ae = 932
	af = bb
I:
	cv = 0
	cw = *I(p.Add(a, k[74]))
	cx = *I(p.Add(a, v(u(l1))+116))
	q = cx + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bc
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+-56)), 0, 4))) = cy + cw*af
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4))) = cz + ad
	*B(p.Add(a, base.MemoryEA(m, v(u(q+-48)), 0, 1))) = b(cv)
	base.MemoryFill(m, q+-44, i(0), i(40))
	bd = af + 1
	if D != bd {
		ad = ad + bc
		ae = ae + 1456
		af = bd
		goto I
	}
H:
	if C == 0 {
		goto f
	}
	be = 0
	bf = *I(p.Add(a, k[60]))
	ag = be
	ah = 932
	ai = be
J:
	cA = 0
	cB = *I(p.Add(a, k[74]))
	cC = *I(p.Add(a, v(u(l1))+112))
	r = cC + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = bf
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+-56)), 0, 4))) = cD + cB*ai
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+-4)), 0, 4))) = cE + ag
	*B(p.Add(a, base.MemoryEA(m, v(u(r+-48)), 0, 1))) = b(cA)
	base.MemoryFill(m, r+-44, i(0), i(40))
	bg = ai + 1
	if C != bg {
		ag = ag + bf
		ah = ah + 1456
		ai = bg
		goto J
	}
f:
	aj = 0
	base.AtomicStore32_8(m, l1, aj, aj)
	h = aj
c:
	return h
b:
	return 1
a:
	return 0
n:
	x = bw * c
	goto o
F:
	a8 = a7 + cf*e<<3
	goto G
}
func Fn65788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, a7, cZ, c, ab, a8, a9, f, d, ba, g, ac, bb, ad, bc, bd i
	var c0, c1, be, ae, af, c2, c3, bf, bg, ag, ah, G, bh, bi, bj, bk i
	var c4, bl, bm, ai, bn, c5, bo, bp, q, bq, br, aj, r, t, bs, ak i
	var c6, al, z, bt, c7, bu, bv, s, bw, am, bx, an, ao, ap, A, aq i
	var by, c8, bz, C, K, c9, bA, bB, bC, ar, D, bD, as, w, bE, bF i
	var bG, bH, o, bI, da, e, E, bJ, bK, bL, at, bM, bN, bO, bP, L i
	var N, bQ, au, O, av, aw, db, ax, ay, az, aA, dc, bR, bS, P, bT i
	var bU, dd, de, df, bV, Q, dg, dh, di, bW, bX, bY, R, bZ, dj, dk i
	var b0, dl, b1, F, b2, b3, aB, b4, b5, b6, b7, b8, b9, ca, cb, cc i
	var cd, S, aC, ce, dm, aD, cf, aE, cg, aF, aG, aH, ch, aI, aJ, ci i
	var cj, dn, x, aK, aL, T, ck, do, dp, cl, cm, U, aM, aN, dq, cn i
	var co, aO, cp, dr, aP, aQ, aR, cq, cr, cs, V, ct, cu, ds, dt, aS i
	var cv, du, cw, cx, aT, dv, cy, aU, aV, aW, W, X, cz, cA, aX, aY i
	var cB, aZ, cC, dw, dx, dy, dz, dA, cD, cE, l, a0, cF, a1, dB, a2 i
	var cG, dC, dD, cH, cI, cJ, a3, a4, a5, cK, cL, dE, cM, cN, cO, Y i
	var cP, cQ, dF, dG, cR, cS, Z, cT, a6, cU, cV, cW, dH, cX, dI, aa i
	var cY i
	var dJ, dK, dL, dM, dN, y j
	n = l2
	a7 = 0
	cZ = m.G0
	c = cZ - 96
	m.G0 = c
	ab = (a7 - l4) & 3
	a8 = l5 - ab
	if u(l5) < u(a8) {
		goto f
	}
	a9 = a8
g:
	if 4864 <= u(a9) {
		goto h
	}
	aa = -66
a:
	m.G0 = c + 96
	return aa
h:
	if u(n) <= 255 {
		goto i
	}
	aa = -46
	goto a
f:
	a9 = a7
	goto g
i:
	f = l4 + ab
	if u(l5) < u(ab) {
		goto j
	}
	d = f
k:
	base.MemoryFill(m, f, i(0), i(4096))
	ba = d + 4096
	base.MemoryFill(m, ba, i(0), i(768))
	g = d + 8
	ac = l1
	bb = n + 1
l:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if u(ad) < 165 {
		goto m
	}
	bc = 189 - base.I32_clz(ad)
n:
	bd = ba + bc<<2
	c0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 2))))
	c1 = c0 + 1
	*H(p.Add(a, u(bd))) = h(c1)
	be = bb + -1
	if be != 0 {
		ac = ac + 4
		bb = be
		goto l
	}
	ae = 0
o:
	af = d + ae
	cY = af + i(k[75])
	c2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 2))))
	c3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+i(k[76]))), 0, 2))))
	bf = c2 + c3
	*H(p.Add(a, base.MemoryEA(m, v(u(af+i(k[77]))), 0, 2))) = h(bf)
	*H(p.Add(a, u(cY))) = h(bf)
	bg = ae + -4
	if bg != -764 {
		ae = bg
		goto o
	}
	ag = l1
	ah = 0
p:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if u(G) < 165 {
		goto q
	}
	bh = 189 - base.I32_clz(G)
r:
	bi = d + 4102 + bh<<2
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 2))))
	bk = 1
	c4 = bj + bk
	*H(p.Add(a, u(bi))) = h(c4)
	bl = g + bj<<3
	*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 6, 1))) = b(ah)
	*I(p.Add(a, u(bl))) = G
	bm = ah + bk
	if n+1 != bm {
		ag = ag + 4
		ah = bm
		goto p
	}
	ai = 0
s:
	bn = d + ai
	c5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bn+i(k[78]))), 0, 2))))
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(bn+i(k[79]))), 0, 2))))
	bp = c5 - bo
	if bp < 2 {
		goto b
	}
	q = g + bo<<3
	bq = 0
	br = bp + -1
	aj = br - bq
	if aj < 8 {
		goto t
	}
	r = bq
	t = br
u:
	bs = 3
	ak = q + t<<(uint(bs)%32)
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = r + -1
	z = q + r<<(uint(bs)%32)
	bt = t
v:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if u(c7) <= u(c6) {
		s = al
		goto w
	}
	bu = al + 1
	bv = q + bu<<3
	dJ = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8)))
	dK = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(bv))) = dK
	*J(p.Add(a, u(z))) = dJ
	s = bu
w:
	bw = bt + -1
	if r != bw {
		al = s
		z = z + 8
		bt = bw
		goto v
	}
	am = s + 1
	bx = q + am<<3
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8)))
	dM = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(bx))) = dM
	*J(p.Add(a, u(ak))) = dL
	if t-am <= am-r {
		goto x
	}
	Fn65789(m, q, r, s)
	a = m.M
	an = s + 2
	ao = t
y:
	if an < ao {
		r = an
		t = ao
		goto u
	}
b:
	bC = ai + 4
	if bC != 104 {
		ai = bC
		goto s
	}
	ar = n << 3
	D = n + 256
	bD = f + 23
	as = d
z:
	w = D + -1
	bE = -8
	bF = bD + bE
	bG = as + bE
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(as+ar+8)), 0, 4)))
	if bH == 0 {
		D = w
		bD = bF
		as = bG
		goto z
	}
	o = bG + ar
	bI = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(o+20)), 0, 2))) = h(bI)
	*H(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 2))) = h(bI)
	da = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 2056, 4))) = da + bH
	if l3 != 0 {
		goto A
	}
	e = 11
B:
	E = D + -256
	if E < 2 {
		goto C
	}
	bJ = 257
	if bJ < w {
		goto D
	}
	bK = bJ
E:
	bL = bK + -256
	at = d + 2064
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 1073741824
	bM = bL + -1
	if bM != 0 {
		bL = bM
		at = at + 8
		goto F
	}
	*I(p.Add(a, u(f))) = -2147483648
	bN = 257
	if bN < w {
		goto G
	}
	bO = bN
H:
	bP = 256
	L = bP
	N = D + -258
	bQ = bP
	au = d + 2064
I:
	O = 3
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g+N<<(uint(O)%32))), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g+L<<(uint(O)%32))), 0, 4)))
	db = base.B2i32(u(aw) <= u(av))
	ax = L + db
	ay = N - base.B2i32(u(av) < u(aw))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(g+ay<<(uint(O)%32))), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g+ax<<(uint(O)%32))), 0, 4)))
	dc = base.B2i32(u(aA) <= u(az))
	if u(aA) <= u(az) {
		goto J
	}
	bR = ay
K:
	bS = g + bR<<3
	P = bQ + 1
	*H(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 2))) = h(P)
	if u(aw) <= u(av) {
		goto L
	}
	bT = N
M:
	bU = g + bT<<3
	*H(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 2))) = h(P)
	dd = *I(p.Add(a, u(bS)))
	de = *I(p.Add(a, u(bU)))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = dd + de
	if bO != P {
		L = ax + dc
		N = ay - base.B2i32(u(az) < u(aA))
		bQ = P
		au = au + 8
		goto I
	}
	df = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+2063)), 0, 1))) = b(df)
	bV = w
	Q = o + 2055
N:
	dg = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+-3)), 0, 2))))
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+15+dg<<3)), 0, 1))))
	di = dh + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(di)
	bW = bV + -1
	if 256 < u(bW) {
		bV = bW
		Q = Q + -8
		goto N
	}
O:
	bY = 15
	R = d + bY
	bZ = -1
P:
	dj = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+-3)), 0, 2))))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+bY+dj<<3)), 0, 1))))
	b0 = 1
	dl = dk + b0
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(dl)
	b1 = bZ + b0
	if E != b1 {
		R = R + 8
		bZ = b1
		goto P
	}
Q:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+23)), 0, 1))))
	if u(e) < u(F) {
		goto R
	}
	l = F
c:
	if u(l) <= 12 {
		goto S
	}
	aa = -1
	goto a
j:
	d = 0
	goto k
m:
	bc = ad
	goto n
q:
	bh = G
	goto r
t:
	if aj < 1 {
		goto b
	}
	ap = q + 0
	A = 1
	aq = ap
T:
	by = ap + A<<3
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	bz = *I(p.Add(a, u(by)))
	C = aq
	K = A
U:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(bz) <= u(c9) {
		bA = K
		goto V
	}
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 8))) = dN
	if 1 < K+0 {
		C = C + -8
		K = K + -1
		goto U
	}
	bA = 0
V:
	bB = ap + bA<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4))) = c8
	*I(p.Add(a, u(bB))) = bz
	if A != aj {
		A = A + 1
		aq = aq + 8
		goto T
	}
	goto b
x:
	Fn65789(m, q, s+2, t)
	a = m.M
	an = r
	ao = s
	goto y
A:
	e = l3
	goto B
C:
	*I(p.Add(a, u(f))) = -2147483648
	bX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+2063)), 0, 1))) = b(bX)
	if E < bX {
		goto Q
	}
	goto O
D:
	bK = w
	goto E
G:
	bO = w
	goto H
J:
	bR = ax
	goto K
L:
	bT = L
	goto M
R:
	b2 = F - e
	b3 = bF + ar
	aB = o + 23
	b4 = D + -254
	b5 = 0
	b6 = F
W:
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(e)
	b7 = -1
	b8 = i(j(i(j(b5)+j(i(1)<<(uint(b2)%32)))) + j(b7<<(uint(F-b6)%32)))
	b9 = -8
	ca = b3 + b9
	cb = b4 + b7
	cc = aB + b9
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 1))))
	if u(e) < u(cd) {
		b3 = ca
		aB = cc
		b4 = cb
		b5 = b8
		b6 = cd
		goto W
	}
	S = ca
	aC = cb
X:
	ce = aC + -1
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if e == dm {
		S = S + -8
		aC = ce
		goto X
	}
	base.MemoryFill(m, c, i(240), i(56))
	aD = b8 >> (uint(b2) % 32)
	cf = aC + -2
	if cf < 0 {
		goto Y
	}
	aE = S + 0
	cg = ce
	aF = e
Z:
	aG = cg + -1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if u(aF) <= u(aH) {
		ch = aF
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+(e-aH)<<2)), 0, 4))) = aG
	ch = aH
aa:
	if 0 < aG {
		aE = aE + -8
		cg = aG
		aF = ch
		goto Z
	}
Y:
	if aD < 1 {
		aT = aD
		goto ab
	}
	aI = aD
ac:
	aJ = base.I32_clz(aI)
	if aJ == 31 {
		U = 1
		goto d
	}
	ci = 2
	cj = 32 - aJ
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(c+cj<<(uint(ci)%32))), 0, 4)))
	x = cj
	aK = c + 124 - aJ<<(uint(ci)%32)
	aL = dn
ad:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if aL == -252645136 {
		goto ae
	}
	if T == -252645136 {
		goto e
	}
	ck = 3
	do = *I(p.Add(a, base.MemoryEA(m, v(u(g+aL<<(uint(ck)%32))), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(g+T<<(uint(ck)%32))), 0, 4)))
	if u(do) <= u(dp<<1) {
		goto e
	}
ae:
	cl = 1
	cm = x + -1
	if u(cl) < u(cm) {
		x = cm
		aK = aK + -4
		aL = T
		goto ad
	}
	U = cl
d:
	aM = U
	aN = c + U<<2
af:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if dq == -252645136 {
		goto ag
	}
	aO = aM
ah:
	cp = aO + -1
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(c+cp<<2)), 0, 4)))
	aP = aO
	aQ = dr
	aR = cp
ai:
	cq = -252645136
	cr = 2
	cs = c + aP<<(uint(cr)%32)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 4)))
	if aQ == cq {
		goto aj
	}
	ct = aQ
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aR<<(uint(cr)%32))), 0, 4))) = ct
	cu = d + 15 + V<<3
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 1))))
	dt = ds + 1
	*B(p.Add(a, u(cu))) = b(dt)
	aS = i(j(i(-1)<<(uint(aR)%32)) + j(aI))
	if V == 0 {
		cx = cq
		goto al
	}
	cv = V + -1
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+15+cv<<3)), 0, 1))))
	if e-aP == du {
		goto am
	}
	cw = -252645136
an:
	cx = cw
al:
	*I(p.Add(a, u(cs))) = cx
	if 0 < aS {
		aI = aS
		goto ac
	}
	aT = aS
ab:
	if -1 < aT {
		l = e
		goto c
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cy = aT
	aU = dv
	aV = cf
ao:
	aW = aU + 252645136
	W = cy
	X = d + 23 + aU<<3
ap:
	if aW != 0 {
		goto aq
	}
	cz = aV << 3
	cA = d + 31 + cz
	aX = f + 15 + cz
	aY = aV + 1
ar:
	cB = -8
	aZ = cA + cB
	cC = aY + -1
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	if e == dw {
		cA = aZ
		aX = aX + cB
		aY = cC
		goto ar
	}
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	dy = dx + -1
	*B(p.Add(a, u(aZ))) = b(dy)
	if -2 < W {
		l = e
		goto c
	}
	cy = W + 1
	aU = aY + 0
	aV = cC
	goto ao
as:
	aP = x
	aQ = T
	aR = x + -1
	goto ai
e:
	if 12 < u(x) {
		goto as
	}
	U = x
	goto d
at:
	aO = cn
	goto ah
ag:
	cn = 13
	co = aM + 1
	if co != cn {
		aM = co
		aN = aN + 4
		goto af
	}
	goto at
aj:
	ct = V
	goto ak
am:
	cw = cv
	goto an
au:
	l = e
	goto c
aq:
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	dA = dz + -1
	*B(p.Add(a, u(X))) = b(dA)
	cD = 1
	cE = W + cD
	if cE != 0 {
		aW = aW + cD
		W = cE
		X = X + 8
		goto ap
	}
	goto au
S:
	a0 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 2))) = h(a0)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	*J(p.Add(a, u(c))) = y
	*H(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 2))) = h(a0)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = y
	*J(p.Add(a, v(u(c))+64)) = y
	if E < a0 {
		goto av
	}
	cF = -1
	a1 = f + 15
aw:
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	a2 = 1
	cG = c + dB<<(uint(a2)%32)
	dC = i(*H(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 2))))
	dD = dC + a2
	*H(p.Add(a, u(cG))) = h(dD)
	cH = cF + a2
	if E != cH {
		cF = cH
		a1 = a1 + 8
		goto aw
	}
av:
	if l == 0 {
		goto ax
	}
	cI = 1
	cJ = l << (uint(cI) % 32)
	a3 = c + cJ
	a4 = 0
	a5 = c + 64 + cJ
	cK = l + cI
ay:
	*H(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 2))) = h(a4)
	cL = -2
	dE = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 2))))
	cM = 1
	cN = cK + -1
	if u(cM) < u(cN) {
		a3 = a3 + cL
		a4 = i(u((dE+a4)&65534) >> (uint(cM) % 32))
		a5 = a5 + cL
		cK = cN
		goto ay
	}
ax:
	cO = l0 + 4
	Y = d + 15
	cP = n + 1
az:
	cQ = -1
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+cQ)), 0, 1))))
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(cO+dF<<2)), 0, 4))) = dG
	cR = cP + cQ
	if cR != 0 {
		Y = Y + 8
		cP = cR
		goto az
	}
	cS = n + 1
	Z = cO
aA:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a6 = cT & 255
	cU = 1
	cV = c + 64 + a6<<(uint(cU)%32)
	cW = i(*H(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 2))))
	dH = cW + cU
	*H(p.Add(a, u(cV))) = h(dH)
	if a6 == 0 {
		goto aB
	}
	*I(p.Add(a, u(Z))) = i(j(cW<<(uint(32-a6)%32)) | j(cT))
aB:
	cX = cS + -1
	if cX != 0 {
		cS = cX
		Z = Z + 4
		goto aA
	}
	dI = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))) = h(dI)
	*B(p.Add(a, v(u(l0))+1)) = b(n)
	*B(p.Add(a, u(l0))) = b(l)
	aa = l
	goto a
}
