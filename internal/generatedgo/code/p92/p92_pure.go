package p92

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p91"
	p "unsafe"
)

func Fn888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, bF, b, bG, ad, ae, s, bH, af, bI, ag, bJ, bK, ah, bL, ai i
	var bM, bN, bO, t, w, aj, ak, al, am, an, ao, bP, bQ, bR, ap, bS i
	var bT, bU, bV, bW, aq, bX, ar, bY, as, j, bZ, b0, b1, b2, at, b3 i
	var b4, au, b5, b6, b7, av, b8, e, aw, x, ax, ay, az, k, aA, aB i
	var y, b9, ca, aC, cb, d, cc, cd, aD, ce, z, cf, cg, aE, ch, aF i
	var f, ci, cj, aG, ck, aH, aI, aJ, aK, aL, A, cl, cm, C, aM, D i
	var cn, co, cp, aN, cq, cr, cs, ct, cu, cv, E, cw, cx, aO, aP, cy i
	var cz, aQ, cA, cB, cC, F, G, H, aR, aS, aT, aU, aV, K, cD, cE i
	var aW, cF, cG, cH, cI, c, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS i
	var aX, cT, cU, cV, cW, cX, cY, cZ, c0, aY, c1, l, c2, c3, c4, c5 i
	var c6, c7, c8, c9, da, aZ, a0, a1, g, db, dc, L, a2, a3, dd, de i
	var n, o, N, df, dg, dh, a4, a5, di, dj, a6, dk, dl, a7, dm, a8 i
	var dn, do, a9, dp, dq, dr, ds, ba, dt, du, bb, bc, dv, bd, dw, dx i
	var dy, be, bf, bg, dz, dA, dB, bh, bi, O, dC, dD, P, Q, R, bj i
	var bk, bl, bm, bn, S, dE, bo, dF, dG, T, dH, q, V, dI, W, X i
	var Y, bp, bq, br, bs, bt, Z, dJ, dK, bu, dL, dM, dN, dO, dP, dQ i
	var dR, h, dS, bv, dT, dU, bw, dV, dW, r, aa, dX, dY, dZ, bx, d0 i
	var d1, d2, d3, d4, by, d5, d6, d7, d8, d9, bz, ea, eb, bA, ec, ed i
	var bB, bC, ee, bD, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq i
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, bE, eB, eC, eD, ab i
	_, _ = cO, dO
	ac = 0
	bF = m.G0
	b = bF - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = ac
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ad = b + 8
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(ae) < 2 {
		ag = ac
		goto B
	}
	s = *I(p.Add(a, u(l1)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	af = bH << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = af
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = ae + -2
	*I(p.Add(a, u(l1))) = s + 2
	*I(p.Add(a, u(ad))) = af | bI
	ag = 1
B:
	if ag != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn2573(m, 522379, 1483, 254802)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ah = 0
	Fn863(m, l0, 50, 159, ah, ah)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
b:
	eC = *I(p.Add(a, v(u(b))+4))
	Fn3734(m, eC, 522379, 1833)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
D:
	ab = 0
j:
	m.G0 = b + 32
	return ab
C:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if bM != 772 {
		goto d
	}
	if ai != 771 {
		goto d
	}
	bN = *I(p.Add(a, v(u(l1))+4))
	if u(bN) < 32 {
		goto d
	}
	bO = *I(p.Add(a, u(l1)))
	t = 9374768
	w = bO
	aj = 32
E:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ak != al {
		goto F
	}
	am = 1
	an = aj + -1
	if an != 0 {
		t = t + am
		w = w + am
		aj = an
		goto E
	}
	ao = 0
G:
	if ao != 0 {
		goto d
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if bP == 0 {
		goto H
	}
	Fn2571(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn2573(m, 522379, 1493, 254802)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ap = 0
	Fn863(m, l0, 10, 244, ap, ap)
	a = m.M
	bS = m.ExcPending
	if bS == 0 {
		goto b
	}
a:
	return 0
k:
	aw = b + 20
	x = 0
	ax = *I(p.Add(a, v(u(l1))+4))
	if ax == x {
		y = x
		goto l
	}
	ay = ax + -1
	az = *I(p.Add(a, u(l1)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if u(ay) < u(k) {
		y = x
		goto l
	}
	*I(p.Add(a, v(u(l1))+4)) = ay - k
	aA = 1
	aB = az + aA
	*I(p.Add(a, u(l1))) = aB + k
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = k
	*I(p.Add(a, u(aw))) = aB
	y = aA
l:
	if y != 0 {
		goto I
	}
	Fn2571(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn2573(m, 522379, 1516, 254802)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aC = 0
	Fn863(m, l0, 50, 159, aC, aC)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
J:
	Fn2571(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn2573(m, 522379, 1504, 254802)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	av = 0
	Fn863(m, l0, 50, 159, av, av)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
d:
	as = 0
	j = 32
	bZ = *I(p.Add(a, v(u(l1))+4))
	if u(bZ) < u(j) {
		at = as
		goto K
	}
	b0 = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, l0+224, b0, j)
	b1 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = b1 + j
	b2 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = b2 - j
	at = 1
K:
	if at != 0 {
		e = as
		goto k
	}
	Fn2571(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn2573(m, 522379, 1509, 254802)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	au = 0
	Fn863(m, l0, 50, 159, au, au)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
F:
	ao = ak - al
	goto G
H:
	*I(p.Add(a, v(u(l0))+1840)) = 1
	bT = Fn626(m, l0, 772)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto L
	}
	Fn2571(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn2573(m, 522379, 1499, 254802)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aq = 0
	Fn863(m, l0, 80, 786691, aq, aq)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
L:
	ar = *I(p.Add(a, v(u(l1))+4))
	if u(ar) < 32 {
		goto J
	}
	*I(p.Add(a, v(u(l1))+4)) = ar + -32
	bY = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = bY + 32
	e = 1
	goto k
I:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if u(d) < 33 {
		goto M
	}
	Fn2571(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn2573(m, 522379, 1522, 254802)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aD = 0
	Fn863(m, l0, 47, 300, aD, aD)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
M:
	z = *I(p.Add(a, v(u(l1))+4))
	if 1 < u(z) {
		goto N
	}
	Fn2571(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn2573(m, 522379, 1527, 254802)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aE = 0
	Fn863(m, l0, 50, 159, aE, aE)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
N:
	aF = z + -2
	*I(p.Add(a, v(u(l1))+4)) = aF
	f = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = f + 2
	if aF != 0 {
		goto O
	}
	Fn2571(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	Fn2573(m, 522379, 1532, 254802)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aG = 0
	Fn863(m, l0, 50, 159, aG, aG)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
O:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	aI = z + -3
	*I(p.Add(a, v(u(l1))+4)) = aI
	*I(p.Add(a, u(l1))) = f + 3
	if e|base.B2i32(aI != 0) != 0 {
		goto P
	}
	*J(p.Add(a, v(u(b))+12)) = 0
Q:
	if e != 0 {
		goto R
	}
	cr = Fn715(m, l0, b+12, 768, b+4, 0, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto b
	}
	ct = *I(p.Add(a, v(u(b))+4))
	cu = Fn963(m, l0, ai, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto b
	}
R:
	E = *I(p.Add(a, v(u(l0))+12))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 116, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 40, 4)))
	aO = cx & 8
	if aO != 0 {
		goto m
	}
	aP = *I(p.Add(a, u(E)))
	if aP < 772 {
		goto m
	}
	if e|base.B2i32(aP != 65536) != 0 {
		goto n
	}
S:
	if e == 0 {
		goto o
	}
	cG = Fn901(m, l0, f)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if cI != 7 {
		goto T
	}
	c = 0
	cJ = Fn616(m, l0, 65536, 1, c, c, c, c, c, c, c, c, c, c, c, c, c, c, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto c
	}
T:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2336, 4)))
	cM = *I(p.Add(a, v(u(l0))+2328))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 48, 4)))
	cO = m.T0[cN].(func(*base.Module, i, i) i)(m, cL, 772)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn715(m, l0, b+12, 2048, b+28, 0, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto c
	}
	cS = *I(p.Add(a, v(u(b))+28))
	aX = 0
	cT = Fn717(m, l0, 2048, cS, aX, aX, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto c
	}
	cV = *I(p.Add(a, v(u(b))+28))
	Fn3734(m, cV, 522379, 1867)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 0
	cX = *I(p.Add(a, v(u(l0))+2216))
	if cX != 0 {
		goto p
	}
	cY = *I(p.Add(a, v(u(l0))+608))
	if cY == 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn2573(m, 522379, 1875, 64781)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aY = 0
	Fn863(m, l0, 47, 214, aY, aY)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
c:
	c9 = *I(p.Add(a, v(u(b))+28))
	Fn3734(m, c9, 522379, 1902)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto D
P:
	aJ = b + 12
	aK = 0
	aL = *I(p.Add(a, v(u(l1))+4))
	if u(aL) < 2 {
		D = aK
		goto q
	}
	A = *I(p.Add(a, u(l1)))
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	C = cl<<8 | cm
	if aL+-2 != C {
		D = aK
		goto q
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	aM = A + 2
	*I(p.Add(a, u(l1))) = aM + C
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4))) = C
	*I(p.Add(a, u(aJ))) = aM
	D = 1
