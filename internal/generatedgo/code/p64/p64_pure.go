package p64

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p63"
	"sync/atomic"
	p "unsafe"
)

func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, dL, c, dM, W, dN, dO, dP, aX, dQ, aY, dR, dS, dT, dU, dV i
	var aZ, dW, bF, dX, bG, dY, a0, dZ, d0, a1, d1, ay, az, a2, aA, aB i
	var g, bH, D, E, J, r, K, s, d2, d3, d4, d5, a3, d6, d7, x i
	var d8, e, d, bI, d9, ea, eb, aC, a4, a5, bJ, bK, bL, bM, bN, bO i
	var aD, ec, a6, bP, bQ, bR, X, ah, ed, ee, bS, ef, eg, bT, a7, bU i
	var eh, aE, bV, bW, ei, ej, ek, el, em, aF, bX, f, a8, aG, bY, bZ i
	var b0, en, b1, eo, ai, a9, ep, b2, F, aH, aj, N, ak, O, b3, aI i
	var eq, er, b4, b5, G, ba, al, es, b6, bb, b7, et, b8, b9, ca, eu i
	var cb, P, ev, cc, ew, L, cd, ex, ey, bc, bd, ez, eA, am, ce, eB i
	var eC, be, t, cf, cg, bf, ch, ci, eD, cj, eE, Y, ck, eF, eG, cl i
	var eH, eI, bg, eJ, bh, eK, eL, cm, cn, co, eM, cp, eN, eO, eP, bi i
	var eQ, l, cq, cr, bj, cs, ct, eR, cu, eS, eT, eU, eV, cv, y, cw i
	var cx, bk, cy, cz, eW, cA, eX, eY, an, Z, bl, j, cB, eZ, e0, cC i
	var cD, bm, aa, bn, ao, cE, cF, cG, cH, aJ, aK, cI, cJ, e1, cK, cL i
	var ap, cM, cN, bo, ab, bp, aq, cO, cP, cQ, cR, aL, aM, cS, cT, e2 i
	var e3, cU, e4, e5, aN, e6, aO, cV, e7, e8, aP, cW, bq, cX, cY, e9 i
	var ar, cZ, fa, fb, fc, fd, ac, aQ, c0, fe, ff, z, c1, br, c2, c3 i
	var fg, as, c4, fh, fi, c5, c6, fj, ad, fk, fl, fm, bs, fn, fo, c7 i
	var bt, c8, c9, fp, at, da, fq, fr, ae, db, fs, ft, fu, aR, fv, fw i
	var fx, aS, fy, fz, bu, fA, fB, fC, dc, fD, aT, fE, fF, fG, A, C i
	var fH, fI, dd, au, de, df, dg, fJ, fK, fL, fM, fN, av, dh, fO, di i
	var fP, aw, dj, fQ, dk, fR, fS, w, fT, fU, fV, fW, dl, fX, fY, fZ i
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, dm, ga, dn, gb, gc, Q i
	var R, gd, do, ge, gf, gg, bv, gh, gi, gj, aU, gk, gl, dp, dq, gm i
	var gn, dr, gp, gq, gr, gs, gt, gu, gv, ds, af, dt, gw, gx, du, bw i
	var dv, dw, gy, ax, dx, gz, gA, ag, gB, dy, gC, dz, gD, gE, gF, gG i
	var dA, gH, dB, gI, gJ, gK, dC, gL, bx, by, gM, gN, gO, gP, dD, gQ i
	var T, U, V, dE, dF, aV, bz, o, q, n, h, k, gR, gS, gT, dG i
	var gU, dH, bA, dI, gV, bB, gW, gX, gY, gZ, bC, dJ, g0, g1, g2, g3 i
	var g4, g5, g6, dK, g7, bD, g8, g9, ha, hb, hc, bE i
	_, _, _, _, _, _, _ = es, fK, fP, fR, gi, gq, g4
	aW = 0
	dL = m.G0
	c = dL - 224
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = aW
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(c))+72)) = aW
	W = Fn1489(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if W != 0 {
		goto ao
	}
	Fn2571(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn2573(m, 528731, 233, 255115)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aX = 0
	Fn2574(m, 14, 524295, aX, aX)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aV = aX
h:
	bz = 0
	o = l1
	q = aV
	n = bz
	h = bz
	k = bz
b:
	Fn1490(m, W)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = *I(p.Add(a, v(u(c))+76))
	Fn3734(m, gS, 528731, 571)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dG = o
ap:
	if h != 0 {
		goto aq
	}
	dH = -1
ar:
	if dH < 1 {
		goto as
	}
	bA = 0
	if h == bA {
		bB = bA
		goto w
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if dI == 0 {
		bB = bA
		goto w
	}
	gV = Fn4787(m, h, dI+-1)
	a = m.M
	bB = gV
w:
	Fn1266(m, dG)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dG = bB
	goto ap
i:
	m.G0 = c + 224
	return bE
ao:
	aY = Fn3747(m, 84561, 528731, 237)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+76)) = aY
	if aY == 0 {
		aV = aW
		goto h
	}
	dS = Fn1499(m, l0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		goto at
	}
	Fn2571(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn2573(m, 528731, 242, 255115)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	aZ = 0
	Fn2574(m, 14, 524302, aZ, aZ)
	a = m.M
	dW = m.ExcPending
	if dW == 0 {
		aV = aZ
		goto h
	}
a:
	return 0
at:
	bF = Fn1510(m, l0, aY)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if bF == 0 {
		goto au
	}
	bG = l0 + 16
	dY = m.G4
	a0 = 0
	ay = l1
	az = a0
	a2 = bF
	aA = 1
	aB = a0
	g = a0
j:
	bH = 0
	D = ay
	E = az
	J = aA
	r = aB
	K = bH
	s = bH
c:
	d2 = Fn1491(m, W, s+512)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		goto av
	}
	Fn2571(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn2573(m, 528731, 256, 255115)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	a3 = 0
	Fn2574(m, 14, 524295, a3, a3)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	o = D
	q = E
	n = r
	h = g
	k = a3
	goto b
au:
	Fn2571(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn2573(m, 528731, 248, 255115)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	a1 = 0
	Fn2574(m, 14, 103, a1, a1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aV = a1
	goto h
av:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	x = d7 + s
	d8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(d8)
	e = D
	d = E
	bI = J
aw:
	if e == 0 {
		goto ax
	}
	d9 = Fn1279(m, e, x, 511)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 < 0 {
		T = d
		U = r
		V = g
		goto d
	}
ax:
	eb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 511, 1))) = b(eb)
	aC = Fn9478(m, x)
	a = m.M
	if bI&base.B2i32(2 < aC) != 1 {
		a6 = aC
		goto x
	}
	a4 = x
	a5 = 9392144
	bJ = 3
ay:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	if bK != bL {
		goto az
	}
	bM = 1
	bN = bJ + -1
	if bN != 0 {
		a4 = a4 + bM
		a5 = a5 + bM
		bJ = bN
		goto ay
	}
	bO = 0
aA:
	if bO == 0 {
		goto aB
	}
	bR = 1
	X = aC
aC:
	ah = X
aD:
	if 1 <= ah {
		goto aE
	}
	aF = X >> 31 & X
aF:
	if bR^1|base.B2i32(aF != X) != 0 {
		goto aG
	}
	dE = r
	dF = X + s
aH:
	D = e
	E = d
	J = 0
	r = dE
	K = 1
	s = dF
	goto c
d:
	o = e
	q = T
	n = U
	h = V
	k = 0
	goto b
aI:
	Fn1490(m, W)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *I(p.Add(a, v(u(c))+76))
	Fn3734(m, ek, 528731, 561)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	Fn4778(m, g)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bE = 1
	goto i
aJ:
	ee = *I(p.Add(a, v(u(c))+72))
	if ee == 0 {
		bT = d
		goto aK
	}
	bS = Fn1517(m, d, c+72)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if bS != 0 {
		bV = d
		bW = bS
		goto aL
	}
	Fn3734(m, d, 528731, 293)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bT = 0
aK:
	a7 = 0
	if g == a7 {
		aE = a7
		goto y
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if bU == 0 {
		aE = a7
		goto y
	}
	eh = Fn4787(m, g, bU+-1)
	a = m.M
	aE = eh
y:
	if aE == 0 {
		goto aI
	}
	bV = bT
	bW = aE
aL:
	Fn1266(m, e)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	e = bW
	d = bV
	bI = 0
	goto aw
x:
	bP = 0
	bQ = base.B2i32(a6 != bP)
	if (K|bQ)&1 == bP {
		goto aJ
	}
	bR = bQ
	X = a6
	goto aC
aB:
	aD = aC + -3
	if aD == 0 {
		goto aM
	}
	base.MemoryCopy(m, x, x+3, aD)
aM:
	ec = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+aD)), 0, 1))) = b(ec)
	a6 = aD
	goto x
az:
	bO = bK - bL
	goto aA
aE:
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+-1+ah)), 0, 1))))
	switch ed + -10 {
	case 0, 3:
	default:
		aF = ah
		goto aF
	}
	ah = ah + -1
	goto aD
aG:
	bX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+aF)), 0, 1))) = b(bX)
	f = r + 1
	a8 = *I(p.Add(a, v(u(W))+4))
	aG = aF + s
	if aG <= bX {
		goto f
	}
	bY = a8 + aG
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(bY+-1)), 0, 1))))
	if bZ < 0 {
		goto f
	}
	b0 = *I(p.Add(a, v(u(l0))+4))
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0+bZ<<1)), 0, 1))))
	if en&32 == 0 {
		goto f
	}
	if aG == 1 {
		goto z
	}
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(bY+-2)), 0, 1))))
	if b1 < 0 {
		goto z
	}
	eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0+b1<<1)), 0, 1))))
	if eo&32 != 0 {
		goto f
	}
z:
	dE = f
	dF = aG + -1
	goto aH
f:
	ai = a8
aN:
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if a9 <= -1 {
		goto A
	}
	ep = *I(p.Add(a, v(u(l0))+4))
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ep+a9<<1)), 0, 2))))
	if b2&2048 != 0 {
		cc = ai
		goto B
	}
	if b2&16 == 0 {
		goto A
	}
	ai = ai + 1
	goto aN
C:
	L = a8
aO:
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if cd < 0 {
		goto D
	}
	ex = *I(p.Add(a, v(u(l0))+4))
	ey = i(*H(p.Add(a, base.MemoryEA(m, v(u(ex+cd<<1)), 0, 2))))
	if ey&24 != 16 {
		goto D
	}
	L = L + 1
	goto aO
B:
	ew = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 1))) = b(ew)
	goto C
A:
	F = ai
	aH = a9
aP:
	if base.I32_extend8_s(aH) < 0 {
		goto E
	}
	aj = *I(p.Add(a, v(u(l0))+4))
	N = aH & 255
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj+N<<1)), 0, 2))))
	if ak&128 != 0 {
		cc = F
		goto B
	}
	if ak&1024 == 0 {
		goto aQ
	}
	O = F
F:
	b3 = O + 1
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 1, 1))))
	if aI < 0 {
		goto aR
	}
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+aI<<1)), 0, 1))))
	if eq&8 != 0 {
		b4 = aI
		goto aS
	}
aR:
	if aI&255 != N {
		O = b3
		goto F
	}
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 2, 1))))
	if er == N {
		O = O + 2
		goto F
	}
	b4 = aH
aS:
	if b4&255 == N {
		goto aT
	}
	b5 = b3
aU:
	P = b5
e:
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	F = P
	aH = ev
	goto aP
E:
	P = F + 1
	goto e
aQ:
	if ak&64 == 0 {
		goto aV
	}
	G = F
g:
	ba = G + 1
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 1, 1))))
	if al < 0 {
		G = ba
		goto g
	}
	es = base.B2i32(al&255 == N)
	if al&255 == N {
		goto G
	}
	b6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj+al<<1)), 0, 2))))
	if b6&8 != 0 {
		goto G
	}
	if b6&32 == 0 {
		G = ba
		goto g
	}
	bb = G + 2
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 1))))
	if b7 < 0 {
		G = bb
		goto g
	}
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+b7<<1)), 0, 1))))
	if et&8 != 0 {
		P = bb
		goto e
	}
	G = bb
	goto g
aT:
	b5 = O + 2
	goto aU
aV:
	if ak&32 == 0 {
		goto aW
	}
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 1, 1))))
	if -1 < b9 {
		goto aX
	}
	P = F + 2
	goto e
aY:
	if al&255 == N {
		goto aZ
	}
	b8 = ba
a0:
	P = b8
	goto e
G:
	goto aY
aZ:
	b8 = G + 2
	goto a0
aW:
	if ak&8 != 0 {
		goto C
	}
	goto E
aX:
	ca = 1
	eu = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj+b9<<(uint(ca)%32))), 0, 2))))
	if eu&8 != 0 {
		goto a1
	}
	cb = F + 2
a2:
	P = cb
	goto e
a1:
	cb = F + ca
	goto a2
H:
	l = L
k:
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if cq < 0 {
		goto l
	}
	cr = *I(p.Add(a, v(u(l0))+4))
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(cr+cq<<1)), 0, 2))))
	if bj&32 == 0 {
		goto a3
	}
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if -1 < cs {
		goto a4
	}
	l = l + 2
	goto k
a5:
	bc = i(*S(p.Add(a, u(L))))
	if bc < 0 {
		goto H
	}
	bd = 0
	ez = *I(p.Add(a, v(u(l0))+4))
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ez+bc<<1)), 0, 1))))
	if eA&8 != 0 {
		D = e
		E = d
		J = bd
		r = f
		K = bd
		s = bd
		goto c
	}
	if bc != 91 {
		goto H
	}
	am = L + 1
a6:
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if ce < 0 {
		goto I
	}
	eB = *I(p.Add(a, v(u(l0))+4))
	eC = i(*H(p.Add(a, base.MemoryEA(m, v(u(eB+ce<<1)), 0, 2))))
	if eC&24 != 16 {
		goto I
	}
	am = am + 1
	goto a6
D:
	goto a5
a7:
	be = am
a8:
	t = be
m:
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if cf < 0 {
		goto n
	}
	cg = *I(p.Add(a, v(u(l0))+4))
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(cg+cf<<1)), 0, 2))))
	if bf&32 == 0 {
		goto a9
	}
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	if -1 < ch {
		goto ba
	}
	t = t + 2
	goto m
I:
	goto a7
bb:
	bh = 0
	*B(p.Add(a, u(t))) = b(bh)
	eK = Fn1520(m, l0, bh, c+76, am)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		o = e
		q = d
		n = f
		h = g
		k = bh
		goto b
	}
	cm = 0
	cn = *I(p.Add(a, v(u(c))+76))
	co = Fn1495(m, l0, cn)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if co != 0 {
		ay = e
		az = d
		a2 = co
		aA = cm
		aB = f
		goto j
	}
	cp = Fn1510(m, l0, cn)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if cp != 0 {
		ay = e
		az = d
		a2 = cp
		aA = cm
		aB = f
		goto j
	}
	Fn2571(m)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	Fn2573(m, 528731, 375, 255115)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bi = 0
	Fn2574(m, 14, 103, bi, bi)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	o = e
	q = d
	n = f
	h = g
	k = bi
	goto b
J:
	Fn2571(m)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn2573(m, 528731, 366, 255115)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bg = 0
	Fn2574(m, 14, 100, bg, bg)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	o = e
	q = d
	n = f
	h = g
	k = bg
	goto b
bc:
	Y = t
bd:
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if ck < 0 {
		goto K
	}
	eF = *I(p.Add(a, v(u(l0))+4))
	eG = i(*H(p.Add(a, base.MemoryEA(m, v(u(eF+ck<<1)), 0, 2))))
	if eG&24 != 16 {
		goto K
	}
	Y = Y + 1
	goto bd
L:
	t = t + 1
	goto m
n:
	goto bc
a9:
	if bf&775 != 0 {
		goto L
	}
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if eE == 0 {
		goto n
	}
	if bf&4096 != 0 {
		goto L
	}
	goto n
ba:
	ci = 1
	eD = i(*H(p.Add(a, base.MemoryEA(m, v(u(cg+ch<<(uint(ci)%32))), 0, 2))))
	if eD&8 != 0 {
		goto be
	}
	cj = t + 2
bf:
	t = cj
	goto m
be:
	cj = t + ci
	goto bf
bg:
	cl = i(*B(p.Add(a, u(Y))))
	if cl == 0 {
		goto J
	}
	if cl == 93 {
		goto bb
	}
	if be != Y {
		be = Y
		goto a8
	}
	goto J
K:
	goto bg
M:
	j = bl
bh:
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if cB < 0 {
		goto N
	}
	eZ = *I(p.Add(a, v(u(l0))+4))
	e0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eZ+cB<<1)), 0, 2))))
	if e0&24 != 16 {
		goto N
	}
	j = j + 1
	goto bh
O:
	eY = *I(p.Add(a, v(u(c))+76))
	an = L
	Z = eY
	bl = l
	goto M
bi:
	eT = i(*B(p.Add(a, u(l))))
	if eT != 58 {
		goto O
	}
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if eU != 58 {
		goto O
	}
	eV = 0
	*B(p.Add(a, u(l))) = b(eV)
	cv = l + 2
	y = cv
o:
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if cw < 0 {
		goto p
	}
	cx = *I(p.Add(a, v(u(l0))+4))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(cx+cw<<1)), 0, 2))))
	if bk&32 == 0 {
		goto bj
	}
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	if -1 < cy {
		goto bk
	}
	y = y + 2
	goto o
P:
	l = l + 1
	goto k
l:
	goto bi
a3:
	if bj&775 != 0 {
		goto P
	}
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if eS == 0 {
		goto l
	}
	if bj&4096 != 0 {
		goto P
	}
	goto l
a4:
	ct = 1
	eR = i(*H(p.Add(a, base.MemoryEA(m, v(u(cr+cs<<(uint(ct)%32))), 0, 2))))
	if eR&8 != 0 {
		goto bl
	}
	cu = l + 2
bm:
	l = cu
	goto k
bl:
	cu = l + ct
	goto bm
bn:
	an = cv
	Z = L
	bl = y
	goto M
Q:
	y = y + 1
	goto o
p:
	goto bn
bj:
	if bk&775 != 0 {
		goto Q
	}
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if eX == 0 {
		goto p
	}
	if bk&4096 != 0 {
		goto Q
	}
	goto p
bk:
	cz = 1
	eW = i(*H(p.Add(a, base.MemoryEA(m, v(u(cx+cy<<(uint(cz)%32))), 0, 2))))
	if eW&8 != 0 {
		goto bo
	}
	cA = y + 2
bp:
	y = cA
	goto o
bo:
	cA = y + cz
	goto bp
bq:
	cC = 540485
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if cD != 0 {
		goto br
	}
	cI = cC
	cJ = 0
bs:
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 1))))
	if cJ-e1 != 0 {
		ap = an
		goto bt
	}
	cK = i(*B(p.Add(a, u(j))))
	cL = an + 7
	if j != cL {
		goto bu
	}
	if cK&255 == 61 {
		goto R
	}
	ap = cL
bt:
	cM = 427731
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if cN != 0 {
		goto bv
	}
	cS = cM
	cT = 0
bw:
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 1))))
	if cT-e2 != 0 {
		goto bx
	}
	if j != ap+8 {
		goto by
	}
	e3 = i(*B(p.Add(a, u(j))))
	if e3 != 61 {
		goto S
	}
by:
	*I(p.Add(a, v(u(c))+68)) = 0
	cU = Fn3578(m, 947102)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if cU != 0 {
		aN = cU
		goto bz
	}
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aN = e5
bz:
	e6 = i(*B(p.Add(a, u(j))))
	if e6 != 61 {
		aP = j
		goto T
	}
	aO = j + 1
bA:
	cV = i(*S(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if cV < 0 {
		goto U
	}
	e7 = *I(p.Add(a, v(u(l0))+4))
	e8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e7+cV<<1)), 0, 2))))
	if e8&24 != 16 {
		goto U
	}
	aO = aO + 1
	goto bA
N:
	goto bq
bB:
	ds = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))) = b(ds)
	af = j + 1
bC:
	dt = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if dt < 0 {
		goto V
	}
	gw = *I(p.Add(a, v(u(l0))+4))
	gx = i(*H(p.Add(a, base.MemoryEA(m, v(u(gw+dt<<1)), 0, 2))))
	if gx&24 != 16 {
		goto V
	}
	af = af + 1
	goto bC
S:
	Fn2571(m)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	Fn2573(m, 528731, 524, 255115)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+64)) = j
	Fn2574(m, 14, 101, 173074, c+64)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	T = d
	U = f
	V = g
	goto d
bx:
	gs = i(*B(p.Add(a, u(j))))
	if gs == 61 {
		goto bB
	}
	goto S
W:
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	if fT == 0 {
		goto X
	}
	fU = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if fU == 47 {
		goto X
	}
	Fn2571(m)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	Fn2573(m, 528731, 488, 255115)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dl = 0
	Fn2574(m, 14, 125, dl, dl)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	Fn3734(m, w, 528731, 489)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	T = d
	U = f
	V = g
	goto d
bD:
	fF = Fn9478(m, aN)
	a = m.M
	fG = Fn9478(m, ac)
	a = m.M
	A = fF + fG + 2
	C = Fn3730(m, A, 528731, 471)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if C != 0 {
		goto bE
	}
	Fn3734(m, ac, 528731, 473)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	T = d
	U = f
	V = g
	goto d
Y:
	w = ac
	goto W
bF:
	fE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if fE != 47 {
		goto bD
	}
	goto Y
Z:
	c1 = *I(p.Add(a, v(u(l0))+4))
	br = z + -1
bG:
	c2 = br + 1
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 1))))
	if c3 < 0 {
		goto aa
	}
	fg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c1+c3<<1)), 0, 1))))
	if fg&8 == 0 {
		goto aa
	}
	as = br
bH:
	if u(as) < u(z) {
		goto ab
	}
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if c4 < 0 {
		goto ab
	}
	fh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c1+c4<<1)), 0, 1))))
	if fh&16 != 0 {
		as = as + -1
		goto bH
	}
ab:
	fi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(as+1)), 0, 1))) = b(fi)
	c5 = 58
	c6 = Fn9470(m, z, c5)
	a = m.M
	fj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 1))))
	if fj == c5 {
		goto bI
	}
	ad = 0
bJ:
	if ad == 0 {
		goto ac
	}
	if ad == z {
		goto ac
	}
	fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 1, 1))))
	if fk != 0 {
		goto bK
	}
ac:
	Fn2571(m)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	Fn2573(m, 528731, 405, 255115)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	bs = 0
	Fn2574(m, 14, 122, bs, bs)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	o = e
	q = d
	n = f
	h = g
	k = bs
	goto b
R:
	aQ = j + 1
bL:
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	if c0 < 0 {
		goto ad
	}
	fe = *I(p.Add(a, v(u(l0))+4))
	ff = i(*H(p.Add(a, base.MemoryEA(m, v(u(fe+c0<<1)), 0, 2))))
	if ff&24 != 16 {
		goto ad
	}
	aQ = aQ + 1
	goto bL
bu:
	if cK&255 != 61 {
		z = j
		goto Z
	}
	goto R
br:
	bm = an + 1
	aa = cC
	bn = 6
	ao = cD
bM:
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if ao&255 != cE {
		aJ = aa
		aK = ao
		goto q
	}
	if cE == 0 {
		aJ = aa
		aK = ao
		goto q
	}
	if bn == 0 {
		aJ = aa
		aK = ao
		goto q
	}
	cF = 1
	cG = aa + cF
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))))
	if cH != 0 {
		bm = bm + cF
		aa = cG
		bn = bn + -1
		ao = cH
		goto bM
	}
	aJ = cG
	aK = 0
q:
	cI = aJ
	cJ = aK & 255
	goto bs
bv:
	bo = ap + 1
	ab = cM
	bp = 7
	aq = cN
bN:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if aq&255 != cO {
		aL = ab
		aM = aq
		goto r
	}
	if cO == 0 {
		aL = ab
		aM = aq
		goto r
	}
	if bp == 0 {
		aL = ab
		aM = aq
		goto r
	}
	cP = 1
	cQ = ab + cP
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	if cR != 0 {
		bo = bo + cP
		ab = cQ
		bp = bp + -1
		aq = cR
		goto bN
	}
	aL = cQ
	aM = 0
r:
	cS = aL
	cT = aM & 255
	goto bw
T:
	cW = *I(p.Add(a, v(u(l0))+4))
	bq = aP + -1
bO:
	cX = bq + 1
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 1))))
	if cY < 0 {
		goto ae
	}
	e9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW+cY<<1)), 0, 1))))
	if e9&8 == 0 {
		goto ae
	}
	ar = bq
bP:
	if u(ar) < u(aP) {
		goto af
	}
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if cZ < 0 {
		goto af
	}
	fa = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW+cZ<<1)), 0, 1))))
	if fa&16 != 0 {
		ar = ar + -1
		goto bP
	}
af:
	fb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+1)), 0, 1))) = b(fb)
	fc = Fn1520(m, l0, Z, c+68, aP)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == 0 {
		T = d
		U = f
		V = g
		goto d
	}
	ac = *I(p.Add(a, v(u(c))+68))
	if aN != 0 {
		goto bF
	}
	goto Y
bQ:
	aP = aO
	goto T
U:
	goto bQ
ae:
	bq = cX
	goto bO
bR:
	z = aQ
	goto Z
ad:
	goto bR
aa:
	br = c2
	goto bG
bK:
	fo = 0
	*B(p.Add(a, u(ad))) = b(fo)
	c7 = *I(p.Add(a, v(u(l0))+4))
	bt = z + -1
bS:
	c8 = bt + 1
	c9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 1))))
	if c9 < 0 {
		goto ag
	}
	fp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7+c9<<1)), 0, 1))))
	if fp&8 == 0 {
		goto ag
	}
	at = bt
bT:
	if u(at) < u(z) {
		goto ah
	}
	da = i(*S(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if da < 0 {
		goto ah
	}
	fq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7+da<<1)), 0, 1))))
	if fq&16 != 0 {
		at = at + -1
		goto bT
	}
ah:
	fr = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(at+1)), 0, 1))) = b(fr)
	ae = ad + 1
bU:
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if db < 0 {
		goto ai
	}
	fs = *I(p.Add(a, v(u(l0))+4))
	ft = i(*H(p.Add(a, base.MemoryEA(m, v(u(fs+db<<1)), 0, 2))))
	if ft&24 != 16 {
		goto ai
	}
	ae = ae + 1
	goto bU
bI:
	ad = c6
	goto bJ
ag:
	bt = c8
	goto bS
bV:
	fu = Fn9471(m, z, 452821)
	a = m.M
	if fu != 0 {
		goto bW
	}
	aR = 0
	fv = Fn1522(m, ae, l0+12)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != 0 {
		D = e
		E = d
		J = aR
		r = f
		K = aR
		s = aR
		goto c
	}
	o = e
	q = d
	n = f
	h = g
	k = aR
	goto b
ai:
	goto bV
bW:
	fx = Fn9471(m, z, 331710)
	a = m.M
	if fx != 0 {
		goto bX
	}
	aS = 0
	fy = Fn1522(m, ae, bG)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy != 0 {
		D = e
		E = d
		J = aS
		r = f
		K = aS
		s = aS
		goto c
	}
	o = e
	q = d
	n = f
	h = g
	k = aS
	goto b
bX:
	bu = 0
	fA = Fn9471(m, z, 214888)
	a = m.M
	if fA != 0 {
		D = e
		E = d
		J = bu
		r = f
		K = bu
		s = bu
		goto c
	}
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3734(m, fB, 528731, 427)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dc = Fn3747(m, ae, 528731, 428)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = dc
	aT = 0
	if dc != 0 {
		D = e
		E = d
		J = aT
		r = f
		K = aT
		s = aT
		goto c
	}
	o = e
	q = d
	n = f
	h = g
	k = aT
	goto b
bE:
	dd = 0
	au = dd
bY:
	de = aN + au
	df = C + au
	if A-base.B2i32(A != dd) == au {
		goto bZ
	}
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 1))))
	if dg != 0 {
		goto b0
	}
b1:
	fJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 1))) = b(fJ)
b2:
	fK = Fn9478(m, de)
	a = m.M
	fL = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if fL == 0 {
		goto b3
	}
	fM = Fn9478(m, C)
	a = m.M
	fN = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+fM+-1)), 0, 1))))
	if fN == 47 {
		goto b4
	}
b3:
	av = 0
b5:
	if A != av {
		goto b6
	}
	di = C + A
b7:
	fP = Fn3751(m, di, 1089853, A-av)
	a = m.M
b4:
	aw = 0
b8:
	if A != aw {
		goto b9
	}
	dk = C + A
ca:
	fR = Fn3751(m, dk, ac, A-aw)
	a = m.M
	Fn3734(m, ac, 528731, 481)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	w = C
	goto W
bZ:
	if A == 0 {
		goto b2
	}
	goto b1
b0:
	*B(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 1))) = b(dg)
	au = au + 1
	goto bY
cb:
	di = dh
	goto b7
b6:
	dh = C + av
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 0, 1))))
	if fO == 0 {
		goto cb
	}
	av = av + 1
	goto b5
cc:
	dk = dj
	goto ca
b9:
	dj = C + aw
	fQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 1))))
	if fQ == 0 {
		goto cc
	}
	aw = aw + 1
	goto b8
X:
	fZ = Fn9213(m, w, c+80)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if -1 < fZ {
		goto cd
	}
	Fn2571(m)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	Fn2573(m, 528731, 812, 427715)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = w
	Fn2574(m, 2, f3, 1422028, c+32)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	Q = d
	R = 0
s:
	if w == Q {
		goto ce
	}
	Fn3734(m, w, 528731, 498)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
ce:
	if R == 0 {
		dp = e
		dq = g
		goto aj
	}
	if g != 0 {
		aU = g
		goto ak
	}
	do = Fn4780(m)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if do != 0 {
		aU = do
		goto ak
	}
	Fn2571(m)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	Fn2573(m, 528731, 509, 255115)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	bv = 0
	Fn2574(m, 14, 524303, bv, bv)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = Fn1260(m, R)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	T = Q
	U = f
	V = bv
	goto d
cd:
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if f5&57344 != 16384 {
		goto cf
	}
	f6 = *I(p.Add(a, v(u(c))+72))
	if f6 == 0 {
		goto cg
	}
	Fn2571(m)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	Fn2573(m, 528731, 819, 427715)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = w
	Fn2574(m, 14, 111, 202486, c+48)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	Q = d
	R = 0
	goto s
cf:
	gb = Fn1313(m, w, 238545)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	Q = d
	R = gb
	goto s
cg:
	dm = Fn1517(m, w, c+72)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if dm != 0 {
		goto ch
	}
	dn = d
ci:
	Q = dn
	R = dm
	goto s
ch:
	dn = w
	goto ci
cj:
	Fn2571(m)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	Fn2573(m, 528731, 515, 255115)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dr = 0
	Fn2574(m, 14, 524303, dr, dr)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = Fn1260(m, R)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	T = Q
	U = f
	V = aU
	goto d
aj:
	ay = dp
	az = Q
	aA = 0
	aB = f
	g = dq
	goto j
ak:
	gk = Fn4792(m, aU, e)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if gk == 0 {
		goto cj
	}
	dp = R
	dq = aU
	goto aj
ck:
	du = *I(p.Add(a, v(u(l0))+4))
	bw = af + -1
cl:
	dv = bw + 1
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 1))))
	if dw < 0 {
		goto al
	}
	gy = i(*B(p.Add(a, base.MemoryEA(m, v(u(du+dw<<1)), 0, 1))))
	if gy&8 == 0 {
		goto al
	}
	ax = bw
cm:
	if u(ax) < u(af) {
		goto am
	}
	dx = i(*S(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if dx < 0 {
		goto am
	}
	gz = i(*B(p.Add(a, base.MemoryEA(m, v(u(du+dx<<1)), 0, 1))))
	if gz&16 != 0 {
		ax = ax + -1
		goto cm
	}
am:
	gA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+1)), 0, 1))) = b(gA)
	ag = Fn3730(m, 12, 528731, 533)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if ag == 0 {
		o = e
		q = d
		n = f
		h = g
		k = ds
		goto b
	}
	dy = Fn3747(m, ap, 528731, 535)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	dz = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4))) = dz
	*I(p.Add(a, v(u(ag))+4)) = dy
	if dy == dz {
		goto t
	}
	gD = Fn1520(m, l0, Z, ag+8, af)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if gD == 0 {
		goto t
	}
	gF = *I(p.Add(a, v(u(c))+76))
	gG = Fn9471(m, Z, gF)
	a = m.M
	if gG == 0 {
		bx = a2
		goto u
	}
	dA = Fn1495(m, l0, Z)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if dA != 0 {
		bx = dA
		goto u
	}
	dB = Fn1510(m, l0, Z)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if dB != 0 {
		bx = dB
		goto u
	}
	Fn2571(m)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	Fn2573(m, 528731, 548, 255115)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dC = 0
	Fn2574(m, 14, 103, dC, dC)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
t:
	o = e
	q = d
	n = f
	h = g
	k = ag
	goto b
V:
	goto ck
al:
	bw = dv
	goto cl
u:
	by = 0
	gM = Fn1497(m, l0, bx, ag)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM != 0 {
		D = e
		E = d
		J = by
		r = f
		K = by
		s = by
		goto c
	}
	Fn2571(m)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	Fn2573(m, 528731, 554, 255115)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dD = 0
	Fn2574(m, 14, 524302, dD, dD)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto t
as:
	Fn4778(m, h)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	Fn3734(m, q, 528731, 584)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *I(p.Add(a, v(u(c))+72))
	if gZ == 0 {
		goto v
	}
	bC = c + 72
	if bC == 0 {
		goto an
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	if dJ == 0 {
		goto an
	}
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 4)))
	g1 = Fn9066(m, g0)
	a = m.M
	g2 = *I(p.Add(a, u(bC)))
	Fn9058(m, g2)
	a = m.M
	switch g1 + 1 {
	case 0:
		goto v
	case 1:
		goto v
	default:
	}
an:
	g3 = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(g3)), 0, 4))) = 28
v:
	if l2 == 0 {
		goto cn
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n
cn:
	*I(p.Add(a, v(u(c))+16)) = n
	g4 = Fn1308(m, c+80, 13, 452372, c+16)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 1522078
	*I(p.Add(a, v(u(c))+4)) = c + 80
	Fn2568(m, 2, c)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	dK = *I(p.Add(a, v(u(l0))+8))
	if dM == dK {
		goto co
	}
	Fn1535(m, dK)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
co:
	bD = 0
	if k == bD {
		bE = bD
		goto i
	}
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn3734(m, g8, 528731, 597)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Fn3734(m, ha, 528731, 598)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	Fn3734(m, k, 528731, 599)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	bE = bD
	goto i
aq:
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	dH = gU
	goto ar
}
func Fn5517(m *base.Module, l0 int32) int32 {
	a := m.M
	var bu, e, b, ay, bv, az, bw, aA, aB, aC, aD, bx, aE, S, T, U i
	var c, by, bz, bA, aF, bB, aG, bC, aH, aI, bD, bE, bF, bG, aJ, bH i
	var bI, bJ, bK, bL, bM, aK, bN, aL, aM, aN, aO, H, d, k, g, aP i
	var bO, l, V, aQ, C, W, X, bP, bQ, bR, r, bS, bT, aR, bU, Y i
	var bV, Z, aa, ab, aS, bW, ac, bX, t, J, aT, bY, aU, bZ, b0, b1 i
	var b2, aV, b3, aW, b4, b5, w, x, b6, b7, b8, b9, aX, ca, cb, cc i
	var aY, cd, ce, cf, cg, ch, ad, ci, cj, ck, cl, cm, cn, aZ, co, cp i
	var cq, a0, ae, cr, a1, cs, a2, a3, o, n, a4, y, K, D, a5, ct i
	var L, cu, af, ag, ah, cv, cw, cx, E, cy, cz, ai, cA, a6, a7, a8 i
	var a9, ba, bb, N, aj, cB, cC, cD, cE, cF, cG, cH, bc, ak, cI, f i
	var cJ, bd, cK, h, cL, z, be, cM, al, am, bf, bg, an, O, ao, cN i
	var cO, cP, F, ap, bh, A, aq, ar, cQ, cR, cS, q, cT, cU, cV, cW i
	var cX, cY, cZ, c0, bi, bj, c1, bk, as, at, au, bl, c2, av, c3, c4 i
	var c5, c6, P, Q, c7, c8, bm, c9, da, bn, db, bo, dc, dd, bp, de i
	var df, aw, G, ax, dg, dh, di, R, dj, dk, bq, dl, dm, dn, br, do i
	var dp, s, dq, dr, bs, ds, bt, dt, j i
	_, _ = ck, cD
	bu = m.G0
	e = bu - 16
	m.G0 = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	ay = *I(p.Add(a, v(u(l0))+80))
	if ay != 0 {
		goto D
	}
	az = -1
E:
	if az != 1 {
		s = 0
		goto c
	}
	bw = *I(p.Add(a, v(u(l0))+76))
	if bw != 1 {
		s = 0
		goto c
	}
	aA = *I(p.Add(a, v(u(l0))+8))
	aB = 0
	aC = base.B2i32(aA != aB)
	if b == aB {
		goto l
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if aD&3 != 0 {
		goto l
	}
	if aD&12 == 0 {
		goto l
	}
	S = aC
	T = 1
	U = 1
v:
	c = Fn4780(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if c != 0 {
		goto F
	}
	Fn2571(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn2573(m, 520340, 3523, 290629)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aF = 0
	Fn2574(m, 11, 524303, aF, aF)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
m:
	*I(p.Add(a, v(u(l0))+96)) = 17
	bt = c
G:
	Fn4778(m, bt)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	j = -1
b:
	m.G0 = e + 16
	return j
c:
	Fn2571(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn2573(m, 520340, 3815, 290629)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bs = 0
	Fn2574(m, 11, 786691, bs, bs)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 1
	bt = s
	goto G
D:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	az = bv
	goto E
l:
	if aA == 0 {
		goto H
	}
	bx = *I(p.Add(a, v(u(l0))+16))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 20, 4)))
	if aE&32768 == 0 {
		goto I
	}
H:
	S = aC | 2
	T = 0
	U = 1
	goto v
I:
	S = 1
	T = 0
	U = i(u(aE&1048576) >> 20)
	goto v
F:
	if b == 0 {
		goto g
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aG != 0 {
		goto J
	}
	aH = -1
K:
	if aH < 1 {
		goto g
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if aI == 0 {
		goto g
	}
	bD = Fn5347(m, c, aI, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn2573(m, 520340, 3533, 290629)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aJ = 0
	Fn2574(m, 11, 524299, aJ, aJ)
	a = m.M
	bH = m.ExcPending
	if bH == 0 {
		goto m
	}
a:
	return 0
g:
	bI = *I(p.Add(a, v(u(l0))+8))
	bJ = Fn5347(m, c, bI, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto L
	}
	Fn2571(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn2573(m, 520340, 3543, 290629)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aK = 0
	Fn2574(m, 11, 524299, aK, aK)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto m
J:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aH = bC
	goto K
L:
	aL = *I(p.Add(a, v(u(l0))+16))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 4)))
	if aM < 1073741824 {
		aO = aM
		goto M
	}
	aN = 1073741823
	*I(p.Add(a, v(u(aL))+32)) = aN
	aO = aN
M:
	H = aO + 1
	d = S
	k = 3
	g = 0
e:
	if d == 0 {
		f = k
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	aP = *I(p.Add(a, v(u(l0))+80))
	if aP != 0 {
		goto N
	}
	l = -1
O:
	*I(p.Add(a, v(u(l0))+92)) = l + -1
	if d&2 == 0 {
		y = d
		K = k
		D = g
		goto n
	}
	V = *I(p.Add(a, v(u(l0))+80))
	aQ = d & 4
	if aQ != 0 {
		goto P
	}
	C = l
Q:
	W = C + -1
	X = 0
	if V == X {
		r = X
		goto o
	}
	if W < 0 {
		r = X
		goto o
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if bP <= W {
		r = 0
		goto o
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+W<<2)), 0, 4)))
	r = bR
o:
	if H < l {
		o = d
		n = k
		goto h
	}
	bS = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, v(u(l0))+80)) = 0
	bT = *I(p.Add(a, v(u(l0))+32))
	aR = m.T0[bT].(func(*base.Module, i, i, i) i)(m, e+12, l0, r)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+80)) = bS
	if -1 < aR {
		goto R
	}
	*I(p.Add(a, v(u(l0))+96)) = 70
	f = -1
d:
	Fn4778(m, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if f < 0 {
		j = f
		goto b
	}
	bd = *I(p.Add(a, v(u(l0))+80))
	if bd != 0 {
		goto S
	}
	h = -1
T:
	if H < h {
		P = f
		goto p
	}
	if b == 0 {
		goto w
	}
	if f != 3 {
		goto w
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 1))))
	if cL&4 == 0 {
		goto i
	}
	z = *I(p.Add(a, v(u(l0))+132))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if be != 0 {
		goto U
	}
	al = -1
V:
	am = *I(p.Add(a, v(u(l0))+80))
	bf = *I(p.Add(a, v(u(l0))+76))
	bg = 1
	if bg < bf {
		goto W
	}
	an = bg
X:
	O = an + -1
	ao = 0
	if am == ao {
		F = ao
		goto q
	}
	if O < 0 {
		F = ao
		goto q
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if cN <= O {
		F = 0
		goto q
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO+O<<2)), 0, 4)))
	F = cP
q:
	if F == 0 {
		goto i
	}
	ap = 0
	if ap < al {
		goto Y
	}
	bh = ap
Z:
	A = ap
aa:
	if bh == A {
		goto i
	}
	aq = *I(p.Add(a, v(u(z))+4))
	ar = 0
	if aq == ar {
		q = ar
		goto r
	}
	if A < 0 {
		q = ar
		goto r
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if cQ <= A {
		q = 0
		goto r
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR+A<<2)), 0, 4)))
	q = cS
r:
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if cT != 2 {
		goto j
	}
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	if cU != 1 {
		goto j
	}
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	if cV != 0 {
		goto j
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	cX = Fn5564(m, F, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX < 1 {
		goto j
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	Fn5659(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bi = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = bi
	*I(p.Add(a, v(u(z))+16)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4))) = O
	*I(p.Add(a, v(u(z))+12)) = q
	bj = *I(p.Add(a, v(u(l0))+80))
	if bj != 0 {
		goto ab
	}
	bk = -1
ac:
	as = bk
ad:
	if as <= an {
		j = bi
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+80))
	au = 0
	if at == au {
		av = au
		goto x
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if bl == 0 {
		av = au
		goto x
	}
	c2 = Fn4787(m, at, bl+-1)
	a = m.M
	av = c2
x:
	Fn5659(m, av)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	as = as + -1
	goto ad
ae:
	f = ak
	goto d
N:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	l = bO
	goto O
n:
	if y&1 == 0 {
		d = y
		k = K
		g = D
		goto e
	}
	a5 = *I(p.Add(a, v(u(l0))+80))
	if a5 != 0 {
		goto af
	}
	L = -1
ag:
	cu = *I(p.Add(a, v(u(l0))+76))
	if L != cu {
		s = c
		goto c
	}
	af = *I(p.Add(a, v(u(l0))+80))
	ag = L + -1
	ah = 0
	if af == ah {
		E = ah
		goto s
	}
	if ag < 0 {
		E = ah
		goto s
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if cv <= ag {
		E = 0
		goto s
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw+ag<<2)), 0, 4)))
	E = cx
s:
	cy = Fn5470(m, E, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if 0 < cy {
		goto y
	}
	if H < L {
		goto y
	}
	ai = Fn5486(m, l0, 1, c, E)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+12)) = ai
	if ai != 0 {
		goto ah
	}
y:
	a6 = y & -2
	if T != 0 {
		goto ai
	}
	a7 = a6 | 2
aj:
	d = a7
	k = K
	g = D
	goto e
P:
	C = g
	goto Q
h:
	if o&1 != 0 {
		y = o
		K = n
		D = g
		goto n
	}
	if o&4 == 0 {
		goto ak
	}
	if g <= 1 {
		f = n
		goto d
	}
	d = o
	k = n
	g = g + -1
	goto e
R:
	if aR == 0 {
		o = d
		n = k
		goto h
	}
	Y = Fn5470(m, r, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if Y < 0 {
		goto k
	}
	if aQ == 0 {
		w = d
		x = l
		goto f
	}
	if g < 1 {
		goto k
	}
	if l <= g {
		goto k
	}
	if Y != 0 {
		goto k
	}
	Z = l
al:
	if Z <= C {
		goto am
	}
	aa = *I(p.Add(a, v(u(l0))+80))
	ab = 0
	if aa == ab {
		ac = ab
		goto z
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if aS == 0 {
		ac = ab
		goto z
	}
	bW = Fn4787(m, aa, aS+-1)
	a = m.M
	ac = bW
z:
	Fn5659(m, ac)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Z = Z + -1
	goto al
A:
	cr = *I(p.Add(a, v(u(l0))+76))
	if ae < cr {
		s = c
		goto c
	}
	a1 = Fn5518(m, l0, ae)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if a1 != 3 {
		f = a1
		goto d
	}
	a2 = w & -2
	a3 = 3
	if a0 == 0 {
		d = a2
		k = a3
		goto e
	}
	o = a2
	n = a3
	goto h
k:
	cp = *I(p.Add(a, v(u(e))+12))
	Fn5659(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	s = c
	goto c
f:
	if Y != 0 {
		goto an
	}
	b6 = *I(p.Add(a, v(u(l0))+80))
	b7 = *I(p.Add(a, v(u(e))+12))
	b8 = Fn4792(m, b6, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(e))+12))
	if b8 != 0 {
		goto ao
	}
	Fn5659(m, aX)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn2573(m, 520340, 3655, 290629)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aY = 0
	Fn2574(m, 11, 524303, aY, aY)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto m
am:
	if C < l {
		goto ap
	}
	t = l
aq:
	*I(p.Add(a, v(u(l0))+76)) = t
	J = d & -5
	if b == 0 {
		w = J
		x = t
		goto f
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if aT != 0 {
		goto ar
	}
	aU = -1
as:
	if aU < 1 {
		goto B
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	b0 = *I(p.Add(a, v(u(l0))+76))
	if bZ < b0 {
		goto B
	}
	*I(p.Add(a, v(u(b))+24)) = -1
	b1 = *I(p.Add(a, v(u(b))+16))
	Fn5659(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = 0
B:
	aV = *I(p.Add(a, v(u(b))+4))
	if aV != 0 {
		goto at
	}
	aW = -1
au:
	if aW < 1 {
		w = J
		x = t
		goto f
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	b5 = *I(p.Add(a, v(u(l0))+76))
	if b4 < b5 {
		w = J
		x = t
		goto f
	}
	*I(p.Add(a, v(u(b))+28)) = -1
	w = J
	x = t
	goto f
ap:
	t = C
	goto aq
ar:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = bY
	goto as
at:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aW = b3
	goto au
ao:
	aZ = Fn5470(m, aX, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if 0 <= aZ {
		a0 = aZ
		ae = x
		goto A
	}
	s = c
	goto c
an:
	ce = *I(p.Add(a, v(u(e))+12))
	cf = Fn5344(m, r, ce)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto av
	}
	Fn5659(m, r)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ad = x + -1
	*I(p.Add(a, v(u(l0))+76)) = ad
	ci = *I(p.Add(a, v(u(l0))+80))
	cj = *I(p.Add(a, v(u(e))+12))
	ck = Fn4799(m, ci, ad, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a0 = 1
	ae = ad
	goto A
av:
	cm = *I(p.Add(a, v(u(e))+12))
	Fn5659(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	o = w
	n = k
	goto h
ak:
	if U != 0 {
		f = n
		goto d
	}
	a4 = *I(p.Add(a, v(u(l0))+76))
	if a4 < 2 {
		f = n
		goto d
	}
	y = o | 4
	K = n
	D = a4 + -1
	goto n
af:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	L = ct
	goto ag
ah:
	if c != 0 {
		goto aw
	}
ax:
	cE = *I(p.Add(a, v(u(l0))+80))
	cF = *I(p.Add(a, v(u(e))+12))
	cG = Fn5346(m, cE, cF, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		s = c
		goto c
	}
	bc = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+76)) = bc + 1
	ak = Fn5519(m, l0, bc)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if 2 <= u(ak+-1) {
		d = y
		k = ak
		g = D
		goto e
	}
	goto ae
ai:
	a7 = a6
	goto aj
aw:
	a8 = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if a8 < a9 {
		goto ay
	}
	ba = a8
az:
	bb = 0
	N = bb
	aj = bb
aA:
	if ba == N {
		goto aB
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB+aj)), 0, 4)))
	if cC != ai {
		goto aC
	}
	cD = Fn4787(m, c, N)
	a = m.M
aB:
	goto ax
ay:
	ba = a9
	goto az
aC:
	N = N + 1
	aj = aj + 4
	goto aA
C:
	Q = *I(p.Add(a, v(u(l0))+96))
	if 14 < u(Q) {
		goto aD
	}
	if i(1)<<(uint(Q)%32)&26112 != 0 {
		j = 0
		goto b
	}
	if Q == 0 {
		goto aE
	}
aD:
	c7 = Fn5474(m, l0, 0, h+-1, Q)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	j = c7
	goto b
p:
	switch P + -1 {
	case 0:
		j = P
		goto b
	case 1:
		goto aF
	default:
		goto C
	}
S:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	h = cK
	goto T
i:
	c4 = *I(p.Add(a, v(u(l0))+76))
	if h != c4 {
		goto C
	}
	c5 = Fn5518(m, l0, h)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	P = c5
	goto p
w:
	if f != 3 {
		P = f
		goto p
	}
	goto i
U:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	al = cM
	goto V
W:
	an = bf
	goto X
Y:
	bh = al
	goto Z
j:
	A = A + 1
	goto aa
ab:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	bk = c1
	goto ac
aF:
	j = 0
	goto b
aE:
	if h <= H {
		goto aG
	}
	bm = 0
	c9 = Fn5474(m, l0, bm, h+-1, 22)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		j = bm
		goto b
	}
aG:
	if b == 0 {
		goto t
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if bn != 0 {
		goto aH
	}
	bo = -1
aI:
	if bo < 1 {
		goto t
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 1))))
	if dc&3 == 0 {
		goto aJ
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if dd < 0 {
		goto t
	}
aJ:
	bp = 0
	de = Fn5474(m, l0, bp, h+-1, 65)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		j = bp
		goto b
	}
t:
	aw = *I(p.Add(a, v(u(l0))+80))
	G = h + -1
	ax = 0
	if aw == ax {
		R = ax
		goto u
	}
	if G < 0 {
		R = ax
		goto u
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if dg <= G {
		R = 0
		goto u
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh+G<<2)), 0, 4)))
	R = di
u:
	dj = Fn5470(m, R, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj < 1 {
		goto aK
	}
	if h == 1 {
		goto aL
	}
	bq = 19
aM:
	dl = Fn5474(m, l0, 0, G, bq)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	j = dl
	goto b
aH:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	bo = db
	goto aI
aK:
	dn = *I(p.Add(a, v(u(l0))+76))
	if dn < h {
		goto aN
	}
	br = 20
aO:
	do = Fn5474(m, l0, 0, G, br)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	j = do
	goto b
aL:
	bq = 18
	goto aM
aN:
	br = 2
	goto aO
}
func Fn16418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dN, c, dO, dP, dQ, S, T, g, b, U, V, w, n, dR, dS, dT i
	var dU, aJ, dV, dW, dX, o, q, x, aK, W, aL, dY, dZ, d0, d1, aM i
	var d2, d3, d4, d5, d6, aN, d7, d8, d9, ea, aO, eb, ec, ed, ee, aP i
	var ef, eg, eh, aQ, ei, ej, ek, aR, el, em, en, eo, aS, aT, ep, eq i
	var er, es, aU, et, eu, ev, ew, ch, aV, ci, aW, cj, ex, ck, aX, ey i
	var ez, eA, eB, cl, eC, cm, y, cn, eD, eE, aY, eF, eG, eH, co, eI i
	var eJ, cp, aZ, cq, a0, cr, eK, cs, a1, eL, eM, eN, a2, ct, eO, cu i
	var eP, cv, eQ, eR, a3, eS, eT, eU, eV, X, cw, z, a4, cx, a5, eW i
	var eX, Y, r, eY, cy, jp, a6, Z, a7, eZ, jq, jr, e0, e1, a8, e2 i
	var cz, e3, e4, js, e5, e6, e7, e8, e9, fa, cA, cB, fb, a9, ba, fc i
	var fd, fe, cC, ff, fg, cD, fh, cE, aa, ab, cF, ac, cG, ad, ae, af i
	var bb, ag, fi, fj, ah, fk, s, fl, fm, jt, cH, fn, cI, A, bc, fo i
	var fp, ju, fq, fr, C, cJ, ai, bd, be, fs, cK, ft, cL, cM, cN, cO i
	var cP, cQ, fu, aj, cR, fv, cS, fw, ak, al, fx, cT, cU, fy, fz, fA i
	var fB, cV, fC, fD, fE, jv, jw, cW, fF, cX, bf, bg, fG, fH, jx, fI i
	var fJ, cY, k, jy, bh, jz, fK, fL, fM, fN, fO, cZ, bi, fP, fQ, fR i
	var c0, c1, fS, c2, fT, c3, c4, c5, fU, fV, fW, bj, fX, fY, fZ, D i
	var am, E, bk, an, bl, f0, f1, f2, f3, bm, f4, f5, f6, f7, f8, bn i
	var f9, ga, gb, gc, bo, gd, ge, gf, gg, bp, gh, gi, gj, d, F, bq i
	var ao, br, gk, gl, gm, gn, bs, gp, gq, gr, gs, gt, bt, gu, gv, gw i
	var gx, bu, gy, gz, gA, gB, bv, gC, gD, gE, ap, h, G, bw, aq, bx i
	var gF, gG, gH, gI, by, gJ, gK, gL, gM, gN, bz, gO, gP, gQ, gR, bA i
	var gS, gT, gU, gV, bB, gW, gX, gY, ar, j, H, bC, as, bD, gZ, g0 i
	var g1, g2, bE, g3, g4, g5, g6, g7, bF, g8, g9, ha, hb, bG, hc, hd i
	var he, hf, bH, hg, hh, hi, J, bI, at, bJ, hj, hk, hl, hm, bK, hn i
	var ho, hp, hq, hr, bL, hs, ht, hu, hv, bM, hw, hx, hy, hz, bN, hA i
	var hB, hC, jA, jB, K, bO, au, bP, hD, hE, hF, hG, bQ, hH, hI, hJ i
	var hK, hL, bR, hM, hN, hO, hP, bS, hQ, hR, hS, hT, bT, hU, hV, hW i
	var av, e, f, hX, hY, jC, aw, hZ, h0, h1, jD, ax, h2, h3, c6, bU i
	var c7, jE, c8, h4, c9, bV, da, jF, h5, h6, db, h7, h8, L, N, h9 i
	var O, ia, ib, dc, ic, id, dd, de, bW, ay, bX, ie, jG, df, ig, dg i
	var ih, bY, ii, ij, ik, il, im, in, bZ, b0, dh, b1, jH, di, io, dj i
	var b2, dk, jI, ip, iq, dl, b3, P, dm, jJ, dn, ir, is, do, it, iu i
	var az, iv, b4, iw, dp, ix, dq, iy, aA, iz, iA, dr, ds, dt, du, iB i
	var aB, dv, dw, iC, dx, iD, b5, iE, iF, iG, iH, iI, iJ, iK, aC, b6 i
	var l, jK, iL, iM, jL, iN, iO, dy, dz, b7, Q, iP, jM, dA, iQ, dB i
	var iR, b8, iS, iT, iU, iV, iW, b9, ca, iX, t, cb, aD, iY, iZ, aE i
	var jN, dC, i0, dD, i1, aF, i2, i3, aG, R, jO, jP, dE, i4, i5, i6 i
	var dF, cc, dG, i7, dH, i8, dI, i9, cd, ja, jb, jc, jd, je, jf, ce i
	var jg, aH, jh, ji, cf, jj, dJ, jk, dK, jl, aI, jm, jn, cg, dL, jo i
	var dM, jQ i
	_, _, _ = jr, ju, jx
	dN = l0
	c = l1
	dO = l3
	dP = l4
	dQ = 0
aI:
	S = c + -12
	T = c + -8
	g = c + -4
	b = dN
	U = dO
	V = dP
	w = dQ
m:
	n = (c - b) >> 2
	switch n {
	case 0, 1:
		goto a
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	default:
	}
	if 23 < n {
		goto aN
	}
	if V&1 == 0 {
		goto aO
	}
	if b == c {
		goto a
	}
	ew = b + 4
	if ew == c {
		goto a
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ci = b
	cj = ew
	aV = ci
	aW = cj
aP:
	if ch == 0 {
		goto j
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	aX = 0
aQ:
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck+aX)), 0, 1))))
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(ex+aX)), 0, 1))))
	if ey != ez {
		goto aR
	}
	eA = aX + 1
	if ch == eA {
		goto j
	}
	aX = eA
	goto aQ
n:
	if u(c) <= u(t) {
		aG = cb
		R = c
		goto k
	}
	iY = cb
	iZ = c
aS:
	aE = iZ + -4
	if aD != 0 {
		aG = iY
		R = aE
		goto k
	}
	jN = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	dC = f
	i0 = e
	dD = jN
aT:
	i1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 1))))
	if i1 != aF {
		goto aU
	}
	i2 = 1
	i3 = i0 + -1
	if i3 == 0 {
		aG = aF
		R = aE
		goto k
	}
	dC = dC + i2
	i0 = i3
	dD = dD + i2
	goto aT
t:
	dy = b
	dz = iO
	b7 = w
u:
	Q = dy + 4
	if u(c) <= u(Q) {
		t = Q
		cb = b7
		aD = hY
		goto n
	}
	iP = 0
	if e == iP {
		iV = dz
		iW = b7
		goto v
	}
	jM = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	dA = jM
	iQ = e
	dB = f
aV:
	iR = i(*B(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 1))))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dA)), 0, 1))))
	if iR != b8 {
		goto aW
	}
	iS = 1
	iT = dB + iS
	iU = iQ + -1
	if iU == 0 {
		iV = iT
		iW = b8
		goto v
	}
	dA = dA + iS
	iQ = iU
	dB = iT
	goto aV
w:
	iO = iN
	goto t
a:
	return
aX:
	d = b + n<<1&-4
	if u(n) < 129 {
		goto aY
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if F == 0 {
		goto b
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	br = 0
aZ:
	gk = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+br)), 0, 1))))
	gl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq+br)), 0, 1))))
	if gk != gl {
		goto a0
	}
	gm = br + 1
	if F == gm {
		goto x
	}
	br = gm
	goto aZ
aK:
	D = b + 4
	am = c + -4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if E == 0 {
		goto c
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bl = 0
a1:
	f0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+bl)), 0, 1))))
	f1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk+bl)), 0, 1))))
	if f0 != f1 {
		goto a2
	}
	f2 = bl + 1
	if E == f2 {
		goto y
	}
	bl = f2
	goto a1
aM:
	Fn16445(m, b, b+4, b+8, b+12, c+-4, l2)
	a = m.M
	return
aL:
	o = b + 4
	q = b + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if x == 0 {
		goto d
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aL = 0
a3:
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+aL)), 0, 1))))
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+aL)), 0, 1))))
	if dY != dZ {
		goto a4
	}
	d0 = aL + 1
	if x == d0 {
		goto z
	}
	aL = d0
	goto a3
aJ:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if dR == 0 {
		goto a
	}
	dS = c + -4
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aJ = 0
a5:
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(dT+aJ)), 0, 1))))
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(dU+aJ)), 0, 1))))
	if dV != dW {
		goto a6
	}
	dX = aJ + 1
	if dR == dX {
		goto a
	}
	aJ = dX
	goto a5
a6:
	if u(dW) <= u(dV) {
		goto a
	}
	*I(p.Add(a, u(b))) = dT
	*I(p.Add(a, u(dS))) = dU
	return
A:
	aQ = *I(p.Add(a, u(l2)))
	if aQ == 0 {
		goto a
	}
	ei = c + -4
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	aR = 0
a7:
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(ej+aR)), 0, 1))))
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(ek+aR)), 0, 1))))
	if el != em {
		goto a8
	}
	en = aR + 1
	if aQ == en {
		goto a
	}
	aR = en
	goto a7
d:
	goto A
a9:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aO = 0
ba:
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ea+aO)), 0, 1))))
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+aO)), 0, 1))))
	if eb != ec {
		goto bb
	}
	ed = aO + 1
	if x == ed {
		goto B
	}
	aO = ed
	goto ba
z:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aM = 0
bc:
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d1+aM)), 0, 1))))
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+aM)), 0, 1))))
	if d2 != d3 {
		goto bd
	}
	d4 = aM + 1
	if x == d4 {
		goto d
	}
	aM = d4
	goto bc
a4:
	if u(dY) < u(dZ) {
		goto a9
	}
	goto z
bd:
	if u(d3) <= u(d2) {
		goto d
	}
	*I(p.Add(a, u(o))) = d1
	*I(p.Add(a, u(q))) = W
	d5 = *I(p.Add(a, u(b)))
	d6 = *I(p.Add(a, u(o)))
	aN = 0
be:
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d6+aN)), 0, 1))))
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d5+aN)), 0, 1))))
	if d7 != d8 {
		goto bf
	}
	d9 = aN + 1
	if x == d9 {
		goto d
	}
	aN = d9
	goto be
bf:
	if u(d8) <= u(d7) {
		goto d
	}
	*I(p.Add(a, u(b))) = d6
	*I(p.Add(a, u(o))) = d5
	goto A
C:
	*I(p.Add(a, u(q))) = aK
	goto d
B:
	*I(p.Add(a, u(b))) = W
	*I(p.Add(a, u(o))) = aK
	ee = *I(p.Add(a, u(q)))
	aP = 0
bg:
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(ee+aP)), 0, 1))))
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+aP)), 0, 1))))
	if ef != eg {
		goto bh
	}
	eh = aP + 1
	if x == eh {
		goto d
	}
	aP = eh
	goto bg
bb:
	if u(ec) <= u(eb) {
		goto B
	}
	*I(p.Add(a, u(b))) = ea
	goto C
bh:
	if u(eg) <= u(ef) {
		goto d
	}
	*I(p.Add(a, u(o))) = ee
	goto C
a8:
	if u(em) <= u(el) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = ej
	*I(p.Add(a, u(ei))) = ek
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aS = *I(p.Add(a, u(q)))
	aT = 0
bi:
	ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS+aT)), 0, 1))))
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(eo+aT)), 0, 1))))
	if ep != eq {
		goto bj
	}
	er = aT + 1
	if aQ == er {
		goto a
	}
	aT = er
	goto bi
bj:
	if u(eq) <= u(ep) {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = eo
	*I(p.Add(a, v(u(b))+4)) = aS
	es = *I(p.Add(a, u(b)))
	aU = 0
bk:
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS+aU)), 0, 1))))
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(es+aU)), 0, 1))))
	if et != eu {
		goto bl
	}
	ev = aU + 1
	if aQ == ev {
		goto a
	}
	aU = ev
	goto bk
bl:
	if u(eu) <= u(et) {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = es
	*I(p.Add(a, u(b))) = aS
	return
aN:
	if U != 0 {
		goto aX
	}
	if b == c {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cw = i(u(n+-2) >> 1)
	z = cw
	a4 = w
bm:
	if cw < z {
		cS = a4
		goto o
	}
	cx = 2
	a5 = b + z<<(uint(cx)%32)
	eW = 1
	eX = z << (uint(eW) % 32)
	Y = eX | eW
	r = b + Y<<(uint(cx)%32)
	eY = eX + cx
	if n <= eY {
		a8 = r
		e2 = a4
		cz = Y
		goto D
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if X == 0 {
		goto bn
	}
	jp = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	a6 = 0
bo:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(cy+a6)), 0, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(jp+a6)), 0, 1))))
	if Z != a7 {
		goto bp
	}
	eZ = a6 + 1
	if X != eZ {
		a6 = eZ
		goto bo
	}
	jq = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	fa = r
	cA = jq
	cB = cy
	fb = Y
bq:
	a9 = 0
br:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB+a9)), 0, 1))))
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA+a9)), 0, 1))))
	if ba != fc {
		goto bs
	}
	fd = a9 + 1
	if X == fd {
		goto E
	}
	a9 = fd
	goto br
aO:
	if b == c {
		goto a
	}
	eJ = b + 4
	if eJ == c {
		goto a
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cq = b
	cr = eJ
	aZ = cq
	a0 = cr
bt:
	if cp == 0 {
		goto l
	}
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	a1 = 0
bu:
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(cs+a1)), 0, 1))))
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(eK+a1)), 0, 1))))
	if eL != eM {
		goto bv
	}
	eN = a1 + 1
	if cp == eN {
		goto l
	}
	a1 = eN
	goto bu
j:
	eI = aW + 4
	if eI != c {
		ci = aW
		cj = eI
		aV = ci
		aW = cj
		goto aP
	}
	goto a
aR:
	if u(ez) <= u(ey) {
		goto j
	}
	cl = ex
	cm = aW
	cn = aV
	eB = cl
	eC = cm
	y = cn
bw:
	*I(p.Add(a, base.MemoryEA(m, v(u(eC)), 0, 4))) = eB
	if y != b {
		goto bx
	}
	co = b
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4))) = ck
	goto j
by:
	co = y
	goto F
bx:
	eD = y + -4
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 0, 4)))
	aY = 0
bz:
	eF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck+aY)), 0, 1))))
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(eE+aY)), 0, 1))))
	if eF != eG {
		goto bA
	}
	eH = aY + 1
	if ch != eH {
		aY = eH
		goto bz
	}
	co = y
	goto F
bA:
	if u(eF) < u(eG) {
		cl = eE
		cm = y
		cn = eD
		eB = cl
		eC = cm
		y = cn
		goto bw
	}
	goto by
l:
	eV = a0 + 4
	if eV != c {
		cq = a0
		cr = eV
		aZ = cq
		a0 = cr
		goto bt
	}
	goto a
bv:
	if u(eM) <= u(eL) {
		goto l
	}
	ct = aZ
	cu = eK
	cv = a0
	a2 = ct
	eO = cu
	eP = cv
bB:
	*I(p.Add(a, base.MemoryEA(m, v(u(eP)), 0, 4))) = eO
	eQ = a2 + -4
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 0, 4)))
	a3 = 0
bC:
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(cs+a3)), 0, 1))))
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(eR+a3)), 0, 1))))
	if eS != eT {
		goto bD
	}
	eU = a3 + 1
	if cp == eU {
		goto G
	}
	a3 = eU
	goto bC
bE:
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4))) = cs
	goto l
G:
	goto bE
bD:
	if u(eS) < u(eT) {
		ct = eQ
		cu = eR
		cv = a2
		a2 = ct
		eO = cu
		eP = cv
		goto bB
	}
	goto G
bF:
	fw = c
	ak = n
bG:
	al = *I(p.Add(a, u(l2)))
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cT = 0
	cU = b
bH:
	fy = 1
	fz = cT << (uint(fy) % 32)
	fA = fz | fy
	fB = 2
	cV = cU + cT<<(uint(fB)%32)
	fC = cV + 4
	fD = fz + fB
	if ak <= fD {
		goto p
	}
	if al == 0 {
		goto p
	}
	fE = cV + 8
	jv = *I(p.Add(a, base.MemoryEA(m, v(u(fE)), 0, 4)))
	jw = *I(p.Add(a, base.MemoryEA(m, v(u(cV+4)), 0, 4)))
	cW = jw
	fF = al
	cX = jv
bI:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 1))))
	if bf != bg {
		goto bJ
	}
	fG = 1
	fH = fF + -1
	if fH == 0 {
		goto p
	}
	cW = cW + fG
	fF = fH
	cX = cX + fG
	goto bI
o:
	if z != 0 {
		z = z + -1
		a4 = cS
		goto bm
	}
	goto bF
H:
	ab = fe
	ac = ff
	ad = a5
	af = fg
	ag = fh
	aa = ab
	cF = ac
	cG = ad
	ae = af
	bb = ag
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4))) = cF
	if cw < bb {
		fv = ae
		goto J
	}
	fi = 1
	fj = bb << (uint(fi) % 32)
	ah = fj | fi
	fk = 2
	s = b + ah<<(uint(fk)%32)
	fl = fj + fk
	if n <= fl {
		C = s
		cJ = ae
		ai = ah
		goto K
	}
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if cE != 0 {
		cL = s
		cM = fm
		cN = ae
		cO = ah
		goto q
	}
	jt = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	cH = fm
	fn = cD
	cI = jt
bK:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 1))))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 1))))
	if A != bc {
		goto bL
	}
	fo = 1
	fp = fn + -1
	if fp != 0 {
		cH = cH + fo
		fn = fp
		cI = cI + fo
		goto bK
	}
	C = s
	cJ = A
	ai = ah
K:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if cE != 0 {
		cL = C
		cM = bd
		cN = cJ
		cO = ai
		goto q
	}
	be = 0
bM:
	fs = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd+be)), 0, 1))))
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC+be)), 0, 1))))
	if fs != cK {
		goto bN
	}
	ft = be + 1
	if cD == ft {
		cL = C
		cM = bd
		cN = cK
		cO = ai
		goto q
	}
	be = ft
	goto bM
L:
	fe = e5
	cC = e6
	ff = e7
	fg = e8
	cD = 0
	fh = e9
	cE = 1
	goto H
bn:
	js = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	e5 = r
	e6 = js
	e7 = cy
	e8 = a4
	e9 = Y
	goto L
D:
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	if X != 0 {
		fa = a8
		cA = e3
		cB = e4
		fb = cz
		goto bq
	}
	e5 = a8
	e6 = e3
	e7 = e4
	e8 = e2
	e9 = cz
	goto L
bp:
	jr = base.B2i32(u(Z) < u(a7))
	if u(Z) < u(a7) {
		goto bO
	}
	e0 = Y
bP:
	if u(Z) < u(a7) {
		goto bQ
	}
	e1 = r
bR:
	a8 = e1
	e2 = Z
	cz = e0
	goto D
bO:
	e0 = eY
	goto bP
bQ:
	e1 = r + 4
	goto bR
E:
	fe = fa
	cC = cA
	ff = cB
	fg = ba
	cD = X
	fh = fb
	cE = 0
	goto H
bs:
	if u(ba) < u(fc) {
		cS = ba
		goto o
	}
	goto E
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = cC
	cS = fv
	goto o
bS:
	fv = aj
	goto J
M:
	if fu == 0 {
		ab = cP
		ac = cQ
		ad = aa
		af = aj
		ag = cR
		aa = ab
		cF = ac
		cG = ad
		ae = af
		bb = ag
		goto I
	}
	if aj&1 == 0 {
		ab = cP
		ac = cQ
		ad = aa
		af = aj
		ag = cR
		aa = ab
		cF = ac
		cG = ad
		ae = af
		bb = ag
		goto I
	}
	goto bS
q:
	cP = cL
	cQ = cM
	fu = 0
	aj = cN
	cR = cO
	goto M
bL:
	ju = base.B2i32(u(A) < u(bc))
	if u(A) < u(bc) {
		goto bT
	}
	fq = ah
bU:
	if u(A) < u(bc) {
		goto bV
	}
	fr = s
bW:
	C = fr
	cJ = A
	ai = fq
	goto K
bT:
	fq = fl
	goto bU
bV:
	fr = s + 4
	goto bW
bN:
	cP = C
	cQ = bd
	fu = 1
	aj = base.B2i32(u(fs) < u(cK))
	cR = ai
	goto M
bX:
	bh = fw + -4
	if k != bh {
		goto bY
	}
	*I(p.Add(a, u(k))) = fx
i:
	if 2 < ak {
		fw = bh
		ak = ak + -1
		goto bG
	}
	goto a
N:
	jy = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4))) = jy
	if cY <= i(u(ak+-2)>>1) {
		cT = cY
		cU = k
		goto bH
	}
	goto bX
p:
	cY = fA
	k = fC
	goto N
bJ:
	jx = base.B2i32(u(bf) < u(bg))
	if u(bf) < u(bg) {
		goto bZ
	}
	fI = fA
b0:
	if u(bf) < u(bg) {
		goto b1
	}
	fJ = fC
b2:
	cY = fI
	k = fJ
	goto N
bZ:
	fI = fD
	goto b0
b1:
	fJ = fE
	goto b2
bY:
	jz = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	*I(p.Add(a, u(k))) = jz
	*I(p.Add(a, u(bh))) = fx
	fK = 2
	fL = (k - b + 4) >> (uint(fK) % 32)
	if fL < fK {
		goto i
	}
	if al == 0 {
		goto i
	}
	fM = i(u(fL+-2) >> 1)
	fN = b + fM<<2
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(fN)), 0, 4)))
	cZ = *I(p.Add(a, u(k)))
	bi = 0
b3:
	fP = i(*B(p.Add(a, base.MemoryEA(m, v(u(fO+bi)), 0, 1))))
	fQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cZ+bi)), 0, 1))))
	if fP != fQ {
		goto b4
	}
	fR = bi + 1
	if al == fR {
		goto i
	}
	bi = fR
	goto b3
b4:
	if u(fQ) <= u(fP) {
		goto i
	}
	c1 = fM
	c2 = fO
	c3 = k
	c5 = fN
	c0 = c1
	fS = c2
	fT = c3
	c4 = c5
b5:
	*I(p.Add(a, base.MemoryEA(m, v(u(fT)), 0, 4))) = fS
	if c0 == 0 {
		goto O
	}
	fU = i(u(c0+-1) >> 1)
	fV = b + fU<<2
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(fV)), 0, 4)))
	bj = 0
b6:
	fX = i(*B(p.Add(a, base.MemoryEA(m, v(u(fW+bj)), 0, 1))))
	fY = i(*B(p.Add(a, base.MemoryEA(m, v(u(cZ+bj)), 0, 1))))
	if fX != fY {
		goto b7
	}
	fZ = bj + 1
	if al != fZ {
		bj = fZ
		goto b6
	}
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4))) = cZ
	goto i
b7:
	if u(fX) < u(fY) {
		c1 = fU
		c2 = fW
		c3 = c4
		c5 = fV
		c0 = c1
		fS = c2
		fT = c3
		c4 = c5
		goto b5
	}
	goto O
P:
	goto a
c:
	goto P
b8:
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bo = 0
b9:
	gd = i(*B(p.Add(a, base.MemoryEA(m, v(u(gc+bo)), 0, 1))))
	ge = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+bo)), 0, 1))))
	if gd != ge {
		goto ca
	}
	gf = bo + 1
	if E == gf {
		goto Q
	}
	bo = gf
	goto b9
y:
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bm = 0
cb:
	f4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f3+bm)), 0, 1))))
	f5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+bm)), 0, 1))))
	if f4 != f5 {
		goto cc
	}
	f6 = bm + 1
	if E == f6 {
		goto c
	}
	bm = f6
	goto cb
a2:
	if u(f0) < u(f1) {
		goto b8
	}
	goto y
cc:
	if u(f5) <= u(f4) {
		goto c
	}
	*I(p.Add(a, u(D))) = f3
	*I(p.Add(a, u(am))) = an
	f7 = *I(p.Add(a, u(b)))
	f8 = *I(p.Add(a, u(D)))
	bn = 0
cd:
	f9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f8+bn)), 0, 1))))
	ga = i(*B(p.Add(a, base.MemoryEA(m, v(u(f7+bn)), 0, 1))))
	if f9 != ga {
		goto ce
	}
	gb = bn + 1
	if E == gb {
		goto c
	}
	bn = gb
	goto cd
ce:
	if u(ga) <= u(f9) {
		goto c
	}
	*I(p.Add(a, u(b))) = f8
	*I(p.Add(a, u(D))) = f7
	goto P
R:
	*I(p.Add(a, u(am))) = bk
	goto c
Q:
	*I(p.Add(a, u(b))) = an
	*I(p.Add(a, u(D))) = bk
	gg = *I(p.Add(a, u(am)))
	bp = 0
cf:
	gh = i(*B(p.Add(a, base.MemoryEA(m, v(u(gg+bp)), 0, 1))))
	gi = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk+bp)), 0, 1))))
	if gh != gi {
		goto cg
	}
	gj = bp + 1
	if E == gj {
		goto c
	}
	bp = gj
	goto cf
ca:
	if u(ge) <= u(gd) {
		goto Q
	}
	*I(p.Add(a, u(b))) = gc
	goto R
cg:
	if u(gi) <= u(gh) {
		goto c
	}
	*I(p.Add(a, u(D))) = gg
	goto R
S:
	av = U + -1
	e = *I(p.Add(a, u(l2)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	hX = V & 1
	if hX != 0 {
		h7 = d
		goto T
	}
	hY = base.B2i32(e == 0)
	if e == 0 {
		iN = d
		goto w
	}
	jC = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	aw = 0
ch:
	hZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(jC+aw)), 0, 1))))
	h0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aw)), 0, 1))))
	if hZ != h0 {
		goto ci
	}
	h1 = aw + 1
	if e == h1 {
		goto U
	}
	aw = h1
	goto ch
aY:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if K == 0 {
		goto e
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bP = 0
cj:
	hD = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+bP)), 0, 1))))
	hE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO+bP)), 0, 1))))
	if hD != hE {
		goto ck
	}
	hF = bP + 1
	if K == hF {
		goto V
	}
	bP = hF
	goto cj
W:
	ap = b + 4
	h = d + -4
	G = *I(p.Add(a, u(l2)))
	if G == 0 {
		goto f
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bx = 0
cl:
	gF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+bx)), 0, 1))))
	gG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw+bx)), 0, 1))))
	if gF != gG {
		goto cm
	}
	gH = bx + 1
	if G == gH {
		goto X
	}
	bx = gH
	goto cl
b:
	goto W
cn:
	gx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bu = 0
co:
	gy = i(*B(p.Add(a, base.MemoryEA(m, v(u(gx+bu)), 0, 1))))
	gz = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+bu)), 0, 1))))
	if gy != gz {
		goto cp
	}
	gA = bu + 1
	if F == gA {
		goto Y
	}
	bu = gA
	goto co
x:
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bs = 0
cq:
	gp = i(*B(p.Add(a, base.MemoryEA(m, v(u(gn+bs)), 0, 1))))
	gq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+bs)), 0, 1))))
	if gp != gq {
		goto cr
	}
	gr = bs + 1
	if F == gr {
		goto b
	}
	bs = gr
	goto cq
a0:
	if u(gk) < u(gl) {
		goto cn
	}
	goto x
cr:
	if u(gq) <= u(gp) {
		goto b
	}
	*I(p.Add(a, u(d))) = gn
	*I(p.Add(a, u(g))) = ao
	gs = *I(p.Add(a, u(b)))
	gt = *I(p.Add(a, u(d)))
	bt = 0
cs:
	gu = i(*B(p.Add(a, base.MemoryEA(m, v(u(gt+bt)), 0, 1))))
	gv = i(*B(p.Add(a, base.MemoryEA(m, v(u(gs+bt)), 0, 1))))
	if gu != gv {
		goto ct
	}
	gw = bt + 1
	if F == gw {
		goto b
	}
	bt = gw
	goto cs
ct:
	if u(gv) <= u(gu) {
		goto b
	}
	*I(p.Add(a, u(b))) = gt
	*I(p.Add(a, u(d))) = gs
	goto W
Z:
	*I(p.Add(a, u(g))) = bq
	goto b
Y:
	*I(p.Add(a, u(b))) = ao
	*I(p.Add(a, u(d))) = bq
	gB = *I(p.Add(a, u(g)))
	bv = 0
cu:
	gC = i(*B(p.Add(a, base.MemoryEA(m, v(u(gB+bv)), 0, 1))))
	gD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq+bv)), 0, 1))))
	if gC != gD {
		goto cv
	}
	gE = bv + 1
	if F == gE {
		goto b
	}
	bv = gE
	goto cu
cp:
	if u(gz) <= u(gy) {
		goto Y
	}
	*I(p.Add(a, u(b))) = gx
	goto Z
cv:
	if u(gD) <= u(gC) {
		goto b
	}
	*I(p.Add(a, u(d))) = gB
	goto Z
aa:
	ar = b + 8
	j = d + 4
	H = *I(p.Add(a, u(l2)))
	if H == 0 {
		goto g
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	bD = 0
cw:
	gZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+bD)), 0, 1))))
	g0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC+bD)), 0, 1))))
	if gZ != g0 {
		goto cx
	}
	g1 = bD + 1
	if H == g1 {
		goto ab
	}
	bD = g1
	goto cw
f:
	goto aa
cy:
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bA = 0
cz:
	gS = i(*B(p.Add(a, base.MemoryEA(m, v(u(gR+bA)), 0, 1))))
	gT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+bA)), 0, 1))))
	if gS != gT {
		goto cA
	}
	gU = bA + 1
	if G == gU {
		goto ac
	}
	bA = gU
	goto cz
X:
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	by = 0
cB:
	gJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(gI+by)), 0, 1))))
	gK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+by)), 0, 1))))
	if gJ != gK {
		goto cC
	}
	gL = by + 1
	if G == gL {
		goto f
	}
	by = gL
	goto cB
cm:
	if u(gF) < u(gG) {
		goto cy
	}
	goto X
cC:
	if u(gK) <= u(gJ) {
		goto f
	}
	*I(p.Add(a, u(h))) = gI
	*I(p.Add(a, u(T))) = aq
	gM = *I(p.Add(a, u(ap)))
	gN = *I(p.Add(a, u(h)))
	bz = 0
cD:
	gO = i(*B(p.Add(a, base.MemoryEA(m, v(u(gN+bz)), 0, 1))))
	gP = i(*B(p.Add(a, base.MemoryEA(m, v(u(gM+bz)), 0, 1))))
	if gO != gP {
		goto cE
	}
	gQ = bz + 1
	if G == gQ {
		goto f
	}
	bz = gQ
	goto cD
cE:
	if u(gP) <= u(gO) {
		goto f
	}
	*I(p.Add(a, u(ap))) = gN
	*I(p.Add(a, u(h))) = gM
	goto aa
ad:
	*I(p.Add(a, u(T))) = bw
	goto f
ac:
	*I(p.Add(a, u(ap))) = aq
	*I(p.Add(a, u(h))) = bw
	gV = *I(p.Add(a, u(T)))
	bB = 0
cF:
	gW = i(*B(p.Add(a, base.MemoryEA(m, v(u(gV+bB)), 0, 1))))
	gX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw+bB)), 0, 1))))
	if gW != gX {
		goto cG
	}
	gY = bB + 1
	if G == gY {
		goto f
	}
	bB = gY
	goto cF
cA:
	if u(gT) <= u(gS) {
		goto ac
	}
	*I(p.Add(a, u(ap))) = gR
	goto ad
cG:
	if u(gX) <= u(gW) {
		goto f
	}
	*I(p.Add(a, u(h))) = gV
	goto ad
ae:
	J = *I(p.Add(a, u(l2)))
	if J == 0 {
		goto h
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bJ = 0
cH:
	hj = i(*B(p.Add(a, base.MemoryEA(m, v(u(at+bJ)), 0, 1))))
	hk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI+bJ)), 0, 1))))
	if hj != hk {
		goto cI
	}
	hl = bJ + 1
	if J == hl {
		goto af
	}
	bJ = hl
	goto cH
g:
	goto ae
cJ:
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bG = 0
cK:
	hc = i(*B(p.Add(a, base.MemoryEA(m, v(u(hb+bG)), 0, 1))))
	hd = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+bG)), 0, 1))))
	if hc != hd {
		goto cL
	}
	he = bG + 1
	if H == he {
		goto ag
	}
	bG = he
	goto cK
ab:
	g2 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bE = 0
cM:
	g3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g2+bE)), 0, 1))))
	g4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+bE)), 0, 1))))
	if g3 != g4 {
		goto cN
	}
	g5 = bE + 1
	if H == g5 {
		goto g
	}
	bE = g5
	goto cM
cx:
	if u(gZ) < u(g0) {
		goto cJ
	}
	goto ab
cN:
	if u(g4) <= u(g3) {
		goto g
	}
	*I(p.Add(a, u(j))) = g2
	*I(p.Add(a, u(S))) = as
	g6 = *I(p.Add(a, u(ar)))
	g7 = *I(p.Add(a, u(j)))
	bF = 0
cO:
	g8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g7+bF)), 0, 1))))
	g9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g6+bF)), 0, 1))))
	if g8 != g9 {
		goto cP
	}
	ha = bF + 1
	if H == ha {
		goto g
	}
	bF = ha
	goto cO
cP:
	if u(g9) <= u(g8) {
		goto g
	}
	*I(p.Add(a, u(ar))) = g7
	*I(p.Add(a, u(j))) = g6
	goto ae
ah:
	*I(p.Add(a, u(S))) = bC
	goto g
ag:
	*I(p.Add(a, u(ar))) = as
	*I(p.Add(a, u(j))) = bC
	hf = *I(p.Add(a, u(S)))
	bH = 0
cQ:
	hg = i(*B(p.Add(a, base.MemoryEA(m, v(u(hf+bH)), 0, 1))))
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC+bH)), 0, 1))))
	if hg != hh {
		goto cR
	}
	hi = bH + 1
	if H == hi {
		goto g
	}
	bH = hi
	goto cQ
cL:
	if u(hd) <= u(hc) {
		goto ag
	}
	*I(p.Add(a, u(ar))) = hb
	goto ah
cR:
	if u(hh) <= u(hg) {
		goto g
	}
	*I(p.Add(a, u(j))) = hf
	goto ah
ai:
	jA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	jB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(b))) = jB
	*I(p.Add(a, u(d))) = jA
	goto S
h:
	goto ai
cS:
	hv = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	bM = 0
cT:
	hw = i(*B(p.Add(a, base.MemoryEA(m, v(u(hv+bM)), 0, 1))))
	hx = i(*B(p.Add(a, base.MemoryEA(m, v(u(at+bM)), 0, 1))))
	if hw != hx {
		goto cU
	}
	hy = bM + 1
	if J == hy {
		goto aj
	}
	bM = hy
	goto cT
af:
	hm = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	bK = 0
cV:
	hn = i(*B(p.Add(a, base.MemoryEA(m, v(u(hm+bK)), 0, 1))))
	ho = i(*B(p.Add(a, base.MemoryEA(m, v(u(at+bK)), 0, 1))))
	if hn != ho {
		goto cW
	}
	hp = bK + 1
	if J == hp {
		goto h
	}
	bK = hp
	goto cV
cI:
	if u(hj) < u(hk) {
		goto cS
	}
	goto af
cW:
	if u(ho) <= u(hn) {
		goto h
	}
	*I(p.Add(a, u(d))) = hm
	*I(p.Add(a, u(j))) = at
	hq = *I(p.Add(a, u(h)))
	hr = *I(p.Add(a, u(d)))
	bL = 0
cX:
	hs = i(*B(p.Add(a, base.MemoryEA(m, v(u(hr+bL)), 0, 1))))
	ht = i(*B(p.Add(a, base.MemoryEA(m, v(u(hq+bL)), 0, 1))))
	if hs != ht {
		goto cY
	}
	hu = bL + 1
	if J == hu {
		goto h
	}
	bL = hu
	goto cX
cY:
	if u(ht) <= u(hs) {
		goto h
	}
	*I(p.Add(a, u(h))) = hr
	*I(p.Add(a, u(d))) = hq
	goto ai
ak:
	*I(p.Add(a, u(j))) = bI
	goto h
aj:
	*I(p.Add(a, u(h))) = at
	*I(p.Add(a, u(d))) = bI
	hz = *I(p.Add(a, u(j)))
	bN = 0
cZ:
	hA = i(*B(p.Add(a, base.MemoryEA(m, v(u(hz+bN)), 0, 1))))
	hB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI+bN)), 0, 1))))
	if hA != hB {
		goto c0
	}
	hC = bN + 1
	if J == hC {
		goto h
	}
	bN = hC
	goto cZ
cU:
	if u(hx) <= u(hw) {
		goto aj
	}
	*I(p.Add(a, u(h))) = hv
	goto ak
c0:
	if u(hB) <= u(hA) {
		goto h
	}
	*I(p.Add(a, u(d))) = hz
	goto ak
al:
	goto S
e:
	goto al
c1:
	hP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bS = 0
c2:
	hQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(hP+bS)), 0, 1))))
	hR = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+bS)), 0, 1))))
	if hQ != hR {
		goto c3
	}
	hS = bS + 1
	if K == hS {
		goto am
	}
	bS = hS
	goto c2
V:
	hG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bQ = 0
c4:
	hH = i(*B(p.Add(a, base.MemoryEA(m, v(u(hG+bQ)), 0, 1))))
	hI = i(*B(p.Add(a, base.MemoryEA(m, v(u(au+bQ)), 0, 1))))
	if hH != hI {
		goto c5
	}
	hJ = bQ + 1
	if K == hJ {
		goto e
	}
	bQ = hJ
	goto c4
ck:
	if u(hD) < u(hE) {
		goto c1
	}
	goto V
c5:
	if u(hI) <= u(hH) {
		goto e
	}
	*I(p.Add(a, u(b))) = hG
	*I(p.Add(a, u(g))) = au
	hK = *I(p.Add(a, u(d)))
	hL = *I(p.Add(a, u(b)))
	bR = 0
c6:
	hM = i(*B(p.Add(a, base.MemoryEA(m, v(u(hL+bR)), 0, 1))))
	hN = i(*B(p.Add(a, base.MemoryEA(m, v(u(hK+bR)), 0, 1))))
	if hM != hN {
		goto c7
	}
	hO = bR + 1
	if K == hO {
		goto e
	}
	bR = hO
	goto c6
c7:
	if u(hN) <= u(hM) {
		goto e
	}
	*I(p.Add(a, u(d))) = hL
	*I(p.Add(a, u(b))) = hK
	goto al
an:
	*I(p.Add(a, u(g))) = bO
	goto e
am:
	*I(p.Add(a, u(d))) = au
	*I(p.Add(a, u(b))) = bO
	hT = *I(p.Add(a, u(g)))
	bT = 0
c8:
	hU = i(*B(p.Add(a, base.MemoryEA(m, v(u(hT+bT)), 0, 1))))
	hV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO+bT)), 0, 1))))
	if hU != hV {
		goto c9
	}
	hW = bT + 1
	if K == hW {
		goto e
	}
	bT = hW
	goto c8
c3:
	if u(hR) <= u(hQ) {
		goto am
	}
	*I(p.Add(a, u(d))) = hP
	goto an
c9:
	if u(hV) <= u(hU) {
		goto e
	}
	*I(p.Add(a, u(b))) = hT
	goto an
T:
	h8 = h7
	L = b
da:
	N = L + 4
	h9 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if e != 0 {
		goto db
	}
	id = h8
	dd = b
dc:
	de = id
	bW = w
	ay = c
ao:
	if u(ay) <= u(N) {
		b3 = bW
		P = ay
		dm = dd
		goto r
	}
	bX = ay + -4
	ie = 0
	if e == ie {
		il = de
		im = bW
		goto ap
	}
	jG = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	df = f
	ig = e
	dg = jG
dd:
	ih = i(*B(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 1))))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 1))))
	if ih != bY {
		goto de
	}
	ii = 1
	ij = dg + ii
	ik = ig + -1
	if ik == 0 {
		il = ij
		im = bY
		goto ap
	}
	df = df + ii
	ig = ik
	dg = ij
	goto dd
U:
	jD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ax = 0
df:
	h2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+ax)), 0, 1))))
	h3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(jD+ax)), 0, 1))))
	if h2 != h3 {
		goto dg
	}
	c6 = ax + 1
	if e == c6 {
		iN = c6
		goto w
	}
	ax = c6
	goto df
ci:
	if u(hZ) < u(h0) {
		h7 = aw
		goto T
	}
	goto U
dg:
	if u(h3) <= u(h2) {
		iO = ax
		goto t
	}
	bU = b
aq:
	c7 = bU + 4
	jE = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	c8 = f
	h4 = e
	c9 = jE
dh:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 1))))
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 1))))
	jF = base.B2i32(bV == da)
	if jF == 0 {
		goto di
	}
	h5 = 1
	h6 = h4 + -1
	if h6 == 0 {
		db = bV
		goto ar
	}
	c8 = c8 + h5
	h4 = h6
	c9 = c9 + h5
	goto dh
dj:
	t = c7
	cb = db
	aD = 0
	goto n
ar:
	if bV == da {
		bU = c7
		goto aq
	}
	if db&1 == 0 {
		bU = c7
		goto aq
	}
	goto dj
di:
	db = base.B2i32(u(bV) < u(da))
	goto ar
r:
	if u(P) <= u(N) {
		b6 = b3
		l = dm
		goto as
	}
	jJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	dn = N
	ir = N
	is = b3
	do = P
	it = jJ
	iu = h9
dk:
	*I(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 4))) = it
	*I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4))) = iu
	az = ir
	iv = is
dl:
	b4 = az + 4
	iw = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if e != 0 {
		goto dm
	}
	dr = iv
	ds = dn
at:
	dt = dr
	du = do
au:
	iB = 0
	aB = du + -4
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if e == iB {
		iH = dv
		iI = dt
		goto av
	}
	dw = f
	iC = e
	dx = dv
dn:
	iD = i(*B(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 1))))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 1))))
	if iD != b5 {
		goto do
	}
	iE = 1
	iF = dx + iE
	iG = iC + -1
	if iG == 0 {
		iH = iF
		iI = b5
		goto av
	}
	dw = dw + iE
	iC = iG
	dx = iF
	goto dn
dp:
	dh = c
aw:
	b1 = dh + -4
	jH = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	di = f
	io = e
	dj = jH
dq:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 1))))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 1))))
	jI = base.B2i32(b2 == dk)
	if jI == 0 {
		goto dr
	}
	ip = 1
	iq = io + -1
	if iq == 0 {
		dl = b2
		goto ax
	}
	di = di + ip
	io = iq
	dj = dj + ip
	goto dq
ds:
	if b != L {
		goto dp
	}
	id = ic
	dd = L
	goto dc
db:
	O = 0
dt:
	ia = i(*B(p.Add(a, base.MemoryEA(m, v(u(h9+O)), 0, 1))))
	ib = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+O)), 0, 1))))
	if ia != ib {
		goto du
	}
	dc = O + 1
	if e == dc {
		ic = dc
		goto ay
	}
	O = dc
	goto dt
ay:
	goto ds
du:
	if u(ia) < u(ib) {
		h8 = O
		L = N
		goto da
	}
	ic = O
	goto ay
az:
	if in == 0 {
		de = bZ
		bW = b0
		ay = bX
		goto ao
	}
	if bZ&1 == 0 {
		de = bZ
		bW = b0
		ay = bX
		goto ao
	}
	b3 = b0
	P = bX
	dm = dd
	goto r
ap:
	in = ie
	bZ = il
	b0 = im
	goto az
de:
	in = 1
	bZ = base.B2i32(u(ih) < u(bY))
	b0 = bY
	goto az
dv:
	b3 = dl
	P = b1
	dm = L
	goto r
ax:
	if b2 == dk {
		dh = b1
		goto aw
	}
	if dl&1 == 0 {
		dh = b1
		goto aw
	}
	goto dv
dr:
	dl = base.B2i32(u(b2) < u(dk))
	goto ax
as:
	if b == l {
		goto dw
	}
	jK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(b))) = jK
dw:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = f
	if u(N) < u(P) {
		goto aA
	}
	iL = Fn16446(m, b, l, l2)
	a = m.M
	iM = l + 4
	jL = Fn16446(m, iM, c, l2)
	a = m.M
	if jL == 0 {
		goto dx
	}
	if iL == 0 {
		dN = b
		c = l
		dO = av
		dP = V
		dQ = b6
		goto aI
	}
	goto a
dy:
	b6 = aC
	l = ds
	goto as
dz:
	dr = aA
	ds = az
	goto at
dm:
	dp = f
	ix = e
	dq = iw
dA:
	iy = i(*B(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 1))))
	if iy != aA {
		goto dB
	}
	iz = 1
	iA = ix + -1
	if iA == 0 {
		dr = aA
		ds = az
		goto at
	}
	dp = dp + iz
	ix = iA
	dq = dq + iz
	goto dA
dB:
	if u(iy) < u(aA) {
		az = b4
		iv = aA
		goto dl
	}
	goto dz
dC:
	if u(b4) < u(aB) {
		dn = b4
		ir = b4
		is = aC
		do = aB
		it = dv
		iu = iw
		goto dk
	}
	goto dy
aB:
	if iJ == 0 {
		dt = aC
		du = aB
		goto au
	}
	if iK&1 == 0 {
		dt = aC
		du = aB
		goto au
	}
	goto dC
av:
	iJ = iB
	iK = iH
	aC = iI
	goto aB
do:
	iJ = 1
	iK = base.B2i32(u(iD) < u(b5))
	aC = b5
	goto aB
aA:
	Fn16418(m, b, l, l2, av, hX)
	a = m.M
	b = l + 4
	U = av
	V = 0
	w = b6
	goto m
dx:
	if iL != 0 {
		b = iM
		U = av
		w = b6
		goto m
	}
	goto aA
dD:
	t = Q
	cb = ca
	aD = hY
	goto n
aC:
	if iX == 0 {
		dy = Q
		dz = b9
		b7 = ca
		goto u
	}
	if b9&1 == 0 {
		dy = Q
		dz = b9
		b7 = ca
		goto u
	}
	goto dD
v:
	b9 = iV
	ca = iW
	iX = iP
	goto aC
aW:
	b9 = base.B2i32(u(iR) < u(b8))
	ca = b8
	iX = 1
	goto aC
k:
	if u(R) <= u(t) {
		dL = t
		jo = aG
		goto aD
	}
	jO = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	jP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	dE = t
	i4 = jP
	i5 = aG
	i6 = jO
	dF = R
dE:
	*I(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 4))) = i6
	*I(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 4))) = i4
	cc = dE
	dG = i5
aE:
	i7 = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	if aD != 0 {
		jd = f
		je = dG
		goto aF
	}
	dH = i7
	i8 = e
	dI = f
dF:
	i9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 1))))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 1))))
	if i9 != cd {
		goto dG
	}
	ja = 1
	jb = dI + ja
	jc = i8 + -1
	if jc == 0 {
		jd = jb
		je = cd
		goto aF
	}
	dH = dH + ja
	i8 = jc
	dI = jb
	goto dF
dH:
	aG = aF
	R = aE
	goto k
aU:
	if u(i1) < u(aF) {
		iY = aF
		iZ = aE
		goto aS
	}
	goto dH
aD:
	dM = dL + -4
	if b == dM {
		goto dI
	}
	jQ = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4)))
	*I(p.Add(a, u(b))) = jQ
dI:
	*I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4))) = f
	b = dL
	U = av
	V = 0
	w = jo
	goto m
dJ:
	dL = aH
	jo = cg
	goto aD
dK:
	jh = ce
	ji = dF
dL:
	cf = ji + -4
	jj = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	if aD != 0 {
		cg = jh
		goto s
	}
	dJ = jj
	jk = e
	dK = f
dM:
	jl = i(*B(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 1))))
	if jl != aI {
		goto dN
	}
	jm = 1
	jn = jk + -1
	if jn == 0 {
		cg = aI
		goto s
	}
	dJ = dJ + jm
	jk = jn
	dK = dK + jm
	goto dM
aG:
	aH = cc + 4
	if jg == 0 {
		cc = aH
		dG = ce
		goto aE
	}
	if jf&1 == 0 {
		cc = aH
		dG = ce
		goto aE
	}
	goto dK
aF:
	jf = jd
	ce = je
	jg = 0
	goto aG
dG:
	jf = base.B2i32(u(i9) < u(cd))
	ce = cd
	jg = 1
	goto aG
s:
	if u(aH) < u(cf) {
		dE = aH
		i4 = i7
		i5 = cg
		i6 = jj
		dF = cf
		goto dE
	}
	goto dJ
aH:
	cg = aI
	goto s
dN:
	if u(jl) < u(aI) {
		jh = aI
		ji = cf
		goto dL
	}
	goto aH
	goto aH
}
func Fn22539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bw, df, c, n, dg, ag, aR, bx, dh, di, dj, dk, dl, dm, dn, do i
	var z, by, dp, dq, bz, dr, ds, dt, bA, bB, du, dv, bC, aS, t, bD i
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, bE, dI, bF, dJ i
	var dK, bG, dL, dM, dN, q, bH, dO, bI, T, V, W, w, ah, X, A i
	var Y, C, dP, dQ, E, dR, bJ, bK, dS, dT, bL, G, dU, dV, dW, dX i
	var dY, dZ, d0, aT, d1, aU, aV, d2, bM, aW, d3, ai, d4, d5, bN, d6 i
	var d7, K, Z, aa, x, L, N, O, r, aX, d8, d9, ea, eb, aA, ec i
	var aY, aZ, ed, ee, a0, bO, y, a1, bP, ef, bQ, eg, eh, ei, ej, ek i
	var el, a2, a3, a4, bR, bS, bT, bU, bV, a5, bW, em, aB, aC, aD, aE i
	var aF, aG, bX, en, eo, a6, aH, bY, ep, e, a7, bZ, b0, eq, er, b1 i
	var b2, aI, es, a8, b3, b4, et, eu, b5, ev, ew, ex, ey, o, a9, b6 i
	var b7, aJ, b8, ba, ez, b9, eA, eB, ca, eC, eD, eE, eF, cb, cc, eG i
	var eH, bb, cd, ce, eI, eJ, cf, cg, aK, eK, bc, ch, ci, eL, eM, cj i
	var eN, eO, eP, eQ, eR, eS, eT, eU, ck, bd, cl, be, eV, eW, eX, eY i
	var eZ, bf, e0, cm, e1, e2, e3, e4, e5, bg, e6, cn, co, e7, e8, e9 i
	var fa, aL, fb, bh, fc, fd, fe, g, ff, fg, fh, bi, cp, cq, fi, fj i
	var fk, cr, aM, fl, bj, fm, fn, fo, h, fp, fq, fr, bk, cs, ct, fs i
	var ft, fu, cu, fv, fw, fx, fy, fz, cv, fA, fB, cw, s, fC, fD, cx i
	var fE, fF, fG, fH, fI, fJ, aj, ak, al, am, an, ao, ap, aq, ar, fK i
	var fL, fM, fN, fO, cy, fP, fQ, fR, cz, ab, fS, fT, fU, fV, fW, cA i
	var fX, fY, fZ, l, f0, f1, f2, ac, f3, f4, f5, bl, f6, f7, f8, f9 i
	var ga, cB, gb, gc, gd, cC i
	var cD, P, Q, R, cE, cF, cG, cH, bm, ge, cI, gf, cJ, gg, cK, gh d
	var gi, as, at, au, bn, av, aw, ax d
	var ad, gj, cL, gk, aN, cM, bo, cN, cO, gl, cP, cQ, cR, ay, gm, az j
	var gn, gp j
	var cS, gq, bp, cT, cU, gr, bq, cV, cW, cX, br, cY, cZ, ae, aO, c0 f
	var c1, c2, aP, c3, gs, bs, c4, c5, gt, bt, c6, c7, c8, bu, c9, da f
	var af, aQ, db, dc, dd, bv, gu, de f
	_, _, _, _, _, _, _, _ = ds, dM, dV, e9, fF, fI, f1, f4
	bw = 0
	df = m.G0
	c = df - 592
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 300, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = bw
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	cC = l0 + i(k[0])
	aR = l0 + 6936
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if bx == bw {
		goto o
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	if dh == 0 {
		goto o
	}
	Fn20658(m, c+48, aR, 1, 423872, 2)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto g
	}
o:
	if ag != 0 {
		goto G
	}
	z = 287493
d:
	by = 1
	dp = i(*B(p.Add(a, v(u(c))+48)))
	if dp&by == 0 {
		goto H
	}
	dq = *I(p.Add(a, v(u(c))+52))
	bz = 0
	Fn20661(m, dq, 293540, 383293, 5, bz, bz)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		ac = c
		goto e
	}
H:
	ds = Fn14572(m, c+48, 381747, z)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		ac = c
		goto e
	}
	bl = by
p:
	f6 = i(*B(p.Add(a, v(u(c))+48)))
	if f6&1 == 0 {
		goto I
	}
	f7 = *I(p.Add(a, v(u(c))+52))
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	f9 = i(*B(p.Add(a, v(u(c))+50)))
	ga = i(*B(p.Add(a, v(u(c))+49)))
	if ga != 0 {
		goto J
	}
	cB = 2
K:
	gb = i(*S(p.Add(a, base.MemoryEA(m, v(u(cB)), 10214465, 1))))
	Fn20663(m, f7, f8, f9, gb)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto L
	}
I:
	m.G0 = c + 592
	return bl
g:
	return 0
e:
	f3 = i(m.ExcTag)
	gp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = ac
	f4 = Fn10058(m, ac+48)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto g
	}
	{
		m.ExcTag = u(f3)
		m.ExcVals[0] = v(gp)
		m.ExcPending = 1
	}
	goto g
M:
	bA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = bA
	*J(p.Add(a, v(u(c))+32)) = 0
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	if bB == bA {
		goto q
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	if du == 0 {
		goto q
	}
	Fn20658(m, c+32, aR, 0, 141206, 128)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		ac = c
		goto e
	}
q:
	bC = *I(p.Add(a, v(u(ag))+264))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	if aS == 0 {
		goto r
	}
	t = aS
	bD = bC
N:
	if t == 0 {
		goto r
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 732, 4)))
	dy = m.T0[dx].(func(*base.Module, i) i)(m, t)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		l = c
		goto b
	}
	if dy == 1 {
		goto j
	}
	dA = *I(p.Add(a, u(t)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 732, 4)))
	dC = m.T0[dB].(func(*base.Module, i) i)(m, t)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		l = c
		goto b
	}
	if dC == 3 {
		goto j
	}
	dE = *I(p.Add(a, u(t)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 732, 4)))
	dG = m.T0[dF].(func(*base.Module, i) i)(m, t)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		l = c
		goto b
	}
	if dG == 5 {
		goto j
	}
	bE = bD + 4
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	t = dI
	bD = bE
	goto N
G:
	dj = *I(p.Add(a, v(u(l1))+4))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 456, 4)))
	if dk != 1 {
		z = 414610
		goto d
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 372, 4)))
	if dm == 0 {
		z = 35372
		goto d
	}
	if l3 == 3 {
		z = 349657
		goto d
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 448, 4)))
	if dn != 0 {
		z = 32082
		goto d
	}
	if l2 == 0 {
		z = 79468
		goto d
	}
	do = i(*B(p.Add(a, v(u(ag))+385)))
	if do != 1 {
		goto M
	}
	z = 96678
	goto d
O:
	bl = ab
	goto p
b:
	f0 = i(m.ExcTag)
	gn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	f1 = Fn10058(m, l+32)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		ac = l
		goto e
	}
	{
		m.ExcTag = u(f0)
		m.ExcVals[0] = v(gn)
		m.ExcPending = 1
	}
	ac = l
	goto e
f:
	fS = i(*B(p.Add(a, v(u(c))+32)))
	if fS&1 == 0 {
		bl = ab
		goto p
	}
	fT = *I(p.Add(a, v(u(c))+36))
	fU = *I(p.Add(a, v(u(c))+40))
	fV = i(*B(p.Add(a, v(u(c))+34)))
	fW = i(*B(p.Add(a, v(u(c))+33)))
	if fW != 0 {
		goto P
	}
	cA = 2
Q:
	fX = i(*S(p.Add(a, base.MemoryEA(m, v(u(cA)), 10214465, 1))))
	Fn20663(m, fT, fU, fV, fX)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto R
	}
	goto O
r:
	q = 0
	bH = base.B2i32(aS != q)
	dO = m.G1
	bI = dO + 384
	cD = d(0)
	P = d(1.7976931348623157e+308)
	Q = cD
	R = cD
	T = q
	V = q
	W = q
	w = q
	ah = q
	X = q
	A = q
	Y = q
	C = q
	ad = 0
S:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(dP) <= u(ah) {
		goto T
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(dQ+ah<<2)), 0, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 4)))
	bJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = bJ
	*J(p.Add(a, v(u(c))+16)) = 0
	bK = *I(p.Add(a, u(cC)))
	if bK == bJ {
		goto s
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	if dS == 0 {
		goto s
	}
	Fn20658(m, c+16, aR, 1, 0, 128)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto U
	}
s:
	bL = E * 112
	G = dR + bL
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 56, 4)))
	dV = Fn21535(m, c+16, 37170, dU)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *I(p.Add(a, u(l1)))
	dY = Fn20627(m, dX, E, 16)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY != 0 {
		goto V
	}
	s = 76798
c:
	fC = i(*B(p.Add(a, v(u(c))+16)))
	if fC&1 == 0 {
		goto W
	}
	fD = *I(p.Add(a, v(u(c))+20))
	cx = 0
	Fn20661(m, fD, 418215, 383293, 5, cx, cx)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
W:
	fF = Fn14572(m, c+16, 381747, s)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	aj = 1
	av = P
	aw = Q
	ax = R
	ak = T
	al = V
	am = W
	an = w
	ao = X
	ap = A
	aq = Y
	ar = C
	az = ad
h:
	fK = i(*B(p.Add(a, v(u(c))+16)))
	if fK&1 == 0 {
		goto X
	}
	fL = *I(p.Add(a, v(u(c))+20))
	fM = *I(p.Add(a, v(u(c))+24))
	fN = i(*B(p.Add(a, v(u(c))+18)))
	fO = i(*B(p.Add(a, v(u(c))+17)))
	if fO != 0 {
		goto Y
	}
	cy = 2
Z:
	fP = i(*S(p.Add(a, base.MemoryEA(m, v(u(cy)), 10214465, 1))))
	Fn20663(m, fL, fM, fN, fP)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto aa
	}
X:
	cz = 1
	if aj != 0 {
		P = av
		Q = aw
		R = ax
		T = ak
		V = al
		W = am
		w = an
		ah = ah + cz
		X = ao
		A = ap
		Y = aq
		C = ar
		ad = az
		goto S
	}
	ab = cz
	goto f
ab:
	bF = 1
	dJ = i(*B(p.Add(a, v(u(c))+48)))
	if dJ&bF == 0 {
		goto ac
	}
	dK = *I(p.Add(a, v(u(c))+52))
	bG = 0
	Fn20661(m, dK, 293540, 383293, 5, bG, bG)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		l = c
		goto b
	}
ac:
	dM = Fn14572(m, c+48, 381747, 96723)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		l = c
		goto b
	}
	ab = bF
	goto f
j:
	goto ab
a:
	fH = i(m.ExcTag)
	gm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fI = Fn10058(m, c+16)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		l = c
		goto b
	}
	{
		m.ExcTag = u(fH)
		m.ExcVals[0] = v(gm)
		m.ExcPending = 1
	}
	l = c
	goto b
T:
	if l5 != 0 {
		goto k
	}
	if C == 0 {
		goto k
	}
	aM = *I(p.Add(a, v(u(l1))+16))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	bj = *I(p.Add(a, v(u(aM))+4))
	if u(fl-bj) < 80 {
		goto ad
	}
	*I(p.Add(a, v(u(aM))+4)) = bj + 80
	h = bj
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = h
	if h == 0 {
		goto af
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4))) = u(ad)
	*I(p.Add(a, v(u(h))+20)) = W
	*I(p.Add(a, v(u(h))+16)) = A
	*I(p.Add(a, v(u(h))+8)) = V
	*I(p.Add(a, v(u(h))+4)) = T
	*I(p.Add(a, u(h))) = C
	*I(p.Add(a, v(u(h))+32)) = Y
	fp = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 14, 2))))
	*I(p.Add(a, v(u(h))+56)) = fp
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	if fq != 0 {
		goto ag
	}
	ct = 0
ah:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 1))) = b(bH)
	*I(p.Add(a, v(u(h))+68)) = X
	*I(p.Add(a, v(u(h))+64)) = ct
	*D(p.Add(a, v(u(h))+24)) = base.F64_add(Q, base.F64_add(R, P))
	fs = Fn22541(m, w, l1, h)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto ai
	}
	if fs != 0 {
		goto k
	}
	Fn22542(m, l6, c+80)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto aj
	}
k:
	cu = 0
	fv = i(*B(p.Add(a, v(u(c))+32)))
	if fv&1 == cu {
		ab = cu
		goto f
	}
	fw = *I(p.Add(a, v(u(c))+36))
	fx = *I(p.Add(a, v(u(c))+40))
	fy = i(*B(p.Add(a, v(u(c))+34)))
	fz = i(*B(p.Add(a, v(u(c))+33)))
	if fz != 0 {
		goto ak
	}
	cv = 2
al:
	fA = i(*S(p.Add(a, base.MemoryEA(m, v(u(cv)), 10214465, 1))))
	Fn20663(m, fw, fx, fy, fA)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto am
	}
	cw = 0
	*B(p.Add(a, v(u(c))+32)) = b(cw)
	ab = cw
	goto f
U:
	l = c
	goto b
V:
	d0 = *I(p.Add(a, v(u(G))+52))
	gj = *J(p.Add(a, v(u(n))+104))
	cL = j(1) << (uint(base.I64_extend_i32_u(E)) % 64)
	if base.B2i32(gj&cL == 0) != 0 {
		s = 286679
		goto c
	}
	aT = *I(p.Add(a, v(u(l1))+24))
	if aT != 0 {
		goto an
	}
	aW = 0
t:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d3+aW<<2)), 0, 4)))
	if ai != 0 {
		goto ao
	}
	s = 79468
	goto c
an:
	d1 = *I(p.Add(a, v(u(l1))+32))
	aU = d1
	aV = 0
ap:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if E == d2 {
		aW = aV
		goto t
	}
	bM = aV + 1
	if aT != bM {
		aU = aU + 4
		aV = bM
		goto ap
	}
	aW = aT
	goto t
ao:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d4)), 1394, 1))))
	if d5&1 != 0 {
		goto aq
	}
	bN = 12
ar:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(G+bN)), 0, 4)))
	d7 = *I(p.Add(a, v(u(G))+52))
	K = 0
	Z = K
	aa = d7
	x = K
	L = K
	N = K
	O = K
	r = K
	aX = K
as:
	if aa == d0+d6*24 {
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 0
	d8 = *I(p.Add(a, v(u(G))+52))
	d9 = base.I32_div_s(aa-d8, i(24))
	ea = Fn22659(m, d9, ai, c+80)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		goto au
	}
	s = 21661
	goto c
aq:
	bN = 16
	goto ar
at:
	if 2 <= u(Z) {
		goto av
	}
	s = 380713
	goto c
au:
	aA = *I(p.Add(a, v(u(c))+80))
	if aA == 0 {
		goto aw
	}
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if ec == 2 {
		goto ax
	}
	s = 423832
	goto c
i:
	Z = aB
	aa = aa + 24
	x = aC
	L = aD
	N = aE
	O = aF
	r = aG
	aX = aX + 1
	goto as
ax:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	switch Z {
	case 0:
		goto ay
	case 1:
		goto az
	default:
		aB = Z
		aC = x
		aD = L
		aE = N
		aF = O
		aG = r
		goto i
	}
aw:
	aB = Z | base.B2i32(Z&-3 == 0)
	aC = x
	aD = L
	aE = N
	aF = O
	aG = r
	goto i
az:
	em = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	if u(em) <= 1 {
		goto aA
	}
	s = 35050
	goto c
ay:
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 14, 2))))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 20, 4)))
	if ed == 0 {
		goto aB
	}
	ee = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	a0 = aY
aC:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 20, 4)))
	if bO != ee {
		a0 = bO
		goto aC
	}
	y = a0
aD:
	a1 = 12799
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if bP&1 != 0 {
		s = a1
		goto c
	}
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	if bP&4|ef&10 != 0 {
		s = a1
		goto c
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	eg = *I(p.Add(a, v(u(y))+8))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 12, 4)))
	if eh == 0 {
		goto u
	}
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 1))))
	if ei == 0 {
		goto u
	}
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 1))))
	if ek != 0 {
		goto aE
	}
u:
	el = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	a2 = 0
	if aZ == a2 {
		a5 = a2
		goto v
	}
	a3 = bQ
	a4 = el
	bR = aZ
aF:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	if bS != bT {
		goto aG
	}
	bU = 1
	bV = bR + -1
	if bV != 0 {
		a3 = a3 + bU
		a4 = a4 + bU
		bR = bV
		goto aF
	}
	a5 = a2
v:
	if a5 != 0 {
		s = a1
		goto c
	}
aE:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	if bW != 0 {
		y = bW
		goto aD
	}
aB:
	aB = 0
	aC = x
	aD = L + aZ
	aE = N + 1
	aF = O
	aG = r
	goto i
aG:
	a5 = bS - bT
	goto v
aA:
	aB = 2
	aC = aY
	aD = L
	aE = N
	aF = aa
	aG = aX + 1
	goto i
av:
	gk = *J(p.Add(a, v(u(n))+128))
	*J(p.Add(a, v(u(n))+128)) = gk | cL
	aN = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aN
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = aN
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = aN
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = aN
	*I(p.Add(a, v(u(c))+64)) = 8
	bX = 0
	*I(p.Add(a, v(u(c))+12)) = bX
	cM = Fn22523(m, l0, l1, ah, 1, ai, bX, l3, l4, c+64, c+12, c+80, c+11, c+10)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *I(p.Add(a, v(u(n))+4))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(eo)), 96, 8)))
	a6 = r + -2
	aH = r + -1
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 532, 4)))
	ep = *I(p.Add(a, v(u(n))+160))
	e = ep + bL
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if a7 == 0 {
		goto aH
	}
	cS = *F(p.Add(a, base.MemoryEA(m, v(u(a7+a6<<2)), 0, 4)))
	if base.F32_ne(cS, f(-1)) != 0 {
		bp = cS
		goto aI
	}
aH:
	bZ = *I(p.Add(a, v(u(e))+60))
	if bZ == 0 {
		goto w
	}
	b0 = a6 << 2
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+b0)), 0, 4)))
	if eq == 0 {
		goto w
	}
	gq = *F(p.Add(a, base.MemoryEA(m, v(u(a7+b0)), 0, 4)))
	bp = gq
aI:
	if base.F32_ne(bp, f(-1)) != 0 {
		aP = bp
		goto x
	}
	er = *I(p.Add(a, v(u(e))+60))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(er+a6<<2)), 0, 4)))
	if b1 != 0 {
		goto aJ
	}
	cT = f(-1)
aK:
	aP = cT
x:
	*J(p.Add(a, v(u(c))+72)) = 0
	ex = *I(p.Add(a, u(n)))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 364, 4)))
	*I(p.Add(a, v(u(c))+68)) = ey
	*I(p.Add(a, v(u(c))+64)) = c + 80
	o = c + 64
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	b6 = 7
	b7 = a9 + b6
	aJ = i(-2) << (uint(b7&b6) % 32)
	b8 = *I(p.Add(a, u(o)))
	if a9 != 0 {
		goto aL
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b8
aM:
	*I(p.Add(a, v(u(o))+8)) = 0
	*B(p.Add(a, v(u(o))+11)) = b(aJ)
l:
	ez = *I(p.Add(a, v(u(c))+68))
	b9 = i(u(ez+31)>>3) & 536870908
	if b9 == 0 {
		goto aN
	}
	eA = *I(p.Add(a, v(u(c))+64))
	base.MemoryFill(m, eA, i(0), b9)
aN:
	eB = *I(p.Add(a, v(u(c))+68))
	ca = i(u(eB+31)>>3) & 536870908
	if ca == 0 {
		goto aO
	}
	eC = *I(p.Add(a, v(u(c))+64))
	base.MemoryFill(m, eC, i(255), ca)
aO:
	eD = *I(p.Add(a, v(u(c))+64))
	eE = *I(p.Add(a, v(u(e))+52))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE+aH*24)), 0, 4)))
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(eF)), 104, 2))))
	cc = eD + i(u(cb)>>3)
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 1))))
	eH = eG & base.I32_rotl(i(-2), cb&7)
	*B(p.Add(a, u(cc))) = b(eH)
	bb = *I(p.Add(a, v(u(e))+88))
	if bb == 0 {
		goto aP
	}
	c3 = *F(p.Add(a, base.MemoryEA(m, v(u(bb+aH<<2)), 0, 4)))
	if base.F32_ne(c3, f(-1)) != 0 {
		bs = c3
		goto aQ
	}
aP:
	cd = *I(p.Add(a, v(u(e))+60))
	if cd == 0 {
		goto y
	}
	ce = aH << 2
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(cd+ce)), 0, 4)))
	if eI == 0 {
		goto y
	}
	gs = *F(p.Add(a, base.MemoryEA(m, v(u(bb+ce)), 0, 4)))
	bs = gs
aQ:
	if base.F32_ne(bs, f(-1)) != 0 {
		bv = bs
		goto z
	}
	eJ = *I(p.Add(a, v(u(e))+60))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(eJ+aH<<2)), 0, 4)))
	if cf != 0 {
		goto aR
	}
	c4 = f(-1)
aS:
	bv = c4
z:
	eP = base.I32_div_u_s(base.I32_trunc_sat_f32_u(aP), base.I32_trunc_sat_f32_u(bv))
	eQ = *I(p.Add(a, u(bI)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 220, 4)))
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(eR)), 48, 8)))
	cE = base.F64_convert_i32_u(eP)
	cF = d(1)
	if base.F64_gt(cE, cF) != 0 {
		goto aT
	}
	cG = cF
aU:
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(eS)), 164, 4)))
	gu = m.T0[eT].(func(*base.Module, i, i, j, j, i, d) f)(m, bY, eQ, gl, 0, c+64, cG)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	ck = *I(p.Add(a, v(u(n))+4))
	if cM == -1 {
		goto aV
	}
	cP = cM
aW:
	de = base.F32_convert_i64_u(cP)
	bd = 1
	cl = base.I32_trunc_sat_f32_u(base.F32_div(de, aP)) + bd
	if u(bd) < u(cl) {
		goto aX
	}
	be = bd
aY:
	cH = base.F64_convert_i32_u(be)
	cQ = base.I64_trunc_sat_f32_u(base.F32_mul(gu, de))
	cR = 1
	if v(cR) < v(cQ) {
		goto aZ
	}
	ay = cR
a0:
	bm = base.F64_convert_i64_u(ay)
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 80, 4)))
	m.T0[eW].(func(*base.Module, i, i, i, d, d))(m, c+80, ck, E, cH, bm)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if base.B2i32(bo == 0) == 0 {
		goto a1
	}
	cI = d(1)
a2:
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1812, 4)))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(eY)), 8, 4)))
	gf = *D(p.Add(a, base.MemoryEA(m, v(u(eZ)), 8, 8)))
	cJ = base.F64_mul(cI, gf)
	bf = 0
	e0 = i(*B(p.Add(a, v(u(c))+16)))
	if e0&1 == bf {
		bg = bf
		goto A
	}
	cm = Fn20668(m, c+16, 61619, cJ)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 1))))
	if e2 != 1 {
		bg = bf
		goto A
	}
	e3 = Fn20667(m, cm, 122750, base.I64_extend_i32_u(be))
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e3)), 0, 1))))
	bg = e5
A:
	gg = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	cK = base.F64_mul(cJ, cH)
	e6 = *I(p.Add(a, v(u(n))+1812))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(e6)), 8, 4)))
	gh = *D(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 8)))
	gi = *D(p.Add(a, base.MemoryEA(m, v(u(cn)), 8, 8)))
	as = base.F64_add(gg, base.F64_add(base.F64_add(base.F64_add(cK, cK), base.F64_mul(gh, bm)), base.F64_mul(gi, bm)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	au = *D(p.Add(a, v(u(c))+80))
	if bg&1 == 0 {
		goto B
	}
	co = Fn20667(m, c+16, 102480, ay)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 1))))
	if e8 != 1 {
		goto B
	}
	e9 = Fn20668(m, co, 61765, base.F64_add(base.F64_add(au, as), at))
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
B:
	if l5 == 0 {
		goto a3
	}
	aL = *I(p.Add(a, v(u(l1))+16))
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	bh = *I(p.Add(a, v(u(aL))+4))
	if u(fb-bh) < 80 {
		goto a4
	}
	*I(p.Add(a, v(u(aL))+4)) = bh + 80
	g = bh
a5:
	*I(p.Add(a, v(u(c))+80)) = g
	if g == 0 {
		goto a6
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4))) = u(ay)
	*I(p.Add(a, v(u(g))+20)) = r
	*I(p.Add(a, v(u(g))+16)) = O
	*I(p.Add(a, v(u(g))+8)) = N
	*I(p.Add(a, v(u(g))+4)) = L
	*I(p.Add(a, u(g))) = G
	*I(p.Add(a, v(u(g))+32)) = E
	ff = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 14, 2))))
	*I(p.Add(a, v(u(g))+56)) = ff
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if fg != 0 {
		goto a7
	}
	cq = 0
a8:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 1))) = b(bH)
	*I(p.Add(a, v(u(g))+68)) = ai
	*I(p.Add(a, v(u(g))+64)) = cq
	*D(p.Add(a, v(u(g))+24)) = base.F64_add(base.F64_add(au, as), at)
	fi = Fn22541(m, x, l1, g)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi != 0 {
		goto a9
	}
	Fn22542(m, l6, c+80)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
a9:
	aj = 1
	av = P
	aw = Q
	ax = R
	ak = T
	al = V
	am = W
	an = w
	ao = X
	ap = A
	aq = Y
	ar = C
	az = ad
	goto h
w:
	b2 = *I(p.Add(a, v(u(e))+12))
	aI = b2 + -1
	es = *I(p.Add(a, v(u(n))+4))
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(es)), 96, 8)))
	a8 = *I(p.Add(a, v(u(e))+88))
	if a8 == 0 {
		goto ba
	}
	cU = *F(p.Add(a, base.MemoryEA(m, v(u(a8+aI<<2)), 0, 4)))
	if base.F32_ne(cU, f(-1)) != 0 {
		bq = cU
		goto bb
	}
ba:
	b3 = *I(p.Add(a, v(u(e))+60))
	if b3 == 0 {
		goto C
	}
	b4 = aI << 2
	et = *I(p.Add(a, base.MemoryEA(m, v(u(b3+b4)), 0, 4)))
	if et == 0 {
		goto C
	}
	gr = *F(p.Add(a, base.MemoryEA(m, v(u(a8+b4)), 0, 4)))
	bq = gr
bb:
	if base.F32_ne(bq, f(-1)) != 0 {
		ae = bq
		goto m
	}
	eu = *I(p.Add(a, v(u(e))+60))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(eu+aI<<2)), 0, 4)))
	if b5 != 0 {
		goto bc
	}
	cV = f(-1)
bd:
	ae = cV
m:
	aO = base.F32_mul(base.F32_convert_i64_u(cN), f(0.01))
	if base.F32_lt(aO, ae) != 0 {
		c1 = ae
		goto D
	}
	if u(b2) < 2 {
		goto be
	}
	c2 = base.F32_sub(aO, base.F32_mul(base.F32_div(base.F32_convert_i32_u(r+-2), base.F32_convert_i32_u(aI)), base.F32_sub(aO, ae)))
bf:
	aP = c2
	goto x
aJ:
	cT = base.F32_convert_i32_u(b1)
	goto aK
C:
	ev = i(*B(p.Add(a, v(u(e))+8)))
	if ev&1 != 0 {
		ae = f(1)
		goto m
	}
	cW = f(1)
	cX = base.F32_div(base.F32_convert_i64_u(cN), f(10))
	if base.F32_lt(cX, cW) != 0 {
		goto bg
	}
	br = cX
bh:
	cY = f(10)
	if base.F32_lt(br, cY) != 0 {
		goto bi
	}
	cZ = cY
bj:
	ae = cZ
	goto m
bc:
	cV = base.F32_convert_i32_u(b5)
	goto bd
bg:
	br = cW
	goto bh
bi:
	cZ = br
	goto bj
D:
	c2 = c1
	goto bf
be:
	ew = i(*B(p.Add(a, v(u(e))+8)))
	if ew&1 != 0 {
		goto bk
	}
	c0 = aO
bl:
	c1 = c0
	goto D
bk:
	c0 = f(1)
	goto bl
aL:
	ba = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b8 + i(u(a9+31)>>(uint(ba)%32))&536870908 + -4
	switch i(u(b7)>>(uint(ba)%32)) & ba {
	default:
		goto aM
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
	}
	*I(p.Add(a, v(u(o))+8)) = -16777216
	*B(p.Add(a, v(u(o))+10)) = b(aJ)
	goto l
bn:
	*I(p.Add(a, v(u(o))+8)) = -256
	*B(p.Add(a, v(u(o))+9)) = b(aJ)
	goto l
bm:
	*I(p.Add(a, v(u(o))+8)) = -1
	*B(p.Add(a, v(u(o))+8)) = b(aJ)
	goto l
y:
	cg = *I(p.Add(a, v(u(e))+12))
	aK = cg + -1
	eK = *I(p.Add(a, v(u(n))+4))
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(eK)), 96, 8)))
	bc = *I(p.Add(a, v(u(e))+88))
	if bc == 0 {
		goto bo
	}
	c5 = *F(p.Add(a, base.MemoryEA(m, v(u(bc+aK<<2)), 0, 4)))
	if base.F32_ne(c5, f(-1)) != 0 {
		bt = c5
		goto bp
	}
bo:
	ch = *I(p.Add(a, v(u(e))+60))
	if ch == 0 {
		goto E
	}
	ci = aK << 2
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(ch+ci)), 0, 4)))
	if eL == 0 {
		goto E
	}
	gt = *F(p.Add(a, base.MemoryEA(m, v(u(bc+ci)), 0, 4)))
	bt = gt
bp:
	if base.F32_ne(bt, f(-1)) != 0 {
		af = bt
		goto n
	}
	eM = *I(p.Add(a, v(u(e))+60))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(eM+aK<<2)), 0, 4)))
	if cj != 0 {
		goto bq
	}
	c6 = f(-1)
br:
	af = c6
n:
	aQ = base.F32_mul(base.F32_convert_i64_u(cO), f(0.01))
	if base.F32_lt(aQ, af) != 0 {
		dc = af
		goto F
	}
	if u(cg) < 2 {
		goto bs
	}
	dd = base.F32_sub(aQ, base.F32_mul(base.F32_div(base.F32_convert_i32_u(r+-1), base.F32_convert_i32_u(aK)), base.F32_sub(aQ, af)))
bt:
	bv = dd
	goto z
aR:
	c4 = base.F32_convert_i32_u(cf)
	goto aS
E:
	eN = i(*B(p.Add(a, v(u(e))+8)))
	if eN&1 != 0 {
		af = f(1)
		goto n
	}
	c7 = f(1)
	c8 = base.F32_div(base.F32_convert_i64_u(cO), f(10))
	if base.F32_lt(c8, c7) != 0 {
		goto bu
	}
	bu = c8
bv:
	c9 = f(10)
	if base.F32_lt(bu, c9) != 0 {
		goto bw
	}
	da = c9
bx:
	af = da
	goto n
bq:
	c6 = base.F32_convert_i32_u(cj)
	goto br
bu:
	bu = c7
	goto bv
bw:
	da = bu
	goto bx
F:
	dd = dc
	goto bt
bs:
	eO = i(*B(p.Add(a, v(u(e))+8)))
	if eO&1 != 0 {
		goto by
	}
	db = aQ
bz:
	dc = db
	goto F
by:
	db = f(1)
	goto bz
aT:
	cG = cE
	goto aU
aV:
	cP = bo
	goto aW
aX:
	be = cl
	goto aY
aZ:
	ay = cQ
	goto a0
a1:
	ge = Fn11974(m, base.F64_convert_i64_u(bo))
	a = m.M
	cI = base.F64_ceil(ge)
	goto a2
a6:
	aj = 0
	av = P
	aw = Q
	ax = R
	ak = T
	al = V
	am = W
	an = w
	ao = X
	ap = A
	aq = Y
	ar = C
	az = ad
	goto h
a3:
	cr = 1
	bn = d(2.220446049250313e-16)
	if base.F64_gt(base.F64_add(base.F64_add(base.F64_sub(P, base.F64_mul(au, bn)), base.F64_sub(R, base.F64_mul(as, bn))), base.F64_sub(Q, base.F64_mul(at, bn))), base.F64_add(base.F64_add(au, as), at)) == 0 {
		aj = cr
		av = P
		aw = Q
		ax = R
		ak = T
		al = V
		am = W
		an = w
		ao = X
		ap = A
		aq = Y
		ar = C
		az = ad
		goto h
	}
	aj = cr
	av = au
	aw = at
	ax = as
	ak = L
	al = N
	am = r
	an = x
	ao = ai
	ap = O
	aq = E
	ar = G
	az = ay
	goto h
a4:
	fc = Fn52150(m, aL, 80)
	a = m.M
	fd = m.ExcPending
	if fd == 0 {
		g = fc
		goto a5
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fh = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	bi = x
bA:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 20, 4)))
	if cp != fh {
		bi = cp
		goto bA
	}
	cq = bi
	goto a8
af:
	ab = 1
	goto f
ad:
	fm = Fn52150(m, aM, 80)
	a = m.M
	fn = m.ExcPending
	if fn == 0 {
		h = fm
		goto ae
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fr = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	bk = w
bB:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 20, 4)))
	if cs != fr {
		bk = cs
		goto bB
	}
	ct = bk
	goto ah
ai:
	l = c
	goto b
aj:
	l = c
	goto b
am:
	l = c
	goto b
ak:
	cv = 3
	goto al
aa:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		l = c
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cy = 3
	goto Z
R:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		l = c
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cA = 3
	goto Q
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cB = 3
	goto K
}
func Fn23229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, cw, c, e, P, t, cx, ay, a7, a8, ag, cy, a9, az, cz, cA i
	var ba, bb, cB, cC, bc, bd, ah, aA, aB, be, A, bf, L, o, cD, g i
	var cE, cF, w, cG, bg, bh, ai, Q, cH, aC, aj, bi, cI, aD, aE, cJ i
	var aF, bj, cK, bk, cL, bl, cM, bm, bn, R, n, cN, aG, bo, cO, cP i
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, bp, c3, bq i
	var br, bs, c4, c5, N, bt, c6, c7, c8, c9, C, bu, da, D, T, O i
	var bv, bw, aH, db, bx, ak, by, dc, aI, dd, de, bz, bA, aJ, bB, df i
	var dg, dh, di, bC, aK, dj, bD, aL, U, d, x, dk, bE, dl, dm, dn i
	var do, dp, V, bF, dq, dr, ds, dt, du, dv, dw, dx, dy, W, dz, dA i
	var X, dB, dC, dD, aM, dE, dF, dG, aN, al, bG, aO, dH, bH, dI, bI i
	var bJ, dJ, dK, dL, dM, dN, dO, dP, bK, dQ, dR, dS, dT, dU, dV, dW i
	var dX, dY, dZ, d0, d1, bL, bM, d2, d3, d4, d5, d6, d7, d8, aP, d9 i
	var bN, ea, bO, eb, aQ, ec, bP, ed, ee, ef, eg, eh, ei, ej, ek, el i
	var aR, em, bQ, aS, aT, en, eo, ep, q, aU, eq, er, es, et, bR, eu i
	var bS, bT, ev, ew, ex, r, ey, am, ez, eA, eB, eC, eD, eE, aV, eF i
	var eG, aW, eH, eI, eJ, eK, y, eL, eM, eN, an, eO, bU, eP, bV, eQ i
	var eR, s, h, eS, eT, z, eU, bW, bX, E, Y, eV, aX, eW, eX, ao i
	var eY, bY, eZ, bZ, e0, ap, e1, b0, e2, b1, e3, e4, e5, b2, Z, l i
	var e6, b3, e7, e8, aY, b4, e9, b5, fa, b6, b7, b8, fb, fc, fd, fe i
	var ff, fg, fh, fi, fj, fk, fl, fm, b9, fn, G, ca, fo, aa, H, cb i
	var cc, aZ, fp, cd, aq, ce, fq, a0, fr, cf, fs, cg, a1, ft, fu, fv i
	var ch, ar, as, fw, ci, fx, ab, fy, fz, fA, fB, fC, at, cj, ac, au i
	var ck, fD, ad, av, cl, a2, a3, cm, cn, ae, fE, fF, a4, a5, fG, co i
	var a6, af, cp, fH, fI, fJ, aw, ax, cq, fK, fL, fM, fN, fO, fP, fQ i
	var fR, cr i
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 j
	var cs, ct, cu, cv f
	_, _, _, _, _, _, _, _, _, _, _, _ = cE, cU, dS, dU, dY, d0, d3, d5, eO, eS, eY, e1
	K = 0
	cw = m.G0
	c = cw - 656
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 29 < P {
		goto Q
	}
	switch P + -1 {
	case 0, 4, 5:
		goto j
	default:
		t = K
	case 3:
		goto p
	case 6:
		goto q
	}
c:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 972, 4)))
	switch cx + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		ay = t
	}
r:
	a7 = *I(p.Add(a, v(u(e))+68))
	if a7 == 0 {
		goto s
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 132, 4)))
	if a8 == 0 {
		goto s
	}
	ag = a8
T:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 436, 4)))
	if cy < 6 {
		goto U
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 624, 1))) = b(ay)
U:
	a9 = *I(p.Add(a, u(ag)))
	if a9 != 0 {
		ag = a9
		goto T
	}
s:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if az == 14814388 {
		goto t
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, v(u(l0))+156)) = cz
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	ba = cA + -1
	*I(p.Add(a, v(u(l0))+164)) = ba
	if ba != 0 {
		goto V
	}
	*I(p.Add(a, v(u(l0))+160)) = l0 + 156
V:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if bb == 0 {
		goto t
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1428, 4)))
	cC = *I(p.Add(a, v(u(e))+52))
	*I(p.Add(a, v(u(l0))+1428)) = cB | cC&67108863
	bc = *I(p.Add(a, v(u(e))+20))
	if bc == 0 {
		aJ = K
		goto u
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 4)))
	if bd == 0 {
		aJ = K
		goto u
	}
	ah = l0 + 348
	aA = l0 + 360
	aB = l0 + 364
	be = c + 52
	A = bd
	bf = K
W:
	L = A + 8
	o = Fn12247(m, ah, L)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+352))
	if g == 0 {
		R = bf
		goto f
	}
	cE = base.B2i32(1 < u(base.I32_popcnt(g)))
	if 1 < u(base.I32_popcnt(g)) {
		goto X
	}
	w = (g + -1) & o
v:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(cG+w<<2)), 0, 4)))
	if bg == 0 {
		R = w
		goto f
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	if bh == 0 {
		R = w
		goto f
	}
	ai = bh
Y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if Q == o {
		goto Z
	}
	if 1 < u(base.I32_popcnt(g)) {
		goto aa
	}
	aC = Q & (g + -1)
w:
	if aC == w {
		goto x
	}
	R = w
f:
	n = Fn23106(m, aB, 1, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = o
	aG = 0
	*I(p.Add(a, u(n))) = aG
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(aG)
	*I(p.Add(a, v(u(c))+52)) = aB
	*I(p.Add(a, v(u(c))+48)) = n
	bo = n + 8
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 19, 1))))
	if cO < aG {
		goto ab
	}
	fS = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 8))) = fS
	cr = 16
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(A+cr)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+cr)), 0, 4))) = cP
ac:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = c2
ad:
	cs = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4)))
	bp = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(bp)
	c3 = *I(p.Add(a, v(u(l0))+368))
	ct = base.F32_convert_i32_u(c3 + bp)
	if g == 0 {
		goto ae
	}
	if base.F32_lt(base.F32_mul(cs, base.F32_convert_i32_u(g)), ct) == 0 {
		D = g
		T = R
		goto k
	}
ae:
	bq = g<<1 | (base.B2i32(u(g) < 3) | base.B2i32(g&(g+-1) != 0))
	br = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ct, cs)))
	if u(br) < u(bq) {
		goto af
	}
	bs = br
ag:
	Fn23108(m, ah, bs)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto ah
	}
	C = *I(p.Add(a, v(u(l0))+352))
	bu = C + -1
	if C&bu != 0 {
		goto ai
	}
	D = C
	T = bu & o
k:
	O = *I(p.Add(a, v(u(c))+48))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bw = bv + T<<2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if aH != 0 {
		goto aj
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = db
	*I(p.Add(a, u(aA))) = O
	*I(p.Add(a, u(bw))) = aA
	bx = *I(p.Add(a, u(O)))
	if bx == 0 {
		goto y
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	by = D + -1
	if D&by != 0 {
		goto ak
	}
	aI = ak & by
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(bv+aI<<2)), 0, 4))) = O
y:
	de = *I(p.Add(a, v(u(l0))+368))
	*I(p.Add(a, v(u(l0))+368)) = de + 1
	bz = T
al:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bA != 0 {
		A = bA
		bf = bz
		goto W
	}
	aJ = aB
u:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB<<2)), 17905328, 1))))
	if df&1 == 0 {
		goto am
	}
	dg = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = dg | 4096
am:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if bB != 9 {
		goto an
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1026, 1))))
	if di != 0 {
		goto g
	}
an:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1372, 4)))
	if bC == 0 {
		goto ao
	}
	aK = bC
ap:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dj)), 28, 4))) = 0
	bD = *I(p.Add(a, u(aK)))
	if bD != 0 {
		aK = bD
		goto ap
	}
ao:
	aL = l0 + 1372
	U = l0 + 1360
	d = dh
	x = aJ
aq:
	if d == 0 {
		goto g
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	bE = 0
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if base.B2i32(dk != bE)&base.B2i32(dl == bE) != 0 {
		ab = x
		goto d
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1070, 1))))
	if dm&1 != 0 {
		ab = x
		goto d
	}
	dn = *I(p.Add(a, v(u(d))+120))
	if dn != 0 {
		ab = x
		goto d
	}
	do = *I(p.Add(a, v(u(d))+156))
	if do != 0 {
		ab = x
		goto d
	}
	dp = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	if V == dp {
		goto A
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	dq = *I(p.Add(a, v(u(d))+628))
	dr = *I(p.Add(a, v(u(d))+12))
	ds = *I(p.Add(a, v(u(d))+480))
	dt = *I(p.Add(a, v(u(d))+16))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 20, 4)))
	dw = m.T0[dv].(func(*base.Module, i, i, i, i, i, i) i)(m, V, base.B2i32(bF == 512)|base.B2i32(bF == 1024), base.B2i32(5 < dq), dr, ds, dt)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw != 0 {
		goto A
	}
	dy = *I(p.Add(a, v(u(d))+12))
	W = Fn11138(m, c+48, dy)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *I(p.Add(a, v(u(d))+16))
	X = Fn11138(m, c+28, dA)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto B
	}
	dC = *I(p.Add(a, u(V)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 16, 4)))
	aM = m.T0[dD].(func(*base.Module, i, i, i) i)(m, V, W, X)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto C
	}
	dF = *I(p.Add(a, v(u(l1))+1756))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 52, 4)))
	aN = 0
	al = -40
ar:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(k[1]))), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(k[2]))), 0, 4)))
	if aM < aO {
		goto D
	}
	if bG+aO <= aM {
		goto D
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	bH = 2
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(dH+(aM-aO)<<(uint(bH)%32)+aN<<(uint(bH)%32))), 0, 4)))
	bJ = dI
as:
	fW = *J(p.Add(a, v(u(d))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = fW
	*I(p.Add(a, u(c))) = bJ
	Fn52178(m, 3554, 0, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto C
	}
	fz = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	if -1 < fz {
		goto at
	}
	fA = *I(p.Add(a, u(X)))
	Fn9058(m, fA)
	a = m.M
at:
	fB = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	if -1 < fB {
		goto g
	}
	fC = *I(p.Add(a, u(W)))
	Fn9058(m, fC)
	a = m.M
g:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1404, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1408, 4))) = at
	cj = *I(p.Add(a, v(u(l0))+1372))
	if cj != 0 {
		goto au
	}
	aw = at
	ax = at
av:
	if ax == aw {
		goto aw
	}
	cq = 62 - base.I32_clz((ax-aw)>>2)<<1
ax:
	Fn23233(m, aw, ax, cq, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1092, 1))))
	if fL != 0 {
		goto ay
	}
	*I(p.Add(a, v(u(e))+1084)) = 0
	Fn25478(m, e)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *I(p.Add(a, v(u(e))+1084))
	Fn23201(m, fN)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+1084)) = 0
	fP = *I(p.Add(a, u(e)))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(fP)), 4, 4)))
	m.T0[fQ].(func(*base.Module, i))(m, e)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4))) = bb
t:
	m.G0 = c + 656
	return 0
q:
	t = 4
	goto c
p:
	t = 2
	goto c
j:
	t = 1
	goto c
Q:
	switch P + -30 {
	case 0:
		goto j
	case 1:
		t = K
		goto c
	case 2:
		goto az
	default:
	}
	if u(P+-40) < 2 {
		goto j
	}
	switch P + -74 {
	case 0:
		goto q
	case 1:
		goto p
	default:
		t = K
		goto c
	}
az:
	t = 7
	goto c
R:
	ay = t | 4
	goto r
S:
	ay = t | 2
	goto r
a:
	return 0
X:
	if u(o) < u(g) {
		w = o
		goto v
	}
	cF = base.I32_rem_u_s(o, g)
	w = cF
	goto v
aA:
	R = w
	goto f
x:
	bn = *I(p.Add(a, u(ai)))
	if bn != 0 {
		ai = bn
		goto Y
	}
	goto aA
Z:
	aj = ai + 8
	bi = 0
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 11, 1))))
	if aD < bi {
		goto aB
	}
	aE = aD
aC:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if aF < 0 {
		goto aD
	}
	bj = aF
aE:
	if aE != bj {
		bm = bi
		goto aF
	}
	cK = *I(p.Add(a, u(aj)))
	if aD < 0 {
		goto aG
	}
	bk = aj
aH:
	cL = *I(p.Add(a, u(L)))
	if aF < 0 {
		goto aI
	}
	bl = L
aJ:
	cM = Fn9463(m, bk, bl, aE)
	a = m.M
	bm = base.B2i32(cM == 0)
aF:
	if bm != 0 {
		bz = w
		goto al
	}
	goto x
aa:
	if u(Q) < u(g) {
		aC = Q
		goto w
	}
	cH = base.I32_rem_u_s(Q, g)
	aC = cH
	goto w
aB:
	aE = cI
	goto aC
aD:
	bj = cJ
	goto aE
aG:
	bk = cK
	goto aH
aI:
	bl = cL
	goto aJ
ab:
	cQ = *I(p.Add(a, v(u(A))+8))
	cR = *I(p.Add(a, v(u(A))+12))
	Fn7948(m, bo, cQ, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto aK
	}
	goto ac
l:
	cX = i(m.ExcTag)
	fU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 0
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 1))))
	if cY != 1 {
		goto aL
	}
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 19, 1))))
	if -1 < cZ {
		goto E
	}
	c0 = *I(p.Add(a, v(u(n))+8))
	c1 = *I(p.Add(a, v(u(n))+16))
	Fn9018(m, c0, c1&2147483647)
	a = m.M
E:
	Fn9058(m, n)
	a = m.M
aM:
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(fU)
		m.ExcPending = 1
	}
	goto a
aK:
	cT = i(m.ExcTag)
	fT = j(m.ExcVals[0])
	m.ExcPending = 0
	if cT != 0 {
		m.ExcPending = 1
		goto l
	}
	m.G0 = c
	cU = Fn9042(m, i(fT))
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto l
	}
	Fn9043(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto l
	}
	goto ad
aL:
	if n == 0 {
		goto aM
	}
	goto E
ah:
	c5 = i(m.ExcTag)
	fV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	bt = 0
	*I(p.Add(a, v(u(c))+48)) = bt
	if N == bt {
		goto F
	}
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 1))))
	if c6 != 1 {
		goto aN
	}
	c7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 19, 1))))
	if -1 < c7 {
		goto G
	}
	c8 = *I(p.Add(a, v(u(N))+8))
	c9 = *I(p.Add(a, v(u(N))+16))
	Fn9018(m, c8, c9&2147483647)
	a = m.M
G:
	Fn9058(m, N)
	a = m.M
F:
	{
		m.ExcTag = u(c5)
		m.ExcVals[0] = v(fV)
		m.ExcPending = 1
	}
	goto a
af:
	bs = bq
	goto ag
aN:
	if N == 0 {
		goto F
	}
	goto G
ai:
	if !(u(C) <= u(o)) {
		D = C
		T = o
		goto k
	}
	da = base.I32_rem_u_s(o, C)
	D = C
	T = da
	goto k
aj:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = dd
	*I(p.Add(a, u(aH))) = O
	goto y
ak:
	if u(ak) < u(D) {
		aI = ak
		goto z
	}
	dc = base.I32_rem_u_s(ak, D)
	aI = dc
	goto z
d:
	fy = *I(p.Add(a, v(u(d))+4))
	d = fy
	x = ab
	goto aq
A:
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(bK)
	*I(p.Add(a, v(u(c))+40)) = 579
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*I(p.Add(a, v(u(c))+32)) = bK
	*I(p.Add(a, v(u(c))+28)) = c + 48
	dQ = *I(p.Add(a, v(u(d))+12))
	dR = *I(p.Add(a, v(u(d))+480))
	dS = Fn28764(m, c+28, dQ, dR)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	dU = Fn9813(m, c+28, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	dW = *I(p.Add(a, v(u(d))+16))
	dX = *I(p.Add(a, v(u(d))+484))
	dY = Fn28764(m, c+28, dW, dX)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
	d0 = Fn9813(m, c+28, 0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	bL = *I(p.Add(a, v(u(d))+20))
	bM = *I(p.Add(a, v(u(c))+32))
	d2 = Fn9478(m, bL)
	a = m.M
	d3 = Fn28764(m, c+28, bL, d2)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	d5 = Fn9813(m, c+28, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	d7 = *I(p.Add(a, v(u(c))+28))
	d8 = *I(p.Add(a, v(u(c))+32))
	aP = Fn9782(m, c+632, d7, d8)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	bN = Fn23230(m, U, aP)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto m
	}
	if bN == 0 {
		goto aO
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 20, 4)))
	if bO != 0 {
		q = bO
		aU = 1
		goto H
	}
aO:
	eb = *I(p.Add(a, v(u(c))+28))
	aQ = Fn9782(m, c+16, eb, bM)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto m
	}
	bP = Fn23230(m, U, aQ)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto aP
	}
	if bP == 0 {
		goto I
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 20, 4)))
	if aR == 0 {
		goto I
	}
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 16, 1))))
	aS = aR
	aT = em
aQ:
	en = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < en {
		q = aS
		aU = aT
		goto H
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	ep = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, eo, ep&2147483647)
	a = m.M
	q = aS
	aU = aT
H:
	eq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 643, 1))))
	if -1 < eq {
		goto aR
	}
	er = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	es = *I(p.Add(a, v(u(c))+640))
	Fn9018(m, er, es&2147483647)
	a = m.M
aR:
	if aU&1 == 0 {
		goto aS
	}
	et = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	bR = *I(p.Add(a, v(u(d))+436))
	if bR <= et {
		goto aT
	}
	*I(p.Add(a, v(u(q))+20)) = bR
aT:
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	bS = eu + 1
	*I(p.Add(a, v(u(q))+28)) = bS
	bT = *I(p.Add(a, v(u(q))+24))
	if u(bS) <= u(bT) {
		goto aU
	}
	*I(p.Add(a, v(u(q))+24)) = bT + 1
aU:
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 1))))
	ew = i(*B(p.Add(a, v(u(d))+624)))
	ex = ev | ew
	*B(p.Add(a, v(u(q))+32)) = b(ex)
	ch = x
aV:
	ar = 1
	as = ch
n:
	fw = i(*B(p.Add(a, v(u(c))+44)))
	if fw != 1 {
		goto aW
	}
	ci = 0
	*I(p.Add(a, v(u(c))+40)) = ci
	*B(p.Add(a, v(u(c))+44)) = b(ci)
	fx = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, fx)
	a = m.M
aW:
	if ar == 0 {
		goto g
	}
	ab = as
	goto d
B:
	dN = i(m.ExcTag)
	fY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dO = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	if -1 < dO {
		goto aX
	}
	dP = *I(p.Add(a, u(W)))
	Fn9058(m, dP)
	a = m.M
aX:
	{
		m.ExcTag = u(dN)
		m.ExcVals[0] = v(fY)
		m.ExcPending = 1
	}
	goto a
C:
	dK = i(m.ExcTag)
	fX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dL = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	if -1 < dL {
		goto aY
	}
	dM = *I(p.Add(a, u(X)))
	Fn9058(m, dM)
	a = m.M
aY:
	{
		m.ExcTag = u(dK)
		m.ExcVals[0] = v(fX)
		m.ExcPending = 1
	}
	goto B
aZ:
	bJ = 433701
	goto as
D:
	bI = al + 4
	if bI != 0 {
		aN = bG + aN
		al = bI
		goto ar
	}
	goto aZ
J:
	ft = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ft {
		goto a0
	}
	fu = *I(p.Add(a, u(y)))
	fv = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, fu, fv&2147483647)
	a = m.M
a0:
	if cg == 0 {
		ar = am
		as = a1
		goto n
	}
	ch = a1
	goto aV
h:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	cc = cb + aa<<2
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	if aZ != 0 {
		goto a1
	}
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	*I(p.Add(a, u(l))) = fp
	*I(p.Add(a, u(aL))) = l
	*I(p.Add(a, u(cc))) = aL
	cd = *I(p.Add(a, u(l)))
	if cd == 0 {
		goto K
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 4, 4)))
	ce = H + -1
	if H&ce != 0 {
		goto a2
	}
	a0 = aq & ce
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(cb+a0<<2)), 0, 4))) = l
K:
	cf = 1
	fs = *I(p.Add(a, v(u(l0))+1380))
	*I(p.Add(a, v(u(l0))+1380)) = fs + cf
	cg = cf
	a1 = aa
	goto J
a3:
	G = *I(p.Add(a, v(u(l0))+1364))
	ca = G + -1
	if G&ca != 0 {
		goto a4
	}
	aa = ca & s
	H = G
	goto h
b:
	fl = i(m.ExcTag)
	f5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if fm != 1 {
		goto a5
	}
	b9 = 0
	*I(p.Add(a, v(u(c))+40)) = b9
	*B(p.Add(a, v(u(c))+44)) = b(b9)
	fn = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, fn)
	a = m.M
a5:
	{
		m.ExcTag = u(fl)
		m.ExcVals[0] = v(f5)
		m.ExcPending = 1
	}
	goto a
m:
	ei = i(m.ExcTag)
	f0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ej = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 643, 1))))
	if -1 < ej {
		goto a6
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	el = *I(p.Add(a, v(u(c))+640))
	Fn9018(m, ek, el&2147483647)
	a = m.M
a6:
	{
		m.ExcTag = u(ei)
		m.ExcVals[0] = v(f0)
		m.ExcPending = 1
	}
	goto b
aP:
	ee = i(m.ExcTag)
	fZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ef = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ef {
		goto a7
	}
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	eh = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, eg, eh&2147483647)
	a = m.M
a7:
	{
		m.ExcTag = u(ee)
		m.ExcVals[0] = v(fZ)
		m.ExcPending = 1
	}
	goto m
I:
	bQ = 0
	aS = bQ
	aT = bQ
	goto aQ
aS:
	r = Fn13441(m, l1+4, 36)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto b
	}
	am = 0
	if r == am {
		ar = am
		as = x
		goto n
	}
	ez = *I(p.Add(a, v(u(e))+4))
	if ez != 1 {
		goto o
	}
	eA = *I(p.Add(a, v(u(e))+8))
	if eA != d {
		goto o
	}
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4)))
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(eB)), 156, 1))))
	if eC&1 == 0 {
		goto o
	}
	eD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))) = b(eD)
	aV = bM
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aV
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	eG = *I(p.Add(a, v(u(c))+28))
	aW = Fn52157(m, eF, eG, aV)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto b
	}
	*I(p.Add(a, u(r))) = aW
	if aW == 0 {
		ar = am
		as = x
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4294967297
	f1 = *J(p.Add(a, v(u(d))+480))
	*J(p.Add(a, v(u(r))+8)) = f1
	eI = *I(p.Add(a, v(u(d))+436))
	*I(p.Add(a, v(u(r))+20)) = eI
	eJ = i(*B(p.Add(a, v(u(d))+624)))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 1))) = b(eJ)
	eK = *I(p.Add(a, v(u(r))+4))
	y = Fn9782(m, c+16, aW, eK)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+632)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 8))) = 4
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1384, 4)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	an = i(*S(p.Add(a, v(u(c))+27)))
	eO = base.B2i32(an < 0)
	if an < 0 {
		goto a9
	}
	bU = y
ba:
	eP = *I(p.Add(a, v(u(c))+20))
	if an < 0 {
		goto bb
	}
	bV = an
bc:
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1388, 4)))
	m.T0[eQ].(func(*base.Module, i, i, i, i, i))(m, eM, bU, bV, c+632, c+648)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(c))+632))
	h = *I(p.Add(a, v(u(l0))+1364))
	if h == 0 {
		Z = x
		goto i
	}
	eS = base.B2i32(1 < u(base.I32_popcnt(h)))
	if 1 < u(base.I32_popcnt(h)) {
		goto bd
	}
	z = (h + -1) & s
M:
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(eU+z<<2)), 0, 4)))
	if bW == 0 {
		Z = z
		goto i
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	if bX == 0 {
		Z = z
		goto i
	}
	E = bX
be:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if Y == s {
		goto bf
	}
	if 1 < u(base.I32_popcnt(h)) {
		goto bg
	}
	aX = Y & (h + -1)
N:
	if aX != z {
		Z = z
		goto i
	}
bh:
	b2 = *I(p.Add(a, u(E)))
	if b2 != 0 {
		E = b2
		goto be
	}
	Z = z
i:
	l = Fn52206(m, 24, 1040)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto e
	}
	if l != 0 {
		goto bi
	}
	b3 = Fn9036(m, 4)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4))) = 9706628
	Fn9040(m, b3, 9706744, 3542)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eE = *I(p.Add(a, v(u(c))+32))
	aV = eE
	goto a8
e:
	fh = i(m.ExcTag)
	f4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < fi {
		goto bj
	}
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	fk = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, fj, fk&2147483647)
	a = m.M
bj:
	{
		m.ExcTag = u(fh)
		m.ExcVals[0] = v(f4)
		m.ExcPending = 1
	}
	goto b
a9:
	bU = eN
	goto ba
bb:
	bV = eP
	goto bc
bd:
	if u(s) < u(h) {
		z = s
		goto M
	}
	eT = base.I32_rem_u_s(s, h)
	z = eT
	goto M
bf:
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1396, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 19, 1))))
	eY = base.B2i32(ao < 0)
	if ao < 0 {
		goto bk
	}
	bY = E + 8
bl:
	eZ = *I(p.Add(a, v(u(E))+12))
	if ao < 0 {
		goto bm
	}
	bZ = ao
bn:
	e0 = *I(p.Add(a, u(y)))
	ap = i(*S(p.Add(a, v(u(c))+27)))
	e1 = base.B2i32(ap < 0)
	if ap < 0 {
		goto bo
	}
	b0 = y
bp:
	e2 = *I(p.Add(a, v(u(c))+20))
	if ap < 0 {
		goto bq
	}
	b1 = ap
br:
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1400, 4)))
	e4 = m.T0[e3].(func(*base.Module, i, i, i, i, i) i)(m, eW, bY, bZ, b0, b1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto e
	}
	if e4 != 0 {
		goto bh
	}
	cg = 0
	a1 = z
	goto J
bg:
	if u(Y) < u(h) {
		aX = Y
		goto N
	}
	eV = base.I32_rem_u_s(Y, h)
	aX = eV
	goto N
bk:
	bY = eX
	goto bl
bm:
	bZ = eZ
	goto bn
bo:
	b0 = e0
	goto bp
bq:
	b1 = e2
	goto br
bi:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = s
	aY = 0
	*I(p.Add(a, u(l))) = aY
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = f2
	b4 = y + 8
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4))) = e9
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = r
	*J(p.Add(a, u(y))) = 0
	*I(p.Add(a, u(b4))) = aY
	*I(p.Add(a, v(u(c))+636)) = l0 + 1376
	cu = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 1392, 4)))
	b5 = 1
	*B(p.Add(a, v(u(c))+640)) = b(b5)
	fa = *I(p.Add(a, v(u(l0))+1380))
	cv = base.F32_convert_i32_u(fa + b5)
	if h == aY {
		goto bs
	}
	if base.F32_lt(base.F32_mul(cu, base.F32_convert_i32_u(h)), cv) == 0 {
		aa = Z
		H = h
		goto h
	}
bs:
	b6 = h<<1 | (base.B2i32(u(h) < 3) | base.B2i32(h&(h+-1) != 0))
	b7 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(cv, cu)))
	if u(b7) < u(b6) {
		goto bt
	}
	b8 = b7
bu:
	Fn23204(m, U, b8)
	a = m.M
	fb = m.ExcPending
	if fb == 0 {
		goto a3
	}
	fc = i(m.ExcTag)
	f3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 4))) = 0
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+636)), 4, 1))))
	if fd != 1 {
		goto O
	}
	fe = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 19, 1))))
	if -1 < fe {
		goto O
	}
	ff = *I(p.Add(a, v(u(l))+8))
	fg = *I(p.Add(a, v(u(l))+16))
	Fn9018(m, ff, fg&2147483647)
	a = m.M
O:
	Fn9058(m, l)
	a = m.M
	{
		m.ExcTag = u(fc)
		m.ExcVals[0] = v(f3)
		m.ExcPending = 1
	}
	goto e
bt:
	b8 = b6
	goto bu
a4:
	if !(u(G) <= u(s)) {
		aa = s
		H = G
		goto h
	}
	fo = base.I32_rem_u_s(s, G)
	aa = fo
	H = G
	goto h
a1:
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	*I(p.Add(a, u(l))) = fr
	*I(p.Add(a, u(aZ))) = l
	goto K
a2:
	if u(aq) < u(H) {
		a0 = aq
		goto L
	}
	fq = base.I32_rem_u_s(aq, H)
	a0 = fq
	goto L
au:
	ac = at
	au = cj
bv:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1412, 4)))
	if u(ck) <= u(ac) {
		goto bw
	}
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = fD
	af = ac + 4
P:
	*I(p.Add(a, v(u(l0))+1408)) = af
	cp = *I(p.Add(a, u(au)))
	if cp != 0 {
		ac = af
		au = cp
		goto bv
	}
	fJ = *I(p.Add(a, v(u(l0))+1404))
	aw = fJ
	ax = af
	goto av
bx:
	Fn9770(m)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn23232(m)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	ad = *I(p.Add(a, v(u(l0))+1404))
	av = ac - ad
	cl = av >> 2
	a2 = cl + 1
	if 1073741824 <= u(a2) {
		goto by
	}
	a3 = ck - ad
	cm = a3 >> 1
	if u(a2) < u(cm) {
		goto bz
	}
	cn = a2
bA:
	if u(a3) < 2147483644 {
		goto bB
	}
	ae = 1073741823
bC:
	if ae != 0 {
		goto bD
	}
	a4 = 0
bE:
	a5 = a4 + av
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4))) = fG
	co = a5 - cl<<2
	if av == 0 {
		goto bF
	}
	base.MemoryCopy(m, co, ad, av)
bF:
	*I(p.Add(a, v(u(l0))+1412)) = a4 + ae<<2
	a6 = a5 + 4
	*I(p.Add(a, v(u(l0))+1408)) = a6
	*I(p.Add(a, v(u(l0))+1404)) = co
	if ad == 0 {
		af = a6
		goto P
	}
	Fn9018(m, ad, a3)
	a = m.M
	af = a6
	goto P
bD:
	if 1073741824 <= u(ae) {
		goto bx
	}
	fE = Fn9012(m, ae<<2)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	a4 = fE
	goto bE
bz:
	cn = cm
	goto bA
bB:
	ae = cn
	goto bC
aw:
	cq = 0
	goto ax
}
func Fn25803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int64, l7 int32) int32 {
	a := m.M
	var G, bO, bP, c, bQ, l, bR, bS, aw, bT, ax, n, ay, X, az, t i
	var K, bU, bV, aA, aB, bW, aC, bX, w, aD, aE, Y, bY, bZ, b0, aF i
	var b1, b2, b3, b4, b5, aG, b6, b7, b8, C, aH, b9, ca, aI, aJ, aK i
	var g, Z, aa, cb, E, aL, cc, cd, ce, cf, cg, ab, ch, aM, ci, cj i
	var ck, L, cl, aN, cm, aO, cn, co, cp, cq, cr, cs, ct, ac, cu, aP i
	var aQ, cv, cw, cx, N, cy, aR, cz, aS, cA, cB, cC, cD, cE, cF, cG i
	var cH, cI, O, cJ, aT, cK, aU, cL, cM, cN, cO, cP, cQ, cR, cS, cT i
	var cU, cV, cW, cX, P, cY, ad, cZ, c0, c1, f, aV, c2, c3, c4, c5 i
	var c6, aW, aX, ae, F, af, ag, ah, c7, c8, aY, aZ, c9, Q, da, db i
	var dc, dd, de, df, ai, dg, a0, dh, di, a1, dj, dk, dl, dm, dn, do i
	var a2, dp, a3, e, a4, a5, dq, r, a6, x, aj, dr, ds, dt, du, dv i
	var a7, dw, a8, dx, dy, a9, dz, dA, dB, dC, ba, dD, ak, dE, dF, dG i
	var dH, dI, y, dJ, dK, bb, dL, dM, dN, dO, dP, dQ, bc, dR, dS, R i
	var dT, bd, dU, be, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, bf i
	var d6, d7, d8, d9, ea, eb, bg, ec, ed, T, ee, bh, ef, bi, eg, eh i
	var ei, ej, ek, el, em, en, eo, ep, eq, bj, er, bk, es, bl, et, al i
	var eu, ev, s, ew, ex, ey, ez, eA, eB, bm, bn, bo, eC, eD, eE, eF i
	var bp, eG, bq, am, eH, br, eI, bs, bt, eJ, bu, eK, eL, an, eM, eN i
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bv i
	var e3, e4, e5, o i
	var e6, V, e7, e8, ao, e9, fa, bw, ap, fb, fc, fd, bx, fe, ff, aq j
	var fg, fh, fi, fj, ar, fk, fl, fm, fn, fo, fp, by, as, at, fq, bz j
	var bA, bB, W, bC, fr, bD, bE, bF, fs, bG, bH, au, ft, bI j
	var k, q, bJ, bK, bL, av, fu, bM, bN, z, A d
	_, _, _, _, _, _, _, _, _, _, _ = cb, cl, cn, cy, cA, cJ, cL, dT, dV, ee, eg
	G = l2
	bO = l5
	bP = m.G0
	c = bP - 800
	m.G0 = c
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	l = bQ + l3*112
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	if bR&128 != 0 {
		o = 0
		goto b
	}
	bS = m.G1
	aw = bS + 384
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	e6 = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 1392, 8)))
	if e6&65536 == 0 {
		goto s
	}
	ax = 16
t:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+ax)), 0, 4)))
	if n == 0 {
		goto k
	}
	ay = 16
	if u(n) < u(ay) {
		goto u
	}
	X = ay
v:
	az = 0
	V = 0
	t = az
	K = az
w:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 288, 4)))
	aA = bV + G*48
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	if aB == 0 {
		ap = V
		g = t
		Z = K
		goto l
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	aC = bW + t*24
	bX = *I(p.Add(a, v(u(aA))+12))
	w = bX
	aD = aB << 4
x:
	aE = w + 4
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	e7 = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 64, 8)))
	if e7&(j(1)<<(uint(base.I64_extend_i32_u(l3))%64)) == 0 {
		goto h
	}
	bY = *I(p.Add(a, v(u(l0))+40))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 320, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+b0*80)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	b2 = *I(p.Add(a, u(Y)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 100, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, i) i)(m, Y, b1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto h
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 188, 4)))
	e8 = m.T0[b7].(func(*base.Module, i) j)(m, aG)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ao = e8 & 2305843009213693951
	if ao&l6 != ao {
		goto h
	}
	C = c + 288 + t<<5
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = aF
	aH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 1))) = b(aH)
	e9 = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*J(p.Add(a, v(u(C))+4)) = e9
	fa = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = fa
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 1))) = b(b9)
	bw = ao | V
	ca = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 14, 2))))
	aI = K + ca
	aJ = t + aH
	if aJ != X {
		V = bw
		t = aJ
		K = aI
		goto w
	}
	ap = bw
	g = X
	Z = aI
l:
	aa = 0
	if g == aa {
		o = aa
		goto b
	}
	if ap != l6 {
		o = aa
		goto b
	}
	cb = base.B2i32(u(n) <= u(g))
	if u(n) <= u(g) {
		goto m
	}
	E = 0
	aL = *I(p.Add(a, v(u(l1))+4))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 328, 4)))
	ce = m.T0[cd].(func(*base.Module, i, i, i, i) i)(m, aL, l3, E, E)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce&16 == 0 {
		goto m
	}
	cg = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 6936, 4)))
	if ab == 0 {
		o = E
		goto b
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ch == 0 {
		o = E
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 244, 4)))
	if aM == 0 {
		o = E
		goto b
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = n
	*I(p.Add(a, v(u(c))+84)) = g
	*I(p.Add(a, v(u(c))+80)) = ci
	Fn18676(m, c+120, 1559730, c+80)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	cl = base.B2i32(L < 0)
	if L < 0 {
		goto y
	}
	aN = c + 120
z:
	cm = *I(p.Add(a, v(u(c))+124))
	if L < 0 {
		goto A
	}
	aO = L
B:
	cn = Fn9639(m, aM+56, aN, aO)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto C
	}
	e3 = i(*S(p.Add(a, v(u(c))+131)))
	if -1 < e3 {
		goto k
	}
	e4 = *I(p.Add(a, v(u(c))+120))
	e5 = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, e4, e5&2147483647)
	a = m.M
k:
	o = 0
b:
	m.G0 = c + 800
	return o
s:
	ax = 12
	goto t
u:
	X = n
	goto v
D:
	ap = V
	g = t
	Z = K
	goto l
h:
	aK = aD + -16
	if aK != 0 {
		w = w + 16
		aD = aK
		goto x
	}
	goto D
a:
	return 0
m:
	ct = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 6936, 4)))
	if ac == 0 {
		goto d
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if cu == 0 {
		goto d
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 244, 4)))
	if aP == 0 {
		goto d
	}
	aQ = aP + 56
	if u(n) <= u(g) {
		goto E
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = n
	*I(p.Add(a, v(u(c))+52)) = g
	*I(p.Add(a, v(u(c))+48)) = cv
	Fn18676(m, c+120, 9330651, c+48)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	cy = base.B2i32(N < 0)
	if N < 0 {
		goto F
	}
	aR = c + 120
G:
	cz = *I(p.Add(a, v(u(c))+124))
	if N < 0 {
		goto H
	}
	aS = N
I:
	cA = Fn9639(m, aQ, aR, aS)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto J
	}
	cU = i(*S(p.Add(a, v(u(c))+131)))
	if -1 < cU {
		goto d
	}
	cV = *I(p.Add(a, v(u(c))+120))
	cW = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, cV, cW&2147483647)
	a = m.M
d:
	cX = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 12, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	ad = *I(p.Add(a, v(u(P))+4))
	if u(cY-ad) < 72 {
		goto K
	}
	*I(p.Add(a, v(u(P))+4)) = ad + 72
	f = ad
L:
	if f == 0 {
		goto M
	}
	aV = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4))) = aV
	*B(p.Add(a, v(u(f))+64)) = b(aV)
	bx = 0
	*J(p.Add(a, v(u(f))+56)) = bx
	*I(p.Add(a, v(u(f))+12)) = -1
	*J(p.Add(a, v(u(f))+4)) = bx
	c2 = 1
	*B(p.Add(a, u(f))) = b(c2)
	base.MemoryFill(m, f+16, i(0), i(36))
M:
	c3 = *I(p.Add(a, u(l0)))
	c4 = Fn26723(m, c3, g, Z, l3, f)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		goto N
	}
	o = 1
	goto b
C:
	cp = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	if -1 < cq {
		goto O
	}
	cr = *I(p.Add(a, v(u(c))+120))
	cs = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, cr, cs&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	goto a
y:
	aN = ck
	goto z
A:
	aO = cm
	goto B
E:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = cG
	Fn18676(m, c+120, 1559811, c+64)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	cJ = base.B2i32(O < 0)
	if O < 0 {
		goto P
	}
	aT = c + 120
Q:
	cK = *I(p.Add(a, v(u(c))+124))
	if O < 0 {
		goto R
	}
	aU = O
S:
	cL = Fn9639(m, aQ, aT, aU)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto T
	}
	cR = i(*S(p.Add(a, v(u(c))+131)))
	if -1 < cR {
		goto d
	}
	cS = *I(p.Add(a, v(u(c))+120))
	cT = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, cS, cT&2147483647)
	a = m.M
	goto d
J:
	cC = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	if -1 < cD {
		goto U
	}
	cE = *I(p.Add(a, v(u(c))+120))
	cF = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, cE, cF&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	goto a
F:
	aR = cx
	goto G
H:
	aS = cz
	goto I
T:
	cN = i(m.ExcTag)
	fd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	if -1 < cO {
		goto V
	}
	cP = *I(p.Add(a, v(u(c))+120))
	cQ = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, cP, cQ&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(fd)
		m.ExcPending = 1
	}
	goto a
P:
	aT = cI
	goto Q
R:
	aU = cK
	goto S
K:
	cZ = Fn52150(m, P, 72)
	a = m.M
	c0 = m.ExcPending
	if c0 == 0 {
		f = cZ
		goto L
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	aW = 1
	aX = 0
	ae = aW
	F = c + 304
	af = aX
	ag = c6
	ah = aX
W:
	c7 = *I(p.Add(a, u(l0)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(F+-8)), 0, 4)))
	aY = 0
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+-4)), 0, 1))))
	fe = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	Q = c9 + ah
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+21)), 0, 1))))
	db = Fn26724(m, c7, af, c8, aY, aZ, 0, fe, base.B2i32(da != aY), Q, ag, f)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		o = aW
		goto b
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 12, 4)))
	if de != 0 {
		goto X
	}
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1688, 1))))
	if df != 1 {
		ai = ae
		goto Y
	}
X:
	ai = aZ & ae
Y:
	dg = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+14)), 0, 2))))
	a0 = af + 1
	if g != a0 {
		ae = ai
		F = F + 32
		af = a0
		ag = ag + dg
		ah = ah + 24
		goto W
	}
	dh = *I(p.Add(a, v(u(l1))+4))
	ff = *J(p.Add(a, base.MemoryEA(m, v(u(dh)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 8))) = 1
	di = *I(p.Add(a, v(u(l0))+40))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 324, 4)))
	if 63 < u(a1) {
		goto Z
	}
	*J(p.Add(a, v(u(c))+272)) = 1
n:
	a3 = 0
	e = a3
	k = base.F64_convert_i64_u(ff)
	q = d(1)
aa:
	a4 = *I(p.Add(a, v(u(l0))+40))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 324, 4)))
	if u(a5) <= u(e) {
		goto ab
	}
	dq = *I(p.Add(a, v(u(a4))+320))
	r = dq + e*80
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	x = c + 288
	aj = 0
ac:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 80, 4)))
	du = m.T0[dt].(func(*base.Module, i, i, i) i)(m, a6, dr, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto ad
	}
	a7 = aj + -1
	if a3-g != a7 {
		x = x + 32
		aj = a7
		goto ac
	}
	z = k
	A = q
e:
	e = e + 1
	k = z
	q = A
	goto aa
Z:
	dj = *I(p.Add(a, u(l0)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 12, 4)))
	Fn19048(m, c+280, dk, a1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *I(p.Add(a, u(l0)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 12, 4)))
	do = *I(p.Add(a, v(u(l0))+40))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 324, 4)))
	*J(p.Add(a, v(u(c))+272)) = 1
	if u(a2) < 64 {
		goto n
	}
	Fn19048(m, c+272, dn, a2)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto n
c:
	bI = fi & 2305843009213693951
	if fj&bI == bI {
		goto ae
	}
	bN = base.F64_mul(q, bJ)
af:
	z = base.F64_mul(k, bJ)
	A = bN
	goto e
f:
	au = *J(p.Add(a, v(u(c))+272))
	if au&1 == 0 {
		goto ag
	}
	*J(p.Add(a, v(u(c))+272)) = au | j(1)<<(uint(base.I64_extend_i32_u(e+1))%64)
	goto c
ah:
	eX = i(*S(p.Add(a, v(u(c))+131)))
	if -1 < eX {
		goto ai
	}
	eY = *I(p.Add(a, v(u(c))+120))
	eZ = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, eY, eZ&2147483647)
	a = m.M
ai:
	e0 = i(*S(p.Add(a, v(u(c))+267)))
	if -1 < e0 {
		goto f
	}
	e1 = *I(p.Add(a, v(u(c))+256))
	e2 = *I(p.Add(a, v(u(c))+264))
	Fn9018(m, e1, e2&2147483647)
	a = m.M
	goto f
aj:
	eR = i(*S(p.Add(a, v(u(c))+131)))
	if -1 < eR {
		goto ak
	}
	eS = *I(p.Add(a, v(u(c))+120))
	eT = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, eS, eT&2147483647)
	a = m.M
ak:
	eU = i(*S(p.Add(a, v(u(c))+267)))
	if -1 < eU {
		goto c
	}
	eV = *I(p.Add(a, v(u(c))+256))
	eW = *I(p.Add(a, v(u(c))+264))
	Fn9018(m, eV, eW&2147483647)
	a = m.M
	goto c
o:
	o = base.B2i32(u(e) < u(a5))
	goto b
ab:
	eq = *I(p.Add(a, u(aw)))
	fp = *J(p.Add(a, base.MemoryEA(m, v(u(eq)), 1392, 8)))
	by = fp & 65536
	if by == 0 {
		goto al
	}
	bj = 8
am:
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+bj)), 0, 1))))
	if er&1 == 0 {
		goto i
	}
	if g != n {
		goto i
	}
	if by == 0 {
		goto an
	}
	bk = 8
ao:
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+bk)), 0, 1))))
	bl = 0
	if (base.B2i32(es&64 == bl)|ai)&1 == bl {
		goto i
	}
	if n == 1 {
		goto p
	}
	if base.F64_gt(k, d(1)) == 0 {
		goto p
	}
	et = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(et)
p:
	bK = d(1)
	if base.F64_gt(k, bK) != 0 {
		goto ap
	}
	bL = k
aq:
	al = 1
	av = bL
ar:
	eu = *I(p.Add(a, u(l0)))
	fu = Fn26287(m, eu, l1, l3, base.F64_ceil(av), d(1.7976931348623157e+308))
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	s = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+228)), 0, 2))) = h(s)
	*I(p.Add(a, v(u(c))+232)) = s
	*J(p.Add(a, v(u(c))+184)) = -4436860832214679552
	*J(p.Add(a, v(u(c))+176)) = -4616189618054758400
	*I(p.Add(a, v(u(c))+168)) = s
	as = 1
	*J(p.Add(a, v(u(c))+152)) = as
	*J(p.Add(a, v(u(c))+144)) = as
	*I(p.Add(a, v(u(c))+128)) = s
	ew = 255
	*B(p.Add(a, v(u(c))+123)) = b(ew)
	*H(p.Add(a, v(u(c))+121)) = h(s)
	*I(p.Add(a, v(u(c))+224)) = s
	*J(p.Add(a, v(u(c))+240)) = as
	if al == s {
		goto as
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 36, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey+l7*40)), 32, 4)))
	bn = ez
	bo = 6
at:
	at = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = at
	*I(p.Add(a, v(u(c))+220)) = f
	*B(p.Add(a, v(u(c))+120)) = b(bo)
	*D(p.Add(a, v(u(c))+208)) = fu
	*D(p.Add(a, v(u(c))+136)) = av
	*I(p.Add(a, v(u(c))+124)) = bn
	eC = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(c))+216)) = l1
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	fq = *J(p.Add(a, base.MemoryEA(m, v(u(eD)), 48, 8)))
	bz = l6 & (fq ^ -1)
	bA = bz & j(-9223372036854775807-1)
	bB = bz & 9223372036854775807
	if bB == at {
		bF = bA
		goto au
	}
	W = bB
	bC = bA
av:
	fr = j(*U(p.Add(a, base.MemoryEA(m, v(u(eC+40+base.I32_wrap_i64(base.I64_ctz(W))<<2)), 0, 4))))
	bD = j(1)<<(uint(fr)%64) | bC
	bE = (W + -1) & W
	if bE != 0 {
		W = bE
		bC = bD
		goto av
	}
	bF = bD
au:
	if base.F64_ge(l4, d(0)) != 0 {
		goto aw
	}
	bM = l4
ax:
	*J(p.Add(a, v(u(c))+160)) = bF
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	if j(v(fs)>>(uint(base.I64_extend_i32_u(G))%64))&1 == 0 {
		goto g
	}
	*B(p.Add(a, v(u(c))+123)) = b(G)
	if al != 0 {
		goto g
	}
	eE = *I(p.Add(a, u(l0)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 1024, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 4, 4)))
	if bp == 75 {
		goto ay
	}
	if bp != 4 {
		goto g
	}
ay:
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	bq = l1 + 276
	am = l3
az:
	eH = *I(p.Add(a, v(u(l1))+280))
	br = i(u(eH+31)>>3) & 536870908
	if br == 0 {
		goto aA
	}
	eI = *I(p.Add(a, v(u(l1))+276))
	base.MemoryFill(m, eI, i(0), br)
aA:
	bs = 0
	Fn28158(m, l1, am, bq, bs)
	a = m.M
	bt = Fn52162(m, bq, eG)
	a = m.M
	eJ = *I(p.Add(a, v(u(l1))+280))
	bu = i(u(eJ+31)>>3) & 536870908
	if bu == bs {
		goto aB
	}
	eK = *I(p.Add(a, v(u(l1))+276))
	base.MemoryFill(m, eK, i(0), bu)
aB:
	if bt != 0 {
		goto j
	}
	eL = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 444, 4)))
	if am == an {
		goto j
	}
	if 63 < u(an) {
		goto j
	}
	eM = *I(p.Add(a, v(u(l1))+4))
	eN = i(*B(p.Add(a, base.MemoryEA(m, v(u(eM)), 17, 1))))
	if eN&128 != 0 {
		am = an
		goto az
	}
j:
	if bt == 0 {
		goto g
	}
	eO = 255
	*B(p.Add(a, v(u(c))+123)) = b(eO)
g:
	bG = *J(p.Add(a, v(u(c))+280))
	*J(p.Add(a, v(u(c))+112)) = bG
	bH = *J(p.Add(a, v(u(c))+272))
	*J(p.Add(a, v(u(c))+104)) = bH
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	*J(p.Add(a, v(u(c))+40)) = bG
	*J(p.Add(a, v(u(c))+32)) = bH
	Fn25843(m, l0, G, c+40, c+32, bM, eP, c+120)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto o
ad:
	if aj == 1 {
		z = k
		A = q
		goto e
	}
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 1))))
	if dw != 1 {
		goto aC
	}
	aq = *J(p.Add(a, v(u(c))+280))
	if aq&1 == 0 {
		goto aD
	}
	*J(p.Add(a, v(u(c))+280)) = aq | j(1)<<(uint(base.I64_extend_i32_u(e+1))%64)
	z = k
	A = q
	goto e
aC:
	dx = *I(p.Add(a, v(u(l0))+40))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 332, 4)))
	if u(dy) <= u(e) {
		goto aE
	}
	fh = *J(p.Add(a, v(u(r))+16))
	if base.I64_popcnt(fh) != 1 {
		z = k
		A = q
		goto e
	}
aE:
	a9 = *I(p.Add(a, u(r)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 188, 4)))
	fi = m.T0[dA].(func(*base.Module, i) j)(m, a9)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	fj = *J(p.Add(a, base.MemoryEA(m, v(u(dC)), 48, 8)))
	bJ = *D(p.Add(a, v(u(r))+24))
	ar = *J(p.Add(a, v(u(c))+280))
	if ar&1 == 0 {
		goto aF
	}
	*J(p.Add(a, v(u(c))+280)) = ar | j(1)<<(uint(base.I64_extend_i32_u(e+1))%64)
aG:
	dD = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x+4)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 4)))
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+24)), 0, 1))))
	dG = Fn25728(m, dD, ak, dE, dF, c+271)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto o
	}
	dI = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 6936, 4)))
	dJ = i(*B(p.Add(a, v(u(c))+271)))
	if dJ != 1 {
		goto aH
	}
	if y == 0 {
		goto f
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if dK == 0 {
		goto f
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 244, 4)))
	if bb == 0 {
		goto f
	}
	dL = *I(p.Add(a, u(r)))
	Fn13480(m, c+256, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	dO = *I(p.Add(a, v(u(c))+256))
	dP = i(*S(p.Add(a, v(u(c))+267)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	*I(p.Add(a, v(u(c))+8)) = dQ
	*I(p.Add(a, v(u(c))+4)) = dN
	if dP < 0 {
		goto aI
	}
	bc = c + 256
aJ:
	*I(p.Add(a, u(c))) = bc
	Fn18676(m, c+120, 1561405, c)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto q
	}
	dS = *I(p.Add(a, v(u(c))+120))
	R = i(*S(p.Add(a, v(u(c))+131)))
	dT = base.B2i32(R < 0)
	if R < 0 {
		goto aK
	}
	bd = c + 120
aL:
	dU = *I(p.Add(a, v(u(c))+124))
	if R < 0 {
		goto aM
	}
	be = R
aN:
	dV = Fn9639(m, bb+56, bd, be)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto aO
	}
	goto ah
aD:
	a8 = base.I32_wrap_i64(aq) + i(u(e)>>3)&536870904
	fg = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 8)))
	*J(p.Add(a, v(u(a8))+8)) = fg | j(1)<<(uint(base.I64_extend_i32_u(e&63))%64)
	z = k
	A = q
	goto e
aF:
	ba = base.I32_wrap_i64(ar) + i(u(e)>>3)&536870904
	fk = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 8)))
	*J(p.Add(a, v(u(ba))+8)) = fk | j(1)<<(uint(base.I64_extend_i32_u(e&63))%64)
	goto aG
aH:
	if y == 0 {
		goto c
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if d5 == 0 {
		goto c
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 244, 4)))
	if bf == 0 {
		goto c
	}
	d6 = *I(p.Add(a, u(r)))
	Fn13480(m, c+256, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 4)))
	d9 = *I(p.Add(a, v(u(c))+256))
	ea = i(*S(p.Add(a, v(u(c))+267)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	*I(p.Add(a, v(u(c))+24)) = eb
	*I(p.Add(a, v(u(c))+20)) = d8
	if ea < 0 {
		goto aP
	}
	bg = c + 256
aQ:
	*I(p.Add(a, v(u(c))+16)) = bg
	Fn18676(m, c+120, 1570330, c+16)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto r
	}
	ed = *I(p.Add(a, v(u(c))+120))
	T = i(*S(p.Add(a, v(u(c))+131)))
	ee = base.B2i32(T < 0)
	if T < 0 {
		goto aR
	}
	bh = c + 120
aS:
	ef = *I(p.Add(a, v(u(c))+124))
	if T < 0 {
		goto aT
	}
	bi = T
aU:
	eg = Fn9639(m, bf+56, bh, bi)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto aV
	}
	goto aj
aI:
	bc = dO
	goto aJ
q:
	d1 = i(m.ExcTag)
	fm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 267, 1))))
	if -1 < d2 {
		goto aW
	}
	d3 = *I(p.Add(a, v(u(c))+256))
	d4 = *I(p.Add(a, v(u(c))+264))
	Fn9018(m, d3, d4&2147483647)
	a = m.M
aW:
	{
		m.ExcTag = u(d1)
		m.ExcVals[0] = v(fm)
		m.ExcPending = 1
	}
	goto a
aO:
	dX = i(m.ExcTag)
	fl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	if -1 < dY {
		goto aX
	}
	dZ = *I(p.Add(a, v(u(c))+120))
	d0 = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, dZ, d0&2147483647)
	a = m.M
aX:
	{
		m.ExcTag = u(dX)
		m.ExcVals[0] = v(fl)
		m.ExcPending = 1
	}
	goto q
aK:
	bd = dS
	goto aL
aM:
	be = dU
	goto aN
aP:
	bg = d9
	goto aQ
r:
	em = i(m.ExcTag)
	fo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	en = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 267, 1))))
	if -1 < en {
		goto aY
	}
	eo = *I(p.Add(a, v(u(c))+256))
	ep = *I(p.Add(a, v(u(c))+264))
	Fn9018(m, eo, ep&2147483647)
	a = m.M
aY:
	{
		m.ExcTag = u(em)
		m.ExcVals[0] = v(fo)
		m.ExcPending = 1
	}
	goto a
aV:
	ei = i(m.ExcTag)
	fn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ej = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 131, 1))))
	if -1 < ej {
		goto aZ
	}
	ek = *I(p.Add(a, v(u(c))+120))
	el = *I(p.Add(a, v(u(c))+128))
	Fn9018(m, ek, el&2147483647)
	a = m.M
aZ:
	{
		m.ExcTag = u(ei)
		m.ExcVals[0] = v(fn)
		m.ExcPending = 1
	}
	goto r
aR:
	bh = ed
	goto aS
aT:
	bi = ef
	goto aU
i:
	al = 0
	av = k
	goto ar
al:
	bj = 4
	goto am
an:
	bk = 4
	goto ao
ap:
	bL = bK
	goto aq
as:
	*B(p.Add(a, v(u(c))+225)) = b(bO)
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 36, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(eB+l7*40)), 32, 4)))
	*B(p.Add(a, v(u(c))+224)) = b(base.B2i32(bm != 0))
	bn = bm
	bo = 4
	goto at
aw:
	bM = base.F64_mul(l4, q)
	goto ax
ag:
	bv = base.I32_wrap_i64(au) + i(u(e)>>3)&536870904
	ft = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 8)))
	*J(p.Add(a, v(u(bv))+8)) = ft | j(1)<<(uint(base.I64_extend_i32_u(e&63))%64)
	goto c
ae:
	bN = q
	goto af
}
func Fn45846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cv, c, e, cw, cx, cy, cz, w, cA, cB, a1, cC, cD, Y, cE, x i
	var cF, cG, cH, a2, cI, a3, cJ, a4, cK, cL, cM, a5, cN, cO, Z, r i
	var a6, aa, cP, G, a7, cQ, a8, cR, cS, y, cT, cU, cV, a9, ba, cW i
	var cX, cY, z, cZ, K, c0, ab, c1, c2, c3, c4, c5, bb, n, c6, ac i
	var c7, A, c8, c9, da, bc, db, dc, bd, dd, de, df, dg, dh, be, di i
	var dj, dk, dl, dm, dn, bf, do, dp, dq, dr, ds, dt, du, C, L, dv i
	var dw, dx, dy, dz, bg, dA, dB, dC, ad, bh, ae, af, bi, bj, bk, dD i
	var bl, bm, dE, dF, dG, dH, bn, ag, dI, dJ, dK, ah, N, bo, dL, bp i
	var dM, dN, bq, dO, dP, dQ, dR, br, dS, dT, dU, dV, D, dW, f, dX i
	var dY, ai, bs, dZ, aj, bt, o, bu, ak, d0, d1, d2, bv, s, d3, al i
	var am, d4, d5, an, bw, O, bx, ao, by, bz, bA, ap, d6, aq, ar, d7 i
	var bB, as, d8, at, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek i
	var el, em, en, eo, l, bC, au, ep, P, bD, eq, bE, er, es, et, eu i
	var ev, av, ew, ex, ey, ez, eA, eB, bF, eC, eD, eE, eF, eG, eH, eI i
	var eJ, eK, eL, eM, bG, eN, eO, eP, eQ, eR, eS, bH, eT, eU, eV, bI i
	var eW, aw, Q, R, bJ, bK, bL, eX, ax, bM, ay, eY, eZ, e0, e1, e2 i
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi i
	var fj, fk, fl, fm, fn, fo, bN, fp, fq, bO, g, fr, fs, az, bP, ft i
	var aA, bQ, q, bR, aB, fu, fv, fw, bS, t, fx, aC, aD, fy, fz, aE i
	var bT, S, bU, aF, bV, bW, bX, aG, fA, aH, aI, fB, bY, aJ, fC, aK i
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS i
	var fT, fU, fV, fW, fX, bZ, fY, aL, fZ, T, b0, aM, b1, f0, aN, b2 i
	var aO, f1, f2, f3, f4, f5, W i
	var f6, f7, b3, aP, f8, f9, b4, ga, b5, b6, b7, b8, gb, gc, gd, aQ j
	var ge, b9, ca, cb, cc, cd, gf, gg, gh, gi, aR, ce, aS, gj, gk, gl j
	var aT, gm, gn, gp, E, cf, gq, cg, gr, ch, gs, gt, aU, gu, gv, gw j
	var aV, X, ci, gx, gy, cj, ck, gz, gA, cl, gB, aW, gC, gD, gE, gF j
	var gG, gH, gI, cm, cn, co, gJ, gK, gL, gM, aX, cp, aY, gN, gO, gP j
	var gQ, gR, gS, gT, aZ, F, cq, cr, cs, a0, ct, cu j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cF, cO, cZ, c5, c6, c8, c9, dc, di, dm, dn, dr, dv, dQ, dW, ei
	_, _, _, _, _, _ = el, en, fI, fL, fN, fS
	cv = m.G0
	c = cv - 1184
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4))) = cw
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 20, 4)))
	*I(p.Add(a, v(u(l1))+v(k[3]))) = cy
	cz = m.G0
	w = cz - 16
	m.G0 = w
G:
	cA = Fn9091(m, w, 0)
	a = m.M
	if cA != 0 {
		goto G
	}
	f6 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	f7 = *J(p.Add(a, u(w)))
	b3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4568, 8))) = b3
	aP = f6 + f7*1000000
	*J(p.Add(a, v(u(l1))+v(k[4]))) = aP
	f8 = *J(p.Add(a, v(u(l1))+v(k[5])))
	f9 = *J(p.Add(a, v(u(l1))+v(k[6])))
	if f8|f9 == b3 {
		goto H
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[5]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[7]))), 0, 8))) = b4
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[6]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[8]))), 0, 8))) = ga
	b8 = b4
I:
	cB = m.G1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cB+544)), 0, 4)))
	if a1 == 0 {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 2192, 8))) = b8
J:
	m.G0 = w + 16
	cC = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(cC)), 76, 4))) = 0
	cD = *I(p.Add(a, v(u(e))+40))
	gb = *J(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 8)))
	if gb != 0 {
		goto K
	}
	Y = c + 640
	cE = m.G0
	x = cE - 16
	m.G0 = x
	if Y == 0 {
		goto L
	}
	cF = Fn9092(m, 0, x)
	a = m.M
	gc = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = gc
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	cH = base.I32_div_s(cG, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = base.I64_extend_i32_s(cH)
L:
	m.G0 = x + 16
	a2 = *I(p.Add(a, v(u(e))+40))
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 8)))
	aQ = 1000000
	ge = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 8)))
	b9 = gd*aQ + ge
	ca = base.I64_div_u_s(b9, aQ)
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = base.I64_extend32_s(ca)
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 8))) = b9 - ca*aQ
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4))) = l1
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12960, 4)))
	if cI == 0 {
		goto l
	}
	a3 = 1
	cJ = *I(p.Add(a, v(u(l2))+v(k[9])))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12964, 4)))
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ+i(u(a4)>>3))), 0, 1))))
	if i(u(cK)>>(uint(a4&7)%32))&a3 == 0 {
		goto l
	}
	Z = 0
	r = a3
m:
	a6 = 0
	aa = c + 640
	cP = m.G0
	G = cP - 16
	m.G0 = G
	a7 = Fn9115(m, a6, 1, G+8)
	a = m.M
	if a7 == a6 {
		goto M
	}
	cQ = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cQ+28)), 0, 4))) = a7
N:
	m.G0 = G + 16
	gg = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))))
	gh = base.I64_div_u_s(gg, j(100))
	gi = *J(p.Add(a, v(u(c))+640))
	aR = 10000000
	ce = gh + gi*aR
	aS = base.I64_div_u_s(ce, aR)
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 13056, 8))) = aS
	a8 = base.I32_wrap_i64(ce-aS*aR) * 100
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 13064, 4))) = a8
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 13072, 8)))
	gk = j(*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 13080, 4))))
	gl = *J(p.Add(a, v(u(l2))+v(k[10])))
	*J(p.Add(a, v(u(l2))+v(k[10]))) = (aS-gj)*1000000000 - gk + gl + base.I64_extend_i32_u(a8)
	if Z != 0 {
		goto O
	}
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 14184, 8)))
	if aT == 0 {
		goto b
	}
	cR = *I(p.Add(a, u(e)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 20, 4)))
	y = m.T0[cS].(func(*base.Module, i) i)(m, e)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *I(p.Add(a, v(u(l2))+v(k[11])))
	switch cU {
	case 0:
		goto P
	default:
	case 2:
		goto n
	}
Q:
	ba = y + -4
	if 31 < u(ba) {
		goto g
	}
	if i(1)<<(uint(ba)%32)&-2147481599 != 0 {
		goto b
	}
g:
	cW = *I(p.Add(a, v(u(e))+40))
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 8)))
	cX = *I(p.Add(a, v(u(l2))+v(k[12])))
	gp = j(*I(p.Add(a, base.MemoryEA(m, v(u(cX)), 8000, 4))))
	E = gn + aT + gp
R:
	if E == 0 {
		goto b
	}
	cY = m.G0
	z = cY - 16
	m.G0 = z
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = 0
	cf = 1000000000
	cZ = Fn9115(m, 0, cf, z+8)
	a = m.M
	gq = *J(p.Add(a, v(u(z))+8))
	cg = base.I64_div_u_s(gq, cf)
	m.G0 = z + 16
	if E <= cg {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 14192, 8))) = E
	K = *I(p.Add(a, v(u(l2))+1492))
	c0 = 0
	gr = *J(p.Add(a, base.MemoryEA(m, 0, 14769984, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 4316, 8))) = gr
	ch = E - cg
	ab = *I(p.Add(a, v(u(K))+v(k[13])))
	if ab == c0 {
		goto S
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 108, 4)))
	c3 = m.T0[c2].(func(*base.Module, i) i)(m, ab)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(3300), 4))), u(c3))
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 6096, 4))) = 0
	c5 = Fn9550(m, l2+1140)
	a = m.M
	bb = l2 + 1408
	n = l2 + 1196
	if ch != -2 {
		goto T
	}
	c6 = 0
	gs = *J(p.Add(a, k[14]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 8))) = gs
	gt = *J(p.Add(a, k[15]))
	*J(p.Add(a, v(u(c))+640)) = gt
U:
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if da&15 != 0 {
		goto V
	}
	bc = 0
	db = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(bc), base.Ui32(i(10))))
	if db == bc {
		goto W
	}
V:
	dc = Fn9547(m, n, 0)
	a = m.M
W:
	bd = 0
	dd = *I(p.Add(a, u(l1)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 8, 4)))
	m.T0[de].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l1, bb, n, bd, bd, 250875, 519066, 4110)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
X:
	dg = Fn45826(m, l1, l2)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto Y
	}
	be = Fn9520(m, bb, n, c+640)
	a = m.M
	if be == 73 {
		goto Z
	}
	if be != 218 {
		goto X
	}
Z:
	di = Fn9550(m, n)
	a = m.M
	dj = *I(p.Add(a, u(l1)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 12, 4)))
	m.T0[dk].(func(*base.Module, i, i, i, i, i))(m, l1, 0, 250875, 519066, 4118)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
aa:
	Fn45675(m, l2, e)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = Fn44036(m, e, l2)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		l = 0
		goto d
	}
	C = 1
	L = *I(p.Add(a, v(u(e))+48))
	if L == l2 {
		l = C
		goto d
	}
	if L == 0 {
		goto o
	}
	base.MemoryFill(m, c+640, i(0), i(536))
	gA = *J(p.Add(a, v(u(l2))+v(k[16])))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 8))) = gA
	*I(p.Add(a, v(u(c))+640)) = e
	dv = Fn9465(m, c+656, l2+5808)
	a = m.M
	dw = *I(p.Add(a, v(u(e))+40))
	dx = i(*H(p.Add(a, base.MemoryEA(m, v(u(dw)), 40, 2))))
	dy = *I(p.Add(a, v(u(l2))+v(k[17])))
	if dy != 2 {
		goto ab
	}
	dz = *I(p.Add(a, v(u(l2))+v(k[18])))
	if dz < 0 {
		goto ac
	}
	*I(p.Add(a, v(u(l2))+v(k[18]))) = 0
ad:
	bg = 0
	*I(p.Add(a, v(u(l2))+v(k[19]))) = bg
	*H(p.Add(a, v(u(l2))+v(k[20]))) = h(bg)
ab:
	dA = *I(p.Add(a, v(u(l2))+v(k[21])))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 328, 4)))
	*I(p.Add(a, v(u(e))+36)) = dB
	dC = *I(p.Add(a, v(u(l2))+v(k[22])))
	ad = *I(p.Add(a, v(u(l2))+v(k[23])))
	if ad < 0 {
		goto ae
	}
	bh = ad
af:
	if bh == 0 {
		goto ag
	}
	ae = 0
	af = ae
	bi = i(u(ad) >> 31)
	bj = ae
	bk = ae
ah:
	dD = *I(p.Add(a, v(u(l2))+v(k[24])))
	if bi&1 != 0 {
		goto ai
	}
	bl = l2 + 8600
aj:
	base.MemoryCopy(m, c+104, bl+af, i(536))
	bm = *I(p.Add(a, v(u(c))+104))
	dE = *I(p.Add(a, v(u(l2))+v(k[21])))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 328, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bm)), 36, 4))) = dF
	if bk&1 != 0 {
		ag = bm
		goto p
	}
	dG = Fn45742(m, c+104, L, l2)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto ak
	}
	ah = 0
al:
	N = *I(p.Add(a, v(u(l2))+v(k[23])))
	bo = bj + 1
	dL = *I(p.Add(a, v(u(l2))+v(k[22])))
	if N < 0 {
		goto am
	}
	bp = N
an:
	if u(bo) < u(bp) {
		af = af + 536
		bi = i(u(N) >> 31)
		bj = bo
		bk = ah
		goto ah
	}
	if N < 0 {
		goto ao
	}
	*I(p.Add(a, v(u(l2))+v(k[23]))) = 0
ap:
	if ah != 0 {
		goto q
	}
ag:
	dM = Fn45742(m, c+640, L, l2)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != 0 {
		goto q
	}
	if dx&512 == 0 {
		goto o
	}
	bq = *I(p.Add(a, v(u(l2))+v(k[25])))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 16, 4)))
	dQ = m.T0[dP].(func(*base.Module, i, i, i) i)(m, bq, l2, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
o:
	br = 0
	*I(p.Add(a, u(l0))) = br
	dS = *I(p.Add(a, v(u(l2))+v(k[26])))
	if dS == br {
		l = C
		goto d
	}
	dT = *I(p.Add(a, v(u(l2))+v(k[27])))
	if dT != 0 {
		l = C
		goto d
	}
	dU = *I(p.Add(a, v(u(l2))+v(k[28])))
	if dU < 1025 {
		l = C
		goto d
	}
	dV = m.G0
	D = dV - 16
	m.G0 = D
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8))) = 0
	cl = 1000000000
	dW = Fn9115(m, 0, cl, D+8)
	a = m.M
	gB = *J(p.Add(a, v(u(D))+8))
	aW = base.I64_div_u_s(gB, cl)
	m.G0 = D + 16
	gC = *J(p.Add(a, v(u(l2))+v(k[29])))
	if aW-gC < 120 {
		goto r
	}
	f = Fn9626(m, c+640)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ai = 0
	bs = Fn64572(m, dY, 65536, ai, ai)
	a = m.M
	if bs == ai {
		goto aq
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 8))) = 3
aq:
	dZ = *I(p.Add(a, u(f)))
	aj = 0
	bt = Fn64572(m, dZ, 2, aj, aj)
	a = m.M
	if bt == aj {
		goto ar
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 8))) = 10559
ar:
	o = 35
as:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[30]))), 0, 1))))
	if bu == 47 {
		goto s
	}
	if bu == 92 {
		goto s
	}
	o = o + -1
	goto as
H:
	b5 = 1000000
	b6 = base.I64_div_u_s(aP, b5)
	b7 = base.I64_extend32_s(b6)
	*J(p.Add(a, v(u(l1))+v(k[7]))) = b7
	*J(p.Add(a, v(u(l1))+v(k[8]))) = aP - b6*b5
	b8 = b7
	goto I
l:
	cL = *I(p.Add(a, u(e)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 80, 4)))
	a5 = m.T0[cM].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if a5 != 2 {
		Z = a5
		r = 1
		goto m
	}
	cO = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l2, i(6984), 4))), base.Ui32(i(1))))
	Z = 2
	r = 0
	goto m
a:
	return 0
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4))) = 0
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	cc = 1000000000
	cd = base.I64_div_u_s(cb, cc)
	*J(p.Add(a, u(aa))) = cd
	gf = cb - cd*cc
	*U(p.Add(a, v(u(aa))+8)) = u(gf)
	goto N
f:
	m.G0 = c + 1184
	return W
d:
	bC = 0
	au = c + 640
	ep = m.G0
	P = ep - 16
	m.G0 = P
	bD = Fn9115(m, bC, 1, P+8)
	a = m.M
	if bD == bC {
		goto at
	}
	eq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(eq+28)), 0, 4))) = bD
au:
	m.G0 = P + 16
	gK = j(*I(p.Add(a, v(u(c))+648)))
	gL = base.I64_div_u_s(gK, j(100))
	gM = *J(p.Add(a, v(u(c))+640))
	aX = 10000000
	cp = gL + gM*aX
	aY = base.I64_div_u_s(cp, aX)
	*J(p.Add(a, v(u(l2))+v(k[31]))) = aY
	bE = base.I32_wrap_i64(cp-aY*aX) * 100
	*I(p.Add(a, v(u(l2))+v(k[32]))) = bE
	gN = *J(p.Add(a, v(u(l2))+v(k[33])))
	gO = j(*I(p.Add(a, v(u(l2))+v(k[34]))))
	gP = *J(p.Add(a, v(u(l2))+v(k[35])))
	*J(p.Add(a, v(u(l2))+v(k[35]))) = (aY-gN)*1000000000 - gO + gP + base.I64_extend_i32_u(bE)
	if l == 0 {
		goto c
	}
	er = *I(p.Add(a, u(l0)))
	if er == 0 {
		goto e
	}
	es = *I(p.Add(a, u(e)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 20, 4)))
	eu = m.T0[et].(func(*base.Module, i) i)(m, e)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 16 {
		goto av
	}
	av = *I(p.Add(a, u(l0)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 20, 4)))
	ey = m.T0[ex].(func(*base.Module, i) i)(m, av)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 2 {
		goto aw
	}
	eA = *I(p.Add(a, u(e)))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 76, 4)))
	bF = m.T0[eB].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if r == 0 {
		aw = bF
		goto h
	}
	ay = bF
t:
	if ay != 0 {
		goto i
	}
ax:
	eY = *I(p.Add(a, v(u(l2))+v(k[27])))
	if eY == 0 {
		goto c
	}
	eZ = *I(p.Add(a, u(e)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 20, 4)))
	e1 = m.T0[e0].(func(*base.Module, i) i)(m, e)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 == 4 {
		goto c
	}
	e3 = *I(p.Add(a, u(e)))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 20, 4)))
	e5 = m.T0[e4].(func(*base.Module, i) i)(m, e)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 15 {
		goto c
	}
	e7 = *I(p.Add(a, u(e)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(e7)), 20, 4)))
	e9 = m.T0[e8].(func(*base.Module, i) i)(m, e)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 == 35 {
		goto c
	}
	fb = *I(p.Add(a, u(e)))
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(fb)), 60, 4)))
	fd = m.T0[fc].(func(*base.Module, i) i)(m, e)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd == 0 {
		goto ay
	}
	ff = 1
	*B(p.Add(a, v(u(l2))+v(k[36]))) = b(ff)
c:
	W = l ^ 1
	goto f
b:
	dr = Fn9550(m, l2+1140)
	a = m.M
	goto aa
Y:
	dn = Fn9550(m, n)
	a = m.M
	bf = 0
	do = *I(p.Add(a, u(l1)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 12, 4)))
	m.T0[dp].(func(*base.Module, i, i, i, i, i))(m, l1, bf, 250875, 519066, 4118)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	W = bf
	goto f
O:
	dm = Fn9550(m, l2+1140)
	a = m.M
	l = 1
	goto d
az:
	*I(p.Add(a, v(u(l2))+v(k[11]))) = 1
	goto Q
n:
	a9 = y + -33
	if 9 < u(a9) {
		goto b
	}
	if i(1)<<(uint(a9)%32)&515 == 0 {
		goto b
	}
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(e+-88)), 0, 8)))
	E = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_ceil(base.F64_div(base.F64_convert_i64_u(gm), d(1e+06))), base.F64_convert_i64_s(aT)))
	goto R
P:
	switch y + -33 {
	case 0, 1, 9:
		goto aA
	case 2:
		goto b
	case 3, 4, 5, 6, 7, 8:
		goto g
	default:
	}
	if y == 4 {
		goto b
	}
	if y != 15 {
		goto g
	}
	goto b
aA:
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-80)), 0, 1))))
	if cV != 1 {
		goto az
	}
	*I(p.Add(a, v(u(l2))+v(k[11]))) = 2
	goto n
T:
	ac = c + 640
	aU = ch * 1000000000
	c7 = m.G0
	A = c7 - 16
	m.G0 = A
	if aU != -2 {
		goto aB
	}
	c8 = 0
	gu = *J(p.Add(a, k[14]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 8))) = gu
	gv = *J(p.Add(a, k[15]))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = gv
aC:
	m.G0 = A + 16
	goto U
aB:
	c9 = Fn9092(m, 0, A)
	a = m.M
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aV = 10000000
	X = 100
	ci = base.I64_div_u_s(aU, X)
	gx = j(*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))))
	gy = base.I64_div_u_s(gx, X)
	cj = gw*aV + ci + gy
	ck = base.I64_div_u_s(cj, aV)
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = ck
	gz = (cj-ck*aV)*X + (aU - ci*X)
	*U(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = u(gz)
	goto aC
r:
	*I(p.Add(a, v(u(l2))+v(k[28]))) = 0
	l = C
	goto d
aD:
	en = Fn9629(m, f)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l2))+v(k[29]))) = aW
	goto r
q:
	W = 3
	goto f
ac:
	*I(p.Add(a, v(u(l2))+v(k[37]))) = 0
	goto ad
ae:
	bh = dC
	goto af
ai:
	bl = dD
	goto aj
u:
	ah = 1
	goto al
p:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 40, 4)))
	m.T0[dJ].(func(*base.Module, i))(m, ag)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto u
ak:
	bn = *I(p.Add(a, v(u(c))+104))
	if bn == 0 {
		goto u
	}
	ag = bn
	goto p
am:
	bp = dL
	goto an
ao:
	*I(p.Add(a, v(u(l2))+v(k[22]))) = 0
	goto ap
s:
	ak = 0
	if (o+-3)&-5 != 17 {
		s = ak
		goto j
	}
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[38]))), 0, 1))))
	if d0 != 112 {
		s = ak
		goto j
	}
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[39]))), 0, 1))))
	if d1 != 108 {
		s = ak
		goto j
	}
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[40]))), 0, 1))))
	if d2 == 95 {
		goto aE
	}
	bv = 0
aF:
	s = bv
j:
	if s == 0 {
		goto v
	}
	d3 = *I(p.Add(a, u(f)))
	al = 0
	am = Fn64572(m, d3, 512, al, al)
	a = m.M
	if am == al {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = s
	d4 = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = d4
v:
	d5 = *I(p.Add(a, u(f)))
	an = 0
	bw = Fn64572(m, d5, 128, an, an)
	a = m.M
	if bw == an {
		goto aG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8))) = 4609
aG:
	O = 31
aH:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+i(k[40]))), 0, 1))))
	if bx == 47 {
		goto w
	}
	if bx == 92 {
		goto w
	}
	ao = -1
	by = O + ao
	if by != ao {
		O = by
		goto aH
	}
	bz = ao
aI:
	bA = bz + 519067
	ap = 0
	d6 = *I(p.Add(a, u(f)))
	aq = Fn64572(m, d6, 64, ap, ap)
	a = m.M
	if aq == ap {
		goto aJ
	}
	if bA != 0 {
		goto aK
	}
	ar = 9359917
aL:
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = ar
	d7 = Fn9478(m, ar)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = d7
aJ:
	bB = 124259
	as = 0
	d8 = *I(p.Add(a, u(f)))
	at = Fn64572(m, d8, 256, as, as)
	a = m.M
	if at == as {
		goto aM
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = bB
	d9 = Fn9478(m, bB)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = d9
aM:
	ea = *I(p.Add(a, u(l2)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 8, 4)))
	ec = m.T0[eb].(func(*base.Module, i, i) i)(m, l2, 0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto x
	}
	gD = *J(p.Add(a, v(u(l2))+v(k[29])))
	gE = *J(p.Add(a, v(u(l2))+v(k[41])))
	ee = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(13000), 4)))))
	ef = *I(p.Add(a, v(u(l2))+v(k[42])))
	eg = *I(p.Add(a, v(u(l2))+v(k[43])))
	gF = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l2, i(13016), 8)))))
	eh = *I(p.Add(a, v(u(l2))+v(k[44])))
	gG = *J(p.Add(a, v(u(l2))+v(k[45])))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = gG
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = eh
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = gF
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = eg
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = ef
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = ee
	*J(p.Add(a, v(u(c))+56)) = gE
	gH = aW - gD
	*U(p.Add(a, v(u(c))+52)) = u(gH)
	*I(p.Add(a, v(u(c))+48)) = ec
	ei = Fn9627(m, f, 10559, c+48)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto x
	}
	goto aD
aE:
	bv = 305676
	goto aF
x:
	ek = i(m.ExcTag)
	gI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	el = Fn9629(m, f)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	{
		m.ExcTag = u(ek)
		m.ExcVals[0] = v(gI)
		m.ExcPending = 1
	}
	goto a
w:
	bz = O
	goto aI
aK:
	ar = bA
	goto aL
at:
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4))) = 0
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	cn = 1000000000
	co = base.I64_div_u_s(cm, cn)
	*J(p.Add(a, u(au))) = co
	gJ = cm - co*cn
	*U(p.Add(a, v(u(au))+8)) = u(gJ)
	goto au
i:
	aZ = *J(p.Add(a, v(u(l2))+v(k[46])))
	bZ = c + 640
	fY = m.G0
	aL = fY - 16
	m.G0 = aL
	if -1 < aZ {
		F = aZ
		T = bZ
		goto aN
	}
	fZ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 1))) = b(fZ)
	F = 0 - aZ
	T = c + 641
aN:
	b0 = Fn65655(m, aL+15, F)
	a = m.M
	aM = T + b0
	if b0&1 != 0 {
		goto aO
	}
	aN = aM
	cs = F
aP:
	if u(aN) <= u(T) {
		goto aQ
	}
	b2 = aN
	a0 = cs
aR:
	aO = b2 + -2
	ct = 100
	cu = base.I64_div_u_s(a0, ct)
	f1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(a0-cu*ct)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 2))) = h(f1)
	if u(T) < u(aO) {
		b2 = aO
		a0 = cu
		goto aR
	}
aQ:
	f2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))) = b(f2)
	m.G0 = aL + 16
	f3 = *I(p.Add(a, u(l2)))
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(f3)), 0, 4)))
	*I(p.Add(a, u(c))) = l2 + 5284
	*I(p.Add(a, v(u(c))+4)) = c + 640
	m.T0[f4].(func(*base.Module, i, i, i, i, i))(m, l2, 1, 1105, 180842, c)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	W = 2
	goto f
e:
	gQ = *J(p.Add(a, v(u(l2))+v(k[47])))
	*J(p.Add(a, v(u(l2))+v(k[48]))) = gQ
	goto ax
h:
	Q = *I(p.Add(a, v(u(l1))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if R == 0 {
		goto y
	}
	bJ = R + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = bJ
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bL = 0
	*I(p.Add(a, u(R))) = bL
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4))) = eX - bJ
	if bK == bL {
		goto y
	}
	ax = bK
aS:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	Fn9058(m, ax)
	a = m.M
	if bM != 0 {
		ax = bM
		goto aS
	}
y:
	ay = aw
	goto t
z:
	eU = *I(p.Add(a, u(e)))
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(eU)), 76, 4)))
	bI = m.T0[eV].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if r != 0 {
		ay = bI
		goto t
	}
	aw = bI
	goto h
A:
	eI = *I(p.Add(a, v(u(l2))+v(k[27])))
	if eI == 0 {
		goto e
	}
	eJ = *I(p.Add(a, u(e)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 20, 4)))
	eL = m.T0[eK].(func(*base.Module, i) i)(m, e)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bG = eL + -33
	if 9 < u(bG) {
		goto aT
	}
	if i(1)<<(uint(bG)%32)&515 != 0 {
		goto e
	}
aT:
	eN = *I(p.Add(a, u(e)))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 64, 4)))
	eP = m.T0[eO].(func(*base.Module, i) i)(m, e)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP != 0 {
		goto aU
	}
	eR = i(*B(p.Add(a, v(u(l2))+v(k[36]))))
	if eR != 0 {
		goto e
	}
aU:
	eS = *I(p.Add(a, v(u(l2))+v(k[9])))
	bH = *I(p.Add(a, v(u(l2))+v(k[49])))
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(eS+i(u(bH)>>3))), 0, 1))))
	if i(u(eT)>>(uint(bH&7)%32))&1 == 0 {
		goto e
	}
	goto z
aw:
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 141, 1))))
	if r&eH == 0 {
		goto z
	}
	goto A
av:
	if r != 0 {
		goto A
	}
	eD = *I(p.Add(a, u(e)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 76, 4)))
	eF = m.T0[eE].(func(*base.Module, i, i) i)(m, e, l2)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	aw = eF
	goto h
ay:
	fg = *I(p.Add(a, u(e)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(fg)), 64, 4)))
	fi = m.T0[fh].(func(*base.Module, i) i)(m, e)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi != 0 {
		goto aV
	}
	fk = i(*B(p.Add(a, v(u(l2))+v(k[36]))))
	if fk != 0 {
		goto c
	}
aV:
	fl = *I(p.Add(a, u(e)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 20, 4)))
	fn = m.T0[fm].(func(*base.Module, i) i)(m, e)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bN = fn + -33
	if 9 < u(bN) {
		goto aW
	}
	if i(1)<<(uint(bN)%32)&515 != 0 {
		goto c
	}
aW:
	fp = *I(p.Add(a, v(u(l2))+v(k[49])))
	*I(p.Add(a, v(u(l2))+v(k[49]))) = fp + 1
	fq = *I(p.Add(a, v(u(l2))+v(k[27])))
	bO = fq + -1
	*I(p.Add(a, v(u(l2))+v(k[27]))) = bO
	if bO != 0 {
		goto B
	}
	*I(p.Add(a, v(u(l2))+v(k[49]))) = 0
	g = Fn9626(m, c+640)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	az = 0
	bP = Fn64572(m, fs, 65536, az, az)
	a = m.M
	if bP == az {
		goto aX
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 8))) = 3
aX:
	ft = *I(p.Add(a, u(g)))
	aA = 0
	bQ = Fn64572(m, ft, 2, aA, aA)
	a = m.M
	if bQ == aA {
		goto aY
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8))) = 10560
aY:
	q = 35
aZ:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[30]))), 0, 1))))
	if bR == 47 {
		goto C
	}
	if bR == 92 {
		goto C
	}
	q = q + -1
	goto aZ
B:
	fV = 0
	*B(p.Add(a, v(u(l2))+v(k[36]))) = b(fV)
	fW = Fn45643(m, l2, 1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW == 0 {
		goto c
	}
	goto i
C:
	aB = 0
	if (q+-3)&-5 != 17 {
		t = aB
		goto k
	}
	fu = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[38]))), 0, 1))))
	if fu != 112 {
		t = aB
		goto k
	}
	fv = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[39]))), 0, 1))))
	if fv != 108 {
		t = aB
		goto k
	}
	fw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[40]))), 0, 1))))
	if fw == 95 {
		goto a0
	}
	bS = 0
a1:
	t = bS
k:
	if t == 0 {
		goto D
	}
	fx = *I(p.Add(a, u(g)))
	aC = 0
	aD = Fn64572(m, fx, 512, aC, aC)
	a = m.M
	if aD == aC {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = t
	fy = Fn9478(m, t)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = fy
D:
	fz = *I(p.Add(a, u(g)))
	aE = 0
	bT = Fn64572(m, fz, 128, aE, aE)
	a = m.M
	if bT == aE {
		goto a2
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8))) = 4727
a2:
	S = 31
a3:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+i(k[40]))), 0, 1))))
	if bU == 47 {
		goto E
	}
	if bU == 92 {
		goto E
	}
	aF = -1
	bV = S + aF
	if bV != aF {
		S = bV
		goto a3
	}
	bW = aF
a4:
	bX = bW + 519067
	aG = 0
	fA = *I(p.Add(a, u(g)))
	aH = Fn64572(m, fA, 64, aG, aG)
	a = m.M
	if aH == aG {
		goto a5
	}
	if bX != 0 {
		goto a6
	}
	aI = 9359917
a7:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = aI
	fB = Fn9478(m, aI)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4))) = fB
a5:
	bY = 124259
	aJ = 0
	fC = *I(p.Add(a, u(g)))
	aK = Fn64572(m, fC, 256, aJ, aJ)
	a = m.M
	if aK == aJ {
		goto a8
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = bY
	fD = Fn9478(m, bY)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4))) = fD
a8:
	fE = *I(p.Add(a, u(l2)))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(fE)), 8, 4)))
	fG = m.T0[fF].(func(*base.Module, i, i) i)(m, l2, 0)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto F
	}
	gR = *J(p.Add(a, v(u(l2))+v(k[46])))
	gS = *J(p.Add(a, v(u(l2))+v(k[50])))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = gS
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = l2 + 6368
	*J(p.Add(a, v(u(c))+24)) = gR
	*I(p.Add(a, v(u(c))+20)) = l2 + 5284
	*I(p.Add(a, v(u(c))+16)) = fG
	fI = Fn9627(m, g, 10560, c+16)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto F
	}
	fN = Fn9629(m, g)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = *I(p.Add(a, v(u(l2))+v(k[51])))
	if fP != 5 {
		goto a9
	}
	*I(p.Add(a, v(u(l2))+v(k[51]))) = 7
a9:
	fQ = Fn45636(m, l2)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ == 0 {
		goto B
	}
	fS = Fn45410(m, l2)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = 0
	*B(p.Add(a, v(u(l2))+v(k[36]))) = b(fU)
	goto i
a0:
	bS = 305676
	goto a1
F:
	fK = i(m.ExcTag)
	gT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fL = Fn9629(m, g)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	{
		m.ExcTag = u(fK)
		m.ExcVals[0] = v(gT)
		m.ExcPending = 1
	}
	goto a
E:
	bW = S
	goto a4
a6:
	aI = bX
	goto a7
aO:
	b1 = aM + -1
	cq = 10
	cr = base.I64_div_u_s(F, cq)
	f0 = base.I32_wrap_i64(F-cr*cq) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))) = b(f0)
	aN = b1
	cs = cr
	goto aP
}
func Fn48155(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, b, d, c, ah, ai, aj, f, ak, al, ad, g, am, an, ae, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, h i
	var aE, aF, af, l, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, n, aY, o, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, q, bb, r, bc, bd, be, bf, bg, bh, bi, bj i
	var bk, bl, bm, bn, s, bo, t, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, bA, w, bB, x, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL i
	var bM, bN, y, bO, z, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, A, b1, B, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd i
	var C, ce, D, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, E i
	var cr, F, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, G, cE i
	var H, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, K, cR, L i
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, N, c4, O, c5 i
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, P, dh, Q, di, dj i
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, R, du, T, dv, dw, dx i
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, U, dH, V, dI, dJ, dK, dL i
	var dM, dN, dO, dP, dQ, dR, dS, dT, W, dU, dV, dW, dX, dY, dZ, d0 i
	var X, d1, d2, d3, d4, d5, d6, d7, Y, d8, d9, ea, eb, ec, ed, ee i
	var Z, ef, eg, eh, ei, ej, ek, el, aa, em, en, eo, ep, eq, er, es i
	var ab, et, eu, ev, ew, ex, ey, ez, e, eA, eB, eC, eD, eE, eF, eG i
	var eH i
	var ac, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW j
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc j
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm j
	_ = ai
	ag = m.G0
	b = ag - 48
	m.G0 = b
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = ac
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	d = l0 + 44
	base.MemoryFill(m, d, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11037416
	c = l0 + 4
	Fn48156(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn12400(m, l0+8, 18388908)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = Fn11138(m, b+36, 895565)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if al != 0 {
		goto t
	}
	ad = 9359917
u:
	g = Fn11138(m, b+12, ad)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	Fn48047(m, b+24, 405052, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	ae = 0
	Fn48023(m, c, ae, f, b+24, ae)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto v
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ay {
		goto w
	}
	az = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, az)
	a = m.M
w:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aA {
		goto x
	}
	aB = *I(p.Add(a, u(g)))
	Fn9058(m, aB)
	a = m.M
x:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aC {
		goto y
	}
	aD = *I(p.Add(a, u(f)))
	Fn9058(m, aD)
	a = m.M
y:
	h = Fn11138(m, b+36, 1011949)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, k[52]))
	if aF != 0 {
		goto z
	}
	af = 9359917
A:
	l = Fn11138(m, b+12, af)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	Fn48047(m, b+24, 405256, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	Fn48023(m, c, 1, h, b+24, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto B
	}
	aS = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < aS {
		goto C
	}
	aT = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aT)
	a = m.M
C:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aU {
		goto D
	}
	aV = *I(p.Add(a, u(l)))
	Fn9058(m, aV)
	a = m.M
D:
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aW {
		goto E
	}
	aX = *I(p.Add(a, u(h)))
	Fn9058(m, aX)
	a = m.M
E:
	n = Fn11138(m, b+36, 930852)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	o = Fn11138(m, b+24, 405199)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto f
	}
	Fn48023(m, c, 2, n, o, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto F
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a7 {
		goto G
	}
	a8 = *I(p.Add(a, u(o)))
	Fn9058(m, a8)
	a = m.M
G:
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a9 {
		goto H
	}
	ba = *I(p.Add(a, u(n)))
	Fn9058(m, ba)
	a = m.M
H:
	q = Fn11138(m, b+36, 848329)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	r = Fn11138(m, b+24, 1427102)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto g
	}
	Fn48023(m, c, 3, q, r, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto I
	}
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bk {
		goto J
	}
	bl = *I(p.Add(a, u(r)))
	Fn9058(m, bl)
	a = m.M
J:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bm {
		goto K
	}
	bn = *I(p.Add(a, u(q)))
	Fn9058(m, bn)
	a = m.M
K:
	s = Fn11138(m, b+36, 947714)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	t = Fn11138(m, b+24, 1436224)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto h
	}
	Fn48023(m, c, 4, s, t, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto L
	}
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bx {
		goto M
	}
	by = *I(p.Add(a, u(t)))
	Fn9058(m, by)
	a = m.M
M:
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bz {
		goto N
	}
	bA = *I(p.Add(a, u(s)))
	Fn9058(m, bA)
	a = m.M
N:
	w = Fn11138(m, b+36, 928576)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	x = Fn11138(m, b+24, 1432923)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto i
	}
	Fn48023(m, c, 5, w, x, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto O
	}
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bK {
		goto P
	}
	bL = *I(p.Add(a, u(x)))
	Fn9058(m, bL)
	a = m.M
P:
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bM {
		goto Q
	}
	bN = *I(p.Add(a, u(w)))
	Fn9058(m, bN)
	a = m.M
Q:
	y = Fn11138(m, b+36, 924422)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	z = Fn11138(m, b+24, 1454351)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto j
	}
	Fn48023(m, c, 6, y, z, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto R
	}
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bX {
		goto S
	}
	bY = *I(p.Add(a, u(z)))
	Fn9058(m, bY)
	a = m.M
S:
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bZ {
		goto T
	}
	b0 = *I(p.Add(a, u(y)))
	Fn9058(m, b0)
	a = m.M
T:
	A = Fn11138(m, b+36, 887922)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	B = Fn11138(m, b+24, 1455147)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto k
	}
	Fn48023(m, c, 7, A, B, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto U
	}
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < ca {
		goto V
	}
	cb = *I(p.Add(a, u(B)))
	Fn9058(m, cb)
	a = m.M
V:
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < cc {
		goto W
	}
	cd = *I(p.Add(a, u(A)))
	Fn9058(m, cd)
	a = m.M
W:
	C = Fn11138(m, b+36, 887709)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	D = Fn11138(m, b+24, 1454147)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto l
	}
	Fn48023(m, c, 8, C, D, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto X
	}
	cn = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cn {
		goto Y
	}
	co = *I(p.Add(a, u(D)))
	Fn9058(m, co)
	a = m.M
Y:
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < cp {
		goto Z
	}
	cq = *I(p.Add(a, u(C)))
	Fn9058(m, cq)
	a = m.M
Z:
	E = Fn11138(m, b+36, 855971)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	F = Fn11138(m, b+24, 285802)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto m
	}
	Fn48023(m, c, 9, E, F, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto aa
	}
	cA = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cA {
		goto ab
	}
	cB = *I(p.Add(a, u(F)))
	Fn9058(m, cB)
	a = m.M
ab:
	cC = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < cC {
		goto ac
	}
	cD = *I(p.Add(a, u(E)))
	Fn9058(m, cD)
	a = m.M
ac:
	G = Fn11138(m, b+36, 943125)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	H = Fn11138(m, b+24, 1459638)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto n
	}
	Fn48023(m, c, 10, G, H, 0)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto ad
	}
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cN {
		goto ae
	}
	cO = *I(p.Add(a, u(H)))
	Fn9058(m, cO)
	a = m.M
ae:
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cP {
		goto af
	}
	cQ = *I(p.Add(a, u(G)))
	Fn9058(m, cQ)
	a = m.M
af:
	K = Fn11138(m, b+36, 855915)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	L = Fn11138(m, b+24, 285727)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto o
	}
	Fn48023(m, c, 11, K, L, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto ag
	}
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < c0 {
		goto ah
	}
	c1 = *I(p.Add(a, u(L)))
	Fn9058(m, c1)
	a = m.M
ah:
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < c2 {
		goto ai
	}
	c3 = *I(p.Add(a, u(K)))
	Fn9058(m, c3)
	a = m.M
ai:
	N = Fn11138(m, b+36, 928405)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	O = Fn11138(m, b+24, 960159)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto p
	}
	Fn48023(m, c, 12, N, O, 0)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto aj
	}
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	if -1 < dd {
		goto ak
	}
	de = *I(p.Add(a, u(O)))
	Fn9058(m, de)
	a = m.M
ak:
	df = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < df {
		goto al
	}
	dg = *I(p.Add(a, u(N)))
	Fn9058(m, dg)
	a = m.M
al:
	P = Fn11138(m, b+36, 929233)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Q = Fn11138(m, b+24, 960859)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto q
	}
	Fn48023(m, c, 13, P, Q, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto am
	}
	dq = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if -1 < dq {
		goto an
	}
	dr = *I(p.Add(a, u(Q)))
	Fn9058(m, dr)
	a = m.M
an:
	ds = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if -1 < ds {
		goto ao
	}
	dt = *I(p.Add(a, u(P)))
	Fn9058(m, dt)
	a = m.M
ao:
	R = Fn11138(m, b+36, 829810)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	T = Fn11138(m, b+24, 1031948)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto r
	}
	Fn48023(m, c, 14, R, T, 0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto ap
	}
	dD = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if -1 < dD {
		goto aq
	}
	dE = *I(p.Add(a, u(T)))
	Fn9058(m, dE)
	a = m.M
aq:
	dF = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < dF {
		goto ar
	}
	dG = *I(p.Add(a, u(R)))
	Fn9058(m, dG)
	a = m.M
ar:
	U = Fn11138(m, b+36, 924012)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	V = Fn11138(m, b+24, 389945)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto s
	}
	Fn48023(m, c, 15, U, V, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto as
	}
	dQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if -1 < dQ {
		goto at
	}
	dR = *I(p.Add(a, u(V)))
	Fn9058(m, dR)
	a = m.M
at:
	dS = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 11, 1))))
	if -1 < dS {
		goto au
	}
	dT = *I(p.Add(a, u(U)))
	Fn9058(m, dT)
	a = m.M
au:
	W = Fn11138(m, b+36, 457935)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn25388(m, d, W)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto av
	}
	dZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	if -1 < dZ {
		goto aw
	}
	d0 = *I(p.Add(a, u(W)))
	Fn9058(m, d0)
	a = m.M
aw:
	X = Fn11138(m, b+36, 458908)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Fn25388(m, d, X)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto ax
	}
	d6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	if -1 < d6 {
		goto ay
	}
	d7 = *I(p.Add(a, u(X)))
	Fn9058(m, d7)
	a = m.M
ay:
	Y = Fn11138(m, b+36, 455897)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn25388(m, d, Y)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto az
	}
	ed = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 11, 1))))
	if -1 < ed {
		goto aA
	}
	ee = *I(p.Add(a, u(Y)))
	Fn9058(m, ee)
	a = m.M
aA:
	Z = Fn11138(m, b+36, 458005)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn25388(m, d, Z)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto aB
	}
	ek = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 11, 1))))
	if -1 < ek {
		goto aC
	}
	el = *I(p.Add(a, u(Z)))
	Fn9058(m, el)
	a = m.M
aC:
	aa = Fn11138(m, b+36, 457755)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	Fn25388(m, d, aa)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto aD
	}
	er = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	if -1 < er {
		goto aE
	}
	es = *I(p.Add(a, u(aa)))
	Fn9058(m, es)
	a = m.M
aE:
	ab = Fn11138(m, b+36, 1451585)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	Fn25388(m, l0+56, ab)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto aF
	}
	eG = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	if -1 < eG {
		goto aG
	}
	eH = *I(p.Add(a, u(ab)))
	Fn9058(m, eH)
	a = m.M
aG:
	m.G0 = b + 48
	return l0
a:
	ey = i(m.ExcTag)
	fm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11037464
	ez = m.G0
	e = ez - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	eA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < eA {
		goto aH
	}
	eB = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, eB)
	a = m.M
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0 + 56
	Fn23093(m, e+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0 + 44
	Fn23093(m, e+12)
	a = m.M
	eC = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, eC)
	a = m.M
	eD = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, eD)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	eE = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < eE {
		goto aI
	}
	eF = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, eF)
	a = m.M
aI:
	m.G0 = e + 16
	{
		m.ExcTag = u(ey)
		m.ExcVals[0] = v(fm)
		m.ExcPending = 1
	}
	return 0
b:
	av = i(m.ExcTag)
	eK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aw {
		goto aJ
	}
	ax = *I(p.Add(a, u(f)))
	Fn9058(m, ax)
	a = m.M
aJ:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(eK)
		m.ExcPending = 1
	}
	goto a
t:
	ad = 323968
	goto u
c:
	as = i(m.ExcTag)
	eJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < at {
		goto aK
	}
	au = *I(p.Add(a, u(g)))
	Fn9058(m, au)
	a = m.M
aK:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(eJ)
		m.ExcPending = 1
	}
	goto b
v:
	ap = i(m.ExcTag)
	eI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < aq {
		goto aL
	}
	ar = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ar)
	a = m.M
aL:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(eI)
		m.ExcPending = 1
	}
	goto c
d:
	aP = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aQ {
		goto aM
	}
	aR = *I(p.Add(a, u(h)))
	Fn9058(m, aR)
	a = m.M
aM:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	goto a
z:
	af = 323968
	goto A
e:
	aM = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aN {
		goto aN
	}
	aO = *I(p.Add(a, u(l)))
	Fn9058(m, aO)
	a = m.M
aN:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto d
B:
	aJ = i(m.ExcTag)
	eL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < aK {
		goto aO
	}
	aL = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aL)
	a = m.M
aO:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(eL)
		m.ExcPending = 1
	}
	goto e
f:
	a4 = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a5 {
		goto aP
	}
	a6 = *I(p.Add(a, u(n)))
	Fn9058(m, a6)
	a = m.M
aP:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto a
F:
	a1 = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a2 {
		goto aQ
	}
	a3 = *I(p.Add(a, u(o)))
	Fn9058(m, a3)
	a = m.M
aQ:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto f
g:
	bh = i(m.ExcTag)
	eR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bi {
		goto aR
	}
	bj = *I(p.Add(a, u(q)))
	Fn9058(m, bj)
	a = m.M
aR:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(eR)
		m.ExcPending = 1
	}
	goto a
I:
	be = i(m.ExcTag)
	eQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bf {
		goto aS
	}
	bg = *I(p.Add(a, u(r)))
	Fn9058(m, bg)
	a = m.M
aS:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(eQ)
		m.ExcPending = 1
	}
	goto g
h:
	bu = i(m.ExcTag)
	eT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bv {
		goto aT
	}
	bw = *I(p.Add(a, u(s)))
	Fn9058(m, bw)
	a = m.M
aT:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(eT)
		m.ExcPending = 1
	}
	goto a
L:
	br = i(m.ExcTag)
	eS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bs {
		goto aU
	}
	bt = *I(p.Add(a, u(t)))
	Fn9058(m, bt)
	a = m.M
aU:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(eS)
		m.ExcPending = 1
	}
	goto h
i:
	bH = i(m.ExcTag)
	eV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bI {
		goto aV
	}
	bJ = *I(p.Add(a, u(w)))
	Fn9058(m, bJ)
	a = m.M
aV:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(eV)
		m.ExcPending = 1
	}
	goto a
O:
	bE = i(m.ExcTag)
	eU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bF {
		goto aW
	}
	bG = *I(p.Add(a, u(x)))
	Fn9058(m, bG)
	a = m.M
aW:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(eU)
		m.ExcPending = 1
	}
	goto i
j:
	bU = i(m.ExcTag)
	eX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bV {
		goto aX
	}
	bW = *I(p.Add(a, u(y)))
	Fn9058(m, bW)
	a = m.M
aX:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(eX)
		m.ExcPending = 1
	}
	goto a
R:
	bR = i(m.ExcTag)
	eW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bS {
		goto aY
	}
	bT = *I(p.Add(a, u(z)))
	Fn9058(m, bT)
	a = m.M
aY:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(eW)
		m.ExcPending = 1
	}
	goto j
k:
	b7 = i(m.ExcTag)
	eZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < b8 {
		goto aZ
	}
	b9 = *I(p.Add(a, u(A)))
	Fn9058(m, b9)
	a = m.M
aZ:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(eZ)
		m.ExcPending = 1
	}
	goto a
U:
	b4 = i(m.ExcTag)
	eY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < b5 {
		goto a0
	}
	b6 = *I(p.Add(a, u(B)))
	Fn9058(m, b6)
	a = m.M
a0:
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(eY)
		m.ExcPending = 1
	}
	goto k
l:
	ck = i(m.ExcTag)
	e1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < cl {
		goto a1
	}
	cm = *I(p.Add(a, u(C)))
	Fn9058(m, cm)
	a = m.M
a1:
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(e1)
		m.ExcPending = 1
	}
	goto a
X:
	ch = i(m.ExcTag)
	e0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < ci {
		goto a2
	}
	cj = *I(p.Add(a, u(D)))
	Fn9058(m, cj)
	a = m.M
a2:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(e0)
		m.ExcPending = 1
	}
	goto l
m:
	cx = i(m.ExcTag)
	e3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < cy {
		goto a3
	}
	cz = *I(p.Add(a, u(E)))
	Fn9058(m, cz)
	a = m.M
a3:
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(e3)
		m.ExcPending = 1
	}
	goto a
aa:
	cu = i(m.ExcTag)
	e2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cv {
		goto a4
	}
	cw = *I(p.Add(a, u(F)))
	Fn9058(m, cw)
	a = m.M
a4:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(e2)
		m.ExcPending = 1
	}
	goto m
n:
	cK = i(m.ExcTag)
	e5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cL {
		goto a5
	}
	cM = *I(p.Add(a, u(G)))
	Fn9058(m, cM)
	a = m.M
a5:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(e5)
		m.ExcPending = 1
	}
	goto a
ad:
	cH = i(m.ExcTag)
	e4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cI = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cI {
		goto a6
	}
	cJ = *I(p.Add(a, u(H)))
	Fn9058(m, cJ)
	a = m.M
a6:
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(e4)
		m.ExcPending = 1
	}
	goto n
o:
	cX = i(m.ExcTag)
	e7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 11, 1))))
	if -1 < cY {
		goto a7
	}
	cZ = *I(p.Add(a, u(K)))
	Fn9058(m, cZ)
	a = m.M
a7:
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(e7)
		m.ExcPending = 1
	}
	goto a
ag:
	cU = i(m.ExcTag)
	e6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cV = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if -1 < cV {
		goto a8
	}
	cW = *I(p.Add(a, u(L)))
	Fn9058(m, cW)
	a = m.M
a8:
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(e6)
		m.ExcPending = 1
	}
	goto o
p:
	da = i(m.ExcTag)
	e9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if -1 < db {
		goto a9
	}
	dc = *I(p.Add(a, u(N)))
	Fn9058(m, dc)
	a = m.M
a9:
	{
		m.ExcTag = u(da)
		m.ExcVals[0] = v(e9)
		m.ExcPending = 1
	}
	goto a
aj:
	c7 = i(m.ExcTag)
	e8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 11, 1))))
	if -1 < c8 {
		goto ba
	}
	c9 = *I(p.Add(a, u(O)))
	Fn9058(m, c9)
	a = m.M
ba:
	{
		m.ExcTag = u(c7)
		m.ExcVals[0] = v(e8)
		m.ExcPending = 1
	}
	goto p
q:
	dn = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	do = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if -1 < do {
		goto bb
	}
	dp = *I(p.Add(a, u(P)))
	Fn9058(m, dp)
	a = m.M
bb:
	{
		m.ExcTag = u(dn)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	goto a
am:
	dk = i(m.ExcTag)
	fa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dl = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if -1 < dl {
		goto bc
	}
	dm = *I(p.Add(a, u(Q)))
	Fn9058(m, dm)
	a = m.M
bc:
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(fa)
		m.ExcPending = 1
	}
	goto q
r:
	dA = i(m.ExcTag)
	fd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dB = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < dB {
		goto bd
	}
	dC = *I(p.Add(a, u(R)))
	Fn9058(m, dC)
	a = m.M
bd:
	{
		m.ExcTag = u(dA)
		m.ExcVals[0] = v(fd)
		m.ExcPending = 1
	}
	goto a
ap:
	dx = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dy = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if -1 < dy {
		goto be
	}
	dz = *I(p.Add(a, u(T)))
	Fn9058(m, dz)
	a = m.M
be:
	{
		m.ExcTag = u(dx)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	goto r
s:
	dN = i(m.ExcTag)
	ff = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dO = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 11, 1))))
	if -1 < dO {
		goto bf
	}
	dP = *I(p.Add(a, u(U)))
	Fn9058(m, dP)
	a = m.M
bf:
	{
		m.ExcTag = u(dN)
		m.ExcVals[0] = v(ff)
		m.ExcPending = 1
	}
	goto a
as:
	dK = i(m.ExcTag)
	fe = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dL = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if -1 < dL {
		goto bg
	}
	dM = *I(p.Add(a, u(V)))
	Fn9058(m, dM)
	a = m.M
bg:
	{
		m.ExcTag = u(dK)
		m.ExcVals[0] = v(fe)
		m.ExcPending = 1
	}
	goto s
av:
	dW = i(m.ExcTag)
	fg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dX = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	if -1 < dX {
		goto bh
	}
	dY = *I(p.Add(a, u(W)))
	Fn9058(m, dY)
	a = m.M
bh:
	{
		m.ExcTag = u(dW)
		m.ExcVals[0] = v(fg)
		m.ExcPending = 1
	}
	goto a
ax:
	d3 = i(m.ExcTag)
	fh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	if -1 < d4 {
		goto bi
	}
	d5 = *I(p.Add(a, u(X)))
	Fn9058(m, d5)
	a = m.M
bi:
	{
		m.ExcTag = u(d3)
		m.ExcVals[0] = v(fh)
		m.ExcPending = 1
	}
	goto a
az:
	ea = i(m.ExcTag)
	fi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eb = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 11, 1))))
	if -1 < eb {
		goto bj
	}
	ec = *I(p.Add(a, u(Y)))
	Fn9058(m, ec)
	a = m.M
bj:
	{
		m.ExcTag = u(ea)
		m.ExcVals[0] = v(fi)
		m.ExcPending = 1
	}
	goto a
aB:
	eh = i(m.ExcTag)
	fj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ei = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 11, 1))))
	if -1 < ei {
		goto bk
	}
	ej = *I(p.Add(a, u(Z)))
	Fn9058(m, ej)
	a = m.M
bk:
	{
		m.ExcTag = u(eh)
		m.ExcVals[0] = v(fj)
		m.ExcPending = 1
	}
	goto a
aD:
	eo = i(m.ExcTag)
	fk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ep = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	if -1 < ep {
		goto bl
	}
	eq = *I(p.Add(a, u(aa)))
	Fn9058(m, eq)
	a = m.M
bl:
	{
		m.ExcTag = u(eo)
		m.ExcVals[0] = v(fk)
		m.ExcPending = 1
	}
	goto a
aF:
	ev = i(m.ExcTag)
	fl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ew = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	if -1 < ew {
		goto bm
	}
	ex = *I(p.Add(a, u(ab)))
	Fn9058(m, ex)
	a = m.M
bm:
	{
		m.ExcTag = u(ev)
		m.ExcVals[0] = v(fl)
		m.ExcPending = 1
	}
	goto a
}
func Fn56264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dx, c, dy, dz, cN, b, y, z, h, dA, cO, dB, h2, h3, dC, h4 i
	var h5, aG, h6, h7, h8, dD, h9, ia, aH, ib, ic, aI, id, dE, ie, aJ i
	var ig, dF, ih, A, ii, B, dG, dH, dI, aK, dJ, ij, ik, il, im, cP i
	var dK, cQ, cR, aL, cS, cT, cU, dL, dM, in, io, dN, ip, iq, aM, ir i
	var is, it, dO, iu, iv, aN, iw, ix, aO, iy, dP, iz, aP, iA, dQ, iB i
	var C, iC, D, dR, dS, dT, aQ, dU, cV, aR, dV, iD, dW, dX, dY, iE i
	var iF, dZ, iG, iH, aS, iI, iJ, iK, d0, iL, iM, aT, iN, iO, aU, iP i
	var d1, iQ, aV, iR, d2, iS, E, iT, F, d3, d4, d5, aW, d6, d7, d8 i
	var d9, cW, cX, aX, cY, cZ, c0, ea, eb, iU, iV, ec, iW, iX, aY, iY i
	var iZ, i0, ed, i1, i2, aZ, i3, i4, a0, i5, ee, i6, a1, i7, ef, i8 i
	var G, i9, H, eg, eh, ei, a2, ej, c1, o, ja, ek, jb, jc, el, jd i
	var je, a3, jf, jg, jh, em, ji, jj, a4, jk, jl, a5, jm, en, jn, a6 i
	var jo, eo, jp, J, jq, K, ep, eq, er, a7, es, et, eu, c2, q, c3 i
	var c4, ev, ew, c5, L, ex, ey, ez, jr, js, eA, jt, ju, a8, jv, jw i
	var jx, eB, jy, jz, a9, jA, jB, ba, jC, eC, jD, bb, jE, eD, jF, N i
	var jG, O, eE, eF, eG, j, r, jH, eH, eI, c6, eJ, eK, eL, jI, jJ i
	var eM, jK, jL, bc, jM, jN, jO, eN, jP, jQ, bd, jR, jS, be, jT, eO i
	var jU, bf, jV, eP, jW, P, jX, Q, eQ, eR, eS, bg, eT, c7, bh, c8 i
	var c9, da, eU, db, jY, eV, eW, dc, eX, R, eY, eZ, e0, jZ, j0, e1 i
	var j1, j2, bi, j3, j4, j5, e2, j6, j7, bj, j8, j9, bk, ka, e3, kb i
	var bl, kc, e4, kd, T, ke, U, e5, e6, e7, k, s, kf, e8, e9, dd i
	var fa, fb, kg, kh, fc, ki, kj, bm, kk, kl, km, fd, kn, ko, bn, kp i
	var kq, bo, kr, fe, ks, bp, kt, ff, ku, V, kv, W, fg, fh, fi, bq i
	var fj, X, fk, fl, de, df, fm, fn, fo, fp, fq, dg, fr, fs, ft, fu i
	var kw, kx, fv, ky, kz, br, kA, kB, kC, fw, kD, kE, bs, kF, kG, bt i
	var kH, fx, kI, bu, kJ, fy, kK, Y, kL, Z, fz, fA, fB, l, t, kM i
	var fC, fD, f, dh, kN, bv, kO, fE, fF, fG, fH, fI, fJ, kP, kQ, fK i
	var kR, kS, bw, kT, kU, kV, fL, kW, kX, bx, kY, kZ, by, k0, fM, k1 i
	var bz, k2, fN, k3, aa, k4, ab, fO, fP, fQ, bA, fR, di, bB, dj, fS i
	var dk, dl, dm, k5, fT, fU, fV, k6, k7, fW, k8, k9, bC, la, lb, lc i
	var fX, ld, le, bD, lf, lg, bE, lh, fY, li, bF, lj, fZ, lk, ac, ll i
	var ad, f0, f1, f2, bG, f3, n, lm, f4, ln, f5, lo, lp, lq, lr, ls i
	var ae, f6, f7, f8, lt, lu, f9, lv, lw, bH, lx, ly, lz, ga, lA, lB i
	var bI, lC, lD, bJ, lE, gb, lF, bK, lG, gc, lH, af, lI, ag, gd, ge i
	var gf, bL, gg, gh, d, lJ, lK, gi, lL, lM, bM, lN, lO, lP, gj, lQ i
	var lR, bN, lS, lT, bO, lU, gk, lV, bP, lW, gl, lX, ah, lY, ai, gm i
	var gn, gp, bQ, gq, w, gr, lZ, l4, gs, l5, l6, bR, l7, l8, l9, gt i
	var ma, mb, bS, mc, md, bT, me, gu, mf, bU, mg, gv, mh, aj, mi, ak i
	var gw, gx, gy, bV, gz, gA, dn, gB, mj, mk, gC, ml, mm, bW, mn, mo i
	var mp, gD, mq, mr, bX, ms, mt, bY, mu, gE, mv, bZ, mw, gF, mx, al i
	var my, am, gG, gH, gI, b0, gJ, x, gK, do, gL, mz, mA, gM, mB, mC i
	var b1, mD, mE, mF, gN, mG, mH, b2, mI, mJ, b3, mK, gO, mL, b4, mM i
	var gP, mN, an, mO, ao, gQ, gR, gS, b5, gT, dp, b6, b7, mP, mQ, gU i
	var ap, gV, mR, mS, gW, mT, mU, b8, mV, mW, mX, gX, mY, mZ, b9, m0 i
	var m1, ca, m2, gY, m3, cb, m4, gZ, m5, aq, m6, ar, g0, g1, g2, cc i
	var g3, g4, cd, g5, m7, m8, g6, m9, na, ce, nb, nc, nd, g7, ne, nf i
	var cf, ng, nh, cg, ni, g8, nj, ch, nk, g9, nl, as, nm, at, ha, hb i
	var hc, ci, hd, dq, dr, nn, e, ds, he, dt, hf, no, np, hg, nq, nr i
	var cj, ns, nt, nu, hh, nv, nw, ck, nx, ny, cl, nz, hi, nA, cm, nB i
	var hj, nC, au, nD, av, hk, hl, hm, cn, hn, aw, co, du, ho, nE, nF i
	var hp, nG, nH, cp, nI, nJ, nK, hq, nL, nM, cq, nN, nO, cr, nP, hr i
	var nQ, cs, nR, hs, nS, ax, nT, ay, ht, hu, hv, ct, hw, hx, dv, hy i
	var nU, nV, hz, nW, nX, cu, nY, nZ, n0, hA, n1, n2, cv, n3, n4, cw i
	var n5, hB, n6, cx, n7, hC, n8, az, n9, aA, hD, hE, hF, cy, hG, aB i
	var cz, cA, oa, ob, dw, cB, hH, oc, od, hI, oe, of, cC, og, oh, oi i
	var hJ, oj, ok, cD, ol, om, cE, on, hK, oo, cF, op, hL, oq, aC, or i
	var aD, hM, hN, hO, cG, hP, hQ, cH, hR, os, ot, hS, ou, ov, cI, ow i
	var ox, oy, hT, oz, oA, cJ, oB, oC, cK, oD, hU, oE, cL, oF, hV, oG i
	var aE, oH, aF, hW, hX, hY, cM, hZ, g, oI, h0, oJ, h1, oK, oL, oM i
	var oN i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = id, ig, iy, iA, iP, iR, i5, i7, jm, jo, jC, jE, jH, jT, jV, ka
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kc, kf, kr, kt, kH, kJ, kM, k0, k2, lh, lj, lE, lG, lU, lW, me
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mg, mu, mw, mK, mM, m2, m4, ni, nk, nz, nB, nP, nR, n5, n7, on
	_, _, _ = op, oD, oF
	dx = l0
	c = l1
	dy = l2
	dz = l3
H:
	cN = c + -4
	b = dx
	y = dy
	z = dz
c:
	h = (c - b) >> 2
	switch h {
	case 0, 1:
		goto b
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	default:
	}
	if 23 < h {
		goto M
	}
	cP = b + 4
	dK = base.B2i32(b == c) | base.B2i32(cP == c)
	if z&1 == 0 {
		goto N
	}
	if dK != 0 {
		goto b
	}
	cR = 0
	cS = cP
	cU = b
	cQ = cR
	aL = cS
	cT = cU
O:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 4, 4)))
	in = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4)))
	io = *I(p.Add(a, base.MemoryEA(m, v(u(in+-48)), 0, 4)))
	dN = dM + io
	ip = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 4)))
	iq = *I(p.Add(a, base.MemoryEA(m, v(u(ip)), 20, 4)))
	aM = m.T0[iq].(func(*base.Module, i) i)(m, dN)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	is = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 4)))
	it = *I(p.Add(a, base.MemoryEA(m, v(u(is+-48)), 0, 4)))
	dO = dL + it
	iu = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 4)))
	iv = *I(p.Add(a, base.MemoryEA(m, v(u(iu)), 20, 4)))
	aN = m.T0[iv].(func(*base.Module, i) i)(m, dO)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(aM)), 11, 1))))
	iy = base.B2i32(aO < 0)
	if aO < 0 {
		goto P
	}
	dP = aM
Q:
	iz = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(aN)), 11, 1))))
	iA = base.B2i32(aP < 0)
	if aP < 0 {
		goto R
	}
	dQ = aN
S:
	iB = *I(p.Add(a, v(u(aN))+4))
	if aP < 0 {
		goto T
	}
	C = aP
U:
	iC = *I(p.Add(a, v(u(aM))+4))
	if aO < 0 {
		goto V
	}
	D = aO
W:
	if u(C) < u(D) {
		goto X
	}
	dR = D
Y:
	dS = Fn9463(m, dP, dQ, dR)
	a = m.M
	if dS != 0 {
		aQ = dS
		goto f
	}
	if D == C {
		aQ = 0
		goto f
	}
	if u(D) < u(C) {
		goto Z
	}
	dT = 1
aa:
	aQ = dT
f:
	dU = 0
	if -1 < base.I32_extend8_s(base.B2i32(dU < aQ)-base.B2i32(aQ < dU)) {
		goto ab
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aR = cQ
ac:
	dV = b + aR
	iD = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dV+4)), 0, 4))) = iD
	if aR != 0 {
		goto ad
	}
	d7 = b
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(d7)), 0, 4))) = cV
ab:
	d8 = 4
	d9 = aL + d8
	if d9 != c {
		cR = cQ + d8
		cS = d9
		cU = aL
		cQ = cR
		aL = cS
		cT = cU
		goto O
	}
b:
	return
J:
	Fn56289(m, b, b+4, c+-4)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	goto b
L:
	Fn56288(m, b, b+4, b+8, b+12, c+-4)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	return
K:
	Fn56287(m, b, b+4, b+8, c+-4)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	return
I:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cO = c + -4
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 4)))
	h2 = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 4)))
	h3 = *I(p.Add(a, base.MemoryEA(m, v(u(h2+-48)), 0, 4)))
	dC = dB + h3
	h4 = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4)))
	h5 = *I(p.Add(a, base.MemoryEA(m, v(u(h4)), 20, 4)))
	aG = m.T0[h5].(func(*base.Module, i) i)(m, dC)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 0, 4)))
	h8 = *I(p.Add(a, base.MemoryEA(m, v(u(h7+-48)), 0, 4)))
	dD = dA + h8
	h9 = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 4)))
	ia = *I(p.Add(a, base.MemoryEA(m, v(u(h9)), 20, 4)))
	aH = m.T0[ia].(func(*base.Module, i) i)(m, dD)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(aG)), 11, 1))))
	id = base.B2i32(aI < 0)
	if aI < 0 {
		goto af
	}
	dE = aG
ag:
	ie = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aH)), 11, 1))))
	ig = base.B2i32(aJ < 0)
	if aJ < 0 {
		goto ah
	}
	dF = aH
ai:
	ih = *I(p.Add(a, v(u(aH))+4))
	if aJ < 0 {
		goto aj
	}
	A = aJ
ak:
	ii = *I(p.Add(a, v(u(aG))+4))
	if aI < 0 {
		goto al
	}
	B = aI
am:
	if u(A) < u(B) {
		goto an
	}
	dG = B
ao:
	dH = Fn9463(m, dE, dF, dG)
	a = m.M
	if dH != 0 {
		aK = dH
		goto g
	}
	if B == A {
		aK = 0
		goto g
	}
	if u(B) < u(A) {
		goto ap
	}
	dI = 1
aq:
	aK = dI
g:
	dJ = 0
	if -1 < base.I32_extend8_s(base.B2i32(dJ < aK)-base.B2i32(aK < dJ)) {
		goto b
	}
	ij = *I(p.Add(a, u(b)))
	ik = *I(p.Add(a, u(cO)))
	*I(p.Add(a, u(b))) = ik
	*I(p.Add(a, u(cO))) = ij
	return
a:
	return
af:
	dE = ic
	goto ag
ah:
	dF = ie
	goto ai
aj:
	A = ih
	goto ak
al:
	B = ii
	goto am
an:
	dG = A
	goto ao
ap:
	dI = -1
	goto aq
M:
	if y != 0 {
		goto ar
	}
	if b == c {
		goto b
	}
	c2 = i(u(h+-2) >> 1)
	q = c2
as:
	if c2 < q {
		goto h
	}
	c3 = 2
	c4 = b + q<<(uint(c3)%32)
	ev = 1
	ew = q << (uint(ev) % 32)
	c5 = ew | ev
	L = b + c5<<(uint(c3)%32)
	ex = ew + c3
	if h <= ex {
		c6 = L
		eJ = c5
		goto at
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	ez = *I(p.Add(a, u(L)))
	jr = *I(p.Add(a, base.MemoryEA(m, v(u(ez)), 0, 4)))
	js = *I(p.Add(a, base.MemoryEA(m, v(u(jr+-48)), 0, 4)))
	eA = ez + js
	jt = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 0, 4)))
	ju = *I(p.Add(a, base.MemoryEA(m, v(u(jt)), 20, 4)))
	a8 = m.T0[ju].(func(*base.Module, i) i)(m, eA)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 0, 4)))
	jx = *I(p.Add(a, base.MemoryEA(m, v(u(jw+-48)), 0, 4)))
	eB = ey + jx
	jy = *I(p.Add(a, base.MemoryEA(m, v(u(eB)), 0, 4)))
	jz = *I(p.Add(a, base.MemoryEA(m, v(u(jy)), 20, 4)))
	a9 = m.T0[jz].(func(*base.Module, i) i)(m, eB)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	jB = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(a8)), 11, 1))))
	jC = base.B2i32(ba < 0)
	if ba < 0 {
		goto au
	}
	eC = a8
av:
	jD = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(a9)), 11, 1))))
	jE = base.B2i32(bb < 0)
	if bb < 0 {
		goto aw
	}
	eD = a9
ax:
	jF = *I(p.Add(a, v(u(a9))+4))
	if bb < 0 {
		goto ay
	}
	N = bb
az:
	jG = *I(p.Add(a, v(u(a8))+4))
	if ba < 0 {
		goto aA
	}
	O = ba
aB:
	if u(N) < u(O) {
		goto aC
	}
	eE = O
aD:
	eF = Fn9463(m, eC, eD, eE)
	a = m.M
	if eF != 0 {
		j = eF
		goto i
	}
	if O == N {
		j = 0
		goto i
	}
	if u(O) < u(N) {
		goto aE
	}
	eG = 1
aF:
	j = eG
i:
	r = 0
	jH = base.B2i32(base.I32_extend8_s(base.B2i32(r < j)-base.B2i32(j < r)) < 0)
	if base.I32_extend8_s(base.B2i32(r < j)-base.B2i32(j < r)) < 0 {
		goto aG
	}
	eH = c5
aH:
	if base.I32_extend8_s(base.B2i32(r < j)-base.B2i32(j < r)) < 0 {
		goto aI
	}
	eI = L
aJ:
	c6 = eI
	eJ = eH
at:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 4)))
	jI = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 4)))
	jJ = *I(p.Add(a, base.MemoryEA(m, v(u(jI+-48)), 0, 4)))
	eM = eL + jJ
	jK = *I(p.Add(a, base.MemoryEA(m, v(u(eM)), 0, 4)))
	jL = *I(p.Add(a, base.MemoryEA(m, v(u(jK)), 20, 4)))
	bc = m.T0[jL].(func(*base.Module, i) i)(m, eM)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	jN = *I(p.Add(a, base.MemoryEA(m, v(u(eK)), 0, 4)))
	jO = *I(p.Add(a, base.MemoryEA(m, v(u(jN+-48)), 0, 4)))
	eN = eK + jO
	jP = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 0, 4)))
	jQ = *I(p.Add(a, base.MemoryEA(m, v(u(jP)), 20, 4)))
	bd = m.T0[jQ].(func(*base.Module, i) i)(m, eN)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(bc)), 11, 1))))
	jT = base.B2i32(be < 0)
	if be < 0 {
		goto aK
	}
	eO = bc
aL:
	jU = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(bd)), 11, 1))))
	jV = base.B2i32(bf < 0)
	if bf < 0 {
		goto aM
	}
	eP = bd
aN:
	jW = *I(p.Add(a, v(u(bd))+4))
	if bf < 0 {
		goto aO
	}
	P = bf
aP:
	jX = *I(p.Add(a, v(u(bc))+4))
	if be < 0 {
		goto aQ
	}
	Q = be
aR:
	if u(P) < u(Q) {
		goto aS
	}
	eQ = Q
aT:
	eR = Fn9463(m, eO, eP, eQ)
	a = m.M
	if eR != 0 {
		bg = eR
		goto j
	}
	if Q == P {
		bg = 0
		goto j
	}
	if u(Q) < u(P) {
		goto aU
	}
	eS = 1
aV:
	bg = eS
j:
	eT = 0
	if base.I32_extend8_s(base.B2i32(eT < bg)-base.B2i32(bg < eT)) < 0 {
		goto h
	}
	c7 = *I(p.Add(a, u(c4)))
	c8 = c6
	da = eJ
	db = c4
	bh = c8
	c9 = da
	eU = db
aW:
	jY = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(eU)), 0, 4))) = jY
	if c2 < c9 {
		goto aX
	}
	eV = 1
	eW = c9 << (uint(eV) % 32)
	dc = eW | eV
	eX = 2
	R = b + dc<<(uint(eX)%32)
	eY = eW + eX
	if h <= eY {
		dd = R
		fa = dc
		goto aY
	}
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	e0 = *I(p.Add(a, u(R)))
	jZ = *I(p.Add(a, base.MemoryEA(m, v(u(e0)), 0, 4)))
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(jZ+-48)), 0, 4)))
	e1 = e0 + j0
	j1 = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 0, 4)))
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(j1)), 20, 4)))
	bi = m.T0[j2].(func(*base.Module, i) i)(m, e1)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	j4 = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 0, 4)))
	j5 = *I(p.Add(a, base.MemoryEA(m, v(u(j4+-48)), 0, 4)))
	e2 = eZ + j5
	j6 = *I(p.Add(a, base.MemoryEA(m, v(u(e2)), 0, 4)))
	j7 = *I(p.Add(a, base.MemoryEA(m, v(u(j6)), 20, 4)))
	bj = m.T0[j7].(func(*base.Module, i) i)(m, e2)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(bi)), 11, 1))))
	ka = base.B2i32(bk < 0)
	if bk < 0 {
		goto aZ
	}
	e3 = bi
a0:
	kb = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(bj)), 11, 1))))
	kc = base.B2i32(bl < 0)
	if bl < 0 {
		goto a1
	}
	e4 = bj
a2:
	kd = *I(p.Add(a, v(u(bj))+4))
	if bl < 0 {
		goto a3
	}
	T = bl
a4:
	ke = *I(p.Add(a, v(u(bi))+4))
	if bk < 0 {
		goto a5
	}
	U = bk
a6:
	if u(T) < u(U) {
		goto a7
	}
	e5 = U
a8:
	e6 = Fn9463(m, e3, e4, e5)
	a = m.M
	if e6 != 0 {
		k = e6
		goto k
	}
	if U == T {
		k = 0
		goto k
	}
	if u(U) < u(T) {
		goto a9
	}
	e7 = 1
ba:
	k = e7
k:
	s = 0
	kf = base.B2i32(base.I32_extend8_s(base.B2i32(s < k)-base.B2i32(k < s)) < 0)
	if base.I32_extend8_s(base.B2i32(s < k)-base.B2i32(k < s)) < 0 {
		goto bb
	}
	e8 = dc
bc:
	if base.I32_extend8_s(base.B2i32(s < k)-base.B2i32(k < s)) < 0 {
		goto bd
	}
	e9 = R
be:
	dd = e9
	fa = e8
aY:
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 4)))
	kg = *I(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 4)))
	kh = *I(p.Add(a, base.MemoryEA(m, v(u(kg+-48)), 0, 4)))
	fc = fb + kh
	ki = *I(p.Add(a, base.MemoryEA(m, v(u(fc)), 0, 4)))
	kj = *I(p.Add(a, base.MemoryEA(m, v(u(ki)), 20, 4)))
	bm = m.T0[kj].(func(*base.Module, i) i)(m, fc)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	kl = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 4)))
	km = *I(p.Add(a, base.MemoryEA(m, v(u(kl+-48)), 0, 4)))
	fd = c7 + km
	kn = *I(p.Add(a, base.MemoryEA(m, v(u(fd)), 0, 4)))
	ko = *I(p.Add(a, base.MemoryEA(m, v(u(kn)), 20, 4)))
	bn = m.T0[ko].(func(*base.Module, i) i)(m, fd)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(bm)), 11, 1))))
	kr = base.B2i32(bo < 0)
	if bo < 0 {
		goto bf
	}
	fe = bm
bg:
	ks = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(bn)), 11, 1))))
	kt = base.B2i32(bp < 0)
	if bp < 0 {
		goto bh
	}
	ff = bn
bi:
	ku = *I(p.Add(a, v(u(bn))+4))
	if bp < 0 {
		goto bj
	}
	V = bp
bk:
	kv = *I(p.Add(a, v(u(bm))+4))
	if bo < 0 {
		goto bl
	}
	W = bo
bm:
	if u(V) < u(W) {
		goto bn
	}
	fg = W
bo:
	fh = Fn9463(m, fe, ff, fg)
	a = m.M
	if fh != 0 {
		bq = fh
		goto l
	}
	if W == V {
		bq = 0
		goto l
	}
	if u(W) < u(V) {
		goto bp
	}
	fi = 1
bq:
	bq = fi
l:
	fj = 0
	if -1 < base.I32_extend8_s(base.B2i32(fj < bq)-base.B2i32(bq < fj)) {
		c8 = dd
		da = fa
		db = bh
		bh = c8
		c9 = da
		eU = db
		goto aW
	}
aX:
	*I(p.Add(a, u(bh))) = c7
h:
	if q != 0 {
		q = q + -1
		goto as
	}
	X = h
	fk = c
br:
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	de = b
	df = 0
bs:
	fm = 1
	fn = df << (uint(fm) % 32)
	fo = fn | fm
	fp = 2
	fq = de + df<<(uint(fp)%32)
	dg = fq + 4
	fr = fn + fp
	if fr < X {
		goto bt
	}
	f = dg
	dh = fo
bu:
	kN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 4))) = kN
	if dh <= i(u(X+-2)>>1) {
		de = f
		df = dh
		goto bs
	}
	bv = fk + -4
	if f != bv {
		goto bv
	}
	*I(p.Add(a, u(f))) = fl
d:
	if 2 < X {
		X = X + -1
		fk = bv
		goto br
	}
	goto b
N:
	if dK != 0 {
		goto b
	}
	cX = b
	cY = cP
	c0 = b + -4
	cW = cX
	aX = cY
	cZ = c0
bw:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 4, 4)))
	iU = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 4)))
	iV = *I(p.Add(a, base.MemoryEA(m, v(u(iU+-48)), 0, 4)))
	ec = eb + iV
	iW = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 4)))
	iX = *I(p.Add(a, base.MemoryEA(m, v(u(iW)), 20, 4)))
	aY = m.T0[iX].(func(*base.Module, i) i)(m, ec)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 0, 4)))
	i0 = *I(p.Add(a, base.MemoryEA(m, v(u(iZ+-48)), 0, 4)))
	ed = ea + i0
	i1 = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 4)))
	i2 = *I(p.Add(a, base.MemoryEA(m, v(u(i1)), 20, 4)))
	aZ = m.T0[i2].(func(*base.Module, i) i)(m, ed)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aY)), 11, 1))))
	i5 = base.B2i32(a0 < 0)
	if a0 < 0 {
		goto bx
	}
	ee = aY
by:
	i6 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aZ)), 11, 1))))
	i7 = base.B2i32(a1 < 0)
	if a1 < 0 {
		goto bz
	}
	ef = aZ
bA:
	i8 = *I(p.Add(a, v(u(aZ))+4))
	if a1 < 0 {
		goto bB
	}
	G = a1
bC:
	i9 = *I(p.Add(a, v(u(aY))+4))
	if a0 < 0 {
		goto bD
	}
	H = a0
bE:
	if u(G) < u(H) {
		goto bF
	}
	eg = H
bG:
	eh = Fn9463(m, ee, ef, eg)
	a = m.M
	if eh != 0 {
		a2 = eh
		goto m
	}
	if H == G {
		a2 = 0
		goto m
	}
	if u(H) < u(G) {
		goto bH
	}
	ei = 1
bI:
	a2 = ei
m:
	ej = 0
	if -1 < base.I32_extend8_s(base.B2i32(ej < a2)-base.B2i32(a2 < ej)) {
		goto bJ
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	o = cZ
bK:
	ja = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4))) = ja
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	jb = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 4)))
	jc = *I(p.Add(a, base.MemoryEA(m, v(u(jb+-48)), 0, 4)))
	el = c1 + jc
	jd = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 0, 4)))
	je = *I(p.Add(a, base.MemoryEA(m, v(u(jd)), 20, 4)))
	a3 = m.T0[je].(func(*base.Module, i) i)(m, el)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4)))
	jh = *I(p.Add(a, base.MemoryEA(m, v(u(jg+-48)), 0, 4)))
	em = ek + jh
	ji = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 4)))
	jj = *I(p.Add(a, base.MemoryEA(m, v(u(ji)), 20, 4)))
	a4 = m.T0[jj].(func(*base.Module, i) i)(m, em)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	jl = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a3)), 11, 1))))
	jm = base.B2i32(a5 < 0)
	if a5 < 0 {
		goto bL
	}
	en = a3
bM:
	jn = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a4)), 11, 1))))
	jo = base.B2i32(a6 < 0)
	if a6 < 0 {
		goto bN
	}
	eo = a4
bO:
	jp = *I(p.Add(a, v(u(a4))+4))
	if a6 < 0 {
		goto bP
	}
	J = a6
bQ:
	jq = *I(p.Add(a, v(u(a3))+4))
	if a5 < 0 {
		goto bR
	}
	K = a5
bS:
	if u(J) < u(K) {
		goto bT
	}
	ep = K
bU:
	eq = Fn9463(m, en, eo, ep)
	a = m.M
	if eq != 0 {
		a7 = eq
		goto n
	}
	if K == J {
		a7 = 0
		goto n
	}
	if u(K) < u(J) {
		goto bV
	}
	er = 1
bW:
	a7 = er
n:
	es = 0
	if base.I32_extend8_s(base.B2i32(es < a7)-base.B2i32(a7 < es)) < 0 {
		o = o + -4
		goto bK
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4))) = c1
bJ:
	et = 4
	eu = aX + et
	if eu != c {
		cX = aX
		cY = eu
		c0 = cZ + et
		cW = cX
		aX = cY
		cZ = c0
		goto bw
	}
	goto b
P:
	dP = ix
	goto Q
R:
	dQ = iz
	goto S
T:
	C = iB
	goto U
V:
	D = iC
	goto W
X:
	dR = C
	goto Y
Z:
	dT = -1
	goto aa
bX:
	d7 = dX + 4
	goto ae
ad:
	dW = aR + -4
	dX = dW + b
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 0, 4)))
	iE = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4)))
	iF = *I(p.Add(a, base.MemoryEA(m, v(u(iE+-48)), 0, 4)))
	dZ = cV + iF
	iG = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 4)))
	iH = *I(p.Add(a, base.MemoryEA(m, v(u(iG)), 20, 4)))
	aS = m.T0[iH].(func(*base.Module, i) i)(m, dZ)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 0, 4)))
	iK = *I(p.Add(a, base.MemoryEA(m, v(u(iJ+-48)), 0, 4)))
	d0 = dY + iK
	iL = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 0, 4)))
	iM = *I(p.Add(a, base.MemoryEA(m, v(u(iL)), 20, 4)))
	aT = m.T0[iM].(func(*base.Module, i) i)(m, d0)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(aS)), 11, 1))))
	iP = base.B2i32(aU < 0)
	if aU < 0 {
		goto bY
	}
	d1 = aS
bZ:
	iQ = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(aT)), 11, 1))))
	iR = base.B2i32(aV < 0)
	if aV < 0 {
		goto b0
	}
	d2 = aT
b1:
	iS = *I(p.Add(a, v(u(aT))+4))
	if aV < 0 {
		goto b2
	}
	E = aV
b3:
	iT = *I(p.Add(a, v(u(aS))+4))
	if aU < 0 {
		goto b4
	}
	F = aU
b5:
	if u(E) < u(F) {
		goto b6
	}
	d3 = F
b7:
	d4 = Fn9463(m, d1, d2, d3)
	a = m.M
	if d4 != 0 {
		aW = d4
		goto o
	}
	if F == E {
		aW = 0
		goto o
	}
	if u(F) < u(E) {
		goto b8
	}
	d5 = 1
b9:
	aW = d5
o:
	d6 = 0
	if base.I32_extend8_s(base.B2i32(d6 < aW)-base.B2i32(aW < d6)) < 0 {
		aR = dW
		goto ac
	}
	goto bX
bY:
	d1 = iO
	goto bZ
b0:
	d2 = iQ
	goto b1
b2:
	E = iS
	goto b3
b4:
	F = iT
	goto b5
b6:
	d3 = E
	goto b7
b8:
	d5 = -1
	goto b9
bx:
	ee = i4
	goto by
bz:
	ef = i6
	goto bA
bB:
	G = i8
	goto bC
bD:
	H = i9
	goto bE
bF:
	eg = G
	goto bG
bH:
	ei = -1
	goto bI
bL:
	en = jl
	goto bM
bN:
	eo = jn
	goto bO
bP:
	J = jp
	goto bQ
bR:
	K = jq
	goto bS
bT:
	ep = J
	goto bU
bV:
	er = -1
	goto bW
ar:
	n = b + h<<1&-4
	if u(h) < 129 {
		goto ca
	}
	Fn56289(m, b, n, cN)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	f4 = n + -4
	Fn56289(m, b+4, f4, c+-8)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	f5 = n + 4
	Fn56289(m, b+8, f5, c+-12)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	Fn56289(m, f4, n, f5)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	lr = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(b))) = lr
	*I(p.Add(a, u(n))) = lq
cb:
	ae = y + -1
	f6 = z & 1
	if f6 != 0 {
		goto p
	}
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	lt = *I(p.Add(a, base.MemoryEA(m, v(u(f8)), 0, 4)))
	lu = *I(p.Add(a, base.MemoryEA(m, v(u(lt+-48)), 0, 4)))
	f9 = f8 + lu
	lv = *I(p.Add(a, base.MemoryEA(m, v(u(f9)), 0, 4)))
	lw = *I(p.Add(a, base.MemoryEA(m, v(u(lv)), 20, 4)))
	bH = m.T0[lw].(func(*base.Module, i) i)(m, f9)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	ly = *I(p.Add(a, base.MemoryEA(m, v(u(f7)), 0, 4)))
	lz = *I(p.Add(a, base.MemoryEA(m, v(u(ly+-48)), 0, 4)))
	ga = f7 + lz
	lA = *I(p.Add(a, base.MemoryEA(m, v(u(ga)), 0, 4)))
	lB = *I(p.Add(a, base.MemoryEA(m, v(u(lA)), 20, 4)))
	bI = m.T0[lB].(func(*base.Module, i) i)(m, ga)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	lD = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(bH)), 11, 1))))
	lE = base.B2i32(bJ < 0)
	if bJ < 0 {
		goto cc
	}
	gb = bH
cd:
	lF = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(bI)), 11, 1))))
	lG = base.B2i32(bK < 0)
	if bK < 0 {
		goto ce
	}
	gc = bI
cf:
	lH = *I(p.Add(a, v(u(bI))+4))
	if bK < 0 {
		goto cg
	}
	af = bK
ch:
	lI = *I(p.Add(a, v(u(bH))+4))
	if bJ < 0 {
		goto ci
	}
	ag = bJ
cj:
	if u(af) < u(ag) {
		goto ck
	}
	gd = ag
cl:
	ge = Fn9463(m, gb, gc, gd)
	a = m.M
	if ge != 0 {
		bL = ge
		goto q
	}
	if ag == af {
		bL = 0
		goto q
	}
	if u(ag) < u(af) {
		goto cm
	}
	gf = 1
cn:
	bL = gf
q:
	gg = 0
	if base.I32_extend8_s(base.B2i32(gg < bL)-base.B2i32(bL < gg)) < 0 {
		goto p
	}
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	d = *I(p.Add(a, u(b)))
	lJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	lK = *I(p.Add(a, base.MemoryEA(m, v(u(lJ+-48)), 0, 4)))
	gi = d + lK
	lL = *I(p.Add(a, base.MemoryEA(m, v(u(gi)), 0, 4)))
	lM = *I(p.Add(a, base.MemoryEA(m, v(u(lL)), 20, 4)))
	bM = m.T0[lM].(func(*base.Module, i) i)(m, gi)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *I(p.Add(a, base.MemoryEA(m, v(u(gh)), 0, 4)))
	lP = *I(p.Add(a, base.MemoryEA(m, v(u(lO+-48)), 0, 4)))
	gj = gh + lP
	lQ = *I(p.Add(a, base.MemoryEA(m, v(u(gj)), 0, 4)))
	lR = *I(p.Add(a, base.MemoryEA(m, v(u(lQ)), 20, 4)))
	bN = m.T0[lR].(func(*base.Module, i) i)(m, gj)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(bM)), 11, 1))))
	lU = base.B2i32(bO < 0)
	if bO < 0 {
		goto co
	}
	gk = bM
cp:
	lV = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(bN)), 11, 1))))
	lW = base.B2i32(bP < 0)
	if bP < 0 {
		goto cq
	}
	gl = bN
cr:
	lX = *I(p.Add(a, v(u(bN))+4))
	if bP < 0 {
		goto cs
	}
	ah = bP
ct:
	lY = *I(p.Add(a, v(u(bM))+4))
	if bO < 0 {
		goto cu
	}
	ai = bO
cv:
	if u(ah) < u(ai) {
		goto cw
	}
	gm = ai
cx:
	gn = Fn9463(m, gk, gl, gm)
	a = m.M
	if gn != 0 {
		bQ = gn
		goto r
	}
	if ai == ah {
		bQ = 0
		goto r
	}
	if u(ai) < u(ah) {
		goto cy
	}
	gp = 1
cz:
	bQ = gp
r:
	gq = 0
	if base.I32_extend8_s(base.B2i32(gq < bQ)-base.B2i32(bQ < gq)) < 0 {
		goto cA
	}
	w = b + 4
cB:
	if u(c) <= u(w) {
		x = w
		goto s
	}
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	lZ = *I(p.Add(a, u(d)))
	l4 = *I(p.Add(a, base.MemoryEA(m, v(u(lZ+-48)), 0, 4)))
	gs = d + l4
	l5 = *I(p.Add(a, base.MemoryEA(m, v(u(gs)), 0, 4)))
	l6 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	bR = m.T0[l6].(func(*base.Module, i) i)(m, gs)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = *I(p.Add(a, base.MemoryEA(m, v(u(gr)), 0, 4)))
	l9 = *I(p.Add(a, base.MemoryEA(m, v(u(l8+-48)), 0, 4)))
	gt = gr + l9
	ma = *I(p.Add(a, base.MemoryEA(m, v(u(gt)), 0, 4)))
	mb = *I(p.Add(a, base.MemoryEA(m, v(u(ma)), 20, 4)))
	bS = m.T0[mb].(func(*base.Module, i) i)(m, gt)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	md = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(bR)), 11, 1))))
	me = base.B2i32(bT < 0)
	if bT < 0 {
		goto cC
	}
	gu = bR
cD:
	mf = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(bS)), 11, 1))))
	mg = base.B2i32(bU < 0)
	if bU < 0 {
		goto cE
	}
	gv = bS
cF:
	mh = *I(p.Add(a, v(u(bS))+4))
	if bU < 0 {
		goto cG
	}
	aj = bU
cH:
	mi = *I(p.Add(a, v(u(bR))+4))
	if bT < 0 {
		goto cI
	}
	ak = bT
cJ:
	if u(aj) < u(ak) {
		goto cK
	}
	gw = ak
cL:
	gx = Fn9463(m, gu, gv, gw)
	a = m.M
	if gx != 0 {
		bV = gx
		goto t
	}
	if ak == aj {
		bV = 0
		goto t
	}
	if u(ak) < u(aj) {
		goto cM
	}
	gy = 1
cN:
	bV = gy
t:
	gz = 0
	if -1 < base.I32_extend8_s(base.B2i32(gz < bV)-base.B2i32(bV < gz)) {
		w = w + 4
		goto cB
	}
	x = w
s:
	if u(c) <= u(x) {
		dp = c
		goto cO
	}
	gK = c
cP:
	do = gK + -4
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	mz = *I(p.Add(a, u(d)))
	mA = *I(p.Add(a, base.MemoryEA(m, v(u(mz+-48)), 0, 4)))
	gM = d + mA
	mB = *I(p.Add(a, base.MemoryEA(m, v(u(gM)), 0, 4)))
	mC = *I(p.Add(a, base.MemoryEA(m, v(u(mB)), 20, 4)))
	b1 = m.T0[mC].(func(*base.Module, i) i)(m, gM)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *I(p.Add(a, base.MemoryEA(m, v(u(gL)), 0, 4)))
	mF = *I(p.Add(a, base.MemoryEA(m, v(u(mE+-48)), 0, 4)))
	gN = gL + mF
	mG = *I(p.Add(a, base.MemoryEA(m, v(u(gN)), 0, 4)))
	mH = *I(p.Add(a, base.MemoryEA(m, v(u(mG)), 20, 4)))
	b2 = m.T0[mH].(func(*base.Module, i) i)(m, gN)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b1)), 11, 1))))
	mK = base.B2i32(b3 < 0)
	if b3 < 0 {
		goto cQ
	}
	gO = b1
cR:
	mL = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b2)), 11, 1))))
	mM = base.B2i32(b4 < 0)
	if b4 < 0 {
		goto cS
	}
	gP = b2
cT:
	mN = *I(p.Add(a, v(u(b2))+4))
	if b4 < 0 {
		goto cU
	}
	an = b4
cV:
	mO = *I(p.Add(a, v(u(b1))+4))
	if b3 < 0 {
		goto cW
	}
	ao = b3
cX:
	if u(an) < u(ao) {
		goto cY
	}
	gQ = ao
cZ:
	gR = Fn9463(m, gO, gP, gQ)
	a = m.M
	if gR != 0 {
		b5 = gR
		goto u
	}
	if ao == an {
		b5 = 0
		goto u
	}
	if u(ao) < u(an) {
		goto c0
	}
	gS = 1
c1:
	b5 = gS
u:
	gT = 0
	if base.I32_extend8_s(base.B2i32(gT < b5)-base.B2i32(b5 < gT)) < 0 {
		gK = do
		goto cP
	}
	dp = do
cO:
	if u(dp) <= u(x) {
		dq = x
		goto c2
	}
	b6 = x
	b7 = dp
c3:
	mP = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	mQ = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	*I(p.Add(a, u(b6))) = mQ
	*I(p.Add(a, u(b7))) = mP
	gU = b6
c4:
	ap = gU + 4
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	mR = *I(p.Add(a, u(d)))
	mS = *I(p.Add(a, base.MemoryEA(m, v(u(mR+-48)), 0, 4)))
	gW = d + mS
	mT = *I(p.Add(a, base.MemoryEA(m, v(u(gW)), 0, 4)))
	mU = *I(p.Add(a, base.MemoryEA(m, v(u(mT)), 20, 4)))
	b8 = m.T0[mU].(func(*base.Module, i) i)(m, gW)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = *I(p.Add(a, base.MemoryEA(m, v(u(gV)), 0, 4)))
	mX = *I(p.Add(a, base.MemoryEA(m, v(u(mW+-48)), 0, 4)))
	gX = gV + mX
	mY = *I(p.Add(a, base.MemoryEA(m, v(u(gX)), 0, 4)))
	mZ = *I(p.Add(a, base.MemoryEA(m, v(u(mY)), 20, 4)))
	b9 = m.T0[mZ].(func(*base.Module, i) i)(m, gX)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	m1 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	ca = i(*S(p.Add(a, base.MemoryEA(m, v(u(b8)), 11, 1))))
	m2 = base.B2i32(ca < 0)
	if ca < 0 {
		goto c5
	}
	gY = b8
c6:
	m3 = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(b9)), 11, 1))))
	m4 = base.B2i32(cb < 0)
	if cb < 0 {
		goto c7
	}
	gZ = b9
c8:
	m5 = *I(p.Add(a, v(u(b9))+4))
	if cb < 0 {
		goto c9
	}
	aq = cb
da:
	m6 = *I(p.Add(a, v(u(b8))+4))
	if ca < 0 {
		goto db
	}
	ar = ca
dc:
	if u(aq) < u(ar) {
		goto dd
	}
	g0 = ar
de:
	g1 = Fn9463(m, gY, gZ, g0)
	a = m.M
	if g1 != 0 {
		cc = g1
		goto v
	}
	if ar == aq {
		cc = 0
		goto v
	}
	if u(ar) < u(aq) {
		goto df
	}
	g2 = 1
dg:
	cc = g2
v:
	g3 = 0
	if -1 < base.I32_extend8_s(base.B2i32(g3 < cc)-base.B2i32(cc < g3)) {
		gU = ap
		goto c4
	}
	g4 = b7
dh:
	cd = g4 + -4
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	m7 = *I(p.Add(a, u(d)))
	m8 = *I(p.Add(a, base.MemoryEA(m, v(u(m7+-48)), 0, 4)))
	g6 = d + m8
	m9 = *I(p.Add(a, base.MemoryEA(m, v(u(g6)), 0, 4)))
	na = *I(p.Add(a, base.MemoryEA(m, v(u(m9)), 20, 4)))
	ce = m.T0[na].(func(*base.Module, i) i)(m, g6)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	nc = *I(p.Add(a, base.MemoryEA(m, v(u(g5)), 0, 4)))
	nd = *I(p.Add(a, base.MemoryEA(m, v(u(nc+-48)), 0, 4)))
	g7 = g5 + nd
	ne = *I(p.Add(a, base.MemoryEA(m, v(u(g7)), 0, 4)))
	nf = *I(p.Add(a, base.MemoryEA(m, v(u(ne)), 20, 4)))
	cf = m.T0[nf].(func(*base.Module, i) i)(m, g7)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(ce)), 11, 1))))
	ni = base.B2i32(cg < 0)
	if cg < 0 {
		goto di
	}
	g8 = ce
dj:
	nj = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(cf)), 11, 1))))
	nk = base.B2i32(ch < 0)
	if ch < 0 {
		goto dk
	}
	g9 = cf
dl:
	nl = *I(p.Add(a, v(u(cf))+4))
	if ch < 0 {
		goto dm
	}
	as = ch
dn:
	nm = *I(p.Add(a, v(u(ce))+4))
	if cg < 0 {
		goto do
	}
	at = cg
dp:
	if u(as) < u(at) {
		goto dq
	}
	ha = at
dr:
	hb = Fn9463(m, g8, g9, ha)
	a = m.M
	if hb != 0 {
		ci = hb
		goto w
	}
	if at == as {
		ci = 0
		goto w
	}
	if u(at) < u(as) {
		goto ds
	}
	hc = 1
dt:
	ci = hc
w:
	hd = 0
	if base.I32_extend8_s(base.B2i32(hd < ci)-base.B2i32(ci < hd)) < 0 {
		g4 = cd
		goto dh
	}
	if u(ap) < u(cd) {
		b6 = ap
		b7 = cd
		goto c3
	}
	dq = ap
c2:
	dr = dq + -4
	if b == dr {
		goto du
	}
	nn = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 4)))
	*I(p.Add(a, u(b))) = nn
du:
	*I(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 4))) = d
	b = dq
	y = ae
	z = 0
	goto c
au:
	eC = jB
	goto av
aw:
	eD = jD
	goto ax
ay:
	N = jF
	goto az
aA:
	O = jG
	goto aB
aC:
	eE = N
	goto aD
aE:
	eG = -1
	goto aF
aG:
	eH = ex
	goto aH
aI:
	eI = L + 4
	goto aJ
aK:
	eO = jS
	goto aL
aM:
	eP = jU
	goto aN
aO:
	P = jW
	goto aP
aQ:
	Q = jX
	goto aR
aS:
	eQ = P
	goto aT
aU:
	eS = -1
	goto aV
aZ:
	e3 = j9
	goto a0
a1:
	e4 = kb
	goto a2
a3:
	T = kd
	goto a4
a5:
	U = ke
	goto a6
a7:
	e5 = T
	goto a8
a9:
	e7 = -1
	goto ba
bb:
	e8 = eY
	goto bc
bd:
	e9 = R + 4
	goto be
bf:
	fe = kq
	goto bg
bh:
	ff = ks
	goto bi
bj:
	V = ku
	goto bk
bl:
	W = kv
	goto bm
bn:
	fg = V
	goto bo
bp:
	fi = -1
	goto bq
bt:
	fs = fq + 8
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 0, 4)))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 4)))
	kw = *I(p.Add(a, base.MemoryEA(m, v(u(fu)), 0, 4)))
	kx = *I(p.Add(a, base.MemoryEA(m, v(u(kw+-48)), 0, 4)))
	fv = fu + kx
	ky = *I(p.Add(a, base.MemoryEA(m, v(u(fv)), 0, 4)))
	kz = *I(p.Add(a, base.MemoryEA(m, v(u(ky)), 20, 4)))
	br = m.T0[kz].(func(*base.Module, i) i)(m, fv)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	kB = *I(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 4)))
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(kB+-48)), 0, 4)))
	fw = ft + kC
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(fw)), 0, 4)))
	kE = *I(p.Add(a, base.MemoryEA(m, v(u(kD)), 20, 4)))
	bs = m.T0[kE].(func(*base.Module, i) i)(m, fw)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(br)), 11, 1))))
	kH = base.B2i32(bt < 0)
	if bt < 0 {
		goto dv
	}
	fx = br
dw:
	kI = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(bs)), 11, 1))))
	kJ = base.B2i32(bu < 0)
	if bu < 0 {
		goto dx
	}
	fy = bs
dy:
	kK = *I(p.Add(a, v(u(bs))+4))
	if bu < 0 {
		goto dz
	}
	Y = bu
dA:
	kL = *I(p.Add(a, v(u(br))+4))
	if bt < 0 {
		goto dB
	}
	Z = bt
dC:
	if u(Y) < u(Z) {
		goto dD
	}
	fz = Z
dE:
	fA = Fn9463(m, fx, fy, fz)
	a = m.M
	if fA != 0 {
		l = fA
		goto x
	}
	if Z == Y {
		l = 0
		goto x
	}
	if u(Z) < u(Y) {
		goto dF
	}
	fB = 1
dG:
	l = fB
x:
	t = 0
	kM = base.B2i32(base.I32_extend8_s(base.B2i32(t < l)-base.B2i32(l < t)) < 0)
	if base.I32_extend8_s(base.B2i32(t < l)-base.B2i32(l < t)) < 0 {
		goto dH
	}
	fC = fo
dI:
	if base.I32_extend8_s(base.B2i32(t < l)-base.B2i32(l < t)) < 0 {
		goto dJ
	}
	fD = dg
dK:
	f = fD
	dh = fC
	goto bu
dv:
	fx = kG
	goto dw
dx:
	fy = kI
	goto dy
dz:
	Y = kK
	goto dA
dB:
	Z = kL
	goto dC
dD:
	fz = Y
	goto dE
dF:
	fB = -1
	goto dG
dH:
	fC = fr
	goto dI
dJ:
	fD = fs
	goto dK
bv:
	kO = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	*I(p.Add(a, u(f))) = kO
	*I(p.Add(a, u(bv))) = fl
	fE = 2
	fF = (f - b + 4) >> (uint(fE) % 32)
	if fF < fE {
		goto d
	}
	fG = *I(p.Add(a, u(f)))
	fH = i(u(fF+-2) >> 1)
	fI = b + fH<<2
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(fI)), 0, 4)))
	kP = *I(p.Add(a, base.MemoryEA(m, v(u(fJ)), 0, 4)))
	kQ = *I(p.Add(a, base.MemoryEA(m, v(u(kP+-48)), 0, 4)))
	fK = fJ + kQ
	kR = *I(p.Add(a, base.MemoryEA(m, v(u(fK)), 0, 4)))
	kS = *I(p.Add(a, base.MemoryEA(m, v(u(kR)), 20, 4)))
	bw = m.T0[kS].(func(*base.Module, i) i)(m, fK)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	kU = *I(p.Add(a, base.MemoryEA(m, v(u(fG)), 0, 4)))
	kV = *I(p.Add(a, base.MemoryEA(m, v(u(kU+-48)), 0, 4)))
	fL = fG + kV
	kW = *I(p.Add(a, base.MemoryEA(m, v(u(fL)), 0, 4)))
	kX = *I(p.Add(a, base.MemoryEA(m, v(u(kW)), 20, 4)))
	bx = m.T0[kX].(func(*base.Module, i) i)(m, fL)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	kZ = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(bw)), 11, 1))))
	k0 = base.B2i32(by < 0)
	if by < 0 {
		goto dL
	}
	fM = bw
dM:
	k1 = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(bx)), 11, 1))))
	k2 = base.B2i32(bz < 0)
	if bz < 0 {
		goto dN
	}
	fN = bx
dO:
	k3 = *I(p.Add(a, v(u(bx))+4))
	if bz < 0 {
		goto dP
	}
	aa = bz
dQ:
	k4 = *I(p.Add(a, v(u(bw))+4))
	if by < 0 {
		goto dR
	}
	ab = by
dS:
	if u(aa) < u(ab) {
		goto dT
	}
	fO = ab
dU:
	fP = Fn9463(m, fM, fN, fO)
	a = m.M
	if fP != 0 {
		bA = fP
		goto y
	}
	if ab == aa {
		bA = 0
		goto y
	}
	if u(ab) < u(aa) {
		goto dV
	}
	fQ = 1
dW:
	bA = fQ
y:
	fR = 0
	if -1 < base.I32_extend8_s(base.B2i32(fR < bA)-base.B2i32(bA < fR)) {
		goto d
	}
	di = *I(p.Add(a, u(f)))
	dj = fI
	dk = f
	dm = fH
	bB = dj
	fS = dk
	dl = dm
dX:
	k5 = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fS)), 0, 4))) = k5
	if dl == 0 {
		goto dY
	}
	fT = i(u(dl+-1) >> 1)
	fU = b + fT<<2
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(fU)), 0, 4)))
	k6 = *I(p.Add(a, base.MemoryEA(m, v(u(fV)), 0, 4)))
	k7 = *I(p.Add(a, base.MemoryEA(m, v(u(k6+-48)), 0, 4)))
	fW = fV + k7
	k8 = *I(p.Add(a, base.MemoryEA(m, v(u(fW)), 0, 4)))
	k9 = *I(p.Add(a, base.MemoryEA(m, v(u(k8)), 20, 4)))
	bC = m.T0[k9].(func(*base.Module, i) i)(m, fW)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	lb = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 4)))
	lc = *I(p.Add(a, base.MemoryEA(m, v(u(lb+-48)), 0, 4)))
	fX = di + lc
	ld = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 4)))
	le = *I(p.Add(a, base.MemoryEA(m, v(u(ld)), 20, 4)))
	bD = m.T0[le].(func(*base.Module, i) i)(m, fX)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(bC)), 11, 1))))
	lh = base.B2i32(bE < 0)
	if bE < 0 {
		goto dZ
	}
	fY = bC
d0:
	li = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(bD)), 11, 1))))
	lj = base.B2i32(bF < 0)
	if bF < 0 {
		goto d1
	}
	fZ = bD
d2:
	lk = *I(p.Add(a, v(u(bD))+4))
	if bF < 0 {
		goto d3
	}
	ac = bF
d4:
	ll = *I(p.Add(a, v(u(bC))+4))
	if bE < 0 {
		goto d5
	}
	ad = bE
d6:
	if u(ac) < u(ad) {
		goto d7
	}
	f0 = ad
d8:
	f1 = Fn9463(m, fY, fZ, f0)
	a = m.M
	if f1 != 0 {
		bG = f1
		goto z
	}
	if ad == ac {
		bG = 0
		goto z
	}
	if u(ad) < u(ac) {
		goto d9
	}
	f2 = 1
ea:
	bG = f2
z:
	f3 = 0
	if base.I32_extend8_s(base.B2i32(f3 < bG)-base.B2i32(bG < f3)) < 0 {
		dj = fU
		dk = bB
		dm = fT
		bB = dj
		fS = dk
		dl = dm
		goto dX
	}
dY:
	*I(p.Add(a, u(bB))) = di
	goto d
dL:
	fM = kZ
	goto dM
dN:
	fN = k1
	goto dO
dP:
	aa = k3
	goto dQ
dR:
	ab = k4
	goto dS
dT:
	fO = aa
	goto dU
dV:
	fQ = -1
	goto dW
dZ:
	fY = lg
	goto d0
d1:
	fZ = li
	goto d2
d3:
	ac = lk
	goto d4
d5:
	ad = ll
	goto d6
d7:
	f0 = ac
	goto d8
d9:
	f2 = -1
	goto ea
ca:
	Fn56289(m, n, b, cN)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto cb
p:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ds = 0
eb:
	he = 4
	dt = ds + he
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(b+ds+he)), 0, 4)))
	no = *I(p.Add(a, base.MemoryEA(m, v(u(hf)), 0, 4)))
	np = *I(p.Add(a, base.MemoryEA(m, v(u(no+-48)), 0, 4)))
	hg = hf + np
	nq = *I(p.Add(a, base.MemoryEA(m, v(u(hg)), 0, 4)))
	nr = *I(p.Add(a, base.MemoryEA(m, v(u(nq)), 20, 4)))
	cj = m.T0[nr].(func(*base.Module, i) i)(m, hg)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	nt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	nu = *I(p.Add(a, base.MemoryEA(m, v(u(nt+-48)), 0, 4)))
	hh = e + nu
	nv = *I(p.Add(a, base.MemoryEA(m, v(u(hh)), 0, 4)))
	nw = *I(p.Add(a, base.MemoryEA(m, v(u(nv)), 20, 4)))
	ck = m.T0[nw].(func(*base.Module, i) i)(m, hh)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	ny = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(cj)), 11, 1))))
	nz = base.B2i32(cl < 0)
	if cl < 0 {
		goto ec
	}
	hi = cj
ed:
	nA = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(ck)), 11, 1))))
	nB = base.B2i32(cm < 0)
	if cm < 0 {
		goto ee
	}
	hj = ck
ef:
	nC = *I(p.Add(a, v(u(ck))+4))
	if cm < 0 {
		goto eg
	}
	au = cm
eh:
	nD = *I(p.Add(a, v(u(cj))+4))
	if cl < 0 {
		goto ei
	}
	av = cl
ej:
	if u(au) < u(av) {
		goto ek
	}
	hk = av
el:
	hl = Fn9463(m, hi, hj, hk)
	a = m.M
	if hl != 0 {
		cn = hl
		goto A
	}
	if av == au {
		cn = 0
		goto A
	}
	if u(av) < u(au) {
		goto em
	}
	hm = 1
en:
	cn = hm
A:
	hn = 0
	if base.I32_extend8_s(base.B2i32(hn < cn)-base.B2i32(cn < hn)) < 0 {
		ds = dt
		goto eb
	}
	aw = b + dt
	if dt != 4 {
		goto eo
	}
	co = c
ep:
	if u(co) <= u(aw) {
		aB = co
		goto B
	}
	du = co + -4
	ho = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 4)))
	nE = *I(p.Add(a, base.MemoryEA(m, v(u(ho)), 0, 4)))
	nF = *I(p.Add(a, base.MemoryEA(m, v(u(nE+-48)), 0, 4)))
	hp = ho + nF
	nG = *I(p.Add(a, base.MemoryEA(m, v(u(hp)), 0, 4)))
	nH = *I(p.Add(a, base.MemoryEA(m, v(u(nG)), 20, 4)))
	cp = m.T0[nH].(func(*base.Module, i) i)(m, hp)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	nJ = *I(p.Add(a, u(e)))
	nK = *I(p.Add(a, base.MemoryEA(m, v(u(nJ+-48)), 0, 4)))
	hq = e + nK
	nL = *I(p.Add(a, base.MemoryEA(m, v(u(hq)), 0, 4)))
	nM = *I(p.Add(a, base.MemoryEA(m, v(u(nL)), 20, 4)))
	cq = m.T0[nM].(func(*base.Module, i) i)(m, hq)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(cp)), 11, 1))))
	nP = base.B2i32(cr < 0)
	if cr < 0 {
		goto eq
	}
	hr = cp
er:
	nQ = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 4)))
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(cq)), 11, 1))))
	nR = base.B2i32(cs < 0)
	if cs < 0 {
		goto es
	}
	hs = cq
et:
	nS = *I(p.Add(a, v(u(cq))+4))
	if cs < 0 {
		goto eu
	}
	ax = cs
ev:
	nT = *I(p.Add(a, v(u(cp))+4))
	if cr < 0 {
		goto ew
	}
	ay = cr
ex:
	if u(ax) < u(ay) {
		goto ey
	}
	ht = ay
ez:
	hu = Fn9463(m, hr, hs, ht)
	a = m.M
	if hu != 0 {
		ct = hu
		goto C
	}
	if ay == ax {
		ct = 0
		goto C
	}
	if u(ay) < u(ax) {
		goto eA
	}
	hv = 1
eB:
	ct = hv
C:
	hw = 0
	if 0 <= base.I32_extend8_s(base.B2i32(hw < ct)-base.B2i32(ct < hw)) {
		co = du
		goto ep
	}
	aB = du
B:
	if u(aw) < u(aB) {
		goto eC
	}
	g = aw + -4
eD:
	if b == g {
		goto eE
	}
	oI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(b))) = oI
eE:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = e
	if u(aw) < u(aB) {
		goto e
	}
	h0 = Fn56290(m, b, g)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	h1 = g + 4
	oK = Fn56290(m, h1, c)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	if oK == 0 {
		goto eF
	}
	if h0 == 0 {
		dx = b
		c = g
		dy = ae
		dz = z
		goto H
	}
	goto b
cc:
	gb = lD
	goto cd
ce:
	gc = lF
	goto cf
cg:
	af = lH
	goto ch
ci:
	ag = lI
	goto cj
ck:
	gd = af
	goto cl
cm:
	gf = -1
	goto cn
cA:
	gA = b
eG:
	dn = gA + 4
	gB = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 4)))
	mj = *I(p.Add(a, u(d)))
	mk = *I(p.Add(a, base.MemoryEA(m, v(u(mj+-48)), 0, 4)))
	gC = d + mk
	ml = *I(p.Add(a, base.MemoryEA(m, v(u(gC)), 0, 4)))
	mm = *I(p.Add(a, base.MemoryEA(m, v(u(ml)), 20, 4)))
	bW = m.T0[mm].(func(*base.Module, i) i)(m, gC)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *I(p.Add(a, base.MemoryEA(m, v(u(gB)), 0, 4)))
	mp = *I(p.Add(a, base.MemoryEA(m, v(u(mo+-48)), 0, 4)))
	gD = gB + mp
	mq = *I(p.Add(a, base.MemoryEA(m, v(u(gD)), 0, 4)))
	mr = *I(p.Add(a, base.MemoryEA(m, v(u(mq)), 20, 4)))
	bX = m.T0[mr].(func(*base.Module, i) i)(m, gD)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	mt = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(bW)), 11, 1))))
	mu = base.B2i32(bY < 0)
	if bY < 0 {
		goto eH
	}
	gE = bW
eI:
	mv = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(bX)), 11, 1))))
	mw = base.B2i32(bZ < 0)
	if bZ < 0 {
		goto eJ
	}
	gF = bX
eK:
	mx = *I(p.Add(a, v(u(bX))+4))
	if bZ < 0 {
		goto eL
	}
	al = bZ
eM:
	my = *I(p.Add(a, v(u(bW))+4))
	if bY < 0 {
		goto eN
	}
	am = bY
eO:
	if u(al) < u(am) {
		goto eP
	}
	gG = am
eQ:
	gH = Fn9463(m, gE, gF, gG)
	a = m.M
	if gH != 0 {
		b0 = gH
		goto D
	}
	if am == al {
		b0 = 0
		goto D
	}
	if u(am) < u(al) {
		goto eR
	}
	gI = 1
eS:
	b0 = gI
D:
	gJ = 0
	if 0 <= base.I32_extend8_s(base.B2i32(gJ < b0)-base.B2i32(b0 < gJ)) {
		gA = dn
		goto eG
	}
	x = dn
	goto s
co:
	gk = lT
	goto cp
cq:
	gl = lV
	goto cr
cs:
	ah = lX
	goto ct
cu:
	ai = lY
	goto cv
cw:
	gm = ah
	goto cx
cy:
	gp = -1
	goto cz
cC:
	gu = md
	goto cD
cE:
	gv = mf
	goto cF
cG:
	aj = mh
	goto cH
cI:
	ak = mi
	goto cJ
cK:
	gw = aj
	goto cL
cM:
	gy = -1
	goto cN
eH:
	gE = mt
	goto eI
eJ:
	gF = mv
	goto eK
eL:
	al = mx
	goto eM
eN:
	am = my
	goto eO
eP:
	gG = al
	goto eQ
eR:
	gI = -1
	goto eS
cQ:
	gO = mJ
	goto cR
cS:
	gP = mL
	goto cT
cU:
	an = mN
	goto cV
cW:
	ao = mO
	goto cX
cY:
	gQ = an
	goto cZ
c0:
	gS = -1
	goto c1
c5:
	gY = m1
	goto c6
c7:
	gZ = m3
	goto c8
c9:
	aq = m5
	goto da
db:
	ar = m6
	goto dc
dd:
	g0 = aq
	goto de
df:
	g2 = -1
	goto dg
di:
	g8 = nh
	goto dj
dk:
	g9 = nj
	goto dl
dm:
	as = nl
	goto dn
do:
	at = nm
	goto dp
dq:
	ha = as
	goto dr
ds:
	hc = -1
	goto dt
ec:
	hi = ny
	goto ed
ee:
	hj = nA
	goto ef
eg:
	au = nC
	goto eh
ei:
	av = nD
	goto ej
ek:
	hk = au
	goto el
em:
	hm = -1
	goto en
eo:
	hx = c
eT:
	dv = hx + -4
	hy = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 4)))
	nU = *I(p.Add(a, base.MemoryEA(m, v(u(hy)), 0, 4)))
	nV = *I(p.Add(a, base.MemoryEA(m, v(u(nU+-48)), 0, 4)))
	hz = hy + nV
	nW = *I(p.Add(a, base.MemoryEA(m, v(u(hz)), 0, 4)))
	nX = *I(p.Add(a, base.MemoryEA(m, v(u(nW)), 20, 4)))
	cu = m.T0[nX].(func(*base.Module, i) i)(m, hz)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	nZ = *I(p.Add(a, u(e)))
	n0 = *I(p.Add(a, base.MemoryEA(m, v(u(nZ+-48)), 0, 4)))
	hA = e + n0
	n1 = *I(p.Add(a, base.MemoryEA(m, v(u(hA)), 0, 4)))
	n2 = *I(p.Add(a, base.MemoryEA(m, v(u(n1)), 20, 4)))
	cv = m.T0[n2].(func(*base.Module, i) i)(m, hA)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	n4 = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(cu)), 11, 1))))
	n5 = base.B2i32(cw < 0)
	if cw < 0 {
		goto eU
	}
	hB = cu
eV:
	n6 = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	cx = i(*S(p.Add(a, base.MemoryEA(m, v(u(cv)), 11, 1))))
	n7 = base.B2i32(cx < 0)
	if cx < 0 {
		goto eW
	}
	hC = cv
eX:
	n8 = *I(p.Add(a, v(u(cv))+4))
	if cx < 0 {
		goto eY
	}
	az = cx
eZ:
	n9 = *I(p.Add(a, v(u(cu))+4))
	if cw < 0 {
		goto e0
	}
	aA = cw
e1:
	if u(az) < u(aA) {
		goto e2
	}
	hD = aA
e3:
	hE = Fn9463(m, hB, hC, hD)
	a = m.M
	if hE != 0 {
		cy = hE
		goto E
	}
	if aA == az {
		cy = 0
		goto E
	}
	if u(aA) < u(az) {
		goto e4
	}
	hF = 1
e5:
	cy = hF
E:
	hG = 0
	if -1 < base.I32_extend8_s(base.B2i32(hG < cy)-base.B2i32(cy < hG)) {
		hx = dv
		goto eT
	}
	aB = dv
	goto B
eq:
	hr = nO
	goto er
es:
	hs = nQ
	goto et
eu:
	ax = nS
	goto ev
ew:
	ay = nT
	goto ex
ey:
	ht = ax
	goto ez
eA:
	hv = -1
	goto eB
eU:
	hB = n4
	goto eV
eW:
	hC = n6
	goto eX
eY:
	az = n8
	goto eZ
e0:
	aA = n9
	goto e1
e2:
	hD = az
	goto e3
e4:
	hF = -1
	goto e5
eC:
	cz = aB
	cA = aw
e6:
	oa = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	ob = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	*I(p.Add(a, u(cA))) = ob
	*I(p.Add(a, u(cz))) = oa
	dw = cA
e7:
	cB = dw + 4
	hH = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	oc = *I(p.Add(a, base.MemoryEA(m, v(u(hH)), 0, 4)))
	od = *I(p.Add(a, base.MemoryEA(m, v(u(oc+-48)), 0, 4)))
	hI = hH + od
	oe = *I(p.Add(a, base.MemoryEA(m, v(u(hI)), 0, 4)))
	of = *I(p.Add(a, base.MemoryEA(m, v(u(oe)), 20, 4)))
	cC = m.T0[of].(func(*base.Module, i) i)(m, hI)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	oh = *I(p.Add(a, u(e)))
	oi = *I(p.Add(a, base.MemoryEA(m, v(u(oh+-48)), 0, 4)))
	hJ = e + oi
	oj = *I(p.Add(a, base.MemoryEA(m, v(u(hJ)), 0, 4)))
	ok = *I(p.Add(a, base.MemoryEA(m, v(u(oj)), 20, 4)))
	cD = m.T0[ok].(func(*base.Module, i) i)(m, hJ)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	om = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(cC)), 11, 1))))
	on = base.B2i32(cE < 0)
	if cE < 0 {
		goto e8
	}
	hK = cC
e9:
	oo = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(cD)), 11, 1))))
	op = base.B2i32(cF < 0)
	if cF < 0 {
		goto fa
	}
	hL = cD
fb:
	oq = *I(p.Add(a, v(u(cD))+4))
	if cF < 0 {
		goto fc
	}
	aC = cF
fd:
	or = *I(p.Add(a, v(u(cC))+4))
	if cE < 0 {
		goto fe
	}
	aD = cE
ff:
	if u(aC) < u(aD) {
		goto fg
	}
	hM = aD
fh:
	hN = Fn9463(m, hK, hL, hM)
	a = m.M
	if hN != 0 {
		cG = hN
		goto F
	}
	if aD == aC {
		cG = 0
		goto F
	}
	if u(aD) < u(aC) {
		goto fi
	}
	hO = 1
fj:
	cG = hO
F:
	hP = 0
	if base.I32_extend8_s(base.B2i32(hP < cG)-base.B2i32(cG < hP)) < 0 {
		dw = cB
		goto e7
	}
	hQ = cz
fk:
	cH = hQ + -4
	hR = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	os = *I(p.Add(a, base.MemoryEA(m, v(u(hR)), 0, 4)))
	ot = *I(p.Add(a, base.MemoryEA(m, v(u(os+-48)), 0, 4)))
	hS = hR + ot
	ou = *I(p.Add(a, base.MemoryEA(m, v(u(hS)), 0, 4)))
	ov = *I(p.Add(a, base.MemoryEA(m, v(u(ou)), 20, 4)))
	cI = m.T0[ov].(func(*base.Module, i) i)(m, hS)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ox = *I(p.Add(a, u(e)))
	oy = *I(p.Add(a, base.MemoryEA(m, v(u(ox+-48)), 0, 4)))
	hT = e + oy
	oz = *I(p.Add(a, base.MemoryEA(m, v(u(hT)), 0, 4)))
	oA = *I(p.Add(a, base.MemoryEA(m, v(u(oz)), 20, 4)))
	cJ = m.T0[oA].(func(*base.Module, i) i)(m, hT)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	oC = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4)))
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u(cI)), 11, 1))))
	oD = base.B2i32(cK < 0)
	if cK < 0 {
		goto fl
	}
	hU = cI
fm:
	oE = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(cJ)), 11, 1))))
	oF = base.B2i32(cL < 0)
	if cL < 0 {
		goto fn
	}
	hV = cJ
fo:
	oG = *I(p.Add(a, v(u(cJ))+4))
	if cL < 0 {
		goto fp
	}
	aE = cL
fq:
	oH = *I(p.Add(a, v(u(cI))+4))
	if cK < 0 {
		goto fr
	}
	aF = cK
fs:
	if u(aE) < u(aF) {
		goto ft
	}
	hW = aF
fu:
	hX = Fn9463(m, hU, hV, hW)
	a = m.M
	if hX != 0 {
		cM = hX
		goto G
	}
	if aF == aE {
		cM = 0
		goto G
	}
	if u(aF) < u(aE) {
		goto fv
	}
	hY = 1
fw:
	cM = hY
G:
	hZ = 0
	if -1 < base.I32_extend8_s(base.B2i32(hZ < cM)-base.B2i32(cM < hZ)) {
		hQ = cH
		goto fk
	}
	if u(cB) < u(cH) {
		cz = cH
		cA = cB
		goto e6
	}
	g = dw + 0
	goto eD
e8:
	hK = om
	goto e9
fa:
	hL = oo
	goto fb
fc:
	aC = oq
	goto fd
fe:
	aD = or
	goto ff
fg:
	hM = aC
	goto fh
fi:
	hO = -1
	goto fj
fl:
	hU = oC
	goto fm
fn:
	hV = oE
	goto fo
fp:
	aE = oG
	goto fq
fr:
	aF = oH
	goto fs
ft:
	hW = aE
	goto fu
fv:
	hY = -1
	goto fw
e:
	Fn56264(m, b, g, ae, f6)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	b = g + 4
	y = ae
	z = 0
	goto c
eF:
	if h0 != 0 {
		b = h1
		y = ae
		goto c
	}
	goto e
	goto e
}
func Fn56649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var n, cP, c, aW, aX, cQ, cR, ab, cS, aY, aZ, cT, cU, cV, a0, a1 i
	var cW, cX, cY, a2, a3, cZ, c0, c1, l, c2, c3, X, at, c4, a4, c5 i
	var c6, c7, a5, a6, a7, a8, c8, c9, da, db, ac, a9, dc, au, dd, ba i
	var de, df, av, bb, dg, bc, dh, di, dj, bd, dk, dl, be, dm, bf, dn i
	var bg, do, bh, dp, bi, dq, dr, bj, ds, dt, du, aw, dv, dw, dx, bk i
	var bl, dy, dz, bm, ax, d, bn, F, bo, bp, dA, dB, bq, dC, br, bs i
	var dD, dE, dF, dG, dH, ad, bt, bu, bv, dI, dJ, dK, dL, dM, dN, bw i
	var ay, bx, by, az, G, dO, dP, dQ, ae, t, dR, dS, dT, dU, bz, dV i
	var dW, bA, dX, dY, bB, dZ, d0, d1, bC, aA, d2, d3, af, bD, bE, bF i
	var K, d4, d5, bG, d6, d7, d8, d9, w, x, ag, y, z, A, ah, ai i
	var aj, ea, eb, ec, ed, bH, ee, ef, eg, g, aB, Q, bI, bJ, eh, ei i
	var ej, bK, bL, ek, el, em, aC, en, eo, aD, ep, eq, er, aE, es, et i
	var eu, ev, ew, ex, C, bM, ey, bN, ez, Y, bO, eA, eB, bP, bQ, eC i
	var bR, eD, bS, eE, eF, eG, bT, bU, eH, aF, aG, bV, bW, r, bX, eI i
	var bY, eJ, eK, eL, bZ, eM, eN, eO, b0, aH, eP, b1, eQ, eR, eS, b2 i
	var eT, aI, f, b3, L, b4, b5, eU, eV, b6, eW, b7, b8, eX, eY, eZ i
	var e0, e1, ak, b9, ca, cb, e2, e3, e4, e5, e6, e7, e8, e9, D, cc i
	var fa, cd, fb, Z, ce, fc, fd, cf, cg, fe, ch, ff, ci, fg, fh, fi i
	var cj, ck, fj, aJ, aK, cl, cm, s, cn, fk, co, fl, fm, fn, cp, fo i
	var fp, fq, cq, aL, fr, cr, fs, ft, fu, aa, fv, cs, fw, N, ct, fx i
	var fy, cu, fz, fA, fB, al, aM, fC, cv, fD, fE, fF, fG, fH, cw, aN i
	var am, cx, fI, aO, cy, fJ, an, fK, fL, fM, R, cz, fN, O, cA, fO i
	var fP, cB, fQ, fR, fS, ao, aP, fT, cC, fU, fV, q, fW, aQ, e, cD i
	var P, cE, cF, fX, fY, cG, fZ, cH, cI, f0, f1, f2, f3, f4, ap, cJ i
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk i
	var gl, gm, cK, aR, aq, cL, gn, aS, cM, gp, ar, gq, gr, gs, as, gt i
	var gu, gv, gw, gx, gy, gz, aT, aU, aV i
	var o, cN, S, gA, cO, T, E, gB, gC, gD, gE, V, gF, gG, gH, gI j
	var gJ, gK, W, gL, gM, gN j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cQ, cT, cW, cZ, c5, dA, dD, dJ, dM, dZ, d4, d7, eh, ek, eu, ew
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eM, eU, eX, e3, e6, fo, fL, fX, f0, f8, gb, ge, gg, gi, gr, gt
	_, _ = gv, gx
	n = 0
	o = 0
	cP = m.G0
	c = cP - 3664
	m.G0 = c
	aW = c + 2488
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2496)), 0, 4))) = n
	aX = c + 2500
	*I(p.Add(a, u(aW))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2480, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3020, 4))) = n
	*J(p.Add(a, v(u(c))+3012)) = o
	*I(p.Add(a, v(u(c))+2484)) = aX
	cQ = 2492
	cR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2492), 4)))))
	ab = 1
	cS = cR + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2492), 4))), u(cS))
	aY = c + 3032
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3040)), 0, 4))) = n
	aZ = c + 3044
	*I(p.Add(a, u(aY))) = aZ
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3024, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3564, 4))) = n
	*J(p.Add(a, v(u(c))+3556)) = o
	*I(p.Add(a, v(u(c))+3028)) = aZ
	cT = 3036
	cU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(3036), 4)))))
	cV = cU + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3036), 4))), u(cV))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3572, 4))) = n
	*B(p.Add(a, v(u(c))+3570)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3584, 4))) = n
	a0 = c + 1352
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1360)), 0, 4))) = n
	a1 = c + 1364
	*I(p.Add(a, u(a0))) = a1
	*J(p.Add(a, v(u(c))+1344)) = o
	*I(p.Add(a, v(u(c))+1884)) = n
	*J(p.Add(a, v(u(c))+1876)) = o
	*I(p.Add(a, v(u(c))+1348)) = a1
	cW = 1356
	cX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1356), 4)))))
	cY = cX + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1356), 4))), u(cY))
	a2 = c + 1896
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1904)), 0, 4))) = n
	a3 = c + 1908
	*I(p.Add(a, u(a2))) = a3
	*J(p.Add(a, v(u(c))+1888)) = o
	*I(p.Add(a, v(u(c))+2428)) = n
	*J(p.Add(a, v(u(c))+2420)) = o
	*I(p.Add(a, v(u(c))+1892)) = a3
	cZ = 1900
	c0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1900), 4)))))
	c1 = c0 + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1900), 4))), u(c1))
	*I(p.Add(a, v(u(c))+2436)) = n
	*B(p.Add(a, v(u(c))+2434)) = b(n)
	*I(p.Add(a, v(u(c))+2448)) = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 1))))
	if c2&64 != 0 {
		goto y
	}
	Fn58989(m, 1471016, 518164, 432)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto d
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gt = Fn56657(m, c+1244)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	gv = Fn53157(m, c+1344)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto b
	}
	gx = Fn53157(m, c+2480)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto b
	}
	m.G0 = c + 3664
	return as
m:
	aq = *I(p.Add(a, v(u(d))+1156))
	if aq == 0 {
		goto p
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	Fn59059(m, aq)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto b
	}
	if cL == 0 {
		goto p
	}
	aS = cL
A:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	Fn59057(m, aq, aS)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	if cM != 0 {
		aS = cM
		goto A
	}
p:
	ar = *I(p.Add(a, v(u(d))+1216))
	if ar == 0 {
		goto B
	}
	*I(p.Add(a, v(u(d))+1220)) = ar
	gq = *I(p.Add(a, v(u(d))+1224))
	Fn9018(m, ar, gq-ar)
	a = m.M
B:
	gr = Fn53157(m, c+16)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto b
	}
	as = aR
	goto j
C:
	gk = Fn66512(m, c+1168)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto b
	}
	if gk != 0 {
		goto D
	}
	gm = *I(p.Add(a, v(u(d))+4))
	aR = gm
	goto m
E:
	gi = Fn56656(m, e)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto b
	}
	as = f5
	goto j
d:
	gd = i(m.ExcTag)
	gN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ge = Fn53157(m, c+1344)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto b
	}
	gg = Fn53157(m, c+2480)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto b
	}
	{
		m.ExcTag = u(gd)
		m.ExcVals[0] = v(gN)
		m.ExcPending = 1
	}
z:
	return 0
y:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	at = *I(p.Add(a, v(u(l))+20))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	a4 = i(u(c4)>>1) & 15
	if a4 != 0 {
		goto F
	}
	cN = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	a7 = base.I32_wrap_i64(cN)
	a8 = base.I32_wrap_i64(j(v(cN) >> 32))
G:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	if (c8^a7)&131071 != 0 {
		goto H
	}
	c9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 2))))
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+14)), 0, 1))))
	if (c9|da<<16^a8)&262143 == 0 {
		goto I
	}
H:
	Fn58989(m, 1430273, 518164, 434)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto d
	}
	goto i
F:
	c5 = 0
	c6 = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	c7 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	a5 = (c6 | c7<<16) & 131071
	if a5 != 0 {
		goto J
	}
	a6 = 147456
K:
	a7 = i(512) << (uint(a4) % 32) & 130048
	a8 = a6
	goto G
J:
	a6 = a5 | 131072
	goto K
I:
	ac = *I(p.Add(a, v(u(l1))+8))
	a9 = -1
	*I(p.Add(a, v(u(c))+1340)) = a9
	*I(p.Add(a, v(u(c))+1332)) = l6
	*I(p.Add(a, v(u(c))+1328)) = X
	*I(p.Add(a, v(u(c))+1324)) = l3
	*I(p.Add(a, v(u(c))+1320)) = ac
	*I(p.Add(a, v(u(c))+1316)) = l
	*I(p.Add(a, v(u(c))+1312)) = l1
	*I(p.Add(a, v(u(c))+1308)) = l5
	*I(p.Add(a, v(u(c))+1304)) = l4
	*I(p.Add(a, v(u(c))+1300)) = a9
	*I(p.Add(a, v(u(c))+1292)) = l6
	*I(p.Add(a, v(u(c))+1288)) = X
	*I(p.Add(a, v(u(c))+1284)) = l3
	*I(p.Add(a, v(u(c))+1280)) = ac
	*I(p.Add(a, v(u(c))+1276)) = l
	*I(p.Add(a, v(u(c))+1272)) = l1
	*I(p.Add(a, v(u(c))+1268)) = l5
	*I(p.Add(a, v(u(c))+1264)) = l5
	*I(p.Add(a, v(u(c))+1260)) = l6
	*I(p.Add(a, v(u(c))+1256)) = l3
	*I(p.Add(a, v(u(c))+1252)) = l1
	*I(p.Add(a, v(u(c))+1248)) = l4
	*I(p.Add(a, v(u(c))+1244)) = c + 1308
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if dc == 0 {
		goto L
	}
	au = 0
M:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(dd+au<<4)), 0, 4)))
	de = Fn56642(m, l, l3, ba)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto d
	}
	av = ac + de
	bb = av + 12
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 1))))
	bc = dg | 32
	dh = *I(p.Add(a, v(u(l))+20))
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 48, 1))))
	if di&30 == 0 {
		goto N
	}
	Fn57541(m, bb, bc, 1, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto d
	}
	if l6 != 1 {
		goto O
	}
	bd = 4
	Fn57541(m, av+bd, -1, bd, 0)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto d
	}
O:
	dl = *I(p.Add(a, v(u(c))+1332))
	if dl == 3 {
		goto q
	}
	be = *I(p.Add(a, v(u(l1))+16))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 64, 4)))
	if dm != 0 {
		goto P
	}
	bf = 0
Q:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	bg = dn + ba*12
	do = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 16, 4)))
	dp = i(*H(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 2))))
	if dp&4095 != 0 {
		goto R
	}
	bi = bh & 32767
S:
	Fn57764(m, bf, ac, l, l3, bi, l5)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto d
	}
q:
	bj = au + 1
	ds = *I(p.Add(a, v(u(l4))+8))
	if u(bj) < u(ds) {
		au = bj
		goto M
	}
L:
	Fn56650(m, c+1268)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *I(p.Add(a, v(u(l1))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 64, 4)))
	if l6 == 3 {
		goto r
	}
	dv = 0
	dw = *I(p.Add(a, k[53]))
	dx = *I(p.Add(a, v(u(l1))+8))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u((dv-dw)&dx)), 24, 2))))
	bl = 8
	if u((bk<<(uint(bl)%32)|i(u(bk)>>(uint(bl)%32))+-17853)&65535) < 3 {
		goto r
	}
	Fn58989(m, 884284, 518164, 448)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto i
N:
	Fn57541(m, bb, bc, 1, l5)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto d
	}
	goto q
P:
	bf = be + 64
	goto Q
R:
	bi = i(u(bh) >> 16)
	goto S
a:
	ga = i(m.ExcTag)
	gM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gb = Fn56657(m, c+1244)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto d
	}
	{
		m.ExcTag = u(ga)
		m.ExcVals[0] = v(gM)
		m.ExcPending = 1
	}
	goto d
r:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	bm = dz & 16384
	if aw == 0 {
		goto T
	}
	if bm == 0 {
		goto s
	}
	ax = 8
	d = c + ax
	bn = c + 1268
	F = 0
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = S
	aU = 24
	bo = c + aU
	*J(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 8))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 548, 4))) = F
	*I(p.Add(a, v(u(d))+4)) = 10
	*I(p.Add(a, u(d))) = bn
	*J(p.Add(a, v(u(d))+540)) = S
	bp = c + 36
	*I(p.Add(a, v(u(d))+12)) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = F
	*I(p.Add(a, u(bo))) = bp
	dA = 20
	dB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4)))))
	bq = 1
	dC = dB + bq
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), u(dC))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 552, 8))) = S
	br = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1092, 4))) = F
	*J(p.Add(a, v(u(d))+1084)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = F
	bs = c + 580
	*I(p.Add(a, v(u(d))+556)) = bs
	*I(p.Add(a, u(br))) = bs
	dD = 564
	dE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(564), 4)))))
	dF = dE + bq
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(564), 4))), u(dF))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1100, 4))) = F
	*B(p.Add(a, v(u(d))+1098)) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1112, 4))) = F
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 20, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 184, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1148, 8))) = -4294967296
	bt = 65280
	*I(p.Add(a, v(u(d))+1144)) = ad<<(uint(aU)%32) | ad&bt<<(uint(ax)%32) | (i(u(ad)>>(uint(ax)%32))&bt | i(u(ad)>>(uint(aU)%32)))
	bu = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1224, 4))) = bu
	*J(p.Add(a, v(u(d))+1216)) = 0
	*I(p.Add(a, v(u(d))+1156)) = bu
	bv = Fn56825(m, d)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto t
	}
	if bv != 10 {
		aR = bv
		goto m
	}
	dJ = Fn56826(m, d)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto t
	}
	goto C
U:
	aQ = 8
	e = c + aQ
	cD = c + 1268
	P = 0
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = W
	aT = 24
	cE = c + aT
	*J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 548, 4))) = P
	*I(p.Add(a, v(u(e))+4)) = 10
	*I(p.Add(a, u(e))) = cD
	*J(p.Add(a, v(u(e))+540)) = W
	cF = c + 36
	*I(p.Add(a, v(u(e))+12)) = cF
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = P
	*I(p.Add(a, u(cE))) = cF
	fX = 20
	fY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4)))))
	cG = 1
	fZ = fY + cG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), u(fZ))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 552, 8))) = W
	cH = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 8))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1092, 4))) = P
	*J(p.Add(a, v(u(e))+1084)) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = P
	cI = c + 580
	*I(p.Add(a, v(u(e))+556)) = cI
	*I(p.Add(a, u(cH))) = cI
	f0 = 564
	f1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(564), 4)))))
	f2 = f1 + cG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(564), 4))), u(f2))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1100, 4))) = P
	*B(p.Add(a, v(u(e))+1098)) = b(P)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1112, 4))) = P
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 20, 4)))
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(f3)), 184, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f4)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1148, 8))) = -4294967296
	cJ = 65280
	*I(p.Add(a, v(u(e))+1144)) = ap<<(uint(aT)%32) | ap&cJ<<(uint(aQ)%32) | (i(u(ap)>>(uint(aQ)%32))&cJ | i(u(ap)>>(uint(aT)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1164, 4))) = 0
	*J(p.Add(a, v(u(e))+1156)) = 0
	f5 = Fn56779(m, e)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto V
	}
	goto E
s:
	bw = 0
	ay = base.B2i32(l2 != bw) & base.B2i32(l6 == 2)
	bx = c + 572
	by = c + 28
	az = c + 16
	G = bw
W:
	dO = *I(p.Add(a, v(u(l4))+8))
	if u(G) < u(dO) {
		goto X
	}
	as = 10
	goto j
T:
	if bm != 0 {
		goto U
	}
	goto s
t:
	dL = i(m.ExcTag)
	gA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dM = Fn56652(m, d)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	{
		m.ExcTag = u(dL)
		m.ExcVals[0] = v(gA)
		m.ExcPending = 1
	}
	goto a
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dP = *I(p.Add(a, v(u(l1))+8))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	ae = G << 4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(dQ+ae)), 0, 4)))
	dR = Fn56642(m, l, l3, t)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1240)) = dP + dR
	if ay == 0 {
		goto k
	}
	dT = *I(p.Add(a, v(u(l4))+12))
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(dT+ae)), 12, 1))))
	if dU != 1 {
		goto k
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c+1240)), 0, 4)))
	dV = Fn9463(m, 11179840, bz, 20)
	a = m.M
	if dV != 0 {
		goto Y
	}
	bA = 1
Z:
	if bA != 0 {
		goto k
	}
	dX = *I(p.Add(a, v(u(l))+20))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 48, 4)))
	bB = i(u(dY)>>1) & 15
	if bB == 0 {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3616, 4))) = i(512) << (uint(bB) % 32) & 130048
	dZ = 0
	d0 = i(*H(p.Add(a, k[54])))
	d1 = i(*B(p.Add(a, k[55])))
	bC = (d0 | d1<<16) & 131071
	if bC != 0 {
		goto ab
	}
	aA = 147456
ac:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 3620, 2))) = h(aA)
	d2 = i(u(aA) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3622, 1))) = b(d2)
ad:
	d3 = *I(p.Add(a, v(u(c))+1240))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 16, 4)))
	bD = 24
	bE = 65280
	bF = 8
	if u(af<<(uint(bD)%32)|af&bE<<(uint(bF)%32)|(i(u(af)>>(uint(bF)%32))&bE|i(u(af)>>(uint(bD)%32)))) < 131073 {
		goto k
	}
ae:
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = T
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = K
	*I(p.Add(a, u(az))) = by
	*J(p.Add(a, v(u(c))+8)) = T
	*I(p.Add(a, v(u(c))+548)) = K
	*J(p.Add(a, v(u(c))+540)) = T
	*I(p.Add(a, v(u(c))+12)) = by
	d4 = 20
	d5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	bG = 1
	d6 = d5 + bG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(d6))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = T
	*I(p.Add(a, v(u(c))+1092)) = K
	*J(p.Add(a, v(u(c))+1084)) = T
	*I(p.Add(a, v(u(c))+560)) = bx
	*I(p.Add(a, v(u(c))+556)) = bx
	d7 = 564
	d8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	d9 = d8 + bG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(d9))
	*I(p.Add(a, v(u(c))+1100)) = K
	*B(p.Add(a, v(u(c))+1098)) = b(K)
	*I(p.Add(a, v(u(c))+1112)) = K
	w = c + 3632
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+1240)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = 24
	z = 65280
	A = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = ag<<(uint(y)%32) | ag&z<<(uint(A)%32) | (i(u(ag)>>(uint(A)%32))&z | i(u(ag)>>(uint(y)%32)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = ah<<(uint(y)%32) | ah&z<<(uint(A)%32) | (i(u(ah)>>(uint(A)%32))&z | i(u(ah)>>(uint(y)%32)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = ai<<(uint(y)%32) | ai&z<<(uint(A)%32) | (i(u(ai)>>(uint(A)%32))&z | i(u(ai)>>(uint(y)%32)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = aj<<(uint(y)%32) | aj&z<<(uint(A)%32) | (i(u(aj)>>(uint(A)%32))&z | i(u(aj)>>(uint(y)%32)))
	ea = Fn9463(m, 11179840, x, 20)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))) = b(base.B2i32(ea == 0))
	eb = i(*B(p.Add(a, v(u(x))+12)))
	ec = i(u((eb^-1)&128) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 17, 1))) = b(ec)
	ed = i(*B(p.Add(a, v(u(x))+12)))
	bH = 1
	ee = i(u(ed)>>6) & bH
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 18, 1))) = b(ee)
	ef = i(*B(p.Add(a, v(u(x))+12)))
	eg = i(u(ef)>>5) & bH
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 1))) = b(eg)
	g = c + 8
	aB = 1
	Q = 0
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 544, 8))) = E
	bI = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1120, 8))) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1128, 1))) = b(aB)
	*I(p.Add(a, v(u(g))+1084)) = Q
	*J(p.Add(a, v(u(g))+1076)) = E
	bJ = c + 572
	*I(p.Add(a, v(u(g))+548)) = bJ
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = Q
	*I(p.Add(a, u(bI))) = bJ
	eh = 556
	ei = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4)))))
	ej = ei + aB
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4))), u(ej))
	*J(p.Add(a, u(g))) = E
	bK = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = E
	*I(p.Add(a, v(u(g))+540)) = Q
	*J(p.Add(a, v(u(g))+532)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = Q
	bL = c + 28
	*I(p.Add(a, v(u(g))+4)) = bL
	*I(p.Add(a, u(bK))) = bL
	ek = 12
	el = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4)))))
	em = el + aB
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), u(em))
	*J(p.Add(a, v(u(g))+1104)) = 12231
	*J(p.Add(a, v(u(g))+1096)) = E
	*H(p.Add(a, v(u(g))+1088)) = h(Q)
	*B(p.Add(a, v(u(g))+1090)) = b(Q)
	*I(p.Add(a, v(u(g))+1112)) = g
	Fn57559(m, g)
	a = m.M
	gB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 3632, 8)))
	*J(p.Add(a, v(u(c))+3624)) = gB
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3660, 4))) = 1143
	*I(p.Add(a, v(u(c))+3656)) = 518164
	gC = *J(p.Add(a, v(u(c))+3656))
	*J(p.Add(a, u(c))) = gC
	aC = 0
	en = Fn53750(m, c+3624, c+3616, 1, aC, aC, c, c+8, aC)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto u
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 184, 4)))
	ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 24, 1))))
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 25, 1))))
	if (ep<<8|eq)&65534 != 24 {
		aE = 0
		goto af
	}
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 39, 1))))
	aE = er ^ 1
af:
	Fn57561(m, c+8)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto u
	}
	ew = Fn53157(m, c+8)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto g
	}
	if aw == 0 {
		goto ag
	}
	if aE&1 == 0 {
		goto l
	}
	C = 0
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if bM == C {
		r = C
		goto e
	}
	ey = Fn28193(m, bM)
	a = m.M
	if ey == 0 {
		r = C
		goto e
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if bN == 0 {
		r = C
		goto e
	}
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	Y = ez
	bO = bN
ah:
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+41)), 0, 1))))
	if eA&32 != 0 {
		goto ai
	}
	eB = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 2))))
	if eB == t {
		goto aj
	}
ai:
	bP = bO + -1
	if bP != 0 {
		Y = Y + 96
		bO = bP
		goto ah
	}
	r = C
e:
	bX = r
ak:
	if bX == 0 {
		goto al
	}
	eI = *I(p.Add(a, v(u(c))+1240))
	bY = Fn56829(m, c+1268, l0, l, l2, t, eI)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if bY == 10 {
		goto n
	}
	if bY == 1000 {
		goto l
	}
	Fn58989(m, 0, 518164, 503)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto i
n:
	G = G + 1
	goto W
c:
	if q != 10 {
		as = q
		goto j
	}
	goto n
v:
	if ay == 0 {
		q = R
		goto c
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if cz == 0 {
		q = R
		goto c
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	O = fN
	cA = cz
am:
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+41)), 0, 1))))
	if fO&32 != 0 {
		goto an
	}
	fP = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	if fP == t {
		goto ao
	}
an:
	cB = cA + -1
	if cB != 0 {
		O = O + 96
		cA = cB
		goto am
	}
	q = R
	goto c
o:
	am = *I(p.Add(a, v(u(c))+1164))
	if am == 0 {
		goto w
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	Fn59059(m, am)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto g
	}
	if cx == 0 {
		goto w
	}
	aO = cx
ap:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	Fn59057(m, am, aO)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto g
	}
	if cy != 0 {
		aO = cy
		goto ap
	}
w:
	an = *I(p.Add(a, v(u(c))+1224))
	if an == 0 {
		goto aq
	}
	*I(p.Add(a, v(u(c))+1228)) = an
	fK = *I(p.Add(a, v(u(c))+1232))
	Fn9018(m, an, fK-an)
	a = m.M
aq:
	fL = Fn53157(m, az)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto g
	}
	R = aN
	goto v
ar:
	fF = Fn66512(m, c+1168)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto g
	}
	if fF != 0 {
		goto as
	}
	fH = *I(p.Add(a, v(u(c))+12))
	aN = fH
	goto o
h:
	fu = *I(p.Add(a, v(u(l4))+12))
	aa = Fn56709(m, c+1268, l0, c+1240, fu+ae, G)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if ay == 0 {
		q = aa
		goto c
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if cs == 0 {
		q = aa
		goto c
	}
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	N = fw
	ct = cs
at:
	fx = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+41)), 0, 1))))
	if fx&32 != 0 {
		goto au
	}
	fy = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	if fy == t {
		goto av
	}
au:
	cu = ct + -1
	if cu != 0 {
		N = N + 96
		ct = cu
		goto at
	}
	q = aa
	goto c
ag:
	if aE&1 == 0 {
		goto h
	}
	D = 0
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if cc == D {
		s = D
		goto f
	}
	fa = Fn28193(m, cc)
	a = m.M
	if fa == 0 {
		s = D
		goto f
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if cd == 0 {
		s = D
		goto f
	}
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	Z = fb
	ce = cd
aw:
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+41)), 0, 1))))
	if fc&32 != 0 {
		goto ax
	}
	fd = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	if fd == t {
		goto ay
	}
ax:
	cf = ce + -1
	if cf != 0 {
		Z = Z + 96
		ce = cf
		goto aw
	}
	s = D
f:
	cn = s
az:
	if cn == 0 {
		goto aA
	}
	fk = *I(p.Add(a, v(u(c))+1240))
	co = Fn56770(m, c+1268, l0, l, l2, t, fk)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	switch co + -10 {
	case 0:
		goto n
	case 1, 2, 3:
		goto aB
	case 4:
		goto h
	default:
	}
	if co == 1000 {
		goto h
	}
aB:
	Fn58989(m, 0, 518164, 565)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto i
l:
	eS = *I(p.Add(a, v(u(l4))+12))
	b2 = eS + ae
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	if 131072 < u(eT) {
		goto aC
	}
	aI = 8
	f = c + aI
	b3 = c + 1268
	L = 0
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = V
	aV = 24
	b4 = c + aV
	*J(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 548, 4))) = L
	*I(p.Add(a, v(u(f))+4)) = 10
	*I(p.Add(a, u(f))) = b3
	*J(p.Add(a, v(u(f))+540)) = V
	b5 = c + 36
	*I(p.Add(a, v(u(f))+12)) = b5
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = L
	*I(p.Add(a, u(b4))) = b5
	eU = 20
	eV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4)))))
	b6 = 1
	eW = eV + b6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), u(eW))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 552, 8))) = V
	b7 = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1092, 4))) = L
	*J(p.Add(a, v(u(f))+1084)) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = L
	b8 = c + 580
	*I(p.Add(a, v(u(f))+556)) = b8
	*I(p.Add(a, u(b7))) = b8
	eX = 564
	eY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(564), 4)))))
	eZ = eY + b6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(564), 4))), u(eZ))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1100, 4))) = L
	*B(p.Add(a, v(u(f))+1098)) = b(L)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1112, 4))) = L
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 20, 4)))
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(e0)), 184, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1148, 8))) = -4294967296
	b9 = 65280
	*I(p.Add(a, v(u(f))+1144)) = ak<<(uint(aV)%32) | ak&b9<<(uint(aI)%32) | (i(u(ak)>>(uint(aI)%32))&b9 | i(u(ak)>>(uint(aV)%32)))
	ca = 0
	*I(p.Add(a, v(u(c))+1232)) = ca
	*J(p.Add(a, v(u(c))+1224)) = 0
	*I(p.Add(a, v(u(c))+1164)) = ca
	cb = Fn56825(m, f)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto x
	}
	if cb != 10 {
		aN = cb
		goto o
	}
	e3 = Fn56824(m, f, G)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto x
	}
	goto ar
k:
	if aw != 0 {
		goto l
	}
	goto h
Y:
	dW = Fn9463(m, 11174288, bz, 20)
	a = m.M
	bA = base.B2i32(dW == 0)
	goto Z
aa:
	cO = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3616, 8))) = cO
	if cO&562949953421312 == 0 {
		goto ae
	}
	goto ad
ab:
	aA = bC | 131072
	goto ac
u:
	et = i(m.ExcTag)
	gD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eu = Fn53157(m, c+8)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto g
	}
	{
		m.ExcTag = u(et)
		m.ExcVals[0] = v(gD)
		m.ExcPending = 1
	}
	goto a
aj:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(Y+52)), 0, 4)))
	if bQ == 0 {
		r = C
		goto e
	}
	eC = *I(p.Add(a, v(u(l2))+20))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 1828, 4)))
	if bR == 0 {
		r = C
		goto e
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(bQ)), 104, 2))))
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(eD+i(u(bS)>>3))), 0, 1))))
	if i(u(eE)>>(uint(bS&7)%32))&1 == 0 {
		r = C
		goto e
	}
	eF = *I(p.Add(a, v(u(l2))+16))
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(eF)), 48, 1))))
	if eG&32 != 0 {
		bX = 1
		goto ak
	}
	bT = Fn58456(m, l2, t)
	a = m.M
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 4)))
	if bU == 0 {
		r = 1
		goto e
	}
	eH = *I(p.Add(a, v(u(bT))+4))
	aF = eH
	aG = bU<<3 + -8
aD:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bW = base.B2i32(767 < u(bV))
	if u(bV) < 768 {
		r = bW
		goto e
	}
	if aG != 0 {
		aF = aF + 8
		aG = aG + -8
		goto aD
	}
	r = bW
	goto e
al:
	eL = *I(p.Add(a, v(u(at))+48))
	bZ = i(u(eL)>>1) & 15
	if bZ != 0 {
		goto aE
	}
	gE = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+8)) = gE
aF:
	Fn56655(m, c+1240, l0, l5, l, c+8)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto l
aE:
	*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(bZ) % 32) & 130048
	eM = 0
	eN = i(*H(p.Add(a, k[54])))
	eO = i(*B(p.Add(a, k[55])))
	b0 = (eN | eO<<16) & 131071
	if b0 != 0 {
		goto aG
	}
	aH = 147456
aH:
	*H(p.Add(a, v(u(c))+12)) = h(aH)
	eP = i(*B(p.Add(a, v(u(c))+14)))
	b1 = 16
	eQ = i(u(eP<<(uint(b1)%32)&16515072|aH) >> (uint(b1) % 32))
	*B(p.Add(a, v(u(c))+14)) = b(eQ)
	goto aF
aG:
	aH = b0 | 131072
	goto aH
aC:
	e8 = Fn56687(m, c+1268, l0, c+1240, b2, G)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	R = e8
	goto v
x:
	e5 = i(m.ExcTag)
	gF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e6 = Fn56652(m, f)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto g
	}
	{
		m.ExcTag = u(e5)
		m.ExcVals[0] = v(gF)
		m.ExcPending = 1
	}
	goto a
ay:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(Z+52)), 0, 4)))
	if cg == 0 {
		s = D
		goto f
	}
	fe = *I(p.Add(a, v(u(l2))+20))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(fe)), 1828, 4)))
	if ch == 0 {
		s = D
		goto f
	}
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(cg)), 104, 2))))
	fg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ff+i(u(ci)>>3))), 0, 1))))
	if i(u(fg)>>(uint(ci&7)%32))&1 == 0 {
		s = D
		goto f
	}
	fh = *I(p.Add(a, v(u(l2))+16))
	fi = i(*B(p.Add(a, base.MemoryEA(m, v(u(fh)), 48, 1))))
	if fi&32 != 0 {
		cn = 1
		goto az
	}
	cj = Fn58456(m, l2, t)
	a = m.M
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 8, 4)))
	if ck == 0 {
		s = 1
		goto f
	}
	fj = *I(p.Add(a, v(u(cj))+4))
	aJ = fj
	aK = ck<<3 + -8
aI:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	cm = base.B2i32(767 < u(cl))
	if u(cl) < 768 {
		s = cm
		goto f
	}
	if aK != 0 {
		aJ = aJ + 8
		aK = aK + -8
		goto aI
	}
	s = cm
	goto f
aA:
	fn = *I(p.Add(a, v(u(at))+48))
	cp = i(u(fn)>>1) & 15
	if cp != 0 {
		goto aJ
	}
	gG = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+8)) = gG
aK:
	Fn56655(m, c+1240, l0, l5, l, c+8)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto h
aJ:
	*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(cp) % 32) & 130048
	fo = 0
	fp = i(*H(p.Add(a, k[54])))
	fq = i(*B(p.Add(a, k[55])))
	cq = (fp | fq<<16) & 131071
	if cq != 0 {
		goto aL
	}
	aL = 147456
aM:
	*H(p.Add(a, v(u(c))+12)) = h(aL)
	fr = i(*B(p.Add(a, v(u(c))+14)))
	cr = 16
	fs = i(u(fr<<(uint(cr)%32)&16515072|aL) >> (uint(cr) % 32))
	*B(p.Add(a, v(u(c))+14)) = b(fs)
	goto aK
aL:
	aL = cq | 131072
	goto aM
av:
	fz = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+32)), 0, 1))))
	if fz != 1 {
		q = aa
		goto c
	}
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(N+28)), 0, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(N+36)), 0, 4)))
	al = fA + fB
	aM = *I(p.Add(a, v(u(c))+1240))
	gH = *J(p.Add(a, base.MemoryEA(m, v(u(aM+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(al+-12)), 0, 8))) = gH
	gI = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(al+-20)), 0, 8))) = gI
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(aM+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(al+-4)), 0, 4))) = fC
	cv = al + -8
	fD = i(*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 1))))
	Fn57541(m, cv, fD&223, 1, 0)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	q = aa
	goto c
as:
	cw = 1000
	*I(p.Add(a, v(u(c))+12)) = cw
	aN = cw
	goto o
ao:
	fQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+32)), 0, 1))))
	if fQ != 1 {
		q = R
		goto c
	}
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(O+28)), 0, 4)))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(O+36)), 0, 4)))
	ao = fR + fS
	aP = *I(p.Add(a, v(u(c))+1240))
	gJ = *J(p.Add(a, base.MemoryEA(m, v(u(aP+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao+-12)), 0, 8))) = gJ
	gK = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao+-20)), 0, 8))) = gK
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(aP+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao+-4)), 0, 4))) = fT
	cC = ao + -8
	fU = i(*B(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 1))))
	Fn57541(m, cC, fU&223, 1, 0)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	q = R
	goto c
V:
	f7 = i(m.ExcTag)
	gL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f8 = Fn56656(m, e)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(f7)
		m.ExcVals[0] = v(gL)
		m.ExcPending = 1
	}
	goto a
D:
	cK = 1000
	*I(p.Add(a, v(u(d))+4)) = cK
	aR = cK
	goto m
}
func Fn56789(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) {
	a := m.M
	var bM, c, bN, bO, bP, aC, bQ, bR, bS, aD, al, bT, N, aE, n, O i
	var bU, bV, F, bW, P, aF, Q, bX, bY, bZ, d, b0, b1, b2, b3, b4 i
	var b5, b6, b7, aG, b8, aH, b9, aI, ca, cb, cc, cd, ce, aJ, R, S i
	var T, W, X, cf, cg, aK, ch, ci, cj, aL, am, ck, aM, cl, Y, aN i
	var an, cm, Z, cn, ao, co, aO, aa, aP, aQ, ap, cp, cq, aR, aS, cr i
	var o, cs, ct, cu, cv, e, aq, z, aT, aU, cw, cx, cy, aV, aW, cz i
	var cA, cB, cC, ar, aX, cD, cE, ab, cF, cG, cH, cI, cJ, cK, ac, aY i
	var aZ, a0, cL, cM, cN, cO, a1, cP, cQ, a2, cR, a3, cS, cT, cU, cV i
	var cW, cX, cY, cZ, s, a4, ad, ae, af, ag, ah, as, at, a5, c0, q i
	var c1, a6, c2, c3, ai, a7, a8, a9, c4, c5, c6, c7, c8, c9, da, ba i
	var db, dc, bb, dd, de, df, dg, bc, dh, bd, di, be, dj, dk, dl, dm i
	var dn, do, dp, dq, bf, y, bg, dr, ds, bh, dt, bi, bj, du, dv, dw i
	var f, au, A, bk, bl, dx, dy, dz, bm, bn, dA, dB, dC, bo, av, dD i
	var dE, dF, G, dG, bp, dH, dI, dJ, K, dK, aw, dL, bq, aj, br, bs i
	var ax, dM, dN, dO, bt, dP, C, dQ, dR, ay, dS, bu, ak, bv, bw, az i
	var dT, dU, bx, dV, r, dW, dX, dY, dZ, d0, g, aA, D, by, bz, d1 i
	var d2, d3, bA, bB, d4, d5, d6, bC, aB, d7, d8, d9, L, ea, bD, eb i
	var ec, ed, ee, ef, bE, eg, eh, ei, ej, bF, ek, bG, el, bH, em, en i
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD i
	var eE, l, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS j
	var t, eT, eU, eV, eW, eX, bI, eY, bJ, eZ, bK, e0, e1, e2, e3, e4 j
	var e5, e6, e7, E, w, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi j
	var fj, fk, fl, fm, bL, fn, x, fo, fp, fq, fr, fs, ft, fu j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bQ, bU, bX, b0, b3, ch, cw, cz, cM, cY, c5, c7, dr, du, dx, dA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dH, d1, d4, eb, eu, ey, eC, e8, e9, fa, fb, fc, fo, fp, fq, fr
	_ = fs
	bM = m.G0
	c = bM - 1280
	m.G0 = c
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 48, 4)))
	aC = i(u(bP)>>1) & 15
	if aC != 0 {
		goto q
	}
	eE = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = eE
r:
	if bN&1 == 0 {
		goto s
	}
	N = c + 152
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = l
	aE = c + 160
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = n
	O = c + 164
	*I(p.Add(a, u(N))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 684, 4))) = n
	*J(p.Add(a, v(u(c))+676)) = l
	*I(p.Add(a, v(u(c))+148)) = O
	bU = 156
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(156), 4)))))
	F = 1
	bW = bV + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(156), 4))), u(bW))
	P = c + 696
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = l
	aF = c + 704
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = n
	Q = c + 708
	*I(p.Add(a, u(P))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 688, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4))) = n
	*J(p.Add(a, v(u(c))+1220)) = l
	*I(p.Add(a, v(u(c))+692)) = Q
	bX = 700
	bY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(700), 4)))))
	bZ = bY + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(700), 4))), u(bZ))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1236, 4))) = n
	*B(p.Add(a, v(u(c))+1234)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1248, 4))) = n
	d = c + 144
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = l
	*J(p.Add(a, u(P))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(F)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = l
	*I(p.Add(a, v(u(d))+548)) = Q
	*I(p.Add(a, u(aF))) = n
	*I(p.Add(a, u(P))) = Q
	b0 = 556
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	b2 = b1 + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(b2))
	*J(p.Add(a, u(d))) = l
	*J(p.Add(a, u(N))) = l
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = l
	*I(p.Add(a, u(aE))) = n
	*I(p.Add(a, v(u(d))+4)) = O
	*I(p.Add(a, u(N))) = O
	b3 = 12
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	b5 = b4 + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(b5))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = l
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	Fn56669(m, l0, c+144)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	b7 = *I(p.Add(a, v(u(l0))+36))
	aG = 0
	Fn57541(m, b7+16, aG, 4, aG)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	aH = *I(p.Add(a, v(u(l0))+20))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 64, 4)))
	if b9 != 0 {
		goto t
	}
	aI = 0
u:
	ca = *I(p.Add(a, v(u(l0))+12))
	cb = *I(p.Add(a, v(u(l0))+8))
	cc = *I(p.Add(a, v(u(l0))+16))
	cd = *I(p.Add(a, v(u(l0))+40))
	Fn57764(m, aI, ca, cb, cc, cd, c+144)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	aJ = *I(p.Add(a, v(u(l0))+36))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	T = 24
	W = 65280
	X = 8
	*I(p.Add(a, v(u(c))+72)) = S<<(uint(T)%32) | S&W<<(uint(X)%32) | (i(u(S)>>(uint(X)%32))&W | i(u(S)>>(uint(T)%32)))
	*I(p.Add(a, v(u(c))+68)) = R<<(uint(T)%32) | R&W<<(uint(X)%32) | (i(u(R)>>(uint(X)%32))&W | i(u(R)>>(uint(T)%32)))
	cf = *I(p.Add(a, v(u(l1))+20))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 48, 4)))
	aK = i(u(cg)>>1) & 15
	if aK != 0 {
		goto v
	}
	eF = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+136)) = eF
w:
	*I(p.Add(a, v(u(c))+40)) = l1
	Y = 0
	*I(p.Add(a, v(u(c))+32)) = Y
	aN = c + 144
	*I(p.Add(a, v(u(c))+36)) = aN
	*I(p.Add(a, v(u(c))+112)) = 433
	*I(p.Add(a, v(u(c))+108)) = 504208
	eG = *J(p.Add(a, v(u(c))+108))
	*J(p.Add(a, v(u(c))+8)) = eG
	an = Fn53750(m, c+68, c+136, 2, Y, Y, c+8, aN, Y)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+32)) = an
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 184, 4)))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 96, 1))))
	ao = 8
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 97, 1))))
	aO = cn<<(uint(ao)%32) | co
	*I(p.Add(a, v(u(c))+132)) = aO
	aa = *I(p.Add(a, v(u(Z))+92))
	aP = 24
	aQ = 65280
	ap = aa<<(uint(aP)%32) | aa&aQ<<(uint(ao)%32) | (i(u(aa)>>(uint(ao)%32))&aQ | i(u(aa)>>(uint(aP)%32)))
	*I(p.Add(a, v(u(c))+128)) = ap
	if ap == -1 {
		goto i
	}
	if 37 < u(aO) {
		goto i
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = i(512) << (uint(aC) % 32) & 130048
	bQ = 0
	bR = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bS = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aD = (bR | bS<<16) & 131071
	if aD != 0 {
		goto x
	}
	al = 147456
y:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 2))) = h(al)
	bT = i(u(al) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 102, 1))) = b(bT)
	goto r
x:
	al = aD | 131072
	goto y
a:
	eB = i(m.ExcTag)
	fu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eC = Fn53157(m, c+144)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto c
	}
	{
		m.ExcTag = u(eB)
		m.ExcVals[0] = v(fu)
		m.ExcPending = 1
	}
c:
	return
z:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto d
b:
	ex = i(m.ExcTag)
	ft = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ey = Fn53157(m, c+144)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	{
		m.ExcTag = u(ex)
		m.ExcVals[0] = v(ft)
		m.ExcPending = 1
	}
	goto c
A:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto b
	}
	goto d
e:
	m.G0 = c + 1280
	return
s:
	s = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, v(u(l0))+36))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	af = 24
	ag = 65280
	ah = 8
	as = ae<<(uint(af)%32) | ae&ag<<(uint(ah)%32) | (i(u(ae)>>(uint(ah)%32))&ag | i(u(ae)>>(uint(af)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = as
	*I(p.Add(a, v(u(c))+136)) = ad<<(uint(af)%32) | ad&ag<<(uint(ah)%32) | (i(u(ad)>>(uint(ah)%32))&ag | i(u(ad)>>(uint(af)%32)))
	*I(p.Add(a, v(u(c))+88)) = l1
	*I(p.Add(a, v(u(c))+84)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = 433
	*I(p.Add(a, v(u(c))+144)) = 504208
	eU = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, v(u(c))+16)) = eU
	at = 0
	a5 = Fn53750(m, c+136, c+96, 2, at, at, c+16, s, at)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+80)) = a5
	if l4&-2 != 12 {
		a6 = 0
		goto B
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 184, 4)))
	eV = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 1))))
	eW = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 45, 1))))
	eX = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 46, 1))))
	bI = 24
	eY = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 47, 1))))
	bJ = 16
	eZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 1))))
	bK = 8
	e0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 49, 1))))
	e1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 50, 1))))
	e2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 51, 1))))
	e3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 1))))
	e4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 53, 1))))
	c1 = i(*B(p.Add(a, v(u(q))+39)))
	a6 = base.B2i32(eV<<40|eW<<32|eX<<(uint(bI)%64)|eY<<(uint(bJ)%64)|eZ<<(uint(bK)%64)|e0 == l2) & base.B2i32(e1<<(uint(bI)%64)|e2<<(uint(bJ)%64)|e3<<(uint(bK)%64)|e4 == l3) & c1
B:
	if l4 == 14 {
		goto C
	}
	if a6 == 0 {
		goto D
	}
C:
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 46, 1))))
	if c2&192 == 0 {
		goto E
	}
	c3 = *I(p.Add(a, v(u(l0))+36))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 4, 4)))
	a7 = 24
	a8 = 65280
	a9 = 8
	Fn58154(m, l1, ai<<(uint(a7)%32)|ai&a8<<(uint(a9)%32)|(i(u(ai)>>(uint(a9)%32))&a8|i(u(ai)>>(uint(a7)%32))))
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
E:
	if l5 != 0 {
		goto F
	}
	c5 = Fn56851(m, c+80)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
G:
	dc = *I(p.Add(a, v(u(l0))+36))
	bb = dc + 4
	dd = *I(p.Add(a, v(u(l0))+20))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 64, 4)))
	if de == 0 {
		goto H
	}
	Fn57541(m, bb, -1, 4, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto h
	}
	dg = *I(p.Add(a, v(u(l0))+36))
	bc = 0
	Fn57541(m, dg+16, bc, 4, bc)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto h
	}
	bd = *I(p.Add(a, v(u(l0))+20))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 64, 4)))
	if di != 0 {
		goto I
	}
	be = 0
J:
	dj = *I(p.Add(a, v(u(l0))+12))
	dk = *I(p.Add(a, v(u(l0))+8))
	dl = *I(p.Add(a, v(u(l0))+16))
	dm = *I(p.Add(a, v(u(l0))+40))
	Fn57764(m, be, dj, dk, dl, dm, s)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto h
	}
	goto e
t:
	aI = aH + 64
	goto u
v:
	*I(p.Add(a, v(u(c))+136)) = i(512) << (uint(aK) % 32) & 130048
	ch = 0
	ci = i(*H(p.Add(a, k[54])))
	cj = i(*B(p.Add(a, k[55])))
	aL = (ci | cj<<16) & 131071
	if aL != 0 {
		goto K
	}
	am = 147456
L:
	*H(p.Add(a, v(u(c))+140)) = h(am)
	ck = i(*B(p.Add(a, v(u(c))+142)))
	aM = 16
	cl = i(u(ck<<(uint(aM)%32)&16515072|am) >> (uint(aM) % 32))
	*B(p.Add(a, v(u(c))+142)) = b(cl)
	goto w
K:
	am = aL | 131072
	goto L
i:
	cq = *I(p.Add(a, k[53]))
	if u((cq+-1)&(Z+92)) < 38 {
		goto A
	}
	aR = an
	aS = ap
M:
	if aS == -1 {
		goto N
	}
	cr = *I(p.Add(a, v(u(c))+36))
	o = Fn56794(m, c+32, c+128, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+116)) = l1
	*I(p.Add(a, v(u(c))+108)) = o
	eH = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 1))))
	eI = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 29, 1))))
	eJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 30, 1))))
	eK = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 31, 1))))
	eL = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 1))))
	eM = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 33, 1))))
	*I(p.Add(a, v(u(c))+112)) = c + 144
	if l2 != eM|(eI<<32|eH<<40|eJ<<24|eK<<16|eL<<8) {
		goto j
	}
	eN = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 41, 1))))
	eO = j(*B(p.Add(a, v(u(o))+40)))
	eP = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 42, 1))))
	eQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 43, 1))))
	if v(eN<<16|eO<<24|eP<<8|eQ) < v(l3) {
		goto j
	}
	Fn56812(m, c+80, c+108, l1, c+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	eR = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+128)) = eR
O:
	Fn57561(m, c+144)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	e = c + 144
	aq = 1
	z = 0
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = t
	aT = c + 696
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(aq)
	*I(p.Add(a, v(u(e))+1084)) = z
	*J(p.Add(a, v(u(e))+1076)) = t
	aU = c + 708
	*I(p.Add(a, v(u(e))+548)) = aU
	*I(p.Add(a, base.MemoryEA(m, v(u(c+704)), 0, 4))) = z
	*I(p.Add(a, u(aT))) = aU
	cw = 556
	cx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	cy = cx + aq
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(cy))
	*J(p.Add(a, u(e))) = t
	aV = c + 152
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = t
	*I(p.Add(a, v(u(e))+540)) = z
	*J(p.Add(a, v(u(e))+532)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4))) = z
	aW = c + 164
	*I(p.Add(a, v(u(e))+4)) = aW
	*I(p.Add(a, u(aV))) = aW
	cz = 12
	cA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	cB = cA + aq
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(cB))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = t
	*H(p.Add(a, v(u(e))+1088)) = h(z)
	*B(p.Add(a, v(u(e))+1090)) = b(z)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	cC = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(c))+84)) = 433
	*I(p.Add(a, v(u(c))+80)) = 504208
	eT = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, u(c))) = eT
	ar = 0
	aX = Fn53750(m, c+68, c+136, 2, ar, ar, c, cC, ar)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+32)) = aX
	cE = *I(p.Add(a, v(u(c))+128))
	aR = aX
	aS = cE
	goto M
N:
	if l4 == 11 {
		goto P
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 184, 4)))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 89, 1))))
	cG = i(*B(p.Add(a, v(u(ab))+88)))
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 90, 1))))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 91, 1))))
	if cF|cG|cH|cI != 0 {
		goto Q
	}
P:
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 46, 1))))
	if cJ&192 == 0 {
		goto R
	}
	cK = *I(p.Add(a, v(u(l0))+36))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 4, 4)))
	aY = 24
	aZ = 65280
	a0 = 8
	Fn58154(m, l1, ac<<(uint(aY)%32)|ac&aZ<<(uint(a0)%32)|(i(u(ac)>>(uint(a0)%32))&aZ|i(u(ac)>>(uint(aY)%32))))
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
R:
	cM = Fn56851(m, c+32)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
Q:
	cO = *I(p.Add(a, v(u(l0))+36))
	a1 = 4
	Fn57541(m, cO+a1, -1, a1, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	Fn56669(m, l0, c+144)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	a2 = *I(p.Add(a, v(u(l0))+20))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 64, 4)))
	if cR != 0 {
		goto S
	}
	a3 = 0
T:
	cS = *I(p.Add(a, v(u(l0))+12))
	cT = *I(p.Add(a, v(u(l0))+8))
	cU = *I(p.Add(a, v(u(l0))+16))
	cV = *I(p.Add(a, v(u(l0))+40))
	Fn57764(m, a3, cS, cT, cU, cV, c+144)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	Fn57561(m, c+144)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	cY = Fn53157(m, c+144)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto b
	}
	goto e
j:
	Fn56795(m, c+80, c+108)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	eS = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+128)) = eS
	goto O
S:
	a3 = a2 + 64
	goto T
D:
	bf = c + 152
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8))) = E
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4))) = y
	bg = c + 164
	*I(p.Add(a, u(bf))) = bg
	*J(p.Add(a, v(u(c))+144)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 684, 4))) = y
	*J(p.Add(a, v(u(c))+676)) = E
	*I(p.Add(a, v(u(c))+148)) = bg
	dr = 156
	ds = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(156), 4)))))
	bh = 1
	dt = ds + bh
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(156), 4))), u(dt))
	bi = c + 696
	*J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+704)), 0, 4))) = y
	bj = c + 708
	*I(p.Add(a, u(bi))) = bj
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 688, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4))) = y
	*J(p.Add(a, v(u(c))+1220)) = E
	*I(p.Add(a, v(u(c))+692)) = bj
	du = 700
	dv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(700), 4)))))
	dw = dv + bh
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(700), 4))), u(dw))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1236, 4))) = y
	*B(p.Add(a, v(u(c))+1234)) = b(y)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1248, 4))) = y
	f = c + 144
	au = 1
	A = 0
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = w
	bk = c + 696
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(au)
	*I(p.Add(a, v(u(f))+1084)) = A
	*J(p.Add(a, v(u(f))+1076)) = w
	bl = c + 708
	*I(p.Add(a, v(u(f))+548)) = bl
	*I(p.Add(a, base.MemoryEA(m, v(u(c+704)), 0, 4))) = A
	*I(p.Add(a, u(bk))) = bl
	dx = 556
	dy = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	dz = dy + au
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(dz))
	*J(p.Add(a, u(f))) = w
	bm = c + 152
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = w
	*I(p.Add(a, v(u(f))+540)) = A
	*J(p.Add(a, v(u(f))+532)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4))) = A
	bn = c + 164
	*I(p.Add(a, v(u(f))+4)) = bn
	*I(p.Add(a, u(bm))) = bn
	dA = 12
	dB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	dC = dB + au
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(dC))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = w
	*H(p.Add(a, v(u(f))+1088)) = h(A)
	*B(p.Add(a, v(u(f))+1090)) = b(A)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	bo = *I(p.Add(a, v(u(c))+1244))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1100, 4)))
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo<<2+av)), 14862256, 1))))
	if dD != 1 {
		goto U
	}
	*I(p.Add(a, v(u(c))+1244)) = av
U:
	if av != 2 {
		goto k
	}
	if bo != 2 {
		goto k
	}
	dE = i(*B(p.Add(a, v(u(c))+1234)))
	if dE != 1 {
		goto V
	}
	dF = *I(p.Add(a, v(u(c))+1236))
	G = dF<<6&8128 + 18416584
	dG = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch dG + -1 {
	case 0, 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	default:
	}
	e8 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
f:
	bp = 0
	*I(p.Add(a, v(u(c))+1236)) = bp
	*B(p.Add(a, v(u(c))+1234)) = b(bp)
V:
	*I(p.Add(a, v(u(c))+1244)) = 2
k:
	*I(p.Add(a, v(u(c))+76)) = l1
	*I(p.Add(a, v(u(c))+68)) = 0
	*I(p.Add(a, v(u(c))+72)) = c + 144
	dH = Fn56690(m, c+68, as)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *I(p.Add(a, v(u(c))+68))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 184, 4)))
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 96, 1))))
	aw = 8
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 97, 1))))
	bq = dK<<(uint(aw)%32) | dL
	*I(p.Add(a, v(u(c))+132)) = bq
	aj = *I(p.Add(a, v(u(K))+92))
	br = 24
	bs = 65280
	ax = aj<<(uint(br)%32) | aj&bs<<(uint(aw)%32) | (i(u(aj)>>(uint(aw)%32))&bs | i(u(aj)>>(uint(br)%32)))
	*I(p.Add(a, v(u(c))+128)) = ax
	if ax == -1 {
		goto l
	}
	if 37 < u(bq) {
		goto l
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto d
F:
	c7 = Fn56852(m, c+80)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto aa
	}
	c9 = *I(p.Add(a, v(u(c))+136))
	e5 = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = e5
	*I(p.Add(a, v(u(c))+144)) = c9
	e6 = *J(p.Add(a, v(u(c))+136))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = e6
	da = *I(p.Add(a, v(u(l1))+20))
	e7 = *J(p.Add(a, base.MemoryEA(m, v(u(da)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = e7
	ba = c + 144
	Fn58256(m, c+108, l5+304, ba, ba)
	a = m.M
	db = m.ExcPending
	if db == 0 {
		goto G
	}
aa:
	goto c
H:
	Fn57541(m, bb, -1, 4, s)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto m
	}
	dp = *I(p.Add(a, v(u(l0))+36))
	Fn57541(m, dp+16, 0, 4, s)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto m
	}
	goto e
h:
	goto c
I:
	be = bd + 64
	goto J
m:
	goto c
Z:
	fc = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
	goto f
Y:
	fb = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
	goto f
X:
	fa = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
	goto f
W:
	e9 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
	goto f
l:
	dN = *I(p.Add(a, k[53]))
	if 37 < u((dN+-1)&(K+92)) {
		goto ab
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto d
ab:
	*J(p.Add(a, v(u(c))+120)) = -4294967296
	*I(p.Add(a, v(u(c))+116)) = l1
	*I(p.Add(a, v(u(c))+108)) = 0
	*I(p.Add(a, v(u(c))+112)) = c + 144
	bt = ax
ac:
	if bt == -1 {
		goto ad
	}
	dP = *I(p.Add(a, v(u(c))+72))
	C = Fn56794(m, c+68, c+128, dP)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+108)) = C
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 1))))
	ay = 8
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 21, 1))))
	bu = dR<<(uint(ay)%32) | dS
	*I(p.Add(a, v(u(c))+60)) = bu
	ak = *I(p.Add(a, v(u(C))+16))
	bv = 24
	bw = 65280
	az = ak<<(uint(bv)%32) | ak&bw<<(uint(ay)%32) | (i(u(ak)>>(uint(ay)%32))&bw | i(u(ak)>>(uint(bv)%32)))
	*I(p.Add(a, v(u(c))+56)) = az
	if az == -1 {
		goto n
	}
	if 37 < u(bu) {
		goto n
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto d
ad:
	Fn57561(m, c+144)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *I(p.Add(a, v(u(l0))+36))
	bE = ef + 4
	eg = *I(p.Add(a, v(u(l0))+20))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 64, 4)))
	if eh == 0 {
		goto ae
	}
	Fn57541(m, bE, -1, 4, 0)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *I(p.Add(a, v(u(l0))+36))
	bF = 0
	Fn57541(m, ej+16, bF, 4, bF)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bG = *I(p.Add(a, v(u(l0))+20))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 64, 4)))
	if el != 0 {
		goto af
	}
	bH = 0
ag:
	em = *I(p.Add(a, v(u(l0))+12))
	en = *I(p.Add(a, v(u(l0))+8))
	eo = *I(p.Add(a, v(u(l0))+16))
	ep = *I(p.Add(a, v(u(l0))+40))
	Fn57764(m, bH, em, en, eo, ep, s)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
ah:
	eu = Fn53157(m, c+144)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto b
	}
	goto e
n:
	dU = *I(p.Add(a, k[53]))
	if u((dU+-1)&(C+16)) < 38 {
		goto z
	}
	bx = az
ai:
	if bx == -1 {
		goto aj
	}
	dV = *I(p.Add(a, v(u(c))+72))
	r = Fn56794(m, c+68, c+56, dV)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = l1
	*I(p.Add(a, v(u(c))+32)) = r
	fd = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 34, 1))))
	fe = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 35, 1))))
	ff = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))))
	fg = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 37, 1))))
	fh = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 38, 1))))
	fi = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 39, 1))))
	*I(p.Add(a, v(u(c))+36)) = c + 144
	if l2 != fi|(fe<<32|fd<<40|ff<<24|fg<<16|fh<<8) {
		goto o
	}
	fj = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 45, 1))))
	fk = j(*B(p.Add(a, v(u(r))+44)))
	fl = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 46, 1))))
	fm = j(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 47, 1))))
	if fj<<16|fk<<24|fl<<8|fm != l3 {
		goto o
	}
	Fn56809(m, c+24, c+32, l1, c+68, C+12, K+72)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
ak:
	bL = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+56)) = bL
	bx = base.I32_wrap_i64(bL)
	goto ai
aj:
	Fn56795(m, c+32, c+108)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	fn = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+128)) = fn
	*I(p.Add(a, v(u(c))+108)) = 0
	Fn57561(m, c+144)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	g = c + 144
	aA = 1
	D = 0
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 544, 8))) = x
	by = c + 696
	*J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1120, 8))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1128, 1))) = b(aA)
	*I(p.Add(a, v(u(g))+1084)) = D
	*J(p.Add(a, v(u(g))+1076)) = x
	bz = c + 708
	*I(p.Add(a, v(u(g))+548)) = bz
	*I(p.Add(a, base.MemoryEA(m, v(u(c+704)), 0, 4))) = D
	*I(p.Add(a, u(by))) = bz
	d1 = 556
	d2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4)))))
	d3 = d2 + aA
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4))), u(d3))
	*J(p.Add(a, u(g))) = x
	bA = c + 152
	*J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8))) = x
	*I(p.Add(a, v(u(g))+540)) = D
	*J(p.Add(a, v(u(g))+532)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 4))) = D
	bB = c + 164
	*I(p.Add(a, v(u(g))+4)) = bB
	*I(p.Add(a, u(bA))) = bB
	d4 = 12
	d5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4)))))
	d6 = d5 + aA
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), u(d6))
	*J(p.Add(a, v(u(g))+1104)) = 12231
	*J(p.Add(a, v(u(g))+1096)) = x
	*H(p.Add(a, v(u(g))+1088)) = h(D)
	*B(p.Add(a, v(u(g))+1090)) = b(D)
	*I(p.Add(a, v(u(g))+1112)) = g
	Fn57559(m, g)
	a = m.M
	bC = *I(p.Add(a, v(u(c))+1244))
	aB = *I(p.Add(a, v(u(s))+1100))
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC<<2+aB)), 14862256, 1))))
	if d7 != 1 {
		goto al
	}
	*I(p.Add(a, v(u(c))+1244)) = aB
al:
	if aB != 2 {
		goto p
	}
	if bC != 2 {
		goto p
	}
	d8 = i(*B(p.Add(a, v(u(c))+1234)))
	if d8 != 1 {
		goto am
	}
	d9 = *I(p.Add(a, v(u(c))+1236))
	L = d9<<6&8128 + 18416584
	ea = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ea + -1 {
	case 0, 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	default:
	}
	fo = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
g:
	bD = 0
	*I(p.Add(a, v(u(c))+1236)) = bD
	*B(p.Add(a, v(u(c))+1234)) = b(bD)
am:
	*I(p.Add(a, v(u(c))+1244)) = 2
p:
	eb = Fn56690(m, c+68, as)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *I(p.Add(a, v(u(c))+128))
	bt = ed
	goto ac
o:
	Fn56795(m, c+24, c+32)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto ak
aq:
	fs = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
	goto g
ap:
	fr = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
	goto g
ao:
	fq = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
	goto g
an:
	fp = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, L, i(0), 8))), base.Ui64(j(1))))
	goto g
ae:
	Fn57541(m, bE, -1, 4, s)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *I(p.Add(a, v(u(l0))+36))
	Fn57541(m, es+16, 0, 4, s)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto ah
af:
	bH = bG + 64
	goto ag
	goto a
}
func Fn58897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bS, c, bT, bU, bV, bW, aD, bX, aE, bY, F, aF, bZ, aG, b0, b1 i
	var Z, aH, l, aI, b2, b3, aJ, b4, aK, aL, b5, b6, b7, aM, b8, b9 i
	var ca, d, aa, t, aN, aO, cb, cc, cd, aP, aQ, ce, cf, cg, aR, ch i
	var aS, ci, cj, C, ck, aT, G, aU, cl, cm, aV, cn, co, ab, ac, aW i
	var aX, aY, aZ, cp, n, w, cq, cr, a0, cs, ct, cu, cv, cw, cx, cy i
	var cz, cA, cB, cC, o, ad, a1, ae, cD, cE, cF, a2, cG, cH, cI, cJ i
	var af, x, cK, cL, cM, cN, cO, cP, cQ, cR, y, cS, K, ag, a3, a4 i
	var cT, L, a5, a6, a7, ah, ai, f, aj, N, ak, a8, cU, a9, ba, bb i
	var cV, cW, O, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, q, al, bc i
	var am, c7, c8, c9, bd, da, db, dc, dd, an, z, de, df, dg, dh, di i
	var dj, dk, P, be, dl, dm, dn, do, dp, bf, dq, bg, bh, dr, ds, bi i
	var bj, dt, ao, Q, du, dv, dw, dx, dy, dz, dA, R, dB, dC, dD, dE i
	var dF, dG, dH, dI, dJ, dK, bk, dL, dM, dN, dO, dP, dQ, dR, dS, dT i
	var dU, dV, bl, bm, dW, dX, dY, dZ, ap, bn, d0, d1, bo, d2, d3, d4 i
	var d5, d6, d7, d8, bp, d9, aq, bq, ea, eb, br, ec, ed, ee, ef, r i
	var eg, eh, S, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu i
	var bs, ev, ew, ex, ey, ez, bt, eA, bu, ar, bv, eB, T, as, bw, eC i
	var eD, W, bx, eE, at, by, au, D, av, aw, ax, eF, s, eG, eH, eI i
	var bz, eJ, eK, eL, eM, eN, eO, bA, eP, eQ, eR, eS, E, bB, eT, ay i
	var X, eU, eV, eW, az, bC, eX, eY, eZ, aA, e0, e1, bD, e2, e3, bE i
	var e, bF, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg i
	var fh, fi, A, fj, g, fk, fl, fm, fn, fo, bG, bH, fp, fq, bI, fr j
	var fs, ft, fu, fv, fw, aB, fx, fy, fz, fA, fB, fC, fD, bJ, fE, bK j
	var bL, fF, fG, bM, bN, fH, bO, bP, fI, bQ, bR, fJ, aC, fK, fL, fM j
	var Y, fN j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b2, b5, cb, ce, cl, cn, cE, cH, cP, c1, c8, db, dj, dz, dG, dL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dP, dT, d2, d9, ec, ee, eh, eA, eN, fd, fk, fl, fm, fn, fo, fN
	bS = m.G0
	c = bS - 1248
	m.G0 = c
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	if bT == 0 {
		goto d
	}
	fh = *J(p.Add(a, v(u(l0))+360))
	if fh == 0 {
		goto d
	}
	bU = *I(p.Add(a, v(u(l0))+100))
	if bU == 2 {
		goto d
	}
	bV = i(*B(p.Add(a, v(u(l0))+425)))
	if bV != 1 {
		goto D
	}
	bW = *I(p.Add(a, v(u(l0))+428))
	if bW == 0 {
		goto E
	}
D:
	aD = Fn54769(m, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aD == 10 {
		goto d
	}
	if aD != 19 {
		goto F
	}
d:
	aE = 0
	if l1 == aE {
		bl = aE
		goto G
	}
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1128, 1))) = b(bY)
	F = 0
	aF = *I(p.Add(a, v(u(l0))+384))
	if aF == F {
		Z = F
		goto k
	}
	bZ = *I(p.Add(a, v(u(l0))+388))
	if bZ != 0 {
		goto H
	}
	aG = 0
	b0 = *I(p.Add(a, v(u(l0))+392))
	if b0 == aG {
		Z = aG
		goto k
	}
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 224
	*I(p.Add(a, v(u(c))+56)) = 338445
	fi = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+48)) = fi
	Fn52839(m, aF+4, c+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Z = 1
k:
	aH = c + 64
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = A
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = l
	aI = c + 76
	*I(p.Add(a, u(aH))) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 4))) = l
	*J(p.Add(a, v(u(c))+588)) = A
	*I(p.Add(a, v(u(c))+60)) = aI
	b2 = 68
	b3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	aJ = 1
	b4 = b3 + aJ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(b4))
	aK = c + 608
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 4))) = l
	aL = c + 620
	*I(p.Add(a, u(aK))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1140, 4))) = l
	*J(p.Add(a, v(u(c))+1132)) = A
	*I(p.Add(a, v(u(c))+604)) = aL
	b5 = 612
	b6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(612), 4)))))
	b7 = b6 + aJ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(612), 4))), u(b7))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = l
	*B(p.Add(a, v(u(c))+1146)) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4))) = l
	aM = *I(p.Add(a, v(u(l0))+396))
	if aM == 0 {
		G = F
		goto f
	}
	b8 = *I(p.Add(a, v(u(l0))+400))
	if b8 != 0 {
		goto I
	}
	b9 = *I(p.Add(a, v(u(l0))+404))
	if b9 == 0 {
		G = F
		goto f
	}
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4))) = 224
	*I(p.Add(a, v(u(c))+1224)) = 338445
	fj = *J(p.Add(a, v(u(c))+1224))
	*J(p.Add(a, v(u(c))+40)) = fj
	Fn52839(m, aM+4, c+40)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	d = c + 56
	aa = 1
	t = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	aN = c + 608
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(aa)
	*I(p.Add(a, v(u(d))+1084)) = t
	*J(p.Add(a, v(u(d))+1076)) = g
	aO = c + 620
	*I(p.Add(a, v(u(d))+548)) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 4))) = t
	*I(p.Add(a, u(aN))) = aO
	cb = 556
	cc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	cd = cc + aa
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(cd))
	*J(p.Add(a, u(d))) = g
	aP = c + 64
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = t
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = t
	aQ = c + 76
	*I(p.Add(a, v(u(d))+4)) = aQ
	*I(p.Add(a, u(aP))) = aQ
	ce = 12
	cf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	cg = cf + aa
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(cg))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(t)
	*B(p.Add(a, v(u(d))+1090)) = b(t)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aR = *I(p.Add(a, v(u(c))+1156))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR<<2)), 14862258, 1))))
	if ch != 1 {
		goto J
	}
	*I(p.Add(a, v(u(c))+1156)) = 2
J:
	if aR != 2 {
		G = 1
		goto f
	}
	aS = 1
	ci = i(*B(p.Add(a, v(u(c))+1146)))
	if ci != aS {
		goto K
	}
	cj = *I(p.Add(a, v(u(c))+1148))
	C = cj<<6&8128 + 18416584
	ck = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ck + -1 {
	case 0, 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	default:
	}
	fk = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
e:
	aT = 0
	*I(p.Add(a, v(u(c))+1148)) = aT
	*B(p.Add(a, v(u(c))+1146)) = b(aT)
K:
	*I(p.Add(a, v(u(c))+1156)) = 2
	G = aS
f:
	aU = *I(p.Add(a, v(u(l0))+388))
	if aU == 0 {
		goto P
	}
	cl = Fn58977(m, aU, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
P:
	aV = *I(p.Add(a, v(u(l0))+400))
	if aV == 0 {
		goto Q
	}
	cn = Fn58977(m, aV, c+56)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
Q:
	ab = l0 + 384
	ac = l0 + 396
	aW = *I(p.Add(a, v(u(l0))+404))
	aX = *I(p.Add(a, v(u(l0))+392))
	if aX != 0 {
		goto R
	}
	if aW != 0 {
		goto S
	}
	ao = 0
l:
	if Z == 0 {
		goto m
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	du = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Q, i(4), 4))), u(du))
	dv = base.AtomicLoad32_8u(m, Q, i(32))
	if dv != 1 {
		goto m
	}
	dw = 0
	base.AtomicStore32_8(m, Q, i(32), dw)
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	Fn57688(m, dx)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	dz = 0
	dA = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = dA + 1
m:
	if G == 0 {
		goto T
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	dB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(4), 4))), u(dB))
	dC = base.AtomicLoad32_8u(m, R, i(32))
	if dC != 1 {
		goto U
	}
	dD = 0
	base.AtomicStore32_8(m, R, i(32), dD)
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	Fn57688(m, dE)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	dG = 0
	dH = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = dH + 1
U:
	Fn57561(m, c+56)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
T:
	dJ = 0
	dK = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427039, 1))))
	if dK&64 == dJ {
		goto n
	}
	bk = 0
	dL = 18442264
	bK = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bk, i(18442264), 8)))))
	bL = bK + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bk, i(18442264), 8))), v(bL))
	fF = *J(p.Add(a, base.MemoryEA(m, 0, 18442272, 8)))
	if bK < fF {
		goto n
	}
	*J(p.Add(a, k[57])) = bL
n:
	dM = base.AtomicLoad32_8u(m, i(0), i(17902488))
	if dM != 1 {
		goto V
	}
	Fn58840(m, l0, l1)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
V:
	dT = Fn53157(m, c+56)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	Fn57561(m, l1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bl = ao
G:
	bm = 0
	*B(p.Add(a, v(u(l0))+237)) = b(bm)
	*B(p.Add(a, v(u(l0))+228)) = b(bm)
	dW = i(*B(p.Add(a, v(u(l0))+425)))
	if dW != 1 {
		goto o
	}
	dX = *I(p.Add(a, v(u(l0))+428))
	if dX != 0 {
		goto o
	}
	dY = i(*B(p.Add(a, v(u(l0))+208)))
	if dY == 1 {
		goto W
	}
	dZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(184), 4)))))
	if dZ != 0 {
		goto X
	}
	ap = *I(p.Add(a, v(u(l0))+72))
	if ap == 0 {
		goto Y
	}
	bn = 1
	*I(p.Add(a, v(u(l0))+72)) = ap | bn
	*B(p.Add(a, base.MemoryEA(m, v(u(ap&-2)), 48, 1))) = b(bn)
Y:
	d0 = 0
	d1 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427039, 1))))
	if d1&32 == d0 {
		goto p
	}
	bo = 0
	d2 = 18442168
	bM = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bo, i(18442168), 8)))))
	bN = bM + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bo, i(18442168), 8))), v(bN))
	fH = *J(p.Add(a, base.MemoryEA(m, 0, 18442176, 8)))
	if bM < fH {
		goto p
	}
	*J(p.Add(a, k[58])) = bN
p:
	d3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(d3))
c:
	ed = 0
	ee = *I(p.Add(a, k[59]))
	ef = m.G0
	r = ef - 16
	m.G0 = r
	eg = *I(p.Add(a, v(u(l0))+264))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = eg
	eh = Fn55729(m, r, l0, r+8, r+15)
	a = m.M
	S = *I(p.Add(a, v(u(r))+8))
	if S == ed {
		goto g
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 5848, 4)))
	if ei != 0 {
		goto g
	}
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 452, 1))))
	if ej != 0 {
		goto g
	}
	ek = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 453, 1))) = b(ek)
	el = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 6588, 4)))
	*I(p.Add(a, v(u(S))+v(k[60]))) = el & -21
g:
	m.G0 = r + 16
	if l1 == 0 {
		goto q
	}
	em = *I(p.Add(a, v(u(l0))+388))
	if em == 0 {
		goto Z
	}
	Fn58981(m, l0+384, 0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
Z:
	eo = *I(p.Add(a, v(u(l0))+400))
	if eo == 0 {
		goto aa
	}
	Fn58981(m, l0+396, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
aa:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1120, 8)))
	if aC == 0 {
		goto h
	}
	eq = i(*B(p.Add(a, v(u(l0))+227)))
	if eq != 1 {
		goto ab
	}
	er = 1
	*B(p.Add(a, v(u(l0))+228)) = b(er)
	es = i(*B(p.Add(a, v(u(l0))+236)))
	*B(p.Add(a, v(u(l0))+237)) = b(es)
h:
	*J(p.Add(a, v(u(l0))+256)) = aC
	ey = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ey != 0 {
		goto q
	}
	Fn58504(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
q:
	bt = *I(p.Add(a, v(u(l0))+384))
	if bt == 0 {
		goto ac
	}
	eA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, bt, i(132), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(l0))+384)) = 0
ac:
	bu = *I(p.Add(a, v(u(l0))+316))
	if bu == 0 {
		goto ad
	}
	ar = bu
ae:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 28, 4)))
	Fn58784(m, l0, ar)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if bv != 0 {
		ar = bv
		goto ae
	}
ad:
	T = *I(p.Add(a, v(u(l0))+432))
	if T == 0 {
		goto r
	}
	fK = *J(p.Add(a, v(u(l0))+360))
	if fK == 0 {
		aA = T
		goto i
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	if bw == 0 {
		goto af
	}
	eC = *I(p.Add(a, v(u(as))+4))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(eC+eD*(bw+-1))), 4, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	at = 0
	by = eE
ag:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	if au != bx {
		at = au
		by = au
		goto ag
	}
	if at == 0 {
		aA = T
		goto i
	}
	D = at
	av = bx
s:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	if ax == 0 {
		E = av
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 1703
	*I(p.Add(a, v(u(c))+56)) = 503479
	eF = *I(p.Add(a, u(aw)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 320, 4)))
	fL = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = fL
	Fn52839(m, s, c+8)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	eI = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), u(eI))
	bz = 1
	eJ = base.AtomicLoad32_8u(m, s, i(28))
	if eJ != bz {
		goto ai
	}
	eK = 0
	base.AtomicStore32_8(m, s, i(28), eK)
	eL = *I(p.Add(a, v(u(s))+4))
	Fn57688(m, eL)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = 0
	eO = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = eO + 1
ai:
	if eH&bz != 0 {
		goto aj
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	if bA == 0 {
		goto ak
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 12, 4)))
	Fn59022(m, bA, ax, eQ)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(aw))+12)) = 0
aj:
	eS = *I(p.Add(a, u(W)))
	E = eS
ah:
	bB = *I(p.Add(a, v(u(D))+8))
	if bB != E {
		goto al
	}
	eT = *I(p.Add(a, v(u(W))+4))
	ay = D
am:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	if X == eT {
		goto an
	}
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	if ay == eU {
		ay = X
		goto am
	}
	D = X
	av = E
	goto s
E:
	Fn58989(m, 1411509, 503479, 2174)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn58989(m, 0, 503479, 2188)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	dO = i(m.ExcTag)
	fG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dP = Fn53157(m, c+56)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(dO)
		m.ExcVals[0] = v(fG)
		m.ExcPending = 1
	}
	goto a
O:
	fo = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
	goto e
N:
	fn = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
	goto e
M:
	fm = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
	goto e
L:
	fl = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, C, i(0), 8))), base.Ui64(j(1))))
	goto e
t:
	if n == 0 {
		goto ao
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if cq == -1 {
		goto ap
	}
ao:
	if w == 0 {
		goto u
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	if cr != -1 {
		goto u
	}
	a0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1216)), 0, 4))) = a0
	bG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1208)), 0, 8))) = bG
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1200, 8))) = bG
	if n == a0 {
		goto aq
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if cs != -1 {
		goto v
	}
	Fn58729(m, c+1200, n)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
v:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4)))
	if cv != -1 {
		goto w
	}
aq:
	Fn58729(m, c+1200, w)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
w:
	*I(p.Add(a, v(u(c))+1196)) = 1551
	*I(p.Add(a, v(u(c))+1192)) = 503479
	cx = *I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4)))
	fp = *J(p.Add(a, v(u(c))+1192))
	*J(p.Add(a, v(u(c))+32)) = fp
	Fn52839(m, cx+328, c+32)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4))) = 617
	*I(p.Add(a, v(u(c))+1224)) = 338297
	cz = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	fq = *J(p.Add(a, v(u(c))+1224))
	*J(p.Add(a, v(u(c))+24)) = fq
	Fn52839(m, cz+256, c+24)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	cB = *I(p.Add(a, k[61]))
	bI = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, cB, i(184), 8))), base.Ui64(j(1))))
	if bI&255 != 0 {
		goto ar
	}
	Fn58833(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
ar:
	*J(p.Add(a, v(u(l0))+56)) = bI
	o = *I(p.Add(a, k[61]))
	ad = i(*B(p.Add(a, v(u(l0))+424)))
	if ad != 0 {
		x = o
		goto x
	}
	a1 = 0
	*I(p.Add(a, v(u(l0))+88)) = a1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 292, 4)))
	*I(p.Add(a, v(u(l0))+84)) = ae
	if ae == a1 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 88, 4))) = l0
as:
	*I(p.Add(a, v(u(o))+292)) = l0
	cD = *I(p.Add(a, v(u(o))+288))
	if cD != 0 {
		goto at
	}
	*I(p.Add(a, v(u(o))+288)) = l0
at:
	cE = 296
	cF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(296), 4)))))
	a2 = 1
	cG = cF + a2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(296), 4))), u(cG))
	cH = 0
	cI = *I(p.Add(a, k[61]))
	cJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cI, i(296), 4)))))
	af = *I(p.Add(a, k[61]))
	if cJ != a2 {
		x = af
		goto x
	}
	fr = *J(p.Add(a, v(u(l0))+56))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, af, i(368), 8))), v(fr))
	x = af
x:
	cK = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(256), 4))), u(cK))
	cL = base.AtomicLoad32_8u(m, x, i(284))
	if cL != 1 {
		goto au
	}
	cM = 0
	base.AtomicStore32_8(m, x, i(284), cM)
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 260, 4)))
	Fn57688(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	cP = 0
	cQ = *I(p.Add(a, k[56]))
	*I(p.Add(a, k[56])) = cQ + 1
au:
	fs = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(c))+1200)) = fs
	cR = *I(p.Add(a, k[62]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 324, 4)))
	Fn58731(m, y, c+1200)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ag = *I(p.Add(a, u(y)))
	ft = *J(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1240)), 0, 8))) = ft
	a3 = 24
	fu = *J(p.Add(a, base.MemoryEA(m, v(u(y+a3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1232)), 0, 8))) = fu
	fv = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	*J(p.Add(a, v(u(c))+1224)) = fv
	a4 = base.I32_div_s(K-ag, a3)
	cT = m.G0
	L = cT - 16
	if a4 < 2 {
		goto y
	}
	a5 = i(u(a4+-2) >> 1)
	a6 = ag + a5*24
	fw = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8)))
	a7 = K + -24
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8)))
	if v(fw) <= v(aB) {
		goto y
	}
	fx = *J(p.Add(a, base.MemoryEA(m, v(u(K+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L+8)), 0, 8))) = fx
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(K+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = fy
	ai = a5
	aj = a6
	ak = a7
	ah = ai
	f = aj
	N = ak
av:
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = fz
	a8 = 16
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(f+a8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+a8)), 0, 4))) = cU
	a9 = 8
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(f+a9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+a9)), 0, 8))) = fA
	if ah == 0 {
		goto aw
	}
	ba = i(u(ah+-1) >> 1)
	bb = ag + ba*24
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8)))
	if v(aB) < v(fB) {
		ai = ba
		aj = bb
		ak = f
		ah = ai
		f = aj
		N = ak
		goto av
	}
aw:
	*J(p.Add(a, u(f))) = aB
	fC = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = fC
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(L+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4))) = cV
y:
	cW = 0
	O = *I(p.Add(a, k[62]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(328), 4))), u(cW))
	cX = base.AtomicLoad32_8u(m, O, i(356))
	if cX != 1 {
		P = ad
		goto j
	}
	cY = 0
	base.AtomicStore32_8(m, O, i(356), cY)
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 332, 4)))
	Fn57688(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c1 = 0
	c2 = *I(p.Add(a, k[56]))
	*I(p.Add(a, k[56])) = c2 + 1
	P = ad
j:
	be = *I(p.Add(a, v(u(l0))+392))
	if be == 0 {
		goto ax
	}
	dl = Fn58977(m, be, l1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto b
	}
	dn = *I(p.Add(a, v(u(l0))+404))
	do = *I(p.Add(a, v(u(l0))+392))
	Fn58963(m, l0, do, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	bf = base.B2i32(dn == 0)
	Fn58980(m, l0, ab, dl, bf, bf, l1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
ax:
	bg = P ^ 1
	bh = *I(p.Add(a, v(u(l0))+404))
	if bh == 0 {
		ao = bg
		goto l
	}
	dr = Fn58977(m, bh, c+56)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	bi = 1
	if aX != 0 {
		goto ay
	}
	bj = bi
az:
	Fn58980(m, l0, ac, dr, bi, bj, c+56)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto b
	}
	ao = bg
	goto l
z:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	n = aZ
	w = cp
	goto t
S:
	aZ = 0
	goto z
R:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aW != 0 {
		aZ = aY
		goto z
	}
	n = aY
	w = 0
	goto t
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1228, 4))) = 617
	*I(p.Add(a, v(u(c))+1224)) = 338297
	c3 = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	fD = *J(p.Add(a, v(u(c))+1224))
	*J(p.Add(a, v(u(c))+16)) = fD
	Fn52839(m, c3+256, c+16)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	c5 = *I(p.Add(a, k[61]))
	bJ = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c5, i(184), 8))), base.Ui64(j(1))))
	if bJ&255 != 0 {
		goto aA
	}
	Fn58833(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
aA:
	*J(p.Add(a, v(u(l0))+56)) = bJ
	q = *I(p.Add(a, k[61]))
	al = i(*B(p.Add(a, v(u(l0))+424)))
	if al != 0 {
		z = q
		goto A
	}
	bc = 0
	*I(p.Add(a, v(u(l0))+88)) = bc
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 292, 4)))
	*I(p.Add(a, v(u(l0))+84)) = am
	if am == bc {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 88, 4))) = l0
aB:
	*I(p.Add(a, v(u(q))+292)) = l0
	c7 = *I(p.Add(a, v(u(q))+288))
	if c7 != 0 {
		goto aC
	}
	*I(p.Add(a, v(u(q))+288)) = l0
aC:
	c8 = 296
	c9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(296), 4)))))
	bd = 1
	da = c9 + bd
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(296), 4))), u(da))
	db = 0
	dc = *I(p.Add(a, k[61]))
	dd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, dc, i(296), 4)))))
	an = *I(p.Add(a, k[61]))
	if dd != bd {
		z = an
		goto A
	}
	fE = *J(p.Add(a, v(u(l0))+56))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, an, i(368), 8))), v(fE))
	z = an
A:
	de = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(256), 4))), u(de))
	df = base.AtomicLoad32_8u(m, z, i(284))
	if df != 1 {
		P = al
		goto j
	}
	dg = 0
	base.AtomicStore32_8(m, z, i(284), dg)
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 260, 4)))
	Fn57688(m, dh)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	dj = 0
	dk = *I(p.Add(a, k[56]))
	*I(p.Add(a, k[56])) = dk + 1
	P = al
	goto j
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1216)), 0, 4))) = 0
	bH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1208)), 0, 8))) = bH
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1200, 8))) = bH
	Fn58729(m, c+1200, n)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if w == 0 {
		goto w
	}
	goto v
ay:
	bj = 2
	goto az
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 2134
	*I(p.Add(a, v(u(c))+56)) = 503479
	fM = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, u(c))) = fM
	Fn52839(m, l0, c)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	bD = 0
	*I(p.Add(a, v(u(l0))+232)) = bD
	e2 = i(*B(p.Add(a, v(u(l0))+40)))
	if e2 != 1 {
		bE = bD
		goto aD
	}
	e3 = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e3)
	bE = 1
aD:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(bE))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 453, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = -1
	Y = 0
	*J(p.Add(a, v(u(l0))+48)) = Y
	bF = 1
	*B(p.Add(a, v(u(l0))+226)) = b(bF)
	*B(p.Add(a, v(u(l0))+224)) = b(bF)
	*I(p.Add(a, v(u(l0))+220)) = 2
	*I(p.Add(a, v(u(l0))+216)) = 9359917
	*B(p.Add(a, v(u(l0))+208)) = b(e)
	*B(p.Add(a, v(u(l0))+68)) = b(e)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(192), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), u(e))
	*I(p.Add(a, v(u(l0))+428)) = e
	*H(p.Add(a, v(u(l0))+424)) = h(e)
	*I(p.Add(a, v(u(l0))+396)) = e
	*I(p.Add(a, v(u(l0))+384)) = e
	*J(p.Add(a, v(u(l0))+360)) = Y
	*I(p.Add(a, v(u(l0))+304)) = -1
	*I(p.Add(a, v(u(l0))+296)) = 10
	*B(p.Add(a, v(u(l0))+236)) = b(e)
	*I(p.Add(a, v(u(l0))+232)) = e
	base.AtomicStore32_8(m, l0, i(196), e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4))) = 91118598
	*B(p.Add(a, v(u(l0))+238)) = b(e)
	*B(p.Add(a, v(u(l0))+452)) = b(e)
	*J(p.Add(a, v(u(l0))+376)) = Y
	*I(p.Add(a, v(u(l0))+100)) = e
	*I(p.Add(a, v(u(l0))+300)) = e
	*J(p.Add(a, v(u(l0))+164)) = Y
	e4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(212), 4)))))
	e5 = Fn9565(m)
	a = m.M
	if e4 == e5 {
		goto aE
	}
	e6 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(212), 4))), u(e6))
	e7 = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(l0))+36)) = e7 & 536870911
aE:
	*I(p.Add(a, v(u(l0))+496)) = 0
	fN = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(464), 8))), base.Ui64(j(1))))
	e8 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(e8))
	e9 = base.AtomicLoad32_8u(m, l0, i(28))
	if e9 != 1 {
		goto aF
	}
	fa = 0
	base.AtomicStore32_8(m, l0, i(28), fa)
	fb = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, fb)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = 0
	fe = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = fe + 1
aF:
	ff = *I(p.Add(a, v(u(l0))+296))
	if ff != 10 {
		goto aG
	}
	m.G0 = c + 1248
	return
i:
	Fn54798(m, aA)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+432)) = 0
	goto r
W:
	Fn58989(m, 472410, 503479, 1980)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn58989(m, 1087656, 503479, 1989)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58881(m, l0, bl)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = i(*B(p.Add(a, v(u(l0))+424)))
	if d5 != 0 {
		goto aH
	}
	d6 = *I(p.Add(a, v(u(l0))+384))
	if d6 != 0 {
		goto aI
	}
aH:
	d7 = 0
	d8 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427039, 1))))
	if d8&16 == d7 {
		goto B
	}
	bp = 0
	d9 = 18442072
	bO = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bp, i(18442072), 8)))))
	bP = bO + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bp, i(18442072), 8))), v(bP))
	fI = *J(p.Add(a, base.MemoryEA(m, 0, 18442080, 8)))
	if bO < fI {
		goto B
	}
	*J(p.Add(a, k[63])) = bP
B:
	aq = *I(p.Add(a, v(u(l0))+72))
	if aq == 0 {
		goto c
	}
	bq = 1
	*I(p.Add(a, v(u(l0))+72)) = aq | bq
	*B(p.Add(a, base.MemoryEA(m, v(u(aq&-2)), 48, 1))) = b(bq)
	goto c
aI:
	ea = 0
	eb = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427039, 1))))
	if eb&8 == ea {
		goto c
	}
	br = 0
	ec = 18441976
	bQ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, br, i(18441976), 8)))))
	bR = bQ + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, br, i(18441976), 8))), v(bR))
	fJ = *J(p.Add(a, base.MemoryEA(m, 0, 18441984, 8)))
	if bQ < fJ {
		goto c
	}
	*J(p.Add(a, k[64])) = bR
	goto c
ab:
	et = 0
	eu = *I(p.Add(a, k[65]))
	if eu == et {
		goto aJ
	}
	bs = *I(p.Add(a, v(u(l0))+264))
	if bs == 0 {
		goto C
	}
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 6284, 4)))
	if ev != 1 {
		goto C
	}
aJ:
	ew = i(*B(p.Add(a, v(u(l0))+236)))
	if ew != 1 {
		goto h
	}
C:
	Fn58898(m, aC, l0)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto h
af:
	Fn58989(m, 1084660, 501720, 169)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	az = bB
aK:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if bC != E {
		az = bC
		goto aK
	}
	D = az
	av = E
	goto s
ak:
	Fn58989(m, 238551, 503479, 1714)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	eV = *I(p.Add(a, v(u(l0))+432))
	aA = eV
	goto i
aG:
	Fn58989(m, 795324, 503479, 2158)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60987(m *base.Module, l0 int32) int32 {
	a := m.M
	var jT, c, ek, g, l, el, d, jU, jV, jW, jX, jY, jZ, j0, j1, G i
	var ag, em, j2, j3, j4, j5, j6, j7, j8, j9, ka, en, kb, aX, A, kc i
	var kd, ke, aY, bG, bH, bI, bJ, bK, kf, kg, bL, eo, bM, bN, ah, aZ i
	var a0, bO, ep, a1, a2, eq, er, es, et, eu, ev, O, kh, ew, ai, aj i
	var ki, kj, ex, kk, kl, ey, km, kn, ez, ko, kp, eA, kq, P, Q, eB i
	var eC, eD, eE, eF, ak, al, kr, bP, ks, bQ, kt, bR, ku, bS, kv, bT i
	var eG, eH, R, eI, eJ, eK, eL, eM, kw, bU, eN, kx, eO, eP, ky, bV i
	var eQ, kz, eR, eS, kA, bW, eT, kB, eU, eV, kC, bX, eW, kD, eX, eY i
	var kE, eZ, bY, kF, e0, e1, bZ, a3, b0, C, e2, b1, kG, K, E, kH i
	var F, e3, kI, kJ, e4, kK, kL, e5, kM, kN, e6, kO, kP, e7, kQ, kR i
	var e8, kS, kT, e9, fa, kU, kV, fb, fc, b2, fd, b3, b4, b5, fe, b6 i
	var kW, kX, ff, fg, fh, b7, kY, kZ, a4, fi, fj, a5, k0, b8, k1, a6 i
	var k2, k3, am, k4, k5, fk, k6, b9, k7, a7, fl, ca, fm, k8, cb, fn i
	var cc, k9, la, lb, lc, ld, le, fo, lf, cd, lg, a8, fp, ce, fq, lh i
	var cf, fr, cg, li, lj, lk, ll, lm, ln, lo, lp, fs, lq, ch, lr, a9 i
	var ft, ci, fu, ls, cj, fv, ck, lt, lu, lv, lw, lx, fw, fx, ly, lz i
	var fy, fz, lA, ba, s, fA, fB, fC, an, lB, lC, lD, lE, lF, lG, ao i
	var lH, fD, lI, lJ, fE, fF, cl, fG, fH, fI, fJ, lK, fK, cm, lL, lM i
	var lN, lO, lP, lQ, fL, lR, fM, lS, lT, fN, cn, fO, fP, lU, D, x i
	var ap, y, lV, fQ, lW, co, lX, bb, fR, cp, fS, lY, cq, fT, cr, lZ i
	var l1, l2, fU, l3, cs, l4, bc, fV, ct, fW, l5, cu, fX, cv, l6, l7 i
	var fY, l8, cw, l9, bd, fZ, cx, f0, ma, cy, f1, cz, mb, mc, md, f2 i
	var me, mf, f3, mg, cA, mh, be, f4, cB, f5, mi, cC, f6, cD, mj, mk i
	var ml, mm, mn, cE, mo, bf, mp, f7, mq, mr, ms, mt, mu, mv, f8, mw i
	var cF, mx, bg, f9, cG, ga, my, cH, gb, cI, mz, mA, mB, aq, mC, gc i
	var aa, cJ, gd, ge, gf, mD, cK, mE, bh, gg, cL, gh, mF, cM, gi, cN i
	var mG, mH, mI, mJ, mK, gj, mL, cO, mM, bi, gk, cP, gl, mN, cQ, gm i
	var cR, mO, mP, mQ, mR, gn, mS, cS, mT, bj, gp, cT, gq, mU, cU, gr i
	var cV, mV, mW, mX, gs, mY, bk, gt, mZ, cW, m0, gu, gv, bl, m1, gw i
	var m2, gx, m3, cX, m4, bm, gy, cY, gz, m5, cZ, gA, c0, m6, m7, gB i
	var m8, m9, na, c1, ar, T, as, gC, nb, c2, nc, bn, gD, c3, gE, nd i
	var c4, gF, c5, ne, nf, ng, gG, nh, c6, ni, bo, gH, c7, gI, nj, c8 i
	var gJ, c9, nk, nl, nm, gK, gL, L, nn, da, gM, gN, gO, gP, bp, no i
	var np, nq, db, gQ, gR, dc, gS, gT, nr, dd, ns, bq, gU, de, gV, nt i
	var df, gW, dg, nu, nv, nw, gX, nx, dh, ny, br, gY, di, gZ, nz, dj i
	var g0, dk, nA, nB, g1, nC, dl, nD, bs, g2, dm, g3, nE, dn, g4, do i
	var nF, nG, nH, g5, nI, dp, nJ, bt, g6, dq, g7, nK, dr, g8, ds, nL i
	var nM, nN, nO, g9, bu, ab, at, V, dt, bv, bw, ac, ha, N, nP, hb i
	var hc, hd, he, hf, ad, r, z, f, au, av, bx, n, W, aw, du, nQ i
	var nR, by, hg, bz, dv, hh, hi, hj, nS, nT, ax, t, hk, hl, hm, ae i
	var nU, nV, nW, nX, nY, X, hn, ho, hp, hq, Y, Z, hr, hs, nZ, bA i
	var bB, ay, az, aA, ht, hu, n0, hv, hw, hx, hy, dw, n1, hz, n2, dx i
	var n3, n4, n5, hA, hB, n6, bC, w, hC, hD, hE, aB, n7, n8, n9, oa i
	var ob, oc, aC, od, hF, oe, of, hG, hH, dy, hI, hJ, hK, hL, og, hM i
	var hN, hO, dz, oh, oi, oj, dA, ok, ol, om, on, hP, oo, dB, op, bD i
	var hQ, dC, hR, oq, dD, hS, dE, or, os, ot, hT, ou, ov, ow, ox, hU i
	var oy, dF, oz, bE, hV, dG, hW, oA, dH, hX, dI, oB, oC, oD, o, q i
	var oE, dJ, oF, hY, hZ, oG, oH, h0, oI, oJ, dK, aD, h1, h2, h3, dL j
	var h4, h5, oK, dM, aE, h6, h7, h8, dN, h9, ia, dO, aF, ib, ic, id j
	var dP, ie, ig, oL, oM, oN, ih, oO, ii, oP, dQ, ij, ik, e, oQ, aG j
	var il, im, in, dR, io, ip, oR, aH, iq, ir, is, dS, it, iu, dT, aI j
	var iv, iw, ix, dU, iy, iz, dV, aJ, iA, iB, iC, dW, iD, iE, aK, iF j
	var iG, iH, dX, iI, iJ, iK, dY, aL, iL, iM, iN, dZ, iO, iP, iQ, oS j
	var iR, oT, aM, iS, iT, iU, d0, iV, iW, aN, iX, iY, iZ, d1, i0, i1 j
	var oU, i2, oV, oW, i3, i4, oX, i5, oY, oZ, d2, aO, i6, i7, i8, d3 j
	var i9, ja, d4, aP, jb, jc, jd, d5, je, jf, d6, o0, d7, aQ, jg, jh j
	var ji, d8, jj, jk, o1, jl, jm, af, d9, aR, jn, jo, jp, ea, jq, jr j
	var o2, aS, js, jt, ju, eb, jv, jw, ec, aT, jx, jy, jz, ed, jA, jB j
	var ee, aU, jC, jD, jE, ef, jF, jG, jH, bF, eg, aV, jI, jJ, jK, eh j
	var jL, jM, ei, aW, jN, jO, jP, ej, jQ, jR, o3, jS j
	jT = m.G0
	c = jT - 432
	m.G0 = c
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	el = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 52, 4)))
	jU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 18508, 4)))
	jV = *I(p.Add(a, base.MemoryEA(m, v(u(jU)), 6288, 4)))
	if jV != 0 {
		q = el
		goto c
	}
	jW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 592, 4)))
	switch jW {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
		q = el
	}
c:
	m.G0 = c + 432
	return q
k:
	q = -1
	goto c
K:
	lP = i(*B(p.Add(a, v(u(l0))+948)))
	if lP != 1 {
		fL = 0
		goto M
	}
	lQ = *I(p.Add(a, v(u(d))+168))
	fL = i(u(lQ)>>9) & 1
M:
	oP = *J(p.Add(a, v(u(l0))+888))
	lR = m.G1
	fM = l0 + 968
	lS = *I(p.Add(a, v(u(l0))+132))
	lT = m.G4
	fN = 0
	cn = fL
	dQ = oP
	fO = fN
N:
	fP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 4))) = fP
	if cn == fP {
		ik = dQ
		goto O
	}
	ij = (dQ + 3) & -4
	*J(p.Add(a, v(u(l0))+912)) = ij
	lU = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, v(u(d))+168)) = lU | 1048576
	ik = ij
O:
	D = 0
	x = cn
	e = ik
	ap = 1
	y = fO
P:
	oQ = *J(p.Add(a, v(u(l0))+896))
	if v(e) <= v(oQ) {
		goto Q
	}
	*J(p.Add(a, v(u(l0))+896)) = e
Q:
	if e&3 == 0 {
		goto R
	}
	lV = i(*B(p.Add(a, v(u(d))+171)))
	if lV&16 != 0 {
		goto S
	}
	if x != 0 {
		o = y
		goto d
	}
S:
	fQ = c + 336
	lW = m.G0
	co = lW - 16
	m.G0 = co
	if -1 < e {
		aG = e
		bb = fQ
		goto T
	}
	lX = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(fQ)), 0, 1))) = b(lX)
	aG = 0 - e
	bb = c + 337
T:
	fR = Fn65655(m, co+15, aG)
	a = m.M
	cp = bb + fR
	if fR&1 != 0 {
		goto U
	}
	cq = cp
	in = aG
V:
	if u(cq) <= u(bb) {
		goto W
	}
	fT = cq
	dR = in
X:
	cr = fT + -2
	io = 100
	ip = base.I64_div_u_s(dR, io)
	lZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(dR-ip*io)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 2))) = h(lZ)
	if u(bb) < u(cr) {
		fT = cr
		dR = ip
		goto X
	}
W:
	l1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 1))) = b(l1)
	m.G0 = co + 16
	*I(p.Add(a, v(u(c))+240)) = c + 336
	Fn60822(m, d, 177339, c+240)
	a = m.M
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	if x != 0 {
		o = y
		goto d
	}
R:
	if D == 0 {
		goto r
	}
	oR = *J(p.Add(a, v(u(d))+40))
	if e != oR {
		goto r
	}
	fU = c + 336
	l3 = m.G0
	cs = l3 - 16
	m.G0 = cs
	if -1 < e {
		aH = e
		bc = fU
		goto Y
	}
	l4 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(fU)), 0, 1))) = b(l4)
	aH = 0 - e
	bc = c + 337
Y:
	fV = Fn65655(m, cs+15, aH)
	a = m.M
	ct = bc + fV
	if fV&1 != 0 {
		goto Z
	}
	cu = ct
	is = aH
aa:
	if u(cu) <= u(bc) {
		goto ab
	}
	fX = cu
	dS = is
ac:
	cv = fX + -2
	it = 100
	iu = base.I64_div_u_s(dS, it)
	l6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(dS-iu*it)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 2))) = h(l6)
	if u(bc) < u(cv) {
		fX = cv
		dS = iu
		goto ac
	}
ab:
	l7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 1))) = b(l7)
	m.G0 = cs + 16
	dT = *J(p.Add(a, v(u(l0))+912))
	fY = c + 304
	l8 = m.G0
	cw = l8 - 16
	m.G0 = cw
	if -1 < dT {
		aI = dT
		bd = fY
		goto ad
	}
	l9 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(fY)), 0, 1))) = b(l9)
	aI = 0 - dT
	bd = c + 305
ad:
	fZ = Fn65655(m, cw+15, aI)
	a = m.M
	cx = bd + fZ
	if fZ&1 != 0 {
		goto ae
	}
	cy = cx
	ix = aI
af:
	if u(cy) <= u(bd) {
		goto ag
	}
	f1 = cy
	dU = ix
ah:
	cz = f1 + -2
	iy = 100
	iz = base.I64_div_u_s(dU, iy)
	mb = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(dU-iz*iy)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 2))) = h(mb)
	if u(bd) < u(cz) {
		f1 = cz
		dU = iz
		goto ah
	}
ag:
	mc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))) = b(mc)
	m.G0 = cw + 16
	*I(p.Add(a, v(u(c))+228)) = c + 304
	*I(p.Add(a, v(u(c))+224)) = c + 336
	Fn60822(m, d, 177609, c+224)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
r:
	f2 = base.B2i32(lS < fN) | base.B2i32(D == 0)
	me = Fn61009(m, l0, c+360, e, 20, f2|2)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if me == 0 {
		goto ai
	}
	if D == 0 {
		goto k
	}
	dV = *J(p.Add(a, v(u(l0))+912))
	f3 = c + 336
	mg = m.G0
	cA = mg - 16
	m.G0 = cA
	if -1 < dV {
		aJ = dV
		be = f3
		goto aj
	}
	mh = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(f3)), 0, 1))) = b(mh)
	aJ = 0 - dV
	be = c + 337
aj:
	f4 = Fn65655(m, cA+15, aJ)
	a = m.M
	cB = be + f4
	if f4&1 != 0 {
		goto ak
	}
	cC = cB
	iC = aJ
al:
	if u(cC) <= u(be) {
		goto am
	}
	f6 = cC
	dW = iC
an:
	cD = f6 + -2
	iD = 100
	iE = base.I64_div_u_s(dW, iD)
	mj = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(dW-iE*iD)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 2))) = h(mj)
	if u(be) < u(cD) {
		f6 = cD
		dW = iE
		goto an
	}
am:
	mk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 1))) = b(mk)
	m.G0 = cA + 16
	ml = *I(p.Add(a, base.MemoryEA(m, v(u(lT)), 0, 4)))
	*I(p.Add(a, v(u(c))+212)) = ml
	*I(p.Add(a, v(u(c))+208)) = c + 336
	Fn60822(m, d, 1443682, c+208)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	o = y
d:
	o3 = *J(p.Add(a, v(u(l0))+912))
	jS = o3 + 4
	*J(p.Add(a, v(u(l0))+912)) = jS
	cn = 1
	dQ = jS
	fO = o
	goto N
ao:
	fi = l0 + 576
	fj = 1
ap:
	a5 = fj & 1
	if a5 != 0 {
		goto s
	}
	k0 = i(*B(p.Add(a, v(u(l0))+948)))
	if k0 != 0 {
		goto s
	}
	b8 = 1
	*B(p.Add(a, v(u(d))+180)) = b(b8)
	*I(p.Add(a, v(u(d))+148)) = b8
	k1 = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, v(u(d))+168)) = k1 | 1048576
	q = b8
	goto c
J:
	j0 = *I(p.Add(a, v(u(l))+272))
	j1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1020, 4)))
	G = j0
	ag = j1
l:
	em = *I(p.Add(a, v(u(l0))+16))
	j2 = *I(p.Add(a, v(u(l0))+20))
	if u(j2) < u(em+G) {
		goto aq
	}
	if G == 0 {
		goto ar
	}
	base.MemoryCopy(m, ag, em, G)
ar:
	j3 = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = j3 + G
as:
	dJ = *J(p.Add(a, v(u(l0))+888))
	*J(p.Add(a, v(u(l0))+912)) = dJ
	en = i(*B(p.Add(a, v(u(l0))+948)))
	if en != 0 {
		goto t
	}
	*J(p.Add(a, v(u(l0))+904)) = dJ
	kb = i(*B(p.Add(a, v(u(l0))+949)))
	if kb != 1 {
		goto t
	}
	oF = *J(p.Add(a, v(u(l))+80))
	*J(p.Add(a, v(u(l))+80)) = oF + 1
t:
	aX = *I(p.Add(a, v(u(l))+272))
	hY = base.I64_extend_i32_u(aX)
	hZ = dJ + hY
	*J(p.Add(a, v(u(l0))+896)) = hZ
	*J(p.Add(a, v(u(l0))+888)) = hZ
	A = *I(p.Add(a, v(u(l0))+1020))
	kc = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if kc == 0 {
		goto at
	}
	kd = i(*B(p.Add(a, v(u(l0))+950)))
	if kd == 1 {
		goto au
	}
	q = 0
	goto c
L:
	oE = *J(p.Add(a, v(u(l0))+888))
	jX = *I(p.Add(a, v(u(l))+432))
	jY = Fn61009(m, l0, c+360, oE, jX, 1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if jY == 0 {
		goto ao
	}
	goto k
a:
	return 0
aq:
	j4 = *I(p.Add(a, v(u(l0))+88))
	j5 = m.T0[j4].(func(*base.Module, i, i, i) i)(m, l0, ag, G)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 == 0 {
		goto as
	}
	j7 = *I(p.Add(a, v(u(l0))+144))
	if j7 == 0 {
		goto av
	}
	j8 = *I(p.Add(a, v(u(d))+140))
	*I(p.Add(a, v(u(d))+140)) = j8 | 4
av:
	j9 = 1
	*B(p.Add(a, v(u(d))+180)) = b(j9)
	ka = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, v(u(d))+168)) = ka | 1048576
	goto k
at:
	if en != 0 {
		G = aX
		ag = A
		goto l
	}
	kZ = i(*B(p.Add(a, v(u(l0))+949)))
	if kZ != 1 {
		G = aX
		ag = A
		goto l
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	oG = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 8)))
	*J(p.Add(a, v(u(a4))+8)) = oG + 1
	oH = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 16, 8)))
	*J(p.Add(a, v(u(a4))+16)) = oH + hY
	G = aX
	ag = A
	goto l
au:
	ke = *I(p.Add(a, u(g)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ke)), 268, 4)))
	if A != 0 {
		goto aw
	}
	b7 = 0
ax:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 280, 4))) = b7
	kY = *I(p.Add(a, v(u(d))+116))
	*I(p.Add(a, v(u(d))+116)) = b7 + kY
	q = 0
	goto c
aw:
	bG = -1
	if u(aY) < 23 {
		bZ = A
		a3 = aY
		b0 = bG
		goto ay
	}
	if A&3 != 0 {
		goto az
	}
	ah = A
	aZ = bG
	a0 = aY
u:
	bO = base.I32_div_u_s(a0, i(20))
	ep = bO + -1
	if ep != 0 {
		goto aA
	}
	a1 = 0
	R = ah
	eI = aZ
	eJ = a1
	eK = a1
	eL = a1
	eM = a1
aB:
	kw = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bU = kw ^ eI
	eN = 4
aC:
	kx = *I(p.Add(a, base.MemoryEA(m, v(u(bU&255<<2)), 14736624, 4)))
	eO = kx ^ i(u(bU)>>8)
	eP = eN + -1
	if eP != 0 {
		bU = eO
		eN = eP
		goto aC
	}
	ky = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	bV = eK ^ ky ^ eO
	eQ = 4
aD:
	kz = *I(p.Add(a, base.MemoryEA(m, v(u(bV&255<<2)), 14736624, 4)))
	eR = kz ^ i(u(bV)>>8)
	eS = eQ + -1
	if eS != 0 {
		bV = eR
		eQ = eS
		goto aD
	}
	kA = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	bW = eJ ^ kA ^ eR
	eT = 4
aE:
	kB = *I(p.Add(a, base.MemoryEA(m, v(u(bW&255<<2)), 14736624, 4)))
	eU = kB ^ i(u(bW)>>8)
	eV = eT + -1
	if eV != 0 {
		bW = eU
		eT = eV
		goto aE
	}
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	bX = eL ^ kC ^ eU
	eW = 4
aF:
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(bX&255<<2)), 14736624, 4)))
	eX = kD ^ i(u(bX)>>8)
	eY = eW + -1
	if eY != 0 {
		bX = eX
		eW = eY
		goto aF
	}
	kE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	eZ = 4
	bY = eM ^ kE ^ eX
aG:
	kF = *I(p.Add(a, base.MemoryEA(m, v(u(bY&255<<2)), 14736624, 4)))
	e0 = kF ^ i(u(bY)>>8)
	e1 = eZ + -1
	if e1 != 0 {
		eZ = e1
		bY = e0
		goto aG
	}
	bZ = R + 20
	a3 = bO*-20 + a0
	b0 = e0
ay:
	if u(a3) < 8 {
		fd = bZ
		b3 = a3
		b4 = b0
		goto aH
	}
	C = bZ
	e2 = a3
	b1 = b0
aI:
	kG = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	K = 255
	E = 2
	kH = *I(p.Add(a, base.MemoryEA(m, v(u((kG^b1)&K<<(uint(E)%32))), 14736624, 4)))
	F = 8
	e3 = kH ^ i(u(b1)>>(uint(F)%32))
	kI = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+1)), 0, 1))))
	kJ = *I(p.Add(a, base.MemoryEA(m, v(u((kI^e3)&K<<(uint(E)%32))), 14736624, 4)))
	e4 = i(u(e3)>>(uint(F)%32)) ^ kJ
	kK = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+E)), 0, 1))))
	kL = *I(p.Add(a, base.MemoryEA(m, v(u((kK^e4)&K<<(uint(E)%32))), 14736624, 4)))
	e5 = i(u(e4)>>(uint(F)%32)) ^ kL
	kM = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+3)), 0, 1))))
	kN = *I(p.Add(a, base.MemoryEA(m, v(u((kM^e5)&K<<(uint(E)%32))), 14736624, 4)))
	e6 = i(u(e5)>>(uint(F)%32)) ^ kN
	kO = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+4)), 0, 1))))
	kP = *I(p.Add(a, base.MemoryEA(m, v(u((kO^e6)&K<<(uint(E)%32))), 14736624, 4)))
	e7 = i(u(e6)>>(uint(F)%32)) ^ kP
	kQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+5)), 0, 1))))
	kR = *I(p.Add(a, base.MemoryEA(m, v(u((kQ^e7)&K<<(uint(E)%32))), 14736624, 4)))
	e8 = i(u(e7)>>(uint(F)%32)) ^ kR
	kS = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+6)), 0, 1))))
	kT = *I(p.Add(a, base.MemoryEA(m, v(u((kS^e8)&K<<(uint(E)%32))), 14736624, 4)))
	e9 = i(u(e8)>>(uint(F)%32)) ^ kT
	fa = 7
	kU = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+fa)), 0, 1))))
	kV = *I(p.Add(a, base.MemoryEA(m, v(u((kU^e9)&K<<(uint(E)%32))), 14736624, 4)))
	fb = i(u(e9)>>(uint(F)%32)) ^ kV
	fc = C + F
	b2 = e2 + -8
	if u(fa) < u(b2) {
		C = fc
		e2 = b2
		b1 = fb
		goto aI
	}
	fd = fc
	b3 = b2
	b4 = fb
aH:
	if b3 == 0 {
		fh = b4
		goto aJ
	}
	b5 = fd
	fe = b3
	b6 = b4
aK:
	kW = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))))
	kX = *I(p.Add(a, base.MemoryEA(m, v(u((kW^b6)&255<<2)), 14736624, 4)))
	ff = kX ^ i(u(b6)>>8)
	fg = fe + -1
	if fg != 0 {
		b5 = b5 + 1
		fe = fg
		b6 = ff
		goto aK
	}
	fh = ff
aJ:
	b7 = fh ^ -1
	goto ax
az:
	bH = A + 1
	bI = A
	bJ = aY
	bK = bG
aL:
	kf = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))))
	kg = *I(p.Add(a, base.MemoryEA(m, v(u((kf^bK)&255<<2)), 14736624, 4)))
	bL = kg ^ i(u(bK)>>8)
	eo = 1
	bM = bI + eo
	bN = bJ + -1
	if bJ == eo {
		ah = bM
		aZ = bL
		a0 = bN
		goto u
	}
	if bH&3 != 0 {
		bH = bH + 1
		bI = bM
		bJ = bN
		bK = bL
		goto aL
	}
	ah = bM
	aZ = bL
	a0 = bN
	goto u
aA:
	a2 = 0
	eq = aZ
	er = a2
	es = ep
	et = a2
	eu = a2
	ev = a2
	O = ah
aM:
	kh = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	ew = kh ^ ev
	ai = 255
	aj = 2
	ki = *I(p.Add(a, base.MemoryEA(m, v(u(ew&ai<<(uint(aj)%32))), 14737648, 4)))
	kj = *I(p.Add(a, v(u(O))+12))
	ex = kj ^ eu
	kk = *I(p.Add(a, base.MemoryEA(m, v(u(ex&ai<<(uint(aj)%32))), 14737648, 4)))
	kl = *I(p.Add(a, v(u(O))+8))
	ey = kl ^ er
	km = *I(p.Add(a, base.MemoryEA(m, v(u(ey&ai<<(uint(aj)%32))), 14737648, 4)))
	kn = *I(p.Add(a, v(u(O))+4))
	ez = kn ^ et
	ko = *I(p.Add(a, base.MemoryEA(m, v(u(ez&ai<<(uint(aj)%32))), 14737648, 4)))
	kp = *I(p.Add(a, u(O)))
	eA = kp ^ eq
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(eA&ai<<(uint(aj)%32))), 14737648, 4)))
	P = 0
	Q = 8
	eB = kq
	eC = km
	eD = ko
	eE = kk
	eF = ki
aN:
	ak = 255
	al = 2
	kr = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(ew)>>(uint(Q)%32))&ak<<(uint(al)%32)+i(k[66]))), 0, 4)))
	bP = kr ^ eF
	ks = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(ex)>>(uint(Q)%32))&ak<<(uint(al)%32)+i(k[66]))), 0, 4)))
	bQ = ks ^ eE
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(ey)>>(uint(Q)%32))&ak<<(uint(al)%32)+i(k[66]))), 0, 4)))
	bR = kt ^ eC
	ku = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(ez)>>(uint(Q)%32))&ak<<(uint(al)%32)+i(k[66]))), 0, 4)))
	bS = ku ^ eD
	kv = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(eA)>>(uint(Q)%32))&ak<<(uint(al)%32)+i(k[66]))), 0, 4)))
	bT = kv ^ eB
	eG = P + 1024
	if eG != 3072 {
		P = eG
		Q = Q + 8
		eB = bT
		eC = bR
		eD = bS
		eE = bQ
		eF = bP
		goto aN
	}
	eH = es + -1
	if eH != 0 {
		eq = bT
		er = bR
		es = eH
		et = bS
		eu = bQ
		ev = bP
		O = O + 20
		goto aM
	}
	R = ah + bO*20 + -20
	eI = bT
	eJ = bR
	eK = bS
	eL = bQ
	eM = bP
	goto aB
s:
	h0 = *J(p.Add(a, v(u(l0))+888))
	*J(p.Add(a, v(u(l0))+912)) = h0
	a6 = -1
	k2 = Fn61127(m, g, fi, c+360, l0+968, a6, h0)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	if k2 != 0 {
		q = a6
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4)))
	if am != 0 {
		goto aO
	}
	oI = *J(p.Add(a, v(u(l0))+888))
	oJ = *J(p.Add(a, v(u(l0))+8))
	if oI+7 == oJ {
		q = a6
		goto c
	}
aO:
	k4 = *I(p.Add(a, v(u(l))+532))
	if u(am) < u(k4) {
		goto aP
	}
	k5 = *I(p.Add(a, v(u(l))+536))
	if u(am) <= u(k5) {
		goto aQ
	}
aP:
	if a5 == 0 {
		goto e
	}
	dK = *J(p.Add(a, v(u(l0))+888))
	fk = c + 336
	k6 = m.G0
	b9 = k6 - 16
	m.G0 = b9
	if -1 < dK {
		aD = dK
		a7 = fk
		goto aR
	}
	k7 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(fk)), 0, 1))) = b(k7)
	aD = 0 - dK
	a7 = c + 337
aR:
	fl = Fn65655(m, b9+15, aD)
	a = m.M
	ca = a7 + fl
	if fl&1 != 0 {
		goto aS
	}
	cb = ca
	h3 = aD
aT:
	if u(cb) <= u(a7) {
		goto aU
	}
	fn = cb
	dL = h3
aV:
	cc = fn + -2
	h4 = 100
	h5 = base.I64_div_u_s(dL, h4)
	k9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(dL-h5*h4)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 2))) = h(k9)
	if u(a7) < u(cc) {
		fn = cc
		dL = h5
		goto aV
	}
aU:
	la = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 1))) = b(la)
	m.G0 = b9 + 16
	*I(p.Add(a, v(u(c))+256)) = am
	*I(p.Add(a, v(u(c))+260)) = c + 336
	Fn60822(m, d, 1561538, c+256)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
e:
	oO = *J(p.Add(a, v(u(l0))+888))
	ii = oO + 1
	*J(p.Add(a, v(u(l0))+888)) = ii
	lM = *I(p.Add(a, v(u(l))+432))
	lN = Fn61009(m, l0, c+360, ii, lM, 1)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if lN == 0 {
		fj = 0
		goto ap
	}
	q = a6
	goto c
aQ:
	lc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	oK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8)))
	ld = Fn61009(m, l0, lc, oK, am, 1)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if ld == 0 {
		goto aW
	}
	if a5 == 0 {
		goto e
	}
	dM = *J(p.Add(a, v(u(l0))+888))
	fo = c + 336
	lf = m.G0
	cd = lf - 16
	m.G0 = cd
	if -1 < dM {
		aE = dM
		a8 = fo
		goto aX
	}
	lg = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(fo)), 0, 1))) = b(lg)
	aE = 0 - dM
	a8 = c + 337
aX:
	fp = Fn65655(m, cd+15, aE)
	a = m.M
	ce = a8 + fp
	if fp&1 != 0 {
		goto aY
	}
	cf = ce
	h8 = aE
aZ:
	if u(cf) <= u(a8) {
		goto a0
	}
	fr = cf
	dN = h8
a1:
	cg = fr + -2
	h9 = 100
	ia = base.I64_div_u_s(dN, h9)
	li = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(dN-ia*h9)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 2))) = h(li)
	if u(a8) < u(cg) {
		fr = cg
		dN = ia
		goto a1
	}
a0:
	lj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 1))) = b(lj)
	m.G0 = cd + 16
	*I(p.Add(a, v(u(c))+288)) = c + 336
	Fn60822(m, d, 181966, c+288)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto e
aS:
	fm = ca + -1
	h1 = 10
	h2 = base.I64_div_u_s(aD, h1)
	k8 = base.I32_wrap_i64(aD-h2*h1) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(fm)), 0, 1))) = b(k8)
	cb = fm
	h3 = h2
	goto aT
aW:
	ll = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1020, 4)))
	lm = *I(p.Add(a, v(u(l0))+968))
	ln = *I(p.Add(a, v(u(c))+380))
	lo = Fn61128(m, g, fi, ll, lm, ln)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if lo == 0 {
		goto a2
	}
	if a5 == 0 {
		goto e
	}
	dO = *J(p.Add(a, v(u(l0))+888))
	fs = c + 336
	lq = m.G0
	ch = lq - 16
	m.G0 = ch
	if -1 < dO {
		aF = dO
		a9 = fs
		goto a3
	}
	lr = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(fs)), 0, 1))) = b(lr)
	aF = 0 - dO
	a9 = c + 337
a3:
	ft = Fn65655(m, ch+15, aF)
	a = m.M
	ci = a9 + ft
	if ft&1 != 0 {
		goto a4
	}
	cj = ci
	id = aF
a5:
	if u(cj) <= u(a9) {
		goto a6
	}
	fv = cj
	dP = id
a7:
	ck = fv + -2
	ie = 100
	ig = base.I64_div_u_s(dP, ie)
	lt = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(dP-ig*ie)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 2))) = h(lt)
	if u(a9) < u(ck) {
		fv = ck
		dP = ig
		goto a7
	}
a6:
	lu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))) = b(lu)
	m.G0 = ch + 16
	*I(p.Add(a, v(u(c))+272)) = c + 336
	Fn60822(m, d, 177640, c+272)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto e
aY:
	fq = ce + -1
	h6 = 10
	h7 = base.I64_div_u_s(aE, h6)
	lh = base.I32_wrap_i64(aE-h7*h6) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(fq)), 0, 1))) = b(lh)
	cf = fq
	h8 = h7
	goto aZ
a2:
	lw = i(*B(p.Add(a, v(u(l0))+948)))
	if lw != 0 {
		goto v
	}
	oL = *J(p.Add(a, v(u(l0))+888))
	*J(p.Add(a, v(u(l0))+904)) = oL
	lx = i(*B(p.Add(a, v(u(l0))+949)))
	if lx != 1 {
		goto v
	}
	oM = *J(p.Add(a, v(u(l))+80))
	*J(p.Add(a, v(u(l))+80)) = oM + 1
v:
	fw = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 284, 4))) = fw
	oN = *J(p.Add(a, v(u(c))+400))
	ih = oN + base.I64_extend_i32_u(fw)
	*J(p.Add(a, v(u(l0))+896)) = ih
	*J(p.Add(a, v(u(l0))+888)) = ih
	fx = 0
	ly = i(*B(p.Add(a, v(u(l0))+950)))
	if ly != 1 {
		q = fx
		goto c
	}
	lz = *I(p.Add(a, v(u(l0))+1020))
	fy = *I(p.Add(a, u(g)))
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(fy)), 288, 4)))
	if fz != 0 {
		goto a8
	}
	cm = 0
a9:
	*I(p.Add(a, v(u(g))+280)) = cm
	lL = *I(p.Add(a, v(u(d))+116))
	*I(p.Add(a, v(u(d))+116)) = cm + lL
	q = fx
	goto c
a4:
	fu = ci + -1
	ib = 10
	ic = base.I64_div_u_s(aF, ib)
	ls = base.I32_wrap_i64(aF-ic*ib) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(fu)), 0, 1))) = b(ls)
	cj = fu
	id = ic
	goto a5
a8:
	lA = *I(p.Add(a, base.MemoryEA(m, v(u(fy)), 424, 4)))
	ba = lA
	s = lz
	fA = fz
	fB = 0
ba:
	fC = ba + 2
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(fC)), 0, 2))))
	lB = i(*H(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 2))))
	switch lB + -4 {
	case 0:
		goto bb
	default:
	case 4:
		goto bc
	}
	fF = an
	cl = s
bd:
	if cl != 0 {
		goto be
	}
	fG = 9359917
bf:
	fH = fG
	fI = fF
bg:
	fJ = Fn66510(m, fB, fH, fI)
	a = m.M
	lK = i(*H(p.Add(a, u(fC))))
	fK = fA + -1
	if fK != 0 {
		ba = ba + 32
		s = s + lK
		fA = fK
		fB = fJ
		goto ba
	}
	cm = fJ
	goto a9
bc:
	if u(an) < 257 {
		goto bh
	}
	fD = 2
bi:
	if 256 < u(an) {
		goto bj
	}
	lI = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	fE = lI
bk:
	fH = s + fD
	fI = fE
	goto bg
bb:
	switch an + -9 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	case 3:
		goto bo
	default:
		ao = 0
	}
h:
	lH = *I(p.Add(a, base.MemoryEA(m, v(u(s+an+-8)), 0, 4)))
	fF = ao
	cl = lH
	goto bd
bo:
	lG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ao = lG
	goto h
bn:
	lE = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	lF = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))))
	ao = lE | lF<<16
	goto h
bm:
	lD = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	ao = lD
	goto h
bl:
	lC = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ao = lC
	goto h
bh:
	fD = 1
	goto bi
bj:
	lJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	fE = lJ
	goto bk
be:
	fG = cl
	goto bf
bp:
	if ab != 0 {
		o = V
		goto d
	}
	ox = *I(p.Add(a, v(u(l0))+920))
	ei = *J(p.Add(a, v(u(l0))+912))
	hU = c + 336
	oy = m.G0
	dF = oy - 16
	m.G0 = dF
	if -1 < ei {
		aW = ei
		bE = hU
		goto bq
	}
	oz = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(hU)), 0, 1))) = b(oz)
	aW = 0 - ei
	bE = c + 337
bq:
	hV = Fn65655(m, dF+15, aW)
	a = m.M
	dG = bE + hV
	if hV&1 != 0 {
		goto br
	}
	dH = dG
	jP = aW
bs:
	if u(dH) <= u(bE) {
		goto bt
	}
	hX = dH
	ej = jP
bu:
	dI = hX + -2
	jQ = 100
	jR = base.I64_div_u_s(ej, jQ)
	oB = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ej-jR*jQ)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 2))) = h(oB)
	if u(bE) < u(dI) {
		hX = dI
		ej = jR
		goto bu
	}
bt:
	oC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 1))) = b(oC)
	m.G0 = dF + 16
	*I(p.Add(a, u(c))) = ox + 1
	*I(p.Add(a, v(u(c))+4)) = c + 336
	Fn60822(m, d, 177665, c)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	o = V
	goto d
bv:
	n4 = i(*B(p.Add(a, v(u(l0))+950)))
	if n4 != 1 {
		goto bw
	}
	n5 = *I(p.Add(a, v(u(l0))+1020))
	hA = *I(p.Add(a, u(g)))
	hB = *I(p.Add(a, base.MemoryEA(m, v(u(hA)), 288, 4)))
	if hB != 0 {
		goto bx
	}
	hN = 0
by:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 280, 4))) = hN
bw:
	hO = *I(p.Add(a, v(u(d))+168))
	if hO&131584|ab == 0 {
		goto w
	}
	dz = 0
	if hO&32768 == dz {
		dA = dz
		goto x
	}
	oh = i(*B(p.Add(a, v(u(l0))+950)))
	if oh != 1 {
		dA = dz
		goto x
	}
	oi = *I(p.Add(a, u(g)))
	oj = *I(p.Add(a, base.MemoryEA(m, v(u(oi)), 500, 4)))
	dA = base.B2i32(oj != 0)
x:
	ok = *I(p.Add(a, v(u(l0))+1020))
	ol = *I(p.Add(a, v(u(l0))+968))
	om = *I(p.Add(a, v(u(l0))+940))
	on = Fn61052(m, g, ok, ol, om, dA)
	a = m.M
	if on == 0 {
		goto w
	}
	eg = *J(p.Add(a, v(u(l0))+912))
	hP = c + 336
	oo = m.G0
	dB = oo - 16
	m.G0 = dB
	if -1 < eg {
		aV = eg
		bD = hP
		goto bz
	}
	op = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(hP)), 0, 1))) = b(op)
	aV = 0 - eg
	bD = c + 337
bz:
	hQ = Fn65655(m, dB+15, aV)
	a = m.M
	dC = bD + hQ
	if hQ&1 != 0 {
		goto bA
	}
	dD = dC
	jK = aV
bB:
	if u(dD) <= u(bD) {
		goto bC
	}
	hS = dD
	eh = jK
bD:
	dE = hS + -2
	jL = 100
	jM = base.I64_div_u_s(eh, jL)
	or = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(eh-jM*jL)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 2))) = h(or)
	if u(bD) < u(dE) {
		hS = dE
		eh = jM
		goto bD
	}
bC:
	os = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 1))) = b(os)
	m.G0 = dB + 16
	*I(p.Add(a, v(u(c))+16)) = c + 336
	Fn60822(m, d, 177706, c+16)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	o = V
	goto d
y:
	q = 1
	goto c
bE:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1020, 4)))
	bv = *I(p.Add(a, v(u(l0))+968))
	bw = *I(p.Add(a, v(u(l0))+940))
	ac = *I(p.Add(a, u(g)))
	ha = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 276, 4)))
	if u(bw) < u(ha) {
		goto b
	}
	N = bv + bw
	nP = *I(p.Add(a, v(u(ac))+268))
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 316, 4)))
	hc = bv + hb
	hd = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 1))))
	he = *I(p.Add(a, v(u(ac))+288))
	if he != 0 {
		goto bF
	}
	hv = ac
	hw = dt
	hx = hc
	hy = hd
	dw = 1
bG:
	if hw != dt+nP {
		goto b
	}
	n1 = *I(p.Add(a, base.MemoryEA(m, v(u(hv)), 500, 4)))
	if hx+base.B2i32(n1 != 0) != N {
		goto b
	}
	if dw == 1 {
		dx = bw
		goto z
	}
	hz = 0
	if hy&(hz-dw) == hz {
		dx = bw
		goto z
	}
b:
	n2 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(n2+496)), 0, 4))) = 127
	dx = -1
z:
	if dx == -1 {
		goto bp
	}
	n3 = *I(p.Add(a, v(u(l0))+144))
	if 0 <= n3 {
		goto bv
	}
	goto y
U:
	fS = cp + -1
	il = 10
	im = base.I64_div_u_s(aG, il)
	lY = base.I32_wrap_i64(aG-im*il) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(fS)), 0, 1))) = b(lY)
	cq = fS
	in = im
	goto V
Z:
	fW = ct + -1
	iq = 10
	ir = base.I64_div_u_s(aH, iq)
	l5 = base.I32_wrap_i64(aH-ir*iq) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(fW)), 0, 1))) = b(l5)
	cu = fW
	is = ir
	goto aa
ae:
	f0 = cx + -1
	iv = 10
	iw = base.I64_div_u_s(aI, iv)
	ma = base.I32_wrap_i64(aI-iw*iv) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(f0)), 0, 1))) = b(ma)
	cy = f0
	ix = iw
	goto af
ai:
	if x == 0 {
		goto A
	}
	mn = i(*B(p.Add(a, v(u(l0))+948)))
	if mn != 0 {
		goto A
	}
	cE = 1
	*B(p.Add(a, v(u(d))+180)) = b(cE)
	*I(p.Add(a, v(u(d))+148)) = cE
	mo = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, v(u(d))+168)) = mo | 1048576
	q = cE
	goto c
ak:
	f5 = cB + -1
	iA = 10
	iB = base.I64_div_u_s(aJ, iA)
	mi = base.I32_wrap_i64(aJ-iB*iA) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(f5)), 0, 1))) = b(mi)
	cC = f5
	iC = iB
	goto al
A:
	bf = Fn61044(m, c+360, -1, e)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if bf&40 != 0 {
		goto B
	}
	if bf&1 == 0 {
		goto C
	}
	f7 = *I(p.Add(a, v(u(c))+380))
	mq = *I(p.Add(a, v(u(l))+276))
	if u(f7) < u(mq) {
		goto B
	}
	mr = *I(p.Add(a, v(u(l))+280))
	if u(f7) <= u(mr) {
		goto C
	}
B:
	if x == 0 {
		goto bH
	}
	ms = *I(p.Add(a, v(u(d))+168))
	if ms&268435456 == 0 {
		goto bI
	}
bH:
	mt = i(*B(p.Add(a, v(u(c))+360)))
	mu = i(*B(p.Add(a, v(u(c))+361)))
	mv = i(*B(p.Add(a, v(u(c))+362)))
	f8 = c + 336
	mw = m.G0
	cF = mw - 16
	m.G0 = cF
	if -1 < e {
		aK = e
		bg = f8
		goto bJ
	}
	mx = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(f8)), 0, 1))) = b(mx)
	aK = 0 - e
	bg = c + 337
bJ:
	f9 = Fn65655(m, cF+15, aK)
	a = m.M
	cG = bg + f9
	if f9&1 != 0 {
		goto bK
	}
	cH = cG
	iH = aK
bL:
	if u(cH) <= u(bg) {
		goto bM
	}
	gb = cH
	dX = iH
bN:
	cI = gb + -2
	iI = 100
	iJ = base.I64_div_u_s(dX, iI)
	mz = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(dX-iJ*iI)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 2))) = h(mz)
	if u(bg) < u(cI) {
		gb = cI
		dX = iJ
		goto bN
	}
bM:
	mA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 1))) = b(mA)
	m.G0 = cF + 16
	*I(p.Add(a, v(u(c))+200)) = mv
	*I(p.Add(a, v(u(c))+196)) = mu
	*I(p.Add(a, v(u(c))+192)) = mt
	*I(p.Add(a, v(u(c))+204)) = c + 336
	Fn60822(m, d, 473397, c+192)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
bI:
	if D != 0 {
		o = y
		goto d
	}
	*I(p.Add(a, v(u(c))+424)) = 0
	aq = 4
bO:
	mC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+360+aq)), 0, 1))))
	if u((mC+-1)&255) < 13 {
		gc = aq
		goto bP
	}
	if u(aq) < 16 {
		aq = aq + 4
		goto bO
	}
	gc = 20
bP:
	iK = e + base.I64_extend_i32_u(gc)
	*J(p.Add(a, v(u(l0))+912)) = iK
	bu = 0
	ab = 1
	bF = iK
	at = ap
	V = y
m:
	if at != 0 {
		D = bu
		x = ab
		e = bF
		ap = at
		y = V
		goto P
	}
	goto bE
C:
	aa = *I(p.Add(a, v(u(c))+388))
	dY = *J(p.Add(a, v(u(c))+400))
	cJ = aa + base.I32_wrap_i64(dY-e)
	gd = *I(p.Add(a, v(u(l))+284))
	ge = bf & 4
	if ge == 0 {
		goto bQ
	}
	if u(gd) <= u(cJ) {
		goto bR
	}
	if x != 0 {
		goto f
	}
	gf = c + 336
	mD = m.G0
	cK = mD - 16
	m.G0 = cK
	if -1 < e {
		aL = e
		bh = gf
		goto bS
	}
	mE = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(gf)), 0, 1))) = b(mE)
	aL = 0 - e
	bh = c + 337
bS:
	gg = Fn65655(m, cK+15, aL)
	a = m.M
	cL = bh + gg
	if gg&1 != 0 {
		goto bT
	}
	cM = cL
	iN = aL
bU:
	if u(cM) <= u(bh) {
		goto bV
	}
	gi = cM
	dZ = iN
bW:
	cN = gi + -2
	iO = 100
	iP = base.I64_div_u_s(dZ, iO)
	mG = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(dZ-iP*iO)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 2))) = h(mG)
	if u(bh) < u(cN) {
		gi = cN
		dZ = iP
		goto bW
	}
bV:
	mH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 1))) = b(mH)
	m.G0 = cK + 16
	*I(p.Add(a, v(u(c))+32)) = aa
	*I(p.Add(a, v(u(c))+36)) = c + 336
	Fn60822(m, d, 176849, c+32)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
f:
	if D != 0 {
		o = y
		goto d
	}
	jH = e + 4
	*J(p.Add(a, v(u(l0))+912)) = jH
	g9 = 0
	*I(p.Add(a, v(u(c))+424)) = g9
	bu = g9
	ab = 1
	bF = jH
	at = ap
	V = y
	goto m
bK:
	ga = cG + -1
	iF = 10
	iG = base.I64_div_u_s(aK, iF)
	my = base.I32_wrap_i64(aK-iG*iF) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ga)), 0, 1))) = b(my)
	cH = ga
	iH = iG
	goto bL
n:
	gs = i(*B(p.Add(a, v(u(l0))+948)))
	if bf&20 == 0 {
		goto bX
	}
	if gs&1 != 0 {
		goto o
	}
	if ge == 0 {
		goto o
	}
	mY = i(*B(p.Add(a, v(u(l0))+949)))
	if mY&1 == 0 {
		goto o
	}
	oU = *J(p.Add(a, v(u(l))+80))
	i2 = 1
	*J(p.Add(a, v(u(l))+80)) = oU + i2
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	oV = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 8)))
	*J(p.Add(a, v(u(bk))+16)) = oV + base.I64_extend_i32_u(aa)
	oW = *J(p.Add(a, v(u(bk))+8))
	*J(p.Add(a, v(u(bk))+8)) = oW + i2
o:
	if D != 0 {
		o = y
		goto d
	}
	if x == 0 {
		goto bY
	}
	i3 = e + 4
	*J(p.Add(a, v(u(l0))+912)) = i3
	i4 = i3
bZ:
	gt = 0
	*I(p.Add(a, v(u(c))+424)) = gt
	bu = gt
	ab = x
	bF = i4
	at = ap
	V = y
	goto m
bQ:
	if u(cJ) < u(gd) {
		goto b0
	}
	mR = *I(p.Add(a, v(u(l))+280))
	if u(aa) <= u(mR+48) {
		goto n
	}
b0:
	if x != 0 {
		goto f
	}
	gn = c + 336
	mS = m.G0
	cS = mS - 16
	m.G0 = cS
	if -1 < e {
		aN = e
		bj = gn
		goto b1
	}
	mT = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(gn)), 0, 1))) = b(mT)
	aN = 0 - e
	bj = c + 337
b1:
	gp = Fn65655(m, cS+15, aN)
	a = m.M
	cT = bj + gp
	if gp&1 != 0 {
		goto b2
	}
	cU = cT
	iZ = aN
b3:
	if u(cU) <= u(bj) {
		goto b4
	}
	gr = cU
	d1 = iZ
b5:
	cV = gr + -2
	i0 = 100
	i1 = base.I64_div_u_s(d1, i0)
	mV = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(d1-i1*i0)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 2))) = h(mV)
	if u(bj) < u(cV) {
		gr = cV
		d1 = i1
		goto b5
	}
b4:
	mW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 1))) = b(mW)
	m.G0 = cS + 16
	*I(p.Add(a, v(u(c))+176)) = cJ
	*I(p.Add(a, v(u(c))+180)) = c + 336
	Fn60822(m, d, 473441, c+176)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	goto f
bR:
	iQ = *J(p.Add(a, v(u(c))+408))
	if iQ == -1 {
		goto b6
	}
	mJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	oS = *J(p.Add(a, base.MemoryEA(m, v(u(mJ)), 40, 8)))
	if v(oS) <= v(iQ) {
		goto b7
	}
b6:
	iR = *J(p.Add(a, v(u(c))+416))
	if iR == -1 {
		goto n
	}
	mK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	oT = *J(p.Add(a, base.MemoryEA(m, v(u(mK)), 40, 8)))
	if v(iR) < v(oT) {
		goto n
	}
b7:
	if x != 0 {
		goto f
	}
	gj = c + 336
	mL = m.G0
	cO = mL - 16
	m.G0 = cO
	if -1 < e {
		aM = e
		bi = gj
		goto b8
	}
	mM = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(gj)), 0, 1))) = b(mM)
	aM = 0 - e
	bi = c + 337
b8:
	gk = Fn65655(m, cO+15, aM)
	a = m.M
	cP = bi + gk
	if gk&1 != 0 {
		goto b9
	}
	cQ = cP
	iU = aM
ca:
	if u(cQ) <= u(bi) {
		goto cb
	}
	gm = cQ
	d0 = iU
cc:
	cR = gm + -2
	iV = 100
	iW = base.I64_div_u_s(d0, iV)
	mO = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(d0-iW*iV)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 2))) = h(mO)
	if u(bi) < u(cR) {
		gm = cR
		d0 = iW
		goto cc
	}
cb:
	mP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 1))) = b(mP)
	m.G0 = cO + 16
	*I(p.Add(a, v(u(c))+160)) = c + 336
	Fn60822(m, d, 177519, c+160)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto f
bT:
	gh = cL + -1
	iL = 10
	iM = base.I64_div_u_s(aL, iL)
	mF = base.I32_wrap_i64(aL-iM*iL) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(gh)), 0, 1))) = b(mF)
	cM = gh
	iN = iM
	goto bU
b9:
	gl = cP + -1
	iS = 10
	iT = base.I64_div_u_s(aM, iS)
	mN = base.I32_wrap_i64(aM-iT*iS) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(gl)), 0, 1))) = b(mN)
	cQ = gl
	iU = iT
	goto ca
b2:
	gq = cT + -1
	iX = 10
	iY = base.I64_div_u_s(aN, iX)
	mU = base.I32_wrap_i64(aN-iY*iX) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(gq)), 0, 1))) = b(mU)
	cU = gq
	iZ = iY
	goto b3
bX:
	if gs&1 != 0 {
		goto cd
	}
	mZ = i(*B(p.Add(a, v(u(l0))+949)))
	if mZ != 1 {
		goto ce
	}
	oX = *J(p.Add(a, v(u(l))+80))
	*J(p.Add(a, v(u(l))+80)) = oX + 1
ce:
	if D == 0 {
		goto cf
	}
cg:
	c1 = D + 1
	ar = ap
	T = y
D:
	as = *I(p.Add(a, v(u(c))+384))
	if u(as+-1) < u(ar) {
		goto ch
	}
	d4 = *J(p.Add(a, v(u(l0))+912))
	gC = c + 336
	nb = m.G0
	c2 = nb - 16
	m.G0 = c2
	if -1 < d4 {
		aP = d4
		bn = gC
		goto ci
	}
	nc = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(gC)), 0, 1))) = b(nc)
	aP = 0 - d4
	bn = c + 337
ci:
	gD = Fn65655(m, c2+15, aP)
	a = m.M
	c3 = bn + gD
	if gD&1 != 0 {
		goto cj
	}
	c4 = c3
	jd = aP
ck:
	if u(c4) <= u(bn) {
		goto cl
	}
	gF = c4
	d5 = jd
cm:
	c5 = gF + -2
	je = 100
	jf = base.I64_div_u_s(d5, je)
	ne = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(d5-jf*je)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 2))) = h(ne)
	if u(bn) < u(c5) {
		gF = c5
		d5 = jf
		goto cm
	}
cl:
	nf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 1))) = b(nf)
	m.G0 = c2 + 16
	*I(p.Add(a, v(u(c))+112)) = c + 336
	Fn60822(m, d, 473495, c+112)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	o = T
	goto d
bY:
	i4 = dY + base.I64_extend_i32_u(aa)
	goto bZ
E:
	*J(p.Add(a, v(u(l0))+888)) = i5 + dY
	m1 = *I(p.Add(a, v(u(l))+312))
	if m1 == 0 {
		goto cn
	}
	gw = Fn61095(m, g, bl, fM)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	if gw != 0 {
		c1 = 1
		ar = bl
		T = gw
		goto D
	}
	oY = *J(p.Add(a, v(u(d))+24))
	oZ = j(*U(p.Add(a, v(u(c))+380)))
	d2 = *J(p.Add(a, v(u(l0))+912))
	gx = c + 336
	m3 = m.G0
	cX = m3 - 16
	m.G0 = cX
	if -1 < d2 {
		aO = d2
		bm = gx
		goto co
	}
	m4 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(gx)), 0, 1))) = b(m4)
	aO = 0 - d2
	bm = c + 337
co:
	gy = Fn65655(m, cX+15, aO)
	a = m.M
	cY = bm + gy
	if gy&1 != 0 {
		goto cp
	}
	cZ = cY
	i8 = aO
cq:
	if u(cZ) <= u(bm) {
		goto cr
	}
	gA = cZ
	d3 = i8
cs:
	c0 = gA + -2
	i9 = 100
	ja = base.I64_div_u_s(d3, i9)
	m6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(d3-ja*i9)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 2))) = h(m6)
	if u(bm) < u(c0) {
		gA = c0
		d3 = ja
		goto cs
	}
cr:
	m7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 1))) = b(m7)
	m.G0 = cX + 16
	gB = *I(p.Add(a, v(u(c))+380))
	if v(oY) < v(oZ) {
		goto ct
	}
	*I(p.Add(a, v(u(c))+148)) = gB
	*I(p.Add(a, v(u(c))+144)) = c + 336
	Fn60820(m, d, 1413600, c+144)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	goto y
F:
	bl = gv
	i5 = base.I64_extend_i32_u(aa)
	goto E
cf:
	gu = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(l0))+940)) = gu
	*J(p.Add(a, v(u(l0))+912)) = e
	*J(p.Add(a, v(u(l0))+904)) = e
	gv = gu
	goto F
cd:
	if D != 0 {
		goto cg
	}
	cW = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(l0))+940)) = cW
	*J(p.Add(a, v(u(l0))+912)) = e
	m0 = i(*B(p.Add(a, v(u(d))+169)))
	if m0&2 == 0 {
		gv = cW
		goto F
	}
	bl = cW
	i5 = 1
	goto E
cn:
	na = *I(p.Add(a, base.MemoryEA(m, v(u(fM)), 0, 4)))
	c1 = 1
	ar = bl
	T = na
	goto D
cp:
	gz = cY + -1
	i6 = 10
	i7 = base.I64_div_u_s(aO, i6)
	m5 = base.I32_wrap_i64(aO-i7*i6) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(gz)), 0, 1))) = b(m5)
	cZ = gz
	i8 = i7
	goto cq
ct:
	*I(p.Add(a, v(u(c))+132)) = gB
	*I(p.Add(a, v(u(c))+128)) = c + 336
	Fn60822(m, d, 473273, c+128)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	o = 0
	goto d
ch:
	d6 = *J(p.Add(a, v(u(c))+400))
	o0 = *J(p.Add(a, v(u(l0))+8))
	if v(d6+base.I64_extend_i32_u(as)) <= v(o0) {
		goto cu
	}
	d7 = *J(p.Add(a, v(u(l0))+912))
	gG = c + 336
	nh = m.G0
	c6 = nh - 16
	m.G0 = c6
	if -1 < d7 {
		aQ = d7
		bo = gG
		goto cv
	}
	ni = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(gG)), 0, 1))) = b(ni)
	aQ = 0 - d7
	bo = c + 337
cv:
	gH = Fn65655(m, c6+15, aQ)
	a = m.M
	c7 = bo + gH
	if gH&1 != 0 {
		goto cw
	}
	c8 = c7
	ji = aQ
cx:
	if u(c8) <= u(bo) {
		goto cy
	}
	gJ = c8
	d8 = ji
cz:
	c9 = gJ + -2
	jj = 100
	jk = base.I64_div_u_s(d8, jj)
	nk = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(d8-jk*jj)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 2))) = h(nk)
	if u(bo) < u(c9) {
		gJ = c9
		d8 = jk
		goto cz
	}
cy:
	nl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 1))) = b(nl)
	m.G0 = c6 + 16
	*I(p.Add(a, v(u(c))+48)) = c + 336
	Fn60822(m, d, 177561, c+48)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	o = T
	goto d
cj:
	gE = c3 + -1
	jb = 10
	jc = base.I64_div_u_s(aP, jb)
	nd = base.I32_wrap_i64(aP-jc*jb) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(gE)), 0, 1))) = b(nd)
	c4 = gE
	jd = jc
	goto ck
cu:
	gK = base.I32_wrap_i64(d6 - e)
	gL = 20 - gK
	if u(gL) < u(as) {
		goto cA
	}
	L = as
cB:
	if L == 0 {
		gO = as
		jm = d6
		gP = ar
		bp = T
		goto G
	}
	if L == 0 {
		goto cC
	}
	base.MemoryCopy(m, T, c+360+gK, L)
cC:
	o1 = *J(p.Add(a, v(u(c))+400))
	jl = o1 + base.I64_extend_i32_u(L)
	*J(p.Add(a, v(u(c))+400)) = jl
	nn = *I(p.Add(a, v(u(c))+384))
	da = nn - L
	*I(p.Add(a, v(u(c))+384)) = da
	gM = T + L
	gN = ar - L
	if da != 0 {
		gO = da
		jm = jl
		gP = gN
		bp = gM
		goto G
	}
	db = 0
	gQ = gN
	gR = gM
cD:
	dc = gR + db
	gS = gQ - db
	af = *J(p.Add(a, v(u(c))+408))
	if af != -1 {
		goto H
	}
	if gS == 0 {
		goto H
	}
	d9 = *J(p.Add(a, v(u(l0))+912))
	gT = c + 336
	nr = m.G0
	dd = nr - 16
	m.G0 = dd
	if -1 < d9 {
		aR = d9
		bq = gT
		goto cE
	}
	ns = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(gT)), 0, 1))) = b(ns)
	aR = 0 - d9
	bq = c + 337
cE:
	gU = Fn65655(m, dd+15, aR)
	a = m.M
	de = bq + gU
	if gU&1 != 0 {
		goto cF
	}
	df = de
	jp = aR
cG:
	if u(df) <= u(bq) {
		goto cH
	}
	gW = df
	ea = jp
cI:
	dg = gW + -2
	jq = 100
	jr = base.I64_div_u_s(ea, jq)
	nu = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ea-jr*jq)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 2))) = h(nu)
	if u(bq) < u(dg) {
		gW = dg
		ea = jr
		goto cI
	}
cH:
	nv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 1))) = b(nv)
	m.G0 = dd + 16
	*I(p.Add(a, v(u(c))+64)) = c + 336
	Fn60822(m, d, 177365, c+64)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	o = dc
	goto d
cw:
	gI = c7 + -1
	jg = 10
	jh = base.I64_div_u_s(aQ, jg)
	nj = base.I32_wrap_i64(aQ-jh*jg) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(gI)), 0, 1))) = b(nj)
	c8 = gI
	ji = jh
	goto cx
cJ:
	ee = *J(p.Add(a, v(u(c))+400))
	g5 = c + 336
	nI = m.G0
	dp = nI - 16
	m.G0 = dp
	if -1 < ee {
		aU = ee
		bt = g5
		goto cK
	}
	nJ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(g5)), 0, 1))) = b(nJ)
	aU = 0 - ee
	bt = c + 337
cK:
	g6 = Fn65655(m, dp+15, aU)
	a = m.M
	dq = bt + g6
	if g6&1 != 0 {
		goto cL
	}
	dr = dq
	jE = aU
cM:
	if u(dr) <= u(bt) {
		goto cN
	}
	g8 = dr
	ef = jE
cO:
	ds = g8 + -2
	jF = 100
	jG = base.I64_div_u_s(ef, jF)
	nL = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ef-jG*jF)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 2))) = h(nL)
	if u(bt) < u(ds) {
		g8 = ds
		ef = jG
		goto cO
	}
cN:
	nM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 1))) = b(nM)
	m.G0 = dp + 16
	nN = *I(p.Add(a, base.MemoryEA(m, v(u(lR+496)), 0, 4)))
	*I(p.Add(a, v(u(c))+100)) = nN
	*I(p.Add(a, v(u(c))+96)) = c + 336
	Fn60822(m, d, 473770, c+96)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	o = bp
	goto d
G:
	no = Fn61009(m, l0, bp, jm, gO, f2)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if no != 0 {
		goto cJ
	}
	nq = *I(p.Add(a, v(u(c))+384))
	db = nq
	gQ = gP
	gR = bp
	goto cD
cA:
	L = gL
	goto cB
H:
	o2 = *J(p.Add(a, v(u(l0))+8))
	if v(af+20) <= v(o2) {
		bu = c1
		ab = x
		bF = af
		at = gS
		V = dc
		goto m
	}
	gX = c + 304
	nx = m.G0
	dh = nx - 16
	m.G0 = dh
	if -1 < af {
		aS = af
		br = gX
		goto cP
	}
	ny = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(gX)), 0, 1))) = b(ny)
	aS = 0 - af
	br = c + 305
cP:
	gY = Fn65655(m, dh+15, aS)
	a = m.M
	di = br + gY
	if gY&1 != 0 {
		goto cQ
	}
	dj = di
	ju = aS
cR:
	if u(dj) <= u(br) {
		goto cS
	}
	g0 = dj
	eb = ju
cT:
	dk = g0 + -2
	jv = 100
	jw = base.I64_div_u_s(eb, jv)
	nA = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(eb-jw*jv)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 2))) = h(nA)
	if u(br) < u(dk) {
		g0 = dk
		eb = jw
		goto cT
	}
cS:
	nB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 1))) = b(nB)
	m.G0 = dh + 16
	ec = *J(p.Add(a, v(u(l0))+912))
	g1 = c + 336
	nC = m.G0
	dl = nC - 16
	m.G0 = dl
	if -1 < ec {
		aT = ec
		bs = g1
		goto cU
	}
	nD = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(g1)), 0, 1))) = b(nD)
	aT = 0 - ec
	bs = c + 337
cU:
	g2 = Fn65655(m, dl+15, aT)
	a = m.M
	dm = bs + g2
	if g2&1 != 0 {
		goto cV
	}
	dn = dm
	jz = aT
cW:
	if u(dn) <= u(bs) {
		goto cX
	}
	g4 = dn
	ed = jz
cY:
	do = g4 + -2
	jA = 100
	jB = base.I64_div_u_s(ed, jA)
	nF = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ed-jB*jA)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 2))) = h(nF)
	if u(bs) < u(do) {
		g4 = do
		ed = jB
		goto cY
	}
cX:
	nG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 1))) = b(nG)
	m.G0 = dl + 16
	*I(p.Add(a, v(u(c))+84)) = c + 336
	*I(p.Add(a, v(u(c))+80)) = c + 304
	Fn60822(m, d, 177930, c+80)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	o = dc
	goto d
cF:
	gV = de + -1
	jn = 10
	jo = base.I64_div_u_s(aR, jn)
	nt = base.I32_wrap_i64(aR-jo*jn) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(gV)), 0, 1))) = b(nt)
	df = gV
	jp = jo
	goto cG
cQ:
	gZ = di + -1
	js = 10
	jt = base.I64_div_u_s(aS, js)
	nz = base.I32_wrap_i64(aS-jt*js) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(gZ)), 0, 1))) = b(nz)
	dj = gZ
	ju = jt
	goto cR
cV:
	g3 = dm + -1
	jx = 10
	jy = base.I64_div_u_s(aT, jx)
	nE = base.I32_wrap_i64(aT-jy*jx) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(g3)), 0, 1))) = b(nE)
	dn = g3
	jz = jy
	goto cW
cL:
	g7 = dq + -1
	jC = 10
	jD = base.I64_div_u_s(aU, jC)
	nK = base.I32_wrap_i64(aU-jD*jC) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(g7)), 0, 1))) = b(nK)
	dr = g7
	jE = jD
	goto cM
bF:
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 424, 4)))
	ad = bv
	r = dt
	z = ha - hb
	f = hc
	au = hd
	av = 1
	bx = hf
cZ:
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(bx+2)), 0, 2))))
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 2))))
	switch W + -8 {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	if W != 0 {
		goto c2
	}
c1:
	if u(N-f) < u(z) {
		goto b
	}
	if n == 0 {
		goto c3
	}
	base.MemoryCopy(m, r, f, n)
c3:
	bA = ad
	bB = z - n
	ay = f + n
	az = au
	aA = av
p:
	ht = r + n
	hu = bx + 32
	if u(hu) < u(hf+he<<5) {
		ad = bA
		r = ht
		z = bB
		f = ay
		au = az
		av = aA
		bx = hu
		goto cZ
	}
	n0 = *I(p.Add(a, u(g)))
	hv = n0
	hw = ht
	hx = ay
	hy = az
	dw = aA
	goto bG
c2:
	if av&au == 0 {
		goto c4
	}
	if 1 < u((W+-3)&65535) {
		goto c5
	}
	if n == 0 {
		Y = z
		Z = f
		goto g
	}
	base.MemoryFill(m, r, i(0), n)
	Y = z
	Z = f
g:
	hr = av << 1
	if u(hr) < 256 {
		bA = ad
		bB = Y
		ay = Z
		az = au
		aA = hr
		goto p
	}
	hs = 1
	nZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 1, 1))))
	bA = ad + hs
	bB = Y
	ay = Z
	az = nZ
	aA = hs
	goto p
c0:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	du = n + -1
	if 255 < u(du) {
		goto c6
	}
	if u(du) < u(aw) {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(aw)
	bz = aw
	dv = f + 1
c7:
	hh = dv + bz
	if u(N) < u(hh) {
		goto b
	}
	if bz == 0 {
		goto c8
	}
	if u(du) < 256 {
		goto c9
	}
	hi = 2
da:
	base.MemoryCopy(m, r+hi, dv, bz)
c8:
	bA = ad
	bB = z + -1
	ay = hh
	az = au
	aA = av
	goto p
c6:
	if aw == 255 {
		goto db
	}
	by = aw
	hg = f + 1
dc:
	if u(n+-2) < u(by) {
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(by)
	bz = by
	dv = hg
	goto c7
db:
	nQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	nR = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	by = nQ<<8 | nR
	hg = f + 3
	goto dc
c9:
	hi = 1
	goto da
c4:
	if W != 4 {
		goto dd
	}
	ae = n + -8
	switch n + -9 {
	case 0:
		goto de
	case 1:
		goto df
	case 2:
		goto dg
	case 3:
		goto dh
	default:
		X = 0
	}
i:
	hn = N - f
	if u(hn) < u(ae) {
		goto b
	}
	ho = hn - ae
	if u(ho) < u(X) {
		goto b
	}
	if u(ho-X) < u(z) {
		goto b
	}
	if ae == 0 {
		goto di
	}
	base.MemoryCopy(m, r, f, ae)
di:
	hp = f + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(r+ae)), 0, 4))) = hp
	Y = z
	Z = hp + X
	goto g
c5:
	if 2 < u(W) {
		Y = z
		Z = f
		goto g
	}
	if u(n) < 256 {
		goto I
	}
	hj = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if -1 < hj {
		goto I
	}
	if u(N) <= u(f+1) {
		goto b
	}
	nS = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	ax = f + 2
	t = nS<<7 | hj&127
dj:
	if u(n) <= u(t) {
		goto b
	}
	hk = z + -1
	if u(N-ax) < u(t+hk) {
		goto b
	}
	if W != 1 {
		goto dk
	}
	if t == 0 {
		goto dl
	}
	base.MemoryCopy(m, r, ax, t)
dl:
	hl = n - t
	if hl == 0 {
		goto q
	}
	base.MemoryFill(m, r+t, i(32), hl)
q:
	Y = hk
	Z = ax + t
	goto g
I:
	if f == N {
		goto b
	}
	nT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ax = f + 1
	t = nT
	goto dj
dk:
	hm = n - t
	if hm == 0 {
		goto dm
	}
	base.MemoryFill(m, r, i(32), hm)
dm:
	if t == 0 {
		goto q
	}
	base.MemoryCopy(m, r+n-t, ax, t)
	goto q
dd:
	hq = z - base.B2i32(u(W) < 3)
	if u(N-f) < u(hq+n) {
		goto b
	}
	if n == 0 {
		goto dn
	}
	base.MemoryCopy(m, r, f, n)
dn:
	Y = hq
	Z = f + n
	goto g
dh:
	nY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = nY
	goto i
dg:
	nW = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	nX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	X = nW | nX<<16
	goto i
df:
	nV = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	X = nV
	goto i
de:
	nU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	X = nU
	goto i
bx:
	n6 = *I(p.Add(a, base.MemoryEA(m, v(u(hA)), 424, 4)))
	bC = n6
	w = n5
	hC = hB
	hD = 0
do:
	hE = bC + 2
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(hE)), 0, 2))))
	n7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 2))))
	switch n7 + -4 {
	case 0:
		goto dp
	default:
	case 4:
		goto dq
	}
	hH = aB
	dy = w
dr:
	if dy != 0 {
		goto ds
	}
	hI = 9359917
dt:
	hJ = hI
	hK = hH
du:
	hL = Fn66510(m, hD, hJ, hK)
	a = m.M
	og = i(*H(p.Add(a, u(hE))))
	hM = hC + -1
	if hM != 0 {
		bC = bC + 32
		w = w + og
		hC = hM
		hD = hL
		goto do
	}
	hN = hL
	goto by
dq:
	if u(aB) < 257 {
		goto dv
	}
	hF = 2
dw:
	if 256 < u(aB) {
		goto dx
	}
	oe = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	hG = oe
dy:
	hJ = w + hF
	hK = hG
	goto du
dp:
	switch aB + -9 {
	case 0:
		goto dz
	case 1:
		goto dA
	case 2:
		goto dB
	case 3:
		goto dC
	default:
		aC = 0
	}
j:
	od = *I(p.Add(a, base.MemoryEA(m, v(u(w+aB+-8)), 0, 4)))
	hH = aC
	dy = od
	goto dr
dC:
	oc = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aC = oc
	goto j
dB:
	oa = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	ob = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))))
	aC = oa | ob<<16
	goto j
dA:
	n9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	aC = n9
	goto j
dz:
	n8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	aC = n8
	goto j
dv:
	hF = 1
	goto dw
dx:
	of = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	hG = of
	goto dy
ds:
	hI = dy
	goto dt
w:
	hT = 0
	ou = i(*B(p.Add(a, v(u(l0))+950)))
	if ou != 1 {
		q = hT
		goto c
	}
	ov = *I(p.Add(a, v(u(d))+116))
	ow = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 280, 4)))
	*I(p.Add(a, v(u(d))+116)) = ov + ow
	q = hT
	goto c
bA:
	hR = dC + -1
	jI = 10
	jJ = base.I64_div_u_s(aV, jI)
	oq = base.I32_wrap_i64(aV-jJ*jI) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(hR)), 0, 1))) = b(oq)
	dD = hR
	jK = jJ
	goto bB
br:
	hW = dG + -1
	jN = 10
	jO = base.I64_div_u_s(aW, jN)
	oA = base.I32_wrap_i64(aW-jO*jN) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(hW)), 0, 1))) = b(oA)
	dH = hW
	jP = jO
	goto bs
}
func Fn64581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var do u
	a := m.M
	var dp, c, dq, dr, ds, dt, du, dv, dw, bE, a8, dx, bF, x, a9, ba i
	var bb, bc, ak, al, bG, bd, X, be, am, bf, Y, H, C, K, an, L i
	var ao, N, bH, aF, bg, aG, bh, Z, bI, O, y, ap, bi, aa, aq, bJ i
	var aH, bK, aI, bL, bM, bN, D, z, aJ, bO, o, ab, ac, dy, dz, dA i
	var aK, dB, bP, dC, bQ, dD, dE, ad, s, ar, dF, dG, aL, dH, bR, bS i
	var E, as, dI, bj, dJ, dK, aM, dL, bT, dM, bU, dN, aN, dO, bV, dP i
	var bW, dQ, dR, dS, bX, P, dT, dU, dV, bY, dW, bZ, b0, bk, ae, bl i
	var at, b1, b2, b3, b4, aO, aP, b5, b6, dX, b7, b8, b9, dY, dZ, d0 i
	var d1, d2, ca, d3, au, cb, cc, cd, bm, af, bn, av, ce, cf, cg, ch i
	var aQ, aR, ci, cj, d4, ck, cl, bo, ag, bp, aw, cm, cn, co, cp, aS i
	var aT, cq, cr, d5, d6, d7, d8, d9, ea, eb, ec, cs, ed, ee, ef, eg i
	var eh, ei, aU, ah, ej, ek, el, em, en, eo, ct, cu, cv, cw, cx, cy i
	var ax, cz, cA, cB, Q, ep, cC, n, eq, cD, er, es, et, eu, cE, ev i
	var ew, ex, ey, cF, cG, cH, cI, bq, g, A, ez, eA, eB, aV, eC, cJ i
	var eD, cK, eE, eF, t, d, eG, eH, G, eI, cL, cM, R, ay, eJ, br i
	var eK, eL, aW, eM, cN, eN, cO, eO, aX, eP, cP, eQ, cQ, eR, eS, eT i
	var cR, az, l, eU, cS, eV, eW, aY, cT, eX, eY, eZ, cU, cV, cW, e0 i
	var e1, e2, e3, e4, e5, e6, e7, w, cX, e8, e9, T, cY, fa, V, aZ i
	var cZ, c0, bs, fb, c1, a0, c2, fc, bt, fd, fe, ff, fg, fh, h, c3 i
	var bu, bv, fi, bw, c4, c5, fj, c6, q, fk, c7, c8, fl, fm, fn, a1 i
	var fo, fp, bx, c9, da, db, a2, fq, fr, dc, r, fs, ft, a3, aA, aB i
	var e, fu, fv, ai, dd, de, fw, aj, df, a4, fx, by, aC, fy, bz, fz i
	var a5, fA, dg, aD, fB, a6, fC, bA, fD, fE, fF, bB, dh, a7, di, W i
	var dj, aE, fG, dk, bC, dl, bD, fH, fI, fJ, fK i
	var fL, fM, fN, fO j
	var dm, dn f
	_, _, _, _, _, _, _, _, _, _, _, _, _ = dq, dr, dB, dF, dL, dO, et, eC, eG, eM, eP, fu, fI
	dp = m.G0
	c = dp - 304
	m.G0 = c
	dq = Fn9563(m, 23987756, 0)
	a = m.M
	dr = 0
	ds = *I(p.Add(a, base.MemoryEA(m, 0, 15056624, 4)))
	*I(p.Add(a, k[67])) = 27838
	if l1 != 0 {
		goto S
	}
	dt = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 23987748, 4))) = dt
	Fn64582(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
S:
	dv = 0
	dw = *I(p.Add(a, base.MemoryEA(m, 0, 23987800, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 12, 4)))
	if bE == dv {
		goto T
	}
	a8 = bE
U:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dx)), 20, 4))) = 0
	bF = *I(p.Add(a, u(a8)))
	if bF != 0 {
		a8 = bF
		goto U
	}
T:
	x = 0
	ba = x
	bc = x
	al = x
	bd = x
	be = x
	bf = x
	H = x
	K = l0
	L = x
	N = x
	a9 = ba
	bb = bc
	ak = al
	bG = bd
	X = be
	am = bf
	Y = H
	C = K
	an = L
	ao = N
j:
	bH = Y & 255
	aF = 0
	bg = 1
p:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+aF)), 0, 1))))
	bh = bg + -1
	Z = aF + 1
	bI = base.I32_extend8_s(aG)
	if base.B2i32(bI == 32)|base.B2i32(u(bI+-9) < 5) != 0 {
		aF = Z
		bg = bh
		goto p
	}
	if base.B2i32(bH != 0)&base.B2i32(aG == bH) != 0 {
		aF = Z
		bg = bh
		goto p
	}
	O = C + Z
	y = O + -1
	if aG != 0 {
		goto V
	}
	D = Y
	z = y
f:
	aJ = z - C - Z
	bO = 1
	o = aJ + bO
	if o < bO {
		goto W
	}
	if ao == 0 {
		goto q
	}
	if D&255 != 0 {
		goto q
	}
	w = -1
b:
	if l1 != 0 {
		a7 = w
		goto r
	}
	a2 = w
s:
	fq = 0
	fr = *I(p.Add(a, k[68]))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(fr)), 12, 4)))
	if dc == fq {
		goto X
	}
	r = dc
Y:
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 16, 4)))
	if 0 < ft {
		goto Z
	}
	a3 = *I(p.Add(a, v(u(r))+4))
	aA = *I(p.Add(a, u(r)))
	aB = *I(p.Add(a, k[68]))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	fu = base.B2i32(1 < u(base.I32_popcnt(e)))
	if 1 < u(base.I32_popcnt(e)) {
		goto aa
	}
	ai = (e + -1) & a3
t:
	dd = *I(p.Add(a, u(aB)))
	de = dd + ai<<2
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 4)))
	aj = fw
ab:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if df != r {
		aj = df
		goto ab
	}
	if aj == aB+12 {
		goto ac
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if 1 < u(base.I32_popcnt(e)) {
		goto ad
	}
	by = a4 & (e + -1)
u:
	if by == ai {
		a5 = aA
		goto ae
	}
ac:
	if aA == 0 {
		goto af
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if 1 < u(base.I32_popcnt(e)) {
		goto ag
	}
	bz = aC & (e + -1)
v:
	if bz == ai {
		dg = aA
		aD = aC
		goto w
	}
af:
	*I(p.Add(a, u(de))) = 0
	fz = *I(p.Add(a, u(r)))
	a5 = fz
ae:
	if a5 != 0 {
		goto ah
	}
	bA = 0
x:
	*I(p.Add(a, u(aj))) = bA
	*I(p.Add(a, u(r))) = 0
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	*I(p.Add(a, v(u(aB))+20)) = fD + -1
	Fn64584(m, r+8)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Fn9058(m, r)
	a = m.M
	bB = aA
ai:
	if bB != 0 {
		r = bB
		goto Y
	}
	if l1 != 0 {
		a7 = a2
		goto r
	}
X:
	if X != 0 {
		goto aj
	}
	dh = am
ak:
	*I(p.Add(a, k[69])) = dh
	W = a2
c:
	*I(p.Add(a, k[67])) = ds
	dj = 23987756
al:
	do++
	if do&16383 == 0 {
		base.SpinRelax()
	}
	aE = *I(p.Add(a, base.MemoryEA(m, 23987756, 0, 4)))
	fG = *I(p.Add(a, base.MemoryEA(m, 23987756, 4, 4)))
	dk = 0
	bC = aE & 2147483647
	if bC == 1 {
		goto am
	}
	dl = aE + -1
an:
	if bC == 2147483647 {
		goto ao
	}
	bD = dl
ap:
	fH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, dj, i(0), 4))), base.Ui32(aE), base.Ui32(bD)))
	if aE != fH {
		goto al
	}
	if bD != 0 {
		goto y
	}
	if fG != 0 {
		goto aq
	}
	if -1 < aE {
		goto y
	}
aq:
	fI = Fn9368(m, dj, bC)
	a = m.M
y:
	fJ = *I(p.Add(a, k[67]))
	if fJ == 27838 {
		goto ar
	}
	Fn64665(m, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
ar:
	if l2 == 0 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0 ^ -1 + C + Z
as:
	m.G0 = c + 304
	return W
a:
	return 0
r:
	if l2 == 0 {
		W = a7
		goto c
	}
	if a7 != 0 {
		W = a7
		goto c
	}
	if bb != 0 {
		goto at
	}
	W = -50
	goto c
au:
	Fn9058(m, q)
	a = m.M
	a2 = c6
	goto s
k:
	c3 = 1
	bu = ao + c3
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	*I(p.Add(a, v(u(h))+20)) = bv + c3
	if l1 == 0 {
		goto av
	}
	if bv < 1 {
		goto z
	}
	fi = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 1))))
	if fi&2 == 0 {
		goto z
	}
	W = -4
	goto c
l:
	ff = i(*S(p.Add(a, v(u(c))+171)))
	if -1 < ff {
		h = n
		goto k
	}
	fg = *I(p.Add(a, u(A)))
	fh = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, fg, fh&2147483647)
	a = m.M
	h = n
	goto k
g:
	cZ = *I(p.Add(a, u(g)))
	c0 = cZ + aZ<<2
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	if bs != 0 {
		goto aw
	}
	fb = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, u(l))) = fb
	*I(p.Add(a, v(u(g))+12)) = l
	*I(p.Add(a, u(c0))) = g + 12
	c1 = *I(p.Add(a, u(l)))
	if c1 == 0 {
		goto A
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 4, 4)))
	c2 = V + -1
	if V&c2 != 0 {
		goto ax
	}
	bt = a0 & c2
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(cZ+bt<<2)), 0, 4))) = l
A:
	fe = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = fe + 1
	goto l
ay:
	T = *I(p.Add(a, v(u(g))+4))
	cY = T + -1
	if T&cY != 0 {
		goto az
	}
	V = T
	aZ = cY & t
	goto g
aA:
	cX = *I(p.Add(a, v(u(c))+28))
	if cX == 0 {
		goto l
	}
	Fn64579(m, Z, cX)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto aB
	}
	goto l
V:
	ap = Y
	bi = y
	aa = 0
	aq = aG
aC:
	bJ = base.I32_extend8_s(aq)
	if base.B2i32(bJ == 32)|base.B2i32(u(bJ+-9) < 5) != 0 {
		goto aD
	}
	aH = aq & 255
	if aH == 59 {
		goto aE
	}
	if aH != 44 {
		aI = ap
		goto C
	}
aE:
	bK = ap & 255
	if bK != 0 {
		goto aF
	}
	if aa != 0 {
		aI = aq
		goto C
	}
	w = -101
	goto b
aD:
	D = ap
	z = O + aa + -1
	goto f
aG:
	D = aI
	z = O + bM + -1
	goto f
aH:
	D = aq
	z = bi
	goto f
C:
	if aH == aI&255 {
		goto aH
	}
	bL = 1
	bM = aa + bL
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+aa)), 0, 1))))
	if bN == 0 {
		goto aG
	}
	ap = aI
	bi = bi + bL
	aa = bM
	aq = bN
	goto aC
aF:
	if aH == bK {
		D = ap
		z = O + aa + -1
		goto f
	}
	w = -102
	goto b
D:
	switch cb + -17 {
	case 0:
		goto aI
	default:
	case 2:
		goto aJ
	}
E:
	*I(p.Add(a, v(u(c))+16)) = o
	*I(p.Add(a, v(u(c))+20)) = y
	*I(p.Add(a, v(u(c))+296)) = 0
	d6 = Fn9423(m, c+160, 128, 172268, c+16)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if 128 < u(d6) {
		goto h
	}
	d8 = 0
	d9 = *I(p.Add(a, k[70]))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	eb = m.T0[ea].(func(*base.Module, i, i) i)(m, c+160, c+296)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb != 0 {
		goto aK
	}
	cs = *I(p.Add(a, v(u(c))+296))
	if cs != 0 {
		cu = cs
		cv = d8
		goto F
	}
aK:
	*I(p.Add(a, u(c))) = o
	*I(p.Add(a, v(u(c))+4)) = y
	ed = Fn9423(m, c+32, 128, 172110, c)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if 129 <= u(ed) {
		goto h
	}
	*I(p.Add(a, v(u(c))+28)) = c + 32
	ef = *I(p.Add(a, base.MemoryEA(m, 0, 23988056, 4)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 4)))
	eh = m.T0[eg].(func(*base.Module, i, i) i)(m, c+28, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh != 0 {
		goto h
	}
	aU = Fn9478(m, c+32)
	a = m.M
	ah = Fn52206(m, aU+1, 0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ah == 0 {
		goto aL
	}
	if aU == 0 {
		goto aM
	}
	base.MemoryCopy(m, ah, c+32, aU)
aM:
	ek = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ah+aU)), 0, 1))) = b(ek)
aL:
	el = *I(p.Add(a, k[70]))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 0, 4)))
	en = m.T0[em].(func(*base.Module, i, i) i)(m, c+160, c+296)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en != 0 {
		goto aN
	}
	ct = *I(p.Add(a, v(u(c))+296))
	if ct != 0 {
		cu = ct
		cv = ah
		goto F
	}
aN:
	if ah == 0 {
		goto h
	}
	Fn9058(m, ah)
	a = m.M
h:
	w = -2
	goto b
G:
	au = y
	cb = o
	goto D
W:
	ca = aJ + 1
	if ca < 0 {
		w = ca
		goto b
	}
	if an == 0 {
		goto H
	}
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 25, 1))))
	if d3&2 != 0 {
		goto H
	}
	w = -6
	goto b
q:
	ab = *I(p.Add(a, k[68]))
	ac = Fn9782(m, c+160, y, o)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = 4
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aK = i(*S(p.Add(a, v(u(c))+171)))
	dB = base.B2i32(aK < 0)
	if aK < 0 {
		goto aO
	}
	bP = ac
aP:
	dC = *I(p.Add(a, v(u(c))+164))
	if aK < 0 {
		goto aQ
	}
	bQ = aK
aR:
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 28, 4)))
	m.T0[dD].(func(*base.Module, i, i, i, i, i))(m, dz, bP, bQ, c+32, c+296)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto I
	}
	ad = 0
	s = *I(p.Add(a, v(u(ab))+4))
	if s == ad {
		P = ad
		goto e
	}
	ar = *I(p.Add(a, v(u(c))+32))
	dF = base.B2i32(1 < u(base.I32_popcnt(s)))
	if 1 < u(base.I32_popcnt(s)) {
		goto aS
	}
	aL = (s + -1) & ar
J:
	dH = *I(p.Add(a, u(ab)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(dH+aL<<2)), 0, 4)))
	if bR == 0 {
		P = ad
		goto e
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	if bS == 0 {
		P = ad
		goto e
	}
	E = bS
aT:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if as == ar {
		goto aU
	}
	if 1 < u(base.I32_popcnt(s)) {
		goto aV
	}
	bj = as & (s + -1)
K:
	if bj != aL {
		P = ad
		goto e
	}
aW:
	bX = *I(p.Add(a, u(E)))
	if bX != 0 {
		E = bX
		goto aT
	}
	P = ad
e:
	dT = i(*S(p.Add(a, v(u(c))+171)))
	if -1 < dT {
		goto aX
	}
	dU = *I(p.Add(a, u(ac)))
	dV = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, dU, dV&2147483647)
	a = m.M
aX:
	if P != 0 {
		goto aY
	}
	if u(o) < 13 {
		goto G
	}
	bY = O + 10
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 1))))
	if dW != 46 {
		goto G
	}
	bZ = 437453
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if b0 != 0 {
		goto aZ
	}
	b5 = bZ
	b6 = 0
a0:
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))))
	b7 = b6 - dX
	if b7 != 0 {
		goto a1
	}
	b8 = bY
a2:
	if b7 != 0 {
		goto a3
	}
	b9 = aJ + -10
a4:
	au = b8
	cb = b9
	goto D
I:
	dZ = i(m.ExcTag)
	fL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if -1 < d0 {
		goto a5
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	d2 = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, d1, d2&2147483647)
	a = m.M
a5:
	{
		m.ExcTag = u(dZ)
		m.ExcVals[0] = v(fL)
		m.ExcPending = 1
	}
	goto a
aO:
	bP = dA
	goto aP
aQ:
	bQ = dC
	goto aR
aS:
	if u(ar) < u(s) {
		aL = ar
		goto J
	}
	dG = base.I32_rem_u_s(ar, s)
	aL = dG
	goto J
aU:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 36, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 19, 1))))
	dL = base.B2i32(aM < 0)
	if aM < 0 {
		goto a6
	}
	bT = E + 8
a7:
	dM = *I(p.Add(a, v(u(E))+12))
	if aM < 0 {
		goto a8
	}
	bU = aM
a9:
	dN = *I(p.Add(a, u(ac)))
	aN = i(*S(p.Add(a, v(u(c))+171)))
	dO = base.B2i32(aN < 0)
	if aN < 0 {
		goto ba
	}
	bV = ac
bb:
	dP = *I(p.Add(a, v(u(c))+164))
	if aN < 0 {
		goto bc
	}
	bW = aN
bd:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4)))
	dR = m.T0[dQ].(func(*base.Module, i, i, i, i, i) i)(m, dJ, bT, bU, bV, bW)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto I
	}
	if dR != 0 {
		goto aW
	}
	P = E
	goto e
aV:
	if u(as) < u(s) {
		bj = as
		goto K
	}
	dI = base.I32_rem_u_s(as, s)
	bj = dI
	goto K
a6:
	bT = dK
	goto a7
a8:
	bU = dM
	goto a9
ba:
	bV = dN
	goto bb
bc:
	bW = dP
	goto bd
aY:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	h = dY
	goto k
aZ:
	bk = O + 0
	ae = bZ
	bl = 10
	at = b0
be:
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if at&255 != b1 {
		aO = ae
		aP = at
		goto m
	}
	if b1 == 0 {
		aO = ae
		aP = at
		goto m
	}
	if bl == 0 {
		aO = ae
		aP = at
		goto m
	}
	b2 = 1
	b3 = ae + b2
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	if b4 != 0 {
		bk = bk + b2
		ae = b3
		bl = bl + -1
		at = b4
		goto be
	}
	aO = b3
	aP = 0
m:
	b5 = aO
	b6 = aP & 255
	goto a0
a1:
	b8 = y
	goto a2
a3:
	b9 = o
	goto a4
H:
	w = 0
	goto b
L:
	Q = Fn52206(m, aJ+2, 0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if Q == 0 {
		goto bf
	}
	if o == 0 {
		goto bg
	}
	base.MemoryCopy(m, Q, y, o)
bg:
	cC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+z-C+bh)), 0, 1))) = b(cC)
	n = Fn52206(m, 28, cC)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if n != 0 {
		goto bh
	}
	Fn9058(m, Q)
	a = m.M
bf:
	cD = -3
	if ax == 0 {
		w = cD
		goto b
	}
	er = *I(p.Add(a, k[70]))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 8, 4)))
	et = m.T0[es].(func(*base.Module, i) i)(m, ax)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	w = cD
	goto b
M:
	cy = 0
	ax = cy
	cz = cw
	cA = cy
	cB = cx
	goto L
aI:
	ck = 313278
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if cl != 0 {
		goto bi
	}
	cq = ck
	cr = 0
bj:
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 1))))
	if cr-d5 != 0 {
		goto E
	}
	cw = 0
	cx = 3590
	goto M
aJ:
	cc = 313184
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if cd != 0 {
		goto bk
	}
	ci = cc
	cj = 0
bl:
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))))
	if cj-d4 != 0 {
		goto E
	}
	cw = 0
	cx = 262
	goto M
bk:
	bm = au + 1
	af = cc
	bn = 18
	av = cd
bm:
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if av&255 != ce {
		aQ = af
		aR = av
		goto n
	}
	if ce == 0 {
		aQ = af
		aR = av
		goto n
	}
	if bn == 0 {
		aQ = af
		aR = av
		goto n
	}
	cf = 1
	cg = af + cf
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))))
	if ch != 0 {
		bm = bm + cf
		af = cg
		bn = bn + -1
		av = ch
		goto bm
	}
	aQ = cg
	aR = 0
n:
	ci = aQ
	cj = aR & 255
	goto bl
bi:
	bo = au + 1
	ag = ck
	bp = 16
	aw = cl
bn:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if aw&255 != cm {
		aS = ag
		aT = aw
		goto o
	}
	if cm == 0 {
		aS = ag
		aT = aw
		goto o
	}
	if bp == 0 {
		aS = ag
		aT = aw
		goto o
	}
	cn = 1
	co = ag + cn
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	if cp != 0 {
		bo = bo + cn
		ag = co
		bp = bp + -1
		aw = cp
		goto bn
	}
	aS = co
	aT = 0
o:
	cq = aS
	cr = aT & 255
	goto bj
F:
	ax = cu
	cz = 1
	cA = cv
	cB = 0
	goto L
bh:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = ax
	*I(p.Add(a, v(u(n))+4)) = o
	*I(p.Add(a, u(n))) = Q
	*I(p.Add(a, v(u(n))+8)) = cA
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = cB
	*J(p.Add(a, v(u(n))+16)) = 0
	if cz == 0 {
		cI = Q
		bq = o
		goto bo
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 4)))
	if cE != 0 {
		goto bp
	}
	cF = 2
	cG = Q
	cH = o
bq:
	*I(p.Add(a, v(u(n))+24)) = cF
	cI = cG
	bq = cH
bo:
	g = *I(p.Add(a, k[68]))
	A = Fn9782(m, c+160, cI, bq)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = n
	*J(p.Add(a, v(u(c))+32)) = 1
	*J(p.Add(a, v(u(c))+296)) = 4
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aV = i(*S(p.Add(a, v(u(c))+171)))
	eC = base.B2i32(aV < 0)
	if aV < 0 {
		goto br
	}
	cJ = A
bs:
	eD = *I(p.Add(a, v(u(c))+164))
	if aV < 0 {
		goto bt
	}
	cK = aV
bu:
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	m.T0[eE].(func(*base.Module, i, i, i, i, i))(m, eA, cJ, cK, c+32, c+296)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(c))+32))
	d = *I(p.Add(a, v(u(g))+4))
	if d == 0 {
		az = bq
		goto i
	}
	eG = base.B2i32(1 < u(base.I32_popcnt(d)))
	if 1 < u(base.I32_popcnt(d)) {
		goto bv
	}
	G = (d + -1) & t
N:
	eI = *I(p.Add(a, u(g)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(eI+G<<2)), 0, 4)))
	if cL == 0 {
		az = G
		goto i
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	if cM == 0 {
		az = G
		goto i
	}
	R = cM
bw:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if ay == t {
		goto bx
	}
	if 1 < u(base.I32_popcnt(d)) {
		goto by
	}
	br = ay & (d + -1)
O:
	if br == G {
		goto P
	}
	az = G
i:
	l = Fn52206(m, 24, 1040)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto d
	}
	if l != 0 {
		goto bz
	}
	cS = Fn9036(m, 4)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4))) = 9706628
	Fn9040(m, cS, 9706744, 3542)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ev = m.T0[cE].(func(*base.Module) i)(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *I(p.Add(a, v(u(n))+4))
	ey = *I(p.Add(a, u(n)))
	cF = ev & -5
	cG = ey
	cH = ex
	goto bq
d:
	e3 = i(m.ExcTag)
	fO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn64585(m, c+28, 0)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if -1 < e5 {
		goto bA
	}
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	e7 = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, e6, e7&2147483647)
	a = m.M
bA:
	{
		m.ExcTag = u(e3)
		m.ExcVals[0] = v(fO)
		m.ExcPending = 1
	}
	goto a
br:
	cJ = eB
	goto bs
bt:
	cK = eD
	goto bu
bv:
	if u(t) < u(d) {
		G = t
		goto N
	}
	eH = base.I32_rem_u_s(t, d)
	G = eH
	goto N
bB:
	az = G
	goto i
P:
	cR = *I(p.Add(a, u(R)))
	if cR != 0 {
		R = cR
		goto bw
	}
	goto bB
bx:
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 19, 1))))
	eM = base.B2i32(aW < 0)
	if aW < 0 {
		goto bC
	}
	cN = R + 8
bD:
	eN = *I(p.Add(a, v(u(R))+12))
	if aW < 0 {
		goto bE
	}
	cO = aW
bF:
	eO = *I(p.Add(a, u(A)))
	aX = i(*S(p.Add(a, v(u(c))+171)))
	eP = base.B2i32(aX < 0)
	if aX < 0 {
		goto bG
	}
	cP = A
bH:
	eQ = *I(p.Add(a, v(u(c))+164))
	if aX < 0 {
		goto bI
	}
	cQ = aX
bJ:
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	eS = m.T0[eR].(func(*base.Module, i, i, i, i, i) i)(m, eK, cN, cO, cP, cQ)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto d
	}
	if eS == 0 {
		goto aA
	}
	goto P
by:
	if u(ay) < u(d) {
		br = ay
		goto O
	}
	eJ = base.I32_rem_u_s(ay, d)
	br = eJ
	goto O
bC:
	cN = eL
	goto bD
bE:
	cO = eN
	goto bF
bG:
	cP = eO
	goto bH
bI:
	cQ = eQ
	goto bJ
bz:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = t
	aY = 0
	*I(p.Add(a, u(l))) = aY
	fM = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = fM
	cT = A + 8
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4))) = eX
	eY = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = eY
	*J(p.Add(a, u(A))) = 0
	*I(p.Add(a, u(cT))) = aY
	*I(p.Add(a, v(u(c))+28)) = aY
	dm = *F(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	eZ = *I(p.Add(a, v(u(g))+20))
	dn = base.F32_convert_i32_u(eZ + 1)
	if d == aY {
		goto bK
	}
	if base.F32_lt(base.F32_mul(dm, base.F32_convert_i32_u(d)), dn) == 0 {
		V = d
		aZ = az
		goto g
	}
bK:
	cU = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	cV = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(dn, dm)))
	if u(cV) < u(cU) {
		goto bL
	}
	cW = cV
bM:
	Fn64583(m, g, cW)
	a = m.M
	e0 = m.ExcPending
	if e0 == 0 {
		goto ay
	}
	e1 = i(m.ExcTag)
	fN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn64584(m, l+8)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto d
	}
	Fn9058(m, l)
	a = m.M
	{
		m.ExcTag = u(e1)
		m.ExcVals[0] = v(fN)
		m.ExcPending = 1
	}
	goto d
bL:
	cW = cU
	goto bM
aB:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if !(u(T) <= u(t)) {
		V = T
		aZ = t
		goto g
	}
	fa = base.I32_rem_u_s(t, T)
	V = T
	aZ = fa
	goto g
aw:
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	*I(p.Add(a, u(l))) = fd
	*I(p.Add(a, u(bs))) = l
	goto A
ax:
	if u(a0) < u(V) {
		bt = a0
		goto B
	}
	fc = base.I32_rem_u_s(a0, V)
	bt = fc
	goto B
av:
	if bv == 0 {
		goto bN
	}
	fj = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 1))))
	if fj&2 != 0 {
		H = D
		K = z
		L = h
		N = bu
		Y = H
		C = K
		an = L
		ao = N
		goto j
	}
bN:
	c6 = -5
	q = Fn52206(m, 12, 0)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if q == 0 {
		a2 = c6
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 8))) = 0
	*I(p.Add(a, u(q))) = h
	c7 = *I(p.Add(a, v(u(h))+12))
	if c7 == 0 {
		a1 = h
		goto Q
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 8, 4)))
	if c8 == 0 {
		a1 = h
		goto Q
	}
	fl = m.T0[c8].(func(*base.Module, i, i) i)(m, 0, q+4)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl < 0 {
		goto au
	}
	fn = *I(p.Add(a, u(q)))
	a1 = fn
Q:
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 16, 4)))
	*I(p.Add(a, v(u(a1))+16)) = fo + 1
	fp = *I(p.Add(a, k[71]))
	if fp != 0 {
		goto bO
	}
	*I(p.Add(a, k[71])) = q
bP:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if bx&3072 != 0 {
		goto bQ
	}
	c9 = 0
bR:
	if X != 0 {
		goto bS
	}
	da = c9
bT:
	if am != 0 {
		goto bU
	}
	db = bx << 21 >> 31 & q
bV:
	al = i(u(bx)>>8)&1 + ak
	bd = q
	be = da
	bf = db
	H = D
	K = z
	L = h
	N = bu
	ak = al
	bG = bd
	X = be
	am = bf
	Y = H
	C = K
	an = L
	ao = N
	goto j
z:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	c4 = 0
	c5 = 3072
	ba = a9 + base.B2i32(X == c4)&base.B2i32(bw&c5 == c5)
	bc = base.B2i32(am == c4)&i(u(bw)>>10) + bb
	al = i(u(bw)>>8)&1 + ak
	H = D
	K = z
	L = h
	N = bu
	a9 = ba
	bb = bc
	ak = al
	Y = H
	C = K
	an = L
	ao = N
	goto j
bO:
	*I(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 4))) = q
	goto bP
bQ:
	c9 = q
	goto bR
bS:
	da = X
	goto bT
bU:
	db = am
	goto bV
Z:
	fF = *I(p.Add(a, u(r)))
	bB = fF
	goto ai
aa:
	if u(a3) < u(e) {
		ai = a3
		goto t
	}
	fv = base.I32_rem_u_s(a3, e)
	ai = fv
	goto t
w:
	if 1 < u(base.I32_popcnt(e)) {
		goto bW
	}
	a6 = aD & (e + -1)
R:
	if a6 == ai {
		bA = dg
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dd+a6<<2)), 0, 4))) = aj
	fC = *I(p.Add(a, u(r)))
	bA = fC
	goto x
ad:
	if u(a4) < u(e) {
		by = a4
		goto u
	}
	fx = base.I32_rem_u_s(a4, e)
	by = fx
	goto u
ag:
	if u(aC) < u(e) {
		bz = aC
		goto v
	}
	fy = base.I32_rem_u_s(aC, e)
	bz = fy
	goto v
ah:
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	dg = a5
	aD = fA
	goto w
bW:
	if u(aD) < u(e) {
		a6 = aD
		goto R
	}
	fB = base.I32_rem_u_s(aD, e)
	a6 = fB
	goto R
aj:
	dh = X
	goto ak
at:
	if a9 == 0 {
		W = -51
		goto c
	}
	if 1 < ak {
		goto bX
	}
	di = 0
bY:
	W = di
	goto c
bX:
	di = -52
	goto bY
am:
	dl = dk
	goto an
ao:
	bD = dk
	goto ap
}
func Fn65442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cr, b, cs, bd, t, be, bf, bg, ak, bh, bi, q, W, L, X, bj i
	var al, bk, am, bl, bm, Y, bn, bo, c, N, ct, x, cu, cv, bp, bq i
	var O, cw, br, an, ao, cx, ap, aq, ar, bs, bt, as, cy, E, at, cz i
	var au, av, cA, aw, ax, ay, bu, bv, az, cB, y, aA, cC, bw, cD, bx i
	var cE, by, cF, cG, bz, aB, cH, bA, bB, cI, cJ, bC, cK, cL, Z, bD i
	var cM, cN, cO, cP, f, aC, bE, bF, r, aa, P, ab, bG, aD, bH, aE i
	var bI, bJ, ac, bK, bL, d, Q, cQ, z, cR, cS, bM, bN, R, cT, bO i
	var aF, aG, cU, aH, aI, aJ, bP, bQ, aK, cV, F, aL, cW, aM, aN, cX i
	var aO, aP, aQ, bR, bS, aR, cY, A, aS, cZ, bT, c0, bU, c1, bV, c2 i
	var c3, bW, aT, c4, bX, bY, c5, c6, bZ, c7, c8, ad, b0, c9, da, db i
	var dc, n, ae, aU, b1, b2, g, aV, b3, b4, o, s, af, T, ag, b5 i
	var aW, b6, aX, b7, b8, ah, b9, ca, e, U, dd, C, de, df, cb, cc i
	var V, dg, cd, aY, aZ, dh, a0, a1, a2, ce, cf, a3, di, G, a4, dj i
	var a5, a6, dk, a7, a8, a9, cg, ch, ba, dl, D, bb, dm, ci, dn, cj i
	var do, ck, dp, dq, cl, bc, dr, cm, cn, ds, dt, co, du, dv, ai, cp i
	var dw, dx, dy, w, dz, k, l, dA, dB, cq, aj i
	var K, dC j
	_, _, _, _, _, _ = cy, cB, cV, cY, di, dl
	cr = m.G0
	b = cr - 160
	m.G0 = b
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 32, 4)))
	if bd != 28511 {
		goto t
	}
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = l1
	t = 0
	*I(p.Add(a, v(u(b))+96)) = t
	be = 14050636
	*I(p.Add(a, v(u(b))+92)) = be
	*I(p.Add(a, v(u(b))+88)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = t
	*I(p.Add(a, v(u(b))+144)) = l1
	*I(p.Add(a, v(u(b))+140)) = t
	*I(p.Add(a, v(u(b))+136)) = l0
	*I(p.Add(a, v(u(b))+104)) = l1 + l2
	bf = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(b))+108)) = bf
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = K
	*J(p.Add(a, v(u(b))+44)) = K
	*I(p.Add(a, v(u(b))+40)) = bf
	*I(p.Add(a, v(u(b))+36)) = l3 + l4
	*I(p.Add(a, v(u(b))+32)) = l3
	*I(p.Add(a, v(u(b))+28)) = t
	*I(p.Add(a, v(u(b))+24)) = be
	*I(p.Add(a, v(u(b))+20)) = t
	*I(p.Add(a, v(u(b))+80)) = t
	*I(p.Add(a, v(u(b))+76)) = l3
	*I(p.Add(a, v(u(b))+72)) = t
	*I(p.Add(a, v(u(b))+68)) = l0
	bg = b + 112
u:
	ak = *I(p.Add(a, v(u(b))+92))
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	if bh == 0 {
		goto v
	}
	*I(p.Add(a, v(u(b))+92)) = ak + 2
	f = bh
g:
	aC = *I(p.Add(a, v(u(b))+24))
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	if bE == 0 {
		goto w
	}
	*I(p.Add(a, v(u(b))+24)) = aC + 2
	n = bE
h:
	ae = *I(p.Add(a, v(u(b))+88))
	if f < 0 {
		goto o
	}
	if f != n {
		goto o
	}
	aU = *I(p.Add(a, v(u(b))+20))
	if ae|aU == 0 {
		goto u
	}
	if ae != aU {
		b2 = aU
		g = f
		goto p
	}
	k = f
	l = f
a:
	aj = l - k
n:
	m.G0 = b + 160
	return aj
x:
	if ae != 0 {
		goto y
	}
	cq = f - g
z:
	aj = cq
	goto n
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l0
	*I(p.Add(a, v(u(b))+12)) = bd
	dC = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(b))) = dC
	dA = Fn65433(m, l0, b, l1, l2, l3, l4, l5)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto j
	}
	aj = dA
	goto n
p:
	if b2 == 0 {
		goto x
	}
	if l5 == 0 {
		aj = 1
		goto n
	}
A:
	aV = *I(p.Add(a, v(u(b))+92))
	b3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 2))))
	if b3 == 0 {
		goto B
	}
	*I(p.Add(a, v(u(b))+92)) = aV + 2
	w = b3
i:
	dz = *I(p.Add(a, v(u(b))+88))
	if dz == 0 {
		goto A
	}
	k = g
	l = w
	goto a
o:
	b1 = *I(p.Add(a, v(u(b))+20))
	if ae == b1 {
		k = n
		l = f
		goto a
	}
	b2 = b1
	g = n
	goto p
v:
	bi = ak
C:
	q = *I(p.Add(a, v(u(b))+100))
	W = *I(p.Add(a, v(u(b))+104))
	if u(W) <= u(q) {
		goto b
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	X = L & 255
	if -1 < L {
		c = X
		N = 1
		goto k
	}
	if 4294967263 < u(L) {
		goto D
	}
	if u(L) < 4294967234 {
		goto b
	}
	if u(W) < u(q+2) {
		goto b
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	if bj&192 != 128 {
		goto b
	}
	c = bj&63 | X<<6&1984
	N = 2
k:
	*I(p.Add(a, v(u(b))+100)) = q + N
	ct = *I(p.Add(a, v(u(b))+148))
	*I(p.Add(a, v(u(b))+148)) = ct + 1
	x = *I(p.Add(a, v(u(b))+108))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if u(c) <= u(cu) {
		goto E
	}
	*I(p.Add(a, v(u(b))+96)) = 0
	*I(p.Add(a, v(u(b))+92)) = 14050636
	f = 65533
	goto g
b:
	cP = *I(p.Add(a, v(u(b))+88))
	*I(p.Add(a, v(u(b))+88)) = cP + 1
	f = -1
	goto g
F:
	cM = *I(p.Add(a, v(u(b))+148))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	*I(p.Add(a, v(u(b))+148)) = cM + cN
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 2))))
	f = cO
	goto g
G:
	*I(p.Add(a, v(u(b))+92)) = Z + 2
	f = bD
	goto g
D:
	if 4294967279 < u(L) {
		goto H
	}
	if u(W) < u(q+3) {
		goto b
	}
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 2))))
	if al&49344 != 32896 {
		goto b
	}
	bk = X << 12 & 61440
	am = bk | al<<6&4032
	if u(am) < 2048 {
		goto b
	}
	bl = am | i(u(al)>>8)&63
	bm = 3
	if u(am) < 55296 {
		c = bl
		N = bm
		goto k
	}
	if 57344 <= u(bk) {
		c = bl
		N = bm
		goto k
	}
	goto b
H:
	if u(W) < u(q+4) {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if Y&-1061109512 != -2139062032 {
		goto b
	}
	bn = 4
	bo = Y<<(uint(bn)%32)&258048 | X<<18&1835008
	if u(bo+-1114112) <= 4293918719 {
		goto b
	}
	c = i(u(Y)>>10)&4032 | i(u(Y)>>24)&63 | bo
	N = bn
	goto k
E:
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 1))))
	if cv != 1 {
		aB = x
		goto q
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(bp+c&4095)), 0, 1))))
	if bi == 14050636 {
		goto d
	}
	if -1 < bq {
		goto d
	}
	O = *I(p.Add(a, v(u(b))+132))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp+O&4095)), 0, 1))))
	if cw&64 == 0 {
		goto d
	}
	br = *I(p.Add(a, v(u(x))+28))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	if an == ao {
		goto d
	}
	cx = base.I32_div_s(ao-an, i(84))
	ap = cx
	aq = an
I:
	ar = i(u(ap) >> 1)
	bs = 84
	bt = aq + ar*bs
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	cy = base.B2i32(u(as) < u(c))
	if u(as) < u(c) {
		goto J
	}
	E = aq
K:
	if u(as) < u(c) {
		goto L
	}
	at = ar
M:
	if at != 0 {
		ap = at
		aq = E
		goto I
	}
	if E == ao {
		goto d
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if cz != c {
		goto d
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	if au == av {
		goto d
	}
	cA = base.I32_div_s(av-au, i(84))
	aw = au
	ax = cA
N:
	ay = i(u(ax) >> 1)
	bu = 84
	bv = aw + ay*bu
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	cB = base.B2i32(u(az) < u(O))
	if u(az) < u(O) {
		goto O
	}
	y = aw
P:
	if u(az) < u(O) {
		goto Q
	}
	aA = ay
R:
	if aA != 0 {
		aw = y
		ax = aA
		goto N
	}
	if y == av {
		goto d
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if cC != O {
		goto d
	}
	bw = *I(p.Add(a, v(u(b))+88))
	cD = *I(p.Add(a, u(x)))
	if cD != 2 {
		goto S
	}
	*I(p.Add(a, v(u(b))+140)) = 7
	bx = y + bw<<1 + 34
T:
	*I(p.Add(a, v(u(b))+132)) = 0
	*I(p.Add(a, v(u(b))+96)) = 3
	*I(p.Add(a, v(u(b))+92)) = bx
	cE = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+bw<<1)), 28, 2))))
	f = cE
	goto g
q:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	bA = i(u(c) >> 8)
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(cH+bA<<2)), 0, 4)))
	if bB != 0 {
		goto U
	}
	cI = 0
	*H(p.Add(a, v(u(b))+114)) = h(cI)
	*I(p.Add(a, v(u(b))+96)) = 3
	*I(p.Add(a, v(u(b))+92)) = bg
	cJ = c | 32768
	*H(p.Add(a, v(u(b))+112)) = h(cJ)
	if u(c+-13312) < 6582 {
		f = 64384
		goto g
	}
	bC = i(u(c) >> 15)
	if 20901 < u(c+-19968) {
		goto V
	}
	f = bC | 64320
	goto g
d:
	if bq&1 == 0 {
		bz = x
		goto W
	}
	by = Fn65415(m, b+88, c, b+156)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto j
	}
	if by != 0 {
		goto F
	}
	cG = *I(p.Add(a, v(u(b))+108))
	bz = cG
W:
	*I(p.Add(a, v(u(b))+132)) = c
	aB = bz
	goto q
J:
	E = bt + bs
	goto K
L:
	at = ap + (ar ^ -1)
	goto M
O:
	y = bv + bu
	goto P
Q:
	aA = ax + (ay ^ -1)
	goto R
S:
	bx = y + 30
	goto T
j:
	return 0
U:
	cK = *I(p.Add(a, v(u(aB))+12))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(cK+bA)), 0, 1))))
	*I(p.Add(a, v(u(b))+96)) = 768
	Z = bB + cL*(c&255)<<1
	*I(p.Add(a, v(u(b))+92)) = Z
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	if bD == 0 {
		bi = Z
		goto C
	}
	goto G
V:
	f = bC | 64448
	goto g
w:
	bF = aC
X:
	r = *I(p.Add(a, v(u(b))+32))
	aa = *I(p.Add(a, v(u(b))+36))
	if u(aa) <= u(r) {
		goto c
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	ab = P & 255
	if -1 < P {
		d = ab
		Q = 1
		goto l
	}
	if 4294967263 < u(P) {
		goto Y
	}
	if u(P) < 4294967234 {
		goto c
	}
	if u(aa) < u(r+2) {
		goto c
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	if bG&192 != 128 {
		goto c
	}
	d = bG&63 | ab<<6&1984
	Q = 2
l:
	*I(p.Add(a, v(u(b))+32)) = r + Q
	cQ = *I(p.Add(a, v(u(b))+80))
	*I(p.Add(a, v(u(b))+80)) = cQ + 1
	z = *I(p.Add(a, v(u(b))+40))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if u(d) <= u(cR) {
		goto Z
	}
	*I(p.Add(a, v(u(b))+28)) = 0
	*I(p.Add(a, v(u(b))+24)) = 14050636
	n = 65533
	goto h
c:
	dc = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = dc + 1
	n = -1
	goto h
aa:
	c9 = *I(p.Add(a, v(u(b))+80))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	*I(p.Add(a, v(u(b))+80)) = c9 + da
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 2))))
	n = db
	goto h
ab:
	*I(p.Add(a, v(u(b))+24)) = ad + 2
	n = b0
	goto h
Y:
	if 4294967279 < u(P) {
		goto ac
	}
	if u(aa) < u(r+3) {
		goto c
	}
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 2))))
	if aD&49344 != 32896 {
		goto c
	}
	bH = ab << 12 & 61440
	aE = bH | aD<<6&4032
	if u(aE) < 2048 {
		goto c
	}
	bI = aE | i(u(aD)>>8)&63
	bJ = 3
	if u(aE) < 55296 {
		d = bI
		Q = bJ
		goto l
	}
	if 57344 <= u(bH) {
		d = bI
		Q = bJ
		goto l
	}
	goto c
ac:
	if u(aa) < u(r+4) {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ac&-1061109512 != -2139062032 {
		goto c
	}
	bK = 4
	bL = ac<<(uint(bK)%32)&258048 | ab<<18&1835008
	if u(bL+-1114112) <= 4293918719 {
		goto c
	}
	d = i(u(ac)>>10)&4032 | i(u(ac)>>24)&63 | bL
	Q = bK
	goto l
Z:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 1))))
	if cS != 1 {
		aT = z
		goto r
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(bM+d&4095)), 0, 1))))
	if bF == 14050636 {
		goto e
	}
	if -1 < bN {
		goto e
	}
	R = *I(p.Add(a, v(u(b))+64))
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM+R&4095)), 0, 1))))
	if cT&64 == 0 {
		goto e
	}
	bO = *I(p.Add(a, v(u(z))+28))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 4, 4)))
	if aF == aG {
		goto e
	}
	cU = base.I32_div_s(aG-aF, i(84))
	aH = cU
	aI = aF
ad:
	aJ = i(u(aH) >> 1)
	bP = 84
	bQ = aI + aJ*bP
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	cV = base.B2i32(u(aK) < u(d))
	if u(aK) < u(d) {
		goto ae
	}
	F = aI
af:
	if u(aK) < u(d) {
		goto ag
	}
	aL = aJ
ah:
	if aL != 0 {
		aH = aL
		aI = F
		goto ad
	}
	if F == aG {
		goto e
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if cW != d {
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	if aM == aN {
		goto e
	}
	cX = base.I32_div_s(aN-aM, i(84))
	aO = aM
	aP = cX
ai:
	aQ = i(u(aP) >> 1)
	bR = 84
	bS = aO + aQ*bR
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	cY = base.B2i32(u(aR) < u(R))
	if u(aR) < u(R) {
		goto aj
	}
	A = aO
ak:
	if u(aR) < u(R) {
		goto al
	}
	aS = aQ
am:
	if aS != 0 {
		aO = A
		aP = aS
		goto ai
	}
	if A == aN {
		goto e
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if cZ != R {
		goto e
	}
	bT = *I(p.Add(a, v(u(b))+20))
	c0 = *I(p.Add(a, u(z)))
	if c0 != 2 {
		goto an
	}
	*I(p.Add(a, v(u(b))+72)) = 7
	bU = A + bT<<1 + 34
ao:
	*I(p.Add(a, v(u(b))+64)) = 0
	*I(p.Add(a, v(u(b))+28)) = 3
	*I(p.Add(a, v(u(b))+24)) = bU
	c1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+bT<<1)), 28, 2))))
	n = c1
	goto h
r:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	bX = i(u(d) >> 8)
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c4+bX<<2)), 0, 4)))
	if bY != 0 {
		goto ap
	}
	c5 = 0
	*H(p.Add(a, v(u(b))+46)) = h(c5)
	*I(p.Add(a, v(u(b))+28)) = 3
	*I(p.Add(a, v(u(b))+24)) = b + 44
	c6 = d | 32768
	*H(p.Add(a, v(u(b))+44)) = h(c6)
	if u(d+-13312) < 6582 {
		n = 64384
		goto h
	}
	bZ = i(u(d) >> 15)
	if 20901 < u(d+-19968) {
		goto aq
	}
	n = bZ | 64320
	goto h
e:
	if bN&1 == 0 {
		bW = z
		goto ar
	}
	bV = Fn65415(m, b+20, d, b+156)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto j
	}
	if bV != 0 {
		goto aa
	}
	c3 = *I(p.Add(a, v(u(b))+40))
	bW = c3
ar:
	*I(p.Add(a, v(u(b))+64)) = d
	aT = bW
	goto r
ae:
	F = bQ + bP
	goto af
ag:
	aL = aH + (aJ ^ -1)
	goto ah
aj:
	A = bS + bR
	goto ak
al:
	aS = aP + (aQ ^ -1)
	goto am
an:
	bU = A + 30
	goto ao
ap:
	c7 = *I(p.Add(a, v(u(aT))+12))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7+bX)), 0, 1))))
	*I(p.Add(a, v(u(b))+28)) = 768
	ad = bY + c8*(d&255)<<1
	*I(p.Add(a, v(u(b))+24)) = ad
	b0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 2))))
	if b0 == 0 {
		bF = ad
		goto X
	}
	goto ab
aq:
	n = bZ | 64448
	goto h
B:
	b4 = aV
as:
	o = -1
	s = *I(p.Add(a, v(u(b))+100))
	af = *I(p.Add(a, v(u(b))+104))
	if u(af) <= u(s) {
		k = g
		l = o
		goto a
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ag = T & 255
	if -1 < T {
		e = ag
		U = 1
		goto m
	}
	if 4294967263 < u(T) {
		goto at
	}
	if u(T) < 4294967234 {
		k = g
		l = o
		goto a
	}
	if u(af) < u(s+2) {
		k = g
		l = o
		goto a
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	if b5&192 != 128 {
		k = g
		l = o
		goto a
	}
	e = b5&63 | ag<<6&1984
	U = 2
m:
	*I(p.Add(a, v(u(b))+100)) = s + U
	dd = *I(p.Add(a, v(u(b))+148))
	*I(p.Add(a, v(u(b))+148)) = dd + 1
	C = *I(p.Add(a, v(u(b))+108))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if u(e) <= u(de) {
		goto au
	}
	*I(p.Add(a, v(u(b))+96)) = 0
	*I(p.Add(a, v(u(b))+92)) = 14050636
	w = 65533
	goto i
av:
	dw = *I(p.Add(a, v(u(b))+148))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	*I(p.Add(a, v(u(b))+148)) = dw + dx
	dy = i(*H(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 2))))
	w = dy
	goto i
aw:
	*I(p.Add(a, v(u(b))+92)) = ai + 2
	w = cp
	goto i
at:
	if 4294967279 < u(T) {
		goto ax
	}
	if u(af) < u(s+3) {
		k = g
		l = o
		goto a
	}
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 2))))
	if aW&49344 != 32896 {
		k = g
		l = o
		goto a
	}
	b6 = ag << 12 & 61440
	aX = b6 | aW<<6&4032
	if u(aX) < 2048 {
		k = g
		l = o
		goto a
	}
	b7 = aX | i(u(aW)>>8)&63
	b8 = 3
	if u(aX) < 55296 {
		e = b7
		U = b8
		goto m
	}
	if 57344 <= u(b6) {
		e = b7
		U = b8
		goto m
	}
	k = g
	l = o
	goto a
ax:
	if u(af) < u(s+4) {
		k = g
		l = o
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ah&-1061109512 != -2139062032 {
		k = g
		l = o
		goto a
	}
	b9 = 4
	ca = ah<<(uint(b9)%32)&258048 | ag<<18&1835008
	if u(ca+-1114112) < 4293918720 {
		k = g
		l = o
		goto a
	}
	e = i(u(ah)>>10)&4032 | i(u(ah)>>24)&63 | ca
	U = b9
	goto m
au:
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 1))))
	if df != 1 {
		bc = C
		goto s
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(cb+e&4095)), 0, 1))))
	if b4 == 14050636 {
		goto f
	}
	if -1 < cc {
		goto f
	}
	V = *I(p.Add(a, v(u(b))+132))
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(cb+V&4095)), 0, 1))))
	if dg&64 == 0 {
		goto f
	}
	cd = *I(p.Add(a, v(u(C))+28))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 4, 4)))
	if aY == aZ {
		goto f
	}
	dh = base.I32_div_s(aZ-aY, i(84))
	a0 = aY
	a1 = dh
ay:
	a2 = i(u(a1) >> 1)
	ce = 84
	cf = a0 + a2*ce
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	di = base.B2i32(u(a3) < u(e))
	if u(a3) < u(e) {
		goto az
	}
	G = a0
aA:
	if u(a3) < u(e) {
		goto aB
	}
	a4 = a2
aC:
	if a4 != 0 {
		a0 = G
		a1 = a4
		goto ay
	}
	if G == aZ {
		goto f
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if dj != e {
		goto f
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	if a5 == a6 {
		goto f
	}
	dk = base.I32_div_s(a6-a5, i(84))
	a7 = dk
	a8 = a5
aD:
	a9 = i(u(a7) >> 1)
	cg = 84
	ch = a8 + a9*cg
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	dl = base.B2i32(u(ba) < u(V))
	if u(ba) < u(V) {
		goto aE
	}
	D = a8
aF:
	if u(ba) < u(V) {
		goto aG
	}
	bb = a9
aH:
	if bb != 0 {
		a7 = bb
		a8 = D
		goto aD
	}
	if D == a6 {
		goto f
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if dm != V {
		goto f
	}
	ci = *I(p.Add(a, v(u(b))+88))
	dn = *I(p.Add(a, u(C)))
	if dn != 2 {
		goto aI
	}
	*I(p.Add(a, v(u(b))+140)) = 7
	cj = D + ci<<1 + 34
aJ:
	*I(p.Add(a, v(u(b))+132)) = 0
	*I(p.Add(a, v(u(b))+96)) = 3
	*I(p.Add(a, v(u(b))+92)) = cj
	do = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+ci<<1)), 28, 2))))
	w = do
	goto i
s:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 20, 4)))
	cm = i(u(e) >> 8)
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(dr+cm<<2)), 0, 4)))
	if cn != 0 {
		goto aK
	}
	ds = 0
	*H(p.Add(a, v(u(b))+114)) = h(ds)
	*I(p.Add(a, v(u(b))+96)) = 3
	*I(p.Add(a, v(u(b))+92)) = bg
	dt = e | 32768
	*H(p.Add(a, v(u(b))+112)) = h(dt)
	if u(e+-13312) < 6582 {
		w = 64384
		goto i
	}
	co = i(u(e) >> 15)
	if 20901 < u(e+-19968) {
		goto aL
	}
	w = co | 64320
	goto i
f:
	if cc&1 == 0 {
		cl = C
		goto aM
	}
	ck = Fn65415(m, b+88, e, b+156)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto j
	}
	if ck != 0 {
		goto av
	}
	dq = *I(p.Add(a, v(u(b))+108))
	cl = dq
aM:
	*I(p.Add(a, v(u(b))+132)) = e
	bc = cl
	goto s
az:
	G = cf + ce
	goto aA
aB:
	a4 = a1 + (a2 ^ -1)
	goto aC
aE:
	D = ch + cg
	goto aF
aG:
	bb = a7 + (a9 ^ -1)
	goto aH
aI:
	cj = D + 30
	goto aJ
aK:
	du = *I(p.Add(a, v(u(bc))+12))
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(du+cm)), 0, 1))))
	*I(p.Add(a, v(u(b))+96)) = 768
	ai = cn + dv*(e&255)<<1
	*I(p.Add(a, v(u(b))+92)) = ai
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if cp == 0 {
		b4 = ai
		goto as
	}
	goto aw
aL:
	w = co | 64448
	goto i
y:
	cq = -1
	goto z
}
func Fn65771(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ef, l, ag, ah, s, bO, eg, eh, bP, bQ, bR, bS, aZ, bT, a0, G i
	var ei, ej, bU, bV, bW, bX, a1, bY, bZ, a2, b0, ai, aj, ak, e, b1 i
	var b2, b3, ek, al, H, am, el, b4, b5, b6, b7, b8, em, b9, t, w i
	var ca, cb, en, a3, f, eo, ep, eq, an, a4, cc, x, a5, cd, ao, ce i
	var er, a6, cf, es, cg, ch, ci, a7, cj, ck, cl, cm, cn, co, a8, et i
	var cp, cq, eu, cr, cs, ev, ct, cu, cv, cw, n, ew, cx, ap, ex, ey i
	var ez, cy, c, cz, eA, cA, eB, cB, eC, eD, eE, eF, eG, h, cC, cD i
	var cE, eH, aq, eI, ar, eJ, eK, a9, eL, eM, cF, ba, eN, o, bb, g i
	var eO, eP, d, K, cG, eQ, cH, cI, cJ, eR, bc, eS, cK, cL, cM, as i
	var cN, eT, eU, eV, bd, cO, cP, r, cQ, cR, L, be, eW, cS, cT, cU i
	var N, at, bf, bg, eX, au, cV, bh, eY, bi, cW, av, cX, cY, bj, eZ i
	var y, bk, e0, aw, cZ, e1, e2, O, c0, bl, e3, bm, e4, bn, c1, c2 i
	var c3, P, c4, e5, q, e6, e7, c5, c6, bo, ax, e8, c7, c8, bp, c9 i
	var da, e9, db, ay, dc, dd, de, df, az, dg, z, A, fa, fb, dh, bq i
	var C, fc, fd, br, di, D, fe, ff, bs, dj, E, fg, fh, bt, dk, F i
	var fi, fj, dl, dm, Q, fk, fl, bu, fm, fn, dn, bv, bw, bx, do, by i
	var dp, aA, dq, aB, dr, ds, fo, R, fp, fq, fr, S, aC, fs, ft, bz i
	var bA, dt, du, dv, aD, dw, dx, fu, T, fv, fw, fx, V, bB, bC, dy i
	var bD, dz, aE, dA, aF, dB, dC, fy, W, fz, fA, fB, aG, aH, dD, dE i
	var aI, fC, fD, dF, bE, dG, bF, dH, aJ, dI, aK, dJ, dK, fE, X, fF i
	var fG, fH, aL, aM, aN, aO, dL, dM, dN, dO, aP, dP, aQ, dQ, fI, Y i
	var fJ, fK, fL, bG, fM, Z, fN, fO, fP, bH, dR, fQ, aa, fR, fS, fT i
	var bI, ab, aR, fU, fV, fW, bJ, fX, aS, fY, dS, dT, aT, dU, dV, fZ i
	var ac, f0, bK, aU, dW, dX, dY, dZ, aV, f1, ad, f2, f3, f4, d0, f5 i
	var ae, f6, f7, f8, d1, f9, af, ga, gb, gc, aW, aX i
	var gd, d2, d3, bL, ge, d4, gf, gg, d5, gh, bM, d6, d7, aY, d8, d9 j
	var ea, bN, eb, ec, ed, gi, gj, gk, ee j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 756, 4))) = 1
	base.MemoryCopy(m, l0+192, l1, i(180))
	ef = *I(p.Add(a, v(u(l0))+276))
	if ef != 1 {
		goto B
	}
	l = l0 + 276
	ag = l0 + 196
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = ah
	s = *I(p.Add(a, v(u(l))+4))
	bO = *I(p.Add(a, v(u(l))+16))
	if bO != 0 {
		goto C
	}
	if s == 0 {
		goto D
	}
	if u(ah) <= u(s) {
		G = s
		goto b
	}
	*I(p.Add(a, v(u(l))+16)) = ah - s
	G = s
b:
	ei = *I(p.Add(a, v(u(l))+12))
	if ei != 0 {
		goto E
	}
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 4)))
	if 7 < u(ej) {
		goto F
	}
	bU = 64
G:
	*I(p.Add(a, v(u(l))+12)) = bU
E:
	bV = *I(p.Add(a, v(u(l))+8))
	if bV != 0 {
		a2 = bV
		goto H
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 4)))
	bX = 4
	if u(bX) < u(bW) {
		goto I
	}
	a1 = bX
J:
	bY = 8
	if u(a1) < u(bY) {
		goto K
	}
	bZ = bY
L:
	a2 = bZ
H:
	if u(a2) < u(G) {
		goto M
	}
	b0 = G
N:
	*I(p.Add(a, v(u(l))+8)) = b0
B:
	ai = *I(p.Add(a, v(u(l0))+328))
	gd = j(*U(p.Add(a, v(u(l0))+196)))
	d2 = j(1) << (uint(gd) % 64)
	if v(d2) < v(l2) {
		goto O
	}
	d3 = l2
P:
	aj = base.I32_wrap_i64(d3)
	if aj != 0 {
		goto Q
	}
	ak = 1
R:
	if u(ai) < u(ak) {
		goto S
	}
	e = ak
T:
	b1 = 3
	b2 = *I(p.Add(a, v(u(l0))+364))
	if b2 != 0 {
		goto U
	}
	b3 = 4
V:
	ek = *I(p.Add(a, v(u(l0))+212))
	if ek == 3 {
		goto W
	}
	al = b3
X:
	H = base.I32_div_u_s(e, al)
	am = 0
	if l5 == am {
		t = am
		w = am
		goto Y
	}
	el = *I(p.Add(a, v(u(l0))+308))
	if el != 0 {
		b8 = 0
		goto Z
	}
	if 4278255359 < u(e) {
		goto aa
	}
	b4 = 131072
	if u(e) < u(b4) {
		goto ab
	}
	b5 = 0
ac:
	b6 = i(u(e)>>8) + e + b5
	if b6 != 0 {
		b7 = b6
		goto ad
	}
aa:
	b7 = -72
ad:
	b8 = b7 + 1
Z:
	em = *I(p.Add(a, v(u(l0))+304))
	if em != 0 {
		goto ae
	}
	b9 = e + ak
af:
	t = b8
	w = b9
Y:
	ca = *I(p.Add(a, v(u(l0))+288))
	cb = *I(p.Add(a, v(u(l0))+276))
	if cb != 1 {
		a3 = am
		goto ag
	}
	en = base.I32_div_u_s(e, ca)
	a3 = en
ag:
	f = l0 + 196
	if 2197815295 < u(l3) {
		an = 1
		goto l
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2160, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2164, 4)))
	if 2080374784 < u(eo-ep) {
		an = 1
		goto l
	}
	eq = *I(p.Add(a, v(u(l0))+760))
	an = base.B2i32(eq == 0)
l:
	if ai != 0 {
		goto ah
	}
	a4 = 131072
ai:
	if u(a4) < u(aj) {
		goto aj
	}
	cc = aj
ak:
	if l2 == 0 {
		goto al
	}
	x = cc
am:
	a5 = *I(p.Add(a, v(u(l0))+736))
	cd = *I(p.Add(a, v(u(l0))+332))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	ce = 0
	if ao == 1 {
		a6 = ce
		goto m
	}
	if cd != 1 {
		goto an
	}
	if u(ao+-3) < 3 {
		a6 = ce
		goto m
	}
an:
	er = *I(p.Add(a, v(u(f))+4))
	a6 = i(4) << (uint(er) % 32)
m:
	cf = *I(p.Add(a, v(u(f))+8))
	es = *I(p.Add(a, v(u(f))+16))
	if es != 3 {
		a7 = 0
		goto ao
	}
	cg = *I(p.Add(a, u(f)))
	ch = 17
	if u(cg) < u(ch) {
		goto ap
	}
	ci = ch
aq:
	a7 = ci
ao:
	if 6 < u(ao) {
		goto ar
	}
	cj = 128
as:
	ck = 0
	if u(ao+-6) < 4294967293 {
		goto at
	}
	cl = i(j(i(1)<<(uint(cf)%32))+j(i(63))) & -64
au:
	if cd != 1 {
		goto av
	}
	cm = cl
aw:
	if a7 != 0 {
		goto ax
	}
	cn = 0
ay:
	co = 0
	if cb != 1 {
		cr = co
		cs = co
		goto az
	}
	a8 = *I(p.Add(a, v(u(l0))+280))
	et = *I(p.Add(a, v(u(l0))+284))
	cp = a8 - et
	if u(a8) < u(cp) {
		goto aA
	}
	cq = cp
aB:
	eu = base.I32_div_u_s(x, ca)
	cr = (eu*12 + 63) & -64
	cs = i(j(i(1)<<(uint(cq)%32)) + j(i(8)<<(uint(a8)%32)))
az:
	ev = base.I32_div_u_s(x, i(3))
	if b2 != 0 {
		goto aC
	}
	ct = 0
aD:
	if a5 != 0 {
		goto aE
	}
	cu = 18112
aF:
	cv = base.I32_div_u_s(x, al)
	cw = 3
	n = x + ct + t + w + cu + (i(j(a6+cj)+j(i(4)<<(uint(cf)%32))) + cm + cn) + cr + cs + cv*cw + (cv<<(uint(cw)%32)+63)&-64 + 32
	if u(n) <= 4294967176 {
		goto aG
	}
	return n
n:
	bR = ah - bQ
	bS = 6
	if u(bS) < u(bR) {
		goto aH
	}
	aZ = bS
aI:
	bT = 30
	if u(aZ) < u(bT) {
		goto aJ
	}
	a0 = bT
aK:
	*I(p.Add(a, v(u(l))+4)) = a0
	G = a0
	goto b
C:
	if s != 0 {
		G = s
		goto b
	}
	bQ = bO
	goto n
D:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 4)))
	eh = base.I32_div_u_s(eg, i(3))
	bP = 7 - eh
	*I(p.Add(a, v(u(l))+16)) = bP
	bQ = bP
	goto n
aH:
	aZ = bR
	goto aI
aJ:
	a0 = aZ
	goto aK
F:
	bU = 32
	goto G
I:
	a1 = bW
	goto J
K:
	bZ = a1
	goto L
M:
	b0 = a2
	goto N
O:
	d3 = d2
	goto P
Q:
	ak = aj
	goto R
S:
	e = ai
	goto T
U:
	b3 = b1
	goto V
W:
	al = b1
	goto X
ab:
	b5 = i(u(b4-e) >> 11)
	goto ac
ae:
	b9 = 0
	goto af
ah:
	a4 = ai
	goto ai
aj:
	cc = a4
	goto ak
al:
	x = 1
	goto am
ap:
	ci = cg
	goto aq
ar:
	cj = 149376
	goto as
at:
	cl = ck
	goto au
av:
	cm = ck
	goto aw
ax:
	cn = i(4) << (uint(a7) % 32)
	goto ay
aA:
	cq = 0
	goto aB
aG:
	if a5 != 0 {
		goto aL
	}
	ew = *I(p.Add(a, v(u(l0))+592))
	*I(p.Add(a, v(u(l0))+592)) = ew + 1
aL:
	cx = *I(p.Add(a, v(u(l0))+564))
	ap = *I(p.Add(a, v(u(l0))+560))
	ex = *I(p.Add(a, v(u(l0))+580))
	ey = *I(p.Add(a, v(u(l0))+572))
	if u(ex-ey) < u(n*3) {
		cy = 0
		goto aM
	}
	ez = *I(p.Add(a, v(u(l0))+592))
	cy = base.B2i32(128 < ez)
aM:
	c = l0 + 560
	if u(cx-ap) < u(n) {
		goto aN
	}
	if cy == 0 {
		goto aO
	}
aN:
	cz = -64
	if a5 != 0 {
		aX = cz
		goto a
	}
	eA = *I(p.Add(a, v(u(l0))+728))
	cA = *I(p.Add(a, v(u(l0))+724))
	base.MemoryFill(m, c, i(0), i(44))
	if ap == 0 {
		goto o
	}
	if cA == 0 {
		goto aP
	}
	m.T0[cA].(func(*base.Module, i, i))(m, eA, ap)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto c
	}
o:
	cB = *I(p.Add(a, v(u(l0))+720))
	if cB == 0 {
		goto aQ
	}
	eC = *I(p.Add(a, v(u(l0))+728))
	eD = m.T0[cB].(func(*base.Module, i, i) i)(m, eC, n)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto c
	}
	h = eD
aR:
	if h == 0 {
		aX = cz
		goto a
	}
	cC = 0
	*I(p.Add(a, v(u(l0))+600)) = cC
	*I(p.Add(a, v(u(l0))+576)) = h
	*I(p.Add(a, v(u(l0))+568)) = h
	*I(p.Add(a, v(u(l0))+560)) = h
	*J(p.Add(a, v(u(l0))+592)) = 0
	*B(p.Add(a, v(u(l0))+588)) = b(cC)
	*I(p.Add(a, v(u(l0))+572)) = h
	cD = h + n
	*I(p.Add(a, v(u(l0))+564)) = cD
	cE = cD & -64
	*I(p.Add(a, v(u(l0))+584)) = cE
	*I(p.Add(a, v(u(l0))+580)) = cE
	if 4595 < u(n) {
		goto aS
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2152, 4))) = 0
	eH = 1
	*B(p.Add(a, v(u(l0))+588)) = b(eH)
	return -64
aC:
	ct = ((i(u(x)>>10)+ev)<<4 + 95) & -64
	goto aD
aE:
	cu = 21912
	goto aF
a:
	return aX
d:
	bL = 0
	*J(p.Add(a, v(u(l0))+616)) = bL
	ge = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2344, 8))) = ge
	d4 = l2 + 1
	*J(p.Add(a, v(u(l0))+608)) = d4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+624)), 0, 8))) = bL
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(l0+220)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+2368)), 0, 4))) = eO
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(l0+212)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2360)), 0, 8))) = gf
	gg = *J(p.Add(a, base.MemoryEA(m, v(u(l0+204)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2352)), 0, 8))) = gg
	eP = *I(p.Add(a, v(u(l0))+352))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2376, 4))) = base.B2i32(eP == 1)
	if d4 != bL {
		goto aT
	}
	*I(p.Add(a, v(u(l0))+224)) = 0
aT:
	d = l0 + 2160
	*I(p.Add(a, v(u(l0))+604)) = e
	base.MemoryFill(m, l0+632, i(0), i(88))
	*J(p.Add(a, v(u(l0))+664)) = 7046029288634856825
	*J(p.Add(a, v(u(l0))+648)) = -4417276706812531889
	*J(p.Add(a, v(u(l0))+640)) = 6983438078262162902
	d5 = 0
	*J(p.Add(a, v(u(l0))+552)) = d5
	*I(p.Add(a, u(l0))) = 1
	K = *I(p.Add(a, v(u(l0))+2152))
	cG = 0
	gh = *J(p.Add(a, base.MemoryEA(m, 0, 14722420, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 4584, 8))) = gh
	eQ = *I(p.Add(a, base.MemoryEA(m, 0, 14722428, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+i(k[72]))), 0, 4))) = eQ
	*I(p.Add(a, v(u(K))+v(k[73]))) = cG
	*J(p.Add(a, v(u(K))+v(k[74]))) = d5
	*I(p.Add(a, v(u(K))+1028)) = cG
	cH = *I(p.Add(a, v(u(l0))+332))
	cI = *I(p.Add(a, v(u(f))+24))
	cJ = 0
	if cI == 1 {
		bc = cJ
		goto p
	}
	if cH != 1 {
		goto aU
	}
	if u(cI+-3) < 3 {
		bc = cJ
		goto p
	}
aU:
	eR = *I(p.Add(a, v(u(f))+4))
	bc = i(4) << (uint(eR) % 32)
p:
	eS = *I(p.Add(a, v(u(f))+16))
	if eS != 3 {
		as = 0
		goto aV
	}
	cK = *I(p.Add(a, u(f)))
	cL = 17
	if u(cK) < u(cL) {
		goto aW
	}
	cM = cL
aX:
	as = cM
aV:
	cN = *I(p.Add(a, v(u(f))+8))
	if bb != 0 {
		goto aY
	}
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	eV = *I(p.Add(a, u(d)))
	r = eT
	cQ = eU
	cR = eV
aZ:
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 220, 4))) = L
	*I(p.Add(a, v(u(d))+32)) = as
	*I(p.Add(a, v(u(d))+180)) = L
	*I(p.Add(a, v(u(d))+140)) = L
	*I(p.Add(a, v(u(d))+24)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	be = cR - cQ
	*I(p.Add(a, v(u(d))+16)) = be
	*I(p.Add(a, v(u(d))+28)) = be
	*I(p.Add(a, v(u(d))+12)) = be
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if eW == L {
		goto a0
	}
	at = r
a1:
	bf = i(j(at) + j(i(4)<<(uint(cN)%32)))
	bg = *I(p.Add(a, v(u(c))+20))
	if u(bf) <= u(bg) {
		goto a2
	}
	eX = 1
	*B(p.Add(a, v(u(c))+28)) = b(eX)
	au = at
	cV = 0
a3:
	*I(p.Add(a, v(u(d))+92)) = cV
	bh = au + bc
	if u(bh) <= u(bg) {
		goto a4
	}
	eY = 1
	*B(p.Add(a, v(u(c))+28)) = b(eY)
	cW = 0
	av = au
a5:
	*I(p.Add(a, v(u(d))+100)) = cW
	cX = 0
	if as != 0 {
		goto a6
	}
	cY = cX
a7:
	bj = av + cY
	if u(bj) <= u(bg) {
		goto a8
	}
	eZ = 1
	*B(p.Add(a, v(u(c))+28)) = b(eZ)
	y = av
	bk = cX
q:
	*I(p.Add(a, v(u(d))+96)) = bk
	e0 = i(*B(p.Add(a, v(u(c))+28)))
	if e0 != 0 {
		bv = -64
		goto a9
	}
	if l4 != 0 {
		bl = y
		goto r
	}
	aw = *I(p.Add(a, v(u(c))+16))
	if u(y) <= u(aw) {
		O = y
		c0 = aw
		goto ba
	}
	cZ = y - aw
	if cZ == 0 {
		goto bb
	}
	base.MemoryFill(m, aw, i(0), cZ)
bb:
	e1 = *I(p.Add(a, v(u(c))+12))
	e2 = *I(p.Add(a, v(u(c))+16))
	O = e1
	c0 = e2
ba:
	if u(O) <= u(c0) {
		bl = O
		goto r
	}
	*I(p.Add(a, v(u(c))+16)) = O
	bl = O
r:
	if cH != 1 {
		goto s
	}
	e3 = *I(p.Add(a, v(u(f))+24))
	if u(e3+-6) < 4294967293 {
		goto s
	}
	bm = i(j(i(1)<<(uint(cN)%32))+j(i(63))) & -64
	e4 = *I(p.Add(a, v(u(c))+36))
	if e4 != 0 {
		c4 = bl
		goto bc
	}
	bn = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+16)) = bn
	c1 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+24)) = c1 & -64
	c2 = 0
	c3 = (c2 - bn) & 63
	P = bn + c3
	if u(c1) < u(P) {
		ax = c2
		goto e
	}
	*I(p.Add(a, v(u(c))+12)) = P
	*I(p.Add(a, v(u(c))+8)) = P
	if c3 == 0 {
		goto bd
	}
	*I(p.Add(a, v(u(c))+16)) = P
bd:
	*I(p.Add(a, v(u(c))+36)) = 1
	c4 = P
bc:
	e5 = *I(p.Add(a, v(u(c))+20))
	q = e5 - bm
	if u(c4) <= u(q) {
		goto be
	}
	e6 = 1
	*B(p.Add(a, v(u(c))+28)) = b(e6)
	ax = 0
e:
	*I(p.Add(a, v(u(d))+40)) = ax
	bM = *J(p.Add(a, v(u(d))+80))
	d6 = 15
	d7 = 40
	aY = -6939452855193903323
	d8 = (base.I64_rotl(bM, d6) ^ base.I64_rotl(bM, d7) ^ bM) * aY
	d9 = 35
	ea = (j(v(d8)>>(uint(d9)%64)) + 8 ^ d8) * aY
	bN = j(*U(p.Add(a, v(u(d))+88)))
	eb = (bN<<(uint(d6)%64) ^ base.I64_rotl(bN, d7) ^ bN) * aY
	ec = (j(v(eb)>>(uint(d9)%64)) + 4 ^ eb) * aY
	*J(p.Add(a, v(u(d))+80)) = ea ^ j(v(ea^ec)>>28) ^ ec
	e8 = *I(p.Add(a, v(u(f))+8))
	c7 = *I(p.Add(a, v(u(f))+12))
	c8 = 4
	if u(c8) < u(c7) {
		goto bf
	}
	bp = c8
bg:
	c9 = 6
	if u(bp) < u(c9) {
		goto bh
	}
	da = c9
bi:
	*I(p.Add(a, v(u(d))+36)) = e8 - da
s:
	e9 = *I(p.Add(a, v(u(f))+24))
	if u(e9) < 7 {
		goto bj
	}
	db = *I(p.Add(a, v(u(c))+36))
	if 1 < u(db) {
		goto bk
	}
	if db != 0 {
		goto t
	}
	ay = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+16)) = ay
	dc = *I(p.Add(a, v(u(c))+4))
	dd = dc & -64
	*I(p.Add(a, v(u(c))+24)) = dd
	de = 0
	df = (de - ay) & 63
	az = ay + df
	if u(dc) < u(az) {
		goto bl
	}
	*I(p.Add(a, v(u(c))+12)) = az
	*I(p.Add(a, v(u(c))+8)) = az
	if df == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+16)) = az
t:
	*I(p.Add(a, v(u(c))+36)) = 2
bk:
	dg = *I(p.Add(a, v(u(c))+20))
	z = dg + -1024
	A = *I(p.Add(a, v(u(c))+12))
	if u(A) <= u(z) {
		goto bm
	}
	fa = 1
	*B(p.Add(a, v(u(c))+28)) = b(fa)
	dh = 0
	bq = dg
bn:
	*I(p.Add(a, v(u(d))+112)) = dh
	C = bq + -192
	if u(A) <= u(C) {
		goto bo
	}
	fc = 1
	*B(p.Add(a, v(u(c))+28)) = b(fc)
	br = bq
	di = 0
bp:
	*I(p.Add(a, v(u(d))+116)) = di
	D = br + -256
	if u(A) <= u(D) {
		goto bq
	}
	fe = 1
	*B(p.Add(a, v(u(c))+28)) = b(fe)
	bs = br
	dj = 0
br:
	*I(p.Add(a, v(u(d))+120)) = dj
	E = bs + -128
	if u(A) <= u(E) {
		goto bs
	}
	fg = 1
	*B(p.Add(a, v(u(c))+28)) = b(fg)
	bt = bs
	dk = 0
bt:
	*I(p.Add(a, v(u(d))+124)) = dk
	F = bt + -32832
	if u(A) <= u(F) {
		goto bu
	}
	fi = 1
	*B(p.Add(a, v(u(c))+28)) = b(fi)
	dl = bt
	dm = 0
bv:
	*I(p.Add(a, v(u(d))+128)) = dm
	Q = dl + -114816
	if u(A) <= u(Q) {
		goto bw
	}
	fk = 1
	*B(p.Add(a, v(u(c))+28)) = b(fk)
	bu = 0
u:
	*I(p.Add(a, v(u(d))+132)) = bu
bj:
	gi = *J(p.Add(a, u(f)))
	*J(p.Add(a, v(u(d))+184)) = gi
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(l0+220)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+2368)), 0, 4))) = fm
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(l0+212)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2360)), 0, 8))) = gj
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(l0+204)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2352)), 0, 8))) = gk
	fn = i(*B(p.Add(a, v(u(c))+28)))
	if fn != 0 {
		goto bx
	}
	dn = 0
by:
	bv = dn
a9:
	if 4294967176 < u(bv) {
		aX = bv
		goto a
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if 1 < u(bw) {
		aB = bw
		goto bz
	}
	if bw != 0 {
		goto v
	}
	bx = *I(p.Add(a, v(u(l0))+568))
	*I(p.Add(a, v(u(l0))+576)) = bx
	do = *I(p.Add(a, v(u(l0))+564))
	*I(p.Add(a, v(u(l0))+584)) = do & -64
	by = 0
	dp = (by - bx) & 63
	aA = bx + dp
	if u(do) < u(aA) {
		S = by
		aC = by
		goto f
	}
	*I(p.Add(a, v(u(l0))+572)) = aA
	*I(p.Add(a, v(u(l0))+568)) = aA
	if dp == 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+576)) = aA
v:
	dq = 2
	*I(p.Add(a, u(o))) = dq
	aB = dq
bz:
	dr = 0
	ds = (H<<3 + 63) & -64
	if ds == dr {
		S = aB
		aC = dr
		goto f
	}
	fo = *I(p.Add(a, v(u(l0))+580))
	R = fo - ds
	fp = *I(p.Add(a, v(u(l0))+572))
	if u(fp) <= u(R) {
		goto bA
	}
	fq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(fq)
	S = aB
	aC = 0
f:
	*I(p.Add(a, v(u(l0))+764)) = aC
	fs = *I(p.Add(a, v(u(l0))+276))
	if fs != 1 {
		aI = S
		goto bB
	}
	ft = *I(p.Add(a, v(u(l0))+280))
	bz = i(8) << (uint(ft) % 32)
	if 1 < u(S) {
		goto bC
	}
	bA = *I(p.Add(a, v(u(l0))+568))
	*I(p.Add(a, v(u(l0))+576)) = bA
	dt = *I(p.Add(a, v(u(l0))+564))
	*I(p.Add(a, v(u(l0))+584)) = dt & -64
	du = 0
	dv = (du - bA) & 63
	aD = bA + dv
	if u(dt) < u(aD) {
		V = du
		goto g
	}
	*I(p.Add(a, v(u(l0))+572)) = aD
	*I(p.Add(a, v(u(l0))+568)) = aD
	if dv == 0 {
		goto bD
	}
	*I(p.Add(a, v(u(l0))+576)) = aD
bD:
	*I(p.Add(a, u(o))) = 2
bC:
	dw = 0
	dx = i(j(bz)+j(i(63))) & -64
	if dx == dw {
		V = dw
		goto g
	}
	fu = *I(p.Add(a, v(u(l0))+580))
	T = fu - dx
	fv = *I(p.Add(a, v(u(l0))+572))
	if u(fv) <= u(T) {
		goto bE
	}
	fw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(fw)
	V = 0
g:
	*I(p.Add(a, v(u(l0))+832)) = V
	if bz == 0 {
		goto bF
	}
	base.MemoryFill(m, V, i(0), bz)
bF:
	bB = *I(p.Add(a, v(u(l0))+596))
	if 1 < u(bB) {
		aF = bB
		goto bG
	}
	if bB != 0 {
		goto w
	}
	bC = *I(p.Add(a, v(u(l0))+568))
	*I(p.Add(a, v(u(l0))+576)) = bC
	dy = *I(p.Add(a, v(u(l0))+564))
	*I(p.Add(a, v(u(l0))+584)) = dy & -64
	bD = 0
	dz = (bD - bC) & 63
	aE = bC + dz
	if u(dy) < u(aE) {
		aG = bD
		aH = bD
		goto h
	}
	*I(p.Add(a, v(u(l0))+572)) = aE
	*I(p.Add(a, v(u(l0))+568)) = aE
	if dz == 0 {
		goto w
	}
	*I(p.Add(a, v(u(l0))+576)) = aE
w:
	dA = 2
	*I(p.Add(a, u(o))) = dA
	aF = dA
bG:
	dB = 0
	dC = (a3*12 + 63) & -64
	if dC == dB {
		aG = aF
		aH = dB
		goto h
	}
	fy = *I(p.Add(a, v(u(l0))+580))
	W = fy - dC
	fz = *I(p.Add(a, v(u(l0))+572))
	if u(fz) <= u(W) {
		goto bH
	}
	fA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(fA)
	aG = aF
	aH = 0
h:
	*I(p.Add(a, v(u(l0))+2128)) = a3
	*I(p.Add(a, v(u(l0))+2124)) = aH
	*J(p.Add(a, v(u(l0))+820)) = 8589934594
	dD = 1555618
	*I(p.Add(a, v(u(l0))+816)) = dD
	*I(p.Add(a, v(u(l0))+812)) = dD
	dE = 0
	*I(p.Add(a, v(u(l0))+836)) = dE
	*I(p.Add(a, v(u(l0))+828)) = dE
	*I(p.Add(a, v(u(l0))+808)) = 1555620
	aI = aG
bB:
	fC = *I(p.Add(a, v(u(l0))+364))
	if fC == 0 {
		aN = aI
		goto bI
	}
	fD = base.I32_div_u_s(e, i(3))
	dF = i(u(e)>>10) + fD + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3796, 4))) = dF
	if 1 < u(aI) {
		aK = aI
		goto bJ
	}
	bE = *I(p.Add(a, v(u(l0))+568))
	*I(p.Add(a, v(u(l0))+576)) = bE
	dG = *I(p.Add(a, v(u(l0))+564))
	*I(p.Add(a, v(u(l0))+584)) = dG & -64
	bF = 0
	dH = (bF - bE) & 63
	aJ = bE + dH
	if u(dG) < u(aJ) {
		aL = bF
		aM = bF
		goto i
	}
	*I(p.Add(a, v(u(l0))+572)) = aJ
	*I(p.Add(a, v(u(l0))+568)) = aJ
	if dH == 0 {
		goto bK
	}
	*I(p.Add(a, v(u(l0))+576)) = aJ
bK:
	dI = 2
	*I(p.Add(a, u(o))) = dI
	aK = dI
bJ:
	dJ = 0
	dK = (dF<<4 + 63) & -64
	if dK == dJ {
		aL = aK
		aM = dJ
		goto i
	}
	fE = *I(p.Add(a, v(u(l0))+580))
	X = fE - dK
	fF = *I(p.Add(a, v(u(l0))+572))
	if u(fF) <= u(X) {
		goto bL
	}
	fG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(fG)
	aL = aK
	aM = 0
i:
	*I(p.Add(a, v(u(l0))+3792)) = aM
	aN = aL
bI:
	if 2 < u(aN) {
		aQ = aN
		goto bM
	}
	if aN != 0 {
		goto x
	}
	aO = *I(p.Add(a, v(u(l0))+568))
	*I(p.Add(a, v(u(l0))+576)) = aO
	dL = *I(p.Add(a, v(u(l0))+564))
	dM = dL & -64
	*I(p.Add(a, v(u(l0))+584)) = dM
	dN = 0
	dO = (dN - aO) & 63
	aP = aO + dO
	if u(dL) < u(aP) {
		goto bN
	}
	*I(p.Add(a, v(u(l0))+572)) = aP
	*I(p.Add(a, v(u(l0))+568)) = aP
	if dO == 0 {
		goto x
	}
	*I(p.Add(a, v(u(l0))+576)) = aP
x:
	dP = 3
	*I(p.Add(a, u(o))) = dP
	aQ = dP
bM:
	dQ = 0
	if e == -32 {
		bG = dQ
		goto y
	}
	fI = *I(p.Add(a, v(u(l0))+580))
	Y = fI - e + -32
	fJ = *I(p.Add(a, v(u(l0))+572))
	if u(fJ) <= u(Y) {
		goto bO
	}
	fK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(fK)
	bG = 0
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2400, 4))) = w
	*I(p.Add(a, v(u(l0))+2392)) = l5
	*I(p.Add(a, v(u(l0))+796)) = e
	*I(p.Add(a, v(u(l0))+772)) = bG
	if w == 0 {
		bH = dQ
		goto z
	}
	fM = *I(p.Add(a, v(u(l0))+580))
	Z = fM - w
	fN = *I(p.Add(a, v(u(l0))+572))
	if u(fN) <= u(Z) {
		goto bP
	}
	fO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(fO)
	bH = 0
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2420, 4))) = t
	*I(p.Add(a, v(u(l0))+2396)) = bH
	dR = 0
	if t == dR {
		ab = aQ
		aR = dR
		goto j
	}
	fQ = *I(p.Add(a, v(u(l0))+580))
	aa = fQ - t
	fR = *I(p.Add(a, v(u(l0))+572))
	if u(fR) <= u(aa) {
		goto bQ
	}
	fS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(fS)
	ab = aQ
	aR = 0
j:
	*I(p.Add(a, v(u(l0))+2416)) = aR
	fU = *I(p.Add(a, v(u(l0))+276))
	if fU != 1 {
		bK = ab
		goto bR
	}
	fV = *I(p.Add(a, v(u(l0))+280))
	fW = *I(p.Add(a, v(u(l0))+284))
	bJ = i(1) << (uint(fV-fW) % 32)
	if u(ab) < 3 {
		goto bS
	}
	fX = *I(p.Add(a, v(u(l0))+576))
	dV = fX
bT:
	fZ = *I(p.Add(a, v(u(l0))+580))
	ac = fZ - bJ
	if u(dV) <= u(ac) {
		goto bU
	}
	*I(p.Add(a, v(u(l0))+576)) = ac
bU:
	*I(p.Add(a, v(u(l0))+840)) = ac
	*I(p.Add(a, v(u(l0))+580)) = ac
	if bJ == 0 {
		goto bV
	}
	base.MemoryFill(m, ac, i(0), bJ)
bV:
	f0 = *I(p.Add(a, v(u(l0))+596))
	bK = f0
bR:
	ee = 0
	*J(p.Add(a, v(u(l0))+2132)) = ee
	*I(p.Add(a, v(u(l0))+792)) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+2148)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2140)), 0, 8))) = ee
	if 2 < u(bK) {
		goto bW
	}
	if bK != 0 {
		goto A
	}
	aU = *I(p.Add(a, v(u(l0))+568))
	*I(p.Add(a, v(u(l0))+576)) = aU
	dW = *I(p.Add(a, v(u(l0))+564))
	dX = dW & -64
	*I(p.Add(a, v(u(l0))+584)) = dX
	dY = 0
	dZ = (dY - aU) & 63
	aV = aU + dZ
	if u(dW) < u(aV) {
		goto bX
	}
	*I(p.Add(a, v(u(l0))+572)) = aV
	*I(p.Add(a, v(u(l0))+568)) = aV
	if dZ == 0 {
		goto A
	}
	*I(p.Add(a, v(u(l0))+576)) = aV
A:
	*I(p.Add(a, u(o))) = 3
bW:
	if u(e) < u(al) {
		goto bY
	}
	f1 = *I(p.Add(a, v(u(l0))+580))
	ad = f1 - H
	f2 = *I(p.Add(a, v(u(l0))+572))
	if u(f2) <= u(ad) {
		goto bZ
	}
	f3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(f3)
	d0 = 0
b0:
	*I(p.Add(a, v(u(l0))+780)) = d0
	f5 = *I(p.Add(a, v(u(l0))+580))
	ae = f5 - H
	f6 = *I(p.Add(a, v(u(l0))+572))
	if u(f6) <= u(ae) {
		goto b1
	}
	f7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(f7)
	d1 = 0
b2:
	*I(p.Add(a, v(u(l0))+784)) = d1
	f9 = *I(p.Add(a, v(u(l0))+580))
	af = f9 - H
	ga = *I(p.Add(a, v(u(l0))+572))
	if u(ga) <= u(af) {
		goto b3
	}
	gb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(gb)
	aW = 0
k:
	*I(p.Add(a, v(u(l0))+760)) = 1
	*I(p.Add(a, v(u(l0))+788)) = aW
	aX = 0
	goto a
aO:
	eL = 0
	*B(p.Add(a, v(u(l0))+588)) = b(eL)
	*I(p.Add(a, v(u(l0))+580)) = cx & -64
	eM = *I(p.Add(a, v(u(l0))+568))
	*I(p.Add(a, v(u(l0))+572)) = eM
	cF = l0 + 588
	ba = l0 + 596
	eN = *I(p.Add(a, v(u(l0))+596))
	if u(eN) < 2 {
		o = ba
		bb = an
		g = cF
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4))) = 1
	o = ba
	bb = an
	g = cF
	goto d
aP:
	Fn9058(m, ap)
	a = m.M
	goto o
c:
	return 0
aQ:
	eF = Fn9055(m, n)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto c
	}
	h = eF
	goto aR
aS:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2152, 4))) = h
	aq = h + 4596
	*I(p.Add(a, v(u(l0))+576)) = aq
	*I(p.Add(a, v(u(l0))+572)) = aq
	*I(p.Add(a, v(u(l0))+568)) = aq
	if !(9191 < u(n)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2156, 4))) = 0
		eI = 1
		*B(p.Add(a, v(u(l0))+588)) = b(eI)
		return -64
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2156, 4))) = aq
	ar = h + 9192
	*I(p.Add(a, v(u(l0))+576)) = ar
	*I(p.Add(a, v(u(l0))+572)) = ar
	*I(p.Add(a, v(u(l0))+568)) = ar
	if !(18111 < u(n)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2384, 4))) = 0
		eJ = 1
		*B(p.Add(a, v(u(l0))+588)) = b(eJ)
		return -64
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2388, 4))) = 8920
	*I(p.Add(a, v(u(l0))+2384)) = ar
	eK = 0
	*B(p.Add(a, v(u(l0))+588)) = b(eK)
	a9 = h + 18112
	*I(p.Add(a, v(u(l0))+576)) = a9
	*I(p.Add(a, v(u(l0))+568)) = a9
	*I(p.Add(a, v(u(l0))+572)) = a9
	o = l0 + 596
	bb = 1
	g = l0 + 588
	goto d
aW:
	cM = cK
	goto aX
aY:
	bd = 1555618
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = bd
	*I(p.Add(a, v(u(d))+4)) = bd
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	cO = 1555620
	*I(p.Add(a, u(d))) = cO
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = cP
	r = cP
	cQ = bd
	cR = cO
	goto aZ
a4:
	*I(p.Add(a, v(u(c))+12)) = bh
	cW = au
	av = bh
	goto a5
b4:
	bi = 0
	*I(p.Add(a, v(u(d))+100)) = bi
	*I(p.Add(a, v(u(d))+92)) = bi
	*I(p.Add(a, v(u(c))+24)) = cT
	*I(p.Add(a, v(u(c))+16)) = r
	y = r
	bk = bi
	goto q
a0:
	*I(p.Add(a, v(u(c))+16)) = r
	cS = *I(p.Add(a, v(u(c))+4))
	cT = cS & -64
	*I(p.Add(a, v(u(c))+24)) = cT
	cU = (0 - r) & 63
	N = r + cU
	if u(cS) < u(N) {
		goto b4
	}
	*I(p.Add(a, v(u(c))+12)) = N
	*I(p.Add(a, v(u(c))+8)) = N
	if cU == 0 {
		goto b5
	}
	*I(p.Add(a, v(u(c))+16)) = N
b5:
	*I(p.Add(a, v(u(c))+36)) = 1
	at = N
	goto a1
a2:
	*I(p.Add(a, v(u(c))+12)) = bf
	au = bf
	cV = at
	goto a3
a8:
	*I(p.Add(a, v(u(c))+12)) = bj
	y = bj
	bk = av
	goto q
a6:
	cY = i(4) << (uint(as) % 32)
	goto a7
be:
	e7 = *I(p.Add(a, v(u(c))+16))
	if u(e7) <= u(q) {
		goto b6
	}
	*I(p.Add(a, v(u(c))+16)) = q
b6:
	*I(p.Add(a, v(u(c))+20)) = q
	c5 = *I(p.Add(a, v(u(c))+24))
	if u(c5) <= u(q) {
		ax = q
		goto e
	}
	c6 = c5 - q
	if u(c6) < u(bm) {
		goto b7
	}
	bo = bm
b8:
	if bo == 0 {
		goto b9
	}
	base.MemoryFill(m, q, i(0), bo)
b9:
	*I(p.Add(a, v(u(c))+24)) = q
	ax = q
	goto e
b7:
	bo = c6
	goto b8
bf:
	bp = c7
	goto bg
bh:
	da = bp
	goto bi
bl:
	*I(p.Add(a, v(u(d))+128)) = 0
	ed = 0
	*J(p.Add(a, v(u(d))+120)) = ed
	*J(p.Add(a, v(u(d))+112)) = ed
	*I(p.Add(a, v(u(c))+24)) = dd
	*I(p.Add(a, v(u(c))+16)) = ay
	bu = de
	goto u
bm:
	fb = *I(p.Add(a, v(u(c))+16))
	if u(fb) <= u(z) {
		goto ca
	}
	*I(p.Add(a, v(u(c))+16)) = z
ca:
	*I(p.Add(a, v(u(c))+20)) = z
	dh = z
	bq = z
	goto bn
bo:
	fd = *I(p.Add(a, v(u(c))+16))
	if u(fd) <= u(C) {
		goto cb
	}
	*I(p.Add(a, v(u(c))+16)) = C
cb:
	*I(p.Add(a, v(u(c))+20)) = C
	br = C
	di = C
	goto bp
bq:
	ff = *I(p.Add(a, v(u(c))+16))
	if u(ff) <= u(D) {
		goto cc
	}
	*I(p.Add(a, v(u(c))+16)) = D
cc:
	*I(p.Add(a, v(u(c))+20)) = D
	bs = D
	dj = D
	goto br
bs:
	fh = *I(p.Add(a, v(u(c))+16))
	if u(fh) <= u(E) {
		goto cd
	}
	*I(p.Add(a, v(u(c))+16)) = E
cd:
	*I(p.Add(a, v(u(c))+20)) = E
	bt = E
	dk = E
	goto bt
bu:
	fj = *I(p.Add(a, v(u(c))+16))
	if u(fj) <= u(F) {
		goto ce
	}
	*I(p.Add(a, v(u(c))+16)) = F
ce:
	*I(p.Add(a, v(u(c))+20)) = F
	dl = F
	dm = F
	goto bv
bw:
	fl = *I(p.Add(a, v(u(c))+16))
	if u(fl) <= u(Q) {
		goto cf
	}
	*I(p.Add(a, v(u(c))+16)) = Q
cf:
	*I(p.Add(a, v(u(c))+20)) = Q
	bu = Q
	goto u
bx:
	dn = -64
	goto by
bA:
	fr = *I(p.Add(a, v(u(l0))+576))
	if u(fr) <= u(R) {
		goto cg
	}
	*I(p.Add(a, v(u(l0))+576)) = R
cg:
	*I(p.Add(a, v(u(l0))+580)) = R
	S = aB
	aC = R
	goto f
bE:
	fx = *I(p.Add(a, v(u(l0))+576))
	if u(fx) <= u(T) {
		goto ch
	}
	*I(p.Add(a, v(u(l0))+576)) = T
ch:
	*I(p.Add(a, v(u(l0))+580)) = T
	V = T
	goto g
bH:
	fB = *I(p.Add(a, v(u(l0))+576))
	if u(fB) <= u(W) {
		goto ci
	}
	*I(p.Add(a, v(u(l0))+576)) = W
ci:
	*I(p.Add(a, v(u(l0))+580)) = W
	aG = aF
	aH = W
	goto h
bL:
	fH = *I(p.Add(a, v(u(l0))+576))
	if u(fH) <= u(X) {
		goto cj
	}
	*I(p.Add(a, v(u(l0))+576)) = X
cj:
	*I(p.Add(a, v(u(l0))+580)) = X
	aL = aK
	aM = X
	goto i
bN:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2400, 4))) = w
	*I(p.Add(a, v(u(l0))+2392)) = l5
	*I(p.Add(a, v(u(l0))+796)) = e
	bI = 0
	*I(p.Add(a, v(u(l0))+772)) = bI
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2420, 4))) = t
	*I(p.Add(a, v(u(l0))+2396)) = bI
	*I(p.Add(a, v(u(l0))+584)) = dM
	*I(p.Add(a, v(u(l0))+576)) = aO
	ab = dN
	aR = bI
	goto j
bO:
	fL = *I(p.Add(a, v(u(l0))+576))
	if u(fL) <= u(Y) {
		goto ck
	}
	*I(p.Add(a, v(u(l0))+576)) = Y
ck:
	*I(p.Add(a, v(u(l0))+580)) = Y
	bG = Y
	goto y
bP:
	fP = *I(p.Add(a, v(u(l0))+576))
	if u(fP) <= u(Z) {
		goto cl
	}
	*I(p.Add(a, v(u(l0))+576)) = Z
cl:
	*I(p.Add(a, v(u(l0))+580)) = Z
	bH = Z
	goto z
bQ:
	fT = *I(p.Add(a, v(u(l0))+576))
	if u(fT) <= u(aa) {
		goto cm
	}
	*I(p.Add(a, v(u(l0))+576)) = aa
cm:
	*I(p.Add(a, v(u(l0))+580)) = aa
	ab = aQ
	aR = aa
	goto j
bS:
	aS = *I(p.Add(a, v(u(l0))+568))
	*I(p.Add(a, v(u(l0))+576)) = aS
	fY = *I(p.Add(a, v(u(l0))+564))
	*I(p.Add(a, v(u(l0))+584)) = fY & -64
	dS = 0
	dT = (dS - aS) & 63
	aT = aS + dT
	*I(p.Add(a, v(u(l0))+572)) = aT
	*I(p.Add(a, v(u(l0))+568)) = aT
	if dT == dS {
		dU = aS
		goto cn
	}
	*I(p.Add(a, v(u(l0))+576)) = aT
	dU = aT
cn:
	*I(p.Add(a, u(o))) = 3
	dV = dU
	goto bT
b3:
	gc = *I(p.Add(a, v(u(l0))+576))
	if u(gc) <= u(af) {
		goto co
	}
	*I(p.Add(a, v(u(l0))+576)) = af
co:
	*I(p.Add(a, v(u(l0))+580)) = af
	aW = af
	goto k
bY:
	*J(p.Add(a, v(u(l0))+780)) = 0
	aW = 0
	goto k
bX:
	*I(p.Add(a, v(u(l0))+584)) = dX
	*I(p.Add(a, v(u(l0))+576)) = aU
	*J(p.Add(a, v(u(l0))+780)) = 0
	aW = dY
	goto k
bZ:
	f4 = *I(p.Add(a, v(u(l0))+576))
	if u(f4) <= u(ad) {
		goto cp
	}
	*I(p.Add(a, v(u(l0))+576)) = ad
cp:
	*I(p.Add(a, v(u(l0))+580)) = ad
	d0 = ad
	goto b0
b1:
	f8 = *I(p.Add(a, v(u(l0))+576))
	if u(f8) <= u(ae) {
		goto cq
	}
	*I(p.Add(a, v(u(l0))+576)) = ae
cq:
	*I(p.Add(a, v(u(l0))+580)) = ae
	d1 = ae
	goto b2
}
func Fn65830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b7, b8, dd, gR, de, df, gS, Y, b9, bx, dg, dh, gT, ca, by, gU i
	var gV, di, dj, gW, dk, dl, c, d, gX, f, r, s, aZ, e, bz, a0 i
	var k, a1, g, cb, cc, F, a2, n, bA, cd, gY, bB, dm, dn, G, do i
	var K, Z, bC, a3, gZ, dp, ce, g0, g1, x, a4, cf, dq, bD, dr, ds i
	var dt, aa, du, dv, dw, dx, dy, a5, ab, g2, g3, dz, cg, ac, g4, g5 i
	var dA, L, bE, dB, dC, dD, dE, dF, ad, dG, dH, dI, dJ, dK, a6, ae i
	var g6, g7, dL, ch, af, g8, g9, dM, ci, cj, a7, N, O, dN, a8, ha i
	var dO, ag, ah, dP, dQ, dR, dS, dT, dU, ai, aj, dV, dW, dX, ck, dY i
	var dZ, cl, d0, cm, hb, hc, cn, hd, ak, d1, d2, co, he, d3, a9, d4 i
	var y, ba, cp, d5, bF, d6, d7, d8, al, d9, ea, eb, ec, ed, bb, am i
	var hf, hg, ee, cq, an, hh, hi, ef, P, bG, eg, eh, ei, ej, ek, ao i
	var el, em, en, eo, ep, bc, ap, hj, hk, eq, cr, aq, hl, hm, er, cs i
	var es, et, ct, cu, eu, bH, ar, cv, hn, ho, ev, hp, ew, bd, hq, hr i
	var ex, Q, hs, ey, be, z, bf, cw, ez, bI, eA, eB, eC, as, eD, eE i
	var eF, eG, eH, bg, at, ht, hu, eI, cx, au, hv, hw, eJ, R, bJ, eK i
	var eL, eM, eN, eO, av, eP, eQ, eR, eS, eT, bh, aw, hx, hy, eU, cy i
	var ax, hz, hA, eV, cz, eW, cA, bK, cB, cC, ay, bL, cD, hB, hC, eX i
	var eY, A, bi, cE, eZ, bM, e0, e1, e2, az, e3, e4, e5, e6, e7, bj i
	var aA, hD, hE, e8, cF, aB, hF, hG, e9, S, bN, fa, fb, fc, fd, fe i
	var aC, ff, fg, fh, fi, fj, bk, aD, hH, hI, fk, cG, aE, hJ, hK, fl i
	var cH, fm, fn, cI, cJ, fo, bO, aF, cK, hL, hM, fp, t, o, w, T i
	var U, fq, bl, hN, fr, aG, aH, fs, ft, fu, fv, fw, fx, aI, aJ, fy i
	var fz, fA, cL, fB, cM, cN, hO, fC, fD, hP, cO, hQ, aK, cP, bm, C i
	var V, W, fE, bn, hR, fF, aL, aM, fG, fH, fI, fJ, fK, fL, aN, aO i
	var fM, fN, fO, cQ, fP, cR, cS, hS, fQ, fR, hT, cT, hU, aP, cU, bP i
	var cV, cW, cX, cY, cZ, hV, bo, bQ, bp, bR, bS, bq, fS, D, c0, aQ i
	var fT, fU, fV, fW, fX, hW, fY, fZ, hX, bT, bU, l, c1, f0, c2, aR i
	var c3, bV, c4, bW, br, hY, f1, c5, hZ, h0, f2, E, bs, c6, f3, bX i
	var f4, f5, f6, aS, f7, f8, f9, ga, gb, bt, aT, h1, h2, gc, c7, aU i
	var h3, h4, gd, X, bY, ge, gf, gg, gh, gi, aV, gj, gk, gl, gm, gn i
	var bu, aW, h5, h6, gp, c8, aX, h7, h8, gq, c9, da, gr, gs, h9, aY i
	var gt, ia, gu, ib, gv, ic, bZ, gw, b0, db, gx, gy, b1, b2, b3, b4 i
	var gz, dc, gA, gB, gC, gD, gE, gF i
	var bv, q, id, gG, gH, gI, bw, ie, ig, ih, ii, ij, ik, il, im, in j
	var io, ip, iq, ir, is, it, gJ, iu, iv, iw, ix, iy, iz, iA, iB, iC j
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS j
	var iT, iU, iV, iW, b5, gK, iX, gL, iY, gM, iZ, gN, i0, i1, i2, i3 j
	var gO, gP, gQ, b6 j
	_, _, _, _, _ = gZ, he, hp, hs, hY
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b8 = *I(p.Add(a, v(u(l0))+4))
	dd = l3 - b8 + l4
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	de = i(1) << (uint(gR) % 32)
	if u(de) < u(dd-b7) {
		goto V
	}
	df = b7
W:
	gS = *I(p.Add(a, v(u(l0))+24))
	if gS != 0 {
		goto X
	}
	Y = df
Y:
	b9 = *I(p.Add(a, v(u(l0))+12))
	if u(b9) <= u(Y) {
		goto Z
	}
	bx = l3 + l4
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	dh = *I(p.Add(a, u(l2)))
	if 9 <= l4 {
		goto aa
	}
	gz = l3
	dc = l2
	gA = dh
	gB = bx
	gC = dg
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(dc)), 4, 4))) = gC
	*I(p.Add(a, u(dc))) = gA
	return gB - gz
aa:
	ca = *I(p.Add(a, v(u(l0))+8))
	if u(Y) < u(b9) {
		goto ac
	}
	by = Y
ad:
	gU = *I(p.Add(a, v(u(l0))+100))
	gV = *I(p.Add(a, v(u(l0))+92))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	dj = 64
	gW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	if u(dk+-5) < 3 {
		goto ae
	}
	dl = 4
af:
	c = l3
	d = l1
	gX = l2
	f = l3
	r = dh
	s = b8
	aZ = Y
	e = bx
	bz = dg
	a0 = ca
	k = by
	a1 = ca + by
	g = b8 + by
	cb = ca + Y
	cc = bx + -8
	F = gU
	a2 = gV
	n = bx + -32
	bA = 32 - di
	bv = base.I64_extend_i32_u(dj - gW)
	q = base.I64_extend_i32_u(dj - di)
	cd = dl + -4
ag:
	switch cd {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	}
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	id = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bB = i(u(gY*-1640531535) >> (uint(bA) % 32))
	bw = id
e:
	dm = 2
	dn = a2 + base.I32_wrap_i64(j(v(bw*-3523014627327384477)>>(uint(bv)%64)))<<(uint(dm)%32)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 4)))
	do = F + bB<<(uint(dm)%32)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	Z = f - s
	*I(p.Add(a, u(dn))) = Z
	*I(p.Add(a, u(do))) = Z
	bC = Z + 1
	if u(bC-aZ) < u(r) {
		goto f
	}
	a3 = bC - r
	if 4294967292 < u(a3-k) {
		goto f
	}
	gZ = base.B2i32(u(a3) < u(k))
	if u(a3) < u(k) {
		goto ak
	}
	dp = s
al:
	ce = dp + a3
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	g1 = *I(p.Add(a, v(u(f))+1))
	if g0 != g1 {
		goto f
	}
	x = f + 5
	a4 = ce + 4
	if u(a3) < u(k) {
		goto am
	}
	cf = e
an:
	dq = x + (cf - a4)
	if u(dq) < u(e) {
		goto ao
	}
	bD = e
ap:
	dr = bD + -3
	if u(dr) <= u(x) {
		a5 = a4
		ab = x
		goto l
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ds != dt {
		goto aq
	}
	aa = 0
ar:
	du = f + 9 + aa
	if u(dr) <= u(du) {
		goto as
	}
	dv = aa + 4
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(ce+8+aa)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 4)))
	if dw == dx {
		aa = dv
		goto ar
	}
	L = i(u(base.I32_ctz(dx^dw))>>3) + dv
m:
	if a4+L != cf {
		cj = L
		goto at
	}
	bE = x + L
	dB = e + -3
	if u(bE) < u(dB) {
		goto au
	}
	a6 = g
	ae = bE
av:
	if u(e+-1) <= u(ae) {
		ch = a6
		af = ae
		goto n
	}
	g6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 2))))
	g7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 2))))
	if g6 != g7 {
		ch = a6
		af = ae
		goto n
	}
	dL = 2
	ch = a6 + dL
	af = ae + dL
n:
	if u(e) <= u(af) {
		dM = af
		goto aw
	}
	g8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 1))))
	g9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	dM = af + base.B2i32(g8 == g9)
aw:
	ci = dM - bE
o:
	cj = ci + L
at:
	a7 = f + 1
	N = a7 - c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(n) < u(a7) {
		goto ax
	}
	ie = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	dN = 8
	ig = *J(p.Add(a, base.MemoryEA(m, v(u(c+dN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+dN)), 0, 8))) = ig
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = ie
	a8 = *I(p.Add(a, v(u(d))+12))
	if 16 < u(N) {
		goto ay
	}
	*I(p.Add(a, v(u(d))+12)) = a8 + N
	ha = *I(p.Add(a, v(u(d))+4))
	ak = ha
p:
	d1 = cj + 4
	d2 = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = d2
	*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 2))) = h(N)
	co = cj + d2
	if 65535 < u(co) {
		bP = ak
		cV = co
		cW = d1
		cX = a7
		cY = bz
		cZ = r
		goto g
	}
	bo = ak
	bQ = co
	bp = r
	bR = d1
	bS = a7
	bq = bz
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(bo)), 6, 2))) = h(bQ)
	fS = bo + 8
	*I(p.Add(a, v(u(d))+4)) = fS
	D = bS + bR
	if u(cc) < u(D) {
		db = D
		gx = bp
		gy = bq
		goto q
	}
	c0 = 2
	aQ = Z + c0
	fT = s + aQ
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(fT)), 0, 8)))
	gK = -3523014627327384477
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+base.I32_wrap_i64(j(v(b5*gK)>>(uint(bv)%64)))<<(uint(c0)%32))), 0, 4))) = aQ
	fU = D + -2
	iX = *J(p.Add(a, base.MemoryEA(m, v(u(fU)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+base.I32_wrap_i64(j(v(iX*gK)>>(uint(bv)%64)))<<(uint(c0)%32))), 0, 4))) = fU - s
	switch cd {
	default:
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	}
	hW = *I(p.Add(a, u(fT)))
	fY = -1640531535
	*I(p.Add(a, base.MemoryEA(m, v(u(F+i(u(hW*fY)>>(uint(bA)%32))<<2)), 0, 4))) = aQ
	fZ = D + -1
	hX = *I(p.Add(a, base.MemoryEA(m, v(u(fZ)), 0, 4)))
	bT = fZ
	bU = i(u(hX*fY) >> (uint(bA) % 32))
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(F+bU<<2)), 0, 4))) = bT - s
	c1 = D
	c2 = fS
	c3 = bq
	c4 = bp
	l = c1
	f0 = c2
	aR = c3
	bV = c4
aC:
	bW = l - s
	if u(bW-aZ) < u(aR) {
		goto j
	}
	br = bW - aR
	if 4294967292 < u(br-k) {
		goto j
	}
	hY = base.B2i32(u(br) < u(k))
	if u(br) < u(k) {
		goto aD
	}
	f1 = s
aE:
	c5 = f1 + br
	hZ = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	h0 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if hZ != h0 {
		goto j
	}
	f2 = 4
	E = l + f2
	bs = c5 + f2
	if u(br) < u(k) {
		goto aF
	}
	c6 = e
aG:
	f3 = E + (c6 - bs)
	if u(f3) < u(e) {
		goto aH
	}
	bX = e
aI:
	f4 = bX + -3
	if u(f4) <= u(E) {
		bt = bs
		aT = E
		goto r
	}
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if f5 != f6 {
		goto aJ
	}
	gF = 8
	aS = 0
aK:
	f7 = l + gF + aS
	if u(f4) <= u(f7) {
		goto aL
	}
	f8 = aS + 4
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(c5+gF+aS)), 0, 4)))
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(f7)), 0, 4)))
	if f9 == ga {
		aS = f8
		goto aK
	}
	X = i(u(base.I32_ctz(ga^f9))>>3) + f8
s:
	if bs+X != c6 {
		da = X
		goto aM
	}
	bY = E + X
	ge = e + -3
	if u(bY) < u(ge) {
		goto aN
	}
	bu = g
	aW = bY
aO:
	if u(e+-1) <= u(aW) {
		c8 = bu
		aX = aW
		goto t
	}
	h5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 2))))
	h6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 2))))
	if h5 != h6 {
		c8 = bu
		aX = aW
		goto t
	}
	gp = 2
	c8 = bu + gp
	aX = aW + gp
t:
	if u(e) <= u(aX) {
		gq = aX
		goto aP
	}
	h7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 1))))
	h8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	gq = aX + base.B2i32(h7 == h8)
aP:
	c9 = gq - bY
u:
	da = c9 + X
aM:
	if u(n) < u(l) {
		aY = f0
		goto aQ
	}
	i1 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	gr = *I(p.Add(a, v(u(d))+12))
	gs = 8
	i2 = *J(p.Add(a, base.MemoryEA(m, v(u(l+gs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(gr+gs)), 0, 8))) = i2
	*J(p.Add(a, base.MemoryEA(m, v(u(gr)), 0, 8))) = i1
	h9 = *I(p.Add(a, v(u(d))+4))
	aY = h9
aQ:
	gt = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4))) = gt
	ia = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 2))) = h(ia)
	gu = da + gt
	if u(gu) < 65536 {
		goto aR
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = 2
	ib = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = (aY - ib) >> 3
aR:
	*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 6, 2))) = h(gu)
	gv = aY + 8
	*I(p.Add(a, v(u(d))+4)) = gv
	switch cd {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	}
	ic = *I(p.Add(a, u(l)))
	i3 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	b6 = i3
	bZ = i(u(ic*-1640531535) >> (uint(bA) % 32))
k:
	gw = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(F+bZ<<(uint(gw)%32))), 0, 4))) = bW
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+base.I32_wrap_i64(j(v(b6*-3523014627327384477)>>(uint(bv)%64)))<<(uint(gw)%32))), 0, 4))) = bW
	b0 = l + da + 4
	if u(b0) <= u(cc) {
		c1 = b0
		c2 = gv
		c3 = bV
		c4 = aR
		l = c1
		f0 = c2
		aR = c3
		bV = c4
		goto aC
	}
	b1 = b0
	b2 = b0
	b3 = aR
	b4 = bV
v:
	if u(b2) < u(cc) {
		c = b1
		f = b2
		r = b3
		bz = b4
		goto ag
	}
	gz = b1
	dc = gX
	gA = b3
	gB = e
	gC = b4
	goto ab
Z:
	gT = Fn65827(m, l0, l1, l2, l3, l4)
	a = m.M
	return gT
V:
	df = dd - de
	goto W
X:
	Y = b7
	goto Y
ac:
	by = b9
	goto ad
ae:
	dl = dk
	goto af
aj:
	gI = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bB = base.I32_wrap_i64(j(v(gI*-3523014627193167104) >> (uint(q) % 64)))
	bw = gI
	goto e
ai:
	gH = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bB = base.I32_wrap_i64(j(v(gH*-3523014627193847808) >> (uint(q) % 64)))
	bw = gH
	goto e
ah:
	gG = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bB = base.I32_wrap_i64(j(v(gG*-3523014627271114752) >> (uint(q) % 64)))
	bw = gG
	goto e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = 2
	hV = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = (bP - hV) >> 3
	bo = bP
	bQ = cV
	bp = cZ
	bR = cW
	bS = cX
	bq = cY
	goto h
f:
	if u(G) <= u(aZ) {
		goto w
	}
	he = base.B2i32(u(G) < u(k))
	if u(G) < u(k) {
		goto aV
	}
	d3 = s
aW:
	a9 = d3 + G
	it = *J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8)))
	if it != bw {
		goto w
	}
	d4 = 8
	y = f + d4
	ba = a9 + d4
	if u(G) < u(k) {
		goto aX
	}
	cp = e
aY:
	d5 = y + (cp - ba)
	if u(d5) < u(e) {
		goto aZ
	}
	bF = e
a0:
	d6 = bF + -3
	if u(d6) <= u(y) {
		bb = ba
		am = y
		goto x
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if d7 != d8 {
		goto a1
	}
	gD = 12
	al = 0
a2:
	d9 = f + gD + al
	if u(d6) <= u(d9) {
		goto a3
	}
	ea = al + 4
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(a9+gD+al)), 0, 4)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	if eb == ec {
		al = ea
		goto a2
	}
	P = i(u(base.I32_ctz(ec^eb))>>3) + ea
y:
	if ba+P != cp {
		es = P
		goto a4
	}
	bG = y + P
	eg = e + -3
	if u(bG) < u(eg) {
		goto a5
	}
	bc = g
	ap = bG
a6:
	if u(e+-1) <= u(ap) {
		cr = bc
		aq = ap
		goto z
	}
	hj = i(*H(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 2))))
	hk = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	if hj != hk {
		cr = bc
		aq = ap
		goto z
	}
	eq = 2
	cr = bc + eq
	aq = ap + eq
z:
	if u(e) <= u(aq) {
		er = aq
		goto a7
	}
	hl = i(*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 1))))
	hm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	er = aq + base.B2i32(hl == hm)
a7:
	cs = er - bG
A:
	es = cs + P
a4:
	et = es + 8
	ct = Z - G
	if u(f) <= u(c) {
		goto B
	}
	if u(G) < u(k) {
		goto a8
	}
	cu = g
a9:
	if u(a9) <= u(cu) {
		goto B
	}
	eu = -1
	bH = a9 + eu
	ar = f + eu
	cv = et
ba:
	hn = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	ho = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	if hn != ho {
		goto bb
	}
	ev = cv + 1
	if u(ar) <= u(c) {
		goto bc
	}
	if u(cu) < u(bH) {
		bH = bH + -1
		ar = ar + -1
		cv = ev
		goto ba
	}
bc:
	bm = ev
	C = ar + 0
C:
	V = C - c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(n) < u(C) {
		goto bd
	}
	iJ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fE = 8
	iK = *J(p.Add(a, base.MemoryEA(m, v(u(c+fE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W+fE)), 0, 8))) = iK
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = iJ
	bn = *I(p.Add(a, v(u(d))+12))
	if 16 < u(V) {
		goto be
	}
	*I(p.Add(a, v(u(d))+12)) = bn + V
	hR = *I(p.Add(a, v(u(d))+4))
	aP = hR
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = ct + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 2))) = h(V)
	cU = bm + -3
	if u(cU) <= 65535 {
		bo = aP
		bQ = cU
		bp = ct
		bR = bm
		bS = C
		bq = r
		goto h
	}
	bP = aP
	cV = cU
	cW = bm
	cX = C
	cY = r
	cZ = ct
	goto g
ak:
	dp = a0
	goto al
am:
	cf = a1
	goto an
aq:
	L = i(u(base.I32_ctz(dt^ds)) >> 3)
	goto m
l:
	if u(bD+-1) <= u(ab) {
		cg = a5
		ac = ab
		goto E
	}
	g2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 2))))
	g3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	if g2 != g3 {
		cg = a5
		ac = ab
		goto E
	}
	dz = 2
	cg = a5 + dz
	ac = ab + dz
E:
	if u(bD) <= u(ac) {
		dA = ac
		goto bf
	}
	g4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))))
	g5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	dA = ac + base.B2i32(g4 == g5)
bf:
	L = dA - x
	goto m
ao:
	bD = dq
	goto ap
as:
	dy = 4
	a5 = a4 + aa + dy
	ab = x + aa + dy
	goto l
bg:
	ci = i(u(base.I32_ctz(dD^dC)) >> 3)
	goto o
au:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	if dC != dD {
		goto bg
	}
	dE = 4
	dF = x + L
	ad = 0
bh:
	dG = dF + dE + ad
	if u(dB) <= u(dG) {
		goto bi
	}
	dH = ad + 4
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(g+dE+ad)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 4)))
	if dI == dJ {
		ad = dH
		goto bh
	}
	ci = i(u(base.I32_ctz(dJ^dI))>>3) + dH
	goto o
bi:
	dK = 4
	a6 = g + ad + dK
	ae = dF + ad + dK
	goto av
b:
	hc = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(d))+12)) = hc + N
	cn = *I(p.Add(a, v(u(d))+4))
	if u(N) < 65536 {
		ak = cn
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = 1
	hd = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = (cn - hd) >> 3
	ak = cn
	goto p
ax:
	if u(n) < u(c) {
		ck = c
		dY = O
		goto bj
	}
	in = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	dS = 8
	io = *J(p.Add(a, base.MemoryEA(m, v(u(c+dS)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+dS)), 0, 8))) = io
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = in
	dT = n - c
	dU = O + dT
	if dT < 17 {
		goto bk
	}
	ai = O + 16
	aj = c + 32
bl:
	ip = *J(p.Add(a, base.MemoryEA(m, v(u(aj+-16)), 0, 8)))
	dV = 8
	iq = *J(p.Add(a, base.MemoryEA(m, v(u(aj+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai+dV)), 0, 8))) = iq
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = ip
	ir = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	is = *J(p.Add(a, base.MemoryEA(m, v(u(aj+dV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai+24)), 0, 8))) = is
	*J(p.Add(a, base.MemoryEA(m, v(u(ai+16)), 0, 8))) = ir
	dW = 32
	dX = ai + dW
	if u(dX) < u(dU) {
		ai = dX
		aj = aj + dW
		goto bl
	}
bk:
	ck = n
	dY = dU
bj:
	if u(a7) <= u(ck) {
		goto b
	}
	dZ = ck + -1
	cl = dY
bm:
	d0 = 1
	cm = dZ + d0
	hb = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 1))) = b(hb)
	if cm != f {
		dZ = cm
		cl = cl + d0
		goto bm
	}
	goto b
ay:
	ih = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	dO = 24
	ii = *J(p.Add(a, base.MemoryEA(m, v(u(c+dO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a8+dO)), 0, 8))) = ii
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 16, 8))) = ih
	if N < 33 {
		goto b
	}
	ag = a8 + 32
	ah = c + 48
bn:
	ij = *J(p.Add(a, base.MemoryEA(m, v(u(ah+-16)), 0, 8)))
	dP = 8
	ik = *J(p.Add(a, base.MemoryEA(m, v(u(ah+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ag+dP)), 0, 8))) = ik
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = ij
	il = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	im = *J(p.Add(a, base.MemoryEA(m, v(u(ah+dP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ag+24)), 0, 8))) = im
	*J(p.Add(a, base.MemoryEA(m, v(u(ag+16)), 0, 8))) = il
	dQ = 32
	dR = ag + dQ
	if u(dR) < u(a8+N) {
		ag = dR
		ah = ah + dQ
		goto bn
	}
	goto b
B:
	bm = et
	C = f
	goto C
w:
	if u(K) <= u(aZ) {
		goto F
	}
	hp = base.B2i32(u(K) < u(k))
	if u(K) < u(k) {
		goto bo
	}
	ew = s
bp:
	bd = ew + K
	hq = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	hr = *I(p.Add(a, u(f)))
	if hq != hr {
		goto F
	}
	gJ = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8)))
	ex = a2 + base.I32_wrap_i64(j(v(gJ*-3523014627327384477)>>(uint(bv)%64)))<<2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 0, 4)))
	*I(p.Add(a, u(ex))) = bC
	if u(Q) <= u(aZ) {
		goto G
	}
	hs = base.B2i32(u(Q) < u(k))
	if u(Q) < u(k) {
		goto bq
	}
	ey = s
br:
	be = ey + Q
	iu = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
	if iu != gJ {
		goto G
	}
	z = f + 9
	bf = be + 8
	if u(Q) < u(k) {
		goto bs
	}
	cw = e
bt:
	ez = z + (cw - bf)
	if u(ez) < u(e) {
		goto bu
	}
	bI = e
bv:
	eA = bI + -3
	if u(eA) <= u(z) {
		bg = bf
		at = z
		goto H
	}
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if eB != eC {
		goto bw
	}
	as = 0
bx:
	eD = f + 13 + as
	if u(eA) <= u(eD) {
		goto by
	}
	eE = as + 4
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(be+12+as)), 0, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 0, 4)))
	if eF == eG {
		as = eE
		goto bx
	}
	R = i(u(base.I32_ctz(eG^eF))>>3) + eE
I:
	if bf+R != cw {
		eW = R
		goto bz
	}
	bJ = z + R
	eK = e + -3
	if u(bJ) < u(eK) {
		goto bA
	}
	bh = g
	aw = bJ
bB:
	if u(e+-1) <= u(aw) {
		cy = bh
		ax = aw
		goto J
	}
	hx = i(*H(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 2))))
	hy = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	if hx != hy {
		cy = bh
		ax = aw
		goto J
	}
	eU = 2
	cy = bh + eU
	ax = aw + eU
J:
	if u(e) <= u(ax) {
		eV = ax
		goto bC
	}
	hz = i(*B(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 1))))
	hA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	eV = ax + base.B2i32(hz == hA)
bC:
	cz = eV - bJ
K:
	eW = cz + R
bz:
	cA = eW + 8
	bK = bC - Q
	cB = f + 1
	if u(cB) <= u(c) {
		t = cA
		o = cB
		w = bK
		goto a
	}
	if u(Q) < u(k) {
		goto bD
	}
	cC = g
bE:
	if u(be) <= u(cC) {
		t = cA
		o = cB
		w = bK
		goto a
	}
	ay = f
	bL = be + -1
	cD = cA
bF:
	hB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	hC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 1))))
	if hB != hC {
		goto bG
	}
	eX = cD + 1
	if u(ay) <= u(c) {
		goto bH
	}
	if u(cC) < u(bL) {
		ay = ay + -1
		bL = bL + -1
		cD = eX
		goto bF
	}
bH:
	t = eX
	o = ay + 0
	w = bK
a:
	T = o - c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if u(n) < u(o) {
		goto bI
	}
	iv = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fq = 8
	iw = *J(p.Add(a, base.MemoryEA(m, v(u(c+fq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U+fq)), 0, 8))) = iw
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = iv
	bl = *I(p.Add(a, v(u(d))+12))
	if 16 < u(T) {
		goto bJ
	}
	*I(p.Add(a, v(u(d))+12)) = bl + T
	hN = *I(p.Add(a, v(u(d))+4))
	aK = hN
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = w + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 2))) = h(T)
	cP = t + -3
	if u(cP) <= 65535 {
		bo = aK
		bQ = cP
		bp = w
		bR = t
		bS = o
		bq = r
		goto h
	}
	bP = aK
	cV = cP
	cW = t
	cX = o
	cY = r
	cZ = w
	goto g
aV:
	d3 = a0
	goto aW
aX:
	cp = a1
	goto aY
a1:
	P = i(u(base.I32_ctz(d8^d7)) >> 3)
	goto y
x:
	if u(bF+-1) <= u(am) {
		cq = bb
		an = am
		goto M
	}
	hf = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 2))))
	hg = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	if hf != hg {
		cq = bb
		an = am
		goto M
	}
	ee = 2
	cq = bb + ee
	an = am + ee
M:
	if u(bF) <= u(an) {
		ef = an
		goto bK
	}
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 1))))
	hi = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	ef = an + base.B2i32(hh == hi)
bK:
	P = ef - y
	goto y
aZ:
	bF = d5
	goto a0
a3:
	ed = 4
	bb = ba + al + ed
	am = y + al + ed
	goto x
bL:
	cs = i(u(base.I32_ctz(ei^eh)) >> 3)
	goto A
a5:
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	if eh != ei {
		goto bL
	}
	ej = 4
	ek = y + P
	ao = 0
bM:
	el = ek + ej + ao
	if u(eg) <= u(el) {
		goto bN
	}
	em = ao + 4
	en = *I(p.Add(a, base.MemoryEA(m, v(u(g+ej+ao)), 0, 4)))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 0, 4)))
	if en == eo {
		ao = em
		goto bM
	}
	cs = i(u(base.I32_ctz(eo^en))>>3) + em
	goto A
bN:
	ep = 4
	bc = g + ao + ep
	ap = ek + ao + ep
	goto a6
a8:
	cu = cb
	goto a9
bb:
	bm = cv
	C = ar + 1
	goto C
N:
	t = fn
	o = f
	w = cI
	goto a
F:
	b1 = c
	b2 = f + (f-c)>>8 + 1
	b3 = r
	b4 = bz
	goto v
bo:
	ew = a0
	goto bp
bG:
	t = cD
	o = ay + 1
	w = bK
	goto a
G:
	eY = 4
	A = f + eY
	bi = bd + eY
	if u(K) < u(k) {
		goto bO
	}
	cE = e
bP:
	eZ = A + (cE - bi)
	if u(eZ) < u(e) {
		goto bQ
	}
	bM = e
bR:
	e0 = bM + -3
	if u(e0) <= u(A) {
		bj = bi
		aA = A
		goto O
	}
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if e1 != e2 {
		goto bS
	}
	gE = 8
	az = 0
bT:
	e3 = f + gE + az
	if u(e0) <= u(e3) {
		goto bU
	}
	e4 = az + 4
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(bd+gE+az)), 0, 4)))
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 0, 4)))
	if e5 == e6 {
		az = e4
		goto bT
	}
	S = i(u(base.I32_ctz(e6^e5))>>3) + e4
P:
	if bi+S != cE {
		fm = S
		goto bV
	}
	bN = A + S
	fa = e + -3
	if u(bN) < u(fa) {
		goto bW
	}
	bk = g
	aD = bN
bX:
	if u(e+-1) <= u(aD) {
		cG = bk
		aE = aD
		goto Q
	}
	hH = i(*H(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 2))))
	hI = i(*H(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 2))))
	if hH != hI {
		cG = bk
		aE = aD
		goto Q
	}
	fk = 2
	cG = bk + fk
	aE = aD + fk
Q:
	if u(e) <= u(aE) {
		fl = aE
		goto bY
	}
	hJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 1))))
	hK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	fl = aE + base.B2i32(hJ == hK)
bY:
	cH = fl - bN
R:
	fm = cH + S
bV:
	fn = fm + 4
	cI = Z - K
	if u(f) <= u(c) {
		goto N
	}
	if u(K) < u(k) {
		goto bZ
	}
	cJ = g
b0:
	if u(bd) <= u(cJ) {
		goto N
	}
	fo = -1
	bO = bd + fo
	aF = f + fo
	cK = fn
b1:
	hL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	hM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 1))))
	if hL != hM {
		goto b2
	}
	fp = cK + 1
	if u(aF) <= u(c) {
		goto b3
	}
	if u(cJ) < u(bO) {
		bO = bO + -1
		aF = aF + -1
		cK = fp
		goto b1
	}
b3:
	t = fp
	o = aF + 0
	w = cI
	goto a
bq:
	ey = a0
	goto br
bs:
	cw = a1
	goto bt
bw:
	R = i(u(base.I32_ctz(eC^eB)) >> 3)
	goto I
H:
	if u(bI+-1) <= u(at) {
		cx = bg
		au = at
		goto S
	}
	ht = i(*H(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 2))))
	hu = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 2))))
	if ht != hu {
		cx = bg
		au = at
		goto S
	}
	eI = 2
	cx = bg + eI
	au = at + eI
S:
	if u(bI) <= u(au) {
		eJ = au
		goto b4
	}
	hv = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))))
	hw = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	eJ = au + base.B2i32(hv == hw)
b4:
	R = eJ - z
	goto I
bu:
	bI = ez
	goto bv
by:
	eH = 4
	bg = bf + as + eH
	at = z + as + eH
	goto H
b5:
	cz = i(u(base.I32_ctz(eM^eL)) >> 3)
	goto K
bA:
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	if eL != eM {
		goto b5
	}
	eN = 4
	eO = z + R
	av = 0
b6:
	eP = eO + eN + av
	if u(eK) <= u(eP) {
		goto b7
	}
	eQ = av + 4
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(g+eN+av)), 0, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 0, 4)))
	if eR == eS {
		av = eQ
		goto b6
	}
	cz = i(u(base.I32_ctz(eS^eR))>>3) + eQ
	goto K
b7:
	eT = 4
	bh = g + av + eT
	aw = eO + av + eT
	goto bB
bD:
	cC = cb
	goto bE
bO:
	cE = a1
	goto bP
bS:
	S = i(u(base.I32_ctz(e2^e1)) >> 3)
	goto P
O:
	if u(bM+-1) <= u(aA) {
		cF = bj
		aB = aA
		goto T
	}
	hD = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 2))))
	hE = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	if hD != hE {
		cF = bj
		aB = aA
		goto T
	}
	e8 = 2
	cF = bj + e8
	aB = aA + e8
T:
	if u(bM) <= u(aB) {
		e9 = aB
		goto b8
	}
	hF = i(*B(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 1))))
	hG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	e9 = aB + base.B2i32(hF == hG)
b8:
	S = e9 - A
	goto P
bQ:
	bM = eZ
	goto bR
bU:
	e7 = 4
	bj = bi + az + e7
	aA = A + az + e7
	goto O
b9:
	cH = i(u(base.I32_ctz(fc^fb)) >> 3)
	goto R
bW:
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	if fb != fc {
		goto b9
	}
	fd = 4
	fe = A + S
	aC = 0
ca:
	ff = fe + fd + aC
	if u(fa) <= u(ff) {
		goto cb
	}
	fg = aC + 4
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(g+fd+aC)), 0, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(ff)), 0, 4)))
	if fh == fi {
		aC = fg
		goto ca
	}
	cH = i(u(base.I32_ctz(fi^fh))>>3) + fg
	goto R
cb:
	fj = 4
	bk = g + aC + fj
	aD = fe + aC + fj
	goto bX
bZ:
	cJ = cb
	goto b0
b2:
	t = cK
	o = aF + 1
	w = cI
	goto a
c:
	hP = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(d))+12)) = hP + T
	cO = *I(p.Add(a, v(u(d))+4))
	if u(T) < 65536 {
		aK = cO
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = 1
	hQ = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = (cO - hQ) >> 3
	aK = cO
	goto L
bI:
	if u(n) < u(c) {
		cL = c
		fB = U
		goto cc
	}
	iD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fv = 8
	iE = *J(p.Add(a, base.MemoryEA(m, v(u(c+fv)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U+fv)), 0, 8))) = iE
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = iD
	fw = n - c
	fx = U + fw
	if fw < 17 {
		goto cd
	}
	aI = U + 16
	aJ = c + 32
ce:
	iF = *J(p.Add(a, base.MemoryEA(m, v(u(aJ+-16)), 0, 8)))
	fy = 8
	iG = *J(p.Add(a, base.MemoryEA(m, v(u(aJ+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aI+fy)), 0, 8))) = iG
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = iF
	iH = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	iI = *J(p.Add(a, base.MemoryEA(m, v(u(aJ+fy)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aI+24)), 0, 8))) = iI
	*J(p.Add(a, base.MemoryEA(m, v(u(aI+16)), 0, 8))) = iH
	fz = 32
	fA = aI + fz
	if u(fA) < u(fx) {
		aI = fA
		aJ = aJ + fz
		goto ce
	}
cd:
	cL = n
	fB = fx
cc:
	if u(o) <= u(cL) {
		goto c
	}
	cM = cL
	cN = fB
cf:
	hO = i(*B(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 1))) = b(hO)
	fC = 1
	fD = cM + fC
	if fD != o {
		cM = fD
		cN = cN + fC
		goto cf
	}
	goto c
bJ:
	ix = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	fr = 24
	iy = *J(p.Add(a, base.MemoryEA(m, v(u(c+fr)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bl+fr)), 0, 8))) = iy
	*J(p.Add(a, base.MemoryEA(m, v(u(bl)), 16, 8))) = ix
	if T < 33 {
		goto c
	}
	aG = bl + 32
	aH = c + 48
cg:
	iz = *J(p.Add(a, base.MemoryEA(m, v(u(aH+-16)), 0, 8)))
	fs = 8
	iA = *J(p.Add(a, base.MemoryEA(m, v(u(aH+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG+fs)), 0, 8))) = iA
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = iz
	iB = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	iC = *J(p.Add(a, base.MemoryEA(m, v(u(aH+fs)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG+24)), 0, 8))) = iC
	*J(p.Add(a, base.MemoryEA(m, v(u(aG+16)), 0, 8))) = iB
	ft = 32
	fu = aG + ft
	if u(fu) < u(bl+T) {
		aG = fu
		aH = aH + ft
		goto cg
	}
	goto c
d:
	hT = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(d))+12)) = hT + V
	cT = *I(p.Add(a, v(u(d))+4))
	if u(V) < 65536 {
		aP = cT
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = 1
	hU = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = (cT - hU) >> 3
	aP = cT
	goto D
bd:
	if u(n) < u(c) {
		cQ = c
		fP = W
		goto ch
	}
	iR = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	fJ = 8
	iS = *J(p.Add(a, base.MemoryEA(m, v(u(c+fJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W+fJ)), 0, 8))) = iS
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = iR
	fK = n - c
	fL = W + fK
	if fK < 17 {
		goto ci
	}
	aN = W + 16
	aO = c + 32
cj:
	iT = *J(p.Add(a, base.MemoryEA(m, v(u(aO+-16)), 0, 8)))
	fM = 8
	iU = *J(p.Add(a, base.MemoryEA(m, v(u(aO+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN+fM)), 0, 8))) = iU
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = iT
	iV = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	iW = *J(p.Add(a, base.MemoryEA(m, v(u(aO+fM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN+24)), 0, 8))) = iW
	*J(p.Add(a, base.MemoryEA(m, v(u(aN+16)), 0, 8))) = iV
	fN = 32
	fO = aN + fN
	if u(fO) < u(fL) {
		aN = fO
		aO = aO + fN
		goto cj
	}
ci:
	cQ = n
	fP = fL
ch:
	if u(C) <= u(cQ) {
		goto d
	}
	cR = cQ
	cS = fP
ck:
	hS = i(*B(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 1))) = b(hS)
	fQ = 1
	fR = cR + fQ
	if fR != C {
		cR = fR
		cS = cS + fQ
		goto ck
	}
	goto d
be:
	iL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	fF = 24
	iM = *J(p.Add(a, base.MemoryEA(m, v(u(c+fF)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bn+fF)), 0, 8))) = iM
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 16, 8))) = iL
	if V < 33 {
		goto d
	}
	aL = bn + 32
	aM = c + 48
cl:
	iN = *J(p.Add(a, base.MemoryEA(m, v(u(aM+-16)), 0, 8)))
	fG = 8
	iO = *J(p.Add(a, base.MemoryEA(m, v(u(aM+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL+fG)), 0, 8))) = iO
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = iN
	iP = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	iQ = *J(p.Add(a, base.MemoryEA(m, v(u(aM+fG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL+24)), 0, 8))) = iQ
	*J(p.Add(a, base.MemoryEA(m, v(u(aL+16)), 0, 8))) = iP
	fH = 32
	fI = aL + fH
	if u(fI) < u(bn+V) {
		aL = fI
		aM = aM + fH
		goto cl
	}
	goto d
q:
	b1 = db
	b2 = db
	b3 = gx
	b4 = gy
	goto v
aB:
	gN = -3523014627193167104
	*I(p.Add(a, base.MemoryEA(m, v(u(F+base.I32_wrap_i64(j(v(b5*gN)>>(uint(q)%64)))<<2)), 0, 4))) = aQ
	fX = D + -1
	i0 = *J(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 8)))
	bT = fX
	bU = base.I32_wrap_i64(j(v(i0*gN) >> (uint(q) % 64)))
	goto i
aA:
	gM = -3523014627193847808
	*I(p.Add(a, base.MemoryEA(m, v(u(F+base.I32_wrap_i64(j(v(b5*gM)>>(uint(q)%64)))<<2)), 0, 4))) = aQ
	fW = D + -1
	iZ = *J(p.Add(a, base.MemoryEA(m, v(u(fW)), 0, 8)))
	bT = fW
	bU = base.I32_wrap_i64(j(v(iZ*gM) >> (uint(q) % 64)))
	goto i
az:
	gL = -3523014627271114752
	*I(p.Add(a, base.MemoryEA(m, v(u(F+base.I32_wrap_i64(j(v(b5*gL)>>(uint(q)%64)))<<2)), 0, 4))) = aQ
	fV = D + -1
	iY = *J(p.Add(a, base.MemoryEA(m, v(u(fV)), 0, 8)))
	bT = fV
	bU = base.I32_wrap_i64(j(v(iY*gL) >> (uint(q) % 64)))
	goto i
j:
	db = l
	gx = bV
	gy = aR
	goto q
aD:
	f1 = a0
	goto aE
aF:
	c6 = a1
	goto aG
aJ:
	X = i(u(base.I32_ctz(f6^f5)) >> 3)
	goto s
r:
	if u(bX+-1) <= u(aT) {
		c7 = bt
		aU = aT
		goto U
	}
	h1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 2))))
	h2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))))
	if h1 != h2 {
		c7 = bt
		aU = aT
		goto U
	}
	gc = 2
	c7 = bt + gc
	aU = aT + gc
U:
	if u(bX) <= u(aU) {
		gd = aU
		goto cm
	}
	h3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 1))))
	h4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	gd = aU + base.B2i32(h3 == h4)
cm:
	X = gd - E
	goto s
aH:
	bX = f3
	goto aI
aL:
	gb = 4
	bt = bs + aS + gb
	aT = E + aS + gb
	goto r
cn:
	c9 = i(u(base.I32_ctz(gg^gf)) >> 3)
	goto u
aN:
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	if gf != gg {
		goto cn
	}
	gh = 4
	gi = E + X
	aV = 0
co:
	gj = gi + gh + aV
	if u(ge) <= u(gj) {
		goto cp
	}
	gk = aV + 4
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(g+gh+aV)), 0, 4)))
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(gj)), 0, 4)))
	if gl == gm {
		aV = gk
		goto co
	}
	c9 = i(u(base.I32_ctz(gm^gl))>>3) + gk
	goto u
cp:
	gn = 4
	bu = g + aV + gn
	aW = gi + aV + gn
	goto aO
aU:
	gQ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	b6 = gQ
	bZ = base.I32_wrap_i64(j(v(gQ*-3523014627193167104) >> (uint(q) % 64)))
	goto k
aT:
	gP = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	b6 = gP
	bZ = base.I32_wrap_i64(j(v(gP*-3523014627193847808) >> (uint(q) % 64)))
	goto k
aS:
	gO = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	b6 = gO
	bZ = base.I32_wrap_i64(j(v(gO*-3523014627271114752) >> (uint(q) % 64)))
	goto k
}
func Fn66175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var eZ, ba, e0, bb, e1, cf, bc, cg, e2, e3, ch, ci, e4, bd, e5, e6 i
	var e7, e8, cj, ck, cl, R, T, f, h, c, V, s, W, d, X, Y i
	var F, G, Z, cm, e9, fa, fb, fc, g, l, fd, cn, co, fe, ff, fg i
	var fh, D, fi, cp, cq, fj, fk, fl, fm, cr, cs, ct, cu, az, be, cv i
	var cw, bf, cx, cy, cz, aA, fn, cA, cB, bg, bh, cC, fo, cD, bi, cE i
	var cF, fp, cG, aB, fq, fr, fs, cH, cI, am, cJ, cK, an, aC, bj, cL i
	var cM, cN, aD, bk, cO, cP, cQ, cR, cS, aa, t, cT, cU, cV, ft, e i
	var aE, fu, cW, n, K, cX, bl, cY, w, cZ, c0, bm, c1, c2, fv, c3 i
	var c4, c5, c6, c7, aF, bn, c8, c9, bo, da, db, dc, aG, fw, dd, de i
	var bp, bq, br, fx, df, dg, dh, fy, fz, aH, fA, di, fB, dj, dk, dl i
	var aI, ao, ap, aJ, dm, bs, dn, do, dp, dq, ab, bt, dr, aK, ds, fC i
	var dt, aL, E, x, bu, fD, L, aq, fE, aM, fF, bv, fG, y, du, o i
	var fH, fI, dv, dw, fJ, fK, dx, dy, dz, fL, fM, bw, fN, fO, bx, fP i
	var dA, by, dB, dC, fQ, dD, dE, dF, fR, dG, fS, dH, fT, fU, fV, fW i
	var fX, z, bz, fY, fZ, bA, f0, f1, f2, f3, f4, f5, f6, f7, f8, bB i
	var f9, ga, dI, bC, ac, dJ, dK, dL, dM, bD, dN, dO, bE, dP, gb, gc i
	var gd, ge, gf, gg, gh, gi, bF, gj, gk, dQ, bG, ad, dR, dS, dT, dU i
	var bH, dV, dW, bI, dX, gl, gm, gn, gp, gq, gr, gs, bJ, gt, gu, dY i
	var bK, ae, dZ, d0, d1, d2, bL, d3, d4, bM, d5, gv, gw, gx, gy, gz i
	var gA, aN, gB, d6, gC, d7, ar, d8, gD, q, aO, bN, gE, gF, aP, bO i
	var d9, N, gG, aQ, gH, ea, gI, eb, gJ, ec, bP, gK, gL, ed, bQ, af i
	var ee, ef, eg, eh, bR, ei, ej, bS, ek, gM, gN, aR, gO, el, gP, em i
	var as, en, gQ, r, aS, bT, gR, gS, aT, bU, eo, O, gT, aU, gU, ep i
	var gV, eq, gW, er, gX, gY, gZ, at, aV, aW, bV, bW, aX, P, bX, bY i
	var bZ, b0, au, b1, b2, b3, b4, b5, b6, g0, g1, es, et, g2, aY, b7 i
	var aZ, ag, eu, ev, b8, k, ew, ex, ey, ez, eA, eB, g3, eC, eD, g4 i
	var eE, b9, eF, eG, eH, eI, ah, ai, eJ, eK, g5, aj, ak i
	var a0, av, Q, a1, ca, g6, a2, g7, a3, g8, a4, g9, a5, ha, a6, hb j
	var a7, hc, aw, hd, ax, eL, A, C, eM, al, eN, eO, he, hf, hg, hh j
	var hi, hj, hk, hl, eP, cb, cc, hm, eQ, hn, ho, hp, hq, eR, cd, ce j
	var hr, eS, hs, ht, hu, a8, ay, a9, eT, eU, eV, eW, eX, eY j
	_, _, _, _, _, _, _, _ = fn, fu, fw, fA, gB, gH, gO, gU
	eZ = m.G0
	ba = eZ - 112
	m.G0 = ba
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	bb = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	e1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 2))))
	cf = e0 + l4 + e1<<3
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 8)))
	bc = base.I32_wrap_i64(j(v(a0) >> 16))
	if bc&1 == 0 {
		goto M
	}
	cg = base.I32_wrap_i64(l3)
	if cg&7 == 2 {
		goto N
	}
M:
	e2 = Fn66142(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	aj = ba
	ak = e2
f:
	m.G0 = aj + 112
	return ak
N:
	ch = base.I32_wrap_i64(a0)
	ci = base.I32_wrap_i64(j(v(a0) >> 32))
	e4 = *I(p.Add(a, u(bb)))
	bd = l0 + e4
	if bc&2 != 0 {
		cj = bd
		goto O
	}
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e5)), 0, 4)))
	e7 = m.T0[e6].(func(*base.Module, i, i) i)(m, bd, 1)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cj = e7
O:
	ck = 16
	cl = 7
	R = l0
	T = l1
	f = l2
	h = l4
	av = l5
	c = ba
	V = bb
	s = cf
	Q = a0
	W = cg
	d = cj
	X = bc & ck
	Y = ci & 65535
	F = i(u(ci) >> (uint(ck) % 32))
	G = i(u(ch)>>3) & cl
	Z = i(u(ch)>>11) & cl
P:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if cm != 0 {
		goto Q
	}
	e9 = Fn9012(m, F)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	g = e9
R:
	l = g + 8
	switch G {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	}
	fd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(fd)
g:
	D = g + Y
	switch Z {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	}
	fi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(fi)
h:
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	cs = cr & 255
	if cr < 0 {
		goto aa
	}
	cD = cs
	bi = T + 1
ab:
	cE = 1
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	if cF < cE {
		aV = cE
		goto o
	}
	*I(p.Add(a, v(u(f))+68)) = cF + -1
	fp = *I(p.Add(a, v(u(f))+16))
	cG = *I(p.Add(a, v(u(f))+4))
	aB = bi - cG + cD
	*I(p.Add(a, v(u(f))+16)) = aB
	*I(p.Add(a, u(f))) = cG + aB>>31&aB
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = bi
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	fr = Fn66137(m, f, c+84, fq)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr != 0 {
		goto s
	}
	cH = base.I32_wrap_i64(a1)
	cI = 7
	am = cH&cI | 8
	cJ = base.I32_wrap_i64(j(v(a1) >> 8))
	cK = cJ&cI | 16
ac:
	an = *I(p.Add(a, v(u(c))+84))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	bj = base.I32_extend8_s(aC)
	if am == aC {
		goto t
	}
	if cK == bj {
		goto t
	}
	cL = an + 1
	if -1 < bj {
		aa = cL
		t = aC
		goto p
	}
	cM = i(*S(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 1))))
	cN = aC + cM&255<<7 + -128
	if -1 < cM {
		goto ad
	}
	aD = an + 3
	bk = 14
	cO = cN
ae:
	cP = -1
	cQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aD+cP)), 0, 1))))
	cR = i(j((cQ&255+cP)<<(uint(bk)%32)) + j(cO))
	if 0 <= cQ {
		aa = aD
		t = cR
		goto p
	}
	cS = bk + 7
	if cS != 35 {
		aD = aD + 1
		bk = cS
		cO = cR
		goto ae
	}
q:
	z = 0
i:
	bz = 1
	fY = *I(p.Add(a, v(u(f))+68))
	*I(p.Add(a, v(u(f))+68)) = fY + bz
	fZ = *I(p.Add(a, v(u(f))+16))
	bA = fZ + (fp - aB)
	*I(p.Add(a, v(u(f))+16)) = bA
	f0 = *I(p.Add(a, v(u(f))+60))
	if f0 != 0 {
		aV = bz
		goto o
	}
	f1 = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, u(f))) = f1 + bA>>31&bA
	if z == 0 {
		aV = bz
		goto o
	}
	if X == 0 {
		goto u
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	f4 = m.T0[f3].(func(*base.Module, i) i)(m, f2)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 != 0 {
		goto u
	}
	*J(p.Add(a, v(u(c))+32)) = Q
	*J(p.Add(a, v(u(c))+72)) = Q
	Fn66173(m, R, h, W, g, c+32)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	aW = R
	bV = 0
	bW = f
	aX = h
	a8 = av
	P = c
	bX = V
	bY = s
	ay = Q
	bZ = W
	b0 = z
	au = d
	b1 = X
	b2 = Y
	b3 = F
	b4 = G
	b5 = Z
	b6 = g
v:
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	if g0 != 0 {
		goto af
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 64, 8))) = ay
	Fn66174(m, b6, P+8, au)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
af:
	if bV == 0 {
		aY = aW
		b7 = bW
		aZ = aX
		a9 = a8
		ag = P
		eu = bX
		ev = bY
		eT = ay
		b8 = bZ
		k = b0
		ew = au
		ex = b1
		ey = b2
		ez = b3
		eA = b4
		eB = b5
		goto w
	}
	es = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 2))))
	if es == 0 {
		goto ag
	}
	et = aW + es
	g2 = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 4)))
	*I(p.Add(a, u(et))) = g2 | base.I32_wrap_i64(a8)
ag:
	aj = P
	ak = 0
	goto f
a:
	return 0
ah:
	eJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 2))))
	if eJ == 0 {
		aj = ag
		ak = k
		goto f
	}
	eK = aY + eJ
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(eK)), 0, 4)))
	*I(p.Add(a, u(eK))) = g5 | base.I32_wrap_i64(a9)
	aj = ag
	ak = k
	goto f
Q:
	fb = Fn66127(m, cm, F)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	g = fb
	goto R
V:
	ff = *I(p.Add(a, v(u(d))+20))
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	m.T0[fg].(func(*base.Module, i, i))(m, ff, l)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto g
U:
	cn = *I(p.Add(a, v(u(d))+20))
	co = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = co
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 0
	if cn == co {
		goto g
	}
	Fn66124(m, cn, l, 28821)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto g
T:
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 0
	goto g
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
	goto g
Z:
	fk = *I(p.Add(a, v(u(d))+20))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	m.T0[fl].(func(*base.Module, i, i))(m, fk, D)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto h
Y:
	cp = *I(p.Add(a, v(u(d))+20))
	cq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 4))) = cq
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 0
	if cp == cq {
		goto h
	}
	Fn66124(m, cp, D, 28821)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto h
X:
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 0
	goto h
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 0
	goto h
w:
	g3 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	if u(k) < u(g3) {
		goto ai
	}
	eC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 2))))
	if eC == 0 {
		aj = ag
		ak = k
		goto f
	}
	eD = aY + eC
	g4 = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 0, 4)))
	*I(p.Add(a, u(eD))) = g4 | base.I32_wrap_i64(a9)
	aj = ag
	ak = k
	goto f
o:
	aW = R
	bV = aV
	bW = f
	aX = h
	a8 = av
	P = c
	bX = V
	bY = s
	ay = Q
	bZ = W
	b0 = 0
	au = d
	b1 = X
	b2 = Y
	b3 = F
	b4 = G
	b5 = Z
	b6 = g
	goto v
aj:
	aV = 1
	goto o
aa:
	ct = c + 104
	cu = cs
	az = T + 2
	be = 7
ak:
	cv = -1
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(az+cv)), 0, 1))))
	bf = i(j((cw&255+cv)<<(uint(be)%32)) + j(cu))
	if 0 <= cw {
		bg = bf
		bh = az
		goto x
	}
	cx = be + 7
	if cx != 28 {
		cu = bf
		az = az + 1
		be = cx
		goto ak
	}
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 1))))
	if u(cy) <= 7 {
		goto al
	}
	cz = 0
	bg = cz
	bh = cz
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(ct)), 4, 4))) = bg
	*I(p.Add(a, u(ct))) = bh
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if cC == 0 {
		goto aj
	}
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	cD = fo
	bi = cC
	goto ab
al:
	aA = bf + cy<<28 + -268435456
	fn = base.B2i32(2147483631 < u(aA))
	if 2147483631 < u(aA) {
		goto am
	}
	cA = aA
an:
	if 2147483631 < u(aA) {
		goto ao
	}
	cB = T + 5
ap:
	bg = cA
	bh = cB
	goto x
am:
	cA = 0
	goto an
ao:
	cB = 0
	goto ap
s:
	fX = *I(p.Add(a, v(u(c))+84))
	z = fX
	goto i
b:
	fU = *I(p.Add(a, v(u(f))+72))
	fV = Fn66137(m, f, c+84, fU)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		goto ac
	}
	goto s
y:
	fu = base.B2i32(aE == am)
	if aE == am {
		goto aq
	}
	cW = base.I32_wrap_i64(j(v(a1)>>32)) & 65535
ar:
	n = g + cW
	if aE == am {
		goto as
	}
	K = cJ
at:
	switch K & 7 {
	default:
	case 1:
		goto au
	case 2:
		goto av
	case 3, 4:
		goto aw
	case 5:
		goto ax
	}
	ca = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ca <= -1 {
		goto ay
	}
	al = ca
	c0 = e + 1
az:
	*I(p.Add(a, v(u(c))+84)) = c0
	switch i(u(K)>>3) & 7 {
	default:
	case 1:
		goto aA
	case 2:
		goto aB
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(base.B2i32(al != 0))
	goto b
z:
	e = aa
	aE = t
	goto y
aC:
	cU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = cU
	cV = Fn66300(m, base.I64_extend_i32_u(t), c+104, aa, f)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = cV
	if cV == 0 {
		z = cU
		goto i
	}
	goto b
t:
	cT = an + 1
	*I(p.Add(a, v(u(c))+84)) = cT
	e = cT
	aE = bj
	goto y
p:
	*I(p.Add(a, v(u(c))+84)) = aa
	if t == am {
		goto z
	}
	if t == cK {
		goto z
	}
	if t == 0 {
		goto aD
	}
	if t&7 != 4 {
		goto aC
	}
aD:
	*I(p.Add(a, v(u(f))+60)) = t + -1
	z = aa
	goto i
ad:
	aa = an + 2
	t = cN
	goto p
aq:
	cW = 8
	goto ar
aw:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if K&56 != 24 {
		goto aE
	}
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	c4 = c3 & 255
	if c3 < 0 {
		goto aF
	}
	c5 = e + 1
	*I(p.Add(a, v(u(c))+84)) = c5
	df = c5
	dg = c4
aG:
	dh = Fn66132(m, f, df, dg, n)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = dh
	if dh == 0 {
		goto q
	}
	if K&64 == 0 {
		goto b
	}
	if a1&262144 == 0 {
		goto b
	}
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	fA = base.B2i32(aH < 0)
	if aH < 0 {
		goto aH
	}
	di = aH
aI:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = di
	fB = *I(p.Add(a, u(n)))
	if aH < 0 {
		goto aJ
	}
	dj = n
aK:
	*I(p.Add(a, v(u(c))+96)) = dj
	hf = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+56)) = hf
	dk = c + 56
	dl = 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 4, 4)))
	if aI == 0 {
		o = dl
		goto c
	}
	ao = *I(p.Add(a, u(dk)))
	ap = ao + aI
	if 8 <= aI {
		goto aL
	}
	ab = ao
	bt = ao
A:
	if u(ap) <= u(ab) {
		aL = ab
		goto B
	}
	dr = ap - bt
	aK = ab
	ds = dr
aM:
	fC = i(*S(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if fC < 0 {
		aL = aK
		goto B
	}
	dt = ds + -1
	if dt != 0 {
		aK = aK + 1
		ds = dt
		goto aM
	}
	aL = ab + dr
B:
	if u(ap) <= u(aL) {
		o = dl
		goto c
	}
	E = aL
aN:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if -1 < x {
		y = 1
		goto d
	}
	bu = ap - E
	if u(bu) < 2 {
		goto C
	}
	if 29 < u((x+62)&255) {
		goto C
	}
	fD = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 1, 1))))
	if fD < -64 {
		y = 2
		goto d
	}
C:
	L = 0
	if u(bu) < 3 {
		o = L
		goto c
	}
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 1, 1))))
	if -65 < aq {
		o = L
		goto c
	}
	fE = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 2, 1))))
	if -65 < fE {
		o = L
		goto c
	}
	aM = 3
	if u((x+31)&255) < 12 {
		y = aM
		goto d
	}
	if base.B2i32(x == -32)&base.B2i32(4294967199 < u(aq)) != 0 {
		y = aM
		goto d
	}
	if x&-2 == -18 {
		y = aM
		goto d
	}
	if base.B2i32(x == -19)&base.B2i32(u(aq) < 4294967200) != 0 {
		y = aM
		goto d
	}
	if bu == 3 {
		o = L
		goto c
	}
	fF = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 3, 1))))
	if -65 < fF {
		o = L
		goto c
	}
	bv = 4
	if u((x+15)&255) < 3 {
		y = bv
		goto d
	}
	fG = base.B2i32(4294967183 < u(aq))
	if base.B2i32(x == -16)&fG != 0 {
		y = bv
		goto d
	}
	if x != -12 {
		o = L
		goto c
	}
	if 4294967183 < u(aq) {
		o = L
		goto c
	}
	y = bv
d:
	du = E + y
	if u(du) < u(ap) {
		E = du
		goto aN
	}
	o = 1
c:
	if o != 0 {
		goto b
	}
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	fI = i(*H(p.Add(a, v(u(h))+22)))
	dv = 3
	dw = fH + h + fI<<(uint(dv)%32)
	fJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = fJ
	fK = i(*H(p.Add(a, v(u(h))+20)))
	dx = 8
	dy = 131064
	*I(p.Add(a, v(u(c))+104)) = dw + (fK+dx)&dy
	dz = c + 88
	fL = *I(p.Add(a, v(u(h))+24))
	fM = i(*H(p.Add(a, v(u(h))+22)))
	bw = fL + h + fM<<(uint(dv)%32)
	fN = *I(p.Add(a, v(u(h))+16))
	fO = base.I32_div_s(V-(fN+h), i(12))
	bx = fO + 1
	fP = i(*H(p.Add(a, v(u(h))+20)))
	dA = (fP + dx) & dy
	if bx == 0 {
		dF = dA
		goto aO
	}
	by = bw
	dB = bx
	dC = dA
aP:
	fQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	dD = dC + fQ
	dE = dB + -1
	if dE != 0 {
		by = by + 1
		dB = dE
		dC = dD
		goto aP
	}
	dF = dD
aO:
	fR = i(*S(p.Add(a, base.MemoryEA(m, v(u(bw+bx)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(dz)), 4, 4))) = fR
	*I(p.Add(a, u(dz))) = bw + dF
	hh = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+48)) = hh
	hi = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+40)) = hi
	dG = 0
	Fn66322(m, c+48, c+40, 348287, dG)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	z = dG
	goto i
au:
	he = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = he
	*I(p.Add(a, v(u(c))+84)) = e + 8
	goto b
ax:
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = fv
	*I(p.Add(a, v(u(c))+84)) = e + 4
	goto b
as:
	K = cH
	goto at
ay:
	g6 = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	a2 = g6<<7 | 127
	if a2 <= -1 {
		goto aQ
	}
	cZ = e + 2
	eM = a2
aR:
	al = eM & ca
	c0 = cZ
	goto az
aQ:
	g7 = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	a3 = g7<<14 | 16383
	if a3 <= -1 {
		goto aS
	}
	w = e + 3
	A = a2
	C = a3
e:
	cZ = w
	eM = A & C
	goto aR
aS:
	g8 = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	a4 = (g8<<21 | 2097151) & a2
	if !(a4 <= -1) {
		w = e + 4
		A = a4
		C = a3
		goto e
	}
	g9 = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	a5 = (g9<<28 | 268435455) & a3
	if !(a5 <= -1) {
		w = e + 5
		A = a4
		C = a5
		goto e
	}
	ha = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	a6 = (ha<<35 | 34359738367) & a4
	if !(a6 <= -1) {
		w = e + 6
		A = a6
		C = a5
		goto e
	}
	hb = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	a7 = (hb<<42 | 4398046511103) & a5
	if !(a7 <= -1) {
		w = e + 7
		A = a6
		C = a7
		goto e
	}
	hc = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))))
	aw = (hc<<49 | 562949953421311) & a6
	if !(aw <= -1) {
		w = e + 8
		A = aw
		C = a7
		goto e
	}
	hd = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	ax = (hd<<56 | 72057594037927935) & a7
	if !(ax <= -1) {
		w = e + 9
		A = aw
		C = ax
		goto e
	}
	cX = e + 10
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))))
	if bl == 1 {
		w = cX
		A = aw
		C = ax
		goto e
	}
	cY = 0
	if bl < cY {
		z = cY
		goto i
	}
	if bl&1 != 0 {
		goto aT
	}
	eL = ax & 9223372036854775807
aU:
	w = cX
	A = aw
	C = eL
	goto e
aT:
	eL = ax
	goto aU
aB:
	eN = 1
	if K&64 != 0 {
		goto aV
	}
	eO = al
aW:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = eO
	goto b
aA:
	bm = base.I32_wrap_i64(al)
	c1 = 1
	if K&64 != 0 {
		goto aX
	}
	c2 = bm
aY:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = c2
	goto b
aX:
	c2 = i(u(bm)>>(uint(c1)%32)) ^ (0 - bm&c1)
	goto aY
aV:
	eO = j(v(al)>>(uint(eN)%64)) ^ (0 - al&eN)
	goto aW
aE:
	dH = Fn66296(m, f, n, e)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = dH
	if dH == 0 {
		goto q
	}
	goto b
aF:
	c6 = c + 104
	c7 = c4
	aF = e + 2
	bn = 7
aZ:
	c8 = -1
	c9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aF+c8)), 0, 1))))
	bo = i(j((c9&255+c8)<<(uint(bn)%32)) + j(c7))
	if 0 <= c9 {
		bp = bo
		bq = aF
		goto D
	}
	da = bn + 7
	if da != 28 {
		c7 = bo
		aF = aF + 1
		bn = da
		goto aZ
	}
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if u(db) <= 7 {
		goto a0
	}
	dc = 0
	bp = dc
	bq = dc
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c6)), 4, 4))) = bp
	*I(p.Add(a, u(c6))) = bq
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	*I(p.Add(a, v(u(c))+84)) = br
	if br == 0 {
		goto q
	}
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	df = br
	dg = fx
	goto aG
a0:
	aG = bo + db<<28 + -268435456
	fw = base.B2i32(2147483631 < u(aG))
	if 2147483631 < u(aG) {
		goto a1
	}
	dd = aG
a2:
	if 2147483631 < u(aG) {
		goto a3
	}
	de = e + 5
a4:
	bp = dd
	bq = de
	goto D
a1:
	dd = 0
	goto a2
a3:
	de = 0
	goto a4
aH:
	di = fz
	goto aI
aJ:
	dj = fB
	goto aK
aL:
	aJ = ao
	dm = aI
	bs = ao
a5:
	hg = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	if hg&-9187201950435737472 != 0 {
		ab = aJ
		bt = bs
		goto A
	}
	dn = 8
	do = bs + dn
	dp = aJ + dn
	dq = dm + -8
	if 7 < dq {
		aJ = dp
		dm = dq
		bs = do
		goto a5
	}
	ab = dp
	bt = do
	goto A
u:
	switch G {
	default:
	case 1:
		goto a6
	case 2:
		goto a7
	case 3:
		goto a8
	}
	f7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	Fn66177(m, c+104, d, f7&1, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if bB == 0 {
		goto a9
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	Fn66178(m, d, f9, bB)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
j:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	Fn66180(m, d, ge, g)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = gg + 1
	at = bB
r:
	if at == 0 {
		aY = R
		b7 = f
		aZ = h
		a9 = av
		ag = c
		eu = V
		ev = s
		eT = Q
		b8 = W
		k = z
		ew = d
		ex = X
		ey = Y
		ez = F
		eA = G
		eB = Z
		goto w
	}
	aW = R
	bV = 0
	bW = f
	aX = h
	a8 = av
	P = c
	bX = V
	bY = s
	ay = Q
	bZ = W
	b0 = z
	au = d
	b1 = X
	b2 = Y
	b3 = F
	b4 = G
	b5 = Z
	b6 = at
	goto v
a8:
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	gB = base.B2i32(aN < 0)
	if aN < 0 {
		goto ba
	}
	d6 = aN
bb:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = d6
	gC = *I(p.Add(a, v(u(g))+8))
	if aN < 0 {
		goto bc
	}
	d7 = l
bd:
	*I(p.Add(a, v(u(c))+96)) = d7
	hl = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+24)) = hl
	ar = c + 104
	d8 = 0
	gD = m.G0
	q = gD - 32
	m.G0 = q
	eP = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	aO = base.I32_wrap_i64(eP)
	cb = 32
	cc = j(v(eP) >> (uint(cb) % 64))
	bN = base.I32_wrap_i64(cc)
	hm = Fn66222(m, base.I64_extend_i32_u(i(14735408)), aO, bN)
	a = m.M
	gE = *I(p.Add(a, v(u(d))+16))
	gF = *I(p.Add(a, v(u(d))+4))
	eQ = (hm + cc) * 3432918353
	hn = j(*U(p.Add(a, v(u(d))+8)))
	aP = (gF + -1) & base.I32_wrap_i64(j(v((eQ&4294967295^hn^j(v(eQ)>>(uint(cb)%64)))*-7046029254386353131)>>(uint(cb)%64)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(gE+aP<<2)), 0, 4)))
	d9 = bO & 1
	if bO == d8 {
		goto E
	}
	if d9 != 0 {
		goto E
	}
	N = bO
be:
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 19, 1))))
	gH = base.B2i32(aQ < 0)
	if aQ < 0 {
		goto bf
	}
	ea = aQ
bg:
	if ea != bN {
		goto F
	}
	gI = *I(p.Add(a, v(u(N))+8))
	if aQ < 0 {
		goto bh
	}
	eb = N + 8
bi:
	gJ = Fn9463(m, eb, aO, bN)
	a = m.M
	if gJ != 0 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = aP
	*I(p.Add(a, u(ar))) = N
G:
	m.G0 = q + 32
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if bP == 0 {
		goto bj
	}
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	Fn66190(m, d, gK, bP)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
k:
	gX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	Fn66192(m, d, gX, g)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = gZ + 1
	at = bP
	goto r
a7:
	hj = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	Fn66185(m, c+104, d, hj, 0)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if bJ == 0 {
		goto bk
	}
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	Fn66186(m, d, gt, bJ)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
l:
	gx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	Fn66188(m, d, gx, g)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = gz + 1
	at = bJ
	goto r
a6:
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn66181(m, c+104, d, gh, 0)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if bF == 0 {
		goto bl
	}
	gj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	Fn66182(m, d, gj, bF)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
m:
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	Fn66184(m, d, gp, g)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = gr + 1
	at = bF
	goto r
a9:
	dI = *I(p.Add(a, u(d)))
	bC = dI + 1
	ac = *I(p.Add(a, v(u(d))+4))
	dJ = ac * 12
	dK = i(u(dJ) >> 4)
	if u(bC) < u(dK) {
		goto bm
	}
	if 134217728 < u(ac) {
		goto j
	}
	dP = ac << 1
bn:
	Fn66179(m, d, dP)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = i(*B(p.Add(a, u(l))))
	Fn66177(m, c+104, d, gc&1, 0)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	goto j
bm:
	if u(ac) < 9 {
		goto j
	}
	if u(i(u(dJ)>>6)) < u(bC) {
		goto j
	}
	dL = 2
	dM = 0
bo:
	bD = dM + 1
	if u((dI+i(u(bC)>>(uint(dL)%32))+dL)<<(uint(bD)%32)) < u(dK) {
		dM = bD
		goto bo
	}
	dN = i(u(ac) >> (uint(bD) % 32))
	dO = 8
	if u(dO) < u(dN) {
		goto bp
	}
	bE = dO
bq:
	if bE == ac {
		goto j
	}
	dP = bE
	goto bn
bp:
	bE = dN
	goto bq
bl:
	dQ = *I(p.Add(a, u(d)))
	bG = dQ + 1
	ad = *I(p.Add(a, v(u(d))+4))
	dR = ad * 12
	dS = i(u(dR) >> 4)
	if u(bG) < u(dS) {
		goto br
	}
	if 134217728 < u(ad) {
		goto m
	}
	dX = ad << 1
bs:
	Fn66183(m, d, dX)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *I(p.Add(a, u(l)))
	Fn66181(m, c+104, d, gm, 0)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto m
br:
	if u(ad) < 9 {
		goto m
	}
	if u(i(u(dR)>>6)) < u(bG) {
		goto m
	}
	dT = 2
	dU = 0
bt:
	bH = dU + 1
	if u((dQ+i(u(bG)>>(uint(dT)%32))+dT)<<(uint(bH)%32)) < u(dS) {
		dU = bH
		goto bt
	}
	dV = i(u(ad) >> (uint(bH) % 32))
	dW = 8
	if u(dW) < u(dV) {
		goto bu
	}
	bI = dW
bv:
	if bI == ad {
		goto m
	}
	dX = bI
	goto bs
bu:
	bI = dV
	goto bv
bk:
	dY = *I(p.Add(a, u(d)))
	bK = dY + 1
	ae = *I(p.Add(a, v(u(d))+4))
	dZ = ae * 12
	d0 = i(u(dZ) >> 4)
	if u(bK) < u(d0) {
		goto bw
	}
	if 134217728 < u(ae) {
		goto l
	}
	d5 = ae << 1
bx:
	Fn66187(m, d, d5)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	hk = *J(p.Add(a, u(l)))
	Fn66185(m, c+104, d, hk, 0)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto l
bw:
	if u(ae) < 9 {
		goto l
	}
	if u(i(u(dZ)>>6)) < u(bK) {
		goto l
	}
	d1 = 2
	d2 = 0
by:
	bL = d2 + 1
	if u((dY+i(u(bK)>>(uint(d1)%32))+d1)<<(uint(bL)%32)) < u(d0) {
		d2 = bL
		goto by
	}
	d3 = i(u(ae) >> (uint(bL) % 32))
	d4 = 8
	if u(d4) < u(d3) {
		goto bz
	}
	bM = d4
bA:
	if bM == ae {
		goto l
	}
	d5 = bM
	goto bx
bz:
	bM = d3
	goto bA
ba:
	d6 = gA
	goto bb
bc:
	d7 = gC
	goto bd
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = aP
	*I(p.Add(a, u(ar))) = 0
	goto G
E:
	if d9 == 0 {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = cc
	*I(p.Add(a, v(u(q))+16)) = aO
	if aO != 0 {
		goto bB
	}
	*I(p.Add(a, v(u(q))+16)) = 9359917
bB:
	ho = *J(p.Add(a, base.MemoryEA(m, v(u(q+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = ho
	hp = *J(p.Add(a, v(u(q))+16))
	*J(p.Add(a, u(q))) = hp
	Fn66261(m, ar, d, aP, q, d8)
	a = m.M
	goto G
F:
	ec = *I(p.Add(a, u(N)))
	if ec != 0 {
		N = ec
		goto be
	}
	goto H
bf:
	ea = gG
	goto bg
bh:
	eb = gI
	goto bi
bj:
	ed = *I(p.Add(a, u(d)))
	bQ = ed + 1
	af = *I(p.Add(a, v(u(d))+4))
	ee = af * 12
	ef = i(u(ee) >> 4)
	if u(bQ) < u(ef) {
		goto bC
	}
	if 134217728 < u(af) {
		goto k
	}
	ek = af << 1
bD:
	Fn66191(m, d, ek)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *I(p.Add(a, v(u(g))+12))
	aR = i(*S(p.Add(a, v(u(g))+19)))
	gO = base.B2i32(aR < 0)
	if aR < 0 {
		goto bE
	}
	el = aR
bF:
	*I(p.Add(a, v(u(c))+92)) = el
	gP = *I(p.Add(a, v(u(g))+8))
	if aR < 0 {
		goto bG
	}
	em = l
bH:
	*I(p.Add(a, v(u(c))+88)) = em
	hq = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+16)) = hq
	as = c + 104
	en = 0
	gQ = m.G0
	r = gQ - 32
	m.G0 = r
	eR = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	aS = base.I32_wrap_i64(eR)
	cd = 32
	ce = j(v(eR) >> (uint(cd) % 64))
	bT = base.I32_wrap_i64(ce)
	hr = Fn66222(m, base.I64_extend_i32_u(i(14735408)), aS, bT)
	a = m.M
	gR = *I(p.Add(a, v(u(d))+16))
	gS = *I(p.Add(a, v(u(d))+4))
	eS = (hr + ce) * 3432918353
	hs = j(*U(p.Add(a, v(u(d))+8)))
	aT = (gS + -1) & base.I32_wrap_i64(j(v((eS&4294967295^hs^j(v(eS)>>(uint(cd)%64)))*-7046029254386353131)>>(uint(cd)%64)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(gR+aT<<2)), 0, 4)))
	eo = bU & 1
	if bU == en {
		goto I
	}
	if eo != 0 {
		goto I
	}
	O = bU
bI:
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 19, 1))))
	gU = base.B2i32(aU < 0)
	if aU < 0 {
		goto bJ
	}
	ep = aU
bK:
	if ep != bT {
		goto J
	}
	gV = *I(p.Add(a, v(u(O))+8))
	if aU < 0 {
		goto bL
	}
	eq = O + 8
bM:
	gW = Fn9463(m, eq, aS, bT)
	a = m.M
	if gW != 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = aT
	*I(p.Add(a, u(as))) = O
K:
	m.G0 = r + 32
	goto k
bC:
	if u(af) < 9 {
		goto k
	}
	if u(i(u(ee)>>6)) < u(bQ) {
		goto k
	}
	eg = 2
	eh = 0
bN:
	bR = eh + 1
	if u((ed+i(u(bQ)>>(uint(eg)%32))+eg)<<(uint(bR)%32)) < u(ef) {
		eh = bR
		goto bN
	}
	ei = i(u(af) >> (uint(bR) % 32))
	ej = 8
	if u(ej) < u(ei) {
		goto bO
	}
	bS = ej
bP:
	if bS == af {
		goto k
	}
	ek = bS
	goto bD
bO:
	bS = ei
	goto bP
bE:
	el = gN
	goto bF
bG:
	em = gP
	goto bH
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = aT
	*I(p.Add(a, u(as))) = 0
	goto K
I:
	if eo == 0 {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = ce
	*I(p.Add(a, v(u(r))+16)) = aS
	if aS != 0 {
		goto bQ
	}
	*I(p.Add(a, v(u(r))+16)) = 9359917
bQ:
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8))) = ht
	hu = *J(p.Add(a, v(u(r))+16))
	*J(p.Add(a, u(r))) = hu
	Fn66261(m, as, d, aT, r, en)
	a = m.M
	goto K
J:
	er = *I(p.Add(a, u(O)))
	if er != 0 {
		O = er
		goto bI
	}
	goto L
bJ:
	ep = gT
	goto bK
bL:
	eq = gV
	goto bM
ai:
	eE = k + 1
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if -1 < b9 {
		goto bR
	}
	eU = 255
	eF = i(*S(p.Add(a, base.MemoryEA(m, v(u(eE)), 0, 1))))
	eV = base.I64_extend_i32_u(b9)&eU<<57 | base.I64_extend_i32_u(eF)&eU
	if -1 < eF {
		goto bS
	}
	eG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	eW = base.I64_rotl(eV, j(57))&-1125899906842624 | base.I64_extend_i32_u(eG)&255
	if -1 < eG {
		goto bT
	}
	eH = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	eX = base.I64_rotl(eW, j(57))&-8796093022208 | base.I64_extend_i32_u(eH)&255
	if -1 < eH {
		goto bU
	}
	eY = j(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 1))))
	if 0 <= eY {
		goto bV
	}
	eI = 0
	ah = eI
	ai = eI
n:
	if ai == b8 {
		R = aY
		T = ah
		f = b7
		h = aZ
		av = a9
		c = ag
		V = eu
		s = ev
		Q = eT
		W = b8
		d = ew
		X = ex
		Y = ey
		F = ez
		G = eA
		Z = eB
		goto P
	}
	goto ah
bR:
	ah = eE
	ai = b9 & 255
	goto n
bS:
	ah = k + 2
	ai = base.I32_wrap_i64(base.I64_rotl(eV, j(7)))
	goto n
bT:
	ah = k + 3
	ai = base.I32_wrap_i64(base.I64_rotl(eW, j(14)))
	goto n
bU:
	ah = k + 4
	ai = base.I32_wrap_i64(base.I64_rotl(eX, j(21)))
	goto n
bV:
	ah = k + 5
	ai = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(eX, j(57))&-68719476736|eY, j(28)))
	goto n
}
