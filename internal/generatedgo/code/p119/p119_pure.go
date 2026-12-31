package p119

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p118"
	"sync/atomic"
	p "unsafe"
)

func Fn1451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b2, l, ac, b3, b4, b5, a3, b6, a4, b7, b8, b9, G, ca, r, cb i
	var a5, cc, a6, cd, ce, cf, ad, cg, ch, ci, a7, cj, H, ck, cl, a8 i
	var cm, cn, co, cp, cq, cr, S, cs, ct, cu, cv, ae, af, n, ag, T i
	var ah, ai, aj, ak, al, q, am, cw, U, cx, cy, cz, cA, cB, cC, cD i
	var cE, cF, cG, a9, cH, cI, cJ, cK, an, cL, cM, cN, cO, cP, cQ, cR i
	var h, cS, g, cT, o, cU, f, cV, cW, cX, k, cY, K, cZ, ba, c0 i
	var b, c1, c2, bb, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, bc i
	var ao, L, de, bd, be, bf, V, y, ap, aq, bg, df, ar, dg, dh, di i
	var bh, bi, dj, dk, dl, as, dm, t, at, dn, bj, do, dp, au, dq, dr i
	var ds, bk, dt, du, dv, dw, dx, dy, w, av, dz, bl, dA, dB, aw, dC i
	var dD, dE, bm, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR i
	var dS, dT, d, ax, x, ay, e, az, s, aA, z, aB, aC, aD, dU, aE i
	var N, dV, bn, bo, bp, W, A, aF, aG, bq, dW, aH, dX, dY, dZ, br i
	var bs, d0, d1, d2, aI, aJ, O, d3, bt, bu, bv, X, C, aK, aL, bw i
	var d4, aM, d5, d6, d7, bx, by, d8, d9, ea, aN, eb, ec, ed, ee, aO i
	var P, ef, bz, bA, bB, Y, D, aP, aQ, bC, eg, aR, eh, ei, ej, bD i
	var bE, ek, el, em, aS, aT, Q, en, bF, bG, bH, Z, E, aU, aV, bI i
	var eo, aW, ep, eq, er, bJ, bK, es, et, eu, aX, ev, ew, ex, ey, ez i
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, bL i
	var eP, eQ, eR, eS, aY, eT, eU, eV, eW, bM, eX, eY, eZ, e0, bN, e1 i
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, bO, aa, fe, ff i
	var ab, R, bP, fg, fh, fi, fj, aZ, fk, fl, fm, fn, fo, fp, c, bQ i
	var fq, bR, bS, fr, F, bT, fs, bU, ft, a0, bV, bW, bX, a1, a2, fu i
	var fv, bY, bZ i
	var b0, fw, fx, b1, fy, fz j
	_, _, _, _, _ = df, dW, d4, eg, eo
	b2 = m.G0
	l = b2 - 32
	m.G0 = l
	ac = 1
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b3 != ac {
		goto C
	}
	b4 = *I(p.Add(a, u(l2)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	if b5 == ac {
		a3 = ac
		goto D
	}
C:
	a3 = 0
D:
	if a3 != 0 {
		goto E
	}
	b6 = *I(p.Add(a, v(u(l2))+4))
	if base.B2i32(b6 == 0) == 0 {
		goto F
	}
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
	bZ = 0
G:
	m.G0 = l + 32
	return bZ
F:
	a4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = a4
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if b7&4 != 0 {
		goto H
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if b8&4 == 0 {
		goto I
	}
H:
	Fn1421(m, l3)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	G = Fn1423(m, l3)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	r = Fn1423(m, l3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	a5 = Fn1423(m, l3)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	a6 = Fn1423(m, l3)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn1423(m, l3)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ad = Fn1423(m, l3)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn1423(m, l3)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		bR = a4
		goto l
	}
	if l0 != 0 {
		H = l0
		goto m
	}
	a7 = Fn1365(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if a7 != 0 {
		H = a7
		goto m
	}
	bS = 0
J:
	Fn1363(m, bS)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
K:
	F = 0
d:
	if l3 == 0 {
		goto n
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if bT == 0 {
		goto L
	}
	*I(p.Add(a, v(u(l3))+36)) = bT + -1
M:
	bZ = F
	goto G
l:
	if l0 != 0 {
		F = 0
		goto d
	}
	bS = bR
	goto J
c:
	bR = H
	goto l
N:
	*I(p.Add(a, u(l4))) = 1
	goto c
I:
	Fn1421(m, l3)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	h = Fn1423(m, l3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	g = Fn1423(m, l3)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	o = Fn1423(m, l3)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	f = Fn1423(m, l3)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = Fn1423(m, l3)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	k = Fn1423(m, l3)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	K = Fn1423(m, l3)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if K == 0 {
		c = 0
		goto b
	}
	if l0 != 0 {
		b = l0
		goto o
	}
	ba = Fn1365(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if ba != 0 {
		b = ba
		goto o
	}
	bQ = 0
O:
	Fn1363(m, bQ)
	a = m.M
	fq = m.ExcPending
	if fq == 0 {
		goto K
	}
a:
	return 0
m:
	ck = Fn1373(m, a5, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto c
	}
	a8 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = a8
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4))) = a8
	cm = Fn1369(m, r, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto c
	}
	co = Fn1369(m, G, l2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4))) = 0
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if cq != 0 {
		goto P
	}
	cr = Fn1388(m, r, G)
	a = m.M
	if cr < 0 {
		goto Q
	}
P:
	b0 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 8))) = b0
	*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l+20)), 0, 8))) = b0
	S = l + 12
	fw = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = fw
	fx = *J(p.Add(a, v(u(r))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8))) = fx
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	*I(p.Add(a, v(u(S))+16)) = 4 | cs&1 | ct&-4 | 2
	cu = Fn1440(m, r, l+12, G, l3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto c
	}
Q:
	af = -1
	ag = G
	ah = r
	aj = a5
	al = ce
	am = ad
	ae = af
	n = ag
	T = ah
	ai = aj
	ak = al
	q = am
R:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if cw == 0 {
		goto S
	}
	b1 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 8))) = b1
	*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l+20)), 0, 8))) = b1
	U = l + 12
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = fy
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8))) = fz
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(U))+16)) = 4 | cx&1 | cy&-4 | 2
	cz = Fn1434(m, a6, ak, l+12, T, l3)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto c
	}
	cB = Fn1471(m, n, a6, ai, l3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto c
	}
	cD = Fn1436(m, n, n, q)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		goto c
	}
	af = 0 - ae
	ag = T
	ah = ak
	aj = n
	al = q
	am = ai
	ae = af
	n = ag
	T = ah
	ai = aj
	ak = al
	q = am
	goto R
S:
	if -1 < ae {
		goto T
	}
	cF = Fn1439(m, q, l2, q)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto c
	}
T:
	a9 = 0
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if cH != 1 {
		an = a9
		goto p
	}
	cI = *I(p.Add(a, u(n)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4)))
	if cJ != 1 {
		an = a9
		goto p
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	an = base.B2i32(cK == 0)
p:
	if an == 0 {
		goto N
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if cL != 0 {
		goto q
	}
	cM = Fn1388(m, q, l2)
	a = m.M
	if -1 < cM {
		goto q
	}
	cN = Fn1369(m, H, q)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto c
	}
U:
	*I(p.Add(a, u(l4))) = 0
	F = H
	goto d
q:
	cP = Fn1440(m, H, q, l2, l3)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto c
	}
	goto U
b:
	if l0 != 0 {
		F = 0
		goto d
	}
	bQ = c
	goto O
o:
	c1 = Fn1373(m, o, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		c = b
		goto b
	}
	bb = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = bb
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = bb
	c3 = Fn1369(m, g, l1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		c = b
		goto b
	}
	c5 = Fn1369(m, h, l2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 0 {
		c = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = 0
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if c7 != 0 {
		goto V
	}
	c8 = Fn1388(m, g, h)
	a = m.M
	if c8 < 0 {
		goto W
	}
V:
	c9 = Fn1440(m, g, g, h, l3)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		c = b
		goto b
	}
W:
	db = *I(p.Add(a, v(u(l2))+4))
	if 1 <= db {
		goto X
	}
	bc = 0
Y:
	if bc == 0 {
		goto r
	}
	ao = *I(p.Add(a, v(u(l2))+4))
	L = ao + -1
	de = i(*B(p.Add(a, v(u(l2))+16)))
	if de&4 == 0 {
		goto Z
	}
	bd = *I(p.Add(a, v(u(l2))+8))
	be = 0
	if be < bd {
		goto aa
	}
	bf = be
ab:
	V = 0
	y = V
	ap = V
	aq = V
	bg = V
ac:
	if bf == y {
		goto ad
	}
	df = base.B2i32(L == y)
	if L == y {
		goto ae
	}
	ar = bg
af:
	dg = *I(p.Add(a, u(l2)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg+ap)), 0, 4)))
	di = Fn1357(m, dh)
	a = m.M
	if L == y {
		goto ag
	}
	bh = 0
ah:
	y = y + 1
	ap = ap + 4
	aq = (ar^-1)&32 + aq + bh
	bg = ar
	goto ac
s:
	bP = 0
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if fg != 1 {
		aZ = bP
		goto t
	}
	fh = *I(p.Add(a, u(ab)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(fh)), 0, 4)))
	if fi != 1 {
		aZ = bP
		goto t
	}
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	aZ = base.B2i32(fj == 0)
t:
	if aZ == 0 {
		goto ai
	}
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	if fk != 0 {
		goto u
	}
	fl = Fn1388(m, R, l2)
	a = m.M
	if -1 < fl {
		goto u
	}
	fm = Fn1369(m, b, R)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm == 0 {
		c = b
		goto b
	}
	F = b
	goto d
v:
	fe = Fn1439(m, aa, l2, aa)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		c = b
		goto b
	}
	ab = bO
	R = aa
	goto s
r:
	ax = h
	ay = o
	az = g
	aA = cW
	aB = k
	aD = -1
	d = ax
	x = ay
	e = az
	s = aA
	z = aB
	aC = aD
aj:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if dU == 0 {
		goto ak
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	N = aE + -1
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if dV&4 == 0 {
		goto al
	}
	bn = *I(p.Add(a, v(u(d))+8))
	bo = 0
	if bo < bn {
		goto am
	}
	bp = bo
an:
	W = 0
	A = W
	aF = W
	aG = W
	bq = W
ao:
	if bp == A {
		goto ap
	}
	dW = base.B2i32(N == A)
	if N == A {
		goto aq
	}
	aH = bq
ar:
	dX = *I(p.Add(a, u(d)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX+aF)), 0, 4)))
	dZ = Fn1357(m, dY)
	a = m.M
	if N == A {
		goto as
	}
	br = 0
at:
	A = A + 1
	aF = aF + 4
	aG = (aH^-1)&32 + aG + br
	bq = aH
	goto ao
X:
	dc = *I(p.Add(a, u(l2)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	bc = dd & 1
	goto Y
f:
	if 2048 < as {
		goto r
	}
w:
	dm = *I(p.Add(a, v(u(g))+4))
	if base.B2i32(dm == 0) == 0 {
		goto au
	}
	bO = h
	aa = k
	goto v
Z:
	if ao != 0 {
		goto av
	}
	as = 0
	goto f
aa:
	bf = bd
	goto ab
ad:
	if ao != 0 {
		goto aw
	}
	bi = 0
ax:
	as = bi
	goto f
ae:
	ar = -1
	goto af
ag:
	bh = di
	goto ah
aw:
	bi = aq
	goto ax
av:
	dj = *I(p.Add(a, u(l2)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj+L<<2)), 0, 4)))
	dl = Fn1357(m, dk)
	a = m.M
	as = dl + L<<5
	goto f
au:
	t = 0
ay:
	at = 0
	if t < at {
		au = at
		goto x
	}
	dn = *I(p.Add(a, v(u(g))+4))
	bj = i(u(t) >> 5)
	if dn <= bj {
		au = at
		goto x
	}
	do = *I(p.Add(a, u(g)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do+bj<<2)), 0, 4)))
	au = i(u(dp)>>(uint(t)%32)) & 1
x:
	if au != 0 {
		goto az
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if 1 <= dq {
		goto aA
	}
	bk = 0
aB:
	if bk == 0 {
		goto aC
	}
	dt = Fn1437(m, o, o, l2)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		c = b
		goto b
	}
aC:
	dv = Fn1474(m, o, o)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		t = t + 1
		goto ay
	}
	c = b
	goto b
az:
	if t == 0 {
		goto aD
	}
	dx = Fn1477(m, g, g, t)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		c = b
		goto b
	}
aD:
	w = 0
aE:
	av = 0
	if w < av {
		aw = av
		goto y
	}
	dz = *I(p.Add(a, v(u(h))+4))
	bl = i(u(w) >> 5)
	if dz <= bl {
		aw = av
		goto y
	}
	dA = *I(p.Add(a, u(h)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA+bl<<2)), 0, 4)))
	aw = i(u(dB)>>(uint(w)%32)) & 1
y:
	if aw != 0 {
		goto aF
	}
	dC = *I(p.Add(a, v(u(k))+4))
	if 1 <= dC {
		goto aG
	}
	bm = 0
aH:
	if bm == 0 {
		goto aI
	}
	dF = Fn1437(m, k, k, l2)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		c = b
		goto b
	}
aI:
	dH = Fn1474(m, k, k)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH != 0 {
		w = w + 1
		goto aE
	}
	c = b
	goto b
aA:
	dr = *I(p.Add(a, u(o)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 4)))
	bk = ds & 1
	goto aB
aF:
	if w == 0 {
		goto aJ
	}
	dJ = Fn1477(m, h, h, w)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 0 {
		c = b
		goto b
	}
aJ:
	dL = Fn1388(m, g, h)
	a = m.M
	if dL < 0 {
		goto aK
	}
	dM = Fn1437(m, o, o, k)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		c = b
		goto b
	}
	dO = Fn1438(m, g, g, h)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO != 0 {
		goto w
	}
	c = b
	goto b
aG:
	dD = *I(p.Add(a, u(k)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 4)))
	bm = dE & 1
	goto aH
aK:
	dQ = Fn1437(m, k, k, o)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		c = b
		goto b
	}
	dS = Fn1438(m, h, h, g)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		goto w
	}
	c = b
	goto b
ak:
	if -1 < aC {
		ab = d
		R = z
		goto s
	}
	bO = d
	aa = z
	goto v
e:
	bL = 0
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if eP != 1 {
		aY = bL
		goto z
	}
	eQ = *I(p.Add(a, u(f)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 0, 4)))
	if eR != 1 {
		aY = bL
		goto z
	}
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aY = base.B2i32(eS == 0)
z:
	if aY == 0 {
		goto aL
	}
	eT = Fn1436(m, d, x, z)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto A
	}
	c = b
	goto b
aM:
	aO = *I(p.Add(a, v(u(d))+4))
	P = aO + -1
	ef = i(*B(p.Add(a, v(u(d))+16)))
	if ef&4 == 0 {
		goto aN
	}
	bz = *I(p.Add(a, v(u(d))+8))
	bA = 0
	if bA < bz {
		goto aO
	}
	bB = bA
aP:
	Y = 0
	D = Y
	aP = Y
	aQ = Y
	bC = Y
aQ:
	if bB == D {
		goto aR
	}
	eg = base.B2i32(P == D)
	if P == D {
		goto aS
	}
	aR = bC
aT:
	eh = *I(p.Add(a, u(d)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(eh+aP)), 0, 4)))
	ej = Fn1357(m, ei)
	a = m.M
	if P == D {
		goto aU
	}
	bD = 0
aV:
	D = D + 1
	aP = aP + 4
	aQ = (aR^-1)&32 + aQ + bD
	bC = aR
	goto aQ
g:
	aJ = *I(p.Add(a, v(u(e))+4))
	O = aJ + -1
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if d3&4 == 0 {
		goto aW
	}
	bt = *I(p.Add(a, v(u(e))+8))
	bu = 0
	if bu < bt {
		goto aX
	}
	bv = bu
aY:
	X = 0
	C = X
	aK = X
	aL = X
	bw = X
aZ:
	if bv == C {
		goto a0
	}
	d4 = base.B2i32(O == C)
	if O == C {
		goto a1
	}
	aM = bw
a2:
	d5 = *I(p.Add(a, u(e)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5+aK)), 0, 4)))
	d7 = Fn1357(m, d6)
	a = m.M
	if O == C {
		goto a3
	}
	bx = 0
a4:
	C = C + 1
	aK = aK + 4
	aL = (aM^-1)&32 + aL + bx
	bw = aM
	goto aZ
al:
	if aE != 0 {
		goto a5
	}
	aI = 0
	goto g
am:
	bp = bn
	goto an
ap:
	if aE != 0 {
		goto a6
	}
	bs = 0
a7:
	aI = bs
	goto g
aq:
	aH = -1
	goto ar
as:
	br = dZ
	goto at
a6:
	bs = aG
	goto a7
a5:
	d0 = *I(p.Add(a, u(d)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0+N<<2)), 0, 4)))
	d2 = Fn1357(m, d1)
	a = m.M
	aI = d2 + N<<5
	goto g
h:
	if aI != aN {
		goto aM
	}
	eb = Fn1373(m, f, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == 0 {
		c = b
		goto b
	}
	ed = Fn1439(m, s, d, e)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed != 0 {
		goto e
	}
	c = b
	goto b
aW:
	if aJ != 0 {
		goto a8
	}
	aN = 0
	goto h
aX:
	bv = bt
	goto aY
a0:
	if aJ != 0 {
		goto a9
	}
	by = 0
ba:
	aN = by
	goto h
a1:
	aM = -1
	goto a2
a3:
	bx = d7
	goto a4
a9:
	by = aL
	goto ba
a8:
	d8 = *I(p.Add(a, u(e)))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(d8+O<<2)), 0, 4)))
	ea = Fn1357(m, d9)
	a = m.M
	aN = ea + O<<5
	goto h
bb:
	eN = Fn1434(m, f, s, d, e, l3)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN == 0 {
		c = b
		goto b
	}
	goto e
i:
	aT = *I(p.Add(a, v(u(e))+4))
	Q = aT + -1
	en = i(*B(p.Add(a, v(u(e))+16)))
	if en&4 == 0 {
		goto bc
	}
	bF = *I(p.Add(a, v(u(e))+8))
	bG = 0
	if bG < bF {
		goto bd
	}
	bH = bG
be:
	Z = 0
	E = Z
	aU = Z
	aV = Z
	bI = Z
bf:
	if bH == E {
		goto bg
	}
	eo = base.B2i32(Q == E)
	if Q == E {
		goto bh
	}
	aW = bI
bi:
	ep = *I(p.Add(a, u(e)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep+aU)), 0, 4)))
	er = Fn1357(m, eq)
	a = m.M
	if Q == E {
		goto bj
	}
	bJ = 0
bk:
	E = E + 1
	aU = aU + 4
	aV = (aW^-1)&32 + aV + bJ
	bI = aW
	goto bf
aN:
	if aO != 0 {
		goto bl
	}
	aS = 0
	goto i
aO:
	bB = bz
	goto aP
aR:
	if aO != 0 {
		goto bm
	}
	bE = 0
bn:
	aS = bE
	goto i
aS:
	aR = -1
	goto aT
aU:
	bD = ej
	goto aV
bm:
	bE = aQ
	goto bn
bl:
	ek = *I(p.Add(a, u(d)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ek+P<<2)), 0, 4)))
	em = Fn1357(m, el)
	a = m.M
	aS = em + P<<5
	goto i
j:
	if aS != aX+1 {
		goto bb
	}
	ev = Fn1473(m, K, e)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if ev == 0 {
		c = b
		goto b
	}
	ex = Fn1388(m, d, K)
	a = m.M
	if -1 < ex {
		goto bo
	}
	ey = Fn1373(m, f, 1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		c = b
		goto b
	}
	eA = Fn1439(m, s, d, e)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA != 0 {
		goto e
	}
	c = b
	goto b
bc:
	if aT != 0 {
		goto bp
	}
	aX = 0
	goto j
bd:
	bH = bF
	goto be
bg:
	if aT != 0 {
		goto bq
	}
	bK = 0
br:
	aX = bK
	goto j
bh:
	aW = -1
	goto bi
bj:
	bJ = er
	goto bk
bq:
	bK = aV
	goto br
bp:
	es = *I(p.Add(a, u(e)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es+Q<<2)), 0, 4)))
	eu = Fn1357(m, et)
	a = m.M
	aX = eu + Q<<5
	goto j
bo:
	eC = Fn1439(m, s, d, K)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		c = b
		goto b
	}
	eE = Fn1436(m, f, K, e)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		c = b
		goto b
	}
	eG = Fn1388(m, d, f)
	a = m.M
	if -1 < eG {
		goto bs
	}
	eH = Fn1373(m, f, 2)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 0 {
		goto e
	}
	c = b
	goto b
bs:
	eJ = Fn1373(m, f, 3)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		c = b
		goto b
	}
	eL = Fn1439(m, s, s, e)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL != 0 {
		goto e
	}
	c = b
	goto b
A:
	ax = e
	ay = d
	az = s
	aA = z
	aB = x
	aD = 0 - aC
	d = ax
	x = ay
	e = az
	s = aA
	z = aB
	aC = aD
	goto aj
aL:
	eV = Fn1402(m, f, 2)
	a = m.M
	if eV != 0 {
		goto bt
	}
	bM = 0
bu:
	if bM == 0 {
		goto bv
	}
	eX = Fn1473(m, d, x)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		c = b
		goto b
	}
k:
	fc = Fn1436(m, d, d, z)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == 0 {
		c = b
		goto b
	}
	goto A
bv:
	eZ = Fn1402(m, f, 4)
	a = m.M
	if eZ != 0 {
		goto bw
	}
	bN = 0
bx:
	if bN == 0 {
		goto by
	}
	e1 = Fn1475(m, d, x, 2)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 != 0 {
		goto k
	}
	c = b
	goto b
bt:
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	bM = base.B2i32(eW == 0)
	goto bu
by:
	e3 = *I(p.Add(a, v(u(f))+4))
	if e3 != 1 {
		goto bz
	}
	e4 = Fn1369(m, d, x)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 == 0 {
		c = b
		goto b
	}
	e6 = *I(p.Add(a, u(f)))
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(e6)), 0, 4)))
	e8 = Fn1487(m, d, e7)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 != 0 {
		goto k
	}
	c = b
	goto b
bw:
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	bN = base.B2i32(e0 == 0)
	goto bx
bz:
	fa = Fn1471(m, d, f, x, l3)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		c = b
		goto b
	}
	goto k
ai:
	*I(p.Add(a, u(l4))) = 1
	c = b
	goto b
u:
	fo = Fn1440(m, b, R, l2, l3)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo == 0 {
		c = b
		goto b
	}
	F = b
	goto d
n:
	goto M
L:
	fs = *I(p.Add(a, v(u(l3))+24))
	bU = fs + -1
	*I(p.Add(a, v(u(l3))+24)) = bU
	ft = *I(p.Add(a, v(u(l3))+20))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ft+bU<<2)), 0, 4)))
	bV = *I(p.Add(a, v(u(l3))+32))
	if u(bV) <= u(a0) {
		goto B
	}
	bW = *I(p.Add(a, v(u(l3))+12))
	bX = a0 - bV
	*I(p.Add(a, v(u(l3))+12)) = bW + bX
	a1 = bX
	a2 = (bW + -1) & 15
bA:
	if a1 == 0 {
		goto B
	}
	if a2 != 0 {
		goto bB
	}
	fu = *I(p.Add(a, v(u(l3))+4))
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(fu)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = fv
	bY = 15
bC:
	a1 = a1 + 1
	a2 = bY
	goto bA
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = a0
	goto n
bB:
	bY = a2 + -1
	goto bC
}
func Fn4322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, aN, b, aO, aP, ah, aQ, j, aR, K, aS, ai, aT, aU, aV, L i
	var aW, aX, aY, aZ, k, aj, ak, a0, a1, N, a2, O, al, am, a3, a4 i
	var a5, a6, a7, P, a8, an, ao, ap, a9, ba, aq, ar, as, at, au, bb i
	var bc, Q, bd, av, aw, be, bf, R, bg, bh, bi, bj, S, bk, bl, ax i
	var ay, az, bm, bn, T, e, l, n, o, c, z, q, bo, aA, U, bp i
	var bq, br, A, bs, bt, bu, bv, d, bw, bx, by, V, bz, aB, bA, bB i
	var W, bC, B, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, C, bN, bO i
	var bP, bQ, aC, X, bR, bS, bT, bU, bV, bW, Y, bX, bY, bZ, aD, Z i
	var b0, aE, b1, b2, b3, b4, b5, r, b6, aF, aa, b7, b8, b9, s, D i
	var ca, aG, cb, cc, aH, cd, aI, t, ce, cf, cg, ab, ch, ci, cj, E i
	var ck, cl, cm, cn, co, cp, cq, cr, cs, aJ, ct, cu, cv, cw, cx, ac i
	var cy, cz, cA, w, cB, ad, cC, cD, cE, cF, cG, cH, cI, cJ, ae, cK i
	var aK, cL, cM, aL, cN, x, af, cO, cP, aM, cQ, F, cR, cS, y, G i
	var H, f, g, h, cT, cU, cV, cW, cX, J i
	_, _, _, _, _, _, _ = bA, bJ, bO, ct, cC, cL, cO
	ag = 0
	aN = m.G0
	b = aN - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = ag
	if l0 != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn2573(m, 522849, 243, 86186)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ah = 0
	Fn2574(m, 33, 143, ah, ah)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	J = ag
g:
	m.G0 = b + 112
	return J
r:
	if l0 != 0 {
		goto s
	}
	j = 0
t:
	if j != 0 {
		goto u
	}
	K = 0
v:
	if j != 0 {
		goto w
	}
	ai = 0
x:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if aT != 0 {
		goto y
	}
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 522849, 261, 86186)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 33, 122, L, L)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		J = L
		goto g
	}
a:
	return 0
s:
	j = l0 + 24
	goto t
u:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	K = aR
	goto v
w:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	ai = aS
	goto x
y:
	aX = *I(p.Add(a, v(u(l0))+16))
	aY = Fn4149(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	k = 0
	*I(p.Add(a, v(u(l0))+8)) = k
	switch aY + -21 {
	case 0:
		e = k
		l = k
		n = k
		o = k
		c = k
		z = k
		goto h
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	default:
	}
	Fn2571(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn2573(m, 522849, 307, 86186)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	S = 0
	Fn2574(m, 33, 112, S, S)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	y = S
c:
	G = y
	H = 0
i:
	f = G
	g = 0
	h = H
b:
	Fn1146(m, h)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn2711(m, f)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *I(p.Add(a, v(u(b))+104))
	Fn1288(m, cV)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn1288(m, g)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	J = 0
	goto g
h:
	q = 0
D:
	if l != 0 {
		goto E
	}
	aA = -1
F:
	if aA <= q {
		goto G
	}
	U = 0
	if l == U {
		A = U
		goto j
	}
	if q < 0 {
		A = U
		goto j
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bp <= q {
		A = 0
		goto j
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+q<<2)), 0, 4)))
	A = br
j:
	bs = Fn4324(m, b+104, A, j)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		q = q + 1
		goto D
	}
k:
	G = 0
	H = c
	goto i
n:
	bm = Fn4323(m, ax)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	T = 0
	e = T
	l = ay
	n = T
	o = T
	c = bm
	z = az
	goto h
H:
	bl = *I(p.Add(a, v(u(aj))+4))
	ax = ak
	ay = bl
	az = 0
	goto n
C:
	av = *I(p.Add(a, v(u(l0))+20))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	if aw != 0 {
		goto I
	}
	Fn2571(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn2573(m, 522849, 299, 86186)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 33, 122, R, R)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	y = R
	goto c
J:
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 522849, 292, 86186)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 33, 116, Q, Q)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	y = Q
	goto c
o:
	au = 0
	e = aq
	l = ar
	n = as
	o = at
	c = au
	z = au
	goto h
A:
	an = *I(p.Add(a, v(u(l0))+20))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	if ap == 0 {
		goto J
	}
	a9 = *I(p.Add(a, v(u(an))+4))
	ba = *I(p.Add(a, v(u(ao))+4))
	aq = ap
	ar = 0
	as = a9
	at = ba
	goto o
B:
	O = *I(p.Add(a, v(u(l0))+20))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	if am == 0 {
		goto K
	}
	a3 = *I(p.Add(a, v(u(O))+4))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	a5 = *I(p.Add(a, v(u(al))+4))
	aq = am
	ar = a3
	as = a4
	at = a5
	goto o
z:
	aj = *I(p.Add(a, v(u(l0))+20))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	if ak != 0 {
		goto H
	}
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 522849, 272, 86186)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 33, 122, N, N)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	y = N
	goto c
K:
	Fn2571(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn2573(m, 522849, 283, 86186)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 33, 116, P, P)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	y = P
	goto c
I:
	bh = *I(p.Add(a, v(u(av))+4))
	ax = aw
	ay = 0
	az = bh
	goto n
G:
	if z == 0 {
		goto L
	}
	bu = Fn4324(m, b+104, z, j)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto k
	}
L:
	if e == 0 {
		goto l
	}
	d = Fn1259(m, 9585268)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if d != 0 {
		goto M
	}
	Fn2571(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn2573(m, 522849, 325, 86186)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 33, 524320, V, V)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	f = V
	g = d
	h = c
	goto b
E:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aA = bo
	goto F
d:
	f = 0
	g = d
	h = c
	goto b
e:
	Fn3351(m, t)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn3734(m, F, 522849, 184)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f = 0
	g = d
	h = c
	goto b
l:
	if l1 != 0 {
		x = l1
		goto f
	}
	cv = *I(p.Add(a, v(u(l0))+16))
	cw = Fn4149(m, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 22 {
		goto N
	}
	ac = 0
	cy = Fn4332(m, l0, 2, ac, ac)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto O
	}
N:
	if c == 0 {
		goto p
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if cA < 1 {
		goto p
	}
	w = Fn1259(m, 9376944)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if w == 0 {
		goto k
	}
	ad = 0
	cC = Fn1277(m, w, 130, ad, ad)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	cF = *I(p.Add(a, u(c)))
	cG = Fn1274(m, w, cE, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, u(c)))
	if cG == cI {
		x = w
		goto f
	}
	Fn1288(m, w)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	G = ad
	H = c
	goto i
M:
	aB = 0
	bA = Fn1277(m, d, 129, aB, b+12)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if e != 0 {
		goto P
	}
	B = 0
Q:
	bD = Fn2800(m, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn4136(m, bD)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = bF
	if B < 1 {
		goto R
	}
	bH = Fn4483(m, K, b+16, B, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH < 1 {
		f = aB
		g = d
		h = c
		goto b
	}
R:
	bJ = Fn2576(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn2799(m, e)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	C = Fn2718(m, K, bL, ai)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn2578(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, v(u(b))+12))
	if C != 0 {
		goto S
	}
	aC = e
T:
	X = 0
	bR = Fn2723(m, bQ, aC, X, X, X, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if 1 <= bR {
		goto U
	}
	f = C
	g = d
	h = c
	goto b
P:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	B = bC
	goto Q
U:
	Fn2711(m, C)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, v(u(b))+12))
	bV = Fn2744(m, bU, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV < 1 {
		goto d
	}
	Y = 0
	bX = *I(p.Add(a, v(u(b))+12))
	bY = Fn2723(m, bX, Y, Y, b+32, b+16, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY < 1 {
		f = Y
		g = d
		h = c
		goto b
	}
	if B <= 0 {
		goto q
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if aD != 0 {
		aE = aD
		goto V
	}
	Z = Fn1173(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(o))+4)) = Z
	if Z == 0 {
		goto d
	}
	aE = Z
V:
	b1 = *I(p.Add(a, v(u(b))+12))
	b2 = Fn2784(m, b1, aE)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if 0 < b2 {
		goto q
	}
	b4 = *I(p.Add(a, v(u(o))+4))
	Fn1174(m, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(o))+4)) = 0
	f = 0
	g = d
	h = c
	goto b
S:
	aC = C
	goto T
q:
	r = 0
W:
	if n != 0 {
		goto X
	}
	aF = -1
Y:
	if aF <= r {
		goto Z
	}
	aa = 0
	if n == aa {
		s = aa
		goto m
	}
	if r < 0 {
		s = aa
		goto m
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b7 <= r {
		s = 0
		goto m
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8+r<<2)), 0, 4)))
	s = b9
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	ca = *I(p.Add(a, v(u(s))+16))
	aG = Fn5349(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aG == 0 {
		goto d
	}
	if D != 0 {
		goto aa
	}
	aH = 0
ab:
	if D != 0 {
		goto ac
	}
	aI = 0
ad:
	t = Fn3352(m, aH, aG, aI)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	cf = Fn2582(m, t)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if 1 <= cf {
		goto ae
	}
	F = 0
	goto e
Z:
	Fn3737(m, b+32, W)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aJ = *I(p.Add(a, v(u(b))+104))
	if aJ != 0 {
		goto af
	}
	*I(p.Add(a, v(u(b))+104)) = d
	goto l
ag:
	F = E
	goto e
X:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aF = b6
	goto Y
aa:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aH = cc
	goto ab
ac:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aI = cd
	goto ad
ae:
	ab = 0
	ch = Fn2587(m, t, ab, b+108, b+32, W)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch < 1 {
		F = ab
		goto e
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	E = Fn3730(m, cj, 522849, 170)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if E == 0 {
		F = ab
		goto e
	}
	cl = Fn2587(m, t, E, b+108, b+32, W)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl < 1 {
		goto ag
	}
	cn = *I(p.Add(a, v(u(s))+12))
	co = *I(p.Add(a, v(u(b))+108))
	Fn1074(m, cn, E, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn3351(m, t)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn3734(m, 0, 522849, 184)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	r = r + 1
	goto W
af:
	ct = Fn1283(m, aJ, d)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto l
f:
	af = *I(p.Add(a, v(u(b))+104))
	if af != 0 {
		goto ah
	}
	aM = x
ai:
	Fn1146(m, c)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	J = aM
	goto g
O:
	aL = Fn1259(m, 9377056)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if aL == 0 {
		G = ac
		H = c
		goto i
	}
	x = aL
	goto f
p:
	ae = Fn1259(m, 9376944)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if ae == 0 {
		goto k
	}
	aK = 0
	cL = Fn1277(m, ae, 130, aK, aK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	x = ae
	goto f
ah:
	cO = Fn1283(m, af, x)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aM = af
	goto ai
}
func Fn4577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b9, ca, cb, cc, cd, ce, cf, a1, cg, ch, a2, ci, H, s, am, t i
	var cj, a3, a4, a5, J, k, an, ao, a6, ck, ap, cl, cm, cn, a7, a8 i
	var co, cp, cq, w, a9, aq, cr, cs, ba, ct, j, b, cu, c, cv, x i
	var cw, l, cx, g, cy, cz, f, cA, cB, cC, bb, cD, ar, bc, cE, cF i
	var cG, cH, as, cI, cJ, at, cK, bd, be, cL, cM, cN, bf, cO, cP, au i
	var cQ, bg, cR, cS, cT, cU, cV, av, cW, bh, cX, cY, cZ, c0, c1, aw i
	var c2, bi, ax, n, ay, az, c3, c4, c5, K, c6, c7, c8, c9, da, aA i
	var db, bj, e, dc, dd, de, df, o, aB, aC, dg, dh, di, L, dj, dk i
	var dl, y, bk, aD, N, dm, O, bl, bm, P, bn, bo, dn, bp, do, bq i
	var Q, aE, dp, br, dq, bs, bt, dr, bu, ds, dt, du, dv, dw, dx, dy i
	var dz, dA, dB, dC, dD, q, aF, aG, dE, dF, dG, R, dH, dI, dJ, dK i
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, bv, dU, dV, dW, dX, aH, dY i
	var dZ, aI, d0, z, d1, d2, d3, d4, d5, d6, d7, d8, d9, A, bw, aJ i
	var S, ea, T, bx, by, U, bz, bA, eb, bB, ec, bC, V, aK, ed, ee i
	var aL, ef, bD, eg, eh, ei, ej, ek, el, C, bE, aM, W, em, X, bF i
	var bG, Y, bH, bI, en, bJ, eo, bK, Z, aN, ep, eq, aO, er, bL, es i
	var et, eu, ev, D, bM, aP, aa, ew, ab, bN, bO, ac, bP, bQ, ex, bR i
	var ey, bS, ad, aQ, ez, eA, aR, eB, E, r, aS, aT, aU, eC, eD, eE i
	var h, eF, eG, eH, eI, eJ, eK, F, bT, aV, ae, eL, af, bU, bV, ag i
	var bW, bX, eM, bY, eN, bZ, ah, aW, eO, eP, aX, eQ, b0, eR, eS, eT i
	var eU, G, b1, aY, ai, eV, aj, b2, b3, ak, b4, b5, eW, b6, eX, b7 i
	var al, aZ, eY, eZ, a0, e0, b8, d, e1, e2, e3, e4, e5, e6 i
	_ = ck
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b9 == 0 {
		goto d
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if ca == 0 {
		goto d
	}
	cb = *I(p.Add(a, v(u(l0))+20))
	if cb == 0 {
		goto d
	}
	cc = *I(p.Add(a, v(u(l0))+24))
	if cc == 0 {
		goto d
	}
	cd = *I(p.Add(a, v(u(l0))+28))
	if cd != 0 {
		goto H
	}
d:
	Fn2571(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn2573(m, 526559, 31, 397537)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	a1 = 0
	Fn2574(m, 4, 147, a1, a1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	return 0
H:
	ch = *I(p.Add(a, v(u(l0))+8))
	if ch != 1 {
		j = 0
		goto r
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if a2 != 0 {
		goto I
	}
	H = -1
J:
	if H < 1 {
		goto s
	}
	s = *I(p.Add(a, v(u(l0))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	t = am + -1
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
	if cj&4 == 0 {
		goto K
	}
	a3 = *I(p.Add(a, v(u(s))+8))
	a4 = 0
	if a4 < a3 {
		goto L
	}
	a5 = a4
M:
	J = 0
	k = J
	an = J
	ao = J
	a6 = J
N:
	if a5 == k {
		goto O
	}
	ck = base.B2i32(t == k)
	if t == k {
		goto P
	}
	ap = a6
Q:
	cl = *I(p.Add(a, u(s)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl+an)), 0, 4)))
	cn = Fn1357(m, cm)
	a = m.M
	if t == k {
		goto R
	}
	a7 = 0
S:
	k = k + 1
	an = an + 4
	ao = (ap^-1)&32 + ao + a7
	a6 = ap
	goto N
a:
	return 0
r:
	b = Fn1365(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	c = Fn1365(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	x = Fn1365(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	l = Fn1365(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	g = Fn1365(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *I(p.Add(a, v(u(l0))+4))
	f = Fn1416(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	if x == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	if f != 0 {
		goto T
	}
c:
	Fn2571(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn2573(m, 526559, 54, 397537)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bb = 0
	Fn2574(m, 4, 524291, bb, bb)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	d = -1
b:
	Fn1363(m, b)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	Fn1363(m, c)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	Fn1363(m, x)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	Fn1363(m, l)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	Fn1363(m, g)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	Fn1420(m, f)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	return d
s:
	Fn2571(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn2573(m, 526559, 40, 397537)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ba = 0
	Fn2574(m, 4, 167, ba, ba)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	return 0
I:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	H = ci
	goto J
l:
	if 1024 <= w {
		goto U
	}
	aq = 2
t:
	if H+2 <= aq {
		j = H
		goto r
	}
	goto s
K:
	if am != 0 {
		goto V
	}
	w = 0
	goto l
L:
	a5 = a3
	goto M
O:
	if am != 0 {
		goto W
	}
	a8 = 0
X:
	w = a8
	goto l
P:
	ap = -1
	goto Q
R:
	a7 = cn
	goto S
W:
	a8 = ao
	goto X
V:
	co = *I(p.Add(a, u(s)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co+t<<2)), 0, 4)))
	cq = Fn1357(m, cp)
	a = m.M
	w = cq + t<<5
	goto l
U:
	if !(4096 <= u(w)) {
		aq = 3
		goto t
	}
	if u(w) < 8192 {
		goto Y
	}
	a9 = 5
Z:
	aq = a9
	goto t
Y:
	a9 = 4
	goto Z
T:
	ar = *I(p.Add(a, v(u(l0))+24))
	bc = 0
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if cE != 1 {
		as = bc
		goto u
	}
	cF = *I(p.Add(a, u(ar)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4)))
	if cG != 1 {
		as = bc
		goto u
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	as = base.B2i32(cH == 0)
u:
	if as != 0 {
		goto aa
	}
	bd = 1
ab:
	be = *I(p.Add(a, v(u(l0))+24))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 4)))
	if 1 <= cL {
		goto ac
	}
	bf = 0
ad:
	if bf != 0 {
		bg = bd
		goto ae
	}
	Fn2571(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn2573(m, 526559, 64, 397537)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	au = 0
	Fn2574(m, 4, 101, au, au)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bg = au
ae:
	cR = *I(p.Add(a, v(u(l0))+32))
	cS = Fn1690(m, cR, f, l1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 1 {
		bh = bg
		goto af
	}
	Fn2571(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn2573(m, 526559, 70, 397537)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	av = 0
	Fn2574(m, 4, 128, av, av)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bh = av
af:
	cX = *I(p.Add(a, v(u(l0))+36))
	cY = Fn1690(m, cX, f, l1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 1 {
		bi = bh
		goto ag
	}
	Fn2571(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn2573(m, 526559, 76, 397537)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aw = 0
	Fn2574(m, 4, 129, aw, aw)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bi = aw
ag:
	ax = bi
	n = 0
ah:
	if j == n {
		goto ai
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	az = 0
	if ay == az {
		K = az
		goto m
	}
	if n < 0 {
		K = az
		goto m
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if c3 <= n {
		K = 0
		goto m
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4+n<<2)), 0, 4)))
	K = c5
m:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	c7 = Fn1690(m, c6, f, l1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 1 {
		bj = ax
		goto aj
	}
	Fn2571(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn2573(m, 526559, 84, 397537)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aA = 0
	Fn2574(m, 4, 170, aA, aA)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bj = aA
aj:
	ax = bj
	n = n + 1
	goto ah
aa:
	Fn2571(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn2573(m, 526559, 60, 397537)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	at = 0
	Fn2574(m, 4, 101, at, at)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bd = at
	goto ab
ac:
	cM = *I(p.Add(a, u(be)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	bf = cN & 1
	goto ad
ai:
	e = -1
	dc = *I(p.Add(a, v(u(l0))+32))
	dd = *I(p.Add(a, v(u(l0))+36))
	de = Fn1471(m, b, dc, dd, f)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		d = e
		goto b
	}
	o = 0
ak:
	if j == o {
		goto al
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aC = 0
	if aB == aC {
		L = aC
		goto n
	}
	if o < 0 {
		L = aC
		goto n
	}
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if dg <= o {
		L = 0
		goto n
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh+o<<2)), 0, 4)))
	L = di
n:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dk = Fn1471(m, b, b, dj, f)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 0 {
		d = e
		goto b
	}
	o = o + 1
	goto ak
al:
	y = *I(p.Add(a, v(u(l0))+20))
	if b == 0 {
		goto am
	}
	if y != 0 {
		goto an
	}
am:
	if b != 0 {
		goto ao
	}
	bk = base.B2i32(y != 0)
ap:
	aE = bk
v:
	if aE == 0 {
		bu = ax
		goto aq
	}
	Fn2571(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if j != 0 {
		goto ar
	}
	br = 105
as:
	Fn2573(m, 526559, br, 397537)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if j != 0 {
		goto at
	}
	bs = 127
au:
	bt = 0
	Fn2574(m, 4, bs, bt, bt)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bu = 0
aq:
	ds = *I(p.Add(a, v(u(l0))+32))
	dt = Fn1439(m, b, ds, 9391864)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == 0 {
		d = e
		goto b
	}
	dv = *I(p.Add(a, v(u(l0))+36))
	dw = Fn1439(m, c, dv, 9391864)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		d = e
		goto b
	}
	dy = Fn1471(m, l, b, c, f)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		d = e
		goto b
	}
	dA = Fn1454(m, g, b, c, f)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		d = e
		goto b
	}
	dC = Fn1434(m, g, 0, l, g, f)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		d = e
		goto b
	}
	q = 0
av:
	if j == q {
		goto aw
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aG = 0
	if aF == aG {
		R = aG
		goto o
	}
	if q < 0 {
		R = aG
		goto o
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if dE <= q {
		R = 0
		goto o
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF+q<<2)), 0, 4)))
	R = dG
o:
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	dI = Fn1439(m, x, dH, 9391864)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		d = e
		goto b
	}
	dK = Fn1471(m, l, g, x, f)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK == 0 {
		d = e
		goto b
	}
	dM = Fn1454(m, g, g, x, f)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		d = e
		goto b
	}
	dO = Fn1434(m, g, 0, l, g, f)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		d = e
		goto b
	}
	q = q + 1
	goto av
an:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if aD != 0 {
		goto ax
	}
	N = 1
ay:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if aD != dm {
		Q = N
		goto e
	}
	O = *I(p.Add(a, v(u(b))+4))
	bl = *I(p.Add(a, v(u(y))+4))
	if bl < O {
		Q = N
		goto e
	}
	if aD != 0 {
		goto az
	}
	bm = -1
aA:
	if O < bl {
		goto w
	}
	P = O<<2 + -4
	bn = O + 1
aB:
	bo = bn + -1
	if 1 <= bo {
		goto aC
	}
	aE = 0
	goto v
ao:
	bk = -1
	goto ap
ax:
	N = -1
	goto ay
e:
	aE = Q
	goto v
az:
	bm = 1
	goto aA
w:
	Q = bm
	goto e
aC:
	dn = *I(p.Add(a, u(b)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(dn+P)), 0, 4)))
	do = *I(p.Add(a, u(y)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(do+P)), 0, 4)))
	if u(bq) < u(bp) {
		Q = N
		goto e
	}
	if u(bq) <= u(bp) {
		P = P + -4
		bn = bo
		goto aB
	}
	goto w
ar:
	br = 103
	goto as
at:
	bs = 172
	goto au
aw:
	dQ = *I(p.Add(a, v(u(l0))+28))
	dR = *I(p.Add(a, v(u(l0))+24))
	dS = Fn1447(m, b, dQ, dR, g, f)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		d = e
		goto b
	}
	bv = 0
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if dU != 1 {
		aH = bv
		goto x
	}
	dV = *I(p.Add(a, u(b)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 4)))
	if dW != 1 {
		aH = bv
		goto x
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aH = base.B2i32(dX == 0)
x:
	if aH != 0 {
		z = bu
		goto aD
	}
	Fn2571(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn2573(m, 526559, 157, 397537)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aI = 0
	Fn2574(m, 4, 123, aI, aI)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	z = aI
aD:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d1 == 0 {
		E = z
		goto f
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if d2 == 0 {
		E = z
		goto f
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d3 == 0 {
		E = z
		goto f
	}
	d4 = *I(p.Add(a, v(u(l0))+32))
	d5 = Fn1439(m, b, d4, 9391864)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		d = e
		goto b
	}
	d7 = *I(p.Add(a, v(u(l0))+28))
	d8 = Fn1434(m, 0, c, d7, b, f)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		d = e
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+40))
	if c == 0 {
		goto aE
	}
	if A != 0 {
		goto aF
	}
aE:
	if c != 0 {
		goto aG
	}
	bw = base.B2i32(A != 0)
aH:
	aK = bw
y:
	if aK == 0 {
		bD = z
		goto aI
	}
	Fn2571(m)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn2573(m, 526559, 172, 397537)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aL = 0
	Fn2574(m, 4, 124, aL, aL)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bD = aL
aI:
	eg = *I(p.Add(a, v(u(l0))+36))
	eh = Fn1439(m, b, eg, 9391864)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		d = e
		goto b
	}
	ej = *I(p.Add(a, v(u(l0))+28))
	ek = Fn1434(m, 0, c, ej, b, f)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == 0 {
		d = e
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+44))
	if c == 0 {
		goto aJ
	}
	if C != 0 {
		goto aK
	}
aJ:
	if c != 0 {
		goto aL
	}
	bE = base.B2i32(C != 0)
aM:
	aN = bE
z:
	if aN == 0 {
		bL = bD
		goto aN
	}
	Fn2571(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn2573(m, 526559, 186, 397537)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	aO = 0
	Fn2574(m, 4, 125, aO, aO)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bL = aO
aN:
	es = *I(p.Add(a, v(u(l0))+36))
	et = *I(p.Add(a, v(u(l0))+32))
	eu = Fn1452(m, b, es, et, f)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 0 {
		d = e
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+48))
	if b == 0 {
		goto aO
	}
	if D != 0 {
		goto aP
	}
aO:
	if b != 0 {
		goto aQ
	}
	bM = base.B2i32(D != 0)
aR:
	aQ = bM
A:
	if aQ == 0 {
		E = bL
		goto f
	}
	Fn2571(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	Fn2573(m, 526559, 196, 397537)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	aR = 0
	Fn2574(m, 4, 126, aR, aR)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	E = aR
f:
	r = 0
	aS = E
aS:
	if j != r {
		goto aT
	}
	d = aS
	goto b
aF:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aJ != 0 {
		goto aU
	}
	S = 1
aV:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if aJ != ea {
		V = S
		goto g
	}
	T = *I(p.Add(a, v(u(c))+4))
	bx = *I(p.Add(a, v(u(A))+4))
	if bx < T {
		V = S
		goto g
	}
	if aJ != 0 {
		goto aW
	}
	by = -1
aX:
	if T < bx {
		goto B
	}
	U = T<<2 + -4
	bz = T + 1
aY:
	bA = bz + -1
	if 1 <= bA {
		goto aZ
	}
	aK = 0
	goto y
aG:
	bw = -1
	goto aH
aU:
	S = -1
	goto aV
g:
	aK = V
	goto y
aW:
	by = 1
	goto aX
B:
	V = by
	goto g
aZ:
	eb = *I(p.Add(a, u(c)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(eb+U)), 0, 4)))
	ec = *I(p.Add(a, u(A)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ec+U)), 0, 4)))
	if u(bC) < u(bB) {
		V = S
		goto g
	}
	if u(bC) <= u(bB) {
		U = U + -4
		bz = bA
		goto aY
	}
	goto B
aK:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aM != 0 {
		goto a0
	}
	W = 1
a1:
	em = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	if aM != em {
		Z = W
		goto h
	}
	X = *I(p.Add(a, v(u(c))+4))
	bF = *I(p.Add(a, v(u(C))+4))
	if bF < X {
		Z = W
		goto h
	}
	if aM != 0 {
		goto a2
	}
	bG = -1
a3:
	if X < bF {
		goto C
	}
	Y = X<<2 + -4
	bH = X + 1
a4:
	bI = bH + -1
	if 1 <= bI {
		goto a5
	}
	aN = 0
	goto z
aL:
	bE = -1
	goto aM
a0:
	W = -1
	goto a1
h:
	aN = Z
	goto z
a2:
	bG = 1
	goto a3
C:
	Z = bG
	goto h
a5:
	en = *I(p.Add(a, u(c)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(en+Y)), 0, 4)))
	eo = *I(p.Add(a, u(C)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(eo+Y)), 0, 4)))
	if u(bK) < u(bJ) {
		Z = W
		goto h
	}
	if u(bK) <= u(bJ) {
		Y = Y + -4
		bH = bI
		goto a4
	}
	goto C
aP:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if aP != 0 {
		goto a6
	}
	aa = 1
a7:
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if aP != ew {
		ad = aa
		goto i
	}
	ab = *I(p.Add(a, v(u(b))+4))
	bN = *I(p.Add(a, v(u(D))+4))
	if bN < ab {
		ad = aa
		goto i
	}
	if aP != 0 {
		goto a8
	}
	bO = -1
a9:
	if ab < bN {
		goto D
	}
	ac = ab<<2 + -4
	bP = ab + 1
ba:
	bQ = bP + -1
	if 1 <= bQ {
		goto bb
	}
	aQ = 0
	goto A
aQ:
	bM = -1
	goto aR
a6:
	aa = -1
	goto a7
i:
	aQ = ad
	goto A
a8:
	bO = 1
	goto a9
D:
	ad = bO
	goto i
bb:
	ex = *I(p.Add(a, u(b)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ex+ac)), 0, 4)))
	ey = *I(p.Add(a, u(D)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ey+ac)), 0, 4)))
	if u(bS) < u(bR) {
		ad = aa
		goto i
	}
	if u(bS) <= u(bR) {
		ac = ac + -4
		bP = bQ
		goto ba
	}
	goto D
aT:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aU = 0
	if aT == aU {
		h = aU
		goto p
	}
	if r < 0 {
		h = aU
		goto p
	}
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if eC <= r {
		h = 0
		goto p
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD+r<<2)), 0, 4)))
	h = eE
p:
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	eG = Fn1439(m, b, eF, 9391864)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG == 0 {
		d = e
		goto b
	}
	eI = *I(p.Add(a, v(u(l0))+28))
	eJ = Fn1434(m, 0, c, eI, b, f)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		d = e
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if c == 0 {
		goto bc
	}
	if F != 0 {
		goto bd
	}
bc:
	if c != 0 {
		goto be
	}
	bT = base.B2i32(F != 0)
bf:
	aW = bT
E:
	if aW == 0 {
		b0 = aS
		goto bg
	}
	Fn2571(m)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	Fn2573(m, 526559, 213, 397537)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aX = 0
	Fn2574(m, 4, 169, aX, aX)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	b0 = aX
bg:
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	eS = *I(p.Add(a, u(h)))
	eT = Fn1452(m, b, eR, eS, f)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT == 0 {
		d = e
		goto b
	}
	G = *I(p.Add(a, v(u(h))+8))
	if b == 0 {
		goto bh
	}
	if G != 0 {
		goto bi
	}
bh:
	if b != 0 {
		goto bj
	}
	b1 = base.B2i32(G != 0)
bk:
	aZ = b1
F:
	if aZ == 0 {
		b8 = b0
		goto bl
	}
	Fn2571(m)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	Fn2573(m, 526559, 222, 397537)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	a0 = 0
	Fn2574(m, 4, 168, a0, a0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b8 = a0
bl:
	r = r + 1
	aS = b8
	goto aS
bd:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if aV != 0 {
		goto bm
	}
	ae = 1
bn:
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if aV != eL {
		ah = ae
		goto j
	}
	af = *I(p.Add(a, v(u(c))+4))
	bU = *I(p.Add(a, v(u(F))+4))
	if bU < af {
		ah = ae
		goto j
	}
	if aV != 0 {
		goto bo
	}
	bV = -1
bp:
	if af < bU {
		goto G
	}
	ag = af<<2 + -4
	bW = af + 1
bq:
	bX = bW + -1
	if 1 <= bX {
		goto br
	}
	aW = 0
	goto E
be:
	bT = -1
	goto bf
bm:
	ae = -1
	goto bn
j:
	aW = ah
	goto E
bo:
	bV = 1
	goto bp
G:
	ah = bV
	goto j
br:
	eM = *I(p.Add(a, u(c)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(eM+ag)), 0, 4)))
	eN = *I(p.Add(a, u(F)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(eN+ag)), 0, 4)))
	if u(bZ) < u(bY) {
		ah = ae
		goto j
	}
	if u(bZ) <= u(bY) {
		ag = ag + -4
		bW = bX
		goto bq
	}
	goto G
bi:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if aY != 0 {
		goto bs
	}
	ai = 1
bt:
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if aY != eV {
		al = ai
		goto k
	}
	aj = *I(p.Add(a, v(u(b))+4))
	b2 = *I(p.Add(a, v(u(G))+4))
	if b2 < aj {
		al = ai
		goto k
	}
	if aY != 0 {
		goto bu
	}
	b3 = -1
bv:
	if aj < b2 {
		goto q
	}
	ak = aj<<2 + -4
	b4 = aj + 1
bw:
	b5 = b4 + -1
	if 1 <= b5 {
		goto bx
	}
	aZ = 0
	goto F
bj:
	b1 = -1
	goto bk
bs:
	ai = -1
	goto bt
k:
	aZ = al
	goto F
bu:
	b3 = 1
	goto bv
q:
	al = b3
	goto k
bx:
	eW = *I(p.Add(a, u(b)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(eW+ak)), 0, 4)))
	eX = *I(p.Add(a, u(G)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(eX+ak)), 0, 4)))
	if u(b7) < u(b6) {
		al = ai
		goto k
	}
	if u(b7) <= u(b6) {
		ak = ak + -4
		b4 = b5
		goto bw
	}
	goto q
	goto q
}
func Fn9682(m *base.Module) {
	a := m.M
	var aU, c, ar, as, aV, aW, aX, aY, aZ, at, a0, au, h, av, aw, a1 i
	var d, a2, a3, s, ax, a4, t, ay, a5, w, x, a6, y, az, n, aA i
	var z, aB, A, a7, C, D, a8, E, F, a9, ba, bb, bc, bd, G, be i
	var bf, bg, bh, l, bi, aC, bj, bk, bl, bm, bn, bo, e, bp, bq, H i
	var aD, br, K, aE, bs, L, N, bt, O, aF, o, aG, P, aH, Q, bu i
	var R, S, bv, T, U, bw, bx, by, bz, bA, bB, bC, aI, bD, bE, bF i
	var f, bG, bH, V, aJ, bI, W, aK, bJ, X, Y, bK, Z, aL, q, aM i
	var aa, aN, ab, bL, ac, ad, bM, ae, af, bN, bO, bP, bQ, bR, bS, bT i
	var bU, bV, bW, aO, g, bX, bY, ag, aP, bZ, ah, aQ, b0, ai, aj, b1 i
	var ak, aR, r, aS, al, aT, am, b2, an, ao, b3, ap, aq, b4, b5, b6 i
	var b7, b8, b9, ca, cb i
	var cc, cd, ce, cf j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aX, aY, a9, bc, bg, bn, bw, bz, bB, bN, bQ, bU, b4, b7, b9
	aU = m.G0
	c = aU - 64
	m.G0 = c
	ar = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if ar != 1 {
		goto h
	}
	as = 17696884
	aV = Fn9546(m, as)
	a = m.M
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17818920, 1))) = b(aW)
	aX = Fn9514(m, 17696912)
	a = m.M
	aY = Fn9550(m, as)
	a = m.M
	aZ = 0
	at = *I(p.Add(a, k[0]))
	if at == aZ {
		goto i
	}
	h = at
	av = 2048
j:
	aw = 0
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if a1 == aw {
		aO = aw
		goto k
	}
	d = Fn9626(m, c+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = 0
	ax = Fn64572(m, a3, 65536, s, s)
	a = m.M
	if ax == s {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 3
l:
	a4 = *I(p.Add(a, u(d)))
	t = 0
	ay = Fn64572(m, a4, 2, t, t)
	a = m.M
	if ay == t {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 10137
m:
	a5 = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, a5, 512, w, w)
	a = m.M
	if x == w {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 6
	*I(p.Add(a, u(x))) = 224781
n:
	a6 = *I(p.Add(a, u(d)))
	y = 0
	az = Fn64572(m, a6, 128, y, y)
	a = m.M
	if az == y {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 10413
o:
	n = 26
p:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[1]))), 0, 1))))
	if aA == 47 {
		goto b
	}
	if aA == 92 {
		goto b
	}
	z = -1
	aB = n + z
	if aB != z {
		n = aB
		goto p
	}
	A = z
q:
	a7 = *I(p.Add(a, u(d)))
	C = 0
	D = Fn64572(m, a7, 64, C, C)
	a = m.M
	if D == C {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 25 - A
	*I(p.Add(a, u(D))) = A + 517038
r:
	a8 = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, a8, 256, E, E)
	a = m.M
	if F == E {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 17
	*I(p.Add(a, u(F))) = 251764
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = h
	a9 = Fn9627(m, d, 10137, c+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto t
	}
	bg = Fn9629(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	l = Fn52206(m, 8, 16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if l == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 0
	aC = Fn52189(m, h, 67108864, 16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, u(l))) = aC
	if aC != 0 {
		goto v
	}
	Fn9058(m, l)
	a = m.M
u:
	aO = h
k:
	g = Fn9626(m, c+48)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ag = 0
	aP = Fn64572(m, bY, 65536, ag, ag)
	a = m.M
	if aP == ag {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 1
w:
	bZ = *I(p.Add(a, u(g)))
	ah = 0
	aQ = Fn64572(m, bZ, 2, ah, ah)
	a = m.M
	if aQ == ah {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = 10455
x:
	b0 = *I(p.Add(a, u(g)))
	ai = 0
	aj = Fn64572(m, b0, 512, ai, ai)
	a = m.M
	if aj == ai {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = 6
	*I(p.Add(a, u(aj))) = 224781
y:
	b1 = *I(p.Add(a, u(g)))
	ak = 0
	aR = Fn64572(m, b1, 128, ak, ak)
	a = m.M
	if aR == ak {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = 10421
z:
	r = 26
A:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[1]))), 0, 1))))
	if aS == 47 {
		goto c
	}
	if aS == 92 {
		goto c
	}
	al = -1
	aT = r + al
	if aT != al {
		r = aT
		goto A
	}
	am = al
B:
	b2 = *I(p.Add(a, u(g)))
	an = 0
	ao = Fn64572(m, b2, 64, an, an)
	a = m.M
	if ao == an {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 25 - am
	*I(p.Add(a, u(ao))) = am + 517038
C:
	b3 = *I(p.Add(a, u(g)))
	ap = 0
	aq = Fn64572(m, b3, 256, ap, ap)
	a = m.M
	if aq == ap {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = 17
	*I(p.Add(a, u(aq))) = 251764
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aO
	b4 = Fn9627(m, g, 10455, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto E
	}
	b9 = Fn9629(m, g)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn9634(m, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bU = Fn9629(m, f)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn9634(m, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn9634(m, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 64
	return
e:
	if aI == 0 {
		goto H
	}
	if ar != 0 {
		goto G
	}
H:
	bD = i(*B(p.Add(a, k[2])))
	if bD != 1 {
		goto d
	}
	bE = Fn46518(m, 5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto I
	}
	f = Fn9626(m, c+48)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	V = 0
	aJ = Fn64572(m, bH, 65536, V, V)
	a = m.M
	if aJ == V {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 1
J:
	bI = *I(p.Add(a, u(f)))
	W = 0
	aK = Fn64572(m, bI, 2, W, W)
	a = m.M
	if aK == W {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 10943
K:
	bJ = *I(p.Add(a, u(f)))
	X = 0
	Y = Fn64572(m, bJ, 512, X, X)
	a = m.M
	if Y == X {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 6
	*I(p.Add(a, u(Y))) = 224781
L:
	bK = *I(p.Add(a, u(f)))
	Z = 0
	aL = Fn64572(m, bK, 128, Z, Z)
	a = m.M
	if aL == Z {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 10447
M:
	q = 26
N:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[1]))), 0, 1))))
	if aM == 47 {
		goto f
	}
	if aM == 92 {
		goto f
	}
	aa = -1
	aN = q + aa
	if aN != aa {
		q = aN
		goto N
	}
	ab = aa
O:
	bL = *I(p.Add(a, u(f)))
	ac = 0
	ad = Fn64572(m, bL, 64, ac, ac)
	a = m.M
	if ad == ac {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = 25 - ab
	*I(p.Add(a, u(ad))) = ab + 517038
P:
	bM = *I(p.Add(a, u(f)))
	ae = 0
	af = Fn64572(m, bM, 256, ae, ae)
	a = m.M
	if af == ae {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = 17
	*I(p.Add(a, u(af))) = 251764
Q:
	bN = Fn9627(m, f, 10943, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto R
	}
	goto F
i:
	G = 0
	be = Fn20523(m, G, G, G, 2048)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aI = be
	goto e
h:
	a0 = 0
	au = *I(p.Add(a, k[0]))
	if au == a0 {
		goto d
	}
	h = au
	av = 4096
	goto j
a:
	return
b:
	A = n
	goto q
t:
	bb = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = Fn9629(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
v:
	bk = Fn20523(m, h, l, 0, av)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, u(l)))
	bn = Fn52191(m, bm, 16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn9058(m, l)
	a = m.M
	e = Fn9626(m, c+48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = 0
	aD = Fn64572(m, bq, 65536, H, H)
	a = m.M
	if aD == H {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = 3
S:
	br = *I(p.Add(a, u(e)))
	K = 0
	aE = Fn64572(m, br, 2, K, K)
	a = m.M
	if aE == K {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 10138
T:
	bs = *I(p.Add(a, u(e)))
	L = 0
	N = Fn64572(m, bs, 512, L, L)
	a = m.M
	if N == L {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 6
	*I(p.Add(a, u(N))) = 224781
U:
	bt = *I(p.Add(a, u(e)))
	O = 0
	aF = Fn64572(m, bt, 128, O, O)
	a = m.M
	if aF == O {
		goto V
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 10432
V:
	o = 26
W:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[1]))), 0, 1))))
	if aG == 47 {
		goto g
	}
	if aG == 92 {
		goto g
	}
	P = -1
	aH = o + P
	if aH != P {
		o = aH
		goto W
	}
	Q = P
X:
	bu = *I(p.Add(a, u(e)))
	R = 0
	S = Fn64572(m, bu, 64, R, R)
	a = m.M
	if S == R {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 25 - Q
	*I(p.Add(a, u(S))) = Q + 517038
Y:
	bv = *I(p.Add(a, u(e)))
	T = 0
	U = Fn64572(m, bv, 256, T, T)
	a = m.M
	if U == T {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = 17
	*I(p.Add(a, u(U))) = 251764
Z:
	*I(p.Add(a, v(u(c))+16)) = h
	bw = Fn9627(m, e, 10138, c+16)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto aa
	}
	bB = Fn9629(m, e)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aI = bk
	goto e
g:
	Q = o
	goto X
aa:
	by = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = Fn9629(m, e)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
I:
	Fn9634(m, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = q
	goto O
R:
	bP = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = Fn9629(m, f)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto a
c:
	am = r
	goto B
E:
	b6 = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = Fn9629(m, g)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
}
func Fn15965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, E, g, F, o, G, K, L, c, N, O, P, Q, R, d i
	var aj, ak, al, S, am, e, an, ao, q, T, ap, r, V, aq, s, t i
	var ar, w, W, l, X, x, Y, y, as, z, A, at, C, D, Z, aa i
	var au, ab, av, ac, ad, aw, ax, ay, az, aA, aB, aC, ae, aD, n, aE i
	var af, ag, aF, ah, aG, f i
	var aH, aI, aJ, aK, aL, h, aM, aN, aO j
	_, _, _ = aw, az, aB
	ai = m.G0
	b = ai - 48
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if E != 0 {
		goto e
	}
	f = 1
b:
	m.G0 = b + 48
	return f
e:
	g = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if o == 253 {
		goto f
	}
	G = 9
g:
	if o == 252 {
		goto h
	}
	K = G
i:
	if u(o) < 252 {
		goto j
	}
	L = K
k:
	if u(E) < u(L) {
		f = g
		goto b
	}
	c = *I(p.Add(a, u(l1)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 250 < u(N) {
		goto l
	}
	*I(p.Add(a, u(l1))) = c + 1
	aH = j(*B(p.Add(a, u(c))))
	h = aH
c:
	O = *I(p.Add(a, u(l2)))
	P = *I(p.Add(a, u(l1)))
	Q = P - F
	if u(O) < u(Q) {
		f = g
		goto b
	}
	R = O - Q
	*I(p.Add(a, u(l2))) = R
	d = base.I32_wrap_i64(h)
	if 65535 < u(d) {
		f = g
		goto b
	}
	if u(R) < u(d) {
		f = g
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 764, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 1736, 4)))
	S = Fn61546(m, P, d, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if S == 0 {
		goto m
	}
	e = Fn9626(m, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = 0
	T = Fn64572(m, ao, 65536, q, q)
	a = m.M
	if T == q {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 2
n:
	ap = *I(p.Add(a, u(e)))
	r = 0
	V = Fn64572(m, ap, 2, r, r)
	a = m.M
	if V == r {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = 10288
o:
	aq = *I(p.Add(a, u(e)))
	s = 0
	t = Fn64572(m, aq, 1024, s, s)
	a = m.M
	if t == s {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 15
	*I(p.Add(a, u(t))) = 441699
p:
	ar = *I(p.Add(a, u(e)))
	w = 0
	W = Fn64572(m, ar, 128, w, w)
	a = m.M
	if W == w {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2446
q:
	l = 43
r:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 1))))
	if X == 47 {
		goto d
	}
	if X == 92 {
		goto d
	}
	x = -1
	Y = l + x
	if Y != x {
		l = Y
		goto r
	}
	y = x
s:
	as = *I(p.Add(a, u(e)))
	z = 0
	A = Fn64572(m, as, 64, z, z)
	a = m.M
	if A == z {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 42 - y
	*I(p.Add(a, u(A))) = y + 510906
t:
	at = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, at, 256, C, C)
	a = m.M
	if D == C {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 25
	*I(p.Add(a, u(D))) = 117212
u:
	Z = *I(p.Add(a, v(u(l3))+20))
	if Z != 0 {
		goto v
	}
	aa = 9359917
w:
	au = *I(p.Add(a, v(u(l3))+652))
	aM = j(*U(p.Add(a, v(u(l3))+740)))
	ab = *I(p.Add(a, v(u(l3))+676))
	if ab != 0 {
		goto x
	}
	ad = 254631
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = l3 + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aM
	*I(p.Add(a, v(u(b))+4)) = S
	*I(p.Add(a, u(b))) = d
	aw = Fn9627(m, e, 10288, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto z
	}
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
m:
	ae = Fn15999(m, b+32, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3092, 4)))
	if n == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3096, 4))) = n
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3100, 4)))
	Fn9018(m, n, aE-n)
	a = m.M
	*I(p.Add(a, v(u(l0))+3100)) = 0
	*J(p.Add(a, v(u(l0))+3092)) = 0
A:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, v(u(l0))+3092)) = af
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 3096, 8))) = aO
	ag = *I(p.Add(a, u(l1)))
	if d == 0 {
		ah = ag
		goto B
	}
	if d == 0 {
		goto C
	}
	base.MemoryCopy(m, af, ag, d)
C:
	aF = *I(p.Add(a, u(l1)))
	ah = aF
B:
	*I(p.Add(a, u(l1))) = ah + d
	aG = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = aG - d
	f = 0
	goto b
f:
	G = 4
	goto g
h:
	K = 3
	goto i
j:
	L = g
	goto k
l:
	switch N + -251 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	*I(p.Add(a, u(l1))) = c + 9
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8)))
	h = aL
	goto c
F:
	*I(p.Add(a, u(l1))) = c + 4
	aJ = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))))
	aK = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	h = aJ | aK<<16
	goto c
E:
	*I(p.Add(a, u(l1))) = c + 3
	aI = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))))
	h = aI
	goto c
D:
	*I(p.Add(a, u(l1))) = c + 1
	h = 4294967295
	goto c
a:
	return 0
d:
	y = l
	goto s
v:
	aa = Z
	goto w
x:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 77, 1))))
	if av != 0 {
		goto G
	}
	ac = 254631
H:
	ad = ac
	goto y
G:
	ac = 141149
	goto H
z:
	ay = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = Fn9629(m, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
}
func Fn17738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, d, g, h, k, l, n, o, q, r, b, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F j
	e = m.G0
	c = Fn9012(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10037468
	d = Fn9012(m, 8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10037816
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	Fn17740(m, l0+28, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = q
	r = *I(p.Add(a, v(u(l0))+12))
	b = r & 1008
	if 127 < b {
		goto d
	}
	if b == 16 {
		goto e
	}
	if b == 32 {
		goto f
	}
	if b != 64 {
		goto c
	}
f:
	s = Fn17741(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
a:
	return 0
b:
	k = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	m.T0[n].(func(*base.Module, i))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
e:
	D = Fn17746(m, l0, l1, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
c:
	Fn17745(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if b == 128 {
		goto g
	}
	if b == 256 {
		goto h
	}
	if b != 512 {
		goto c
	}
	w = Fn17742(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
h:
	A = Fn17744(m, l0, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return A
g:
	y = Fn17743(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
}
func Fn17742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, h, q, d, r, j, s, e, t, w, k, c, l, x, f i
	var y, n, z, A, g i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	b = l1
c:
	h = Fn17748(m, l0, b, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != h {
		b = h
		goto c
	}
	if b != l1 {
		goto d
	}
	d = Fn9012(m, 8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = s
	*I(p.Add(a, u(d))) = 10037816
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(j))+4)) = d
d:
	if b == l2 {
		g = b
		goto b
	}
	e = b
e:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if t != 124 {
		g = e
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+36))
	k = e + 1
	c = k
f:
	l = Fn17748(m, l0, c, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c != l {
		c = l
		goto f
	}
	if c != k {
		goto g
	}
	f = Fn9012(m, 8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+36))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = z
	*I(p.Add(a, u(f))) = 10037816
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(n))+4)) = f
g:
	Fn17749(m, l0, o, w)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != l2 {
		e = c
		goto e
	}
	g = c
b:
	return g
a:
	return 0
}
func Fn17748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, d, j, e, k, l, n, b i
	c = Fn17764(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != l1 {
		b = c
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = Fn17765(m, l0, l1, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == l1 {
		b = l1
		goto b
	}
	e = 1
	k = *I(p.Add(a, v(u(l0))+16))
	l = Fn17766(m, l0, d, l2, h, g+e, k+e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	return b
a:
	return 0
}
func Fn17764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, f, q, g, C, r, D, E, s, t, F, G, w, H, x, y i
	var d, K, L, k, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var e, Z, aa, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var h, an, z, ao, ap, aq, ar, as, at, au, av, aw, ax, c i
	var n, ay, o, az j
	_, _, _, _, _, _, _, _ = V, X, aj, al, aq, as, au, aw
	A = m.G0
	f = A - 48
	m.G0 = f
	if l1 == l2 {
		c = l1
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	switch q + -36 {
	case 0:
		goto f
	case 1, 2, 3:
		c = l1
		goto b
	case 4:
		goto g
	default:
	}
	switch q + -92 {
	case 0:
		goto h
	default:
		c = l1
	case 2:
		goto i
	}
b:
	m.G0 = f + 48
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	au = Fn17566(m, d+28)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn8423(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = k + 1
	goto b
k:
	aq = Fn17566(m, e+28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn8423(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = l + 1
	goto b
i:
	h = Fn9012(m, 12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = ao
	*I(p.Add(a, u(h))) = 10037992
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(z))+4)) = h
	ap = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))) = b(base.B2i32(ap&2032 == 1536))
	c = l1 + 1
	goto b
g:
	w = l1 + 1
	if w == l2 {
		c = l1
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if H != 63 {
		c = l1
		goto b
	}
	x = l1 + 2
	if x == l2 {
		c = l1
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if y == 33 {
		goto l
	}
	if y != 61 {
		c = l1
		goto b
	}
	d = Fn17736(m, f+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = n
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = L
	k = Fn17738(m, d, l1+3, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(d))+16))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn17768(m, l0, d, 0, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = R + O
	if k == l2 {
		goto m
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if S == 41 {
		goto j
	}
m:
	Fn17769(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto e
h:
	s = l1 + 1
	if s == l2 {
		c = l1
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if t == 66 {
		goto n
	}
	if t != 98 {
		c = l1
		goto b
	}
	Fn17767(m, l0, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l1 + 2
	goto b
f:
	g = Fn9012(m, 12)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = D
		*I(p.Add(a, u(g))) = 10038064
		*I(p.Add(a, v(u(l0))+36)) = g
		*I(p.Add(a, v(u(r))+4)) = g
		E = *I(p.Add(a, v(u(l0))+12))
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))) = b(base.B2i32(E&2032 == 1536))
		c = l1 + 1
		goto b
	}
a:
	return 0
n:
	Fn17767(m, l0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = l1 + 2
	goto b
l:
	e = Fn17736(m, f+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = o
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = aa
	l = Fn17738(m, e, l1+3, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	ac = *I(p.Add(a, v(u(e))+16))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn17768(m, l0, e, 1, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	af = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = af + ac
	if l == l2 {
		goto o
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if ag == 41 {
		goto k
	}
o:
	Fn17769(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	goto e
c:
	U = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	V = Fn17566(m, d+28)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn8423(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
d:
	ai = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aj = Fn17566(m, e+28)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn8423(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
}
func Fn17765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, c, n, g, o, q, r, s, t, d, h, w, x, y, e i
	var z, A, C, D, E, F, f, G, H, J, K, j, L, N, k, O i
	if l1 == l2 {
		k = l1
		goto e
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 62 < b {
		goto f
	}
	switch b + -40 {
	case 0:
		goto g
	default:
	case 2, 3:
		goto c
	case 6:
		goto h
	}
i:
	L = Fn17775(m, l0, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = L
e:
	return k
b:
	Fn17769(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = l1 + 1
	if d == l2 {
		goto b
	}
	h = l1 + 2
	if h == l2 {
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if w != 63 {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if x != 58 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = y + 1
	e = Fn17742(m, l0, l1+3, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == l2 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if A != 41 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = C + -1
	j = e
j:
	return j + 1
k:
	s = Fn17772(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
l:
	q = Fn17771(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
h:
	c = Fn9012(m, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = o
	*I(p.Add(a, u(c))) = 10038308
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(g))+4)) = c
	return l1 + 1
c:
	Fn17770(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	switch b + -91 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if b == 63 {
		goto c
	}
	if b != 123 {
		goto i
	}
	goto c
a:
	return 0
d:
	Fn17773(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = E + 1
	F = *I(p.Add(a, v(u(l0))+16))
	f = Fn17742(m, l0, d, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == l2 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if H != 41 {
		goto b
	}
	Fn17774(m, l0, F)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = K + -1
	j = f
	goto j
}
func Fn23991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aq, c, E, F, ar, G, H, K, L, y, g, as, N, z, O, P i
	var at, au, Q, o, av, aw, ax, R, S, T, A, V, ay, W, az, X i
	var h, q, r, f, Y, aA, aB, Z, aC, C, s, aD, aE, aF, aG, aH i
	var aI, d, aJ, aK, aL, aM, t, aN, aa, aO, aP, aQ, ab, aR, aS, D i
	var e, aT, aU, ac, aV, aW, aX, aY, aZ, a0, a1, ad, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ae, ba, k, bb, af, ag, bc, bd, be, ah, ai, bf i
	var bg, aj, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu i
	var bv, bw, bx, by, bz, ak, bA, bB, bC, bD, bE, bF, al, bG, bH, bI i
	var bJ, bK, bL, am, bM, bN, bO, bP, bQ, bR, bS, bT, l, w, bU, bV i
	var n, bW, bX, an, x, bY, ao, bZ i
	var ap, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca j
	_ = bE
	aq = m.G0
	c = aq - 496
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4)))
	if l4 != 0 {
		goto m
	}
	F = l1
n:
	*I(p.Add(a, v(u(l0))+1016)) = F
	ar = *I(p.Add(a, v(u(l0))+1012))
	if l4 != 0 {
		goto o
	}
	G = 2
p:
	H = l1 & 6
	if H != 0 {
		goto q
	}
	K = 0
r:
	if l1&1 != 0 {
		goto s
	}
	L = K
t:
	*I(p.Add(a, v(u(l0))+1012)) = L
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 912, 8)))
	g = *I(p.Add(a, v(u(y))+76))
	if l2 == 0 {
		goto u
	}
	b0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 468, 4))))
	*J(p.Add(a, v(u(y))+912)) = j(1)<<(uint(b0)%64) | ap
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4324, 4))) = 64038
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 493, 1))))
	N = 0
	*B(p.Add(a, v(u(g))+493)) = b(N)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if z == N {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4)))
	if O == P {
		A = 0
		goto v
	}
	at = *I(p.Add(a, u(l6)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 20, 4)))
	Q = 0
	o = O
w:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(at+au<<2+i(u(o)>>6)&67108860)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+o&255<<2)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 109, 1))))
	R = 1
	S = Q + (ax ^ R)
	T = o + R
	if P != T {
		Q = S
		o = T
		goto w
	}
	A = S << 2
v:
	if A == 0 {
		goto f
	}
	base.MemoryFill(m, z, i(0), A)
f:
	V = 0
	if l5 == V {
		W = V
		goto x
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	W = ay
x:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4)))
	X = *I(p.Add(a, v(u(l6))+4))
	h = X
	q = z
	r = az
	f = W
	Y = X
y:
	if h == r {
		goto z
	}
	aA = *I(p.Add(a, u(l6)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 20, 4)))
	Z = 2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA+aB<<(uint(Z)%32)+i(u(h)>>6)&67108860)), 0, 4)))
	C = aC + h&255<<(uint(Z)%32)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 103, 1))))
	if aD != 0 {
		d = s
		goto A
	}
	aE = *I(p.Add(a, u(s)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 44, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, s, l0, C)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto b
	}
	aI = *I(p.Add(a, u(C)))
	d = aI
A:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 544, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i) i)(m, d, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto b
	}
	t = 0
	if q == t {
		aa = t
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = d
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	*I(p.Add(a, v(u(d))+92)) = aN + 1
	aa = q + 4
B:
	if l5 == 0 {
		D = f
		e = t
		goto g
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	if f == aO {
		D = f
		e = t
		goto g
	}
	aP = *I(p.Add(a, u(l5)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ab = 2
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aP+aQ<<(uint(ab)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+f&255<<(uint(ab)%32))), 0, 4)))
	D = f + 1
	e = aS
g:
	if l4 == 0 {
		goto C
	}
	aT = *I(p.Add(a, u(d)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 556, 4)))
	ac = m.T0[aU].(func(*base.Module, i) i)(m, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ac != 0 {
		goto D
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aW
	Fn52178(m, 1348, 0, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+1016)) = E
	m.G0 = c + 496
	return base.B2i32(h != r)
m:
	F = 0
	goto n
o:
	G = 0
	goto p
q:
	K = G
	goto r
s:
	L = 1
	goto t
E:
	bY = i(*B(p.Add(a, v(u(c))+108)))
	if bY != 1 {
		goto b
	}
	ao = 0
	*I(p.Add(a, v(u(c))+104)) = ao
	*B(p.Add(a, v(u(c))+108)) = b(ao)
	bZ = *I(p.Add(a, v(u(c))+92))
	Fn9058(m, bZ)
	a = m.M
	goto b
F:
	ca = *J(p.Add(a, v(u(g))+240))
	*J(p.Add(a, v(u(g))+240)) = ca | b8
	l = *I(p.Add(a, v(u(l6))+8))
	w = *I(p.Add(a, v(u(l6))+4))
	if r-Y == l-w {
		x = h
		goto d
	}
	if l == w {
		x = l
		goto d
	}
	bU = *I(p.Add(a, u(l6)))
	bV = *I(p.Add(a, v(u(l6))+20))
	n = w
G:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bU+bV<<2+i(u(n)>>6)&67108860)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW+n&255<<2)), 0, 4)))
	if bX == d {
		x = n
		goto d
	}
	an = n + 1
	if l != an {
		n = an
		goto G
	}
	x = l
d:
	h = x + 1
	q = aa
	r = l
	f = D
	Y = w
	goto y
a:
	bT = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4))) = E
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	return 0
c:
	if l3 == 0 {
		goto h
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if al&4 == 0 {
		am = al
		goto H
	}
	bG = *I(p.Add(a, u(d)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 116, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, d)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 3 {
		goto i
	}
	bK = i(*B(p.Add(a, v(u(d))+108)))
	if bK != 0 {
		goto i
	}
	bL = i(*B(p.Add(a, v(u(d))+111)))
	am = bL
H:
	if am&8 == 0 {
		goto h
	}
i:
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = b6
	bM = *I(p.Add(a, u(d)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 228, 4)))
	b7 = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+24)) = b7
	bO = m.T0[bN].(func(*base.Module, i, i, i, i) i)(m, d, l0, c+24, l6)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto b
	}
h:
	bQ = *I(p.Add(a, u(d)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 188, 4)))
	b8 = m.T0[bR].(func(*base.Module, i) j)(m, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto F
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 8589934592
	*J(p.Add(a, v(u(c))+92)) = 4294967668
	bC = *I(p.Add(a, u(d)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 300, 4)))
	b5 = *J(p.Add(a, v(u(c))+92))
	*J(p.Add(a, v(u(c))+32)) = b5
	bE = m.T0[bD].(func(*base.Module, i, i, i, i) i)(m, d, c+32, 2, c+112)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
I:
	*I(p.Add(a, v(u(l0))+1016)) = aj
	if bj != 0 {
		goto b
	}
	goto j
C:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	if bn != 243 {
		goto c
	}
	if e == 0 {
		goto J
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 8))) = b4
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(e+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+132)), 0, 4))) = bo
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = bp
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 107, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))) = b(bq)
	br = *I(p.Add(a, v(u(e))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = br
	bs = *I(p.Add(a, u(d)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 56, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i, i) i)(m, d, l0, c+112)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto c
	}
	goto b
z:
	*B(p.Add(a, v(u(g))+493)) = b(as)
	*I(p.Add(a, v(u(l0))+1012)) = ar
	bm = *I(p.Add(a, v(u(l0))+1024))
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 912, 8))) = ap
	goto b
D:
	aY = *I(p.Add(a, u(d)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 116, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 21 {
		goto K
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(ad)
	*I(p.Add(a, v(u(c))+104)) = 384
	*I(p.Add(a, v(u(c))+100)) = 15060140
	*I(p.Add(a, v(u(c))+96)) = ad
	*I(p.Add(a, v(u(c))+92)) = c + 112
	a2 = *I(p.Add(a, u(d)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 220, 4)))
	m.T0[a3].(func(*base.Module, i, i, i, i))(m, d, l0, c+92, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	a5 = Fn9694(m, c+92)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+16)) = a5
	Fn52178(m, 4048, 0, c+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto e
	}
	goto E
K:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 152, 4)))
	if l1&4 == 0 {
		goto k
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 488, 1))))
	if bb != 0 {
		goto k
	}
	af = *I(p.Add(a, v(u(k))+192))
	if af != 0 {
		goto L
	}
	ag = k
M:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 917530
	*I(p.Add(a, v(u(c))+64)) = bc
	Fn52178(m, 1288, 0, c+64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
e:
	a8 = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))))
	if a9 != 1 {
		goto N
	}
	ae = 0
	*I(p.Add(a, v(u(c))+104)) = ae
	*B(p.Add(a, v(u(c))+108)) = b(ae)
	ba = *I(p.Add(a, v(u(c))+92))
	Fn9058(m, ba)
	a = m.M
N:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
k:
	if l1&2 == 0 {
		goto l
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 489, 1))))
	if be != 0 {
		goto l
	}
	ah = *I(p.Add(a, v(u(k))+192))
	if ah != 0 {
		goto O
	}
	ai = k
P:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 771508
	*I(p.Add(a, v(u(c))+48)) = bf
	Fn52178(m, 1471, 0, c+48)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
L:
	ag = af
	goto M
l:
	if H == 0 {
		goto j
	}
	aj = *I(p.Add(a, v(u(l0))+1016))
	*I(p.Add(a, v(u(l0))+1016)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 4294967680
	bh = *I(p.Add(a, u(d)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 300, 4)))
	b2 = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+40)) = b2
	bj = m.T0[bi].(func(*base.Module, i, i, i, i) i)(m, d, c+40, 1, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto Q
	}
	goto I
O:
	ai = ah
	goto P
Q:
	bl = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4))) = aj
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
J:
	bw = *I(p.Add(a, u(d)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 104, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ak = 0
	bA = Fn9863(m, d, l0, by, ak, ak)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var cy, c, z, aS, cz, aT, aU, cA, cB, cC, k, A, cD, cE, aV, cF i
	var aW, cG, cH, cI, cJ, cK, l, C, aX, D, cL, E, F, cM, cN, aY i
	var aZ, cO, cP, a0, cQ, cR, cS, a1, a2, cT, cU, cV, n, G, a3, K i
	var cW, L, N, cX, cY, a4, a5, cZ, c0, a6, c1, c2, c3, a7, c4, c5 i
	var O, P, a8, Q, c6, R, S, c7, c8, a9, ba, c9, da, bb, db, dc i
	var dd, bc, de, df, dg, dh, T, bd, be, di, g, U, dj, bf, dk, dl i
	var dm, dn, bg, do, bh, dp, dq, bi, dr, ds, dt, du, dv, o, V, bj i
	var W, dw, X, Y, dx, dy, bk, bl, dz, dA, bm, dB, dC, dD, bn, bo i
	var dE, dF, dG, q, Z, bp, aa, dH, ab, ac, dI, dJ, bq, br, dK, dL i
	var bs, dM, dN, dO, bt, dP, dQ, ad, ae, bu, af, dR, ag, ah, dS, dT i
	var bv, bw, dU, dV, bx, dW, dX, dY, by, dZ, d0, d1, d2, d3, d4, d5 i
	var d6, d7, ai, aj, bz, ak, d8, al, am, d9, ea, bA, bB, eb, ec, bC i
	var ed, ee, ef, bD, eg, eh, bE, ei, ej, bF, bG, an, ek, el, bH, bI i
	var ao, r, ap, em, en, bJ, eo, bK, bL, bM, ep, eq, er, es, et, eu i
	var ev, aq, ar, as, bN, ew, bO, ex, ey, bP, bQ, bR, at, ez, bS, eA i
	var eB, eC, eD, eE, bT, eF, au, av, bU, bV, eG, eH, eI, eJ, eK, s i
	var aw, bW, ax, eL, ay, az, eM, eN, bX, bY, eO, eP, bZ, eQ, eR, eS i
	var b0, b1, eT, eU, eV, t, aA, b2, aB, eW, aC, aD, eX, eY, b3, b4 i
	var eZ, e0, b5, e1, e2, e3, b6, e4, e5, aE, aF, b7, aG, e6, aH, aI i
	var e7, e8, b8, b9, e9, fa, ca, fb, fc, fd, cb, fe, ff, aJ, h, w i
	var d, fg, fh, cc, cd, fi, fj, fk, e, ce, fl, fm, fn, aK, cf, fo i
	var cg, fp, aL, aM, fq, fr, ch, fs, ci, ft, fu, cj, fv, fw, fx, fy i
	var fz, aN, ck, f, fA, fB, cl, fC, fD, fE, x, fF, fG, cm, fH, cn i
	var fI, fJ, aO, aP, aQ, co, fK, cp, cq, cr, cs, ct, aR, fL, cu, y i
	var cv, cw, cx j
	_ = cG
	cy = m.G0
	c = cy - 32
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 216, 4)))
	if z == 0 {
		goto l
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(z+l5<<3+8)), 0, 4)))
	if aS == 0 {
		goto l
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 48, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if aU == 0 {
		goto C
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4)))
	cB = *I(p.Add(a, v(u(l0))+1024))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 4, 4)))
	k = aU
	A = aT + 4
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4))) = cA
	cD = 1
	*B(p.Add(a, v(u(k))+16)) = b(cD)
	if cC == 30 {
		goto E
	}
	cE = 0
	*B(p.Add(a, v(u(k))+17)) = b(cE)
E:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if aV != 0 {
		k = aV
		A = A + 4
		goto D
	}
C:
	if l5 != 0 {
		goto m
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 4, 4)))
	if u(aW+-40) < 2 {
		goto F
	}
	if 1 < u(aW+-5) {
		goto m
	}
F:
	cv = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = cv
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = cv
	cG = Fn52159(m, c+8, 0, l6)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if cI != 1 {
		goto G
	}
	cJ = *I(p.Add(a, v(u(l4))+4))
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 16, 1))))
	if cK&2 == 0 {
		goto H
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	C = *I(p.Add(a, v(u(l4))+340))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if u(D) <= u(aX) {
		goto n
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = aX
	F = cL
I:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if cM&(cN^-1) == 0 {
		goto J
	}
	a1 = 0
K:
	if a1 == 0 {
		goto L
	}
H:
	a2 = Fn27429(m, l4)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(a2)
	if a2 == 0 {
		goto c
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	n = cU
M:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if u(K) <= u(a3) {
		goto o
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	L = a3
	N = cW
N:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if cX&cY == 0 {
		goto O
	}
	a7 = 1
P:
	if a7 == 0 {
		goto c
	}
	c4 = Fn25104(m, l1, l4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		goto c
	}
p:
	cn = *I(p.Add(a, v(u(c))+8))
	if cn == 0 {
		goto b
	}
	Fn9058(m, cn)
	a = m.M
b:
	fI = *I(p.Add(a, v(u(l4))+216))
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(fI)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(fJ)), 48, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if aP != 0 {
		goto Q
	}
d:
	y = 1
h:
	m.G0 = c + 32
	return y
q:
	ct = cq
	aR = cs + 4
R:
	fL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 17, 1))) = b(fL)
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if cu != 0 {
		ct = cu
		aR = aR + 4
		goto R
	}
	y = cr
	goto h
Q:
	aQ = aO + 4
	co = aP
S:
	fK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(co)), 16, 1))) = b(fK)
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if cp != 0 {
		aQ = aQ + 4
		co = cp
		goto S
	}
	cq = aP
	cr = 1
	cs = aO
	goto q
l:
	bV = 0
	eG = Fn23996(m, l0, l4, l2, l3, bV, bV, l7)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG != 0 {
		goto d
	}
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if eI != 1 {
		goto T
	}
	eJ = *I(p.Add(a, v(u(l4))+4))
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(eJ)), 16, 1))))
	if eK&2 == 0 {
		goto U
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	aw = *I(p.Add(a, v(u(l4))+340))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if u(ax) <= u(bW) {
		goto r
	}
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ay = bW
	az = eL
V:
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if eM&(eN^-1) == 0 {
		goto W
	}
	b0 = 0
X:
	if b0 == 0 {
		goto Y
	}
U:
	b1 = Fn27429(m, l4)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(b1)
	if b1 == 0 {
		goto e
	}
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	t = eU
Z:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	if u(aB) <= u(b2) {
		goto s
	}
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aC = b2
	aD = eW
aa:
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if eX&eY == 0 {
		goto ab
	}
	b6 = 1
ac:
	if b6 == 0 {
		goto e
	}
	e4 = Fn25104(m, l1, l4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 != 0 {
		goto d
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	aJ = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	cw = 32
	cx = base.I64_extend_i32_u(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 8))) = base.I64_extend_i32_u(w)<<(uint(cw)%64) | cx
	d = *I(p.Add(a, v(u(h))+4))
	*J(p.Add(a, u(aJ))) = base.I64_extend_i32_u(d)<<(uint(cw)%64) | cx
	if d == w {
		goto t
	}
	fg = *I(p.Add(a, u(h)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	cc = 2
	cd = fg + fh<<(uint(cc)%32)
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(cd+i(u(d)>>6)&67108860)), 0, 4)))
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(fi+d&255<<(uint(cc)%32))), 0, 4)))
	fk = i(*B(p.Add(a, base.MemoryEA(m, v(u(fj)), 109, 1))))
	if fk != 1 {
		aK = d
		goto i
	}
	e = d + 1
ad:
	if w == e {
		goto ae
	}
	ce = 1
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(cd+i(u(e)>>6)&67108860)), 0, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl+e&255<<2)), 0, 4)))
	fn = i(*B(p.Add(a, base.MemoryEA(m, v(u(fm)), 109, 1))))
	if fn != ce {
		goto af
	}
	e = e + ce
	goto ad
f:
	ei = *I(p.Add(a, v(u(l4))+176))
	if ei == 0 {
		goto j
	}
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	bF = aS
ag:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	if an == 0 {
		goto j
	}
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 176, 1))))
	if ek != 0 {
		goto j
	}
	el = *I(p.Add(a, v(u(an))+172))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 1256, 4)))
	if bH == 0 {
		goto ah
	}
	bI = bH
ai:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	if ao == 0 {
		goto aj
	}
	r = ao
ak:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 228, 4)))
	if ap == -1 {
		goto u
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 4)))
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(em+i(u(ap)>>3))), 0, 1))))
	if i(u(en)>>(uint(ap&7)%32))&1 == 0 {
		goto u
	}
	bJ = 1
	eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 244, 1))))
	if eo != bJ {
		bM = bJ
		goto al
	}
u:
	bK = *I(p.Add(a, v(u(r))+220))
	if bK != 0 {
		r = bK
		goto ak
	}
aj:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 224, 4)))
	if bL != 0 {
		bI = bL
		goto ai
	}
ah:
	bM = 0
al:
	if bM == 0 {
		bF = bG
		goto ag
	}
	Fn28205(m, l4)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *I(p.Add(a, v(u(l4))+344))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 364, 4)))
	es = Fn28182(m, l4, eq, 0, er)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *I(p.Add(a, v(u(l4))+216))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ev)), 48, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if ar == 0 {
		goto am
	}
	as = aq + 4
	bN = ar
an:
	ew = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 16, 1))) = b(ew)
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if bO != 0 {
		as = as + 4
		bN = bO
		goto an
	}
am:
	if es == 0 {
		goto k
	}
	au = ar
	av = 1
	bU = aq
ao:
	if au == 0 {
		y = av
		goto h
	}
	cq = au
	cr = av
	cs = bU
	goto q
m:
	bi = 0
	dr = Fn23996(m, l0, l4, l2, l3, bi, bi, l7)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 0 {
		goto b
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if dt != 1 {
		goto ap
	}
	du = *I(p.Add(a, v(u(l4))+4))
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(du)), 16, 1))))
	if dv&2 == 0 {
		goto aq
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	V = *I(p.Add(a, v(u(l4))+340))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if u(W) <= u(bj) {
		goto v
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = bj
	Y = dw
ar:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if dx&(dy^-1) == 0 {
		goto as
	}
	bn = 0
at:
	if bn == 0 {
		goto au
	}
aq:
	bo = Fn27429(m, l4)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(bo)
	if bo == 0 {
		goto g
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	q = dF
av:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	if u(aa) <= u(bp) {
		goto w
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ab = bp
	ac = dH
aw:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if dI&dJ == 0 {
		goto ax
	}
	bt = 1
ay:
	if bt == 0 {
		goto g
	}
	dP = Fn25104(m, l1, l4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto b
	}
g:
	d1 = *I(p.Add(a, v(u(l4))+216))
	d2 = Fn28270(m, d1, l0, l5, 0, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		goto b
	}
	d4 = *I(p.Add(a, v(u(l1))+4))
	if d4 != 1 {
		goto f
	}
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))))
	if d5 != 0 {
		goto f
	}
	d6 = *I(p.Add(a, v(u(l4))+4))
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d6)), 16, 1))))
	if d7&2 == 0 {
		goto az
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	aj = *I(p.Add(a, v(u(l4))+340))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	if u(ak) <= u(bz) {
		goto x
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = bz
	am = d8
aA:
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if d9&(ea^-1) == 0 {
		goto aB
	}
	bD = 0
aC:
	if bD == 0 {
		bE = 1
		goto aD
	}
az:
	eg = Fn27429(m, l4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bE = eg
aD:
	*B(p.Add(a, u(l8))) = b(bE)
	goto f
a:
	return 0
c:
	dg = Fn23996(m, l0, l4, l2, l3, 0, c+8, l7)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto p
	}
	T = *I(p.Add(a, v(u(c))+8))
	bd = *I(p.Add(a, v(u(l4))+48))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if be == 0 {
		goto aE
	}
	di = m.G1
	g = be
	U = bd + 4
aF:
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 101, 1))))
	if dj&16 == 0 {
		goto y
	}
	bf = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 2))))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+i(u(bf)>>3))), 0, 1))))
	if i(u(dk)>>(uint(bf&7)%32))&1 != 0 {
		goto y
	}
	dl = 1
	*B(p.Add(a, v(u(g))+17)) = b(dl)
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(di+384)), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 6244, 4)))
	*I(p.Add(a, v(u(g))+20)) = dn
y:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if bg != 0 {
		g = bg
		U = U + 4
		goto aF
	}
aE:
	do = *I(p.Add(a, v(u(l4))+216))
	bh = 0
	dp = Fn28270(m, do, l0, bh, bh, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if T == 0 {
		goto aG
	}
	Fn9058(m, T)
	a = m.M
aG:
	if dp == 0 {
		goto f
	}
	goto b
G:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	if u(Q) <= u(a8) {
		goto z
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = a8
	S = c6
aH:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if c7&c8 == 0 {
		goto aI
	}
	bc = 1
aJ:
	if bc == 0 {
		goto c
	}
	de = Fn25104(m, l1, l4)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		goto p
	}
	goto c
L:
	cV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(cV)
	n = l
	goto M
n:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	cP = *I(p.Add(a, v(u(l))+8))
	a0 = -1
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	a1 = base.B2i32(cO&(cP^a0)&(cQ|(cS^a0)) == 0)
	goto K
J:
	aY = 4
	aZ = E + aY
	if u(aZ) < u(D) {
		E = aZ
		F = F + aY
		goto I
	}
	goto n
o:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	c0 = *I(p.Add(a, v(u(G))+8))
	a6 = -1
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 4)))
	c3 = *I(p.Add(a, v(u(n))+8))
	a7 = base.B2i32(cZ&(c0^a6)&c2&(c3^a6) != 0)
	goto P
O:
	a4 = 4
	a5 = L + a4
	if u(a5) < u(K) {
		L = a5
		N = N + a4
		goto N
	}
	goto o
z:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	da = *I(p.Add(a, v(u(O))+8))
	bb = -1
	db = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 4)))
	dd = *I(p.Add(a, v(u(P))+8))
	bc = base.B2i32(c9&(da^bb)&dc&(dd^bb) != 0)
	goto aJ
aI:
	a9 = 4
	ba = R + a9
	if u(ba) < u(Q) {
		R = ba
		S = S + a9
		goto aH
	}
	goto z
ap:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	if u(af) <= u(bu) {
		goto A
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ag = bu
	ah = dR
aK:
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if dS&dT == 0 {
		goto aL
	}
	by = 1
aM:
	if by == 0 {
		goto g
	}
	dZ = Fn25104(m, l1, l4)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto b
	}
	goto g
au:
	dG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(dG)
	q = o
	goto av
v:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	dA = *I(p.Add(a, v(u(o))+8))
	bm = -1
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4)))
	bn = base.B2i32(dz&(dA^bm)&(dB|(dD^bm)) == 0)
	goto at
as:
	bk = 4
	bl = X + bk
	if u(bl) < u(W) {
		X = bl
		Y = Y + bk
		goto ar
	}
	goto v
w:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	dL = *I(p.Add(a, v(u(Z))+8))
	bs = -1
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4)))
	dO = *I(p.Add(a, v(u(q))+8))
	bt = base.B2i32(dK&(dL^bs)&dN&(dO^bs) != 0)
	goto ay
ax:
	bq = 4
	br = ab + bq
	if u(br) < u(aa) {
		ab = br
		ac = ac + bq
		goto aw
	}
	goto w
A:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	dV = *I(p.Add(a, v(u(ad))+8))
	bx = -1
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 0, 4)))
	dY = *I(p.Add(a, v(u(ae))+8))
	by = base.B2i32(dU&(dV^bx)&dX&(dY^bx) != 0)
	goto aM
aL:
	bv = 4
	bw = ag + bv
	if u(bw) < u(af) {
		ag = bw
		ah = ah + bv
		goto aK
	}
	goto A
x:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ec = *I(p.Add(a, v(u(ai))+8))
	bC = -1
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 4)))
	bD = base.B2i32(eb&(ec^bC)&(ed|(ef^bC)) == 0)
	goto aC
aB:
	bA = 4
	bB = al + bA
	if u(bB) < u(ak) {
		al = bB
		am = am + bA
		goto aA
	}
	goto x
k:
	eA = *I(p.Add(a, v(u(l4))+48))
	eB = Fn24000(m, l0, eA)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *I(p.Add(a, v(u(l4))+216))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 4, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 48, 4)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	au = eF
	av = eB
	bU = bT
	goto ao
j:
	ex = *I(p.Add(a, v(u(l4))+216))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 4, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 48, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	if bQ == 0 {
		goto k
	}
	bR = bQ
	at = bP + 4
aN:
	ez = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 16, 1))) = b(ez)
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if bS != 0 {
		bR = bS
		at = at + 4
		goto aN
	}
	goto k
T:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 344, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	if u(aG) <= u(b7) {
		goto B
	}
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = b7
	aI = e6
aO:
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if e7&e8 == 0 {
		goto aP
	}
	cb = 1
aQ:
	if cb == 0 {
		goto e
	}
	fe = Fn25104(m, l1, l4)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe != 0 {
		goto d
	}
	goto e
Y:
	eV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(eV)
	t = s
	goto Z
r:
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	eP = *I(p.Add(a, v(u(s))+8))
	bZ = -1
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 0, 4)))
	b0 = base.B2i32(eO&(eP^bZ)&(eQ|(eS^bZ)) == 0)
	goto X
W:
	bX = 4
	bY = ay + bX
	if u(bY) < u(ax) {
		ay = bY
		az = az + bX
		goto V
	}
	goto r
s:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	e0 = *I(p.Add(a, v(u(aA))+8))
	b5 = -1
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 0, 4)))
	e3 = *I(p.Add(a, v(u(t))+8))
	b6 = base.B2i32(eZ&(e0^b5)&e2&(e3^b5) != 0)
	goto ac
ab:
	b3 = 4
	b4 = aC + b3
	if u(b4) < u(aB) {
		aC = b4
		aD = aD + b3
		goto aa
	}
	goto s
B:
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	fa = *I(p.Add(a, v(u(aE))+8))
	ca = -1
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 4)))
	fd = *I(p.Add(a, v(u(aF))+8))
	cb = base.B2i32(e9&(fa^ca)&fc&(fd^ca) != 0)
	goto aQ
aP:
	b8 = 4
	b9 = aH + b8
	if u(b9) < u(aG) {
		aH = b9
		aI = aI + b8
		goto aO
	}
	goto B
aR:
	cf = *I(p.Add(a, v(u(c))+12))
	fo = *I(p.Add(a, v(u(c))+28))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(fo)), 8, 4)))
	if cf == cg {
		goto aS
	}
	fp = *I(p.Add(a, v(u(c))+8))
	aL = cf
	aM = fp
aT:
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	ch = 2
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(fq+fr<<(uint(ch)%32)+i(u(aL)>>6)&67108860)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(fs+aL&255<<(uint(ch)%32))), 0, 4)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(ft)), 556, 4)))
	cj = m.T0[fu].(func(*base.Module, i) i)(m, ci)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if cj == 0 {
		goto aU
	}
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 156, 4)))
	fx = Fn10632(m, fw, 1048)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx != 0 {
		goto aV
	}
aU:
	fz = *I(p.Add(a, v(u(c))+12))
	aN = *I(p.Add(a, v(u(c))+8))
	ck = *I(p.Add(a, v(u(c))+20))
	f = fz + 1
aW:
	if ck == f {
		x = ck
		goto aX
	}
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	cl = 2
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(fA+fB<<(uint(cl)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(fC+f&255<<(uint(cl)%32))), 0, 4)))
	fE = i(*B(p.Add(a, base.MemoryEA(m, v(u(fD)), 109, 1))))
	if fE != 0 {
		f = f + 1
		goto aW
	}
	x = f + 0
aX:
	*I(p.Add(a, v(u(c))+12)) = x
	if x != cg {
		aL = x
		aM = aN
		goto aT
	}
aS:
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(fF)), 72, 4)))
	y = base.B2i32(fG == 3)
	goto h
t:
	goto aR
i:
	*I(p.Add(a, v(u(aJ))+4)) = aK
	goto t
af:
	aK = e + 0
	goto i
ae:
	aK = w
	goto i
aV:
	cm = 0
	Fn52178(m, 1105, cm, cm)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aw, ax, g, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, f, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, r, S, bc i
	var bd, be, bf, t, bg, E, bh, bi, bj, bk, bl, bm, T, bn, bo, U i
	var bp, V, bq, W, br, bs, z, bt, X, bu, Y, bv, bw, s, bx, by i
	var bz, Z, A, C, bA, bB, aa, bC, bD, ab, bE, ac, bF, bG, bH, bI i
	var D, bJ, bK, bL, bM, bN, bO, bP, bQ, F, bR, bS, bT, bU, bV, bW i
	var bX, bY, k, l, G, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 i
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ad, ck, cl, K, cm, ae i
	var af, cn, c, co, n, ag, L, ah, ai, aj, cp, cq, cr, cs, N, ct i
	var cu, cv, cw, o, cx, cy, cz, cA, w, ak, x, O, al, cB, P, y i
	var am, cC, cD, an, Q, cE, cF, cG, cH, cI, cJ, ao, ap, cK, aq, cL i
	var cM, R, ar, cN, as, cO, cP, cQ, cR, cS, at, au, cT, cU, cV, cW i
	var cX, cY, d i
	var cZ, c0, c1, c2, av, q, c3 j
	aw = 0
	ax = m.G0
	g = ax - 32
	m.G0 = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(aw)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 116, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 13 {
		e = l1
		goto i
	}
	aC = *I(p.Add(a, u(l1)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 664, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 1 {
		e = l1
		goto i
	}
	aG = *I(p.Add(a, u(l1)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 188, 4)))
	cZ = m.T0[aH].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if cZ&4611686018427387904 != 0 {
		goto e
	}
	aJ = *I(p.Add(a, u(l1)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 280, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = aL
i:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 116, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 13 {
		f = l2
		goto j
	}
	aR = *I(p.Add(a, u(l2)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 664, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 1 {
		f = l2
		goto j
	}
	aV = *I(p.Add(a, u(l2)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 188, 4)))
	c0 = m.T0[aW].(func(*base.Module, i) j)(m, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c0&4611686018427387904 != 0 {
		goto e
	}
	aY = *I(p.Add(a, u(l2)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 280, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = a0
j:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 116, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 1 {
		goto f
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 116, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 1 {
		goto f
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if ba != 0 {
		goto f
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 148, 4)))
	if bb != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 104, 4)))
	be = m.T0[bd].(func(*base.Module, i, i) i)(m, r, S)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto e
	}
	t = Fn25717(m, l4, e, g+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	E = Fn25717(m, l4, f, g+31)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, u(r)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 100, 4)))
	bk = m.T0[bj].(func(*base.Module, i, i) i)(m, r, S)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto m
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if bm != 0 {
		goto n
	}
	T = 1
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 1688, 1))))
	if bo != T {
		D = T
		goto g
	}
n:
	D = base.B2i32(t != 0)
g:
	*B(p.Add(a, u(l5))) = b(D)
e:
	d = 0
b:
	m.G0 = g + 32
	return d
c:
	d = 1
	goto b
a:
	return 0
f:
	bJ = *I(p.Add(a, u(e)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 116, 4)))
	bL = m.T0[bK].(func(*base.Module, i) i)(m, e)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 1 {
		goto k
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 148, 4)))
	if bN != 0 {
		goto k
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 188, 4)))
	c1 = m.T0[bP].(func(*base.Module, i) j)(m, f)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if c1&-2305843009213693953 == 0 {
		k = e
		l = f
		goto o
	}
k:
	F = 0
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 116, 4)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, f)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 1 {
		d = F
		goto b
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 148, 4)))
	if bV != 0 {
		d = F
		goto b
	}
	bW = *I(p.Add(a, u(e)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 188, 4)))
	c2 = m.T0[bX].(func(*base.Module, i) j)(m, e)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if c2&-2305843009213693953 != 0 {
		d = F
		goto b
	}
	k = f
	l = e
o:
	G = 0
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 76, 4)))
	b1 = Fn25698(m, l, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		d = G
		goto b
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	av = 4294967660
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = av
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 300, 4)))
	*J(p.Add(a, v(u(g))+8)) = av
	b6 = m.T0[b5].(func(*base.Module, i, i, i, i) i)(m, l, g+8, 2, b3)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		d = G
		goto b
	}
	b8 = *I(p.Add(a, u(k)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 84, 4)))
	ca = m.T0[b9].(func(*base.Module, i) i)(m, k)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *I(p.Add(a, u(l)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 84, 4)))
	ce = m.T0[cd].(func(*base.Module, i) i)(m, l)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ca != ce {
		d = G
		goto b
	}
	cg = *I(p.Add(a, u(k)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 84, 4)))
	ci = m.T0[ch].(func(*base.Module, i) i)(m, k)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto d
	}
	ad = *I(p.Add(a, v(u(k))+156))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 308, 4)))
	K = m.T0[cl].(func(*base.Module, i) i)(m, ad)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if l3 != 0 {
		N = l3
		goto p
	}
	ae = 1
	af = Fn9798(m, 296)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if af == 0 {
		d = ae
		goto b
	}
	c = Fn10571(m, af, e, f)
	a = m.M
	co = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(co)
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(n)
	*B(p.Add(a, v(u(c))+104)) = b(n)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	ag = 1
	*I(p.Add(a, v(u(c))+80)) = ag
	*I(p.Add(a, u(c))) = 9758276
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(n)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = q
	*B(p.Add(a, v(u(c))+272)) = b(n)
	*I(p.Add(a, v(u(c))+268)) = n
	L = 15060140
	*I(p.Add(a, v(u(c))+264)) = L
	*J(p.Add(a, v(u(c))+256)) = q
	*B(p.Add(a, v(u(c))+252)) = b(n)
	*I(p.Add(a, v(u(c))+248)) = n
	*I(p.Add(a, v(u(c))+244)) = L
	*J(p.Add(a, v(u(c))+236)) = q
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = L
	*I(p.Add(a, v(u(c))+220)) = n
	*B(p.Add(a, v(u(c))+216)) = b(ag)
	ah = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = q
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = q
	*I(p.Add(a, v(u(c))+172)) = ah + 4
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = ai
	*I(p.Add(a, v(u(c))+136)) = ai
	*I(p.Add(a, u(c))) = 9757524
	aj = *I(p.Add(a, v(u(c))+116))
	cp = i(*B(p.Add(a, v(u(c))+105)))
	cq = Fn9831(m, c+168, c, aj, aj+4, cp)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		d = ae
		goto b
	}
	cs = 1
	*B(p.Add(a, v(u(c))+103)) = b(cs)
	N = c
p:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 292, 4)))
	cv = m.T0[cu].(func(*base.Module, i) i)(m, N)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if K != cv {
		d = 0
		goto b
	}
	o = 0
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 44, 4)))
	cz = m.T0[cy].(func(*base.Module, i, i, i) i)(m, K, o, o)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		d = o
		goto b
	}
	w = i(*B(p.Add(a, v(u(k))+98)))
	ak = 245
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
	if base.B2i32(w == ak) == base.B2i32(x != ak) {
		d = o
		goto b
	}
	if 19 < u(x) {
		goto d
	}
	if i(1)<<(uint(x)%32)&949376 == 0 {
		goto d
	}
	if 19 < u(w) {
		d = o
		goto b
	}
	if i(1)<<(uint(w)%32)&949376 == 0 {
		d = o
		goto b
	}
	if 18 < u(x) {
		goto d
	}
	if i(1)<<(uint(x)%32)&414848 == 0 {
		goto d
	}
	if 18 < u(w) {
		d = o
		goto b
	}
	if i(1)<<(uint(w)%32)&414848 == 0 {
		d = o
		goto b
	}
d:
	O = l4
	al = 0
q:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	P = cB
r:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if y == 0 {
		goto s
	}
	am = *I(p.Add(a, v(u(k))+156))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 168, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	an = y + 164
t:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if Q == cD {
		goto u
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 156, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 100, 4)))
	cI = m.T0[cH].(func(*base.Module, i, i) i)(m, am, cF)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		an = Q
		goto t
	}
	ao = 1
	if al&ao == 0 {
		R = y
		goto v
	}
	ap = Fn9798(m, 320)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if ap == 0 {
		d = ao
		goto b
	}
	aq = Fn10134(m, ap, y)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn25747(m, l4+8, aq)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	R = aq
v:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 176, 4)))
	if ar == 0 {
		goto w
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	*I(p.Add(a, v(u(g))+16)) = cN
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8))) = c3
	as = 0
	cO = Fn13115(m, g+16, ar+44, 7)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		d = as
		goto b
	}
	cQ = *I(p.Add(a, v(u(g))+20))
	if cQ == 1 {
		d = as
		goto b
	}
w:
	cR = Fn10137(m, R, l0, l, k)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 0 {
		goto c
	}
l:
	cX = 1
	*B(p.Add(a, u(l5))) = b(cX)
	goto e
m:
	if t == 0 {
		goto x
	}
	if t == E {
		D = 1
		goto g
	}
x:
	U = 1
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if bp != U {
		z = t
		goto y
	}
	V = Fn9798(m, 320)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if V == 0 {
		d = U
		goto b
	}
	W = Fn10134(m, V, t)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn25747(m, l4+8, W)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	z = W
y:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 31, 1))))
	if bt != 1 {
		s = E
		goto z
	}
	X = Fn9798(m, 320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if X == 0 {
		goto c
	}
	Y = Fn10134(m, X, E)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn25747(m, l4+8, Y)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	s = Y
z:
	if z == 0 {
		goto A
	}
	if s != 0 {
		goto B
	}
	Fn10138(m, z, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
h:
	D = 1
	goto g
A:
	if s == 0 {
		goto C
	}
	Fn10138(m, s, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto h
B:
	by = Fn10139(m, z, l0, s)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto c
	}
	Z = l4 + 8
	A = Z
D:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if bA != s {
		A = C
		goto D
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	aa = bB + -1
	*I(p.Add(a, v(u(l4))+16)) = aa
	bC = *I(p.Add(a, u(C)))
	if aa == 0 {
		ab = Z
		goto E
	}
	bD = *I(p.Add(a, v(u(l4))+12))
	if bD != C {
		goto F
	}
	ab = A
E:
	*I(p.Add(a, v(u(l4))+12)) = ab
F:
	*I(p.Add(a, u(A))) = bC
	goto h
C:
	ac = Fn9798(m, 320)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	bG = Fn10132(m, ac, e, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn25747(m, l4+8, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto h
u:
	cY = *I(p.Add(a, u(P)))
	P = cY
	goto r
s:
	at = *I(p.Add(a, v(u(O))+4))
	if at != 0 {
		O = at
		al = 1
		goto q
	}
	au = Fn9798(m, 320)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if au == 0 {
		goto c
	}
	cU = Fn10133(m, au, l, k)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn25747(m, l4+8, cU)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn25941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, g, bQ, az, h, b, bR, aA, bS, aB, aC, bT, bU, aD, bV, bW i
	var bX, bY, bZ, aE, b0, b1, b2, aF, k, c, b3, aG, b4, aH, aI, b5 i
	var b6, aJ, b7, b8, b9, ca, cb, cc, aK, l, d, cd, aL, ce, aM, aN i
	var cf, cg, aO, ch, ci, cj, ck, cl, cm, aP, n, e, cn, aQ, co, aR i
	var aS, cp, cq, aT, cr, cs, ct, cu, cv, cw, aU, o, f, cx, aV, cy i
	var aW, aX, cz, cA, aY, cB, cC, cD, cE, cF, cG, s, aZ, cH, cI, a0 i
	var cJ, cK, cL, cM, a1, a2, a3, t, r, ag, w, F, G, cN, cO, cP i
	var a4, cQ, cR, ah, a5, cS, a6, ai, cT, cU, a7, cV, cW, cX, cY, C i
	var T, U, cZ, N, a8, z, a9, c0, c1, V, ba, bb, bc, c2, c3, bd i
	var be, c4, O, bf, c5, c6, aj, P, bg, bh, c7, c8, bi, bj, c9, H i
	var da, q, bk, ak, al, am, an, ao, bl, ap, aq, ar, Q, W, K, bm i
	var bn, bo, L, X, bp, x, bq, br, R, D, db, dc, dd, de, df, as i
	var at, au, Y, y, A, bs, av, aw, dg, bt, dh, di, bu, dj, dk, dl i
	var ax, ay, dm, bv, dn, do, bw, dp, dq, dr, bx, by, S, bz, bA, ds i
	var dt, bB, E i
	var Z, du, bC, dv, dw, aa, dx, bD, dy, dz, ab, dA, bE, dB, dC, ac j
	var dD, bF, dE, dF, ad, dG, bG, dH, dI, dJ, dK, ae, dL, dM, bH, dN j
	var dO, bI, dP, dQ, af, bJ, bK, dR, bL, dS, dT, bM, bN, bO j
	bP = m.G0
	g = bP - 48
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4))) = l0
	switch l2 + -2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if cG < l2 {
		goto g
	}
	s = *I(p.Add(a, u(l3)))
	base.MemoryCopy(m, s, l0, i(48))
	dJ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 8))) = dJ
	aZ = l0 + 56
	dK = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 8))) = dK
	ae = 0
	*J(p.Add(a, u(aZ))) = ae
	*J(p.Add(a, v(u(l0))+48)) = ae
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 4))) = cH
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 68, 4))) = cI
	a0 = l0 + 72
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4))) = cJ
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4))) = cK
	cL = *I(p.Add(a, v(u(s))+48))
	*J(p.Add(a, v(u(l0))+64)) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8))) = ae
	*I(p.Add(a, v(u(l0))+48)) = cL
	cM = *I(p.Add(a, v(u(s))+64))
	*I(p.Add(a, v(u(l0))+64)) = cM
	a1 = 80
	a2 = s + a1
	a3 = l0 + a1
	if a3 == l1 {
		goto h
	}
	t = l0
	r = l0
	ag = 1
	w = a2
i:
	F = t + 128
	G = t + 80
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 111, 1))))
	if cO&1 != 0 {
		goto j
	}
	base.MemoryCopy(m, r, G, i(48))
	if G == r {
		goto k
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 4)))
	if cP == 0 {
		goto l
	}
	*I(p.Add(a, v(u(r))+56)) = 0
l:
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, v(u(r))+48)) = dL
	a4 = t + 136
	dM = *J(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 56, 8))) = dM
	bH = 0
	*J(p.Add(a, u(a4))) = bH
	*J(p.Add(a, u(F))) = bH
	cQ = *I(p.Add(a, v(u(r))+48))
	*I(p.Add(a, u(F))) = cQ
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 4)))
	if cR == 0 {
		goto m
	}
	*I(p.Add(a, v(u(r))+72)) = 0
m:
	ah = t + 144
	dN = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, v(u(r))+64)) = dN
	a5 = t + 152
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 72, 8))) = dO
	bI = 0
	*J(p.Add(a, u(a5))) = bI
	*J(p.Add(a, u(ah))) = bI
	cS = *I(p.Add(a, v(u(r))+64))
	*I(p.Add(a, u(ah))) = cS
k:
	C = r + 80
	T = ag
	U = w
n:
	if t+160 != l1 {
		t = G
		r = C
		ag = T
		w = U
		goto i
	}
	base.MemoryCopy(m, C, t+160, i(48))
	if C != l1 {
		goto o
	}
	as = C
	at = T
	au = U
p:
	if u(au) <= u(s) {
		goto q
	}
	Y = 0
r:
	y = s + Y
	A = as + Y
	bs = A + 80
	base.MemoryCopy(m, bs, y, i(48))
	if y == bs {
		goto s
	}
	av = y + 48
	aw = A + 136
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if dg == 0 {
		goto t
	}
	*I(p.Add(a, u(aw))) = 0
t:
	bt = A + 128
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = dh
	di = *I(p.Add(a, base.MemoryEA(m, v(u(y+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+132)), 0, 4))) = di
	bu = y + 56
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	*I(p.Add(a, u(aw))) = dj
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(y+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+140)), 0, 4))) = dk
	bN = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8))) = bN
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = bN
	dl = *I(p.Add(a, u(bt)))
	*I(p.Add(a, u(av))) = dl
	ax = y + 64
	ay = A + 152
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if dm == 0 {
		goto u
	}
	*I(p.Add(a, u(ay))) = 0
u:
	bv = A + 144
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4))) = dn
	do = *I(p.Add(a, base.MemoryEA(m, v(u(y+68)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+148)), 0, 4))) = do
	bw = y + 72
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	*I(p.Add(a, u(ay))) = dp
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(y+76)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+156)), 0, 4))) = dq
	bO = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8))) = bO
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = bO
	dr = *I(p.Add(a, u(bv)))
	*I(p.Add(a, u(ax))) = dr
s:
	bx = Y + 80
	if u(s+bx) < u(au) {
		Y = bx
		goto r
	}
q:
	by = as + 80
	if at == 0 {
		E = by
		goto a
	}
	S = s + 56
	bz = at
v:
	bA = S + 16
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	if ds == 0 {
		goto w
	}
	*I(p.Add(a, u(bA))) = 0
w:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if dt == 0 {
		goto x
	}
	*I(p.Add(a, u(S))) = 0
x:
	bB = bz + -1
	if bB != 0 {
		S = S + 80
		bz = bB
		goto v
	}
	E = by
a:
	m.G0 = g + 48
	return E
f:
	aE = l0 + 80
	*I(p.Add(a, v(u(g))+36)) = aE
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 111, 1))))
	if b1&1 != 0 {
		goto y
	}
	b2 = m.G0
	aF = b2 - 48
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 4)))
	base.MemoryCopy(m, aF, c, i(48))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	aG = *I(p.Add(a, v(u(c))+48))
	aa = 0
	*J(p.Add(a, v(u(c))+48)) = aa
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	aH = *I(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+64)) = aa
	aI = c + 56
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	b6 = *I(p.Add(a, v(u(c))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = aa
	aJ = c + 72
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = aa
	*I(p.Add(a, v(u(c))+48)) = aG
	*I(p.Add(a, v(u(c))+64)) = aH
	base.MemoryCopy(m, c, k, i(48))
	if c == k {
		goto z
	}
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	b9 = *I(p.Add(a, v(u(k))+48))
	*I(p.Add(a, v(u(c))+48)) = b9
	ca = *I(p.Add(a, v(u(k))+52))
	*I(p.Add(a, v(u(c))+52)) = ca
	*J(p.Add(a, v(u(c))+56)) = dx
	bD = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k+56)), 0, 8))) = bD
	*J(p.Add(a, base.MemoryEA(m, v(u(k+48)), 0, 8))) = bD
	cb = *I(p.Add(a, v(u(c))+72))
	if cb == 0 {
		goto A
	}
	*I(p.Add(a, v(u(c))+72)) = 0
A:
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 8)))
	*J(p.Add(a, v(u(c))+64)) = dy
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 8)))
	*J(p.Add(a, v(u(c))+72)) = dz
z:
	base.MemoryCopy(m, k, aF, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4))) = b8
	*I(p.Add(a, v(u(k))+72)) = b7
	*I(p.Add(a, v(u(k))+68)) = b4
	*I(p.Add(a, v(u(k))+64)) = aH
	*I(p.Add(a, v(u(k))+60)) = b6
	*I(p.Add(a, v(u(k))+56)) = b5
	*I(p.Add(a, v(u(k))+52)) = b3
	*I(p.Add(a, v(u(k))+48)) = aG
	cc = m.G0
	aK = cc - 48
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 4)))
	base.MemoryCopy(m, aK, d, i(48))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	aL = *I(p.Add(a, v(u(d))+48))
	ab = 0
	*J(p.Add(a, v(u(d))+48)) = ab
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	aM = *I(p.Add(a, v(u(d))+64))
	*J(p.Add(a, v(u(d))+64)) = ab
	aN = d + 56
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	cg = *I(p.Add(a, v(u(d))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = ab
	aO = d + 72
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = ab
	*I(p.Add(a, v(u(d))+48)) = aL
	*I(p.Add(a, v(u(d))+64)) = aM
	base.MemoryCopy(m, d, l, i(48))
	if d == l {
		goto B
	}
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8)))
	cj = *I(p.Add(a, v(u(l))+48))
	*I(p.Add(a, v(u(d))+48)) = cj
	ck = *I(p.Add(a, v(u(l))+52))
	*I(p.Add(a, v(u(d))+52)) = ck
	*J(p.Add(a, v(u(d))+56)) = dA
	bE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l+56)), 0, 8))) = bE
	*J(p.Add(a, base.MemoryEA(m, v(u(l+48)), 0, 8))) = bE
	cl = *I(p.Add(a, v(u(d))+72))
	if cl == 0 {
		goto C
	}
	*I(p.Add(a, v(u(d))+72)) = 0
C:
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8)))
	*J(p.Add(a, v(u(d))+64)) = dB
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 8)))
	*J(p.Add(a, v(u(d))+72)) = dC
B:
	base.MemoryCopy(m, l, aK, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4))) = ci
	*I(p.Add(a, v(u(l))+72)) = ch
	*I(p.Add(a, v(u(l))+68)) = ce
	*I(p.Add(a, v(u(l))+64)) = aM
	*I(p.Add(a, v(u(l))+60)) = cg
	*I(p.Add(a, v(u(l))+56)) = cf
	*I(p.Add(a, v(u(l))+52)) = cd
	*I(p.Add(a, v(u(l))+48)) = aL
	E = l1
	goto a
e:
	bQ = m.G0
	az = bQ - 48
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 4)))
	base.MemoryCopy(m, az, b, i(48))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	aA = *I(p.Add(a, v(u(b))+48))
	Z = 0
	*J(p.Add(a, v(u(b))+48)) = Z
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	aB = *I(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+64)) = Z
	aC = b + 56
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bU = *I(p.Add(a, v(u(b))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = Z
	aD = b + 72
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = Z
	*I(p.Add(a, v(u(b))+48)) = aA
	*I(p.Add(a, v(u(b))+64)) = aB
	base.MemoryCopy(m, b, h, i(48))
	if b == h {
		goto D
	}
	du = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	bX = *I(p.Add(a, v(u(h))+48))
	*I(p.Add(a, v(u(b))+48)) = bX
	bY = *I(p.Add(a, v(u(h))+52))
	*I(p.Add(a, v(u(b))+52)) = bY
	*J(p.Add(a, v(u(b))+56)) = du
	bC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h+56)), 0, 8))) = bC
	*J(p.Add(a, base.MemoryEA(m, v(u(h+48)), 0, 8))) = bC
	bZ = *I(p.Add(a, v(u(b))+72))
	if bZ == 0 {
		goto E
	}
	*I(p.Add(a, v(u(b))+72)) = 0
E:
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 8)))
	*J(p.Add(a, v(u(b))+64)) = dv
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 8)))
	*J(p.Add(a, v(u(b))+72)) = dw
D:
	base.MemoryCopy(m, h, az, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4))) = bW
	*I(p.Add(a, v(u(h))+72)) = bV
	*I(p.Add(a, v(u(h))+68)) = bS
	*I(p.Add(a, v(u(h))+64)) = aB
	*I(p.Add(a, v(u(h))+60)) = bU
	*I(p.Add(a, v(u(h))+56)) = bT
	*I(p.Add(a, v(u(h))+52)) = bR
	*I(p.Add(a, v(u(h))+48)) = aA
	E = l1
	goto a
y:
	cm = m.G0
	aP = cm - 48
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 4)))
	base.MemoryCopy(m, aP, e, i(48))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	aQ = *I(p.Add(a, v(u(e))+48))
	ac = 0
	*J(p.Add(a, v(u(e))+48)) = ac
	co = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	aR = *I(p.Add(a, v(u(e))+64))
	*J(p.Add(a, v(u(e))+64)) = ac
	aS = e + 56
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	cq = *I(p.Add(a, v(u(e))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8))) = ac
	aT = e + 72
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = ac
	*I(p.Add(a, v(u(e))+48)) = aQ
	*I(p.Add(a, v(u(e))+64)) = aR
	base.MemoryCopy(m, e, n, i(48))
	if e == n {
		goto F
	}
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8)))
	ct = *I(p.Add(a, v(u(n))+48))
	*I(p.Add(a, v(u(e))+48)) = ct
	cu = *I(p.Add(a, v(u(n))+52))
	*I(p.Add(a, v(u(e))+52)) = cu
	*J(p.Add(a, v(u(e))+56)) = dD
	bF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n+56)), 0, 8))) = bF
	*J(p.Add(a, base.MemoryEA(m, v(u(n+48)), 0, 8))) = bF
	cv = *I(p.Add(a, v(u(e))+72))
	if cv == 0 {
		goto G
	}
	*I(p.Add(a, v(u(e))+72)) = 0
G:
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8)))
	*J(p.Add(a, v(u(e))+64)) = dE
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 8)))
	*J(p.Add(a, v(u(e))+72)) = dF
F:
	base.MemoryCopy(m, n, aP, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 4))) = cs
	*I(p.Add(a, v(u(n))+72)) = cr
	*I(p.Add(a, v(u(n))+68)) = co
	*I(p.Add(a, v(u(n))+64)) = aR
	*I(p.Add(a, v(u(n))+60)) = cq
	*I(p.Add(a, v(u(n))+56)) = cp
	*I(p.Add(a, v(u(n))+52)) = cn
	*I(p.Add(a, v(u(n))+48)) = aQ
	cw = m.G0
	aU = cw - 48
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+36)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 4)))
	base.MemoryCopy(m, aU, f, i(48))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	aV = *I(p.Add(a, v(u(f))+48))
	ad = 0
	*J(p.Add(a, v(u(f))+48)) = ad
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	aW = *I(p.Add(a, v(u(f))+64))
	*J(p.Add(a, v(u(f))+64)) = ad
	aX = f + 56
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cA = *I(p.Add(a, v(u(f))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = ad
	aY = f + 72
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = ad
	*I(p.Add(a, v(u(f))+48)) = aV
	*I(p.Add(a, v(u(f))+64)) = aW
	base.MemoryCopy(m, f, o, i(48))
	if f == o {
		goto H
	}
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8)))
	cD = *I(p.Add(a, v(u(o))+48))
	*I(p.Add(a, v(u(f))+48)) = cD
	cE = *I(p.Add(a, v(u(o))+52))
	*I(p.Add(a, v(u(f))+52)) = cE
	*J(p.Add(a, v(u(f))+56)) = dG
	bG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o+56)), 0, 8))) = bG
	*J(p.Add(a, base.MemoryEA(m, v(u(o+48)), 0, 8))) = bG
	cF = *I(p.Add(a, v(u(f))+72))
	if cF == 0 {
		goto I
	}
	*I(p.Add(a, v(u(f))+72)) = 0
I:
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 8)))
	*J(p.Add(a, v(u(f))+64)) = dH
	dI = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 72, 8)))
	*J(p.Add(a, v(u(f))+72)) = dI
H:
	base.MemoryCopy(m, o, aU, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 76, 4))) = cC
	*I(p.Add(a, v(u(o))+72)) = cB
	*I(p.Add(a, v(u(o))+68)) = cy
	*I(p.Add(a, v(u(o))+64)) = aW
	*I(p.Add(a, v(u(o))+60)) = cA
	*I(p.Add(a, v(u(o))+56)) = cz
	*I(p.Add(a, v(u(o))+52)) = cx
	*I(p.Add(a, v(u(o))+48)) = aV
	E = aE
	goto a
b:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4))) = db
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4))) = dc
	dR = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 8))) = dR
	bL = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(R+8)), 0, 8))) = bL
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = bL
	dd = *I(p.Add(a, v(u(x))+48))
	*I(p.Add(a, u(R))) = dd
	de = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	if de == 0 {
		goto J
	}
	*I(p.Add(a, v(u(x))+72)) = 0
J:
	dS = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 8)))
	*J(p.Add(a, v(u(x))+64)) = dS
	dT = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 8))) = dT
	bM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D+152)), 0, 8))) = bM
	*J(p.Add(a, base.MemoryEA(m, v(u(D+144)), 0, 8))) = bM
	df = *I(p.Add(a, v(u(x))+64))
	*I(p.Add(a, v(u(D))+144)) = df
	as = x
	at = bq
	au = br
	goto p
h:
	base.MemoryCopy(m, l0, a3, i(48))
	x = l0
	bq = 1
	br = a2
	R = l0 + 128
	D = l0
	goto b
g:
	N = base.I32_div_s(l2, i(2))
	a8 = N * 80
	z = l0 + a8
	a9 = z + -80
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 111, 1))))
	if c1&1 == 0 {
		bd = N
		be = a9
		goto c
	}
	V = a8
	ba = N
K:
	if V != 80 {
		goto L
	}
	O = l0
M:
	bf = l2 - N
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c5)), 111, 1))))
	if c6&1 == 0 {
		goto N
	}
	bi = z
	bj = bf
O:
	bK = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(g))+16)) = bK
	*J(p.Add(a, u(g))) = bK
	c9 = Fn25941(m, bi, l1, bj, g)
	a = m.M
	H = c9
P:
	if O != z {
		goto Q
	}
	E = H
	goto a
j:
	base.MemoryCopy(m, w, G, i(48))
	dP = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 8))) = dP
	a6 = t + 136
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 56, 8))) = dQ
	af = 0
	*J(p.Add(a, u(a6))) = af
	*J(p.Add(a, u(F))) = af
	ai = t + 144
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 4))) = cT
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(t+148)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 68, 4))) = cU
	a7 = t + 152
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 72, 4))) = cV
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(t+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 76, 4))) = cW
	cX = *I(p.Add(a, v(u(w))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = af
	*I(p.Add(a, u(F))) = cX
	cY = *I(p.Add(a, v(u(w))+64))
	*I(p.Add(a, u(ai))) = cY
	C = r
	T = ag + 1
	U = w + 80
	goto n
o:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	if cZ == 0 {
		goto R
	}
	*I(p.Add(a, v(u(C))+56)) = 0
R:
	x = C
	bq = T
	br = U
	R = t + 208
	D = G
	goto b
c:
	bJ = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(g))+24)) = bJ
	*J(p.Add(a, v(u(g))+8)) = bJ
	c4 = Fn25941(m, l0, be, bd, g+8)
	a = m.M
	O = c4
	goto M
S:
	bd = bb
	be = l0 + bc + -80
	goto c
L:
	bb = ba + -1
	bc = V + -80
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+V+-160)), 0, 4)))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 111, 1))))
	if c3&1 != 0 {
		V = bc
		ba = bb
		goto K
	}
	goto S
N:
	aj = 80
	P = N*aj + l0 + aj
	bg = bf
T:
	if P == l1 {
		H = l1 + aj
		goto P
	}
	bh = bg + -1
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 111, 1))))
	if c8&1 == 0 {
		P = P + 80
		bg = bh
		goto T
	}
	bi = P + 0
	bj = bh
	goto O
Q:
	if z == H {
		E = O
		goto a
	}
	da = m.G0
	q = da - 16
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = O
	*I(p.Add(a, v(u(q))+8)) = z
	Fn25963(m, q+12, q+8)
	a = m.M
	bk = 80
	ak = z + bk
	*I(p.Add(a, v(u(q))+8)) = ak
	al = O + bk
	*I(p.Add(a, v(u(q))+12)) = al
	if ak != H {
		goto U
	}
	Q = z
	W = al
V:
	if W == Q {
		goto d
	}
	*I(p.Add(a, v(u(q))+8)) = Q
	K = Q
	bm = Q
	bn = W
W:
	bo = bm
	L = bn + 80
X:
	Fn25963(m, q+12, q+8)
	a = m.M
	*I(p.Add(a, v(u(q))+12)) = L
	X = bo + 80
	*I(p.Add(a, v(u(q))+8)) = X
	if X != H {
		goto Y
	}
	if L == K {
		goto d
	}
	*I(p.Add(a, v(u(q))+8)) = K
	bo = K
	L = L + 80
	goto X
Z:
	E = W
	goto a
U:
	am = al
	an = z
	ao = ak
aa:
	Fn25963(m, q+12, q+8)
	a = m.M
	bl = 80
	ap = ao + bl
	*I(p.Add(a, v(u(q))+8)) = ap
	aq = am + bl
	*I(p.Add(a, v(u(q))+12)) = aq
	if am == an {
		goto ab
	}
	ar = an
ac:
	if ap != H {
		am = aq
		an = ar
		ao = ap
		goto aa
	}
	Q = ar
	W = aq
	goto V
ab:
	ar = ao
	goto ac
d:
	m.G0 = q + 16
	goto Z
Y:
	if L == K {
		goto ad
	}
	bp = K
ae:
	K = bp
	bm = X
	bn = L
	goto W
ad:
	bp = X
	goto ae
}
func Fn28413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var a5, a6, b, a7, a8, a9, c, ba, bb, bc, bd, E, be, bf, Z, bg i
	var aa, ab, F, bh, bi, bj, bk, bl, bm, ac, t, d, f, k, bn, bo i
	var ad, bp, ae, G, af, bq, ag, ah, H, br, bs, bt, bu, bv, bw, bx i
	var by, bz, bA, ai, bB, bC, bD, aj, ak, bE, bF, bG, bH, bI, l, bJ i
	var al, bK, bL, w, am, an, ao, ap, K, g, bM, bN, bO, bP, aq, bQ i
	var bR, ar, bS, as, bT, bU, bV, at, bW, bX, bY, bZ, b0, b1, b2, b3 i
	var b4, au, av, n, b5, b6, b7, b8, b9, o, ca, aw, cb, cc, x, ax i
	var ay, az, aA, L, h, cd, ce, cf, cg, aB, ch, q, aC, ci, cj, ck i
	var cl, cm, cn, co, y, cp, z, N, O, aD, aE, r, cq, cr, cs, ct i
	var cu, A, cv, aF, cw, aG, cx, aH, aI, P, Q, cy, cz, aJ, aK, cA i
	var cB, aL, aM, aN, cC, cD, cE, cF, cG, cH, R, aO, cI, aP, cJ, C i
	var D, cK, cL, S, e, T i
	var cM, aQ, aR, cN, aS, cO, aT, aU, aV, cP, cQ, V, W, aW, X, cR j
	var aX, cS, cT, cU, cV, s, aY, Y, aZ, a0, cW, a1, a2, a3, a4, cX j
	_, _, _, _, _ = bh, bk, br, bu, bB
	a5 = 0
	a6 = m.G0
	b = a6 - 48
	m.G0 = b
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2272, 8)))
	*J(p.Add(a, v(u(l0))+2272)) = cM + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l1 + 24
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = a9
	c = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aQ = *J(p.Add(a, v(u(l1))+8))
	bb = *I(p.Add(a, v(u(l3))+28))
	bc = *I(p.Add(a, u(l3)))
	bd = *I(p.Add(a, v(u(l1))+4))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	*J(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+24)) = a5
	be = *I(p.Add(a, base.MemoryEA(m, 0, 17901508, 4)))
	*I(p.Add(a, v(u(b))+28)) = be
	bf = base.I32_div_u_s(bd, E)
	*I(p.Add(a, v(u(b))+12)) = b + 36
	*I(p.Add(a, v(u(b))+8)) = b + 40
	Z = b + 16
	Fn14595(m, Z, E)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto j
	}
	ac = *I(p.Add(a, u(l6)))
	t = ba
	d = ac
	f = E
	k = ac
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	if d == k+f*56 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = base.I64_extend_i32_u(bf)
	*I(p.Add(a, v(u(d))+16)) = t
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	bo = base.I32_div_u_s(bn, f)
	*I(p.Add(a, v(u(d))+20)) = t + bo
	ad = Fn28409(m, l2, d, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ae = -1
	if ad == ae {
		e = ae
		goto b
	}
	G = *I(p.Add(a, v(u(b))+44))
	af = t + ad
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4))) = af
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 8))) = cN
	Fn14600(m, Z, b+44)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto m
	}
	cx = *I(p.Add(a, v(u(b))+20))
	aH = *I(p.Add(a, v(u(b))+16))
	aI = (cx-aH)>>2 + -1
	if aI == 0 {
		C = f
		D = k
		goto c
	}
	P = aI
	Q = aH
n:
	cy = *I(p.Add(a, v(u(b))+12))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	aJ = 2
	aK = P << (uint(aJ) % 32)
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(Q+aK)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	aL = P + -1
	aM = i(u(aL) >> 1)
	aN = aM << (uint(aJ) % 32)
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(Q+aN)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	cE = *I(p.Add(a, v(u(b))+8))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 4)))
	cG = m.T0[cF].(func(*base.Module, i, i, i) i)(m, cz, cB, cD)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if 0 < cG {
		C = f
		D = k
		goto c
	}
	R = *I(p.Add(a, v(u(b))+16))
	aO = R + aN
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aP = R + aK
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	*I(p.Add(a, u(aO))) = cJ
	*I(p.Add(a, u(aP))) = cI
	if 1 < u(aL) {
		P = aM
		Q = R
		goto n
	}
	C = f
	D = k
c:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	t = af
	d = cK + 56
	f = C
	k = D
	goto k
b:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if T == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = T
	Fn9058(m, T)
	a = m.M
o:
	m.G0 = b + 48
	return e
a:
	cL = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if S == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = S
	Fn9058(m, S)
	a = m.M
p:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	return 0
j:
	aa = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	if aa != 0 {
		m.ExcPending = 1
		goto a
	}
	ab = i(aR)
	m.G0 = b
	F = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 10832416
	*I(p.Add(a, u(F))) = 0
	bh = Fn9026(m, ab)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if bj != 1 {
		goto q
	}
	bk = Fn9042(m, ab)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = 1
	goto b
q:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
l:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	bA = *I(p.Add(a, v(u(b))+16))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = ai
	bB = base.B2i32(c == 0)
	if c == 0 {
		goto r
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	base.MemoryCopy(m, bz, bC, c)
r:
	bD = *I(p.Add(a, v(u(b))+44))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 4)))
	if u(bE) < u(ak+c) {
		goto s
	}
	if c == 0 {
		goto t
	}
	base.MemoryCopy(m, ak, aj, c)
t:
	bF = *I(p.Add(a, v(u(l3))+40))
	*I(p.Add(a, v(u(l3))+40)) = bF + c
u:
	l = *I(p.Add(a, v(u(b))+44))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = bJ + c
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	aT = -1
	aU = cO + aT
	*J(p.Add(a, v(u(l))+40)) = aU
	aV = aQ + aT
	if aV == 0 {
		goto e
	}
	if aU != 0 {
		goto f
	}
	al = Fn28409(m, l2, l, l1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	switch al + 1 {
	case 0:
		e = al
		goto b
	case 1:
		goto v
	default:
	}
f:
	Fn28416(m, b+8)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	V = aV
w:
	bR = *I(p.Add(a, v(u(b))+20))
	ar = *I(p.Add(a, v(u(b))+16))
	if u(bR-ar) < 5 {
		goto x
	}
	bS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if bS == 0 {
		goto y
	}
	as = 1
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if bT != as {
		e = as
		goto b
	}
y:
	W = V
z:
	bU = *I(p.Add(a, v(u(l1))+16))
	bV = *I(p.Add(a, v(u(b))+16))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = at
	bW = *I(p.Add(a, v(u(b))+36))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bY = *I(p.Add(a, v(u(b))+40))
	bZ = m.T0[bY].(func(*base.Module, i, i, i) i)(m, bW, bU, bX)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		X = W
		goto A
	}
	if c == 0 {
		goto B
	}
	b1 = *I(p.Add(a, v(u(l1))+16))
	b2 = *I(p.Add(a, v(u(b))+44))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	base.MemoryCopy(m, b1, b3, c)
B:
	b4 = *I(p.Add(a, v(u(b))+44))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	av = *I(p.Add(a, v(u(l3))+40))
	n = *I(p.Add(a, u(l1)))
	b5 = *I(p.Add(a, v(u(l3))+44))
	if u(b5) < u(av+n) {
		goto C
	}
	if n == 0 {
		goto D
	}
	base.MemoryCopy(m, av, au, n)
D:
	b6 = *I(p.Add(a, v(u(l3))+40))
	*I(p.Add(a, v(u(l3))+40)) = b6 + n
E:
	aW = W + -1
	if aW == 0 {
		goto e
	}
	X = aW
A:
	o = *I(p.Add(a, v(u(b))+44))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = ca + c
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	aX = cR + -1
	*J(p.Add(a, v(u(o))+40)) = aX
	if aX != 0 {
		goto F
	}
	aw = Fn28409(m, l2, o, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	switch aw + 1 {
	case 0:
		e = aw
		goto b
	case 1:
		goto G
	default:
	}
F:
	Fn28416(m, b+8)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	W = X
	goto z
m:
	ag = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	if ag != 0 {
		m.ExcPending = 1
		goto a
	}
	ah = i(aS)
	m.G0 = b
	H = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 10832416
	*I(p.Add(a, u(H))) = 1
	br = Fn9026(m, ah)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	if bt != 1 {
		goto H
	}
	bu = Fn9042(m, ah)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	by = *I(p.Add(a, u(l6)))
	C = bx
	D = by
	goto c
H:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
g:
	a2 = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8))) = base.I64_extend_i32_s(a8 + bc - bb)
	a3 = aQ - a1
	if v(a2) < v(a3) {
		goto I
	}
	a4 = a3
J:
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 32, 8))) = a4
	e = aG
	goto b
e:
	aG = 0
	a1 = 0
	goto g
d:
	e = 1
	goto b
s:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 4)))
	bH = m.T0[bG].(func(*base.Module, i, i, i) i)(m, l3, aj, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto d
	}
	goto u
v:
	Fn28414(m, b+8)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+44))
	am = b + 8
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	if an == ao {
		goto h
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	K = an
K:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if bM != ap {
		goto L
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	*I(p.Add(a, v(u(g))+20)) = bN
M:
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 8)))
	*J(p.Add(a, v(u(g))+48)) = cP + cQ
h:
	goto f
N:
	*I(p.Add(a, v(u(g))+16)) = ap
	goto M
L:
	bO = *I(p.Add(a, v(u(g))+16))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	if bO == bP {
		goto N
	}
	aq = K + 4
	if aq == ao {
		goto h
	}
	K = aq
	goto K
x:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = aC
	cU = j(*U(p.Add(a, v(u(l1))+4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8))) = cU
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, v(u(q))+20)) = aC + ci
	*I(p.Add(a, v(u(b))+44)) = q
	cj = *I(p.Add(a, v(u(b))+36))
	ck = *I(p.Add(a, v(u(l1))+16))
	cl = *I(p.Add(a, u(q)))
	cm = *I(p.Add(a, v(u(b))+40))
	cn = m.T0[cm].(func(*base.Module, i, i, i) i)(m, cj, ck, cl)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto O
	}
	y = *I(p.Add(a, v(u(b))+44))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(y))) = cp + c
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 8)))
	*J(p.Add(a, v(u(y))+40)) = cV + -1
O:
	s = V
P:
	z = *I(p.Add(a, v(u(b))+44))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8)))
	if v(aY) <= v(s) {
		Y = aY
		goto Q
	}
	*J(p.Add(a, v(u(z))+32)) = 0
	*J(p.Add(a, v(u(z))+40)) = s
	Y = s
Q:
	aZ = s - Y
	N = 0
	O = z
	a0 = Y
R:
	if v(a0) <= v(base.I64_extend_i32_u(N)) {
		goto S
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aE = *I(p.Add(a, v(u(l3))+40))
	r = *I(p.Add(a, u(l1)))
	cq = *I(p.Add(a, v(u(l3))+44))
	if u(cq) < u(aE+r) {
		goto T
	}
	if r == 0 {
		goto U
	}
	base.MemoryCopy(m, aE, aD, r)
U:
	cr = *I(p.Add(a, v(u(l3))+40))
	*I(p.Add(a, v(u(l3))+40)) = cr + r
V:
	A = *I(p.Add(a, v(u(b))+44))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = cv + c
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 8)))
	N = N + 1
	O = A
	a0 = cW
	goto R
C:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 4)))
	b8 = m.T0[b7].(func(*base.Module, i, i, i) i)(m, l3, au, n)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto d
	}
	goto E
G:
	Fn28414(m, b+8)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(b))+44))
	ax = b + 8
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	if ay == az {
		goto i
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	L = ay
W:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if cd != aA {
		goto X
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	*I(p.Add(a, v(u(h))+20)) = ce
Y:
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 8)))
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 8)))
	*J(p.Add(a, v(u(h))+48)) = cS + cT
i:
	V = X
	goto w
Z:
	*I(p.Add(a, v(u(h))+16)) = aA
	goto Y
X:
	cf = *I(p.Add(a, v(u(h))+16))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if cf == cg {
		goto Z
	}
	aB = L + 4
	if aB == az {
		goto i
	}
	L = aB
	goto W
S:
	aF = Fn28409(m, l2, O, l1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if u(aF+-1) < 4294967294 {
		s = aZ
		goto P
	}
	aG = aF
	a1 = aZ
	goto g
T:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 4)))
	ct = m.T0[cs].(func(*base.Module, i, i, i) i)(m, l3, aD, r)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto d
	}
	goto V
I:
	a4 = a2
	goto J
}
func Fn29068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, U, C, V, W, g, X, Y, h, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, D, ai, aj, ak, al, am, an, ao, ap, aq, k, ar, as i
	var at, au, av, aw, ax, ay, E, az, aA, aB, F, aC, aD, l, aE, aF i
	var aG, aH, aI, n, aJ, aK, o, aL, G, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, t, a0, a1, H, w, a2, a3, a4, a5 i
	var a6, x, a7, a8, a9, K, d, ba, L, bb, bc, y, bd, be, bf, N i
	var e, bg, c, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt i
	var bu, bv, z, bw, bx, by, O, bz, bA, bB, q, bC, bD, bE, bF, bG i
	var P, bH, bI, r, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, Q, bT i
	var bU, s, bV, bW, bX, bY, bZ, b0, b1, b2, R, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, cr, cs, A, ct, cu, cv, cw, cx, cy, cz, cA, cB, f i
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP j
	_, _ = bF, bR
	T = m.G0
	b = T - 128
	m.G0 = b
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 1084, 4)))
	if l3 == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = Fn11138(m, b+52, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = Fn11138(m, b+116, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto h
	}
	aa = Fn47012(m, V, g, h, b+88)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto q
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, u(h)))
	Fn9058(m, aj)
	a = m.M
r:
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ak {
		goto s
	}
	al = *I(p.Add(a, u(g)))
	Fn9058(m, al)
	a = m.M
s:
	if aa != 0 {
		goto t
	}
	am = *I(p.Add(a, v(u(b))+88))
	if am == 0 {
		goto u
	}
	an = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(b))+32)) = an
	Fn52178(m, 1537, 0, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
t:
	f = 1
b:
	m.G0 = b + 128
	return f
i:
	F = 0
	*I(p.Add(a, v(u(b))+108)) = F
	*I(p.Add(a, v(u(b))+104)) = F
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	l = Fn11138(m, b+52, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn46840(m, aC, l, b+108)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	if aF != 0 {
		t = 1
		goto j
	}
	aH = *I(p.Add(a, v(u(l0))+1028))
	aI = *I(p.Add(a, v(u(l1))+28))
	n = Fn11138(m, b+116, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	o = Fn11138(m, b+88, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto k
	}
	G = Fn47015(m, aH, n, o, b+104)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto v
	}
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aW {
		goto w
	}
	aX = *I(p.Add(a, u(o)))
	Fn9058(m, aX)
	a = m.M
w:
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aY {
		t = G
		goto j
	}
	aZ = *I(p.Add(a, u(n)))
	Fn9058(m, aZ)
	a = m.M
	t = G
j:
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a0 {
		goto x
	}
	a1 = *I(p.Add(a, u(l)))
	Fn9058(m, a1)
	a = m.M
x:
	H = 1
	if t != 0 {
		f = H
		goto b
	}
	w = *I(p.Add(a, v(u(b))+104))
	if w != 0 {
		goto y
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, u(b))) = a2
	Fn52178(m, 1539, 0, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = H
	goto b
l:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = Fn11138(m, b+52, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn46840(m, ap, k, b+112)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto z
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ax {
		goto A
	}
	ay = *I(p.Add(a, u(k)))
	Fn9058(m, ay)
	a = m.M
A:
	E = 1
	if as != 0 {
		f = E
		goto b
	}
	az = *I(p.Add(a, v(u(b))+112))
	if az != 0 {
		goto i
	}
	aA = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(b))+16)) = aA
	Fn52178(m, 1049, 0, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = E
	goto b
p:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = D
	if l2 == D {
		goto i
	}
	goto l
a:
	return 0
h:
	af = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ag {
		goto B
	}
	ah = *I(p.Add(a, u(g)))
	Fn9058(m, ah)
	a = m.M
B:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto a
q:
	ac = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ad {
		goto C
	}
	ae = *I(p.Add(a, u(h)))
	Fn9058(m, ae)
	a = m.M
C:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto h
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = 0
	goto l
z:
	au = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < av {
		goto D
	}
	aw = *I(p.Add(a, u(k)))
	Fn9058(m, aw)
	a = m.M
D:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto a
e:
	aT = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aU {
		goto E
	}
	aV = *I(p.Add(a, u(l)))
	Fn9058(m, aV)
	a = m.M
E:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto a
k:
	aQ = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aR {
		goto F
	}
	aS = *I(p.Add(a, u(n)))
	Fn9058(m, aS)
	a = m.M
F:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto e
v:
	aN = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aO {
		goto G
	}
	aP = *I(p.Add(a, u(o)))
	Fn9058(m, aP)
	a = m.M
G:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto k
y:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 56, 4)))
	x = m.T0[a6].(func(*base.Module, i) i)(m, w)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if a9 < 0 {
		goto H
	}
	K = x
I:
	d = Fn9646(m, b+116, K)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+104))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 60, 4)))
	y = m.T0[bc].(func(*base.Module, i) i)(m, L)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if bf < 0 {
		goto J
	}
	N = y
K:
	e = Fn9646(m, b+88, N)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto f
	}
	c = Fn15510(m, b+52, d, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto L
	}
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bq {
		goto M
	}
	br = *I(p.Add(a, u(e)))
	bs = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
M:
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bt {
		goto N
	}
	bu = *I(p.Add(a, u(d)))
	bv = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
N:
	z = 1
	bw = Fn15662(m, a4, c, 17821784, z, z, z)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto g
	}
	if bw != 0 {
		A = 1
		goto m
	}
	if l3 != 0 {
		goto O
	}
	O = 9359917
P:
	bz = *I(p.Add(a, v(u(b))+112))
	bA = *I(p.Add(a, v(u(b))+108))
	bB = *I(p.Add(a, v(u(b))+104))
	q = Fn11138(m, b+116, O)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto g
	}
	bD = i(*B(p.Add(a, v(u(l1))+25)))
	if bD != 1 {
		goto Q
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 276, 4)))
	bF = Fn11138(m, b+88, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
n:
	bP = i(*B(p.Add(a, v(u(l1))+25)))
	if bP != 1 {
		goto R
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 284, 4)))
	bR = Fn11138(m, b+40, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
o:
	b1 = *I(p.Add(a, v(u(l0))+1024))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 328, 4)))
	R = Fn46321(m, l0, bB, bA, bz, q, b+88, b+40, b2, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto S
	}
	cn = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < cn {
		goto T
	}
	co = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, co)
	a = m.M
T:
	cp = i(*S(p.Add(a, v(u(b))+99)))
	if -1 < cp {
		goto U
	}
	cq = *I(p.Add(a, v(u(b))+88))
	Fn9058(m, cq)
	a = m.M
U:
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < cr {
		A = R
		goto m
	}
	cs = *I(p.Add(a, u(q)))
	Fn9058(m, cs)
	a = m.M
	A = R
m:
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ct {
		goto V
	}
	cu = *I(p.Add(a, v(u(c))+24))
	cv = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
V:
	cw = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < cw {
		goto W
	}
	cx = *I(p.Add(a, v(u(c))+12))
	cy = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
W:
	cz = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < cz {
		goto X
	}
	cA = *I(p.Add(a, u(c)))
	cB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
X:
	f = A
	goto b
H:
	K = a8
	goto I
f:
	bm = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bn {
		goto Y
	}
	bo = *I(p.Add(a, u(d)))
	bp = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
J:
	N = be
	goto K
L:
	bi = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bj {
		goto Z
	}
	bk = *I(p.Add(a, u(e)))
	bl = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto f
g:
	cd = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ce {
		goto aa
	}
	cf = *I(p.Add(a, v(u(c))+24))
	cg = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
aa:
	ch = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ch {
		goto ab
	}
	ci = *I(p.Add(a, v(u(c))+12))
	cj = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
ab:
	ck = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ck {
		goto ac
	}
	cl = *I(p.Add(a, u(c)))
	cm = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, cl, cm&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto a
O:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	O = by
	goto P
c:
	ca = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < cb {
		goto ad
	}
	cc = *I(p.Add(a, u(q)))
	Fn9058(m, cc)
	a = m.M
ad:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto g
Q:
	P = *I(p.Add(a, v(u(b))+104))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 76, 4)))
	r = m.T0[bI].(func(*base.Module, i) i)(m, P)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if !(bK < 0) {
		bL = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = bL
		cK = *J(p.Add(a, u(r)))
		*J(p.Add(a, v(u(b))+88)) = cK
		goto n
	}
	bM = *I(p.Add(a, u(r)))
	bN = *I(p.Add(a, v(u(r))+4))
	Fn16351(m, b+88, bM, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	goto n
d:
	b7 = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 99, 1))))
	if -1 < b8 {
		goto ae
	}
	b9 = *I(p.Add(a, v(u(b))+88))
	Fn9058(m, b9)
	a = m.M
ae:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto c
R:
	Q = *I(p.Add(a, v(u(b))+104))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 84, 4)))
	s = m.T0[bU].(func(*base.Module, i) i)(m, Q)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto d
	}
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if !(bW < 0) {
		bX = *I(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = bX
		cL = *J(p.Add(a, u(s)))
		*J(p.Add(a, v(u(b))+40)) = cL
		goto o
	}
	bY = *I(p.Add(a, u(s)))
	bZ = *I(p.Add(a, v(u(s))+4))
	Fn16351(m, b+40, bY, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto d
	}
	goto o
S:
	b4 = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < b5 {
		goto af
	}
	b6 = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, b6)
	a = m.M
af:
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto d
}
func Fn36691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aF, c, aG, V, aH, W, aI, aJ, G, aK, aL, X, aM, aN, aO, Y i
	var aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var Z, o, bk, H, bl, bm, bn, bo, K, bp, bq, br, bs, aa, bt, bu i
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, q, bF, ab, bG, bH, ac i
	var bI, bJ, bK, bL, ad, bM, bN, bO, bP, ae, bQ, bR, bS, L, bT, bU i
	var bV, bW, bX, af, bY, bZ, b0, b1, r, b2, ag, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ah, ai, ck, cl i
	var cm, N, O, aj, P, cn, s, Q, f, x, ak, y, co, cp, cq, al i
	var am, z, cr, cs, an, ct, R, cu, cv, t, cw, ao, cx, cy, ap, cz i
	var aq, w i
	var cA, cB, cC, cD, cE, n, cF j
	var cG, cH, ar, as, at, au, av, aw, cI, cJ, cK, cL, ax, ay, az, aA d
	var aB, aC, aD, aE, cM, cN, g, h, k, l, cO, cP, S, T, A, C d
	var E, F d
	_, _, _, _ = bC, b0, ce, cu
	aF = m.G0
	c = aF - 176
	m.G0 = c
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	switch aG + -2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		n = -1
	}
j:
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	if base.F64_gt(ar, as) != 0 {
		goto q
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	if base.F64_lt(ar, at) == 0 {
		goto r
	}
q:
	b4 = *I(p.Add(a, u(l0)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 664, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b6
	*I(p.Add(a, u(c))) = 427705
	Fn52178(m, 1690, 0, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
c:
	cy = i(*B(p.Add(a, v(u(l0))+106)))
	if cy != 0 {
		w = 0
		goto e
	}
	ap = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ap)
	if ap != 0 {
		aq = 0
		goto s
	}
	cz = Fn9923(m, l0)
	a = m.M
	aq = cz
s:
	w = aq
e:
	m.G0 = c + 176
	return w
d:
	t = c + 124
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if cw != 1 {
		goto t
	}
	ao = 0
	*I(p.Add(a, v(u(t))+12)) = ao
	*B(p.Add(a, v(u(t))+16)) = b(ao)
	cx = *I(p.Add(a, u(t)))
	Fn9058(m, cx)
	a = m.M
	*J(p.Add(a, u(t))) = 0
t:
	goto c
g:
	cu = Fn35208(m, c+120)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto d
k:
	r = c + 124
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if b2 != 1 {
		goto u
	}
	ag = 0
	*I(p.Add(a, v(u(r))+12)) = ag
	*B(p.Add(a, v(u(r))+16)) = b(ag)
	b3 = *I(p.Add(a, u(r)))
	Fn9058(m, b3)
	a = m.M
	*J(p.Add(a, u(r))) = 0
u:
	n = cA
	goto j
v:
	b0 = Fn35208(m, c+120)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto k
l:
	bZ = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bZ)
	goto c
m:
	bY = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bY)
	goto d
p:
	bH = *I(p.Add(a, v(u(l0))+116))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 128, 4)))
	cG = m.T0[bJ].(func(*base.Module, i) d)(m, ac)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = cG
	bL = *I(p.Add(a, v(u(l0))+116))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 128, 4)))
	cH = m.T0[bN].(func(*base.Module, i) d)(m, ad)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*D(p.Add(a, v(u(l0))+184)) = cH
	bP = *I(p.Add(a, v(u(l0))+116))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 132, 4)))
	cE = m.T0[bR].(func(*base.Module, i) j)(m, ae)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+116))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 106, 1))))
	if bU != 0 {
		goto l
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 106, 1))))
	if bW != 0 {
		goto l
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(af)
	if af != 0 {
		goto c
	}
	n = cE
	goto j
o:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(V)
	*I(p.Add(a, v(u(c))+136)) = V
	*I(p.Add(a, v(u(c))+132)) = 15060140
	*J(p.Add(a, v(u(c))+124)) = 0
	aH = *I(p.Add(a, v(u(l0))+116))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 144, 4)))
	G = m.T0[aJ].(func(*base.Module, i, i) i)(m, W, c+124)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(l0))+116))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 132, 4)))
	cA = m.T0[aN].(func(*base.Module, i) j)(m, X)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+116))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 106, 1))))
	if aQ != 0 {
		goto m
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 106, 1))))
	if aS != 0 {
		goto m
	}
	aT = base.B2i32(G == 0)
	*B(p.Add(a, v(u(l0))+106)) = b(aT)
	if G == 0 {
		goto d
	}
	e = Fn36690(m, c+144, G)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if e != 0 {
		goto w
	}
	aV = *I(p.Add(a, u(l0)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 664, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+48)) = aX
	Fn52178(m, 3037, 0, c+48)
	a = m.M
	aZ = m.ExcPending
	if aZ == 0 {
		goto d
	}
b:
	bE = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = c + 124
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if bF != 1 {
		goto x
	}
	ab = 0
	*I(p.Add(a, v(u(q))+12)) = ab
	*B(p.Add(a, v(u(q))+16)) = b(ab)
	bG = *I(p.Add(a, u(q)))
	Fn9058(m, bG)
	a = m.M
	*J(p.Add(a, u(q))) = 0
x:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
a:
	return 0
w:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	if a4 != 1 {
		goto n
	}
	a5 = *I(p.Add(a, u(e)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, e, l0+192)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 != 0 {
		goto n
	}
	a9 = *I(p.Add(a, u(e)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 44, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i) i)(m, e, l0+184)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if bb == 0 {
		goto y
	}
n:
	bd = *I(p.Add(a, u(l0)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 664, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+100)) = bf
	*I(p.Add(a, v(u(c))+96)) = 76623
	Fn52178(m, 3064, 0, c+96)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	goto d
y:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if bi == 0 {
		goto k
	}
	bj = m.G1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bj+384)), 0, 4)))
	o = Fn9012(m, 48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = H
	base.MemoryFill(m, o+4, i(0), i(40))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4))) = bl
	*I(p.Add(a, v(u(H))+184)) = o
	*I(p.Add(a, v(u(c))+120)) = o
	*I(p.Add(a, v(u(c))+116)) = Z
	*I(p.Add(a, v(u(c))+112)) = 0
	bm = *I(p.Add(a, v(u(e))+24))
	bn = Fn43026(m, c+116, bm, c+112)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto f
	}
	if bn != 0 {
		goto g
	}
	K = *I(p.Add(a, v(u(c))+112))
	if K != 0 {
		goto z
	}
	bp = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, v(u(c))+64)) = bp
	Fn52178(m, 3548, 0, c+64)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		goto g
	}
f:
	bB = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = Fn35208(m, c+120)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto b
z:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+-48)), 0, 4)))
	aa = K + bs
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 12, 4)))
	cB = m.T0[bu].(func(*base.Module, i) j)(m, aa)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto f
	}
	if cB == 4326 {
		goto v
	}
	bw = *I(p.Add(a, u(l0)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 664, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+80)) = by
	Fn52178(m, 3682, 0, c+80)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto f
	}
	goto g
r:
	au = *D(p.Add(a, v(u(l0))+184))
	av = *D(p.Add(a, v(u(l0))+208))
	if base.F64_gt(au, av) != 0 {
		goto A
	}
	aw = *D(p.Add(a, v(u(l0))+216))
	if base.F64_lt(au, aw) == 0 {
		goto B
	}
A:
	b9 = *I(p.Add(a, u(l0)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 664, 4)))
	cb = m.T0[ca].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = cb
	*I(p.Add(a, v(u(c))+16)) = 427675
	Fn52178(m, 1690, 0, c+16)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto c
B:
	if n < 1 {
		goto C
	}
	cF = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))))
	if v(n) <= v(cF) {
		goto D
	}
C:
	ce = Fn65654(m, n, c+144, -10)
	a = m.M
	cf = *I(p.Add(a, u(l0)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 664, 4)))
	ch = m.T0[cg].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = ch
	*I(p.Add(a, v(u(c))+32)) = 330987
	Fn52178(m, 1690, 0, c+32)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto c
D:
	ah = base.I32_wrap_i64(n)
	*I(p.Add(a, v(u(l0))+200)) = ah
	ai = ah + 1
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(ai) < u(ck) {
		ax = as
		ay = at
		az = av
		aA = aw
		goto E
	}
	cl = Fn28750(m, l1, ai)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto F
	}
	cI = *D(p.Add(a, v(u(l0))+232))
	cJ = *D(p.Add(a, v(u(l0))+224))
	cK = *D(p.Add(a, v(u(l0))+216))
	cL = *D(p.Add(a, v(u(l0))+208))
	ax = cJ
	ay = cI
	az = cL
	aA = cK
E:
	N = 0
	*I(p.Add(a, v(u(l1))+4)) = N
	O = N
	aB = ax
	aC = ay
	aD = az
	aE = aA
	aj = N
	P = 1
G:
	cn = *I(p.Add(a, v(u(l0))+200))
	if u(cn) <= u(O) {
		w = l1
		goto e
	}
	cM = *D(p.Add(a, v(u(l0))+192))
	cN = *D(p.Add(a, v(u(l0))+184))
	s = 4
	Q = P
	f = 0
	g = aB
	h = aC
	k = aD
	l = aE
H:
	if s != -1 {
		goto I
	}
	x = f & 255
	if 10 <= u(x) {
		goto J
	}
	y = 48
h:
	co = *I(p.Add(a, u(l1)))
	cp = y + f
	*B(p.Add(a, base.MemoryEA(m, v(u(co+aj)), 0, 1))) = b(cp)
	cq = *I(p.Add(a, v(u(l1))+4))
	al = cq + 1
	*I(p.Add(a, v(u(l1))+4)) = al
	cO = *D(p.Add(a, v(u(l0))+184))
	if base.F64_ne(cO, base.F64_mul(base.F64_add(k, l), d(0.5))) != 0 {
		goto K
	}
	cP = *D(p.Add(a, v(u(l0))+192))
	if base.F64_eq(cP, base.F64_mul(base.F64_add(g, h), d(0.5))) != 0 {
		w = l1
		goto e
	}
K:
	am = 1
	O = O + am
	aB = g
	aC = h
	aD = k
	aE = l
	aj = al
	P = P ^ am
	goto G
F:
	cr = *I(p.Add(a, v(u(l0))+44))
	cs = i(*B(p.Add(a, v(u(l0))+40)))
	if cs != 1 {
		goto L
	}
	an = 0
	*I(p.Add(a, v(u(l0))+36)) = an
	*B(p.Add(a, v(u(l0))+40)) = b(an)
	ct = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ct)
	a = m.M
L:
	R = 0
	*B(p.Add(a, v(u(l0))+40)) = b(R)
	*I(p.Add(a, v(u(l0))+36)) = R
	*I(p.Add(a, v(u(l0))+28)) = R
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = cr
	w = l0 + 24
	goto e
I:
	if Q&1 == 0 {
		goto M
	}
	S = base.F64_mul(base.F64_add(g, h), d(0.5))
	if base.F64_lt(cM, S) == 0 {
		goto N
	}
	z = f
	A = S
	C = h
	E = k
	F = l
i:
	s = s + -1
	Q = Q ^ 1
	f = z
	g = A
	h = C
	k = E
	l = F
	goto H
J:
	if !(17 <= u(x)) {
		y = 88
		goto h
	}
	if !(19 <= u(x)) {
		y = 89
		goto h
	}
	if u(x) < 21 {
		goto O
	}
	ak = 91
P:
	y = ak
	goto h
O:
	ak = 90
	goto P
M:
	T = base.F64_mul(base.F64_add(k, l), d(0.5))
	if base.F64_lt(cN, T) == 0 {
		goto Q
	}
	z = f
	A = g
	C = h
	E = T
	F = l
	goto i
N:
	z = i(j(f) | j(i(1)<<(uint(s)%32)))
	A = g
	C = S
	E = k
	F = l
	goto i
Q:
	z = i(j(f) | j(i(1)<<(uint(s)%32)))
	A = g
	C = h
	E = k
	F = T
	goto i
}
func Fn39545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, c, Y, f, g, aY, k, Z, y, aa, e, r, s, z, ab, aZ i
	var a0, a1, a2, a3, a4, a5, ac, a6, a7, a8, a9, ad, ae, ba, E, F i
	var G, af, bb, K, L, N, ag, ah, bc, bd, t, ai, l, O, aj, ak i
	var al, be, bf, P, bg, bh, am, an, ao, bi, bj, ap, bk, aq, bl, bm i
	var A, bn, ar, bo, bp, bq, br, o, bs, bt, bu, bv, C, bw, as, bx i
	var by, at, n, Q, au, av, aw, bz, bA, R, bB, bC, ax, ay, bD, bE i
	var az, bF, aA, bG, bH, aB, bI, aC, bJ, bK, bL, bM, w, bN, bO, bP i
	var aD, bQ, bR, aE, bS, bT, bU, bV, bW, bX, bY, bZ, x, b0, aF, b1 i
	var b2, aG, b3, b4, S, b5, b6, b7, T, b8, b9, U, ca, cb, cc, aH i
	var cd, ce, aI, cf, cg, aJ, ch, ci, V, cj, ck, cl, W, cm, cn, aK i
	var co, cp, cq, cr, cs, aL, ct, cu, aM, cv, cw, aN, cx, cy, aO, cz i
	var q i
	var aP, aQ, aR, X, aS, cA, aT, aU, aV, aW, cB, cC, cD, cE d
	var cF, cG, cH, cI, cJ, cK j
	_, _ = bR, bW
	aX = m.G0
	c = aX - 368
	m.G0 = c
	Y = 24
	f = l1 + Y
	g = l2 + Y
	aY = m.G0
	k = aY - 16
	m.G0 = k
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aP
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, u(k))) = aR
	if base.F64_lt(base.F64_sub(aQ, aP), d(6.283185307179586)) == 0 {
		goto d
	}
	X = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	aS = base.F64_sub(X, aR)
	if base.F64_lt(aS, d(6.283185307179586)) == 0 {
		goto d
	}
	cA = Fn29993(m, k+8, k)
	a = m.M
	aT = *D(p.Add(a, v(u(k))+8))
	aU = base.F64_add(cA, aT)
	if base.F64_gt(aU, aQ) == 0 {
		goto d
	}
	aV = base.F64_add(aS, base.F64_add(aU, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aV, X)), d(3.141592653589793)) != 0 {
		goto i
	}
	aW = aV
j:
	if base.F64_lt(aW, aT) != 0 {
		y = 1
		goto e
	}
d:
	Z = 1
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(cB, cC) != 0 {
		y = Z
		goto e
	}
	cD = *D(p.Add(a, v(u(f))+8))
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(cD, cE) != 0 {
		y = Z
		goto e
	}
	y = 0
e:
	m.G0 = k + 16
	if y != 0 {
		q = 1
		goto c
	}
	aa = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	ab = *I(p.Add(a, v(u(l0))+12))
	aZ = *I(p.Add(a, v(u(l0))+8))
	a0 = *I(p.Add(a, v(u(l0))+4))
	a1 = *I(p.Add(a, u(l0)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if a2 != aa {
		goto k
	}
	a3 = *I(p.Add(a, v(u(l1))+64))
	a4 = *I(p.Add(a, v(u(l1))+68))
	if u(a3+1) < u(a4) {
		q = aa
		goto c
	}
k:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if a5 != 1 {
		goto l
	}
	ac = 1
	a6 = *I(p.Add(a, v(u(l2))+64))
	a7 = *I(p.Add(a, v(u(l2))+68))
	if u(a6+ac) < u(a7) {
		q = ac
		goto c
	}
l:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	a9 = *I(p.Add(a, v(u(l1))+12))
	ad = a8 + a9*44
	ae = *I(p.Add(a, v(u(l1))+16))
	if -1 < ae {
		goto m
	}
	E = ad + 4
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+360)) = G
	af = *I(p.Add(a, v(u(l2))+16))
	if -1 < af {
		goto o
	}
	K = ab + 4
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(c))+356)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+352)) = N
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, u(l1)))
	bc = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = bd
	t = 0
	*I(p.Add(a, v(u(c))+340)) = t
	*I(p.Add(a, v(u(c))+336)) = t
	*I(p.Add(a, v(u(c))+332)) = t
	ai = c + 360
	l = c + 340
	O = c + 336
	aj = c + 332
	ak = c + 348
	al = c + 344
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bf = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = be + (t-bf)*P
	bg = *I(p.Add(a, u(ai)))
	bh = *I(p.Add(a, v(u(l1))+60))
	am = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bg + (t-bh)*P + am
	an = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = an + am
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = an
q:
	ao = *I(p.Add(a, u(l)))
	bi = *I(p.Add(a, u(aj)))
	if ao == bi {
		goto f
	}
	bj = Fn29994(m, ah, ao+-24, l1+P, g, s)
	a = m.M
	if bj == 0 {
		goto f
	}
	ap = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ap + -24
	*I(p.Add(a, u(O))) = ap
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(ak))) = bk + aq
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bl + aq
	goto q
c:
	m.G0 = c + 368
	return q
i:
	aW = X
	goto j
m:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4)))
	E = ba + ae*24
	goto n
o:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 28, 4)))
	K = bb + af*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	bn = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = bn
	Fn30283(m, c+316, A)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = ar
	*I(p.Add(a, v(u(c))+336)) = ar + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bo = *I(p.Add(a, v(u(c))+336))
	bp = *I(p.Add(a, v(u(c))+332))
	if bo == bp {
		q = A
		goto c
	}
	bq = *I(p.Add(a, v(u(c))+340))
	br = Fn29994(m, 0-ah, bq+-24, f, g, s)
	a = m.M
	if br != 0 {
		q = A
		goto c
	}
	o = 0
	*B(p.Add(a, v(u(c))+280)) = b(o)
	bs = 1
	*B(p.Add(a, v(u(c))+276)) = b(bs)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bt = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bt
	bu = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bu
	*I(p.Add(a, v(u(c))+248)) = l1
	bv = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = bv + C
	bw = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bw + C
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = cF
	as = z + 8
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = cG
	bx = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bx
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = by
	*I(p.Add(a, v(u(c))+236)) = o
	*I(p.Add(a, v(u(c))+232)) = o
	*I(p.Add(a, v(u(c))+228)) = o
	at = c + 352
	n = c + 236
	Q = c + 232
	au = c + 228
	av = c + 244
	aw = c + 240
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bA = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bz + (o-bA)*R
	bB = *I(p.Add(a, u(at)))
	bC = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = bB + (o-bC)*R + C
	ax = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = ax + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ax
t:
	ay = *I(p.Add(a, u(n)))
	bD = *I(p.Add(a, u(au)))
	if ay == bD {
		goto g
	}
	bE = Fn29994(m, ag, ay+-24, l2+R, f, s)
	a = m.M
	if bE == 0 {
		goto g
	}
	az = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = az + -24
	*I(p.Add(a, u(Q))) = az
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aA = 1
	*I(p.Add(a, u(av))) = bF + aA
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	*I(p.Add(a, u(aw))) = bG + aA
	goto t
f:
	bm = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(l))) = bm
	goto r
u:
	q = 0
	goto c
v:
	aB = 1
	*B(p.Add(a, v(u(c))+224)) = b(aB)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bI = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bI
	Fn30283(m, c+212, aB)
	a = m.M
	aC = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aC
	*I(p.Add(a, v(u(c))+232)) = aC + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bJ = *I(p.Add(a, v(u(c))+232))
	bK = *I(p.Add(a, v(u(c))+228))
	if bJ == bK {
		goto h
	}
	bL = *I(p.Add(a, v(u(c))+236))
	bM = Fn29994(m, 0-ag, bL+-24, g, f, s)
	a = m.M
	if bM != 0 {
		goto h
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bN = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bN
	bO = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bO
	bP = *I(p.Add(a, v(u(c))+232))
	aD = -24
	*I(p.Add(a, v(u(c))+156)) = bP + aD
	bQ = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bQ + aD
	*I(p.Add(a, v(u(c))+144)) = l2
	cH = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = cH
	cI = *J(p.Add(a, u(as)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cI
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bR = Fn30236(m, c+32)
	a = m.M
	aE = -1
	*I(p.Add(a, v(u(c))+52)) = aE
	*I(p.Add(a, v(u(c))+36)) = a1
	*I(p.Add(a, v(u(c))+108)) = aE
	*I(p.Add(a, v(u(c))+92)) = aZ
	bS = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bS
	cJ = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cJ
	bT = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bT
	cK = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cK
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bV = *I(p.Add(a, u(r)))
	bW = Fn30234(m, c+248, c+144, c, z, s, r)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto x
	}
	bY = *I(p.Add(a, u(r)))
	bZ = *I(p.Add(a, v(u(r))+4))
	x = bY + (bU - bV)
y:
	if x == bZ {
		goto z
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch b0 + -1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
b:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	switch ce + -1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
a:
	x = x + 144
	goto y
g:
	bH = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(n))) = bH
	goto v
h:
	cw = *I(p.Add(a, v(u(c))+340))
	aN = -24
	*I(p.Add(a, v(u(c))+340)) = cw + aN
	cx = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = cx + aN
	cy = *I(p.Add(a, v(u(c))+348))
	aO = 1
	*I(p.Add(a, v(u(c))+348)) = cy + aO
	Fn30283(m, c+316, aO)
	a = m.M
	cz = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = cz + 1
	goto s
x:
	return 0
z:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 9, 1))))
	if cr != 0 {
		goto u
	}
	cs = *I(p.Add(a, v(u(c))+236))
	aL = -24
	*I(p.Add(a, v(u(c))+236)) = cs + aL
	ct = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = ct + aL
	cu = *I(p.Add(a, v(u(c))+244))
	aM = 1
	*I(p.Add(a, v(u(c))+244)) = cu + aM
	Fn30283(m, c+212, aM)
	a = m.M
	cv = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = cv + 1
	goto w
C:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 1))))
	if 246 < u((ca+-58)&255) {
		aH = U
		goto I
	}
	cb = 49
	*B(p.Add(a, v(u(U))+4)) = b(cb)
	cc = *I(p.Add(a, u(e)))
	aH = cc
I:
	cd = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 9, 1))) = b(cd)
	goto b
D:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 1))))
	if 246 < u((b5+-58)&255) {
		T = S
		goto J
	}
	b6 = 49
	*B(p.Add(a, v(u(S))+4)) = b(b6)
	b7 = *I(p.Add(a, u(e)))
	T = b7
J:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if 247 < u((b8+-58)&255) {
		goto b
	}
	b9 = 50
	*B(p.Add(a, u(T))) = b(b9)
	goto b
B:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 1))))
	if 245 < u((b3+-58)&255) {
		goto b
	}
	b4 = 48
	*B(p.Add(a, v(u(aG))+4)) = b(b4)
	goto b
A:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 1))))
	if 245 < u((b1+-58)&255) {
		goto b
	}
	b2 = 48
	*B(p.Add(a, v(u(aF))+4)) = b(b2)
	goto b
G:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 1))))
	if 246 < u((co+-58)&255) {
		goto a
	}
	cp = 49
	*B(p.Add(a, v(u(aK))+4)) = b(cp)
	goto a
H:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 1))))
	if 246 < u((cj+-58)&255) {
		W = V
		goto K
	}
	ck = 49
	*B(p.Add(a, v(u(V))+4)) = b(ck)
	cl = *I(p.Add(a, u(e)))
	W = cl
K:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if 247 < u((cm+-58)&255) {
		goto a
	}
	cn = 50
	*B(p.Add(a, u(W))) = b(cn)
	goto a
F:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 1))))
	if 245 < u((ch+-58)&255) {
		goto a
	}
	ci = 48
	*B(p.Add(a, v(u(aJ))+4)) = b(ci)
	goto a
E:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 1))))
	if 245 < u((cf+-58)&255) {
		goto a
	}
	cg = 48
	*B(p.Add(a, v(u(aI))+4)) = b(cg)
	goto a
}
func Fn40735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bq, c, br, ay, k, w, bs, az, l, x, aA, aB, bt, aC, n, aD i
	var T, U, bu, aE, o, aF, V, W, bv, aG, y, X, bw, Y, K, bx i
	var aH, Z, by, aI, aa, z, bz, aJ, A, bA, aK, ab, bB, bC, aL, ac i
	var aM, ad, bD, aN, C, bE, aO, ae, bF, bG, aP, af, aQ, bH, bI, aR i
	var ag, bJ, bK, bL, aS, ah, bM, bN, aT, ai, bO, bP, bQ, aU, aj, bR i
	var ak, bS, aV, al, bT, bU, aW, am, bV, bW, aX, E, bX, aY, F, an i
	var aZ, a0, ao, a1, a2, bY, a3, G, a4, a5, a6, ap, a7, bZ, a8, q i
	var b0, aq, b1, b2, a9, ba, f, L, b3, bb, ar, b4, bc, H, b5, g i
	var b6, b7, N, as, at, b8, r, b9, ca, cb, cc, O, au, cd, s, ce i
	var cf, cg, ch, P, av, bd, be, Q, bf, ci, cj, ck, cl, bg i
	var cm, cn, co, e, h, j, cp, cq, bh, bi, cr, cs, ct, cu, cv, cw d
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, bj, cI, cJ, cK, cL d
	var cM, cN, cO, cP, cQ, R, cR, cS, t, bk, cT, cU, cV, aw, cW, cX d
	var cY, cZ, bl, bm, bn, c0, bo, S, c1, c2, ax, c3, c4, c5, c6, c7 d
	var bp, c8, c9 d
	bq = m.G0
	c = bq - 112
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = 4614256656552045848
	*J(p.Add(a, v(u(c))+64)) = 4609753056924675352
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = cm
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+48)) = cn
	co = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(c))+40)) = co
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = e
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	br = m.G0
	ay = 16
	k = br - ay
	m.G0 = k
	cp = Fn29860(m, c+48, c+56)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = cp
	*J(p.Add(a, u(k))) = 0
	w = Fn29370(m, k+8, k)
	a = m.M
	m.G0 = k + ay
	bs = m.G0
	az = 16
	l = bs - az
	m.G0 = l
	cq = Fn29860(m, c+40, c+56)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = cq
	*J(p.Add(a, u(l))) = 0
	x = Fn29370(m, l+8, l)
	a = m.M
	m.G0 = l + az
	bh = *D(p.Add(a, v(u(c))+56))
	if base.F64_le(bh, d(0)) != 0 {
		goto m
	}
	bi = d(-3.141592653589793)
n:
	*D(p.Add(a, v(u(c))+24)) = base.F64_add(bh, bi)
	aA = 1
	aB = 0
	if w != 0 {
		T = aB
		U = aA
		goto o
	}
	bt = m.G0
	aC = 16
	n = bt - aC
	m.G0 = n
	cr = Fn29860(m, c+48, c+24)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = cr
	*J(p.Add(a, u(n))) = 0
	aD = Fn29370(m, n+8, n)
	a = m.M
	m.G0 = n + aC
	T = aD
	U = aD
o:
	if x != 0 {
		V = aA
		W = aB
		goto p
	}
	bu = m.G0
	aE = 16
	o = bu - aE
	m.G0 = o
	cs = Fn29860(m, c+40, c+24)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = cs
	*J(p.Add(a, u(o))) = 0
	aF = Fn29370(m, o+8, o)
	a = m.M
	m.G0 = o + aE
	V = aF
	W = aF
p:
	bv = m.G0
	aG = 16
	y = bv - aG
	m.G0 = y
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = base.F64_sub(ct, cu)
	Fn29844(m, y+8)
	a = m.M
	cv = *D(p.Add(a, v(u(y))+8))
	m.G0 = y + aG
	*D(p.Add(a, v(u(c))+16)) = cv
	X = 16
	bw = m.G0
	Y = bw - X
	m.G0 = Y
	K = Fn29441(m, c+X, c+88, Y+15)
	a = m.M
	m.G0 = Y + X
	if K == 0 {
		aa = V
		z = U
		goto q
	}
	*D(p.Add(a, v(u(c))+8)) = base.F64_abs(e)
	bx = m.G0
	aH = 16
	Z = bx - aH
	m.G0 = Z
	by = Fn29441(m, c+8, c+64, Z+15)
	a = m.M
	m.G0 = Z + aH
	aI = V | by | U
	aa = aI
	z = aI
q:
	bz = m.G0
	aJ = 16
	A = bz - aJ
	m.G0 = A
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = base.F64_sub(cw, cx)
	Fn29844(m, A+8)
	a = m.M
	cy = *D(p.Add(a, v(u(A))+8))
	m.G0 = A + aJ
	if base.F64_ne(cy, d(0)) != 0 {
		goto f
	}
	cz = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(c))+8)) = cz
	bA = m.G0
	aK = 16
	ab = bA - aK
	m.G0 = ab
	bB = Fn29441(m, c+8, c+64, ab+15)
	a = m.M
	m.G0 = ab + aK
	cA = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(c))+8)) = cA
	cB = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, u(c))) = base.F64_neg(cB)
	bC = m.G0
	aL = 16
	ac = bC - aL
	m.G0 = ac
	aM = Fn29441(m, c+8, c, ac+15)
	a = m.M
	m.G0 = ac + aL
	if bB != 0 {
		goto r
	}
	if aM == 0 {
		goto f
	}
r:
	if aM != 0 {
		goto s
	}
	ad = base.F64_lt(j, e)
t:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))) = b(ad)
	if ad == 0 {
		goto b
	}
a:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))))
	bg = cl ^ 1
u:
	m.G0 = c + 112
	return bg & 1
m:
	bi = d(3.141592653589793)
	goto n
b:
	*J(p.Add(a, v(u(c))+88)) = 4609753056924675352
	cK = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(c))+64)) = base.F64_abs(cK)
	bS = m.G0
	aV = 16
	al = bS - aV
	m.G0 = al
	bT = Fn29441(m, c+64, c+88, al+15)
	a = m.M
	m.G0 = al + aV
	cL = *D(p.Add(a, v(u(l3))+16))
	*D(p.Add(a, v(u(c))+64)) = base.F64_abs(cL)
	bU = m.G0
	aW = 16
	am = bU - aW
	m.G0 = am
	bV = Fn29441(m, c+64, c+88, am+15)
	a = m.M
	m.G0 = am + aW
	if bT == 0 {
		goto v
	}
	if bV != 0 {
		goto a
	}
v:
	cM = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(c))+64)) = cM
	cN = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(c))+56)) = cN
	cO = *D(p.Add(a, v(u(l3))+8))
	*D(p.Add(a, v(u(c))+48)) = cO
	bW = m.G0
	aX = 16
	E = bW - aX
	m.G0 = E
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = base.F64_sub(cP, cQ)
	Fn29844(m, E+8)
	a = m.M
	R = *D(p.Add(a, v(u(E))+8))
	m.G0 = E + aX
	if K == 0 {
		goto w
	}
	a9 = base.F64_lt(R, d(0))
x:
	if a9 != 0 {
		goto y
	}
	ba = 2
z:
	f = ba
A:
	switch f + 1 {
	case 0, 2:
		goto B
	default:
	}
	if K != 0 {
		goto C
	}
	au = 0
	cd = m.G0
	s = cd - 16
	m.G0 = s
	ce = Fn29296(m, l1, l2)
	a = m.M
	if ce != 0 {
		P = au
		goto c
	}
	cf = Fn29296(m, l1, l3)
	a = m.M
	if cf != 0 {
		P = au
		goto c
	}
	cg = Fn29296(m, l2, l3)
	a = m.M
	if cg != 0 {
		P = au
		goto c
	}
	c6 = Fn40739(m, l2, l1, l0)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = c6
	c7 = Fn40739(m, l2, l3, l0)
	a = m.M
	*D(p.Add(a, u(s))) = c7
	ch = Fn30049(m, s+8, s)
	a = m.M
	P = ch
c:
	m.G0 = s + 16
	Q = P
g:
	if Q != 0 {
		goto D
	}
E:
	bf = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = bf
	ci = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))) = b(ci)
	bg = bf
	goto u
f:
	bD = m.G0
	aN = 16
	C = bD - aN
	m.G0 = C
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = base.F64_sub(cC, cD)
	Fn29844(m, C+8)
	a = m.M
	cE = *D(p.Add(a, v(u(C))+8))
	m.G0 = C + aN
	if base.F64_ne(cE, d(0)) != 0 {
		goto F
	}
	cF = *D(p.Add(a, v(u(l3))+16))
	*D(p.Add(a, v(u(c))+8)) = cF
	bE = m.G0
	aO = 16
	ae = bE - aO
	m.G0 = ae
	bF = Fn29441(m, c+8, c+64, ae+15)
	a = m.M
	m.G0 = ae + aO
	cG = *D(p.Add(a, v(u(l3))+16))
	*D(p.Add(a, v(u(c))+8)) = cG
	cH = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, u(c))) = base.F64_neg(cH)
	bG = m.G0
	aP = 16
	af = bG - aP
	m.G0 = af
	aQ = Fn29441(m, c+8, c, af+15)
	a = m.M
	m.G0 = af + aP
	if bF != 0 {
		goto h
	}
	if aQ != 0 {
		goto h
	}
F:
	if aa&z == 0 {
		goto b
	}
	if K != 0 {
		goto G
	}
	if base.F64_le(h, e) == 0 {
		goto H
	}
	if base.F64_ge(j, e) != 0 {
		goto I
	}
H:
	if base.F64_ge(h, e) == 0 {
		goto a
	}
	if base.F64_le(j, e) == 0 {
		goto a
	}
	if T&W == 0 {
		goto i
	}
	goto a
s:
	ad = base.F64_gt(j, e)
	goto t
h:
	if aQ != 0 {
		goto J
	}
	ak = base.F64_lt(h, e)
K:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))) = b(ak)
	if ak != 0 {
		goto a
	}
	goto b
G:
	bj = *D(p.Add(a, v(u(c))+88))
	if base.F64_le(base.F64_sub(base.F64_sub(bj, h), j), bj) == 0 {
		goto L
	}
	if base.F64_le(h, e)&w != 0 {
		goto j
	}
	if base.F64_le(j, e)&x != 0 {
		goto j
	}
	bI = m.G0
	aR = 16
	ag = bI - aR
	m.G0 = ag
	bJ = Fn29441(m, c+32, c+64, ag+15)
	a = m.M
	m.G0 = ag + aR
	if bJ == 0 {
		goto M
	}
j:
	bK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))) = b(bK)
	goto a
i:
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))) = b(bH)
	goto a
I:
	if T&W != 0 {
		goto a
	}
	goto i
L:
	if base.F64_ge(h, e)&w != 0 {
		goto k
	}
	if base.F64_ge(j, e)&x != 0 {
		goto k
	}
	cJ = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+8)) = base.F64_neg(cJ)
	bN = m.G0
	aT = 16
	ai = bN - aT
	m.G0 = ai
	bO = Fn29441(m, c+32, c+8, ai+15)
	a = m.M
	m.G0 = ai + aT
	if bO == 0 {
		goto N
	}
k:
	bP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))) = b(bP)
	goto a
M:
	if w|x != 0 {
		goto a
	}
	cI = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+8)) = base.F64_neg(cI)
	bL = m.G0
	aS = 16
	ah = bL - aS
	m.G0 = ah
	bM = Fn29441(m, c+32, c+8, ah+15)
	a = m.M
	m.G0 = ah + aS
	if bM != 0 {
		goto b
	}
	goto a
N:
	if w|x != 0 {
		goto a
	}
	bQ = m.G0
	aU = 16
	aj = bQ - aU
	m.G0 = aj
	bR = Fn29441(m, c+32, c+64, aj+15)
	a = m.M
	m.G0 = aj + aU
	if bR != 0 {
		goto b
	}
	goto a
J:
	ak = base.F64_gt(h, e)
	goto K
w:
	bX = m.G0
	aY = 16
	F = bX - aY
	m.G0 = F
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = base.F64_sub(cR, cS)
	Fn29844(m, F+8)
	a = m.M
	t = *D(p.Add(a, v(u(F))+8))
	m.G0 = F + aY
	if z|aa != 0 {
		goto O
	}
	bk = d(0)
	an = base.F64_gt(t, bk)
	aZ = base.F64_lt(t, bk)
	if aZ != 0 {
		goto P
	}
	a0 = 0
Q:
	if an != 0 {
		goto R
	}
	ao = a0
S:
	if base.F64_lt(R, d(0)) != 0 {
		goto T
	}
	a1 = 0
U:
	if base.F64_gt(R, d(0)) != 0 {
		goto V
	}
	a2 = base.B2i32(ao == a1)
W:
	if a2 != 1 {
		goto X
	}
	if base.F64_lt(base.F64_abs(R), base.F64_abs(t)) != 0 {
		a9 = aZ
		goto x
	}
X:
	cT = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+40)) = base.F64_add(cT, d(3.141592653589793))
	bY = m.G0
	a3 = 16
	G = bY - a3
	m.G0 = G
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = base.F64_sub(cU, cV)
	Fn29844(m, G+8)
	a = m.M
	aw = *D(p.Add(a, v(u(G))+8))
	m.G0 = G + a3
	if base.F64_lt(aw, d(0)) != 0 {
		goto Y
	}
	a4 = 0
Z:
	if base.F64_gt(aw, d(0)) != 0 {
		goto aa
	}
	a5 = base.B2i32(ao == a4)
ab:
	if a5 != 1 {
		goto a
	}
	if base.F64_lt(base.F64_abs(aw), base.F64_abs(t)) == 0 {
		goto a
	}
	if base.F64_lt(t, d(0)) != 0 {
		goto ac
	}
	a6 = 2
ad:
	aq = a6
ae:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, v(u(l4))+4)) = b1 - aq
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	*I(p.Add(a, v(u(l4))+12)) = b2 - aq
	goto a
O:
	cW = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+40)) = base.F64_add(cW, d(3.141592653589793))
	if base.F64_lt(t, d(0)) != 0 {
		goto af
	}
	ap = 1
ag:
	if z != 0 {
		goto ah
	}
	a7 = c + 48
ai:
	bZ = m.G0
	a8 = 16
	q = bZ - a8
	m.G0 = q
	cX = Fn29860(m, c+40, a7)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = cX
	*J(p.Add(a, u(q))) = 0
	b0 = Fn29370(m, q+8, q)
	a = m.M
	m.G0 = q + a8
	if b0 == 0 {
		f = ap
		goto A
	}
	aq = ap
	goto ae
P:
	a0 = -1
	goto Q
R:
	ao = 1
	goto S
T:
	a1 = -1
	goto U
V:
	a2 = an
	goto W
Y:
	a4 = -1
	goto Z
aa:
	a5 = an
	goto ab
ac:
	a6 = -2
	goto ad
af:
	ap = -1
	goto ag
ah:
	a7 = c + 56
	goto ai
y:
	ba = -2
	goto z
D:
	if Q*f < 1 {
		goto aj
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = cj + f
aj:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(l4))+8)) = ck + f
	goto a
B:
	cY = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(c))+88)) = cY
	if z != 0 {
		goto ak
	}
	L = l3
al:
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*D(p.Add(a, v(u(c))+64)) = cZ
	b3 = m.G0
	bb = 16
	ar = b3 - bb
	m.G0 = ar
	b4 = Fn29441(m, c+88, c+64, ar+15)
	a = m.M
	m.G0 = ar + bb
	if b4 != 0 {
		goto E
	}
	bc = 10841392
	*I(p.Add(a, v(u(c))+88)) = bc
	*I(p.Add(a, v(u(c))+64)) = bc
	bl = *D(p.Add(a, v(u(L))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = bl
	bm = *D(p.Add(a, v(u(L))+8))
	*D(p.Add(a, v(u(c))+96)) = bm
	*D(p.Add(a, v(u(c))+80)) = bl
	if 0 < f {
		goto am
	}
	bn = d(-0.017453292519943295)
an:
	*D(p.Add(a, v(u(c))+56)) = base.F64_add(bm, bn)
	H = c + 56
	b5 = m.G0
	g = b5 - 16
	m.G0 = g
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_abs(c0)
	*J(p.Add(a, u(g))) = 4614256656552045848
	b6 = Fn29370(m, g+8, g)
	a = m.M
	if b6 != 0 {
		ax = d(3.141592653589793)
		goto d
	}
	bo = d(3.141592653589793)
	S = *D(p.Add(a, u(H)))
	if base.F64_gt(S, bo) == 0 {
		goto ao
	}
	c1 = Fn11973(m, base.F64_add(S, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(H))) = base.F64_add(c1, d(-3.141592653589793))
	*J(p.Add(a, v(u(g))+8)) = -4609115380302729960
	b7 = Fn29370(m, H, g+8)
	a = m.M
	if b7 != 0 {
		ax = bo
		goto d
	}
l:
	m.G0 = g + 16
	c3 = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+72)) = c3
	N = c + 88
	as = c + 64
	at = 0
	b8 = m.G0
	r = b8 - 16
	m.G0 = r
	b9 = Fn29296(m, l1, N)
	a = m.M
	if b9 != 0 {
		O = at
		goto e
	}
	ca = Fn29296(m, l1, as)
	a = m.M
	if ca != 0 {
		O = at
		goto e
	}
	cb = Fn29296(m, N, as)
	a = m.M
	if cb != 0 {
		O = at
		goto e
	}
	c4 = Fn40739(m, N, l1, l0)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = c4
	c5 = Fn40739(m, N, as, l0)
	a = m.M
	*D(p.Add(a, u(r))) = c5
	cc = Fn30049(m, r+8, r)
	a = m.M
	O = cc
e:
	m.G0 = r + 16
	Q = O
	goto g
ak:
	L = l2
	goto al
am:
	bn = d(0.017453292519943295)
	goto an
d:
	*D(p.Add(a, u(H))) = ax
	goto l
ao:
	if base.F64_lt(S, d(-3.141592653589793)) == 0 {
		goto l
	}
	c2 = Fn11973(m, base.F64_add(S, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	ax = base.F64_add(c2, d(3.141592653589793))
	goto d
C:
	av = 0
	bd = base.B2i32(av < f) - base.B2i32(f < av)
	bp = d(3.141592653589793)
	c8 = *D(p.Add(a, v(u(l2))+16))
	c9 = *D(p.Add(a, v(u(l3))+16))
	if base.F64_le(base.F64_sub(base.F64_sub(bp, c8), c9), bp) != 0 {
		goto ap
	}
	be = bd
aq:
	Q = be
	goto g
ap:
	be = av - bd
	goto aq
}
func Fn40813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) float64 {
	a := m.M
	var bB, b, aq, ar, as, bC, c, bD, at, G, bE, e, bF, au, H, K i
	var bG, bH, bI, av, L, aw, ax, ay, az, bJ, aA, n, N, O, P, Q i
	var E, bK, bL, bM, aB, bN, h, aC, bO, s, aD, bP, q, aE, aF, R i
	var bQ, bR, aG, bS, f, bT, aH, S, bU, g, bV, aI, T, U, bW, bX i
	var bY, aJ, V, aK, aL, aM, aN, bZ, aO, o, W, X, Y, Z, F, b0 i
	var b1, b2, aP, b3, k, aQ, b4, t, aR, b5, w, aS, b6, r, aT, aU i
	var aa, b7, b8, aV, aW, aX, ab, aY, aZ, ac i
	var ad, ae, a0, a1, a2, b9, a3, ca, cb, cc, cd, ce, cf, cg, ch, ci d
	var cj, ck, cl, x, a4, cm, a5, cn, co, cp, cq, cr, cs, ct, cu, cv d
	var cw, cx, cy, y, a6, cz, cA, af, ag, ah, ai, cB, cC, cD, cE, cF d
	var cG, cH, cI, a7, a8, a9, cJ, ba, bb, cK, aj, cL, bc, z, cM, bd d
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, be, c1 d
	var bf, bg, bh, c2, c3, c4, bi, c5, bj, c6, c7, c8, c9, da, db, dc d
	var dd, de, df, dg, dh, A, bk, di, bl, dj, dk, dl, dm, dn, do, dp d
	var dq, dr, ds, dt, du, B, dv, bm, dw, dx, ak, al, am, an, dy, dz d
	var dA, dB, dC, dD, dE, dF, bn, bo, bp, dG, bq, br, dH, ao, dI, bs d
	var C, dJ, bt, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW d
	var dX, bu, dY, dZ, d0, d1, d2, d3, d4, d5, ap, bv, bw, d6, d7, d8 d
	var d9, l d
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, bx, em, en, by j
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD j
	var eE, eF, eG, eH, eI, eJ, eK, eL, bz, eM, eN, bA, eO, eP, eQ, eR j
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 j
	bB = m.G0
	b = bB - 224
	m.G0 = b
	aq = 8
	ar = l1 + aq
	as = l0 + aq
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(ad, ae) == 0 {
		goto i
	}
	a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_gt(a0, a1) == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_ge(ad, a2) == 0 {
		goto k
	}
	bC = m.G0
	c = bC - 48
	m.G0 = c
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ea
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = eb
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	a3 = *D(p.Add(a, v(u(l0))+16))
	if base.F64_ge(b9, a3) == 0 {
		goto l
	}
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	if base.F64_ge(a3, ca) == 0 {
		goto m
	}
	cb = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, u(c))) = cb
	cc = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(c))+24)) = cc
	bD = Fn29370(m, c, c+24)
	a = m.M
	if bD == 0 {
		goto n
	}
	at = c + 16
	cd = *D(p.Add(a, v(u(l1))+16))
	ce = *D(p.Add(a, v(u(l0))+16))
	if base.F64_gt(cd, ce) != 0 {
		goto o
	}
	G = l0
p:
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(G+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = ec
	*I(p.Add(a, u(c))) = 10841392
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = ed
	cf = *D(p.Add(a, u(at)))
	cg = *D(p.Add(a, v(u(l5))+8))
	if base.F64_ge(cf, cg) == 0 {
		goto q
	}
	ch = Fn40812(m, c+32, c, l3, l5)
	a = m.M
	x = ch
b:
	m.G0 = c + 48
	l = x
a:
	m.G0 = b + 224
	return l
j:
	d9 = *D(p.Add(a, u(b)))
	l = d9
	goto a
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_ge(ad, bi) == 0 {
		goto r
	}
	bS = m.G0
	f = bS - 48
	m.G0 = f
	eA = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 8))) = eA
	eB = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = eB
	c5 = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_le(c5, bj) == 0 {
		goto s
	}
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_le(bj, c6) == 0 {
		goto t
	}
	c7 = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, u(f))) = c7
	c8 = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(f))+24)) = c8
	bT = Fn29370(m, f, f+24)
	a = m.M
	if bT == 0 {
		goto u
	}
	aH = f + 16
	c9 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	da = *D(p.Add(a, v(u(l0))+16))
	if base.F64_gt(c9, da) != 0 {
		goto v
	}
	S = l0
w:
	eC = *J(p.Add(a, base.MemoryEA(m, v(u(S+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = eC
	*I(p.Add(a, u(f))) = 10841392
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	*J(p.Add(a, v(u(f))+8)) = eD
	db = *D(p.Add(a, u(aH)))
	dc = *D(p.Add(a, v(u(l3))+8))
	if base.F64_le(db, dc) == 0 {
		goto x
	}
	dd = Fn40812(m, f+32, f, l5, l3)
	a = m.M
	A = dd
c:
	m.G0 = f + 48
	l = A
	goto a
k:
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_le(ae, a4) == 0 {
		goto y
	}
	bE = m.G0
	e = bE - 48
	m.G0 = e
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = ee
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = ef
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	a5 = *D(p.Add(a, v(u(l1))+16))
	if base.F64_le(cm, a5) == 0 {
		goto z
	}
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	if base.F64_le(a5, cn) == 0 {
		goto A
	}
	co = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(e))) = co
	cp = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(e))+24)) = cp
	bF = Fn29370(m, e, e+24)
	a = m.M
	if bF == 0 {
		goto B
	}
	au = e + 16
	cq = *D(p.Add(a, v(u(l0))+16))
	cr = *D(p.Add(a, v(u(l1))+16))
	if base.F64_gt(cq, cr) != 0 {
		goto C
	}
	H = l1
D:
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(H+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = eg
	*I(p.Add(a, u(e))) = 10841392
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = eh
	cs = *D(p.Add(a, u(au)))
	ct = *D(p.Add(a, v(u(l2))+8))
	if base.F64_le(cs, ct) == 0 {
		goto E
	}
	cu = Fn40812(m, e+32, e, l4, l2)
	a = m.M
	y = cu
d:
	m.G0 = e + 48
	l = y
	goto a
l:
	cl = Fn40820(m, c+32, l3, l0, l1)
	a = m.M
	x = cl
	goto b
m:
	ck = Fn40820(m, c+32, l5, l0, l1)
	a = m.M
	x = ck
	goto b
n:
	cj = Fn40812(m, c+32, l0, l3, l5)
	a = m.M
	x = cj
	goto b
o:
	G = l1
	goto p
q:
	ci = Fn40820(m, c+32, l5, l0, l1)
	a = m.M
	x = ci
	goto b
y:
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	if base.F64_lt(a0, a6) == 0 {
		goto F
	}
	aW = 16
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(l1+aW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = ei
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(l0+aW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = ej
	K = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4))) = K
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, v(u(b))+184)) = ek
	el = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = el
	*D(p.Add(a, v(u(b))+160)) = a4
	*D(p.Add(a, v(u(b))+152)) = a6
	*D(p.Add(a, v(u(b))+144)) = a2
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(b))+168)) = cz
	bx = 9221120237041090560
	*J(p.Add(a, v(u(b))+136)) = bx
	*J(p.Add(a, v(u(b))+128)) = bx
	*I(p.Add(a, v(u(b))+120)) = K
	em = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = em
	en = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(b))+72)) = en
	bG = Fn40816(m, b+176, b+144, b+120, b+72)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto e
	}
	switch bG {
	case 0:
		l = d(0)
		goto a
	case 1:
		goto G
	default:
	}
	cA = *D(p.Add(a, v(u(b))+128))
	bd = cA
H:
	cN = *D(p.Add(a, u(l5)))
	if base.F64_le(cN, bd) == 0 {
		goto I
	}
	aB = 8
	ab = 80
	es = *J(p.Add(a, base.MemoryEA(m, v(u(l6+aB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+ab)), 0, 8))) = es
	et = *J(p.Add(a, u(l6)))
	*J(p.Add(a, v(u(b))+72)) = et
	bN = m.G0
	h = bN - ab
	m.G0 = h
	cO = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 8))) = cO
	cP = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(h))+40)) = cP
	cQ = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(h))+32)) = cQ
	cR = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(h))+24)) = cR
	cS = *D(p.Add(a, u(l5)))
	*D(p.Add(a, v(u(h))+16)) = cS
	cT = *D(p.Add(a, v(u(l5))+8))
	*D(p.Add(a, v(u(h))+8)) = cT
	Fn40731(m, h+56, h+48, h+40, h+32, h+24, h+16, h+aB, b+72)
	a = m.M
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	m.G0 = h + ab
	l = cU
	goto a
z:
	cy = Fn40820(m, e+32, l4, l1, l0)
	a = m.M
	y = cy
	goto d
A:
	cx = Fn40820(m, e+32, l2, l1, l0)
	a = m.M
	y = cx
	goto d
B:
	cw = Fn40812(m, e+32, l1, l4, l2)
	a = m.M
	y = cw
	goto d
C:
	H = l0
	goto D
E:
	cv = Fn40820(m, e+32, l2, l1, l0)
	a = m.M
	y = cv
	goto d
F:
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	if base.F64_gt(a1, c1) == 0 {
		goto J
	}
	bf = Fn40824(m, l1, l0, l1, l3, l6)
	a = m.M
	bg = Fn40824(m, l0, l1, l0, l2, l6)
	a = m.M
	if base.F64_lt(bg, bf) != 0 {
		goto K
	}
	bh = bf
L:
	l = bh
	goto a
G:
	by = 9221120237041090560
	*J(p.Add(a, v(u(b))+112)) = by
	*J(p.Add(a, v(u(b))+88)) = by
	Fn40817(m, b+176, b+72, l6)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto e
	}
	af = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+64)) = af
	ag = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(b))+56)) = ag
	ah = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+48)) = ah
	ai = *D(p.Add(a, v(u(l0))+16))
	*D(p.Add(a, v(u(b))+40)) = ai
	if base.F64_gt(af, ah) == 0 {
		goto M
	}
	*D(p.Add(a, v(u(b))+48)) = af
	*D(p.Add(a, v(u(b))+64)) = ah
	*D(p.Add(a, v(u(b))+56)) = ai
	*D(p.Add(a, v(u(b))+40)) = ag
M:
	if base.F64_gt(base.F64_add(ag, ai), d(0)) != 0 {
		goto N
	}
	av = 16
O:
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(b+72+av)), 0, 8)))
	*D(p.Add(a, v(u(b))+32)) = cB
	L = 8
	aX = 16
	aw = b + aX
	ax = l6 + L
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = eo
	ep = *J(p.Add(a, u(l6)))
	*J(p.Add(a, v(u(b))+8)) = ep
	ay = 40
	az = 24
	bJ = m.G0
	aA = 80
	n = bJ - aA
	m.G0 = n
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8))) = cC
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	*D(p.Add(a, v(u(n))+24)) = cD
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	*D(p.Add(a, v(u(n))+16)) = cE
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(b+ay)), 0, 8)))
	*D(p.Add(a, v(u(n))+8)) = cF
	Fn30096(m, n+ay, n+32, n+az, n+aX, n+L, b+L)
	a = m.M
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+az)), 0, 8))) = cG
	m.G0 = n + aA
	eq = *J(p.Add(a, u(ax)))
	*J(p.Add(a, u(aw))) = eq
	er = *J(p.Add(a, u(l6)))
	*J(p.Add(a, v(u(b))+8)) = er
	N = b + 64
	O = b + 56
	P = b + 48
	Q = b + 40
	E = b + 32
	bK = Fn29370(m, E, O)
	a = m.M
	if bK == 0 {
		goto P
	}
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	z = cH
g:
	*D(p.Add(a, v(u(b))+128)) = z
	cM = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+136)) = cM
	bd = z
	goto H
e:
	return d(0)
N:
	av = 40
	goto O
P:
	bL = Fn29370(m, E, Q)
	a = m.M
	if bL != 0 {
		cI = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
		z = cI
		goto g
	}
	bM = Fn29370(m, N, P)
	a = m.M
	if bM == 0 {
		goto Q
	}
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	if base.F64_lt(a8, a7) != 0 {
		goto R
	}
	a9 = a8
S:
	z = a9
	goto g
Q:
	cJ = Fn34149(m, O, Q, E, b+24, b+8)
	a = m.M
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	bb = Fn11973(m, base.F64_add(cJ, ba), d(6.283185307179586))
	a = m.M
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	if base.F64_lt(cK, d(0)) != 0 {
		goto T
	}
	aj = bb
U:
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	if base.F64_gt(base.F64_abs(base.F64_sub(ba, cL)), d(3.141592653589793)) != 0 {
		goto V
	}
	bc = aj
W:
	z = bc
	goto g
R:
	a9 = a7
	goto S
T:
	aj = base.F64_add(bb, d(-3.141592653589793))
	goto U
V:
	bc = base.F64_add(aj, d(-3.141592653589793))
	goto W
I:
	aC = b + 120
	bO = m.G0
	s = bO - 16
	m.G0 = s
	aD = 8
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(l6+aD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+aD)), 0, 8))) = eu
	ev = *J(p.Add(a, u(l6)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = ev
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 8)))
	if base.F64_le(cV, cW) == 0 {
		goto X
	}
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 16, 8)))
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	cZ = Fn40148(m, cX, cY, s)
	a = m.M
	be = base.F64_abs(cZ)
Y:
	m.G0 = s + 16
	l = be
	goto a
X:
	c0 = Fn40820(m, s, l4, l0, l1)
	a = m.M
	be = c0
	goto Y
J:
	bP = m.G0
	q = bP - 32
	m.G0 = q
	aE = 8
	aF = l6 + aE
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+24)), 0, 8))) = ew
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8))) = ex
	ey = *J(p.Add(a, u(aF)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+aE)), 0, 8))) = ey
	ez = *J(p.Add(a, u(l6)))
	*J(p.Add(a, u(q))) = ez
	c2 = *D(p.Add(a, v(u(l1))+16))
	c3 = *D(p.Add(a, v(u(l0))+16))
	if base.F64_lt(c2, c3) != 0 {
		goto Z
	}
	R = 1
aa:
	bQ = Fn40825(m, q+16, l0, l1, l4)
	a = m.M
	if R*bQ < 0 {
		aG = l4
		goto ab
	}
	bR = Fn40825(m, q+16, l0, l1, l3)
	a = m.M
	if bR*R < 1 {
		goto ac
	}
	aG = l3
ab:
	c4 = Fn40820(m, q, aG, l0, l1)
	a = m.M
	*D(p.Add(a, u(b))) = c4
ac:
	m.G0 = q + 32
	goto j
K:
	bh = bg
	goto L
Z:
	R = -1
	goto aa
r:
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if base.F64_le(ae, bk) == 0 {
		goto ad
	}
	bU = m.G0
	g = bU - 48
	m.G0 = g
	eE = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 8))) = eE
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = eF
	di = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_ge(di, bl) == 0 {
		goto ae
	}
	dj = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	if base.F64_ge(bl, dj) == 0 {
		goto af
	}
	dk = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, u(g))) = dk
	dl = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(g))+24)) = dl
	bV = Fn29370(m, g, g+24)
	a = m.M
	if bV == 0 {
		goto ag
	}
	aI = g + 16
	dm = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	dn = *D(p.Add(a, v(u(l1))+16))
	if base.F64_gt(dm, dn) != 0 {
		goto ah
	}
	T = l1
ai:
	eG = *J(p.Add(a, base.MemoryEA(m, v(u(T+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = eG
	*I(p.Add(a, u(g))) = 10841392
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	*J(p.Add(a, v(u(g))+8)) = eH
	do = *D(p.Add(a, u(aI)))
	dp = *D(p.Add(a, v(u(l4))+8))
	if base.F64_ge(do, dp) == 0 {
		goto aj
	}
	dq = Fn40812(m, g+32, g, l2, l4)
	a = m.M
	B = dq
f:
	m.G0 = g + 48
	l = B
	goto a
s:
	dh = Fn40820(m, f+32, l5, l0, l1)
	a = m.M
	A = dh
	goto c
t:
	dg = Fn40820(m, f+32, l3, l0, l1)
	a = m.M
	A = dg
	goto c
u:
	df = Fn40812(m, f+32, l0, l5, l3)
	a = m.M
	A = df
	goto c
v:
	S = l1
	goto w
x:
	de = Fn40820(m, f+32, l3, l0, l1)
	a = m.M
	A = de
	goto c
ad:
	dv = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	if base.F64_lt(dv, bm) == 0 {
		goto ak
	}
	aY = 16
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(l0+aY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = eI
	eJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1+aY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = eJ
	U = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 4))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4))) = U
	eK = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, v(u(b))+184)) = eK
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = eL
	*D(p.Add(a, v(u(b))+160)) = bi
	*D(p.Add(a, v(u(b))+152)) = bm
	*D(p.Add(a, v(u(b))+144)) = bk
	dw = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(b))+168)) = dw
	bz = 9221120237041090560
	*J(p.Add(a, v(u(b))+136)) = bz
	*J(p.Add(a, v(u(b))+128)) = bz
	*I(p.Add(a, v(u(b))+120)) = U
	eM = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = eM
	eN = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(b))+72)) = eN
	bW = Fn40816(m, b+176, b+144, b+120, b+72)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto e
	}
	switch bW {
	case 0:
		l = d(0)
		goto a
	case 1:
		goto al
	default:
	}
	dx = *D(p.Add(a, v(u(b))+128))
	bt = dx
am:
	dK = *D(p.Add(a, u(l4)))
	if base.F64_ge(dK, bt) == 0 {
		goto an
	}
	aP = 8
	ac = 80
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(l6+aP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+ac)), 0, 8))) = eS
	eT = *J(p.Add(a, u(l6)))
	*J(p.Add(a, v(u(b))+72)) = eT
	b3 = m.G0
	k = b3 - ac
	m.G0 = k
	dL = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8))) = dL
	dM = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(k))+40)) = dM
	dN = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(k))+32)) = dN
	dO = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(k))+24)) = dO
	dP = *D(p.Add(a, u(l4)))
	*D(p.Add(a, v(u(k))+16)) = dP
	dQ = *D(p.Add(a, v(u(l4))+8))
	*D(p.Add(a, v(u(k))+8)) = dQ
	Fn40731(m, k+56, k+48, k+40, k+32, k+24, k+16, k+aP, b+72)
	a = m.M
	dR = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	m.G0 = k + ac
	l = dR
	goto a
ae:
	du = Fn40820(m, g+32, l2, l1, l0)
	a = m.M
	B = du
	goto f
af:
	dt = Fn40820(m, g+32, l4, l1, l0)
	a = m.M
	B = dt
	goto f
ag:
	ds = Fn40812(m, g+32, l1, l2, l4)
	a = m.M
	B = ds
	goto f
ah:
	T = l0
	goto ai
aj:
	dr = Fn40820(m, g+32, l4, l1, l0)
	a = m.M
	B = dr
	goto f
ak:
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	dZ = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_gt(dY, dZ) == 0 {
		goto ao
	}
	b5 = m.G0
	w = b5 - 16
	m.G0 = w
	aS = 8
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(l6+aS)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+aS)), 0, 8))) = eW
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = eX
	d0 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	d1 = *D(p.Add(a, v(u(l0))+8))
	if base.F64_le(d0, d1) == 0 {
		goto ap
	}
	d2 = *D(p.Add(a, v(u(l0))+16))
	d3 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	d4 = Fn40148(m, d2, d3, w)
	a = m.M
	ap = base.F64_abs(d4)
aq:
	m.G0 = w + 16
	bv = Fn40824(m, l1, l0, l1, l3, l6)
	a = m.M
	if base.F64_lt(bv, ap) != 0 {
		goto ar
	}
	bw = ap
as:
	l = bw
	goto a
al:
	bA = 9221120237041090560
	*J(p.Add(a, v(u(b))+112)) = bA
	*J(p.Add(a, v(u(b))+88)) = bA
	Fn40817(m, b+176, b+72, l6)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto e
	}
	ak = *D(p.Add(a, v(u(l0))+8))
	*D(p.Add(a, v(u(b))+64)) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+56)) = al
	am = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+48)) = am
	an = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(b))+40)) = an
	if base.F64_gt(ak, am) == 0 {
		goto at
	}
	*D(p.Add(a, v(u(b))+48)) = ak
	*D(p.Add(a, v(u(b))+64)) = am
	*D(p.Add(a, v(u(b))+56)) = an
	*D(p.Add(a, v(u(b))+40)) = al
at:
	if base.F64_gt(base.F64_add(al, an), d(0)) != 0 {
		goto au
	}
	aJ = 16
av:
	dy = *D(p.Add(a, base.MemoryEA(m, v(u(b+72+aJ)), 0, 8)))
	*D(p.Add(a, v(u(b))+32)) = dy
	V = 8
	aZ = 16
	aK = b + aZ
	aL = l6 + V
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = eO
	eP = *J(p.Add(a, u(l6)))
	*J(p.Add(a, v(u(b))+8)) = eP
	aM = 40
	aN = 24
	bZ = m.G0
	aO = 80
	o = bZ - aO
	m.G0 = o
	dz = *D(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = dz
	dA = *D(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = dA
	dB = *D(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = dB
	dC = *D(p.Add(a, base.MemoryEA(m, v(u(b+aM)), 0, 8)))
	*D(p.Add(a, v(u(o))+8)) = dC
	Fn30096(m, o+aM, o+32, o+aN, o+aZ, o+V, b+V)
	a = m.M
	dD = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+aN)), 0, 8))) = dD
	m.G0 = o + aO
	eQ = *J(p.Add(a, u(aL)))
	*J(p.Add(a, u(aK))) = eQ
	eR = *J(p.Add(a, u(l6)))
	*J(p.Add(a, v(u(b))+8)) = eR
	W = b + 64
	X = b + 56
	Y = b + 48
	Z = b + 40
	F = b + 32
	b0 = Fn29370(m, F, X)
	a = m.M
	if b0 == 0 {
		goto aw
	}
	dE = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	C = dE
h:
	*D(p.Add(a, v(u(b))+128)) = C
	dJ = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+136)) = dJ
	bt = C
	goto am
au:
	aJ = 40
	goto av
aw:
	b1 = Fn29370(m, F, Z)
	a = m.M
	if b1 != 0 {
		dF = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
		C = dF
		goto h
	}
	b2 = Fn29370(m, W, Y)
	a = m.M
	if b2 == 0 {
		goto ax
	}
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	if base.F64_lt(bo, bn) != 0 {
		goto ay
	}
	bp = bo
az:
	C = bp
	goto h
ax:
	dG = Fn34149(m, X, Z, F, b+24, b+8)
	a = m.M
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	br = Fn11973(m, base.F64_add(dG, bq), d(6.283185307179586))
	a = m.M
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	if base.F64_lt(dH, d(0)) != 0 {
		goto aA
	}
	ao = br
aB:
	dI = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	if base.F64_gt(base.F64_abs(base.F64_sub(bq, dI)), d(3.141592653589793)) != 0 {
		goto aC
	}
	bs = ao
aD:
	C = bs
	goto h
ay:
	bp = bn
	goto az
aA:
	ao = base.F64_add(br, d(-3.141592653589793))
	goto aB
aC:
	bs = base.F64_add(ao, d(-3.141592653589793))
	goto aD
an:
	aQ = b + 120
	b4 = m.G0
	t = b4 - 16
	m.G0 = t
	aR = 8
	eU = *J(p.Add(a, base.MemoryEA(m, v(u(l6+aR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+aR)), 0, 8))) = eU
	eV = *J(p.Add(a, u(l6)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = eV
	dS = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	dT = *D(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 8)))
	if base.F64_ge(dS, dT) == 0 {
		goto aE
	}
	dU = *D(p.Add(a, base.MemoryEA(m, v(u(aQ)), 16, 8)))
	dV = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	dW = Fn40148(m, dU, dV, t)
	a = m.M
	bu = base.F64_abs(dW)
aF:
	m.G0 = t + 16
	l = bu
	goto a
aE:
	dX = Fn40820(m, t, l5, l1, l0)
	a = m.M
	bu = dX
	goto aF
ao:
	b6 = m.G0
	r = b6 - 32
	m.G0 = r
	aT = 8
	aU = l6 + aT
	eY = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 8))) = eY
	eZ = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = eZ
	e0 = *J(p.Add(a, u(aU)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+aT)), 0, 8))) = e0
	e1 = *J(p.Add(a, u(l6)))
	*J(p.Add(a, u(r))) = e1
	d6 = *D(p.Add(a, v(u(l1))+16))
	d7 = *D(p.Add(a, v(u(l0))+16))
	if base.F64_lt(d6, d7) != 0 {
		goto aG
	}
	aa = 1
aH:
	b7 = Fn40825(m, r+16, l0, l1, l2)
	a = m.M
	if aa*b7 < 0 {
		aV = l2
		goto aI
	}
	b8 = Fn40825(m, r+16, l0, l1, l5)
	a = m.M
	if b8*aa < 1 {
		goto aJ
	}
	aV = l5
aI:
	d8 = Fn40820(m, r, aV, l0, l1)
	a = m.M
	*D(p.Add(a, u(b))) = d8
aJ:
	m.G0 = r + 32
	goto j
ap:
	d5 = Fn40820(m, w, l2, l0, l1)
	a = m.M
	ap = d5
	goto aq
ar:
	bw = bv
	goto as
aG:
	aa = -1
	goto aH
}
func Fn44337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, c, ag, ah, ai, D, E, aj, ak, al, am, an, e, ao, ap, aq i
	var k, l, F, ar, G, as, K, n, L, N, at, au, av, aw, ax, ay i
	var az, aA, x, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, y, aX, aY, O, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, a7, f, a8, P, z, Q, a9, ba, R, T, bb i
	var o, bc, V, A, C, bd, q, be, r, bf, W, bg, X, Y, s, bh i
	var d, bi, bj, bk, bl, bm, bn, bo, bp, bq, Z, aa, br, bs, bt, bu i
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, ab i
	var ac, bX, bY, t, bZ, ad, b0, b1, w, b2, b3, g, b4, b5, ae, b6 j
	var b7, b8, b9, ca, cb j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, am, aN, aX, a5, be, bj, bm, bA, bC, bN, bQ, bS, bV
	af = m.G0
	c = af - 1072
	m.G0 = c
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if ag != 42 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11006832
	*I(p.Add(a, v(u(c))+12)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11006644
	ah = Fn15194(m, c+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 4))) = D
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = ac
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 1))) = b(D)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 8))) = ac
	*I(p.Add(a, v(u(c))+16)) = 11006660
	E = c + 16
	aj = Fn15194(m, c+216)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto k
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+372)), 0, 4))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 1))) = b(N)
	*I(p.Add(a, v(u(c))+204)) = 267
	*I(p.Add(a, v(u(c))+200)) = l1
	*I(p.Add(a, v(u(c))+8)) = 11006436
	at = i(*B(p.Add(a, v(u(c))+188)))
	if at != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 896, 8))) = 1
	au = Fn44338(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+400)) = base.I64_extend_i32_u(au)
	*J(p.Add(a, v(u(c))+416)) = 0
	*I(p.Add(a, v(u(c))+412)) = c + 416
	Fn44339(m, l0+92, c+412)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	b6 = *J(p.Add(a, v(u(c))+416))
	*J(p.Add(a, v(u(c))+392)) = b6
	*I(p.Add(a, v(u(c))+416)) = c + 896
	ax = Fn44340(m, E, c+416)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+416)) = c + 400
	az = Fn44340(m, ax, c+416)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+416)) = c + 392
	x = Fn44340(m, az, c+416)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = i(*B(p.Add(a, v(u(c))+380)))
	if aC != 0 {
		goto e
	}
	aD = i(*B(p.Add(a, v(u(c))+188)))
	if aD&1 != 0 {
		goto e
	}
	Fn44341(m, c+416, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+896)) = 0
	aF = i(*B(p.Add(a, v(u(c))+380)))
	if aF != 0 {
		goto f
	}
	aG = i(*B(p.Add(a, v(u(c))+188)))
	if aG&1 != 0 {
		goto f
	}
	aH = *I(p.Add(a, v(u(c))+432))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, c+424)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+400)) = c + 896
	aK = Fn44340(m, x, c+400)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(c))+416))
	*I(p.Add(a, v(u(c))+896)) = aM
	aN = Fn44342(m, aK, c+896)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	*J(p.Add(a, v(u(c))+896)) = 1
	aP = i(*B(p.Add(a, v(u(c))+380)))
	if aP != 0 {
		goto g
	}
	aQ = i(*B(p.Add(a, v(u(c))+188)))
	if aQ&1 != 0 {
		goto g
	}
	aR = *I(p.Add(a, v(u(c))+472))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, c+464)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+400)) = c + 896
	aU = Fn44340(m, x, c+400)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, v(u(c))+456))
	y = 0
l:
	*I(p.Add(a, v(u(c))+896)) = aW + y
	aX = Fn44342(m, aU, c+896)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	O = y + 1
	if O != 16 {
		y = O
		goto l
	}
g:
	Fn44343(m, c+8, 2, c+496)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+896)) = 3
	a0 = i(*B(p.Add(a, v(u(c))+380)))
	if a0 != 0 {
		goto d
	}
	a1 = i(*B(p.Add(a, v(u(c))+188)))
	if a1&1 != 0 {
		goto d
	}
	a2 = *I(p.Add(a, v(u(c))+552))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, c+544)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+400)) = c + 896
	a5 = Fn44340(m, x, c+400)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = i(*B(p.Add(a, v(u(c))+188)))
	if a7 != 0 {
		goto d
	}
	f = *I(p.Add(a, v(u(c))+536))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if P < 0 {
		goto m
	}
	z = P
n:
	Q = *I(p.Add(a, v(u(c))+208))
	a9 = *I(p.Add(a, v(u(c))+204))
	if u(a9) < u(z+Q+i(u((32-base.I32_clz(z))*575)>>12)+1) {
		goto o
	}
	ba = *I(p.Add(a, v(u(c))+200))
	R = ba + Q
	T = 0
	bb = m.G0
	o = bb - 16
	m.G0 = o
	bc = *I(p.Add(a, v(u(f))+4))
	V = i(*S(p.Add(a, v(u(f))+11)))
	if V < T {
		goto p
	}
	A = V
q:
	if 32 < u(A) {
		s = T
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = A
	C = Fn44712(m, R, o+12)
	a = m.M
	bd = *I(p.Add(a, v(u(f))+4))
	q = i(*S(p.Add(a, v(u(f))+11)))
	be = base.B2i32(q < 0)
	if q < 0 {
		goto r
	}
	r = q
s:
	if r == 0 {
		s = C
		goto i
	}
	if r == 0 {
		goto t
	}
	bf = *I(p.Add(a, u(f)))
	if q < 0 {
		goto u
	}
	W = f
v:
	base.MemoryCopy(m, R+C, W, r)
t:
	bg = *I(p.Add(a, v(u(f))+4))
	X = i(*S(p.Add(a, v(u(f))+11)))
	if X < 0 {
		goto w
	}
	Y = X
x:
	s = Y + C
i:
	m.G0 = o + 16
	bh = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = bh + s
	if s != 0 {
		goto d
	}
o:
	d = Fn43633(m, c+896, 273571, 244823, 46, 304192)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 8))) = 1
	bj = Fn8150(m, ah, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto y
	}
	bo = i(*S(p.Add(a, v(u(c))+183)))
	if -1 < bo {
		goto z
	}
	bp = *I(p.Add(a, v(u(c))+172))
	bq = *I(p.Add(a, v(u(c))+180))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
z:
	b8 = *J(p.Add(a, v(u(d))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 8))) = b8
	Z = 0
	*B(p.Add(a, v(u(d))+148)) = b(Z)
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(d))) = aa
	br = *I(p.Add(a, base.MemoryEA(m, v(u(d+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 4))) = br
	*B(p.Add(a, v(u(d))+159)) = b(Z)
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+164)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+188)), 0, 1))) = b(bs)
	bt = *I(p.Add(a, v(u(d))+160))
	*I(p.Add(a, v(u(c))+184)) = bt
	b9 = *J(p.Add(a, v(u(d))+168))
	*J(p.Add(a, v(u(c))+192)) = b9
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aa+-12)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+bu)), 0, 4))) = bv
	*I(p.Add(a, v(u(d))+12)) = 9686584
	bw = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(d))+8)) = bw
	bx = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < bx {
		goto A
	}
	by = *I(p.Add(a, v(u(d))+44))
	bz = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, by, bz&2147483647)
	a = m.M
A:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	bA = Fn8423(m, d+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn8075(m, d+64)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
d:
	Fn44343(m, c+8, 4, c+576)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn44343(m, c+8, 5, c+616)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn44345(m, c+8, 6, c+656)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn44345(m, c+8, 7, c+696)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn44345(m, c+8, 8, c+736)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn44346(m, c+8, 9, c+776)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn44346(m, c+8, 10, c+816)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn44345(m, c+8, 11, c+856)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bS = Fn44347(m, c+416)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
e:
	bU = *I(p.Add(a, v(u(c))+208))
	bV = Fn44335(m, c+8)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	ab = bU
B:
	m.G0 = c + 1072
	return ab
j:
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(t)
	bZ = j(v(t) >> 32)
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+4)), 0, 2))) = h(bZ)
	if t == bY {
		goto C
	}
	ad = 36028797018963968
D:
	b0 = j(v(ad|t&36028797018963967) >> 48)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+6)), 0, 1))) = b(b0)
	b1 = *J(p.Add(a, v(u(l0))+136))
	w = *J(p.Add(a, v(u(l0))+128))
	if b1 != w {
		goto E
	}
	e = l1 + 7
F:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8)))
	if 250 < v(g) {
		goto G
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(g)
	k = 1
h:
	l = e + k
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	ar = *I(p.Add(a, v(u(l0))+204))
	if F == ar {
		goto H
	}
	G = -2147483648
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = G | F&2147483647
	as = *I(p.Add(a, v(u(l0))+208))
	K = *I(p.Add(a, v(u(l0))+204))
	if as != K {
		goto J
	}
	n = l + 4
K:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	if ae == 0 {
		L = n
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = ae
	L = n + 8
L:
	ab = L - l1
	goto B
c:
	return 0
k:
	al = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn44336(m, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto c
C:
	ad = 0
	goto D
E:
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 4))) = u(w)
	b2 = j(v(w) >> 48)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+13)), 0, 1))) = b(b2)
	b3 = j(v(w) >> 32)
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+11)), 0, 2))) = h(b3)
	e = l1 + 14
	goto F
G:
	if !(65535 < v(g)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(g)
		ao = 252
		*B(p.Add(a, u(e))) = b(ao)
		k = 3
		goto h
	}
	if !(16777215 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(g)
		ap = 253
		*B(p.Add(a, u(e))) = b(ap)
		b4 = j(v(g) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(b4)
		b5 = j(v(g) >> 8)
		*B(p.Add(a, v(u(e))+2)) = b(b5)
		k = 4
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 8))) = g
	aq = 254
	*B(p.Add(a, u(e))) = b(aq)
	k = 9
	goto h
H:
	G = 0
	goto I
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = K
	n = l + 8
	goto K
b:
	bP = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = Fn44335(m, c+8)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto c
a:
	bM = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = Fn44347(m, c+416)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto b
m:
	z = a8
	goto n
p:
	A = bc
	goto q
r:
	r = bd
	goto s
u:
	W = bf
	goto v
w:
	Y = bg
	goto x
y:
	bl = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = Fn43635(m, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
}
func Fn45984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bc, l, bd, be, bf, ac, bg, n, bh, bi, bj, bk, bl, bm, bn, g i
	var ad, ae, bo, bp, af, bq, s, E, ag, F, G, K, t, ah, ai, br i
	var aj, L, ak, N, O, P, w, al, am, bs, an, bt, Q, bu, ao, bv i
	var o, bw, R, bx, x, by, T, ap, y, bz, U, bA, aq, bB, c, bC i
	var z, bD, ar, bE, as, bF, A, bG, V, bH, at, bI, e, au, av, bJ i
	var bK, bL, aw, ax, ay, bM, bN, az, aA, bO, bP, aB, aC, aD, aE, bQ i
	var aF, aG, aH, aI, aJ, aK, bR, aL, bS, bT, d, bU, C, bV, aM, bW i
	var aN, bX, D, bY, W, bZ, aO, b0, f, aP, aQ, b1, b2, b3, aR, aS i
	var aT, b4, b5, aU, b6, aV, b7, aW, aX, aY, aZ, b8, a0, a1, a2, a3 i
	var a4, a5, b9, a6, ca, cb, cc, cd, X, Y, ce, cf, r, cg, a7, Z i
	var ch, ci, cj, ck, a8, cl, aa, q, a9, ab, cm, cn, co, cp, cq, cr i
	var cs, ct, cu, ba i
	var cv, cw, bb, cx, cy, cz, cA, cB, cC j
	_, _, _, _, _ = bD, bG, bV, bY, cs
	bc = m.G0
	l = bc - 1216
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	bd = 0
	*B(p.Add(a, v(u(l0))+8)) = b(bd)
	be = m.G1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+384)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = bf
	ac = Fn9012(m, 9272)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	n = Fn24075(m, ac, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 3380, 4))) = l + 1212
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 1212, 4))) = n
	bj = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bj+384)), 0, 4))) = n
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4404, 1))) = b(bk)
	bl = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+380)), 0, 4))) = n + 12
	bm = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 6204, 4))) = bm
	bn = *I(p.Add(a, v(u(l))+1212))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4260, 4)))
	ad = 228328
	ae = 61366
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 1))))
	if bp != 1 {
		goto j
	}
	af = 0
	*I(p.Add(a, v(u(g))+72)) = af
	*B(p.Add(a, v(u(g))+76)) = b(af)
	bq = *I(p.Add(a, v(u(g))+60))
	Fn9058(m, bq)
	a = m.M
j:
	s = 0
	*B(p.Add(a, v(u(g))+76)) = b(s)
	*I(p.Add(a, v(u(g))+72)) = s
	*I(p.Add(a, v(u(g))+64)) = s
	*I(p.Add(a, v(u(g))+60)) = 9359917
	*I(p.Add(a, v(u(g))+68)) = bo
	E = Fn9478(m, ad)
	a = m.M
	if E == s {
		goto k
	}
	ag = 95
	if u(E) < u(ag) {
		goto l
	}
	F = ag
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 196, 4))) = F
	G = ad
	K = F
	t = g + 100
n:
	if K == 0 {
		goto o
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ah)
	ai = 1
	if ah != 0 {
		G = G + ai
		K = K + -1
		t = t + ai
		goto n
	}
b:
	L = Fn9478(m, ae)
	a = m.M
	if L == 0 {
		goto p
	}
	ak = 255
	if u(L) < u(ak) {
		goto q
	}
	N = ak
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 820, 4))) = N
	O = N
	P = ae
	w = g + 564
s:
	if O == 0 {
		goto t
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(al)
	am = 1
	if al != 0 {
		O = O + -1
		P = P + am
		w = w + am
		goto s
	}
c:
	bt = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 853, 1))) = b(bt)
	*I(p.Add(a, v(u(g))+824)) = 2147483647
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 872, 4)))
	if Q == 0 {
		goto d
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4260, 4)))
	if bu != g {
		goto d
	}
	ao = 1
	base.AtomicStore32_8(m, Q, i(9081), ao)
	bv = *I(p.Add(a, v(u(g))+872))
	base.AtomicStore32_8(m, bv, i(9082), ao)
d:
	o = *I(p.Add(a, v(u(l))+1212))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 6224, 4))) = 256
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	R = Fn20551(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, v(u(o))+3124)) = o + 4444
	*I(p.Add(a, v(u(o))+3120)) = R
	*I(p.Add(a, v(u(o))+1712)) = R
	*I(p.Add(a, v(u(o))+v(k[4]))) = R
	x = *I(p.Add(a, v(u(l))+1212))
	by = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 5172, 2))) = h(by)
	*I(p.Add(a, u(l0))) = x
	cw = *J(p.Add(a, v(u(x))+1440))
	*J(p.Add(a, v(u(x))+1440)) = cw&-786689 | 524288
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	bb = base.I64_extend_i32_u(T) * 1200
	if base.I32_wrap_i64(j(v(bb)>>32)) != 0 {
		goto u
	}
	ap = base.I32_wrap_i64(bb)
v:
	y = Fn9014(m, ap)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if T == 0 {
		goto w
	}
	U = y
x:
	bA = Fn12388(m, U)
	a = m.M
	aq = 1200
	if bA+aq != y+T*1200 {
		U = U + aq
		goto x
	}
w:
	*I(p.Add(a, v(u(l0))+12)) = y
	bB = *I(p.Add(a, v(u(l0))+76))
	c = y + bB*1200
	bC = *I(p.Add(a, v(u(l0))+48))
	z = i(*S(p.Add(a, v(u(l0))+59)))
	bD = base.B2i32(z < 0)
	if z < 0 {
		goto y
	}
	ar = l0 + 48
z:
	bE = *I(p.Add(a, v(u(l0))+52))
	if z < 0 {
		goto A
	}
	as = z
B:
	bF = *I(p.Add(a, v(u(l0))+60))
	A = i(*S(p.Add(a, v(u(l0))+71)))
	bG = base.B2i32(A < 0)
	if A < 0 {
		goto C
	}
	V = l0 + 60
D:
	bH = *I(p.Add(a, v(u(l0))+64))
	if A < 0 {
		goto E
	}
	at = A
F:
	bI = *I(p.Add(a, v(u(l0))+16))
	e = Fn15140(m, l+8, ar, as, V, at, V, bI)
	a = m.M
	base.MemoryCopy(m, c, e, i(252))
	au = 252
	base.MemoryCopy(m, c+au, e+au, i(128))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 388, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = av
	bJ = *I(p.Add(a, v(u(e))+380))
	*I(p.Add(a, v(u(c))+380)) = bJ
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 392, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 1))) = b(bK)
	bL = *I(p.Add(a, v(u(e))+384))
	if av != 0 {
		goto G
	}
	aw = c + 380
H:
	*I(p.Add(a, v(u(c))+384)) = aw
	ax = 400
	base.MemoryCopy(m, c+ax, e+ax, i(210))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 620, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = ay
	bM = *I(p.Add(a, v(u(e))+612))
	*I(p.Add(a, v(u(c))+612)) = bM
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 624, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 2))) = h(bN)
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = cx
	az = 636
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(e+az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+az)), 0, 8))) = cy
	aA = 644
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e+aA)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aA)), 0, 4))) = bO
	bP = *I(p.Add(a, v(u(e))+616))
	if ay != 0 {
		goto I
	}
	aB = c + 612
J:
	*I(p.Add(a, v(u(c))+616)) = aB
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 654, 1))))
	if u(aC+-5) < 4 {
		goto K
	}
	if aC != 15 {
		goto L
	}
K:
	aD = i(*H(p.Add(a, v(u(e))+648)))
	aE = i(*H(p.Add(a, v(u(e))+652)))
	aG = aD + aE + 1
	aH = aE
	aI = aD
M:
	aJ = aG & 65535
	if aJ == 0 {
		goto N
	}
	aK = 654
	base.MemoryCopy(m, c+aK, e+aK, aJ)
N:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 2))) = h(aI)
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 2))) = h(aH)
	bR = i(*H(p.Add(a, v(u(e))+650)))
	*H(p.Add(a, v(u(c))+650)) = h(bR)
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 1044, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1044, 8))) = cz
	aL = 1052
	base.MemoryCopy(m, c+aL, e+aL, i(144))
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, v(u(c))+572)) = 1
	bS = *I(p.Add(a, v(u(l0))+12))
	bT = *I(p.Add(a, v(u(l0))+72))
	d = bS + bT*1200
	bU = *I(p.Add(a, v(u(l0))+20))
	C = i(*S(p.Add(a, v(u(l0))+31)))
	bV = base.B2i32(C < 0)
	if C < 0 {
		goto O
	}
	aM = l0 + 20
P:
	bW = *I(p.Add(a, v(u(l0))+24))
	if C < 0 {
		goto Q
	}
	aN = C
R:
	bX = *I(p.Add(a, v(u(l0))+32))
	D = i(*S(p.Add(a, v(u(l0))+43)))
	bY = base.B2i32(D < 0)
	if D < 0 {
		goto S
	}
	W = l0 + 32
T:
	bZ = *I(p.Add(a, v(u(l0))+36))
	if D < 0 {
		goto U
	}
	aO = D
V:
	b0 = *I(p.Add(a, v(u(l0))+16))
	f = Fn15140(m, l+8, aM, aN, W, aO, W, b0)
	a = m.M
	base.MemoryCopy(m, d, f, i(252))
	aP = 252
	base.MemoryCopy(m, d+aP, f+aP, i(128))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 388, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 388, 4))) = aQ
	b1 = *I(p.Add(a, v(u(f))+380))
	*I(p.Add(a, v(u(d))+380)) = b1
	b2 = *I(p.Add(a, v(u(f))+384))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 392, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 1))) = b(b3)
	if aQ != 0 {
		goto W
	}
	aR = d + 380
X:
	*I(p.Add(a, v(u(d))+384)) = aR
	aS = 400
	base.MemoryCopy(m, d+aS, f+aS, i(210))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 620, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 620, 4))) = aT
	b4 = *I(p.Add(a, v(u(f))+612))
	*I(p.Add(a, v(u(d))+612)) = b4
	b5 = *I(p.Add(a, v(u(f))+616))
	if aT != 0 {
		goto Y
	}
	aU = d + 612
Z:
	*I(p.Add(a, v(u(d))+616)) = aU
	b6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 624, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 624, 2))) = h(b6)
	aV = 644
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f+aV)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aV)), 0, 4))) = b7
	aW = 636
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(f+aW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+aW)), 0, 8))) = cA
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 628, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 8))) = cB
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 654, 1))))
	if u(aX+-5) < 4 {
		goto aa
	}
	if aX != 15 {
		goto ab
	}
aa:
	aY = i(*H(p.Add(a, v(u(f))+648)))
	aZ = i(*H(p.Add(a, v(u(f))+652)))
	a1 = aZ
	a2 = aY
	a3 = aY + aZ + 1
ac:
	a4 = a3 & 65535
	if a4 == 0 {
		goto ad
	}
	a5 = 654
	base.MemoryCopy(m, d+a5, f+a5, a4)
ad:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 648, 2))) = h(a2)
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 652, 2))) = h(a1)
	b9 = i(*H(p.Add(a, v(u(f))+650)))
	*H(p.Add(a, v(u(d))+650)) = h(b9)
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1044, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1044, 8))) = cC
	a6 = 1052
	base.MemoryCopy(m, d+a6, f+a6, i(144))
	*I(p.Add(a, v(u(d))+4)) = c
	*I(p.Add(a, u(d))) = c
	*I(p.Add(a, v(u(d))+572)) = 1
	ca = *I(p.Add(a, u(l0)))
	cb = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l))+8)) = 10282684
	cc = Fn23974(m, ca, cb, 2059, l+8)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto e
	}
	X = *I(p.Add(a, v(u(d))+100))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 364, 4)))
	cf = *I(p.Add(a, v(u(l0))+44))
	if u(ce) < u(cf) {
		goto e
	}
	r = *I(p.Add(a, v(u(c))+100))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a7 = cg + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 344, 4))) = a7
	*I(p.Add(a, v(u(r))+340)) = a7
	Z = *I(p.Add(a, v(u(r))+4))
	if Z == 0 {
		aa = Y
		q = X
		goto f
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1706, 1))))
	if ch&1 == 0 {
		aa = Y
		q = X
		goto f
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 152, 4)))
	m.T0[cj].(func(*base.Module, i))(m, Z)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(d))+100))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	aa = cl
	q = a8
f:
	a9 = aa + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 344, 4))) = a9
	*I(p.Add(a, v(u(q))+340)) = a9
	ab = *I(p.Add(a, v(u(q))+4))
	if ab == 0 {
		goto g
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1706, 1))))
	if cm&1 == 0 {
		goto g
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 152, 4)))
	m.T0[co].(func(*base.Module, i))(m, ab)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
g:
	cq = i(*B(p.Add(a, v(u(l0))+8)))
	if cq != 0 {
		goto h
	}
	ba = 0
ae:
	m.G0 = l + 1216
	return ba & 1
i:
	bi = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	Fn9018(m, ac, 9272)
	a = m.M
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
a:
	return 0
k:
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 196, 4))) = aj
	*B(p.Add(a, v(u(g))+100)) = b(aj)
	goto b
l:
	F = E
	goto m
o:
	br = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(br)
	goto b
p:
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 820, 4))) = an
	*B(p.Add(a, v(u(g))+564)) = b(an)
	goto c
q:
	N = L
	goto r
t:
	bs = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(bs)
	goto c
u:
	ap = -1
	goto v
y:
	ar = bC
	goto z
A:
	as = bE
	goto B
C:
	V = bF
	goto D
E:
	at = bH
	goto F
G:
	aw = bL
	goto H
I:
	aB = bP
	goto J
L:
	bQ = i(*H(p.Add(a, v(u(e))+652)))
	aF = i(*H(p.Add(a, v(u(e))+648)))
	aG = aF
	aH = bQ
	aI = aF
	goto M
O:
	aM = bU
	goto P
Q:
	aN = bW
	goto R
S:
	W = bX
	goto T
U:
	aO = bZ
	goto V
W:
	aR = b2
	goto X
Y:
	aU = b5
	goto Z
ab:
	b8 = i(*H(p.Add(a, v(u(f))+652)))
	a0 = i(*H(p.Add(a, v(u(f))+648)))
	a1 = b8
	a2 = a0
	a3 = a0
	goto ac
h:
	cs = Fn45980(m, l0, 1, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = i(*B(p.Add(a, v(u(l0))+8)))
	ba = cu
	goto ae
e:
	cr = 1
	*B(p.Add(a, v(u(l0))+8)) = b(cr)
	goto h
}
func Fn46330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, c, ac, ad, ae, af, ag, ah, w, n, e, k, x, y, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, z, A, aL, C, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, f, a0, a1 i
	var a2, a3, a4, a5, a6, a7, a8, D, a9, l, o, ba, bb, bc, E, bd i
	var be, bf, bg, bh, q, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, F, G, bw, K, r, L, bx, by, N, O, bz, P, s i
	var Q, R, T, V, W, bA, X, t, Y i
	var d, Z, aa, g, bB, bC, bD, bE, bF j
	_, _ = a2, bx
	ab = m.G0
	c = ab - 2464
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	ad = Fn46339(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 76, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, l2, ad)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 1))) = b(w)
	*I(p.Add(a, v(u(c))+720)) = w
	*J(p.Add(a, v(u(c))+712)) = 0
	base.MemoryFill(m, c+624, i(0), i(84))
	base.MemoryFill(m, c+728, i(0), i(84))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2348, 4))) = n
	*H(p.Add(a, v(u(c))+828)) = h(n)
	*I(p.Add(a, v(u(c))+824)) = n
	*J(p.Add(a, v(u(c))+816)) = -1
	base.MemoryFill(m, c+832, i(0), i(1514))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2376)), 0, 1))) = b(e)
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2396)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2404)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2416)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2421)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2440)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2448)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2456)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2368, 8))) = d
	Z = 2199023256064
	*J(p.Add(a, v(u(c))+2360)) = Z
	k = 18399584
	*I(p.Add(a, v(u(c))+2356)) = k
	*I(p.Add(a, v(u(c))+2352)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2384, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2388, 8))) = d
	x = 4192
	*I(p.Add(a, v(u(c))+2380)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2408, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2432, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+60)) = d
	*J(p.Add(a, v(u(c))+52)) = Z
	*I(p.Add(a, v(u(c))+48)) = k
	*I(p.Add(a, v(u(c))+44)) = k
	*I(p.Add(a, v(u(c))+40)) = e
	*J(p.Add(a, v(u(c))+32)) = d
	*I(p.Add(a, v(u(c))+76)) = e
	*J(p.Add(a, v(u(c))+80)) = d
	*I(p.Add(a, v(u(c))+72)) = x
	base.MemoryFill(m, c+128, i(0), i(69))
	base.MemoryFill(m, c+200, i(0), i(68))
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 11021384, 8)))
	*J(p.Add(a, v(u(c))+276)) = aa
	*J(p.Add(a, v(u(c))+268)) = aa
	base.MemoryFill(m, c+288, i(0), i(137))
	base.MemoryFill(m, c+428, i(0), i(65))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 1))) = b(y)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+528)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+536)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 1))) = b(y)
	*J(p.Add(a, v(u(c))+496)) = g
	*J(p.Add(a, v(u(c))+520)) = g
	base.MemoryFill(m, c+548, i(0), i(69))
	*I(p.Add(a, v(u(c))+668)) = l0
	ai = 1
	*B(p.Add(a, v(u(c))+509)) = b(ai)
	*I(p.Add(a, v(u(c))+624)) = c + 32
	Fn46340(m, c+20, c+624, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 84, 4)))
	m.T0[al].(func(*base.Module, i, i))(m, l2, c+20)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	aq = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aq {
		goto g
	}
	ar = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, ar)
	a = m.M
g:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 81, 1))))
	at = *I(p.Add(a, u(l2)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 92, 4)))
	m.T0[au].(func(*base.Module, i, i))(m, l2, as)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 82, 1))))
	ax = *I(p.Add(a, u(l2)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 100, 4)))
	m.T0[ay].(func(*base.Module, i, i))(m, l2, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn16374(m, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 108, 4)))
	m.T0[aD].(func(*base.Module, i, i))(m, l2, aA)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	aF = Fn46341(m, l1, c+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto h
	}
	aH = *I(p.Add(a, v(u(c))+16))
	aI = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 116, 4)))
	m.T0[aJ].(func(*base.Module, i, i))(m, l2, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
h:
	z = *I(p.Add(a, v(u(l1))+28))
	switch z {
	case 0:
		goto i
	case 1, 2, 3:
		goto c
	case 4, 5:
		goto j
	default:
	}
	if z != 246 {
		goto c
	}
i:
	aL = *I(p.Add(a, v(u(l1))+32))
	C = aL
k:
	aM = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 124, 4)))
	m.T0[aN].(func(*base.Module, i, i))(m, l2, C)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(c))+12)) = 0
	aP = Fn46342(m, l1, c+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto l
	}
	aR = *I(p.Add(a, v(u(c))+12))
	aS = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 140, 4)))
	m.T0[aT].(func(*base.Module, i, i))(m, l2, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
l:
	aV = *I(p.Add(a, v(u(l1))+28))
	if aV != 255 {
		goto d
	}
	aW = *I(p.Add(a, u(l2)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 156, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = Fn11138(m, c+20, 389467)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(l1))+68))
	a2 = Fn46332(m, aY, f, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto m
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a7 {
		goto d
	}
	a8 = *I(p.Add(a, u(f)))
	Fn9058(m, a8)
	a = m.M
d:
	D = *I(p.Add(a, v(u(l1))+44))
	if D == 0 {
		goto e
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	l = a9
	o = 0
n:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if ba == 0 {
		goto e
	}
	bb = *I(p.Add(a, u(l2)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 164, 4)))
	E = m.T0[bc].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, u(l)))
	bf = *I(p.Add(a, v(u(l1))+44))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 12, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+o<<2)), 0, 4)))
	q = Fn18321(m, c+20, be, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 16, 4)))
	m.T0[bk].(func(*base.Module, i, i))(m, E, q)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto o
	}
	bp = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bp {
		goto p
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, bq)
	a = m.M
p:
	l = l + 4
	o = o + 1
	goto n
b:
	return
q:
	N = *I(p.Add(a, v(u(c))+40))
	if N == 0 {
		goto r
	}
	O = 0
	*I(p.Add(a, v(u(c))+40)) = O
	bz = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+52)) = bz
	*I(p.Add(a, v(u(c))+64)) = O
	P = 18399584
	*I(p.Add(a, v(u(c))+48)) = P
	*I(p.Add(a, v(u(c))+44)) = P
	s = N
s:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, s)
	a = m.M
	if Q != 0 {
		s = Q
		goto s
	}
r:
	R = *I(p.Add(a, v(u(c))+2408))
	T = 0
	*I(p.Add(a, v(u(c))+2408)) = T
	if R == T {
		goto t
	}
	Fn9058(m, R)
	a = m.M
t:
	V = *I(p.Add(a, v(u(c))+2348))
	if V == 0 {
		goto u
	}
	W = 0
	*I(p.Add(a, v(u(c))+2348)) = W
	bA = *I(p.Add(a, v(u(c))+2364))
	*I(p.Add(a, v(u(c))+2360)) = bA
	*I(p.Add(a, v(u(c))+2372)) = W
	X = 18399584
	*I(p.Add(a, v(u(c))+2356)) = X
	*I(p.Add(a, v(u(c))+2352)) = X
	t = V
v:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, t)
	a = m.M
	if Y != 0 {
		t = Y
		goto v
	}
u:
	m.G0 = c + 2464
	return
a:
	bv = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if F == 0 {
		goto w
	}
	G = 0
	*I(p.Add(a, v(u(c))+40)) = G
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, v(u(c))+52)) = bw
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = G
	K = 18399584
	*I(p.Add(a, v(u(c))+48)) = K
	*I(p.Add(a, v(u(c))+44)) = K
	r = F
x:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if L != 0 {
		r = L
		goto x
	}
w:
	bx = Fn14699(m, c+624)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto b
f:
	an = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < ao {
		goto y
	}
	ap = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, ap)
	a = m.M
y:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto a
j:
	A = *I(p.Add(a, v(u(l1))+32))
	if A != 31 {
		C = A
		goto k
	}
	goto c
m:
	a4 = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a5 {
		goto z
	}
	a6 = *I(p.Add(a, u(f)))
	Fn9058(m, a6)
	a = m.M
z:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
e:
	br = *I(p.Add(a, v(u(l1))+60))
	bE = j(*U(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4))))
	bs = *I(p.Add(a, u(l2)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 148, 4)))
	m.T0[bt].(func(*base.Module, i, j))(m, l2, bE)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto q
o:
	bm = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < bn {
		goto A
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, bo)
	a = m.M
A:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
}
func Fn53069(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var R, aN, c, aO, aP, T, aQ, aR, aS, aT, W, X, Y, aU, aV, aW i
	var g, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, l, a7, a8, a9, ba i
	var bb, bc, bd, Z, be, y, bf, bg, bh, aa, bi, bj, e, bk, r, ab i
	var bl, ac, ad, ae, af, bm, ag, z, ah, bn, bo, bp, A, C, D, ai i
	var aj, E, bq, br, ak, f, al, bs, am, bt, an, ao, bu, bv, bw, ap i
	var bx, aq, ar, as, at, by, bz, au, bA, n, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, F, av, bL, d, bM, bN, bO, aw, ax, ay, bP, bQ i
	var G, bR, bS, bT, az, bU, bV, bW, bX, aA, bY, aB, aC, bZ, b0, b1 i
	var b2, o, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, K i
	var aD, cg, ch, L, N, ci, s, cj, ck, cl, cm, cn, t, co, cp, cq i
	var cr, cs, ct, w, cu, aE, cv, cw, q i
	var cx, cy, cz, O, cA, cB, cC, cD, cE, P, aF, aG, cF, cG, cH, aH j
	var cI, cJ, aI, x, cK, cL, aJ, aK, Q, cM, aL, cN, aM, cO, cP j
	_, _, _, _, _, _, _, _ = aO, a8, bJ, bR, b4, cq, cs, cv
	R = 0
	aN = m.G0
	c = aN - 1312
	m.G0 = c
	aO = Fn26991(m, c+16, 643, l0, l1, R, R, c+15)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	T = 1
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if aQ != 0 {
		q = T
		goto c
	}
	aR = Fn52861(m, c+672, c+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR == 0 {
		q = T
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	aT = m.G1
	W = aT + 384
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = Fn52955(m, c+672)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if Y != 0 {
		d = Y
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1224, 4))) = 0
	aV = Fn58375(m, l0, l1, c+1200)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto d
	}
	g = Fn11138(m, c+1232, 459957)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 40, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, l3, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto k
	}
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a5 {
		goto l
	}
	a6 = *I(p.Add(a, u(g)))
	Fn9058(m, a6)
	a = m.M
l:
	if a0 == 0 {
		goto m
	}
	l = Fn11138(m, c+1232, 459957)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn46405(m, l3, l, c+1196)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto n
	}
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bf {
		goto o
	}
	bg = *I(p.Add(a, u(l)))
	Fn9058(m, bg)
	a = m.M
o:
	bh = *I(p.Add(a, v(u(c))+1196))
	aa = bh
p:
	bi = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	e = Fn53429(m, bj, aa, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	r = c + 1188
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1194)), 0, 1))))
	ac = i(u(ab)>>6) & 15
	if ac != 0 {
		goto q
	}
	ad = 16384
r:
	ae = ad & 130560
	af = bl<<16&-131072 | ae
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ag = i(u(ab)>>1) & 15
	if ag != 0 {
		goto s
	}
	z = af & 16645632
	ah = ae
t:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 2))) = h(z)
	bn = i(u(z) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1194)), 0, 1))) = b(bn)
	*I(p.Add(a, u(r))) = ah | bm&-131072
	if l5&128 == 0 {
		goto u
	}
	bo = 0
	bp = m.G0
	A = bp - 16
	m.G0 = A
	C = *I(p.Add(a, v(u(e))+92))
	D = *I(p.Add(a, k[5]))
	if u(D) < 32769 {
		goto v
	}
	ai = 4194304
w:
	if u(D) < 16385 {
		goto x
	}
	aj = ai
y:
	E = base.I32_div_u_s(aj, D)
	if u(C) < u(E) {
		O = 0
		goto f
	}
	bq = *I(p.Add(a, v(u(e))+108))
	br = *I(p.Add(a, v(u(e))+112))
	ak = Fn52942(m, A+8, br)
	a = m.M
	f = *I(p.Add(a, k[5]))
	al = C - bq
	if u(al) < u(E) {
		ap = bo
		goto z
	}
	bs = base.I32_div_u_s(al, E)
	am = bs + -1
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if u(f) < 32769 {
		goto A
	}
	an = 4194304
B:
	if u(f) < 16385 {
		goto C
	}
	ao = an
D:
	bu = base.I32_div_u_s(ao, f)
	bv = base.I32_div_u_s(bt&131071, bu)
	bw = base.I32_div_u_s(am, bv)
	ap = am - bw
z:
	bx = *I(p.Add(a, v(u(e))+104))
	aq = bx + ap
	if u(f) < 32769 {
		goto E
	}
	ar = 4194304
F:
	if u(f) < 16385 {
		goto G
	}
	as = ar
H:
	at = base.I32_div_u_s(as, f)
	by = base.I32_div_u_s(C, at)
	bz = base.I32_div_u_s(by<<1, i(200))
	au = bz + 2
	if u(aq) < u(au) {
		O = 0
		goto f
	}
	cz = j(*U(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))))
	O = base.I64_extend_i32_u(aq-au) * base.I64_extend_i32_u(at) * (j(v(cz)>>10) & 127)
f:
	m.G0 = A + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 32, 8))) = O << 10 & 4294966272
u:
	Fn53430(m, e)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if l5&64 == 0 {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1304, 8))) = 0
	n = Fn11138(m, c+1232, 499137)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 40, 4)))
	bE = m.T0[bD].(func(*base.Module, i, i) i)(m, l4, n)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto J
	}
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < b1 {
		goto K
	}
	b2 = *I(p.Add(a, u(n)))
	Fn9058(m, b2)
	a = m.M
K:
	if bE == 0 {
		goto g
	}
	o = Fn11138(m, c+1232, 499137)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn46407(m, l4, o, c+1304)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto L
	}
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < b9 {
		goto g
	}
	ca = *I(p.Add(a, u(o)))
	Fn9058(m, ca)
	a = m.M
g:
	*I(p.Add(a, v(u(c))+1300)) = 17805
	*I(p.Add(a, v(u(c))+1296)) = 518332
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4)))
	cH = *J(p.Add(a, v(u(c))+1296))
	*J(p.Add(a, u(c))) = cH
	Fn52839(m, cb+12, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, k[6]))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 52, 4)))
	Fn53970(m, c+1276, ce, l2, c+1288)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(c))+1276))
	aD = *I(p.Add(a, v(u(c))+1280))
	if K != aD {
		goto M
	}
	x = 0
h:
	ci = 0
	s = *I(p.Add(a, k[6]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(12), 4))), u(ci))
	cj = base.AtomicLoad32_8u(m, s, i(40))
	if cj != 1 {
		goto N
	}
	ck = 0
	base.AtomicStore32_8(m, s, i(40), ck)
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	Fn57688(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto i
	}
	cs = 0
	ct = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[7])) = ct + 1
N:
	aJ = *J(p.Add(a, v(u(c))+1304))
	w = *I(p.Add(a, v(u(c))+1276))
	if w == 0 {
		goto O
	}
	*I(p.Add(a, v(u(c))+1280)) = w
	cu = *I(p.Add(a, v(u(c))+1284))
	Fn9018(m, w, cu-w)
	a = m.M
O:
	if v(aJ) < v(x) {
		goto P
	}
	aK = aJ
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 40, 8))) = aK
I:
	if l5&4 == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 84, 4))) = 0
R:
	if l5&16 == 0 {
		goto S
	}
	Q = *J(p.Add(a, v(u(c))+1208))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 48, 8))) = Q
	cM = j(*U(p.Add(a, u(r))))
	aL = cM & 131071
	cN = j(*U(p.Add(a, v(u(c))+1216)))
	aM = aL * cN
	*J(p.Add(a, u(l6))) = aM
	cO = j(*U(p.Add(a, v(u(c))+1220)))
	*J(p.Add(a, v(u(l6))+16)) = cO * aL
	if base.B2i32(Q == 0) == 0 {
		goto T
	}
	aE = 0
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 64, 4))) = aE
S:
	cv = Fn55787(m, c+1200)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	q = 0
c:
	m.G0 = c + 1312
	return q
b:
	return 0
a:
	cp = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = Fn55787(m, c+1200)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto b
e:
	if l5&64 == 0 {
		goto V
	}
	cB = Fn53009(m, d, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 40, 8))) = cB
V:
	if l5&4 == 0 {
		goto W
	}
	cC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(376), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1232, 8))) = cC
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(c+1232)), 0, 8)))
	cE = base.I64_div_s(cD, j(1000000))
	*U(p.Add(a, base.MemoryEA(m, v(u(l6)), 84, 4))) = u(cE)
W:
	if l5&128 == 0 {
		goto X
	}
	bN = *I(p.Add(a, u(W)))
	Fn53007(m, d, l6, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
X:
	if l5&16 == 0 {
		goto Y
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 1))))
	if aw&1 != 0 {
		az = aw
		goto Z
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 4)))
	if ax&2 != 0 {
		goto aa
	}
	ay = 1
	if ax&4 != 0 {
		G = ay
		goto j
	}
	bP = 0
	bQ = i(*B(p.Add(a, base.MemoryEA(m, 0, 14870612, 1))))
	if bQ&1 == bP {
		G = ay
		goto j
	}
aa:
	G = 3
j:
	bR = Fn55778(m, d, G, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto ab
	}
	bT = i(*B(p.Add(a, v(u(d))+212)))
	az = bT
Z:
	if az&1 == 0 {
		goto ac
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 8)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 248, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 252, 4)))
	bW = 0
	bX = *I(p.Add(a, v(u(d))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6)), 48, 8))) = P
	aA = i(u(bX)>>1) & 15
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if aA != 0 {
		goto ad
	}
	aB = bY & 131071
ae:
	aF = base.I64_extend_i32_u(aB)
	*J(p.Add(a, v(u(l6))+16)) = aF * base.I64_extend_i32_u(bV)
	aG = aF * base.I64_extend_i32_u(bU)
	*J(p.Add(a, u(l6))) = aG
	if P == 0 {
		aC = bW
		goto af
	}
	cF = base.I64_div_u_s(aG, P)
	aC = base.I32_wrap_i64(cF)
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 64, 4))) = aC
Y:
	Fn54131(m, d, X, c+8, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	q = 0
	goto c
d:
	bJ = Fn55787(m, c+1200)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	F = 0
	av = Fn54127(m, X, c+8, c+672, F, F, F)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if av != 0 {
		d = av
		goto e
	}
	q = 1
	goto c
k:
	a2 = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a3 {
		goto ag
	}
	a4 = *I(p.Add(a, u(g)))
	Fn9058(m, a4)
	a = m.M
ag:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
m:
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	Z = Fn53478(m, bd, c+672)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if Z == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	*I(p.Add(a, v(u(c))+1196)) = y
	if y == -1 {
		goto d
	}
	aa = y
	goto p
n:
	ba = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bb {
		goto ah
	}
	bc = *I(p.Add(a, u(l)))
	Fn9058(m, bc)
	a = m.M
ah:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
q:
	ad = i(512) << (uint(ac) % 32)
	goto r
s:
	z = af | 131072
	ah = i(512) << (uint(ag) % 32) & 130048
	goto t
v:
	ai = 2097152
	goto w
x:
	aj = 1048576
	goto y
A:
	an = 2097152
	goto B
C:
	ao = 1048576
	goto D
E:
	ar = 2097152
	goto F
G:
	as = 1048576
	goto H
J:
	bG = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bH {
		goto ai
	}
	bI = *I(p.Add(a, u(n)))
	Fn9058(m, bI)
	a = m.M
ai:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
ac:
	Fn58989(m, 460106, 518332, 17969)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	goto b
ad:
	aB = i(512) << (uint(aA) % 32) & 130048
	goto ae
L:
	b6 = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < b7 {
		goto aj
	}
	b8 = *I(p.Add(a, u(o)))
	Fn9058(m, b8)
	a = m.M
aj:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto a
i:
	cn = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 4)))
	if t == 0 {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1280, 4))) = t
	co = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1284, 4)))
	Fn9018(m, t, co-t)
	a = m.M
ak:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
M:
	aH = 0
	*J(p.Add(a, v(u(c))+1264)) = aH
	*I(p.Add(a, v(u(c))+1256)) = 0
	*J(p.Add(a, v(u(c))+1248)) = aH
	cI = *J(p.Add(a, v(u(c))+1288))
	*J(p.Add(a, v(u(c))+1240)) = cI
	*J(p.Add(a, v(u(c))+1232)) = l2
	Fn53968(m, K, aD-K, c+1232)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto al
	}
	aI = *J(p.Add(a, v(u(c))+1264))
	N = *I(p.Add(a, v(u(c))+1248))
	if N == 0 {
		x = aI
		goto h
	}
	*I(p.Add(a, v(u(c))+1252)) = N
	Fn9058(m, N)
	a = m.M
	x = aI
	goto h
al:
	ch = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1248, 4)))
	if L == 0 {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1252, 4))) = L
	Fn9058(m, L)
	a = m.M
am:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto i
P:
	aK = x
	goto Q
T:
	cP = base.I64_div_u_s(aM, Q)
	aE = base.I32_wrap_i64(cP)
	goto U
}
func Fn53472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var x, aL, c, f, G, aM, ad, K, L, aN, y, aO, N, O, ae, af i
	var aP, ag, ah, ai, aj, P, g, aQ, aR, ak, o, e, q, al, aS, z i
	var aT, am, an, r, s, aU, Q, aV, ao, l, aW, R, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, T, ap, a5, a6, a7, a8, a9, V, t, ba, bb, bc i
	var aq, bd, be, bf, ar, as, bg, A, at, au, av, bh, bi, W, C, aw i
	var X, ax, ay, az, bj, aA, Y, bk, bl, Z, aB, bm, bn, bo, bp, bq i
	var br, bs, D, aC, aD, aa, ab, n, bt, bu, ac, bv, bw, bx, by, bz i
	var aE, bA, bB, bC, bD, bE, bF, bG, aF, bH, bI, bJ, bK, E, bL, F i
	var bM, bN, bO, bP, w, aG, aH, bQ, aI, aJ, bR, bS, bT, bU, bV, bW i
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, d, b8, b9 i
	var aK, ca, cb, cc, cd, ce j
	_, _, _, _, _, _, _, _ = a2, bb, be, bn, bQ, bR, bY, b6
	x = 0
	aL = m.G0
	c = aL - 8752
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = l4
	*B(p.Add(a, v(u(c))+364)) = b(x)
	*I(p.Add(a, v(u(c))+360)) = x
	*H(p.Add(a, v(u(c))+356)) = h(x)
	*I(p.Add(a, v(u(c))+352)) = x
	*I(p.Add(a, v(u(c))+340)) = -1
	aK = 0
	*J(p.Add(a, v(u(c))+332)) = aK
	*J(p.Add(a, v(u(c))+324)) = 51
	*J(p.Add(a, v(u(c))+312)) = aK
	base.MemoryFill(m, c+368, i(0), i(160))
	*I(p.Add(a, v(u(c))+320)) = -1
	*J(p.Add(a, v(u(c))+528)) = 2
	if l3 == 0 {
		goto r
	}
	f = 39
	if 10 < u(l3&28) {
		d = f
		goto a
	}
	if 32767 < u(l3) {
		d = f
		goto a
	}
	if (l3^i(u(l3&32)>>5))&1 != 0 {
		d = f
		goto a
	}
	G = i(u(l3)>>6) & 15
	if G == 0 {
		goto s
	}
	if u(G) < 3 {
		d = f
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 14870608, 4)))
	if u(aM+-9) < u(G) {
		d = f
		goto a
	}
s:
	ad = 12288
	if l3&ad == ad {
		d = f
		goto a
	}
	K = 0
	if base.B2i32(l3&1024 == K)|base.B2i32(l3&6144 == K) == K {
		d = f
		goto a
	}
r:
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l2+50800016) {
		goto t
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	P = aN + l2&3<<2 + 256
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn53366(m, g, 5796)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if l2 != 0 {
		goto u
	}
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	R = aR
i:
	aX = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(88), 4))), u(aX))
	aY = base.AtomicLoad32_8u(m, g, i(116))
	if aY != 1 {
		goto v
	}
	aZ = 0
	base.AtomicStore32_8(m, g, i(116), aZ)
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 92, 4)))
	Fn57688(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[7])) = a3 + 1
v:
	a4 = Fn9478(m, l4)
	a = m.M
	T = a4 + 1
	ap = Fn9055(m, T)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if T == 0 {
		goto w
	}
	base.MemoryCopy(m, ap, l4, T)
w:
	*J(p.Add(a, v(u(c))+520)) = 0
	*I(p.Add(a, v(u(c))+352)) = l3
	*I(p.Add(a, v(u(c))+312)) = ap
	if l5 != 0 {
		goto x
	}
	Fn54862(m, c+312, 0, l4, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
y:
	a8 = Fn54860(m, c+312, l6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 10 {
		d = 65
		goto a
	}
	V = l3 & 8192
	if l0 != 0 {
		goto z
	}
	if V == 0 {
		goto j
	}
z:
	t = Fn54866(m, c+312, l2, l3, base.B2i32(l1 == 2))
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if t == 10 {
		goto j
	}
	if V != 0 {
		d = t
		goto a
	}
	if t == 110 {
		d = t
		goto a
	}
	bb = Fn57611(m, 1, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	aq = Fn52846(m, c+160, 1, 12131, c+540, 14853680)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = 11150416
	be = Fn59015(m, aq)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	d = t
a:
	Fn54857(m, c+312)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto A
	}
	m.G0 = c + 8752
	return d
B:
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 555, 1))))
	if -1 < b3 {
		goto C
	}
	b4 = *I(p.Add(a, v(u(c))+544))
	b5 = *I(p.Add(a, v(u(c))+552))
	Fn9018(m, b4, b5&2147483647)
	a = m.M
C:
	*I(p.Add(a, v(u(c))+8)) = 11150416
	b6 = Fn59015(m, c+8)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto f
	}
	d = 67
	goto a
b:
	b0 = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn54857(m, c+312)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto D
	}
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
f:
	return 0
t:
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if y == 0 {
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
		P = aO + l2&63<<2
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	O = *I(p.Add(a, u(y)))
	if N != O {
		goto E
	}
	ag = 0
F:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ai = 2
	if ag != 0 {
		goto G
	}
	aj = ah + l2&63<<(uint(ai)%32)
H:
	P = aj
	goto h
E:
	ae = Fn9494(m, O, l2, (N-O)>>2)
	a = m.M
	if ae != 0 {
		goto I
	}
	af = N
J:
	aP = *I(p.Add(a, v(u(y))+4))
	ag = base.B2i32(af != aP)
	goto F
I:
	af = ae
	goto J
G:
	aj = ah + l2&3<<(uint(ai)%32) + 256
	goto H
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 4))) = l2
	ak = g + 4
	o = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if e == o {
		l = o
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4)))
	al = base.I32_popcnt(e)
	if 1 < u(al) {
		goto K
	}
	z = (e + -1) & q
k:
	aT = *I(p.Add(a, u(ak)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aT+z<<2)), 0, 4)))
	if am == 0 {
		l = o
		goto c
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if an == 0 {
		l = o
		goto c
	}
	r = an
L:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if q == s {
		goto M
	}
	if 1 < u(al) {
		goto N
	}
	Q = s & (e + -1)
l:
	if Q != z {
		l = o
		goto c
	}
O:
	ao = *I(p.Add(a, u(r)))
	if ao != 0 {
		r = ao
		goto L
	}
	l = o
c:
	if l != 0 {
		goto P
	}
	R = 0
	goto i
K:
	if u(q) < u(e) {
		z = q
		goto k
	}
	aS = base.I32_rem_u_s(q, e)
	z = aS
	goto k
M:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if aV != q {
		goto O
	}
	l = r
	goto c
N:
	if u(s) < u(e) {
		Q = s
		goto l
	}
	aU = base.I32_rem_u_s(s, e)
	Q = aU
	goto l
P:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	R = aW
	goto i
x:
	Fn54863(m, c+312, l5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto y
j:
	if l1 == 2 {
		goto d
	}
	if l7 != 0 {
		goto d
	}
	if l0 == 0 {
		goto d
	}
	ar = *I(p.Add(a, v(u(c))+344))
	if u(ar) < 80500 {
		goto d
	}
	*I(p.Add(a, v(u(c))+8)) = 11200428
	as = Fn15420(m, c+12)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+152)) = 4294981357
	A = 14061
	at = 0
	au = *I(p.Add(a, k[8]))
	if au == at {
		goto m
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 52, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	if bh == 0 {
		goto m
	}
	bi = Fn11504(m, av, A)
	a = m.M
	Y = bi
n:
	*I(p.Add(a, u(c))) = ar
	*I(p.Add(a, v(u(c))+4)) = 80413
	bk = Fn9423(m, c+560, 8192, Y, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = 0
	if u(bk+-1) <= 8190 {
		goto Q
	}
	Z = 0
	w = Z
	aG = Z
	aH = Z
R:
	bQ = base.B2i32(base.I32_extend8_s(w) < 0)
	if base.I32_extend8_s(w) < 0 {
		goto S
	}
	aI = c + 544
T:
	if base.I32_extend8_s(w) < 0 {
		goto U
	}
	aJ = w & 255
V:
	bR = Fn9639(m, as, aI, aJ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto W
	}
	goto B
g:
	bX = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = Fn15421(m, as)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto b
X:
	bN = *I(p.Add(a, v(u(c))+548))
	bO = *I(p.Add(a, v(u(c))+544))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 555, 1))))
	w = bP
	aG = bN
	aH = bO
	goto R
d:
	D = 10
	if R != 0 {
		d = D
		goto a
	}
	aC = i(u(V) >> 13)
	if l3 != 0 {
		aa = l3
		ab = aC
		goto o
	}
	if l2 != -2 {
		aa = 0
		ab = aC
		goto o
	}
	aD = *I(p.Add(a, v(u(c))+352))
	aa = aD
	ab = i(u(aD&8192) >> 13)
o:
	n = Fn53399(m, l4, l2, aa, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	bu = *I(p.Add(a, v(u(c))+368))
	ac = 0
	bv = Fn53377(m, g, bu, ac, n, ac, c, ac, -2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if bv == 0 {
		goto p
	}
	bx = *I(p.Add(a, v(u(c))+528))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 284, 4))) = bx
	by = *I(p.Add(a, v(u(n))+112))
	bz = *I(p.Add(a, v(u(c))+352))
	aE = bz & 8192
	*I(p.Add(a, v(u(n))+112)) = by&-8193 | aE
	if ab != 0 {
		goto Y
	}
	if l1 == 2 {
		d = D
		goto a
	}
	if aE == 0 {
		d = D
		goto a
	}
Z:
	bA = *I(p.Add(a, v(u(n))+20))
	bB = *I(p.Add(a, v(u(c))+520))
	bC = *I(p.Add(a, v(u(c))+524))
	bD = Fn53471(m, bA, 1, bB, bC)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if bD != 10 {
		d = 11
		goto a
	}
	bF = *I(p.Add(a, v(u(c))+532))
	if bF != 0 {
		goto e
	}
	bG = 0
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18514528, 4)))
	if aF == bG {
		goto e
	}
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aF, i(0), 4)))))
	if bH&-2 != 2 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 4))) = 0
	*J(p.Add(a, v(u(c))+560)) = 0
	Fn22735(m, c+560, n+20)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto q
	}
	Fn53473(m, c, c+560)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto q
	}
	F = *I(p.Add(a, v(u(c))+560))
	if F == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+564)) = F
	bM = *I(p.Add(a, v(u(c))+568))
	Fn9018(m, F, bM-F)
	a = m.M
e:
	d = 10
	goto a
m:
	W = at
	C = -40
aa:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[9]))), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[10]))), 0, 4)))
	if A < X {
		goto ab
	}
	if A < aw+X {
		goto ac
	}
ab:
	ax = C + 4
	if ax != 0 {
		W = aw + W
		C = ax
		goto aa
	}
	Y = 0
	goto n
ac:
	ay = 0
	az = W + A - X
	if az < ay {
		aA = ay
		goto ad
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(az*24+i(k[11]))), 0, 4)))
	aA = bj
ad:
	Y = aA
	goto n
Q:
	aB = c + 560
	bm = Fn9478(m, aB)
	a = m.M
	bn = Fn7953(m, c+544, aB, bm)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		goto X
	}
	bp = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 555, 1))))
	if -1 < bq {
		goto ae
	}
	br = *I(p.Add(a, v(u(c))+544))
	bs = *I(p.Add(a, v(u(c))+552))
	Fn9018(m, br, bs&2147483647)
	a = m.M
ae:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto g
p:
	d = 11
	goto a
Y:
	if l1 == 2 {
		d = D
		goto a
	}
	goto Z
q:
	bK = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 4)))
	if E == 0 {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = E
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 4)))
	Fn9018(m, E, bL-E)
	a = m.M
af:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto b
W:
	bT = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 555, 1))))
	if -1 < bU {
		goto ag
	}
	bV = *I(p.Add(a, v(u(c))+544))
	bW = *I(p.Add(a, v(u(c))+552))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto g
S:
	aI = aH
	goto T
U:
	aJ = aG
	goto V
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, h, aP, aQ, aR, aS, ag, ah, d, ai, n, aj, aT, aU, t i
	var aV, ak, X, al, Y, aW, am, an, ao, ap, aq, ar, Z, o, as, w i
	var aX, l, x, y, z, A, C, aY, aZ, a0, a1, at, q, D, au, av i
	var aw, ax, a2, ay, a3, a4, az, a5, a6, a7, a8, aA, a9, ba, aa, aB i
	var e, aC, aD, E, bb, bc, F, bd, ab, f, ac, aE, aF, aG, r, G i
	var K, L, N, O, be, bf, bg, bh, ad, g, ae, bi, bj, P, af, Q i
	var R, T, U, V, bk, bl, bm, bn, bo, s, aH, W, aI, aJ, aK, aL i
	var bp, aM, bq, br, bs, bt, bu, bv, bw, aN, c, bx, by i
	var bz, bA, bB, bC j
	_, _, _, _, _ = aZ, bf, bl, bv, bx
	aO = m.G0
	b = aO - 544
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 1))))
	if aP&64 == 0 {
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	ah = i(u(aQ) >> 13)
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 532, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ai = b + 128
	*I(p.Add(a, v(u(b))+528)) = ai
	*J(p.Add(a, v(u(b))+124)) = 429496729600
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4))) = 321
	*I(p.Add(a, v(u(b))+536)) = 340902
	bz = *J(p.Add(a, v(u(b))+536))
	*J(p.Add(a, v(u(b))+112)) = bz
	n = ah & 1023
	aj = Fn59087(m, d, h, ai, n, b+112, b+124)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+528)) = aj
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	t = Fn57923(m, l2, d, h, aj, aU, b+532)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l3 != 2 {
		goto j
	}
	ak = 0
	if ak < t {
		c = ak
		goto b
	}
	X = *I(p.Add(a, v(u(b))+532))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = X
	al = base.B2i32(u(n) <= u(X))
	if l1 != 0 {
		c = al
		goto b
	}
	if u(n) <= u(X) {
		c = al
		goto b
	}
k:
	a7 = 0
	*I(p.Add(a, v(u(b))+532)) = a7
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aA = Fn57716(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if aA != 0 {
		goto l
	}
	Fn58989(m, 1088700, 501520, 746)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 47, 1))))
	if aS&4 != 0 {
		goto m
	}
	ag = 10
n:
	ah = i(u(aR) >> (uint(ag) % 32))
	goto i
m:
	ag = 20
	goto n
b:
	bx = Fn53826(m, b+124)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	m.G0 = b + 544
	return c
o:
	if l3 != 2 {
		goto p
	}
	aN = 0
q:
	c = base.B2i32(aN < bs)
	goto b
a:
	bu = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bv = Fn53826(m, b+124)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
d:
	return 0
j:
	switch l3 + -1 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
	an = 0
	if l1 != 0 {
		c = an
		goto b
	}
	if base.B2i32(l3 == 3)&base.B2i32(t < 1) != 0 {
		c = an
		goto b
	}
t:
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	ap = 8
	aq = ao<<(uint(ap)%32) | i(u(ao)>>(uint(ap)%32))
	ar = aq & 65535
	Z = 0
	*I(p.Add(a, v(u(b))+532)) = Z
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	as = Z - o
	w = as & d
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 42, 1))))
	if aX <= -1 {
		goto u
	}
	l = ar
e:
	if u(l) < u(o) {
		goto v
	}
	x = *I(p.Add(a, v(u(w))+34))
	y = *I(p.Add(a, v(u(w))+4))
	z = 24
	A = 65280
	C = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = y<<(uint(z)%32) | y&A<<(uint(C)%32) | (i(u(y)>>(uint(C)%32))&A | i(u(y)>>(uint(z)%32)))
	*I(p.Add(a, v(u(b))+16)) = l
	*I(p.Add(a, v(u(b))+24)) = d
	*I(p.Add(a, v(u(b))+20)) = (o + -1) & d
	*I(p.Add(a, v(u(b))+28)) = x<<(uint(z)%32) | x&A<<(uint(C)%32) | (i(u(x)>>(uint(C)%32))&A | i(u(x)>>(uint(z)%32)))
	aY = *I(p.Add(a, k[12]))
	aZ = Fn9386(m, aY, 1557723, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto c
r:
	am = 0
	if l1 != 0 {
		c = am
		goto b
	}
	if t <= -1 {
		goto k
	}
	c = am
	goto b
s:
	Y = 0
	if t < Y {
		c = Y
		goto b
	}
	aW = *I(p.Add(a, v(u(b))+532))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = aW
	if l1 != 0 {
		c = Y
		goto b
	}
	goto t
u:
	if aq&65535 == 0 {
		l = Z
		goto e
	}
	l = (o + -1) & (d + ar)
	goto e
v:
	at = 0
	if l != 0 {
		goto w
	}
	q = at
x:
	if (o+-1)&q&-5 != 112 {
		goto y
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q&as)), 12, 4)))
	au = 24
	av = 65280
	aw = 8
	if D<<(uint(au)%32)|D&av<<(uint(aw)%32)|(i(u(D)>>(uint(aw)%32))&av|i(u(D)>>(uint(au)%32))) != -1 {
		c = at
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 0
	c = 1
	goto b
y:
	ax = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+540)) = 321
	*I(p.Add(a, v(u(b))+536)) = 340902
	a2 = *I(p.Add(a, v(u(b))+528))
	bA = *J(p.Add(a, v(u(b))+536))
	*J(p.Add(a, v(u(b))+8)) = bA
	ay = Fn59087(m, q, ax, a2, n, b+8, b+124)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+528)) = ay
	a4 = i(*H(p.Add(a, v(u(l2))+4)))
	az = Fn57923(m, l2, q, ax, ay, a4, b+532)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l3 != 4 {
		goto z
	}
	a6 = *I(p.Add(a, v(u(b))+532))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = a6
	c = i(u(az) >> 31)
	goto b
w:
	q = w + l
	goto x
z:
	c = base.B2i32(az < 1)
	goto b
l:
	aa = 0
	aB = (aa - a8) & d
	e = *I(p.Add(a, k[5]))
	aC = aB + (e - aA<<1)
	aD = aC + -8
	E = aa - e
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC+-7)), 0, 1))))
	F = aD&E + bb<<8 + bc
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(aB)), 42, 1))))
	if bd < aa {
		goto A
	}
	if d == F {
		goto f
	}
	g = F
B:
	ae = g & E
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-2)), 0, 1))))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+-1)), 0, 1))))
	P = bi<<8 | bj
	if u(e) <= u(P) {
		goto C
	}
	if P != 0 {
		goto D
	}
	af = 0
E:
	if d == af {
		goto F
	}
	g = af
	goto B
g:
	switch s&aH + -99 {
	case 0, 2:
		goto G
	default:
	}
	aL = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+540)) = 321
	*I(p.Add(a, v(u(b))+536)) = 340902
	bp = *I(p.Add(a, v(u(b))+528))
	bB = *J(p.Add(a, v(u(b))+536))
	*J(p.Add(a, v(u(b))+40)) = bB
	aM = Fn59087(m, s, aL, bp, n, b+40, b+124)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+528)) = aM
	br = i(*H(p.Add(a, v(u(l2))+4)))
	bs = Fn57923(m, l2, s, aL, aM, br, b+532)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto o
F:
	s = g
	aH = e + -1
	goto g
f:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
A:
	if d == F {
		goto f
	}
	ab = e + -1
	f = F
H:
	ac = f & E
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	aF = 8
	aG = (aE<<(uint(aF)%32) | i(u(aE)>>(uint(aF)%32))) & 65535
	if aG != 0 {
		goto I
	}
	r = 0
J:
	if u(r) < u(e) {
		goto K
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 34, 4)))
	K = *I(p.Add(a, v(u(ac))+4))
	L = 24
	N = 65280
	O = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = K<<(uint(L)%32) | K&N<<(uint(O)%32) | (i(u(K)>>(uint(O)%32))&N | i(u(K)>>(uint(L)%32)))
	*I(p.Add(a, v(u(b))+48)) = r
	*I(p.Add(a, v(u(b))+56)) = f
	*I(p.Add(a, v(u(b))+52)) = ab & f
	*I(p.Add(a, v(u(b))+60)) = G<<(uint(L)%32) | G&N<<(uint(O)%32) | (i(u(G)>>(uint(O)%32))&N | i(u(G)>>(uint(L)%32)))
	be = *I(p.Add(a, k[12]))
	bf = Fn9386(m, be, 1557723, b+48)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto c
K:
	if r != 0 {
		goto L
	}
	ad = 0
M:
	if d != ad {
		f = ad
		goto H
	}
	s = f
	aH = ab
	goto g
I:
	r = ab & (f + aG)
	goto J
L:
	ad = ac + r
	goto M
C:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 34, 4)))
	R = *I(p.Add(a, v(u(ae))+4))
	T = 24
	U = 65280
	V = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = R<<(uint(T)%32) | R&U<<(uint(V)%32) | (i(u(R)>>(uint(V)%32))&U | i(u(R)>>(uint(T)%32)))
	*I(p.Add(a, v(u(b))+80)) = P
	*I(p.Add(a, v(u(b))+88)) = g
	*I(p.Add(a, v(u(b))+84)) = (e + -1) & g
	*I(p.Add(a, v(u(b))+92)) = Q<<(uint(T)%32) | Q&U<<(uint(V)%32) | (i(u(Q)>>(uint(V)%32))&U | i(u(Q)>>(uint(T)%32)))
	bk = *I(p.Add(a, k[12]))
	bl = Fn9386(m, bk, 1557723, b+80)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto c
D:
	af = ae + P
	goto E
G:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s&E)), 8, 4)))
	aI = 24
	aJ = 65280
	aK = 8
	c = base.B2i32(W<<(uint(aI)%32)|W&aJ<<(uint(aK)%32)|(i(u(W)>>(uint(aK)%32))&aJ|i(u(W)>>(uint(aI)%32))) == -1)
	goto b
p:
	aN = -1
	goto q
}
func Fn56506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, c, aD, aE, N, o, O, aF, aG, P, aH, Q, R, aI, aJ, aK i
	var aL, aM, T, f, aN, W, C, aO, aP, aQ, aR, aS, d, D, t, X i
	var Y, aT, aU, aV, Z, aa, aW, aX, aY, aZ, a0, a1, ab, a2, a3, E i
	var a4, a5, a6, ac, a7, y, a8, a9, ba, bb, bc, bd, l, ad, g, ae i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, af, bn, bo, bp, ag, bq, br i
	var bs, bt, ah, bu, bv, bw, bx, ai, by, bz, bA, bB, aj, bC, bD, bE i
	var bF, bG, bH, ak, bI, bJ, bK, bL, al, bM, bN, bO, bP, am, bQ, bR i
	var bS, bT, an, bU, bV, bW, bX, bY, ao, bZ, b0, b1, b2, ap, b3, b4 i
	var b5, b6, b7, b8, b9, z, F, aq, s, ca, ar, cb, n, cc, as, cd i
	var ce, cf, cg, ch, at, ci, e, G, w, au, av, cj, ck, cl, aw, ax i
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, A, cx, cy, cz, cA i
	var cB, cC, ay, cD, K, az, cE, cF, cG, cH, cI, cJ i
	var L, x, aA, cK, q, cL, aB, cM, cN, cO, cP, cQ, cR, cS, r, cT j
	var cU j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aF, aI, aT, aW, a5, bc, b7, cj, cm, cp, cB, cF, cI
	aC = m.G0
	c = aC - 1360
	m.G0 = c
	base.MemoryFill(m, c+1192, i(0), i(63))
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1264)), 0, 8))) = L
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1284)), 0, 1))) = b(aD)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1256, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 8))) = L
	aE = 1
	*B(p.Add(a, v(u(c))+1272)) = b(aE)
	base.MemoryFill(m, c+1288, i(0), i(60))
	N = c + 64
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = x
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = o
	O = c + 76
	*I(p.Add(a, u(N))) = O
	*J(p.Add(a, v(u(c))+56)) = x
	*I(p.Add(a, v(u(c))+596)) = o
	*J(p.Add(a, v(u(c))+588)) = x
	*I(p.Add(a, v(u(c))+60)) = O
	aF = 68
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	P = 1
	aH = aG + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(aH))
	Q = c + 608
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 4))) = o
	R = c + 620
	*I(p.Add(a, u(Q))) = R
	*J(p.Add(a, v(u(c))+600)) = x
	*I(p.Add(a, v(u(c))+1140)) = o
	*J(p.Add(a, v(u(c))+1132)) = x
	*I(p.Add(a, v(u(c))+604)) = R
	aI = 612
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(612), 4)))))
	aK = aJ + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(612), 4))), u(aK))
	*I(p.Add(a, v(u(c))+1148)) = o
	*B(p.Add(a, v(u(c))+1146)) = b(o)
	*I(p.Add(a, v(u(c))+1160)) = o
	*I(p.Add(a, v(u(c))+52)) = o
	aL = Fn15245(m, l0, 256)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto c
	}
	T = 0
	f = Fn59055(m, T, 100, T)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	W = f + 16
	aA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aA
	C = f + 24
	aO = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = aO
	*I(p.Add(a, u(W))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	aQ = aP + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), u(aQ))
i:
	*I(p.Add(a, v(u(c))+44)) = 5721
	*I(p.Add(a, v(u(c))+40)) = 507062
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	cK = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = cK
	Fn52839(m, aR, c+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = c + 56
	D = 1
	t = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = q
	X = c + 608
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(D)
	*I(p.Add(a, v(u(d))+1084)) = t
	*J(p.Add(a, v(u(d))+1076)) = q
	Y = c + 620
	*I(p.Add(a, v(u(d))+548)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 4))) = t
	*I(p.Add(a, u(X))) = Y
	aT = 556
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aV = aU + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aV))
	*J(p.Add(a, u(d))) = q
	Z = c + 64
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = q
	*I(p.Add(a, v(u(d))+540)) = t
	*J(p.Add(a, v(u(d))+532)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = t
	aa = c + 76
	*I(p.Add(a, v(u(d))+4)) = aa
	*I(p.Add(a, u(Z))) = aa
	aW = 12
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aY = aX + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aY))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = q
	*H(p.Add(a, v(u(d))+1088)) = h(t)
	*B(p.Add(a, v(u(d))+1090)) = b(t)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aZ = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 18410556, 4)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, 0, 18410567, 1))))
	if a1 < aZ {
		goto j
	}
	ab = 18410556
k:
	a2 = Fn54207(m, l0, c+52, c+1192, c+56, ab, c+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	E = a2
l:
	if E == 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+32)) = 0
	a4 = *I(p.Add(a, v(u(c))+48))
	a5 = Fn54208(m, f, E, c+36, a4, c+32, c+56)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(c))+36))
	if ac != 0 {
		goto n
	}
	aB = 0
o:
	a7 = 0
	y = *I(p.Add(a, k[13]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(a7))
	a8 = base.AtomicLoad32_8u(m, y, i(28))
	if a8 != 1 {
		goto p
	}
	a9 = 0
	base.AtomicStore32_8(m, y, i(28), a9)
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn57688(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 0
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[7])) = bd + 1
p:
	l = *I(p.Add(a, v(u(c))+36))
	if l == 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 32, 4)))
	bg = m.T0[bf].(func(*base.Module, i, j, i) i)(m, ae, cM, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	bk = Fn56519(m, bi, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto b
	}
	Fn53886(m, l, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 212, 1))))
	if bn&1 == 0 {
		goto q
	}
	bo = Fn56519(m, af, 460581)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 240, 8)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 32, 4)))
	bs = m.T0[br].(func(*base.Module, i, j, i) i)(m, ag, cN, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	cO = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 248, 4))))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 32, 4)))
	bw = m.T0[bv].(func(*base.Module, i, j, i) i)(m, ah, cO, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	cP = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 252, 4))))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 32, 4)))
	bA = m.T0[bz].(func(*base.Module, i, j, i) i)(m, ai, cP, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 264, 8)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 32, 4)))
	bE = m.T0[bD].(func(*base.Module, i, j, i) i)(m, aj, cQ, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto e
	}
b:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	z = f + b9
	F = 0
	aq = *I(p.Add(a, v(u(f))+20))
	if aq == F {
		n = F
		goto f
	}
	s = aq
r:
	if u(z) < u(s) {
		goto g
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	if u(s+ca) < u(z) {
		goto g
	}
	n = s
f:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	if z == n+cc {
		goto d
	}
	as = z - n
	*I(p.Add(a, v(u(n))+40)) = as
	if f == n {
		goto d
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if as != cd {
		goto d
	}
	Fn59057(m, f, n)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
d:
	Fn59059(m, f)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = 5748
	*I(p.Add(a, v(u(c))+24)) = 507062
	cg = *I(p.Add(a, k[13]))
	cS = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = cS
	Fn52839(m, cg, c+8)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(c))+36))
	if at == 0 {
		goto s
	}
	Fn54131(m, at, l0, c+32, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
s:
	e = c + 56
	G = 1
	w = 0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = r
	au = c + 608
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(G)
	*I(p.Add(a, v(u(e))+1084)) = w
	*J(p.Add(a, v(u(e))+1076)) = r
	av = c + 620
	*I(p.Add(a, v(u(e))+548)) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 4))) = w
	*I(p.Add(a, u(au))) = av
	cj = 556
	ck = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	cl = ck + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(cl))
	*J(p.Add(a, u(e))) = r
	aw = c + 64
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = r
	*I(p.Add(a, v(u(e))+540)) = w
	*J(p.Add(a, v(u(e))+532)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = w
	ax = c + 76
	*I(p.Add(a, v(u(e))+4)) = ax
	*I(p.Add(a, u(aw))) = ax
	cm = 12
	cn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	co = cn + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(co))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = r
	*H(p.Add(a, v(u(e))+1088)) = h(w)
	*B(p.Add(a, v(u(e))+1090)) = b(w)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1356, 4))) = 5480
	*I(p.Add(a, v(u(c))+1352)) = 517148
	cT = *J(p.Add(a, v(u(c))+1352))
	*J(p.Add(a, u(c))) = cT
	cp = Fn54335(m, c+1192, 1, c+56, c)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn54205(m, c+1192, c+56)
	a = m.M
	cs = m.ExcPending
	if cs == 0 {
		E = cr
		goto l
	}
a:
	cH = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cI = Fn53157(m, c+56)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto t
	}
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
t:
	return 0
c:
	cF = Fn53157(m, c+56)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.G0 = c + 1360
	return 0
j:
	ab = a0
	goto k
m:
	Fn57561(m, c+56)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, v(u(c))+48))
	Fn54131(m, cu, l0, c+52, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 0
	A = *I(p.Add(a, k[13]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), u(cw))
	cx = base.AtomicLoad32_8u(m, A, i(28))
	if cx != 1 {
		goto u
	}
	cy = 0
	base.AtomicStore32_8(m, A, i(28), cy)
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	Fn57688(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = 0
	cC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[7])) = cC + 1
u:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if ay == 0 {
		goto c
	}
	K = ay
v:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	Fn59057(m, f, K)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if az != 0 {
		K = az
		goto v
	}
	goto c
n:
	cL = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ac, i(336), 8)))))
	aB = cL & 4294967295
	goto o
e:
	Fn53889(m, l, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 288, 8)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 32, 4)))
	b1 = m.T0[b0].(func(*base.Module, i, j, i) i)(m, ao, cR, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 32, 4)))
	b5 = m.T0[b4].(func(*base.Module, i, j, i) i)(m, ap, aB, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto b
	}
	b7 = Fn26892(m, l0, ad)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
q:
	bG = Fn56519(m, af, 460092)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 32, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, j, i) i)(m, ak, 0, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 32, 4)))
	bO = m.T0[bN].(func(*base.Module, i, j, i) i)(m, al, 0, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 32, 4)))
	bS = m.T0[bR].(func(*base.Module, i, j, i) i)(m, am, 0, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 32, 4)))
	bW = m.T0[bV].(func(*base.Module, i, j, i) i)(m, an, 0, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto b
	}
	goto e
h:
	n = F
	goto f
g:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Fn59057(m, f, s)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ar != 0 {
		s = ar
		goto r
	}
	goto h
	goto h
}
func Fn57255(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, c, av, P, aw, ax, Q, ay, az, R, aA, T, r, g, aB, W i
	var s, X, t, w, aC, x, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, Y, aO, e, d, aP, Z, aQ, aa, ab, ac, y, aR, ad, ae, af i
	var ag, h, aS, ah, aT, aU, aV, ai, z, aj, A, ak, aW, aX, C, aY i
	var D, f, al, E, am, F, G, aZ, a0, a1, a2, a3, a4, a5, H, a6 i
	var a7, a8, a9, ba, an, ao, bb, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, bG, l, bH, ap, bI, bJ, bK, n, bL, o, q i
	var bM, bN, K i
	var bO, bP, bQ, aq, bR, L, bS, ar, bT, N, bU, bV, as, bW, O, bX j
	var bY, bZ, b0, at, b1, b2, b3, b4, b5 j
	_, _ = aE, bc
	au = m.G0
	c = au - 592
	m.G0 = c
	av = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18514420, 4)))
	if P == av {
		goto n
	}
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4)))))
	if aw&-2 == 2 {
		goto o
	}
n:
	ax = 0
	Q = *I(p.Add(a, k[14]))
	if Q == ax {
		goto p
	}
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4)))))
	if ay&-2 == 2 {
		goto q
	}
p:
	az = 0
	R = *I(p.Add(a, k[15]))
	if R == az {
		goto r
	}
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4)))))
	if aA&-2 == 2 {
		goto s
	}
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1652, 4)))
	r = l0 + 1656
	if T == r {
		goto t
	}
	g = T
u:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 1))))
	if aB == 1 {
		goto v
	}
	W = *I(p.Add(a, v(u(g))+4))
	if W == 0 {
		goto w
	}
	s = W
x:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if X != 0 {
		s = X
		goto x
	}
	x = s
y:
	if x != r {
		g = x
		goto u
	}
t:
	aD = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if aD != 1 {
		goto z
	}
	aE = 0
	aF = i(*B(p.Add(a, k[16])))
	*B(p.Add(a, k[17])) = b(aF)
	bO = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 2628, 4))))
	*J(p.Add(a, k[18])) = bO
	bP = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8)))))
	*J(p.Add(a, k[19])) = bP
	bQ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	*J(p.Add(a, k[20])) = bQ
	aq = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < aq {
		L = aq
		goto A
	}
	bR = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	L = bR
A:
	bS = base.I64_div_u_s(L, j(496))
	*J(p.Add(a, k[21])) = L + bS<<4 + 12
B:
	K = 10
i:
	m.G0 = c + 592
	return K
j:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *I(p.Add(a, v(u(c))+12))
	if q == 0 {
		goto C
	}
	*I(p.Add(a, v(u(c))+16)) = q
	bM = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, q, bM-q)
	a = m.M
C:
	if o != 10 {
		K = o
		goto i
	}
	Fn57246(m, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto B
b:
	bK = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if n == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = n
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn9018(m, n, bL-n)
	a = m.M
D:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
a:
	return 0
k:
	Fn57236(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, v(u(c))+16))
	bG = *I(p.Add(a, v(u(c))+12))
	l = bG
E:
	if l == bF {
		goto F
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ap = Fn57249(m, l0, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if ap == 10 {
		l = l + 4
		goto E
	}
	o = ap
	goto d
e:
	bB = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < bB {
		goto G
	}
	bC = *I(p.Add(a, v(u(c))+56))
	bD = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
G:
	if H != 10 {
		o = H
		goto d
	}
	goto k
H:
	by = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < by {
		goto e
	}
	bz = *I(p.Add(a, v(u(c))+28))
	bA = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
	goto e
I:
	Fn58989(m, 843717, 507661, 759)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn58989(m, 427958, 507661, 679)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn58989(m, 427958, 507661, 1692)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn58989(m, 1471456, 507661, 1684)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn58989(m, 1471637, 507661, 1683)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 475480, 507661, 1669)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 1469180, 507661, 1665)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 1469212, 507661, 1664)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1469242, 507661, 1663)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = g
N:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if t != aC {
		t = w
		goto N
	}
	x = w
	goto y
z:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2608, 4)))
	if u(aG) < 6 {
		K = 10
		goto i
	}
	ar = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < ar {
		N = ar
		goto O
	}
	bT = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	N = bT
O:
	bU = base.I64_div_u_s(N, j(496))
	bV = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if N+bU<<4+12 != bV {
		goto M
	}
	as = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if -1 < as {
		O = as
		goto P
	}
	bW = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8)))))
	O = bW
P:
	bX = base.I64_div_u_s(O, j(496))
	bY = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if O+bX<<4+12 != bY {
		goto L
	}
	Fn57239(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	Fn57245(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto f
	}
	Fn57240(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	aK = i(*B(p.Add(a, k[16])))
	if aK == 1 {
		goto K
	}
	Fn57247(m, c+80, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto l
	}
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
	Fn57252(m, l0, bZ, b0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto l
	}
	aN = i(*B(p.Add(a, k[16])))
	if aN == 1 {
		goto J
	}
	at = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(at) <= 8191 {
		goto I
	}
	Y = 0
	*I(p.Add(a, v(u(c))+20)) = Y
	*J(p.Add(a, v(u(c))+12)) = 0
	aO = *I(p.Add(a, v(u(l0))+1652))
	e = aO
	d = Y
m:
	if e == r {
		goto Q
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))))
	if aP != 0 {
		f = d
		goto g
	}
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	if v(b1) < v(at) {
		f = d
		goto g
	}
	Z = *I(p.Add(a, v(u(e))+28))
	aQ = *I(p.Add(a, v(u(l0))+1108))
	if Z == aQ {
		f = d
		goto g
	}
	aa = *I(p.Add(a, v(u(c))+20))
	if u(aa) <= u(d) {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = Z
	D = d + 4
S:
	*I(p.Add(a, v(u(c))+16)) = D
	f = D
g:
	al = *I(p.Add(a, v(u(e))+4))
	if al == 0 {
		goto T
	}
	E = al
U:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if am != 0 {
		E = am
		goto U
	}
	e = E
	d = f
	goto m
f:
	goto a
l:
	goto a
Q:
	a0 = *I(p.Add(a, v(u(c))+12))
	if a0 == d {
		goto k
	}
	a1 = i(*B(p.Add(a, k[16])))
	if a1 != 1 {
		goto V
	}
	Fn58989(m, 427958, 507661, 679)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	goto j
R:
	ab = *I(p.Add(a, v(u(c))+12))
	ac = (d - ab) >> 2
	y = ac + 1
	if u(y) < 1073741824 {
		goto W
	}
	Fn31334(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto j
W:
	ad = aa - ab
	ae = ad >> 1
	if u(y) < u(ae) {
		goto X
	}
	af = y
Y:
	if u(ad) < 2147483644 {
		goto Z
	}
	ag = 1073741823
aa:
	h = Fn31331(m, c+80, ag, ac, c+12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(c))+88))
	aT = *I(p.Add(a, v(u(e))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = aT
	*I(p.Add(a, v(u(c))+88)) = ah + 4
	aU = *I(p.Add(a, v(u(c))+84))
	aV = *I(p.Add(a, v(u(c))+16))
	ai = *I(p.Add(a, v(u(c))+12))
	z = aV - ai
	aj = aU - z
	if z == 0 {
		goto ab
	}
	base.MemoryCopy(m, aj, ai, z)
ab:
	A = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = A
	*I(p.Add(a, v(u(c))+84)) = A
	*I(p.Add(a, v(u(c))+12)) = aj
	ak = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = A
	*I(p.Add(a, v(u(c))+16)) = ak
	aW = *I(p.Add(a, v(u(c))+20))
	aX = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+20)) = aX
	*I(p.Add(a, v(u(c))+92)) = aW
	Fn31335(m, h)
	a = m.M
	C = *I(p.Add(a, u(h)))
	if C == 0 {
		goto ac
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Fn9018(m, C, aY-C)
	a = m.M
ac:
	D = ak
	goto S
X:
	af = ae
	goto Y
Z:
	ag = af
	goto aa
T:
	F = e
ad:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if base.B2i32(F == aZ) == 0 {
		F = G
		goto ad
	}
	e = G
	d = f
	goto m
V:
	b2 = *J(p.Add(a, v(u(l0))+1128))
	Fn57238(m, c+40, l0, b2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(c))+68))
	*I(p.Add(a, v(u(c))+68)) = a4 & -9
	Fn57285(m, c+40, c+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	H = Fn57283(m, l0+1152, 0, 512, c+80)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	if H != 10 {
		goto e
	}
	a7 = *I(p.Add(a, v(u(l0))+1108))
	Fn57275(m, c+28, l0+1632, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	a9 = *I(p.Add(a, v(u(c))+28))
	ba = i(*S(p.Add(a, v(u(c))+39)))
	if ba < 0 {
		goto ae
	}
	an = c + 28
af:
	*I(p.Add(a, v(u(c))+24)) = an
	ao = Fn52841(m, c+80, 3, 13889, c+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 11150376
	bc = Fn59015(m, ao)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto h
	}
	be = 0
	*B(p.Add(a, v(u(l0))+1113)) = b(be)
	bf = *I(p.Add(a, v(u(l0))+1108))
	Fn57228(m, l0+1648, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto h
	}
	goto H
c:
	bl = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < bm {
		goto ag
	}
	bn = *I(p.Add(a, v(u(c))+56))
	bo = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto b
ae:
	an = a9
	goto af
h:
	bh = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < bi {
		goto ah
	}
	bj = *I(p.Add(a, v(u(c))+28))
	bk = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
ah:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto c
F:
	Fn57236(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	o = 10
	goto d
}
func Fn57876(m *base.Module, l0 int32) {
	a := m.M
	var X, Y, Z, c, be, e, bf, bg, bh, bi, bj, bk, bl, bm, aa, bn i
	var ab, bo, l, ac, ad, ae, D, bp, n, af, ag, ah, f, g, o, bq i
	var d, ai, br, bs, aj, ak, al, am, an, q, ao, ap, aq, ar, bt, bu i
	var bv, r, as, at, au, h, av, aw, ax, E, bw, bx, ay, by, bz, bA i
	var az, bB, bC, aA, aB, aC, bD, bE, s, t, bF, bG, bH, bI, bJ, bK i
	var F, G, aD, H, aE, w, J, aF, aG, aH, bL, K, j, bM, aI, L i
	var N, bN, bO, aJ, aK, aL, aM, k, aN, bP, bQ, aO, aP, aQ, aR, aS i
	var O, aT, P, bR, aU, aV, x, aW, aX, bS, bT, bU, bV, Q, aY, y i
	var R, S, bW, aZ, z, a0, bX, bY, bZ, b0, A, a1, a2, a3, T, a4 i
	var b1, b2, C, a5, b3, b4, a6, a7, a8, a9, ba, b5, bb, b6, b7, U i
	var V, b8, b9, W, bc, ca, cb, bd, cc, cd, ce, cf, cg i
	_ = cd
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if Z == 0 {
		goto i
	}
	c = Z
j:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if be != 14 {
		goto k
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if e == 0 {
		goto f
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(c))+12)) = bf
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	*I(p.Add(a, v(u(c))+20)) = bg
	bh = i(*B(p.Add(a, v(u(e))+16)))
	*B(p.Add(a, v(u(c))+16)) = b(bh)
	bi = i(*B(p.Add(a, v(u(c))+17)))
	bj = i(*B(p.Add(a, v(u(e))+17)))
	bk = bi&252 | bj&3
	*B(p.Add(a, v(u(c))+17)) = b(bk)
f:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if bm != -1 {
		goto g
	}
	if Y == 3 {
		goto g
	}
	if base.B2i32(X == 325) == 0 {
		goto l
	}
g:
	aa = *I(p.Add(a, v(u(c))+8))
	if aa != 0 {
		c = aa
		goto j
	}
i:
	switch Y + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
r:
	Fn58989(m, 0, 512488, 589)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 0, 512488, 546)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn57876(m, c)
	a = m.M
	bl = m.ExcPending
	if bl == 0 {
		goto f
	}
a:
	return
s:
	Fn58989(m, 0, 512488, 507)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 0, 512488, 401)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
o:
	cd = Fn57875(m, l0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
n:
	ba = *I(p.Add(a, v(u(l0))+44))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 12, 4)))
	bb = *I(p.Add(a, v(u(ba))+8))
	if bb != 0 {
		goto u
	}
	U = 0
v:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))))
	b8 = *I(p.Add(a, v(u(l0))+36))
	switch b8 + -265 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	Fn58989(m, 0, 512488, 238)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	switch X + -325 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	default:
		goto r
	}
q:
	an = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = 24
	ap = 65280
	aq = 8
	ar = q<<(uint(ao)%32) | q&ap<<(uint(aq)%32) | (i(u(q)>>(uint(aq)%32))&ap | i(u(q)>>(uint(ao)%32)))
	bt = *I(p.Add(a, v(u(l0))+36))
	if bt != 292 {
		goto F
	}
	h = ar + 1
G:
	av = 24
	aw = 65280
	ax = 8
	*I(p.Add(a, u(an))) = h<<(uint(av)%32) | h&aw<<(uint(ax)%32) | (i(u(h)>>(uint(ax)%32))&aw | i(u(h)>>(uint(av)%32)))
	return
m:
	ab = *I(p.Add(a, v(u(l0))+44))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	ac = 8
	ad = 65280
	ae = 24
	D = *I(p.Add(a, v(u(ab))+8))
	if D != 0 {
		goto H
	}
	f = 0
I:
	g = l<<(uint(ae)%32) | l&ad<<(uint(ac)%32) | (i(u(l)>>(uint(ac)%32))&ad | i(u(l)>>(uint(ae)%32)))
	o = *I(p.Add(a, v(u(l0))+36))
	if o != 43 {
		goto J
	}
	d = f + g
b:
	ai = *I(p.Add(a, v(u(l0))+12))
	if ai != 0 {
		aj = ai
		goto K
	}
	br = Fn57873(m, l0, 4)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aj = br
K:
	ak = 24
	al = 65280
	am = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = d<<(uint(ak)%32) | d&al<<(uint(am)%32) | (i(u(d)>>(uint(am)%32))&al | i(u(d)>>(uint(ak)%32)))
	return
H:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	af = 24
	ag = 65280
	ah = 8
	f = n<<(uint(af)%32) | n&ag<<(uint(ah)%32) | (i(u(n)>>(uint(ah)%32))&ag | i(u(n)>>(uint(af)%32)))
	goto I
J:
	if D == 0 {
		goto L
	}
	if o == 45 {
		d = g - f
		goto b
	}
L:
	if o == 45 {
		d = 0 - g
		goto b
	}
	if o == 42 {
		d = f * g
		goto b
	}
	bq = base.I32_div_s(g, f)
	d = bq
	goto b
F:
	bu = *I(p.Add(a, v(u(l0))+44))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	as = 24
	at = 65280
	au = 8
	h = r<<(uint(as)%32) | r&at<<(uint(au)%32) | (i(u(r)>>(uint(au)%32))&at | i(u(r)>>(uint(as)%32))) + ar
	goto G
E:
	b2 = *I(p.Add(a, v(u(l0))+44))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 20, 4)))
	a5 = *I(p.Add(a, v(u(l0))+12))
	if a5 != 0 {
		a6 = a5
		goto M
	}
	b3 = Fn57873(m, l0, 4)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a6 = b3
M:
	a7 = 24
	a8 = 65280
	a9 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4))) = C<<(uint(a7)%32) | C&a8<<(uint(a9)%32) | (i(u(C)>>(uint(a9)%32))&a8 | i(u(C)>>(uint(a7)%32)))
	return
A:
	z = *I(p.Add(a, v(u(l0))+44))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 1))))
	if bX == 6 {
		goto N
	}
	*I(p.Add(a, v(u(l0))+12)) = a0
	bY = *I(p.Add(a, v(u(z))+20))
	a4 = bY
O:
	*I(p.Add(a, v(u(l0))+20)) = a4
	b1 = 0
	*B(p.Add(a, v(u(l0))+16)) = b(b1)
	return
C:
	aS = 0
	O = *I(p.Add(a, v(u(l0))+44))
	if O == aS {
		x = aS
		goto P
	}
	aT = 0
	P = O
Q:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	aU = bR + aT
	aV = *I(p.Add(a, v(u(P))+8))
	if aV != 0 {
		aT = aU
		P = aV
		goto Q
	}
	x = aU
P:
	*I(p.Add(a, v(u(l0))+20)) = x
	aW = 0
	*B(p.Add(a, v(u(l0))+16)) = b(aW)
	aX = *I(p.Add(a, v(u(l0))+12))
	if aX == aW {
		goto R
	}
	bS = *I(p.Add(a, v(u(l0))+32))
	if u(x) <= u(bS) {
		Q = O
		aY = aX
		goto S
	}
R:
	bT = Fn57873(m, l0, x)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, v(u(l0))+44))
	Q = bV
	aY = bT
S:
	if Q == 0 {
		goto c
	}
	y = Q
	R = 0
T:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	if S == 0 {
		goto U
	}
	bW = *I(p.Add(a, v(u(y))+12))
	base.MemoryCopy(m, aY+R, bW, S)
U:
	aZ = *I(p.Add(a, v(u(y))+8))
	if aZ != 0 {
		y = aZ
		R = S + R
		goto T
	}
	goto c
D:
	H = *I(p.Add(a, v(u(l0))+44))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 20, 4)))
	if w == 0 {
		goto t
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	if J == 0 {
		goto d
	}
	aF = *I(p.Add(a, v(u(H))+12))
	aG = 1
	aH = *I(p.Add(a, v(u(aE))+12))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	K = aF + aG
	j = 0
V:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF+j)), 0, 1))))
	if bM != bL&255 {
		goto h
	}
	if u(J) < u(j+w) {
		goto d
	}
	if w == 1 {
		goto W
	}
	aI = w + -1
	L = K
	N = aH + aG
X:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if bN != bO {
		goto h
	}
	aJ = 1
	aK = aI + -1
	if aK != 0 {
		aI = aK
		L = L + aJ
		N = N + aJ
		goto X
	}
W:
	k = j + 1
Y:
	aN = *I(p.Add(a, v(u(l0))+12))
	if aN != 0 {
		aO = aN
		goto Z
	}
	bP = Fn57873(m, l0, 4)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aO = bP
Z:
	aP = 24
	aQ = 65280
	aR = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = k<<(uint(aP)%32) | k&aQ<<(uint(aR)%32) | (i(u(k)>>(uint(aR)%32))&aQ | i(u(k)>>(uint(aP)%32)))
	return
B:
	aB = *I(p.Add(a, v(u(l0))+44))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))))
	bG = i(*B(p.Add(a, v(u(t))+2)))
	bH = i(*B(p.Add(a, v(u(t))+1)))
	bI = i(*B(p.Add(a, u(t))))
	bJ = 0
	*B(p.Add(a, v(u(l0))+16)) = b(bJ)
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	F = 24
	G = 8
	*I(p.Add(a, v(u(l0))+12)) = bF + (bK + bH<<16 + bI<<(uint(F)%32) + bG<<(uint(G)%32))
	aD = 65280
	*I(p.Add(a, v(u(l0))+20)) = s<<(uint(F)%32) | s&aD<<(uint(G)%32) | (i(u(s)>>(uint(G)%32))&aD | i(u(s)>>(uint(F)%32)))
	return
z:
	E = *I(p.Add(a, v(u(l0))+44))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 68, 4)))
	if bw != 93 {
		goto aa
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 100, 4)))
	ay = bx
ab:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 92, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 36, 4)))
	az = *I(p.Add(a, v(u(l0))+12))
	if az != 0 {
		aA = az
		goto ac
	}
	bB = Fn57873(m, l0, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aA = bB
ac:
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(base.B2i32(bA == 3))
	return
aa:
	ay = E + 40
	goto ab
d:
	k = 0
	goto Y
h:
	aL = 1
	aM = j + aL
	if aM != J {
		K = K + aL
		j = aM
		goto V
	}
	goto d
N:
	bZ = *I(p.Add(a, v(u(z))+8))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	a1 = 24
	a2 = 65280
	a3 = 8
	T = A<<(uint(a1)%32) | A&a2<<(uint(a3)%32) | (i(u(A)>>(uint(a3)%32))&a2 | i(u(A)>>(uint(a1)%32)))
	if 5 <= u(T) {
		goto s
	}
	*I(p.Add(a, v(u(l0))+12)) = a0 - T + 4
	a4 = T
	goto O
u:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 12, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))))
	U = base.B2i32(b7 != 0)
	goto v
e:
	bc = *I(p.Add(a, v(u(l0))+12))
	if bc != 0 {
		bd = bc
		goto ad
	}
	ca = Fn57873(m, l0, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bd = ca
ad:
	*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 1))) = b(W)
	return
w:
	W = base.B2i32(V&255 != 0) & U
	goto e
y:
	W = base.B2i32(V&255 == 0)
	goto e
x:
	W = base.B2i32(V&255 != 0) | U
	goto e
}
func Fn57892(m *base.Module, l0 int32) {
	a := m.M
	var af, c, ag, w, ah, h, F, b, ai, q, aj, ak, r, al, am, l i
	var d, x, y, z, G, an, ao, H, K, ap, aq, ar, as, at, au, av i
	var aw, ax, ay, az, L, aA, aB, N, aC, aD, aE, aF, aG, aH, aI, aJ i
	var O, g, aK, aL, aM, aN, aO, aP, aQ, aR, aS, P, aT, Q, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, R, S, T, a4, a5, a6, a7, a8 i
	var a9, ba, W, o, X, bb, bc, e, bd, be, f, A, bf, bg, bh, s i
	var Y, bi, bj, bk, C, Z, aa, ab, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, ac, bu, bv, bw, bx, by, n, bz, bA, bB, t, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV i
	var bW, bX, bY, bZ, b0, ad, b1, D, b2 i
	var ae, b3, E, b4, b5, b6, b7, b8, b9, ca j
	_, _, _, _, _, _, _, _, _, _, _, _ = an, ap, as, aR, aW, a6, a9, bd, bq, bH, bL, bY
	af = m.G0
	c = af - 64
	m.G0 = c
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 296, 4)))
	if ah != 10 {
		goto e
	}
	h = w
	F = w + 296
i:
	b = l0
j:
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ai != 0 {
		goto f
	}
	q = *I(p.Add(a, k[22]))
	ae = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, q, i(64), 8)))))
	if -1 < ae {
		E = ae
		goto k
	}
	b3 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, q, i(72), 8)))))
	E = b3
k:
	b4 = base.I64_div_u_s(E, j(496))
	b5 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, q, i(2752), 8)))))
	if v(E+b4<<4+12) <= v(b5) {
		goto f
	}
	Fn57126(m, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 48, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 296, 4)))
	if al != 10 {
		goto l
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	*I(p.Add(a, v(u(b))+64)) = am + 1
	l = b + 56
	d = *I(p.Add(a, v(u(b))+56))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x&1024 == 0 {
		goto m
	}
	y = *I(p.Add(a, v(u(b))+60))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if y == z {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if G == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = G
	f = d
b:
	*I(p.Add(a, v(u(b))+60)) = f
	A = b
n:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 48, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 296, 4)))
	if bh != 10 {
		goto o
	}
	s = A
	Y = 0
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 970
	*I(p.Add(a, v(u(c))+44)) = 513991
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = s
	b8 = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+8)) = b8
	Fn52839(m, h, c+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if Y != 0 {
		goto q
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if bj != 10 {
		goto r
	}
q:
	if s != b {
		goto s
	}
	aa = b
	ab = b
t:
	bl = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(bl))
	bm = base.AtomicLoad32_8u(m, h, i(28))
	if bm != 1 {
		goto u
	}
	bn = 0
	base.AtomicStore32_8(m, h, i(28), bn)
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = 0
	br = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[7])) = br + 1
u:
	if ab != 0 {
		b = aa
		goto j
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	switch bs {
	case 0:
		goto v
	default:
	case 2, 3:
		goto d
	case 4:
		goto w
	}
	Fn58989(m, 0, 513991, 1039)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 795355, 513991, 1000)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = D
	F = D + 296
	goto i
x:
	bT = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(bT))
	bU = base.AtomicLoad32_8u(m, n, i(28))
	if bU != 1 {
		goto y
	}
	bV = 0
	base.AtomicStore32_8(m, n, i(28), bV)
	bW = *I(p.Add(a, v(u(n))+4))
	Fn57688(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = 0
	bZ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[7])) = bZ + 1
y:
	b0 = *I(p.Add(a, v(u(l0))+44))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 48, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 296, 4)))
	if b1 != 10 {
		goto e
	}
	D = ad
	goto h
z:
	Fn58989(m, 1088881, 513991, 1019)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn58989(m, 203945, 513991, 975)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 795301, 513991, 972)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 795355, 513991, 934)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 11
	bK = *I(p.Add(a, k[12]))
	bL = Fn9386(m, bK, 1557505, c+16)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn58989(m, 0, 501270, 93)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 795324, 513991, 852)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
C:
	bd = Fn57897(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = d
	goto b
m:
	switch x + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	case 3:
		goto F
	case 5:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	case 12:
		goto L
	case 15:
		goto M
	case 20:
		goto N
	case 21:
		goto O
	case 22:
		goto P
	case 25:
		goto Q
	case 28:
		goto R
	}
	Fn58989(m, 0, 513991, 924)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	switch x + -1042 {
	case 0:
		goto S
	case 1:
		goto C
	case 2:
		goto T
	default:
	case 7:
		goto U
	}
	Fn58989(m, 0, 513991, 890)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ap = Fn57898(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = d
	goto b
S:
	if y != z {
		goto V
	}
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 360, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 376, 8))) = b6
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if H != 0 {
		K = H
		goto W
	}
V:
	K = z
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = K
	f = d
	goto b
U:
	an = Fn57900(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = d
	goto b
c:
	*I(p.Add(a, v(u(b))+60)) = d
	if e != 0 {
		A = e
		goto n
	}
	s = 0
	Y = 1
	goto p
G:
	bb = Fn58328(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = bb
	goto c
R:
	a9 = Fn57901(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	W = d
X:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if o != 0 {
		goto Y
	}
	f = 0
	goto b
K:
	a6 = Fn58796(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = d
	goto b
Q:
	R = l
Z:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = S + 4
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if a4 != 1042 {
		R = T
		goto Z
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = a5
	f = d
	goto b
L:
	a2 = Fn58251(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = a2
	goto c
I:
	a0 = Fn58385(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	e = a0
	goto c
J:
	aY = Fn58905(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = aY
	goto c
H:
	aG = *I(p.Add(a, v(u(b))+60))
	aH = *I(p.Add(a, v(u(b))+4))
	if aG != aH {
		goto aa
	}
	aI = *I(p.Add(a, v(u(b))+40))
	*I(p.Add(a, v(u(b))+56)) = aI
	e = b
	goto c
D:
	Fn58989(m, 0, 513991, 908)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn57876(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aE
	f = d
	goto b
P:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	aA = *I(p.Add(a, v(u(d))+36))
	if aA != 0 {
		goto ab
	}
	N = 1
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4))) = N
	aC = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aC
	f = d
	goto b
O:
	ay = Fn58336(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto c
F:
	aw = Fn58447(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
	goto c
E:
	au = Fn58058(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	goto c
N:
	as = Fn57899(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = d
	goto b
ab:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	if aB == 0 {
		goto B
	}
	N = 0
	goto ac
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 552
	*I(p.Add(a, v(u(c))+56)) = 513991
	b7 = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = b7
	Fn52839(m, r, c+24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+44))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 52, 4)))
	if aK != 1 {
		goto ad
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	if aL&-3 == 0 {
		goto ae
	}
ad:
	aM = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(aM))
	aN = base.AtomicLoad32_8u(m, g, i(28))
	if aN != 1 {
		e = b
		goto c
	}
	aO = 0
	base.AtomicStore32_8(m, g, i(28), aO)
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[7])) = aS + 1
	e = b
	goto c
ae:
	*I(p.Add(a, v(u(b))+48)) = 2
	P = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(P))
	aT = base.AtomicLoad32_8u(m, g, i(28))
	if aT != 1 {
		e = P
		goto c
	}
	Q = 0
	base.AtomicStore32_8(m, g, i(28), Q)
	aU = *I(p.Add(a, v(u(g))+4))
	Fn57688(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[7])) = aX + 1
	e = Q
	goto c
Y:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 1044 {
		f = o
		goto b
	}
	if X != 1049 {
		W = o
		goto X
	}
	f = o
	goto b
s:
	if s != 0 {
		goto A
	}
	Fn57893(m, b, c+52)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(c))+52))
	if C != 0 {
		goto af
	}
	Z = b
ag:
	aa = Z
	ab = C
	goto t
af:
	Z = C
	goto ag
d:
	m.G0 = c + 64
	return
w:
	Fn57064(m, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = 1017
	*I(p.Add(a, v(u(c))+36)) = 513991
	bv = *I(p.Add(a, v(u(l0))+44))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 48, 4)))
	b9 = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, u(c))) = b9
	Fn52839(m, bw, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, v(u(l0))+44))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 48, 4)))
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	if ca == 0 {
		goto z
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 296, 4)))
	if bz == 10 {
		goto x
	}
	Fn57893(m, l0, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, v(u(l0))+44))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 48, 4)))
	bC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), u(bC))
	bD = base.AtomicLoad32_8u(m, t, i(28))
	if bD != 1 {
		goto d
	}
	bE = 0
	base.AtomicStore32_8(m, t, i(28), bE)
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	Fn57688(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[7])) = bI + 1
	goto d
v:
	bt = *I(p.Add(a, v(u(l0))+44))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 296, 4))) = 10
	D = ac
	goto h
}
func Fn58102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, aT, c, T, W, aU, aV, X, aW, Y, Z, aX, aY, aZ, a0, aa i
	var d, y, g, ab, ac, a1, a2, a3, ad, ae, a4, a5, a6, a7, af, a8 i
	var a9, ba, o, bb, ag, ah, ai, aj, t, k, bc, bd, ak, be, bf, bg i
	var bh, bi, bj, al, bk, bl, am, an, q, ao, bm, bn, ap, bo, aq, bp i
	var bq, br, ar, bs, bt, bu, bv, as, z, A, at, bw, au, bx, by, C i
	var av, aw, ax, ay, bz, az, bA, w, aA, r, s, bB, D, bC, aB, aC i
	var aD, E, aE, bD, bE, aF, F, bF, aG, bG, bH, G, bI, aH, K, L i
	var N, bJ, bK, l, bL, bM, bN, bO, bP, x, bQ, bR, aI, bS, aJ, bT i
	var bU, bV, aK, bW, bX, bY, bZ, aL, O, P, aM, b0, aN, b1, b2, Q i
	var aO, aP, aQ, aR, b3, aS, b4, b5, b6, b7, b8, b9 i
	var n, e, ca, cb, cc, cd, ce, R, cf, cg j
	_, _, _, _, _, _, _, _, _, _, _ = aU, aX, a1, a4, b6, b8, ca, cb, cc, cd, ce
	f = 0
	aT = m.G0
	c = aT - 1312
	m.G0 = c
	T = c + 184
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = f
	W = c + 196
	*I(p.Add(a, u(T))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = f
	*J(p.Add(a, v(u(c))+708)) = n
	*I(p.Add(a, v(u(c))+180)) = W
	aU = 188
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4)))))
	X = 1
	aW = aV + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4))), u(aW))
	Y = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = f
	Z = c + 740
	*I(p.Add(a, u(Y))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = f
	*J(p.Add(a, v(u(c))+1252)) = n
	*I(p.Add(a, v(u(c))+724)) = Z
	aX = 732
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4)))))
	aZ = aY + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4))), u(aZ))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 4))) = f
	*B(p.Add(a, v(u(c))+1266)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1280, 4))) = f
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	aa = *I(p.Add(a, v(u(l0))+60))
	d = c + 176
	y = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	ab = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(y)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	ac = c + 740
	*I(p.Add(a, v(u(d))+548)) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = g
	*I(p.Add(a, u(ab))) = ac
	a1 = 556
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	a3 = a2 + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(a3))
	*J(p.Add(a, u(d))) = e
	ad = c + 184
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = g
	ae = c + 196
	*I(p.Add(a, v(u(d))+4)) = ae
	*I(p.Add(a, u(ad))) = ae
	a4 = 12
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	a6 = a5 + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(a6))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 49, 1))))
	if a7&1 == 0 {
		goto f
	}
	af = *I(p.Add(a, v(u(c))+1276))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af<<2)), 14862258, 1))))
	if a8 != 1 {
		goto l
	}
	*I(p.Add(a, v(u(c))+1276)) = 2
l:
	if af != 2 {
		goto f
	}
	a9 = i(*B(p.Add(a, v(u(c))+1266)))
	if a9 != 1 {
		goto m
	}
	ba = *I(p.Add(a, v(u(c))+1268))
	o = ba<<6&8128 + 18416584
	bb = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch bb + -1 {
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
	ca = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
b:
	ag = 0
	*I(p.Add(a, v(u(c))+1268)) = ag
	*B(p.Add(a, v(u(c))+1266)) = b(ag)
m:
	*I(p.Add(a, v(u(c))+1276)) = 2
f:
	ah = c + 720
	ai = 100
	aj = aa + ai
	t = 10
r:
	if l2 != 0 {
		goto e
	}
	if t != 10 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if k == 0 {
		goto e
	}
	bc = *I(p.Add(a, v(u(l0))+100))
	bd = *I(p.Add(a, v(u(l0))+104))
	ak = Fn58294(m, bc, bd, k, a0, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.MemoryFill(m, c+16, i(0), i(63))
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 8))) = R
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 1))) = b(bf)
	bg = 1
	*B(p.Add(a, v(u(c))+96)) = b(bg)
	base.MemoryFill(m, c+112, i(0), i(60))
	*I(p.Add(a, v(u(c))+104)) = 2
	*I(p.Add(a, v(u(c))+148)) = 4
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 49, 1))))
	if bi&128 == 0 {
		goto s
	}
	Fn54359(m, k, 0, ak, 4, c+16, 511683, 2003, c+176, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
t:
	*I(p.Add(a, v(u(c))+144)) = 3
	bl = 0
	*I(p.Add(a, v(u(c))+152)) = bl
	am = 11
	an = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	q = *I(p.Add(a, v(u(c))+24))
	ao = (an + -1) & q
	switch ao + -99 {
	case 0, 2:
		N = am
		goto g
	default:
	}
	if ao&-5 == 112 {
		N = am
		goto g
	}
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u((0-an)&q)), 42, 1))))
	if -1 < bm {
		goto u
	}
	bn = *I(p.Add(a, v(u(c))+32))
	ap = bn + 64
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = q + -5
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	bq = bp | 32
	*B(p.Add(a, u(aq))) = b(bq)
	if bo == 0 {
		goto h
	}
	Fn57768(m, ap, q, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
h:
	bu = 1
	*B(p.Add(a, v(u(c))+1265)) = b(bu)
	bv = *I(p.Add(a, v(u(c))+1276))
	as = -3
	if u(as) < u(bv+as) {
		goto v
	}
	z = *I(p.Add(a, v(u(c))+728))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 520, 4)))
	if u(A) < 513 {
		C = z
		av = A
		aw = A
		ax = z
		goto w
	}
	at = Fn53450(m, ah)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(c))+728))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 520, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 520, 4)))
	C = au
	av = by
	aw = bx
	ax = at
w:
	ay = ax + av - C
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 520, 4))) = ay
	bz = *I(p.Add(a, v(u(c))+736))
	az = -16777217
	*I(p.Add(a, v(u(c))+736)) = bz - aw&az + ay&az
v:
	Fn54330(m, c+16, c+176)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(aA) <= u(w) {
		goto x
	}
	base.MemoryCopy(m, w, c+16, i(160))
	L = w + 160
i:
	*I(p.Add(a, v(u(l1))+4)) = L
	N = 10
g:
	aj = k + 348
	t = N
	goto r
c:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b8 = Fn53157(m, c+176)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	m.G0 = c + 1312
	return t
a:
	b5 = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = Fn53157(m, c+176)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
d:
	return 0
q:
	ce = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
p:
	cd = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
o:
	cc = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
n:
	cb = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto b
e:
	if l2 != 0 {
		goto z
	}
	if t == 10 {
		goto j
	}
z:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = bJ
A:
	if l == bK {
		goto j
	}
	*I(p.Add(a, v(u(c))+12)) = 2053
	*I(p.Add(a, v(u(c))+8)) = 511683
	cf = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = cf
	bL = Fn54335(m, l, 2, c+176, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto B
	}
	Fn58989(m, 116002, 511683, 2056)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
s:
	al = 0
	Fn54348(m, k, al, ak, 4, 2, c+16, al, 511683, 2003, c+176)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto t
u:
	ar = q + -6
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	bt = bs | 32
	*B(p.Add(a, u(ar))) = b(bt)
	goto h
x:
	r = *I(p.Add(a, u(l1)))
	s = w - r
	bB = base.I32_div_s(s, i(160))
	D = bB + 1
	if u(D) < 26843546 {
		goto C
	}
	Fn58138(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto c
C:
	aB = base.I32_div_s(aA-r, i(160))
	aC = aB << 1
	if u(D) < u(aC) {
		goto D
	}
	aD = D
E:
	if u(aB) < 13421772 {
		goto F
	}
	E = 26843545
G:
	if u(E) < 26843546 {
		goto H
	}
	aE = Fn9036(m, 4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = 9706648
	Fn9040(m, aE, 9706704, 3542)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto c
H:
	aF = E * 160
	F = Fn9055(m, aF)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if F != 0 {
		goto I
	}
	aG = Fn9036(m, 4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = 9706628
	Fn9040(m, aG, 9706744, 3542)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto c
D:
	aD = aC
	goto E
F:
	E = aD
	goto G
I:
	G = F + s
	base.MemoryCopy(m, G, c+16, i(160))
	bI = base.I32_div_s(s, i(-160))
	aH = G + bI*160
	if s == 0 {
		goto J
	}
	base.MemoryCopy(m, aH, r, s)
J:
	*I(p.Add(a, v(u(l1))+8)) = F + aF
	K = G + 160
	*I(p.Add(a, v(u(l1))+4)) = K
	*I(p.Add(a, u(l1))) = aH
	if r == 0 {
		L = K
		goto i
	}
	Fn9058(m, r)
	a = m.M
	L = K
	goto i
j:
	Fn57561(m, c+176)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto y
B:
	bO = 0
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u((bO-bP)&x)), 42, 1))))
	if -1 < bQ {
		goto K
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aI = bR + 64
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = x + -5
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	bU = bT & 223
	*B(p.Add(a, u(aJ))) = b(bU)
	if bS == 0 {
		goto k
	}
	Fn57768(m, aI, x, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
k:
	bY = 1
	*B(p.Add(a, v(u(c))+1265)) = b(bY)
	bZ = *I(p.Add(a, v(u(c))+1276))
	aL = -3
	if u(aL) < u(bZ+aL) {
		goto L
	}
	O = *I(p.Add(a, v(u(c))+728))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 520, 4)))
	if u(P) < 513 {
		Q = O
		aO = P
		aP = O
		aQ = P
		goto M
	}
	aM = Fn53450(m, ah)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(c))+728))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 520, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 520, 4)))
	Q = aN
	aO = b1
	aP = aM
	aQ = b2
M:
	aR = aP + aQ - Q
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 520, 4))) = aR
	b3 = *I(p.Add(a, v(u(c))+736))
	aS = -16777217
	*I(p.Add(a, v(u(c))+736)) = b3 - aO&aS + aR&aS
L:
	l = l + 160
	goto A
K:
	aK = x + -6
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	bX = bW & 223
	*B(p.Add(a, u(aK))) = b(bX)
	goto k
}
func Fn58287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bj, c, W, ai, g, bk, bl, bm, bn, bo, aj, ak, bp, al, bq, br i
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, f, X, am, an, ao, ap i
	var aq, ar, bC, bD, bE, Y, as, at, au, Z, av, aw, ax, ay, az, aA i
	var bF, bG, bH, aa, aB, aC, aD, bI, bJ, bK, aE, aF, bL, aG, bM, bN i
	var bO, bP, bQ, bR, ab, bS, bT, aH, aI, bU, aJ, bV, bW, bX, bY, bZ i
	var ac, aK, q, aL, b0, b1, aM, aN, b2, b3, b4, e, ad, r, aO, aP i
	var b5, b6, b7, aQ, aR, b8, b9, ca, aS, cb, cc, cd, y, ce, aT, cf i
	var cg, ch, ci, aU, aV, cj, aW, z, aX, aY, aZ, a0, ck, s, C, cl i
	var t, E, F, G, K, L, cm, cn, co, cp, a1, n, cq, a2, ae, cr i
	var cs, ct, a3, cu, l, a4, a5, cv, cw, cx, cy, cz, cA, cB, a6, cC i
	var cD, a7, a8, a9, ba, cE, A, N, cF, w, O, P, Q, R, T, cG i
	var cH, cI, cJ, bb, cK, af, bc, cL, ag, bd, cM, cN, cO, cP, cQ, cR i
	var cS, ah, be, bf, bg i
	var bh, cT, cU d
	var x, o, cV, cW, cX, cY, cZ, bi, c0, c1 j
	_, _, _, _, _, _, _, _, _, _, _, _ = b2, b5, b8, cn, cH, cO, cR, cV, cW, cX, cY, cZ
	bj = m.G0
	c = bj - 1632
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	g = *I(p.Add(a, u(W)))
	bk = *I(p.Add(a, v(u(W))+4))
	if bk != 0 {
		goto m
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 1))))
	if bl != 1 {
		goto n
	}
	bm = m.G1
	bn = m.G1
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn+504)), 0, 1))))
	if bo != 0 {
		goto e
	}
	aj = m.G1
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aj+504)), 0, 1))) = b(ak)
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+512)), 0, 1))))
	if bp&ak != 0 {
		goto e
	}
	al = m.G1
	bq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al+512)), 0, 1))) = b(bq)
	br = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(al+508)), 0, 4))) = br
e:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(bm+508)), 0, 4)))
	be = bs<<6&4032 + i(k[23])
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	*I(p.Add(a, u(be))) = bt + 1
n:
	bu = *I(p.Add(a, v(u(l1))+36))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	bw = *I(p.Add(a, v(u(l1))+24))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 12, 4)))
	by = Fn58289(m, g, l1, bu, bv, bx, ai)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	ah = by
f:
	m.G0 = c + 1632
	return ah
m:
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 2680, 8)))
	if base.F64_eq(bh, d(0)) != 0 {
		goto o
	}
	if base.F64_eq(bh, d(100)) != 0 {
		goto d
	}
	bA = *I(p.Add(a, v(u(g))+2676))
	if bA != 0 {
		goto d
	}
	bB = 0
	cT = *D(p.Add(a, base.MemoryEA(m, 0, 18426296, 8)))
	f = g + 176
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 2496, 4)))
	am = 1
	an = base.I32_rem_u_s(X+am, i(624))
	*I(p.Add(a, v(u(f))+2496)) = an
	ao = 2
	ap = f + X<<(uint(ao)%32)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f+an<<(uint(ao)%32))), 0, 4)))
	if aq&am != 0 {
		goto p
	}
	ar = bB
q:
	bC = base.I32_rem_u_s(X+397, i(624))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(f+bC<<2)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	Y = ar ^ bD ^ i(u(aq&2147483646|bE&-2147483648)>>1)
	*I(p.Add(a, u(ap))) = Y
	as = i(u(Y)>>11) ^ Y
	at = as<<7&-1658038656 ^ as
	au = at<<15&-272236544 ^ at
	Z = *I(p.Add(a, v(u(f))+2496))
	av = 1
	aw = base.I32_rem_u_s(Z+av, i(624))
	*I(p.Add(a, v(u(f))+2496)) = aw
	ax = 2
	ay = f + Z<<(uint(ax)%32)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f+aw<<(uint(ax)%32))), 0, 4)))
	if az&av != 0 {
		goto r
	}
	aA = 0
s:
	bF = base.I32_rem_u_s(Z+397, i(624))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(f+bF<<2)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aa = aA ^ bG ^ i(u(az&2147483646|bH&-2147483648)>>1)
	*I(p.Add(a, u(ay))) = aa
	aB = i(u(aa)>>11) ^ aa
	aC = aB<<7&-1658038656 ^ aB
	aD = aC<<15&-272236544 ^ aC
	cU = *D(p.Add(a, v(u(g))+2680))
	if base.F64_gt(base.F64_add(base.F64_mul(cT, base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(i(u(aD)>>18)^aD), d(4.294967296e+09)), base.F64_convert_i32_u(i(u(au)>>18)^au)), d(5.421010862427522e-20))), d(0)), cU) == 0 {
		goto d
	}
o:
	bI = m.G1
	bJ = m.G1
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ+504)), 0, 1))))
	if bK != 0 {
		goto g
	}
	aE = m.G1
	aF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aE+504)), 0, 1))) = b(aF)
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE+512)), 0, 1))))
	if bL&aF != 0 {
		goto g
	}
	aG = m.G1
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aG+512)), 0, 1))) = b(bM)
	bN = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+508)), 0, 4))) = bN
g:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bI+508)), 0, 4)))
	bf = bO<<6&4032 + i(k[24])
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	*I(p.Add(a, u(bf))) = bP + 1
	ah = 10
	goto f
c:
	return 0
d:
	bQ = m.G1
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 12, 4)))
	bS = m.G1
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS+504)), 0, 1))))
	if bT != 0 {
		goto h
	}
	aH = m.G1
	aI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+504)), 0, 1))) = b(aI)
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+512)), 0, 1))))
	if bU&aI != 0 {
		goto h
	}
	aJ = m.G1
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ+512)), 0, 1))) = b(bV)
	bW = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+508)), 0, 4))) = bW
h:
	bX = 508
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+bX)), 0, 4)))
	bg = bY<<6&4032 + i(k[23])
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	ac = 1
	*I(p.Add(a, u(bg))) = bZ + ac
	aK = c + 504
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = x
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 4))) = q
	aL = c + 516
	*I(p.Add(a, u(aK))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 496, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1036, 4))) = q
	*J(p.Add(a, v(u(c))+1028)) = x
	*I(p.Add(a, v(u(c))+500)) = aL
	b0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(508), 4)))))
	b1 = b0 + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(508), 4))), u(b1))
	aM = c + 1048
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1056)), 0, 4))) = q
	aN = c + 1060
	*I(p.Add(a, u(aM))) = aN
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1040, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1580, 4))) = q
	*J(p.Add(a, v(u(c))+1572)) = x
	*I(p.Add(a, v(u(c))+1044)) = aN
	b2 = 1052
	b3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1052), 4)))))
	b4 = b3 + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1052), 4))), u(b4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1588, 4))) = q
	*B(p.Add(a, v(u(c))+1586)) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1600, 4))) = q
	e = c + 496
	ad = 1
	r = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = o
	aO = c + 1048
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(ad)
	*I(p.Add(a, v(u(e))+1084)) = r
	*J(p.Add(a, v(u(e))+1076)) = o
	aP = c + 1060
	*I(p.Add(a, v(u(e))+548)) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1056)), 0, 4))) = r
	*I(p.Add(a, u(aO))) = aP
	b5 = 556
	b6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	b7 = b6 + ad
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(b7))
	*J(p.Add(a, u(e))) = o
	aQ = c + 504
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = o
	*I(p.Add(a, v(u(e))+540)) = r
	*J(p.Add(a, v(u(e))+532)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 4))) = r
	aR = c + 516
	*I(p.Add(a, v(u(e))+4)) = aR
	*I(p.Add(a, u(aQ))) = aR
	b8 = 12
	b9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	ca = b9 + ad
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(ca))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = o
	*H(p.Add(a, v(u(e))+1088)) = h(r)
	*B(p.Add(a, v(u(e))+1090)) = b(r)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	aS = *I(p.Add(a, v(u(c))+1596))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS<<2)), 14862258, 1))))
	if cb != 1 {
		goto t
	}
	*I(p.Add(a, v(u(c))+1596)) = 2
t:
	if aS != 2 {
		goto u
	}
	cc = i(*B(p.Add(a, v(u(c))+1586)))
	if cc != 1 {
		goto v
	}
	cd = *I(p.Add(a, v(u(c))+1588))
	y = cd<<6&8128 + 18416584
	ce = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch ce + -1 {
	case 0, 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	default:
	}
	cV = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8))), base.Ui64(j(1))))
b:
	aT = 0
	*I(p.Add(a, v(u(c))+1588)) = aT
	*B(p.Add(a, v(u(c))+1586)) = b(aT)
v:
	*I(p.Add(a, v(u(c))+1596)) = 2
u:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	ch = Fn54453(m, cf, ab, cg, c+496, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 184, 4)))
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(aV)), 42, 1))))
	if cj < aU {
		goto A
	}
	aW = 101
B:
	z = aV + aW
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+-2)), 0, 2))))
	aY = 8
	aZ = aX<<(uint(aY)%32) | i(u(aX)>>(uint(aY)%32))
	a0 = aZ & 65535
	ck = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	C = z & (ck - s)
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 42, 1))))
	if cl <= -1 {
		goto C
	}
	t = a0
i:
	if u(t) < u(s) {
		goto D
	}
	E = *I(p.Add(a, v(u(C))+34))
	F = *I(p.Add(a, v(u(C))+4))
	G = 24
	K = 65280
	L = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = F<<(uint(G)%32) | F&K<<(uint(L)%32) | (i(u(F)>>(uint(L)%32))&K | i(u(F)>>(uint(G)%32)))
	*I(p.Add(a, v(u(c))+32)) = t
	*I(p.Add(a, v(u(c))+40)) = z
	*I(p.Add(a, v(u(c))+36)) = (s + -1) & z
	*I(p.Add(a, v(u(c))+44)) = E<<(uint(G)%32) | E&K<<(uint(L)%32) | (i(u(E)>>(uint(L)%32))&K | i(u(E)>>(uint(G)%32)))
	cm = *I(p.Add(a, k[12]))
	cn = Fn9386(m, cm, 1557723, c+32)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ar = -1727483681
	goto q
r:
	aA = -1727483681
	goto s
a:
	cQ = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cR = Fn53157(m, c+496)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto c
z:
	cZ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8))), base.Ui64(j(1))))
	goto b
y:
	cY = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8))), base.Ui64(j(1))))
	goto b
x:
	cX = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8))), base.Ui64(j(1))))
	goto b
w:
	cW = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8))), base.Ui64(j(1))))
	goto b
A:
	aW = 99
	goto B
C:
	if aZ&65535 == 0 {
		t = aU
		goto i
	}
	t = (s + -1) & (z + a0)
	goto i
D:
	if u(s) < 4 {
		goto F
	}
	a1 = i(u(s) >> 2)
G:
	n = Fn59055(m, 0, a1, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if n == 0 {
		goto H
	}
	a2 = n + 16
	bi = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = bi
	ae = n + 24
	cr = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = cr
	*I(p.Add(a, u(a2))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = n
	cs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4)))))
	ct = cs + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ae, i(0), 4))), u(ct))
H:
	if t != 0 {
		goto I
	}
	a3 = 0
J:
	*I(p.Add(a, v(u(c))+492)) = n
	cu = *I(p.Add(a, k[5]))
	l = a3
	a4 = cu
K:
	if (a4+-1)&l&-5 == 112 {
		goto j
	}
	*I(p.Add(a, v(u(c))+80)) = 100
	*I(p.Add(a, v(u(c))+68)) = 338
	*I(p.Add(a, v(u(c))+64)) = 511506
	a5 = c + 80
	*I(p.Add(a, v(u(c))+76)) = a5
	*I(p.Add(a, v(u(c))+72)) = l
	c0 = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+24)) = c0
	cv = Fn59087(m, l, ab, a5, -1, c+24, c+492)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+76)) = cv
	cx = *I(p.Add(a, v(u(l1))+24))
	cy = Fn58206(m, cx, c+72, c+76, c+492, c+496)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto k
	}
	cA = *I(p.Add(a, v(u(c))+72))
	cB = *I(p.Add(a, v(u(c))+76))
	a6 = Fn58289(m, g, l1, cA, cB, ab, ai)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if a6 == 10 {
		goto L
	}
	*I(p.Add(a, v(u(g))+12)) = a6
j:
	Fn57561(m, c+496)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(c))+492))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	Fn59059(m, af)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if bc == 0 {
		goto M
	}
	ag = bc
N:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	Fn59057(m, af, ag)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if bd != 0 {
		ag = bd
		goto N
	}
M:
	cN = *I(p.Add(a, v(u(g))+12))
	cO = Fn53157(m, c+496)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ah = cN
	goto f
F:
	a1 = 64
	goto G
I:
	a3 = C + t
	goto J
k:
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-2)), 0, 2))))
	a8 = 8
	a9 = a7<<(uint(a8)%32) | i(u(a7)>>(uint(a8)%32))
	ba = a9 & 65535
	cE = 0
	A = *I(p.Add(a, k[5]))
	N = (cE - A) & l
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 42, 1))))
	if -1 < cF {
		w = ba
		goto l
	}
	if a9&65535 != 0 {
		goto O
	}
	w = 0
l:
	if u(w) < u(A) {
		goto P
	}
	O = *I(p.Add(a, v(u(N))+34))
	P = *I(p.Add(a, v(u(N))+4))
	Q = 24
	R = 65280
	T = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = P<<(uint(Q)%32) | P&R<<(uint(T)%32) | (i(u(P)>>(uint(T)%32))&R | i(u(P)>>(uint(Q)%32)))
	*I(p.Add(a, u(c))) = w
	*I(p.Add(a, v(u(c))+8)) = l
	*I(p.Add(a, v(u(c))+4)) = (A + -1) & l
	*I(p.Add(a, v(u(c))+12)) = O<<(uint(Q)%32) | O&R<<(uint(T)%32) | (i(u(O)>>(uint(T)%32))&R | i(u(O)>>(uint(Q)%32)))
	cG = *I(p.Add(a, k[12]))
	cH = Fn9386(m, cG, 1557723, c)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto E
L:
	cD = *I(p.Add(a, v(u(g))+12))
	if cD != 10 {
		goto j
	}
	goto k
O:
	w = (A + -1) & (l + ba)
	goto l
P:
	if w != 0 {
		goto Q
	}
	bb = 0
R:
	l = bb
	a4 = A
	goto K
Q:
	bb = N + w
	goto R
}
func Fn58440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bm, c, bn, bo, aj, bp, ak, al, k, C, N, bq, br, bs, bt, am i
	var s, bu, bv, an, ao, bw, bx, t, ap, by, bz, aq, ar, bA, as, bB i
	var E, O, bC, bD, at, P, au, bE, w, av, bF, bG, aw, f, ax, ay i
	var az, bH, aA, bI, e, aB, aC, bJ, bK, aD, bL, bM, bN, aE, Q, bO i
	var aF, bP, bQ, bR, bS, aG, l, bT, aH, R, bU, bV, bW, bX, aI, aJ i
	var bY, bZ, b0, b1, aK, b2, aL, aM, F, b3, b4, b5, b6, b7, b8, b9 i
	var ca, cb, cc, aN, aO, S, o, cd, aP, T, ce, cf, cg, G, ch, aQ i
	var aR, ci, cj, ck, cl, aS, cm, aT, aU, x, cn, co, cp, cq, cr, aV i
	var cs, V, aW, ct, cu, y, W, aX, aY, cv, X, Y, Z, cw, aZ, cx i
	var cy, a0, a1, z, a2, cz, cA, aa, cB, a3, a4, a5, cC, cD, n, q i
	var cE, cF, ab, ac, ad, cG, a6, cH, cI, cJ, r, a7, a8, cK, cL, cM i
	var cN, cO, a9, K, ba, bb, A, L, bc, bd, cP, cQ, ae, af, ag, be i
	var bf, bg, bh, bi, ah, cR, cS, cT, cU, g, bj, ai i
	var cV, cW, bk, bl, cX, cY j
	var cZ, c0, c1, c2, c3, c4, c5, c6 d
	_, _, _ = bL, b4, co
	bm = m.G0
	c = bm - 128
	m.G0 = c
	if l4 == 0 {
		goto v
	}
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(bn)
v:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aj = i(u(bo)>>13) & 1023
	if aj != 0 {
		goto w
	}
	ai = 0
g:
	m.G0 = c + 128
	return ai & 1
w:
	bp = *I(p.Add(a, v(u(l0))+20))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 100, 4)))
	al = 0
	k = al
	C = al
x:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(N)
	*I(p.Add(a, v(u(c))+104)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	bq = i(*B(p.Add(a, v(u(c))+109)))
	br = bq & 252
	*B(p.Add(a, v(u(c))+109)) = b(br)
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	*I(p.Add(a, v(u(c))+120)) = bs & -536870912
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	am = bt + C*12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 2))))
	bv = *I(p.Add(a, v(u(s))+4))
	an = bv & 8192
	if an == N {
		goto y
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if ao == 0 {
		g = k
		goto b
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	t = bx
	ap = ao
z:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+41)), 0, 1))))
	if by&32 == 0 {
		goto A
	}
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if bz == bw {
		f = t
		ax = s
		goto h
	}
A:
	aq = ap + -1
	if aq != 0 {
		t = t + 96
		ap = aq
		goto z
	}
	g = k
b:
	bj = C + 1
	if bj != aj {
		k = g
		C = bj
		goto x
	}
	ai = g
	goto g
h:
	if l2 == 0 {
		goto c
	}
	ay = bu & 1023
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if an == 0 {
		goto B
	}
	bH = i(*H(p.Add(a, v(u(l2))+2)))
	aA = 20
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	e = az + bH*aA + bI*aA
C:
	aB = *I(p.Add(a, v(u(l0))+32))
	if C != 0 {
		goto i
	}
	if aB&4096 == 0 {
		goto i
	}
	aC = 0
	*I(p.Add(a, v(u(c))+28)) = aC
	if l3 == aC {
		goto D
	}
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 8)))
	*J(p.Add(a, v(u(c))+16)) = cV
j:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if bQ != 1 {
		goto E
	}
	bR = *I(p.Add(a, u(e)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aG = 0
	l = Fn59055(m, aG, 100, aG)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if l == 0 {
		goto F
	}
	aH = l + 16
	bk = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = bk
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bk
	R = l + 24
	bU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = bU
	*I(p.Add(a, u(aH))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = l
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4)))))
	bW = bV + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), u(bW))
F:
	if l3 != 0 {
		aI = l3
		goto G
	}
	bX = *I(p.Add(a, v(u(l0))+20))
	aI = bX + 100
G:
	aJ = 0
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	bZ = Fn56659(m, aJ, bY, c+28, aJ, bR, c+16, bS, l)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *I(p.Add(a, v(u(c))+28))
	aL = b1
	aM = bZ
	F = l
H:
	b3 = *I(p.Add(a, v(u(l0))+56))
	b4 = Fn35223(m, b3, aM, aL, 2, c+64, c+12)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))))
	if b6 != 1 {
		goto I
	}
	if l5 != 2 {
		goto k
	}
	b7 = *I(p.Add(a, v(u(l0))+20))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 48, 1))))
	if b8&32 == 0 {
		goto k
	}
	b9 = *I(p.Add(a, v(u(f))+28))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	aN = 20
	aO = b9 + ca + -20
J:
	if F != 0 {
		G = F
		goto l
	}
	S = 0
	o = Fn59055(m, S, 100, S)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if o == 0 {
		G = S
		goto l
	}
	aP = o + 16
	bl = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = bl
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bl
	T = o + 24
	ce = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = ce
	*I(p.Add(a, u(aP))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = o
	cf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4)))))
	cg = cf + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, T, i(0), 4))), u(cg))
	G = o
l:
	if l3 != 0 {
		aQ = l3
		goto K
	}
	ch = *I(p.Add(a, v(u(l0))+20))
	aQ = ch + 100
K:
	aR = 0
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	cj = Fn56659(m, aR, ci, c+28, aR, aO, c+16, aN, G)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *I(p.Add(a, v(u(c))+28))
	aT = cj
	aU = cl
	x = G
L:
	cn = *I(p.Add(a, v(u(l0))+56))
	co = Fn35223(m, cn, aT, aU, 2, c+32, c+8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *I(p.Add(a, v(u(c))+8))
	cr = *I(p.Add(a, v(u(c))+12))
	if cq != cr {
		goto c
	}
	if x == 0 {
		goto m
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	Fn59059(m, x)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if aV == 0 {
		goto m
	}
	V = aV
M:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	Fn59057(m, x, V)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aW != 0 {
		V = aW
		goto M
	}
m:
	cZ = *D(p.Add(a, v(u(c))+64))
	c0 = *D(p.Add(a, v(u(c))+32))
	if base.F64_ne(cZ, c0) != 0 {
		goto c
	}
	c1 = *D(p.Add(a, v(u(c))+72))
	c2 = *D(p.Add(a, v(u(c))+40))
	if base.F64_ne(c1, c2) != 0 {
		goto c
	}
	c3 = *D(p.Add(a, v(u(c))+80))
	c4 = *D(p.Add(a, v(u(c))+48))
	if base.F64_ne(c3, c4) != 0 {
		goto c
	}
	c5 = *D(p.Add(a, v(u(c))+88))
	c6 = *D(p.Add(a, v(u(c))+56))
	if base.F64_eq(c5, c6) != 0 {
		g = k
		goto b
	}
c:
	ai = 1
	goto g
y:
	ar = -1
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	as = bA & 1023
	if as == 0 {
		P = ar
		goto n
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 60, 4)))
	E = bB
	O = 0
N:
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 2))))
	if bC&4095 != 0 {
		goto o
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if bD != s {
		goto o
	}
	P = O
n:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if au == 0 {
		g = k
		goto b
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	w = bE
	av = au
O:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+41)), 0, 1))))
	if bF&32 != 0 {
		goto p
	}
	bG = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	if bG != P {
		goto p
	}
	f = w
	ax = 0
	goto h
P:
	P = ar
	goto n
o:
	at = O + 1
	if as != at {
		E = E + 12
		O = at
		goto N
	}
	goto P
p:
	aw = av + -1
	if aw != 0 {
		w = w + 96
		av = aw
		goto O
	}
	g = k
	goto b
Q:
	Fn58989(m, 295025, 516888, 1618)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn58989(m, 909095, 516888, 1616)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	e = az + ay*20
	goto C
i:
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 2))))
	y = cu & 4095
	if y == 0 {
		n = e
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if W == -1 {
		n = e
		goto d
	}
	if l3 == 0 {
		goto S
	}
	aX = 0
	*I(p.Add(a, v(u(c))+100)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if aY == aX {
		goto q
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	X = l3 + 28
	Y = cv
	Z = 0
T:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if ay != cw {
		goto U
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4))) = aZ
	if aZ != 0 {
		goto V
	}
	z = 11179840
r:
	if z == 0 {
		n = e
		goto d
	}
	if z == 11179840 {
		goto c
	}
	a2 = *I(p.Add(a, v(u(c))+100))
	if a2 != 0 {
		a3 = z
		a4 = a2
		goto s
	}
	Fn58989(m, 1083504, 516888, 1622)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bJ = *I(p.Add(a, v(u(l0))+20))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 48, 4)))
	aD = i(u(bK)>>1) & 15
	if aD == 0 {
		cW = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, v(u(c))+16)) = cW
		goto j
	}
	*I(p.Add(a, v(u(c))+16)) = i(512) << (uint(aD) % 32) & 130048
	bL = 0
	bM = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bN = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aE = (bM | bN<<16) & 131071
	if aE != 0 {
		goto W
	}
	Q = 147456
X:
	*H(p.Add(a, v(u(c))+20)) = h(Q)
	bO = i(*B(p.Add(a, v(u(c))+22)))
	aF = 16
	bP = i(u(bO<<(uint(aF)%32)&16515072|Q) >> (uint(aF) % 32))
	*B(p.Add(a, v(u(c))+22)) = b(bP)
	goto j
W:
	Q = aE | 131072
	goto X
E:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(c))+28)) = aK
	b2 = *I(p.Add(a, u(e)))
	aL = aK
	aM = b2
	F = 0
	goto H
a:
	return 0
I:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	*I(p.Add(a, v(u(c))+28)) = aS
	cm = *I(p.Add(a, v(u(f))+28))
	aT = cm
	aU = aS
	x = F
	goto L
k:
	cb = *I(p.Add(a, v(u(f))+28))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	aN = cc
	aO = cb
	goto J
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 13, 1))))
	if cE&64 == 0 {
		goto Y
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if q != cF {
		goto e
	}
	if q != -4 {
		g = k
		goto b
	}
	ab = *I(p.Add(a, u(n)))
	ac = *I(p.Add(a, v(u(f))+28))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	if ad != cG {
		K = 0
		goto f
	}
	a6 = 1
	if ad == 0 {
		K = a6
		goto f
	}
	cH = *I(p.Add(a, u(ab)))
	cI = *I(p.Add(a, v(u(ac))+4))
	cJ = *I(p.Add(a, v(u(ab))+4))
	r = 0
	a7 = ad
Z:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+r)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cI+r)), 0, 4)))
	if a8 != cK {
		goto t
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cH+r)), 0, 4)))
	cM = *I(p.Add(a, u(ac)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM+r)), 0, 4)))
	cO = Fn9463(m, cL, cN, a8)
	a = m.M
	if cO != 0 {
		goto t
	}
	a9 = a7 + -1
	if a9 == 0 {
		K = a6
		goto f
	}
	r = r + 4
	a7 = a9
	goto Z
s:
	a5 = c + 112
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8))) = cX
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = cC
	*I(p.Add(a, u(a5))) = a4
	cY = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+104)) = cY
	cD = 0
	*B(p.Add(a, v(u(c))+108)) = b(cD)
	*I(p.Add(a, v(u(c))+104)) = a3
	n = c + 104
	goto d
S:
	cA = i(*B(p.Add(a, v(u(e))+4)))
	if cA != 1 {
		n = e
		goto d
	}
	if u(W) <= 20 {
		goto R
	}
	aa = W + -20
	*I(p.Add(a, v(u(c))+100)) = aa
	if aB&64 != 0 {
		goto aa
	}
	if u(aa) < u(y) {
		goto Q
	}
aa:
	cB = *I(p.Add(a, u(e)))
	a3 = cB
	a4 = aa
	goto s
q:
	z = 0
	goto r
U:
	a0 = 4
	a1 = Z + 1
	if aY != a1 {
		X = X + a0
		Y = Y + a0
		Z = a1
		goto T
	}
	goto q
V:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	z = cx + cy*Z
	goto r
e:
	if l4 == 0 {
		goto c
	}
	cR = i(*B(p.Add(a, v(u(n))+13)))
	if cR&64 != 0 {
		g = 1
		goto b
	}
	cS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(cS)
	goto c
Y:
	ba = y + -1
	if u(q) <= u(ba) {
		goto ab
	}
	bb = y
ac:
	if q == -1 {
		goto ad
	}
	A = bb
ae:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if u(L) <= u(ba) {
		goto af
	}
	bc = y
ag:
	if L == -1 {
		goto ah
	}
	bd = bc
ai:
	if A != bd {
		goto e
	}
	if A == -1 {
		g = k
		goto b
	}
	cP = *I(p.Add(a, u(n)))
	cQ = *I(p.Add(a, v(u(f))+28))
	ae = 0
	if A == ae {
		ah = ae
		goto u
	}
	af = cP
	ag = cQ
	be = A
aj:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if bf != bg {
		goto ak
	}
	bh = 1
	bi = be + -1
	if bi != 0 {
		af = af + bh
		ag = ag + bh
		be = bi
		goto aj
	}
	ah = ae
u:
	if ah == 0 {
		g = k
		goto b
	}
	goto e
al:
	if K == 0 {
		goto e
	}
	g = k
	goto b
f:
	goto al
t:
	K = 0
	goto f
ab:
	bb = q
	goto ac
ad:
	A = q
	goto ae
af:
	bc = L
	goto ag
ah:
	bd = L
	goto ai
ak:
	ah = bf - bg
	goto u
}
func Fn58892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, aZ, c, ab, ac, a0, a1, ad, a2, ae, af, a3, a4, a5, a6, a7 i
	var x, ag, ah, e, ai, aj, ak, G, K, f, a8, al, a9, ba, bb, y i
	var bc, bd, be, bf, am, bg, bh, bi, bj, r, L, bk, bl, d, N, o i
	var an, ao, bm, bn, bo, ap, aq, bp, bq, br, bs, bt, O, bu, bv, s i
	var ar, bw, as, P, bx, z, A, Q, at, by, au, bz, bA, av, bB, bC i
	var aw, g, ax, ay, R, T, t, bD, bE, az, bF, bG, aA, bH, bI, bJ i
	var V, bK, bL, aB, bM, bN, bO, aC, bP, bQ, bR, aD, bS, C, aE, aF i
	var aG, bT, bU, W, D, aH, X, aI, aJ, aK, bV, aL, Y, bW, bX, bY i
	var bZ, Z, aM, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, w, aN, aO i
	var ca, aP, aQ, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, aR, E, cr, cs, ct, cu, aS, F, cv, cw, cx, cy i
	var q, aT, cz, aU, l, cA, cB, aa, aV, aW, cC, cD, aX, aY, cE, cF j
	var cG, cH j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a0, a3, bg, bm, bp, bB, bI, bQ, b1, ca, cb, ci, cn, ct, cx
	n = 0
	q = 0
	aZ = m.G0
	c = aZ - 9872
	m.G0 = c
	ab = c + 536
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 4))) = n
	ac = c + 548
	*I(p.Add(a, u(ab))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1068, 4))) = n
	*J(p.Add(a, v(u(c))+1060)) = q
	*I(p.Add(a, v(u(c))+532)) = ac
	a0 = 540
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(540), 4)))))
	ad = 1
	a2 = a1 + ad
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(540), 4))), u(a2))
	ae = c + 1080
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1088)), 0, 4))) = n
	af = c + 1092
	*I(p.Add(a, u(ae))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1072, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1612, 4))) = n
	*J(p.Add(a, v(u(c))+1604)) = q
	*I(p.Add(a, v(u(c))+1076)) = af
	a3 = 1084
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1084), 4)))))
	a5 = a4 + ad
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1084), 4))), u(a5))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1620, 4))) = n
	*B(p.Add(a, v(u(c))+1618)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1632, 4))) = n
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if a6 == 4 {
		goto b
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 4)))
	if a7 != 0 {
		goto b
	}
	aT = 0
	*J(p.Add(a, v(u(c))+520)) = aT
	*I(p.Add(a, v(u(c))+516)) = c + 520
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1688, 8))) = aT
	*I(p.Add(a, v(u(c))+1680)) = l0
	*I(p.Add(a, v(u(c))+1684)) = c + 1688
	x = c + 1684
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18516760, 4)))
	if ag != 0 {
		goto l
	}
	ah = 18516760
	G = ah
	K = ah
d:
	f = Fn9055(m, 32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	al = Fn9036(m, 4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 9706628
	Fn9040(m, al, 9706744, 3542)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cx = Fn53157(m, c+528)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	m.G0 = c + 9872
	return
o:
	aS = c + 516
	F = *I(p.Add(a, v(u(c))+520))
	if F == 0 {
		goto p
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn58932(m, aS, cv)
	a = m.M
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	Fn58932(m, aS, cw)
	a = m.M
	Fn9058(m, F)
	a = m.M
p:
	goto b
a:
	cq = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = c + 516
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	if E == 0 {
		goto q
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn58932(m, aR, cr)
	a = m.M
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	Fn58932(m, aR, cs)
	a = m.M
	Fn9058(m, E)
	a = m.M
q:
	ct = Fn53157(m, c+528)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
c:
	return
e:
	if r == 0 {
		goto r
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn58932(m, x, bk)
	a = m.M
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn58932(m, x, bl)
	a = m.M
	Fn9058(m, r)
	a = m.M
r:
	d = c + 528
	N = 1
	o = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = l
	an = c + 1080
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(N)
	*I(p.Add(a, v(u(d))+1084)) = o
	*J(p.Add(a, v(u(d))+1076)) = l
	ao = c + 1092
	*I(p.Add(a, v(u(d))+548)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1088)), 0, 4))) = o
	*I(p.Add(a, u(an))) = ao
	bm = 556
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bo = bn + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bo))
	*J(p.Add(a, u(d))) = l
	ap = c + 536
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = l
	*I(p.Add(a, v(u(d))+540)) = o
	*J(p.Add(a, v(u(d))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 4))) = o
	aq = c + 548
	*I(p.Add(a, v(u(d))+4)) = aq
	*I(p.Add(a, u(ap))) = aq
	bp = 12
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	br = bq + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(br))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = l
	*H(p.Add(a, v(u(d))+1088)) = h(o)
	*B(p.Add(a, v(u(d))+1090)) = b(o)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 212, 4)))
	*I(p.Add(a, v(u(c))+1668)) = bs
	bt = *I(p.Add(a, v(u(l1))+180))
	*I(p.Add(a, v(u(c))+1664)) = bt
	*I(p.Add(a, v(u(c))+1684)) = 127
	*I(p.Add(a, v(u(c))+1680)) = 501171
	cA = *J(p.Add(a, v(u(c))+1680))
	*J(p.Add(a, v(u(c))+24)) = cA
	O = 0
	bu = Fn53750(m, c+1664, l1+184, 2, O, O, c+24, c+528, O)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	s = L + 20
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 184, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 216, 4)))
	as = 0
	*I(p.Add(a, v(u(c))+512)) = as
	*I(p.Add(a, v(u(c))+508)) = as
	P = L + 24
	cB = Fn7923(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	z = ar + bw
	A = ar
	aa = cB
	Q = 0
s:
	at = 0
	*B(p.Add(a, v(u(c))+498)) = b(at)
	by = *I(p.Add(a, k[5]))
	au = (at - by) & z
	if A == au {
		av = A
		goto t
	}
	bz = *I(p.Add(a, v(u(c))+508))
	*I(p.Add(a, v(u(c))+508)) = bz + 1
	Fn57569(m, c+528, A, 2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	av = au
t:
	bB = Fn58741(m, z, c+504, c+500, c+499, c+1680, c+1664, c+498)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aw == 0 {
		R = P
		T = P
		goto f
	}
	aV = *J(p.Add(a, v(u(c))+1664))
	g = aw
g:
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if v(aW) <= v(aV) {
		goto u
	}
	ax = *I(p.Add(a, u(g)))
	if ax != 0 {
		g = ax
		goto g
	}
	R = g
	T = g
f:
	t = Fn58933(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cC = *J(p.Add(a, v(u(c))+1664))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8))) = cC
	*J(p.Add(a, u(t))) = 0
	*I(p.Add(a, v(u(t))+8)) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = t
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	if az == 0 {
		goto v
	}
	*I(p.Add(a, u(s))) = az
v:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Fn13373(m, bF, t)
	a = m.M
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, v(u(s))+8)) = bG + 1
	cD = *J(p.Add(a, v(u(c))+1664))
	*U(p.Add(a, v(u(c))+340)) = u(cD)
	aA = Fn53425(m, c+344, 3, 14018, c+340)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = 11150376
	bI = Fn59015(m, aA)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	V = Q + 1
w:
	bK = *I(p.Add(a, v(u(l1))+192))
	bL = *I(p.Add(a, v(u(l1))+196))
	aB = Fn58951(m, z, bK, bL, 0, c+528)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(c))+512))
	*I(p.Add(a, v(u(c))+512)) = bN + 1
	aX = Fn7923(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if aX-aa < 30000000000 {
		aY = aa
		goto x
	}
	aC = Fn53417(m, c+188, 3, 14020, c+512, c+508)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = 11150376
	bQ = Fn59015(m, aC)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aY = aX
x:
	if aB != 0 {
		z = aB
		A = av
		aa = aY
		Q = V
		goto s
	}
	*I(p.Add(a, v(u(c))+36)) = 11200428
	aD = Fn15420(m, c+40)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+180)) = 12884915909
	C = 14021
	aE = 0
	aF = *I(p.Add(a, k[8]))
	if aF == aE {
		goto h
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 52, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	if bT == 0 {
		goto h
	}
	bU = Fn11504(m, aG, C)
	a = m.M
	Y = bU
i:
	*I(p.Add(a, v(u(c))+8)) = V
	bW = *I(p.Add(a, v(u(c))+512))
	*I(p.Add(a, u(c))) = bW
	bX = *I(p.Add(a, v(u(c))+508))
	*I(p.Add(a, v(u(c))+4)) = bX
	bY = Fn9423(m, c+1680, 8192, Y, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1672)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+1664)) = 0
	if u(bY+-1) <= 8190 {
		goto y
	}
	Z = 0
	w = Z
	aN = Z
	aO = Z
z:
	ca = base.B2i32(base.I32_extend8_s(w) < 0)
	if base.I32_extend8_s(w) < 0 {
		goto A
	}
	aP = c + 1664
B:
	if base.I32_extend8_s(w) < 0 {
		goto C
	}
	aQ = w & 255
D:
	cb = Fn9639(m, aD, aP, aQ)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto E
	}
	ck = i(*S(p.Add(a, v(u(c))+1675)))
	if -1 < ck {
		goto F
	}
	cl = *I(p.Add(a, v(u(c))+1664))
	cm = *I(p.Add(a, v(u(c))+1672))
	Fn9018(m, cl, cm&2147483647)
	a = m.M
F:
	*I(p.Add(a, v(u(c))+36)) = 11150376
	cn = Fn59015(m, c+36)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn57561(m, c+528)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto o
l:
	e = ag
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if u(ai) <= u(l0) {
		goto G
	}
	aj = *I(p.Add(a, u(e)))
	if aj != 0 {
		e = aj
		goto j
	}
	G = e
	K = e
	goto d
H:
	G = e
	K = e + 4
	goto d
G:
	if !(u(ai) < u(l0)) {
		r = 0
		L = e
		goto e
	}
	ak = *I(p.Add(a, v(u(e))+4))
	if ak != 0 {
		e = ak
		goto j
	}
	goto H
m:
	aU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aU
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = aU
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = f
	*I(p.Add(a, v(u(f))+16)) = l0
	*I(p.Add(a, v(u(f))+8)) = G
	*I(p.Add(a, v(u(f))+20)) = f + 24
	be = 0
	bf = *I(p.Add(a, k[25]))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	if am == be {
		goto I
	}
	*I(p.Add(a, k[25])) = am
I:
	bg = 0
	bh = *I(p.Add(a, k[26]))
	Fn13373(m, bh, f)
	a = m.M
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18516764, 4)))
	*I(p.Add(a, k[27])) = bi + 1
	bj = *I(p.Add(a, v(u(c))+1688))
	r = bj
	L = f
	goto e
n:
	bb = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1688, 4)))
	if y == 0 {
		goto J
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn58932(m, x, bc)
	a = m.M
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn58932(m, x, bd)
	a = m.M
	Fn9058(m, y)
	a = m.M
J:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
K:
	R = g
	T = g + 4
	goto f
u:
	if v(aV) <= v(aW) {
		V = Q
		goto w
	}
	ay = *I(p.Add(a, v(u(g))+4))
	if ay != 0 {
		g = ay
		goto g
	}
	goto K
h:
	W = aE
	D = -40
L:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[9]))), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[10]))), 0, 4)))
	if C < X {
		goto M
	}
	if C < aH+X {
		goto N
	}
M:
	aI = D + 4
	if aI != 0 {
		W = aH + W
		D = aI
		goto L
	}
	Y = 0
	goto i
N:
	aJ = 0
	aK = W + C - X
	if aK < aJ {
		aL = aJ
		goto O
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aK*24+i(k[11]))), 0, 4)))
	aL = bV
O:
	Y = aL
	goto i
k:
	ch = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = Fn15421(m, aD)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto a
y:
	aM = c + 1680
	b0 = Fn9478(m, aM)
	a = m.M
	b1 = Fn7953(m, c+1664, aM, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		b7 = *I(p.Add(a, v(u(c))+1668))
		b8 = *I(p.Add(a, v(u(c))+1664))
		b9 = i(*B(p.Add(a, v(u(c))+1675)))
		w = b9
		aN = b7
		aO = b8
		goto z
	}
	b3 = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1675, 1))))
	if -1 < b4 {
		goto P
	}
	b5 = *I(p.Add(a, v(u(c))+1664))
	b6 = *I(p.Add(a, v(u(c))+1672))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto k
E:
	cd = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1675, 1))))
	if -1 < ce {
		goto Q
	}
	cf = *I(p.Add(a, v(u(c))+1664))
	cg = *I(p.Add(a, v(u(c))+1672))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto k
A:
	aP = aO
	goto B
C:
	aQ = aN
	goto D
}
func Fn60818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, aQ, f, k, Z, aR, aS, aa, ab, ac, aT, aU, N, ad, ae, aV i
	var aW, af, g, ag, O, d, aX, aY, aZ, a0, ah, ai, aj, l, s, C i
	var a1, c, a2, a3, ak, a4, a5, a6, al, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt i
	var bu, bv, am, bw, bx, by, bz, bA, bB, bC, t, P, bD, an, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, ao, bO, Q, bP, ap, aq, bQ, bR i
	var bS, ar, as, bT, bU, bV, bW, bX, bY, bZ, b0, b1, at, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, R, cf, cg, ch, ci, cj i
	var au, av, ck, S, aw, cl, ax, ay, cm, cn, az, co, cp, cq, cr, D i
	var n, aA, aB, aC, aD, aE, T, q, E, w, x, cs, F, ct, cu, U i
	var cv, cw, y, z, A, aF, aG, G, e, K, cx, r, cy, cz, cA, V i
	var cB, cC, W, cD, cE, cF, cG, aH, cH, cI, cJ, cK, cL, cM, cN, cO i
	var cP, aI, o, aJ, aK, cQ, cR, cS, aL, aM, aN, aO, cT, X, aP i
	var L j
	_ = cC
	Y = 0
	aQ = m.G0
	f = aQ - 32
	m.G0 = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 436, 4)))
	aR = *I(p.Add(a, v(u(k))+364))
	aS = *I(p.Add(a, v(u(k))+376))
	aa = *I(p.Add(a, v(u(k))+372))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4))) = Y
	ab = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = (aS + aa) * ab
	ac = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(f+ac)), 0, 4))) = f + ab
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l1
	*I(p.Add(a, u(f))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = aa * 68
	*I(p.Add(a, v(u(f))+4)) = aR<<6 + 64
	aT = Fn52147(m, Y, ac, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto k
	}
	aP = 128
l:
	m.G0 = f + 32
	return aP
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, v(u(k))+372))
	if ae == 0 {
		goto m
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	af = ae
	g = aV
	ag = aW
	O = 0
n:
	d = ad + O*68
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 2))))
	aY = aX & 1153
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 2))) = h(aY)
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(aZ)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = ag
	a0 = *I(p.Add(a, v(u(g))+28))
	*H(p.Add(a, v(u(d))+10)) = h(a0)
	ah = *I(p.Add(a, v(u(g))+12))
	*H(p.Add(a, v(u(d))+4)) = h(ah)
	ai = 0
	if ah == ai {
		S = af
		aw = ai
		goto o
	}
	aj = 0
	l = aj
	s = 12
	C = aj
p:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(a1+s+-12)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 160, 4)))
	ak = m.T0[a3].(func(*base.Module, i) i)(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, v(u(d))+32))
	a6 = *I(p.Add(a, v(u(g))+52))
	al = a6 + s
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(al+6)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(a5+l+14)), 0, 2))) = h(a7)
	if Z&2 != 0 {
		goto q
	}
	a8 = i(*B(p.Add(a, v(u(g))+4)))
	if a8&38 == 0 {
		goto c
	}
q:
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	if u(a9) < 9 {
		goto e
	}
	switch ak + -1 {
	case 0, 6:
		goto f
	case 1:
		goto r
	default:
	}
e:
	if C != 0 {
		goto c
	}
	by = i(*B(p.Add(a, v(u(g))+4)))
	if by&1 == 0 {
		goto s
	}
	bz = *I(p.Add(a, u(g)))
	if u(bz) < 17 {
		goto c
	}
s:
	bA = i(*H(p.Add(a, v(u(d))+6)))
	bB = bA | 32
	*H(p.Add(a, v(u(d))+6)) = h(bB)
c:
	bC = *I(p.Add(a, v(u(d))+32))
	t = bC + l
	*B(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 1))) = b(ak)
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 1))) = b(P)
	bD = *I(p.Add(a, v(u(g))+52))
	an = bD + s
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 2))) = h(bE)
	*H(p.Add(a, base.MemoryEA(m, v(u(t+22)), 0, 2))) = h(P)
	*H(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 2))) = h(P)
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(an+-8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 4))) = bF
	bG = *I(p.Add(a, u(c)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 152, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		ao = 15060140
		goto t
	}
	bK = *I(p.Add(a, u(c)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 308, 4)))
	bM = m.T0[bL].(func(*base.Module, i) i)(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ao = bM
t:
	bO = *I(p.Add(a, v(u(d))+32))
	Q = bO + l
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(Q+18)), 0, 2))) = h(bP)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ap != 0 {
		goto u
	}
	aq = 0
	ar = aq
	as = aq
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 4))) = as
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+21)), 0, 1))) = b(ar)
	bT = *I(p.Add(a, u(c)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 168, 4)))
	bV = m.T0[bU].(func(*base.Module, i) i)(m, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 252 {
		goto w
	}
	bX = *I(p.Add(a, u(c)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 168, 4)))
	bZ = m.T0[bY].(func(*base.Module, i) i)(m, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 255 {
		goto x
	}
w:
	b1 = *I(p.Add(a, v(u(d))+32))
	at = b1 + l + 14
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 2))))
	b3 = b2 | 32
	*H(p.Add(a, u(at))) = h(b3)
	b4 = *I(p.Add(a, u(c)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 108, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(d))+32))
	b9 = b6 + -8
	*B(p.Add(a, base.MemoryEA(m, v(u(b8+l+22)), 0, 1))) = b(b9)
g:
	au = C + 1
	av = *I(p.Add(a, v(u(g))+12))
	if u(au) < u(av) {
		l = l + 28
		s = s + 24
		C = au
		goto p
	}
	ck = *I(p.Add(a, v(u(k))+372))
	S = ck
	aw = av
o:
	cl = *I(p.Add(a, v(u(f))+28))
	ax = cl + aw*28
	*I(p.Add(a, v(u(f))+28)) = ax
	ay = O + 1
	if u(ay) < u(S) {
		af = S
		g = g + 112
		ag = ax
		O = ay
		goto n
	}
m:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if cm == 0 {
		goto y
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 448, 4)))
	az = ad + cn*68
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(az)), 6, 2))))
	cp = co | 16
	*H(p.Add(a, v(u(az))+6)) = h(cp)
y:
	cq = *I(p.Add(a, v(u(k))+308))
	if cq == 0 {
		X = N
		goto h
	}
	cr = *I(p.Add(a, v(u(l0))+56))
	D = 0
	n = N
z:
	aA = *I(p.Add(a, v(u(k))+304))
	aB = *I(p.Add(a, v(u(l0))+48))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if aC != 0 {
		goto A
	}
	aD = 0
	G = aA
	e = aD
	K = aD
B:
	if G == D {
		r = n
		goto C
	}
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = L
	cx = G - D
	*H(p.Add(a, v(u(n))+2)) = h(cx)
	r = n + 32
C:
	if e == 0 {
		X = r
		goto h
	}
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 1))))
	if cy&16 == 0 {
		goto D
	}
	o = 4
b:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(o)
	aJ = *I(p.Add(a, v(u(e))+12))
	if aJ != 0 {
		goto E
	}
	aK = 0
	aL = aK
	aM = aK
F:
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 10, 2))) = h(aL)
	*B(p.Add(a, v(u(r))+8)) = b(aM)
	*H(p.Add(a, v(u(r))+2)) = h(K)
	aN = r + 32
	aO = G + K
	cT = *I(p.Add(a, v(u(k))+308))
	if u(aO) < u(cT) {
		D = aO
		n = aN
		goto z
	}
	X = aN
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = (X - N) >> 5
	aP = 0
	goto l
a:
	return 0
f:
	if C != 0 {
		goto G
	}
	be = i(*H(p.Add(a, v(u(d))+6)))
	bf = be | 2
	*H(p.Add(a, v(u(d))+6)) = h(bf)
G:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if bg&64 != 0 {
		goto c
	}
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 168, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 254 {
		goto i
	}
	bl = *I(p.Add(a, u(c)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 168, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 253 {
		goto i
	}
	bp = *I(p.Add(a, v(u(g))+52))
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp+s)), 0, 2))))
	br = *I(p.Add(a, u(c)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 208, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bq-bt < 4 {
		goto c
	}
i:
	bv = *I(p.Add(a, v(u(d))+32))
	am = bv + l + 14
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	bx = bw | 1
	*H(p.Add(a, u(am))) = h(bx)
	goto c
r:
	ba = *I(p.Add(a, u(c)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 156, 4)))
	bc = m.T0[bb].(func(*base.Module, i) i)(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto e
	}
	goto f
u:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 56, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ar = bS
	as = ap - bR
	goto v
x:
	ca = *I(p.Add(a, u(c)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 168, 4)))
	cc = m.T0[cb].(func(*base.Module, i) i)(m, c)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 16 {
		goto g
	}
	ce = *I(p.Add(a, v(u(d))+32))
	R = ce + l
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(R+24)), 0, 1))) = b(cf)
	cg = i(*B(p.Add(a, v(u(c))+148)))
	*B(p.Add(a, base.MemoryEA(m, v(u(R+22)), 0, 1))) = b(cg)
	ch = *I(p.Add(a, v(u(c))+144))
	ci = *I(p.Add(a, v(u(l0))+56))
	cj = ch - ci
	*H(p.Add(a, base.MemoryEA(m, v(u(R+12)), 0, 2))) = h(cj)
	goto g
A:
	aE = 0
	T = aB
	q = aA
	E = aC
	w = aE
	x = aE
H:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = cs - cr
	if u(F) < u(D) {
		y = q
		z = w
		A = x
		goto d
	}
	if u(q) < u(F) {
		y = q
		z = w
		A = x
		goto d
	}
	ct = *I(p.Add(a, u(E)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 112, 4)))
	U = m.T0[cu].(func(*base.Module, i) i)(m, E)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if U == 0 {
		y = q
		z = w
		A = x
		goto d
	}
	if w == 0 {
		goto j
	}
	if u(F) < u(q) {
		goto j
	}
	if u(x) <= u(U) {
		y = q
		z = w
		A = x
		goto d
	}
j:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	y = F
	z = cw
	A = U
d:
	aF = T + 4
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if aG != 0 {
		T = aF
		q = y
		E = aG
		w = z
		x = A
		goto H
	}
	G = y
	e = z
	K = A
	goto B
D:
	cz = *I(p.Add(a, u(e)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 168, 4)))
	V = m.T0[cA].(func(*base.Module, i) i)(m, e)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = base.B2i32(V == 15)
	if V == 15 {
		goto I
	}
	W = 0
J:
	if V == 15 {
		o = W
		goto b
	}
	if Z&1 == 0 {
		o = W
		goto b
	}
	cD = *I(p.Add(a, u(e)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 156, 4)))
	cF = m.T0[cE].(func(*base.Module, i) i)(m, e)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto K
	}
	o = 3
	goto b
I:
	W = 8
	goto J
K:
	aH = 0
	if u(K) < 4 {
		o = aH
		goto b
	}
	cH = i(*B(p.Add(a, v(u(e))+100)))
	if cH&64 != 0 {
		o = aH
		goto b
	}
	cI = *I(p.Add(a, u(e)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 168, 4)))
	cK = m.T0[cJ].(func(*base.Module, i) i)(m, e)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 254 {
		o = 1
		goto b
	}
	cM = *I(p.Add(a, u(e)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 168, 4)))
	cO = m.T0[cN].(func(*base.Module, i) i)(m, e)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO == 253 {
		goto L
	}
	aI = 2
M:
	o = aI
	goto b
L:
	aI = 1
	goto M
E:
	cQ = *I(p.Add(a, v(u(e))+24))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 56, 4)))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	aL = aJ - cR
	aM = cS
	goto F
}
func Fn60832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, c, l, bJ, bK, P, n, bL, bM, Q, bN, bO, bP, d, bQ, w i
	var bR, bS, bT, bU, av, bV, bW, bX, bY, bZ, R, S, x, aw, T, b0 i
	var ax, b1, ay, az, e, V, b2, aA, b3, y, W, X, aB, aC, b4, b5 i
	var b6, b7, o, aD, b8, aE, b9, ca, cb, aF, cc, cd, aG, aH, ce, aI i
	var cf, cg, ch, q, ci, aJ, aK, cj, Y, Z, aL, aM, aN, aO, aP, ck i
	var aQ, aa, cl, cm, cn, co, cp, cq, aR, aS, cr, cs, aT, ab, ct, cu i
	var cv, cw, cx, aU, aV, cy, cz, aW, aX, aY, cA, cB, cC, aZ, ac, cD i
	var cE, cF, cG, cH, a0, z, ad, a1, ae, cI, a2, af, cJ, cK, cL, cM i
	var a3, cN, cO, cP, A, C, a4, cQ, a5, ag, cR, cS, cT, cU, cV, cW i
	var cX, a6, a7, a8, f, a9, ba, ah, cY, cZ, c0, c1, g, ai, bb, c2 i
	var c3, c4, bc, bd, be, c5, bf, bg, c6, c7, bh, D, c8, bi, c9, da i
	var db, dc, dd, de, E, df, dg, dh, di, dj, dk, dl, bj, dm, aj, dn i
	var F, bk, ak, bl, do, al, bm, am, dp, dq, dr, ds, bn, dt, an, du i
	var G, bo, ao, bp, dv, ap, bq, aq, dw, dx, dy, r, br, dz, bs, dA i
	var dB, dC, dD, K, L, bt, ar, dE, dF, dG, dH, dI, dJ, dK, bu, bv i
	var N, dL, dM, dN, bw, dO, O, dP, bx, dQ, dR, s, by, bz, bA, as j
	var bB, bC, at, t, bD, bE, bF, au, bG, bH j
	_, _, _, _, _, _, _, _, _ = bS, b5, cf, cB, da, de, dh, dC, dJ
	bI = m.G0
	c = bI - 704
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if bJ != 0 {
		P = 1
		goto m
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 336, 4)))
	P = base.B2i32(bK != 2)
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4320, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 18508, 4))) = l1
	bM = 1
	*B(p.Add(a, v(u(l2))+178)) = b(bM)
	*I(p.Add(a, v(u(l2))+700)) = 17820760
	*I(p.Add(a, v(u(l2))+140)) = 0
	Q = *I(p.Add(a, v(u(l0))+8))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 232, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 18516, 4))) = bN
	bO = *I(p.Add(a, u(Q)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 196, 4)))
	*I(p.Add(a, v(u(l2))+v(k[28]))) = bP
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8)))
	w = c + 192
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	bS = Fn9465(m, w, bR)
	a = m.M
	if P != 0 {
		goto c
	}
	bT = *I(p.Add(a, u(Q)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 332, 4)))
	if bU != 0 {
		goto n
	}
	av = 1
o:
	bV = Fn61070(m, l, av)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto c
	}
	bX = m.G1
	bY = *I(p.Add(a, v(u(l1))+1756))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 52, 4)))
	R = 1015
	S = 0
	x = -40
p:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[9]))), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[10]))), 0, 4)))
	if R < T {
		goto d
	}
	if aw+T <= R {
		goto d
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	ax = 2
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0+(R-T)<<(uint(ax)%32)+S<<(uint(ax)%32))), 0, 4)))
	az = b1
q:
	e = c + 64
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bX+496)), 0, 4)))
	b2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(b2)
	aA = V + -120
	if 89 < u(aA) {
		goto r
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aA<<2)), 11141184, 4)))
	y = e
	W = b3
	X = 127
s:
	if X == 0 {
		goto t
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aB)
	aC = 1
	if aB != 0 {
		y = y + aC
		W = W + aC
		X = X + -1
		goto s
	}
e:
	b6 = i(*B(p.Add(a, u(e))))
	if b6 == 0 {
		goto u
	}
	b7 = Fn9471(m, e, 276951)
	a = m.M
	if b7 != 0 {
		goto f
	}
u:
	o = 0
v:
	aD = e + o
	if 127 == o {
		goto w
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[29]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))) = b(b8)
	aE = o + 1
	if aE != 14 {
		o = aE
		goto v
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = e
	*I(p.Add(a, v(u(c))+16)) = V
	Fn60820(m, l2, az, c+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	bv = -2
x:
	m.G0 = c + 704
	return bv
c:
	if l3 == 0 {
		goto g
	}
	cb = *I(p.Add(a, v(u(l0))+472))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 8)))
	if dL != 0 {
		goto y
	}
	dM = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
	dN = *J(p.Add(a, u(aF)))
	if dM == dN {
		goto h
	}
y:
	cc = i(*B(p.Add(a, v(u(l2))+169)))
	if cc&128 == 0 {
		goto g
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 1))))
	if cd&16 != 0 {
		goto h
	}
g:
	if n&64 == 0 {
		goto z
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 4)))
	if 63 < u(aG) {
		O = -1
		goto i
	}
	bw = -1
	O = bw<<(uint(base.I64_extend_i32_u(aG))%64) ^ bw
i:
	aH = *I(p.Add(a, v(u(l0))+472))
	ce = *I(p.Add(a, v(u(l2))+168))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 460, 4)))
	if aI == 0 {
		q = aH
		goto A
	}
	cf = Fn61033(m, aH)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, v(u(l0))+472))
	q = ch
A:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	dP = *J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8)))
	bx = 0
	if O == bx {
		aM = base.B2i32(O != bx)
		goto j
	}
	aJ = *I(p.Add(a, u(q)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 304, 4)))
	if aK != 0 {
		goto B
	}
	aN = 1
C:
	aO = aN & i(u(n&262144)>>18)
	if aO != 1 {
		goto D
	}
	*I(p.Add(a, v(u(l1))+v(k[30]))) = 347237
	aP = 0
	*I(p.Add(a, v(u(l1))+v(k[31]))) = aP
	ck = *I(p.Add(a, v(u(l2))+168))
	aQ = ck | 33554432
	*I(p.Add(a, v(u(l2))+168)) = aQ
	aa = *I(p.Add(a, v(u(l1))+v(k[32])))
	if aa == aP {
		aR = q
		aS = aQ
		goto E
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 108, 4)))
	cn = m.T0[cm].(func(*base.Module, i) i)(m, aa)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(cn))
	cp = *I(p.Add(a, v(u(l2))+168))
	cq = *I(p.Add(a, v(u(l0))+472))
	aR = cq
	aS = cp
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6096, 4))) = 0
	cr = Fn60994(m, l2, aR, w, aS&32768, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aW = cr
	aX = n | 33554432
F:
	if aI == 0 {
		goto G
	}
	aY = *I(p.Add(a, v(u(l0))+472))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	dQ = *J(p.Add(a, base.MemoryEA(m, v(u(cA)), 40, 8)))
	cB = Fn61030(m, aY, dQ)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
G:
	*I(p.Add(a, v(u(l2))+168)) = ce
	if aW != 0 {
		goto H
	}
	z = aX
	ad = 1
	a1 = aO
I:
	ae = 0
	if z&8388608 == ae {
		A = ae
		C = ad
		goto k
	}
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 1))))
	if cI&32 == 0 {
		A = ae
		C = ad
		goto k
	}
	*I(p.Add(a, v(u(l1))+v(k[30]))) = 36542
	a2 = 0
	*I(p.Add(a, v(u(l1))+v(k[31]))) = a2
	af = *I(p.Add(a, v(u(l1))+v(k[32])))
	if af == a2 {
		goto J
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 108, 4)))
	cL = m.T0[cK].(func(*base.Module, i) i)(m, af)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(cL))
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6096, 4))) = 0
	a3 = 1
	cN = *I(p.Add(a, v(u(l0))+472))
	cO = Fn60992(m, l2, cN, w, a3)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	A = cO
	C = a3
k:
	if a1|base.B2i32(z&33554432 == 0) != 0 {
		a6 = A
		a7 = C
		goto K
	}
	a4 = 0
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 1))))
	if cQ&8 == a4 {
		a8 = A
		f = C
		a9 = a4
		goto L
	}
	*I(p.Add(a, v(u(l1))+v(k[30]))) = 346076
	a5 = 0
	*I(p.Add(a, v(u(l1))+v(k[31]))) = a5
	ag = *I(p.Add(a, v(u(l1))+v(k[32])))
	if ag == a5 {
		goto M
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 108, 4)))
	cT = m.T0[cS].(func(*base.Module, i) i)(m, ag)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(cT))
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6096, 4))) = 0
	cV = *I(p.Add(a, v(u(l0))+472))
	cW = Fn60976(m, l2, cV)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a6 = cW
	a7 = 1
K:
	a8 = a6
	f = a7
	a9 = z
L:
	*I(p.Add(a, v(u(l1))+v(k[30]))) = 374852
	ba = 0
	*I(p.Add(a, v(u(l1))+v(k[31]))) = ba
	ah = *I(p.Add(a, v(u(l1))+v(k[32])))
	if ah == ba {
		goto N
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 108, 4)))
	c0 = m.T0[cZ].(func(*base.Module, i) i)(m, ah)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(c0))
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6096, 4))) = 0
	g = *I(p.Add(a, v(u(l0))+472))
	if a8 != 0 {
		r = g
		br = f
		goto l
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 1))))
	if bb&1 != 0 {
		goto O
	}
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 200, 1))))
	if c2&2 == 0 {
		goto P
	}
O:
	c3 = bb & 248
	*B(p.Add(a, v(u(d))+200)) = b(c3)
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 300, 4)))
	*I(p.Add(a, v(u(g))+300)) = c4 | 1025
P:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bd = ai + 24
	if bc == bd {
		bf = g
		bg = ai
		goto Q
	}
	base.MemoryCopy(m, bd, bc, i(56))
	be = *I(p.Add(a, v(u(l0))+472))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	bf = be
	bg = c5
Q:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 308, 4)))
	if c6 == 0 {
		goto R
	}
	Fn61004(m, l2, bf, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
R:
	bh = 0
	if f == bh {
		E = bh
		goto S
	}
	D = d + 704
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if c8&15 != 0 {
		goto T
	}
	bi = 0
	c9 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(bi), base.Ui32(i(10))))
	if c9 == bi {
		goto U
	}
T:
	da = Fn9547(m, D, 0)
	a = m.M
U:
	db = *I(p.Add(a, v(u(l0))+472))
	dc = Fn61003(m, l2, db, i(u(a9)>>24)&2|17)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn9550(m, D)
	a = m.M
	E = dc
S:
	df = *I(p.Add(a, u(l0)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 252, 4)))
	dh = m.T0[dg].(func(*base.Module, i, i) i)(m, l0, 30)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *I(p.Add(a, v(u(l0))+472))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 4, 4)))
	dR = *J(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 8)))
	if N == dR {
		K = E
		L = f
		goto b
	}
	dl = i(*B(p.Add(a, v(u(l2))+171)))
	if dl&32 != 0 {
		K = E
		L = f
		goto b
	}
	bj = c + 64
	dm = m.G0
	aj = dm - 16
	m.G0 = aj
	if -1 < N {
		s = N
		F = bj
		goto V
	}
	dn = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))) = b(dn)
	s = 0 - N
	F = c + 65
V:
	bk = Fn65655(m, aj+15, s)
	a = m.M
	ak = F + bk
	if bk&1 != 0 {
		goto W
	}
	al = ak
	bA = s
X:
	if u(al) <= u(F) {
		goto Y
	}
	bm = al
	as = bA
Z:
	am = bm + -2
	bB = 100
	bC = base.I64_div_u_s(as, bB)
	dp = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(as-bC*bB)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))) = h(dp)
	if u(F) < u(am) {
		bm = am
		as = bC
		goto Z
	}
Y:
	dq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))) = b(dq)
	m.G0 = aj + 16
	dr = *I(p.Add(a, v(u(l0))+472))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 4, 4)))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 8)))
	bn = c + 32
	dt = m.G0
	an = dt - 16
	m.G0 = an
	if -1 < at {
		t = at
		G = bn
		goto aa
	}
	du = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))) = b(du)
	t = 0 - at
	G = c + 33
aa:
	bo = Fn65655(m, an+15, t)
	a = m.M
	ao = G + bo
	if bo&1 != 0 {
		goto ab
	}
	ap = ao
	bF = t
ac:
	if u(ap) <= u(G) {
		goto ad
	}
	bq = ap
	au = bF
ae:
	aq = bq + -2
	bG = 100
	bH = base.I64_div_u_s(au, bG)
	dw = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(au-bH*bG)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))) = h(dw)
	if u(G) < u(aq) {
		bq = aq
		au = bH
		goto ae
	}
ad:
	dx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(dx)
	m.G0 = an + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = c + 32
	*I(p.Add(a, u(c))) = c + 64
	Fn60823(m, l2, 179777, c)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	K = E
	L = f
b:
	*I(p.Add(a, v(u(l1))+v(k[30]))) = bL
	bt = 0
	*I(p.Add(a, v(u(l1))+v(k[31]))) = bt
	ar = *I(p.Add(a, v(u(l1))+v(k[32])))
	if ar == bt {
		goto af
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 108, 4)))
	dG = m.T0[dF].(func(*base.Module, i) i)(m, ar)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(dG))
af:
	*I(p.Add(a, v(u(l1))+v(k[33]))) = 0
	if P != 0 {
		goto ag
	}
	dI = *I(p.Add(a, v(u(l0))+472))
	dJ = Fn61070(m, dI, 2)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
ag:
	if K != 0 {
		goto ah
	}
	bu = L ^ 1
ai:
	bv = bu
	goto x
n:
	av = -1
	goto o
a:
	return 0
aj:
	az = 433701
	goto q
d:
	ay = x + 4
	if ay != 0 {
		S = aw + S
		x = ay
		goto p
	}
	goto aj
r:
	b5 = Fn9475(m, V, e, 128)
	a = m.M
	goto e
t:
	b4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(b4)
	goto e
w:
	b9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))) = b(b9)
	goto f
l:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 300, 4)))
	*I(p.Add(a, v(u(r))+300)) = dz | 1025
	bs = *I(p.Add(a, u(r)))
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 200, 1))))
	dB = dA | 6
	*B(p.Add(a, v(u(bs))+200)) = b(dB)
	dC = Fn61003(m, l2, r, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	K = 1
	L = br
	goto b
h:
	a0 = 0
	z = n
	ad = a0
	a1 = a0
	goto I
z:
	dO = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8)))
	O = dO
	goto i
D:
	*I(p.Add(a, v(u(l1))+v(k[30]))) = 421471
	aT = 0
	*I(p.Add(a, v(u(l1))+v(k[31]))) = aT
	ab = *I(p.Add(a, v(u(l1))+v(k[32])))
	if ab == aT {
		aU = q
		goto ak
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 108, 4)))
	cv = m.T0[cu].(func(*base.Module, i) i)(m, ab)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(cv))
	cx = *I(p.Add(a, v(u(l0))+472))
	aU = cx
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6096, 4))) = 0
	aV = *I(p.Add(a, v(u(l2))+168))
	*I(p.Add(a, v(u(l2))+168)) = aV & -262145
	cy = Fn60983(m, l2, aU, w, aV&32768, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aW = cy
	aX = n
	goto F
j:
	aN = aM
	goto C
B:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 412, 4)))
	Y = aK + -1
	Z = cj
al:
	aL = Fn61006(m, Z, dP)
	a = m.M
	if aL != 0 {
		goto am
	}
	if Y != 0 {
		Y = Y + -1
		Z = Z + 68
		goto al
	}
am:
	aM = aL ^ 1
	goto j
H:
	*I(p.Add(a, v(u(l1))+v(k[30]))) = 374852
	aZ = 0
	*I(p.Add(a, v(u(l1))+v(k[31]))) = aZ
	ac = *I(p.Add(a, v(u(l1))+v(k[32])))
	if ac == aZ {
		goto an
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 108, 4)))
	cF = m.T0[cE].(func(*base.Module, i) i)(m, ac)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(3300), 4))), u(cF))
an:
	*I(p.Add(a, v(u(l1))+v(k[33]))) = 0
	cH = *I(p.Add(a, v(u(l0))+472))
	r = cH
	br = 1
	goto l
W:
	bl = ak + -1
	by = 10
	bz = base.I64_div_u_s(s, by)
	do = base.I32_wrap_i64(s-bz*by) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))) = b(do)
	al = bl
	bA = bz
	goto X
ab:
	bp = ao + -1
	bD = 10
	bE = base.I64_div_u_s(t, bD)
	dv = base.I32_wrap_i64(t-bE*bD) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))) = b(dv)
	ap = bp
	bF = bE
	goto ac
ah:
	bu = -2
	goto ai
}
func Fn61188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bq, g, br, aq, bs, c, bt, ar, bu, bv, as, bw, at, bx, by, bz i
	var bA, au, av, bB, aw, bC, bD, bE, bF, ax, Q, ay, bG, R, bH, bI i
	var bJ, bK, bL, bM, bN, bO, az, bP, bQ, bR, bS, bT, q, bU, V, W i
	var C, l, h, r, bV, bW, bX, bY, X, bZ, b0, N, b1, aA, b2, Y i
	var Z, aa, aB, aC, aD, aE, aF, ab, b3, aG, aH, b4, O, b5, b6, b7 i
	var b8, b9, ca, cb, s, t, aI, ac, aJ, aK, ad, aL, cc, aM, aN, cd i
	var ce, P, cf, cg, ch, ci, cj, ae, af, aO, aP, aQ, aR, aS, aT, ag i
	var aU, aV, ck, cl, aW, cm, e, cn, aX, co, cp, aY, aZ, cq, a0, cr i
	var cs, a1, ct, cu, cv, cw, cx, cy, ah, E, a2, cz, ai, a3, cA, cB i
	var cC, a4, cD, cE, cF, G, K, n, cG, cH, cI, cJ, cK, cL, cM, cN i
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, a5, L, cY, cZ, c0, c1 i
	var c2, c3, c4, c5, aj, a6, a7, a8, c6, ak, c7, w i
	var c8, c9, o, da, a9, x, y, db, al, dc, ba, dd, am, de, z, bb j
	var df, an, dg, dh, di, dj, bc, dk, dl, dm, dn, do, dp, dq, dr, ds j
	var dt, A, bd, be, bf, k, bg, du, ao, bh, ap, bi, bj, dv j
	var bk, bl, bm f
	var bn, bo, bp d
	_, _ = cv, c3
	bq = m.G0
	g = bq - 1184
	m.G0 = g
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 1))))
	if br&2 != 0 {
		goto r
	}
	aq = 120
	bs = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+496)), 0, 4))) = aq
	w = aq
c:
	m.G0 = g + 1184
	return w
r:
	c = *I(p.Add(a, u(l0)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 529, 1))))
	if bt&128 != 0 {
		ar = 2
		bu = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(bu+496)), 0, 4))) = ar
		w = ar
		goto c
	}
	bv = *I(p.Add(a, v(u(l0))+4))
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 32, 8)))
	c9 = *J(p.Add(a, v(u(c))+240))
	if !(v(c8) < v(c9)) {
		as = 136
		bw = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(bw+496)), 0, 4))) = as
		w = as
		goto c
	}
	o = *J(p.Add(a, v(u(l0))+224))
	at = 1
	bx = Fn61077(m, l0, at, at)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		bz = m.G1
		bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz+496)), 0, 4)))
		w = bA
		goto c
	}
	au = *I(p.Add(a, v(u(c))+500))
	if au != 0 {
		goto s
	}
	aw = 0
t:
	bC = *I(p.Add(a, v(u(c))+496))
	bD = m.T0[bC].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto u
	}
	bF = i(*B(p.Add(a, v(u(c))+19)))
	if bF == 0 {
		goto i
	}
	ax = 0
	Q = ax
	ay = ax
v:
	bG = *I(p.Add(a, v(u(c))+416))
	R = bG + Q
	bH = Fn61187(m, R, l2, l1, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto j
	}
	bJ = Fn61186(m, R, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	da = *J(p.Add(a, v(u(l0))+224))
	bL = Fn61185(m, l0, R, l2, bJ, da)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto j
	}
	bN = m.G1
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN+496)), 0, 4)))
	L = bO
g:
	cY = 0
	cZ = *I(p.Add(a, base.MemoryEA(m, 0, 14890220, 4)))
	if cZ < cY {
		goto w
	}
	c0 = m.G1
	dv = *J(p.Add(a, v(u(l0))+224))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0+496)), 0, 4)))
	Fn61084(m, 2, l0, l2, dv, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
w:
	c3 = Fn61078(m, l0, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if L != 120 {
		ak = L
		goto x
	}
	c5 = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 456, 4)))
	a6 = Fn9478(m, aj)
	a = m.M
	if 64 < u(a6) {
		goto y
	}
	a7 = aj
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = a7
	a8 = 126
	Fn52178(m, a8, 64, g)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ak = a8
x:
	c7 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(c7+496)), 0, 4))) = ak
	w = ak
	goto c
a:
	return 0
s:
	av = m.T0[au].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+280)) = av
	aw = av
	goto t
k:
	cz = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(cz+496)), 0, 4)))
	a3 = ai + -128
	if 30 < u(a3) {
		goto A
	}
	if i(1)<<(uint(a3)%32)&1073741953 != 0 {
		goto l
	}
A:
	if ai == 121 {
		goto l
	}
	cA = *I(p.Add(a, u(l0)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 456, 4)))
	Fn61061(m, 126, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a4 = *I(p.Add(a, u(l0)))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 200, 1))))
	cE = cD | 2
	*B(p.Add(a, v(u(a4))+200)) = b(cE)
	Fn60824(m, l0, 0, 514563, 207)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4))) = a2 | 1027
	L = ai
	goto g
h:
	E = h
	bh = ao
	a2 = ah
	goto k
u:
	cx = m.G1
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx+496)), 0, 4)))
	L = cy
	goto g
i:
	bQ = Fn61079(m, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto B
	}
	bS = m.G1
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS+496)), 0, 4)))
	L = bT
	goto g
j:
	az = ay + 1
	bP = i(*B(p.Add(a, v(u(c))+19)))
	if u(az) < u(bP) {
		Q = Q + 12
		ay = az
		goto v
	}
	goto i
B:
	q = *I(p.Add(a, v(u(l0))+172))
	bU = *I(p.Add(a, v(u(c))+304))
	if bU != 0 {
		goto C
	}
	V = 0
	ac = V
	aJ = V
	an = 0
	aK = V
D:
	ad = ac | 1
	aL = *I(p.Add(a, v(u(c))+500))
	if aL != 0 {
		goto E
	}
	cc = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400692, 1))))
	if cc&1 != 0 {
		goto F
	}
	aM = ad
G:
	if an == 0 {
		goto H
	}
	aN = ad
I:
	P = aN
J:
	cf = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, g+8, cf, i(56))
	dg = *J(p.Add(a, v(u(c))+88))
	dh = *J(p.Add(a, v(u(c))+80))
	cg = *I(p.Add(a, v(u(c))+484))
	ch = m.T0[cg].(func(*base.Module, i, j, i) i)(m, l0, o, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		E = aJ
		bh = an
		a2 = P
		goto k
	}
	if P != 0 {
		ag = P
		goto m
	}
	cj = *I(p.Add(a, v(u(l0))+4))
	ae = g + 8
	af = cj
	aO = 56
K:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if aP != aQ {
		goto L
	}
	aR = 1
	aS = aO + -1
	if aS != 0 {
		ae = ae + aR
		af = af + aR
		aO = aS
		goto K
	}
	aT = 0
M:
	if aT != 0 {
		goto n
	}
	di = *J(p.Add(a, v(u(c))+80))
	if dh != di {
		goto n
	}
	dj = *J(p.Add(a, v(u(c))+88))
	if dg == dj {
		ag = 0
		goto m
	}
n:
	ag = 1
m:
	if aK&1 == 0 {
		goto N
	}
	aU = *I(p.Add(a, u(l0)))
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 96, 8)))
	aV = *I(p.Add(a, u(l0)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 412, 4)))
	cl = *I(p.Add(a, v(u(aV))+308))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ck+cl*68+-36)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	e = l2 + cm
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 1))))
	switch cn + -2 {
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
	default:
		bf = 0
	case 6:
		goto T
	case 7:
		goto U
	case 8:
		goto V
	case 9:
		goto W
	case 10:
		goto X
	case 11:
		goto Y
	case 12:
		goto Z
	}
aa:
	k = bf
b:
	if v(k) < v(bc) {
		goto ab
	}
	bg = k
ac:
	*J(p.Add(a, v(u(aU))+96)) = bg
N:
	cq = *I(p.Add(a, v(u(c))+500))
	if cq == 0 {
		goto ad
	}
	a0 = *I(p.Add(a, v(u(l0))+4))
	cr = *I(p.Add(a, v(u(l0))+280))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 48, 4)))
	*I(p.Add(a, v(u(a0))+48)) = cr - aw + cs
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4))) = ag | 1027
	a1 = 0
	ct = *I(p.Add(a, base.MemoryEA(m, 0, 14890220, 4)))
	if ct < a1 {
		goto ae
	}
	du = *J(p.Add(a, v(u(l0))+224))
	Fn61084(m, 2, l0, l2, du, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
ae:
	cv = Fn61078(m, l0, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	w = a1
	goto c
C:
	W = 0
	a9 = 0
	C = 60
	l = W
	h = W
	x = a9
	r = W
	y = a9
af:
	db = *J(p.Add(a, v(u(c))+152))
	al = j(1) << (uint(y) % 64)
	if db&al == 0 {
		s = l
		z = x
		t = r
		goto e
	}
	bV = *I(p.Add(a, v(u(c))+412))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV+C+-54)), 0, 1))))
	if bW&128 == 0 {
		goto ag
	}
	bX = Fn60965(m, l0, h, l1, l2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		s = l
		z = x
		t = r
		goto e
	}
	dc = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4))))
	if y == dc {
		goto ah
	}
	X = l
ai:
	ba = x | al
	bZ = Fn60966(m, l0, h, g+64, l1, l2, o)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		s = X
		z = ba
		t = r
		goto e
	}
	ah = X
	ao = ba
	goto h
aj:
	ac = s
	aJ = aI
	an = z
	aK = t
	goto D
e:
	aI = h + 1
	bb = y + 1
	df = j(*U(p.Add(a, v(u(c))+304)))
	if v(bb) < v(df) {
		C = C + 68
		l = s
		h = aI
		x = z
		r = t
		y = bb
		goto af
	}
	goto aj
ag:
	N = Fn61062(m, l0, h, q, l2, o)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aA = Fn61062(m, l0, h, g+64, l1, o)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if N != aA {
		goto ak
	}
	Y = 0
	if N == Y {
		ab = Y
		goto o
	}
	Z = g + 64
	aa = q
	aB = N
al:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if aC != aD {
		goto am
	}
	aE = 1
	aF = aB + -1
	if aF != 0 {
		Z = Z + aE
		aa = aa + aE
		aB = aF
		goto al
	}
	ab = Y
o:
	if ab == 0 {
		s = l
		z = x
		t = r
		goto e
	}
ak:
	b3 = *I(p.Add(a, v(u(c))+412))
	aG = b3 + C
	aH = aG + -36
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	*I(p.Add(a, u(aH))) = b4 + 1
	dd = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4))))
	if y == dd {
		goto an
	}
	O = l
ao:
	am = x | al
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aG+4)), 0, 4)))
	b6 = m.T0[b5].(func(*base.Module, i, i, i, i) i)(m, l0, h, g+64, aA)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		ah = O
		ao = am
		goto h
	}
	b8 = *I(p.Add(a, v(u(c))+412))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8+C)), 0, 4)))
	ca = m.T0[b9].(func(*base.Module, i, i, i, i) i)(m, l0, h, q, N)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		ah = O
		ao = am
		goto h
	}
	de = j(*U(p.Add(a, v(u(c))+308)))
	s = O
	z = am
	t = base.B2i32(y+1 == de) | r
	goto e
ah:
	X = l | 4
	goto ai
am:
	ab = aC - aD
	goto o
an:
	O = l | 4
	goto ao
E:
	cd = m.T0[aL].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+280)) = cd
	P = ad
	goto J
F:
	aM = ac
	goto G
H:
	aN = aM
	goto I
L:
	aT = aP - aQ
	goto M
f:
	bd = 0
	if bd < A {
		goto ap
	}
	be = bd
aq:
	bf = be
	goto aa
Z:
	dt = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	A = dt
	goto f
W:
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	k = ds
	goto b
V:
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	A = dr
	goto f
S:
	bn = d(0)
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_le(bo, bn) != 0 {
		goto ar
	}
	bp = bo
as:
	k = base.I64_trunc_sat_f64_u(bp)
	goto b
R:
	bk = f(0)
	bl = *F(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if base.F32_le(bl, bk) != 0 {
		goto at
	}
	bm = bl
au:
	k = base.I64_trunc_sat_f32_u(bm)
	goto b
Y:
	dp = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	dq = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	k = dp | dq<<16
	goto b
X:
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	co = i(*B(p.Add(a, u(e))))
	cp = i(*B(p.Add(a, v(u(e))+1)))
	aY = aX&255<<16 | co | cp<<8
	if aX < 0 {
		goto av
	}
	aZ = aY
aw:
	A = base.I64_extend_i32_s(aZ)
	goto f
U:
	do = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	k = do
	goto b
Q:
	dn = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	A = dn
	goto f
T:
	dm = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	k = dm
	goto b
P:
	dl = j(*T(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	A = dl
	goto f
O:
	dk = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	k = dk
	goto b
av:
	aZ = aY | -16777216
	goto aw
at:
	bm = bk
	goto au
ar:
	bp = bn
	goto as
ap:
	be = A
	goto aq
ab:
	bg = bc
	goto ac
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4))) = E
	G = 0
	K = E*68 + 60
	n = E
	ap = base.I64_extend_i32_u(E)
ax:
	if j(v(bh)>>(uint(ap)%64))&1 == 0 {
		a5 = G
		goto p
	}
	cG = *I(p.Add(a, v(u(c))+412))
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(cG+K+-54)), 0, 1))))
	if cH&128 == 0 {
		goto ay
	}
	if G == 0 {
		goto az
	}
	cI = Fn60971(m, l0, n, q, l2, o)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto d
	}
az:
	cK = Fn60970(m, l0, n, g+64, l1, o)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto q
	}
	goto d
p:
	bi = -1
	bj = ap + bi
	if bj != bi {
		G = a5
		K = K + -68
		n = n + -1
		ap = bj
		goto ax
	}
	goto d
q:
	a5 = G + 1
	goto p
ay:
	cM = Fn61062(m, l0, n, q, l2, o)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn61062(m, l0, n, g+64, l1, o)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if G == 0 {
		goto aA
	}
	cQ = *I(p.Add(a, v(u(c))+412))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ+K+4)), 0, 4)))
	cS = m.T0[cR].(func(*base.Module, i, i, i, i) i)(m, l0, n, q, cM)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto d
	}
aA:
	cU = *I(p.Add(a, v(u(c))+412))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU+K)), 0, 4)))
	cW = m.T0[cV].(func(*base.Module, i, i, i, i) i)(m, l0, n, g+64, cO)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		goto d
	}
	goto q
y:
	a7 = aj + a6 + -64
	goto z
}
func Fn61612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var P u
	a := m.M
	var bf, c, ar, as, bg, Q, bh, bi, bj, w, z, x, A, C, at, au i
	var bk, av, bl, bm, bn, aw, bo, bp, bq, ax, o, R, ay, S, T, V i
	var az, br, f, bs, W, bt, X, aA, aB, Y, Z, aC, bu, aa, D, aD i
	var bv, aE, bw, ab, aF, bx, ac, y, aG, aH, by, aI, bz, bA, aJ, d i
	var bB, r, E, bC, bD, aK, bE, bF, bG, bH, bI, aL, bJ, bK, aM, bL i
	var bM, bN, bO, bP, bQ, aN, bR, g, bS, ad, bT, ae, aO, aP, af, ag i
	var aQ, bU, ah, F, aR, bV, aS, bW, ai, aT, bX, aU, l, aV, G, s i
	var q, bY, bZ, b0, b1, b2, b3, b4, b5, b6, aW, b7, b8, b9, ca, K i
	var aj, ak, aX, cb, aY, aZ, a0, cc, a1, cd, al, a2, ce, am, t, L i
	var cf, cg, ch, ci, cj, ck, cl, a3, cm, cn, co, a4, cp, a5, N, cq i
	var cr, cs, ct, cu, e, cv, an, cw, cx, cy, cz, a6, cA, O, cB, cC i
	var a7, cD, a8, ao, a9, cE, ba, ap, bb, cF, cG, cH, bc, cI, bd, be i
	var cJ, cK, cL, cM, n i
	var aq j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bi, bl, bA, bC, bD, bE, bF, bH, bQ, bR, b5, cf, cg, ch, ci, ck
	_, _, _ = co, cD, cE
	bf = m.G0
	c = bf - 368
	m.G0 = c
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
	if ar != 0 {
		w = ar
		goto g
	}
	as = 0
	bg = i(*B(p.Add(a, base.MemoryEA(m, 0, 18528064, 1))))
	if bg == as {
		goto t
	}
	Q = Fn52043(m, 18527960)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+492)) = Q
	if Q != 0 {
		w = Q
		goto g
	}
t:
	bi = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 18540956, 4)))
	*I(p.Add(a, k[34])) = bj + 1
	n = as
b:
	m.G0 = c + 368
	return n
g:
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = z
	*B(p.Add(a, v(u(c))+8)) = b(z)
	*I(p.Add(a, v(u(c))+104)) = z
	*B(p.Add(a, v(u(c))+108)) = b(z)
	x = c + 108
	if c+8 == l1 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if 95 < u(A+-1) {
		goto d
	}
	*I(p.Add(a, v(u(c))+104)) = A
	if A == 0 {
		goto d
	}
	base.MemoryCopy(m, c+8, l1, A)
d:
	if x == l2 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 256, 4)))
	if 254 < u(C+-1) {
		goto u
	}
	*I(p.Add(a, v(u(c))+364)) = C
	if C == 0 {
		goto e
	}
	base.MemoryCopy(m, x, l2, C)
e:
	at = 0
v:
	au = Fn52062(m, 18527940, w, c+8, 360)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if u(au) < 2 {
		goto w
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = av
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, av, i(840), 4))), base.Ui32(i(1))))
	bm = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(8), 4))), u(bm))
	bn = *I(p.Add(a, v(u(c))+4))
	n = bn
	goto b
a:
	return 0
u:
	*I(p.Add(a, v(u(c))+364)) = 0
	goto e
x:
	cL = 0
	cM = *I(p.Add(a, base.MemoryEA(m, 0, 18540956, 4)))
	*I(p.Add(a, k[34])) = cM + 1
	n = cL
	goto b
h:
	cJ = 0
	cK = *I(p.Add(a, base.MemoryEA(m, 0, 18540956, 4)))
	*I(p.Add(a, k[34])) = cK + 1
	n = cJ
	goto b
w:
	aw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(8), 4))), u(aw))
	bo = base.AtomicLoad32_8u(m, aw, i(18540961))
	if bo == 1 {
		bp = 0
		bq = *I(p.Add(a, base.MemoryEA(m, 0, 18540956, 4)))
		*I(p.Add(a, k[34])) = bq + 1
		n = bp
		goto b
	}
	ax = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ax, i(18541032), 4)))))
	if o == ax {
		goto i
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540968), 4)))))
	ay = R + o
	if u(R) < u(ay) {
		T = R
		V = ay
		goto y
	}
	S = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, S, i(18540968), 4))), u(S))
	T = S
	V = o
y:
	if u(V) <= u(T) {
		goto i
	}
	az = T
z:
	br = base.I32_rem_u_s(az, o)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, br<<2, i(18541104), 4)))))
	if f == 0 {
		goto A
	}
	bs = base.AtomicLoad32_8u(m, f, i(0))
	if bs != 0 {
		goto j
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	aA = X + W
	if u(X) < u(aA) {
		Y = X
		Z = aA
		goto B
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), u(aB))
	Y = aB
	Z = W
B:
	if u(Z) <= u(Y) {
		goto k
	}
	aC = Y
C:
	P++
	if P&8191 == 0 {
		base.SpinRelax()
	}
	bu = base.I32_rem_u_s(aC, W)
	aa = bt + bu*896
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aa, i(436), 4)))))
	if D&3 != 0 {
		goto l
	}
	aD = D | 1
	bv = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aa, i(436), 4))), base.Ui32(D), base.Ui32(aD)))
	if bv != D {
		goto l
	}
	*I(p.Add(a, u(c))) = aD
	ab = aa
D:
	if ab != 0 {
		aU = f
		l = ab
		goto m
	}
A:
	aF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540968), 4))), base.Ui32(i(1))))
	if u(aF) < u(V) {
		az = aF
		goto z
	}
i:
	bx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541096), 4)))))
	if u(bx) <= u(o) {
		goto n
	}
	ac = o
	y = o<<2 + 18541104
E:
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	if aG != 0 {
		g = aG
		goto F
	}
	aH = 18541620
	by = i(*B(p.Add(a, base.MemoryEA(m, 18541620, 0, 1))))
	if by&15 != 0 {
		goto G
	}
	aI = 0
	bz = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aH, i(4), 4))), base.Ui32(aI), base.Ui32(i(10))))
	if bz == aI {
		goto H
	}
G:
	bA = Fn9547(m, aH, 0)
	a = m.M
H:
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	if aJ != 0 {
		aN = aJ
		goto I
	}
	d = Fn9012(m, 104)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.MemoryFill(m, d, i(0), i(104))
	r = 0
	E = 1
	base.AtomicStore32_8(m, r, i(18666816), E)
	bC = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(18666820), 4))), base.Ui32(E)))
	bD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(18666840), 4))), base.Ui32(E)))
	aK = 104
	bE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(18666828), 4))), base.Ui32(aK)))
	bF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(18666848), 4))), base.Ui32(aK)))
	bG = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, r, i(18666836), 4))), base.Ui32(E)))
	if bG != 0 {
		goto J
	}
	bH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
J:
	bI = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(104))))
	if 103 < u(bI) {
		goto K
	}
	aL = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aL, i(18666844), 4))), u(aL))
K:
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541096), 4)))))
	if u(ac+1) < u(bJ) {
		aM = 128
		goto L
	}
	bK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
	aM = bK
L:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4))), u(aM))
	bL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541616), 4)))))
	bM = Fn61635(m, bL, d)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto M
	}
	bO = 18540956
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(76), 4))), u(bO))
	bP = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(d))
	bQ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, bP, i(18541032), 4))), base.Ui32(i(1))))
	aN = d
I:
	bR = Fn9550(m, 18541620)
	a = m.M
	g = aN
F:
	bS = base.AtomicLoad32_8u(m, g, i(0))
	if bS != 0 {
		goto o
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	bT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	ae = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	aO = ae + ad
	if u(ae) < u(aO) {
		af = ae
		ag = aO
		goto N
	}
	aP = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), u(aP))
	af = aP
	ag = ad
N:
	if u(ag) <= u(af) {
		goto p
	}
	aQ = af
O:
	P++
	if P&8191 == 0 {
		base.SpinRelax()
	}
	bU = base.I32_rem_u_s(aQ, ad)
	ah = bT + bU*896
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah, i(436), 4)))))
	if F&3 != 0 {
		goto q
	}
	aR = F | 1
	bV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ah, i(436), 4))), base.Ui32(F), base.Ui32(aR)))
	if bV != F {
		goto q
	}
	*I(p.Add(a, u(c))) = aR
	ai = ah
P:
	if ai != 0 {
		aU = g
		l = ai
		goto m
	}
	aT = ac + 1
	bX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541096), 4)))))
	if u(bX) <= u(aT) {
		goto n
	}
	ac = aT
	y = y + 4
	goto E
c:
	cq = Fn62152(m, l0, c+8)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(cs)), 804, 4))) = cq
	ct = Fn61779(m, l0, x)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 808, 4))) = ct
	cv = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(840), 4))), u(cv))
	an = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 2))) = h(an)
	*I(p.Add(a, u(e))) = an
	*B(p.Add(a, v(u(e))+32)) = b(an)
	base.MemoryFill(m, e+40, i(0), i(392))
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+832)), 0, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(e+824)), 0, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 816, 8))) = aq
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	if cw == 0 {
		goto r
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 256, 4)))
	if cx == 0 {
		goto r
	}
	Fn62112(m, l0, c+8, x, e+800, e+801)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
Q:
	a6 = Fn52057(m, 18527940, w, c+4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(c))+4))
	if a6 != 0 {
		goto R
	}
	cB = *I(p.Add(a, u(c)))
	cC = cB&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(436), 4))), u(cC))
	n = O
	goto b
f:
	N = *I(p.Add(a, v(u(c))+364))
	if 254 < u(N+-1) {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 796, 4))) = N
	if N == 0 {
		goto c
	}
	base.MemoryCopy(m, l+540, x, N)
	goto c
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 536, 4))) = 0
	goto f
n:
	a4 = 0
	cp = *I(p.Add(a, base.MemoryEA(m, 0, 18540956, 4)))
	a5 = 1
	*I(p.Add(a, k[34])) = cp + a5
	base.AtomicStore32_8(m, a4, i(18540961), a5)
	n = a4
	goto b
M:
	s = 0
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	bZ = *I(p.Add(a, k[35]))
	b0 = *I(p.Add(a, k[36]))
	b1 = *I(p.Add(a, k[37]))
	b2 = *I(p.Add(a, k[38]))
	b3 = *I(p.Add(a, k[39]))
	b4 = *I(p.Add(a, k[40]))
	b5 = 68
	b6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	Fn61770(m, 18648192, q, 896, b6)
	a = m.M
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), u(s))
	aW = 32
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	Fn61770(m, 18648448, b4*q, aW, b7)
	a = m.M
	*I(p.Add(a, v(u(d))+80)) = s
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	Fn61770(m, 18648704, b3*q, aW, b8)
	a = m.M
	*I(p.Add(a, v(u(d))+84)) = s
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	Fn61770(m, 18648960, b2*q, 216, b9)
	a = m.M
	*I(p.Add(a, v(u(d))+88)) = s
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4)))
	Fn61770(m, 18649216, b1*q, 88, ca)
	a = m.M
	*I(p.Add(a, v(u(d))+92)) = s
	if bZ != 0 {
		goto U
	}
	K = s
V:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	if aj == 0 {
		al = aj
		goto s
	}
	if K == 0 {
		al = aj
		goto s
	}
	ak = 0
	aX = K
W:
	cb = *I(p.Add(a, v(u(d))+96))
	aY = cb + ak
	aZ = aY + 4
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	if a0 == 0 {
		goto X
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	Fn61770(m, 18649472, cc, 32, a0)
	a = m.M
	*I(p.Add(a, u(aZ))) = 0
X:
	a1 = aX + -1
	if a1 != 0 {
		ak = ak + 8
		aX = a1
		goto W
	}
	cd = *I(p.Add(a, v(u(d))+96))
	al = cd
s:
	Fn61770(m, 18649472, K, 8, al)
	a = m.M
	a2 = 0
	*I(p.Add(a, v(u(d))+96)) = a2
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	Fn61770(m, 18649728, bY*q, 36, ce)
	a = m.M
	*I(p.Add(a, v(u(d))+100)) = a2
	am = 104
	Fn9018(m, d, am)
	a = m.M
	t = 0
	L = 1
	base.AtomicStore32_8(m, t, i(18666816), L)
	cf = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(18666824), 4))), base.Ui32(L)))
	cg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(18666836), 4))), base.Ui32(L)))
	ch = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(18666832), 4))), base.Ui32(am)))
	ci = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, t, i(18666844), 4))), base.Ui32(am)))
	cj = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, t, i(18666840), 4))), base.Ui32(L)))
	if cj != 0 {
		goto Y
	}
	ck = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
Y:
	cl = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(104))))
	if 103 < u(cl) {
		goto Z
	}
	a3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a3, i(18666848), 4))), u(a3))
Z:
	cm = 0
	cn = *I(p.Add(a, k[34]))
	*I(p.Add(a, k[34])) = cn + 1
	co = Fn9550(m, 18541620)
	a = m.M
	n = cm
	goto b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 432, 4))) = aU
	*I(p.Add(a, v(u(c))+4)) = l
	aV = l + 440
	if aV == c+8 {
		goto c
	}
	G = *I(p.Add(a, v(u(c))+104))
	if 95 < u(G+-1) {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 536, 4))) = G
	if G == 0 {
		goto f
	}
	base.MemoryCopy(m, aV, c+8, G)
	goto f
j:
	ab = 0
	goto D
k:
	bw = 1
	base.AtomicStore32_8(m, f, i(0), bw)
	goto j
l:
	aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
	if u(aE) < u(Z) {
		aC = aE
		goto C
	}
	goto k
o:
	ai = 0
	goto P
p:
	bW = 1
	base.AtomicStore32_8(m, g, i(0), bW)
	goto o
q:
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(1))))
	if u(aS) < u(ag) {
		aQ = aS
		goto O
	}
	goto p
U:
	K = b0 * q
	goto V
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 796, 4))) = 0
	goto c
r:
	cz = 257
	*H(p.Add(a, v(u(e))+800)) = h(cz)
	goto Q
R:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 804, 4)))
	if a7 == 0 {
		ao = O
		goto aa
	}
	cD = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, a7, i(568), 4))), base.Ui32(i(1))))
	a8 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 804, 4))) = 0
	ao = a8
aa:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 808, 4)))
	if a9 == 0 {
		ap = ao
		goto ab
	}
	cE = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, a9, i(728), 4))), base.Ui32(i(1))))
	ba = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 808, 4))) = 0
	ap = ba
ab:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 432, 4)))
	cF = *I(p.Add(a, u(c)))
	cG = cF & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ap, i(436), 4))), u(cG))
	cH = base.AtomicLoad32_8u(m, bb, i(0))
	if cH != 1 {
		goto ac
	}
	bc = 0
	base.AtomicStore32_8(m, bb, bc, bc)
ac:
	cI = base.AtomicLoad32_8u(m, i(0), i(18540961))
	if cI != 1 {
		goto ad
	}
	bd = 0
	base.AtomicStore32_8(m, bd, i(18540961), bd)
ad:
	if a6 < 1 {
		goto x
	}
	be = at + 1
	if be != 4 {
		at = be
		goto v
	}
	goto h
	goto h
}
func Fn64257(m *base.Module, l0 int32) int32 {
	var aX u
	a := m.M
	var aY, b, c, aZ, Q, t, a0, a1, R, T, B, C, D, h, V, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, d, W i
	var bh, X, bi, bj, bk, bl, Y, bm, bn, bo, bp, bq, Z, br, bs, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, aa, ab, ac, bF, E i
	var bG, ad, ae, af, o, bH, bI, bJ, w, e, ag, bK, ah, bL, bM, bN i
	var bO, ai, bP, bQ, bR, bS, bT, aj, bU, bV, bW, bX, bY, bZ, b0, b1 i
	var b2, b3, b4, b5, b6, b7, l, ak, al, am, an, ao, F, b8, ap, aq i
	var x, q, b9, ar, g, k, as, at, ca, G, au, av, cb, aw, ax, ay i
	var az, cc, aA, aB, aC, aD, f, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var aE, cm, y, cn, n, aF, aG, aH, aI, aJ, H, co, aK, cp, cq, cr i
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH i
	var cI, cJ, cK, cL, cM, cN, cO, aL, aM, r, cP, aN, K, aO, L, cQ i
	var cR, cS, z, s, aP, aQ, N, aR, cT, O, aS, cU, aT, aU, aV, aW i
	var A, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, P, c8 j
	var c9, da, db j
	_, _, _, _, _, _ = a0, a1, bb, bd, bf, cR
	aY = m.G0
	b = aY - 704
	m.G0 = b
	c = Fn9012(m, 44)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = A
	*I(p.Add(a, v(u(c))+4)) = 15055040
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = A
	*I(p.Add(a, u(c))) = 11575360
	Q = c + 36
	*I(p.Add(a, v(u(c))+8)) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = A
	t = c + 20
	a0 = Fn9559(m, 18733228, 0)
	a = m.M
	a1 = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18733216, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18733220, 4)))
	if R == T {
		goto k
	}
	B = b + 24
	C = b + 12
	D = R
l:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if h == 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if V == 0 {
		goto b
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if a2 == 0 {
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if a3 == 0 {
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if a4 == 0 {
		goto b
	}
	a5 = m.T0[V].(func(*base.Module, i) i)(m, b+680)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	if a5 == 0 {
		goto b
	}
m:
	base.MemoryFill(m, b+37, i(0), i(643))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 680, 4)))
	a8 = *I(p.Add(a, v(u(h))+8))
	a9 = m.T0[a8].(func(*base.Module, i, i) i)(m, a7, b+37)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if a9 == 0 {
		goto n
	}
	base.MemoryFill(m, b, i(0), i(36))
	bb = Fn7951(m, b, b+37)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn7951(m, C, b+102)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn7951(m, B, b+167)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+24))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if u(W) <= u(d) {
		goto o
	}
	bh = i(*S(p.Add(a, v(u(b))+11)))
	if bh < 0 {
		goto p
	}
	cV = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = cV
	X = 8
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(b+X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 4))) = bi
q:
	Y = d + 12
	bm = i(*S(p.Add(a, v(u(b))+23)))
	if bm < 0 {
		goto r
	}
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = cW
	aT = 20
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(b+aT)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aT)), 0, 4))) = bn
s:
	Z = d + 24
	br = i(*S(p.Add(a, v(u(b))+35)))
	if br < 0 {
		goto t
	}
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = cX
	aU = 32
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(b+aU)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aU)), 0, 4))) = bs
u:
	aa = d + 36
	*I(p.Add(a, v(u(c))+24)) = aa
	aK = aa
v:
	*I(p.Add(a, v(u(c))+24)) = aK
	cp = *I(p.Add(a, v(u(b))+680))
	cq = *I(p.Add(a, v(u(h))+12))
	cr = m.T0[cq].(func(*base.Module, i) i)(m, cp)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	cD = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < cD {
		goto w
	}
	cE = *I(p.Add(a, v(u(b))+24))
	cF = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, cE, cF&2147483647)
	a = m.M
w:
	cG = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < cG {
		goto x
	}
	cH = *I(p.Add(a, v(u(b))+12))
	cI = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
x:
	cJ = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < cJ {
		goto y
	}
	cK = *I(p.Add(a, u(b)))
	cL = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, cK, cL&2147483647)
	a = m.M
y:
	if cr != 0 {
		goto m
	}
n:
	cM = *I(p.Add(a, v(u(b))+680))
	cN = *I(p.Add(a, v(u(h))+4))
	m.T0[cN].(func(*base.Module, i))(m, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto c
	}
b:
	aL = D + 4
	if aL != T {
		D = aL
		goto l
	}
k:
	aM = 18733228
z:
	aX++
	if aX&16383 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, base.MemoryEA(m, 18733228, 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, 18733228, 4, 4)))
	aN = 0
	K = r & 2147483647
	if K == 1 {
		goto A
	}
	aO = r + -1
B:
	if K == 2147483647 {
		goto C
	}
	L = aO
D:
	cQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aM, i(0), 4))), base.Ui32(r), base.Ui32(L)))
	if r != cQ {
		goto z
	}
	if L != 0 {
		goto e
	}
	if cP != 0 {
		goto E
	}
	if -1 < r {
		goto e
	}
E:
	cR = Fn9368(m, aM, K)
	a = m.M
e:
	m.G0 = b + 704
	return c
d:
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cS = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	z = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if s == 0 {
		goto F
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if s == aP {
		O = s
		aS = z
		goto G
	}
	aQ = aP
H:
	N = aQ + -36
	Fn64260(m, N)
	a = m.M
	if N != s {
		aQ = N
		goto H
	}
	aR = *I(p.Add(a, u(b)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	O = cT
	aS = aR
G:
	*I(p.Add(a, v(u(z))+4)) = s
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	Fn9018(m, O, cU-O)
	a = m.M
F:
	Fn9018(m, c, 44)
	a = m.M
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto d
a:
	ct = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < cu {
		goto I
	}
	cv = *I(p.Add(a, v(u(b))+24))
	cw = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, cv, cw&2147483647)
	a = m.M
I:
	cx = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < cx {
		goto J
	}
	cy = *I(p.Add(a, v(u(b))+12))
	cz = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, cy, cz&2147483647)
	a = m.M
J:
	cA = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < cA {
		goto K
	}
	cB = *I(p.Add(a, u(b)))
	cC = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto c
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ac = d - ab
	bF = base.I32_div_s(ac, i(36))
	E = bF + 1
	if u(E) < 119304648 {
		goto L
	}
	Fn64258(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
g:
	bE = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = d
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto a
p:
	bj = *I(p.Add(a, u(b)))
	bk = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, d, bj, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto g
	}
	goto q
h:
	bA = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bB {
		goto M
	}
	bC = *I(p.Add(a, u(d)))
	bD = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto g
r:
	bo = *I(p.Add(a, v(u(b))+12))
	bp = *I(p.Add(a, v(u(b))+16))
	Fn7948(m, Y, bo, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto h
	}
	goto s
t:
	bt = *I(p.Add(a, v(u(b))+24))
	bu = *I(p.Add(a, v(u(b))+28))
	Fn7948(m, Z, bt, bu)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		goto u
	}
	bw = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < bx {
		goto N
	}
	by = *I(p.Add(a, v(u(d))+12))
	bz = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, by, bz&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto h
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 700, 4))) = t
	ad = base.I32_div_s(W-ab, i(36))
	ae = ad << 1
	if u(E) < u(ae) {
		goto O
	}
	af = E
P:
	if u(ad) < 59652323 {
		goto Q
	}
	o = 119304647
R:
	if o != 0 {
		goto S
	}
	w = 0
T:
	*I(p.Add(a, v(u(b))+684)) = w
	e = w + ac
	*I(p.Add(a, v(u(b))+692)) = e
	ag = w + o*36
	*I(p.Add(a, v(u(b))+696)) = ag
	*I(p.Add(a, v(u(b))+688)) = e
	bK = i(*S(p.Add(a, v(u(b))+11)))
	if bK < 0 {
		goto U
	}
	c1 = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c1
	ah = 8
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(b+ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 4))) = bL
V:
	ai = e + 12
	bP = i(*S(p.Add(a, v(u(b))+23)))
	if bP < 0 {
		goto W
	}
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = c2
	aV = 20
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(b+aV)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+aV)), 0, 4))) = bQ
X:
	aj = e + 24
	bU = i(*S(p.Add(a, v(u(b))+35)))
	if bU < 0 {
		goto Y
	}
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = c3
	aW = 32
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(b+aW)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+aW)), 0, 4))) = bV
Z:
	ap = 36
	aq = e + ap
	x = *I(p.Add(a, v(u(c))+24))
	q = *I(p.Add(a, v(u(c))+20))
	b9 = base.I32_div_s(x-q, i(-36))
	ar = e + b9*ap
	if x == q {
		y = q
		goto aa
	}
	g = q
	k = ar
ab:
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = c7
	as = 8
	at = g + as
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+as)), 0, 4))) = ca
	P = 0
	*J(p.Add(a, u(g))) = P
	G = 0
	*I(p.Add(a, u(at))) = G
	au = 20
	av = g + au
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+au)), 0, 4))) = cb
	aw = 12
	ax = g + aw
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+aw)), 0, 8))) = c8
	*J(p.Add(a, u(ax))) = P
	*I(p.Add(a, u(av))) = G
	ay = 32
	az = g + ay
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k+ay)), 0, 4))) = cc
	aA = 24
	aB = g + aA
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+aA)), 0, 8))) = c9
	*J(p.Add(a, u(aB))) = P
	*I(p.Add(a, u(az))) = G
	aC = 36
	aD = g + aC
	if aD != x {
		g = aD
		k = k + aC
		goto ab
	}
	f = q
ac:
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < cd {
		goto ad
	}
	ce = *I(p.Add(a, v(u(f))+24))
	cf = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
ad:
	cg = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < cg {
		goto ae
	}
	ch = *I(p.Add(a, v(u(f))+12))
	ci = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
ae:
	cj = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < cj {
		goto af
	}
	ck = *I(p.Add(a, u(f)))
	cl = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
af:
	aE = f + 36
	if aE != x {
		f = aE
		goto ac
	}
	cm = *I(p.Add(a, u(t)))
	y = cm
aa:
	*I(p.Add(a, v(u(c))+20)) = ar
	*I(p.Add(a, v(u(c))+24)) = aq
	cn = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = ag
	*I(p.Add(a, v(u(b))+688)) = y
	*I(p.Add(a, v(u(b))+692)) = y
	*I(p.Add(a, v(u(b))+684)) = y
	*I(p.Add(a, v(u(b))+696)) = cn
	n = b + 684
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if aF == aG {
		goto ag
	}
	aH = aG
ah:
	aI = aH + -36
	*I(p.Add(a, v(u(n))+8)) = aI
	Fn64260(m, aI)
	a = m.M
	aJ = *I(p.Add(a, v(u(n))+8))
	if aF != aJ {
		aH = aJ
		goto ah
	}
ag:
	H = *I(p.Add(a, u(n)))
	if H == 0 {
		goto ai
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	Fn9018(m, H, co-H)
	a = m.M
ai:
	aK = aq
	goto v
S:
	if u(o) < 119304648 {
		goto aj
	}
	Fn9770(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto f
O:
	af = ae
	goto P
Q:
	o = af
	goto R
aj:
	bI = Fn9012(m, o*36)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	w = bI
	goto T
i:
	b7 = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = b + 684
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if ak == al {
		goto ak
	}
	am = al
al:
	an = am + -36
	*I(p.Add(a, v(u(l))+8)) = an
	Fn64260(m, an)
	a = m.M
	ao = *I(p.Add(a, v(u(l))+8))
	if ak != ao {
		am = ao
		goto al
	}
ak:
	F = *I(p.Add(a, u(l)))
	if F == 0 {
		goto am
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn9018(m, F, b8-F)
	a = m.M
am:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
U:
	bM = *I(p.Add(a, u(b)))
	bN = *I(p.Add(a, v(u(b))+4))
	Fn7948(m, e, bM, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto i
	}
	goto V
j:
	b3 = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < b4 {
		goto an
	}
	b5 = *I(p.Add(a, u(e)))
	b6 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, b5, b6&2147483647)
	a = m.M
an:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto i
W:
	bR = *I(p.Add(a, v(u(b))+12))
	bS = *I(p.Add(a, v(u(b))+16))
	Fn7948(m, ai, bR, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto j
	}
	goto X
Y:
	bW = *I(p.Add(a, v(u(b))+24))
	bX = *I(p.Add(a, v(u(b))+28))
	Fn7948(m, aj, bW, bX)
	a = m.M
	bY = m.ExcPending
	if bY == 0 {
		goto Z
	}
	bZ = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < b0 {
		goto ao
	}
	b1 = *I(p.Add(a, v(u(e))+12))
	b2 = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, b1, b2&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto j
A:
	aO = aN
	goto B
C:
	L = aN
	goto D
}
func Fn65676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var al, bn, c, d, q, C, X, bo, bp, bq, am, an, Y, br, bs, ao i
	var ap, aq, w, Z, bt, ar, bu, as, bv, bw, aa, D, E, at, au, h i
	var F, av, aw, ax, ay, az, aA, G, g, ab, bx, by, bz, aB, aC, ac i
	var bA, bB, aD, bC, aE, bD, bE, aF, aG, aH, aI, aJ, H, K, L, N i
	var aK, ad, O, aL, aM, aN, aO, aP, aQ, k, P, bF, aR, bG, aS, ae i
	var e, Q, R, af, aT, bH, bI, aU, aV, bJ, aW, aX, r, T, aY, aZ i
	var a0, bK, a1, s, a2, a3, a4, bL, V, bM, a5, x, a6, ag, bN, y i
	var l, a7, bO, a8, a9, bP, bQ, ba, bb, bR, bS, W, bT, bU, bV, z i
	var bW, t, bc, bX, bd, bY, bZ, be, bf, ah, b0, b1, bg, f i
	var bh, b2, ai, bi, n, b3, aj, bj, b4, b5, bk, ak, o, bl, b6, A j
	var b7, b8, bm j
	_ = bt
	al = 0
	bn = m.G0
	c = bn - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 1))) = b(al)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4))) = -2
	if l1 == al {
		f = 1
		goto a
	}
	d = l0 + l1
	q = 0
r:
	C = l0 + q
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if base.B2i32(X == 32)|base.B2i32(u(X+-9) < 5) == 0 {
		goto s
	}
	bo = 0
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if bp != 0 {
		goto t
	}
	*I(p.Add(a, v(u(l3))+12)) = 3
	bq = i(*B(p.Add(a, u(C))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 17, 1))) = b(bo)
	*B(p.Add(a, v(u(l3))+16)) = b(bq)
	am = d - l0
	an = 39
	if u(am) < u(an) {
		goto u
	}
	Y = an
v:
	br = Fn9482(m, l3+24, l0, Y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4))) = C - l0
	bs = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(br+Y)), 0, 1))) = b(bs)
t:
	ao = 1
	ap = q + ao
	if l1 != ap {
		q = ap
		goto r
	}
	f = ao
a:
	m.G0 = c + 64
	return f
s:
	if X == 45 {
		goto w
	}
	w = C
	Z = l1 - q
x:
	if w == d {
		f = 1
		goto a
	}
	if u(Z) < 12 {
		goto i
	}
	bh = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = bh
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bh
	bt = Fn65674(m, w, Z, l2, 3, c)
	a = m.M
	ar = *I(p.Add(a, v(u(l2))+32))
	if ar < -1 {
		goto i
	}
	bu = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = bu
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8))) = b2
	as = l3 + 12
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if bv != 0 {
		aa = ar
		goto y
	}
	base.MemoryCopy(m, as, c+12, i(52))
	bw = *I(p.Add(a, v(u(l2))+32))
	aa = bw
y:
	if aa != -1 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = 0
z:
	f = base.B2i32(aa == -1)
	goto a
u:
	Y = am
	goto v
w:
	aq = 1
	*B(p.Add(a, v(u(l2))+28)) = b(aq)
	w = l0 + q + aq
	Z = q ^ -1 + l1
	goto x
i:
	D = l0 + l1
	E = w
	ai = 0
A:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if u((at+-58)&255) < 246 {
		h = E
		n = ai
		goto B
	}
	bi = ai*10 + base.I64_extend_i32_u(at)&255 + -48
	au = E + 1
	if au != d {
		E = au
		ai = bi
		goto A
	}
	h = D
	n = bi
B:
	if 4294967295 < v(n) {
		f = 1
		goto a
	}
	if h != d {
		goto C
	}
	G = 0
	g = d
	ab = 1
j:
	if 1 < u(G) {
		goto D
	}
	if ab&base.B2i32(G == 1) == 0 {
		goto k
	}
D:
	bx = 0
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if by != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l3))+12)) = 3
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 17, 1))) = b(bx)
	*B(p.Add(a, v(u(l3))+16)) = b(bz)
	aB = d - l0
	aC = 39
	if u(aB) < u(aC) {
		goto E
	}
	ac = aC
F:
	bA = Fn9482(m, l3+24, l0, ac)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4))) = h - l0
	bB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bA+ac)), 0, 1))) = b(bB)
k:
	aD = d - g
	if g == h {
		goto e
	}
	if u(aD) < 2 {
		goto e
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u((bC+-58)&255) < 246 {
		goto e
	}
	aE = base.I32_wrap_i64(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aE
	aH = 1
	aI = g
	aJ = 0
	H = aE
G:
	K = aH
	L = aI
	N = aJ
H:
	aK = 0
	if L == d {
		aO = aK
		aP = L
		goto l
	}
	ad = aK
	O = L
I:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if u((aL+-58)&255) < 246 {
		aO = ad
		aP = O
		goto l
	}
	aM = ad*10 + aL + -48
	aN = O + 1
	if aN != d {
		ad = aM
		O = aN
		goto I
	}
	aQ = aM
	k = d
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+K<<2)), 0, 4))) = aQ
	P = K + 1
	if P == 4 {
		goto m
	}
	if d-k < 2 {
		goto m
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if bF != 58 {
		goto n
	}
	aR = 1
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	if 246 <= u((bG+-58)&255) {
		K = P
		L = k + aR
		N = aR
		goto H
	}
n:
	aS = 12 - K<<2
	if aS == 0 {
		e = k
		Q = N
		R = H
		goto f
	}
	base.MemoryFill(m, c+P<<2, i(0), aS)
	e = k
	Q = N
	R = H
f:
	af = d - e
	if af < 2 {
		goto K
	}
	aT = 0
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bH != 46 {
		ag = aT
		goto g
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	aU = bI + -48
	if 9 < u(aU&255) {
		ag = aT
		goto g
	}
	bk = base.I64_extend_i32_u(aU) & 255
	aV = e + 2
	if aV == d {
		goto o
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	aW = bJ + -48
	if 9 < u(aW&255) {
		goto o
	}
	aX = aW
	ak = bk
	r = -4
	T = 5
L:
	if 0 < T {
		goto M
	}
	o = ak
N:
	aY = e + r
	aZ = aY + 7
	if aZ == d {
		s = e + af
		goto O
	}
	a0 = r + 1
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	a1 = bK + -48
	if u(a1&255) <= 9 {
		aX = a1
		ak = o
		r = a0
		T = T + -1
		goto L
	}
	s = e + a0 + 6
O:
	if T < 1 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = r + 6
	if r == 0 {
		x = s
		A = o
		goto b
	}
	a2 = 0 - r
	a3 = s
	bl = o
Q:
	b6 = j(*I(p.Add(a, base.MemoryEA(m, v(u(a2<<3)), 14720976, 4))))
	x = a3
	A = b6 * bl
b:
	y = base.I32_wrap_i64(A)
	l = x
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = y
	a7 = d - l
	if a7 < 2 {
		goto c
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if bO|32 != 101 {
		goto c
	}
	a8 = 1
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if 245 < u((a9+-58)&255) {
		f = a8
		goto a
	}
	switch a9 + -43 {
	case 0, 2:
		goto R
	default:
	}
c:
	if (base.B2i32(l4&128 == 0)|Q)&1 != 0 {
		goto S
	}
	base.MemoryFill(m, l2, i(0), i(40))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = bQ | 2
	f = 1
	goto a
C:
	F = 0
T:
	av = h + F
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	ax = base.B2i32(aw == 32) | base.B2i32(u(aw+-9) < 5)
	ay = 0
	az = base.B2i32(ax != ay)
	if ax == ay {
		G = F
		g = av
		ab = az
		goto j
	}
	aA = F + 1
	if h+aA != d {
		F = aA
		goto T
	}
	G = D - h
	g = D
	ab = az
	goto j
E:
	ac = aB
	goto F
h:
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ae
	b3 = base.I64_div_u_s(n, j(10000))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = u(b3)
	aj = 100
	bj = base.I64_div_u_s(n, aj)
	b4 = base.I64_rem_u_s(bj, aj)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = u(b4)
	b5 = n - bj*aj
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = u(b5)
	e = g
	Q = ae
	R = ae
	goto f
e:
	if aD < 2 {
		goto h
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bD != 58 {
		goto h
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if u((bE+-58)&255) < 246 {
		goto h
	}
	aF = 1
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = u(n)
	aG = 0
	*I(p.Add(a, u(c))) = aG
	aH = 2
	aI = g + aF
	aJ = aF
	H = aG
	goto G
U:
	if P == 4 {
		e = k
		Q = N
		R = H
		goto f
	}
	goto n
l:
	aQ = aO
	k = aP
	goto J
m:
	goto U
V:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	y = a6
	l = e + base.B2i32(bN == 46)
	goto p
g:
	y = ag
	l = e
	goto p
K:
	a6 = 0
	if af == 1 {
		goto V
	}
	ag = a6
	goto g
P:
	a4 = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = a4
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(aY+a4)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = bL*100 + -4800
	if s == d {
		x = s
		A = o
		goto b
	}
	V = s
W:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if u((bM+-58)&255) < 246 {
		x = V
		A = o
		goto b
	}
	a5 = V + 1
	if a5 != d {
		V = a5
		goto W
	}
	x = D
	A = o
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = 1
	a2 = 5
	a3 = aV
	bl = bk
	goto Q
M:
	o = ak*10 + base.I64_extend_i32_u(aX)&255
	goto N
R:
	if a7 == 2 {
		goto c
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	if 245 < u((bP+-58)&255) {
		f = a8
		goto a
	}
	goto c
S:
	*I(p.Add(a, v(u(l2))+8)) = 0
	*J(p.Add(a, u(l2))) = 0
	ba = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l2))+16)) = ba
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8))) = 2
	*I(p.Add(a, v(u(l2))+24)) = y
	bb = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(l2))+20)) = bb
	bR = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(l2))+12)) = bR + R*24
	if 59 < u(ba) {
		goto q
	}
	if 59 < u(bb) {
		goto q
	}
	if u(y) < 1000000 {
		goto X
	}
q:
	*I(p.Add(a, v(u(l2))+32)) = -1
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = bS | 2
	f = 1
	goto a
X:
	b7 = j(*U(p.Add(a, v(u(l2))+8)))
	b8 = j(*U(p.Add(a, v(u(l2))+12)))
	bm = b7*24 + b8
	if 838 < v(bm) {
		goto Y
	}
	W = 0
	if bm != 838 {
		z = W
		goto d
	}
	bT = *I(p.Add(a, v(u(l2))+16))
	if bT != 59 {
		z = W
		goto d
	}
	bU = *I(p.Add(a, v(u(l2))+20))
	if bU != 59 {
		z = W
		goto d
	}
	bV = *I(p.Add(a, v(u(l2))+24))
	if bV == 0 {
		z = W
		goto d
	}
Y:
	z = 1
d:
	if z == 0 {
		goto Z
	}
	*J(p.Add(a, v(u(l2))+16)) = 253403070523
	*J(p.Add(a, v(u(l2))+8)) = 3599182594048
	*I(p.Add(a, v(u(l2))+24)) = 0
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = bW | 2
Z:
	if l == d {
		f = 0
		goto a
	}
	t = l
aa:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if base.B2i32(bc == 32)|base.B2i32(u(bc+-9) < 5) != 0 {
		goto ab
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = bX | 1
	if t != w {
		f = 0
		goto a
	}
	*I(p.Add(a, v(u(l2))+32)) = -2
	f = 1
	goto a
ac:
	f = bd
	goto a
ab:
	bd = 0
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if bY != 0 {
		goto ad
	}
	*I(p.Add(a, v(u(l3))+12)) = 3
	bZ = i(*B(p.Add(a, u(t))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 17, 1))) = b(bd)
	*B(p.Add(a, v(u(l3))+16)) = b(bZ)
	be = d - l0
	bf = 39
	if u(be) < u(bf) {
		goto ae
	}
	ah = bf
af:
	b0 = Fn9482(m, l3+24, l0, ah)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4))) = t - l0
	b1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(b0+ah)), 0, 1))) = b(b1)
ad:
	bg = t + 1
	if bg != d {
		t = bg
		goto aa
	}
	goto ac
ae:
	ah = be
	goto af
}
func Fn65822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var Q, aQ, q, aR, aS, aT, r, aU, cf, aV, cg, aW, R, aX, s, aY i
	var aZ, S, ch, a0, ci, a1, T, a2, t, a3, a4, a5, a6, U, a7, cj i
	var a8, w, ck, n, cl, a9, b, ba, V, cm, bb, cn, co, bc, bd, W i
	var be, e, x, X, bf, Y, Z, f, bg, bh, bi, bj, bk, g, aa, bl i
	var y, ab, cp, cq, bm, ac, bn, bo, z, A, ad, ae, af, cr, cs, bp i
	var ct, cu, C, ag, ah, bq, ai, br, bs, c, D, bt, o, E, F, aj i
	var ak, d, G, bu, cv, bv, bw, cw, bx, cx, by, al, bz, cy, cz, am i
	var cA, bA, bB, bC, cB, an, bD, ao, cC, ap, cD, bE, bF, aq, bG, J i
	var ar, cE, cF, bH, as, K, h, bI, bJ, bK, at, bL, bM, au, av, bN i
	var cG, cH, bO, aw, bP, k, L, l, bQ, ax, ay, cI, cJ, bR, az, bS i
	var bT, N, aA, aB, aC, O, cK, cL, cM, cN, P, aD, aE, bU, aF, bV i
	var bW, bX, bY, bZ, b0, b1, aG, aH, cO, b2, aI, b3, aJ, cP, b4, b5 i
	var aK, b6, aL, cQ, b7, b8, aM, b9, aN, ca, cb, cc, cd, aO, ce, aP i
	if u(l1) < 5 {
		aP = -70
		goto a
	}
	Q = l2 + 4
	aQ = 1
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	if q != 0 {
		goto d
	}
	aR = aQ
e:
	aS = Q + aR<<2
	aT = -1
	r = l9 + aT
	aU = l3 + r
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	aV = aS + cf<<3
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	R = l4 + 4
	aX = 1
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if s != 0 {
		goto f
	}
	aY = aX
g:
	aZ = R + aY<<2
	S = l5 + r
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	a0 = aZ + ch<<3
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	T = l6 + 4
	a2 = 1
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 2))))
	if t != 0 {
		goto h
	}
	a3 = a2
i:
	a4 = 2
	a5 = T + a3<<(uint(a4)%32)
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7+r)), 0, 1))))
	U = 3
	a7 = a5 + a6<<(uint(U)%32)
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 4, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 14727200, 1))))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(w<<(uint(a4)%32))), 14727312, 4)))
	n = l8 + r<<(uint(U)%32)
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))))
	a9 = ck & cl
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = a9
	b = l0 + l1 + -4
	ba = l0 + i(u(w)>>(uint(U)%32))
	if u(b) < u(ba) {
		goto j
	}
	V = ba
k:
	cm = i(*B(p.Add(a, u(aU))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 14727248, 1))))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bb<<2)), 14727312, 4)))
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 2))))
	bc = w & 7
	bd = i(j(cn&co<<(uint(bc)%32)) | j(i(u(a9)>>(uint(w&248)%32))))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = bd
	W = bc + bb
	be = V + i(u(W)>>3)
	if u(b) < u(be) {
		goto l
	}
	e = be
m:
	x = i(u(bd) >> (uint(W&504) % 32))
	X = 32768
	bf = a8 + X
	Y = -65536
	Z = 16
	f = 1
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(T+(bf&Y-a8)>>(uint(i(u(bf)>>(uint(Z)%32)))%32)<<(uint(f)%32)+cj<<(uint(f)%32))), 0, 2))))
	bh = a1 + X
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+(bh&Y-a1)>>(uint(i(u(bh)>>(uint(Z)%32)))%32)<<(uint(f)%32)+ci<<(uint(f)%32))), 0, 2))))
	bj = aW + X
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+(bj&Y-aW)>>(uint(i(u(bj)>>(uint(Z)%32)))%32)<<(uint(f)%32)+cg<<(uint(f)%32))), 0, 2))))
	g = W & 7
	if l10 == 0 {
		goto n
	}
	aa = 24
	bl = 0
	y = i(*B(p.Add(a, u(S))))
	if u(aa) <= u(y) {
		goto o
	}
	z = y
	A = g
	ad = e
	ae = bl
	af = x
b:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(z<<2)), 14727312, 4)))
	cs = *I(p.Add(a, u(n)))
	C = A + z
	ag = ad
	ah = i(j(cr&i(u(cs)>>(uint(ae)%32))<<(uint(A)%32)) | j(af))
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = ah
	bq = ag + i(u(C)>>3)
	if u(b) < u(bq) {
		goto q
	}
	ai = bq
r:
	br = C & 7
	bs = i(u(ah) >> (uint(C&504) % 32))
	if u(l9) < 2 {
		bY = bg
		bZ = bs
		b0 = bi
		b1 = bk
		aG = ai
		aH = br
		goto s
	}
	c = l9<<3 + l8 + -16
	D = bg
	bt = bs
	o = l9 + -2
	E = bi
	F = bk
	aj = ai
	ak = br
t:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+o)), 0, 1))))
	G = 3
	bu = aZ + d<<(uint(G)%32)
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+o)), 0, 1))))
	bw = aS + bv<<(uint(G)%32)
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l7+o)), 0, 1))))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	by = 16
	al = i(u(cx+E) >> (uint(by) % 32))
	bz = 2
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(al<<(uint(bz)%32))), 14727312, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	am = i(u(cz+F) >> (uint(by) % 32))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(am<<(uint(bz)%32))), 14727312, 4)))
	bA = al + ak
	bB = i(j(i(j(cy&E<<(uint(ak)%32))|j(bt))) | j(cA&F<<(uint(bA)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bB
	bC = a5 + bx<<(uint(G)%32)
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	an = am + bA
	bD = aj + i(u(an)>>(uint(G)%32))
	if u(b) < u(bD) {
		goto u
	}
	ao = bD
v:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	ap = i(u(cC+D) >> 16)
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(ap<<2)), 14727312, 4)))
	bE = an & 7
	bF = i(j(cD&D<<(uint(bE)%32)) | j(i(u(bB)>>(uint(an&262136)%32))))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bF
	aq = ap + bE
	bG = ao + i(u(aq)>>3)
	if u(b) < u(bG) {
		goto w
	}
	J = bG
x:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 14727200, 1))))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(ar<<2)), 14727312, 4)))
	cF = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 2))))
	bH = aq & 7
	as = i(j(cE&cF<<(uint(bH)%32)) | j(i(u(bF)>>(uint(aq&131064)%32))))
	K = bH + ar
	h = 1
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+i(u(F)>>(uint(am)%32))<<(uint(h)%32)+cw<<(uint(h)%32))), 0, 2))))
	bJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+i(u(E)>>(uint(al)%32))<<(uint(h)%32)+cv<<(uint(h)%32))), 0, 2))))
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(T+i(u(D)>>(uint(ap)%32))<<(uint(h)%32)+cB<<(uint(h)%32))), 0, 2))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 14727248, 1))))
	if 25 <= u(at+ar) {
		goto y
	}
	au = J
	av = K
	bN = as
z:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(at<<2)), 14727312, 4)))
	cH = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 2))))
	bO = i(j(cG&cH<<(uint(av)%32)) | j(bN))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = bO
	aw = av + at
	bP = au + i(u(aw)>>3)
	if u(b) < u(bP) {
		goto A
	}
	k = bP
B:
	L = i(u(bO) >> (uint(aw&1016) % 32))
	l = aw & 7
	if l10 == 0 {
		goto C
	}
	bQ = 0
	if 24 <= u(d) {
		goto D
	}
	N = d
	aA = L
	aB = bQ
	aC = k
	O = l
c:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(N<<2)), 14727312, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = O + N
	aD = i(j(cK&i(u(cL)>>(uint(aB)%32))<<(uint(O)%32)) | j(aA))
	aE = aC
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = aD
	bU = aE + i(u(P)>>3)
	if u(b) < u(bU) {
		goto F
	}
	aF = bU
G:
	bV = P & 7
	bW = i(u(aD) >> (uint(P&504) % 32))
	bX = o + -1
	if u(bX) < u(l9) {
		c = c + -8
		D = bK
		bt = bW
		o = bX
		E = bJ
		F = bI
		aj = aF
		ak = bV
		goto t
	}
	bY = bK
	bZ = bW
	b0 = bJ
	b1 = bI
	aG = aF
	aH = bV
s:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 14727312, 4)))
	b2 = i(j(cO&b1<<(uint(aH)%32)) | j(bZ))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = b2
	aI = aH + q
	b3 = aG + i(u(aI)>>3)
	if u(b) < u(b3) {
		goto H
	}
	aJ = b3
I:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 14727312, 4)))
	b4 = aI & 7
	b5 = i(j(i(u(b2)>>(uint(aI&131064)%32))) | j(cP&b0<<(uint(b4)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = b5
	aK = b4 + s
	b6 = aJ + i(u(aK)>>3)
	if u(b) < u(b6) {
		goto J
	}
	aL = b6
K:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 14727312, 4)))
	b7 = aK & 7
	b8 = i(j(i(u(b5)>>(uint(aK&131064)%32))) | j(cQ&bY<<(uint(b7)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = b8
	aM = b7 + t
	b9 = aL + i(u(aM)>>3)
	if u(b) < u(b9) {
		goto L
	}
	aN = b9
M:
	ca = 1
	cb = aM & 7
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = i(j(i(u(b8)>>(uint(aM&131064)%32))) | j(ca<<(uint(cb)%32)))
	cc = cb + ca
	cd = aN + i(u(cc)>>3)
	if u(b) < u(cd) {
		goto N
	}
	aO = cd
O:
	if u(b) <= u(aO) {
		goto P
	}
	ce = aO + base.B2i32(cc&7 != 0) - l0
	if ce != 0 {
		aP = ce
		goto a
	}
P:
	aP = -70
a:
	return aP
d:
	aR = aQ << (uint(q+-1) % 32)
	goto e
f:
	aY = aX << (uint(s+aT) % 32)
	goto g
h:
	a3 = a2 << (uint(t+-1) % 32)
	goto i
j:
	V = b
	goto k
l:
	e = b
	goto m
n:
	bp = i(*B(p.Add(a, u(S))))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(bp<<2)), 14727312, 4)))
	cu = *I(p.Add(a, u(n)))
	C = g + bp
	ag = e
	ah = i(j(ct&cu<<(uint(g)%32)) | j(x))
	goto p
o:
	if y == 24 {
		z = aa
		A = g
		ad = e
		ae = bl
		af = x
		goto b
	}
	ab = y + -24
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(ab<<2)), 14727312, 4)))
	cq = *I(p.Add(a, u(n)))
	bm = i(j(cp&cq<<(uint(g)%32)) | j(x))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bm
	ac = ab + g
	bn = e + i(u(ac)>>3)
	if u(b) < u(bn) {
		goto Q
	}
	bo = bn
R:
	z = aa
	A = ac & 7
	ad = bo
	ae = ab
	af = i(u(bm) >> (uint(ac&-8) % 32))
	goto b
Q:
	bo = b
	goto R
q:
	ai = b
	goto r
u:
	ao = b
	goto v
w:
	J = b
	goto x
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = as
	bL = J + i(u(K)>>3)
	if u(b) < u(bL) {
		goto S
	}
	bM = bL
T:
	au = bM
	av = K & 7
	bN = i(u(as) >> (uint(K&504) % 32))
	goto z
S:
	bM = b
	goto T
A:
	k = b
	goto B
C:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 14727312, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = l + d
	aD = i(j(cM&cN<<(uint(l)%32)) | j(L))
	aE = k
	goto E
D:
	ax = 24
	if d == ax {
		N = ax
		aA = L
		aB = bQ
		aC = k
		O = l
		goto c
	}
	ay = d + -24
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(ay<<2)), 14727312, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bR = i(j(cI&cJ<<(uint(l)%32)) | j(L))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bR
	az = l + ay
	bS = k + i(u(az)>>3)
	if u(b) < u(bS) {
		goto U
	}
	bT = bS
V:
	N = ax
	aA = i(u(bR) >> (uint(az&-8) % 32))
	aB = ay
	aC = bT
	O = az & 7
	goto c
U:
	bT = b
	goto V
F:
	aF = b
	goto G
H:
	aJ = b
	goto I
J:
	aL = b
	goto K
L:
	aN = b
	goto M
N:
	aO = b
	goto O
}