q:
	if D == 0 {
		goto U
	}
	cn = *I(p.Add(a, v(u(l1))+4))
	if cn == 0 {
		goto Q
	}
U:
	Fn2571(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn2573(m, 522379, 1541, 254802)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aN = 0
	Fn863(m, l0, 50, 271, aN, aN)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
o:
	aZ = 256
	if aO != 0 {
		g = aZ
		goto r
	}
	a0 = *I(p.Add(a, u(E)))
	if a0 < 772 {
		g = aZ
		goto r
	}
	if a0 == 65536 {
		goto V
	}
	a1 = 512
W:
	g = a1
r:
	db = *I(p.Add(a, v(u(b))+4))
	dc = m.G0
	L = dc - 16
	m.G0 = L
	a2 = 1
	if g&128 != 0 {
		goto X
	}
	a3 = i(u(g^-1)>>7) & 2
Y:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 72, 4)))
	n = 0
	o = db + 16
	N = 9373620
Z:
	if de+29 == n {
		a6 = a2
		goto s
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(o+-8)), 0, 4)))
	if df == 0 {
		goto aa
	}
	if u(n) < 29 {
		a5 = N
		goto ab
	}
	dg = *I(p.Add(a, v(u(l0))+1768))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	a4 = Fn794(m, dg+68, a3, dh, L+12)
	a = m.M
	if a4 == 0 {
		goto t
	}
	a5 = a4 + 8
ab:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	dj = Fn713(m, l0, di, g)
	a = m.M
	if dj == 0 {
		goto t
	}
aa:
	n = n + 1
	o = o + 24
	N = N + 32
	goto Z
n:
	if aH&255 == 0 {
		goto ac
	}
	Fn2571(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn2573(m, 522379, 1563, 254802)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aQ = 0
	Fn863(m, l0, 47, 341, aQ, aQ)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto b
m:
	if e == 0 {
		goto o
	}
	goto n
ac:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1932, 4)))
	if d != cB {
		goto ad
	}
	cC = *I(p.Add(a, v(u(b))+20))
	F = 0
	if d == F {
		K = F
		goto u
	}
	G = cC
	H = l0 + 1900
	aR = d
ae:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if aS != aT {
		goto af
	}
	aU = 1
	aV = aR + -1
	if aV != 0 {
		G = G + aU
		H = H + aU
		aR = aV
		goto ae
	}
	K = F
u:
	if K == 0 {
		goto S
	}
ad:
	Fn2571(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn2573(m, 522379, 1571, 254802)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aW = 0
	Fn863(m, l0, 47, 999, aW, aW)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
af:
	K = aS - aT
	goto u
p:
	l = 0
	c2 = Fn966(m, l0, l, l, l, l)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto c
	}
	c4 = *I(p.Add(a, v(u(l0))+168))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 4, 4)))
	c6 = *I(p.Add(a, v(u(l0))+176))
	c7 = Fn138(m, l0, c5, c6+4)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		ab = 1
		goto j
	}
	goto c
