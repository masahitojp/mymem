package p9

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p8"
	"sync/atomic"
	p "unsafe"
)

func Fn8592(m *base.Module, l0 int32) int32 {
	a := m.M
	var dt, c, bV, a0, e, bW, du, dv, bX, dw, dx, dy, bY, dz, dA, dB i
	var bZ, dC, dD, dE, b0, dF, dG, dH, b1, dI, dJ, dK, b2, b3, s, n i
	var dL, a1, y, dM, b4, T, dN, U, dO, ay, b5, az, a2, dP, dQ, a3 i
	var z, dR, b6, V, dS, W, dT, aA, b7, X, a4, dU, a5, A, dV, b8 i
	var Y, dW, Z, dX, aB, b9, aC, a6, dY, ca, f, cb, t, o, dZ, a7 i
	var C, d0, cc, aa, d1, ab, d2, aD, cd, aE, a8, d3, d4, a9, D, d5 i
	var ce, ac, d6, ad, d7, aF, cf, ae, ba, d8, bb, E, d9, cg, af, ea i
	var ag, eb, aG, ch, aH, bc, ec, ci, g, cj, ed, ee, ef, ck, eg, ah i
	var cl, aI, w, eh, cm, ai, cn, co, ei, aJ, ej, bd, cp, be, bf, ek i
	var bg, el, em, cq, en, eo, ep, cr, cs, eq, er, es, ct, cu, et, eu i
	var ev, bh, cv, ew, cw, cx, x, q, ex, bi, F, ey, cy, aj, ez, ak i
	var eA, aK, cz, aL, bj, eB, eC, bk, G, eD, cA, al, eE, am, eF, aM i
	var cB, an, bl, eG, bm, K, eH, cC, ao, eI, ap, eJ, aN, cD, aO, bn i
	var eK, cE, l, cF, eL, eM, eN, eO, eP, cG, eQ, cH, cI, eR, bo, cJ i
	var aq, eS, cK, bp, bq, L, eT, cL, cM, eU, eV, br, cN, eW, bs, bt i
	var N, bu, ar, bv, bw, aP, r, O, eX, eY, eZ, bx, e0, e1, cO, by i
	var cP, as, e2, cQ, bz, bA, P, e3, cR, cS, e4, e5, aQ, e6, e7, Q i
	var e8, e9, bB, bC, at, cT, fa, bD, cU, fb, cV, cW, bE, cX, cY, fc i
	var cZ, fd, bF, au, bG, bH, bI, c0, c1, c2, c3, c4, c5, c6, c7, fe i
	var ff, c8, aR, fg, c9, fh, aS, fi, aT, av, da, aU, fj, bJ, fk, bK i
	var bL, fl, fm, fn, fo, fp, fq, fr, db, fs, bM, dc, ft, dd, de, fu i
	var fv, df, fw, aV, fx, bN, fy, bO, dg, aw, fz, dh, bP, bQ, di, aW i
	var dj, fA, fB, fC, dk, fD, bR, R, fE, aX, ax, dl, aY, fF, bS, fG i
	var bT, bU, fH, dm, dn, do, fI, fJ, fK, dp, aZ, fL, dq, dr, ds, fM i
	var fN, fO, fP, fQ, fR, fS, fT, d, fU i
	var fV, fW, fX j
	_, _ = fP, fU
	dt = m.G0
	c = dt - 144
	m.G0 = c
	bV = Fn8596(m, c+68, l0)
	a = m.M
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, u(l0)))
	if a0 == e {
		goto H
	}
	bW = a0 - e
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch du + -71 {
	case 0:
		goto I
	default:
	case 13:
		goto J
	}
H:
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(aQ)
	*I(p.Add(a, v(u(c))+52)) = aQ
	*H(p.Add(a, v(u(c))+48)) = h(aQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(aQ)
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	e7 = *I(p.Add(a, v(u(l0))+360))
	*I(p.Add(a, v(u(c))+60)) = (e6 - e7) >> 2
	Q = Fn8607(m, l0, c+48)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+44)) = Q
	if Q != 0 {
		goto K
	}
	d = 0
a:
	fU = Fn8616(m, bV)
	a = m.M
	m.G0 = c + 144
	return d
h:
	fS = Fn8617(m, l0, c+28, c+44, c+32, c+40, c+16, c+52, c+56)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto i
	}
	d = fS
	goto a
L:
	*B(p.Add(a, v(u(l0))+390)) = b(dr)
	*I(p.Add(a, v(u(c))+16)) = ds
	if ds != 0 {
		goto h
	}
	d = 0
	goto a
j:
	Fn8954(m)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9185(m)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fO = i(m.ExcTag)
	fX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fP = Fn8616(m, bV)
	a = m.M
	{
		m.ExcTag = u(fO)
		m.ExcVals[0] = v(fX)
		m.ExcPending = 1
	}
i:
	return 0
I:
	cG = 0
	if u(bW) < 2 {
		d = cG
		goto a
	}
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	switch eQ + -73 {
	case 0:
		goto M
	default:
		d = cG
		goto a
	case 9:
		goto N
	case 13:
		goto O
	}
J:
	if u(bW) < 2 {
		goto P
	}
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	switch dv + -65 {
	case 0:
		goto Q
	default:
	case 2:
		goto R
	case 7:
		goto S
	case 8:
		goto T
	case 18:
		goto U
	case 19:
		goto V
	case 21:
		goto W
	case 22:
		goto X
	case 34:
		goto Y
	}
P:
	bh = e + 1
	*I(p.Add(a, u(l0))) = bh
	cv = 0
	if a0 == bh {
		cw = cv
		goto Z
	}
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	cw = base.B2i32(ew == 118)
Z:
	cx = 1
	x = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if x == q {
		l = cx
		goto c
	}
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ex != 104 {
		goto aa
	}
	bi = 1
	F = x + bi
	*I(p.Add(a, u(l0))) = F
	if F == q {
		aj = F
		goto m
	}
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ey != 110 {
		aj = F
		goto m
	}
	cy = x + 2
	*I(p.Add(a, u(l0))) = cy
	aj = cy
m:
	if q == aj {
		l = bi
		goto c
	}
	ez = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if 9 < u(ez+-48) {
		l = bi
		goto c
	}
	ak = aj
ab:
	eA = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if u(eA+-48) <= 9 {
		goto ac
	}
	cz = ak
	aL = ak
ad:
	bj = 1
	if cz == F {
		l = bj
		goto c
	}
	if aL == q {
		l = bj
		goto c
	}
	eB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	if eB == 95 {
		cE = aL
		goto n
	}
	l = bj
c:
	if l != 0 {
		d = cv
		goto a
	}
	cF = Fn8592(m, l0)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cF
	if cF != 0 {
		goto ae
	}
	d = 0
	goto a
S:
	*I(p.Add(a, u(l0))) = e + 2
	ct = 0
	cu = Fn8607(m, l0, ct)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cu
	if cu == 0 {
		d = ct
		goto a
	}
	eu = Fn8608(m, l0, c+48)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto b
	}
	d = eu
	goto a
X:
	*I(p.Add(a, u(l0))) = e + 2
	cr = 0
	cs = Fn8607(m, l0, cr)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cs
	if cs == 0 {
		d = cr
		goto a
	}
	er = Fn8593(m, l0, 1514598, c+48)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto b
	}
	d = er
	goto a
R:
	*I(p.Add(a, u(l0))) = e + 2
	ck = Fn8594(m, l0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = ck
	ah = 0
	if ck == ah {
		d = ah
		goto a
	}
	cl = c + 48
	aI = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	if w == aI {
		ai = w
		goto o
	}
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if eh != 110 {
		ai = w
		goto o
	}
	cm = w + 1
	*I(p.Add(a, u(l0))) = cm
	ai = cm
o:
	if aI != ai {
		goto af
	}
	cn = 0
	be = cn
	bf = cn
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 4))) = bf
	*I(p.Add(a, u(cl))) = be
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if ek == 0 {
		d = ah
		goto a
	}
	bg = *I(p.Add(a, u(l0)))
	el = *I(p.Add(a, v(u(l0))+4))
	if bg == el {
		d = ah
		goto a
	}
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	if em != 95 {
		d = ah
		goto a
	}
	*I(p.Add(a, u(l0))) = bg + 1
	cq = Fn8594(m, l0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+48)) = cq
	if cq != 0 {
		goto ag
	}
	d = 0
	goto a
Y:
	*I(p.Add(a, u(l0))) = e + 2
	b2 = 0
	b3 = 1
	s = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, v(u(l0))+4))
	if s == n {
		f = b3
		goto d
	}
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if dL != 104 {
		goto ah
	}
	a1 = 1
	y = s + a1
	*I(p.Add(a, u(l0))) = y
	if y == n {
		T = y
		goto q
	}
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if dM != 110 {
		T = y
		goto q
	}
	b4 = s + 2
	*I(p.Add(a, u(l0))) = b4
	T = b4
q:
	if n == T {
		f = a1
		goto d
	}
	dN = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if 9 < u(dN+-48) {
		f = a1
		goto d
	}
	U = T
ai:
	dO = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if u(dO+-48) <= 9 {
		goto aj
	}
	b5 = U
	az = U
ak:
	a2 = 1
	if b5 == y {
		f = a2
		goto d
	}
	if az == n {
		f = a2
		goto d
	}
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if dP == 95 {
		ca = az
		goto r
	}
	f = a2
d:
	if f != 0 {
		d = b2
		goto a
	}
	cb = 1
	t = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+4))
	if t == o {
		g = cb
		goto e
	}
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if dZ != 104 {
		goto al
	}
	a7 = 1
	C = t + a7
	*I(p.Add(a, u(l0))) = C
	if C == o {
		aa = C
		goto s
	}
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if d0 != 110 {
		aa = C
		goto s
	}
	cc = t + 2
	*I(p.Add(a, u(l0))) = cc
	aa = cc
s:
	if o == aa {
		g = a7
		goto e
	}
	d1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if 9 < u(d1+-48) {
		g = a7
		goto e
	}
	ab = aa
am:
	d2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if u(d2+-48) <= 9 {
		goto an
	}
	cd = ab
	aE = ab
ao:
	a8 = 1
	if cd == C {
		g = a8
		goto e
	}
	if aE == o {
		g = a8
		goto e
	}
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if d3 == 95 {
		ci = aE
		goto t
	}
	g = a8
e:
	if g != 0 {
		d = b2
		goto a
	}
	cj = Fn8592(m, l0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cj
	if cj != 0 {
		goto ap
	}
	d = 0
	goto a
U:
	*I(p.Add(a, u(l0))) = e + 2
	b1 = Fn8594(m, l0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = b1
	if b1 != 0 {
		goto aq
	}
	d = 0
	goto a
T:
	*I(p.Add(a, u(l0))) = e + 2
	b0 = Fn8594(m, l0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = b0
	if b0 != 0 {
		goto ar
	}
	d = 0
	goto a
V:
	*I(p.Add(a, u(l0))) = e + 2
	bZ = Fn8594(m, l0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bZ
	if bZ != 0 {
		goto as
	}
	d = 0
	goto a
W:
	*I(p.Add(a, u(l0))) = e + 2
	bY = Fn8594(m, l0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bY
	if bY != 0 {
		goto at
	}
	d = 0
	goto a
Q:
	*I(p.Add(a, u(l0))) = e + 2
	bX = Fn8597(m, l0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bX
	if bX == 0 {
		d = 0
		goto a
	}
	dx = Fn8598(m, l0, c+48)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	d = dx
	goto a
at:
	dA = Fn8599(m, l0, c+48)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	d = dA
	goto a
as:
	dD = Fn8600(m, l0, c+48)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	d = dD
	goto a
ar:
	dG = Fn8601(m, l0, c+48)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	d = dG
	goto a
aq:
	dJ = Fn8602(m, l0, c+48)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	d = dJ
	goto a
r:
	*I(p.Add(a, u(l0))) = ca + 1
	f = 0
	goto d
ah:
	dQ = i(*B(p.Add(a, u(s))))
	if dQ != 118 {
		f = b3
		goto d
	}
	a3 = 1
	z = s + a3
	*I(p.Add(a, u(l0))) = z
	if z == n {
		V = z
		goto u
	}
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if dR != 110 {
		V = z
		goto u
	}
	b6 = s + 2
	*I(p.Add(a, u(l0))) = b6
	V = b6
u:
	if n == V {
		f = a3
		goto d
	}
	dS = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if 9 < u(dS+-48) {
		f = a3
		goto d
	}
	W = V
au:
	dT = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if u(dT+-48) <= 9 {
		goto av
	}
	b7 = W
	X = W
aw:
	a4 = 1
	if b7 == z {
		f = a4
		goto d
	}
	if X == n {
		f = a4
		goto d
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if dU != 95 {
		f = a4
		goto d
	}
	a5 = 1
	A = X + a5
	*I(p.Add(a, u(l0))) = A
	if A == n {
		Y = A
		goto v
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if dV != 110 {
		Y = A
		goto v
	}
	b8 = X + 2
	*I(p.Add(a, u(l0))) = b8
	Y = b8
v:
	if n == Y {
		f = a5
		goto d
	}
	dW = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if 9 < u(dW+-48) {
		f = a5
		goto d
	}
	Z = Y
ax:
	dX = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if u(dX+-48) <= 9 {
		goto ay
	}
	b9 = Z
	aC = Z
az:
	a6 = 1
	if b9 == A {
		f = a6
		goto d
	}
	if aC == n {
		f = a6
		goto d
	}
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if dY != 95 {
		f = a6
		goto d
	}
	ca = aC
	goto r
aA:
	b5 = n
	az = ay
	goto ak
aj:
	ay = U + 1
	*I(p.Add(a, u(l0))) = ay
	if ay != n {
		U = ay
		goto ai
	}
	goto aA
aB:
	b7 = n
	X = aA
	goto aw
av:
	aA = W + 1
	*I(p.Add(a, u(l0))) = aA
	if aA != n {
		W = aA
		goto au
	}
	goto aB
aC:
	b9 = n
	aC = aB
	goto az
ay:
	aB = Z + 1
	*I(p.Add(a, u(l0))) = aB
	if aB != n {
		Z = aB
		goto ax
	}
	goto aC
t:
	*I(p.Add(a, u(l0))) = ci + 1
	g = 0
	goto e
al:
	d4 = i(*B(p.Add(a, u(t))))
	if d4 != 118 {
		g = cb
		goto e
	}
	a9 = 1
	D = t + a9
	*I(p.Add(a, u(l0))) = D
	if D == o {
		ac = D
		goto w
	}
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if d5 != 110 {
		ac = D
		goto w
	}
	ce = t + 2
	*I(p.Add(a, u(l0))) = ce
	ac = ce
w:
	if o == ac {
		g = a9
		goto e
	}
	d6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if 9 < u(d6+-48) {
		g = a9
		goto e
	}
	ad = ac
aD:
	d7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if u(d7+-48) <= 9 {
		goto aE
	}
	cf = ad
	ae = ad
aF:
	ba = 1
	if cf == D {
		g = ba
		goto e
	}
	if ae == o {
		g = ba
		goto e
	}
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if d8 != 95 {
		g = ba
		goto e
	}
	bb = 1
	E = ae + bb
	*I(p.Add(a, u(l0))) = E
	if E == o {
		af = E
		goto x
	}
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if d9 != 110 {
		af = E
		goto x
	}
	cg = ae + 2
	*I(p.Add(a, u(l0))) = cg
	af = cg
x:
	if o == af {
		g = bb
		goto e
	}
	ea = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if 9 < u(ea+-48) {
		g = bb
		goto e
	}
	ag = af
aG:
	eb = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if u(eb+-48) <= 9 {
		goto aH
	}
	ch = ag
	aH = ag
aI:
	bc = 1
	if ch == E {
		g = bc
		goto e
	}
	if aH == o {
		g = bc
		goto e
	}
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if ec != 95 {
		g = bc
		goto e
	}
	ci = aH
	goto t
aJ:
	cd = o
	aE = aD
	goto ao
an:
	aD = ab + 1
	*I(p.Add(a, u(l0))) = aD
	if aD != o {
		ab = aD
		goto am
	}
	goto aJ
aK:
	cf = o
	ae = aF
	goto aF
aE:
	aF = ad + 1
	*I(p.Add(a, u(l0))) = aF
	if aF != o {
		ad = aF
		goto aD
	}
	goto aK
aL:
	ch = o
	aH = aG
	goto aI
aH:
	aG = ag + 1
	*I(p.Add(a, u(l0))) = aG
	if aG != o {
		ag = aG
		goto aG
	}
	goto aL
ap:
	ee = Fn8604(m, l0, c+48)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	d = ee
	goto a
af:
	co = 0
	ei = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if 9 < u(ei+-48) {
		be = co
		bf = co
		goto p
	}
	aJ = ai
aM:
	ej = i(*S(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if 9 < u(ej+-48) {
		cp = aJ
		goto aN
	}
	bd = aJ + 1
	*I(p.Add(a, u(l0))) = bd
	if bd != aI {
		aJ = bd
		goto aM
	}
	cp = aI
aN:
	be = w
	bf = cp - w
	goto p
ag:
	eo = Fn8606(m, l0, c+48, c+32)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto b
	}
	d = eo
	goto a
n:
	*I(p.Add(a, u(l0))) = cE + 1
	l = 0
	goto c
aa:
	eC = i(*B(p.Add(a, u(x))))
	if eC != 118 {
		l = cx
		goto c
	}
	bk = 1
	G = x + bk
	*I(p.Add(a, u(l0))) = G
	if G == q {
		al = G
		goto y
	}
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if eD != 110 {
		al = G
		goto y
	}
	cA = x + 2
	*I(p.Add(a, u(l0))) = cA
	al = cA
y:
	if q == al {
		l = bk
		goto c
	}
	eE = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if 9 < u(eE+-48) {
		l = bk
		goto c
	}
	am = al
aO:
	eF = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if u(eF+-48) <= 9 {
		goto aP
	}
	cB = am
	an = am
aQ:
	bl = 1
	if cB == G {
		l = bl
		goto c
	}
	if an == q {
		l = bl
		goto c
	}
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if eG != 95 {
		l = bl
		goto c
	}
	bm = 1
	K = an + bm
	*I(p.Add(a, u(l0))) = K
	if K == q {
		ao = K
		goto z
	}
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if eH != 110 {
		ao = K
		goto z
	}
	cC = an + 2
	*I(p.Add(a, u(l0))) = cC
	ao = cC
z:
	if q == ao {
		l = bm
		goto c
	}
	eI = i(*S(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if 9 < u(eI+-48) {
		l = bm
		goto c
	}
	ap = ao
aR:
	eJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if u(eJ+-48) <= 9 {
		goto aS
	}
	cD = ap
	aO = ap
aT:
	bn = 1
	if cD == K {
		l = bn
		goto c
	}
	if aO == q {
		l = bn
		goto c
	}
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if eK != 95 {
		l = bn
		goto c
	}
	cE = aO
	goto n
aU:
	cz = q
	aL = aK
	goto ad
ac:
	aK = ak + 1
	*I(p.Add(a, u(l0))) = aK
	if aK != q {
		ak = aK
		goto ab
	}
	goto aU
aV:
	cB = q
	an = aM
	goto aQ
aP:
	aM = am + 1
	*I(p.Add(a, u(l0))) = aM
	if aM != q {
		am = aM
		goto aO
	}
	goto aV
aW:
	cD = q
	aO = aN
	goto aT
aS:
	aN = ap + 1
	*I(p.Add(a, u(l0))) = aN
	if aN != q {
		ap = aN
		goto aR
	}
	goto aW
ae:
	if cw == 0 {
		goto aX
	}
	eM = Fn8609(m, l0, c+48)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto b
	}
	d = eM
	goto a
aX:
	eO = Fn8610(m, l0, c+48)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto b
	}
	d = eO
	goto a
M:
	*I(p.Add(a, u(l0))) = e + 2
	bx = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bx
	e0 = Fn8612(m, l0, c+48)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto b
	}
	if e0 != 0 {
		d = bx
		goto a
	}
	cO = *I(p.Add(a, v(u(c))+48))
	if cO == 0 {
		d = bx
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	if u(cP+-4056) <= 4294963207 {
		goto aY
	}
	bz = cP
	bA = by
aZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4, 4))) = bz + 32
	P = bA + bz
	e3 = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(P+12)), 0, 1))) = b(e3)
	*I(p.Add(a, base.MemoryEA(m, v(u(P+24)), 0, 4))) = cO
	*I(p.Add(a, base.MemoryEA(m, v(u(P+20)), 0, 4))) = 23
	*I(p.Add(a, base.MemoryEA(m, v(u(P+16)), 0, 4))) = 1522249
	cR = P + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4))) = 9696024
	cS = P + 13
	e4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 2))))
	e5 = e4&61440 | 1344
	*H(p.Add(a, u(cS))) = h(e5)
	d = cR
	goto a
N:
	*I(p.Add(a, u(l0))) = e + 2
	br = 0
	cN = Fn8607(m, l0, br)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cN
	if cN == 0 {
		d = br
		goto a
	}
	bs = 1
	bt = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, u(l0)))
	if bt == N {
		r = N
		O = bs
		goto f
	}
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if bu < 48 {
		r = N
		O = bs
		goto f
	}
	if u(bu) < 58 {
		goto a0
	}
	if 25 < u((bu+-65)&255) {
		r = N
		O = bs
		goto f
	}
a0:
	ar = N
a1:
	bv = 0
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if bw < 48 {
		r = ar
		O = bv
		goto f
	}
	if u(bw) < 58 {
		goto a2
	}
	if 25 < u((bw+-65)&255) {
		r = ar
		O = bv
		goto f
	}
a2:
	aP = ar + 1
	*I(p.Add(a, u(l0))) = aP
	if aP != bt {
		ar = aP
		goto a1
	}
	r = aP
	O = bv
f:
	if r == bt {
		goto A
	}
	eX = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if eX != 95 {
		goto A
	}
	*I(p.Add(a, u(l0))) = r + 1
a3:
	eY = Fn8611(m, l0, c+48)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto b
	}
	d = eY
	goto a
O:
	*I(p.Add(a, u(l0))) = e + 2
	cH = 0
	cI = Fn8607(m, l0, cH)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto b
	}
	if cI == 0 {
		d = cH
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	if u(cJ+-4056) <= 4294963207 {
		goto a4
	}
	bp = cJ
	bq = bo
a5:
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 4, 4))) = bp + 32
	L = bq + bp
	eT = 21
	*B(p.Add(a, base.MemoryEA(m, v(u(L+12)), 0, 1))) = b(eT)
	*I(p.Add(a, base.MemoryEA(m, v(u(L+24)), 0, 4))) = cI
	*I(p.Add(a, base.MemoryEA(m, v(u(L+20)), 0, 4))) = 19
	*I(p.Add(a, base.MemoryEA(m, v(u(L+16)), 0, 4))) = 1514717
	cL = L + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4))) = 9696024
	cM = L + 13
	eU = i(*H(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 2))))
	eV = eU&61440 | 1344
	*H(p.Add(a, u(cM))) = h(eV)
	d = cL
	goto a
a4:
	aq = Fn9055(m, 4096)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto b
	}
	if aq == 0 {
		goto j
	}
	cK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = cK
	*I(p.Add(a, u(aq))) = bo
	*I(p.Add(a, v(u(l0))+v(k[0]))) = aq
	bp = cK
	bq = aq
	goto a5
A:
	if O == 0 {
		d = br
		goto a
	}
	goto a3
aY:
	as = Fn9055(m, 4096)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto b
	}
	if as == 0 {
		goto j
	}
	cQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = cQ
	*I(p.Add(a, u(as))) = by
	*I(p.Add(a, v(u(l0))+v(k[0]))) = as
	bz = cQ
	bA = as
	goto aZ
K:
	e9 = *I(p.Add(a, v(u(l0))+364))
	bB = *I(p.Add(a, v(u(l0))+360))
	bC = (e9 - bB) >> 2
	at = *I(p.Add(a, v(u(c))+60))
	if u(bC) <= u(at) {
		goto B
	}
	cT = *I(p.Add(a, v(u(l0))+332))
	fa = *I(p.Add(a, v(u(l0))+336))
	if cT != fa {
		goto a6
	}
	d = 0
	goto a
B:
	if u(at) <= u(bC) {
		goto a7
	}
	*I(p.Add(a, v(u(c))+8)) = 1506716
	*I(p.Add(a, v(u(c))+4)) = 134
	*I(p.Add(a, u(c))) = 340370
	Fn8984(m, 196563, c)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	if bD == 0 {
		d = 0
		goto a
	}
	cU = 2
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	cV = *I(p.Add(a, u(bD)))
	cW = bC - at
	bE = bB + at<<(uint(cU)%32)
a8:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 8, 4)))
	if !(u(cY) < u((fb-cV)>>(uint(cU)%32))) {
		d = 0
		goto a
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(cV+cY<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cX)), 12, 4))) = fc
	cZ = cW + -1
	if cZ != 0 {
		cW = cZ
		bE = bE + 4
		goto a8
	}
	goto B
a7:
	*I(p.Add(a, v(u(l0))+364)) = bB + at<<2
	bF = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, u(l0)))
	if bF == au {
		d = Q
		goto a
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if bG == 46 {
		d = Q
		goto a
	}
	if bG == 69 {
		d = Q
		goto a
	}
	if bG == 95 {
		d = Q
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = 0
	if u(bF-au) < 13 {
		goto k
	}
	bH = au
	bI = 886701
	c0 = 13
a9:
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))))
	if c1 != c2 {
		goto ba
	}
	c3 = 1
	c4 = c0 + -1
	if c4 != 0 {
		bH = bH + c3
		bI = bI + c3
		c0 = c4
		goto a9
	}
	c5 = 0
bb:
	if c5 != 0 {
		goto k
	}
	c6 = au + 13
	*I(p.Add(a, u(l0))) = c6
	c7 = l0 + 20
	fe = *I(p.Add(a, v(u(l0))+12))
	ff = *I(p.Add(a, v(u(l0))+8))
	c8 = bF
	aR = c6
bc:
	if aR == c8 {
		goto bd
	}
	fg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if fg == 69 {
		goto be
	}
bd:
	c9 = Fn8597(m, l0)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto b
	}
	if c9 != 0 {
		goto bf
	}
	d = 0
	goto a
k:
	*I(p.Add(a, v(u(c))+28)) = 0
	fq = i(*B(p.Add(a, v(u(c))+48)))
	if fq != 0 {
		goto l
	}
	fr = i(*B(p.Add(a, v(u(c))+49)))
	if fr&1 == 0 {
		goto l
	}
	db = Fn8594(m, l0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+28)) = db
	if db != 0 {
		goto l
	}
	d = 0
	goto a
ba:
	c5 = c1 - c2
	goto bb
be:
	*I(p.Add(a, u(l0))) = aR + 1
	Fn8613(m, c+32, l0, (fe-ff)>>2)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto b
	}
	fo = Fn8614(m, l0, c+32)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+40)) = fo
	goto k
bf:
	aS = *I(p.Add(a, v(u(l0))+12))
	fi = *I(p.Add(a, v(u(l0))+16))
	if aS != fi {
		bL = aS
		goto bg
	}
	aT = *I(p.Add(a, v(u(l0))+8))
	av = aS - aT
	da = av << 1
	if aT != c7 {
		goto bh
	}
	aU = Fn9055(m, da)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	if aU == 0 {
		goto g
	}
	if aS == c7 {
		goto C
	}
	if av == 0 {
		goto C
	}
	base.MemoryCopy(m, aU, aT, av)
C:
	*I(p.Add(a, v(u(l0))+8)) = aU
	bK = aU
bi:
	*I(p.Add(a, v(u(l0))+16)) = bK + av>>1<<2
	bL = bK + av
bg:
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4))) = c9
	*I(p.Add(a, v(u(l0))+12)) = bL + 4
	fl = *I(p.Add(a, v(u(l0))+4))
	fm = *I(p.Add(a, u(l0)))
	c8 = fl
	aR = fm
	goto bc
bh:
	bJ = Fn9061(m, aT, da)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = bJ
	if bJ == 0 {
		goto g
	}
	bK = bJ
	goto bi
l:
	*J(p.Add(a, v(u(c))+32)) = 0
	bM = *I(p.Add(a, u(l0)))
	dc = *I(p.Add(a, v(u(l0))+4))
	if bM == dc {
		goto D
	}
	ft = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 1))))
	if ft != 118 {
		goto D
	}
	dd = bM + 1
	*I(p.Add(a, u(l0))) = dd
	dp = dc
	aZ = dd
bj:
	*I(p.Add(a, v(u(c))+16)) = 0
	if aZ == dp {
		goto h
	}
	fL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	if fL != 81 {
		goto h
	}
	dq = 1
	*I(p.Add(a, u(l0))) = aZ + dq
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))))
	*B(p.Add(a, v(u(l0))+390)) = b(dq)
	ds = Fn8615(m, l0)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto bk
	}
	goto L
D:
	de = l0 + 20
	fu = *I(p.Add(a, v(u(l0))+12))
	fv = *I(p.Add(a, v(u(l0))+8))
	df = fu - fv
	fw = i(*B(p.Add(a, v(u(c))+64)))
bl:
	aV = Fn8594(m, l0)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto b
	}
	if aV != 0 {
		goto bm
	}
	d = 0
	goto a
bn:
	Fn8613(m, c+16, l0, df>>2)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto b
	}
	fV = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+32)) = fV
	fJ = *I(p.Add(a, v(u(l0))+4))
	fK = *I(p.Add(a, u(l0)))
	dp = fJ
	aZ = fK
	goto bj
bm:
	bN = *I(p.Add(a, v(u(l0))+12))
	fy = *I(p.Add(a, v(u(l0))+8))
	if df != bN-fy {
		bR = aV
		R = bN
		goto E
	}
	if fw&1 == 0 {
		bR = aV
		R = bN
		goto E
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 4, 4)))
	if u(dg+-4072) <= 4294963207 {
		goto bo
	}
	bP = dg
	bQ = bO
bp:
	di = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 4, 4))) = bP + di
	aW = bQ + bP
	dj = aW + 13
	fA = i(*H(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 2))))
	fB = fA&61440 | 1344
	*H(p.Add(a, u(dj))) = h(fB)
	fC = 87
	*B(p.Add(a, base.MemoryEA(m, v(u(aW+12)), 0, 1))) = b(fC)
	*I(p.Add(a, base.MemoryEA(m, v(u(aW+di)), 0, 4))) = aV
	dk = aW + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 4))) = 9704304
	fD = *I(p.Add(a, v(u(l0))+12))
	bR = dk
	R = fD
E:
	fE = *I(p.Add(a, v(u(l0))+16))
	if R != fE {
		bU = R
		goto bq
	}
	aX = *I(p.Add(a, v(u(l0))+8))
	ax = R - aX
	dl = ax << 1
	if aX != de {
		goto br
	}
	aY = Fn9055(m, dl)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto b
	}
	if aY == 0 {
		goto g
	}
	if R == de {
		goto F
	}
	if ax == 0 {
		goto F
	}
	base.MemoryCopy(m, aY, aX, ax)
F:
	*I(p.Add(a, v(u(l0))+8)) = aY
	bT = aY
bs:
	*I(p.Add(a, v(u(l0))+16)) = bT + ax>>1<<2
	bU = bT + ax
bq:
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4))) = bR
	*I(p.Add(a, v(u(l0))+12)) = bU + 4
	fH = *I(p.Add(a, v(u(l0))+4))
	dm = *I(p.Add(a, u(l0)))
	if fH == dm {
		goto G
	}
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 1))))
	do = dn + -69
	if 26 < u(do) {
		goto bt
	}
	if i(1)<<(uint(do)%32)&67112961 != 0 {
		goto G
	}
bt:
	if dn != 46 {
		goto bl
	}
G:
	goto bn
bo:
	aw = Fn9055(m, 4096)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto b
	}
	if aw == 0 {
		goto j
	}
	dh = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4))) = dh
	*I(p.Add(a, u(aw))) = bO
	*I(p.Add(a, v(u(l0))+v(k[0]))) = aw
	bP = dh
	bQ = aw
	goto bp
br:
	bS = Fn9061(m, aX, dl)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = bS
	if bS == 0 {
		goto g
	}
	bT = bS
	goto bs
bk:
	fN = i(m.ExcTag)
	fW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))) = b(dr)
	{
		m.ExcTag = u(fN)
		m.ExcVals[0] = v(fW)
		m.ExcPending = 1
	}
	goto b
}
func Fn8594(m *base.Module, l0 int32) int32 {
	a := m.M
	var eY, e, j, d, n, aG, aH, b6, eZ, w, e0, aw, e1, b7, b8, b9 i
	var aI, ca, x, e2, cb, aJ, aK, cc, y, cd, ce, cf, e3, e4, aL, cg i
	var z, e5, ch, aM, aN, ci, A, cj, ck, cl, e6, e7, aO, cm, C, e8 i
	var cn, aP, aQ, co, D, cp, cq, cr, e9, fa, aR, cs, E, fb, ct, aS i
	var aT, cu, F, cv, cw, cx, fc, fd, aU, cy, G, fe, cz, aV, aW, cA i
	var J, cB, cC, cD, ff, fg, aX, cE, K, fh, cF, aY, aZ, cG, L, cH i
	var cI, cJ, cK, fi, fj, a0, cL, N, fk, cM, a1, a2, cN, O, cO, cP i
	var cQ, fl, fm, a3, cR, P, fn, cS, a4, a5, cT, Q, cU, cV, cW, fo i
	var fp, a6, cX, R, fq, cY, a7, a8, cZ, T, c0, c1, c2, fr, fs, a9 i
	var c3, U, ft, c4, ba, bb, c5, V, c6, c7, c8, c9, fu, fv, bc, da i
	var W, fw, db, bd, be, dc, X, dd, de, df, fx, fy, bf, dg, Y, fz i
	var dh, bg, bh, di, Z, dj, dk, dl, dm, fA, fB, bi, dn, aa, fC, do i
	var bj, bk, dp, ab, dq, dr, ds, fD, fE, bl, dt, ac, fF, du, bm, bn i
	var dv, ad, dw, dx, dy, fG, fH, bo, dz, ae, fI, dA, bp, bq, dB, af i
	var br, dC, dD, fJ, fK, bs, dE, ag, fL, dF, bt, bu, dG, ah, dH, dI i
	var dJ, fM, fN, bv, dK, ai, fO, dL, bw, bx, dM, aj, dN, dO, dP, fP i
	var fQ, by, dQ, ak, fR, dR, bz, bA, dS, al, dT, dU, dV, fS, fT, bB i
	var dW, am, fU, dX, bC, bD, dY, an, dZ, d0, d1, fV, fW, bE, d2, ao i
	var fX, d3, bF, bG, d4, ap, d5, d6, d7, fY, fZ, bH, d8, aq, f0, d9 i
	var bI, bJ, ea, ar, eb, ec, ed, f1, f2, bK, f3, ee, s, ax, bL, bM i
	var bN, ay, f4, bO, f5, ef, f6, bP, f7, f8, f9, ga, l, as, gb, gc i
	var gd, ge, gf, gg, gh, gi, o, eg, bQ, bR, eh, ei, ej, ek, el, em i
	var gj, gk, en, eo, ep, gl, az, eq, gm, er, es, aA, aB, gn, gp, bS i
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF i
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, aC, bT i
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 i
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, t, hm, bU, bV i
	var hn, et, bW, eu, ho, hp, ev, hq, hr, hs, ht, hu, hv, hw, hx, hy i
	var hz, hA, hB, ew, ex, ey, ez, hC, hD, hE, hF, hG, hH, hI, hJ, hK i
	var eA, hL, hM, hN, hO, hP, q, aD, hQ, bX, bY, hR, eB, bZ, eC, hS i
	var hT, eD, b0, hU, hV, hW, eE, hX, b1, hY, hZ, eF, h0, h1, h2, eG i
	var h3, eH, h4, h5, h6, h7, eI, at, h8, h9, ia, eJ, ib, ic, eK, eL i
	var id, ie, ig, eM, ih, ii, ij, eN, ik, il, im, eO, in, io, ip, eP i
	var iq, ir, is, eQ, it, iu, iv, iw, eR, r, ix, iy, eS, iz, eT, iA i
	var eU, iB, iC, eV, iD, iE, iF, iG, iH, iI, iJ, iK, eW, b2, iL, iM i
	var iN, iO, iP, iQ, iR, iS, f, g, aE, iT, au, av, eX, aF, iU, b3 i
	var iV, b4, b5, c, iW i
	_ = hB
	eY = m.G0
	e = eY - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if j == d {
		goto h
	}
	n = j - d
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	switch aG + -65 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	case 3:
		goto x
	case 5:
		goto k
	case 6:
		goto y
	case 10, 21, 49:
		goto z
	case 12:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	case 17:
		goto D
	case 18:
		goto E
	case 19:
		goto F
	case 20:
		goto g
	case 32:
		goto G
	case 33:
		goto H
	case 34:
		goto I
	case 35:
		goto J
	case 36:
		goto K
	case 37:
		goto L
	case 38:
		goto M
	case 39:
		goto N
	case 40:
		goto O
	case 41:
		goto P
	case 43:
		goto Q
	case 44:
		goto R
	case 45:
		goto S
	case 46:
		goto T
	case 50:
		goto U
	case 51:
		goto V
	case 52:
		goto W
	case 53:
		goto X
	case 54:
		goto Y
	case 55:
		goto Z
	case 56:
		goto aa
	case 57:
		goto ab
	}
h:
	iG = Fn8653(m, l0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	f = iG
e:
	if f != 0 {
		g = f
		goto d
	}
f:
	c = 0
b:
	m.G0 = e + 32
	return c
l:
	Fn9185(m)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	iT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if aE != iT {
		b5 = aE
		goto ac
	}
	au = *I(p.Add(a, v(u(l0))+148))
	av = aE - au
	eX = av << 1
	if au != l0+160 {
		goto ad
	}
	aF = Fn9055(m, eX)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if aF == 0 {
		goto l
	}
	if aE == au {
		goto m
	}
	if av == 0 {
		goto m
	}
	base.MemoryCopy(m, aF, au, av)
m:
	*I(p.Add(a, v(u(l0))+148)) = aF
	b4 = aF
ae:
	*I(p.Add(a, v(u(l0))+156)) = b4 + av>>1<<2
	b5 = b4 + av
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4))) = g
	*I(p.Add(a, v(u(l0))+152)) = b5 + 4
	c = g
	goto b
i:
	iR = Fn8641(m, l0)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	f = iR
	goto e
g:
	iP = Fn8656(m, l0)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	f = iP
	goto e
n:
	if b8 == 79 {
		goto i
	}
	goto g
o:
	eW = 0
	b2 = *I(p.Add(a, u(l0)))
	iL = *I(p.Add(a, v(u(l0))+4))
	if b2 == iL {
		c = eW
		goto b
	}
	iM = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 1))))
	if iM != 95 {
		c = eW
		goto b
	}
	*I(p.Add(a, u(l0))) = b2 + 1
	iN = Fn8655(m, l0, e+28, e+15)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	c = iN
	goto b
c:
	Fn8954(m)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iI = Fn8654(m, l0, e+20)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	g = iI
	goto d
E:
	if u(n) < 2 {
		goto af
	}
	iw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if iw == 116 {
		goto h
	}
af:
	eR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))) = b(eR)
	r = Fn8652(m, l0, eR, e+28)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+16)) = r
	if r == 0 {
		goto f
	}
	iy = *I(p.Add(a, v(u(l0))+4))
	eS = *I(p.Add(a, u(l0)))
	if iy != eS {
		goto ag
	}
	iz = i(*B(p.Add(a, v(u(e))+28)))
	if iz == 0 {
		g = r
		goto d
	}
	c = r
	goto b
y:
	*I(p.Add(a, u(l0))) = d + 1
	eQ = Fn8594(m, l0)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = eQ
	if eQ == 0 {
		goto f
	}
	iu = Fn8651(m, l0, e+20)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	g = iu
	goto d
w:
	*I(p.Add(a, u(l0))) = d + 1
	eP = Fn8594(m, l0)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = eP
	if eP == 0 {
		goto f
	}
	ir = Fn8650(m, l0, e+20)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	g = ir
	goto d
B:
	*I(p.Add(a, u(l0))) = d + 1
	eO = Fn8594(m, l0)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = eO
	if eO == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = 1
	io = Fn8649(m, l0, e+20, e+28)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	g = io
	goto d
D:
	*I(p.Add(a, u(l0))) = d + 1
	eN = Fn8594(m, l0)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = eN
	if eN == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = 0
	il = Fn8649(m, l0, e+20, e+28)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	g = il
	goto d
C:
	*I(p.Add(a, u(l0))) = d + 1
	eM = Fn8594(m, l0)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = eM
	if eM == 0 {
		goto f
	}
	ii = Fn8648(m, l0, e+20)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	g = ii
	goto d
F:
	if u(n) < 2 {
		goto q
	}
	h7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	eI = h7 + -101
	if 16 < u(eI) {
		goto q
	}
	if i(1)<<(uint(eI)%32)&81921 != 0 {
		goto h
	}
q:
	at = Fn8644(m, l0)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+16)) = at
	if at == 0 {
		goto f
	}
	h9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 1))))
	if h9 != 1 {
		g = at
		goto d
	}
	ia = *I(p.Add(a, v(u(l0))+4))
	eJ = *I(p.Add(a, u(l0)))
	if ia == eJ {
		g = at
		goto d
	}
	ib = i(*B(p.Add(a, base.MemoryEA(m, v(u(eJ)), 0, 1))))
	if ib != 73 {
		g = at
		goto d
	}
	Fn8645(m, l0+148, e+16)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	eK = 0
	eL = Fn8646(m, l0, eK)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = eL
	if eL == 0 {
		c = eK
		goto b
	}
	ie = Fn8647(m, l0, e+16, e+20)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	g = ie
	goto d
A:
	*I(p.Add(a, u(l0))) = d + 1
	eG = Fn8594(m, l0)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = eG
	if eG != 0 {
		goto ah
	}
	f = 0
	goto e
v:
	q = d + 1
	*I(p.Add(a, u(l0))) = q
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = aD
	if j == q {
		goto r
	}
	hQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if 9 < u(hQ+-48) {
		goto ai
	}
	bX = d + 1
	bY = q
aj:
	hR = i(*S(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 1))))
	if u(hR+-48) <= 9 {
		goto ak
	}
	eC = bX
al:
	*I(p.Add(a, v(u(e))+20)) = q
	*I(p.Add(a, v(u(e))+24)) = eC - q
	hS = Fn8623(m, l0, e+20)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+28)) = hS
	eD = 0
	b0 = *I(p.Add(a, u(l0)))
	hU = *I(p.Add(a, v(u(l0))+4))
	if b0 == hU {
		f = eD
		goto e
	}
	hV = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 1))))
	if hV != 95 {
		f = eD
		goto e
	}
	*I(p.Add(a, u(l0))) = b0 + 1
s:
	eF = Fn8594(m, l0)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+20)) = eF
	if eF != 0 {
		goto am
	}
	f = 0
	goto e
k:
	hO = Fn8641(m, l0)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	f = hO
	goto e
x:
	l = 0
	if u(n) < 2 {
		c = l
		goto b
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	switch as + -65 {
	case 0:
		goto an
	case 1, 20:
		goto ao
	default:
		c = l
		goto b
	case 5:
		goto ap
	case 10, 42:
		goto aq
	case 14, 46, 54, 55:
		goto k
	case 17:
		goto ar
	case 18:
		goto as
	case 19, 51:
		goto at
	case 32:
		goto au
	case 34:
		goto av
	case 35:
		goto aw
	case 36:
		goto ax
	case 37:
		goto ay
	case 39:
		goto az
	case 40:
		goto aA
	case 45:
		goto aB
	case 47:
		goto aC
	case 50:
		goto aD
	case 52:
		goto aE
	case 53:
		goto aF
	}
W:
	bK = d + 1
	*I(p.Add(a, u(l0))) = bK
	if j == bK {
		goto f
	}
	f3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))))
	if u((f3+-58)&255) < 246 {
		goto f
	}
	ee = 0
	s = ee
	ax = ee
aG:
	bL = d + s
	bM = bL + 2
	*I(p.Add(a, u(l0))) = bM
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(bL+1)), 0, 1))))
	ay = ax*10 + bN + -48
	if bM == j {
		goto aH
	}
	f4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 1))))
	if u((f4+-48)&255) <= 9 {
		s = s + 1
		ax = ay
		goto aG
	}
aH:
	if u(n-s+-2) < u(ay) {
		goto f
	}
	bO = d + (ax*10 + bN) + s + -46
	*I(p.Add(a, u(l0))) = bO
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = ay
	*I(p.Add(a, v(u(e))+20)) = bL + 2
	if ay == 0 {
		goto f
	}
	if bO == j {
		goto p
	}
	f5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 1))))
	if f5 != 73 {
		goto p
	}
	*I(p.Add(a, u(l0))) = d + (ax*10 + bN) + s + -45
	ef = Fn8594(m, l0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = ef
	if ef == 0 {
		goto f
	}
	bP = *I(p.Add(a, u(l0)))
	f7 = *I(p.Add(a, v(u(l0))+4))
	if bP == f7 {
		goto f
	}
	f8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 1))))
	if f8 != 69 {
		goto f
	}
	*I(p.Add(a, u(l0))) = bP + 1
	f9 = Fn8618(m, l0, e+20, e+28)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	g = f9
	goto d
ab:
	*I(p.Add(a, u(l0))) = d + 1
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	if u(d8+-4072) <= 4294963207 {
		goto aI
	}
	bI = d8
	bJ = bH
aJ:
	ea = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 4, 4))) = bI + ea
	ar = bJ + bI
	eb = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+12)), 0, 1))) = b(eb)
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+20)), 0, 4))) = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+ea)), 0, 4))) = 1378229
	ec = ar + eb
	*I(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 4))) = 9696300
	ed = ar + 13
	f1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 2))))
	f2 = f1&61440 | 1344
	*H(p.Add(a, u(ed))) = h(f2)
	c = ec
	goto b
M:
	*I(p.Add(a, u(l0))) = d + 1
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 4, 4)))
	if u(d2+-4072) <= 4294963207 {
		goto aK
	}
	bF = d2
	bG = bE
aL:
	d4 = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4))) = bF + d4
	ap = bG + bF
	d5 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(ap+12)), 0, 1))) = b(d5)
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+20)), 0, 4))) = 10
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+d4)), 0, 4))) = 1035212
	d6 = ap + d5
	*I(p.Add(a, base.MemoryEA(m, v(u(d6)), 0, 4))) = 9696300
	d7 = ap + 13
	fY = i(*H(p.Add(a, base.MemoryEA(m, v(u(d7)), 0, 2))))
	fZ = fY&61440 | 1344
	*H(p.Add(a, u(d7))) = h(fZ)
	c = d6
	goto b
K:
	*I(p.Add(a, u(l0))) = d + 1
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	if u(dW+-4072) <= 4294963207 {
		goto aM
	}
	bC = dW
	bD = bB
aN:
	dY = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4))) = bC + dY
	an = bD + bC
	dZ = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(an+12)), 0, 1))) = b(dZ)
	*I(p.Add(a, base.MemoryEA(m, v(u(an+20)), 0, 4))) = 11
	*I(p.Add(a, base.MemoryEA(m, v(u(an+dY)), 0, 4))) = 412654
	d0 = an + dZ
	*I(p.Add(a, base.MemoryEA(m, v(u(d0)), 0, 4))) = 9696300
	d1 = an + 13
	fV = i(*H(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 2))))
	fW = fV&61440 | 1344
	*H(p.Add(a, u(d1))) = h(fW)
	c = d0
	goto b
J:
	*I(p.Add(a, u(l0))) = d + 1
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	if u(dQ+-4072) <= 4294963207 {
		goto aO
	}
	bz = dQ
	bA = by
aP:
	dS = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4, 4))) = bz + dS
	al = bA + bz
	dT = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(al+12)), 0, 1))) = b(dT)
	*I(p.Add(a, base.MemoryEA(m, v(u(al+20)), 0, 4))) = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(al+dS)), 0, 4))) = 412659
	dU = al + dT
	*I(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 4))) = 9696300
	dV = al + 13
	fS = i(*H(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 2))))
	fT = fS&61440 | 1344
	*H(p.Add(a, u(dV))) = h(fT)
	c = dU
	goto b
L:
	*I(p.Add(a, u(l0))) = d + 1
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	if u(dK+-4072) <= 4294963207 {
		goto aQ
	}
	bw = dK
	bx = bv
aR:
	dM = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4))) = bw + dM
	aj = bx + bw
	dN = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(aj+12)), 0, 1))) = b(dN)
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+20)), 0, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+dM)), 0, 4))) = 99090
	dO = aj + dN
	*I(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 4))) = 9696300
	dP = aj + 13
	fP = i(*H(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 2))))
	fQ = fP&61440 | 1344
	*H(p.Add(a, u(dP))) = h(fQ)
	c = dO
	goto b
T:
	*I(p.Add(a, u(l0))) = d + 1
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	if u(dE+-4072) <= 4294963207 {
		goto aS
	}
	bt = dE
	bu = bs
aT:
	dG = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4))) = bt + dG
	ah = bu + bt
	dH = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(ah+12)), 0, 1))) = b(dH)
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+20)), 0, 4))) = 17
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+dG)), 0, 4))) = 1035194
	dI = ah + dH
	*I(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 4))) = 9696300
	dJ = ah + 13
	fM = i(*H(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 2))))
	fN = fM&61440 | 1344
	*H(p.Add(a, u(dJ))) = h(fN)
	c = dI
	goto b
S:
	*I(p.Add(a, u(l0))) = d + 1
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	if u(dz+-4072) <= 4294963207 {
		goto aU
	}
	bp = dz
	bq = bo
aV:
	dB = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 4, 4))) = bp + dB
	af = bq + bp
	br = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(af+12)), 0, 1))) = b(br)
	*I(p.Add(a, base.MemoryEA(m, v(u(af+20)), 0, 4))) = br
	*I(p.Add(a, base.MemoryEA(m, v(u(af+dB)), 0, 4))) = 1035203
	dC = af + br
	*I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4))) = 9696300
	dD = af + 13
	fJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 2))))
	fK = fJ&61440 | 1344
	*H(p.Add(a, u(dD))) = h(fK)
	c = dC
	goto b
aa:
	*I(p.Add(a, u(l0))) = d + 1
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	if u(dt+-4072) <= 4294963207 {
		goto aW
	}
	bm = dt
	bn = bl
aX:
	dv = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4))) = bm + dv
	ad = bn + bm
	dw = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(ad+12)), 0, 1))) = b(dw)
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+20)), 0, 4))) = 18
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+dv)), 0, 4))) = 346043
	dx = ad + dw
	*I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4))) = 9696300
	dy = ad + 13
	fG = i(*H(p.Add(a, base.MemoryEA(m, v(u(dy)), 0, 2))))
	fH = fG&61440 | 1344
	*H(p.Add(a, u(dy))) = h(fH)
	c = dx
	goto b
Z:
	*I(p.Add(a, u(l0))) = d + 1
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	if u(dn+-4072) <= 4294963207 {
		goto aY
	}
	bj = dn
	bk = bi
aZ:
	dp = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4))) = bj + dp
	ab = bk + bj
	dq = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+12)), 0, 1))) = b(dq)
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+20)), 0, 4))) = 9
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+dp)), 0, 4))) = 346052
	dr = ab + dq
	*I(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 4))) = 9696300
	ds = ab + 13
	fD = i(*H(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 2))))
	fE = fD&61440 | 1344
	*H(p.Add(a, u(ds))) = h(fE)
	c = dr
	goto b
R:
	*I(p.Add(a, u(l0))) = d + 1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	if u(dg+-4072) <= 4294963207 {
		goto a0
	}
	bg = dg
	bh = bf
a1:
	di = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4))) = bg + di
	Z = bh + bg
	dj = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(Z+12)), 0, 1))) = b(dj)
	dk = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+20)), 0, 4))) = dk
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+di)), 0, 4))) = 346062
	dl = Z + dj
	*I(p.Add(a, base.MemoryEA(m, v(u(dl)), 0, 4))) = 9696300
	dm = Z + dk
	fA = i(*H(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 2))))
	fB = fA&61440 | 1344
	*H(p.Add(a, u(dm))) = h(fB)
	c = dl
	goto b
Q:
	*I(p.Add(a, u(l0))) = d + 1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	if u(da+-4072) <= 4294963207 {
		goto a2
	}
	bd = da
	be = bc
a3:
	dc = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 4))) = bd + dc
	X = be + bd
	dd = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(X+12)), 0, 1))) = b(dd)
	*I(p.Add(a, base.MemoryEA(m, v(u(X+20)), 0, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(X+dc)), 0, 4))) = 346071
	de = X + dd
	*I(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 4))) = 9696300
	df = X + 13
	fx = i(*H(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 2))))
	fy = fx&61440 | 1344
	*H(p.Add(a, u(df))) = h(fy)
	c = de
	goto b
P:
	*I(p.Add(a, u(l0))) = d + 1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	if u(c3+-4072) <= 4294963207 {
		goto a4
	}
	ba = c3
	bb = a9
a5:
	c5 = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4))) = ba + c5
	V = bb + ba
	c6 = 12
	c7 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(V+c6)), 0, 1))) = b(c7)
	*I(p.Add(a, base.MemoryEA(m, v(u(V+20)), 0, 4))) = c6
	*I(p.Add(a, base.MemoryEA(m, v(u(V+c5)), 0, 4))) = 77665
	c8 = V + c7
	*I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4))) = 9696300
	c9 = V + 13
	fu = i(*H(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 2))))
	fv = fu&61440 | 1344
	*H(p.Add(a, u(c9))) = h(fv)
	c = c8
	goto b
O:
	*I(p.Add(a, u(l0))) = d + 1
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	if u(cX+-4072) <= 4294963207 {
		goto a6
	}
	a7 = cX
	a8 = a6
a7:
	cZ = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4))) = a7 + cZ
	T = a8 + a7
	c0 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(T+12)), 0, 1))) = b(c0)
	*I(p.Add(a, base.MemoryEA(m, v(u(T+20)), 0, 4))) = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(T+cZ)), 0, 4))) = 77674
	c1 = T + c0
	*I(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 4))) = 9696300
	c2 = T + 13
	fr = i(*H(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 2))))
	fs = fr&61440 | 1344
	*H(p.Add(a, u(c2))) = h(fs)
	c = c1
	goto b
V:
	*I(p.Add(a, u(l0))) = d + 1
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	if u(cR+-4072) <= 4294963207 {
		goto a8
	}
	a4 = cR
	a5 = a3
a9:
	cT = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4))) = a4 + cT
	Q = a5 + a4
	cU = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+12)), 0, 1))) = b(cU)
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+20)), 0, 4))) = 14
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+cT)), 0, 4))) = 67884
	cV = Q + cU
	*I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4))) = 9696300
	cW = Q + 13
	fo = i(*H(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 2))))
	fp = fo&61440 | 1344
	*H(p.Add(a, u(cW))) = h(fp)
	c = cV
	goto b
U:
	*I(p.Add(a, u(l0))) = d + 1
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	if u(cL+-4072) <= 4294963207 {
		goto ba
	}
	a1 = cL
	a2 = a0
bb:
	cN = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4))) = a1 + cN
	O = a2 + a1
	cO = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(O+12)), 0, 1))) = b(cO)
	*I(p.Add(a, base.MemoryEA(m, v(u(O+20)), 0, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(O+cN)), 0, 4))) = 67893
	cP = O + cO
	*I(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 4))) = 9696300
	cQ = O + 13
	fl = i(*H(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 2))))
	fm = fl&61440 | 1344
	*H(p.Add(a, u(cQ))) = h(fm)
	c = cP
	goto b
N:
	*I(p.Add(a, u(l0))) = d + 1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	if u(cE+-4072) <= 4294963207 {
		goto bc
	}
	aY = cE
	aZ = aX
bd:
	cG = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4))) = aY + cG
	L = aZ + aY
	cH = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(L+12)), 0, 1))) = b(cH)
	cI = 13
	*I(p.Add(a, base.MemoryEA(m, v(u(L+20)), 0, 4))) = cI
	*I(p.Add(a, base.MemoryEA(m, v(u(L+cG)), 0, 4))) = 238362
	cJ = L + cH
	*I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4))) = 9696300
	cK = L + cI
	fi = i(*H(p.Add(a, base.MemoryEA(m, v(u(cK)), 0, 2))))
	fj = fi&61440 | 1344
	*H(p.Add(a, u(cK))) = h(fj)
	c = cJ
	goto b
G:
	*I(p.Add(a, u(l0))) = d + 1
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	if u(cy+-4072) <= 4294963207 {
		goto be
	}
	aV = cy
	aW = aU
bf:
	cA = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4))) = aV + cA
	J = aW + aV
	cB = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(J+12)), 0, 1))) = b(cB)
	*I(p.Add(a, base.MemoryEA(m, v(u(J+20)), 0, 4))) = 11
	*I(p.Add(a, base.MemoryEA(m, v(u(J+cA)), 0, 4))) = 238364
	cC = J + cB
	*I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4))) = 9696300
	cD = J + 13
	ff = i(*H(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 2))))
	fg = ff&61440 | 1344
	*H(p.Add(a, u(cD))) = h(fg)
	c = cC
	goto b
I:
	*I(p.Add(a, u(l0))) = d + 1
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	if u(cs+-4072) <= 4294963207 {
		goto bg
	}
	aS = cs
	aT = aR
bh:
	cu = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4))) = aS + cu
	F = aT + aS
	cv = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(F+12)), 0, 1))) = b(cv)
	*I(p.Add(a, base.MemoryEA(m, v(u(F+20)), 0, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(F+cu)), 0, 4))) = 238371
	cw = F + cv
	*I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4))) = 9696300
	cx = F + 13
	fc = i(*H(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 2))))
	fd = fc&61440 | 1344
	*H(p.Add(a, u(cx))) = h(fd)
	c = cw
	goto b
H:
	*I(p.Add(a, u(l0))) = d + 1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	if u(cm+-4072) <= 4294963207 {
		goto bi
	}
	aP = cm
	aQ = aO
bj:
	co = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4))) = aP + co
	D = aQ + aP
	cp = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(D+12)), 0, 1))) = b(cp)
	*I(p.Add(a, base.MemoryEA(m, v(u(D+20)), 0, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(D+co)), 0, 4))) = 306726
	cq = D + cp
	*I(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 4))) = 9696300
	cr = D + 13
	e9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 2))))
	fa = e9&61440 | 1344
	*H(p.Add(a, u(cr))) = h(fa)
	c = cq
	goto b
Y:
	*I(p.Add(a, u(l0))) = d + 1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	if u(cg+-4072) <= 4294963207 {
		goto bk
	}
	aM = cg
	aN = aL
bl:
	ci = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4))) = aM + ci
	A = aN + aM
	cj = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(A+12)), 0, 1))) = b(cj)
	*I(p.Add(a, base.MemoryEA(m, v(u(A+20)), 0, 4))) = 7
	*I(p.Add(a, base.MemoryEA(m, v(u(A+ci)), 0, 4))) = 100471
	ck = A + cj
	*I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4))) = 9696300
	cl = A + 13
	e6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 2))))
	e7 = e6&61440 | 1344
	*H(p.Add(a, u(cl))) = h(e7)
	c = ck
	goto b
X:
	*I(p.Add(a, u(l0))) = d + 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if u(ca+-4072) <= 4294963207 {
		goto bm
	}
	aJ = ca
	aK = aI
bn:
	cc = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4))) = aJ + cc
	y = aK + aJ
	cd = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 1))) = b(cd)
	*I(p.Add(a, base.MemoryEA(m, v(u(y+20)), 0, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(y+cc)), 0, 4))) = 452840
	ce = y + cd
	*I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4))) = 9696300
	cf = y + 13
	e3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 2))))
	e4 = e3&61440 | 1344
	*H(p.Add(a, u(cf))) = h(e4)
	c = ce
	goto b
z:
	aH = base.B2i32(aG == 114)
	if u(n) <= u(aH) {
		goto g
	}
	if aG == 114 {
		goto bo
	}
	b6 = 1
bp:
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+aH)), 0, 1))))
	if eZ&255 == 86 {
		goto bq
	}
	w = aH
br:
	if u(n) <= u(w) {
		aw = w
		goto bs
	}
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 1))))
	aw = w + base.B2i32(e0&255 == 75)
bs:
	if u(n) <= u(aw) {
		goto g
	}
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+aw)), 0, 1))))
	switch e1 + -68 {
	case 0:
		goto bt
	default:
		goto g
	case 2:
		goto i
	}
bo:
	b6 = 2
	goto bp
bq:
	w = b6
	goto br
bt:
	b7 = aw + 1
	if u(n) <= u(b7) {
		goto g
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+b7)), 0, 1))))
	b9 = b8 + -111
	if 9 < u(b9) {
		goto n
	}
	if i(1)<<(uint(b9)%32)&769 == 0 {
		goto n
	}
	goto i
bm:
	x = Fn9055(m, 4096)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	cb = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = cb
	*I(p.Add(a, u(x))) = aI
	*I(p.Add(a, v(u(l0))+v(k[0]))) = x
	aJ = cb
	aK = x
	goto bn
a:
	return 0
bk:
	z = Fn9055(m, 4096)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	ch = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = ch
	*I(p.Add(a, u(z))) = aL
	*I(p.Add(a, v(u(l0))+v(k[0]))) = z
	aM = ch
	aN = z
	goto bl
bi:
	C = Fn9055(m, 4096)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	cn = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = cn
	*I(p.Add(a, u(C))) = aO
	*I(p.Add(a, v(u(l0))+v(k[0]))) = C
	aP = cn
	aQ = C
	goto bj
bg:
	E = Fn9055(m, 4096)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	ct = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = ct
	*I(p.Add(a, u(E))) = aR
	*I(p.Add(a, v(u(l0))+v(k[0]))) = E
	aS = ct
	aT = E
	goto bh
be:
	G = Fn9055(m, 4096)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	cz = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = cz
	*I(p.Add(a, u(G))) = aU
	*I(p.Add(a, v(u(l0))+v(k[0]))) = G
	aV = cz
	aW = G
	goto bf
bc:
	K = Fn9055(m, 4096)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	cF = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = cF
	*I(p.Add(a, u(K))) = aX
	*I(p.Add(a, v(u(l0))+v(k[0]))) = K
	aY = cF
	aZ = K
	goto bd
ba:
	N = Fn9055(m, 4096)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	cM = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = cM
	*I(p.Add(a, u(N))) = a0
	*I(p.Add(a, v(u(l0))+v(k[0]))) = N
	a1 = cM
	a2 = N
	goto bb
a8:
	P = Fn9055(m, 4096)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	cS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = cS
	*I(p.Add(a, u(P))) = a3
	*I(p.Add(a, v(u(l0))+v(k[0]))) = P
	a4 = cS
	a5 = P
	goto a9
a6:
	R = Fn9055(m, 4096)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if R == 0 {
		goto c
	}
	cY = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = cY
	*I(p.Add(a, u(R))) = a6
	*I(p.Add(a, v(u(l0))+v(k[0]))) = R
	a7 = cY
	a8 = R
	goto a7
a4:
	U = Fn9055(m, 4096)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	c4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = c4
	*I(p.Add(a, u(U))) = a9
	*I(p.Add(a, v(u(l0))+v(k[0]))) = U
	ba = c4
	bb = U
	goto a5
a2:
	W = Fn9055(m, 4096)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if W == 0 {
		goto c
	}
	db = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = db
	*I(p.Add(a, u(W))) = bc
	*I(p.Add(a, v(u(l0))+v(k[0]))) = W
	bd = db
	be = W
	goto a3
a0:
	Y = Fn9055(m, 4096)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	dh = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = dh
	*I(p.Add(a, u(Y))) = bf
	*I(p.Add(a, v(u(l0))+v(k[0]))) = Y
	bg = dh
	bh = Y
	goto a1
aY:
	aa = Fn9055(m, 4096)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if aa == 0 {
		goto c
	}
	do = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = do
	*I(p.Add(a, u(aa))) = bi
	*I(p.Add(a, v(u(l0))+v(k[0]))) = aa
	bj = do
	bk = aa
	goto aZ
aW:
	ac = Fn9055(m, 4096)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	du = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = du
	*I(p.Add(a, u(ac))) = bl
	*I(p.Add(a, v(u(l0))+v(k[0]))) = ac
	bm = du
	bn = ac
	goto aX
aU:
	ae = Fn9055(m, 4096)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if ae == 0 {
		goto c
	}
	dA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = dA
	*I(p.Add(a, u(ae))) = bo
	*I(p.Add(a, v(u(l0))+v(k[0]))) = ae
	bp = dA
	bq = ae
	goto aV
aS:
	ag = Fn9055(m, 4096)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if ag == 0 {
		goto c
	}
	dF = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = dF
	*I(p.Add(a, u(ag))) = bs
	*I(p.Add(a, v(u(l0))+v(k[0]))) = ag
	bt = dF
	bu = ag
	goto aT
aQ:
	ai = Fn9055(m, 4096)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if ai == 0 {
		goto c
	}
	dL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = dL
	*I(p.Add(a, u(ai))) = bv
	*I(p.Add(a, v(u(l0))+v(k[0]))) = ai
	bw = dL
	bx = ai
	goto aR
aO:
	ak = Fn9055(m, 4096)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	dR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = dR
	*I(p.Add(a, u(ak))) = by
	*I(p.Add(a, v(u(l0))+v(k[0]))) = ak
	bz = dR
	bA = ak
	goto aP
aM:
	am = Fn9055(m, 4096)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if am == 0 {
		goto c
	}
	dX = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = dX
	*I(p.Add(a, u(am))) = bB
	*I(p.Add(a, v(u(l0))+v(k[0]))) = am
	bC = dX
	bD = am
	goto aN
aK:
	ao = Fn9055(m, 4096)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if ao == 0 {
		goto c
	}
	d3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = d3
	*I(p.Add(a, u(ao))) = bE
	*I(p.Add(a, v(u(l0))+v(k[0]))) = ao
	bF = d3
	bG = ao
	goto aL
aI:
	aq = Fn9055(m, 4096)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if aq == 0 {
		goto c
	}
	d9 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = d9
	*I(p.Add(a, u(aq))) = bH
	*I(p.Add(a, v(u(l0))+v(k[0]))) = aq
	bI = d9
	bJ = aq
	goto aJ
aC:
	*I(p.Add(a, u(l0))) = d + 2
	eA = Fn8594(m, l0)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = eA
	if eA == 0 {
		c = l
		goto b
	}
	hM = Fn8640(m, l0, e+20)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	g = hM
	goto d
aF:
	hJ = Fn8639(m, l0)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	f = hJ
	goto e
at:
	hH = Fn8638(m, l0)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	f = hH
	goto e
aB:
	*I(p.Add(a, u(l0))) = d + 2
	hF = Fn8636(m, l0, 100456)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	c = hF
	goto b
aq:
	*I(p.Add(a, u(l0))) = d + 2
	hB = base.B2i32(as == 107)
	if as == 107 {
		goto bu
	}
	ew = 15
bv:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = ew
	if as == 107 {
		goto bw
	}
	ex = 1426492
bx:
	*I(p.Add(a, v(u(e))+20)) = ex
	ey = 0
	ez = Fn8607(m, l0, ey)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = ez
	if ez == 0 {
		c = ey
		goto b
	}
	hD = Fn8637(m, l0, e+28, e+20)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	c = hD
	goto b
av:
	*I(p.Add(a, u(l0))) = d + 2
	hz = Fn8636(m, l0, 1426493)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	c = hz
	goto b
au:
	*I(p.Add(a, u(l0))) = d + 2
	hx = Fn8621(m, l0, 253162)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	c = hx
	goto b
aE:
	*I(p.Add(a, u(l0))) = d + 2
	hv = Fn8635(m, l0, 100479)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	c = hv
	goto b
aD:
	*I(p.Add(a, u(l0))) = d + 2
	ht = Fn8634(m, l0, 100503)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	c = ht
	goto b
aA:
	*I(p.Add(a, u(l0))) = d + 2
	hr = Fn8634(m, l0, 100512)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	c = hr
	goto b
ao:
	t = d + 2
	*I(p.Add(a, u(l0))) = t
	*B(p.Add(a, v(u(e))+15)) = b(base.B2i32(as == 66))
	if j == t {
		goto t
	}
	hm = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if 9 < u(hm+-48) {
		goto t
	}
	bU = d + 2
	bV = t
by:
	hn = i(*S(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))))
	if u(hn+-48) <= 9 {
		goto bz
	}
	eu = bU
bA:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = eu - t
	ho = Fn8623(m, l0, e+20)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = ho
	goto o
as:
	aC = d + 2
	*I(p.Add(a, u(l0))) = aC
	if j == aC {
		c = l
		goto b
	}
	bT = j - aC
	if u(bT) < 2 {
		c = l
		goto b
	}
	gU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if gU&255 != 68 {
		c = l
		goto b
	}
	gV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	switch gV + -65 {
	case 0:
		goto bB
	default:
		c = l
		goto b
	case 17:
		goto bC
	}
ar:
	if n != 2 {
		goto bD
	}
	*I(p.Add(a, u(l0))) = d + 3
	c = l
	goto b
an:
	if n != 2 {
		goto bE
	}
	*I(p.Add(a, u(l0))) = d + 3
	c = l
	goto b
ap:
	o = d + 2
	*I(p.Add(a, u(l0))) = o
	eg = j - o
	if u(eg) < 3 {
		goto u
	}
	bQ = o
	bR = 535536
	eh = 3
bF:
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 1))))
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 1))))
	if ei != ej {
		goto bG
	}
	ek = 1
	el = eh + -1
	if el != 0 {
		bQ = bQ + ek
		bR = bR + ek
		eh = el
		goto bF
	}
	em = 0
bH:
	if em != 0 {
		goto u
	}
	*I(p.Add(a, u(l0))) = d + 5
	gj = Fn8622(m, l0, 100487)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	c = gj
	goto b
az:
	*I(p.Add(a, u(l0))) = d + 2
	gh = Fn8621(m, l0, 357556)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	c = gh
	goto b
ay:
	*I(p.Add(a, u(l0))) = d + 2
	gf = Fn8619(m, l0, 1065883)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	c = gf
	goto b
ax:
	*I(p.Add(a, u(l0))) = d + 2
	gd = Fn8620(m, l0, 1035230)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	c = gd
	goto b
aw:
	*I(p.Add(a, u(l0))) = d + 2
	gb = Fn8619(m, l0, 1054342)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	c = gb
	goto b
u:
	en = 0
	if j != o {
		goto bI
	}
	eo = 0
	aA = eo
	aB = eo
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = aB
	*I(p.Add(a, v(u(e))+20)) = aA
	gn = Fn8623(m, l0, e+20)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = gn
	bS = *I(p.Add(a, u(l0)))
	gq = *I(p.Add(a, v(u(l0))+4))
	if bS == gq {
		c = en
		goto b
	}
	gr = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 1))))
	if gr != 95 {
		c = en
		goto b
	}
	*I(p.Add(a, u(l0))) = bS + 1
	gs = Fn8624(m, l0, e+28)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	c = gs
	goto b
bG:
	em = ei - ej
	goto bH
bI:
	ep = 0
	gl = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 9 < u(gl+-48) {
		aA = ep
		aB = ep
		goto j
	}
	az = 2
bJ:
	eq = d + az
	gm = i(*S(p.Add(a, base.MemoryEA(m, v(u(eq)), 0, 1))))
	if u(gm+-48) < 10 {
		goto bK
	}
	aA = o
	aB = az + -2
	goto j
bL:
	aA = o
	aB = eg
	goto j
bK:
	er = 1
	*I(p.Add(a, u(l0))) = eq + er
	es = az + er
	if d+es != j {
		az = es
		goto bJ
	}
	goto bL
bE:
	gu = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	*I(p.Add(a, u(l0))) = d + 3
	switch gu + -105 {
	case 0:
		goto bM
	case 1:
		goto bN
	default:
		c = l
		goto b
	case 3:
		goto bO
	case 4:
	case 10:
		goto bP
	case 11:
		goto bQ
	}
	gF = Fn8629(m, l0, 298796)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	c = gF
	goto b
bO:
	gD = Fn8628(m, l0, 298805)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	c = gD
	goto b
bN:
	gB = Fn8622(m, l0, 298822)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	c = gB
	goto b
bM:
	gz = Fn8627(m, l0, 298831)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	c = gz
	goto b
bQ:
	gx = Fn8626(m, l0, 298740)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	c = gx
	goto b
bP:
	gv = Fn8625(m, l0, 298749)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	c = gv
	goto b
bD:
	gH = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	*I(p.Add(a, u(l0))) = d + 3
	switch gH + -105 {
	case 0:
		goto bR
	case 1:
		goto bS
	default:
		c = l
		goto b
	case 3:
		goto bT
	case 4:
	case 10:
		goto bU
	case 11:
		goto bV
	}
	gS = Fn8629(m, l0, 98790)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	c = gS
	goto b
bT:
	gQ = Fn8628(m, l0, 98799)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	c = gQ
	goto b
bS:
	gO = Fn8622(m, l0, 98816)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	c = gO
	goto b
bR:
	gM = Fn8627(m, l0, 98825)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	c = gM
	goto b
bV:
	gK = Fn8626(m, l0, 98734)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	c = gK
	goto b
bU:
	gI = Fn8625(m, l0, 98743)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	c = gI
	goto b
bC:
	if 2 < u(bT) {
		goto bW
	}
	*I(p.Add(a, u(l0))) = d + 5
	c = l
	goto b
bB:
	if !(2 < u(bT)) {
		*I(p.Add(a, u(l0))) = d + 5
		c = l
		goto b
	}
	gW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*I(p.Add(a, u(l0))) = d + 5
	switch gW + -105 {
	case 0:
		goto bX
	case 1:
		goto bY
	default:
		c = l
		goto b
	case 3:
		goto bZ
	case 4:
	case 10:
		goto b0
	case 11:
		goto b1
	}
	g7 = Fn8633(m, l0, 298791)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	c = g7
	goto b
bZ:
	g5 = Fn8632(m, l0, 298774)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	c = g5
	goto b
bY:
	g3 = Fn8629(m, l0, 298817)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	c = g3
	goto b
bX:
	g1 = Fn8628(m, l0, 298762)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	c = g1
	goto b
b1:
	gZ = Fn8631(m, l0, 298735)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	c = gZ
	goto b
b0:
	gX = Fn8630(m, l0, 298717)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	c = gX
	goto b
bW:
	g9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*I(p.Add(a, u(l0))) = d + 5
	switch g9 + -105 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
		c = l
		goto b
	case 3:
		goto b4
	case 4:
	case 10:
		goto b5
	case 11:
		goto b6
	}
	hk = Fn8633(m, l0, 98785)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	c = hk
	goto b
b4:
	hi = Fn8632(m, l0, 98768)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	c = hi
	goto b
b3:
	hg = Fn8629(m, l0, 98811)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	c = hg
	goto b
b2:
	he = Fn8628(m, l0, 98756)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	c = he
	goto b
b6:
	hc = Fn8631(m, l0, 98729)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	c = hc
	goto b
b5:
	ha = Fn8630(m, l0, 98711)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	c = ha
	goto b
t:
	ev = Fn8615(m, l0)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = ev
	if ev != 0 {
		goto o
	}
	c = 0
	goto b
b7:
	eu = j
	goto bA
bz:
	et = 1
	bW = bV + et
	*I(p.Add(a, u(l0))) = bW
	if bW != j {
		bU = bU + et
		bV = bW
		goto by
	}
	goto b7
bu:
	ew = 5
	goto bv
bw:
	ex = 253161
	goto bx
r:
	eE = Fn8615(m, l0)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if eE == 0 {
		f = aD
		goto e
	}
	b1 = *I(p.Add(a, u(l0)))
	hY = *I(p.Add(a, v(u(l0))+4))
	if b1 == hY {
		f = aD
		goto e
	}
	hZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))))
	if hZ != 95 {
		f = aD
		goto e
	}
	*I(p.Add(a, u(l0))) = b1 + 1
	*I(p.Add(a, v(u(e))+28)) = eE
	goto s
ai:
	hW = i(*B(p.Add(a, u(q))))
	if hW != 95 {
		goto r
	}
	*I(p.Add(a, u(l0))) = d + 2
	goto s
b8:
	eC = j
	goto al
ak:
	eB = 1
	bZ = bY + eB
	*I(p.Add(a, u(l0))) = bZ
	if bZ != j {
		bX = bX + eB
		bY = bZ
		goto aj
	}
	goto b8
am:
	h1 = Fn8642(m, l0, e+20, e+28)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	f = h1
	goto e
ah:
	eH = Fn8594(m, l0)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = eH
	if eH == 0 {
		f = 0
		goto e
	}
	h5 = Fn8643(m, l0, e+20, e+28)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	f = h5
	goto e
ag:
	eT = i(*B(p.Add(a, v(u(e))+28)))
	iA = i(*B(p.Add(a, base.MemoryEA(m, v(u(eS)), 0, 1))))
	if iA != 73 {
		goto b9
	}
	eU = eT & 1
	if eU == 0 {
		goto ca
	}
	iB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 1))))
	if iB&1 == 0 {
		c = r
		goto b
	}
ca:
	if eU != 0 {
		goto cb
	}
	Fn8645(m, l0+148, e+16)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
cb:
	eV = Fn8646(m, l0, 0)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+20)) = eV
	if eV == 0 {
		goto f
	}
	iE = Fn8647(m, l0, e+16, e+20)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	g = iE
	goto d
b9:
	if eT&1 == 0 {
		g = r
		goto d
	}
	c = r
	goto b
ad:
	b3 = Fn9061(m, au, eX)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+148)) = b3
	if b3 == 0 {
		goto l
	}
	b4 = b3
	goto ae
}
func Fn8597(m *base.Module, l0 int32) int32 {
	a := m.M
	var aD, o, q, d, aE, aF, aa, ab, A, ac, aG, C, aH, aI, ad, ae i
	var aJ, aK, af, r, aL, ag, aM, s, aN, t, e, ah, w, aO, D, aP i
	var E, F, aQ, aR, aS, G, ai, f, aT, aj, K, L, ak, x, aU, al i
	var am, aV, aW, aX, N, an, aY, O, aZ, a0, a1, a2, a3, a4, g, a5 i
	var a6, ao, ap, a7, y, P, a8, aq, ar, as, Q, at, R, T, U, z i
	var au, a9, av, V, W, aw, ba, ax, bb, X, ay, l, bc, az, Y, Z i
	var aA, n, bd, aB, aC, be, bf, bg, bh, c, bi, bj i
	var bk j
	aD = m.G0
	o = aD - 16
	m.G0 = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	aE = base.B2i32(q == d)
	if aE == 0 {
		goto j
	}
	aa = -74
k:
	ab = q - d
	switch base.I32_rotl(aa, i(31)) {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 5:
		goto n
	case 7:
		goto o
	}
c:
	bg = Fn8594(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = bg
b:
	m.G0 = o + 16
	return c
j:
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aa = aF + -74
	goto k
d:
	Fn8954(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9185(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if q == d {
		goto c
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if a3 != 84 {
		goto c
	}
	if u(ab) < 2 {
		g = 0
		goto p
	}
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	g = a4
p:
	a5 = 316463
	a6 = i(*B(p.Add(a, base.MemoryEA(m, 316463, 0, 1))))
	if a6 != g&255 {
		goto q
	}
	T = a5
	U = 5
f:
	z = T
	au = U
r:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if a9 != g&255 {
		goto s
	}
	V = z
t:
	if V == 0 {
		goto c
	}
	if V-316463 == -1 {
		goto c
	}
	W = 0
	aw = Fn8662(m, l0, W)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if aw == 0 {
		c = W
		goto b
	}
	ax = Fn8597(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ax == 0 {
		c = W
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if u(ay+-4072) <= 4294963207 {
		goto u
	}
	Y = X
	Z = ay
v:
	aA = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = Z + aA
	n = Y + Z
	bd = 34
	*B(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 1))) = b(bd)
	*I(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 4))) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(n+aA)), 0, 4))) = aw
	aB = n + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = 9704068
	aC = n + 13
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	bf = be&61440 | 1344
	*H(p.Add(a, u(aC))) = h(bf)
	c = aB
	goto b
m:
	if u(ab) < 2 {
		goto g
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if aX != 90 {
		goto g
	}
	*I(p.Add(a, u(l0))) = d + 2
	N = 0
	an = Fn8592(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if an == 0 {
		c = N
		goto b
	}
	O = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, v(u(l0))+4))
	if O == aZ {
		c = N
		goto b
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if a0 != 69 {
		c = N
		goto b
	}
	*I(p.Add(a, u(l0))) = O + 1
	c = an
	goto b
l:
	ad = d + 1
	*I(p.Add(a, u(l0))) = ad
	ae = l0 + 20
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aK = *I(p.Add(a, v(u(l0))+8))
	af = q
	r = ad
w:
	if r == af {
		goto x
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aL == 69 {
		goto y
	}
x:
	ag = Fn8597(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ag != 0 {
		goto z
	}
	c = 0
	goto b
o:
	*I(p.Add(a, u(l0))) = d + 1
	A = 0
	ac = Fn8615(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if ac == 0 {
		c = A
		goto b
	}
	C = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, v(u(l0))+4))
	if C == aH {
		c = A
		goto b
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aI != 69 {
		c = A
		goto b
	}
	*I(p.Add(a, u(l0))) = C + 1
	c = ac
	goto b
a:
	return 0
y:
	*I(p.Add(a, u(l0))) = r + 1
	Fn8613(m, o+8, l0, (aJ-aK)>>2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if u(ai+-4072) <= 4294963207 {
		goto A
	}
	K = ai
	L = G
B:
	ak = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = K + ak
	x = L + K
	aU = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 1))) = b(aU)
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+ak)), 0, 8))) = bk
	al = x + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 9703948
	am = x + 13
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	aW = aV&61440 | 1344
	*H(p.Add(a, u(am))) = h(aW)
	c = al
	goto b
z:
	s = *I(p.Add(a, v(u(l0))+12))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if s != aN {
		F = s
		goto C
	}
	t = *I(p.Add(a, v(u(l0))+8))
	e = s - t
	ah = e << 1
	if t != ae {
		goto D
	}
	w = Fn9055(m, ah)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	if s == ae {
		goto h
	}
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, w, t, e)
h:
	*I(p.Add(a, v(u(l0))+8)) = w
	E = w
E:
	*I(p.Add(a, v(u(l0))+16)) = E + e>>1<<2
	F = E + e
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ag
	*I(p.Add(a, v(u(l0))+12)) = F + 4
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, u(l0)))
	af = aQ
	r = aR
	goto w
D:
	D = Fn9061(m, t, ah)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = D
	if D == 0 {
		goto e
	}
	E = D
	goto E
A:
	f = Fn9055(m, 4096)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = aj
	*I(p.Add(a, u(f))) = G
	*I(p.Add(a, v(u(l0))+v(k[0]))) = f
	K = aj
	L = f
	goto B
g:
	a1 = Fn8661(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = a1
	goto b
i:
	V = 0
	goto t
F:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, 316464, 0, 1))))
	if a7 == g&255 {
		at = ap
		R = ao
		goto G
	}
	y = ap
	P = ao
H:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aq = a8 ^ g&255*16843009
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		T = y
		U = P
		goto f
	}
	as = y + 4
	Q = P + -4
	if 3 < u(Q) {
		y = as
		P = Q
		goto H
	}
	at = as
	R = Q
G:
	if R == 0 {
		goto i
	}
	T = at
	U = R
	goto f
q:
	ao = 4
	ap = 316464
	goto F
s:
	av = au + -1
	if av != 0 {
		z = z + 1
		au = av
		goto r
	}
	goto i
u:
	l = Fn9055(m, 4096)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = az
	*I(p.Add(a, u(l))) = X
	*I(p.Add(a, v(u(l0))+v(k[0]))) = l
	Y = l
	Z = az
	goto v
}
func Fn8607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bS, d, w, x, bT, y, aV, bU, bV, aW, r, C, bW, aX, s, D i
	var bX, aY, aZ, g, at, bY, au, bZ, a0, av, aw, W, X, Y, E, a1 i
	var l, f, e, b0, b1, b2, Z, a2, b3, b4, b5, aa, a3, b6, b7, b8 i
	var ax, a4, F, b9, a5, ay, az, a6, G, ca, a7, a8, cb, cc, cd, ce i
	var cf, cg, aA, a9, J, ch, ba, aB, aC, bb, K, bc, bd, be, ci, cj i
	var ab, ck, cl, bf, cm, cn, L, co, cp, ac, aD, cq, bg, N, ad, cr i
	var ae, O, bh, af, cs, aE, ct, aF, aG, z, aH, cu, bi, bj, ag, cv i
	var cw, bk, cx, cy, ah, cz, ai, P, bl, bm, aj, cA, aI, cB, aJ, aK i
	var bn, bo, cC, cD, aL, bp, Q, cE, bq, aM, aN, br, R, cF, bs, bt i
	var cG, cH, cI, bu, cJ, cK, bv, cL, ak, n, o, cM, aO, cN, T, bw i
	var bx, by, bz, al, bA, bB, bC, am, cO, an, cP, cQ, cR, cS, U, aP i
	var cT, cU, bD, ao, t, cV, bE, V, bF, bG, cW, ap, cX, aQ, bH, aR i
	var aS, bI, aT, cY, cZ, bJ, c0, c1, c2, c3, c4, bK, c5, c6, c7, c8 i
	var q, A, bL, bM, bN, bO, aq, bP, bQ, bR, ar, c9, as, da, db, aU i
	var dc, c i
	var dd j
	_, _, _, _, _, _ = b0, c1, c4, c7, c8, dc
	bS = m.G0
	d = bS - 96
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, u(l0)))
	if w == x {
		goto C
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	switch bT + -78 {
	case 0:
		goto D
	default:
	case 12:
		goto E
	}
C:
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))) = b(bj)
	ag = Fn8652(m, l0, l1, d+16)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	if ag == 0 {
		c = bj
		goto a
	}
	cw = *I(p.Add(a, v(u(l0))+4))
	bk = *I(p.Add(a, u(l0)))
	if cw == bk {
		goto o
	}
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	if cx != 73 {
		goto o
	}
	cy = i(*B(p.Add(a, v(u(d))+16)))
	if cy != 0 {
		goto F
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if ah != cz {
		aK = ah
		goto G
	}
	ai = *I(p.Add(a, v(u(l0))+148))
	P = ah - ai
	bl = P << 1
	bm = l0 + 160
	if ai != bm {
		goto H
	}
	aj = Fn9055(m, bl)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if aj == 0 {
		goto e
	}
	if ah == bm {
		goto p
	}
	if P == 0 {
		goto p
	}
	base.MemoryCopy(m, aj, ai, P)
p:
	*I(p.Add(a, v(u(l0))+148)) = aj
	aJ = aj
I:
	*I(p.Add(a, v(u(l0))+156)) = aJ + P>>1<<2
	aK = aJ + P
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = ag
	*I(p.Add(a, v(u(l0))+152)) = aK + 4
F:
	bn = 0
	bo = Fn8646(m, l0, base.B2i32(l1 != bn))
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	if bo == 0 {
		c = bn
		goto a
	}
	if l1 == 0 {
		goto J
	}
	cD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(cD)
J:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	if u(bp+-4072) <= 4294963207 {
		goto K
	}
	aM = bp
	aN = aL
L:
	br = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4))) = aM + br
	R = aN + aM
	cF = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(R+12)), 0, 1))) = b(cF)
	*I(p.Add(a, base.MemoryEA(m, v(u(R+20)), 0, 4))) = bo
	*I(p.Add(a, base.MemoryEA(m, v(u(R+br)), 0, 4))) = ag
	bs = R + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4))) = 9703828
	bt = R + 13
	cG = i(*H(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 2))))
	cH = cG&61440 | 1344
	*H(p.Add(a, u(bt))) = h(cH)
	c = bs
a:
	m.G0 = d + 96
	return c
E:
	*I(p.Add(a, u(l0))) = x + 1
	bv = Fn8592(m, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4))) = bv
	ak = 0
	if bv == ak {
		c = ak
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, v(u(l0))+4))
	if n == o {
		c = ak
		goto a
	}
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if cM != 69 {
		c = ak
		goto a
	}
	aO = n + 1
	*I(p.Add(a, u(l0))) = aO
	if aO == o {
		goto q
	}
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if cN != 115 {
		goto q
	}
	T = n + 2
	*I(p.Add(a, u(l0))) = T
	if T == o {
		goto d
	}
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if bw != 95 {
		goto M
	}
	bx = n + 3
	if bx == o {
		goto d
	}
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	if 9 < u(by+-48) {
		goto N
	}
	an = n + 4
i:
	*I(p.Add(a, u(l0))) = an
	cP = Fn8636(m, l0, 312852)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+16)) = cP
	cR = Fn8660(m, l0, d+92, d+16)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	c = cR
	goto a
e:
	Fn9185(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8954(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	y = x + 1
	*I(p.Add(a, u(l0))) = y
	aV = 0
	if y == w {
		r = y
		C = aV
		goto r
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if bU == 72 {
		goto O
	}
	bV = i(*B(p.Add(a, u(y))))
	if bV != 114 {
		r = y
		C = aV
		goto r
	}
	aW = x + 2
	*I(p.Add(a, u(l0))) = aW
	r = aW
	C = 4
r:
	if r == w {
		s = r
		D = C
		goto s
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if bW != 86 {
		s = r
		D = C
		goto s
	}
	aX = r + 1
	*I(p.Add(a, u(l0))) = aX
	s = aX
	D = C | 2
s:
	if s == w {
		g = s
		at = D
		goto t
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if bX != 75 {
		g = s
		at = D
		goto t
	}
	aY = 1
	aZ = s + aY
	*I(p.Add(a, u(l0))) = aZ
	g = aZ
	at = D | aY
t:
	if l1 == 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = at
P:
	if g == w {
		goto u
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bY != 79 {
		goto Q
	}
	au = g + 1
	*I(p.Add(a, u(l0))) = au
	if l1 == 0 {
		E = au
		goto f
	}
	W = 2
	X = au
	Y = 8
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+Y)), 0, 1))) = b(W)
	E = X
f:
	a1 = l0 + 160
	l = w
	f = 0
	e = E
g:
	b0 = base.B2i32(e == l)
	if e == l {
		goto R
	}
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if b1 == 69 {
		goto S
	}
R:
	if l1 == 0 {
		goto T
	}
	b2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(b2)
T:
	Z = 0
	if e == l {
		L = Z
		goto h
	}
	a2 = l - e
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch b3 + -68 {
	case 0:
		goto U
	default:
		L = Z
	case 5:
		goto V
	case 15:
		goto W
	case 16:
		goto X
	}
h:
	co = Fn8658(m, l0, l1, f, L)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	ac = co
v:
	if ac != 0 {
		N = ac
		goto w
	}
	c = 0
	goto a
O:
	aw = x + 2
	*I(p.Add(a, u(l0))) = aw
	if l1 == 0 {
		E = aw
		goto f
	}
	W = 1
	X = aw
	Y = 16
	goto k
u:
	if l1 == 0 {
		E = g
		goto f
	}
	W = 0
	X = g
	Y = 8
	goto k
Q:
	bZ = i(*B(p.Add(a, u(g))))
	if bZ != 82 {
		goto u
	}
	a0 = 1
	av = g + a0
	*I(p.Add(a, u(l0))) = av
	if l1 == 0 {
		E = av
		goto f
	}
	W = a0
	X = av
	Y = 8
	goto k
w:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if ad != cr {
		aG = ad
		goto Y
	}
	ae = *I(p.Add(a, v(u(l0))+148))
	O = ad - ae
	bh = O << 1
	if ae != a1 {
		goto Z
	}
	af = Fn9055(m, bh)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if af == 0 {
		goto e
	}
	if ad == a1 {
		goto x
	}
	if O == 0 {
		goto x
	}
	base.MemoryCopy(m, af, ae, O)
x:
	*I(p.Add(a, v(u(l0))+148)) = af
	aF = af
aa:
	*I(p.Add(a, v(u(l0))+156)) = aF + O>>1<<2
	aG = aF + O
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = N
	*I(p.Add(a, v(u(l0))+152)) = aG + 4
	z = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, v(u(l0))+4))
	if z == aH {
		l = z
		f = N
		e = z
		goto g
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if cu != 77 {
		l = aH
		f = N
		e = z
		goto g
	}
	bi = z + 1
	*I(p.Add(a, u(l0))) = bi
	l = aH
	f = N
	e = bi
	goto g
S:
	*I(p.Add(a, u(l0))) = e + 1
	aD = 0
	if f == aD {
		c = aD
		goto a
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if cq == bg {
		c = aD
		goto a
	}
	*I(p.Add(a, v(u(l0))+152)) = bg + -4
	c = f
	goto a
W:
	if u(a2) < 2 {
		goto y
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if cg != 116 {
		goto y
	}
	*I(p.Add(a, u(l0))) = e + 2
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if u(a9+-4072) <= 4294963207 {
		goto ab
	}
	aB = a9
	aC = aA
ac:
	bb = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4))) = aB + bb
	K = aC + aB
	bc = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(K+12)), 0, 1))) = b(bc)
	*I(p.Add(a, base.MemoryEA(m, v(u(K+20)), 0, 4))) = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(K+bb)), 0, 4))) = 441370
	bd = K + bc
	*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4))) = 9696300
	be = K + 13
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 2))))
	cj = ci&61440 | 1344
	*H(p.Add(a, u(be))) = h(cj)
	bf = bd
ad:
	if f == 0 {
		goto ae
	}
	c = 0
	goto a
U:
	if u(a2) < 2 {
		L = Z
		goto h
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if cd|32 != 116 {
		L = Z
		goto h
	}
	if f == 0 {
		goto af
	}
	c = 0
	goto a
V:
	aa = 0
	if f == aa {
		c = aa
		goto a
	}
	a3 = Fn8646(m, l0, base.B2i32(l1 != 0))
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if a3 == 0 {
		c = aa
		goto a
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if b7 == 45 {
		c = aa
		goto a
	}
	if l1 == 0 {
		goto ag
	}
	b8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(b8)
ag:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	if u(a4+-4072) <= 4294963207 {
		goto ah
	}
	ay = a4
	az = ax
ai:
	a6 = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = ay + a6
	G = az + ay
	ca = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(G+12)), 0, 1))) = b(ca)
	*I(p.Add(a, base.MemoryEA(m, v(u(G+20)), 0, 4))) = a3
	*I(p.Add(a, base.MemoryEA(m, v(u(G+a6)), 0, 4))) = f
	a7 = G + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4))) = 9703828
	a8 = G + 13
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 2))))
	cc = cb&61440 | 1344
	*H(p.Add(a, u(a8))) = h(cc)
	N = a7
	goto w
X:
	if f != 0 {
		c = 0
		goto a
	}
	b4 = Fn8644(m, l0)
	a = m.M
	b5 = m.ExcPending
	if b5 == 0 {
		ac = b4
		goto v
	}
b:
	return 0
ah:
	F = Fn9055(m, 4096)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	if F == 0 {
		goto j
	}
	a5 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = a5
	*I(p.Add(a, u(F))) = ax
	*I(p.Add(a, v(u(l0))+v(k[0]))) = F
	ay = a5
	az = F
	goto ai
af:
	ce = Fn8638(m, l0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	ac = ce
	goto v
y:
	ab = Fn8657(m, l0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if ab != 0 {
		goto aj
	}
	c = 0
	goto a
ab:
	J = Fn9055(m, 4096)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if J == 0 {
		goto j
	}
	ba = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = ba
	*I(p.Add(a, u(J))) = aA
	*I(p.Add(a, v(u(l0))+v(k[0]))) = J
	aB = ba
	aC = J
	goto ac
aj:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 1))))
	if cl == 27 {
		L = ab
		goto h
	}
	bf = ab
	goto ad
ae:
	cm = *I(p.Add(a, v(u(l0))+4))
	cn = *I(p.Add(a, u(l0)))
	l = cm
	f = bf
	e = cn
	goto g
Z:
	aE = Fn9061(m, ae, bh)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+148)) = aE
	if aE == 0 {
		goto e
	}
	aF = aE
	goto aa
o:
	cI = i(*B(p.Add(a, v(u(d))+16)))
	if cI != 0 {
		goto ak
	}
	bu = ag
al:
	c = bu
	goto a
H:
	aI = Fn9061(m, ai, bl)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+148)) = aI
	if aI == 0 {
		goto e
	}
	aJ = aI
	goto I
K:
	Q = Fn9055(m, 4096)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	if Q == 0 {
		goto j
	}
	bq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = bq
	*I(p.Add(a, u(Q))) = aL
	*I(p.Add(a, v(u(l0))+v(k[0]))) = Q
	aM = bq
	aN = Q
	goto L
ak:
	bu = 0
	goto al
q:
	U = Fn8596(m, d+16, l0)
	a = m.M
	aP = *I(p.Add(a, u(l0)))
	cT = *I(p.Add(a, v(u(l0))+4))
	if aP == cT {
		goto z
	}
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if cU != 100 {
		goto z
	}
	*I(p.Add(a, u(l0))) = aP + 1
	bD = d + 8
	ao = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	if t == ao {
		V = t
		goto A
	}
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if cV != 110 {
		V = t
		goto A
	}
	bE = t + 1
	*I(p.Add(a, u(l0))) = bE
	V = bE
A:
	if ao != V {
		goto am
	}
	bF = 0
	aR = bF
	aS = bF
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4))) = aS
	*I(p.Add(a, u(bD))) = aR
	bI = 0
	aT = *I(p.Add(a, u(l0)))
	cY = *I(p.Add(a, v(u(l0))+4))
	if aT == cY {
		aU = bI
		goto l
	}
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	if cZ != 95 {
		aU = bI
		goto l
	}
	*I(p.Add(a, u(l0))) = aT + 1
	bJ = Fn8607(m, l0, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto m
	}
	*I(p.Add(a, v(u(d))+8)) = bJ
	if bJ != 0 {
		goto an
	}
	c1 = Fn8616(m, U)
	a = m.M
	c = 0
	goto a
d:
	an = T
	goto i
M:
	if 9 < u(bw+-48) {
		goto d
	}
	am = n + 3
ao:
	if am != o {
		goto ap
	}
	an = o
	goto i
N:
	if by != 95 {
		goto d
	}
	bz = n + 4
	if bz == o {
		goto d
	}
	al = bz
aq:
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if 9 < u(bA+-48) {
		goto ar
	}
	bB = al + 1
	if bB != o {
		al = bB
		goto aq
	}
	goto d
ar:
	if bA == 95 {
		goto as
	}
	bC = T
at:
	an = bC
	goto i
as:
	bC = al + 1
	goto at
ap:
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if u(cO+-48) < 10 {
		am = am + 1
		goto ao
	}
	goto d
l:
	dc = Fn8616(m, U)
	a = m.M
	c = aU
	goto a
au:
	*I(p.Add(a, v(u(d))+8)) = bK
	if bK != 0 {
		goto av
	}
	c8 = Fn8616(m, U)
	a = m.M
	c = 0
	goto a
m:
	c6 = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	c7 = Fn8616(m, U)
	a = m.M
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto b
z:
	bK = Fn8607(m, l0, l1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto m
	}
	goto au
am:
	bG = 0
	cW = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if 9 < u(cW+-48) {
		aR = bG
		aS = bG
		goto B
	}
	ap = V
aw:
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if 9 < u(cX+-48) {
		bH = ap
		goto ax
	}
	aQ = ap + 1
	*I(p.Add(a, u(l0))) = aQ
	if aQ != ao {
		ap = aQ
		goto aw
	}
	bH = ao
ax:
	aR = t
	aS = bH - t
	goto B
an:
	c2 = Fn8660(m, l0, d+92, d+8)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto m
	}
	c4 = Fn8616(m, U)
	a = m.M
	c = c2
	goto a
av:
	q = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if q == A {
		goto c
	}
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if bL != 95 {
		goto ay
	}
	bM = q + 1
	if bM == A {
		goto c
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 1))))
	if 9 < u(bN+-48) {
		goto az
	}
	as = q + 2
n:
	*I(p.Add(a, u(l0))) = as
	da = Fn8660(m, l0, d+92, d+8)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	aU = da
	goto l
c:
	as = q
	goto n
ay:
	if 9 < u(bL+-48) {
		goto c
	}
	ar = q + 1
aA:
	if ar != A {
		goto aB
	}
	as = A
	goto n
az:
	if bN != 95 {
		goto c
	}
	bO = q + 2
	if bO == A {
		goto c
	}
	aq = bO
aC:
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if 9 < u(bP+-48) {
		goto aD
	}
	bQ = aq + 1
	if bQ != A {
		aq = bQ
		goto aC
	}
	goto c
aD:
	if bP == 95 {
		goto aE
	}
	bR = q
aF:
	as = bR
	goto n
aE:
	bR = aq + 1
	goto aF
aB:
	c9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if u(c9+-48) < 10 {
		ar = ar + 1
		goto aA
	}
	goto c
	goto c
}
func Fn8615(m *base.Module, l0 int32) int32 {
	a := m.M
	var a4, cE, c, g, G, a5, a6, a7, a8, am, a9, ba, e, bb, bc, an i
	var K, L, o, bd, be, ao, ap, cF, bf, bg, q, N, bh, cG, cH, cI i
	var O, bi, aq, bj, ar, bk, bl, cJ, r, cK, bm, cL, bn, cM, cN, cO i
	var cP, bo, cQ, as, bp, s, cR, bq, at, au, t, cS, br, bs, cT, cU i
	var cV, cW, bt, cX, cY, cZ, bu, c0, c1, c2, c3, bv, c4, bw, c5, c6 i
	var c7, c8, bx, c9, by, da, db, dc, dd, P, de, df, bz, Q, dg, bA i
	var dh, R, di, T, w, bB, U, dj, av, dk, aw, ax, dl, dm, dn, bC i
	var do, bD, bE, x, dp, bF, ay, az, dq, dr, V, bG, ds, aA, bH, dt i
	var W, du, X, y, bI, Y, dv, aB, dw, aC, aD, dx, dy, dz, bJ, bK i
	var dA, dB, dC, bL, dD, bM, aE, bN, z, dE, bO, aF, aG, bP, l, dF i
	var bQ, dG, bR, bS, dH, dI, bT, dJ, aH, bU, dK, dL, aI, dM, dN, bV i
	var dO, Z, dP, aa, A, bW, ab, dQ, aJ, dR, aK, aL, dS, bX, bY, dT i
	var dU, dV, bZ, b0, b1, dW, dX, dY, aM, dZ, d0, d1, d2, b2, d3, d4 i
	var d5, d6, d7, d8, b3, b4, b5, d9, ea, ac, b6, eb, b7, ec, ad, ed i
	var ae, C, b8, af, ee, aN, ef, aO, aP, eg, eh, ei, ej, ek, el, em i
	var en, eo, b9, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, ca, eA i
	var eB, eC, eD, aQ, eE, cb, eF, eG, eH, cc, eI, eJ, eK, eL, cd, ce i
	var eM, eN, ag, cf, eO, cg, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY i
	var ch, eZ, aR, e0, e1, aS, e2, e3, ci, e4, e5, e6, e7, e8, e9, fa i
	var fb, fc, cj, fd, fe, ff, ah, fg, fh, fi, fj, fk, fl, D, fm, fn i
	var fo, fp, fq, fr, fs, aT, ft, fu, fv, fw, fx, aU, fy, fz, ck, fA i
	var fB, fC, fD, cl, fE, fF, fG, fH, cm, fI, fJ, fK, fL, aV, aW, cn i
	var E, fM, co, aX, aY, n, fN, cp, cq, fO, fP, fQ, cr, fR, cs, fS i
	var fT, fU, fV, ct, fW, cu, fX, cv, fY, fZ, f0, f1, f2, f3, cw, aZ i
	var f4, f5, cx, ai, cy, cz, a0, f6, f7, cA, f8, aj, f9, ak, F, cB i
	var al, ga, a1, gb, a2, a3, gc, gd, ge, gf, cC, gg, gh, gi, d, gj i
	var f i
	var cD, gk, gl, gm, gn, gp, gq, gr j
	_, _ = cF, es
	a4 = 0
	cE = m.G0
	c = cE - 64
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = *I(p.Add(a, u(l0)))
	a5 = g - G
	if u(a5) < 2 {
		d = a4
		goto b
	}
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if a6 == 29543 {
		goto z
	}
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))) = b(a7)
	e = G
	bb = a5
	bc = a7
A:
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	K = 0
	L = 62
B:
	o = i(u(K+L) >> 1)
	bd = o << 3
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(bd)), 9696640, 1))))
	if an <= be {
		goto C
	}
	q = o + 1
	N = L
i:
	if N != q {
		K = q
		L = N
		goto B
	}
	bh = q << 3
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 9696640, 1))))
	if cG != an&255 {
		goto j
	}
	f = bh + i(k[1])
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if cH != cI {
		goto j
	}
	O = e + 2
	*I(p.Add(a, u(l0))) = O
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(c))+32)) = bi
	aq = Fn9478(m, bi)
	a = m.M
	*I(p.Add(a, v(u(c))+36)) = aq
	bj = i(*B(p.Add(a, v(u(f))+2)))
	if 10 < u(bj) {
		goto e
	}
	cD = *J(p.Add(a, v(u(c))+32))
	if v(cD) < 34359738368 {
		goto k
	}
	ar = base.I32_wrap_i64(cD)
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if gk != 8245937404618567791 {
		goto k
	}
	bk = aq + -8
	*I(p.Add(a, v(u(c))+36)) = bk
	bl = ar + 8
	*I(p.Add(a, v(u(c))+32)) = bl
	if bk == 0 {
		goto e
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	if cJ != 32 {
		goto e
	}
	*I(p.Add(a, v(u(c))+36)) = aq + -9
	*I(p.Add(a, v(u(c))+32)) = ar + 9
e:
	r = 0
	switch bj {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		d = r
		goto b
	case 11:
		goto M
	case 12:
		goto N
	}
	cP = i(*B(p.Add(a, v(u(f))+3)))
	gm = *J(p.Add(a, v(u(c))+32))
	bo = Fn8615(m, l0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if bo == 0 {
		d = r
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if u(bp+-4056) <= 4294963207 {
		goto O
	}
	at = as
	au = bp
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = au + 32
	t = at + au
	cS = 66
	*B(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 1))) = b(cS)
	*I(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 4))) = bo
	*J(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 8))) = gm
	br = t + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4))) = 9697260
	bs = t + 13
	cT = i(*H(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 2))))
	cU = cT&61440 | i(u(cP)>>1) | 1344
	*H(p.Add(a, u(bs))) = h(cU)
	d = br
b:
	m.G0 = c + 64
	return d
c:
	Fn9185(m)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a8 = 2
	am = G + a8
	*I(p.Add(a, u(l0))) = am
	a9 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))) = b(a9)
	ba = g - am
	if u(ba) < u(a8) {
		d = a4
		goto b
	}
	e = am
	bb = ba
	bc = a9
	goto A
C:
	if be != an {
		q = K
		N = o
		goto i
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd+i(k[1]))), 1, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cF = base.B2i32(base.I32_extend8_s(ao) < base.I32_extend8_s(ap))
	if base.I32_extend8_s(ao) < base.I32_extend8_s(ap) {
		goto Q
	}
	bf = K
R:
	if base.I32_extend8_s(ao) < base.I32_extend8_s(ap) {
		goto S
	}
	bg = o
T:
	q = bf
	N = bg
	goto i
Q:
	bf = o + 1
	goto R
S:
	bg = L
	goto T
U:
	*B(p.Add(a, v(u(l0))+388)) = b(bZ)
	*I(p.Add(a, v(u(c))+24)) = b1
	if b1 == 0 {
		d = b0
		goto b
	}
	f2 = *I(p.Add(a, v(u(l0))+12))
	f3 = *I(p.Add(a, v(u(l0))+8))
	cw = 0
	aZ = *I(p.Add(a, u(l0)))
	f4 = *I(p.Add(a, v(u(l0))+4))
	if aZ == f4 {
		ai = cw
		goto l
	}
	f5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	if f5 != 95 {
		ai = cw
		goto l
	}
	cx = 1
	*I(p.Add(a, u(l0))) = aZ + cx
	ai = cx
l:
	cy = (f2 - f3) >> 2
	cz = l0 + 20
V:
	a0 = *I(p.Add(a, u(l0)))
	f6 = *I(p.Add(a, v(u(l0))+4))
	if a0 == f6 {
		goto W
	}
	f7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	if f7 == 69 {
		goto X
	}
W:
	cA = Fn8615(m, l0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if cA != 0 {
		goto Y
	}
	d = 0
	goto b
L:
	ct = Fn8615(m, l0)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = ct
	if ct != 0 {
		goto Z
	}
	d = 0
	goto b
M:
	cr = Fn8594(m, l0)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cr
	if cr != 0 {
		goto aa
	}
	d = 0
	goto b
f:
	Fn8954(m)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cm = i(*B(p.Add(a, v(u(f))+3)))
	if cm&1 == 0 {
		goto ab
	}
	fI = Fn8594(m, l0)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	aV = fI
ac:
	if aV == 0 {
		d = r
		goto b
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	if u(cn+-4056) <= 4294963207 {
		goto ad
	}
	aX = aW
	aY = cn
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4))) = aY + 32
	n = aX + aY
	fN = 60
	*B(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 1))) = b(fN)
	*J(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 4))) = aV
	gr = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = gr
	cp = n + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4))) = 9698344
	cq = n + 13
	fO = i(*H(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 2))))
	fP = fO&61440 | i(u(cm)>>1) | 1344
	*H(p.Add(a, u(cq))) = h(fP)
	d = cp
	goto b
j:
	aM = i(*B(p.Add(a, u(e))))
	switch aM + -76 {
	case 0:
		goto af
	default:
	case 8:
		goto ag
	case 26:
		goto ah
	}
	d8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	if d8 != 27753 {
		goto ai
	}
	b3 = 2
	b4 = e + b3
	*I(p.Add(a, u(l0))) = b4
	b5 = l0 + 20
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ea = *I(p.Add(a, v(u(l0))+8))
	ac = b4
	b6 = g
aj:
	if ac == b6 {
		goto ak
	}
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if eb == 69 {
		goto al
	}
ak:
	b7 = Fn8704(m, l0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if b7 != 0 {
		goto am
	}
	d = 0
	goto b
k:
	*I(p.Add(a, v(u(c))+8)) = 1491922
	*I(p.Add(a, v(u(c))+4)) = 3009
	*I(p.Add(a, u(c))) = 340370
	Fn8984(m, 196563, c)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 1))))
	b0 = 0
	*B(p.Add(a, v(u(l0))+388)) = b(b0)
	b1 = Fn8594(m, l0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto an
	}
	goto U
J:
	bT = Fn8615(m, l0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = bT
	aH = 0
	if bT == aH {
		d = aH
		goto b
	}
	bU = l0 + 20
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	dL = *I(p.Add(a, v(u(l0))+8))
ao:
	aI = *I(p.Add(a, u(l0)))
	dM = *I(p.Add(a, v(u(l0))+4))
	if aI == dM {
		goto ap
	}
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))))
	if dN == 69 {
		goto aq
	}
ap:
	bV = Fn8615(m, l0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if bV == 0 {
		d = aH
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if Z != dP {
		aL = Z
		goto ar
	}
	aa = *I(p.Add(a, v(u(l0))+8))
	A = Z - aa
	bW = A << 1
	if aa != bU {
		goto as
	}
	ab = Fn9055(m, bW)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	if Z == bU {
		goto m
	}
	if A == 0 {
		goto m
	}
	base.MemoryCopy(m, ab, aa, A)
m:
	*I(p.Add(a, v(u(l0))+8)) = ab
	aK = ab
at:
	*I(p.Add(a, v(u(l0))+16)) = aK + A>>1<<2
	aL = aK + A
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = bV
	*I(p.Add(a, v(u(l0))+12)) = aL + 4
	goto ao
I:
	bL = Fn8615(m, l0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bL == 0 {
		d = r
		goto b
	}
	bM = i(*B(p.Add(a, v(u(f))+3)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	if u(bN+-4072) <= 4294963207 {
		goto au
	}
	aF = aE
	aG = bN
av:
	bP = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4))) = aG + bP
	l = aF + aG
	dF = 65
	*B(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 1))) = b(dF)
	bQ = 1
	dG = bM & bQ
	*B(p.Add(a, base.MemoryEA(m, v(u(l+21)), 0, 1))) = b(dG)
	*B(p.Add(a, base.MemoryEA(m, v(u(l+20)), 0, 1))) = b(bc)
	*I(p.Add(a, base.MemoryEA(m, v(u(l+bP)), 0, 4))) = bL
	bR = l + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4))) = 9697804
	bS = l + 13
	dH = i(*H(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 2))))
	dI = dH&61440 | i(u(bM)>>(uint(bQ)%32)) | 1344
	*H(p.Add(a, u(bS))) = h(dI)
	d = bR
	goto b
H:
	P = l0 + 20
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	df = *I(p.Add(a, v(u(l0))+8))
	bz = g
	Q = O
aw:
	if Q == bz {
		goto ax
	}
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if dg == 95 {
		goto ay
	}
ax:
	bA = Fn8615(m, l0)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if bA == 0 {
		d = r
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+12))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if R != di {
		ax = R
		goto az
	}
	T = *I(p.Add(a, v(u(l0))+8))
	w = R - T
	bB = w << 1
	if T != P {
		goto aA
	}
	U = Fn9055(m, bB)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	if R == P {
		goto n
	}
	if w == 0 {
		goto n
	}
	base.MemoryCopy(m, U, T, w)
n:
	*I(p.Add(a, v(u(l0))+8)) = U
	aw = U
aB:
	*I(p.Add(a, v(u(l0))+16)) = aw + w>>1<<2
	ax = aw + w
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = bA
	*I(p.Add(a, v(u(l0))+12)) = ax + 4
	dl = *I(p.Add(a, v(u(l0))+4))
	dm = *I(p.Add(a, u(l0)))
	bz = dl
	Q = dm
	goto aw
G:
	bx = Fn8615(m, l0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bx
	if bx != 0 {
		goto aC
	}
	d = 0
	goto b
F:
	bv = Fn8615(m, l0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bv
	if bv != 0 {
		goto aD
	}
	d = 0
	goto b
D:
	if O == g {
		goto o
	}
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if cV != 95 {
		goto o
	}
	*I(p.Add(a, u(l0))) = e + 3
	gn = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = gn
	cW = i(*S(p.Add(a, v(u(f))+3)))
	*I(p.Add(a, v(u(c))+24)) = cW >> 1
	bt = Fn8615(m, l0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = bt
	if bt != 0 {
		goto aE
	}
	d = 0
	goto b
E:
	gl = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = gl
	cK = i(*S(p.Add(a, v(u(f))+3)))
	*I(p.Add(a, v(u(c))+24)) = cK >> 1
	bm = Fn8615(m, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = bm
	if bm != 0 {
		goto aF
	}
	d = 0
	goto b
a:
	return 0
aF:
	bn = Fn8615(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = bn
	if bn == 0 {
		d = 0
		goto b
	}
	cN = Fn8695(m, l0, c+60, c+48, c+44, c+24)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	d = cN
	goto b
O:
	s = Fn9055(m, 4096)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	bq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = bq
	*I(p.Add(a, u(s))) = as
	*I(p.Add(a, v(u(l0))+v(k[0]))) = s
	at = s
	au = bq
	goto P
o:
	bu = Fn8615(m, l0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bu
	if bu != 0 {
		goto aG
	}
	d = 0
	goto b
aE:
	cY = Fn8696(m, l0, c+48, c+60, c+24)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	d = cY
	goto b
aG:
	c1 = i(*S(p.Add(a, v(u(f))+3)))
	*I(p.Add(a, v(u(c))+24)) = c1 >> 1
	c2 = Fn8697(m, l0, c+48, c+32, c+24)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	d = c2
	goto b
aD:
	bw = Fn8615(m, l0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = bw
	if bw == 0 {
		d = 0
		goto b
	}
	c6 = i(*S(p.Add(a, v(u(f))+3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = c6 >> 1
	c7 = Fn8698(m, l0, c+48, c+24, c+60)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d = c7
	goto b
aC:
	by = Fn8615(m, l0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = by
	if by == 0 {
		d = 0
		goto b
	}
	db = i(*S(p.Add(a, v(u(f))+3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = db >> 1
	dc = Fn8699(m, l0, c+48, c+32, c+24, c+60)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	d = dc
	goto b
ay:
	*I(p.Add(a, u(l0))) = Q + 1
	Fn8613(m, c+48, l0, (de-df)>>2)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bC = Fn8594(m, l0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = bC
	if bC != 0 {
		goto aH
	}
	d = 0
	goto b
aA:
	av = Fn9061(m, T, bB)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = av
	if av == 0 {
		goto c
	}
	aw = av
	goto aB
aH:
	bD = 0
	bE = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, u(l0)))
	if u(bE-x) < 2 {
		ay = x
		az = bD
		goto p
	}
	dp = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	if dp != 26992 {
		ay = x
		az = bD
		goto p
	}
	bF = x + 2
	*I(p.Add(a, u(l0))) = bF
	ay = bF
	az = 1
p:
	dq = *I(p.Add(a, v(u(l0))+12))
	dr = *I(p.Add(a, v(u(l0))+8))
	V = ay
	bG = bE
aI:
	if V == bG {
		goto aJ
	}
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if ds == 69 {
		goto aK
	}
aJ:
	aA = 0
	if az == aA {
		d = aA
		goto b
	}
	bH = Fn8615(m, l0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if bH == 0 {
		d = aA
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+12))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if W != du {
		aD = W
		goto aL
	}
	X = *I(p.Add(a, v(u(l0))+8))
	y = W - X
	bI = y << 1
	if X != P {
		goto aM
	}
	Y = Fn9055(m, bI)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	if W == P {
		goto q
	}
	if y == 0 {
		goto q
	}
	base.MemoryCopy(m, Y, X, y)
q:
	*I(p.Add(a, v(u(l0))+8)) = Y
	aC = Y
aN:
	*I(p.Add(a, v(u(l0))+16)) = aC + y>>1<<2
	aD = aC + y
aL:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = bH
	*I(p.Add(a, v(u(l0))+12)) = aD + 4
	dx = *I(p.Add(a, v(u(l0))+4))
	dy = *I(p.Add(a, u(l0)))
	V = dy
	bG = dx
	goto aI
aK:
	*I(p.Add(a, u(l0))) = V + 1
	Fn8613(m, c+24, l0, (dq-dr)>>2)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bJ = i(*S(p.Add(a, v(u(f))+3)))
	bK = 1
	dA = bJ & bK
	*B(p.Add(a, v(u(c))+23)) = b(dA)
	*I(p.Add(a, v(u(c))+44)) = bJ >> (uint(bK) % 32)
	dB = Fn8700(m, l0, c+48, c+60, c+24, c+43, c+23, c+44)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	d = dB
	goto b
aM:
	aB = Fn9061(m, X, bI)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aB
	if aB == 0 {
		goto c
	}
	aC = aB
	goto aN
au:
	z = Fn9055(m, 4096)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	bO = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = bO
	*I(p.Add(a, u(z))) = aE
	*I(p.Add(a, v(u(l0))+v(k[0]))) = z
	aF = z
	aG = bO
	goto av
aq:
	*I(p.Add(a, u(l0))) = aI + 1
	Fn8613(m, c+48, l0, (dK-dL)>>2)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bX = i(*S(p.Add(a, v(u(f))+3)))
	bY = 1
	dT = bX & bY
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(dT)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = bX >> (uint(bY) % 32)
	dU = Fn8701(m, l0, c+24, c+48, c+44, c+60)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	d = dU
	goto b
as:
	aJ = Fn9061(m, aa, bW)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aJ
	if aJ == 0 {
		goto c
	}
	aK = aJ
	goto at
an:
	dX = i(m.ExcTag)
	gp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 1))) = b(bZ)
	{
		m.ExcTag = u(dX)
		m.ExcVals[0] = v(gp)
		m.ExcPending = 1
	}
	goto a
ah:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if b2 == 112 {
		goto aO
	}
	if bb == 2 {
		goto g
	}
	if b2 != 76 {
		goto g
	}
	d3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if 9 < u(d3+-48) {
		goto g
	}
aO:
	d4 = Fn8702(m, l0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d = d4
	goto b
ag:
	d1 = Fn8644(m, l0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d = d1
	goto b
af:
	dZ = Fn8661(m, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d = dZ
	goto b
g:
	d6 = Fn8703(m, l0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d = d6
	goto b
ai:
	el = i(*H(p.Add(a, u(e))))
	if el != 25453 {
		goto aP
	}
	*I(p.Add(a, u(l0))) = e + 2
	em = Fn8706(m, l0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	d = em
	goto b
al:
	*I(p.Add(a, u(l0))) = ac + 1
	Fn8613(m, c+48, l0, (d9-ea)>>(uint(b3)%32))
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = Fn8705(m, l0, c+48)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	d = ej
	goto b
am:
	ad = *I(p.Add(a, v(u(l0))+12))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if ad != ed {
		aP = ad
		goto aQ
	}
	ae = *I(p.Add(a, v(u(l0))+8))
	C = ad - ae
	b8 = C << 1
	if ae != b5 {
		goto aR
	}
	af = Fn9055(m, b8)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if af == 0 {
		goto c
	}
	if ad == b5 {
		goto r
	}
	if C == 0 {
		goto r
	}
	base.MemoryCopy(m, af, ae, C)
r:
	*I(p.Add(a, v(u(l0))+8)) = af
	aO = af
aS:
	*I(p.Add(a, v(u(l0))+16)) = aO + C>>1<<2
	aP = aO + C
aQ:
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = b7
	*I(p.Add(a, v(u(l0))+12)) = aP + 4
	eg = *I(p.Add(a, v(u(l0))+4))
	eh = *I(p.Add(a, u(l0)))
	ac = eh
	b6 = eg
	goto aj
aR:
	aN = Fn9061(m, ae, b8)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aN
	if aN == 0 {
		goto c
	}
	aO = aN
	goto aS
aP:
	eo = i(*H(p.Add(a, u(e))))
	if eo != 30830 {
		goto aT
	}
	*I(p.Add(a, u(l0))) = e + 2
	b9 = Fn8615(m, l0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = b9
	if b9 != 0 {
		goto aU
	}
	d = 0
	goto b
aT:
	es = base.B2i32(g == e)
	if g == e {
		goto h
	}
	if aM != 114 {
		goto h
	}
	et = i(*B(p.Add(a, v(u(e))+1)))
	if et|32 != 113 {
		goto h
	}
	eu = Fn8708(m, l0)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	d = eu
	goto b
aU:
	*I(p.Add(a, v(u(c))+32)) = 2
	eq = Fn8707(m, l0, c+48, c+32)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	d = eq
	goto b
h:
	ew = i(*H(p.Add(a, u(e))))
	if ew != 28531 {
		goto aV
	}
	*I(p.Add(a, u(l0))) = e + 2
	ex = Fn8709(m, l0)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	d = ex
	goto b
aV:
	ez = i(*H(p.Add(a, u(e))))
	if ez != 28787 {
		goto aW
	}
	*I(p.Add(a, u(l0))) = e + 2
	ca = Fn8615(m, l0)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = ca
	if ca != 0 {
		goto aX
	}
	d = 0
	goto b
aW:
	eD = i(*H(p.Add(a, u(e))))
	if eD != 23155 {
		goto aY
	}
	aQ = e + 2
	*I(p.Add(a, u(l0))) = aQ
	if g == aQ {
		goto s
	}
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	if eE != 84 {
		goto s
	}
	cb = Fn8644(m, l0)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cb
	if cb != 0 {
		goto aZ
	}
	d = 0
	goto b
aX:
	eB = Fn8640(m, l0, c+48)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	d = eB
	goto b
aY:
	eL = i(*H(p.Add(a, u(e))))
	if eL != 20595 {
		goto a0
	}
	cd = 2
	ce = e + cd
	*I(p.Add(a, u(l0))) = ce
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	eN = *I(p.Add(a, v(u(l0))+8))
	ag = ce
	cf = g
a1:
	if ag == cf {
		goto a2
	}
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if eO == 69 {
		goto a3
	}
a2:
	cg = Fn8597(m, l0)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cg
	if cg == 0 {
		goto a4
	}
	Fn8645(m, l0+8, c+48)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *I(p.Add(a, v(u(l0))+4))
	eS = *I(p.Add(a, u(l0)))
	ag = eS
	cf = eR
	goto a1
s:
	cc = Fn8702(m, l0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cc
	if cc != 0 {
		goto a5
	}
	d = 0
	goto b
aZ:
	eG = Fn8710(m, l0, c+48)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	d = eG
	goto b
a5:
	eJ = Fn8711(m, l0, c+48)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	d = eJ
	goto b
a0:
	eY = i(*H(p.Add(a, u(e))))
	if eY != 27764 {
		goto a6
	}
	*I(p.Add(a, u(l0))) = e + 2
	ch = Fn8594(m, l0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = ch
	aR = 0
	if ch == aR {
		d = aR
		goto b
	}
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e1 = *I(p.Add(a, v(u(l0))+8))
a7:
	aS = *I(p.Add(a, u(l0)))
	e2 = *I(p.Add(a, v(u(l0))+4))
	if aS == e2 {
		goto a8
	}
	e3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))))
	if e3 == 69 {
		goto a9
	}
a8:
	ci = Fn8704(m, l0)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = ci
	if ci == 0 {
		d = aR
		goto b
	}
	Fn8645(m, l0+8, c+48)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto a7
a4:
	d = 0
	goto b
a3:
	*I(p.Add(a, u(l0))) = ag + 1
	Fn8613(m, c+48, l0, (eM-eN)>>(uint(cd)%32))
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	eU = Fn8712(m, l0, c+48)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = eU
	eW = Fn8711(m, l0, c+32)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	d = eW
	goto b
a6:
	e9 = i(*H(p.Add(a, u(e))))
	if e9 != 29300 {
		goto ba
	}
	*I(p.Add(a, u(l0))) = e + 2
	fa = Fn8714(m, l0, 40297)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	d = fa
	goto b
a9:
	*I(p.Add(a, u(l0))) = aS + 1
	Fn8613(m, c+48, l0, (e0-e1)>>2)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = Fn8713(m, l0, c+32, c+48)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	d = e7
	goto b
ba:
	fc = i(*H(p.Add(a, u(e))))
	if fc != 30580 {
		goto bb
	}
	*I(p.Add(a, u(l0))) = e + 2
	cj = Fn8615(m, l0)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = cj
	if cj != 0 {
		goto bc
	}
	d = 0
	goto b
bb:
	if g == e {
		goto t
	}
	if aM != 117 {
		goto t
	}
	*I(p.Add(a, u(l0))) = e + 1
	ah = Fn8663(m, l0)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = ah
	if ah != 0 {
		goto bd
	}
	d = 0
	goto b
bc:
	fe = Fn8715(m, l0, c+48)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	d = fe
	goto b
u:
	Fn8613(m, c+48, l0, cl>>2)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(fF)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 1
	fG = Fn8701(m, l0, c+32, c+48, c+44, c+60)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	d = fG
	goto b
t:
	fC = Fn8716(m, l0, base.B2i32(base.B2i32(a6 != 29543) == 0))
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	d = fC
	goto b
bd:
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(fh)), 28, 4)))
	m.T0[fi].(func(*base.Module, i, i))(m, c+12, ah)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = *I(p.Add(a, v(u(c))+16))
	if fk != 8 {
		goto d
	}
	fl = *I(p.Add(a, v(u(c))+12))
	gq = *J(p.Add(a, base.MemoryEA(m, v(u(fl)), 0, 8)))
	if gq != 7381228718388502367 {
		goto d
	}
	D = *I(p.Add(a, u(l0)))
	fm = *I(p.Add(a, v(u(l0))+4))
	if D == fm {
		goto d
	}
	fn = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if fn != 116 {
		goto be
	}
	*I(p.Add(a, u(l0))) = D + 1
	fo = Fn8594(m, l0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aT = fo
bf:
	*I(p.Add(a, v(u(c))+24)) = aT
	if aT == 0 {
		goto v
	}
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn8645(m, l0+8, c+24)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cl = fu - ft
	goto u
v:
	d = 0
	goto b
d:
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	fx = *I(p.Add(a, v(u(l0))+8))
bg:
	aU = *I(p.Add(a, u(l0)))
	fy = *I(p.Add(a, v(u(l0))+4))
	if aU == fy {
		goto w
	}
	fz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if fz != 69 {
		goto w
	}
	*I(p.Add(a, u(l0))) = aU + 1
	cl = fw - fx
	goto u
be:
	fq = i(*B(p.Add(a, u(D))))
	if fq != 122 {
		goto d
	}
	*I(p.Add(a, u(l0))) = D + 1
	fr = Fn8615(m, l0)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	aT = fr
	goto bf
w:
	ck = Fn8597(m, l0)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = ck
	if ck == 0 {
		goto v
	}
	Fn8645(m, l0+8, c+48)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto bg
ab:
	fK = Fn8615(m, l0)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	aV = fK
	goto ac
ad:
	E = Fn9055(m, 4096)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	co = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = co
	*I(p.Add(a, u(E))) = aW
	*I(p.Add(a, v(u(l0))+v(k[0]))) = E
	aX = E
	aY = co
	goto ae
aa:
	cs = Fn8615(m, l0)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = cs
	if cs == 0 {
		d = 0
		goto b
	}
	fT = i(*S(p.Add(a, v(u(f))+3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = fT >> 1
	fU = Fn8717(m, l0, c+32, c+48, c+24, c+60)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	d = fU
	goto b
Z:
	cu = Fn8615(m, l0)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = cu
	if cu == 0 {
		d = 0
		goto b
	}
	cv = Fn8615(m, l0)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = cv
	if cv == 0 {
		d = 0
		goto b
	}
	fZ = i(*S(p.Add(a, v(u(f))+3)))
	*I(p.Add(a, v(u(c))+44)) = fZ >> 1
	f0 = Fn8718(m, l0, c+48, c+24, c+60, c+44)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	d = f0
	goto b
x:
	gg = i(*S(p.Add(a, v(u(f))+3)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = gg >> 1
	gh = Fn8719(m, l0, c+24, c+48, c+60)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	d = gh
	goto b
X:
	*I(p.Add(a, u(l0))) = a0 + 1
	Fn8613(m, c+48, l0, cy)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	cC = 1
	if ai|base.B2i32(gf == cC) == cC {
		goto x
	}
	d = 0
	goto b
bh:
	Fn8613(m, c+48, l0, cy)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if gd == 1 {
		goto x
	}
	d = 0
	goto b
Y:
	aj = *I(p.Add(a, v(u(l0))+12))
	f9 = *I(p.Add(a, v(u(l0))+16))
	if aj != f9 {
		a3 = aj
		goto bi
	}
	ak = *I(p.Add(a, v(u(l0))+8))
	F = aj - ak
	cB = F << 1
	if ak != cz {
		goto bj
	}
	al = Fn9055(m, cB)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if al == 0 {
		goto c
	}
	if aj == cz {
		goto y
	}
	if F == 0 {
		goto y
	}
	base.MemoryCopy(m, al, ak, F)
y:
	*I(p.Add(a, v(u(l0))+8)) = al
	a2 = al
bk:
	*I(p.Add(a, v(u(l0))+16)) = a2 + F>>1<<2
	a3 = a2 + F
bi:
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4))) = cA
	*I(p.Add(a, v(u(l0))+12)) = a3 + 4
	if ai != 0 {
		goto V
	}
	goto bh
bj:
	a1 = Fn9061(m, ak, cB)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = a1
	if a1 == 0 {
		goto c
	}
	a2 = a1
	goto bk
}
func Fn8638(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, r, A, j, C, D, s, E, l, F, G, n, t, f, K i
	var w, o, q, e, L, x, y, z, N, O, c, P i
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g == r {
		c = d
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if A != 68 {
		c = d
		goto a
	}
	j = g + 1
	*I(p.Add(a, u(l0))) = j
	if j == r {
		c = d
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if C == 116 {
		goto c
	}
	D = i(*B(p.Add(a, u(j))))
	if D != 84 {
		c = d
		goto a
	}
c:
	*I(p.Add(a, u(l0))) = g + 2
	s = Fn8615(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if s == 0 {
		c = d
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, v(u(l0))+4))
	if l == F {
		c = d
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if G != 69 {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = l + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if u(t+-4056) <= 4294963207 {
		goto d
	}
	o = t
	q = n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = o + 32
	e = q + o
	L = 60
	*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 1))) = b(L)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = s
	x = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = 388543
	y = e + x
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 9698344
	z = e + 13
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	O = N&61440 | 1344
	*H(p.Add(a, u(z))) = h(O)
	c = y
a:
	return c
f:
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
d:
	f = Fn9055(m, 4096)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if f == 0 {
		goto f
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = w
	*I(p.Add(a, u(f))) = n
	*I(p.Add(a, v(u(l0))+v(k[0]))) = f
	o = w
	q = f
	goto e
}
func Fn8639(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, ao, e, s, g, ap, f, w, x, y, aq, P, z, Q, A, R i
	var j, ar, T, C, D, U, l, V, as, at, W, X, Y, t, Z, au i
	var E, av, aw, ax, aa, ay, az, aA, ab, aB, F, aC, aD, ac, aE, G i
	var ad, n, aF, ae, J, K, af, o, aG, ag, ah, aH, aI, ai, aJ, L i
	var aj, q, aK, ak, N, O, al, r, aL, am, an, aM, aN, c, aO i
	d = 0
	ao = m.G0
	e = ao - 16
	m.G0 = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	if u(s-g) < 2 {
		c = d
		goto a
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if ap != 30276 {
		c = d
		goto a
	}
	f = g + 2
	*I(p.Add(a, u(l0))) = f
	if s == f {
		goto c
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if w < 49 {
		goto c
	}
	if 57 < u(w) {
		goto f
	}
	x = f
	y = g + 2
g:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if u(aq+-48) <= 9 {
		goto h
	}
	Q = y
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if u(R+-4072) <= 4294963207 {
		goto j
	}
	C = A
	D = R
k:
	U = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = D + U
	l = C + D
	*I(p.Add(a, base.MemoryEA(m, v(u(l+20)), 0, 4))) = Q - f
	*I(p.Add(a, base.MemoryEA(m, v(u(l+U)), 0, 4))) = f
	V = l + 13
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	at = as&61440 | 1344
	*H(p.Add(a, u(V))) = h(at)
	W = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 1))) = b(W)
	X = l + W
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 9696300
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = X
	Y = 0
	t = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, v(u(l0))+4))
	if t == Z {
		c = Y
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if au != 95 {
		c = Y
		goto a
	}
	E = t + 1
	*I(p.Add(a, u(l0))) = E
	if E == Z {
		goto e
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if av != 112 {
		goto e
	}
	*I(p.Add(a, u(l0))) = t + 2
	aw = Fn8892(m, l0, e+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	c = aw
a:
	m.G0 = e + 16
	return c
d:
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*I(p.Add(a, u(l0))) = g + 3
	ai = Fn8594(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if ai == 0 {
		c = d
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if u(aj+-4072) <= 4294963207 {
		goto m
	}
	N = L
	O = aj
n:
	al = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = O + al
	r = N + O
	aL = 29
	*B(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 1))) = b(aL)
	*I(p.Add(a, base.MemoryEA(m, v(u(r+20)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r+al)), 0, 4))) = ai
	am = r + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 9705888
	an = r + 13
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))))
	aN = aM&61440 | 1344
	*H(p.Add(a, u(an))) = h(aN)
	c = am
	goto a
c:
	ab = Fn8615(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if ab == 0 {
		c = d
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, v(u(l0))+4))
	if F == aC {
		c = d
		goto a
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aD != 95 {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = F + 1
	ac = Fn8594(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if ac == 0 {
		c = d
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if u(ad+-4072) <= 4294963207 {
		goto o
	}
	J = G
	K = ad
p:
	af = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = K + af
	o = J + K
	aG = 29
	*B(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 1))) = b(aG)
	*I(p.Add(a, base.MemoryEA(m, v(u(o+20)), 0, 4))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(o+af)), 0, 4))) = ac
	ag = o + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = 9705888
	ah = o + 13
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 2))))
	aI = aH&61440 | 1344
	*H(p.Add(a, u(ah))) = h(aI)
	c = ag
	goto a
f:
	if w == 95 {
		goto l
	}
	goto c
q:
	Q = s
	goto i
h:
	P = 1
	z = x + P
	*I(p.Add(a, u(l0))) = z
	if z != s {
		x = z
		y = y + P
		goto g
	}
	goto q
j:
	j = Fn9055(m, 4096)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if j == 0 {
		goto d
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = T
	*I(p.Add(a, u(j))) = A
	*I(p.Add(a, v(u(l0))+v(k[0]))) = j
	C = j
	D = T
	goto k
b:
	return 0
e:
	aa = Fn8594(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*I(p.Add(a, v(u(e))+8)) = aa
	if aa == 0 {
		c = 0
		goto a
	}
	az = Fn8893(m, l0, e+8, e+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	c = az
	goto a
o:
	n = Fn9055(m, 4096)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if n == 0 {
		goto d
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = ae
	*I(p.Add(a, u(n))) = G
	*I(p.Add(a, v(u(l0))+v(k[0]))) = n
	J = n
	K = ae
	goto p
m:
	q = Fn9055(m, 4096)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if q == 0 {
		goto d
	}
	ak = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ak
	*I(p.Add(a, u(q))) = L
	*I(p.Add(a, v(u(l0))+v(k[0]))) = q
	N = q
	O = ak
	goto n
}
func Fn8641(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, a9, n, q, r, ba, av, s, g, bb, aw, t, l, bc, ax, ay i
	var U, c, az, bd, V, aA, w, be, aB, W, X, aC, x, Y, aD, aE i
	var bf, bg, bh, Z, aF, bi, aa, bj, bk, ab, aG, y, bl, aH, ac, ad i
	var aI, G, bm, aJ, aK, bn, bo, bp, aL, aM, aN, bq, br, K, aO, bs i
	var aP, bt, L, bu, N, z, aQ, O, bv, ae, bw, af, ag, bx, by, bz i
	var ah, aR, A, bA, aS, ai, aj, aT, P, bB, aU, aV, bC, bD, C, ak i
	var D, bE, aW, o, Q, bF, al, bG, aX, bH, aY, bI, bJ, e, aZ, bK i
	var bL, bM, bN, a0, a1, bO, R, bP, S, E, a2, T, bQ, am, bR, an i
	var ao, bS, ap, aq, bT, ar, a3, F, bU, a4, as, at, a5, f, a6, a7 i
	var a8, bV, bW, d, bX i
	var bY, bZ j
	au = 0
	a9 = m.G0
	n = a9 - 16
	m.G0 = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q == r {
		s = au
		g = q
		goto f
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ba != 114 {
		s = au
		g = q
		goto f
	}
	av = q + 1
	*I(p.Add(a, u(l0))) = av
	s = 4
	g = av
f:
	if g == r {
		t = s
		l = g
		goto g
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bb != 86 {
		t = s
		l = g
		goto g
	}
	aw = g + 1
	*I(p.Add(a, u(l0))) = aw
	t = s | 2
	l = aw
g:
	if l == r {
		U = t
		c = l
		goto h
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if bc != 75 {
		U = t
		c = l
		goto h
	}
	ax = 1
	ay = l + ax
	*I(p.Add(a, u(l0))) = ay
	U = t | ax
	c = ay
h:
	az = 0
	if u(r-c) < 2 {
		C = az
		goto c
	}
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if bd != 28484 {
		goto q
	}
	*I(p.Add(a, u(l0))) = c + 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if u(aA+-4072) <= 4294963207 {
		goto r
	}
	W = V
	X = aA
s:
	aC = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = X + aC
	x = W + X
	Y = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 1))) = b(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(x+20)), 0, 4))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(x+aC)), 0, 4))) = 70874
	aD = x + Y
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = 9696300
	aE = x + 13
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))))
	bg = bf&61440 | 1344
	*H(p.Add(a, u(aE))) = h(bg)
	C = aD
c:
	ak = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, u(l0)))
	if u(ak-D) < 2 {
		o = D
		goto i
	}
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	if bE != 30788 {
		o = D
		goto i
	}
	aW = D + 2
	*I(p.Add(a, u(l0))) = aW
	o = aW
i:
	Q = 0
	if o == ak {
		d = Q
		goto b
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if bF != 70 {
		d = Q
		goto b
	}
	al = o + 1
	*I(p.Add(a, u(l0))) = al
	if al == ak {
		goto j
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if bG != 89 {
		goto j
	}
	*I(p.Add(a, u(l0))) = o + 2
j:
	aX = Fn8594(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aX == 0 {
		d = Q
		goto b
	}
	aY = l0 + 20
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bJ = *I(p.Add(a, v(u(l0))+8))
k:
	e = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, v(u(l0))+4))
	if e == aZ {
		goto l
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bK != 69 {
		goto t
	}
	ap = 1
	aq = 0
m:
	*I(p.Add(a, u(l0))) = e + ap
	Fn8613(m, n+8, l0, (bI-bJ)>>2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if u(a3+-4056) <= 4294963207 {
		goto u
	}
	as = ar
	at = a3
v:
	a5 = 32
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = at + a5
	f = as + at
	a6 = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 1))) = b(a6)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 4))) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(f+a5)), 0, 1))) = b(aq)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = U
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 8))) = bZ
	*I(p.Add(a, base.MemoryEA(m, v(u(f+a6)), 0, 4))) = aX
	a7 = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4))) = 9704880
	a8 = f + 13
	bV = i(*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 2))))
	bW = bV&61440 | 256
	*H(p.Add(a, u(a8))) = h(bW)
	d = a7
b:
	m.G0 = n + 16
	return d
d:
	Fn8954(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9185(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bh = i(*H(p.Add(a, u(c))))
	if bh != 20292 {
		goto w
	}
	*I(p.Add(a, u(l0))) = c + 2
	Z = 0
	aF = Fn8615(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if aF == 0 {
		d = Z
		goto b
	}
	aa = *I(p.Add(a, u(l0)))
	bj = *I(p.Add(a, v(u(l0))+4))
	if aa == bj {
		d = Z
		goto b
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if bk != 69 {
		d = Z
		goto b
	}
	*I(p.Add(a, u(l0))) = aa + 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if u(aG+-4072) <= 4294963207 {
		goto x
	}
	ac = ab
	ad = aG
y:
	aI = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = ad + aI
	G = ac + ad
	bm = 17
	*B(p.Add(a, base.MemoryEA(m, v(u(G+12)), 0, 1))) = b(bm)
	*I(p.Add(a, base.MemoryEA(m, v(u(G+aI)), 0, 4))) = aF
	aJ = G + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = 9704648
	aK = G + 13
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 2))))
	bo = bn&61440 | 1344
	*H(p.Add(a, u(aK))) = h(bo)
	C = aJ
	goto c
r:
	w = Fn9055(m, 4096)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	aB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = aB
	*I(p.Add(a, u(w))) = V
	*I(p.Add(a, v(u(l0))+v(k[0]))) = w
	W = w
	X = aB
	goto s
a:
	return 0
w:
	bp = i(*H(p.Add(a, u(c))))
	if bp != 30532 {
		C = az
		goto c
	}
	aL = 2
	aM = c + aL
	*I(p.Add(a, u(l0))) = aM
	aN = l0 + 20
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	br = *I(p.Add(a, v(u(l0))+8))
	K = aM
	aO = r
z:
	if K == aO {
		goto A
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bs == 69 {
		goto B
	}
A:
	aP = Fn8594(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aP != 0 {
		goto C
	}
	d = 0
	goto b
x:
	y = Fn9055(m, 4096)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	aH = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = aH
	*I(p.Add(a, u(y))) = ab
	*I(p.Add(a, v(u(l0))+v(k[0]))) = y
	ac = y
	ad = aH
	goto y
B:
	*I(p.Add(a, u(l0))) = K + 1
	Fn8613(m, n+8, l0, (bq-br)>>(uint(aL)%32))
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if u(aR+-4072) <= 4294963207 {
		goto D
	}
	ai = ah
	aj = aR
E:
	aT = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = aj + aT
	P = ai + aj
	bB = 18
	*B(p.Add(a, base.MemoryEA(m, v(u(P+12)), 0, 1))) = b(bB)
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+aT)), 0, 8))) = bY
	aU = P + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = 9704760
	aV = P + 13
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 2))))
	bD = bC&61440 | 1344
	*H(p.Add(a, u(aV))) = h(bD)
	C = aU
	goto c
C:
	L = *I(p.Add(a, v(u(l0))+12))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if L != bu {
		ag = L
		goto F
	}
	N = *I(p.Add(a, v(u(l0))+8))
	z = L - N
	aQ = z << 1
	if N != aN {
		goto G
	}
	O = Fn9055(m, aQ)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	if L == aN {
		goto n
	}
	if z == 0 {
		goto n
	}
	base.MemoryCopy(m, O, N, z)
n:
	*I(p.Add(a, v(u(l0))+8)) = O
	af = O
H:
	*I(p.Add(a, v(u(l0))+16)) = af + z>>1<<2
	ag = af + z
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = aP
	*I(p.Add(a, v(u(l0))+12)) = ag + 4
	bx = *I(p.Add(a, v(u(l0))+4))
	by = *I(p.Add(a, u(l0)))
	K = by
	aO = bx
	goto z
G:
	ae = Fn9061(m, N, aQ)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = ae
	if ae == 0 {
		goto e
	}
	af = ae
	goto H
D:
	A = Fn9055(m, 4096)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	aS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aS
	*I(p.Add(a, u(A))) = ah
	*I(p.Add(a, v(u(l0))+v(k[0]))) = A
	ai = A
	aj = aS
	goto E
l:
	if u(aZ-e) < 2 {
		goto o
	}
	bM = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	if bM != 17746 {
		goto I
	}
	ap = 2
	aq = 1
	goto m
t:
	bL = i(*B(p.Add(a, u(e))))
	if bL != 118 {
		goto l
	}
	*I(p.Add(a, u(l0))) = e + 1
	goto k
o:
	a1 = Fn8594(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if a1 == 0 {
		d = Q
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+12))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if R != bP {
		ao = R
		goto J
	}
	S = *I(p.Add(a, v(u(l0))+8))
	E = R - S
	a2 = E << 1
	if S != aY {
		goto K
	}
	T = Fn9055(m, a2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if T == 0 {
		goto e
	}
	if R == aY {
		goto p
	}
	if E == 0 {
		goto p
	}
	base.MemoryCopy(m, T, S, E)
p:
	*I(p.Add(a, v(u(l0))+8)) = T
	an = T
L:
	*I(p.Add(a, v(u(l0))+16)) = an + E>>1<<2
	ao = an + E
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = a1
	*I(p.Add(a, v(u(l0))+12)) = ao + 4
	goto k
I:
	bN = i(*H(p.Add(a, u(e))))
	if bN != 17743 {
		goto o
	}
	a0 = 2
	ap = a0
	aq = a0
	goto m
K:
	am = Fn9061(m, S, a2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = am
	if am == 0 {
		goto e
	}
	an = am
	goto L
u:
	F = Fn9055(m, 4096)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	a4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = a4
	*I(p.Add(a, u(F))) = ar
	*I(p.Add(a, v(u(l0))+v(k[0]))) = F
	as = F
	at = a4
	goto v
}
func Fn8646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, a3, l, S, z, a4, A, n, a5, T, a6, U, a7, a8, a9, av i
	var aw, V, ax, ay, W, ba, az, aA, aB, C, bb, bc, o, X, bd, c i
	var be, D, bf, E, q, aC, F, bg, Y, bh, Z, aa, bi, bj, ab, aD i
	var r, bk, aE, ac, ad, aF, G, bl, g, aG, bm, aH, aI, ae, af, bn i
	var ag, aJ, bo, bp, aK, aL, ah, ai, aM, bq, br, aN, aO, aP, aj, aQ i
	var bs, bt, aR, K, bu, L, s, aS, N, bv, ak, bw, al, am, bx, O i
	var P, by, Q, t, aT, R, bz, an, bA, ao, ap, w, aq, bB, aU, aV i
	var aW, bC, bD, bE, ar, bF, bG, aX, aY, bH, as, aZ, x, bI, a0, at i
	var au, y, bJ, a1, a2, bK, bL, d, bM i
	var f, bN, bO j
	_ = bn
	e = 0
	a3 = m.G0
	l = a3 - 16
	m.G0 = l
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if S == z {
		d = e
		goto c
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if a4 != 73 {
		d = e
		goto c
	}
	A = S + 1
	*I(p.Add(a, u(l0))) = A
	if l1 == 0 {
		az = A
		aA = z
		goto l
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4))) = n
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if n != a5 {
		ax = A
		ay = z
		W = n
		goto m
	}
	if n != l0+344 {
		goto n
	}
	T = Fn9055(m, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+332)) = T
	av = A
	aw = z
	V = T
o:
	*I(p.Add(a, v(u(l0))+340)) = V
	ax = av
	ay = aw
	W = V
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = l0 + 288
	*I(p.Add(a, v(u(l0))+336)) = W + 4
	ba = *I(p.Add(a, v(u(l0))+288))
	*I(p.Add(a, v(u(l0))+292)) = ba
	az = ax
	aA = ay
l:
	aB = l0 + 300
	C = l0 + 20
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bc = *I(p.Add(a, v(u(l0))+8))
	o = az
	X = aA
e:
	if o == X {
		goto f
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if bd != 69 {
		goto f
	}
	aX = o
	aY = 0
p:
	*I(p.Add(a, u(l0))) = aX + 1
	Fn8613(m, l+8, l0, (bb-bc)>>2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if u(aZ+-4056) <= 4294963207 {
		goto q
	}
	at = as
	au = aZ
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = au + 32
	y = at + au
	bJ = 43
	*B(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 1))) = b(bJ)
	*I(p.Add(a, base.MemoryEA(m, v(u(y+24)), 0, 4))) = aY
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8))) = bO
	a1 = y + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4))) = 9703716
	a2 = y + 13
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 2))))
	bL = bK&61440 | 1344
	*H(p.Add(a, u(a2))) = h(bL)
	d = a1
c:
	m.G0 = l + 16
	return d
g:
	Fn8954(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*B(p.Add(a, v(u(l0))+390)) = b(aV)
	if aW == 0 {
		d = e
		goto c
	}
	ar = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, v(u(l0))+4))
	if ar == bF {
		d = e
		goto c
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if bG != 69 {
		d = e
		goto c
	}
	aX = ar
	aY = aW
	goto p
b:
	Fn9185(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	U = Fn9061(m, n, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+332)) = U
	if U == 0 {
		goto b
	}
	a8 = *I(p.Add(a, v(u(l0))+4))
	a9 = *I(p.Add(a, u(l0)))
	av = a9
	aw = a8
	V = U
	goto o
a:
	return 0
t:
	aU = 1
	*I(p.Add(a, u(l0))) = w + aU
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))))
	*B(p.Add(a, v(u(l0))+390)) = b(aU)
	aW = Fn8615(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto u
	}
	goto s
f:
	c = Fn8597(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if l1 == 0 {
		goto v
	}
	if c == 0 {
		d = e
		goto c
	}
	D = *I(p.Add(a, v(u(l0))+12))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if D != bf {
		aa = D
		goto w
	}
	E = *I(p.Add(a, v(u(l0))+8))
	q = D - E
	aC = q << 1
	if E != C {
		goto x
	}
	F = Fn9055(m, aC)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	if D == C {
		goto h
	}
	if q == 0 {
		goto h
	}
	base.MemoryCopy(m, F, E, q)
h:
	*I(p.Add(a, v(u(l0))+8)) = F
	Z = F
y:
	*I(p.Add(a, v(u(l0))+16)) = Z + q>>1<<2
	aa = Z + q
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = c
	*I(p.Add(a, v(u(l0))+12)) = aa + 4
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	switch bi + -34 {
	case 0:
		goto z
	default:
		O = c
	case 7:
		goto A
	}
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if P != by {
		ap = P
		goto B
	}
	Q = *I(p.Add(a, v(u(l0))+288))
	t = P - Q
	aT = t << 1
	if Q != aB {
		goto C
	}
	R = Fn9055(m, aT)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	if P == aB {
		goto i
	}
	if t == 0 {
		goto i
	}
	base.MemoryCopy(m, R, Q, t)
i:
	*I(p.Add(a, v(u(l0))+288)) = R
	ao = R
D:
	*I(p.Add(a, v(u(l0))+296)) = ao + t>>1<<2
	ap = ao + t
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = O
	*I(p.Add(a, v(u(l0))+292)) = ap + 4
E:
	w = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, v(u(l0))+4))
	if w == aq {
		o = w
		X = aq
		goto e
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if bB != 81 {
		o = w
		X = aq
		goto e
	}
	goto t
j:
	bx = aP&65343 | 64
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 2))) = h(bx)
	O = g
	goto d
v:
	if c == 0 {
		d = e
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+12))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if K != bu {
		am = K
		goto F
	}
	L = *I(p.Add(a, v(u(l0))+8))
	s = K - L
	aS = s << 1
	if L != C {
		goto G
	}
	N = Fn9055(m, aS)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	if K == C {
		goto k
	}
	if s == 0 {
		goto k
	}
	base.MemoryCopy(m, N, L, s)
k:
	*I(p.Add(a, v(u(l0))+8)) = N
	al = N
H:
	*I(p.Add(a, v(u(l0))+16)) = al + s>>1<<2
	am = al + s
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = c
	*I(p.Add(a, v(u(l0))+12)) = am + 4
	goto E
x:
	Y = Fn9061(m, E, aC)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = Y
	if Y == 0 {
		goto b
	}
	Z = Y
	goto y
A:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if u(aD+-4072) <= 4294963207 {
		goto I
	}
	ac = ab
	ad = aD
J:
	aF = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = ad + aF
	G = ac + ad
	bl = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(G+12)), 0, 1))) = b(bl)
	*J(p.Add(a, base.MemoryEA(m, v(u(G+aF)), 0, 8))) = f
	g = G + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9703604
	aG = G + 13
	bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	aH = bm & -4096
	aI = aH | 2688
	*H(p.Add(a, u(aG))) = h(aI)
	ae = base.I32_wrap_i64(j(v(f)>>30)) & -4
	af = base.I32_wrap_i64(f)
	bn = base.B2i32(v(f) < 4294967296)
	if v(f) < 4294967296 {
		goto K
	}
	ag = af
	aJ = ae
L:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(bo)), 5, 2))))
	if bp&768 != 256 {
		ah = aI
		goto M
	}
	aK = aJ + -4
	if aK != 0 {
		ag = ag + 4
		aJ = aK
		goto L
	}
K:
	aL = aH | 2432
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 2))) = h(aL)
	ah = aL
M:
	if v(f) < 4294967296 {
		goto N
	}
	ai = af
	aM = ae
O:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(bq)), 5, 2))))
	if br&3072 != 1024 {
		aP = ah
		goto P
	}
	aN = aM + -4
	if aN != 0 {
		ai = ai + 4
		aM = aN
		goto O
	}
N:
	aO = ah&-3073 | 1024
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 2))) = h(aO)
	aP = aO
P:
	if v(f) < 4294967296 {
		goto j
	}
	aj = af
	aQ = ae
Q:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(bs)), 5, 2))))
	if bt&192 != 64 {
		O = g
		goto d
	}
	aR = aQ + -4
	if aR == 0 {
		goto j
	}
	aj = aj + 4
	aQ = aR
	goto Q
z:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	O = bj
	goto d
I:
	r = Fn9055(m, 4096)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aE
	*I(p.Add(a, u(r))) = ab
	*I(p.Add(a, v(u(l0))+v(k[0]))) = r
	ac = r
	ad = aE
	goto J
G:
	ak = Fn9061(m, L, aS)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = ak
	if ak == 0 {
		goto b
	}
	al = ak
	goto H
C:
	an = Fn9061(m, Q, aT)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+288)) = an
	if an == 0 {
		goto b
	}
	ao = an
	goto D
u:
	bD = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))) = b(aV)
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
q:
	x = Fn9055(m, 4096)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	a0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = a0
	*I(p.Add(a, u(x))) = as
	*I(p.Add(a, v(u(l0))+v(k[0]))) = x
	at = x
	au = a0
	goto r
}
func Fn8652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, l, c, F, n, x, d, G, y, o, q, z, e, A, J, K i
	var C, D, L, N, r, f, g, O, E, j, P, Q, R, s, S, T i
	var t, U i
	w = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	if 2 <= u(l-c) {
		goto e
	}
	r = l
	f = c
	g = 0
d:
	if r == f {
		s = w
		goto b
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if O != 83 {
		s = w
		goto b
	}
	E = 0
	j = Fn8657(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		t = E
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 1))))
	if Q == 27 {
		s = j
		goto b
	}
	if g != 0 {
		t = E
		goto c
	}
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(R)
	return j
f:
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if F != 29779 {
		r = l
		f = c
		g = 0
		goto d
	}
	*I(p.Add(a, u(l0))) = c + 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if u(x+-4072) <= 4294963207 {
		goto g
	}
	o = x
	q = n
h:
	z = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = o + z
	e = q + o
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4))) = 441370
	A = e + 13
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	K = J&61440 | 1344
	*H(p.Add(a, u(A))) = h(K)
	C = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 1))) = b(C)
	D = e + C
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 9696300
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+4))
	r = N
	f = L
	g = D
	goto d
g:
	d = Fn9055(m, 4096)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = y
	*I(p.Add(a, u(d))) = n
	*I(p.Add(a, v(u(l0))+v(k[0]))) = d
	o = y
	q = d
	goto h
a:
	return 0
c:
	return t
b:
	S = Fn8658(m, l0, l1, g, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = S
	goto c
}
func Fn8653(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, d, z, A, C, f, g, o, q, D, j, r, e, E, s, l i
	var n, c, F, t, w, G, J, x, K, L, N i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if u(y-d) < 2 {
		goto b
	}
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if z != 29524 {
		goto d
	}
	f = 6
	g = 96315
c:
	*I(p.Add(a, u(l0))) = d + 2
	o = 0
	q = Fn8607(m, l0, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q == 0 {
		x = o
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if u(r+-4056) <= 4294963207 {
		goto f
	}
	l = j
	n = r
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = n + 32
	c = l + n
	F = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = g
	t = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9706240
	w = c + 13
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	J = G&61440 | 1344
	*H(p.Add(a, u(w))) = h(J)
	x = t
e:
	return x
h:
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = Fn8607(m, l0, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return K
d:
	A = i(*H(p.Add(a, u(d))))
	if A == 30036 {
		f = 5
		g = 286187
		goto c
	}
	C = i(*H(p.Add(a, u(d))))
	if C != 25940 {
		goto b
	}
	f = 4
	g = 298558
	goto c
a:
	return 0
f:
	e = Fn9055(m, 4096)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = s
	*I(p.Add(a, u(e))) = j
	*I(p.Add(a, v(u(l0))+v(k[0]))) = e
	l = e
	n = s
	goto g
}
func Fn8656(m *base.Module, l0 int32) int32 {
	a := m.M
	var ae, c, e, aN, J, af, aO, ag, j, o, q, K, r, l, aP, ah i
	var s, ai, L, N, aj, ak, al, am, an, ao, O, ap, aQ, aq, P, Q i
	var ar, D, aR, E, aS, R, T, as, aT, U, at, t, aU, au, V, W i
	var n, aV, av, aw, aW, aX, ax, aY, ay, az, aZ, X, aA, a0, Y, aB i
	var w, a1, aC, Z, aa, f, a2, aD, aE, a3, a4, a5, aF, x, g, a6 i
	var aG, y, z, a7, aH, F, G, a8, ab, aI, A, a9, aJ, ac, ad, aK i
	var ba, C, bb, aL, aM, bc, bd, d, be i
	ae = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == e {
		x = ae
		g = c
		goto c
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aN != 85 {
		goto k
	}
	J = c + 1
	*I(p.Add(a, u(l0))) = J
	af = 0
	if e == J {
		d = af
		goto a
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if u((aO+-58)&255) < 246 {
		d = af
		goto a
	}
	ag = 0
	j = ag
	o = ag
l:
	q = c + j
	K = q + 2
	*I(p.Add(a, u(l0))) = K
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+1)), 0, 1))))
	l = o*10 + r + -48
	if K == e {
		goto m
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if u((aP+-48)&255) <= 9 {
		j = j + 1
		o = l
		goto l
	}
m:
	ah = 0
	if u(e-c-j+-2) < u(l) {
		d = ah
		goto a
	}
	s = c + (o*10 + r) + j + -46
	*I(p.Add(a, u(l0))) = s
	if l == 0 {
		d = ah
		goto a
	}
	ai = q + 2
	if u(l) < 9 {
		goto f
	}
	L = ai
	N = 253260
	aj = 9
n:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if ak != al {
		goto o
	}
	am = 1
	an = aj + -1
	if an != 0 {
		L = L + am
		N = N + am
		aj = an
		goto n
	}
	ao = 0
p:
	if ao != 0 {
		goto f
	}
	O = q + 11
	*I(p.Add(a, u(l0))) = O
	ap = q + (o*10 + r) + -46
	*I(p.Add(a, v(u(l0))+4)) = ap
	if l == 9 {
		goto d
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if u((aQ+-58)&255) < 246 {
		goto d
	}
	aq = o * 10
	P = O
	Q = aq + r + -58
	ar = 0
q:
	D = P + 1
	*I(p.Add(a, u(l0))) = D
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	E = ar*10 + aR + -48
	if Q == 0 {
		goto r
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if 9 < u((aS+-48)&255) {
		R = D
		goto g
	}
	P = D
	Q = Q + -1
	ar = E
	goto q
e:
	Fn8954(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
c:
	if g == e {
		y = x
		z = g
		goto h
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if a6 != 86 {
		y = x
		z = g
		goto h
	}
	aG = g + 1
	*I(p.Add(a, u(l0))) = aG
	y = x | 2
	z = aG
h:
	if z == e {
		F = y
		goto i
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if a7 != 75 {
		F = y
		goto i
	}
	aH = 1
	*I(p.Add(a, u(l0))) = z + aH
	F = y | aH
i:
	G = Fn8594(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if G != 0 {
		goto s
	}
	return 0
k:
	a5 = i(*B(p.Add(a, u(c))))
	if a5 != 114 {
		x = ae
		g = c
		goto c
	}
	aF = c + 1
	*I(p.Add(a, u(l0))) = aF
	x = 4
	g = aF
	goto c
f:
	ax = 0
	if s == e {
		X = ax
		goto j
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aY != 73 {
		X = ax
		goto j
	}
	ay = 0
	az = Fn8646(m, l0, ay)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if az == 0 {
		d = ay
		goto a
	}
	X = az
j:
	aA = Fn8656(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aA == 0 {
		d = 0
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if u(aB+-4056) <= 4294963207 {
		goto t
	}
	Z = aB
	aa = Y
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = Z + 32
	f = aa + Z
	a2 = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 1))) = b(a2)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4))) = aA
	aD = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = 9705104
	aE = f + 13
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))))
	a4 = a3&61440 | 1344
	*H(p.Add(a, u(aE))) = h(a4)
	return aD
o:
	ao = ak - al
	goto p
v:
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, v(u(l0))+4)) = e
	T = 0
	if E == T {
		d = T
		goto a
	}
	as = Fn8656(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if as == 0 {
		d = T
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if u(at+-4056) <= 4294963207 {
		goto w
	}
	V = at
	W = U
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = V + 32
	n = W + V
	aV = 11
	*B(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 1))) = b(aV)
	*I(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 4))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 4))) = as
	av = n + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = 9704992
	aw = n + 13
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	aX = aW&61440 | 1344
	*H(p.Add(a, u(aw))) = h(aX)
	return av
d:
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, v(u(l0))+4)) = e
	return 0
g:
	if u(E) <= u(c+(aq-R+r)+j+-46) {
		goto v
	}
	goto d
r:
	R = ap
	goto g
b:
	return 0
w:
	t = Fn9055(m, 4096)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if t == 0 {
		goto e
	}
	au = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = au
	*I(p.Add(a, u(t))) = U
	*I(p.Add(a, v(u(l0))+v(k[0]))) = t
	V = au
	W = t
	goto x
t:
	w = Fn9055(m, 4096)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = aC
	*I(p.Add(a, u(w))) = Y
	*I(p.Add(a, v(u(l0))+v(k[0]))) = w
	Z = aC
	aa = w
	goto u
s:
	if F == 0 {
		d = G
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if u(aI+-4072) <= 4294963207 {
		goto y
	}
	ac = ab
	ad = aI
z:
	aK = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = ad + aK
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 5, 2))))
	C = ac + ad
	bb = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 1))) = b(bb)
	*I(p.Add(a, base.MemoryEA(m, v(u(C+20)), 0, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(C+aK)), 0, 4))) = F
	aL = C + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = 9705220
	aM = C + 13
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	bd = bc&61440 | ba&4032
	*H(p.Add(a, u(aM))) = h(bd)
	d = aL
	goto a
y:
	A = Fn9055(m, 4096)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if A == 0 {
		goto e
	}
	aJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aJ
	*I(p.Add(a, u(A))) = ab
	*I(p.Add(a, v(u(l0))+v(k[0]))) = A
	ac = A
	ad = aJ
	goto z
}
func Fn8658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, c, a2, a3, s, t, a4, am, an, q, e, a5, ao, g, U, a6 i
	var a7, a8, a9, ba, bb, bc, ap, aq, bd, ar, as, G, be, K, w, at i
	var L, bf, V, bg, W, X, Y, bh, bi, au, bj, bk, Z, av, x, bl i
	var aw, aa, ab, ax, N, bm, ay, az, bn, bo, bp, n, bq, br, aA, bs i
	var bt, bu, O, l, y, bv, z, aB, bw, aC, ac, A, aD, bx, by, bz i
	var bA, bB, bC, bD, aE, aF, bE, bF, bG, bH, bI, ad, bJ, bK, o, f i
	var r, aG, ae, aH, C, bL, aI, af, ag, aJ, D, bM, aK, aL, bN, bO i
	var aM, E, bP, aN, aO, ah, aP, P, bQ, aQ, aR, aS, ai, aT, Q, bR i
	var aU, aV, aj, aW, aX, ak, R, T, al, aY, F, aZ, a0, bS, bT, d i
	var bU i
	var bV j
	a1 = m.G0
	c = a1 - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l2
	a2 = Fn8612(m, l0, c+20)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto q
	}
	d = 0
b:
	m.G0 = c + 32
	return d
d:
	Fn8954(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, u(l0)))
	if l2 != 0 {
		goto r
	}
	q = t
	e = 0
f:
	if q == s {
		g = q
		goto g
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if a5 != 76 {
		g = q
		goto g
	}
	ao = q + 1
	*I(p.Add(a, u(l0))) = ao
	g = ao
g:
	if s == g {
		ad = e
		goto e
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if U < 49 {
		goto h
	}
	if 57 < u(U) {
		goto s
	}
	a6 = Fn8663(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	o = l2
	f = a6
	r = e
c:
	if f == 0 {
		goto i
	}
	aG = *I(p.Add(a, v(u(c))+20))
	if aG == 0 {
		goto i
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if u(aH+-4072) <= 4294963207 {
		goto t
	}
	af = ae
	ag = aH
u:
	aJ = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = ag + aJ
	D = af + ag
	bM = 28
	*B(p.Add(a, base.MemoryEA(m, v(u(D+12)), 0, 1))) = b(bM)
	*I(p.Add(a, base.MemoryEA(m, v(u(D+20)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(D+aJ)), 0, 4))) = aG
	aK = D + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = 9703156
	aL = D + 13
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))))
	bO = bN&61440 | 1344
	*H(p.Add(a, u(aL))) = h(bO)
	aM = aK
v:
	E = Fn8683(m, l0, aM)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if r^1|base.B2i32(E == 0) != 0 {
		goto w
	}
	aN = 9703268
	aO = 25
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if u(aP+-4072) <= 4294963207 {
		goto x
	}
	ak = aN
	R = ah
	T = aP
	al = aO
j:
	aY = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = T + aY
	F = R + T
	*B(p.Add(a, base.MemoryEA(m, v(u(F+12)), 0, 1))) = b(al)
	*I(p.Add(a, base.MemoryEA(m, v(u(F+20)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(F+aY)), 0, 4))) = o
	aZ = F + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = ak
	a0 = F + 13
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 2))))
	bT = bS&61440 | 1344
	*H(p.Add(a, u(a0))) = h(bT)
	d = aZ
	goto b
a:
	return 0
e:
	bJ = Fn8687(m, l0, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	o = l2
	f = bJ
	r = ad
	goto c
r:
	if t == s {
		ad = 0
		goto e
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if a4 != 70 {
		q = t
		e = 0
		goto f
	}
	am = 1
	an = t + am
	*I(p.Add(a, u(l0))) = an
	q = an
	e = am
	goto f
h:
	if u(s-g) < 2 {
		goto k
	}
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if ba != 17220 {
		goto k
	}
	*I(p.Add(a, u(l0))) = g + 2
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ap = 0
	aq = Fn8663(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if aq == 0 {
		d = ap
		goto b
	}
	ar = l0 + 20
	as = aq
y:
	G = *I(p.Add(a, v(u(l0))+12))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if G != be {
		X = G
		goto z
	}
	K = *I(p.Add(a, v(u(l0))+8))
	w = G - K
	at = w << 1
	if K != ar {
		goto A
	}
	L = Fn9055(m, at)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if L == 0 {
		goto l
	}
	if G == ar {
		goto m
	}
	if w == 0 {
		goto m
	}
	base.MemoryCopy(m, L, K, w)
m:
	*I(p.Add(a, v(u(l0))+8)) = L
	W = L
B:
	*I(p.Add(a, v(u(l0))+16)) = W + w>>1<<2
	X = W + w
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = as
	*I(p.Add(a, v(u(l0))+12)) = X + 4
	Y = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, v(u(l0))+4))
	if Y == bh {
		goto C
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if bi == 69 {
		goto D
	}
C:
	au = Fn8663(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if au != 0 {
		as = au
		goto y
	}
	d = ap
	goto b
s:
	if U != 85 {
		goto h
	}
	a8 = Fn8684(m, l0, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = l2
	f = a8
	r = e
	goto c
l:
	Fn9185(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bp = i(*B(p.Add(a, u(g))))
	if 1 < u((bp+-67)&255) {
		ad = e
		goto e
	}
	n = 0
	if l2 == n {
		d = n
		goto b
	}
	bq = *I(p.Add(a, v(u(c))+20))
	if bq != 0 {
		d = n
		goto b
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if br != 48 {
		O = l2
		l = g
		y = s
		goto E
	}
	*I(p.Add(a, v(u(c))+8)) = l2
	aA = Fn8685(m, l0, c+8)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = aA
	bt = *I(p.Add(a, v(u(l0))+4))
	bu = *I(p.Add(a, u(l0)))
	O = aA
	l = bu
	y = bt
E:
	if l == y {
		d = n
		goto b
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if bv != 67 {
		goto F
	}
	z = l + 1
	*I(p.Add(a, u(l0))) = z
	aB = 0
	if z != y {
		goto G
	}
	ac = 0
	A = z
n:
	if y == A {
		d = aB
		goto b
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if 4 < u((aD+-49)&255) {
		d = aB
		goto b
	}
	*I(p.Add(a, u(l0))) = A + 1
	*I(p.Add(a, v(u(c))+8)) = aD + -48
	if l1 == 0 {
		goto H
	}
	bx = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(bx)
H:
	if ac == 0 {
		goto o
	}
	by = Fn8607(m, l0, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto o
	}
	o = O
	f = 0
	r = e
	goto c
D:
	*I(p.Add(a, u(l0))) = Y + 1
	Fn8613(m, c+8, l0, (bc-bb)>>2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if u(av+-4072) <= 4294963207 {
		goto I
	}
	aa = Z
	ab = av
J:
	ax = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = ab + ax
	N = aa + ab
	bm = 53
	*B(p.Add(a, base.MemoryEA(m, v(u(N+12)), 0, 1))) = b(bm)
	bV = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+ax)), 0, 8))) = bV
	ay = N + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = 9702924
	az = N + 13
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))))
	bo = bn&61440 | 1344
	*H(p.Add(a, u(az))) = h(bo)
	o = l2
	f = ay
	r = e
	goto c
A:
	V = Fn9061(m, K, at)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = V
	if V == 0 {
		goto l
	}
	W = V
	goto B
I:
	x = Fn9055(m, 4096)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	aw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = aw
	*I(p.Add(a, u(x))) = Z
	*I(p.Add(a, v(u(l0))+v(k[0]))) = x
	aa = x
	ab = aw
	goto J
F:
	if u(y-l) < 2 {
		d = n
		goto b
	}
	bD = i(*B(p.Add(a, u(l))))
	if bD&255 != 68 {
		d = n
		goto b
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	aF = aE + -48
	if 5 < u(aF) {
		d = n
		goto b
	}
	if aF == 3 {
		d = n
		goto b
	}
	*I(p.Add(a, u(l0))) = l + 2
	*I(p.Add(a, v(u(c))+8)) = aE + -48
	if l1 == 0 {
		goto K
	}
	bE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(bE)
K:
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(bF)
	bG = Fn8686(m, l0, c+24, c+31, c+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	o = O
	f = bG
	r = e
	goto c
G:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if bw != 73 {
		ac = 0
		A = z
		goto n
	}
	aC = l + 2
	*I(p.Add(a, u(l0))) = aC
	ac = 1
	A = aC
	goto n
o:
	bA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(bA)
	bB = Fn8686(m, l0, c+24, c+31, c+8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	o = O
	f = bB
	r = e
	goto c
i:
	if f != 0 {
		aM = f
		goto v
	}
	d = 0
	goto b
t:
	C = Fn9055(m, 4096)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	aI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = aI
	*I(p.Add(a, u(C))) = ae
	*I(p.Add(a, v(u(l0))+v(k[0]))) = C
	af = C
	ag = aI
	goto u
p:
	*I(p.Add(a, v(u(l0))+v(k[0]))) = aj
	ak = aV
	R = aj
	T = aW
	al = aX
	goto j
w:
	if E == 0 {
		d = E
		goto b
	}
	if o == 0 {
		d = E
		goto b
	}
	aR = 9703388
	aS = 24
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if u(aT+-4072) <= 4294963207 {
		goto L
	}
	ak = aR
	R = ai
	T = aT
	al = aS
	goto j
x:
	P = Fn9055(m, 4096)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	aQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = aQ
	*I(p.Add(a, u(P))) = ah
	aV = aN
	aj = P
	aW = aQ
	aX = aO
	goto p
L:
	Q = Fn9055(m, 4096)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	aU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = aU
	*I(p.Add(a, u(Q))) = ai
	aV = aR
	aj = Q
	aW = aU
	aX = aS
	goto p
}
func Fn8661(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, bp, d, e, g, bq, l, F, br, bs, bt, O, P, ao, ap, aq i
	var ar, as, at, bu, bv, Q, R, au, av, aw, ax, ay, az, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aA i
	var bO, bP, aB, bQ, bR, bS, bT, bU, bV, bW, bX, T, aC, aD, aE, aF i
	var aG, aH, aI, aJ, U, bY, V, aK, o, bZ, aL, W, X, aM, q, b0 i
	var aN, aO, aP, b1, b2, Y, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, Z, b3, aa, a6, r, b4, a7, ab, ac, ad i
	var s, b5, a8, a9, b6, b7, ae, af, t, ag, ba, bb, bc, bd, b8, ah i
	var be, w, b9, bf, ai, aj, bg, x, ca, bh, bi, cb, cc, cd, bj, ce i
	var ak, cf, cg, bk, ch, G, al, ci, cj, ck, cl, cm, y, cn, bl, z i
	var co, cp, cq, cr, K, bm, cs, am, ct, cu, cv, cw, bn, cx, n, A i
	var cy, bo, C, D, cz, E, cA, L, N, an, cB, cC, cD, c, cE i
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS j
	f = 0
	bp = m.G0
	d = bp - 240
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == g {
		c = f
		goto a
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bq != 76 {
		c = f
		goto a
	}
	l = e + 1
	*I(p.Add(a, u(l0))) = l
	if g == l {
		goto g
	}
	F = g - l
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	switch br + -65 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	case 19:
		c = f
		goto a
	case 20:
		goto j
	case 30:
		goto k
	case 32:
		goto l
	case 33:
		goto m
	case 34:
		goto n
	case 35:
		goto o
	case 36:
		goto p
	case 37:
		goto q
	case 39:
		goto r
	case 40:
		goto s
	case 41:
		goto t
	case 43:
		goto u
	case 44:
		goto v
	case 45:
		goto w
	case 46:
		goto x
	case 50:
		goto y
	case 51:
		goto z
	case 54:
		goto A
	case 55:
		goto B
	case 56:
		goto C
	}
g:
	bn = Fn8594(m, l0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4))) = bn
	if bn != 0 {
		goto D
	}
	c = 0
a:
	m.G0 = d + 240
	return c
c:
	Fn8954(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if u(F) < 2 {
		c = f
		goto a
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if cr != 108 {
		c = f
		goto a
	}
	K = 0
	bm = Fn8684(m, l0, K)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4))) = bm
	if bm == 0 {
		c = K
		goto a
	}
	am = *I(p.Add(a, u(l0)))
	ct = *I(p.Add(a, v(u(l0))+4))
	if am == ct {
		c = K
		goto a
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if cu != 69 {
		c = K
		goto a
	}
	*I(p.Add(a, u(l0))) = am + 1
	cv = Fn8723(m, l0, d+116)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	c = cv
	goto a
i:
	if u(F) < 2 {
		c = f
		goto a
	}
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if cm != 28228 {
		c = f
		goto a
	}
	y = e + 3
	*I(p.Add(a, u(l0))) = y
	if y == g {
		z = y
		goto d
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if cn != 48 {
		z = y
		goto d
	}
	bl = e + 4
	*I(p.Add(a, u(l0))) = bl
	z = bl
d:
	if z == g {
		c = f
		goto a
	}
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if co != 69 {
		c = f
		goto a
	}
	*I(p.Add(a, u(l0))) = z + 1
	cp = Fn8635(m, l0, 207278)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	c = cp
	goto a
h:
	bk = Fn8594(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4))) = bk
	G = 0
	if bk == G {
		c = G
		goto a
	}
	al = *I(p.Add(a, u(l0)))
	ci = *I(p.Add(a, v(u(l0))+4))
	if al == ci {
		c = G
		goto a
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if cj != 69 {
		c = G
		goto a
	}
	*I(p.Add(a, u(l0))) = al + 1
	ck = Fn8722(m, l0, d+116)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	c = ck
	goto a
k:
	if u(F) < 2 {
		c = f
		goto a
	}
	cd = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if cd != 23135 {
		c = f
		goto a
	}
	*I(p.Add(a, u(l0))) = e + 3
	bj = Fn8592(m, l0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	if bj == 0 {
		c = f
		goto a
	}
	ak = *I(p.Add(a, u(l0)))
	cf = *I(p.Add(a, v(u(l0))+4))
	if ak == cf {
		c = f
		goto a
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if cg != 69 {
		c = f
		goto a
	}
	*I(p.Add(a, u(l0))) = ak + 1
	c = bj
	goto a
p:
	ae = e + 2
	*I(p.Add(a, u(l0))) = ae
	if u(g-ae) < 33 {
		c = f
		goto a
	}
	af = e + 34
	t = 0
	ag = t
E:
	ba = e + ag
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+2)), 0, 1))))
	if u((bb+-48)&255) < 10 {
		goto F
	}
	if 6 <= u((bb+-97)&255) {
		c = t
		goto a
	}
F:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba+3)), 0, 1))))
	if u((bc+-48)&255) < 10 {
		goto G
	}
	if 5 < u((bc+-97)&255) {
		c = t
		goto a
	}
G:
	bd = ag + 2
	if bd != 32 {
		ag = bd
		goto E
	}
	*I(p.Add(a, u(l0))) = af
	if af == g {
		c = t
		goto a
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if b8 != 69 {
		c = t
		goto a
	}
	*I(p.Add(a, u(l0))) = e + 35
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if u(be+-4072) <= 4294963207 {
		goto H
	}
	ai = ah
	aj = be
I:
	bg = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = aj + bg
	x = ai + aj
	ca = 80
	*B(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 1))) = b(ca)
	*I(p.Add(a, base.MemoryEA(m, v(u(x+20)), 0, 4))) = 32
	*I(p.Add(a, base.MemoryEA(m, v(u(x+bg)), 0, 4))) = ae
	bh = x + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4))) = 9698904
	bi = x + 13
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 2))))
	cc = cb&61440 | 1344
	*H(p.Add(a, u(bi))) = h(cc)
	c = bh
	goto a
o:
	Y = e + 2
	*I(p.Add(a, u(l0))) = Y
	if u(g-Y) < 17 {
		c = f
		goto a
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if u((aQ+-48)&255) < 10 {
		goto J
	}
	if 5 < u((aQ+-97)&255) {
		c = f
		goto a
	}
J:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	if u((aR+-48)&255) < 10 {
		goto K
	}
	if 5 < u((aR+-97)&255) {
		c = f
		goto a
	}
K:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if u((aS+-48)&255) < 10 {
		goto L
	}
	if 5 < u((aS+-97)&255) {
		c = f
		goto a
	}
L:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	if u((aT+-48)&255) < 10 {
		goto M
	}
	if 5 < u((aT+-97)&255) {
		c = f
		goto a
	}
M:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	if u((aU+-48)&255) < 10 {
		goto N
	}
	if 5 < u((aU+-97)&255) {
		c = f
		goto a
	}
N:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))))
	if u((aV+-48)&255) < 10 {
		goto O
	}
	if 5 < u((aV+-97)&255) {
		c = f
		goto a
	}
O:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if u((aW+-48)&255) < 10 {
		goto P
	}
	if 5 < u((aW+-97)&255) {
		c = f
		goto a
	}
P:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))))
	if u((aX+-48)&255) < 10 {
		goto Q
	}
	if 5 < u((aX+-97)&255) {
		c = f
		goto a
	}
Q:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))))
	if u((aY+-48)&255) < 10 {
		goto R
	}
	if 5 < u((aY+-97)&255) {
		c = f
		goto a
	}
R:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if u((aZ+-48)&255) < 10 {
		goto S
	}
	if 5 < u((aZ+-97)&255) {
		c = f
		goto a
	}
S:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if u((a0+-48)&255) < 10 {
		goto T
	}
	if 5 < u((a0+-97)&255) {
		c = f
		goto a
	}
T:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 13, 1))))
	if u((a1+-48)&255) < 10 {
		goto U
	}
	if 5 < u((a1+-97)&255) {
		c = f
		goto a
	}
U:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 1))))
	if u((a2+-48)&255) < 10 {
		goto V
	}
	if 5 < u((a2+-97)&255) {
		c = f
		goto a
	}
V:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	if u((a3+-48)&255) < 10 {
		goto W
	}
	if 5 < u((a3+-97)&255) {
		c = f
		goto a
	}
W:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if u((a4+-48)&255) < 10 {
		goto X
	}
	if 5 < u((a4+-97)&255) {
		c = f
		goto a
	}
X:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))))
	if u((a5+-48)&255) < 10 {
		goto Y
	}
	if 5 < u((a5+-97)&255) {
		c = f
		goto a
	}
Y:
	Z = e + 18
	*I(p.Add(a, u(l0))) = Z
	if Z == g {
		c = f
		goto a
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if b3 != 69 {
		c = f
		goto a
	}
	*I(p.Add(a, u(l0))) = e + 19
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if u(a6+-4072) <= 4294963207 {
		goto Z
	}
	ab = aa
	ac = a6
aa:
	ad = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = ac + ad
	s = ab + ac
	b5 = 79
	*B(p.Add(a, base.MemoryEA(m, v(u(s+12)), 0, 1))) = b(b5)
	*I(p.Add(a, base.MemoryEA(m, v(u(s+20)), 0, 4))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(s+ad)), 0, 4))) = Y
	a8 = s + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4))) = 9698788
	a9 = s + 13
	b6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 2))))
	b7 = b6&61440 | 1344
	*H(p.Add(a, u(a9))) = h(b7)
	c = a8
	goto a
q:
	T = e + 2
	*I(p.Add(a, u(l0))) = T
	if u(g-T) < 9 {
		c = f
		goto a
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if u((aC+-48)&255) < 10 {
		goto ab
	}
	if 5 < u((aC+-97)&255) {
		c = f
		goto a
	}
ab:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	if u((aD+-48)&255) < 10 {
		goto ac
	}
	if 5 < u((aD+-97)&255) {
		c = f
		goto a
	}
ac:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if u((aE+-48)&255) < 10 {
		goto ad
	}
	if 5 < u((aE+-97)&255) {
		c = f
		goto a
	}
ad:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	if u((aF+-48)&255) < 10 {
		goto ae
	}
	if 5 < u((aF+-97)&255) {
		c = f
		goto a
	}
ae:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	if u((aG+-48)&255) < 10 {
		goto af
	}
	if 5 < u((aG+-97)&255) {
		c = f
		goto a
	}
af:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))))
	if u((aH+-48)&255) < 10 {
		goto ag
	}
	if 5 < u((aH+-97)&255) {
		c = f
		goto a
	}
ag:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	if u((aI+-48)&255) < 10 {
		goto ah
	}
	if 5 < u((aI+-97)&255) {
		c = f
		goto a
	}
ah:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))))
	if u((aJ+-48)&255) < 10 {
		goto ai
	}
	if 5 < u((aJ+-97)&255) {
		c = f
		goto a
	}
ai:
	U = e + 10
	*I(p.Add(a, u(l0))) = U
	if U == g {
		c = f
		goto a
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if bY != 69 {
		c = f
		goto a
	}
	*I(p.Add(a, u(l0))) = e + 11
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if u(aK+-4072) <= 4294963207 {
		goto aj
	}
	W = V
	X = aK
ak:
	aM = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = X + aM
	q = W + X
	b0 = 78
	*B(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 1))) = b(b0)
	aN = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(q+20)), 0, 4))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(q+aM)), 0, 4))) = T
	aO = q + aN
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = 9698672
	aP = q + 13
	b1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 2))))
	b2 = b1&61440 | 1344
	*H(p.Add(a, u(aP))) = h(b2)
	c = aO
	goto a
x:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4))) = 17
	*I(p.Add(a, v(u(d))+128)) = 1035194
	cS = *J(p.Add(a, v(u(d))+128))
	*J(p.Add(a, v(u(d))+104)) = cS
	bW = Fn8720(m, l0, d+104)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	c = bW
	goto a
w:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4))) = 8
	*I(p.Add(a, v(u(d))+136)) = 1035203
	cR = *J(p.Add(a, v(u(d))+136))
	*J(p.Add(a, v(u(d))+96)) = cR
	bU = Fn8720(m, l0, d+96)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	c = bU
	goto a
C:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4))) = 3
	*I(p.Add(a, v(u(d))+144)) = 308714
	cQ = *J(p.Add(a, v(u(d))+144))
	*J(p.Add(a, v(u(d))+88)) = cQ
	bS = Fn8720(m, l0, d+88)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	c = bS
	goto a
B:
	aB = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = aB
	*I(p.Add(a, u(l0))) = e + aB
	*I(p.Add(a, v(u(d))+152)) = 310039
	cP = *J(p.Add(a, v(u(d))+152))
	*J(p.Add(a, v(u(d))+80)) = cP
	bQ = Fn8720(m, l0, d+80)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	c = bQ
	goto a
v:
	aA = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4))) = aA
	*I(p.Add(a, u(l0))) = e + aA
	*I(p.Add(a, v(u(d))+160)) = 304591
	cO = *J(p.Add(a, v(u(d))+160))
	*J(p.Add(a, v(u(d))+72)) = cO
	bO = Fn8720(m, l0, d+72)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	c = bO
	goto a
u:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4))) = 1
	*I(p.Add(a, v(u(d))+168)) = 314466
	cN = *J(p.Add(a, v(u(d))+168))
	*J(p.Add(a, v(u(d))+64)) = cN
	bM = Fn8720(m, l0, d+64)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	c = bM
	goto a
t:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 180, 4))) = 1
	*I(p.Add(a, v(u(d))+176)) = 53952
	cM = *J(p.Add(a, v(u(d))+176))
	*J(p.Add(a, v(u(d))+56)) = cM
	bK = Fn8720(m, l0, d+56)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	c = bK
	goto a
s:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4))) = 0
	*I(p.Add(a, v(u(d))+184)) = 9359917
	cL = *J(p.Add(a, v(u(d))+184))
	*J(p.Add(a, v(u(d))+48)) = cL
	bI = Fn8720(m, l0, d+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	c = bI
	goto a
z:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = 14
	*I(p.Add(a, v(u(d))+192)) = 67884
	cK = *J(p.Add(a, v(u(d))+192))
	*J(p.Add(a, v(u(d))+40)) = cK
	bG = Fn8720(m, l0, d+40)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	c = bG
	goto a
y:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 4))) = 5
	*I(p.Add(a, v(u(d))+200)) = 67893
	cJ = *J(p.Add(a, v(u(d))+200))
	*J(p.Add(a, v(u(d))+32)) = cJ
	bE = Fn8720(m, l0, d+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	c = bE
	goto a
r:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 4))) = 13
	*I(p.Add(a, v(u(d))+208)) = 238362
	cI = *J(p.Add(a, v(u(d))+208))
	*J(p.Add(a, v(u(d))+24)) = cI
	bC = Fn8720(m, l0, d+24)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	c = bC
	goto a
l:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 220, 4))) = 11
	*I(p.Add(a, v(u(d))+216)) = 238364
	cH = *J(p.Add(a, v(u(d))+216))
	*J(p.Add(a, v(u(d))+16)) = cH
	bA = Fn8720(m, l0, d+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	c = bA
	goto a
n:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 228, 4))) = 4
	*I(p.Add(a, v(u(d))+224)) = 238371
	cG = *J(p.Add(a, v(u(d))+224))
	*J(p.Add(a, v(u(d))+8)) = cG
	by = Fn8720(m, l0, d+8)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	c = by
	goto a
m:
	if u(F) < 3 {
		c = f
		goto a
	}
	O = l
	P = 953954
	ao = 3
al:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ap != aq {
		goto am
	}
	ar = 1
	as = ao + -1
	if as != 0 {
		O = O + ar
		P = P + ar
		ao = as
		goto al
	}
	at = 0
an:
	if at != 0 {
		goto ao
	}
	*I(p.Add(a, u(l0))) = e + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4))) = 0
	bu = Fn8721(m, l0, d+116)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	c = bu
	goto a
A:
	*I(p.Add(a, u(l0))) = e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 236, 4))) = 7
	*I(p.Add(a, v(u(d))+232)) = 100471
	cF = *J(p.Add(a, v(u(d))+232))
	*J(p.Add(a, u(d))) = cF
	bs = Fn8720(m, l0, d)
	a = m.M
	bt = m.ExcPending
	if bt == 0 {
		c = bs
		goto a
	}
b:
	return 0
ao:
	Q = l
	R = 953944
	au = 3
ap:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if av != aw {
		goto aq
	}
	ax = 1
	ay = au + -1
	if ay != 0 {
		Q = Q + ax
		R = R + ax
		au = ay
		goto ap
	}
	az = 0
ar:
	if az != 0 {
		c = f
		goto a
	}
	*I(p.Add(a, u(l0))) = e + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4))) = 1
	bw = Fn8721(m, l0, d+116)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	c = bw
	goto a
am:
	at = ap - aq
	goto an
aq:
	az = av - aw
	goto ar
aj:
	o = Fn9055(m, 4096)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	aL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aL
	*I(p.Add(a, u(o))) = V
	*I(p.Add(a, v(u(l0))+v(k[0]))) = o
	W = o
	X = aL
	goto ak
Z:
	r = Fn9055(m, 4096)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	if r == 0 {
		goto c
	}
	a7 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = a7
	*I(p.Add(a, u(r))) = aa
	*I(p.Add(a, v(u(l0))+v(k[0]))) = r
	ab = r
	ac = a7
	goto aa
H:
	w = Fn9055(m, 4096)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
	bf = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = bf
	*I(p.Add(a, u(w))) = ah
	*I(p.Add(a, v(u(l0))+v(k[0]))) = w
	ai = w
	aj = bf
	goto I
D:
	n = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if n == A {
		C = n
		goto e
	}
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if cy != 110 {
		C = n
		goto e
	}
	bo = n + 1
	*I(p.Add(a, u(l0))) = bo
	C = bo
e:
	D = 0
	if A == C {
		c = D
		goto a
	}
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if 9 < u(cz+-48) {
		c = D
		goto a
	}
	E = C
as:
	cA = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if u(cA+-48) <= 9 {
		goto at
	}
	N = E
	an = E
au:
	*I(p.Add(a, v(u(d))+116)) = n
	*I(p.Add(a, v(u(d))+120)) = an - n
	if an == n {
		c = D
		goto a
	}
	if N == A {
		c = D
		goto a
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if cB != 69 {
		c = D
		goto a
	}
	*I(p.Add(a, u(l0))) = N + 1
	cC = Fn8724(m, l0, d+124, d+116)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	c = cC
	goto a
f:
	N = L
	an = A
	goto au
at:
	L = E + 1
	*I(p.Add(a, u(l0))) = L
	if L != A {
		E = L
		goto as
	}
	goto f
	goto f
}
func Fn8662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aO, c, d, aP, aQ, aR, aS, K, ae, q, aT, af, L, N, ag i
	var D, aU, ah, ai, aV, aW, aX, aj, aY, ak, aZ, a0, a1, a2, a3, al i
	var a4, O, am, r, a5, an, P, Q, ao, s, a6, ap, aq, a7, a8, a9 i
	var ar, as, ba, bb, bc, bd, e, be, bf, bg, R, t, bh, at, bi, w i
	var E, bj, F, x, au, G, bk, S, bl, T, U, y, V, bm, av, aw i
	var ax, bn, bo, bp, bq, ay, br, bs, bt, W, bu, bv, az, aA, bw, g i
	var bx, by, bz, X, aB, z, bA, aC, Y, Z, n, bB, aD, aE, bC, bD i
	var o, aa, bE, aF, aG, bF, bG, aH, bH, bI, ab, aI, A, bJ, aJ, ac i
	var ad, aK, C, bK, aL, aM, bL, bM, aN, f, bN i
	var bO, bP, bQ, bR j
	_ = by
	l = 0
	aO = m.G0
	c = aO - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = l1
	*I(p.Add(a, v(u(c))+84)) = l0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(c))+88)) = c + 92
	if u(aP-d) < 2 {
		f = l
		goto b
	}
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if aQ != 31060 {
		goto j
	}
	*I(p.Add(a, u(l0))) = d + 2
	aR = Fn8770(m, c+84, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if u(ae+-4072) <= 4294963207 {
		goto k
	}
	L = K
	N = ae
l:
	ag = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = N + ag
	D = L + N
	aU = 35
	*B(p.Add(a, base.MemoryEA(m, v(u(D+12)), 0, 1))) = b(aU)
	*I(p.Add(a, base.MemoryEA(m, v(u(D+ag)), 0, 4))) = aR
	ah = D + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 9699368
	ai = D + 13
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	aW = aV&61440 | 1280
	*H(p.Add(a, u(ai))) = h(aW)
	f = ah
b:
	m.G0 = c + 96
	return f
d:
	Fn8954(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aX = i(*H(p.Add(a, u(d))))
	if aX != 27476 {
		goto m
	}
	*I(p.Add(a, u(l0))) = d + 2
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))))
	aY = 1
	*B(p.Add(a, v(u(l0))+390)) = b(aY)
	ak = Fn8607(m, l0, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto n
	}
	if ak == 0 {
		aN = 0
		goto o
	}
	bH = Fn8770(m, c+84, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if u(aI+-4072) <= 4294963207 {
		goto p
	}
	ac = ab
	ad = aI
q:
	aK = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = ad + aK
	C = ac + ad
	bK = 36
	*B(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 1))) = b(bK)
	*I(p.Add(a, base.MemoryEA(m, v(u(C+20)), 0, 4))) = bH
	*I(p.Add(a, base.MemoryEA(m, v(u(C+aK)), 0, 4))) = ak
	aL = C + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = 9699488
	aM = C + 13
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	bM = bL&61440 | 1280
	*H(p.Add(a, u(aM))) = h(bM)
	aN = aL
o:
	*B(p.Add(a, v(u(l0))+390)) = b(aj)
	f = aN
	goto b
a:
	return 0
k:
	q = Fn9055(m, 4096)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = af
	*I(p.Add(a, u(q))) = K
	*I(p.Add(a, v(u(l0))+v(k[0]))) = q
	L = q
	N = af
	goto l
m:
	a1 = i(*H(p.Add(a, u(d))))
	if a1 != 28244 {
		goto r
	}
	*I(p.Add(a, u(l0))) = d + 2
	a2 = Fn8770(m, c+84, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	al = Fn8594(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if al == 0 {
		f = l
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if u(am+-4072) <= 4294963207 {
		goto s
	}
	P = O
	Q = am
t:
	ao = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = Q + ao
	s = P + Q
	a6 = 37
	*B(p.Add(a, base.MemoryEA(m, v(u(s+12)), 0, 1))) = b(a6)
	*I(p.Add(a, base.MemoryEA(m, v(u(s+20)), 0, 4))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(s+ao)), 0, 4))) = a2
	ap = s + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = 9699620
	aq = s + 13
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))))
	a8 = a7&61440 | 1280
	*H(p.Add(a, u(aq))) = h(a8)
	f = ap
	goto b
n:
	a0 = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))) = b(aj)
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
r:
	a9 = i(*H(p.Add(a, u(d))))
	if a9 != 29780 {
		goto u
	}
	ar = 2
	*I(p.Add(a, u(l0))) = d + ar
	as = l0 + 20
	ba = Fn8770(m, c+84, ar)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		g = l
		goto c
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bd = *I(p.Add(a, v(u(l0))+8))
	e = Fn8755(m, c+32, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		g = l
		goto c
	}
	bf = *I(p.Add(a, v(u(l0))+4))
	bg = *I(p.Add(a, u(l0)))
	R = bf
	t = bg
f:
	if t == R {
		goto g
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if bh != 69 {
		goto g
	}
	az = 0
	aA = t
v:
	*I(p.Add(a, u(l0))) = aA + 1
	Fn8613(m, c+24, l0, (bc-bd)>>2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		g = e
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if u(aB+-4056) <= 4294963207 {
		goto w
	}
	Y = X
	Z = aB
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = Z + 32
	n = Y + Z
	bB = 38
	*B(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 1))) = b(bB)
	*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = az
	bR = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 8))) = bR
	*I(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 4))) = ba
	aD = n + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = 9699744
	aE = n + 13
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))))
	bD = bC&61440 | 1280
	*H(p.Add(a, u(aE))) = h(bD)
	o = aD
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 336, 4)))
	aF = *I(p.Add(a, v(u(aa))+332))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(aG) <= u((bE-aF)>>2) {
		goto y
	}
	*I(p.Add(a, v(u(c))+8)) = 9359917
	*I(p.Add(a, v(u(c))+4)) = 2759
	*I(p.Add(a, u(c))) = 340370
	Fn8984(m, 196563, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = Fn9055(m, 4096)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = an
	*I(p.Add(a, u(r))) = O
	*I(p.Add(a, v(u(l0))+v(k[0]))) = r
	P = r
	Q = an
	goto t
c:
	bx = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	by = Fn8756(m, g)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto a
A:
	*B(p.Add(a, v(u(l0))+390)) = b(aw)
	if ax == 0 {
		o = w
		goto e
	}
	W = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, v(u(l0))+4))
	if W == bu {
		o = w
		goto e
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if bv != 69 {
		o = w
		goto e
	}
	az = ax
	aA = W
	goto v
u:
	bq = i(*H(p.Add(a, u(d))))
	if bq != 28756 {
		f = l
		goto b
	}
	*I(p.Add(a, u(l0))) = d + 2
	ay = Fn8662(m, l0, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = ay
	if ay != 0 {
		goto B
	}
	f = 0
	goto b
h:
	Fn9185(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		g = e
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	av = 1
	*I(p.Add(a, u(l0))) = y + av
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))))
	*B(p.Add(a, v(u(l0))+390)) = b(av)
	ax = Fn8615(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto D
	}
	goto A
g:
	at = Fn8662(m, l0, e+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		g = e
		goto c
	}
	w = 0
	if at == w {
		o = w
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+12))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if E != bj {
		U = E
		goto E
	}
	F = *I(p.Add(a, v(u(l0))+8))
	x = E - F
	au = x << 1
	if F != as {
		goto F
	}
	G = Fn9055(m, au)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		g = e
		goto c
	}
	if G == 0 {
		goto h
	}
	if E == as {
		goto i
	}
	if x == 0 {
		goto i
	}
	base.MemoryCopy(m, G, F, x)
i:
	*I(p.Add(a, v(u(l0))+8)) = G
	T = G
G:
	*I(p.Add(a, v(u(l0))+16)) = T + x>>1<<2
	U = T + x
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = at
	*I(p.Add(a, v(u(l0))+12)) = U + 4
	y = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, v(u(l0))+4))
	if y == V {
		R = V
		t = y
		goto f
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if bm != 81 {
		R = V
		t = y
		goto f
	}
	goto C
F:
	S = Fn9061(m, F, au)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		g = e
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = S
	if S == 0 {
		goto h
	}
	T = S
	goto G
D:
	bo = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))) = b(aw)
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	g = e
	goto c
B:
	bs = Fn8771(m, l0, c+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		g = l
		goto c
	}
	f = bs
	goto b
w:
	z = Fn9055(m, 4096)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = aC
	*I(p.Add(a, u(z))) = X
	*I(p.Add(a, v(u(l0))+v(k[0]))) = z
	Y = z
	Z = aC
	goto x
y:
	*I(p.Add(a, v(u(aa))+336)) = aF + aG<<2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if aH == e+20 {
		f = o
		goto b
	}
	Fn9058(m, aH)
	a = m.M
	f = o
	goto b
z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	A = Fn9055(m, 4096)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	aJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aJ
	*I(p.Add(a, u(A))) = ab
	*I(p.Add(a, v(u(l0))+v(k[0]))) = A
	ac = A
	ad = aJ
	goto q
}
func Fn8684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, bu, c, bv, N, o, q, bw, s, aF, bx, O, aj, by, aG, P i
	var aH, aI, bz, aJ, e, bA, bB, Q, d, bC, bD, bE, aK, aL, R, bF i
	var bG, y, bH, bI, aM, aN, bJ, T, ak, bK, aO, aP, aQ, al, aR, am i
	var an, ao, U, aS, bL, aT, ap, aU, bM, V, bN, W, z, aV, X, bO i
	var aq, bP, ar, as, bQ, bR, aW, bS, bT, Y, aX, bU, aY, aZ, a0, bV i
	var bW, bX, t, bY, Z, bZ, aa, w, b0, at, a1, A, b1, a2, au, av i
	var a3, C, a4, a5, a6, b2, b3, b4, b5, ab, a7, b6, a8, b7, ac, b8 i
	var ad, D, a9, ae, b9, aw, ca, ax, ay, cb, ba, cc, cd, ce, E, af i
	var bb, cf, bc, bd, be, cg, ch, f, g, ci, cj, ck, cl, cm, ag, x i
	var cn, r, bf, bg, co, F, cp, ah, bh, bi, G, az, aA, cq, cr, cs i
	var l, aB, ct, bj, bk, cu, cv, bl, bm, ai, bn, bo, cw, aC, bp, J i
	var cx, bq, aD, aE, br, K, cy, bs, bt, cz, cA, n, cB i
	var cC, cD, cE j
	_ = cj
	L = 0
	bu = m.G0
	c = bu - 112
	m.G0 = c
	if l1 == L {
		goto t
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4))) = bv
t:
	N = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	if u(o-q) < 2 {
		n = N
		goto c
	}
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	if bw != 29781 {
		goto u
	}
	s = q + 2
	*I(p.Add(a, u(l0))) = s
	aF = 0
	if o == s {
		goto i
	}
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if 9 < u(bx+-48) {
		goto i
	}
	O = s
	aj = q + 2
v:
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if 9 < u(by+-48) {
		aH = O
		aI = aj
		goto w
	}
	aG = 1
	P = O + aG
	*I(p.Add(a, u(l0))) = P
	if P != o {
		O = P
		aj = aj + aG
		goto v
	}
	aH = P
	aI = o
w:
	ai = aH
	bn = s
	bo = aI - s
x:
	if ai == o {
		n = aF
		goto c
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if cw != 95 {
		n = aF
		goto c
	}
	*I(p.Add(a, u(l0))) = ai + 1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	if u(bp+-4072) <= 4294963207 {
		goto y
	}
	aD = aC
	aE = bp
z:
	br = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4))) = aE + br
	K = aD + aE
	cy = 51
	*B(p.Add(a, base.MemoryEA(m, v(u(K+12)), 0, 1))) = b(cy)
	*I(p.Add(a, base.MemoryEA(m, v(u(K+20)), 0, 4))) = bo
	*I(p.Add(a, base.MemoryEA(m, v(u(K+br)), 0, 4))) = bn
	bs = K + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4))) = 9699132
	bt = K + 13
	cz = i(*H(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 2))))
	cA = cz&61440 | 1344
	*H(p.Add(a, u(bt))) = h(cA)
	n = bs
c:
	m.G0 = c + 112
	return n
j:
	Fn8954(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bm = 0
	ai = s
	bn = bm
	bo = bm
	goto x
u:
	bz = i(*H(p.Add(a, u(q))))
	if bz != 27733 {
		goto A
	}
	aJ = 2
	*I(p.Add(a, u(l0))) = q + aJ
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	bA = *I(p.Add(a, v(u(l0))+336))
	bB = *I(p.Add(a, v(u(l0))+332))
	*I(p.Add(a, v(u(l0))+392)) = (bA - bB) >> (uint(aJ) % 32)
	Q = l0 + 20
	d = Fn8755(m, c+60, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		f = e
		g = L
		goto a
	}
	bD = *I(p.Add(a, v(u(l0))+12))
	bE = *I(p.Add(a, v(u(l0))+8))
	aK = (bD - bE) >> 2
B:
	aL = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, u(l0)))
	if aL == R {
		goto f
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if bF != 84 {
		goto f
	}
	if u(aL-R) < 2 {
		y = 0
		goto C
	}
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 1, 1))))
	y = bG
C:
	bH = 316463
	bI = i(*B(p.Add(a, base.MemoryEA(m, 316463, 0, 1))))
	if bI != y&255 {
		goto D
	}
	an = bH
	ao = 5
k:
	U = an
	aS = ao
E:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if bL != y&255 {
		goto F
	}
	ap = U
G:
	if ap == 0 {
		goto f
	}
	if ap-316463 == -1 {
		goto f
	}
	aU = Fn8662(m, l0, d+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		f = e
		g = d
		goto a
	}
	if aU != 0 {
		goto H
	}
	l = 0
b:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 336, 4)))
	bj = *I(p.Add(a, v(u(aB))+332))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(bk) <= u((ct-bj)>>2) {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 9359917
	*I(p.Add(a, v(u(c))+20)) = 2759
	*I(p.Add(a, v(u(c))+16)) = 340370
	Fn8984(m, 196563, c+16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto J
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if ag == x {
		l = E
		goto b
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if cn != 69 {
		l = E
		goto b
	}
	r = ag + 1
	*I(p.Add(a, u(l0))) = r
	bf = 0
	if x != r {
		goto L
	}
	bg = 0
	G = r
	az = bg
	aA = bg
m:
	*I(p.Add(a, v(u(c))+32)) = az
	*I(p.Add(a, v(u(c))+28)) = aA
	if G == x {
		l = bf
		goto b
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if cq != 95 {
		l = bf
		goto b
	}
	*I(p.Add(a, u(l0))) = G + 1
	cr = Fn8757(m, l0, c+52, c+48, c+40, c+36, c+28)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	l = cr
	goto b
M:
	*B(p.Add(a, v(u(l0))+390)) = b(bd)
	*I(p.Add(a, v(u(c))+36)) = be
	if be == 0 {
		l = E
		goto b
	}
	cl = *I(p.Add(a, v(u(l0))+4))
	cm = *I(p.Add(a, u(l0)))
	ag = cm
	x = cl
	goto l
a:
	ci = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = Fn8756(m, g)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4))) = f
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
d:
	return 0
n:
	Fn8613(m, c+40, l0, aK)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		f = e
		g = d
		goto a
	}
	E = 0
	*I(p.Add(a, v(u(c))+36)) = E
	af = *I(p.Add(a, u(l0)))
	bb = *I(p.Add(a, v(u(l0))+4))
	if af == bb {
		l = E
		goto b
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if cf != 81 {
		ag = af
		x = bb
		goto l
	}
	bc = 1
	*I(p.Add(a, u(l0))) = af + bc
	bd = i(*B(p.Add(a, v(u(l0))+390)))
	*B(p.Add(a, v(u(l0))+390)) = b(bc)
	be = Fn8615(m, l0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto N
	}
	goto M
g:
	Fn9185(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		f = e
		g = d
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a8 = Fn8594(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		f = e
		g = d
		goto a
	}
	if a8 != 0 {
		goto O
	}
	l = 0
	goto b
o:
	if a7 == ab {
		goto e
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if b6 != 118 {
		goto e
	}
	*I(p.Add(a, u(l0))) = ab + 1
	goto n
P:
	*B(p.Add(a, v(u(l0))+390)) = b(aZ)
	*I(p.Add(a, v(u(c))+48)) = a0
	if a0 != 0 {
		goto Q
	}
	l = 0
	goto b
A:
	bX = i(*H(p.Add(a, u(q))))
	if bX != 25173 {
		n = N
		goto c
	}
	t = q + 2
	*I(p.Add(a, u(l0))) = t
	if o == t {
		w = t
		goto h
	}
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if 9 < u(bY+-48) {
		w = t
		goto h
	}
	Z = t
R:
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if 9 < u(bZ+-48) {
		w = Z
		goto h
	}
	aa = Z + 1
	*I(p.Add(a, u(l0))) = aa
	if aa != o {
		Z = aa
		goto R
	}
	w = aa
h:
	if w == o {
		n = N
		goto c
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if b0 != 95 {
		n = N
		goto c
	}
	*I(p.Add(a, u(l0))) = w + 1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if u(a1+-4072) <= 4294963207 {
		goto S
	}
	au = at
	av = a1
T:
	a3 = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = av + a3
	C = au + av
	a4 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 1))) = b(a4)
	*I(p.Add(a, base.MemoryEA(m, v(u(C+20)), 0, 4))) = 15
	*I(p.Add(a, base.MemoryEA(m, v(u(C+a3)), 0, 4))) = 1492343
	a5 = C + a4
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4))) = 9696300
	a6 = C + 13
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 2))))
	b3 = b2&61440 | 1344
	*H(p.Add(a, u(a6))) = h(b3)
	n = a5
	goto c
f:
	Fn8613(m, c+52, l0, aK)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		f = e
		g = d
		goto a
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if bR != 0 {
		goto p
	}
	aW = *I(p.Add(a, v(u(l0))+336))
	bS = *I(p.Add(a, v(u(l0))+332))
	if aW != bS {
		goto U
	}
	*I(p.Add(a, v(u(c))+8)) = 1503667
	*I(p.Add(a, v(u(c))+4)) = 129
	*I(p.Add(a, u(c))) = 340370
	Fn8984(m, 196563, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		f = e
		g = d
		goto a
	}
	goto K
q:
	ap = 0
	goto G
V:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, 316464, 0, 1))))
	if bJ == y&255 {
		aR = aN
		am = aM
		goto W
	}
	T = aN
	ak = aM
X:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aO = bK ^ y&255*16843009
	aP = -2139062144
	if (16843008-aO|aO)&aP != aP {
		an = T
		ao = ak
		goto k
	}
	aQ = T + 4
	al = ak + -4
	if 3 < u(al) {
		T = aQ
		ak = al
		goto X
	}
	aR = aQ
	am = al
W:
	if am == 0 {
		goto q
	}
	an = aR
	ao = am
	goto k
D:
	aM = 4
	aN = 316464
	goto V
F:
	aT = aS + -1
	if aT != 0 {
		U = U + 1
		aS = aT
		goto E
	}
	goto q
H:
	V = *I(p.Add(a, v(u(l0))+12))
	bN = *I(p.Add(a, v(u(l0))+16))
	if V != bN {
		as = V
		goto Y
	}
	W = *I(p.Add(a, v(u(l0))+8))
	z = V - W
	aV = z << 1
	if W != Q {
		goto Z
	}
	X = Fn9055(m, aV)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		f = e
		g = d
		goto a
	}
	if X == 0 {
		goto g
	}
	if V == Q {
		goto r
	}
	if z == 0 {
		goto r
	}
	base.MemoryCopy(m, X, W, z)
r:
	*I(p.Add(a, v(u(l0))+8)) = X
	ar = X
aa:
	*I(p.Add(a, v(u(l0))+16)) = ar + z>>1<<2
	as = ar + z
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = aU
	*I(p.Add(a, v(u(l0))+12)) = as + 4
	goto B
Z:
	aq = Fn9061(m, W, aV)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		f = e
		g = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aq
	if aq == 0 {
		goto g
	}
	ar = aq
	goto aa
p:
	*I(p.Add(a, v(u(c))+48)) = 0
	Y = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, v(u(l0))+4))
	if Y == aX {
		goto e
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if bU != 81 {
		ab = Y
		a7 = aX
		goto o
	}
	aY = 1
	*I(p.Add(a, u(l0))) = Y + aY
	aZ = i(*B(p.Add(a, v(u(l0))+390)))
	*B(p.Add(a, v(u(l0))+390)) = b(aY)
	a0 = Fn8615(m, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto ab
	}
	goto P
U:
	*I(p.Add(a, v(u(l0))+336)) = aW + -4
	goto p
ab:
	bW = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))) = b(aZ)
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	f = e
	g = d
	goto a
S:
	A = Fn9055(m, 4096)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		f = L
		g = L
		goto a
	}
	if A == 0 {
		goto j
	}
	a2 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = a2
	*I(p.Add(a, u(A))) = at
	*I(p.Add(a, v(u(l0))+v(k[0]))) = A
	au = A
	av = a2
	goto T
Q:
	b4 = *I(p.Add(a, v(u(l0))+4))
	b5 = *I(p.Add(a, u(l0)))
	ab = b5
	a7 = b4
	goto o
O:
	ac = *I(p.Add(a, v(u(l0))+12))
	b8 = *I(p.Add(a, v(u(l0))+16))
	if ac != b8 {
		ay = ac
		goto ac
	}
	ad = *I(p.Add(a, v(u(l0))+8))
	D = ac - ad
	a9 = D << 1
	if ad != Q {
		goto ad
	}
	ae = Fn9055(m, a9)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		f = e
		g = d
		goto a
	}
	if ae == 0 {
		goto g
	}
	if ac == Q {
		goto s
	}
	if D == 0 {
		goto s
	}
	base.MemoryCopy(m, ae, ad, D)
s:
	*I(p.Add(a, v(u(l0))+8)) = ae
	ax = ae
ae:
	*I(p.Add(a, v(u(l0))+16)) = ax + D>>1<<2
	ay = ax + D
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = a8
	*I(p.Add(a, v(u(l0))+12)) = ay + 4
	cb = *I(p.Add(a, v(u(l0))+4))
	ba = *I(p.Add(a, u(l0)))
	if cb == ba {
		goto e
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	switch cc + -69 {
	case 0, 12:
		goto n
	default:
		goto e
	}
ad:
	aw = Fn9061(m, ad, a9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		f = e
		g = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aw
	if aw == 0 {
		goto g
	}
	ax = aw
	goto ae
N:
	ch = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 390, 1))) = b(bd)
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	f = e
	g = d
	goto a
L:
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if !(u(co+-48) <= 9) {
		G = r
		az = 0
		aA = 0
		goto m
	}
	F = r
af:
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if u(cp+-48) <= 9 {
		goto ag
	}
	bh = F
	bi = F
ah:
	G = bh
	az = bi - r
	aA = r
	goto m
ai:
	bh = ah
	bi = x
	goto ah
ag:
	ah = F + 1
	*I(p.Add(a, u(l0))) = ah
	if ah != x {
		F = ah
		goto af
	}
	goto ai
I:
	*I(p.Add(a, v(u(aB))+336)) = bj + bk<<2
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if bl == d+20 {
		goto aj
	}
	Fn9058(m, bl)
	a = m.M
aj:
	*I(p.Add(a, v(u(l0))+392)) = e
	n = l
	goto c
J:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	J = Fn9055(m, 4096)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto d
	}
	if J == 0 {
		goto j
	}
	bq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = bq
	*I(p.Add(a, u(J))) = aC
	*I(p.Add(a, v(u(l0))+v(k[0]))) = J
	aD = J
	aE = bq
	goto z
}
func Fn8687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, C, c, D, s, t, e, aa, ab, E, F, aI, ac, ad, f, w i
	var ae, aJ, aK, aL, G, af, J, K, aM, ag, aN, aO, ah, aP, ai, aQ i
	var L, aj, g, aR, ak, N, O, al, l, am, an, ao, aS, aT, aU, ap i
	var aV, P, aq, n, aW, ar, Q, R, as, x, aX, at, au, aY, aZ, o i
	var a0, T, a1, av, a2, U, aw, q, a3, ax, V, W, ay, y, a4, az i
	var aA, a5, a6, d, a7, X, aB, r, a8, aC, Y, Z, aD, z, a9, aE i
	var aF, ba, bb, aG, bc, A i
	var bd j
	_ = aI
	aH = m.G0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	if u(C-c) < 2 {
		goto d
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	s = 0
	t = 62
g:
	e = i(u(s+t) >> 1)
	aa = e << 3
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 9696640, 1))))
	if D <= ab {
		goto h
	}
	f = e + 1
	w = t
e:
	if w != f {
		s = f
		t = w
		goto g
	}
	ae = f << 3
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 9696640, 1))))
	if aJ != D&255 {
		goto f
	}
	A = ae + i(k[1])
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if aK != aL {
		goto f
	}
	*I(p.Add(a, u(l0))) = c + 2
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	if G != 8 {
		goto i
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 1))))
	J = 0
	*B(p.Add(a, v(u(l0))+388)) = b(J)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 389, 1))))
	aM = base.B2i32(l1 != J) | K
	*B(p.Add(a, v(u(l0))+389)) = b(aM)
	ag = Fn8594(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto j
	}
	if ag == 0 {
		aG = J
		goto k
	}
	if l1 == 0 {
		goto l
	}
	a7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(a7)
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if u(aB+-4072) <= 4294963207 {
		goto m
	}
	Y = X
	Z = aB
n:
	aD = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = Z + aD
	z = Y + Z
	a9 = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(z+12)), 0, 1))) = b(a9)
	*I(p.Add(a, base.MemoryEA(m, v(u(z+aD)), 0, 4))) = ag
	aE = z + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = 9702228
	aF = z + 13
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	bb = ba&61440 | 1344
	*H(p.Add(a, u(aF))) = h(bb)
	aG = aE
k:
	*B(p.Add(a, v(u(l0))+388)) = b(af)
	*B(p.Add(a, v(u(l0))+389)) = b(K)
	return aG
c:
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return d
d:
	o = 0
	if c == C {
		d = o
		goto a
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if a0 != 118 {
		d = o
		goto a
	}
	T = c + 1
	*I(p.Add(a, u(l0))) = T
	if C == T {
		d = o
		goto a
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if 9 < u((a1+-48)&255) {
		d = o
		goto a
	}
	*I(p.Add(a, u(l0))) = c + 2
	av = Fn8663(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if av == 0 {
		d = o
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if u(aw+-4072) <= 4294963207 {
		goto o
	}
	V = U
	W = aw
p:
	ay = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = W + ay
	y = V + W
	a4 = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 1))) = b(a4)
	*I(p.Add(a, base.MemoryEA(m, v(u(y+ay)), 0, 4))) = av
	az = y + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = 9702228
	aA = y + 13
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	a6 = a5&61440 | 1344
	*H(p.Add(a, u(aA))) = h(a6)
	d = az
	goto a
h:
	if ab != D {
		f = s
		w = e
		goto e
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+i(k[1]))), 1, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	aI = base.B2i32(base.I32_extend8_s(E) < base.I32_extend8_s(F))
	if base.I32_extend8_s(E) < base.I32_extend8_s(F) {
		goto q
	}
	ac = s
r:
	if base.I32_extend8_s(E) < base.I32_extend8_s(F) {
		goto s
	}
	ad = e
t:
	f = ac
	w = ad
	goto e
q:
	ac = e + 1
	goto r
s:
	ad = t
	goto t
f:
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if aU != 26988 {
		goto d
	}
	*I(p.Add(a, u(l0))) = c + 2
	ap = Fn8663(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if ap != 0 {
		goto u
	}
	return 0
i:
	ah = 0
	if 10 < u(G) {
		d = ah
		goto a
	}
	if G != 4 {
		goto v
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 3, 1))))
	if aP&1 == 0 {
		d = ah
		goto a
	}
v:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aQ = Fn9478(m, ai)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if u(aj+-4072) <= 4294963207 {
		goto w
	}
	N = L
	O = aj
x:
	al = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = O + al
	l = N + O
	am = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 1))) = b(am)
	*I(p.Add(a, base.MemoryEA(m, v(u(l+20)), 0, 4))) = aQ
	*I(p.Add(a, base.MemoryEA(m, v(u(l+al)), 0, 4))) = ai
	an = l + am
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = 9696300
	ao = l + 13
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 2))))
	aT = aS&61440 | 1344
	*H(p.Add(a, u(ao))) = h(aT)
	return an
j:
	aO = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = aH
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 1))) = b(af)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 389, 1))) = b(K)
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
b:
	return 0
w:
	g = Fn9055(m, 4096)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	ak = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = ak
	*I(p.Add(a, u(g))) = L
	*I(p.Add(a, v(u(l0))+v(k[0]))) = g
	N = g
	O = ak
	goto x
u:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if u(aq+-4072) <= 4294963207 {
		goto y
	}
	Q = P
	R = aq
z:
	as = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = R + as
	x = Q + R
	aX = 20
	*B(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 1))) = b(aX)
	*I(p.Add(a, base.MemoryEA(m, v(u(x+as)), 0, 4))) = ap
	at = x + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = 9702348
	au = x + 13
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 2))))
	aZ = aY&61440 | 1344
	*H(p.Add(a, u(au))) = h(aZ)
	return at
y:
	n = Fn9055(m, 4096)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if n == 0 {
		goto c
	}
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = ar
	*I(p.Add(a, u(n))) = P
	*I(p.Add(a, v(u(l0))+v(k[0]))) = n
	Q = n
	R = ar
	goto z
o:
	q = Fn9055(m, 4096)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if q == 0 {
		goto c
	}
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = ax
	*I(p.Add(a, u(q))) = U
	*I(p.Add(a, v(u(l0))+v(k[0]))) = q
	V = q
	W = ax
	goto p
m:
	r = Fn9055(m, 4096)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if r == 0 {
		goto c
	}
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aC
	*I(p.Add(a, u(r))) = X
	*I(p.Add(a, v(u(l0))+v(k[0]))) = r
	Y = r
	Z = aC
	goto n
}
func Fn8703(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, ap, f, d, D, aq, E, r, ar, V, g, s, W, X, F, t i
	var w, l, Y, Z, G, K, as, aa, ab, x, n, o, ac, at, au, av i
	var aw, ad, ax, ay, y, az, ae, L, aA, af, ag, ah, ai, z, N, O i
	var aj, aB, P, Q, R, ak, q, aC, al, T, U, am, e, aD, an, ao i
	var aE, aF, c, aG, aH, A i
	var aI j
	_ = as
	C = 0
	ap = m.G0
	f = ap - 16
	m.G0 = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == D {
		c = C
		goto a
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aq != 102 {
		c = C
		goto a
	}
	E = d + 1
	*I(p.Add(a, u(l0))) = E
	if D == E {
		c = C
		goto a
	}
	r = 0
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	switch ar + -76 {
	case 0:
		goto i
	default:
		c = r
	case 6:
		goto j
	case 32:
		goto k
	case 38:
		g = r
		s = r
		goto c
	}
a:
	m.G0 = f + 16
	return c
l:
	Fn8954(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = 1491922
	*I(p.Add(a, v(u(f))+4)) = 3009
	*I(p.Add(a, u(f))) = 340370
	Fn8984(m, 196563, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = 2
	X = d + W
	*I(p.Add(a, u(l0))) = X
	if u(D-X) < u(W) {
		c = r
		goto a
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	t = 62
	w = 0
m:
	l = i(u(w+t) >> 1)
	Y = l << 3
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 9696640, 1))))
	if F <= Z {
		goto n
	}
	x = t
	n = l + 1
e:
	if x != n {
		t = x
		w = n
		goto m
	}
	o = 0
	ac = n << 3
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 9696640, 1))))
	if at != F&255 {
		c = o
		goto a
	}
	A = ac + i(k[1])
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	if au != av {
		c = o
		goto a
	}
	*I(p.Add(a, u(l0))) = d + 4
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	switch aw + -2 {
	case 0:
		goto f
	default:
		c = o
		goto a
	case 2:
		goto o
	}
k:
	g = 1
	s = 0
	goto c
j:
	g = 0
	s = 1
	goto c
i:
	V = 1
	g = V
	s = V
	goto c
n:
	if Z != F {
		x = l
		n = w
		goto e
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+i(k[1]))), 1, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	as = base.B2i32(base.I32_extend8_s(G) < base.I32_extend8_s(K))
	if base.I32_extend8_s(G) < base.I32_extend8_s(K) {
		goto p
	}
	aa = w
q:
	if base.I32_extend8_s(G) < base.I32_extend8_s(K) {
		goto r
	}
	ab = l
s:
	x = ab
	n = aa
	goto e
p:
	aa = l + 1
	goto q
r:
	ab = t
	goto s
f:
	y = Fn8615(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if y == 0 {
		c = o
		goto a
	}
	ae = 0
	if s == ae {
		ah = y
		ai = ae
		goto g
	}
	L = Fn8615(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if L != 0 {
		goto t
	}
	c = 0
	goto a
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	ax = Fn9478(m, ad)
	a = m.M
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+ax+-1)), 0, 1))))
	if ay != 42 {
		c = o
		goto a
	}
	goto f
b:
	return 0
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	N = Fn9478(m, z)
	a = m.M
	if u(N) < 8 {
		goto d
	}
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	if aI != 8245937404618567791 {
		goto d
	}
	O = z + 8
	aj = N + -8
	if aj != 0 {
		goto u
	}
	P = O
	Q = 0
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if u(ak+-4056) <= 4294963207 {
		goto v
	}
	T = ak
	U = R
w:
	am = 32
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = T + am
	e = U + T
	aD = 71
	*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 1))) = b(aD)
	*B(p.Add(a, base.MemoryEA(m, v(u(e+am)), 0, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = ah
	an = e + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = 9700428
	ao = e + 13
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 2))))
	aF = aE&61440 | 1344
	*H(p.Add(a, u(ao))) = h(aF)
	c = an
	goto a
t:
	if g != 0 {
		goto x
	}
	af = L
y:
	if g != 0 {
		goto z
	}
	ag = y
A:
	ah = ag
	ai = af
	goto g
x:
	af = y
	goto y
z:
	ag = L
	goto A
u:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aB != 32 {
		P = O
		Q = aj
		goto h
	}
	P = z + 9
	Q = N + -9
	goto h
v:
	q = Fn9055(m, 4096)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if q == 0 {
		goto l
	}
	al = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = al
	*I(p.Add(a, u(q))) = R
	*I(p.Add(a, v(u(l0))+v(k[0]))) = q
	T = al
	U = q
	goto w
}
func Fn8704(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, d, ac, D, E, F, ad, G, ae, o, J, j, af, K, q, r i
	var e, ag, ah, L, N, ai, aj, O, P, ak, Q, al, s, R, l, am i
	var S, t, w, f, an, ao, T, U, ap, aq, ar, as, x, V, at, W i
	var au, X, av, y, Y, n, aw, Z, z, A, g, ax, aa, ab, ay, az i
	var c, aA i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if C == d {
		goto c
	}
	if u(C-d) < 2 {
		goto c
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if ac&255 != 100 {
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	switch D + -105 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto c
	case 15:
		goto f
	default:
	}
	if D == 88 {
		goto g
	}
c:
	ar = Fn8615(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
b:
	return c
d:
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, u(l0))) = d + 2
	x = 0
	V = Fn8615(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if V == 0 {
		c = x
		goto b
	}
	W = Fn8615(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if W == 0 {
		c = x
		goto b
	}
	X = Fn8704(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if X == 0 {
		c = x
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if u(Y+-4056) <= 4294963207 {
		goto h
	}
	z = y
	A = Y
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = A + 32
	g = z + A
	ax = 82
	*B(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 1))) = b(ax)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = V
	aa = g + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 9700760
	ab = g + 13
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	az = ay&61440 | 1344
	*H(p.Add(a, u(ab))) = h(az)
	return aa
f:
	*I(p.Add(a, u(l0))) = d + 2
	O = 0
	P = Fn8615(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if P == 0 {
		c = O
		goto b
	}
	Q = Fn8704(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if Q == 0 {
		c = O
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if u(R+-4056) <= 4294963207 {
		goto j
	}
	t = s
	w = R
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = w + 32
	f = t + w
	an = 81
	*B(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 1))) = b(an)
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 1))) = b(ao)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4))) = P
	T = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 9700652
	U = f + 13
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	aq = ap&61440 | 1344
	*H(p.Add(a, u(U))) = h(aq)
	return T
e:
	*I(p.Add(a, u(l0))) = d + 2
	E = 0
	F = Fn8663(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if F == 0 {
		c = E
		goto b
	}
	G = Fn8704(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if G == 0 {
		c = E
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if u(J+-4056) <= 4294963207 {
		goto l
	}
	q = o
	r = J
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = r + 32
	e = q + r
	ag = 81
	*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 1))) = b(ag)
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 1))) = b(ah)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = F
	L = e + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9700652
	N = e + 13
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))))
	aj = ai&61440 | 1344
	*H(p.Add(a, u(N))) = h(aj)
	return L
a:
	return 0
l:
	j = Fn9055(m, 4096)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = K
	*I(p.Add(a, u(j))) = o
	*I(p.Add(a, v(u(l0))+v(k[0]))) = j
	q = j
	r = K
	goto m
j:
	l = Fn9055(m, 4096)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = S
	*I(p.Add(a, u(l))) = s
	*I(p.Add(a, v(u(l0))+v(k[0]))) = l
	t = l
	w = S
	goto k
h:
	n = Fn9055(m, 4096)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = Z
	*I(p.Add(a, u(n))) = y
	*I(p.Add(a, v(u(l0))+v(k[0]))) = n
	z = n
	A = Z
	goto i
}
func Fn8706(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, N, x, O, c, f, P, y, e, z, Q, g, R, n, A i
	var C, D, E, o, F, T, q, G, j, U, J, r, s, d, V, K i
	var L, W, X, l, Y i
	t = 0
	w = Fn8594(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if w == 0 {
		l = t
		goto b
	}
	x = Fn8615(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x == 0 {
		l = t
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == f {
		e = c
		goto c
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if P != 110 {
		e = c
		goto c
	}
	y = c + 1
	*I(p.Add(a, u(l0))) = y
	e = y
c:
	z = 0
	if f == e {
		goto d
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 9 < u(Q+-48) {
		goto d
	}
	g = e
e:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u(R+-48) <= 9 {
		goto f
	}
	A = g
	C = g
g:
	E = c
	o = A
	F = C - c
h:
	if o == f {
		l = z
		goto b
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if T != 69 {
		l = z
		goto b
	}
	*I(p.Add(a, u(l0))) = o + 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if u(G+-4056) <= 4294963207 {
		goto i
	}
	r = q
	s = G
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = s + 32
	d = r + s
	V = 69
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(V)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = w
	K = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9700984
	L = d + 13
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	X = W&61440 | 1346
	*H(p.Add(a, u(L))) = h(X)
	l = K
b:
	return l
k:
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	D = 0
	E = D
	o = e
	F = D
	goto h
l:
	A = n
	C = f
	goto g
f:
	n = g + 1
	*I(p.Add(a, u(l0))) = n
	if n != f {
		g = n
		goto e
	}
	goto l
i:
	j = Fn9055(m, 4096)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j == 0 {
		goto k
	}
	J = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = J
	*I(p.Add(a, u(j))) = q
	*I(p.Add(a, v(u(l0))+v(k[0]))) = j
	r = j
	s = J
	goto j
}
func Fn8708(m *base.Module, l0 int32) int32 {
	a := m.M
	var aZ, d, N, l, a0, ak, al, am, a1, a2, an, z, a3, ao, a4, A i
	var a5, C, n, ap, D, a6, O, a7, P, Q, a8, a9, ba, bb, bc, bd i
	var be, bf, aq, ar, as, R, at, au, av, bg, bh, e, bi, aw, bj, ax i
	var o, ay, bk, az, aA, q, S, bl, aB, aC, bm, T, U, aD, r, bn i
	var aE, V, W, f, bo, aF, aG, bp, bq, br, aH, bs, X, aI, s, bt i
	var aJ, Y, Z, aK, E, bu, aL, aM, bv, bw, bx, aN, by, aa, aO, t i
	var bz, aP, ab, ac, aQ, F, bA, aR, aS, bB, bC, ad, G, bD, K, w i
	var aT, L, bE, ae, bF, af, ag, x, aU, bG, bH, bI, ah, aV, y, bJ i
	var aW, ai, aj, g, bK, aX, aY, bL, bM, c, bN, bO i
	var bP j
	aZ = m.G0
	d = aZ - 16
	m.G0 = d
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, u(l0)))
	if 2 <= u(N-l) {
		goto k
	}
	c = 0
b:
	m.G0 = d + 16
	return c
c:
	Fn8954(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9185(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if a0 != 20850 {
		goto l
	}
	ak = 2
	al = l + ak
	*I(p.Add(a, u(l0))) = al
	am = l0 + 20
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a2 = *I(p.Add(a, v(u(l0))+8))
	an = N
	z = al
m:
	if z == an {
		goto n
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if a3 == 95 {
		goto o
	}
n:
	ao = Fn8594(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ao == 0 {
		c = 0
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+12))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if A != a5 {
		Q = A
		goto p
	}
	C = *I(p.Add(a, v(u(l0))+8))
	n = A - C
	ap = n << 1
	if C != am {
		goto q
	}
	D = Fn9055(m, ap)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	if A == am {
		goto f
	}
	if n == 0 {
		goto f
	}
	base.MemoryCopy(m, D, C, n)
f:
	*I(p.Add(a, v(u(l0))+8)) = D
	P = D
r:
	*I(p.Add(a, v(u(l0))+16)) = P + n>>1<<2
	Q = P + n
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ao
	*I(p.Add(a, v(u(l0))+12)) = Q + 4
	a8 = *I(p.Add(a, v(u(l0))+4))
	a9 = *I(p.Add(a, u(l0)))
	an = a8
	z = a9
	goto m
g:
	if R != as {
		goto s
	}
	c = 0
	goto b
l:
	bf = i(*H(p.Add(a, u(l))))
	if bf == 29042 {
		goto t
	}
	c = 0
	goto b
o:
	*I(p.Add(a, u(l0))) = z + 1
	Fn8613(m, d+8, l0, (a1-a2)>>(uint(ak)%32))
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
		bc = *I(p.Add(a, v(u(d))+8))
		bd = *I(p.Add(a, v(u(l0))+4))
		be = *I(p.Add(a, u(l0)))
		as = bd
		R = be
		at = bb
		au = bc
		goto g
	}
a:
	return 0
q:
	O = Fn9061(m, C, ap)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = O
	if O == 0 {
		goto d
	}
	P = O
	goto r
t:
	aq = l + 2
	*I(p.Add(a, u(l0))) = aq
	ar = 0
	as = N
	R = aq
	at = ar
	au = ar
	goto g
s:
	av = l0 + 20
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bh = *I(p.Add(a, v(u(l0))+8))
	e = R
u:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bi != 88 {
		goto v
	}
	*I(p.Add(a, u(l0))) = e + 1
	aw = Fn8615(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aw != 0 {
		goto w
	}
	c = 0
	goto b
x:
	*I(p.Add(a, u(l0))) = x + 1
	Fn8613(m, d+8, l0, (bg-bh)>>2)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+v(k[0])))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if u(aV+-4056) <= 4294963207 {
		goto y
	}
	ai = aV
	aj = ah
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = ai + 32
	g = aj + ai
	bK = 83
	*B(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 1))) = b(bK)
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = bP
	*I(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 4))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = au
	aX = g + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = 9701452
	aY = g + 13
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))))
	bM = bL&61440 | 1344
	*H(p.Add(a, u(aY))) = h(bM)
	c = aX
	goto b
A:
	c = 0
	goto b
e:
	G = *I(p.Add(a, v(u(l0))+12))
	bD = *I(p.Add(a, v(u(l0))+16))
	if G != bD {
		ag = G
		goto B
	}
	K = *I(p.Add(a, v(u(l0))+8))
	w = G - K
	aT = w << 1
	if K != av {
		goto C
	}
	L = Fn9055(m, aT)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	if G == av {
		goto h
	}
	if w == 0 {
		goto h
	}
	base.MemoryCopy(m, L, K, w)
h:
	*I(p.Add(a, v(u(l0))+8)) = L
	af = L
D:
	*I(p.Add(a, v(u(l0))+16)) = af + w>>1<<2
	ag = af + w
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = ad
	*I(p.Add(a, v(u(l0))+12)) = ag + 4
	x = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, v(u(l0))+4))
	bG = base.B2i32(x == aU)
	if x == aU {
		goto E
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if bH == 69 {
		goto x
	}
E:
	if bG == 0 {
		e = x
		goto u
	}
	goto A
v:
	br = i(*B(p.Add(a, u(e))))
	if br != 84 {
		goto F
	}
	*I(p.Add(a, u(l0))) = e + 1
	aH = Fn8594(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aH != 0 {
		goto G
	}
	c = 0
	goto b
w:
	ax = 0
	o = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, v(u(l0))+4))
	if o != ay {
		goto H
	}
	q = o
	S = 0
i:
	if q == ay {
		T = ax
		goto j
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if bl != 82 {
		T = ax
		goto j
	}
	*I(p.Add(a, u(l0))) = q + 1
	aB = 0
	aC = Fn8607(m, l0, aB)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if aC == 0 {
		c = aB
		goto b
	}
	T = aC
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if u(aD+-4056) <= 4294963207 {
		goto I
	}
	V = aD
	W = U
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = V + 32
	f = W + V
	bo = 84
	*B(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 1))) = b(bo)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4))) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 1))) = b(S)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4))) = aw
	aF = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 9701112
	aG = f + 13
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	bq = bp&61440 | 1344
	*H(p.Add(a, u(aG))) = h(bq)
	ad = aF
	goto e
H:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if bk != 78 {
		q = o
		S = 0
		goto i
	}
	az = 1
	aA = o + az
	*I(p.Add(a, u(l0))) = aA
	q = aA
	S = az
	goto i
I:
	r = Fn9055(m, 4096)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aE
	*I(p.Add(a, u(r))) = U
	*I(p.Add(a, v(u(l0))+v(k[0]))) = r
	V = aE
	W = r
	goto J
F:
	bx = i(*B(p.Add(a, u(e))))
	if bx == 81 {
		goto K
	}
	c = 0
	goto b
G:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if u(aI+-4072) <= 4294963207 {
		goto L
	}
	Y = aI
	Z = X
M:
	aK = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = Y + aK
	E = Z + Y
	bu = 85
	*B(p.Add(a, base.MemoryEA(m, v(u(E+12)), 0, 1))) = b(bu)
	*I(p.Add(a, base.MemoryEA(m, v(u(E+aK)), 0, 4))) = aH
	aL = E + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = 9701224
	aM = E + 13
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	bw = bv&61440 | 1344
	*H(p.Add(a, u(aM))) = h(bw)
	ad = aL
	goto e
L:
	s = Fn9055(m, 4096)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	aJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = aJ
	*I(p.Add(a, u(s))) = X
	*I(p.Add(a, v(u(l0))+v(k[0]))) = s
	Y = aJ
	Z = s
	goto M
K:
	*I(p.Add(a, u(l0))) = e + 1
	aN = Fn8615(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aN == 0 {
		c = 0
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if u(aO+-4072) <= 4294963207 {
		goto N
	}
	ab = aO
	ac = aa
O:
	aQ = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = ab + aQ
	F = ac + ab
	bA = 86
	*B(p.Add(a, base.MemoryEA(m, v(u(F+12)), 0, 1))) = b(bA)
	*I(p.Add(a, base.MemoryEA(m, v(u(F+aQ)), 0, 4))) = aN
	aR = F + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = 9701336
	aS = F + 13
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 2))))
	bC = bB&61440 | 1344
	*H(p.Add(a, u(aS))) = h(bC)
	ad = aR
	goto e
N:
	t = Fn9055(m, 4096)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = aP
	*I(p.Add(a, u(t))) = aa
	*I(p.Add(a, v(u(l0))+v(k[0]))) = t
	ab = aP
	ac = t
	goto O
C:
	ae = Fn9061(m, K, aT)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = ae
	if ae == 0 {
		goto d
	}
	af = ae
	goto D
y:
	y = Fn9055(m, 4096)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	aW = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = aW
	*I(p.Add(a, u(y))) = ah
	*I(p.Add(a, v(u(l0))+v(k[0]))) = y
	ai = aW
	aj = y
	goto z
}
func Fn8709(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, aC, z, ad, aD, ae, aE, d, e, aF, af, f, ag, aG, o, aH i
	var A, ah, ai, K, q, L, aI, aJ, aj, C, r, aK, g, ak, aL, D i
	var aM, N, al, O, P, Q, am, s, aN, an, R, T, ao, t, ap, aO i
	var aP, aq, ar, E, aQ, F, w, as, G, aR, U, aS, V, W, at, au i
	var l, X, av, aT, aw, ax, x, Y, aU, aV, Z, ay, y, aW, az, aa i
	var ab, c, aX, aA, aB, aY, aZ, n, a0, a1 i
	var a2 j
	ac = 0
	aC = m.G0
	z = aC - 16
	m.G0 = z
	ad = Fn8594(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if ad == 0 {
		n = ac
		goto b
	}
	ae = Fn8615(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if ae == 0 {
		n = ac
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		f = d
		goto c
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aF != 110 {
		f = d
		goto c
	}
	af = d + 1
	*I(p.Add(a, u(l0))) = af
	f = af
c:
	ag = 0
	if e != f {
		goto k
	}
	K = 0
	q = f
	L = ag
d:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q == e {
		l = q
		X = e
		goto e
	}
	aj = l0 + 20
	C = q
	r = e
l:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aK != 95 {
		l = C
		X = r
		goto e
	}
	g = C + 1
	*I(p.Add(a, u(l0))) = g
	ak = 0
	if r != g {
		goto m
	}
	O = ak
	P = 0
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if u(am+-4072) <= 4294963207 {
		goto n
	}
	R = Q
	T = am
o:
	ao = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = T + ao
	t = R + T
	*I(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(t+ao)), 0, 4))) = O
	ap = t + 13
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	aP = aO&61440 | 1344
	*H(p.Add(a, u(ap))) = h(aP)
	aq = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 1))) = b(aq)
	ar = t + aq
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = 9696300
	E = *I(p.Add(a, v(u(l0))+12))
	aQ = *I(p.Add(a, v(u(l0))+16))
	if E != aQ {
		W = E
		goto p
	}
	F = *I(p.Add(a, v(u(l0))+8))
	w = E - F
	as = w << 1
	if F != aj {
		goto q
	}
	G = Fn9055(m, as)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if G == 0 {
		goto g
	}
	if E == aj {
		goto h
	}
	if w == 0 {
		goto h
	}
	base.MemoryCopy(m, G, F, w)
h:
	*I(p.Add(a, v(u(l0))+8)) = G
	V = G
r:
	*I(p.Add(a, v(u(l0))+16)) = V + w>>1<<2
	W = V + w
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = ar
	*I(p.Add(a, v(u(l0))+12)) = W + 4
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, v(u(l0))+4))
	if at != au {
		C = at
		r = au
		goto l
	}
	n = 0
b:
	m.G0 = z + 16
	return n
g:
	Fn9185(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8954(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if !(u(aG+-48) <= 9) {
		K = 0
		q = f
		L = ag
		goto d
	}
	o = f
s:
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if u(aH+-48) <= 9 {
		goto t
	}
	ah = o
	ai = o
u:
	K = d
	q = ai
	L = ah - d
	goto d
v:
	ah = e
	ai = A
	goto u
t:
	A = o + 1
	*I(p.Add(a, u(l0))) = A
	if A != e {
		o = A
		goto s
	}
	goto v
e:
	av = 0
	if l != X {
		goto w
	}
	x = l
	Y = 0
j:
	if x == X {
		n = av
		goto b
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aU != 69 {
		n = av
		goto b
	}
	*I(p.Add(a, u(l0))) = x + 1
	Fn8613(m, z+8, l0, (aJ-aI)>>2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if u(ay+-4040) <= 4294963207 {
		goto x
	}
	aa = Z
	ab = ay
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = ab + 48
	c = aa + ab
	aX = 59
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(aX)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(Y)
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = a2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ad
	aA = c + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = 9701564
	aB = c + 13
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	aZ = aY&61440 | 1344
	*H(p.Add(a, u(aB))) = h(aZ)
	n = aA
	goto b
m:
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 9 < u(aL+-48) {
		O = ak
		P = 0
		goto f
	}
	D = g
z:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if 9 < u(aM+-48) {
		al = D
		goto A
	}
	N = D + 1
	*I(p.Add(a, u(l0))) = N
	if N != r {
		D = N
		goto z
	}
	al = r
A:
	O = g
	P = al - g
	goto f
n:
	s = Fn9055(m, 4096)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = an
	*I(p.Add(a, u(s))) = Q
	*I(p.Add(a, v(u(l0))+v(k[0]))) = s
	R = s
	T = an
	goto o
q:
	U = Fn9061(m, F, as)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = U
	if U == 0 {
		goto g
	}
	V = U
	goto r
w:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aT != 112 {
		x = l
		Y = 0
		goto j
	}
	aw = 1
	ax = l + aw
	*I(p.Add(a, u(l0))) = ax
	x = ax
	Y = aw
	goto j
x:
	y = Fn9055(m, 4096)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = az
	*I(p.Add(a, u(y))) = Z
	*I(p.Add(a, v(u(l0))+v(k[0]))) = y
	aa = y
	ab = az
	goto y
}
func Fn8716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, d, at, K, L, au, av, aw, ax, ay, az, z, bp, bq, aA, br i
	var aB, aC, bs, N, aD, e, bt, aE, O, P, aF, f, bu, aG, aH, bv i
	var bw, Q, R, T, bx, by, aI, bz, U, aJ, g, bA, aK, V, W, aL i
	var j, bB, aM, aN, bC, bD, aO, bE, X, aP, l, bF, aQ, Y, Z, aR i
	var n, bG, aS, aT, bH, bI, bJ, A, bK, aa, aU, o, bL, aV, ab, ac i
	var aW, C, bM, aX, aY, bN, bO, ad, bP, aZ, bQ, ae, D, af, a0, q i
	var bR, a1, ag, ah, a2, r, bS, a3, a4, bT, bU, ai, a5, s, bV, a6 i
	var aj, ak, a7, E, bW, a8, a9, bX, bY, F, al, bZ, b0, ba, b1, G i
	var b2, b3, bb, b4, bc, bd, b5, am, be, t, b6, bf, an, ao, bg, w i
	var b7, bh, bi, b8, b9, J, bj, ca, ap, bk, x, cb, bl, aq, ar, bm i
	var y, cc, bn, bo, cd, ce, c, cf i
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	at = as - d
	if u(at) < 3 {
		goto k
	}
	K = d
	L = 841999
	au = 3
l:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if av != aw {
		goto m
	}
	ax = 1
	ay = au + -1
	if ay != 0 {
		K = K + ax
		L = L + ax
		au = ay
		goto l
	}
	az = 0
n:
	if az != 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = d + 3
	z = Fn8726(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if z != 0 {
		goto o
	}
	return 0
b:
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return c
p:
	ad = d + 2
	*I(p.Add(a, u(l0))) = ad
	if as == ad {
		goto f
	}
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if 9 < u(bP+-48) {
		goto f
	}
	aZ = Fn8727(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aZ != 0 {
		goto q
	}
	return 0
g:
	A = Fn8728(m, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if l1 == 0 {
		c = A
		goto c
	}
	if A == 0 {
		c = A
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if u(aU+-4072) <= 4294963207 {
		goto r
	}
	ab = aU
	ac = aa
s:
	aW = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = ab + aW
	C = ac + ab
	bM = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 1))) = b(bM)
	*I(p.Add(a, base.MemoryEA(m, v(u(C+aW)), 0, 4))) = A
	aX = C + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = 9702460
	aY = C + 13
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))))
	bO = bN&61440 | 1344
	*H(p.Add(a, u(aY))) = h(bO)
	return aX
e:
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if bJ == 29299 {
		goto p
	}
	goto g
k:
	if at != 2 {
		goto g
	}
	goto e
m:
	az = av - aw
	goto n
o:
	bq = *I(p.Add(a, v(u(l0))+4))
	aA = *I(p.Add(a, u(l0)))
	if bq == aA {
		Q = z
		goto h
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if br != 73 {
		Q = z
		goto h
	}
	aB = 0
	aC = Fn8646(m, l0, aB)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aC == 0 {
		c = aB
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if u(aD+-4072) <= 4294963207 {
		goto t
	}
	O = N
	P = aD
u:
	aF = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = P + aF
	f = O + P
	bu = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 1))) = b(bu)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = aC
	*I(p.Add(a, base.MemoryEA(m, v(u(f+aF)), 0, 4))) = z
	aG = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = 9703828
	aH = f + 13
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))))
	bw = bv&61440 | 1344
	*H(p.Add(a, u(aH))) = h(bw)
	Q = aG
h:
	R = Q
v:
	T = *I(p.Add(a, u(l0)))
	bx = *I(p.Add(a, v(u(l0))+4))
	if T == bx {
		goto w
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if by == 69 {
		goto x
	}
w:
	aI = Fn8727(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aI != 0 {
		goto y
	}
	return 0
a:
	return 0
t:
	e = Fn9055(m, 4096)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = aE
	*I(p.Add(a, u(e))) = N
	*I(p.Add(a, v(u(l0))+v(k[0]))) = e
	O = e
	P = aE
	goto u
x:
	*I(p.Add(a, u(l0))) = T + 1
	aO = Fn8728(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aO == 0 {
		c = 0
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if u(aP+-4072) <= 4294963207 {
		goto z
	}
	Y = X
	Z = aP
A:
	aR = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = Z + aR
	n = Y + Z
	bG = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 1))) = b(bG)
	*I(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 4))) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(n+aR)), 0, 4))) = R
	aS = n + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = 9702012
	aT = n + 13
	bH = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))))
	bI = bH&61440 | 1344
	*H(p.Add(a, u(aT))) = h(bI)
	return aS
y:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if u(aJ+-4072) <= 4294963207 {
		goto B
	}
	V = U
	W = aJ
C:
	aL = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = W + aL
	j = V + W
	bB = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 1))) = b(bB)
	*I(p.Add(a, base.MemoryEA(m, v(u(j+20)), 0, 4))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(j+aL)), 0, 4))) = R
	aM = j + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = 9702012
	aN = j + 13
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 2))))
	bD = bC&61440 | 1344
	*H(p.Add(a, u(aN))) = h(bD)
	R = aM
	goto v
B:
	g = Fn9055(m, 4096)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	aK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = aK
	*I(p.Add(a, u(g))) = U
	*I(p.Add(a, v(u(l0))+v(k[0]))) = g
	V = g
	W = aK
	goto C
z:
	l = Fn9055(m, 4096)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	aQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = aQ
	*I(p.Add(a, u(l))) = X
	*I(p.Add(a, v(u(l0))+v(k[0]))) = l
	Y = l
	Z = aQ
	goto A
r:
	o = Fn9055(m, 4096)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	aV = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aV
	*I(p.Add(a, u(o))) = aa
	*I(p.Add(a, v(u(l0))+v(k[0]))) = o
	ab = aV
	ac = o
	goto s
d:
	bj = Fn8728(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if bj != 0 {
		goto D
	}
	return 0
f:
	G = Fn8726(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if G != 0 {
		goto E
	}
	return 0
q:
	ae = 0
	D = aZ
F:
	if ae == 0 {
		goto G
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if u(a0+-4072) <= 4294963207 {
		goto H
	}
	ag = a0
	ah = af
I:
	a2 = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = ag + a2
	r = ah + ag
	bS = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 1))) = b(bS)
	*I(p.Add(a, base.MemoryEA(m, v(u(r+20)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(r+a2)), 0, 4))) = ae
	a3 = r + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4))) = 9702012
	a4 = r + 13
	bT = i(*H(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 2))))
	bU = bT&61440 | 1344
	*H(p.Add(a, u(a4))) = h(bU)
	F = a3
i:
	al = *I(p.Add(a, u(l0)))
	bZ = *I(p.Add(a, v(u(l0))+4))
	if al == bZ {
		goto j
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if b0 != 69 {
		goto j
	}
	*I(p.Add(a, u(l0))) = al + 1
	J = F
	goto d
G:
	if l1 != 0 {
		goto J
	}
	F = D
	goto i
H:
	q = Fn9055(m, 4096)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	a1 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = a1
	*I(p.Add(a, u(q))) = af
	*I(p.Add(a, v(u(l0))+v(k[0]))) = q
	ag = a1
	ah = q
	goto I
J:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if u(a5+-4072) <= 4294963207 {
		goto K
	}
	aj = ai
	ak = a5
L:
	a7 = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = ak + a7
	E = aj + ak
	bW = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(E+12)), 0, 1))) = b(bW)
	*I(p.Add(a, base.MemoryEA(m, v(u(E+a7)), 0, 4))) = D
	a8 = E + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4))) = 9702460
	a9 = E + 13
	bX = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 2))))
	bY = bX&61440 | 1344
	*H(p.Add(a, u(a9))) = h(bY)
	F = a8
	goto i
K:
	s = Fn9055(m, 4096)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	a6 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = a6
	*I(p.Add(a, u(s))) = ai
	*I(p.Add(a, v(u(l0))+v(k[0]))) = s
	aj = s
	ak = a6
	goto L
j:
	ba = Fn8727(m, l0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if ba != 0 {
		ae = F
		D = ba
		goto F
	}
	c = 0
	goto c
E:
	b3 = *I(p.Add(a, v(u(l0))+4))
	bb = *I(p.Add(a, u(l0)))
	if b3 == bb {
		J = G
		goto d
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	if b4 != 73 {
		J = G
		goto d
	}
	bc = 0
	bd = Fn8646(m, l0, bc)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if bd == 0 {
		c = bc
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if u(be+-4072) <= 4294963207 {
		goto M
	}
	an = be
	ao = am
N:
	bg = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = an + bg
	w = ao + an
	b7 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 1))) = b(b7)
	*I(p.Add(a, base.MemoryEA(m, v(u(w+20)), 0, 4))) = bd
	*I(p.Add(a, base.MemoryEA(m, v(u(w+bg)), 0, 4))) = G
	bh = w + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4))) = 9703828
	bi = w + 13
	b8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 2))))
	b9 = b8&61440 | 1344
	*H(p.Add(a, u(bi))) = h(b9)
	J = bh
	goto d
M:
	t = Fn9055(m, 4096)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	bf = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = bf
	*I(p.Add(a, u(t))) = am
	*I(p.Add(a, v(u(l0))+v(k[0]))) = t
	an = bf
	ao = t
	goto N
D:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if u(bk+-4072) <= 4294963207 {
		goto O
	}
	aq = bk
	ar = ap
P:
	bm = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = aq + bm
	y = ar + aq
	cc = 23
	*B(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 1))) = b(cc)
	*I(p.Add(a, base.MemoryEA(m, v(u(y+20)), 0, 4))) = bj
	*I(p.Add(a, base.MemoryEA(m, v(u(y+bm)), 0, 4))) = J
	bn = y + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4))) = 9702012
	bo = y + 13
	cd = i(*H(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 2))))
	ce = cd&61440 | 1344
	*H(p.Add(a, u(bo))) = h(ce)
	c = bn
	goto c
O:
	x = Fn9055(m, 4096)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	bl = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = bl
	*I(p.Add(a, u(x))) = ap
	*I(p.Add(a, v(u(l0))+v(k[0]))) = x
	aq = bl
	ar = x
	goto P
}
func Fn8726(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, w, C, k, D, e, E, f, b, x, y, g, F, l, G, n i
	var o, q, H, h, J, c, d, z, j, K, r, L, s, t, N, O i
	var P i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, u(l0)))
	if A == w {
		goto e
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	switch C + -68 {
	case 0:
		goto f
	default:
	case 16:
		goto g
	}
e:
	N = Fn8657(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
b:
	Fn9185(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = Fn8638(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		goto h
	}
	return 0
g:
	k = Fn8644(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if e != E {
		o = e
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+148))
	b = e - f
	x = b << 1
	y = l0 + 160
	if f != y {
		goto j
	}
	g = Fn9055(m, x)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	if e == y {
		goto c
	}
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, g, f, b)
c:
	*I(p.Add(a, v(u(l0))+148)) = g
	n = g
k:
	*I(p.Add(a, v(u(l0))+156)) = n + b>>1<<2
	o = n + b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = k
	*I(p.Add(a, v(u(l0))+152)) = o + 4
	return k
a:
	return 0
j:
	l = Fn9061(m, f, x)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+148)) = l
	if l == 0 {
		goto b
	}
	n = l
	goto k
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if h != J {
		t = h
		goto l
	}
	c = *I(p.Add(a, v(u(l0))+148))
	d = h - c
	z = d << 1
	if c != l0+160 {
		goto m
	}
	j = Fn9055(m, z)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	if h == c {
		goto d
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, j, c, d)
d:
	*I(p.Add(a, v(u(l0))+148)) = j
	s = j
n:
	*I(p.Add(a, v(u(l0))+156)) = s + d>>1<<2
	t = s + d
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = q
	*I(p.Add(a, v(u(l0))+152)) = t + 4
	return q
m:
	r = Fn9061(m, c, z)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+148)) = r
	if r == 0 {
		goto b
	}
	s = r
	goto n
}
func Fn8727(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, y, z, l, A, n, o, C, f, q, c, D, r, g, j, s i
	var d, E, t, w, F, G, x, J i
	e = Fn8663(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		return 0
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, u(l0)))
	if z != l {
		goto b
	}
	return e
a:
	return 0
b:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if A != 73 {
		return e
	}
	n = 0
	o = Fn8646(m, l0, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		x = n
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(q+-4072) <= 4294963207 {
		goto d
	}
	g = f
	j = q
e:
	s = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = j + s
	d = g + j
	E = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 1))) = b(E)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d+s)), 0, 4))) = e
	t = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9703828
	w = d + 13
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	G = F&61440 | 1344
	*H(p.Add(a, u(w))) = h(G)
	x = t
c:
	return x
f:
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = Fn9055(m, 4096)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = f
	*I(p.Add(a, v(u(l0))+v(k[0]))) = c
	g = c
	j = r
	goto e
}
func Fn8728(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, R, T, U, V, n, W, X, Y, Z, aa, o, q, z, d i
	var ab, A, r, s, C, g, ac, D, E, ad, ae, af, F, j, ag, ah i
	var G, ai, J, K, aj, t, L, e, ak, N, w, x, O, f, al, P i
	var Q, am, an, y, ao i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	if l == c {
		goto b
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 9 < u(R+-48) {
		goto f
	}
	T = Fn8727(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return T
d:
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = 0
	j = Fn8687(m, l0, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if j == 0 {
		y = F
		goto c
	}
	ah = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	if ah != G {
		goto g
	}
	return j
f:
	if u(l-c) < 2 {
		goto b
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if V != 28260 {
		goto h
	}
	n = c + 2
	*I(p.Add(a, u(l0))) = n
	if l == n {
		goto e
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if 9 < u(W+-48) {
		goto e
	}
	X = Fn8727(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = X
i:
	if o != 0 {
		goto j
	}
	return 0
a:
	return 0
h:
	af = i(*H(p.Add(a, u(c))))
	if af != 28271 {
		goto b
	}
	*I(p.Add(a, u(l0))) = c + 2
	goto b
e:
	Z = Fn8726(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = Z
	goto i
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if u(z+-4072) <= 4294963207 {
		goto k
	}
	r = q
	s = z
l:
	C = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = s + C
	g = r + s
	ac = 50
	*B(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 1))) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+C)), 0, 4))) = o
	D = g + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 9702124
	E = g + 13
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	ae = ad&61440 | 1344
	*H(p.Add(a, u(E))) = h(ae)
	return D
k:
	d = Fn9055(m, 4096)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = A
	*I(p.Add(a, u(d))) = q
	*I(p.Add(a, v(u(l0))+v(k[0]))) = d
	r = d
	s = A
	goto l
c:
	return y
g:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ai != 73 {
		return j
	}
	J = 0
	K = Fn8646(m, l0, J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if K == 0 {
		y = J
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if u(L+-4072) <= 4294963207 {
		goto m
	}
	w = t
	x = L
n:
	O = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = x + O
	f = w + x
	al = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 1))) = b(al)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(f+O)), 0, 4))) = j
	P = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 9703828
	Q = f + 13
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	an = am&61440 | 1344
	*H(p.Add(a, u(Q))) = h(an)
	y = P
	goto c
m:
	e = Fn9055(m, 4096)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = N
	*I(p.Add(a, u(e))) = t
	*I(p.Add(a, v(u(l0))+v(k[0]))) = e
	w = e
	x = N
	goto n
}
func Fn45794(m *base.Module, l0 int32) int32 {
	var T u
	a := m.M
	var tg, th, L, bW, lu, cx, ti, lv, tj, tk, tl, lw, tm, bX, tn, to i
	var tp, lx, dx, dy, tq, ly, tr, ts, dz, tt, tu, tv, tw, tx, ty, tz i
	var tA, tB, e2, tC, tD, tE, e3, e4, tF, tG, lz, lA, lB, lC, tH, tI i
	var aD, q, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL i
	var cM, bY, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 i
	var c1, dA, lD, lE, tJ, tK, tL, tM, tN, tO, tP, e5, e6, dB, lF, e7 i
	var tQ, lG, tR, lH, lI, tS, tT, tU, lJ, bZ, tV, b0, tW, tX, e8, e9 i
	var dC, lK, fa, tY, lL, tZ, lM, lN, t0, t1, t2, t3, fb, t4, t5, t6 i
	var t7, t8, lO, lP, lQ, lR, t9, ua, ub, uc, ud, ue, uf, ug, uh, d i
	var c, r, aR, N, aS, aw, ax, C, aE, t, ay, w, E, x, y, o i
	var aT, aF, aG, az, aA, aH, aB, aI, aC, aJ, aK, aL, aM, aN, aO, aP i
	var g, ui, D, uj, uk, lS, ul, um, b1, un, lT, uo, up, uq, aW, c2 i
	var ur, us, ut, uu, uv, lU, uw, ux, uy, uz, dD, uA, fc, uB, uC, uD i
	var uE, lV, c3, fd, dE, lW, lX, uF, lY, lZ, l1, l2, fe, l3, l4, l5 i
	var l6, uG, l7, ff, l8, l9, uH, uI, uJ, dF, uK, uL, uM, fg, dG, ma i
	var fh, uN, mb, uO, mc, md, uP, uQ, uR, fi, uS, me, uT, uU, uV, mf i
	var uW, uX, mg, uY, mh, uZ, u0, fj, u1, u2, u3, u4, u5, u6, u7, u8 i
	var u9, mi, va, vb, b2, vc, mj, dH, mk, vd, ve, vf, vg, vh, vi, ml i
	var vj, bk, vk, vl, vm, vn, b3, dI, mm, c4, vo, vp, vq, vr, mn, vs i
	var vt, vu, aY, vv, vw, fk, mo, vx, fl, mp, bs, mq, fm, vy, vz, vA i
	var mr, b4, vB, fn, fo, vC, vD, fp, ms, dJ, mt, fq, mu, fr, vE, fs i
	var ft, vF, fu, fv, vG, vH, vI, vJ, vK, vL, vM, mv, vN, vO, vP, c5 i
	var vQ, vR, vS, vT, vU, vV, vW, mw, vX, mx, vY, vZ, bt, v0, my, dK i
	var mz, v1, v2, v3, v4, v5, v6, mA, v7, aZ, v8, v9, wa, wb, wc, bu i
	var dL, mB, c6, wd, we, wf, wg, wh, wi, mC, wj, wk, wl, dM, wm, wn i
	var wo, fw, dN, mD, fx, wp, mE, wq, mF, mG, wr, ws, wt, wu, wv, ww i
	var wx, mH, wy, wz, mI, wA, mJ, mK, dO, wB, wC, wD, fy, dP, mL, fz i
	var wE, mM, wF, mN, mO, wG, wH, mP, wI, fA, wJ, dQ, mQ, fB, mR, wK i
	var fC, mS, fD, wL, wM, mT, wN, wO, mU, wP, wQ, wR, wS, wT, wU, wV i
	var b5, dR, mV, c7, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7 i
	var w8, w9, xa, xb, mW, xc, xd, fE, xe, xf, bv, dS, mX, c8, xg, xh i
	var xi, mY, xj, xk, bw, xl, mZ, dT, m0, xm, xn, xo, xp, xq, xr, m1 i
	var xs, c9, xt, xu, m2, m3, fF, m4, m5, fG, dU, fH, fI, fJ, m6, xv i
	var m7, xw, m8, m9, fK, na, nb, nc, xx, fL, nd, fM, ne, xy, dV, nf i
	var ng, nh, fN, xz, fO, fP, ni, xA, xB, xC, xD, fQ, aU, xE, xF, xG i
	var xH, xI, xJ, a0, xK, xL, fR, nj, xM, fS, nk, bx, nl, fT, xN, xO i
	var xP, nm, b6, xQ, fU, fV, xR, xS, fW, nn, dW, no, fX, np, fY, xT i
	var fZ, f0, xU, f1, f2, xV, xW, xX, xY, xZ, x0, x1, x2, x3, nq, by i
	var x4, x5, x6, dX, nr, b7, x7, x8, x9, ns, nt, nu, ya, bz, yb, nv i
	var b8, dY, nw, da, yc, yd, ye, nx, yf, ny, dZ, nz, yg, yh, yi, yj i
	var yk, yl, nA, ym, f3, db, d0, nB, dc, yn, yo, yp, yq, yr, nC, ys i
	var nD, nE, yt, nF, yu, yv, yw, yx, yy, yz, nG, yA, yB, d1, yC, b9 i
	var yD, yE, nH, nI, yF, yG, yH, yI, nJ, yJ, yK, yL, yM, yN, nK, yO i
	var yP, yQ, yR, yS, yT, yU, f4, yV, yW, yX, bA, yY, nL, d2, nM, yZ i
	var y0, y1, y2, y3, y4, f5, y5, f6, bB, d3, nN, dd, y6, y7, nO, y8 i
	var y9, f7, za, zb, zc, zd, ze, zf, f8, f9, d4, nP, ga, zg, nQ, zh i
	var nR, nS, zi, zj, nT, zk, zl, zm, gb, zn, nU, zo, nV, nW, zp, zq i
	var zr, zs, zt, a1, zu, zv, gc, nX, zw, gd, nY, bC, nZ, ge, zx, zy i
	var zz, n0, ca, zA, gf, gg, zB, zC, gh, n1, d5, n2, gi, n3, gj, zD i
	var gk, gl, zE, gm, gn, zF, zG, zH, zI, zJ, zK, a2, zL, zM, gp, n4 i
	var zN, gq, n5, bD, n6, gr, zO, zP, zQ, n7, cb, zR, gs, gt, zS, zT i
	var gu, n8, d6, n9, gv, oa, gw, zU, gx, gy, zV, gz, gA, zW, zX, zY i
	var zZ, ob, z0, z1, z2, z3, z4, z5, oc, od, z6, z7, z8, z9, Aa, a3 i
	var Ab, Ac, gB, oe, Ad, gC, of, bE, og, gD, Ae, Af, Ag, oh, cc, Ah i
	var gE, gF, Ai, Aj, gG, oi, d7, oj, gH, ok, gI, Ak, gJ, gK, Al, gL i
	var gM, Am, An, Ao, Ap, ol, Aq, Ar, As, At, Au, om, Av, Aw, Ax, Ay i
	var Az, AA, AB, gN, gO, d8, on, gP, AC, oo, AD, op, oq, AE, AF, or i
	var AG, gQ, AH, AI, AJ, AK, AL, AM, AN, AO, os, AP, AQ, AR, gR, gS i
	var ot, ou, AS, gT, gU, ov, AT, AU, d9, ow, AV, AW, AX, AY, AZ, gV i
	var A0, A1, bF, ea, ox, de, A2, A3, oy, A4, A5, A6, A7, A8, A9, Ba i
	var gW, gX, eb, oz, gY, Bb, oA, Bc, oB, oC, Bd, Be, oD, Bf, oE, df i
	var dg, Bg, Bh, Bi, Bj, ec, Bk, a4, Bl, a5, Bm, Bn, gZ, oF, Bo, g0 i
	var oG, bG, oH, g1, Bp, Bq, Br, oI, cd, Bs, g2, g3, Bt, Bu, g4, oJ i
	var ed, oK, g5, oL, g6, Bv, g7, g8, Bw, g9, ha, Bx, By, Bz, BA, BB i
	var BC, BD, oM, BE, BF, BG, BH, BI, a6, BJ, BK, hb, oN, BL, hc, oO i
	var bH, oP, hd, BM, BN, BO, oQ, ce, BP, he, hf, BQ, BR, hg, oR, ee i
	var oS, hh, oT, hi, BS, hj, hk, BT, hl, hm, BU, BV, BW, BX, BY, BZ i
	var B0, B1, oU, B2, hn, B3, ef, oV, ho, oW, B4, hp, oX, hq, B5, B6 i
	var oY, oZ, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, eg, Cg, hr, Ch, Ci i
	var Cj, Ck, eh, hs, ht, a7, Cl, Cm, hu, o0, Cn, hv, o1, bI, o2, hw i
	var Co, Cp, Cq, o3, cf, Cr, hx, hy, Cs, Ct, hz, o4, ei, o5, hA, o6 i
	var hB, Cu, hC, hD, Cv, hE, hF, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE i
	var bl, CF, hG, hH, a8, CG, CH, hI, o7, CI, hJ, o8, bJ, o9, hK, CJ i
	var CK, CL, pa, cg, CM, hL, hM, CN, CO, hN, pb, ej, pc, hO, pd, hP i
	var CP, hQ, hR, CQ, hS, hT, CR, CS, CT, CU, CV, CW, CX, CY, CZ, ch i
	var pe, pf, hU, a9, C0, C1, hV, pg, C2, hW, ph, bK, pi, hX, C3, C4 i
	var C5, pj, ci, C6, hY, hZ, C7, C8, h0, pk, ek, pl, h1, pm, h2, C9 i
	var h3, h4, Da, h5, h6, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, cj, Dk i
	var Dl, el, h7, pn, po, Dm, Dn, pp, pq, Do, Dp, h8, pr, em, ps, Dq i
	var Dr, Ds, pt, Dt, Du, Dv, Dw, Dx, bm, Dy, Dz, DA, DB, DC, h9, DD i
	var DE, DF, DG, DH, DI, DJ, DK, DL, DM, DN, DO, DP, ia, ib, en, pu i
	var ic, DQ, pv, DR, pw, px, DS, DT, DU, DV, DW, py, DX, DY, DZ, D0 i
	var D1, D2, D3, D4, D5, D6, D7, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, eo i
	var pz, dh, Eg, Eh, Ei, Ej, ba, Ek, El, id, pA, Em, ie, pB, bL, pC i
	var ig, En, Eo, Ep, pD, ck, Eq, ih, ii, Er, Es, ij, pE, ep, pF, ik i
	var pG, il, Et, im, in, Eu, io, ip, Ev, Ew, Ex, Ey, Ez, EA, EB, EC i
	var ED, EE, EF, EG, EH, EI, EJ, EK, EL, EM, EN, EO, eq, EP, iq, EQ i
	var ER, ES, ET, EU, pH, pI, EV, EW, EX, EY, EZ, E0, G, E1, pJ, ir i
	var E2, E3, E4, E5, pK, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, pL, pM i
	var bn, di, Ff, pN, is, pO, it, Fg, Fh, dj, Fi, pP, iu, pQ, iv, Fj i
	var Fk, Fl, pR, Fm, Fn, Fo, Fp, Fq, pS, pT, bo, dk, Fr, pU, iw, pV i
	var ix, Fs, Ft, dl, Fu, pW, iy, pX, iz, Fv, Fw, Fx, Fy, Fz, pY, pZ i
	var p0, FA, FB, FC, FD, bp, p1, bb, FE, FF, iA, p2, FG, iB, p3, p4 i
	var bM, p5, iC, FH, FI, FJ, p6, cl, FK, iD, iE, FL, FM, iF, p7, er i
	var p8, iG, p9, iH, FN, iI, iJ, FO, iK, iL, iM, FP, FQ, FR, qa, FS i
	var FT, FU, FV, FW, FX, FY, FZ, qb, F0, F1, qc, iN, F2, F3, qd, es i
	var qe, dm, F4, qf, et, eu, F5, F6, qg, F7, F8, qh, iO, qi, bc, F9 i
	var Ga, iP, qj, Gb, iQ, qk, bN, ql, iR, Gc, Gd, Ge, qm, cm, Gf, iS i
	var iT, Gg, Gh, iU, qn, ev, qo, iV, qp, iW, Gi, iX, iY, Gj, iZ, i0 i
	var Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, i1, Gv, Gw, ew, Gx i
	var i2, Gy, Gz, GA, GB, GC, GD, bq, qq, GE, bd, GF, GG, i3, qr, GH i
	var i4, qs, bO, qt, i5, GI, GJ, GK, qu, cn, GL, i6, i7, GM, GN, i8 i
	var qv, ex, qw, i9, qx, ja, GO, jb, jc, GP, jd, je, GQ, GR, GS, GT i
	var GU, GV, GW, GX, GY, qy, be, GZ, G2, jf, qz, G3, jg, qA, bP, qB i
	var jh, G4, G5, G6, qC, co, G7, ji, jj, G8, G9, jk, qD, ey, qE, jl i
	var qF, jm, Ha, jn, jo, Hb, jp, jq, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj i
	var Hk, Hl, Hm, qG, Hn, Ho, qH, ez, qI, dn, Hp, jr, js, aX, Hq, Hr i
	var Hs, qJ, jt, bf, Ht, Hu, ju, qK, Hv, jv, qL, bQ, qM, jw, Hw, Hx i
	var Hy, qN, cp, Hz, jx, jy, HA, HB, jz, qO, eA, qP, jA, qQ, jB, HC i
	var jC, jD, HD, jE, jF, HE, HF, HG, HH, HI, HJ, HK, HL, HM, jG, jH i
	var eB, qR, jI, HN, qS, HO, qT, qU, HP, HQ, HR, bg, HS, HT, jJ, qV i
	var HU, jK, qW, bR, qX, jL, HV, HW, HX, qY, cq, HY, jM, jN, HZ, H0 i
	var jO, qZ, eC, q0, jP, q1, jQ, H1, jR, jS, H2, jT, jU, H3, H4, H5 i
	var H6, H7, H8, H9, Ia, q2, q3, eD, jV, Ib, Ic, Id, Ie, If, jW, Ig i
	var Ih, jX, q4, Ii, Ij, Ik, Il, Im, In, q5, jY, Io, q6, Ip, q7, Iq i
	var Ir, Is, It, n, Iu, Iv, q8, Iw, Ix, Iy, Iz, jZ, j0, eE, q9, j1 i
	var IA, ra, IB, rb, rc, IC, ID, IE, IF, IG, IH, II, rd, IJ, IK, IL i
	var IM, IN, IO, IP, IQ, re, IR, IS, IT, IU, j2, IV, IW, rf, j3, do i
	var j4, IX, IY, IZ, rg, I0, I1, eF, I2, I3, I4, rh, I5, I6, I7, I8 i
	var I9, ri, j5, Ja, Jb, Jc, Jd, j6, eG, Je, j7, rj, rk, Jf, rl, Jg i
	var rm, j8, j9, ka, rn, ro, rp, rq, rr, kb, Jh, cr, Ji, Jj, Jk, Jl i
	var Jm, Jn, Jo, Jp, Jq, Jr, Js, kc, kd, eH, rs, ke, Jt, rt, Ju, ru i
	var rv, Jv, Jw, Jx, Jy, Jz, JA, JB, bh, JC, JD, kf, rw, JE, kg, rx i
	var bS, ry, kh, JF, JG, JH, rz, cs, JI, ki, kj, JJ, JK, kk, rA, eI i
	var rB, kl, rC, km, JL, kn, ko, JM, kp, kq, JN, JO, JP, JQ, JR, JS i
	var JT, rD, JU, JV, JW, JX, kr, ks, eJ, rE, kt, JY, rF, JZ, rG, rH i
	var J0, J1, J2, rI, J3, J4, J5, J6, J7, J8, J9, Ka, Kb, ku, kv, eK i
	var rJ, kw, Kc, rK, Kd, rL, rM, Ke, Kf, Kg, rN, eL, eM, rO, rP, rQ i
	var Kh, kx, rR, Ki, Kj, ky, kz, eN, rS, kA, Kk, rT, Kl, rU, rV, Km i
	var Kn, Ko, Kp, Kq, Kr, Ks, Kt, rW, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB i
	var KC, KD, KE, kB, kC, eO, rX, kD, KF, rY, KG, rZ, r0, KH, KI, KJ i
	var KK, KL, KM, W, KN, KO, KP, KQ, KR, KS, KT, KU, KV, KW, KX, KY i
	var KZ, bT, K0, K1, K2, K3, ct, eP, r1, dp, K4, K5, K6, dq, K7, K8 i
	var aQ, r2, K9, kE, kF, La, Lb, Lc, Ld, Le, kG, kH, r3, r4, Lf, dr i
	var Lg, Lh, r5, Li, aV, r6, kI, Lj, Lk, Ll, Lm, Ln, Lo, l, e, X i
	var O, z, P, Y, Z, aa, ab, A, Q, K, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, R, s i
	var Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, r7, eQ, Ly, eR, Lz, LA, LB i
	var r8, eS, LC, r9, sa, LD, LE, LF, sb, eT, ds, LG, sc, kJ, sd, kK i
	var LH, LI, LJ, cu, LK, LL, LM, LN, LO, LP, bi, LQ, LR, kL, se, LS i
	var kM, sf, bU, sg, kN, LT, LU, LV, sh, cv, LW, kO, kP, LX, LY, kQ i
	var si, eU, sj, kR, sk, kS, LZ, kT, kU, L0, kV, kW, L1, L4, L5, L6 i
	var L7, L9, Ma, Mb, Mc, Md, Me, sl, sm, sn, Mf, Mg, Mh, Mi, Mj, Mk i
	var Ml, kX, eV, Mm, so, Mn, Mo, sp, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw i
	var Mx, My, sq, sr, ss, kY, Mz, MA, MB, MC, MD, ME, br, bj, MF, MG i
	var kZ, st, MH, k0, su, bV, sv, k1, MI, MJ, MK, sw, cw, ML, k2, k3 i
	var MM, MN, k4, sx, eW, sy, k5, sz, sA, sB, k6, MO, k7, k8, MP, sC i
	var k9, MQ, la, MR, MS, MT, MU, MV, MW, sD, MX, lb, MY, eX, sE, lc i
	var sF, MZ, ld, sG, le, M0, M1, sH, M2, M3, M4, M5, M6, M7, M8, M9 i
	var sI, Na, Nb, Nc, Nd, sJ, eY, Ne, sK, Nf, Ng, Nh, Ni, sL, Nj, lf i
	var sM, sN, Nk, Nl, Nm, Nn, No, eZ, Np, lg, Nq, Nr, Ns, Nt, Nu, sO i
	var Nv, Nw, dt, Nx, sP, Ny, Nz, lh, NA, NB, NC, ND, NE, sQ, NF, NG i
	var NH, NI, NJ, NK, NL, NM, li, e0, NN, sR, NO, NP, sS, NQ, sT, lj i
	var NR, NS, NT, lk, NU, NV, NW, ll, lm, NX, NY, NZ, N0, N1, N2, N3 i
	var N4, N5, N6, sU, N7, N8, N9, sV, Oa, Ob, ln, du, sW, sX, sY, lo j
	var sZ, s0, Oc, Od, Oe, Of, Og, Oh, Oi, Oj, lp, dv, s1, s2, s3, lq j
	var s4, s5, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, e1, Ot, Ou, Ov, Ow j
	var Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, s6, s7, OI, OJ, OK j
	var OL, OM, lr, s8, ON, OO, OP, OQ, ls, dw, s9, ta, tb, lt, tc, td j
	var OR, te, OS j
	var tf f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tk, tl, ts, tt, tw, tB, tD, tG, um, up, ut, ux, uz, uP, uU, uX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = u7, u9, ve, vf, vh, vt, vu, vH, vK, vO, vQ, vU, vV, v2, v3, v5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wr, ww, wG, wN, wW, xn, xo, xq, xt, xZ, x2, yh, yi, yk, y0, y1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y3, zn, zG, zJ, z0, z3, Aq, At, AH, AJ, AL, AO, AP, AT, A6, BE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = BH, B7, Ca, Cc, Ce, CA, CD, CV, CY, Df, Di, Du, Dv, Dx, DL, D3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ec, Ee, Ev, Ey, EA, EF, EH, EJ, E6, Fh, Fk, Fm, Ft, Fw, FS, FV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FY, F2, F5, Go, Gr, GU, GX, Hg, Hj, Hl, Hn, HF, HI, H3, H6, Ir
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Iv, IX, I1, I3, I6, Jh, Ji, JN, JQ, Kp, Ky, KI, KN, KV, La, LI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Mf, Mi, Mk, Mo, Mp, M2, M5, M7, Nc, Ng, Nh, Nk, Nl, Nw, Nz, ND
	_, _, _, _, _ = NP, NQ, NV, NY, NZ
	tg = 0
	th = m.G0
	L = th - 2368
	m.G0 = L
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7988, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 1068, 4))) = tg
	lu = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	cx = l0 + 1168
	ti = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))))
	if ti&15 != 0 {
		goto cS
	}
	lv = 0
	tj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, cx, i(4), 4))), base.Ui32(lv), base.Ui32(i(10))))
	if tj == lv {
		goto cT
	}
cS:
	tk = Fn9547(m, cx, 0)
	a = m.M
cT:
	tl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(1504), 4))), base.Ui32(i(1))))
	lw = Fn9012(m, 9272)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	bX = Fn24075(m, lw, 1)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto cU
	}
	*I(p.Add(a, v(u(l0))+1492)) = bX
	*I(p.Add(a, v(u(L))+1068)) = bX
	tp = m.G1
	lx = tp + 544
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(lx)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bX, i(6932), 4))), u(dx))
	if dx == 0 {
		goto cV
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dx)), 3756, 4))) = bX
	*I(p.Add(a, v(u(dx))+3752)) = bX
cV:
	*I(p.Add(a, base.MemoryEA(m, v(u(bX)), 3380, 4))) = L + 1068
	dy = l0 + 4
	tq = i(*B(p.Add(a, base.MemoryEA(m, v(u(dy)), 0, 1))))
	if tq&15 != 0 {
		goto cW
	}
	ly = 0
	tr = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, dy, i(4), 4))), base.Ui32(ly), base.Ui32(i(10))))
	if tr == ly {
		goto cX
	}
cW:
	ts = Fn9547(m, dy, 0)
	a = m.M
cX:
	dz = 0
	*B(p.Add(a, v(u(l0))+1060)) = b(dz)
	*B(p.Add(a, v(u(l0))+36)) = b(dz)
	*I(p.Add(a, v(u(l0))+32)) = dz
	tt = Fn9550(m, dy)
	a = m.M
	tu = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1500), 4))), u(tu))
	tv = *I(p.Add(a, v(u(L))+1068))
	tw = Fn45814(m, tv, dz)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	ty = *I(p.Add(a, v(u(L))+1068))
	Fn20544(m, lu, ty)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	tA = 0
	base.AtomicStore32_8(m, l0, i(1497), tA)
	tB = Fn9550(m, cx)
	a = m.M
	e2 = l0 + 1304
	tC = *I(p.Add(a, base.MemoryEA(m, v(u(e2)), 0, 4)))
	if tC != 0 {
		goto cY
	}
	tD = Fn9521(m, e2, -1)
	a = m.M
cZ:
	lz = m.G1
	lA = 0
	lB = *I(p.Add(a, k[2]))
	lC = L + 1072
	tH = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	tI = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	aD = l0
	q = L
	cy = bW
	cz = lu
	cA = cx
	cB = lx
	cC = bW + 6964
	cD = bW + 7020
	cE = bW + 6992
	cF = bW + 1892
	cG = bW + 1860
	cH = l0 + 9146
	cI = l0 + 1710
	cJ = l0 + 10276
	cK = l0 + 8040
	cL = lz + 384
	cM = l0 + 1140
	bY = lz + 472
	cN = lB
	cO = lB + -12
	cP = L + 1148
	cQ = L + 1112
	cR = lC | 7
	cS = lC | 5
	cT = L + 2176
	cU = L + 2128
	cV = tH
	cW = tI
	cX = L + 2124
	cY = L + 2120
	cZ = L + 724
	c0 = 9686584
	c1 = 9686480
	dA = lA
	lD = lA
c0:
	*I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4))) = aD
	lE = *I(p.Add(a, base.MemoryEA(m, 0, 18380756, 4)))
	tJ = *I(p.Add(a, base.MemoryEA(m, v(u(lE)), 4, 4)))
	if tJ == 14814388 {
		goto ay
	}
	tK = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1068, 4)))
	tL = Fn45147(m, lE, tK, aD)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	if tL == 0 {
		goto ay
	}
	tN = *I(p.Add(a, v(u(q))+1068))
	tO = *I(p.Add(a, base.MemoryEA(m, v(u(tN)), 1756, 4)))
	tP = *I(p.Add(a, base.MemoryEA(m, v(u(tO)), 52, 4)))
	e5 = 13117
	e6 = 0
	dB = -40
c1:
	lF = *I(p.Add(a, base.MemoryEA(m, v(u(dB+i(k[3]))), 0, 4)))
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(dB+i(k[4]))), 0, 4)))
	if e5 < e7 {
		goto az
	}
	if lF+e7 <= e5 {
		goto az
	}
	tQ = *I(p.Add(a, base.MemoryEA(m, v(u(tP)), 4, 4)))
	lG = 2
	tR = *I(p.Add(a, base.MemoryEA(m, v(u(tQ+(e5-e7)<<(uint(lG)%32)+e6<<(uint(lG)%32))), 0, 4)))
	lI = tR
c2:
	tS = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	tT = *I(p.Add(a, base.MemoryEA(m, v(u(tS)), 0, 4)))
	*I(p.Add(a, v(u(q))+960)) = 316143
	m.T0[tT].(func(*base.Module, i, i, i, i, i))(m, aD, 1, 13117, lI, q+960)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	l = aD
	e = q
	X = cy
	O = cz
	z = cA
	P = cB
	Y = cC
	Z = cD
	aa = cE
	ab = cF
	A = cG
	Q = cH
	K = cI
	ac = cJ
	ad = cK
	ae = cL
	af = cM
	ag = bY
	ah = cN
	ai = cO
	aj = cP
	ak = cQ
	al = cR
	am = cS
	an = cT
	ao = cU
	ap = cV
	aq = cW
	ar = cX
	as = cY
	at = cZ
	au = c0
	av = c1
	R = dA
	s = lD
b:
	Lp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9677, 1))))
	if Lp != 1 {
		br = s
		goto j
	}
	Lq = Fn23824(m)
	a = m.M
	Lr = m.ExcPending
	if Lr != 0 {
		goto a
	}
	if Lq != 0 {
		br = s
		goto j
	}
	Ls = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1068, 4)))
	Lt = base.AtomicLoad32_8u(m, l, i(1497))
	if Lt != 0 {
		br = s
		goto j
	}
	Lu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if Lu != 0 {
		br = s
		goto j
	}
	Lv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Ls, i(6288), 4)))))
	if Lv != 0 {
		br = s
		goto j
	}
	Lw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9684, 1))))
	if Lw != 0 {
		goto c3
	}
	if R == 0 {
		br = s
		goto j
	}
c3:
	Lx = i(*B(p.Add(a, v(u(l))+1966)))
	if Lx != 0 {
		goto c4
	}
	r7 = 1967
c5:
	eQ = Fn9646(m, e+2112, l+r7)
	a = m.M
	Ly = m.ExcPending
	if Ly != 0 {
		goto a
	}
	eR = Fn9646(m, e+976, K)
	a = m.M
	Lz = m.ExcPending
	if Lz != 0 {
		goto aA
	}
	LA = *I(p.Add(a, v(u(l))+v(k[5])))
	LB = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	r8 = LB + 4
c6:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(r8)), 0, 4)))
	switch eS&2147483647 + -2147483646 {
	case 0:
		r9 = 6
		goto aB
	case 1:
		goto c7
	default:
	}
	LC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r8, i(0), 4))), base.Ui32(eS), base.Ui32(eS+1)))
	if LC != eS {
		goto c6
	}
	sa = 0
c8:
	if sa != 0 {
		goto c9
	}
	LD = Fn45547(m, l, 0)
	a = m.M
	LE = m.ExcPending
	if LE != 0 {
		goto h
	}
	LF = 0
	sb = *I(p.Add(a, k[6]))
	*B(p.Add(a, base.MemoryEA(m, v(u(sb)), 0, 1))) = b(LF)
	eT = sb + 4
da:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 0, 4)))
	LG = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 4, 4)))
	sc = 0
	kJ = ds & 2147483647
	if kJ == 1 {
		goto db
	}
	sd = ds + -1
dc:
	if kJ == 2147483647 {
		goto dd
	}
	kK = sd
de:
	LH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, eT, i(0), 4))), base.Ui32(ds), base.Ui32(kK)))
	if ds != LH {
		goto da
	}
	if kK != 0 {
		goto aC
	}
	if LG != 0 {
		goto df
	}
	if -1 < ds {
		goto aC
	}
df:
	LI = Fn9368(m, eT, kJ)
	a = m.M
aC:
	if LD == 2 {
		goto aD
	}
c9:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1072, 8))) = 1000000000
	LJ = m.G0
	cu = LJ - 16
	m.G0 = cu
	lr = *J(p.Add(a, base.MemoryEA(m, v(u(e+1072)), 0, 8)))
	if lr < 1 {
		goto aE
	}
	s8 = base.I64_div_u_s(lr, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8))) = s8
	ON = s8*3294967296 + lr
	*U(p.Add(a, base.MemoryEA(m, v(u(cu)), 8, 4))) = u(ON)
	LK = m.G1
dg:
	LL = Fn9094(m, cu, cu)
	a = m.M
	if LL != -1 {
		goto aE
	}
	LM = *I(p.Add(a, base.MemoryEA(m, v(u(LK+28)), 0, 4)))
	if LM == 27 {
		goto dg
	}
aE:
	m.G0 = cu + 16
	LN = *I(p.Add(a, v(u(e))+1068))
	LO = Fn45817(m, LN, l, 224922)
	a = m.M
	LP = m.ExcPending
	if LP != 0 {
		goto h
	}
	if LO != 0 {
		goto aD
	}
	if s != 0 {
		goto dh
	}
	sr = 0
di:
	ss = sr
	kY = 0
dj:
	Mz = i(*S(p.Add(a, v(u(e))+987)))
	if -1 < Mz {
		goto dk
	}
	MA = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 0, 4)))
	MB = *I(p.Add(a, v(u(e))+984))
	Fn9018(m, MA, MB&2147483647)
	a = m.M
dk:
	MC = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2123, 1))))
	if -1 < MC {
		goto dl
	}
	MD = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 0, 4)))
	ME = *I(p.Add(a, v(u(e))+2120))
	Fn9018(m, MD, ME&2147483647)
	a = m.M
dl:
	if ss == 0 {
		aD = l
		q = e
		cy = X
		cz = O
		cA = z
		cB = P
		cC = Y
		cD = Z
		cE = aa
		cF = ab
		cG = A
		cH = Q
		cI = K
		cJ = ac
		cK = ad
		cL = ae
		cM = af
		bY = ag
		cN = ah
		cO = ai
		cP = aj
		cQ = ak
		cR = al
		cS = am
		cT = an
		cU = ao
		cV = ap
		cW = aq
		cX = ar
		cY = as
		cZ = at
		c0 = au
		c1 = av
		dA = R
		lD = kY
		goto c0
	}
	br = kY
j:
	bj = Fn9626(m, e+1072)
	a = m.M
	MF = m.ExcPending
	if MF != 0 {
		goto a
	}
	MG = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	kZ = 0
	st = Fn64572(m, MG, 65536, kZ, kZ)
	a = m.M
	if st == kZ {
		goto dm
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(st)), 0, 8))) = 3
dm:
	MH = *I(p.Add(a, u(bj)))
	k0 = 0
	su = Fn64572(m, MH, 2, k0, k0)
	a = m.M
	if su == k0 {
		goto dn
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(su)), 0, 8))) = 10570
dn:
	bV = 35
do:
	sv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV+i(k[7]))), 0, 1))))
	if sv == 47 {
		goto aF
	}
	if sv == 92 {
		goto aF
	}
	bV = bV + -1
	goto do
cU:
	to = i(m.ExcTag)
	N4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = L
	Fn9018(m, lw, 9272)
	a = m.M
	{
		m.ExcTag = u(to)
		m.ExcVals[0] = v(N4)
		m.ExcPending = 1
	}
a:
	return 0
cY:
	tE = *I(p.Add(a, base.MemoryEA(m, v(u(e2)), 12, 4)))
	if tE == 0 {
		goto dp
	}
	e3 = l0 + 1312
dq:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 0, 4)))
	tF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e3, i(0), 4))), base.Ui32(e4), base.Ui32(e4+1)))
	if e4 != tF {
		goto dq
	}
	tG = Fn9368(m, e3, 2147483647)
	a = m.M
dp:
	goto cZ
aG:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	lJ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 1036, 4))) = lJ
	bZ = Fn28615(m, lJ)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 7980, 4))) = bZ
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1068, 4)))
	if bZ != 0 {
		goto dr
	}
	tW = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 1756, 4)))
	tX = *I(p.Add(a, base.MemoryEA(m, v(u(tW)), 52, 4)))
	e8 = 13117
	e9 = 0
	dC = -40
ds:
	lK = *I(p.Add(a, base.MemoryEA(m, v(u(dC+i(k[3]))), 0, 4)))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(dC+i(k[4]))), 0, 4)))
	if e8 < fa {
		goto aH
	}
	if lK+fa <= e8 {
		goto aH
	}
	tY = *I(p.Add(a, base.MemoryEA(m, v(u(tX)), 4, 4)))
	lL = 2
	tZ = *I(p.Add(a, base.MemoryEA(m, v(u(tY+(e8-fa)<<(uint(lL)%32)+e9<<(uint(lL)%32))), 0, 4)))
	lN = tZ
dt:
	t0 = *I(p.Add(a, u(aD)))
	t1 = *I(p.Add(a, base.MemoryEA(m, v(u(t0)), 0, 4)))
	*I(p.Add(a, v(u(q))+48)) = 1465872
	m.T0[t1].(func(*base.Module, i, i, i, i, i))(m, aD, 1, 13117, lN, q+48)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	l = aD
	e = q
	X = cy
	O = cz
	z = cA
	P = cB
	Y = cC
	Z = cD
	aa = cE
	ab = cF
	A = cG
	Q = cH
	K = cI
	ac = cJ
	ad = cK
	ae = cL
	af = cM
	ag = bY
	ah = cN
	ai = cO
	aj = cP
	ak = cQ
	al = cR
	am = cS
	an = cT
	ao = cU
	ap = cV
	aq = cW
	ar = cX
	as = cY
	at = cZ
	au = c0
	av = c1
	R = dA
	s = 0
	goto b
du:
	lI = 433701
	goto c2
az:
	lH = dB + 4
	if lH != 0 {
		e6 = lF + e6
		dB = lH
		goto c1
	}
	goto du
dr:
	t3 = 0
	N5 = *J(p.Add(a, k[8]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b0)), 4316, 8))) = N5
	fb = *I(p.Add(a, v(u(b0))+v(k[9])))
	if fb == t3 {
		lO = b0
		goto dv
	}
	t4 = *I(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 4)))
	t5 = *I(p.Add(a, base.MemoryEA(m, v(u(t4)), 108, 4)))
	t6 = m.T0[t5].(func(*base.Module, i) i)(m, fb)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b0, i(3300), 4))), u(t6))
	t8 = *I(p.Add(a, v(u(q))+1068))
	lO = t8
dv:
	lP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b0)), 6096, 4))) = lP
	lQ = q + 1080
	*I(p.Add(a, base.MemoryEA(m, v(u(lQ)), 0, 4))) = lP
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 1072, 8))) = 0
	lR = 0
	t9 = Fn45815(m, lO, bZ, aD, lR, lR, q+1072)
	a = m.M
	ua = m.ExcPending
	if ua != 0 {
		goto dw
	}
	uf = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 1083, 1))))
	if -1 < uf {
		goto dx
	}
	ug = *I(p.Add(a, v(u(q))+1072))
	uh = *I(p.Add(a, v(u(q))+1080))
	Fn9018(m, ug, uh&2147483647)
	a = m.M
dx:
	if t9 != 0 {
		l = aD
		e = q
		X = cy
		O = cz
		z = cA
		P = cB
		Y = cC
		Z = cD
		aa = cE
		ab = cF
		A = cG
		Q = cH
		K = cI
		ac = cJ
		ad = cK
		ae = cL
		af = cM
		ag = bY
		ah = cN
		ai = cO
		aj = cP
		ak = cQ
		al = cR
		am = cS
		an = cT
		ao = cU
		ap = cV
		aq = cW
		ar = cX
		as = cY
		at = cZ
		au = c0
		av = c1
		R = dA
		s = bZ
		goto b
	}
	d = aD
	c = q
	r = cy
	aR = cz
	N = cA
	aS = cB
	aw = cC
	ax = cD
	C = cE
	aE = cF
	t = cG
	ay = cH
	w = cI
	E = cJ
	x = cK
	y = cL
	o = cM
	aT = bY
	aF = cN
	aG = cO
	az = cP
	aA = cQ
	aH = cR
	aB = cS
	aI = cT
	aC = cU
	aJ = cV
	aK = cW
	aL = cX
	aM = cY
	aN = cZ
	aO = c0
	aP = c1
	g = bZ
	ui = lQ
	D = bZ + 85
n:
	uj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9676, 1))))
	if uj != 1 {
		goto dy
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 9700, 4))) = -1
	*J(p.Add(a, v(u(d))+v(k[10]))) = 0
	uk = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if uk&15 != 0 {
		goto dz
	}
	lS = 0
	ul = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(lS), base.Ui32(i(10))))
	if ul == lS {
		goto dA
	}
dz:
	um = Fn9547(m, o, 0)
	a = m.M
dA:
	b1 = *I(p.Add(a, v(u(d))+3256))
	un = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 4)))
	if un != 0 {
		goto aI
	}
	lT = 0
	uo = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b1, i(12), 1)), 255, base.Ui32(lT), base.Ui32(i(1))))
	if uo == lT {
		goto aI
	}
dB:
	up = Fn9073(m)
	a = m.M
	uq = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b1, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if uq != 0 {
		goto dB
	}
aI:
	aW = *I(p.Add(a, u(b1)))
	c2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 1092, 1))) = b(c2)
	*I(p.Add(a, v(u(aW))+1088)) = c2
	*J(p.Add(a, v(u(aW))+1080)) = 0
	*B(p.Add(a, v(u(aW))+56)) = b(c2)
	*I(p.Add(a, v(u(aW))+52)) = c2
	*I(p.Add(a, u(aW))) = c2
	base.MemoryFill(m, aW+8, i(0), i(42))
	sU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 1104, 8))) = sU
	*J(p.Add(a, base.MemoryEA(m, v(u(aW+1112)), 0, 8))) = sU
	*I(p.Add(a, v(u(aW))+1096)) = 255
	ur = *I(p.Add(a, v(u(b1))+8))
	if ur != 0 {
		goto dC
	}
	us = 0
	base.AtomicStore32_8(m, b1, i(12), us)
dC:
	ut = Fn9550(m, o)
	a = m.M
dy:
	uu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9684, 1))) = b(uu)
	uv = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if uv&15 != 0 {
		goto dD
	}
	lU = 0
	uw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, N, i(4), 4))), base.Ui32(lU), base.Ui32(i(10))))
	if uw == lU {
		goto dE
	}
dD:
	ux = Fn9547(m, N, 0)
	a = m.M
dE:
	uy = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(1500), 4))), u(uy))
	uz = Fn9550(m, N)
	a = m.M
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1068, 4)))
	uA = 0
	N7 = *J(p.Add(a, k[11]))
	*J(p.Add(a, base.MemoryEA(m, v(u(dD)), 4316, 8))) = N7
	fc = *I(p.Add(a, v(u(dD))+v(k[9])))
	if fc == uA {
		goto dF
	}
	uB = *I(p.Add(a, base.MemoryEA(m, v(u(fc)), 0, 4)))
	uC = *I(p.Add(a, base.MemoryEA(m, v(u(uB)), 108, 4)))
	uD = m.T0[uC].(func(*base.Module, i) i)(m, fc)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, dD, i(3300), 4))), u(uD))
dF:
	*I(p.Add(a, base.MemoryEA(m, v(u(dD)), 6096, 4))) = 0
	lV = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 628, 4)))
	c3 = lV
aJ:
	fd = i(*S(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 1))))
	dE = c3 + 1
	lW = fd & 255
	if lW == 32 {
		c3 = dE
		goto aJ
	}
	if 4294967290 < u(fd+-14) {
		c3 = dE
		goto aJ
	}
	switch lW + -43 {
	case 0:
		lX = 1
		goto aK
	default:
	case 2:
		goto dG
	}
	lY = fd
	lZ = c3 + 0
	l1 = 1
dH:
	l2 = lY + -48
	if 9 < u(l2) {
		ff = 0
		goto dI
	}
	fe = lZ + 1
	l3 = l2
	l4 = 0
dJ:
	l5 = 10
	l6 = l4*l5 - l3
	uG = i(*S(p.Add(a, base.MemoryEA(m, v(u(fe)), 0, 1))))
	l7 = uG + -48
	if u(l7) < u(l5) {
		fe = fe + 1
		l3 = l7
		l4 = l6
		goto dJ
	}
	ff = l6
dI:
	if l1 != 0 {
		goto dK
	}
	l8 = ff
dL:
	l9 = 0
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(l9)
	uH = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	uI = i(*B(p.Add(a, base.MemoryEA(m, v(u(lV)), 0, 1))))
	uJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(uH+uI)), 1, 1))))
	if uJ&4 == l9 {
		goto dM
	}
	if 4 < l8 {
		goto dN
	}
dM:
	dF = 13117
	uK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	uL = *I(p.Add(a, base.MemoryEA(m, v(u(uK)), 1756, 4)))
	uM = *I(p.Add(a, base.MemoryEA(m, v(u(uL)), 52, 4)))
	fg = 0
	dG = -40
dO:
	ma = *I(p.Add(a, base.MemoryEA(m, v(u(dG+i(k[3]))), 0, 4)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(dG+i(k[4]))), 0, 4)))
	if dF < fh {
		goto aL
	}
	if ma+fh <= dF {
		goto aL
	}
	uN = *I(p.Add(a, base.MemoryEA(m, v(u(uM)), 4, 4)))
	mb = 2
	uO = *I(p.Add(a, base.MemoryEA(m, v(u(uN+(dF-fh)<<(uint(mb)%32)+fg<<(uint(mb)%32))), 0, 4)))
	md = uO
dP:
	*I(p.Add(a, v(u(c))+944)) = 284536
	uP = Fn9424(m, c+1072, md, c+944)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	dr = dF
o:
	Lg = *I(p.Add(a, u(d)))
	Lh = *I(p.Add(a, base.MemoryEA(m, v(u(Lg)), 0, 4)))
	*I(p.Add(a, v(u(c))+96)) = c + 1072
	r5 = 1
	m.T0[Lh].(func(*base.Module, i, i, i, i, i))(m, d, r5, dr, 202486, c+96)
	a = m.M
	Li = m.ExcPending
	if Li != 0 {
		goto a
	}
	aV = r5
e:
	r6 = 0
	if aV != 2 {
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = r6
		s = g
		goto b
	}
	kI = r6
dQ:
	Lj = *I(p.Add(a, v(u(d))+1492))
	Lk = Fn45817(m, Lj, d, 1455423)
	a = m.M
	Ll = m.ExcPending
	if Ll != 0 {
		goto a
	}
	if Lk != 0 {
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = kI
		s = g
		goto b
	}
	Lm = *I(p.Add(a, v(u(c))+1068))
	Ln = Fn45818(m, Lm, g, d, c+1036, 0, 18385008)
	a = m.M
	Lo = m.ExcPending
	if Lo != 0 {
		goto a
	}
	if Ln == 0 {
		goto n
	}
	l = d
	e = c
	X = r
	O = aR
	z = N
	P = aS
	Y = aw
	Z = ax
	aa = C
	ab = aE
	A = t
	Q = ay
	K = w
	ac = E
	ad = x
	ae = y
	af = o
	ag = aT
	ah = aF
	ai = aG
	aj = az
	ak = aA
	al = aH
	am = aB
	an = aI
	ao = aC
	ap = aJ
	aq = aK
	ar = aL
	as = aM
	at = aN
	au = aO
	av = aP
	R = kI
	s = g
	goto b
dR:
	lN = 433701
	goto dt
aH:
	lM = dC + 4
	if lM != 0 {
		e9 = lK + e9
		dC = lM
		goto ds
	}
	goto dR
dw:
	ub = i(m.ExcTag)
	N6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	uc = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 1083, 1))))
	if -1 < uc {
		goto dS
	}
	ud = *I(p.Add(a, v(u(q))+1072))
	ue = *I(p.Add(a, v(u(q))+1080))
	Fn9018(m, ud, ue&2147483647)
	a = m.M
dS:
	{
		m.ExcTag = u(ub)
		m.ExcVals[0] = v(N6)
		m.ExcPending = 1
	}
	goto a
aK:
	uF = i(*S(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 1))))
	lY = uF
	lZ = dE
	l1 = lX
	goto dH
dG:
	lX = 0
	goto aK
dK:
	l8 = 0 - ff
	goto dL
dN:
	uR = *I(p.Add(a, v(u(d))+v(k[13])))
	fi = uR + 1860
	uS = i(*B(p.Add(a, base.MemoryEA(m, v(u(fi)), 0, 1))))
	if uS&15 != 0 {
		goto dT
	}
	me = 0
	uT = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, fi, i(4), 4))), base.Ui32(me), base.Ui32(i(10))))
	if uT == me {
		goto dU
	}
dT:
	uU = Fn9547(m, fi, 0)
	a = m.M
dU:
	uV = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if uV&15 != 0 {
		goto dV
	}
	mf = 0
	uW = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(mf), base.Ui32(i(10))))
	if uW == mf {
		goto dW
	}
dV:
	uX = Fn9547(m, o, 0)
	a = m.M
dW:
	mg = Fn52206(m, 312, 24)
	a = m.M
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	mh = Fn44066(m, mg)
	a = m.M
	uZ = m.ExcPending
	if uZ != 0 {
		goto dX
	}
	fj = *I(p.Add(a, v(u(d))+v(k[14])))
	if fj == 0 {
		goto dY
	}
	u1 = *I(p.Add(a, base.MemoryEA(m, v(u(fj)), 0, 4)))
	u2 = *I(p.Add(a, base.MemoryEA(m, v(u(u1)), 4, 4)))
	m.T0[u2].(func(*base.Module, i))(m, fj)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
dY:
	*I(p.Add(a, v(u(d))+v(k[14]))) = mh
	u4 = *I(p.Add(a, base.MemoryEA(m, v(u(mh)), 220, 4)))
	u5 = *I(p.Add(a, v(u(d))+v(k[13])))
	u6 = *I(p.Add(a, base.MemoryEA(m, v(u(u5)), 5100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(u4)), 0, 4))) = u6
	u7 = Fn9550(m, o)
	a = m.M
	u8 = *I(p.Add(a, v(u(d))+v(k[13])))
	u9 = Fn9550(m, u8+1860)
	a = m.M
	mi = 0
	va = Fn28621(m, g, 1472044, 23)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	if va != 0 {
		bk = mi
		goto aM
	}
	b2 = Fn28679(m, g)
	a = m.M
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	if b2 == 0 {
		bk = mi
		goto aM
	}
	mj = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 28, 4)))
	if mj != 0 {
		goto dZ
	}
	dH = *I(p.Add(a, v(u(b2))+24))
	mk = 2014
	if dH == 0 {
		goto d0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dH)), 80, 4))) = mk
	vd = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	ve = Fn9472(m, dH+85, vd)
	a = m.M
	vf = Fn9472(m, dH+597, 1081172)
	a = m.M
aN:
	bk = b2
aM:
	vk = *I(p.Add(a, v(u(d))+1492))
	vl = base.AtomicLoad32_8u(m, d, i(1497))
	if vl != 0 {
		aQ = bk
		goto d
	}
	vm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if vm != 0 {
		aQ = bk
		goto d
	}
	vn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, vk, i(6288), 4)))))
	if vn != 0 {
		aQ = bk
		goto d
	}
	b3 = *I(p.Add(a, v(u(g))+80))
	dI = 1
	if 2001 < b3 {
		goto d1
	}
	switch b3 + -1159 {
	case 0, 2:
		c4 = dI
		goto p
	case 1:
		goto q
	default:
	}
	if b3 == 1040 {
		c4 = dI
		goto p
	}
	if b3 != 1053 {
		goto q
	}
	c4 = dI
p:
	if c4 == 0 {
		goto d2
	}
	vo = *I(p.Add(a, u(d)))
	vp = *I(p.Add(a, base.MemoryEA(m, v(u(vo)), 0, 4)))
	*I(p.Add(a, v(u(c))+64)) = D
	m.T0[vp].(func(*base.Module, i, i, i, i, i))(m, d, 2, b3, 189737, c+64)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	dq = bk
T:
	if dq == 0 {
		goto aO
	}
	Fn28624(m, dq)
	a = m.M
	K7 = m.ExcPending
	if K7 != 0 {
		goto a
	}
aO:
	K8 = 1
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(K8)
r:
	aV = 2
	goto e
d3:
	md = 433701
	goto dP
aL:
	mc = dG + 4
	if mc != 0 {
		fg = ma + fg
		dG = mc
		goto dO
	}
	goto d3
dX:
	u0 = i(m.ExcTag)
	N8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, mg)
	a = m.M
	{
		m.ExcTag = u(u0)
		m.ExcVals[0] = v(N8)
		m.ExcPending = 1
	}
	goto a
aP:
	Fn28624(m, r3)
	a = m.M
	Lf = m.ExcPending
	if Lf != 0 {
		goto a
	}
	dr = r4
	goto o
aQ:
	if kG == 0 {
		dr = kH
		goto o
	}
	r3 = kG
	r4 = kH
	goto aP
U:
	*I(p.Add(a, v(u(c))+116)) = D
	*I(p.Add(a, v(u(c))+112)) = kF
	La = Fn9424(m, c+1072, 190204, c+112)
	a = m.M
	Lb = m.ExcPending
	if Lb != 0 {
		goto a
	}
	Lc = Fn28679(m, g)
	a = m.M
	Ld = m.ExcPending
	if Ld != 0 {
		goto a
	}
	Fn28624(m, Lc)
	a = m.M
	Le = m.ExcPending
	if Le != 0 {
		goto a
	}
	kG = kE
	kH = 13117
	goto aQ
d:
	r2 = 2
	if aQ == 0 {
		aV = r2
		goto e
	}
	Fn28624(m, aQ)
	a = m.M
	K9 = m.ExcPending
	if K9 != 0 {
		goto a
	}
	aV = r2
	goto e
aR:
	mx = 0
	vY = Fn28621(m, g, 965282, 25)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	if vY != 0 {
		aZ = mx
		goto aS
	}
	bt = Fn28679(m, g)
	a = m.M
	v0 = m.ExcPending
	if v0 != 0 {
		goto a
	}
	if bt == 0 {
		aZ = mx
		goto aS
	}
	my = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 28, 4)))
	if my != 0 {
		goto d4
	}
	dK = *I(p.Add(a, v(u(bt))+24))
	mz = 2014
	if dK == 0 {
		goto d5
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dK)), 80, 4))) = mz
	v1 = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	v2 = Fn9472(m, dK+85, v1)
	a = m.M
	v3 = Fn9472(m, dK+597, 1081172)
	a = m.M
aT:
	aZ = bt
aS:
	v8 = *I(p.Add(a, v(u(g))+80))
	if v8 == 1193 {
		goto d6
	}
	v9 = *I(p.Add(a, v(u(d))+1492))
	wa = base.AtomicLoad32_8u(m, d, i(1497))
	if wa != 0 {
		aQ = aZ
		goto d
	}
	wb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if wb != 0 {
		aQ = aZ
		goto d
	}
	wc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, v9, i(6288), 4)))))
	if wc != 0 {
		aQ = aZ
		goto d
	}
	bu = *I(p.Add(a, v(u(g))+80))
	dL = 1
	if 2001 < bu {
		goto d7
	}
	switch bu + -1159 {
	case 0, 2:
		c6 = dL
		goto s
	case 1:
		goto t
	default:
	}
	if bu == 1040 {
		c6 = dL
		goto s
	}
	if bu != 1053 {
		goto t
	}
	c6 = dL
s:
	if c6 == 0 {
		goto d8
	}
	wd = *I(p.Add(a, u(d)))
	we = *I(p.Add(a, base.MemoryEA(m, v(u(wd)), 0, 4)))
	*I(p.Add(a, v(u(c))+880)) = D
	m.T0[we].(func(*base.Module, i, i, i, i, i))(m, d, 2, bu, 189988, c+880)
	a = m.M
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
	dq = aZ
	goto T
aU:
	Fn28624(m, mw)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	goto aR
d9:
	vV = Fn9629(m, aY)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	if bk == 0 {
		goto aR
	}
	mw = bk
	goto aU
ea:
	vM = i(*B(p.Add(a, u(o))))
	if vM&15 != 0 {
		goto eb
	}
	mv = 0
	vN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(mv), base.Ui32(i(10))))
	if vN == mv {
		goto ec
	}
eb:
	vO = Fn9547(m, o, 0)
	a = m.M
ec:
	vP = m.G0
	c5 = vP - 16
	m.G0 = c5
	*J(p.Add(a, base.MemoryEA(m, v(u(c5)), 8, 8))) = 0
	sV = 1000000000
	vQ = Fn9115(m, 0, sV, c5+8)
	a = m.M
	Oa = *J(p.Add(a, v(u(c5))+8))
	Ob = base.I64_div_u_s(Oa, sV)
	m.G0 = c5 + 16
	vR = *I(p.Add(a, base.MemoryEA(m, v(u(ml)), 0, 4)))
	vS = Fn9460(m, vR, 0, 10)
	a = m.M
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+v(k[15]))) = base.I32_wrap_i64(Ob) - vS
	vU = Fn9550(m, o)
	a = m.M
	mw = b2
	goto aU
dZ:
	vi = *I(p.Add(a, base.MemoryEA(m, v(u(mj)), 20, 4)))
	ml = m.T0[vi].(func(*base.Module, i) i)(m, b2)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	if ml != 0 {
		goto ea
	}
	goto aN
d0:
	*I(p.Add(a, k[16])) = mk
	vg = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	vh = Fn9472(m, 18366176, vg)
	a = m.M
	goto aN
d2:
	vr = i(*B(p.Add(a, u(o))))
	if vr&15 != 0 {
		goto ed
	}
	mn = 0
	vs = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(mn), base.Ui32(i(10))))
	if vs == mn {
		goto ee
	}
ed:
	vt = Fn9547(m, o, 0)
	a = m.M
ee:
	*I(p.Add(a, v(u(d))+v(k[15]))) = 0
	vu = Fn9550(m, o)
	a = m.M
	aY = Fn9626(m, c+2112)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	vw = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	fk = 0
	mo = Fn64572(m, vw, 65536, fk, fk)
	a = m.M
	if mo == fk {
		goto ef
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(mo)), 0, 8))) = 2
ef:
	vx = *I(p.Add(a, u(aY)))
	fl = 0
	mp = Fn64572(m, vx, 2, fl, fl)
	a = m.M
	if mp == fl {
		goto eg
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(mp)), 0, 8))) = 10551
eg:
	bs = 35
eh:
	mq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs+i(k[7]))), 0, 1))))
	if mq == 47 {
		goto aV
	}
	if mq == 92 {
		goto aV
	}
	bs = bs + -1
	goto eh
q:
	c4 = 0
	goto p
d1:
	mm = b3 + -2002
	if 11 < u(mm) {
		goto q
	}
	if i(1)<<(uint(mm)%32)&2067 != 0 {
		c4 = dI
		goto p
	}
	goto q
aV:
	fm = 0
	if (bs+-3)&-5 != 17 {
		b4 = fm
		goto V
	}
	vy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs+i(k[17]))), 0, 1))))
	if vy != 112 {
		b4 = fm
		goto V
	}
	vz = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs+i(k[18]))), 0, 1))))
	if vz != 108 {
		b4 = fm
		goto V
	}
	vA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs+i(k[19]))), 0, 1))))
	if vA == 95 {
		goto ei
	}
	mr = 0
ej:
	b4 = mr
V:
	if b4 == 0 {
		goto aW
	}
	vB = *I(p.Add(a, u(aY)))
	fn = 0
	fo = Fn64572(m, vB, 512, fn, fn)
	a = m.M
	if fo == fn {
		goto aW
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fo)), 0, 4))) = b4
	vC = Fn9478(m, b4)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(fo)), 4, 4))) = vC
aW:
	vD = *I(p.Add(a, u(aY)))
	fp = 0
	ms = Fn64572(m, vD, 128, fp, fp)
	a = m.M
	if ms == fp {
		goto ek
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ms)), 0, 8))) = 2773
ek:
	dJ = 31
el:
	mt = i(*B(p.Add(a, base.MemoryEA(m, v(u(dJ+i(k[19]))), 0, 1))))
	if mt == 47 {
		goto aX
	}
	if mt == 92 {
		goto aX
	}
	fq = -1
	mu = dJ + fq
	if mu != fq {
		dJ = mu
		goto el
	}
	fr = fq
em:
	vE = *I(p.Add(a, u(aY)))
	fs = 0
	ft = Fn64572(m, vE, 64, fs, fs)
	a = m.M
	if ft == fs {
		goto en
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ft)), 4, 4))) = 30 - fr
	*I(p.Add(a, u(ft))) = fr + 519067
en:
	vF = *I(p.Add(a, u(aY)))
	fu = 0
	fv = Fn64572(m, vF, 256, fu, fu)
	a = m.M
	if fv == fu {
		goto eo
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fv)), 4, 4))) = 28
	*I(p.Add(a, u(fv))) = 317455
eo:
	vG = *I(p.Add(a, v(u(g))+80))
	*I(p.Add(a, v(u(c))+932)) = vG
	*I(p.Add(a, v(u(c))+928)) = D
	vH = Fn9627(m, aY, 10551, c+928)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto ep
	}
	goto d9
ei:
	mr = 305676
	goto ej
ep:
	vJ = i(m.ExcTag)
	N9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	vK = Fn9629(m, aY)
	a = m.M
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	{
		m.ExcTag = u(vJ)
		m.ExcVals[0] = v(N9)
		m.ExcPending = 1
	}
	goto a
aX:
	fr = dJ
	goto em
aY:
	wz = *I(p.Add(a, v(u(d))+v(k[20])))
	if wz != 0 {
		goto aZ
	}
	mI = *I(p.Add(a, v(u(d))+v(k[21])))
	wA = *I(p.Add(a, base.MemoryEA(m, v(u(mI)), 12, 4)))
	mJ = *I(p.Add(a, v(u(mI))+4))
	if mJ < 0 {
		goto eq
	}
	mK = mJ
er:
	if mK == 0 {
		goto aZ
	}
	dO = 13117
	wB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	wC = *I(p.Add(a, base.MemoryEA(m, v(u(wB)), 1756, 4)))
	wD = *I(p.Add(a, base.MemoryEA(m, v(u(wC)), 52, 4)))
	fy = 0
	dP = -40
es:
	mL = *I(p.Add(a, base.MemoryEA(m, v(u(dP+i(k[3]))), 0, 4)))
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(dP+i(k[4]))), 0, 4)))
	if dO < fz {
		goto a0
	}
	if mL+fz <= dO {
		goto a0
	}
	wE = *I(p.Add(a, base.MemoryEA(m, v(u(wD)), 4, 4)))
	mM = 2
	wF = *I(p.Add(a, base.MemoryEA(m, v(u(wE+(dO-fz)<<(uint(mM)%32)+fy<<(uint(mM)%32))), 0, 4)))
	mO = wF
et:
	*I(p.Add(a, v(u(c))+864)) = 1311365
	wG = Fn9424(m, c+1072, mO, c+864)
	a = m.M
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	dr = dO
	goto o
a1:
	Fn28624(m, mH)
	a = m.M
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	goto aY
a2:
	mH = bt
	goto a1
d8:
	*I(p.Add(a, v(u(c))+900)) = D
	*I(p.Add(a, v(u(c))+896)) = 1300603
	ww = Fn9424(m, c+1072, 190204, c+896)
	a = m.M
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	kG = aZ
	kH = bu
	goto aQ
d6:
	wt = *I(p.Add(a, u(d)))
	wu = *I(p.Add(a, base.MemoryEA(m, v(u(wt)), 0, 4)))
	m.T0[wu].(func(*base.Module, i, i, i, i, i))(m, d, 2, 13128, 1378412, 0)
	a = m.M
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	if aZ == 0 {
		goto aY
	}
	mH = aZ
	goto a1
eu:
	wg = 0
	wh = *I(p.Add(a, k[22]))
	wi = *I(p.Add(a, base.MemoryEA(m, v(u(mA)), 0, 4)))
	mC = Fn9460(m, wi, wg, 10)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+v(k[20]))) = mC
	if wh != mC {
		goto a2
	}
	wk = *I(p.Add(a, v(u(d))+v(k[13])))
	wl = i(*B(p.Add(a, base.MemoryEA(m, v(u(wk)), 1848, 1))))
	if wl != 0 {
		goto a2
	}
	dM = 13117
	wm = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	wn = *I(p.Add(a, base.MemoryEA(m, v(u(wm)), 1756, 4)))
	wo = *I(p.Add(a, base.MemoryEA(m, v(u(wn)), 52, 4)))
	fw = 0
	dN = -40
ev:
	mD = *I(p.Add(a, base.MemoryEA(m, v(u(dN+i(k[3]))), 0, 4)))
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(dN+i(k[4]))), 0, 4)))
	if dM < fx {
		goto a3
	}
	if mD+fx <= dM {
		goto a3
	}
	wp = *I(p.Add(a, base.MemoryEA(m, v(u(wo)), 4, 4)))
	mE = 2
	wq = *I(p.Add(a, base.MemoryEA(m, v(u(wp+(dM-fx)<<(uint(mE)%32)+fw<<(uint(mE)%32))), 0, 4)))
	mG = wq
ew:
	*I(p.Add(a, v(u(c))+912)) = 1380157
	wr = Fn9424(m, c+1072, mG, c+912)
	a = m.M
	ws = m.ExcPending
	if ws != 0 {
		goto a
	}
	r3 = bt
	r4 = dM
	goto aP
d4:
	v6 = *I(p.Add(a, base.MemoryEA(m, v(u(my)), 20, 4)))
	mA = m.T0[v6].(func(*base.Module, i) i)(m, bt)
	a = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	if mA != 0 {
		goto eu
	}
	goto aT
d5:
	*I(p.Add(a, k[16])) = mz
	v4 = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	v5 = Fn9472(m, 18366176, v4)
	a = m.M
	goto aT
t:
	c6 = 0
	goto s
d7:
	mB = bu + -2002
	if 11 < u(mB) {
		goto t
	}
	if i(1)<<(uint(mB)%32)&2067 != 0 {
		c6 = dL
		goto s
	}
	goto t
ex:
	mG = 433701
	goto ew
a3:
	mF = dN + 4
	if mF != 0 {
		fw = mD + fw
		dN = mF
		goto ev
	}
	goto ex
aZ:
	tf = *F(p.Add(a, v(u(d))+v(k[23])))
	if base.F32_eq(tf, f(0)) != 0 {
		goto a4
	}
	ln = base.I64_trunc_sat_f32_u(base.F32_mul(tf, f(1e+09)))
	mP = c + 976
	wI = m.G0
	fA = wI - 16
	m.G0 = fA
	if -1 < ln {
		du = ln
		dQ = mP
		goto ey
	}
	wJ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(mP)), 0, 1))) = b(wJ)
	du = 0 - ln
	dQ = c + 977
ey:
	mQ = Fn65655(m, fA+15, du)
	a = m.M
	fB = dQ + mQ
	if mQ&1 != 0 {
		goto ez
	}
	fC = fB
	sY = du
eA:
	if u(fC) <= u(dQ) {
		goto eB
	}
	mS = fC
	lo = sY
eC:
	fD = mS + -2
	sZ = 100
	s0 = base.I64_div_u_s(lo, sZ)
	wL = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(lo-s0*sZ)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fD)), 0, 2))) = h(wL)
	if u(dQ) < u(fD) {
		mS = fD
		lo = s0
		goto eC
	}
eB:
	wM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(fB)), 0, 1))) = b(wM)
	m.G0 = fA + 16
	mT = c + 976
	*I(p.Add(a, v(u(c))+852)) = mT
	*I(p.Add(a, v(u(c))+848)) = mT
	wN = Fn9424(m, c+2112, 11018880, c+848)
	a = m.M
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	mU = c + 2112
	wP = Fn9478(m, mU)
	a = m.M
	wQ = Fn28621(m, g, mU, wP)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	if wQ == 0 {
		goto eD
	}
	wS = *I(p.Add(a, v(u(d))+1492))
	wT = base.AtomicLoad32_8u(m, d, i(1497))
	if wT != 0 {
		goto r
	}
	wU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if wU != 0 {
		goto r
	}
	wV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, wS, i(6288), 4)))))
	if wV != 0 {
		goto r
	}
	b5 = *I(p.Add(a, v(u(g))+80))
	dR = 1
	if 2001 < b5 {
		goto eE
	}
	switch b5 + -1159 {
	case 0, 2:
		c7 = dR
		goto u
	case 1:
		goto v
	default:
	}
	if b5 == 1040 {
		c7 = dR
		goto u
	}
	if b5 != 1053 {
		goto v
	}
	c7 = dR
u:
	if c7 != 0 {
		goto eF
	}
	*I(p.Add(a, v(u(c))+836)) = D
	*I(p.Add(a, v(u(c))+832)) = 1300479
	wW = Fn9424(m, c+1072, 190204, c+832)
	a = m.M
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	wY = Fn28679(m, g)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
	Fn28624(m, wY)
	a = m.M
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	dr = 13117
	goto o
eq:
	mK = wA
	goto er
eG:
	mO = 433701
	goto et
a0:
	mN = dP + 4
	if mN != 0 {
		fy = mL + fy
		dP = mN
		goto es
	}
	goto eG
a4:
	base.MemoryCopy(m, c+2112, i(11018960), i(107))
	*I(p.Add(a, v(u(d))+v(k[24]))) = 255
	xa = Fn28621(m, g, c+2112, 106)
	a = m.M
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	if xa == 0 {
		goto eH
	}
	mW = 0
	*I(p.Add(a, v(u(d))+v(k[24]))) = mW
	xc = *I(p.Add(a, v(u(d))+1492))
	xd = base.AtomicLoad32_8u(m, d, i(1497))
	if xd != 0 {
		aQ = mW
		goto d
	}
	fE = 0
	xe = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, fE, i(17704340), 4)))))
	if xe != 0 {
		aQ = fE
		goto d
	}
	xf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, xc, i(6288), 4)))))
	if xf != 0 {
		aQ = fE
		goto d
	}
	bv = *I(p.Add(a, v(u(g))+80))
	if bv == 1193 {
		goto eI
	}
	dS = 1
	if 2001 < bv {
		goto eJ
	}
	switch bv + -1159 {
	case 0, 2:
		c8 = dS
		goto w
	case 1:
		goto x
	default:
	}
	if bv == 1040 {
		c8 = dS
		goto w
	}
	if bv != 1053 {
		goto x
	}
	c8 = dS
w:
	if c8 != 0 {
		goto eK
	}
	kE = 0
	kF = 1300357
	goto U
ez:
	mR = fB + -1
	sW = 10
	sX = base.I64_div_u_s(du, sW)
	wK = base.I32_wrap_i64(du-sX*sW) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(mR)), 0, 1))) = b(wK)
	fC = mR
	sY = sX
	goto eA
eD:
	w7 = Fn28679(m, g)
	a = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	Fn28624(m, w7)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	goto a4
eF:
	w1 = *I(p.Add(a, u(d)))
	w2 = *I(p.Add(a, base.MemoryEA(m, v(u(w1)), 0, 4)))
	*I(p.Add(a, v(u(c))+816)) = D
	m.T0[w2].(func(*base.Module, i, i, i, i, i))(m, d, 2, b5, 189828, c+816)
	a = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	w4 = Fn28679(m, g)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	Fn28624(m, w4)
	a = m.M
	w6 = m.ExcPending
	if w6 != 0 {
		goto a
	}
	goto aO
v:
	c7 = 0
	goto u
eE:
	mV = b5 + -2002
	if 11 < u(mV) {
		goto v
	}
	if i(1)<<(uint(mV)%32)&2067 != 0 {
		c7 = dR
		goto u
	}
	goto v
W:
	K0 = *I(p.Add(a, v(u(d))+1492))
	K1 = base.AtomicLoad32_8u(m, d, i(1497))
	if K1 != 0 {
		aQ = bT
		goto d
	}
	K2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if K2 != 0 {
		aQ = bT
		goto d
	}
	K3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K0, i(6288), 4)))))
	if K3 != 0 {
		aQ = bT
		goto d
	}
	ct = *I(p.Add(a, v(u(g))+80))
	eP = 1
	if 2001 < ct {
		goto eL
	}
	switch ct + -1159 {
	case 0, 2:
		dp = eP
		goto y
	case 1:
		goto z
	default:
	}
	if ct == 1040 {
		dp = eP
		goto y
	}
	if ct != 1053 {
		goto z
	}
	dp = eP
y:
	if dp != 0 {
		goto eM
	}
	kE = bT
	kF = 1230840
	goto U
X:
	bT = bw
	goto W
eN:
	KV = Fn9629(m, a0)
	a = m.M
	KW = m.ExcPending
	if KW != 0 {
		goto a
	}
	KX = Fn28679(m, aU)
	a = m.M
	KY = m.ExcPending
	if KY != 0 {
		goto a
	}
	Fn28624(m, KX)
	a = m.M
	KZ = m.ExcPending
	if KZ != 0 {
		goto a
	}
	goto r
a5:
	f4 = 0
	yV = *I(p.Add(a, k[25]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2136)), 0, 4))) = yV
	Od = *J(p.Add(a, k[26]))
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = Od
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(f4)
	Oe = *J(p.Add(a, k[27]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2120, 8))) = Oe
	Of = *J(p.Add(a, k[28]))
	*J(p.Add(a, v(u(c))+2112)) = Of
	yW = Fn28621(m, g, c+2112, 27)
	a = m.M
	yX = m.ExcPending
	if yX != 0 {
		goto a
	}
	if yW != 0 {
		f6 = f4
		goto a6
	}
	bA = Fn28679(m, g)
	a = m.M
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	if bA == 0 {
		f6 = f4
		goto a6
	}
	nL = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 28, 4)))
	if nL != 0 {
		goto eO
	}
	d2 = *I(p.Add(a, v(u(bA))+24))
	nM = 2014
	if d2 == 0 {
		goto eP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d2)), 80, 4))) = nM
	yZ = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	y0 = Fn9472(m, d2+85, yZ)
	a = m.M
	y1 = Fn9472(m, d2+597, 1081172)
	a = m.M
a7:
	f6 = bA
a6:
	bB = *I(p.Add(a, v(u(g))+80))
	if bB == 1193 {
		goto eQ
	}
	d3 = 1
	if 2001 < bB {
		goto eR
	}
	switch bB + -1159 {
	case 0, 2:
		dd = d3
		goto A
	case 1:
		goto B
	default:
	}
	if bB == 1040 {
		dd = d3
		goto A
	}
	if bB != 1053 {
		goto B
	}
	dd = d3
A:
	if dd == 0 {
		goto eS
	}
	y6 = *I(p.Add(a, u(d)))
	y7 = *I(p.Add(a, base.MemoryEA(m, v(u(y6)), 0, 4)))
	*I(p.Add(a, v(u(c))+640)) = D
	nO = 2
	m.T0[y7].(func(*base.Module, i, i, i, i, i))(m, d, nO, bB, 190031, c+640)
	a = m.M
	y8 = m.ExcPending
	if y8 != 0 {
		goto a
	}
	y9 = 1
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(y9)
	gQ = nO
a8:
	gR = f6
	gS = gQ
eT:
	if gR == 0 {
		gT = gS
		goto eU
	}
	ot = gR
	ou = gS
eV:
	Fn28624(m, ot)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto a
	}
	gT = ou
eU:
	if gT != 0 {
		aV = gT
		goto e
	}
	gU = 0
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(gU)
	ov = 17711136
	*I(p.Add(a, v(u(c))+612)) = ov
	*I(p.Add(a, v(u(c))+608)) = ov
	AT = Fn9424(m, c+2112, 1489315, c+608)
	a = m.M
	AU = m.ExcPending
	if AU != 0 {
		goto a
	}
	d9 = 1
	ow = c + 2112
	AV = Fn9478(m, ow)
	a = m.M
	AW = Fn28621(m, g, ow, AV)
	a = m.M
	AX = m.ExcPending
	if AX != 0 {
		goto a
	}
	if AW == 0 {
		df = d9
		dg = gU
		goto C
	}
	AY = *I(p.Add(a, v(u(d))+1492))
	AZ = base.AtomicLoad32_8u(m, d, i(1497))
	if AZ != 0 {
		df = d9
		dg = gU
		goto C
	}
	gV = 0
	A0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, gV, i(17704340), 4)))))
	if A0 != 0 {
		df = d9
		dg = gV
		goto C
	}
	A1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, AY, i(6288), 4)))))
	if A1 != 0 {
		df = d9
		dg = gV
		goto C
	}
	bF = *I(p.Add(a, v(u(g))+80))
	if bF == 0 {
		goto a9
	}
	ea = 1
	if 2001 < bF {
		goto eW
	}
	switch bF + -1159 {
	case 0, 2:
		de = ea
		goto D
	case 1:
		goto E
	default:
	}
	if bF == 1040 {
		de = ea
		goto D
	}
	if bF != 1053 {
		goto E
	}
	de = ea
D:
	if de == 0 {
		goto a9
	}
	A2 = *I(p.Add(a, u(d)))
	A3 = *I(p.Add(a, base.MemoryEA(m, v(u(A2)), 0, 4)))
	*I(p.Add(a, v(u(c))+596)) = D
	*I(p.Add(a, v(u(c))+592)) = c + 2112
	oy = 2
	m.T0[A3].(func(*base.Module, i, i, i, i, i))(m, d, oy, bF, 1403366, c+592)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	A5 = 1
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(A5)
	oE = oy
eX:
	df = 0
	dg = oE
C:
	Bg = Fn28679(m, g)
	a = m.M
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	Fn28624(m, Bg)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	if df == 0 {
		aV = dg
		goto e
	}
	Bj = i(*B(p.Add(a, v(u(d))+v(k[29]))))
	if Bj != 1 {
		a4 = 0
		goto eY
	}
	ec = Fn45550(m, g, d)
	a = m.M
	Bk = m.ExcPending
	if Bk != 0 {
		goto a
	}
	switch ec + -1 {
	case 0, 2:
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = ec
		s = g
		goto b
	case 1:
		kI = ec
		goto dQ
	default:
		a4 = ec
	}
eY:
	Bl = i(*B(p.Add(a, v(u(d))+v(k[30]))))
	if Bl != 1 {
		goto eZ
	}
	a5 = Fn9626(m, c+1072)
	a = m.M
	Bm = m.ExcPending
	if Bm != 0 {
		goto a
	}
	Bn = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	gZ = 0
	oF = Fn64572(m, Bn, 65536, gZ, gZ)
	a = m.M
	if oF == gZ {
		goto e0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(oF)), 0, 8))) = 0
e0:
	Bo = *I(p.Add(a, u(a5)))
	g0 = 0
	oG = Fn64572(m, Bo, 2, g0, g0)
	a = m.M
	if oG == g0 {
		goto e1
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(oG)), 0, 8))) = 14002
e1:
	bG = 35
e2:
	oH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG+i(k[7]))), 0, 1))))
	if oH == 47 {
		goto ba
	}
	if oH == 92 {
		goto ba
	}
	bG = bG + -1
	goto e2
eK:
	yP = *I(p.Add(a, u(d)))
	yQ = *I(p.Add(a, base.MemoryEA(m, v(u(yP)), 0, 4)))
	*I(p.Add(a, v(u(c))+804)) = D
	*I(p.Add(a, v(u(c))+800)) = c + 2112
	m.T0[yQ].(func(*base.Module, i, i, i, i, i))(m, d, 2, bv, 189692, c+800)
	a = m.M
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
	yS = Fn28679(m, g)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	Fn28624(m, yS)
	a = m.M
	yU = m.ExcPending
	if yU != 0 {
		goto a
	}
	dq = 0
	goto T
bb:
	fQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18380632), 4)))))
	aU = *I(p.Add(a, v(u(d))+v(k[31])))
	xE = Fn28621(m, aU, 948349, 25)
	a = m.M
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	xG = *I(p.Add(a, v(u(d))+1492))
	xH = base.AtomicLoad32_8u(m, d, i(1497))
	if xH != 0 {
		goto bc
	}
	xI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if xI != 0 {
		goto bc
	}
	xJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, xG, i(6288), 4)))))
	if xJ == 0 {
		goto e3
	}
bc:
	a0 = Fn9626(m, c+2112)
	a = m.M
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	xL = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	fR = 0
	nj = Fn64572(m, xL, 65536, fR, fR)
	a = m.M
	if nj == fR {
		goto e4
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(nj)), 0, 8))) = 3
e4:
	xM = *I(p.Add(a, u(a0)))
	fS = 0
	nk = Fn64572(m, xM, 2, fS, fS)
	a = m.M
	if nk == fS {
		goto e5
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(nk)), 0, 8))) = 10548
e5:
	bx = 35
e6:
	nl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx+i(k[7]))), 0, 1))))
	if nl == 47 {
		goto bd
	}
	if nl == 92 {
		goto bd
	}
	bx = bx + -1
	goto e6
eI:
	xB = *I(p.Add(a, u(d)))
	xC = *I(p.Add(a, base.MemoryEA(m, v(u(xB)), 0, 4)))
	*I(p.Add(a, v(u(c))+788)) = D
	*I(p.Add(a, v(u(c))+784)) = c + 2112
	m.T0[xC].(func(*base.Module, i, i, i, i, i))(m, d, 2, 1193, 189692, c+784)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	goto bb
eH:
	xg = Fn28679(m, g)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	Fn28624(m, xg)
	a = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	mY = 0
	xj = Fn28621(m, g, 298447, 30)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	if xj != 0 {
		bT = mY
		goto W
	}
	bw = Fn28679(m, g)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	if bw == 0 {
		bT = mY
		goto W
	}
	mZ = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 28, 4)))
	if mZ != 0 {
		goto e7
	}
	dT = *I(p.Add(a, v(u(bw))+24))
	m0 = 2014
	if dT == 0 {
		goto e8
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dT)), 80, 4))) = m0
	xm = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	xn = Fn9472(m, dT+85, xm)
	a = m.M
	xo = Fn9472(m, dT+597, 1081172)
	a = m.M
e9:
	goto X
x:
	c8 = 0
	goto w
eJ:
	mX = bv + -2002
	if 11 < u(mX) {
		goto x
	}
	if i(1)<<(uint(mX)%32)&2067 != 0 {
		c8 = dS
		goto w
	}
	goto x
e7:
	xr = *I(p.Add(a, base.MemoryEA(m, v(u(mZ)), 20, 4)))
	m1 = m.T0[xr].(func(*base.Module, i) i)(m, bw)
	a = m.M
	xs = m.ExcPending
	if xs != 0 {
		goto a
	}
	if m1 == 0 {
		goto X
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(m1)), 0, 4)))
	if c9 == 0 {
		goto X
	}
	xt = 14843736
	xu = *I(p.Add(a, base.MemoryEA(m, 14843736, 0, 4)))
	if xu != 0 {
		goto fa
	}
	fP = 0
be:
	ni = fP + -1
	*I(p.Add(a, v(u(d))+v(k[24]))) = ni
	if ni != 255 {
		goto fb
	}
	kE = bw
	kF = 1348642
	goto U
e8:
	*I(p.Add(a, k[16])) = m0
	xp = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	xq = Fn9472(m, 18366176, xp)
	a = m.M
	goto e9
fa:
	m2 = *I(p.Add(a, base.MemoryEA(m, 14843736, 8, 4)))
	m3 = *I(p.Add(a, base.MemoryEA(m, v(u(m2)), 0, 4)))
	if m3 != 0 {
		goto fc
	}
	nh = 0
fd:
	fN = 0
	if nh == fN {
		fO = fN
		goto bf
	}
	xz = i(*B(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 1))))
	if xz == 0 {
		fO = fN
		goto bf
	}
	fO = -1
bf:
	fP = fO
	goto be
fc:
	fF = 0
	m4 = *I(p.Add(a, base.MemoryEA(m, 44, 15078284, 4)))
	m5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 1))))
	fG = m3
	dU = fF
	fH = fF
fe:
	if m5&255 != 0 {
		goto ff
	}
	nb = c9
	nc = fG
fg:
	xx = i(*B(p.Add(a, base.MemoryEA(m, v(u(nc)), 0, 1))))
	fL = nb
	nd = xx
fh:
	if nd&255 != 0 {
		goto fi
	}
	fM = fL
fj:
	ne = i(*B(p.Add(a, base.MemoryEA(m, v(u(fM)), 0, 1))))
	if ne == 32 {
		goto fk
	}
	if ne == 0 {
		goto fl
	}
	dV = dU
bg:
	nf = fH + 1
	ng = *I(p.Add(a, base.MemoryEA(m, v(u(m2+nf<<2)), 0, 4)))
	if ng != 0 {
		fG = ng
		dU = dV
		fH = nf
		goto fe
	}
	nh = dV
	goto fd
ff:
	fI = c9
	fJ = fG
	m6 = m5
fm:
	xv = i(*B(p.Add(a, base.MemoryEA(m, v(u(m4+m6&255)), 0, 1))))
	m7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(fJ)), 0, 1))))
	xw = i(*B(p.Add(a, base.MemoryEA(m, v(u(m4+m7)), 0, 1))))
	if xv != xw {
		fL = fI
		nd = m7
		goto fh
	}
	m8 = 1
	m9 = fJ + m8
	fK = fI + m8
	na = i(*B(p.Add(a, base.MemoryEA(m, v(u(fK)), 0, 1))))
	if na != 0 {
		fI = fK
		fJ = m9
		m6 = na
		goto fm
	}
	nb = fK
	nc = m9
	goto fg
fi:
	xy = i(*B(p.Add(a, base.MemoryEA(m, v(u(fL)), 0, 1))))
	if xy != 0 {
		dV = dU
		goto bg
	}
	dV = dU + fF
	goto bg
fk:
	fM = fM + 1
	goto fj
fl:
	fP = fH + 1
	goto be
fb:
	Fn28624(m, bw)
	a = m.M
	xA = m.ExcPending
	if xA != 0 {
		goto a
	}
	goto bb
e3:
	if xE == 0 {
		goto fn
	}
	if aU != 0 {
		goto fo
	}
	nq = 18366164
fp:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(nq)), 0, 4)))
	x4 = Fn28679(m, aU)
	a = m.M
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	Fn28624(m, x4)
	a = m.M
	x6 = m.ExcPending
	if x6 != 0 {
		goto a
	}
	dX = 1
	if 2001 < by {
		goto fq
	}
	switch by + -1159 {
	case 0, 2:
		b7 = dX
		goto F
	case 1:
		goto G
	default:
	}
	if by == 1040 {
		b7 = dX
		goto F
	}
	if by != 1053 {
		goto G
	}
	b7 = dX
F:
	if b7 == 0 {
		goto fr
	}
	x7 = 1
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(x7)
fr:
	if by == 1193 {
		b9 = 0
		goto Y
	}
	x8 = *I(p.Add(a, u(d)))
	x9 = *I(p.Add(a, base.MemoryEA(m, v(u(x8)), 0, 4)))
	if aU != 0 {
		goto fs
	}
	ns = 18366176
ft:
	*I(p.Add(a, v(u(c))+772)) = ns
	*I(p.Add(a, v(u(c))+768)) = 948349
	nt = 2
	if b7 != 0 {
		goto fu
	}
	nu = 1
fv:
	m.T0[x9].(func(*base.Module, i, i, i, i, i))(m, d, nu, by, 1398049, c+768)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	aV = nt
	goto e
bd:
	fT = 0
	if (bx+-3)&-5 != 17 {
		b6 = fT
		goto Z
	}
	xN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx+i(k[17]))), 0, 1))))
	if xN != 112 {
		b6 = fT
		goto Z
	}
	xO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx+i(k[18]))), 0, 1))))
	if xO != 108 {
		b6 = fT
		goto Z
	}
	xP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx+i(k[19]))), 0, 1))))
	if xP == 95 {
		goto fw
	}
	nm = 0
fx:
	b6 = nm
Z:
	if b6 == 0 {
		goto bh
	}
	xQ = *I(p.Add(a, u(a0)))
	fU = 0
	fV = Fn64572(m, xQ, 512, fU, fU)
	a = m.M
	if fV == fU {
		goto bh
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fV)), 0, 4))) = b6
	xR = Fn9478(m, b6)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(fV)), 4, 4))) = xR
bh:
	xS = *I(p.Add(a, u(a0)))
	fW = 0
	nn = Fn64572(m, xS, 128, fW, fW)
	a = m.M
	if nn == fW {
		goto fy
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(nn)), 0, 8))) = 2440
fy:
	dW = 31
fz:
	no = i(*B(p.Add(a, base.MemoryEA(m, v(u(dW+i(k[19]))), 0, 1))))
	if no == 47 {
		goto bi
	}
	if no == 92 {
		goto bi
	}
	fX = -1
	np = dW + fX
	if np != fX {
		dW = np
		goto fz
	}
	fY = fX
fA:
	xT = *I(p.Add(a, u(a0)))
	fZ = 0
	f0 = Fn64572(m, xT, 64, fZ, fZ)
	a = m.M
	if f0 == fZ {
		goto fB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f0)), 4, 4))) = 30 - fY
	*I(p.Add(a, u(f0))) = fY + 519067
fB:
	xU = *I(p.Add(a, u(a0)))
	f1 = 0
	f2 = Fn64572(m, xU, 256, f1, f1)
	a = m.M
	if f2 == f1 {
		goto fC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f2)), 4, 4))) = 22
	*I(p.Add(a, u(f2))) = 447116
fC:
	xV = *I(p.Add(a, u(d)))
	xW = *I(p.Add(a, base.MemoryEA(m, v(u(xV)), 8, 4)))
	xX = m.T0[xW].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto bj
	}
	*I(p.Add(a, v(u(c))+132)) = 948349
	*I(p.Add(a, v(u(c))+128)) = xX
	xZ = Fn9627(m, a0, 10548, c+128)
	a = m.M
	x0 = m.ExcPending
	if x0 != 0 {
		goto bj
	}
	goto eN
fw:
	nm = 305676
	goto fx
bj:
	x1 = i(m.ExcTag)
	Oc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x2 = Fn9629(m, a0)
	a = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(x1)
		m.ExcVals[0] = v(Oc)
		m.ExcPending = 1
	}
	goto a
bi:
	fY = dW
	goto fA
aa:
	yK = i(*B(p.Add(a, v(u(d))+v(k[30]))))
	if yK != 1 {
		goto a5
	}
	if b9 == 3 {
		goto a5
	}
	yL = *I(p.Add(a, u(d)))
	yM = *I(p.Add(a, base.MemoryEA(m, v(u(yL)), 0, 4)))
	yN = *I(p.Add(a, base.MemoryEA(m, v(u(b9<<2)), 14843776, 4)))
	*I(p.Add(a, v(u(c))+208)) = yN
	nK = 1
	m.T0[yM].(func(*base.Module, i, i, i, i, i))(m, d, nK, 13117, 1358719, c+208)
	a = m.M
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	aV = nK
	goto e
bk:
	nI = 2
	yF = *I(p.Add(a, base.MemoryEA(m, v(u(nH<<(uint(nI)%32))), 14843776, 4)))
	yG = *I(p.Add(a, u(d)))
	yH = *I(p.Add(a, base.MemoryEA(m, v(u(yG)), 0, 4)))
	yI = *I(p.Add(a, base.MemoryEA(m, v(u(fQ<<(uint(nI)%32))), 14843776, 4)))
	*I(p.Add(a, v(u(c))+196)) = yI
	*I(p.Add(a, v(u(c))+192)) = yF
	nJ = 1
	m.T0[yH].(func(*base.Module, i, i, i, i, i))(m, d, nJ, 13117, 1169772, c+192)
	a = m.M
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	aV = nJ
	goto e
Y:
	if fQ != 3 {
		goto aa
	}
	if 1 < b9 {
		goto aa
	}
	yD = *I(p.Add(a, v(u(d))+v(k[13])))
	yE = *I(p.Add(a, base.MemoryEA(m, v(u(yD)), 1716, 4)))
	if yE != 1 {
		goto aa
	}
	nH = b9
	goto bk
fn:
	bz = Fn28679(m, aU)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	if bz != 0 {
		goto fD
	}
	if aU != 0 {
		goto fE
	}
	nv = 18366164
fF:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(nv)), 0, 4)))
	dY = 1
	if 2001 < b8 {
		goto fG
	}
	switch b8 + -1159 {
	case 0, 2:
		da = dY
		goto H
	case 1:
		goto I
	default:
	}
	if b8 == 1040 {
		da = dY
		goto H
	}
	if b8 != 1053 {
		goto I
	}
	da = dY
H:
	if da == 0 {
		goto fH
	}
	yc = 1
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(yc)
fH:
	yd = *I(p.Add(a, u(d)))
	ye = *I(p.Add(a, base.MemoryEA(m, v(u(yd)), 0, 4)))
	*I(p.Add(a, v(u(c))+144)) = 948349
	nx = 2
	m.T0[ye].(func(*base.Module, i, i, i, i, i))(m, d, nx, b8, 1125506, c+144)
	a = m.M
	yf = m.ExcPending
	if yf != 0 {
		goto a
	}
	aV = nx
	goto e
fo:
	nq = aU + 80
	goto fp
G:
	b7 = 0
	goto F
fq:
	nr = by + -2002
	if 11 < u(nr) {
		goto G
	}
	if i(1)<<(uint(nr)%32)&2067 != 0 {
		b7 = dX
		goto F
	}
	goto G
fs:
	ns = aU + 85
	goto ft
fu:
	nu = nt
	goto fv
fD:
	ny = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 28, 4)))
	if ny != 0 {
		goto fI
	}
	dZ = *I(p.Add(a, v(u(bz))+24))
	nz = 2014
	if dZ == 0 {
		goto fJ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 80, 4))) = nz
	yg = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	yh = Fn9472(m, dZ+85, yg)
	a = m.M
	yi = Fn9472(m, dZ+597, 1081172)
	a = m.M
bl:
	if aU != 0 {
		goto fK
	}
	f3 = 18366164
fL:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(f3)), 0, 4)))
	d0 = 1
	if 2001 < db {
		goto fM
	}
	switch db + -1159 {
	case 0, 2:
		dc = d0
		goto J
	case 1:
		goto K
	default:
	}
	if db == 1040 {
		dc = d0
		goto J
	}
	if db != 1053 {
		goto K
	}
	dc = d0
J:
	if dc == 0 {
		goto fN
	}
	yn = 1
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(yn)
fN:
	Fn28624(m, bz)
	a = m.M
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	yp = *I(p.Add(a, u(f3)))
	yq = *I(p.Add(a, u(d)))
	yr = *I(p.Add(a, base.MemoryEA(m, v(u(yq)), 0, 4)))
	*I(p.Add(a, v(u(c))+160)) = 948349
	nC = 2
	m.T0[yr].(func(*base.Module, i, i, i, i, i))(m, d, nC, yp, 1108986, c+160)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	aV = nC
	goto e
fE:
	nv = aU + 80
	goto fF
I:
	da = 0
	goto H
fG:
	nw = b8 + -2002
	if 11 < u(nw) {
		goto I
	}
	if i(1)<<(uint(nw)%32)&2067 != 0 {
		da = dY
		goto H
	}
	goto I
fO:
	nD = *I(p.Add(a, base.MemoryEA(m, v(u(nA)), 0, 4)))
	nE = Fn9646(m, c+2096, nD)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	nF = Fn44853(m, 14843776, 14843792, nE, c+2112)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	yv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 2107, 1))))
	if -1 < yv {
		goto fP
	}
	yw = *I(p.Add(a, base.MemoryEA(m, v(u(nE)), 0, 4)))
	yx = *I(p.Add(a, v(u(c))+2104))
	Fn9018(m, yw, yx&2147483647)
	a = m.M
fP:
	if nF != 14843792 {
		goto fQ
	}
	yy = *I(p.Add(a, u(d)))
	yz = *I(p.Add(a, base.MemoryEA(m, v(u(yy)), 0, 4)))
	*I(p.Add(a, v(u(c))+176)) = nD
	nG = 1
	m.T0[yz].(func(*base.Module, i, i, i, i, i))(m, d, nG, 13117, 1402471, c+176)
	a = m.M
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	Fn28624(m, bz)
	a = m.M
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	aV = nG
	goto e
fI:
	yl = *I(p.Add(a, base.MemoryEA(m, v(u(ny)), 20, 4)))
	nA = m.T0[yl].(func(*base.Module, i) i)(m, bz)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	if nA != 0 {
		goto fO
	}
	goto bl
fJ:
	*I(p.Add(a, k[16])) = nz
	yj = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	yk = Fn9472(m, 18366176, yj)
	a = m.M
	goto bl
fK:
	f3 = aU + 80
	goto fL
K:
	dc = 0
	goto J
fM:
	nB = db + -2002
	if 11 < u(nB) {
		goto K
	}
	if i(1)<<(uint(nB)%32)&2067 != 0 {
		dc = d0
		goto J
	}
	goto K
fQ:
	d1 = (nF - 14843776) >> 2
	Fn28624(m, bz)
	a = m.M
	yC = m.ExcPending
	if yC != 0 {
		goto a
	}
	if fQ != 0 {
		b9 = d1
		goto Y
	}
	if 1 < d1 {
		nH = d1
		goto bk
	}
	b9 = d1
	goto Y
f:
	AN = *I(p.Add(a, u(f5)))
	AO = Fn9466(m, x, AN, 36)
	a = m.M
	os = 0
	*B(p.Add(a, v(u(d))+v(k[32]))) = b(os)
	AP = Fn7951(m, E, w)
	a = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	AR = *I(p.Add(a, v(u(d))+v(k[5])))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 10288, 4))) = AR
	gR = bA
	gS = os
	goto eT
fR:
	AL = Fn9629(m, a1)
	a = m.M
	AM = m.ExcPending
	if AM != 0 {
		goto a
	}
	goto f
fS:
	AJ = Fn9629(m, a2)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	goto f
fT:
	AH = Fn9629(m, a3)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	goto f
eS:
	Az = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	AA = *I(p.Add(a, base.MemoryEA(m, v(u(Az)), 1756, 4)))
	AB = *I(p.Add(a, base.MemoryEA(m, v(u(AA)), 52, 4)))
	gN = 13117
	gO = 0
	d8 = -40
fU:
	on = *I(p.Add(a, base.MemoryEA(m, v(u(d8+i(k[3]))), 0, 4)))
	gP = *I(p.Add(a, base.MemoryEA(m, v(u(d8+i(k[4]))), 0, 4)))
	if gN < gP {
		goto bm
	}
	if on+gP <= gN {
		goto bm
	}
	AC = *I(p.Add(a, base.MemoryEA(m, v(u(AB)), 4, 4)))
	oo = 2
	AD = *I(p.Add(a, base.MemoryEA(m, v(u(AC+(gN-gP)<<(uint(oo)%32)+gO<<(uint(oo)%32))), 0, 4)))
	oq = AD
fV:
	AE = *I(p.Add(a, u(d)))
	AF = *I(p.Add(a, base.MemoryEA(m, v(u(AE)), 0, 4)))
	*I(p.Add(a, v(u(c))+656)) = 1300733
	or = 1
	m.T0[AF].(func(*base.Module, i, i, i, i, i))(m, d, or, 13117, oq, c+656)
	a = m.M
	AG = m.ExcPending
	if AG != 0 {
		goto a
	}
	gQ = or
	goto a8
eQ:
	om = 0
	*B(p.Add(a, v(u(d))+v(k[33]))) = b(om)
	Av = *I(p.Add(a, u(d)))
	Aw = *I(p.Add(a, base.MemoryEA(m, v(u(Av)), 0, 4)))
	Ax = *I(p.Add(a, v(u(g))+628))
	*I(p.Add(a, v(u(c))+628)) = 17818768
	*I(p.Add(a, v(u(c))+624)) = Ax
	m.T0[Aw].(func(*base.Module, i, i, i, i, i))(m, d, 2, 1193, 1422752, c+624)
	a = m.M
	Ay = m.ExcPending
	if Ay != 0 {
		goto a
	}
	gQ = om
	goto a8
fW:
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(f5)), 0, 4)))
	za = Fn9471(m, 17711136, f7)
	a = m.M
	if za != 0 {
		goto bn
	}
	zb = *I(p.Add(a, v(u(d))+v(k[13])))
	zc = i(*B(p.Add(a, base.MemoryEA(m, v(u(zb)), 1848, 1))))
	if zc != 0 {
		goto bn
	}
	zd = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ze = *I(p.Add(a, base.MemoryEA(m, v(u(zd)), 1756, 4)))
	zf = *I(p.Add(a, base.MemoryEA(m, v(u(ze)), 52, 4)))
	f8 = 13117
	f9 = 0
	d4 = -40
fX:
	nP = *I(p.Add(a, base.MemoryEA(m, v(u(d4+i(k[3]))), 0, 4)))
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(d4+i(k[4]))), 0, 4)))
	if f8 < ga {
		goto bo
	}
	if nP+ga <= f8 {
		goto bo
	}
	zg = *I(p.Add(a, base.MemoryEA(m, v(u(zf)), 4, 4)))
	nQ = 2
	zh = *I(p.Add(a, base.MemoryEA(m, v(u(zg+(f8-ga)<<(uint(nQ)%32)+f9<<(uint(nQ)%32))), 0, 4)))
	nS = zh
fY:
	zi = *I(p.Add(a, u(d)))
	zj = *I(p.Add(a, base.MemoryEA(m, v(u(zi)), 0, 4)))
	*I(p.Add(a, v(u(c))+752)) = 1238553
	nT = 1
	m.T0[zj].(func(*base.Module, i, i, i, i, i))(m, d, nT, 13117, nS, c+752)
	a = m.M
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	ot = bA
	ou = nT
	goto eV
eO:
	y4 = *I(p.Add(a, base.MemoryEA(m, v(u(nL)), 20, 4)))
	f5 = m.T0[y4].(func(*base.Module, i) i)(m, bA)
	a = m.M
	y5 = m.ExcPending
	if y5 != 0 {
		goto a
	}
	if f5 != 0 {
		goto fW
	}
	goto a7
eP:
	*I(p.Add(a, k[16])) = nM
	y2 = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	y3 = Fn9472(m, 18366176, y2)
	a = m.M
	goto a7
B:
	dd = 0
	goto A
eR:
	nN = bB + -2002
	if 11 < u(nN) {
		goto B
	}
	if i(1)<<(uint(nN)%32)&2067 != 0 {
		dd = d3
		goto A
	}
	goto B
bn:
	zl = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if zl == 0 {
		goto f
	}
	zm = Fn9471(m, x, f7)
	a = m.M
	if zm == 0 {
		goto fZ
	}
	gb = c + 1072
	zn = Fn9466(m, gb, f7, 36)
	a = m.M
	nU = 0
	*B(p.Add(a, v(u(c))+1108)) = b(nU)
	zo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 10280, 4)))
	nV = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 10287, 1))))
	if nV < nU {
		goto f0
	}
	nW = nV
f1:
	if nW == 0 {
		goto L
	}
	zp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 10288, 4)))
	if zp == 0 {
		goto L
	}
	zq = Fn7962(m, E, w)
	a = m.M
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	if zq != 0 {
		goto L
	}
	zs = *I(p.Add(a, v(u(d))+v(k[34])))
	zt = *I(p.Add(a, v(u(d))+v(k[5])))
	if zs != zt {
		goto L
	}
	a1 = Fn9626(m, c+976)
	a = m.M
	zu = m.ExcPending
	if zu != 0 {
		goto a
	}
	zv = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	gc = 0
	nX = Fn64572(m, zv, 65536, gc, gc)
	a = m.M
	if nX == gc {
		goto f2
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(nX)), 0, 8))) = 2
f2:
	zw = *I(p.Add(a, u(a1)))
	gd = 0
	nY = Fn64572(m, zw, 2, gd, gd)
	a = m.M
	if nY == gd {
		goto f3
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(nY)), 0, 8))) = 13999
f3:
	bC = 35
f4:
	nZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC+i(k[7]))), 0, 1))))
	if nZ == 47 {
		goto bp
	}
	if nZ == 92 {
		goto bp
	}
	bC = bC + -1
	goto f4
f5:
	nS = 433701
	goto fY
bo:
	nR = d4 + 4
	if nR != 0 {
		f9 = nP + f9
		d4 = nR
		goto fX
	}
	goto f5
fZ:
	z5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 10280, 4)))
	oc = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 10287, 1))))
	if oc < 0 {
		goto f6
	}
	od = oc
f7:
	if od == 0 {
		goto f
	}
	z6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 10288, 4)))
	if z6 == 0 {
		goto f
	}
	z7 = Fn7962(m, E, w)
	a = m.M
	z8 = m.ExcPending
	if z8 != 0 {
		goto a
	}
	if z7 == 0 {
		goto f
	}
	z9 = *I(p.Add(a, v(u(d))+v(k[34])))
	Aa = *I(p.Add(a, v(u(d))+v(k[5])))
	if z9 == Aa {
		goto f
	}
	a3 = Fn9626(m, c+1072)
	a = m.M
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	Ac = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	gB = 0
	oe = Fn64572(m, Ac, 65536, gB, gB)
	a = m.M
	if oe == gB {
		goto f8
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(oe)), 0, 8))) = 2
f8:
	Ad = *I(p.Add(a, u(a3)))
	gC = 0
	of = Fn64572(m, Ad, 2, gC, gC)
	a = m.M
	if of == gC {
		goto f9
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(of)), 0, 8))) = 13998
f9:
	bE = 35
ga:
	og = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE+i(k[7]))), 0, 1))))
	if og == 47 {
		goto bq
	}
	if og == 92 {
		goto bq
	}
	bE = bE + -1
	goto ga
L:
	a2 = Fn9626(m, c+976)
	a = m.M
	zL = m.ExcPending
	if zL != 0 {
		goto a
	}
	zM = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	gp = 0
	n4 = Fn64572(m, zM, 65536, gp, gp)
	a = m.M
	if n4 == gp {
		goto gb
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n4)), 0, 8))) = 3
gb:
	zN = *I(p.Add(a, u(a2)))
	gq = 0
	n5 = Fn64572(m, zN, 2, gq, gq)
	a = m.M
	if n5 == gq {
		goto gc
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n5)), 0, 8))) = 14000
gc:
	bD = 35
gd:
	n6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD+i(k[7]))), 0, 1))))
	if n6 == 47 {
		goto br
	}
	if n6 == 92 {
		goto br
	}
	bD = bD + -1
	goto gd
f0:
	nW = zo
	goto f1
bp:
	ge = 0
	if (bC+-3)&-5 != 17 {
		ca = ge
		goto ab
	}
	zx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC+i(k[17]))), 0, 1))))
	if zx != 112 {
		ca = ge
		goto ab
	}
	zy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC+i(k[18]))), 0, 1))))
	if zy != 108 {
		ca = ge
		goto ab
	}
	zz = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC+i(k[19]))), 0, 1))))
	if zz == 95 {
		goto ge
	}
	n0 = 0
gf:
	ca = n0
ab:
	if ca == 0 {
		goto bs
	}
	zA = *I(p.Add(a, u(a1)))
	gf = 0
	gg = Fn64572(m, zA, 512, gf, gf)
	a = m.M
	if gg == gf {
		goto bs
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gg)), 0, 4))) = ca
	zB = Fn9478(m, ca)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(gg)), 4, 4))) = zB
bs:
	zC = *I(p.Add(a, u(a1)))
	gh = 0
	n1 = Fn64572(m, zC, 128, gh, gh)
	a = m.M
	if n1 == gh {
		goto gg
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n1)), 0, 8))) = 2593
gg:
	d5 = 31
gh:
	n2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d5+i(k[19]))), 0, 1))))
	if n2 == 47 {
		goto bt
	}
	if n2 == 92 {
		goto bt
	}
	gi = -1
	n3 = d5 + gi
	if n3 != gi {
		d5 = n3
		goto gh
	}
	gj = gi
gi:
	zD = *I(p.Add(a, u(a1)))
	gk = 0
	gl = Fn64572(m, zD, 64, gk, gk)
	a = m.M
	if gl == gk {
		goto gj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gl)), 4, 4))) = 30 - gj
	*I(p.Add(a, u(gl))) = gj + 519067
gj:
	zE = *I(p.Add(a, u(a1)))
	gm = 0
	gn = Fn64572(m, zE, 256, gm, gm)
	a = m.M
	if gn == gm {
		goto gk
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gn)), 4, 4))) = 15
	*I(p.Add(a, u(gn))) = 452478
gk:
	zF = *I(p.Add(a, v(u(d))+v(k[5])))
	*I(p.Add(a, v(u(c))+748)) = gb
	*I(p.Add(a, v(u(c))+744)) = x
	*I(p.Add(a, v(u(c))+740)) = zF
	*I(p.Add(a, v(u(c))+736)) = w
	zG = Fn9627(m, a1, 13999, c+736)
	a = m.M
	zH = m.ExcPending
	if zH != 0 {
		goto gl
	}
	goto fR
ge:
	n0 = 305676
	goto gf
gl:
	zI = i(m.ExcTag)
	Og = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	zJ = Fn9629(m, a1)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	{
		m.ExcTag = u(zI)
		m.ExcVals[0] = v(Og)
		m.ExcPending = 1
	}
	goto a
bt:
	gj = d5
	goto gi
br:
	gr = 0
	if (bD+-3)&-5 != 17 {
		cb = gr
		goto ac
	}
	zO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD+i(k[17]))), 0, 1))))
	if zO != 112 {
		cb = gr
		goto ac
	}
	zP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD+i(k[18]))), 0, 1))))
	if zP != 108 {
		cb = gr
		goto ac
	}
	zQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD+i(k[19]))), 0, 1))))
	if zQ == 95 {
		goto gm
	}
	n7 = 0
gn:
	cb = n7
ac:
	if cb == 0 {
		goto bu
	}
	zR = *I(p.Add(a, u(a2)))
	gs = 0
	gt = Fn64572(m, zR, 512, gs, gs)
	a = m.M
	if gt == gs {
		goto bu
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gt)), 0, 4))) = cb
	zS = Fn9478(m, cb)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(gt)), 4, 4))) = zS
bu:
	zT = *I(p.Add(a, u(a2)))
	gu = 0
	n8 = Fn64572(m, zT, 128, gu, gu)
	a = m.M
	if n8 == gu {
		goto gp
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n8)), 0, 8))) = 2598
gp:
	d6 = 31
gq:
	n9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d6+i(k[19]))), 0, 1))))
	if n9 == 47 {
		goto bv
	}
	if n9 == 92 {
		goto bv
	}
	gv = -1
	oa = d6 + gv
	if oa != gv {
		d6 = oa
		goto gq
	}
	gw = gv
gr:
	zU = *I(p.Add(a, u(a2)))
	gx = 0
	gy = Fn64572(m, zU, 64, gx, gx)
	a = m.M
	if gy == gx {
		goto gs
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gy)), 4, 4))) = 30 - gw
	*I(p.Add(a, u(gy))) = gw + 519067
gs:
	zV = *I(p.Add(a, u(a2)))
	gz = 0
	gA = Fn64572(m, zV, 256, gz, gz)
	a = m.M
	if gA == gz {
		goto gt
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gA)), 4, 4))) = 15
	*I(p.Add(a, u(gA))) = 452478
gt:
	zW = *I(p.Add(a, v(u(d))+v(k[35])))
	zX = i(*S(p.Add(a, v(u(d))+v(k[36]))))
	zY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 10288, 4)))
	zZ = *I(p.Add(a, v(u(d))+v(k[5])))
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = gb
	*I(p.Add(a, base.MemoryEA(m, v(u(c+720)), 0, 4))) = zZ
	*I(p.Add(a, v(u(c))+716)) = w
	*I(p.Add(a, v(u(c))+712)) = x
	*I(p.Add(a, v(u(c))+708)) = zY
	if zX < 0 {
		goto gu
	}
	ob = E
gv:
	*I(p.Add(a, v(u(c))+704)) = ob
	z0 = Fn9627(m, a2, 14000, c+704)
	a = m.M
	z1 = m.ExcPending
	if z1 != 0 {
		goto gw
	}
	goto fS
gm:
	n7 = 305676
	goto gn
gw:
	z2 = i(m.ExcTag)
	Oh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z3 = Fn9629(m, a2)
	a = m.M
	z4 = m.ExcPending
	if z4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(z2)
		m.ExcVals[0] = v(Oh)
		m.ExcPending = 1
	}
	goto a
bv:
	gw = d6
	goto gr
gu:
	ob = zW
	goto gv
f6:
	od = z5
	goto f7
bq:
	gD = 0
	if (bE+-3)&-5 != 17 {
		cc = gD
		goto ad
	}
	Ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE+i(k[17]))), 0, 1))))
	if Ae != 112 {
		cc = gD
		goto ad
	}
	Af = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE+i(k[18]))), 0, 1))))
	if Af != 108 {
		cc = gD
		goto ad
	}
	Ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE+i(k[19]))), 0, 1))))
	if Ag == 95 {
		goto gx
	}
	oh = 0
gy:
	cc = oh
ad:
	if cc == 0 {
		goto bw
	}
	Ah = *I(p.Add(a, u(a3)))
	gE = 0
	gF = Fn64572(m, Ah, 512, gE, gE)
	a = m.M
	if gF == gE {
		goto bw
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gF)), 0, 4))) = cc
	Ai = Fn9478(m, cc)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(gF)), 4, 4))) = Ai
bw:
	Aj = *I(p.Add(a, u(a3)))
	gG = 0
	oi = Fn64572(m, Aj, 128, gG, gG)
	a = m.M
	if oi == gG {
		goto gz
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(oi)), 0, 8))) = 2606
gz:
	d7 = 31
gA:
	oj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d7+i(k[19]))), 0, 1))))
	if oj == 47 {
		goto bx
	}
	if oj == 92 {
		goto bx
	}
	gH = -1
	ok = d7 + gH
	if ok != gH {
		d7 = ok
		goto gA
	}
	gI = gH
gB:
	Ak = *I(p.Add(a, u(a3)))
	gJ = 0
	gK = Fn64572(m, Ak, 64, gJ, gJ)
	a = m.M
	if gK == gJ {
		goto gC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gK)), 4, 4))) = 30 - gI
	*I(p.Add(a, u(gK))) = gI + 519067
gC:
	Al = *I(p.Add(a, u(a3)))
	gL = 0
	gM = Fn64572(m, Al, 256, gL, gL)
	a = m.M
	if gM == gL {
		goto gD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gM)), 4, 4))) = 15
	*I(p.Add(a, u(gM))) = 452478
gD:
	Am = *I(p.Add(a, v(u(d))+v(k[35])))
	An = i(*S(p.Add(a, v(u(d))+v(k[36]))))
	Ao = *I(p.Add(a, v(u(d))+v(k[34])))
	Ap = *I(p.Add(a, v(u(d))+v(k[5])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+688)), 0, 4))) = x
	*I(p.Add(a, v(u(c))+684)) = Ap
	*I(p.Add(a, v(u(c))+680)) = w
	*I(p.Add(a, v(u(c))+676)) = Ao
	if An < 0 {
		goto gE
	}
	ol = E
gF:
	*I(p.Add(a, v(u(c))+672)) = ol
	Aq = Fn9627(m, a3, 13998, c+672)
	a = m.M
	Ar = m.ExcPending
	if Ar != 0 {
		goto gG
	}
	goto fT
gx:
	oh = 305676
	goto gy
gG:
	As = i(m.ExcTag)
	Oi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	At = Fn9629(m, a3)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	{
		m.ExcTag = u(As)
		m.ExcVals[0] = v(Oi)
		m.ExcPending = 1
	}
	goto a
bx:
	gI = d7
	goto gB
gE:
	ol = Am
	goto gF
gH:
	oq = 433701
	goto fV
bm:
	op = d8 + 4
	if op != 0 {
		gO = on + gO
		d8 = op
		goto fU
	}
	goto gH
a9:
	*I(p.Add(a, v(u(c))+576)) = c + 2112
	A6 = Fn9424(m, c+1072, 1382833, c+576)
	a = m.M
	A7 = m.ExcPending
	if A7 != 0 {
		goto a
	}
	A8 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A9 = *I(p.Add(a, base.MemoryEA(m, v(u(A8)), 1756, 4)))
	Ba = *I(p.Add(a, base.MemoryEA(m, v(u(A9)), 52, 4)))
	gW = 13117
	gX = 0
	eb = -40
gI:
	oz = *I(p.Add(a, base.MemoryEA(m, v(u(eb+i(k[3]))), 0, 4)))
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(eb+i(k[4]))), 0, 4)))
	if gW < gY {
		goto by
	}
	if oz+gY <= gW {
		goto by
	}
	Bb = *I(p.Add(a, base.MemoryEA(m, v(u(Ba)), 4, 4)))
	oA = 2
	Bc = *I(p.Add(a, base.MemoryEA(m, v(u(Bb+(gW-gY)<<(uint(oA)%32)+gX<<(uint(oA)%32))), 0, 4)))
	oC = Bc
gJ:
	Bd = *I(p.Add(a, u(d)))
	Be = *I(p.Add(a, base.MemoryEA(m, v(u(Bd)), 0, 4)))
	*I(p.Add(a, v(u(c))+560)) = c + 1072
	oD = 1
	m.T0[Be].(func(*base.Module, i, i, i, i, i))(m, d, oD, 13117, oC, c+560)
	a = m.M
	Bf = m.ExcPending
	if Bf != 0 {
		goto a
	}
	oE = oD
	goto eX
E:
	de = 0
	goto D
eW:
	ox = bF + -2002
	if 11 < u(ox) {
		goto E
	}
	if i(1)<<(uint(ox)%32)&2067 != 0 {
		de = ea
		goto D
	}
	goto E
gK:
	oC = 433701
	goto gJ
by:
	oB = eb + 4
	if oB != 0 {
		gX = oz + gX
		eb = oB
		goto gI
	}
	goto gK
bz:
	eg = *I(p.Add(a, v(u(c))+1068))
	Cg = 0
	Ol = *J(p.Add(a, k[37]))
	*J(p.Add(a, base.MemoryEA(m, v(u(eg)), 4316, 8))) = Ol
	hr = *I(p.Add(a, v(u(eg))+v(k[9])))
	if hr == Cg {
		goto gL
	}
	Ch = *I(p.Add(a, base.MemoryEA(m, v(u(hr)), 0, 4)))
	Ci = *I(p.Add(a, base.MemoryEA(m, v(u(Ch)), 108, 4)))
	Cj = m.T0[Ci].(func(*base.Module, i) i)(m, hr)
	a = m.M
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, eg, i(3300), 4))), u(Cj))
gL:
	eh = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(eg)), 6096, 4))) = eh
	hs = *I(p.Add(a, k[38]))
	if hs == eh {
		bl = eh
		goto bA
	}
	ht = Fn9478(m, hs)
	a = m.M
	if u(ht) < 256 {
		bl = ht
		goto bA
	}
	a7 = Fn9626(m, c+2112)
	a = m.M
	Cl = m.ExcPending
	if Cl != 0 {
		goto a
	}
	Cm = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	hu = 0
	o0 = Fn64572(m, Cm, 65536, hu, hu)
	a = m.M
	if o0 == hu {
		goto gM
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o0)), 0, 8))) = 2
gM:
	Cn = *I(p.Add(a, u(a7)))
	hv = 0
	o1 = Fn64572(m, Cn, 2, hv, hv)
	a = m.M
	if o1 == hv {
		goto gN
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o1)), 0, 8))) = 10553
gN:
	bI = 35
gO:
	o2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI+i(k[7]))), 0, 1))))
	if o2 == 47 {
		goto bB
	}
	if o2 == 92 {
		goto bB
	}
	bI = bI + -1
	goto gO
gP:
	Ce = Fn9629(m, a5)
	a = m.M
	Cf = m.ExcPending
	if Cf != 0 {
		goto a
	}
	goto bz
eZ:
	a6 = Fn9626(m, c+1072)
	a = m.M
	BJ = m.ExcPending
	if BJ != 0 {
		goto a
	}
	BK = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	hb = 0
	oN = Fn64572(m, BK, 65536, hb, hb)
	a = m.M
	if oN == hb {
		goto gQ
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(oN)), 0, 8))) = 0
gQ:
	BL = *I(p.Add(a, u(a6)))
	hc = 0
	oO = Fn64572(m, BL, 2, hc, hc)
	a = m.M
	if oO == hc {
		goto gR
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(oO)), 0, 8))) = 14001
gR:
	bH = 35
gS:
	oP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH+i(k[7]))), 0, 1))))
	if oP == 47 {
		goto bC
	}
	if oP == 92 {
		goto bC
	}
	bH = bH + -1
	goto gS
ba:
	g1 = 0
	if (bG+-3)&-5 != 17 {
		cd = g1
		goto ae
	}
	Bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG+i(k[17]))), 0, 1))))
	if Bp != 112 {
		cd = g1
		goto ae
	}
	Bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG+i(k[18]))), 0, 1))))
	if Bq != 108 {
		cd = g1
		goto ae
	}
	Br = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG+i(k[19]))), 0, 1))))
	if Br == 95 {
		goto gT
	}
	oI = 0
gU:
	cd = oI
ae:
	if cd == 0 {
		goto bD
	}
	Bs = *I(p.Add(a, u(a5)))
	g2 = 0
	g3 = Fn64572(m, Bs, 512, g2, g2)
	a = m.M
	if g3 == g2 {
		goto bD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g3)), 0, 4))) = cd
	Bt = Fn9478(m, cd)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g3)), 4, 4))) = Bt
bD:
	Bu = *I(p.Add(a, u(a5)))
	g4 = 0
	oJ = Fn64572(m, Bu, 128, g4, g4)
	a = m.M
	if oJ == g4 {
		goto gV
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(oJ)), 0, 8))) = 5475
gV:
	ed = 31
gW:
	oK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ed+i(k[19]))), 0, 1))))
	if oK == 47 {
		goto bE
	}
	if oK == 92 {
		goto bE
	}
	g5 = -1
	oL = ed + g5
	if oL != g5 {
		ed = oL
		goto gW
	}
	g6 = g5
gX:
	Bv = *I(p.Add(a, u(a5)))
	g7 = 0
	g8 = Fn64572(m, Bv, 64, g7, g7)
	a = m.M
	if g8 == g7 {
		goto gY
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g8)), 4, 4))) = 30 - g6
	*I(p.Add(a, u(g8))) = g6 + 519067
gY:
	Bw = *I(p.Add(a, u(a5)))
	g9 = 0
	ha = Fn64572(m, Bw, 256, g9, g9)
	a = m.M
	if ha == g9 {
		goto gZ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ha)), 4, 4))) = 15
	*I(p.Add(a, u(ha))) = 255229
gZ:
	Bx = *I(p.Add(a, u(d)))
	By = *I(p.Add(a, base.MemoryEA(m, v(u(Bx)), 8, 4)))
	Bz = m.T0[By].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	BA = m.ExcPending
	if BA != 0 {
		goto bF
	}
	BB = i(*B(p.Add(a, v(u(d))+1966)))
	BC = *I(p.Add(a, v(u(d))+v(k[5])))
	BD = *I(p.Add(a, v(u(d))+v(k[20])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+516)), 0, 4))) = BD
	*I(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 4))) = x
	*I(p.Add(a, v(u(c))+508)) = BC
	*I(p.Add(a, v(u(c))+504)) = w
	*I(p.Add(a, v(u(c))+496)) = Bz
	if BB != 0 {
		goto g0
	}
	oM = 1967
g1:
	*I(p.Add(a, v(u(c))+500)) = d + oM
	BE = Fn9627(m, a5, 14002, c+496)
	a = m.M
	BF = m.ExcPending
	if BF != 0 {
		goto bF
	}
	goto gP
gT:
	oI = 305676
	goto gU
bF:
	BG = i(m.ExcTag)
	Oj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	BH = Fn9629(m, a5)
	a = m.M
	BI = m.ExcPending
	if BI != 0 {
		goto a
	}
	{
		m.ExcTag = u(BG)
		m.ExcVals[0] = v(Oj)
		m.ExcPending = 1
	}
	goto a
bE:
	g6 = ed
	goto gX
g0:
	oM = 2097
	goto g1
bC:
	hd = 0
	if (bH+-3)&-5 != 17 {
		ce = hd
		goto af
	}
	BM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH+i(k[17]))), 0, 1))))
	if BM != 112 {
		ce = hd
		goto af
	}
	BN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH+i(k[18]))), 0, 1))))
	if BN != 108 {
		ce = hd
		goto af
	}
	BO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH+i(k[19]))), 0, 1))))
	if BO == 95 {
		goto g2
	}
	oQ = 0
g3:
	ce = oQ
af:
	if ce == 0 {
		goto bG
	}
	BP = *I(p.Add(a, u(a6)))
	he = 0
	hf = Fn64572(m, BP, 512, he, he)
	a = m.M
	if hf == he {
		goto bG
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hf)), 0, 4))) = ce
	BQ = Fn9478(m, ce)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(hf)), 4, 4))) = BQ
bG:
	BR = *I(p.Add(a, u(a6)))
	hg = 0
	oR = Fn64572(m, BR, 128, hg, hg)
	a = m.M
	if oR == hg {
		goto g4
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(oR)), 0, 8))) = 5481
g4:
	ee = 31
g5:
	oS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ee+i(k[19]))), 0, 1))))
	if oS == 47 {
		goto bH
	}
	if oS == 92 {
		goto bH
	}
	hh = -1
	oT = ee + hh
	if oT != hh {
		ee = oT
		goto g5
	}
	hi = hh
g6:
	BS = *I(p.Add(a, u(a6)))
	hj = 0
	hk = Fn64572(m, BS, 64, hj, hj)
	a = m.M
	if hk == hj {
		goto g7
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hk)), 4, 4))) = 30 - hi
	*I(p.Add(a, u(hk))) = hi + 519067
g7:
	BT = *I(p.Add(a, u(a6)))
	hl = 0
	hm = Fn64572(m, BT, 256, hl, hl)
	a = m.M
	if hm == hl {
		goto g8
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hm)), 4, 4))) = 15
	*I(p.Add(a, u(hm))) = 255229
g8:
	BU = *I(p.Add(a, u(d)))
	BV = *I(p.Add(a, base.MemoryEA(m, v(u(BU)), 8, 4)))
	BW = m.T0[BV].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	BX = m.ExcPending
	if BX != 0 {
		goto bI
	}
	BY = i(*B(p.Add(a, v(u(d))+v(k[39]))))
	BZ = *I(p.Add(a, v(u(d))+v(k[20])))
	B0 = *I(p.Add(a, v(u(d))+v(k[5])))
	B1 = i(*B(p.Add(a, v(u(d))+1966)))
	lp = *J(p.Add(a, v(u(d))+v(k[40])))
	oU = c + 1040
	B2 = m.G0
	hn = B2 - 16
	m.G0 = hn
	if -1 < lp {
		dv = lp
		ef = oU
		goto g9
	}
	B3 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(oU)), 0, 1))) = b(B3)
	dv = 0 - lp
	ef = c + 1041
g9:
	oV = Fn65655(m, hn+15, dv)
	a = m.M
	ho = ef + oV
	if oV&1 != 0 {
		goto ha
	}
	hp = ho
	s3 = dv
hb:
	if u(hp) <= u(ef) {
		goto hc
	}
	oX = hp
	lq = s3
hd:
	hq = oX + -2
	s4 = 100
	s5 = base.I64_div_u_s(lq, s4)
	B5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(lq-s5*s4)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(hq)), 0, 2))) = h(B5)
	if u(ef) < u(hq) {
		oX = hq
		lq = s5
		goto hd
	}
hc:
	B6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ho)), 0, 1))) = b(B6)
	m.G0 = hn + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c+548)), 0, 4))) = BZ
	*I(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 4))) = x
	if BY&255 != 0 {
		goto he
	}
	oY = 768086
hf:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 4))) = oY
	*I(p.Add(a, v(u(c))+540)) = B0
	*I(p.Add(a, v(u(c))+536)) = w
	*I(p.Add(a, v(u(c))+528)) = BW
	*I(p.Add(a, base.MemoryEA(m, v(u(c+556)), 0, 4))) = c + 1040
	if B1&1 != 0 {
		goto hg
	}
	oZ = 1967
hh:
	*I(p.Add(a, v(u(c))+532)) = d + oZ
	B7 = Fn9627(m, a6, 14001, c+528)
	a = m.M
	B8 = m.ExcPending
	if B8 != 0 {
		goto bI
	}
	Cc = Fn9629(m, a6)
	a = m.M
	Cd = m.ExcPending
	if Cd != 0 {
		goto a
	}
	goto bz
g2:
	oQ = 305676
	goto g3
bI:
	B9 = i(m.ExcTag)
	Ok = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Ca = Fn9629(m, a6)
	a = m.M
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	{
		m.ExcTag = u(B9)
		m.ExcVals[0] = v(Ok)
		m.ExcPending = 1
	}
	goto a
bH:
	hi = ee
	goto g6
ha:
	oW = ho + -1
	s1 = 10
	s2 = base.I64_div_u_s(dv, s1)
	B4 = base.I32_wrap_i64(dv-s2*s1) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(oW)), 0, 1))) = b(B4)
	hp = oW
	s3 = s2
	goto hb
he:
	oY = ay
	goto hf
hg:
	oZ = 2097
	goto hh
m:
	EL = *I(p.Add(a, v(u(c))+1068))
	EM = base.AtomicLoad32_8u(m, d, i(1497))
	if EM != 0 {
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = a4
		s = g
		goto b
	}
	EN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if EN != 0 {
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = a4
		s = g
		goto b
	}
	EO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, EL, i(6288), 4)))))
	if EO != 0 {
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = a4
		s = g
		goto b
	}
	eq = *I(p.Add(a, v(u(c))+1068))
	EP = 0
	Os = *J(p.Add(a, k[41]))
	*J(p.Add(a, base.MemoryEA(m, v(u(eq)), 4316, 8))) = Os
	iq = *I(p.Add(a, v(u(eq))+v(k[9])))
	if iq == EP {
		goto hi
	}
	EQ = *I(p.Add(a, base.MemoryEA(m, v(u(iq)), 0, 4)))
	ER = *I(p.Add(a, base.MemoryEA(m, v(u(EQ)), 108, 4)))
	ES = m.T0[ER].(func(*base.Module, i) i)(m, iq)
	a = m.M
	ET = m.ExcPending
	if ET != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, eq, i(3300), 4))), u(ES))
hi:
	EU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(eq)), 6096, 4))) = EU
	pH = i(*B(p.Add(a, v(u(d))+v(k[30]))))
	pI = *I(p.Add(a, k[42]))
	EV = *I(p.Add(a, base.MemoryEA(m, v(u(pI)), 4, 4)))
	if EV == 14814388 {
		goto bJ
	}
	EW = *I(p.Add(a, v(u(c))+1068))
	EX = Fn45151(m, pI, EW, d, 2)
	a = m.M
	EY = m.ExcPending
	if EY != 0 {
		goto a
	}
	if EX == 0 {
		goto bJ
	}
	qi = 0
hj:
	bc = Fn9626(m, c+1072)
	a = m.M
	F9 = m.ExcPending
	if F9 != 0 {
		goto a
	}
	Ga = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	iP = 0
	qj = Fn64572(m, Ga, 65536, iP, iP)
	a = m.M
	if qj == iP {
		goto hk
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qj)), 0, 8))) = 1
hk:
	Gb = *I(p.Add(a, u(bc)))
	iQ = 0
	qk = Fn64572(m, Gb, 2, iQ, iQ)
	a = m.M
	if qk == iQ {
		goto hl
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qk)), 0, 8))) = 10566
hl:
	bN = 35
hm:
	ql = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN+i(k[7]))), 0, 1))))
	if ql == 47 {
		goto bK
	}
	if ql == 92 {
		goto bK
	}
	bN = bN + -1
	goto hm
hn:
	EJ = Fn9629(m, a7)
	a = m.M
	EK = m.ExcPending
	if EK != 0 {
		goto a
	}
	goto m
bA:
	CF = 0
	hG = *I(p.Add(a, k[43]))
	if hG == CF {
		ch = eh
		goto bL
	}
	hH = Fn9478(m, hG)
	a = m.M
	if u(hH) < 97 {
		ch = hH
		goto bL
	}
	a8 = Fn9626(m, c+2112)
	a = m.M
	CG = m.ExcPending
	if CG != 0 {
		goto a
	}
	CH = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	hI = 0
	o7 = Fn64572(m, CH, 65536, hI, hI)
	a = m.M
	if o7 == hI {
		goto ho
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o7)), 0, 8))) = 2
ho:
	CI = *I(p.Add(a, u(a8)))
	hJ = 0
	o8 = Fn64572(m, CI, 2, hJ, hJ)
	a = m.M
	if o8 == hJ {
		goto hp
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o8)), 0, 8))) = 10554
hp:
	bJ = 35
hq:
	o9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ+i(k[7]))), 0, 1))))
	if o9 == 47 {
		goto bM
	}
	if o9 == 92 {
		goto bM
	}
	bJ = bJ + -1
	goto hq
bB:
	hw = 0
	if (bI+-3)&-5 != 17 {
		cf = hw
		goto ag
	}
	Co = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI+i(k[17]))), 0, 1))))
	if Co != 112 {
		cf = hw
		goto ag
	}
	Cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI+i(k[18]))), 0, 1))))
	if Cp != 108 {
		cf = hw
		goto ag
	}
	Cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI+i(k[19]))), 0, 1))))
	if Cq == 95 {
		goto hr
	}
	o3 = 0
hs:
	cf = o3
ag:
	if cf == 0 {
		goto bN
	}
	Cr = *I(p.Add(a, u(a7)))
	hx = 0
	hy = Fn64572(m, Cr, 512, hx, hx)
	a = m.M
	if hy == hx {
		goto bN
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hy)), 0, 4))) = cf
	Cs = Fn9478(m, cf)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(hy)), 4, 4))) = Cs
bN:
	Ct = *I(p.Add(a, u(a7)))
	hz = 0
	o4 = Fn64572(m, Ct, 128, hz, hz)
	a = m.M
	if o4 == hz {
		goto ht
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o4)), 0, 8))) = 3262
ht:
	ei = 31
hu:
	o5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ei+i(k[19]))), 0, 1))))
	if o5 == 47 {
		goto bO
	}
	if o5 == 92 {
		goto bO
	}
	hA = -1
	o6 = ei + hA
	if o6 != hA {
		ei = o6
		goto hu
	}
	hB = hA
hv:
	Cu = *I(p.Add(a, u(a7)))
	hC = 0
	hD = Fn64572(m, Cu, 64, hC, hC)
	a = m.M
	if hD == hC {
		goto hw
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hD)), 4, 4))) = 30 - hB
	*I(p.Add(a, u(hD))) = hB + 519067
hw:
	Cv = *I(p.Add(a, u(a7)))
	hE = 0
	hF = Fn64572(m, Cv, 256, hE, hE)
	a = m.M
	if hF == hE {
		goto hx
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hF)), 4, 4))) = 24
	*I(p.Add(a, u(hF))) = 226128
hx:
	Cw = *I(p.Add(a, u(d)))
	Cx = *I(p.Add(a, base.MemoryEA(m, v(u(Cw)), 8, 4)))
	Cy = m.T0[Cx].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	Cz = m.ExcPending
	if Cz != 0 {
		goto bP
	}
	*I(p.Add(a, v(u(c))+488)) = Cy
	*I(p.Add(a, v(u(c))+484)) = 255
	*I(p.Add(a, v(u(c))+480)) = ht
	CA = Fn9627(m, a7, 10553, c+480)
	a = m.M
	CB = m.ExcPending
	if CB != 0 {
		goto bP
	}
	goto hn
hr:
	o3 = 305676
	goto hs
bP:
	CC = i(m.ExcTag)
	Om = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	CD = Fn9629(m, a7)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	{
		m.ExcTag = u(CC)
		m.ExcVals[0] = v(Om)
		m.ExcPending = 1
	}
	goto a
bO:
	hB = ei
	goto hv
hy:
	EH = Fn9629(m, a8)
	a = m.M
	EI = m.ExcPending
	if EI != 0 {
		goto a
	}
	goto m
bL:
	pe = 0
	pf = *I(p.Add(a, k[44]))
	if pf == pe {
		cj = pe
		goto bQ
	}
	hU = Fn9478(m, pf)
	a = m.M
	if u(hU) < 33 {
		cj = hU
		goto bQ
	}
	a9 = Fn9626(m, c+2112)
	a = m.M
	C0 = m.ExcPending
	if C0 != 0 {
		goto a
	}
	C1 = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	hV = 0
	pg = Fn64572(m, C1, 65536, hV, hV)
	a = m.M
	if pg == hV {
		goto hz
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(pg)), 0, 8))) = 2
hz:
	C2 = *I(p.Add(a, u(a9)))
	hW = 0
	ph = Fn64572(m, C2, 2, hW, hW)
	a = m.M
	if ph == hW {
		goto hA
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ph)), 0, 8))) = 10555
hA:
	bK = 35
hB:
	pi = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK+i(k[7]))), 0, 1))))
	if pi == 47 {
		goto bR
	}
	if pi == 92 {
		goto bR
	}
	bK = bK + -1
	goto hB
bM:
	hK = 0
	if (bJ+-3)&-5 != 17 {
		cg = hK
		goto ah
	}
	CJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ+i(k[17]))), 0, 1))))
	if CJ != 112 {
		cg = hK
		goto ah
	}
	CK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ+i(k[18]))), 0, 1))))
	if CK != 108 {
		cg = hK
		goto ah
	}
	CL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ+i(k[19]))), 0, 1))))
	if CL == 95 {
		goto hC
	}
	pa = 0
hD:
	cg = pa
ah:
	if cg == 0 {
		goto bS
	}
	CM = *I(p.Add(a, u(a8)))
	hL = 0
	hM = Fn64572(m, CM, 512, hL, hL)
	a = m.M
	if hM == hL {
		goto bS
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hM)), 0, 4))) = cg
	CN = Fn9478(m, cg)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(hM)), 4, 4))) = CN
bS:
	CO = *I(p.Add(a, u(a8)))
	hN = 0
	pb = Fn64572(m, CO, 128, hN, hN)
	a = m.M
	if pb == hN {
		goto hE
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(pb)), 0, 8))) = 3269
hE:
	ej = 31
hF:
	pc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ej+i(k[19]))), 0, 1))))
	if pc == 47 {
		goto bT
	}
	if pc == 92 {
		goto bT
	}
	hO = -1
	pd = ej + hO
	if pd != hO {
		ej = pd
		goto hF
	}
	hP = hO
hG:
	CP = *I(p.Add(a, u(a8)))
	hQ = 0
	hR = Fn64572(m, CP, 64, hQ, hQ)
	a = m.M
	if hR == hQ {
		goto hH
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hR)), 4, 4))) = 30 - hP
	*I(p.Add(a, u(hR))) = hP + 519067
hH:
	CQ = *I(p.Add(a, u(a8)))
	hS = 0
	hT = Fn64572(m, CQ, 256, hS, hS)
	a = m.M
	if hT == hS {
		goto hI
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hT)), 4, 4))) = 24
	*I(p.Add(a, u(hT))) = 226128
hI:
	CR = *I(p.Add(a, u(d)))
	CS = *I(p.Add(a, base.MemoryEA(m, v(u(CR)), 8, 4)))
	CT = m.T0[CS].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	CU = m.ExcPending
	if CU != 0 {
		goto bU
	}
	*I(p.Add(a, v(u(c))+472)) = CT
	*I(p.Add(a, v(u(c))+468)) = 96
	*I(p.Add(a, v(u(c))+464)) = hH
	CV = Fn9627(m, a8, 10554, c+464)
	a = m.M
	CW = m.ExcPending
	if CW != 0 {
		goto bU
	}
	goto hy
hC:
	pa = 305676
	goto hD
bU:
	CX = i(m.ExcTag)
	On = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	CY = Fn9629(m, a8)
	a = m.M
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(CX)
		m.ExcVals[0] = v(On)
		m.ExcPending = 1
	}
	goto a
bT:
	hP = ej
	goto hG
hJ:
	EF = Fn9629(m, a9)
	a = m.M
	EG = m.ExcPending
	if EG != 0 {
		goto a
	}
	goto m
bQ:
	Dk = *I(p.Add(a, k[22]))
	*I(p.Add(a, v(u(c))+1072)) = Dk
	if u(bl) < 251 {
		goto hK
	}
	Dl = 252
	*B(p.Add(a, v(u(c))+1076)) = b(Dl)
	*H(p.Add(a, v(u(c))+1077)) = h(bl)
	el = aH
hL:
	if bl == 0 {
		h7 = el
		goto bV
	}
	base.MemoryCopy(m, el, hs, bl)
	h7 = el
bV:
	pn = h7 + bl
	*B(p.Add(a, base.MemoryEA(m, v(u(pn)), 0, 1))) = b(ch)
	po = pn + 1
	if ch == 0 {
		goto bW
	}
	if ch == 0 {
		goto bW
	}
	base.MemoryCopy(m, po, hG, ch)
bW:
	Dm = 0
	Dn = *I(p.Add(a, k[44]))
	pp = po + ch
	*B(p.Add(a, base.MemoryEA(m, v(u(pp)), 0, 1))) = b(cj)
	pq = pp + 1
	if cj == Dm {
		goto bX
	}
	if cj == 0 {
		goto bX
	}
	base.MemoryCopy(m, pq, Dn, cj)
bX:
	Do = 0
	Dp = *I(p.Add(a, k[45]))
	h8 = pq + cj
	*J(p.Add(a, base.MemoryEA(m, v(u(h8)), 2, 8))) = 0
	*H(p.Add(a, u(h8))) = h(Dp)
	pr = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 884, 4)))
	if pr == Do {
		goto hM
	}
	em = 0
	ps = c + 1072
	Dq = *I(p.Add(a, base.MemoryEA(m, v(u(pr)), 8, 4)))
	Dr = m.T0[Dq].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, g, 21, em, em, ps, h8-ps+10, em, em)
	a = m.M
	Ds = m.ExcPending
	if Ds != 0 {
		goto a
	}
	if Dr == 0 {
		goto m
	}
hN:
	bm = *I(p.Add(a, v(u(g))+80))
	Dy = base.B2i32(bm == 1159)
	if bm == 1159 {
		goto M
	}
	Dz = *I(p.Add(a, v(u(d))+1492))
	DA = base.AtomicLoad32_8u(m, d, i(1497))
	if DA != 0 {
		goto M
	}
	DB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if DB != 0 {
		goto M
	}
	DC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Dz, i(6288), 4)))))
	if DC != 0 {
		goto M
	}
	h9 = Fn15194(m, c+2112)
	a = m.M
	DD = m.ExcPending
	if DD != 0 {
		goto a
	}
	DE = Fn9478(m, D)
	a = m.M
	DF = Fn9639(m, aM, D, DE)
	a = m.M
	DG = m.ExcPending
	if DG != 0 {
		goto k
	}
	DH = Fn9639(m, DF, 1540274, 9)
	a = m.M
	DI = m.ExcPending
	if DI != 0 {
		goto k
	}
	DJ = Fn8119(m, DH, bm)
	a = m.M
	DK = m.ExcPending
	if DK != 0 {
		goto k
	}
	DL = Fn9639(m, DJ, 1475708, 1)
	a = m.M
	DM = m.ExcPending
	if DM != 0 {
		goto k
	}
	DN = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	DO = *I(p.Add(a, base.MemoryEA(m, v(u(DN)), 1756, 4)))
	DP = *I(p.Add(a, base.MemoryEA(m, v(u(DO)), 52, 4)))
	ia = 13120
	ib = 0
	en = -40
hO:
	pu = *I(p.Add(a, base.MemoryEA(m, v(u(en+i(k[3]))), 0, 4)))
	ic = *I(p.Add(a, base.MemoryEA(m, v(u(en+i(k[4]))), 0, 4)))
	if ia < ic {
		goto bY
	}
	if pu+ic <= ia {
		goto bY
	}
	DQ = *I(p.Add(a, base.MemoryEA(m, v(u(DP)), 4, 4)))
	pv = 2
	DR = *I(p.Add(a, base.MemoryEA(m, v(u(DQ+(ia-ic)<<(uint(pv)%32)+ib<<(uint(pv)%32))), 0, 4)))
	px = DR
hP:
	Fn15195(m, c+976, aL, c+2096)
	a = m.M
	DS = m.ExcPending
	if DS != 0 {
		goto k
	}
	DT = *I(p.Add(a, u(d)))
	DU = *I(p.Add(a, base.MemoryEA(m, v(u(DT)), 0, 4)))
	DV = *I(p.Add(a, v(u(c))+976))
	DW = i(*S(p.Add(a, v(u(c))+987)))
	if DW < 0 {
		goto hQ
	}
	py = c + 976
hR:
	*I(p.Add(a, v(u(c))+228)) = py
	*I(p.Add(a, v(u(c))+224)) = 1014792
	m.T0[DU].(func(*base.Module, i, i, i, i, i))(m, d, 1, 13120, px, c+224)
	a = m.M
	DX = m.ExcPending
	if DX != 0 {
		goto hS
	}
	D5 = i(*S(p.Add(a, v(u(c))+987)))
	if -1 < D5 {
		goto hT
	}
	D6 = *I(p.Add(a, v(u(c))+976))
	D7 = *I(p.Add(a, v(u(c))+984))
	Fn9018(m, D6, D7&2147483647)
	a = m.M
hT:
	*I(p.Add(a, base.MemoryEA(m, v(u(h9)), 0, 4))) = aF
	D8 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h9+D8)), 0, 4))) = aK
	*I(p.Add(a, v(u(c))+2124)) = aO
	*I(p.Add(a, v(u(c))+2120)) = aJ
	D9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 2167, 1))))
	if -1 < D9 {
		goto hU
	}
	Ea = *I(p.Add(a, v(u(c))+2156))
	Eb = *I(p.Add(a, v(u(c))+2164))
	Fn9018(m, Ea, Eb&2147483647)
	a = m.M
hU:
	*I(p.Add(a, v(u(c))+2124)) = aP
	Ec = Fn8423(m, aC)
	a = m.M
	Ed = m.ExcPending
	if Ed != 0 {
		goto a
	}
	Ee = Fn8075(m, aI)
	a = m.M
	Ef = m.ExcPending
	if Ef != 0 {
		goto a
	}
M:
	eo = 1
	if 2001 < bm {
		goto hV
	}
	switch bm + -1159 {
	case 0, 2:
		dh = eo
		goto N
	case 1:
		goto O
	default:
	}
	if bm == 1040 {
		dh = eo
		goto N
	}
	if bm != 1053 {
		goto O
	}
	dh = eo
N:
	if dh == 0 {
		goto hW
	}
	Eg = 1
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(Eg)
hW:
	Eh = *I(p.Add(a, v(u(c))+1068))
	Ei = Fn45817(m, Eh, d, 435131)
	a = m.M
	Ej = m.ExcPending
	if Ej != 0 {
		goto a
	}
	if Ei != 0 {
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = a4
		s = g
		goto b
	}
	ba = Fn9626(m, c+1072)
	a = m.M
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	El = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	id = 0
	pA = Fn64572(m, El, 65536, id, id)
	a = m.M
	if pA == id {
		goto hX
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(pA)), 0, 8))) = 1
hX:
	Em = *I(p.Add(a, u(ba)))
	ie = 0
	pB = Fn64572(m, Em, 2, ie, ie)
	a = m.M
	if pB == ie {
		goto hY
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(pB)), 0, 8))) = 10564
hY:
	bL = 35
hZ:
	pC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL+i(k[7]))), 0, 1))))
	if pC == 47 {
		goto bZ
	}
	if pC == 92 {
		goto bZ
	}
	bL = bL + -1
	goto hZ
bR:
	hX = 0
	if (bK+-3)&-5 != 17 {
		ci = hX
		goto ai
	}
	C3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK+i(k[17]))), 0, 1))))
	if C3 != 112 {
		ci = hX
		goto ai
	}
	C4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK+i(k[18]))), 0, 1))))
	if C4 != 108 {
		ci = hX
		goto ai
	}
	C5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK+i(k[19]))), 0, 1))))
	if C5 == 95 {
		goto h0
	}
	pj = 0
h1:
	ci = pj
ai:
	if ci == 0 {
		goto b0
	}
	C6 = *I(p.Add(a, u(a9)))
	hY = 0
	hZ = Fn64572(m, C6, 512, hY, hY)
	a = m.M
	if hZ == hY {
		goto b0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hZ)), 0, 4))) = ci
	C7 = Fn9478(m, ci)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(hZ)), 4, 4))) = C7
b0:
	C8 = *I(p.Add(a, u(a9)))
	h0 = 0
	pk = Fn64572(m, C8, 128, h0, h0)
	a = m.M
	if pk == h0 {
		goto h2
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(pk)), 0, 8))) = 3276
h2:
	ek = 31
h3:
	pl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ek+i(k[19]))), 0, 1))))
	if pl == 47 {
		goto b1
	}
	if pl == 92 {
		goto b1
	}
	h1 = -1
	pm = ek + h1
	if pm != h1 {
		ek = pm
		goto h3
	}
	h2 = h1
h4:
	C9 = *I(p.Add(a, u(a9)))
	h3 = 0
	h4 = Fn64572(m, C9, 64, h3, h3)
	a = m.M
	if h4 == h3 {
		goto h5
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h4)), 4, 4))) = 30 - h2
	*I(p.Add(a, u(h4))) = h2 + 519067
h5:
	Da = *I(p.Add(a, u(a9)))
	h5 = 0
	h6 = Fn64572(m, Da, 256, h5, h5)
	a = m.M
	if h6 == h5 {
		goto h6
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h6)), 4, 4))) = 24
	*I(p.Add(a, u(h6))) = 226128
h6:
	Db = *I(p.Add(a, u(d)))
	Dc = *I(p.Add(a, base.MemoryEA(m, v(u(Db)), 8, 4)))
	Dd = m.T0[Dc].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	De = m.ExcPending
	if De != 0 {
		goto b2
	}
	*I(p.Add(a, v(u(c))+456)) = Dd
	*I(p.Add(a, v(u(c))+452)) = 32
	*I(p.Add(a, v(u(c))+448)) = hU
	Df = Fn9627(m, a9, 10555, c+448)
	a = m.M
	Dg = m.ExcPending
	if Dg != 0 {
		goto b2
	}
	goto hJ
h0:
	pj = 305676
	goto h1
b2:
	Dh = i(m.ExcTag)
	Oo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Di = Fn9629(m, a9)
	a = m.M
	Dj = m.ExcPending
	if Dj != 0 {
		goto a
	}
	{
		m.ExcTag = u(Dh)
		m.ExcVals[0] = v(Oo)
		m.ExcPending = 1
	}
	goto a
b1:
	h2 = ek
	goto h4
hK:
	*B(p.Add(a, v(u(c))+1076)) = b(bl)
	if bl == 0 {
		h7 = aB
		goto bV
	}
	el = aB
	goto hL
hM:
	pt = 2014
	if g == 0 {
		goto h7
	}
	*I(p.Add(a, v(u(g))+80)) = pt
	Dt = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	Du = Fn9472(m, g+85, Dt)
	a = m.M
	Dv = Fn9472(m, g+597, 1081172)
	a = m.M
h8:
	goto hN
h7:
	*I(p.Add(a, k[16])) = pt
	Dw = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	Dx = Fn9472(m, 18366176, Dw)
	a = m.M
	goto h8
k:
	D2 = i(m.ExcTag)
	Oq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D3 = Fn15197(m, h9)
	a = m.M
	D4 = m.ExcPending
	if D4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(D2)
		m.ExcVals[0] = v(Oq)
		m.ExcPending = 1
	}
	goto a
h9:
	px = 433701
	goto hP
bY:
	pw = en + 4
	if pw != 0 {
		ib = pu + ib
		en = pw
		goto hO
	}
	goto h9
hQ:
	py = DV
	goto hR
hS:
	DY = i(m.ExcTag)
	Op = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	DZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 987, 1))))
	if -1 < DZ {
		goto ia
	}
	D0 = *I(p.Add(a, v(u(c))+976))
	D1 = *I(p.Add(a, v(u(c))+984))
	Fn9018(m, D0, D1&2147483647)
	a = m.M
ia:
	{
		m.ExcTag = u(DY)
		m.ExcVals[0] = v(Op)
		m.ExcPending = 1
	}
	goto k
O:
	dh = 0
	goto N
hV:
	pz = bm + -2002
	if 11 < u(pz) {
		goto O
	}
	if i(1)<<(uint(pz)%32)&2067 != 0 {
		dh = eo
		goto N
	}
	goto O
bZ:
	ig = 0
	if (bL+-3)&-5 != 17 {
		ck = ig
		goto aj
	}
	En = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL+i(k[17]))), 0, 1))))
	if En != 112 {
		ck = ig
		goto aj
	}
	Eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL+i(k[18]))), 0, 1))))
	if Eo != 108 {
		ck = ig
		goto aj
	}
	Ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL+i(k[19]))), 0, 1))))
	if Ep == 95 {
		goto ib
	}
	pD = 0
ic:
	ck = pD
aj:
	if ck == 0 {
		goto b3
	}
	Eq = *I(p.Add(a, u(ba)))
	ih = 0
	ii = Fn64572(m, Eq, 512, ih, ih)
	a = m.M
	if ii == ih {
		goto b3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ii)), 0, 4))) = ck
	Er = Fn9478(m, ck)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ii)), 4, 4))) = Er
b3:
	Es = *I(p.Add(a, u(ba)))
	ij = 0
	pE = Fn64572(m, Es, 128, ij, ij)
	a = m.M
	if pE == ij {
		goto id
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(pE)), 0, 8))) = 5514
id:
	ep = 31
ie:
	pF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ep+i(k[19]))), 0, 1))))
	if pF == 47 {
		goto b4
	}
	if pF == 92 {
		goto b4
	}
	ik = -1
	pG = ep + ik
	if pG != ik {
		ep = pG
		goto ie
	}
	il = ik
ig:
	Et = *I(p.Add(a, u(ba)))
	im = 0
	in = Fn64572(m, Et, 64, im, im)
	a = m.M
	if in == im {
		goto ih
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(in)), 4, 4))) = 30 - il
	*I(p.Add(a, u(in))) = il + 519067
ih:
	Eu = *I(p.Add(a, u(ba)))
	io = 0
	ip = Fn64572(m, Eu, 256, io, io)
	a = m.M
	if ip == io {
		goto ii
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ip)), 4, 4))) = 15
	*I(p.Add(a, u(ip))) = 255229
ii:
	Ev = Fn9627(m, ba, 10564, 0)
	a = m.M
	Ew = m.ExcPending
	if Ew != 0 {
		goto ij
	}
	EA = Fn9629(m, ba)
	a = m.M
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
	EC = *I(p.Add(a, v(u(c))+1068))
	ED = Fn45818(m, EC, g, d, c+1036, Dy, 18385008)
	a = m.M
	EE = m.ExcPending
	if EE != 0 {
		goto a
	}
	if ED != 0 {
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = a4
		s = g
		goto b
	}
	goto n
ib:
	pD = 305676
	goto ic
ij:
	Ex = i(m.ExcTag)
	Or = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Ey = Fn9629(m, ba)
	a = m.M
	Ez = m.ExcPending
	if Ez != 0 {
		goto a
	}
	{
		m.ExcTag = u(Ex)
		m.ExcVals[0] = v(Or)
		m.ExcPending = 1
	}
	goto a
b4:
	il = ep
	goto ig
ik:
	KN = Fn9629(m, bc)
	a = m.M
	KO = m.ExcPending
	if KO != 0 {
		goto a
	}
	KP = *I(p.Add(a, v(u(c))+1068))
	KQ = Fn45817(m, KP, d, 249503)
	a = m.M
	KR = m.ExcPending
	if KR != 0 {
		goto a
	}
	if KQ != 0 {
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = a4
		s = g
		goto b
	}
	KS = *I(p.Add(a, v(u(c))+1068))
	KT = Fn45818(m, KS, g, d, c+1036, qi, 18385052)
	a = m.M
	KU = m.ExcPending
	if KU != 0 {
		goto a
	}
	if KT != 0 {
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = a4
		s = g
		goto b
	}
	goto n
il:
	switch W + -4 {
	default:
		l = d
		e = c
		X = r
		O = aR
		z = N
		P = aS
		Y = aw
		Z = ax
		aa = C
		ab = aE
		A = t
		Q = ay
		K = w
		ac = E
		ad = x
		ae = y
		af = o
		ag = aT
		ah = aF
		ai = aG
		aj = az
		ak = aA
		al = aH
		am = aB
		an = aI
		ao = aC
		ap = aJ
		aq = aK
		ar = aL
		as = aM
		at = aN
		au = aO
		av = aP
		R = a4
		s = g
		goto b
	case 1, 2, 3:
		goto aG
	case 4:
		goto n
	}
b5:
	Gt = *I(p.Add(a, v(u(c))+1068))
	Gu = base.AtomicLoad32_8u(m, d, i(1497))
	if Gu == 0 {
		goto im
	}
	W = 0
c:
	if W == 0 {
		goto m
	}
	goto il
bJ:
	*I(p.Add(a, v(u(c))+996)) = 2
	EZ = 0
	E0 = *I(p.Add(a, k[22]))
	*I(p.Add(a, v(u(c))+992)) = E0
	G = Fn44939(m, c+2112, EZ)
	a = m.M
	E1 = m.ExcPending
	if E1 != 0 {
		goto a
	}
	e1 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = e1
	pJ = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aA+pJ)), 0, 8))) = e1
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = e1
	ir = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(az+pJ)), 0, 1))) = b(ir)
	*I(p.Add(a, v(u(c))+1104)) = G
	*I(p.Add(a, v(u(c))+1100)) = ir
	*I(p.Add(a, v(u(c))+1072)) = ir
	E2 = *I(p.Add(a, k[46]))
	*I(p.Add(a, v(u(c))+1108)) = E2
	*J(p.Add(a, v(u(c))+1160)) = e1
	if pH == 0 {
		goto in
	}
	E3 = *I(p.Add(a, v(u(d))+v(k[13])))
	E4 = *I(p.Add(a, base.MemoryEA(m, v(u(E3)), 6888, 4)))
	E5 = *I(p.Add(a, base.MemoryEA(m, v(u(E4)), 32, 4)))
	pK = *I(p.Add(a, base.MemoryEA(m, v(u(E5)), 0, 4)))
	E6 = Fn9563(m, pK+4, 0)
	a = m.M
	E7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(pK)), 0, 1))) = b(E7)
	E8 = *I(p.Add(a, v(u(d))+v(k[13])))
	E9 = *I(p.Add(a, base.MemoryEA(m, v(u(E8)), 6888, 4)))
	Fa = Fn44920(m, c+1072, E9)
	a = m.M
	Fb = m.ExcPending
	if Fb != 0 {
		goto g
	}
	Fc = *I(p.Add(a, v(u(d))+v(k[13])))
	Fd = *I(p.Add(a, base.MemoryEA(m, v(u(Fc)), 6888, 4)))
	Fe = *I(p.Add(a, base.MemoryEA(m, v(u(Fd)), 32, 4)))
	pL = *I(p.Add(a, base.MemoryEA(m, v(u(Fe)), 0, 4)))
	pM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(pL)), 0, 1))) = b(pM)
	bn = pL + 4
	if Fa == pM {
		goto b6
	}
io:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	Ff = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4)))
	pN = 0
	is = di & 2147483647
	if is == 1 {
		goto ip
	}
	pO = di + -1
iq:
	if is == 2147483647 {
		goto ir
	}
	it = pO
is:
	Fg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bn, i(0), 4))), base.Ui32(di), base.Ui32(it)))
	if di != Fg {
		goto io
	}
	if it != 0 {
		goto ak
	}
	if Ff != 0 {
		goto it
	}
	if -1 < di {
		goto ak
	}
it:
	Fh = Fn9368(m, bn, is)
	a = m.M
ak:
	qf = 0
	et = qf
	eu = qf
al:
	F5 = Fn44910(m, c+1072)
	a = m.M
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	qg = 0
	F7 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 52, 4)))
	Fn44942(m, G+48, F7)
	a = m.M
	F8 = *I(p.Add(a, v(u(G))+32))
	Fn44947(m, G+20, F8)
	a = m.M
	qh = *I(p.Add(a, v(u(G))+20))
	*I(p.Add(a, v(u(G))+20)) = qg
	if qh == qg {
		goto iu
	}
	Fn9058(m, qh)
	a = m.M
iu:
	iO = *I(p.Add(a, v(u(G))+4))
	if iO == 0 {
		goto iv
	}
	*I(p.Add(a, v(u(G))+8)) = iO
	Fn9058(m, iO)
	a = m.M
iv:
	if et != 0 {
		goto b5
	}
	qi = eu
	goto hj
b7:
	qd = 0
	es = 1
	if 2001 < bp {
		goto iw
	}
	switch bp + -1159 {
	case 0, 2:
		dm = es
		goto P
	case 1:
		goto Q
	default:
	}
	if bp == 1040 {
		dm = es
		goto P
	}
	if bp != 1053 {
		goto Q
	}
	dm = es
P:
	if dm == 0 {
		et = qd
		eu = p1
		goto al
	}
	F4 = 1
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(F4)
	et = qd
	eu = p1
	goto al
ix:
	F2 = Fn9629(m, bb)
	a = m.M
	F3 = m.ExcPending
	if F3 != 0 {
		goto a
	}
	goto b7
g:
	FX = i(m.ExcTag)
	Ov = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	FY = Fn44910(m, c+1072)
	a = m.M
	FZ = m.ExcPending
	if FZ != 0 {
		goto a
	}
	qb = 0
	F0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 52, 4)))
	Fn44942(m, G+48, F0)
	a = m.M
	F1 = *I(p.Add(a, v(u(G))+32))
	Fn44947(m, G+20, F1)
	a = m.M
	qc = *I(p.Add(a, v(u(G))+20))
	*I(p.Add(a, v(u(G))+20)) = qb
	if qc == qb {
		goto iy
	}
	Fn9058(m, qc)
	a = m.M
iy:
	iN = *I(p.Add(a, v(u(G))+4))
	if iN == 0 {
		goto iz
	}
	*I(p.Add(a, v(u(G))+8)) = iN
	Fn9058(m, iN)
	a = m.M
iz:
	{
		m.ExcTag = u(FX)
		m.ExcVals[0] = v(Ov)
		m.ExcPending = 1
	}
	goto a
b8:
	FC = Fn28675(m, g, c+976)
	a = m.M
	FD = m.ExcPending
	if FD != 0 {
		goto g
	}
	if FC != 0 {
		goto iA
	}
	et = 1
	eu = 0
	goto al
in:
	*I(p.Add(a, v(u(c))+980)) = ay
	*I(p.Add(a, v(u(c))+976)) = 0
	Ot = *J(p.Add(a, v(u(d))+v(k[40])))
	*J(p.Add(a, v(u(c))+984)) = Ot
	goto b8
b6:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	Fi = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4)))
	pP = 0
	iu = dj & 2147483647
	if iu == 1 {
		goto iB
	}
	pQ = dj + -1
iC:
	if iu == 2147483647 {
		goto iD
	}
	iv = pQ
iE:
	Fj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bn, i(0), 4))), base.Ui32(dj), base.Ui32(iv)))
	if dj != Fj {
		goto b6
	}
	if iv != 0 {
		goto b9
	}
	if Fi != 0 {
		goto iF
	}
	if -1 < dj {
		goto b9
	}
iF:
	Fk = Fn9368(m, bn, iu)
	a = m.M
b9:
	Fl = 0
	pR = *I(p.Add(a, k[47]))
	Fm = Fn9563(m, pR+4, Fl)
	a = m.M
	Fn = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(pR)), 0, 1))) = b(Fn)
	Fo = *I(p.Add(a, k[48]))
	Fp = Fn44920(m, c+1072, Fo+168)
	a = m.M
	Fq = m.ExcPending
	if Fq != 0 {
		goto g
	}
	pS = 0
	pT = *I(p.Add(a, k[47]))
	*B(p.Add(a, base.MemoryEA(m, v(u(pT)), 0, 1))) = b(pS)
	bo = pT + 4
	if Fp == pS {
		goto ca
	}
iG:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	Fr = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	pU = 0
	iw = dk & 2147483647
	if iw == 1 {
		goto iH
	}
	pV = dk + -1
iI:
	if iw == 2147483647 {
		goto iJ
	}
	ix = pV
iK:
	Fs = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bo, i(0), 4))), base.Ui32(dk), base.Ui32(ix)))
	if dk != Fs {
		goto iG
	}
	if ix != 0 {
		goto cb
	}
	if Fr != 0 {
		goto iL
	}
	if -1 < dk {
		goto cb
	}
iL:
	Ft = Fn9368(m, bo, iw)
	a = m.M
cb:
	goto ak
ip:
	pO = pN
	goto iq
ir:
	it = pN
	goto is
iB:
	pQ = pP
	goto iC
iD:
	iv = pP
	goto iE
ca:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	Fu = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	pW = 0
	iy = dl & 2147483647
	if iy == 1 {
		goto iM
	}
	pX = dl + -1
iN:
	if iy == 2147483647 {
		goto iO
	}
	iz = pX
iP:
	Fv = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bo, i(0), 4))), base.Ui32(dl), base.Ui32(iz)))
	if dl != Fv {
		goto ca
	}
	if iz != 0 {
		goto cc
	}
	if Fu != 0 {
		goto iQ
	}
	if -1 < dl {
		goto cc
	}
iQ:
	Fw = Fn9368(m, bo, iy)
	a = m.M
cc:
	*J(p.Add(a, v(u(c))+984)) = 4
	*I(p.Add(a, v(u(c))+980)) = 0
	Fx = *I(p.Add(a, v(u(c))+996))
	*I(p.Add(a, v(u(c))+996)) = Fx | 65536
	Fy = Fn28620(m, g)
	a = m.M
	Fz = m.ExcPending
	if Fz != 0 {
		goto g
	}
	pY = *I(p.Add(a, v(u(c))+996))
	if 80299 < u(Fy) {
		p0 = pY
		goto iR
	}
	pZ = pY | 4
	*I(p.Add(a, v(u(c))+996)) = pZ
	p0 = pZ
iR:
	FA = Fn44937(m, c+1072, i(u(p0&4)>>2))
	a = m.M
	FB = m.ExcPending
	if FB != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+1004)) = 19036
	*I(p.Add(a, v(u(c))+1000)) = FA
	*I(p.Add(a, v(u(c))+1008)) = c + 1072
	goto b8
iH:
	pV = pU
	goto iI
iJ:
	ix = pU
	goto iK
iM:
	pX = pW
	goto iN
iO:
	iz = pW
	goto iP
iA:
	bp = *I(p.Add(a, v(u(g))+80))
	p1 = base.B2i32(bp == 1159)
	if bp == 1159 {
		goto b7
	}
	bb = Fn9626(m, c+2096)
	a = m.M
	FE = m.ExcPending
	if FE != 0 {
		goto g
	}
	FF = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	iA = 0
	p2 = Fn64572(m, FF, 65536, iA, iA)
	a = m.M
	if p2 == iA {
		goto iS
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(p2)), 0, 8))) = 1
iS:
	FG = *I(p.Add(a, u(bb)))
	iB = 0
	p3 = Fn64572(m, FG, 2, iB, iB)
	a = m.M
	if p3 == iB {
		goto iT
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(p3)), 0, 8))) = 10556
iT:
	if pH != 0 {
		goto iU
	}
	p4 = 18
iV:
	bM = 35
iW:
	p5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM+i(k[7]))), 0, 1))))
	if p5 == 47 {
		goto cd
	}
	if p5 == 92 {
		goto cd
	}
	bM = bM + -1
	goto iW
iU:
	p4 = 30
	goto iV
cd:
	iC = 0
	if (bM+-3)&-5 != 17 {
		cl = iC
		goto am
	}
	FH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM+i(k[17]))), 0, 1))))
	if FH != 112 {
		cl = iC
		goto am
	}
	FI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM+i(k[18]))), 0, 1))))
	if FI != 108 {
		cl = iC
		goto am
	}
	FJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM+i(k[19]))), 0, 1))))
	if FJ == 95 {
		goto iX
	}
	p6 = 0
iY:
	cl = p6
am:
	if cl == 0 {
		goto ce
	}
	FK = *I(p.Add(a, u(bb)))
	iD = 0
	iE = Fn64572(m, FK, 512, iD, iD)
	a = m.M
	if iE == iD {
		goto ce
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(iE)), 0, 4))) = cl
	FL = Fn9478(m, cl)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(iE)), 4, 4))) = FL
ce:
	FM = *I(p.Add(a, u(bb)))
	iF = 0
	p7 = Fn64572(m, FM, 128, iF, iF)
	a = m.M
	if p7 == iF {
		goto iZ
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(p7)), 0, 8))) = 4225
iZ:
	er = 31
i0:
	p8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(er+i(k[19]))), 0, 1))))
	if p8 == 47 {
		goto cf
	}
	if p8 == 92 {
		goto cf
	}
	iG = -1
	p9 = er + iG
	if p9 != iG {
		er = p9
		goto i0
	}
	iH = iG
i1:
	FN = *I(p.Add(a, u(bb)))
	iI = 0
	iJ = Fn64572(m, FN, 64, iI, iI)
	a = m.M
	if iJ == iI {
		goto i2
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(iJ)), 4, 4))) = 30 - iH
	*I(p.Add(a, u(iJ))) = iH + 519067
i2:
	FO = *I(p.Add(a, u(bb)))
	iK = 0
	iL = Fn64572(m, FO, 256, iK, iK)
	a = m.M
	if iL == iK {
		goto i3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(iL)), 4, 4))) = 12
	*I(p.Add(a, u(iL))) = 249334
i3:
	iM = p4 * 12
	FP = *I(p.Add(a, base.MemoryEA(m, v(u(iM)), 17904752, 4)))
	FQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(iM)), 17904763, 1))))
	FR = *I(p.Add(a, v(u(d))+v(k[49])))
	*I(p.Add(a, v(u(c))+444)) = FR
	*I(p.Add(a, v(u(c))+440)) = D
	*I(p.Add(a, v(u(c))+436)) = bp
	if FQ < 0 {
		goto i4
	}
	qa = iM + 17904752
i5:
	*I(p.Add(a, v(u(c))+432)) = qa
	FS = Fn9627(m, bb, 10556, c+432)
	a = m.M
	FT = m.ExcPending
	if FT != 0 {
		goto i6
	}
	goto ix
iX:
	p6 = 305676
	goto iY
i6:
	FU = i(m.ExcTag)
	Ou = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	FV = Fn9629(m, bb)
	a = m.M
	FW = m.ExcPending
	if FW != 0 {
		goto g
	}
	{
		m.ExcTag = u(FU)
		m.ExcVals[0] = v(Ou)
		m.ExcPending = 1
	}
	goto g
cf:
	iH = er
	goto i1
i4:
	qa = FP
	goto i5
Q:
	dm = 0
	goto P
iw:
	qe = bp + -2002
	if 11 < u(qe) {
		goto Q
	}
	if i(1)<<(uint(qe)%32)&2067 != 0 {
		dm = es
		goto P
	}
	goto Q
bK:
	iR = 0
	if (bN+-3)&-5 != 17 {
		cm = iR
		goto an
	}
	Gc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN+i(k[17]))), 0, 1))))
	if Gc != 112 {
		cm = iR
		goto an
	}
	Gd = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN+i(k[18]))), 0, 1))))
	if Gd != 108 {
		cm = iR
		goto an
	}
	Ge = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN+i(k[19]))), 0, 1))))
	if Ge == 95 {
		goto i7
	}
	qm = 0
i8:
	cm = qm
an:
	if cm == 0 {
		goto cg
	}
	Gf = *I(p.Add(a, u(bc)))
	iS = 0
	iT = Fn64572(m, Gf, 512, iS, iS)
	a = m.M
	if iT == iS {
		goto cg
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(iT)), 0, 4))) = cm
	Gg = Fn9478(m, cm)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(iT)), 4, 4))) = Gg
cg:
	Gh = *I(p.Add(a, u(bc)))
	iU = 0
	qn = Fn64572(m, Gh, 128, iU, iU)
	a = m.M
	if qn == iU {
		goto i9
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qn)), 0, 8))) = 5532
i9:
	ev = 31
ja:
	qo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ev+i(k[19]))), 0, 1))))
	if qo == 47 {
		goto ch
	}
	if qo == 92 {
		goto ch
	}
	iV = -1
	qp = ev + iV
	if qp != iV {
		ev = qp
		goto ja
	}
	iW = iV
jb:
	Gi = *I(p.Add(a, u(bc)))
	iX = 0
	iY = Fn64572(m, Gi, 64, iX, iX)
	a = m.M
	if iY == iX {
		goto jc
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(iY)), 4, 4))) = 30 - iW
	*I(p.Add(a, u(iY))) = iW + 519067
jc:
	Gj = *I(p.Add(a, u(bc)))
	iZ = 0
	i0 = Fn64572(m, Gj, 256, iZ, iZ)
	a = m.M
	if i0 == iZ {
		goto jd
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(i0)), 4, 4))) = 15
	*I(p.Add(a, u(i0))) = 255229
jd:
	Gk = *I(p.Add(a, u(d)))
	Gl = *I(p.Add(a, base.MemoryEA(m, v(u(Gk)), 8, 4)))
	Gm = m.T0[Gl].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	Gn = m.ExcPending
	if Gn != 0 {
		goto ci
	}
	*I(p.Add(a, v(u(c))+416)) = Gm
	Go = Fn9627(m, bc, 10566, c+416)
	a = m.M
	Gp = m.ExcPending
	if Gp != 0 {
		goto ci
	}
	goto ik
i7:
	qm = 305676
	goto i8
ci:
	Gq = i(m.ExcTag)
	Ow = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Gr = Fn9629(m, bc)
	a = m.M
	Gs = m.ExcPending
	if Gs != 0 {
		goto a
	}
	{
		m.ExcTag = u(Gq)
		m.ExcVals[0] = v(Ow)
		m.ExcPending = 1
	}
	goto a
ch:
	iW = ev
	goto jb
je:
	KI = Fn9629(m, bf)
	a = m.M
	KJ = m.ExcPending
	if KJ != 0 {
		goto a
	}
	KK = *I(p.Add(a, u(d)))
	KL = *I(p.Add(a, base.MemoryEA(m, v(u(KK)), 0, 4)))
	*I(p.Add(a, v(u(c))+240)) = 143277
	m.T0[KL].(func(*base.Module, i, i, i, i, i))(m, d, 1, 13125, 202486, c+240)
	a = m.M
	KM = m.ExcPending
	if KM != 0 {
		goto a
	}
	W = aX
	goto c
jf:
	Ky = Fn9629(m, bg)
	a = m.M
	Kz = m.ExcPending
	if Kz != 0 {
		goto a
	}
	KA = *I(p.Add(a, u(d)))
	KB = *I(p.Add(a, base.MemoryEA(m, v(u(KA)), 0, 4)))
	KC = *I(p.Add(a, v(u(c))+1068))
	KD = *I(p.Add(a, base.MemoryEA(m, v(u(KC)), 1756, 4)))
	KE = *I(p.Add(a, base.MemoryEA(m, v(u(KD)), 52, 4)))
	kB = 10934
	kC = 0
	eO = -40
jg:
	rX = *I(p.Add(a, base.MemoryEA(m, v(u(eO+i(k[3]))), 0, 4)))
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(eO+i(k[4]))), 0, 4)))
	if kB < kD {
		goto cj
	}
	if rX+kD <= kB {
		goto cj
	}
	KF = *I(p.Add(a, base.MemoryEA(m, v(u(KE)), 4, 4)))
	rY = 2
	KG = *I(p.Add(a, base.MemoryEA(m, v(u(KF+(kB-kD)<<(uint(rY)%32)+kC<<(uint(rY)%32))), 0, 4)))
	r0 = KG
jh:
	*I(p.Add(a, v(u(c))+288)) = r0
	m.T0[KB].(func(*base.Module, i, i, i, i, i))(m, d, 1, 10934, 202486, c+288)
	a = m.M
	KH = m.ExcPending
	if KH != 0 {
		goto a
	}
	W = aX
	goto c
ji:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(n))+92)) = 11011736
	*I(p.Add(a, u(n))) = 11011684
	Kr = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 451, 1))))
	if -1 < Kr {
		goto jj
	}
	Ks = *I(p.Add(a, v(u(n))+440))
	Kt = *I(p.Add(a, v(u(n))+448))
	Fn9018(m, Ks, Kt&2147483647)
	a = m.M
jj:
	*I(p.Add(a, v(u(n))+224)) = 11011844
	rW = *I(p.Add(a, v(u(n))+228))
	if rW == 0 {
		goto jk
	}
	Ku = i(*B(p.Add(a, v(u(n))+232)))
	if Ku != 1 {
		goto jl
	}
	Fn9058(m, rW)
	a = m.M
jl:
	*I(p.Add(a, v(u(n))+228)) = 0
jk:
	*I(p.Add(a, v(u(n))+92)) = 10996780
	*I(p.Add(a, u(n))) = 10996760
	Kv = i(*S(p.Add(a, v(u(n))+203)))
	if -1 < Kv {
		goto jm
	}
	Kw = *I(p.Add(a, v(u(n))+192))
	Kx = *I(p.Add(a, v(u(n))+200))
	Fn9018(m, Kw, Kx&2147483647)
	a = m.M
jm:
	W = aX
	goto c
jn:
	Kp = Fn9629(m, bh)
	a = m.M
	Kq = m.ExcPending
	if Kq != 0 {
		goto a
	}
	W = aX
	goto c
jo:
	Ki = *I(p.Add(a, base.MemoryEA(m, v(u(rN)), 1756, 4)))
	Kj = *I(p.Add(a, base.MemoryEA(m, v(u(Ki)), 52, 4)))
	ky = 13117
	kz = 0
	eN = -40
jp:
	rS = *I(p.Add(a, base.MemoryEA(m, v(u(eN+i(k[3]))), 0, 4)))
	kA = *I(p.Add(a, base.MemoryEA(m, v(u(eN+i(k[4]))), 0, 4)))
	if ky < kA {
		goto ck
	}
	if rS+kA <= ky {
		goto ck
	}
	Kk = *I(p.Add(a, base.MemoryEA(m, v(u(Kj)), 4, 4)))
	rT = 2
	Kl = *I(p.Add(a, base.MemoryEA(m, v(u(Kk+(ky-kA)<<(uint(rT)%32)+kz<<(uint(rT)%32))), 0, 4)))
	rV = Kl
jq:
	Km = *I(p.Add(a, u(d)))
	Kn = *I(p.Add(a, base.MemoryEA(m, v(u(Km)), 0, 4)))
	*I(p.Add(a, v(u(c))+320)) = 1346556
	m.T0[Kn].(func(*base.Module, i, i, i, i, i))(m, d, 1, 13117, rV, c+320)
	a = m.M
	Ko = m.ExcPending
	if Ko != 0 {
		goto a
	}
	W = aX
	goto c
im:
	i1 = 0
	Gv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i1, i(17704340), 4)))))
	if Gv != 0 {
		W = i1
		goto c
	}
	Gw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Gt, i(6288), 4)))))
	if Gw != 0 {
		W = i1
		goto c
	}
	ew = *I(p.Add(a, v(u(c))+1068))
	Gx = 0
	Ox = *J(p.Add(a, k[50]))
	*J(p.Add(a, base.MemoryEA(m, v(u(ew)), 4316, 8))) = Ox
	i2 = *I(p.Add(a, v(u(ew))+v(k[9])))
	if i2 == Gx {
		goto jr
	}
	Gy = *I(p.Add(a, base.MemoryEA(m, v(u(i2)), 0, 4)))
	Gz = *I(p.Add(a, base.MemoryEA(m, v(u(Gy)), 108, 4)))
	GA = m.T0[Gz].(func(*base.Module, i) i)(m, i2)
	a = m.M
	GB = m.ExcPending
	if GB != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ew, i(3300), 4))), u(GA))
jr:
	*I(p.Add(a, base.MemoryEA(m, v(u(ew)), 6096, 4))) = 0
	GC = Fn28676(m, g, c+976)
	a = m.M
	GD = m.ExcPending
	if GD != 0 {
		goto a
	}
	if GC == 0 {
		goto js
	}
	bq = *I(p.Add(a, v(u(g))+80))
	qq = base.B2i32(bq == 1159)
	if bq == 1159 {
		goto ao
	}
	GE = base.AtomicLoad32_8u(m, d, i(1497))
	if GE != 0 {
		goto ao
	}
	bd = Fn9626(m, c+1072)
	a = m.M
	GF = m.ExcPending
	if GF != 0 {
		goto a
	}
	GG = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	i3 = 0
	qr = Fn64572(m, GG, 65536, i3, i3)
	a = m.M
	if qr == i3 {
		goto jt
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qr)), 0, 8))) = 1
jt:
	GH = *I(p.Add(a, u(bd)))
	i4 = 0
	qs = Fn64572(m, GH, 2, i4, i4)
	a = m.M
	if qs == i4 {
		goto ju
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qs)), 0, 8))) = 10557
ju:
	bO = 35
jv:
	qt = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO+i(k[7]))), 0, 1))))
	if qt == 47 {
		goto cl
	}
	if qt == 92 {
		goto cl
	}
	bO = bO + -1
	goto jv
ap:
	*I(p.Add(a, v(u(c))+972)) = jr
	aX = 4
	Hq = *I(p.Add(a, v(u(c))+1068))
	Hr = Fn45817(m, Hq, d, 78776)
	a = m.M
	Hs = m.ExcPending
	if Hs != 0 {
		goto a
	}
	if Hr != 0 {
		W = aX
		goto c
	}
	qJ = *I(p.Add(a, v(u(c))+972))
	if qJ != -1 {
		goto jw
	}
	jt = *I(p.Add(a, v(u(g))+80))
	if jt == 1041 {
		goto jx
	}
	if jt == 1236 {
		goto jy
	}
	if jt != 2020 {
		goto jz
	}
	bf = Fn9626(m, c+1072)
	a = m.M
	Ht = m.ExcPending
	if Ht != 0 {
		goto a
	}
	Hu = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	ju = 0
	qK = Fn64572(m, Hu, 65536, ju, ju)
	a = m.M
	if qK == ju {
		goto jA
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qK)), 0, 8))) = 1
jA:
	Hv = *I(p.Add(a, u(bf)))
	jv = 0
	qL = Fn64572(m, Hv, 2, jv, jv)
	a = m.M
	if qL == jv {
		goto jB
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qL)), 0, 8))) = 10567
jB:
	bQ = 35
jC:
	qM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ+i(k[7]))), 0, 1))))
	if qM == 47 {
		goto cm
	}
	if qM == 92 {
		goto cm
	}
	bQ = bQ + -1
	goto jC
ao:
	qH = -1
	ez = 1
	if 2001 < bq {
		goto jD
	}
	switch bq + -1159 {
	case 0, 2:
		dn = ez
		goto R
	case 1:
		goto S
	default:
	}
	if bq == 1040 {
		dn = ez
		goto R
	}
	if bq != 1053 {
		goto S
	}
	dn = ez
R:
	if dn == 0 {
		jr = qH
		js = qq
		goto ap
	}
	Hp = 1
	*B(p.Add(a, v(u(d))+v(k[12]))) = b(Hp)
	jr = qH
	js = qq
	goto ap
jE:
	Hn = Fn9629(m, bd)
	a = m.M
	Ho = m.ExcPending
	if Ho != 0 {
		goto a
	}
	goto ao
js:
	qy = *I(p.Add(a, v(u(c))+1012))
	if qy != 0 {
		goto jF
	}
	be = Fn9626(m, c+1072)
	a = m.M
	GZ = m.ExcPending
	if GZ != 0 {
		goto a
	}
	G2 = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	jf = 0
	qz = Fn64572(m, G2, 65536, jf, jf)
	a = m.M
	if qz == jf {
		goto jG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qz)), 0, 8))) = 0
jG:
	G3 = *I(p.Add(a, u(be)))
	jg = 0
	qA = Fn64572(m, G3, 2, jg, jg)
	a = m.M
	if qA == jg {
		goto jH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qA)), 0, 8))) = 10558
jH:
	bP = 35
jI:
	qB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP+i(k[7]))), 0, 1))))
	if qB == 47 {
		goto cn
	}
	if qB == 92 {
		goto cn
	}
	bP = bP + -1
	goto jI
cl:
	i5 = 0
	if (bO+-3)&-5 != 17 {
		cn = i5
		goto aq
	}
	GI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO+i(k[17]))), 0, 1))))
	if GI != 112 {
		cn = i5
		goto aq
	}
	GJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO+i(k[18]))), 0, 1))))
	if GJ != 108 {
		cn = i5
		goto aq
	}
	GK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO+i(k[19]))), 0, 1))))
	if GK == 95 {
		goto jJ
	}
	qu = 0
jK:
	cn = qu
aq:
	if cn == 0 {
		goto co
	}
	GL = *I(p.Add(a, u(bd)))
	i6 = 0
	i7 = Fn64572(m, GL, 512, i6, i6)
	a = m.M
	if i7 == i6 {
		goto co
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(i7)), 0, 4))) = cn
	GM = Fn9478(m, cn)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(i7)), 4, 4))) = GM
co:
	GN = *I(p.Add(a, u(bd)))
	i8 = 0
	qv = Fn64572(m, GN, 128, i8, i8)
	a = m.M
	if qv == i8 {
		goto jL
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qv)), 0, 8))) = 4265
jL:
	ex = 31
jM:
	qw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ex+i(k[19]))), 0, 1))))
	if qw == 47 {
		goto cp
	}
	if qw == 92 {
		goto cp
	}
	i9 = -1
	qx = ex + i9
	if qx != i9 {
		ex = qx
		goto jM
	}
	ja = i9
jN:
	GO = *I(p.Add(a, u(bd)))
	jb = 0
	jc = Fn64572(m, GO, 64, jb, jb)
	a = m.M
	if jc == jb {
		goto jO
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jc)), 4, 4))) = 30 - ja
	*I(p.Add(a, u(jc))) = ja + 519067
jO:
	GP = *I(p.Add(a, u(bd)))
	jd = 0
	je = Fn64572(m, GP, 256, jd, jd)
	a = m.M
	if je == jd {
		goto jP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(je)), 4, 4))) = 10
	*I(p.Add(a, u(je))) = 78259
jP:
	GQ = *I(p.Add(a, u(d)))
	GR = *I(p.Add(a, base.MemoryEA(m, v(u(GQ)), 8, 4)))
	GS = m.T0[GR].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	GT = m.ExcPending
	if GT != 0 {
		goto cq
	}
	*I(p.Add(a, v(u(c))+408)) = bq
	*I(p.Add(a, v(u(c))+404)) = D
	*I(p.Add(a, v(u(c))+400)) = GS
	GU = Fn9627(m, bd, 10557, c+400)
	a = m.M
	GV = m.ExcPending
	if GV != 0 {
		goto cq
	}
	goto jE
jJ:
	qu = 305676
	goto jK
cq:
	GW = i(m.ExcTag)
	Oy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	GX = Fn9629(m, bd)
	a = m.M
	GY = m.ExcPending
	if GY != 0 {
		goto a
	}
	{
		m.ExcTag = u(GW)
		m.ExcVals[0] = v(Oy)
		m.ExcPending = 1
	}
	goto a
cp:
	ja = ex
	goto jN
cr:
	jr = qG
	js = 0
	goto ap
jQ:
	Hl = Fn9629(m, be)
	a = m.M
	Hm = m.ExcPending
	if Hm != 0 {
		goto a
	}
	qG = -1
	goto cr
jF:
	qG = qy + -1
	goto cr
cn:
	jh = 0
	if (bP+-3)&-5 != 17 {
		co = jh
		goto ar
	}
	G4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP+i(k[17]))), 0, 1))))
	if G4 != 112 {
		co = jh
		goto ar
	}
	G5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP+i(k[18]))), 0, 1))))
	if G5 != 108 {
		co = jh
		goto ar
	}
	G6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP+i(k[19]))), 0, 1))))
	if G6 == 95 {
		goto jR
	}
	qC = 0
jS:
	co = qC
ar:
	if co == 0 {
		goto cs
	}
	G7 = *I(p.Add(a, u(be)))
	ji = 0
	jj = Fn64572(m, G7, 512, ji, ji)
	a = m.M
	if jj == ji {
		goto cs
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jj)), 0, 4))) = co
	G8 = Fn9478(m, co)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(jj)), 4, 4))) = G8
cs:
	G9 = *I(p.Add(a, u(be)))
	jk = 0
	qD = Fn64572(m, G9, 128, jk, jk)
	a = m.M
	if qD == jk {
		goto jT
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qD)), 0, 8))) = 4274
jT:
	ey = 31
jU:
	qE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ey+i(k[19]))), 0, 1))))
	if qE == 47 {
		goto ct
	}
	if qE == 92 {
		goto ct
	}
	jl = -1
	qF = ey + jl
	if qF != jl {
		ey = qF
		goto jU
	}
	jm = jl
jV:
	Ha = *I(p.Add(a, u(be)))
	jn = 0
	jo = Fn64572(m, Ha, 64, jn, jn)
	a = m.M
	if jo == jn {
		goto jW
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jo)), 4, 4))) = 30 - jm
	*I(p.Add(a, u(jo))) = jm + 519067
jW:
	Hb = *I(p.Add(a, u(be)))
	jp = 0
	jq = Fn64572(m, Hb, 256, jp, jp)
	a = m.M
	if jq == jp {
		goto jX
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jq)), 4, 4))) = 10
	*I(p.Add(a, u(jq))) = 78259
jX:
	Hc = *I(p.Add(a, u(d)))
	Hd = *I(p.Add(a, base.MemoryEA(m, v(u(Hc)), 8, 4)))
	He = m.T0[Hd].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	Hf = m.ExcPending
	if Hf != 0 {
		goto cu
	}
	*I(p.Add(a, v(u(c))+392)) = D
	*I(p.Add(a, v(u(c))+388)) = 17711136
	*I(p.Add(a, v(u(c))+384)) = He
	Hg = Fn9627(m, be, 10558, c+384)
	a = m.M
	Hh = m.ExcPending
	if Hh != 0 {
		goto cu
	}
	goto jQ
jR:
	qC = 305676
	goto jS
cu:
	Hi = i(m.ExcTag)
	Oz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Hj = Fn9629(m, be)
	a = m.M
	Hk = m.ExcPending
	if Hk != 0 {
		goto a
	}
	{
		m.ExcTag = u(Hi)
		m.ExcVals[0] = v(Oz)
		m.ExcPending = 1
	}
	goto a
ct:
	jm = ey
	goto jV
S:
	dn = 0
	goto R
jD:
	qI = bq + -2002
	if 11 < u(qI) {
		goto S
	}
	if i(1)<<(uint(qI)%32)&2067 != 0 {
		dn = ez
		goto R
	}
	goto S
jw:
	q3 = 0
	*I(p.Add(a, v(u(c))+1036)) = q3
	eD = *I(p.Add(a, v(u(c))+1068))
	OC = *J(p.Add(a, k[51]))
	*J(p.Add(a, base.MemoryEA(m, v(u(eD)), 4316, 8))) = OC
	jV = *I(p.Add(a, v(u(eD))+v(k[9])))
	if jV == q3 {
		jW = qJ
		goto jY
	}
	Ib = *I(p.Add(a, base.MemoryEA(m, v(u(jV)), 0, 4)))
	Ic = *I(p.Add(a, base.MemoryEA(m, v(u(Ib)), 108, 4)))
	Id = m.T0[Ic].(func(*base.Module, i) i)(m, jV)
	a = m.M
	Ie = m.ExcPending
	if Ie != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, eD, i(3300), 4))), u(Id))
	If = *I(p.Add(a, v(u(c))+972))
	jW = If
jY:
	Ig = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(eD)), 6096, 4))) = Ig
	Ih = *I(p.Add(a, v(u(g))+16))
	jX = Ih + 1
	*I(p.Add(a, v(u(c))+2096)) = jX
	q4 = *I(p.Add(a, k[42]))
	Ii = *I(p.Add(a, base.MemoryEA(m, v(u(q4)), 4, 4)))
	if Ii == 14814388 {
		q5 = jX
		jY = jW
		goto jZ
	}
	Ij = *I(p.Add(a, v(u(c))+1068))
	Ik = Fn45152(m, q4, Ij, d, jX, jW, c+2096, c+972)
	a = m.M
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	if Ik != 0 {
		goto j0
	}
	Im = *I(p.Add(a, v(u(c))+2096))
	In = *I(p.Add(a, v(u(c))+972))
	q5 = Im
	jY = In
jZ:
	Io = i(*B(p.Add(a, base.MemoryEA(m, v(u(q5)), 4, 1))))
	q6 = Io + -33
	if 9 < u(q6) {
		j2 = jY
		goto as
	}
	if i(1)<<(uint(q6)%32)&515 == 0 {
		j2 = jY
		goto as
	}
	Ip = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if Ip&15 != 0 {
		goto j1
	}
	q7 = 0
	Iq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(q7), base.Ui32(i(10))))
	if Iq == q7 {
		goto j2
	}
j1:
	Ir = Fn9547(m, t, 0)
	a = m.M
j2:
	Is = *I(p.Add(a, v(u(c))+2096))
	It = *I(p.Add(a, v(u(d))+v(k[14])))
	n = Fn44327(m, c+1072, Is, It)
	a = m.M
	Iu = m.ExcPending
	if Iu != 0 {
		goto a
	}
	Iv = Fn9550(m, t)
	a = m.M
	q8 = *I(p.Add(a, v(u(c))+1336))
	if q8 == 0 {
		goto j3
	}
	Iw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q8)), 42, 1))))
	if Iw != 0 {
		goto j4
	}
j3:
	Ix = *I(p.Add(a, v(u(c))+1068))
	Iy = *I(p.Add(a, base.MemoryEA(m, v(u(Ix)), 1756, 4)))
	Iz = *I(p.Add(a, base.MemoryEA(m, v(u(Iy)), 52, 4)))
	jZ = 13122
	j0 = 0
	eE = -40
j5:
	q9 = *I(p.Add(a, base.MemoryEA(m, v(u(eE+i(k[3]))), 0, 4)))
	j1 = *I(p.Add(a, base.MemoryEA(m, v(u(eE+i(k[4]))), 0, 4)))
	if jZ < j1 {
		goto cv
	}
	if q9+j1 <= jZ {
		goto cv
	}
	IA = *I(p.Add(a, base.MemoryEA(m, v(u(Iz)), 4, 4)))
	ra = 2
	IB = *I(p.Add(a, base.MemoryEA(m, v(u(IA+(jZ-j1)<<(uint(ra)%32)+j0<<(uint(ra)%32))), 0, 4)))
	rc = IB
j6:
	IC = *I(p.Add(a, u(d)))
	ID = *I(p.Add(a, base.MemoryEA(m, v(u(IC)), 0, 4)))
	*I(p.Add(a, v(u(c))+352)) = 435233
	m.T0[ID].(func(*base.Module, i, i, i, i, i))(m, d, 1, 13122, rc, c+352)
	a = m.M
	IE = m.ExcPending
	if IE != 0 {
		goto j7
	}
	goto ji
jz:
	H8 = *I(p.Add(a, v(u(c))+1068))
	H9 = Fn45818(m, H8, g, d, c+1036, js, 18385096)
	a = m.M
	Ia = m.ExcPending
	if Ia != 0 {
		goto a
	}
	if H9 != 0 {
		goto j8
	}
	q2 = 8
j9:
	W = q2
	goto c
jx:
	bg = Fn9626(m, c+1072)
	a = m.M
	HS = m.ExcPending
	if HS != 0 {
		goto a
	}
	HT = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	jJ = 0
	qV = Fn64572(m, HT, 65536, jJ, jJ)
	a = m.M
	if qV == jJ {
		goto ka
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qV)), 0, 8))) = 1
ka:
	HU = *I(p.Add(a, u(bg)))
	jK = 0
	qW = Fn64572(m, HU, 2, jK, jK)
	a = m.M
	if qW == jK {
		goto kb
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qW)), 0, 8))) = 10568
kb:
	bR = 35
kc:
	qX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR+i(k[7]))), 0, 1))))
	if qX == 47 {
		goto cw
	}
	if qX == 92 {
		goto cw
	}
	bR = bR + -1
	goto kc
jy:
	HK = *I(p.Add(a, v(u(c))+1068))
	HL = *I(p.Add(a, base.MemoryEA(m, v(u(HK)), 1756, 4)))
	HM = *I(p.Add(a, base.MemoryEA(m, v(u(HL)), 52, 4)))
	jG = 1236
	jH = 0
	eB = -40
kd:
	qR = *I(p.Add(a, base.MemoryEA(m, v(u(eB+i(k[3]))), 0, 4)))
	jI = *I(p.Add(a, base.MemoryEA(m, v(u(eB+i(k[4]))), 0, 4)))
	if jG < jI {
		goto cx
	}
	if qR+jI <= jG {
		goto cx
	}
	HN = *I(p.Add(a, base.MemoryEA(m, v(u(HM)), 4, 4)))
	qS = 2
	HO = *I(p.Add(a, base.MemoryEA(m, v(u(HN+(jG-jI)<<(uint(qS)%32)+jH<<(uint(qS)%32))), 0, 4)))
	qU = HO
ke:
	HP = *I(p.Add(a, u(d)))
	HQ = *I(p.Add(a, base.MemoryEA(m, v(u(HP)), 0, 4)))
	*I(p.Add(a, v(u(c))+276)) = D
	*I(p.Add(a, v(u(c))+272)) = 1236
	m.T0[HQ].(func(*base.Module, i, i, i, i, i))(m, d, 1, 13114, qU, c+272)
	a = m.M
	HR = m.ExcPending
	if HR != 0 {
		goto a
	}
	W = aX
	goto c
cm:
	jw = 0
	if (bQ+-3)&-5 != 17 {
		cp = jw
		goto at
	}
	Hw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ+i(k[17]))), 0, 1))))
	if Hw != 112 {
		cp = jw
		goto at
	}
	Hx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ+i(k[18]))), 0, 1))))
	if Hx != 108 {
		cp = jw
		goto at
	}
	Hy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ+i(k[19]))), 0, 1))))
	if Hy == 95 {
		goto kf
	}
	qN = 0
kg:
	cp = qN
at:
	if cp == 0 {
		goto cy
	}
	Hz = *I(p.Add(a, u(bf)))
	jx = 0
	jy = Fn64572(m, Hz, 512, jx, jx)
	a = m.M
	if jy == jx {
		goto cy
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jy)), 0, 4))) = cp
	HA = Fn9478(m, cp)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(jy)), 4, 4))) = HA
cy:
	HB = *I(p.Add(a, u(bf)))
	jz = 0
	qO = Fn64572(m, HB, 128, jz, jz)
	a = m.M
	if qO == jz {
		goto kh
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qO)), 0, 8))) = 5567
kh:
	eA = 31
ki:
	qP = i(*B(p.Add(a, base.MemoryEA(m, v(u(eA+i(k[19]))), 0, 1))))
	if qP == 47 {
		goto cz
	}
	if qP == 92 {
		goto cz
	}
	jA = -1
	qQ = eA + jA
	if qQ != jA {
		eA = qQ
		goto ki
	}
	jB = jA
kj:
	HC = *I(p.Add(a, u(bf)))
	jC = 0
	jD = Fn64572(m, HC, 64, jC, jC)
	a = m.M
	if jD == jC {
		goto kk
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jD)), 4, 4))) = 30 - jB
	*I(p.Add(a, u(jD))) = jB + 519067
kk:
	HD = *I(p.Add(a, u(bf)))
	jE = 0
	jF = Fn64572(m, HD, 256, jE, jE)
	a = m.M
	if jF == jE {
		goto kl
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jF)), 4, 4))) = 15
	*I(p.Add(a, u(jF))) = 255229
kl:
	HE = *I(p.Add(a, k[52]))
	*I(p.Add(a, v(u(c))+256)) = HE
	HF = Fn9627(m, bf, 10567, c+256)
	a = m.M
	HG = m.ExcPending
	if HG != 0 {
		goto km
	}
	goto je
kf:
	qN = 305676
	goto kg
km:
	HH = i(m.ExcTag)
	OA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	HI = Fn9629(m, bf)
	a = m.M
	HJ = m.ExcPending
	if HJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(HH)
		m.ExcVals[0] = v(OA)
		m.ExcPending = 1
	}
	goto a
cz:
	jB = eA
	goto kj
kn:
	qU = 433701
	goto ke
cx:
	qT = eB + 4
	if qT != 0 {
		jH = qR + jH
		eB = qT
		goto kd
	}
	goto kn
cw:
	jL = 0
	if (bR+-3)&-5 != 17 {
		cq = jL
		goto au
	}
	HV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR+i(k[17]))), 0, 1))))
	if HV != 112 {
		cq = jL
		goto au
	}
	HW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR+i(k[18]))), 0, 1))))
	if HW != 108 {
		cq = jL
		goto au
	}
	HX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR+i(k[19]))), 0, 1))))
	if HX == 95 {
		goto ko
	}
	qY = 0
kp:
	cq = qY
au:
	if cq == 0 {
		goto cA
	}
	HY = *I(p.Add(a, u(bg)))
	jM = 0
	jN = Fn64572(m, HY, 512, jM, jM)
	a = m.M
	if jN == jM {
		goto cA
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jN)), 0, 4))) = cq
	HZ = Fn9478(m, cq)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(jN)), 4, 4))) = HZ
cA:
	H0 = *I(p.Add(a, u(bg)))
	jO = 0
	qZ = Fn64572(m, H0, 128, jO, jO)
	a = m.M
	if qZ == jO {
		goto kq
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(qZ)), 0, 8))) = 5579
kq:
	eC = 31
kr:
	q0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(eC+i(k[19]))), 0, 1))))
	if q0 == 47 {
		goto cB
	}
	if q0 == 92 {
		goto cB
	}
	jP = -1
	q1 = eC + jP
	if q1 != jP {
		eC = q1
		goto kr
	}
	jQ = jP
ks:
	H1 = *I(p.Add(a, u(bg)))
	jR = 0
	jS = Fn64572(m, H1, 64, jR, jR)
	a = m.M
	if jS == jR {
		goto kt
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jS)), 4, 4))) = 30 - jQ
	*I(p.Add(a, u(jS))) = jQ + 519067
kt:
	H2 = *I(p.Add(a, u(bg)))
	jT = 0
	jU = Fn64572(m, H2, 256, jT, jT)
	a = m.M
	if jU == jT {
		goto ku
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(jU)), 4, 4))) = 15
	*I(p.Add(a, u(jU))) = 255229
ku:
	H3 = Fn9627(m, bg, 10568, 0)
	a = m.M
	H4 = m.ExcPending
	if H4 != 0 {
		goto kv
	}
	goto jf
ko:
	qY = 305676
	goto kp
kv:
	H5 = i(m.ExcTag)
	OB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H6 = Fn9629(m, bg)
	a = m.M
	H7 = m.ExcPending
	if H7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(H5)
		m.ExcVals[0] = v(OB)
		m.ExcPending = 1
	}
	goto a
cB:
	jQ = eC
	goto ks
j8:
	q2 = 4
	goto j9
i:
	JS = *I(p.Add(a, v(u(c))+2096))
	JT = *I(p.Add(a, v(u(c))+972))
	rD = Fn45821(m, d, JS, JT, 1)
	a = m.M
	JU = m.ExcPending
	if JU != 0 {
		goto a
	}
	if rD != 1 {
		goto kw
	}
	JV = *I(p.Add(a, v(u(c))+1068))
	JW = *I(p.Add(a, base.MemoryEA(m, v(u(JV)), 1756, 4)))
	JX = *I(p.Add(a, base.MemoryEA(m, v(u(JW)), 52, 4)))
	kr = 13122
	ks = 0
	eJ = -40
kx:
	rE = *I(p.Add(a, base.MemoryEA(m, v(u(eJ+i(k[3]))), 0, 4)))
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(eJ+i(k[4]))), 0, 4)))
	if kr < kt {
		goto cC
	}
	if rE+kt <= kr {
		goto cC
	}
	JY = *I(p.Add(a, base.MemoryEA(m, v(u(JX)), 4, 4)))
	rF = 2
	JZ = *I(p.Add(a, base.MemoryEA(m, v(u(JY+(kr-kt)<<(uint(rF)%32)+ks<<(uint(rF)%32))), 0, 4)))
	rH = JZ
ky:
	J0 = *I(p.Add(a, u(d)))
	J1 = *I(p.Add(a, base.MemoryEA(m, v(u(J0)), 0, 4)))
	*I(p.Add(a, v(u(c))+304)) = 435233
	m.T0[J1].(func(*base.Module, i, i, i, i, i))(m, d, 1, 13122, rH, c+304)
	a = m.M
	J2 = m.ExcPending
	if J2 != 0 {
		goto a
	}
	W = aX
	goto c
kz:
	Jy = 0
	base.AtomicStore32_8(m, r, i(6960), Jy)
	Jz = i(*S(p.Add(a, v(u(c))+2123)))
	if -1 < Jz {
		goto kA
	}
	JA = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 4)))
	JB = *I(p.Add(a, v(u(c))+2120))
	Fn9018(m, JA, JB&2147483647)
	a = m.M
kA:
	if cr == 0 {
		goto i
	}
	bh = Fn9626(m, c+1072)
	a = m.M
	JC = m.ExcPending
	if JC != 0 {
		goto a
	}
	JD = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	kf = 0
	rw = Fn64572(m, JD, 65536, kf, kf)
	a = m.M
	if rw == kf {
		goto kB
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(rw)), 0, 8))) = 1
kB:
	JE = *I(p.Add(a, u(bh)))
	kg = 0
	rx = Fn64572(m, JE, 2, kg, kg)
	a = m.M
	if rx == kg {
		goto kC
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(rx)), 0, 8))) = 10569
kC:
	bS = 35
kD:
	ry = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS+i(k[7]))), 0, 1))))
	if ry == 47 {
		goto cD
	}
	if ry == 92 {
		goto cD
	}
	bS = bS + -1
	goto kD
j0:
	Jq = *I(p.Add(a, v(u(c))+1068))
	Jr = *I(p.Add(a, base.MemoryEA(m, v(u(Jq)), 1756, 4)))
	Js = *I(p.Add(a, base.MemoryEA(m, v(u(Jr)), 52, 4)))
	kc = 13117
	kd = 0
	eH = -40
kE:
	rs = *I(p.Add(a, base.MemoryEA(m, v(u(eH+i(k[3]))), 0, 4)))
	ke = *I(p.Add(a, base.MemoryEA(m, v(u(eH+i(k[4]))), 0, 4)))
	if kc < ke {
		goto cE
	}
	if rs+ke <= kc {
		goto cE
	}
	Jt = *I(p.Add(a, base.MemoryEA(m, v(u(Js)), 4, 4)))
	rt = 2
	Ju = *I(p.Add(a, base.MemoryEA(m, v(u(Jt+(kc-ke)<<(uint(rt)%32)+kd<<(uint(rt)%32))), 0, 4)))
	rv = Ju
kF:
	Jv = *I(p.Add(a, u(d)))
	Jw = *I(p.Add(a, base.MemoryEA(m, v(u(Jv)), 0, 4)))
	*I(p.Add(a, v(u(c))+368)) = 316216
	m.T0[Jw].(func(*base.Module, i, i, i, i, i))(m, d, 1, 13117, rv, c+368)
	a = m.M
	Jx = m.ExcPending
	if Jx != 0 {
		goto a
	}
	W = aX
	goto c
as:
	OE = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(6944), 8)))))
	if OE == 0 {
		goto i
	}
	OF = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(6944), 8)))))
	if OF == 0 {
		goto i
	}
	OG = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(6944), 8)))))
	OH = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(6952), 8)))))
	s6 = base.I64_extend_i32_u(j2)
	if v(OH+s6) <= v(OG) {
		goto i
	}
	IV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9692, 4)))
	if IV&-5 != 0 {
		goto i
	}
	IW = *I(p.Add(a, v(u(c))+2096))
	rf = i(*B(p.Add(a, base.MemoryEA(m, v(u(IW)), 4, 1))))
	if rf == 4 {
		goto i
	}
	if rf == 15 {
		goto i
	}
	j3 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 5248, 4)))
	s7 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ui)), 0, 8))) = s7
	*J(p.Add(a, v(u(c))+1072)) = s7
	do = *I(p.Add(a, base.MemoryEA(m, v(u(j3)), 1492, 4)))
	j4 = 1
	base.AtomicStore32_8(m, r, i(6960), j4)
	IX = Fn45820(m, j3, j4, j4)
	a = m.M
	IY = m.ExcPending
	if IY != 0 {
		goto a
	}
	IZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if IZ&15 != 0 {
		goto kG
	}
	rg = 0
	I0 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(rg), base.Ui32(i(10))))
	if I0 == rg {
		goto kH
	}
kG:
	I1 = Fn9547(m, t, 0)
	a = m.M
kH:
	eF = Fn9646(m, c+2112, aE)
	a = m.M
	I2 = m.ExcPending
	if I2 != 0 {
		goto a
	}
	I3 = Fn9550(m, t)
	a = m.M
	I4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if I4&15 != 0 {
		goto kI
	}
	rh = 0
	I5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4))), base.Ui32(rh), base.Ui32(i(10))))
	if I5 == rh {
		goto kJ
	}
kI:
	I6 = Fn9547(m, C, 0)
	a = m.M
kJ:
	I7 = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	I8 = *I(p.Add(a, base.MemoryEA(m, v(u(I7)), 8, 4)))
	m.T0[I8].(func(*base.Module, i, i, i, i, i, i, i, i))(m, do, ax, C, 14770000, c+1072, 439859, 519066, 3127)
	a = m.M
	I9 = m.ExcPending
	if I9 != 0 {
		goto cF
	}
kK:
	ri = 0
	OI = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(6944), 8)))))
	if OI == 0 {
		cr = ri
		goto l
	}
	OJ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(6944), 8)))))
	OK = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(6952), 8)))))
	if v(OK+s6) <= v(OJ) {
		cr = ri
		goto l
	}
	j5 = 1
	Ja = base.AtomicLoad32_8u(m, j3, i(1497))
	if Ja != 0 {
		cr = j5
		goto l
	}
	Jb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if Jb != 0 {
		cr = j5
		goto l
	}
	Jc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, do, i(6288), 4)))))
	if Jc != 0 {
		cr = j5
		goto l
	}
	Jd = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6968, 4)))
	j6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 6975, 1))))
	if j6 < 0 {
		goto kL
	}
	eG = j6
kM:
	Je = *I(p.Add(a, v(u(c))+2116))
	j7 = i(*S(p.Add(a, v(u(c))+2123)))
	if j7 < 0 {
		goto kN
	}
	rj = j7
kO:
	if eG != rj {
		goto kP
	}
	rk = 0
	Jf = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if j6 < rk {
		goto kQ
	}
	rl = aw
kR:
	Jg = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 4)))
	if j7 < 0 {
		goto kS
	}
	rm = eF
kT:
	j8 = 0
	if eG == j8 {
		kb = j8
		goto cG
	}
	j9 = rl
	ka = rm
	rn = eG
kU:
	ro = i(*B(p.Add(a, base.MemoryEA(m, v(u(j9)), 0, 1))))
	rp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ka)), 0, 1))))
	if ro != rp {
		goto kV
	}
	rq = 1
	rr = rn + -1
	if rr != 0 {
		j9 = j9 + rq
		ka = ka + rq
		rn = rr
		goto kU
	}
	kb = j8
cG:
	if kb == 0 {
		cr = rk
		goto l
	}
kP:
	Jh = Fn9520(m, ax, C, 0)
	a = m.M
	goto kK
j4:
	IN = *I(p.Add(a, v(u(c))+1224))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(n))+92)) = 11011736
	*I(p.Add(a, u(n))) = 11011684
	IO = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 451, 1))))
	if -1 < IO {
		goto kW
	}
	IP = *I(p.Add(a, v(u(n))+440))
	IQ = *I(p.Add(a, v(u(n))+448))
	Fn9018(m, IP, IQ&2147483647)
	a = m.M
kW:
	*I(p.Add(a, v(u(n))+224)) = 11011844
	re = *I(p.Add(a, v(u(n))+228))
	if re == 0 {
		goto kX
	}
	IR = i(*B(p.Add(a, v(u(n))+232)))
	if IR != 1 {
		goto kY
	}
	Fn9058(m, re)
	a = m.M
kY:
	*I(p.Add(a, v(u(n))+228)) = 0
kX:
	*I(p.Add(a, v(u(n))+92)) = 10996780
	*I(p.Add(a, u(n))) = 10996760
	IS = i(*S(p.Add(a, v(u(n))+203)))
	if -1 < IS {
		goto kZ
	}
	IT = *I(p.Add(a, v(u(n))+192))
	IU = *I(p.Add(a, v(u(n))+200))
	Fn9018(m, IT, IU&2147483647)
	a = m.M
kZ:
	j2 = IN
	goto as
j7:
	IF = i(m.ExcTag)
	OD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(n))+92)) = 11011736
	*I(p.Add(a, u(n))) = 11011684
	IG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 451, 1))))
	if -1 < IG {
		goto k0
	}
	IH = *I(p.Add(a, v(u(n))+440))
	II = *I(p.Add(a, v(u(n))+448))
	Fn9018(m, IH, II&2147483647)
	a = m.M
k0:
	*I(p.Add(a, v(u(n))+224)) = 11011844
	rd = *I(p.Add(a, v(u(n))+228))
	if rd == 0 {
		goto k1
	}
	IJ = i(*B(p.Add(a, v(u(n))+232)))
	if IJ != 1 {
		goto k2
	}
	Fn9058(m, rd)
	a = m.M
k2:
	*I(p.Add(a, v(u(n))+228)) = 0
k1:
	*I(p.Add(a, v(u(n))+92)) = 10996780
	*I(p.Add(a, u(n))) = 10996760
	IK = i(*S(p.Add(a, v(u(n))+203)))
	if -1 < IK {
		goto k3
	}
	IL = *I(p.Add(a, v(u(n))+192))
	IM = *I(p.Add(a, v(u(n))+200))
	Fn9018(m, IL, IM&2147483647)
	a = m.M
k3:
	{
		m.ExcTag = u(IF)
		m.ExcVals[0] = v(OD)
		m.ExcPending = 1
	}
	goto a
k4:
	rc = 433701
	goto j6
cv:
	rb = eE + 4
	if rb != 0 {
		j0 = q9 + j0
		eE = rb
		goto j5
	}
	goto k4
cF:
	Jm = i(m.ExcTag)
	OL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Jn = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 2123, 1))))
	if -1 < Jn {
		goto k5
	}
	Jo = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 4)))
	Jp = *I(p.Add(a, v(u(c))+2120))
	Fn9018(m, Jo, Jp&2147483647)
	a = m.M
k5:
	{
		m.ExcTag = u(Jm)
		m.ExcVals[0] = v(OL)
		m.ExcPending = 1
	}
	goto a
l:
	Ji = Fn9550(m, C)
	a = m.M
	Jj = *I(p.Add(a, u(do)))
	Jk = *I(p.Add(a, base.MemoryEA(m, v(u(Jj)), 12, 4)))
	m.T0[Jk].(func(*base.Module, i, i, i, i, i))(m, do, c+1072, 439859, 519066, 3134)
	a = m.M
	Jl = m.ExcPending
	if Jl != 0 {
		goto cF
	}
	goto kz
kL:
	eG = Jd
	goto kM
kN:
	rj = Je
	goto kO
kQ:
	rl = Jf
	goto kR
kS:
	rm = Jg
	goto kT
kV:
	kb = ro - rp
	goto cG
k6:
	rv = 433701
	goto kF
cE:
	ru = eH + 4
	if ru != 0 {
		kd = rs + kd
		eH = ru
		goto kE
	}
	goto k6
cD:
	kh = 0
	if (bS+-3)&-5 != 17 {
		cs = kh
		goto av
	}
	JF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS+i(k[17]))), 0, 1))))
	if JF != 112 {
		cs = kh
		goto av
	}
	JG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS+i(k[18]))), 0, 1))))
	if JG != 108 {
		cs = kh
		goto av
	}
	JH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS+i(k[19]))), 0, 1))))
	if JH == 95 {
		goto k7
	}
	rz = 0
k8:
	cs = rz
av:
	if cs == 0 {
		goto cH
	}
	JI = *I(p.Add(a, u(bh)))
	ki = 0
	kj = Fn64572(m, JI, 512, ki, ki)
	a = m.M
	if kj == ki {
		goto cH
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(kj)), 0, 4))) = cs
	JJ = Fn9478(m, cs)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(kj)), 4, 4))) = JJ
cH:
	JK = *I(p.Add(a, u(bh)))
	kk = 0
	rA = Fn64572(m, JK, 128, kk, kk)
	a = m.M
	if rA == kk {
		goto k9
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(rA)), 0, 8))) = 5651
k9:
	eI = 31
la:
	rB = i(*B(p.Add(a, base.MemoryEA(m, v(u(eI+i(k[19]))), 0, 1))))
	if rB == 47 {
		goto cI
	}
	if rB == 92 {
		goto cI
	}
	kl = -1
	rC = eI + kl
	if rC != kl {
		eI = rC
		goto la
	}
	km = kl
lb:
	JL = *I(p.Add(a, u(bh)))
	kn = 0
	ko = Fn64572(m, JL, 64, kn, kn)
	a = m.M
	if ko == kn {
		goto lc
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ko)), 4, 4))) = 30 - km
	*I(p.Add(a, u(ko))) = km + 519067
lc:
	JM = *I(p.Add(a, u(bh)))
	kp = 0
	kq = Fn64572(m, JM, 256, kp, kp)
	a = m.M
	if kq == kp {
		goto ld
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(kq)), 4, 4))) = 15
	*I(p.Add(a, u(kq))) = 255229
ld:
	JN = Fn9627(m, bh, 10569, 0)
	a = m.M
	JO = m.ExcPending
	if JO != 0 {
		goto le
	}
	goto jn
k7:
	rz = 305676
	goto k8
le:
	JP = i(m.ExcTag)
	OM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	JQ = Fn9629(m, bh)
	a = m.M
	JR = m.ExcPending
	if JR != 0 {
		goto a
	}
	{
		m.ExcTag = u(JP)
		m.ExcVals[0] = v(OM)
		m.ExcPending = 1
	}
	goto a
cI:
	km = eI
	goto lb
kw:
	rI = *I(p.Add(a, k[42]))
	J3 = *I(p.Add(a, base.MemoryEA(m, v(u(rI)), 4, 4)))
	if J3 == 14814388 {
		goto cJ
	}
	J4 = *I(p.Add(a, v(u(c))+1068))
	J5 = *I(p.Add(a, v(u(c))+2096))
	J6 = *I(p.Add(a, v(u(c))+972))
	J7 = Fn45153(m, rI, J4, d, J5, J6, 0)
	a = m.M
	J8 = m.ExcPending
	if J8 != 0 {
		goto a
	}
	if J7 == 0 {
		goto cJ
	}
	J9 = *I(p.Add(a, v(u(c))+1068))
	Ka = *I(p.Add(a, base.MemoryEA(m, v(u(J9)), 1756, 4)))
	Kb = *I(p.Add(a, base.MemoryEA(m, v(u(Ka)), 52, 4)))
	ku = 13117
	kv = 0
	eK = -40
lf:
	rJ = *I(p.Add(a, base.MemoryEA(m, v(u(eK+i(k[3]))), 0, 4)))
	kw = *I(p.Add(a, base.MemoryEA(m, v(u(eK+i(k[4]))), 0, 4)))
	if ku < kw {
		goto cK
	}
	if rJ+kw <= ku {
		goto cK
	}
	Kc = *I(p.Add(a, base.MemoryEA(m, v(u(Kb)), 4, 4)))
	rK = 2
	Kd = *I(p.Add(a, base.MemoryEA(m, v(u(Kc+(ku-kw)<<(uint(rK)%32)+kv<<(uint(rK)%32))), 0, 4)))
	rM = Kd
lg:
	Ke = *I(p.Add(a, u(d)))
	Kf = *I(p.Add(a, base.MemoryEA(m, v(u(Ke)), 0, 4)))
	*I(p.Add(a, v(u(c))+336)) = 316177
	m.T0[Kf].(func(*base.Module, i, i, i, i, i))(m, d, 1, 13117, rM, c+336)
	a = m.M
	Kg = m.ExcPending
	if Kg != 0 {
		goto a
	}
	W = aX
	goto c
lh:
	rH = 433701
	goto ky
cC:
	rG = eJ + 4
	if rG != 0 {
		ks = rE + ks
		eJ = rG
		goto kx
	}
	goto lh
cJ:
	rN = *I(p.Add(a, v(u(c))+1068))
	if rD == 2 {
		goto jo
	}
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(rN)), 12, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 4)))
	if eM == 0 {
		goto cL
	}
	rO = eM + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(eL)), 4, 4))) = rO
	rP = *I(p.Add(a, base.MemoryEA(m, v(u(eM)), 0, 4)))
	rQ = 0
	*I(p.Add(a, u(eM))) = rQ
	Kh = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(eL)), 24, 4))) = Kh - rO
	if rP == rQ {
		goto cL
	}
	kx = rP
li:
	rR = *I(p.Add(a, base.MemoryEA(m, v(u(kx)), 0, 4)))
	Fn9058(m, kx)
	a = m.M
	if rR != 0 {
		kx = rR
		goto li
	}
cL:
	goto b5
lj:
	rM = 433701
	goto lg
cK:
	rL = eK + 4
	if rL != 0 {
		kv = rJ + kv
		eK = rL
		goto lf
	}
	goto lj
lk:
	rV = 433701
	goto jq
ck:
	rU = eN + 4
	if rU != 0 {
		kz = rS + kz
		eN = rU
		goto jp
	}
	goto lk
ll:
	r0 = 433701
	goto jh
cj:
	rZ = eO + 4
	if rZ != 0 {
		kC = rX + kC
		eO = rZ
		goto jg
	}
	goto ll
eM:
	K4 = *I(p.Add(a, u(d)))
	K5 = *I(p.Add(a, base.MemoryEA(m, v(u(K4)), 0, 4)))
	*I(p.Add(a, v(u(c))+80)) = D
	m.T0[K5].(func(*base.Module, i, i, i, i, i))(m, d, 2, ct, 189939, c+80)
	a = m.M
	K6 = m.ExcPending
	if K6 != 0 {
		goto a
	}
	dq = bT
	goto T
z:
	dp = 0
	goto y
eL:
	r1 = ct + -2002
	if 11 < u(r1) {
		goto z
	}
	if i(1)<<(uint(r1)%32)&2067 != 0 {
		dp = eP
		goto y
	}
	goto z
c4:
	r7 = 2097
	goto c5
aD:
	ss = 1
	kY = s
	goto dj
lm:
	sq = 0
	*I(p.Add(a, v(u(l))+v(k[31]))) = sq
	sr = sq
	goto di
aA:
	Mv = i(m.ExcTag)
	OQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Mw = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2123, 1))))
	if -1 < Mw {
		goto ln
	}
	Mx = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 0, 4)))
	My = *I(p.Add(a, v(u(e))+2120))
	Fn9018(m, Mx, My&2147483647)
	a = m.M
ln:
	{
		m.ExcTag = u(Mv)
		m.ExcVals[0] = v(OQ)
		m.ExcPending = 1
	}
	goto a
h:
	Mr = i(m.ExcTag)
	OP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Ms = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 987, 1))))
	if -1 < Ms {
		goto lo
	}
	Mt = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 0, 4)))
	Mu = *I(p.Add(a, v(u(e))+984))
	Fn9018(m, Mt, Mu&2147483647)
	a = m.M
lo:
	{
		m.ExcTag = u(Mr)
		m.ExcVals[0] = v(OP)
		m.ExcPending = 1
	}
	goto aA
aB:
	sa = r9
	goto c8
c7:
	r9 = 10
	goto aB
db:
	sd = sc
	goto dc
dd:
	kK = sc
	goto de
dh:
	bi = Fn9626(m, e+1072)
	a = m.M
	LQ = m.ExcPending
	if LQ != 0 {
		goto h
	}
	LR = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	kL = 0
	se = Fn64572(m, LR, 65536, kL, kL)
	a = m.M
	if se == kL {
		goto lp
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(se)), 0, 8))) = 0
lp:
	LS = *I(p.Add(a, u(bi)))
	kM = 0
	sf = Fn64572(m, LS, 2, kM, kM)
	a = m.M
	if sf == kM {
		goto lq
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(sf)), 0, 8))) = 13997
lq:
	bU = 35
lr:
	sg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU+i(k[7]))), 0, 1))))
	if sg == 47 {
		goto ls
	}
	if sg != 92 {
		bU = bU + -1
		goto lr
	}
ls:
	kN = 0
	if (bU+-3)&-5 != 17 {
		cv = kN
		goto aw
	}
	LT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU+i(k[17]))), 0, 1))))
	if LT != 112 {
		cv = kN
		goto aw
	}
	LU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU+i(k[18]))), 0, 1))))
	if LU != 108 {
		cv = kN
		goto aw
	}
	LV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU+i(k[19]))), 0, 1))))
	if LV == 95 {
		goto lt
	}
	sh = 0
lu:
	cv = sh
aw:
	if cv == 0 {
		goto cM
	}
	LW = *I(p.Add(a, u(bi)))
	kO = 0
	kP = Fn64572(m, LW, 512, kO, kO)
	a = m.M
	if kP == kO {
		goto cM
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(kP)), 0, 4))) = cv
	LX = Fn9478(m, cv)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(kP)), 4, 4))) = LX
cM:
	LY = *I(p.Add(a, u(bi)))
	kQ = 0
	si = Fn64572(m, LY, 128, kQ, kQ)
	a = m.M
	if si == kQ {
		goto lv
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(si)), 0, 8))) = 5824
lv:
	eU = 31
lw:
	sj = i(*B(p.Add(a, base.MemoryEA(m, v(u(eU+i(k[19]))), 0, 1))))
	if sj == 47 {
		goto cN
	}
	if sj == 92 {
		goto cN
	}
	kR = -1
	sk = eU + kR
	if sk != kR {
		eU = sk
		goto lw
	}
	kS = kR
lx:
	LZ = *I(p.Add(a, u(bi)))
	kT = 0
	kU = Fn64572(m, LZ, 64, kT, kT)
	a = m.M
	if kU == kT {
		goto ly
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(kU)), 4, 4))) = 30 - kS
	*I(p.Add(a, u(kU))) = kS + 519067
ly:
	L0 = *I(p.Add(a, u(bi)))
	kV = 0
	kW = Fn64572(m, L0, 256, kV, kV)
	a = m.M
	if kW == kV {
		goto lz
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(kW)), 4, 4))) = 15
	*I(p.Add(a, u(kW))) = 255229
lz:
	L1 = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 0, 4)))
	L4 = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 0, 4)))
	L5 = *I(p.Add(a, v(u(l))+v(k[53])))
	L6 = i(*S(p.Add(a, v(u(e))+987)))
	L7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2123, 1))))
	L9 = *I(p.Add(a, u(l)))
	Ma = *I(p.Add(a, base.MemoryEA(m, v(u(L9)), 8, 4)))
	Mb = m.T0[Ma].(func(*base.Module, i, i) i)(m, l, 0)
	a = m.M
	Mc = m.ExcPending
	if Mc != 0 {
		goto cO
	}
	Md = i(*B(p.Add(a, v(u(l))+1966)))
	Me = *I(p.Add(a, v(u(l))+v(k[5])))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4))) = Me
	*I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4))) = Mb
	if Md != 0 {
		goto lA
	}
	sl = 1967
lB:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4))) = l + sl
	*I(p.Add(a, v(u(e))+28)) = LA
	if L6 < 0 {
		goto lC
	}
	sm = eR
lD:
	*I(p.Add(a, v(u(e))+24)) = sm
	if L7 < 0 {
		goto lE
	}
	sn = eQ
lF:
	*I(p.Add(a, v(u(e))+20)) = sn
	*I(p.Add(a, v(u(e))+16)) = L5
	Mf = Fn9627(m, bi, 13997, e+16)
	a = m.M
	Mg = m.ExcPending
	if Mg != 0 {
		goto cO
	}
	Mk = Fn9629(m, bi)
	a = m.M
	Ml = m.ExcPending
	if Ml != 0 {
		goto h
	}
	kX = *I(p.Add(a, v(u(e))+1068))
	eV = kX + 3128
	Mm = i(*B(p.Add(a, base.MemoryEA(m, v(u(eV)), 0, 1))))
	if Mm&15 != 0 {
		goto lG
	}
	so = 0
	Mn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, eV, i(4), 4))), base.Ui32(so), base.Ui32(i(10))))
	if Mn == so {
		goto lH
	}
lG:
	Mo = Fn9547(m, eV, 0)
	a = m.M
lH:
	sp = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(kX)), 4292, 4))) = sp
	*I(p.Add(a, base.MemoryEA(m, v(u(kX)), 5864, 4))) = sp
	Mp = Fn9550(m, eV)
	a = m.M
	Fn28622(m, s)
	a = m.M
	Mq = m.ExcPending
	if Mq != 0 {
		goto h
	}
	goto lm
lt:
	sh = 305676
	goto lu
cO:
	Mh = i(m.ExcTag)
	OO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Mi = Fn9629(m, bi)
	a = m.M
	Mj = m.ExcPending
	if Mj != 0 {
		goto h
	}
	{
		m.ExcTag = u(Mh)
		m.ExcVals[0] = v(OO)
		m.ExcPending = 1
	}
	goto h
cN:
	kS = eU
	goto lx
lA:
	sl = 2097
	goto lB
lC:
	sm = L1
	goto lD
lE:
	sn = L4
	goto lF
aF:
	k1 = 0
	if (bV+-3)&-5 != 17 {
		cw = k1
		goto ax
	}
	MI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV+i(k[17]))), 0, 1))))
	if MI != 112 {
		cw = k1
		goto ax
	}
	MJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV+i(k[18]))), 0, 1))))
	if MJ != 108 {
		cw = k1
		goto ax
	}
	MK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV+i(k[19]))), 0, 1))))
	if MK == 95 {
		goto lI
	}
	sw = 0
lJ:
	cw = sw
ax:
	if cw == 0 {
		goto cP
	}
	ML = *I(p.Add(a, u(bj)))
	k2 = 0
	k3 = Fn64572(m, ML, 512, k2, k2)
	a = m.M
	if k3 == k2 {
		goto cP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k3)), 0, 4))) = cw
	MM = Fn9478(m, cw)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k3)), 4, 4))) = MM
cP:
	MN = *I(p.Add(a, u(bj)))
	k4 = 0
	sx = Fn64572(m, MN, 128, k4, k4)
	a = m.M
	if sx == k4 {
		goto lK
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(sx)), 0, 8))) = 5838
lK:
	eW = 31
lL:
	sy = i(*B(p.Add(a, base.MemoryEA(m, v(u(eW+i(k[19]))), 0, 1))))
	if sy == 47 {
		goto cQ
	}
	if sy == 92 {
		goto cQ
	}
	k5 = -1
	sz = eW + k5
	if sz != k5 {
		eW = sz
		goto lL
	}
	sA = k5
lM:
	sB = sA + 519067
	k6 = 0
	MO = *I(p.Add(a, u(bj)))
	k7 = Fn64572(m, MO, 64, k6, k6)
	a = m.M
	if k7 == k6 {
		goto lN
	}
	if sB != 0 {
		goto lO
	}
	k8 = 9359917
lP:
	*I(p.Add(a, base.MemoryEA(m, v(u(k7)), 0, 4))) = k8
	MP = Fn9478(m, k8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k7)), 4, 4))) = MP
lN:
	sC = 255229
	k9 = 0
	MQ = *I(p.Add(a, u(bj)))
	la = Fn64572(m, MQ, 256, k9, k9)
	a = m.M
	if la == k9 {
		goto lQ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(la)), 0, 4))) = sC
	MR = Fn9478(m, sC)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(la)), 4, 4))) = MR
lQ:
	MS = *I(p.Add(a, u(l)))
	MT = *I(p.Add(a, base.MemoryEA(m, v(u(MS)), 8, 4)))
	MU = m.T0[MT].(func(*base.Module, i, i) i)(m, l, 0)
	a = m.M
	MV = m.ExcPending
	if MV != 0 {
		goto cR
	}
	MW = i(*B(p.Add(a, v(u(l))+v(k[39]))))
	ls = *J(p.Add(a, v(u(l))+v(k[40])))
	sD = e + 1040
	MX = m.G0
	lb = MX - 16
	m.G0 = lb
	if -1 < ls {
		dw = ls
		eX = sD
		goto lR
	}
	MY = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(sD)), 0, 1))) = b(MY)
	dw = 0 - ls
	eX = e + 1041
lR:
	sE = Fn65655(m, lb+15, dw)
	a = m.M
	lc = eX + sE
	if sE&1 != 0 {
		goto lS
	}
	ld = lc
	tb = dw
lT:
	if u(ld) <= u(eX) {
		goto lU
	}
	sG = ld
	lt = tb
lV:
	le = sG + -2
	tc = 100
	td = base.I64_div_u_s(lt, tc)
	M0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(lt-td*tc)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(le)), 0, 2))) = h(M0)
	if u(eX) < u(le) {
		sG = le
		lt = td
		goto lV
	}
lU:
	M1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(lc)), 0, 1))) = b(M1)
	m.G0 = lb + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = MU
	if MW&255 != 0 {
		goto lW
	}
	sH = 768086
lX:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = sH
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = e + 1040
	M2 = Fn9627(m, bj, 10570, e)
	a = m.M
	M3 = m.ExcPending
	if M3 != 0 {
		goto cR
	}
	M7 = Fn9629(m, bj)
	a = m.M
	M8 = m.ExcPending
	if M8 != 0 {
		goto a
	}
	M9 = 1
	base.AtomicStore32_8(m, l, i(1709), M9)
	sI = *I(p.Add(a, k[42]))
	Na = *I(p.Add(a, base.MemoryEA(m, v(u(sI)), 4, 4)))
	if Na == 14814388 {
		goto lY
	}
	Nb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1068, 4)))
	Nc = Fn45148(m, sI, Nb, l)
	a = m.M
	Nd = m.ExcPending
	if Nd != 0 {
		goto a
	}
lY:
	sJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1068, 4)))
	eY = sJ + 3156
	Ne = i(*B(p.Add(a, base.MemoryEA(m, v(u(eY)), 0, 1))))
	if Ne&15 != 0 {
		goto lZ
	}
	sK = 0
	Nf = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, eY, i(4), 4))), base.Ui32(sK), base.Ui32(i(10))))
	if Nf == sK {
		goto l0
	}
lZ:
	Ng = Fn9547(m, eY, 0)
	a = m.M
l0:
	te = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(sJ)), 1032, 8))) = te
	Nh = Fn9550(m, eY)
	a = m.M
	Ni = *I(p.Add(a, v(u(e))+1068))
	*J(p.Add(a, base.MemoryEA(m, v(u(Ni)), 1072, 8))) = te
	sL = 0
	Fn61439(m, sL, sL)
	a = m.M
	Nj = m.ExcPending
	if Nj != 0 {
		goto a
	}
	if br == 0 {
		goto l1
	}
	lf = *I(p.Add(a, v(u(e))+1068))
	sM = 0
	sN = lf + 3128
	Nk = Fn9546(m, sN)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(lf)), 4292, 4))) = sM
	*I(p.Add(a, base.MemoryEA(m, v(u(lf)), 5864, 4))) = sM
	Nl = Fn9550(m, sN)
	a = m.M
	Fn28622(m, br)
	a = m.M
	Nm = m.ExcPending
	if Nm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l))+v(k[31]))) = 0
l1:
	Nn = *I(p.Add(a, v(u(e))+1068))
	Fn45823(m, Nn, l)
	a = m.M
	No = m.ExcPending
	if No != 0 {
		goto a
	}
	eZ = *I(p.Add(a, v(u(e))+1068))
	Np = 0
	OS = *J(p.Add(a, k[54]))
	*J(p.Add(a, base.MemoryEA(m, v(u(eZ)), 4316, 8))) = OS
	lg = *I(p.Add(a, v(u(eZ))+v(k[9])))
	if lg == Np {
		goto l2
	}
	Nq = *I(p.Add(a, base.MemoryEA(m, v(u(lg)), 0, 4)))
	Nr = *I(p.Add(a, base.MemoryEA(m, v(u(Nq)), 108, 4)))
	Ns = m.T0[Nr].(func(*base.Module, i) i)(m, lg)
	a = m.M
	Nt = m.ExcPending
	if Nt != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, eZ, i(3300), 4))), u(Ns))
l2:
	*I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 6096, 4))) = 0
	Nu = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if Nu&15 != 0 {
		goto l3
	}
	sO = 0
	Nv = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(4), 4))), base.Ui32(sO), base.Ui32(i(10))))
	if Nv == sO {
		goto l4
	}
l3:
	Nw = Fn9547(m, z, 0)
	a = m.M
l4:
	dt = 0
	*B(p.Add(a, v(u(l))+2740)) = b(dt)
	*B(p.Add(a, v(u(l))+2227)) = b(dt)
	*B(p.Add(a, v(u(l))+2194)) = b(dt)
	*B(p.Add(a, v(u(l))+2097)) = b(dt)
	*B(p.Add(a, v(u(l))+1966)) = b(dt)
	Nx = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if Nx&15 != 0 {
		goto l5
	}
	sP = 0
	Ny = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(4), 4))), base.Ui32(sP), base.Ui32(i(10))))
	if Ny == sP {
		goto l6
	}
l5:
	Nz = Fn9547(m, A, 0)
	a = m.M
l6:
	lh = *I(p.Add(a, v(u(l))+v(k[14])))
	if lh == 0 {
		goto l7
	}
	NA = *I(p.Add(a, base.MemoryEA(m, v(u(lh)), 0, 4)))
	NB = *I(p.Add(a, base.MemoryEA(m, v(u(NA)), 4, 4)))
	m.T0[NB].(func(*base.Module, i))(m, lh)
	a = m.M
	NC = m.ExcPending
	if NC != 0 {
		goto a
	}
l7:
	*I(p.Add(a, v(u(l))+v(k[14]))) = 0
	ND = Fn9550(m, A)
	a = m.M
	NE = *I(p.Add(a, v(u(e))+1068))
	sQ = Fn24124(m, NE)
	a = m.M
	NF = m.ExcPending
	if NF != 0 {
		goto a
	}
	NG = *I(p.Add(a, base.MemoryEA(m, v(u(sQ)), 12, 4)))
	Fn28731(m, NG+5216)
	a = m.M
	NH = m.ExcPending
	if NH != 0 {
		goto a
	}
	NI = *I(p.Add(a, v(u(sQ))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(NI)), 5216, 4))) = 0
	NJ = *I(p.Add(a, v(u(e))+1068))
	Fn24123(m, NJ)
	a = m.M
	NK = m.ExcPending
	if NK != 0 {
		goto a
	}
	NL = *I(p.Add(a, v(u(e))+1068))
	Fn20548(m, O, NL)
	a = m.M
	NM = m.ExcPending
	if NM != 0 {
		goto a
	}
	li = 0
	base.AtomicStore32_8(m, l, i(1497), li)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(1500), 4))), u(li))
	base.AtomicStore32_8(m, l, i(1709), li)
	e0 = l + 1224
	NN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e0)), 0, 1))))
	if NN&15 != 0 {
		goto l8
	}
	sR = 0
	NO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e0, i(4), 4))), base.Ui32(sR), base.Ui32(i(10))))
	if NO == sR {
		goto l9
	}
l8:
	NP = Fn9547(m, e0, 0)
	a = m.M
l9:
	sS = 0
	*I(p.Add(a, v(u(l))+1492)) = sS
	NQ = Fn9550(m, e0)
	a = m.M
	sT = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if sT == sS {
		goto ma
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(sT)), 3752, 8))) = 0
ma:
	lj = *I(p.Add(a, v(u(e))+1068))
	if lj == 0 {
		goto mb
	}
	NR = *I(p.Add(a, base.MemoryEA(m, v(u(lj)), 0, 4)))
	NS = *I(p.Add(a, base.MemoryEA(m, v(u(NR)), 4, 4)))
	m.T0[NS].(func(*base.Module, i))(m, lj)
	a = m.M
	NT = m.ExcPending
	if NT != 0 {
		goto a
	}
mb:
	lk = l + 1356
	NU = *I(p.Add(a, base.MemoryEA(m, v(u(lk)), 0, 4)))
	if NU != 0 {
		goto mc
	}
	NV = Fn9521(m, lk, -1)
	a = m.M
md:
	NZ = Fn9550(m, z)
	a = m.M
	N0 = *I(p.Add(a, k[55]))
	N1 = *I(p.Add(a, base.MemoryEA(m, v(u(N0)), 92, 4)))
	m.T0[N1].(func(*base.Module))(m)
	a = m.M
	N2 = m.ExcPending
	if N2 != 0 {
		goto a
	}
	Fn52239(m, 0)
	a = m.M
	N3 = m.ExcPending
	if N3 != 0 {
		goto a
	}
	goto aG
lI:
	sw = 305676
	goto lJ
cR:
	M4 = i(m.ExcTag)
	OR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	M5 = Fn9629(m, bj)
	a = m.M
	M6 = m.ExcPending
	if M6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(M4)
		m.ExcVals[0] = v(OR)
		m.ExcPending = 1
	}
	goto a
cQ:
	sA = eW
	goto lM
lO:
	k8 = sB
	goto lP
lS:
	sF = lc + -1
	s9 = 10
	ta = base.I64_div_u_s(dw, s9)
	MZ = base.I32_wrap_i64(dw-ta*s9) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(sF)), 0, 1))) = b(MZ)
	ld = sF
	tb = ta
	goto lT
lW:
	sH = Q
	goto lX
mc:
	NW = *I(p.Add(a, base.MemoryEA(m, v(u(lk)), 12, 4)))
	if NW == 0 {
		goto me
	}
	ll = l + 1364
mf:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	lm = *I(p.Add(a, base.MemoryEA(m, v(u(ll)), 0, 4)))
	NX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ll, i(0), 4))), base.Ui32(lm), base.Ui32(lm+1)))
	if lm != NX {
		goto mf
	}
	NY = Fn9368(m, ll, 2147483647)
	a = m.M
me:
	goto md
}
func Fn52186(m *base.Module, l0 int32) {
	a := m.M
	var f, g, n, h, o, q, r, c, s, d, t, j, l, w, e, x i
	var y i
	_, _ = q, y
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18399588, 4)))
	g = 18400816
	n = i(*B(p.Add(a, base.MemoryEA(m, 18400816, 0, 1))))
	if n&15 != 0 {
		goto b
	}
	h = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if o == h {
		goto c
	}
b:
	q = Fn9547(m, g, 0)
	a = m.M
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = *I(p.Add(a, u(f)))
	if u((r-c)>>3) <= u(l0) {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+l0<<3)), 4, 1))))
	switch s {
	case 0:
		goto a
	default:
	case 3, 4:
		d = 18400676
		goto d
	}
	d = 18400680
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = -1
	*I(p.Add(a, u(d))) = t + j
	l = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18400684, 4)))
	*I(p.Add(a, k[56])) = w + j
	e = c + l0<<3
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(l)
	x = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = l
	Fn9058(m, x)
	a = m.M
a:
	y = Fn9550(m, 18400816)
	a = m.M
	return
}
