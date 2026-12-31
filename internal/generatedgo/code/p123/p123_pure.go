package p123

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p122"
	"sync/atomic"
	p "unsafe"
)

func Fn1883(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, at, b1, b2, C, au, av, a0, a1, b3, a2, b4, b, b5, s, b6 i
	var a3, b7, b8, d, b9, a4, aw, ab, ca, cb, cc, cd, ce, x, a5, c i
	var cf, ax, cg, ch, ci, a6, a7, a8, ay, cj, a9, ba, ck, cl, cm, cn i
	var bb, co, cp, t, ac, ad, bc, bd, be, bf, ae, cq, cr, cs, ct, cu i
	var cv, cw, cx, cy, cz, cA, bg, cB, cC, cD, cE, cF, bh, az, f, cG i
	var bi, cH, cI, aA, D, cJ, bj, bk, bl, af, y, aB, aC, bm, cK, aD i
	var cL, cM, cN, bn, bo, cO, cP, cQ, ag, cR, cS, g, e, bp, ah, cT i
	var bq, cU, cV, cW, cX, cY, cZ, aE, c0, br, bs, bt, c1, c2, c3, ai i
	var c4, aF, c5, c6, h, c7, c8, c9, da, bu, bv, db, dc, dd, de, df i
	var dg, dh, bw, di, dj, aG, E, dk, bx, by, bz, aj, z, aH, aI, bA i
	var dl, aJ, dm, dn, do, bB, bC, dp, dq, dr, aK, bD, ds, dt, du, j i
	var dv, dw, w, dx, aL, k, dy, bE, dz, dA, dB, dC, bF, dD, A, dE i
	var dF, dG, dH, bG, dI, dJ, ak, aM, bH, F, G, H, J, aN, aO, l i
	var bI, bJ, bK, bL, aP, n, o, q, aQ, aR, bM, bN, bO, bP, r, bQ i
	var bR, bS, aS, bT, bU, bV, bW, bX, bY, K, L, N, O, P, Q, R i
	var bZ, S, T, U, V, W, X, Y, Z, aa, dK, dL, b0, dM, aT, aU i
	var aV, aW, aX, aY, aZ, dN, al, am, an, ao, ap, aq, ar, dO, dP, dQ i
	var dR, dS, dT i
	_, _ = cK, dl
	as = 526
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if at == 0 {
		r = as
		goto b
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if b1 == 0 {
		r = as
		goto b
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if b2 == 0 {
		r = as
		goto b
	}
	C = 539
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if au == 0 {
		r = C
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if av == 0 {
		r = C
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	if a0 == 0 {
		r = C
		goto b
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if a1 == 0 {
		r = C
		goto b
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8, 4)))
	if b3 == 0 {
		r = C
		goto b
	}
	a2 = 0
	b4 = *I(p.Add(a, u(av)))
	b = Fn1374(m, a0, b4, a2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b != 0 {
		goto z
	}
	bQ = 544
	bR = a2
	bS = 524291
A:
	aS = 0
	bT = bQ
	bU = bR
	bV = aS
	bW = aS
	bX = bS
	bY = aS
B:
	K = bT
	L = bU
	N = bV
	O = bW
	P = bX
	Q = bY
	R = 0
g:
	bZ = 0
	S = K
	T = L
	U = N
	V = O
	W = P
	X = Q
	Y = R
	Z = bZ
	aa = bZ
h:
	Fn2571(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn2573(m, 532309, S, 119067)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	b0 = 0
	Fn2574(m, 16, W, b0, b0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aT = T
	aU = U
	aV = V
	aW = X
	aX = Y
	aY = Z
	aZ = aa
q:
	Fn2032(m, aT)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	al = 0
	am = aU
	an = aV
	ao = aW
	ap = aX
	aq = aY
	ar = aZ
j:
	Fn2032(m, ao)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn1363(m, am)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn1363(m, an)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn1363(m, ap)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn2033(m, aq)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn1420(m, ar)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	return al
b:
	bQ = r
	bR = 0
	bS = 115
	goto A
z:
	s = 0
	b6 = *I(p.Add(a, v(u(l0))+8))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 4, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	b8 = *I(p.Add(a, u(a3)))
	d = Fn1374(m, b7, b8, s)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if d != 0 {
		goto C
	}
	a4 = 0
	bT = 549
	bU = a4
	bV = a4
	bW = b
	bX = 524291
	bY = s
	goto B
a:
	return 0
C:
	aw = 103
	ab = 0
	ca = *I(p.Add(a, v(u(l0))+4))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	cc = Fn4149(m, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	switch cc + -406 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		S = 669
		T = ab
		U = ab
		V = b
		W = aw
		X = s
		Y = d
		Z = ab
		aa = ab
		goto h
	}
r:
	K = bM
	L = bN
	N = 0
	O = b
	P = bO
	Q = bP
	R = d
	goto g
k:
	bM = aQ
	bN = 0
	bO = aR
	bP = s
	goto r
c:
	K = n
	L = 0
	N = o
	O = b
	P = q
	Q = s
	R = d
	goto g
l:
	n = aP
	o = c
	q = 115
	goto c
s:
	bL = 0
	aT = bI
	aU = bJ
	aV = b
	aW = bK
	aX = d
	aY = bL
	aZ = bL
	goto q
d:
	bI = l
	bJ = c
	bK = 0
	goto s
m:
	K = aN
	L = az
	N = f
	O = b
	P = aO
	Q = 0
	R = d
	goto g
t:
	bI = e
	bJ = g
	bK = 0
	goto s
e:
	K = J
	L = e
	N = g
	O = b
	P = 115
	Q = s
	R = d
	goto g
f:
	S = F
	T = e
	U = g
	V = b
	W = G
	X = bu
	Y = H
	Z = h
	aa = 0
	goto h
u:
	F = bH
	G = 524301
	H = d
	goto f
n:
	F = aM
	G = 122
	H = d
	goto f
v:
	dv = Fn2039(m, e, h, b, j)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto F
	}
	F = 743
	G = ah
	H = j
	goto f
G:
	aP = 634
	goto l
w:
	ah = 524304
	if e != 0 {
		goto H
	}
	n = 674
	o = g
	q = ah
	goto c
D:
	cF = *I(p.Add(a, v(u(l0))+4))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 4, 4)))
	if bh != 0 {
		goto I
	}
	aQ = 646
	aR = 115
	goto k
E:
	ce = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 4, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if !(a5 <= 661) {
		aQ = 569
		aR = 143
		goto k
	}
	c = Fn1365(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if c == 0 {
		aQ = 574
		aR = 524291
		goto k
	}
	ax = 0
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ch = Fn4149(m, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	switch ch + -681 {
	case 0:
		S = 630
		T = ax
		U = c
		V = b
		W = 126
		X = s
		Y = d
		Z = ax
		aa = ax
		goto h
	case 1:
		goto J
	case 2:
		goto K
	default:
		goto G
	}
x:
	cD = Fn1984(m, c, b, d, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	g = c
	e = cD
	bp = a5
	goto w
K:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if t != 0 {
		goto L
	}
	aP = 608
	goto l
J:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if a6 == 0 {
		aP = 585
		goto l
	}
	a7 = 137
	a8 = 592
	ay = Fn1024(m, a6)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ay < 1 {
		n = a8
		o = c
		q = a7
		goto c
	}
	a9 = *I(p.Add(a, u(x)))
	if a9 <= ay {
		n = a8
		o = c
		q = a7
		goto c
	}
	ba = 0
	ck = Fn1391(m, c, a9)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		l = ba
		goto d
	}
	cm = Fn1391(m, c, ay)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		l = ba
		goto d
	}
	bb = 0
	co = Fn1391(m, c, bb)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		l = bb
		goto d
	}
	goto x
L:
	ac = 132
	ad = 614
	bc = *I(p.Add(a, u(x)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if bc <= bd {
		n = ad
		o = c
		q = ac
		goto c
	}
	be = *I(p.Add(a, v(u(t))+4))
	if bd <= be {
		n = ad
		o = c
		q = ac
		goto c
	}
	bf = *I(p.Add(a, u(t)))
	if be <= bf {
		n = ad
		o = c
		q = ac
		goto c
	}
	if bf < 1 {
		n = ad
		o = c
		q = ac
		goto c
	}
	ae = 0
	cq = Fn1391(m, c, bc)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		l = ae
		goto d
	}
	cs = *I(p.Add(a, u(t)))
	ct = Fn1391(m, c, cs)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		l = ae
		goto d
	}
	cv = *I(p.Add(a, v(u(t))+4))
	cw = Fn1391(m, c, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		l = ae
		goto d
	}
	cy = *I(p.Add(a, v(u(t))+8))
	cz = Fn1391(m, c, cy)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		l = ae
		goto d
	}
	bg = 0
	cB = Fn1391(m, c, bg)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		l = bg
		goto d
	}
	goto x
I:
	az = 0
	f = Fn1027(m, bh, az)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if f == 0 {
		bM = 651
		bN = az
		bO = 524301
		bP = 0
		goto r
	}
	bi = 656
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if cH != 0 {
		aN = bi
		aO = aw
		goto m
	}
	cI = *I(p.Add(a, v(u(f))+4))
	if cI == 0 {
		aN = bi
		aO = aw
		goto m
	}
	aA = *I(p.Add(a, v(u(f))+4))
	D = aA + -1
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if cJ&4 == 0 {
		goto M
	}
	bj = *I(p.Add(a, v(u(f))+8))
	bk = 0
	if bk < bj {
		goto N
	}
	bl = bk
O:
	af = 0
	y = af
	aB = af
	aC = af
	bm = af
P:
	if bl == y {
		goto Q
	}
	cK = base.B2i32(D == y)
	if D == y {
		goto R
	}
	aD = bm
S:
	cL = *I(p.Add(a, u(f)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL+aB)), 0, 4)))
	cN = Fn1357(m, cM)
	a = m.M
	if D == y {
		goto T
	}
	bn = 0
U:
	y = y + 1
	aB = aB + 4
	aC = (aD^-1)&32 + aC + bn
	bm = aD
	goto P
V:
	cR = Fn1983(m, f, b, d, 0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	g = f
	e = cR
	bp = ag
	goto w
o:
	if ag <= 661 {
		goto V
	}
	aN = 662
	aO = 143
	goto m
M:
	if aA != 0 {
		goto W
	}
	ag = 0
	goto o
N:
	bl = bj
	goto O
Q:
	if aA != 0 {
		goto X
	}
	bo = 0
Y:
	ag = bo
	goto o
R:
	aD = -1
	goto S
T:
	bn = cN
	goto U
X:
	bo = aC
	goto Y
W:
	cO = *I(p.Add(a, u(f)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO+D<<2)), 0, 4)))
	cQ = Fn1357(m, cP)
	a = m.M
	ag = cQ + D<<5
	goto o
H:
	cT = *I(p.Add(a, v(u(l0))+8))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 8, 4)))
	if bq == 0 {
		goto y
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	if cU != 0 {
		goto Z
	}
	J = 687
	goto e
y:
	ai = 702
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c4 == 0 {
		J = ai
		goto e
	}
	aF = *I(p.Add(a, v(u(l0))+12))
	if aF == 0 {
		J = ai
		goto e
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	if c5 == 0 {
		J = ai
		goto e
	}
	c6 = *I(p.Add(a, u(aF)))
	if c6 == 0 {
		J = ai
		goto e
	}
	h = Fn2036(m, e)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if h == 0 {
		goto t
	}
	c8 = *I(p.Add(a, v(u(l0))+12))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 8, 4)))
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = da & 254
	bu = 0
	bv = *I(p.Add(a, v(u(l0))+12))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 4)))
	dc = *I(p.Add(a, u(bv)))
	dd = Fn2092(m, e, h, db, dc, bu)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 0 {
		goto aa
	}
	F = 715
	G = ah
	H = d
	goto f
Z:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	Fn3734(m, cV, 532309, 690)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *I(p.Add(a, v(u(l0))+8))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 8, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 4)))
	aE = Fn3730(m, cZ, 532309, 691)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+32)) = aE
	if aE == 0 {
		goto t
	}
	br = *I(p.Add(a, v(u(l0))+8))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	if bt == 0 {
		goto ab
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 8, 4)))
	base.MemoryCopy(m, aE, c1, bt)
ab:
	c2 = *I(p.Add(a, v(u(br))+8))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = c3
	goto y
aa:
	df = *I(p.Add(a, v(u(l0))+16))
	dg = Fn1027(m, df, b)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		bH = 721
		goto u
	}
	bw = 725
	di = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if di != 0 {
		aM = bw
		goto n
	}
	dj = *I(p.Add(a, v(u(b))+4))
	if dj == 0 {
		aM = bw
		goto n
	}
	aG = *I(p.Add(a, v(u(b))+4))
	E = aG + -1
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if dk&4 == 0 {
		goto ac
	}
	bx = *I(p.Add(a, v(u(b))+8))
	by = 0
	if by < bx {
		goto ad
	}
	bz = by
ae:
	aj = 0
	z = aj
	aH = aj
	aI = aj
	bA = aj
af:
	if bz == z {
		goto ag
	}
	dl = base.B2i32(E == z)
	if E == z {
		goto ah
	}
	aJ = bA
ai:
	dm = *I(p.Add(a, u(b)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm+aH)), 0, 4)))
	do = Fn1357(m, dn)
	a = m.M
	if E == z {
		goto aj
	}
	bB = 0
ak:
	z = z + 1
	aH = aH + 4
	aI = (aJ^-1)&32 + aI + bB
	bA = aJ
	goto af
al:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if bD != 0 {
		goto am
	}
	Fn1363(m, d)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	j = 0
	goto v
p:
	if aK <= bp+1 {
		goto al
	}
	aM = 729
	goto n
ac:
	if aG != 0 {
		goto an
	}
	aK = 0
	goto p
ad:
	bz = bx
	goto ae
ag:
	if aG != 0 {
		goto ao
	}
	bC = 0
ap:
	aK = bC
	goto p
ah:
	aJ = -1
	goto ai
aj:
	bB = do
	goto ak
ao:
	bC = aI
	goto ap
an:
	dp = *I(p.Add(a, u(b)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp+E<<2)), 0, 4)))
	dr = Fn1357(m, dq)
	a = m.M
	aK = dr + E<<5
	goto p
am:
	dt = Fn1027(m, bD, d)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		j = d
		goto v
	}
	bH = 738
	goto u
F:
	w = Fn1417(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if w == 0 {
		F = 760
		G = 524291
		H = j
		goto f
	}
	aL = 766
	k = Fn2038(m, e)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if k == 0 {
		ak = aL
		goto i
	}
	bE = 0
	dz = Fn2053(m, k, bE, bE)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 1 {
		ak = aL
		goto i
	}
	dB = Fn2039(m, k, h, b, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == 0 {
		ak = aL
		goto i
	}
	bF = Fn1925(m, k, w)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bF != 0 {
		goto aq
	}
	al = e
	am = g
	an = b
	ao = k
	ap = j
	aq = h
	ar = w
	goto j
i:
	S = ak
	T = e
	U = g
	V = b
	W = ah
	X = k
	Y = j
	Z = h
	aa = w
	goto h
aq:
	A = Fn1922(m, bF)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if A == 0 {
		ak = 791
		goto i
	}
	Fn2032(m, e)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4))) = 0
	dG = *I(p.Add(a, v(u(l0))+8))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 8, 4)))
	if dH != 0 {
		al = A
		am = g
		an = b
		ao = k
		ap = j
		aq = h
		ar = w
		goto j
	}
	bG = 0
	dI = Fn2053(m, A, bG, bG)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 1 {
		al = A
		am = g
		an = b
		ao = k
		ap = j
		aq = h
		ar = w
		goto j
	}
	aT = A
	aU = g
	aV = b
	aW = k
	aX = j
	aY = h
	aZ = w
	goto q
}
func Fn4200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ab, dD, d, bK, dE, dF, bL, dG, a8, r, dH, l, dI, dJ, dK, a9 i
	var dL, g, dM, bM, bN, bO, aE, L, dN, dO, dP, ba, dQ, dR, aF, dS i
	var D, ac, dT, bP, N, bQ, dU, dV, dW, ad, bR, bS, dX, dY, E, dZ i
	var bT, bU, bV, bb, O, bc, ae, bW, bX, bY, bZ, aG, aH, b0, b1, d0 i
	var bd, b2, b3, be, P, bf, af, b4, b5, b6, b7, aI, aJ, b8, b9, d1 i
	var d2, bg, bh, d3, s, bi, d4, c, d5, bj, bk, bl, bm, Q, bn, bo i
	var ag, n, d6, d7, d8, ca, d9, ea, ah, cb, eb, ai, cc, cd, aj, ec i
	var ak, ce, cf, al, ed, am, cg, ch, ci, an, ee, cj, C, t, w, ef i
	var aK, bp, eg, ck, cl, cm, bq, br, aL, R, T, aM, cn, eh, co, cp i
	var A, cq, cr, cs, bs, U, bt, ao, ct, cu, cv, cw, aN, aO, cx, cy i
	var ei, cz, cA, ap, ej, cB, V, cC, ek, el, em, aq, cD, cE, en, eo i
	var W, ep, cF, eq, cG, er, es, cH, et, cI, cJ, bu, X, bv, ar, cK i
	var cL, cM, cN, aP, aQ, cO, cP, eu, cQ, bw, cR, bx, Y, by, as, cS i
	var cT, cU, cV, aR, aS, cW, cX, ev, cY, cZ, c0, c1, bz, Z, bA, at i
	var c2, c3, c4, c5, aT, aU, c6, c7, ew, ex, ey, c8, ez, eA, eB, c9 i
	var eC, da, eD, eE, db, dc, o, q, F, eF, dd, eG, eH, eI, G, e i
	var eJ, eK, eL, bB, eM, bC, eN, de, aV, au, df, eO, dg, eP, dh, aW i
	var di, dj, eQ, dk, dl, av, aw, f, aa, k, K, aX, aY, bD, ax, bE i
	var bF, aZ, dm, dn, do, a0, bG, a1, bH, dp, x, y, z, eR, eS, eT i
	var dq, dr, ds, dt, du, bI, eU, eV, dv, eW, eX, eY, eZ, dw, bJ, ay i
	var e0, e1, e2, e3, dx, e4, az, e5, e6, dy, dz, e7, e8, e9, dA, fa i
	var fb, fc, a2, fd, dB, fe, ff, aA, aB, aC, aD, a3, a4, a5, a6, a7 i
	var fg, fh, fi, fj, fk, fl i
	var dC j
	_, _, _ = eG, fi, fk
	ab = 0
	dD = m.G0
	d = dD - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ab
	bK = 6
	if l5&bK != bK {
		goto F
	}
	Fn2571(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn2573(m, 531341, 957, 37910)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bL = 0
	Fn2574(m, 9, 524550, bL, bL)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bM = ab
	bN = 0
G:
	bj = bM
	bk = bN
	bl = 0
v:
	aA = bj
	aB = bk
	aC = 0
	aD = bl
f:
	a3 = aA
	a4 = aB
	a5 = aC
	a6 = aD
	a7 = 0
j:
	Fn4185(m, a5)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	Fn4199(m, a6, l5, 0, 1023)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	fi = Fn1260(m, a3)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = Fn1260(m, a4)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	m.G0 = d + 16
	return a7
H:
	bm = 0
	Q = bm
	bn = bm
	bo = r
	ag = bm
g:
	n = Fn1279(m, l0, c, 255)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if 0 < n {
		goto I
	}
	Fn2571(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn2573(m, 531341, 856, 537679)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ca = 0
	Fn2574(m, 9, 102, ca, ca)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	o = r
	q = l
	F = 1
d:
	Fn4199(m, c, l5, 256, 932)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if F != 0 {
		aA = o
		aB = q
		aC = 0
		aD = s
		goto f
	}
	dd = 0
	eG = Fn1277(m, q, 115, dd, d+4)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(eI)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = G
	if G == 0 {
		aA = o
		aB = q
		aC = dd
		aD = s
		goto f
	}
	e = Fn4184(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if e != 0 {
		goto J
	}
	Fn2571(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	Fn2573(m, 531341, 983, 37910)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bB = 0
	Fn2574(m, 9, 524294, bB, bB)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	aA = o
	aB = q
	aC = bB
	aD = s
	goto f
K:
	bO = l5 & -5
	aE = 1
k:
	L = Fn1279(m, l0, g, 255)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if 0 < L {
		goto L
	}
	Fn2571(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn2573(m, 531341, 792, 403361)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	ba = 0
	Fn2574(m, 9, 108, ba, ba)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	s = ba
	bi = 1
w:
	Fn4199(m, g, l5, 256, 813)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if bi != 0 {
		aA = r
		aB = l
		aC = 0
		aD = s
		goto f
	}
	c = Fn4210(m, 256, l5, 848)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if c != 0 {
		goto H
	}
	bj = r
	bk = l
	bl = s
	goto v
F:
	if l5&1 == 0 {
		goto M
	}
	a8 = 9377000
N:
	r = Fn1259(m, a8)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	l = Fn1259(m, a8)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if r == 0 {
		goto O
	}
	if l != 0 {
		goto P
	}
O:
	Fn2571(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn2573(m, 531341, 965, 37910)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	a9 = 0
	Fn2574(m, 9, 524320, a9, a9)
	a = m.M
	dL = m.ExcPending
	if dL == 0 {
		bj = r
		bk = l
		bl = a9
		goto v
	}
a:
	return 0
M:
	a8 = 9376944
	goto N
P:
	g = Fn4210(m, 256, l5, 784)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if g != 0 {
		goto K
	}
	bM = r
	bN = l
	goto G
Q:
	d2 = 0
	*B(p.Add(a, u(bd))) = b(d2)
	bg = E + -15
	bh = Fn4210(m, bg, l5, 806)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if bh != 0 {
		goto R
	}
	s = 0
	bi = 1
	goto w
L:
	if aE == 0 {
		D = L
		goto l
	}
	if u(L) < 4 {
		D = L
		goto l
	}
	dR = Fn9463(m, g, 9582241, 3)
	a = m.M
	if dR != 0 {
		D = L
		goto l
	}
	aF = L + -3
	if aF == 0 {
		goto S
	}
	base.MemoryCopy(m, g, g+3, aF)
S:
	dS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aF)), 0, 1))) = b(dS)
	D = aF
l:
	if bO&2 == 0 {
		goto T
	}
	ac = D
U:
	if ac < 0 {
		bP = -1
		goto V
	}
	dT = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+ac)), 0, 1))))
	if dT <= 32 {
		goto W
	}
	bP = ac
V:
	E = bP + 1
h:
	dZ = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(g+E)), 0, 2))) = h(dZ)
	bT = E + 1
	bU = 1531819
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bV != 0 {
		goto X
	}
	b0 = bU
	b1 = 0
Y:
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 1))))
	if b1-d0 != 0 {
		aE = 0
		goto k
	}
	if bT < 6 {
		aE = 0
		goto k
	}
	bd = g + -6 + bT
	b2 = 9330592
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 1))))
	if b3 != 0 {
		goto Z
	}
	b8 = b2
	b9 = 0
aa:
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 1))))
	if b9-d1 != 0 {
		aE = 0
		goto k
	}
	goto Q
T:
	if bO&4 == 0 {
		goto ab
	}
	N = 0
ac:
	if D == N {
		goto x
	}
	bQ = g + N
	dU = i(*S(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 1))))
	dV = Fn3553(m, dU, 1024)
	a = m.M
	if dV == 0 {
		E = N
		goto h
	}
	dW = i(*B(p.Add(a, u(bQ))))
	switch dW + -10 {
	case 0, 3:
		E = N
		goto h
	default:
	}
	N = N + 1
	goto ac
W:
	ac = ac + -1
	goto U
x:
	E = D
	goto h
ab:
	ad = 0
ad:
	if D == ad {
		goto x
	}
	bR = g + ad
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 1))))
	switch bS + -10 {
	case 0, 3:
		E = ad
		goto h
	default:
	}
	dX = Fn3553(m, base.I32_extend8_s(bS), 64)
	a = m.M
	if dX == 0 {
		goto ae
	}
	dY = 32
	*B(p.Add(a, u(bR))) = b(dY)
ae:
	ad = ad + 1
	goto ad
X:
	bb = g + 1
	O = bU
	bc = 10
	ae = bV
af:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if ae&255 != bW {
		aG = O
		aH = ae
		goto m
	}
	if bW == 0 {
		aG = O
		aH = ae
		goto m
	}
	if bc == 0 {
		aG = O
		aH = ae
		goto m
	}
	bX = 1
	bY = O + bX
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	if bZ != 0 {
		bb = bb + bX
		O = bY
		bc = bc + -1
		ae = bZ
		goto af
	}
	aG = bY
	aH = 0
m:
	b0 = aG
	b1 = aH & 255
	goto Y
Z:
	be = bd + 1
	P = b2
	bf = 5
	af = b3
ag:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if af&255 != b4 {
		aI = P
		aJ = af
		goto n
	}
	if b4 == 0 {
		aI = P
		aJ = af
		goto n
	}
	if bf == 0 {
		aI = P
		aJ = af
		goto n
	}
	b5 = 1
	b6 = P + b5
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	if b7 != 0 {
		be = be + b5
		P = b6
		bf = bf + -1
		af = b7
		goto ag
	}
	aI = b6
	aJ = 0
n:
	b8 = aI
	b9 = aJ & 255
	goto aa
R:
	if bg == 0 {
		goto ah
	}
	base.MemoryCopy(m, bh, g+11, bg)
ah:
	s = bh
	bi = 0
	goto w
ai:
	if A != 0 {
		goto aj
	}
	db = l
ak:
	if A != 0 {
		goto al
	}
	dc = bo
am:
	o = db
	q = dc
	F = 0
	goto d
I:
	if n != 254 {
		ah = 0
		goto an
	}
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 253, 1))))
	ah = base.B2i32(ea != 10)
an:
	if Q != 0 {
		A = Q
		goto ao
	}
	cb = 0
	if c&3 == cb {
		goto y
	}
	if n == 0 {
		goto y
	}
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if eb != 58 {
		goto ap
	}
	R = c
	T = n
e:
	aM = R
	cn = T
aq:
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))))
	if eh != 58 {
		goto ar
	}
	cp = aM
as:
	A = base.B2i32(cp != 0)
ao:
	if A == 1 {
		goto at
	}
	cq = -1
au:
	cr = 1535129
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if cs != 0 {
		goto av
	}
	cx = cr
	cy = 0
aw:
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 1))))
	if cy-ei != 0 {
		goto ax
	}
	cz = -5
ay:
	cA = cz & l5
	if cA&2 == 0 {
		goto az
	}
	ap = n
aA:
	if ap < 0 {
		cB = -1
		goto aB
	}
	ej = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+ap)), 0, 1))))
	if ej <= 32 {
		goto aC
	}
	cB = ap
aB:
	W = cB + 1
i:
	ep = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 2))) = h(ep)
	cF = W + 1
	eq = i(*B(p.Add(a, u(c))))
	if eq != 10 {
		goto aD
	}
	if ag&1 != 0 {
		Q = A
		ag = ah
		goto g
	}
	cG = 2
	if A != cG {
		Q = cG
		bo = l
		ag = ah
		goto g
	}
	Fn2571(m)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn2573(m, 531341, 885, 537679)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cH = 0
	Fn2574(m, 9, 102, cH, cH)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	o = r
	q = l
	F = 1
	goto d
o:
	cp = 0
	goto as
c:
	if C == 0 {
		goto o
	}
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ef == 58 {
		br = t
		aL = w
		goto z
	}
	if u(w) < 4 {
		br = t
		aL = w
		goto z
	}
	aK = t
	bp = w
aE:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	ck = eg ^ 976894522
	cl = -2139062144
	if (16843008-ck|ck)&cl != cl {
		R = aK
		T = bp
		goto e
	}
	cm = aK + 4
	bq = bp + -4
	if 3 < u(bq) {
		aK = cm
		bp = bq
		goto aE
	}
	br = cm
	aL = bq
z:
	if aL == 0 {
		goto o
	}
	R = br
	T = aL
	goto e
y:
	C = base.B2i32(n != cb)
	t = c
	w = n
	goto c
ap:
	ai = n + -1
	cc = 0
	cd = base.B2i32(ai != cc)
	aj = c + 1
	if aj&3 == cc {
		C = cd
		t = aj
		w = ai
		goto c
	}
	if ai == 0 {
		C = cd
		t = aj
		w = ai
		goto c
	}
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if ec == 58 {
		R = aj
		T = ai
		goto e
	}
	ak = n + -2
	ce = 0
	cf = base.B2i32(ak != ce)
	al = c + 2
	if al&3 == ce {
		C = cf
		t = al
		w = ak
		goto c
	}
	if ak == 0 {
		C = cf
		t = al
		w = ak
		goto c
	}
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if ed == 58 {
		R = al
		T = ak
		goto e
	}
	am = n + -3
	cg = 0
	ch = base.B2i32(am != cg)
	ci = 3
	an = c + ci
	if an&ci == cg {
		C = ch
		t = an
		w = am
		goto c
	}
	if am == 0 {
		C = ch
		t = an
		w = am
		goto c
	}
	ee = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if ee == 58 {
		R = an
		T = am
		goto e
	}
	cj = n + -4
	C = base.B2i32(cj != 0)
	t = c + 4
	w = cj
	goto c
ar:
	co = cn + -1
	if co != 0 {
		aM = aM + 1
		cn = co
		goto aq
	}
	goto o
at:
	cq = -5
	goto au
av:
	bs = c + 1
	U = cr
	bt = 8
	ao = cs
aF:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if ao&255 != ct {
		aN = U
		aO = ao
		goto p
	}
	if ct == 0 {
		aN = U
		aO = ao
		goto p
	}
	if bt == 0 {
		aN = U
		aO = ao
		goto p
	}
	cu = 1
	cv = U + cu
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	if cw != 0 {
		bs = bs + cu
		U = cv
		bt = bt + -1
		ao = cw
		goto aF
	}
	aN = cv
	aO = 0
p:
	cx = aN
	cy = aO & 255
	goto aw
ax:
	cz = cq
	goto ay
az:
	if cA&4 == 0 {
		goto aG
	}
	V = 0
aH:
	if n == V {
		goto A
	}
	cC = c + V
	ek = i(*S(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 1))))
	el = Fn3553(m, ek, 1024)
	a = m.M
	if el == 0 {
		W = V
		goto i
	}
	em = i(*B(p.Add(a, u(cC))))
	switch em + -10 {
	case 0, 3:
		W = V
		goto i
	default:
	}
	V = V + 1
	goto aH
aC:
	ap = ap + -1
	goto aA
A:
	W = n
	goto i
aG:
	aq = 0
aI:
	if n == aq {
		goto A
	}
	cD = c + aq
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 1))))
	switch cE + -10 {
	case 0, 3:
		W = aq
		goto i
	default:
	}
	en = Fn3553(m, base.I32_extend8_s(cE), 64)
	a = m.M
	if en == 0 {
		goto aJ
	}
	eo = 32
	*B(p.Add(a, u(cD))) = b(eo)
aJ:
	aq = aq + 1
	goto aI
aD:
	cI = 1535129
	cJ = i(*B(p.Add(a, u(c))))
	if cJ != 0 {
		goto aK
	}
	cO = cI
	cP = 0
aL:
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 1))))
	if cP-eu != 0 {
		goto aM
	}
	cQ = c + 9
	bw = Fn9478(m, s)
	a = m.M
	if bw != 0 {
		goto aN
	}
	cY = 0
aO:
	if cY != 0 {
		goto aP
	}
	cZ = cQ + bw
	c0 = 9330592
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 1))))
	if c1 != 0 {
		goto aQ
	}
	c6 = c0
	c7 = 0
aR:
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 1))))
	if c7-ew == 0 {
		goto ai
	}
aP:
	Fn2571(m)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	Fn2573(m, 531341, 899, 537679)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	c8 = 0
	Fn2574(m, 9, 102, c8, c8)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	o = r
	q = l
	F = 1
	goto d
aM:
	if bn == 0 {
		goto aS
	}
	Fn2571(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	Fn2573(m, 531341, 909, 537679)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	c9 = 0
	Fn2574(m, 9, 102, c9, c9)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	o = r
	q = l
	F = 1
	goto d
aK:
	bu = c + 1
	X = cI
	bv = 8
	ar = cJ
aT:
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if ar&255 != cK {
		aP = X
		aQ = ar
		goto q
	}
	if cK == 0 {
		aP = X
		aQ = ar
		goto q
	}
	if bv == 0 {
		aP = X
		aQ = ar
		goto q
	}
	cL = 1
	cM = X + cL
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))))
	if cN != 0 {
		bu = bu + cL
		X = cM
		bv = bv + -1
		ar = cN
		goto aT
	}
	aP = cM
	aQ = 0
q:
	cO = aP
	cP = aQ & 255
	goto aL
aN:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 1))))
	if cR != 0 {
		goto aU
	}
	cW = s
	cX = 0
aV:
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 1))))
	cY = cX - ev
	goto aO
aU:
	bx = c + 10
	Y = s
	by = bw + -1
	as = cR
aW:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if as&255 != cS {
		aR = Y
		aS = as
		goto r
	}
	if cS == 0 {
		aR = Y
		aS = as
		goto r
	}
	if by == 0 {
		aR = Y
		aS = as
		goto r
	}
	cT = 1
	cU = Y + cT
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	if cV != 0 {
		bx = bx + cT
		Y = cU
		by = by + -1
		as = cV
		goto aW
	}
	aR = cU
	aS = 0
r:
	cW = aR
	cX = aS & 255
	goto aV
aQ:
	bz = cZ + 1
	Z = c0
	bA = 5
	at = c1
aX:
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if at&255 != c2 {
		aT = Z
		aU = at
		goto s
	}
	if c2 == 0 {
		aT = Z
		aU = at
		goto s
	}
	if bA == 0 {
		aT = Z
		aU = at
		goto s
	}
	c3 = 1
	c4 = Z + c3
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 1))))
	if c5 != 0 {
		bz = bz + c3
		Z = c4
		bA = bA + -1
		at = c5
		goto aX
	}
	aT = c4
	aU = 0
s:
	c6 = aT
	c7 = aU & 255
	goto aR
aS:
	da = 1
	eD = Fn1278(m, bo, c)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD < 0 {
		o = r
		q = l
		F = da
		goto d
	}
	if A != 2 {
		Q = A
		bn = 0
		ag = ah
		goto g
	}
	if 65 < cF {
		o = r
		q = l
		F = da
		goto d
	}
	Q = A
	bn = base.B2i32(cF != 65)
	ag = ah
	goto g
aj:
	db = r
	goto ak
al:
	dc = l
	goto am
J:
	dC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 8))) = dC
	*J(p.Add(a, u(e))) = dC
	bC = 0
	eN = *I(p.Add(a, v(u(d))+4))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 4, 4)))
	aV = e + 8
	au = *I(p.Add(a, u(e)))
	if au < 1 {
		aW = bC
		goto t
	}
	df = aV + au
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(df+-1)), 0, 1))))
	if eO != 61 {
		aW = 0
		goto t
	}
	dg = 1
	if au == dg {
		aW = dg
		goto t
	}
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(df+-2)), 0, 1))))
	if eP == 61 {
		goto aY
	}
	dh = 1
aZ:
	aW = dh
t:
	if G != 0 {
		goto a0
	}
	x = bC
	y = au
	z = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = z
	*I(p.Add(a, u(e))) = y
	if x < 0 {
		goto a1
	}
	eR = *I(p.Add(a, v(u(d))+4))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 4, 4)))
	eT = *I(p.Add(a, v(u(d))+12))
	dq = d + 8
	dr = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 4))) = dr
	ds = *I(p.Add(a, u(e)))
	if ds == dr {
		bI = 1
		goto B
	}
	dt = -1
	du = Fn4192(m, e, eS+eT, e+8, ds, dt)
	a = m.M
	if du < 0 {
		bI = dt
		goto B
	}
	*I(p.Add(a, u(e))) = 0
	*I(p.Add(a, u(dq))) = du
	bI = 1
B:
	if -1 < bI {
		goto a2
	}
a1:
	Fn2571(m)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Fn2573(m, 531341, 994, 37910)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	dv = 0
	Fn2574(m, 9, 100, dv, dv)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	a3 = o
	a4 = q
	a5 = e
	a6 = s
	a7 = bC
	goto j
a2:
	eX = *I(p.Add(a, v(u(d))+4))
	eY = *I(p.Add(a, v(u(d))+12))
	eZ = *I(p.Add(a, v(u(d))+8))
	dw = eY + eZ
	*I(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 4))) = dw
	*I(p.Add(a, v(u(d))+12)) = dw
	bJ = 0
	ay = Fn1277(m, o, 3, bJ, bJ)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = Fn4210(m, ay+1, l5, 1001)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = e1
	e3 = *I(p.Add(a, v(u(d))+12))
	dx = Fn4210(m, e3, l5, 1002)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = dx
	az = *I(p.Add(a, u(l2)))
	if az == 0 {
		a2 = az
		goto u
	}
	if dx == 0 {
		a2 = az
		goto u
	}
	if ay == 0 {
		dz = az
		goto a3
	}
	e5 = Fn1271(m, o, az, ay)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	dy = *I(p.Add(a, u(l2)))
	if e5 != ay {
		a2 = dy
		goto u
	}
	dz = dy
a3:
	e7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dz+ay)), 0, 1))) = b(e7)
	e8 = *I(p.Add(a, u(l3)))
	e9 = *I(p.Add(a, v(u(d))+12))
	dA = Fn1271(m, q, e8, e9)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *I(p.Add(a, v(u(d))+12))
	if dA == fb {
		goto a4
	}
	fc = *I(p.Add(a, u(l2)))
	a2 = fc
u:
	Fn4199(m, a2, l5, 0, 1017)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	dB = 0
	*I(p.Add(a, u(l2))) = dB
	fe = *I(p.Add(a, u(l3)))
	Fn4199(m, fe, l5, dB, 1019)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = 0
	a3 = o
	a4 = q
	a5 = e
	a6 = s
	a7 = bJ
	goto j
aY:
	dh = 2
	goto aZ
a0:
	di = 0
	if di < G {
		goto a5
	}
	dj = di
a6:
	eQ = i(*B(p.Add(a, v(u(e))+92)))
	if eQ&2 != 0 {
		goto a7
	}
	dk = 9581968
a8:
	dl = 0
	av = de
	aw = aW
	f = au
	aa = dl
	k = dl
a9:
	if dj == aa {
		a0 = aw
		goto C
	}
	K = -1
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(de+aa)), 0, 1))))
	if aX < 0 {
		x = K
		y = f
		z = k
		goto b
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(dk+aX)), 0, 1))))
	if aY == 255 {
		x = K
		y = f
		z = k
		goto b
	}
	if aX != 61 {
		goto ba
	}
	bD = aw + 1
bb:
	if 2 < bD {
		x = K
		y = f
		z = k
		goto b
	}
	ax = bD
bc:
	if aY == 242 {
		a0 = ax
		goto C
	}
	if aY&236 == 224 {
		bE = f
		goto bd
	}
	if 63 < f {
		x = K
		y = f
		z = k
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aV+f)), 0, 1))) = b(aX)
	bE = f + 1
bd:
	if bE != 64 {
		dm = av
		dn = bE
		do = k
		goto be
	}
	bF = 0
	aZ = Fn4192(m, e, av, aV, 64, ax)
	a = m.M
	if aZ < bF {
		x = K
		y = bF
		z = k
		goto b
	}
	if ax < 1 {
		goto bf
	}
	if aZ == 0 {
		x = K
		y = bF
		z = k
		goto b
	}
bf:
	dm = av + aZ
	dn = 0
	do = aZ + k
be:
	av = dm
	aw = ax
	f = dn
	aa = aa + 1
	k = do
	goto a9
a5:
	dj = G
	goto a6
a7:
	dk = 9581840
	goto a8
C:
	if f < 1 {
		a1 = f
		bH = k
		goto D
	}
	if f&3 != 0 {
		goto bg
	}
	bG = Fn4192(m, e, av, aV, f, a0)
	a = m.M
	if bG < 0 {
		goto E
	}
	if a0 < 1 {
		goto bh
	}
	if bG == 0 {
		goto E
	}
bh:
	a1 = 0
	bH = bG + k
D:
	dp = 0
	x = base.B2i32(G <= aa) & (base.B2i32(a0 == dp) | base.B2i32(a1 != dp))
	y = a1
	z = bH
	goto b
ba:
	if !(1 <= aw) {
		ax = 0
		goto bc
	}
	if aY&236 != 224 {
		x = K
		y = f
		z = k
		goto b
	}
	bD = aw
	goto bb
E:
	x = -1
	y = 0
	z = k
	goto b
bg:
	if aa < G {
		x = -1
		y = f
		z = k
		goto b
	}
	a1 = f
	bH = k
	goto D
a4:
	*I(p.Add(a, u(l1))) = s
	*I(p.Add(a, u(l4))) = dA
	a3 = o
	a4 = q
	a5 = e
	a6 = 0
	a7 = 1
	goto j
}
func Fn12209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var an, c, ao, ap, Q, R, aq, ar, S, as, at, au, av, aw, T, ax i
	var ay, U, az, aA, f, aB, l, aC, t, w, aD, aE, x, h, y, n i
	var aF, aG, aH, aI, aJ, aK, o, aL, V, aM, aN, aO, d, aP, aQ, aR i
	var aS, aT, aU, aV, W, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, q, bb, z, A, bc, bd, C, g, be, r, bf, D i
	var s, E, bg, bh, F, bi, bj, X, bk, bl, bm, Y, bn, bo, bp, Z i
	var bq, br, bs, aa, bt, bu, bv, ab, bw, bx, by, bz, G, bA, bB, ac i
	var H, k, K, ad, bC, bD, bE, bF, L, bG, bH, ae, bI, af, bJ, bK i
	var bL, bM, bN, bO, bP, bQ, ag, ah, N, bR, ai, aj, ak, al, bS, bT i
	var am, bU, O, bV, bW, bX, e, bY, bZ, P i
	var b0, b1, b2, b3, b4 j
	_, _ = bO, bY
	an = m.G0
	c = an - 368
	m.G0 = c
	ao = Fn16390(m, l1, 20000, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if ao != 0 {
		P = 1
		goto f
	}
	Q = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	S = Fn27369(m, aq, ar, Q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	if S != 0 {
		goto i
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = au
	Fn52178(m, 1122, 0, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	P = 1
f:
	m.G0 = c + 368
	return P
c:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = l4
	*I(p.Add(a, u(l0))) = S
	aw = 1
	*B(p.Add(a, v(u(l0))+70)) = b(aw)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	if ax != 0 {
		U = Q
		goto j
	}
	ay = i(*B(p.Add(a, v(u(T))+12)))
	U = ay
j:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 105, 1))) = b(az)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = 0
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	if l3 == 0 {
		goto g
	}
	aA = m.G1
	f = aA + 380
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	t = *I(p.Add(a, v(u(l))+4))
	w = (l3<<2 + 7) & -8
	if u(aC-t) < u(w) {
		goto k
	}
	*I(p.Add(a, v(u(l))+4)) = t + w
	x = t
l:
	*I(p.Add(a, v(u(l0))+12)) = x
	if x == 0 {
		goto d
	}
	h = l4
	y = 0
m:
	if h == l4+l3<<2 {
		goto n
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 103, 1))))
	if aF != 0 {
		o = n
		goto o
	}
	aG = *I(p.Add(a, u(n)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 44, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i) i)(m, n, l1, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto d
	}
	aK = *I(p.Add(a, u(h)))
	o = aK
o:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 98, 1))))
	if aL != 243 {
		d = o
		goto p
	}
	V = 0
	aM = Fn9863(m, o, l1, 15, V, V)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto d
	}
	aO = *I(p.Add(a, u(h)))
	d = aO
p:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 544, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i) i)(m, d, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 1))))
	if aU&16 == 0 {
		goto q
	}
	*I(p.Add(a, v(u(l2))+44)) = 15060140
	aV = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aV&4096 != 0 {
		goto r
	}
	W = 3
s:
	*I(p.Add(a, v(u(l2))+52)) = W
q:
	aW = i(*B(p.Add(a, v(u(l2))+105)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 105, 1))))
	aY = aW | aX
	*B(p.Add(a, v(u(l2))+105)) = b(aY)
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	a1 = aZ | a0
	*B(p.Add(a, v(u(l2))+111)) = b(a1)
	a2 = *I(p.Add(a, u(d)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 188, 4)))
	b0 = m.T0[a3].(func(*base.Module, i) j)(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b1 = *J(p.Add(a, v(u(l0))+88))
	*J(p.Add(a, v(u(l0))+88)) = b1 | b0
	a5 = *I(p.Add(a, u(d)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 84, 4)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+y<<2)), 0, 4))) = a7
	h = h + 4
	y = y + 1
	goto m
b:
	bY = Fn12212(m, c+12)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	P = e
	goto f
d:
	e = 1
	goto b
e:
	*I(p.Add(a, v(u(c))+12)) = 0
	e = L
	goto b
t:
	if bL != 0 {
		goto d
	}
	bQ = i(*B(p.Add(a, v(u(l0))+40)))
	*B(p.Add(a, v(u(l2))+105)) = b(bQ)
	ag = *I(p.Add(a, v(u(l0))+48))
	ah = 16777216
	if u(ag) < u(ah) {
		goto u
	}
	N = ah
v:
	*I(p.Add(a, v(u(l2))+80)) = N
	bR = i(*B(p.Add(a, v(u(l0))+56)))
	if bR != 0 {
		goto h
	}
	b4 = *J(p.Add(a, v(u(l0))+88))
	if b4 != 0 {
		goto h
	}
	*J(p.Add(a, v(u(l0))+88)) = j(-9223372036854775807 - 1)
h:
	ai = *I(p.Add(a, v(u(l0))+44))
	aj = 31
	if u(ai) < u(aj) {
		goto w
	}
	ak = aj
x:
	*B(p.Add(a, v(u(l2))+104)) = b(ak)
	al = *I(p.Add(a, u(l0)))
	if al == 0 {
		goto y
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	if bS != 0 {
		goto e
	}
y:
	bT = 31
	*B(p.Add(a, v(u(l2))+104)) = b(bT)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, v(u(l2))+44)) = am
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 88, 4)))
	O = bU * N
	*I(p.Add(a, v(u(l2))+80)) = O
	if 65535 < u(O) {
		goto z
	}
	bV = 15
	*B(p.Add(a, v(u(l2))+98)) = b(bV)
	goto e
a:
	bN = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bO = Fn12212(m, c+12)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto c
g:
	bC = *I(p.Add(a, u(l2)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 660, 4)))
	bE = m.T0[bD].(func(*base.Module, i, i) i)(m, l2, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto d
	}
	L = 0
	*I(p.Add(a, v(u(l0))+52)) = L
	bG = *I(p.Add(a, v(u(l2))+80))
	*I(p.Add(a, v(u(l0))+48)) = bG
	bH = i(*B(p.Add(a, v(u(l2))+105)))
	*B(p.Add(a, v(u(l0))+40)) = b(bH)
	ae = l0 + 80
	*I(p.Add(a, v(u(l0))+60)) = ae
	bI = i(*B(p.Add(a, v(u(l2))+104)))
	*I(p.Add(a, v(u(l0))+44)) = bI
	b2 = *J(p.Add(a, v(u(l0))+88))
	af = base.B2i32(b2 == 0)
	*B(p.Add(a, v(u(l0))+56)) = b(af)
	if (U|af)&1 == L {
		goto e
	}
	bJ = *I(p.Add(a, u(l0)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 28, 4)))
	if bK == 0 {
		goto e
	}
	bL = Fn12211(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto t
k:
	aD = Fn52150(m, l, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = aD
	goto l
n:
	ba = *I(p.Add(a, u(f)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	z = *I(p.Add(a, v(u(q))+4))
	A = (l3*20 + 7) & -8
	if u(bb-z) < u(A) {
		goto A
	}
	*I(p.Add(a, v(u(q))+4)) = z + A
	C = z
B:
	*I(p.Add(a, v(u(l0))+4)) = C
	g = 1
	if C == 0 {
		e = g
		goto b
	}
	be = *I(p.Add(a, u(f)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	D = *I(p.Add(a, v(u(r))+4))
	s = l3 << 2
	E = (s + 7) & -8
	if u(bf-D) < u(E) {
		goto C
	}
	*I(p.Add(a, v(u(r))+4)) = D + E
	F = D
D:
	*I(p.Add(a, v(u(l0))+16)) = F
	if F == 0 {
		e = g
		goto b
	}
	bi = *I(p.Add(a, u(f)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	X = Fn12210(m, bj, s)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = X
	if X == 0 {
		e = g
		goto b
	}
	bl = *I(p.Add(a, u(f)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	Y = Fn12210(m, bm, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = Y
	if Y == 0 {
		e = g
		goto b
	}
	bo = *I(p.Add(a, u(f)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	Z = Fn12210(m, bp, l3<<3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+64)) = Z
	if Z == 0 {
		e = g
		goto b
	}
	br = *I(p.Add(a, u(f)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	aa = Fn12210(m, bs, s)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+28)) = aa
	if aa == 0 {
		e = g
		goto b
	}
	bu = *I(p.Add(a, u(f)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	ab = Fn12210(m, bv, s)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = ab
	if ab == 0 {
		e = g
		goto b
	}
	bx = *I(p.Add(a, u(f)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	bz = *I(p.Add(a, v(u(l0))+8))
	G = Fn12210(m, by, bz<<2)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = G
	if G == 0 {
		e = g
		goto b
	}
	bB = *I(p.Add(a, v(u(l0))+4))
	ac = l3
	H = G
	k = bB
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = 15060140
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = 0
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 1))) = b(K)
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	ad = ac + -1
	if ad != 0 {
		ac = ad
		H = H + 4
		k = k + 20
		goto E
	}
	goto g
r:
	W = 1
	goto s
A:
	bc = Fn52150(m, q, A)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	C = bc
	goto B
C:
	bg = Fn52150(m, r, E)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	F = bg
	goto D
u:
	N = ag
	goto v
w:
	ak = ai
	goto x
z:
	if !(16777215 < u(O)) {
		bW = 250
		*B(p.Add(a, v(u(l2))+98)) = b(bW)
		goto e
	}
	bX = 251
	*B(p.Add(a, v(u(l2))+98)) = b(bX)
	goto e
}
func Fn16200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, am, c, C, e, D, an, ao, ap, aq, n, E, ar, as, at, o i
	var au, F, q, av, aw, ax, ay, az, G, aA, aB, aC, aD, aE, aF, aG i
	var aH, H, aI, aJ, aK, aL, aM, aN, aO, aP, K, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, r, a1, a2, a3, a4, a5, a6, d, a7, a8 i
	var a9, L, ba, bb, bc, bd, N, be, bf, bg, bh, O, bi, bj, bk, bl i
	var P, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, Q, bw, R, S, bx i
	var by, T, s, U, f, V, W, g, X, t, bz, w, Y, Z, aa, bA i
	var bB, bC, bD, ab, bE, bF, bG, bH, ac, bI, bJ, bK, bL, bM, bN, bO i
	var x, bP, bQ, bR, bS, bT, bU, bV, bW, ad, ae, bX, af, y, ag, bY i
	var bZ, z, b0, b1, b2, ah, b3, b4, b5, h, ai, aj, b6, ak, A, al i
	var b7, b8, b9, ca, cb j
	_, _, _, _, _, _ = aF, aN, aX, a4, bq, bA
	l = 0
	am = m.G0
	c = am - 3184
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3172)), 0, 1))) = b(l)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3164, 8))) = 0
	*J(p.Add(a, v(u(c))+3156)) = 1099511628032
	C = 18399584
	*I(p.Add(a, v(u(c))+3152)) = C
	*I(p.Add(a, v(u(c))+3148)) = C
	*I(p.Add(a, v(u(c))+3144)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3180, 4))) = l
	*I(p.Add(a, v(u(c))+3176)) = 4192
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	D = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 468, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i) i)(m, e, D, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto m
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = n
	*B(p.Add(a, v(u(e))+177)) = b(n)
	E = *I(p.Add(a, u(l3)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 196, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 204, 4)))
	*I(p.Add(a, v(u(c))+4)) = as
	*I(p.Add(a, u(c))) = ar
	Fn52178(m, 1877, n, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	h = 1
f:
	ai = *I(p.Add(a, v(u(c))+3144))
	if ai == 0 {
		goto n
	}
	aj = 0
	*I(p.Add(a, v(u(c))+3144)) = aj
	b6 = *I(p.Add(a, v(u(c))+3160))
	*I(p.Add(a, v(u(c))+3156)) = b6
	*I(p.Add(a, v(u(c))+3168)) = aj
	ak = 18399584
	*I(p.Add(a, v(u(c))+3152)) = ak
	*I(p.Add(a, v(u(c))+3148)) = ak
	A = ai
o:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	if al != 0 {
		A = al
		goto o
	}
n:
	m.G0 = c + 3184
	return h
h:
	h = 0
	goto f
i:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	m.T0[b4].(func(*base.Module, i))(m, d)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	h = ah
	goto f
b:
	ah = 0
	goto i
j:
	bY = i(*B(p.Add(a, v(u(c))+32)))
	if bY != 1 {
		goto b
	}
	bZ = i(*B(p.Add(a, v(u(c))+12)))
	if bZ&1 != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(c))+8))
	if z == 0 {
		goto b
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	m.T0[b1].(func(*base.Module, i))(m, z)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	goto b
a:
	bW = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3144, 4)))
	if ad == 0 {
		goto p
	}
	ae = 0
	*I(p.Add(a, v(u(c))+3144)) = ae
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3160, 4)))
	*I(p.Add(a, v(u(c))+3156)) = bX
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3168, 4))) = ae
	af = 18399584
	*I(p.Add(a, v(u(c))+3152)) = af
	*I(p.Add(a, v(u(c))+3148)) = af
	y = ad
q:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	if ag != 0 {
		y = ag
		goto q
	}
p:
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
c:
	return 0
m:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = o
	*B(p.Add(a, v(u(e))+177)) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 4))) = 1
	au = *I(p.Add(a, u(l3)))
	F = au + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 344, 4))) = F
	*I(p.Add(a, v(u(l3))+340)) = F
	q = *I(p.Add(a, v(u(l3))+4))
	if q == o {
		goto k
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1706, 1))))
	if av&1 == 0 {
		goto k
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 152, 4)))
	m.T0[ax].(func(*base.Module, i))(m, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	az = *I(p.Add(a, v(u(l3))+48))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 24, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i, i) i)(m, G, aA, aB, aC)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(l3))+48))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aK = *I(p.Add(a, k[0]))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 24, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, H, aI, aJ, aK)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(l3))+56))
	K = *I(p.Add(a, v(u(l3))+160))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn16211(m, c+64, aP, K, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(l3))+4))
	aT = *I(p.Add(a, v(u(l3))+56))
	aU = Fn14719(m, aS, aT, c+64, -1, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto r
	}
	aW = *I(p.Add(a, v(u(l3))+4))
	aX = Fn14703(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto h
r:
	aZ = *I(p.Add(a, v(u(l3))+48))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 200, 4)))
	r = Fn28107(m, c+3144, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn9471(m, r, 308417)
	a = m.M
	if a2 != 0 {
		goto s
	}
	a3 = *I(p.Add(a, v(u(l3))+4))
	a4 = Fn14703(m, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
s:
	a6 = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, v(u(c))+20)) = 9971908
	*I(p.Add(a, v(u(c))+16)) = 9015
	*I(p.Add(a, v(u(c))+60)) = 9780912
	*I(p.Add(a, v(u(c))+56)) = 5069
	*I(p.Add(a, v(u(c))+48)) = 5070
	d = Fn28847(m, r, a6, c+8, c+48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto t
	}
	bh = *I(p.Add(a, v(u(c))+60))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	if O == 0 {
		goto u
	}
	bi = *I(p.Add(a, v(u(c))+48))
	m.T0[O].(func(*base.Module, i))(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto v
	}
u:
	bl = *I(p.Add(a, v(u(c))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	if P == 0 {
		goto w
	}
	bm = *I(p.Add(a, v(u(c))+8))
	m.T0[P].(func(*base.Module, i))(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto x
	}
w:
	bp = *I(p.Add(a, v(u(l3))+4))
	bq = Fn14703(m, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto d
	}
	if d == 0 {
		goto y
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 8, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto d
	}
	if bu == 6 {
		goto z
	}
y:
	Q = 0
	Fn52178(m, 3982, Q, Q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
	R = 1
	if d != 0 {
		ah = R
		goto i
	}
	h = R
	goto f
t:
	a8 = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	if L == 0 {
		goto A
	}
	ba = *I(p.Add(a, v(u(c))+48))
	m.T0[L].(func(*base.Module, i))(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto B
	}
A:
	bd = *I(p.Add(a, v(u(c))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	if N == 0 {
		goto C
	}
	be = *I(p.Add(a, v(u(c))+8))
	m.T0[N].(func(*base.Module, i))(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto D
	}
C:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto j
d:
	bS = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto F
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	m.T0[bU].(func(*base.Module, i))(m, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
F:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto a
z:
	*I(p.Add(a, v(u(c))+44)) = 3
	S = c + 44
	*I(p.Add(a, v(u(c))+48)) = S
	Fn16183(m, c+8, S, c+48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	by = *I(p.Add(a, v(u(c))+8))
	T = by + 20
	s = d + 12
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 4)))
	if U == 0 {
		goto l
	}
	f = U
	V = s
G:
	W = Fn28863(m, f, f+16, T)
	a = m.M
	if W != 0 {
		goto H
	}
	g = f
I:
	if W != 0 {
		goto J
	}
	X = 0
K:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+X)), 0, 4)))
	if t != 0 {
		f = t
		V = g
		goto G
	}
	if g == s {
		goto l
	}
	bz = Fn28863(m, t, T, g+16)
	a = m.M
	if bz == 0 {
		w = g
		goto L
	}
l:
	w = s
L:
	if w == d+12 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	if Y == 0 {
		goto b
	}
	Z = 1
	*B(p.Add(a, v(u(c))+32)) = b(Z)
	*B(p.Add(a, v(u(c))+12)) = b(Z)
	*I(p.Add(a, v(u(c))+8)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = 16044356
	*I(p.Add(a, v(u(c))+60)) = 9780912
	*I(p.Add(a, v(u(c))+56)) = 5069
	*I(p.Add(a, v(u(c))+48)) = 5070
	aa = 0
	bA = Fn28891(m, c+8, l2, 1, aa, 414388, aa, c+48)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto M
	}
	bH = *I(p.Add(a, v(u(c))+60))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	if ac == 0 {
		goto N
	}
	bI = *I(p.Add(a, v(u(c))+48))
	m.T0[ac].(func(*base.Module, i))(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto O
	}
N:
	if l4 != 0 {
		goto j
	}
	Fn16198(m, l2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto e
	}
	goto E
H:
	g = V
	goto I
J:
	X = 4
	goto K
e:
	bM = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if bN != 1 {
		goto g
	}
	bO = i(*B(p.Add(a, v(u(c))+12)))
	if bO&1 != 0 {
		goto g
	}
	x = *I(p.Add(a, v(u(c))+8))
	if x == 0 {
		goto g
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 4, 4)))
	m.T0[bQ].(func(*base.Module, i))(m, x)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto P
	}
g:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
	goto d
M:
	bC = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	if ab == 0 {
		goto Q
	}
	bE = *I(p.Add(a, v(u(c))+48))
	m.T0[ab].(func(*base.Module, i))(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto R
	}
Q:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto e
R:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto c
	goto c
}
func Fn17002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, an, c, ao, y, ap, aq, ar, as, at, au, av, E, aw, R, ax i
	var S, ay, az, aA, aB, aC, T, aD, aE, aF, aG, U, aH, aI, aJ, V i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, W, aT, aU, aV, aW, aX, X i
	var Y, aY, aZ, Z, a0, F, a1, aa, a2, a3, ab, G, x, a4, n, a5 i
	var ac, a6, a7, ad, a8, a9, ae, ba, H, bb, bc, bd, be, bf, af, bg i
	var bh, ag, bi, K, A, ah, bj, bk, ai, bl, L, bm, N, bn, f, d i
	var bo, bp, bq, br, bs, bt, e, bu, aj, bv, bw, z, bx, by, bz, bA i
	var ak, C, O, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN i
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, al i
	var b3, b4, b5, b6, o, am, b7, b8, b9, ca, cb, cc, q, r, s, t i
	var cd, ce, P, g, h, k, cf, cg, ch, ci, D, Q, cj, ck, cl, cm i
	var l, cn, co, cp, cq, cr, cs i
	var ct, cu, cv, cw, cx j
	_, _, _ = aA, bV, b8
	w = 0
	an = m.G0
	c = an - 48
	m.G0 = c
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if ao != 1 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 369, 1))))
	if ap != 0 {
		goto p
	}
	aq = i(*B(p.Add(a, v(u(y))+272)))
	if aq != 1 {
		E = y
		goto j
	}
	ar = i(*B(p.Add(a, v(u(y))+57)))
	if ar != 0 {
		E = y
		goto j
	}
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 776, 4)))
	m.T0[at].(func(*base.Module, i))(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+164))
	E = av
j:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 370, 1))))
	if aw != 1 {
		goto q
	}
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(R)
	*I(p.Add(a, v(u(c))+36)) = R
	*I(p.Add(a, v(u(c))+32)) = 15060140
	*J(p.Add(a, v(u(c))+24)) = 0
	ax = *I(p.Add(a, v(u(l0))+116))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 144, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, S, c+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	aC = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 244, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, T)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	if aF != 0 {
		goto k
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 36, 4)))
	m.T0[aI].(func(*base.Module, i))(m, U)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+220))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 44, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, V)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	if aM != 0 {
		goto k
	}
	aO = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 776, 4)))
	m.T0[aP].(func(*base.Module, i))(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto e
	}
k:
	a1 = i(*B(p.Add(a, v(u(c))+40)))
	if a1 != 1 {
		goto g
	}
	aa = 0
	*I(p.Add(a, v(u(c))+36)) = aa
	*B(p.Add(a, v(u(c))+40)) = b(aa)
	a2 = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, a2)
	a = m.M
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	a3 = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(a3+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 1028, 4)))
	x = Fn9012(m, 48)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = G
	base.MemoryFill(m, x+4, i(0), i(40))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 184, 4)))
	*I(p.Add(a, v(u(G))+184)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4))) = n
	*I(p.Add(a, v(u(c))+20)) = x
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if a5 != 1 {
		goto h
	}
	ac = *I(p.Add(a, v(u(l0))+212))
	if ac == 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+16)) = ab
	a6 = Fn43026(m, c+16, ac, c+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	if a6 == 0 {
		goto r
	}
	ad = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ad)
	if ad != 0 {
		q = l0
		r = 0
		s = n
		t = w
		goto c
	}
	a8 = *I(p.Add(a, v(u(l0))+44))
	a9 = i(*B(p.Add(a, v(u(l0))+40)))
	if a9 != 1 {
		goto s
	}
	ae = 0
	*I(p.Add(a, v(u(l0))+36)) = ae
	*B(p.Add(a, v(u(l0))+40)) = b(ae)
	ba = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ba)
	a = m.M
s:
	H = 0
	*B(p.Add(a, v(u(l0))+40)) = b(H)
	*I(p.Add(a, v(u(l0))+36)) = H
	*I(p.Add(a, v(u(l0))+28)) = H
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = a8
	q = l0
	r = l0 + 24
	s = n
	t = w
c:
	cd = Fn46843(m, x)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		g = q
		h = s
		k = t
		goto b
	}
	Fn9018(m, cd, 48)
	a = m.M
	P = r
l:
	m.G0 = c + 48
	return P
t:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cr = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn17000(m, c+20, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	{
		m.ExcTag = u(cr)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
a:
	return 0
d:
	cn = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if l == 0 {
		goto u
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 4, 4)))
	m.T0[cp].(func(*base.Module, i))(m, l)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
u:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto f
i:
	cj = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 4, 4)))
	m.T0[cl].(func(*base.Module, i))(m, D)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	l = Q
	goto d
b:
	cf = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	m.T0[ch].(func(*base.Module, i))(m, g)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	D = h
	Q = k
	goto i
m:
	aY = *I(p.Add(a, v(u(l0))+44))
	aZ = i(*B(p.Add(a, v(u(l0))+40)))
	if aZ != 1 {
		goto v
	}
	Z = 0
	*I(p.Add(a, v(u(l0))+36)) = Z
	*B(p.Add(a, v(u(l0))+40)) = b(Z)
	a0 = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, a0)
	a = m.M
v:
	F = 0
	*B(p.Add(a, v(u(l0))+40)) = b(F)
	*I(p.Add(a, v(u(l0))+36)) = F
	*I(p.Add(a, v(u(l0))+28)) = F
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aY
	P = l0 + 24
	goto l
n:
	P = 0
	goto l
p:
	Y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	if Y == 0 {
		goto m
	}
	goto n
q:
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 780, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto g
	}
	X = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	if X != 0 {
		goto n
	}
	goto m
e:
	aR = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if aS != 1 {
		goto w
	}
	W = 0
	*I(p.Add(a, v(u(c))+36)) = W
	*B(p.Add(a, v(u(c))+40)) = b(W)
	aT = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aT)
	a = m.M
w:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if A != 0 {
		goto x
	}
	ah = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ah)
	if ah != 0 {
		q = l0
		r = 0
		s = n
		t = w
		goto c
	}
	bj = *I(p.Add(a, v(u(l0))+44))
	bk = i(*B(p.Add(a, v(u(l0))+40)))
	if bk != 1 {
		goto y
	}
	ai = 0
	*I(p.Add(a, v(u(l0))+36)) = ai
	*B(p.Add(a, v(u(l0))+40)) = b(ai)
	bl = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bl)
	a = m.M
y:
	L = 0
	*B(p.Add(a, v(u(l0))+40)) = b(L)
	*I(p.Add(a, v(u(l0))+36)) = L
	*I(p.Add(a, v(u(l0))+28)) = L
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bj
	q = l0
	r = l0 + 24
	s = n
	t = w
	goto c
r:
	bb = *I(p.Add(a, v(u(c))+24))
	if bb != 0 {
		goto h
	}
	bc = i(*B(p.Add(a, v(u(l0))+216)))
	if bc != 0 {
		goto z
	}
	Fn10997(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	goto t
z:
	be = *I(p.Add(a, v(u(l0))+212))
	*I(p.Add(a, u(c))) = be
	Fn52178(m, 3548, 0, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	af = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(af)
	if af != 0 {
		q = l0
		r = 0
		s = n
		t = w
		goto c
	}
	bg = *I(p.Add(a, v(u(l0))+44))
	bh = i(*B(p.Add(a, v(u(l0))+40)))
	if bh != 1 {
		goto A
	}
	ag = 0
	*I(p.Add(a, v(u(l0))+36)) = ag
	*B(p.Add(a, v(u(l0))+40)) = b(ag)
	bi = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bi)
	a = m.M
A:
	K = 0
	*B(p.Add(a, v(u(l0))+40)) = b(K)
	*I(p.Add(a, v(u(l0))+36)) = K
	*I(p.Add(a, v(u(l0))+28)) = K
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bg
	q = l0
	r = l0 + 24
	s = n
	t = w
	goto c
x:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 8, 4)))
	bn = i(*B(p.Add(a, v(u(l0))+170)))
	if bn != 1 {
		goto B
	}
	f = 0
	d = m.T0[N].(func(*base.Module, i) i)(m, A)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto C
	}
	bp = *I(p.Add(a, v(u(c))+24))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 16, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, d)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto D
	}
	e = Fn9012(m, 20)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	*J(p.Add(a, v(u(e))+4)) = 0
	if bs != 0 {
		goto F
	}
	aj = 10842616
G:
	*I(p.Add(a, u(e))) = aj
	bv = 0
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bw
	z = bv
H:
	bx = *I(p.Add(a, u(d)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 44, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		g = e
		h = d
		k = f
		goto b
	}
	if u(bz) <= u(z) {
		goto I
	}
	ak = 0
	C = ak
	O = ak
J:
	bB = *I(p.Add(a, u(e)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 44, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		g = e
		h = d
		k = f
		goto b
	}
	if u(C) < u(bD) {
		goto K
	}
	if O&1 != 0 {
		goto L
	}
	bF = *I(p.Add(a, u(d)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 64, 4)))
	bH = m.T0[bG].(func(*base.Module, i, i) i)(m, d, z)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		g = e
		h = d
		k = f
		goto b
	}
	bJ = *I(p.Add(a, u(e)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 28, 4)))
	m.T0[bK].(func(*base.Module, i, i))(m, e, bH)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		g = e
		h = d
		k = f
		goto b
	}
L:
	z = z + 1
	goto H
o:
	b7 = *I(p.Add(a, v(u(c))+24))
	b8 = Fn36558(m, b7, o, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto M
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	m.T0[cb].(func(*base.Module, i))(m, o)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	q = o
	r = l1
	s = am
	t = o
	goto c
B:
	al = 0
	b3 = m.T0[N].(func(*base.Module, i) i)(m, A)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto N
	}
	b5 = Fn30440(m, b3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto O
	}
	o = b5
	am = N
	goto o
C:
	l = f
	goto d
D:
	D = d
	Q = f
	goto i
E:
	D = d
	Q = f
	goto i
F:
	aj = 10842696
	goto G
I:
	bY = *I(p.Add(a, u(d)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	m.T0[bZ].(func(*base.Module, i))(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn30440(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto P
	}
	o = b1
	am = d
	goto o
K:
	bM = *I(p.Add(a, u(e)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 64, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i) i)(m, e, C)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		g = e
		h = d
		k = f
		goto b
	}
	bQ = *I(p.Add(a, u(d)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 64, 4)))
	bS = m.T0[bR].(func(*base.Module, i, i) i)(m, d, z)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		g = e
		h = d
		k = f
		goto b
	}
	bU = 0
	*B(p.Add(a, v(u(c))+16)) = b(bU)
	bV = Fn29407(m, bp, bO, bS, 97468, c+16, c+47)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		g = e
		h = d
		k = f
		goto b
	}
	bX = i(*B(p.Add(a, v(u(c))+16)))
	C = C + 1
	O = O | bX
	goto J
P:
	l = 0
	goto d
N:
	l = al
	goto d
O:
	l = al
	goto d
M:
	l = o
	goto d
	goto a
}
func Fn18589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, N, aw, ax, ay, az, h, n, aA, aB, aC j
	var aD, b, B, aE, aF, aG, g, aH, O, P, Q, o, aI, R, C, aJ i
	var aK, c, aL, T, aM, aN, U, aO, aP, aQ, aR, aS, d, aT, aU, V i
	var aV, aW, aX, aY, aZ, a0, a1, a2, W, a3, a4, a5, a6, a7, a8, f i
	var a9, ba, bb, bc, q, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var X, bo, bp, Y, bq, br, bs, bt, bu, Z, bv, aa, l, D, bw, E i
	var ab, ac, ad, bx, r, by, ae, bz, af, s, bA, t, bB, w, bC, ag i
	var bD, ah, F, bE, bF, ai, bG, bH, bI, bJ, bK, aj, bL, bM, bN, bO i
	var bP, ak, bQ, bR, bS, bT, bU, G, bV, bW, bX, H, bY, al, am, bZ i
	var an, ao, b0, b1, b2, ap, b3, aq, b4, b5, b6, b7, ar, b8, b9, as i
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, at, cj, ck, cl, e, cm, cn i
	var co, cp, cq, cr, K, au, x, cs, ct, y, cu, cv, av, z, cw, cx i
	var A, cy i
	_, _, _, _, _, _, _, _, _, _ = aZ, a7, bw, by, bC, bI, bK, bS, ch, cq
	L = 0
	aD = m.G0
	b = aD - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = 0
	*J(p.Add(a, v(u(b))+108)) = L
	B = b + 100
	*I(p.Add(a, v(u(b))+96)) = B
	*J(p.Add(a, v(u(b))+100)) = L
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	aF = Fn46837(m, aE, l1, l2, b+108)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	if aF != 0 {
		K = 1
		goto f
	}
	g = 0
n:
	aH = *I(p.Add(a, v(u(b))+112))
	O = *I(p.Add(a, v(u(b))+108))
	P = (aH - O) >> 3
	Q = base.B2i32(u(g) < u(P))
	if u(P) <= u(g) {
		K = Q
		goto f
	}
	o = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(b))+48)) = o
	base.MemoryFill(m, b+52, i(0), i(40))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	*I(p.Add(a, v(u(b))+92)) = aI
	*I(p.Add(a, v(u(o))+184)) = b + 48
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = R
	N = 0
	*J(p.Add(a, v(u(b))+32)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = R
	*J(p.Add(a, v(u(b))+16)) = N
	C = g << 3
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(O+C)), 0, 8)))
	aJ = Fn46992(m, o, aw, b+120)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		q = 0
		goto g
	}
	if aJ != 0 {
		goto o
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	if c == 0 {
		goto h
	}
	aL = *I(p.Add(a, v(u(l0))+1028))
	T = 0
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+-148)), 0, 4)))
	U = c + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 48, 4)))
	ax = m.T0[aP].(func(*base.Module, i) j)(m, U)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		f = T
		goto c
	}
	aR = Fn46902(m, aL, ax, b+120)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		f = T
		goto c
	}
	if aR == 0 {
		goto p
	}
	at = 1
q:
	cj = *I(p.Add(a, u(c)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 8, 4)))
	m.T0[ck].(func(*base.Module, i))(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto d
	}
	e = at
b:
	cm = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < cm {
		goto r
	}
	cn = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, cn)
	a = m.M
r:
	co = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < co {
		goto s
	}
	cp = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, cp)
	a = m.M
s:
	cq = Fn46843(m, b+48)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto e
	}
	if e == 6 {
		goto t
	}
	if e != 0 {
		K = Q
		goto f
	}
t:
	g = g + 1
	goto n
e:
	cv = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = b + 96
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if z == 0 {
		goto u
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn18597(m, av, cw)
	a = m.M
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Fn18597(m, av, cx)
	a = m.M
	Fn9018(m, z, 24)
	a = m.M
u:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if A == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = A
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	Fn9018(m, A, cy-A)
	a = m.M
v:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
d:
	return 0
f:
	au = b + 96
	x = *I(p.Add(a, v(u(b))+100))
	if x == 0 {
		goto w
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn18597(m, au, cs)
	a = m.M
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Fn18597(m, au, ct)
	a = m.M
	Fn9018(m, x, 24)
	a = m.M
w:
	y = *I(p.Add(a, v(u(b))+108))
	if y == 0 {
		goto x
	}
	*I(p.Add(a, v(u(b))+112)) = y
	cu = *I(p.Add(a, v(u(b))+116))
	Fn9018(m, y, cu-y)
	a = m.M
x:
	m.G0 = b + 128
	return K
h:
	e = 6
	goto b
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = 0
	goto b
y:
	if ca != 0 {
		e = t
		goto b
	}
	goto j
a:
	cc = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < cd {
		goto z
	}
	ce = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, ce)
	a = m.M
z:
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < cf {
		goto A
	}
	cg = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, cg)
	a = m.M
A:
	ch = Fn46843(m, b+48)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto e
	}
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto e
B:
	bh = *I(p.Add(a, u(d)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
	m.T0[bi].(func(*base.Module, i))(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto k
	}
	bk = *I(p.Add(a, u(c)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 4)))
	m.T0[bl].(func(*base.Module, i))(m, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto k
	}
	if l3 == 0 {
		goto C
	}
	bn = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	bo = *I(p.Add(a, v(u(b))+16))
	bp = i(*S(p.Add(a, v(u(b))+27)))
	if bp < bn {
		goto D
	}
	Y = b + 16
E:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 112, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 32, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i) i)(m, X, l1, Y)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto h
	}
C:
	bu = *I(p.Add(a, v(u(b))+112))
	Z = *I(p.Add(a, v(u(b))+108))
	if u(g) < u((bu-Z)>>3) {
		goto F
	}
	Fn18594(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto i
o:
	e = 1
	goto b
g:
	bd = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if q == 0 {
		goto G
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 4)))
	m.T0[bf].(func(*base.Module, i))(m, q)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
G:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
c:
	a9 = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if f == 0 {
		goto H
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4)))
	m.T0[bb].(func(*base.Module, i))(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto d
	}
H:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	q = c
	goto g
p:
	d = *I(p.Add(a, v(u(b))+120))
	if d == 0 {
		at = 6
		goto q
	}
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	V = c + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, V)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		f = d
		goto c
	}
	aZ = Fn12400(m, b+32, aX)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		f = d
		goto c
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+-48)), 0, 4)))
	W = d + a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 20, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, W)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		f = d
		goto c
	}
	a7 = Fn12400(m, b+16, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		f = d
		goto c
	}
	goto B
k:
	goto d
D:
	Y = bo
	goto E
F:
	aa = *I(p.Add(a, v(u(b))+100))
	if aa == 0 {
		goto l
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(Z+C)), 0, 8)))
	l = aa
	D = B
I:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	bw = base.B2i32(v(n) < v(h))
	if v(n) < v(h) {
		goto J
	}
	E = l
K:
	if v(n) < v(h) {
		goto L
	}
	ab = 0
M:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l+ab)), 0, 4)))
	if ac != 0 {
		l = ac
		D = E
		goto I
	}
	if E == B {
		goto l
	}
	if v(n) < v(h) {
		goto N
	}
	ad = l
O:
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8)))
	if v(aA) <= v(h) {
		goto j
	}
l:
	bx = *I(p.Add(a, v(u(b))+16))
	r = i(*S(p.Add(a, v(u(b))+27)))
	by = base.B2i32(r < 0)
	if r < 0 {
		goto P
	}
	ae = b + 16
Q:
	bz = *I(p.Add(a, v(u(b))+20))
	if r < 0 {
		goto R
	}
	af = r
S:
	s = Fn52155(m, l4, ae, af)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	t = 1
	if s == 0 {
		e = t
		goto b
	}
	bB = *I(p.Add(a, v(u(b))+32))
	w = i(*S(p.Add(a, v(u(b))+43)))
	bC = base.B2i32(w < 0)
	if w < 0 {
		goto T
	}
	ag = b + 32
U:
	bD = *I(p.Add(a, v(u(b))+36))
	if w < 0 {
		goto V
	}
	ah = w
W:
	F = Fn52155(m, l4, ag, ah)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if F == 0 {
		e = t
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if bF != 2 {
		goto m
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 108, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 48, 4)))
	bI = m.T0[bH].(func(*base.Module, i, i) i)(m, ai, s)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	aj = *I(p.Add(a, k[0]))
	bL = *I(p.Add(a, k[1]))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 112, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 32, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i, i) i)(m, aj, bL, s)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto m
	}
	ak = *I(p.Add(a, k[0]))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 108, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 48, 4)))
	bS = m.T0[bR].(func(*base.Module, i, i) i)(m, ak, F)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
m:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	G = *I(p.Add(a, v(u(l4))+4))
	if u(bU-G) < 1200 {
		goto X
	}
	*I(p.Add(a, v(u(l4))+4)) = G + 1200
	H = G
Y:
	if H == 0 {
		e = t
		goto b
	}
	bY = *I(p.Add(a, v(u(b))+20))
	al = i(*S(p.Add(a, v(u(b))+27)))
	if al < 0 {
		goto Z
	}
	am = al
aa:
	bZ = *I(p.Add(a, v(u(b))+36))
	an = i(*S(p.Add(a, v(u(b))+43)))
	if an < 0 {
		goto ab
	}
	ao = an
ac:
	b0 = Fn18595(m, H, s, am, F, ao)
	a = m.M
	*I(p.Add(a, v(u(b))+12)) = b0
	Fn15138(m, l5, b+12)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, v(u(b))+112))
	ap = *I(p.Add(a, v(u(b))+108))
	if u(g) < u((b2-ap)>>3) {
		goto ad
	}
	Fn18594(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto i
J:
	E = D
	goto K
L:
	ab = 4
	goto M
N:
	ad = D
	goto O
P:
	ae = bx
	goto Q
R:
	af = bz
	goto S
T:
	ag = bB
	goto U
V:
	ah = bD
	goto W
X:
	bV = Fn52150(m, l4, 1200)
	a = m.M
	bW = m.ExcPending
	if bW == 0 {
		H = bV
		goto Y
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	am = bY
	goto aa
ab:
	ao = bZ
	goto ac
ad:
	aq = ap + C
	Fn18596(m, b+120, b+96, aq, aq)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, v(u(l0))+1028))
	b6 = *I(p.Add(a, v(u(b))+16))
	b7 = i(*S(p.Add(a, v(u(b))+27)))
	if b7 < 0 {
		goto ae
	}
	ar = b + 16
af:
	b8 = *I(p.Add(a, v(u(b))+32))
	b9 = i(*S(p.Add(a, v(u(b))+43)))
	if b9 < 0 {
		goto ag
	}
	as = b + 32
ah:
	ca = Fn46837(m, b5, ar, as, b+108)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto y
ae:
	ar = b6
	goto af
ag:
	as = b8
	goto ah
	goto d
}
func Fn19160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, d, r, ak, x, al, am, an, f, O, ao, P, Q, ap, aq, c i
	var y, ar, as, g, s, at, t, au, av, aw, ax, ay, az, aA, aB, R i
	var aC, aD, aE, aF, z, S, aG, aH, aI, aJ, aK, aL, aM, A, aN, aO i
	var l, T, U, aP, V, n, e, aQ, aR, aS, aT, W, X, aU, aV, C i
	var aW, aX, aY, aZ, a0, D, E, a1, Y, Z, a2, F, G, a3, H, a4 i
	var a5, a6, a7, aa, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ab, ac, k i
	var bx, by, bz, bA, bB, o, q, bC, bD, bE, bF, bG, ad, bH, bI, bJ i
	var bK, w, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, K, bV, bW, bX i
	var bY, ae, bZ, b0, b1, b2, b3, b4, b5, b6, b7, af, b8, b9, ca, cb i
	var L, ag, cc, N, cd, ce, cf, cg, ch, h i
	var ah, ci, cj, ck, cl, cm, ai, cn, co, cp j
	aj = m.G0
	d = aj - 16
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	x = *I(p.Add(a, v(u(r))+4))
	if u(ak-x) < 32 {
		goto o
	}
	*I(p.Add(a, v(u(r))+4)) = x + 32
	f = x
p:
	if f != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = 0
	h = 1
d:
	m.G0 = d + 16
	return h
o:
	al = Fn52150(m, r, 32)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		f = al
		goto p
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
q:
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = ah
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 4))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = l0
	*I(p.Add(a, u(f))) = 10115264
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = f
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if ao != 0 {
		goto r
	}
	P = 21426
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4))) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	ap = base.B2i32(Q == 0) | base.B2i32(Q == 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 191, 1))) = b(ap)
	aq = *I(p.Add(a, v(u(l1))+1024))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 76, 4)))
	y = 1
	ar = Fn19070(m, l0, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar != 0 {
		h = y
		goto d
	}
	g = l0 + 164
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if s == 0 {
		l = O
		goto h
	}
	if c != 0 {
		goto t
	}
	t = 0
u:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 103, 1))))
	if au != 0 {
		goto v
	}
	av = *I(p.Add(a, u(s)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 44, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i, i) i)(m, s, l1, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	if ax != 0 {
		goto w
	}
v:
	az = *I(p.Add(a, v(u(l0))+120))
	aA = Fn27419(m, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	R = *I(p.Add(a, u(g)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 532, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, R)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	z = *I(p.Add(a, u(g)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aA == aE {
		goto x
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 532, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aH
	Fn52178(m, 1241, 0, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
w:
	if c == 0 {
		h = y
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = t
	h = y
	goto d
r:
	P = 21406
	goto s
h:
	T = 1
	*B(p.Add(a, v(u(l0))+103)) = b(T)
	U = *I(p.Add(a, v(u(l1))+1024))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 1022, 1))))
	if aP&2 != 0 {
		h = 0
		goto d
	}
	V = *I(p.Add(a, v(u(l0))+120))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	if l == 0 {
		W = U
		X = T
		goto y
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 188, 4)))
	cl = m.T0[aR].(func(*base.Module, i) j)(m, l)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *I(p.Add(a, v(u(l1))+1024))
	W = aT
	X = base.B2i32(-1 < cl)
y:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 932, 4)))
	if aU == 0 {
		goto j
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9076, 4)))
	if aV != 2 {
		goto j
	}
	D = 1
k:
	E = 0
	a1 = *I(p.Add(a, v(u(l1))+1024))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 932, 4)))
	if Y == E {
		F = E
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	if Z == 0 {
		F = E
		goto l
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 400, 1))))
	F = i(u(a2&2) >> 1)
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	if G == 0 {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 100, 4)))
	if a3 != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 4)))
	if H == 0 {
		goto m
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 1))))
	if a4 != 0 {
		goto z
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 36, 4)))
	if a5 == 0 {
		goto a
	}
m:
	a6 = i(*B(p.Add(a, v(u(l1))+1393)))
	if a6&8 == 0 {
		goto a
	}
z:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 16, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba != 0 {
		goto a
	}
	bc = *I(p.Add(a, v(u(e))+156))
	if bc != 0 {
		goto a
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 596, 1))))
	if bd&1 != 0 {
		goto a
	}
	be = i(*B(p.Add(a, v(u(e))+496)))
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(e))+572))
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, v(u(e))+72))
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 396, 4)))
	switch bh + -1 {
	case 0:
		goto A
	case 1:
		goto i
	default:
	}
a:
	ab = 1
	ac = *I(p.Add(a, v(u(l0))+120))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 156, 4)))
	if bx != 0 {
		o = ab
		goto g
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 596, 1))))
	if by&1 != 0 {
		o = ab
		goto g
	}
	bz = i(*B(p.Add(a, v(u(k))+496)))
	if bz == 0 {
		goto B
	}
	o = 1
g:
	q = *I(p.Add(a, v(u(ac))+8))
	bC = i(*B(p.Add(a, v(u(l1))+1394)))
	if bC&64 != 0 {
		goto C
	}
	bD = *I(p.Add(a, v(u(l1))+1024))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 932, 4)))
	if bE == 0 {
		goto c
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9076, 4)))
	if bF != 2 {
		goto c
	}
C:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 524, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 16, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if bJ != 0 {
		goto c
	}
	w = *I(p.Add(a, u(g)))
	if o&base.B2i32(w == 0) != 0 {
		goto c
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 396, 4)))
	if bL != 2 {
		goto c
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 476, 4)))
	if bM == 0 {
		goto c
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 512, 4)))
	if bN == 0 {
		goto c
	}
	bO = *I(p.Add(a, v(u(q))+456))
	if bO == 0 {
		goto c
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 555, 1))))
	if bP&2 != 0 {
		goto c
	}
	if w == 0 {
		goto D
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 188, 4)))
	co = m.T0[bR].(func(*base.Module, i) j)(m, w)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if co < 0 {
		goto c
	}
D:
	bT = Fn19138(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if bT == 0 {
		goto c
	}
	K = *I(p.Add(a, u(g)))
	if K == 0 {
		goto n
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 116, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, K)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX != 15 {
		goto n
	}
	ae = *I(p.Add(a, u(g)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 532, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, ae)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if 1 < u(b1) {
		goto c
	}
n:
	b3 = *I(p.Add(a, v(u(l1))+1024))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 928, 1))))
	if b4 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 4)))
	Fn19161(m, b5, d+12)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+172)) = 3
	b7 = *I(p.Add(a, v(u(c))+476))
	*I(p.Add(a, v(u(l0))+176)) = b7
f:
	h = 0
	goto d
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4)))
	*I(p.Add(a, v(u(c))+476)) = 0
	t = at
	goto u
E:
	ck = *J(p.Add(a, v(u(l0))+136))
	*J(p.Add(a, v(u(l0))+136)) = ck | ci
	A = *I(p.Add(a, v(u(l0))+164))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 105, 1))))
	if aN != 1 {
		goto F
	}
	aO = 1
	*B(p.Add(a, v(u(l0))+105)) = b(aO)
F:
	if c == 0 {
		l = A
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = t
	l = A
	goto h
e:
	aM = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if c == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = t
G:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto b
x:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 188, 4)))
	ci = m.T0[aK].(func(*base.Module, i) j)(m, z)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	goto E
j:
	C = *I(p.Add(a, u(g)))
	if C == 0 {
		goto H
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 188, 4)))
	cm = m.T0[aX].(func(*base.Module, i) j)(m, C)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if cm != 0 {
		D = 0
		goto k
	}
H:
	aZ = *I(p.Add(a, v(u(l0))+120))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 56, 1))))
	D = base.B2i32(a0&1 == 0)
	goto k
i:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 476, 4)))
	if bl != 1 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 512, 4)))
	if bm == 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(e))+456))
	if bn == 0 {
		goto a
	}
	bo = *I(p.Add(a, v(u(n))+456))
	if bo == 0 {
		goto a
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 552, 8)))
	cn = *J(p.Add(a, v(u(e))+552))
	if (ai|cn)&2 != 0 {
		goto a
	}
	if X^1|base.I32_wrap_i64(j(v(ai&33554432)>>25)) != 0 {
		goto a
	}
	bp = Fn19138(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp == 0 {
		goto a
	}
	br = i(*B(p.Add(a, v(u(l0))+189)))
	if D&br != 0 {
		goto a
	}
	bs = Fn26573(m, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+172)) = 2
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4)))
	*I(p.Add(a, v(u(l0))+180)) = bu
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0
	bv = *I(p.Add(a, v(u(c))+512))
	Fn19161(m, bv, d+8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto f
A:
	bi = *I(p.Add(a, v(u(l1))+1024))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 97, 1))))
	if bj != 1 {
		goto i
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9076, 4)))
	if (base.B2i32(bk != 2)|F)&1 != 0 {
		goto a
	}
	goto i
B:
	bA = *I(p.Add(a, v(u(k))+572))
	if bA != 0 {
		o = 1
		goto g
	}
	bB = *I(p.Add(a, v(u(k))+72))
	o = base.B2i32(bB != 0)
	goto g
c:
	af = 1
	b8 = *I(p.Add(a, u(l0)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 692, 4)))
	ca = m.T0[b9].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if ca != 0 {
		h = af
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if L == l0 {
		goto f
	}
	cp = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 8))) = cp
	ag = 64
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+ag)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L+ag)), 0, 1))) = b(cc)
	N = *I(p.Add(a, u(l2)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 103, 1))))
	if cd != 0 {
		goto f
	}
	ce = *I(p.Add(a, u(N)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 44, 4)))
	cg = m.T0[cf].(func(*base.Module, i, i, i) i)(m, N, l1, l2)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cg != 0 {
		h = af
		goto d
	}
	goto f
	goto f
}
func Fn22556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 float64, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var W, X, aF, c, Y, Z, aG, aH, aa, ab, l, ac, n, s, aI, ad i
	var ae, aJ, aK, af, aL, g, aM, aN, aO, aP, aQ, aR, aS, o, aT, ag i
	var aU, aV, aW, aX, ah, aY, aZ, E, a0, ai, F, a1, a2, a3, a4, a5 i
	var a6, a7, aj, a8, G, a9, ak, ba, bb, bc, bd, be, al, bf, bg, bh i
	var K, bi, bj, bk, bl, bm, bn, am, bo, bp, bq, br, bs, an, bt, ao i
	var ap, aq, bu, q, bv, bw, bx, ar, by, bz, bA, bB, bC, bD, as, bE i
	var t, bF, L, bG, bH, bI, f, bJ, bK, bL, at, N, r, bM, bN, bO i
	var bP, bQ, bR, au, w, bS, O, bT, bU, bV, e, x, bW, bX, bY, bZ i
	var av, aw i
	var y, z, b0, b1, b2, b3, b4, b5, ax, b6, ay, P, Q, az, aA, b7 d
	var b8, b9, ca, aB, cb, R d
	var A, cc, cd, ce, T, aC, cf, aD, C, aE, U, V j
	_, _, _, _, _ = a3, a6, bA, bK, bQ
	W = l6
	X = 0
	aF = m.G0
	c = aF - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	aw = l0 + i(k[2])
	Y = l0 + 6936
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if Z == X {
		goto e
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aG == 0 {
		goto e
	}
	Fn20658(m, c+48, Y, 0, 131477, 128)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	l = l8
	ac = aa
	y = d(0)
	n = aa
	s = ab
	z = d(1)
	A = 0
j:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	ad = ac + aI<<2
	if n == ad {
		az = y
		aA = z
		aC = A
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if ae == 0 {
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if aJ == 0 {
		goto b
	}
	Fn20658(m, c+32, Y, 1, 0, 128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	af = *I(p.Add(a, u(aw)))
	if af == 0 {
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aL == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	switch aM + -12 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	default:
	}
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 124, 1))))
	if aT&1 == 0 {
		E = o
		ax = l5
		goto q
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aU = *I(p.Add(a, v(u(o))+116))
	b0 = *D(p.Add(a, v(u(o))+56))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 84, 4)))
	m.T0[aW].(func(*base.Module, i, i, i, d, d))(m, c, ag, aU, d(1), b0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	b1 = *D(p.Add(a, u(c)))
	b2 = *D(p.Add(a, v(u(c))+8))
	b3 = *D(p.Add(a, v(u(c))+16))
	ah = *I(p.Add(a, u(l)))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 56, 8)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1812, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	E = ah
	ax = base.F64_add(base.F64_add(base.F64_add(b1, b2), b3), base.F64_mul(b4, b5))
q:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ai = 0
	F = Fn22619(m, l0, l1, l2, l3, a0, ax, ai, ai)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = F
	if F != 0 {
		G = F
		goto r
	}
	aj = 0
	a8 = i(*B(p.Add(a, v(u(o))+124)))
	if a8&1 == aj {
		ak = aj
		P = y
		Q = z
		T = A
		goto s
	}
	*I(p.Add(a, u(s))) = E
	G = E
r:
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 64, 8)))
	ay = *D(p.Add(a, v(u(G))+56))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(a9)), 96, 8)))
	ak = 1
	P = base.F64_add(y, b6)
	Q = base.F64_mul(z, base.F64_div(ay, base.F64_convert_i64_u(ce)))
	T = base.I64_trunc_sat_f64_u(base.F64_add(ay, base.F64_convert_i64_u(A)))
s:
	ba = i(*B(p.Add(a, v(u(c))+32)))
	if ba&1 == 0 {
		goto t
	}
	bb = *I(p.Add(a, v(u(c))+36))
	bc = *I(p.Add(a, v(u(c))+40))
	bd = i(*B(p.Add(a, v(u(c))+34)))
	be = i(*B(p.Add(a, v(u(c))+33)))
	if be != 0 {
		goto u
	}
	al = 2
v:
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 10214465, 1))))
	Fn20663(m, bb, bc, bd, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto w
	}
t:
	if ak == 0 {
		az = P
		aA = Q
		aC = T
		goto f
	}
	K = 4
	bi = *I(p.Add(a, v(u(l4))+4))
	l = l + K
	ac = bi
	y = P
	n = n + K
	s = s + K
	z = Q
	A = T
	goto j
a:
	return 0
f:
	bj = i(*B(p.Add(a, v(u(c))+48)))
	if bj&1 == 0 {
		goto x
	}
	bk = *I(p.Add(a, v(u(c))+52))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	bm = i(*B(p.Add(a, v(u(c))+50)))
	bn = i(*B(p.Add(a, v(u(c))+49)))
	if bn != 0 {
		goto y
	}
	am = 2
z:
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 10214465, 1))))
	Fn20663(m, bk, bl, bm, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto A
	}
x:
	if n != ad {
		goto g
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 96, 8)))
	aD = aC - base.I64_trunc_sat_f64_u(base.F64_mul(aA, base.F64_convert_i64_u(cf)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 300, 4)))
	if an != 0 {
		goto B
	}
	ao = 0
C:
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = C
	ap = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = C
	aq = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = C
	*J(p.Add(a, u(c))) = C
	Fn14800(m, l2, aD, ao, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	b7 = *D(p.Add(a, u(c)))
	b8 = *D(p.Add(a, u(aq)))
	b9 = *D(p.Add(a, u(ap)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	ca = Fn11974(m, base.F64_convert_i32_u(q))
	a = m.M
	aB = base.F64_convert_i64_u(aD)
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1812, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 4)))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(bw)), 8, 8)))
	R = base.F64_add(base.F64_add(az, base.F64_add(base.F64_add(b7, b8), b9)), base.F64_mul(base.F64_mul(ca, aB), cb))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 1))))
	if bx != 1 {
		goto h
	}
	ar = Fn20668(m, l9, 61567, R)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	if bz != 1 {
		goto h
	}
	bA = Fn20667(m, ar, 122507, base.I64_extend_i32_u(q))
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
h:
	if W != 0 {
		goto D
	}
	if base.F64_lt(R, l5) == 0 {
		goto g
	}
D:
	bC = i(*B(p.Add(a, u(l9))))
	if bC != 1 {
		goto E
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 4, 4)))
	as = 0
	Fn20661(m, bD, 293540, 369366, 4, as, as)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
E:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	L = *I(p.Add(a, v(u(t))+4))
	if u(bF-L) < 16 {
		goto F
	}
	*I(p.Add(a, v(u(t))+4)) = L + 16
	f = L
G:
	if f == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	*J(p.Add(a, v(u(f))+4)) = 0
	bJ = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, u(f))) = bJ
H:
	bK = Fn22496(m, f, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if q == 0 {
		goto I
	}
	at = q << 2
	N = ab
J:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(c))) = r
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	switch bM + -12 {
	case 0:
		goto K
	default:
	case 2:
		goto L
	}
i:
	bQ = Fn22493(m, f, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	au = at + -4
	if au != 0 {
		at = au
		N = N + 4
		goto J
	}
I:
	w = *I(p.Add(a, v(u(l1))+16))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	O = *I(p.Add(a, v(u(w))+4))
	if u(bS-O) < 136 {
		goto M
	}
	*I(p.Add(a, v(u(w))+4)) = O + 136
	e = O
N:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4))) = x
	bW = 15
	*H(p.Add(a, u(e))) = h(bW)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4))) = x
	aE = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = aE
	U = 0
	*J(p.Add(a, v(u(e))+80)) = U
	*J(p.Add(a, v(u(e))+72)) = aE
	*I(p.Add(a, v(u(e))+48)) = x
	*J(p.Add(a, v(u(e))+40)) = U
	V = 1
	*J(p.Add(a, v(u(e))+32)) = V
	*J(p.Add(a, v(u(e))+24)) = V
	*J(p.Add(a, v(u(e))+16)) = -4616189618054758400
	*J(p.Add(a, v(u(e))+4)) = U
	bX = 255
	*B(p.Add(a, v(u(e))+3)) = b(bX)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = V
	*D(p.Add(a, v(u(e))+64)) = R
	*H(p.Add(a, base.MemoryEA(m, v(u(e+108)), 0, 2))) = h(x)
	bY = i(*B(p.Add(a, v(u(e))+2)))
	bZ = bY & 252
	*B(p.Add(a, v(u(e))+2)) = b(bZ)
	*B(p.Add(a, v(u(e))+104)) = b(W)
	*I(p.Add(a, v(u(e))+100)) = f
	*I(p.Add(a, v(u(e))+96)) = l2
	*D(p.Add(a, v(u(e))+56)) = aB
	av = e
O:
	m.G0 = c + 64
	return av
d:
	a5 = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn10058(m, c+48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
c:
	a2 = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = Fn10058(m, c+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto d
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto d
p:
	Fn22481(m, l0, g, l1, c+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	goto b
o:
	Fn22537(m, l0, g, l1, c+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	goto b
n:
	Fn22609(m, l0, g, l1, c+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	goto b
m:
	Fn22608(m, l0, g, l1, c+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	goto b
l:
	Fn22479(m, l0, g, l1, c+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	goto b
k:
	Fn22530(m, l0, g, l1, c+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	goto b
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = 3
	goto v
A:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	am = 3
	goto z
g:
	av = 0
	goto O
B:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 68, 4)))
	ao = base.B2i32(bt != 1)
	goto C
F:
	bG = Fn52150(m, t, 16)
	a = m.M
	bH = m.ExcPending
	if bH == 0 {
		f = bG
		goto G
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bP = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 109, 2))) = h(bP)
	goto i
K:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 124, 1))))
	bO = bN | 2
	*B(p.Add(a, v(u(r))+124)) = b(bO)
	goto i
M:
	bT = Fn52150(m, w, 136)
	a = m.M
	bU = m.ExcPending
	if bU == 0 {
		e = bT
		goto N
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn22687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, aN, c, aa, aO, aP, d, aQ, ab, aR, G, aS, ac, ad, aT, aU i
	var K, aV, ae, af, aW, aX, aY, ag, ah, aZ, ai, a0, a1, t, a2, aj i
	var a3, ak, a4, a5, al, am, an, L, a6, a7, ao, a8, a9, ba, bb, ap i
	var bc, bd, N, be, O, bf, bg, P, bh, aq, Q, ar, n, w, bi, e i
	var as, x, g, y, bj, z, bk, A, at, bl, bm, R, T, bn, bo, C i
	var V, au, bp, D, av, bq, aw, br, ax, o, ay, bs, bt, bu, bv, bw i
	var bx, by, bz, bA, bB, bC, W, bD, az, aA, aB, bE, aC, E, bF, bG i
	var bH, q, bI, F, bJ, l, bK, r, aD, aE, aF, bL, bM, bN, bO, bP i
	var bQ, bR, aG, bS, X, bT, s, bU, Y, Z, bV, bW, aH, aI, aJ, bX i
	var bY, bZ, f, b0, aK, b1 i
	var aL, b2, b3, b4, b5, b6, b7 j
	_, _, _, _, _, _ = a2, bc, bi, bu, bI, bU
	aM = 0
	aN = m.G0
	c = aN - 816
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(aM)
	aa = 766
	*I(p.Add(a, v(u(c))+24)) = aa
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = aa
	*I(p.Add(a, v(u(c))+12)) = c + 34
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 144, 4)))
	d = m.T0[aP].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if d == 0 {
		f = 1
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ab != 0 {
		goto g
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < aR {
		goto h
	}
	G = 0
	aS = *I(p.Add(a, u(l1)))
	*H(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 2))) = h(G)
	*I(p.Add(a, v(u(l1))+4)) = G
	f = G
b:
	b0 = i(*B(p.Add(a, v(u(c))+28)))
	if b0 != 1 {
		goto i
	}
	aK = 0
	*I(p.Add(a, v(u(c))+24)) = aK
	*B(p.Add(a, v(u(c))+28)) = b(aK)
	b1 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, b1)
	a = m.M
i:
	m.G0 = c + 816
	return f
c:
	bU = base.B2i32(E < 0)
	if E < 0 {
		goto j
	}
	Y = E
k:
	Z = l + g
	bV = i(*S(p.Add(a, v(u(l1))+11)))
	if -1 < bV {
		goto l
	}
	*I(p.Add(a, v(u(l1))+4)) = Z
m:
	aH = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(s+Z<<1)), 0, 2))) = h(aH)
	if Y == aH {
		goto d
	}
	aI = Y << 1
	if aI == 0 {
		goto d
	}
	if E < 0 {
		goto n
	}
	aJ = c + 800
o:
	base.MemoryCopy(m, s+x, aJ, aI)
d:
	bX = i(*S(p.Add(a, v(u(c))+811)))
	if -1 < bX {
		goto p
	}
	bY = *I(p.Add(a, v(u(c))+800))
	bZ = *I(p.Add(a, v(u(c))+808))
	Fn9018(m, bY, bZ<<1)
	a = m.M
p:
	f = 0
	goto b
q:
	*I(p.Add(a, v(u(l1))+4)) = aF
	bT = *I(p.Add(a, u(l1)))
	s = bT
	goto c
h:
	X = 0
	*B(p.Add(a, v(u(l1))+11)) = b(X)
	*H(p.Add(a, u(l1))) = h(X)
	f = X
	goto b
a:
	bQ = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bR != 1 {
		goto r
	}
	aG = 0
	*I(p.Add(a, v(u(c))+24)) = aG
	*B(p.Add(a, v(u(c))+28)) = b(aG)
	bS = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bS)
	a = m.M
r:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	return 0
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	ad = *I(p.Add(a, u(d)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 108, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 4)))
	K = m.T0[aU].(func(*base.Module, i, i, i, i) i)(m, ac, ad, ad+ab, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(d))+4))
	if u(K) < u(ae) {
		goto s
	}
	af = 0
	Fn52178(m, 3686, af, af)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < aX {
		goto t
	}
	aY = *I(p.Add(a, u(l1)))
	ag = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))) = h(ag)
	*I(p.Add(a, v(u(l1))+4)) = ag
	f = 1
	goto b
s:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17902004, 4)))
	if aZ == ai {
		goto u
	}
	aL = base.I64_extend_i32_u(ae) - base.I64_extend_i32_u(K)
	b2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(ai)), 88, 4))))
	b3 = base.I64_div_s(aL*b2, j(2))
	Fn22667(m, l1, base.I32_wrap_i64(b3), 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	a2 = base.B2i32(t < 0)
	if t < 0 {
		goto v
	}
	aj = l1
w:
	a3 = *I(p.Add(a, v(u(l1))+4))
	if t < 0 {
		goto x
	}
	ak = t
y:
	a4 = *I(p.Add(a, k[3]))
	a5 = *I(p.Add(a, u(d)))
	al = a5 + K
	am = base.I32_wrap_i64(aL)
	an = *I(p.Add(a, v(u(d))+8))
	if an == 15060140 {
		goto z
	}
	L = an
A:
	a6 = Fn65624(m, aj, ak<<1, a4, al, am, L, c+800)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 800, 4)))
	if ao == 0 {
		goto B
	}
	a8 = *I(p.Add(a, k[3]))
	Fn11991(m, a8, al, am, L)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
C:
	f = base.B2i32(ao != 0)
	goto b
t:
	ah = 0
	*B(p.Add(a, v(u(l1))+11)) = b(ah)
	*H(p.Add(a, u(l1))) = h(ah)
	f = 1
	goto b
u:
	bb = i(*B(p.Add(a, u(d))))
	if bb&1 != 0 {
		goto D
	}
	N = d
E:
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < be {
		goto F
	}
	O = 0
	bf = *I(p.Add(a, u(l1)))
	*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 2))) = h(O)
	*I(p.Add(a, v(u(l1))+4)) = O
	bg = i(*B(p.Add(a, v(u(l1))+11)))
	aq = O
	Q = bg
G:
	ar = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if n == ar {
		f = ar
		goto b
	}
	w = base.I32_extend8_s(Q)
	bi = base.B2i32(w < 0)
	if w < 0 {
		goto H
	}
	e = Q & 255
I:
	as = 1
	x = e << (uint(as) % 32)
	g = n >> (uint(as) % 32)
	y = *I(p.Add(a, u(N)))
	bj = *I(p.Add(a, u(l1)))
	if w < 0 {
		goto J
	}
	z = l1
K:
	if u(y) < u(z) {
		goto L
	}
	if u(y) < u(z+x+2) {
		goto M
	}
L:
	bk = *I(p.Add(a, v(u(l1))+8))
	if w < 0 {
		goto N
	}
	A = 4
O:
	if u(g) <= u(A-e) {
		R = z
		goto P
	}
	at = e + g
	Fn22678(m, l1, A, at-A, e, e, 0, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = at
	bm = *I(p.Add(a, u(l1)))
	R = bm
P:
	T = e + g
	bn = i(*S(p.Add(a, v(u(l1))+11)))
	if -1 < bn {
		goto Q
	}
	*I(p.Add(a, v(u(l1))+4)) = T
R:
	C = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(R+T<<1)), 0, 2))) = h(C)
	if n == C {
		f = C
		goto b
	}
	base.MemoryCopy(m, R+x, y, n)
	f = C
	goto b
v:
	aj = a1
	goto w
x:
	ak = a3
	goto y
z:
	L = 15078284
	goto A
B:
	Fn22667(m, l1, i(u(a6)>>1), 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto C
D:
	ap = c + 12
	bc = Fn28758(m, ap, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	N = ap
	goto E
F:
	P = 0
	*B(p.Add(a, v(u(l1))+11)) = b(P)
	*H(p.Add(a, u(l1))) = h(P)
	bh = *I(p.Add(a, v(u(l1))+4))
	aq = bh
	Q = P
	goto G
H:
	e = aq
	goto I
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+808)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 800, 8))) = 0
	V = y
	au = n
S:
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 811, 1))))
	if D < 0 {
		goto T
	}
	av = 4
	if D == av {
		o = av
		goto e
	}
	bq = (D + 1) & 127
	*B(p.Add(a, v(u(c))+811)) = b(bq)
	az = D
	aA = c + 800
U:
	aB = aA + az<<1
	bE = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 2, 2))) = h(bE)
	*H(p.Add(a, u(aB))) = h(bp)
	aC = au + -2
	if aC != 0 {
		V = V + 2
		au = aC
		goto S
	}
	E = i(*S(p.Add(a, v(u(c))+811)))
	bF = *I(p.Add(a, v(u(c))+800))
	bG = *I(p.Add(a, v(u(c))+804))
	bH = *I(p.Add(a, v(u(l1))+8))
	q = i(*S(p.Add(a, v(u(l1))+11)))
	bI = base.B2i32(q < 0)
	if q < 0 {
		goto V
	}
	F = 4
W:
	bJ = *I(p.Add(a, v(u(l1))+4))
	if q < 0 {
		goto X
	}
	l = q
Y:
	if u(F-l) < u(g) {
		goto Z
	}
	bK = *I(p.Add(a, u(l1)))
	if q < 0 {
		goto aa
	}
	r = l1
ab:
	if l == e {
		s = r
		goto c
	}
	aD = (l - e) << 1
	if aD == 0 {
		s = r
		goto c
	}
	aE = r + x
	base.MemoryCopy(m, aE+n, aE, aD)
	s = r
	goto c
J:
	z = bj
	goto K
N:
	A = bk&2147483647 + -1
	goto O
Q:
	bo = T & 127
	*B(p.Add(a, v(u(l1))+11)) = b(bo)
	goto R
f:
	*I(p.Add(a, v(u(c))+804)) = W + 1
	bD = *I(p.Add(a, v(u(c))+800))
	az = W
	aA = bD
	goto U
e:
	ay = 0
	Fn22678(m, c+800, o, 1, o, o, ay, ay)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto ac
	}
	W = o
	goto f
T:
	aw = *I(p.Add(a, v(u(c))+804))
	br = *I(p.Add(a, v(u(c))+808))
	ax = br&2147483647 + -1
	if aw != ax {
		W = aw
		goto f
	}
	o = ax
	goto e
ac:
	bt = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	if bt != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	bu = Fn9042(m, i(b4))
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 811, 1))))
	if -1 < bw {
		goto ad
	}
	bx = *I(p.Add(a, v(u(c))+800))
	by = *I(p.Add(a, v(u(c))+808))
	Fn9018(m, bx, by<<1)
	a = m.M
ad:
	Fn9045(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bA = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		{
			m.ExcTag = u(bA)
			m.ExcVals[0] = v(b5)
			m.ExcPending = 1
		}
		goto a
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
Z:
	aF = l + g
	Fn22678(m, l1, F, aF-F, l, e, 0, g)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto af
	}
	goto q
V:
	F = bH&2147483647 + -1
	goto W
X:
	l = bJ
	goto Y
aa:
	r = bK
	goto ab
af:
	bM = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 811, 1))))
	if -1 < bN {
		goto ag
	}
	bO = *I(p.Add(a, v(u(c))+800))
	bP = *I(p.Add(a, v(u(c))+808))
	Fn9018(m, bO, bP<<1)
	a = m.M
ag:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
j:
	Y = bG
	goto k
l:
	bW = Z & 127
	*B(p.Add(a, v(u(l1))+11)) = b(bW)
	goto m
n:
	aJ = bF
	goto o
}
func Fn23268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, aF, aG, O, aH, aI, aJ j
	var aK, c, g, P, h, aL, aM, aN, aO, aP, Q, e, aQ, l, aR, R i
	var t, aS, aT, o, aU, q, w, S, aV, T, aW, V, aX, aY, W, X i
	var Y, aZ, x, y, Z, a0, D, aa, E, F, a1, ab, ac, a2, ad, a3 i
	var ae, G, f, af, a4, ag, a5, a6, a7, a8, d, a9, ba, bb, bc, n i
	var bd, ah, be, bf, bg, bh, bi, ai, H, bj, bk, bl, bm, aj, bn, ak i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, al, bB, bC i
	var bD, bE, bF, am, bG, bH, bI, bJ, an, bK, bL, ao, r, s, bM, ap i
	var bN, aq, ar, bO, z, bP, as, bQ, at, K, bR, bS, bT, au, bU, A i
	var bV, av, bW, aw, bX, bY, C, bZ, ax, b0, b1, b2, b3, b4, ay, b5 i
	var b6, b7, b8, L, b9, az, ca, cb, aA, aB, cc, aC, aD, aE i
	_, _, _, _, _ = aQ, aU, bP, b1, b2
	N = 0
	aK = m.G0
	c = aK - 736
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+680)), 0, 4))) = 0
	g = c + 672
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 664, 8))) = N
	P = l1 + 8
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if h == 0 {
		goto l
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 600, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, h)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN == 0 {
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 132, 4)))
	if aP == 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 676, 4)))
	e = *I(p.Add(a, v(u(c))+668))
	aQ = base.B2i32(e < 0)
	if e < 0 {
		goto m
	}
	l = e
n:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 680, 4)))
	if -1 < e {
		goto o
	}
	R = aR
p:
	if l != R {
		goto g
	}
	if l < 1 {
		goto g
	}
	t = Fn52206(m, l<<3, 16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if t == 0 {
		goto c
	}
	aT = *I(p.Add(a, v(u(c))+676))
	o = *I(p.Add(a, v(u(c))+668))
	aU = base.B2i32(o < 0)
	if o < 0 {
		goto q
	}
	q = o
r:
	if q == 0 {
		goto s
	}
	w = 0
	S = q
t:
	aV = *I(p.Add(a, v(u(c))+672))
	if o < 0 {
		goto u
	}
	T = g
v:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(T+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 4))) = aW
	V = S + -1
	if V != 0 {
		w = w + 4
		S = V
		goto t
	}
s:
	if -1 < o {
		goto w
	}
	aX = *I(p.Add(a, v(u(c))+672))
	Fn9058(m, aX)
	a = m.M
w:
	*I(p.Add(a, v(u(c))+680)) = l << 1
	*I(p.Add(a, v(u(c))+668)) = -1
	*I(p.Add(a, v(u(c))+672)) = t
	aC = q
	aD = t + q<<2
x:
	*I(p.Add(a, v(u(c))+676)) = aC + 1
	aE = aD
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = h
c:
	P = h + 20
	goto k
h:
	if -1 < aB {
		goto z
	}
	cc = *I(p.Add(a, v(u(c))+672))
	Fn9058(m, cc)
	a = m.M
z:
	m.G0 = c + 736
	return aA
d:
	b9 = i(*B(p.Add(a, v(u(c))+140)))
	if b9 != 1 {
		goto A
	}
	az = 0
	*I(p.Add(a, v(u(c))+136)) = az
	*B(p.Add(a, v(u(c))+140)) = b(az)
	ca = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, ca)
	a = m.M
A:
	cb = *I(p.Add(a, v(u(c))+668))
	aA = L
	aB = cb
	goto h
i:
	L = 1
	goto d
b:
	b6 = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 668, 4)))
	if -1 < b7 {
		goto B
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 672, 4)))
	Fn9058(m, b8)
	a = m.M
B:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	return 0
l:
	Y = 0
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 676, 4)))
	x = *I(p.Add(a, v(u(c))+668))
	if x < Y {
		goto C
	}
	y = x
D:
	if y == 0 {
		aA = Y
		aB = x
		goto h
	}
	Z = 0
	a0 = *I(p.Add(a, v(u(c))+672))
	if x < Z {
		goto E
	}
	D = g
F:
	aa = 1
	Fn23269(m, D, D+y<<2, 62-base.I32_clz(y)<<(uint(aa)%32), aa)
	a = m.M
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6352, 4))) = E
	*B(p.Add(a, v(u(c))+140)) = b(E)
	*I(p.Add(a, v(u(c))+136)) = 512
	*I(p.Add(a, v(u(c))+132)) = 15060140
	*I(p.Add(a, v(u(c))+128)) = E
	F = *I(p.Add(a, v(u(c))+668))
	a1 = *I(p.Add(a, v(u(c))+676))
	*I(p.Add(a, v(u(c))+124)) = c + 144
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if F < 0 {
		goto G
	}
	ac = F
H:
	if ac == 0 {
		K = Z
		goto I
	}
	a2 = *I(p.Add(a, v(u(c))+672))
	if F < 0 {
		goto J
	}
	ad = g
K:
	a3 = m.G1
	ae = 0
	G = ae
	f = ad
	af = ae
L:
	a4 = 0
	*B(p.Add(a, v(u(c))+28)) = b(a4)
	ag = 80
	*I(p.Add(a, v(u(c))+24)) = ag
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = ag
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 132, 4)))
	*I(p.Add(a, v(u(c))+12)) = c + 32
	a7 = Fn28764(m, c+124, ab+G, a6-G)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = *I(p.Add(a, u(f)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 4)))
	bb = *I(p.Add(a, u(d)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 520, 4)))
	n = m.T0[bc].(func(*base.Module, i) i)(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ah = 1
	*B(p.Add(a, v(u(d))+103)) = b(ah)
	be = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	*I(p.Add(a, v(u(d))+80)) = be
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 1))))
	*B(p.Add(a, v(u(d))+104)) = b(bf)
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 107, 1))))
	*B(p.Add(a, v(u(d))+107)) = b(bg)
	bh = *I(p.Add(a, v(u(n))+44))
	*I(p.Add(a, v(u(d))+44)) = bh
	aF = *J(p.Add(a, v(u(n))+48))
	*J(p.Add(a, v(u(d))+48)) = aF
	bi = i(*B(p.Add(a, v(u(n))+98)))
	*B(p.Add(a, v(u(d))+98)) = b(bi)
	ai = 5
	if (af|a7)&ah != 0 {
		goto j
	}
	H = *I(p.Add(a, u(f)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 128, 1))))
	if bj != 1 {
		goto M
	}
	bk = *I(p.Add(a, u(H)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 132, 4)))
	aG = m.T0[bl].(func(*base.Module, i) j)(m, H)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aj = Fn28765(m, c+124, aG)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if aj != 0 {
		goto N
	}
	ak = 7
O:
	r = ak
	s = aj
e:
	bM = i(*B(p.Add(a, v(u(c))+28)))
	if bM != 1 {
		goto P
	}
	ap = 0
	*I(p.Add(a, v(u(c))+24)) = ap
	*B(p.Add(a, v(u(c))+28)) = b(ap)
	bN = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bN)
	a = m.M
P:
	aq = ba + a9
	if r == 7 {
		goto Q
	}
	if r != 0 {
		goto R
	}
Q:
	ar = f + 4
	bO = *I(p.Add(a, v(u(c))+672))
	z = *I(p.Add(a, v(u(c))+668))
	bP = base.B2i32(z < 0)
	if z < 0 {
		goto S
	}
	as = g
T:
	bQ = *I(p.Add(a, v(u(c))+676))
	if z < 0 {
		goto U
	}
	at = z
V:
	if ar != as+at<<2 {
		G = aq
		f = ar
		af = s
		goto L
	}
R:
	if s != 0 {
		goto i
	}
	K = aq
I:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	bS = Fn28764(m, c+124, ab+K, bR-K)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto f
	}
	if bS != 0 {
		goto i
	}
	au = 1
	bU = *I(p.Add(a, v(u(c))+128))
	A = Fn13858(m, l0+4, bU+au)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto f
	}
	if A == 0 {
		L = au
		goto d
	}
	av = *I(p.Add(a, v(u(c))+128))
	if av == 0 {
		goto W
	}
	bW = *I(p.Add(a, v(u(c))+124))
	base.MemoryCopy(m, A, bW, av)
W:
	aw = 0
	bX = *I(p.Add(a, v(u(c))+128))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+bX)), 0, 1))) = b(aw)
	bY = *I(p.Add(a, v(u(c))+128))
	C = l0 + 3156
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if bZ&15 != 0 {
		goto X
	}
	ax = 0
	b0 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4))), base.Ui32(ax), base.Ui32(i(10))))
	if b0 == ax {
		goto Y
	}
X:
	b1 = Fn9547(m, C, 0)
	a = m.M
Y:
	*I(p.Add(a, v(u(l0))+1036)) = bY
	*I(p.Add(a, v(u(l0))+1032)) = A
	b2 = Fn9550(m, C)
	a = m.M
	L = aw
	goto d
g:
	aY = *I(p.Add(a, v(u(c))+672))
	if e < 0 {
		goto Z
	}
	W = g
aa:
	X = W + l<<2
	if e < 0 {
		aC = Q
		aD = X
		goto x
	}
	*I(p.Add(a, v(u(c))+668)) = e + 1
	aE = X
	goto y
m:
	l = Q
	goto n
o:
	R = 16
	goto p
q:
	q = aT
	goto r
u:
	T = aV
	goto v
Z:
	W = aY
	goto aa
C:
	y = aZ
	goto D
E:
	D = a0
	goto F
f:
	b3 = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))))
	if b4 != 1 {
		goto ab
	}
	ay = 0
	*I(p.Add(a, v(u(c))+136)) = ay
	*B(p.Add(a, v(u(c))+140)) = b(ay)
	b5 = *I(p.Add(a, v(u(c))+124))
	Fn9058(m, b5)
	a = m.M
	*J(p.Add(a, v(u(c))+124)) = 0
ab:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto b
G:
	ac = a1
	goto H
J:
	ad = a2
	goto K
j:
	r = ai
	s = 1
	goto e
ac:
	if am|bG != 0 {
		r = ai
		s = 1
		goto e
	}
	bL = *I(p.Add(a, v(u(l0))+v(k[4])))
	*I(p.Add(a, v(u(l0))+v(k[4]))) = bL + 1
	ao = 0
	r = ao
	s = ao
	goto e
a:
	bI = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bJ != 1 {
		goto ad
	}
	an = 0
	*I(p.Add(a, v(u(c))+24)) = an
	*B(p.Add(a, v(u(c))+28)) = b(an)
	bK = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bK)
	a = m.M
ad:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto f
M:
	bo = Fn28764(m, c+124, 1494469, 13)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, u(f)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(bq)), 112, 8)))
	br = Fn28764(m, c+124, base.I32_wrap_i64(O), base.I32_wrap_i64(j(v(O)>>32)))
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn28764(m, c+124, 1409923, 2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bo|br|bt != 0 {
		goto j
	}
	bv = *I(p.Add(a, u(f)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(a3+384)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 6340, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 20, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 124, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(by+bz<<2)), 0, 4)))
	al = Fn23121(m, l0, bA, c+12)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if al == 0 {
		goto ae
	}
	bC = Fn28763(m, c+124, al)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	am = bC
af:
	bG = Fn9813(m, c+124, 41)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ac
N:
	ak = 5
	goto O
ae:
	bE = Fn28764(m, c+124, 878768, 4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	am = bE
	goto af
S:
	as = bO
	goto T
U:
	at = bQ
	goto V
}
func Fn23908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, c, aM, d, aN, s, aO, aP, aQ, t, aR, aS, Q, R, f, T i
	var aT, aU, aV, aW, V, w, aX, aY, aZ, a0, a1, a2, W, a3, a4, a5 i
	var a6, a7, a8, X, a9, ba, bb, bc, bd, be, Y, bf, bg, bh, bi, bj i
	var bk, bl, e, bm, Z, aa, ab, bn, ac, ad, ae, af, ag, ah, bo, x i
	var bp, l, ai, bq, aj, ak, br, bs, bt, y, bu, bv, al, g, am, an i
	var k, bw, bx, by, bz, bA, bB, bC, ao, bD, bE, z, bF, bG, bH, ap i
	var A, bI, bJ, bK, aq, bL, bM, C, bN, bO, bP, ar, D, bQ, bR, bS i
	var as, bT, bU, E, bV, bW, bX, at, F, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, cb, cc, n, o, q, au, av, cd, aw, G i
	var ce, ax, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs i
	var ct, cu, cv, r, ay, cw, az, aA, K, aB, cx, cy, cz, cA, aC, L i
	var aD, aE, cB, N, aF, cC, cD, cE, cF, cG, cH, O, aG, aH, cI, P i
	var aI, aJ, aK i
	var cJ, cK, cL, cM, cN, cO j
	_, _, _, _, _, _, _ = aV, bq, cw, cx, cz, cD, cG
	aL = m.G0
	c = aL - 496
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 492, 496))) = l0
	aM = *I(p.Add(a, base.MemoryEA32(m, 0, 17901740, 17901744)))
	d = Fn16377(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if d != 0 {
		goto j
	}
	aK = 1
k:
	m.G0 = c + 496
	return aK
j:
	s = *I(p.Add(a, base.MemoryEA32(m, u(l0), 1028, 1032)))
	*I(p.Add(a, v(u(c))+444)) = s
	base.MemoryFill(m, c+448, i(0), i(40))
	aO = *I(p.Add(a, base.MemoryEA32(m, u(s), 184, 188)))
	*I(p.Add(a, v(u(c))+488)) = aO
	*I(p.Add(a, v(u(s))+184)) = c + 444
	*J(p.Add(a, v(u(c))+436)) = 0
	aP = *I(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA32(m, u(aP), 112, 116)))
	t = m.T0[aQ].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA32(m, u(t), 4, 8)))
	Q = *I(p.Add(a, u(t)))
	R = Q
	f = Q
l:
	if R != aS {
		goto m
	}
	T = *I(p.Add(a, v(u(c))+492))
	cJ = j(*U(p.Add(a, base.MemoryEA32(m, u(T), 1500, 1504))))
	aT = Fn15020(m, T+776, c+436, cJ)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT == 0 {
		goto n
	}
	aV = Fn46843(m, c+444)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aC = 1
o:
	L = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 24, 28))) = L
	aD = 18399584
	*I(p.Add(a, v(u(d))+8)) = aD
	*I(p.Add(a, v(u(d))+4)) = aD
	aE = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = L
	cB = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+12)) = cB
	if aE == L {
		goto p
	}
	N = aE
q:
	aF = *I(p.Add(a, base.MemoryEA32(m, u(N), 0, 4)))
	Fn9058(m, N)
	a = m.M
	if aF != 0 {
		N = aF
		goto q
	}
p:
	aJ = aC
r:
	aK = aJ
	goto k
c:
	return 0
b:
	cF = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cG = Fn46843(m, c+444)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	O = 0
	*I(p.Add(a, base.MemoryEA32(m, u(d), 24, 28))) = O
	aG = 18399584
	*I(p.Add(a, v(u(d))+8)) = aG
	*I(p.Add(a, v(u(d))+4)) = aG
	aH = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = O
	cI = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+12)) = cI
	if aH == O {
		goto s
	}
	P = aH
t:
	aI = *I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4)))
	Fn9058(m, P)
	a = m.M
	if aI != 0 {
		P = aI
		goto t
	}
s:
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto c
a:
	cC = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cD = Fn23909(m, c+32)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto b
n:
	br = 0
	*B(p.Add(a, v(u(c))+32)) = b(br)
	*I(p.Add(a, v(u(c))+36)) = c + 492
	bs = *I(p.Add(a, u(l3)))
	bt = *I(p.Add(a, base.MemoryEA32(m, u(bs), 112, 116)))
	y = m.T0[bt].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA32(m, u(y), 4, 8)))
	al = *I(p.Add(a, u(y)))
	g = al
	am = al
u:
	if am == bv {
		goto v
	}
	an = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	k = an + 32
	bw = *I(p.Add(a, base.MemoryEA32(m, u(an), 32, 36)))
	bx = *I(p.Add(a, base.MemoryEA32(m, u(bw), 256, 260)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, k)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 2 {
		goto f
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	bA = *I(p.Add(a, v(u(c))+492))
	bB = *I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA32(m, u(bB+-48), 0, 4)))
	ao = l2 + bC
	bD = *I(p.Add(a, base.MemoryEA32(m, u(ao), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA32(m, u(bD), 20, 24)))
	z = m.T0[bE].(func(*base.Module, i) i)(m, ao)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, base.MemoryEA32(m, u(z), 0, 4)))
	bH = i(*S(p.Add(a, base.MemoryEA32(m, u(z), 11, 12))))
	if bH < 0 {
		goto w
	}
	ap = z
x:
	A = Fn9646(m, c+40, ap)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, u(l3)))
	bK = *I(p.Add(a, base.MemoryEA32(m, u(bJ+-48), 0, 4)))
	aq = l3 + bK
	bL = *I(p.Add(a, base.MemoryEA32(m, u(aq), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA32(m, u(bL), 20, 24)))
	C = m.T0[bM].(func(*base.Module, i) i)(m, aq)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto d
	}
	bO = *I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4)))
	bP = i(*S(p.Add(a, base.MemoryEA32(m, u(C), 11, 12))))
	if bP < 0 {
		goto y
	}
	ar = C
z:
	D = Fn9646(m, c+16, ar)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto d
	}
	bR = *I(p.Add(a, base.MemoryEA32(m, u(k), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA32(m, u(bR+-48), 0, 4)))
	as = k + bS
	bT = *I(p.Add(a, base.MemoryEA32(m, u(as), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA32(m, u(bT), 20, 24)))
	E = m.T0[bU].(func(*base.Module, i) i)(m, as)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto e
	}
	bW = *I(p.Add(a, base.MemoryEA32(m, u(E), 0, 4)))
	bX = i(*S(p.Add(a, base.MemoryEA32(m, u(E), 11, 12))))
	if bX < 0 {
		goto A
	}
	at = E
B:
	F = Fn9646(m, c+4, at)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto e
	}
	bZ = Fn18739(m, bA, A, D, F, c+28)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto C
	}
	cf = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < cf {
		goto D
	}
	cg = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	ch = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
D:
	ci = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ci {
		goto E
	}
	cj = *I(p.Add(a, base.MemoryEA32(m, u(D), 0, 4)))
	ck = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
E:
	cl = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < cl {
		goto F
	}
	cm = *I(p.Add(a, base.MemoryEA32(m, u(A), 0, 4)))
	cn = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cm, cn&2147483647)
	a = m.M
F:
	if bZ != 0 {
		goto g
	}
	co = *I(p.Add(a, v(u(c))+28))
	if co == 0 {
		goto f
	}
	cp = *I(p.Add(a, u(k)))
	cq = *I(p.Add(a, base.MemoryEA32(m, u(cp), 100, 104)))
	cr = m.T0[cq].(func(*base.Module, i) i)(m, k)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *I(p.Add(a, v(u(c))+28))
	cu = Fn16381(m, d, cr+-1, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto g
	}
f:
	r = *I(p.Add(a, v(u(y))+4))
	ay = g + 4
	cw = base.B2i32(g == r)
	if g == r {
		goto G
	}
	az = ay
H:
	if g == r {
		goto I
	}
	aA = ay
J:
	g = aA
	am = az
	goto u
m:
	V = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	w = V + 32
	aX = *I(p.Add(a, base.MemoryEA32(m, u(V), 32, 36)))
	aY = *I(p.Add(a, base.MemoryEA32(m, u(aX), 256, 260)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, w)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 2 {
		goto K
	}
	base.MemoryFill(m, c+40, i(0), i(393))
	a1 = *I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(a1+-48), 0, 4)))
	W = l2 + a2
	a3 = *I(p.Add(a, base.MemoryEA32(m, u(W), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA32(m, u(a3), 20, 24)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, W)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *I(p.Add(a, u(l3)))
	a8 = *I(p.Add(a, base.MemoryEA32(m, u(a7+-48), 0, 4)))
	X = l3 + a8
	a9 = *I(p.Add(a, base.MemoryEA32(m, u(X), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA32(m, u(a9), 20, 24)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, X)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = *I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA32(m, u(bd+-48), 0, 4)))
	Y = w + be
	bf = *I(p.Add(a, base.MemoryEA32(m, u(Y), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA32(m, u(bf), 20, 24)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	Fn49205(m, a5, bb, bh, c+40)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *I(p.Add(a, v(u(c))+492))
	bl = *I(p.Add(a, base.MemoryEA32(m, u(bk), 12, 16)))
	e = Fn16235(m, 424, bl, 9685386)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA32(m, u(e), 416, 424))) = 0
	base.MemoryFill(m, e, i(0), i(413))
	Z = i(*B(p.Add(a, v(u(c))+46)))
	if u(Z+-5) < 4 {
		goto L
	}
	if Z != 15 {
		goto M
	}
L:
	aa = i(*H(p.Add(a, v(u(c))+40)))
	ab = i(*H(p.Add(a, v(u(c))+44)))
	ad = aa
	ae = ab
	af = aa + ab + 1
N:
	ag = af & 65535
	if ag == 0 {
		goto O
	}
	base.MemoryCopy(m, e+26, c+46, ag)
O:
	*H(p.Add(a, v(u(e))+20)) = h(ad)
	*H(p.Add(a, v(u(e))+24)) = h(ae)
	*I(p.Add(a, v(u(e))+420)) = 663
	*I(p.Add(a, v(u(e))+416)) = 514683
	ah = 0
	*I(p.Add(a, v(u(e))+16)) = ah
	*J(p.Add(a, u(e))) = 8589934595
	bo = i(*H(p.Add(a, v(u(c))+42)))
	*H(p.Add(a, v(u(e))+22)) = h(bo)
	x = *I(p.Add(a, v(u(c))+440))
	*I(p.Add(a, v(u(e))+8)) = x
	if x == ah {
		goto P
	}
	*I(p.Add(a, base.MemoryEA32(m, u(x), 12, 16))) = e + 8
P:
	*I(p.Add(a, v(u(e))+12)) = c + 440
	*I(p.Add(a, v(u(c))+440)) = e
	bp = *I(p.Add(a, v(u(c))+436))
	*I(p.Add(a, v(u(c))+436)) = bp + 1
K:
	l = *I(p.Add(a, v(u(t))+4))
	ai = f + 4
	bq = base.B2i32(f == l)
	if f == l {
		goto Q
	}
	aj = ai
R:
	if f == l {
		goto S
	}
	ak = ai
T:
	R = aj
	f = ak
	goto l
M:
	bn = i(*H(p.Add(a, v(u(c))+44)))
	ac = i(*H(p.Add(a, v(u(c))+40)))
	ad = ac
	ae = bn
	af = ac
	goto N
Q:
	aj = l
	goto R
S:
	ak = f
	goto T
h:
	cx = Fn23909(m, c+32)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn46843(m, c+444)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if aB != 0 {
		aJ = K
		goto r
	}
	aC = K
	goto o
g:
	K = 1
	aB = 0
	goto h
v:
	n = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	o = 0
	q = n
U:
	au = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	if au == 0 {
		goto V
	}
	av = o + 1
	if av != 16 {
		o = av
		q = q + 4
		goto U
	}
W:
	ax = base.B2i32(au != 0)
	K = ax
	aB = ax ^ 1
	goto h
w:
	ap = bG
	goto x
d:
	b9 = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ca = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 51, 52))))
	if -1 < ca {
		goto X
	}
	cb = *I(p.Add(a, base.MemoryEA32(m, u(A), 0, 4)))
	cc = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto a
y:
	ar = bO
	goto z
e:
	b5 = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 27, 28))))
	if -1 < b6 {
		goto Y
	}
	b7 = *I(p.Add(a, base.MemoryEA32(m, u(D), 0, 4)))
	b8 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto d
A:
	at = bW
	goto B
C:
	b1 = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b2 = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 15, 16))))
	if -1 < b2 {
		goto Z
	}
	b3 = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	b4 = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto e
V:
	cd = *I(p.Add(a, base.MemoryEA32(m, u(n), 64, 68)))
	aw = n + cd<<2
	G = *I(p.Add(a, base.MemoryEA32(m, u(aw), 0, 4)))
	if G == 0 {
		goto i
	}
	ce = *I(p.Add(a, base.MemoryEA32(m, u(G), 44, 48)))
	if ce != 0 {
		goto i
	}
	Fn16379(m, G)
	a = m.M
	*I(p.Add(a, u(aw))) = 0
i:
	*I(p.Add(a, base.MemoryEA32(m, u(d), 48, 52))) = o
	*I(p.Add(a, u(q))) = d
	*I(p.Add(a, v(u(n))+64)) = o
	goto W
G:
	az = r
	goto H
I:
	aA = g
	goto J
}
func Fn25689(m *base.Module, l0 int32) int32 {
	a := m.M
	var aP, c, V, z, r, W, aQ, g, aR, aS, X, aT, d, Y, Z, aU i
	var A, aV, aW, aa, ab, C, aX, aY, ac, ad, ae, aZ, a0, D, e, af i
	var E, a1, a2, a3, ag, ah, ai, a4, aj, ak, al, a5, s, F, q, G i
	var K, a6, a7, a8, t, am, an, a9, ao, ba, bb, bc, bd, l, be, bf i
	var ap, bg, bh, bi, bj, bk, bl, aq, bm, bn, n, bo, bp, bq, br, bs i
	var ar, bt, bu, bv, bw, bx, as, w, by, at, L, N, au, av, O, bz i
	var aw, ax, ay, az, bA, P, o, aA, bB, x, bC, y, bD, bE, Q, bF i
	var aB, aC, bG, bH, aD, aE, aF, bI, aG, bJ, bK, bL, bM, bN, aH, aI i
	var bO, bP, bQ, R, T, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 i
	var b2, b3, f, b4, b5, b6, b7, b8, aJ, b9, ca, cb, cc, cd, ce, cf i
	var cg, aK, ch, ci, cj, ck, cl, cm, cn, co, aL, cp, cq, cr, U i
	var cs, aM, ct, cu, aN, aO, cv, cw, cx, cy j
	_, _, _, _ = a4, bT, bW, bZ
	aP = m.G0
	c = aP - 96
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	U = V + i(k[2])
	z = V + 6936
	r = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 4)))
	aQ = *I(p.Add(a, v(u(r))+100))
	g = aQ
l:
	if g == W {
		goto g
	}
	aR = *I(p.Add(a, v(u(r))+96))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4)))
	X = 2
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS<<(uint(X)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aT+g&255<<(uint(X)%32))), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 160, 4))) = Z
	aU = i(*B(p.Add(a, v(u(Y))+93)))
	if aU&4 == Z {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if A != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+64)) = 0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
d:
	D = 5
	e = *I(p.Add(a, v(u(d))+520))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
	if cs != 0 {
		f = D
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	E = *I(p.Add(a, v(u(e))+100))
	if af == E {
		goto o
	}
	if u(af-E) < 17 {
		goto p
	}
o:
	a1 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 2))) = h(a1)
	f = D
b:
	b4 = i(*B(p.Add(a, v(u(c))+48)))
	if b4&1 == 0 {
		goto q
	}
	b5 = *I(p.Add(a, v(u(c))+52))
	b6 = *I(p.Add(a, v(u(c))+56))
	b7 = i(*B(p.Add(a, v(u(c))+50)))
	b8 = i(*B(p.Add(a, v(u(c))+49)))
	if b8 != 0 {
		goto r
	}
	aJ = 2
s:
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aJ)), 10214465, 1))))
	Fn20663(m, b5, b6, b7, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto t
	}
q:
	cc = i(*B(p.Add(a, v(u(c))+64)))
	if cc&1 == 0 {
		goto u
	}
	cd = *I(p.Add(a, v(u(c))+68))
	ce = *I(p.Add(a, v(u(c))+72))
	cf = i(*B(p.Add(a, v(u(c))+66)))
	cg = i(*B(p.Add(a, v(u(c))+65)))
	if cg != 0 {
		goto v
	}
	aK = 2
w:
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(aK)), 10214465, 1))))
	Fn20663(m, cd, ce, cf, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto x
	}
u:
	ck = i(*B(p.Add(a, v(u(c))+80)))
	if ck&1 == 0 {
		goto y
	}
	cl = *I(p.Add(a, v(u(c))+84))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	cn = i(*B(p.Add(a, v(u(c))+82)))
	co = i(*B(p.Add(a, v(u(c))+81)))
	if co != 0 {
		goto z
	}
	aL = 2
A:
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(aL)), 10214465, 1))))
	Fn20663(m, cl, cm, cn, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto B
	}
y:
	if f == 0 {
		goto h
	}
	if f != 5 {
		goto g
	}
h:
	g = g + 1
	goto l
g:
	m.G0 = c + 96
	return base.B2i32(g != W)
C:
	b1 = *I(p.Add(a, v(u(d))+520))
	*I(p.Add(a, base.MemoryEA(m, v(u(b1)), 160, 4))) = T
	if T == 0 {
		f = aH
		goto b
	}
	if R == 0 {
		goto D
	}
	b2 = *I(p.Add(a, v(u(l0))+176))
	b3 = *I(p.Add(a, v(u(l0))+76))
	base.MemoryCopy(m, T, b2+b3*176, R)
D:
	f = 0
	goto b
e:
	bY = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = Fn10058(m, c+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
c:
	return 0
f:
	bV = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bW = Fn10058(m, c+64)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto e
	}
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto e
m:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if aV != 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+64)) = 0
	C = A
F:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aX != 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	ae = C
H:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if aZ == 0 {
		goto d
	}
	Fn20658(m, c+48, z, 0, 123816, 128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
	goto d
E:
	Fn20658(m, c+80, z, 1, 0, 128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	aa = *I(p.Add(a, u(U)))
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = ab
	*J(p.Add(a, v(u(c))+64)) = 0
	if aa == ab {
		goto n
	}
	C = aa
	goto F
G:
	Fn20658(m, c+64, z, 1, 273502, 128)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	ac = *I(p.Add(a, u(U)))
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ad
	*J(p.Add(a, v(u(c))+48)) = 0
	if ac == ad {
		goto d
	}
	ae = ac
	goto H
p:
	a2 = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 2))) = h(a2)
	a3 = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17906876, 4)))
	ah = *I(p.Add(a, k[5]))
	if u(ag) < u(ah) {
		goto I
	}
	ai = ah
J:
	a4 = 0
	aj = *I(p.Add(a, k[6]))
	ak = *I(p.Add(a, k[7]))
	if u(aj) < u(ak) {
		goto K
	}
	al = ak
L:
	a5 = *I(p.Add(a, v(u(e))+132))
	s = E
	F = a3
	q = a5
	G = e
	K = 0
M:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 136, 4)))
	if q == a6 {
		P = F
		o = G
		aA = K
		goto i
	}
	a7 = *I(p.Add(a, v(u(e))+96))
	a8 = *I(p.Add(a, v(u(e))+116))
	t = 2
	am = 6
	an = 67108860
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+a8<<(uint(t)%32)+i(u(s)>>(uint(am)%32))&an)), 0, 4)))
	ao = 255
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+s&ao<<(uint(t)%32))), 0, 4)))
	bb = *I(p.Add(a, v(u(e))+128))
	bc = *I(p.Add(a, v(u(e))+148))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bb+bc<<(uint(t)%32)+i(u(q)>>(uint(am)%32))&an)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(bd+q&ao<<(uint(t)%32))), 0, 4)))
	be = Fn26704(m, ba, l)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto N
	}
	ap = *I(p.Add(a, v(u(d))+520))
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 165, 1))) = b(bg)
	x = ap
j:
	bC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 164, 1))) = b(bC)
	y = x
k:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 165, 1))))
	if bD != 0 {
		goto O
	}
	bE = i(*B(p.Add(a, v(u(y))+164)))
	if bE != 1 {
		f = D
		goto b
	}
O:
	*I(p.Add(a, v(u(c))+24)) = d
	aM = 0
	*J(p.Add(a, v(u(c))+16)) = aM
	*I(p.Add(a, v(u(c))+4)) = l0
	Q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(c))) = Q
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1556, 4)))
	*I(p.Add(a, v(u(c))+12)) = bF
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1560, 4)))
	aC = 7
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aD = bG - bH
	if u(aC) < u(aD) {
		goto P
	}
	aE = aD + 1
Q:
	if aB != 0 {
		goto R
	}
	aF = aE
S:
	*I(p.Add(a, v(u(c))+8)) = aF
	if d == 0 {
		aN = aM
		goto T
	}
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	cu = *J(p.Add(a, v(u(d))+64))
	aN = ct & (cu ^ -1)
T:
	*I(p.Add(a, v(u(c))+41)) = 0
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 573, 1))))
	if bI != 0 {
		goto U
	}
	aO = 4611686018427387904
V:
	*J(p.Add(a, v(u(c))+32)) = aO | aN
	aG = *I(p.Add(a, u(l0)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 104, 4)))
	bK = *I(p.Add(a, v(u(aG))+100))
	bL = base.B2i32(d == 0) & base.B2i32(bJ != bK)
	*B(p.Add(a, v(u(c))+40)) = b(bL)
	bM = Fn26294(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aH = 1
	if bM != 0 {
		f = aH
		goto b
	}
	cv = *J(p.Add(a, v(u(d))+64))
	aI = base.I32_wrap_i64(base.I64_popcnt(cv))
	bO = *I(p.Add(a, v(u(d))+520))
	Fn25720(m, l0, d, aI, bO+160)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, v(u(l0))+4))
	R = aI * 176
	T = Fn13858(m, bQ+4, R)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto C
I:
	ai = ag
	goto J
K:
	al = aj
	goto L
a:
	bS = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = Fn10058(m, c+48)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto f
	}
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto f
i:
	if u(aA) <= u(al) {
		goto W
	}
	bB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 164, 1))) = b(bB)
	if P&1 != 0 {
		x = o
		goto j
	}
	y = o
	goto k
X:
	P = ax
	o = w
	aA = ay
	goto i
N:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
	switch bh + -252 {
	case 0, 3:
		aq = 1
		goto Y
	default:
	}
	bi = *I(p.Add(a, v(u(l))+80))
	bj = *I(p.Add(a, v(u(l))+44))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 88, 4)))
	bl = base.I32_div_u_s(bi, bk)
	aq = base.B2i32(512 < u(bl))
Y:
	bm = *I(p.Add(a, u(l)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 280, 4)))
	n = m.T0[bn].(func(*base.Module, i) i)(m, l)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 116, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, n)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 1 {
		goto Z
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 156, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 164, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	as = bv
aa:
	w = *I(p.Add(a, v(u(d))+520))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 105, 1))))
	at = as + by
	L = at + 2
	N = i(*B(p.Add(a, v(u(n))+98)))
	if N == 15 {
		goto ab
	}
	au = at
ac:
	if N == 252 {
		goto ad
	}
	av = au
ae:
	if N == 255 {
		goto af
	}
	O = av
ag:
	if u(O) <= u(ai) {
		goto ah
	}
	bz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 164, 1))) = b(bz)
ah:
	aw = 1
	ax = F | aq
	ay = O + K
	az = s + aw
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 4)))
	if az != bA {
		s = az
		F = ax
		q = q + aw
		G = w
		K = ay
		goto M
	}
	goto X
Z:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	as = bx
	goto aa
ab:
	au = L
	goto ac
ad:
	av = L
	goto ae
af:
	O = L
	goto ag
W:
	if P&1 == 0 {
		y = o
		goto k
	}
	x = o
	goto j
P:
	aE = aC
	goto Q
R:
	aF = aB
	goto S
U:
	aO = 0
	goto V
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aJ = 3
	goto s
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aK = 3
	goto w
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aL = 3
	goto A
}
func Fn25979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, A, R, C, S, o, q, e, T, V, D, r, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, E, aj, ak, al, am, an i
	var k, ao, s, ap, aq, ar, f, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, F, aD, aE, l, aF, t, aG, aH, aI, g, aJ, aK, aL, aM i
	var n, aN, w, aO, aP, aQ, h, aR, aS, aT, G, aU, aV, aW, aX, aY i
	var d, H, x, aZ, K, a0, y, a1, L, a2, N, a3, a4, z i
	var O, a5, P j
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = c + 20
	if A == C {
		goto c
	}
	S = m.G1
	o = S + 380
	q = A
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	D = l1
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if r == V {
		goto j
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 80, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i) i)(m, e, W, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		D = r
		goto i
	}
d:
	z = 0
e:
	m.G0 = c + 32
	return z
c:
	aX = Fn9798(m, 184)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	O = 0
	d = Fn12990(m, aX)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = O
	H = 1
	*I(p.Add(a, v(u(d))+136)) = H
	*B(p.Add(a, v(u(d))+132)) = b(H)
	x = 0
	*I(p.Add(a, v(u(d))+128)) = x
	*I(p.Add(a, v(u(d))+112)) = x
	aZ = 8
	*B(p.Add(a, v(u(d))+98)) = b(aZ)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(x)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = O
	a5 = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	P = a5 * 21
	if base.I32_wrap_i64(j(v(P)>>32)) != 0 {
		goto k
	}
	K = base.I32_wrap_i64(P)
l:
	*I(p.Add(a, v(u(d))+80)) = K
	*I(p.Add(a, u(d))) = 9762024
	a0 = 8
	*B(p.Add(a, v(u(d))+98)) = b(a0)
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(y)
	*B(p.Add(a, v(u(d))+104)) = b(y)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+80)) = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(y)
	a1 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(d))+164)) = a1
	L = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+172)) = L
	a2 = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, u(d))) = 9760504
	if L != 0 {
		goto m
	}
	N = d + 164
n:
	*I(p.Add(a, v(u(d))+168)) = N
	Fn10081(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 1
	*B(p.Add(a, v(u(d))+103)) = b(a4)
	z = d
	goto e
o:
	aU = *I(p.Add(a, v(u(c))+28))
	if aU != 1 {
		goto c
	}
	aV = *I(p.Add(a, v(u(c))+20))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	z = aW
	goto e
j:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 116, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 12 {
		goto f
	}
	af = *I(p.Add(a, u(e)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 672, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 14 {
		goto f
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	E = c + 8
	*I(p.Add(a, v(u(c))+12)) = E
	*I(p.Add(a, v(u(c))+8)) = 14814388
	Fn25980(m, e, l1, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(c))+8))
	if ak == 14814388 {
		goto d
	}
	al = Fn25244(m, c+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	s = *I(p.Add(a, v(u(k))+4))
	if u(ao-s) < 8 {
		goto p
	}
	*I(p.Add(a, v(u(k))+4)) = s + 8
	f = s
q:
	if f != 0 {
		goto r
	}
	as = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = 0
b:
	G = *I(p.Add(a, u(q)))
	if G != C {
		q = G
		goto h
	}
	goto o
a:
	return 0
f:
	av = *I(p.Add(a, u(e)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 116, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 12 {
		goto g
	}
	az = *I(p.Add(a, u(e)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 672, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 15 {
		goto g
	}
	F = Fn25979(m, e, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	t = *I(p.Add(a, v(u(l))+4))
	if u(aF-t) < 8 {
		goto s
	}
	*I(p.Add(a, v(u(l))+4)) = t + 8
	g = t
t:
	if g != 0 {
		goto u
	}
	aJ = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = 0
	goto b
p:
	ap = Fn52150(m, k, 8)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		f = ap
		goto q
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = al
	at = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+24)) = f
	au = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = au + 1
	goto b
g:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	w = *I(p.Add(a, v(u(n))+4))
	if u(aN-w) < 8 {
		goto v
	}
	*I(p.Add(a, v(u(n))+4)) = w + 8
	h = w
w:
	if h != 0 {
		goto x
	}
	aR = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = 0
	goto b
s:
	aG = Fn52150(m, l, 8)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		g = aG
		goto t
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = F
	aK = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = g
	*I(p.Add(a, v(u(c))+24)) = g
	aL = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = aL + 1
	goto b
v:
	aO = Fn52150(m, n, 8)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		h = aO
		goto w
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
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = e
	aS = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = h
	*I(p.Add(a, v(u(c))+24)) = h
	aT = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = aT + 1
	goto b
k:
	K = -1
	goto l
m:
	N = a2
	goto n
}
func Fn25980(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, w, o, x, q, g, b, y, z, r, h, A, B, C, D i
	var E, F, G, H, J, K, L, N, O, P, Q, R, S, T, U, V i
	var W, X, s, Y, Z, e, aa, j, ab, ac, ad, c, ae, af, ag, ah i
	var f, ai, k, aj, ak, al, d, am, an, ao, t i
	l = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if n == o {
		goto e
	}
	x = m.G1
	q = x + 380
	g = n
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	r = l1
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if h == z {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 80, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, b, A, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		r = h
		goto g
	}
b:
	t = *I(p.Add(a, u(g)))
	if t != o {
		g = t
		goto f
	}
e:
	return
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 12 {
		goto c
	}
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 672, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 14 {
		goto c
	}
	Fn25980(m, b, l1, l2)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return
c:
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 12 {
		goto d
	}
	U = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 672, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 15 {
		goto d
	}
	s = Fn25979(m, b, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	j = *I(p.Add(a, v(u(e))+4))
	if u(aa-j) < 8 {
		goto i
	}
	*I(p.Add(a, v(u(e))+4)) = j + 8
	c = j
j:
	if c != 0 {
		goto k
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = 0
	goto b
d:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	k = *I(p.Add(a, v(u(f))+4))
	if u(ai-k) < 8 {
		goto l
	}
	*I(p.Add(a, v(u(f))+4)) = k + 8
	d = k
m:
	if d != 0 {
		goto n
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 0
	goto b
i:
	ab = Fn52150(m, e, 8)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		c = ab
		goto j
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = s
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l2))+4)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = c
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = ag + 1
	goto b
l:
	aj = Fn52150(m, f, 8)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		d = aj
		goto m
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(l2))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = d
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, v(u(l2))+8)) = ao + 1
	goto b
}
func Fn26652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, aD, c, aE, d, N, aF, h, aG, aH, aI, aJ, aK, aL, aM, O i
	var f, e, r, aN, aO, aP, aQ, aR, s, t, w, k, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, x, a6, l, a7, n, a8 i
	var P, a9, Q, ba, bb, R, bc, bd, be, o, T, bf, bg, y, U, V i
	var z, bh, bi, bj, bk, bl, bm, A, bn, bo, bp, bq, br, bs, bt, bu i
	var bv, bw, bx, C, by, D, bz, W, bA, bB, bC, X, bD, bE, bF, bG i
	var bH, Y, bI, bJ, bK, bL, E, bM, bN, bO, bP, bQ, bR, bS, q, bT i
	var bU, Z, aa, ab, F, ac, ad, ae, bV, bW, af, ag, ah, bX, bY, bZ i
	var G, g, b0, b1, b2, b3, b4, ai, b5, b6, b7, b8, b9, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci, cj, ck, aj, ak, al, H, am, an, ao, cl i
	var cm, ap, aq, ar, cn, as, at, au, K, av, aw, ax, co, cp, ay, az i
	var aA, cq, cr, cs, ct, cu, cv, aB, cw, cx, aC, cy i
	var cz j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aI, aK, aN, aQ, aT, aZ, a2, a4, a8, ba, bd, bh, bl, bn, bp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = br, bu, bw, bG, bP, bR, bT, bY, b6, ca, cd, cf, ci, cq, cs
	L = 0
	aD = m.G0
	c = aD - 32
	m.G0 = c
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 1024, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 908, 4)))
	aF = *I(p.Add(a, v(u(d))+68))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 132, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(L)
	*I(p.Add(a, v(u(c))+24)) = L
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	aG = Fn28750(m, c+12, 1024)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto g
	}
	aI = Fn28764(m, l1, 1529709, 6)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if N != 4 {
		goto l
	}
	aK = Fn28764(m, l1, 747821, 5)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	br = Fn28764(m, l1, 1531814, 4)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(d))+908))
	switch bt + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
h:
	C = d + 332
	if N != 4 {
		goto o
	}
	by = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	W = Fn26123(m, by, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if W == 0 {
		q = D
		goto e
	}
	bB = *I(p.Add(a, v(u(l0))+4))
	Fn26637(m, bB, W, 0, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = D
e:
	bT = Fn28764(m, l1, 1531695, 4)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if aa == 0 {
		goto p
	}
	ab = *I(p.Add(a, v(u(l0))+4))
	F = 0
	ac = aa
	ad = Z
q:
	ae = Fn26123(m, ab, ac)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if ae == 0 {
		af = F
		goto r
	}
	Fn26637(m, ab, ae, F&1, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	af = 1
r:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	if ah != 0 {
		F = af
		ac = ah
		ad = ag
		goto q
	}
p:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 997, 1))))
	if bX&4 == 0 {
		goto s
	}
	bY = Fn28764(m, l1, 846785, 18)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
s:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if G == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	b0 = i(*B(p.Add(a, v(u(G))+4)))
	if b0 != 0 {
		goto t
	}
	b1 = *I(p.Add(a, v(u(l0))+8))
	if b1 != 1 {
		goto b
	}
	if g == 0 {
		goto b
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if b2 != 1 {
		goto b
	}
t:
	b3 = *I(p.Add(a, v(u(l0))+4))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ai = Fn26123(m, b3, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	b6 = Fn28764(m, l1, 1529939, 4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, v(u(l0))+4))
	Fn26637(m, b8, ai, 0, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn28764(m, l1, 1534479, 11)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *I(p.Add(a, v(u(g))+4))
	switch cc {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	default:
	}
	cs = Fn28764(m, l1, 925420, 4)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
b:
	cx = i(*B(p.Add(a, v(u(c))+28)))
	if cx != 1 {
		goto y
	}
	aC = 0
	*I(p.Add(a, v(u(c))+24)) = aC
	*B(p.Add(a, v(u(c))+28)) = b(aC)
	cy = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cy)
	a = m.M
y:
	m.G0 = c + 32
	return 1
g:
	return 0
a:
	cu = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if cv != 1 {
		goto z
	}
	aB = 0
	*I(p.Add(a, v(u(c))+24)) = aB
	*B(p.Add(a, v(u(c))+28)) = b(aB)
	cw = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cw)
	a = m.M
z:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto g
l:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1093, 1))))
	if aM != 0 {
		goto A
	}
	O = 0
	f = O
	e = 1
	r = O
B:
	if e < 0 {
		goto C
	}
	aN = base.B2i32(e != 1024)
	if e != 1024 {
		goto D
	}
	aO = i(*B(p.Add(a, v(u(d))+1004)))
	if aO != 1 {
		o = f
		goto c
	}
D:
	aP = *I(p.Add(a, v(u(d))+352))
	if aP == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+16)) = 0
	aQ = Fn28764(m, c+12, 1476966, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	s = 0
	t = d + 344
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if k == 0 {
		goto E
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if aS&e == 0 {
		t = w
		goto j
	}
	if s&1 == 0 {
		goto F
	}
	aT = Fn28764(m, c+12, 1553880, 2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
F:
	aV = *I(p.Add(a, v(u(l0))+4))
	aW = *I(p.Add(a, u(k)))
	aX = *I(p.Add(a, v(u(k))+4))
	Fn26873(m, aV, c+12, aW, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	s = 1
	t = w
	goto j
A:
	bp = Fn28764(m, l1, 806173, 14)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
C:
	if h != 0 {
		A = f
		goto f
	}
	bf = *I(p.Add(a, v(u(d))+76))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 228, 4)))
	if bg != 0 {
		A = f
		goto f
	}
	y = f
	U = d + 356
G:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if z == 0 {
		A = y
		goto f
	}
	if y&1 == 0 {
		goto H
	}
	bh = Fn28764(m, l1, 1553880, 2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
H:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	bl = Fn28764(m, l1, bj, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	y = 1
	U = V
	goto G
c:
	T = 1
	f = o
	e = e << (uint(T) % 32)
	r = r + T
	goto B
k:
	if f&1 == 0 {
		goto I
	}
	a2 = Fn28764(m, l1, 1553880, 2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
I:
	if e != 1024 {
		goto J
	}
	a4 = Fn28764(m, l1, 846791, 12)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
K:
	R = 1
	bc = *I(p.Add(a, v(u(d))+996))
	if bc&e != 0 {
		o = R
		goto c
	}
	bd = Fn28763(m, l1, c+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	o = R
	goto c
i:
	a1 = *I(p.Add(a, v(u(d))+996))
	if a1&e == 0 {
		o = f
		goto c
	}
	goto k
E:
	aZ = Fn28764(m, c+12, 1475708, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if s&1 != 0 {
		goto k
	}
	goto i
J:
	x = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	l = a6 + r*12
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	a8 = base.B2i32(n < x)
	if n < x {
		goto L
	}
	P = l
M:
	a9 = *I(p.Add(a, v(u(l))+4))
	if n < x {
		goto N
	}
	Q = n
O:
	ba = Fn28764(m, l1, P, Q)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto K
L:
	P = a7
	goto M
N:
	Q = a9
	goto O
f:
	if A&1 != 0 {
		goto d
	}
	bn = Fn28764(m, l1, 945989, 5)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto d
m:
	bw = Fn28764(m, l1, 1531767, 9)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto h
n:
	bu = Fn28764(m, l1, 1534395, 10)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto h
o:
	if h == 0 {
		goto P
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	bD = *I(p.Add(a, v(u(l0))+4))
	bE = Fn9478(m, X)
	a = m.M
	Fn26873(m, bD, l1, X, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn28764(m, l1, 1409169, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	bI = *I(p.Add(a, v(u(l0))+4))
	bJ = Fn9478(m, Y)
	a = m.M
	Fn26873(m, bI, l1, Y, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	q = C
	goto e
P:
	bL = *I(p.Add(a, v(u(d))+76))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 228, 4)))
	if E == 0 {
		goto Q
	}
	bM = *I(p.Add(a, v(u(l0))+4))
	bN = Fn9478(m, E)
	a = m.M
	Fn26873(m, bM, l1, E, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
R:
	bR = Fn28764(m, l1, 1410055, 2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	q = C
	goto e
Q:
	bP = Fn28764(m, l1, 1410103, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto R
u:
	cq = Fn28764(m, l1, 925420, 4)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
x:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if at == 0 {
		goto b
	}
	au = *I(p.Add(a, v(u(l0))+4))
	K = 0
	av = at
	aw = as
S:
	ax = Fn26123(m, au, av)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if ax == 0 {
		ay = K
		goto T
	}
	Fn26637(m, au, ax, K&1, l1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ay = 1
T:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if aA != 0 {
		K = ay
		av = aA
		aw = az
		goto S
	}
	goto b
w:
	cf = Fn28764(m, l1, 879692, 3)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if ch == 0 {
		goto b
	}
	ci = Fn28764(m, l1, 1529616, 8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, v(u(g))+12))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if ak == 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+4))
	H = 0
	am = ak
	an = aj
U:
	ao = Fn26123(m, al, am)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ao == 0 {
		ap = H
		goto V
	}
	Fn26637(m, al, ao, H&1, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ap = 1
V:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if ar != 0 {
		H = ap
		am = ar
		an = aq
		goto U
	}
	goto b
v:
	cd = Fn28764(m, l1, 780750, 7)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26956(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, c, h, aG, P, aH, aI, aJ, Q, l, aK, R, aL, q, g, aM i
	var aN, aO, aP, aQ, aR, aS, T, aT, aU, aV, e, V, W, aW, aX, aY i
	var X, aZ, a0, a1, a2, a3, Y, C, a4, Z, a5, a6, a7, a8, a9, ba i
	var aa, bb, bc, bd, be, bf, bg, bh, bi, ab, ac, bj, bk, bl, bm, bn i
	var bo, bp, ad, bq, br, bs, bt, bu, bv, bw, bx, d, r, by, s, bz i
	var ae, bA, bB, D, bC, af, bD, bE, bF, bG, bH, bI, bJ, t, E, bK i
	var bL, bM, bN, bO, bP, bQ, ag, bR, bS, bT, bU, bV, ah, bW, ai, aj i
	var ak, al, n, bX, am, bY, w, bZ, an, b0, ao, b1, b2, b3, b4, b5 i
	var b6, F, b7, b8, ap, b9, ca, cb, cc, cd, ce, cf, x, G, cg, ch i
	var ci, cj, ck, cl, y, cm, aq, cn, co, ar, cp, as, cq, cr, cs, f i
	var z, at, ct, au, av, cu, cv, cw, cx, cy, cz, cA, K, L, cB, aw i
	var ax, ay, cC, cD, cE, cF, cG, cH, cI, az, cJ, cK, A, N, cL, cM i
	var cN, cO, cP, cQ, aA, cR, cS, cT, aB, aC, O, cU, o, cV, cW, cX i
	var cY, cZ, c0, c1, c2, c3, c4 i
	var c5, c6, c7, c8, c9, da, aD, db, dc, dd, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aI, a1, a9, bg, bn, bt, bw, by, bB, bH, bU, bZ, b4, cd, cl, co
	_, _, _, _, _, _, _ = cu, cw, cF, cS, cV, c0, c3
	aF = m.G0
	c = aF - 304
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = 3089
	*I(p.Add(a, v(u(c))+296)) = 503812
	h = l1 + 3240
	*I(p.Add(a, v(u(c))+292)) = h
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aG&15 != 0 {
		goto n
	}
	P = 0
	aH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if aH == P {
		goto o
	}
n:
	aI = Fn9547(m, h, 0)
	a = m.M
o:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4260, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	R = *I(p.Add(a, v(u(l))+60))
	aL = *I(p.Add(a, v(u(l))+24))
	q = *I(p.Add(a, u(l)))
	g = Fn9646(m, c+16, 9359917)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 824, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aO {
		goto p
	}
	aP = *I(p.Add(a, u(g)))
	aQ = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
p:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6224, 4)))
	if aR != 0 {
		goto i
	}
	aS = base.AtomicLoad32_8u(m, l1, i(3296))
	if aS == 1 {
		goto i
	}
	d = g
	r = 0
d:
	by = Fn9550(m, h)
	a = m.M
	if r == 0 {
		goto q
	}
	s = l1 + 3128
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if bz&15 != 0 {
		goto r
	}
	ae = 0
	bA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ae), base.Ui32(i(10))))
	if bA == ae {
		goto s
	}
r:
	bB = Fn9547(m, s, 0)
	a = m.M
s:
	D = *I(p.Add(a, v(u(l1))+1072))
	if D == 0 {
		goto e
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 12, 4)))
	bD = Fn9478(m, D)
	a = m.M
	bE = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 24, 4)))
	bH = m.T0[bG].(func(*base.Module, i, i, i, i) i)(m, af, D, bD, bE)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, v(u(d))+48))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if E == 0 {
		goto t
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	bM = bK & (bL ^ -1)
	*B(p.Add(a, u(E))) = b(bM)
e:
	bP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if bP != 1053 {
		goto u
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 16, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 24, 4)))
	bU = m.T0[bT].(func(*base.Module, i, i, i, i) i)(m, ag, 476047, 6, bR)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
v:
	b6 = *I(p.Add(a, v(u(l0))+4))
	F = Fn26944(m, b6, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
	b8 = *I(p.Add(a, v(u(d))+48))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 24, 4)))
	b9 = Fn9478(m, F)
	a = m.M
	ca = *I(p.Add(a, k[0]))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 24, 4)))
	cd = m.T0[cc].(func(*base.Module, i, i, i, i) i)(m, ap, F, b9, ca)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, v(u(d))+48))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 24, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if G == 0 {
		goto w
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	ci = cg & (ch ^ -1)
	*B(p.Add(a, u(G))) = b(ci)
f:
	cl = Fn9550(m, s)
	a = m.M
	y = l1 + 3156
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if cm&15 != 0 {
		goto x
	}
	aq = 0
	cn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(aq), base.Ui32(i(10))))
	if cn == aq {
		goto y
	}
x:
	co = Fn9547(m, y, 0)
	a = m.M
y:
	ar = *I(p.Add(a, v(u(l1))+1160))
	if ar == 0 {
		goto z
	}
	cp = *I(p.Add(a, v(u(l1))+1156))
	f = ar
	z = cp
j:
	at = 0
	*B(p.Add(a, v(u(c))+32)) = b(at)
	*I(p.Add(a, v(u(c))+28)) = at
	*I(p.Add(a, v(u(c))+24)) = 15060140
	*J(p.Add(a, v(u(c))+16)) = 0
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9065, 1))))
	if ct != 1 {
		K = f
		L = z
		goto A
	}
	if f != 0 {
		goto B
	}
	au = 860078
C:
	if f != 0 {
		goto D
	}
	av = 6
E:
	cu = Fn28764(m, c+16, au, av)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	if f == 0 {
		goto F
	}
	cw = Fn28764(m, c+16, z, f)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
F:
	cy = Fn9694(m, c+16)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	cA = *I(p.Add(a, v(u(c))+20))
	K = cA
	L = cy
A:
	if L == 0 {
		goto g
	}
	cB = *I(p.Add(a, v(u(d))+48))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 28, 4)))
	ax = 65535
	if u(K) < u(ax) {
		goto G
	}
	ay = ax
H:
	cC = *I(p.Add(a, v(u(l1))+1736))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 24, 4)))
	cF = m.T0[cE].(func(*base.Module, i, i, i, i) i)(m, aw, L, ay, cC)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto c
	}
	cK = *I(p.Add(a, v(u(d))+48))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 28, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if N == 0 {
		goto I
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	cN = cL & (cM ^ -1)
	*B(p.Add(a, u(N))) = b(cN)
g:
	cQ = i(*B(p.Add(a, v(u(c))+32)))
	if cQ != 1 {
		goto J
	}
	aA = 0
	*I(p.Add(a, v(u(c))+28)) = aA
	*B(p.Add(a, v(u(c))+32)) = b(aA)
	cR = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, cR)
	a = m.M
J:
	cS = Fn9550(m, y)
	a = m.M
	cT = *I(p.Add(a, v(u(d))+48))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 20, 4)))
	c8 = *J(p.Add(a, v(u(l1))+v(k[8])))
	if base.B2i32(c8 == 0) == 0 {
		goto K
	}
	aE = 0
L:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 32, 4)))
	c0 = m.T0[cZ].(func(*base.Module, i, j, i) i)(m, aB, aE, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *I(p.Add(a, v(u(l0))+4))
	c3 = Fn26892(m, c2, d)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
q:
	m.G0 = c + 304
	return
k:
	d = g
	r = T
	goto d
l:
	d = e
	r = 1
	goto d
b:
	bv = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = Fn12971(m, c+292)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
a:
	return
i:
	if aN&256 != 0 {
		goto M
	}
	T = 0
	aT = *I(p.Add(a, v(u(l1))+v(k[9])))
	if aT != 0 {
		goto k
	}
	if q == 0 {
		goto k
	}
	aU = Fn9471(m, q, Q+100)
	a = m.M
	if aU != 0 {
		d = g
		r = T
		goto d
	}
M:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 100, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 304, 4)))
	if W == 0 {
		goto N
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	aX = *I(p.Add(a, v(u(V))+128))
	base.MemoryCopy(m, aW, aX, W)
N:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	c5 = j(*U(p.Add(a, v(u(l1))+v(k[10]))))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 32, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, j, i) i)(m, X, c5, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if q != 0 {
		C = q
		goto O
	}
	a3 = *I(p.Add(a, v(u(l1))+v(k[9])))
	if a3 != 0 {
		goto P
	}
	Y = 228483
Q:
	C = Y
O:
	a4 = *I(p.Add(a, v(u(e))+48))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	a5 = Fn9478(m, C)
	a = m.M
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 24, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i, i, i) i)(m, Z, C, a5, a6)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	aa = i(*H(p.Add(a, v(u(l1))+v(k[11]))))
	if aa == 0 {
		goto h
	}
	if aL != 0 {
		goto R
	}
	bb = *I(p.Add(a, v(u(l))+44))
	if bb == 0 {
		goto h
	}
R:
	bc = *I(p.Add(a, v(u(l0))+4))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4260, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 60, 4)))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	if bf == 0 {
		goto h
	}
	*I(p.Add(a, u(c))) = R
	*I(p.Add(a, v(u(c))+4)) = aa
	bg = Fn9423(m, c+16, 262, 50992, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	bi = *I(p.Add(a, v(u(e))+48))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 4)))
	ac = c + 16
	bj = Fn9478(m, ac)
	a = m.M
	bk = *I(p.Add(a, k[0]))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 24, 4)))
	bn = m.T0[bm].(func(*base.Module, i, i, i, i) i)(m, ab, ac, bj, bk)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	goto l
P:
	Y = 228345
	goto Q
h:
	bp = *I(p.Add(a, v(u(e))+48))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 8, 4)))
	bq = *I(p.Add(a, k[0]))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 24, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i, i, i) i)(m, ad, R, aK, bq)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	goto l
t:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if bN != 1 {
		goto e
	}
	bO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 17, 1))) = b(bO)
	goto e
u:
	ah = *I(p.Add(a, v(u(l1))+v(k[12])))
	if ah != 21 {
		goto m
	}
	bW = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bW+384)), 0, 4)))
	if ai == 0 {
		goto m
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 1968, 4)))
	if aj < 2 {
		goto S
	}
	ak = 17905004
T:
	if aj != 0 {
		goto U
	}
	al = 17905004
V:
	n = al
W:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 16, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	bZ = base.B2i32(w < 0)
	if w < 0 {
		goto X
	}
	an = n
Y:
	b0 = *I(p.Add(a, v(u(n))+4))
	if w < 0 {
		goto Z
	}
	ao = w
aa:
	b1 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 24, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, i, i, i) i)(m, am, an, ao, b1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto v
m:
	n = ah*12 + 17904752
	goto W
S:
	ak = 17905172
	goto T
U:
	al = ak
	goto V
X:
	an = bY
	goto Y
Z:
	ao = b0
	goto aa
w:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if cj != 1 {
		goto f
	}
	ck = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 17, 1))) = b(ck)
	goto f
z:
	as = 0
	cq = base.AtomicLoad32_8u(m, l1, i(1060))
	if cq != 1 {
		f = as
		z = as
		goto j
	}
	cr = *I(p.Add(a, v(u(l1))+1032))
	cs = *I(p.Add(a, v(u(l1))+1036))
	f = cs
	z = cr
	goto j
c:
	cH = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if cI != 1 {
		goto ab
	}
	az = 0
	*I(p.Add(a, v(u(c))+28)) = az
	*B(p.Add(a, v(u(c))+32)) = b(az)
	cJ = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, cJ)
	a = m.M
ab:
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto a
B:
	au = 1547408
	goto C
D:
	av = 8
	goto E
G:
	ay = K
	goto H
I:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 1))))
	if cO != 1 {
		goto g
	}
	cP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 17, 1))) = b(cP)
	goto g
K:
	aC = 16
	O = c + aC
	cU = m.G0
	o = cU - aC
	m.G0 = o
	if O == 0 {
		goto ac
	}
	cV = Fn9092(m, 0, o)
	a = m.M
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = c9
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	cX = base.I32_div_s(cW, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = base.I64_extend_i32_s(cX)
ac:
	m.G0 = o + 16
	da = *J(p.Add(a, v(u(c))+16))
	aD = 1000000
	db = *J(p.Add(a, v(u(c))+24))
	dc = base.I64_div_u_s(da*aD+db, aD)
	dd = *J(p.Add(a, v(u(l1))+v(k[8])))
	aE = dc - dd
	goto L
}
func Fn26965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, Z, c, g, h, aa, z, d, ab, ac, A, ad, r, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, C, ap, aq, ar, as, at, D, au i
	var s, av, E, aw, F, G, l, ax, ay, az, aA, aB, H, K, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, L, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, N, aX, aY, aZ, a0, a1, O, a2, t, w, a3, a4 i
	var a5, P, n, a6, a7, a8, a9, ba, Q, bb, bc, bd, R, be, bf, bg i
	var bh, bi, bj, bk, bl, bm, bn, S, e, bo, bp, bq, br, bs, bt, T i
	var bu, bv, bw, bx, x, o, by, f, bz, bA, bB, bC, bD, bE, V, bF i
	var y, bG, W, bH i
	var bI, bJ, bK, X, Y, bL j
	_ = aQ
	q = 0
	Z = m.G0
	c = Z - 432
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(q)
	*I(p.Add(a, v(u(c))+128)) = q
	*I(p.Add(a, v(u(c))+124)) = 15060140
	*J(p.Add(a, v(u(c))+116)) = 0
	g = q
n:
	if u(g) < 12 {
		goto o
	}
	h = -80
p:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[13]))), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aa+z<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = d
	if d == 0 {
		goto q
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 244, 4)))
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(ac)
	A = 260
	*I(p.Add(a, v(u(c))+152)) = A
	*I(p.Add(a, v(u(c))+148)) = 16044116
	*I(p.Add(a, v(u(c))+144)) = A
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[14]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z<<3)), 10817872, 4)))
	*I(p.Add(a, v(u(c))+140)) = c + 160
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 244, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		goto r
	}
	*I(p.Add(a, v(u(c))+84)) = 878768
	*I(p.Add(a, v(u(c))+80)) = r
	Fn24116(m, l1, 1231, c+80)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
s:
	s = 0
h:
	av = i(*B(p.Add(a, v(u(c))+156)))
	if av != 1 {
		goto t
	}
	E = 0
	*I(p.Add(a, v(u(c))+152)) = E
	*B(p.Add(a, v(u(c))+156)) = b(E)
	aw = *I(p.Add(a, v(u(c))+140))
	Fn9058(m, aw)
	a = m.M
t:
	if s == 0 {
		goto d
	}
q:
	F = h + 8
	if F != 0 {
		h = F
		goto p
	}
	G = *I(p.Add(a, v(u(l0))+20))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	*I(p.Add(a, v(u(c))+136)) = l
	if l == 0 {
		P = G
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 244, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto u
	}
	*I(p.Add(a, v(u(c))+36)) = 878768
	*I(p.Add(a, v(u(c))+32)) = 766326
	Fn24116(m, l1, 1231, c+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	x = 1
j:
	o = 0
v:
	if 11 < u(o) {
		y = x
		goto e
	}
	by = *I(p.Add(a, v(u(l0))+20))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(by+o<<2)), 0, 4)))
	*I(p.Add(a, v(u(c))+136)) = f
	if f == 0 {
		goto k
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 103, 1))))
	if bz != 1 {
		goto k
	}
	bA = *I(p.Add(a, u(f)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 28, 4)))
	m.T0[bB].(func(*base.Module, i))(m, f)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
k:
	o = o + 1
	goto v
e:
	bG = i(*B(p.Add(a, v(u(c))+132)))
	if bG != 1 {
		goto w
	}
	W = 0
	*I(p.Add(a, v(u(c))+128)) = W
	*B(p.Add(a, v(u(c))+132)) = b(W)
	bH = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, bH)
	a = m.M
w:
	m.G0 = c + 432
	return y
a:
	bD = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))))
	if bE != 1 {
		goto x
	}
	V = 0
	*I(p.Add(a, v(u(c))+128)) = V
	*B(p.Add(a, v(u(c))+132)) = b(V)
	bF = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, bF)
	a = m.M
x:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	return 0
f:
	g = g + 1
	goto n
y:
	bt = *I(p.Add(a, v(u(c))+136))
	T = 0
	bu = Fn9863(m, bt, l1, 15, T, T)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto z
	}
	y = 1
	goto e
o:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	S = g << 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(bn+S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = e
	if e == 0 {
		goto f
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 103, 1))))
	if bo != 0 {
		goto f
	}
	bp = *I(p.Add(a, u(e)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 44, 4)))
	br = m.T0[bq].(func(*base.Module, i, i, i) i)(m, e, l1, c+136)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto y
	}
	goto d
b:
	as = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))))
	if at != 1 {
		goto A
	}
	D = 0
	*I(p.Add(a, v(u(c))+152)) = D
	*B(p.Add(a, v(u(c))+156)) = b(D)
	au = *I(p.Add(a, v(u(c))+140))
	Fn9058(m, au)
	a = m.M
A:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
r:
	aj = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 144, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, d, c+140)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn26966(m, ab, 64, l2+ad, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	C = 1
	if an == 0 {
		s = C
		goto h
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1434, 1))))
	if ap&96 == 0 {
		goto B
	}
	*I(p.Add(a, v(u(c))+112)) = r
	Fn24116(m, l1, 1648, c+112)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto s
B:
	*I(p.Add(a, v(u(c))+96)) = r
	Fn24117(m, l1, 1647, c+96)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	s = C
	goto h
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	*I(p.Add(a, v(u(c))+136)) = n
	if n == 0 {
		goto l
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 244, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, n)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto C
	}
	*I(p.Add(a, v(u(c))+4)) = 878768
	*I(p.Add(a, u(c))) = 838659
	Fn24116(m, l1, 1231, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
u:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(H)
	*I(p.Add(a, v(u(c))+172)) = H
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	K = *I(p.Add(a, v(u(c))+136))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 144, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i) i)(m, K, c+116)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aH = Fn26966(m, aG, 128, c+160, aE)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH == 0 {
		goto m
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1434, 1))))
	if aJ&96 == 0 {
		goto D
	}
	*I(p.Add(a, v(u(c))+64)) = 766326
	Fn24116(m, l1, 1648, c+64)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	t = 7
E:
	w = 1
	a3 = i(*B(p.Add(a, v(u(c))+176)))
	if a3 != w {
		goto F
	}
	a4 = *I(p.Add(a, v(u(c))+160))
	Fn9058(m, a4)
	a = m.M
F:
	if t == 7 {
		x = w
		goto j
	}
	if t != 0 {
		y = w
		goto e
	}
	a5 = *I(p.Add(a, v(u(l0))+20))
	P = a5
	goto i
G:
	a1 = i(*B(p.Add(a, v(u(c))+156)))
	if a1 != 1 {
		goto H
	}
	O = 0
	*I(p.Add(a, v(u(c))+152)) = O
	*B(p.Add(a, v(u(c))+156)) = b(O)
	a2 = *I(p.Add(a, v(u(c))+140))
	Fn9058(m, a2)
	a = m.M
H:
	t = 0
	goto E
c:
	aY = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))))
	if aZ != 1 {
		goto I
	}
	a0 = *I(p.Add(a, v(u(c))+160))
	Fn9058(m, a0)
	a = m.M
I:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
m:
	L = 0
	*B(p.Add(a, v(u(c))+156)) = b(L)
	*I(p.Add(a, v(u(c))+152)) = L
	*J(p.Add(a, v(u(c))+140)) = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17820912, 4)))
	*I(p.Add(a, v(u(c))+148)) = aM
	aN = *I(p.Add(a, v(u(c))+160))
	aO = *I(p.Add(a, v(u(c))+164))
	aP = *I(p.Add(a, v(u(c))+168))
	aQ = Fn28767(m, c+140, aN, aO, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto g
	}
	aS = Fn11009(m, c+140)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto g
	}
	Fn25207(m, l2, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	goto G
D:
	*I(p.Add(a, v(u(c))+48)) = 766326
	Fn24117(m, l1, 1647, c+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	goto m
g:
	aV = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))))
	if aW != 1 {
		goto J
	}
	N = 0
	*I(p.Add(a, v(u(c))+152)) = N
	*B(p.Add(a, v(u(c))+156)) = b(N)
	aX = *I(p.Add(a, v(u(c))+140))
	Fn9058(m, aX)
	a = m.M
J:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto c
l:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 72, 4)))
	x = base.B2i32(bm == 3)
	goto j
C:
	Q = *I(p.Add(a, v(u(c))+136))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 132, 4)))
	X = m.T0[bc].(func(*base.Module, i) j)(m, Q)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Y = -65536
	if v(Y) < v(X+Y) {
		goto K
	}
	R = *I(p.Add(a, v(u(c))+136))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 144, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i) i)(m, R, c+116)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn11009(m, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = bi
	*I(p.Add(a, v(u(c))+16)) = 838659
	Fn24116(m, l1, 1231, c+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto d
K:
	*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 220, 4))) = u(X)
	goto l
z:
	bw = *I(p.Add(a, v(u(l0))+20))
	bx = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(bw+S)), 0, 4))) = bx
	goto f
}
func Fn28644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, q, y, Q, aH, A, aI, R, aa, aJ, aK, aL, aM, aN, n, aO i
	var aP, aQ, C, r, aR, aS, aT, D, ab, ac, ad, aU, E, aV, aW, aX i
	var aY, aZ, a0, ae, l, a1, a2, af, a3, a4, ag, a5, ah, ai, aj, a6 i
	var a7, a8, a9, ba, bb, ak, al, bc, G, bd, be, bf, bg, bh, bi, bj i
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, e, d, bB, c, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var bN, am, bO, bP, bQ, bR, bS, x, bT, g, an, bU, K, bV, ao, ap i
	var L, z, bW, T, N, aq, bX, U, V, bY, W, ar, bZ, as, b0, at i
	var b1, au, av, b2, aw, ax, ay, b3, b4, b5, b6, b7, b8, b9, ca, cb i
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, O, w, az i
	var cp, X, aA, aB, Y, cq, aC, P, cr, Z, cs, ct, aD, cu, o i
	var s, cv, cw, t, cx, cy, cz, cA, cB, cC, cD j
	var aE, aF f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aK, aL, aN, aX, aY, a7, a8, ba, bw, bx, bE, bL, ci, cj, cm, co
	aG = m.G0
	q = aG - 16
	m.G0 = q
	y = 1
	if l1 == 44 {
		goto p
	}
	if l1 != 27 {
		o = y
		goto b
	}
	Q = 0
	if l2 == Q {
		A = Q
		goto q
	}
	aH = Fn9478(m, l2)
	a = m.M
	A = aH
q:
	if l3 == 0 {
		R = Q
		goto r
	}
	aI = Fn9478(m, l3)
	a = m.M
	R = aI
r:
	if A != 0 {
		goto s
	}
	aa = 2034
	if l0 == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = aa
	aJ = *I(p.Add(a, base.MemoryEA(m, 14841960, 0, 4)))
	aK = Fn9472(m, l0+85, aJ)
	a = m.M
	aL = Fn9472(m, l0+597, 1081172)
	a = m.M
u:
	o = y
b:
	m.G0 = q + 16
	return o
g:
	d = Fn52206(m, 32, 1040)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto v
	}
	if d == 0 {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	c = d + 8
	bC = Fn9646(m, c, l2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto h
	}
	bE = Fn9646(m, d+20, l3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto x
	}
y:
	bR = Fn12247(m, e, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = bR
	x = Fn12247(m, e, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = x
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if g == 0 {
		goto c
	}
	an = base.I32_popcnt(g)
	if 1 < u(an) {
		goto z
	}
	K = (g + -1) & x
i:
	bV = *I(p.Add(a, u(e)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bV+K<<2)), 0, 4)))
	if ao == 0 {
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if ap == 0 {
		goto c
	}
	L = ap
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if z == x {
		goto B
	}
	if 1 < u(an) {
		goto C
	}
	T = z & (g + -1)
j:
	if T == K {
		goto k
	}
c:
	aE = *F(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	b2 = *I(p.Add(a, v(u(e))+20))
	aF = base.F32_convert_i32_u(b2 + 1)
	if g == 0 {
		goto D
	}
	if base.F32_lt(base.F32_mul(aE, base.F32_convert_i32_u(g)), aF) == 0 {
		goto E
	}
D:
	aw = g<<1 | (base.B2i32(u(g) < 3) | base.B2i32(g&(g+-1) != 0))
	ax = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aF, aE)))
	if u(ax) < u(aw) {
		goto F
	}
	ay = ax
G:
	Fn28682(m, e, ay)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto H
	}
E:
	O = *I(p.Add(a, v(u(d))+4))
	w = *I(p.Add(a, v(u(e))+4))
	az = base.I32_popcnt(w)
	if 1 < u(az) {
		goto I
	}
	X = (w + -1) & O
l:
	aA = *I(p.Add(a, u(e)))
	aB = aA + X<<2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if Y != 0 {
		goto J
	}
	cq = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, u(d))) = cq
	*I(p.Add(a, v(u(e))+12)) = d
	*I(p.Add(a, u(aB))) = e + 12
	aC = *I(p.Add(a, u(d)))
	if aC == 0 {
		goto m
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	if 1 < u(az) {
		goto K
	}
	Z = P & (w + -1)
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+Z<<2)), 0, 4))) = d
m:
	ct = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = ct + 1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 24, 4)))
	*I(p.Add(a, v(u(aD))+24)) = cu + ab
	o = 0
	goto b
L:
	bA = *I(p.Add(a, v(u(l0))+844))
	*I(p.Add(a, base.MemoryEA(m, v(u(bA)), 16, 4))) = l
	e = l
	goto g
p:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	if ak != 0 {
		G = ak
		goto M
	}
	al = Fn52206(m, 108, 48)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+844)) = al
	G = al
M:
	switch bb + -1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	*I(p.Add(a, v(u(l0))+80)) = 2072
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 14842112, 4)))
	bw = Fn9465(m, l0+85, bv)
	a = m.M
	bx = 0
	by = i(*H(p.Add(a, k[15])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(by)
	bz = *I(p.Add(a, k[16]))
	*I(p.Add(a, v(u(l0))+597)) = bz
	o = y
	goto b
s:
	n = q + 7
	s = base.I64_extend_i32_u(A)
	if 250 < v(s) {
		goto Q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(s)
	C = 1
d:
	r = q + 7
	t = base.I64_extend_i32_u(R)
	if 250 < v(t) {
		goto R
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(t)
	D = 1
e:
	ab = A - n + R + (n + C) + (r + D - (q + 7))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	if ac != 0 {
		E = ac
		goto S
	}
	ad = Fn52206(m, 108, 48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+844)) = ad
	E = ad
S:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	if u(aV+ab) < 65537 {
		goto T
	}
	*I(p.Add(a, v(u(l0))+80)) = 2034
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 14841960, 4)))
	aX = Fn9465(m, l0+85, aW)
	a = m.M
	aY = 0
	aZ = i(*H(p.Add(a, k[15])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(aZ)
	a0 = *I(p.Add(a, k[16]))
	*I(p.Add(a, v(u(l0))+597)) = a0
	o = y
	goto b
t:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = aa
	aM = *I(p.Add(a, base.MemoryEA(m, 14841960, 0, 4)))
	aN = Fn9472(m, 18366176, aM)
	a = m.M
	goto u
Q:
	if !(65535 < v(s)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 2))) = h(s)
		aO = 252
		*B(p.Add(a, u(n))) = b(aO)
		C = 3
		goto d
	}
	if !(16777215 < v(s)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(s)
		aP = 253
		*B(p.Add(a, u(n))) = b(aP)
		cv = j(v(s) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))) = b(cv)
		cw = j(v(s) >> 8)
		*B(p.Add(a, v(u(n))+2)) = b(cw)
		C = 4
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 8))) = s
	aQ = 254
	*B(p.Add(a, u(n))) = b(aQ)
	C = 9
	goto d
R:
	if !(65535 < v(t)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 2))) = h(t)
		aR = 252
		*B(p.Add(a, u(r))) = b(aR)
		D = 3
		goto e
	}
	if !(16777215 < v(t)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))) = b(t)
		aS = 253
		*B(p.Add(a, u(r))) = b(aS)
		cx = j(v(t) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))) = b(cx)
		cy = j(v(t) >> 8)
		*B(p.Add(a, v(u(r))+2)) = b(cy)
		D = 4
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 8))) = t
	aT = 254
	*B(p.Add(a, u(r))) = b(aT)
	D = 9
	goto e
a:
	return 0
T:
	ae = *I(p.Add(a, v(u(E))+16))
	if ae != 0 {
		e = ae
		goto g
	}
	l = Fn9013(m, 28, 9685386)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if l == 0 {
		goto U
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 8))) = 4575657221408423936
	a2 = 0
	*I(p.Add(a, v(u(l))+12)) = a2
	*J(p.Add(a, u(l))) = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18366156, 4)))
	*I(p.Add(a, v(u(l))+16)) = af
	*I(p.Add(a, v(u(l))+8)) = af
	Fn28682(m, l, 10)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto V
	}
	goto L
U:
	ai = 0
	*I(p.Add(a, v(u(E))+16)) = ai
	aj = 2008
	if l0 == ai {
		goto W
	}
	*I(p.Add(a, v(u(l0))+80)) = aj
	a6 = *I(p.Add(a, base.MemoryEA(m, 14841856, 0, 4)))
	a7 = Fn9472(m, l0+85, a6)
	a = m.M
	a8 = Fn9472(m, l0+597, 1081172)
	a = m.M
X:
	o = y
	goto b
V:
	a4 = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	ag = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn28674(m, a5)
	a = m.M
	ah = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = ag
	if ah == ag {
		goto Y
	}
	Fn9058(m, ah)
	a = m.M
Y:
	Fn9016(m, l)
	a = m.M
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
W:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = aj
	a9 = *I(p.Add(a, base.MemoryEA(m, 14841856, 0, 4)))
	ba = Fn9472(m, 18366176, a9)
	a = m.M
	goto X
P:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	Fn9058(m, bp)
	a = m.M
	bq = 0
	br = *I(p.Add(a, base.MemoryEA(m, 0, 18366156, 4)))
	bs = Fn52209(m, br, l3, 8)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, v(u(l0))+844))
	*I(p.Add(a, base.MemoryEA(m, v(u(bu)), 96, 4))) = bs
	o = bq
	goto b
O:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 88, 4)))
	Fn9058(m, bj)
	a = m.M
	bk = 0
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 18366156, 4)))
	bm = Fn52209(m, bl, l3, 8)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, v(u(l0))+844))
	*I(p.Add(a, base.MemoryEA(m, v(u(bo)), 88, 4))) = bm
	o = bk
	goto b
N:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 80, 4)))
	Fn9058(m, bd)
	a = m.M
	be = 0
	bf = *I(p.Add(a, base.MemoryEA(m, 0, 18366156, 4)))
	bg = Fn52209(m, bf, l3, 8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(l0))+844))
	*I(p.Add(a, base.MemoryEA(m, v(u(bi)), 80, 4))) = bg
	o = be
	goto b
f:
	bQ = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
w:
	am = Fn9036(m, 4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 9706628
	Fn9040(m, am, 9706744, 3542)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto a
h:
	bK = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	if bK == 0 {
		goto Z
	}
	m.ExcPending = 1
	goto f
x:
	bG = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < bH {
		goto aa
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	bJ = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto h
Z:
	m.G0 = q
	bL = Fn9042(m, i(cB))
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto f
	}
	Fn9043(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto f
	}
	goto y
o:
	goto a
ab:
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < cb {
		goto ac
	}
	cc = *I(p.Add(a, v(u(c))+12))
	cd = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
ac:
	ce = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ce {
		goto ad
	}
	cf = *I(p.Add(a, u(c)))
	cg = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
ad:
	Fn9058(m, d)
	a = m.M
	if l0 == 0 {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 2060
	ch = *I(p.Add(a, base.MemoryEA(m, 0, 14842064, 4)))
	ci = Fn9465(m, l0+85, ch)
	a = m.M
	cj = 0
	ck = i(*H(p.Add(a, k[15])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(ck)
	cl = *I(p.Add(a, k[16]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 597, 4))) = cl
	o = 1
	goto b
z:
	if u(x) < u(g) {
		K = x
		goto i
	}
	bU = base.I32_rem_u_s(x, g)
	K = bU
	goto i
k:
	av = *I(p.Add(a, u(L)))
	if av != 0 {
		L = av
		goto A
	}
	goto c
B:
	N = L + 8
	aq = 0
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if U < aq {
		goto af
	}
	V = U
ag:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if W < 0 {
		goto ah
	}
	ar = W
ai:
	if V != ar {
		au = aq
		goto aj
	}
	bZ = *I(p.Add(a, u(N)))
	if U < 0 {
		goto ak
	}
	as = N
al:
	b0 = *I(p.Add(a, u(c)))
	if W < 0 {
		goto am
	}
	at = c
an:
	b1 = Fn9463(m, as, at, V)
	a = m.M
	au = base.B2i32(b1 == 0)
aj:
	if au != 0 {
		goto ab
	}
	goto k
C:
	if u(z) < u(g) {
		T = z
		goto j
	}
	bW = base.I32_rem_u_s(z, g)
	T = bW
	goto j
af:
	V = bX
	goto ag
ah:
	ar = bY
	goto ai
ak:
	as = bZ
	goto al
am:
	at = b0
	goto an
H:
	b4 = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < b5 {
		goto ao
	}
	b6 = *I(p.Add(a, v(u(c))+12))
	b7 = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
ao:
	b8 = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < b8 {
		goto ap
	}
	b9 = *I(p.Add(a, u(c)))
	ca = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
ap:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto a
F:
	ay = aw
	goto G
ae:
	cm = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = 2060
	cn = *I(p.Add(a, k[17]))
	co = Fn9465(m, 18366176, cn)
	a = m.M
	o = 1
	goto b
I:
	if u(O) < u(w) {
		X = O
		goto l
	}
	cp = base.I32_rem_u_s(O, w)
	X = cp
	goto l
J:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(d))) = cs
	*I(p.Add(a, u(Y))) = d
	goto m
K:
	if u(P) < u(w) {
		Z = P
		goto n
	}
	cr = base.I32_rem_u_s(P, w)
	Z = cr
	goto n
}
func Fn35157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bJ, b, bK, bL, bM, bN, bO, bP, bQ, bR, bS, at, bT, X, z, A i
	var bU, bV, aQ, o, bW, bX, aR, au, bY, bZ, aS, av, b0, b1, b2, aw i
	var ax, Y, k, b3, b4, b5, b6, Z, b7, aT, B, aU, aV, aW, ay, az i
	var q, l, ae, e, f, b8, aX, C, b9, ca, aY, E, cb, aZ, cc, a0 i
	var F, cd, ce, a1, G, cf, cg, a2, H, ch, aA, ci, a3, K, cj, ck i
	var a4, L, cl, aB, af, ag, a5, a6, cm, aC, cn, a7, aD, aE, co, a8 i
	var ah, aa, ai, cp, a9, ba, cq, aF, cr, bb, bc, bd, be, cs, aG, ct i
	var aH, cu, r, c, cv, aj, bf, ak, cw, bg, N, cx, bh, bi, al, bj i
	var am, cy, bk, O, cz, bl, bm, ab, cA, bn, P, bo, bp, bq, aI, s i
	var aJ, an, n, g, h, cB, br, Q, cC, cD, bs, R, cE, bt, cF, bu i
	var S, cG, cH, bv, T, cI, cJ, bw, U, cK, aK, cL, bx, V, cM, cN i
	var by, W, cO, aL, ao, ap, cP, cQ, cR, cS, cT, cU, cV i
	var bz, cW j
	var cX, cY, cZ, c0, c1, c2, c3, aq, bA, c4, aM, c5, bB, c6, aN, bC d
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm d
	var dn, ar, as, do, dp, bD, bE, aO, aP, dq, dr, ds, dt, du, dv, dw d
	var bF, bG, dx, dy, dz, bH, bI, ac, ad, dA, dB, dC, dD, dE, dF, dG d
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW d
	var dX, dY, dZ, t, w, x, y d
	_, _, _ = b1, cS, cU
	bJ = m.G0
	b = bJ - 64
	m.G0 = b
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bL = *I(p.Add(a, v(u(l0))+4))
	Fn35173(m, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	if bL == bK {
		goto f
	}
	bN = *I(p.Add(a, u(l0)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 44, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	if bP != 1 {
		goto p
	}
	bR = *I(p.Add(a, v(u(l0))+4))
	Fn35160(m, bR, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
f:
	m.G0 = b + 64
	return
c:
	return
p:
	at = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = at
	*J(p.Add(a, v(u(b))+36)) = 0
	bT = *I(p.Add(a, v(u(l0))+4))
	X = bT
	z = at
	A = at
q:
	bU = *I(p.Add(a, v(u(l0))+8))
	if X == bU {
		goto r
	}
	bz = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = bz
	*J(p.Add(a, v(u(b))+8)) = bz
	*I(p.Add(a, u(b))) = 10841392
	bV = m.G0
	aQ = 16
	o = bV - aQ
	m.G0 = o
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = cX
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	*D(p.Add(a, u(o))) = cY
	Fn29842(m, o+8, o)
	a = m.M
	cZ = *D(p.Add(a, v(u(o))+8))
	*D(p.Add(a, v(u(b))+8)) = cZ
	c0 = *D(p.Add(a, u(o)))
	*D(p.Add(a, v(u(b))+16)) = c0
	m.G0 = o + aQ
	c1 = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = c1
	c2 = Fn29898(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+48)) = c2
	bX = m.G0
	aR = 16
	au = bX - aR
	m.G0 = au
	bY = Fn29441(m, b+56, b+48, au+15)
	a = m.M
	m.G0 = au + aR
	if bY == 0 {
		goto s
	}
	aw = 1
	ax = A
g:
	X = X + 24
	z = aw
	A = ax
	goto q
t:
	cU = Fn30377(m, b+36)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto c
	}
	goto f
a:
	cR = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cS = Fn30377(m, b+36)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto c
	}
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto c
r:
	Y = *I(p.Add(a, v(u(b))+40))
	k = *I(p.Add(a, v(u(b))+36))
	if Y-k != 24 {
		goto u
	}
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	bA = d(1.5707963267948966)
	if z&1 == 0 {
		aM = bA
		goto v
	}
	c4 = Fn29898(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aM = c4
v:
	if A&1 == 0 {
		goto w
	}
	t = aq
	w = bA
	x = aM
	y = aq
b:
	*D(p.Add(a, v(u(b))+24)) = w
	*D(p.Add(a, v(u(b))+16)) = t
	*D(p.Add(a, v(u(b))+8)) = x
	*D(p.Add(a, u(b))) = y
	Fn35187(m, b, l1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn35188(m, b, l1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto t
s:
	c3 = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+56)) = c3
	*J(p.Add(a, v(u(b))+48)) = 4609753056924675352
	bZ = m.G0
	aS = 16
	av = bZ - aS
	m.G0 = av
	b0 = Fn29441(m, b+56, b+48, av+15)
	a = m.M
	m.G0 = av + aS
	if b0 != 0 {
		aw = z
		ax = 1
		goto g
	}
	b1 = Fn34160(m, b+36, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aw = z
	ax = A
	goto g
u:
	if k != Y {
		goto x
	}
	bB = d(1.5707963267948966)
	if z&1 == 0 {
		aN = bB
		goto y
	}
	c6 = Fn29898(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aN = c6
y:
	bC = d(0)
	if A&1 == 0 {
		goto z
	}
	t = bC
	w = bB
	x = aN
	y = d(0)
	goto b
w:
	c5 = Fn29898(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	t = aq
	w = c5
	x = aM
	y = aq
	goto b
x:
	Z = k + 24
	if Z != Y {
		goto A
	}
	af = k
	ag = k
d:
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	*D(p.Add(a, u(b))) = base.F64_sub(ar, as)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 4614256656552045848
	a5 = b + 56
	a6 = 0
	cm = m.G0
	aC = cm - 16
	m.G0 = aC
	do = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8)))
	dp = *D(p.Add(a, u(b)))
	if base.F64_lt(do, dp) == a6 {
		a7 = a6
		goto B
	}
	cn = Fn29441(m, b, a5, aC+15)
	a = m.M
	a7 = cn ^ 1
B:
	m.G0 = aC + 16
	if a7 == 0 {
		ac = ar
		ad = as
		goto h
	}
	aD = *I(p.Add(a, v(u(b))+36))
	aE = *I(p.Add(a, v(u(b))+40))
	co = base.I32_div_s(aE-aD, i(24))
	if aE == aD {
		goto C
	}
	a8 = 62 - base.I32_clz(co)<<1
D:
	Fn35200(m, aD, aE, a8, 1)
	a = m.M
	ah = *I(p.Add(a, v(u(b))+36))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 32, 8)))
	bE = *D(p.Add(a, v(u(ah))+8))
	*D(p.Add(a, u(b))) = base.F64_sub(bD, bE)
	aa = ah + 48
	ai = ah
	aO = bE
	aP = bD
E:
	cp = *I(p.Add(a, v(u(b))+40))
	if aa == cp {
		goto F
	}
	dq = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	dr = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 8)))
	*D(p.Add(a, v(u(b))+56)) = base.F64_sub(dq, dr)
	a9 = b + 56
	ba = 0
	cq = m.G0
	aF = cq - 16
	m.G0 = aF
	ds = *D(p.Add(a, u(b)))
	dt = *D(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8)))
	if base.F64_lt(ds, dt) == ba {
		bb = ba
		goto G
	}
	cr = Fn29441(m, a9, b, aF+15)
	a = m.M
	bb = cr ^ 1
G:
	m.G0 = aF + 16
	if bb == 0 {
		bF = aO
		bG = aP
		goto H
	}
	du = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, u(b))) = du
	dv = *D(p.Add(a, v(u(aa))+8))
	dw = *D(p.Add(a, v(u(ai))+32))
	bF = dw
	bG = dv
H:
	bc = 24
	aa = aa + bc
	ai = ai + bc
	aO = bF
	aP = bG
	goto E
z:
	c7 = Fn29898(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	t = bC
	w = c7
	x = aN
	y = d(0)
	goto b
A:
	b7 = m.G0
	aT = 16
	B = b7 - aT
	m.G0 = B
	c8 = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8))) = c8
	c9 = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, u(B))) = c9
	aU = Fn29584(m, B+8, B)
	a = m.M
	m.G0 = B + aT
	if aU != 0 {
		goto I
	}
	aV = k
J:
	if aU != 0 {
		goto K
	}
	aW = Z
L:
	ay = aV
	az = Z
	q = aW
i:
	l = ay
	ae = az
j:
	e = ae + 24
	if e == Y {
		af = l
		ag = q
		goto d
	}
	f = ae + 48
	if f != Y {
		goto M
	}
	b8 = m.G0
	aX = 16
	C = b8 - aX
	m.G0 = C
	da = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = da
	db = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, u(C))) = db
	b9 = Fn29584(m, C+8, C)
	a = m.M
	m.G0 = C + aX
	if b9 == 0 {
		goto N
	}
	af = e
	ag = q
	goto d
I:
	aV = Z
	goto J
K:
	aW = k
	goto L
M:
	cc = m.G0
	a0 = 16
	F = cc - a0
	m.G0 = F
	de = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = de
	df = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(F))) = df
	cd = Fn29584(m, F+8, F)
	a = m.M
	m.G0 = F + a0
	if cd == 0 {
		goto O
	}
	ce = m.G0
	a1 = 16
	G = ce - a1
	m.G0 = G
	dg = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = dg
	dh = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, u(G))) = dh
	cf = Fn29584(m, G+8, G)
	a = m.M
	m.G0 = G + a1
	cg = m.G0
	a2 = 16
	H = cg - a2
	m.G0 = H
	di = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = di
	dj = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, u(H))) = dj
	ch = Fn29584(m, H+8, H)
	a = m.M
	m.G0 = H + a2
	if cf != 0 {
		goto P
	}
	aA = l
Q:
	if ch == 0 {
		ay = aA
		az = f
		q = e
		goto i
	}
	l = aA
	ae = f
	goto j
N:
	ca = m.G0
	aY = 16
	E = ca - aY
	m.G0 = E
	dc = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = dc
	dd = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, u(E))) = dd
	cb = Fn29584(m, E+8, E)
	a = m.M
	m.G0 = E + aY
	if cb != 0 {
		goto R
	}
	aZ = e
S:
	af = l
	ag = aZ
	goto d
R:
	aZ = q
	goto S
O:
	ci = m.G0
	a3 = 16
	K = ci - a3
	m.G0 = K
	dk = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = dk
	dl = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, u(K))) = dl
	cj = Fn29584(m, K+8, K)
	a = m.M
	m.G0 = K + a3
	ck = m.G0
	a4 = 16
	L = ck - a4
	m.G0 = L
	dm = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = dm
	dn = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, u(L))) = dn
	cl = Fn29584(m, L+8, L)
	a = m.M
	m.G0 = L + a4
	if cj != 0 {
		goto T
	}
	aB = l
U:
	if cl == 0 {
		ay = aB
		az = f
		q = f
		goto i
	}
	l = aB
	ae = f
	goto j
P:
	aA = f
	goto Q
T:
	aB = e
	goto U
h:
	if z&A&1 == 0 {
		goto V
	}
	dA = Fn29898(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	t = ac
	w = d(1.5707963267948966)
	x = dA
	y = ad
	goto b
C:
	a8 = 0
	goto D
F:
	dx = *D(p.Add(a, u(b)))
	*D(p.Add(a, v(u(b))+56)) = dx
	*D(p.Add(a, u(b))) = base.F64_sub(base.F64_add(as, d(6.283185307179586)), ar)
	bd = b + 56
	be = 0
	cs = m.G0
	aG = cs - 16
	m.G0 = aG
	dy = *D(p.Add(a, u(b)))
	dz = *D(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8)))
	if base.F64_lt(dy, dz) == be {
		aH = be
		goto W
	}
	ct = Fn29441(m, bd, b, aG+15)
	a = m.M
	aH = ct ^ 1
W:
	m.G0 = aG + 16
	if aH != 0 {
		goto X
	}
	bH = as
Y:
	if aH != 0 {
		goto Z
	}
	bI = ar
aa:
	ac = bI
	ad = bH
	goto h
X:
	bH = aP
	goto Y
Z:
	bI = base.F64_add(aO, d(6.283185307179586))
	goto aa
V:
	r = *I(p.Add(a, v(u(b))+40))
	c = *I(p.Add(a, v(u(b))+36))
	if z&1 == 0 {
		goto ab
	}
	dB = Fn29898(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if c == r {
		bi = c
		goto k
	}
	aj = c
	bf = c
ac:
	ak = bf + 24
	if ak == r {
		bi = aj
		goto k
	}
	cw = m.G0
	bg = 16
	N = cw - bg
	m.G0 = N
	dC = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8))) = dC
	dD = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 8)))
	*D(p.Add(a, u(N))) = dD
	cx = Fn29584(m, N+8, N)
	a = m.M
	m.G0 = N + bg
	if cx != 0 {
		goto ad
	}
	bh = aj
ae:
	aj = bh
	bf = ak
	goto ac
ab:
	if A&1 == 0 {
		goto af
	}
	if c == r {
		bm = c
		goto l
	}
	al = c
	bj = c
ag:
	am = bj + 24
	if am == r {
		bm = al
		goto l
	}
	cy = m.G0
	bk = 16
	O = cy - bk
	m.G0 = O
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = dF
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8)))
	*D(p.Add(a, u(O))) = dG
	cz = Fn29584(m, O+8, O)
	a = m.M
	m.G0 = O + bk
	if cz != 0 {
		goto ah
	}
	bl = al
ai:
	al = bl
	bj = am
	goto ag
k:
	dE = *D(p.Add(a, base.MemoryEA(m, v(u(bi)), 16, 8)))
	t = ac
	w = dE
	x = dB
	y = ad
	goto b
ad:
	bh = ak
	goto ae
af:
	if c == r {
		goto m
	}
	ab = c + 24
	if ab == r {
		goto m
	}
	cA = m.G0
	bn = 16
	P = cA - bn
	m.G0 = P
	dI = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8))) = dI
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, u(P))) = dJ
	bo = Fn29584(m, P+8, P)
	a = m.M
	m.G0 = P + bn
	if bo != 0 {
		goto aj
	}
	bp = c
ak:
	if bo != 0 {
		goto al
	}
	bq = ab
am:
	aI = ab
	s = bq
	aJ = bp
n:
	an = aI
	n = aJ
o:
	g = an + 24
	if g == r {
		ao = s
		ap = n
		goto e
	}
	h = an + 48
	if h != r {
		goto an
	}
	cB = m.G0
	br = 16
	Q = cB - br
	m.G0 = Q
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8))) = dK
	dL = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, u(Q))) = dL
	cC = Fn29584(m, Q+8, Q)
	a = m.M
	m.G0 = Q + br
	if cC == 0 {
		goto ao
	}
	ao = s
	ap = g
e:
	dY = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 8)))
	dZ = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 8)))
	t = ac
	w = dY
	x = dZ
	y = ad
	goto b
l:
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(bm)), 16, 8)))
	t = ac
	w = d(1.5707963267948966)
	x = dH
	y = ad
	goto b
ah:
	bl = am
	goto ai
m:
	ao = c
	ap = c
	goto e
aj:
	bp = ab
	goto ak
al:
	bq = c
	goto am
an:
	cF = m.G0
	bu = 16
	S = cF - bu
	m.G0 = S
	dO = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8))) = dO
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, u(S))) = dP
	cG = Fn29584(m, S+8, S)
	a = m.M
	m.G0 = S + bu
	if cG == 0 {
		goto ap
	}
	cH = m.G0
	bv = 16
	T = cH - bv
	m.G0 = T
	dQ = *D(p.Add(a, v(u(h))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8))) = dQ
	dR = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, u(T))) = dR
	cI = Fn29584(m, T+8, T)
	a = m.M
	m.G0 = T + bv
	cJ = m.G0
	bw = 16
	U = cJ - bw
	m.G0 = U
	dS = *D(p.Add(a, v(u(g))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8))) = dS
	dT = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, u(U))) = dT
	cK = Fn29584(m, U+8, U)
	a = m.M
	m.G0 = U + bw
	if cI != 0 {
		goto aq
	}
	aK = n
ar:
	if cK == 0 {
		aI = h
		s = g
		aJ = aK
		goto n
	}
	an = h
	n = aK
	goto o
ao:
	cD = m.G0
	bs = 16
	R = cD - bs
	m.G0 = R
	dM = *D(p.Add(a, v(u(g))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8))) = dM
	dN = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, u(R))) = dN
	cE = Fn29584(m, R+8, R)
	a = m.M
	m.G0 = R + bs
	if cE != 0 {
		goto as
	}
	bt = g
at:
	ao = bt
	ap = n
	goto e
as:
	bt = s
	goto at
ap:
	cL = m.G0
	bx = 16
	V = cL - bx
	m.G0 = V
	dU = *D(p.Add(a, v(u(g))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8))) = dU
	dV = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, u(V))) = dV
	cM = Fn29584(m, V+8, V)
	a = m.M
	m.G0 = V + bx
	cN = m.G0
	by = 16
	W = cN - by
	m.G0 = W
	dW = *D(p.Add(a, v(u(h))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8))) = dW
	dX = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	*D(p.Add(a, u(W))) = dX
	cO = Fn29584(m, W+8, W)
	a = m.M
	m.G0 = W + by
	if cM != 0 {
		goto au
	}
	aL = n
av:
	if cO == 0 {
		aI = h
		s = h
		aJ = aL
		goto n
	}
	an = h
	n = aL
	goto o
aq:
	aK = h
	goto ar
au:
	aL = g
	goto av
}
func Fn36731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, b, aX, aY, aZ, a0, W, y, z, a1, A, B, X, a2, a3, a4 i
	var a5, Y, g, a6, a7, a8, Z, a9, aa, h, ba, bb, ab, ac, bc, ad i
	var bd, ae, be, bf, bg, bh, af, bi, C, bj, bk, bl, bm, k, ag, ah i
	var ai, D, aj, bn, E, ak, al, bo, bp, bq, br, bs, am, bt, an, bu i
	var ao, bv, ap, bw, c, l, bx, by, n, bz, F, d, o, bA, bB, aq i
	var bC, bD, bE, q, bF, ar, bG, bH, bI, bJ, r, bK, as, at, bL, bM i
	var s, t, au, av, G, bN, aw, bO, ax, bP, bQ, ay, az, H, bR, aA i
	var bS, bT, bU, bV, bW, K, aB, aC, aD, L, aE, bX, N, aF, aG, bY i
	var aH, bZ, b0, b1, b2, w, b3, O, b4, aI, P, aJ, b5, b6, b7, x i
	var aK, aL, aM, Q, aN, b8, R, aO, aP, b9, S, aQ, aR, aS, T, aT i
	var ca, U, aU, aV, cb i
	var cc, cd, e, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, f, co, cp j
	var cq, cr, V, cs, ct, cu, cv, cw, cx j
	_, _, _, _, _ = be, bx, by, bA, bB
	aW = m.G0
	b = aW - 272
	m.G0 = b
	aX = Fn36761(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = 10887952
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8))) = 236223201607
	*I(p.Add(a, v(u(b))+196)) = 742255
	*I(p.Add(a, v(u(b))+192)) = 246186
	Fn36717(m, b+192)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = W
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cd | 2199023255552
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if y != 0 {
		goto j
	}
	z = -1
k:
	if y == 0 {
		A = -1
		goto l
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	A = a1
l:
	e = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8))) = e
	*J(p.Add(a, v(u(b))+256)) = e
	*J(p.Add(a, v(u(b))+248)) = e
	*J(p.Add(a, v(u(b))+240)) = e
	*J(p.Add(a, v(u(b))+232)) = e
	*J(p.Add(a, v(u(b))+224)) = e
	*J(p.Add(a, v(u(b))+216)) = e
	*J(p.Add(a, v(u(b))+208)) = e
	*I(p.Add(a, v(u(b))+204)) = l0
	*I(p.Add(a, v(u(b))+200)) = A
	*I(p.Add(a, v(u(b))+196)) = l0
	*I(p.Add(a, v(u(b))+192)) = z
	B = z
	X = A
m:
	if B == X {
		goto b
	}
	*I(p.Add(a, v(u(b))+168)) = B
	a2 = *I(p.Add(a, v(u(b))+196))
	*I(p.Add(a, v(u(b))+172)) = a2
	a3 = Fn36762(m, b+168)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn37013(m, b+88, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Y = -1
	g = Fn36762(m, b+168)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn36671(m, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 28, 4)))
	if Z == 0 {
		aa = Y
		goto n
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	aa = a9
n:
	h = Fn36670(m, g)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(h))+16)) = ce | 2199023255552
	*I(p.Add(a, v(u(b))+188)) = h
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	if bb != 0 {
		goto o
	}
	ab = -1
p:
	*I(p.Add(a, v(u(b))+184)) = ab
	ac = Fn36670(m, g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 28, 4)))
	if ad == 0 {
		ae = Y
		goto q
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	ae = bd
q:
	*I(p.Add(a, v(u(b))+180)) = ac
	*I(p.Add(a, v(u(b))+176)) = ae
	be = Fn37014(m, b+8, b+184, b+176)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn36670(m, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 28, 4)))
	if af != 0 {
		goto r
	}
	C = -1
s:
	bj = *I(p.Add(a, v(u(b))+88))
	if bj != aa {
		goto c
	}
	bk = *I(p.Add(a, v(u(b))+128))
	if bk != C {
		goto c
	}
	bl = *I(p.Add(a, v(u(b))+136))
	if C == bl {
		goto t
	}
	bm = *I(p.Add(a, v(u(b))+144))
	if bm != -1 {
		goto c
	}
t:
	k = b + 192
	ag = -1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if ah < ag {
		al = ag
		goto u
	}
	ai = ah + 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 8)))
	*J(p.Add(a, v(u(D))+16)) = cf | 2199023255552
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 28, 4)))
	if aj != 0 {
		goto v
	}
	E = 0
w:
	if ai < E {
		goto x
	}
	ak = E
y:
	al = ak
u:
	*I(p.Add(a, u(k))) = al
	bo = *I(p.Add(a, u(k)))
	bp = *I(p.Add(a, v(u(b))+200))
	B = bo
	X = bp
	goto m
a:
	return
i:
	a0 = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
j:
	z = W
	goto k
b:
	c = b + 88
	l = b + 192
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ck
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = cl
	cm = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, v(u(c))+8)) = cm
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = cn
	bx = Fn37017(m, b+120, b+224)
	a = m.M
	by = Fn37017(m, b+144, b+248)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+28))
	if n != 0 {
		goto z
	}
	F = -1
A:
	f = 4294967295
	*J(p.Add(a, v(u(b))+264)) = f
	*J(p.Add(a, v(u(b))+256)) = f
	*J(p.Add(a, v(u(b))+248)) = f
	*J(p.Add(a, v(u(b))+240)) = f
	*J(p.Add(a, v(u(b))+232)) = f
	*J(p.Add(a, v(u(b))+224)) = f
	*J(p.Add(a, v(u(b))+216)) = f
	*J(p.Add(a, v(u(b))+208)) = f
	*I(p.Add(a, v(u(b))+204)) = l0
	*I(p.Add(a, v(u(b))+200)) = F
	*I(p.Add(a, v(u(b))+196)) = l0
	*I(p.Add(a, v(u(b))+192)) = F
	d = b + 8
	o = b + 192
	co = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = co
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = cp
	cq = *J(p.Add(a, v(u(o))+8))
	*J(p.Add(a, v(u(d))+8)) = cq
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = cr
	bA = Fn37017(m, b+40, b+224)
	a = m.M
	bB = Fn37017(m, b+64, b+248)
	a = m.M
	aq = *I(p.Add(a, u(c)))
	bC = *I(p.Add(a, u(d)))
	if aq == bC {
		goto B
	}
	bD = *I(p.Add(a, v(u(c))+16))
	r = bD
d:
	bK = *I(p.Add(a, v(u(c))+24))
	if r == bK {
		goto C
	}
	as = 16
D:
	at = Fn36718(m, c+as)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = at
	bM = *I(p.Add(a, v(u(l0))+28))
	s = bM
	t = at
f:
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = V
	*J(p.Add(a, v(u(b))+200)) = V
	au = 0
	*I(p.Add(a, v(u(b))+192)) = au
	cs = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = cs | 2199023255552
	*I(p.Add(a, v(u(b))+12)) = l0
	if s != 0 {
		goto E
	}
	av = -1
F:
	*I(p.Add(a, v(u(b))+8)) = av
	G = s
G:
	if G == 0 {
		aw = -1
		goto H
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	aw = bN
H:
	bO = *I(p.Add(a, v(u(b))+8))
	if bO != aw {
		goto I
	}
	ax = Fn36728(m, b+192, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	if ax == 0 {
		goto g
	}
	Fn36729(m, l1, t)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
g:
	if ax != 0 {
		goto e
	}
	ct = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = ct | 2199023255552
	*I(p.Add(a, v(u(b))+196)) = l0
	ay = *I(p.Add(a, v(u(l0))+28))
	if ay != 0 {
		goto J
	}
	az = -1
K:
	*I(p.Add(a, v(u(b))+192)) = az
	H = ay
L:
	if H == 0 {
		aA = -1
		goto M
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	aA = bR
M:
	bS = *I(p.Add(a, v(u(b))+192))
	if bS == aA {
		goto e
	}
	bT = Fn36762(m, b+192)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn36737(m, l1, bT)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto e
	}
	K = b + 192
	aB = -1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aC < aB {
		aG = aB
		goto N
	}
	aD = aC + 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	*J(p.Add(a, v(u(L))+16)) = cu | 2199023255552
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	if aE != 0 {
		goto O
	}
	N = 0
P:
	if aD < N {
		goto Q
	}
	aF = N
R:
	aG = aF
N:
	*I(p.Add(a, u(K))) = aG
	bY = *I(p.Add(a, v(u(l0))+28))
	H = bY
	goto L
S:
	bq = Fn36762(m, b+192)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn37013(m, b+88, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cg = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+208)) = cg
	ch = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, v(u(b))+216)) = ch
	am = *I(p.Add(a, v(u(b))+104))
	*I(p.Add(a, v(u(b))+224)) = am
	bt = *I(p.Add(a, v(u(b))+108))
	*I(p.Add(a, v(u(b))+228)) = bt
	an = *I(p.Add(a, v(u(b))+112))
	*I(p.Add(a, v(u(b))+232)) = an
	bu = *I(p.Add(a, v(u(b))+116))
	*I(p.Add(a, v(u(b))+236)) = bu
	if am == an {
		goto T
	}
	ci = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+240)) = ci
T:
	ao = *I(p.Add(a, v(u(b))+128))
	*I(p.Add(a, v(u(b))+248)) = ao
	bv = *I(p.Add(a, v(u(b))+132))
	*I(p.Add(a, v(u(b))+252)) = bv
	ap = *I(p.Add(a, v(u(b))+136))
	*I(p.Add(a, v(u(b))+256)) = ap
	bw = *I(p.Add(a, v(u(b))+140))
	*I(p.Add(a, v(u(b))+260)) = bw
	if ao == ap {
		goto b
	}
	cj = *J(p.Add(a, v(u(b))+144))
	*J(p.Add(a, v(u(b))+264)) = cj
	goto b
o:
	ab = 0
	goto p
r:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	C = bi
	goto s
c:
	goto S
v:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	E = bn
	goto w
x:
	ak = ai
	goto y
z:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	F = bz
	goto A
B:
	bE = *I(p.Add(a, v(u(c))+8))
	if aq == bE {
		goto U
	}
	q = *I(p.Add(a, v(u(c))+16))
	bF = *I(p.Add(a, v(u(d))+16))
	if q != bF {
		r = q
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if ar != bG {
		r = q
		goto d
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if ar != bH {
		goto V
	}
U:
	s = n
	t = 0
	goto f
V:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if bI == bJ {
		s = n
		t = 0
		goto f
	}
	r = q
	goto d
C:
	as = 72
	goto D
E:
	av = au
	goto F
W:
	m.G0 = b + 272
	return
e:
	goto W
I:
	aH = Fn36762(m, b+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn36671(m, aH)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn37016(m, b0, b+4, b+192)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	w = Fn36670(m, aH)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	if O != 0 {
		goto X
	}
	aI = -1
Y:
	cv = *J(p.Add(a, v(u(w))+16))
	*J(p.Add(a, v(u(w))+16)) = cv | 2199023255552
	*I(p.Add(a, v(u(b))+92)) = w
	if O != 0 {
		goto Z
	}
	P = -1
aa:
	*I(p.Add(a, v(u(b))+88)) = P
	aJ = P
ab:
	if aJ == aI {
		goto ac
	}
	b5 = Fn36726(m, b+88)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn37016(m, b5, b+4, b+192)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	x = b + 88
	aK = -1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if aL < aK {
		aP = aK
		goto ad
	}
	aM = aL + 1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	*J(p.Add(a, v(u(Q))+16)) = cw | 2199023255552
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	if aN != 0 {
		goto ae
	}
	R = 0
af:
	if aM < R {
		goto ag
	}
	aO = R
ah:
	aP = aO
ad:
	*I(p.Add(a, u(x))) = aP
	b9 = *I(p.Add(a, u(x)))
	aJ = b9
	goto ab
J:
	az = 0
	goto K
O:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 4)))
	N = bX
	goto P
Q:
	aF = aD
	goto R
X:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	aI = b4
	goto Y
Z:
	P = 0
	goto aa
ac:
	S = b + 8
	aQ = -1
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if aR < aQ {
		aV = aQ
		goto ai
	}
	aS = aR + 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 8)))
	*J(p.Add(a, v(u(T))+16)) = cx | 2199023255552
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	if aT != 0 {
		goto aj
	}
	U = 0
ak:
	if aS < U {
		goto al
	}
	aU = U
am:
	aV = aU
ai:
	*I(p.Add(a, u(S))) = aV
	cb = *I(p.Add(a, v(u(l0))+28))
	G = cb
	goto G
ae:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	R = b8
	goto af
ag:
	aO = aM
	goto ah
aj:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 16, 4)))
	U = ca
	goto ak
al:
	aU = aS
	goto am
}
func Fn37722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bI, c, U, an, l, n, bJ, o, ao, K, bK, bL, ap, aq, L, bM i
	var ar, t, bN, as, bO, at, au, V, W, bP, av, X, Y, aw, ax, bQ i
	var bR, ay, q, Z, az, aA, aB, bS, bT, w, bU, bV, aa, aC, aD, bW i
	var bX, bY, aE, ab, bZ, aF, b0, N, O, aG, ac, ad, b1, b2, b3, b4 i
	var b5, b6, aH, b7, b8, aI, r, ae, aJ, aK, aL, b9, ca, x, cb, cc i
	var af, aM, aN, cd, ce, cf, aO, ag, cg, aP, ch, aQ, P, aR, Q, ah i
	var ci, cj, ck, cl, cm, cn, aS, co, y, cp, aT, k, cq, aU, cr, cs i
	var aV, z, ct, cu, aW, R, cv, aX, aY, cw, cx, aZ, a0, a1, cy, cz i
	var a2, a3, ai, S, aj, f, cA, cB, a4, a5, e, a6, cC, cD, cE, cF i
	var cG, cH, cI, cJ, cK, cL, a7, A, a8, cM, cN, a9, T, cO, cP, cQ i
	var cR, cS, cT, cU, cV, ak, g, cW, cX, cY, cZ, c0, c1, c2, al, c3 i
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, ba, C, bb, de, df, bc i
	var dg, dh, bd, E, be, di, dj, dk, dl, bf, F, bg, dm, dn, do, dp i
	var bh, G, bi, dq, dr, bj, ds, dt, bk, bl, du, bm, dv, bn, dw, bo i
	var dx, dy, bp, bq, br, bs, dz, bt, dA, bu, s i
	var bv, bw, bx, am, by, dB, bz, bA, bB, bC, dC, dD, dE, dF d
	var dG, dH, dI, dJ, bD, dK, dL, dM, bE, bF, bG, dN, bH j
	_, _ = cq, cv
	bI = m.G0
	c = bI - 400
	m.G0 = c
	U = 1
	an = 24
	l = l1 + an
	n = l2 + an
	bJ = m.G0
	o = bJ - 16
	m.G0 = o
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bv
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 8)))
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(o))) = bx
	if base.F64_lt(base.F64_sub(bw, bv), d(6.283185307179586)) == 0 {
		goto e
	}
	am = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	by = base.F64_sub(am, bx)
	if base.F64_lt(by, d(6.283185307179586)) == 0 {
		goto e
	}
	dB = Fn29993(m, o+8, o)
	a = m.M
	bz = *D(p.Add(a, v(u(o))+8))
	bA = base.F64_add(dB, bz)
	if base.F64_gt(bA, bw) == 0 {
		goto e
	}
	bB = base.F64_add(by, base.F64_add(bA, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(bB, am)), d(3.141592653589793)) != 0 {
		goto l
	}
	bC = bB
m:
	if base.F64_lt(bC, bz) != 0 {
		K = 1
		goto f
	}
e:
	ao = 1
	dC = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	dD = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	if base.F64_lt(dC, dD) != 0 {
		K = ao
		goto f
	}
	dE = *D(p.Add(a, v(u(l))+16))
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 8)))
	if base.F64_gt(dE, dF) != 0 {
		K = ao
		goto f
	}
	K = 0
f:
	m.G0 = o + 16
	if K != 0 {
		s = U
		goto b
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if bK&1 != 0 {
		s = U
		goto b
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if bL&1 != 0 {
		s = U
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aq = *I(p.Add(a, v(u(l0))+12))
	L = *I(p.Add(a, v(u(l0))+4))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	ar = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, v(u(l0))+8))
	bN = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 4)))
	bO = *I(p.Add(a, v(u(l1))+12))
	at = 20
	au = as + bO*at
	V = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = V
	W = *I(p.Add(a, v(u(au))+4))
	*I(p.Add(a, v(u(c))+392)) = W
	bP = *I(p.Add(a, v(u(l2))+12))
	av = as + bP*at
	X = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = X
	Y = *I(p.Add(a, v(u(av))+4))
	*I(p.Add(a, v(u(c))+384)) = Y
	aw = *I(p.Add(a, u(l2)))
	ax = *I(p.Add(a, u(l1)))
	bQ = *I(p.Add(a, v(u(l1))+72))
	*I(p.Add(a, v(u(c))+380)) = bQ
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	*I(p.Add(a, v(u(c))+376)) = bR
	ay = c + 392
	q = c + 372
	Z = c + 368
	az = c + 364
	aA = c + 380
	aB = c + 376
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bT = *I(p.Add(a, v(u(l1))+72))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bS + bT*w
	bU = *I(p.Add(a, u(ay)))
	bV = *I(p.Add(a, v(u(l1))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = bU + bV*w + w
	aa = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = aa + w
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aa
	aC = aa
n:
	aD = *I(p.Add(a, u(q)))
	bW = *I(p.Add(a, u(az)))
	if aD == bW {
		aE = aC
		goto o
	}
	bX = Fn32925(m, ax, aD, l1+w, n, t)
	a = m.M
	if bX != 0 {
		goto p
	}
	bY = *I(p.Add(a, u(Z)))
	aE = bY
o:
	*I(p.Add(a, u(q))) = aE
	N = 1
	*B(p.Add(a, v(u(c))+360)) = b(N)
	*I(p.Add(a, v(u(c))+356)) = V
	*I(p.Add(a, v(u(c))+352)) = W
	O = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = O
	Fn30113(m, c+348, N)
	a = m.M
	*I(p.Add(a, v(u(c))+372)) = O
	aG = O + 24
	*I(p.Add(a, v(u(c))+368)) = aG
	Fn30113(m, c+348, 1)
	a = m.M
	ac = O
	ad = aG
q:
	b1 = *I(p.Add(a, v(u(c))+364))
	if ad == b1 {
		s = N
		goto b
	}
	b2 = Fn32925(m, 0-ax, ac, l, n, t)
	a = m.M
	if b2 != 0 {
		s = N
		goto b
	}
	b3 = 0
	*B(p.Add(a, v(u(c))+312)) = b(b3)
	b4 = 1
	*B(p.Add(a, v(u(c))+308)) = b(b4)
	*I(p.Add(a, v(u(c))+304)) = V
	*I(p.Add(a, v(u(c))+300)) = W
	b5 = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = b5
	*I(p.Add(a, v(u(c))+292)) = ad
	*I(p.Add(a, v(u(c))+288)) = ac
	b6 = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = b6
	*I(p.Add(a, v(u(c))+280)) = l1
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = dG
	aH = L + 8
	dH = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = dH
	b7 = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+276)) = b7
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+272)) = b8
	aI = c + 384
	r = c + 268
	ae = c + 264
	aJ = c + 260
	aK = c + 276
	aL = c + 272
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	ca = *I(p.Add(a, v(u(l2))+72))
	x = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = b9 + ca*x
	cb = *I(p.Add(a, u(aI)))
	cc = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = cb + cc*x + x
	af = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(r))) = af + x
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = af
	aM = af
r:
	aN = *I(p.Add(a, u(r)))
	cd = *I(p.Add(a, u(aJ)))
	if aN == cd {
		aO = aM
		goto s
	}
	ce = Fn32925(m, aw, aN, l2+x, l, t)
	a = m.M
	if ce != 0 {
		goto t
	}
	cf = *I(p.Add(a, u(ae)))
	aO = cf
s:
	*I(p.Add(a, u(r))) = aO
	aQ = 1
	*B(p.Add(a, v(u(c))+256)) = b(aQ)
	*I(p.Add(a, v(u(c))+252)) = X
	*I(p.Add(a, v(u(c))+248)) = Y
	P = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = P
	Fn30113(m, c+244, aQ)
	a = m.M
	*I(p.Add(a, v(u(c))+268)) = P
	aR = P + 24
	*I(p.Add(a, v(u(c))+264)) = aR
	Fn30113(m, c+244, 1)
	a = m.M
	Q = P
	ah = aR
u:
	ci = *I(p.Add(a, v(u(c))+260))
	if ah == ci {
		goto h
	}
	cj = Fn32925(m, 0-aw, Q, n, l, t)
	a = m.M
	if cj != 0 {
		goto h
	}
	ck = *I(p.Add(a, v(u(l1))+12))
	cl = *I(p.Add(a, v(u(l2))+12))
	if ck != cl {
		goto g
	}
	cm = *I(p.Add(a, v(u(l1))+16))
	cn = *I(p.Add(a, v(u(l2))+16))
	if cm != cn {
		goto g
	}
	if bM&1 == 0 {
		goto g
	}
	aS = *I(p.Add(a, v(u(c))+272))
	co = *I(p.Add(a, v(u(c))+376))
	if aS == co+1 {
		bp = Q
		bq = aS
		goto i
	}
g:
	y = 0
	*B(p.Add(a, v(u(c))+208)) = b(y)
	*B(p.Add(a, v(u(c))+204)) = b(y)
	*I(p.Add(a, v(u(c))+200)) = X
	*I(p.Add(a, v(u(c))+196)) = Y
	cp = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = cp
	*I(p.Add(a, v(u(c))+188)) = ah
	*I(p.Add(a, v(u(c))+184)) = Q
	aT = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = aT
	*I(p.Add(a, v(u(c))+176)) = l2
	dI = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = dI
	dJ = *J(p.Add(a, u(aH)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = dJ
	k = c + 24
	bD = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = bD
	*J(p.Add(a, v(u(k))+8)) = bD
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 2))) = h(y)
	*I(p.Add(a, v(u(k))+32)) = -1
	*B(p.Add(a, v(u(k))+28)) = b(y)
	*I(p.Add(a, v(u(k))+24)) = y
	*I(p.Add(a, u(k))) = 10841392
	cq = Fn33658(m, c+64)
	a = m.M
	aU = -1
	*I(p.Add(a, v(u(c))+84)) = aU
	*I(p.Add(a, v(u(c))+68)) = ar
	*I(p.Add(a, v(u(c))+140)) = aU
	*I(p.Add(a, v(u(c))+136)) = aT
	*I(p.Add(a, v(u(c))+124)) = ar
	cr = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+80)) = cr
	dK = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = dK
	dL = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = dL
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	aV = c + 16
	z = Fn37673(m, c+280, c+176, k, L, t, aq)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto d
	}
	cu = m.G0
	aW = 16
	R = cu - aW
	m.G0 = R
	Fn33633(m, R+8, z)
	a = m.M
	dM = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8))) = dM
	cv = Fn33670(m, aV, cs)
	a = m.M
	m.G0 = R + aW
	aX = c + 8
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	aZ = cw + cx
	a0 = base.I32_div_u_s(aZ, i(26))
	a1 = aY + a0<<2
	cy = *I(p.Add(a, v(u(z))+8))
	if cy != aY {
		goto v
	}
	a2 = 0
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4))) = a2
	*I(p.Add(a, u(aX))) = a1
	bE = *J(p.Add(a, v(u(c))+16))
	bF = 32
	bG = j(v(bE) >> (uint(bF) % 64))
	dN = *J(p.Add(a, v(u(c))+8))
	bH = j(v(dN) >> (uint(bF) % 64))
	a3 = base.I32_wrap_i64(bH)
	ai = base.I32_wrap_i64(bG)
	S = base.I32_wrap_i64(bE)
x:
	aj = 0
y:
	f = ai + aj
	if f == a3 {
		goto a
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 4, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	e = a4 + a5*20
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	if a5 != a6 {
		goto z
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4)))
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 44, 4)))
	cF = m.T0[cE].(func(*base.Module, i) i)(m, e)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto d
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(f+56)), 0, 4)))
	if cH != 0 {
		goto a
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(f+112)), 0, 4)))
	if cI != cF+-2 {
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	cL = m.G0
	a7 = 32
	A = cL - a7
	m.G0 = A
	a8 = A + 16
	Fn29839(m, cJ, a8)
	a = m.M
	Fn29839(m, cK+-24, A)
	a = m.M
	cM = Fn29840(m, a8, A)
	a = m.M
	m.G0 = A + a7
	if cM == 0 {
		goto a
	}
	cN = m.G0
	a9 = 16
	T = cN - a9
	m.G0 = T
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8))) = 0
	cO = Fn29370(m, f+64, T+8)
	a = m.M
	m.G0 = T + a9
	if cO == 0 {
		goto a
	}
c:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bj = aj + 152
	if 3952-ai+dr != bj {
		aj = bj
		goto y
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	ai = ds
	S = S + 4
	goto x
b:
	m.G0 = c + 400
	return s
l:
	bC = am
	goto m
p:
	ab = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(q))) = ab + 24
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aF = 1
	*I(p.Add(a, u(aA))) = bZ + aF
	*I(p.Add(a, u(Z))) = ab
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	*I(p.Add(a, u(aB))) = b0 + aF
	aC = ab
	goto n
A:
	s = 0
	goto b
t:
	ag = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(r))) = ag + 24
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aP = 1
	*I(p.Add(a, u(aK))) = cg + aP
	*I(p.Add(a, u(ae))) = ag
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	*I(p.Add(a, u(aL))) = ch + aP
	aM = ag
	goto r
i:
	br = 24
	bs = bp + br
	*I(p.Add(a, v(u(c))+268)) = bs
	dz = *I(p.Add(a, v(u(c))+264))
	bt = dz + br
	*I(p.Add(a, v(u(c))+264)) = bt
	dA = *I(p.Add(a, v(u(c))+276))
	bu = 1
	*I(p.Add(a, v(u(c))+276)) = dA + bu
	Fn30113(m, c+244, bu)
	a = m.M
	*I(p.Add(a, v(u(c))+272)) = bq + 1
	Q = bs
	ah = bt
	goto u
a:
	bo = base.B2i32(f != a3) & base.B2i32(bG != bH)
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(bo)
	if bo != 0 {
		goto A
	}
	dx = *I(p.Add(a, v(u(c))+272))
	dy = *I(p.Add(a, v(u(c))+268))
	bp = dy
	bq = dx
	goto i
h:
	dt = *I(p.Add(a, v(u(c))+372))
	bk = 24
	bl = dt + bk
	*I(p.Add(a, v(u(c))+372)) = bl
	du = *I(p.Add(a, v(u(c))+368))
	bm = du + bk
	*I(p.Add(a, v(u(c))+368)) = bm
	dv = *I(p.Add(a, v(u(c))+380))
	bn = 1
	*I(p.Add(a, v(u(c))+380)) = dv + bn
	Fn30113(m, c+348, bn)
	a = m.M
	dw = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = dw + 1
	ac = bl
	ad = bm
	goto q
d:
	return 0
v:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a2 = cz + (aZ-a0*26)*152
	goto w
z:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	cR = Fn29296(m, cP, cQ+-24)
	a = m.M
	if cR == 0 {
		goto B
	}
	ak = 0
j:
	if ak == 0 {
		goto a
	}
	g = a4 + a6*20
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	cY = Fn29296(m, cW, cX+-24)
	a = m.M
	if cY == 0 {
		goto C
	}
	al = 0
k:
	if al == 0 {
		goto a
	}
	c3 = *I(p.Add(a, u(e)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 44, 4)))
	c5 = m.T0[c4].(func(*base.Module, i) i)(m, e)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto d
	}
	if c5 != 2 {
		goto c
	}
	c7 = *I(p.Add(a, u(g)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 44, 4)))
	c9 = m.T0[c8].(func(*base.Module, i) i)(m, g)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto d
	}
	if c9 != 2 {
		goto c
	}
	db = *I(p.Add(a, v(u(e))+4))
	dc = *I(p.Add(a, v(u(g))+4))
	dd = m.G0
	ba = 32
	C = dd - ba
	m.G0 = C
	bb = C + 16
	Fn29839(m, db, bb)
	a = m.M
	Fn29839(m, dc, C)
	a = m.M
	de = Fn29840(m, bb, C)
	a = m.M
	m.G0 = C + ba
	if de == 0 {
		goto D
	}
	df = *I(p.Add(a, v(u(e))+8))
	bc = -24
	dg = *I(p.Add(a, v(u(g))+8))
	dh = m.G0
	bd = 32
	E = dh - bd
	m.G0 = E
	be = E + 16
	Fn29839(m, df+bc, be)
	a = m.M
	Fn29839(m, dg+bc, E)
	a = m.M
	di = Fn29840(m, be, E)
	a = m.M
	m.G0 = E + bd
	if di == 0 {
		goto c
	}
	goto a
B:
	cS = *I(p.Add(a, v(u(e))+4))
	cT = Fn29296(m, f, cS)
	a = m.M
	if cT != 0 {
		ak = 1
		goto j
	}
	cU = *I(p.Add(a, v(u(e))+8))
	cV = Fn29296(m, f, cU+-24)
	a = m.M
	ak = cV
	goto j
C:
	cZ = *I(p.Add(a, v(u(g))+4))
	c0 = Fn29296(m, f, cZ)
	a = m.M
	if c0 != 0 {
		al = 1
		goto k
	}
	c1 = *I(p.Add(a, v(u(g))+8))
	c2 = Fn29296(m, f, c1+-24)
	a = m.M
	al = c2
	goto k
D:
	dj = *I(p.Add(a, v(u(e))+4))
	dk = *I(p.Add(a, v(u(g))+8))
	dl = m.G0
	bf = 32
	F = dl - bf
	m.G0 = F
	bg = F + 16
	Fn29839(m, dj, bg)
	a = m.M
	Fn29839(m, dk+-24, F)
	a = m.M
	dm = Fn29840(m, bg, F)
	a = m.M
	m.G0 = F + bf
	if dm == 0 {
		goto c
	}
	dn = *I(p.Add(a, v(u(e))+8))
	do = *I(p.Add(a, v(u(g))+4))
	dp = m.G0
	bh = 32
	G = dp - bh
	m.G0 = G
	bi = G + 16
	Fn29839(m, dn+-24, bi)
	a = m.M
	Fn29839(m, do, G)
	a = m.M
	dq = Fn29840(m, bi, G)
	a = m.M
	m.G0 = G + bh
	if dq != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn39154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, c, q, T, f, g, r, U, e, s, t, aL, aM, aN, V, aO i
	var aP, aQ, aR, aS, W, aT, aU, X, aV, C, E, F, aW, aX, Y, Z i
	var aY, G, K, L, aa, ab, aZ, a0, w, ac, k, N, ad, ae, af, a1 i
	var a2, O, a3, a4, ag, ah, ai, a5, a6, aj, a7, ak, a8, a9, z, ba i
	var al, bb, bc, bd, be, n, bf, bg, bh, bi, A, bj, bk, bl, am, l i
	var P, an, ao, ap, bm, bn, Q, bo, bp, aq, ar, bq, br, as, bs, at i
	var bt, bu, au, bv, av, bw, bx, by, bz, x, bA, bB, bC, aw, bD, bE i
	var ax, bF, bG, bH, bI, bJ, bK, bL, bM, y, bN, ay, bO, bP, az, bQ i
	var bR, R, bS, bT, bU, aA, bV, aB, bW, bX, bY, aC, bZ, b0, aD, b1 i
	var b2, S, b3, b4, b5, aE, b6, aF, b7, b8, b9, ca, cb, aG, cc, cd i
	var aH, ce, cf, aI, cg, ch, aJ, ci, o i
	var cj, ck, cl, cm, cn, co, cp, cq d
	var cr, cs j
	_, _ = bE, bJ
	aK = m.G0
	c = aK - 304
	m.G0 = c
	q = 1
	T = 24
	f = l1 + T
	g = l2 + T
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_lt(cj, ck) != 0 {
		r = q
		goto d
	}
	cl = *D(p.Add(a, u(f)))
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_gt(cl, cm) != 0 {
		r = q
		goto d
	}
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	co = *D(p.Add(a, v(u(g))+8))
	if base.F64_lt(cn, co) != 0 {
		r = q
		goto d
	}
	cp = *D(p.Add(a, v(u(f))+8))
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(cp, cq) != 0 {
		r = q
		goto d
	}
	r = 0
d:
	if r != 0 {
		o = q
		goto c
	}
	U = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aL = *I(p.Add(a, v(u(l0))+16))
	aM = *I(p.Add(a, v(u(l0))+12))
	aN = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, v(u(l0))+4))
	aO = *I(p.Add(a, u(l0)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aP != U {
		goto h
	}
	aQ = *I(p.Add(a, v(u(l1))+64))
	aR = *I(p.Add(a, v(u(l1))+68))
	if u(aQ+1) < u(aR) {
		o = U
		goto c
	}
h:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aS != 1 {
		goto i
	}
	W = 1
	aT = *I(p.Add(a, v(u(l2))+64))
	aU = *I(p.Add(a, v(u(l2))+68))
	if u(aT+W) < u(aU) {
		o = W
		goto c
	}
i:
	X = *I(p.Add(a, v(u(l1))+16))
	if -1 < X {
		goto j
	}
	C = V + 4
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = F
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	aX = *I(p.Add(a, v(u(l2))+12))
	Y = aW + aX*44
	Z = *I(p.Add(a, v(u(l2))+16))
	if -1 < Z {
		goto l
	}
	G = Y + 4
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = L
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = a0
	w = 0
	*I(p.Add(a, v(u(c))+276)) = w
	*I(p.Add(a, v(u(c))+272)) = w
	*I(p.Add(a, v(u(c))+268)) = w
	ac = c + 296
	k = c + 276
	N = c + 272
	ad = c + 268
	ae = c + 284
	af = c + 280
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a1 + (w-a2)*O
	a3 = *I(p.Add(a, u(ac)))
	a4 = *I(p.Add(a, v(u(l1))+60))
	ag = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a3 + (w-a4)*O + ag
	ah = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ah + ag
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ah
n:
	ai = *I(p.Add(a, u(k)))
	a5 = *I(p.Add(a, u(ad)))
	if ai == a5 {
		goto e
	}
	a6 = Fn29510(m, ab, ai+-24, l1+O, g, t)
	a = m.M
	if a6 == 0 {
		goto e
	}
	aj = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aj + -24
	*I(p.Add(a, u(N))) = aj
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(ae))) = a7 + ak
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a8 + ak
	goto n
c:
	m.G0 = c + 304
	return o
j:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	C = aV + X*24
	goto k
l:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	G = aY + Z*24
	goto m
o:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = E
	*I(p.Add(a, v(u(c))+256)) = F
	ba = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = ba
	Fn30981(m, c+252, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = al
	*I(p.Add(a, v(u(c))+272)) = al + -24
	Fn30981(m, c+252, 1)
	a = m.M
p:
	bb = *I(p.Add(a, v(u(c))+272))
	bc = *I(p.Add(a, v(u(c))+268))
	if bb == bc {
		o = z
		goto c
	}
	bd = *I(p.Add(a, v(u(c))+276))
	be = Fn29510(m, 0-ab, bd+-24, f, g, t)
	a = m.M
	if be != 0 {
		o = z
		goto c
	}
	n = 0
	*B(p.Add(a, v(u(c))+248)) = b(n)
	bf = 1
	*B(p.Add(a, v(u(c))+244)) = b(bf)
	*I(p.Add(a, v(u(c))+240)) = E
	*I(p.Add(a, v(u(c))+236)) = F
	bg = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = bg
	bh = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = bh
	*I(p.Add(a, v(u(c))+216)) = l1
	bi = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = bi + A
	bj = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = bj + A
	bk = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = bl
	*I(p.Add(a, v(u(c))+204)) = n
	*I(p.Add(a, v(u(c))+200)) = n
	*I(p.Add(a, v(u(c))+196)) = n
	am = c + 288
	l = c + 204
	P = c + 200
	an = c + 196
	ao = c + 212
	ap = c + 208
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bn = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bm + (n-bn)*Q
	bo = *I(p.Add(a, u(am)))
	bp = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bo + (n-bp)*Q + A
	aq = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = aq + A
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = aq
q:
	ar = *I(p.Add(a, u(l)))
	bq = *I(p.Add(a, u(an)))
	if ar == bq {
		goto f
	}
	br = Fn29510(m, aa, ar+-24, l2+Q, f, t)
	a = m.M
	if br == 0 {
		goto f
	}
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + -24
	*I(p.Add(a, u(P))) = as
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bs + at
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bt + at
	goto q
e:
	a9 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = a9
	goto o
r:
	o = 0
	goto c
s:
	au = 1
	*B(p.Add(a, v(u(c))+192)) = b(au)
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = L
	bv = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = bv
	Fn30981(m, c+180, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = av
	*I(p.Add(a, v(u(c))+200)) = av + -24
	Fn30981(m, c+180, 1)
	a = m.M
t:
	bw = *I(p.Add(a, v(u(c))+200))
	bx = *I(p.Add(a, v(u(c))+196))
	if bw == bx {
		goto g
	}
	by = *I(p.Add(a, v(u(c))+204))
	bz = Fn29510(m, 0-aa, by+-24, g, f, t)
	a = m.M
	if bz != 0 {
		goto g
	}
	x = 0
	*B(p.Add(a, v(u(c))+176)) = b(x)
	*B(p.Add(a, v(u(c))+172)) = b(x)
	*I(p.Add(a, v(u(c))+168)) = K
	*I(p.Add(a, v(u(c))+164)) = L
	bA = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bA
	bB = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = bB
	bC = *I(p.Add(a, v(u(c))+200))
	aw = -24
	*I(p.Add(a, v(u(c))+156)) = bC + aw
	bD = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = bD + aw
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bE = Fn35543(m, c+32)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+52)) = ax
	*I(p.Add(a, v(u(c))+36)) = aO
	*I(p.Add(a, v(u(c))+108)) = ax
	*I(p.Add(a, v(u(c))+92)) = aN
	bF = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bF
	cr = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = cr
	bG = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = bG
	cs = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cs
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bI = *I(p.Add(a, u(s)))
	bJ = Fn37211(m, c+216, c+144, c, aL, t, s)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto u
	}
	bL = *I(p.Add(a, u(s)))
	bM = *I(p.Add(a, v(u(s))+4))
	y = bL + (bH - bI)
v:
	if y == bM {
		goto w
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch bN + -1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
a:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	switch bY + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
b:
	y = y + 144
	goto v
f:
	bu = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(l))) = bu
	goto s
g:
	cf = *I(p.Add(a, v(u(c))+276))
	aI = -24
	*I(p.Add(a, v(u(c))+276)) = cf + aI
	cg = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = cg + aI
	ch = *I(p.Add(a, v(u(c))+284))
	aJ = 1
	*I(p.Add(a, v(u(c))+284)) = ch + aJ
	Fn30981(m, c+252, aJ)
	a = m.M
	ci = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = ci + 1
	goto p
u:
	return 0
w:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 9, 1))))
	if ca != 0 {
		goto r
	}
	cb = *I(p.Add(a, v(u(c))+204))
	aG = -24
	*I(p.Add(a, v(u(c))+204)) = cb + aG
	cc = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = cc + aG
	cd = *I(p.Add(a, v(u(c))+212))
	aH = 1
	*I(p.Add(a, v(u(c))+212)) = cd + aH
	Fn30981(m, c+180, aH)
	a = m.M
	ce = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = ce + 1
	goto t
z:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 1))))
	if 246 < u((bW+-58)&255) {
		goto a
	}
	bX = 49
	*B(p.Add(a, v(u(aB))+4)) = b(bX)
	goto a
A:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 1))))
	if 246 < u((bS+-58)&255) {
		aA = R
		goto F
	}
	bT = 49
	*B(p.Add(a, v(u(R))+4)) = b(bT)
	bU = *I(p.Add(a, u(e)))
	aA = bU
F:
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 9, 1))) = b(bV)
	goto a
y:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 1))))
	if 245 < u((bQ+-58)&255) {
		goto a
	}
	bR = 48
	*B(p.Add(a, v(u(az))+4)) = b(bR)
	goto a
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 1))))
	if 245 < u((bO+-58)&255) {
		goto a
	}
	bP = 48
	*B(p.Add(a, v(u(ay))+4)) = b(bP)
	goto a
D:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 1))))
	if 246 < u((b7+-58)&255) {
		goto b
	}
	b8 = 49
	*B(p.Add(a, v(u(aF))+4)) = b(b8)
	goto b
E:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 1))))
	if 246 < u((b3+-58)&255) {
		aE = S
		goto G
	}
	b4 = 49
	*B(p.Add(a, v(u(S))+4)) = b(b4)
	b5 = *I(p.Add(a, u(e)))
	aE = b5
G:
	b6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 9, 1))) = b(b6)
	goto b
C:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 1))))
	if 245 < u((b1+-58)&255) {
		goto b
	}
	b2 = 48
	*B(p.Add(a, v(u(aD))+4)) = b(b2)
	goto b
B:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 1))))
	if 245 < u((bZ+-58)&255) {
		goto b
	}
	b0 = 48
	*B(p.Add(a, v(u(aC))+4)) = b(b0)
	goto b
}
func Fn43562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ay, d, e, az, aA, aB, A, Q, f, k, aC, aD, aE, aF, aG, C i
	var aH, aI, aJ, aK, aL, R, aM, T, aN, aO, aP, V, D, W, aQ, aR i
	var aS, aT, aU, aV, aW, X, aX, aY, aZ, a0, a1, a2, Y, Z, c, a3 i
	var aa, a4, ab, a5, a6, a7, a8, a9, ac, ba, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, ad, bk, bl, bm, bn, bo, E, bp, bq, br, ae, bs, bt i
	var bu, bv, af, bw, F, ag, s, bx, ah, ai, t, aj, n, by, bz, bA i
	var ak, bB, bC, bD, bE, al, bF, bG, bH, bI, bJ, am, bK, bL, bM, bN i
	var bO, bP, bQ, bR, bS, an, ao, bT, bU, bV, bW, bX, bY, bZ, b0, b1 i
	var G, b2, w, b3, ap, b4, K, g, b5, x, b6, aq, b7, ar, b8, L i
	var y, b9, ca, cb, l, cc, cd, ce, as, cf, cg, ch, ci, cj, ck, cl i
	var cm, N, cn, z, co, O, at, cp, au, cq, cr, cs, ct, cu, av, cv i
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, o, q, cG, cH, cI, cJ i
	var cK, r, cL, P, cM, cN, aw, cO, cP, cQ, ax, cR, cS, cT, cU, cV j
	_, _, _, _, _, _, _, _, _, _, _, _ = aK, aO, bU, b0, b3, b6, ca, cd, cx, cE, cJ, cK
	ay = m.G0
	d = ay - 800
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	cK = m.T0[aA].(func(*base.Module, i) j)(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	A = l1 + 256
	Q = e + 8
	f = d + 20
	k = d + 348
k:
	aC = *I(p.Add(a, u(e)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	r = m.T0[aD].(func(*base.Module, i) j)(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aF = *I(p.Add(a, v(u(e))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	C = m.T0[aG].(func(*base.Module, i, i, i) i)(m, Q, d+304, 19)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(e))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, j) i)(m, Q, cL)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if C != 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 340, 4))) = 292
	*I(p.Add(a, v(u(d))+336)) = 515818
	*I(p.Add(a, v(u(d))+332)) = 18377356
	R = 18377356
	aM = i(*B(p.Add(a, base.MemoryEA(m, 18377356, 0, 1))))
	if aM&15 != 0 {
		goto p
	}
	T = 0
	aN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, R, i(4), 4))), base.Ui32(T), base.Ui32(i(10))))
	if aN == T {
		goto q
	}
p:
	aO = Fn9547(m, R, 0)
	a = m.M
q:
	bS = *I(p.Add(a, v(u(l1))+4))
	an = i(*S(p.Add(a, v(u(l1))+11)))
	if an < 0 {
		goto r
	}
	ao = an
s:
	if ao != 0 {
		goto t
	}
	bT = 1
	*B(p.Add(a, v(u(d))+16)) = b(bT)
	bU = Fn9646(m, f, 9359917)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
u:
	N = 5
	cn = i(*B(p.Add(a, v(u(d))+16)))
	if cn == 0 {
		goto v
	}
	o = 0
	q = N
e:
	cG = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < cG {
		goto w
	}
	cH = *I(p.Add(a, v(u(d))+20))
	cI = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
w:
	cJ = Fn9550(m, 18377356)
	a = m.M
	if o != 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*H(p.Add(a, u(l0))) = h(q)
f:
	m.G0 = d + 800
	return
a:
	return
o:
	if !(18 < C) {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
		aP = 5
		*H(p.Add(a, u(l0))) = h(aP)
		goto f
	}
	if C != 19 {
		goto x
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 1))))
	if V == 42 {
		goto y
	}
	if V != 33 {
		goto z
	}
y:
	base.MemoryFill(m, d+16, i(0), i(286))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 8)))
	*J(p.Add(a, v(u(l1))+360)) = 286
	D = *I(p.Add(a, v(u(l1))+352))
	W = d + 16
	*I(p.Add(a, v(u(l1))+352)) = W
	*I(p.Add(a, v(u(d))+12)) = W
	aQ = *I(p.Add(a, u(e)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	cM = m.T0[aR].(func(*base.Module, i) j)(m, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 280, 8))) = cM
	aT = i(*B(p.Add(a, v(u(e))+272)))
	aU = *I(p.Add(a, v(u(e))+184))
	aV = Fn43563(m, e+40, d+12, d+332, e+88, aT, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto A
	}
	X = *I(p.Add(a, v(u(e))+24))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 12, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, j) i)(m, X, r)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		goto B
	}
	a1 = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4))) = 3
C:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	a2 = 5
	*H(p.Add(a, u(l0))) = h(a2)
l:
	*J(p.Add(a, v(u(l1))+360)) = P
	*I(p.Add(a, v(u(l1))+352)) = D
	goto f
D:
	if bM == 0 {
		goto E
	}
	bP = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4))) = 3
F:
	bQ = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(bQ)
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 313, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_u(bR + 19)
	goto l
b:
	bO = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 8))) = P
	*I(p.Add(a, v(u(l1))+352)) = D
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto a
i:
	am = *I(p.Add(a, v(u(e))+24))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 12, 4)))
	bM = m.T0[bL].(func(*base.Module, i, j) i)(m, am, r)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	goto D
G:
	if ab == 0 {
		goto H
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 36, 4)))
	if E != 0 {
		goto I
	}
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(c))+92)) = 11011736
	*I(p.Add(a, u(c))) = 11011684
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 451, 1))))
	if -1 < bp {
		goto J
	}
	bq = *I(p.Add(a, v(u(c))+440))
	br = *I(p.Add(a, v(u(c))+448))
	Fn9018(m, bq, br&2147483647)
	a = m.M
J:
	*I(p.Add(a, v(u(c))+224)) = 11011844
	ae = *I(p.Add(a, v(u(c))+228))
	if ae == 0 {
		goto K
	}
	bs = i(*B(p.Add(a, v(u(c))+232)))
	if bs != 1 {
		goto L
	}
	Fn9058(m, ae)
	a = m.M
L:
	*I(p.Add(a, v(u(c))+228)) = 0
K:
	*I(p.Add(a, v(u(c))+92)) = 10996780
	*I(p.Add(a, u(c))) = 10996760
	bt = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < bt {
		goto M
	}
	bu = *I(p.Add(a, v(u(c))+192))
	bv = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
M:
	goto i
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(c))+92)) = 11011736
	*I(p.Add(a, u(c))) = 11011684
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 451, 1))))
	if -1 < bh {
		goto N
	}
	bi = *I(p.Add(a, v(u(c))+440))
	bj = *I(p.Add(a, v(u(c))+448))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
N:
	*I(p.Add(a, v(u(c))+224)) = 11011844
	ad = *I(p.Add(a, v(u(c))+228))
	if ad == 0 {
		goto O
	}
	bk = i(*B(p.Add(a, v(u(c))+232)))
	if bk != 1 {
		goto P
	}
	Fn9058(m, ad)
	a = m.M
P:
	*I(p.Add(a, v(u(c))+228)) = 0
O:
	*I(p.Add(a, v(u(c))+92)) = 10996780
	*I(p.Add(a, u(c))) = 10996760
	bl = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < bl {
		goto Q
	}
	bm = *I(p.Add(a, v(u(c))+192))
	bn = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	bo = 5
	*H(p.Add(a, u(l0))) = h(bo)
	goto l
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	bg = 5
	*H(p.Add(a, u(l0))) = h(bg)
	goto f
z:
	be = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(be)
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 313, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_u(bf + 19)
	goto f
A:
	Y = *I(p.Add(a, v(u(d))+12))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 1))))
	if Z == 42 {
		goto R
	}
	if Z != 33 {
		goto i
	}
R:
	c = Fn44327(m, d+344, Y, l1+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 4)))
	if aa == 0 {
		goto m
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 42, 1))))
	if a4 != 1 {
		goto m
	}
	ab = Fn43565(m, l1+212, d+768)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto S
	}
	goto G
B:
	*J(p.Add(a, v(u(e))+16)) = r
	goto C
S:
	a6 = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(c))+92)) = 11011736
	*I(p.Add(a, u(c))) = 11011684
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 451, 1))))
	if -1 < a7 {
		goto T
	}
	a8 = *I(p.Add(a, v(u(c))+440))
	a9 = *I(p.Add(a, v(u(c))+448))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
T:
	*I(p.Add(a, v(u(c))+224)) = 11011844
	ac = *I(p.Add(a, v(u(c))+228))
	if ac == 0 {
		goto U
	}
	ba = i(*B(p.Add(a, v(u(c))+232)))
	if ba != 1 {
		goto V
	}
	Fn9058(m, ac)
	a = m.M
V:
	*I(p.Add(a, v(u(c))+228)) = 0
U:
	*I(p.Add(a, v(u(c))+92)) = 10996780
	*I(p.Add(a, u(c))) = 10996760
	bb = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < bb {
		goto W
	}
	bc = *I(p.Add(a, v(u(c))+192))
	bd = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto b
I:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 720, 8)))
	af = 0
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	F = *I(p.Add(a, v(u(A))+40))
	if F < af {
		goto X
	}
	ag = F
Y:
	if ag < E {
		n = af
		goto d
	}
	s = 0
	bx = *I(p.Add(a, v(u(A))+44))
	if F < s {
		goto Z
	}
	ah = l1 + 300
aa:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+E<<2+-4)), 0, 4)))
	if ai == 0 {
		n = s
		goto d
	}
	t = ai
ab:
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	if aw < cO {
		n = s
		goto d
	}
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	if aw < cP {
		goto ac
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	if aj == 0 {
		n = s
		goto d
	}
	t = aj
	goto ab
ad:
	cQ = *J(p.Add(a, v(u(d))+496))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(c))+92)) = 11011736
	*I(p.Add(a, u(c))) = 11011684
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 451, 1))))
	if -1 < by {
		goto ae
	}
	bz = *I(p.Add(a, v(u(c))+440))
	bA = *I(p.Add(a, v(u(c))+448))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
ae:
	*I(p.Add(a, v(u(c))+224)) = 11011844
	ak = *I(p.Add(a, v(u(c))+228))
	if ak == 0 {
		goto af
	}
	bB = i(*B(p.Add(a, v(u(c))+232)))
	if bB != 1 {
		goto ag
	}
	Fn9058(m, ak)
	a = m.M
ag:
	*I(p.Add(a, v(u(c))+228)) = 0
af:
	*I(p.Add(a, v(u(c))+92)) = 10996780
	*I(p.Add(a, u(c))) = 10996760
	bC = i(*S(p.Add(a, v(u(c))+203)))
	if -1 < bC {
		goto ah
	}
	bD = *I(p.Add(a, v(u(c))+192))
	bE = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
ah:
	if n == 0 {
		goto i
	}
	al = *I(p.Add(a, v(u(e))+24))
	ax = cQ + r
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 12, 4)))
	bH = m.T0[bG].(func(*base.Module, i, j) i)(m, al, ax)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH == 0 {
		goto ai
	}
	bJ = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = 3
aj:
	*J(p.Add(a, v(u(l1))+360)) = P
	*I(p.Add(a, v(u(l1))+352)) = D
	goto k
d:
	goto ad
X:
	ag = bw
	goto Y
Z:
	ah = bx
	goto aa
ac:
	n = 1
	goto d
ai:
	*J(p.Add(a, v(u(e))+16)) = ax
	goto aj
E:
	*J(p.Add(a, v(u(e))+16)) = r
	goto F
ak:
	o = 1
	q = 0
	goto e
c:
	cD = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cE = Fn12971(m, d+332)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto a
t:
	Fn43713(m, d+344, 18376512, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4)))
	if bX == 0 {
		goto al
	}
	bY = *I(p.Add(a, v(u(d))+344))
	if bY == -1 {
		goto am
	}
al:
	bZ = 1
	*B(p.Add(a, v(u(d))+16)) = b(bZ)
	b0 = Fn9646(m, f, 9359917)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto g
	}
h:
	Fn43557(m, k)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	goto u
r:
	ao = bS
	goto s
g:
	ck = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn43557(m, k)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto c
am:
	G = *I(p.Add(a, v(u(d))+352))
	if G == k {
		y = G
		goto n
	}
	b2 = *I(p.Add(a, u(l1)))
	w = i(*S(p.Add(a, v(u(l1))+11)))
	b3 = base.B2i32(w < 0)
	if w < 0 {
		goto an
	}
	ap = l1
ao:
	b4 = *I(p.Add(a, v(u(l1))+4))
	if w < 0 {
		goto ap
	}
	K = w
aq:
	g = G
ar:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	b6 = base.B2i32(x < 0)
	if x < 0 {
		goto as
	}
	aq = x
at:
	if aq != K {
		goto au
	}
	b7 = *I(p.Add(a, v(u(g))+8))
	if x < 0 {
		goto av
	}
	ar = g + 8
aw:
	b8 = Fn9463(m, ar, ap, K)
	a = m.M
	if b8 == 0 {
		y = g
		goto n
	}
au:
	L = *I(p.Add(a, v(u(g))+4))
	if L != k {
		g = L
		goto ar
	}
	y = L
n:
	if y != k {
		goto ax
	}
	b9 = 1
	*B(p.Add(a, v(u(d))+16)) = b(b9)
	ca = Fn9646(m, f, 9359917)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto g
	}
	goto h
an:
	ap = b2
	goto ao
ap:
	K = b4
	goto aq
as:
	aq = b5
	goto at
av:
	ar = b7
	goto aw
ax:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if l != k {
		goto ay
	}
	cc = 0
	*B(p.Add(a, v(u(d))+16)) = b(cc)
	cd = Fn9646(m, f, 9359917)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto g
	}
	goto h
ay:
	as = 0
	*B(p.Add(a, v(u(d))+16)) = b(as)
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 19, 1))))
	if !(cf < as) {
		cS = *J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = cS
		cg = *I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = cg
		goto h
	}
	ch = *I(p.Add(a, v(u(l))+8))
	ci = *I(p.Add(a, v(u(l))+12))
	Fn7948(m, f, ch, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto g
	}
	goto h
v:
	z = 0
	co = *I(p.Add(a, v(u(d))+24))
	O = i(*S(p.Add(a, v(u(d))+31)))
	if O < z {
		goto az
	}
	at = O
aA:
	if at == 0 {
		o = z
		q = 1
		goto e
	}
	cp = *I(p.Add(a, v(u(d))+20))
	if O < 0 {
		goto aB
	}
	au = f
aC:
	cq = Fn43631(m, 18376512, l1+376, au, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto j
	}
	if cq != 0 {
		o = z
		q = N
		goto e
	}
	cs = *I(p.Add(a, v(u(l1))+12))
	ct = *I(p.Add(a, v(u(d))+20))
	cu = i(*S(p.Add(a, v(u(d))+31)))
	if cu < 0 {
		goto aD
	}
	av = f
aE:
	cv = Fn43555(m, cs, av)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto j
	}
	if cv != 0 {
		o = z
		q = N
		goto e
	}
	cx = Fn9696(m, l1, f)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto j
	}
	goto ak
az:
	at = co
	goto aA
j:
	cz = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
	if -1 < cA {
		goto aF
	}
	cB = *I(p.Add(a, v(u(d))+20))
	cC = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
aF:
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto c
aB:
	au = cp
	goto aC
aD:
	av = ct
	goto aE
}
func Fn44891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, c, ao, a3, a4, g, a5, a6, a7, h, ap, x, y, a8, aq, ar i
	var as, at, L, z, au, av, aw, a9, ba, ax, N, ay, az, bb, A, bc i
	var bd, be, bf, bg, bh, d, bi, bj, bk, bl, aA, aB, bm, bn, aC, bo i
	var O, bp, aD, l, P, bq, br, bs, bt, bu, bv, C, bw, bx, by, bz i
	var aE, n, Q, bA, bB, bC, bD, bE, bF, D, bG, bH, bI, bJ, aF, o i
	var R, bK, bL, bM, bN, bO, bP, E, bQ, bR, bS, bT, T, aG, q, U i
	var bU, bV, bW, bX, bY, bZ, F, b0, b1, b2, b3, b4, G, aH, b5, b6 i
	var b7, b8, b9, V, ca, aI, e, cb, cc, W, aJ, cd, X, aK, f, aL i
	var Y, ce, cf, cg, aM, r, ch, Z, aa, ci, cj, ab, aN, H, aO, ac i
	var aP, ad, ck, ae, af, cl, ag, ah, cm, cn, co, cp, cq, aQ, aR, cr i
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, K, cE, cF, cG i
	var cH, cI, cJ, cK, cL, s, cM, ai, aS, cN, aT, aj, aU, aV, t, cO i
	var ak, aW, cP, aX, al, aY, w, cQ, am, aZ, cR, a0, an, a1 i
	var cS, cT, cU, cV, cW, cX, cY j
	_, _, _ = cm, cp, cC
	a2 = m.G0
	c = a2 - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 0
	ao = c + 52
	*I(p.Add(a, v(u(c))+56)) = ao
	*I(p.Add(a, v(u(c))+52)) = ao
	Fn44926(m, l2, c+52)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(c))+56))
	g = a4
r:
	if g != c+52 {
		goto s
	}
	aV = 0
t:
	t = c + 52
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if cO == 0 {
		goto f
	}
	*I(p.Add(a, v(u(t))+8)) = 0
	ak = *I(p.Add(a, v(u(t))+4))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	cP = *I(p.Add(a, u(t)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4))) = aX
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = aW
	if ak == t {
		goto f
	}
	al = ak
u:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	Fn9018(m, al, 32)
	a = m.M
	if aY != t {
		al = aY
		goto u
	}
f:
	w = c + 52
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if cQ == 0 {
		goto g
	}
	*I(p.Add(a, v(u(w))+8)) = 0
	am = *I(p.Add(a, v(u(w))+4))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	cR = *I(p.Add(a, u(w)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4))) = a0
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = aZ
	if am == w {
		goto g
	}
	an = am
v:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	Fn9018(m, an, 32)
	a = m.M
	if a1 != w {
		an = a1
		goto v
	}
g:
	m.G0 = c + 112
	return aV
b:
	cL = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = c + 52
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if cM == 0 {
		goto h
	}
	*I(p.Add(a, v(u(s))+8)) = 0
	ai = *I(p.Add(a, v(u(s))+4))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cN = *I(p.Add(a, u(s)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = aS
	if ai == s {
		goto h
	}
	aj = ai
w:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	Fn9018(m, aj, 32)
	a = m.M
	if aU != s {
		aj = aU
		goto w
	}
h:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	return 0
s:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(a6+a7<<2+-4)), 0, 4)))
	ap = h
	x = c + 64
	y = 0
x:
	if y == 0 {
		aq = x
		goto y
	}
	a8 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(a8)
	aq = x + 1
y:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 14721328, 4)))
	as = 1
	if as < ar {
		goto z
	}
	at = as
A:
	L = ap
	z = aq
	au = at
B:
	av = 1
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw&15)), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z+av)), 0, 1))) = b(a9)
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(aw)>>4))), 14722384, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(ba)
	ax = L + av
	N = z + 2
	ay = au + -1
	if ay != 0 {
		L = ax
		z = N
		au = ay
		goto B
	}
	az = y + 1
	if az != 5 {
		ap = ax
		x = N
		y = az
		goto x
	}
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(bb)
	A = Fn9646(m, c+40, c+64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 27, 1))))
	if bd < 0 {
		goto C
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = be
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = cS
D:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	cU = *J(p.Add(a, v(u(g))+16))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bj = *I(p.Add(a, v(u(c))+24))
	bk = i(*S(p.Add(a, v(u(c))+35)))
	bl = i(*S(p.Add(a, v(u(c))+51)))
	aA = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 304, 4)))
	if aB == 0 {
		goto E
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	bn = *I(p.Add(a, v(u(aA))+128))
	base.MemoryCopy(m, bm, bn, aB)
E:
	aC = 0
	bo = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 356, 4)))
	if O == aC {
		goto i
	}
	if O == 0 {
		goto i
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 236, 4)))
	base.MemoryFill(m, bp, i(255), O)
i:
	if bl < aC {
		goto F
	}
	aD = A
G:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if P == 0 {
		goto H
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	bs = bq & (br ^ -1)
	*B(p.Add(a, u(P))) = b(bs)
	bt = *I(p.Add(a, u(d)))
	C = bt
j:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 24, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i, i) i)(m, C, aD, 36, 15060140)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto I
	}
	G = d
c:
	aH = 0
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 40, 4)))
	*I(p.Add(a, v(u(c))+16)) = b6
	Fn52178(m, 1742, aH, c+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	K = aH
d:
	cE = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < cE {
		goto J
	}
	cF = *I(p.Add(a, v(u(c))+24))
	cG = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, cF, cG&2147483647)
	a = m.M
J:
	cH = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < cH {
		goto K
	}
	cI = *I(p.Add(a, u(A)))
	cJ = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cI, cJ&2147483647)
	a = m.M
K:
	if K != 0 {
		goto L
	}
	aV = -1
	goto t
z:
	at = ar
	goto A
M:
	cC = Fn9629(m, e)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	K = aI
	goto d
k:
	cy = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < cz {
		goto N
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	cB = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto b
C:
	bf = *I(p.Add(a, v(u(h))+16))
	bg = *I(p.Add(a, v(u(h))+20))
	Fn7948(m, c+24, bf, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto k
	}
	goto D
F:
	aD = bi
	goto G
H:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if bu != 1 {
		C = l
		goto j
	}
	bv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 17, 1))) = b(bv)
	C = l
	goto j
a:
	cu = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < cv {
		goto O
	}
	cw = *I(p.Add(a, v(u(c))+24))
	cx = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, cw, cx&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto k
P:
	b8 = *I(p.Add(a, v(u(l1))+4))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	V = Fn14820(m, b8, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aI = 1
	if V == 0 {
		K = aI
		goto d
	}
	if V != 121 {
		goto Q
	}
	e = Fn9626(m, c+64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = 0
	aJ = Fn64572(m, cc, 65536, W, W)
	a = m.M
	if aJ == W {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = 2
R:
	cd = *I(p.Add(a, u(e)))
	X = 0
	aK = Fn64572(m, cd, 2, X, X)
	a = m.M
	if aK == X {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 10382
S:
	f = 36
T:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[18]))), 0, 1))))
	if aL == 47 {
		goto l
	}
	if aL == 92 {
		goto l
	}
	f = f + -1
	goto T
I:
	aE = d + 4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if Q == 0 {
		goto U
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 106, 1))))
	bC = bA & (bB ^ -1)
	*B(p.Add(a, u(Q))) = b(bC)
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	D = bD
m:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 32, 4)))
	bI = m.T0[bH].(func(*base.Module, i, j, i) i)(m, D, cU, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		G = aE
		goto c
	}
	aF = d + 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if R == 0 {
		goto V
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	bM = bK & (bL ^ -1)
	*B(p.Add(a, u(R))) = b(bM)
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	E = bN
n:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 32, 4)))
	bS = m.T0[bR].(func(*base.Module, i, j, i) i)(m, E, cT, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		G = aF
		goto c
	}
	if bk < 0 {
		goto W
	}
	T = c + 24
X:
	aG = d + 12
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if U == 0 {
		goto Y
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	bW = bU & (bV ^ -1)
	*B(p.Add(a, u(U))) = b(bW)
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	F = bX
o:
	b0 = Fn9478(m, T)
	a = m.M
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 24, 4)))
	b3 = m.T0[b2].(func(*base.Module, i, i, i, i) i)(m, F, T, b0, 15060140)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto P
	}
	G = aG
	goto c
U:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if bE != 1 {
		D = n
		goto m
	}
	bF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 17, 1))) = b(bF)
	D = n
	goto m
V:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if bO != 1 {
		E = o
		goto n
	}
	bP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 17, 1))) = b(bP)
	E = o
	goto n
W:
	T = bj
	goto X
Y:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if bY != 1 {
		F = q
		goto o
	}
	bZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 17, 1))) = b(bZ)
	F = q
	goto o
Q:
	aQ = 0
	aR = *I(p.Add(a, v(u(l1))+4))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 48, 4)))
	m.T0[cs].(func(*base.Module, i, i, i))(m, aR, V, aQ)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	K = aQ
	goto d
l:
	Y = 0
	if f == 27 {
		goto Z
	}
	if f != 16 {
		r = Y
		goto e
	}
Z:
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 1))))
	if ce != 112 {
		r = Y
		goto e
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[20]))), 0, 1))))
	if cf != 108 {
		r = Y
		goto e
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if cg == 95 {
		goto aa
	}
	aM = 0
ab:
	r = aM
e:
	if r == 0 {
		goto p
	}
	ch = *I(p.Add(a, u(e)))
	Z = 0
	aa = Fn64572(m, ch, 512, Z, Z)
	a = m.M
	if aa == Z {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = r
	ci = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = ci
p:
	cj = *I(p.Add(a, u(e)))
	ab = 0
	aN = Fn64572(m, cj, 128, ab, ab)
	a = m.M
	if aN == ab {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 267
ac:
	H = 36
ad:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+i(k[18]))), 0, 1))))
	if aO == 47 {
		goto q
	}
	if aO == 92 {
		goto q
	}
	ac = -1
	aP = H + ac
	if aP != ac {
		H = aP
		goto ad
	}
	ad = ac
ae:
	ck = *I(p.Add(a, u(e)))
	ae = 0
	af = Fn64572(m, ck, 64, ae, ae)
	a = m.M
	if af == ae {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = 35 - ad
	*I(p.Add(a, u(af))) = ad + 504397
af:
	cl = *I(p.Add(a, u(e)))
	ag = 0
	ah = Fn64572(m, cl, 256, ag, ag)
	a = m.M
	if ah == ag {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = 9
	*I(p.Add(a, u(ah))) = 40471
ag:
	*I(p.Add(a, u(c))) = 462395
	cm = Fn9627(m, e, 10382, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto ah
	}
	goto M
aa:
	aM = 305676
	goto ab
ah:
	co = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cp = Fn9629(m, e)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto a
q:
	ad = H
	goto ae
L:
	cK = *I(p.Add(a, v(u(g))+4))
	g = cK
	goto r
}
func Fn44939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, b, f, g, d, t, h, w, l, n, x, y, c, z, A i
	var B, C, D, o, E, q, F, e i
	var G, H j
	r = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = r
	*J(p.Add(a, v(u(l0))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18380692, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	g = l0 + 4
	d = Fn44940(m, l0+20, 10, b+15, b+14, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = h
	w = *I(p.Add(a, k[22]))
	*I(p.Add(a, v(u(l0))+56)) = w
	*I(p.Add(a, v(u(l0))+52)) = h
	l = l0 + 52
	*I(p.Add(a, v(u(l0))+48)) = l
	n = l0 + 48
	Fn44941(m, g, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	m.G0 = b + 16
	return l0
a:
	F = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	Fn9058(m, e)
	a = m.M
c:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return 0
b:
	y = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if c == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn44942(m, n, z)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn44942(m, n, A)
	a = m.M
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < B {
		goto e
	}
	C = *I(p.Add(a, v(u(c))+32))
	D = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, C, D&2147483647)
	a = m.M
e:
	Fn9058(m, c)
	a = m.M
d:
	o = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn44947(m, d, E)
	a = m.M
	q = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = o
	if q == o {
		goto f
	}
	Fn9058(m, q)
	a = m.M
f:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn45782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ay, c, az, d, aA, aB, U, V, aC, aD, aE, aF, aG, W, aH, aI i
	var o, q, aJ, r, X, aK, aL, aM, Y, x, y, z, Z, aa, ab, ac i
	var ad, A, e, aN, ae, s, aO, af, aP, aQ, aR, aS, aT, aU, aV, aW i
	var C, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, t, a7, ag, a8, ah i
	var a9, ba, bb, bc, bd, be, f, bf, bg, D, ai, bh, E, aj, g, ak i
	var F, bi, bj, bk, al, h, bl, G, H, bm, bn, K, am, w, an, L i
	var ao, N, bo, O, P, bp, Q, R, bq, br, bs, ap, bt, bu, bv, bw i
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var bN, bO, bP, bQ, bR, T, bS, bT, aq, l, ar, as, bU, bV, bW, bX i
	var at, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, au, b9, ca i
	var cb, cc, av, aw, ax, n, cd, ce, cf, cg, ch, ci, cj, ck j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aC, aF, aH, aO, aP, a7, bd, bt, bA, bH, bQ, b4, b6
	ay = m.G0
	c = ay - 208
	m.G0 = c
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 50, 1))))
	if az != 0 {
		goto d
	}
	d = Fn9646(m, c+192, 9359917)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	aB = *I(p.Add(a, v(u(l0))+28))
	U = i(*S(p.Add(a, v(u(l0))+35)))
	if U < 0 {
		goto p
	}
	V = U
q:
	if V == 0 {
		goto r
	}
	aC = Fn9696(m, d, l0+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	cb = *J(p.Add(a, v(u(l0))+16))
	n = cb
h:
	o = l1 + 9146
	q = Fn9478(m, o)
	a = m.M
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if r < 0 {
		goto s
	}
	X = r
t:
	if q != X {
		goto e
	}
	if q != -1 {
		goto u
	}
	Fn15192(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 208
	return
c:
	return
i:
	if -1 < base.I32_extend8_s(au) {
		goto d
	}
	b9 = *I(p.Add(a, u(d)))
	ca = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
	goto d
w:
	bN = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bN {
		goto x
	}
	bO = *I(p.Add(a, v(u(c))+4))
	bP = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
x:
	bQ = Fn9629(m, f)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	*J(p.Add(a, v(u(l1))+v(k[23]))) = n
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10273, 1))) = b(T)
	bS = *I(p.Add(a, u(d)))
	bT = i(*S(p.Add(a, v(u(d))+11)))
	if bT < T {
		goto y
	}
	aq = d
z:
	l = T
A:
	ar = o + l
	if l == 511 {
		goto B
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(as)
	if as != 0 {
		l = l + 1
		goto A
	}
C:
	bV = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bV {
		goto D
	}
	bW = *I(p.Add(a, v(u(c))+32))
	bX = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
D:
	at = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = at
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(at+-12)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+bY)), 0, 4))) = bZ
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 9686584
	b0 = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(e))+8)) = b0
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	if -1 < b1 {
		goto E
	}
	b2 = *I(p.Add(a, v(u(e))+44))
	b3 = *I(p.Add(a, v(u(e))+52))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
E:
	*I(p.Add(a, v(u(e))+12)) = 9686480
	b4 = Fn8423(m, e+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	b6 = Fn8075(m, e+64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	b8 = i(*B(p.Add(a, v(u(d))+11)))
	au = b8
	goto i
b:
	bJ = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bK {
		goto F
	}
	bL = *I(p.Add(a, u(d)))
	bM = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto c
r:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 159, 1))))
	if aE != 1 {
		goto G
	}
	cc = *J(p.Add(a, v(u(l0))+16))
	aF = Fn7951(m, d, l1+9146)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	n = cc
	goto h
p:
	V = aB
	goto q
G:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	av = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 6880, 8)))
	aH = Fn7951(m, d, W+6368)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aw = 4
	if v(aw) < v(av) {
		goto H
	}
	ax = aw
I:
	n = ax
	goto h
H:
	ax = av
	goto I
e:
	e = Fn15194(m, c+44)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(d))+4))
	s = i(*S(p.Add(a, v(u(d))+11)))
	aO = base.B2i32(s < 0)
	if s < 0 {
		goto J
	}
	af = s
K:
	if af != 0 {
		goto L
	}
	aP = Fn9646(m, c+32, 1017406)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto f
	}
j:
	aU = Fn9639(m, e+8, 1541174, 38)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[24]))), 0, 1))))
	if aW != 0 {
		goto M
	}
	C = 768086
N:
	aX = Fn9478(m, C)
	a = m.M
	aY = Fn9639(m, aU, C, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9639(m, aY, 1536772, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 9664, 8)))
	a2 = Fn8127(m, a0, cf)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9639(m, a2, 1540135, 5)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	a7 = base.B2i32(t < 0)
	if t < 0 {
		goto O
	}
	ag = c + 32
P:
	a8 = *I(p.Add(a, v(u(c))+36))
	if t < 0 {
		goto Q
	}
	ah = t
R:
	a9 = Fn9639(m, a4, ag, ah)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn9639(m, a9, 1536772, 2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn8127(m, bb, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = Fn9626(m, c+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = 0
	ai = Fn64572(m, bg, 65536, D, D)
	a = m.M
	if ai == D {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 3
S:
	bh = *I(p.Add(a, u(f)))
	E = 0
	aj = Fn64572(m, bh, 2, E, E)
	a = m.M
	if aj == E {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 15128
T:
	g = 47
U:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[25]))), 0, 1))))
	if ak == 47 {
		goto k
	}
	if ak == 92 {
		goto k
	}
	g = g + -1
	goto U
s:
	X = aJ
	goto t
u:
	aM = *I(p.Add(a, u(d)))
	if r < 0 {
		goto V
	}
	Y = d
W:
	x = 0
	if q == x {
		A = x
		goto l
	}
	y = Y
	z = o
	Z = q
X:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aa != ab {
		goto Y
	}
	ac = 1
	ad = Z + -1
	if ad != 0 {
		y = y + ac
		z = z + ac
		Z = ad
		goto X
	}
	A = x
l:
	if A != 0 {
		goto e
	}
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 9664, 8)))
	if cd == n {
		au = r
		goto i
	}
	goto e
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Y = aM
	goto W
Y:
	A = aa - ab
	goto l
f:
	bG = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = Fn15197(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto b
L:
	if s < 0 {
		goto Z
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = aR
	ce = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ce
	goto j
J:
	af = ae
	goto K
Z:
	aS = *I(p.Add(a, u(d)))
	Fn7948(m, c+32, aS, ae)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	goto j
a:
	bC = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bD {
		goto aa
	}
	bE = *I(p.Add(a, v(u(c))+32))
	bF = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto f
M:
	C = o
	goto N
O:
	ag = a6
	goto P
Q:
	ah = a8
	goto R
k:
	F = 0
	if j(1)<<(uint(base.I64_extend_i32_u(g+-3))%64)&549758042112 == 0 {
		h = F
		goto g
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[26]))), 0, 1))))
	if bi != 112 {
		h = F
		goto g
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[27]))), 0, 1))))
	if bj != 108 {
		h = F
		goto g
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[28]))), 0, 1))))
	if bk == 95 {
		goto ab
	}
	al = 0
ac:
	h = al
g:
	if h == 0 {
		goto m
	}
	bl = *I(p.Add(a, u(f)))
	G = 0
	H = Fn64572(m, bl, 512, G, G)
	a = m.M
	if H == G {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = h
	bm = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = bm
m:
	bn = *I(p.Add(a, u(f)))
	K = 0
	am = Fn64572(m, bn, 128, K, K)
	a = m.M
	if am == K {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 85
ad:
	w = 43
ae:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[28]))), 0, 1))))
	if an == 47 {
		goto n
	}
	if an == 92 {
		goto n
	}
	L = -1
	ao = w + L
	if ao != L {
		w = ao
		goto ae
	}
	N = L
af:
	bo = *I(p.Add(a, u(f)))
	O = 0
	P = Fn64572(m, bo, 64, O, O)
	a = m.M
	if P == O {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 42 - N
	*I(p.Add(a, u(P))) = N + 507772
ag:
	bp = *I(p.Add(a, u(f)))
	Q = 0
	R = Fn64572(m, bp, 256, Q, Q)
	a = m.M
	if R == Q {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 22
	*I(p.Add(a, u(R))) = 265388
ah:
	Fn15195(m, c+4, e+12, c+207)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto o
	}
	br = *I(p.Add(a, v(u(c))+4))
	bs = i(*S(p.Add(a, v(u(c))+15)))
	if bs < 0 {
		goto ai
	}
	ap = c + 4
aj:
	*I(p.Add(a, u(c))) = ap
	bt = Fn9627(m, f, 15128, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto ak
	}
	goto w
ab:
	al = 305676
	goto ac
o:
	bz = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = Fn9629(m, f)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
n:
	N = w
	goto af
ai:
	ap = br
	goto aj
ak:
	bv = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < bw {
		goto al
	}
	bx = *I(p.Add(a, v(u(c))+4))
	by = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, bx, by&2147483647)
	a = m.M
al:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto o
y:
	aq = bS
	goto z
B:
	bU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(bU)
	goto C
}
func Fn47091(m *base.Module, l0 int32) int32 {
	a := m.M
	var aP, j, am, aQ, aR, c, aS, aT, x, an, aU, y, ao, f, ap, z i
	var aV, aW, aX, aq, l, aY, A, C, aZ, a0, D, ar, q, as, E, at i
	var F, a1, G, H, a2, K, L, a3, a4, a5, a6, au, av, d, a7, a8 i
	var N, aw, a9, O, ax, g, ay, P, ba, bb, bc, az, n, bd, Q, R i
	var be, bf, S, aA, r, aB, T, aC, U, bg, V, W, bh, X, Y, bi i
	var bj, bk, bl, aD, bm, bn, bo, bp, e, bq, br, Z, aE, bs, aa, aF i
	var h, aG, ab, bt, bu, bv, aH, o, bw, ac, ad, bx, by, ae, aI, s i
	var aJ, af, aK, ag, bz, ah, ai, bA, aj, ak, bB, bC, bD, bE, bF, b i
	var aL, al, aM, aN, aO, bG, t, bH, bI, bJ, bK, bL, bM, bN, bO, bP i
	var w, bQ i
	_, _, _, _, _, _, _, _, _, _ = a3, a5, bi, bk, bB, bE, bI, bK, bM, bO
	aP = m.G0
	j = aP - 16
	m.G0 = j
	am = l0 + 12
	aQ = Fn47090(m, l0, am)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto f
	}
	c = Fn9626(m, j)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = 0
	an = Fn64572(m, aT, 65536, x, x)
	a = m.M
	if an == x {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 2
s:
	aU = *I(p.Add(a, u(c)))
	y = 0
	ao = Fn64572(m, aU, 2, y, y)
	a = m.M
	if ao == y {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 10026
t:
	f = 0
u:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[29]))), 0, 1))))
	if ap == 47 {
		goto g
	}
	if ap == 92 {
		goto g
	}
	f = f + -1
	goto u
h:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if b == 0 {
		goto v
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if aL == 0 {
		goto w
	}
	al = aL
x:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	Fn9018(m, al, 24)
	a = m.M
	if aM != 0 {
		al = aM
		goto x
	}
w:
	aN = *I(p.Add(a, v(u(b))+16))
	aO = 0
	*I(p.Add(a, v(u(b))+16)) = aO
	if aN == aO {
		goto y
	}
	bG = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, aN, bG<<2)
	a = m.M
y:
	t = *I(p.Add(a, u(b)))
	if t == 0 {
		goto z
	}
	*I(p.Add(a, v(u(b))+4)) = t
	bH = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, bH-t)
	a = m.M
z:
	Fn9018(m, b, 36)
	a = m.M
v:
	bI = Fn46843(m, au)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = Fn47087(m, l0+92)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = Fn47087(m, l0+52)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	bO = Fn47087(m, am)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	w = *I(p.Add(a, u(l0)))
	if w == 0 {
		goto A
	}
	*I(p.Add(a, v(u(l0))+4)) = w
	bQ = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, w, bQ-w)
	a = m.M
A:
	m.G0 = j + 16
	return l0
B:
	bE = Fn9629(m, e)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	goto h
a:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = l0 + 136
i:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if av == 0 {
		goto j
	}
	if av == au {
		goto j
	}
	d = Fn9626(m, j)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = 0
	aw = Fn64572(m, a8, 65536, N, N)
	a = m.M
	if aw == N {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 2
C:
	a9 = *I(p.Add(a, u(d)))
	O = 0
	ax = Fn64572(m, a9, 2, O, O)
	a = m.M
	if ax == O {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 10028
D:
	g = 0
E:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[29]))), 0, 1))))
	if ay == 47 {
		goto k
	}
	if ay == 92 {
		goto k
	}
	g = g + -1
	goto E
g:
	z = 0
	if f != -13 {
		l = z
		goto c
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[30]))), 0, 1))))
	if aV != 112 {
		l = z
		goto c
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[31]))), 0, 1))))
	if aW != 108 {
		l = z
		goto c
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[32]))), 0, 1))))
	if aX == 95 {
		goto F
	}
	aq = 0
G:
	l = aq
c:
	if l == 0 {
		goto l
	}
	aY = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aY, 512, A, A)
	a = m.M
	if C == A {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = l
	aZ = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = aZ
l:
	a0 = *I(p.Add(a, u(c)))
	D = 0
	ar = Fn64572(m, a0, 128, D, D)
	a = m.M
	if ar == D {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 1070
H:
	q = 51
I:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[33]))), 0, 1))))
	if as == 47 {
		goto m
	}
	if as == 92 {
		goto m
	}
	E = -1
	at = q + E
	if at != E {
		q = at
		goto I
	}
	F = E
J:
	a1 = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, a1, 64, G, G)
	a = m.M
	if H == G {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 50 - F
	*I(p.Add(a, u(H))) = F + 505164
K:
	a2 = *I(p.Add(a, u(c)))
	K = 0
	L = Fn64572(m, a2, 256, K, K)
	a = m.M
	if L == K {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 18
	*I(p.Add(a, u(L))) = 82614
L:
	a3 = Fn9627(m, c, 10026, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn9629(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
F:
	aq = 305676
	goto G
m:
	F = q
	goto J
j:
	bo = Fn47090(m, l0, l0+140)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto h
	}
	e = Fn9626(m, j)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Z = 0
	aE = Fn64572(m, br, 65536, Z, Z)
	a = m.M
	if aE == Z {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 2
M:
	bs = *I(p.Add(a, u(e)))
	aa = 0
	aF = Fn64572(m, bs, 2, aa, aa)
	a = m.M
	if aF == aa {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 10027
N:
	h = 0
O:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[29]))), 0, 1))))
	if aG == 47 {
		goto n
	}
	if aG == 92 {
		goto n
	}
	h = h + -1
	goto O
k:
	P = 0
	if g != -13 {
		n = P
		goto d
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[30]))), 0, 1))))
	if ba != 112 {
		n = P
		goto d
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[31]))), 0, 1))))
	if bb != 108 {
		n = P
		goto d
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[32]))), 0, 1))))
	if bc == 95 {
		goto P
	}
	az = 0
Q:
	n = az
d:
	if n == 0 {
		goto o
	}
	bd = *I(p.Add(a, u(d)))
	Q = 0
	R = Fn64572(m, bd, 512, Q, Q)
	a = m.M
	if R == Q {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = n
	be = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = be
o:
	bf = *I(p.Add(a, u(d)))
	S = 0
	aA = Fn64572(m, bf, 128, S, S)
	a = m.M
	if aA == S {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 1076
R:
	r = 51
S:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[33]))), 0, 1))))
	if aB == 47 {
		goto p
	}
	if aB == 92 {
		goto p
	}
	T = -1
	aC = r + T
	if aC != T {
		r = aC
		goto S
	}
	U = T
T:
	bg = *I(p.Add(a, u(d)))
	V = 0
	W = Fn64572(m, bg, 64, V, V)
	a = m.M
	if W == V {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 50 - U
	*I(p.Add(a, u(W))) = U + 505164
U:
	bh = *I(p.Add(a, u(d)))
	X = 0
	Y = Fn64572(m, bh, 256, X, X)
	a = m.M
	if Y == X {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 18
	*I(p.Add(a, u(Y))) = 82614
V:
	bi = Fn9627(m, d, 10028, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn9629(m, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(l0))+184))
	if aD == 0 {
		goto i
	}
	bm = Fn46843(m, aD)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn9018(m, bm, 48)
	a = m.M
	goto i
P:
	az = 305676
	goto Q
p:
	U = r
	goto T
n:
	ab = 0
	if h != -13 {
		o = ab
		goto e
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[30]))), 0, 1))))
	if bt != 112 {
		o = ab
		goto e
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[31]))), 0, 1))))
	if bu != 108 {
		o = ab
		goto e
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[32]))), 0, 1))))
	if bv == 95 {
		goto W
	}
	aH = 0
X:
	o = aH
e:
	if o == 0 {
		goto q
	}
	bw = *I(p.Add(a, u(e)))
	ac = 0
	ad = Fn64572(m, bw, 512, ac, ac)
	a = m.M
	if ad == ac {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = o
	bx = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = bx
q:
	by = *I(p.Add(a, u(e)))
	ae = 0
	aI = Fn64572(m, by, 128, ae, ae)
	a = m.M
	if aI == ae {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 1087
Y:
	s = 51
Z:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[33]))), 0, 1))))
	if aJ == 47 {
		goto r
	}
	if aJ == 92 {
		goto r
	}
	af = -1
	aK = s + af
	if aK != af {
		s = aK
		goto Z
	}
	ag = af
aa:
	bz = *I(p.Add(a, u(e)))
	ah = 0
	ai = Fn64572(m, bz, 64, ah, ah)
	a = m.M
	if ai == ah {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = 50 - ag
	*I(p.Add(a, u(ai))) = ag + 505164
ab:
	bA = *I(p.Add(a, u(e)))
	aj = 0
	ak = Fn64572(m, bA, 256, aj, aj)
	a = m.M
	if ak == aj {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = 18
	*I(p.Add(a, u(ak))) = 82614
ac:
	bB = Fn9627(m, e, 10027, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto B
W:
	aH = 305676
	goto X
r:
	ag = s
	goto aa
b:
	return 0
}
func Fn48454(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, b, c, H, d, J, K, L, N, O, P, Q, R, T, U, e i
	var V, f, W, y, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, g, ak, h, al, z, am, an, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, ay, k, az, l, aA, A, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, n, aO, o, aP, B, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, q, a3, r, a4, C, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, bg, bh, s, bi, t, bj, D, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, w, bx, x, by, E i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, F, bI, bJ, bK, bL, bM, bN i
	var bO, bP i
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 j
	_, _, _, _ = K, bH, bK, bL
	G = m.G0
	b = G - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0+4, 11048388)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4))) = 11048308
	*I(p.Add(a, u(l0))) = 11048060
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11048188
	d = Fn11138(m, b+84, 114188)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn12400(m, l0+28, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto j
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Q {
		goto k
	}
	R = *I(p.Add(a, u(d)))
	Fn9058(m, R)
	a = m.M
k:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+-60)), 0, 4)))
	e = Fn11138(m, b+84, 930942)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = Fn11138(m, b+72, 873325)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	y = l0 + U
	Fn46625(m, y+8, 0, e, f, y+48, y+60)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto l
	}
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ae {
		goto m
	}
	af = *I(p.Add(a, u(f)))
	Fn9058(m, af)
	a = m.M
m:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ag {
		goto n
	}
	ah = *I(p.Add(a, u(e)))
	Fn9058(m, ah)
	a = m.M
n:
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-60)), 0, 4)))
	g = Fn11138(m, b+84, 930378)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = Fn11138(m, b+60, 873293)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	z = l0 + aj
	Fn46625(m, z+8, 1, g, h, z+48, z+60)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto o
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < at {
		goto p
	}
	au = *I(p.Add(a, u(h)))
	Fn9058(m, au)
	a = m.M
p:
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < av {
		goto q
	}
	aw = *I(p.Add(a, u(g)))
	Fn9058(m, aw)
	a = m.M
q:
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+-60)), 0, 4)))
	k = Fn11138(m, b+84, 928237)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	l = Fn11138(m, b+48, 873197)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	A = l0 + ay
	Fn46625(m, A+8, 2, k, l, A+48, A+60)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto r
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aI {
		goto s
	}
	aJ = *I(p.Add(a, u(l)))
	Fn9058(m, aJ)
	a = m.M
s:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aK {
		goto t
	}
	aL = *I(p.Add(a, u(k)))
	Fn9058(m, aL)
	a = m.M
t:
	aM = *I(p.Add(a, u(l0)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+-60)), 0, 4)))
	n = Fn11138(m, b+84, 929324)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	o = Fn11138(m, b+36, 873260)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	B = l0 + aN
	Fn46625(m, B+8, 3, n, o, B+48, B+60)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto u
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aX {
		goto v
	}
	aY = *I(p.Add(a, u(o)))
	Fn9058(m, aY)
	a = m.M
v:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aZ {
		goto w
	}
	a0 = *I(p.Add(a, u(n)))
	Fn9058(m, a0)
	a = m.M
w:
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+-60)), 0, 4)))
	q = Fn11138(m, b+84, 749515)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	r = Fn11138(m, b+24, 983593)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	C = l0 + a2
	Fn46625(m, C+8, 4, q, r, C+48, C+60)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto x
	}
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bc {
		goto y
	}
	bd = *I(p.Add(a, u(r)))
	Fn9058(m, bd)
	a = m.M
y:
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < be {
		goto z
	}
	bf = *I(p.Add(a, u(q)))
	Fn9058(m, bf)
	a = m.M
z:
	bg = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+-60)), 0, 4)))
	s = Fn11138(m, b+84, 927563)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	t = Fn11138(m, b+12, 871300)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto h
	}
	D = l0 + bh
	Fn46625(m, D+8, 5, s, t, D+48, D+60)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto A
	}
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < br {
		goto B
	}
	bs = *I(p.Add(a, u(t)))
	Fn9058(m, bs)
	a = m.M
B:
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bt {
		goto C
	}
	bu = *I(p.Add(a, u(s)))
	Fn9058(m, bu)
	a = m.M
C:
	bv = *I(p.Add(a, u(l0)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+-60)), 0, 4)))
	w = Fn11138(m, b+84, 857133)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	x = Fn11138(m, b, 1432009)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto i
	}
	E = l0 + bw
	Fn46625(m, E+8, 0, w, x, E+72, E+84)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto D
	}
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bM {
		goto E
	}
	bN = *I(p.Add(a, u(x)))
	Fn9058(m, bN)
	a = m.M
E:
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bO {
		goto F
	}
	bP = *I(p.Add(a, u(w)))
	Fn9058(m, bP)
	a = m.M
F:
	m.G0 = b + 96
	return l0
b:
	return 0
a:
	bG = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bH = 11048384
	F = *I(p.Add(a, base.MemoryEA(m, 11048384, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = F
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(F+-60)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, 11048384, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bI)), 0, 4))) = bJ
	bK = Fn46627(m, c+160)
	a = m.M
	bL = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto b
j:
	N = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < O {
		goto G
	}
	P = *I(p.Add(a, u(d)))
	Fn9058(m, P)
	a = m.M
G:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto a
c:
	ab = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ac {
		goto H
	}
	ad = *I(p.Add(a, u(e)))
	Fn9058(m, ad)
	a = m.M
H:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
l:
	Y = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto I
	}
	aa = *I(p.Add(a, u(f)))
	Fn9058(m, aa)
	a = m.M
I:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto c
d:
	aq = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ar {
		goto J
	}
	as = *I(p.Add(a, u(g)))
	Fn9058(m, as)
	a = m.M
J:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
o:
	an = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ao {
		goto K
	}
	ap = *I(p.Add(a, u(h)))
	Fn9058(m, ap)
	a = m.M
K:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto d
e:
	aF = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aG {
		goto L
	}
	aH = *I(p.Add(a, u(k)))
	Fn9058(m, aH)
	a = m.M
L:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto a
r:
	aC = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aD {
		goto M
	}
	aE = *I(p.Add(a, u(l)))
	Fn9058(m, aE)
	a = m.M
M:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto e
f:
	aU = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aV {
		goto N
	}
	aW = *I(p.Add(a, u(n)))
	Fn9058(m, aW)
	a = m.M
N:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
u:
	aR = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aS {
		goto O
	}
	aT = *I(p.Add(a, u(o)))
	Fn9058(m, aT)
	a = m.M
O:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto f
g:
	a9 = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < ba {
		goto P
	}
	bb = *I(p.Add(a, u(q)))
	Fn9058(m, bb)
	a = m.M
P:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
x:
	a6 = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a7 {
		goto Q
	}
	a8 = *I(p.Add(a, u(r)))
	Fn9058(m, a8)
	a = m.M
Q:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto g
h:
	bo = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bp {
		goto R
	}
	bq = *I(p.Add(a, u(s)))
	Fn9058(m, bq)
	a = m.M
R:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
A:
	bl = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bm {
		goto S
	}
	bn = *I(p.Add(a, u(t)))
	Fn9058(m, bn)
	a = m.M
S:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto h
i:
	bD = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bE {
		goto T
	}
	bF = *I(p.Add(a, u(w)))
	Fn9058(m, bF)
	a = m.M
T:
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
D:
	bA = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bB {
		goto U
	}
	bC = *I(p.Add(a, u(x)))
	Fn9058(m, bC)
	a = m.M
U:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto i
}
func Fn53287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a9, c, A, C, s, D, ai, aj, ak, al, ba, am, an, ao, ap, bb i
	var aq, Z, ar, bc, as, at, au, E, t, av, aw, bd, ax, ay, az, aA i
	var F, be, bf, bg, bh, bi, bj, bk, bl, bm, G, K, aB, aC, n, g i
	var w, aD, aE, bn, aF, aG, bo, aH, bp, bq, aI, br, f, bs, bt, o i
	var aJ, bu, bv, aK, L, N, O, P, Q, aL, aa, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, ab, bG, bH, bI, aM, bJ, aN, aO, bK, aP, q i
	var bL, bM, aQ, bN, bO, bP, bQ, d, ac, x, aR, aS, bR, bS, bT, aT i
	var aU, bU, bV, bW, bX, aV, bY, bZ, b0, z, b1, aW, b2, e, b3, b4 i
	var r, aX, b5, b6, aY, R, S, T, W, X, aZ, ad, b7, b8, b9, ca i
	var cb, cc, cd, ce, ae, cf, cg, ch, ci, a0, cj, a1, ck, cl, af, cm i
	var cn, a2, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, ag i
	var cB, ah, a3, a4, a5, cC, cD, cE, cF, a6, Y, a7, a8, cG i
	var cH, y, l, cI, cJ, cK, cL, cM, cN, cO j
	_, _, _, _, _, _, _, _, _, _, _, _ = bj, bL, bO, bR, bU, cr, cy, cI, cJ, cK, cL, cM
	a9 = m.G0
	c = a9 - 1152
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	s = c + 1144
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	ai = 24
	aj = 65280
	ak = 8
	al = D<<(uint(ai)%32) | D&aj<<(uint(ak)%32) | (i(u(D)>>(uint(ak)%32))&aj | i(u(D)>>(uint(ai)%32)))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1150)), 0, 1))))
	am = i(u(al)>>6) & 15
	if am != 0 {
		goto q
	}
	an = 16384
r:
	ao = an & 130560
	ap = ba<<16&-131072 | ao
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aq = i(u(al)>>1) & 15
	if aq != 0 {
		goto s
	}
	Z = ap & 16645632
	ar = ao
t:
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 2))) = h(Z)
	bc = i(u(Z) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1150)), 0, 1))) = b(bc)
	*I(p.Add(a, u(s))) = ar | bb&-131072
	as = 24
	at = 65280
	au = 8
	E = A<<(uint(as)%32) | A&at<<(uint(au)%32) | (i(u(A)>>(uint(au)%32))&at | i(u(A)>>(uint(as)%32)))
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(t) < 32769 {
		goto u
	}
	av = 4194304
v:
	if u(t) < 16385 {
		goto w
	}
	aw = av
x:
	bd = base.I32_div_u_s(aw, t)
	ax = 24
	ay = 65280
	az = 8
	aA = C<<(uint(ax)%32) | C&ay<<(uint(az)%32) | (i(u(C)>>(uint(az)%32))&ay | i(u(C)>>(uint(ax)%32)))
	if u(bd<<2+aA) <= u(E) {
		G = t
		K = E
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if l0 != 0 {
		goto h
	}
	if F == 0 {
		goto h
	}
	be = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if F != be {
		goto i
	}
h:
	if F != 0 {
		goto y
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, 0, 18408297, 1))))
	if bf&255 != 0 {
		goto i
	}
y:
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if F != bg {
		G = t
		K = E
		goto e
	}
	bh = 0
	bi = i(*B(p.Add(a, base.MemoryEA(m, 0, 18408353, 1))))
	if bi&255 == bh {
		G = t
		K = E
		goto e
	}
i:
	bj = Fn53288(m, l1, l2, l3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, k[34]))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	G = bl
	K = bm
e:
	aB = c + 572
	aC = c + 28
	n = G
	g = aA
	w = 0
z:
	if l0 == 0 {
		goto A
	}
	if g == 0 {
		goto B
	}
A:
	if u(n) < 32769 {
		goto C
	}
	aD = 4194304
D:
	if u(n) < 16385 {
		goto E
	}
	aE = aD
F:
	bn = base.I32_div_u_s(aE, n)
	if u(K) < u(bn+g) {
		goto j
	}
	if 3 < u(w) {
		goto j
	}
B:
	if u(n) < 32769 {
		goto G
	}
	aF = 4194304
H:
	if u(n) < 16385 {
		goto I
	}
	aG = aF
J:
	bo = base.I32_div_u_s(aG, n)
	aH = bo + g
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4))) = aH
	bp = *I(p.Add(a, u(s)))
	Fn57541(m, l2+12, aH, 4, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aI = (bp&131071 + -1) & g
	if aI != 0 {
		goto c
	}
	if g == 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	br = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(c))+8)) = br
	f = Fn53761(m, c+8, s, 4, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	aJ = *I(p.Add(a, u(f)))
	if u(aJ+51200015) < 399999 {
		goto f
	}
	bu = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if aJ == bu {
		goto f
	}
	bv = 0
	aK = *I(p.Add(a, k[34]))
	if aK == bv {
		goto f
	}
	base.MemoryFill(m, o, i(0), aK)
f:
	L = *I(p.Add(a, v(u(f))+4))
	N = 24
	O = 65280
	P = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = L<<(uint(N)%32) | L&O<<(uint(P)%32) | (i(u(L)>>(uint(P)%32))&O | i(u(L)>>(uint(N)%32)))
	Q = *I(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 34, 4))) = Q<<(uint(N)%32) | Q&O<<(uint(P)%32) | (i(u(Q)>>(uint(P)%32))&O | i(u(Q)>>(uint(N)%32)))
	if bt == 0 {
		goto L
	}
	aL = i(*B(p.Add(a, v(u(f))+73)))
	if aL != 0 {
		goto M
	}
	aa = 0
N:
	if aa == 0 {
		goto O
	}
	bw = *I(p.Add(a, v(u(f))+64))
	base.MemoryFill(m, bw, i(0), aa)
O:
	bx = *I(p.Add(a, v(u(f))+64))
	by = *I(p.Add(a, v(u(o))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4))) = by
	bz = *I(p.Add(a, v(u(f))+64))
	bA = *I(p.Add(a, v(u(o))+34))
	*I(p.Add(a, base.MemoryEA(m, v(u(bz)), 34, 4))) = bA
	bB = *I(p.Add(a, v(u(f))+64))
	cH = *J(p.Add(a, v(u(o))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(bB)), 16, 8))) = cH
L:
	bC = *I(p.Add(a, v(u(f))+184))
	Fn57536(m, bC, 59, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(f))+184))
	Fn57541(m, bE+24, 9, 2, l3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(f))+80))
	if ab == 0 {
		goto k
	}
	bG = *I(p.Add(a, u(f)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	if bG != bH {
		goto P
	}
	bI = base.AtomicLoad32_8u(m, ab, i(32))
	aM = *I(p.Add(a, v(u(f))+88))
	bJ = *I(p.Add(a, v(u(f))+80))
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bJ, i(24), 4)))))
	if aM != aN {
		goto Q
	}
	if bI != 0 {
		goto R
	}
Q:
	if aM != aN {
		goto k
	}
K:
	aO = *I(p.Add(a, v(u(l1))+20))
	if u(aO+51200015) < 399999 {
		goto c
	}
	bK = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if aO == bK {
		goto c
	}
	aP = c + 16
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = y
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = q
	*I(p.Add(a, u(aP))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = q
	*J(p.Add(a, v(u(c))+540)) = y
	*I(p.Add(a, v(u(c))+12)) = aC
	bL = 20
	bM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	aQ = 1
	bN = bM + aQ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(bN))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = q
	*J(p.Add(a, v(u(c))+1084)) = y
	*I(p.Add(a, v(u(c))+560)) = aB
	*I(p.Add(a, v(u(c))+556)) = aB
	bO = 564
	bP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	bQ = bP + aQ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(bQ))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = q
	*B(p.Add(a, v(u(c))+1098)) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = q
	d = c + 8
	ac = 1
	x = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = l
	aR = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(ac)
	*I(p.Add(a, v(u(d))+1084)) = x
	*J(p.Add(a, v(u(d))+1076)) = l
	aS = c + 572
	*I(p.Add(a, v(u(d))+548)) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = x
	*I(p.Add(a, u(aR))) = aS
	bR = 556
	bS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bT = bS + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bT))
	*J(p.Add(a, u(d))) = l
	aT = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = l
	*I(p.Add(a, v(u(d))+540)) = x
	*J(p.Add(a, v(u(d))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = x
	aU = c + 28
	*I(p.Add(a, v(u(d))+4)) = aU
	*I(p.Add(a, u(aT))) = aU
	bU = 12
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bW = bV + ac
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bW))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = l
	*H(p.Add(a, v(u(d))+1088)) = h(x)
	*B(p.Add(a, v(u(d))+1090)) = b(x)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bX = i(*B(p.Add(a, v(u(l1))+73)))
	if bX != 1 {
		goto l
	}
	aV = *I(p.Add(a, v(u(c))+1108))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV<<2)), 14862258, 1))))
	if bY != 1 {
		goto S
	}
	*I(p.Add(a, v(u(c))+1108)) = 2
S:
	if aV != 2 {
		goto l
	}
	bZ = i(*B(p.Add(a, v(u(c))+1098)))
	if bZ != 1 {
		goto T
	}
	b0 = *I(p.Add(a, v(u(c))+1100))
	z = b0<<6&8128 + 18416584
	b1 = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch b1 + -1 {
	case 0, 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	default:
	}
	cI = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, z, i(0), 8))), base.Ui64(j(1))))
d:
	aW = 0
	*I(p.Add(a, v(u(c))+1100)) = aW
	*B(p.Add(a, v(u(c))+1098)) = b(aW)
T:
	*I(p.Add(a, v(u(c))+1108)) = 2
l:
	*I(p.Add(a, v(u(c))+4)) = g + 1
	b2 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, u(c))) = b2
	e = Fn53761(m, c, s, 4, c+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	aX = *I(p.Add(a, u(e)))
	if u(aX+51200015) < 399999 {
		goto g
	}
	b5 = *I(p.Add(a, k[35]))
	if aX == b5 {
		goto g
	}
	b6 = 0
	aY = *I(p.Add(a, k[34]))
	if aY == b6 {
		goto g
	}
	base.MemoryFill(m, r, i(0), aY)
g:
	R = *I(p.Add(a, v(u(e))+4))
	S = 24
	T = 65280
	W = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = R<<(uint(S)%32) | R&T<<(uint(W)%32) | (i(u(R)>>(uint(W)%32))&T | i(u(R)>>(uint(S)%32)))
	X = *I(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 34, 4))) = X<<(uint(S)%32) | X&T<<(uint(W)%32) | (i(u(X)>>(uint(W)%32))&T | i(u(X)>>(uint(S)%32)))
	if b4 == 0 {
		goto Y
	}
	aZ = i(*B(p.Add(a, v(u(e))+73)))
	if aZ != 0 {
		goto Z
	}
	ad = 0
aa:
	if ad == 0 {
		goto ab
	}
	b7 = *I(p.Add(a, v(u(e))+64))
	base.MemoryFill(m, b7, i(0), ad)
ab:
	b8 = *I(p.Add(a, v(u(e))+64))
	b9 = *I(p.Add(a, v(u(r))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4))) = b9
	ca = *I(p.Add(a, v(u(e))+64))
	cb = *I(p.Add(a, v(u(r))+34))
	*I(p.Add(a, base.MemoryEA(m, v(u(ca)), 34, 4))) = cb
	cc = *I(p.Add(a, v(u(e))+64))
	cN = *J(p.Add(a, v(u(r))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(cc)), 16, 8))) = cN
Y:
	cd = *I(p.Add(a, v(u(e))+184))
	Fn57536(m, cd, 59, c+8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(e))+80))
	if ae == 0 {
		goto m
	}
	cf = *I(p.Add(a, u(e)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	if cf == cg {
		goto ac
	}
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	an = i(512) << (uint(am) % 32)
	goto r
s:
	Z = ap | 131072
	ar = i(512) << (uint(aq) % 32) & 130048
	goto t
u:
	av = 2097152
	goto v
w:
	aw = 1048576
	goto x
a:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	cA = *I(p.Add(a, v(u(l1))+20))
	ag = Fn53289(m, l2, cA, g, l3, c+8)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(c))+8))
	if ah == 0 {
		goto o
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 184, 4)))
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3)), 24, 2))))
	a5 = 8
	if (a4<<(uint(a5)%32)|i(u(a4)>>(uint(a5)%32)))&65535 == 9 {
		goto o
	}
	Fn53495(m, ah, a3, 9, l3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
o:
	Fn53290(m, ag, l3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if aI != 0 {
		goto ad
	}
	Fn53291(m, l2, ag, l3)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a6 = w
ae:
	Y = *I(p.Add(a, k[34]))
	if u(Y) < 32769 {
		goto af
	}
	a7 = 4194304
ag:
	if u(Y) < 16385 {
		goto ah
	}
	a8 = a7
ai:
	cG = base.I32_div_u_s(a8, Y)
	n = Y
	g = cG + g
	w = a6
	goto z
aj:
	cy = Fn53157(m, c+8)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto c
j:
	if w == -1 {
		goto ak
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	*I(p.Add(a, v(u(l1))+104)) = cw + w
	m.G0 = c + 1152
	return
C:
	aD = 2097152
	goto D
E:
	aE = 1048576
	goto F
G:
	aF = 2097152
	goto H
I:
	aG = 1048576
	goto J
P:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1469743, 509650, 1530)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aa = i(512) << (uint(aL) % 32)
	goto N
b:
	cq = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = Fn53157(m, c+8)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
X:
	cM = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, z, i(0), 8))), base.Ui64(j(1))))
	goto d
W:
	cL = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, z, i(0), 8))), base.Ui64(j(1))))
	goto d
V:
	cK = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, z, i(0), 8))), base.Ui64(j(1))))
	goto d
U:
	cJ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, z, i(0), 8))), base.Ui64(j(1))))
	goto d
Z:
	ad = i(512) << (uint(aZ) % 32)
	goto aa
al:
	af = *I(p.Add(a, v(u(e))+184))
	cm = 1280
	*H(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 2))) = h(cm)
	cn = *I(p.Add(a, v(u(e))+8))
	a2 = i(u(cn<<2&524284+7) >> 3)
	if a2 == 0 {
		goto am
	}
	base.MemoryFill(m, af+94, i(0), a2)
am:
	Fn57536(m, af, 27, c+8)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	Fn57561(m, c+8)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	goto aj
m:
	Fn58989(m, 1469743, 509650, 1555)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	goto n
ac:
	ci = base.AtomicLoad32_8u(m, ae, i(32))
	a0 = *I(p.Add(a, v(u(e))+88))
	cj = *I(p.Add(a, v(u(e))+80))
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cj, i(24), 4)))))
	if a0 != a1 {
		goto p
	}
	if ci == 0 {
		goto p
	}
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto n
p:
	if a0 == a1 {
		goto al
	}
	goto m
ak:
	Fn58989(m, 1465282, 509650, 1581)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn54500(m, l2+24, ag+8, l3)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a6 = w + 1
	goto ae
af:
	a7 = 2097152
	goto ag
ah:
	a8 = 1048576
	goto ai
}
func Fn54700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aR, b, aS, S, T, aT, W, aU, aV, aW, d, aX, s, aY, aZ i
	var a0, t, w, a1, x, X, h, l, Y, Z, y, z, a2, aa, a3, ab i
	var a4, ac, c, a5, a6, ad, a7, n, a8, a9, ba, bb, bc, bd, A, be i
	var bf, bg, bh, bi, bj, bk, ae, bl, o, bm, bn, bo, bp, bq, br, bs i
	var bt, q, bu, bv, bw, bx, by, bz, g, bA, af, bB, C, bC, ag, bD i
	var bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, ah, D, ai, bT, aj, ak j
	var al, E, bU, am, an, ao, ap, F, bV, aq, ar, bW, bX, bY, bZ, b0 j
	var b1, b2, b3, b4, as, at, G, b5, au, av, H, b6, K, b7, b8, L j
	var b9, aw, ax, ay, N, ca, az, aA, aB, aC, O, cb, aD, aE, e, P j
	var aF, f, aG, aH, r, aI, aJ, aK, aL, aM, Q, cc, aN, aO, aP, aQ j
	var cd, ce, cf j
	_, _, _, _, _, _, _, _ = aX, a1, bc, bl, br, by, bF, ce
	R = 0
	aR = m.G0
	b = aR - 752
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 716, 4))) = R
	aS = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aS+384)), 0, 4)))
	T = Fn58992(m, 1574050, l2, 1978160)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if l0 == 0 {
		g = R
		goto b
	}
	W = 0
	Fn54699(m, l0, b+48, W)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 724, 4))) = 182
	*I(p.Add(a, v(u(b))+720)) = 501622
	bJ = *J(p.Add(a, v(u(b))+720))
	*J(p.Add(a, v(u(b))+32)) = bJ
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, aV, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = Fn9478(m, b+48)
	a = m.M
	if u(d) < 15 {
		goto e
	}
	aX = 0
	bK = *J(p.Add(a, k[36]))
	bL = *J(p.Add(a, v(u(b))+48))
	bM = *J(p.Add(a, k[37]))
	bN = *J(p.Add(a, k[38]))
	bO = *J(p.Add(a, k[39]))
	bP = *J(p.Add(a, k[40]))
	bQ = *J(p.Add(a, k[41]))
	bR = *J(p.Add(a, k[42]))
	bS = *J(p.Add(a, k[43]))
	ah = 0
	s = 14870720
	D = ah
	ai = ah
f:
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s+base.I32_wrap_i64(j(v(bK^bL^bM^bN^bO^bP^bQ^bR^bS)>>(uint(D)%64)))&255<<6)), 0, 8)))
	aj = bT ^ ai
	ak = D + 8
	if ak != 64 {
		s = s + 8
		D = ak
		ai = aj
		goto f
	}
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i) i)(m, b+48|8, d+-8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	t = 14870720
	al = 0
	E = 0
g:
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(aj)>>(uint(E)%64)))&255<<6)), 0, 8)))
	am = bU ^ al
	an = E + 8
	if an != 64 {
		t = t + 8
		al = am
		E = an
		goto g
	}
	ao = 0
	w = 14870720
	ap = ao
	F = ao
h:
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(w+base.I32_wrap_i64(j(v(am^base.I64_extend_i32_u(aZ))>>(uint(F)%64)))&255<<6)), 0, 8)))
	aq = bV ^ ap
	ar = F + 8
	if ar != 64 {
		w = w + 8
		ap = aq
		F = ar
		goto h
	}
	e = aq
c:
	a2 = *I(p.Add(a, k[44]))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 40, 4)))
	Fn52871(m, b+728, aa+16, b+751)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ab = b + 16
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 8)))
	aF = 0
	f = 32
	aG = j(v(e) >> (uint(f) % 64))
	aH = j(v(P) >> (uint(f) % 64))
	r = 4294967295
	aI = e & r
	aJ = P & r
	aK = aI * aJ
	aL = j(v(aK)>>(uint(f)%64)) + aI*aH
	aM = aL&r + aG*aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8))) = aF*P + aF*e + aG*aH + j(v(aL)>>(uint(f)%64)) + j(v(aM)>>(uint(f)%64))
	*J(p.Add(a, u(ab))) = aM<<(uint(f)%64) | aK&r
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4)))
	Q = *J(p.Add(a, v(u(b))+728))
	cc = *J(p.Add(a, v(u(b))+24))
	aN = e - Q*cc
	if v(aN) < v(Q) {
		goto i
	}
	aO = Q
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(a4+base.I32_wrap_i64(aN-aO)<<2)), 0, 4)))
	if ac == 0 {
		goto k
	}
	c = ac
l:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	a6 = Fn9471(m, a5, b+48)
	a = m.M
	if a6 == 0 {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if ad != 0 {
		c = ad
		goto l
	}
k:
	a7 = 0
	n = *I(p.Add(a, k[44]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(a7))
	a8 = base.AtomicLoad32_8u(m, n, i(28))
	if a8 != 1 {
		goto n
	}
	a9 = 0
	base.AtomicStore32_8(m, n, i(28), a9)
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 0
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = bd + 1
n:
	A = 0
	be = Fn54127(m, S, b+716, b+48, A, A, A)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = be
b:
	*I(p.Add(a, v(u(b))+44)) = 231
	*I(p.Add(a, v(u(b))+40)) = 511730
	cf = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = cf
	Fn52839(m, 18425304, b+8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	af = Fn57814(m, l1, T)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if af == 0 {
		goto o
	}
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(18425304), 4))), u(C))
	bC = base.AtomicLoad32_8u(m, C, i(18425332))
	if bC != 1 {
		goto p
	}
	ag = 0
	base.AtomicStore32_8(m, ag, i(18425332), ag)
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 18425308, 4)))
	Fn57688(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = 0
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = bG + 1
p:
	if g == 0 {
		goto q
	}
	Fn54131(m, g, S, b+716, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
q:
	Fn9058(m, T)
	a = m.M
	m.G0 = b + 752
	return af
a:
	return 0
e:
	if u(d) < 8 {
		h = W
		H = -6002749292947317447
		goto r
	}
	a1 = 0
	bW = *J(p.Add(a, k[36]))
	bX = *J(p.Add(a, v(u(b))+48))
	bY = *J(p.Add(a, k[37]))
	bZ = *J(p.Add(a, k[38]))
	b0 = *J(p.Add(a, k[39]))
	b1 = *J(p.Add(a, k[40]))
	b2 = *J(p.Add(a, k[41]))
	b3 = *J(p.Add(a, k[42]))
	b4 = *J(p.Add(a, k[43]))
	as = 0
	x = 14870720
	at = as
	G = as
s:
	X = 8
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(x+base.I32_wrap_i64(j(v(bW^bX^bY^bZ^b0^b1^b2^b3^b4)>>(uint(G)%64)))&255<<6)), 0, 8)))
	au = b5 ^ at
	av = G + 8
	if av != 64 {
		x = x + X
		at = au
		G = av
		goto s
	}
	h = X
	H = au
r:
	if d&7 == 0 {
		e = H
		goto c
	}
	if d&4 != 0 {
		goto t
	}
	l = h
	K = 0
u:
	if d&2 == 0 {
		Z = l
		L = K
		goto v
	}
	Y = b + 48 | l
	b7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	b8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 1, 1))))
	Z = l + 2
	L = b7<<8 | b8<<16 | K
v:
	if d&1 == 0 {
		aw = L
		goto w
	}
	b9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(b+48+Z)), 0, 1))))
	aw = L | b9
w:
	ax = 0
	y = 14870720
	ay = ax
	N = ax
x:
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(H)>>(uint(N)%64)))&255<<6)), 0, 8)))
	az = ca ^ ay
	aA = N + 8
	if aA != 64 {
		y = y + 8
		ay = az
		N = aA
		goto x
	}
	aB = 0
	z = 14870720
	aC = aB
	O = aB
y:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(z+base.I32_wrap_i64(j(v(az^aw)>>(uint(O)%64)))&255<<6)), 0, 8)))
	aD = cb ^ aC
	aE = O + 8
	if aE != 64 {
		z = z + 8
		aC = aD
		O = aE
		goto y
	}
	e = aD
	goto c
t:
	b6 = j(*U(p.Add(a, base.MemoryEA(m, v(u(b+48|h)), 0, 4))))
	l = h | 4
	K = b6 << 24
	goto u
m:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 62, 1))))
	if bg&16 == 0 {
		goto z
	}
	Fn53909(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
z:
	Fn52872(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	bk = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if bk&16 == bj {
		goto d
	}
	ae = 0
	bl = 18427480
	aP = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ae, i(18427480), 8)))))
	aQ = aP + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ae, i(18427480), 8))), v(aQ))
	cd = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if aP < cd {
		goto d
	}
	*J(p.Add(a, k[46])) = aQ
d:
	ce = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(336), 8))), base.Ui64(j(1))))
	o = *I(p.Add(a, u(c)))
	bm = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(bm))
	bn = base.AtomicLoad32_8u(m, o, i(28))
	if bn != 1 {
		goto A
	}
	bo = 0
	base.AtomicStore32_8(m, o, i(28), bo)
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn57688(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = 0
	bs = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = bs + 1
A:
	bt = 0
	q = *I(p.Add(a, k[44]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(bt))
	bu = base.AtomicLoad32_8u(m, q, i(28))
	if bu != 1 {
		g = c
		goto b
	}
	bv = 0
	base.AtomicStore32_8(m, q, i(28), bv)
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn57688(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = 0
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = bz + 1
	g = c
	goto b
i:
	aO = 0
	goto j
o:
	Fn58989(m, 333919, 511730, 234)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bv, c, ap, y, bw, bx, aG, aH, by, q, bz, bA, bB, aI, bC, bD i
	var bE, bF, aJ, bG, bH, bI, bJ, bK, aK, bL, bM, bN, G, bO, aL, H i
	var bP, ad, bQ, ae, aq, z, h, af, aM, bR, K, aN, aO, L, bS, N i
	var aP, aQ, O, bT, P, aR, aS, aT, Q, bU, aU, r, d, e, bV, ag i
	var ar, bW, aV, aW, aX, as, at, ah, A, C, ai, aY, bX, aZ, R, a0 i
	var a1, au, bY, t, bZ, a2, k, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, a3, cd, ce, cf, cg, ch, a4, ci, cj, av, ck, cl i
	var cm, T, cn, a5, V, co, aj, cp, ak, aw, l, D, al, a6, cq, W i
	var a7, a8, X, cr, Y, a9, ba, Z, cs, aa, bb, bc, bd, ab, ct, be i
	var s, f, g, cu, am, ax, cv, bf, bg, bh, ay, az, an, E, F, ao i
	var bi, cw, bj, ac, aA, aB, bk, bl, bm, bn, bo, bp, bq, br, aC, cx i
	var w, cy, aD, n, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, x, cJ i
	var o, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, bs, cU, cV, bt, cW i
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc i
	var dd, de, df, dg, dh, aE, di, dj, dk, aF, dl, dm, bu i
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB j
	_, _, _, _ = bP, co, da, dl
	bv = m.G0
	c = bv - 256
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = ap + 88
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 8)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bx = *I(p.Add(a, v(u(l1))+4))
	aG = bw + bx + -1
	do = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 72, 8)))
	aH = Fn55069(m, y, 1, dn, aG, 0, do)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	if aH != 10 {
		bu = aH
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = 11159176
	*I(p.Add(a, v(u(c))+228)) = 23332
	*I(p.Add(a, v(u(c))+220)) = y
	q = Fn55098(m, c+236, c+220)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto s
	}
	bF = *I(p.Add(a, v(u(c))+232))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	if aJ == 0 {
		goto t
	}
	bG = *I(p.Add(a, v(u(c))+220))
	m.T0[aJ].(func(*base.Module, i))(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto u
	}
t:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn57606(m, c+112, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto e
	}
	dq = *J(p.Add(a, v(u(c))+112))
	aK = *I(p.Add(a, u(l0)))
	dr = j(*U(p.Add(a, base.MemoryEA(m, v(u(aK)), 64, 4))))
	if v(dq) <= v(dr) {
		goto v
	}
	bL = i(*B(p.Add(a, v(u(l1))+9)))
	if bL&1 != 0 {
		aF = 10
		goto k
	}
v:
	bM = 1
	*B(p.Add(a, v(u(l1))+10)) = b(bM)
	ds = *J(p.Add(a, v(u(aK))+32))
	Fn55073(m, y, aG, ds, c+112, 100)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	G = Fn9646(m, c+48, c+112)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto e
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	bP = base.B2i32(H < 0)
	if H < 0 {
		goto w
	}
	ad = G
x:
	bQ = *I(p.Add(a, v(u(G))+4))
	if H < 0 {
		goto y
	}
	ae = H
z:
	aq = ad + ae
	if ae < 8 {
		goto l
	}
	z = ae
	h = ad
A:
	af = z + -7
	aM = 0
	if h&3 == aM {
		goto m
	}
	if af == 0 {
		goto m
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if bR != 105 {
		goto B
	}
	A = h
	C = af
f:
	ai = A
	aY = C
C:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if bX != 105 {
		goto D
	}
	R = ai
E:
	if R == 0 {
		goto l
	}
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	if dt == 6874014074445718121 {
		au = R
		goto F
	}
	a0 = R + 1
	a1 = aq - a0
	if 7 < a1 {
		z = a1
		h = a0
		goto A
	}
l:
	au = aq
F:
	if -1 < H {
		goto G
	}
	bY = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, aL, bY&2147483647)
	a = m.M
G:
	t = Fn9646(m, c+48, c+112)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	if au == aq {
		goto H
	}
	a2 = au - ad
I:
	k = Fn7955(m, c+36, t, a2, -1, c+24)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto J
	}
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < b5 {
		goto K
	}
	b6 = *I(p.Add(a, u(t)))
	b7 = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
K:
	b8 = *I(p.Add(a, u(l0)))
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(b8)), 32, 8)))
	Fn55075(m, y, dv, c+48, 58)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto e
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	m.T0[ca].(func(*base.Module, i))(m, q)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*I(p.Add(a, v(u(q))+8)) = 18245
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	*I(p.Add(a, v(u(q))+12)) = 9916788
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	if a3 == 0 {
		goto L
	}
	cd = *I(p.Add(a, u(q)))
	m.T0[a3].(func(*base.Module, i))(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto M
	}
L:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if ch < 0 {
		goto N
	}
	a4 = k
O:
	Fn55058(m, c+48, a4)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, v(u(l1))+4))
	av = cj + -1
	*I(p.Add(a, v(u(l1))+4)) = av
	if av == 0 {
		goto P
	}
	ck = i(*B(p.Add(a, v(u(l1))+9)))
	if ck&1 != 0 {
		goto Q
	}
P:
	cl = *I(p.Add(a, u(l0)))
	cm = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 1))) = b(cm)
	T = Fn9646(m, c+24, c+48)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	co = base.B2i32(V < 0)
	if V < 0 {
		goto R
	}
	aj = T
S:
	cp = *I(p.Add(a, v(u(T))+4))
	if V < 0 {
		goto T
	}
	ak = V
U:
	aw = aj + ak
	if ak < 11 {
		goto n
	}
	l = aj
	D = ak
V:
	al = D + -10
	a6 = 0
	if l&3 == a6 {
		goto o
	}
	if al == 0 {
		goto o
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if cq != 112 {
		goto W
	}
	E = l
	F = al
g:
	ao = E
	bi = F
X:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if cw != 112 {
		goto Y
	}
	ac = ao
Z:
	if ac == 0 {
		goto n
	}
	aA = ac
	aB = 11158680
	bk = 11
aa:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if bl != bm {
		goto ab
	}
	bn = 1
	bo = bk + -1
	if bo != 0 {
		aA = aA + bn
		aB = aB + bn
		bk = bo
		goto aa
	}
	bp = 0
ac:
	if bp == 0 {
		aC = ac
		goto ad
	}
	bq = ac + 1
	br = aw - bq
	if 10 < br {
		l = bq
		D = br
		goto V
	}
n:
	aC = aw
ad:
	if -1 < V {
		goto ae
	}
	cx = *I(p.Add(a, v(u(T))+8))
	Fn9018(m, a5, cx&2147483647)
	a = m.M
ae:
	w = Fn9646(m, c+12, c+48)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if aC == aw {
		goto af
	}
	aD = aC - aj
ag:
	n = Fn7955(m, c+24, w, 0, aD+-1, c)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto ah
	}
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < cG {
		goto ai
	}
	cH = *I(p.Add(a, u(w)))
	cI = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
ai:
	x = Fn9646(m, c, c+48)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto h
	}
	o = Fn7955(m, c+12, x, aD, -1, c+255)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto aj
	}
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < cP {
		goto ak
	}
	cQ = *I(p.Add(a, u(x)))
	cR = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, cQ, cR&2147483647)
	a = m.M
ak:
	*I(p.Add(a, v(u(l1))+4)) = 0
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if cT < 0 {
		goto al
	}
	bs = n
am:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cV = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if cV < 0 {
		goto an
	}
	bt = o
ao:
	Fn55059(m, bs, bt)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto ap
	}
	dc = i(*S(p.Add(a, v(u(o))+11)))
	if -1 < dc {
		goto aq
	}
	dd = *I(p.Add(a, u(o)))
	de = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, dd, de&2147483647)
	a = m.M
aq:
	df = i(*S(p.Add(a, v(u(n))+11)))
	if -1 < df {
		goto ar
	}
	dg = *I(p.Add(a, u(n)))
	dh = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, dg, dh&2147483647)
	a = m.M
ar:
	aE = 10
as:
	di = i(*S(p.Add(a, v(u(k))+11)))
	if -1 < di {
		aF = aE
		goto k
	}
	dj = *I(p.Add(a, u(k)))
	dk = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
	aF = aE
k:
	dl = Fn55100(m, q)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto d
	}
	bu = aF
r:
	m.G0 = c + 256
	return bu
d:
	return 0
s:
	bA = i(m.ExcTag)
	dp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	if aI == 0 {
		goto at
	}
	bC = *I(p.Add(a, v(u(c))+220))
	m.T0[aI].(func(*base.Module, i))(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto au
	}
at:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(dp)
		m.ExcPending = 1
	}
	goto d
au:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c9 = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	da = Fn55100(m, q)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto d
	}
	{
		m.ExcTag = u(c9)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	goto d
w:
	ad = aL
	goto x
y:
	ae = bQ
	goto z
i:
	R = 0
	goto E
b:
	if r == 0 {
		goto i
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if bV == 105 {
		at = d
		ah = e
		goto p
	}
	if u(e) < 4 {
		at = d
		ah = e
		goto p
	}
	ag = d
	ar = e
av:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	aV = bW ^ 1768515945
	aW = -2139062144
	if (16843008-aV|aV)&aW != aW {
		A = ag
		C = ar
		goto f
	}
	aX = ag + 4
	as = ar + -4
	if 3 < u(as) {
		ag = aX
		ar = as
		goto av
	}
	at = aX
	ah = as
p:
	if ah == 0 {
		goto i
	}
	A = at
	C = ah
	goto f
m:
	r = base.B2i32(af != aM)
	d = h
	e = af
	goto b
B:
	K = z + -8
	aN = 0
	aO = base.B2i32(K != aN)
	L = h + 1
	if L&3 == aN {
		r = aO
		d = L
		e = K
		goto b
	}
	if K == 0 {
		r = aO
		d = L
		e = K
		goto b
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if bS == 105 {
		A = L
		C = K
		goto f
	}
	N = z + -9
	aP = 0
	aQ = base.B2i32(N != aP)
	O = h + 2
	if O&3 == aP {
		r = aQ
		d = O
		e = N
		goto b
	}
	if N == 0 {
		r = aQ
		d = O
		e = N
		goto b
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if bT == 105 {
		A = O
		C = N
		goto f
	}
	P = z + -10
	aR = 0
	aS = base.B2i32(P != aR)
	aT = 3
	Q = h + aT
	if Q&aT == aR {
		r = aS
		d = Q
		e = P
		goto b
	}
	if P == 0 {
		r = aS
		d = Q
		e = P
		goto b
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if bU == 105 {
		A = Q
		C = P
		goto f
	}
	aU = z + -11
	r = base.B2i32(aU != 0)
	d = h + 4
	e = aU
	goto b
D:
	aZ = aY + -1
	if aZ != 0 {
		ai = ai + 1
		aY = aZ
		goto C
	}
	goto i
J:
	b1 = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < b2 {
		goto aw
	}
	b3 = *I(p.Add(a, u(t)))
	b4 = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
aw:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto e
H:
	a2 = -1
	goto I
a:
	c5 = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < c6 {
		goto ax
	}
	c7 = *I(p.Add(a, u(k)))
	c8 = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, c7, c8&2147483647)
	a = m.M
ax:
	{
		m.ExcTag = u(c5)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	goto e
M:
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
	a4 = cg
	goto O
Q:
	cE = Fn55076(m, y, 11158652, 11158680, 11158692, av)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aE = cE
	goto as
R:
	aj = a5
	goto S
T:
	ak = cp
	goto U
j:
	ac = 0
	goto Z
c:
	if s == 0 {
		goto j
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if cu == 112 {
		az = f
		an = g
		goto q
	}
	if u(g) < 4 {
		az = f
		an = g
		goto q
	}
	am = f
	ax = g
ay:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bf = cv ^ 1886417008
	bg = -2139062144
	if (16843008-bf|bf)&bg != bg {
		E = am
		F = ax
		goto g
	}
	bh = am + 4
	ay = ax + -4
	if 3 < u(ay) {
		am = bh
		ax = ay
		goto ay
	}
	az = bh
	an = ay
q:
	if an == 0 {
		goto j
	}
	E = az
	F = an
	goto g
o:
	s = base.B2i32(al != a6)
	f = l
	g = al
	goto c
W:
	W = D + -11
	a7 = 0
	a8 = base.B2i32(W != a7)
	X = l + 1
	if X&3 == a7 {
		s = a8
		f = X
		g = W
		goto c
	}
	if W == 0 {
		s = a8
		f = X
		g = W
		goto c
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if cr == 112 {
		E = X
		F = W
		goto g
	}
	Y = D + -12
	a9 = 0
	ba = base.B2i32(Y != a9)
	Z = l + 2
	if Z&3 == a9 {
		s = ba
		f = Z
		g = Y
		goto c
	}
	if Y == 0 {
		s = ba
		f = Z
		g = Y
		goto c
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if cs == 112 {
		E = Z
		F = Y
		goto g
	}
	aa = D + -13
	bb = 0
	bc = base.B2i32(aa != bb)
	bd = 3
	ab = l + bd
	if ab&bd == bb {
		s = bc
		f = ab
		g = aa
		goto c
	}
	if aa == 0 {
		s = bc
		f = ab
		g = aa
		goto c
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if ct == 112 {
		E = ab
		F = aa
		goto g
	}
	be = D + -14
	s = base.B2i32(be != 0)
	f = l + 4
	g = be
	goto c
Y:
	bj = bi + -1
	if bj != 0 {
		ao = ao + 1
		bi = bj
		goto X
	}
	goto j
ab:
	bp = bl - bm
	goto ac
ah:
	cA = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < cB {
		goto az
	}
	cC = *I(p.Add(a, u(w)))
	cD = *I(p.Add(a, v(u(w))+8))
	Fn9018(m, cC, cD&2147483647)
	a = m.M
az:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	goto a
af:
	aD = -1
	goto ag
h:
	c1 = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < c2 {
		goto aA
	}
	c3 = *I(p.Add(a, u(n)))
	c4 = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, c3, c4&2147483647)
	a = m.M
aA:
	{
		m.ExcTag = u(c1)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	goto a
aj:
	cL = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cM = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < cM {
		goto aB
	}
	cN = *I(p.Add(a, u(x)))
	cO = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, cN, cO&2147483647)
	a = m.M
aB:
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	goto h
ap:
	cX = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cY {
		goto aC
	}
	cZ = *I(p.Add(a, u(o)))
	c0 = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, cZ, c0&2147483647)
	a = m.M
aC:
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto h
al:
	bs = cS
	goto am
an:
	bt = cU
	goto ao
}
func Fn55330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, c, ag, ah, ai, aj, ak, t, al, am, an, w, ao, x, ap, aq i
	var ar, y, as, d, at, au, z, av, aw, ax, e, ay, A, az, aA, aB i
	var aC, aD, C, D, f, aE, E, aF, aG, aH, aI, aJ, l, aK, aL, aM i
	var aN, aO, aP, aQ, F, aR, h, G, H, aS, K, aT, aU, L, aV, b i
	var aW, N, aX, aY, k, aZ, a0, O, a1, n, a2, a3, o, a4, a5, a6 i
	var P, a7, Q, a8, a9, q, ba, bb, bc, bd, be, bf, R, S, bg, bh i
	var T, bi, bj, bk, V, W, bl, r, X, bm, bn, Y, bo, bp, bq, br i
	var bs, Z, bt, aa, bu, ab, bv, bw, bx, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, ac i
	var s, ad, ae, g, bH, bI j
	_, _ = aw, aP
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if ag == ah {
		goto n
	}
	Fn58989(m, 1464278, 509275, 635)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	return ac
d:
	Fn55332(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	bF = *I(p.Add(a, v(u(l0))+8))
	bG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bF, i(0), 4)))))
	ac = bG
	goto f
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aj = base.AtomicLoad32_8u(m, l0, i(4))
	if aj == 0 {
		goto o
	}
	Fn58989(m, 781529, 509275, 636)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
o:
	t = *I(p.Add(a, v(u(l0))+8))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 84, 4)))
	if al == 0 {
		goto g
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if am == 0 {
		goto p
	}
	Fn58989(m, 204584, 509275, 639)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
g:
	Fn55157(m, c+24, t, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 33, 1))))
	if as&8 == 0 {
		goto q
	}
	d = *I(p.Add(a, v(u(l0))+8))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if at == 0 {
		goto r
	}
	Fn58989(m, 204682, 509275, 699)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
p:
	w = Fn9055(m, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if w != 0 {
		goto s
	}
	x = Fn9036(m, 4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 9706628
	Fn9040(m, x, 9706744, 3542)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
s:
	*I(p.Add(a, v(u(l0))+76)) = w
	goto g
c:
	return 0
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	aR = *I(p.Add(a, v(u(c))+24))
	h = 0
t:
	if u(l2) <= u(h) {
		goto u
	}
	G = *I(p.Add(a, v(u(l0))+64))
	H = Fn9055(m, 32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if H != 0 {
		goto v
	}
	K = Fn9036(m, 4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
w:
	aP = Fn55224(m, l, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto h
q:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if aN == y {
		goto h
	}
	Fn58989(m, 35791, 509275, 726)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 49, 1))))
	if av&8 == 0 {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	aw = Fn54762(m, z, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = Fn9055(m, 24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if e != 0 {
		goto y
	}
	A = Fn9036(m, 4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 9706628
	Fn9040(m, A, 9706744, 3542)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
i:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if aK == aL {
		goto w
	}
	Fn58989(m, 1465101, 509275, 722)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
x:
	C = *I(p.Add(a, v(u(d))+24))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	f = Fn9055(m, 32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if f != 0 {
		goto z
	}
	E = Fn9036(m, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 9706628
	Fn9040(m, E, 9706744, 3542)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
y:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = s
	*I(p.Add(a, u(e))) = 11160888
	ad = *J(p.Add(a, v(u(c))+16))
	if ad != s {
		goto A
	}
	Fn58989(m, 1082605, 509275, 95)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto B
	}
	goto b
A:
	*I(p.Add(a, v(u(d))+20)) = e
	*J(p.Add(a, v(u(e))+8)) = ad
	aD = *I(p.Add(a, v(u(d))+24))
	l = aD
	goto i
B:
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
z:
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = ae
	*I(p.Add(a, v(u(f))+16)) = D
	*I(p.Add(a, u(f))) = 11153408
	*J(p.Add(a, v(u(f))+8)) = ae
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 33, 1))))
	if aH&8 != 0 {
		goto C
	}
	Fn58989(m, 793761, 339352, 83)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto D
	}
	goto b
C:
	*I(p.Add(a, v(u(d))+20)) = f
	l = C
	goto i
D:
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
j:
	Y = *I(p.Add(a, v(u(l0))+8))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 96, 1))))
	if bo != 1 {
		goto e
	}
	bp = *I(p.Add(a, v(u(l0))+64))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 32, 1))))
	if bq&64 == 0 {
		goto e
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if br == 0 {
		goto E
	}
	Fn58989(m, 204706, 509275, 750)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
k:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm+X<<2)), 0, 4)))
	*I(p.Add(a, v(u(r))+4)) = bn
	goto d
u:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if bh != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+12)) = 740
	*I(p.Add(a, v(u(c))+8)) = 509275
	bH = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = bH
	T = l1 + 8
	Fn55168(m, T, 65536, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if bj != 0 {
		goto j
	}
	bk = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, v(u(l0))+8))
	W = 10
	bl = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(W), base.Ui32(i(13))))
	if bl != W {
		goto d
	}
	r = V
	X = bk
	goto k
v:
	L = Fn55249(m, H, G, aR)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b = Fn9055(m, 96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if b != 0 {
		goto F
	}
	N = Fn9036(m, 4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 9706628
	Fn9040(m, N, 9706744, 3542)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
F:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = k
	*I(p.Add(a, v(u(b))+48)) = k
	*I(p.Add(a, v(u(b))+16)) = -1
	*I(p.Add(a, v(u(b))+8)) = k
	*I(p.Add(a, v(u(b))+4)) = L
	*I(p.Add(a, u(b))) = h
	g = 0
	*J(p.Add(a, v(u(b))+24)) = g
	*J(p.Add(a, v(u(b))+56)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+16)) = b
	Fn55331(m, l0+24, c+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 18516956, 4)))
	O = Fn55187(m, a0, 512, F)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+40))
	*I(p.Add(a, v(u(b))+40)) = O
	if n == 0 {
		o = O
		goto G
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	Fn9058(m, n-a2)
	a = m.M
	a3 = *I(p.Add(a, v(u(b))+40))
	o = a3
G:
	if o == 0 {
		goto l
	}
	*J(p.Add(a, v(u(b))+56)) = base.I64_extend_i32_u(F)
	*I(p.Add(a, v(u(b))+48)) = o
	a4 = *I(p.Add(a, v(u(l0))+16))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 33, 1))))
	if a5&16 == 0 {
		goto m
	}
	a6 = *I(p.Add(a, v(u(l0))+8))
	P = Fn9055(m, 24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if P != 0 {
		goto H
	}
	Q = Fn9036(m, 4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 9706628
	Fn9040(m, Q, 9706744, 3542)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
m:
	h = h + 1
	goto t
l:
	bf = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, v(u(l0))+8))
	S = 10
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), base.Ui32(S), base.Ui32(i(13))))
	if bg == S {
		r = R
		X = bf
		goto k
	}
	goto d
H:
	q = Fn55376(m, P, a6, G)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+92)) = q
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if bb == 0 {
		goto I
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if bc != 0 {
		goto m
	}
I:
	bd = Fn55184(m, L)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9058(m, bd)
	a = m.M
	goto l
e:
	Fn55332(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = base.AtomicLoad32_8u(m, l0, i(4))
	if bB != 0 {
		ac = 10
		goto f
	}
	Fn58989(m, 781556, 509275, 765)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
E:
	Z = *I(p.Add(a, v(u(Y))+8))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 496, 4)))
	bI = *J(p.Add(a, v(u(Z))+48))
	aa = Fn9055(m, 48)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aa != 0 {
		goto J
	}
	ab = Fn9036(m, 4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 9706628
	Fn9040(m, ab, 9706744, 3542)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
J:
	bx = *I(p.Add(a, v(u(l0))+16))
	by = Fn55285(m, aa, bx, bI, bt)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+72)) = by
	goto e
	goto c
}
func Fn56379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var au, c, av, aw, r, s, ax, t, ay, G, g, K, az, aA, L, aB i
	var N, O, aC, aD, aE, d, w, n, P, Q, aF, aG, aH, R, S, aI i
	var aJ, aK, T, aL, W, aM, X, aN, aO, aP, aQ, aR, aS, aT, Y, aU i
	var aV, aW, Z, x, aX, aa, aY, aZ, a0, a1, ab, a2, ac, a3, a4, ad i
	var a5, a6, a7, ae, a8, a9, ba, bb, bc, af, bd, be, ag, e, bf, bg i
	var ah, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, ai i
	var aj, ak, al, bv, y, am, bw, an, bx, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ao i
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, ap, l, b5, b6, b7 i
	var aq, b8, b9, z i
	var ar, ca, A, cb, cc, o, f, cd, ce, cf, cg, ch, C, ci, cj, D j
	var ck, q, E, as, F, at, cl, cm, cn, co, cp, cq j
	_, _, _, _, _, _, _, _, _, _, _ = az, aC, aF, aI, aU, ba, bH, bI, b8, ck, cl
	au = m.G0
	c = au - 1168
	m.G0 = c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if av != 0 {
		goto k
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32956, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 100, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ax != 0 {
		goto e
	}
	t = *I(p.Add(a, k[47]))
	ar = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t, i(64), 8)))))
	if -1 < ar {
		A = ar
		goto l
	}
	ca = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t, i(72), 8)))))
	A = ca
l:
	cb = base.I64_div_u_s(A, j(496))
	cc = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t, i(2752), 8)))))
	if v(A+cb<<4+12) <= v(cc) {
		goto e
	}
	Fn57126(m, t)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
e:
	G = c + 32
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = o
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = g
	K = c + 44
	*I(p.Add(a, u(G))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = g
	*J(p.Add(a, v(u(c))+556)) = o
	*I(p.Add(a, v(u(c))+28)) = K
	az = 36
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	L = 1
	aB = aA + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(aB))
	N = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = g
	O = c + 588
	*I(p.Add(a, u(N))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = g
	*J(p.Add(a, v(u(c))+1100)) = o
	*I(p.Add(a, v(u(c))+572)) = O
	aC = 580
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	aE = aD + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(aE))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = g
	*B(p.Add(a, v(u(c))+1114)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = g
	d = c + 24
	w = 1
	n = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	P = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(w)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = f
	Q = c + 588
	*I(p.Add(a, v(u(d))+548)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = n
	*I(p.Add(a, u(P))) = Q
	aF = 556
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aH = aG + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aH))
	*J(p.Add(a, u(d))) = f
	R = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = n
	S = c + 44
	*I(p.Add(a, v(u(d))+4)) = S
	*I(p.Add(a, u(R))) = S
	aI = 12
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aK = aJ + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aK))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 2162
	*I(p.Add(a, v(u(c))+1160)) = 518209
	cd = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = cd
	T = r + 472
	Fn58611(m, T, 0, c+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	W = Fn53755(m, c+24, 8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 128
	X = 1
	aN = Fn53299(m, c+20, s, X, 0, c+24, X)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN != 0 {
		goto m
	}
	Fn57561(m, c+24)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aq = 14
n:
	b8 = Fn53157(m, c+24)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	z = aq
f:
	m.G0 = c + 1168
	return z
g:
	aq = 10
	goto n
k:
	bc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(bc)
	af = l0 + 32828
	*I(p.Add(a, v(u(c))+24)) = af
	Fn8039(m, af)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 1))) = b(be)
	if l1 != 0 {
		goto o
	}
	ag = 16432
p:
	e = l0 + ag
	bf = Fn56383(m, e, l2, c+1160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto q
	}
	ah = 10
	bh = i(*B(p.Add(a, v(u(c))+1160)))
	if bh != 1 {
		l = ah
		goto d
	}
	bi = i(*B(p.Add(a, v(u(c))+28)))
	if bi != 0 {
		goto r
	}
	Fn8001(m, 63, 482176)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
b:
	a9 = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = Fn53157(m, c+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto c
m:
	aQ = Fn54443(m, r, 4, c+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *I(p.Add(a, v(u(r))+20))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 48, 4)))
	Y = i(u(aT)>>1) & 15
	if Y != 0 {
		goto t
	}
	ce = *J(p.Add(a, k[48]))
	*J(p.Add(a, v(u(c))+1160)) = ce
u:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 184, 4)))
	a0 = 0
	a1 = *I(p.Add(a, k[49]))
	ab = Fn53429(m, a1, s, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if l1 != 0 {
		goto v
	}
	ac = 46
w:
	a3 = Fn53296(m, aZ+ac+38, s, c+1160, c+24, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	ad = Fn53306(m, ab, c+1160, a3, -1, 113, c+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	Fn53430(m, ab)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = ad + 1
	Fn57561(m, c+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(c))+20))
	if ae == 0 {
		goto g
	}
	Fn53483(m, s, ae)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto g
t:
	*I(p.Add(a, v(u(c))+1160)) = i(512) << (uint(Y) % 32) & 130048
	aU = 0
	aV = i(*H(p.Add(a, k[50])))
	aW = i(*B(p.Add(a, k[51])))
	Z = (aV | aW<<16) & 131071
	if Z != 0 {
		goto x
	}
	x = 147456
y:
	*H(p.Add(a, v(u(c))+1164)) = h(x)
	aX = i(*B(p.Add(a, v(u(c))+1166)))
	aa = 16
	aY = i(u(aX<<(uint(aa)%32)&16515072|x) >> (uint(aa) % 32))
	*B(p.Add(a, v(u(c))+1166)) = b(aY)
	goto u
x:
	x = Z | 131072
	goto y
v:
	ac = 36
	goto w
d:
	b5 = i(*B(p.Add(a, v(u(c))+28)))
	if b5 != 1 {
		z = l
		goto f
	}
	b6 = *I(p.Add(a, v(u(c))+24))
	Fn8040(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	z = l
	goto f
h:
	if bQ != 0 {
		goto z
	}
	ap = 11
A:
	l = ap
	goto d
B:
	b1 = *I(p.Add(a, v(u(c))+24))
	Fn8040(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	b3 = 0
	*B(p.Add(a, v(u(c))+28)) = b(b3)
	Fn8005(m, l0+32852)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	goto h
a:
	bX = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bY != 1 {
		goto C
	}
	bZ = *I(p.Add(a, v(u(c))+24))
	Fn8040(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
C:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto c
o:
	ag = 36
	goto p
q:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 1))))
	if bp != 0 {
		goto D
	}
	bq = *I(p.Add(a, v(u(l3))+8))
	m.T0[bq].(func(*base.Module, i))(m, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
D:
	cg = Fn7923(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16388), 4)))))
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16392), 4)))))
	if bt != bu {
		goto E
	}
F:
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32960, 4)))
	if aj == ai {
		y = ai
		goto i
	}
	ak = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 264, 4)))
	if al == ak {
		y = ak
		goto i
	}
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, al, i(6288), 4)))))
	y = base.B2i32(bv != 0)
i:
	am = 12
	if y != 0 {
		l = am
		goto d
	}
	bw = i(*B(p.Add(a, v(u(l0))+v(k[52]))))
	if bw&1 != 0 {
		l = am
		goto d
	}
	an = *I(p.Add(a, v(u(l0))+v(k[53])))
	if an != 10 {
		l = an
		goto d
	}
	ch = Fn7923(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	C = ch + 10000000
G:
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16388), 4)))))
	bz = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16392), 4)))))
	if by != bz {
		goto H
	}
	ci = Fn7923(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if C <= ci {
		goto I
	}
	cj = Fn7923(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	D = C - cj
	if D < 1 {
		goto J
	}
	ck = Fn7923(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = Fn7920(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if base.B2i32(q == 0) == 0 {
		goto K
	}
	F = 0
j:
	at = F + D
L:
	Fn8008(m, l0+32900, c+24, at)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cl = Fn7923(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
J:
	cm = Fn7923(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if cm < C {
		goto G
	}
I:
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16388), 4)))))
	bI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16392), 4)))))
H:
	bJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16388), 4)))))
	bK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(16392), 4)))))
	if bJ == bK {
		goto F
	}
E:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 1))))
	if bM != 0 {
		goto M
	}
	bN = *I(p.Add(a, v(u(l4))+8))
	m.T0[bN].(func(*base.Module, i))(m, l4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
M:
	bP = 0
	*B(p.Add(a, v(u(c))+1160)) = b(bP)
	bQ = Fn56383(m, e, l2, c+1160)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	cn = Fn7923(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, v(u(l0))+4))
	ao = 1
	*I(p.Add(a, v(u(l0))+4)) = bT + ao
	co = base.I64_div_s(cn-cg, j(1000))
	cp = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = co + cp
	bU = i(*B(p.Add(a, v(u(c))+1160)))
	if bU != ao {
		goto h
	}
	bV = i(*B(p.Add(a, v(u(c))+28)))
	if bV != 0 {
		goto B
	}
	Fn8001(m, 63, 482176)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto s
r:
	bk = *I(p.Add(a, v(u(c))+24))
	Fn8040(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 0
	*B(p.Add(a, v(u(c))+28)) = b(bm)
	Fn8005(m, l0+32852)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	l = ah
	goto d
K:
	if q < 1 {
		goto N
	}
	if 9223372036854775 < v(q) {
		E = 9223372036854775807
		goto O
	}
P:
	E = q * 1000
O:
	as = 9223372036854775807
	if D^as < E {
		at = as
		goto L
	}
	F = E
	goto j
N:
	if 18437520701672696841 <= v(q) {
		goto P
	}
	F = j(-9223372036854775807 - 1)
	goto j
z:
	ap = 10
	goto A
}
func Fn56490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var aX u
	a := m.M
	var aa, aY, c, aZ, a0, ab, a1, ac, a2, a3, ad, ae, a4, af, a5, a6 i
	var a7, D, E, a8, s, ag, d, g, a9, ba, bb, bc, F, ah, ai, aj i
	var ak, G, l, bd, al, o, be, bf, r, bg, am, bh, bi, an, ao, K i
	var e, bj, ap, bk, aq, bl, bm, bn, ar, bo, bp, as, bq, br, at, bs i
	var t, L, bt, bu, bv, q, bw, au, av, bx, N, aw, ax, O, w, P i
	var Q, ay, az, aA, by, bz, bA, n, aB, bB, bC, bD, bE, aC, bF, bG i
	var bH, bI, aD, bJ, bK, bL, bM, aE, bN, bO, bP, bQ, aF, bR, bS, bT i
	var bU, bV, bW, aG, bX, bY, aH, aI, aJ, bZ, R, x, b0, T, aK, b1 i
	var V, f, W, b2, aL, b3, b4, b5, b6, b7, b8, b9, aM, ca, cb, aN i
	var cc, cd, ce, aO, y, X, cf, cg, ch, ci, cj, ck, Y, z, Z, cl i
	var cm, A, C i
	var cn, aP, aQ, aR, aS, aT, aU, aV, aW, co, cp, cq, cr, cs, ct j
	_, _, _, _, _, _, _, _, _, _ = a3, a4, a5, a6, b3, b7, ce, ch, cj, cl
	aa = 0
	aY = m.G0
	c = aY - 736
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = l0
	*I(p.Add(a, v(u(c))+708)) = aa
	aZ = Fn15245(m, l0, 256)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	if aZ != 0 {
		A = c
		C = aa
		goto e
	}
	ab = 17820852
	a1 = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if a1&15 != 0 {
		goto k
	}
	ac = 0
	a2 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ab, i(4), 4))), base.Ui32(ac), base.Ui32(i(10))))
	if a2 == ac {
		goto l
	}
k:
	a3 = Fn9547(m, ab, 0)
	a = m.M
l:
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18408208, 4)))
	if ae != 0 {
		goto m
	}
	a4 = Fn9550(m, 17820852)
	a = m.M
	A = c
	C = ad
e:
	m.G0 = A + 736
	return C
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
m:
	af = c + 48
	a5 = Fn9465(m, af, ae)
	a = m.M
	a6 = Fn9550(m, 17820852)
	a = m.M
	a7 = *I(p.Add(a, v(u(c))+716))
	D = 0
	E = Fn54127(m, a7, c+708, af, D, D, D)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+712)) = E
	if E == 0 {
		A = c
		C = ad
		goto e
	}
	s = 0
	*B(p.Add(a, v(u(c))+32)) = b(s)
	*I(p.Add(a, v(u(c))+44)) = c + 708
	*I(p.Add(a, v(u(c))+40)) = c + 716
	*I(p.Add(a, v(u(c))+36)) = c + 712
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 320, 4)))
	if ag == s {
		z = c
		Z = s
		goto g
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 44, 4)))
	if d == 0 {
		z = c
		Z = s
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if g != 0 {
		goto n
	}
	Fn58989(m, 206756, 507062, 2771)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto f
g:
	cl = Fn56530(m, z+32)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto d
	}
	A = z
	C = Z
	goto e
h:
	z = c
	Z = Y
	goto g
a:
	ci = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = Fn56530(m, c+32)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto d
	}
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto d
n:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if ba == 0 {
		goto o
	}
	Fn58989(m, 203291, 507062, 2772)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto f
o:
	*I(p.Add(a, v(u(c))+28)) = 2774
	*I(p.Add(a, v(u(c))+24)) = 507062
	cn = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = cn
	Fn54721(m, d, c+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
j:
	F = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 244, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if ai == F {
		ak = F
		G = F
		goto p
	}
	aj = *I(p.Add(a, v(u(ah))+4))
	ak = aj
	G = aj + ai*24
p:
	l = ak
q:
	bd = base.B2i32(l == G)
	if l == G {
		goto r
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	be = *I(p.Add(a, k[0]))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 88, 4)))
	r = Fn52801(m, c+720, bf*84|1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l))+4))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	an = bi
	ao = 0
s:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if K != bh {
		an = K
		ao = K
		goto s
	}
	e = ao
i:
	if e != 0 {
		goto t
	}
	f = 0
c:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if W == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4))) = W
	Fn9058(m, W)
	a = m.M
u:
	if f == 0 {
		l = l + 24
		goto q
	}
r:
	b2 = m.G1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b2+376)), 0, 4)))
	b3 = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(aL)))
	b4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(1))))
	if b4|268435456 != -1 {
		goto v
	}
	b5 = *I(p.Add(a, v(u(d))+28))
	Fn57688(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = 0
	b8 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = b8 + 1
v:
	if bd == 0 {
		goto w
	}
	Y = 0
	goto h
b:
	b1 = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if V == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4))) = V
	Fn9058(m, V)
	a = m.M
x:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
t:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 108, 4)))
	ap = *I(p.Add(a, k[0]))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 108, 4)))
	if bj != bk {
		goto y
	}
	at = e + 16
z:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	t = 0
A:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if u(bt) <= u(t) {
		goto B
	}
	bu = *I(p.Add(a, v(u(L))+4))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	q = bu + bv*t
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	au = bw
	av = 0
	aP = 0
C:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	if u(bx) <= u(av) {
		goto D
	}
	N = au
	aQ = 0
E:
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	aR = aQ | base.I64_extend_i32_u(aw&127)
	ax = N + 1
	if -1 < aw {
		N = ax
		aQ = aR << 7
		goto E
	}
	aS = aR + aP
	O = ax
F:
	w = O + 1
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if P == 0 {
		goto G
	}
	aT = base.I64_extend_i32_u(P) & 127
	if 0 <= P {
		goto H
	}
	aA = w
	aW = aT
I:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bz = Fn56519(m, by, bs)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	n = 0
	if bz != 0 {
		f = n
		goto c
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	co = *J(p.Add(a, u(q)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 32, 4)))
	bD = m.T0[bC].(func(*base.Module, i, j, i) i)(m, aB, co, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if bD != 0 {
		f = n
		goto c
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	cp = *J(p.Add(a, v(u(q))+8))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 32, 4)))
	bH = m.T0[bG].(func(*base.Module, i, j, i) i)(m, aC, cp, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH != 0 {
		f = n
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	cq = j(*U(p.Add(a, v(u(q))+20)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 32, 4)))
	bL = m.T0[bK].(func(*base.Module, i, j, i) i)(m, aD, cq, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if bL != 0 {
		f = n
		goto c
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 32, 4)))
	bP = m.T0[bO].(func(*base.Module, i, j, i) i)(m, aE, aS, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 0 {
		f = n
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 32, 4)))
	bT = m.T0[bS].(func(*base.Module, i, j, i) i)(m, aF, aW&4294967295, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if bT != 0 {
		f = n
		goto c
	}
	bV = *I(p.Add(a, v(u(g))+4))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	aG = Fn14820(m, bV, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if aG == 0 {
		O = aA
		goto F
	}
	if aG != 135 {
		f = n
		goto c
	}
	f = 1
	goto c
y:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	ar = Fn65624(m, aq, bl+(aq^-1), ap, bm, bn, al, c+732)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	bp = *I(p.Add(a, v(u(c))+724))
	as = *I(p.Add(a, u(r)))
	if u(ar) < u(bp-as) {
		goto J
	}
	Fn58989(m, 1469029, 507062, 2667)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	goto f
J:
	br = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(as+ar)), 0, 1))) = b(br)
	at = r
	goto z
B:
	aH = *I(p.Add(a, v(u(e))+8))
	aI = *I(p.Add(a, v(u(l))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if aH != aJ {
		goto K
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	R = e
L:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	if x != bZ {
		goto M
	}
	e = 0
	goto i
D:
	t = t + 1
	goto A
G:
	bY = *I(p.Add(a, v(u(q))+16))
	au = w
	av = w - bY
	aP = aS
	goto C
H:
	Q = w
	aU = aT
N:
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	aV = aU<<7 | base.I64_extend_i32_u(ay&127)
	az = Q + 1
	if -1 < ay {
		Q = az
		aU = aV
		goto N
	}
	aA = az
	aW = aV
	goto I
K:
	T = aH
O:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if aK != aJ {
		T = aK
		goto O
	}
	e = T
	goto i
M:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if base.B2i32(R == b0) == 0 {
		e = x
		goto i
	}
	R = x
	goto L
w:
	b9 = *I(p.Add(a, v(u(c))+716))
	aM = 0
	ca = Fn27328(m, b9, g, 135, 1, aM, aM)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aN = 1
	if ca != 0 {
		Y = aN
		goto h
	}
	cc = Fn28206(m, g)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		Y = aN
		goto h
	}
	ce = base.AtomicFence(m)
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if aO < 1 {
		goto P
	}
	y = aO
Q:
	aX++
	if aX&16383 == 0 {
		base.SpinRelax()
	}
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(y), base.Ui32(y+-1)))
	if X == y {
		goto R
	}
	if 0 < X {
		y = X
		goto Q
	}
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 8))) = base.I64_extend_i32_u(i(507062)) | 12060268167168
	cs = *J(p.Add(a, v(u(c))+720))
	*J(p.Add(a, v(u(c))+8)) = cs
	Fn58609(m, d, 0, c+8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto j
R:
	cg = 2808
	*H(p.Add(a, v(u(d))+50)) = h(cg)
	*I(p.Add(a, v(u(d))+40)) = 507062
	ch = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(aL)))
	goto j
}
func Fn56498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, aN, aO, x, n, aP, o, q, r, s, aQ, aR, y, z, c, A i
	var e, aS, aT, aU, aV, B, C, aW, aX, aY, aZ, E, F, a0, a1, a2 i
	var a3, G, H, a4, a5, a6, a7, J, K, a8, a9, ba, bb, L, N, bc i
	var bd, be, bf, O, P, bg, bh, bi, bj, Q, R, bk, bl, bm, bn, S i
	var T, bo, bp, bq, br, V, W, bs, bt, bu, bv, X, Y, bw, bx, by i
	var bz, g, Z, bA, bB, bC, bD, aa, bE, bF, bG, bH, ab, bI, bJ, bK i
	var bL, ac, ad, bM, bN, bO, bP, ae, af, bQ, bR, bS, bT, ag, ah, bU i
	var bV, bW, bX, f, ai, bY, bZ, b0, b1, aj, b2, b3, b4, b5, ak, b6 i
	var b7, b8, b9, al, ca, cb, cc, cd, h, t, am, an, ao, ce, cf, cg i
	var ch, ci, cj, ap, aq, ck, cl, cm, cn, co, cp, cq, ar, as, cr, cs i
	var ct, cu, cv, cw, cx, at, cy, cz, cA, cB, au, av, cC, cD, cE, cF i
	var aw, ax, cG, cH, cI, cJ, ay, az, cK, cL, cM, cN, l, aA, cO, cP i
	var cQ, cR, aB, cS, cT, cU, cV, aC, cW, cX, cY, cZ, aD, aE, c0, c1 i
	var c2, c3, aF, aG, c4, c5, c6, c7, aH, aI, c8, c9, da, db, w, aJ i
	var dc, dd, de, df, dg, dh, di, aK, dj, b, aL i
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz j
	var dA, dB, dC, dD, dE, dF j
	var dG, dH, dI, dJ, dK, dL, dM d
	aM = Fn15245(m, l0, 256)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		aL = 0
		goto d
	}
	aO = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	n = Fn9060(m, 1, x*192)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if x == 0 {
		b = aO
		goto b
	}
	o = 0
	q = o
	r = o
	s = o
e:
	aQ = *I(p.Add(a, k[54]))
	Fn53770(m, aQ+q, s, n)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	y = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = n + r
	dk = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 32, 4)))
	aU = m.T0[aT].(func(*base.Module, i, j, i) i)(m, A, dk, y)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		b = y
		goto b
	}
	B = 1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	dl = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 32, 4)))
	aY = m.T0[aX].(func(*base.Module, i, j, i) i)(m, C, dl, B)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		b = B
		goto b
	}
	E = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	dm = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 32, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, j, i) i)(m, F, dm, E)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		b = E
		goto b
	}
	G = 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	dn = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 32, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, j, i) i)(m, H, dn, G)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		b = G
		goto b
	}
	J = 1
	K = *I(p.Add(a, v(u(c))+8))
	do = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 32, 4)))
	ba = m.T0[a9].(func(*base.Module, i, j, i) i)(m, K, do, J)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		b = J
		goto b
	}
	L = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	dp = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 32, 4)))
	be = m.T0[bd].(func(*base.Module, i, j, i) i)(m, N, dp, L)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		b = L
		goto b
	}
	O = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	dq = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 32, 4)))
	bi = m.T0[bh].(func(*base.Module, i, j, i) i)(m, P, dq, O)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		b = O
		goto b
	}
	Q = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	dr = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4))))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 32, 4)))
	bm = m.T0[bl].(func(*base.Module, i, j, i) i)(m, R, dr, Q)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		b = Q
		goto b
	}
	S = 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	ds = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4))))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 32, 4)))
	bq = m.T0[bp].(func(*base.Module, i, j, i) i)(m, T, ds, S)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		b = S
		goto b
	}
	V = 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	dt = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 4))))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 32, 4)))
	bu = m.T0[bt].(func(*base.Module, i, j, i) i)(m, W, dt, V)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		b = V
		goto b
	}
	X = 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	du = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4))))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 32, 4)))
	by = m.T0[bx].(func(*base.Module, i, j, i) i)(m, Y, du, X)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		b = X
		goto b
	}
	g = 1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	dv = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4))))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 32, 4)))
	bC = m.T0[bB].(func(*base.Module, i, j, i) i)(m, Z, dv, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		b = g
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 28, 4)))
	bG = m.T0[bF].(func(*base.Module, i, d) i)(m, aa, dG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		b = g
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 28, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, d) i)(m, ab, dH)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		b = g
		goto b
	}
	ac = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	dw = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+52)), 0, 4))))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 32, 4)))
	bO = m.T0[bN].(func(*base.Module, i, j, i) i)(m, ad, dw, ac)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		b = ac
		goto b
	}
	ae = 1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	dx = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 4))))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 32, 4)))
	bS = m.T0[bR].(func(*base.Module, i, j, i) i)(m, af, dx, ae)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		b = ae
		goto b
	}
	ag = 1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	dy = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+60)), 0, 4))))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 32, 4)))
	bW = m.T0[bV].(func(*base.Module, i, j, i) i)(m, ah, dy, ag)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		b = ag
		goto b
	}
	f = 1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	dz = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 4))))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 32, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i, j, i) i)(m, ai, dz, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		b = f
		goto b
	}
	aj = *I(p.Add(a, v(u(c))+68))
	dI = *D(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 28, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, d) i)(m, aj, dI)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		b = f
		goto b
	}
	ak = *I(p.Add(a, v(u(c))+72))
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 28, 4)))
	b8 = m.T0[b7].(func(*base.Module, i, d) i)(m, ak, dJ)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		b = f
		goto b
	}
	al = *I(p.Add(a, v(u(c))+76))
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 28, 4)))
	cc = m.T0[cb].(func(*base.Module, i, d) i)(m, al, dK)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		b = f
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	t = e + 80
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if am == 0 {
		goto f
	}
	an = 1
	ao = 1000
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 4)))
	cf = base.I32_div_u_s(ce*ao, am)
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 32, 4)))
	ci = m.T0[ch].(func(*base.Module, i, j, i) i)(m, h, base.I64_extend_i32_u(ao-cf), an)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		b = an
		goto b
	}
	ap = 1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(e+132)), 0, 4)))
	cl = *I(p.Add(a, u(t)))
	cm = base.I32_div_u_s(ck*1000, cl)
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 32, 4)))
	cp = m.T0[co].(func(*base.Module, i, j, i) i)(m, aq, base.I64_extend_i32_u(cm), ap)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		b = ap
		goto b
	}
	ar = 1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 4)))
	cs = *I(p.Add(a, u(t)))
	ct = base.I32_div_u_s(cr*1000, cs)
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 32, 4)))
	cw = m.T0[cv].(func(*base.Module, i, j, i) i)(m, as, base.I64_extend_i32_u(ct), ar)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto c
	}
	b = ar
b:
	Fn9058(m, n)
	a = m.M
	aL = b
d:
	return aL
a:
	return 0
g:
	b = di
	goto b
c:
	ay = 1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	dA = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 4))))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 32, 4)))
	cM = m.T0[cL].(func(*base.Module, i, j, i) i)(m, az, dA, ay)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM != 0 {
		b = ay
		goto b
	}
	l = 1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	dB = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+76)), 0, 4))))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 32, 4)))
	cQ = m.T0[cP].(func(*base.Module, i, j, i) i)(m, aA, dB, l)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		b = l
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	dL = *D(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 28, 4)))
	cU = m.T0[cT].(func(*base.Module, i, d) i)(m, aB, dL)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		b = l
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	dM = *D(p.Add(a, base.MemoryEA(m, v(u(e+160)), 0, 8)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 28, 4)))
	cY = m.T0[cX].(func(*base.Module, i, d) i)(m, aC, dM)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		b = l
		goto b
	}
	aD = 1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	dC = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+172)), 0, 4))))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 32, 4)))
	c2 = m.T0[c1].(func(*base.Module, i, j, i) i)(m, aE, dC, aD)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		b = aD
		goto b
	}
	aF = 1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	dD = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+176)), 0, 4))))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 32, 4)))
	c6 = m.T0[c5].(func(*base.Module, i, j, i) i)(m, aG, dD, aF)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		b = aF
		goto b
	}
	aH = 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	dE = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+180)), 0, 4))))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 32, 4)))
	da = m.T0[c9].(func(*base.Module, i, j, i) i)(m, aI, dE, aH)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 0 {
		b = aH
		goto b
	}
	w = 1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	dF = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+184)), 0, 4))))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 32, 4)))
	de = m.T0[dd].(func(*base.Module, i, j, i) i)(m, aJ, dF, w)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		b = w
		goto b
	}
	dg = Fn26892(m, l0, z)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		b = w
		goto b
	}
	di = 0
	aK = s + 1
	dj = *I(p.Add(a, k[55]))
	if u(aK) < u(dj) {
		q = q + 9120
		r = r + 192
		s = aK
		goto e
	}
	goto g
f:
	at = 1
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 32, 4)))
	cA = m.T0[cz].(func(*base.Module, i, j, i) i)(m, h, 0, at)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		b = at
		goto b
	}
	au = 1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 32, 4)))
	cE = m.T0[cD].(func(*base.Module, i, j, i) i)(m, av, 0, au)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		b = au
		goto b
	}
	aw = 1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 32, 4)))
	cI = m.T0[cH].(func(*base.Module, i, j, i) i)(m, ax, 0, aw)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		b = aw
		goto b
	}
	goto c
	goto c
}
func Fn56508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, c, az, aA, Q, n, R, aB, aC, T, aD, V, W, aE, aF, aG i
	var aH, aI, X, g, aJ, Y, E, aK, aL, aM, aN, aO, e, F, w, Z i
	var aa, aP, aQ, aR, ab, ac, aS, aT, aU, aV, aW, aX, ad, aY, aZ, G i
	var K, a0, a1, a2, a3, z, a4, a5, a6, a7, a8, a9, ae, o, ba, q i
	var bb, bc, bd, af, be, bf, bg, bh, ag, bi, bj, bk, bl, bm, ah, bn i
	var bo, bp, bq, br, ai, bs, bt, bu, bv, bw, A, aj, bx, by, bz, bA i
	var bB, bC, bD, bE, ak, bF, bG, bH, bI, bJ, al, bK, bL, bM, bN, bO i
	var bP, bQ, bR, C, L, am, t, bS, an, bT, l, bU, ao, bV, bW, bX i
	var bY, bZ, ap, b0, b1, b2, b3, b4, aq, b5, f, N, x, ar, as, b6 i
	var b7, b8, at, au, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, D i
	var ck, cl, cm, cn, co, cp, av, cq, O, aw, cr, cs, ct, cu, cv, cw i
	var P, y, ax, cx, r, cy, cz, cA, s, cB, cC j
	_, _, _, _, _, _, _, _, _, _, _, _ = aB, aE, aP, aS, a8, bP, b6, b9, cc, co, cs, cv
	ay = m.G0
	c = ay - 1376
	m.G0 = c
	base.MemoryFill(m, c+1208, i(0), i(63))
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1280)), 0, 8))) = P
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1300)), 0, 1))) = b(az)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1292, 8))) = P
	aA = 1
	*B(p.Add(a, v(u(c))+1288)) = b(aA)
	base.MemoryFill(m, c+1304, i(0), i(60))
	Q = c + 80
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = y
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = n
	R = c + 92
	*I(p.Add(a, u(Q))) = R
	*J(p.Add(a, v(u(c))+72)) = y
	*I(p.Add(a, v(u(c))+612)) = n
	*J(p.Add(a, v(u(c))+604)) = y
	*I(p.Add(a, v(u(c))+76)) = R
	aB = 84
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(84), 4)))))
	T = 1
	aD = aC + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(84), 4))), u(aD))
	V = c + 624
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 4))) = n
	W = c + 636
	*I(p.Add(a, u(V))) = W
	*J(p.Add(a, v(u(c))+616)) = y
	*I(p.Add(a, v(u(c))+1156)) = n
	*J(p.Add(a, v(u(c))+1148)) = y
	*I(p.Add(a, v(u(c))+620)) = W
	aE = 628
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(628), 4)))))
	aG = aF + T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(628), 4))), u(aG))
	*I(p.Add(a, v(u(c))+1164)) = n
	*B(p.Add(a, v(u(c))+1162)) = b(n)
	*I(p.Add(a, v(u(c))+1176)) = n
	*I(p.Add(a, v(u(c))+68)) = n
	aH = Fn15245(m, l0, 256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto c
	}
	X = 0
	g = Fn59055(m, X, 100, X)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	Y = g + 16
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ax
	E = g + 24
	aK = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = aK
	*I(p.Add(a, u(Y))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = g
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4)))))
	aM = aL + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), u(aM))
j:
	*I(p.Add(a, v(u(c))+60)) = 5963
	*I(p.Add(a, v(u(c))+56)) = 507062
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	cx = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = cx
	Fn52839(m, aN, c+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = c + 72
	F = 1
	w = 0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = r
	Z = c + 624
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(F)
	*I(p.Add(a, v(u(e))+1084)) = w
	*J(p.Add(a, v(u(e))+1076)) = r
	aa = c + 636
	*I(p.Add(a, v(u(e))+548)) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 4))) = w
	*I(p.Add(a, u(Z))) = aa
	aP = 556
	aQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	aR = aQ + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(aR))
	*J(p.Add(a, u(e))) = r
	ab = c + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = r
	*I(p.Add(a, v(u(e))+540)) = w
	*J(p.Add(a, v(u(e))+532)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = w
	ac = c + 92
	*I(p.Add(a, v(u(e))+4)) = ac
	*I(p.Add(a, u(ab))) = ac
	aS = 12
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	aU = aT + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(aU))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = r
	*H(p.Add(a, v(u(e))+1088)) = h(w)
	*B(p.Add(a, v(u(e))+1090)) = b(w)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 18410592, 4)))
	aX = i(*S(p.Add(a, base.MemoryEA(m, 0, 18410603, 1))))
	if aX < aV {
		goto k
	}
	ad = 18410592
l:
	aY = Fn54207(m, l0, c+68, c+1208, c+72, ad, c+64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	G = aY
m:
	if G == 0 {
		goto n
	}
	K = 0
	*I(p.Add(a, v(u(c))+48)) = K
	*I(p.Add(a, v(u(c))+44)) = K
	*I(p.Add(a, v(u(c))+40)) = K
	a0 = *I(p.Add(a, v(u(c))+64))
	a1 = Fn54211(m, g, G, c+52, c+48, c+44, c+40, a0, c+72)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 0
	z = *I(p.Add(a, k[44]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(a3))
	a4 = base.AtomicLoad32_8u(m, z, i(28))
	if a4 != 1 {
		goto o
	}
	a5 = 0
	base.AtomicStore32_8(m, z, i(28), a5)
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Fn57688(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = a9 + 1
o:
	if a1 == 0 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = *I(p.Add(a, v(u(c))+52))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	bc = Fn56526(m, ba, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto b
	}
	af = *I(p.Add(a, u(o)))
	cy = *J(p.Add(a, u(q)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 32, 4)))
	bg = m.T0[bf].(func(*base.Module, i, j, i) i)(m, af, cy, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 8)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 32, 4)))
	bl = m.T0[bk].(func(*base.Module, i, j, i) i)(m, ag, cz, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 28, 4)))
	bq = m.T0[bp].(func(*base.Module, i, d) i)(m, ah, base.F64_convert_i32_u(i(u(bn)>>6)&1023))
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 28, 4)))
	bv = m.T0[bu].(func(*base.Module, i, d) i)(m, ai, base.F64_convert_i32_u(i(u(bs)>>10)&1023))
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	aj = *I(p.Add(a, v(u(q))+28))
	if aj != -1 {
		goto p
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 28, 4)))
	bz = m.T0[by].(func(*base.Module, i, d) i)(m, A, d(-1))
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto f
	}
b:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	C = g + bR
	L = 0
	am = *I(p.Add(a, v(u(g))+20))
	if am == L {
		l = L
		goto g
	}
	t = am
q:
	if u(C) < u(t) {
		goto h
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	if u(t+bS) < u(C) {
		goto h
	}
	l = t
g:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if C == l+bU {
		goto d
	}
	ao = C - l
	*I(p.Add(a, v(u(l))+40)) = ao
	if g == l {
		goto d
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	if ao != bV {
		goto d
	}
	Fn59057(m, g, l)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
d:
	Fn59059(m, g)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = 5991
	*I(p.Add(a, v(u(c))+32)) = 507062
	bY = *I(p.Add(a, k[44]))
	cA = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+16)) = cA
	Fn52839(m, bY, c+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(c))+52))
	if ap == 0 {
		goto e
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	Fn54131(m, b0, l0, c+48, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *I(p.Add(a, v(u(c))+52))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 20, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 50, 1))))
	if b4&2 == 0 {
		goto e
	}
	aq = *I(p.Add(a, v(u(c))+44))
	if aq == 0 {
		goto e
	}
	Fn54131(m, aq, l0, c+40, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
e:
	f = c + 72
	N = 1
	x = 0
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = s
	ar = c + 624
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = s
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(N)
	*I(p.Add(a, v(u(f))+1084)) = x
	*J(p.Add(a, v(u(f))+1076)) = s
	as = c + 636
	*I(p.Add(a, v(u(f))+548)) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 4))) = x
	*I(p.Add(a, u(ar))) = as
	b6 = 556
	b7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	b8 = b7 + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(b8))
	*J(p.Add(a, u(f))) = s
	at = c + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = s
	*I(p.Add(a, v(u(f))+540)) = x
	*J(p.Add(a, v(u(f))+532)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = x
	au = c + 92
	*I(p.Add(a, v(u(f))+4)) = au
	*I(p.Add(a, u(at))) = au
	b9 = 12
	ca = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	cb = ca + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(cb))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = s
	*H(p.Add(a, v(u(f))+1088)) = h(x)
	*B(p.Add(a, v(u(f))+1090)) = b(x)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1372, 4))) = 5480
	*I(p.Add(a, v(u(c))+1368)) = 517148
	cB = *J(p.Add(a, v(u(c))+1368))
	*J(p.Add(a, v(u(c))+8)) = cB
	cc = Fn54335(m, c+1208, 1, c+72, c+8)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn54205(m, c+1208, c+72)
	a = m.M
	cf = m.ExcPending
	if cf == 0 {
		G = ce
		goto m
	}
a:
	cu = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = Fn53157(m, c+72)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto r
	}
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
r:
	return 0
c:
	cs = Fn53157(m, c+72)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.G0 = c + 1376
	return 0
k:
	ad = aW
	goto l
n:
	Fn57561(m, c+72)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, v(u(c))+64))
	Fn54131(m, ch, l0, c+68, 1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 0
	D = *I(p.Add(a, k[44]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4))), u(cj))
	ck = base.AtomicLoad32_8u(m, D, i(28))
	if ck != 1 {
		goto s
	}
	cl = 0
	base.AtomicStore32_8(m, D, i(28), cl)
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn57688(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = 0
	cp = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = cp + 1
s:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn59059(m, g)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	O = av
t:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Fn59057(m, g, O)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if aw != 0 {
		O = aw
		goto t
	}
	goto c
f:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	bF = *I(p.Add(a, v(u(q))+24))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 28, 4)))
	bI = m.T0[bH].(func(*base.Module, i, d) i)(m, ak, base.F64_convert_i32_u(bF))
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	bK = *I(p.Add(a, v(u(q))+32))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 28, 4)))
	bN = m.T0[bM].(func(*base.Module, i, d) i)(m, al, base.F64_convert_i32_u(bK&63))
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto b
	}
	bP = Fn26892(m, l0, ae)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
p:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 28, 4)))
	bD = m.T0[bC].(func(*base.Module, i, d) i)(m, A, base.F64_convert_i32_u(aj))
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto b
	}
	goto f
i:
	l = L
	goto g
h:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn59057(m, g, t)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if an != 0 {
		t = an
		goto q
	}
	goto i
	goto i
}
func Fn56810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, c, ax, ay, az, aA, aB, K, aC, aD, aE, L, w, aF, aG, q i
	var N, O, P, Q, aH, R, aI, x, f, aJ, S, T, aK, r, U, V i
	var W, aL, aM, X, aN, aO, d, aP, aQ, aR, n, Y, Z, aa, aS, ab i
	var aT, ac, ad, aU, aV, aW, aX, aY, aZ, e, ae, a0, a1, a2, a3, a4 i
	var af, ag, ah, ai, a5, y, l, a6, a7, z, aj, ak, a8, al, a9, ba i
	var am, A, bb, bc, bd, be, bf, an, C, bg, g, bh, ao, bi, o, bj i
	var bk, ap, D, bl, bm, bn, bo, bp, aq, E, bq, br, bs, bt, bu, bv i
	var bw, bx, s, by, bz, bA, bB, bC, bD, bE, F, bF, G, ar, bG, bH i
	var bI, bJ, t, as, at, au, av, bK i
	var bL, bM j
	_ = aC
	aw = m.G0
	c = aw - 128
	m.G0 = c
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, ax+54, 0, 4, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 48, 4)))
	K = i(u(aB)>>1) & 15
	if K != 0 {
		goto f
	}
	bL = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = bL
g:
	aG = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 48, 4)))
	N = 24
	O = 65280
	P = 8
	Q = q<<(uint(N)%32) | q&O<<(uint(P)%32) | (i(u(q)>>(uint(P)%32))&O | i(u(q)>>(uint(N)%32)))
	if Q == -1 {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	R = Q
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = R
	*I(p.Add(a, v(u(c))+84)) = aH
	aI = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = 103
	*I(p.Add(a, v(u(c))+100)) = 503626
	bM = *J(p.Add(a, v(u(c))+100))
	*J(p.Add(a, u(c))) = bM
	x = 0
	f = Fn53750(m, c+84, c+24, 2, x, x, c, aI, x)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 2))))
	aK = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(S))+12))
	U = 24
	V = 65280
	W = 8
	aL = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, aK+48, r<<(uint(U)%32)|r&V<<(uint(W)%32)|(i(u(r)>>(uint(W)%32))&V|i(u(r)>>(uint(U)%32))), 4, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	X = 8
	switch (T<<(uint(X)%32)|i(u(T)>>(uint(X)%32)))&65535 + -25 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
d:
	bJ = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 48, 4)))
	as = 24
	at = 65280
	au = 8
	av = t<<(uint(as)%32) | t&at<<(uint(au)%32) | (i(u(t)>>(uint(au)%32))&at | i(u(t)>>(uint(as)%32)))
	if av != -1 {
		R = av
		goto h
	}
c:
	Fn56723(m, l0)
	a = m.M
	bK = m.ExcPending
	if bK == 0 {
		m.G0 = c + 128
		return
	}
a:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = i(512) << (uint(K) % 32) & 130048
	aC = 0
	aD = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	L = (aD | aE<<16) & 131071
	if L != 0 {
		goto l
	}
	w = 147456
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 2))) = h(w)
	aF = i(u(w) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 1))) = b(aF)
	goto g
l:
	w = L | 131072
	goto m
i:
	bE = *I(p.Add(a, v(u(f))+184))
	F = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, bE+54, 0, 4, F)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(f))+184))
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 58, 4))) = ar
	*H(p.Add(a, base.MemoryEA(m, v(u(G+62)), 0, 2))) = h(ar)
	Fn57544(m, G+58, 6, F)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, v(u(f))+184))
	Fn57541(m, bH+12, -1, 4, F)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
k:
	d = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(c))+16)) = d
	aP = *I(p.Add(a, k[48]))
	*I(p.Add(a, v(u(c))+20)) = l1
	aQ = *I(p.Add(a, v(u(l1))+20))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 48, 4)))
	*I(p.Add(a, v(u(c))+12)) = f
	n = *I(p.Add(a, v(u(f))+184))
	Y = i(u(aR)>>1) & 15
	if Y != 0 {
		goto n
	}
	Z = aP & 131071
o:
	aa = *I(p.Add(a, u(l0)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 1))))
	ab = 8
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 53, 1))))
	ac = aS<<(uint(ab)%32) | aT
	ad = n + Z - ac<<1
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+-11)), 0, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+-12)), 0, 1))))
	*I(p.Add(a, v(u(c))+44)) = d
	*I(p.Add(a, v(u(c))+40)) = d
	*I(p.Add(a, v(u(c))+32)) = n
	*I(p.Add(a, v(u(c))+36)) = aU + (n + aV<<(uint(ab)%32))
	*I(p.Add(a, v(u(c))+56)) = d
	*I(p.Add(a, v(u(c))+52)) = n + 53
	*I(p.Add(a, v(u(c))+48)) = n
	Fn56700(m, c+48, c+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(c))+36))
	aY = *I(p.Add(a, v(u(c))+44))
	Fn57541(m, aX+6, 65535, 2, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+80)) = d
	e = *I(p.Add(a, v(u(f))+184))
	*I(p.Add(a, v(u(c))+72)) = e
	*I(p.Add(a, v(u(c))+76)) = e + 45
	*I(p.Add(a, v(u(c))+68)) = d
	ae = 0
	*I(p.Add(a, v(u(c))+64)) = ae
	*I(p.Add(a, v(u(c))+60)) = e
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 1))))
	a1 = i(*B(p.Add(a, v(u(e))+45)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 1))))
	if a0|a1|a2|a3 == ae {
		goto e
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))))
	af = a4 << 8
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 50, 1))))
	ah = e + af + ag
	*I(p.Add(a, v(u(c))+64)) = ah
	ai = *I(p.Add(a, v(u(c))+36))
	a5 = *I(p.Add(a, v(u(c))+32))
	if ai != 0 {
		goto p
	}
	y = 0
q:
	if u(y) < u(af|ag) {
		goto e
	}
	l = ah
r:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	z = a6<<8 | a7
	aj = e + z
	if z != 0 {
		goto s
	}
	ak = 0
t:
	*I(p.Add(a, v(u(c))+64)) = ak
	if u(z+-1) < u(y) {
		l = aj
		goto r
	}
	Fn56704(m, c+72, c+60, c+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = d
	*I(p.Add(a, v(u(c))+92)) = d
	*I(p.Add(a, v(u(c))+84)) = e
	*I(p.Add(a, v(u(c))+88)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = d
	al = *I(p.Add(a, v(u(f))+184))
	*I(p.Add(a, v(u(c))+116)) = al
	*I(p.Add(a, v(u(c))+120)) = al + 45
	*I(p.Add(a, v(u(c))+108)) = d
	*I(p.Add(a, v(u(c))+100)) = e
	a9 = i(*B(p.Add(a, v(u(l))+3)))
	ba = i(*B(p.Add(a, v(u(l))+2)))
	*I(p.Add(a, v(u(c))+112)) = d
	am = a9 | ba<<8
	if am != 0 {
		goto u
	}
	A = 0
v:
	*I(p.Add(a, v(u(c))+104)) = A
	if A == 0 {
		goto b
	}
w:
	bb = Fn56811(m, c+84, c+100)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto b
	}
	Fn56700(m, c+116, c+100)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = i(*B(p.Add(a, v(u(l))+3)))
	bf = i(*B(p.Add(a, v(u(l))+2)))
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, v(u(c))+108)) = d
	*I(p.Add(a, v(u(c))+100)) = e
	an = be | bf<<8
	if an != 0 {
		goto x
	}
	C = 0
y:
	*I(p.Add(a, v(u(c))+104)) = C
	if C != 0 {
		goto w
	}
b:
	Fn56702(m, c+12, ac, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn56708(m, c+12)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn56705(m, c+100, c+12)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn56706(m, c+12, c+100)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = bt
	bv = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+88)) = bv
	Fn56678(m, c+84, c+12)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, v(u(c))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 184, 4)))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 54, 1))))
	bz = i(*B(p.Add(a, v(u(s))+53)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 55, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 1))))
	if by|bz|bA|bB != 0 {
		goto c
	}
	bC = *I(p.Add(a, v(u(l0))+4))
	Fn56707(m, c+12, l2, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto c
j:
	aN = *I(p.Add(a, v(u(l0))+4))
	Fn54452(m, l1, f, -1, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
n:
	Z = i(512) << (uint(Y) % 32) & 130048
	goto o
e:
	Fn56704(m, c+72, c+60, c+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = d
	g = *I(p.Add(a, v(u(f))+184))
	*I(p.Add(a, v(u(c))+116)) = g
	*I(p.Add(a, v(u(c))+120)) = g + 45
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, v(u(c))+108)) = d
	*I(p.Add(a, v(u(c))+100)) = g
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 49, 1))))
	ao = 8
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 50, 1))))
	o = g + bh<<(uint(ao)%32) + bi
	*I(p.Add(a, v(u(c))+104)) = o
	*I(p.Add(a, v(u(c))+92)) = d
	*I(p.Add(a, v(u(c))+84)) = g
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))))
	bk = i(*B(p.Add(a, v(u(o))+2)))
	*I(p.Add(a, v(u(c))+96)) = d
	ap = bj | bk<<(uint(ao)%32)
	if ap != 0 {
		goto z
	}
	D = 0
A:
	*I(p.Add(a, v(u(c))+88)) = D
	if D == 0 {
		goto b
	}
B:
	bl = Fn56811(m, c+100, c+84)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto b
	}
	Fn56700(m, c+116, c+84)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = i(*B(p.Add(a, v(u(o))+3)))
	bp = i(*B(p.Add(a, v(u(o))+2)))
	*I(p.Add(a, v(u(c))+96)) = d
	*I(p.Add(a, v(u(c))+92)) = d
	*I(p.Add(a, v(u(c))+84)) = g
	aq = bo | bp<<8
	if aq != 0 {
		goto C
	}
	E = 0
D:
	*I(p.Add(a, v(u(c))+88)) = E
	if E != 0 {
		goto B
	}
	goto b
p:
	y = ai - a5
	goto q
s:
	ak = aj
	goto t
u:
	A = e + am
	goto v
x:
	C = e + an
	goto y
z:
	D = g + ap
	goto A
C:
	E = g + aq
	goto D
}
func Fn57006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var aD u
	a := m.M
	var aE, W, b, X, Y, C, aF, D, aG, Z, aH, aa, aI, ab, aJ, E i
	var aK, t, F, aL, aM, ac, ad, aN, G, K, aO, aP, ae, aQ, af, aR i
	var ag, L, aS, N, l, aT, aU, ah, aV, ai, e, aW, aj, n, f, q i
	var ak, aX, w, aY, al, am, r, s, aZ, O, an, h, d, a0, a1, a2 i
	var a3, ao, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh i
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, o, P, ap, Q, br, bs, bt i
	var bu, bv, bw, bx, by, bz, x, bA, bB, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, y, bN, bO, bP, bQ, bR, bS, bT, bU, c, z, bV i
	var R, bW, aq, bX, ar, bY, as, bZ, b0, b1, at, b2, b3, b4, b5, b6 i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm i
	var cn, co, cp, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, cz, cA, cB, T, cC, cD, au, cE, cF, cG, g, av, aw j
	var ax, ay, az, aA, aB, A, cH, cI, aC, cJ, cK, cL, cM j
	_, _, _, _, _, _, _, _, _, _, _ = aT, bg, bw, bE, bL, bT, bW, cb, cg, ci, cu
	aE = m.G0
	W = 64
	b = aE - W
	m.G0 = b
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if X&W == 0 {
		goto p
	}
	Y = i(u(X)>>16) & 4095
	if Y != 0 {
		N = Y
		goto j
	}
	C = *I(p.Add(a, v(u(l2))+20))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 49, 1))))
	if aF&128 != 0 {
		goto q
	}
	D = -3
r:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	Z = i(u(aG)>>10) & 1023
	aH = i(*B(p.Add(a, v(u(l2))+32)))
	if aH&64 == 0 {
		goto s
	}
	aa = -1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ab = aI & 1023
	if ab == 0 {
		G = aa
		goto e
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 64, 4)))
	E = 24
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	t = aK
	F = 0
t:
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 2))))
	if aL&4095 != 0 {
		goto k
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if aM != aJ+D*E+Z*E+E {
		goto k
	}
	K = F
u:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if aO&4 == 0 {
		L = K
		goto v
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	ae = aP + K*12
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 16, 4)))
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 2))))
	if aR&4095 != 0 {
		goto w
	}
	ag = af & 32767
x:
	L = ag
v:
	if L != 0 {
		goto y
	}
	N = 0
j:
	l = l1 + N
	cw = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	cx = j(*B(p.Add(a, u(l))))
	cy = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	cz = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	cA = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	cB = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 5, 1))))
	T = cw<<32 | cx<<40 | cy<<24 | cz<<16 | cA<<8 | cB
	aT = 0
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	ah = base.I32_wrap_i64(T) & 255 * 192
	cC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aU+ah+824, i(0), 8)))))
	if v(T) < v(cC) {
		goto b
	}
	aV = *I(p.Add(a, k[56]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 226
	*I(p.Add(a, v(u(b))+56)) = 500776
	cD = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+32)) = cD
	ai = aV + ah
	e = ai + 704
	Fn52839(m, e, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+56)) = T
	aj = ai + 800
	n = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if f == n {
		h = n
		goto c
	}
	au = *J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	q = base.I32_wrap_i64(j(v(au) >> 8))
	ak = base.I32_popcnt(f)
	if 1 < u(ak) {
		goto z
	}
	w = (f + -1) & q
l:
	aY = *I(p.Add(a, u(aj)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aY+w<<2)), 0, 4)))
	if al == 0 {
		h = n
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if am == 0 {
		h = n
		goto c
	}
	r = am
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == q {
		goto B
	}
	if 1 < u(ak) {
		goto C
	}
	O = s & (f + -1)
m:
	if O != w {
		h = n
		goto c
	}
D:
	an = *I(p.Add(a, u(r)))
	if an != 0 {
		r = an
		goto A
	}
	h = n
c:
	if h == 0 {
		goto n
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if d == 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+60)) = 220
	*I(p.Add(a, v(u(b))+56)) = 500329
	cF = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = cF
	Fn52839(m, d, b+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if a1 != 4 {
		goto E
	}
	Fn58989(m, 1446336, 500329, 221)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 64
	return
g:
	if c == 0 {
		goto b
	}
	z = 0
	bV = *I(p.Add(a, k[34]))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u((z-bV)&l1)), 42, 1))))
	bW = base.B2i32(R < z)
	if R < z {
		goto F
	}
	aq = -4
G:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+aq)), 0, 1))))
	if R < z {
		goto H
	}
	ar = -5
I:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+ar)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 5257
	*I(p.Add(a, v(u(b))+48)) = 512797
	cJ = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = cJ
	as = Fn54415(m, b+56, b+16, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+44)) = 5274
	*I(p.Add(a, v(u(b))+40)) = 512797
	cK = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = cK
	Fn52839(m, c, b+8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto d
	}
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4)))))
	if b1 == 4 {
		goto o
	}
	at = i(u(bY<<8|bX) >> 3)
	b2 = Fn57007(m, 1027, l0, at, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto d
	}
	if b2 != 0 {
		goto o
	}
	Fn56964(m, 1059, l0, at, l2, c, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto d
	}
o:
	b5 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(b5))
	b6 = base.AtomicLoad32_8u(m, c, i(28))
	if b6 != 1 {
		goto J
	}
	b7 = 0
	base.AtomicStore32_8(m, c, i(28), b7)
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	cg = 0
	ch = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = ch + 1
J:
	ci = Fn56864(m, as+4)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, k[57]))
	Fn56866(m, ck+64)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 231
	*I(p.Add(a, v(u(b))+56)) = 500329
	cM = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, u(b))) = cM
	Fn52839(m, c, b)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 4)))
	*I(p.Add(a, v(u(c))+456)) = co + -1
	cp = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(cp))
	cq = base.AtomicLoad32_8u(m, c, i(28))
	if cq != 1 {
		goto b
	}
	cr = 0
	base.AtomicStore32_8(m, c, i(28), cr)
	cs = *I(p.Add(a, v(u(c))+4))
	Fn57688(m, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = 0
	cv = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = cv + 1
	goto b
h:
	bN = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(bN))
	bO = base.AtomicLoad32_8u(m, e, i(28))
	if bO != 1 {
		c = y
		goto g
	}
	bP = 0
	base.AtomicStore32_8(m, e, i(28), bP)
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto L
	}
	bT = 0
	bU = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = bU + 1
	c = y
	goto g
n:
	y = 0
	goto h
M:
	bL = 0
	bM = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = bM + 1
	y = d
	goto h
p:
	bi = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u((bi-bj)&l1)), 56, 8)))
	av = 56
	aw = 65280
	ax = 40
	ay = 16711680
	az = 24
	aA = 4278190080
	aB = 8
	A = g<<(uint(av)%64) | g&aw<<(uint(ax)%64) | (g&ay<<(uint(az)%64) | g&aA<<(uint(aB)%64)) | (j(v(g)>>(uint(aB)%64))&aA | j(v(g)>>(uint(az)%64))&ay | (j(v(g)>>(uint(ax)%64))&aw | j(v(g)>>(uint(av)%64))))
	bk = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if bk != 0 {
		goto i
	}
	bl = 0
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	bn = m.G1
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn+376)), 0, 4)))
	bp = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bm, i(440), 4))), base.Ui32(bl), base.Ui32(bo)))
	bq = 0
	o = *I(p.Add(a, k[56]))
	if bp == bq {
		goto N
	}
	P = 824
O:
	aD++
	if aD&16383 == 0 {
		base.SpinRelax()
	}
	cH = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o+P, i(0), 8)))))
	if v(cH) <= v(A) {
		goto i
	}
	ap = P + 192
	if ap == 49976 {
		goto b
	}
	P = ap
	goto O
q:
	D = -2
	goto r
e:
	K = G
	goto u
s:
	ad = 0
	aN = Fn54283(m, l2, Z+1+D, ad, ad)
	a = m.M
	G = aN
	goto e
k:
	ac = F + 1
	if ab != ac {
		t = t + 12
		F = ac
		goto t
	}
	G = aa
	goto e
w:
	ag = i(u(af) >> 16)
	goto x
y:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l3+L<<2)), 8, 4)))
	N = aS & 268435455
	goto j
a:
	return
f:
	a9 = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(ba))
	bb = base.AtomicLoad32_8u(m, e, i(28))
	if bb != 1 {
		goto P
	}
	bc = 0
	base.AtomicStore32_8(m, e, i(28), bc)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto Q
	}
	bg = 0
	bh = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = bh + 1
P:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto a
z:
	if u(q) < u(f) {
		w = q
		goto l
	}
	aX = base.I32_rem_u_s(q, f)
	w = aX
	goto l
B:
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if cE != au {
		goto D
	}
	h = r
	goto c
C:
	if u(s) < u(f) {
		O = s
		goto m
	}
	aZ = base.I32_rem_u_s(s, f)
	O = aZ
	goto m
E:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 4)))
	ao = 1
	*I(p.Add(a, v(u(d))+456)) = a3 + ao
	a4 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(a4))
	a5 = base.AtomicLoad32_8u(m, d, i(28))
	if a5 != ao {
		y = d
		goto h
	}
	a6 = 0
	base.AtomicStore32_8(m, d, i(28), a6)
	a7 = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	goto M
Q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	aC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bG, i(184), 8)))))
	if v(A) < v(aC) {
		goto S
	}
	Fn56922(m, A, l1, l2, l3, aC)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
N:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 540, 4)))
	if Q != 0 {
		goto T
	}
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(440), 4))), u(br))
	bs = base.AtomicLoad32_8u(m, o, i(468))
	if bs != 1 {
		goto b
	}
	bt = 0
	base.AtomicStore32_8(m, o, i(468), bt)
	bu = *I(p.Add(a, v(u(o))+444))
	Fn57688(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 0
	bx = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = bx + 1
	goto b
T:
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(64), 4)))))
	if 3 <= u(by+-2) {
		goto R
	}
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 8)))
	bz = 0
	x = *I(p.Add(a, k[56]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(440), 4))), u(bz))
	bA = base.AtomicLoad32_8u(m, x, i(468))
	if bA != 1 {
		goto U
	}
	bB = 0
	base.AtomicStore32_8(m, x, i(468), bB)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 444, 4)))
	Fn57688(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 0
	bF = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = bF + 1
U:
	if v(A) < v(cI) {
		goto b
	}
	goto i
S:
	bI = Fn58474(m, l1, l2, l3)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c = bI
	goto g
L:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aq = -3
	goto G
H:
	ar = -4
	goto I
d:
	ca = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cb = Fn56864(m, as+4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, cd+64)
	a = m.M
	ce = m.ExcPending
	if ce == 0 {
		{
			m.ExcTag = u(ca)
			m.ExcVals[0] = v(cL)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, c, A, ad, C, o, q, ae, af, ag, g, r, ah, s, ai, t i
	var aj, ak, al, am, D, E, F, an, G, H, K, L, w, ao, N, x i
	var y, O, ap, aq, h, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, P, f, z, aI, aJ, aK, Q, aL, aM, aN i
	var l, aO, aP, aQ, aR, aS, aT, aU, aV, R, d, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, S, ba, bb, bc, bd, be, bf i
	var bg, bh, n, bi, bj, bk, bl, bm, bn, bo, bp, T, e, bq, br, bs i
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, W, bV, bW i
	var bX, X, bY, bZ, b0, b1, b2, Y, b3, b4, b5, Z, b6, b7, aa, ab j
	var b8 j
	_, _, _, _, _, _, _, _, _, _ = ar, aJ, aS, a5, bm, bz, bH, bQ, bV, bX
	ac = m.G0
	c = ac - 48
	m.G0 = c
	bX = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(464), 8))), base.Ui64(j(1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 1))))
	if A != 1 {
		goto d
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 489, 1))))
	if ad != 1 {
		goto d
	}
	C = 1
	*B(p.Add(a, v(u(l0))+425)) = b(C)
	r = C
o:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 490, 1))))
	if ah != 1 {
		F = r
		goto e
	}
	s = r
p:
	ai = i(*B(p.Add(a, v(u(l0))+452)))
	if ai != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+264))
	if t == 0 {
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 6232, 1))))
	if aj != 1 {
		goto c
	}
	ak = i(*B(p.Add(a, v(u(t))+v(k[58]))))
	if ak != 1 {
		F = s
		goto e
	}
c:
	al = 0
	am = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	*B(p.Add(a, v(u(l0))+424)) = b(am)
	D = l0 + 428
	E = *I(p.Add(a, v(u(l0))+428))
	if s == al {
		N = E
		x = D
		goto f
	}
	K = E
	L = l0 + 424
	w = D
q:
	if K != 0 {
		y = w
		goto g
	}
	ao = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(ao)
	y = w
g:
	O = 0
	*B(p.Add(a, v(u(l0))+453)) = b(O)
	ap = *I(p.Add(a, v(u(l0))+264))
	aq = m.G0
	h = aq - 16
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 0
	X = 1000000000
	ar = Fn9115(m, O, X, h+8)
	a = m.M
	bY = *J(p.Add(a, v(u(h))+8))
	bZ = base.I64_div_u_s(bY, X)
	m.G0 = h + 16
	b0 = bZ * 1000000
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(248), 8))), v(b0))
	if ap == 0 {
		goto h
	}
	as = i(*B(p.Add(a, v(u(l0))+236)))
	if as != 0 {
		goto h
	}
	at = *I(p.Add(a, v(u(l0))+264))
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 1440, 8)))
	au = base.I32_wrap_i64(j(v(b1)>>38)) & 1
	*B(p.Add(a, v(u(l0))+236)) = b(au)
h:
	*J(p.Add(a, v(u(l0))+56)) = -1
	av = *I(p.Add(a, v(u(l0))+188))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	if aw != 0 {
		goto r
	}
	ax = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(200), 4))), u(ax))
	ay = i(*B(p.Add(a, v(u(l0))+424)))
	if ay != 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	az = *I(p.Add(a, v(u(l0))+264))
	if az == 0 {
		goto j
	}
	aA = i(*B(p.Add(a, v(u(l0))+236)))
	if aA != 1 {
		goto i
	}
j:
	Fn58893(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 599
	*I(p.Add(a, v(u(c))+40)) = 338297
	b2 = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+32)) = b2
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, aC+440, c+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, k[56]))
	Y = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aE, i(184), 8))), base.Ui64(j(1))))
	if Y&255 != 0 {
		goto s
	}
	Fn58833(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
s:
	*J(p.Add(a, v(u(l0))+48)) = Y
	aG = *I(p.Add(a, k[56]))
	Fn55791(m, aG+624, l0+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	P = 0
	*I(p.Add(a, v(u(l0))+76)) = P
	f = *I(p.Add(a, k[56]))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 536, 4)))
	*I(p.Add(a, v(u(l0))+80)) = z
	if z == P {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 76, 4))) = l0
t:
	*I(p.Add(a, v(u(f))+536)) = l0
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 540, 4)))
	if aI != 0 {
		goto u
	}
	*I(p.Add(a, v(u(f))+540)) = l0
u:
	aJ = 544
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(544), 4)))))
	Q = 1
	aL = aK + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(544), 4))), u(aL))
	aM = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(aM))
	aN = 0
	l = *I(p.Add(a, k[56]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(440), 4))), u(aN))
	aO = base.AtomicLoad32_8u(m, l, i(468))
	if aO != Q {
		goto v
	}
	aP = 0
	base.AtomicStore32_8(m, l, i(468), aP)
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 444, 4)))
	Fn57688(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = aT + 1
v:
	aU = *I(p.Add(a, k[56]))
	aV = i(*B(p.Add(a, v(u(l0))+48)))
	*I(p.Add(a, v(u(c))+44)) = 309
	*I(p.Add(a, v(u(c))+40)) = 500776
	b3 = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = b3
	R = aU + aV*192
	d = R + 704
	Fn52839(m, d, c+24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn58891(m, R+800, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto w
	}
	bK = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(bK))
	bL = base.AtomicLoad32_8u(m, d, i(28))
	if bL != 1 {
		goto b
	}
	bM = 0
	base.AtomicStore32_8(m, d, i(28), bM)
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto x
	}
	bQ = 0
	bR = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = bR + 1
b:
	bS = *I(p.Add(a, v(u(l0))+296))
	if bS != 10 {
		goto y
	}
	bT = 0
	bU = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427040, 1))))
	if bU&4 == bT {
		goto k
	}
	W = 0
	bV = 18442648
	aa = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, W, i(18442648), 8)))))
	ab = aa + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, W, i(18442648), 8))), v(ab))
	b8 = *J(p.Add(a, base.MemoryEA(m, 0, 18442656, 8)))
	if aa < b8 {
		goto k
	}
	*J(p.Add(a, k[59])) = ab
k:
	m.G0 = c + 48
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = N + 1
	y = x
	goto g
e:
	an = 1
	*B(p.Add(a, v(u(l0))+424)) = b(an)
	G = l0 + 428
	H = *I(p.Add(a, v(u(l0))+428))
	if F == 0 {
		N = H
		x = G
		goto f
	}
	K = H
	L = l0 + 424
	w = G
	goto q
d:
	o = 0
	q = *I(p.Add(a, v(u(l0))+264))
	if q == o {
		g = o
		goto l
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1442, 1))))
	if ae&24 != 0 {
		g = o
		goto l
	}
	af = *I(p.Add(a, v(u(q))+1024))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	g = base.B2i32(ag == 0)
l:
	*B(p.Add(a, v(u(l0))+425)) = b(g)
	if A == 0 {
		s = g
		goto p
	}
	r = g
	goto o
i:
	*J(p.Add(a, v(u(l0))+48)) = 0
	a8 = i(*B(p.Add(a, v(u(l0))+425)))
	if a8 != 1 {
		goto z
	}
	if l1 == 0 {
		goto m
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if a9 != 0 {
		goto n
	}
m:
	bJ = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(bJ))
	goto b
r:
	Fn58989(m, 1418921, 503479, 1377)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
w:
	aY = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aZ))
	a0 = base.AtomicLoad32_8u(m, d, i(28))
	if a0 != 1 {
		goto A
	}
	a1 = 0
	base.AtomicStore32_8(m, d, i(28), a1)
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto B
	}
	a5 = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = a6 + 1
A:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	S = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 599
	*I(p.Add(a, v(u(c))+40)) = 338297
	b5 = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = b5
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, ba+440, c+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(bc))
	bd = *I(p.Add(a, k[56]))
	Z = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, bd, i(184), 8))), base.Ui64(j(1))))
	if Z&255 != 0 {
		goto C
	}
	Fn58833(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
C:
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = Z
	bf = *I(p.Add(a, k[56]))
	Fn55791(m, bf+624, S)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 0
	n = *I(p.Add(a, k[56]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(440), 4))), u(bh))
	bi = base.AtomicLoad32_8u(m, n, i(468))
	if bi != 1 {
		goto D
	}
	bj = 0
	base.AtomicStore32_8(m, n, i(468), bj)
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 444, 4)))
	Fn57688(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 0
	bn = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = bn + 1
D:
	bo = *I(p.Add(a, k[56]))
	bp = i(*B(p.Add(a, v(u(l0))+48)))
	*I(p.Add(a, v(u(c))+44)) = 309
	*I(p.Add(a, v(u(c))+40)) = 500776
	b6 = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = b6
	T = bo + bp*192
	e = T + 704
	Fn52839(m, e, c+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn58891(m, T+800, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto E
	}
	bB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(bB))
	bC = base.AtomicLoad32_8u(m, e, i(28))
	if bC != 1 {
		goto b
	}
	bD = 0
	base.AtomicStore32_8(m, e, i(28), bD)
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto F
	}
	bH = 0
	bI = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = bI + 1
	goto b
z:
	if l1 == 0 {
		goto m
	}
	goto n
E:
	bs = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(bt))
	bu = base.AtomicLoad32_8u(m, e, i(28))
	if bu != 1 {
		goto G
	}
	bv = 0
	base.AtomicStore32_8(m, e, i(28), bv)
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto H
	}
	bz = 0
	bA = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[45])) = bA + 1
G:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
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
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn58989(m, 795324, 503479, 1460)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, af, ag, ah, f, K, c, d, ai, aj, q, ak, al, x i
	var am, an, ao, g, ap, h, aq, ar, y, as, at, au, l, L, av, z i
	var aw, ax, ay, az, aA, aB, A, aC, aD, aE, aF, aG, aH, aI, aJ, B i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, C, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, N, a8, a9, ba, bb, r, bc i
	var O, bd, P, Q, be, bf, s, bg, R, bh, T, V, bi, bj, bk, bl i
	var bm, bn, bo, bp, W, bq, br, bs, bt, bu, bv, o, bw, D, bx, by i
	var bz, n, bA, bB, bC, X, E, Y, F, G, bD, bE, Z, e, bF, t i
	var bG, bH, bI, bJ, bK, bL, w, bM, aa, bN, bO, bP, bQ, bR, bS, bT i
	var bU, bV i
	var bW, H, bX, bY, ab, ac, bZ, b0, b1, b2, b3 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aD, aG, aI, aL, aN, aP, aS, aU, aX, aZ, a1, a4, a6, bc, bg, bK
	_, _, _, _ = bN, bP, bS, bU
	ad = m.G0
	b = ad - 192
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 599
	*I(p.Add(a, v(u(b))+8)) = 338297
	bW = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = bW
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, ae+440, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = 0
	ah = *I(p.Add(a, k[56]))
	f = b + 12
	K = ah + 536
	c = ag
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if d == 0 {
		e = c
		goto c
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if 3 <= u(ai+-2) {
		goto j
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if aj != 3 {
		Z = c
		goto f
	}
	q = l0 + c*144
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 472, 4)))
	base.MemoryCopy(m, q, ak, i(140))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	x = *I(p.Add(a, v(u(l2))+4))
	if u(al-x) < 16 {
		goto k
	}
	*I(p.Add(a, v(u(l2))+4)) = x + 16
	g = x
l:
	if g != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 140, 4))) = 0
	e = c
c:
	bF = 0
	t = *I(p.Add(a, k[56]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(440), 4))), u(bF))
	bG = base.AtomicLoad32_8u(m, t, i(468))
	if bG != 1 {
		goto n
	}
	bH = 0
	base.AtomicStore32_8(m, t, i(468), bH)
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 444, 4)))
	Fn57688(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	bL = *I(p.Add(a, k[45]))
	*I(p.Add(a, k[45])) = bL + 1
n:
	if e == 0 {
		goto o
	}
	w = Fn52838(m, b+8, 3, 13035)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150376
	aa = w + 4
	bN = Fn8123(m, aa, e)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto g
	}
	bP = Fn9639(m, aa, 20998, 46)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto g
	}
	bU = Fn59015(m, w)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
o:
	m.G0 = b + 192
	return e
a:
	return 0
f:
	K = d + 80
	c = Z
	goto i
j:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	am = Fn52150(m, l2, 16)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		g = am
		goto l
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 140, 4))) = g
	*I(p.Add(a, v(u(g))+4)) = g
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 476, 4)))
	h = ap
h:
	if h == d+480 {
		goto p
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	ar = *I(p.Add(a, v(u(l2))+8))
	y = *I(p.Add(a, v(u(l2))+4))
	if u(ar-y) < 8 {
		goto q
	}
	*I(p.Add(a, v(u(l2))+4)) = y + 8
	l = y
r:
	if l == 0 {
		e = c
		goto c
	}
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = H
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = L
	*J(p.Add(a, v(u(b))+8)) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 4))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	av = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	z = Fn9646(m, b+164, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	Fn54115(m, z, b+8, b+176)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto s
	}
	a8 = i(*S(p.Add(a, v(u(b))+175)))
	if -1 < a8 {
		goto t
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ba = *I(p.Add(a, v(u(b))+172))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
t:
	bb = *I(p.Add(a, v(u(b))+8))
	r = i(*S(p.Add(a, v(u(b))+19)))
	bc = base.B2i32(r < 0)
	if r < 0 {
		goto u
	}
	O = b + 8
v:
	bd = *I(p.Add(a, v(u(b))+12))
	if r < 0 {
		goto w
	}
	P = r
x:
	Q = Fn52155(m, l2, O, P)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	*I(p.Add(a, u(l))) = Q
	if Q != 0 {
		goto y
	}
	W = 1
z:
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 187, 1))))
	if -1 < bq {
		goto A
	}
	br = *I(p.Add(a, v(u(b))+176))
	bs = *I(p.Add(a, v(u(b))+184))
	Fn9018(m, br, bs&2147483647)
	a = m.M
A:
	bt = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bt {
		goto B
	}
	bu = *I(p.Add(a, v(u(b))+8))
	bv = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
B:
	if W != 0 {
		e = c
		goto c
	}
	o = *I(p.Add(a, v(u(q))+140))
	bw = *I(p.Add(a, v(u(l2))+8))
	D = *I(p.Add(a, v(u(l2))+4))
	if u(bw-D) < 8 {
		goto C
	}
	*I(p.Add(a, v(u(l2))+4)) = D + 8
	n = D
D:
	if n != 0 {
		goto E
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4))) = 0
	e = c
	goto c
F:
	*I(p.Add(a, v(u(l))+4)) = V
	W = base.B2i32(V == 0)
	goto z
b:
	bj = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 187, 1))))
	if -1 < bk {
		goto G
	}
	bl = *I(p.Add(a, v(u(b))+176))
	bm = *I(p.Add(a, v(u(b))+184))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
G:
	bn = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bn {
		goto H
	}
	bo = *I(p.Add(a, v(u(b))+8))
	bp = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
p:
	if c != 0 {
		goto I
	}
	A = Fn52838(m, b+8, 3, 13032)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150376
	aD = Fn9639(m, f, 1376929, 40)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto J
	}
	aI = Fn59015(m, A)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
I:
	B = Fn52838(m, b+8, 3, 13033)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = 11150376
	aL = Fn9639(m, f, 1516539, 12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	ab = *J(p.Add(a, v(u(d))+48))
	if ab == 0 {
		goto K
	}
	ac = ab
L:
	aN = Fn8127(m, f, ac)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	aP = Fn9639(m, f, 21011, 33)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	aU = Fn59015(m, B)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	C = Fn52838(m, b+8, 3, 13034)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 11150376
	aX = Fn9639(m, f, 1515864, 32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	b0 = *J(p.Add(a, v(u(d))+360))
	aZ = Fn8127(m, f, b0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	a1 = Fn9639(m, f, 102479, 5)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	a6 = Fn59015(m, C)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	N = c + 1
	if N != l1 {
		Z = N
		goto f
	}
	e = l1
	goto c
q:
	as = Fn52150(m, l2, 8)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		l = as
		goto r
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ay = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 175, 1))))
	if -1 < az {
		goto M
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aB = *I(p.Add(a, v(u(b))+172))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
J:
	aF = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = Fn59015(m, A)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
d:
	aR = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = Fn59015(m, B)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
K:
	ac = base.I64_extend_i32_u(d) | 281474976710656
	goto L
e:
	a3 = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn59015(m, C)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
u:
	O = bb
	goto v
w:
	P = bd
	goto x
y:
	bf = *I(p.Add(a, v(u(b))+176))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 187, 1))))
	bg = base.B2i32(s < 0)
	if s < 0 {
		goto N
	}
	R = b + 176
O:
	bh = *I(p.Add(a, v(u(b))+180))
	if s < 0 {
		goto P
	}
	T = s
Q:
	V = Fn52155(m, l2, R, T)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	goto F
N:
	R = bf
	goto O
P:
	T = bh
	goto Q
C:
	bx = Fn52150(m, l2, 8)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		n = bx
		goto D
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = l
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(o))+4)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4))) = n
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(o))+8)) = bC + 1
	X = *I(p.Add(a, v(u(h))+4))
	if X == 0 {
		goto R
	}
	E = X
S:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if Y != 0 {
		E = Y
		goto S
	}
	h = E
	goto h
R:
	F = h
T:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if base.B2i32(F == bD) == 0 {
		F = G
		goto T
	}
	h = G
	goto h
g:
	bR = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bS = Fn59015(m, w)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
}
func Fn65770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32) int32 {
	a := m.M
	var aR, b, l, aS, s, d, Q, aT, t, R, S, T, V, n, w, x i
	var y, W, o, X, Y, aU, Z, aa, ab, f, z, aV, ac, A, ad, ae i
	var af, ag, B, aW, ah, C, aX, aY, aZ, e, a0, ai, a1, aj, a2, a3 i
	var a4, ak, a5, a6, a7, a8, a9, ba, bb, al, bc, bd, be, bf, am, q i
	var bg, bh, bi, D, bj, bk, an, bl, bm, bn, ao, bo, ap, bp, bq, aq i
	var ar, as, at, br, au, av, aw, ax, ay, az, aA, E, F, aB, G, bs i
	var aC, aD, H, aE, K, aF, aG, L, aH, g, h, r, aI, bt, aJ, aK i
	var bu, N, aL, O, bv, aM, aN, aO, bw, bx, by, bz, aP, P, bA, bB i
	var aQ, bC, bD, bE, bF, bG, c i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP j
	aR = m.G0
	b = aR - 192
	m.G0 = b
	if l5 == 0 {
		goto o
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	if l == 0 {
		goto d
	}
	if v(l7) < 131072 {
		goto e
	}
	if l7 == -1 {
		goto e
	}
	if v(l7) < v(base.I64_extend_i32_u(l)*6) {
		goto e
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4900, 4)))
	if aS != 0 {
		goto d
	}
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 60, 4)))
	if s == 3 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 272, 4)))
	Q = *I(p.Add(a, v(u(l5))+172))
	if Q != 0 {
		goto f
	}
	if l7 == -1 {
		goto g
	}
	bH = j(*U(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 14723248, 4))))
	if v(l7) <= v(bH) {
		goto g
	}
	if s == 1 {
		goto h
	}
i:
	base.MemoryCopy(m, b+8, l6, i(180))
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(l5+256)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = bJ
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(l5+264)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bK
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l5+272)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = bg
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	bL = *J(p.Add(a, v(u(l5))+248))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = bL
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4904, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = bi
	*I(p.Add(a, v(u(b))+12)) = bh
	D = Fn65771(m, l0, b+8, l7, 0, 1, l8)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	if 4294967176 < u(D) {
		c = D
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 4))) = bk
	an = *I(p.Add(a, v(u(l5))+272))
	if an != 1 {
		goto p
	}
	bl = *I(p.Add(a, v(u(l5))+256))
	bm = *I(p.Add(a, v(u(l5))+156))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2252, 4)))
	ax = l0 + 2160
	ay = bm
	az = 0
	aA = bn
	E = i(1) << (uint(bl) % 32)
q:
	F = ay
	aB = E
	G = aA
r:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = i(u(bs) >> 8)
	aC = 4
	aD = aB + -1
	if aD != 0 {
		F = F + aC
		aB = aD
		G = G + aC
		goto r
	}
	g = ax
	h = az
	r = E
j:
	aI = *I(p.Add(a, v(u(l0))+220))
	if aI == 1 {
		goto b
	}
	if 2 < u(aI+-3) {
		goto s
	}
	bt = *I(p.Add(a, v(u(l0))+332))
	if bt == 1 {
		goto b
	}
s:
	aJ = *I(p.Add(a, v(u(l5))+164))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2260, 4)))
	bu = *I(p.Add(a, v(u(l5))+272))
	if u(bu+-3) < 4294967294 {
		goto t
	}
	if h == 0 {
		goto b
	}
	N = aJ
	aL = h
	O = aK
u:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = i(u(bv) >> 8)
	aM = 4
	aN = aL + -1
	if aN != 0 {
		N = N + aM
		aL = aN
		O = O + aM
		goto u
	}
b:
	bw = *I(p.Add(a, v(u(l5))+272))
	if u(bw+-6) < 4294967293 {
		goto k
	}
	bx = *I(p.Add(a, v(u(l5))+v(k[60])))
	if bx != 1 {
		goto k
	}
	if r == 0 {
		goto v
	}
	by = *I(p.Add(a, v(u(l0))+2200))
	bz = *I(p.Add(a, v(u(l5))+104))
	base.MemoryCopy(m, by, bz, r)
v:
	bM = *J(p.Add(a, v(u(l5))+144))
	*J(p.Add(a, v(u(l0))+2240)) = bM
k:
	aP = *I(p.Add(a, v(u(l0))+2192))
	if aP != 0 {
		goto w
	}
	P = 0
x:
	if P == 0 {
		goto y
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2256, 4)))
	base.MemoryFill(m, bA, i(0), P)
y:
	bB = *I(p.Add(a, v(u(l0))+576))
	aQ = *I(p.Add(a, v(u(l0))+572))
	if u(aQ) <= u(bB) {
		goto z
	}
	*I(p.Add(a, v(u(l0))+576)) = aQ
z:
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(l5+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bN
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l5+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(l5+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = bP
	bC = *I(p.Add(a, v(u(l5))+92))
	*I(p.Add(a, v(u(l0))+2188)) = bC
	bD = *I(p.Add(a, v(u(l5))+88))
	*I(p.Add(a, v(u(l0))+2184)) = bD
	bE = *I(p.Add(a, v(u(l5))+v(k[61])))
	*I(p.Add(a, v(u(l0))+552)) = bE
	bF = *I(p.Add(a, v(u(l5))+4))
	*I(p.Add(a, v(u(l0))+556)) = bF
	bG = *I(p.Add(a, v(u(l0))+2152))
	base.MemoryCopy(m, bG, l5+288, i(4596))
	c = D
a:
	m.G0 = b + 192
	return c
l:
	if 4294967176 < u(q) {
		c = q
		goto a
	}
	*I(p.Add(a, v(u(l0))+556)) = am
	*I(p.Add(a, v(u(l0))+552)) = q
	c = 0
	goto a
o:
	al = Fn65771(m, l0, l6, l7, l2, 0, l8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if 4294967177 <= u(al) {
		c = al
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2152, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2384, 4)))
	bf = Fn65772(m, bd, l0+2160, l0+808, l0+560, l0+192, l1, l2, l3, l4, 0, be)
	a = m.M
	am = l2
	q = bf
	goto l
d:
	ak = Fn65771(m, l0, l6, l7, l, 0, l8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	if 4294967177 <= u(ak) {
		c = ak
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2152, 4)))
	a7 = *I(p.Add(a, u(l5)))
	a8 = *I(p.Add(a, v(u(l5))+4))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2384, 4)))
	bb = Fn65772(m, a6, l0+2160, l0+808, l0+560, l0+192, a7, a8, a9, l4, 0, ba)
	a = m.M
	am = l
	q = bb
	goto l
f:
	base.MemoryCopy(m, b+8, l6, i(180))
	t = *I(p.Add(a, v(u(l5))+256))
	R = t + -2
	S = 6
	if u(S) < u(R) {
		goto A
	}
	T = S
B:
	if u(d+-3) < 3 {
		goto C
	}
	V = t
D:
	if Q != 0 {
		goto E
	}
	n = t
F:
	w = *I(p.Add(a, v(u(l5))+252))
	x = *I(p.Add(a, v(u(l5))+248))
	if 536870912 < v(l7) {
		goto G
	}
	if v(l7) < 64 {
		goto H
	}
	y = 32 - base.I32_clz(base.I32_wrap_i64(l7)+-1)
I:
	if u(x) < u(y) {
		goto J
	}
	W = y
K:
	o = W
L:
	X = o + 1
	if u(n) < u(X) {
		goto M
	}
	Y = X
N:
	aU = base.B2i32(5 < u(d))
	if 5 < u(d) {
		goto O
	}
	Z = 0
P:
	if u(o) < u(w-aU) {
		goto Q
	}
	aa = w
R:
	ab = aa
	f = Y
S:
	bI = *J(p.Add(a, v(u(l5))+264))
	z = *I(p.Add(a, v(u(l5))+260))
	if u(d+-6) < 4294967293 {
		B = f
		goto m
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	if 1 < u(aV) {
		B = f
		goto m
	}
	ac = 4
	if u(ac) < u(z) {
		goto T
	}
	A = ac
U:
	ad = 6
	if u(A) < u(ad) {
		goto V
	}
	ae = ad
W:
	af = ae | 24
	if u(f) < u(af) {
		goto X
	}
	ag = af
Y:
	B = ag
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = d
	*J(p.Add(a, v(u(b))+28)) = bI
	*I(p.Add(a, v(u(b))+24)) = z
	*I(p.Add(a, v(u(b))+20)) = B
	*I(p.Add(a, v(u(b))+16)) = ab
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4904, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = aW
	ah = 0
	C = Fn65771(m, l0, b+8, l7, ah, ah, l8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if 4294967176 < u(C) {
		c = C
		goto a
	}
	aY = *I(p.Add(a, v(u(l5))+64))
	aZ = *I(p.Add(a, v(u(l5))+68))
	e = aY - aZ
	a0 = *I(p.Add(a, v(u(l5))+76))
	if e == a0 {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2340, 4))) = l5 + 64
	ai = *I(p.Add(a, v(u(l0))+2172))
	if u(e) <= u(ai) {
		aj = ai
		goto aa
	}
	*I(p.Add(a, v(u(l0))+2176)) = e
	*I(p.Add(a, v(u(l0))+2172)) = e
	a1 = *I(p.Add(a, v(u(l0))+2164))
	*I(p.Add(a, v(u(l0))+2160)) = a1 + e
	aj = e
aa:
	*I(p.Add(a, v(u(l0))+2184)) = aj
Z:
	a2 = *I(p.Add(a, v(u(l5))+v(k[61])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 4))) = a2
	a3 = *I(p.Add(a, v(u(l5))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4))) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2152, 4)))
	base.MemoryCopy(m, a4, l5+288, i(4596))
	c = C
	goto a
h:
	aT = *I(p.Add(a, v(u(l6))+48))
	if aT != 0 {
		goto i
	}
	goto f
g:
	if s == 2 {
		goto i
	}
	goto h
A:
	T = R
	goto B
C:
	V = T
	goto D
E:
	n = V
	goto F
G:
	if l7 == -1 {
		ab = w
		f = n
		goto S
	}
	o = x
	goto L
H:
	y = 6
	goto I
J:
	W = x
	goto K
M:
	Y = n
	goto N
O:
	Z = -1
	goto P
Q:
	aa = o - Z
	goto R
T:
	A = z
	goto U
V:
	ae = A
	goto W
X:
	ag = f
	goto Y
c:
	return 0
n:
	aH = i(4) << (uint(aF) % 32)
	if aH == 0 {
		g = H
		h = K
		r = L
		goto j
	}
	base.MemoryCopy(m, aG, aE, aH)
	g = H
	h = K
	r = L
	goto j
p:
	ao = an + -3
	if 2 < u(ao) {
		goto ab
	}
	bo = *I(p.Add(a, v(u(l5))+v(k[60])))
	if bo == 1 {
		ap = *I(p.Add(a, v(u(l5))+256))
		bp = *I(p.Add(a, v(u(l5))+156))
		bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2252, 4)))
		H = l0 + 2160
		aE = bp
		K = 0
		aF = ap
		aG = bq
		L = i(1) << (uint(ap) % 32)
		goto n
	}
ab:
	aq = l0 + 2160
	ar = 1
	as = *I(p.Add(a, v(u(l5))+256))
	at = ar << (uint(as) % 32)
	br = *I(p.Add(a, v(u(l5))+252))
	au = ar << (uint(br) % 32)
	av = *I(p.Add(a, v(u(l5))+156))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2252, 4)))
	if u(ao) < 4294967294 {
		H = aq
		aE = av
		K = au
		aF = as
		aG = aw
		L = at
		goto n
	}
	ax = aq
	ay = av
	az = au
	aA = aw
	E = at
	goto q
t:
	aO = h << 2
	if aO == 0 {
		goto b
	}
	base.MemoryCopy(m, aK, aJ, aO)
	goto b
w:
	P = i(4) << (uint(aP) % 32)
	goto x
}