V:
	a1 = 256
	goto W
ag:
	*I(p.Add(a, v(u(l0))+936)) = 0
	a8 = *I(p.Add(a, v(u(l0))+12))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 116, 4)))
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(dn)), 40, 1))))
	if do&8 != 0 {
		goto g
	}
	a9 = *I(p.Add(a, u(a8)))
	if a9 < 772 {
		goto g
	}
	if a9 == 65536 {
		goto g
	}
	dp = Fn619(m, l0+2312)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		goto ah
	}
	Fn2571(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn2573(m, 522379, 1605, 254802)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ba = 0
	Fn863(m, l0, 10, 182, ba, ba)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
ai:
	if a6 != 0 {
		goto ag
	}
	Fn2571(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn2573(m, 522379, 1592, 254802)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	a7 = 0
	Fn863(m, l0, 47, 110, a7, a7)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto b
X:
	a3 = a2
	goto Y
s:
	m.G0 = L + 16
	goto ai
aj:
	a6 = 0
	goto s
t:
	goto aj
v:
	Fn2571(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	Fn2573(m, 522379, 1647, 254802)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bE = 0
	Fn863(m, l0, 80, 786691, bE, bE)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto b
e:
	aa = *I(p.Add(a, v(u(l0))+36))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aa == dX {
		goto ak
	}
	Fn2571(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn2573(m, 522379, 1703, 254802)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bx = 0
	Fn863(m, l0, 70, 210, bx, bx)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
al:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 584, 4)))
	if dM == 0 {
		h = T
		goto am
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	dO = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, dN, i(92), 4))), base.Ui32(i(1))))
	dP = Fn460(m, l0, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP == 0 {
		goto b
	}
	dR = *I(p.Add(a, v(u(l0))+1880))
	h = dR
am:
	dS = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = dS
	bv = *I(p.Add(a, v(u(l0))+12))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 116, 4)))
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(dT)), 40, 1))))
	if dU&8 != 0 {
		goto w
	}
	bw = *I(p.Add(a, u(bv)))
	if bw < 772 {
		goto w
	}
	if bw != 65536 {
		r = h
		goto e
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 584, 4))) = d
	if d == 0 {
		r = h
		goto e
	}
	if d == 0 {
		goto an
	}
	dV = *I(p.Add(a, v(u(b))+20))
	base.MemoryCopy(m, h+588, dV, d)
an:
	dW = *I(p.Add(a, v(u(l0))+1880))
	r = dW
	goto e
x:
	V = *I(p.Add(a, v(u(l0))+1844))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 620, 4)))
	if V != dI {
		goto ao
	}
	W = 0
	if V == W {
		Z = W
		goto y
	}
	X = q + 624
	Y = l0 + 1848
	bp = V
ap:
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if bq != br {
		goto aq
	}
	bs = 1
	bt = bp + -1
	if bt != 0 {
		X = X + bs
		Y = Y + bs
		bp = bt
		goto ap
	}
	Z = W
y:
	if Z == 0 {
		r = q
		goto e
	}
ao:
	Fn2571(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn2573(m, 522379, 1665, 254802)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bu = 0
	Fn863(m, l0, 47, 272, bu, bu)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	dH = *I(p.Add(a, v(u(l0))+936))
	if dH == 0 {
		goto al
	}
	q = T
	goto x
ah:
	dE = *I(p.Add(a, v(u(b))+4))
	bo = 0
	dF = Fn716(m, l0, 28, 512, dE, bo, bo)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		goto b
	}
	goto f
g:
	du = *I(p.Add(a, v(u(l0))+36))
	if du < 769 {
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2172, 4)))
	if bb == 0 {
		goto h
	}
	bc = *I(p.Add(a, v(u(l0))+1880))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 732, 4)))
	if dv == 0 {
		goto h
	}
	bd = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = bd
	*I(p.Add(a, u(b))) = 512
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2176, 4)))
	dx = m.T0[bb].(func(*base.Module, i, i, i, i, i, i) i)(m, bG, bc+72, b, bd, b+28, dw)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto v
	}
	be = *I(p.Add(a, u(b)))
	if be < 1 {
		goto v
	}
	bf = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4))) = be
	bg = *I(p.Add(a, v(u(b))+28))
	if bg != 0 {
		bh = bg
		bi = bf
		goto ar
	}
	dz = Fn248(m, l0, f, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *I(p.Add(a, v(u(l0))+1880))
	bh = dz
	bi = dB
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(bi)), 708, 4))) = bh
h:
	if d == 0 {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 584, 4)))
	if d != dC {
		goto f
	}
	dD = *I(p.Add(a, v(u(b))+20))
	P = 0
	if d == P {
		S = P
		goto z
	}
	Q = dD
	R = O + 588
	bj = d
as:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if bk != bl {
		goto at
	}
	bm = 1
	bn = bj + -1
	if bn != 0 {
		Q = Q + bm
		R = R + bm
		bj = bn
		goto as
	}
	S = P
z:
	if S != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+936)) = 1
	q = O
	goto x
at:
	S = bk - bl
	goto z
aq:
	Z = bq - br
	goto y
ak:
	*I(p.Add(a, v(u(l0))+748)) = aa
	*I(p.Add(a, v(u(l0))+744)) = aa
	d1 = Fn901(m, l0, f)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		goto b
	}
	if aH&255 == 0 {
		goto au
	}
	Fn2571(m)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn2573(m, 522379, 1721, 254802)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	by = 0
	Fn863(m, l0, 47, 257, by, by)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto b
