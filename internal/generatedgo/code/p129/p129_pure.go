package p129

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p128"
	"sync/atomic"
	p "unsafe"
)

func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, a5, a6, ak, L, a7, a8, a9, al, am, ba, bb, bc, an, ao, bd i
	var w, N, be, bf, bg, ap, bh, bi, bj, bk, bl, aq, bm, bn, ar, bo i
	var bp, bq, br, O, as, bs, x, at, bt, bu, bv, bw, P, bx, by, bz i
	var bA, j, bB, l, bC, h, bD, e, bE, f, bF, g, bG, au, bH, b i
	var bI, bJ, Q, q, R, bK, av, bL, bM, S, bN, bO, T, bP, bQ, bR i
	var bS, aw, bT, bU, bV, bW, o, bX, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc, y, cd, ce, C, U, z, cf, ax, ay i
	var az, D, r, V, W, aA, cg, X, ch, ci, cj, aB, aC, ck, cl, cm i
	var Y, Z, cn, co, cp, cq, aD, cr, cs, ct, cu, cv, n, aE, cw, aF i
	var aG, aH, cx, cy, cz, cA, aI, cB, cC, cD, cE, aa, cF, cG, cH, cI i
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aJ, aK, cW i
	var cX, cY, cZ, ab, aL, A, ac, c0, c1, c2, c3, aM, c4, c5, c6, c7 i
	var ad, c8, c9, aN, aO, da, db, dc, dd, de, df, dg, dh, aP, di, dj i
	var dk, dl, aQ, ae, E, dm, F, aR, aS, G, aT, aU, dn, aV, do, aW i
	var H, af, s, t, dp, dq, ag, dr, k, c, d, ds, aX, J, aY, dt i
	var aZ, du, ah, a0, a1, a2, ai, aj, dv, dw, a3, K i
	_ = cg
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if 1 <= a4 {
		goto x
	}
	ak = 0
y:
	if ak == 0 {
		goto z
	}
	L = 1
	a7 = *I(p.Add(a, v(u(l2))+4))
	if a7 != L {
		goto A
	}
	a8 = *I(p.Add(a, u(l2)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	if a9 == L {
		al = L
		goto B
	}
A:
	al = 0
B:
	if al == 0 {
		goto C
	}
z:
	am = 1
	ba = *I(p.Add(a, v(u(l2))+4))
	if ba != am {
		goto D
	}
	bb = *I(p.Add(a, u(l2)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if bc == 2 {
		an = am
		goto E
	}
D:
	an = 0
E:
	if an == 0 {
		goto F
	}
	if l0 != 0 {
		w = l0
		goto G
	}
	ao = Fn1365(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ao == 0 {
		goto j
	}
	w = ao
G:
	N = 0
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if be <= 0 {
		ap = N
		goto H
	}
	bf = *I(p.Add(a, u(l1)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+0)), 0, 4)))
	ap = i(u(bg)>>(uint(N)%32)) & 1
H:
	bh = Fn1373(m, w, ap)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto I
	}
	return w
e:
	return K
f:
	if l3 == 0 {
		goto k
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if aY == 0 {
		goto J
	}
	*I(p.Add(a, v(u(l3))+36)) = aY + -1
K:
	K = J
	goto e
b:
	if c == l0 {
		goto L
	}
	Fn1360(m, c)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
L:
	aX = 0
	if d != 0 {
		K = aX
		goto e
	}
	J = aX
	goto f
j:
	c = 0
	d = 1
	goto b
C:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if bn == 0 {
		goto M
	}
	ar = 0
	bo = *I(p.Add(a, v(u(l1))+4))
	if bo != 1 {
		O = ar
		goto l
	}
	bp = *I(p.Add(a, u(l1)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	if bq != 1 {
		O = ar
		goto l
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	O = base.B2i32(br == 0)
l:
	if O == 0 {
		goto N
	}
M:
	if l0 != 0 {
		x = l0
		goto O
	}
	as = Fn1365(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if as == 0 {
		goto j
	}
	x = as
O:
	at = 0
	bt = *I(p.Add(a, v(u(l1))+4))
	if bt != 1 {
		P = at
		goto m
	}
	bu = *I(p.Add(a, u(l1)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if bv != 1 {
		P = at
		goto m
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = base.B2i32(bw == 0)
m:
	bx = Fn1373(m, x, P)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto P
	}
	return x
x:
	a5 = *I(p.Add(a, u(l2)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	ak = a6 & 1
	goto y
F:
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 522206, 43, 66763)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aq = 0
	Fn2574(m, 3, 112, aq, aq)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		return 0
	}
a:
	return 0
I:
	if w == l0 {
		K = N
		goto e
	}
	Fn1363(m, w)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	return 0
N:
	Fn1421(m, l3)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	j = Fn1423(m, l3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	l = Fn1423(m, l3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	h = Fn1423(m, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	e = Fn1423(m, l3)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = Fn1423(m, l3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	g = Fn1423(m, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if g != 0 {
		goto Q
	}
	J = 0
	goto f
P:
	if x == l0 {
		K = 0
		goto e
	}
	Fn1363(m, x)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	return 0
Q:
	if l0 != 0 {
		b = l0
		goto n
	}
	au = Fn1365(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if au != 0 {
		b = au
		goto n
	}
	k = 0
c:
	c = k
	d = 0
	goto b
n:
	bI = Fn1440(m, j, l1, l2, l3)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		k = b
		goto c
	}
	Q = 0
R:
	q = Q + 1
	R = 0
	if q < R {
		S = R
		goto o
	}
	bK = *I(p.Add(a, v(u(l2))+4))
	av = i(u(q) >> 5)
	if bK <= av {
		S = R
		goto o
	}
	bL = *I(p.Add(a, u(l2)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL+av<<2)), 0, 4)))
	S = i(u(bM)>>(uint(q)%32)) & 1
o:
	if S == 0 {
		Q = q
		goto R
	}
	switch Q + 0 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	cb = Fn1369(m, h, l2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		k = b
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = 0
	y = 2
U:
	if 21 < u(y) {
		goto V
	}
	cd = Fn1373(m, g, y)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		k = b
		goto c
	}
p:
	n = 0
	aE = Fn2130(m, g, h, l3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if aE < -1 {
		c = b
		d = n
		goto b
	}
	aF = 113
	aG = 214
	switch aE + 1 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
		s = aF
		t = aG
	}
d:
	Fn2571(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn2573(m, 522206, t, 66763)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ag = 0
	Fn2574(m, 3, s, ag, ag)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	c = b
	d = ag
	goto b
h:
	dk = Fn1448(m, f, b, l2, l3)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk == 0 {
		k = b
		goto c
	}
	if f == 0 {
		goto Z
	}
	if j != 0 {
		goto aa
	}
Z:
	if f != 0 {
		goto ab
	}
	aQ = base.B2i32(j != 0)
ac:
	af = aQ
q:
	if af == 0 {
		J = b
		goto f
	}
	s = 111
	t = 352
	goto d
T:
	aw = 0
	bT = Fn1449(m, e, j, l2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		c = b
		d = aw
		goto b
	}
	bV = Fn1477(m, h, l2, 3)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		c = b
		d = aw
		goto b
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = o
	bX = Fn1665(m, l, e, h, l2, l3)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		c = b
		d = o
		goto b
	}
	bZ = Fn1448(m, g, l, l2, l3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		c = b
		d = o
		goto b
	}
	b1 = Fn1447(m, e, e, g, l2, l3)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		c = b
		d = o
		goto b
	}
	b3 = Fn1486(m, e, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		c = b
		d = o
		goto b
	}
	b5 = Fn1447(m, f, j, l, l2, l3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		c = b
		d = o
		goto b
	}
	b7 = Fn1447(m, f, f, e, l2, l3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		c = b
		d = o
		goto b
	}
	b9 = Fn1369(m, b, f)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		c = b
		d = o
		goto b
	}
	goto h
S:
	bN = Fn1477(m, h, l2, 2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		k = b
		goto c
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = T
	bP = Fn1485(m, h, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		c = b
		d = T
		goto b
	}
	bR = Fn1665(m, b, j, h, l2, l3)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto h
	}
	c = b
	d = T
	goto b
ad:
	di = Fn1369(m, b, f)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di == 0 {
		c = b
		d = n
		goto b
	}
	goto h
r:
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = aP
	J = b
	goto f
X:
	s = 112
	t = 203
	goto d
W:
	cx = Fn1477(m, h, h, q)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		c = b
		d = n
		goto b
	}
	cz = Fn1665(m, g, g, h, l2, l3)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		c = b
		d = n
		goto b
	}
	aI = 0
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if cB != 1 {
		aa = aI
		goto s
	}
	cC = *I(p.Add(a, u(g)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	if cD != 1 {
		aa = aI
		goto s
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aa = base.B2i32(cE == 0)
s:
	if aa == 0 {
		goto ae
	}
	s = 112
	t = 229
	goto d
V:
	C = 0
	U = *I(p.Add(a, v(u(l2))+4))
	z = U + -1
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if cf&4 == C {
		goto af
	}
	ax = *I(p.Add(a, v(u(l2))+8))
	ay = 0
	if ay < ax {
		goto ag
	}
	az = ay
ah:
	D = 0
	r = D
	V = D
	W = D
	aA = D
ai:
	if az == r {
		goto aj
	}
	cg = base.B2i32(z == r)
	if z == r {
		goto ak
	}
	X = aA
al:
	ch = *I(p.Add(a, u(l2)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch+V)), 0, 4)))
	cj = Fn1357(m, ci)
	a = m.M
	if z == r {
		goto am
	}
	aB = 0
an:
	r = r + 1
	V = V + 4
	W = (X^-1)&32 + W + aB
	aA = X
	goto ai
i:
	Z = 0
	cn = Fn1677(m, g, Y, Z, Z, Z, l3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		c = b
		d = C
		goto b
	}
	cp = Fn1388(m, g, l2)
	a = m.M
	if cp < 0 {
		goto ao
	}
	cq = *I(p.Add(a, v(u(l2))+12))
	if cq != 0 {
		goto ap
	}
	aD = 418
aq:
	cr = m.T0[aD].(func(*base.Module, i, i, i) i)(m, g, g, l2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		c = b
		d = C
		goto b
	}
ao:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if base.B2i32(ct == 0) == 0 {
		goto p
	}
	cu = Fn1373(m, g, y)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		c = b
		d = C
		goto b
	}
	goto p
af:
	if U != 0 {
		goto ar
	}
	Y = 0
	goto i
ag:
	az = ax
	goto ah
aj:
	if U != 0 {
		goto as
	}
	aC = 0
at:
	Y = aC
	goto i
ak:
	X = -1
	goto al
am:
	aB = cj
	goto an
as:
	aC = W
	goto at
ar:
	ck = *I(p.Add(a, u(l2)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck+z<<2)), 0, 4)))
	cm = Fn1357(m, cl)
	a = m.M
	Y = cm + z<<5
	goto i
ap:
	aD = 419
	goto aq
Y:
	aH = y + 1
	if aH != 82 {
		y = aH
		goto U
	}
	s = aF
	t = aG
	goto d
ae:
	cF = Fn1474(m, e, h)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		c = b
		d = n
		goto b
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if base.B2i32(cH == 0) == 0 {
		goto au
	}
	cI = Fn1440(m, e, j, l2, l3)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		c = b
		d = n
		goto b
	}
	cK = *I(p.Add(a, v(u(e))+4))
	if cK == 0 {
		goto r
	}
	cL = Fn1373(m, f, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		c = b
		d = n
		goto b
	}
av:
	cQ = Fn1448(m, l, f, l2, l3)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		c = b
		d = n
		goto b
	}
	cS = Fn1447(m, l, l, j, l2, l3)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 0 {
		c = b
		d = n
		goto b
	}
	cU = Fn1447(m, f, f, j, l2, l3)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU == 0 {
		c = b
		d = n
		goto b
	}
	aJ = q
aw:
	aK = 0
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if cW != 1 {
		ab = aK
		goto t
	}
	cX = *I(p.Add(a, u(l)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4)))
	if cY != 1 {
		ab = aK
		goto t
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	ab = base.B2i32(cZ == 0)
t:
	if ab != 0 {
		goto ad
	}
	aL = aJ + -1
	A = 0
	ac = aL
ax:
	if aL != A {
		goto ay
	}
	s = 111
	t = 321
	goto d
au:
	cN = Fn1665(m, f, j, e, l2, l3)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		c = b
		d = n
		goto b
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if cP == 0 {
		goto r
	}
	goto av
az:
	c8 = Fn1369(m, e, g)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 == 0 {
		k = b
		goto c
	}
	aN = ac
aA:
	aO = aN + -1
	if aO < 1 {
		goto aB
	}
	da = Fn1448(m, e, e, l2, l3)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		k = b
		goto c
	}
	aN = aO
	goto aA
ay:
	if A != 0 {
		goto aC
	}
	c0 = Fn1448(m, e, l, l2, l3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		k = b
		goto c
	}
aD:
	aM = 0
	c4 = *I(p.Add(a, v(u(e))+4))
	if c4 != 1 {
		ad = aM
		goto u
	}
	c5 = *I(p.Add(a, u(e)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	if c6 != 1 {
		ad = aM
		goto u
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ad = base.B2i32(c7 == 0)
u:
	if ad != 0 {
		goto az
	}
	A = A + 1
	ac = ac + -1
	goto ax
aC:
	c2 = Fn1447(m, e, e, e, l2, l3)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		k = b
		goto c
	}
	goto aD
aB:
	dc = Fn1447(m, g, e, e, l2, l3)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 0 {
		k = b
		goto c
	}
	de = Fn1447(m, f, f, e, l2, l3)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		k = b
		goto c
	}
	dg = Fn1447(m, l, l, g, l2, l3)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		k = b
		goto c
	}
	aJ = A + 1
	goto aw
aa:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if ae != 0 {
		goto aE
	}
	E = 1
aF:
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if ae != dm {
		H = E
		goto g
	}
	F = *I(p.Add(a, v(u(f))+4))
	aR = *I(p.Add(a, v(u(j))+4))
	if aR < F {
		H = E
		goto g
	}
	if ae != 0 {
		goto aG
	}
	aS = -1
aH:
	if F < aR {
		goto v
	}
	G = F<<2 + -4
	aT = F + 1
aI:
	aU = aT + -1
	if 1 <= aU {
		goto aJ
	}
	af = 0
	goto q
ab:
	aQ = -1
	goto ac
aE:
	E = -1
	goto aF
g:
	af = H
	goto q
aG:
	aS = 1
	goto aH
v:
	H = aS
	goto g
aJ:
	dn = *I(p.Add(a, u(f)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(dn+G)), 0, 4)))
	do = *I(p.Add(a, u(j)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(do+G)), 0, 4)))
	if u(aW) < u(aV) {
		H = E
		goto g
	}
	if u(aW) <= u(aV) {
		G = G + -4
		aT = aU
		goto aI
	}
	goto v
k:
	goto K
J:
	dt = *I(p.Add(a, v(u(l3))+24))
	aZ = dt + -1
	*I(p.Add(a, v(u(l3))+24)) = aZ
	du = *I(p.Add(a, v(u(l3))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(du+aZ<<2)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l3))+32))
	if u(a0) <= u(ah) {
		goto w
	}
	a1 = *I(p.Add(a, v(u(l3))+12))
	a2 = ah - a0
	*I(p.Add(a, v(u(l3))+12)) = a1 + a2
	ai = a2
	aj = (a1 + -1) & 15
aK:
	if ai == 0 {
		goto w
	}
	if aj != 0 {
		goto aL
	}
	dv = *I(p.Add(a, v(u(l3))+4))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = dw
	a3 = 15
aM:
	ai = ai + 1
	aj = a3
	goto aK
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = ah
	goto k
aL:
	a3 = aj + -1
	goto aM
}
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, b0, c, b1, A, az, aA, C, s, D, b2, aB, aC, g, aD, aE i
	var aF, b3, aG, E, aH, aI, b4, aJ, F, aK, aL, t, P, aM, aN, h i
	var Q, aO, aP, k, l, R, aQ, aR, w, S, aS, aT, aU, n, o, T i
	var aV, aW, aX, aY, x, U, aZ, a0, V, W, q, X, a1, a2, d, b5 i
	var e, G, a3, a4, a5, H, a6, Y, a7, a8, b6, a9, I, ba, bb, b7 i
	var bc, K, bd, be, ao, b8, r, Z, bf, b9, f, ap, y, z, aa, aq i
	var ar, ca, L, ab, cb, cc, cd, ce, cf, bg, cg, ch i
	var bh, bi, bj, N, ac, ci, cj, bk, ck, bl, ad, bm, bn, bo, bp, cl j
	var bq, br, bs, cm, bt, cn, co, cp, cq, bu, cr, cs, ct, cu, bv, cv j
	var cw, cx, bw, cy, cz, cA, cB, bx, cC, cD, cE, by, cF, cG, cH, cI j
	var cJ, cK, cL, bz, cM, cN, cO, cP, bA, cQ, cR, cS, bB, cT, cU, cV j
	var cW, cX, cY, cZ, bC, c0, c1, c2, c3, bD, c4, c5, c6, bE, c7, c8 j
	var c9, ae, O, af, ag, as, da, ah, bF, db, bG, at, bH, bI, au, dc j
	var bJ, ai, dd, bK, bL, av, de, aw, bM, df, ax, dg, bN, bO, dh, di j
	var dj, dk, dl, bP, dm, dn, do, bQ, bR, dp, bS, bT, bU, dq, bV, dr j
	var bW, aj, ak, ds, dt, du, al, am, bX, ay, dv, bY, bZ j
	_, _ = ck, dr
	an = 0
	bh = 0
	b0 = m.G0
	c = b0 - 448
	m.G0 = c
	b1 = m.G0
	A = b1 - 16
	m.G0 = A
	az = an
	aA = an
	bi = bh
	bj = bh
	C = an
d:
	if C == 8 {
		goto e
	}
	s = az
	D = aA
	N = bi
	ac = bj
f:
	if 55 < u(D) {
		goto b
	}
	if 55 < u(s) {
		goto b
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 1))))
	if s == 55 {
		goto g
	}
	aB = -1
h:
	Fn9606(m, A, base.I64_extend_i32_u(b2&aB)&255, 0, D)
	a = m.M
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	cj = *J(p.Add(a, u(A)))
	s = s + 1
	D = D + 8
	N = cj | N
	ac = ci | ac
	goto f
i:
	base.MemoryCopy(m, c+320, i(9473776), i(64))
	base.MemoryFill(m, c+256, i(0), i(64))
	base.MemoryCopy(m, c+192, c+384, i(64))
	base.MemoryCopy(m, c+128, i(9473776), i(64))
	ad = 0
	g = 447
j:
	if g < 0 {
		goto k
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+i(u(g)>>3))), 0, 1))))
	if g == 447 {
		goto l
	}
	aE = aD
m:
	if u(g) < 8 {
		goto n
	}
	aF = aE
o:
	bm = 0 - base.I64_extend_i32_u(i(u(aF&255)>>(uint(g&7)%32))&1)
	bn = ad ^ bm
	b3 = m.G0
	aG = b3 - 16
	E = 0
p:
	if E == 64 {
		goto q
	}
	aH = c + 192 + E
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	aI = c + 320 + E
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 8))) = bn
	cl = *J(p.Add(a, v(u(aG))+8))
	bq = cl & (bo ^ bp)
	*J(p.Add(a, u(aH))) = bo ^ bq
	*J(p.Add(a, u(aI))) = bq ^ bp
	E = E + 8
	goto p
e:
	m.G0 = A + 16
	goto i
b:
	aC = C << 3
	if C == 7 {
		goto r
	}
	bk = N & 72057594037927935
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+384+aC)), 0, 8))) = bk
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 9451504, 8)))
	bl = 56
	az = s
	aA = D + -56
	bi = j(v(N)>>(uint(bl)%64)) | ac<<8
	bj = j(v(ac) >> (uint(bl) % 64))
	C = C + 1
	goto d
g:
	aB = -1
	goto h
r:
	bk = N
	goto s
k:
	b6 = m.G0
	a9 = b6 - 16
	I = 0
t:
	if I == 64 {
		goto u
	}
	ba = c + 192 + I
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 8)))
	bb = c + 320 + I
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 8))) = ad
	dp = *J(p.Add(a, v(u(a9))+8))
	bS = dp & (bQ ^ bR)
	*J(p.Add(a, u(ba))) = bQ ^ bS
	*J(p.Add(a, u(bb))) = bS ^ bR
	I = I + 8
	goto t
l:
	aE = -1
	goto m
n:
	aF = aD & 252
	goto o
q:
	b4 = m.G0
	aJ = b4 - 16
	F = 0
v:
	if F != 64 {
		aK = c + 128 + F
		br = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
		aL = c + 256 + F
		bs = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 8))) = bn
		cm = *J(p.Add(a, v(u(aJ))+8))
		bt = cm & (br ^ bs)
		*J(p.Add(a, u(aK))) = br ^ bt
		*J(p.Add(a, u(aL))) = bt ^ bs
		F = F + 8
		goto v
	}
	t = 0
w:
	if t != 64 {
		cn = *J(p.Add(a, base.MemoryEA(m, v(u(c+256+t)), 0, 8)))
		co = *J(p.Add(a, base.MemoryEA(m, v(u(c+320+t)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+64+t)), 0, 8))) = cn + co
		t = t + 8
		goto w
	}
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	bu = j(v(cq) >> 56)
	*J(p.Add(a, v(u(c))+96)) = cp + bu
	P = 0
x:
	if P != -56 {
		aM = c + 64 + P
		aN = aM + 56
		cr = j(*B(p.Add(a, base.MemoryEA(m, v(u(aM+55)), 0, 1))))
		cs = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
		*J(p.Add(a, u(aN))) = cr + cs&72057594037927935
		P = P + -8
		goto x
	}
	ct = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+64)) = ct&72057594037927935 + bu
	h = 0
y:
	if h == 64 {
		goto z
	}
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(c+320+h)), 0, 8)))
	if h == 32 {
		goto A
	}
	bv = 144115188075855870
B:
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(c+256+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = cu + bv - cv
	h = h + 8
	goto y
C:
	k = c + 256
	l = 0
D:
	if l == 64 {
		goto E
	}
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(c+192+l)), 0, 8)))
	if l == 32 {
		goto F
	}
	bx = 144115188075855870
G:
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(c+128+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+l)), 0, 8))) = cB + bx - cC
	l = l + 8
	goto D
z:
	cw = *J(p.Add(a, v(u(c))+32))
	cx = *J(p.Add(a, v(u(c))+56))
	bw = j(v(cx) >> 56)
	*J(p.Add(a, v(u(c))+32)) = cw + bw
	Q = 0
H:
	if Q == -56 {
		goto I
	}
	aO = c + Q
	aP = aO + 56
	cy = j(*B(p.Add(a, base.MemoryEA(m, v(u(aO+55)), 0, 1))))
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
	*J(p.Add(a, u(aP))) = cy + cz&72057594037927935
	Q = Q + -8
	goto H
A:
	bv = 144115188075855868
	goto B
I:
	cA = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(c))) = cA&72057594037927935 + bw
	goto C
J:
	Fn2196(m, c+320, c+64, c+256)
	a = m.M
	w = 0
K:
	if w == 64 {
		goto L
	}
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(c+192+w)), 0, 8)))
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(c+128+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256+w)), 0, 8))) = cI + cJ
	w = w + 8
	goto K
E:
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8)))
	by = j(v(cE) >> 56)
	*J(p.Add(a, v(u(k))+32)) = cD + by
	R = 0
M:
	if R == -56 {
		goto N
	}
	aQ = k + R
	aR = aQ + 56
	cF = j(*B(p.Add(a, base.MemoryEA(m, v(u(aQ+55)), 0, 1))))
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	*J(p.Add(a, u(aR))) = cF + cG&72057594037927935
	R = R + -8
	goto M
F:
	bx = 144115188075855868
	goto G
N:
	cH = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(k))) = cH&72057594037927935 + by
	goto J
L:
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 8)))
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8)))
	bz = j(v(cL) >> 56)
	*J(p.Add(a, v(u(c))+288)) = cK + bz
	S = 0
O:
	if S != -56 {
		aS = c + 256 + S
		aT = aS + 56
		cM = j(*B(p.Add(a, base.MemoryEA(m, v(u(aS+55)), 0, 1))))
		cN = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
		*J(p.Add(a, u(aT))) = cM + cN&72057594037927935
		S = S + -8
		goto O
	}
	cO = *J(p.Add(a, v(u(c))+256))
	*J(p.Add(a, v(u(c))+256)) = cO&72057594037927935 + bz
	aU = c + 192
	Fn2196(m, aU, c, c+256)
	a = m.M
	n = c + 128
	o = 0
P:
	if o == 64 {
		goto Q
	}
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(c+320+o)), 0, 8)))
	if o == 32 {
		goto R
	}
	bA = 144115188075855870
S:
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(aU+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 8))) = cP + bA - cQ
	o = o + 8
	goto P
T:
	aX = c + 256
	aY = c + 128
	Fn2198(m, aX, aY)
	a = m.M
	Fn2196(m, aY, c+384, aX)
	a = m.M
	x = 0
U:
	if x == 64 {
		goto V
	}
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(c+192+x)), 0, 8)))
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(c+320+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256+x)), 0, 8))) = cW + cX
	x = x + 8
	goto U
Q:
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8)))
	bB = j(v(cS) >> 56)
	*J(p.Add(a, v(u(n))+32)) = cR + bB
	T = 0
W:
	if T == -56 {
		goto X
	}
	aV = n + T
	aW = aV + 56
	cT = j(*B(p.Add(a, base.MemoryEA(m, v(u(aV+55)), 0, 1))))
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	*J(p.Add(a, u(aW))) = cT + cU&72057594037927935
	T = T + -8
	goto W
R:
	bA = 144115188075855868
	goto S
X:
	cV = *J(p.Add(a, u(n)))
	*J(p.Add(a, u(n))) = cV&72057594037927935 + bB
	goto T
V:
	cY = *J(p.Add(a, v(u(c))+288))
	cZ = *J(p.Add(a, v(u(c))+312))
	bC = j(v(cZ) >> 56)
	*J(p.Add(a, v(u(c))+288)) = cY + bC
	U = 0
Y:
	if U != -56 {
		aZ = c + 256 + U
		a0 = aZ + 56
		c0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(aZ+55)), 0, 1))))
		c1 = *J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
		*J(p.Add(a, u(a0))) = c0 + c1&72057594037927935
		U = U + -8
		goto Y
	}
	c2 = *J(p.Add(a, v(u(c))+256))
	*J(p.Add(a, v(u(c))+256)) = c2&72057594037927935 + bC
	V = c + 256
	Fn2198(m, c+192, V)
	a = m.M
	W = c + 64
	Fn2198(m, V, W)
	a = m.M
	Fn2198(m, W, c)
	a = m.M
	Fn2196(m, c+320, V, W)
	a = m.M
	q = 0
Z:
	if q == 64 {
		goto aa
	}
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(V+q)), 0, 8)))
	if q == 32 {
		goto ab
	}
	bD = 144115188075855870
ac:
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(W+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = c3 + bD - c4
	q = q + 8
	goto Z
ad:
	d = c + 64
	ae = 0
	b5 = m.G0
	e = b5 - 32
	m.G0 = e
	G = 0
	O = ae
	af = ae
	ag = ae
	as = ae
ae:
	if G == 32 {
		goto af
	}
	a3 = c + G
	da = *J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8)))
	ah = 0
	bF = base.I64_extend_i32_u(i(39081))
	Fn9611(m, e, da, ah, bF, ah)
	a = m.M
	a4 = 32
	db = *J(p.Add(a, base.MemoryEA(m, v(u(a3+a4)), 0, 8)))
	Fn9611(m, e+16, db, ah, bF, ah)
	a = m.M
	a5 = d + G
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	at = bG + ag
	bH = 72057594037927935
	*J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8))) = at & bH
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	au = bI + O
	*J(p.Add(a, base.MemoryEA(m, v(u(a5+a4)), 0, 8))) = au & bH
	dc = *J(p.Add(a, v(u(e))+8))
	bJ = dc + as + base.I64_extend_i32_u(base.B2i32(v(at) < v(bG)))
	ai = 56
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bK = dd + af + base.I64_extend_i32_u(base.B2i32(v(au) < v(bI)))
	bL = 8
	G = G + 8
	O = j(v(au)>>(uint(ai)%64)) | bK<<(uint(bL)%64)
	af = j(v(bK) >> (uint(ai) % 64))
	ag = j(v(at)>>(uint(ai)%64)) | bJ<<(uint(bL)%64)
	as = j(v(bJ) >> (uint(ai) % 64))
	goto ae
aa:
	c5 = *J(p.Add(a, v(u(c))+32))
	c6 = *J(p.Add(a, v(u(c))+56))
	bE = j(v(c6) >> 56)
	*J(p.Add(a, v(u(c))+32)) = c5 + bE
	X = 0
ag:
	if X == -56 {
		goto ah
	}
	a1 = c + X
	a2 = a1 + 56
	c7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(a1+55)), 0, 1))))
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	*J(p.Add(a, u(a2))) = c7 + c8&72057594037927935
	X = X + -8
	goto ag
ab:
	bD = 144115188075855868
	goto ac
ah:
	c9 = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(c))) = c9&72057594037927935 + bE
	goto ad
ai:
	H = 0
aj:
	if H == 64 {
		goto ak
	}
	a6 = c + 64 + H
	di = *J(p.Add(a, base.MemoryEA(m, v(u(c+256+H)), 0, 8)))
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8)))
	*J(p.Add(a, u(a6))) = di + dj
	H = H + 8
	goto aj
af:
	av = ag + O
	de = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	aw = av + de
	bM = 72057594037927935
	*J(p.Add(a, v(u(d))+32)) = aw & bM
	df = *J(p.Add(a, u(d)))
	ax = O + df
	*J(p.Add(a, u(d))) = ax & bM
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	bN = 56
	bO = 8
	*J(p.Add(a, v(u(d))+40)) = dg + (j(v(aw)>>(uint(bN)%64)) | (as+af+base.I64_extend_i32_u(base.B2i32(v(av) < v(ag)))+base.I64_extend_i32_u(base.B2i32(v(aw) < v(av))))<<(uint(bO)%64))
	dh = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(d))+8)) = dh + (j(v(ax)>>(uint(bN)%64)) | (af+base.I64_extend_i32_u(base.B2i32(v(ax) < v(O))))<<(uint(bO)%64))
	m.G0 = e + 32
	goto ai
ak:
	dk = *J(p.Add(a, v(u(c))+96))
	dl = *J(p.Add(a, v(u(c))+120))
	bP = j(v(dl) >> 56)
	*J(p.Add(a, v(u(c))+96)) = dk + bP
	Y = 0
al:
	if Y != -56 {
		a7 = c + 64 + Y
		a8 = a7 + 56
		dm = j(*B(p.Add(a, base.MemoryEA(m, v(u(a7+55)), 0, 1))))
		dn = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8)))
		*J(p.Add(a, u(a8))) = dm + dn&72057594037927935
		Y = Y + -8
		goto al
	}
	do = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+64)) = do&72057594037927935 + bP
	Fn2196(m, c+256, c, c+64)
	a = m.M
	ad = bm
	g = g + -1
	goto j
u:
	b7 = m.G0
	bc = b7 - 16
	K = 0
am:
	if K != 64 {
		bd = c + 128 + K
		bT = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8)))
		be = c + 256 + K
		bU = *J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 8))) = ad
		dq = *J(p.Add(a, v(u(bc))+8))
		bV = dq & (bT ^ bU)
		*J(p.Add(a, u(bd))) = bT ^ bV
		*J(p.Add(a, u(be))) = bV ^ bU
		K = K + 8
		goto am
	}
	ao = c + 256
	b8 = m.G0
	r = b8 - 128
	m.G0 = r
	Z = r + 64
	Fn2198(m, Z, ao)
	a = m.M
	dr = Fn2207(m, r, Z)
	a = m.M
	Fn2198(m, Z, r)
	a = m.M
	Fn2196(m, r, Z, ao)
	a = m.M
	base.MemoryCopy(m, ao, r, i(64))
	m.G0 = r + 128
	bf = c + 384
	Fn2196(m, bf, c+320, c+256)
	a = m.M
	b9 = m.G0
	f = b9 - 80
	m.G0 = f
	base.MemoryCopy(m, f+16, bf, i(64))
	Fn2200(m, f+16)
	a = m.M
	ap = 0
	bW = 0
	y = ap
	z = ap
	aj = bW
	ak = bW
	aa = ap
an:
	if aa == 56 {
		goto ao
	}
	if 7 < u(y) {
		aq = y
		ar = z
		al = aj
		am = ak
		goto c
	}
	if 7 < u(z) {
		aq = y
		ar = z
		al = aj
		am = ak
		goto c
	}
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(f+16+z<<3)), 0, 8)))
	Fn9606(m, f, ds, 0, y)
	a = m.M
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	du = *J(p.Add(a, u(f)))
	aq = y | 56
	ar = z + 1
	al = du | aj
	am = dt | ak
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+aa)), 0, 1))) = b(al)
	bX = 8
	y = aq + -8
	z = ar
	aj = j(v(al)>>(uint(bX)%64)) | am<<56
	ak = j(v(am) >> (uint(bX) % 64))
	aa = aa + 1
	goto an
ap:
	ca = m.G0
	L = ca - 64
	m.G0 = L
	Fn2205(m, L, c+384, 9473648)
	a = m.M
	Fn2200(m, L)
	a = m.M
	ab = 0
	ay = 0
aq:
	if ab == 64 {
		goto ar
	}
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(L+ab)), 0, 8)))
	ab = ab + 8
	ay = dv | ay
	goto aq
ao:
	m.G0 = f + 80
	goto ap
as:
	Fn3737(m, c+384, 64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn3737(m, c+320, 64)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn3737(m, c+256, 64)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn3737(m, c+192, 64)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn3737(m, c+128, 64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bg = 64
	Fn3737(m, c+bg, bg)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn3737(m, c, 64)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.G0 = c + 448
	return base.I32_wrap_i64(bZ) ^ -1
ar:
	m.G0 = L + 64
	bY = 0
	if ay == bY {
		goto at
	}
	bZ = bY
au:
	goto as
at:
	bZ = -1
	goto au
a:
	return 0
}
func Fn14755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, ag, c, q, f, o, D, E, F, ah, ai, aj, ak, r, s, al i
	var am, e, an, ao, ap, aq, ar, as, at, au, av, aw, t, ax, ay, az i
	var w, aA, G, aB, aC, aD, K, aE, L, g, aF, k, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, N, aU, aV, aW, aX, O i
	var aY, aZ, a0, l, a1, a2, x, a3, a4, P, Q, a5, R, y, T, a6 i
	var a7, U, V, a8, W, z, X, Y, Z, aa, ab, a9, ac, A, ad i
	var d, ae, af, n, ba, bb, bc, bd, be, bf, bg, bh, bi j
	_, _ = a1, a6
	C = 0
	ag = m.G0
	c = ag - 2976
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1236, 1))) = b(C)
	*I(p.Add(a, v(u(c))+1232)) = C
	*J(p.Add(a, v(u(c))+1224)) = 0
	base.MemoryFill(m, c+1136, i(0), i(84))
	base.MemoryFill(m, c+1240, i(0), i(84))
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2860, 4))) = q
	*H(p.Add(a, v(u(c))+1340)) = h(q)
	*I(p.Add(a, v(u(c))+1336)) = q
	*J(p.Add(a, v(u(c))+1328)) = -1
	base.MemoryFill(m, c+1344, i(0), i(1514))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2888)), 0, 1))) = b(f)
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2908)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2916)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2928)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2933)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2952)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2960)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2968)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2880, 8))) = d
	ae = 2199023256064
	*J(p.Add(a, v(u(c))+2872)) = ae
	o = 18399584
	*I(p.Add(a, v(u(c))+2868)) = o
	*I(p.Add(a, v(u(c))+2864)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2896, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2900, 8))) = d
	D = 4192
	*I(p.Add(a, v(u(c))+2892)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2920, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2944, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+60)) = d
	*J(p.Add(a, v(u(c))+52)) = ae
	*I(p.Add(a, v(u(c))+48)) = o
	*I(p.Add(a, v(u(c))+44)) = o
	*I(p.Add(a, v(u(c))+40)) = f
	*J(p.Add(a, v(u(c))+32)) = d
	*I(p.Add(a, v(u(c))+76)) = f
	*J(p.Add(a, v(u(c))+80)) = d
	*I(p.Add(a, v(u(c))+72)) = D
	base.MemoryFill(m, c+128, i(0), i(69))
	base.MemoryFill(m, c+200, i(0), i(68))
	af = *J(p.Add(a, base.MemoryEA(m, 0, 9958224, 8)))
	*J(p.Add(a, v(u(c))+276)) = af
	*J(p.Add(a, v(u(c))+268)) = af
	base.MemoryFill(m, c+288, i(0), i(137))
	base.MemoryFill(m, c+428, i(0), i(65))
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 1))) = b(E)
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+528)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+536)), 0, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 1))) = b(E)
	*J(p.Add(a, v(u(c))+496)) = n
	*J(p.Add(a, v(u(c))+520)) = n
	base.MemoryFill(m, c+548, i(0), i(69))
	F = 0
	Fn28087(m, l0, c+32, l2, F, l3, l1, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn16350(m, l0, c+32, l7)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		x = 1
		goto c
	}
	Fn14756(m, c+1136)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = 1
	s = 0
	al = Fn28098(m, l0, c+32, 9359917, s, r, s, c+1136, r, s)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		x = r
		goto c
	}
	if l5 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c+1136)), 0, 4)))
		ba = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 288, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 80, 8))) = ba
		bb = *J(p.Add(a, v(u(e))+280))
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 88, 8))) = bb
		an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 432, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4))) = an
		ao = *I(p.Add(a, v(u(e))+296))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 108, 4))) = ao
		ap = *I(p.Add(a, v(u(e))+324))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 148, 4))) = ap
		aq = *I(p.Add(a, v(u(e))+168))
		*I(p.Add(a, v(u(l4))+4)) = aq
		bc = *J(p.Add(a, v(u(e))+132))
		*J(p.Add(a, v(u(l4))+28)) = bc
		ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 500, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 164, 4))) = ar
		as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 504, 4)))
		*I(p.Add(a, v(u(l4))+24)) = as
		bd = *J(p.Add(a, v(u(e))+140))
		*J(p.Add(a, v(u(l4))+36)) = bd
		be = *J(p.Add(a, v(u(e))+148))
		*J(p.Add(a, v(u(l4))+44)) = be
		bf = *J(p.Add(a, v(u(e))+156))
		*J(p.Add(a, v(u(l4))+52)) = bf
	}
	at = *I(p.Add(a, v(u(c))+1140))
	au = *I(p.Add(a, v(u(c))+244))
	av = Fn14696(m, at, au, c+624)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+1140))
	Fn14698(m, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 608, 4)))
	w = m.T0[az].(func(*base.Module, i, i, i, i, i) i)(m, t, av, c+1136, l4, l7)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	G = *I(p.Add(a, v(u(c))+1140))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 48, 4)))
	m.T0[aC].(func(*base.Module, i, i, i))(m, G, w, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = w
b:
	a1 = Fn28100(m, c+1136, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = l
c:
	Fn28089(m, c+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(c))+40))
	if U == 0 {
		goto f
	}
	V = 0
	*I(p.Add(a, v(u(c))+40)) = V
	a8 = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+52)) = a8
	*I(p.Add(a, v(u(c))+64)) = V
	W = 18399584
	*I(p.Add(a, v(u(c))+48)) = W
	*I(p.Add(a, v(u(c))+44)) = W
	z = U
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	if X != 0 {
		z = X
		goto g
	}
f:
	Y = *I(p.Add(a, v(u(c))+2920))
	Z = 0
	*I(p.Add(a, v(u(c))+2920)) = Z
	if Y == Z {
		goto h
	}
	Fn9058(m, Y)
	a = m.M
h:
	aa = *I(p.Add(a, v(u(c))+2860))
	if aa == 0 {
		goto i
	}
	ab = 0
	*I(p.Add(a, v(u(c))+2860)) = ab
	a9 = *I(p.Add(a, v(u(c))+2876))
	*I(p.Add(a, v(u(c))+2872)) = a9
	*I(p.Add(a, v(u(c))+2884)) = ab
	ac = 18399584
	*I(p.Add(a, v(u(c))+2868)) = ac
	*I(p.Add(a, v(u(c))+2864)) = ac
	A = aa
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	if ad != 0 {
		A = ad
		goto j
	}
i:
	m.G0 = c + 2976
	return base.B2i32(x != 0)
a:
	a4 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if P == 0 {
		goto k
	}
	Q = 0
	*I(p.Add(a, v(u(c))+40)) = Q
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, v(u(c))+52)) = a5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = Q
	R = 18399584
	*I(p.Add(a, v(u(c))+48)) = R
	*I(p.Add(a, v(u(c))+44)) = R
	y = P
l:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	if T != 0 {
		y = T
		goto l
	}
k:
	a6 = Fn14699(m, c+1136)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto m
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
m:
	return 0
e:
	K = 0
	if l6 != 0 {
		l = K
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 156, 4)))
	if aE&1 != 0 {
		l = K
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	g = Fn11138(m, c+20, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = Fn11138(m, c+8, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i, i) i)(m, L, g, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto n
	}
	if aJ != 0 {
		N = 0
		goto o
	}
	aR = *I(p.Add(a, v(u(c))+1140))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 32, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 193, 1))))
	N = i(u(aT&16) >> 4)
o:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aU {
		goto p
	}
	aV = *I(p.Add(a, u(k)))
	Fn9058(m, aV)
	a = m.M
p:
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aW {
		goto q
	}
	aX = *I(p.Add(a, u(g)))
	Fn9058(m, aX)
	a = m.M
q:
	O = 0
	if N == O {
		l = O
		goto b
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	aZ = Fn46964(m, aY, l7)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	l = aZ
	goto b
d:
	aO = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aP {
		goto r
	}
	aQ = *I(p.Add(a, u(g)))
	Fn9058(m, aQ)
	a = m.M
r:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
n:
	aL = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aM {
		goto s
	}
	aN = *I(p.Add(a, u(k)))
	Fn9058(m, aN)
	a = m.M
s:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto d
}
func Fn16174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var az, b, w, aA, U, l, c, V, W, g, aB, X, aC, aD, aE, x i
	var y, z, n, aF, o, aG, aH, Y, A, aI, Z, C, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aa, ab, D, aS, ac, q, ad, aT, r, aU, ae i
	var aV, af, aW, aX, aY, aZ, ag, h, a0, a1, ah, ai, a2, a3, a4, a5 i
	var a6, a7, a8, aj, ak, a9, ba, bb, d, bc, bd, E, al, be, F, am i
	var e, an, G, bf, bg, bh, ao, f, bi, H, K, bj, bk, L, ap, s i
	var aq, N, ar, O, bl, P, Q, bm, R, T, bn, bo, as, bp, bq, at i
	var br, t, bs, au, bt, av, aw, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, ax, ay, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var b0, b1, b2, b3, b4, b5 j
	_, _, _, _, _, _, _, _, _ = aU, aW, a1, a2, a9, bs, bu, bx, bD
	az = m.G0
	b = az - 80
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if w == 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if aA == 0 {
		goto b
	}
	U = 8
	l = w + U
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if c != 0 {
		goto l
	}
	V = *I(p.Add(a, v(u(l1))+4))
	if V == 0 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if W == 0 {
		goto b
	}
	g = W
m:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	X = aB & -1
	*I(p.Add(a, v(u(g))+20)) = X
	if X != 0 {
		goto n
	}
	aC = *I(p.Add(a, v(u(l1))+4))
	aD = Fn15686(m, aC, g)
	a = m.M
	x = aD
o:
	if x != 0 {
		g = x
		goto m
	}
b:
	m.G0 = b + 80
	return
f:
	bW = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < bX {
		goto p
	}
	bY = *I(p.Add(a, v(u(b))+64))
	bZ = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, bY, bZ&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	return
a:
	bS = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < bT {
		goto q
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bV = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto f
l:
	y = c + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if z == z&l2 {
		l = c
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = 0
	n = Fn9646(m, b+52, 1553880)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto f
	}
	o = z & (l2 ^ -1)
	*I(p.Add(a, v(u(b))+48)) = o
	if o == 0 {
		aa = o
		goto r
	}
	aG = *I(p.Add(a, v(u(c))+8))
	aH = i(*S(p.Add(a, v(u(c))+19)))
	if aH < 0 {
		goto s
	}
	Y = y
t:
	A = Fn9646(m, b+16, Y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l1))+4))
	if Z == 0 {
		goto g
	}
	C = Fn15680(m, Z, A)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto u
	}
	if C == 0 {
		goto g
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	*I(p.Add(a, v(u(C))+20)) = aO & (o ^ -1)
g:
	aP = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aP {
		goto v
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aR = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
v:
	aa = 1
r:
	ab = aa
	D = 0
w:
	if ab == 0 {
		goto x
	}
	Fn15516(m, b+16, b+48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(b))+20))
	q = i(*S(p.Add(a, v(u(b))+27)))
	if q < 0 {
		goto y
	}
	ad = q
z:
	if ad == 0 {
		ax = q
		ay = D
		goto A
	}
	if D&1 == 0 {
		ag = ac
		h = q
		goto B
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	r = i(*S(p.Add(a, v(u(b))+63)))
	aU = base.B2i32(r < 0)
	if r < 0 {
		goto C
	}
	ae = n
D:
	aV = *I(p.Add(a, v(u(b))+56))
	if r < 0 {
		goto E
	}
	af = r
F:
	aW = Fn7953(m, b+64, ae, af)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto h
	}
	aY = i(*B(p.Add(a, v(u(b))+27)))
	aZ = *I(p.Add(a, v(u(b))+20))
	ag = aZ
	h = aY
B:
	a0 = *I(p.Add(a, v(u(b))+16))
	a1 = base.B2i32(base.I32_extend8_s(h) < 0)
	if base.I32_extend8_s(h) < 0 {
		goto G
	}
	ah = b + 16
H:
	if base.I32_extend8_s(h) < 0 {
		goto I
	}
	ai = h
J:
	a2 = Fn7953(m, b+64, ah, ai)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto h
	}
	bO = i(*B(p.Add(a, v(u(b))+27)))
	ax = bO
	ay = 1
A:
	if -1 < base.I32_extend8_s(ax) {
		goto K
	}
	bP = *I(p.Add(a, v(u(b))+16))
	bQ = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
K:
	bR = *I(p.Add(a, v(u(b))+48))
	ab = bR
	D = ay
	goto w
n:
	aE = *I(p.Add(a, u(g)))
	x = aE
	goto o
s:
	Y = aG
	goto t
u:
	aK = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aL {
		goto L
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
x:
	a8 = *I(p.Add(a, v(u(b))+68))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if aj < 0 {
		goto M
	}
	ak = aj
N:
	if ak != 0 {
		goto O
	}
	a9 = Fn7953(m, b+64, 1017115, 20)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+32)) = 0
	Fn15514(m, l0+U, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	d = Fn9626(m, b+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = 0
	al = Fn64572(m, bd, 65536, E, E)
	a = m.M
	if al == E {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 2
P:
	be = *I(p.Add(a, u(d)))
	F = 0
	am = Fn64572(m, be, 2, F, F)
	a = m.M
	if am == F {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = l3
Q:
	e = 0
R:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[0]))), 0, 1))))
	if an == 47 {
		goto i
	}
	if an == 92 {
		goto i
	}
	e = e + -1
	goto R
y:
	ad = ac
	goto z
h:
	a4 = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < a5 {
		goto S
	}
	a6 = *I(p.Add(a, v(u(b))+16))
	a7 = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
C:
	ae = aT
	goto D
E:
	af = aV
	goto F
G:
	ah = a0
	goto H
I:
	ai = ag
	goto J
M:
	ak = a8
	goto N
T:
	bD = Fn9629(m, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < bF {
		goto U
	}
	bG = *I(p.Add(a, v(u(b))+32))
	bH = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
U:
	bI = i(*S(p.Add(a, v(u(b))+63)))
	if -1 < bI {
		goto V
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bK = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
V:
	bL = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < bL {
		l = c
		goto d
	}
	bM = *I(p.Add(a, v(u(b))+64))
	bN = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
	l = c
	goto d
c:
	bz = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < bA {
		goto W
	}
	bB = *I(p.Add(a, v(u(b))+32))
	bC = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
i:
	G = 0
	if e != -5 {
		f = G
		goto e
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[1]))), 0, 1))))
	if bf != 112 {
		f = G
		goto e
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[2]))), 0, 1))))
	if bg != 108 {
		f = G
		goto e
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[3]))), 0, 1))))
	if bh == 95 {
		goto X
	}
	ao = 0
Y:
	f = ao
e:
	if f == 0 {
		goto j
	}
	bi = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, bi, 512, H, H)
	a = m.M
	if K == H {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = f
	bj = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = bj
j:
	bk = *I(p.Add(a, u(d)))
	L = 0
	ap = Fn64572(m, bk, 128, L, L)
	a = m.M
	if ap == L {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 206
Z:
	s = 39
aa:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[4]))), 0, 1))))
	if aq == 47 {
		goto k
	}
	if aq == 92 {
		goto k
	}
	N = -1
	ar = s + N
	if ar != N {
		s = ar
		goto aa
	}
	O = N
ab:
	bl = *I(p.Add(a, u(d)))
	P = 0
	Q = Fn64572(m, bl, 64, P, P)
	a = m.M
	if Q == P {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 38 - O
	*I(p.Add(a, u(Q))) = O + 508310
ac:
	bm = *I(p.Add(a, u(d)))
	R = 0
	T = Fn64572(m, bm, 256, R, R)
	a = m.M
	if T == R {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 41
	*I(p.Add(a, u(T))) = 126898
ad:
	bn = *I(p.Add(a, v(u(b))+64))
	bo = i(*S(p.Add(a, v(u(b))+75)))
	if bo < 0 {
		goto ae
	}
	as = b + 64
af:
	bp = *I(p.Add(a, v(u(b))+32))
	bq = i(*S(p.Add(a, v(u(b))+43)))
	if bq < 0 {
		goto ag
	}
	at = b + 32
ah:
	br = *I(p.Add(a, v(u(c))+12))
	t = i(*S(p.Add(a, v(u(c))+19)))
	bs = base.B2i32(t < 0)
	if t < 0 {
		goto ai
	}
	au = t
aj:
	if au != 0 {
		goto ak
	}
	aw = 1017434
al:
	*I(p.Add(a, v(u(b))+8)) = aw
	*I(p.Add(a, v(u(b))+4)) = as
	*I(p.Add(a, u(b))) = at
	bu = Fn9627(m, d, l3, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto am
	}
	goto T
X:
	ao = 305676
	goto Y
am:
	bw = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = Fn9629(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto c
k:
	O = s
	goto ab
ae:
	as = bn
	goto af
ag:
	at = bp
	goto ah
ak:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if t < 0 {
		goto an
	}
	av = y
ao:
	aw = av
	goto al
ai:
	au = br
	goto aj
an:
	av = bt
	goto ao
}
func Fn16420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var er, c, b, g, aU, aV, A, C, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, es, et, D, eu, ev, E, F, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, ew, ex, G, h, H, K, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var ey, ez, t, eA, eB, L, N, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var eC, eD, O, k, eE, eF, P, bH, bI, bJ, bK, bL, bM, bN, bO, bP i
	var eG, eH, Q, eI, eJ, bQ, l, aQ, aR, aW, R, S, bR, bS, bT, bU i
	var bV, bW, bX, bY, bZ, eK, eL, T, U, b0, eM, eN, e, V, W, b1 i
	var b2, b3, b4, b5, b6, b7, b8, b9, eO, eP, X, d, Y, Z, ca, cb i
	var cc, cd, ce, cf, cg, ch, ci, eQ, eR, w, cj, eS, eT, ck, aa, ab i
	var cl, cm, cn, co, cp, cq, cr, cs, ct, eU, eV, ac, eW, eX, n, eY i
	var eZ, cu, ad, cv, cw, cx, cy, cz, cA, cB, cC, cD, e0, e1, ae, e2 i
	var e3, o, af, ag, cE, cF, cG, cH, cI, cJ, cK, cL, cM, e4, e5, ah i
	var ai, aj, ak, cN, cO, cP, cQ, cR, cS, cT, cU, cV, e6, e7, al, e8 i
	var aX, e9, cW, aY, aZ, aS, a0, am, an, cX, cY, cZ, c0, c1, c2, c3 i
	var c4, c5, fa, fb, ao, x, ap, aq, c6, c7, c8, c9, da, db, dc, dd i
	var de, fc, fd, ar, fe, ff, df, dg, y, a1, dh, a2, q, as, at, di i
	var dj, dk, dl, dm, dn, do, dp, dq, fg, fh, au, dr, r, av, aw, ds i
	var dt, du, dv, dw, dx, dy, dz, dA, fi, fj, ax, fk, fl, dB, a3, dC i
	var dD, a4, ay, s, az, dE, dF, dG, dH, dI, dJ, dK, dL, dM, fm, fn i
	var aA, dN, aB, z, aC, dO, dP, dQ, dR, dS, dT, dU, dV, dW, fo, fp i
	var aD, fq, fr, f, aE, aT, aF, aG, dX, dY, dZ, d0, d1, d2, d3, d4 i
	var d5, fs, ft, aH, fu, fv, a5, aI, aJ, aK, d6, d7, d8, d9, ea, eb i
	var ec, ed, ee, fw, fx, aL, aM, aN, aO, ef, eg, eh, ei, ej, ek, el i
	var em, en, fy, fz, aP, fA, eo, ep, eq, a6 i
	var fB j
	_ = fA
	er = m.G0
	c = er - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l3
	if l1 == l2 {
		goto a
	}
	b = l0
	g = l2
B:
	aU = (g - b) >> 2
	switch aU {
	case 0, 1:
		goto a
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
	if 7 < aU {
		goto E
	}
	bQ = g + -4
	if b == bQ {
		goto a
	}
	l = b
F:
	aQ = l + 4
	if l == g {
		goto x
	}
	if aQ == g {
		goto x
	}
	aR = aQ
	aW = l
G:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if bR == bS {
		goto H
	}
	T = base.B2i32(u(bR) < u(bS))
c:
	if T != 0 {
		goto I
	}
	U = aW
J:
	b0 = aR + 4
	if b0 != g {
		aR = b0
		aW = U
		goto G
	}
	if U == l {
		goto x
	}
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(l))) = eN
	*I(p.Add(a, u(U))) = eM
x:
	if aQ != bQ {
		l = aQ
		goto F
	}
a:
	m.G0 = c + 16
	return
D:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	F = *I(p.Add(a, u(b)))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if bg == bh {
		goto K
	}
	G = base.B2i32(u(bg) < u(bh))
d:
	h = g + -4
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, v(u(b))+4))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bp == bq {
		goto L
	}
	t = base.B2i32(u(bp) < u(bq))
e:
	if G != 0 {
		goto M
	}
	if t == 0 {
		goto a
	}
	eA = *I(p.Add(a, v(u(b))+4))
	eB = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(b))+4)) = eB
	*I(p.Add(a, u(h))) = eA
	L = *I(p.Add(a, v(u(b))+4))
	N = *I(p.Add(a, u(b)))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if by == bz {
		goto N
	}
	O = base.B2i32(u(by) < u(bz))
f:
	if O == 0 {
		goto a
	}
	fB = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(b))) = base.I64_rotl(fB, j(32))
	goto a
C:
	aV = g + -4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if a7 == a8 {
		goto O
	}
	D = base.B2i32(u(a7) < u(a8))
g:
	if D == 0 {
		goto a
	}
	eu = *I(p.Add(a, u(b)))
	ev = *I(p.Add(a, u(aV)))
	*I(p.Add(a, u(b))) = ev
	*I(p.Add(a, u(aV))) = eu
	goto a
O:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))))
	if a9 != ba {
		D = base.B2i32(u(a9) < u(ba))
		goto g
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 2, 1))))
	if bb != bc {
		D = base.B2i32(u(bb) < u(bc))
		goto g
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 3, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 3, 1))))
	if bd != be {
		D = base.B2i32(u(bd) < u(be))
		goto g
	}
	bf = 4
	es = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	et = Fn9463(m, A+bf, C+bf, es+-4)
	a = m.M
	D = i(u(et) >> 31)
	goto g
K:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 1, 1))))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1, 1))))
	if bi != bj {
		G = base.B2i32(u(bi) < u(bj))
		goto d
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 2, 1))))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 2, 1))))
	if bk != bl {
		G = base.B2i32(u(bk) < u(bl))
		goto d
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 3, 1))))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 3, 1))))
	if bm != bn {
		G = base.B2i32(u(bm) < u(bn))
		goto d
	}
	bo = 4
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	ex = Fn9463(m, E+bo, F+bo, ew+-4)
	a = m.M
	G = i(u(ex) >> 31)
	goto d
L:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1, 1))))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 1, 1))))
	if br != bs {
		t = base.B2i32(u(br) < u(bs))
		goto e
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 2, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))))
	if bt != bu {
		t = base.B2i32(u(bt) < u(bu))
		goto e
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 3, 1))))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 3, 1))))
	if bv != bw {
		t = base.B2i32(u(bv) < u(bw))
		goto e
	}
	bx = 4
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	ez = Fn9463(m, H+bx, K+bx, ey+-4)
	a = m.M
	t = i(u(ez) >> 31)
	goto e
M:
	k = *I(p.Add(a, u(b)))
	if t == 0 {
		goto P
	}
	eE = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(b))) = eE
	*I(p.Add(a, u(h))) = k
	goto a
N:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1, 1))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	if bA != bB {
		O = base.B2i32(u(bA) < u(bB))
		goto f
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 2, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 1))))
	if bC != bD {
		O = base.B2i32(u(bC) < u(bD))
		goto f
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 3, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 3, 1))))
	if bE != bF {
		O = base.B2i32(u(bE) < u(bF))
		goto f
	}
	bG = 4
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	eD = Fn9463(m, L+bG, N+bG, eC+-4)
	a = m.M
	O = i(u(eD) >> 31)
	goto f
P:
	eF = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(b))) = eF
	P = *I(p.Add(a, u(h)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if bH == bI {
		goto Q
	}
	Q = base.B2i32(u(bH) < u(bI))
h:
	if Q == 0 {
		goto a
	}
	eI = *I(p.Add(a, v(u(b))+4))
	eJ = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(b))+4)) = eJ
	*I(p.Add(a, u(h))) = eI
	goto a
Q:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 1, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	if bJ != bK {
		Q = base.B2i32(u(bJ) < u(bK))
		goto h
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 2, 1))))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	if bL != bM {
		Q = base.B2i32(u(bL) < u(bM))
		goto h
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 3, 1))))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	if bN != bO {
		Q = base.B2i32(u(bN) < u(bO))
		goto h
	}
	bP = 4
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	eH = Fn9463(m, P+bP, k+bP, eG+-4)
	a = m.M
	Q = i(u(eH) >> 31)
	goto h
E:
	e = b + aU<<1&-4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if b1 == b2 {
		goto R
	}
	X = base.B2i32(u(b1) < u(b2))
i:
	d = g + -4
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Z = *I(p.Add(a, u(e)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if ca == cb {
		goto S
	}
	w = base.B2i32(u(ca) < u(cb))
j:
	if X != 0 {
		goto T
	}
	cj = 0
	if w == cj {
		o = cj
		goto b
	}
	eS = *I(p.Add(a, u(e)))
	eT = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(e))) = eT
	*I(p.Add(a, u(d))) = eS
	ck = 1
	aa = *I(p.Add(a, u(e)))
	ab = *I(p.Add(a, u(b)))
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if cl == cm {
		goto U
	}
	ac = base.B2i32(u(cl) < u(cm))
k:
	if ac == 0 {
		o = ck
		goto b
	}
	eW = *I(p.Add(a, u(b)))
	eX = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(b))) = eX
	*I(p.Add(a, u(e))) = eW
	o = ck
b:
	af = *I(p.Add(a, u(b)))
	ag = *I(p.Add(a, u(e)))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if cE == cF {
		goto V
	}
	ah = base.B2i32(u(cE) < u(cF))
l:
	if ah != 0 {
		aY = d
		aZ = o
		goto W
	}
	ai = g + -8
X:
	if ai == b {
		goto Y
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = *I(p.Add(a, u(e)))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if cN == cO {
		goto Z
	}
	al = base.B2i32(u(cN) < u(cO))
m:
	if al == 0 {
		ai = ai + -4
		goto X
	}
	e8 = *I(p.Add(a, u(b)))
	aX = ai + 0
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	*I(p.Add(a, u(b))) = e9
	*I(p.Add(a, u(aX))) = e8
	if o != 0 {
		goto aa
	}
	cW = 1
ab:
	aY = aX
	aZ = cW
W:
	aS = b + 4
	if u(aS) < u(aY) {
		goto ac
	}
	f = aS
	aE = e
	aT = aZ
ad:
	if f == aE {
		a5 = aT
		goto y
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if dX == dY {
		goto ae
	}
	aH = base.B2i32(u(dX) < u(dY))
n:
	if aH == 0 {
		a5 = aT
		goto y
	}
	fu = *I(p.Add(a, u(f)))
	fv = *I(p.Add(a, u(aE)))
	*I(p.Add(a, u(f))) = fv
	*I(p.Add(a, u(aE))) = fu
	a5 = aT + 1
y:
	if l1 == f {
		goto a
	}
	if a5 != 0 {
		goto z
	}
	if u(l1) < u(f) {
		goto af
	}
	aI = f + 4
ag:
	if aI == g {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aI+-4)), 0, 4)))
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	if d6 == d7 {
		goto ah
	}
	aL = base.B2i32(u(d6) < u(d7))
o:
	if aL == 0 {
		aI = aI + 4
		goto ag
	}
z:
	fA = base.B2i32(u(l1) < u(f))
	if u(l1) < u(f) {
		goto ai
	}
	eo = f + 4
aj:
	if u(l1) < u(f) {
		goto ak
	}
	ep = g
al:
	eq = eo
	a6 = ep
am:
	if l1 != a6 {
		b = eq
		g = a6
		goto B
	}
	goto a
H:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1, 1))))
	if bT != bU {
		T = base.B2i32(u(bT) < u(bU))
		goto c
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 2, 1))))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 2, 1))))
	if bV != bW {
		T = base.B2i32(u(bV) < u(bW))
		goto c
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 3, 1))))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 3, 1))))
	if bX != bY {
		T = base.B2i32(u(bX) < u(bY))
		goto c
	}
	bZ = 4
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	eL = Fn9463(m, R+bZ, S+bZ, eK+-4)
	a = m.M
	T = i(u(eL) >> 31)
	goto c
I:
	U = aR
	goto J
R:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))))
	if b3 != b4 {
		X = base.B2i32(u(b3) < u(b4))
		goto i
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 2, 1))))
	if b5 != b6 {
		X = base.B2i32(u(b5) < u(b6))
		goto i
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 3, 1))))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 3, 1))))
	if b7 != b8 {
		X = base.B2i32(u(b7) < u(b8))
		goto i
	}
	b9 = 4
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	eP = Fn9463(m, V+b9, W+b9, eO+-4)
	a = m.M
	X = i(u(eP) >> 31)
	goto i
S:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 1, 1))))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1, 1))))
	if cc != cd {
		w = base.B2i32(u(cc) < u(cd))
		goto j
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 2, 1))))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 2, 1))))
	if ce != cf {
		w = base.B2i32(u(ce) < u(cf))
		goto j
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 3, 1))))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 3, 1))))
	if cg != ch {
		w = base.B2i32(u(cg) < u(ch))
		goto j
	}
	ci = 4
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	eR = Fn9463(m, Y+ci, Z+ci, eQ+-4)
	a = m.M
	w = i(u(eR) >> 31)
	goto j
T:
	n = *I(p.Add(a, u(b)))
	if w == 0 {
		goto an
	}
	eY = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(b))) = eY
	*I(p.Add(a, u(d))) = n
	o = 1
	goto b
U:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 1, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 1, 1))))
	if cn != co {
		ac = base.B2i32(u(cn) < u(co))
		goto k
	}
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 1))))
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 2, 1))))
	if cp != cq {
		ac = base.B2i32(u(cp) < u(cq))
		goto k
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 3, 1))))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 3, 1))))
	if cr != cs {
		ac = base.B2i32(u(cr) < u(cs))
		goto k
	}
	ct = 4
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	eV = Fn9463(m, aa+ct, ab+ct, eU+-4)
	a = m.M
	ac = i(u(eV) >> 31)
	goto k
an:
	eZ = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(b))) = eZ
	*I(p.Add(a, u(e))) = n
	cu = 1
	ad = *I(p.Add(a, u(d)))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if cv == cw {
		goto ao
	}
	ae = base.B2i32(u(cv) < u(cw))
p:
	if ae == 0 {
		o = cu
		goto b
	}
	e2 = *I(p.Add(a, u(e)))
	e3 = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(e))) = e3
	*I(p.Add(a, u(d))) = e2
	o = cu
	goto b
ao:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 1, 1))))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	if cx != cy {
		ae = base.B2i32(u(cx) < u(cy))
		goto p
	}
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 2, 1))))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if cz != cA {
		ae = base.B2i32(u(cz) < u(cA))
		goto p
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 3, 1))))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	if cB != cC {
		ae = base.B2i32(u(cB) < u(cC))
		goto p
	}
	cD = 4
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	e1 = Fn9463(m, ad+cD, n+cD, e0+-4)
	a = m.M
	ae = i(u(e1) >> 31)
	goto p
A:
	if a3 == d {
		goto a
	}
	dC = d
	dD = a3
ap:
	a4 = dD + -4
aq:
	ay = *I(p.Add(a, u(b)))
	s = a4 + 4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if dE == dF {
		goto ar
	}
	aA = base.B2i32(u(dE) < u(dF))
q:
	if aA == 0 {
		a4 = s
		goto aq
	}
	dN = dC
as:
	aB = *I(p.Add(a, u(b)))
	z = dN + -4
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if dO == dP {
		goto at
	}
	aD = base.B2i32(u(dO) < u(dP))
r:
	if aD != 0 {
		dN = z
		goto as
	}
	if u(z) <= u(s) {
		goto au
	}
	fq = *I(p.Add(a, u(s)))
	fr = *I(p.Add(a, u(z)))
	*I(p.Add(a, u(s))) = fr
	*I(p.Add(a, u(z))) = fq
	dC = z
	dD = a4 + 8
	goto ap
ac:
	dg = aY
	y = e
	a1 = aZ
	dh = aS
av:
	a2 = dh + -4
aw:
	q = a2 + 4
	as = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if di == dj {
		goto ax
	}
	au = base.B2i32(u(di) < u(dj))
s:
	if au != 0 {
		a2 = q
		goto aw
	}
	dr = dg
ay:
	r = dr + -4
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aw = *I(p.Add(a, u(y)))
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if ds == dt {
		goto az
	}
	ax = base.B2i32(u(ds) < u(dt))
t:
	if ax == 0 {
		dr = r
		goto ay
	}
	if u(r) <= u(q) {
		f = q
		aE = y
		aT = a1
		goto ad
	}
	fk = *I(p.Add(a, u(q)))
	fl = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(q))) = fl
	*I(p.Add(a, u(r))) = fk
	if q == y {
		goto aA
	}
	dB = y
aB:
	dg = r
	y = dB
	a1 = a1 + 1
	dh = a2 + 8
	goto av
Y:
	a0 = b + 4
	am = *I(p.Add(a, u(b)))
	an = *I(p.Add(a, u(d)))
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	if cX == cY {
		goto aC
	}
	ao = base.B2i32(u(cX) < u(cY))
u:
	if ao != 0 {
		a3 = a0
		goto A
	}
	if a0 == d {
		goto a
	}
	x = a0
aD:
	ap = *I(p.Add(a, u(b)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if c6 == c7 {
		goto aE
	}
	ar = base.B2i32(u(c6) < u(c7))
v:
	if ar == 0 {
		goto aF
	}
	fe = *I(p.Add(a, u(x)))
	ff = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(x))) = ff
	*I(p.Add(a, u(d))) = fe
	a3 = x + 4
	goto A
V:
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 1, 1))))
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 1, 1))))
	if cG != cH {
		ah = base.B2i32(u(cG) < u(cH))
		goto l
	}
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 2, 1))))
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 2, 1))))
	if cI != cJ {
		ah = base.B2i32(u(cI) < u(cJ))
		goto l
	}
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 3, 1))))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 3, 1))))
	if cK != cL {
		ah = base.B2i32(u(cK) < u(cL))
		goto l
	}
	cM = 4
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	e5 = Fn9463(m, af+cM, ag+cM, e4+-4)
	a = m.M
	ah = i(u(e5) >> 31)
	goto l
Z:
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 1, 1))))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 1, 1))))
	if cP != cQ {
		al = base.B2i32(u(cP) < u(cQ))
		goto m
	}
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 2, 1))))
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 2, 1))))
	if cR != cS {
		al = base.B2i32(u(cR) < u(cS))
		goto m
	}
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 3, 1))))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 3, 1))))
	if cT != cU {
		al = base.B2i32(u(cT) < u(cU))
		goto m
	}
	cV = 4
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	e7 = Fn9463(m, aj+cV, ak+cV, e6+-4)
	a = m.M
	al = i(u(e7) >> 31)
	goto m
aa:
	cW = 2
	goto ab
aC:
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 1, 1))))
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 1, 1))))
	if cZ != c0 {
		ao = base.B2i32(u(cZ) < u(c0))
		goto u
	}
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 2, 1))))
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 2, 1))))
	if c1 != c2 {
		ao = base.B2i32(u(c1) < u(c2))
		goto u
	}
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 3, 1))))
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 3, 1))))
	if c3 != c4 {
		ao = base.B2i32(u(c3) < u(c4))
		goto u
	}
	c5 = 4
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	fb = Fn9463(m, am+c5, an+c5, fa+-4)
	a = m.M
	ao = i(u(fb) >> 31)
	goto u
aF:
	df = x + 4
	if df != d {
		x = df
		goto aD
	}
	goto a
aE:
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 1, 1))))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 1, 1))))
	if c8 != c9 {
		ar = base.B2i32(u(c8) < u(c9))
		goto v
	}
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 2, 1))))
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 2, 1))))
	if da != db {
		ar = base.B2i32(u(da) < u(db))
		goto v
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 3, 1))))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 3, 1))))
	if dc != dd {
		ar = base.B2i32(u(dc) < u(dd))
		goto v
	}
	de = 4
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	fd = Fn9463(m, ap+de, aq+de, fc+-4)
	a = m.M
	ar = i(u(fd) >> 31)
	goto v
ax:
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 1, 1))))
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 1, 1))))
	if dk != dl {
		au = base.B2i32(u(dk) < u(dl))
		goto s
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 2, 1))))
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 2, 1))))
	if dm != dn {
		au = base.B2i32(u(dm) < u(dn))
		goto s
	}
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 3, 1))))
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 3, 1))))
	if do != dp {
		au = base.B2i32(u(do) < u(dp))
		goto s
	}
	dq = 4
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	fh = Fn9463(m, as+dq, at+dq, fg+-4)
	a = m.M
	au = i(u(fh) >> 31)
	goto s
az:
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))))
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 1, 1))))
	if du != dv {
		ax = base.B2i32(u(du) < u(dv))
		goto t
	}
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 2, 1))))
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 2, 1))))
	if dw != dx {
		ax = base.B2i32(u(dw) < u(dx))
		goto t
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 3, 1))))
	dz = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 3, 1))))
	if dy != dz {
		ax = base.B2i32(u(dy) < u(dz))
		goto t
	}
	dA = 4
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	fj = Fn9463(m, av+dA, aw+dA, fi+-4)
	a = m.M
	ax = i(u(fj) >> 31)
	goto t
aA:
	dB = r
	goto aB
au:
	if u(s) <= u(l1) {
		eq = s
		a6 = g
		goto am
	}
	goto a
ar:
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 1, 1))))
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 1, 1))))
	if dG != dH {
		aA = base.B2i32(u(dG) < u(dH))
		goto q
	}
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 2, 1))))
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 2, 1))))
	if dI != dJ {
		aA = base.B2i32(u(dI) < u(dJ))
		goto q
	}
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 3, 1))))
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 3, 1))))
	if dK != dL {
		aA = base.B2i32(u(dK) < u(dL))
		goto q
	}
	dM = 4
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	fn = Fn9463(m, ay+dM, az+dM, fm+-4)
	a = m.M
	aA = i(u(fn) >> 31)
	goto q
at:
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 1, 1))))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 1, 1))))
	if dQ != dR {
		aD = base.B2i32(u(dQ) < u(dR))
		goto r
	}
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 2, 1))))
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 2, 1))))
	if dS != dT {
		aD = base.B2i32(u(dS) < u(dT))
		goto r
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 3, 1))))
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 3, 1))))
	if dU != dV {
		aD = base.B2i32(u(dU) < u(dV))
		goto r
	}
	dW = 4
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	fp = Fn9463(m, aB+dW, aC+dW, fo+-4)
	a = m.M
	aD = i(u(fp) >> 31)
	goto r
ae:
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 1, 1))))
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 1, 1))))
	if dZ != d0 {
		aH = base.B2i32(u(dZ) < u(d0))
		goto n
	}
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 2, 1))))
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 2, 1))))
	if d1 != d2 {
		aH = base.B2i32(u(d1) < u(d2))
		goto n
	}
	d3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 3, 1))))
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 3, 1))))
	if d3 != d4 {
		aH = base.B2i32(u(d3) < u(d4))
		goto n
	}
	d5 = 4
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	ft = Fn9463(m, aF+d5, aG+d5, fs+-4)
	a = m.M
	aH = i(u(ft) >> 31)
	goto n
af:
	aM = aS
aG:
	if aM == f {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM+-4)), 0, 4)))
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if ef == eg {
		goto aH
	}
	aP = base.B2i32(u(ef) < u(eg))
w:
	if aP == 0 {
		aM = aM + 4
		goto aG
	}
	goto z
ah:
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 1, 1))))
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 1, 1))))
	if d8 != d9 {
		aL = base.B2i32(u(d8) < u(d9))
		goto o
	}
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 2, 1))))
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 2, 1))))
	if ea != eb {
		aL = base.B2i32(u(ea) < u(eb))
		goto o
	}
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 3, 1))))
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 3, 1))))
	if ec != ed {
		aL = base.B2i32(u(ec) < u(ed))
		goto o
	}
	ee = 4
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	fx = Fn9463(m, aJ+ee, aK+ee, fw+-4)
	a = m.M
	aL = i(u(fx) >> 31)
	goto o
aH:
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 1, 1))))
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 1, 1))))
	if eh != ei {
		aP = base.B2i32(u(eh) < u(ei))
		goto w
	}
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 2, 1))))
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 2, 1))))
	if ej != ek {
		aP = base.B2i32(u(ej) < u(ek))
		goto w
	}
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 3, 1))))
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 3, 1))))
	if el != em {
		aP = base.B2i32(u(el) < u(em))
		goto w
	}
	en = 4
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	fz = Fn9463(m, aN+en, aO+en, fy+-4)
	a = m.M
	aP = i(u(fz) >> 31)
	goto w
ai:
	eo = b
	goto aj
ak:
	ep = f
	goto al
}
func Fn16423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var J, K, L, N, k, O, P, Q, R, w, l, x, n, y, S, z i
	var o, T, U, V, W, A, X, C, c, D, Y, Z, q, aa, ab, ac i
	var E, ad, d, F, ae, e, f, G, af, g, b, h, r, ao, ag, ah i
	var ai, s, aj, ak, al, H, j, am, t, ap, an i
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
	R = l0 + 4
	if R == l1 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = R
	y = l0
	l = x
	n = y
h:
	if w == 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = 0
i:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+o)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+o)), 0, 1))))
	if T != U {
		goto j
	}
	V = o + 1
	if w == V {
		goto b
	}
	o = V
	goto i
a:
	return
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if J == 0 {
		goto a
	}
	K = l1 + -4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = 0
k:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+k)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+k)), 0, 1))))
	if O != P {
		goto l
	}
	Q = k + 1
	if J == Q {
		goto a
	}
	k = Q
	goto k
l:
	if u(P) <= u(O) {
		goto a
	}
	*I(p.Add(a, u(l0))) = L
	*I(p.Add(a, u(K))) = N
	goto a
g:
	d = i(u(l3) >> 1)
	F = l3 - d
	ae = d << 2
	e = l0 + ae
	if l5 < l3 {
		goto m
	}
	Fn16449(m, l0, e, l2, d, l4)
	a = m.M
	f = l4 + ae
	Fn16449(m, e, l1, l2, F, f)
	a = m.M
	G = l4 + l3<<2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = l0
	b = l4
	h = f
n:
	if h != G {
		goto o
	}
	if b == f {
		goto a
	}
	r = 0
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+r)), 0, 4))) = ao
	ag = r + 4
	if b+ag != f {
		r = ag
		goto p
	}
	goto a
b:
	ad = l + 4
	if ad == l1 {
		goto a
	}
	x = ad
	y = l
	l = x
	n = y
	goto h
j:
	if u(U) <= u(T) {
		goto b
	}
	A = S
	C = l
	D = n
	W = A
	X = C
	c = D
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = W
	if c != l0 {
		goto r
	}
	E = l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = z
	goto b
s:
	E = c
	goto d
r:
	Y = c + -4
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	q = 0
t:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+q)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+q)), 0, 1))))
	if aa != ab {
		goto u
	}
	ac = q + 1
	if w != ac {
		q = ac
		goto t
	}
	E = c
	goto d
u:
	if u(aa) < u(ab) {
		A = Z
		C = c
		D = Y
		W = A
		X = C
		c = D
		goto q
	}
	goto s
v:
	if j == G {
		goto a
	}
	t = 0
w:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(j+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am+t)), 0, 4))) = ap
	an = t + 4
	if j+an != G {
		t = an
		goto w
	}
	goto a
m:
	Fn16423(m, l0, e, l2, d, l4, l5)
	a = m.M
	Fn16423(m, e, l1, l2, F, l4, l5)
	a = m.M
	Fn16450(m, l0, e, l1, l2, d, F, l4, l5)
	a = m.M
	return
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if af == 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = 0
x:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai+s)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+s)), 0, 1))))
	if aj != ak {
		goto y
	}
	al = s + 1
	if af == al {
		goto c
	}
	s = al
	goto x
e:
	am = g + 4
	if H == f {
		goto v
	}
	g = am
	b = H
	h = j
	goto n
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ah
	H = b + 4
	j = h
	goto e
y:
	if u(ak) <= u(aj) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ai
	H = b
	j = h + 4
	goto e
}
func Fn16449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, A, C, D, j, E, F, G, ag, ah, ai, H, t, c, e, J i
	var K, L, k, N, O, P, l, w, Q, aj, n, R, S, T, x, ak i
	var U, o, V, d, W, X, b, f, g, q, al, Y, Z, aa, r, ab i
	var ac, ad, y, h, ae, am, s, an, af i
	switch l3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	if 8 < l3 {
		goto k
	}
	if l0 == l1 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ai
	H = l0 + 4
	if H == l1 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = l4
	e = H
l:
	J = c + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = 0
m:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+k)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+k)), 0, 1))))
	if N != O {
		goto n
	}
	P = k + 1
	if t == P {
		goto b
	}
	k = P
	goto m
a:
	return
o:
	if h == l1 {
		goto a
	}
	s = 0
p:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+s)), 0, 4))) = an
	af = s + 4
	if h+af != l1 {
		s = af
		goto p
	}
	goto a
i:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = am
	goto a
j:
	z = l1 + -4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if C == 0 {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	j = 0
q:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+j)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+j)), 0, 1))))
	if E != F {
		goto r
	}
	G = j + 1
	if C != G {
		j = G
		goto q
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = A
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = ah
	return
r:
	if u(F) <= u(E) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = D
	ag = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = ag
	return
k:
	o = i(u(l3) >> 1)
	V = o << 2
	d = l0 + V
	Fn16423(m, l0, d, l2, o, l4, o)
	a = m.M
	W = l3 - o
	Fn16423(m, d, l1, l2, W, l4+V, W)
	a = m.M
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = l0
	f = l4
	g = d
s:
	if g != l1 {
		goto t
	}
	if b == d {
		goto a
	}
	q = 0
u:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+q)), 0, 4))) = al
	Y = q + 4
	if b+Y != d {
		q = Y
		goto u
	}
	goto a
f:
	U = e + 4
	if U != l1 {
		c = J
		e = U
		goto l
	}
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = K
	goto f
n:
	if u(O) <= u(N) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = L
	if c == l4 {
		x = l4
		goto c
	}
	l = c
v:
	w = l + -4
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aj = *I(p.Add(a, u(e)))
	n = 0
w:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+n)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+n)), 0, 1))))
	if R != S {
		goto x
	}
	T = n + 1
	if t == T {
		goto g
	}
	n = T
	goto w
c:
	ak = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = ak
	goto f
y:
	x = l4
	goto c
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = Q
	if w != l4 {
		l = w
		goto v
	}
	goto y
g:
	x = l
	goto c
x:
	if u(R) < u(S) {
		goto z
	}
	goto g
t:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if X == 0 {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = 0
A:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+r)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+r)), 0, 1))))
	if ab != ac {
		goto B
	}
	ad = r + 1
	if X == ad {
		goto d
	}
	r = ad
	goto A
h:
	ae = f + 4
	if y == d {
		goto o
	}
	b = y
	f = ae
	g = h
	goto s
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = Z
	y = b + 4
	h = g
	goto h
B:
	if u(ac) <= u(ab) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aa
	y = b
	h = g + 4
	goto h
}
func Fn19354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, d, c, aK, aL, aM, aN, aO, Y, aP, A, aQ, aR, e, C, h i
	var aS, Z, aT, aU, D, aV, aa, ab, E, aW, aX, aY, ac, F, aZ, ad i
	var a0, a1, a2, a3, k, a4, a5, n, a6, a7, ae, a8, af, ag, a9, ah i
	var ba, bb, bc, ai, G, bd, o, be, H, bf, bg, K, bh, bi, L, bj i
	var aj, ak, bk, bl, bm, bn, bo, bp, bq, al, br, am, bs, q, bt, bu i
	var bv, bw, an, bx, r, by, N, bz, bA, O, bB, bC, P, l, bD, ao i
	var ap, s, t, bE, Q, R, bF, bG, w, bH, aq, x, ar, as, bI, at i
	var au, av, aw, ax, y, bJ, ay, az, bK, bL, bM, bN, z, bO, S, bP i
	var bQ, T, bR, bS, U, bT, bU, bV, aA, bW, bX, bY, aB, aC, bZ, b0 i
	var b1, b2, b3, V, b4, W, f, g i
	var b5, b6, aD, b7, aE, b8, b9, ca, cb, aF, aG, X, cc, aH, aI, cd j
	_ = bU
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	aL = Fn25301(m, aK, l0, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 8)))
	Fn13832(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if b5 == 0 {
		goto d
	}
	b6 = *J(p.Add(a, v(u(c))+240))
	if b6 != 1 {
		goto d
	}
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(aO)
	Y = *I(p.Add(a, v(u(c))+168))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 304, 4)))
	*I(p.Add(a, v(u(c))+204)) = A
	if A == 0 {
		W = d
		goto e
	}
	aQ = *I(p.Add(a, v(u(c))+200))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 4)))
	base.MemoryCopy(m, aQ, aR, A)
	W = d
e:
	f = 0
	g = W
b:
	m.G0 = g + 16
	return f
c:
	f = 1
	g = d
	goto b
a:
	return 0
d:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 8)))
	e = *I(p.Add(a, v(u(c))+168))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 288, 4)))
	if aS != 0 {
		ac = h
		goto f
	}
	Z = 1
	aT = *I(p.Add(a, u(h)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 476, 4)))
	D = m.T0[aU].(func(*base.Module, i, i) i)(m, h, Z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aa = 0
	*I(p.Add(a, v(u(h))+260)) = aa
	if D != 0 {
		goto j
	}
	ab = 2
k:
	*I(p.Add(a, v(u(h))+288)) = ab
	E = *I(p.Add(a, v(u(e))+4))
	if D == 0 {
		ac = E
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 48, 4)))
	m.T0[aX].(func(*base.Module, i, i, i))(m, E, D, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	f = Z
	g = d
	goto b
f:
	F = Fn14820(m, ac, C)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b7 = *J(p.Add(a, v(u(c))+176))
	*J(p.Add(a, v(u(c))+176)) = b7 + 1
	if F == 0 {
		goto g
	}
	ad = *I(p.Add(a, v(u(e))+4))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 116, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i) i)(m, ad, F)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto c
	}
	k = 1
	a4 = Fn27328(m, l0, e, F, k, k, d+15)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		f = k
		g = d
		goto b
	}
	n = *I(p.Add(a, v(u(e))+4))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 476, 4)))
	ae = m.T0[a7].(func(*base.Module, i, i) i)(m, n, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 260, 4))) = af
	if ae != 0 {
		goto l
	}
	ag = 2
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 288, 4))) = ag
	if ae != 0 {
		f = k
		g = d
		goto b
	}
	a9 = *I(p.Add(a, v(u(c))+132))
	if a9 == 0 {
		goto g
	}
	ah = 0
	ba = *I(p.Add(a, v(u(c))+52))
	bb = *I(p.Add(a, v(u(c))+68))
	if ba+5 == ah-bb {
		goto n
	}
	bc = m.G1
	ai = ah
	G = 8
o:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	H = *I(p.Add(a, v(u(o))+4))
	bf = *I(p.Add(a, v(u(e))+4))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 280, 4)))
	K = (bg + 7) & -8
	if u(be-H) < u(K) {
		goto p
	}
	*I(p.Add(a, v(u(o))+4)) = H + K
	L = H
q:
	if L == 0 {
		f = k
		g = d
		goto b
	}
	bj = *I(p.Add(a, v(u(c))+128))
	aj = bj + G
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+-8)), 0, 4))) = L
	ak = ai + 1
	bk = *I(p.Add(a, v(u(c))+52))
	bl = *I(p.Add(a, v(u(c))+68))
	if u(ak) < u(bk+bl+5) {
		ai = ak
		G = G + 16
		goto o
	}
n:
	bm = m.G1
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm+380)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	bp = *I(p.Add(a, v(u(e))+4))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 280, 4)))
	al = Fn12210(m, bo, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+144)) = al
	if al == 0 {
		f = k
		g = d
		goto b
	}
	am = *I(p.Add(a, v(u(c))+128))
	aE = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8))) = aE
	if aD == aE {
		goto r
	}
	b8 = *J(p.Add(a, v(u(c))+184))
	aG = b8
s:
	b3 = *I(p.Add(a, u(am)))
	V = b3
	X = 40
t:
	cc = j(v(aG) >> (uint(X) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(cc)
	aH = -8
	aI = X + aH
	if aI != aH {
		V = V + 1
		X = aI
		goto t
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))))
	if b4 != 0 {
		goto c
	}
h:
	cd = *J(p.Add(a, v(u(c))+240))
	*J(p.Add(a, v(u(c))+216)) = cd
	W = d
	goto e
j:
	ab = aa
	goto k
r:
	aF = *J(p.Add(a, v(u(c))+176))
	*J(p.Add(a, v(u(c))+184)) = aF
	aG = aF
	goto s
g:
	if aD != 1 {
		goto h
	}
	bs = *I(p.Add(a, v(u(c))+132))
	if bs != 0 {
		goto u
	}
	q = 0
	*I(p.Add(a, v(u(c))+136)) = q
	*I(p.Add(a, v(u(c))+128)) = q
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+124)) = bt
	bu = *I(p.Add(a, v(u(c))+52))
	bv = *I(p.Add(a, v(u(c))+68))
	if bu+5 == q-bv {
		goto v
	}
	bw = m.G1
	an = q
w:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+380)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	N = *I(p.Add(a, v(u(r))+4))
	bz = *I(p.Add(a, v(u(e))+4))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 280, 4)))
	O = (bA + 7) & -8
	if u(by-N) < u(O) {
		goto x
	}
	*I(p.Add(a, v(u(r))+4)) = N + O
	P = N
y:
	if P == 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(c))+132))
	bD = *I(p.Add(a, v(u(c))+136))
	if l != bD {
		y = l
		goto i
	}
	ao = l << 1
	ap = 20
	if u(ap) < u(ao) {
		goto z
	}
	s = ap
A:
	if u(s) <= u(l) {
		y = l
		goto i
	}
	t = *I(p.Add(a, v(u(c))+124))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Q = *I(p.Add(a, v(u(t))+4))
	R = s << 4
	if u(bE-Q) < u(R) {
		goto B
	}
	*I(p.Add(a, v(u(t))+4)) = Q + R
	w = Q
C:
	if w == 0 {
		goto D
	}
	bH = *I(p.Add(a, v(u(c))+132))
	if bH != 0 {
		goto E
	}
	ax = 0
F:
	*I(p.Add(a, v(u(c))+136)) = s
	*I(p.Add(a, v(u(c))+128)) = w
	y = ax
i:
	*I(p.Add(a, v(u(c))+132)) = y + 1
	bJ = *I(p.Add(a, v(u(c))+128))
	ay = bJ + y<<4
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8))) = -1
	*I(p.Add(a, u(ay))) = P
D:
	az = an + 1
	bK = *I(p.Add(a, v(u(c))+52))
	bL = *I(p.Add(a, v(u(c))+68))
	if u(az) < u(bK+bL+5) {
		an = az
		goto w
	}
v:
	bM = m.G1
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+380)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	S = *I(p.Add(a, v(u(z))+4))
	bP = *I(p.Add(a, v(u(e))+4))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 280, 4)))
	T = (bQ + 7) & -8
	if u(bO-S) < u(T) {
		goto G
	}
	*I(p.Add(a, v(u(z))+4)) = S + T
	U = S
H:
	*I(p.Add(a, v(u(c))+144)) = U
	if U == 0 {
		f = 1
		g = d
		goto b
	}
u:
	bT = *I(p.Add(a, v(u(e))+4))
	bU = Fn14704(m, bT, C)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(e))+4))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 248, 4)))
	m.T0[bX].(func(*base.Module, i, i))(m, aA, C)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(e))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 280, 4)))
	if aC == 0 {
		goto I
	}
	bZ = *I(p.Add(a, v(u(c))+128))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	b1 = *I(p.Add(a, v(u(aB))+36))
	base.MemoryCopy(m, b0, b1, aC)
I:
	b2 = *I(p.Add(a, v(u(c))+128))
	*J(p.Add(a, base.MemoryEA(m, v(u(b2)), 8, 8))) = 1
	cb = *J(p.Add(a, v(u(c))+176))
	*J(p.Add(a, v(u(c))+184)) = cb
	goto h
l:
	ag = af
	goto m
p:
	bh = Fn52150(m, o, K)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = bh
	goto q
x:
	bB = Fn52150(m, r, O)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	P = bB
	goto y
z:
	s = ao
	goto A
B:
	bF = Fn52150(m, t, R)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	w = bF
	goto C
E:
	aq = 0
	x = aq
	ar = aq
J:
	as = w + x
	bI = *I(p.Add(a, v(u(c))+128))
	at = bI + x
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = b9
	au = 8
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(at+au)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(as+au)), 0, 8))) = ca
	av = ar + 1
	aw = *I(p.Add(a, v(u(c))+132))
	if u(av) < u(aw) {
		x = x + 16
		ar = av
		goto J
	}
	ax = aw
	goto F
G:
	bR = Fn52150(m, z, T)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	U = bR
	goto H
}
func Fn20618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, ax, c, r, E, ay, az, aA, aB, aC, aD, d, aE, aF, aG, e i
	var aH, F, Z, aI, s, aJ, aa, aK, ab, aL, t, aM, ac, aN, ad, aO i
	var aP, aQ, aR, ae, aS, aT, aU, w, aV, af, aW, ag, aX, aY, aZ, a0 i
	var G, a1, a2, a3, a4, x, a5, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, ah i
	var bu, bv, bw, bx, by, bz, bA, l, bB, H, bC, bD, bE, f, K, bF i
	var bG, bH, bI, n, bJ, L, bK, bL, bM, o, ai, q, bN, aj, ak, y i
	var z, bO, N, O, bP, bQ, A, P, bR, Q, R, al, bS, am, an, C i
	var bT, bU, ao, bV, bW, bX, T, U, D, ap, V, bY, aq, bZ, ar, as i
	var b0, b1, b2, g, h, b3, b4, at, b5, au, av, b6, b7, b8, b9, W i
	var ca, cb, cc, cd, ce, aw, cf, cg, ch, ci, cj, ck, cl, X i
	var cm, cn, co, cp, cq j
	_, _, _, _, _, _, _, _, _, _, _ = aJ, aM, aS, aV, aX, aZ, ba, be, bg, bo, bq
	Y = 0
	ax = m.G0
	c = ax - 160
	m.G0 = c
	r = Y
	E = Y
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(ay) <= u(r) {
		goto o
	}
	az = *I(p.Add(a, v(u(l0))+4))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+r<<2)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aC = Fn22967(m, aB+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto f
	}
	d = Fn9646(m, c+48, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	aF = Fn22967(m, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto p
	}
	e = Fn9646(m, c+36, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto q
	}
	F = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	aJ = base.B2i32(s < F)
	if s < F {
		goto r
	}
	aa = d
s:
	aK = *I(p.Add(a, v(u(c))+52))
	if s < F {
		goto t
	}
	ab = s
u:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = i(*S(p.Add(a, v(u(c))+47)))
	aM = base.B2i32(t < 0)
	if t < 0 {
		goto v
	}
	ac = e
w:
	aN = *I(p.Add(a, v(u(c))+40))
	if t < 0 {
		goto x
	}
	ad = t
y:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 112, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i, i, i) i)(m, Z, aa, ab, ac, ad)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto z
	}
	if aQ != 0 {
		goto A
	}
	ae = 0
	*B(p.Add(a, v(u(c))+32)) = b(ae)
	*I(p.Add(a, v(u(c))+28)) = ae
	*I(p.Add(a, v(u(c))+24)) = 15060140
	*J(p.Add(a, v(u(c))+16)) = 0
	aS = Fn28764(m, c+16, 1476054, 8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		g = d
		h = e
		goto a
	}
	aU = *I(p.Add(a, u(d)))
	w = i(*S(p.Add(a, v(u(c))+59)))
	aV = base.B2i32(w < 0)
	if w < 0 {
		goto B
	}
	af = d
C:
	aW = *I(p.Add(a, v(u(c))+52))
	if w < 0 {
		goto D
	}
	ag = w
E:
	aX = Fn28764(m, c+16, af, ag)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		g = d
		h = e
		goto a
	}
	aZ = Fn28764(m, c+16, 1021240, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		g = d
		h = e
		goto a
	}
	G = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = G
	*I(p.Add(a, v(u(c))+64)) = G
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(a1)
	a2 = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(c))+68)) = a2
	*I(p.Add(a, v(u(c))+60)) = c + G
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 144, 4)))
	x = m.T0[a4].(func(*base.Module, i, i) i)(m, l3, c+60)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *I(p.Add(a, u(l3)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 84, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto F
	}
	ba = Fn28764(m, c+16, 1498852, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	be = Fn28764(m, c+16, bc, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = Fn28764(m, c+16, 1498852, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
g:
	bq = Fn28764(m, c+16, 1554748, 2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	bU = i(*B(p.Add(a, v(u(c))+76)))
	if bU != 1 {
		goto G
	}
	ao = 0
	*I(p.Add(a, v(u(c))+72)) = ao
	*B(p.Add(a, v(u(c))+76)) = b(ao)
	bV = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, bV)
	a = m.M
G:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 52, 4)))
	T = 3126
	U = 0
	D = -40
H:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[6]))), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[7]))), 0, 4)))
	if T < V {
		goto h
	}
	if ap+V <= T {
		goto h
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 4, 4)))
	aq = 2
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY+(T-V)<<(uint(aq)%32)+U<<(uint(aq)%32))), 0, 4)))
	as = bZ
I:
	b0 = Fn11009(m, c+16)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		g = d
		h = e
		goto a
	}
	*I(p.Add(a, u(c))) = b0
	Fn25222(m, l1, 1, 3126, as, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		g = d
		h = e
		goto a
	}
	ce = i(*B(p.Add(a, v(u(c))+32)))
	if ce != 1 {
		goto J
	}
	aw = 0
	*I(p.Add(a, v(u(c))+28)) = aw
	*B(p.Add(a, v(u(c))+32)) = b(aw)
	cf = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, cf)
	a = m.M
J:
	cg = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < cg {
		goto K
	}
	ch = *I(p.Add(a, u(e)))
	ci = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
K:
	cj = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < cj {
		goto L
	}
	ck = *I(p.Add(a, u(d)))
	cl = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
L:
	X = 0
i:
	m.G0 = c + 160
	return X
d:
	ca = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < cb {
		goto M
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cd = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
j:
	return 0
k:
	b6 = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < b7 {
		goto N
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	b9 = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	W = au
	goto d
a:
	b3 = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if b4 != 1 {
		goto O
	}
	at = 0
	*I(p.Add(a, v(u(c))+28)) = at
	*B(p.Add(a, v(u(c))+32)) = b(at)
	b5 = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, b5)
	a = m.M
O:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	au = g
	av = h
	goto k
o:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	H = *I(p.Add(a, v(u(l))+4))
	if u(bB-H) < 432 {
		goto P
	}
	*I(p.Add(a, v(u(l))+4)) = H + 432
	f = H
Q:
	if f == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = 1
	*I(p.Add(a, v(u(f))+4)) = l3
	*I(p.Add(a, u(f))) = 10274300
	K = f + 24
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = bF
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l2+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+36)), 0, 4))) = bG
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 8))) = cn
	bH = *I(p.Add(a, u(l2)))
	switch bH {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	default:
	}
c:
	n = *I(p.Add(a, v(u(l1))+12))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	L = *I(p.Add(a, v(u(n))+4))
	if u(bJ-L) < 8 {
		goto V
	}
	*I(p.Add(a, v(u(n))+4)) = L + 8
	o = L
W:
	if o == 0 {
		goto e
	}
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = ai
	*I(p.Add(a, u(o))) = f
	q = *I(p.Add(a, v(u(l0))+8))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q != bN {
		C = q
		goto l
	}
	aj = q << 1
	ak = 20
	if u(ak) < u(aj) {
		goto X
	}
	y = ak
Y:
	if u(y) <= u(q) {
		C = q
		goto l
	}
	z = *I(p.Add(a, u(l0)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	N = *I(p.Add(a, v(u(z))+4))
	O = y << 2
	if u(bO-N) < u(O) {
		goto Z
	}
	*I(p.Add(a, v(u(z))+4)) = N + O
	A = N
aa:
	if A == 0 {
		goto e
	}
	P = *I(p.Add(a, v(u(l0))+8))
	if P == 0 {
		goto ab
	}
	bR = *I(p.Add(a, v(u(l0))+4))
	Q = bR
	R = A
	al = P
ac:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = bS
	am = 4
	an = al + -1
	if an != 0 {
		Q = Q + am
		R = R + am
		al = an
		goto ac
	}
ab:
	*I(p.Add(a, v(u(l0))+12)) = y
	*I(p.Add(a, v(u(l0))+4)) = A
	C = P
l:
	*I(p.Add(a, v(u(l0))+8)) = C + 1
	bT = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bT+C<<2)), 0, 4))) = o
	X = ai
	goto i
f:
	goto j
p:
	W = d
	goto d
q:
	W = d
	goto d
z:
	au = d
	av = e
	goto k
r:
	aa = aI
	goto s
t:
	ab = aK
	goto u
v:
	ac = aL
	goto w
x:
	ad = aN
	goto y
A:
	bv = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < bv {
		goto ad
	}
	bw = *I(p.Add(a, u(e)))
	bx = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
ad:
	by = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < by {
		goto ae
	}
	bz = *I(p.Add(a, u(d)))
	bA = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
ae:
	r = r + 1
	E = e
	goto n
B:
	af = aU
	goto C
D:
	ag = aW
	goto E
b:
	bs = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if bt != 1 {
		goto af
	}
	ah = 0
	*I(p.Add(a, v(u(c))+72)) = ah
	*B(p.Add(a, v(u(c))+76)) = b(ah)
	bu = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, bu)
	a = m.M
af:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	g = d
	h = e
	goto a
F:
	bi = *I(p.Add(a, u(l3)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 84, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 2 {
		goto g
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bo = Fn28764(m, c+16, bm, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	goto g
P:
	bC = Fn52150(m, l, 432)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		f = bC
		goto Q
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		g = l
		h = E
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = 1
	goto i
U:
	base.MemoryCopy(m, f+40, l2+16, i(392))
	goto c
T:
	base.MemoryCopy(m, f+40, l2+16, i(200))
	goto c
S:
	base.MemoryCopy(m, f+40, l2+16, i(228))
	goto c
R:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4))) = bI
	goto c
V:
	bK = Fn52150(m, n, 8)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		o = bK
		goto W
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		g = n
		h = E
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	y = aj
	goto Y
Z:
	bP = Fn52150(m, z, O)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto j
	}
	A = bP
	goto aa
m:
	as = 433701
	goto I
h:
	ar = D + 4
	if ar != 0 {
		U = ap + U
		D = ar
		goto H
	}
	goto m
	goto m
}
func Fn22245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, H, b, K, t, c, L, w, h, N, O, P, Q, R, T, U i
	var V, W, X, Y, x, Z, aa, y, z, ab, d, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, A, aq, ar, B, C, as, e i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, l, aH i
	var D, aI, aJ, E, F, aK, f, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, G, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, q, bB, bC i
	var bD, bE, bF, r, bG, bH, bI, n, bJ, bK, bL, s, bM, bN i
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY j
	o = 0
	H = m.G0
	b = H - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 10836904
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = o
	*I(p.Add(a, v(u(b))+116)) = o
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(b))+120)) = K
	*I(p.Add(a, v(u(b))+112)) = b + 116
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	t = b + 112
	c = Fn9646(m, b+40, 10267273)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	w = 16
	h = Fn52206(m, w, w)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	if h == 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bO
	*I(p.Add(a, u(h))) = 9823668
	*I(p.Add(a, v(u(h))+4)) = 0
o:
	P = Fn28845(m, b+104, c, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto p
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	if P != 0 {
		s = 1
		goto f
	}
	*I(p.Add(a, v(u(b))+84)) = 9823728
	x = 0
	*I(p.Add(a, v(u(b))+88)) = x
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if aa < x {
		goto r
	}
	y = l0 + 32
s:
	z = Fn9646(m, b+92, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	d = Fn9646(m, b+40, 10267283)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(b))+84))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, b+84)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	ah = Fn28845(m, b+104, d, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < an {
		goto t
	}
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
t:
	if ah != 0 {
		n = 1
		goto h
	}
	*I(p.Add(a, v(u(b))+64)) = 9823728
	A = 0
	*I(p.Add(a, v(u(b))+68)) = A
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if ar < A {
		goto u
	}
	B = l0 + 44
v:
	C = Fn9646(m, b+72, B)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	e = Fn9646(m, b+40, 10267288)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	au = *I(p.Add(a, v(u(b))+64))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 24, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, b+64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto i
	}
	ay = Fn28845(m, b+104, e, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto i
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aE {
		goto w
	}
	aF = *I(p.Add(a, u(e)))
	aG = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
w:
	if ay != 0 {
		r = 1
		goto x
	}
	*I(p.Add(a, v(u(b))+40)) = 10836904
	l = 0
	*I(p.Add(a, v(u(b))+44)) = l
	*I(p.Add(a, v(u(b))+60)) = l
	*I(p.Add(a, v(u(b))+52)) = l
	aH = *I(p.Add(a, k[8]))
	*I(p.Add(a, v(u(b))+56)) = aH
	*I(p.Add(a, v(u(b))+48)) = b + 52
	*I(p.Add(a, v(u(b))+24)) = l
	*I(p.Add(a, v(u(b))+20)) = 9823728
	D = b + 48
	aI = *I(p.Add(a, v(u(l0))+12))
	aJ = i(*S(p.Add(a, v(u(l0))+23)))
	if aJ < 0 {
		goto y
	}
	E = l0 + 12
z:
	F = Fn9646(m, b+28, E)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto j
	}
	f = Fn9646(m, b+8, 10267258)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(b))+20))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 24, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, b+20)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto k
	}
	aQ = Fn28845(m, b+40, f, aO)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto k
	}
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aW {
		goto A
	}
	aX = *I(p.Add(a, u(f)))
	aY = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
A:
	G = 1
	if aQ != 0 {
		q = G
		goto l
	}
	g = Fn9646(m, b+8, 10267264)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(b))+104))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 24, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, b+104)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto m
	}
	a4 = Fn28845(m, b+40, g, a2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto m
	}
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ba {
		goto B
	}
	bb = *I(p.Add(a, u(g)))
	bc = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
B:
	if a4 != 0 {
		q = G
		goto l
	}
	bd = *I(p.Add(a, v(u(b))+40))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 24, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, b+40)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn28845(m, l1, l0, bf)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	q = bh
l:
	bB = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < bB {
		goto C
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bD = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
C:
	bE = *I(p.Add(a, v(u(b))+52))
	Fn15689(m, D, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto e
	}
	r = q
x:
	bG = i(*S(p.Add(a, v(u(b))+83)))
	if -1 < bG {
		n = r
		goto h
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bI = *I(p.Add(a, v(u(b))+80))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
	n = r
h:
	bJ = i(*S(p.Add(a, v(u(b))+103)))
	if -1 < bJ {
		s = n
		goto f
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bL = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
	s = n
f:
	bM = *I(p.Add(a, v(u(b))+116))
	Fn15689(m, t, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	m.G0 = b + 128
	return s
b:
	by = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	Fn15689(m, t, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto e
	}
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
e:
	return 0
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	R = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < T {
		goto D
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto b
r:
	y = Z
	goto s
c:
	bu = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 103, 1))))
	if -1 < bv {
		goto E
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bx = *I(p.Add(a, v(u(b))+100))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
g:
	aj = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ak {
		goto F
	}
	al = *I(p.Add(a, u(d)))
	am = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto c
u:
	B = aq
	goto v
d:
	bq = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < br {
		goto G
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bt = *I(p.Add(a, v(u(b))+80))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto c
i:
	aA = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aB {
		goto H
	}
	aC = *I(p.Add(a, u(e)))
	aD = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
j:
	bn = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	Fn15689(m, D, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto d
	}
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto d
y:
	E = aI
	goto z
a:
	bj = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < bk {
		goto I
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bm = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto j
k:
	aS = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aT {
		goto J
	}
	aU = *I(p.Add(a, u(f)))
	aV = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
m:
	a6 = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a7 {
		goto K
	}
	a8 = *I(p.Add(a, u(g)))
	a9 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
}
func Fn22364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var bl, f, K, L, ab, ac, aC, aD, aE, C, j, aF, bm, bn, bo, bp i
	var bq, D, ad, ae, aG, af, aH, aI, aJ, E, k, aK, br, bs, bt, bu i
	var bv, N, aL, aM, aN, s, T, O, ag, ah, bw, ai, U, aO, aj, aP i
	var ak, V, al, y, am, aQ, W, aR, bx, X, Y, an, ao, aS, aT, aU i
	var F, l, aV, by, bz, bA, bB, bC, q, ap, aW, aX, aY, aq, Z, aZ i
	var a0, a1, a2, G, aa, g, d, c, bD, a3, a4, bE, bF, bG, a5, ar i
	var t, bH, a6, bI, bJ, bK, as, bL, a7, at, au, av, P, bM, bN, bO i
	var bP, bQ, bR, a8, z, aw, a9, ax, Q, bS, bT, bU, bV, bW, bX, ba i
	var e, A, bb, bc, ay, w, x, bd, be, bf, bg, bh, bi, az, bY, n i
	var o, r, R, S, bj, bk, bZ, aA, aB, h i
	bl = m.G0
	f = bl - 16
	m.G0 = f
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if l4 == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
w:
	if l8 != 0 {
		goto x
	}
	s = l1
	T = K
	O = L
y:
	if s == 0 {
		goto z
	}
	ag = s * 28
	ah = Fn13858(m, l0+4, ag)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ah
	ai = 1
	if ah == 0 {
		h = ai
		goto a
	}
	if ag == 0 {
		goto B
	}
	base.MemoryFill(m, ah, i(0), ag)
B:
	U = i(u(s+7) >> 3)
	if u(O) < u(U) {
		h = ai
		goto a
	}
	if O == U {
		h = ai
		goto a
	}
	aO = *I(p.Add(a, u(l2)))
	aj = 1
	aP = T + U
	ak = aP + aj
	*I(p.Add(a, v(u(f))+12)) = ak
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if l5 != 0 {
		goto C
	}
	if V == 0 {
		h = aj
		goto a
	}
C:
	if l3 == 0 {
		goto D
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(base.B2i32(V != 0))
D:
	al = O + (U ^ -1)
	if V == 0 {
		a0 = ak
		a1 = al
		goto E
	}
	if u(al) < 2 {
		h = aj
		goto a
	}
	y = aO + 20
	am = ak
	aQ = al
	W = 1
F:
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	bx = i(u(aR) >> 15)
	*B(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 1))) = b(bx)
	*I(p.Add(a, base.MemoryEA(m, v(u(y+-16)), 0, 4))) = aR & 32767
	X = am + 2
	*I(p.Add(a, v(u(f))+12)) = X
	Y = aQ + -2
	if l8 == 0 {
		goto G
	}
	if Y == 0 {
		goto g
	}
	an = 1
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if ao == 253 {
		goto H
	}
	aS = 9
I:
	if ao == 252 {
		goto J
	}
	aT = aS
K:
	if u(ao) < 252 {
		goto L
	}
	aU = aT
M:
	if u(Y) < u(aU) {
		h = an
		goto a
	}
	F = f + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if 250 < u(aV) {
		goto N
	}
	*I(p.Add(a, u(F))) = l + 1
	by = i(*B(p.Add(a, u(l))))
	q = by
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4))) = q
	ap = *I(p.Add(a, v(u(f))+12))
	aW = X - ap + Y
	if u(aW) < u(q) {
		h = an
		goto a
	}
	if q != 0 {
		goto O
	}
	aX = 0
P:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aX
	aY = ap + q
	*I(p.Add(a, v(u(f))+12)) = aY
	aq = aY
	Z = aW - q
Q:
	if u(s) <= u(W) {
		goto R
	}
	aZ = 1
	if u(aZ) < u(Z) {
		y = y + 28
		am = aq
		aQ = Z
		W = W + aZ
		goto F
	}
R:
	if u(W) < u(s) {
		goto g
	}
	a0 = aq
	a1 = Z
E:
	a2 = 0
	G = a2
	aa = a2
	g = aO
	d = a0
	c = a1
S:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+i(u(G)>>3))), 0, 1))))
	a3 = i(1) << (uint(G&7) % 32) & bD
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(base.B2i32(a3 != a4))
	if a3 == a4 {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 8))) = 0
	if l4 != 0 {
		goto q
	}
	R = d
	S = c
n:
	bj = G + 1
	if s != bj {
		G = bj
		aa = aa + 4
		g = g + 28
		d = R
		c = S
		goto S
	}
	aA = R
	aB = S
r:
	if l4 == 0 {
		goto s
	}
	if l8 == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = s
s:
	*I(p.Add(a, u(l7))) = aB
	*I(p.Add(a, u(l6))) = aA
	h = 0
a:
	m.G0 = f + 16
	return h
g:
	h = 1
	goto a
x:
	if L == 0 {
		goto g
	}
	ab = 1
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ac == 253 {
		goto U
	}
	aC = 9
V:
	if ac == 252 {
		goto W
	}
	aD = aC
X:
	if u(ac) < 252 {
		goto Y
	}
	aE = aD
Z:
	if u(L) < u(aE) {
		h = ab
		goto a
	}
	C = f + 12
	j = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if 250 < u(aF) {
		goto aa
	}
	*I(p.Add(a, u(C))) = j + 1
	bm = i(*B(p.Add(a, u(j))))
	D = bm
i:
	ad = *I(p.Add(a, v(u(f))+12))
	ae = K - ad + L
	if l9 == 0 {
		aM = ad
		aN = ae
		goto ab
	}
	if ae == 0 {
		h = ab
		goto a
	}
	aG = 1
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if af == 253 {
		goto ac
	}
	aH = 9
ad:
	if af == 252 {
		goto ae
	}
	aI = aH
af:
	if u(af) < 252 {
		goto ag
	}
	aJ = aI
ah:
	if u(ae) < u(aJ) {
		h = aG
		goto a
	}
	E = f + 12
	k = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if 250 < u(aK) {
		goto ai
	}
	*I(p.Add(a, u(E))) = k + 1
	br = i(*B(p.Add(a, u(k))))
	N = br
j:
	if N != 1 {
		h = 1
		goto a
	}
	aL = *I(p.Add(a, v(u(f))+12))
	aM = aL
	aN = L + K - aL
ab:
	if 65535 < u(D) {
		h = 1
		goto a
	}
	s = D
	T = aM
	O = aN
	goto y
U:
	aC = 4
	goto V
W:
	aD = 3
	goto X
Y:
	aE = ab
	goto Z
aa:
	switch aF + -251 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*I(p.Add(a, u(C))) = j + 9
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 4)))
	D = bq
	goto i
al:
	*I(p.Add(a, u(C))) = j + 4
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 2))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 3, 1))))
	D = bo | bp<<16
	goto i
ak:
	*I(p.Add(a, u(C))) = j + 3
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 2))))
	D = bn
	goto i
aj:
	*I(p.Add(a, u(C))) = j + 1
	D = -1
	goto i
ac:
	aH = 4
	goto ad
ae:
	aI = 3
	goto af
ag:
	aJ = aG
	goto ah
ai:
	switch aK + -251 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	*I(p.Add(a, u(E))) = k + 9
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 4)))
	N = bv
	goto j
ao:
	*I(p.Add(a, u(E))) = k + 4
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 2))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	N = bt | bu<<16
	goto j
an:
	*I(p.Add(a, u(E))) = k + 3
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 2))))
	N = bs
	goto j
am:
	*I(p.Add(a, u(E))) = k + 1
	N = -1
	goto j
z:
	bk = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = bk
	if l3 == bk {
		goto ap
	}
	bZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bZ)
ap:
	aA = T
	aB = O
	goto r
A:
	return 0
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 0
	aq = X
	Z = Y
	goto Q
H:
	aS = 4
	goto I
J:
	aT = 3
	goto K
L:
	aU = an
	goto M
N:
	switch aV + -251 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	default:
	}
	*I(p.Add(a, u(F))) = l + 9
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 4)))
	q = bC
	goto h
as:
	*I(p.Add(a, u(F))) = l + 4
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 2))))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	q = bA | bB<<16
	goto h
ar:
	*I(p.Add(a, u(F))) = l + 3
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 2))))
	q = bz
	goto h
aq:
	*I(p.Add(a, u(F))) = l + 1
	q = -1
	goto h
O:
	aX = ap
	goto P
b:
	switch r + -15 {
	case 0:
		aA = n
		aB = o
		goto r
	case 1:
		h = ar
		goto a
	case 2:
		R = n
		S = o
		goto n
	default:
	}
	if r != 0 {
		h = ar
		goto a
	}
	R = n
	S = o
	goto n
k:
	*I(p.Add(a, v(u(f))+8)) = 0
	switch t {
	case 0, 7, 10, 11, 12:
		goto t
	case 1:
		goto at
	case 2:
		goto au
	case 3, 4:
		goto av
	case 5, 8:
		goto aw
	case 6, 9:
		goto ax
	default:
	}
	if t == 246 {
		goto t
	}
ax:
	P = f + 8
	if c == 0 {
		goto e
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	switch bM + -252 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto e
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 1
	bR = i(*B(p.Add(a, u(d))))
	z = bR
l:
	aw = *I(p.Add(a, v(u(f))+8))
	a9 = c - aw
	if u(z) < u(a9) {
		goto aB
	}
	ax = a9
aC:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = ax
	if z|aw != 0 {
		w = ax
		x = aw
		goto c
	}
d:
	n = d
	o = c
	r = 1
	goto b
q:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = bL + 1
	R = d
	S = c
	goto n
T:
	if V != 0 {
		goto aD
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 36, 4)))
	if u(bE) <= u(G) {
		goto g
	}
	bF = *I(p.Add(a, v(u(l5))+24))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+aa)), 0, 4)))
	a5 = bG + 236
aE:
	ar = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if t == 244 {
		h = ar
		goto a
	}
	if l5 == 0 {
		goto k
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 36, 4)))
	if u(bH) <= u(G) {
		goto k
	}
	a6 = *I(p.Add(a, v(u(l5))+24))
	if a6 == 0 {
		goto k
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(a6+aa)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 260, 4)))
	if bJ != 6 {
		goto k
	}
	bK = base.B2i32(u(t+-249) < 6)
	if u(t+-249) < 6 {
		goto aF
	}
	as = 1
aG:
	if l4 == 0 {
		n = d
		o = c
		r = as
		goto b
	}
	if bK == 0 {
		n = d
		o = c
		r = as
		goto b
	}
	goto q
aD:
	a5 = g + 4
	goto aE
aF:
	as = 17
	goto aG
u:
	bg = d + be
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = bg
	bh = c - bf
	bi = bg + bd
	az = 0
	if l4 == az {
		n = bi
		o = bh
		r = az
		goto b
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = bY + 1
	n = bi
	o = bh
	r = az
	goto b
c:
	bd = w
	be = x
	bf = x + w
	goto u
o:
	w = ay
	x = 0
	goto c
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = e
	w = e
	x = A
	goto c
aI:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = e
	bc = 1
	switch e + -8 {
	case 0, 4:
		w = e
		x = A
		goto c
	case 1, 2, 3:
		n = d
		o = c
		r = bc
		goto b
	default:
	}
	if e == 0 {
		w = e
		x = A
		goto c
	}
	n = d
	o = c
	r = bc
	goto b
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = e
	bd = e
	be = A
	bf = bb
	goto u
t:
	Q = f + 8
	if c == 0 {
		goto f
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	switch bS + -252 {
	case 0:
		goto aJ
	case 1:
		goto aK
	case 2:
		goto aL
	case 3:
		goto f
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 1
	bX = i(*B(p.Add(a, u(d))))
	e = bX
m:
	A = *I(p.Add(a, v(u(f))+8))
	if e|A == 0 {
		goto p
	}
	bb = A + e
	if u(c) < u(bb) {
		goto p
	}
	switch t + -7 {
	case 0, 5:
		goto aM
	case 1, 2:
		goto p
	case 3:
		goto aN
	case 4:
		goto aI
	default:
	}
	if t == 0 {
		goto v
	}
	if t == 246 {
		goto v
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = e
	goto d
aw:
	av = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = av
	if u(av) <= u(c) {
		ay = av
		goto o
	}
	goto d
av:
	au = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = au
	if u(au) <= u(c) {
		ay = au
		goto o
	}
	goto d
au:
	at = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = at
	if u(c) < u(at) {
		goto d
	}
	ay = at
	goto o
at:
	a7 = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = a7
	if c != 0 {
		w = a7
		x = 0
		goto c
	}
	n = d
	o = 0
	r = 1
	goto b
e:
	a8 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = a8
	z = a8
	goto l
aA:
	if u(c) <= 8 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 9
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	z = bQ
	goto l
az:
	if u(c) <= 3 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 4
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	z = bO | bP<<16
	goto l
ay:
	if u(c) <= 2 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = 3
	bN = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	z = bN
	goto l
aB:
	ax = z
	goto aC
aM:
	if 13 < u(e) {
		goto aO
	}
	if i(1)<<(uint(e)%32)&10385 != 0 {
		goto aH
	}
aO:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = e
	goto d
aN:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = e
	if e&-5 != 0 {
		goto d
	}
	w = e
	x = A
	goto c
f:
	ba = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ba
	e = ba
	goto m
aL:
	if u(c) <= 8 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 9
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	e = bW
	goto m
aK:
	if u(c) <= 3 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 4
	bU = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	e = bU | bV<<16
	goto m
aJ:
	if u(c) <= 2 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 3
	bT = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	e = bT
	goto m
}
func Fn25174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, c, f, q, aj, ak, al, am, an, w, C, D, ao, ap, aq, E i
	var ar, as, at, au, av, F, d, G, K, L, N, aw, ax, ay, az, aA i
	var O, r, aB, aC, aD, aE, P, aF, aG, aH, aI, Q, s, R, aJ, aK i
	var S, T, aL, aM, x, aN, aO, V, aP, aQ, aR, aS, aT, g, y, aU i
	var aV, aW, aX, W, aY, aZ, a0, a1, X, a2, a3, a4, a5, z, Y, e i
	var Z, a6, a7, a8, aa, a9, ba, bb, ab, bc, n, bd, be, bf, bg, bh i
	var bi, bj, bk, bl, bm, bn, bo, bp, ac, t, bq, br, bs, bt, bu, o i
	var bv, bw, bx, by, bz, ad, bA, bB, bC, ae, af, l i
	var ag, bD, bE, bF, bG, bH, A, bI, bJ, bK, ah j
	_, _, _, _, _, _, _, _ = am, au, ay, aH, aR, a4, ba, bk
	ai = m.G0
	c = ai - 2784
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2772, 4))) = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	q = Fn25539(m, c+1272)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+1024)) = q
	ak = Fn25475(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if ak == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l1))+1024)) = f
	am = Fn25468(m, q)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	l = 0
c:
	m.G0 = c + 2784
	return l
a:
	return 0
h:
	z = 0
	*I(p.Add(a, v(u(g))+1084)) = z
	Y = *I(p.Add(a, v(u(c))+2772))
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 6337, 1))) = b(aA)
	*I(p.Add(a, v(u(Y))+1024)) = f
	e = *I(p.Add(a, v(u(c))+224))
	Z = *I(p.Add(a, u(d)))
	if Z == z {
		goto i
	}
	Fn9058(m, Z)
	a = m.M
	a6 = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, a6)
	a = m.M
	a7 = *I(p.Add(a, v(u(d))+8))
	Fn9058(m, a7)
	a = m.M
i:
	a8 = i(*B(p.Add(a, v(u(c))+244)))
	if a8 != 1 {
		goto j
	}
	aa = 0
	*I(p.Add(a, v(u(c))+240)) = aa
	*B(p.Add(a, v(u(c))+244)) = b(aa)
	a9 = *I(p.Add(a, v(u(c))+228))
	Fn9058(m, a9)
	a = m.M
j:
	ba = Fn25468(m, q)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aL|base.B2i32(e == 0) != 0 {
		l = z
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	if ab == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4))) = ab
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4))) = bc
k:
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1280)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1288)), 0, 8))) = A
	n = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+1296)), 0, 2))) = h(n)
	*J(p.Add(a, v(u(c))+1272)) = A
	bd = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+1300)) = bd
	*I(p.Add(a, v(u(c))+44)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2776, 4))) = n
	*I(p.Add(a, v(u(c))+236)) = c + 2776
	*I(p.Add(a, v(u(c))+232)) = c + 1272
	*I(p.Add(a, v(u(c))+228)) = c + 44
	*I(p.Add(a, v(u(c))+64)) = n
	*I(p.Add(a, v(u(c))+60)) = 14768
	be = *I(p.Add(a, u(l2)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 300, 4)))
	bI = *J(p.Add(a, v(u(c))+60))
	*J(p.Add(a, v(u(c))+16)) = bI
	bg = m.T0[bf].(func(*base.Module, i, i, i, i) i)(m, l2, c+16, 3, c+228)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		l = n
		goto c
	}
	*I(p.Add(a, v(u(c))+60)) = c + 1272
	*I(p.Add(a, v(u(c))+232)) = 0
	*I(p.Add(a, v(u(c))+228)) = 14769
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 300, 4)))
	bJ = *J(p.Add(a, v(u(c))+228))
	*J(p.Add(a, v(u(c))+8)) = bJ
	bk = m.T0[bj].(func(*base.Module, i, i, i, i) i)(m, e, c+8, 1, c+60)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if l3 != 0 {
		goto l
	}
	bm = *I(p.Add(a, u(e)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 248, 4)))
	m.T0[bn].(func(*base.Module, i))(m, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
l:
	bp = *I(p.Add(a, v(u(l1))+1016))
	ac = 0
	*I(p.Add(a, v(u(l1))+1016)) = ac
	t = *I(p.Add(a, v(u(l1))+1024))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 76, 4)))
	*I(p.Add(a, v(u(t))+76)) = l0
	bK = j(*U(p.Add(a, v(u(l0))+468)))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 912, 8)))
	*J(p.Add(a, v(u(t))+912)) = j(1)<<(uint(bK)%64) | ah
	*I(p.Add(a, v(u(c))+1272)) = e
	br = *I(p.Add(a, u(e)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 44, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i, i) i)(m, e, l1, c+1272)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		l = ac
		goto c
	}
	o = *I(p.Add(a, v(u(c))+1272))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 98, 1))))
	if bv == 243 {
		goto m
	}
	ae = o
n:
	*I(p.Add(a, v(u(l1))+1016)) = bp
	af = *I(p.Add(a, v(u(l1))+1024))
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 912, 8))) = ah
	*I(p.Add(a, v(u(af))+76)) = bq
	l = ae
	goto c
d:
	a3 = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = Fn25468(m, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
g:
	if l3 == 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 580, 4)))
	if w == 0 {
		goto f
	}
	C = w + 4
	D = w
o:
	ao = *I(p.Add(a, v(u(l1))+1024))
	ap = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 952, 1))) = b(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = 0
	*B(p.Add(a, v(u(c))+244)) = b(E)
	*I(p.Add(a, v(u(c))+240)) = 1024
	*I(p.Add(a, v(u(c))+236)) = aq
	*I(p.Add(a, v(u(c))+228)) = c + 245
	*I(p.Add(a, v(u(c))+232)) = E
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 220, 4)))
	m.T0[as].(func(*base.Module, i, i, i, i))(m, l2, l1, c+228, 1088)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	au = Fn9813(m, c+228, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = ag
	*J(p.Add(a, v(u(c))+192)) = ag
	*I(p.Add(a, v(u(c))+188)) = 1158
	F = 0
	*H(p.Add(a, v(u(c))+60)) = h(F)
	d = c + 196
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if G == F {
		goto p
	}
	Fn9058(m, G)
	a = m.M
	*I(p.Add(a, u(d))) = 0
p:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if K == 0 {
		goto q
	}
	Fn9058(m, K)
	a = m.M
	*I(p.Add(a, v(u(d))+4)) = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if L == 0 {
		goto r
	}
	Fn9058(m, L)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = 12884901889
	N = 0
	*I(p.Add(a, v(u(c))+224)) = N
	*B(p.Add(a, v(u(c))+220)) = b(N)
	aw = *I(p.Add(a, v(u(c))+228))
	ax = *I(p.Add(a, v(u(c))+232))
	ay = Fn25465(m, c+64, l1, aw, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	O = 1
	*B(p.Add(a, v(u(l1))+v(k[9]))) = b(O)
	r = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 76, 4))) = l0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 4)))
	*I(p.Add(a, v(u(r))+64)) = aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 1108, 4))) = aC
	aD = *I(p.Add(a, v(u(f))+1084))
	*I(p.Add(a, v(u(r))+1084)) = aD
	aE = i(*B(p.Add(a, v(u(f))+1022)))
	P = aE & O
	*B(p.Add(a, v(u(c))+162)) = b(P)
	if P == 0 {
		T = l1
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2776, 4))) = c + 2772
	*I(p.Add(a, v(u(c))+48)) = 0
	*I(p.Add(a, v(u(c))+44)) = 14766
	aF = *I(p.Add(a, u(l2)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 300, 4)))
	bD = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+32)) = bD
	aH = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, l2, c+32, 2, c+2776)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(c))+2772))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1024, 4)))
	R = *I(p.Add(a, v(u(f))+440))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 440, 4))) = R
	aJ = *I(p.Add(a, v(u(f))+432))
	*I(p.Add(a, v(u(s))+432)) = aJ
	aK = *I(p.Add(a, v(u(f))+436))
	if R != 0 {
		goto t
	}
	S = s + 432
u:
	*I(p.Add(a, v(u(s))+436)) = S
	T = Q
s:
	aL = Fn26114(m, T, c+60, D)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+224))
	if x == 0 {
		goto v
	}
	*J(p.Add(a, v(u(c))+52)) = 0
	aN = *I(p.Add(a, v(u(c))+2772))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 1024, 4)))
	V = aO + 432
	*I(p.Add(a, v(u(c))+48)) = V
	*I(p.Add(a, v(u(c))+44)) = V
	*I(p.Add(a, v(u(c))+40)) = c + 44
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2780, 4))) = 0
	*I(p.Add(a, v(u(c))+2776)) = 14767
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 300, 4)))
	bE = *J(p.Add(a, v(u(c))+2776))
	*J(p.Add(a, v(u(c))+24)) = bE
	aR = m.T0[aQ].(func(*base.Module, i, i, i, i) i)(m, x, c+24, 2, c+40)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
v:
	aT = *I(p.Add(a, v(u(c))+2772))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 1024, 4)))
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 1108, 4))) = y
	*B(p.Add(a, v(u(g))+952)) = b(y)
	*I(p.Add(a, v(u(g))+1084)) = y
	Fn25478(m, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *I(p.Add(a, v(u(g))+1084))
	Fn23201(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto h
f:
	C = l1 + 1736
	D = 0
	goto o
e:
	a0 = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 1))))
	if a1 != 1 {
		goto w
	}
	X = 0
	*I(p.Add(a, v(u(c))+240)) = X
	*B(p.Add(a, v(u(c))+244)) = b(X)
	a2 = *I(p.Add(a, v(u(c))+228))
	Fn9058(m, a2)
	a = m.M
	*J(p.Add(a, v(u(c))+228)) = 0
w:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto d
b:
	aX = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if W == 0 {
		goto x
	}
	Fn9058(m, W)
	a = m.M
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn9058(m, aY)
	a = m.M
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9058(m, aZ)
	a = m.M
x:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto e
t:
	S = aK
	goto u
m:
	bw = *I(p.Add(a, u(o)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 104, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, o)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ad = 0
	bA = Fn9863(m, o, l1, by, ad, ad)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		l = 0
		goto c
	}
	bC = *I(p.Add(a, v(u(c))+1272))
	ae = bC
	goto n
}
func Fn25743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, be, d, q, h, D, bf, at, bg, E, au, w, bh, bi, x, F i
	var av, G, bj, aw, H, e, bk, K, L, y, ax, ay, N, O, bl, az i
	var aA, aB, bm, bn, bo, aC, P, Q, bp, bq, R, br, aD, aE, c, bs i
	var aF, bt, o, aG, l, s, S, aH, bu, T, aI, U, bv, f, bw, V i
	var aJ, W, aK, X, bx, aL, aM, aN, by, aO, Y, Z, bz, z, aP, bA i
	var bB, aa, n, aQ, bC, aR, ab, ac, bD, g, aS, t, ad, bE, ae, af i
	var aT, aU, ag, r, bF, ah, aV, aW, ai, aj, bG, aX, aY, ak, bH, bI i
	var bJ, aZ, al, am, bK, an, ao, a0, a1, a2, bL, ap, bM, bN, a3, aq i
	var ar, bO, bP, bQ, bR, a4, as, bS, bT, a5, a6, bU, a7, a8, a9, ba i
	var bV, bb, bW, A, bc, bd i
	var bX, bY, bZ, b0, b1, b2, b3 j
	_ = bf
	C = l1
	be = m.G0
	d = be - 48
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = *I(p.Add(a, v(u(l0))+36))
	D = q - h
	bf = base.B2i32(q == h)
	if q == h {
		goto i
	}
	at = D<<2 + -1
j:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	E = *I(p.Add(a, v(u(l0))+48))
	au = bg + E
	if at != au {
		a4 = h
		as = au
		goto k
	}
	w = l0 + 32
	if u(E) < 16 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+48)) = E + -16
	*I(p.Add(a, v(u(l0))+36)) = h + 4
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = bh
	Fn25744(m, w, d+28)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
b:
	bP = *I(p.Add(a, v(u(l0))+48))
	bQ = *I(p.Add(a, v(u(l0))+52))
	bR = *I(p.Add(a, v(u(l0))+36))
	a4 = bR
	as = bP + bQ
k:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(a4+i(u(as)>>2)&1073741820)), 0, 4)))
	base.MemoryFill(m, bS+as&15<<12, i(0), i(4096))
	bT = *I(p.Add(a, v(u(l0))+52))
	a5 = bT + 1
	*I(p.Add(a, v(u(l0))+52)) = a5
	a6 = *I(p.Add(a, v(u(l0))+36))
	bU = *I(p.Add(a, v(u(l0))+48))
	a7 = bU + a5
	a8 = a6 + i(u(a7)>>2)&1073741820
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ba = a9 + a7&15<<12
	bV = *I(p.Add(a, v(u(l0))+40))
	if bV == a6 {
		goto m
	}
	bb = ba
n:
	if bb != a9 {
		A = ba
		goto o
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(a8+-4)), 0, 4)))
	A = bW + 65536
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[10]))), 0, 1))) = b(C)
	*I(p.Add(a, v(u(l0))+28)) = A
	bc = A + -4095
	*I(p.Add(a, v(u(l0))+20)) = bc
	*I(p.Add(a, v(u(l0))+24)) = bc
	m.G0 = d + 48
	if C == -1 {
		goto p
	}
	bd = C
q:
	return bd
i:
	at = 0
	goto j
l:
	x = *I(p.Add(a, v(u(l0))+44))
	F = *I(p.Add(a, v(u(l0))+32))
	av = x - F
	if u(av) <= u(D) {
		goto r
	}
	G = Fn9012(m, 65536)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if x == q {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = G
	*I(p.Add(a, v(u(l0))+40)) = q + 4
	goto b
a:
	return 0
r:
	aD = 1
	if x == F {
		goto t
	}
	aE = av >> (uint(aD) % 32)
u:
	c = Fn25745(m, d+8, aE, D>>2, w)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aF = Fn9012(m, 65536)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if o == aG {
		goto v
	}
	z = o
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = aF
	aP = z + 4
	*I(p.Add(a, v(u(c))+8)) = aP
	bA = *I(p.Add(a, v(u(l0))+40))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aa = bA
	n = aP
w:
	aQ = *I(p.Add(a, v(u(l0))+36))
	if aa != aQ {
		goto x
	}
	bZ = *J(p.Add(a, u(c)))
	bC = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, u(c))) = bC
	*I(p.Add(a, v(u(c))+4)) = aQ
	*J(p.Add(a, v(u(l0))+32)) = bZ
	b0 = *J(p.Add(a, v(u(l0))+40))
	b1 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(l0))+40)) = b1
	*J(p.Add(a, v(u(c))+8)) = b0
	aR = *I(p.Add(a, v(u(c))+4))
	ab = *I(p.Add(a, v(u(c))+8))
	if aR == ab {
		goto y
	}
	*I(p.Add(a, v(u(c))+8)) = ab + (aR-ab+3)&-4
y:
	ac = *I(p.Add(a, u(c)))
	if ac == 0 {
		goto z
	}
	bD = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, ac, bD-ac)
	a = m.M
z:
	goto b
s:
	if h != F {
		R = h
		goto A
	}
	aw = 1
	if q == h {
		goto B
	}
	H = (x - h) >> (uint(aw) % 32)
C:
	e = Fn25745(m, d+28, H, i(u(H+3)>>2), w)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	L = *I(p.Add(a, v(u(l0))+40))
	y = *I(p.Add(a, v(u(l0))+36))
	if L == y {
		aB = K
		goto D
	}
	ax = L - y
	ay = ax
	N = K
	O = y
E:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = bl
	az = 4
	aA = ay + -4
	if aA != 0 {
		ay = aA
		N = N + az
		O = O + az
		goto E
	}
	aB = K + ax
D:
	*I(p.Add(a, v(u(l0))+40)) = aB
	*I(p.Add(a, v(u(e))+8)) = L
	bX = *J(p.Add(a, u(e)))
	bm = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, u(e))) = bm
	*I(p.Add(a, v(u(e))+4)) = y
	*J(p.Add(a, v(u(l0))+32)) = bX
	bn = *I(p.Add(a, v(u(l0))+44))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = bo
	*I(p.Add(a, v(u(e))+12)) = bn
	aC = *I(p.Add(a, v(u(e))+4))
	P = *I(p.Add(a, v(u(e))+8))
	if aC == P {
		goto F
	}
	*I(p.Add(a, v(u(e))+8)) = P + (aC-P+3)&-4
F:
	Q = *I(p.Add(a, u(e)))
	if Q == 0 {
		goto G
	}
	bp = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, Q, bp-Q)
	a = m.M
G:
	bq = *I(p.Add(a, v(u(l0))+36))
	R = bq
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(R+-4)), 0, 4))) = G
	*I(p.Add(a, v(u(l0))+36)) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = G
	Fn25744(m, w, d+28)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
B:
	H = aw
	goto C
t:
	aE = aD
	goto u
c:
	bN = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if a3 == aq {
		goto H
	}
	*I(p.Add(a, v(u(c))+8)) = aq + (a3-aq+3)&-4
H:
	ar = *I(p.Add(a, u(c)))
	if ar == 0 {
		goto I
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, ar, bO-ar)
	a = m.M
I:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
e:
	bM = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if ap == 0 {
		goto J
	}
	Fn9018(m, ap, 65536)
	a = m.M
J:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto c
v:
	l = *I(p.Add(a, v(u(c))+4))
	s = *I(p.Add(a, u(c)))
	if u(l) <= u(s) {
		goto K
	}
	S = o - l
	aH = 2
	bu = base.I32_div_s((l-s)>>(uint(aH)%32)+1, i(-2))
	T = l + bu<<(uint(aH)%32)
	if o == l {
		goto f
	}
	if S == 0 {
		goto f
	}
	base.MemoryCopy(m, T, l, S)
f:
	*I(p.Add(a, v(u(c))+4)) = T
	z = T + S
	goto d
K:
	aI = 1
	if o == s {
		goto L
	}
	U = (o - s) >> (uint(aI) % 32)
M:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	f = Fn25745(m, d+28, U, i(u(U)>>2), bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		ap = aF
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if o == l {
		aN = V
		goto N
	}
	aJ = o - l
	W = V
	aK = aJ
	X = l
O:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = bx
	aL = 4
	aM = aK + -4
	if aM != 0 {
		W = W + aL
		aK = aM
		X = X + aL
		goto O
	}
	aN = V + aJ
N:
	*I(p.Add(a, v(u(f))+8)) = o
	bY = *J(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = s
	*I(p.Add(a, v(u(f))+4)) = l
	*J(p.Add(a, u(c))) = bY
	by = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, v(u(f))+12)) = aG
	*I(p.Add(a, v(u(c))+12)) = by
	aO = *I(p.Add(a, v(u(f))+4))
	Y = *I(p.Add(a, v(u(f))+8))
	if aO == Y {
		goto P
	}
	*I(p.Add(a, v(u(f))+8)) = Y + (aO-Y+3)&-4
P:
	Z = *I(p.Add(a, u(f)))
	if Z == 0 {
		goto Q
	}
	bz = *I(p.Add(a, v(u(f))+12))
	Fn9018(m, Z, bz-Z)
	a = m.M
Q:
	z = aN
	goto d
L:
	U = aI
	goto M
x:
	g = *I(p.Add(a, v(u(c))+4))
	aS = *I(p.Add(a, u(c)))
	if g == aS {
		goto R
	}
	an = g
	ao = n
g:
	a0 = -4
	a1 = an + a0
	*I(p.Add(a, v(u(c))+4)) = a1
	a2 = aa + a0
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4))) = bL
	aa = a2
	n = ao
	goto w
R:
	t = *I(p.Add(a, v(u(c))+12))
	if u(t) <= u(n) {
		goto S
	}
	ad = 2
	bE = base.I32_div_s((t-n)>>(uint(ad)%32)+1, ad)
	ae = n + bE<<(uint(ad)%32)
	af = n - g
	aT = ae - af
	if n == g {
		goto h
	}
	if af == 0 {
		goto h
	}
	base.MemoryCopy(m, aT, g, af)
h:
	*I(p.Add(a, v(u(c))+8)) = ae
	an = aT
	ao = ae
	goto g
S:
	aU = 1
	if t == g {
		goto T
	}
	ag = (t - g) >> (uint(aU) % 32)
U:
	r = Fn25745(m, d+28, ag, i(u(ag+3)>>2), bB)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		ap = 0
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if n == g {
		ak = ah
		goto V
	}
	aV = n - g
	aW = aV
	ai = ah
	aj = g
W:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = bG
	aX = 4
	aY = aW + -4
	if aY != 0 {
		aW = aY
		ai = ai + aX
		aj = aj + aX
		goto W
	}
	ak = ah + aV
V:
	*I(p.Add(a, v(u(c))+8)) = ak
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	*I(p.Add(a, v(u(c))+12)) = bH
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(c))) = bI
	*I(p.Add(a, u(r))) = aS
	bJ = *I(p.Add(a, v(u(d))+32))
	*I(p.Add(a, v(u(d))+32)) = g
	*I(p.Add(a, v(u(d))+36)) = n
	*I(p.Add(a, v(u(d))+40)) = t
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if aZ == al {
		goto X
	}
	*I(p.Add(a, v(u(r))+8)) = al + (aZ-al+3)&-4
X:
	am = *I(p.Add(a, u(r)))
	if am == 0 {
		goto Y
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	Fn9018(m, am, bK-am)
	a = m.M
Y:
	an = bJ
	ao = ak
	goto g
T:
	ag = aU
	goto U
m:
	bb = 0
	goto n
p:
	bd = 0
	goto q
}
func Fn25950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aV, c, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, N, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo i
	var bp, q, A, bq, O, br, bs, bt, bu, P, Q, bv, bw, w, bx, R i
	var by, T, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var bN, bO, bP, bQ, U, bR, bS, bT, V, bU, C, W, X, bV, bW, bX i
	var Y, Z, bY, e, aa, bZ, b0, b1, ab, b2, b3, f, ac, b4, b5, b6 i
	var b7, D, b8, ad, b9, E, ae, af, ca, cb, cc, ag, cd, s, ah, ce i
	var g, ai, cf, cg, ch, aj, ci, cj, h, ak, ck, cl, cm, x, cn, co i
	var y, al, cp, cq, cr, am, cs, F, an, ao, ct, cu, cv, ap, aq, cw i
	var k, ar, cx, cy, cz, cA, cB, l, as, cC, cD, cE, cF, G, cG, at i
	var cH, H, au, av, cI, cJ, cK, aw, cL, t, ax, cM, n, ay, cN, cO i
	var cP, az, cQ, cR, o, aA, cS, cT, cU, z, cV, cW, d i
	var r, cX, cY, K, cZ, L, c0, c1, c2, aB, c3, aC, aD, c4, c5, c6 j
	var aE, c7, c8, c9, aF, da, aG, db, aH, aI, dc, dd, de, aJ, df, dg j
	var dh, aK, di, aL, dj, aM, aN, dk, dl, dm, aO, dn, do, dp, aP, dq j
	var aQ, dr, aR, aS, ds, dt, du, aT, dv, dw, dx, aU, dy j
	_, _, _ = bo, bx, bz
	aV = m.G0
	c = aV - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l2
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 188, 4)))
	r = m.T0[aX].(func(*base.Module, i) j)(m, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 8)))
	if r&cX == 0 {
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 8)))
	if cY&r == 0 {
		goto c
	}
	K = Fn25953(m, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	a2 = *I(p.Add(a, u(l2)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 116, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 2 {
		goto f
	}
	a6 = *I(p.Add(a, u(l2)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 672, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 19 {
		goto f
	}
	ba = Fn25915(m, l2, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto c
	}
	bc = *I(p.Add(a, v(u(l1))+32))
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 8)))
	L = K & r
	if cZ&L == 0 {
		goto f
	}
	if L == r {
		goto d
	}
	bd = *I(p.Add(a, v(u(l1))+36))
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 8)))
	if base.B2i32(c0&L == 0) == 0 {
		goto d
	}
c:
	Fn25897(m, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(bQ)
	if l3 == 2 {
		goto k
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if bR == 100 {
		goto e
	}
	bS = Fn25880(m, l1, U)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 0 {
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if V == 0 {
		aD = 0
		goto l
	}
	bU = *I(p.Add(a, v(u(l1))+60))
	aB = 0
	C = bU
	W = V << 2
m:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 188, 4)))
	c3 = m.T0[bW].(func(*base.Module, i) j)(m, X)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aC = c3 | aB
	Y = W + -4
	if Y != 0 {
		aB = aC
		C = C + 4
		W = Y
		goto m
	}
	aD = aC
l:
	Z = *I(p.Add(a, v(u(l1))+36))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(bY)), 8, 8)))
	if c4&aD != 0 {
		D = Z
		goto n
	}
	e = *I(p.Add(a, v(u(l1))+36))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	bZ = *I(p.Add(a, v(u(e))+32))
	*I(p.Add(a, v(u(l1))+36)) = bZ
	*I(p.Add(a, v(u(e))+32)) = l1
	*I(p.Add(a, v(u(e))+36)) = aa
	b0 = *I(p.Add(a, v(u(l1))+36))
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(b0)), 8, 8)))
	b1 = *I(p.Add(a, v(u(l1))+32))
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(b1)), 8, 8)))
	aE = c5 | c6
	*J(p.Add(a, v(u(l1))+8)) = aE
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = c7 | aE
	Fn25958(m, l1, e)
	a = m.M
	*I(p.Add(a, v(u(l1))+32)) = e
	ab = 1
	b2 = Fn25950(m, l0, l1, l2, ab, l4, l5)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		d = ab
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+32))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	*I(p.Add(a, v(u(l1))+32)) = b4
	*I(p.Add(a, v(u(f))+36)) = l1
	*I(p.Add(a, v(u(f))+32)) = ac
	b5 = *I(p.Add(a, v(u(l1))+36))
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 8)))
	b6 = *I(p.Add(a, v(u(l1))+32))
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(b6)), 8, 8)))
	aF = c8 | c9
	*J(p.Add(a, v(u(l1))+8)) = aF
	da = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	*J(p.Add(a, v(u(f))+8)) = da | aF
	Fn25958(m, l1, f)
	a = m.M
	*I(p.Add(a, v(u(l1))+36)) = f
	b7 = *I(p.Add(a, v(u(l1))+36))
	D = b7
n:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if b8&-5 != 0 {
		goto e
	}
	ad = *I(p.Add(a, v(u(l1))+64))
	if ad == 0 {
		aI = 0
		s = D
		goto o
	}
	b9 = *I(p.Add(a, v(u(l1))+60))
	aG = 0
	E = b9
	ae = ad << 2
p:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 188, 4)))
	db = m.T0[cb].(func(*base.Module, i) j)(m, af)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aH = db | aG
	ag = ae + -4
	if ag != 0 {
		aG = aH
		E = E + 4
		ae = ag
		goto p
	}
	cd = *I(p.Add(a, v(u(l1))+36))
	aI = aH
	s = cd
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	if dc&aI != 0 {
		goto e
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	*I(p.Add(a, v(u(s))+36)) = ah
	*I(p.Add(a, v(u(s))+32)) = ce
	g = *I(p.Add(a, v(u(l1))+36))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	cf = *I(p.Add(a, v(u(g))+32))
	*I(p.Add(a, v(u(l1))+36)) = cf
	*I(p.Add(a, v(u(g))+32)) = l1
	*I(p.Add(a, v(u(g))+36)) = ai
	cg = *I(p.Add(a, v(u(l1))+36))
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(cg)), 8, 8)))
	ch = *I(p.Add(a, v(u(l1))+32))
	de = *J(p.Add(a, base.MemoryEA(m, v(u(ch)), 8, 8)))
	aJ = dd | de
	*J(p.Add(a, v(u(l1))+8)) = aJ
	df = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	*J(p.Add(a, v(u(g))+8)) = df | aJ
	Fn25958(m, l1, g)
	a = m.M
	*I(p.Add(a, v(u(l1))+32)) = g
	aj = 1
	ci = Fn25950(m, l0, l1, l2, aj, 0, l5)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		d = aj
		goto b
	}
	h = *I(p.Add(a, v(u(l1))+32))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	*I(p.Add(a, v(u(l1))+32)) = ck
	*I(p.Add(a, v(u(h))+36)) = l1
	*I(p.Add(a, v(u(h))+32)) = ak
	cl = *I(p.Add(a, v(u(l1))+36))
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(cl)), 8, 8)))
	cm = *I(p.Add(a, v(u(l1))+32))
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(cm)), 8, 8)))
	aK = dg | dh
	*J(p.Add(a, v(u(l1))+8)) = aK
	di = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	*J(p.Add(a, v(u(h))+8)) = di | aK
	Fn25958(m, l1, h)
	a = m.M
	*I(p.Add(a, v(u(l1))+36)) = h
	x = *I(p.Add(a, v(u(l1))+36))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4)))
	co = *I(p.Add(a, v(u(x))+32))
	*I(p.Add(a, v(u(x))+36)) = co
	*I(p.Add(a, v(u(x))+32)) = cn
e:
	if l3 == 1 {
		goto g
	}
k:
	y = 0
	al = *I(p.Add(a, v(u(l1))+32))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if cp == 100 {
		d = y
		goto b
	}
	cq = Fn25880(m, al, l1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		d = y
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if am == 0 {
		aN = 0
		goto q
	}
	cs = *I(p.Add(a, v(u(l1))+60))
	aL = 0
	F = cs
	an = am << 2
r:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 188, 4)))
	dj = m.T0[cu].(func(*base.Module, i) j)(m, ao)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aM = dj | aL
	ap = an + -4
	if ap != 0 {
		aL = aM
		F = F + 4
		an = ap
		goto r
	}
	aN = aM
q:
	aq = *I(p.Add(a, v(u(l1))+32))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 8)))
	if dk&aN != 0 {
		G = aq
		goto h
	}
	k = *I(p.Add(a, v(u(l1))+32))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	*I(p.Add(a, v(u(l1))+32)) = cx
	*I(p.Add(a, v(u(k))+36)) = l1
	*I(p.Add(a, v(u(k))+32)) = ar
	cy = *I(p.Add(a, v(u(l1))+36))
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(cy)), 8, 8)))
	cz = *I(p.Add(a, v(u(l1))+32))
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(cz)), 8, 8)))
	aO = dl | dm
	*J(p.Add(a, v(u(l1))+8)) = aO
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	*J(p.Add(a, v(u(k))+8)) = dn | aO
	Fn25958(m, l1, k)
	a = m.M
	*I(p.Add(a, v(u(l1))+36)) = k
	cA = Fn25950(m, l0, l1, l2, 2, l4, l5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto s
	}
	d = 1
b:
	m.G0 = c + 48
	return d
a:
	return 0
d:
	N = *I(p.Add(a, u(l1)))
	if u(N+-101) < 2 {
		goto t
	}
	if N != 0 {
		goto c
	}
t:
	be = *I(p.Add(a, u(l2)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 116, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 2 {
		goto i
	}
	bi = *I(p.Add(a, u(l2)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 672, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 19 {
		goto i
	}
	bm = Fn25932(m, l2, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = bm
i:
	bo = Fn13954(m, l1+56, c+44)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	q = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if A == 0 {
		d = q
		goto b
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bq == 0 {
		d = q
		goto b
	}
	if l3 == 0 {
		d = q
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 244, 4)))
	if O == 0 {
		d = q
		goto b
	}
	br = *I(p.Add(a, v(u(c))+44))
	Fn13480(m, c+20, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(c))+20))
	bu = i(*S(p.Add(a, v(u(c))+31)))
	if l4 != 0 {
		goto u
	}
	P = 9359917
v:
	*I(p.Add(a, u(c))) = P
	if bu < 0 {
		goto w
	}
	Q = c + 20
x:
	*I(p.Add(a, v(u(c))+4)) = Q
	Fn18676(m, c+32, 1561778, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto j
	}
	bw = *I(p.Add(a, v(u(c))+32))
	w = i(*S(p.Add(a, v(u(c))+43)))
	bx = base.B2i32(w < 0)
	if w < 0 {
		goto y
	}
	R = c + 32
z:
	by = *I(p.Add(a, v(u(c))+36))
	if w < 0 {
		goto A
	}
	T = w
B:
	bz = Fn9639(m, O+56, R, T)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto C
	}
	bJ = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bJ {
		goto D
	}
	bK = *I(p.Add(a, v(u(c))+32))
	bL = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
D:
	bM = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bM {
		d = q
		goto b
	}
	bN = *I(p.Add(a, v(u(c))+20))
	bO = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
	d = q
	goto b
f:
	if K&r != r {
		goto c
	}
	goto d
u:
	P = 11914
	goto v
w:
	Q = bt
	goto x
j:
	bF = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < bG {
		goto E
	}
	bH = *I(p.Add(a, v(u(c))+20))
	bI = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto a
C:
	bB = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bC {
		goto F
	}
	bD = *I(p.Add(a, v(u(c))+32))
	bE = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto j
y:
	R = bw
	goto z
A:
	T = by
	goto B
g:
	d = 0
	goto b
h:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if cG&-5 != 0 {
		d = y
		goto b
	}
	at = *I(p.Add(a, v(u(l1))+64))
	if at == 0 {
		aS = 0
		t = G
		goto G
	}
	cH = *I(p.Add(a, v(u(l1))+60))
	aQ = 0
	H = cH
	au = at << 2
H:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 188, 4)))
	dr = m.T0[cJ].(func(*base.Module, i) j)(m, av)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aR = dr | aQ
	aw = au + -4
	if aw != 0 {
		aQ = aR
		H = H + 4
		au = aw
		goto H
	}
	cL = *I(p.Add(a, v(u(l1))+32))
	aS = aR
	t = cL
G:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	if ds&aS != 0 {
		d = y
		goto b
	}
	cM = *I(p.Add(a, v(u(t))+32))
	*I(p.Add(a, v(u(t))+36)) = cM
	*I(p.Add(a, v(u(t))+32)) = ax
	n = *I(p.Add(a, v(u(l1))+32))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	*I(p.Add(a, v(u(l1))+32)) = cN
	*I(p.Add(a, v(u(n))+36)) = l1
	*I(p.Add(a, v(u(n))+32)) = ay
	cO = *I(p.Add(a, v(u(l1))+36))
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(cO)), 8, 8)))
	cP = *I(p.Add(a, v(u(l1))+32))
	du = *J(p.Add(a, base.MemoryEA(m, v(u(cP)), 8, 8)))
	aT = dt | du
	*J(p.Add(a, v(u(l1))+8)) = aT
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8)))
	*J(p.Add(a, v(u(n))+8)) = dv | aT
	Fn25958(m, l1, n)
	a = m.M
	*I(p.Add(a, v(u(l1))+36)) = n
	az = 1
	cQ = Fn25950(m, l0, l1, l2, 2, az, l5)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		d = az
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+36))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	cS = *I(p.Add(a, v(u(o))+32))
	*I(p.Add(a, v(u(l1))+36)) = cS
	*I(p.Add(a, v(u(o))+32)) = l1
	*I(p.Add(a, v(u(o))+36)) = aA
	cT = *I(p.Add(a, v(u(l1))+36))
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(cT)), 8, 8)))
	cU = *I(p.Add(a, v(u(l1))+32))
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(cU)), 8, 8)))
	aU = dw | dx
	*J(p.Add(a, v(u(l1))+8)) = aU
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 8)))
	*J(p.Add(a, v(u(o))+8)) = dy | aU
	Fn25958(m, l1, o)
	a = m.M
	*I(p.Add(a, v(u(l1))+32)) = o
	z = *I(p.Add(a, v(u(l1))+32))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	cW = *I(p.Add(a, v(u(z))+32))
	*I(p.Add(a, v(u(z))+36)) = cW
	*I(p.Add(a, v(u(z))+32)) = cV
	goto g
s:
	l = *I(p.Add(a, v(u(l1))+36))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	cC = *I(p.Add(a, v(u(l))+32))
	*I(p.Add(a, v(u(l1))+36)) = cC
	*I(p.Add(a, v(u(l))+32)) = l1
	*I(p.Add(a, v(u(l))+36)) = as
	cD = *I(p.Add(a, v(u(l1))+36))
	do = *J(p.Add(a, base.MemoryEA(m, v(u(cD)), 8, 8)))
	cE = *I(p.Add(a, v(u(l1))+32))
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(cE)), 8, 8)))
	aP = do | dp
	*J(p.Add(a, v(u(l1))+8)) = aP
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 8)))
	*J(p.Add(a, v(u(l))+8)) = dq | aP
	Fn25958(m, l1, l)
	a = m.M
	*I(p.Add(a, v(u(l1))+32)) = l
	cF = *I(p.Add(a, v(u(l1))+32))
	G = cF
	goto h
}
func Fn26110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, c, y, av, aw, ax, ay, az, aA, aB, aC, aD, O, aE, aF, aG i
	var aH, e, aI, aJ, aK, aL, P, z, aM, Q, l, aN, aO, o, aP, R i
	var aQ, aR, aS, q, S, T, aT, V, A, W, aU, f, X, aV, aW, Y i
	var aX, Z, r, aY, aZ, a0, g, aa, C, a1, a2, ab, a3, ac, s, a4 i
	var a5, a6, a7, ad, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var ae, bk, bl, bm, bn, af, bo, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, D, n, d, bA, E, ag, ah, t, bB, ai, F, bC, bD, bE i
	var bF, aj, bG, ak, bH, w, al, bI, bJ, bK, bL, bM, bN, bO, bP, am i
	var an, bQ, ao, bR, bS, h, ap, G, bT, bU, aq, bV, ar, x, bW, bX i
	var bY, H, bZ, b0, b1, b2, as, K, b3, b4, b5, L, b6, b7, b8, b9 i
	var ca, N, cb, cc, cd, at, ce, cf i
	var cg, ch j
	_, _, _, _, _, _, _, _, _ = aB, aR, aS, aV, a1, a9, bc, bL, bT
	au = m.G0
	c = au - 32
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA32(m, u(l0), 9012, 9016)))
	av = i(*B(p.Add(a, base.MemoryEA32(m, u(y), 4, 5))))
	if av != 1 {
		goto t
	}
	aw = *I(p.Add(a, u(y)))
	ax = *I(p.Add(a, base.MemoryEA32(m, u(aw), 24, 28)))
	cg = *J(p.Add(a, base.MemoryEA32(m, 0, 10807888, 10807896)))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 8, 16))) = cg
	m.T0[ax].(func(*base.Module, i, i, i))(m, y, l0, c+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
t:
	Fn26107(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn22752(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn25475(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[11]))) = l1
	Fn26477(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	O = 0
	*I(p.Add(a, v(u(l0))+v(k[11]))) = O
	aE = *I(p.Add(a, base.MemoryEA32(m, 0, 17903576, 17903580)))
	if aE == O {
		goto u
	}
	aF = 1
	*B(p.Add(a, base.MemoryEA32(m, u(l1), 1, 2))) = b(aF)
u:
	aG = *I(p.Add(a, v(u(l0))+v(k[12])))
	aH = *I(p.Add(a, base.MemoryEA32(m, u(aG), 72, 76)))
	if aH == 3 {
		goto k
	}
	e = *I(p.Add(a, v(u(l0))+1024))
	aI = Fn26114(m, l0, l1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		P = 1
		goto v
	}
	aK = Fn26478(m, l0, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = aK
v:
	z = *I(p.Add(a, base.MemoryEA32(m, u(l1), 96, 100)))
	if z != 0 {
		goto w
	}
	aM = *I(p.Add(a, v(u(l0))+1036))
	q = aM
d:
	if P != 0 {
		goto k
	}
	S = *I(p.Add(a, v(u(l0))+1160))
	if S != 0 {
		A = S
		goto x
	}
	T = 0
	Fn26621(m, l0, T, T)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+1160))
	if V == 0 {
		goto y
	}
	A = V
x:
	W = 0
	*B(p.Add(a, base.MemoryEA32(m, u(e), 1040, 1041))) = b(W)
	aU = m.G1
	f = *I(p.Add(a, base.MemoryEA32(m, u(aU+544), 0, 4)))
	if f == W {
		goto e
	}
	X = *I(p.Add(a, v(u(l0))+1156))
	aV = 2200
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(2200), 4)))))
	Y = aW & -4
	aX = Y | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(2200), 4))), u(aX))
	Z = 1024
	if u(A) < u(Z) {
		goto z
	}
	r = Z
A:
	if X == 0 {
		goto l
	}
	if r == 0 {
		goto l
	}
	base.MemoryCopy(m, f+2212, X, r)
l:
	*I(p.Add(a, base.MemoryEA32(m, u(f), 3236, 3240))) = r
	aY = Y + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(2200), 4))), u(aY))
e:
	a5 = 1
	base.AtomicStore32_8(m, l0, i(1060), a5)
B:
	a6 = i(*B(p.Add(a, k[13])))
	if a6 != 0 {
		goto f
	}
	a7 = i(*B(p.Add(a, v(u(l0))+v(k[14]))))
	if a7 != 0 {
		goto f
	}
	ad = *I(p.Add(a, v(u(l0))+1160))
	if ad == 0 {
		goto C
	}
	a8 = *I(p.Add(a, v(u(l0))+1156))
	a9 = Fn16040(m, 17823484, l0, 3, a8, ad)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
f:
	be = 0
	*I(p.Add(a, v(u(l0))+v(k[15]))) = be
	bf = i(*B(p.Add(a, k[16])))
	if bf != 1 {
		goto g
	}
	bg = *I(p.Add(a, v(u(l0))+v(k[17])))
	if bg == 0 {
		goto g
	}
	bh = *I(p.Add(a, base.MemoryEA32(m, u(e), 4, 8)))
	bi = Fn25069(m, l0, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		goto g
	}
	ae = *I(p.Add(a, v(u(l0))+v(k[18])))
	bk = *I(p.Add(a, base.MemoryEA32(m, u(ae), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA32(m, u(bk), 16, 20)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 1 {
		goto D
	}
	af = *I(p.Add(a, v(u(l0))+v(k[18])))
	bo = *I(p.Add(a, base.MemoryEA32(m, u(af), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA32(m, u(bo), 16, 20)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, af)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto b
	}
D:
	bs = Fn24124(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA32(m, u(bs), 12, 16)))
	bv = 0
	*B(p.Add(a, base.MemoryEA32(m, u(bu), 5300, 5301))) = b(bv)
b:
	bY = 0
	ch = *J(p.Add(a, k[19]))
	*J(p.Add(a, v(u(l0))+v(k[20]))) = ch
	H = *I(p.Add(a, v(u(l0))+v(k[18])))
	if H == bY {
		goto E
	}
	bZ = *I(p.Add(a, base.MemoryEA32(m, u(H), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA32(m, u(bZ), 108, 112)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, H)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(b1))
E:
	as = 0
	*I(p.Add(a, v(u(l0))+v(k[21]))) = as
	K = *I(p.Add(a, v(u(l0))+v(k[22])))
	if K == as {
		goto m
	}
	b3 = *I(p.Add(a, base.MemoryEA32(m, u(K), 20, 24)))
	b4 = *I(p.Add(a, k[23]))
	if u(b3) <= u(b4) {
		goto m
	}
	Fn23191(m, K)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
m:
	L = *I(p.Add(a, v(u(l0))+v(k[24])))
	if L == 0 {
		goto n
	}
	b6 = *I(p.Add(a, base.MemoryEA32(m, u(L), 20, 24)))
	b7 = *I(p.Add(a, k[23]))
	if u(b6) <= u(b7) {
		goto n
	}
	Fn23191(m, L)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
n:
	b9 = *I(p.Add(a, v(u(l0))+1024))
	Fn18604(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+1024))
	Fn25478(m, N)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *I(p.Add(a, base.MemoryEA32(m, u(N), 1084, 1088)))
	Fn23201(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	at = 0
	*I(p.Add(a, v(u(N))+1084)) = at
	ce = *I(p.Add(a, v(u(l0))+1024))
	*I(p.Add(a, base.MemoryEA32(m, u(ce), 132, 136))) = at
	Fn24135(m, l0)
	a = m.M
	cf = m.ExcPending
	if cf == 0 {
		m.G0 = c + 32
		return
	}
a:
	return
k:
	bS = m.G1
	h = *I(p.Add(a, base.MemoryEA32(m, u(bS+544), 0, 4)))
	if h == 0 {
		goto F
	}
	ap = *I(p.Add(a, v(u(l0))+1032))
	G = *I(p.Add(a, v(u(l0))+1036))
	bT = 2200
	bU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(2200), 4)))))
	aq = bU & -4
	bV = aq | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(2200), 4))), u(bV))
	ar = 1024
	if u(G) < u(ar) {
		goto G
	}
	x = ar
H:
	if ap == 0 {
		goto h
	}
	if G == 0 {
		goto h
	}
	if x == 0 {
		goto h
	}
	base.MemoryCopy(m, h+2212, ap, x)
h:
	*I(p.Add(a, base.MemoryEA32(m, u(h), 3236, 3240))) = x
	bW = aq + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(2200), 4))), u(bW))
F:
	bX = 1
	base.AtomicStore32_8(m, l0, i(1060), bX)
	*I(p.Add(a, v(u(l0))+v(k[15]))) = 0
	goto b
w:
	Q = *I(p.Add(a, v(u(l0))+1032))
	l = z - Q
	aN = *I(p.Add(a, v(u(l0))+v(k[12])))
	aO = *I(p.Add(a, base.MemoryEA32(m, u(aN), 72, 76)))
	if aO == 3 {
		q = l
		goto d
	}
	if l == 0 {
		q = l
		goto d
	}
	o = l0 + 3156
	aP = i(*B(p.Add(a, base.MemoryEA32(m, u(o), 0, 1))))
	if aP&15 != 0 {
		goto I
	}
	R = 0
	aQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(R), base.Ui32(i(10))))
	if aQ == R {
		goto J
	}
I:
	aR = Fn9547(m, o, 0)
	a = m.M
J:
	*I(p.Add(a, v(u(l0))+1036)) = l + -1
	*I(p.Add(a, v(u(l0))+1032)) = Q
	aS = Fn9550(m, o)
	a = m.M
	q = l
	goto d
y:
	aZ = i(*B(p.Add(a, v(u(l0))+v(k[14]))))
	if aZ != 0 {
		goto B
	}
	a0 = m.G1
	g = *I(p.Add(a, base.MemoryEA32(m, u(a0+544), 0, 4)))
	if g == 0 {
		goto e
	}
	aa = *I(p.Add(a, v(u(l0))+1032))
	C = *I(p.Add(a, v(u(l0))+1036))
	a1 = 2200
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(2200), 4)))))
	ab = a2 & -4
	a3 = ab | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(2200), 4))), u(a3))
	ac = 1024
	if u(C) < u(ac) {
		goto K
	}
	s = ac
L:
	if aa == 0 {
		goto i
	}
	if C == 0 {
		goto i
	}
	if s == 0 {
		goto i
	}
	base.MemoryCopy(m, g+2212, aa, s)
i:
	*I(p.Add(a, base.MemoryEA32(m, u(g), 3236, 3240))) = s
	a4 = ab + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(2200), 4))), u(a4))
	goto e
z:
	r = A
	goto A
K:
	s = C
	goto L
C:
	bb = *I(p.Add(a, v(u(l0))+1032))
	bc = Fn16040(m, 17823484, l0, 3, bb, q)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto f
g:
	bw = *I(p.Add(a, v(u(l0))+v(k[12])))
	bx = *I(p.Add(a, base.MemoryEA32(m, u(bw), 72, 76)))
	if bx == 3 {
		goto b
	}
	if z == 0 {
		goto M
	}
	by = 0
	*B(p.Add(a, base.MemoryEA32(m, u(e), 1040, 1041))) = b(by)
	bz = *I(p.Add(a, v(u(l0))+v(k[25])))
	*I(p.Add(a, v(u(l0))+v(k[25]))) = bz | 8
M:
	D = 0
	n = *I(p.Add(a, base.MemoryEA32(m, u(e), 4, 8)))
	if 29 < n {
		goto N
	}
	switch n + -1 {
	case 0, 4, 5:
		goto j
	default:
		d = D
	case 3:
		goto o
	case 6:
		goto p
	}
c:
	bA = *I(p.Add(a, base.MemoryEA32(m, u(e), 972, 976)))
	switch bA + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
		E = d
	}
q:
	ag = *I(p.Add(a, v(u(e))+68))
	if ag == 0 {
		goto r
	}
	ah = *I(p.Add(a, base.MemoryEA32(m, u(ag), 132, 136)))
	if ah == 0 {
		goto r
	}
	t = ah
Q:
	bB = *I(p.Add(a, base.MemoryEA32(m, u(t), 436, 440)))
	if bB < 6 {
		goto R
	}
	*B(p.Add(a, base.MemoryEA32(m, u(t), 624, 625))) = b(E)
R:
	ai = *I(p.Add(a, u(t)))
	if ai != 0 {
		t = ai
		goto Q
	}
r:
	F = *I(p.Add(a, v(u(l0))+v(k[26])))
	bC = i(*B(p.Add(a, base.MemoryEA32(m, u(F), 832, 833))))
	if bC != 0 {
		goto S
	}
	bD = i(*B(p.Add(a, base.MemoryEA32(m, u(F), 868, 869))))
	if bD != 1 {
		goto s
	}
S:
	bE = *I(p.Add(a, v(u(e))+4))
	switch bE + -134 {
	case 0, 4:
		goto s
	default:
	}
	bF = i(*B(p.Add(a, base.MemoryEA32(m, u(F), 868, 869))))
	if bF != 1 {
		goto T
	}
	aj = 0
	Fn52178(m, 4055, aj, aj)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
p:
	d = 4
	goto c
o:
	d = 2
	goto c
j:
	d = 1
	goto c
N:
	switch n + -30 {
	case 0:
		goto j
	case 1:
		d = D
		goto c
	case 2:
		goto U
	default:
	}
	if u(n+-40) < 2 {
		goto j
	}
	switch n + -74 {
	case 0:
		goto p
	case 1:
		goto o
	default:
		d = D
		goto c
	}
U:
	d = 7
	goto c
O:
	E = d | 4
	goto q
P:
	E = d | 2
	goto q
s:
	w = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 28, 32))) = w
	*I(p.Add(a, v(u(c))+24)) = w
	*I(p.Add(a, v(u(c))+20)) = w
	*I(p.Add(a, v(u(c))+16)) = w
	al = Fn22698(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn22727(m, al, l0, c+28, c+24, c+20, c+16)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn26115(m, l0, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bJ == 0 {
		goto V
	}
	bN = *I(p.Add(a, v(u(c))+28))
	bO = *I(p.Add(a, v(u(c))+24))
	Fn26116(m, al, l0, bN, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
V:
	am = 0
	*B(p.Add(a, v(u(l0))+1084)) = b(am)
	an = *I(p.Add(a, v(u(c))+20))
	if an == am {
		goto W
	}
	Fn15025(m, l0+776, 2, an)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
W:
	ao = *I(p.Add(a, v(u(c))+16))
	if ao == 0 {
		goto b
	}
	Fn15025(m, l0+776, 2, ao)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
T:
	ak = 0
	Fn52178(m, 1820, ak, ak)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
G:
	x = G
	goto H
}
func Fn26588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var al, d, am, an, ao, w, ap, f, aq, L, F, ar, as, at, au, av i
	var aw, N, ax, O, ay, az, aA, aB, x, aC, l, aD, aE, aF, n, aG i
	var aH, aI, o, aJ, aK, k, aL, aM, P, Q, aN, aO, q, aP, y, z i
	var r, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, R, a0, S, a1, T i
	var a2, a3, a4, A, a5, G, a6, a7, a8, t, a9, ba, bb, bc, V, bd i
	var g, be, bf, bg, bh, W, bi, c, C, s, bj, X, Y, Z, bk, bl i
	var bm, bn, bo, bp, bq, D, br, bs, bt, bu, bv, aa, bw, bx, by, ab i
	var bz, bA, bB, bC, bD, bE, bF, ac, ad, bG, bH, e i
	var K, ae, af, ag, ah, ai, E, bI, aj, bJ, ak j
	_, _, _, _ = aU, bo, bA, bE
	al = m.G0
	d = al - 240
	m.G0 = d
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	an = *I(p.Add(a, v(u(l4))+4))
	if am+1 == an {
		goto c
	}
	ao = m.G1
	w = 0
e:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = Fn13828(m, 32, ap, 9685386)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 8))) = K
	*I(p.Add(a, u(f))) = 10723784
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = f + 24
f:
	if w != 0 {
		goto g
	}
	L = l0 + 160
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if F == 0 {
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	at = Fn26604(m, l1, f, l0, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		L = F
		goto h
	}
i:
	e = 1
b:
	m.G0 = d + 240
	return e
c:
	e = 0
	goto b
a:
	return 0
d:
	x = 1
	aC = *I(p.Add(a, v(u(l1))+12))
	l = Fn13828(m, 36, aC, 9685386)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if l == 0 {
		e = x
		goto b
	}
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 8))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4))) = 20
	aE = 0
	*B(p.Add(a, v(u(l))+28)) = b(aE)
	*J(p.Add(a, v(u(l))+20)) = 12884901888
	*I(p.Add(a, u(l))) = 10737148
	aF = *I(p.Add(a, v(u(l1))+12))
	n = Fn13828(m, 36, aF, 9685386)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if n == 0 {
		e = x
		goto b
	}
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 8))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4))) = 20
	aH = 0
	*B(p.Add(a, v(u(n))+28)) = b(aH)
	*J(p.Add(a, v(u(n))+20)) = 17179869184
	*I(p.Add(a, u(n))) = 10737148
	aI = *I(p.Add(a, v(u(l1))+12))
	o = Fn13828(m, 28, aI, 9685386)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if o == 0 {
		e = x
		goto b
	}
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(o+12)), 0, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4))) = n
	*I(p.Add(a, v(u(o))+20)) = l
	*I(p.Add(a, u(o))) = 10723584
	aK = *I(p.Add(a, v(u(l1))+12))
	k = Fn13828(m, 40, aK, 9685386)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if k == 0 {
		e = x
		goto b
	}
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 8))) = ah
	aM = *I(p.Add(a, v(u(o))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = aM
	P = 0
	*I(p.Add(a, v(u(k))+20)) = P
	*I(p.Add(a, u(k))) = 10737200
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 1))) = b(Q)
	*I(p.Add(a, v(u(k))+32)) = P
	aN = *I(p.Add(a, v(u(o))+24))
	*I(p.Add(a, v(u(k))+28)) = aN
	aO = *I(p.Add(a, v(u(l1))+12))
	q = Fn13828(m, 376, aO, 9685386)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if q == 0 {
		e = Q
		goto b
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 8))) = ai
	*I(p.Add(a, u(q))) = 9941168
	*J(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 8))) = ai
	y = 0
	z = Fn24298(m, q+24, y, f, y, k, y, y)
	a = m.M
	*I(p.Add(a, u(q))) = 10737000
	r = 1
	aQ = Fn13835(m, z, l1, l0, f, r)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		e = r
		goto b
	}
	aS = Fn13829(m, z, l1, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		e = r
		goto b
	}
	aU = Fn13830(m, z, l1, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aW
	aX = Fn9423(m, d+32, 192, 50651, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(l1))+12))
	R = Fn9693(m, 128, aZ, 9685386)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if R == 0 {
		e = r
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1744, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	if S != 0 {
		goto j
	}
	T = a1
k:
	a2 = Fn11994(m, R, d+32, aX, T, 4, 3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4))) = a2
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ao+380)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	G = *I(p.Add(a, v(u(A))+4))
	if u(a5-G) < 8 {
		goto l
	}
	*I(p.Add(a, v(u(A))+4)) = G + 8
	t = G
m:
	if t != 0 {
		goto n
	}
	a9 = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4))) = 0
	e = r
	goto b
g:
	av = *I(p.Add(a, u(l4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	N = 2
	ax = *I(p.Add(a, v(u(l4))+4))
	O = w + ax + -1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(av+aw<<(uint(N)%32)+i(u(O)>>6)&67108860)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+O&255<<(uint(N)%32))), 0, 4)))
	aA = Fn26604(m, l1, f, l0, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto i
	}
	goto d
j:
	T = S
	goto k
l:
	a6 = Fn52150(m, A, 8)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		t = a6
		goto m
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = z
	ba = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4))) = t
	bb = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+72)) = bb + 1
	bc = *I(p.Add(a, v(u(l1))+12))
	V = Fn9693(m, 128, bc, 9685386)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if V == 0 {
		e = r
		goto b
	}
	g = Fn12990(m, V)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(g))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = base.I64_extend_i32_s(i(0))
	*I(p.Add(a, u(g))) = 9948728
	be = 8
	*B(p.Add(a, v(u(g))+98)) = b(be)
	*I(p.Add(a, v(u(g))+80)) = 1
	bf = i(*B(p.Add(a, v(u(g))+107)))
	if bf&1 != 0 {
		goto o
	}
	*I(p.Add(a, v(u(g))+80)) = 2
o:
	bg = 1
	*B(p.Add(a, v(u(g))+103)) = b(bg)
	bh = *I(p.Add(a, v(u(l1))+12))
	W = Fn9693(m, 224, bh, 9685386)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if W == 0 {
		e = r
		goto b
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = E
	c = Fn12992(m, W, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = E
	C = 1
	*I(p.Add(a, v(u(c))+136)) = C
	*B(p.Add(a, v(u(c))+132)) = b(C)
	*I(p.Add(a, v(u(c))+128)) = C
	s = 0
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, v(u(c))+120)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 210, 1))) = b(s)
	*H(p.Add(a, v(u(c))+208)) = h(s)
	*B(p.Add(a, v(u(c))+198)) = b(C)
	*I(p.Add(a, v(u(c))+180)) = s
	*B(p.Add(a, v(u(c))+170)) = b(s)
	*H(p.Add(a, v(u(c))+168)) = h(s)
	*I(p.Add(a, v(u(c))+164)) = q
	*I(p.Add(a, v(u(c))+160)) = s
	*I(p.Add(a, u(c))) = 9978124
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = E
	bj = 8
	*B(p.Add(a, v(u(c))+98)) = b(bj)
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 211, 1))) = b(X)
	*B(p.Add(a, v(u(c))+104)) = b(X)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = 0
	*I(p.Add(a, u(c))) = 9987748
	bI = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	aj = bI * 21
	if base.I32_wrap_i64(j(v(aj)>>32)) != 0 {
		goto p
	}
	Y = base.I32_wrap_i64(aj)
q:
	*I(p.Add(a, v(u(c))+80)) = Y
	Z = 1
	*B(p.Add(a, v(u(c))+108)) = b(Z)
	bk = i(*B(p.Add(a, v(u(c))+111)))
	bl = bk | 8
	*B(p.Add(a, v(u(c))+111)) = b(bl)
	bm = *I(p.Add(a, v(u(l0))+40))
	bn = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(d))+16)) = bm - bn + Z
	bo = Fn26561(m, l1, c, d+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bq + 1
	D = *I(p.Add(a, v(u(l1))+1024))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 76, 4)))
	*I(p.Add(a, v(u(D))+76)) = l0
	bJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4))))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 912, 8)))
	*J(p.Add(a, v(u(D))+912)) = j(1)<<(uint(bJ)%64) | ak
	*I(p.Add(a, v(u(d))+12)) = c
	bs = *I(p.Add(a, u(c)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 44, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i, i) i)(m, c, l1, d+12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		e = r
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+1024))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 912, 8))) = ak
	*I(p.Add(a, v(u(aa))+76)) = br
	bw = *I(p.Add(a, v(u(l0))+364))
	bx = *I(p.Add(a, v(u(l0))+40))
	by = *I(p.Add(a, v(u(l0))+36))
	ab = bx - by
	*I(p.Add(a, base.MemoryEA(m, v(u(bw+ab<<2)), 0, 4))) = c
	*I(p.Add(a, v(u(d))+12)) = ab - l5
	Fn26584(m, l3+24, d+12)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = c
	bA = Fn12334(m, l0+32, d+12)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = bC + 1
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 4)))
	*I(p.Add(a, v(u(d))+12)) = c
	bE = Fn12334(m, bD+64, d+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ac = 1
	ad = w + ac
	bG = *I(p.Add(a, v(u(l4))+8))
	bH = *I(p.Add(a, v(u(l4))+4))
	if u(bG-bH+ac) <= u(ad) {
		goto c
	}
	w = ad
	goto e
p:
	Y = -1
	goto q
}
func Fn26906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, ay, d, c, n, h, L, N, az, aA, O, aB, P, aC, aD, aE i
	var aF, aG, Q, aH, aI, aJ, aK, aL, aM, aN, R, S, T, aO, aP, aQ i
	var aR, aS, aT, j, aU, V, aV, aW, aX, aY, aZ, W, a0, a1, a2, a3 i
	var a4, X, a5, a6, a7, a8, a9, Y, ba, bb, bc, bd, be, Z, bf, bg i
	var bh, bi, bj, aa, bk, ab, bl, bm, bn, bo, bp, bq, br, ac, bs, ad i
	var ae, bt, bu, bv, bw, bx, by, bz, e, bA, bB, bC, bD, bE, bF, x i
	var o, y, bG, bH, bI, bJ, bK, bL, z, af, ag, ah, bM, bN, bO, bP i
	var bQ, bR, bS, q, A, bT, bU, bV, bW, bX, ai, aj, ak, bY, bZ, b0 i
	var b1, b2, b3, b4, b5, b6, l, al, am, an, b7, b8, b9, ca, cb, cc i
	var cd, ce, cf, f, C, cg, ch, ci, cj, ck, cl, r, D, cm, cn, co i
	var cp, cq, ao, ap, aq, cr, cs, ct, cu, cv, cw, cx, cy, cz, g, E i
	var cA, cB, cC, cD, cE, cF, s, F, cG, cH, cI, cJ, cK, ar, as, at i
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, t, cU, G, cV, cW, cX, cY i
	var cZ, c0, c1, H, w, J, c2, c3, c4, c5, c6, c7, K, c8, au, av i
	var c9, da, db, dc, dd, de, df, dg, aw i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aD, aF, aL, aS, aX, a2, a7, bc, bh, bp, bx, bE, bQ, cj, cD, cW
	_, _, _, _ = cY, c0, dc, de
	ax = 0
	ay = m.G0
	d = ay - 80
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = *I(p.Add(a, v(u(l1))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 304, 4)))
	if N == ax {
		goto j
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	aA = *I(p.Add(a, v(u(L))+128))
	base.MemoryCopy(m, az, aA, N)
j:
	O = 17906692
	aB = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if aB&15 != 0 {
		goto k
	}
	P = 0
	aC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if aC == P {
		goto l
	}
k:
	aD = Fn9547(m, O, 0)
	a = m.M
l:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if aE != 1 {
		goto m
	}
	aF = Fn9550(m, 17906692)
	a = m.M
	aw = 0
n:
	m.G0 = d + 80
	return aw
m:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aH = *I(p.Add(a, u(l1)))
	aI = *I(p.Add(a, v(u(l1))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 24, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i, i) i)(m, Q, aH, aI, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(l2))+48))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = S & 255
	*I(p.Add(a, v(u(d))+32)) = i(u(S) >> 8)
	T = d + 48
	aO = Fn9423(m, T, 20, 494113, d+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 24, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i, i) i)(m, R, T, aO, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l1))+16))
	if 15 < j {
		goto o
	}
	switch j + -2 {
	case 0:
		goto p
	default:
	case 2:
		goto f
	case 6:
		goto q
	}
b:
	bj = *I(p.Add(a, v(u(l2))+48))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4)))
	bk = *I(p.Add(a, u(h)))
	ab = bk << 3
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ab+i(k[27]))), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ab+i(k[28]))), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 24, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i, i) i)(m, aa, bl, bm, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(l2))+48))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 16, 4)))
	bs = *I(p.Add(a, v(u(h))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	*I(p.Add(a, v(u(d))+20)) = ad & 255
	*I(p.Add(a, v(u(d))+16)) = i(u(ad) >> 8)
	ae = d + 48
	bt = Fn9423(m, ae, 20, 494113, d+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 24, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i, i, i) i)(m, ac, ae, bt, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, v(u(l2))+48))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 20, 4)))
	if n == 0 {
		goto r
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 24, 4)))
	bE = m.T0[bD].(func(*base.Module, i, i, i, i) i)(m, e, bA, bB, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l2))+48))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if y == 0 {
		goto s
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	bI = bG & (bH ^ -1)
	*B(p.Add(a, u(y))) = b(bI)
	bJ = *I(p.Add(a, v(u(l2))+48))
	z = bJ
g:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(d))+4)) = ag & 255
	*I(p.Add(a, u(d))) = i(u(ag) >> 8)
	ah = d + 48
	bM = Fn9423(m, ah, 20, 494113, d)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 24, 4)))
	bQ = m.T0[bP].(func(*base.Module, i, i, i, i) i)(m, af, ah, bM, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, v(u(l2))+48))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if A == 0 {
		goto t
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	bV = bT & (bU ^ -1)
	*B(p.Add(a, u(A))) = b(bV)
c:
	cf = *I(p.Add(a, v(u(l2))+48))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 28, 4)))
	C = *I(p.Add(a, v(u(h))+12))
	if C == 0 {
		goto u
	}
	cg = Fn9478(m, C)
	a = m.M
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 24, 4)))
	cj = m.T0[ci].(func(*base.Module, i, i, i, i) i)(m, f, C, cg, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *I(p.Add(a, v(u(l2))+48))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 28, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if D == 0 {
		goto v
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
	co = cm & (cn ^ -1)
	*B(p.Add(a, u(D))) = b(co)
d:
	cz = *I(p.Add(a, v(u(l2))+48))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 32, 4)))
	E = *I(p.Add(a, v(u(h))+16))
	if E == 0 {
		goto w
	}
	cA = Fn9478(m, E)
	a = m.M
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 24, 4)))
	cD = m.T0[cC].(func(*base.Module, i, i, i, i) i)(m, g, E, cA, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *I(p.Add(a, v(u(l2))+48))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 32, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if F == 0 {
		goto x
	}
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	cI = cG & (cH ^ -1)
	*B(p.Add(a, u(F))) = b(cI)
e:
	cT = *I(p.Add(a, v(u(l2))+48))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 36, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 24, 4)))
	cV = *I(p.Add(a, v(u(h))+20))
	switch cV + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	c0 = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, t, 751885, 11, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
h:
	H = *I(p.Add(a, v(u(l2))+48))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 36, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if J == 0 {
		goto A
	}
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	c4 = c2 & (c3 ^ -1)
	*B(p.Add(a, u(J))) = b(c4)
	c5 = *I(p.Add(a, v(u(l2))+48))
	K = c5
i:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c8<<2)), 14836464, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	c9 = Fn9478(m, au)
	a = m.M
	da = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 24, 4)))
	dc = m.T0[db].(func(*base.Module, i, i, i, i) i)(m, av, au, c9, c)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn9550(m, 17906692)
	a = m.M
	df = Fn26892(m, l0, l2)
	a = m.M
	dg = m.ExcPending
	if dg == 0 {
		aw = df
		goto n
	}
a:
	return 0
p:
	be = *I(p.Add(a, v(u(l2))+48))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 24, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i, i, i) i)(m, Z, 976876, 7, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
B:
	a9 = *I(p.Add(a, v(u(l2))+48))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 24, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i, i, i) i)(m, Y, 996566, 8, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
C:
	a4 = *I(p.Add(a, v(u(l2))+48))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 24, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, i, i, i) i)(m, X, 897453, 8, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
q:
	aZ = *I(p.Add(a, v(u(l2))+48))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 24, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i, i, i) i)(m, W, 911528, 6, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
f:
	aU = *I(p.Add(a, v(u(l2))+48))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 24, 4)))
	aX = m.T0[aW].(func(*base.Module, i, i, i, i) i)(m, V, 911526, 8, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
o:
	if j == 16 {
		goto C
	}
	if j == 32 {
		goto B
	}
	if j != 64 {
		goto b
	}
	goto f
r:
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aj == ai {
		goto D
	}
	ak = aj + ai
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	b0 = bY | bZ
	*B(p.Add(a, u(ak))) = b(b0)
E:
	b6 = *I(p.Add(a, v(u(l2))+48))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 24, 4)))
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if am == al {
		goto F
	}
	an = am + al
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	b9 = b7 | b8
	*B(p.Add(a, u(an))) = b(b9)
G:
	goto c
s:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if bK != 1 {
		z = x
		goto g
	}
	bL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 17, 1))) = b(bL)
	z = x
	goto g
t:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if bW != 1 {
		goto c
	}
	bX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 17, 1))) = b(bX)
	goto c
D:
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if b1 != 1 {
		goto H
	}
	b2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(b2)
	b3 = m.G1
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+384)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = b5
H:
	goto E
F:
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if ca != 1 {
		goto I
	}
	cb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 17, 1))) = b(cb)
	cc = m.G1
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc+384)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = ce
I:
	goto G
u:
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if ap == ao {
		goto J
	}
	aq = ap + ao
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	ct = cr | cs
	*B(p.Add(a, u(aq))) = b(ct)
K:
	goto d
v:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if cp != 1 {
		goto d
	}
	cq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 17, 1))) = b(cq)
	goto d
J:
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if cu != 1 {
		goto L
	}
	cv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(cv)
	cw = m.G1
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw+384)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = cy
L:
	goto K
w:
	ar = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if as == ar {
		goto M
	}
	at = as + ar
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	cN = cL | cM
	*B(p.Add(a, u(at))) = b(cN)
N:
	goto e
x:
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
	if cJ != 1 {
		goto e
	}
	cK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 17, 1))) = b(cK)
	goto e
M:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if cO != 1 {
		goto O
	}
	cP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(cP)
	cQ = m.G1
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ+384)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = cS
O:
	goto N
z:
	cY = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, t, 954085, 3, c)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto h
y:
	cW = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, t, 868354, 3, c)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto h
A:
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if c6 != 1 {
		K = H
		goto i
	}
	c7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 17, 1))) = b(c7)
	K = H
	goto i
}
func Fn27067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var w, ay, b, az, aA, aB, aC, ab, ac, ad, aD, aE, aF, aG, ae, aH i
	var aI, aJ, af, ag, o, aK, q, aL, aM, aN, ah, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, K, x, aZ, a0, a1, L, e, a2, r, a3 i
	var a4, a5, a6, a7, a8, a9, ba, N, O, bb, bc, bd, P, be, Q, bf i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, y, bq, br, s, bs, ai i
	var bt, z, aj, bu, ak, bv, A, bw, R, bx, by, T, bz, bA, al, bB i
	var C, bC, U, bD, bE, D, bF, E, am, bG, bH, V, F, an, W, bI i
	var ao, bJ, ap, aq, bK, bL, h, bM, G, ar, as, bN, bO, t, bP, bQ i
	var X, at, Y, bR, bS, au, f, Z, bT, bU, bV, av, bW, l, bX, aw i
	var bY, bZ, c, b0, b1, b2, ax, b3, b4, d, b5, b6, b7, b8, b9, H i
	var g, n, ca, cb, cc, cd, ce, cf, cg, aa i
	var ch, ci, cj, ck, cl, cm j
	_, _, _, _, _, _, _ = aA, aE, bK, b1, b3, ca, cc
	w = 0
	ay = m.G0
	b = ay - 656
	m.G0 = b
	*I(p.Add(a, base.MemoryEA32(m, u(b), 636, 640))) = w
	*I(p.Add(a, v(u(b))+632)) = w
	*I(p.Add(a, v(u(b))+628)) = w
	az = i(*B(p.Add(a, base.MemoryEA32(m, u(l3), 156, 157))))
	if az&1 == 0 {
		goto p
	}
	aA = Fn26992(m, l0, b+112, 513)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		d = w
		goto b
	}
q:
	aI = 0
	aJ = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17818900, 17818901))))
	if aJ != 0 {
		K = aI
		goto g
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA32(m, 0, 18385280, 18385284)))
	o = Fn11138(m, b+56, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		d = af
		goto b
	}
	q = Fn11138(m, b+644, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	aM = *I(p.Add(a, base.MemoryEA32(m, u(ag), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA32(m, u(aM), 8, 12)))
	ah = m.T0[aN].(func(*base.Module, i, i, i) i)(m, ag, o, q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto r
	}
	aV = i(*S(p.Add(a, base.MemoryEA32(m, u(q), 11, 12))))
	if -1 < aV {
		goto s
	}
	aW = *I(p.Add(a, u(q)))
	Fn9058(m, aW)
	a = m.M
s:
	aX = i(*S(p.Add(a, base.MemoryEA32(m, u(o), 11, 12))))
	if -1 < aX {
		K = ah
		goto g
	}
	aY = *I(p.Add(a, u(o)))
	Fn9058(m, aY)
	a = m.M
	K = ah
g:
	*I(p.Add(a, v(u(b))+108)) = 0
	*I(p.Add(a, v(u(b))+104)) = l0
	x = *I(p.Add(a, base.MemoryEA32(m, u(l0), 1028, 1032)))
	*I(p.Add(a, v(u(b))+56)) = x
	base.MemoryFill(m, b+60, i(0), i(40))
	aZ = *I(p.Add(a, base.MemoryEA32(m, u(x), 184, 188)))
	*I(p.Add(a, v(u(b))+100)) = aZ
	*I(p.Add(a, v(u(x))+184)) = b + 56
	*I(p.Add(a, v(u(b))+52)) = 0
	a0 = Fn46334(m, l0, l1, 2, b+108)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		c = x
		goto a
	}
	L = 1
	e = 0
	if a0 != 0 {
		g = e
		n = L
		goto d
	}
	a2 = *I(p.Add(a, v(u(l0))+1028))
	r = Fn11138(m, b+644, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		c = e
		goto a
	}
	a4 = Fn46840(m, a2, r, b+52)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto t
	}
	a9 = i(*S(p.Add(a, base.MemoryEA32(m, u(r), 11, 12))))
	if -1 < a9 {
		goto u
	}
	ba = *I(p.Add(a, u(r)))
	Fn9058(m, ba)
	a = m.M
u:
	if a4 != 0 {
		g = e
		n = L
		goto d
	}
	N = *I(p.Add(a, v(u(b))+52))
	if N != 0 {
		goto v
	}
	O = 0
	*I(p.Add(a, v(u(b))+16)) = l1
	Fn52178(m, 1049, O, b+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		c = O
		goto a
	}
	g = O
	n = L
d:
	ca = Fn46843(m, b+56)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto e
	}
	cc = Fn46335(m, b+104)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto e
	}
	if g == 0 {
		aa = n
		goto i
	}
	ce = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA32(m, u(ce), 8, 12)))
	m.T0[cf].(func(*base.Module, i))(m, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto e
	}
	aa = n
i:
	m.G0 = b + 656
	return aa
f:
	g = H
	n = 1
	goto d
j:
	b9 = *I(p.Add(a, v(u(b))+628))
	g = b9
	n = bY
	goto d
b:
	b5 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d == 0 {
		goto w
	}
	b6 = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA32(m, u(b6), 8, 12)))
	m.T0[b7].(func(*base.Module, i))(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto e
	}
w:
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
e:
	return 0
p:
	aC = *I(p.Add(a, base.MemoryEA32(m, 0, 17820812, 17820816)))
	if aC != 2 {
		goto x
	}
	ab = *I(p.Add(a, v(u(l3))+72))
	if ab != 0 {
		ac = ab
		goto y
	}
x:
	ac = l2
y:
	ad = 0
	aD = *I(p.Add(a, k[29]))
	aE = Fn26991(m, b+112, 512-aD, l1, ac, 9359917, ad, b+56)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		d = ad
		goto b
	}
	aG = i(*B(p.Add(a, v(u(b))+56)))
	if aG != 1 {
		goto q
	}
	ae = 0
	*I(p.Add(a, u(b))) = 512
	*I(p.Add(a, v(u(b))+4)) = b + 112
	Fn52178(m, 1860, ae, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		d = ae
		goto b
	}
	aa = 1
	goto i
h:
	aS = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA32(m, u(o), 11, 12))))
	if -1 < aT {
		goto z
	}
	aU = *I(p.Add(a, u(o)))
	Fn9058(m, aU)
	a = m.M
z:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	d = af
	goto b
r:
	aP = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA32(m, u(q), 11, 12))))
	if -1 < aQ {
		goto A
	}
	aR = *I(p.Add(a, u(q)))
	Fn9058(m, aR)
	a = m.M
A:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto h
a:
	b0 = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b1 = Fn46843(m, b+56)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		d = c
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA32(m, u(b), 628, 632)))
	b3 = Fn46335(m, b+104)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		d = ax
		goto b
	}
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	d = ax
	goto b
t:
	a6 = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = i(*S(p.Add(a, base.MemoryEA32(m, u(r), 11, 12))))
	if -1 < a7 {
		goto B
	}
	a8 = *I(p.Add(a, u(r)))
	Fn9058(m, a8)
	a = m.M
B:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	c = e
	goto a
v:
	bc = i(*B(p.Add(a, v(u(l3))+156)))
	if bc&1 == 0 {
		goto C
	}
	bd = *I(p.Add(a, v(u(l3))+48))
	if bd == 0 {
		goto D
	}
	P = 0
	*I(p.Add(a, v(u(b))+48)) = 22346
	Fn52178(m, 3833, P, b+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		c = P
		goto a
	}
	H = P
	goto f
c:
	bM = *I(p.Add(a, v(u(l0))+1024))
	G = *I(p.Add(a, base.MemoryEA32(m, u(bM), 68, 72)))
	ar = *I(p.Add(a, base.MemoryEA32(m, u(G), 36, 40)))
	as = *I(p.Add(a, base.MemoryEA32(m, u(G), 40, 44)))
	if ar == as {
		Y = 1
		goto k
	}
	bN = *I(p.Add(a, v(u(G))+32))
	bO = *I(p.Add(a, base.MemoryEA32(m, u(G), 52, 56)))
	t = ar
E:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bN+bO<<2+i(u(t)>>6)&67108860)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA32(m, u(bP+t&255<<2), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA32(m, u(bQ), 109, 110))))
	if as+-1 == t {
		Y = X
		goto k
	}
	at = 1
	if X&at != 0 {
		t = t + at
		goto E
	}
	Y = X
k:
	if Y&1 != 0 {
		av = h
		goto l
	}
	bR = *I(p.Add(a, base.MemoryEA32(m, u(l4), 116, 120)))
	bS = *I(p.Add(a, base.MemoryEA32(m, u(bR), 0, 4)))
	au = l4 + 112
F:
	f = *I(p.Add(a, base.MemoryEA32(m, u(au), 0, 4)))
	if f == bS {
		av = f
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA32(m, u(f), 4, 8)))
	Fn27069(m, l0, Z)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		c = f
		goto a
	}
	Fn27070(m, l0, Z)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		c = f
		goto a
	}
	Fn27071(m, l0, Z)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		c = f
		goto a
	}
	au = f
	goto F
C:
	bg = *I(p.Add(a, v(u(l3))+48))
	if bg != 0 {
		goto m
	}
	bh = *I(p.Add(a, base.MemoryEA32(m, u(N), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA32(m, u(bh), 72, 76)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, N)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		c = e
		goto a
	}
	if bj == 0 {
		goto m
	}
	bl = *I(p.Add(a, v(u(l0))+12))
	bm = Fn52155(m, bl, 758812, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		c = e
		goto a
	}
	*I(p.Add(a, v(u(l3))+48)) = 1
	*I(p.Add(a, v(u(l3))+44)) = bm
m:
	bo = Fn27068(m, l0, l3)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		c = e
		goto a
	}
	if bo != 0 {
		H = e
		goto f
	}
	y = *I(p.Add(a, v(u(l3))+44))
	if y != 0 {
		goto G
	}
	bq = *I(p.Add(a, v(u(l3))+24))
	if bq == 0 {
		h = y
		goto c
	}
G:
	br = *I(p.Add(a, v(u(l3))+48))
	s = Fn18321(m, b+644, y, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		c = y
		goto a
	}
	ai = 0
	bt = *I(p.Add(a, base.MemoryEA32(m, u(s), 4, 8)))
	z = i(*S(p.Add(a, base.MemoryEA32(m, u(s), 11, 12))))
	if z < ai {
		goto H
	}
	aj = z
I:
	switch aj {
	case 0:
		A = ai
		goto n
	case 1:
		goto J
	default:
	}
	A = 1
n:
	if -1 < z {
		goto K
	}
	bw = *I(p.Add(a, u(s)))
	Fn9058(m, bw)
	a = m.M
K:
	R = *I(p.Add(a, v(u(b))+52))
	bx = *I(p.Add(a, base.MemoryEA32(m, u(R), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA32(m, u(bx), 72, 76)))
	T = m.T0[by].(func(*base.Module, i) i)(m, R)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		c = R
		goto a
	}
	if A == T {
		h = T
		goto c
	}
	bA = i(*B(p.Add(a, k[30])))
	if bA != 1 {
		goto L
	}
	al = Fn15151(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		c = T
		goto a
	}
	if al == 0 {
		h = al
		goto c
	}
	C = 0
	Fn52178(m, 3826, C, C)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		c = C
		goto a
	}
	H = C
	goto f
D:
	ck = *J(p.Add(a, base.MemoryEA32(m, u(l3), 192, 200)))
	if ck == 0 {
		h = e
		goto c
	}
	Q = 0
	*I(p.Add(a, v(u(b))+32)) = 22346
	Fn52178(m, 4026, Q, b+32)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		c = Q
		goto a
	}
	H = Q
	goto f
J:
	bu = *I(p.Add(a, u(s)))
	if z < 0 {
		goto M
	}
	ak = s
N:
	bv = i(*B(p.Add(a, base.MemoryEA32(m, u(ak), 0, 1))))
	A = base.B2i32(bv&223 != 78)
	goto n
H:
	aj = bt
	goto I
M:
	ak = bu
	goto N
L:
	U = *I(p.Add(a, v(u(b))+52))
	bD = *I(p.Add(a, base.MemoryEA32(m, u(U), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA32(m, u(bD), 72, 76)))
	D = m.T0[bE].(func(*base.Module, i) i)(m, U)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		c = U
		goto a
	}
	if A|(D^1) != 0 {
		h = D
		goto c
	}
	E = 3824
	am = 0
	bG = *I(p.Add(a, base.MemoryEA32(m, u(l0), 1756, 1760)))
	bH = *I(p.Add(a, base.MemoryEA32(m, u(bG), 52, 56)))
	V = am
	F = -40
O:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(k[6]))), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(k[7]))), 0, 4)))
	if E < W {
		goto o
	}
	if an+W <= E {
		goto o
	}
	bI = *I(p.Add(a, base.MemoryEA32(m, u(bH), 4, 8)))
	ao = 2
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI+(E-W)<<(uint(ao)%32)+V<<(uint(ao)%32))), 0, 4)))
	aq = bJ
P:
	bK = Fn24115(m, l0, E, am, 1, aq, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		c = D
		goto a
	}
	h = D
	goto c
Q:
	aq = 433701
	goto P
o:
	ap = F + 4
	if ap != 0 {
		V = an + V
		F = ap
		goto O
	}
	goto Q
l:
	bW = *I(p.Add(a, v(u(b))+52))
	l = 0
	bX = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 9072, 9073))))
	aw = 1
	bY = Fn27072(m, l0, bW, l1, l2, l2, b+112, l3, l4, l, l5, l6, (K|bX)&aw, l, l7, b+644, b+640, aw, b+636, b+632, l, l, l, l, b+628, l8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		c = av
		goto a
	}
	goto j
	goto j
}
func Fn30358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, T, e, f, aP, g, U, y, V, q, r, s, z, aQ, aR i
	var W, aS, aT, aU, aV, aW, X, aX, aY, Y, aZ, E, F, G, a0, a1 i
	var Z, aa, a2, K, L, N, ab, ac, a3, a4, t, ad, k, O, ae, af i
	var ag, a5, a6, P, a7, a8, ah, ai, aj, a9, ba, ak, bb, al, bc, bd i
	var A, be, am, bf, bg, bh, bi, n, bj, bk, bl, bm, C, bn, an, bo i
	var bp, ao, l, Q, ap, aq, ar, bq, br, R, bs, bt, as, at, bu, bv i
	var au, bw, av, bx, by, aw, bz, ax, bA, bB, bC, bD, w, bE, bF, bG i
	var ay, bH, bI, az, bJ, bK, bL, bM, bN, bO, bP, bQ, x, bR, aA, bS i
	var bT, bU, bV, bW, aB, bX, bY, bZ, b0, b1, b2, b3, aC, b4, b5, aD i
	var b6, b7, aE, b8, b9, aF, ca, o i
	var aG, aH, aI, S, aJ, cb, aK, aL, aM, aN, cc, cd, ce, cf d
	var cg, ch, ci, cj, ck, cl j
	_, _ = bI, bN
	aO = m.G0
	c = aO - 368
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto b
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(S, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto b
	}
	cb = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(cb, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto b
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, S)), d(3.141592653589793)) != 0 {
		goto i
	}
	aN = aM
j:
	if base.F64_lt(aN, aK) != 0 {
		y = 1
		goto c
	}
b:
	U = 1
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(cc, cd) != 0 {
		y = U
		goto c
	}
	ce = *D(p.Add(a, v(u(e))+8))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(ce, cf) != 0 {
		y = U
		goto c
	}
	y = 0
c:
	m.G0 = g + 16
	if y != 0 {
		o = 1
		goto a
	}
	V = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != V {
		goto k
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		o = V
		goto a
	}
k:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto l
	}
	X = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+X) < u(aY) {
		o = X
		goto a
	}
l:
	Y = *I(p.Add(a, v(u(l1))+16))
	if -1 < Y {
		goto m
	}
	E = W + 4
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+360)) = G
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l2))+12))
	Z = a0 + a1*44
	aa = *I(p.Add(a, v(u(l2))+16))
	if -1 < aa {
		goto o
	}
	K = Z + 4
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(c))+356)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+352)) = N
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	a3 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+348)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+344)) = a4
	t = 0
	*I(p.Add(a, v(u(c))+340)) = t
	*I(p.Add(a, v(u(c))+336)) = t
	*I(p.Add(a, v(u(c))+332)) = t
	ad = c + 360
	k = c + 340
	O = c + 336
	ae = c + 332
	af = c + 348
	ag = c + 344
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l1))+56))
	P = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a5 + (t-a6)*P
	a7 = *I(p.Add(a, u(ad)))
	a8 = *I(p.Add(a, v(u(l1))+60))
	ah = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a7 + (t-a8)*P + ah
	ai = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ai + ah
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = ai
q:
	aj = *I(p.Add(a, u(k)))
	a9 = *I(p.Add(a, u(ae)))
	if aj == a9 {
		goto f
	}
	ba = Fn29994(m, ac, aj+-24, l1+P, f, s)
	a = m.M
	if ba == 0 {
		goto f
	}
	ak = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ak + -24
	*I(p.Add(a, u(O))) = ak
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	al = 1
	*I(p.Add(a, u(af))) = bb + al
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bc + al
	goto q
a:
	m.G0 = c + 368
	return o
i:
	aN = S
	goto j
m:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	E = aZ + Y*24
	goto n
o:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	K = a2 + aa*24
	goto p
r:
	A = 1
	*B(p.Add(a, v(u(c))+328)) = b(A)
	*I(p.Add(a, v(u(c))+324)) = F
	*I(p.Add(a, v(u(c))+320)) = G
	be = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+316)) = be
	Fn30283(m, c+316, A)
	a = m.M
	am = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+340)) = am
	*I(p.Add(a, v(u(c))+336)) = am + -24
	Fn30283(m, c+316, 1)
	a = m.M
s:
	bf = *I(p.Add(a, v(u(c))+336))
	bg = *I(p.Add(a, v(u(c))+332))
	if bf == bg {
		o = A
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+340))
	bi = Fn29994(m, 0-ac, bh+-24, e, f, s)
	a = m.M
	if bi != 0 {
		o = A
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+280)) = b(n)
	bj = 1
	*B(p.Add(a, v(u(c))+276)) = b(bj)
	*I(p.Add(a, v(u(c))+272)) = F
	*I(p.Add(a, v(u(c))+268)) = G
	bk = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bk
	bl = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+252)) = bl
	*I(p.Add(a, v(u(c))+248)) = l1
	bm = *I(p.Add(a, v(u(c))+336))
	C = -24
	*I(p.Add(a, v(u(c))+260)) = bm + C
	bn = *I(p.Add(a, v(u(c))+340))
	*I(p.Add(a, v(u(c))+256)) = bn + C
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = cg
	an = z + 8
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = ch
	bo = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bo
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bp
	*I(p.Add(a, v(u(c))+236)) = n
	*I(p.Add(a, v(u(c))+232)) = n
	*I(p.Add(a, v(u(c))+228)) = n
	ao = c + 352
	l = c + 236
	Q = c + 232
	ap = c + 228
	aq = c + 244
	ar = c + 240
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	br = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bq + (n-br)*R
	bs = *I(p.Add(a, u(ao)))
	bt = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bs + (n-bt)*R + C
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + C
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
t:
	at = *I(p.Add(a, u(l)))
	bu = *I(p.Add(a, u(ap)))
	if at == bu {
		goto g
	}
	bv = Fn29994(m, ab, at+-24, l2+R, e, s)
	a = m.M
	if bv == 0 {
		goto g
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = bw + av
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bx + av
	goto t
f:
	bd = *I(p.Add(a, u(O)))
	*I(p.Add(a, u(k))) = bd
	goto r
u:
	o = 0
	goto a
v:
	aw = 1
	*B(p.Add(a, v(u(c))+224)) = b(aw)
	*I(p.Add(a, v(u(c))+220)) = L
	*I(p.Add(a, v(u(c))+216)) = N
	bz = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bz
	Fn30283(m, c+212, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ax
	*I(p.Add(a, v(u(c))+232)) = ax + -24
	Fn30283(m, c+212, 1)
	a = m.M
w:
	bA = *I(p.Add(a, v(u(c))+232))
	bB = *I(p.Add(a, v(u(c))+228))
	if bA == bB {
		goto h
	}
	bC = *I(p.Add(a, v(u(c))+236))
	bD = Fn29994(m, 0-ab, bC+-24, f, e, s)
	a = m.M
	if bD != 0 {
		goto h
	}
	w = 0
	*B(p.Add(a, v(u(c))+176)) = b(w)
	*B(p.Add(a, v(u(c))+172)) = b(w)
	*I(p.Add(a, v(u(c))+168)) = L
	*I(p.Add(a, v(u(c))+164)) = N
	bE = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+160)) = bE
	bF = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+148)) = bF
	bG = *I(p.Add(a, v(u(c))+232))
	ay = -24
	*I(p.Add(a, v(u(c))+156)) = bG + ay
	bH = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+152)) = bH + ay
	*I(p.Add(a, v(u(c))+144)) = l2
	ci = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ci
	cj = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = cj
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bI = Fn30236(m, c+32)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+52)) = az
	*I(p.Add(a, v(u(c))+36)) = aS
	*I(p.Add(a, v(u(c))+108)) = az
	*I(p.Add(a, v(u(c))+92)) = aR
	bJ = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+48)) = bJ
	ck = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ck
	bK = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+104)) = bK
	cl = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cl
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bM = *I(p.Add(a, u(r)))
	bN = Fn30234(m, c+248, c+144, c, z, s, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto x
	}
	bP = *I(p.Add(a, u(r)))
	bQ = *I(p.Add(a, v(u(r))+4))
	x = bP + (bL - bM)
y:
	if x == bQ {
		goto z
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(x+32)), 0, 4)))
	switch bR + -3 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
d:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(x+88)), 0, 4)))
	switch bW + -3 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
e:
	x = x + 144
	goto y
g:
	by = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = by
	goto v
h:
	b7 = *I(p.Add(a, v(u(c))+340))
	aE = -24
	*I(p.Add(a, v(u(c))+340)) = b7 + aE
	b8 = *I(p.Add(a, v(u(c))+336))
	*I(p.Add(a, v(u(c))+336)) = b8 + aE
	b9 = *I(p.Add(a, v(u(c))+348))
	aF = 1
	*I(p.Add(a, v(u(c))+348)) = b9 + aF
	Fn30283(m, c+316, aF)
	a = m.M
	ca = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = ca + 1
	goto s
x:
	return 0
z:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 9, 1))))
	if b2 != 0 {
		goto u
	}
	b3 = *I(p.Add(a, v(u(c))+236))
	aC = -24
	*I(p.Add(a, v(u(c))+236)) = b3 + aC
	b4 = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = b4 + aC
	b5 = *I(p.Add(a, v(u(c))+244))
	aD = 1
	*I(p.Add(a, v(u(c))+244)) = b5 + aD
	Fn30283(m, c+212, aD)
	a = m.M
	b6 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = b6 + 1
	goto w
A:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 9, 1))) = b(bV)
	goto d
B:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if 247 < u((bS+-58)&255) {
		goto d
	}
	bT = 50
	*B(p.Add(a, u(aA))) = b(bT)
	goto d
C:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 9, 1))) = b(b0)
	goto e
D:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 247 < u((bX+-58)&255) {
		goto e
	}
	bY = 50
	*B(p.Add(a, u(aB))) = b(bY)
	goto e
}
func Fn37559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bE, c, bF, bG, f, bH, bI, O, bJ, bK, aB, aC, aD, af, x, aE i
	var bL, ag, P, aF, aG, e, y, ah, ai, Q, aH, aI, aJ, aK, aL, bM i
	var bN, z, bO, bP, bQ, bR, A, q, bS, bT, aM, aN, aO, bU, r, bV i
	var bW, aP, aQ, aR, aj, aS, ak, bX, bY, bZ, R, b0, aT, aU, C, aV i
	var al, aW, aX, E, F, s, aY, b1, b2, b3, b4, aZ, a0, b5, G, b6 i
	var b7, b8, b9, ca, cb, cc, a1, S, a2, a3, a4, cd, ce, cf, cg, a5 i
	var T, ch, ci, cj, ck, a6, cl, a7, a8, cm, t, cn, co, a9, cp, cq i
	var ba, cr, cs, ct, bb, bc, U, V, bd, cu, H, be, cv, K, bf, bg i
	var bh, bi, bj, bk, am, L, bl, g, bm, bn, bo, an, ao, N, cw, cx i
	var bp, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH i
	var bq, ap, br, cI, cJ, cK, W, X, cL, bs, bt, cM, cN, bu, cO, cP d
	var bv, bw, bx, cQ, cR, by, aq, cS, cT, bz, cU, cV, bA, cW d
	var bB, cX, Y, ar, as, at, l, au, av, cY, cZ, Z, aa, ab, c0, c1 j
	var c2, c3, n, h, aw, o, ax, ay, c4, c5, ac, ad, ae, w, k, az j
	var bC, aA, bD, c6 j
	_, _, _, _, _, _, _ = bK, bQ, bS, bY, cd, cB, cF
	bE = m.G0
	c = bE - 112
	m.G0 = c
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 44, 4)))
	f = m.T0[bG].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if f == 0 {
		goto j
	}
	bq = Fn37561(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	O = c + 72
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = O
	bB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = bB
	*I(p.Add(a, v(u(c))+64)) = 0
	*J(p.Add(a, v(u(c))+56)) = bB
	Fn37562(m, c+56, f+1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = base.B2i32(f == 1)
	if f == 1 {
		goto t
	}
	aB = -24
u:
	aC = base.F64_gt(bq, d(0))
	aD = 0
	af = aD
	x = aD
v:
	if 3 < u(x) {
		goto e
	}
	switch x + -1 {
	case 0, 2:
		aE = i(u(f) >> 2)
		goto k
	case 1:
		goto w
	default:
		ag = af
	}
x:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aF = P + ag*24
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = ag
	y = P
	ah = 0
	ap = d(-1)
y:
	if y != aG {
		goto z
	}
	ai = O
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if Q == 0 {
		goto A
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if u(e) < u(aH) {
		ai = Q
		goto l
	}
	if u(e) <= u(aH) {
		goto m
	}
	ai = Q + 4
	goto l
a:
	cE = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cF = Fn29799(m, c+56)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 4, 4)))
	Fn37567(m, cH)
	a = m.M
	{
		m.ExcTag = u(cE)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
b:
	return
j:
	m.G0 = c + 112
	return
t:
	aB = 0
	goto u
e:
	cB = Fn29799(m, c+56)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 4, 4)))
	Fn37567(m, cD)
	a = m.M
	goto j
k:
	bL = base.I32_rem_u_s(aE+af, f)
	ag = bL
	goto x
w:
	aE = i(u(f) >> 3)
	goto k
m:
	af = e
	x = x + 1
	goto v
c:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 44, 4)))
	cj = m.T0[ci].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 2 {
		goto n
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a7 = cl + -24
	a8 = 0
	cm = m.G0
	t = cm - 16
	m.G0 = t
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = cQ
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 8)))
	*D(p.Add(a, u(t))) = cR
	cn = Fn29370(m, t+8, t)
	a = m.M
	if cn == a8 {
		a9 = a8
		goto B
	}
	co = Fn29440(m, a6, a7)
	a = m.M
	a9 = co
B:
	m.G0 = t + 16
	if a9 == 0 {
		goto n
	}
	Fn31621(m, l1+4, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
n:
	by = Fn37561(m, l1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aq = d(0)
	if base.F64_gt(by, aq) != 0 {
		goto C
	}
	ba = (base.F64_lt(by, aq) ^ base.F64_lt(bq, aq) ^ -1) & (aC ^ 1)
D:
	if ba != 0 {
		goto e
	}
	cr = *I(p.Add(a, u(l1)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 48, 4)))
	m.T0[cs].(func(*base.Module, i))(m, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	if x != 0 {
		goto o
	}
	Y = 0
	bb = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, v(u(l0))+8))
	if bb == bc {
		n = Y
		h = Y
		goto p
	}
	U = bb
	ar = Y
	as = Y
E:
	V = U + 24
	if V == bc {
		n = ar
		h = as
		goto p
	}
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	cT = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	bz = base.F64_sub(cS, cT)
	cU = *D(p.Add(a, v(u(U))+8))
	cV = *D(p.Add(a, v(u(V))+8))
	bA = base.F64_sub(cU, cV)
	bd = c + 32
	cu = m.G0
	H = cu - 16
	m.G0 = H
	at = base.I64_reinterpret_f64(base.F64_sqrt(base.F64_add(base.F64_mul(bz, bz), base.F64_add(base.F64_mul(bA, bA), d(0)))))
	l = at & 4503599627370495
	au = j(v(at)>>52) & 2047
	if au == 0 {
		goto F
	}
	if au == 2047 {
		goto G
	}
	Z = l << 60
	aa = au + 15360
	ab = j(v(l) >> 4)
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 8))) = aa<<48 | at&j(-9223372036854775807-1) | ab
	m.G0 = H + 16
	c0 = *J(p.Add(a, v(u(c))+32))
	c1 = *J(p.Add(a, v(u(c))+40))
	Fn9591(m, c+16, ar, as, c0, c1)
	a = m.M
	c2 = *J(p.Add(a, v(u(c))+24))
	c3 = *J(p.Add(a, v(u(c))+16))
	U = V
	ar = c3
	as = c2
	goto E
H:
	cf = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cg = m.G0
	a5 = 16
	T = cg - a5
	m.G0 = T
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4))) = R
	Fn37542(m, T+12)
	a = m.M
	m.G0 = T + a5
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto a
I:
	a4 = *I(p.Add(a, u(z)))
	cd = Fn37564(m, a4, a4+24, l1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto c
z:
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8)))
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 16, 8)))
	bu = base.F64_sub(cM, cN)
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 8)))
	cP = *D(p.Add(a, v(u(aF))+8))
	bv = base.F64_sub(cO, cP)
	bw = base.F64_add(base.F64_mul(bu, bu), base.F64_add(base.F64_mul(bv, bv), d(0)))
	a2 = base.F64_gt(bw, ap)
	if a2 != 0 {
		goto J
	}
	bx = ap
K:
	if a2 != 0 {
		goto L
	}
	a3 = e
M:
	e = a3
	y = y + 24
	ah = ah + 1
	ap = bx
	goto y
A:
	if e == f+-1 {
		goto N
	}
	aI = e
O:
	if f == 1 {
		goto P
	}
	aJ = aI
Q:
	aK = aJ * 24
	aL = P + aK
	bM = Fn37563(m, aL, aG+aB, c+56)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	z = Fn37563(m, P, aL, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *I(p.Add(a, v(u(l0))+4))
	bQ = Fn32201(m, z, bP+aK)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(c))+60))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == q {
		goto R
	}
	br = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(br, d(0)) == 0 {
		goto S
	}
R:
	bS = Fn37564(m, q, A, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
N:
	aI = 0
	goto O
P:
	aJ = e
	goto Q
S:
	aM = A - q
	if aM != 48 {
		aj = A
		aS = aM
		ak = q
		W = br
		goto T
	}
	aN = A + -24
	aO = 0
	bU = m.G0
	r = bU - 16
	m.G0 = r
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = cI
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 8)))
	*D(p.Add(a, u(r))) = cJ
	bV = Fn29370(m, r+8, r)
	a = m.M
	if bV == aO {
		aP = aO
		goto U
	}
	bW = Fn29440(m, q, aN)
	a = m.M
	aP = bW
U:
	m.G0 = r + 16
	if aP != 0 {
		goto I
	}
	aQ = *I(p.Add(a, v(u(c))+60))
	aR = *I(p.Add(a, u(z)))
	cK = *D(p.Add(a, u(l2)))
	aj = aQ
	aS = aQ - aR
	ak = aR
	W = cK
T:
	bX = base.I32_div_s(aS, i(24))
	if u(bX) < 3 {
		goto V
	}
	if base.F64_lt(W, d(0)) == 0 {
		goto W
	}
V:
	bY = Fn37564(m, ak, aj, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto c
W:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = base.F64_mul(W, W)
	R = Fn37537(m, c+100, ak, aj)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 1))) = b(aU)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 1))) = b(aU)
	*I(p.Add(a, v(u(c))+96)) = 2
	aV = c + 80
	al = c + 96
	aW = c + 95
	aX = C + -8
	E = aT
X:
	if u(C-E) < 17 {
		goto g
	}
	F = E + 8
	X = d(-1)
	s = C
Y:
	if F != aX {
		goto Z
	}
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	if base.F64_lt(cL, X) == 0 {
		goto g
	}
	if s == C {
		goto g
	}
	aY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 1))) = b(aY)
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = b1 + aY
	Fn37538(m, E, s+8, aV, al, aW)
	a = m.M
	E = s
	goto X
aa:
	b5 = *I(p.Add(a, u(R)))
	G = b5
ab:
	b6 = *I(p.Add(a, v(u(c))+104))
	if G == b6 {
		goto ac
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 1))))
	if b7 != 1 {
		goto ad
	}
	b8 = *I(p.Add(a, u(G)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 28, 4)))
	m.T0[ca].(func(*base.Module, i, i))(m, l1, b8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto H
	}
ad:
	G = G + 8
	goto ab
g:
	goto aa
Z:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	bs = Fn37541(m, aW, b2, b3, b4)
	a = m.M
	aZ = base.F64_lt(X, bs)
	if aZ != 0 {
		goto ae
	}
	bt = X
af:
	if aZ != 0 {
		goto ag
	}
	a0 = s
ah:
	F = F + 8
	X = bt
	s = a0
	goto Y
ae:
	bt = bs
	goto af
ag:
	a0 = F
	goto ah
ac:
	cc = m.G0
	a1 = 16
	S = cc - a1
	m.G0 = S
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4))) = R
	Fn37542(m, S+12)
	a = m.M
	m.G0 = S + a1
	goto c
J:
	bx = bw
	goto K
L:
	a3 = ah
	goto M
C:
	ba = aC
	goto D
o:
	bl = *I(p.Add(a, v(u(c))+72))
	if bl == 0 {
		an = O
		ao = O
		goto q
	}
	g = bl
r:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if u(bm) <= u(e) {
		goto ai
	}
	bn = *I(p.Add(a, u(g)))
	if bn != 0 {
		g = bn
		goto r
	}
	an = g
	ao = g
q:
	N = Fn9012(m, 20)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4))) = e
	*I(p.Add(a, v(u(N))+8)) = an
	cx = *I(p.Add(a, v(u(c))+68))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	if bp == 0 {
		goto aj
	}
	*I(p.Add(a, v(u(c))+68)) = bp
aj:
	cy = *I(p.Add(a, v(u(c))+72))
	Fn13373(m, cy, N)
	a = m.M
	cz = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = cz + 1
ak:
	Fn29814(m, z)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto m
p:
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	cv = m.G0
	K = cv - 16
	m.G0 = K
	aw = base.I64_reinterpret_f64(base.F64_mul(cW, d(3)))
	o = aw & 4503599627370495
	ax = j(v(aw)>>52) & 2047
	if ax == 0 {
		goto al
	}
	if ax == 2047 {
		goto am
	}
	ac = o << 60
	ad = ax + 15360
	ae = j(v(o) >> 4)
h:
	*J(p.Add(a, u(c))) = ac
	*J(p.Add(a, v(u(c))+8)) = ad<<48 | aw&j(-9223372036854775807-1) | ae
	m.G0 = K + 16
	w = *J(p.Add(a, u(c)))
	k = *J(p.Add(a, v(u(c))+8))
	bg = 1
	az = h & 9223372036854775807
	bC = 9223090561878065152
	if az == bC {
		goto an
	}
	bh = base.B2i32(v(bC) < v(az))
ao:
	if bh != 0 {
		am = bg
		goto i
	}
	aA = k & 9223372036854775807
	bD = 9223090561878065152
	if aA == bD {
		goto ap
	}
	bi = base.B2i32(v(bD) < v(aA))
aq:
	if bi != 0 {
		am = bg
		goto i
	}
	if base.B2i32(w|n|(aA|az) == 0) == 0 {
		goto ar
	}
	L = 0
d:
	if L < 0 {
		goto e
	}
	goto o
F:
	if base.B2i32(l == 0) == 0 {
		goto as
	}
	av = 0
	Z = av
	aa = av
	ab = av
	goto f
G:
	Z = l << 60
	aa = 32767
	ab = j(v(l) >> 4)
	goto f
as:
	be = base.I32_wrap_i64(base.I64_clz(l))
	Fn9606(m, H, l, 0, be+49)
	a = m.M
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	cZ = *J(p.Add(a, u(H)))
	Z = cZ
	aa = base.I64_extend_i32_u(15372 - be)
	ab = cY ^ 281474976710656
	goto f
al:
	if base.B2i32(o == 0) == 0 {
		goto at
	}
	ay = 0
	ac = ay
	ad = ay
	ae = ay
	goto h
am:
	ac = o << 60
	ad = 32767
	ae = j(v(o) >> 4)
	goto h
at:
	bf = base.I32_wrap_i64(base.I64_clz(o))
	Fn9606(m, K, o, 0, bf+49)
	a = m.M
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	c5 = *J(p.Add(a, u(K)))
	ac = c5
	ad = base.I64_extend_i32_u(15372 - bf)
	ae = c4 ^ 281474976710656
	goto h
i:
	L = am
	goto d
an:
	bh = base.B2i32(n != 0)
	goto ao
ap:
	bi = base.B2i32(w != 0)
	goto aq
ar:
	if k&h < 0 {
		goto au
	}
	if h == k {
		goto av
	}
	bj = base.B2i32(h < k)
aw:
	if bj == 0 {
		goto ax
	}
	L = -1
	goto d
au:
	if h == k {
		goto ay
	}
	bk = base.B2i32(k < h)
az:
	if bk == 0 {
		goto aA
	}
	L = -1
	goto d
ax:
	L = base.B2i32(n^w|(h^k) != 0)
	goto d
av:
	bj = base.B2i32(v(n) < v(w))
	goto aw
aA:
	am = base.B2i32(n^w|(h^k) != 0)
	goto i
ay:
	bk = base.B2i32(v(w) < v(n))
	goto az
s:
	an = g
	ao = g + 4
	goto q
ai:
	if u(e) <= u(bm) {
		goto ak
	}
	bo = *I(p.Add(a, v(u(g))+4))
	if bo != 0 {
		g = bo
		goto r
	}
	goto s
	goto s
}
func Fn37928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, q, ad, f, g, r, ae, e, s, t, aV, aW, aX, af, aY i
	var aZ, a0, a1, a2, ag, a3, a4, ah, a5, T, U, V, a6, a7, ai, aj i
	var a8, W, X, Y, ak, al, a9, ba, w, am, k, Z, an, ao, ap, bb i
	var bc, aa, bd, be, aq, ar, as, bf, bg, at, bh, au, bi, bj, z, bk i
	var av, bl, bm, bn, bo, n, bp, bq, br, bs, A, bt, bu, bv, aw, l i
	var ab, ax, ay, az, bw, bx, ac, by, bz, aA, aB, bA, bB, aC, bC, aD i
	var bD, bE, aE, bF, aF, bG, bH, bI, bJ, x, bK, bL, bM, aG, bN, bO i
	var aH, bP, bQ, bR, bS, bT, bU, bV, bW, y, bX, C, bY, bZ, b0, b1 i
	var b2, E, b3, b4, b5, b6, b7, F, b8, aI, b9, ca, cb, G, cc, cd i
	var aJ, ce, cf, cg, K, ch, aK, ci, cj, ck, L, cl, cm, aL, cn, co i
	var cp, cq, N, cr, cs, ct, cu, cv, O, cw, cx, cy, cz, cA, P, cB i
	var aM, cC, cD, cE, Q, cF, cG, aN, cH, cI, cJ, R, cK, aO, cL, cM i
	var cN, S, cO, cP, aP, cQ, cR, cS, cT, cU, cV, aQ, cW, cX, aR, cY i
	var cZ, aS, c0, c1, aT, c2, o i
	var c3, c4, c5, c6, c7, c8, c9, da d
	var db, dc j
	_, _ = bO, bT
	aU = m.G0
	c = aU - 304
	m.G0 = c
	q = 1
	ad = 24
	f = l1 + ad
	g = l2 + ad
	c3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_lt(c3, c4) != 0 {
		r = q
		goto b
	}
	c5 = *D(p.Add(a, u(f)))
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_gt(c5, c6) != 0 {
		r = q
		goto b
	}
	c7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	c8 = *D(p.Add(a, v(u(g))+8))
	if base.F64_lt(c7, c8) != 0 {
		r = q
		goto b
	}
	c9 = *D(p.Add(a, v(u(f))+8))
	da = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(c9, da) != 0 {
		r = q
		goto b
	}
	r = 0
b:
	if r != 0 {
		o = q
		goto a
	}
	ae = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aV = *I(p.Add(a, v(u(l0))+16))
	aW = *I(p.Add(a, v(u(l0))+12))
	aX = *I(p.Add(a, v(u(l0))+8))
	af = *I(p.Add(a, v(u(l0))+4))
	aY = *I(p.Add(a, u(l0)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aZ != ae {
		goto l
	}
	a0 = *I(p.Add(a, v(u(l1))+64))
	a1 = *I(p.Add(a, v(u(l1))+68))
	if u(a0+1) < u(a1) {
		o = ae
		goto a
	}
l:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if a2 != 1 {
		goto m
	}
	ag = 1
	a3 = *I(p.Add(a, v(u(l2))+64))
	a4 = *I(p.Add(a, v(u(l2))+68))
	if u(a3+ag) < u(a4) {
		o = ag
		goto a
	}
m:
	ah = *I(p.Add(a, v(u(l1))+16))
	if -1 < ah {
		goto n
	}
	T = af + 4
o:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = V
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	a7 = *I(p.Add(a, v(u(l2))+12))
	ai = a6 + a7*44
	aj = *I(p.Add(a, v(u(l2))+16))
	if -1 < aj {
		goto p
	}
	W = ai + 4
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = Y
	ak = *I(p.Add(a, u(l2)))
	al = *I(p.Add(a, u(l1)))
	a9 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = ba
	w = 0
	*I(p.Add(a, v(u(c))+276)) = w
	*I(p.Add(a, v(u(c))+272)) = w
	*I(p.Add(a, v(u(c))+268)) = w
	am = c + 296
	k = c + 276
	Z = c + 272
	an = c + 268
	ao = c + 284
	ap = c + 280
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bc = *I(p.Add(a, v(u(l1))+56))
	aa = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + (w-bc)*aa
	bd = *I(p.Add(a, u(am)))
	be = *I(p.Add(a, v(u(l1))+60))
	aq = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bd + (w-be)*aa + aq
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + aq
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = ar
r:
	as = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(an)))
	if as == bf {
		goto e
	}
	bg = Fn29510(m, al, as+-24, l1+aa, g, t)
	a = m.M
	if bg == 0 {
		goto e
	}
	at = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = at + -24
	*I(p.Add(a, u(Z))) = at
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ao))) = bh + au
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bi + au
	goto r
a:
	m.G0 = c + 304
	return o
n:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 28, 4)))
	T = a5 + ah*24
	goto o
p:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	W = a8 + aj*24
	goto q
s:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = U
	*I(p.Add(a, v(u(c))+256)) = V
	bk = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = bk
	Fn30981(m, c+252, z)
	a = m.M
	av = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = av
	*I(p.Add(a, v(u(c))+272)) = av + -24
	Fn30981(m, c+252, 1)
	a = m.M
t:
	bl = *I(p.Add(a, v(u(c))+272))
	bm = *I(p.Add(a, v(u(c))+268))
	if bl == bm {
		o = z
		goto a
	}
	bn = *I(p.Add(a, v(u(c))+276))
	bo = Fn29510(m, 0-al, bn+-24, f, g, t)
	a = m.M
	if bo != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+248)) = b(n)
	bp = 1
	*B(p.Add(a, v(u(c))+244)) = b(bp)
	*I(p.Add(a, v(u(c))+240)) = U
	*I(p.Add(a, v(u(c))+236)) = V
	bq = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = bq
	br = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = br
	*I(p.Add(a, v(u(c))+216)) = l1
	bs = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = bs + A
	bt = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = bt + A
	bu = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = bu
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = bv
	*I(p.Add(a, v(u(c))+204)) = n
	*I(p.Add(a, v(u(c))+200)) = n
	*I(p.Add(a, v(u(c))+196)) = n
	aw = c + 288
	l = c + 204
	ab = c + 200
	ax = c + 196
	ay = c + 212
	az = c + 208
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	bx = *I(p.Add(a, v(u(l2))+56))
	ac = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bw + (n-bx)*ac
	by = *I(p.Add(a, u(aw)))
	bz = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = by + (n-bz)*ac + A
	aA = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = aA + A
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aA
u:
	aB = *I(p.Add(a, u(l)))
	bA = *I(p.Add(a, u(ax)))
	if aB == bA {
		goto f
	}
	bB = Fn29510(m, ak, aB+-24, l2+ac, f, t)
	a = m.M
	if bB == 0 {
		goto f
	}
	aC = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = aC + -24
	*I(p.Add(a, u(ab))) = aC
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aD = 1
	*I(p.Add(a, u(ay))) = bC + aD
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(az))) = bD + aD
	goto u
e:
	bj = *I(p.Add(a, u(Z)))
	*I(p.Add(a, u(k))) = bj
	goto s
v:
	o = 0
	goto a
w:
	aE = 1
	*B(p.Add(a, v(u(c))+192)) = b(aE)
	*I(p.Add(a, v(u(c))+188)) = X
	*I(p.Add(a, v(u(c))+184)) = Y
	bF = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = bF
	Fn30981(m, c+180, aE)
	a = m.M
	aF = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = aF
	*I(p.Add(a, v(u(c))+200)) = aF + -24
	Fn30981(m, c+180, 1)
	a = m.M
x:
	bG = *I(p.Add(a, v(u(c))+200))
	bH = *I(p.Add(a, v(u(c))+196))
	if bG == bH {
		goto g
	}
	bI = *I(p.Add(a, v(u(c))+204))
	bJ = Fn29510(m, 0-ak, bI+-24, g, f, t)
	a = m.M
	if bJ != 0 {
		goto g
	}
	x = 0
	*B(p.Add(a, v(u(c))+176)) = b(x)
	*B(p.Add(a, v(u(c))+172)) = b(x)
	*I(p.Add(a, v(u(c))+168)) = X
	*I(p.Add(a, v(u(c))+164)) = Y
	bK = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bK
	bL = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = bL
	bM = *I(p.Add(a, v(u(c))+200))
	aG = -24
	*I(p.Add(a, v(u(c))+156)) = bM + aG
	bN = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = bN + aG
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bO = Fn35543(m, c+32)
	a = m.M
	aH = -1
	*I(p.Add(a, v(u(c))+52)) = aH
	*I(p.Add(a, v(u(c))+36)) = aY
	*I(p.Add(a, v(u(c))+108)) = aH
	*I(p.Add(a, v(u(c))+92)) = aX
	bP = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bP
	db = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = db
	bQ = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = bQ
	dc = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = dc
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bS = *I(p.Add(a, u(s)))
	bT = Fn37211(m, c+216, c+144, c, aV, t, s)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto y
	}
	bV = *I(p.Add(a, u(s)))
	bW = *I(p.Add(a, v(u(s))+4))
	y = bV + (bR - bS)
z:
	if y == bW {
		goto A
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch bX + -1 {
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
c:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	switch cq + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	}
d:
	y = y + 144
	goto z
f:
	bE = *I(p.Add(a, u(ab)))
	*I(p.Add(a, u(l))) = bE
	goto w
g:
	cZ = *I(p.Add(a, v(u(c))+276))
	aS = -24
	*I(p.Add(a, v(u(c))+276)) = cZ + aS
	c0 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = c0 + aS
	c1 = *I(p.Add(a, v(u(c))+284))
	aT = 1
	*I(p.Add(a, v(u(c))+284)) = c1 + aT
	Fn30981(m, c+252, aT)
	a = m.M
	c2 = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = c2 + 1
	goto t
y:
	return 0
A:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(cT)), 9, 1))))
	if cU != 0 {
		goto v
	}
	cV = *I(p.Add(a, v(u(c))+204))
	aQ = -24
	*I(p.Add(a, v(u(c))+204)) = cV + aQ
	cW = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = cW + aQ
	cX = *I(p.Add(a, v(u(c))+212))
	aR = 1
	*I(p.Add(a, v(u(c))+212)) = cX + aR
	Fn30981(m, c+180, aR)
	a = m.M
	cY = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = cY + 1
	goto x
D:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 1))))
	if aK == 70 {
		goto J
	}
	if aK != 48 {
		goto K
	}
J:
	ci = 1
	*B(p.Add(a, v(u(K))+9)) = b(ci)
L:
	L = *I(p.Add(a, u(e)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 2, 1))))
	aL = cm + -48
	if 22 < u(aL) {
		goto h
	}
	if i(1)<<(uint(aL)%32)&4194307 == 0 {
		goto h
	}
	cn = 1
	*B(p.Add(a, v(u(L))+9)) = b(cn)
M:
	goto c
E:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 1))))
	if aI == 70 {
		goto N
	}
	if aI != 48 {
		goto O
	}
N:
	b9 = 1
	*B(p.Add(a, v(u(F))+9)) = b(b9)
P:
	G = *I(p.Add(a, u(e)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 1))))
	aJ = cd + -48
	if 22 < u(aJ) {
		goto i
	}
	if i(1)<<(uint(aJ)%32)&4194307 == 0 {
		goto i
	}
	ce = 1
	*B(p.Add(a, v(u(G))+9)) = b(ce)
Q:
	goto c
C:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 1))))
	if b4 != 70 {
		goto R
	}
	b5 = 1
	*B(p.Add(a, v(u(E))+9)) = b(b5)
S:
	goto c
B:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 1))))
	if bZ != 70 {
		goto T
	}
	b0 = 1
	*B(p.Add(a, v(u(C))+9)) = b(b0)
U:
	goto c
T:
	b1 = i(*B(p.Add(a, v(u(C))+4)))
	if 245 < u((b1+-58)&255) {
		goto V
	}
	b2 = 48
	*B(p.Add(a, v(u(C))+4)) = b(b2)
V:
	goto U
R:
	b6 = i(*B(p.Add(a, v(u(E))+4)))
	if 245 < u((b6+-58)&255) {
		goto W
	}
	b7 = 48
	*B(p.Add(a, v(u(E))+4)) = b(b7)
W:
	goto S
O:
	ca = i(*B(p.Add(a, v(u(F))+4)))
	if 246 < u((ca+-58)&255) {
		goto X
	}
	cb = 49
	*B(p.Add(a, v(u(F))+4)) = b(cb)
X:
	goto P
i:
	cf = i(*B(p.Add(a, u(G))))
	if 247 < u((cf+-58)&255) {
		goto Y
	}
	cg = 50
	*B(p.Add(a, u(G))) = b(cg)
Y:
	goto Q
K:
	cj = i(*B(p.Add(a, v(u(K))+4)))
	if 246 < u((cj+-58)&255) {
		goto Z
	}
	ck = 49
	*B(p.Add(a, v(u(K))+4)) = b(ck)
Z:
	goto L
h:
	co = i(*B(p.Add(a, v(u(L))+2)))
	if 247 < u((co+-58)&255) {
		goto aa
	}
	cp = 50
	*B(p.Add(a, v(u(L))+2)) = b(cp)
aa:
	goto M
H:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(cK)), 4, 1))))
	if aO == 70 {
		goto ab
	}
	if aO != 48 {
		goto ac
	}
ab:
	cL = 1
	*B(p.Add(a, v(u(R))+9)) = b(cL)
ad:
	S = *I(p.Add(a, u(e)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO)), 6, 1))))
	aP = cP + -48
	if 22 < u(aP) {
		goto j
	}
	if i(1)<<(uint(aP)%32)&4194307 == 0 {
		goto j
	}
	cQ = 1
	*B(p.Add(a, v(u(S))+9)) = b(cQ)
ae:
	goto d
I:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB)), 4, 1))))
	if aM == 70 {
		goto af
	}
	if aM != 48 {
		goto ag
	}
af:
	cC = 1
	*B(p.Add(a, v(u(P))+9)) = b(cC)
ah:
	Q = *I(p.Add(a, u(e)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 1))))
	aN = cG + -48
	if 22 < u(aN) {
		goto k
	}
	if i(1)<<(uint(aN)%32)&4194307 == 0 {
		goto k
	}
	cH = 1
	*B(p.Add(a, v(u(Q))+9)) = b(cH)
ai:
	goto d
G:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(cw)), 4, 1))))
	if cx != 70 {
		goto aj
	}
	cy = 1
	*B(p.Add(a, v(u(O))+9)) = b(cy)
ak:
	goto d
F:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 4, 1))))
	if cs != 70 {
		goto al
	}
	ct = 1
	*B(p.Add(a, v(u(N))+9)) = b(ct)
am:
	goto d
al:
	cu = i(*B(p.Add(a, v(u(N))+4)))
	if 245 < u((cu+-58)&255) {
		goto an
	}
	cv = 48
	*B(p.Add(a, v(u(N))+4)) = b(cv)
an:
	goto am
aj:
	cz = i(*B(p.Add(a, v(u(O))+4)))
	if 245 < u((cz+-58)&255) {
		goto ao
	}
	cA = 48
	*B(p.Add(a, v(u(O))+4)) = b(cA)
ao:
	goto ak
ag:
	cD = i(*B(p.Add(a, v(u(P))+4)))
	if 246 < u((cD+-58)&255) {
		goto ap
	}
	cE = 49
	*B(p.Add(a, v(u(P))+4)) = b(cE)
ap:
	goto ah
k:
	cI = i(*B(p.Add(a, u(Q))))
	if 247 < u((cI+-58)&255) {
		goto aq
	}
	cJ = 50
	*B(p.Add(a, u(Q))) = b(cJ)
aq:
	goto ai
ac:
	cM = i(*B(p.Add(a, v(u(R))+4)))
	if 246 < u((cM+-58)&255) {
		goto ar
	}
	cN = 49
	*B(p.Add(a, v(u(R))+4)) = b(cN)
ar:
	goto ad
j:
	cR = i(*B(p.Add(a, v(u(S))+6)))
	if 247 < u((cR+-58)&255) {
		goto as
	}
	cS = 50
	*B(p.Add(a, v(u(S))+6)) = b(cS)
as:
	goto ae
}
func Fn39564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, R, e, f, aP, g, S, w, T, l, r, s, x, aQ, aR i
	var aS, aT, aU, aV, aW, aX, U, aY, aZ, a0, a1, V, z, A, a2, a3 i
	var W, X, a4, C, E, F, Y, Z, a5, a6, G, aa, h, H, ab, ac i
	var ad, a7, a8, t, a9, ba, K, ae, af, bb, bc, bd, ag, L, be, ah i
	var bf, y, bg, ai, bh, bi, bj, bk, n, bl, bm, bn, bo, bp, aj, bq i
	var br, ak, k, N, al, am, an, bs, bt, O, bu, bv, ao, ap, aq, bw i
	var bx, ar, by, as, bz, bA, at, bB, au, bC, bD, bE, bF, P, bG, bH i
	var bI, av, bJ, aw, ax, bK, bL, bM, bN, bO, bP, bQ, bR, o, bS, bT i
	var bU, bV, ay, bW, bX, az, bY, bZ, aA, b0, b1, b2, b3, aB, b4, b5 i
	var b6, b7, b8, aC, b9, ca, aD, cb, cc, aE, cd, ce, aF, cf, q i
	var aG, aH, aI, Q, aJ, cg, aK, aL, aM, aN, ch, ci, cj, ck d
	var cl, cm, cn, co, cp, cq j
	_ = bO
	aO = m.G0
	c = aO - 400
	m.G0 = c
	R = 24
	e = l1 + R
	f = l2 + R
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(Q, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	cg = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(cg, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, Q)), d(3.141592653589793)) != 0 {
		goto g
	}
	aN = aM
h:
	if base.F64_lt(aN, aK) != 0 {
		w = 1
		goto d
	}
c:
	S = 1
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(ch, ci) != 0 {
		w = S
		goto d
	}
	cj = *D(p.Add(a, v(u(e))+8))
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cj, ck) != 0 {
		w = S
		goto d
	}
	w = 0
d:
	m.G0 = g + 16
	if w != 0 {
		q = 1
		goto b
	}
	T = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, u(l0)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aU != T {
		goto i
	}
	aV = *I(p.Add(a, v(u(l1))+64))
	aW = *I(p.Add(a, v(u(l1))+68))
	if u(aV+1) < u(aW) {
		q = T
		goto b
	}
i:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aX != 1 {
		goto j
	}
	U = 1
	aY = *I(p.Add(a, v(u(l2))+64))
	aZ = *I(p.Add(a, v(u(l2))+68))
	if u(aY+U) < u(aZ) {
		q = U
		goto b
	}
j:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l1))+12))
	V = a0 + a1*20
	z = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = A
	*I(p.Add(a, v(u(c))+392)) = z
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	a3 = *I(p.Add(a, v(u(l2))+12))
	W = a2 + a3*44
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto k
	}
	C = W + 4
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = F
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a6
	G = 0
	*I(p.Add(a, v(u(c))+372)) = G
	*I(p.Add(a, v(u(c))+368)) = G
	*I(p.Add(a, v(u(c))+364)) = G
	aa = c + 392
	h = c + 372
	H = c + 368
	ab = c + 364
	ac = c + 380
	ad = c + 376
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a8 = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = a7 + a8*t
	a9 = *I(p.Add(a, u(aa)))
	ba = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a9 + ba*t + t
	K = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = K + t
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	ae = K
m:
	af = *I(p.Add(a, u(h)))
	bb = *I(p.Add(a, u(ab)))
	if af == bb {
		ag = ae
		goto n
	}
	bc = Fn29994(m, Z, af, l1+t, f, s)
	a = m.M
	if bc != 0 {
		goto o
	}
	bd = *I(p.Add(a, u(H)))
	ag = bd
n:
	*I(p.Add(a, u(h))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+360)) = b(y)
	*I(p.Add(a, v(u(c))+356)) = A
	*I(p.Add(a, v(u(c))+352)) = z
	bg = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = bg
	Fn30113(m, c+348, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = ai
	*I(p.Add(a, v(u(c))+368)) = ai + 24
	Fn30113(m, c+348, 1)
	a = m.M
p:
	bh = *I(p.Add(a, v(u(c))+368))
	bi = *I(p.Add(a, v(u(c))+364))
	if bh == bi {
		q = y
		goto b
	}
	bj = *I(p.Add(a, v(u(c))+372))
	bk = Fn29994(m, 0-Z, bj, e, f, s)
	a = m.M
	if bk != 0 {
		q = y
		goto b
	}
	n = 0
	*B(p.Add(a, v(u(c))+312)) = b(n)
	bl = 1
	*B(p.Add(a, v(u(c))+308)) = b(bl)
	*I(p.Add(a, v(u(c))+304)) = A
	*I(p.Add(a, v(u(c))+300)) = z
	bm = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bm
	bn = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bn
	bo = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bo
	bp = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bp
	*I(p.Add(a, v(u(c))+280)) = l1
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = cl
	aj = x + 8
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cm
	bq = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bq
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = br
	*I(p.Add(a, v(u(c))+268)) = n
	*I(p.Add(a, v(u(c))+264)) = n
	*I(p.Add(a, v(u(c))+260)) = n
	ak = c + 384
	k = c + 268
	N = c + 264
	al = c + 260
	am = c + 276
	an = c + 272
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bt = *I(p.Add(a, v(u(l2))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bs + (n-bt)*O
	bu = *I(p.Add(a, u(ak)))
	bv = *I(p.Add(a, v(u(l2))+60))
	ao = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = bu + (n-bv)*O + ao
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + ao
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ap
q:
	aq = *I(p.Add(a, u(k)))
	bw = *I(p.Add(a, u(al)))
	if aq == bw {
		goto e
	}
	bx = Fn29994(m, Y, aq+-24, l2+O, e, s)
	a = m.M
	if bx == 0 {
		goto e
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(N))) = ar
	by = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	as = 1
	*I(p.Add(a, u(am))) = by + as
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, u(an))) = bz + as
	goto q
b:
	m.G0 = c + 400
	return q
g:
	aN = Q
	goto h
k:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	C = a4 + X*24
	goto l
o:
	L = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = L + 24
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = be + ah
	*I(p.Add(a, u(H))) = L
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = bf + ah
	ae = L
	goto m
r:
	q = 0
	goto b
s:
	at = 1
	*B(p.Add(a, v(u(c))+256)) = b(at)
	*I(p.Add(a, v(u(c))+252)) = E
	*I(p.Add(a, v(u(c))+248)) = F
	bB = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bB
	Fn30283(m, c+244, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = au
	*I(p.Add(a, v(u(c))+264)) = au + -24
	Fn30283(m, c+244, 1)
	a = m.M
t:
	bC = *I(p.Add(a, v(u(c))+264))
	bD = *I(p.Add(a, v(u(c))+260))
	if bC == bD {
		goto f
	}
	bE = *I(p.Add(a, v(u(c))+268))
	bF = Fn29994(m, 0-Y, bE+-24, f, e, s)
	a = m.M
	if bF != 0 {
		goto f
	}
	P = 0
	*B(p.Add(a, v(u(c))+208)) = b(P)
	*B(p.Add(a, v(u(c))+204)) = b(P)
	*I(p.Add(a, v(u(c))+200)) = E
	*I(p.Add(a, v(u(c))+196)) = F
	bG = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bG
	bH = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bH
	bI = *I(p.Add(a, v(u(c))+264))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bI + av
	bJ = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bJ + av
	*I(p.Add(a, v(u(c))+176)) = l2
	cn = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cn
	co = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = co
	aw = Fn29977(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 160, 4))) = P
	ax = -1
	*I(p.Add(a, v(u(c))+60)) = ax
	*I(p.Add(a, v(u(c))+44)) = aT
	*I(p.Add(a, v(u(c))+124)) = ax
	*I(p.Add(a, v(u(c))+108)) = aR
	bK = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+56)) = bK
	cp = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = cp
	bL = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+120)) = bL
	cq = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = cq
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bN = *I(p.Add(a, u(r)))
	bO = Fn38394(m, c+280, c+176, aw, x, s, r)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto u
	}
	bQ = *I(p.Add(a, u(r)))
	bR = *I(p.Add(a, v(u(r))+4))
	o = bQ + (bM - bN)
v:
	if o == bR {
		goto w
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(o+32)), 0, 4)))
	switch bS + -1 {
	case 0, 2:
		goto x
	case 1:
		goto y
	case 3:
		goto z
	default:
	}
a:
	o = o + 168
	goto v
e:
	bA = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = bA
	goto s
f:
	cc = *I(p.Add(a, v(u(c))+372))
	aE = 24
	*I(p.Add(a, v(u(c))+372)) = cc + aE
	cd = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = cd + aE
	ce = *I(p.Add(a, v(u(c))+380))
	aF = 1
	*I(p.Add(a, v(u(c))+380)) = ce + aF
	Fn30113(m, c+348, aF)
	a = m.M
	cf = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = cf + 1
	goto p
u:
	return 0
w:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 9, 1))))
	if b7 != 0 {
		goto r
	}
	b8 = *I(p.Add(a, v(u(c))+268))
	aC = -24
	*I(p.Add(a, v(u(c))+268)) = b8 + aC
	b9 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = b9 + aC
	ca = *I(p.Add(a, v(u(c))+276))
	aD = 1
	*I(p.Add(a, v(u(c))+276)) = ca + aD
	Fn30283(m, c+244, aD)
	a = m.M
	cb = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = cb + 1
	goto t
x:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(o+88)), 0, 4)))
	if b3 != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 1, 1))))
	if 245 < u((b4+-58)&255) {
		goto a
	}
	b5 = 48
	*B(p.Add(a, v(u(aB))+1)) = b(b5)
	goto a
z:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 1, 1))))
	if 246 < u((b0+-58)&255) {
		goto A
	}
	b1 = 49
	*B(p.Add(a, v(u(aA))+1)) = b(b1)
A:
	b2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))) = b(b2)
	goto a
y:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(o+104)), 0, 4)))
	ay = bU + bV*44
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	bX = *I(p.Add(a, v(u(ay))+28))
	if bW != bX {
		goto a
	}
	az = *I(p.Add(a, u(l)))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if 246 < u((bY+-58)&255) {
		goto a
	}
	bZ = 49
	*B(p.Add(a, u(az))) = b(bZ)
	goto a
}
func Fn41369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var S, cc, c, K, s, cd, aX, ce, cf, aY, cg, ch, ci, aZ, a0, a1 i
	var cj, a2, a3, a4, a5, ck, L, T, a6, a7, e, q, n, l, cl, cm i
	var cn, co, cp, a8, a9, ba, cq, cr, bb, bc, bd, cs, be, bf, ct, bg i
	var bh, bi, bj, N, bk, cu, bl, bm, ao, t, U, cv, cw, cx, cy, cz i
	var bn, bo, bp, cA, bq, cB, br, V, cC, f, cD, bs, bt, bu, ap, bv i
	var cE, cF, cG, cH, cI, aq, ar, as, cJ, w, cK, cL, cM, cN, W, bw i
	var bx, X, at, au, av, cO, x, cP, cQ, cR, cS, Y, by, Z, aw, cT i
	var g, cU, bz, bA, bB, ax, bC, cV, cW, cX, cY, cZ, ay, az, c0, y i
	var c1, c2, c3, c4, aa, ab, bD, bE, ac, aA, aB, c5, z, c6, c7, c8 i
	var c9, O, aC, ad, bF, aD, P, da, db, A, dc, bG, dd, de, bH, df i
	var dg, dh, ae, aE, di, dj, dk, dl, dm, dn, do, dp, aF, bI, dq, bJ i
	var bK, af, dr, h, ds, bL, bM, bN, aG, bO, dt, du, dv, dw, dx, aH i
	var aI, aJ, dy, C, dz, dA, dB, dC, ag, bP, bQ, ah, aK, aL, aM, dD i
	var E, dE, dF, dG, dH, ai, bR, aj, aN, dI, k, dJ, bS, bT, bU, aO i
	var bV, dK, dL, dM, dN, dO, aP, aQ, dP, F, dQ, dR, dS, dT, ak, al i
	var bW, bX, am, aR, aS, dU, G, dV, dW, dX, dY, Q, an, aT, aU, R i
	var dZ, d0, r, aV, d1, d2, d3, d4, bY, d5, bZ, d6, d7, b0, b1, b2 i
	var b3, b4, H, d8, b5, b6, b7, d9, o i
	var aW, ea, eb, ec, ed, b8, b9, ee, ef, eg, eh, ei, ej, ek, el, em j
	var en, eo, ep, ca, cb, eq, er, es, et, eu, ev, ew, ex j
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN d
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 d
	S = 0
	cc = m.G0
	c = cc - 224
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if K == S {
		o = S
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 1))))
	if cd != 1 {
		goto E
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ce = *I(p.Add(a, v(u(s))+72))
	if aX == ce {
		goto F
	}
E:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 97, 1))))
	if cf != 1 {
		o = S
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cg = *I(p.Add(a, v(u(s))+76))
	if aY+1 < cg {
		o = S
		goto a
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a2 = aY
	a3 = l0 + 8
	a4 = ch
	a5 = ci
G:
	ck = *I(p.Add(a, v(u(s))+76))
	L = base.B2i32(ck <= a2+1)
	T = a3
	a6 = a4
	a7 = a5
H:
	e = c + 200
	q = l3 + 56
	aW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aW
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = aW
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = aW
	n = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 208, 4)))
	l = *I(p.Add(a, v(u(q))+204))
	cl = *I(p.Add(a, v(u(q))+180))
	cm = *I(p.Add(a, v(u(q))+184))
	if cl|cm != 0 {
		goto I
	}
	cn = *I(p.Add(a, u(q)))
	if cn != 2 {
		goto J
	}
	*I(p.Add(a, u(e))) = 2
	co = i(*B(p.Add(a, v(u(q))+169)))
	if co != 0 {
		goto K
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	cp = Fn29628(m, l, L)
	a = m.M
	a8 = 1
	if n == a8 {
		goto L
	}
	a9 = a8
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = a9
	*I(p.Add(a, v(u(e))+12)) = cp
	ba = l3 + 64
	cq = Fn29296(m, a7, ba)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(cq)
	cr = Fn29296(m, a6, ba)
	a = m.M
	bb = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(n != bb))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(l != bb))
	*B(p.Add(a, v(u(e))+10)) = b(cr)
d:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 225, 1))))
	t = 0
	U = *I(p.Add(a, u(l0)))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 96, 1))))
	if cv != 1 {
		goto e
	}
	cw = *I(p.Add(a, v(u(l0))+4))
	cx = *I(p.Add(a, v(u(U))+72))
	if cw != cx {
		goto e
	}
	cy = i(*B(p.Add(a, v(u(e))+8)))
	if cy&1 == 0 {
		goto e
	}
	cz = i(*B(p.Add(a, v(u(e))+10)))
	if cz&1 != 0 {
		ae = U
		aE = 0
		goto n
	}
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = ea
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10841392
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = eb
	base.MemoryCopy(m, c+56, l2+24, i(144))
	bn = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = bn
	bo = 1
	*I(p.Add(a, v(u(c))+128)) = bo
	if ao&bo == bn {
		goto N
	}
	*I(p.Add(a, v(u(c))+136)) = 1
	bp = 4
	*I(p.Add(a, v(u(c))+72)) = bp
	cA = i(*B(p.Add(a, v(u(e))+11)))
	if cA != 0 {
		goto O
	}
	bq = bp
P:
	*I(p.Add(a, v(u(c))+56)) = bq
Q:
	ee = *J(p.Add(a, v(u(l3))+72))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ee
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(l3+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = ef
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(l3+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eg
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eh
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(l3+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = ei
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(l3+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = ej
	df = 0
	*B(p.Add(a, v(u(c))+132)) = b(df)
	ek = *J(p.Add(a, v(u(l3))+112))
	*J(p.Add(a, v(u(c))+96)) = ek
	el = *J(p.Add(a, v(u(l3))+136))
	*J(p.Add(a, v(u(c))+160)) = el
	Fn32933(m, l4, c+32)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto o
	}
	dh = *I(p.Add(a, u(l0)))
	ae = dh
	aE = 1
n:
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 97, 1))))
	if di != 1 {
		o = t
		goto a
	}
	dj = *I(p.Add(a, v(u(l0))+4))
	dk = *I(p.Add(a, v(u(ae))+76))
	if dj+1 < dk {
		o = t
		goto a
	}
	if K == 1 {
		goto R
	}
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if dl != 1 {
		o = t
		goto a
	}
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if dm&1 == 0 {
		goto p
	}
	o = t
a:
	m.G0 = c + 224
	return o
F:
	aZ = l0 + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 97, 1))))
	if cj != 1 {
		L = 0
		T = aZ
		a6 = a0
		a7 = a1
		goto H
	}
	a2 = aX
	a3 = aZ
	a4 = a0
	a5 = a1
	goto G
I:
	N = 1
	*I(p.Add(a, v(u(e))+4)) = N
	bk = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(n == bk))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(l == bk))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(n == N))
	cu = base.B2i32(l == N)
	*B(p.Add(a, v(u(e))+9)) = b(cu)
	if l == N {
		goto S
	}
	bl = N
T:
	if L != 0 {
		goto U
	}
	bm = 1
V:
	*I(p.Add(a, u(e))) = bm
	goto d
J:
	ct = Fn29628(m, l, L)
	a = m.M
	bg = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(n == bg))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(l == bg))
	*I(p.Add(a, u(e))) = ct
	bh = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(n == bh))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(l == bh))
	bi = 1
	if n == bi {
		goto W
	}
	bj = bi
X:
	*I(p.Add(a, v(u(e))+4)) = bj
	goto d
K:
	bc = 1
	if n == bc {
		goto Y
	}
	bd = bc
Z:
	*I(p.Add(a, v(u(e))+4)) = bd
	cs = Fn29628(m, l, L)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = cs
	be = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(l != be))
	bf = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(l != bf))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(n != bf))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(n != be))
	goto d
L:
	a9 = 3
	goto M
Y:
	bd = 3
	goto Z
W:
	bj = 3
	goto X
S:
	bl = 3
	goto T
U:
	bm = bl
	goto V
e:
	ae = U
	aE = 0
	goto n
N:
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ec
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = ed
	cB = i(*B(p.Add(a, v(u(e))+11)))
	if cB != 1 {
		goto aa
	}
	br = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cC = m.G0
	f = cC - 48
	m.G0 = f
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cD != 0 {
		goto q
	}
	bs = *I(p.Add(a, v(u(l1))+12))
	bt = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = bt
	b8 = 9221120237041090560
	*J(p.Add(a, v(u(f))+16)) = b8
	*J(p.Add(a, v(u(f))+8)) = b8
	*I(p.Add(a, u(f))) = bt
	ey = *D(p.Add(a, base.MemoryEA(m, v(u(bs)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = ey
	ez = *D(p.Add(a, v(u(bs))+8))
	*D(p.Add(a, v(u(f))+32)) = ez
	bu = l1 + 16
	ap = 0
ab:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	eA = *D(p.Add(a, base.MemoryEA(m, v(u(bv+-8)), 0, 8)))
	*D(p.Add(a, v(u(f))+16)) = eA
	eB = *D(p.Add(a, base.MemoryEA(m, v(u(bv+-16)), 0, 8)))
	*D(p.Add(a, v(u(f))+8)) = eB
	cE = Fn29296(m, f+24, f)
	a = m.M
	if cE == 0 {
		goto r
	}
	cF = *I(p.Add(a, u(l1)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 84, 4)))
	if u(cG) <= u(ap) {
		goto r
	}
	Fn30232(m, bu)
	a = m.M
	ap = ap + 1
	goto ab
O:
	bq = 3
	goto P
s:
	P = c + 8
	if aC != 0 {
		goto t
	}
	if ad != aD {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 17179869188
b:
	da = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+72)) = da
	db = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+136)) = db
	*I(p.Add(a, v(u(c))+4)) = bF
	A = c + 32
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4))) = dc
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	dd = base.B2i32(bG != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 100, 1))) = b(dd)
	if bG != 3 {
		goto ac
	}
	*I(p.Add(a, v(u(A))+40)) = 4
ac:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 104, 4)))
	switch de + -2 {
	case 0:
		goto ad
	case 1:
		bH = 4
		goto u
	default:
	}
ae:
	goto Q
aa:
	ab = 0
	bD = 16
	bE = c + bD
	ac = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c5 = m.G0
	z = c5 - bD
	m.G0 = z
	c6 = Fn29296(m, aB, ac)
	a = m.M
	if c6 != 0 {
		O = ab
		goto f
	}
	c7 = Fn29296(m, aB, aA)
	a = m.M
	if c7 != 0 {
		O = ab
		goto f
	}
	c8 = Fn29296(m, ac, aA)
	a = m.M
	if c8 != 0 {
		O = ab
		goto f
	}
	eM = Fn30095(m, ac, aB, bE)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = eM
	eN = Fn30095(m, ac, aA, bE)
	a = m.M
	*D(p.Add(a, u(z))) = eN
	c9 = Fn30049(m, z+8, z)
	a = m.M
	O = c9
f:
	m.G0 = z + 16
	aC = O
	ad = O
	bF = 4
	aD = ab
	goto s
af:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	as = 0
	cJ = m.G0
	w = cJ - 16
	m.G0 = w
	cK = Fn29296(m, ar, V)
	a = m.M
	if cK != 0 {
		W = as
		goto g
	}
	cL = Fn29296(m, ar, aq)
	a = m.M
	if cL != 0 {
		W = as
		goto g
	}
	cM = Fn29296(m, V, aq)
	a = m.M
	if cM != 0 {
		W = as
		goto g
	}
	eC = Fn30095(m, V, ar, br)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = eC
	eD = Fn30095(m, V, aq, br)
	a = m.M
	*D(p.Add(a, u(w))) = eD
	cN = Fn30049(m, w+8, w)
	a = m.M
	W = cN
g:
	m.G0 = w + 16
	bw = 16
	bx = c + bw
	X = *I(p.Add(a, v(u(l1))+8))
	at = *I(p.Add(a, v(u(l1))+12))
	au = *I(p.Add(a, v(u(l0))+12))
	av = 0
	cO = m.G0
	x = cO - bw
	m.G0 = x
	cP = Fn29296(m, au, X)
	a = m.M
	if cP != 0 {
		Y = av
		goto h
	}
	cQ = Fn29296(m, au, at)
	a = m.M
	if cQ != 0 {
		Y = av
		goto h
	}
	cR = Fn29296(m, X, at)
	a = m.M
	if cR != 0 {
		Y = av
		goto h
	}
	eE = Fn30095(m, X, au, bx)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = eE
	eF = Fn30095(m, X, at, bx)
	a = m.M
	*D(p.Add(a, u(x))) = eF
	cS = Fn30049(m, x+8, x)
	a = m.M
	Y = cS
h:
	m.G0 = x + 16
	by = c + 16
	Z = *I(p.Add(a, v(u(l1))+8))
	aw = *I(p.Add(a, v(u(l1))+12))
	cT = m.G0
	g = cT - 48
	m.G0 = g
	cU = i(*B(p.Add(a, v(u(l1))+32)))
	if cU != 0 {
		goto v
	}
	bz = *I(p.Add(a, v(u(l1))+12))
	bA = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = bA
	b9 = 9221120237041090560
	*J(p.Add(a, v(u(g))+16)) = b9
	*J(p.Add(a, v(u(g))+8)) = b9
	*I(p.Add(a, u(g))) = bA
	eG = *D(p.Add(a, base.MemoryEA(m, v(u(bz)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = eG
	eH = *D(p.Add(a, v(u(bz))+8))
	*D(p.Add(a, v(u(g))+32)) = eH
	bB = l1 + 16
	ax = 0
ag:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	eI = *D(p.Add(a, base.MemoryEA(m, v(u(bC+-8)), 0, 8)))
	*D(p.Add(a, v(u(g))+16)) = eI
	eJ = *D(p.Add(a, base.MemoryEA(m, v(u(bC+-16)), 0, 8)))
	*D(p.Add(a, v(u(g))+8)) = eJ
	cV = Fn29296(m, g+24, g)
	a = m.M
	if cV == 0 {
		goto w
	}
	cW = *I(p.Add(a, u(l1)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 84, 4)))
	if u(cX) <= u(ax) {
		goto w
	}
	Fn30232(m, bB)
	a = m.M
	ax = ax + 1
	goto ag
q:
	cI = *I(p.Add(a, v(u(l1))+16))
	m.G0 = f + 48
	aq = cI + -24
	goto af
r:
	cH = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cH)
	goto q
ah:
	az = 0
	c0 = m.G0
	y = c0 - 16
	m.G0 = y
	c1 = Fn29296(m, ay, Z)
	a = m.M
	if c1 != 0 {
		aa = az
		goto i
	}
	c2 = Fn29296(m, ay, aw)
	a = m.M
	if c2 != 0 {
		aa = az
		goto i
	}
	c3 = Fn29296(m, Z, aw)
	a = m.M
	if c3 != 0 {
		aa = az
		goto i
	}
	eK = Fn30095(m, Z, ay, by)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = eK
	eL = Fn30095(m, Z, aw, by)
	a = m.M
	*D(p.Add(a, u(y))) = eL
	c4 = Fn30049(m, y+8, y)
	a = m.M
	aa = c4
i:
	m.G0 = y + 16
	aC = W
	ad = Y
	bF = 3
	aD = aa
	goto s
v:
	cZ = *I(p.Add(a, v(u(l1))+16))
	m.G0 = g + 48
	ay = cZ + -24
	goto ah
w:
	cY = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cY)
	goto v
t:
	if aD*ad == -1 {
		goto ai
	}
	if aC == -1 {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 8589934593
	goto b
ai:
	if ad == -1 {
		goto ak
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 8589934593
	goto b
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 4294967298
	goto b
ak:
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 4294967298
	goto b
u:
	*I(p.Add(a, v(u(A))+104)) = bH
	goto ae
ad:
	bH = 1
	goto u
o:
	return 0
p:
	em = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = em
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 10841392
	en = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = en
	base.MemoryCopy(m, c+56, l2+24, i(144))
	dp = *I(p.Add(a, u(q)))
	if u(dp) < 2 {
		goto al
	}
	aF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(aF)
	if ao&aF != 0 {
		goto am
	}
	bI = aF
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bI
	dq = i(*B(p.Add(a, v(u(e))+11)))
	b0 = dq
ao:
	b1 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = b1
	b2 = base.B2i32(K != 1)
	if K != 1 {
		goto ap
	}
	b3 = b1
aq:
	b4 = l3 + b3
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(b4+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = eq
	er = *J(p.Add(a, base.MemoryEA(m, v(u(b4+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = er
	H = l3 + b2*56
	es = *J(p.Add(a, base.MemoryEA(m, v(u(H+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = es
	et = *J(p.Add(a, base.MemoryEA(m, v(u(H+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = et
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(H+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = eu
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(H+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = ev
	*I(p.Add(a, v(u(c))+128)) = 2
	d8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	b5 = 3
	*I(p.Add(a, v(u(c))+72)) = b5
	if K != 1 {
		goto ar
	}
	b6 = b0
as:
	if b6&1 != 0 {
		goto at
	}
	b7 = 4
au:
	*I(p.Add(a, v(u(c))+56)) = b7
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 112, 8)))
	*J(p.Add(a, v(u(c))+96)) = ew
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 136, 8)))
	*J(p.Add(a, v(u(c))+160)) = ex
	Fn32933(m, l4, c+32)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto o
	}
	o = aE | (b2&ao ^ 1)
	goto a
R:
	dn = i(*B(p.Add(a, v(u(e))+9)))
	if dn != 1 {
		o = t
		goto a
	}
	do = i(*B(p.Add(a, v(u(e))+10)))
	if do&1 != 0 {
		o = t
		goto a
	}
	goto p
al:
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = eo
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = ep
	bJ = i(*B(p.Add(a, v(u(e))+11)))
	if bJ != 1 {
		goto av
	}
	bK = c + 16
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dr = m.G0
	h = dr - 48
	m.G0 = h
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if ds != 0 {
		goto x
	}
	bL = *I(p.Add(a, v(u(l1))+12))
	bM = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = bM
	ca = 9221120237041090560
	*J(p.Add(a, v(u(h))+16)) = ca
	*J(p.Add(a, v(u(h))+8)) = ca
	*I(p.Add(a, u(h))) = bM
	eO = *D(p.Add(a, base.MemoryEA(m, v(u(bL)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8))) = eO
	eP = *D(p.Add(a, v(u(bL))+8))
	*D(p.Add(a, v(u(h))+32)) = eP
	bN = l1 + 16
	aG = 0
aw:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	eQ = *D(p.Add(a, base.MemoryEA(m, v(u(bO+-8)), 0, 8)))
	*D(p.Add(a, v(u(h))+16)) = eQ
	eR = *D(p.Add(a, base.MemoryEA(m, v(u(bO+-16)), 0, 8)))
	*D(p.Add(a, v(u(h))+8)) = eR
	dt = Fn29296(m, h+24, h)
	a = m.M
	if dt == 0 {
		goto y
	}
	du = *I(p.Add(a, u(l1)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 84, 4)))
	if u(dv) <= u(aG) {
		goto y
	}
	Fn30232(m, bN)
	a = m.M
	aG = aG + 1
	goto aw
am:
	bI = 4
	goto an
z:
	R = c + 8
	if aU != 0 {
		goto A
	}
	if an != aT {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 17179869188
c:
	dZ = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = dZ
	d0 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = d0
	*I(p.Add(a, v(u(c))+4)) = 0
	r = c + 32
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if u(aV+-1) < 2 {
		goto ax
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 4)))
	if 1 < u(d1+-1) {
		goto ay
	}
ax:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(r))+24)) = d2
ay:
	d3 = base.B2i32(aV != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 1))) = b(d3)
	if aV != 3 {
		goto az
	}
	*I(p.Add(a, v(u(r))+40)) = 4
az:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 4)))
	switch d4 + -2 {
	case 0:
		goto aA
	case 1:
		bY = 4
		goto B
	default:
	}
aB:
	d5 = *I(p.Add(a, v(u(c))+72))
	bZ = 4
	d6 = *I(p.Add(a, v(u(c))+136))
	d7 = base.B2i32(d5 == bZ) & base.B2i32(d6 == bZ)
	*B(p.Add(a, v(u(c))+132)) = b(d7)
	b0 = bJ
	goto ao
av:
	al = 0
	bW = 16
	bX = c + bW
	am = *I(p.Add(a, v(u(l1))+8))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dU = m.G0
	G = dU - bW
	m.G0 = G
	dV = Fn29296(m, aS, am)
	a = m.M
	if dV != 0 {
		Q = al
		goto j
	}
	dW = Fn29296(m, aS, aR)
	a = m.M
	if dW != 0 {
		Q = al
		goto j
	}
	dX = Fn29296(m, am, aR)
	a = m.M
	if dX != 0 {
		Q = al
		goto j
	}
	e2 = Fn30095(m, am, aS, bX)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = e2
	e3 = Fn30095(m, am, aR, bX)
	a = m.M
	*D(p.Add(a, u(G))) = e3
	dY = Fn30049(m, G+8, G)
	a = m.M
	Q = dY
j:
	m.G0 = G + 16
	an = Q
	aT = al
	aU = Q
	goto z
aC:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aJ = 0
	dy = m.G0
	C = dy - 16
	m.G0 = C
	dz = Fn29296(m, aI, af)
	a = m.M
	if dz != 0 {
		ag = aJ
		goto k
	}
	dA = Fn29296(m, aI, aH)
	a = m.M
	if dA != 0 {
		ag = aJ
		goto k
	}
	dB = Fn29296(m, af, aH)
	a = m.M
	if dB != 0 {
		ag = aJ
		goto k
	}
	eS = Fn30095(m, af, aI, bK)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = eS
	eT = Fn30095(m, af, aH, bK)
	a = m.M
	*D(p.Add(a, u(C))) = eT
	dC = Fn30049(m, C+8, C)
	a = m.M
	ag = dC
k:
	m.G0 = C + 16
	bP = 16
	bQ = c + bP
	ah = *I(p.Add(a, v(u(l1))+8))
	aK = *I(p.Add(a, v(u(l1))+12))
	aL = *I(p.Add(a, u(T)))
	aM = 0
	dD = m.G0
	E = dD - bP
	m.G0 = E
	dE = Fn29296(m, aL, ah)
	a = m.M
	if dE != 0 {
		ai = aM
		goto l
	}
	dF = Fn29296(m, aL, aK)
	a = m.M
	if dF != 0 {
		ai = aM
		goto l
	}
	dG = Fn29296(m, ah, aK)
	a = m.M
	if dG != 0 {
		ai = aM
		goto l
	}
	eU = Fn30095(m, ah, aL, bQ)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = eU
	eV = Fn30095(m, ah, aK, bQ)
	a = m.M
	*D(p.Add(a, u(E))) = eV
	dH = Fn30049(m, E+8, E)
	a = m.M
	ai = dH
l:
	m.G0 = E + 16
	bR = c + 16
	aj = *I(p.Add(a, v(u(l1))+8))
	aN = *I(p.Add(a, v(u(l1))+12))
	dI = m.G0
	k = dI - 48
	m.G0 = k
	dJ = i(*B(p.Add(a, v(u(l1))+32)))
	if dJ != 0 {
		goto C
	}
	bS = *I(p.Add(a, v(u(l1))+12))
	bT = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = bT
	cb = 9221120237041090560
	*J(p.Add(a, v(u(k))+16)) = cb
	*J(p.Add(a, v(u(k))+8)) = cb
	*I(p.Add(a, u(k))) = bT
	eW = *D(p.Add(a, base.MemoryEA(m, v(u(bS)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 8))) = eW
	eX = *D(p.Add(a, v(u(bS))+8))
	*D(p.Add(a, v(u(k))+32)) = eX
	bU = l1 + 16
	aO = 0
aD:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	eY = *D(p.Add(a, base.MemoryEA(m, v(u(bV+-8)), 0, 8)))
	*D(p.Add(a, v(u(k))+16)) = eY
	eZ = *D(p.Add(a, base.MemoryEA(m, v(u(bV+-16)), 0, 8)))
	*D(p.Add(a, v(u(k))+8)) = eZ
	dK = Fn29296(m, k+24, k)
	a = m.M
	if dK == 0 {
		goto D
	}
	dL = *I(p.Add(a, u(l1)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 84, 4)))
	if u(dM) <= u(aO) {
		goto D
	}
	Fn30232(m, bU)
	a = m.M
	aO = aO + 1
	goto aD
x:
	dx = *I(p.Add(a, v(u(l1))+16))
	m.G0 = h + 48
	aH = dx + -24
	goto aC
y:
	dw = 1
	*B(p.Add(a, v(u(l1))+32)) = b(dw)
	goto x
aE:
	aQ = 0
	dP = m.G0
	F = dP - 16
	m.G0 = F
	dQ = Fn29296(m, aP, aj)
	a = m.M
	if dQ != 0 {
		ak = aQ
		goto m
	}
	dR = Fn29296(m, aP, aN)
	a = m.M
	if dR != 0 {
		ak = aQ
		goto m
	}
	dS = Fn29296(m, aj, aN)
	a = m.M
	if dS != 0 {
		ak = aQ
		goto m
	}
	e0 = Fn30095(m, aj, aP, bR)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = e0
	e1 = Fn30095(m, aj, aN, bR)
	a = m.M
	*D(p.Add(a, u(F))) = e1
	dT = Fn30049(m, F+8, F)
	a = m.M
	ak = dT
m:
	m.G0 = F + 16
	an = ai
	aT = ak
	aU = ag
	goto z
C:
	dO = *I(p.Add(a, v(u(l1))+16))
	m.G0 = k + 48
	aP = dO + -24
	goto aE
D:
	dN = 1
	*B(p.Add(a, v(u(l1))+32)) = b(dN)
	goto C
A:
	if aT*an == -1 {
		goto aF
	}
	if aU == -1 {
		goto aG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 8589934593
	goto c
aF:
	if an == -1 {
		goto aH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 8589934593
	goto c
aG:
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 4294967298
	goto c
aH:
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 4294967298
	goto c
B:
	*I(p.Add(a, v(u(r))+104)) = bY
	goto aB
aA:
	bY = 1
	goto B
ap:
	b3 = 24
	goto aq
ar:
	b6 = d8
	goto as
at:
	b7 = b5
	goto au
}
func Fn43679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, aD, aE, c, aF, aG, q, ah, aH, r, ai, aI, s, aj, h i
	var ak, t, al, w, aJ, x, y, aK, z, A, aL, aM, aN, aO, aP, aQ i
	var aR, d, aS, aT, C, am, aU, D, an, aV, E, ao, l, ap, F, aq i
	var G, aW, H, K, aX, L, N, aY, aZ, a0, a1, a2, a3, a4, e, a5 i
	var a6, O, ar, a7, P, as, a8, Q, at, n, au, R, av, S, a9, T i
	var U, ba, V, W, bb, bc, bd, be, bf, X, bg, bh, f, bi, bj, Y i
	var aw, bk, Z, ax, bl, aa, ay, o, az, ab, aA, ac, bm, ad, ae, bn i
	var af, ag, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var g i
	var bC, bD, aB, bE, bF, bG, bH, bI j
	_, _, _, _, _, _, _, _, _, _, _, _ = aL, aO, aY, a1, bb, be, bo, br, bu, bw, by, bA
	aC = m.G0
	b = aC - 80
	m.G0 = b
	aD = Fn43723(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto g
	}
	c = Fn9626(m, b+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = 0
	ah = Fn64572(m, aG, 65536, q, q)
	a = m.M
	if ah == q {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 1
h:
	aH = *I(p.Add(a, u(c)))
	r = 0
	ai = Fn64572(m, aH, 2, r, r)
	a = m.M
	if ai == r {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 10835
i:
	aI = *I(p.Add(a, u(c)))
	s = 0
	aj = Fn64572(m, aI, 128, s, s)
	a = m.M
	if aj == s {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 6053
j:
	h = 26
k:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[31]))), 0, 1))))
	if ak == 47 {
		goto c
	}
	if ak == 92 {
		goto c
	}
	t = -1
	al = h + t
	if al != t {
		h = al
		goto k
	}
	w = t
l:
	aJ = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, aJ, 64, x, x)
	a = m.M
	if y == x {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 25 - w
	*I(p.Add(a, u(y))) = w + 513228
m:
	aK = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, aK, 256, z, z)
	a = m.M
	if A == z {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 36
	*I(p.Add(a, u(A))) = 35634
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 35619
	aL = Fn9627(m, c, 10835, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto o
	}
	bA = Fn9629(m, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	g = -2
b:
	m.G0 = b + 80
	return g
g:
	if l3 != 0 {
		goto p
	}
	aB = 0
q:
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 8)))
	aQ = Fn43724(m, l0+1080, l0+1776, bE, aB)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto r
	}
	d = Fn9626(m, b+64)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = 0
	am = Fn64572(m, aT, 65536, C, C)
	a = m.M
	if am == C {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 1
s:
	aU = *I(p.Add(a, u(d)))
	D = 0
	an = Fn64572(m, aU, 2, D, D)
	a = m.M
	if an == D {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 10836
t:
	aV = *I(p.Add(a, u(d)))
	E = 0
	ao = Fn64572(m, aV, 128, E, E)
	a = m.M
	if ao == E {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 6063
u:
	l = 26
v:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[31]))), 0, 1))))
	if ap == 47 {
		goto d
	}
	if ap == 92 {
		goto d
	}
	F = -1
	aq = l + F
	if aq != F {
		l = aq
		goto v
	}
	G = F
w:
	aW = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, aW, 64, H, H)
	a = m.M
	if K == H {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 25 - G
	*I(p.Add(a, u(K))) = G + 513228
x:
	aX = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, aX, 256, L, L)
	a = m.M
	if N == L {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 36
	*I(p.Add(a, u(N))) = 35634
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 35619
	aY = Fn9627(m, d, 10836, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto z
	}
	by = Fn9629(m, d)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		g = -2
		goto b
	}
a:
	return 0
c:
	w = h
	goto l
o:
	aN = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = Fn9629(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
p:
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 512, 8)))
	aB = bD
	goto q
r:
	a3 = Fn43725(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto A
	}
	e = Fn9626(m, b+64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = 0
	ar = Fn64572(m, a6, 65536, O, O)
	a = m.M
	if ar == O {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 1
B:
	a7 = *I(p.Add(a, u(e)))
	P = 0
	as = Fn64572(m, a7, 2, P, P)
	a = m.M
	if as == P {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 10837
C:
	a8 = *I(p.Add(a, u(e)))
	Q = 0
	at = Fn64572(m, a8, 128, Q, Q)
	a = m.M
	if at == Q {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 6069
D:
	n = 26
E:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[31]))), 0, 1))))
	if au == 47 {
		goto e
	}
	if au == 92 {
		goto e
	}
	R = -1
	av = n + R
	if av != R {
		n = av
		goto E
	}
	S = R
F:
	a9 = *I(p.Add(a, u(e)))
	T = 0
	U = Fn64572(m, a9, 64, T, T)
	a = m.M
	if U == T {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = 25 - S
	*I(p.Add(a, u(U))) = S + 513228
G:
	ba = *I(p.Add(a, u(e)))
	V = 0
	W = Fn64572(m, ba, 256, V, V)
	a = m.M
	if W == V {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 36
	*I(p.Add(a, u(W))) = 35634
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 35619
	bb = Fn9627(m, e, 10837, b+32)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto I
	}
	bw = Fn9629(m, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	g = -2
	goto b
d:
	G = l
	goto w
z:
	a0 = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = Fn9629(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
A:
	X = 0
	bg = Fn43726(m, l0, X)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto J
	}
	f = Fn9626(m, b+64)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = 0
	aw = Fn64572(m, bj, 65536, Y, Y)
	a = m.M
	if aw == Y {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 1
K:
	bk = *I(p.Add(a, u(f)))
	Z = 0
	ax = Fn64572(m, bk, 2, Z, Z)
	a = m.M
	if ax == Z {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 10838
L:
	bl = *I(p.Add(a, u(f)))
	aa = 0
	ay = Fn64572(m, bl, 128, aa, aa)
	a = m.M
	if ay == aa {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 6077
M:
	o = 26
N:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[31]))), 0, 1))))
	if az == 47 {
		goto f
	}
	if az == 92 {
		goto f
	}
	ab = -1
	aA = o + ab
	if aA != ab {
		o = aA
		goto N
	}
	ac = ab
O:
	bm = *I(p.Add(a, u(f)))
	ad = 0
	ae = Fn64572(m, bm, 64, ad, ad)
	a = m.M
	if ae == ad {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 25 - ac
	*I(p.Add(a, u(ae))) = ac + 513228
P:
	bn = *I(p.Add(a, u(f)))
	af = 0
	ag = Fn64572(m, bn, 256, af, af)
	a = m.M
	if ag == af {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = 36
	*I(p.Add(a, u(ag))) = 35634
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 35619
	bo = Fn9627(m, f, 10838, b+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto R
	}
	bu = Fn9629(m, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = -2
	goto b
e:
	S = n
	goto F
I:
	bd = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	be = Fn9629(m, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
J:
	if l2 == 0 {
		g = X
		goto b
	}
	bI = *J(p.Add(a, v(u(l1))+520))
	Fn43731(m, l0, bI)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	g = X
	goto b
f:
	ac = o
	goto O
R:
	bq = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = Fn9629(m, f)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
}
func Fn45742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var aC u
	a := m.M
	var T, r, aD, V, W, aE, X, aF, Y, aG, aH, aI, s, Z, aJ, aK j
	var aL j
	var aM, c, e, aN, aO, aa, d, aP, ab, aQ, aR, ac, t, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, o, a5, f, a6, a7, w i
	var ad, a8, x, ae, h, af, y, a9, ba, bb, ag, l, bc, z, A, bd i
	var be, C, ah, q, ai, D, aj, E, bf, F, G, bg, H, K, bh, bi i
	var bj, bk, bl, bm, bn, bo, bp, ak, bq, br, al, bs, bt, bu, bv, bw i
	var bx, by, bz, L, am, an, ao, bA, n, bB, bC, bD, bE, ap, bF, bG i
	var bH, bI, bJ, g, bK, aq, bL, bM, bN, N, bO, bP, ar, as, bQ, bR i
	var bS, at, au, O, bT, bU, bV, bW, bX, bY, bZ, av, P, b0, b1, b2 i
	var b3, b4, b5, aw, b6, b7, b8, b9, ca, cb, cc, ax, cd, ce, cf, cg i
	var ch, ay, ci, cj, Q, ck, cl, az, cm, cn, co, cp, cq, R, S, aA i
	var aB i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aR, aW, aX, a5, bi, bl, bn, br, bs, bu, bI, bJ, bM, bT, bU, bV
	_, _, _, _, _, _, _, _, _, _, _, _ = bY, b1, b2, b7, b8, ce, cg, cj, ck, cl, cp, cq
	T = 0
	aM = m.G0
	c = aM - 48
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1492, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 24, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = T
	S = l2 + i(k[32])
	d = l2 + 8420
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if aP&15 != 0 {
		goto m
	}
	ab = 0
	aQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(ab), base.Ui32(i(10))))
	if aQ == ab {
		goto n
	}
m:
	aR = Fn9547(m, d, 0)
	a = m.M
n:
	ac = l2 + 8448
	r = base.I64_extend_i32_u(aa)
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8544, 8)))
o:
	V = *J(p.Add(a, v(u(l2))+v(k[33])))
	W = V + r
	if v(aD) < v(r) {
		goto p
	}
	aE = *J(p.Add(a, v(u(l2))+v(k[34])))
	if v(aE) < v(W) {
		goto e
	}
q:
	al = 1
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(8416), 4))), base.Ui32(al)))
	*J(p.Add(a, v(u(l2))+v(k[33]))) = W
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 12984, 8)))
	*J(p.Add(a, v(u(l2))+v(k[35]))) = aI + 1
	bt = *I(p.Add(a, v(u(l2))+v(k[36])))
	*I(p.Add(a, v(u(l2))+v(k[36]))) = bt + al
	bu = Fn9550(m, d)
	a = m.M
	bv = *I(p.Add(a, v(u(l2))+v(k[37])))
	if bv != -1 {
		goto f
	}
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(14804), 4)))))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14992, 4)))
	if u(bw) <= u(bx) {
		goto f
	}
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(12896), 4)))))
	bz = *I(p.Add(a, v(u(l2))+v(k[38])))
	L = (by + 1) * bz
	if L == 0 {
		goto r
	}
	am = 1000
	if u(L) < u(am) {
		goto s
	}
	an = am
t:
	*J(p.Add(a, v(u(c))+16)) = base.I64_extend_i32_u(an * 1000)
	ao = 16
	bA = m.G0
	n = bA - ao
	m.G0 = n
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c+ao)), 0, 8)))
	if s < 1 {
		goto g
	}
	Z = base.I64_div_u_s(s, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = Z
	aJ = Z*3294967296 + s
	*U(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = u(aJ)
	bB = m.G1
u:
	bC = Fn9094(m, n, n)
	a = m.M
	if bC != -1 {
		goto g
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bB+28)), 0, 4)))
	if bD == 27 {
		goto u
	}
g:
	m.G0 = n + 16
r:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 13008, 4)))
	*I(p.Add(a, v(u(l2))+v(k[39]))) = bE + 1
f:
	ap = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 32, 4)))
	m.T0[bG].(func(*base.Module, i, i))(m, ap, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14974, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14975, 1))))
	aA = l1 + i(k[40])
	g = l1 + 14824
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if bK&15 != 0 {
		goto v
	}
	aq = 0
	bL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(aq), base.Ui32(i(10))))
	if bL == aq {
		goto w
	}
v:
	bM = Fn9547(m, g, 0)
	a = m.M
w:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16080, 4)))
	if bN != 1 {
		goto b
	}
	aB = l1 + i(k[41])
	N = l1 + 14852
x:
	bO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(6288), 4)))))
	if bO != 0 {
		goto b
	}
	bP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(14804), 4)))))
	ar = *I(p.Add(a, v(u(l1))+v(k[42])))
	if bP == ar {
		goto y
	}
	as = *I(p.Add(a, v(u(l1))+v(k[43])))
	*I(p.Add(a, v(u(l1))+v(k[43]))) = as + 1
	bQ = base.I32_rem_u_s(as, ar)
	bR = *I(p.Add(a, v(u(l1))+v(k[44])))
	bS = *I(p.Add(a, v(u(l1))+v(k[45])))
	if bS < 0 {
		goto z
	}
	at = l1 + 14256
A:
	au = 536
	base.MemoryCopy(m, at+bQ*au, l0, au)
	O = 1
	bT = 14804
	bU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(14804), 4))), base.Ui32(O)))
	bV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(14964), 4))), base.Ui32(O)))
	bW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(14804), 4)))))
	if bW != O {
		goto h
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if bX != 0 {
		goto B
	}
	bY = Fn9521(m, N, 1)
	a = m.M
h:
	b2 = Fn9550(m, g)
	a = m.M
	R = 0
i:
	m.G0 = c + 48
	return R
e:
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8552, 1))) = b(t)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 13004, 4)))
	*I(p.Add(a, v(u(l2))+v(k[46]))) = aS + t
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	m.T0[aU].(func(*base.Module, i, i, i, i, i, i, i, i))(m, e, ac, d, 14769172, c+32, 167847, 518300, 2146)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9520(m, ac, d, 0)
	a = m.M
	aX = Fn9550(m, d)
	a = m.M
	aY = *I(p.Add(a, u(e)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	m.T0[aZ].(func(*base.Module, i, i, i, i, i))(m, e, c+32, 167847, 518300, 2149)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(6288), 4)))))
	if a1 != 0 {
		R = t
		goto i
	}
	a2 = *I(p.Add(a, v(u(l2))+v(k[46])))
	a3 = base.I32_rem_u_s(a2, i(10))
	if a3 != 1 {
		goto c
	}
	a4 = m.G0
	o = a4 - 16
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = 0
	X = 1000000000
	a5 = Fn9115(m, 0, X, o+8)
	a = m.M
	aF = *J(p.Add(a, v(u(o))+8))
	Y = base.I64_div_u_s(aF, X)
	m.G0 = o + 16
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 13112, 8)))
	if Y-aG < 120 {
		goto c
	}
	f = Fn9626(m, c+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = 0
	ad = Fn64572(m, a7, 65536, w, w)
	a = m.M
	if ad == w {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 3
C:
	a8 = *I(p.Add(a, u(f)))
	x = 0
	ae = Fn64572(m, a8, 2, x, x)
	a = m.M
	if ae == x {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 10722
D:
	h = 35
E:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[47]))), 0, 1))))
	if af == 47 {
		goto j
	}
	if af == 92 {
		goto j
	}
	h = h + -1
	goto E
p:
	if V == 0 {
		goto q
	}
	goto e
a:
	return 0
c:
	bp = i(*B(p.Add(a, u(S))))
	if bp&15 != 0 {
		goto F
	}
	ak = 0
	bq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if bq == ak {
		goto G
	}
F:
	br = Fn9547(m, d, 0)
	a = m.M
G:
	goto o
j:
	y = 0
	if (h+-3)&-5 != 17 {
		l = y
		goto d
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[48]))), 0, 1))))
	if a9 != 112 {
		l = y
		goto d
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[49]))), 0, 1))))
	if ba != 108 {
		l = y
		goto d
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[50]))), 0, 1))))
	if bb == 95 {
		goto H
	}
	ag = 0
I:
	l = ag
d:
	if l == 0 {
		goto k
	}
	bc = *I(p.Add(a, u(f)))
	z = 0
	A = Fn64572(m, bc, 512, z, z)
	a = m.M
	if A == z {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = l
	bd = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = bd
k:
	be = *I(p.Add(a, u(f)))
	C = 0
	ah = Fn64572(m, be, 128, C, C)
	a = m.M
	if ah == C {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 2156
J:
	q = 31
K:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[50]))), 0, 1))))
	if ai == 47 {
		goto l
	}
	if ai == 92 {
		goto l
	}
	D = -1
	aj = q + D
	if aj != D {
		q = aj
		goto K
	}
	E = D
L:
	bf = *I(p.Add(a, u(f)))
	F = 0
	G = Fn64572(m, bf, 64, F, F)
	a = m.M
	if G == F {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 30 - E
	*I(p.Add(a, u(G))) = E + 518301
M:
	bg = *I(p.Add(a, u(f)))
	H = 0
	K = Fn64572(m, bg, 256, H, H)
	a = m.M
	if K == H {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 19
	*I(p.Add(a, u(K))) = 167847
N:
	bh = *I(p.Add(a, v(u(l2))+v(k[46])))
	*I(p.Add(a, v(u(c))+4)) = aa
	*I(p.Add(a, u(c))) = bh
	bi = Fn9627(m, f, 10722, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto O
	}
	bn = Fn9629(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l2))+v(k[51]))) = Y
	goto c
H:
	ag = 305676
	goto I
O:
	bk = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = Fn9629(m, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
l:
	E = q
	goto L
s:
	an = L
	goto t
b:
	cg = Fn9550(m, g)
	a = m.M
	ch = i(*B(p.Add(a, u(S))))
	if ch&15 != 0 {
		goto P
	}
	ay = 0
	ci = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(ay), base.Ui32(i(10))))
	if ci == ay {
		goto Q
	}
P:
	cj = Fn9547(m, d, 0)
	a = m.M
Q:
	Q = 1
	ck = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l2, i(8416), 4))), base.Ui32(Q)))
	aL = *J(p.Add(a, v(u(l2))+v(k[33])))
	*J(p.Add(a, v(u(l2))+v(k[33]))) = aL - r
	cl = Fn9550(m, d)
	a = m.M
	az = *I(p.Add(a, u(l0)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 32, 4)))
	m.T0[cn].(func(*base.Module, i, i))(m, az, Q)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = i(*B(p.Add(a, v(u(l1))+v(k[52]))))
	cq = i(*B(p.Add(a, v(u(l1))+v(k[53]))))
	R = Q
	goto i
y:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 8, 4)))
	m.T0[b4].(func(*base.Module, i, i, i, i, i, i, i, i))(m, e, N, g, 14769156, c+32, 167847, 518300, 2217)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aw = 1
	*B(p.Add(a, v(u(l1))+v(k[54]))) = b(aw)
	aK = *J(p.Add(a, v(u(l1))+v(k[55])))
	*J(p.Add(a, v(u(l1))+v(k[55]))) = aK + 1
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 13032, 4)))
	*I(p.Add(a, v(u(l2))+v(k[56]))) = b6 + aw
	b7 = Fn9520(m, N, g, 0)
	a = m.M
	b8 = Fn9550(m, g)
	a = m.M
	b9 = *I(p.Add(a, u(e)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 12, 4)))
	m.T0[ca].(func(*base.Module, i, i, i, i, i))(m, e, c+32, 167847, 518300, 2223)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = i(*B(p.Add(a, u(aA))))
	if cc&15 != 0 {
		goto R
	}
	ax = 0
	cd = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(ax), base.Ui32(i(10))))
	if cd == ax {
		goto S
	}
R:
	ce = Fn9547(m, g, 0)
	a = m.M
S:
	cf = *I(p.Add(a, v(u(l1))+v(k[57])))
	if cf == 1 {
		goto x
	}
	goto b
z:
	at = bR
	goto A
B:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	if bZ == 0 {
		goto T
	}
	av = l1 + 14860
U:
	aC++
	if aC&16383 == 0 {
		base.SpinRelax()
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[58]))), 0, 4)))
	b0 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, av, i(0), 4))), base.Ui32(P), base.Ui32(P+1)))
	if P != b0 {
		goto U
	}
	b1 = Fn9368(m, av, 1)
	a = m.M
T:
	goto h
}
func Fn45875(m *base.Module, l0 int32, l1 int32) int32 {
	var aS u
	a := m.M
	var af, aT, c, aU, e, aV, t, aW, aX, ag, aY, ah, ai, w, aZ, aj i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, D, bb, ak, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, n, o, E, al, am, an, x, bl, ao i
	var f, F, s, G, bm, bn, g, bo, bp, ap, bq, K, br, bs, bt, bu i
	var bv, bw, bx, aq, ar, by, bz, bA, d, bB, bC, bD, bE, bF, bG, bH i
	var bI, bJ, bK, bL, bM, as, bN, bO, bP, bQ, bR, L, at, N, bS, y i
	var au, bT, av, aw, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, l, b4 i
	var b5, O, ax, b6, P, ay, q, az, Q, b7, b8, b9, aA, r, ca, R i
	var S, cb, cc, T, aB, z, aC, W, aD, X, cd, Y, Z, ce, aa, ab i
	var cf, cg, ch, ci, cj, aE, aF, ck, cl, cm, aG, cn, aH, co, aI, cp i
	var cq, cr, cs, ct, cu, cv, ac, cw, cx, cy, cz, aJ, cA, cB, ad, cC i
	var cD i
	var cE, cF, cG, aK, ae, aL, A, aM, aN, aO, aP, cH, cI, C, cJ, cK j
	var aQ, aR, cL, cM, cN j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a1, a3, bq, bv, bw, bB, bE, bL, bO, bP, b2, cf, ci, cr, cu, cx
	_, _ = cA, cC
	af = 0
	aT = m.G0
	c = aT - 224
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = l1
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1492, 4)))
	*I(p.Add(a, v(u(c))+216)) = aU
	*B(p.Add(a, v(u(c))+215)) = b(af)
	*B(p.Add(a, v(u(c))+214)) = b(af)
	e = Fn9012(m, 20)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + 214
	*I(p.Add(a, v(u(e))+12)) = c + 220
	*I(p.Add(a, v(u(e))+4)) = c + 215
	*I(p.Add(a, u(e))) = c + 216
	*I(p.Add(a, v(u(c))+208)) = 11019196
	*I(p.Add(a, v(u(c))+204)) = 19043
	*I(p.Add(a, v(u(c))+196)) = e
	*I(p.Add(a, v(u(c))+192)) = 10831568
	t = Fn9012(m, 20)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto o
	}
	cF = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = cF
	ag = 16
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+ag)), 0, 4))) = aY
	ah = 8
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+ah)), 0, 8))) = cG
	*I(p.Add(a, v(u(c))+196)) = t
	Fn9018(m, e, 20)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+216))
	w = ai + 776
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aZ&15 != 0 {
		goto p
	}
	aj = 0
	a0 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(4), 4))), base.Ui32(aj), base.Ui32(i(10))))
	if a0 == aj {
		goto q
	}
p:
	a1 = Fn9547(m, w, 0)
	a = m.M
q:
	a2 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 856, 4))) = a2
	a3 = Fn9550(m, w)
	a = m.M
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	a5 = *I(p.Add(a, v(u(c))+220))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 14932, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+a6*56)), 20, 4)))
	a8 = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a7, i(0), 4))), u(a8))
	a9 = Fn45917(m, l0+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	D = *I(p.Add(a, v(u(c))+220))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 14932, 4)))
	if a9 == bb {
		goto r
	}
	ak = 1
	bc = base.AtomicLoad32_8u(m, D, i(16104))
	if bc != ak {
		goto s
	}
	bd = 1
	*B(p.Add(a, v(u(c))+215)) = b(bd)
	ad = ak
g:
	cC = Fn28279(m, c+192)
	a = m.M
	cD = m.ExcPending
	if cD == 0 {
		m.G0 = c + 224
		return ad
	}
b:
	return 0
o:
	aX = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, e, 20)
	a = m.M
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto b
h:
	cA = Fn28279(m, c+156)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	ad = aJ
	goto g
i:
	aJ = 0
	goto h
t:
	cx = Fn9629(m, l)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	cz = 1
	*B(p.Add(a, v(u(c))+214)) = b(cz)
	goto i
c:
	ac = 1
	cw = *I(p.Add(a, v(u(c))+220))
	base.AtomicStore32_8(m, cw, i(16104), ac)
	*B(p.Add(a, v(u(c))+215)) = b(ac)
	aJ = ac
	goto h
d:
	ct = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cu = Fn28279(m, c+192)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto b
a:
	cq = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = Fn28279(m, c+156)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto d
j:
	aI = 0
	Fn52178(m, 1205, aI, aI)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto c
u:
	cl = *I(p.Add(a, v(u(c))+216))
	cm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, cl, i(6288), 4)))))
	if cm != 3024 {
		goto v
	}
	aG = 0
	Fn52178(m, 3024, aG, aG)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto c
w:
	aF = 0
	Fn52178(m, 1213, aF, aF)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto c
r:
	aE = 0
	base.AtomicStore32_8(m, D, i(16104), aE)
	ad = aE
	goto g
s:
	be = *I(p.Add(a, v(u(l0))+36))
	bf = *I(p.Add(a, v(u(c))+220))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 14932, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(be+bg*56)), 20, 4)))
	bi = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bh, i(0), 4))), u(bi))
	*I(p.Add(a, v(u(c))+184)) = l0
	*I(p.Add(a, v(u(c))+176)) = 11019140
	bj = *I(p.Add(a, v(u(c))+220))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 14932, 4)))
	*I(p.Add(a, v(u(c))+188)) = bk
	n = *I(p.Add(a, v(u(c))+216))
	o = n + 776
	*I(p.Add(a, v(u(c))+180)) = o
	E = 0
x:
	al = E << 3
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n+864+al)), 0, 4)))
	an = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n+860+al)), 0, 4)))
	if x == an {
		ao = an
		goto y
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ao = bl
y:
	if x == am {
		goto z
	}
	F = x
	G = ao
	f = F
	s = G
A:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))))
	if bm != 1 {
		goto B
	}
	bn = 0
	*B(p.Add(a, v(u(f))+32)) = b(bn)
	g = *I(p.Add(a, v(u(f))+28))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 536, 4)))
	bp = *I(p.Add(a, v(u(f))+20))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(bo+bp<<3)), 112, 8)))
	ap = g + 396
	bq = Fn52307(m, ap)
	a = m.M
	K = *I(p.Add(a, v(u(g))+488))
	*I(p.Add(a, v(u(f))+16)) = K
	br = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, v(u(f))+12)) = br
	*I(p.Add(a, v(u(g))+488)) = f + 12
	*I(p.Add(a, u(K))) = f
	bs = i(*H(p.Add(a, v(u(g))+496)))
	bt = *I(p.Add(a, v(u(f))+20))
	bu = i(j(bs) | j(i(1)<<(uint(bt)%32)))
	*H(p.Add(a, v(u(g))+496)) = h(bu)
	bv = 528
	ae = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(528), 8)))))
	aL = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, g, i(528), 8))), base.Ui64(ae), base.Ui64(ae-aK|1152921504606846976)))
	if ae == aL {
		goto C
	}
	A = aL
D:
	aS++
	if aS&16383 == 0 {
		base.SpinRelax()
	}
	aM = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, g, i(528), 8))), base.Ui64(A), base.Ui64(A-aK|1152921504606846976)))
	if aM != A {
		A = aM
		goto D
	}
C:
	bw = Fn52308(m, ap)
	a = m.M
B:
	if s != 0 {
		goto E
	}
	aq = 0
F:
	if base.B2i32(s == am) == 0 {
		F = s
		G = aq
		f = F
		s = G
		goto A
	}
z:
	ar = E + 1
	if ar != 3 {
		E = ar
		goto x
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 88, 4))) = by
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 4))) = bz
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4))) = bA
	d = n + 908
	bB = Fn9546(m, d)
	a = m.M
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if bC == 0 {
		goto G
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	*I(p.Add(a, v(u(d))+76)) = bD + 1
H:
	bE = Fn9522(m, n+932, d)
	a = m.M
	bF = *I(p.Add(a, v(u(d))+72))
	if bF != 0 {
		goto H
	}
	bG = *I(p.Add(a, v(u(d))+76))
	*I(p.Add(a, v(u(d))+76)) = bG + -1
G:
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(bH)
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 1000, 4))) = c + 176
	bI = i(*B(p.Add(a, v(u(d))+80)))
	if bI != 1 {
		goto I
	}
	bJ = 0
	*B(p.Add(a, v(u(d))+80)) = b(bJ)
	bK = *I(p.Add(a, v(u(d))+76))
	if bK != 0 {
		goto k
	}
e:
	bP = Fn9550(m, d)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+216))
	Fn15018(m, bQ+776)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+172)) = 11019284
	*I(p.Add(a, v(u(c))+168)) = 19044
	*I(p.Add(a, v(u(c))+156)) = 10831568
	*I(p.Add(a, v(u(c))+160)) = c + 216
	L = 0
J:
	if 31535999 < u(L) {
		goto j
	}
	at = 0
	N = c + 32
	bS = m.G0
	y = bS - 16
	m.G0 = y
	au = Fn9115(m, at, 1, y+8)
	a = m.M
	if au == at {
		goto K
	}
	bT = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bT+28)), 0, 4))) = au
L:
	m.G0 = y + 16
	cI = *J(p.Add(a, v(u(c))+32))
	C = 10000000
	cJ = j(*I(p.Add(a, v(u(c))+40)))
	cK = base.I64_div_u_s(cJ, j(100))
	aQ = cI*C + cK + C
	aR = base.I64_div_u_s(aQ, C)
	*J(p.Add(a, v(u(c))+136)) = aR
	*I(p.Add(a, v(u(c))+144)) = base.I32_wrap_i64(aQ-aR*C) * 100
	av = *I(p.Add(a, v(u(c))+216))
	aw = Fn14992(m, av+776, av, c+136, 0, 14769316)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if aw == 0 {
		goto M
	}
	switch aw + -1 {
	case 0:
		goto i
	case 1:
		goto w
	case 2:
		goto j
	case 3:
		goto u
	default:
		goto c
	}
E:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aq = bx
	goto F
k:
	bO = Fn9517(m, n+932)
	a = m.M
	goto e
I:
	bL = Fn9546(m, d)
	a = m.M
	bM = *I(p.Add(a, v(u(d))+72))
	as = bM + -1
	*I(p.Add(a, v(u(d))+72)) = as
	if as != 0 {
		goto e
	}
	bN = *I(p.Add(a, v(u(d))+76))
	if bN == 0 {
		goto e
	}
	goto k
N:
	b0 = *I(p.Add(a, v(u(c))+216))
	b1 = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	b2 = Fn44841(m, b0+1800, b1, c+32, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	l = Fn9626(m, c+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	O = 0
	ax = Fn64572(m, b5, 65536, O, O)
	a = m.M
	if ax == O {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = 2
O:
	b6 = *I(p.Add(a, u(l)))
	P = 0
	ay = Fn64572(m, b6, 2, P, P)
	a = m.M
	if ay == P {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 15146
P:
	q = 56
Q:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[59]))), 0, 1))))
	if az == 47 {
		goto l
	}
	if az == 92 {
		goto l
	}
	q = q + -1
	goto Q
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4))) = 0
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	aO = 1000000000
	aP = base.I64_div_u_s(aN, aO)
	*J(p.Add(a, u(N))) = aP
	cH = aN - aP*aO
	*U(p.Add(a, v(u(N))+8)) = u(cH)
	goto L
M:
	bV = Fn44725(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, v(u(c))+216))
	bY = Fn44717(m, bV, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		L = L + 1
		goto J
	}
	goto N
l:
	Q = 0
	if j(1)<<(uint(base.I64_extend_i32_u(q+-3))%64)&282711929520128 == 0 {
		r = Q
		goto f
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[60]))), 0, 1))))
	if b7 != 112 {
		r = Q
		goto f
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[61]))), 0, 1))))
	if b8 != 108 {
		r = Q
		goto f
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[62]))), 0, 1))))
	if b9 == 95 {
		goto R
	}
	aA = 0
S:
	r = aA
f:
	if r == 0 {
		goto m
	}
	ca = *I(p.Add(a, u(l)))
	R = 0
	S = Fn64572(m, ca, 512, R, R)
	a = m.M
	if S == R {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = r
	cb = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = cb
m:
	cc = *I(p.Add(a, u(l)))
	T = 0
	aB = Fn64572(m, cc, 128, T, T)
	a = m.M
	if aB == T {
		goto T
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 239
T:
	z = 52
U:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[62]))), 0, 1))))
	if aC == 47 {
		goto n
	}
	if aC == 92 {
		goto n
	}
	W = -1
	aD = z + W
	if aD != W {
		z = aD
		goto U
	}
	X = W
V:
	cd = *I(p.Add(a, u(l)))
	Y = 0
	Z = Fn64572(m, cd, 64, Y, Y)
	a = m.M
	if Z == Y {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 51 - X
	*I(p.Add(a, u(Z))) = X + 508967
W:
	ce = *I(p.Add(a, u(l)))
	aa = 0
	ab = Fn64572(m, ce, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 13
	*I(p.Add(a, u(ab))) = 333808
X:
	*I(p.Add(a, u(c))) = c + 32
	cf = Fn9627(m, l, 15146, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto Y
	}
	goto t
R:
	aA = 305676
	goto S
Y:
	ch = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = Fn9629(m, l)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto a
n:
	X = z
	goto V
v:
	aH = 0
	Fn52178(m, 1317, aH, aH)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn49364(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, z, A, c, C, D, E, F, G, H, K, L, N, O, f i
	var P, Q, R, T, U, g, V, W, X, Y, Z, h, aa, ab, ac, ad i
	var ae, k, af, ag, ah, ai, aj, l, ak, al, am, an, ao, n, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, o, aL, aM, aN, aO, aP, aQ, aR, aS, q, r, s i
	var t, w, x, y i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 j
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi j
	_ = aK
	d = m.G0
	e = Fn52206(m, 232, 16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	if e == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = 11067900
	c = Fn48790(m, e, 11067176, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+32)) = 11066888
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11066520
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = D
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aT
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aU
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = aW
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = aX
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = E
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = aY
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = aZ
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = a0
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = a1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))) = b(F)
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 121, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 121, 1))) = b(G)
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 122, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 122, 1))) = b(H)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 123, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 123, 1))) = b(K)
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(L)
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 125, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 125, 1))) = b(N)
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 126, 1))) = b(O)
	f = c + 128
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 139, 1))))
	if P < 0 {
		goto j
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = a2
	r = 136
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 4))) = Q
k:
	g = c + 140
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 151, 1))))
	if V < 0 {
		goto l
	}
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+140)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = a3
	s = 148
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 4))) = W
m:
	h = c + 152
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 163, 1))))
	if aa < 0 {
		goto n
	}
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a4
	t = 160
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4))) = ab
o:
	k = c + 164
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 175, 1))))
	if af < 0 {
		goto p
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = a5
	w = 172
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 4))) = ag
q:
	l = c + 176
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 187, 1))))
	if ak < 0 {
		goto r
	}
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = a6
	x = 184
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))) = al
s:
	n = c + 188
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 199, 1))))
	if ap < 0 {
		goto t
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = a7
	y = 196
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4))) = aq
u:
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = bf
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = bg
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = bh
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = bi
i:
	if e != 0 {
		goto v
	}
	q = 0
w:
	return q
h:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	aS = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto b
c:
	aJ = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aK = 11067176
	o = *I(p.Add(a, base.MemoryEA(m, 11067176, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = o
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(o+-24)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, 11067176, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aL)), 0, 4))) = aM
	aN = *I(p.Add(a, u(c)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+-20)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, 11067176, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aO)), 0, 4))) = aP
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aQ {
		goto x
	}
	aR = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aR)
	a = m.M
x:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
j:
	R = *I(p.Add(a, v(u(l0))+128))
	T = *I(p.Add(a, v(u(l0))+132))
	Fn16351(m, f, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto k
d:
	aG = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 139, 1))))
	if -1 < aH {
		goto y
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, aI)
	a = m.M
y:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto c
l:
	X = *I(p.Add(a, v(u(l0))+140))
	Y = *I(p.Add(a, v(u(l0))+144))
	Fn16351(m, g, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	goto m
e:
	aD = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 151, 1))))
	if -1 < aE {
		goto z
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aF)
	a = m.M
z:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto d
n:
	ac = *I(p.Add(a, v(u(l0))+152))
	ad = *I(p.Add(a, v(u(l0))+156))
	Fn16351(m, h, ac, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	goto o
f:
	aA = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if -1 < aB {
		goto A
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, aC)
	a = m.M
A:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto e
p:
	ah = *I(p.Add(a, v(u(l0))+164))
	ai = *I(p.Add(a, v(u(l0))+168))
	Fn16351(m, k, ah, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto f
	}
	goto q
g:
	ax = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 175, 1))))
	if -1 < ay {
		goto B
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, az)
	a = m.M
B:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto f
r:
	am = *I(p.Add(a, v(u(l0))+176))
	an = *I(p.Add(a, v(u(l0))+180))
	Fn16351(m, l, am, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto g
	}
	goto s
t:
	ar = *I(p.Add(a, v(u(l0))+188))
	as = *I(p.Add(a, v(u(l0))+192))
	Fn16351(m, n, ar, as)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto u
	}
	au = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < av {
		goto C
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, aw)
	a = m.M
C:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto g
v:
	q = e + 32
	goto w
}
func Fn51948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c, ak, A, al, am, e, an, C, ao, ap, aq, ar, as, at, D i
	var au, av, aw, ax, ay, az, aA, aB, aC, o, aD, E, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, F, aO, aP, G, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, g, a1, a2, a3, K, a4, a5, d, a6, a7, a8 i
	var a9, s, ba, L, bb, bc, bd, be, bf, bg, N, bh, bi, O, bj, bk i
	var t, bl, bm, bn, bo, bp, P, bq, br, w, bs, Q, bt, bu, R, bv i
	var f, T, bw, V, bx, by, W, bz, bA, x, bB, bC, bD, bE, bF, X i
	var bG, bH, y, bI, l, bJ, Y, bK, bL, Z, n, aa, ab, bM, r, q i
	var ac, ad, ae, bN, bO, bP, bQ, bR, bS, bT, bU, bV, af, bW, bX, bY i
	var bZ, b0, b1, ag, z, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc i
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs i
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ah, cH i
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, ai i
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1 j
	_, _ = aR, aT
	aj = m.G0
	c = aj - 432
	m.G0 = c
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))))
	if ak != 0 {
		ai = 0
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 140, 4)))
	e = m.T0[am].(func(*base.Module, i, i) i)(m, A, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l1))+80))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 64, 4)))
	cT = m.T0[ap].(func(*base.Module, i) j)(m, C)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 140, 4)))
	m.T0[as].(func(*base.Module, i, j))(m, e, cT)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l1))+80))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 64, 4)))
	cU = m.T0[av].(func(*base.Module, i) j)(m, D)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, u(e)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 148, 4)))
	m.T0[ay].(func(*base.Module, i, j))(m, e, cU)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, u(e)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+-48)), 0, 4)))
	aC = *I(p.Add(a, u(l2)))
	o = Fn11138(m, c+8, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	E = e + aB
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4)))
	m.T0[aF].(func(*base.Module, i, i))(m, E, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aK {
		goto e
	}
	aL = *I(p.Add(a, u(o)))
	Fn9058(m, aL)
	a = m.M
e:
	aM = *I(p.Add(a, u(e)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+-148)), 0, 4)))
	F = e + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 64, 4)))
	G = m.T0[aP].(func(*base.Module, i) i)(m, F)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if l3 == -1 {
		goto f
	}
	aR = Fn46345(m, G, 18390004, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	aV = *I(p.Add(a, v(u(l2))+4))
	aW = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	aZ = Fn52007(m, aY, aW)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	g = aV
h:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if a1 == 0 {
		goto i
	}
	a2 = *I(p.Add(a, u(e)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+-148)), 0, 4)))
	K = e + a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 104, 4)))
	d = m.T0[a5].(func(*base.Module, i) i)(m, K)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+-48)), 0, 4)))
	a9 = *I(p.Add(a, u(g)))
	s = Fn11138(m, c+8, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	L = d + a8
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 24, 4)))
	m.T0[bc].(func(*base.Module, i, i))(m, L, s)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto j
	}
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bZ {
		goto k
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, b0)
	a = m.M
k:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if ag == 254 {
		goto l
	}
	z = ag
m:
	b2 = Fn46339(m, z)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *I(p.Add(a, u(d)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 64, 4)))
	m.T0[b5].(func(*base.Module, i, i))(m, d, b2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, v(u(g))+4))
	b8 = *I(p.Add(a, u(d)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 108, 4)))
	m.T0[b9].(func(*base.Module, i, i))(m, d, b7)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	cc = *I(p.Add(a, u(d)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 72, 4)))
	m.T0[cd].(func(*base.Module, i, i))(m, d, cb&1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, v(u(g))+16))
	cg = *I(p.Add(a, u(d)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 88, 4)))
	m.T0[ch].(func(*base.Module, i, i))(m, d, i(u(cf&2)>>1))
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, u(d)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 80, 4)))
	m.T0[ck].(func(*base.Module, i, i))(m, d, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *I(p.Add(a, k[5]))
	cY = j(*U(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4))))
	cn = *I(p.Add(a, u(d)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 48, 4)))
	m.T0[co].(func(*base.Module, i, j))(m, d, cY)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *I(p.Add(a, u(d)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 68, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, u(d)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 84, 4)))
	cw = m.T0[cv].(func(*base.Module, i) i)(m, d)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn46365(m, c+8, l0, z, b1, 0, cs, cw, aZ)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *I(p.Add(a, u(d)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 320, 4)))
	m.T0[cA].(func(*base.Module, i, i))(m, d, c+8)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto n
	}
	cF = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < cF {
		goto o
	}
	cG = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, cG)
	a = m.M
o:
	ah = 0
	*B(p.Add(a, v(u(c))+19)) = b(ah)
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	cH = *I(p.Add(a, u(d)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 188, 4)))
	m.T0[cI].(func(*base.Module, i, i))(m, d, c+8)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto p
	}
	cN = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < cN {
		goto q
	}
	cO = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, cO)
	a = m.M
q:
	g = g + 28
	goto h
c:
	m.G0 = c + 432
	return ai
b:
	return 0
r:
	ai = af
	goto c
a:
	cP = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto s
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 8, 4)))
	m.T0[cR].(func(*base.Module, i))(m, e)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
s:
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
	goto b
d:
	aH = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aI {
		goto t
	}
	aJ = *I(p.Add(a, u(o)))
	Fn9058(m, aJ)
	a = m.M
t:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto a
f:
	aT = Fn27109(m, G, 18390016, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto g
i:
	N = *I(p.Add(a, v(u(l1))+80))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh+-48)), 0, 4)))
	O = N + bi
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	t = m.T0[bk].(func(*base.Module, i) i)(m, O)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	bo = *I(p.Add(a, u(e)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo+-48)), 0, 4)))
	P = e + bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 20, 4)))
	w = m.T0[br].(func(*base.Module, i) i)(m, P)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if bn < 0 {
		goto u
	}
	Q = t
v:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if bu < 0 {
		goto w
	}
	R = w
x:
	bv = m.G0
	f = bv - 432
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 416, 8))) = 0
	base.MemoryFill(m, f, i(0), i(413))
	Fn12245(m, f+20, 4, Q, R)
	a = m.M
	*I(p.Add(a, v(u(f))+420)) = 4414
	*I(p.Add(a, v(u(f))+416)) = 512374
	T = 0
	*I(p.Add(a, v(u(f))+16)) = T
	*I(p.Add(a, v(u(f))+4)) = 1
	*I(p.Add(a, u(f))) = 10
	Fn15005(m, f+424, l0+860, f)
	a = m.M
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 428, 4)))
	m.G0 = f + 432
	if bw != T {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 424, 8))) = 0
	base.MemoryFill(m, c+8, i(0), i(413))
	V = *I(p.Add(a, v(u(l1))+80))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx+-48)), 0, 4)))
	W = V + by
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 20, 4)))
	x = m.T0[bA].(func(*base.Module, i) i)(m, W)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	bE = *I(p.Add(a, u(e)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE+-48)), 0, 4)))
	X = e + bF
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 20, 4)))
	y = m.T0[bH].(func(*base.Module, i) i)(m, X)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	l = c + 28
	bJ = 4
	if bD < 0 {
		goto z
	}
	Y = x
A:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if bL < 0 {
		goto B
	}
	Z = y
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))) = b(bJ)
	n = 0
D:
	aa = l + n
	if n == 192 {
		goto E
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+7)), 0, 1))) = b(ab)
	if ab != 0 {
		n = n + 1
		goto D
	}
F:
	*H(p.Add(a, v(u(l))+2)) = h(n)
	r = 0
	q = n + 8
G:
	ac = l + q
	if r == 192 {
		goto H
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(ad)
	ae = 1
	if ad != 0 {
		r = r + ae
		q = q + ae
		goto G
	}
I:
	bO = q + -5
	*H(p.Add(a, u(l))) = h(bO)
	bP = i(*H(p.Add(a, v(u(l))+2)))
	bQ = q - bP + -8
	*H(p.Add(a, v(u(l))+4)) = h(bQ)
	*I(p.Add(a, v(u(c))+428)) = 261
	*I(p.Add(a, v(u(c))+424)) = 518433
	*I(p.Add(a, v(u(c))+24)) = 0
	*J(p.Add(a, v(u(c))+8)) = 4294967306
	cX = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	bR = Fn15017(m, l0+776, c+8, cX)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		af = 1
		goto J
	}
y:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	bU = Fn46998(m, bT, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	af = bU
J:
	bW = *I(p.Add(a, u(e)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 8, 4)))
	m.T0[bX].(func(*base.Module, i))(m, e)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	goto r
j:
	be = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bf {
		goto K
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, bg)
	a = m.M
K:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
u:
	Q = bm
	goto v
w:
	R = bt
	goto x
z:
	Y = bC
	goto A
B:
	Z = bK
	goto C
E:
	bM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+7)), 0, 1))) = b(bM)
	goto F
H:
	bN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(bN)
	goto I
l:
	z = 15
	goto m
n:
	cC = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < cD {
		goto L
	}
	cE = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, cE)
	a = m.M
L:
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto a
p:
	cK = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < cL {
		goto M
	}
	cM = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, cM)
	a = m.M
M:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto a
}
func Fn52473(m *base.Module, l0 int32) {
	a := m.M
	var x, b, y, z, c, e, A, B, d, f, C, D, E, F, G, H i
	var J, K, L, g, N, O, P, Q, R, S, T, U, V, h, W, X i
	var Y, Z, aa, ab, ac, ad, ae, k, af, ag, ah, ai, aj, ak, al, am i
	var an, l, ao, ap, aq, ar, as, at, au, av, aw, n, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, o, aG, aH, aI, aJ, aK, aL, aM, aN, aO, q i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, r, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, s, a7, a8, a9, ba, bb, bc, bd, be, bf, t, bg, bh i
	var bi, bj, bk, bl, bm, bn, bo, w, bp, bq, br, bs, bt, bu, bv, bw i
	var bx, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR j
	_ = A
	x = m.G0
	b = x - 176
	m.G0 = b
	Fn9045(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	if z == 0 {
		goto d
	}
	m.ExcPending = 1
a:
	return
d:
	c = i(bF)
	m.G0 = b
	e = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 11144208
	*I(p.Add(a, u(e))) = 0
	A = Fn9026(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if d != 12 {
		goto e
	}
	f = Fn9042(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	*I(p.Add(a, u(b))) = F
	Fn52425(m, 3044, 0, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	Fn9043(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
e:
	if d != 11 {
		goto g
	}
	g = Fn9042(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l0
	*I(p.Add(a, v(u(b))+16)) = Q
	Fn52425(m, 3045, 0, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	Fn9043(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
f:
	J = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		{
			m.ExcTag = u(J)
			m.ExcVals[0] = v(bG)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d != 10 {
		goto i
	}
	h = Fn9042(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l0
	*I(p.Add(a, v(u(b))+32)) = Z
	Fn52425(m, 3046, 0, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto j
	}
	Fn9043(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
h:
	T = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		{
			m.ExcTag = u(T)
			m.ExcVals[0] = v(bH)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if d != 9 {
		goto k
	}
	k = Fn9042(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, k)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l0
	*I(p.Add(a, v(u(b))+48)) = ai
	Fn52425(m, 3047, 0, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto l
	}
	Fn9043(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
j:
	ac = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		{
			m.ExcTag = u(ac)
			m.ExcVals[0] = v(bI)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if d != 8 {
		goto m
	}
	l = Fn9042(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = l0
	*I(p.Add(a, v(u(b))+64)) = ar
	Fn52425(m, 3048, 0, b+64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto n
	}
	Fn9043(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
l:
	al = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		{
			m.ExcTag = u(al)
			m.ExcVals[0] = v(bJ)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if d != 7 {
		goto o
	}
	n = Fn9042(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = l0
	*I(p.Add(a, v(u(b))+80)) = aA
	Fn52425(m, 3049, 0, b+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto p
	}
	Fn9043(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
n:
	au = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		{
			m.ExcTag = u(au)
			m.ExcVals[0] = v(bK)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if d != 6 {
		goto q
	}
	o = Fn9042(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = l0
	*I(p.Add(a, v(u(b))+96)) = aJ
	Fn52425(m, 3050, 0, b+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto r
	}
	Fn9043(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
p:
	aD = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		{
			m.ExcTag = u(aD)
			m.ExcVals[0] = v(bL)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if d != 5 {
		goto s
	}
	q = Fn9042(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = l0
	*I(p.Add(a, v(u(b))+112)) = aS
	Fn52425(m, 3051, 0, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto t
	}
	Fn9043(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
r:
	aM = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		{
			m.ExcTag = u(aM)
			m.ExcVals[0] = v(bM)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if d != 4 {
		goto u
	}
	r = Fn9042(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, r)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = l0
	*I(p.Add(a, v(u(b))+128)) = a1
	Fn52425(m, 3052, 0, b+128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto v
	}
	Fn9043(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
t:
	aV = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		{
			m.ExcTag = u(aV)
			m.ExcVals[0] = v(bN)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if d != 3 {
		goto w
	}
	s = Fn9042(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, s)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = l0
	*I(p.Add(a, v(u(b))+144)) = ba
	Fn52425(m, 3053, 0, b+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto x
	}
	Fn9043(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
v:
	a4 = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		{
			m.ExcTag = u(a4)
			m.ExcVals[0] = v(bO)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = Fn9042(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if d != 2 {
		goto y
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, t)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = l0
	*I(p.Add(a, v(u(b))+160)) = bj
	Fn52425(m, 3054, 0, b+160)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto z
	}
	Fn9043(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
x:
	bd = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		{
			m.ExcTag = u(bd)
			m.ExcVals[0] = v(bP)
			m.ExcPending = 1
		}
		goto a
	}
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
y:
	w = 0
	Fn52425(m, 1105, w, w)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto A
	}
	Fn9043(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
z:
	bm = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		{
			m.ExcTag = u(bm)
			m.ExcVals[0] = v(bQ)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bq = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		{
			m.ExcTag = u(bq)
			m.ExcVals[0] = v(bR)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, c, O, al, am, P, W, an, Q, ao, ap, aq, C, X, f, D i
	var ar, as, w, at, E, Y, F, au, av, aw, d, ax, ay, az, aA, aB i
	var aC, G, Z, aD, aE, aF, aG, n, aH, R, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, o, aU, T, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, a7, a8, a9, q, ba, bb, aa, s, l, t, ab i
	var bc, K, bd, ac, ad, x, y, be, V, bf, ae, r, bg, L, g, bh i
	var bi, bj, N, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, af, bu, bv i
	var bw, bx, by, ag, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK i
	var bL, bM, bN, ah, bO, bP, ai, bQ, bR, bS, bT, bU, bV, z, A, bW i
	var bX, aj, bY, bZ, b0, b1 i
	var e, b2, b3, b4, b5, b6, b7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, au, ax, aA, aS, a3, a6, a8, bs, bI, bU, bW, b0, b3
	ak = m.G0
	c = ak - 1184
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4))) = 0
	O = Fn53431(m, l0, l1, c+1176, c+1180)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if O == 10 {
		goto n
	}
	if O == 44 {
		aj = O
		goto g
	}
	Fn58989(m, 956334, 512239, 4490)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bZ = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b0 = Fn55506(m, Q)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
c:
	return 0
o:
	Fn58989(m, 1076812, 512239, 4597)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto e
g:
	m.G0 = c + 1184
	return aj
n:
	P = *I(p.Add(a, v(u(c))+1180))
	if P == 0 {
		goto p
	}
	W = *I(p.Add(a, v(u(c))+1176))
	if W == 0 {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	Fn53640(m, l1, l2, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto s
	}
r:
	Q = Fn55504(m, c+1156, 1, l1, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if ap == 0 {
		goto t
	}
	z = 11
	A = P
f:
	Fn9058(m, A)
	a = m.M
	bW = Fn55506(m, Q)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aj = z
	goto g
h:
	Fn53366(m, l0, 4587)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if l1 != 0 {
		goto u
	}
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	L = bb
i:
	if L == 0 {
		goto v
	}
	g = *I(p.Add(a, v(u(c))+1176))
	if L == g {
		goto w
	}
	Fn58989(m, 440753, 512239, 4592)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto e
j:
	a8 = Fn53157(m, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	q = G
	goto h
x:
	Fn9058(m, T)
	a = m.M
	goto j
b:
	a5 = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn53157(m, c+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
y:
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aP {
		goto z
	}
	aQ = *I(p.Add(a, u(n)))
	aR = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
z:
	if R == 0 {
		goto A
	}
	aS = Fn57601(m, R, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	Fn9058(m, R)
	a = m.M
A:
	o = Fn9646(m, c+4, G)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	T = Fn53437(m, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto B
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a0 {
		goto C
	}
	a1 = *I(p.Add(a, u(o)))
	a2 = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
C:
	if T == 0 {
		goto j
	}
	a3 = Fn57601(m, T, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto x
q:
	Fn58989(m, 206920, 512239, 4495)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 206206, 512239, 4494)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto c
t:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 73, 1))))
	if aq == 1 {
		q = P
		goto h
	}
	C = c + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = e
	X = c + 32
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = f
	D = c + 36
	*I(p.Add(a, u(C))) = D
	*J(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+556)) = f
	*J(p.Add(a, v(u(c))+548)) = e
	*I(p.Add(a, v(u(c))+20)) = D
	ar = 28
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	w = 1
	at = as + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(at))
	E = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = e
	Y = c + 576
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = f
	F = c + 580
	*I(p.Add(a, u(E))) = F
	*J(p.Add(a, v(u(c))+560)) = e
	*I(p.Add(a, v(u(c))+1100)) = f
	*J(p.Add(a, v(u(c))+1092)) = e
	*I(p.Add(a, v(u(c))+564)) = F
	au = 572
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	aw = av + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(aw))
	*I(p.Add(a, v(u(c))+1108)) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, v(u(c))+1120)) = f
	d = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	*J(p.Add(a, u(E))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(w)
	*I(p.Add(a, v(u(d))+1084)) = f
	*J(p.Add(a, v(u(d))+1076)) = e
	*I(p.Add(a, v(u(d))+548)) = F
	*I(p.Add(a, u(Y))) = f
	*I(p.Add(a, u(E))) = F
	ax = 556
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	az = ay + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(az))
	*J(p.Add(a, u(d))) = e
	*J(p.Add(a, u(C))) = e
	*I(p.Add(a, v(u(d))+540)) = f
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, u(X))) = f
	*I(p.Add(a, v(u(d))+4)) = D
	*I(p.Add(a, u(C))) = D
	aA = 12
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aC = aB + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aC))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(f)
	*B(p.Add(a, v(u(d))+1090)) = b(f)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	G = *I(p.Add(a, v(u(c))+1180))
	Z = 0
	Fn53448(m, 35, l1, G, Z, Z, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	Fn57561(m, c+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	b2 = *J(p.Add(a, v(u(c))+1136))
	b3 = Fn57512(m, aF, b2, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	n = Fn9646(m, c+4, G)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	R = Fn53436(m, n)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto y
	}
	aJ = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aK {
		goto D
	}
	aL = *I(p.Add(a, u(n)))
	aM = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto b
B:
	aW = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aX {
		goto E
	}
	aY = *I(p.Add(a, u(o)))
	aZ = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto b
u:
	*I(p.Add(a, v(u(c))+16)) = l1
	aa = l0 + 4
	s = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if l == s {
		r = s
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	ab = base.I32_popcnt(l)
	if 1 < u(ab) {
		goto F
	}
	K = (l + -1) & t
k:
	bd = *I(p.Add(a, u(aa)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(bd+K<<2)), 0, 4)))
	if ac == 0 {
		r = s
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad == 0 {
		r = s
		goto d
	}
	x = ad
G:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if t == y {
		goto H
	}
	if 1 < u(ab) {
		goto I
	}
	V = y & (l + -1)
l:
	if V != K {
		r = s
		goto d
	}
J:
	ae = *I(p.Add(a, u(x)))
	if ae != 0 {
		x = ae
		goto G
	}
	r = s
d:
	if r != 0 {
		goto K
	}
	L = 0
	goto i
F:
	if u(t) < u(l) {
		K = t
		goto k
	}
	bc = base.I32_rem_u_s(t, l)
	K = bc
	goto k
H:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if bf != t {
		goto J
	}
	r = x
	goto d
I:
	if u(y) < u(l) {
		V = y
		goto l
	}
	be = base.I32_rem_u_s(y, l)
	V = be
	goto l
K:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	L = bg
	goto i
v:
	bP = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(bP))
	ai = 44
	bQ = base.AtomicLoad32_8u(m, l0, i(116))
	if bQ != 1 {
		z = ai
		A = q
		goto f
	}
	bR = 0
	base.AtomicStore32_8(m, l0, i(116), bR)
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = 0
	bV = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = bV + 1
	z = ai
	A = q
	goto f
w:
	Fn53438(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	N = *I(p.Add(a, v(u(g))+76))
	if bj-N != 96 {
		goto o
	}
L:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4)))
	if bk != 0 {
		goto m
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 44, 4)))
	if bl != 0 {
		goto m
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 1))))
	if bm != 1 {
		goto M
	}
m:
	bn = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(bn))
	bo = base.AtomicLoad32_8u(m, l0, i(116))
	if bo != 1 {
		goto N
	}
	bp = 0
	base.AtomicStore32_8(m, l0, i(116), bp)
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 0
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = bt + 1
N:
	af = Fn9143(m)
	a = m.M
	if af != 0 {
		goto O
	}
P:
	Fn53366(m, l0, 4608)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto L
M:
	*I(p.Add(a, v(u(c))+20)) = g
	bv = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(c))+16)) = bv
	Fn53439(m, l0+44, c+16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn53392(m, l0, g)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, v(u(g))+80))
	ag = *I(p.Add(a, v(u(g))+76))
	if by-ag == 96 {
		goto Q
	}
	Fn58989(m, 1076812, 512239, 4616)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto e
O:
	bu = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bu+28)), 0, 4))) = af
	goto P
Q:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4)))
	if bA == 0 {
		goto R
	}
	Fn58989(m, 1085124, 512239, 4617)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto e
R:
	Fn53394(m, l0, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(bD))
	bE = base.AtomicLoad32_8u(m, l0, i(116))
	if bE != 1 {
		goto S
	}
	bF = 0
	base.AtomicStore32_8(m, l0, i(116), bF)
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 0
	bJ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = bJ + 1
S:
	bK = Fn57602(m, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		z = 10
		A = q
		goto f
	}
	bM = Fn57601(m, q, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto T
	}
	ah = 100
U:
	z = ah
	A = q
	goto f
T:
	ah = 10
	goto U
}
func Fn53807(m *base.Module) {
	a := m.M
	var aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, A, T, U, b, t, ad i
	var e, aR, aS, h, ae, af, C, w, aT, V, aU, ag, x, g, aV, ah i
	var aW, ai, aj, s, aX, aY, aZ, n, o, a0, a1, D, ak, a2, a3, W i
	var E, d, a4, X, al, a5, a6, a7, a8, am, Y, an, ao, ap, a9, aq i
	var ar, ba, bb, bc, as, bd, be, bf, G, bg, bh, H, K, bi, bj, L i
	var at, N, q, O, P, bk, y, Q, bl, bm, bn, bo, bp, Z, R, au i
	var r, av, bq, l, z, aa, aw, ab, br, bs, ax, S, ay, bt, ac, bu i
	var bv, bw, az, aA, aB, aC, aD, aE, bx, by i
	var bz, bA, aF, bB, bC, bD j
	var aG, aH, bE f
	_, _, _, _, _, _, _, _, _, _ = aJ, aL, aN, aP, aR, a0, bd, bi, bv, bx
	aI = m.G0
	c = aI - 128
	m.G0 = c
	base.MemoryCopy(m, c+24, i(11152164), i(96))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 8
	*I(p.Add(a, v(u(c))+120)) = c + 24
	bz = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+16)) = bz
	aJ = Fn52780(m, 18406460, c+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn9255(m, 23101, 0, 1024)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.MemoryCopy(m, c+24, i(11152260), i(48))
	*I(p.Add(a, v(u(c))+124)) = 4
	*I(p.Add(a, v(u(c))+120)) = c + 24
	bA = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+8)) = bA
	aN = Fn53689(m, 18406484, c+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn9255(m, 23102, 0, 1024)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	A = 0
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18406504, 8))) = aF
	*J(p.Add(a, base.MemoryEA(m, 0, 18406512, 8))) = aF
	*I(p.Add(a, base.MemoryEA(m, 0, 18406520, 4))) = 1065353216
	T = A
	U = A
	b = A
	t = A
	ad = 0
r:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 11152308, 1))))
	if b == 0 {
		x = ad
		goto c
	}
	aR = base.B2i32(1 < u(base.I32_popcnt(b)))
	if 1 < u(base.I32_popcnt(b)) {
		goto s
	}
	h = (b + -1) & e
f:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(U+h<<2)), 0, 4)))
	if ae == 0 {
		x = h
		goto c
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if af == 0 {
		x = h
		goto c
	}
	C = af
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if w == e {
		goto u
	}
	if 1 < u(base.I32_popcnt(b)) {
		goto v
	}
	V = w & (b + -1)
g:
	if V == h {
		goto h
	}
	x = h
c:
	g = Fn9012(m, 20)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = e
	ah = 0
	*I(p.Add(a, u(g))) = ah
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(t+i(k[64]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bB
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[65]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 4))) = aW
	aG = *F(p.Add(a, k[66]))
	aH = base.F32_convert_i32_u(T + 1)
	if b == ah {
		goto w
	}
	if base.F32_lt(base.F32_mul(aG, base.F32_convert_i32_u(b)), aH) == 0 {
		l = b
		z = x
		goto d
	}
w:
	ai = b<<1 | (base.B2i32(u(b) < 3) | base.B2i32(b&(b+-1) != 0))
	aj = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aH, aG)))
	if u(aj) < u(ai) {
		goto x
	}
	s = aj
y:
	if s == 1 {
		n = b
		o = 2
		goto j
	}
	if s&(s+-1) != 0 {
		goto z
	}
	n = b
	o = s
j:
	if u(n) < u(o) {
		d = o
		goto A
	}
	if u(n) <= u(o) {
		goto b
	}
	a0 = 0
	a1 = *I(p.Add(a, k[67]))
	bE = *F(p.Add(a, k[66]))
	D = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(a1), bE)))
	if u(n) < 3 {
		goto k
	}
	if 1 < u(base.I32_popcnt(n)) {
		goto k
	}
	if u(D) < 2 {
		goto B
	}
	ak = i(1) << (uint(32-base.I32_clz(D+-1)) % 32)
C:
	W = ak
D:
	if u(W) < u(o) {
		goto E
	}
	E = W
F:
	if u(n) <= u(E) {
		goto b
	}
	if E == 0 {
		goto G
	}
	d = E
A:
	if u(d) < 1073741824 {
		goto H
	}
	Fn9770(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
I:
	bx = Fn9255(m, 23103, 0, 1024)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.G0 = c + 128
	return
l:
	aE = t + 12
	if aE != 48 {
		T = aA
		U = aB
		b = aC
		t = aE
		ad = aD
		goto r
	}
	goto I
s:
	if u(e) < u(b) {
		h = e
		goto f
	}
	aS = base.I32_rem_u_s(e, b&255)
	h = aS
	goto f
J:
	x = h
	goto c
h:
	ag = *I(p.Add(a, u(C)))
	if ag != 0 {
		C = ag
		goto t
	}
	goto J
u:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 1))))
	if aU == e {
		aA = T
		aB = U
		aC = b
		aD = h
		goto l
	}
	goto h
v:
	if u(w) < u(b) {
		V = w
		goto g
	}
	aT = base.I32_rem_u_s(w, b)
	V = aT
	goto g
d:
	aa = *I(p.Add(a, k[68]))
	aw = aa + z<<2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if ab != 0 {
		goto K
	}
	br = 0
	bs = *I(p.Add(a, k[69]))
	*I(p.Add(a, u(g))) = bs
	*I(p.Add(a, k[69])) = g
	*I(p.Add(a, u(aw))) = 18406512
	ax = *I(p.Add(a, u(g)))
	if ax == br {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	ay = l + -1
	if l&ay != 0 {
		goto L
	}
	ac = S & ay
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+ac<<2)), 0, 4))) = g
m:
	bv = 0
	bw = *I(p.Add(a, k[67]))
	az = bw + 1
	*I(p.Add(a, k[67])) = az
	aA = az
	aB = aa
	aC = l
	aD = z
	goto l
b:
	r = *I(p.Add(a, k[70]))
	av = r + -1
	if r&av != 0 {
		goto M
	}
	l = r
	z = av & e
	goto d
N:
	bc = 0
	as = *I(p.Add(a, k[68]))
	*I(p.Add(a, k[68])) = al
	if as == bc {
		G = al
		goto O
	}
	bd = 0
	be = *I(p.Add(a, k[70]))
	Fn9018(m, as, be<<2)
	a = m.M
	bf = *I(p.Add(a, k[68]))
	G = bf
O:
	bg = 0
	*I(p.Add(a, k[70])) = d
	if X == bg {
		goto P
	}
	base.MemoryFill(m, G, i(0), X)
P:
	bh = 0
	H = *I(p.Add(a, k[69]))
	if H == bh {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	bi = base.B2i32(1 < u(base.I32_popcnt(d)))
	if 1 < u(base.I32_popcnt(d)) {
		goto Q
	}
	L = K & (d + -1)
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+L<<2)), 0, 4))) = 18406512
	at = *I(p.Add(a, u(H)))
	if at == 0 {
		goto b
	}
	N = L
	q = at
	O = H
R:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if 1 < u(base.I32_popcnt(d)) {
		goto S
	}
	y = P & (d + -1)
p:
	if y != N {
		goto T
	}
	Z = N
	R = q
q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if au != 0 {
		N = Z
		q = au
		O = R
		goto R
	}
	goto b
G:
	aq = 0
	ar = *I(p.Add(a, k[68]))
	*I(p.Add(a, k[68])) = aq
	if ar == aq {
		goto U
	}
	ba = *I(p.Add(a, k[70]))
	Fn9018(m, ar, ba<<2)
	a = m.M
U:
	bb = 0
	*I(p.Add(a, k[70])) = bb
	goto b
i:
	a7 = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18406512, 4)))
	if am == a8 {
		goto V
	}
	Y = am
W:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9018(m, Y, 20)
	a = m.M
	if an != 0 {
		Y = an
		goto W
	}
V:
	ao = 0
	ap = *I(p.Add(a, k[68]))
	*I(p.Add(a, k[68])) = ao
	if ap == ao {
		goto X
	}
	a9 = *I(p.Add(a, k[70]))
	Fn9018(m, ap, a9<<2)
	a = m.M
X:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
e:
	a6 = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, g, 20)
	a = m.M
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto i
x:
	s = ai
	goto y
z:
	aX = Fn7927(m, s)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	aZ = *I(p.Add(a, k[70]))
	n = aZ
	o = aX
	goto j
k:
	a2 = Fn7927(m, D)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	W = a2
	goto D
B:
	ak = D
	goto C
E:
	E = o
	goto F
H:
	X = d << 2
	al = Fn9012(m, X)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto e
	}
	goto N
Q:
	if u(K) < u(d) {
		L = K
		goto o
	}
	bj = base.I32_rem_u_s(K, d)
	L = bj
	goto o
S:
	if u(P) < u(d) {
		y = P
		goto p
	}
	bk = base.I32_rem_u_s(P, d)
	y = bk
	goto p
T:
	Q = G + y<<2
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if bl == 0 {
		*I(p.Add(a, u(Q))) = O
		Z = y
		R = q
		goto q
	}
	bm = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = bm
	bn = *I(p.Add(a, u(Q)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	*I(p.Add(a, u(q))) = bo
	bp = *I(p.Add(a, u(Q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4))) = q
	Z = N
	R = O
	goto q
M:
	if !(u(r) <= u(e)) {
		l = r
		z = e
		goto d
	}
	bq = base.I32_rem_u_s(e, r)
	l = r
	z = bq
	goto d
K:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(g))) = bu
	*I(p.Add(a, u(ab))) = g
	goto m
L:
	if u(S) < u(l) {
		ac = S
		goto n
	}
	bt = base.I32_rem_u_s(S, l)
	ac = bt
	goto n
}
func Fn54140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, b, ap, aq, d, ar, f, as, at, au, E, av, aw, ax, ay, az i
	var aA, g, aB, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, F, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, G, bd, be, bf, bg, bh i
	var bi, bj, H, bk, bl, bm, bn, bo, bp, bq, br, bs, K, bt, bu, bv i
	var L, bw, bx, by, bz, bA, bB, N, bC, bD, bE, O, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, k, bO, bP, bQ, bR, bS, bT, bU, bV, l, bW i
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, x, b6, P, Q, c, b7, e i
	var b8, b9, R, ca, cb, n, T, cc, cd, U, ce, cf, cg, V, ch, ci i
	var o, cj, ck, cl, W, cm, cn, co, X, cp, cq, q, cr, cs, r, ct i
	var s, cu, t, cv, Y, cw, Z, cx, aa, y, z, A, ab, ac, ad, ae i
	var af, C, cy, ag, D, ah, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI i
	var cJ, cK, cL, cM, ai, w, cN, aj, ak, cO, cP, al, cQ, cR, cS, am i
	var cT, cU, cV, cW, cX, cY, cZ, c0 i
	var an, c1, c2, c3, c4, c5, c6, c7, c8, c9 j
	_, _, _, _, _, _, _, _, _, _ = aC, aK, a9, bM, bP, bX, ct, cv, cF, cN
	ao = m.G0
	b = ao - 32
	m.G0 = b
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = an
	*J(p.Add(a, v(u(b))+16)) = an
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 104, 4)))
	d = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	f = Fn11138(m, b+4, 499137)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 4)))
	E = m.T0[au].(func(*base.Module, i, i) i)(m, d, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < az {
		goto h
	}
	aA = *I(p.Add(a, u(f)))
	Fn9058(m, aA)
	a = m.M
h:
	if E == 0 {
		goto c
	}
	g = Fn11138(m, b+4, 499137)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn46407(m, d, g, b+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto i
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aH {
		goto j
	}
	aI = *I(p.Add(a, u(g)))
	Fn9058(m, aI)
	a = m.M
j:
	h = Fn11138(m, b+4, 284586)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn46407(m, d, h, b+16)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto k
	}
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aP {
		goto c
	}
	aQ = *I(p.Add(a, u(h)))
	Fn9058(m, aQ)
	a = m.M
c:
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 104, 4)))
	F = m.T0[aS].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 32, 4)))
	m.T0[aV].(func(*base.Module, i))(m, F)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 116, 4)))
	c4 = m.T0[aY].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 120, 4)))
	m.T0[a1].(func(*base.Module, i, j))(m, l0, c4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 100, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, u(l0)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 112, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i) i)(m, l0, a5)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, u(l0)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 40, 4)))
	G = m.T0[bc].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 232, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, G)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto l
	}
	bi = *I(p.Add(a, u(l0)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 36, 4)))
	H = m.T0[bj].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 344, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, H)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	if l0 != bq {
		goto m
	}
l:
	br = *I(p.Add(a, u(l0)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 40, 4)))
	K = m.T0[bs].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 196, 4)))
	L = m.T0[bv].(func(*base.Module, i) i)(m, K)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 32, 4)))
	m.T0[by].(func(*base.Module, i))(m, L)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, u(l0)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 40, 4)))
	N = m.T0[bB].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, u(l1)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 36, 4)))
	O = m.T0[bE].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 192, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, O)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 204, 4)))
	bM = m.T0[bL].(func(*base.Module, i, i) i)(m, N, bI)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
m:
	if E == 0 {
		goto d
	}
	k = Fn11138(m, b+4, 284586)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c5 = *J(p.Add(a, v(u(b))+16))
	bP = Fn27204(m, d, k, c5)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto n
	}
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bU {
		goto o
	}
	bV = *I(p.Add(a, u(k)))
	Fn9058(m, bV)
	a = m.M
o:
	l = Fn11138(m, b+4, 499137)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c7 = *J(p.Add(a, v(u(b))+24))
	bX = Fn27204(m, d, l, c7)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto p
	}
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < b2 {
		goto d
	}
	b3 = *I(p.Add(a, u(l)))
	Fn9058(m, b3)
	a = m.M
d:
	b4 = *I(p.Add(a, u(l1)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 144, 4)))
	x = m.T0[b5].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if P == Q {
		goto e
	}
	c = P
q:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = b7 + 4
	b8 = *I(p.Add(a, u(l0)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 148, 4)))
	R = m.T0[b9].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	n = cb
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 20, 4)))
	U = m.T0[cd].(func(*base.Module, i) i)(m, T+4)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf+-48)), 0, 4)))
	V = U + cg
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 20, 4)))
	o = m.T0[ci].(func(*base.Module, i) i)(m, V)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 20, 4)))
	W = m.T0[cl].(func(*base.Module, i) i)(m, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn+-48)), 0, 4)))
	X = W + co
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 20, 4)))
	q = m.T0[cq].(func(*base.Module, i) i)(m, X)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	ct = base.B2i32(r < 0)
	if r < 0 {
		goto s
	}
	s = r
t:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	cv = base.B2i32(t < 0)
	if t < 0 {
		goto u
	}
	Y = t
v:
	if s != Y {
		goto w
	}
	cw = *I(p.Add(a, u(o)))
	if r < 0 {
		goto x
	}
	Z = o
y:
	cx = *I(p.Add(a, u(q)))
	if t < 0 {
		goto z
	}
	aa = q
A:
	y = 0
	if s == y {
		C = y
		goto f
	}
	z = Z
	A = aa
	ab = s
B:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if ac != ad {
		goto C
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		z = z + ae
		A = A + ae
		ab = af
		goto B
	}
	C = y
f:
	if C == 0 {
		goto D
	}
w:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if n == cy {
		goto E
	}
	ag = 4
F:
	n = n + ag
	goto r
g:
	aw = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ax {
		goto G
	}
	ay = *I(p.Add(a, u(f)))
	Fn9058(m, ay)
	a = m.M
G:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
i:
	aE = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aF {
		goto H
	}
	aG = *I(p.Add(a, u(g)))
	Fn9058(m, aG)
	a = m.M
H:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto a
k:
	aM = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aN {
		goto I
	}
	aO = *I(p.Add(a, u(h)))
	Fn9058(m, aO)
	a = m.M
I:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto a
n:
	bR = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bS {
		goto J
	}
	bT = *I(p.Add(a, u(k)))
	Fn9058(m, bT)
	a = m.M
J:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
p:
	bZ = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < b0 {
		goto K
	}
	b1 = *I(p.Add(a, u(l)))
	Fn9058(m, b1)
	a = m.M
K:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto a
e:
	cO = *I(p.Add(a, u(l0)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 40, 4)))
	al = m.T0[cP].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *I(p.Add(a, u(l1)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 36, 4)))
	am = m.T0[cS].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 168, 4)))
	cW = m.T0[cV].(func(*base.Module, i) i)(m, am)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 172, 4)))
	m.T0[cZ].(func(*base.Module, i, i))(m, al, cW)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.G0 = b + 32
	return
D:
	D = *I(p.Add(a, u(n)))
	ah = D + 4
	cz = *I(p.Add(a, u(e)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 44, 4)))
	cB = m.T0[cA].(func(*base.Module, i) i)(m, e)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 56, 4)))
	cF = m.T0[cE].(func(*base.Module, i, i) i)(m, ah, cB)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *I(p.Add(a, u(e)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 60, 4)))
	c9 = m.T0[cI].(func(*base.Module, i) j)(m, e)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *I(p.Add(a, v(u(D))+4))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 64, 4)))
	m.T0[cL].(func(*base.Module, i, j))(m, ah, c9)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ai = c + 4
	w = *I(p.Add(a, v(u(x))+4))
	cN = base.B2i32(c == w)
	if c == w {
		goto L
	}
	aj = ai
M:
	if c == w {
		goto N
	}
	ak = ai
O:
	if ak != Q {
		c = aj
		goto q
	}
	goto e
s:
	s = cs
	goto t
u:
	Y = cu
	goto v
x:
	Z = cw
	goto y
z:
	aa = cx
	goto A
C:
	C = ac - ad
	goto f
E:
	ag = 0
	goto F
L:
	aj = c
	goto M
N:
	ak = w
	goto O
}
func Fn55679(m *base.Module, l0 int32) {
	a := m.M
	var aG, b, aH, aI, aJ, aK, e, aL, aM, aN, h, y, aO, aP, c, aQ i
	var q, aR, aS, aT, aU, aV, aW, aX, z, A, C, aY, D, d, E, f i
	var aZ, r, F, g, G, s, t, l, K, n, a0, a1, a2, a3, a4, a5 i
	var a6, o, w, L, a7, a8, a9, ba, bb, bc, N, O, P, Q, R, S i
	var T, bd, be, bf, bg, bh, bi, bj, V, W, bk, bl, bm, bn, X, Y i
	var Z, aa, ab, ac, ad, bo, bp, bq, br, bs, bt, bu, x, ae, af, ag i
	var ah, ai, aj, bv, bw, bx, by, bz, bA, bB, bC, ak, al, am, an, ao i
	var ap, aq, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, ar, as, at, au, av, aw, ax, bV, bW, bX, bY, bZ i
	var ay, az, aA, aB, aC, aD, aE, b0, b1, b2, b3 i
	var b4, b5, b6, aF, b7 j
	_, _, _, _, _, _ = aI, aW, a5, ba, bQ, bS
	aG = m.G0
	b = aG - 8224
	m.G0 = b
	Fn55674(m, b+4224, 4000)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = b + 4224
	aI = Fn9423(m, b+208, 4011, 373765, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+144)) = b + 4224
	Fn55676(m, 1, 180267, b+144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = Fn9385(m, b+208, 42272)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	aM = 0
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if aN == aM {
		goto e
	}
	h = 0
i:
	y = 0
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(18515076), 4)))))
	if l0 == y {
		goto j
	}
	if 4 < aO {
		goto e
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = 266
	*I(p.Add(a, v(u(b))+168)) = 509718
	b4 = *J(p.Add(a, v(u(b))+168))
	*J(p.Add(a, v(u(b))+136)) = b4
	aP = *I(p.Add(a, k[71]))
	c = aP + h*9120
	Fn52839(m, c+32, b+136)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(9016), 4)))))
	if q != 0 {
		goto k
	}
	aR = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4))), u(aR))
	aS = base.AtomicLoad32_8u(m, c, i(60))
	if aS != 1 {
		goto f
	}
	aT = 0
	base.AtomicStore32_8(m, c, i(60), aT)
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Fn57688(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = aX + 1
f:
	W = h + 1
	bk = *I(p.Add(a, k[72]))
	if u(W) < u(bk) {
		h = W
		goto i
	}
e:
	bl = Fn9373(m, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto l
	}
	bn = m.G4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	Y = *I(p.Add(a, k[73]))
	if Y != 0 {
		aa = Y
		goto m
	}
	Z = 17643464
	*I(p.Add(a, k[73])) = Z
	aa = Z
m:
	ab = X >> 31
	ac = X ^ ab - ab
	if 79 < u(ac) {
		goto n
	}
	ad = ac
o:
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad<<1)), 9714976, 2))))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 20, 4)))
	bq = Fn9264(m, bo+9713392, bp)
	a = m.M
	*I(p.Add(a, v(u(b))+68)) = bq
	*I(p.Add(a, v(u(b))+64)) = b + 208
	Fn55676(m, 2, 197789, b+64)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
b:
	m.G0 = b + 8224
	return
a:
	return
h:
	bZ = m.G4
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if az != 0 {
		aB = az
		goto p
	}
	aA = 17643464
	*I(p.Add(a, k[73])) = aA
	aB = aA
p:
	aC = ay >> 31
	aD = ay ^ aC - aC
	if 79 < u(aD) {
		goto q
	}
	aE = aD
r:
	b0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aE<<1)), 9714976, 2))))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	b2 = Fn9264(m, b0+9713392, b1)
	a = m.M
	*I(p.Add(a, v(u(b))+4)) = b2
	*I(p.Add(a, u(b))) = b + 208
	Fn55676(m, 2, 192724, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
s:
	bL = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4))), u(bL))
	bM = base.AtomicLoad32_8u(m, c, i(60))
	if bM != 1 {
		goto t
	}
	bN = 0
	base.AtomicStore32_8(m, c, i(60), bN)
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Fn57688(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = 0
	bR = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = bR + 1
t:
	bS = Fn9373(m, e)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = m.G4
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	as = *I(p.Add(a, k[73]))
	if as != 0 {
		au = as
		goto u
	}
	at = 17643464
	*I(p.Add(a, k[73])) = at
	au = at
u:
	av = ar >> 31
	aw = ar ^ av - av
	if 79 < u(aw) {
		goto v
	}
	ax = aw
w:
	bV = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax<<1)), 9714976, 2))))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	bX = Fn9264(m, bV+9713392, bW)
	a = m.M
	*I(p.Add(a, v(u(b))+84)) = bX
	*I(p.Add(a, v(u(b))+80)) = E
	Fn55676(m, 2, 187864, b+80)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
x:
	if t == 0 {
		goto y
	}
	Fn58989(m, 1434845, 509718, 301)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = Fn9225(m, b+208, b+4224)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto z
	}
	bC = m.G4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	al = *I(p.Add(a, k[73]))
	if al != 0 {
		an = al
		goto A
	}
	am = 17643464
	*I(p.Add(a, k[73])) = am
	an = am
A:
	ao = ak >> 31
	ap = ak ^ ao - ao
	if 79 < u(ap) {
		goto B
	}
	aq = ap
C:
	bD = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq<<1)), 9714976, 2))))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4)))
	bF = Fn9264(m, bD+9713392, bE)
	a = m.M
	*I(p.Add(a, v(u(b))+40)) = bF
	*I(p.Add(a, v(u(b))+36)) = b + 4224
	*I(p.Add(a, v(u(b))+32)) = b + 208
	Fn55676(m, 2, 197667, b+32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
D:
	Fn58989(m, 158773, 509718, 306)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = *I(p.Add(a, k[74]))
	if z == 100 {
		d = q
		goto E
	}
	A = z * q
	C = 100
	aY = base.I32_div_u_s(A, C)
	if u(A) < u(C) {
		goto F
	}
	D = aY
G:
	d = D
E:
	E = d << 3
	f = Fn9055(m, E)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if f == 0 {
		goto s
	}
	r = 0
	if d == r {
		n = r
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9008, 4)))
	if F == 0 {
		n = r
		goto c
	}
	g = F
	G = 0
	s = f
H:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 21, 1))))
	if u(t+-1) < 2 {
		goto I
	}
	if t != 5 {
		goto x
	}
I:
	b5 = j(*U(p.Add(a, u(g))))
	b6 = j(*U(p.Add(a, v(u(g))+4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = b5<<32 | b6
	l = G + 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	if K == 0 {
		n = l
		goto c
	}
	if u(l) < u(d) {
		g = K
		G = l
		s = s + 8
		goto H
	}
	n = l
c:
	if n != d {
		goto D
	}
	a0 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4))), u(a0))
	a1 = base.AtomicLoad32_8u(m, c, i(60))
	if a1 != 1 {
		goto J
	}
	a2 = 0
	base.AtomicStore32_8(m, c, i(60), a2)
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Fn57688(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = a6 + 1
J:
	if d == 0 {
		goto d
	}
	o = 0
	w = f
K:
	L = 0
	a7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(18515076), 4)))))
	if l0 == L {
		goto L
	}
	if 4 < a7 {
		goto d
	}
L:
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*U(p.Add(a, v(u(b))+132)) = u(aF)
	b7 = j(v(aF) >> 32)
	*U(p.Add(a, v(u(b))+128)) = u(b7)
	a8 = Fn9386(m, e, 1558253, b+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if -1 < a8 {
		goto M
	}
	Fn9058(m, f)
	a = m.M
	ba = Fn9373(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = m.G4
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	O = *I(p.Add(a, k[73]))
	if O != 0 {
		Q = O
		goto N
	}
	P = 17643464
	*I(p.Add(a, k[73])) = P
	Q = P
N:
	R = N >> 31
	S = N ^ R - R
	if 79 < u(S) {
		goto O
	}
	T = S
P:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(T<<1)), 9714976, 2))))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	bf = Fn9264(m, bd+9713392, be)
	a = m.M
	*I(p.Add(a, v(u(b))+100)) = bf
	*I(p.Add(a, v(u(b))+96)) = b + 208
	Fn55676(m, 2, 197642, b+96)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
F:
	D = 1
	goto G
d:
	Fn9058(m, f)
	a = m.M
	goto f
M:
	if o&127 != 0 {
		goto Q
	}
	*I(p.Add(a, v(u(b))+112)) = h + 1
	*I(p.Add(a, v(u(b))+124)) = d
	bh = 0
	bi = *I(p.Add(a, k[72]))
	*I(p.Add(a, v(u(b))+116)) = bi
	*I(p.Add(a, v(u(b))+120)) = o + 1
	Fn55676(m, bh, 44795, b+112)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
Q:
	V = o + 1
	if d != V {
		o = V
		w = w + 8
		goto K
	}
	goto d
O:
	T = 0
	goto P
l:
	bs = Fn9216(m, b+4224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto g
	}
	bu = m.G4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if x != 44 {
		goto R
	}
	goto g
n:
	ad = 0
	goto o
R:
	ae = *I(p.Add(a, k[73]))
	if ae != 0 {
		ag = ae
		goto S
	}
	af = 17643464
	*I(p.Add(a, k[73])) = af
	ag = af
S:
	ah = x >> 31
	ai = x ^ ah - ah
	if 79 < u(ai) {
		goto T
	}
	aj = ai
U:
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj<<1)), 9714976, 2))))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	bx = Fn9264(m, bv+9713392, bw)
	a = m.M
	*I(p.Add(a, v(u(b))+52)) = bx
	*I(p.Add(a, v(u(b))+48)) = b + 4224
	Fn55676(m, 2, 197766, b+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
T:
	aj = 0
	goto U
z:
	Fn59099(m, b+176)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = b + 176
	Fn55676(m, 1, 177785, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
B:
	aq = 0
	goto C
y:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ax = 0
	goto w
q:
	aE = 0
	goto r
}
func Fn56314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, c, F, at, au, av, aw, G, ax, ay, az, aA, aB, aC, d, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, r, aM, aN, aO, aP, aQ, aR, H i
	var aS, h, aT, aU, aV, K, aW, aX, aY, aZ, a0, a1, y, a2, a3, a4 i
	var a5, a6, a7, L, a8, a9, z, ba, N, O, e, P, A, bb, bc, bd i
	var be, bf, bg, Q, bh, l, bi, bj, bk, R, bl, bm, bn, bo, T, s i
	var bp, W, X, bq, br, n, Y, Z, aa, bs, ab, bt, ac, bu, bv, bw i
	var bx, t, by, bz, bA, bB, bC, bD, bE, ad, bF, bG, C, bH, ae, af i
	var f, ag, D, bI, bJ, bK, bL, bM, bN, ah, bO, o, bP, bQ, bR, bS i
	var bT, bU, bV, bW, ai, w, bX, aj, ak, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, al, cb, cc, cd, am, ce, q, E, cf, cg i
	var an, ch, ci, x, cj, ck, cl, cm, cn, co, cp, ao, g i
	var cq, cr, cs, ct, ap, cu, cv, aq, ar, cw, cx j
	_, _, _, _, _, _ = aG, bp, bX, ce, cn, cx
	as = m.G0
	c = as - 560
	m.G0 = c
	F = l0 + 49
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if at == 0 {
		goto e
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 14853764, 4)))
	aw = Fn9471(m, F, av)
	a = m.M
	if aw == au {
		goto e
	}
	G = 0
	Fn52179(m, 1478, 1303378, G, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = 122
b:
	m.G0 = c + 560
	return g
e:
	ay = i(*B(p.Add(a, v(u(l0))+48)))
	az = Fn56225(m, l0, l3, ay, c+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = 207
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 36, 4)))
	d = m.T0[aC].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	aE = m.G1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+384)), 0, 4)))
	aG = Fn46376(m, aF, d, c+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 132, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		aa = 0
		goto k
	}
	r = 0
	aM = *I(p.Add(a, u(d)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 132, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		y = r
		goto f
	}
	aQ = *I(p.Add(a, u(d)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 192, 4)))
	H = m.T0[aR].(func(*base.Module, i) i)(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto g
	}
	h = Fn11138(m, c+548, 307376)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto g
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	K = m.T0[aV].(func(*base.Module, i, i) i)(m, H, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto l
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a0 {
		y = K
		goto f
	}
	a1 = *I(p.Add(a, u(h)))
	Fn9058(m, a1)
	a = m.M
	y = K
f:
	a2 = *I(p.Add(a, u(d)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 132, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		n = r
		goto c
	}
	a6 = *I(p.Add(a, u(d)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+-148)), 0, 4)))
	L = d + a7
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 112, 4)))
	z = m.T0[a9].(func(*base.Module, i) i)(m, L)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if N == O {
		n = r
		goto c
	}
	e = N
m:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = P + 32
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 200, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, A)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto n
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 276, 4)))
	Q = m.T0[bg].(func(*base.Module, i) i)(m, A)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto h
	}
	l = Fn11138(m, c+548, 124234)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto h
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 40, 4)))
	R = m.T0[bk].(func(*base.Module, i, i) i)(m, Q, l)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto o
	}
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bq {
		n = R
		goto c
	}
	br = *I(p.Add(a, u(l)))
	Fn9058(m, br)
	a = m.M
	n = R
c:
	if n != 0 {
		goto p
	}
	Y = 0
q:
	if y != 0 {
		goto r
	}
	Z = Y
s:
	aa = Z
k:
	bs = i(*B(p.Add(a, v(u(l0))+32)))
	cs = *J(p.Add(a, v(u(l0))+40))
	ct = *J(p.Add(a, v(u(c))+24))
	ab = Fn56226(m, aa, c+32, l3, l1, F, bs, cs, ct)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ab != 0 {
		g = ab
		goto b
	}
	ac = *I(p.Add(a, v(u(l0))+28))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 72, 8)))
	if ap&268435456 == 0 {
		goto t
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 80, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 244, 4)))
	switch bv + -1 {
	case 0, 2:
		g = 0
		goto b
	default:
	}
t:
	if ap&536870912 == 0 {
		goto u
	}
	g = 0
	goto b
a:
	return 0
l:
	aX = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aY {
		goto v
	}
	aZ = *I(p.Add(a, u(h)))
	Fn9058(m, aZ)
	a = m.M
v:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto a
g:
	goto a
n:
	T = e + 4
	s = *I(p.Add(a, v(u(z))+4))
	bp = base.B2i32(e == s)
	if e == s {
		goto w
	}
	W = T
x:
	if e == s {
		goto y
	}
	X = T
z:
	if X != O {
		e = W
		goto m
	}
	n = r
	goto c
o:
	bm = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bn {
		goto A
	}
	bo = *I(p.Add(a, u(l)))
	Fn9058(m, bo)
	a = m.M
A:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
w:
	W = e
	goto x
y:
	X = s
	goto z
p:
	Y = d
	goto q
r:
	Z = d
	goto s
u:
	bw = *I(p.Add(a, u(l2)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 36, 4)))
	t = m.T0[bx].(func(*base.Module, i) i)(m, l2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 132, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, t)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto d
	}
	bD = *I(p.Add(a, u(t)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+-148)), 0, 4)))
	ad = t + bE
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 112, 4)))
	C = m.T0[bG].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if ae == af {
		goto d
	}
	f = ae
B:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = ag + 32
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 200, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, D)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto C
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 276, 4)))
	ah = m.T0[bN].(func(*base.Module, i) i)(m, D)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto i
	}
	o = Fn11138(m, c+548, 124234)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto i
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 40, 4)))
	bS = m.T0[bR].(func(*base.Module, i, i) i)(m, ah, o)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto D
	}
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bY {
		goto E
	}
	bZ = *I(p.Add(a, u(o)))
	Fn9058(m, bZ)
	a = m.M
E:
	if bS == 0 {
		goto d
	}
	b0 = *I(p.Add(a, u(l2)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 36, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 40, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, l3)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn56228(m, b2, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(c))+20)) = 8915
	*I(p.Add(a, v(u(c))+16)) = 508076
	cv = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = cv
	b9 = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, b9, c+8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	al = Fn56231(m, c+32)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = al
	cc = 0
	cd = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if cd&16 == cc {
		goto j
	}
	am = 0
	ce = 18427480
	aq = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, am, i(18427480), 8)))))
	ar = aq + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, am, i(18427480), 8))), v(ar))
	cw = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if aq < cw {
		goto j
	}
	*J(p.Add(a, k[75])) = ar
j:
	cx = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, al, i(336), 8))), base.Ui64(j(1))))
	q = *I(p.Add(a, v(u(l0))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	if E&2097152 == 0 {
		goto F
	}
	if E&1048576 != 0 {
		an = E
		goto G
	}
	Fn53923(m, q)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *I(p.Add(a, v(u(q))+60))
	an = cg
G:
	ch = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 413, 1))) = b(ch)
	*I(p.Add(a, v(u(q))+60)) = an & -2097153
F:
	ci = 0
	x = *I(p.Add(a, k[76]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), u(ci))
	cj = base.AtomicLoad32_8u(m, x, i(28))
	if cj != 1 {
		goto H
	}
	ck = 0
	base.AtomicStore32_8(m, x, i(28), ck)
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Fn57688(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = 0
	co = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = co + 1
H:
	cp = *I(p.Add(a, v(u(l0))+24))
	if cp != 0 {
		goto I
	}
	ao = 31
J:
	g = ao
	goto b
C:
	ai = f + 4
	w = *I(p.Add(a, v(u(C))+4))
	bX = base.B2i32(f == w)
	if f == w {
		goto K
	}
	aj = ai
L:
	if f == w {
		goto M
	}
	ak = ai
N:
	if ak != af {
		f = aj
		goto B
	}
	goto d
D:
	bU = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bV {
		goto O
	}
	bW = *I(p.Add(a, u(o)))
	Fn9058(m, bW)
	a = m.M
O:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
i:
	goto a
K:
	aj = f
	goto L
M:
	ak = w
	goto N
I:
	ao = 0
	goto J
}
func Fn57171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, au, c, N, O, av, aw, P, ax, Q, R, ay, az, aA, aB, f i
	var aC, aD, aE, aF, A, aG, aH, d, D, o, S, T, aI, aJ, aK, W i
	var X, aL, aM, aN, q, Y, aO, aP, aQ, Z, aR, aS, aT, aa, aU, aV i
	var aW, ab, ac, aX, r, aY, E, ad, aZ, a0, z, a1, a2, a3, ae, a4 i
	var a5, a6, a7, a8, a9, ba, bb, F, bc, af, ag, bd, s, be, e, G i
	var t, ah, ai, bf, bg, bh, aj, ak, bi, bj, bk, al, am, bl, bm, bn i
	var bo, bp, bq, an, ao, br, w, bs, bt, bu, bv, bw, bx, by, bz, ap i
	var bA, aq, ar, bB, x, bC, bD, bE, bF, C, bG, bH i
	var y, K, as, at, bI, L, bJ, bK, g, bL, l, bM j
	_, _, _, _, _, _, _, _, _ = av, ay, aE, aI, aL, bf, bi, bE, bG
	n = 0
	y = 0
	au = m.G0
	c = au - 1312
	m.G0 = c
	N = c + 184
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = n
	O = c + 196
	*I(p.Add(a, u(N))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 716, 4))) = n
	*J(p.Add(a, v(u(c))+708)) = y
	*I(p.Add(a, v(u(c))+180)) = O
	av = 188
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4)))))
	P = 1
	ax = aw + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(188), 4))), u(ax))
	Q = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = n
	R = c + 740
	*I(p.Add(a, u(Q))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = n
	*J(p.Add(a, v(u(c))+1252)) = y
	*I(p.Add(a, v(u(c))+724)) = R
	ay = 732
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4)))))
	aA = az + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(732), 4))), u(aA))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 4))) = n
	*B(p.Add(a, v(u(c))+1266)) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1280, 4))) = n
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 100, 4)))
	base.MemoryFill(m, c+16, i(0), i(63))
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = K
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 1))) = b(aC)
	*J(p.Add(a, v(u(c))+80)) = K
	*J(p.Add(a, v(u(c))+100)) = K
	aD = 1
	*B(p.Add(a, v(u(c))+96)) = b(aD)
	base.MemoryFill(m, c+112, i(0), i(60))
	aE = 0
	as = *J(p.Add(a, base.MemoryEA(m, 0, 18411656, 8)))
	*J(p.Add(a, k[77])) = as + 1
	if as&63 != 0 {
		goto b
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if aF != 0 {
		goto b
	}
	A = *I(p.Add(a, k[78]))
	at = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(64), 8)))))
	if -1 < at {
		L = at
		goto e
	}
	bI = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(72), 8)))))
	L = bI
e:
	bJ = base.I64_div_u_s(L, j(496))
	bK = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(2752), 8)))))
	if v(L+bJ<<4+12) <= v(bK) {
		goto b
	}
	Fn57126(m, A)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	Fn57163(m, l0, l1, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = c + 176
	D = 1
	o = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	S = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(D)
	*I(p.Add(a, v(u(d))+1084)) = o
	*J(p.Add(a, v(u(d))+1076)) = g
	T = c + 740
	*I(p.Add(a, v(u(d))+548)) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = o
	*I(p.Add(a, u(S))) = T
	aI = 556
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aK = aJ + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aK))
	*J(p.Add(a, u(d))) = g
	W = c + 184
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = o
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = o
	X = c + 196
	*I(p.Add(a, v(u(d))+4)) = X
	*I(p.Add(a, u(W))) = X
	aL = 12
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aN = aM + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aN))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(o)
	*B(p.Add(a, v(u(d))+1090)) = b(o)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	q = 0
	*I(p.Add(a, v(u(c))+156)) = q
	*B(p.Add(a, v(u(c))+108)) = b(q)
	*I(p.Add(a, v(u(c))+112)) = q
	*J(p.Add(a, v(u(c))+164)) = 0
	*I(p.Add(a, v(u(c))+92)) = q
	*I(p.Add(a, v(u(c))+148)) = 4
	*I(p.Add(a, v(u(c))+124)) = q
	*J(p.Add(a, v(u(c))+100)) = 141733920768
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 49, 1))))
	if aP&128 == q {
		goto f
	}
	Fn54359(m, f, 0, Y, 4, c+16, 512443, 760, c+176, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(c))+144)) = 3
	aS = 0
	*I(p.Add(a, v(u(c))+152)) = aS
	aT = *I(p.Add(a, k[79]))
	aa = *I(p.Add(a, v(u(c))+24))
	switch (aT+-1)&aa + -99 {
	case 0, 2:
		goto h
	default:
	}
	aU = *I(p.Add(a, v(u(c))+64))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if u(i(u(aV)>>13)&1023) <= u(aU) {
		goto i
	}
h:
	aW = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, aW)
	a = m.M
	ab = 0
	*I(p.Add(a, v(u(c))+156)) = ab
	ac = *I(p.Add(a, v(u(c))+92))
	if ac == ab {
		goto j
	}
	Fn54401(m, ac, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = 0
j:
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+32)) = r
	*I(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+108)) = b(r)
	*I(p.Add(a, v(u(c))+152)) = r
	*I(p.Add(a, v(u(c))+144)) = r
	*I(p.Add(a, v(u(c))+104)) = 8
	Fn57561(m, c+176)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	C = 10
c:
	bG = Fn53157(m, c+176)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto d
	}
	m.G0 = c + 1312
	return C
a:
	bD = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = Fn53157(m, c+176)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
d:
	return 0
f:
	Z = 0
	Fn54348(m, f, Z, Y, 4, 65569, c+16, Z, 512443, 760, c+176)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto g
i:
	*I(p.Add(a, v(u(c))+12)) = 772
	*I(p.Add(a, v(u(c))+8)) = 512443
	bL = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = bL
	E = l0 + 16
	ad = Fn59087(m, aa, f, 0, -1, c, E)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(c))+24))
	z = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a2 = Fn58296(m, 1, f, a0, ad, z, z, z, z, z, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(c))+24))
	a4 = *I(p.Add(a, u(l0)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 48, 4)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+a5&1+-6)), 0, 1))))
	if a6&32 != 0 {
		F = 10
		goto k
	}
	a7 = *I(p.Add(a, v(u(c))+32))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a9 = *I(p.Add(a, v(u(l0))+4))
	ba = Fn54384(m, 2, a7, ae, f, ad, a8, a9, c+176)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	F = ba
k:
	bc = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, bc)
	a = m.M
	af = 0
	*I(p.Add(a, v(u(c))+156)) = af
	ag = *I(p.Add(a, v(u(c))+92))
	if ag == af {
		goto l
	}
	Fn54401(m, ag, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = 0
l:
	s = 0
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, v(u(c))+32)) = s
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+108)) = b(s)
	*I(p.Add(a, v(u(c))+152)) = s
	*I(p.Add(a, v(u(c))+144)) = s
	*I(p.Add(a, v(u(c))+104)) = 8
	Fn57561(m, c+176)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if F != 10 {
		C = F
		goto c
	}
	e = c + 176
	G = 1
	t = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = l
	ah = c + 728
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(G)
	*I(p.Add(a, v(u(e))+1084)) = t
	*J(p.Add(a, v(u(e))+1076)) = l
	ai = c + 740
	*I(p.Add(a, v(u(e))+548)) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(c+736)), 0, 4))) = t
	*I(p.Add(a, u(ah))) = ai
	bf = 556
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	bh = bg + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(bh))
	*J(p.Add(a, u(e))) = l
	aj = c + 184
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = l
	*I(p.Add(a, v(u(e))+540)) = t
	*J(p.Add(a, v(u(e))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 4))) = t
	ak = c + 196
	*I(p.Add(a, v(u(e))+4)) = ak
	*I(p.Add(a, u(aj))) = ak
	bi = 12
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	bk = bj + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(bk))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = l
	*H(p.Add(a, v(u(e))+1088)) = h(t)
	*B(p.Add(a, v(u(e))+1090)) = b(t)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 348, 4)))
	bl = *I(p.Add(a, u(E)))
	bm = Fn58294(m, a2, al, am, bl, al)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn58305(m, am, bm, 4098, c+16, c+176)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 1 {
		goto m
	}
	bq = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, bq)
	a = m.M
	an = 0
	*I(p.Add(a, v(u(c))+156)) = an
	ao = *I(p.Add(a, v(u(c))+92))
	if ao == an {
		goto n
	}
	Fn54401(m, ao, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = 0
n:
	w = 0
	*I(p.Add(a, v(u(c))+112)) = w
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+24)) = w
	*B(p.Add(a, v(u(c))+108)) = b(w)
	*I(p.Add(a, v(u(c))+152)) = w
	*I(p.Add(a, v(u(c))+144)) = w
	*I(p.Add(a, v(u(c))+104)) = 8
	Fn57561(m, c+176)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	C = 39
	goto c
m:
	bt = *I(p.Add(a, v(u(c))+24))
	bu = *I(p.Add(a, u(l0)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 48, 4)))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt+bv&1+-6)), 0, 1))))
	if bw&32 != 0 {
		ap = 10
		goto o
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	by = Fn54386(m, 2, c+16, 1, bx, c+176)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ap = by
o:
	bA = *I(p.Add(a, v(u(c))+156))
	Fn9058(m, bA)
	a = m.M
	aq = 0
	*I(p.Add(a, v(u(c))+156)) = aq
	ar = *I(p.Add(a, v(u(c))+92))
	if ar == aq {
		goto p
	}
	Fn54401(m, ar, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = 0
p:
	x = 0
	*I(p.Add(a, v(u(c))+112)) = x
	*I(p.Add(a, v(u(c))+32)) = x
	*I(p.Add(a, v(u(c))+24)) = x
	*B(p.Add(a, v(u(c))+108)) = b(x)
	*I(p.Add(a, v(u(c))+152)) = x
	*I(p.Add(a, v(u(c))+144)) = x
	*I(p.Add(a, v(u(c))+104)) = 8
	Fn57561(m, c+176)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	C = ap
	goto c
}
func Fn57529(m *base.Module, l0 int32) {
	a := m.M
	var ap, b, f, aq, K, ar, as, L, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var c, N, g, aR, aS, aT, aU, aV, aW, O, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, h, a7, a8, a9, P, t, Q, ba, R, bb, T, bc i
	var bd, l, n, be, w, W, o, X, bf, Y, e, Z, bg, x, aa, bh i
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, ab, bE, bF, bG i
	var bH, bI, y, z, A, bJ, bK, bL, bM, bN, q, r, s, B, ac, ad j
	var C, bO, bP, bQ, ae, E, af, ag, ah, F, ai, aj, bR, ak, al, bS j
	var bT, G, bU, bV, am, an, H, ao, bW j
	var bX d
	_, _, _, _, _, _, _, _, _, _, _, _ = az, aH, aL, aO, aP, a4, a7, a8, ba, bb, bc, bC
	ap = m.G0
	b = ap - 80
	m.G0 = b
	if l0 == 0 {
		goto i
	}
	bH = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 2647
	*I(p.Add(a, v(u(b))+60)) = 514185
	bI = *J(p.Add(a, v(u(b))+60))
	*J(p.Add(a, v(u(b))+32)) = bI
	f = l0 + 1472
	Fn52839(m, f, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1536, 4)))
	y = bH
	z = 0
j:
	A = y + 1
	ar = base.AtomicLoad32_8u(m, l0, i(2560))
	if ar != 1 {
		goto d
	}
	as = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18514420, 4)))
	if L == as {
		goto k
	}
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4)))))
	if at&-2 == 2 {
		goto d
	}
k:
	bJ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(A) <= v(bJ) {
		goto d
	}
	bK = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if y != bK {
		goto l
	}
	au = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1472), 4))), u(au))
	av = base.AtomicLoad32_8u(m, l0, i(1500))
	if av != 1 {
		goto m
	}
	aw = 0
	base.AtomicStore32_8(m, l0, i(1500), aw)
	ax = *I(p.Add(a, v(u(l0))+1476))
	Fn57688(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = aA + 1
m:
	m.G0 = b + 80
	return
i:
	Fn58989(m, 205644, 514185, 2642)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	am = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	an = (am + 511) & -512
	if v(an) < v(q) {
		goto n
	}
	H = q
o:
	bs = *I(p.Add(a, v(u(l0))+644))
	Fn57520(m, 26176)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, v(u(l0))+640))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu+(bs+-1)&base.I32_wrap_i64(j(v(H+-1)>>9))<<2)), 0, 4)))
	Fn57688(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ao = H + 512
	if v(ao) <= v(an) {
		H = ao
		goto o
	}
n:
	if z&1023 != 0 {
		goto p
	}
	bx = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1472), 4))), u(bx))
	by = base.AtomicLoad32_8u(m, l0, i(1500))
	if by != 1 {
		goto q
	}
	bz = 0
	base.AtomicStore32_8(m, l0, i(1500), bz)
	bA = *I(p.Add(a, v(u(l0))+1476))
	Fn57688(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 0
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = bD + 1
q:
	ab = Fn9143(m)
	a = m.M
	if ab != 0 {
		goto r
	}
s:
	*I(p.Add(a, v(u(b))+48)) = 2746
	*I(p.Add(a, v(u(b))+44)) = 514185
	bW = *J(p.Add(a, v(u(b))+44))
	*J(p.Add(a, v(u(b))+8)) = bW
	Fn52839(m, f, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
p:
	y = am
	z = z + 1
	goto j
f:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < bp {
		goto e
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	br = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, bq, br&2147483647)
	a = m.M
	goto e
l:
	Fn58989(m, 1077436, 514185, 2657)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = base.AtomicLoad32_8u(m, l0, i(320))
	if aB != 1 {
		q = A
		goto t
	}
	aC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1472), 4))), u(aC))
	aD = base.AtomicLoad32_8u(m, l0, i(1500))
	if aD != 1 {
		goto u
	}
	aE = 0
	base.AtomicStore32_8(m, l0, i(1500), aE)
	aF = *I(p.Add(a, v(u(l0))+1476))
	Fn57688(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = aI + 1
u:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2568), 8))), v(A))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2564, 4)))
	Fn57679(m, aJ, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 2568
	bL = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2568), 8)))))
	bM = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2568), 8))), v(bM))
	*I(p.Add(a, v(u(b))+56)) = 2678
	*I(p.Add(a, v(u(b))+52)) = 514185
	bN = *J(p.Add(a, v(u(b))+52))
	*J(p.Add(a, v(u(b))+24)) = bN
	Fn52839(m, f, b+24)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = bL + 1
t:
	Fn57519(m, 320933)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(768), 8)))))
	s = 1000
	aO = base.B2i32(r < s)
	if r < s {
		goto v
	}
	B = s
w:
	if r < s {
		goto x
	}
	ac = B
y:
	aP = 0
	bX = *D(p.Add(a, base.MemoryEA(m, 0, 18469280, 8)))
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18469316, 4)))
	if base.F64_lt(bX, base.F64_convert_i32_u(aQ)) != 0 {
		goto z
	}
	ad = ac
A:
	c = 4
	N = 0
	C = ad
	g = 0
B:
	bO = Fn57690(m, K)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn57518(m, 90755)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if N&1 == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = 2688
	*I(p.Add(a, v(u(b))+68)) = 514185
	bP = *J(p.Add(a, v(u(b))+68))
	*J(p.Add(a, v(u(b))+16)) = bP
	Fn52839(m, f, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
C:
	Fn57519(m, 320933)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bQ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(q) <= v(bQ) {
		goto c
	}
	aV = base.AtomicLoad32_8u(m, l0, i(2560))
	if aV != 1 {
		goto D
	}
	aW = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18514420, 4)))
	if O == aW {
		goto c
	}
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4)))))
	if aX&-2 != 2 {
		goto c
	}
D:
	aY = base.AtomicLoad32_8u(m, l0, i(320))
	if aY != 0 {
		goto c
	}
	aZ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1472), 4))), u(aZ))
	a0 = base.AtomicLoad32_8u(m, l0, i(1500))
	if a0 != 1 {
		goto E
	}
	a1 = 0
	base.AtomicStore32_8(m, l0, i(1500), a1)
	a2 = *I(p.Add(a, v(u(l0))+1476))
	Fn57688(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = a5 + 1
E:
	Fn57515(m, 87792)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ae = 1
	if ae < C {
		goto F
	}
	E = ae
G:
	af = E << 1
	ag = 100000
	if v(af) < v(ag) {
		goto H
	}
	ah = ag
I:
	h = g + 1
	a7 = base.B2i32(h == c)
	if h == c {
		goto J
	}
	F = E
K:
	a8 = Fn57683(m, K, F, bO)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if h == c {
		goto L
	}
	P = c
M:
	c = P
	N = 1
	C = F
	g = h
	goto B
v:
	B = r
	goto w
x:
	ac = 10
	goto y
z:
	ad = B
	goto A
N:
	t = *I(p.Add(a, k[80]))
	if g != 0 {
		goto O
	}
	if t&134217728 == 0 {
		goto b
	}
	Q = 0
	ba = 18448120
	ai = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18448120), 8)))))
	aj = ai + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18448120), 8))), v(aj))
	bR = *J(p.Add(a, k[81]))
	if ai < bR {
		goto b
	}
	*J(p.Add(a, k[81])) = aj
b:
	bd = 0
	l = *I(p.Add(a, k[82]))
	if l == bd {
		goto e
	}
	n = Fn9646(m, b+68, 260645)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	w = l + 100
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 4, 4)))
	if W == 0 {
		goto g
	}
	o = W
	X = w
P:
	bf = Fn15126(m, o+16, n)
	a = m.M
	Y = base.I32_extend8_s(bf)
	if Y < 0 {
		goto Q
	}
	e = o
R:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(Y)>>29)&4)), 0, 4)))
	if Z != 0 {
		o = Z
		X = e
		goto P
	}
	if e == w {
		goto g
	}
	bg = Fn15126(m, n, e+16)
	a = m.M
	if -1 < base.I32_extend8_s(bg) {
		x = e
		goto S
	}
g:
	x = w
S:
	if x == l+100 {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	m.T0[bi].(func(*base.Module, i))(m, aa)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto T
	}
	goto f
c:
	goto N
F:
	E = C
	goto G
H:
	ah = af
	goto I
J:
	F = ah
	goto K
L:
	P = c + 4
	goto M
O:
	if t&268435456 == 0 {
		goto h
	}
	R = 0
	bb = 18448216
	ak = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, R, i(18448216), 8)))))
	al = ak + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, R, i(18448216), 8))), v(al))
	bS = *J(p.Add(a, k[83]))
	if ak < bS {
		goto h
	}
	*J(p.Add(a, k[83])) = al
h:
	if t&536870912 == 0 {
		goto b
	}
	T = 0
	bc = 18448312
	bT = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, T, i(18448312), 8)))))
	G = bT + base.I64_extend_i32_u(g)
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, T, i(18448312), 8))), v(G))
	bU = *J(p.Add(a, k[84]))
	if G <= bU {
		goto b
	}
	*J(p.Add(a, k[84])) = G
	goto b
T:
	bk = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < bl {
		goto U
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bn = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
Q:
	e = X
	goto R
r:
	bE = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bE+28)), 0, 4))) = ab
	goto s
}
func Fn58595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, o, ao, A, ap, aq, C, ar, as, at, D, b, au, y, E, av i
	var F, G, H, K, L, c, N, q, aw, ax, ay, az, d, aA, aB, aC i
	var O, e, P, r, Q, R, f, S, s, aD, aE, aF, T, g, aG, z i
	var V, aH, W, X, Y, Z, aa, h, ab, t, aI, aJ, aK, aL, ac, k i
	var aM, ad, ae, af, ag, ah, ai, l, aj, w, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, ak, aX, aY, aZ, a0, n, a1, a2, a3, a4, a5, a6 i
	var a7, al i
	var x, am, a8, a9 j
	_, _, _, _, _, _, _, _, _, _, _ = aw, ax, aB, aC, aI, aJ, aN, aO, a2, a4, a6
	an = m.G0
	o = an - 160
	m.G0 = o
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if base.I32_wrap_i64(x)&1 == 0 {
		goto m
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if am == x {
		goto n
	}
	if am == x+1 {
		goto o
	}
	*J(p.Add(a, v(u(l1))+40)) = x
	ao = i(*B(p.Add(a, v(u(l1))+20)))
	if ao != 1 {
		goto a
	}
	A = *I(p.Add(a, v(u(l1))+4))
	switch A + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
	}
	if A == 18 {
		goto u
	}
	Fn58989(m, 0, 507439, 658)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = o + 160
	return al
c:
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	Fn58597(m, aZ, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a9 = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(l1))+40)) = a9 + 1
	if l2 != 0 {
		al = 1
		goto l
	}
	n = Fn52838(m, o, 1, 12982)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 156, 4))) = 678
	*I(p.Add(a, v(u(n))+152)) = 507439
	*I(p.Add(a, u(n))) = 11200404
	a2 = Fn9639(m, n+4, 1507327, 59)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto v
	}
	a6 = Fn59017(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	a8 = *J(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, v(u(l1))+40)) = a8 + 1
	al = 0
	goto l
u:
	aV = *I(p.Add(a, u(l1)))
	aW = 0
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aV, i(0), 4)))))
	if ak == aW {
		goto a
	}
	aX = Fn58596(m, l0, ak, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX != 0 {
		goto c
	}
	goto a
o:
	Fn58989(m, 1077192, 507439, 668)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 297322, 507439, 666)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1076550, 507439, 664)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = 0
	k = *I(p.Add(a, u(l1)))
	aM = base.AtomicLoad32_8u(m, k, i(5))
	if aM != 1 {
		ag = ac
		ah = ac
		goto w
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(16), 4)))))
	ae = base.AtomicLoad32_8u(m, k, i(5))
	if ae != 0 {
		goto x
	}
	af = 0
y:
	ag = af
	ah = ae & base.B2i32(ad != 0)
w:
	ai = 268435456
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	if l <= ai {
		goto z
	}
	w = 536870912
d:
	if w-l != 1 {
		goto e
	}
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(20), 4)))))
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
e:
	if ah == 0 {
		goto a
	}
	aP = Fn58596(m, l0, ag, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		goto a
	}
	goto c
q:
	aF = *I(p.Add(a, v(u(l1))+16))
	T = 0
	g = *I(p.Add(a, u(l1)))
	aG = base.AtomicLoad32_8u(m, g, i(5))
	if aG != 1 {
		Y = T
		Z = T
		goto A
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(16), 4)))))
	V = 0
	aH = base.AtomicLoad32_8u(m, g, i(5))
	W = aH & base.B2i32(z != V) & base.B2i32(aF != z)
	if W != 0 {
		goto B
	}
	X = V
C:
	Y = X
	Z = W
A:
	aa = 268435456
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if h <= aa {
		goto D
	}
	t = 536870912
f:
	if t-h != 1 {
		goto g
	}
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(20), 4)))))
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
g:
	if Z == 0 {
		goto a
	}
	aK = Fn58596(m, l0, Y, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto c
	}
	goto a
r:
	d = *I(p.Add(a, u(l1)))
	aA = base.AtomicLoad32_8u(m, d, i(5))
	if aA != 1 {
		goto E
	}
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(16), 4)))))
	aC = base.AtomicLoad32_8u(m, d, i(5))
E:
	O = 268435456
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if e <= O {
		goto F
	}
	r = 536870912
h:
	if r-e != 1 {
		goto a
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4)))))
	R = 268435456
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if f <= R {
		goto G
	}
	s = 536870912
i:
	if s-f != 1 {
		goto a
	}
	if Q == 0 {
		goto a
	}
	aD = Fn58596(m, l0, Q, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		goto a
	}
	goto c
t:
	at = *I(p.Add(a, v(u(l1))+16))
	D = 0
	b = *I(p.Add(a, u(l1)))
	au = base.AtomicLoad32_8u(m, b, i(5))
	if au != 1 {
		H = D
		K = D
		goto H
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(16), 4)))))
	E = 0
	av = base.AtomicLoad32_8u(m, b, i(5))
	F = av & base.B2i32(y != E) & base.B2i32(at != y)
	if F != 0 {
		goto I
	}
	G = E
J:
	H = G
	K = F
H:
	L = 268435456
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if c <= L {
		goto K
	}
	q = 536870912
j:
	if q-c != 1 {
		goto k
	}
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4)))))
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
k:
	if K == 0 {
		goto a
	}
	ay = Fn58596(m, l0, H, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto a
	}
	goto c
p:
	ap = *I(p.Add(a, u(l1)))
	aq = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ap, i(0), 4)))))
	if C == aq {
		goto a
	}
	ar = Fn58596(m, l0, C, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		goto a
	}
	goto c
b:
	return 0
I:
	G = y
	goto J
K:
	if 0 < c {
		q = L
		goto j
	}
	if c == 0 {
		goto k
	}
	N = -268435456
	if !(u(c) <= u(N)) {
		q = 0
		goto j
	}
	if u(c) < 3758096385 {
		goto k
	}
	q = N
	goto j
F:
	if 0 < e {
		r = O
		goto h
	}
	if e == 0 {
		goto a
	}
	P = -268435456
	if !(u(e) <= u(P)) {
		r = 0
		goto h
	}
	if u(e) < 3758096385 {
		goto a
	}
	r = P
	goto h
G:
	if 0 < f {
		s = R
		goto i
	}
	if f == 0 {
		goto a
	}
	S = -268435456
	if !(u(f) <= u(S)) {
		s = 0
		goto i
	}
	if u(f) < 3758096385 {
		goto a
	}
	s = S
	goto i
B:
	X = z
	goto C
D:
	if 0 < h {
		t = aa
		goto f
	}
	if h == 0 {
		goto g
	}
	ab = -268435456
	if !(u(h) <= u(ab)) {
		t = 0
		goto f
	}
	if u(h) < 3758096385 {
		goto g
	}
	t = ab
	goto f
x:
	af = ad
	goto y
z:
	if 0 < l {
		w = ai
		goto d
	}
	if l == 0 {
		goto e
	}
	aj = -268435456
	if !(u(l) <= u(aj)) {
		w = 0
		goto d
	}
	if u(l) < 3758096385 {
		goto e
	}
	w = aj
	goto d
v:
	m.ExcPending = 0
	m.G0 = o
	a4 = Fn59017(m, n)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, e, c, d, o, b, q, r, f, g, s, t, w, x, y i
	var z i
	var h, k j
	_ = t
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	e = l + 1
	c = n
	d = 0
b:
	if c == 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+8))
	b = o + d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if l1 == r {
		goto e
	}
d:
	f = -1
	g = e + f
	if g != 0 {
		e = g
		c = c + f
		d = d + 48
		goto b
	}
f:
	return 0
c:
	Fn58989(m, 134276, 507439, 148)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if h != k {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	t = Fn9391(m, 9340547, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 1
g:
	if h == k+1 {
		goto f
	}
	x = Fn58595(m, l0, b, l2+1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
a:
	return 0
}
func Fn59952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, y, z, A, B, C, k, D, l, E, F, G, H, n, o, b i
	var J, K, L, N, q, O, P, Q, R, r, S, d, T, U, V, s i
	var W, X, c, Y, t, e, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, f, g, al, am, an, ao, ap, aq, ar, as, at, h, au, av i
	var aw, w, ax, ay, az, aA, aB, aC, aD, aE, j, aF, aG, aH, aI i
	_, _, _, _, _, _ = U, ab, aj, an, av, aD
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l3 == z {
		goto c
	}
	n = 0
	o = 0
	b = l1
d:
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, l0, b, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = l2 + -1
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, l0, q, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	if L != Q {
		goto e
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	d = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, l0, b, q, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn59952(m, l0, b, l2, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = d - l3
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 52, 4)))
	c = m.T0[X].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if s <= c {
		g = s
		goto f
	}
	t = 0
	e = d
g:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 64, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l0, b, t-c+e, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 60, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, l0, c+-1+af)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = e - c
	if c < t-l3+f {
		e = f
		goto g
	}
	g = f - l3
f:
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 64, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i, i) i)(m, l0, b, l3, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	j = g + ar + -1
b:
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 72, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, l0, o, n, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return aH
c:
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	k = m.T0[C].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = l1 + 1
	if l != l2 {
		n = k
		o = 1
		b = l
		goto d
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 68, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i) i)(m, l0, k, 1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return G
	}
a:
	return 0
e:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	h = m.T0[at].(func(*base.Module, i, i, i, i) i)(m, l0, b, l2, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn59954(m, l0, b, l2, l3, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = h + -1
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if h <= az {
		j = w
		goto b
	}
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 60, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i) i)(m, l0, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = 0
	goto b
}
func Fn59954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, c, aj, ak, al, am, n, o, G, q, r, s, an, ao, j, ap i
	var aq, ar, as, at, au, av, J, t, aw, ax, ay, az, e, f, K, L i
	var N, k, w, x, y, d, aA, aB, aC, aD, aE, aF, g, aG, aH, aI i
	var aJ, aK, O, P, Q, l, z, aL, R, aM, aN, aO, aP, T, aQ, aR i
	var aS, aT, aU, aV, aW, aX, U, aY, V, W, A, C, D, X, Y, aZ i
	var a0, a1, a2, a3, Z, a4, a5, a6, a7, aa, a8, a9, ba, bb, bc, bd i
	var ab, be, ac, ad, ae, E, af, F, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, ag, ah i
	_, _, _ = aQ, a6, bi
	ai = m.G0
	c = ai - 160
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 44, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al < l4 {
		goto b
	}
	e = l4
	f = 0
	K = l1
c:
	L = e + -1
	N = 1
	if N < L {
		goto d
	}
	k = N
e:
	w = l3 + 1
	x = c + 32
	y = 0
	d = K
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = d
	aA = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i) i)(m, l0, d, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 36, 4)))
	g = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, l0, d+1, l3, aC)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if d != g+-1 {
		O = 0
		goto g
	}
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	O = base.B2i32(w == aJ)
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(c+28+y)), 0, 1))) = b(O)
	P = y + 1
	if k != P {
		x = x + 4
		y = P
		d = g
		goto f
	}
	Q = k << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32+Q)), 0, 4))) = g
	l = Q + -4
	z = k + 1
h:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+28+z+-2)), 0, 1))))
	if aL != 0 {
		goto i
	}
	R = c + 32 + l
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(R+4)), 0, 4)))
	aO = Fn59952(m, l0, aM, aN, w)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = aO
i:
	T = z + -1
	if 1 < T {
		l = l + -4
		z = T
		goto h
	}
	aQ = Fn59952(m, l0, g, l2, w)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, u(l0)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 16, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i, i) i)(m, l0, g, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 60, 4)))
	U = m.T0[aX].(func(*base.Module, i, i) i)(m, l0, aU)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if e < 2 {
		ad = U
		goto j
	}
	V = e<<2 + -8
	W = U
	A = c + 32 + V
	C = e + -1
	D = c + V
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+28+C+-1)), 0, 1))))
	if Y == 0 {
		goto l
	}
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 20, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i) i)(m, l0, X)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Z = a1
m:
	a4 = *I(p.Add(a, u(l0)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 68, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i, i) i)(m, l0, Z, Y)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aa = -4
	a8 = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 16, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i, i) i)(m, l0, X, l3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 60, 4)))
	ab = m.T0[bd].(func(*base.Module, i, i) i)(m, l0, ba)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = C + -1
	if 0 < ac {
		W = ab
		A = A + aa
		C = ac
		D = D + aa
		goto k
	}
	ad = ab
j:
	if f < 1 {
		ah = ad
		goto n
	}
	ae = 1
	E = f<<(uint(ae)%32) + (c + 128) + -2
	af = f + ae
	F = f<<2 + (c + 64) + -4
o:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bg = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 76, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, l0, bf)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 60, 4)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, l0, bk)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ag = af + -1
	if 1 < u(ag) {
		E = E + -2
		af = ag
		F = F + -4
		goto o
	}
	ah = bn
n:
	m.G0 = c + 160
	return ah
b:
	n = l1
	o = l4
	G = 0
	q = c + 64
	r = c + 128
p:
	s = base.I32_div_s(o, i(2))
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	j = m.T0[ao].(func(*base.Module, i, i, i, i) i)(m, l0, n, l3, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i) i)(m, l0, j, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(as)
	au = Fn59954(m, l0, n, j, l3, s)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = au
	J = G + 1
	t = o - s
	aw = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 44, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < t {
		n = j
		o = t
		G = J
		q = q + 4
		r = r + 2
		goto p
	}
	e = t
	f = J
	K = j
	goto c
a:
	return 0
d:
	k = L
	goto e
l:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Z = W - a3
	goto m
}
func Fn62079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32) int32 {
	a := m.M
	var q, bK, bL, G, bM, ad, ao, ap, aq, bN, ar, bO, as, E, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, at, b1, au, b2, av, b3 i
	var aw, b4, ax, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, s, H, K i
	var ay, cf, az, ae, cg, aA, ch, aB, aC, ci, cj, ck, aD, cl, cm, t i
	var L, N, aE, cn, aF, af, co, aG, cp, aH, aI, cq, cr, cs, aJ, ct i
	var cu, w, O, P, aK, cv, aL, ag, cw, aM, cx, aN, aO, cy, cz, cA i
	var aP, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP i
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 i
	var c6, c7, c, c8, aQ, c9, da, d, db, aR, x, Q, R, aS, dc, dd i
	var de, ah, df, aT, dg, aU, aV, dh, di, dj, dk, dl, dm, dn, do, dp i
	var e, dq, aW, y, S, T, aX, dr, ds, dt, ai, du, aY, dv, aZ, a0 i
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, f, dF, a1, z, V, W, a2 i
	var dG, a3, aj, dH, a4, dI, a5, a6, dJ, dK, dL, a7, dM, dN, dO, dP i
	var g, dQ, a8, A, X, Y, a9, dR, ba, ak, dS, bb, dT, bc, bd, dU i
	var dV, dW, be, dX, dY, dZ, d0, h, d1, bf, C, Z, aa, bg, d2, bh i
	var al, d3, bi, d4, bj, bk, d5, d6, d7, bl, d8, d9, ea, eb, l, ec i
	var bm, ed, ee, ef, eg, n, eh, bn, ei, bo, ej, ek, o, el, bp, em i
	var bq, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, br, ez, eA i
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ i
	var bs, r, bt, bu, eR, eS, am, eT, eU, ab, bv, bw, eV, eW, eX, F i
	var bx, by, bz, eY i
	var D, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, an, eZ, e0, e1, ac j
	var e2, e3, e4, e5 j
	_, _, _, _, _, _, _, _, _, _ = b0, cm, cu, cC, dn, dC, dN, dY, d9, eA
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l13)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l15)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l16)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l17)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l18)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l19)), 0, 4))) = q
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, 0, 15041312, 1))) = b(bK)
	bL = i(*B(p.Add(a, u(l0))))
	if bL != 1 {
		goto z
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = G
	*I(p.Add(a, v(u(l0))+40)) = G
	D = 0
	*J(p.Add(a, v(u(l0))+32)) = D
	*J(p.Add(a, v(u(l0))+48)) = D
	*J(p.Add(a, v(u(l0))+80)) = D
	*J(p.Add(a, v(u(l0))+128)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 4))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 4))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+136)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = D
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if u(bM) < 2 {
		goto A
	}
	*I(p.Add(a, v(u(l0))+176)) = 1
A:
	bA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 8))) = bA
	ad = 0
	*I(p.Add(a, v(u(l0))+152)) = ad
	*I(p.Add(a, v(u(l0))+160)) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = bA
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 4))) = ad
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if 151 < u(ao) {
		goto B
	}
	ap = *I(p.Add(a, v(u(l0))+216))
	if 400 < u(ap) {
		ar = ap
		goto l
	}
	aq = *I(p.Add(a, v(u(l0))+220))
	if 4001 <= u(aq) {
		as = aq
		goto m
	}
	E = 15041316
n:
	bP = *I(p.Add(a, v(u(l0))+100))
	if -1 < bP {
		goto C
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, v(u(l0))+100)) = bQ
C:
	bR = *I(p.Add(a, v(u(l0))+104))
	if -1 < bR {
		goto D
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(l0))+104)) = bS
D:
	bT = *I(p.Add(a, v(u(l0))+164))
	if -1 < bT {
		goto E
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	*I(p.Add(a, v(u(l0))+164)) = bU
E:
	bV = *I(p.Add(a, v(u(l0))+168))
	if -1 < bV {
		goto F
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	*I(p.Add(a, v(u(l0))+168)) = bW
F:
	bX = *I(p.Add(a, v(u(l0))+172))
	if -1 < bX {
		goto o
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4)))
	*I(p.Add(a, v(u(l0))+172)) = bY
G:
	Fn62137(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 0
	at = 4
	*I(p.Add(a, base.MemoryEA(m, 0, 18701312, 4))) = at
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	au = b1 + at
	*I(p.Add(a, base.MemoryEA(m, 0, 18701316, 4))) = au
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	av = b2 + au
	*I(p.Add(a, base.MemoryEA(m, 0, 18701320, 4))) = av
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	aw = b3 + av
	*I(p.Add(a, base.MemoryEA(m, 0, 18701324, 4))) = aw
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	ax = b4 + aw
	*I(p.Add(a, base.MemoryEA(m, 0, 18701328, 4))) = ax
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4))) = b5 + ax
	Fn61901(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, v(u(l0))+32))
	b8 = *I(p.Add(a, v(u(l0))+36))
	b9 = *I(p.Add(a, v(u(l0))+40))
	ca = Fn61904(m, b7, b8, b9)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto b
	}
	cc = *I(p.Add(a, v(u(l0))+44))
	cd = Fn61906(m, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto b
	}
	s = 18576044
	H = *I(p.Add(a, v(u(l0))+48))
	K = 0
	ay = 1
	base.AtomicStore32_8(m, s, i(4), ay)
	base.AtomicStore32_8(m, s, i(5), ay)
	cf = 16777216
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(8), 4))), u(cf))
	az = 4096
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(140), 4))), u(az))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(144), 4))), u(az))
	*I(p.Add(a, base.MemoryEA(m, 18576044, 0, 4))) = K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(12), 4))), u(K))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(76), 4))), u(K))
	ae = K
H:
	cg = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, 18576192+ae, i(0), 4))), u(cg))
	aA = ae + 4
	if aA != 16384 {
		ae = aA
		goto H
	}
	if H != 0 {
		goto I
	}
	ch = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(140), 4))), u(ch))
c:
	cm = Fn9545(m, 18592580, 0)
	a = m.M
	t = 18592608
	L = *I(p.Add(a, v(u(l0))+52))
	N = 0
	aE = 1
	base.AtomicStore32_8(m, t, i(4), aE)
	base.AtomicStore32_8(m, t, i(5), aE)
	cn = 16777216
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(8), 4))), u(cn))
	aF = 4096
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(140), 4))), u(aF))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(144), 4))), u(aF))
	*I(p.Add(a, base.MemoryEA(m, 18592608, 0, 4))) = N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(12), 4))), u(N))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(76), 4))), u(N))
	af = N
J:
	co = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, 18592756+af, i(0), 4))), u(co))
	aG = af + 4
	if aG != 16384 {
		af = aG
		goto J
	}
	if L != 0 {
		goto K
	}
	cp = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(140), 4))), u(cp))
d:
	cu = Fn9545(m, 18609144, 0)
	a = m.M
	w = 18609172
	O = *I(p.Add(a, v(u(l0))+56))
	P = 0
	aK = 1
	base.AtomicStore32_8(m, w, i(4), aK)
	base.AtomicStore32_8(m, w, i(5), aK)
	cv = 67108864
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(8), 4))), u(cv))
	aL = 8192
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(140), 4))), u(aL))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(144), 4))), u(aL))
	*I(p.Add(a, base.MemoryEA(m, 18609172, 0, 4))) = P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(12), 4))), u(P))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(76), 4))), u(P))
	ag = P
L:
	cw = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, 18609320+ag, i(0), 4))), u(cw))
	aM = ag + 4
	if aM != 32768 {
		ag = aM
		goto L
	}
	if O != 0 {
		goto M
	}
	cx = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(140), 4))), u(cx))
e:
	cC = Fn9545(m, 18642092, 0)
	a = m.M
	cD = *I(p.Add(a, v(u(l0))+60))
	cE = Fn61932(m, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto b
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	cH = Fn61934(m, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto b
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	cK = Fn61936(m, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto b
	}
	cM = *I(p.Add(a, v(u(l0))+96))
	cN = Fn61938(m, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto b
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	cQ = Fn61940(m, cP)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		goto b
	}
	cS = Fn61793(m, l0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto b
	}
	cU = *I(p.Add(a, v(u(l0))+104))
	cV = Fn61752(m, cU)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto b
	}
	cX = *I(p.Add(a, v(u(l0))+136))
	cY = Fn61722(m, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto b
	}
	c0 = *I(p.Add(a, v(u(l0))+148))
	c1 = Fn61731(m, c0)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 0 {
		goto b
	}
	c3 = *I(p.Add(a, v(u(l0))+168))
	c4 = Fn61743(m, c3)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 != 0 {
		goto b
	}
	c6 = i(*B(p.Add(a, k[85])))
	if c6 != 0 {
		goto p
	}
	c7 = *I(p.Add(a, v(u(l0))+84))
	if c7 == 0 {
		goto p
	}
	c = 0
	c8 = 18695284
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695284), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695288), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695292), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695296), 4))), u(c))
	*I(p.Add(a, k[86])) = 64
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695316), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695320), 4))), u(c))
	*I(p.Add(a, k[87])) = c8
	*I(p.Add(a, k[88])) = 8650
	*I(p.Add(a, k[89])) = 8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695324), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695332), 4))), u(c))
	bB = 0
	*J(p.Add(a, k[90])) = bB
	*I(p.Add(a, k[91])) = 20
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695264), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695268), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695272), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695276), 4))), u(c))
	*I(p.Add(a, k[92])) = 4
	aQ = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695376), 4))), u(aQ))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18695380), 4))), u(c))
	*J(p.Add(a, k[93])) = bB
	*J(p.Add(a, k[94])) = 4294967300
	*I(p.Add(a, k[95])) = 25671
	*I(p.Add(a, k[96])) = 25672
	*I(p.Add(a, k[97])) = 25673
	*B(p.Add(a, k[85])) = b(aQ)
	*I(p.Add(a, k[98])) = c
	*I(p.Add(a, k[99])) = c
p:
	c9 = i(*B(p.Add(a, k[100])))
	if c9 != 0 {
		goto q
	}
	da = *I(p.Add(a, v(u(l0))+48))
	if da == 0 {
		goto q
	}
	d = 0
	db = 18701204
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701204), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701208), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701212), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701216), 4))), u(d))
	*I(p.Add(a, k[101])) = 64
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701236), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701240), 4))), u(d))
	*I(p.Add(a, k[102])) = db
	*I(p.Add(a, k[103])) = 8650
	*I(p.Add(a, k[104])) = 8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701244), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701252), 4))), u(d))
	bC = 0
	*J(p.Add(a, k[105])) = bC
	*I(p.Add(a, k[106])) = 20
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701184), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701188), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701192), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701196), 4))), u(d))
	*I(p.Add(a, k[107])) = 4
	aR = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701296), 4))), u(aR))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18701300), 4))), u(d))
	*J(p.Add(a, k[108])) = bC
	*J(p.Add(a, k[109])) = 4294967300
	*I(p.Add(a, k[110])) = 25676
	*I(p.Add(a, k[111])) = 25677
	*I(p.Add(a, k[112])) = 25678
	*B(p.Add(a, k[100])) = b(aR)
	*I(p.Add(a, k[113])) = d
	*I(p.Add(a, k[114])) = d
q:
	x = 18528096
	Q = *I(p.Add(a, v(u(l0))+108))
	R = 0
	aS = 1
	base.AtomicStore32_8(m, x, i(4), aS)
	base.AtomicStore32_8(m, x, i(5), aS)
	dc = 131072
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(8), 4))), u(dc))
	dd = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(140), 4))), u(dd))
	de = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(144), 4))), u(de))
	*I(p.Add(a, base.MemoryEA(m, 18528096, 0, 4))) = R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(12), 4))), u(R))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(76), 4))), u(R))
	ah = R
N:
	df = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, 18528244+ah, i(0), 4))), u(df))
	aT = ah + 4
	if aT != 4096 {
		ah = aT
		goto N
	}
	if Q != 0 {
		goto O
	}
	dg = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(140), 4))), u(dg))
f:
	dn = Fn9545(m, 18532344, 0)
	a = m.M
	do = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711120, 1))))
	if do != 0 {
		goto r
	}
	dp = *I(p.Add(a, v(u(l0))+108))
	if dp == 0 {
		goto r
	}
	e = 0
	dq = 18711016
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711016), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711020), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711024), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711028), 4))), u(e))
	*I(p.Add(a, k[115])) = 64
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711048), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711052), 4))), u(e))
	*I(p.Add(a, k[116])) = dq
	*I(p.Add(a, k[117])) = 8650
	*I(p.Add(a, k[118])) = 8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711056), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711064), 4))), u(e))
	bD = 0
	*J(p.Add(a, k[119])) = bD
	*I(p.Add(a, k[120])) = 20
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18710996), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711000), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711004), 4))), u(e))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711008), 4))), u(e))
	*I(p.Add(a, k[121])) = 4
	aW = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711108), 4))), u(aW))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18711112), 4))), u(e))
	*J(p.Add(a, k[122])) = bD
	*J(p.Add(a, k[123])) = 4294967300
	*I(p.Add(a, k[124])) = 25772
	*I(p.Add(a, k[125])) = 25773
	*I(p.Add(a, k[126])) = 25774
	*B(p.Add(a, k[127])) = b(aW)
	*I(p.Add(a, k[128])) = e
	*I(p.Add(a, k[129])) = e
r:
	y = 18532376
	S = *I(p.Add(a, v(u(l0))+112))
	T = 0
	aX = 1
	base.AtomicStore32_8(m, y, i(4), aX)
	base.AtomicStore32_8(m, y, i(5), aX)
	dr = 131072
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(8), 4))), u(dr))
	ds = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(140), 4))), u(ds))
	dt = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(144), 4))), u(dt))
	*I(p.Add(a, base.MemoryEA(m, 18532376, 0, 4))) = T
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(12), 4))), u(T))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(76), 4))), u(T))
	ai = T
P:
	du = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, 18532524+ai, i(0), 4))), u(du))
	aY = ai + 4
	if aY != 4096 {
		ai = aY
		goto P
	}
	if S != 0 {
		goto Q
	}
	dv = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(140), 4))), u(dv))
g:
	dC = Fn9545(m, 18536624, 0)
	a = m.M
	dD = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711252, 1))))
	if dD != 0 {
		goto s
	}
	dE = *I(p.Add(a, v(u(l0))+112))
	if dE == 0 {
		goto s
	}
	f = 0
	dF = 18711148
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711148), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711152), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711156), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711160), 4))), u(f))
	*I(p.Add(a, k[130])) = 64
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711180), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711184), 4))), u(f))
	*I(p.Add(a, k[131])) = dF
	*I(p.Add(a, k[132])) = 8650
	*I(p.Add(a, k[133])) = 8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711188), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711196), 4))), u(f))
	bE = 0
	*J(p.Add(a, k[134])) = bE
	*I(p.Add(a, k[135])) = 20
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711128), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711132), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711136), 4))), u(f))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711140), 4))), u(f))
	*I(p.Add(a, k[136])) = 4
	a1 = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711240), 4))), u(a1))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18711244), 4))), u(f))
	*J(p.Add(a, k[137])) = bE
	*J(p.Add(a, k[138])) = 4294967300
	*I(p.Add(a, k[139])) = 25778
	*I(p.Add(a, k[140])) = 25779
	*I(p.Add(a, k[141])) = 25780
	*B(p.Add(a, k[142])) = b(a1)
	*I(p.Add(a, k[143])) = f
	*I(p.Add(a, k[144])) = f
s:
	z = 18542340
	V = *I(p.Add(a, v(u(l0))+116))
	W = 0
	a2 = 1
	base.AtomicStore32_8(m, z, i(4), a2)
	base.AtomicStore32_8(m, z, i(5), a2)
	dG = 16384
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(8), 4))), u(dG))
	a3 = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(140), 4))), u(a3))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(144), 4))), u(a3))
	*I(p.Add(a, base.MemoryEA(m, 18542340, 0, 4))) = W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(12), 4))), u(W))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(76), 4))), u(W))
	aj = W
R:
	dH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, 18542488+aj, i(0), 4))), u(dH))
	a4 = aj + 4
	if a4 != 512 {
		aj = a4
		goto R
	}
	if V != 0 {
		goto S
	}
	dI = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(140), 4))), u(dI))
h:
	dN = Fn9545(m, 18543004, 0)
	a = m.M
	dO = i(*B(p.Add(a, k[145])))
	if dO != 0 {
		goto t
	}
	dP = *I(p.Add(a, v(u(l0))+116))
	if dP == 0 {
		goto t
	}
	g = 0
	dQ = 18695092
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695092), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695096), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695100), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695104), 4))), u(g))
	*I(p.Add(a, k[146])) = 64
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695124), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695128), 4))), u(g))
	*I(p.Add(a, k[147])) = dQ
	*I(p.Add(a, k[148])) = 8650
	*I(p.Add(a, k[149])) = 8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695132), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695140), 4))), u(g))
	bF = 0
	*J(p.Add(a, k[150])) = bF
	*I(p.Add(a, k[151])) = 20
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695072), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695076), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695080), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695084), 4))), u(g))
	*I(p.Add(a, k[152])) = 4
	a8 = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695184), 4))), u(a8))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18695188), 4))), u(g))
	*J(p.Add(a, k[153])) = bF
	*J(p.Add(a, k[154])) = 4294967300
	*I(p.Add(a, k[155])) = 25665
	*I(p.Add(a, k[156])) = 25666
	*I(p.Add(a, k[157])) = 25667
	*B(p.Add(a, k[145])) = b(a8)
	*I(p.Add(a, k[158])) = g
	*I(p.Add(a, k[159])) = g
t:
	A = 18541648
	X = *I(p.Add(a, v(u(l0))+120))
	Y = 0
	a9 = 1
	base.AtomicStore32_8(m, A, i(4), a9)
	base.AtomicStore32_8(m, A, i(5), a9)
	dR = 16384
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(8), 4))), u(dR))
	ba = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(140), 4))), u(ba))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(144), 4))), u(ba))
	*I(p.Add(a, base.MemoryEA(m, 18541648, 0, 4))) = Y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(12), 4))), u(Y))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(76), 4))), u(Y))
	ak = Y
T:
	dS = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, 18541796+ak, i(0), 4))), u(dS))
	bb = ak + 4
	if bb != 512 {
		ak = bb
		goto T
	}
	if X != 0 {
		goto U
	}
	dT = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(140), 4))), u(dT))
i:
	dY = Fn9545(m, 18542312, 0)
	a = m.M
	dZ = i(*B(p.Add(a, base.MemoryEA(m, 0, 18733392, 1))))
	if dZ != 0 {
		goto u
	}
	d0 = *I(p.Add(a, v(u(l0))+120))
	if d0 == 0 {
		goto u
	}
	h = 0
	d1 = 18733288
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733288), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733292), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733296), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733300), 4))), u(h))
	*I(p.Add(a, k[160])) = 64
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733320), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733324), 4))), u(h))
	*I(p.Add(a, k[161])) = d1
	*I(p.Add(a, k[162])) = 8650
	*I(p.Add(a, k[163])) = 8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733328), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733336), 4))), u(h))
	bG = 0
	*J(p.Add(a, k[164])) = bG
	*I(p.Add(a, k[165])) = 20
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733268), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733272), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733276), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733280), 4))), u(h))
	*I(p.Add(a, k[166])) = 4
	bf = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733380), 4))), u(bf))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18733384), 4))), u(h))
	*J(p.Add(a, k[167])) = bG
	*J(p.Add(a, k[168])) = 4294967300
	*I(p.Add(a, k[169])) = 25785
	*I(p.Add(a, k[170])) = 25786
	*I(p.Add(a, k[171])) = 25787
	*B(p.Add(a, k[172])) = b(bf)
	*I(p.Add(a, k[173])) = h
	*I(p.Add(a, k[174])) = h
u:
	C = 18540956
	Z = *I(p.Add(a, v(u(l0))+124))
	aa = 0
	bg = 1
	base.AtomicStore32_8(m, C, i(4), bg)
	base.AtomicStore32_8(m, C, i(5), bg)
	d2 = 16384
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(8), 4))), u(d2))
	bh = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(140), 4))), u(bh))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(144), 4))), u(bh))
	*I(p.Add(a, base.MemoryEA(m, 18540956, 0, 4))) = aa
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(12), 4))), u(aa))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(76), 4))), u(aa))
	al = aa
V:
	d3 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, 18541104+al, i(0), 4))), u(d3))
	bi = al + 4
	if bi != 512 {
		al = bi
		goto V
	}
	if Z != 0 {
		goto W
	}
	d4 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(140), 4))), u(d4))
j:
	d9 = Fn9545(m, 18541620, 0)
	a = m.M
	ea = i(*B(p.Add(a, k[175])))
	if ea != 0 {
		goto v
	}
	eb = *I(p.Add(a, v(u(l0))+124))
	if eb == 0 {
		goto v
	}
	l = 0
	ec = 18527960
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527960), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527964), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527968), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527972), 4))), u(l))
	*I(p.Add(a, k[176])) = 64
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527992), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527996), 4))), u(l))
	*I(p.Add(a, k[177])) = ec
	*I(p.Add(a, k[178])) = 8650
	*I(p.Add(a, k[179])) = 8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18528000), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18528008), 4))), u(l))
	bH = 0
	*J(p.Add(a, k[180])) = bH
	*I(p.Add(a, k[181])) = 20
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527940), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527944), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527948), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18527952), 4))), u(l))
	*I(p.Add(a, k[182])) = 4
	bm = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18528052), 4))), u(bm))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18528056), 4))), u(l))
	*J(p.Add(a, k[183])) = bH
	*J(p.Add(a, k[184])) = 4294967300
	*I(p.Add(a, k[185])) = 25622
	*I(p.Add(a, k[186])) = 25623
	*I(p.Add(a, k[187])) = 25624
	*B(p.Add(a, k[175])) = b(bm)
	*I(p.Add(a, k[188])) = l
	*I(p.Add(a, k[189])) = l
v:
	ed = Fn61647(m, l0)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed != 0 {
		goto b
	}
	ef = i(*B(p.Add(a, k[190])))
	if ef != 0 {
		goto w
	}
	eg = *I(p.Add(a, v(u(l0))+152))
	if eg == 0 {
		goto w
	}
	n = 0
	eh = 18666980
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18666980), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18666984), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18666988), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18666992), 4))), u(n))
	*I(p.Add(a, k[191])) = 64
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18667012), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18667016), 4))), u(n))
	*I(p.Add(a, k[192])) = eh
	*I(p.Add(a, k[193])) = 8650
	*I(p.Add(a, k[194])) = 8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18667020), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18667028), 4))), u(n))
	bI = 0
	*J(p.Add(a, k[195])) = bI
	*I(p.Add(a, k[196])) = 20
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18666960), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18666964), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18666968), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18666972), 4))), u(n))
	*I(p.Add(a, k[197])) = 4
	bn = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18667072), 4))), u(bn))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18667076), 4))), u(n))
	*J(p.Add(a, k[198])) = bI
	*J(p.Add(a, k[199])) = 4294967300
	*I(p.Add(a, k[200])) = 25631
	*I(p.Add(a, k[201])) = 25632
	*I(p.Add(a, k[202])) = 25633
	*B(p.Add(a, k[190])) = b(bn)
	*I(p.Add(a, k[203])) = n
	*I(p.Add(a, k[204])) = n
w:
	ei = *I(p.Add(a, v(u(l0))+156))
	bo = Fn62068(m, 18642120, ei)
	a = m.M
	if bo != 0 {
		goto X
	}
	Fn62069(m)
	a = m.M
X:
	if bo != 0 {
		goto b
	}
	ej = i(*B(p.Add(a, k[205])))
	if ej != 0 {
		goto x
	}
	ek = *I(p.Add(a, v(u(l0))+156))
	if ek == 0 {
		goto x
	}
	o = 0
	el = 18701488
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701488), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701492), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701496), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701500), 4))), u(o))
	*I(p.Add(a, k[206])) = 64
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701520), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701524), 4))), u(o))
	*I(p.Add(a, k[207])) = el
	*I(p.Add(a, k[208])) = 8650
	*I(p.Add(a, k[209])) = 8
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701528), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701536), 4))), u(o))
	bJ = 0
	*J(p.Add(a, k[210])) = bJ
	*I(p.Add(a, k[211])) = 20
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701468), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701472), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701476), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701480), 4))), u(o))
	*I(p.Add(a, k[212])) = 4
	bp = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701580), 4))), u(bp))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18701584), 4))), u(o))
	*J(p.Add(a, k[213])) = bJ
	*J(p.Add(a, k[214])) = 4294967300
	*I(p.Add(a, k[215])) = 25769
	*I(p.Add(a, k[216])) = 25770
	*I(p.Add(a, k[217])) = 25771
	*B(p.Add(a, k[205])) = b(bp)
	*I(p.Add(a, k[218])) = o
	*I(p.Add(a, k[219])) = o
x:
	em = *I(p.Add(a, v(u(l0))+160))
	bq = Fn62062(m, 18536676, em)
	a = m.M
	if bq != 0 {
		goto Y
	}
	Fn62063(m)
	a = m.M
Y:
	if bq != 0 {
		goto b
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	eo = Fn61909(m, en)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		goto b
	}
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	er = Fn61911(m, eq)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er != 0 {
		goto b
	}
	et = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	eu = Fn61913(m, et)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu != 0 {
		goto b
	}
	ew = Fn61712(m, l0)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		goto Z
	}
b:
	Fn62080(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bs = q
aa:
	r = 0
	*B(p.Add(a, k[220])) = b(r)
	*B(p.Add(a, k[221])) = b(r)
	*B(p.Add(a, k[222])) = b(r)
	*B(p.Add(a, k[223])) = b(r)
	*B(p.Add(a, k[224])) = b(r)
	*B(p.Add(a, k[225])) = b(r)
	*B(p.Add(a, k[226])) = b(r)
	*B(p.Add(a, k[227])) = b(r)
	*B(p.Add(a, k[228])) = b(r)
	*B(p.Add(a, k[229])) = b(r)
	*B(p.Add(a, k[230])) = b(r)
	*B(p.Add(a, k[231])) = b(r)
	*B(p.Add(a, k[232])) = b(r)
	*B(p.Add(a, k[233])) = b(r)
	*B(p.Add(a, k[234])) = b(r)
	*B(p.Add(a, k[235])) = b(r)
	if bs == r {
		am = 1
		goto y
	}
ab:
	bt = 0
	bu = 1
	*B(p.Add(a, k[236])) = b(bu)
	eR = i(*B(p.Add(a, u(l0))))
	if eR != bu {
		am = bt
		goto y
	}
	Fn62097(m, 14892380)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = 14892384
	*I(p.Add(a, u(l1))) = 14892380
	*I(p.Add(a, u(l3))) = 14892388
	*I(p.Add(a, u(l4))) = 14892392
	*I(p.Add(a, u(l5))) = 14892396
	*I(p.Add(a, u(l6))) = 14892400
	*I(p.Add(a, u(l7))) = 14892404
	*I(p.Add(a, u(l8))) = 14892408
	*I(p.Add(a, u(l9))) = 14892412
	*I(p.Add(a, u(l10))) = 14892416
	*I(p.Add(a, u(l11))) = 14892420
	*I(p.Add(a, u(l12))) = 14892424
	*I(p.Add(a, u(l13))) = 14892428
	*I(p.Add(a, u(l14))) = 14892432
	*I(p.Add(a, u(l15))) = 14892436
	*I(p.Add(a, u(l16))) = 14892440
	*I(p.Add(a, u(l17))) = 14892444
	*I(p.Add(a, u(l18))) = 14892448
	*I(p.Add(a, u(l19))) = 14892452
	am = bt
y:
	eT = 0
	*I(p.Add(a, k[237])) = eT
	eU = m.G0
	ab = eU - 32
	bv = ab + 16
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = an
	bw = ab + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8))) = an
	eZ = *J(p.Add(a, v(u(ab))+8))
	*J(p.Add(a, base.MemoryEA(m, 18667108, 0, 8))) = eZ
	e0 = *J(p.Add(a, u(bv)))
	*J(p.Add(a, base.MemoryEA(m, 18667116, 0, 8))) = e0
	e1 = *J(p.Add(a, u(bw)))
	*J(p.Add(a, base.MemoryEA(m, 18667124, 0, 8))) = e1
	eV = 0
	eW = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18701464, 1))) = b(eW)
	*I(p.Add(a, base.MemoryEA(m, 0, 18733260, 4))) = eV
	eX = m.G0
	F = eX - 32
	bx = F + 8
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8))) = ac
	by = F + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8))) = ac
	bz = F + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = ac
	e2 = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, 18733228, 0, 8))) = e2
	e3 = *J(p.Add(a, u(bx)))
	*J(p.Add(a, base.MemoryEA(m, 18733236, 0, 8))) = e3
	e4 = *J(p.Add(a, u(by)))
	*J(p.Add(a, base.MemoryEA(m, 18733244, 0, 8))) = e4
	e5 = *J(p.Add(a, u(bz)))
	*J(p.Add(a, base.MemoryEA(m, 18733252, 0, 8))) = e5
	eY = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18733264, 1))) = b(eY)
	return am
o:
	goto G
z:
	base.MemoryFill(m, l0+32, i(0), i(176))
	goto o
k:
	E = 15041396
	goto n
m:
	if 8001 <= u(as) {
		goto k
	}
	E = 15041356
	goto n
l:
	if 800 < u(ar) {
		goto k
	}
	bO = *I(p.Add(a, v(u(l0))+220))
	as = bO
	goto m
B:
	if 302 < u(ao) {
		goto k
	}
	bN = *I(p.Add(a, v(u(l0))+216))
	ar = bN
	goto l
a:
	return 0
Z:
	br = 1
	ez = i(*B(p.Add(a, u(l0))))
	if ez != br {
		bs = br
		goto aa
	}
	eA = 0
	eB = i(*B(p.Add(a, v(u(l0))+1)))
	*B(p.Add(a, k[221])) = b(eB)
	eC = i(*B(p.Add(a, v(u(l0))+2)))
	*B(p.Add(a, k[220])) = b(eC)
	eD = i(*B(p.Add(a, v(u(l0))+3)))
	*B(p.Add(a, k[222])) = b(eD)
	eE = i(*B(p.Add(a, v(u(l0))+4)))
	*B(p.Add(a, k[223])) = b(eE)
	eF = i(*B(p.Add(a, v(u(l0))+5)))
	*B(p.Add(a, k[224])) = b(eF)
	eG = i(*B(p.Add(a, v(u(l0))+6)))
	*B(p.Add(a, k[225])) = b(eG)
	eH = i(*B(p.Add(a, v(u(l0))+7)))
	*B(p.Add(a, k[226])) = b(eH)
	eI = i(*B(p.Add(a, v(u(l0))+8)))
	*B(p.Add(a, k[227])) = b(eI)
	eJ = i(*B(p.Add(a, v(u(l0))+9)))
	*B(p.Add(a, k[228])) = b(eJ)
	eK = i(*B(p.Add(a, v(u(l0))+10)))
	*B(p.Add(a, k[229])) = b(eK)
	eL = i(*B(p.Add(a, v(u(l0))+11)))
	*B(p.Add(a, k[230])) = b(eL)
	eM = i(*B(p.Add(a, v(u(l0))+12)))
	*B(p.Add(a, k[231])) = b(eM)
	eN = i(*B(p.Add(a, v(u(l0))+13)))
	*B(p.Add(a, k[232])) = b(eN)
	eO = i(*B(p.Add(a, v(u(l0))+14)))
	*B(p.Add(a, k[233])) = b(eO)
	eP = i(*B(p.Add(a, v(u(l0))+15)))
	*B(p.Add(a, k[234])) = b(eP)
	eQ = i(*B(p.Add(a, v(u(l0))+16)))
	*B(p.Add(a, k[235])) = b(eQ)
	goto ab
I:
	if H < 1 {
		goto ac
	}
	aB = i(u(H) >> 12)
	aC = H & 4095
	if aC != 0 {
		goto ad
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(140), 4))), u(aB))
ae:
	cj = 0
	base.AtomicStore32_8(m, s, i(5), cj)
	ck = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(140), 4)))))
	if u(ck) < 4097 {
		goto c
	}
	aD = 4096
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(140), 4))), u(aD))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(144), 4))), u(aD))
	goto c
ac:
	cl = 0
	base.AtomicStore32_8(m, s, i(5), cl)
	goto c
ad:
	ci = aB + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(140), 4))), u(ci))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(144), 4))), u(aC))
	goto ae
K:
	if L < 1 {
		goto af
	}
	aH = i(u(L) >> 12)
	aI = L & 4095
	if aI != 0 {
		goto ag
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(140), 4))), u(aH))
ah:
	cr = 0
	base.AtomicStore32_8(m, t, i(5), cr)
	cs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(140), 4)))))
	if u(cs) < 4097 {
		goto d
	}
	aJ = 4096
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(140), 4))), u(aJ))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(144), 4))), u(aJ))
	goto d
af:
	ct = 0
	base.AtomicStore32_8(m, t, i(5), ct)
	goto d
ag:
	cq = aH + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(140), 4))), u(cq))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(144), 4))), u(aI))
	goto ah
M:
	if O < 1 {
		goto ai
	}
	aN = i(u(O) >> 13)
	aO = O & 8191
	if aO != 0 {
		goto aj
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(140), 4))), u(aN))
ak:
	cz = 0
	base.AtomicStore32_8(m, w, i(5), cz)
	cA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(140), 4)))))
	if u(cA) < 8193 {
		goto e
	}
	aP = 8192
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(140), 4))), u(aP))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(144), 4))), u(aP))
	goto e
ai:
	cB = 0
	base.AtomicStore32_8(m, w, i(5), cB)
	goto e
aj:
	cy = aN + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(140), 4))), u(cy))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(144), 4))), u(aO))
	goto ak
O:
	if Q < 1 {
		goto al
	}
	aU = i(u(Q) >> 7)
	aV = Q & 127
	if aV != 0 {
		goto am
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(140), 4))), u(aU))
an:
	di = 0
	base.AtomicStore32_8(m, x, i(5), di)
	dj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(140), 4)))))
	if u(dj) < 1025 {
		goto f
	}
	dk = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(140), 4))), u(dk))
	dl = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(144), 4))), u(dl))
	goto f
al:
	dm = 0
	base.AtomicStore32_8(m, x, i(5), dm)
	goto f
am:
	dh = aU + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(140), 4))), u(dh))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, x, i(144), 4))), u(aV))
	goto an
Q:
	if S < 1 {
		goto ao
	}
	aZ = i(u(S) >> 7)
	a0 = S & 127
	if a0 != 0 {
		goto ap
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(140), 4))), u(aZ))
aq:
	dx = 0
	base.AtomicStore32_8(m, y, i(5), dx)
	dy = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(140), 4)))))
	if u(dy) < 1025 {
		goto g
	}
	dz = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(140), 4))), u(dz))
	dA = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(144), 4))), u(dA))
	goto g
ao:
	dB = 0
	base.AtomicStore32_8(m, y, i(5), dB)
	goto g
ap:
	dw = aZ + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(140), 4))), u(dw))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(144), 4))), u(a0))
	goto aq
S:
	if V < 1 {
		goto ar
	}
	a5 = i(u(V) >> 7)
	a6 = V & 127
	if a6 != 0 {
		goto as
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(140), 4))), u(a5))
at:
	dK = 0
	base.AtomicStore32_8(m, z, i(5), dK)
	dL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(140), 4)))))
	if u(dL) < 129 {
		goto h
	}
	a7 = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(140), 4))), u(a7))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(144), 4))), u(a7))
	goto h
ar:
	dM = 0
	base.AtomicStore32_8(m, z, i(5), dM)
	goto h
as:
	dJ = a5 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(140), 4))), u(dJ))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(144), 4))), u(a6))
	goto at
U:
	if X < 1 {
		goto au
	}
	bc = i(u(X) >> 7)
	bd = X & 127
	if bd != 0 {
		goto av
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(140), 4))), u(bc))
aw:
	dV = 0
	base.AtomicStore32_8(m, A, i(5), dV)
	dW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(140), 4)))))
	if u(dW) < 129 {
		goto i
	}
	be = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(140), 4))), u(be))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(144), 4))), u(be))
	goto i
au:
	dX = 0
	base.AtomicStore32_8(m, A, i(5), dX)
	goto i
av:
	dU = bc + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(140), 4))), u(dU))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(144), 4))), u(bd))
	goto aw
W:
	if Z < 1 {
		goto ax
	}
	bj = i(u(Z) >> 7)
	bk = Z & 127
	if bk != 0 {
		goto ay
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(140), 4))), u(bj))
az:
	d6 = 0
	base.AtomicStore32_8(m, C, i(5), d6)
	d7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(140), 4)))))
	if u(d7) < 129 {
		goto j
	}
	bl = 128
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(140), 4))), u(bl))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(144), 4))), u(bl))
	goto j
ax:
	d8 = 0
	base.AtomicStore32_8(m, C, i(5), d8)
	goto j
ay:
	d5 = bj + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(140), 4))), u(d5))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(144), 4))), u(bk))
	goto az
}
func Fn64651(m *base.Module, l0 int32, l1 int32) int32 {
	var y u
	a := m.M
	var cl, s, an, cm, cn, bb, z, bc, e, g, ao, c, co, W, cp, bd i
	var A, be, X, ap, cq, cr, cs, ct, aq, bf, ar, as, bg, cu, bh, t i
	var Y, bi, bj, C, at, au, Z, E, F, cv, av, bk, cw, cx, G, bl i
	var cy, bm, aw, bn, cz, H, cA, cB, K, cC, bo, ax, bp, ay, cD, cE i
	var bq, br, aa, bs, bt, ab, b, az, l, cF, L, cG, cH, cI, N, cJ i
	var bu, aA, cK, bv, bw, aB, aC, O, cL, bx, aD, by, aE, cM, cN, bz i
	var bA, bB, bC, cO, bD, cP, aF, ac, bE, aG, bF, aH, P, aI, aJ, aK i
	var cQ, cR, bG, bH, bI, ad, ae, cS, cT, cU, Q, bJ, af, aL, cV, cW i
	var cX, cY, aM, bK, aN, aO, bL, cZ, bM, ag, aP, w, bN, c0, c1, bO i
	var c2, c3, aQ, bP, ah, bQ, aR, bR, aS, bS, aT, R, aU, aV, aW, c4 i
	var c5, bT, bU, bV, ai, aj, c6, c7, c8, bW, S, bX, ak, aX, c9, da i
	var db, dc, aY, bY, aZ, a0, bZ, dd, b0, a1, a2, a3, h, a4, b1, de i
	var df, b2, dg, dh, a5, al, am, b3, b4, b5, a6, a7, b6, di, b7, dj i
	var x, b8, n, r, b9, dk, T, V, dl, ca, a8, cb, a9, dm, dn, cc i
	var cd i
	var do, dp, dq, dr, ds, dt, ce, cf, cg, ch, du, dv, dw, dx, dy, dz j
	var dA, dB, dC, dD, dE, dF j
	var ci, ba, dG, dH, o, q d
	var cj, ck f
	_, _, _, _, _, _, _, _, _ = cm, cv, cA, cB, cE, cG, cJ, cN, dn
	cl = m.G0
	s = cl - 16
	m.G0 = s
	if l0 != 0 {
		goto F
	}
	cc = 0
G:
	m.G0 = s + 16
	return cc
F:
	cd = l0 + i(k[238])
	an = l0 + 73744
	cm = Fn9559(m, an, 0)
	a = m.M
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if cn != 0 {
		goto H
	}
	T = 0
e:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 4, 4)))
	ca = 0
	a8 = V & 2147483647
	if a8 == 1 {
		goto I
	}
	cb = V + -1
J:
	if a8 == 2147483647 {
		goto K
	}
	a9 = cb
L:
	dm = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, an, i(0), 4))), base.Ui32(V), base.Ui32(a9)))
	if V != dm {
		goto e
	}
	if a9 != 0 {
		goto k
	}
	if dl != 0 {
		goto M
	}
	if -1 < V {
		goto k
	}
M:
	dn = Fn9368(m, an, a8)
	a = m.M
k:
	cc = T
	goto G
H:
	bb = l1 + 64
	z = l1 + 56
	bc = 0
	e = bc
	g = bc
N:
	do = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if do == 0 {
		T = e
		goto e
	}
	ao = g * 144
	c = l0 + 16 + ao
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))))
	if co&2 != 0 {
		n = e
		r = g
		goto c
	}
	W = *I(p.Add(a, v(u(c))+40))
	if W != 0 {
		goto O
	}
	cp = *I(p.Add(a, v(u(c))+44))
	ab = g
	b = c
	az = cp
	l = -1
l:
	switch az + -1 {
	case 0:
		goto m
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
		x = e
	case 7:
		goto S
	}
f:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if b8 == 0 {
		n = x
		r = ab
		goto c
	}
	n = x
	r = ab + b8 + -1
c:
	b9 = r + 1
	dk = *I(p.Add(a, v(u(l0))+4))
	if u(b9) < u(dk) {
		e = n
		g = b9
		goto N
	}
	T = n
	goto e
O:
	bd = c + 8
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if be&1040187392 == 0 {
		goto T
	}
	if A == 0 {
		goto n
	}
	X = A<<5 + l1 + 32
	ap = A + -1
U:
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+-5)), 0, 1))))
	if cq&62 == 0 {
		goto o
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ct = Fn9467(m, cr, cs)
	a = m.M
	if ct != 0 {
		goto o
	}
	t = ap
p:
	if t < 0 {
		goto V
	}
	switch W + -7 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	Y = *I(p.Add(a, v(u(c))+12))
	bi = 1
	bj = 4
	C = z + t<<5
	at = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if base.B2i32(Y == bi)|base.B2i32(Y == bj) != base.B2i32(at == bi)|base.B2i32(at == bj) {
		n = e
		r = g
		goto c
	}
	switch Y + -1 {
	case 0, 3:
		goto W
	default:
	}
	if Y != 3 {
		goto X
	}
	dG = *D(p.Add(a, v(u(c))+24))
	cj = base.F32_demote_f64(dG)
Y:
	if at != 3 {
		goto Z
	}
	dH = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	ck = base.F32_demote_f64(dH)
aa:
	o = base.F64_promote_f32(ck)
	q = base.F64_promote_f32(cj)
g:
	switch W + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	default:
		n = e
		r = g
		goto c
	}
a:
	H = c + 104
	cA = Fn9563(m, H, 0)
	a = m.M
	cB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(100), 4))), base.Ui32(i(1))))
ah:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	bo = 0
	ax = K & 2147483647
	if ax == 1 {
		goto ai
	}
	bp = K + -1
aj:
	if ax == 2147483647 {
		goto ak
	}
	ay = bp
al:
	cD = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4))), base.Ui32(K), base.Ui32(ay)))
	if K != cD {
		goto ah
	}
	if ay != 0 {
		goto q
	}
	if cC != 0 {
		goto am
	}
	if -1 < K {
		goto q
	}
am:
	cE = Fn9368(m, H, ax)
	a = m.M
q:
	bq = *I(p.Add(a, v(u(c))+44))
	switch bq + -4096 {
	case 0:
		n = e
		r = g
		goto c
	case 1:
		goto an
	default:
		ab = g
		b = c
		az = bq
		l = t
		goto l
	}
b:
	cy = *I(p.Add(a, v(u(c))+44))
	if cy != 4096 {
		n = e
		r = g
		goto c
	}
	bm = g
	aw = l0 + 204 + ao
ao:
	bn = bm + 1
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if cz == 4096 {
		bm = bn
		aw = aw + 144
		goto ao
	}
	n = e
	r = bn
	goto c
ab:
	if base.F64_eq(o, q) != 0 {
		goto a
	}
	goto b
V:
	if W != 8 {
		goto b
	}
	goto a
n:
	t = -1
	goto p
r:
	t = bh
	goto p
T:
	ar = A<<5 + l1 + 24
	as = A
ap:
	if as == 0 {
		goto n
	}
	bg = as + -1
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if cu != be {
		ar = ar + -32
		as = bg
		goto ap
	}
	bh = bg
	goto r
o:
	aq = -1
	bf = ap + aq
	if bf != aq {
		X = X + -32
		ap = bf
		goto U
	}
	bh = aq
	goto r
W:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	Z = *I(p.Add(a, v(u(c))+24))
	E = *I(p.Add(a, v(u(c))+28))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	cv = base.B2i32(u(E) < u(F))
	if u(E) < u(F) {
		goto aq
	}
	av = F
ar:
	if au != 0 {
		goto as
	}
	if Z != 0 {
		goto at
	}
	bk = 0
au:
	G = bk
h:
	ci = base.F64_convert_i32_s(G)
	ba = d(0)
	if E == F {
		o = ci
		q = ba
		goto g
	}
	if G != 0 {
		o = ci
		q = ba
		goto g
	}
	if u(E) < u(F) {
		goto av
	}
	bl = -1
aw:
	o = base.F64_convert_i32_s(bl)
	q = ba
	goto g
aq:
	av = E
	goto ar
as:
	if Z != 0 {
		goto ax
	}
	G = 1
	goto h
at:
	bk = -1
	goto au
ax:
	if av == 0 {
		cw = Fn9471(m, au, Z)
		a = m.M
		G = cw
		goto h
	}
	cx = Fn9481(m, au, Z, av)
	a = m.M
	G = cx
	goto h
av:
	bl = 1
	goto aw
X:
	dp = *J(p.Add(a, v(u(c))+24))
	cj = base.F32_convert_i64_s(dp)
	goto Y
Z:
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	ck = base.F32_convert_i64_s(dq)
	goto aa
ag:
	if base.F64_gt(o, q) != 0 {
		goto a
	}
	goto b
ae:
	if base.F64_le(o, q) != 0 {
		goto a
	}
	goto b
ad:
	if base.F64_lt(o, q) != 0 {
		goto a
	}
	goto b
af:
	if base.F64_ge(o, q) != 0 {
		goto a
	}
	goto b
ac:
	if base.F64_ne(o, q) != 0 {
		goto a
	}
	goto b
ai:
	bp = bo
	goto aj
ak:
	ay = bo
	goto al
an:
	br = g + -1
	aa = l0 + 60 + ao
ay:
	bs = br + 1
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if bt == 4097 {
		br = bs
		aa = aa + 144
		goto ay
	}
	ab = bs
	b = aa + -44
	az = bt
	l = t
	goto l
d:
	b7 = e + 1
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if dj == 8 {
		T = b7
		goto e
	}
	x = b7
	goto f
R:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if aR == 0 {
		a2 = l
		goto az
	}
	if l < 0 {
		goto aA
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bb+l<<5)), 0, 4)))
	aS = 0
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if bS == aS {
		ai = bR
		aj = aS
		goto i
	}
	aT = aR + 1
	R = bR
	aU = bS
aB:
	aV = aU & 255
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if aW != 0 {
		goto aC
	}
	ai = R
	aj = aV
i:
	c6 = Fn9245(m, aj)
	a = m.M
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	c8 = Fn9245(m, c7)
	a = m.M
	if c6-c8 == 0 {
		a3 = l
		goto aD
	}
aA:
	bW = b + 48
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	if bX&1040187392 == 0 {
		goto aE
	}
	if S == 0 {
		goto s
	}
	ak = S<<5 + l1 + 32
	aX = S + -1
aF:
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+-5)), 0, 1))))
	if c9&62 == 0 {
		goto t
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 8, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	dc = Fn9467(m, da, db)
	a = m.M
	if dc != 0 {
		goto t
	}
	a1 = aX
u:
	a2 = a1
az:
	if a2 < 0 {
		x = e
		goto f
	}
	a3 = a2
aD:
	h = z + a3<<5
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if b1&1 == 0 {
		b2 = b1
		goto aG
	}
	de = *I(p.Add(a, v(u(h))+8))
	Fn9058(m, de)
	a = m.M
	df = *I(p.Add(a, v(u(h))+24))
	b2 = df
aG:
	if b2&2 == 0 {
		goto v
	}
	dg = *I(p.Add(a, v(u(h))+4))
	if dg&-2 != 4 {
		goto v
	}
	dh = *I(p.Add(a, v(u(h))+16))
	Fn9058(m, dh)
	a = m.M
v:
	*I(p.Add(a, v(u(h))+24)) = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	al = a5 + -1
	if a5 < 2 {
		goto w
	}
	if al <= a3 {
		goto w
	}
	am = z + al<<5
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, u(h))) = dB
	b3 = 24
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(am+b3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+b3)), 0, 8))) = dC
	b4 = 16
	dD = *J(p.Add(a, base.MemoryEA(m, v(u(am+b4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+b4)), 0, 8))) = dD
	b5 = 8
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(am+b5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+b5)), 0, 8))) = dE
w:
	*I(p.Add(a, v(u(l1))+48)) = al
	if a4&1040187392 == 0 {
		goto x
	}
	a6 = l1 + -8 + a5<<5
	a7 = al
aH:
	if a7 == 0 {
		goto x
	}
	b6 = a7 + -1
	di = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	if di != a4 {
		a6 = a6 + -32
		a7 = b6
		goto aH
	}
	if -1 < b6 {
		goto d
	}
x:
	dF = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l1))) = dF & base.I64_extend_i32_s(a4^-1)
	goto d
Q:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if aF == 0 {
		x = e
		goto f
	}
	ac = b + 48
	if l < 0 {
		goto aI
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bb+l<<5)), 0, 4)))
	aG = 0
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if bF == aG {
		ad = bE
		ae = aG
		goto j
	}
	aH = aF + 1
	P = bE
	aI = bF
aJ:
	aJ = aI & 255
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if aK != 0 {
		goto aK
	}
	ad = P
	ae = aJ
j:
	cS = Fn9245(m, ae)
	a = m.M
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	cU = Fn9245(m, cT)
	a = m.M
	if cS-cU == 0 {
		aP = l
		goto aL
	}
aI:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if bJ&1040187392 == 0 {
		goto aM
	}
	if Q == 0 {
		goto y
	}
	af = Q<<5 + l1 + 32
	aL = Q + -1
aN:
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-5)), 0, 1))))
	if cV&62 == 0 {
		goto z
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	cY = Fn9467(m, cW, cX)
	a = m.M
	if cY != 0 {
		goto z
	}
	ag = aL
A:
	if ag < 0 {
		goto aO
	}
	aP = ag
aL:
	w = z + aP<<5
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	if bN&1 == 0 {
		bO = bN
		goto aP
	}
	c0 = *I(p.Add(a, v(u(w))+8))
	Fn9058(m, c0)
	a = m.M
	c1 = *I(p.Add(a, v(u(w))+24))
	bO = c1
aP:
	if bO&2 == 0 {
		goto B
	}
	c2 = *I(p.Add(a, v(u(w))+4))
	if c2&-2 != 4 {
		goto B
	}
	c3 = *I(p.Add(a, v(u(w))+16))
	Fn9058(m, c3)
	a = m.M
B:
	*I(p.Add(a, v(u(w))+24)) = 0
	bP = aP
aQ:
	ah = z + bP<<5
	bQ = ah + 24
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 8))) = dv
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = dw
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah+16)), 0, 8))) = dx
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ah+8)), 0, 8))) = dy
	*I(p.Add(a, u(bQ))) = 0
	dz = *J(p.Add(a, u(l1)))
	dA = j(*U(p.Add(a, u(ac))))
	*J(p.Add(a, u(l1))) = dz | dA
	goto d
aR:
	if aC == 0 {
		goto d
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if 63 < cO {
		goto d
	}
	bD = 0
	cP = Fn64572(m, l1, 16777216, bD, bD)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 8))) = base.I64_extend_i32_u(aC)
	goto d
m:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if bz < 1 {
		goto aS
	}
	bA = bz
aT:
	bB = bA + -1
	*I(p.Add(a, v(u(l1))+48)) = bB
	Fn64568(m, l1+56+bB<<5)
	a = m.M
	bC = *I(p.Add(a, v(u(l1))+48))
	if 0 < bC {
		bA = bC
		goto aT
	}
aS:
	*J(p.Add(a, u(l1))) = 0
	goto d
P:
	cF = m.G0
	L = cF - 16
	m.G0 = L
	if s == 0 {
		goto aU
	}
	cG = Fn9092(m, 0, L)
	a = m.M
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = dr
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	cI = base.I32_div_s(cH, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = base.I64_extend_i32_s(cI)
aU:
	m.G0 = L + 16
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	dt = *J(p.Add(a, u(s)))
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	N = b + 104
	cJ = Fn9563(m, N, 0)
	a = m.M
	cf = 0
	if cf < ce {
		goto aV
	}
	cg = cf
aW:
	bu = base.I32_wrap_i64(cg)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	ch = ds + dt*1000000
	du = *J(p.Add(a, v(u(b))+80))
	if v(du) <= v(ch) {
		goto aX
	}
	aB = aA + 1
	aC = 0
aY:
	*I(p.Add(a, v(u(b))+92)) = aB
aZ:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	bx = 0
	aD = O & 2147483647
	if aD == 1 {
		goto a0
	}
	by = O + -1
a1:
	if aD == 2147483647 {
		goto a2
	}
	aE = by
a3:
	cM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4))), base.Ui32(O), base.Ui32(aE)))
	if O != cM {
		goto aZ
	}
	if aE != 0 {
		goto C
	}
	if cL != 0 {
		goto a4
	}
	if -1 < O {
		goto C
	}
a4:
	cN = Fn9368(m, N, aD)
	a = m.M
C:
	if u(aB) <= u(bu) {
		goto aR
	}
	goto m
S:
	T = e + 1
	goto e
aV:
	cg = ce
	goto aW
aX:
	cK = *I(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(b))+80)) = ch + base.I64_extend_i32_u(cK*1000000)
	bv = aA - bu
	if u(aA) < u(bv) {
		goto a5
	}
	bw = bv
a6:
	aB = 1
	aC = bw
	goto aY
a5:
	bw = 0
	goto a6
a0:
	by = bx
	goto a1
a2:
	aE = bx
	goto a3
aO:
	aQ = *I(p.Add(a, v(u(l1))+48))
	if 63 < aQ {
		x = e
		goto f
	}
	*I(p.Add(a, v(u(l1))+48)) = aQ + 1
	bP = aQ
	goto aQ
a7:
	ad = bH
	ae = aG
	goto j
aK:
	if aI&255 == aK {
		goto a8
	}
	cQ = Fn9245(m, aJ)
	a = m.M
	cR = Fn9245(m, aK)
	a = m.M
	if cQ != cR {
		ad = P
		ae = aJ
		goto j
	}
a8:
	bG = 1
	bH = P + bG
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if bI != 0 {
		aH = aH + bG
		P = bH
		aI = bI
		goto aJ
	}
	goto a7
y:
	ag = -1
	goto A
D:
	ag = bM
	goto A
aM:
	aN = Q<<5 + l1 + 24
	aO = Q
a9:
	if aO == 0 {
		goto y
	}
	bL = aO + -1
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if cZ != bJ {
		aN = aN + -32
		aO = bL
		goto a9
	}
	bM = bL
	goto D
z:
	aM = -1
	bK = aL + aM
	if bK != aM {
		af = af + -32
		aL = bK
		goto aN
	}
	bM = aM
	goto D
ba:
	ai = bU
	aj = aS
	goto i
aC:
	if aU&255 == aW {
		goto bb
	}
	c4 = Fn9245(m, aV)
	a = m.M
	c5 = Fn9245(m, aW)
	a = m.M
	if c4 != c5 {
		ai = R
		aj = aV
		goto i
	}
bb:
	bT = 1
	bU = R + bT
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	if bV != 0 {
		aT = aT + bT
		R = bU
		aU = bV
		goto aB
	}
	goto ba
s:
	a1 = -1
	goto u
E:
	a1 = b0
	goto u
aE:
	aZ = S<<5 + l1 + 24
	a0 = S
bc:
	if a0 == 0 {
		goto s
	}
	bZ = a0 + -1
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	if dd != bX {
		aZ = aZ + -32
		a0 = bZ
		goto bc
	}
	b0 = bZ
	goto E
t:
	aY = -1
	bY = aX + aY
	if bY != aY {
		ak = ak + -32
		aX = bY
		goto aF
	}
	b0 = aY
	goto E
I:
	cb = ca
	goto J
K:
	a9 = ca
	goto L
}
func Fn65843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cw, o, a6, a7, z, f, k, aG, ao, cx, a8, ap, a9, c, aq, Y i
	var ba, bb, bc, bd, aH, be, bf, d, ar, q, e, as, Z, cy, at, cz i
	var cA, l, aa, aI, bg, au, bh, bi, bj, A, bk, bl, bm, bn, bo, ab i
	var C, cB, cC, bp, aJ, D, cD, cE, bq, r, av, br, bs, bt, bu, bv i
	var E, bw, bx, by, bz, bA, ac, F, cF, cG, bB, aK, G, cH, cI, bC i
	var aL, bD, cJ, cK, cL, K, bE, ad, bF, aw, cM, aM, aN, ax, L, aO i
	var cN, cO, bG, aP, aQ, s, ay, az, aA, aR, t, w, bH, ae, cP, bI i
	var N, O, bJ, bK, bL, bM, bN, bO, P, Q, bP, bQ, bR, aS, bS, aT i
	var aU, cQ, bT, bU, cR, aV, cS, x, bV, cT, bW, aB, cU, g, aW, af i
	var aX, bX, aY, aC, aZ, ag, cV, bY, a0, cW, cX, bZ, n, ah, a1, b0 i
	var aD, b1, b2, b3, R, b4, b5, b6, b7, b8, ai, S, cY, cZ, b9, a2 i
	var T, c0, c1, ca, y, aE, cb, cc, cd, ce, cf, U, cg, ch, ci, cj i
	var ck, aj, V, c2, c3, cl, a3, W, c4, c5, cm, a4, a5, cn, co, c6 i
	var X, cp, c7, cq, c8, cr, aF, ak, al, am, an, cs, ct, cu, cv i
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do j
	_, _, _ = cy, cM, cV
	cw = m.G0
	o = cw - 16
	m.G0 = o
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	a7 = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	z = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, v(u(l0))+12))
	k = z + f
	aG = *I(p.Add(a, v(u(l0))+180))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	a8 = ao + cx
	ap = *I(p.Add(a, u(aG)))
	a9 = l3 + base.B2i32(l3-k == a8-ap)
	c = l3 + l4
	aq = c + -8
	if u(aq) <= u(a9) {
		cs = l3
		ct = a6
		cu = a7
		goto t
	}
	Y = c + -32
	ba = ao - ap + f
	bb = ao - ba
	bc = *I(p.Add(a, v(u(l0))+200))
	bd = 4
	if u(bd) < u(bc) {
		goto u
	}
	aH = bd
v:
	be = 6
	if u(aH) < u(be) {
		goto w
	}
	bf = be
x:
	d = l3
	ar = a6
	q = a7
	e = a9
y:
	as = e + 1
	Z = as - (q + z)
	if 4294967292 < u(Z-f) {
		goto c
	}
	cy = base.B2i32(u(Z) < u(f))
	if u(Z) < u(f) {
		goto z
	}
	at = as - q
A:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if cz != cA {
		goto c
	}
	l = e + 5
	aa = at + 4
	if u(Z) < u(f) {
		goto B
	}
	aI = c
C:
	bg = l + (aI - aa)
	if u(bg) < u(c) {
		goto D
	}
	au = c
E:
	bh = au + -3
	if u(bh) <= u(l) {
		ab = aa
		C = l
		goto d
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bi != bj {
		goto F
	}
	A = 0
G:
	bk = e + 9 + A
	if u(bh) <= u(bk) {
		goto H
	}
	bl = A + 4
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(at+8+A)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if bm == bn {
		A = bl
		goto G
	}
	r = i(u(base.I32_ctz(bn^bm))>>3) + bl
e:
	if aa+r != aI {
		bD = r
		goto I
	}
	av = l + r
	br = c + -3
	if u(av) < u(br) {
		goto J
	}
	ac = k
	F = av
K:
	if u(c+-1) <= u(F) {
		aK = ac
		G = F
		goto f
	}
	cF = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	cG = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if cF != cG {
		aK = ac
		G = F
		goto f
	}
	bB = 2
	aK = ac + bB
	G = F + bB
f:
	if u(c) <= u(G) {
		bC = G
		goto L
	}
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	bC = G + base.B2i32(cH == cI)
L:
	aL = bC - av
g:
	bD = aL + r
I:
	s = as
	ay = ar
	az = q
	aA = bD + 4
	aR = 1
h:
	t = s - d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(Y) < u(s) {
		goto M
	}
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	bH = 8
	da = *J(p.Add(a, base.MemoryEA(m, v(u(d+bH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+bH)), 0, 8))) = da
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = c9
	ae = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(t) {
		goto N
	}
	*I(p.Add(a, v(u(l1))+12)) = ae + t
	cP = *I(p.Add(a, v(u(l1))+4))
	x = cP
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = aR
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 2))) = h(t)
	bV = aA + -3
	if u(bV) < 65536 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	cT = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (x - cT) >> 3
O:
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 2))) = h(bV)
	bW = x + 8
	*I(p.Add(a, v(u(l1))+4)) = bW
	aB = s + aA
	cU = *I(p.Add(a, v(u(l0))+220))
	if cU == 0 {
		goto P
	}
	*I(p.Add(a, v(u(l0))+220)) = 0
P:
	if u(aB) <= u(aq) {
		goto Q
	}
	ak = aB
	al = ay
	am = az
	an = aB
b:
	if u(an) < u(aq) {
		d = ak
		ar = al
		q = am
		e = an
		goto y
	}
	cs = ak
	ct = al
	cu = am
t:
	*I(p.Add(a, v(u(l2))+4)) = ct
	*I(p.Add(a, u(l2))) = cu
	m.G0 = o + 16
	return c - cs
u:
	aH = bc
	goto v
w:
	bf = aH
	goto x
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = 999999999
	switch bf + -4 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	}
	cJ = Fn65845(m, l0, e, c, o+12)
	a = m.M
	K = cJ
j:
	if 3 < u(K) {
		goto T
	}
	bE = e - d
	*I(p.Add(a, v(u(l0))+220)) = base.B2i32(2047 < u(bE))
	ak = d
	al = ar
	am = q
	an = e + i(u(bE)>>8) + 1
	goto b
z:
	at = ao + (Z - ba)
	goto A
B:
	aI = ap
	goto C
F:
	r = i(u(base.I32_ctz(bj^bi)) >> 3)
	goto e
d:
	if u(au+-1) <= u(C) {
		aJ = ab
		D = C
		goto k
	}
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	cC = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if cB != cC {
		aJ = ab
		D = C
		goto k
	}
	bp = 2
	aJ = ab + bp
	D = C + bp
k:
	if u(au) <= u(D) {
		bq = D
		goto U
	}
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bq = D + base.B2i32(cD == cE)
U:
	r = bq - l
	goto e
D:
	au = bg
	goto E
H:
	bo = 4
	ab = aa + A + bo
	C = l + A + bo
	goto d
V:
	aL = i(u(base.I32_ctz(bt^bs)) >> 3)
	goto g
J:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if bs != bt {
		goto V
	}
	bu = 4
	bv = l + r
	E = 0
W:
	bw = bv + bu + E
	if u(br) <= u(bw) {
		goto X
	}
	bx = E + 4
	by = *I(p.Add(a, base.MemoryEA(m, v(u(k+bu+E)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if by == bz {
		E = bx
		goto W
	}
	aL = i(u(base.I32_ctz(bz^by))>>3) + bx
	goto g
X:
	bA = 4
	ac = k + E + bA
	F = bv + E + bA
	goto K
S:
	cL = Fn65847(m, l0, e, c, o+12)
	a = m.M
	K = cL
	goto j
R:
	cK = Fn65846(m, l0, e, c, o+12)
	a = m.M
	K = cK
	goto j
T:
	ad = *I(p.Add(a, v(u(o))+12))
	if !(4 <= u(ad)) {
		s = e
		ay = ar
		az = q
		aA = K
		aR = ad
		goto h
	}
	if u(e) <= u(d) {
		goto l
	}
	bF = e - (ad + z)
	aw = bF + 3
	cM = base.B2i32(u(aw) < u(f))
	if u(aw) < u(f) {
		goto Y
	}
	aM = z
Z:
	if u(aw) < u(f) {
		goto aa
	}
	aN = k
ab:
	if u(aM+aw) <= u(aN) {
		goto l
	}
	ax = aM + bF + 2
	L = e + -1
	aO = K
ac:
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if cN != cO {
		goto ad
	}
	bG = aO + 1
	if u(L) <= u(d) {
		goto ae
	}
	if u(aN) < u(ax) {
		ax = ax + -1
		L = L + -1
		aO = bG
		goto ac
	}
ae:
	aP = L + 0
	aQ = bG
m:
	s = aP
	ay = q
	az = ad + -3
	aA = aQ
	aR = ad
	goto h
l:
	aP = e
	aQ = K
	goto m
Y:
	aM = bb
	goto Z
aa:
	aN = a8
	goto ab
ad:
	aP = L + 1
	aQ = aO
	goto m
a:
	cR = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = cR + t
	aV = *I(p.Add(a, v(u(l1))+4))
	if u(t) < 65536 {
		x = aV
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	cS = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (aV - cS) >> 3
	x = aV
	goto i
M:
	if u(Y) < u(d) {
		aS = d
		bS = w
		goto af
	}
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	bM = 8
	di = *J(p.Add(a, base.MemoryEA(m, v(u(d+bM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+bM)), 0, 8))) = di
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = dh
	bN = Y - d
	bO = w + bN
	if bN < 17 {
		goto ag
	}
	P = w + 16
	Q = d + 32
ah:
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(Q+-16)), 0, 8)))
	bP = 8
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(Q+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+bP)), 0, 8))) = dk
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = dj
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(Q+bP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+24)), 0, 8))) = dm
	*J(p.Add(a, base.MemoryEA(m, v(u(P+16)), 0, 8))) = dl
	bQ = 32
	bR = P + bQ
	if u(bR) < u(bO) {
		P = bR
		Q = Q + bQ
		goto ah
	}
ag:
	aS = Y
	bS = bO
af:
	if u(s) <= u(aS) {
		goto a
	}
	aT = aS
	aU = bS
ai:
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(cQ)
	bT = 1
	bU = aT + bT
	if bU != s {
		aT = bU
		aU = aU + bT
		goto ai
	}
	goto a
N:
	db = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	bI = 24
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(d+bI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+bI)), 0, 8))) = dc
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8))) = db
	if t < 33 {
		goto a
	}
	N = ae + 32
	O = d + 48
aj:
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(O+-16)), 0, 8)))
	bJ = 8
	de = *J(p.Add(a, base.MemoryEA(m, v(u(O+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+bJ)), 0, 8))) = de
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = dd
	df = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(O+bJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+24)), 0, 8))) = dg
	*J(p.Add(a, base.MemoryEA(m, v(u(N+16)), 0, 8))) = df
	bK = 32
	bL = N + bK
	if u(bL) < u(ae+t) {
		N = bL
		O = O + bK
		goto aj
	}
	goto a
Q:
	aW = aB
	aX = ay
	aY = bW
	aZ = az
	g = aW
	af = aX
	bX = aY
	aC = aZ
ak:
	ag = g - (af + z)
	if 4294967292 < u(ag-f) {
		goto n
	}
	cV = base.B2i32(u(ag) < u(f))
	if u(ag) < u(f) {
		goto al
	}
	bY = z
am:
	a0 = bY + ag
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cW != cX {
		goto n
	}
	bZ = 4
	n = g + bZ
	ah = a0 + bZ
	if u(ag) < u(f) {
		goto an
	}
	a1 = c
ao:
	b0 = n + (a1 - ah)
	if u(b0) < u(c) {
		goto ap
	}
	aD = c
aq:
	b1 = aD + -3
	if u(b1) <= u(n) {
		ai = ah
		S = n
		goto o
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b2 != b3 {
		goto ar
	}
	cv = 8
	R = 0
as:
	b4 = g + cv + R
	if u(b1) <= u(b4) {
		goto at
	}
	b5 = R + 4
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+cv+R)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	if b6 == b7 {
		R = b5
		goto as
	}
	y = i(u(base.I32_ctz(b7^b6))>>3) + b5
p:
	if ah+y != a1 {
		a5 = y
		goto au
	}
	aE = n + y
	cb = c + -3
	if u(aE) < u(cb) {
		goto av
	}
	aj = k
	V = aE
aw:
	if u(c+-1) <= u(V) {
		a3 = aj
		W = V
		goto q
	}
	c2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	c3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	if c2 != c3 {
		a3 = aj
		W = V
		goto q
	}
	cl = 2
	a3 = aj + cl
	W = V + cl
q:
	if u(c) <= u(W) {
		cm = W
		goto ax
	}
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	cm = W + base.B2i32(c4 == c5)
ax:
	a4 = cm - aE
r:
	a5 = a4 + y
au:
	if u(Y) < u(g) {
		X = bX
		goto ay
	}
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	cn = *I(p.Add(a, v(u(l1))+12))
	co = 8
	do = *J(p.Add(a, base.MemoryEA(m, v(u(g+co)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cn+co)), 0, 8))) = do
	*J(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 8))) = dn
	c6 = *I(p.Add(a, v(u(l1))+4))
	X = c6
ay:
	cp = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = cp
	c7 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 2))) = h(c7)
	cq = a5 + cp
	if u(cq) < 65536 {
		goto az
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	c8 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (X - c8) >> 3
az:
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 6, 2))) = h(cq)
	cr = X + 8
	*I(p.Add(a, v(u(l1))+4)) = cr
	aF = g + a5 + 4
	if u(aF) <= u(aq) {
		aW = aF
		aX = aC
		aY = cr
		aZ = af
		g = aW
		af = aX
		bX = aY
		aC = aZ
		goto ak
	}
	ak = aF
	al = aC
	am = af
	an = aF
	goto b
n:
	ak = g
	al = af
	am = aC
	an = g
	goto b
al:
	bY = bb
	goto am
an:
	a1 = ap
	goto ao
ar:
	y = i(u(base.I32_ctz(b3^b2)) >> 3)
	goto p
o:
	if u(aD+-1) <= u(S) {
		a2 = ai
		T = S
		goto s
	}
	cY = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	cZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	if cY != cZ {
		a2 = ai
		T = S
		goto s
	}
	b9 = 2
	a2 = ai + b9
	T = S + b9
s:
	if u(aD) <= u(T) {
		ca = T
		goto aA
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	ca = T + base.B2i32(c0 == c1)
aA:
	y = ca - n
	goto p
ap:
	aD = b0
	goto aq
at:
	b8 = 4
	ai = ah + R + b8
	S = n + R + b8
	goto o
aB:
	a4 = i(u(base.I32_ctz(cd^cc)) >> 3)
	goto r
av:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if cc != cd {
		goto aB
	}
	ce = 4
	cf = n + y
	U = 0
aC:
	cg = cf + ce + U
	if u(cb) <= u(cg) {
		goto aD
	}
	ch = U + 4
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(k+ce+U)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	if ci == cj {
		U = ch
		goto aC
	}
	a4 = i(u(base.I32_ctz(cj^ci))>>3) + ch
	goto r
aD:
	ck = 4
	aj = k + U + ck
	V = cf + U + ck
	goto aw
}
func Fn65848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cw, o, a6, a7, z, f, k, aG, ao, cx, a8, ap, a9, c, aq, Y i
	var ba, bb, bc, bd, aH, be, bf, d, ar, q, e, as, Z, cy, at, cz i
	var cA, l, aa, aI, bg, au, bh, bi, bj, A, bk, bl, bm, bn, bo, ab i
	var C, cB, cC, bp, aJ, D, cD, cE, bq, r, av, br, bs, bt, bu, bv i
	var E, bw, bx, by, bz, bA, ac, F, cF, cG, bB, aK, G, cH, cI, bC i
	var aL, bD, cJ, cK, cL, K, bE, ad, bF, aw, cM, aM, aN, ax, L, aO i
	var cN, cO, bG, aP, aQ, s, ay, az, aA, aR, t, w, bH, ae, cP, bI i
	var N, O, bJ, bK, bL, bM, bN, bO, P, Q, bP, bQ, bR, aS, bS, aT i
	var aU, cQ, bT, bU, cR, aV, cS, x, bV, cT, bW, aB, cU, g, aW, af i
	var aX, bX, aY, aC, aZ, ag, cV, bY, a0, cW, cX, bZ, n, ah, a1, b0 i
	var aD, b1, b2, b3, R, b4, b5, b6, b7, b8, ai, S, cY, cZ, b9, a2 i
	var T, c0, c1, ca, y, aE, cb, cc, cd, ce, cf, U, cg, ch, ci, cj i
	var ck, aj, V, c2, c3, cl, a3, W, c4, c5, cm, a4, a5, cn, co, c6 i
	var X, cp, c7, cq, c8, cr, aF, ak, al, am, an, cs, ct, cu, cv i
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do j
	_, _, _ = cy, cM, cV
	cw = m.G0
	o = cw - 16
	m.G0 = o
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	a7 = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	z = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, v(u(l0))+12))
	k = z + f
	aG = *I(p.Add(a, v(u(l0))+180))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 12, 4)))
	a8 = ao + cx
	ap = *I(p.Add(a, u(aG)))
	a9 = l3 + base.B2i32(l3-k == a8-ap)
	c = l3 + l4
	aq = c + -8
	if u(aq) <= u(a9) {
		cs = l3
		ct = a6
		cu = a7
		goto t
	}
	Y = c + -32
	ba = ao - ap + f
	bb = ao - ba
	bc = *I(p.Add(a, v(u(l0))+200))
	bd = 4
	if u(bd) < u(bc) {
		goto u
	}
	aH = bd
v:
	be = 6
	if u(aH) < u(be) {
		goto w
	}
	bf = be
x:
	d = l3
	ar = a6
	q = a7
	e = a9
y:
	as = e + 1
	Z = as - (q + z)
	if 4294967292 < u(Z-f) {
		goto c
	}
	cy = base.B2i32(u(Z) < u(f))
	if u(Z) < u(f) {
		goto z
	}
	at = as - q
A:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if cz != cA {
		goto c
	}
	l = e + 5
	aa = at + 4
	if u(Z) < u(f) {
		goto B
	}
	aI = c
C:
	bg = l + (aI - aa)
	if u(bg) < u(c) {
		goto D
	}
	au = c
E:
	bh = au + -3
	if u(bh) <= u(l) {
		ab = aa
		C = l
		goto d
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bi != bj {
		goto F
	}
	A = 0
G:
	bk = e + 9 + A
	if u(bh) <= u(bk) {
		goto H
	}
	bl = A + 4
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(at+8+A)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if bm == bn {
		A = bl
		goto G
	}
	r = i(u(base.I32_ctz(bn^bm))>>3) + bl
e:
	if aa+r != aI {
		bD = r
		goto I
	}
	av = l + r
	br = c + -3
	if u(av) < u(br) {
		goto J
	}
	ac = k
	F = av
K:
	if u(c+-1) <= u(F) {
		aK = ac
		G = F
		goto f
	}
	cF = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	cG = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if cF != cG {
		aK = ac
		G = F
		goto f
	}
	bB = 2
	aK = ac + bB
	G = F + bB
f:
	if u(c) <= u(G) {
		bC = G
		goto L
	}
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	bC = G + base.B2i32(cH == cI)
L:
	aL = bC - av
g:
	bD = aL + r
I:
	s = as
	ay = ar
	az = q
	aA = bD + 4
	aR = 1
h:
	t = s - d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(Y) < u(s) {
		goto M
	}
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	bH = 8
	da = *J(p.Add(a, base.MemoryEA(m, v(u(d+bH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+bH)), 0, 8))) = da
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = c9
	ae = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(t) {
		goto N
	}
	*I(p.Add(a, v(u(l1))+12)) = ae + t
	cP = *I(p.Add(a, v(u(l1))+4))
	x = cP
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = aR
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 2))) = h(t)
	bV = aA + -3
	if u(bV) < 65536 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	cT = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (x - cT) >> 3
O:
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 2))) = h(bV)
	bW = x + 8
	*I(p.Add(a, v(u(l1))+4)) = bW
	aB = s + aA
	cU = *I(p.Add(a, v(u(l0))+220))
	if cU == 0 {
		goto P
	}
	*I(p.Add(a, v(u(l0))+220)) = 0
P:
	if u(aB) <= u(aq) {
		goto Q
	}
	ak = aB
	al = ay
	am = az
	an = aB
b:
	if u(an) < u(aq) {
		d = ak
		ar = al
		q = am
		e = an
		goto y
	}
	cs = ak
	ct = al
	cu = am
t:
	*I(p.Add(a, v(u(l2))+4)) = ct
	*I(p.Add(a, u(l2))) = cu
	m.G0 = o + 16
	return c - cs
u:
	aH = bc
	goto v
w:
	bf = aH
	goto x
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = 999999999
	switch bf + -4 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	}
	cJ = Fn65849(m, l0, e, c, o+12)
	a = m.M
	K = cJ
j:
	if 3 < u(K) {
		goto T
	}
	bE = e - d
	*I(p.Add(a, v(u(l0))+220)) = base.B2i32(2047 < u(bE))
	ak = d
	al = ar
	am = q
	an = e + i(u(bE)>>8) + 1
	goto b
z:
	at = ao + (Z - ba)
	goto A
B:
	aI = ap
	goto C
F:
	r = i(u(base.I32_ctz(bj^bi)) >> 3)
	goto e
d:
	if u(au+-1) <= u(C) {
		aJ = ab
		D = C
		goto k
	}
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	cC = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if cB != cC {
		aJ = ab
		D = C
		goto k
	}
	bp = 2
	aJ = ab + bp
	D = C + bp
k:
	if u(au) <= u(D) {
		bq = D
		goto U
	}
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bq = D + base.B2i32(cD == cE)
U:
	r = bq - l
	goto e
D:
	au = bg
	goto E
H:
	bo = 4
	ab = aa + A + bo
	C = l + A + bo
	goto d
V:
	aL = i(u(base.I32_ctz(bt^bs)) >> 3)
	goto g
J:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if bs != bt {
		goto V
	}
	bu = 4
	bv = l + r
	E = 0
W:
	bw = bv + bu + E
	if u(br) <= u(bw) {
		goto X
	}
	bx = E + 4
	by = *I(p.Add(a, base.MemoryEA(m, v(u(k+bu+E)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if by == bz {
		E = bx
		goto W
	}
	aL = i(u(base.I32_ctz(bz^by))>>3) + bx
	goto g
X:
	bA = 4
	ac = k + E + bA
	F = bv + E + bA
	goto K
S:
	cL = Fn65851(m, l0, e, c, o+12)
	a = m.M
	K = cL
	goto j
R:
	cK = Fn65850(m, l0, e, c, o+12)
	a = m.M
	K = cK
	goto j
T:
	ad = *I(p.Add(a, v(u(o))+12))
	if !(4 <= u(ad)) {
		s = e
		ay = ar
		az = q
		aA = K
		aR = ad
		goto h
	}
	if u(e) <= u(d) {
		goto l
	}
	bF = e - (ad + z)
	aw = bF + 3
	cM = base.B2i32(u(aw) < u(f))
	if u(aw) < u(f) {
		goto Y
	}
	aM = z
Z:
	if u(aw) < u(f) {
		goto aa
	}
	aN = k
ab:
	if u(aM+aw) <= u(aN) {
		goto l
	}
	ax = aM + bF + 2
	L = e + -1
	aO = K
ac:
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if cN != cO {
		goto ad
	}
	bG = aO + 1
	if u(L) <= u(d) {
		goto ae
	}
	if u(aN) < u(ax) {
		ax = ax + -1
		L = L + -1
		aO = bG
		goto ac
	}
ae:
	aP = L + 0
	aQ = bG
m:
	s = aP
	ay = q
	az = ad + -3
	aA = aQ
	aR = ad
	goto h
l:
	aP = e
	aQ = K
	goto m
Y:
	aM = bb
	goto Z
aa:
	aN = a8
	goto ab
ad:
	aP = L + 1
	aQ = aO
	goto m
a:
	cR = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = cR + t
	aV = *I(p.Add(a, v(u(l1))+4))
	if u(t) < 65536 {
		x = aV
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	cS = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (aV - cS) >> 3
	x = aV
	goto i
M:
	if u(Y) < u(d) {
		aS = d
		bS = w
		goto af
	}
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	bM = 8
	di = *J(p.Add(a, base.MemoryEA(m, v(u(d+bM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+bM)), 0, 8))) = di
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = dh
	bN = Y - d
	bO = w + bN
	if bN < 17 {
		goto ag
	}
	P = w + 16
	Q = d + 32
ah:
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(Q+-16)), 0, 8)))
	bP = 8
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(Q+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+bP)), 0, 8))) = dk
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = dj
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(Q+bP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+24)), 0, 8))) = dm
	*J(p.Add(a, base.MemoryEA(m, v(u(P+16)), 0, 8))) = dl
	bQ = 32
	bR = P + bQ
	if u(bR) < u(bO) {
		P = bR
		Q = Q + bQ
		goto ah
	}
ag:
	aS = Y
	bS = bO
af:
	if u(s) <= u(aS) {
		goto a
	}
	aT = aS
	aU = bS
ai:
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))) = b(cQ)
	bT = 1
	bU = aT + bT
	if bU != s {
		aT = bU
		aU = aU + bT
		goto ai
	}
	goto a
N:
	db = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	bI = 24
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(d+bI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+bI)), 0, 8))) = dc
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8))) = db
	if t < 33 {
		goto a
	}
	N = ae + 32
	O = d + 48
aj:
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(O+-16)), 0, 8)))
	bJ = 8
	de = *J(p.Add(a, base.MemoryEA(m, v(u(O+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+bJ)), 0, 8))) = de
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = dd
	df = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(O+bJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N+24)), 0, 8))) = dg
	*J(p.Add(a, base.MemoryEA(m, v(u(N+16)), 0, 8))) = df
	bK = 32
	bL = N + bK
	if u(bL) < u(ae+t) {
		N = bL
		O = O + bK
		goto aj
	}
	goto a
Q:
	aW = aB
	aX = ay
	aY = bW
	aZ = az
	g = aW
	af = aX
	bX = aY
	aC = aZ
ak:
	ag = g - (af + z)
	if 4294967292 < u(ag-f) {
		goto n
	}
	cV = base.B2i32(u(ag) < u(f))
	if u(ag) < u(f) {
		goto al
	}
	bY = z
am:
	a0 = bY + ag
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cW != cX {
		goto n
	}
	bZ = 4
	n = g + bZ
	ah = a0 + bZ
	if u(ag) < u(f) {
		goto an
	}
	a1 = c
ao:
	b0 = n + (a1 - ah)
	if u(b0) < u(c) {
		goto ap
	}
	aD = c
aq:
	b1 = aD + -3
	if u(b1) <= u(n) {
		ai = ah
		S = n
		goto o
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b2 != b3 {
		goto ar
	}
	cv = 8
	R = 0
as:
	b4 = g + cv + R
	if u(b1) <= u(b4) {
		goto at
	}
	b5 = R + 4
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+cv+R)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	if b6 == b7 {
		R = b5
		goto as
	}
	y = i(u(base.I32_ctz(b7^b6))>>3) + b5
p:
	if ah+y != a1 {
		a5 = y
		goto au
	}
	aE = n + y
	cb = c + -3
	if u(aE) < u(cb) {
		goto av
	}
	aj = k
	V = aE
aw:
	if u(c+-1) <= u(V) {
		a3 = aj
		W = V
		goto q
	}
	c2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	c3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	if c2 != c3 {
		a3 = aj
		W = V
		goto q
	}
	cl = 2
	a3 = aj + cl
	W = V + cl
q:
	if u(c) <= u(W) {
		cm = W
		goto ax
	}
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	cm = W + base.B2i32(c4 == c5)
ax:
	a4 = cm - aE
r:
	a5 = a4 + y
au:
	if u(Y) < u(g) {
		X = bX
		goto ay
	}
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	cn = *I(p.Add(a, v(u(l1))+12))
	co = 8
	do = *J(p.Add(a, base.MemoryEA(m, v(u(g+co)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cn+co)), 0, 8))) = do
	*J(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 8))) = dn
	c6 = *I(p.Add(a, v(u(l1))+4))
	X = c6
ay:
	cp = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = cp
	c7 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 2))) = h(c7)
	cq = a5 + cp
	if u(cq) < 65536 {
		goto az
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	c8 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (X - c8) >> 3
az:
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 6, 2))) = h(cq)
	cr = X + 8
	*I(p.Add(a, v(u(l1))+4)) = cr
	aF = g + a5 + 4
	if u(aF) <= u(aq) {
		aW = aF
		aX = aC
		aY = cr
		aZ = af
		g = aW
		af = aX
		bX = aY
		aC = aZ
		goto ak
	}
	ak = aF
	al = aC
	am = af
	an = aF
	goto b
n:
	ak = g
	al = af
	am = aC
	an = g
	goto b
al:
	bY = bb
	goto am
an:
	a1 = ap
	goto ao
ar:
	y = i(u(base.I32_ctz(b3^b2)) >> 3)
	goto p
o:
	if u(aD+-1) <= u(S) {
		a2 = ai
		T = S
		goto s
	}
	cY = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	cZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	if cY != cZ {
		a2 = ai
		T = S
		goto s
	}
	b9 = 2
	a2 = ai + b9
	T = S + b9
s:
	if u(aD) <= u(T) {
		ca = T
		goto aA
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	ca = T + base.B2i32(c0 == c1)
aA:
	y = ca - n
	goto p
ap:
	aD = b0
	goto aq
at:
	b8 = 4
	ai = ah + R + b8
	S = n + R + b8
	goto o
aB:
	a4 = i(u(base.I32_ctz(cd^cc)) >> 3)
	goto r
av:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if cc != cd {
		goto aB
	}
	ce = 4
	cf = n + y
	U = 0
aC:
	cg = cf + ce + U
	if u(cb) <= u(cg) {
		goto aD
	}
	ch = U + 4
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(k+ce+U)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	if ci == cj {
		U = ch
		goto aC
	}
	a4 = i(u(base.I32_ctz(cj^ci))>>3) + ch
	goto r
aD:
	ck = 4
	aj = k + U + ck
	V = cf + U + ck
	goto aw
}
func Fn65856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, x, d, c, bn, aj, N, ak, bo, al, am, an, O, y, z, bp i
	var A, l, C, ao, ap, aq, ar, P, as, at, au, Q, av, aw, bq, br i
	var R, S, e, ax, ay, az, aA, aB, aC, T, bs, D, aD, aE, E, V i
	var W, bt, bu, n, aF, aG, aH, X, aI, aJ, aK, Y, aL, aM, aN, bv i
	var o, aO, bw, aP, F, q, Z, bx, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, r, aa, aZ, a0, a1, G, ab, s, a2, a3, ac, a4, a5, a6, a7 i
	var a8, ad, f, ae, af, by, bz, a9, ba, K, bb, ag, bc, bd, be, g i
	var t, bA, bB, bf, h, ah, bC, bD, bg, k, L, bh, ai i
	var bi, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bj, bk, w j
	var bl j
	bm = m.G0
	x = bm - 256
	m.G0 = x
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aj = i(1) << (uint(bn) % 32)
	N = *I(p.Add(a, v(u(l0))+16))
	if u(aj) < u(c-N) {
		goto g
	}
	ak = N
h:
	bo = *I(p.Add(a, v(u(l0))+24))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	am = 4
	if u(al) < u(am) {
		goto i
	}
	an = am
j:
	bi = *J(p.Add(a, v(u(l0))+80))
	O = *I(p.Add(a, v(u(l0))+36))
	y = *I(p.Add(a, v(u(l0))+40))
	z = *I(p.Add(a, v(u(l0))+92))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if bp != 0 {
		goto k
	}
	A = l0 + 44
	l = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-l) {
		goto l
	}
	E = l
	V = y
	W = z
b:
	if u(c) <= u(E) {
		goto m
	}
	bt = *I(p.Add(a, v(u(l0))+4))
	bu = *I(p.Add(a, v(u(l0))+36))
	n = E
n:
	aF = A + n&7<<2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(bt+8+n)), 0, 8)))
	bL = *J(p.Add(a, v(u(l0))+80))
	bM = j(v(bK*-3523014627271114752^bL) >> (uint(base.I64_extend_i32_u(56-bu)) % 64))
	*U(p.Add(a, u(aF))) = u(bM)
	aH = i(u(aG)>>4) & 268435440
	X = V + aH
	aI = 15
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aJ&aI == 1 {
		goto o
	}
	aK = 0
p:
	Y = aK + (aJ+-1)&15
	*B(p.Add(a, u(X))) = b(Y)
	*B(p.Add(a, base.MemoryEA(m, v(u(X+Y)), 0, 1))) = b(aG)
	aL = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(W+aH<<(uint(aL)%32)+Y<<(uint(aL)%32))), 0, 4))) = n
	aM = n + 1
	if u(aM) < u(c) {
		n = aM
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+28)) = c
	aN = A + c&7<<2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	bO = j(v(bN*-3523014627271114752^bi) >> (uint(base.I64_extend_i32_u(56-O)) % 64))
	*U(p.Add(a, u(aN))) = u(bO)
	o = bv
q:
	if bo != 0 {
		goto r
	}
	aO = ak
s:
	bw = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = bw + o
	aP = i(u(o)>>4) & 268435440
	F = y + aP
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	Z = 20
	bj = 0
t:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(F+Z+-8)), 0, 4)))
	aQ = bx ^ o&255*16843009
	aR = -2139062144
	bk = bj<<4 | base.I64_extend_i32_u(i(u((aQ|aR+-16843009|aQ)&aR*2113665)>>28))
	aS = Z + -4
	if 7 < u(aS) {
		Z = aS
		bj = bk
		goto t
	}
	aT = z + aP<<2
	aU = base.I32_wrap_i64(bk)
	aV = 65535
	if aU&aV == aV {
		s = 0
		goto a
	}
	aW = aU ^ -1
	aX = 15
	aY = 0
	r = aY
	w = base.I64_extend_i32_u(i(j(i(u(aW&65535)>>(uint(q&aX)%32)))|j(aW<<(uint((aY-q)&aX)%32)))) & 65535
	aa = i(1) << (uint(an) % 32)
u:
	if w == 0 {
		goto v
	}
	aZ = base.I32_ctz(base.I32_wrap_i64(w))
w:
	a0 = (aZ + q) & 15
	if a0 == 0 {
		G = r
		ab = aa
		goto x
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aT+a0<<2)), 0, 4)))
	if u(a1) < u(aO) {
		s = r
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+r<<2)), 0, 4))) = a1
	G = r + 1
	ab = aa + -1
x:
	bl = (w + -1) & w
	if bl == 0 {
		s = G
		goto a
	}
	if ab != 0 {
		r = G
		w = bl
		aa = ab
		goto u
	}
	s = G
a:
	a2 = 15
	if q&a2 == 1 {
		goto y
	}
	a3 = 0
z:
	ac = a3 + (q+-1)&15
	*B(p.Add(a, u(F))) = b(ac)
	*B(p.Add(a, base.MemoryEA(m, v(u(F+ac)), 0, 1))) = b(o)
	a4 = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = a4 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aT+ac<<2)), 0, 4))) = a4
	if s != 0 {
		goto A
	}
	ai = 3
c:
	m.G0 = x + 256
	return ai
g:
	ak = c - aj
	goto h
i:
	an = al
	goto j
k:
	*I(p.Add(a, v(u(l0))+28)) = c
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = base.I32_wrap_i64(j(v(bP*-3523014627271114752^bi) >> (uint(base.I64_extend_i32_u(56-O)) % 64)))
	goto q
l:
	if 4294967199 < u(l) {
		R = y
		S = z
		goto B
	}
	C = 0
C:
	ao = l + C
	ap = A + ao&7<<2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+l+C)), 0, 8)))
	bF = *J(p.Add(a, v(u(l0))+80))
	bG = j(v(bE*-3523014627271114752^bF) >> (uint(base.I64_extend_i32_u(56-O)) % 64))
	*U(p.Add(a, u(ap))) = u(bG)
	ar = i(u(aq)>>4) & 268435440
	P = y + ar
	as = 15
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if at&as == 1 {
		goto D
	}
	au = 0
E:
	Q = au + (at+-1)&15
	*B(p.Add(a, u(P))) = b(Q)
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(aq)
	av = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(z+ar<<(uint(av)%32)+Q<<(uint(av)%32))), 0, 4))) = ao
	aw = C + 1
	if aw != 96 {
		C = aw
		goto C
	}
	bq = *I(p.Add(a, v(u(l0))+40))
	br = *I(p.Add(a, v(u(l0))+92))
	R = bq
	S = br
B:
	e = c + -32
	ax = 1
	ay = l1 + ax
	az = d + e
	aA = ay - az + ax
	aB = 8
	if u(aA) < u(aB) {
		goto F
	}
	aC = aB
G:
	if u(ay) < u(az) {
		goto H
	}
	T = aC
I:
	if u(e+T) <= u(e) {
		E = e
		V = R
		W = S
		goto b
	}
	bs = *I(p.Add(a, v(u(l0))+36))
	bH = *J(p.Add(a, v(u(l0))+80))
	D = e
	aD = T
J:
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8)))
	bJ = j(v(bI*-3523014627271114752^bH) >> (uint(base.I64_extend_i32_u(56-bs)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(A+D&7<<2)), 0, 4))) = u(bJ)
	aE = aD + -1
	if aE != 0 {
		D = D + 1
		aD = aE
		goto J
	}
	E = e
	V = R
	W = S
	goto b
D:
	au = as
	goto E
F:
	aC = aA
	goto G
H:
	T = 0
	goto I
o:
	aK = aI
	goto p
r:
	aO = N
	goto s
v:
	aZ = 0
	goto w
y:
	a3 = a2
	goto z
A:
	a5 = -3
	a6 = 4
	a7 = 3
	a8 = l2 + a5
	ad = 0
	f = a7
K:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(x+ad<<2)), 0, 4)))
	af = d + ae
	by = *I(p.Add(a, base.MemoryEA(m, v(u(af+f+-3)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1+a5+f)), 0, 4)))
	if by != bz {
		L = f
		goto d
	}
	if u(l1) < u(a8) {
		goto L
	}
	g = l1
	t = af
M:
	if u(l2+-1) <= u(g) {
		h = g
		ah = t
		goto e
	}
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if bA != bB {
		h = g
		ah = t
		goto e
	}
	bf = 2
	h = g + bf
	ah = t + bf
e:
	if u(l2) <= u(h) {
		bg = h
		goto N
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	bg = h + base.B2i32(bC == bD)
N:
	k = bg - l1
f:
	if u(k) <= u(f) {
		L = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + a7 - ae
	if l1+k == l2 {
		ai = k
		goto c
	}
	L = k
d:
	bh = ad + 1
	if bh != s {
		ad = bh
		f = L
		goto K
	}
	ai = L
	goto c
L:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a9 != ba {
		goto O
	}
	K = 0
P:
	bb = d + a6 + ae + K
	ag = l1 + a6 + K
	if u(a8) <= u(ag) {
		g = ag
		t = bb
		goto M
	}
	bc = K + 4
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bd == be {
		K = bc
		goto P
	}
	k = i(u(base.I32_ctz(be^bd))>>3) + bc
	goto f
O:
	k = i(u(base.I32_ctz(ba^a9)) >> 3)
	goto f
}
func Fn65859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, x, d, c, bn, aj, N, ak, bo, al, am, an, O, y, z, bp i
	var A, l, C, ao, ap, aq, ar, P, as, at, au, Q, av, aw, bq, br i
	var R, S, e, ax, ay, az, aA, aB, aC, T, bs, D, aD, aE, E, V i
	var W, bt, bu, n, aF, aG, aH, X, aI, aJ, aK, Y, aL, aM, aN, bv i
	var o, aO, bw, aP, F, q, Z, bx, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, r, aa, aZ, a0, a1, G, ab, s, a2, a3, ac, a4, a5, a6, a7 i
	var a8, ad, f, ae, af, by, bz, a9, ba, K, bb, ag, bc, bd, be, g i
	var t, bA, bB, bf, h, ah, bC, bD, bg, k, L, bh, ai i
	var bi, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bj, bk, w j
	var bl j
	bm = m.G0
	x = bm - 256
	m.G0 = x
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aj = i(1) << (uint(bn) % 32)
	N = *I(p.Add(a, v(u(l0))+16))
	if u(aj) < u(c-N) {
		goto g
	}
	ak = N
h:
	bo = *I(p.Add(a, v(u(l0))+24))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	am = 4
	if u(al) < u(am) {
		goto i
	}
	an = am
j:
	bi = *J(p.Add(a, v(u(l0))+80))
	O = *I(p.Add(a, v(u(l0))+36))
	y = *I(p.Add(a, v(u(l0))+40))
	z = *I(p.Add(a, v(u(l0))+92))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if bp != 0 {
		goto k
	}
	A = l0 + 44
	l = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-l) {
		goto l
	}
	E = l
	V = y
	W = z
b:
	if u(c) <= u(E) {
		goto m
	}
	bt = *I(p.Add(a, v(u(l0))+4))
	bu = *I(p.Add(a, v(u(l0))+36))
	n = E
n:
	aF = A + n&7<<2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(bt+8+n)), 0, 8)))
	bL = *J(p.Add(a, v(u(l0))+80))
	bM = j(v(bK*-3523014627193847808^bL) >> (uint(base.I64_extend_i32_u(56-bu)) % 64))
	*U(p.Add(a, u(aF))) = u(bM)
	aH = i(u(aG)>>4) & 268435440
	X = V + aH
	aI = 15
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if aJ&aI == 1 {
		goto o
	}
	aK = 0
p:
	Y = aK + (aJ+-1)&15
	*B(p.Add(a, u(X))) = b(Y)
	*B(p.Add(a, base.MemoryEA(m, v(u(X+Y)), 0, 1))) = b(aG)
	aL = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(W+aH<<(uint(aL)%32)+Y<<(uint(aL)%32))), 0, 4))) = n
	aM = n + 1
	if u(aM) < u(c) {
		n = aM
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+28)) = c
	aN = A + c&7<<2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 8)))
	bO = j(v(bN*-3523014627193847808^bi) >> (uint(base.I64_extend_i32_u(56-O)) % 64))
	*U(p.Add(a, u(aN))) = u(bO)
	o = bv
q:
	if bo != 0 {
		goto r
	}
	aO = ak
s:
	bw = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = bw + o
	aP = i(u(o)>>4) & 268435440
	F = y + aP
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	Z = 20
	bj = 0
t:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(F+Z+-8)), 0, 4)))
	aQ = bx ^ o&255*16843009
	aR = -2139062144
	bk = bj<<4 | base.I64_extend_i32_u(i(u((aQ|aR+-16843009|aQ)&aR*2113665)>>28))
	aS = Z + -4
	if 7 < u(aS) {
		Z = aS
		bj = bk
		goto t
	}
	aT = z + aP<<2
	aU = base.I32_wrap_i64(bk)
	aV = 65535
	if aU&aV == aV {
		s = 0
		goto a
	}
	aW = aU ^ -1
	aX = 15
	aY = 0
	r = aY
	w = base.I64_extend_i32_u(i(j(i(u(aW&65535)>>(uint(q&aX)%32)))|j(aW<<(uint((aY-q)&aX)%32)))) & 65535
	aa = i(1) << (uint(an) % 32)
u:
	if w == 0 {
		goto v
	}
	aZ = base.I32_ctz(base.I32_wrap_i64(w))
w:
	a0 = (aZ + q) & 15
	if a0 == 0 {
		G = r
		ab = aa
		goto x
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aT+a0<<2)), 0, 4)))
	if u(a1) < u(aO) {
		s = r
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+r<<2)), 0, 4))) = a1
	G = r + 1
	ab = aa + -1
x:
	bl = (w + -1) & w
	if bl == 0 {
		s = G
		goto a
	}
	if ab != 0 {
		r = G
		w = bl
		aa = ab
		goto u
	}
	s = G
a:
	a2 = 15
	if q&a2 == 1 {
		goto y
	}
	a3 = 0
z:
	ac = a3 + (q+-1)&15
	*B(p.Add(a, u(F))) = b(ac)
	*B(p.Add(a, base.MemoryEA(m, v(u(F+ac)), 0, 1))) = b(o)
	a4 = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = a4 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aT+ac<<2)), 0, 4))) = a4
	if s != 0 {
		goto A
	}
	ai = 3
c:
	m.G0 = x + 256
	return ai
g:
	ak = c - aj
	goto h
i:
	an = al
	goto j
k:
	*I(p.Add(a, v(u(l0))+28)) = c
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = base.I32_wrap_i64(j(v(bP*-3523014627193847808^bi) >> (uint(base.I64_extend_i32_u(56-O)) % 64)))
	goto q
l:
	if 4294967199 < u(l) {
		R = y
		S = z
		goto B
	}
	C = 0
C:
	ao = l + C
	ap = A + ao&7<<2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(d+8+l+C)), 0, 8)))
	bF = *J(p.Add(a, v(u(l0))+80))
	bG = j(v(bE*-3523014627193847808^bF) >> (uint(base.I64_extend_i32_u(56-O)) % 64))
	*U(p.Add(a, u(ap))) = u(bG)
	ar = i(u(aq)>>4) & 268435440
	P = y + ar
	as = 15
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if at&as == 1 {
		goto D
	}
	au = 0
E:
	Q = au + (at+-1)&15
	*B(p.Add(a, u(P))) = b(Q)
	*B(p.Add(a, base.MemoryEA(m, v(u(P+Q)), 0, 1))) = b(aq)
	av = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(z+ar<<(uint(av)%32)+Q<<(uint(av)%32))), 0, 4))) = ao
	aw = C + 1
	if aw != 96 {
		C = aw
		goto C
	}
	bq = *I(p.Add(a, v(u(l0))+40))
	br = *I(p.Add(a, v(u(l0))+92))
	R = bq
	S = br
B:
	e = c + -32
	ax = 1
	ay = l1 + ax
	az = d + e
	aA = ay - az + ax
	aB = 8
	if u(aA) < u(aB) {
		goto F
	}
	aC = aB
G:
	if u(ay) < u(az) {
		goto H
	}
	T = aC
I:
	if u(e+T) <= u(e) {
		E = e
		V = R
		W = S
		goto b
	}
	bs = *I(p.Add(a, v(u(l0))+36))
	bH = *J(p.Add(a, v(u(l0))+80))
	D = e
	aD = T
J:
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8)))
	bJ = j(v(bI*-3523014627193847808^bH) >> (uint(base.I64_extend_i32_u(56-bs)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(A+D&7<<2)), 0, 4))) = u(bJ)
	aE = aD + -1
	if aE != 0 {
		D = D + 1
		aD = aE
		goto J
	}
	E = e
	V = R
	W = S
	goto b
D:
	au = as
	goto E
F:
	aC = aA
	goto G
H:
	T = 0
	goto I
o:
	aK = aI
	goto p
r:
	aO = N
	goto s
v:
	aZ = 0
	goto w
y:
	a3 = a2
	goto z
A:
	a5 = -3
	a6 = 4
	a7 = 3
	a8 = l2 + a5
	ad = 0
	f = a7
K:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(x+ad<<2)), 0, 4)))
	af = d + ae
	by = *I(p.Add(a, base.MemoryEA(m, v(u(af+f+-3)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1+a5+f)), 0, 4)))
	if by != bz {
		L = f
		goto d
	}
	if u(l1) < u(a8) {
		goto L
	}
	g = l1
	t = af
M:
	if u(l2+-1) <= u(g) {
		h = g
		ah = t
		goto e
	}
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if bA != bB {
		h = g
		ah = t
		goto e
	}
	bf = 2
	h = g + bf
	ah = t + bf
e:
	if u(l2) <= u(h) {
		bg = h
		goto N
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	bg = h + base.B2i32(bC == bD)
N:
	k = bg - l1
f:
	if u(k) <= u(f) {
		L = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + a7 - ae
	if l1+k == l2 {
		ai = k
		goto c
	}
	L = k
d:
	bh = ad + 1
	if bh != s {
		ad = bh
		f = L
		goto K
	}
	ai = L
	goto c
L:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a9 != ba {
		goto O
	}
	K = 0
P:
	bb = d + a6 + ae + K
	ag = l1 + a6 + K
	if u(a8) <= u(ag) {
		g = ag
		t = bb
		goto M
	}
	bc = K + 4
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if bd == be {
		K = bc
		goto P
	}
	k = i(u(base.I32_ctz(be^bd))>>3) + bc
	goto f
O:
	k = i(u(base.I32_ctz(ba^a9)) >> 3)
	goto f
}