au:
	d6 = *I(p.Add(a, v(u(l0))+1880))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 704, 4)))
	if d7 == 0 {
		goto av
	}
	Fn2571(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn2573(m, 522379, 1729, 254802)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bz = 0
	Fn863(m, l0, 40, 340, bz, bz)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto b
av:
	eb = *I(p.Add(a, v(u(b))+4))
	bA = 0
	ec = Fn717(m, l0, g, eb, bA, bA, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		goto b
	}
	bB = *I(p.Add(a, v(u(l0))+12))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 116, 4)))
	ee = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 40, 1))))
	if ee&8 != 0 {
		goto i
	}
	bD = *I(p.Add(a, u(bB)))
	if bD < 772 {
		goto i
	}
	if bD == 65536 {
		goto i
	}
	ef = *I(p.Add(a, u(bC)))
	eg = m.T0[ef].(func(*base.Module, i) i)(m, l0)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		goto b
	}
	ei = Fn580(m, l0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		goto b
	}
	ek = i(*B(p.Add(a, v(u(l0))+221)))
	if ek&32 != 0 {
		goto aw
	}
	el = *I(p.Add(a, v(u(l0))+164))
	if el != 0 {
		goto A
	}
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1986, 1))))
	if em&16 != 0 {
		goto A
	}
aw:
	en = *I(p.Add(a, v(u(l0))+12))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(en)), 116, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 8, 4)))
	eq = m.T0[ep].(func(*base.Module, i, i) i)(m, l0, 146)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto b
	}
A:
	es = *I(p.Add(a, v(u(l0))+12))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 116, 4)))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 8, 4)))
	ev = m.T0[eu].(func(*base.Module, i, i) i)(m, l0, 145)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		goto b
	}
i:
	ex = *I(p.Add(a, v(u(b))+4))
	Fn3734(m, ex, 522379, 1830)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ab = 3
	goto j
}
func Fn8657(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, g, r, ac, s, d, P, f, D, Q, j, ad, R, E, F, T i
	var t, ae, w, U, af, ag, G, ah, x, ai, l, n, V, y, aj, J i
	var ak, K, L, W, al, am, z, o, A, X, C, Y, N, q, O, an i
	var Z, aa, ao, ab, ap, c, aq, ar i
	e = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == r {
		c = e
		goto a
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ac != 83 {
		c = e
		goto a
	}
	s = g + 1
	*I(p.Add(a, u(l0))) = s
	if r == s {
		c = e
		goto a
	}
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if d < 97 {
		goto h
	}
	if 122 < u(d) {
		goto d
	}
	P = 0
	switch d&255 + -97 {
	case 0:
		f = P
		goto b
	case 1:
		goto i
	default:
		c = P
	case 3:
		goto j
	case 8:
		goto k
	case 14:
		goto l
	case 18:
		goto m
	}
a:
	return c
e:
	Fn9185(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if u(d) < 58 {
		goto o
	}
	if 25 < u((d+-65)&255) {
		c = e
		goto a
	}
o:
	z = 0
	o = s
p:
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if A < 48 {
		N = z
		q = o
		goto f
	}
	if 58 <= u(A) {
		goto q
	}
	X = -48
r:
	C = o + 1
	*I(p.Add(a, u(l0))) = C
	Y = z*36 + A&255 + X
	if C != r {
		z = Y
		o = C
		goto p
	}
	N = Y
	q = C
f:
	O = 0
	if q == r {
		c = O
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if an != 95 {
		c = O
		goto a
	}
	Z = 1
	*I(p.Add(a, u(l0))) = q + Z
	aa = N + Z
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	ab = *I(p.Add(a, v(u(l0))+148))
	if u((ao-ab)>>2) <= u(aa) {
		c = O
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ab+aa<<2)), 0, 4)))
	c = ap
	goto a
h:
	if d != 95 {
		goto s
	}
	*I(p.Add(a, u(l0))) = g + 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if W == al {
		c = e
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	return am
b:
	*I(p.Add(a, u(l0))) = g + 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if u(Q+-4072) <= 4294963207 {
		goto t
	}
	E = Q
	F = D
u:
	T = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = E + T
	t = F + E
	ae = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 1))) = b(ae)
	*I(p.Add(a, base.MemoryEA(m, v(u(t+T)), 0, 4))) = f
	w = t + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 9702576
	U = t + 13
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	ag = af&61440 | 1344
	*H(p.Add(a, u(U))) = h(ag)
	G = Fn8683(m, l0, w)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if G == w {
		c = w
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+152))
	ai = *I(p.Add(a, v(u(l0))+156))
	if x != ai {
		L = x
		goto v
	}
	l = *I(p.Add(a, v(u(l0))+148))
	n = x - l
	V = n << 1
	if l != l0+160 {
		goto w
	}
	y = Fn9055(m, V)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if y == 0 {
		goto e
	}
	if x == l {
		goto g
	}
	if n == 0 {
		goto g
	}
	base.MemoryCopy(m, y, l, n)
g:
	*I(p.Add(a, v(u(l0))+148)) = y
	K = y
x:
	*I(p.Add(a, v(u(l0))+156)) = K + n>>1<<2
	L = K + n
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = G
	*I(p.Add(a, v(u(l0))+152)) = L + 4
	return G
m:
	f = 2
	goto b
l:
	f = 4
	goto b
k:
	f = 3
	goto b
j:
	f = 5
	goto b
i:
	f = 1
	goto b
t:
	j = Fn9055(m, 4096)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if j == 0 {
		goto n
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = R
	*I(p.Add(a, u(j))) = D
	*I(p.Add(a, v(u(l0))+v(k[0]))) = j
	E = R
	F = j
	goto u
c:
	return 0
w:
	J = Fn9061(m, l, V)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+148)) = J
	if J == 0 {
		goto e
	}
	K = J
	goto x
s:
	if d < 48 {
		c = e
		goto a
	}
	goto d
q:
	if 25 < u((A+-65)&255) {
		N = z
		q = o
		goto f
	}
	X = -55
	goto r
}
func Fn22546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, l, A, c, n, e, o, q, d, C, r, D, s, E, F i
	var G, H, f, t, g, K, L, w, N, O, h i
	var P, Q, x, k, y j
	z = m.G0
	b = z - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+4))
	c = A
	n = l << 2
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	x = P & Q
	if x == 0 {
		f = o
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if q == 0 {
		f = o
		goto b
	}
	d = 0
	k = 0
g:
	if j(v(x)>>(uint(k)%64))&1 == 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(e))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C+d)), 0, 4)))
	if r == 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l3))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(D+d)), 0, 4)))
	if s == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 3, 1))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 3, 1))))
	if F != H {
		goto a
	}
	t = 1
h:
	if t == 0 {
		goto i
	}
	g = Fn22644(m, l1, l2, e, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = g
	if g != 0 {
		goto j
	}
	h = 1
e:
	m.G0 = b + 16
	return h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	N = Fn22545(m, l0, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	h = 0 - N
	goto e
i:
	w = n + -4
	if w != 0 {
		c = c + 4
		n = w
		goto f
	}
	goto c
b:
	t = f
	goto h
k:
	f = 0
	goto b
a:
	y = k + 1
	if base.I64_extend_i32_u(q) != y {
		d = d + 4
		k = y
		goto g
	}
	goto k
d:
	return 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = base.B2i32(L == 1)
	goto e
}
func Fn22547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, b, d, h, e, j, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l3))+4))
	b = g
	d = c << 2
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = Fn22546(m, l0, l1, l2, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if e != 0 {
		goto d
	}
	f = d + -4
	if f != 0 {
		b = b + 4
		d = f
		goto b
	}
a:
	return 0
d:
	return e
c:
	return 0
}
func Fn22644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, e, aS, aT, aU, W, X, aV, A, aW, Y, aX, C, Z, aa, aY i
	var ab, ac, ad, aZ, ae, a0, D, af, ag, a1, ah, k, ai, aj, l, a2 i
	var ak, a3, al, a4, a5, a6, a7, E, am, an, a8, a9, ao, f, ap, aq i
	var ar, n, ba, as, bb, at, o, bc, q, bd, au, av, F, be, bf, g i
	var bg, aw, bh, r, G, ax, bi, bj, s, ay, az, bk, t, H, aA, bl i
	var bm, w, aB, bn, aC, bo, bp, bq, br, bs, bt, aD, bu, bv, bw, K i
	var bx, by, d, bz, x, bA, bB, bC, bD, bE, bF, bG, bH, h, L, aE i
	var bI, y, N, aF, bJ, bK, z, aG, bL, aH, bM, bN, bO, bP, bQ, bR i
	var bS, bT, aI, bU, bV, bW, bX, bY, bZ, b0, b1, aJ, b2, b3, b4, b5 i
	var b6, c i
	var b7, b8, aK, O, aL, aM, P, Q, R, aN, b9, S, ca, aO, T, cb j
	var aP, V, cc, aQ j
	aR = m.G0
	e = aR - 16
	m.G0 = e
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if aS != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	W = aT | aU
	*B(p.Add(a, v(u(l3))+4)) = b(W)
	*B(p.Add(a, v(u(l2))+4)) = b(W)
	X = *I(p.Add(a, u(l2)))
	if X != 0 {
		goto p
	}
	c = l3
a:
	m.G0 = e + 16
	return c
c:
	c = 0
	goto a
p:
	aV = *I(p.Add(a, u(l3)))
	switch aV {
	case 0:
		goto q
	case 1:
		c = l3
		goto a
	default:
	}
	if X != 1 {
		goto r
	}
q:
	c = l2
	goto a
r:
	A = l2 + 32
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if aW == 14814388 {
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+24))
	if Y == 0 {
		goto e
	}
	aX = *I(p.Add(a, v(u(l2))+12))
	C = aX
	Z = Y
s:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aa == 0 {
		goto g
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if aY != 2 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4))) = A
	*I(p.Add(a, v(u(l2))+32)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 0
e:
	ac = l3 + 32
	ad = 1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	if aZ == 14814388 {
		k = ad
		goto h
	}
	ae = *I(p.Add(a, v(u(l0))+24))
	if ae == 0 {
		goto i
	}
	a0 = *I(p.Add(a, v(u(l3))+12))
	D = a0
	af = ae
t:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if ag == 0 {
		goto j
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if a1 != 2 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4))) = ac
	*I(p.Add(a, v(u(l3))+32)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	k = ad
h:
	ai = 0
	b7 = *J(p.Add(a, v(u(l3))+24))
	b8 = *J(p.Add(a, v(u(l2))+24))
	aK = b7 & b8
	if aK == 0 {
		E = ai
		goto f
	}
	aj = *I(p.Add(a, v(u(l0))+24))
	if aj == 0 {
		E = ai
		goto f
	}
	l = 0
	O = 0
u:
	if j(v(aK)>>(uint(O)%64))&1 == 0 {
		goto d
	}
	a2 = *I(p.Add(a, v(u(l2))+12))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(a2+l)), 0, 4)))
	if ak == 0 {
		goto d
	}
	a3 = *I(p.Add(a, v(u(l3))+12))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(a3+l)), 0, 4)))
	if al == 0 {
		goto d
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 3, 1))))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 3, 1))))
	if a5 != a7 {
		goto d
	}
	am = 1
v:
	if am == 0 {
		goto w
	}
	an = 0
	a8 = *I(p.Add(a, v(u(l0))+24))
	if a8 == an {
		c = an
		goto a
	}
	a9 = *I(p.Add(a, v(u(l2))+12))
	aM = 0
	ao = 0
	f = ao
	ap = ao
	aq = a9
	P = aM
	Q = aM
x:
	ar = aq + f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if n == 0 {
		goto y
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, v(u(n))+8)) = ba + -1
y:
	as = 0
	*I(p.Add(a, u(ar))) = as
	bb = *I(p.Add(a, v(u(l3))+12))
	at = bb + f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if o == as {
		goto z
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(o))+8)) = bc + -1
z:
	*I(p.Add(a, u(at))) = 0
	q = Fn22645(m, l0, n, o)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	au = *I(p.Add(a, v(u(l2))+12))
	av = au + f
	F = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if F == 0 {
		goto A
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(F))+8)) = be + -1
A:
	*I(p.Add(a, u(av))) = q
	if q == 0 {
		g = ap
		R = Q
		goto B
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(q))+8)) = bf + 1
	g = l2
	R = Q | j(1)<<(uint(P)%64)
B:
	aN = P + 1
	b9 = j(*U(p.Add(a, v(u(l0))+24)))
	if v(aN) < v(b9) {
		f = f + 4
		ap = g
		aq = au
		P = aN
		Q = R
		goto x
	}
	if g == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = R
	c = g
	goto a
g:
	ab = Z + -1
	if ab != 0 {
		C = C + 4
		Z = ab
		goto s
	}
	goto e
i:
	k = 0
	goto h
j:
	ah = af + -1
	if ah != 0 {
		D = D + 4
		af = ah
		goto t
	}
	goto i
w:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bg != 14814388 {
		goto C
	}
	if k != 0 {
		goto D
	}
	h = l2
	L = l3
E:
	if l1 == 0 {
		goto k
	}
	aE = *I(p.Add(a, v(u(l0))+24))
	if aE == 0 {
		aG = 1
		goto F
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	y = bI
	V = 0
	N = 0
G:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if aF == 0 {
		z = N
		goto l
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 3, 1))))
	if bK != 0 {
		goto H
	}
	z = 1
l:
	aQ = V + 1
	if base.I64_extend_i32_u(aE) != aQ {
		y = y + 4
		V = aQ
		N = z
		goto G
	}
	aG = z ^ 1
F:
	if aG&1 == 0 {
		goto k
	}
	bL = *I(p.Add(a, v(u(l0))+20))
	aH = Fn9898(m, 64, bL, 9685386)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if aH == 0 {
		c = 0
		goto a
	}
	bN = *I(p.Add(a, v(u(l0))+20))
	bO = *I(p.Add(a, v(u(l0))+24))
	bP = Fn22647(m, aH, bN, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	c = bP
	goto a
f:
	am = E
	goto v
I:
	E = 0
	goto f
d:
	aL = O + 1
	if base.I64_extend_i32_u(aj) != aL {
		l = l + 4
		O = aL
		goto u
	}
	goto I
b:
	return 0
k:
	bZ = Fn22650(m, l0, l1, L+32, h)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if bZ == 0 {
		c = L
		goto a
	}
	b1 = *I(p.Add(a, v(u(l0))+20))
	aJ = Fn9898(m, 64, b1, 9685386)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if aJ == 0 {
		c = 0
		goto a
	}
	b3 = *I(p.Add(a, v(u(l0))+20))
	b4 = *I(p.Add(a, v(u(l0))+24))
	b5 = Fn22647(m, aJ, b3, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	c = b5
	goto a
J:
	bR = Fn22649(m, l0, l1, A, ac)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR == 0 {
		c = l2
		goto a
	}
	bT = *I(p.Add(a, v(u(l0))+20))
	aI = Fn9898(m, 64, bT, 9685386)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if aI == 0 {
		c = 0
		goto a
	}
	bV = *I(p.Add(a, v(u(l0))+20))
	bW = *I(p.Add(a, v(u(l0))+24))
	bX = Fn22647(m, aI, bV, bW)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	c = bX
	goto a
C:
	if k == 0 {
		goto J
	}
	h = l3
	L = l2
	goto E
D:
	if l1 == 0 {
		goto m
	}
	aw = *I(p.Add(a, v(u(l0))+24))
	if aw == 0 {
		ay = 1
		goto K
	}
	bh = *I(p.Add(a, v(u(l2))+12))
	r = bh
	S = 0
	G = 0
L:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ax == 0 {
		s = G
		goto n
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 3, 1))))
	if bj != 0 {
		goto M
	}
	s = 1
n:
	aO = S + 1
	if base.I64_extend_i32_u(aw) != aO {
		r = r + 4
		S = aO
		G = s
		goto L
	}
	ay = s ^ 1
K:
	if ay&1 != 0 {
		goto N
	}
	az = *I(p.Add(a, v(u(l0))+24))
	if az == 0 {
		aB = 1
		goto O
	}
	bk = *I(p.Add(a, v(u(l3))+12))
	t = bk
	T = 0
	H = 0
P:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if aA == 0 {
		w = H
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 3, 1))))
	if bm != 0 {
		goto Q
	}
	w = 1
o:
	aP = T + 1
	if base.I64_extend_i32_u(az) != aP {
		t = t + 4
		T = aP
		H = w
		goto P
	}
	aB = w ^ 1
O:
	if aB&1 == 0 {
		goto m
	}
N:
	bn = *I(p.Add(a, v(u(l0))+20))
	aC = Fn9898(m, 64, bn, 9685386)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if aC == 0 {
		c = 0
		goto a
	}
	bp = *I(p.Add(a, v(u(l0))+20))
	bq = *I(p.Add(a, v(u(l0))+24))
	br = Fn22647(m, aC, bp, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	c = br
	goto a
m:
	bt = *I(p.Add(a, v(u(l0))+20))
	aD = Fn9898(m, 64, bt, 9685386)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if aD == 0 {
		goto c
	}
	bv = *I(p.Add(a, v(u(l0))+20))
	bw = *I(p.Add(a, v(u(l0))+24))
	K = Fn22648(m, aD, bv, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = *I(p.Add(a, v(u(l0))+20))
	d = Fn9898(m, 16, by, 9685386)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if d == 0 {
		c = 0
		goto a
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = x
	*J(p.Add(a, v(u(d))+4)) = 0
	bA = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, u(d))) = bA
	bB = Fn22635(m, K+32, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB != 0 {
		c = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l2
	bD = Fn22545(m, d, e+8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if bD != 0 {
		c = x
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l3
	bF = Fn22545(m, d, e+12)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if bF != 0 {
		c = x
		goto a
	}
	bH = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = bH
	c = K
	goto a
M:
	*I(p.Add(a, u(r))) = 0
	ca = *J(p.Add(a, v(u(l2))+24))
	*J(p.Add(a, v(u(l2))+24)) = ca & base.I64_rotl(j(-2), S)
	s = G
	goto n
Q:
	*I(p.Add(a, u(t))) = 0
	cb = *J(p.Add(a, v(u(l3))+24))
	*J(p.Add(a, v(u(l3))+24)) = cb & base.I64_rotl(j(-2), T)
	w = H
	goto o
H:
	*I(p.Add(a, u(y))) = 0
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, v(u(h))+24)) = cc & base.I64_rotl(j(-2), V)
	z = N
	goto l
}
func Fn22649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, e, h, j, c, k, d, l, n, o, b, q, r, s, t i
	var w, x, y i
	f = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = 0
	g = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 14814388
	*I(p.Add(a, v(u(l2))+4)) = l2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(k-d) < 8 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
c:
	if b != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 0
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = Fn22547(m, e, l0, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
b:
	l = Fn52150(m, c, 8)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto c
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e
	r = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = b
	s = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(l2))+8)) = s + 1
	goto e
}
func Fn22650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, q, L, af, ag, r, N, O, e, P, g, ah, s, ai, aj, ak i
	var c, Q, t, al, am, an, R, w, ao, h, ap, aq, x, S, k, ar i
	var as, T, y, at, au, av, U, z, aw, A, C, D, l, ax, E, ay i
	var az, aA, F, aB, V, aC, W, aD, aE, aF, aG, n, aH, G, aI, aJ i
	var aK, d, aL, aM, aN, aO, aP, aQ, aR, H, aS, aT, aU, aV, X, Y i
	var Z, aW, aa, ab, K, ac, aX, ad, o i
	var ae, aY, aZ, a0 j
	f = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if L == 0 {
		ad = q
		goto e
	}
	af = m.G1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	r = q
	N = L
	O = ag
	e = l2
j:
	P = O + -1
	if P == 0 {
		H = l3
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	s = *I(p.Add(a, v(u(g))+4))
	if u(ah-s) < 64 {
		goto k
	}
	*I(p.Add(a, v(u(g))+4)) = s + 64
	c = s
l:
	Q = 1
	if c == 0 {
		o = Q
		goto a
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = t
	*J(p.Add(a, v(u(c))+12)) = 0
	al = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(c))+8)) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn22571(m, c+8, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = ae
	*J(p.Add(a, v(u(c))+24)) = ae
	R = 0
	*I(p.Add(a, v(u(c))+40)) = R
	w = c + 32
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = R
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(c))) = ao
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	*J(p.Add(a, v(u(c))+24)) = aY
	h = t
m:
	ap = *I(p.Add(a, v(u(l0))+24))
	if u(ap) <= u(h) {
		goto f
	}
	aq = *I(p.Add(a, v(u(l3))+12))
	x = h << 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aq+x)), 0, 4)))
	if S == 0 {
		goto n
	}
	k = Fn22631(m, S, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = *I(p.Add(a, v(u(c))+12))
	T = as + x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if y == 0 {
		goto o
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(y))+8)) = at + -1
o:
	*I(p.Add(a, u(T))) = k
	if k == 0 {
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(k))+8)) = au + 1
p:
	h = h + 1
	goto m
a:
	return o
e:
	o = base.B2i32(ad == 14814388)
	goto a
q:
	aX = *I(p.Add(a, u(l2)))
	ad = aX
	goto e
d:
	aS = Fn22546(m, N, l0, l1, H)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	switch aS + 1 {
	case 0:
		o = 1
		goto a
	default:
	case 2:
		goto r
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ab = r
	K = aU
s:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if ac != 0 {
		r = K
		N = ac
		O = P
		e = ab
		goto j
	}
	goto q
k:
	ai = Fn52150(m, g, 64)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		c = ai
		goto l
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
g:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if aQ != 0 {
		o = Q
		goto a
	}
	a0 = *J(p.Add(a, v(u(c))+24))
	if a0 != 0 {
		H = c
		goto d
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if aR != 14814388 {
		H = c
		goto d
	}
	return 0
c:
	aO = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if aP == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+16)) = 0
t:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto b
f:
	A = l3 + 32
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if D == 0 {
		goto g
	}
	l = *I(p.Add(a, v(u(l0))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	E = *I(p.Add(a, v(u(l))+4))
	if u(ax-E) < 16 {
		goto u
	}
	*I(p.Add(a, v(u(l))+4)) = E + 16
	F = E
v:
	if F == 0 {
		goto i
	}
	aB = *I(p.Add(a, v(u(l0))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	W = Fn22548(m, F, aB, V, V+aC<<2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	if aE == 0 {
		goto i
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if aF != 1 {
		goto w
	}
i:
	*I(p.Add(a, v(u(c))+36)) = w
	*I(p.Add(a, v(u(c))+32)) = 14814388
	*I(p.Add(a, v(u(c))+40)) = 0
	goto g
n:
	av = *I(p.Add(a, v(u(c))+12))
	U = av + x
	z = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if z == 0 {
		goto x
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	*I(p.Add(a, v(u(z))+8)) = aw + -1
x:
	*I(p.Add(a, u(U))) = 0
	goto p
u:
	ay = Fn52150(m, l, 16)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		F = ay
		goto v
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(af+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	G = *I(p.Add(a, v(u(n))+4))
	if u(aH-G) < 8 {
		goto y
	}
	*I(p.Add(a, v(u(n))+4)) = G + 8
	d = G
z:
	if d != 0 {
		goto A
	}
	aL = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = 0
	A = C
	goto h
y:
	aI = Fn52150(m, n, 8)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		d = aI
		goto z
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = W
	aM = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = d
	aN = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+40)) = aN + 1
	A = C
	goto h
r:
	aV = *I(p.Add(a, v(u(l2))+8))
	X = aV + -1
	*I(p.Add(a, v(u(l2))+8)) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if X == 0 {
		aa = l2
		goto B
	}
	aW = *I(p.Add(a, v(u(l2))+4))
	if aW != Y {
		goto C
	}
	aa = e
B:
	*I(p.Add(a, v(u(l2))+4)) = aa
C:
	*I(p.Add(a, u(e))) = Z
	ab = e
	K = Z
	goto s
}
func Fn43187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43269(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43269(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43269(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43269(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43269(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43269(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43269(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43270(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43270(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43270(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43270(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43270(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43270(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43270(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43266(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43266(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43266(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43266(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43266(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43266(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43266(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43267(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43267(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43267(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43267(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43267(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43267(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43267(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43259(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43259(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43259(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43259(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43259(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43259(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43259(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43260(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43260(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43260(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43260(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43260(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43260(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43260(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43256(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43256(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43256(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43256(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43256(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43256(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43256(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43257(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43257(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43257(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43257(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43257(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43257(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43257(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43258(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43258(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43258(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43258(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43258(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43258(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43258(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43257(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43257(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43257(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43257(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43257(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43257(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43257(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43202(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43261(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43261(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43261(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43261(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43261(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43261(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43261(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43260(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43260(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43260(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43260(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43260(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43260(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43260(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43200(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43268(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43268(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43268(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43268(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43268(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43268(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43268(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43267(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43267(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43267(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43267(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43267(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43267(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43267(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43192(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43271(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43271(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43271(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43271(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43271(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43271(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43271(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43270(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43270(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43270(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43270(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43270(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43270(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43270(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43187(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43489(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43489(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43489(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43489(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43489(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43489(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43489(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43490(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43490(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43490(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43490(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43490(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43490(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43490(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43511(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43511(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43511(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43511(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43511(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43511(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43511(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43512(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43512(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43512(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43512(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43512(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43512(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43512(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43532(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43532(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43532(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43532(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43532(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43532(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43532(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43533(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43533(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43533(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43533(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43533(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43533(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43533(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43535(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43535(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43535(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43535(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43535(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43535(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43535(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43536(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43536(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43536(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43536(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43536(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43536(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43536(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43526(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43526(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43526(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43526(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43526(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43526(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43526(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43527(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43527(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43527(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43527(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43527(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43527(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43527(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43529(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43529(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43529(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43529(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43529(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43529(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43529(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43530(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43530(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43530(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43530(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43530(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43530(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43530(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43519(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43519(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43519(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43519(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43519(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43519(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43519(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43520(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43520(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43520(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43520(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43520(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43520(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43520(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43522(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43522(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43522(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43522(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43522(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43522(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43522(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43523(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43523(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43523(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43523(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43523(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43523(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43523(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43516(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43516(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43516(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43516(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43516(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43516(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43516(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43517(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43517(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43517(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43517(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43517(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43517(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43517(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43505(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43505(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43505(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43505(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43505(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43505(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43505(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43506(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43506(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43506(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43506(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43506(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43506(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43506(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43508(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43508(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43508(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43508(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43508(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43508(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43508(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43509(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43509(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43509(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43509(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43509(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43509(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43509(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43499(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43499(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43499(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43499(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43499(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43499(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43499(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43500(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43500(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43500(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43500(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43500(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43500(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43500(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43502(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43502(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43502(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43502(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43502(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43502(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43502(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43503(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43503(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43503(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43503(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43503(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43503(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43503(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43492(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43492(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43492(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43492(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43492(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43492(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43492(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43493(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43493(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43493(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43493(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43493(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43493(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43493(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43495(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43495(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43495(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43495(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43495(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43495(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43495(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43496(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43496(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43496(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43496(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43496(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43496(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43496(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn39644(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn39644(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn39645(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43538(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn39648(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43538(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43538(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43538(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43538(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn39648(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43538(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43538(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43539(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43539(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43539(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43539(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43539(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43539(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43539(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn39644(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn39644(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn39645(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43541(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn39648(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43541(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43541(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43541(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43541(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn39648(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43541(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43541(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43542(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43542(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43542(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43542(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43542(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43542(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43542(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43485(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43485(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43485(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43485(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43485(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43485(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43485(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43486(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43486(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43486(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43486(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43486(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43486(m, a+100, a+64, l4)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn43486(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43487(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43487(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43487(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43487(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43487(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43487(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43487(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43486(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43486(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43486(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43486(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43486(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43486(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43486(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43483(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43491(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43491(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43491(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43491(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43491(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43491(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43491(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43490(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43490(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43490(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43490(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43490(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43490(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43490(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43312(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43494(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43494(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43494(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43494(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43494(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43494(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43494(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43493(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43493(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43493(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43493(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43493(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43493(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43493(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43449(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43497(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43497(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43497(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43497(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43497(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43497(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43497(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43496(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43496(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43496(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43496(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43496(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43496(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43496(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43452(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43501(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43501(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43501(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43501(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43501(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43501(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43501(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43500(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43500(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43500(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43500(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43500(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43500(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43500(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43430(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43504(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43504(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43504(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43504(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43504(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43504(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43504(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43503(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43503(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43503(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43503(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43503(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43503(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43503(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43433(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43507(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43507(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43507(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43507(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43507(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43507(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43507(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43506(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43506(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43506(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43506(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43506(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43506(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43506(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43404(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43510(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43510(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43510(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43510(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43510(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43510(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43510(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn43509(m, a+76, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn43509(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43509(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43509(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43509(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43509(m, a+100, a+64, l4)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn43509(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43406(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43514(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43514(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43514(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43514(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43514(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43514(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43514(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43512(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43512(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43512(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43512(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43512(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43512(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43512(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43320(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43518(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43518(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43518(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43518(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43518(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43518(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43518(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43517(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43517(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43517(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43517(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43517(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43517(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43517(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43397(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43521(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43521(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43521(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43521(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43521(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43521(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43521(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43520(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43520(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43520(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43520(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43520(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43520(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43520(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43372(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43524(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43524(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43524(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43524(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43524(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43524(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43524(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43523(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43523(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43523(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43523(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43523(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43523(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43523(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43375(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43528(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43528(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43528(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43528(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43528(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43528(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43528(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43527(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43527(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43527(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43527(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43527(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43527(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43527(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43352(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43531(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43531(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43531(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43531(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43531(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43531(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43531(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43530(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43530(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43530(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43530(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43530(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43530(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43530(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43355(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43534(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43534(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43534(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43534(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43534(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43534(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43534(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43533(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43533(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43533(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43533(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43533(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43533(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43533(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43325(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43537(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43537(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43537(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43537(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43537(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43537(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43537(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43536(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43536(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43536(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43536(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43536(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43536(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43536(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43327(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn39644(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn39644(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn39651(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43540(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn39653(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43540(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43540(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43540(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43540(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn39653(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43540(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43540(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43539(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43539(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43539(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43539(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43539(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43539(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43539(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43476(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn39644(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn39644(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn39651(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43543(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn39653(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43543(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43543(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43543(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43543(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn39653(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43543(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43543(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43542(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43542(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43542(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43542(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43542(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43542(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43542(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43478(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
