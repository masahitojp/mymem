package p108

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p107"
	"sync/atomic"
	p "unsafe"
)

func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aR, e, ai, n, aj, aS, aT, aU, ak, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, al, am, d, a3, an, a4, a5, a6, y, a7, ao, a8, a9, ba, bb i
	var ap, bc, bd, aq, be, ar, as, z, A, bf, bg, C, o, bh, bi, D i
	var at, bj, bk, bl, E, bm, b, bn, bo, bp, F, bq, G, br, au, H i
	var bs, bt, bu, bv, K, L, bw, av, N, bx, by, bz, bA, O, bB, bC i
	var P, bD, Q, bE, R, aw, bF, ax, bG, bH, bI, bJ, ay, bK, az, bL i
	var bM, aA, bN, bO, bP, aB, bQ, S, g, T, U, bR, bS, bT, q, bU i
	var bV, r, bW, bX, aC, bY, bZ, b0, b1, b2, b3, V, b4, b5, b6, b7 i
	var b8, b9, W, ca, cb, cc, cd, X, ce, Y, cf, cg, ch, ci, cj, ck i
	var cl, Z, cm, cn, co, aa, cp, cq, cr, aD, cs, aE, ct, cu, cv, cw i
	var cx, aF, cy, cz, cA, cB, ab, cC, cD, cE, cF, cG, cH, cI, cJ, cK i
	var cL, cM, cN, cO, aG, cP, cQ, aH, cR, aI, aJ, aK, cS, cT, cU, ac i
	var s, ad, cV, aL, cW, cX, aM, ae, cY, cZ, af, h, c0, c1, c2, aN i
	var c3, l, c4, c5, t, c6, c7, c8, c9, da, db, dc, dd, aO, w, ag i
	var de, df, dg, dh, di, dj, dk, dl, aP, dm, dn, aQ, do, x, dp, dq i
	var dr, ds, dt, du, ah, dv, dw, c i
	var f j
	_, _, _, _, _, _, _, _, _, _, _ = a1, bg, bG, b6, cu, cF, cK, cN, c5, di, dk
	aR = m.G0
	e = aR - 144
	m.G0 = e
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 14759144, 4)))
	if -1 < ai {
		al = ai
		goto j
	}
	n = 0
	aj = Fn3570(m, 10, n, n, n, n, 1091)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aj != -1 {
		goto q
	}
	Fn2571(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn2573(m, 524883, 213, 33889)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ak = 0
	Fn2574(m, 38, 144, ak, ak)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
f:
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 524883, 295, 304960)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 38, 112, E, E)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = E
b:
	m.G0 = e + 144
	return c
k:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if bn == 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2573(m, 524883, 301, 304960)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 38, 100, F, F)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = F
	goto b
j:
	am = Fn3572(m, l0+88, al)
	a = m.M
	if am != 0 {
		b = am
		goto k
	}
	d = Fn3731(m, 44, 524883, 159)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	an = Fn4780(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = an
	if an != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn2573(m, 524883, 166, 33868)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 38, 524303, y, y)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	C = y
	o = d
l:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	Fn4778(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	D = C
	at = o
t:
	Fn3734(m, at, 524883, 193)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if D != 0 {
		b = D
		goto k
	}
	goto f
q:
	aW = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	aY = Fn9564(m, aX)
	a = m.M
	if base.B2i32(aY == aW) == 0 {
		goto f
	}
	aZ = *I(p.Add(a, k[0]))
	if -1 < aZ {
		goto u
	}
	*I(p.Add(a, k[0])) = aj
u:
	a0 = *I(p.Add(a, k[1]))
	a1 = Fn9562(m, a0)
	a = m.M
	a2 = *I(p.Add(a, k[0]))
	al = a2
	goto j
a:
	return 0
s:
	*I(p.Add(a, v(u(d))+36)) = 1
	*I(p.Add(a, v(u(d))+32)) = 394907
	*I(p.Add(a, v(u(d))+28)) = 320695
	ao = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	a9 = Fn9564(m, a8)
	a = m.M
	if base.B2i32(a9 == ao) == 0 {
		C = ao
		o = d
		goto l
	}
	ba = 0
	bb = *I(p.Add(a, k[0]))
	ap = Fn3572(m, l0+88, bb)
	a = m.M
	if ap != 0 {
		z = ap
		A = d
		goto v
	}
	bc = 0
	bd = *I(p.Add(a, k[0]))
	aq = Fn2442(m, l0, bd, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if aq != 0 {
		goto w
	}
	ar = bc
x:
	if aq != 0 {
		goto y
	}
	as = d
z:
	z = ar
	A = as
v:
	bf = *I(p.Add(a, k[1]))
	bg = Fn9562(m, bf)
	a = m.M
	if A == 0 {
		D = z
		at = ba
		goto t
	}
	C = z
	o = A
	goto l
w:
	ar = d
	goto x
y:
	as = 0
	goto z
r:
	switch l1 + -200 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	default:
	}
	Fn2571(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn2573(m, 524883, 364, 304960)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 38, 119, aa, aa)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	c = aa
	goto b
m:
	cq = *I(p.Add(a, u(b)))
	cr = *I(p.Add(a, v(u(b))+32))
	aD = Fn1827(m, cq, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = aD
	if aD != 0 {
		goto H
	}
	aE = 0
	*I(p.Add(a, v(u(b))+8)) = aE
	ct = *I(p.Add(a, u(b)))
	cu = Fn1823(m, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 0
	Fn2571(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn2573(m, 524883, 440, 488313)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aF = 0
	Fn2574(m, 38, 104, aF, aF)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	c = aE
	goto b
I:
	Fn3734(m, Y, 524883, 355)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn2573(m, 524883, 356, 304960)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 38, 524303, Z, Z)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	c = Z
	goto b
c:
	c = 1
	goto b
F:
	if l3 == 0 {
		goto J
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if cb != 0 {
		goto K
	}
J:
	Fn2571(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn2573(m, 524883, 347, 304960)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 38, 143, X, X)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	c = X
	goto b
E:
	if u(l2) < 3 {
		goto L
	}
	Fn2571(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn2573(m, 524883, 339, 304960)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 38, 143, W, W)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c = W
	goto b
G:
	Q = Fn1821(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = Q
	R = 0
	if Q == R {
		c = R
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if aw != 0 {
		az = aw
		goto M
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if bF == 0 {
		c = R
		goto b
	}
	ax = 2
	bG = Fn1826(m, Q, ax, ax, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, u(b)))
	bJ = *I(p.Add(a, v(u(b))+20))
	ay = Fn1830(m, bI, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = ay
	az = ay
M:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if bL == 2 {
		goto N
	}
	bM = *I(p.Add(a, u(b)))
	aA = 0
	bN = Fn1824(m, bM, az, aA, aA)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto m
	}
	bP = *I(p.Add(a, v(u(b))+36))
	if bP == 0 {
		goto d
	}
N:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if aB != 0 {
		goto O
	}
	S = -1
P:
	if S < 1 {
		goto d
	}
	g = 0
Q:
	if S == g {
		goto d
	}
	T = *I(p.Add(a, v(u(b))+40))
	U = 0
	if T == U {
		q = U
		goto g
	}
	if g < 0 {
		q = U
		goto g
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if bR <= g {
		q = 0
		goto g
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS+g<<2)), 0, 4)))
	q = bT
g:
	bU = *I(p.Add(a, u(b)))
	bV = *I(p.Add(a, v(u(b))+12))
	r = Fn1829(m, bU, bV, q)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	bX = *I(p.Add(a, u(b)))
	aC = 0
	bY = Fn1824(m, bX, r, aC, aC)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto R
	}
	Fn3734(m, r, 524883, 384)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto m
D:
	if u(l2) < 3 {
		goto S
	}
	Fn2571(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn2573(m, 524883, 330, 304960)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 38, 143, P, P)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c = P
	goto b
C:
	L = 0
	if l3 == L {
		N = L
		goto T
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if bw != 0 {
		goto U
	}
	av = 0
V:
	N = av
T:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn3734(m, bx, 524883, 322)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if N == 0 {
		O = L
		goto W
	}
	bz = Fn3747(m, N, 524883, 324)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	O = bz
W:
	*I(p.Add(a, v(u(b))+20)) = O
	c = base.B2i32(O != 0)
	goto b
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = base.B2i32(l2 != 0)
	goto c
A:
	G = 0
	if l3 == G {
		H = G
		goto X
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if br != 0 {
		goto Y
	}
	au = 0
Z:
	H = au
X:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn3734(m, bs, 524883, 309)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if H == 0 {
		K = G
		goto aa
	}
	bu = Fn3747(m, H, 524883, 311)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	K = bu
aa:
	*I(p.Add(a, v(u(b))+12)) = K
	c = base.B2i32(K != 0)
	goto b
Y:
	au = l3
	goto Z
U:
	av = l3
	goto V
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l2
	goto c
d:
	Fn2571(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn2573(m, 524883, 429, 488313)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 38, 132, V, V)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, u(b)))
	b6 = Fn1823(m, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 0
	c = V
	goto b
O:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	S = bQ
	goto P
R:
	Fn3734(m, r, 524883, 387)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	g = g + 1
	goto Q
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l2
	goto c
K:
	Y = Fn3747(m, l3, 524883, 351)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if Y == 0 {
		c = 0
		goto b
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	ch = Fn4792(m, cg, Y)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto I
	}
	goto c
H:
	cz = *I(p.Add(a, v(u(b))+16))
	if cz != 0 {
		goto n
	}
	cA = *I(p.Add(a, u(b)))
	cB = *I(p.Add(a, v(u(b))+28))
	ab = Fn1827(m, cA, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = ab
	if ab == 0 {
		goto o
	}
	cD = m.T0[ab].(func(*base.Module, i) i)(m, 196608)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if u(cD) < 196608 {
		goto o
	}
	cF = Fn2576(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *I(p.Add(a, u(b)))
	cI = Fn1827(m, cH, 456073)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn2578(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cI == 0 {
		goto n
	}
o:
	*J(p.Add(a, v(u(b))+4)) = 0
	cM = *I(p.Add(a, u(b)))
	cN = Fn1823(m, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aG = 0
	*I(p.Add(a, u(b))) = aG
	Fn2571(m)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn2573(m, 524883, 465, 488313)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aH = 0
	Fn2574(m, 38, 145, aH, aH)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	c = aG
	goto b
n:
	base.MemoryCopy(m, e+28, l0, i(116))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 17636772
	aI = e + 16
	aJ = e + 20
	aK = e + 24
	if aI == 0 {
		goto ab
	}
	cS = *I(p.Add(a, base.MemoryEA(m, 0, 14759152, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = cS
ab:
	if aJ == 0 {
		goto ac
	}
	cT = *I(p.Add(a, base.MemoryEA(m, 0, 14759156, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = cT
ac:
	if aK == 0 {
		goto ad
	}
	cU = *I(p.Add(a, base.MemoryEA(m, 0, 14759160, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = cU
ad:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = ac
	f = 0
	*J(p.Add(a, v(u(l0))+72)) = f
	*I(p.Add(a, v(u(l0))+32)) = ac
	*J(p.Add(a, v(u(l0))+24)) = f
	*J(p.Add(a, u(l0))) = f
	*J(p.Add(a, v(u(l0))+44)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = f
	s = *I(p.Add(a, v(u(b))+8))
	ad = 0
	if l0 == ad {
		t = ad
		goto h
	}
	cV = *I(p.Add(a, v(u(l0))+112))
	if s|cV == 0 {
		t = ad
		goto h
	}
	aL = 0
	cW = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	cX = Fn4027(m, cW)
	a = m.M
	if cX == aL {
		t = aL
		goto h
	}
	if s == 0 {
		goto p
	}
	aM = 17636776
ae:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if ae == 0 {
		goto af
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 112, 4)))
	if cY != s {
		aM = ae + 100
		goto ae
	}
ag:
	l = 0
e:
	c4 = *I(p.Add(a, k[1]))
	c5 = Fn4028(m, c4)
	a = m.M
	t = l
h:
	if t == 0 {
		goto ah
	}
	c6 = *I(p.Add(a, v(u(b))+20))
	c7 = *I(p.Add(a, v(u(b))+8))
	c8 = m.T0[c7].(func(*base.Module, i, i, i) i)(m, l0, c6, e+12)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		goto ai
	}
ah:
	if l0 == 0 {
		goto i
	}
	da = *I(p.Add(a, v(u(l0))+112))
	if da == 0 {
		goto i
	}
	db = 0
	dc = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	dd = Fn4027(m, dc)
	a = m.M
	if dd == db {
		goto i
	}
	aO = 0
	*I(p.Add(a, v(u(l0))+112)) = aO
	w = *I(p.Add(a, v(u(l0))+104))
	ag = *I(p.Add(a, v(u(l0))+108))
	if ag == aO {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 104, 4))) = w
aj:
	if w == 0 {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 108, 4))) = ag
ak:
	de = *I(p.Add(a, base.MemoryEA(m, 0, 17636776, 4)))
	if de != l0 {
		goto al
	}
	df = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, k[2])) = df
al:
	dg = *I(p.Add(a, base.MemoryEA(m, 0, 17636780, 4)))
	if dg != l0 {
		goto am
	}
	*I(p.Add(a, k[3])) = w
am:
	dh = *I(p.Add(a, k[1]))
	di = Fn4028(m, dh)
	a = m.M
i:
	*J(p.Add(a, v(u(b))+4)) = 0
	dj = *I(p.Add(a, u(b)))
	dk = Fn1823(m, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aP = 0
	*I(p.Add(a, u(b))) = aP
	Fn2571(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn2573(m, 524883, 498, 488313)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aQ = 0
	Fn2574(m, 38, 109, aQ, aQ)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.MemoryCopy(m, l0, e+28, i(116))
	c = aP
	goto b
ai:
	x = 1
	dp = *I(p.Add(a, v(u(b))+24))
	if dp < x {
		c = x
		goto b
	}
	dq = Fn2458(m, l0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		c = x
		goto b
	}
	ds = *I(p.Add(a, v(u(b))+24))
	if ds < 2 {
		goto an
	}
	Fn2571(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn2573(m, 524883, 514, 488313)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ah = 0
	Fn2574(m, 38, 103, ah, ah)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	c = ah
	goto b
p:
	af = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17636780, 4)))
	c0 = *I(p.Add(a, k[2]))
	if c0 != 0 {
		goto ao
	}
	if h != 0 {
		l = af
		goto e
	}
	c1 = 0
	*I(p.Add(a, k[2])) = l0
	aN = c1
ap:
	c3 = 0
	*I(p.Add(a, k[3])) = l0
	*I(p.Add(a, v(u(l0))+104)) = aN
	*I(p.Add(a, v(u(l0))+108)) = c3
	l = 1
	goto e
af:
	cZ = *I(p.Add(a, v(u(l0))+112))
	if cZ != 0 {
		goto ag
	}
	*I(p.Add(a, v(u(l0))+112)) = s
	goto p
ao:
	if h == 0 {
		l = af
		goto e
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	if c2 != 0 {
		l = af
		goto e
	}
	*I(p.Add(a, v(u(h))+108)) = l0
	aN = h
	goto ap
an:
	Fn2549(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	c = x
	goto b
}
func Fn4669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aT, e, aU, k, aV, d, aW, aX, x, aY, y, aZ, a0, a1, K, a2 i
	var z, L, A, a3, af, ag, ah, D, w, N, O, ai, a4, P, a5, a6 i
	var a7, aj, ak, a8, a9, ba, Q, b, c, bb, R, bc, bd, al, be, bf i
	var bg, am, bh, bi, bj, bk, bl, bm, bn, an, bo, ao, bp, bq, br, bs i
	var bt, S, ap, aq, T, bu, bv, bw, ar, bx, by, as, bz, bA, bB, at i
	var bC, U, bD, bE, bF, au, av, aw, bG, bH, bI, bJ, bK, bL, bM, bN i
	var bO, bP, r, bQ, bR, bS, ax, bT, E, bU, bV, ay, bW, bX, bY, bZ i
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, az, V, s, b9, ca, cb, W i
	var cc, F, cd, ce, X, cf, cg, ch, ci, aA, cj, ck, Y, cl, aB, cm i
	var cn, aC, co, l, cp, cq, cr, aD, cs, aE, ct, cu, cv, cw, Z, cx i
	var n, cy, cz, cA, aa, cB, cC, cD, cE, cF, aF, cG, ab, cH, cI, cJ i
	var cK, aG, cL, cM, cN, cO, cP, aH, cQ, cR, cS, cT, cU, aI, cV, o i
	var q, cW, cX, cY, cZ, c0, t, aJ, c1, c2, c3, aK, c4, c5, c6, c7 i
	var aL, c8, c9, da, C, db, dc, aM, dd, de, f, g, h, aN, df, aO i
	var dg, ac, aP, aQ, aR, ad, ae, dh, di, aS, dj, dk i
	var G, dl, dm, H, dn, do j
	_ = a4
	aT = m.G0
	e = aT - 96
	m.G0 = e
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = G
	*J(p.Add(a, v(u(e))+16)) = G
	*I(p.Add(a, v(u(e))+12)) = 0
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 4)))
	k = -1
	aV = *I(p.Add(a, v(u(l3))+4))
	d = Fn1416(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if d != 0 {
		goto q
	}
	R = 0
g:
	f = k
	g = R
	h = 0
b:
	if d == 0 {
		goto h
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if aN == 0 {
		goto r
	}
	*I(p.Add(a, v(u(d))+36)) = aN + -1
s:
	Fn1420(m, d)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn3736(m, h, g, 526095, 707)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.G0 = e + 96
	return f
t:
	if l0 <= b {
		goto u
	}
	Fn2571(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn2573(m, 526095, 565, 70448)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	al = 0
	Fn2574(m, 4, 108, al, al)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = k
	g = b
	h = c
	goto b
q:
	Fn1421(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	x = Fn1423(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	y = Fn1423(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if y != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 526095, 552, 70448)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 4, 524291, K, K)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		R = K
		goto g
	}
a:
	return 0
v:
	z = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = L + -1
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 1))))
	if a3&4 == 0 {
		goto w
	}
	af = *I(p.Add(a, v(u(z))+8))
	ag = 0
	if ag < af {
		goto x
	}
	ah = ag
y:
	D = 0
	w = D
	N = D
	O = D
	ai = D
z:
	if ah == w {
		goto A
	}
	a4 = base.B2i32(A == w)
	if A == w {
		goto B
	}
	P = ai
C:
	a5 = *I(p.Add(a, u(z)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+N)), 0, 4)))
	a7 = Fn1357(m, a6)
	a = m.M
	if A == w {
		goto D
	}
	aj = 0
E:
	w = w + 1
	N = N + 4
	O = (P^-1)&32 + O + aj
	ai = P
	goto z
f:
	b = base.I32_div_s(Q+7, i(8))
	c = Fn3730(m, b, 526095, 556)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if c != 0 {
		goto t
	}
	R = b
	goto g
w:
	if L != 0 {
		goto F
	}
	Q = 0
	goto f
x:
	ah = af
	goto y
A:
	if L != 0 {
		goto G
	}
	ak = 0
H:
	Q = ak
	goto f
B:
	P = -1
	goto C
D:
	aj = a7
	goto E
G:
	ak = O
	goto H
F:
	a8 = *I(p.Add(a, u(z)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+A<<2)), 0, 4)))
	ba = Fn1357(m, a9)
	a = m.M
	Q = ba + A<<5
	goto f
u:
	if 0 < l0 {
		goto I
	}
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 526095, 570, 70448)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	am = 0
	Fn2574(m, 4, 111, am, am)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	f = k
	g = b
	h = c
	goto b
I:
	bi = Fn1374(m, l1, l0, x)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		f = k
		g = b
		h = c
		goto b
	}
	bk = *I(p.Add(a, v(u(l3))+20))
	bl = Fn1388(m, x, bk)
	a = m.M
	if bl < 0 {
		goto J
	}
	Fn2571(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn2573(m, 526095, 609, 70448)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	an = 0
	Fn2574(m, 4, 132, an, an)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	f = k
	g = b
	h = c
	goto b
J:
	ao = *I(p.Add(a, v(u(l3))+92))
	if ao&2 == 0 {
		S = ao
		goto K
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 116, 4)))
	bq = *I(p.Add(a, v(u(l3))+20))
	br = Fn1466(m, l3+96, bp, bq, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		f = k
		g = b
		h = c
		goto b
	}
	bt = *I(p.Add(a, v(u(l3))+92))
	S = bt
K:
	ap = 0
	aq = S & 128
	if aq != 0 {
		au = S
		av = ap
		aw = ap
		goto i
	}
	T = Fn4666(m, l3, e+12, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if T != 0 {
		goto L
	}
	Fn2571(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn2573(m, 526095, 621, 70448)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ar = 0
	Fn2574(m, 4, 786691, ar, ar)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	f = k
	g = b
	h = c
	goto b
i:
	if au&32 != 0 {
		goto j
	}
	bG = *I(p.Add(a, v(u(l3))+8))
	if bG == 1 {
		goto j
	}
	bH = *I(p.Add(a, v(u(l3))+32))
	if bH == 0 {
		goto d
	}
	bI = *I(p.Add(a, v(u(l3))+36))
	if bI == 0 {
		goto d
	}
	bJ = *I(p.Add(a, v(u(l3))+40))
	if bJ == 0 {
		goto d
	}
	bK = *I(p.Add(a, v(u(l3))+44))
	if bK == 0 {
		goto d
	}
	bL = *I(p.Add(a, v(u(l3))+48))
	if bL == 0 {
		goto d
	}
j:
	bM = *I(p.Add(a, v(u(l3))+12))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 20, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i, i, i) i)(m, y, x, l3, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto k
	}
	f = k
	g = b
	h = c
	goto b
L:
	by = *I(p.Add(a, v(u(e))+12))
	if by != 0 {
		U = 0
		goto l
	}
	as = Fn1423(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if as != 0 {
		U = as
		goto l
	}
	Fn2571(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn2573(m, 526095, 628, 70448)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	at = 0
	Fn2574(m, 4, 524291, at, at)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = k
	g = b
	h = c
	goto b
l:
	bD = Fn4667(m, T, x, U, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		f = k
		g = b
		h = c
		goto b
	}
	bF = *I(p.Add(a, v(u(l3))+92))
	au = bF
	av = T
	aw = U
	goto i
k:
	if aq != 0 {
		goto M
	}
	b7 = Fn4668(m, av, y, aw, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		f = k
		g = b
		h = c
		goto b
	}
M:
	if i(u(aU&32)>>5) != 0 {
		goto N
	}
	az = l4
O:
	if l4 == 1 {
		goto P
	}
	V = l4
Q:
	if V != 1 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4))) = 32
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = H
	*J(p.Add(a, v(u(e))+56)) = H
	*J(p.Add(a, v(u(e))+48)) = H
	s = Fn1365(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if s != 0 {
		goto R
	}
	Fn2571(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn2573(m, 526095, 453, 317204)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 4, 524303, W, W)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	o = 0
	q = W
c:
	Fn3448(m, q)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn2603(m, o)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	f = k
	g = b
	h = c
	goto b
d:
	r = Fn1365(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if r != 0 {
		goto S
	}
	Fn2571(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn2573(m, 526095, 642, 70448)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ax = 0
	Fn2574(m, 4, 524291, ax, ax)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = k
	g = b
	h = c
	goto b
S:
	E = *I(p.Add(a, v(u(l3))+28))
	if E != 0 {
		goto T
	}
	Fn2571(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn2573(m, 526095, 646, 70448)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ay = 0
	Fn2574(m, 4, 179, ay, ay)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn1363(m, r)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	f = k
	g = b
	h = c
	goto b
T:
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = dl
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = dm
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	*I(p.Add(a, v(u(r))+16)) = 4 | bY&1 | bZ&-4 | 2
	b0 = *I(p.Add(a, v(u(l3))+20))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 96, 4)))
	b2 = *I(p.Add(a, v(u(l3))+12))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 24, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, i, i, i, i, i) i)(m, y, x, r, b0, d, b1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn1363(m, r)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b4 == 0 {
		f = k
		g = b
		h = c
		goto b
	}
	goto k
m:
	if 0 <= b {
		goto U
	}
	t = -1
V:
	if t < 0 {
		f = k
		g = b
		h = c
		goto b
	}
	aJ = -1
	switch V + aJ {
	case 0:
		goto W
	default:
	case 2:
		goto X
	case 3:
		goto Y
	case 7:
		goto Z
	}
	Fn2571(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn2573(m, 526095, 691, 70448)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aL = 0
	Fn2574(m, 4, 118, aL, aL)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	f = aJ
	g = b
	h = c
	goto b
N:
	az = 8
	goto O
P:
	V = az
	goto Q
aa:
	Fn3448(m, n)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn2603(m, l)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto m
R:
	F = *I(p.Add(a, v(u(l3))+28))
	if F != 0 {
		goto ab
	}
	Fn2571(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn2573(m, 526095, 457, 317204)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 4, 179, X, X)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aB = X
ac:
	Fn1363(m, s)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	o = 0
	q = aB
	goto c
ad:
	Fn1363(m, s)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aC = 0
	co = *I(p.Add(a, v(u(l3))+4))
	l = Fn2612(m, co, 1041355, aC)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if l != 0 {
		goto ae
	}
	Fn2571(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn2573(m, 526095, 478, 317204)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aD = 0
	Fn2574(m, 4, 524557, aD, aD)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	o = 0
	q = aC
	goto c
ab:
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = dn
	do = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = do
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	*I(p.Add(a, v(u(s))+16)) = 4 | cg&1 | ch&-4 | 2
	if 0 <= b {
		goto af
	}
	aA = -1
ag:
	if -1 < aA {
		goto ad
	}
	Fn2571(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn2573(m, 526095, 463, 317204)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Y = 0
	Fn2574(m, 4, 786691, Y, Y)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aB = Y
	goto ac
af:
	ci = Fn1378(m, s, c, b, 0, 1)
	a = m.M
	aA = ci
	goto ag
ae:
	aE = 0
	ct = Fn2624(m, c, b, e+48, aE, l, aE)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if 0 < ct {
		goto ah
	}
	Fn2571(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn2573(m, 526095, 483, 317204)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 4, 786691, Z, Z)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	o = l
	q = Z
	goto c
ah:
	n = Fn3447(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if n != 0 {
		goto ai
	}
	Fn2571(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn2573(m, 526095, 489, 317204)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 4, 524303, aa, aa)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	o = l
	q = aa
	goto c
ai:
	cC = Fn3440(m, n, e+48, 32, l, 0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if 0 < cC {
		goto aj
	}
	Fn2571(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn2573(m, 526095, 494, 317204)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aF = 0
	Fn2574(m, 4, 786691, aF, aF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	o = l
	q = n
	goto c
aj:
	if b <= l0 {
		goto n
	}
	ab = b - l0
	if ab == 0 {
		goto ak
	}
	base.MemoryFill(m, c, i(0), ab)
ak:
	cH = Fn3444(m, n, c, ab)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if 0 < cH {
		goto n
	}
	Fn2571(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn2573(m, 526095, 501, 317204)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aG = 0
	Fn2574(m, 4, 786691, aG, aG)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	o = l
	q = n
	goto c
n:
	cM = Fn3444(m, n, l1, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if 0 < cM {
		goto al
	}
	Fn2571(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn2573(m, 526095, 506, 317204)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aH = 0
	Fn2574(m, 4, 786691, aH, aH)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	o = l
	q = n
	goto c
al:
	*I(p.Add(a, v(u(e))+92)) = 32
	cR = Fn3445(m, n, e+16, e+92)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if 0 < cR {
		goto aa
	}
	Fn2571(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn2573(m, 526095, 512, 317204)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aI = 0
	Fn2574(m, 4, 786691, aI, aI)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	o = l
	q = n
	goto c
U:
	c0 = Fn1378(m, y, c, b, 0, 1)
	a = m.M
	t = c0
	goto V
e:
	Fn2571(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn2573(m, 526095, 700, 70448)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aM = 0
	Fn2574(m, 4, 114, aM, aM)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn2570(m, i(u(C^-1)>>31))
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	f = C
	g = b
	h = c
	goto b
o:
	C = t
	goto e
Z:
	c9 = Fn4676(m, l2, b, c, t, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	C = c9
	goto e
X:
	if t == 0 {
		goto o
	}
	base.MemoryCopy(m, l2, c, t)
	goto o
Y:
	aK = 0
	c4 = Fn4656(m, l2, b, c, t, b, aK, aK)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	C = c4
	goto e
W:
	c1 = *I(p.Add(a, v(u(l3))+4))
	c2 = Fn4679(m, c1, l2, b, c, t, b, e+16)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	C = c2
	goto e
h:
	goto s
r:
	df = *I(p.Add(a, v(u(d))+24))
	aO = df + -1
	*I(p.Add(a, v(u(d))+24)) = aO
	dg = *I(p.Add(a, v(u(d))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(dg+aO<<2)), 0, 4)))
	aP = *I(p.Add(a, v(u(d))+32))
	if u(aP) <= u(ac) {
		goto p
	}
	aQ = *I(p.Add(a, v(u(d))+12))
	aR = ac - aP
	*I(p.Add(a, v(u(d))+12)) = aQ + aR
	ad = aR
	ae = (aQ + -1) & 15
am:
	if ad == 0 {
		goto p
	}
	if ae != 0 {
		goto an
	}
	dh = *I(p.Add(a, v(u(d))+4))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 320, 4)))
	*I(p.Add(a, v(u(d))+4)) = di
	aS = 15
ao:
	ad = ad + 1
	ae = aS
	goto am
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = 0
	*I(p.Add(a, v(u(d))+32)) = ac
	goto h
an:
	aS = ae + -1
	goto ao
}
func Fn12035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, c, aF, aG, g, aH, aI, t, aJ, aK, w, aL, aM, aN, x, aO i
	var aP, y, aQ, aR, aS, z, aT, A, aU, aV, C, aW, aX, aY, D, aZ i
	var a0, E, a1, a2, a3, F, G, H, K, L, a4, a5, a6, a7, a8, a9 i
	var ba, N, bb, bc, O, bd, be, bf, P, bg, bh, Q, bi, bj, R, bk i
	var S, T, h, U, d, bl, bm, bn, bo, bp, bq, br, V, bs, W, X i
	var bt, bu, bv, Y, bw, bx, by, bz, bA, Z, bB, bC, bD, bE, aa, bF i
	var bG, bH, bI, bJ, ab, bK, bL, ac, bM, bN, bO, ad, bP, ae, bQ, bR i
	var af, k, bS, ag, bT, bU, ah, bV, bW, bX, ai, bY, bZ, aj, b0, b1 i
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, ak, cf, cg i
	var ch, al, ci, cj, ck, l, cl, cm, cn, co, am, cp, cq, an, cr, cs i
	var ct, ao, cu, cv, ap, cw, cx, cy, aq, cz, ar, cA, cB, as, cC, cD i
	var cE, at, cF, cG, au, cH, cI, cJ, av, aw, e, ax, ay, n, cK, cL i
	var cM, cN, az, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aA, cY, cZ i
	var c0, o, c1, c2, c3, c4, aB, c5, c6, c7, q, c8, c9, da, db, aC i
	var dc, dd, de, r, df, dg, dh, di, aD, dj, dk, dl, s, dm, dn, do i
	var f i
	var dp, dq, dr, ds, dt, du, dv, dw, dx j
	aE = m.G0
	c = aE - 64
	m.G0 = c
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 672, 4)))
	g = m.T0[aG].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch g + -4 {
	case 0, 1, 2, 3:
		goto n
	case 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto b
	case 13, 14:
		goto o
	default:
	}
	switch g + -117 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto b
	case 3:
		goto r
	default:
	}
	if g != 1 {
		goto b
	}
n:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 284, 4)))
	w = m.T0[aK].(func(*base.Module, i) i)(m, t)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 116, 4)))
	x = m.T0[aN].(func(*base.Module, i) i)(m, w)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if x == 12 {
		goto s
	}
	if x != 2 {
		goto m
	}
s:
	aP = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 188, 4)))
	dp = m.T0[aR].(func(*base.Module, i) j)(m, y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if dp&-6917529027641081857 != 0 {
		goto m
	}
	z = *I(p.Add(a, v(u(l0))+116))
	G = z
	H = z + 4
t:
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 84, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, L)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn12036(m, G, K, l1, a6, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		f = K
		goto g
	}
b:
	f = l0
g:
	m.G0 = c + 64
	return f
d:
	f = 0
	goto g
e:
	di = i(*B(p.Add(a, v(u(c))+28)))
	if di != 1 {
		goto u
	}
	aD = 0
	*I(p.Add(a, v(u(c))+24)) = aD
	*B(p.Add(a, v(u(c))+28)) = b(aD)
	dj = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, dj)
	a = m.M
u:
	dk = i(*B(p.Add(a, v(u(c))+56)))
	if dk != 1 {
		goto b
	}
	dl = i(*B(p.Add(a, v(u(c))+36)))
	if dl&1 != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+32))
	if s == 0 {
		goto b
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 4, 4)))
	m.T0[dn].(func(*base.Module, i))(m, s)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto b
v:
	db = i(*B(p.Add(a, v(u(c))+28)))
	if db != 1 {
		goto w
	}
	aC = 0
	*I(p.Add(a, v(u(c))+24)) = aC
	*B(p.Add(a, v(u(c))+28)) = b(aC)
	dc = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, dc)
	a = m.M
w:
	dd = i(*B(p.Add(a, v(u(c))+56)))
	if dd != 1 {
		goto d
	}
	de = i(*B(p.Add(a, v(u(c))+36)))
	if de&1 != 0 {
		goto d
	}
	r = *I(p.Add(a, v(u(c))+32))
	if r == 0 {
		goto d
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	m.T0[dg].(func(*base.Module, i))(m, r)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto d
q:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 284, 4)))
	an = m.T0[cq].(func(*base.Module, i) i)(m, am)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 116, 4)))
	ao = m.T0[ct].(func(*base.Module, i) i)(m, an)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if 12 < u(ao) {
		goto h
	}
	if i(1)<<(uint(ao)%32)&4102 == 0 {
		goto h
	}
	cv = *I(p.Add(a, v(u(l0))+116))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 4, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 188, 4)))
	dv = m.T0[cx].(func(*base.Module, i) j)(m, ap)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if dv&-2305843009213693953 != 0 {
		goto h
	}
	aq = *I(p.Add(a, v(u(l0))+116))
	aw = aq
	e = 1
	ax = aq
x:
	ay = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(ay)
	*B(p.Add(a, v(u(c))+36)) = b(ay)
	n = 0
	*I(p.Add(a, v(u(c))+32)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	*I(p.Add(a, v(u(c))+24)) = n
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	cK = *I(p.Add(a, u(l0)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 664, 4)))
	cM = m.T0[cL].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto f
	}
	az = Fn17311(m, aw, e, c+12, cM, c+32)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto f
	}
	if az != 0 {
		goto i
	}
	cP = *I(p.Add(a, v(u(l0))+116))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP+e<<2)), 0, 4)))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(cQ)), 106, 1))))
	if cR != 0 {
		goto i
	}
	cS = Fn28892(m, c+32)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto f
	}
	if cS == 6 {
		goto i
	}
	cU = *I(p.Add(a, v(u(l0))+116))
	Fn12037(m, ax, cU+e<<2, c+32, l1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto f
	}
i:
	c4 = i(*B(p.Add(a, v(u(c))+28)))
	if c4 != 1 {
		goto y
	}
	aB = 0
	*I(p.Add(a, v(u(c))+24)) = aB
	*B(p.Add(a, v(u(c))+28)) = b(aB)
	c5 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, c5)
	a = m.M
y:
	c6 = i(*B(p.Add(a, v(u(c))+56)))
	if c6 != 1 {
		goto j
	}
	c7 = i(*B(p.Add(a, v(u(c))+36)))
	if c7&1 != 0 {
		goto j
	}
	q = *I(p.Add(a, v(u(c))+32))
	if q == 0 {
		goto j
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 4, 4)))
	m.T0[c9].(func(*base.Module, i))(m, q)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
j:
	if az != 0 {
		goto d
	}
	goto b
p:
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(af)
	*B(p.Add(a, v(u(c))+36)) = b(af)
	k = 0
	*I(p.Add(a, v(u(c))+32)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 284, 4)))
	ah = m.T0[bU].(func(*base.Module, i) i)(m, ag)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 116, 4)))
	ai = m.T0[bX].(func(*base.Module, i) i)(m, ah)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	if 12 < u(ai) {
		goto e
	}
	if i(1)<<(uint(ai)%32)&4102 == 0 {
		goto e
	}
	bZ = *I(p.Add(a, v(u(l0))+116))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 188, 4)))
	dt = m.T0[b1].(func(*base.Module, i) j)(m, aj)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	if dt&-2305843009213693953 != 0 {
		goto e
	}
	b3 = *I(p.Add(a, v(u(l0))+116))
	b4 = *I(p.Add(a, u(l0)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 664, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	b8 = Fn17311(m, b3, 1, c+12, b6, c+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	if b8 != 0 {
		goto v
	}
	ca = *I(p.Add(a, v(u(l0))+116))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(cb)), 106, 1))))
	if cc != 0 {
		goto e
	}
	cd = Fn28892(m, c+32)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	if cd == 6 {
		goto e
	}
	ak = *I(p.Add(a, v(u(l0))+116))
	Fn12037(m, ak, ak+4, c+32, l1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto c
	}
	goto e
r:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 84, 4)))
	by = m.T0[bx].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(l0))+116))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 188, 4)))
	ds = m.T0[bC].(func(*base.Module, i) j)(m, Z)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ds&-2305843009213693953 != 0 {
		goto b
	}
	bE = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 244, 4)))
	bH = m.T0[bG].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto b
	}
	bJ = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 4, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 284, 4)))
	ac = m.T0[bL].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 116, 4)))
	ad = m.T0[bO].(func(*base.Module, i) i)(m, ac)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 12 < u(ad) {
		goto b
	}
	if i(1)<<(uint(ad)%32)&4102 == 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+116))
	bQ = Fn12036(m, ae+4, ae, l1, by, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto b
	}
	goto d
o:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 284, 4)))
	O = m.T0[bc].(func(*base.Module, i) i)(m, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 116, 4)))
	P = m.T0[bf].(func(*base.Module, i) i)(m, O)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if P == 12 {
		goto z
	}
	if P != 2 {
		goto b
	}
z:
	bh = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 84, 4)))
	R = m.T0[bj].(func(*base.Module, i) i)(m, Q)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+116))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if T == 1 {
		W = S
		goto A
	}
	h = S + 4
	U = T<<2 + -4
B:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 188, 4)))
	dr = m.T0[bm].(func(*base.Module, i) j)(m, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if dr&-6917529027641081857 != 0 {
		goto b
	}
	bo = *I(p.Add(a, u(d)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 84, 4)))
	bq = m.T0[bp].(func(*base.Module, i) i)(m, d)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != R {
		goto b
	}
	V = U + -4
	if V != 0 {
		h = h + 4
		U = V
		goto B
	}
	bs = *I(p.Add(a, v(u(l0))+116))
	W = bs
A:
	X = 0
	bt = Fn12036(m, W, X, l1, R, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto b
	}
	f = X
	goto g
a:
	return 0
m:
	aT = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 284, 4)))
	C = m.T0[aV].(func(*base.Module, i) i)(m, A)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 116, 4)))
	D = m.T0[aY].(func(*base.Module, i) i)(m, C)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if D == 12 {
		goto C
	}
	if D != 2 {
		goto b
	}
C:
	a0 = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 188, 4)))
	dq = m.T0[a2].(func(*base.Module, i) j)(m, E)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if dq&-6917529027641081857 != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+116))
	G = F + 4
	H = F
	goto t
c:
	cg = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ch != 1 {
		goto D
	}
	al = 0
	*I(p.Add(a, v(u(c))+24)) = al
	*B(p.Add(a, v(u(c))+28)) = b(al)
	ci = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ci)
	a = m.M
D:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if cj != 1 {
		goto k
	}
	ck = i(*B(p.Add(a, v(u(c))+36)))
	if ck&1 != 0 {
		goto k
	}
	l = *I(p.Add(a, v(u(c))+32))
	if l == 0 {
		goto k
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 4)))
	m.T0[cm].(func(*base.Module, i))(m, l)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
k:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto a
h:
	cz = *I(p.Add(a, v(u(l0))+116))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 4, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 284, 4)))
	as = m.T0[cB].(func(*base.Module, i) i)(m, ar)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 116, 4)))
	at = m.T0[cE].(func(*base.Module, i) i)(m, as)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if 12 < u(at) {
		goto b
	}
	if i(1)<<(uint(at)%32)&4102 == 0 {
		goto b
	}
	cG = *I(p.Add(a, v(u(l0))+116))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 188, 4)))
	dw = m.T0[cI].(func(*base.Module, i) j)(m, au)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if dw&-2305843009213693953 != 0 {
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+116))
	aw = av
	e = 0
	ax = av + 4
	goto x
f:
	cW = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if cX != 1 {
		goto E
	}
	aA = 0
	*I(p.Add(a, v(u(c))+24)) = aA
	*B(p.Add(a, v(u(c))+28)) = b(aA)
	cY = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cY)
	a = m.M
E:
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if cZ != 1 {
		goto l
	}
	c0 = i(*B(p.Add(a, v(u(c))+36)))
	if c0&1 != 0 {
		goto l
	}
	o = *I(p.Add(a, v(u(c))+32))
	if o == 0 {
		goto l
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 4, 4)))
	m.T0[c2].(func(*base.Module, i))(m, o)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
l:
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	goto a
}
func Fn14757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, c, al, am, an, ao, ap, r, aq, k, ar, l, as, at, au, av i
	var aw, ax, ay, az, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, x, K i
	var L, N, aJ, aK, aL, aM, O, y, s, P, n, aN, aO, aP, Q, R i
	var aQ, d, aR, aS, aT, aU, aV, aW, aX, T, aY, aZ, U, a0, a1, f i
	var a2, z, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg i
	var bh, V, W, bi, X, A, Y, bj, bk, bl, bm, bn, bo, C, Z, aa i
	var ab, ac, bp, ad, D, ae, t, af, ag, bq, ah, E, ai, w, br, bs i
	var F i
	var bt, bu, o, aj, q, e, g, bv, bw, bx, by, bz, bA, bB, bC, bD j
	var bE j
	_, _, _, _, _, _ = aH, aY, a8, bf, bk, br
	ak = m.G0
	c = ak - 3248
	m.G0 = c
	al = Fn14758(m, l0, l1, l2, c+3244, c+3240)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		F = -1
		goto g
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3244, 4)))
	if an == 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+20)) = 1029804
	*I(p.Add(a, v(u(c))+16)) = 67216
	Fn52178(m, 1289, 0, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(c))+3244))
	Fn9058(m, ap)
	a = m.M
	F = 2
g:
	m.G0 = c + 3248
	return F
a:
	return 0
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(c))+3192)) = r
	base.MemoryFill(m, c+3196, i(0), i(40))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, v(u(c))+3236)) = aq
	*I(p.Add(a, v(u(r))+184)) = c + 3192
	*I(p.Add(a, v(u(c))+3188)) = 0
	k = Fn11138(m, c+240, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	l = Fn11138(m, c+2080, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto h
	}
	at = Fn46957(m, r, k, l, c+3188)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto l
	}
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aB {
		goto m
	}
	aC = *I(p.Add(a, u(l)))
	Fn9058(m, aC)
	a = m.M
m:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aD {
		goto n
	}
	aE = *I(p.Add(a, u(k)))
	Fn9058(m, aE)
	a = m.M
n:
	G = 3
	if at != 0 {
		w = G
		goto e
	}
	aF = *I(p.Add(a, v(u(c))+3188))
	if aF != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+4)) = l2
	*I(p.Add(a, u(c))) = l1
	Fn52178(m, 1146, 0, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	w = G
e:
	br = Fn46843(m, c+3192)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	F = w
	goto g
f:
	af = *I(p.Add(a, v(u(c))+2088))
	if af == 0 {
		w = t
		goto e
	}
	ag = 0
	*I(p.Add(a, v(u(c))+2088)) = ag
	bq = *I(p.Add(a, v(u(c))+2104))
	*I(p.Add(a, v(u(c))+2100)) = bq
	*I(p.Add(a, v(u(c))+2112)) = ag
	ah = 18399584
	*I(p.Add(a, v(u(c))+2096)) = ah
	*I(p.Add(a, v(u(c))+2092)) = ah
	E = af
p:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, E)
	a = m.M
	if ai != 0 {
		E = ai
		goto p
	}
	w = t
	goto e
i:
	Z = *I(p.Add(a, v(u(c))+2024))
	aa = 0
	*I(p.Add(a, v(u(c))+2024)) = aa
	if Z == aa {
		goto q
	}
	Fn9058(m, Z)
	a = m.M
q:
	ab = *I(p.Add(a, v(u(c))+1964))
	if ab == 0 {
		t = C
		goto f
	}
	ac = 0
	*I(p.Add(a, v(u(c))+1964)) = ac
	bp = *I(p.Add(a, v(u(c))+1980))
	*I(p.Add(a, v(u(c))+1976)) = bp
	*I(p.Add(a, v(u(c))+1988)) = ac
	ad = 18399584
	*I(p.Add(a, v(u(c))+1972)) = ad
	*I(p.Add(a, v(u(c))+1968)) = ad
	D = ab
r:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, D)
	a = m.M
	if ae != 0 {
		D = ae
		goto r
	}
	t = C
	goto f
s:
	if f == 0 {
		goto t
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 8, 4)))
	m.T0[bn].(func(*base.Module, i))(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
t:
	C = base.B2i32(a6 != 0)
	goto i
b:
	bj = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = Fn46843(m, c+3192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
h:
	ay = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < az {
		goto u
	}
	aA = *I(p.Add(a, u(k)))
	Fn9058(m, aA)
	a = m.M
u:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto b
l:
	av = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aw {
		goto v
	}
	ax = *I(p.Add(a, u(l)))
	Fn9058(m, ax)
	a = m.M
v:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto h
o:
	aH = Fn26991(m, c+2672, 512, l1, l2, 9359917, 0, c+240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2116)), 0, 1))) = b(x)
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2136)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2144)), 0, 8))) = o
	*J(p.Add(a, v(u(c))+2108)) = o
	*J(p.Add(a, v(u(c))+2100)) = 2199023256064
	K = 18399584
	*I(p.Add(a, v(u(c))+2096)) = K
	*I(p.Add(a, v(u(c))+2092)) = K
	*I(p.Add(a, v(u(c))+2088)) = x
	*J(p.Add(a, v(u(c))+2080)) = o
	*I(p.Add(a, v(u(c))+2124)) = x
	*J(p.Add(a, v(u(c))+2128)) = o
	*I(p.Add(a, v(u(c))+2120)) = 4192
	base.MemoryFill(m, c+2176, i(0), i(69))
	base.MemoryFill(m, c+2248, i(0), i(68))
	aj = *J(p.Add(a, base.MemoryEA(m, 0, 9958224, 8)))
	*J(p.Add(a, v(u(c))+2324)) = aj
	*J(p.Add(a, v(u(c))+2316)) = aj
	base.MemoryFill(m, c+2336, i(0), i(137))
	base.MemoryFill(m, c+2476, i(0), i(65))
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2560)), 0, 1))) = b(L)
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2552)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2576)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2584)), 0, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2592)), 0, 1))) = b(L)
	*J(p.Add(a, v(u(c))+2544)) = q
	*J(p.Add(a, v(u(c))+2568)) = q
	base.MemoryFill(m, c+2596, i(0), i(69))
	N = 0
	Fn28087(m, l0, c+2080, l1, N, l2, c+2672, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	aK = *I(p.Add(a, v(u(c))+3188))
	aL = Fn16350(m, l0, c+2080, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto d
	}
	if aL != 0 {
		t = 3
		goto f
	}
	O = 0
	*B(p.Add(a, v(u(c))+340)) = b(O)
	*I(p.Add(a, v(u(c))+336)) = O
	*J(p.Add(a, v(u(c))+328)) = 0
	base.MemoryFill(m, c+240, i(0), i(84))
	base.MemoryFill(m, c+344, i(0), i(84))
	y = 0
	*I(p.Add(a, v(u(c))+1964)) = y
	*H(p.Add(a, v(u(c))+444)) = h(y)
	*I(p.Add(a, v(u(c))+440)) = y
	*J(p.Add(a, v(u(c))+432)) = -1
	base.MemoryFill(m, c+448, i(0), i(1514))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1992)), 0, 1))) = b(s)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2012)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2020)), 0, 1))) = b(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2032)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2037)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2056)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2064)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2072)), 0, 1))) = b(s)
	*J(p.Add(a, v(u(c))+1984)) = e
	*J(p.Add(a, v(u(c))+1976)) = 2199023256064
	P = 18399584
	*I(p.Add(a, v(u(c))+1972)) = P
	*I(p.Add(a, v(u(c))+1968)) = P
	*I(p.Add(a, v(u(c))+2000)) = s
	*J(p.Add(a, v(u(c))+2004)) = e
	*I(p.Add(a, v(u(c))+1996)) = 4192
	*J(p.Add(a, v(u(c))+2024)) = e
	*J(p.Add(a, v(u(c))+2048)) = e
	n = 0
	aN = Fn28098(m, l0, c+2080, 9359917, n, n, n, c+240, n, n)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	if aN == 0 {
		goto w
	}
	Fn28089(m, c+2080)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	C = 3
	goto i
d:
	bh = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2088, 4)))
	if V == 0 {
		goto x
	}
	W = 0
	*I(p.Add(a, v(u(c))+2088)) = W
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2104, 4)))
	*I(p.Add(a, v(u(c))+2100)) = bi
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2112, 4))) = W
	X = 18399584
	*I(p.Add(a, v(u(c))+2096)) = X
	*I(p.Add(a, v(u(c))+2092)) = X
	A = V
y:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	if Y != 0 {
		A = Y
		goto y
	}
x:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto b
c:
	be = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = Fn14699(m, c+240)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto d
	}
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto d
w:
	Q = 0
	*I(p.Add(a, v(u(c))+104)) = Q
	*J(p.Add(a, v(u(c))+96)) = 0
	*B(p.Add(a, v(u(c))+40)) = b(Q)
	base.MemoryFill(m, c+44, i(0), i(49))
	base.MemoryFill(m, c+128, i(0), i(44))
	R = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 2))) = h(R)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+212)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+176)) = g
	*J(p.Add(a, v(u(c))+204)) = g
	*J(p.Add(a, v(u(c))+224)) = g
	*I(p.Add(a, v(u(c))+172)) = c + 168
	aQ = 1
	*B(p.Add(a, v(u(c))+232)) = b(aQ)
	d = *I(p.Add(a, v(u(c))+240))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 324, 4)))
	*I(p.Add(a, v(u(c))+180)) = aR
	bv = *J(p.Add(a, v(u(d))+288))
	*J(p.Add(a, v(u(c))+112)) = bv
	bw = *J(p.Add(a, v(u(d))+280))
	*J(p.Add(a, v(u(c))+120)) = bw
	aS = *I(p.Add(a, v(u(d))+296))
	*I(p.Add(a, v(u(c))+140)) = aS
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 432, 4)))
	aU = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, v(u(c))+32)) = R
	*I(p.Add(a, v(u(c))+36)) = aU
	bx = *J(p.Add(a, v(u(d))+132))
	*J(p.Add(a, v(u(c))+60)) = bx
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 500, 4)))
	*I(p.Add(a, v(u(c))+196)) = aV
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 4)))
	*I(p.Add(a, v(u(c))+56)) = aW
	by = *J(p.Add(a, v(u(d))+140))
	*J(p.Add(a, v(u(c))+68)) = by
	bz = *J(p.Add(a, v(u(d))+148))
	*J(p.Add(a, v(u(c))+76)) = bz
	bA = *J(p.Add(a, v(u(d))+156))
	*I(p.Add(a, v(u(c))+136)) = aT | 256
	*J(p.Add(a, v(u(c))+84)) = bA
	aX = *I(p.Add(a, v(u(c))+244))
	T = c + 2672
	aY = Fn14696(m, aX, T, T)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	U = *I(p.Add(a, v(u(c))+3188))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 412, 4)))
	f = m.T0[a1].(func(*base.Module, i) i)(m, U)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(c))+244))
	Fn14698(m, z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto j
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 608, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i, i, i, i) i)(m, z, c+2672, c+240, c+32, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto j
	}
	a8 = Fn28100(m, c+240, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		goto s
	}
j:
	ba = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto z
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 4)))
	m.T0[bc].(func(*base.Module, i))(m, f)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
z:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto c
	goto a
}
func Fn16463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, k, l, aW, o, ab, aX, aY, aZ, a0, a1, c, y, ac, a2, a3 i
	var a4, a5, ad, a6, a7, ae, af, ag, a8, a9, ba, n, P, ah, ai, Q i
	var bb, aj, bc, bd, be, bf, q, bg, ak, al, z, A, bh, R, S, bi i
	var bj, bk, bl, bm, C, bn, am, D, an, ao, bo, ap, aq, ar, as, at i
	var E, bp, au, av, r, bq, br, bs, s, bt, bu, bv, aw, ax, bw, bx i
	var by, T, ay, bz, bA, bB, bC, bD, bE, bF, bG, bH, d, F, az, bI i
	var bJ, bK, bL, aA, bM, bN, aB, aC, t, bO, bP, bQ, U, aD, aE, V i
	var bR, aF, bS, bT, bU, bV, w, bW, aG, aH, G, H, bX, W, X, bY i
	var bZ, b0, b1, b2, K, b3, aI, L, aJ, aK, b4, aL, aM, aN, aO, aP i
	var N, b5, aQ, aR, b6, b7, b8, aS, aT, b9, ca, cb, Y, aU, cc, cd i
	var ce, cf, cg, ch, e, ci, cj, ck, cl, cm, Z, O, cn, co, cp, cq i
	var x i
	var cr, cs, f, ct, cu, g, cv, cw, cx, cy, cz, cA, aV, cB, cC, h j
	var cD, cE, cF, cG, cH j
	_, _, _, _, _, _, _, _ = bl, bu, bB, b1, b7, ce, cl, cp
	aa = 0
	k = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = *I(p.Add(a, v(u(l))+4))
	ab = aW - o
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 96, 1))))
	if aY != 1 {
		goto k
	}
	if u(ab) < 1632 {
		goto l
	}
	*I(p.Add(a, v(u(l))+4)) = o + 1632
	c = o
m:
	if c == 0 {
		r = l3
		goto d
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 4))) = y
	cs = *J(p.Add(a, u(l1)))
	f = 0
	*J(p.Add(a, v(u(l1))+4)) = f
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = ct
	*J(p.Add(a, v(u(c))+20)) = cr
	*J(p.Add(a, v(u(c))+12)) = cs
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, v(u(c))+28)) = l3
	*I(p.Add(a, u(c))) = 9977508
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l4
	ac = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(c))+8)) = ac
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = a2
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(a3)
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))) = b(a4)
	cu = *J(p.Add(a, v(u(l2))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = cu
	a5 = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = f
	*J(p.Add(a, v(u(c))+68)) = f
	ad = 9957064
	*I(p.Add(a, v(u(c))+80)) = ad
	*I(p.Add(a, v(u(c))+76)) = y
	*I(p.Add(a, v(u(c))+64)) = a5
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = f
	*I(p.Add(a, v(u(c))+128)) = ad
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 200, 4)))
	if a6 == y {
		ae = y
		goto n
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1395, 1))))
	ae = i(u(a7&4) >> 2)
n:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = g
	*J(p.Add(a, v(u(c))+192)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = g
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c+558)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = g
	*J(p.Add(a, v(u(c))+180)) = g
	*B(p.Add(a, v(u(c))+176)) = b(ae)
	ag = c + 192
	a8 = *I(p.Add(a, v(u(l0))+12))
	a9 = Fn16464(m, c+576, l0, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		s = l3
		goto e
	}
	n = 0
	P = *I(p.Add(a, v(u(l2))+16))
	if P == n {
		r = n
		goto d
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if ah == 0 {
		r = n
		goto d
	}
	ai = *I(p.Add(a, v(u(P))+4))
	Q = ai
o:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 40, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, aj)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto g
	}
	q = *I(p.Add(a, v(u(c))+72))
	bg = *I(p.Add(a, v(u(c))+76))
	if q != bg {
		E = q
		goto h
	}
	ak = q << 1
	al = 20
	if u(al) < u(ak) {
		goto p
	}
	z = al
q:
	if u(z) <= u(q) {
		E = q
		goto h
	}
	A = *I(p.Add(a, v(u(c))+64))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	R = *I(p.Add(a, v(u(A))+4))
	S = z << 4
	if u(bh-R) < u(S) {
		goto r
	}
	*I(p.Add(a, v(u(A))+4)) = R + S
	C = R
s:
	if C == 0 {
		goto t
	}
	bn = *I(p.Add(a, v(u(c))+72))
	if bn != 0 {
		goto u
	}
	at = 0
v:
	*I(p.Add(a, v(u(c))+76)) = z
	*I(p.Add(a, v(u(c))+68)) = C
	E = at
h:
	*I(p.Add(a, v(u(c))+72)) = E + 1
	bp = *I(p.Add(a, v(u(c))+68))
	au = bp + E<<4
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8))) = -1
	*I(p.Add(a, u(au))) = be
t:
	av = Q + 4
	if av != ai+ah<<2 {
		Q = av
		goto o
	}
	r = n
d:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 28, 4)))
	m.T0[br].(func(*base.Module, i, i))(m, l3, c+128)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto w
	}
	Z = c
	O = r
x:
	if O == 0 {
		x = Z
		goto c
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	cp = m.T0[co].(func(*base.Module, i) i)(m, O)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	x = Z
c:
	return x
a:
	ci = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	if e == 0 {
		goto y
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	cl = m.T0[ck].(func(*base.Module, i) i)(m, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
y:
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
b:
	return 0
k:
	if u(ab) < 1544 {
		goto z
	}
	*I(p.Add(a, v(u(l))+4)) = o + 1544
	d = o
A:
	if d != 0 {
		goto B
	}
	Z = 0
	O = l3
	goto x
l:
	aZ = Fn52150(m, l, 1632)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		c = aZ
		goto m
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		e = aa
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	bu = Fn13942(m, c+224)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		e = s
		goto a
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = aw
	if ax == aw {
		goto C
	}
	bw = Fn16565(m, ax)
	a = m.M
	Fn9018(m, bw, 36)
	a = m.M
C:
	Fn16467(m, c+180, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		e = s
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if by == 0 {
		goto D
	}
	*I(p.Add(a, v(u(c))+72)) = 0
D:
	T = *I(p.Add(a, v(u(c))+28))
	ay = 0
	*I(p.Add(a, v(u(c))+28)) = ay
	if T == ay {
		goto E
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, T)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
E:
	bD = *I(p.Add(a, v(u(c))+20))
	if bD == 0 {
		goto F
	}
	Fn16468(m, c+12)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		e = s
		goto a
	}
F:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	e = 0
	goto a
g:
	bk = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	bl = Fn16465(m, a9)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		s = n
		goto e
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	s = n
	goto e
p:
	z = ak
	goto q
r:
	bi = Fn52150(m, A, S)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto g
	}
	C = bi
	goto s
u:
	am = 0
	D = am
	an = am
G:
	ao = C + D
	bo = *I(p.Add(a, v(u(c))+68))
	ap = bo + D
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = cw
	aq = 8
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(ap+aq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao+aq)), 0, 8))) = cx
	ar = an + 1
	as = *I(p.Add(a, v(u(c))+72))
	if u(ar) < u(as) {
		D = D + 16
		an = ar
		goto G
	}
	at = as
	goto v
w:
	e = r
	goto a
z:
	bF = Fn52150(m, l, 1544)
	a = m.M
	bG = m.ExcPending
	if bG == 0 {
		d = bF
		goto A
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		e = aa
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 4))) = F
	cA = *J(p.Add(a, u(l1)))
	aV = 0
	*J(p.Add(a, v(u(l1))+4)) = aV
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = cB
	*J(p.Add(a, v(u(d))+20)) = cz
	*J(p.Add(a, v(u(d))+12)) = cA
	*I(p.Add(a, v(u(d))+4)) = l0
	*I(p.Add(a, v(u(d))+28)) = l3
	*I(p.Add(a, u(d))) = 9977640
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = l4
	az = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(d))+8)) = az
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = bI
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))) = b(bJ)
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))) = b(bK)
	cC = *J(p.Add(a, v(u(l2))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = cC
	bL = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 8))) = aV
	aA = 9977776
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4))) = aA
	*I(p.Add(a, v(u(d))+80)) = aA
	*I(p.Add(a, v(u(d))+76)) = F
	*I(p.Add(a, v(u(d))+64)) = bL
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 200, 4)))
	if bM == F {
		aB = F
		goto H
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1395, 1))))
	aB = i(u(bN&4) >> 2)
H:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 464, 8))) = h
	*J(p.Add(a, v(u(d))+104)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+144)), 0, 8))) = h
	aC = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 4))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(d+470)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+112)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+120)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(d+128)), 0, 4))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 480, 8))) = h
	*J(p.Add(a, v(u(d))+92)) = h
	*B(p.Add(a, v(u(d))+88)) = b(aB)
	t = d + 104
	bO = *I(p.Add(a, v(u(l0))+12))
	bP = Fn16464(m, d+488, l0, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto f
	}
	U = *I(p.Add(a, v(u(l2))+16))
	if U == 0 {
		x = d
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if aD == 0 {
		x = d
		goto c
	}
	aE = *I(p.Add(a, v(u(U))+4))
	V = aE
I:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 8, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 40, 4)))
	bU = m.T0[bT].(func(*base.Module, i) i)(m, aF)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto i
	}
	w = *I(p.Add(a, v(u(d))+72))
	bW = *I(p.Add(a, v(u(d))+76))
	if w != bW {
		N = w
		goto j
	}
	aG = w << 1
	aH = 20
	if u(aH) < u(aG) {
		goto J
	}
	G = aH
K:
	if u(G) <= u(w) {
		N = w
		goto j
	}
	H = *I(p.Add(a, v(u(d))+64))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	W = *I(p.Add(a, v(u(H))+4))
	X = G << 4
	if u(bX-W) < u(X) {
		goto L
	}
	*I(p.Add(a, v(u(H))+4)) = W + X
	K = W
M:
	if K == 0 {
		goto N
	}
	b3 = *I(p.Add(a, v(u(d))+72))
	if b3 != 0 {
		goto O
	}
	aP = 0
P:
	*I(p.Add(a, v(u(d))+76)) = G
	*I(p.Add(a, v(u(d))+68)) = K
	N = aP
j:
	*I(p.Add(a, v(u(d))+72)) = N + 1
	b5 = *I(p.Add(a, v(u(d))+68))
	aQ = b5 + N<<4
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 8))) = -1
	*I(p.Add(a, u(aQ))) = bU
N:
	aR = V + 4
	if aR == aE+aD<<2 {
		x = d
		goto c
	}
	V = aR
	goto I
f:
	b6 = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	b7 = Fn13942(m, d+136)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		e = t
		goto a
	}
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(t))) = aS
	if aT == aS {
		goto Q
	}
	b9 = Fn16565(m, aT)
	a = m.M
	Fn9018(m, b9, 36)
	a = m.M
Q:
	Fn16467(m, d+92, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		e = t
		goto a
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if cb == 0 {
		goto R
	}
	*I(p.Add(a, v(u(d))+72)) = 0
R:
	Y = *I(p.Add(a, v(u(d))+28))
	aU = 0
	*I(p.Add(a, v(u(d))+28)) = aU
	if Y == aU {
		goto S
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	ce = m.T0[cd].(func(*base.Module, i) i)(m, Y)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
S:
	cg = *I(p.Add(a, v(u(d))+20))
	if cg == 0 {
		goto T
	}
	Fn16468(m, d+12)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		e = t
		goto a
	}
T:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	e = 0
	goto a
i:
	b0 = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	b1 = Fn16465(m, bP)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto f
	}
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto f
J:
	G = aG
	goto K
L:
	bY = Fn52150(m, H, X)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto i
	}
	K = bY
	goto M
O:
	aI = 0
	L = aI
	aJ = aI
U:
	aK = K + L
	b4 = *I(p.Add(a, v(u(d))+68))
	aL = b4 + L
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = cE
	aM = 8
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(aL+aM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aK+aM)), 0, 8))) = cF
	aN = aJ + 1
	aO = *I(p.Add(a, v(u(d))+72))
	if u(aN) < u(aO) {
		L = L + 16
		aJ = aN
		goto U
	}
	aP = aO
	goto P
	goto b
}
func Fn20759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bc, c, ag, bd, be, bf, z, bg, bh, bi, bj, bk, bl, bm, bn i
	var ah, ai, bo, bp, aj, ak, al, bq, am, br, bs, bt, bu, t, an, bv i
	var bw, ao, ap, aq, bx, by, ar, bz, as, at, au, bA, T, bB, av, bC i
	var bD, U, bE, bF, aw, ax, ay, bG, V, bH, az, bI, g, bJ, w, W i
	var bK, bL, bM, k, bN, bO, bP, bQ, bR, l, bS, bT, bU, bV, bW, n i
	var bX, bY, A, d, bZ, o, b0, aA, b1, aB, C, D, b2, aC, E, q i
	var b3, b4, aD, b5, f, b6, b7, b8, b9, ca, cb, cc, cd, aE, ce, cf i
	var cg, ch, ci, cj, ck, cl, cm, cn, co, aF, cp, aG, aH, aI, F, G i
	var r, cq, cr, aJ, cs, e, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC i
	var cD, cE, cF, cG, X, aK, aL, cH, cI, aM, K, aN, aO, cJ, aP, Y i
	var cK, L, cL, cM, cN, cO, cP, cQ, cR, cS, cT, Z, aQ, cU, cV, cW i
	var cX, cY, cZ, c0, aR, c1, c2, c3, aS, c4, aT, aU, aV, c5, c6, y i
	var aa, aW, aX, aY, x, aZ, a0, a1, ab, a2, a3, ac, a4, s, ad, ae j
	var a5, a6, a7, a8, a9, ba, bb, N, O, P, Q, R, S j
	_ = be
	af = 0
	aa = 0
	bc = m.G0
	c = bc - 48
	m.G0 = c
	ag = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ag)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aa
	*H(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 2))) = h(af)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aa
	*I(p.Add(a, v(u(c))+4)) = l3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(af)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+36)) = bd
	be = Fn20690(m, l1+ag, c+4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	z = 1
	bg = *I(p.Add(a, v(u(l1))+4))
	bh = Fn16390(m, bg, 20000, c+4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		y = z
		goto b
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	bl = Fn10178(m, bk, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		y = z
		goto b
	}
	bn = *I(p.Add(a, v(u(l0))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if ai == 0 {
		goto q
	}
	bo = *I(p.Add(a, v(u(l1))+4))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 1024, 4)))
	aj = bp
	ak = ah
	al = ai
r:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	am = Fn25485(m, aj, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+12)) = am
	if am == 0 {
		y = z
		goto b
	}
	bs = Fn10178(m, al, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		y = z
		goto b
	}
	bu = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 1024, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 448, 4)))
	if an == 14814388 {
		goto i
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	*I(p.Add(a, v(u(t))+448)) = bv
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 456, 4)))
	ao = bw + -1
	*I(p.Add(a, v(u(t))+456)) = ao
	if ao != 0 {
		goto i
	}
	*I(p.Add(a, v(u(t))+452)) = t + 448
i:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if aq != 0 {
		aj = t
		ak = ap
		al = aq
		goto r
	}
q:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	ar = 2
	bz = *I(p.Add(a, v(u(l1))+24))
	as = bz + -1
	at = 25
	au = base.I32_div_u_s(as, at)
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bx+by<<(uint(ar)%32)+au<<(uint(ar)%32))), 0, 4)))
	T = bA + (as-au*at)*40
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = bB
	av = Fn20695(m, c+8, T+4)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(l1))+24))
	U = bD + -1
	*I(p.Add(a, v(u(l1))+24)) = U
	bE = *I(p.Add(a, v(u(l1))+16))
	bF = *I(p.Add(a, v(u(l1))+36))
	aw = 2
	ax = 25
	ay = base.I32_div_u_s(U, ax)
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bE+bF<<(uint(aw)%32)+ay<<(uint(aw)%32))), 0, 4)))
	V = bG + (U-ay*ax)*40
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	az = i(u(bH) >> 1)
	*I(p.Add(a, v(u(V))+12)) = az
	*I(p.Add(a, v(u(V))+8)) = az
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 36, 1))))
	*B(p.Add(a, v(u(c))+40)) = b(bI)
	g = *I(p.Add(a, v(u(l1))+8))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	w = *I(p.Add(a, v(u(g))+4))
	W = bJ - w
	switch l2 + -2 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	}
	if u(W) < 88 {
		goto u
	}
	*I(p.Add(a, v(u(g))+4)) = w + 88
	n = w
v:
	if n == 0 {
		goto c
	}
	bX = *I(p.Add(a, v(u(l1))+8))
	aY = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n+9)), 0, 8))) = aY
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = aY
	base.MemoryFill(m, n+20, i(0), i(38))
	bY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 1))) = b(bY)
	*I(p.Add(a, v(u(n))+60)) = bX
	A = 10264912
	d = n
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	o = m.T0[bZ].(func(*base.Module, i) i)(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aA = o + -2
	if 2 < u(aA) {
		aB = 0
		goto w
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aA<<2)), 10229220, 4)))
	aB = b1
w:
	C = *I(p.Add(a, v(u(c))+16))
	D = *I(p.Add(a, v(u(c))+12))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if b2 != 1 {
		goto x
	}
	if D == C {
		goto k
	}
	aC = d + 32
	E = D
	q = 0
	x = 9223372036854775807
y:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	b4 = *I(p.Add(a, v(u(c))+28))
	aD = 2
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+b4<<(uint(aD)%32)+i(u(E)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b5+E&255<<(uint(aD)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = f
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b8 = m.T0[b7].(func(*base.Module, i) i)(m, f)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto l
	}
	ca = *I(p.Add(a, u(f)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	cc = m.T0[cb].(func(*base.Module, i) i)(m, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != o {
		goto l
	}
	aE = 0
	if base.B2i32(o == 3)&base.B2i32(aE < q) == aE {
		goto z
	}
l:
	Fn20757(m, aC, c+44)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if x == 9223372036854775807 {
		goto A
	}
	aZ = x
B:
	aH = q + 1
	ac = aZ
	a4 = base.I64_extend_i32_s(q)
C:
	aI = E + 1
	if C != aI {
		E = aI
		q = aH
		x = ac
		goto y
	}
	P = ac
	Q = a4
D:
	if o != 2 {
		R = P
		S = Q
		goto d
	}
	if Q < 1 {
		R = P
		S = Q
		goto d
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	cV = *I(p.Add(a, v(u(d))+36))
	R = P
	S = base.I64_extend_i32_u(cU + (cV ^ -1))
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8))) = R
	*J(p.Add(a, v(u(d))+64)) = S
	cW = *I(p.Add(a, u(d)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 20, 4)))
	m.T0[cX].(func(*base.Module, i))(m, d)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *I(p.Add(a, v(u(l1))+12))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 524, 4)))
	aR = Fn25486(m, c0, d)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if aR == 0 {
		goto c
	}
	*I(p.Add(a, v(u(d))+28)) = aR
	c2 = *I(p.Add(a, v(u(l1))+16))
	c3 = *I(p.Add(a, v(u(l1))+36))
	aS = 2
	c4 = *I(p.Add(a, v(u(l1))+24))
	aT = c4 + -1
	aU = 25
	aV = base.I32_div_u_s(aT, aU)
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c2+c3<<(uint(aS)%32)+aV<<(uint(aS)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	Fn20745(m, c5+(aT-aV*aU)*40+4, c+44)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	y = 0
b:
	m.G0 = c + 48
	return y
a:
	return 0
c:
	y = 1
	goto b
s:
	if u(W) < 88 {
		goto E
	}
	*I(p.Add(a, v(u(g))+4)) = w + 88
	l = w
F:
	if l == 0 {
		goto c
	}
	bS = *I(p.Add(a, v(u(l1))+8))
	aX = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l+9)), 0, 8))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 8))) = aX
	base.MemoryFill(m, l+20, i(0), i(38))
	bT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 1))) = b(bT)
	*I(p.Add(a, v(u(l))+60)) = bS
	A = 10265000
	d = l
	goto j
t:
	if u(W) < 88 {
		goto G
	}
	*I(p.Add(a, v(u(g))+4)) = w + 88
	k = w
H:
	if k == 0 {
		goto c
	}
	bN = *I(p.Add(a, v(u(l1))+8))
	aW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k+9)), 0, 8))) = aW
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 8))) = aW
	base.MemoryFill(m, k+20, i(0), i(38))
	bO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 1))) = b(bO)
	*I(p.Add(a, v(u(k))+60)) = bN
	A = 10264828
	d = k
	goto j
G:
	bK = Fn52150(m, g, 88)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		k = bK
		goto H
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bP = Fn52150(m, g, 88)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		l = bP
		goto F
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bU = Fn52150(m, g, 88)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		n = bU
		goto v
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	R = 9223372036854775807
	S = 0
	goto d
x:
	if D == C {
		goto k
	}
	F = d + 32
	G = D
	r = 0
	s = 9223372036854775807
	ad = 0
I:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cr = *I(p.Add(a, v(u(c))+28))
	aJ = 2
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cq+cr<<(uint(aJ)%32)+i(u(G)>>6)&67108860)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(cs+G&255<<(uint(aJ)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = e
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4)))
	cv = m.T0[cu].(func(*base.Module, i) i)(m, e)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto e
	}
	cx = *I(p.Add(a, u(e)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	cz = m.T0[cy].(func(*base.Module, i) i)(m, e)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != o {
		goto e
	}
	if base.B2i32(o == 3)&base.B2i32(0 < r) != 0 {
		goto e
	}
	cB = *I(p.Add(a, u(e)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 40, 4)))
	cD = m.T0[cC].(func(*base.Module, i) i)(m, e)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 352, 4)))
	if cF == 0 {
		goto J
	}
e:
	Fn20757(m, F, c+44)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
f:
	Z = r + 1
	N = s
	O = ad
m:
	aQ = G + 1
	if C != aQ {
		G = aQ
		r = Z
		s = N
		ad = O
		goto I
	}
	P = N
	Q = O
	goto D
z:
	cf = *I(p.Add(a, u(f)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 40, 4)))
	ch = m.T0[cg].(func(*base.Module, i) i)(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 352, 4)))
	if cj != 0 {
		goto K
	}
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	if a0 == 9223372036854775807 {
		goto L
	}
	a1 = a0 + base.I64_extend_i32_s(q)
	if a1 < x {
		ab = a1
		goto n
	}
L:
	if x != 9223372036854775807 {
		ab = x
		goto n
	}
	ck = *I(p.Add(a, v(u(f))+40))
	cl = *I(p.Add(a, v(u(f))+36))
	ab = base.I64_extend_i32_u(ck - cl)
n:
	cm = *I(p.Add(a, v(u(f))+36))
	cn = *I(p.Add(a, v(u(f))+40))
	Fn20756(m, d, f)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aF = cn - cm
	aG = aF
	a2 = ab
	a3 = base.I64_extend_i32_u(q + aF + -1)
M:
	aH = aG + q
	ac = a2
	a4 = a3
	goto C
A:
	aZ = 1
	goto B
K:
	Fn20757(m, aC, c+44)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aG = 1
	a2 = x
	a3 = base.I64_extend_i32_s(q)
	goto M
J:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
	if r == 0 {
		goto o
	}
	if o == 2 {
		goto o
	}
	if ae != 0 {
		goto N
	}
o:
	if ae < 1 {
		goto O
	}
	X = 0
	if aB&-3 == 8 {
		L = X
		goto g
	}
	aK = *I(p.Add(a, v(u(l1))+24))
	aL = *I(p.Add(a, v(u(l1))+20))
	if aK-aL == 0 {
		goto p
	}
	cH = *I(p.Add(a, v(u(l1))+16))
	cI = *I(p.Add(a, v(u(l1))+36))
	aM = aK
P:
	K = aM + -1
	aN = 25
	aO = base.I32_div_u_s(K, aN)
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cH+cI<<2+aO<<2)), 0, 4)))
	aP = cJ + (K-aO*aN)*40
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if 10 < u(Y) {
		goto h
	}
	if Y == 3 {
		goto Q
	}
	if i(1)<<(uint(Y)%32)&1968 == 0 {
		goto h
	}
	L = X
g:
	if L == 0 {
		goto R
	}
	Fn20757(m, F, c+44)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto f
N:
	Fn20757(m, F, c+44)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto f
O:
	if o == 2 {
		goto S
	}
	cP = *I(p.Add(a, v(u(e))+36))
	cQ = *I(p.Add(a, v(u(e))+40))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
	Fn20756(m, d, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if s == 9223372036854775807 {
		goto T
	}
	ba = s
U:
	if a9 != 9223372036854775807 {
		goto V
	}
	bb = s
W:
	Z = cQ + r - cP
	N = bb
	O = ad
	goto m
R:
	cM = *I(p.Add(a, v(u(e))+36))
	cN = *I(p.Add(a, v(u(e))+40))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8)))
	Fn20756(m, d, e)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a6 = base.I64_extend_i32_s(r)
	if s == 9223372036854775807 {
		goto X
	}
	a7 = s
Y:
	if a5 != 9223372036854775807 {
		goto Z
	}
	a8 = s
aa:
	Z = cN + r - cM
	N = a8
	O = ae + a6
	goto m
p:
	L = 1
	goto g
h:
	if aL != K {
		aM = K
		goto P
	}
	goto p
Q:
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 36, 1))))
	if cK != 0 {
		L = X
		goto g
	}
	goto h
X:
	a7 = a5 + a6
	goto Y
Z:
	a8 = a7
	goto aa
S:
	Fn20757(m, F, c+44)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto f
T:
	ba = a9 + base.I64_extend_i32_s(r)
	goto U
V:
	bb = ba
	goto W
}
func Fn23223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, bg, c, ad, ae, af, bh, ag, ah, bi, bj, ai, aj, ak, f, bk i
	var bl, bm, E, bn, o, bo, bp, al, g, F, am, an, bq, br, bs, bt i
	var bu, bv, bw, bx, by, bz, ao, ap, q, bA, bB, bC, bD, bE, bF, bG i
	var aq, bH, bI, bJ, bK, bL, ar, bM, bN, bO, as, G, K, at, bP, bQ i
	var bR, bS, au, bT, bU, bV, bW, bX, bY, bZ, av, b0, b1, aw, b2, ax i
	var b3, b4, e, b5, b6, b7, ay, b8, b9, ca, cb, cc, cd, az, aA, L i
	var aB, N, l, O, P, Q, ce, cf, aC, aD, aE, r, s, cg, ch, ci i
	var cj, ck, cl, cm, n, aF, cn, co, cp, aG, cq, cr, t, aH, aI, aJ i
	var cs, aK, ct, cu, cv, R, d, cw, cx, cy, cz, aL, cA, cB, cC, cD i
	var aM, cE, cF, aN, aO, cG, S, cH, aP, aQ, aR, T, aS, cI, aT, cJ i
	var cK, aU, aV, cL, W, cM, cN, cO, cP, X, Y, cQ, aW, cR, cS, w i
	var x, y, cT, cU, Z, aX, z, A, aY, cV, cW, cX, aZ, a0, cY, a1 i
	var aa, a2, cZ, c0, c1, a3, a4, c2, a5, ab, a6, c3, a7, c4, C, a8 i
	var a9, c5, ba, ac, bb, c6, bc, c7 i
	var c8, c9, bd, be, da, bf, db j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bD, bI, bN, bP, bU, bW, b3, cA, cD, cI, cR, cS, cT
	D = 0
	bg = m.G0
	c = bg - 3632
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3548, 1))) = b(D)
	ae = 80
	*I(p.Add(a, v(u(c))+3544)) = ae
	*I(p.Add(a, v(u(c))+3540)) = 15060140
	*I(p.Add(a, v(u(c))+3536)) = ae
	*I(p.Add(a, v(u(c))+3532)) = c + 3552
	*B(p.Add(a, base.MemoryEA(m, v(u(c+3520)), 0, 1))) = b(D)
	*I(p.Add(a, v(u(l1))+v(k[4]))) = 64038
	*J(p.Add(a, v(u(c))+3512)) = 0
	*J(p.Add(a, v(u(c))+3504)) = 35184372097024
	af = 18399584
	*I(p.Add(a, v(u(c))+3500)) = af
	*I(p.Add(a, v(u(c))+3496)) = af
	*I(p.Add(a, v(u(c))+3492)) = D
	bh = *I(p.Add(a, base.MemoryEA(m, 0, 17901728, 4)))
	*I(p.Add(a, v(u(c))+3528)) = bh
	*I(p.Add(a, v(u(c))+3524)) = 4192
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1340, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4)))
	if l3 == ah {
		goto m
	}
	bi = *I(p.Add(a, v(u(l0))+240))
	*I(p.Add(a, v(u(c))+28)) = l3
	*I(p.Add(a, v(u(c))+24)) = ah
	*I(p.Add(a, v(u(c))+20)) = bi
	*I(p.Add(a, v(u(c))+16)) = 849189
	Fn52178(m, 1318, 0, c+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	C = 1
c:
	a8 = *I(p.Add(a, v(u(c))+3492))
	if a8 == 0 {
		goto n
	}
	a9 = 0
	*I(p.Add(a, v(u(c))+3492)) = a9
	c5 = *I(p.Add(a, v(u(c))+3508))
	*I(p.Add(a, v(u(c))+3504)) = c5
	*I(p.Add(a, v(u(c))+3516)) = a9
	ba = 18399584
	*I(p.Add(a, v(u(c))+3500)) = ba
	*I(p.Add(a, v(u(c))+3496)) = ba
	ac = a8
o:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	Fn9058(m, ac)
	a = m.M
	if bb != 0 {
		ac = bb
		goto o
	}
n:
	c6 = i(*B(p.Add(a, v(u(c))+3548)))
	if c6 != 1 {
		goto p
	}
	bc = 0
	*I(p.Add(a, v(u(c))+3544)) = bc
	*B(p.Add(a, v(u(c))+3548)) = b(bc)
	c7 = *I(p.Add(a, v(u(c))+3532))
	Fn9058(m, c7)
	a = m.M
p:
	m.G0 = c + 3632
	return C
a:
	c1 = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3492, 4)))
	if a3 == 0 {
		goto q
	}
	a4 = 0
	*I(p.Add(a, v(u(c))+3492)) = a4
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3508, 4)))
	*I(p.Add(a, v(u(c))+3504)) = c2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3516, 4))) = a4
	a5 = 18399584
	*I(p.Add(a, v(u(c))+3500)) = a5
	*I(p.Add(a, v(u(c))+3496)) = a5
	ab = a3
r:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	Fn9058(m, ab)
	a = m.M
	if a6 != 0 {
		ab = a6
		goto r
	}
q:
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3548, 1))))
	if c3 != 1 {
		goto s
	}
	a7 = 0
	*I(p.Add(a, v(u(c))+3544)) = a7
	*B(p.Add(a, v(u(c))+3548)) = b(a7)
	c4 = *I(p.Add(a, v(u(c))+3532))
	Fn9058(m, c4)
	a = m.M
s:
	{
		m.ExcTag = u(c1)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
g:
	return 0
m:
	ai = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = 1
	aj = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = 0
	ak = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = c + 3492
	f = Fn23458(m, l1, ag, l4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if f != 0 {
		goto t
	}
	*I(p.Add(a, v(u(l1))+12)) = ak
	*I(p.Add(a, v(u(l1))+20)) = ai
	bl = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = aj
	Z = bl
	aX = 0
	z = 1
u:
	if Z == 0 {
		goto v
	}
	A = Z
w:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	cV = *I(p.Add(a, u(A)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 12, 4)))
	m.T0[cW].(func(*base.Module, i))(m, A)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto g
	}
	if aY != 0 {
		A = aY
		goto w
	}
v:
	aZ = *I(p.Add(a, v(u(c))+3492))
	if aZ == 0 {
		goto x
	}
	a0 = 0
	*I(p.Add(a, v(u(c))+3492)) = a0
	cY = *I(p.Add(a, v(u(c))+3508))
	*I(p.Add(a, v(u(c))+3504)) = cY
	*I(p.Add(a, v(u(c))+3516)) = a0
	a1 = 18399584
	*I(p.Add(a, v(u(c))+3500)) = a1
	*I(p.Add(a, v(u(c))+3496)) = a1
	aa = aZ
y:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, aa)
	a = m.M
	if a2 != 0 {
		aa = a2
		goto y
	}
x:
	*I(p.Add(a, v(u(l1))+v(k[5]))) = ad
	if aX&base.B2i32(ad == 0) != 1 {
		C = z
		goto c
	}
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6368, 1))))
	if cZ != 0 {
		C = z
		goto c
	}
	Fn43747(m, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	C = z
	goto c
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l0
	bm = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = ak
	E = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = aj
	bn = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ai
	o = 0
z:
	if u(l3) <= u(o) {
		goto A
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 48, 4)))
	al = o << 2
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bp+al)), 0, 4)))
	if l2 != 0 {
		goto B
	}
	F = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if am == F {
		goto C
	}
	an = am + F
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	bs = bq | br
	*B(p.Add(a, u(an))) = b(bs)
D:
	ao = F
E:
	ap = 1
	if ao == 0 {
		o = o + ap
		goto z
	}
	w = E
	x = 0
	y = ap
d:
	cT = Fn23455(m, f)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Z = w
	aX = x
	z = y
	goto u
A:
	q = 0
	bA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18379848), 4)))))
	if bA == 1 {
		e = q
		goto e
	}
	bB = i(*B(p.Add(a, v(u(l1))+1442)))
	if bB&4 == 0 {
		e = q
		goto e
	}
	bC = *I(p.Add(a, v(u(l1))+v(k[6])))
	if bC == 2 {
		e = q
		goto e
	}
	*I(p.Add(a, v(u(c))+3536)) = 0
	bD = Fn28764(m, c+3532, 1529802, 7)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(l0))+252))
	bG = *I(p.Add(a, v(u(l0))+256))
	aq = 0
	Fn26823(m, l1, c+3532, bF, bG, aq, aq)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn9813(m, c+3532, 46)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, v(u(l0))+260))
	bL = *I(p.Add(a, v(u(l0))+264))
	ar = 0
	Fn26823(m, l1, c+3532, bK, bL, ar, ar)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn9813(m, c+3532, 40)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if l3 == 0 {
		goto F
	}
	as = 0
	G = as
	K = as
G:
	at = 0
	*B(p.Add(a, v(u(c))+56)) = b(at)
	*I(p.Add(a, v(u(c))+52)) = at
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*J(p.Add(a, v(u(c))+40)) = 0
	if G == 0 {
		goto H
	}
	bP = Fn9813(m, c+3532, 44)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
H:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR+K)), 0, 4)))
	au = Fn23121(m, l1, bS, c+40)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if au == 0 {
		goto I
	}
	bU = Fn28763(m, c+3532, au)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
J:
	b1 = i(*B(p.Add(a, v(u(c))+56)))
	if b1 != 1 {
		goto K
	}
	aw = 0
	*I(p.Add(a, v(u(c))+52)) = aw
	*B(p.Add(a, v(u(c))+56)) = b(aw)
	b2 = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, b2)
	a = m.M
K:
	ax = G + 1
	if l3 != ax {
		G = ax
		K = K + 4
		goto G
	}
F:
	b3 = Fn9813(m, c+3532, 41)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	e = 1
e:
	*I(p.Add(a, v(u(l1))+v(k[5]))) = f
	b5 = Fn23224(m, l0, l1, c+3488)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto L
	}
	w = E
	x = e
	y = 1
	goto d
B:
	by = Fn23120(m, l1, 0, g, l2+al)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ao = by
	goto E
C:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if bt != 1 {
		goto M
	}
	bu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(bu)
	bv = m.G1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+384)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = bx
M:
	goto D
b:
	bY = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if bZ != 1 {
		goto N
	}
	av = 0
	*I(p.Add(a, v(u(c))+52)) = av
	*B(p.Add(a, v(u(c))+56)) = b(av)
	b0 = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, b0)
	a = m.M
	*J(p.Add(a, v(u(c))+40)) = 0
N:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto a
I:
	bW = Fn28764(m, c+3532, 878768, 4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto J
L:
	if e == 0 {
		be = 0
		goto O
	}
	b7 = *I(p.Add(a, v(u(l1))+v(k[7])))
	if b7 < 0 {
		goto P
	}
	*I(p.Add(a, v(u(l1))+v(k[7]))) = 0
Q:
	ay = 0
	c9 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ay, i(14770832), 8)))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6370, 1))) = b(ay)
	b8 = 1
	*H(p.Add(a, v(u(l1))+v(k[8]))) = h(b8)
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6376, 8))) = c9 + 1
	bd = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = bd & -262145
	be = bd
O:
	Fn23259(m, l1, l0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = bm
	cb = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = bn
	cc = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = E
	cd = *I(p.Add(a, v(u(l0))+216))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 20, 4)))
	aA = 868297
	L = 0
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if aB == L {
		r = aA
		s = L
		goto f
	}
	N = az + 1
	l = aA
	O = aB
R:
	P = O & 255
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if Q != 0 {
		goto S
	}
	r = l
	s = P
f:
	cg = Fn9245(m, s)
	a = m.M
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	ci = Fn9245(m, ch)
	a = m.M
	if cg-ci != 0 {
		goto T
	}
	cj = Fn23218(m, l0, l1, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	n = cj
U:
	*I(p.Add(a, v(u(l1))+12)) = ca
	*I(p.Add(a, v(u(l1))+20)) = cb
	aF = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+8)) = cc
	if e == 0 {
		W = n
		goto h
	}
	*J(p.Add(a, v(u(l1))+1440)) = be
	cn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6368, 1))) = b(cn)
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6369, 1))))
	if co != 1 {
		W = n
		goto h
	}
	cp = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if cp != 0 {
		goto V
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 72, 4)))
	if cq != 3 {
		t = 0
		goto W
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 600, 4)))
	t = cr
W:
	aH = 0
	if t == 1317 {
		goto X
	}
	aI = t
Y:
	if t == 1053 {
		goto Z
	}
	aJ = aI
aa:
	aK = aJ
ab:
	ct = *I(p.Add(a, v(u(c))+3532))
	cu = *I(p.Add(a, v(u(c))+3536))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6370, 1))))
	R = 0
	d = Fn44047(m, c+40, l1, ct, cu, cv, R, R, aK, R)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn43648(m, 18376512, d)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto i
	}
	if cx == 0 {
		S = n
		goto j
	}
	cz = i(*B(p.Add(a, v(u(l1))+v(k[9]))))
	if cz != 1 {
		S = n
		goto j
	}
	aL = 0
	cA = Fn24115(m, l1, 1105, aL, 1, 343080, aL)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto i
	}
	S = 1
j:
	cH = *I(p.Add(a, v(u(l1))+v(k[7])))
	if cH < 0 {
		goto ac
	}
	*I(p.Add(a, v(u(l1))+v(k[7]))) = 0
ad:
	aP = 0
	*B(p.Add(a, v(u(l1))+v(k[10]))) = b(aP)
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[11]))), 32, 4)))
	if aQ == aP {
		goto k
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 24, 4)))
	if aR == 0 {
		goto k
	}
	T = aR
ae:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	Fn9018(m, T, 32)
	a = m.M
	if aS != 0 {
		T = aS
		goto ae
	}
k:
	bf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[12]))), 0, 8))) = bf
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[13]))), 0, 8))) = bf
	cI = 11010312
	aT = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aT
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-12)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+cJ)), 0, 4))) = cK
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if aU == 0 {
		goto af
	}
	Fn9058(m, aU)
	a = m.M
af:
	*I(p.Add(a, u(d))) = 11011844
	aV = *I(p.Add(a, v(u(d))+4))
	if aV == 0 {
		goto ag
	}
	cL = i(*B(p.Add(a, v(u(d))+8)))
	if cL != 1 {
		goto ah
	}
	Fn9058(m, aV)
	a = m.M
ah:
	*I(p.Add(a, v(u(d))+4)) = 0
ag:
	W = S
h:
	if W != 0 {
		goto l
	}
	cM = *I(p.Add(a, v(u(l1))+v(k[5])))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(cM)), 32, 1))))
	if cN == 0 {
		goto ai
	}
	X = 0
aj:
	Y = *I(p.Add(a, v(u(c))+3488))
	if Y == 0 {
		w = aF
		x = e
		y = X
		goto d
	}
	cQ = *I(p.Add(a, v(u(l1))+v(k[14])))
	if Y == cQ {
		goto ak
	}
	aW = l1 + 3240
	cR = Fn9546(m, aW)
	a = m.M
	*I(p.Add(a, v(u(l1))+v(k[14]))) = Y
	cS = Fn9550(m, aW)
	a = m.M
ak:
	w = aF
	x = e
	y = X
	goto d
P:
	*I(p.Add(a, v(u(l1))+v(k[15]))) = 0
	goto Q
T:
	cl = Fn23221(m, l0, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	n = cl
	goto U
al:
	r = aD
	s = L
	goto f
S:
	if O&255 == Q {
		goto am
	}
	ce = Fn9245(m, P)
	a = m.M
	cf = Fn9245(m, Q)
	a = m.M
	if ce != cf {
		r = l
		s = P
		goto f
	}
am:
	aC = 1
	aD = l + aC
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if aE != 0 {
		N = N + aC
		l = aD
		O = aE
		goto R
	}
	goto al
V:
	cs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	aK = cs
	goto ab
X:
	aI = aH
	goto Y
Z:
	aJ = aH
	goto aa
i:
	cC = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cD = 11010312
	aM = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aM
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aM+-12)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+cE)), 0, 4))) = cF
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if aN == 0 {
		goto an
	}
	Fn9058(m, aN)
	a = m.M
an:
	*I(p.Add(a, u(d))) = 11011844
	aO = *I(p.Add(a, v(u(d))+4))
	if aO == 0 {
		goto ao
	}
	cG = i(*B(p.Add(a, v(u(d))+8)))
	if cG != 1 {
		goto ap
	}
	Fn9058(m, aO)
	a = m.M
ap:
	*I(p.Add(a, v(u(d))+4)) = 0
ao:
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto a
ac:
	*I(p.Add(a, v(u(l1))+v(k[15]))) = 0
	goto ad
l:
	X = 1
	goto aj
ai:
	cO = *I(p.Add(a, v(u(l0))+260))
	*I(p.Add(a, u(c))) = cO
	Fn52178(m, 1321, 0, c)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto l
	goto g
}
func Fn23949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bT, c, aI, bU, bV, am, aJ, an, aK, aL, aM, W, ao, ap, d, K i
	var q, r, s, bW, bX, bY, aN, aO, bZ, aq, b0, b1, b2, aP, b3, aQ i
	var b4, aR, b5, b6, aS, b7, l, b8, b9, ca, cb, e, cc, cd, o, ce i
	var aT, aU, X, L, cf, ar, aV, as, cg, ch, ci, at, au, av, aW, aX i
	var aY, aZ, a0, aw, a1, N, n, cj, a2, ck, a3, a4, a5, cl, cm, O i
	var cn, Y, co, cp, g, cq, t, cr, cs, w, a6, a7, ct, Z, P, a8 i
	var a9, ba, cu, cv, cw, cx, bb, ax, cy, bc, x, cz, G, cA, bd, aa i
	var cB, cC, Q, cD, R, ab, be, cE, bf, cF, bg, cG, cH, bh, bi, cI i
	var bj, cJ, y, bk, z, bl, bm, cK, ac, T, bn, bo, bp, cL, cM, cN i
	var cO, bq, ay, cP, br, bs, bt, cQ, A, cR, C, bu, bv, cS, ad, U i
	var bw, bx, by, cT, cU, cV, cW, bz, az, cX, cY, cZ, c0, c1, c2, ae i
	var c3, c4, c5, c6, c7, c8, c9, da, aA, bA, aB, bB, bC, bD, D, bE i
	var db, E, V, bF, bG, aC, dc, bH, af, bI, dd, aD, de, bJ, df, ag i
	var ah, aE, bK, dg, ai, aj, ak, al, dh, bL, aF, bM, aG, bN, bO, bP i
	var bQ, aH, di, dj, dk j
	var bR, bS f
	_, _, _ = cc, cz, cD
	bT = m.G0
	c = bT - 912
	m.G0 = c
	bQ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 888, 8))) = bQ
	*J(p.Add(a, v(u(c))+880)) = bQ
	base.MemoryFill(m, c+464, i(0), i(413))
	*J(p.Add(a, v(u(c))+456)) = 0
	base.MemoryFill(m, c+40, i(0), i(413))
	aI = c + 24
	aH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aH
	*J(p.Add(a, v(u(c))+8)) = aH
	*I(p.Add(a, v(u(c))+32)) = 1065353216
	Fn23950(m, c+8, 10)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto r
	}
	W = c + 892
	ao = l4 & 4096
	ap = 0
	d = l1
	K = ap
	q = ap
	r = ap
	s = 0
s:
	if d == 0 {
		goto j
	}
	if d == l2 {
		goto j
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4)))
	switch bW {
	case 0:
		goto t
	case 1:
		ai = K
		aj = q
		ak = r
		al = s
		goto d
	default:
	}
b:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	if 5 < aq {
		goto u
	}
	b0 = *I(p.Add(a, v(u(d))+572))
	if b0 != 2 {
		ai = K
		aj = q
		ak = r
		al = s
		goto d
	}
u:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 4, 4)))
	if b2 == 32 {
		aP = q
		goto v
	}
	aP = base.B2i32(aq != 7) | q
v:
	if aq == 7 {
		ag = r
		ah = s
		goto e
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6232, 1))))
	if b3 != 1 {
		goto w
	}
	aQ = 0
	Fn52178(m, 1792, aQ, aQ)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
c:
	bL = 1
x:
	aF = c + 8
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	if bM == 0 {
		goto y
	}
	aG = bM
z:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	Fn9058(m, aG)
	a = m.M
	if bN != 0 {
		aG = bN
		goto z
	}
y:
	bO = *I(p.Add(a, u(aF)))
	bP = 0
	*I(p.Add(a, u(aF))) = bP
	if bO == bP {
		goto A
	}
	Fn9058(m, bO)
	a = m.M
A:
	m.G0 = c + 912
	return bL
r:
	bV = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = c + 8
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	if aJ == 0 {
		goto B
	}
	an = aJ
C:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	Fn9058(m, an)
	a = m.M
	if aK != 0 {
		an = aK
		goto C
	}
B:
	aL = *I(p.Add(a, u(am)))
	aM = 0
	*I(p.Add(a, u(am))) = aM
	if aL == aM {
		goto D
	}
	Fn9058(m, aL)
	a = m.M
D:
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
E:
	return 0
d:
	dh = *I(p.Add(a, v(u(d))+4))
	d = dh
	K = ai
	q = aj
	r = ak
	s = al
	goto s
e:
	aE = *I(p.Add(a, v(u(c))+892))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 636, 4))) = aE
	if aE == 0 {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4))) = d + 636
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 640, 4))) = W
	bK = d + 628
	*I(p.Add(a, v(u(c))+892)) = bK
	dg = *I(p.Add(a, v(u(c))+888))
	*I(p.Add(a, v(u(c))+888)) = dg + 1
	ai = bK
	aj = aP
	ak = ag
	al = ah
	goto d
f:
	bF = *I(p.Add(a, v(u(c))+8))
	bG = bF + V<<2
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	if aC != 0 {
		goto G
	}
	dc = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, u(n))) = dc
	*I(p.Add(a, v(u(c))+20)) = n
	*I(p.Add(a, u(bG))) = c + 20
	bH = *I(p.Add(a, u(n)))
	if bH == 0 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	bI = E + -1
	if E&bI != 0 {
		goto H
	}
	aD = af & bI
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(bF+aD<<2)), 0, 4))) = n
k:
	bJ = 1
	df = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = df + bJ
	ag = bJ
	ah = V
	goto e
I:
	D = *I(p.Add(a, v(u(c))+12))
	bE = D + -1
	if D&bE != 0 {
		goto J
	}
	E = D
	V = bE & l
	goto f
a:
	da = i(m.ExcTag)
	dk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = c + 8
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	if bA == 0 {
		goto K
	}
	aB = bA
L:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	Fn9058(m, aB)
	a = m.M
	if bB != 0 {
		aB = bB
		goto L
	}
K:
	bC = *I(p.Add(a, u(aA)))
	bD = 0
	*I(p.Add(a, u(aA))) = bD
	if bC == bD {
		goto M
	}
	Fn9058(m, bC)
	a = m.M
M:
	{
		m.ExcTag = u(da)
		m.ExcVals[0] = v(dk)
		m.ExcPending = 1
	}
	goto E
j:
	if ao != 0 {
		goto g
	}
	if K == 0 {
		goto g
	}
	O = l5 + 8
	cn = *I(p.Add(a, v(u(c))+20))
	Y = cn
N:
	if Y == 0 {
		goto O
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = Fn16235(m, 424, cp, 9685386)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 416, 8))) = 0
	base.MemoryFill(m, g, i(0), i(413))
	t = g + 20
	cr = 3
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 6, 1))) = b(cr)
	w = 0
P:
	a6 = t + w
	if w == 192 {
		goto Q
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cs+w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a6+7)), 0, 1))) = b(a7)
	if a7 != 0 {
		w = w + 1
		goto P
	}
R:
	*H(p.Add(a, v(u(t))+2)) = h(w)
	Z = 0
	P = w + 8
S:
	a8 = t + P
	if Z == 192 {
		goto T
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+i(k[16]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))) = b(a9)
	ba = 1
	if a9 != 0 {
		Z = Z + ba
		P = P + ba
		goto S
	}
U:
	cv = P + -5
	*H(p.Add(a, u(t))) = h(cv)
	cw = i(*H(p.Add(a, v(u(t))+2)))
	cx = P - cw + -8
	*H(p.Add(a, v(u(t))+4)) = h(cx)
	*I(p.Add(a, v(u(g))+420)) = 5578
	*I(p.Add(a, v(u(g))+416)) = 514683
	bb = 0
	*I(p.Add(a, v(u(g))+16)) = bb
	*J(p.Add(a, u(g))) = 4294967296
	ax = *I(p.Add(a, v(u(c))+892))
	*I(p.Add(a, v(u(g))+8)) = ax
	if ax == bb {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4))) = g + 8
V:
	*I(p.Add(a, v(u(g))+12)) = W
	*I(p.Add(a, v(u(c))+892)) = g
	cy = *I(p.Add(a, v(u(c))+888))
	*I(p.Add(a, v(u(c))+888)) = cy + 1
	if l5 == 0 {
		goto m
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	x = *I(p.Add(a, v(u(l5))+4))
	cz = base.B2i32(x < 0)
	if x < 0 {
		goto W
	}
	G = x
X:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	if -1 < x {
		goto Y
	}
	bd = cA
Z:
	if G != bd {
		goto n
	}
	if G < 1 {
		goto n
	}
	aa = Fn52206(m, G<<3, 16)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if aa == 0 {
		goto m
	}
	cC = *I(p.Add(a, v(u(l5))+12))
	Q = *I(p.Add(a, v(u(l5))+4))
	cD = base.B2i32(Q < 0)
	if Q < 0 {
		goto aa
	}
	R = Q
ab:
	if R == 0 {
		goto ac
	}
	ab = 0
	be = R
ad:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if Q < 0 {
		goto ae
	}
	bf = O
af:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(bf+ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+ab)), 0, 4))) = cF
	bg = be + -1
	if bg != 0 {
		ab = ab + 4
		be = bg
		goto ad
	}
ac:
	if -1 < Q {
		goto ag
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn9058(m, cG)
	a = m.M
ag:
	*I(p.Add(a, v(u(l5))+16)) = G << 1
	*I(p.Add(a, v(u(l5))+8)) = aa
	*I(p.Add(a, v(u(l5))+4)) = -1
	br = aa + R<<2
	bs = R
ah:
	*I(p.Add(a, v(u(l5))+12)) = bs + 1
	bt = br
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = g
m:
	cQ = *I(p.Add(a, u(Y)))
	Y = cQ
	goto N
t:
	bX = *I(p.Add(a, v(u(d))+172))
	if bX != 0 {
		goto b
	}
	bY = *I(p.Add(a, v(u(d))+156))
	if bY != 0 {
		goto b
	}
	aN = *I(p.Add(a, v(u(d))+100))
	if aN == 0 {
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if aO == 0 {
		goto b
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 332, 4)))
	if bZ != 0 {
		ai = K
		aj = q
		ak = r
		al = s
		goto d
	}
	goto b
w:
	aR = 1
	if ao != 0 {
		ag = aR
		ah = s
		goto e
	}
	b5 = *I(p.Add(a, v(u(d))+12))
	b6 = *I(p.Add(a, v(u(d))+480))
	aS = Fn9782(m, c+896, b5, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	l = Fn12247(m, c+911, aS)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 907, 1))))
	if -1 < b9 {
		goto aj
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	cb = *I(p.Add(a, v(u(c))+904))
	Fn9018(m, ca, cb&2147483647)
	a = m.M
aj:
	e = *I(p.Add(a, v(u(c))+12))
	if e == 0 {
		N = s
		goto h
	}
	cc = base.B2i32(1 < u(base.I32_popcnt(e)))
	if 1 < u(base.I32_popcnt(e)) {
		goto ak
	}
	o = (e + -1) & l
o:
	ce = *I(p.Add(a, v(u(c))+8))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ce+o<<2)), 0, 4)))
	if aT == 0 {
		N = o
		goto h
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if aU == 0 {
		N = o
		goto h
	}
	X = aU
al:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if L == l {
		goto am
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto an
	}
	ar = L & (e + -1)
p:
	if ar == o {
		goto i
	}
	N = o
h:
	n = Fn23952(m, aI, 1, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = l
	a2 = 0
	*I(p.Add(a, u(n))) = a2
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = d
	bR = *F(p.Add(a, v(u(c))+32))
	ck = *I(p.Add(a, v(u(c))+28))
	bS = base.F32_convert_i32_u(ck + 1)
	if e == a2 {
		goto ao
	}
	if base.F32_lt(base.F32_mul(bR, base.F32_convert_i32_u(e)), bS) == 0 {
		E = e
		V = N
		goto f
	}
ao:
	a3 = e<<1 | (base.B2i32(u(e) < 3) | base.B2i32(e&(e+-1) != 0))
	a4 = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(bS, bR)))
	if u(a4) < u(a3) {
		goto ap
	}
	a5 = a4
aq:
	Fn23950(m, c+8, a5)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto ar
	}
	goto I
ak:
	if u(l) < u(e) {
		o = l
		goto o
	}
	cd = base.I32_rem_u_s(l, e)
	o = cd
	goto o
as:
	N = o
	goto h
i:
	a1 = *I(p.Add(a, u(X)))
	if a1 != 0 {
		X = a1
		goto al
	}
	goto as
am:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 480, 4)))
	cg = *I(p.Add(a, v(u(d))+480))
	if as != cg {
		goto i
	}
	ch = *I(p.Add(a, v(u(aV))+12))
	ci = *I(p.Add(a, v(u(d))+12))
	at = 0
	if as == at {
		aw = at
		goto q
	}
	au = ch
	av = ci
	aW = as
at:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if aX != aY {
		goto au
	}
	aZ = 1
	a0 = aW + -1
	if a0 != 0 {
		au = au + aZ
		av = av + aZ
		aW = a0
		goto at
	}
	aw = at
q:
	if aw == 0 {
		ag = aR
		ah = o
		goto e
	}
	goto i
an:
	if u(L) < u(e) {
		ar = L
		goto p
	}
	cf = base.I32_rem_u_s(L, e)
	ar = cf
	goto p
au:
	aw = aX - aY
	goto q
ar:
	cm = i(m.ExcTag)
	dj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, n)
	a = m.M
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(dj)
		m.ExcPending = 1
	}
	goto a
ap:
	a5 = a3
	goto aq
g:
	if q&1 == 0 {
		goto av
	}
	A = c + 60
	cR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 6, 1))) = b(cR)
	C = 0
aw:
	bu = A + C
	if C == 192 {
		goto ax
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[16]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bu+7)), 0, 1))) = b(bv)
	if bv != 0 {
		C = C + 1
		goto aw
	}
ay:
	*H(p.Add(a, v(u(A))+2)) = h(C)
	ad = 0
	U = C + 8
az:
	bw = A + U
	if ad == 192 {
		goto aA
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+i(k[16]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))) = b(bx)
	by = 1
	if bx != 0 {
		ad = ad + by
		U = U + by
		goto az
	}
aB:
	cU = U + -5
	*H(p.Add(a, u(A))) = h(cU)
	cV = i(*H(p.Add(a, v(u(A))+2)))
	cW = U - cV + -8
	*H(p.Add(a, v(u(A))+4)) = h(cW)
	*I(p.Add(a, v(u(c))+460)) = 5598
	*I(p.Add(a, v(u(c))+456)) = 514683
	bz = 0
	*I(p.Add(a, v(u(c))+56)) = bz
	*J(p.Add(a, v(u(c))+40)) = 4294967296
	az = *I(p.Add(a, v(u(c))+892))
	*I(p.Add(a, v(u(c))+48)) = az
	if az == bz {
		goto aC
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4))) = c + 48
aC:
	*I(p.Add(a, v(u(c))+52)) = W
	cX = *I(p.Add(a, v(u(c))+888))
	*I(p.Add(a, v(u(c))+888)) = cX + 1
	*I(p.Add(a, v(u(c))+892)) = c + 40
av:
	cY = Fn15020(m, l0+776, c+888, base.I64_extend_i32_u(l3))
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto c
	}
	if base.B2i32(l4&8|ao == 0)&r != 1 {
		goto aD
	}
	c0 = Fn15141(m, l0, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 0 {
		goto c
	}
aD:
	c2 = *I(p.Add(a, v(u(c))+20))
	ae = c2
aE:
	if ae == 0 {
		goto aF
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 12, 4)))
	c5 = Fn25108(m, l0, c4, 0)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		goto c
	}
	c7 = *I(p.Add(a, u(ae)))
	ae = c7
	goto aE
O:
	if r&1 == 0 {
		goto g
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5852, 4)))
	if cI == 0 {
		goto aG
	}
	bj = 0
	Fn52178(m, 1223, bj, bj)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto c
Q:
	ct = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a6+7)), 0, 1))) = b(ct)
	goto R
T:
	cu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))) = b(cu)
	goto U
n:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if x < 0 {
		goto aH
	}
	bh = O
aI:
	bi = bh + G<<2
	if x < 0 {
		br = bi
		bs = bc
		goto ah
	}
	*I(p.Add(a, v(u(l5))+4)) = x + 1
	bt = bi
	goto ai
W:
	G = bc
	goto X
Y:
	bd = 1
	goto Z
aa:
	R = cC
	goto ab
ae:
	bf = cE
	goto af
aH:
	bh = cH
	goto aI
aG:
	y = c + 484
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 6, 1))) = b(bk)
	z = bk
aJ:
	bl = y + z
	if z == 192 {
		goto aK
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[16]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bl+7)), 0, 1))) = b(bm)
	if bm != 0 {
		z = z + 1
		goto aJ
	}
aL:
	*H(p.Add(a, v(u(y))+2)) = h(z)
	ac = 0
	T = z + 8
aM:
	bn = y + T
	if ac == 192 {
		goto aN
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+i(k[16]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))) = b(bo)
	bp = 1
	if bo != 0 {
		ac = ac + bp
		T = T + bp
		goto aM
	}
aO:
	cM = T + -5
	*H(p.Add(a, u(y))) = h(cM)
	cN = i(*H(p.Add(a, v(u(y))+2)))
	cO = T - cN + -8
	*H(p.Add(a, v(u(y))+4)) = h(cO)
	*I(p.Add(a, v(u(c))+884)) = 5591
	*I(p.Add(a, v(u(c))+880)) = 514683
	bq = 0
	*I(p.Add(a, v(u(c))+480)) = bq
	*J(p.Add(a, v(u(c))+464)) = 0
	ay = *I(p.Add(a, v(u(c))+892))
	*I(p.Add(a, v(u(c))+472)) = ay
	if ay == bq {
		goto aP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4))) = c + 472
aP:
	*I(p.Add(a, v(u(c))+476)) = W
	cP = *I(p.Add(a, v(u(c))+888))
	*I(p.Add(a, v(u(c))+888)) = cP + 1
	*I(p.Add(a, v(u(c))+892)) = c + 464
	goto g
aK:
	cK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bl+7)), 0, 1))) = b(cK)
	goto aL
aN:
	cL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))) = b(cL)
	goto aO
ax:
	cS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bu+7)), 0, 1))) = b(cS)
	goto ay
aA:
	cT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))) = b(cT)
	goto aB
aF:
	c8 = Fn23953(m, l0, l1, l2, l3, l4)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bL = c8
	goto x
J:
	if !(u(D) <= u(l)) {
		E = D
		V = l
		goto f
	}
	db = base.I32_rem_u_s(l, D)
	E = D
	V = db
	goto f
G:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, u(n))) = de
	*I(p.Add(a, u(aC))) = n
	goto k
H:
	if u(af) < u(E) {
		aD = af
		goto l
	}
	dd = base.I32_rem_u_s(af, E)
	aD = dd
	goto l
}
func Fn25660(m *base.Module, l0 int32) int32 {
	a := m.M
	var aM, c, U, aN, aO, aP, aQ, x, y, f, aR, aS, F, G, aT, z i
	var r, A, V, W, K, C, D, X, aU, aV, E, s, d, Y, aW, aX i
	var Z, aY, aZ, aa, L, a0, ab, a1, a2, a3, a4, t, a5, ac, g, a6 i
	var N, ad, a7, a8, a9, ae, ba, bb, bc, bd, be, bf, bg, bh, bi, af i
	var bj, bk, ag, bl, bm, bn, ah, bo, l, ai, n, bp, bq, br, bs, bt i
	var bu, bv, aj, ak, bw, bx, by, bz, bA, bB, bC, al, bD, bE, am, bF i
	var bG, bH, an, ao, bI, ap, bJ, bK, bL, bM, bN, aq, bO, bP, ar, bQ i
	var as, at, bR, O, au, bS, bT, bU, av, P, aw, bV, bW, ax, bX, bY i
	var ay, bZ, b0, b1, b2, e, az, b3, b4, w, b5, b6, b7, b8, b9, Q i
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, aA, cn, co i
	var cp, cq, cr, aB, cs, aC, ct, cu, cv, cw, cx, cy, cz, cA, o, cB i
	var cC, aD, R, cD, aE, q, cE, cF, cG, cH, cI, aF, cJ, cK, cL, cM i
	var cN, cO, cP, cQ, aG, cR, cS, cT, cU, aH, T, cV i
	var aI, cW, cX, cY, cZ, c0, c1, aJ, aK, aL, c2, c3, c4 j
	_, _ = cw, cz
	aM = m.G0
	c = aM - 64
	m.G0 = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	aN = i(*B(p.Add(a, v(u(l0))+385)))
	if aN != 0 {
		goto f
	}
	aO = *I(p.Add(a, v(u(l0))+448))
	if aO != 0 {
		goto f
	}
	aP = *I(p.Add(a, v(u(l0))+432))
	if aP != 0 {
		goto f
	}
	if U == 0 {
		goto z
	}
f:
	aQ = *I(p.Add(a, v(u(l0))+4))
	z = l0 + 4
	r = aQ + 6936
	A = 0
p:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	if V == W {
		E = z
		s = r
		d = A
		goto g
	}
	K = z
	C = r
	D = A
	X = V
A:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if aU == 0 {
		E = K
		s = C
		d = D
		goto g
	}
	Fn20658(m, c+48, C, 1, 0, 128)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		o = D
		goto h
	}
	E = K
	s = C
	d = D
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if Y == 0 {
		goto q
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aW == 0 {
		goto q
	}
	Fn20658(m, c+32, s, 1, 31984, 128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto i
	}
q:
	Z = *I(p.Add(a, v(u(l0))+432))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	aZ = *I(p.Add(a, v(u(l0))+380))
	aa = 0
	L = Fn25702(m, l0, Z, aY, base.B2i32(aZ == aa), l0+387, aa)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ab = 1
	*B(p.Add(a, v(u(l0))+444)) = b(ab)
	*I(p.Add(a, v(u(l0))+432)) = L
	*I(p.Add(a, v(u(l0))+440)) = base.B2i32(L != 0)
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 8964, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 72, 4)))
	if a3 == 3 {
		Q = ab
		goto B
	}
	if Z == 0 {
		goto r
	}
	if L != 0 {
		goto r
	}
	a4 = 1
	*B(p.Add(a, v(u(l0))+396)) = b(a4)
r:
	t = l0 + 448
	a5 = *I(p.Add(a, v(u(l0))+16))
	ac = *I(p.Add(a, v(u(l0))+76))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(a5+ac<<2)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l0))+72))
	if a6-ac != 1 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+448))
	ad = 0
	a7 = i(*B(p.Add(a, v(u(l0))+385)))
	if (base.B2i32(N != ad)|a7)&1 == ad {
		goto b
	}
	a8 = *I(p.Add(a, v(u(l0))+316))
	if a8 != 0 {
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 144, 4)))
	if ae == 0 {
		goto C
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if ba == 17 {
		goto b
	}
C:
	if N == 0 {
		goto j
	}
	bb = *I(p.Add(a, v(u(l0))+380))
	if bb != 0 {
		goto j
	}
	bc = Fn25704(m, g, 14874, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto j
	}
	aI = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = aI
	be = 0
	*B(p.Add(a, v(u(l0))+89)) = b(be)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+453)), 0, 8))) = aI
j:
	bf = i(*B(p.Add(a, v(u(l0))+385)))
	if bf != 1 {
		goto b
	}
	bg = *I(p.Add(a, v(u(l0))+224))
	bh = Fn25704(m, g, 14875, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto b
	}
	af = 0
	*B(p.Add(a, v(u(l0))+385)) = b(af)
	bj = i(*B(p.Add(a, v(u(c))+32)))
	if bj&1 == af {
		goto b
	}
	bk = *I(p.Add(a, v(u(c))+36))
	ag = 0
	Fn20661(m, bk, 369387, 369366, 4, ag, ag)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = i(*B(p.Add(a, v(u(c))+32)))
	if bm&1 == 0 {
		goto b
	}
	bn = *I(p.Add(a, v(u(c))+36))
	ah = 0
	Fn20661(m, bn, 96746, 369366, 4, ah, ah)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	l = l0 + 432
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if ai != 0 {
		e = ai
		goto c
	}
	n = 0
	bp = *I(p.Add(a, v(u(l0))+316))
	if bp != 0 {
		e = n
		goto c
	}
	if U != 0 {
		e = n
		goto c
	}
	bq = i(*B(p.Add(a, v(u(l0))+385)))
	if bq&1 == 0 {
		e = n
		goto c
	}
	br = *I(p.Add(a, v(u(l0))+72))
	bs = *I(p.Add(a, v(u(l0))+76))
	if br-bs == 1 {
		goto D
	}
	bt = *I(p.Add(a, u(l0)))
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 448, 8)))
	if cW != 1 {
		e = n
		goto c
	}
	bu = *I(p.Add(a, v(u(l0))+380))
	if bu == 0 {
		goto s
	}
	e = n
c:
	az = 0
	*B(p.Add(a, v(u(l0))+388)) = b(az)
	b3 = *I(p.Add(a, v(u(l0))+532))
	b4 = *I(p.Add(a, v(u(l0))+380))
	w = Fn25702(m, l0, e, b3, base.B2i32(b4 == az), l0+388, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = 1
	*B(p.Add(a, v(u(l0))+460)) = b(b6)
	*I(p.Add(a, v(u(l0))+448)) = w
	*I(p.Add(a, v(u(l0))+456)) = base.B2i32(w != 0)
	b7 = *I(p.Add(a, v(u(l0))+4))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 8964, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 72, 4)))
	if b9 != 3 {
		goto E
	}
	Q = 1
B:
	*I(p.Add(a, v(u(l0))+420)) = Q
	q = Q
d:
	cE = i(*B(p.Add(a, v(u(c))+32)))
	if cE&1 == 0 {
		goto F
	}
	cF = *I(p.Add(a, v(u(c))+36))
	cG = *I(p.Add(a, v(u(c))+40))
	cH = i(*B(p.Add(a, v(u(c))+34)))
	cI = i(*B(p.Add(a, v(u(c))+33)))
	if cI != 0 {
		goto G
	}
	aF = 2
H:
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aF)), 10214465, 1))))
	Fn20663(m, cF, cG, cH, cJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto I
	}
F:
	cM = i(*B(p.Add(a, v(u(c))+48)))
	if cM&1 == 0 {
		goto J
	}
	cN = *I(p.Add(a, v(u(c))+52))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	cP = i(*B(p.Add(a, v(u(c))+50)))
	cQ = i(*B(p.Add(a, v(u(c))+49)))
	if cQ != 0 {
		goto K
	}
	aG = 2
L:
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(aG)), 10214465, 1))))
	Fn20663(m, cN, cO, cP, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto M
	}
J:
	if d == 0 {
		goto k
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = cU + -1
	aH = *I(p.Add(a, u(d)))
	if aH == 0 {
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if T == 0 {
		goto k
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	*I(p.Add(a, v(u(T))+4)) = cV + -1
k:
	m.G0 = c + 64
	return q
N:
	if ct == 0 {
		q = aC
		goto d
	}
	aE = 0
	*B(p.Add(a, v(u(l0))+88)) = b(aE)
	q = aE
	goto d
O:
	q = 1
	goto d
h:
	cB = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if o == 0 {
		goto l
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(o))+4)) = cC + -1
	aD = *I(p.Add(a, u(o)))
	if aD == 0 {
		goto l
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if R == 0 {
		goto l
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	*I(p.Add(a, v(u(R))+4)) = cD + -1
l:
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
t:
	return 0
z:
	x = l0 + 4
	y = *I(p.Add(a, v(u(l0))+4))
	f = y + 6936
	aR = *I(p.Add(a, v(u(l0))+316))
	if aR != 0 {
		z = x
		r = f
		A = 0
		goto p
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 6940, 4)))
	*I(p.Add(a, v(u(y))+v(k[17]))) = aS + 1
	F = *I(p.Add(a, v(u(y))+v(k[18])))
	if F == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
		E = x
		s = f
		d = f
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if G == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
		K = x
		C = f
		D = f
		X = F
		goto A
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(G))+4)) = aT + 1
	z = x
	r = f
	A = f
	goto p
i:
	cy = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cz = Fn10058(m, c+48)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		o = d
		goto h
	}
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	o = d
	goto h
a:
	cv = i(m.ExcTag)
	c2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = Fn10058(m, c+32)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto i
	}
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(c2)
		m.ExcPending = 1
	}
	goto i
E:
	if e == 0 {
		goto P
	}
	if w != 0 {
		goto m
	}
	ca = 0
	*B(p.Add(a, v(u(l0))+385)) = b(ca)
P:
	if w != 0 {
		goto m
	}
	cb = i(*B(p.Add(a, v(u(l0))+89)))
	if cb&1 == 0 {
		goto m
	}
	aK = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aK
	cc = 1
	*B(p.Add(a, v(u(l0))+387)) = b(cc)
	cd = 256
	*H(p.Add(a, v(u(l0))+385)) = h(cd)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+437)), 0, 8))) = aK
m:
	Fn26748(m, l0, w)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, v(u(l0))+324))
	*I(p.Add(a, v(u(l0))+84)) = cf
	cg = *I(p.Add(a, v(u(l0))+448))
	ch = *I(p.Add(a, v(u(l0))+432))
	ci = Fn26747(m, cg, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto u
	}
	ck = i(*B(p.Add(a, v(u(l0))+524)))
	if ck&1 != 0 {
		goto u
	}
	cl = *I(p.Add(a, u(l0)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 472, 4)))
	if cm != 1 {
		goto Q
	}
u:
	aA = 0
	cn = *I(p.Add(a, v(u(l0))+448))
	if cn != 0 {
		q = aA
		goto d
	}
	co = *I(p.Add(a, v(u(l0))+316))
	if co == 0 {
		q = aA
		goto d
	}
Q:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if cp == 0 {
		goto v
	}
	aL = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aL
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+437)), 0, 8))) = aL
	cq = i(*B(p.Add(a, v(u(c))+32)))
	if cq&1 == 0 {
		goto v
	}
	cr = *I(p.Add(a, v(u(c))+36))
	aB = 0
	Fn20661(m, cr, 32043, 369366, 4, aB, aB)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
v:
	aC = 0
	ct = Fn25687(m, l0, aC)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto N
s:
	aj = l0 + 272
	ak = -1
	*I(p.Add(a, v(u(c))+28)) = ak
	*I(p.Add(a, v(u(c))+24)) = ak
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bw != 0 {
		goto R
	}
	am = 0
S:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = cY
	bG = *I(p.Add(a, v(u(l0))+4))
	bH = *I(p.Add(a, v(u(l0))+224))
	cZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = cZ
	an = 1
	ao = Fn25707(m, bG, c, am, bH, an, an, c+23)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ao == 0 {
		goto T
	}
	ap = 0
	*B(p.Add(a, v(u(l0))+460)) = b(ap)
	*J(p.Add(a, v(u(l0))+452)) = 4294967299
	*I(p.Add(a, v(u(l0))+448)) = ao
	bJ = i(*B(p.Add(a, v(u(l0))+396)))
	if bJ != 1 {
		aq = ap
		goto U
	}
	c0 = *J(p.Add(a, v(u(l0))+160))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	bM = Fn25706(m, g, t, c0, 1, bL+144, c+24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aq = bM
U:
	bO = *I(p.Add(a, u(l0)))
	bP = *I(p.Add(a, v(u(l0))+224))
	ar = 0
	Fn26736(m, bO, aj, bP, ar, ar)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(c))+24))
	if as < 0 {
		goto n
	}
	at = *I(p.Add(a, v(u(c))+28))
	if at < 0 {
		goto n
	}
	if as == at {
		goto n
	}
	bR = 0
	*B(p.Add(a, v(u(l0))+396)) = b(bR)
n:
	O = *I(p.Add(a, v(u(l0))+432))
	au = i(*B(p.Add(a, v(u(c))+23)))
	if aq&au != 0 {
		goto w
	}
	c1 = *J(p.Add(a, v(u(l0))+160))
	if c1 == -1 {
		goto w
	}
	if O == 0 {
		goto x
	}
	bS = i(*B(p.Add(a, v(u(l0))+396)))
	if bS&1 != 0 {
		goto x
	}
	bT = 0
	*B(p.Add(a, v(u(l0))+385)) = b(bT)
e:
	ax = 1
	*B(p.Add(a, v(u(l0))+89)) = b(ax)
	bX = i(*B(p.Add(a, v(u(c))+32)))
	if bX&ax == 0 {
		goto o
	}
	bY = *I(p.Add(a, v(u(c))+36))
	ay = 0
	Fn20661(m, bY, 32120, 369366, 4, ay, ay)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
o:
	b2 = *I(p.Add(a, u(t)))
	e = b2
	goto c
D:
	bv = *I(p.Add(a, v(u(l0))+380))
	if bv != 0 {
		e = n
		goto c
	}
	goto s
R:
	cX = *J(p.Add(a, v(u(l0))+160))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 4)))
	bz = Fn25706(m, g, l, cX, 1, by+152, c+28)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+396)) = b(bz)
	bB = *I(p.Add(a, u(l0)))
	bC = *I(p.Add(a, v(u(l0))+224))
	al = 0
	Fn26736(m, bB, aj, bC, al, al)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, u(l)))
	am = bE
	goto S
T:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 6323, 1))))
	if b1 != 0 {
		goto O
	}
	goto o
x:
	aJ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+453)), 0, 8))) = aJ
	goto o
w:
	bU = 0
	*B(p.Add(a, v(u(l0))+385)) = b(bU)
	if O != 0 {
		goto y
	}
	av = *I(p.Add(a, v(u(l0))+448))
	if av == 0 {
		goto y
	}
	P = av
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4))) = 1
	aw = *I(p.Add(a, u(P)))
	if aw != 0 {
		P = aw
		goto V
	}
	goto e
y:
	if O == 0 {
		goto e
	}
	if au&1 == 0 {
		goto e
	}
	bV = i(*B(p.Add(a, v(u(l0))+396)))
	if bV&1 == 0 {
		goto e
	}
	bW = 0
	*B(p.Add(a, v(u(l0))+336)) = b(bW)
	goto e
I:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aF = 3
	goto H
M:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aG = 3
	goto L
}
func Fn26897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, bh, c, ah, ai, bi, aj, ak, al, g, x, F, am, an, bj, bk i
	var ao, X, bl, ap, l, bm, bn, aq, bo, ar, bp, bq, as, br, bs, f i
	var bt, bu, bv, at, au, bw, bx, d, by, av, bz, G, bA, aw, bB, Y i
	var bC, ax, bD, ay, bE, bF, bG, bH, az, bI, y, bJ, aA, aB, bK, Z i
	var aC, aD, bL, bM, bN, bO, aE, bP, aF, bQ, aG, bR, aH, K, bS, bT i
	var aI, bU, bV, aJ, bW, bX, bY, bZ, b0, b1, b2, aK, b3, aL, aM, aN i
	var b4, L, z, b5, aa, b6, b7, b8, e, o, aO, b9, ca, cb, cc, cd i
	var ce, cf, n, cg, aP, ch, ci, cj, ck, cl, aQ, cm, cn, aR, co, cp i
	var cq, cr, cs, ct, A, cu, N, cv, aS, aT, ab, aU, O, ac, cw, cx i
	var cy, cz, cA, aV, cB, ad, cC, cD, P, cE, ae, C, Q, q, cF, cG i
	var aW, aX, cH, cI, cJ, r, aY, cK, cL, cM, af, aZ, cN, a0, cO, R i
	var S, D, cP, cQ, a1, cR, E, cS, cT, cU, cV, cW, cX, cY, cZ, T i
	var a2, a3, a4, s, c0, c1, a5, c2, c3, c4, U, a6, V i
	var ag, a7, a8, c5, a9, t, ba, bb, bc, c6, c7, bd, w, c8, c9, da j
	var db, be, dc, bf, bg j
	_, _ = bZ, cj
	W = 0
	ag = 0
	bh = m.G0
	c = bh - 64
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = ag
	*H(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 2))) = h(W)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = ah
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if ak == W {
		L = W
		z = ah
		goto j
	}
	al = 0
	g = aj
	x = ak
k:
	F = g + 8
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	switch am {
	case 0:
		goto f
	case 1, 2, 3, 8, 9:
		goto l
	case 4, 5:
		goto m
	case 6:
		goto n
	case 7, 10, 11, 12:
		goto o
	default:
	}
	switch am + -246 {
	case 0:
		goto f
	default:
	case 3, 4, 5, 6:
		goto p
	}
n:
	aI = Fn9798(m, 128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	aJ = Fn14813(m, aI, 9359917, bV, ai)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = aJ
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn26898(m, aJ+56, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
c:
	bZ = Fn12335(m, c+16, c+52)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *I(p.Add(a, v(u(c))+52))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 1))))
	aK = 1
	b3 = b2 & aK
	*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 105, 1))) = b(b3)
	aL = al + aK
	aM = g + 28
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if aN != 0 {
		al = aL
		g = aM
		x = aN
		goto k
	}
	b4 = *I(p.Add(a, v(u(l0))+12))
	L = aL
	z = b4
j:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	aa = *I(p.Add(a, v(u(z))+4))
	if u(b5-aa) < 104 {
		goto q
	}
	*I(p.Add(a, v(u(z))+4)) = aa + 104
	e = aa
r:
	if e == 0 {
		goto b
	}
	bd = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = bd
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 1))) = b(o)
	*I(p.Add(a, v(u(e))+68)) = o
	aO = 1
	*B(p.Add(a, v(u(e))+64)) = b(aO)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = o
	b9 = m.G1
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9+380)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	w = 0
	*J(p.Add(a, v(u(e))+4)) = w
	*I(p.Add(a, u(e))) = cb
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = w
	*J(p.Add(a, v(u(e))+40)) = w
	*I(p.Add(a, v(u(e))+80)) = o
	cc = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(e+84)), 0, 2))) = h(cc)
	*I(p.Add(a, v(u(e))+86)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(e+89)), 0, 4))) = o
	*B(p.Add(a, v(u(e))+80)) = b(aO)
	*I(p.Add(a, v(u(e))+76)) = ai
	*I(p.Add(a, v(u(e))+40)) = L
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 76, 4)))
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(ce)), 552, 8)))
	cf = *I(p.Add(a, v(u(l2))+20))
	n = Fn27307(m, l0, e, c+16, o, o, o, c8|4096, bd, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	aP = n + 244
	ch = Fn13858(m, l0+4, i(u(L+31)>>3)&268435452)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn52159(m, aP, ch, L)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 340, 4))) = aP
	c9 = *J(p.Add(a, v(u(n))+244))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 348, 8))) = c9
	da = *J(p.Add(a, base.MemoryEA(m, v(u(n+252)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+356)), 0, 8))) = da
	cl = *I(p.Add(a, v(u(n))+248))
	aQ = i(u(cl+31)>>3) & 536870908
	if aQ == 0 {
		goto s
	}
	cm = *I(p.Add(a, v(u(n))+244))
	base.MemoryFill(m, cm, i(0), aQ)
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 452, 4))) = 1
	cn = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cn)), 332, 4))) = 4
	aR = *I(p.Add(a, k[19]))
	co = *I(p.Add(a, v(u(l2))+16))
	cp = *I(p.Add(a, v(u(l2))+20))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 112, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 32, 4)))
	cs = m.T0[cr].(func(*base.Module, i, i, i) i)(m, aR, co, cp)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+100)) = n
	*I(p.Add(a, v(u(n))+220)) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1702, 1))) = b(base.B2i32(cs != 0))
	A = *I(p.Add(a, v(u(l2))+168))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 489, 1))))
	if cu != 1 {
		goto t
	}
	db = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 544, 8)))
	be = 536870912
	*J(p.Add(a, v(u(A))+544)) = db | be
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 552, 8)))
	*J(p.Add(a, v(u(A))+552)) = dc | be
t:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1040, 1))) = b(N)
	cv = i(*B(p.Add(a, v(u(l2))+164)))
	if cv != 1 {
		V = N
		goto d
	}
	aS = *I(p.Add(a, v(u(l0))+1016))
	aT = *I(p.Add(a, v(u(l0))+1012))
	*J(p.Add(a, v(u(l0))+1012)) = 4294967297
	ab = *I(p.Add(a, v(u(l2))+176))
	if ab == 0 {
		goto u
	}
	aU = *I(p.Add(a, v(u(l2))+180))
	if u(aU) <= u(ab) {
		goto v
	}
	O = ab
w:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 103, 1))))
	if cw != 0 {
		goto x
	}
	cx = *I(p.Add(a, u(ac)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 44, 4)))
	cz = m.T0[cy].(func(*base.Module, i, i, i) i)(m, ac, l0, O)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto b
	}
x:
	aV = O + 8
	if u(aV) < u(aU) {
		O = aV
		goto w
	}
v:
	*I(p.Add(a, v(u(l0))+1012)) = aT
	*I(p.Add(a, v(u(l0))+1016)) = aS
	V = N
d:
	m.G0 = c + 64
	return V
b:
	V = 1
	goto d
p:
	aE = Fn9798(m, 128)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aF = 4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(g+aF)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bR = Fn9478(m, aG)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = bR
	*I(p.Add(a, v(u(c))+56)) = aG
	c7 = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = c7
	aH = 0
	K = Fn12941(m, aE, c+8, aH, aH, 15060140, aF, 3)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 80, 4))) = bQ
	bT = 252
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 98, 1))) = b(bT)
	*I(p.Add(a, u(K))) = 10816776
	*I(p.Add(a, v(u(c))+52)) = K
	goto c
f:
	az = Fn9798(m, 176)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	c6 = j(*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))))
	y = Fn13161(m, az, c6, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	aB = base.I32_rem_u_s(aA, i(10))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 1))) = b(aB)
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 1))))
	Z = 1
	aC = i(u(bK)>>(uint(Z)%32)) & Z
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 107, 1))) = b(aC)
	aD = 100
	bL = base.I32_div_u_s(aA, aD)
	bM = base.I32_rem_u_s(bL, aD)
	*I(p.Add(a, v(u(y))+80)) = bM + (aC ^ Z) + base.B2i32(aB != 0)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = y
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn26898(m, y+56, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
m:
	bx = Fn9478(m, x)
	a = m.M
	d = Fn9798(m, 136)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	av = 4
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(g+av)), 0, 4)))
	G = 0
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = t
	bA = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(d+bA)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = av
	aw = 15060140
	*I(p.Add(a, v(u(d))+44)) = aw
	*B(p.Add(a, v(u(d))+40)) = b(G)
	*I(p.Add(a, v(u(d))+36)) = G
	*I(p.Add(a, v(u(d))+32)) = aw
	*I(p.Add(a, v(u(d))+28)) = G
	*J(p.Add(a, v(u(d))+20)) = t
	*I(p.Add(a, u(d))) = 9948048
	bB = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(bB)
	*H(p.Add(a, v(u(d))+96)) = h(G)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = t
	Y = 1
	*B(p.Add(a, v(u(d))+76)) = b(Y)
	*J(p.Add(a, v(u(d))+68)) = t
	*B(p.Add(a, v(u(d))+64)) = b(Y)
	*J(p.Add(a, v(u(d))+56)) = t
	bC = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bC&4096 != 0 {
		goto y
	}
	ax = 3
z:
	*I(p.Add(a, v(u(d))+52)) = ax
	ba = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = ba
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = ba
	bD = m.G1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(bD+384)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	*I(p.Add(a, v(u(d))+20)) = bE
	*I(p.Add(a, v(u(ay))+8)) = d
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	bb = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = bb
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8))) = bb
	*I(p.Add(a, u(d))) = 9950068
	bc = base.I64_extend_i32_u(bx)<<32 | base.I64_extend_i32_u(x)
	*J(p.Add(a, v(u(d))+120)) = bc
	bF = 5
	*B(p.Add(a, v(u(d))+98)) = b(bF)
	bG = 1
	*B(p.Add(a, v(u(d))+64)) = b(bG)
	*J(p.Add(a, v(u(d))+56)) = bc
	bH = 7937
	*H(p.Add(a, v(u(d))+103)) = h(bH)
	*I(p.Add(a, v(u(d))+80)) = bz
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = d
	goto c
o:
	bq = Fn9478(m, x)
	a = m.M
	as = Fn9798(m, 128)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	bs = *I(p.Add(a, u(F)))
	a9 = 0
	f = Fn12990(m, as)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = a9
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = a9
	*I(p.Add(a, u(f))) = 9948728
	bt = 8
	*B(p.Add(a, v(u(f))+98)) = b(bt)
	*I(p.Add(a, v(u(f))+80)) = 21
	bu = i(*B(p.Add(a, v(u(f))+107)))
	if bu&1 != 0 {
		goto A
	}
	*I(p.Add(a, v(u(f))+80)) = 22
A:
	bv = 1
	*B(p.Add(a, v(u(f))+103)) = b(bv)
	at = 1
	*B(p.Add(a, v(u(f))+64)) = b(at)
	*I(p.Add(a, v(u(f))+60)) = bq
	*I(p.Add(a, v(u(f))+56)) = x
	*B(p.Add(a, v(u(f))+98)) = b(bs)
	*I(p.Add(a, u(f))) = 9941924
	*I(p.Add(a, v(u(f))+80)) = 0
	*B(p.Add(a, v(u(f))+103)) = b(at)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = f
	au = *I(p.Add(a, u(F)))
	if au == 12 {
		goto B
	}
	if au != 7 {
		goto c
	}
B:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	*B(p.Add(a, v(u(f))+104)) = b(bw)
	goto c
l:
	an = Fn9798(m, 128)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if an == 0 {
		goto b
	}
	a7 = j(*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))))
	bk = *I(p.Add(a, u(F)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if X != 0 {
		goto C
	}
	ap = 0
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = ap
	*I(p.Add(a, v(u(c))+56)) = X
	l = Fn12990(m, an)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(l))+44)) = 15078284
	a8 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 8))) = a8
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = a7
	*I(p.Add(a, u(l))) = 9948728
	bm = 8
	*B(p.Add(a, v(u(l))+98)) = b(bm)
	*I(p.Add(a, v(u(l))+80)) = ao
	if a7 < a8 {
		goto g
	}
	bn = i(*B(p.Add(a, v(u(l))+107)))
	if bn&1 != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l))+80)) = ao + 1
g:
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	aq = 1
	*B(p.Add(a, v(u(l))+103)) = b(aq)
	*B(p.Add(a, v(u(l))+64)) = b(aq)
	*J(p.Add(a, v(u(l))+56)) = c5
	*B(p.Add(a, v(u(l))+98)) = b(bk)
	*I(p.Add(a, u(l))) = 10284176
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 1))))
	ar = 1
	bp = i(u(bo)>>(uint(ar)%32)) & ar
	*B(p.Add(a, v(u(l))+107)) = b(bp)
	*I(p.Add(a, v(u(c))+52)) = l
	goto c
a:
	return 0
C:
	bl = Fn9478(m, X)
	a = m.M
	ap = bl
	goto D
y:
	ax = Y
	goto z
q:
	b6 = Fn52150(m, z, 104)
	a = m.M
	b7 = m.ExcPending
	if b7 == 0 {
		e = b6
		goto r
	}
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
u:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	ad = *I(p.Add(a, v(u(l1))+76))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	cD = *I(p.Add(a, v(u(ad))+36))
	P = Fn13858(m, cB, (cC-cD)<<3)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = ad + 32
	ae = c + 16
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	bf = 32
	bg = base.I64_extend_i32_u(C)
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8))) = base.I64_extend_i32_u(Q)<<(uint(bf)%64) | bg
	q = *I(p.Add(a, v(u(C))+4))
	*J(p.Add(a, u(ae))) = base.I64_extend_i32_u(q)<<(uint(bf)%64) | bg
	if q == Q {
		goto h
	}
	cF = *I(p.Add(a, u(C)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	aW = 2
	aX = cF + cG<<(uint(aW)%32)
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aX+i(u(q)>>6)&67108860)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH+q&255<<(uint(aW)%32))), 0, 4)))
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 109, 1))))
	if cJ != 1 {
		af = q
		goto e
	}
	r = q + 1
E:
	if Q == r {
		goto F
	}
	aY = 1
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(aX+i(u(r)>>6)&67108860)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK+r&255<<2)), 0, 4)))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(cL)), 109, 1))))
	if cM != aY {
		goto G
	}
	r = r + aY
	goto E
H:
	aZ = *I(p.Add(a, v(u(c))+20))
	cN = *I(p.Add(a, v(u(c))+56))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 8, 4)))
	if aZ == a0 {
		a6 = P
		goto I
	}
	cO = *I(p.Add(a, v(u(c))+16))
	R = cO
	S = aZ
	D = P
J:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	a1 = 2
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cP+cQ<<(uint(a1)%32)+i(u(S)>>6)&67108860)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(cR+S&255<<(uint(a1)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = E
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = cS
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 103, 1))))
	if cT != 0 {
		T = R
		a2 = S
		goto K
	}
	cU = *I(p.Add(a, u(E)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 44, 4)))
	cW = m.T0[cV].(func(*base.Module, i, i, i) i)(m, E, l0, D)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		goto b
	}
	cY = *I(p.Add(a, v(u(c))+16))
	cZ = *I(p.Add(a, v(u(c))+20))
	T = cY
	a2 = cZ
K:
	a3 = D + 8
	a4 = *I(p.Add(a, v(u(c))+28))
	s = a2 + 1
L:
	if a4 != s {
		goto M
	}
	U = a4
N:
	*I(p.Add(a, v(u(c))+20)) = U
	if U != a0 {
		R = T
		S = U
		D = a3
		goto J
	}
	a6 = a3
I:
	*I(p.Add(a, v(u(l0))+1012)) = aT
	*I(p.Add(a, v(u(l0))+1016)) = aS
	*I(p.Add(a, v(u(l2))+180)) = a6
	*I(p.Add(a, v(u(l2))+176)) = P
	V = N
	goto d
h:
	goto H
e:
	*I(p.Add(a, v(u(ae))+4)) = af
	goto h
G:
	af = r + 0
	goto e
F:
	af = Q
	goto e
i:
	U = s
	goto N
M:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	a5 = 2
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c0+c1<<(uint(a5)%32)+i(u(s)>>6)&67108860)), 0, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2+s&255<<(uint(a5)%32))), 0, 4)))
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 109, 1))))
	if c4 != 0 {
		s = s + 1
		goto L
	}
	goto i
	goto i
}
func Fn27040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bv, bw, ah, bx, by, N, bz, bA, bB, bC, bD, ai, bE, aj, ak, al i
	var bF, bG, bH, n, bI, O, bJ, bK, w, bL, am, bM, c, an, bN, bO i
	var bP, bQ, x, ao, bR, ap, y, o, bS, bT, aq, bU, bV, ar, bW, bX i
	var bY, bZ, as, b0, b1, b2, b3, z, b4, b5, P, b6, at, au, av, Q i
	var e, f, q, b, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci i
	var cj, ck, cl, cm, aw, cn, co, cp, cq, cr, ax, cs, ct, R, cu, ay i
	var az, aA, g, aB, cv, cw, cx, cy, aC, A, cz, aD, aE, aF, aG, aH i
	var cA, cB, T, cC, aI, aJ, r, h, aK, s, cD, cE, cF, cG, cH, cI i
	var cJ, cK, aL, cL, cM, aM, cN, cO, cP, aN, cQ, cR, U, cS, cT, cU i
	var aO, cV, cW, cX, cY, cZ, aP, c0, c1, V, c2, c3, c4, aQ, c5, c6 i
	var c7, c8, C, aR, D, c9, aS, aT, da, db, dc, dd, de, df, aU, dg i
	var dh, di, aV, dj, dk, W, dl, aW, aX, j, X, aY, t, dm, dn, do i
	var dp, aZ, Y, Z, a0, dq, dr, a1, ds, dt, du, a2, dv, dw, aa, dx i
	var dy, dz, a3, dA, dB, dC, dD, dE, a4, dF, dG, ab, dH, dI, dJ, a5 i
	var dK, dL, dM, dN, a6, a7, dO, dP, dQ, dR, ac, a8, E, dS, a9, ba i
	var bb, bc, bd, F, dT, be, dU, dV, bf, dW, dX, dY, bg, dZ, d0, ad i
	var d1, bh, bi, k, l, d2, d, d3, d4, d5, d6, bj, d7, d8, bk, d9 i
	var ea, eb, bl, ec, ed, ae, ee, ef, eg, bm, eh, ei, ej, ek, el, bn i
	var em, en, af, eo, ep, eq, bo, er, es, et, eu, ev, ew, ex, ey, ez i
	var eA, eB, eC, ag, bp, G, eD, bq, br, H, J, eE, eF, bs, K, eG i
	var bt, bu, L i
	_, _, _, _, _, _, _ = bM, bR, cz, c9, dS, eD, eG
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+-48)), 0, 4)))
	ah = l4 + bw
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 20, 4)))
	N = m.T0[by].(func(*base.Module, i) i)(m, ah)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	bB = *I(p.Add(a, u(N)))
	bC = *I(p.Add(a, u(l4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 104, 4)))
	ai = m.T0[bD].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	al = 0
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 1))))
	if bF&16 == al {
		z = al
		goto d
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 304, 4)))
	n = m.T0[bH].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bJ = *I(p.Add(a, u(l3)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 304, 4)))
	w = m.T0[bK].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bM = base.B2i32(n != w)
	if n != w {
		goto k
	}
	if O == am {
		o = O
		goto g
	}
k:
	c = O
h:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 52, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, an+32)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		o = c
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ao = c + 4
	bR = base.B2i32(c == x)
	if c == x {
		goto l
	}
	ap = ao
m:
	if c == x {
		goto n
	}
	y = ao
o:
	if n != w {
		c = y
		goto h
	}
	if ap != am {
		c = y
		goto h
	}
	o = y
g:
	bS = *I(p.Add(a, u(l3)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 304, 4)))
	aq = m.T0[bT].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if n != aq {
		goto p
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if o == bV {
		z = 0
		goto d
	}
p:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 116, 4)))
	bY = m.T0[bX].(func(*base.Module, i) i)(m, ar+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 1 {
		goto q
	}
	as = *I(p.Add(a, u(o)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 188, 4)))
	b2 = m.T0[b1].(func(*base.Module, i) i)(m, as+32)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		z = 0
		goto d
	}
q:
	z = 1
d:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 304, 4)))
	P = m.T0[b5].(func(*base.Module, i) i)(m, l3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if at == au {
		L = 0
		goto c
	}
	if bA < 0 {
		goto r
	}
	av = N
s:
	Q = ak - aj
	e = Q >> 2
	f = at
t:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = q + 32
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 116, 4)))
	b9 = m.T0[b8].(func(*base.Module, i) i)(m, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 4 {
		goto b
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 116, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 5 {
		goto b
	}
	if b != l2 {
		goto u
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 4)))
	if cf&8 != 0 {
		goto b
	}
u:
	cg = *I(p.Add(a, u(b)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 52, 4)))
	ci = m.T0[ch].(func(*base.Module, i) i)(m, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto b
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 4)))
	cl = *I(p.Add(a, u(b)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 116, 4)))
	aw = m.T0[cm].(func(*base.Module, i) i)(m, b)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if ck&1 == 0 {
		goto v
	}
	if aw == 1 {
		goto w
	}
	co = *I(p.Add(a, u(b)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 116, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 2 {
		F = 0
		goto e
	}
w:
	ax = 0
	cs = *I(p.Add(a, u(b)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 168, 4)))
	R = m.T0[ct].(func(*base.Module, i) i)(m, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if ay == az {
		aG = ax
		goto x
	}
	aA = 0
	g = ay
y:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 56, 4)))
	cx = m.T0[cw].(func(*base.Module, i) i)(m, aB+4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aC = g + 4
	A = *I(p.Add(a, v(u(R))+4))
	cz = base.B2i32(g == A)
	if g == A {
		goto z
	}
	aD = aC
A:
	aE = aA + (cx ^ 1)
	if g == A {
		goto B
	}
	aF = aC
C:
	if aF != az {
		aA = aE
		g = aD
		goto y
	}
	aG = aE
x:
	if e != aG {
		F = ax
		goto e
	}
	aH = 0
	cA = *I(p.Add(a, u(b)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 168, 4)))
	T = m.T0[cB].(func(*base.Module, i) i)(m, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if aI == aJ {
		bd = aH
		goto i
	}
	r = aH
	h = aI
D:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = aK + 4
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 56, 4)))
	cF = m.T0[cE].(func(*base.Module, i) i)(m, s)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		C = r
		goto j
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 72, 4)))
	cJ = m.T0[cI].(func(*base.Module, i) i)(m, s)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		C = r
		goto j
	}
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cL = *I(p.Add(a, u(s)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 20, 4)))
	aM = m.T0[cM].(func(*base.Module, i) i)(m, s)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO+-48)), 0, 4)))
	aN = aM + cP
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 20, 4)))
	U = m.T0[cR].(func(*base.Module, i) i)(m, aN)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	cU = i(*S(p.Add(a, base.MemoryEA(m, v(u(U)), 11, 1))))
	if cU < 0 {
		goto E
	}
	aO = U
F:
	cV = *I(p.Add(a, u(l4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 104, 4)))
	cX = m.T0[cW].(func(*base.Module, i) i)(m, l4)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+r<<2)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 36, 4)))
	V = m.T0[c1].(func(*base.Module, i) i)(m, aP+4)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 11, 1))))
	if c4 < 0 {
		goto G
	}
	aQ = V
H:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 112, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 32, 4)))
	c7 = m.T0[c6].(func(*base.Module, i, i, i) i)(m, aL, aO, aQ)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	C = r + base.B2i32(c7 == 0)
j:
	aR = h + 4
	D = *I(p.Add(a, v(u(T))+4))
	c9 = base.B2i32(h == D)
	if h == D {
		goto I
	}
	aS = aR
J:
	if h == D {
		goto K
	}
	aT = aR
L:
	if aT == aJ {
		bd = C
		goto i
	}
	r = C
	h = aS
	goto D
a:
	return 0
l:
	ap = x
	goto m
n:
	y = c
	goto o
c:
	return L
r:
	av = bB
	goto s
M:
	L = 0
	goto c
b:
	bs = f + 4
	K = *I(p.Add(a, v(u(P))+4))
	eG = base.B2i32(f == K)
	if f == K {
		goto N
	}
	bt = bs
O:
	if f == K {
		goto P
	}
	bu = bs
Q:
	if bu != au {
		f = bt
		goto t
	}
	goto M
e:
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2016, 1))))
	if dT != 1 {
		goto R
	}
	if F == 0 {
		goto b
	}
	if q != 0 {
		goto S
	}
	be = 0
T:
	return be
i:
	F = base.B2i32(bd == e)
	goto e
v:
	if aw == 1 {
		goto U
	}
	da = *I(p.Add(a, u(b)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 116, 4)))
	dc = m.T0[db].(func(*base.Module, i) i)(m, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 2 {
		goto b
	}
U:
	de = *I(p.Add(a, u(b)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 168, 4)))
	aU = m.T0[df].(func(*base.Module, i) i)(m, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	di = *I(p.Add(a, u(aU)))
	if u(dh-di) < u(Q) {
		goto b
	}
	aV = 0
	dj = *I(p.Add(a, u(b)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 168, 4)))
	W = m.T0[dk].(func(*base.Module, i) i)(m, b)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if aW == aX {
		bb = aV
		goto V
	}
	j = aW
	X = aV
W:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	t = aY + 4
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 56, 4)))
	do = m.T0[dn].(func(*base.Module, i) i)(m, t)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do != 0 {
		ac = X
		goto X
	}
	if ak != aj {
		goto Y
	}
	a7 = 0
Z:
	if a7 == e {
		goto b
	}
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 72, 4)))
	dQ = m.T0[dP].(func(*base.Module, i) i)(m, t)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		goto b
	}
	ac = X + 1
X:
	a8 = j + 4
	E = *I(p.Add(a, v(u(W))+4))
	dS = base.B2i32(j == E)
	if j == E {
		goto aa
	}
	a9 = a8
ab:
	if j == E {
		goto ac
	}
	ba = a8
ad:
	if ba != aX {
		j = a9
		X = ac
		goto W
	}
	bb = ac
V:
	if bb != e {
		goto b
	}
	if q != 0 {
		goto ae
	}
	bc = 0
af:
	return bc
z:
	aD = g
	goto A
B:
	aF = A
	goto C
E:
	aO = cT
	goto F
G:
	aQ = c3
	goto H
I:
	aS = h
	goto J
K:
	aT = D
	goto L
Y:
	aZ = 0
	Y = aZ
	Z = aZ
ag:
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 20, 4)))
	a1 = m.T0[dr].(func(*base.Module, i) i)(m, t)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt+-48)), 0, 4)))
	a2 = a1 + du
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 20, 4)))
	aa = m.T0[dw].(func(*base.Module, i) i)(m, a2)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	dz = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	if dz < 0 {
		goto ah
	}
	a3 = aa
ai:
	dA = *I(p.Add(a, u(l4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 104, 4)))
	dC = m.T0[dB].(func(*base.Module, i) i)(m, l4)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(dE+Z)), 0, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 36, 4)))
	ab = m.T0[dG].(func(*base.Module, i) i)(m, a4+4)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	dJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	if dJ < 0 {
		goto aj
	}
	a5 = ab
ak:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 112, 4)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 32, 4)))
	dM = m.T0[dL].(func(*base.Module, i, i, i) i)(m, a0, a3, a5)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		a7 = Y
		goto Z
	}
	a6 = Y + 1
	if e != a6 {
		Y = a6
		Z = Z + 4
		goto ag
	}
	goto b
ah:
	a3 = dy
	goto ai
aj:
	a5 = dI
	goto ak
aa:
	a9 = j
	goto ab
ac:
	ba = E
	goto ad
ae:
	bc = b
	goto af
R:
	dU = *I(p.Add(a, u(b)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 168, 4)))
	bf = m.T0[dV].(func(*base.Module, i) i)(m, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	dY = *I(p.Add(a, u(bf)))
	if u(dX-dY) < u(Q) {
		goto b
	}
	bg = 0
	dZ = *I(p.Add(a, u(b)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 168, 4)))
	ad = m.T0[d0].(func(*base.Module, i) i)(m, b)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if bh == bi {
		H = bg
		goto f
	}
	k = bg
	l = bh
al:
	if k == e {
		goto am
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	d = d2 + 4
	if z != 0 {
		goto an
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 56, 4)))
	d5 = m.T0[d4].(func(*base.Module, i) i)(m, d)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		ag = k
		goto ao
	}
an:
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 20, 4)))
	bk = m.T0[d8].(func(*base.Module, i) i)(m, d)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ea+-48)), 0, 4)))
	bl = bk + eb
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 20, 4)))
	ae = m.T0[ed].(func(*base.Module, i) i)(m, bl)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	eg = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
	if eg < 0 {
		goto ap
	}
	bm = ae
aq:
	eh = *I(p.Add(a, u(l4)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 104, 4)))
	ej = m.T0[ei].(func(*base.Module, i) i)(m, l4)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(el+k<<2)), 0, 4)))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 36, 4)))
	af = m.T0[en].(func(*base.Module, i) i)(m, bn+4)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	eq = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 11, 1))))
	if eq < 0 {
		goto ar
	}
	bo = af
as:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 112, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 32, 4)))
	et = m.T0[es].(func(*base.Module, i, i, i) i)(m, bj, bm, bo)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et != 0 {
		H = k
		goto f
	}
	ev = *I(p.Add(a, u(d)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ev)), 56, 4)))
	ex = m.T0[ew].(func(*base.Module, i) i)(m, d)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex != 0 {
		goto at
	}
	ez = *I(p.Add(a, u(d)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ez)), 72, 4)))
	eB = m.T0[eA].(func(*base.Module, i) i)(m, d)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB != 0 {
		H = k
		goto f
	}
at:
	ag = k + 1
ao:
	bp = l + 4
	G = *I(p.Add(a, v(u(ad))+4))
	eD = base.B2i32(l == G)
	if l == G {
		goto au
	}
	bq = bp
av:
	if l == G {
		goto aw
	}
	br = bp
ax:
	if br != bi {
		k = ag
		l = bq
		goto al
	}
	H = ag
f:
	if H != e {
		goto b
	}
am:
	if q != 0 {
		goto ay
	}
	J = 0
az:
	if F != 0 {
		L = J
		goto c
	}
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if eE != 0 {
		L = J
		goto c
	}
	Fn27042(m, l0, av)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	return J
S:
	be = b
	goto T
ap:
	bm = ef
	goto aq
ar:
	bo = ep
	goto as
au:
	bq = l
	goto av
aw:
	br = G
	goto ax
ay:
	J = b
	goto az
N:
	bt = f
	goto O
P:
	bu = K
	goto Q
}
func Fn27064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var by, h, am, w, b, G, J, K, an, bz, ao, f, ap, bA, aq, ar i
	var L, x, bB, as, bC, bD, N, at, au, av, aw, bE, bF, bG, bH, bI i
	var bJ, bK, ax, ay, bL, az, bM, aA, aB, y, bN, bO, bP, aC, l, aD i
	var O, n, bQ, aE, bR, bS, P, aF, aG, aH, aI, bT, bU, bV, bW, bX i
	var bY, bZ, o, b0, c, b1, aJ, q, aK, Q, b2, aL, aM, b3, R, aN i
	var b4, aO, T, aP, aQ, aR, aS, b5, b6, b7, b8, b9, ca, cb, cc, r i
	var U, aT, j, cd, ce, cf, cg, ch, aU, V, ci, W, cj, aV, ck, cl i
	var X, aW, aX, aY, Y, aZ, a0, cm, cn, co, cp, cq, cr, cs, a1, a2 i
	var ct, cu, a3, cv, cw, cx, a4, cy, cz, cA, s, cB, Z, cC, cD, z i
	var cE, a5, cF, d, cG, a6, cH, aa, a7, cI, cJ, a8, cK, cL, ab, cM i
	var cN, cO, a9, cP, cQ, cR, cS, A, ba, cT, bb, C, D, bc, ac, cU i
	var bd, e, cV, be, bf, E, cW, bg, cX, cY, cZ, bh, c0, c1, ad, c2 i
	var c3, c4, bi, c5, c6, c7, c8, c9, da, bj, db, dc, ae, dd, de, df i
	var af, bk, dg, ag, bl, bm, dh, di, dj, dk, dl, dm, dn, bn, do, dp i
	var bo, dq, dr, ah, ds, dt, du, ai, bp, dv, bq, aj, dw, br, dx, dy i
	var bs, dz, dA, ak, dB, dC, dD, bt, dE, dF, dG, dH, dI, bu, bv, dJ i
	var F, dK, dL, bw, dM, dN, al, dO, dP, dQ, bx, g, dR, t i
	_, _ = cF, cT
	by = m.G0
	h = by - 32
	m.G0 = h
	if l4 == 0 {
		goto h
	}
	am = 112
	w = l2 + am
	b = l3
o:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if G&1152 != 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 4)))
	if b != l5 {
		goto p
	}
	if J&8 != 0 {
		goto b
	}
p:
	if J&1 == 0 {
		goto q
	}
	K = 0
	if b == l3 {
		f = K
		goto i
	}
	an = 0
	if J&16 == an {
		f = an
		goto i
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if bz&327745 == 1 {
		goto r
	}
	ao = 0
s:
	f = ao
i:
	if G&1 == 0 {
		y = K
		goto j
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ap != bA {
		y = K
		goto j
	}
	if ap != 0 {
		goto t
	}
	aq = 0
	aA = aq
	aB = aq
u:
	y = base.B2i32(aB == aA)
j:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2016, 1))))
	if bN != 1 {
		goto v
	}
	if y == 0 {
		goto b
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4))) = bO
	t = 0
f:
	m.G0 = h + 32
	return t
h:
	if l6 != 0 {
		goto w
	}
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2016, 1))))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = cx
	*I(p.Add(a, u(h))) = cw
	if cv != 0 {
		goto x
	}
	a4 = 1822
y:
	Fn52178(m, a4, 0, h)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
z:
	t = 1
	goto f
b:
	a3 = b + 112
	if u(a3) < u(l3+l4*am) {
		b = a3
		goto o
	}
	goto h
q:
	if G&1 == 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if V != ci {
		goto b
	}
	if V == 0 {
		goto k
	}
	W = 0
A:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	aV = cj + W*24
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 18, 1))))
	if ck&4 != 0 {
		goto b
	}
	cl = i(*H(p.Add(a, v(u(aV))+16)))
	X = 0
	aW = w
B:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	if aY == 0 {
		goto C
	}
	if u(X) < u(cl) {
		X = X + 1
		aW = aX
		goto B
	}
C:
	Y = 0
	aZ = V
D:
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 16, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn+Y)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 112, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 32, 4)))
	cr = m.T0[cq].(func(*base.Module, i, i, i) i)(m, a0, cm, co)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto E
	}
	a1 = aZ + -1
	if a1 != 0 {
		Y = Y + 8
		aZ = a1
		goto D
	}
	goto b
r:
	ao = l3
	goto s
t:
	ar = 0
	L = ar
	x = ar
F:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	as = bB + x*24
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 18, 1))))
	if bC&4 != 0 {
		az = L
		goto G
	}
	bD = i(*H(p.Add(a, v(u(as))+16)))
	N = 0
	at = w
H:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if av == 0 {
		goto I
	}
	if u(N) < u(bD) {
		N = N + 1
		at = au
		goto H
	}
I:
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 16, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+x<<3)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 112, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 32, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i, i) i)(m, aw, bE, bG)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	ax = L + base.B2i32(bJ == 0)
	ay = x + 1
	bL = *I(p.Add(a, v(u(b))+12))
	if u(ay) < u(bL) {
		L = ax
		x = ay
		goto F
	}
	az = ax
G:
	bM = *I(p.Add(a, v(u(l7))+8))
	aA = bM
	aB = az
	goto u
a:
	return 0
v:
	if f != 0 {
		goto J
	}
	aC = 0
K:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(aC+aD) < u(l) {
		goto b
	}
	O = 0
	if l == O {
		c = O
		goto e
	}
	if aD == 0 {
		c = O
		goto e
	}
	n = 0
L:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	aE = bQ + n*24
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 18, 1))))
	if bR&4 != 0 {
		c = n
		goto e
	}
	bS = i(*H(p.Add(a, v(u(aE))+16)))
	P = 0
	aF = w
M:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	if aH == 0 {
		goto N
	}
	if u(P) < u(bS) {
		P = P + 1
		aF = aG
		goto M
	}
N:
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 16, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU+n<<3)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 112, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 32, 4)))
	bY = m.T0[bX].(func(*base.Module, i, i, i) i)(m, aI, bT, bV)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		c = n
		goto e
	}
	o = n + 1
	if o == l {
		c = o
		goto e
	}
	b0 = *I(p.Add(a, v(u(b))+12))
	if u(o) < u(b0) {
		n = o
		goto L
	}
	c = o
e:
	if u(l) <= u(c) {
		j = c
		goto d
	}
	if f == 0 {
		j = c
		goto d
	}
	b1 = *I(p.Add(a, v(u(b))+12))
	if c != b1 {
		j = c
		goto d
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if aJ == 0 {
		j = c
		goto d
	}
	q = c
	aK = aJ
	Q = 0
O:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(b2+Q*24)), 16, 2))))
	aM = *I(p.Add(a, v(u(b))+12))
	if aM == 0 {
		goto P
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	R = b3 + 16
	aN = aM * 24
Q:
	b4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if b4 == aL {
		r = q
		U = aK
		goto R
	}
	aO = aN + -24
	if aO != 0 {
		R = R + 24
		aN = aO
		goto Q
	}
P:
	T = 0
	aP = w
S:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	if aR == 0 {
		goto T
	}
	if u(T) < u(aL) {
		T = T + 1
		aP = aQ
		goto S
	}
T:
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 16, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6+q<<3)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 112, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 32, 4)))
	ca = m.T0[b9].(func(*base.Module, i, i, i) i)(m, aS, b5, b7)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		j = q
		goto d
	}
	cc = *I(p.Add(a, v(u(f))+12))
	r = q + 1
	U = cc
R:
	aT = Q + 1
	if u(U) <= u(aT) {
		j = r
		goto d
	}
	if r != l {
		q = r
		aK = U
		Q = aT
		goto O
	}
	j = r
d:
	if j != l {
		goto b
	}
	if y != 0 {
		goto l
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if cd != 0 {
		goto l
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	Fn27042(m, l0, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
l:
	cg = i(*B(p.Add(a, v(u(b))+4)))
	if cg&1 == 0 {
		goto U
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, v(u(l7))+4)) = ch
	t = 0
	goto f
J:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aC = bP
	goto K
U:
	aU = 0
	*I(p.Add(a, v(u(l7))+4)) = aU
	t = aU
	goto f
k:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, v(u(l7))+4)) = cu
	t = 0
	goto f
E:
	a2 = W + 1
	ct = *I(p.Add(a, v(u(b))+12))
	if u(a2) < u(ct) {
		W = a2
		goto A
	}
	goto k
w:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 316, 4)))
	s = m.T0[cA].(func(*base.Module, i) i)(m, l6)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cC = *I(p.Add(a, u(l6)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 316, 4)))
	z = m.T0[cD].(func(*base.Module, i) i)(m, l6)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	cF = base.B2i32(s != z)
	if s != z {
		goto V
	}
	if Z == a5 {
		D = Z
		goto m
	}
V:
	d = Z
n:
	cG = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aa != 0 {
		goto W
	}
	a7 = cG
X:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI+-48)), 0, 4)))
	a8 = a7 + cJ
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 20, 4)))
	ab = m.T0[cL].(func(*base.Module, i) i)(m, a8)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cO = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	if cO < 0 {
		goto Y
	}
	a9 = ab
Z:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 112, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 32, 4)))
	cR = m.T0[cQ].(func(*base.Module, i, i, i) i)(m, a6, cH, a9)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		D = d
		goto m
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	ba = d + 4
	cT = base.B2i32(d == A)
	if d == A {
		goto aa
	}
	bb = ba
ab:
	if d == A {
		goto ac
	}
	C = ba
ad:
	if s != z {
		d = C
		goto n
	}
	if bb != a5 {
		d = C
		goto n
	}
	D = C
m:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if bc != 0 {
		goto ae
	}
	ac = 0
af:
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 1))))
	if cU&8 == 0 {
		goto ag
	}
	bd = 1017475
	e = Fn27039(m, l1, l6, ac)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	be = *I(p.Add(a, u(D)))
	if be != 0 {
		goto ah
	}
	bf = 0
ai:
	E = Fn27040(m, l0, l1, e, l6, bf)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if e == 0 {
		g = bd
		goto c
	}
	if E == 0 {
		g = bd
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 56, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY+-48)), 0, 4)))
	bh = e + cZ
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 20, 4)))
	ad = m.T0[c1].(func(*base.Module, i) i)(m, bh)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ad)), 11, 1))))
	if c4 < 0 {
		goto aj
	}
	bi = ad
ak:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 112, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 32, 4)))
	c7 = m.T0[c6].(func(*base.Module, i, i, i) i)(m, bg, cX, bi)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto al
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9+-48)), 0, 4)))
	bj = E + da
	db = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 20, 4)))
	ae = m.T0[dc].(func(*base.Module, i) i)(m, bj)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	df = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
	if df < 0 {
		goto am
	}
	af = ae
an:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	if bk == 0 {
		g = af
		goto c
	}
	dg = *I(p.Add(a, v(u(l2))+52))
	ag = dg
	bl = bk << 2
ao:
	bm = *I(p.Add(a, k[20]))
	dh = *I(p.Add(a, v(u(l5))+56))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 4, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 112, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 32, 4)))
	dm = m.T0[dl].(func(*base.Module, i, i, i) i)(m, bm, dh, dj)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == 0 {
		goto ap
	}
	bn = bl + -4
	if bn == 0 {
		g = af
		goto c
	}
	ag = ag + 4
	bl = bn
	goto ao
x:
	a4 = 6125
	goto y
W:
	a7 = aa + 32
	goto X
Y:
	a9 = cN
	goto Z
aa:
	bb = A
	goto ab
ac:
	C = d
	goto ad
ae:
	ac = bc + 32
	goto af
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = g
	Fn52178(m, 1553, 0, h+16)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto z
g:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK+-48)), 0, 4)))
	bw = F + dL
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 20, 4)))
	al = m.T0[dN].(func(*base.Module, i) i)(m, bw)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	dQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 11, 1))))
	if dQ < 0 {
		goto aq
	}
	bx = al
ar:
	g = bx
	goto c
ag:
	bv = Fn27040(m, l0, l1, 0, l6, ac)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if bv != 0 {
		F = bv
		goto g
	}
	g = 1017475
	goto c
ah:
	bf = be + 32
	goto ai
al:
	do = *I(p.Add(a, u(e)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do+-48)), 0, 4)))
	bo = e + dp
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 20, 4)))
	ah = m.T0[dr].(func(*base.Module, i) i)(m, bo)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	du = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah)), 11, 1))))
	if du < 0 {
		goto as
	}
	ai = ah
at:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	if bp == 0 {
		g = ai
		goto c
	}
	dv = *I(p.Add(a, v(u(l2))+52))
	bq = bp << 2
	aj = dv
au:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	br = *I(p.Add(a, k[20]))
	dx = *I(p.Add(a, u(e)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx+-48)), 0, 4)))
	bs = e + dy
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 20, 4)))
	ak = m.T0[dA].(func(*base.Module, i) i)(m, bs)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	dD = i(*S(p.Add(a, base.MemoryEA(m, v(u(ak)), 11, 1))))
	if dD < 0 {
		goto av
	}
	bt = ak
aw:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 112, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 32, 4)))
	dH = m.T0[dG].(func(*base.Module, i, i, i) i)(m, br, bt, dE)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH == 0 {
		F = E
		goto g
	}
	bu = bq + -4
	if bu == 0 {
		g = ai
		goto c
	}
	bq = bu
	aj = aj + 4
	goto au
aj:
	bi = c3
	goto ak
am:
	af = de
	goto an
ap:
	F = e
	goto g
as:
	ai = dt
	goto at
av:
	bt = dC
	goto aw
aq:
	bx = dP
	goto ar
}
func Fn35739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var dA, c, e, dB, aw, C, dC, dD, a3, dE, h, G, dF, ae, q, Q i
	var ax, ay, a4, a5, a6, dG, dH, R, y, S, a7, dI, az, a8, a9, ba i
	var dJ, bb, bc, af, dK, dL, dM, bd, T, be, bf, aA, bg, bh, bi, k i
	var H, dN, ag, r, U, aB, aC, bj, bk, bl, dO, dP, V, z, W, bm i
	var dQ, aD, bn, bo, bp, dR, X, dS, dT, dU, bq, Y, br, bs, aE, bt i
	var bu, bv, dV, dW, aF, ah, dX, dY, aG, bw, bx, dZ, by, bz, d0, d1 i
	var bA, bB, d2, d3, aH, bC, d4, ai, aI, bD, bE, bF, aJ, bG, d5, d6 i
	var d7, d8, d9, f, aj, aK, ak, bH, bI, ea, eb, ec, bJ, bK, bL, ed i
	var ee, ef, eg, eh, ei, ej, ek, bM, el, em, en, eo, ep, eq, bN, er i
	var es, et, eu, bO, ev, ew, ex, ey, ez, eA, bP, bQ, eB, bR, eC, bS i
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, aL, bT, bU, eP i
	var bV, bW, eQ, eR, bX, bY, eS, eT, aM, bZ, eU, eV, eW, eX, eY, b0 i
	var eZ, b1, l, aN, aO, al, b2, b3, b4, K, b5, b6, b7, e0, s, e1 i
	var t, b8, am, b9, e2, an, e3, ca, cb, ao, ap, cc, e4, cd, ce, e5 i
	var cf, cg, e6, e7, E, ch, aP, aQ, ci, aR, aS, e8, cj, ck, cl, cm i
	var e9, fa, fb, cn, A, aq, aT, fc, co, fd, fe, ff, cp, fg, L, N i
	var fh, cq, n, cr, cs, ct, cu, O, cv, cw, cx, fi, w, fj, x, cy i
	var ar, cz, fk, as, fl, cA, cB, at, au, cC, fm, cD, cE, fn, cF, cG i
	var cH, fo, cI, fp, cJ, cK, o, cL, cM, cN, cO, P, cP, cQ, cR, fq i
	var aU, fr, aV, cS, cT, Z, fs, cU, cV, cW, cX, ft, fu, aW, fv, fw i
	var aX, cY, aY, cZ, F, c0, aZ, a0, c1, a1, a2, fx, c2, fy, fz, fA i
	var fB, fC, fD, fE, av, fF, fG, fH, fI, fJ, fK, fL, c3, c4, c5, c6 i
	var fM, fN, fO, fP, c7, fQ, c8, aa, c9, fR, fS, fT, da, fU, db, ab i
	var dc, fV, dd, de, fW, fX, fY, fZ, df, f0, dg, ac, dh, f1, f2, f3 i
	var di, f4, dj, ad, dk, f5, dl, dm, dn, do, f6, g, dp, dq, dr i
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm j
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD j
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT j
	var gU j
	var ds, gV, dt, du, gW, dv, gX, gY, dw, dx, gZ, dy, g0, dz d
	_, _, _, _, _, _, _, _, _, _, _, _, _ = dJ, dR, e3, e4, e5, fl, fm, fn, fs, fB, fI, fJ, fK
	dA = m.G0
	c = dA - 608
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l5
	e = Fn29996(m, c+176, l0, l1, l3, l4)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 1))))
	base.MemoryCopy(m, c+16, l2, i(160))
	C = e + 208
	switch aw + -97 {
	case 0, 5, 18:
		goto H
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto I
	case 2:
		goto J
	case 3:
		g = l5
		goto b
	case 4:
		goto K
	case 8:
		goto L
	case 12:
		goto M
	case 19:
		goto N
	default:
	}
	if aw == 48 {
		goto O
	}
I:
	av = Fn29535(m, c+448, base.I32_extend8_s(aw))
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 283467841994
	*I(p.Add(a, v(u(c))+4)) = 731478
	*I(p.Add(a, u(c))) = 245071
	Fn29536(m, av, c)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = c + 608
	return g
O:
	c3 = 104
	c4 = c + c3
	gN = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = gN
	gO = *J(p.Add(a, base.MemoryEA(m, v(u(e+c3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = gO
	gP = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = gP
	gQ = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = gQ
	gR = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = gR
	*I(p.Add(a, v(u(c))+32)) = 0
	c5 = 4
	*I(p.Add(a, v(u(c))+112)) = c5
	*I(p.Add(a, v(u(c))+48)) = c5
	gS = *J(p.Add(a, v(u(e))+64))
	*J(p.Add(a, v(u(c))+16)) = gS
	gT = *J(p.Add(a, v(u(e))+96))
	*J(p.Add(a, v(u(c))+72)) = gT
	gU = *J(p.Add(a, v(u(e))+120))
	*J(p.Add(a, v(u(c))+136)) = gU
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	fM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c6)), 80, 1))))
	if fM != 1 {
		goto n
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	fO = *I(p.Add(a, v(u(c6))+56))
	if fN != fO {
		goto n
	}
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c7 = 16
	fQ = m.G0
	c8 = 32
	aa = fQ - c8
	m.G0 = aa
	c9 = aa + c7
	Fn29839(m, fP, c9)
	a = m.M
	Fn29877(m, c+c7, aa)
	a = m.M
	fR = Fn29840(m, c9, aa)
	a = m.M
	m.G0 = aa + c8
	if fR != 0 {
		dm = c4
		goto o
	}
n:
	fS = Fn30044(m, l0)
	a = m.M
	if base.B2i32(fS == 2) == 0 {
		goto Q
	}
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	da = 16
	fU = m.G0
	db = 32
	ab = fU - db
	m.G0 = ab
	dc = ab + da
	Fn29839(m, fT, dc)
	a = m.M
	Fn29877(m, c+da, ab)
	a = m.M
	fV = Fn29840(m, dc, ab)
	a = m.M
	m.G0 = ab + db
	if fV != 0 {
		dl = c4
		goto R
	}
Q:
	dd = c + 168
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	fW = i(*B(p.Add(a, base.MemoryEA(m, v(u(de)), 80, 1))))
	if fW != 1 {
		goto p
	}
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	fY = *I(p.Add(a, v(u(de))+56))
	if fX != fY {
		goto p
	}
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	df = 16
	f0 = m.G0
	dg = 32
	ac = f0 - dg
	m.G0 = ac
	dh = ac + df
	Fn29839(m, fZ, dh)
	a = m.M
	Fn29877(m, c+df, ac)
	a = m.M
	f1 = Fn29840(m, dh, ac)
	a = m.M
	m.G0 = ac + dg
	if f1 != 0 {
		dm = dd
		goto o
	}
p:
	f2 = Fn30044(m, l1)
	a = m.M
	if base.B2i32(f2 == 2) == 0 {
		goto q
	}
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	di = 16
	f4 = m.G0
	dj = 32
	ad = f4 - dj
	m.G0 = ad
	dk = ad + di
	Fn29839(m, f3, dk)
	a = m.M
	Fn29877(m, c+di, ad)
	a = m.M
	f5 = Fn29840(m, dk, ad)
	a = m.M
	m.G0 = ad + dj
	if f5 == 0 {
		goto q
	}
	dl = dd
R:
	dn = dl
	do = 2
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 4))) = do
q:
	Fn35744(m, l5, c+16)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	g = l5
	goto b
H:
	fK = Fn35746(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	g = l5
	goto b
J:
	fe = Fn35746(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe != 0 {
		g = l5
		goto b
	}
	cp = 1
	*B(p.Add(a, v(u(c))+172)) = b(cp)
	*B(p.Add(a, v(u(c))+108)) = b(cp)
	fg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if fg != 0 {
		goto T
	}
	L = e + 8
	N = e + 56
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if fh != 0 {
		goto U
	}
	cq = 16
	n = c + cq
	cr = 0
	cs = Fn30040(m, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	ct = N + cs<<4
	gw = *J(p.Add(a, base.MemoryEA(m, v(u(ct)), 8, 8)))
	*J(p.Add(a, u(n))) = gw
	gx = *J(p.Add(a, base.MemoryEA(m, v(u(ct+cq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = gx
	cu = 56
	O = N + cs*cu
	gy = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = gy
	dr = 80
	gz = *J(p.Add(a, base.MemoryEA(m, v(u(O+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dr)), 0, 8))) = gz
	gA = *J(p.Add(a, base.MemoryEA(m, v(u(O+cu)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = gA
	gB = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = gB
	gC = *J(p.Add(a, base.MemoryEA(m, v(u(O+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = gC
	gD = *J(p.Add(a, base.MemoryEA(m, v(u(O+dr)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = gD
	cv = Fn30019(m, l0)
	a = m.M
	cw = Fn30019(m, l1)
	a = m.M
	cx = cv | cw
	if cx != 0 {
		w = cr
		goto V
	}
	fi = Fn30008(m, L)
	a = m.M
	w = fi
V:
	if cv != 0 {
		x = cr
		goto W
	}
	fj = Fn30031(m, L)
	a = m.M
	x = fj
W:
	if cw == 0 {
		goto X
	}
	cy = 0
	at = base.B2i32(x == cy)
	au = cy
f:
	if w != 0 {
		goto r
	}
	if at == 0 {
		goto r
	}
	cC = 4
	*I(p.Add(a, v(u(n))+96)) = cC
	*I(p.Add(a, v(u(n))+32)) = cC
g:
	cH = 4
	fo = *I(p.Add(a, v(u(c))+112))
	if fo == cH {
		goto Y
	}
	cI = 1
Z:
	fp = *I(p.Add(a, v(u(c))+48))
	if fp == 4 {
		goto aa
	}
	cJ = 1
ab:
	aY = 3
	cZ = cJ
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4))) = aY
	F = c + 16
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	switch c0 + -2 {
	case 0:
		goto ad
	case 1:
		aZ = 2
		goto s
	default:
		a0 = c0
	}
ae:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 96, 4)))
	switch c1 + -2 {
	case 0:
		goto af
	case 1:
		a1 = 2
		goto t
	default:
		a2 = c1
	}
ag:
	if u(a0+-1) < 2 {
		goto ah
	}
	if 1 < u(a2+-1) {
		goto ai
	}
ah:
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(c+448)), 0, 4)))
	*I(p.Add(a, v(u(F))+16)) = fx
ai:
	c2 = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 156, 1))) = b(base.B2i32(a2 != c2))
	*B(p.Add(a, v(u(F))+92)) = b(base.B2i32(a0 != c2))
	fy = Fn35748(m, c+16, e, aY, cZ, l5)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy != 0 {
		g = l5
		goto b
	}
	Fn35744(m, l5, c+16)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	g = l5
	goto b
K:
	eX = Fn35746(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX != 0 {
		g = l5
		goto b
	}
	b0 = 1
	*B(p.Add(a, v(u(c))+172)) = b(b0)
	*B(p.Add(a, v(u(c))+108)) = b(b0)
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if eZ != 0 {
		goto aj
	}
	b1 = 16
	l = c + b1
	aN = 56
	aO = e + aN
	al = e + 8
	b2 = 0
	b3 = Fn30040(m, aO)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	b4 = aO + b3<<4
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(b4)), 8, 8)))
	*J(p.Add(a, u(l))) = gf
	gg = *J(p.Add(a, base.MemoryEA(m, v(u(b4+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = gg
	K = aO + b3*aN
	gh = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = gh
	dp = 80
	gi = *J(p.Add(a, base.MemoryEA(m, v(u(K+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dp)), 0, 8))) = gi
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(K+aN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = gj
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = gk
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(K+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = gl
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(K+dp)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = gm
	b5 = Fn30019(m, l0)
	a = m.M
	b6 = Fn30019(m, l1)
	a = m.M
	b7 = b5 | b6
	if b7 != 0 {
		s = b2
		goto ak
	}
	e0 = Fn30008(m, al)
	a = m.M
	s = e0
ak:
	if b5 != 0 {
		t = b2
		goto al
	}
	e1 = Fn30031(m, al)
	a = m.M
	t = e1
al:
	if b6 == 0 {
		goto am
	}
	b8 = 0
	ao = base.B2i32(t == b8)
	ap = b8
h:
	if s != 0 {
		goto u
	}
	if ao == 0 {
		goto u
	}
	cc = 4
	*I(p.Add(a, v(u(l))+96)) = cc
	*I(p.Add(a, v(u(l))+32)) = cc
i:
	e6 = *I(p.Add(a, v(u(c))+48))
	e7 = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4))) = 3
	E = c + 16
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	switch ch + -2 {
	case 0:
		goto an
	case 1:
		aP = 2
		goto v
	default:
		aQ = ch
	}
ao:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	switch ci + -2 {
	case 0:
		goto ap
	case 1:
		aR = 2
		goto w
	default:
		aS = ci
	}
aq:
	if u(aQ+-1) < 2 {
		goto ar
	}
	if 1 < u(aS+-1) {
		goto as
	}
ar:
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(c+448)), 0, 4)))
	*I(p.Add(a, v(u(E))+16)) = e8
as:
	cj = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 156, 1))) = b(base.B2i32(aS != cj))
	*B(p.Add(a, v(u(E))+92)) = b(base.B2i32(aQ != cj))
	ck = 4
	if e7 == ck {
		goto at
	}
	cl = 1
au:
	if e6 == 4 {
		goto av
	}
	cm = 1
aw:
	e9 = Fn35748(m, c+16, e, 3, cm, l5)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 != 0 {
		g = l5
		goto b
	}
	Fn35744(m, l5, c+16)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	g = l5
	goto b
N:
	d8 = Fn35743(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 0 {
		g = l5
		goto b
	}
	f = e + 8
	Fn30002(m, l0, l1, c+16, e+56, C, f, l3)
	a = m.M
	aj = c + 112
	aK = c + 48
	ak = *I(p.Add(a, v(u(c))+112))
	bH = *I(p.Add(a, v(u(c))+48))
	if bH != 3 {
		goto ax
	}
	bI = Fn30003(m, e)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if ak != 3 {
		goto ay
	}
	if bI == 0 {
		goto x
	}
	eb = Fn30004(m, e)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == 0 {
		goto x
	}
	bJ = 1
	*I(p.Add(a, v(u(c))+112)) = bJ
	*I(p.Add(a, v(u(c))+48)) = bJ
c:
	aL = c + 32
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if bU != 3 {
		goto y
	}
	if bT != 3 {
		goto y
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if eP == 3 {
		goto az
	}
	bV = 5
aA:
	aM = 4
	bZ = bV
aB:
	*I(p.Add(a, u(aK))) = aM
	*I(p.Add(a, u(aL))) = bZ
	*I(p.Add(a, u(aj))) = aM
aC:
	eU = Fn35745(m, c+16, e, l5)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU != 0 {
		g = l5
		goto b
	}
	Fn35744(m, l5, c+16)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	g = l5
	goto b
L:
	ai = c + 16
	aI = e + 56
	bD = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4))) = bD
	f7 = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = f7
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 8)))
	*J(p.Add(a, u(ai))) = f8
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = f9
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ga
	gb = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 56, 8))) = gb
	gc = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = gc
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = gd
	ge = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 120, 8))) = ge
	bE = c + 48
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	aJ = 1
	bG = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bE+base.B2i32(bF != aJ)<<(uint(bG)%32))), 0, 4))) = aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(bE+base.B2i32(bF == aJ)<<(uint(bG)%32))), 0, 4))) = bD
	d5 = *I(p.Add(a, v(u(c))+48))
	if d5 != 2 {
		goto aD
	}
	*I(p.Add(a, v(u(c))+48)) = 1
aD:
	d6 = *I(p.Add(a, v(u(c))+112))
	if d6 != 2 {
		goto aE
	}
	*I(p.Add(a, v(u(c))+112)) = 1
aE:
	Fn35744(m, l5, c+16)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	g = l5
	goto b
M:
	dC = Fn35743(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC != 0 {
		g = l5
		goto b
	}
	a3 = e + 56
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	if dE != 1 {
		goto aF
	}
	h = c + 16
	G = e + 8
	Fn30026(m, h, 4, a3, C)
	a = m.M
	dF = Fn30019(m, l0)
	a = m.M
	ae = Fn30019(m, l1)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	if ae == 0 {
		goto aG
	}
	Q = 0
	if q == Q {
		ay = Q
		goto z
	}
	R = Q
	y = Q
	S = Q
aH:
	if y != 1 {
		goto A
	}
	if R&q != -1 {
		goto A
	}
	a7 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = a7
	*I(p.Add(a, v(u(h))+32)) = a7
	dI = 1
	*B(p.Add(a, v(u(h))+20)) = b(dI)
d:
	dV = *I(p.Add(a, v(u(c))+48))
	if dV != 3 {
		goto aI
	}
	dW = 1
	*B(p.Add(a, v(u(c))+172)) = b(dW)
aI:
	aF = c + 48
	ah = c + 112
	dX = *I(p.Add(a, v(u(c))+112))
	if dX != 3 {
		goto aJ
	}
	dY = 1
	*B(p.Add(a, v(u(c))+108)) = b(dY)
aJ:
	aG = c + 32
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if bx != 3 {
		goto B
	}
	if bw != 3 {
		goto B
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if dZ == 3 {
		goto aK
	}
	by = 5
aL:
	aH = 4
	bC = by
aM:
	*I(p.Add(a, u(aF))) = aH
	*I(p.Add(a, u(aG))) = bC
	*I(p.Add(a, u(ah))) = aH
aN:
	Fn35744(m, l5, c+16)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	g = l5
	goto b
aF:
	k = c + 16
	H = e + 32
	Fn30026(m, k, 4, a3, C)
	a = m.M
	dN = Fn30019(m, l1)
	a = m.M
	ag = Fn30019(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if ag == 0 {
		goto aO
	}
	U = 0
	if r == U {
		aC = U
		goto C
	}
	V = U
	z = U
	W = U
aP:
	if z != 1 {
		goto D
	}
	if V&r != -1 {
		goto D
	}
	bm = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bm
	*I(p.Add(a, v(u(k))+32)) = bm
	dQ = 1
	*B(p.Add(a, v(u(k))+20)) = b(dQ)
e:
	goto d
aQ:
	dG = Fn30007(m, G)
	a = m.M
	dH = Fn30027(m, G)
	a = m.M
	R = ax
	y = dG
	S = dH
	goto aH
z:
	a4 = c + 48
	a5 = -1
	a6 = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(a4+base.B2i32(ay == a5)<<(uint(a6)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(a4+base.B2i32(ay != a5)<<(uint(a6)%32))), 0, 4))) = 1
	goto d
aG:
	ax = Fn30005(m, G)
	a = m.M
	if q != 0-ax {
		goto aQ
	}
	ay = ax
	goto z
A:
	if y != -1 {
		goto j
	}
	if q != 1 {
		goto j
	}
	if R != 1 {
		goto j
	}
	az = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = az
	*B(p.Add(a, v(u(h))+20)) = b(az)
	a8 = 3
	if S != -1 {
		goto aR
	}
	a9 = az
aS:
	if ae != 0 {
		goto aT
	}
	ba = a9
aU:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = ba
	goto d
j:
	dJ = base.B2i32(q != y)
	if q != y {
		goto E
	}
	if q != R {
		goto E
	}
	bb = 1
	bc = base.B2i32(y == bb) ^ (ae | base.B2i32(S != 0))
	af = bc ^ bb
	if dF|ae != 0 {
		T = af
		goto k
	}
	if S*q != -1 {
		T = af
		goto k
	}
	dK = Fn30028(m, G)
	a = m.M
	dL = Fn30029(m, G)
	a = m.M
	if dK*dL != 1 {
		T = af
		goto k
	}
	dM = Fn30030(m, G)
	a = m.M
	if dM*S == -1 {
		goto aV
	}
	bd = af
aW:
	T = bd
k:
	be = c + 48
	bf = 6
	aA = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(be+T<<(uint(bf)%32))), 0, 4))) = aA
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(aA)
	*I(p.Add(a, base.MemoryEA(m, v(u(be+(T^aA)<<(uint(bf)%32))), 0, 4))) = 2
	goto d
aR:
	a9 = a8
	goto aS
aT:
	ba = a8
	goto aU
E:
	if R != 0 {
		goto aX
	}
	if q != y {
		goto aY
	}
	bg = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bg
	*I(p.Add(a, v(u(h))+32)) = bg
	goto d
aV:
	bd = bc
	goto aW
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
aY:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	bh = 1
	if y == bh {
		goto aZ
	}
	bi = bh
a0:
	*I(p.Add(a, v(u(h))+32)) = bi
	goto d
aZ:
	bi = 2
	goto a0
a1:
	dO = Fn30007(m, H)
	a = m.M
	dP = Fn30027(m, H)
	a = m.M
	V = aB
	z = dO
	W = dP
	goto aP
C:
	bj = c + 48
	bk = -1
	bl = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bj+base.B2i32(aC != bk)<<(uint(bl)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bj+base.B2i32(aC == bk)<<(uint(bl)%32))), 0, 4))) = 1
	goto e
aO:
	aB = Fn30005(m, H)
	a = m.M
	if r != 0-aB {
		goto a1
	}
	aC = aB
	goto C
D:
	if z != -1 {
		goto l
	}
	if r != 1 {
		goto l
	}
	if V != 1 {
		goto l
	}
	aD = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aD
	*B(p.Add(a, v(u(k))+20)) = b(aD)
	bn = 3
	if W != -1 {
		goto a2
	}
	bo = aD
a3:
	if ag != 0 {
		goto a4
	}
	bp = bo
a5:
	*I(p.Add(a, v(u(k))+32)) = bp
	goto e
l:
	dR = base.B2i32(r != z)
	if r != z {
		goto F
	}
	if r != V {
		goto F
	}
	X = base.B2i32(z == 1) ^ (ag | base.B2i32(W != 0))
	if dN|ag != 0 {
		Y = X
		goto m
	}
	if W*r != -1 {
		Y = X
		goto m
	}
	dS = Fn30028(m, H)
	a = m.M
	dT = Fn30029(m, H)
	a = m.M
	if dS*dT != 1 {
		Y = X
		goto m
	}
	dU = Fn30030(m, H)
	a = m.M
	if dU*W == -1 {
		goto a6
	}
	bq = X
a7:
	Y = bq
m:
	br = c + 48
	bs = 6
	aE = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(br+Y<<(uint(bs)%32))), 0, 4))) = aE
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(aE)
	*I(p.Add(a, base.MemoryEA(m, v(u(br+(Y^aE)<<(uint(bs)%32))), 0, 4))) = 2
	goto e
a2:
	bo = bn
	goto a3
a4:
	bp = bn
	goto a5
F:
	if V != 0 {
		goto a8
	}
	if r != z {
		goto a9
	}
	bt = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bt
	*I(p.Add(a, v(u(k))+32)) = bt
	goto e
a6:
	bq = X ^ 1
	goto a7
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
a9:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	bu = 1
	if z == bu {
		goto ba
	}
	bv = bu
bb:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = bv
	goto e
ba:
	bv = 2
	goto bb
B:
	bz = bx + -2
	if 2 < u(bz) {
		bA = bw
		goto bc
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(bz<<2)), 10845124, 4)))
	*I(p.Add(a, u(aF))) = d0
	d1 = *I(p.Add(a, u(ah)))
	bA = d1
bc:
	bB = bA + -2
	if 2 < u(bB) {
		goto bd
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bB<<2)), 10845124, 4)))
	*I(p.Add(a, u(ah))) = d2
bd:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if d3 != 8 {
		goto aN
	}
	aH = 1
	bC = 4
	goto aM
aK:
	by = 6
	goto aL
ax:
	if ak != 3 {
		goto be
	}
	ej = Fn30004(m, e)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto bf
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 12, 4)))
	en = Fn30035(m, f)
	a = m.M
	eo = Fn30039(m, f, el, em, en)
	a = m.M
	if eo != 0 {
		goto bg
	}
	ep = 1
	*B(p.Add(a, v(u(c))+172)) = b(ep)
	goto c
ay:
	if bI == 0 {
		goto bh
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 12, 4)))
	ef = Fn30038(m, f)
	a = m.M
	eg = Fn30039(m, f, ed, ee, ef)
	a = m.M
	if eg != 0 {
		goto bi
	}
	eh = 1
	*B(p.Add(a, v(u(c))+108)) = b(eh)
	goto c
x:
	bK = 1
	*B(p.Add(a, v(u(c))+172)) = b(bK)
	*B(p.Add(a, v(u(c))+108)) = b(bK)
	goto c
bh:
	ei = 1
	*B(p.Add(a, v(u(c))+172)) = b(ei)
	goto c
bi:
	*I(p.Add(a, v(u(c))+48)) = 1
	goto c
be:
	switch bH {
	case 0:
		goto bj
	default:
		goto c
	case 4:
		goto bk
	}
bf:
	eq = 1
	*B(p.Add(a, v(u(c))+108)) = b(eq)
	goto c
bg:
	*I(p.Add(a, v(u(c))+112)) = 1
	goto c
bj:
	if ak != 0 {
		goto c
	}
	bQ = Fn30003(m, e)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bR = Fn30004(m, e)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if bQ != 0 {
		goto bl
	}
	if bR == 0 {
		goto c
	}
bl:
	bS = 1
	*I(p.Add(a, v(u(c))+112)) = bS
	*I(p.Add(a, v(u(c))+48)) = bS
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 12, 4)))
	eF = Fn30038(m, f)
	a = m.M
	eG = Fn30035(m, f)
	a = m.M
	eH = Fn30039(m, f, eE, eF, eG)
	a = m.M
	if eH != 0 {
		goto G
	}
	*I(p.Add(a, v(u(c))+48)) = 4
	if bQ == 0 {
		goto G
	}
	eI = 1
	*B(p.Add(a, v(u(c))+108)) = b(eI)
G:
	eJ = *I(p.Add(a, v(u(f))+16))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 12, 4)))
	eL = Fn30035(m, f)
	a = m.M
	eM = Fn30038(m, f)
	a = m.M
	eN = Fn30039(m, f, eK, eL, eM)
	a = m.M
	if eN != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+112)) = 4
	if bR == 0 {
		goto c
	}
	eO = 1
	*B(p.Add(a, v(u(c))+172)) = b(eO)
	goto c
bk:
	if ak != 4 {
		goto c
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 8, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 12, 4)))
	et = Fn30035(m, f)
	a = m.M
	eu = Fn30039(m, f, er, es, et)
	a = m.M
	bO = *I(p.Add(a, v(u(f))+20))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 12, 4)))
	ex = Fn30038(m, f)
	a = m.M
	ey = Fn30039(m, f, ev, ew, ex)
	a = m.M
	if eu != 0-ey {
		goto c
	}
	ez = Fn30003(m, e)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		goto c
	}
	bP = 1
	*I(p.Add(a, v(u(c))+112)) = bP
	*I(p.Add(a, v(u(c))+48)) = bP
	goto c
y:
	bW = bU + -2
	if 2 < u(bW) {
		bX = bT
		goto bm
	}
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(bW<<2)), 10845124, 4)))
	*I(p.Add(a, u(aK))) = eQ
	eR = *I(p.Add(a, u(aj)))
	bX = eR
bm:
	bY = bX + -2
	if 2 < u(bY) {
		goto bn
	}
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(bY<<2)), 10845124, 4)))
	*I(p.Add(a, u(aj))) = eS
bn:
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if eT != 8 {
		goto aC
	}
	aM = 1
	bZ = 4
	goto aB
az:
	bV = 6
	goto aA
aj:
	base.MemoryCopy(m, c+448, c+16, i(160))
	cn = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 4))) = cn
	*I(p.Add(a, v(u(c))+480)) = cn
	A = c + 296
	aq = e + 64
	aT = 0
bo:
	fc = *I(p.Add(a, v(u(e))+56))
	if u(fc) <= u(aT) {
		g = l5
		goto b
	}
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 8))) = gn
	co = 8
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(aq+co)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+456)), 0, 8))) = gp
	gq = *J(p.Add(a, base.MemoryEA(m, v(u(A+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 8))) = gq
	gr = *J(p.Add(a, base.MemoryEA(m, v(u(A+co)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 8))) = gr
	gs = *J(p.Add(a, base.MemoryEA(m, v(u(A+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 8))) = gs
	gt = *J(p.Add(a, base.MemoryEA(m, v(u(A+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8))) = gt
	gu = *J(p.Add(a, base.MemoryEA(m, v(u(A+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = gu
	*I(p.Add(a, v(u(c))+464)) = 0
	gv = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, v(u(c))+448)) = gv
	Fn35744(m, l5, c+448)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	A = A + 56
	aq = aq + 16
	aT = aT + 1
	goto bo
am:
	am = Fn30005(m, al)
	a = m.M
	b9 = base.B2i32(t == am)
	if t != am {
		ao = b9
		ap = am
		goto h
	}
	if b7^1 == 0 {
		ao = b9
		ap = am
		goto h
	}
	e2 = Fn30009(m, al)
	a = m.M
	if e2*s != -1 {
		ao = 1
		ap = t
		goto h
	}
	an = 1
	e3 = base.B2i32(s == an)
	if s == an {
		goto bp
	}
	ca = an
bq:
	*I(p.Add(a, v(u(l))+96)) = ca
	if s == an {
		goto br
	}
	cb = 2
bs:
	*I(p.Add(a, v(u(l))+32)) = cb
	goto i
bp:
	ca = 2
	goto bq
br:
	cb = 1
	goto bs
u:
	if ap*t == -1 {
		goto bt
	}
	e4 = base.B2i32(s == -1)
	if s == -1 {
		goto bu
	}
	cd = 2
bv:
	*I(p.Add(a, v(u(l))+96)) = cd
	if s == -1 {
		goto bw
	}
	ce = 1
bx:
	*I(p.Add(a, v(u(l))+32)) = ce
	goto i
bt:
	e5 = base.B2i32(t == -1)
	if t == -1 {
		goto by
	}
	cf = 2
bz:
	*I(p.Add(a, v(u(l))+96)) = cf
	if t == -1 {
		goto bA
	}
	cg = 1
bB:
	*I(p.Add(a, v(u(l))+32)) = cg
	goto i
bu:
	cd = 1
	goto bv
bw:
	ce = 2
	goto bx
by:
	cf = 1
	goto bz
bA:
	cg = 2
	goto bB
v:
	*I(p.Add(a, v(u(E))+32)) = aP
	aQ = aP
	goto ao
an:
	aP = 1
	goto v
w:
	*I(p.Add(a, v(u(E))+96)) = aR
	aS = aR
	goto aq
ap:
	aR = 1
	goto w
at:
	cl = ck
	goto au
av:
	cm = cl
	goto aw
T:
	fB = Fn35749(m, c+16, e, l5)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	Fn35750(m, l0, l1, c+16, c+444, e, e+8, 4)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *I(p.Add(a, v(u(c))+444))
	g = fE
	goto b
U:
	cK = 16
	o = c + cK
	cL = 0
	cM = Fn30040(m, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	cN = N + cM<<4
	gE = *J(p.Add(a, base.MemoryEA(m, v(u(cN)), 8, 8)))
	*J(p.Add(a, u(o))) = gE
	gF = *J(p.Add(a, base.MemoryEA(m, v(u(cN+cK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = gF
	cO = 56
	P = N + cM*cO
	gG = *J(p.Add(a, base.MemoryEA(m, v(u(P+cO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = gG
	dq = 80
	gH = *J(p.Add(a, base.MemoryEA(m, v(u(P+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+dq)), 0, 8))) = gH
	gI = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = gI
	gJ = *J(p.Add(a, base.MemoryEA(m, v(u(P+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = gJ
	gK = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = gK
	gL = *J(p.Add(a, base.MemoryEA(m, v(u(P+dq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = gL
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	cQ = Fn30019(m, l0)
	a = m.M
	cR = Fn30019(m, l1)
	a = m.M
	if cQ != 0 {
		aU = cL
		goto bC
	}
	fq = Fn30031(m, L)
	a = m.M
	aU = fq
bC:
	if cR != 0 {
		aV = cL
		goto bD
	}
	fr = Fn30007(m, L)
	a = m.M
	aV = fr
bD:
	cS = 1
	if cP == cS {
		goto bE
	}
	cT = aV
bF:
	Z = cT * cP
	fs = base.B2i32(Z == 1)
	if Z == 1 {
		goto bG
	}
	cU = cS
bH:
	if Z != 0 {
		goto bI
	}
	cV = 4
bJ:
	*I(p.Add(a, v(u(o))+96)) = cV
	if Z == 1 {
		goto bK
	}
	cW = 2
bL:
	if Z != 0 {
		goto bM
	}
	cX = 4
bN:
	*I(p.Add(a, v(u(o))+32)) = cX
	if cQ|base.B2i32(aU != 0) != 0 {
		goto bO
	}
	ft = Fn30041(m, l0)
	a = m.M
	aW = ft
bP:
	ds = *D(p.Add(a, u(o)))
	gV = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 8)))
	dt = base.F64_sub(ds, gV)
	du = *D(p.Add(a, v(u(o))+8))
	gW = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 16, 8)))
	dv = base.F64_sub(du, gW)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(dt, dt), base.F64_mul(dv, dv))
	if cR|base.B2i32(aV != 0) != 0 {
		goto bQ
	}
	fv = Fn30041(m, l1)
	a = m.M
	gX = *D(p.Add(a, v(u(o))+8))
	gY = *D(p.Add(a, u(o)))
	aX = fv
	dw = gY
	dx = gX
bR:
	gZ = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 8)))
	dy = base.F64_sub(dw, gZ)
	g0 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 8)))
	dz = base.F64_sub(dx, g0)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(dy, dy), base.F64_mul(dz, dz))
	cY = 4
	aY = cY
	cZ = cY
	goto ac
X:
	ar = Fn30005(m, L)
	a = m.M
	cz = base.B2i32(x == ar)
	if x != ar {
		at = cz
		au = ar
		goto f
	}
	if cx^1 == 0 {
		at = cz
		au = ar
		goto f
	}
	fk = Fn30009(m, L)
	a = m.M
	if fk*w != -1 {
		at = 1
		au = x
		goto f
	}
	as = 1
	fl = base.B2i32(w == as)
	if w == as {
		goto bS
	}
	cA = as
bT:
	*I(p.Add(a, v(u(n))+96)) = cA
	if w == as {
		goto bU
	}
	cB = 2
bV:
	*I(p.Add(a, v(u(n))+32)) = cB
	goto g
bS:
	cA = 2
	goto bT
bU:
	cB = 1
	goto bV
r:
	if au*x == -1 {
		goto bW
	}
	fm = base.B2i32(w == -1)
	if w == -1 {
		goto bX
	}
	cD = 2
bY:
	*I(p.Add(a, v(u(n))+96)) = cD
	if w == -1 {
		goto bZ
	}
	cE = 1
b0:
	*I(p.Add(a, v(u(n))+32)) = cE
	goto g
bW:
	fn = base.B2i32(x == -1)
	if x == -1 {
		goto b1
	}
	cF = 2
b2:
	*I(p.Add(a, v(u(n))+96)) = cF
	if x == -1 {
		goto b3
	}
	cG = 1
b4:
	*I(p.Add(a, v(u(n))+32)) = cG
	goto g
bX:
	cD = 1
	goto bY
bZ:
	cE = 2
	goto b0
b1:
	cF = 1
	goto b2
b3:
	cG = 2
	goto b4
Y:
	cI = cH
	goto Z
aa:
	cJ = cI
	goto ab
bE:
	cT = aU
	goto bF
bG:
	cU = 2
	goto bH
bI:
	cV = cU
	goto bJ
bK:
	cW = 1
	goto bL
bM:
	cX = cW
	goto bN
bO:
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aW = fu
	goto bP
bQ:
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aX = fw
	dw = ds
	dx = du
	goto bR
s:
	*I(p.Add(a, v(u(F))+32)) = aZ
	a0 = aZ
	goto ae
ad:
	aZ = 1
	goto s
t:
	*I(p.Add(a, v(u(F))+96)) = a1
	a2 = a1
	goto ag
af:
	a1 = 1
	goto t
P:
	fH = i(m.ExcTag)
	gM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = 10840972
	fI = Fn7946(m, av+4)
	a = m.M
	fJ = Fn8959(m, av)
	a = m.M
	{
		m.ExcTag = u(fH)
		m.ExcVals[0] = v(gM)
		m.ExcPending = 1
	}
	goto a
o:
	dn = dm
	do = 1
	goto S
}
func Fn36749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aV, eh, ei, ai, aj, ej, ek, ak, al, bU, el, em, N, O, en, eo d
	var ep, eq, er, l, n, o, q, r, s, am, aW, es, et, aX, bV, an d
	var bW, aY, P, bX, aZ, bY, ao, a0, bZ, b0, t, eu, b1, b2, Q, b3 d
	var R, b4, S, b5, T, a1, a2, a3, a4, b6, ev, ew, a5, b7, ap, b8 d
	var a6, U, b9, a7, ca, aq, a8, cb, cc, cd, ce, a9, cf, cg, ba, ch d
	var ci, w, cj, ck, bb, ar, cl, cm, cn, V, co, as, cp, cq, cr, x d
	var cs, at, ct, cu, ex, ey, bc, cv, au, cw, bd, W, cx, be, cy, av d
	var bf, cz, cA, cB, ez, cC, eA, bg, cD, aw, cE, bh, X, cF, bi, cG d
	var ax, bj, cH, cI, cJ, cK, bk, cL, cM, bl, cN, cO, y, cP, cQ, bm d
	var ay, cR, cS, cT, Y, cU, az, cV, cW, cX, z, cY, aA, cZ, c0, c1 d
	var c2, Z, c3, c4, bn, c5, c6, A, c7, c8, bo, aB, c9, da, bp, db d
	var aa, dc, g, dd, aC, de, df, dg, aD, dh, di, eB, e, bq, br, eC d
	var eD, b, bs, bt, bu, dj, eE, dk, c, eF, dl, dm, dn, do, aE, aF i
	var dp, dq, dr, ds, aG, aH, aI, ab, B, dt, du, dv, dw, bv, dx, dy i
	var dz, C, E, aJ, dA, bw, dB, dC, bx, aK, dD, by, bz, bA, h, bB i
	var dE, bC, ac, dF, dG, dH, dI, aL, dJ, dK, dL, dM, aM, aN, aO, ad i
	var F, dN, dO, dP, dQ, bD, dR, dS, dT, G, H, aP, dU, bE, dV, dW i
	var bF, aQ, dX, bG, bH, bI, k, bJ, dY, bK, ae, f, aR, dZ, d0, d1 i
	var d2, d3, bL, d4, d5, d6, K, L, aS, d7, bM, d8, d9, af, ag, bN i
	var ea, bO, aT, eb, bP, bQ, ec, bR, ah, bS, ed, bT, ee, aU, ef, eg i
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV j
	var eW, eX, eY j
	aV = d(0)
	eD = m.G0
	b = eD - 656
	m.G0 = b
	eG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = eG | 2199023255552
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = 4607182418800017408
	bs = *I(p.Add(a, v(u(l0))+8))
	if bs == 0 {
		ai = aV
		aj = aV
		goto k
	}
	eh = *D(p.Add(a, base.MemoryEA(m, v(u(bs)), 8, 8)))
	ei = *D(p.Add(a, u(bs)))
	ai = ei
	aj = eh
k:
	eH = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = eH | 2199023255552
	bt = *I(p.Add(a, v(u(l1))+8))
	if bt == 0 {
		ak = aV
		al = d(0)
		goto l
	}
	ej = *D(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 8)))
	ek = *D(p.Add(a, u(bt)))
	ak = ek
	al = ej
l:
	eI = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l2))+16)) = eI | 2199023255552
	bu = *I(p.Add(a, v(u(l2))+8))
	if bu != 0 {
		goto m
	}
	bU = d(0)
	N = bU
	O = bU
n:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8))) = base.F64_sub(ai, N)
	*D(p.Add(a, v(u(b))+208)) = base.F64_sub(al, O)
	*D(p.Add(a, v(u(b))+192)) = base.F64_sub(aj, O)
	*D(p.Add(a, v(u(b))+176)) = base.F64_sub(ak, N)
	dj = b + 136
	eE = m.G0
	dk = 48
	c = eE - dk
	m.G0 = c
	en = *D(p.Add(a, base.MemoryEA(m, v(u(b+224)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = base.F64_abs(en)
	eo = *D(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8)))
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(eo)
	ep = *D(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8)))
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(ep)
	eq = *D(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8)))
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(eq)
	*J(p.Add(a, v(u(c))+8)) = 4607182418800017408
	eF = Fn29586(m, c+40, c+32, c+24, c+16, c+8)
	a = m.M
	er = *D(p.Add(a, base.MemoryEA(m, v(u(eF)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 8))) = er
	m.G0 = c + dk
	l = *D(p.Add(a, v(u(b))+224))
	n = *D(p.Add(a, v(u(b))+208))
	o = base.F64_mul(l, n)
	*D(p.Add(a, v(u(b))+160)) = o
	q = *D(p.Add(a, v(u(b))+192))
	r = *D(p.Add(a, v(u(b))+176))
	s = base.F64_mul(q, r)
	*D(p.Add(a, v(u(b))+144)) = s
	am = base.F64_sub(o, s)
	aW = base.F64_add(base.F64_abs(o), base.F64_abs(s))
	if base.F64_ge(base.F64_abs(am), base.F64_mul(aW, d(3.3306690738754716e-16))) != 0 {
		e = am
		goto a
	}
	if base.F64_gt(o, d(0)) == 0 {
		goto o
	}
	if base.F64_le(s, d(0)) != 0 {
		e = am
		goto a
	}
o:
	if base.F64_lt(o, d(0)) == 0 {
		goto p
	}
	if base.F64_ge(s, d(0)) != 0 {
		e = am
		goto a
	}
p:
	dl = b + 168
	es = Fn36637(m, l, n, base.F64_neg(o))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(dl)), 0, 8))) = es
	dm = b + 152
	et = Fn36637(m, q, r, base.F64_neg(s))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 8))) = et
	dn = b + 120
	eJ = *J(p.Add(a, u(dl)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = eJ
	do = b + 104
	eK = *J(p.Add(a, u(dm)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = eK
	eL = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, v(u(b))+120)) = eL
	eM = *J(p.Add(a, v(u(b))+144))
	*J(p.Add(a, v(u(b))+104)) = eM
	aE = b + 624
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(dn)), 8, 8)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(do)), 8, 8)))
	an = base.F64_sub(aX, bV)
	bW = base.F64_sub(aX, an)
	*D(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = base.F64_add(base.F64_sub(bW, bV), base.F64_sub(aX, base.F64_add(an, bW)))
	aY = *D(p.Add(a, u(dn)))
	P = base.F64_add(an, aY)
	bX = base.F64_sub(P, aY)
	aZ = base.F64_add(base.F64_sub(an, bX), base.F64_sub(aY, base.F64_sub(P, bX)))
	bY = *D(p.Add(a, u(do)))
	ao = base.F64_sub(aZ, bY)
	a0 = base.F64_add(P, ao)
	*D(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 8))) = a0
	bZ = base.F64_sub(aZ, ao)
	*D(p.Add(a, v(u(aE))+8)) = base.F64_add(base.F64_sub(bZ, bY), base.F64_sub(aZ, base.F64_add(ao, bZ)))
	b0 = base.F64_sub(a0, P)
	*D(p.Add(a, v(u(aE))+16)) = base.F64_add(base.F64_sub(ao, b0), base.F64_sub(P, base.F64_sub(a0, b0)))
	aF = 0
	t = d(0)
q:
	if aF == 32 {
		goto r
	}
	eu = *D(p.Add(a, base.MemoryEA(m, v(u(b+624+aF)), 0, 8)))
	aF = aF + 8
	t = base.F64_add(t, eu)
	goto q
m:
	el = *D(p.Add(a, base.MemoryEA(m, v(u(bu)), 8, 8)))
	em = *D(p.Add(a, u(bu)))
	N = em
	O = el
	goto n
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 8))) = 0
	*D(p.Add(a, v(u(b))+240)) = e
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(b+240)), 0, 8)))
	br = *D(p.Add(a, base.MemoryEA(m, v(u(b+560)), 0, 8)))
	if base.F64_eq(bq, br) != 0 {
		aU = 1
		goto b
	}
	ee = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(bq)&9223372036854775807 {
		aU = ee
		goto b
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(br)&9223372036854775807 {
		aU = ee
		goto b
	}
	eC = *D(p.Add(a, u(dj)))
	aU = base.F64_le(base.F64_abs(base.F64_sub(bq, br)), base.F64_mul(eC, d(2.220446049250313e-16)))
b:
	m.G0 = b + 656
	if base.F64_gt(e, d(0)) != 0 {
		goto s
	}
	ef = -1
t:
	if aU != 0 {
		goto u
	}
	eg = ef
v:
	return eg
r:
	b1 = base.F64_abs(t)
	if base.F64_ge(b1, base.F64_mul(aW, d(2.2204460492503146e-16))) != 0 {
		e = t
		goto a
	}
	b2 = base.F64_sub(ak, r)
	Q = base.F64_add(base.F64_sub(b2, N), base.F64_sub(ak, base.F64_add(r, b2)))
	b3 = base.F64_sub(aj, q)
	R = base.F64_add(base.F64_sub(b3, O), base.F64_sub(aj, base.F64_add(q, b3)))
	b4 = base.F64_sub(al, n)
	S = base.F64_add(base.F64_sub(b4, O), base.F64_sub(al, base.F64_add(n, b4)))
	b5 = base.F64_sub(ai, l)
	T = base.F64_add(base.F64_sub(b5, N), base.F64_sub(ai, base.F64_add(l, b5)))
	if base.F64_ne(T, d(0)) != 0 {
		goto c
	}
	if base.F64_ne(R, d(0)) != 0 {
		goto c
	}
	if base.F64_ne(S, d(0)) != 0 {
		goto c
	}
	if base.F64_eq(Q, d(0)) != 0 {
		e = t
		goto a
	}
c:
	a1 = base.F64_mul(l, S)
	a2 = base.F64_mul(n, T)
	a3 = base.F64_mul(q, Q)
	a4 = base.F64_mul(r, R)
	b6 = base.F64_add(base.F64_sub(base.F64_add(a1, a2), base.F64_add(a3, a4)), t)
	if base.F64_ge(base.F64_abs(b6), base.F64_add(base.F64_mul(aW, d(1.1093356479670487e-31)), base.F64_mul(b1, d(3.3306690738754706e-16)))) != 0 {
		e = b6
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 544, 8))) = a2
	dp = b + 552
	ev = Fn36637(m, T, n, base.F64_neg(a2))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 8))) = ev
	*D(p.Add(a, v(u(b))+528)) = a4
	dq = b + 536
	ew = Fn36637(m, R, r, base.F64_neg(a4))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 8))) = ew
	dr = b + 88
	eN = *J(p.Add(a, u(dp)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = eN
	ds = b + 72
	eO = *J(p.Add(a, u(dq)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = eO
	eP = *J(p.Add(a, v(u(b))+544))
	*J(p.Add(a, v(u(b))+88)) = eP
	eQ = *J(p.Add(a, v(u(b))+528))
	*J(p.Add(a, v(u(b))+72)) = eQ
	aG = b + 240
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(dr)), 8, 8)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(ds)), 8, 8)))
	ap = base.F64_sub(a5, b7)
	b8 = base.F64_sub(a5, ap)
	*D(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = base.F64_add(base.F64_sub(b8, b7), base.F64_sub(a5, base.F64_add(ap, b8)))
	a6 = *D(p.Add(a, u(dr)))
	U = base.F64_add(ap, a6)
	b9 = base.F64_sub(U, a6)
	a7 = base.F64_add(base.F64_sub(ap, b9), base.F64_sub(a6, base.F64_sub(U, b9)))
	ca = *D(p.Add(a, u(ds)))
	aq = base.F64_sub(a7, ca)
	a8 = base.F64_add(U, aq)
	*D(p.Add(a, base.MemoryEA(m, v(u(aG)), 24, 8))) = a8
	cb = base.F64_sub(a7, aq)
	*D(p.Add(a, v(u(aG))+8)) = base.F64_add(base.F64_sub(cb, ca), base.F64_sub(a7, base.F64_add(aq, cb)))
	cc = base.F64_sub(a8, U)
	*D(p.Add(a, v(u(aG))+16)) = base.F64_add(base.F64_sub(aq, cc), base.F64_sub(U, base.F64_sub(a8, cc)))
	aH = b + 624
	aI = b + 240
	ab = b + 560
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	B = base.F64_gt(base.F64_abs(cd), base.F64_abs(ce))
	if B != 0 {
		goto w
	}
	dt = 2
x:
	if B != 0 {
		goto y
	}
	du = 1
z:
	if B != 0 {
		goto A
	}
	a9 = cd
B:
	dv = 3
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(aH+B<<(uint(dv)%32))), 0, 8)))
	dw = B ^ 1
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(aI+dw<<(uint(dv)%32))), 0, 8)))
	bv = base.F64_gt(base.F64_abs(cg), base.F64_abs(cf))
	if bv != 0 {
		goto C
	}
	ba = cg
D:
	ch = base.F64_add(a9, ba)
	ci = base.F64_sub(a9, base.F64_sub(ch, ba))
	if base.F64_ne(ci, d(0)) != 0 {
		goto E
	}
	dx = 0
F:
	if bv != 0 {
		goto G
	}
	dy = dt
H:
	if bv != 0 {
		goto I
	}
	dz = B
J:
	w = ch
	C = dz
	E = dy
	aJ = dx
e:
	if 3 < u(C) {
		goto f
	}
	if 4 <= u(E) {
		goto f
	}
	dA = 3
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(aH+C<<(uint(dA)%32))), 0, 8)))
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(aI+E<<(uint(dA)%32))), 0, 8)))
	bw = base.F64_gt(base.F64_abs(ck), base.F64_abs(cj))
	if bw != 0 {
		goto K
	}
	bb = ck
L:
	ar = base.F64_add(w, bb)
	cl = base.F64_sub(ar, w)
	dB = C + bw
	dC = E + (bw ^ 1)
	cm = base.F64_add(base.F64_sub(w, base.F64_sub(ar, cl)), base.F64_sub(bb, cl))
	if base.F64_eq(cm, d(0)) != 0 {
		w = ar
		C = dB
		E = dC
		goto e
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(ab+aJ<<3)), 0, 8))) = cm
	w = ar
	C = dB
	E = dC
	aJ = aJ + 1
	goto e
M:
	*D(p.Add(a, v(u(b))+448)) = a1
	dF = b + 456
	ex = Fn36637(m, l, S, base.F64_neg(a1))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 8))) = ex
	*D(p.Add(a, v(u(b))+432)) = a3
	dG = b + 440
	ey = Fn36637(m, q, Q, base.F64_neg(a3))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 8))) = ey
	dH = b + 56
	eR = *J(p.Add(a, u(dF)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = eR
	dI = b + 40
	eS = *J(p.Add(a, u(dG)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = eS
	eT = *J(p.Add(a, v(u(b))+448))
	*J(p.Add(a, v(u(b))+56)) = eT
	eU = *J(p.Add(a, v(u(b))+432))
	*J(p.Add(a, v(u(b))+40)) = eU
	aL = b + 240
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(dH)), 8, 8)))
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(dI)), 8, 8)))
	au = base.F64_sub(bc, cv)
	cw = base.F64_sub(bc, au)
	*D(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = base.F64_add(base.F64_sub(cw, cv), base.F64_sub(bc, base.F64_add(au, cw)))
	bd = *D(p.Add(a, u(dH)))
	W = base.F64_add(au, bd)
	cx = base.F64_sub(W, bd)
	be = base.F64_add(base.F64_sub(au, cx), base.F64_sub(bd, base.F64_sub(W, cx)))
	cy = *D(p.Add(a, u(dI)))
	av = base.F64_sub(be, cy)
	bf = base.F64_add(W, av)
	*D(p.Add(a, base.MemoryEA(m, v(u(aL)), 24, 8))) = bf
	cz = base.F64_sub(be, av)
	*D(p.Add(a, v(u(aL))+8)) = base.F64_add(base.F64_sub(cz, cy), base.F64_sub(be, base.F64_add(av, cz)))
	cA = base.F64_sub(bf, W)
	*D(p.Add(a, v(u(aL))+16)) = base.F64_add(base.F64_sub(av, cA), base.F64_sub(W, base.F64_sub(bf, cA)))
	cB = base.F64_mul(T, S)
	*D(p.Add(a, v(u(b))+384)) = cB
	dJ = b + 392
	ez = Fn36637(m, T, S, base.F64_neg(cB))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8))) = ez
	cC = base.F64_mul(R, Q)
	*D(p.Add(a, v(u(b))+368)) = cC
	dK = b + 376
	eA = Fn36637(m, R, Q, base.F64_neg(cC))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 8))) = eA
	dL = b + 24
	eV = *J(p.Add(a, u(dJ)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = eV
	dM = b + 8
	eW = *J(p.Add(a, u(dK)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = eW
	eX = *J(p.Add(a, v(u(b))+384))
	*J(p.Add(a, v(u(b))+24)) = eX
	eY = *J(p.Add(a, v(u(b))+368))
	*J(p.Add(a, v(u(b))+8)) = eY
	aM = b + 400
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(dL)), 8, 8)))
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(dM)), 8, 8)))
	aw = base.F64_sub(bg, cD)
	cE = base.F64_sub(bg, aw)
	*D(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = base.F64_add(base.F64_sub(cE, cD), base.F64_sub(bg, base.F64_add(aw, cE)))
	bh = *D(p.Add(a, u(dL)))
	X = base.F64_add(aw, bh)
	cF = base.F64_sub(X, bh)
	bi = base.F64_add(base.F64_sub(aw, cF), base.F64_sub(bh, base.F64_sub(X, cF)))
	cG = *D(p.Add(a, u(dM)))
	ax = base.F64_sub(bi, cG)
	bj = base.F64_add(X, ax)
	*D(p.Add(a, base.MemoryEA(m, v(u(aM)), 24, 8))) = bj
	cH = base.F64_sub(bi, ax)
	*D(p.Add(a, v(u(aM))+8)) = base.F64_add(base.F64_sub(cH, cG), base.F64_sub(bi, base.F64_add(ax, cH)))
	cI = base.F64_sub(bj, X)
	*D(p.Add(a, v(u(aM))+16)) = base.F64_add(base.F64_sub(ax, cI), base.F64_sub(X, base.F64_sub(bj, cI)))
	aN = b + 240
	aO = b + 400
	ad = b + 464
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	F = base.F64_gt(base.F64_abs(cJ), base.F64_abs(cK))
	if F != 0 {
		goto N
	}
	dN = 2
O:
	if F != 0 {
		goto P
	}
	dO = 1
Q:
	if F != 0 {
		goto R
	}
	bk = cJ
S:
	dP = 3
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(aN+F<<(uint(dP)%32))), 0, 8)))
	dQ = F ^ 1
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(aO+dQ<<(uint(dP)%32))), 0, 8)))
	bD = base.F64_gt(base.F64_abs(cM), base.F64_abs(cL))
	if bD != 0 {
		goto T
	}
	bl = cM
U:
	cN = base.F64_add(bk, bl)
	cO = base.F64_sub(bk, base.F64_sub(cN, bl))
	if base.F64_ne(cO, d(0)) != 0 {
		goto V
	}
	dR = 0
W:
	if bD != 0 {
		goto X
	}
	dS = dN
Y:
	if bD != 0 {
		goto Z
	}
	dT = F
aa:
	y = cN
	G = dT
	H = dS
	aP = dR
g:
	if 3 < u(G) {
		goto h
	}
	if 4 <= u(H) {
		goto h
	}
	dU = 3
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(aN+G<<(uint(dU)%32))), 0, 8)))
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(aO+H<<(uint(dU)%32))), 0, 8)))
	bE = base.F64_gt(base.F64_abs(cQ), base.F64_abs(cP))
	if bE != 0 {
		goto ab
	}
	bm = cQ
ac:
	ay = base.F64_add(y, bm)
	cR = base.F64_sub(ay, y)
	dV = G + bE
	dW = H + (bE ^ 1)
	cS = base.F64_add(base.F64_sub(y, base.F64_sub(ay, cR)), base.F64_sub(bm, cR))
	if base.F64_eq(cS, d(0)) != 0 {
		y = ay
		G = dV
		H = dW
		goto g
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(ad+aP<<3)), 0, 8))) = cS
	y = ay
	G = dV
	H = dW
	aP = aP + 1
	goto g
w:
	dt = 1
	goto x
y:
	du = 2
	goto z
E:
	*D(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = ci
	dx = 1
	goto F
A:
	a9 = ce
	goto B
C:
	ba = cf
	goto D
G:
	dy = dw
	goto H
I:
	dz = du
	goto J
f:
	cn = w
	bx = C
	aK = aJ
ad:
	V = cn
	dD = bx
	by = aH + bx<<3
ae:
	bz = dD + 1
	if bz != 5 {
		goto af
	}
	cr = V
	bA = E
	h = aK
ag:
	x = cr
	bB = aI + bA<<3
	dE = bA
ah:
	bC = dE + 1
	if bC == 5 {
		goto ai
	}
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
	at = base.F64_add(x, cs)
	ct = base.F64_sub(at, x)
	cu = base.F64_add(base.F64_sub(x, base.F64_sub(at, ct)), base.F64_sub(cs, ct))
	if base.F64_eq(cu, d(0)) != 0 {
		x = at
		bB = bB + 8
		dE = bC
		goto ah
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(ab+h<<3)), 0, 8))) = cu
	cr = at
	bA = bC
	h = h + 1
	goto ag
K:
	bb = cj
	goto L
aj:
	*D(p.Add(a, base.MemoryEA(m, v(u(ab+aK<<3)), 0, 8))) = cq
	cn = as
	bx = bz
	aK = aK + 1
	goto ad
af:
	co = *D(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8)))
	as = base.F64_add(V, co)
	cp = base.F64_sub(as, V)
	cq = base.F64_add(base.F64_sub(V, base.F64_sub(as, cp)), base.F64_sub(co, cp))
	if base.F64_eq(cq, d(0)) != 0 {
		V = as
		dD = bz
		by = by + 8
		goto ae
	}
	goto aj
ai:
	if base.F64_ne(x, d(0)) != 0 {
		goto ak
	}
	if h != 0 {
		ac = h
		goto al
	}
ak:
	*D(p.Add(a, base.MemoryEA(m, v(u(ab+h<<3)), 0, 8))) = x
	ac = h + 1
al:
	goto M
am:
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 8)))
	c2 = *D(p.Add(a, v(u(b))+464))
	f = base.F64_gt(base.F64_abs(c2), base.F64_abs(c1))
	if f != 0 {
		goto an
	}
	Z = c2
ao:
	aR = f ^ 1
	dZ = 0
	if ac <= f {
		af = f
		ag = aR
		bp = Z
		bN = dZ
		goto d
	}
	if ae <= aR {
		af = f
		ag = aR
		bp = Z
		bN = dZ
		goto d
	}
	if f != 0 {
		goto ap
	}
	d0 = 2
aq:
	if f != 0 {
		goto ar
	}
	d1 = 1
as:
	if f != 0 {
		goto at
	}
	d2 = 0
au:
	c3 = *D(p.Add(a, base.MemoryEA(m, v(u(b+560+d2)), 0, 8)))
	if f != 0 {
		goto av
	}
	d3 = 8
aw:
	c4 = *D(p.Add(a, base.MemoryEA(m, v(u(b+464+d3)), 0, 8)))
	bL = base.F64_gt(base.F64_abs(c4), base.F64_abs(c3))
	if bL != 0 {
		goto ax
	}
	bn = c4
ay:
	c5 = base.F64_add(Z, bn)
	c6 = base.F64_sub(Z, base.F64_sub(c5, bn))
	if base.F64_eq(c6, d(0)) != 0 {
		d4 = 0
		goto az
	}
	*D(p.Add(a, v(u(b))+240)) = c6
	d4 = 1
az:
	if bL != 0 {
		goto aA
	}
	d5 = d0
aB:
	if bL != 0 {
		goto aC
	}
	d6 = f
aD:
	K = d6
	L = d5
	A = c5
	aS = d4
i:
	if ac <= K {
		goto j
	}
	if ae <= L {
		goto j
	}
	d7 = 3
	c7 = *D(p.Add(a, base.MemoryEA(m, v(u(b+560+K<<(uint(d7)%32))), 0, 8)))
	c8 = *D(p.Add(a, base.MemoryEA(m, v(u(b+464+L<<(uint(d7)%32))), 0, 8)))
	bM = base.F64_gt(base.F64_abs(c8), base.F64_abs(c7))
	if bM != 0 {
		goto aE
	}
	bo = c8
aF:
	aB = base.F64_add(A, bo)
	c9 = base.F64_sub(aB, A)
	d8 = K + bM
	d9 = L + (bM ^ 1)
	da = base.F64_add(base.F64_sub(A, base.F64_sub(aB, c9)), base.F64_sub(bo, c9))
	if base.F64_eq(da, d(0)) != 0 {
		K = d8
		L = d9
		A = aB
		goto i
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b+240+aS<<3)), 0, 8))) = da
	K = d8
	L = d9
	A = aB
	aS = aS + 1
	goto i
N:
	dN = 1
	goto O
P:
	dO = 2
	goto Q
V:
	*D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = cO
	dR = 1
	goto W
R:
	bk = cK
	goto S
T:
	bl = cL
	goto U
X:
	dS = dQ
	goto Y
Z:
	dT = dO
	goto aa
h:
	cT = y
	bF = G
	aQ = aP
aG:
	Y = cT
	dX = bF
	bG = aN + bF<<3
aH:
	bH = dX + 1
	if bH != 5 {
		goto aI
	}
	cX = Y
	bI = H
	k = aQ
aJ:
	z = cX
	bJ = aO + bI<<3
	dY = bI
aK:
	bK = dY + 1
	if bK == 5 {
		goto aL
	}
	cY = *D(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8)))
	aA = base.F64_add(z, cY)
	cZ = base.F64_sub(aA, z)
	c0 = base.F64_add(base.F64_sub(z, base.F64_sub(aA, cZ)), base.F64_sub(cY, cZ))
	if base.F64_eq(c0, d(0)) != 0 {
		z = aA
		bJ = bJ + 8
		dY = bK
		goto aK
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(ad+k<<3)), 0, 8))) = c0
	cX = aA
	bI = bK
	k = k + 1
	goto aJ
ab:
	bm = cP
	goto ac
aM:
	*D(p.Add(a, base.MemoryEA(m, v(u(ad+aQ<<3)), 0, 8))) = cW
	cT = az
	bF = bH
	aQ = aQ + 1
	goto aG
aI:
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	az = base.F64_add(Y, cU)
	cV = base.F64_sub(az, Y)
	cW = base.F64_add(base.F64_sub(Y, base.F64_sub(az, cV)), base.F64_sub(cU, cV))
	if base.F64_eq(cW, d(0)) != 0 {
		Y = az
		dX = bH
		bG = bG + 8
		goto aH
	}
	goto aM
aL:
	if base.F64_ne(z, d(0)) != 0 {
		goto aN
	}
	if k != 0 {
		ae = k
		goto aO
	}
aN:
	*D(p.Add(a, base.MemoryEA(m, v(u(ad+k<<3)), 0, 8))) = z
	ae = k + 1
aO:
	goto am
an:
	Z = c1
	goto ao
d:
	if ac < af {
		goto aP
	}
	ea = ac
aQ:
	bO = af
	db = bp
	aT = bN
aR:
	eb = bO
	aa = db
	bP = b + 560 + bO<<3
aS:
	bQ = eb + 1
	if ea+1 != bQ {
		goto aT
	}
	if ae < ag {
		goto aU
	}
	ec = ae
aV:
	bR = ag
	dc = aa
	ah = aT
aW:
	bS = b + 464 + bR<<3
	ed = bR
	g = dc
aX:
	bT = ed + 1
	if ec+1 == bT {
		goto aY
	}
	dd = *D(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 8)))
	aC = base.F64_add(g, dd)
	de = base.F64_sub(aC, g)
	df = base.F64_add(base.F64_sub(g, base.F64_sub(aC, de)), base.F64_sub(dd, de))
	if base.F64_eq(df, d(0)) != 0 {
		bS = bS + 8
		ed = bT
		g = aC
		goto aX
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b+240+ah<<3)), 0, 8))) = df
	bR = bT
	dc = aC
	ah = ah + 1
	goto aW
ap:
	d0 = 1
	goto aq
ar:
	d1 = 2
	goto as
at:
	d2 = 8
	goto au
av:
	d3 = 0
	goto aw
ax:
	bn = c3
	goto ay
aA:
	d5 = aR
	goto aB
aC:
	d6 = d1
	goto aD
j:
	af = K
	ag = L
	bp = A
	bN = aS
	goto d
aE:
	bo = c7
	goto aF
aP:
	ea = af
	goto aQ
aY:
	if base.F64_ne(g, d(0)) != 0 {
		e = g
		goto a
	}
	if ah == 0 {
		e = g
		goto a
	}
	eB = *D(p.Add(a, base.MemoryEA(m, v(u(ah<<3+(b+240)+-8)), 0, 8)))
	e = eB
	goto a
aZ:
	*D(p.Add(a, base.MemoryEA(m, v(u(b+240+aT<<3)), 0, 8))) = di
	bO = bQ
	db = aD
	aT = aT + 1
	goto aR
aT:
	dg = *D(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 8)))
	aD = base.F64_add(aa, dg)
	dh = base.F64_sub(aD, aa)
	di = base.F64_add(base.F64_sub(aa, base.F64_sub(aD, dh)), base.F64_sub(dg, dh))
	if base.F64_eq(di, d(0)) != 0 {
		eb = bQ
		aa = aD
		bP = bP + 8
		goto aS
	}
	goto aZ
aU:
	ec = ag
	goto aV
s:
	ef = 1
	goto t
u:
	eg = 0
	goto v
}
func Fn43606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, c, y, aX, aY, aZ, a0, a1, X, a2, a3, Y, a4, a5, a6, a7 i
	var a8, a9, Z, ba, bb, bc, bd, be, bf, K, bg, aa, bh, ab, ac, ad i
	var bi, bj, bk, bl, ae, bm, q, bn, bo, bp, bq, br, r, bs, bt, bu i
	var bv, bw, bx, s, af, L, by, z, bz, bA, ag, bB, bC, A, n, ah i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, ai, bO, bP, bQ, t i
	var aj, ak, al, am, an, ao, ap, aq, ar, bR, N, bS, bT, as, bU, o i
	var O, bV, bW, bX, bY, bZ, b0, b1, w, b2, b3, b4, b5, b6, b7, b8 i
	var C, b9, ca, cb, cc, E, at, au, av, aw, P, ax, cd, ay, az, Q i
	var aA, aB, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aC, co, cp, x i
	var cq, cr, cs, ct, cu, l, F, cv, aD, cw, cx, cy, aE, cz, cA, cB i
	var cC, aF, cD, cE, cF, e, R, aG, cG, aH, aI, aJ, cH, cI, cJ, cK i
	var cL, cM, f, T, aK, cN, aL, aM, aN, cO, cP, cQ, g, V, aO, cR i
	var aP, aQ, aR, cS, cT, cU, cV, cW, W i
	var cX, aS, cY, cZ, c0, c1, c2, c3, c4, G, c5, c6, c7, c8, c9, da j
	var aT, aU, aV d
	_, _, _, _, _, _, _, _, _, _ = bz, bH, bS, cj, cm, co, cJ, cL, cP, cT
	aW = m.G0
	c = aW - 400
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if y != 0 {
		goto n
	}
	aX = *I(p.Add(a, v(u(l0))+152))
	if aX != 2 {
		goto o
	}
	aY = *I(p.Add(a, v(u(l0))+104))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l0))+56))
	a1 = *I(p.Add(a, v(u(l0))+84))
	aS = base.I64_extend_i32_s(aZ + a0 - a1)
p:
	if base.B2i32(aS == 0) == 0 {
		goto g
	}
q:
	W = 0
h:
	m.G0 = c + 400
	return W
g:
	a8 = Fn43607(m, l0, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*I(p.Add(a, u(c))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1 + 6696
	Z = l1 + 6664
	*I(p.Add(a, v(u(c))+12)) = Z
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, v(u(c))+8)) = l0 + 40
	ba = *I(p.Add(a, v(u(l0))+152))
	if ba != 2 {
		goto r
	}
	bb = *I(p.Add(a, v(u(l0))+104))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	bd = *I(p.Add(a, v(u(l0))+56))
	be = *I(p.Add(a, v(u(l0))+84))
	K = bc + bd - be
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 255
	*I(p.Add(a, v(u(c))+32)) = K
	*I(p.Add(a, v(u(c))+28)) = K
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1656, 1))))
	if bg != 1 {
		goto c
	}
	aa = *I(p.Add(a, v(u(l0))+36))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 11, 1))))
	if ab < 0 {
		goto t
	}
	ac = ab
u:
	if ac != 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 1))))
	if bi&1 != 0 {
		goto c
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+36)), 0, 1))))
	if bj&1 != 0 {
		goto c
	}
	bk = i(*H(p.Add(a, v(u(l0))+32)))
	if bk&48 != 32 {
		goto c
	}
	Fn45216(m, c+40, Z, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(c))+16)) = ae
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*J(p.Add(a, v(u(c))+40)) = 0
	q = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = bm
	if q == 0 {
		s = ae
		goto v
	}
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(i(-1))))
	if bn != 0 {
		goto w
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	m.T0[bp].(func(*base.Module, i))(m, q)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	Fn7929(m, q)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
w:
	r = *I(p.Add(a, v(u(c))+44))
	if r == 0 {
		goto i
	}
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(i(-1))))
	if bs != 0 {
		goto i
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 4)))
	m.T0[bu].(func(*base.Module, i))(m, r)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	Fn7929(m, r)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
i:
	bx = *I(p.Add(a, v(u(c))+16))
	s = bx
v:
	if s == 0 {
		goto j
	}
	af = 0
	L = Fn8999(m, s, 11147856, 11148816, af)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if L == 0 {
		goto x
	}
	*I(p.Add(a, v(u(c))+40)) = L
	z = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+44)) = z
	if z == 0 {
		ag = s
		goto y
	}
	bz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, z, i(4), 4))), base.Ui32(i(1))))
	bA = *I(p.Add(a, v(u(c))+16))
	ag = bA
y:
	bB = *I(p.Add(a, u(c)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 1664, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4))) = bC
	A = ag
	n = z
z:
	ah = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = ah
	bD = *I(p.Add(a, u(A)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 32, 4)))
	m.T0[bE].(func(*base.Module, i, i))(m, A, ah)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto A
	}
	if n == 0 {
		goto k
	}
	bJ = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(i(-1))))
	if bJ != 0 {
		goto k
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	m.T0[bL].(func(*base.Module, i))(m, n)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	Fn7929(m, n)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
k:
	ai = *I(p.Add(a, v(u(c))+16))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 28, 4)))
	m.T0[bP].(func(*base.Module, i, i))(m, c+40, ai)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+24))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	ak = 1024
	if u(ak) < u(aj) {
		goto B
	}
	al = ak
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 60, 4))) = al
	am = *I(p.Add(a, v(u(c))+56))
	an = 8192
	if u(an) < u(am) {
		goto D
	}
	ao = an
E:
	*I(p.Add(a, v(u(t))+56)) = ao
	aT = d(2)
	aU = *D(p.Add(a, v(u(c))+48))
	if base.F64_lt(aU, aT) != 0 {
		goto F
	}
	aV = aU
G:
	*D(p.Add(a, v(u(t))+48)) = aV
	ap = *I(p.Add(a, v(u(c))+44))
	aq = 1073741779
	if u(ap) < u(aq) {
		goto H
	}
	ar = aq
I:
	*I(p.Add(a, v(u(t))+44)) = ar
	bR = *I(p.Add(a, v(u(c))+16))
	N = *I(p.Add(a, v(u(c))+20))
	if N == 0 {
		as = t
		goto J
	}
	bS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, N, i(4), 4))), base.Ui32(i(1))))
	bT = *I(p.Add(a, v(u(c))+24))
	as = bT
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 4))) = as
	*I(p.Add(a, v(u(c))+388)) = N
	*I(p.Add(a, v(u(c))+384)) = bR
	*I(p.Add(a, v(u(c))+380)) = 10999888
	bU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = bU
	cZ = *J(p.Add(a, base.MemoryEA(m, 0, 14770644, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = cZ
	o = *I(p.Add(a, u(c)))
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 4316, 8)))
	c1 = *J(p.Add(a, k[21]))
	*J(p.Add(a, v(u(o))+v(k[22]))) = c1
	*J(p.Add(a, v(u(c))+48)) = 0
	c2 = *J(p.Add(a, k[21]))
	*J(p.Add(a, v(u(c))+56)) = c2
	*I(p.Add(a, v(u(c))+84)) = 2253
	*I(p.Add(a, v(u(c))+80)) = 513227
	*I(p.Add(a, v(u(c))+76)) = 436032
	*I(p.Add(a, v(u(c))+72)) = o
	*J(p.Add(a, v(u(c))+40)) = c0
	O = *I(p.Add(a, v(u(o))+v(k[23])))
	if O == 0 {
		goto K
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 108, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, O)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto f
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(3300), 4))), u(bX))
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 6096, 4))) = 0
	bZ = *I(p.Add(a, v(u(c))+8))
	b0 = Fn43609(m, bZ+8, c+380, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(c))+16))
	if b0 == 0 {
		goto L
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 12, 4)))
	m.T0[b3].(func(*base.Module, i))(m, w)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = 0
	b5 = 256
	*H(p.Add(a, v(u(w))+4)) = h(b5)
M:
	aC = 1
N:
	co = Fn43610(m, c+40)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+380)) = 10999888
	x = *I(p.Add(a, v(u(c))+388))
	if x == 0 {
		goto l
	}
	cq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(4), 4))), base.Ui32(i(-1))))
	if cq != 0 {
		goto l
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 8, 4)))
	m.T0[cs].(func(*base.Module, i))(m, x)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	Fn7929(m, x)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
l:
	if aC != 0 {
		goto j
	}
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = G
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = l
	*J(p.Add(a, v(u(c))+48)) = G
	F = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(c))+232)) = F
	*I(p.Add(a, v(u(c))+200)) = l
	*J(p.Add(a, v(u(c))+192)) = 4294967298
	*I(p.Add(a, v(u(c))+180)) = l
	cv = 1
	*B(p.Add(a, v(u(c))+176)) = b(cv)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+132)) = l
	*J(p.Add(a, v(u(c))+124)) = 1095216660480
	*J(p.Add(a, v(u(c))+112)) = G
	*I(p.Add(a, v(u(c))+104)) = l
	*I(p.Add(a, v(u(c))+212)) = c + 128
	*I(p.Add(a, v(u(c))+96)) = 40
	*I(p.Add(a, v(u(c))+208)) = c + 80
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(F+i(k[24]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = c5
	*H(p.Add(a, v(u(c))+120)) = h(l)
	*I(p.Add(a, v(u(c))+40)) = 11010328
	*I(p.Add(a, v(u(c))+168)) = 11010380
	*I(p.Add(a, v(u(c))+300)) = 10997528
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4512, 4)))
	*I(p.Add(a, v(u(c))+184)) = aD
	*I(p.Add(a, v(u(c))+100)) = aD
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 4528, 8)))
	*J(p.Add(a, v(u(c))+80)) = c6
	base.MemoryFill(m, c+304, i(0), i(68))
	cw = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(c))+152)) = cw
	c7 = j(*U(p.Add(a, v(u(c))+28)))
	*J(p.Add(a, v(u(c))+160)) = c7
	c8 = j(*U(p.Add(a, v(u(c))+32)))
	*J(p.Add(a, v(u(c))+144)) = c8
	cx = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+136)) = cx + 4
	cy = *I(p.Add(a, v(u(c))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 4, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 12, 4)))
	cB = m.T0[cA].(func(*base.Module, i, j) i)(m, aE, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto m
	}
	if cB != 0 {
		goto O
	}
	aF = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 16, 4))) = 0
	cD = Fn43607(m, aF, c+168)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto m
	}
	g = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = 10997528
	*I(p.Add(a, v(u(g))+128)) = 11010380
	*I(p.Add(a, u(g))) = 11010328
	V = 264
P:
	aO = g + V
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	Fn9058(m, cR)
	a = m.M
	*I(p.Add(a, u(aO))) = 0
	aP = V + 4
	if aP != 328 {
		V = aP
		goto P
	}
	*I(p.Add(a, v(u(g))+128)) = 11011844
	aQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 328, 4))) = aQ
	aR = *I(p.Add(a, v(u(g))+132))
	if aR == aQ {
		goto Q
	}
	cS = i(*B(p.Add(a, v(u(g))+136)))
	if cS != 1 {
		goto R
	}
	Fn9058(m, aR)
	a = m.M
R:
	*I(p.Add(a, v(u(g))+132)) = 0
Q:
	cT = Fn43612(m, c)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	if cD != 0 {
		goto e
	}
S:
	cV = i(*H(p.Add(a, v(u(l0))+32)))
	cW = cV | 4
	*H(p.Add(a, v(u(l0))+32)) = h(cW)
	goto q
n:
	X = 1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+-12)), 0, 4)))
	Y = y + a3
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 104, 2))))
	a5 = a4 | X
	*H(p.Add(a, v(u(Y))+104)) = h(a5)
	a6 = Fn43607(m, l0, y)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 != 0 {
		W = X
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5188, 4))) = 0
	goto g
o:
	cX = *J(p.Add(a, v(u(l0))+64))
	aS = cX
	goto p
b:
	return 0
e:
	W = 1
	goto h
r:
	bf = *I(p.Add(a, v(u(l0))+64))
	K = bf
	goto s
O:
	f = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 260, 4))) = 10997528
	*I(p.Add(a, v(u(f))+128)) = 11010380
	*I(p.Add(a, u(f))) = 11010328
	T = 264
T:
	aK = f + T
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	Fn9058(m, cN)
	a = m.M
	*I(p.Add(a, u(aK))) = 0
	aL = T + 4
	if aL != 328 {
		T = aL
		goto T
	}
	*I(p.Add(a, v(u(f))+128)) = 11011844
	aM = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 328, 4))) = aM
	aN = *I(p.Add(a, v(u(f))+132))
	if aN == aM {
		goto U
	}
	cO = i(*B(p.Add(a, v(u(f))+136)))
	if cO != 1 {
		goto V
	}
	Fn9058(m, aN)
	a = m.M
V:
	*I(p.Add(a, v(u(f))+132)) = 0
U:
	cP = Fn43612(m, c)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	goto e
c:
	cL = Fn43612(m, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	goto S
t:
	ac = bh
	goto u
j:
	goto c
a:
	cI = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cJ = Fn43612(m, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	{
		m.ExcTag = u(cI)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto b
x:
	*J(p.Add(a, v(u(c))+40)) = 0
	A = s
	n = af
	goto z
A:
	bG = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = Fn43608(m, c+40)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto a
B:
	al = aj
	goto C
D:
	ao = am
	goto E
F:
	aV = aT
	goto G
H:
	ar = ap
	goto I
W:
	*I(p.Add(a, v(u(c))+36)) = cg
	aC = 0
	goto N
f:
	cl = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = 10999888
	cm = Fn24110(m, c+384)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto a
d:
	ci = i(m.ExcTag)
	c3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = Fn43610(m, c+40)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto f
	}
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(c3)
		m.ExcPending = 1
	}
	goto f
X:
	E = *I(p.Add(a, v(u(c))+24))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	if at != -1 {
		aA = at
		goto Y
	}
	au = 0
	av = *I(p.Add(a, v(u(E))+8))
	aw = *I(p.Add(a, v(u(E))+12))
	if av == aw {
		Q = au
		goto Z
	}
	P = av
	ax = au
aa:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(P+8)), 0, 4)))
	ay = cd + ax
	az = P + 12
	if az != aw {
		P = az
		ax = ay
		goto aa
	}
	Q = ay
Z:
	*I(p.Add(a, v(u(E))+16)) = Q
	aA = Q
Y:
	*I(p.Add(a, v(u(c))+32)) = aA
	aB = *I(p.Add(a, v(u(c))+16))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 8, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, aB)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto d
	}
	goto W
L:
	b6 = *I(p.Add(a, v(u(c))+24))
	b7 = Fn52702(m, w, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto d
	}
	if b7 == 0 {
		goto X
	}
	C = *I(p.Add(a, v(u(c))+16))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 12, 4)))
	m.T0[ca].(func(*base.Module, i))(m, C)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4))) = 0
	cc = 256
	*H(p.Add(a, v(u(C))+4)) = h(cc)
	goto M
m:
	cF = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4))) = 10997528
	*I(p.Add(a, v(u(e))+128)) = 11010380
	*I(p.Add(a, u(e))) = 11010328
	R = 264
ab:
	aG = e + R
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	Fn9058(m, cG)
	a = m.M
	*I(p.Add(a, u(aG))) = 0
	aH = R + 4
	if aH != 328 {
		R = aH
		goto ab
	}
	*I(p.Add(a, v(u(e))+128)) = 11011844
	aI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 328, 4))) = aI
	aJ = *I(p.Add(a, v(u(e))+132))
	if aJ == aI {
		goto ac
	}
	cH = i(*B(p.Add(a, v(u(e))+136)))
	if cH != 1 {
		goto ad
	}
	Fn9058(m, aJ)
	a = m.M
ad:
	*I(p.Add(a, v(u(e))+132)) = 0
ac:
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto a
}
func Fn46367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bh, c, bi, bj, bk, bl, bm, bn, N, bo, ah, ai, f, aj, bp, bq i
	var br, bs, ak, z, bt, al, am, bu, bv, O, bw, an, ao, g, ap, q i
	var bx, by, bz, bA, bB, bC, P, bD, aq, ar, h, as, bE, bF, bG, bH i
	var at, A, bI, au, av, bJ, bK, Q, bL, aw, ax, k, ay, R, bM, bN i
	var bO, bP, bQ, bR, T, bS, az, aA, l, aB, bT, bU, bV, bW, aC, C i
	var bX, aD, aE, aF, D, bY, aG, aH, aI, E, bZ, aJ, aK, aL, r, aM i
	var aN, F, e, s, aO, aP, aQ, d, aR, o, n, U, t, aS, G, V i
	var W, aT, aU, X, Y, w, b0, H, b1, b2, b3, aV, b4, b5, b6, b7 i
	var aW, b8, b9, ca, aX, cb, cc, aY, cd, ce, Z, cf, cg, ch, aZ, ci i
	var cj, a0, ck, cl, a1, cm, aa, cn, co, cp, cq, cr, cs, ct, cu, cv i
	var cw, ab, a2, cx, cy, a3, cz, ac, cA, cB, cC, cD, cE, cF, cG, cH i
	var cI, ad, cJ, cK, cL, cM, cN, cO, cP, cQ, a4, cR, K, a5, cS, a6 i
	var cT, ae, cU, cV, cW, x, cX, cY, af, a7, a8, a9, cZ, c0, L, c1 i
	var ba, bb, bc, y, bd, c2 i
	var c3, c4, c5, c6, c7, c8, c9, be, da, db, dc, bf, ag, bg, dd, de j
	var df, dg, dh j
	_, _, _, _, _, _, _, _, _ = bt, bI, bX, bY, bZ, cD, cM, cV, cX
	bh = m.G0
	c = bh - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 148, 4)))
	c3 = m.T0[bj].(func(*base.Module, i) j)(m, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = c3
	Fn46368(m, c+32, c+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, u(l2)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 304, 4)))
	N = m.T0[bn].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if ah == ai {
		goto j
	}
	f = ah
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 100, 4)))
	c4 = m.T0[bq].(func(*base.Module, i) j)(m, aj+32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+80)) = c4
	Fn46368(m, c+32, c+80)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ak = f + 4
	z = *I(p.Add(a, v(u(N))+4))
	bt = base.B2i32(f == z)
	if f == z {
		goto l
	}
	al = ak
m:
	if f == z {
		goto n
	}
	am = ak
o:
	if am != ai {
		f = al
		goto k
	}
j:
	bu = *I(p.Add(a, u(l2)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 336, 4)))
	O = m.T0[bv].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if an == ao {
		goto p
	}
	g = an
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = ap + 32
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 124, 4)))
	c5 = m.T0[by].(func(*base.Module, i) j)(m, q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+80)) = c5
	Fn46368(m, c+32, c+80)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 144, 4)))
	P = m.T0[bC].(func(*base.Module, i) i)(m, q)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if aq == ar {
		goto r
	}
	h = aq
s:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 60, 4)))
	c6 = m.T0[bF].(func(*base.Module, i) j)(m, as+4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+80)) = c6
	Fn46368(m, c+32, c+80)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	at = h + 4
	A = *I(p.Add(a, v(u(P))+4))
	bI = base.B2i32(h == A)
	if h == A {
		goto t
	}
	au = at
u:
	if h == A {
		goto v
	}
	av = at
w:
	if av != ar {
		h = au
		goto s
	}
r:
	bJ = *I(p.Add(a, u(q)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 156, 4)))
	Q = m.T0[bK].(func(*base.Module, i) i)(m, q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if aw == ax {
		goto x
	}
	k = aw
y:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	R = ay + 32
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 124, 4)))
	c7 = m.T0[bN].(func(*base.Module, i) j)(m, R)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+80)) = c7
	Fn46368(m, c+32, c+80)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 144, 4)))
	T = m.T0[bR].(func(*base.Module, i) i)(m, R)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if az == aA {
		goto z
	}
	l = az
A:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 60, 4)))
	c8 = m.T0[bU].(func(*base.Module, i) j)(m, aB+4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+80)) = c8
	Fn46368(m, c+32, c+80)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aC = l + 4
	C = *I(p.Add(a, v(u(T))+4))
	bX = base.B2i32(l == C)
	if l == C {
		goto B
	}
	aD = aC
C:
	if l == C {
		goto D
	}
	aE = aC
E:
	if aE != aA {
		l = aD
		goto A
	}
z:
	aF = k + 4
	D = *I(p.Add(a, v(u(Q))+4))
	bY = base.B2i32(k == D)
	if k == D {
		goto F
	}
	aG = aF
G:
	if k == D {
		goto H
	}
	aH = aF
I:
	if aH != ax {
		k = aG
		goto y
	}
x:
	aI = g + 4
	E = *I(p.Add(a, v(u(O))+4))
	bZ = base.B2i32(g == E)
	if g == E {
		goto J
	}
	aJ = aI
K:
	if g == E {
		goto L
	}
	aK = aI
M:
	if aK != ao {
		g = aJ
		goto q
	}
p:
	aL = *I(p.Add(a, v(u(c))+36))
	r = *I(p.Add(a, v(u(c))+32))
	if aL != r {
		goto N
	}
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(aM)
	ba = r
	bb = aM
O:
	bc = 0
	y = ba
	bd = bb
P:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(bc)
	*B(p.Add(a, u(l0))) = b(bd)
	if y == 0 {
		goto Q
	}
	*I(p.Add(a, v(u(c))+36)) = y
	c2 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, y, c2-y)
	a = m.M
Q:
	m.G0 = c + 128
	return
a:
	c0 = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if L == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = L
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9018(m, L, c1-L)
	a = m.M
R:
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	return
l:
	al = f
	goto m
n:
	am = z
	goto o
t:
	au = h
	goto u
v:
	av = A
	goto w
B:
	aD = l
	goto C
D:
	aE = C
	goto E
F:
	aG = k
	goto G
H:
	aH = D
	goto I
J:
	aJ = g
	goto K
L:
	aK = E
	goto M
N:
	aN = r
	F = aL
S:
	e = aN
T:
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if c9 != -1 {
		goto U
	}
	s = F + -8
V:
	if s != e {
		goto W
	}
	d = e
e:
	aR = 1
	Fn7909(m, r, d, 62-base.I32_clz((d-r)>>3)<<(uint(aR)%32), aR)
	a = m.M
	o = *I(p.Add(a, v(u(c))+32))
	if o == d {
		U = o
		goto f
	}
	n = o + 8
X:
	if n == d {
		U = n
		goto f
	}
	da = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	db = *J(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	if da != db {
		n = n + 8
		goto X
	}
	t = n + -8
Y:
	aS = t + 16
	if aS == d {
		aU = t
		goto Z
	}
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	G = t
	V = aS
	bf = dc
aa:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	if bf == ag {
		W = G
		goto ab
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = ag
	W = G + 8
ab:
	aT = V + 8
	if aT != d {
		G = W
		V = aT
		bf = ag
		goto aa
	}
	aU = W
Z:
	X = aU + 8
ac:
	if o != X {
		goto ad
	}
	ba = o
	bb = 0
	goto O
ae:
	d = F
	goto e
U:
	aQ = e + 8
	if aQ != F {
		e = aQ
		goto T
	}
	goto ae
af:
	*J(p.Add(a, u(e))) = be
	aP = s + 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = -1
	if aO != e {
		aN = e + 8
		F = aP
		goto S
	}
	d = e + 8
	goto e
W:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	aO = s + -8
	if be == -1 {
		s = aO
		goto V
	}
	goto af
f:
	if U == d {
		X = d
		goto ac
	}
	t = U
	goto Y
ad:
	Y = o
	w = 0
ag:
	b0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(b0)
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+80)) = H
	base.MemoryFill(m, c+84, i(0), i(40))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = b1
	*I(p.Add(a, v(u(H))+184)) = c + 80
	*I(p.Add(a, v(u(c))+76)) = 0
	b2 = Fn46975(m, H, bg, c+76)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	if b2 != 0 {
		goto g
	}
	aV = *I(p.Add(a, v(u(c))+76))
	if aV != 0 {
		goto ah
	}
	*J(p.Add(a, u(c))) = bg
	Fn52178(m, 3508, 0, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	x = 1
c:
	cX = Fn46843(m, c+80)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	af = x
ai:
	a7 = Y + 8
	if a7 != X {
		Y = a7
		w = af
		goto ag
	}
	a8 = 0
	a9 = af
aj:
	cZ = *I(p.Add(a, v(u(c))+32))
	bc = a8
	y = cZ
	bd = a9
	goto P
g:
	x = 1
	goto c
ak:
	cO = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < cO {
		goto al
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	Fn9058(m, cP)
	a = m.M
al:
	cQ = 1
	*B(p.Add(a, u(l3))) = b(cQ)
	a4 = 0
	cR = *I(p.Add(a, v(u(c))+60))
	K = i(*S(p.Add(a, v(u(c))+67)))
	if K < a4 {
		goto am
	}
	a5 = K
an:
	switch a5 {
	case 0:
		ae = a4
		goto h
	case 1:
		goto ao
	default:
	}
	ae = 1
h:
	if -1 < K {
		goto ap
	}
	cU = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, cU)
	a = m.M
ap:
	cV = Fn46843(m, c+80)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if ae == 0 {
		af = w
		goto ai
	}
	a8 = 1
	a9 = w
	goto aj
b:
	cL = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cM = Fn46843(m, c+80)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
ah:
	*I(p.Add(a, v(u(c))+72)) = 0
	*I(p.Add(a, v(u(c))+68)) = 5
	b5 = Fn46338(m, l1, aV, c+72)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if b5 != 0 {
		goto g
	}
	b7 = *I(p.Add(a, v(u(c))+72))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 136, 4)))
	if aW == 0 {
		goto i
	}
	b8 = *I(p.Add(a, v(u(c))+76))
	b9 = m.T0[aW].(func(*base.Module, i, i) i)(m, b8, c+68)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if b9 == 0 {
		goto i
	}
	aX = *I(p.Add(a, v(u(c))+76))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb+-48)), 0, 4)))
	aY = aX + cc
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 20, 4)))
	Z = m.T0[ce].(func(*base.Module, i) i)(m, aY)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 11, 1))))
	if ch < 0 {
		goto aq
	}
	aZ = Z
ar:
	*I(p.Add(a, v(u(c))+16)) = aZ
	Fn52178(m, 3831, 0, c+16)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	x = 1
	goto c
i:
	cj = *I(p.Add(a, v(u(c))+68))
	if cj == 5 {
		x = w
		goto c
	}
	a0 = *I(p.Add(a, v(u(c))+76))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 60, 4)))
	a1 = m.T0[cl].(func(*base.Module, i) i)(m, a0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	aa = Fn11138(m, c+56, 263085)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 40, 4)))
	cq = m.T0[cp].(func(*base.Module, i, i) i)(m, a1, aa)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto as
	}
	cv = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < cv {
		goto at
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, cw)
	a = m.M
at:
	if cq == 0 {
		x = w
		goto c
	}
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = ab
	*J(p.Add(a, v(u(c))+56)) = 0
	a2 = *I(p.Add(a, v(u(c))+76))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 60, 4)))
	a3 = m.T0[cy].(func(*base.Module, i) i)(m, a2)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		ad = ab
		goto d
	}
	ac = Fn11138(m, c+44, 263085)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		ad = ab
		goto d
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 52, 4)))
	cD = m.T0[cC].(func(*base.Module, i, i, i) i)(m, a3, ac, c+56)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto au
	}
	goto ak
aq:
	aZ = cg
	goto ar
as:
	cs = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < ct {
		goto av
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, cu)
	a = m.M
av:
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto b
d:
	cJ = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(ad) {
		goto aw
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	Fn9058(m, cK)
	a = m.M
aw:
	{
		m.ExcTag = u(cJ)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto b
au:
	cF = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < cG {
		goto ax
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	Fn9058(m, cH)
	a = m.M
ax:
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	ad = cI
	goto d
ao:
	cS = *I(p.Add(a, v(u(c))+56))
	if K < 0 {
		goto ay
	}
	a6 = c + 56
az:
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))))
	ae = base.B2i32(cT&223 != 78)
	goto h
am:
	a5 = cR
	goto an
ay:
	a6 = cS
	goto az
}
func Fn49288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, c, b, K, L, N, O, P, Q, R, T, U, V, W, X, Y i
	var Z, d, aa, ab, e, ac, o, ad, q, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, f, cm, r i
	var cn, s, co, cp, cq, cr, cs, ct, cu, g, cv, t, cw, w, cx, cy i
	var cz, cA, cB, cC, cD, h, cE, x, cF, y, cG, cH, cI, cJ, cK, cL i
	var cM, k, cN, z, cO, A, cP, cQ, cR, cS, cT, cU, cV, l, cW, C i
	var cX, D, cY, cZ, c0, c1, c2, c3, c4, n, c5, E, c6, F, c7, c8 i
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do i
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, G, dz, dA, dB, dC, dD i
	var dE, dF, dG, dH, dI, dJ, dK, dL i
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 j
	_, _, _, _, _, _, _, _, _, _, _ = ac, cm, cv, cE, cN, cW, c5, dx, dB, dI, dK
	H = m.G0
	c = H - 176
	m.G0 = c
	b = Fn23158(m, c+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = Fn9639(m, b+8, 1548018, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 60, 4)))
	dM = m.T0[P].(func(*base.Module, i) j)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn8127(m, L, dM)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9639(m, R, 1536637, 3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9639(m, U, 1544644, 8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 68, 4)))
	d = m.T0[Z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ac = base.B2i32(e < 0)
	if e < 0 {
		goto c
	}
	o = d
d:
	ad = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto e
	}
	q = e
f:
	ae = Fn9639(m, W, o, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9639(m, ae, 1536772, 2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9639(m, ag, 1546178, 18)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	al = Fn8117(m, ai, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9639(m, al, 1536772, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9639(m, an, 1541945, 26)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 122, 1))))
	as = Fn8113(m, ap, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9639(m, as, 1536772, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9639(m, au, 1538027, 16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l0))+40))
	az = Fn8117(m, aw, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9639(m, az, 1536772, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9639(m, aB, 1541613, 24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 125, 1))))
	aG = Fn8113(m, aD, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9639(m, aG, 1026634, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9639(m, aI, 1540826, 17)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+44))
	aN = Fn8117(m, aK, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn9639(m, aN, 1536772, 2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn9639(m, aP, 1545672, 12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	dN = *J(p.Add(a, v(u(l0))+48))
	aT = Fn8127(m, aR, dN)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn9639(m, aT, 1536772, 2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn9639(m, aV, 1546591, 11)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	dO = *J(p.Add(a, v(u(l0))+56))
	aZ = Fn8127(m, aX, dO)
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
	a3 = Fn9639(m, a1, 1546615, 16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	dP = *J(p.Add(a, v(u(l0))+64))
	a5 = Fn8127(m, a3, dP)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn9639(m, a5, 1536772, 2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn9639(m, a7, 1539170, 14)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	dQ = *J(p.Add(a, v(u(l0))+72))
	bb = Fn8127(m, a9, dQ)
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
	bf = Fn9639(m, bd, 1543350, 18)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(l0))+80))
	bi = Fn8119(m, bf, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn9639(m, bi, 1536772, 2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9639(m, bk, 1541798, 26)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = i(*B(p.Add(a, v(u(l0))+121)))
	bp = Fn8113(m, bm, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn9639(m, bp, 1536772, 2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn9639(m, br, 1537962, 14)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dR = *J(p.Add(a, v(u(l0))+88))
	bv = Fn8125(m, bt, dR)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn9639(m, bv, 1536772, 2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn9639(m, bx, 1541590, 22)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = i(*B(p.Add(a, v(u(l0))+120)))
	bC = Fn8113(m, bz, bB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn9639(m, bC, 1536772, 2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn9639(m, bE, 1538044, 10)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dS = *J(p.Add(a, v(u(l0))+96))
	bI = Fn8125(m, bG, dS)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn9639(m, bI, 1536772, 2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn9639(m, bK, 1541638, 18)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = i(*B(p.Add(a, v(u(l0))+123)))
	bP = Fn8113(m, bM, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = Fn9639(m, bP, 1536772, 2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn9639(m, bR, 1538877, 8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dT = *J(p.Add(a, v(u(l0))+104))
	bV = Fn8125(m, bT, dT)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn9639(m, bV, 1536772, 2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn9639(m, bX, 1541657, 16)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = i(*B(p.Add(a, v(u(l0))+124)))
	b2 = Fn8113(m, bZ, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn9639(m, b2, 1536772, 2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn9639(m, b4, 1546523, 17)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dU = *J(p.Add(a, v(u(l0))+112))
	b8 = Fn8125(m, b6, dU)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn9639(m, b8, 1536772, 2)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn9639(m, ca, 1541988, 25)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 1))))
	cf = Fn8113(m, cc, ce)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn9639(m, cf, 1536772, 2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn9639(m, ch, 1544407, 13)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 139, 1))))
	cm = base.B2i32(f < 0)
	if f < 0 {
		goto g
	}
	r = l0 + 128
h:
	cn = *I(p.Add(a, v(u(l0))+132))
	if f < 0 {
		goto i
	}
	s = f
j:
	co = Fn9639(m, cj, r, s)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn9639(m, co, 1536772, 2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn9639(m, cq, 1540786, 14)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 151, 1))))
	cv = base.B2i32(g < 0)
	if g < 0 {
		goto k
	}
	t = l0 + 140
l:
	cw = *I(p.Add(a, v(u(l0))+144))
	if g < 0 {
		goto m
	}
	w = g
n:
	cx = Fn9639(m, cs, t, w)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn9639(m, cx, 1536772, 2)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn9639(m, cz, 1548362, 19)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 163, 1))))
	cE = base.B2i32(h < 0)
	if h < 0 {
		goto o
	}
	x = l0 + 152
p:
	cF = *I(p.Add(a, v(u(l0))+156))
	if h < 0 {
		goto q
	}
	y = h
r:
	cG = Fn9639(m, cB, x, y)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn9639(m, cG, 1536772, 2)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn9639(m, cI, 1539690, 16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 175, 1))))
	cN = base.B2i32(k < 0)
	if k < 0 {
		goto s
	}
	z = l0 + 164
t:
	cO = *I(p.Add(a, v(u(l0))+168))
	if k < 0 {
		goto u
	}
	A = k
v:
	cP = Fn9639(m, cK, z, A)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn9639(m, cP, 1536772, 2)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn9639(m, cR, 1537282, 16)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 187, 1))))
	cW = base.B2i32(l < 0)
	if l < 0 {
		goto w
	}
	C = l0 + 176
x:
	cX = *I(p.Add(a, v(u(l0))+180))
	if l < 0 {
		goto y
	}
	D = l
z:
	cY = Fn9639(m, cT, C, D)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn9639(m, cY, 1536772, 2)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn9639(m, c0, 1537651, 11)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 199, 1))))
	c5 = base.B2i32(n < 0)
	if n < 0 {
		goto A
	}
	E = l0 + 188
B:
	c6 = *I(p.Add(a, v(u(l0))+192))
	if n < 0 {
		goto C
	}
	F = n
D:
	c7 = Fn9639(m, c2, E, F)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = Fn9639(m, c7, 1536772, 2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = Fn9639(m, c9, 1548009, 19)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	dd = Fn8127(m, db, dV)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = Fn9639(m, dd, 1536637, 3)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = Fn9639(m, df, 1546232, 23)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	dj = Fn8127(m, dh, dW)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn9639(m, dj, 1536772, 2)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = Fn9639(m, dl, 1546280, 27)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	dp = Fn8127(m, dn, dX)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = Fn9639(m, dp, 1536772, 2)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = Fn9639(m, dr, 1546308, 23)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	dv = Fn8127(m, dt, dY)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = Fn9639(m, dv, 747384, 3)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	G = 12
	Fn23159(m, c+G, b+G, c+175)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dD = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < dD {
		goto E
	}
	dE = *I(p.Add(a, u(l1)))
	Fn9058(m, dE)
	a = m.M
E:
	d0 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, u(l1))) = d0
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = dF
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	dG = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < dG {
		goto F
	}
	dH = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, dH)
	a = m.M
F:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	dI = Fn8423(m, b+16)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	dK = Fn8075(m, b+64)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	m.G0 = c + 176
	return
a:
	dA = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dB = Fn23160(m, b)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	{
		m.ExcTag = u(dA)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
b:
	return
c:
	o = ab
	goto d
e:
	q = ad
	goto f
g:
	r = cl
	goto h
i:
	s = cn
	goto j
k:
	t = cu
	goto l
m:
	w = cw
	goto n
o:
	x = cD
	goto p
q:
	y = cF
	goto r
s:
	z = cM
	goto t
u:
	A = cO
	goto v
w:
	C = cV
	goto x
y:
	D = cX
	goto z
A:
	E = c4
	goto B
C:
	F = c6
	goto D
}
func Fn53106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var ar, bE, c, L, bF, as, bG, bH, bI, at, N, bJ, A, bK, bL, au i
	var bM, n, bN, av, bO, aw, ax, g, bP, ay, O, bQ, bR, bS, bT, az i
	var P, Q, aA, aB, aC, R, bU, bV, T, V, W, aD, X, aE, bW, aF i
	var aG, Y, bX, bY, Z, aa, f, ab, bZ, ac, b0, b1, b2, aH, b3, b4 i
	var ad, o, b5, r, b6, b7, aI, b8, aJ, b9, aK, ca, C, ae, cb, cc i
	var aL, aM, cd, ce, aN, aO, cf, D, af, cg, ch, aP, E, ag, aQ, ci i
	var t, aR, cj, ck, aS, cl, w, aT, aU, cm, cn, co, aV, aW, q, cp i
	var aX, ah, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, ai i
	var aY, cD, aZ, cE, cF, cG, a0, a1, cH, cI, cJ, cK, cL, a2, cM, a3 i
	var cN, cO, a4, cP, cQ, cR, cS, e, aj, a5, a6, F, a7, ak, cT, a8 i
	var cU, cV, cW, cX, a9, ba, cY, cZ, c0, c1, c2, bb, G, al, bc, bd i
	var am, c3, c4, an, ao, be, c5, c6, c7, bf, s, c8, c9, bg, da, db i
	var bh, bi, dc, ap, bj, dd, bk, de, df, bl, d, bm, dg, dh, aq, bn i
	var di, dj, dk, dl, dm, bo, dn, bp, bq, x, y, br, bs, do, dp, dq i
	var dr, ds, bt, bu, dt, du, dv, dw, dx, dy, bv, dz, dA, z, dB, bw i
	var bx, K, dC, dD, dE, dF, by, dG, dH, dI, bz, bA, dJ, dK, dL, dM i
	var dN, l, bB, dO, dP i
	var dQ, bC, dR, dS, bD, dT, dU j
	_, _, _ = bG, dw, dM
	ar = 0
	bE = m.G0
	c = bE - 6736
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 4))) = ar
	*I(p.Add(a, v(u(c))+580)) = ar
	if l8 != 0 {
		goto s
	}
	L = l2
t:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 4)))
	as = i(u(bF)>>1) & 15
	if as != 0 {
		goto u
	}
	dQ = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+568)) = dQ
v:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 400, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	bL = *I(p.Add(a, u(A)))
	au = 2
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(bK+bL<<(uint(au)%32)+bM<<(uint(au)%32))), 0, 4)))
	if l4 == 0 {
		goto h
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	if 3072 <= u(bN) {
		goto h
	}
	f = c + 3664
	ab = c + 592
i:
	bZ = *I(p.Add(a, v(u(l1))+28))
	if bZ == 0 {
		goto w
	}
	ac = 0
x:
	b0 = *I(p.Add(a, v(u(l2))+400))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 8, 4)))
	b2 = *I(p.Add(a, v(u(l1))+24))
	aH = 2
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+ac<<(uint(aH)%32))), 0, 4)))
	b4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(b3)), 12, 2))))
	ad = b4 & 1023
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b1+ad<<(uint(aH)%32))), 0, 4)))
	if l9 == 0 {
		goto j
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 100, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 64, 4)))
	aI = b7 + ad*24
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 1))))
	if b8&64 == 0 {
		goto y
	}
	aJ = -1
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	aK = b9 & 1023
	if aK == 0 {
		E = aJ
		goto d
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	C = ca
	ae = 0
z:
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 2))))
	if cb&4095 != 0 {
		goto k
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if cc != aI {
		goto k
	}
	ag = ae
l:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 24, 4)))
	if aQ == 0 {
		goto j
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 28, 4)))
	t = ci
	aR = aQ
A:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+41)), 0, 1))))
	if cj&32 != 0 {
		goto B
	}
	ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if ck == ag {
		goto C
	}
B:
	aS = aR + -1
	if aS != 0 {
		t = t + 96
		aR = aS
		goto A
	}
j:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = cl + ad*20
D:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = aT
	aU = *I(p.Add(a, u(w)))
	cm = i(*B(p.Add(a, v(u(w))+4)))
	if cm != 1 {
		ai = aT
		aY = aU
		goto E
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if cn != 0 {
		goto F
	}
	co = 0
	aV = *I(p.Add(a, k[25]))
	if aV != 0 {
		goto G
	}
	aW = 64
H:
	q = Fn59055(m, co, aW, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if q == 0 {
		goto I
	}
	aX = q + 16
	bD = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = bD
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = bD
	ah = q + 24
	cq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = cq
	*I(p.Add(a, u(aX))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4))) = q
	cr = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4)))))
	cs = cr + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ah, i(0), 4))), u(cs))
I:
	*I(p.Add(a, u(l3))) = q
F:
	ct = Fn52798(m, l5)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 100, 4)))
	cy = *I(p.Add(a, v(u(w))+8))
	cz = *I(p.Add(a, u(l3)))
	cA = Fn56659(m, cw, cx, c+588, 0, aU, c+568, cy, cz)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *I(p.Add(a, v(u(c))+588))
	ai = cC
	aY = cA
E:
	if ai != -1 {
		goto J
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	aZ = f + cD
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 1))))
	cG = cE | cF
	*B(p.Add(a, u(aZ))) = b(cG)
	a0 = *I(p.Add(a, v(u(o))+20))
	if a0 == 0 {
		goto f
	}
	a1 = *I(p.Add(a, v(u(o))+16))
	cH = *I(p.Add(a, v(u(l2))+400))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 52, 4)))
	base.MemoryCopy(m, f+a1, cI+a1, a0)
f:
	a4 = ac + 1
	cP = *I(p.Add(a, v(u(l1))+28))
	if u(a4) < u(cP) {
		ac = a4
		goto x
	}
w:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	cR = i(*H(p.Add(a, v(u(l0))+2)))
	cS = *I(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(c))+560)) = 0
	*I(p.Add(a, v(u(c))+556)) = 1023
	*I(p.Add(a, v(u(c))+552)) = c + 32
	e = c + 552
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	a5 = 7
	a6 = aj + a5
	F = i(-2) << (uint(a6&a5) % 32)
	a7 = *I(p.Add(a, u(e)))
	if aj != 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = a7
L:
	*I(p.Add(a, v(u(e))+8)) = 0
	*B(p.Add(a, v(u(e))+11)) = b(F)
g:
	cT = *I(p.Add(a, v(u(c))+556))
	a8 = i(u(cT+31)>>3) & 536870908
	if a8 == 0 {
		goto M
	}
	cU = *I(p.Add(a, v(u(c))+552))
	base.MemoryFill(m, cU, i(0), a8)
M:
	cV = *I(p.Add(a, v(u(c))+552))
	cW = i(*H(p.Add(a, v(u(l1))+12)))
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+14)), 0, 1))))
	a9 = cW | cX<<16
	ba = cV + i(u(a9&1016)>>3)
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	cZ = i(j(cY) | j(i(1)<<(uint(a9&7)%32)))
	*B(p.Add(a, u(ba))) = b(cZ)
	*I(p.Add(a, v(u(c))+28)) = 0
	if l6 != 0 {
		ap = l6
		goto N
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	if c0 != 5 {
		goto O
	}
	c1 = *I(p.Add(a, v(u(n))+20))
	if c1 == 9 {
		G = 255
		goto P
	}
	c2 = i(*B(p.Add(a, v(u(l2))+48)))
	if c2&32 != 0 {
		goto Q
	}
	bb = 768
R:
	G = bb
P:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 40, 4)))
	bd = (G + 7) & 8184
	dT = j(*U(p.Add(a, v(u(al))+28)))
	if v(base.I64_extend_i32_u(bc)+base.I64_extend_i32_u(bd)) <= v(dT) {
		an = al
		ao = bc
		goto m
	}
	am = Fn59052(m, l4, G)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	if am != 0 {
		goto S
	}
	be = 0
T:
	c5 = *I(p.Add(a, v(u(n))+16))
	c6 = *I(p.Add(a, v(u(n))+20))
	Fn58082(m, f+c5, c6, be, G)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
O:
	bf = 0
	s = *I(p.Add(a, v(u(l2))+400))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	c9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 23, 1))))
	if c9 < bf {
		goto U
	}
	bg = s + 12
V:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	db = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 35, 1))))
	if db < 0 {
		goto W
	}
	bh = s + 24
X:
	bi = Fn14825(m, c+28, l5, bg, bh)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	if bi == 0 {
		l = bf
		goto c
	}
	ap = bi
N:
	bj = 0
	dd = *I(p.Add(a, v(u(l1))+4))
	bk = dd << 17 >> 31
	de = Fn14827(m, l5, ap, c+552, f, bj, bk&(c+580), bk&(c+584))
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	if de != 0 {
		l = bj
		goto c
	}
	bl = 20
	d = cQ + cR*bl + cS*bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	if bm == 0 {
		goto n
	}
	dg = *I(p.Add(a, v(u(n))+28))
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+dg)), 0, 1))))
	if bm&dh == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = -1
	aq = 0
	*I(p.Add(a, u(d))) = aq
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(d))+12)) = bn | 8192
	*B(p.Add(a, v(u(d))+4)) = b(aq)
	di = i(*B(p.Add(a, v(u(l1))+5)))
	if di&64 == aq {
		l = d
		goto c
	}
	*I(p.Add(a, v(u(d))+12)) = bn | 24576
	l = d
c:
	bB = *I(p.Add(a, v(u(c))+28))
	if bB == 0 {
		goto Y
	}
	Fn23913(m, bB)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto Z
	}
Y:
	m.G0 = c + 6736
	return l
u:
	*I(p.Add(a, v(u(c))+568)) = i(512) << (uint(as) % 32) & 130048
	bG = 0
	bH = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	at = (bH | bI<<16) & 131071
	if at != 0 {
		goto aa
	}
	N = 147456
ab:
	*H(p.Add(a, v(u(c))+572)) = h(N)
	bJ = i(u(N) >> 16)
	*B(p.Add(a, v(u(c))+574)) = b(bJ)
	goto v
s:
	L = l8
	goto t
aa:
	N = at | 131072
	goto ab
h:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if av != 0 {
		az = A
		P = av
		goto ac
	}
	bO = 0
	aw = *I(p.Add(a, k[25]))
	if aw != 0 {
		goto ad
	}
	ax = 64
ae:
	g = Fn59055(m, bO, ax, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if g == 0 {
		goto af
	}
	ay = g + 16
	bC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = bC
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bC
	O = g + 24
	bQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = bQ
	*I(p.Add(a, u(ay))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = g
	bR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4)))))
	bS = bR + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), u(bS))
af:
	*I(p.Add(a, u(l3))) = g
	bT = *I(p.Add(a, v(u(l2))+400))
	az = bT
	P = g
ac:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 48, 4)))
	aC = (aB + 7) & -8
	dR = j(*U(p.Add(a, v(u(Q))+28)))
	if v(base.I64_extend_i32_u(aA)+base.I64_extend_i32_u(aC)) <= v(dR) {
		T = Q
		V = aA
		goto o
	}
	R = Fn59052(m, P, aB)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if R != 0 {
		goto ag
	}
	W = 0
ah:
	aD = *I(p.Add(a, u(l3)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	bW = *I(p.Add(a, v(u(l2))+400))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 48, 4)))
	aG = (aF + 7) & -8
	dS = j(*U(p.Add(a, v(u(X))+28)))
	if v(base.I64_extend_i32_u(aE)+base.I64_extend_i32_u(aG)) <= v(dS) {
		Z = X
		aa = aE
		goto p
	}
	Y = Fn59052(m, aD, aF)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if Y != 0 {
		goto ai
	}
	f = W
	ab = 0
	goto i
ad:
	ax = aw
	goto ae
a:
	return 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4))) = V + aC
	W = T + V
	goto ah
ag:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	T = R
	V = bV
	goto o
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4))) = aa + aG
	f = W
	ab = Z + aa
	goto i
ai:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	Z = Y
	aa = bY
	goto p
C:
	w = t + 28
	goto D
aj:
	ag = af
	goto l
d:
	ag = E
	goto l
y:
	aM = -1
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 47, 1))))
	if ce&4 != 0 {
		goto ak
	}
	aN = 10
al:
	aO = i(u(cd)>>(uint(aN)%32)) & 1023
	if aO == 0 {
		E = aM
		goto d
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	D = cf
	af = 0
am:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if aI != cg {
		goto an
	}
	ch = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 2))))
	if ch&4095 == 0 {
		goto aj
	}
an:
	aP = af + 1
	if aO != aP {
		D = D + 12
		af = aP
		goto am
	}
	E = aM
	goto d
k:
	aL = ae + 1
	if aK != aL {
		C = C + 12
		ae = aL
		goto z
	}
	E = aJ
	goto d
ak:
	aN = 20
	goto al
G:
	aW = aV
	goto H
J:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cK = *I(p.Add(a, v(u(l2))+100))
	Fn58338(m, f+cJ, o, cK, aY, ai)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	if a2 == 0 {
		goto f
	}
	cM = *I(p.Add(a, v(u(o))+28))
	a3 = f + cM
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	cO = cN & (a2 ^ -1)
	*B(p.Add(a, u(a3))) = b(cO)
	goto f
K:
	ak = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = a7 + i(u(aj+31)>>(uint(ak)%32))&536870908 + -4
	switch i(u(a6)>>(uint(ak)%32)) & ak {
	default:
		goto L
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
	}
	*I(p.Add(a, v(u(e))+8)) = -16777216
	*B(p.Add(a, v(u(e))+10)) = b(F)
	goto g
ap:
	*I(p.Add(a, v(u(e))+8)) = -256
	*B(p.Add(a, v(u(e))+9)) = b(F)
	goto g
ao:
	*I(p.Add(a, v(u(e))+8)) = -1
	*B(p.Add(a, v(u(e))+8)) = b(F)
	goto g
aq:
	*I(p.Add(a, u(d))) = dJ
	l = d
	goto c
b:
	dL = i(m.ExcTag)
	dU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dM = Fn14826(m, c+28)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	{
		m.ExcTag = u(dL)
		m.ExcVals[0] = v(dU)
		m.ExcPending = 1
	}
	goto a
Q:
	bb = 3073
	goto R
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 4))) = ao + bd
	be = an + ao
	goto T
S:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 40, 4)))
	an = am
	ao = c4
	goto m
U:
	bg = c8
	goto V
W:
	bh = da
	goto X
n:
	dj = i(*B(p.Add(a, v(u(l1))+5)))
	if dj&64 == 0 {
		goto ar
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	dl = i(*H(p.Add(a, v(u(l1))+12)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dk+dl&1023<<2)), 0, 4)))
	bo = *I(p.Add(a, v(u(c))+584))
	if bo != 0 {
		goto as
	}
	dn = 6
	*B(p.Add(a, v(u(c))+20)) = b(dn)
	*I(p.Add(a, u(c))) = 0
at:
	do = *I(p.Add(a, v(u(l2))+48))
	dp = Fn52898(m, c, 0, dm, d, do&1, l4)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	if dp != 0 {
		goto au
	}
	Fn58989(m, 0, 518332, 24012)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*I(p.Add(a, v(u(d))+12)) = bv | 8192
	dz = i(*H(p.Add(a, v(u(l1))+12)))
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+14)), 0, 1))))
	z = i(u(dz|dA<<16)>>11) & 4095
	if l7 == 0 {
		K = z
		goto r
	}
	if z == 0 {
		K = z
		goto r
	}
	dB = i(*H(p.Add(a, base.MemoryEA(m, v(u(l7)), 8, 2))))
	bw = dB & 4095
	if u(bw+-1) < u(z) {
		goto av
	}
	bx = bw
aw:
	K = bx
r:
	if K == 0 {
		goto ax
	}
	dC = *I(p.Add(a, v(u(l1))+4))
	dD = i(*B(p.Add(a, v(u(l1))+11)))
	dE = *I(p.Add(a, v(u(d))+8))
	dF = *I(p.Add(a, u(d)))
	by = Fn54296(m, dC, dD&31, K, dE, dF)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+8)) = by
	dH = 0
	*B(p.Add(a, v(u(d))+4)) = b(dH)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = by
ax:
	if l4 == 0 {
		l = d
		goto c
	}
	dI = i(*B(p.Add(a, v(u(d))+13)))
	if dI&64 != 0 {
		l = d
		goto c
	}
	bz = *I(p.Add(a, v(u(d))+8))
	if bz == -1 {
		l = d
		goto c
	}
	bA = *I(p.Add(a, u(d)))
	if bA == 0 {
		l = d
		goto c
	}
	dJ = Fn59051(m, l4, bA, bz)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	goto aq
ar:
	bu = 1
	dt = *I(p.Add(a, v(u(n))+16))
	du = *I(p.Add(a, v(u(n))+20))
	dv = *I(p.Add(a, v(u(l2))+48))
	dw = Fn58084(m, d, ab, bu, f+dt, du, dv&bu)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bv = dy
	goto q
as:
	bp = *I(p.Add(a, v(u(c))+580))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	x = bp + 1
	y = bo + -1
	switch bq {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	case 3:
		goto aB
	default:
	}
	Fn28795(m, c, bq, x, y)
	a = m.M
e:
	goto at
aB:
	bs = 1
	Fn28798(m, c, bs, x, y, bs)
	a = m.M
	goto e
aA:
	Fn28798(m, c, 1, x, y, 0)
	a = m.M
	goto e
az:
	Fn28798(m, c, 0, x, y, 1)
	a = m.M
	goto e
ay:
	br = 0
	Fn28798(m, c, br, x, y, br)
	a = m.M
	goto e
au:
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bt = ds | 16384
	*I(p.Add(a, v(u(d))+12)) = bt
	bv = bt
	goto q
av:
	bx = z
	goto aw
Z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, bT, b, ay, az, c, o, bU, aa, aA, aB, aC, bV, bW, E, e i
	var bX, d, aD, aE, x, aF, aG, y, aH, aI, aJ, aK, q, ab, F, G i
	var K, L, N, bY, bZ, b0, b1, ac, ad, aL, aM, aN, h, aO, r, b2 i
	var aP, b3, b4, aQ, aR, aS, aT, aU, b5, z, O, b6, s, P, Q, R i
	var T, W, b7, b8, b9, ca, cb, cc, cd, ce, cf, ae, af, aV, cg, ch i
	var ci, cj, A, ck, aW, cl, cm, ag, aX, ah, ai, cn, co, cp, cq, X i
	var cr, aY, cs, aZ, ct, cu, cv, cw, cx, l, a0, cy, cz, a1, f, g i
	var cA, cB, cC, cD i
	var aj, n, a2, a3, a4, a5, a6, a7, a8, cE, a9, cF, cG, ak, ba, cH j
	var bb, bc, bd, al, be, cI, bf, bg, am, cJ, an, cK, cL, cM, bh, bi j
	var ao, cN, bj, bk, bl, bm, ap, cO, bn, bo, aq, bp, C, Y, t, bq j
	var br, bs, bt, bu, bv, bw, ar, cP, cQ, bx, by, as, cR, cS, bz, bA j
	var at, cT, bB, bC, bD, bE, au, cU, bF, bG, av, bH, D, Z, w, bI j
	var bJ, bK, bL, bM, bN, bO, aw, cV, bP, bQ, bR, cW, bS, cX, cY, cZ j
	var c0 j
	_, _, _, _, _, _ = bZ, b8, cc, ce, cg, cn
	ax = 0
	bT = m.G0
	b = bT - 528
	m.G0 = b
	ay = ax
	az = ax
k:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(216), 4)))))
	if c == 0 {
		goto f
	}
	aj = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(208), 8)))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 66, 8)))
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if n<<(uint(a2)%64)|n&a3<<(uint(a4)%64)|(n&a5<<(uint(a6)%64)|n&a7<<(uint(a8)%64))|(j(v(n)>>(uint(a8)%64))&a7|j(v(n)>>(uint(a6)%64))&a5|(j(v(n)>>(uint(a4)%64))&a3|j(v(n)>>(uint(a2)%64)))) != cE {
		goto l
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if bU&2 != 0 {
		goto m
	}
	aa = base.I32_wrap_i64(aj)
	aA = 0
	aB = base.I32_wrap_i64(j(v(aj) >> 32))
	aC = (base.B2i32(aa != aA) + aB) & 65535
	if aC == aA {
		goto n
	}
	bV = i(*B(p.Add(a, v(u(o))+55)))
	bW = i(*B(p.Add(a, v(u(o))+54)))
	E = bV<<3 | bW<<11
	e = Fn9055(m, E+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		f = ay
		g = az
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = E
	d = e + 16
	if E == 0 {
		goto g
	}
	aD = (E+-1)&-8 + 8
	if aD == 0 {
		goto g
	}
	base.MemoryFill(m, d, i(0), aD)
g:
	aE = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aF = i(*S(p.Add(a, v(u(o))+42)))
	if aF < aE {
		goto o
	}
	aG = 101
p:
	y = o + aG
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+-2)), 0, 2))))
	aI = 8
	aJ = aH<<(uint(aI)%32) | i(u(aH)>>(uint(aI)%32))
	aK = aJ & 65535
	if -1 < aF {
		q = aK
		goto h
	}
	if aJ&65535 != 0 {
		goto q
	}
	q = 0
h:
	ab = y & (aE - x)
	if u(q) < u(x) {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 34, 4)))
	G = *I(p.Add(a, v(u(ab))+4))
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = G<<(uint(K)%32) | G&L<<(uint(N)%32) | (i(u(G)>>(uint(N)%32))&L | i(u(G)>>(uint(K)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = y
	*I(p.Add(a, v(u(b))+84)) = (x + -1) & y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = F<<(uint(K)%32) | F&L<<(uint(N)%32) | (i(u(F)>>(uint(N)%32))&L | i(u(F)>>(uint(K)%32)))
	bY = *I(p.Add(a, k[26]))
	bZ = Fn9386(m, bY, 1557723, b+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		f = e
		g = d
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		f = e
		g = d
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 528
	return
l:
	Fn58989(m, 457297, 518928, 1103)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1411894, 518928, 1104)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1084619, 518928, 1129)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cA = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if g == 0 {
		goto s
	}
	Fn9058(m, f)
	a = m.M
s:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
e:
	return
o:
	aG = 99
	goto p
q:
	q = (x + -1) & (y + aK)
	goto h
r:
	a9 = 0
	cF = *J(p.Add(a, u(c)))
	cG = j(*U(p.Add(a, v(u(c))+24)))
	ac = 14870720
	ak = a9
	ba = a9
t:
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(ac+base.I32_wrap_i64(j(v(cG)>>(uint(ak)%64)))&255<<6)), 0, 8)))
	bb = cH ^ ba
	bc = ak + 8
	if bc != 64 {
		ac = ac + 8
		ak = bc
		ba = bb
		goto t
	}
	bd = 0
	ad = 14870720
	al = bd
	be = bd
u:
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(ad+base.I32_wrap_i64(j(v(bb^cF)>>(uint(al)%64)))&255<<6)), 0, 8)))
	bf = cI ^ be
	bg = al + 8
	if bg != 64 {
		ad = ad + 8
		al = bg
		be = bf
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 516, 4))) = b + 116
	*J(p.Add(a, v(u(b))+112)) = 429496729600
	aL = 0
	if q != 0 {
		goto v
	}
	aM = aL
w:
	aN = aB & 65535
	am = 0
	h = aM
	aO = x
	r = aL
x:
	if (aO+-1)&h&-5 == 112 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4))) = 321
	*I(p.Add(a, v(u(b))+520)) = 340902
	b2 = *I(p.Add(a, v(u(b))+516))
	cJ = *J(p.Add(a, v(u(b))+520))
	*J(p.Add(a, v(u(b))+72)) = cJ
	aP = Fn59087(m, h, c, b2, aC, b+72, b+112)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+516)) = aP
	an = Fn53825(m, h, aP, aN, aa, base.I64_extend_i32_u(base.I32_wrap_i64(bf)), c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	if am == 0 {
		goto z
	}
	if an == am {
		aQ = r
		goto A
	}
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+r<<3)), 0, 8))) = an
	aQ = r + 1
A:
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-2)), 0, 2))))
	aS = 8
	aT = aR<<(uint(aS)%32) | i(u(aR)>>(uint(aS)%32))
	aU = aT & 65535
	b5 = 0
	z = *I(p.Add(a, k[25]))
	O = (b5 - z) & h
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(O)), 42, 1))))
	if -1 < b6 {
		s = aU
		goto j
	}
	if aT&65535 != 0 {
		goto B
	}
	s = 0
j:
	if u(s) < u(z) {
		goto C
	}
	P = *I(p.Add(a, v(u(O))+34))
	Q = *I(p.Add(a, v(u(O))+4))
	R = 24
	T = 65280
	W = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = Q<<(uint(R)%32) | Q&T<<(uint(W)%32) | (i(u(Q)>>(uint(W)%32))&T | i(u(Q)>>(uint(R)%32)))
	*I(p.Add(a, v(u(b))+48)) = s
	*I(p.Add(a, v(u(b))+56)) = h
	*I(p.Add(a, v(u(b))+52)) = (z + -1) & h
	*I(p.Add(a, v(u(b))+60)) = P<<(uint(R)%32) | P&T<<(uint(W)%32) | (i(u(P)>>(uint(W)%32))&T | i(u(P)>>(uint(R)%32)))
	b7 = *I(p.Add(a, k[26]))
	b8 = Fn9386(m, b7, 1557723, b+48)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto c
	}
	goto i
v:
	aM = ab + q
	goto w
C:
	if s != 0 {
		goto D
	}
	a1 = 0
E:
	am = an
	h = a1
	aO = z
	r = aQ
	goto x
y:
	ce = Fn53826(m, b+112)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		f = e
		g = d
		goto a
	}
	cL = *J(p.Add(a, u(c)))
	cM = j(*U(p.Add(a, v(u(c))+24)))
	bh = 0
	bi = bh
	ao = bh
	ae = 14870720
F:
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(ae+base.I32_wrap_i64(j(v(cM)>>(uint(ao)%64)))&255<<6)), 0, 8)))
	bj = cN ^ bi
	bk = ao + 8
	if bk != 64 {
		bi = bj
		ao = bk
		ae = ae + 8
		goto F
	}
	bl = 0
	bm = bl
	ap = bl
	af = 14870720
G:
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(af+base.I32_wrap_i64(j(v(bj^cL)>>(uint(ap)%64)))&255<<6)), 0, 8)))
	bn = cO ^ bm
	bo = ap + 8
	if bo != 64 {
		bm = bn
		ap = bo
		af = af + 8
		goto G
	}
	aV = b + 16
	aq = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	bp = 0
	C = 4294967295
	Y = bn & C
	t = 32
	bq = j(v(Y) >> (uint(t) % 64))
	br = j(v(aq) >> (uint(t) % 64))
	bs = Y & C
	bt = aq & C
	bu = bs * bt
	bv = j(v(bu)>>(uint(t)%64)) + bs*br
	bw = bv&C + bq*bt
	*J(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 8))) = bp*aq + bp*Y + bq*br + j(v(bv)>>(uint(t)%64)) + j(v(bw)>>(uint(t)%64))
	*J(p.Add(a, u(aV))) = bw<<(uint(t)%64) | bu&C
	cg = 0
	ch = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	ar = *J(p.Add(a, k[27]))
	*I(p.Add(a, v(u(b))+116)) = 1168
	*I(p.Add(a, v(u(b))+112)) = 518928
	cP = *J(p.Add(a, v(u(b))+112))
	*J(p.Add(a, v(u(b))+40)) = cP
	cQ = *J(p.Add(a, v(u(b))+24))
	bx = Y - ar*cQ
	if v(bx) < v(ar) {
		goto H
	}
	by = ar
I:
	Fn58611(m, ci+base.I32_wrap_i64(bx-by)*192, 0, b+40)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		f = e
		g = d
		goto a
	}
	A = 0
	ck = base.AtomicLoad32_8u(m, A, i(14853744))
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(216), 4)))))
	if aW == A {
		a0 = A
		goto J
	}
	if ck != 0 {
		goto K
	}
	if l1 == 0 {
		l = A
		goto b
	}
	Fn53840(m, l0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto d
	}
	l = A
b:
	a0 = l
J:
	Fn53829(m, c)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto L
	}
	if d == 0 {
		goto M
	}
	Fn9058(m, e)
	a = m.M
M:
	if a0 != 0 {
		ay = e
		az = d
		goto k
	}
	goto f
c:
	cb = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cc = Fn53826(m, b+112)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		f = e
		g = d
		goto a
	}
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	f = e
	g = d
	goto a
B:
	s = (z + -1) & (h + aU)
	goto j
H:
	by = 0
	goto I
d:
	cv = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn53829(m, c)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto N
	}
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	f = e
	g = d
	goto a
K:
	if aW == c {
		goto O
	}
	Fn58989(m, 37104, 518928, 1225)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto d
	}
	goto i
O:
	ag = 1
	as = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(208), 8)))))
	if base.I32_wrap_i64(as) != aa {
		l = ag
		goto b
	}
	if base.I32_wrap_i64(j(v(as)>>32))&65535 != aN {
		l = ag
		goto b
	}
	aX = 255
	if base.I32_wrap_i64(j(v(as)>>48))&aX != base.I32_wrap_i64(j(v(aj)>>48))&aX {
		l = ag
		goto b
	}
	cR = *J(p.Add(a, u(c)))
	cS = j(*U(p.Add(a, v(u(c))+24)))
	bz = 0
	bA = bz
	at = bz
	ah = 14870720
P:
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(ah+base.I32_wrap_i64(j(v(cS)>>(uint(at)%64)))&255<<6)), 0, 8)))
	bB = cT ^ bA
	bC = at + 8
	if bC != 64 {
		bA = bB
		at = bC
		ah = ah + 8
		goto P
	}
	bD = 0
	bE = bD
	au = bD
	ai = 14870720
Q:
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(ai+base.I32_wrap_i64(j(v(bB^cR)>>(uint(au)%64)))&255<<6)), 0, 8)))
	bF = cU ^ bE
	bG = au + 8
	if bG != 64 {
		bE = bF
		au = bG
		ai = ai + 8
		goto Q
	}
	av = *J(p.Add(a, k[28]))
	bH = 0
	D = 4294967295
	Z = bF & D
	w = 32
	bI = j(v(Z) >> (uint(w) % 64))
	bJ = j(v(av) >> (uint(w) % 64))
	bK = Z & D
	bL = av & D
	bM = bK * bL
	bN = j(v(bM)>>(uint(w)%64)) + bK*bJ
	bO = bN&D + bI*bL
	*J(p.Add(a, v(u(b))+8)) = bH*av + bH*Z + bI*bJ + j(v(bN)>>(uint(w)%64)) + j(v(bO)>>(uint(w)%64))
	*J(p.Add(a, u(b))) = bO<<(uint(w)%64) | bM&D
	cn = 0
	co = *I(p.Add(a, k[29]))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	aw = *J(p.Add(a, k[27]))
	cV = *J(p.Add(a, v(u(b))+8))
	bP = Z - aw*cV
	if v(bP) < v(aw) {
		goto R
	}
	bQ = aw
S:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp+base.I32_wrap_i64(bP-bQ)*192)), 128, 4)))
	X = 0
T:
	if u(X) < u(r) {
		goto U
	}
	Fn53840(m, l0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto d
	}
	aY = 0
	cs = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427052, 1))))
	if cs&4 == aY {
		l = aY
		goto b
	}
	aZ = 0
	bR = base.I64_extend_i32_u(r)
	cW = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aZ, i(18451864), 8))), base.Ui64(bR)))
	bS = cW + bR
	cX = *J(p.Add(a, base.MemoryEA(m, 0, 18451872, 8)))
	if bS <= cX {
		l = aZ
		goto b
	}
	ct = 0
	*J(p.Add(a, k[30])) = bS
	l = ct
	goto b
R:
	bQ = 0
	goto S
U:
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(d+X<<3)), 0, 8)))
	Fn53865(m, cq, cY, o)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto d
	}
	X = X + 1
	goto T
N:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		f = e
		g = d
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		f = e
		g = d
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	a1 = O + s
	goto E
}
func Fn53918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aX, b, aY, aZ, a0, a1, a2, a3, g, a4, l, n, a5, a6, a7, a8 i
	var o, a9, ba, bb, bc, bd, be, bf, X, bg, Y, q, bh, bi, Z, aa i
	var r, ab, x, ac, y, ad, z, A, bj, B, bk, bl, bm, ae, bn, bo i
	var bp, bq, af, br, ag, bs, ah, ai, bt, C, D, bu, bv, E, bw, aj i
	var bx, by, ak, al, bz, F, G, bA, bB, bC, bD, am, bE, c, bF, an i
	var ao, ap, aq, H, ar, as, bG, at, bH, bI, K, L, au, bJ, bK, av i
	var aw, d, bL, bM, bN, bO, bP, bQ, bR, bS, bT, ax, N, ay, bU, bV i
	var bW, O, az, bX, bY, bZ, b0 i
	var b1, b2, s, P, aA, e, aB, aC, t, aD, aE, aF, aG, aH, Q, b3 j
	var aI, aJ, b4, aK, R, aL, b5, h, aM, T, aN, f, aO, aP, w, aQ j
	var aR, aS, aT, aU, W, b6, aV, aW j
	_, _ = a5, bd
	aX = m.G0
	b = aX - 80
	m.G0 = b
	b1 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(336), 8)))))
	if base.B2i32(b1 == 0) == 0 {
		goto g
	}
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(328), 4)))))
	if aY != 0 {
		goto h
	}
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(148), 4)))))
	switch aZ {
	case 0:
		goto i
	case 1:
		goto b
	default:
	}
c:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	X = l0 + 180
	Fn53920(m, bf, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Y = l0 + 176
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	if q == 0 {
		goto j
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn53921(m, Y, bh)
	a = m.M
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn53921(m, Y, bi)
	a = m.M
	Fn9058(m, q)
	a = m.M
j:
	*I(p.Add(a, v(u(l0))+176)) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 8))) = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	aa = l0 + 192
	if Z == aa {
		goto d
	}
	r = Z
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 4))) = x
	*I(p.Add(a, v(u(ab))+36)) = x
	ac = *I(p.Add(a, v(u(r))+4))
	if ac == x {
		goto l
	}
	y = ac
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ad != 0 {
		y = ad
		goto m
	}
	B = y
n:
	if B != aa {
		r = B
		goto k
	}
d:
	ae = *I(p.Add(a, v(u(l0))+104))
	if ae == 0 {
		goto o
	}
	Fn53922(m, l0, ae, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
p:
	Fn58989(m, 1084711, 337996, 398)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1088515, 505635, 1893)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1088291, 505635, 1892)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 1909
	*I(p.Add(a, v(u(b))+48)) = 505635
	b2 = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+40)) = b2
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 18406896, 4)))
	Fn52839(m, a1+12, b+40)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 0
	g = *I(p.Add(a, k[31]))
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4)))))
	if a4 == a3 {
		goto p
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if n == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 152, 4))) = l
r:
	if l == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 156, 4))) = n
t:
	*J(p.Add(a, v(u(l0))+152)) = 0
	a5 = 8
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4)))))
	a7 = a6 + -1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(8), 4))), u(a7))
	a8 = 0
	o = *I(p.Add(a, k[31]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(12), 4))), u(a8))
	a9 = base.AtomicLoad32_8u(m, o, i(40))
	if a9 != 1 {
		goto c
	}
	ba = 0
	base.AtomicStore32_8(m, o, i(40), ba)
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	Fn57688(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 0
	be = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = be + 1
	goto c
i:
	Fn53919(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		goto b
	}
a:
	return
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	goto r
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = n
	goto t
l:
	z = r
u:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if z != bj {
		z = A
		goto u
	}
	B = A
	goto n
o:
	bo = *I(p.Add(a, v(u(l0))+20))
	s = Fn53912(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 40, 4)))
	Fn52871(m, b+56, af+16, b+79)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ag = b + 16
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	aA = 0
	e = 32
	aB = j(v(s) >> (uint(e) % 64))
	aC = j(v(P) >> (uint(e) % 64))
	t = 4294967295
	aD = s & t
	aE = P & t
	aF = aD * aE
	aG = j(v(aF)>>(uint(e)%64)) + aD*aC
	aH = aG&t + aB*aE
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8))) = aA*P + aA*s + aB*aC + j(v(aG)>>(uint(e)%64)) + j(v(aH)>>(uint(e)%64))
	*J(p.Add(a, u(ag))) = aH<<(uint(e)%64) | aF&t
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 4)))
	Q = *J(p.Add(a, v(u(b))+56))
	b3 = *J(p.Add(a, v(u(b))+24))
	aI = s - Q*b3
	if v(aI) < v(Q) {
		goto v
	}
	aJ = Q
w:
	ah = bs + base.I32_wrap_i64(aI-aJ)<<2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ai != l0 {
		goto x
	}
	bt = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, u(ah))) = bt
y:
	b4 = *J(p.Add(a, v(u(l0))+8))
	aK = 0
	E = 14870720
	R = aK
	aL = aK
z:
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(E+base.I32_wrap_i64(j(v(b4)>>(uint(R)%64)))&255<<6)), 0, 8)))
	h = b5 ^ aL
	aM = R + 8
	if aM != 64 {
		E = E + 8
		R = aM
		aL = h
		goto z
	}
	bw = *I(p.Add(a, k[33]))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 44, 4)))
	Fn52871(m, b+56, aj+16, b+79)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	T = *J(p.Add(a, v(u(b))+64))
	aN = 0
	f = 32
	aO = j(v(h) >> (uint(f) % 64))
	aP = j(v(T) >> (uint(f) % 64))
	w = 4294967295
	aQ = h & w
	aR = T & w
	aS = aQ * aR
	aT = j(v(aS)>>(uint(f)%64)) + aQ*aP
	aU = aT&w + aO*aR
	*J(p.Add(a, v(u(b))+8)) = aN*T + aN*h + aO*aP + j(v(aT)>>(uint(f)%64)) + j(v(aU)>>(uint(f)%64))
	*J(p.Add(a, u(b))) = aU<<(uint(f)%64) | aS&w
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	W = *J(p.Add(a, v(u(b))+56))
	b6 = *J(p.Add(a, v(u(b))+8))
	aV = h - W*b6
	if v(aV) < v(W) {
		goto A
	}
	aW = W
B:
	ak = by + base.I32_wrap_i64(aV-aW)<<2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if al != l0 {
		goto C
	}
	bz = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, u(ak))) = bz
D:
	bC = *I(p.Add(a, k[33]))
	bD = *I(p.Add(a, v(u(l0))+60))
	if bD&1048576 != 0 {
		goto E
	}
	am = 100
F:
	Fn53910(m, bC+am, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	if c == 0 {
		goto e
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if bF == 0 {
		d = c
		goto G
	}
	an = 0
	ao = *I(p.Add(a, v(u(c))+4))
	ap = *I(p.Add(a, u(c)))
	if ao == an-ap {
		goto H
	}
	aq = ao
	H = an
	ar = 0
	as = ap
I:
	bG = *I(p.Add(a, v(u(c))+8))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bG+H)), 0, 4)))
	if at == 0 {
		K = aq
		L = as
		goto J
	}
	Fn9058(m, at)
	a = m.M
	bH = *I(p.Add(a, v(u(c))+4))
	bI = *I(p.Add(a, u(c)))
	K = bH
	L = bI
J:
	au = ar + 1
	if u(au) < u(L+K) {
		aq = K
		H = H + 4
		ar = au
		as = L
		goto I
	}
H:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	Fn9058(m, bJ)
	a = m.M
	bK = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, bK)
	a = m.M
	av = 0
	*I(p.Add(a, v(u(c))+8)) = av
	aw = *I(p.Add(a, v(u(l0))+400))
	if aw == av {
		goto e
	}
	d = aw
G:
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < bL {
		goto K
	}
	bM = *I(p.Add(a, v(u(d))+36))
	bN = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
K:
	bO = i(*S(p.Add(a, v(u(d))+35)))
	if -1 < bO {
		goto L
	}
	bP = *I(p.Add(a, v(u(d))+24))
	bQ = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
L:
	bR = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bR {
		goto M
	}
	bS = *I(p.Add(a, v(u(d))+12))
	bT = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
M:
	Fn9058(m, d)
	a = m.M
e:
	ax = *I(p.Add(a, v(u(l0))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	if ay == 0 {
		O = N
		goto f
	}
	bU = 0
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ay, i(0), 4)))))
	if bV == bU {
		O = N
		goto f
	}
	bW = *I(p.Add(a, k[25]))
	O = bW + N
f:
	az = *I(p.Add(a, k[33]))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 48, 4)))
	bY = *I(p.Add(a, v(u(l0))+20))
	bZ = Fn9478(m, bY)
	a = m.M
	*I(p.Add(a, v(u(az))+48)) = bX + (bZ + O ^ -1)
	Fn59042(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.G0 = b + 80
	return
x:
	C = ai
N:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 88, 4)))
	if D == l0 {
		goto O
	}
	if D != 0 {
		C = D
		goto N
	}
	Fn58989(m, 1059465, 505635, 1941)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aJ = 0
	goto w
O:
	bv = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(C))+88)) = bv
	goto y
C:
	F = al
P:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 92, 4)))
	if G == l0 {
		goto Q
	}
	if G != 0 {
		F = G
		goto P
	}
	Fn58989(m, 1059465, 505635, 1944)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aW = 0
	goto B
Q:
	bB = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(F))+92)) = bB
	goto D
E:
	am = 88
	goto F
}
func Fn54489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bf, bg, c, e, d, L, bh, U, bi, N, s, W, X, Y, t, bj i
	var bk, Z, bl, bm, bn, aa, O, bo, P, ab, bp, ac, w, ad, ae, af i
	var bq, br, x, ag, ah, ai, aj, Q, ak, bs, al, y, am, an, ao, bt i
	var bu, bv, bw, f, ap, aq, o, bx, by, ar, bz, bA, z, as, at, au i
	var A, av, aw, ax, bB, bC, bD, bE, bF, C, ay, bG, bH, bI, bJ, az i
	var bK, bL, bM, bN, bO, g, bP, aA, aB, bQ, bR, aC, bS, aD, bT, bU i
	var bV, bW, bX, bY, aE, bZ, D, R, T, b0, b1, b2, b3, aF, b4, aG i
	var r, aH, aI, aJ, aK, b5, E, F, b6, q, aL, b7, b8, b9, ca, cb i
	var cc, cd, aM, ce, cf, cg, n, ch, ci, cj, aN, aO, aP, aQ, aR, ck i
	var cl, aS, aT, aU, cm, cn, aV, co, cp, cq, aW, cr, cs, ct, cu, cv i
	var cw, cx, cy, cz, G, aX, aY, aZ, K, a0, a1, a2, cA, cB, cC, cD i
	var a3, a4, cE, cF, cG, cH, l, a5, a6, a7, a8, a9, ba, bb, bc, bd j
	var be j
	_, _, _ = bi, bl, cB
	bf = 0
	bg = m.G0
	c = bg - 144
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427051, 1))))
	if bh&8 == bf {
		goto c
	}
	U = 0
	bi = 18451192
	a3 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, U, i(18451192), 8)))))
	a4 = a3 + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, U, i(18451192), 8))), v(a4))
	cE = *J(p.Add(a, base.MemoryEA(m, 0, 18451200, 8)))
	if a3 < cE {
		goto c
	}
	*J(p.Add(a, k[34])) = a4
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	W = 24
	X = 65280
	Y = 8
	t = s<<(uint(W)%32) | s&X<<(uint(Y)%32) | (i(u(s)>>(uint(Y)%32))&X | i(u(s)>>(uint(W)%32)))
	bj = *I(p.Add(a, v(u(d))+20))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 48, 4)))
	Z = i(u(bk)>>1) & 15
	if Z != 0 {
		goto i
	}
	cF = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = cF
j:
	if t == -1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+44)) = t
	*I(p.Add(a, v(u(c))+40)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 3608
	*I(p.Add(a, v(u(c))+56)) = 507366
	cG = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+32)) = cG
	P = 0
	ab = Fn53750(m, c+40, c+48, 2, P, P, c+32, l1, P)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 184, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ad = 24
	ae = 65280
	af = 8
	bq = *I(p.Add(a, v(u(e))+4))
	if w<<(uint(ad)%32)|w&ae<<(uint(af)%32)|(i(u(w)>>(uint(af)%32))&ae|i(u(w)>>(uint(ad)%32))) == bq {
		D = ac
		R = ab
		goto d
	}
	Fn58989(m, 1467427, 507366, 3612)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = i(512) << (uint(Z) % 32) & 130048
	bl = 0
	bm = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bn = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aa = (bm | bn<<16) & 131071
	if aa != 0 {
		goto l
	}
	O = 147456
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 2))) = h(O)
	bo = i(u(O) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))) = b(bo)
	goto j
l:
	O = aa | 131072
	goto m
n:
	G = *I(p.Add(a, v(u(F))+34))
	aX = 24
	aY = 65280
	aZ = 8
	K = *I(p.Add(a, v(u(F))+4))
	a0 = 24
	a1 = 65280
	a2 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = K<<(uint(a0)%32) | K&a1<<(uint(a2)%32) | (i(u(K)>>(uint(a2)%32))&a1 | i(u(K)>>(uint(a0)%32)))
	*I(p.Add(a, v(u(c))+12)) = G<<(uint(aX)%32) | G&aY<<(uint(aZ)%32) | (i(u(G)>>(uint(aZ)%32))&aY | i(u(G)>>(uint(aX)%32)))
	*I(p.Add(a, u(c))) = q
	*I(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, v(u(c))+4)) = (E + -1) & r
	cA = *I(p.Add(a, k[26]))
	cB = Fn9386(m, cA, 1557723, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1435312, 507366, 3634)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 454060, 507366, 3551)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 869809, 507366, 3505)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn58989(m, 869768, 507366, 3504)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 1435863, 507366, 3503)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 1076610, 507366, 3502)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 144
	return
d:
	T = *I(p.Add(a, v(u(e))+184))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 42, 1))))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 42, 1))))
	if base.I32_extend8_s(b0^b1) <= -1 {
		goto o
	}
	Fn53830(m, e, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if t != -1 {
		goto e
	}
	b3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 64, 2))))
	if b3 == 0 {
		goto e
	}
	aF = 0
	b4 = i(*S(p.Add(a, v(u(D))+42)))
	if b4 < aF {
		goto u
	}
	aG = 101
v:
	r = D + aG
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+-2)), 0, 2))))
	aI = 8
	aJ = aH<<(uint(aI)%32) | i(u(aH)>>(uint(aI)%32))
	aK = aJ & 65535
	b5 = 0
	E = *I(p.Add(a, k[25]))
	F = r & (b5 - E)
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 42, 1))))
	if b6 <= -1 {
		goto w
	}
	q = aK
f:
	if u(E) <= u(q) {
		goto n
	}
	if q != 0 {
		goto x
	}
	aL = 0
y:
	Fn54480(m, aL, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
e:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 33, 1))))
	if b8&16 == 0 {
		goto z
	}
	base.MemoryFill(m, c+56, i(0), i(63))
	be = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = be
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = be
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = 0
	b9 = 1
	*B(p.Add(a, v(u(c))+136)) = b(b9)
	Fn54408(m, d, e, l1, l0, c+56)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn54436(m, c+56, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
A:
	Fn54488(m, L, c+48, T, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(d))+20))
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 49, 1))))
	if ce&128 != 0 {
		goto g
	}
	cf = *I(p.Add(a, k[33]))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 84, 4)))
	if aM == cg {
		goto g
	}
	if t != -1 {
		aV = 1
		goto B
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 184, 4)))
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if -1 < ch {
		goto C
	}
	ci = 0
	cj = *I(p.Add(a, k[25]))
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 97, 2))))
	aO = 8
	aP = (aN<<(uint(aO)%32) | i(u(aN)>>(uint(aO)%32))) & 65535
	if aP != 0 {
		goto D
	}
	aQ = ci
E:
	aR = n + aQ
	aT = aR + -4
	aU = aR + -3
F:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	aV = i(u(cm<<8|cn) >> 3)
B:
	Fn56981(m, R, aV, e)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
g:
	cp = i(*B(p.Add(a, v(u(d))+33)))
	if cp&16 == 0 {
		goto G
	}
	Fn54414(m, d, l0, e)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
G:
	aW = *I(p.Add(a, v(u(e))+184))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 64, 1))))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 65, 1))))
	Fn54452(m, d, e, cr<<8|cs, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	ag = 24
	ah = 65280
	ai = 8
	aj = x<<(uint(ag)%32) | x&ah<<(uint(ai)%32) | (i(u(x)>>(uint(ai)%32))&ah | i(u(x)>>(uint(ag)%32)))
	if aj == -1 {
		goto H
	}
	*I(p.Add(a, v(u(c))+44)) = aj
	*I(p.Add(a, v(u(c))+40)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 3619
	*I(p.Add(a, v(u(c))+56)) = 507366
	cH = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = cH
	Q = 0
	ak = Fn53750(m, c+40, c+48, 2, Q, Q, c+24, l1, Q)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 184, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	am = 24
	an = 65280
	ao = 8
	bt = *I(p.Add(a, v(u(e))+4))
	if y<<(uint(am)%32)|y&an<<(uint(ao)%32)|(i(u(y)>>(uint(ao)%32))&an|i(u(y)>>(uint(am)%32))) == bt {
		D = al
		R = ak
		goto d
	}
	Fn58989(m, 1467364, 507366, 3623)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
H:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 56, 8)))
	bv = *I(p.Add(a, v(u(e))+4))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if bv == bw {
		g = e
		goto I
	}
	f = e
	ap = -1
J:
	base.MemoryFill(m, c+56, i(0), i(63))
	a5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = a5
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = a5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = 0
	aq = 1
	*B(p.Add(a, v(u(c))+136)) = b(aq)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 54, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 55, 1))))
	if bx<<8|by != aq {
		goto t
	}
	ar = ap + 1
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 1))))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 65, 1))))
	if ar != bz<<8|bA {
		goto s
	}
	z = *I(p.Add(a, v(u(o))+8))
	as = 24
	at = 65280
	au = 8
	if z<<(uint(as)%32)|z&at<<(uint(au)%32)|(i(u(z)>>(uint(au)%32))&at|i(u(z)>>(uint(as)%32))) != -1 {
		goto r
	}
	A = *I(p.Add(a, v(u(o))+12))
	av = 24
	aw = 65280
	ax = 8
	if A<<(uint(av)%32)|A&aw<<(uint(ax)%32)|(i(u(A)>>(uint(ax)%32))&aw|i(u(A)>>(uint(av)%32))) != -1 {
		goto q
	}
	Fn53830(m, f, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 33, 1))))
	if bC&16 == 0 {
		goto K
	}
	Fn54414(m, d, 0, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn54408(m, d, f, l1, 0, c+56)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
L:
	C = *I(p.Add(a, v(u(c))+72))
	ay = *I(p.Add(a, v(u(d))+20))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 49, 1))))
	if bG&128 != 0 {
		goto h
	}
	bH = *I(p.Add(a, k[33]))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 84, 4)))
	if ay == bI {
		goto h
	}
	Fn56981(m, C, 1, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
h:
	az = *I(p.Add(a, v(u(f))+184))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 64, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 65, 1))))
	Fn54452(m, d, f, bK<<8|bL, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	bO = *I(p.Add(a, v(u(d))+28))
	if bN != bO {
		f = C
		ap = ar
		goto J
	}
	g = C
I:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 33, 1))))
	if bP&2 != 0 {
		goto M
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	aB = *I(p.Add(a, v(u(d))+24))
	Fn54444(m, aA+74, aB)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn54444(m, aA+84, aB)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
M:
	aC = g + 64
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 4)))
	if bS != 0 {
		goto N
	}
	aD = 0
O:
	Fn54467(m, g, aD, d, 0, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = i(*B(p.Add(a, v(u(d))+32)))
	if bU&64 != 0 {
		goto b
	}
	bV = *I(p.Add(a, v(u(d))+20))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 49, 1))))
	if bW&1 != 0 {
		goto b
	}
	Fn56592(m, g, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	a6 = 56
	a7 = 65280
	a8 = 40
	a9 = 16711680
	ba = 24
	bb = 4278190080
	bc = 8
	bd = l<<(uint(a6)%64) | l&a7<<(uint(a8)%64) | (l&a9<<(uint(ba)%64) | l&bb<<(uint(bc)%64)) | (j(v(l)>>(uint(bc)%64))&bb | j(v(l)>>(uint(ba)%64))&a9 | (j(v(l)>>(uint(a8)%64))&a7 | j(v(l)>>(uint(a6)%64))))
	if bd == 0 {
		goto p
	}
	bY = *I(p.Add(a, v(u(g))+64))
	if bY != 0 {
		goto P
	}
	aE = 0
Q:
	Fn57718(m, g, aE, bd, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
K:
	Fn54472(m, d, f, l1, c+56)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto L
N:
	aD = aC
	goto O
P:
	aE = aC
	goto Q
u:
	aG = 99
	goto v
w:
	if aJ&65535 == 0 {
		q = aF
		goto f
	}
	q = (E + -1) & (r + aK)
	goto f
x:
	aL = F + q
	goto y
z:
	Fn54484(m, d, e, l1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto A
C:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 99, 1))))
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 1))))
	aS = n + ck<<8 + cl
	aT = aS + -5
	aU = aS + -4
	goto F
D:
	aQ = (cj + -1) & (n + 99 + aP)
	goto E
}
func Fn54867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, c, D, aQ, aR, aS, E, aT, w, F, aU, aV, G, aW, Z, aa i
	var aX, K, L, aY, aZ, ab, n, a0, ac, ad, ae, af, a1, ag, N, ah i
	var a2, a3, a4, ai, a5, a6, a7, x, a8, r, a9, ba, aj, bb, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt i
	var e, o, O, bu, P, s, bv, bw, bx, by, y, bz, bA, bB, bC, bD i
	var d, z, bE, f, bF, bG, bH, bI, bJ, ak, bK, bL, bM, bN, bO, bP i
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, al, bZ, b0, b1, b2, b3, b4 i
	var am, an, b5, ao, b6, b7, b8, b9, A, ca, Q, cb, cc, ap, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, aq, cn, R, S, ar, as, at, au i
	var av, aw, co, cp, cq, T, ax, ay, az, cr, cs, aA, aB, aC, aD, ct i
	var cu, cv, cw, t, cx, cy, C, cz, g, cA, cB, U, cC, cD, cE, cF i
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aE, cR, cS, cT, cU i
	var cV, cW, cX, cY, cZ, c0, aF, V, c1, c2, c3, aG, W, c4, c5, c6 i
	var c7, c8, aH, X, c9, da, db, Y, dc, q i
	var l, aI, aJ, aK, aL, aM, aN, aO, dd, de, df, dg j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aU, a9, bc, be, bi, bk, bm, bp, bs, bG, bI, bL, bN, bQ, bS, bV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bX, b0, b3, cb, ce, cg, cj, cA, cD, cF, cI, cK, cN, cP, cS, cU
	_, _, _, _, _ = cX, cZ, c2, c7, da
	aP = m.G0
	c = aP - 192
	m.G0 = c
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))) = b(D)
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if aQ != 0 {
		goto j
	}
	aR = Fn54865(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 10 {
		goto j
	}
	w = 0
	F = 426729
k:
	aU = Fn54858(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+40))
	if w == 0 {
		goto g
	}
	aW = *I(p.Add(a, v(u(l0))+28))
	if aW != 0 {
		goto g
	}
	if G != 0 {
		goto g
	}
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aa = *I(p.Add(a, v(u(l0))+48))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if aX != 0 {
		goto m
	}
	K = Z + -1
	L = aa + 1
n:
	if K == 0 {
		goto l
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aY != 0 {
		goto g
	}
	K = K + -1
	L = L + 1
	goto n
j:
	E = 0
	if l2 == E {
		w = D
		F = E
		goto k
	}
	aT = *I(p.Add(a, v(u(l0))+48))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 26, 8)))
	aI = 56
	aJ = 65280
	aK = 40
	aL = 16711680
	aM = 24
	aN = 4278190080
	aO = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = l<<(uint(aI)%64) | l&aJ<<(uint(aK)%64) | (l&aL<<(uint(aM)%64) | l&aN<<(uint(aO)%64)) | (j(v(l)>>(uint(aO)%64))&aN | j(v(l)>>(uint(aM)%64))&aL | (j(v(l)>>(uint(aK)%64))&aJ | j(v(l)>>(uint(aI)%64))))
	w = D
	F = E
	goto k
a:
	return 0
e:
	m.G0 = c + 192
	return q
o:
	da = Fn59015(m, x)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+48))
	if Y == 0 {
		goto p
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-4)), 0, 4)))
	Fn9058(m, Y-dc)
	a = m.M
p:
	*I(p.Add(a, v(u(l0))+48)) = 0
	q = 11
	goto e
q:
	c7 = Fn59015(m, z)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aH = 0
	*B(p.Add(a, v(u(l0))+45)) = b(aH)
	X = *I(p.Add(a, v(u(l0))+48))
	if X == aH {
		goto r
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(X+-4)), 0, 4)))
	Fn9058(m, X-c9)
	a = m.M
r:
	*I(p.Add(a, v(u(l0))+48)) = 0
	q = 39
	goto e
s:
	if l3 != 0 {
		goto h
	}
	am = *I(p.Add(a, v(u(l0))+40))
	if am&8192 == 0 {
		goto h
	}
	an = Fn9060(m, 1, 32)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = an
	ao = Fn9060(m, 1, 32)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4))) = ao
	*I(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, v(u(c))+16)) = ao
	*I(p.Add(a, v(u(c))+12)) = an
	b7 = *I(p.Add(a, v(u(l0))+48))
	b8 = Fn53293(m, am, c+12, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto t
	}
	A = Fn52838(m, c+24, 1, 12226)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150416
	Q = A + 4
	cb = Fn9639(m, Q, 1545110, 36)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto i
	}
	ap = *I(p.Add(a, v(u(l0))+56))
	cd = Fn9478(m, ap)
	a = m.M
	ce = Fn9639(m, Q, ap, cd)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto i
	}
	cg = Fn9639(m, Q, 1336538, 59)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto i
	}
	c2 = Fn59015(m, A)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aG = 0
	*B(p.Add(a, v(u(l0))+45)) = b(aG)
	W = *I(p.Add(a, v(u(l0))+48))
	if W == aG {
		goto u
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(W+-4)), 0, 4)))
	Fn9058(m, W-c4)
	a = m.M
u:
	*I(p.Add(a, v(u(l0))+48)) = 0
	c5 = *I(p.Add(a, v(u(l0))+208))
	Fn9058(m, c5)
	a = m.M
	c6 = *I(p.Add(a, v(u(l0))+212))
	Fn9058(m, c6)
	a = m.M
	*J(p.Add(a, v(u(l0))+208)) = 0
	q = 113
	goto e
b:
	z = Fn52838(m, c+24, 1, 12224)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 11150416
	f = z + 4
	bF = Fn9478(m, d)
	a = m.M
	bG = Fn9639(m, f, d, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	bI = Fn9639(m, f, 1545132, 14)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	bK = Fn9478(m, ak)
	a = m.M
	bL = Fn9639(m, f, ak, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	bN = Fn9639(m, f, 1028475, 11)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	bP = *I(p.Add(a, v(u(l0))+28))
	bQ = Fn8119(m, f, bP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	bS = Fn9639(m, f, 1538428, 9)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	bU = *I(p.Add(a, v(u(l0))+40))
	bV = Fn8119(m, f, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	bX = Fn9639(m, f, 1553562, 2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, 0, 14853680, 4)))
	bZ = Fn9478(m, al)
	a = m.M
	b0 = Fn9639(m, f, al, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	goto q
g:
	n = c + 176
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+182)), 0, 1))))
	ac = i(u(G)>>6) & 15
	if ac != 0 {
		goto v
	}
	ad = 16384
w:
	ae = ad & 130560
	af = a0<<16&-131072 | ae
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ag = i(u(G)>>1) & 15
	if ag != 0 {
		goto x
	}
	N = af & 16645632
	ah = ae
y:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(N)
	a2 = i(u(N) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+182)), 0, 1))) = b(a2)
	*I(p.Add(a, u(n))) = ah | a1&-131072
	if w == 0 {
		d = F
		goto b
	}
	a3 = i(*H(p.Add(a, v(u(n))+4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+182)), 0, 1))))
	ai = 16
	a5 = 0
	a6 = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	if (a3|a4<<(uint(ai)%32)^(a6|a7<<(uint(ai)%32)))&131071 == a5 {
		goto z
	}
	x = Fn52838(m, c+24, 1, 12222)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150416
	r = x + 4
	a9 = Fn9639(m, r, 1497661, 11)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	bb = Fn9478(m, aj)
	a = m.M
	bc = Fn9639(m, r, aj, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	be = Fn9639(m, r, 1520743, 17)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	bg = i(*H(p.Add(a, v(u(n))+4)))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+182)), 0, 1))))
	bi = Fn8123(m, r, (bg|bh<<16)&131071)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
	bk = Fn9639(m, r, 1513025, 49)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto f
	}
	bm = 0
	bn = i(*H(p.Add(a, k[35])))
	bo = i(*B(p.Add(a, k[36])))
	bp = Fn8123(m, r, (bn|bo<<16)&131071)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto f
	}
	goto o
l:
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 182, 1))) = b(aZ)
	ab = 16384
	*H(p.Add(a, v(u(c))+180)) = h(ab)
	*I(p.Add(a, v(u(c))+176)) = ab
	d = 142956
	goto b
m:
	if Z != 0 {
		goto g
	}
	goto l
v:
	ad = i(512) << (uint(ac) % 32)
	goto w
x:
	N = af | 131072
	ah = i(512) << (uint(ag) % 32) & 130048
	goto y
z:
	e = *I(p.Add(a, v(u(l0))+40))
	if e == 0 {
		goto A
	}
	o = 453512
	if 10 < u(e&28) {
		d = o
		goto b
	}
	if 32767 < u(e) {
		d = o
		goto b
	}
	if (e^i(u(e&32)>>5))&1 != 0 {
		d = o
		goto b
	}
	O = i(u(e)>>6) & 15
	if O == 0 {
		goto B
	}
	if u(O) < 3 {
		d = o
		goto b
	}
	bu = *I(p.Add(a, k[37]))
	if u(bu+-9) < u(O) {
		d = o
		goto b
	}
B:
	if e&4096 != 0 {
		d = o
		goto b
	}
	P = 0
	if base.B2i32(e&1024 == P)|base.B2i32(e&6144 == P) == P {
		d = o
		goto b
	}
A:
	s = *I(p.Add(a, v(u(l0))+48))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 5, 1))))
	bw = i(*B(p.Add(a, v(u(s))+4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 6, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 7, 1))))
	if bv|bw|bx|by == 0 {
		goto C
	}
	d = 538044
	goto b
f:
	br = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = Fn59015(m, x)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto a
C:
	y = *I(p.Add(a, v(u(l0))+28))
	switch y + 1 {
	case 0:
		d = 445030
		goto b
	case 1:
		goto D
	default:
	}
	if l1 != y {
		q = 110
		goto e
	}
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = n
	*I(p.Add(a, v(u(c))+32)) = s
	*I(p.Add(a, v(u(c))+24)) = 11152092
	bz = 0
	*B(p.Add(a, v(u(c))+28)) = b(bz)
	bA = *I(p.Add(a, k[38]))
	bB = base.B2i32(u(y+51200015) < 399999) | base.B2i32(y == bA)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(bB)
	bC = Fn59031(m, c+24)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto s
	}
	d = 334964
	goto b
c:
	b2 = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = Fn59015(m, z)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto a
h:
	cp = 0
	cq = *I(p.Add(a, v(u(l0))+48))
	T = *I(p.Add(a, k[25]))
	if u(T) < 32769 {
		goto E
	}
	ax = 4194304
F:
	if u(T) < 16385 {
		goto G
	}
	ay = ax
H:
	az = base.I32_div_u_s(ay, T)
	cr = *I(p.Add(a, u(n)))
	cs = base.I32_div_u_s(cr&131071, az)
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq+(i(u(az<<1+7)>>3)+24)*cs+273)), 0, 1))))
	if aA == 2 {
		goto I
	}
	aB = 2
J:
	if aA == 1 {
		goto K
	}
	aC = aB
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = aC
	aD = 10
	ct = *I(p.Add(a, v(u(l0))+28))
	cu = Fn53474(m, ct, c+12, c+188)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		q = aD
		goto e
	}
	cw = *I(p.Add(a, v(u(l0))+56))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	cx = Fn9471(m, cw, t)
	a = m.M
	if cx != 0 {
		goto M
	}
	cy = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cy)
	a = m.M
	Fn9058(m, t)
	a = m.M
	q = aD
	goto e
t:
	cl = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = cl
	cm = i(*B(p.Add(a, k[39])))
	if cm != 1 {
		goto h
	}
	aq = *I(p.Add(a, v(u(l0))+208))
	cn = *I(p.Add(a, v(u(l0))+212))
	R = aq
	S = cn
	ar = 32
N:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if as != at {
		goto O
	}
	au = 1
	av = ar + -1
	if av != 0 {
		R = R + au
		S = S + au
		ar = av
		goto N
	}
	aw = 0
P:
	if aw != 0 {
		goto h
	}
	Fn9058(m, aq)
	a = m.M
	co = *I(p.Add(a, v(u(l0))+212))
	Fn9058(m, co)
	a = m.M
	*J(p.Add(a, v(u(l0))+208)) = 0
	goto h
i:
	ci = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = Fn59015(m, A)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
O:
	aw = as - at
	goto P
E:
	ax = 2097152
	goto F
G:
	ay = 1048576
	goto H
I:
	aB = 1
	goto J
K:
	aC = cp
	goto L
M:
	C = Fn52838(m, c+24, 1, 12228)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 11150416
	g = C + 4
	cA = Fn9639(m, g, 1526226, 70)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto d
	}
	U = *I(p.Add(a, v(u(c))+12))
	cC = Fn9478(m, U)
	a = m.M
	cD = Fn9639(m, g, U, cC)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto d
	}
	cF = Fn9639(m, g, 1542348, 14)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto d
	}
	cH = Fn9478(m, t)
	a = m.M
	cI = Fn9639(m, g, t, cH)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto d
	}
	cK = Fn9639(m, g, 1548133, 16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto d
	}
	cM = *I(p.Add(a, v(u(l0))+28))
	cN = Fn8119(m, g, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto d
	}
	cP = Fn9639(m, g, 1542363, 24)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto d
	}
	aE = *I(p.Add(a, v(u(l0))+56))
	cR = Fn9478(m, aE)
	a = m.M
	cS = Fn9639(m, g, aE, cR)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto d
	}
	cU = Fn9639(m, g, 1367568, 30)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto d
	}
	cZ = Fn59015(m, C)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn9058(m, U)
	a = m.M
	Fn9058(m, t)
	a = m.M
	aF = 0
	*B(p.Add(a, v(u(l0))+45)) = b(aF)
	V = *I(p.Add(a, v(u(l0))+48))
	if V == aF {
		goto Q
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(V+-4)), 0, 4)))
	Fn9058(m, V-c1)
	a = m.M
Q:
	*I(p.Add(a, v(u(l0))+48)) = 0
	q = 42
	goto e
d:
	cW = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = Fn59015(m, C)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto a
}
func Fn56603(m *base.Module) {
	a := m.M
	var aK, aL, c, aM, V, W, X, Y, z, aN, A, C, aO, aP, aQ, Z i
	var aa, aR, ab, aS, aT, aU, aV, ac, f, aW, aX, s, aY, aZ, a0, a1 i
	var ad, a2, a3, a4, a5, a6, a7, ae, d, D, o, af, ag, a8, a9, ba i
	var ah, ai, bb, bc, bd, q, aj, be, ak, al, am, an, bf, ao, E, ap i
	var bg, aq, bh, ar, bi, F, bj, bk, bl, bm, bn, bo, G, bp, bq, br i
	var as, K, bs, at, bt, bu, bv, bw, L, bx, au, by, bz, bA, bB, bC i
	var e, N, r, av, aw, bD, bE, bF, ax, ay, bG, bH, bI, bJ, t, bK i
	var O, bL, az, bM, bN, bO, bP, w, aA, aB, aC, P, bQ, bR, bS, bT i
	var bU, bV, Q, bW, bX, bY, bZ, b0, R, b1, b2, aD, b3, b4, S, b5 i
	var aE, b6, b7, b8, b9, x, y, ca, aF, cb, cc, cd, ce, cf, cg, ch i
	var T, ci, aG, cj, ck, cl, cm, cn, co, aH, aI, aJ, cp, cq, cr, cs i
	var ct, cu, cv, cw, cx, cy, cz, cA i
	var cB, g, l, cC, cD, cE, cF, n, cG, cH, cI, cJ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aU, aW, aZ, a2, a5, a8, bb, bv, bA, bD, bG, bO, b8, cl, ct, cv
	_, _ = cx, cz
	aK = 0
	aL = m.G0
	c = aL - 2400
	m.G0 = c
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	if aM == aK {
		goto c
	}
	V = c + 676
	W = c + 132
	X = c + 1812
	Y = c + 1268
	z = 0
g:
	if 3 < u(z) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 1982
	*I(p.Add(a, v(u(c))+64)) = 513745
	cB = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+56)) = cB
	Fn52839(m, 18410812, c+56)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	A = 0
	C = *I(p.Add(a, k[40]))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	aP = *I(p.Add(a, u(C)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(18410812), 4))), u(A))
	Z = 1
	aa = 3
	aR = base.AtomicLoad32_8u(m, A, i(18410840))
	if aR != Z {
		goto h
	}
	ab = 0
	base.AtomicStore32_8(m, ab, i(18410840), ab)
	aS = *I(p.Add(a, k[41]))
	Fn57688(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = aV + 1
h:
	if u(aO) < u(i(u(aP)>>(uint(Z)%32))+aQ*aa+aa) {
		goto c
	}
	ac = c + 1256
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = g
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1264)), 0, 4))) = f
	*I(p.Add(a, u(ac))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1248, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1788, 4))) = f
	*J(p.Add(a, v(u(c))+1780)) = g
	*I(p.Add(a, v(u(c))+1252)) = Y
	aW = 1260
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1260), 4)))))
	s = 1
	aY = aX + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1260), 4))), u(aY))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1808)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1800)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1792)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2332, 4))) = f
	*J(p.Add(a, v(u(c))+2324)) = g
	*I(p.Add(a, v(u(c))+1800)) = X
	*I(p.Add(a, v(u(c))+1796)) = X
	aZ = 1804
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1804), 4)))))
	a1 = a0 + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1804), 4))), u(a1))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2340, 4))) = f
	*B(p.Add(a, v(u(c))+2338)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2352, 4))) = f
	ad = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = f
	*I(p.Add(a, u(ad))) = W
	*J(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, v(u(c))+652)) = f
	*J(p.Add(a, v(u(c))+644)) = g
	*I(p.Add(a, v(u(c))+116)) = W
	a2 = 124
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(124), 4)))))
	a4 = a3 + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(124), 4))), u(a4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+672)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+664)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+656)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+1196)) = f
	*J(p.Add(a, v(u(c))+1188)) = g
	*I(p.Add(a, v(u(c))+664)) = V
	*I(p.Add(a, v(u(c))+660)) = V
	a5 = 668
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(668), 4)))))
	a7 = a6 + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(668), 4))), u(a7))
	*I(p.Add(a, v(u(c))+1204)) = f
	*B(p.Add(a, v(u(c))+1202)) = b(f)
	*I(p.Add(a, v(u(c))+1216)) = f
	ae = *I(p.Add(a, k[42]))
	d = c + 1248
	D = 1
	o = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = l
	af = c + 1800
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(D)
	*I(p.Add(a, v(u(d))+1084)) = o
	*J(p.Add(a, v(u(d))+1076)) = l
	ag = c + 1812
	*I(p.Add(a, v(u(d))+548)) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1808)), 0, 4))) = o
	*I(p.Add(a, u(af))) = ag
	a8 = 556
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ba = a9 + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ba))
	*J(p.Add(a, u(d))) = l
	ah = c + 1256
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = l
	*I(p.Add(a, v(u(d))+540)) = o
	*J(p.Add(a, v(u(d))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1264)), 0, 4))) = o
	ai = c + 1268
	*I(p.Add(a, v(u(d))+4)) = ai
	*I(p.Add(a, u(ah))) = ai
	bb = 12
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bd = bc + D
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bd))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = l
	*H(p.Add(a, v(u(d))+1088)) = h(o)
	*B(p.Add(a, v(u(d))+1090)) = b(o)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	q = c + 104
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 112, 4)))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+110)), 0, 1))))
	ak = i(u(aj)>>6) & 15
	if ak != 0 {
		goto i
	}
	al = 16384
j:
	am = al & 130560
	an = be<<16&-131072 | am
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ao = i(u(aj)>>1) & 15
	if ao != 0 {
		goto k
	}
	E = an & 16645632
	ap = am
l:
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 2))) = h(E)
	bg = i(u(E) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+110)), 0, 1))) = b(bg)
	*I(p.Add(a, u(q))) = ap | bf&-131072
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2396, 4))) = 1867
	*I(p.Add(a, v(u(c))+2392)) = 513745
	cC = *J(p.Add(a, v(u(c))+2392))
	*J(p.Add(a, v(u(c))+48)) = cC
	aq = ae + 128
	Fn58611(m, aq, 0, c+48)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ar = Fn53755(m, c+1248, 8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = 128
	*J(p.Add(a, v(u(c))+2384)) = 12884901888
	*I(p.Add(a, v(u(c))+2396)) = 363
	*I(p.Add(a, v(u(c))+2392)) = 513745
	cD = *J(p.Add(a, v(u(c))+2392))
	*J(p.Add(a, v(u(c))+40)) = cD
	F = 0
	bj = Fn53750(m, c+2384, 18514668, 2, F, F, c+40, c+1248, F)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 1
	*B(p.Add(a, v(u(c))+2336)) = b(bl)
	*I(p.Add(a, v(u(c))+100)) = 1872
	*I(p.Add(a, v(u(c))+96)) = 513745
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 184, 4)))
	cE = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+32)) = cE
	Fn52839(m, 18410780, c+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+92)) = 1873
	*I(p.Add(a, v(u(c))+88)) = 513745
	cF = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+24)) = cF
	Fn52839(m, 18410812, c+24)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	G = *I(p.Add(a, k[40]))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	bq = *I(p.Add(a, u(G)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	as = 3
	if u(i(u(bq)>>1)+br*as+as) <= u(bp) {
		goto m
	}
	K = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(18410812), 4))), u(K))
	bs = base.AtomicLoad32_8u(m, K, i(18410840))
	if bs != 1 {
		goto n
	}
	at = 0
	base.AtomicStore32_8(m, at, i(18410840), at)
	bt = *I(p.Add(a, k[41]))
	Fn57688(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 0
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = bw + 1
n:
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(18410780), 4))), u(L))
	bx = base.AtomicLoad32_8u(m, L, i(18410808))
	if bx != 1 {
		goto o
	}
	au = 0
	base.AtomicStore32_8(m, au, i(18410808), au)
	by = *I(p.Add(a, k[43]))
	Fn57688(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = 0
	bB = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = bB + 1
o:
	Fn57561(m, c+1248)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
d:
	cx = Fn53157(m, c+112)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	cz = Fn53157(m, c+1248)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	z = z + 1
	goto g
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 2400
	return
b:
	return
a:
	cs = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = Fn53157(m, c+112)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	cv = Fn53157(m, c+1248)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto b
i:
	al = i(512) << (uint(ak) % 32)
	goto j
k:
	E = an | 131072
	ap = i(512) << (uint(ao) % 32) & 130048
	goto l
m:
	e = c + 112
	N = 1
	r = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = n
	av = c + 664
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(N)
	*I(p.Add(a, v(u(e))+1084)) = r
	*J(p.Add(a, v(u(e))+1076)) = n
	aw = c + 676
	*I(p.Add(a, v(u(e))+548)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c+672)), 0, 4))) = r
	*I(p.Add(a, u(av))) = aw
	bD = 556
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	bF = bE + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(bF))
	*J(p.Add(a, u(e))) = n
	ax = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = n
	*I(p.Add(a, v(u(e))+540)) = r
	*J(p.Add(a, v(u(e))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = r
	ay = c + 132
	*I(p.Add(a, v(u(e))+4)) = ay
	*I(p.Add(a, u(ax))) = ay
	bG = 12
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	bI = bH + N
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(bI))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = n
	*H(p.Add(a, v(u(e))+1088)) = h(r)
	*B(p.Add(a, v(u(e))+1090)) = b(r)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	bJ = 1
	*B(p.Add(a, v(u(c))+1200)) = b(bJ)
	t = Fn56604(m, c+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(18410812), 4))), u(O))
	bL = base.AtomicLoad32_8u(m, O, i(18410840))
	if bL != 1 {
		goto p
	}
	az = 0
	base.AtomicStore32_8(m, az, i(18410840), az)
	bM = *I(p.Add(a, k[41]))
	Fn57688(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = 0
	bP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = bP + 1
p:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 84, 4)))
	aA = 24
	aB = 65280
	aC = 8
	P = w<<(uint(aA)%32) | w&aB<<(uint(aC)%32) | (i(u(w)>>(uint(aC)%32))&aB | i(u(w)>>(uint(aA)%32)))
	if P == -1 {
		goto f
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 1))))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 89, 1))))
	if 37 < u(bQ<<8|bR) {
		goto f
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto e
f:
	bT = *I(p.Add(a, k[25]))
	if 37 < u((bT+-1)&(t+84)) {
		goto q
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto e
q:
	Fn57561(m, c+112)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Q = 0
	*B(p.Add(a, v(u(c))+2336)) = b(Q)
	Fn53320(m, bm+94, Q, P, Q, c+1248)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = P
	*I(p.Add(a, v(u(c))+80)) = 0
	bX = 1
	*B(p.Add(a, v(u(c))+2336)) = b(bX)
	*I(p.Add(a, v(u(c))+76)) = 1915
	*I(p.Add(a, v(u(c))+72)) = 513745
	cG = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+16)) = cG
	Fn52839(m, 18410812, c+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn56604(m, c+1248)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2396)) = 1925
	*I(p.Add(a, v(u(c))+2392)) = 513745
	cH = *J(p.Add(a, v(u(c))+2392))
	*J(p.Add(a, v(u(c))+8)) = cH
	R = 0
	b1 = Fn53750(m, c+80, 18514668, 2, R, R, c+8, c+1248, R)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aD = 74
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 184, 4)))
	Fn54504(m, bZ+aD, b3+aD, c+1248)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	S = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, S, i(18410780), 4))), u(S))
	b5 = base.AtomicLoad32_8u(m, S, i(18410808))
	if b5 != 1 {
		goto r
	}
	aE = 0
	base.AtomicStore32_8(m, aE, i(18410808), aE)
	b6 = *I(p.Add(a, k[43]))
	Fn57688(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	b9 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = b9 + 1
r:
	x = 0
	y = *I(p.Add(a, k[40]))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aF = -1
	*I(p.Add(a, v(u(y))+8)) = ca + aF
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	*I(p.Add(a, v(u(y))+16)) = cb + aF
	*I(p.Add(a, v(u(c))+2388)) = 1947
	*I(p.Add(a, v(u(c))+2384)) = 513745
	cc = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(c))+2392)) = cc
	cd = *I(p.Add(a, v(u(c))+84))
	ce = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(c))+2396)) = cd&(x-ce&131071) + 1
	cI = *J(p.Add(a, v(u(c))+2384))
	*J(p.Add(a, u(c))) = cI
	cf = Fn53750(m, c+2392, q, 2, x, x, c, c+1248, x)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 184, 4)))
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, T, i(18410812), 4))), u(T))
	ci = base.AtomicLoad32_8u(m, T, i(18410840))
	if ci != 1 {
		goto s
	}
	aG = 0
	base.AtomicStore32_8(m, aG, i(18410840), aG)
	cj = *I(p.Add(a, k[41]))
	Fn57688(m, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = 0
	cm = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = cm + 1
s:
	cn = *I(p.Add(a, v(u(c))+84))
	co = *I(p.Add(a, u(q)))
	aH = base.I32_rem_u_s(cn, co&131071)
	aI = 1
	aJ = ch + i(u(aH)>>(uint(aI)%32))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 94, 1))))
	Fn57541(m, aJ+94, i(j(i(8)<<(uint(aH<<2&4)%32))^j(i(-1)))&cp, aI, c+1248)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn57561(m, c+1248)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn56620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bl, bm, b, ao, ap, bn, bo, aq, h, ag, C, ar, as, at, au, av i
	var aw, D, bp, l, ax, d, bq, br, bs, bt, bu, bv, E, bw, bx, by i
	var ay, bz, bA, bB, az, aA, aB, F, G, K, L, ah, N, q, ai, aj i
	var e, aC, aD, aE, aF, aG, bC, bD, bE, bF, bG, bH, O, bI, bJ, bK i
	var aH, bL, bM, bN, aI, aJ, aK, ak, P, aL, aM, aN, bO, al, bP, am i
	var aO, f, g, aP, aQ, aR, aS, Q, bQ, n, bR, aT, R, c, r, s i
	var t, aU, w, bS, bT, bU, bV, bW, bX, T, bY, bZ, b0, aV, b1, b2 i
	var b3, U, V, W, X, x, y, b4, aW, aX, Y, an, z, b5, b6, aY i
	var aZ, a0, a1, b7, A, Z, b8, o, a2, b9, aa, a3, a4, a5, ab, a6 i
	var a7, a8, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, ac, a9 i
	var ba, bb, ad, bc, bd, be, cm, cn, co, cp, cq, cr, cs, ct, ae, bf i
	var bg, bh, af, bi, bj, bk, cu, cv, cw, cx, B i
	var cy j
	_, _, _, _, _, _, _, _, _ = bq, bw, bC, bI, bS, bY, cb, cn, cv
	bl = 0
	bm = m.G0
	b = bm - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = bl
	cy = *J(p.Add(a, base.MemoryEA(m, 0, 18514184, 8)))
	ao = *I(p.Add(a, k[25]))
	ap = ao + -1
	if l1&ap&-5 != 112 {
		h = l1
		ag = ao
		C = ap
		goto j
	}
	bn = Fn56618(m, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aq = *I(p.Add(a, k[25]))
	h = bn
	ag = aq
	C = aq + -1
j:
	ar = h & C
	switch ar + -99 {
	case 0, 2:
		goto k
	default:
		d = h
	}
l:
	if C&d&-5 == 112 {
		goto d
	}
	bq = Fn57956(m, 0, d, 1, b+92)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if bs != 1 {
		goto m
	}
	bt = Fn57956(m, 0, d, 2, b+92)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, v(u(b))+92))
	if bv != 4 {
		goto n
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d+bt)), 0, 4)))
	bw = Fn57956(m, 0, d, 1, b+92)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, v(u(b))+92))
	if by != 1 {
		goto o
	}
	ay = 0
	bz = Fn57956(m, ay, d, ay, b+92)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, v(u(b))+92))
	if bB != 4 {
		goto p
	}
	az = base.I32_wrap_i64(cy)
	aA = i(u(az) >> 2)
	aB = 8
	if u(aA) < u(aB) {
		goto q
	}
	F = aB
r:
	G = 24
	K = 65280
	L = 8
	ah = E<<(uint(G)%32) | E&K<<(uint(L)%32) | (i(u(E)>>(uint(L)%32))&K | i(u(E)>>(uint(G)%32)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d+bz)), 0, 4)))
	q = N<<(uint(G)%32) | N&K<<(uint(L)%32) | (i(u(N)>>(uint(L)%32))&K | i(u(N)>>(uint(G)%32)))
	ai = *I(p.Add(a, k[25]))
	if u(az) < 4 {
		f = d
		g = ai
		goto c
	}
	aj = 0
	e = d
	aC = aj
	aD = (ai + -1) & d
	aE = aj
	aF = aj
	aG = ai
s:
	switch aD + -99 {
	case 0, 2:
		f = e
		g = aG
		goto c
	default:
	}
	bC = Fn57956(m, 0, e, 1, b+92)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(b))+92))
	if bE != 1 {
		goto t
	}
	bF = Fn57956(m, 0, e, 2, b+92)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, v(u(b))+92))
	if bH != 4 {
		goto u
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e+bF)), 0, 4)))
	bI = Fn57956(m, 0, e, 1, b+92)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, v(u(b))+92))
	if bK != 1 {
		goto v
	}
	aH = 0
	bL = Fn57956(m, aH, e, aH, b+92)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(b))+92))
	if bN != 4 {
		goto w
	}
	aI = 24
	aJ = 65280
	aK = 8
	ak = O<<(uint(aI)%32) | O&aJ<<(uint(aK)%32) | (i(u(O)>>(uint(aK)%32))&aJ | i(u(O)>>(uint(aI)%32)))
	if 7 < u(ak^ah) {
		goto x
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e+bL)), 0, 4)))
	aL = 24
	aM = 65280
	aN = 8
	if P<<(uint(aL)%32)|P&aM<<(uint(aN)%32)|(i(u(P)>>(uint(aN)%32))&aM|i(u(P)>>(uint(aL)%32))) == q {
		goto y
	}
x:
	bO = *I(p.Add(a, k[25]))
	f = e
	g = bO
c:
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	aQ = 8
	aR = aP<<(uint(aQ)%32) | i(u(aP)>>(uint(aQ)%32))
	aS = aR & 65535
	Q = f & (0 - g)
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 42, 1))))
	if -1 < bQ {
		n = aS
		goto e
	}
	if aR&65535 != 0 {
		goto z
	}
	n = 0
e:
	if u(g) <= u(n) {
		goto A
	}
	bR = *I(p.Add(a, u(l4)))
	if u(F) <= u(bR) {
		goto d
	}
	if n != 0 {
		goto B
	}
	aT = 0
C:
	R = 0
	c = aT
	r = R
	s = R
	t = R
	aU = g
	w = R
D:
	if (aU+-1)&c&-5 == 112 {
		x = 0
		y = 1
		goto E
	}
	bS = Fn57956(m, 0, c, 1, b+92)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, v(u(b))+92))
	if bU != 1 {
		goto F
	}
	bV = Fn57956(m, 0, c, 2, b+92)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *I(p.Add(a, v(u(b))+92))
	if bX != 4 {
		goto G
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+bV)), 0, 4)))
	bY = Fn57956(m, 0, c, 1, b+92)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, v(u(b))+92))
	if b0 != 1 {
		goto H
	}
	aV = 0
	b1 = Fn57956(m, aV, c, aV, b+92)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *I(p.Add(a, v(u(b))+92))
	if b3 != 4 {
		goto I
	}
	U = 24
	V = 65280
	W = 8
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c+b1)), 0, 4)))
	x = X<<(uint(U)%32) | X&V<<(uint(W)%32) | (i(u(X)>>(uint(W)%32))&V | i(u(X)>>(uint(U)%32)))
	y = T<<(uint(U)%32) | T&V<<(uint(W)%32) | (i(u(T)>>(uint(W)%32))&V | i(u(T)>>(uint(U)%32)))
E:
	if t|r == 0 {
		an = s
		z = w
		goto f
	}
	if base.B2i32(y == r)&base.B2i32(x == t) != 0 {
		an = s
		z = w
		goto f
	}
	if l0 != 0 {
		goto g
	}
	if r != ah {
		goto J
	}
	if t == q {
		goto g
	}
J:
	b4 = *I(p.Add(a, k[25]))
	if u(s) <= u(i(u(b4*12)>>7)) {
		Y = w
		goto K
	}
g:
	aW = *I(p.Add(a, u(l4)))
	aX = aW << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+aX)), 0, 4))) = t
	*I(p.Add(a, u(l4))) = aW + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+aX)), 0, 4))) = r
	Y = w + s
K:
	if x != q {
		B = Y
		goto b
	}
	if 7 < u(y^ah) {
		B = Y
		goto b
	}
	an = 0
	z = Y
f:
	if y != 1 {
		goto L
	}
	if x == 0 {
		B = z
		goto b
	}
L:
	b5 = Fn56608(m, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	aZ = 8
	a0 = aY<<(uint(aZ)%32) | i(u(aY)>>(uint(aZ)%32))
	a1 = a0 & 65535
	b7 = 0
	A = *I(p.Add(a, k[25]))
	Z = (b7 - A) & c
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z)), 42, 1))))
	if -1 < b8 {
		o = a1
		goto h
	}
	if a0&65535 != 0 {
		goto M
	}
	o = 0
h:
	if u(A) <= u(o) {
		goto N
	}
	if o != 0 {
		goto O
	}
	a2 = 0
P:
	b9 = *I(p.Add(a, u(l4)))
	if u(b9) < u(F) {
		c = a2
		r = y
		s = b5 + an
		t = x
		aU = A
		w = z
		goto D
	}
	B = z
b:
	m.G0 = b + 96
	return B
a:
	return 0
d:
	B = 0
	goto b
N:
	ae = *I(p.Add(a, v(u(Z))+34))
	bf = 24
	bg = 65280
	bh = 8
	af = *I(p.Add(a, v(u(Z))+4))
	bi = 24
	bj = 65280
	bk = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = af<<(uint(bi)%32) | af&bj<<(uint(bk)%32) | (i(u(af)>>(uint(bk)%32))&bj | i(u(af)>>(uint(bi)%32)))
	*I(p.Add(a, v(u(b))+12)) = ae<<(uint(bf)%32) | ae&bg<<(uint(bh)%32) | (i(u(ae)>>(uint(bh)%32))&bg | i(u(ae)>>(uint(bf)%32)))
	*I(p.Add(a, u(b))) = o
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = (A + -1) & c
	cu = *I(p.Add(a, k[26]))
	cv = Fn9386(m, cu, 1557723, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn58989(m, 1056917, 513745, 1069)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn58989(m, 1076434, 513745, 1065)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn58989(m, 1056917, 513745, 1038)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn58989(m, 1076434, 513745, 1034)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ac = *I(p.Add(a, v(u(Q))+34))
	a9 = 24
	ba = 65280
	bb = 8
	ad = *I(p.Add(a, v(u(Q))+4))
	bc = 24
	bd = 65280
	be = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = ad<<(uint(bc)%32) | ad&bd<<(uint(be)%32) | (i(u(ad)>>(uint(be)%32))&bd | i(u(ad)>>(uint(bc)%32)))
	*I(p.Add(a, v(u(b))+44)) = ac<<(uint(a9)%32) | ac&ba<<(uint(bb)%32) | (i(u(ac)>>(uint(bb)%32))&ba | i(u(ac)>>(uint(a9)%32)))
	*I(p.Add(a, v(u(b))+40)) = f
	*I(p.Add(a, v(u(b))+36)) = f & (g + -1)
	*I(p.Add(a, v(u(b))+32)) = n
	cm = *I(p.Add(a, k[26]))
	cn = Fn9386(m, cm, 1557723, b+32)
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
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn58989(m, 1056917, 513745, 1069)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 1076434, 513745, 1065)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 1056917, 513745, 1038)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn58989(m, 1076434, 513745, 1034)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 1056917, 513745, 1069)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1076434, 513745, 1065)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1056917, 513745, 1038)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 1076434, 513745, 1034)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aa = *I(p.Add(a, v(u(D))+34))
	a3 = 24
	a4 = 65280
	a5 = 8
	ab = *I(p.Add(a, v(u(D))+4))
	a6 = 24
	a7 = 65280
	a8 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = ab<<(uint(a6)%32) | ab&a7<<(uint(a8)%32) | (i(u(ab)>>(uint(a8)%32))&a7 | i(u(ab)>>(uint(a6)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = aa<<(uint(a3)%32) | aa&a4<<(uint(a5)%32) | (i(u(aa)>>(uint(a5)%32))&a4 | i(u(aa)>>(uint(a3)%32)))
	*I(p.Add(a, v(u(b))+72)) = h
	*I(p.Add(a, v(u(b))+68)) = ar
	*I(p.Add(a, v(u(b))+64)) = l
	ca = *I(p.Add(a, k[26]))
	cb = Fn9386(m, ca, 1557723, b+64)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-2)), 0, 2))))
	at = 8
	au = as<<(uint(at)%32) | i(u(as)>>(uint(at)%32))
	av = au & 65535
	aw = 0
	D = h & (aw - ag)
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 42, 1))))
	if bp <= -1 {
		goto R
	}
	l = av
i:
	if u(ag) <= u(l) {
		goto Q
	}
	if l != 0 {
		goto S
	}
	ax = 0
T:
	d = ax
	goto l
R:
	if au&65535 == 0 {
		l = aw
		goto i
	}
	l = C & (h + av)
	goto i
S:
	ax = D + l
	goto T
q:
	F = aA
	goto r
U:
	f = al
	g = am
	goto c
y:
	al = Fn56618(m, e)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	am = *I(p.Add(a, k[25]))
	aO = aC + (base.B2i32(q != aE) | base.B2i32(ak != aF))
	if u(aO) < u(F) {
		e = al
		aC = aO
		aD = al & (am + -1)
		aE = q
		aF = ak
		aG = am
		goto s
	}
	goto U
z:
	n = (g + -1) & (f + aS)
	goto e
B:
	aT = Q + n
	goto C
M:
	o = (A + -1) & (c + a1)
	goto h
O:
	a2 = Z + o
	goto P
}
func Fn58501(m *base.Module) {
	var h u
	a := m.M
	var aV, c, l, S, T, aW, n, aX, f, o, W, X, Y, Z, aY, aZ i
	var q, a0, aa, a1, ab, a2, ac, ad, a3, r, s, ae, d, af, a4, t i
	var ag, a5, a6, a7, w, a8, a9, ba, bb, bc, bd, ah, be, bf, g, bg i
	var bh, bi, bj, bk, bl, bm, x, bn, bo, bp, ai, bq, aj, br, bs, bt i
	var e, bu, bv, bw, bx, by, bz, bA, bB, bC, ak, bD, bE, bF, bG, bH i
	var bI, bJ, bK, bL, bM, y, bN, al, bO, bP, z, am, bQ, an, ao, bR i
	var A, ap, bS, aq, ar, bT, C, as, bU, at, au, bV, D, av, bW, aw i
	var ax, bX, E, ay, bY, az, aA, bZ, F, aB, b0, aC, aD, b1, G, aE i
	var b2, aF, aG, b3, H, aH, b4, aI, aJ, b5, K, aK, b6, aL, aM, b7 i
	var L, aN, b8, aO, aP, b9, ca, cb, cc, cd, ce, N, O, P, aQ, Q i
	var cf, cg, ch, ci, cj, aR, ck, aS, cl, R, cm, aT, cn, co, cp, cq i
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG j
	var aU, cH, cI, cJ j
	_, _, _, _, _ = aY, a6, bO, ci, cp
	aV = m.G0
	c = aV - 4240
	m.G0 = c
	base.MemoryFill(m, c+32, i(0), i(4096))
	l = 56
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32+l)), 0, 8))) = 0
	S = l + 64
	if S != 4152 {
		l = S
		goto b
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4128, 4))) = T
	base.MemoryFill(m, c+4136, i(0), i(40))
	Fn53698(m, c+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	n = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if aX == n {
		r = T
		s = n
		ae = n
		goto c
	}
	f = 0
	o = 8880
	W = f
	X = f
	Y = f
	Z = f
d:
	h++
	if h&8191 == 0 {
		base.SpinRelax()
	}
	aY = 0
	aZ = *I(p.Add(a, k[44]))
	q = aZ + o
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+136, i(0), 4)))))
	aa = a0 + W
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+72, i(0), 4)))))
	ab = a1 + X
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	ac = a2 + Y
	ad = Z + 1
	a3 = *I(p.Add(a, k[45]))
	if u(ad) < u(a3) {
		o = o + 9120
		W = aa
		X = ab
		Y = ac
		Z = ad
		goto d
	}
	r = aa
	s = ab
	ae = ac
c:
	d = c + 20
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = af
	a4 = *I(p.Add(a, k[45]))
	if a4 == af {
		goto e
	}
	t = 9036
	ag = 0
f:
	h++
	if h&8191 == 0 {
		base.SpinRelax()
	}
	a5 = *I(p.Add(a, u(d)))
	a6 = 0
	a7 = *I(p.Add(a, k[44]))
	w = a7 + t
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[46]))), 0, 4)))
	*I(p.Add(a, u(d))) = a5 + a8
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[47]))), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = ba + bb
	bc = *I(p.Add(a, v(u(d))+4))
	bd = *I(p.Add(a, k[25]))
	*I(p.Add(a, v(u(d))+4)) = bc + a9*bd
	ah = ag + 1
	be = *I(p.Add(a, k[45]))
	if u(ah) < u(be) {
		t = t + 9120
		ag = ah
		goto f
	}
e:
	*I(p.Add(a, v(u(c))+16)) = 1588
	*I(p.Add(a, v(u(c))+12)) = 503904
	cr = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, u(c))) = cr
	Fn52839(m, 18459444, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	g = 0
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(18424832), 4)))))
	*I(p.Add(a, k[48])) = bg
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(18424836), 4)))))
	*I(p.Add(a, k[49])) = bh
	cs = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(18411776), 8)))))
	ct = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(18405936), 8)))))
	cu = cs + ct
	*U(p.Add(a, k[50])) = u(cu)
	bi = *I(p.Add(a, k[51]))
	*I(p.Add(a, k[52])) = bi
	bj = *I(p.Add(a, k[53]))
	*I(p.Add(a, k[54])) = bj
	bk = *I(p.Add(a, k[55]))
	*I(p.Add(a, k[56])) = bk
	bl = *I(p.Add(a, k[57]))
	*I(p.Add(a, k[58])) = bl
	bm = *I(p.Add(a, k[59]))
	*I(p.Add(a, k[60])) = bm
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4232, 8))) = 0
	*I(p.Add(a, v(u(c))+v(k[61]))) = 11152768
	*I(p.Add(a, v(u(c))+v(k[62]))) = 23100
	*I(p.Add(a, v(u(c))+v(k[63]))) = c + 4232
	x = 56
g:
	cv = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c+32+x, i(0), 8)))))
	bn = *I(p.Add(a, v(u(c))+v(k[62])))
	m.T0[bn].(func(*base.Module, i, j))(m, c+4216, cv)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto h
	}
	ai = x + 64
	if ai != 4152 {
		x = ai
		goto g
	}
	bq = *I(p.Add(a, v(u(c))+v(k[61])))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 4, 4)))
	if aj == 0 {
		goto i
	}
	br = *I(p.Add(a, v(u(c))+v(k[63])))
	m.T0[aj].(func(*base.Module, i))(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto j
	}
i:
	e = 0
	cw = *J(p.Add(a, v(u(c))+v(k[64])))
	*U(p.Add(a, k[65])) = u(cw)
	bu = *I(p.Add(a, k[66]))
	*I(p.Add(a, k[67])) = bu
	bv = *I(p.Add(a, k[68]))
	*I(p.Add(a, k[69])) = bv
	bw = *I(p.Add(a, k[70]))
	*I(p.Add(a, k[71])) = bw
	bx = *I(p.Add(a, k[72]))
	*I(p.Add(a, k[73])) = bx
	cx = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4160), 8)))))
	*U(p.Add(a, k[74])) = u(cx)
	cy = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4168), 8)))))
	*U(p.Add(a, k[75])) = u(cy)
	*I(p.Add(a, k[76])) = r
	*I(p.Add(a, k[77])) = ae
	*I(p.Add(a, k[78])) = s
	cz = *J(p.Add(a, v(u(c))+v(k[79])))
	*U(p.Add(a, k[80])) = u(cz)
	by = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, k[81])) = by
	bz = *I(p.Add(a, v(u(c))+24))
	bA = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, k[82])) = bz + bA
	bB = *I(p.Add(a, k[83]))
	bC = *I(p.Add(a, k[25]))
	ak = base.I32_div_u_s(bB, bC)
	*I(p.Add(a, k[84])) = ak
	*I(p.Add(a, k[85])) = ak - (s + r)
	bD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(18406544), 4)))))
	*I(p.Add(a, k[86])) = bD
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(18406548), 4)))))
	*I(p.Add(a, k[87])) = bE
	bF = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[88])) = bF
	bG = *I(p.Add(a, k[89]))
	*I(p.Add(a, k[90])) = bG
	cA = *J(p.Add(a, k[91]))
	*J(p.Add(a, k[92])) = cA
	cB = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(18411768), 8)))))
	*U(p.Add(a, k[93])) = u(cB)
	cC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, e, i(18411776), 8)))))
	*U(p.Add(a, k[94])) = u(cC)
	bH = *I(p.Add(a, k[95]))
	*I(p.Add(a, k[96])) = bH
	bI = *I(p.Add(a, k[97]))
	*I(p.Add(a, k[98])) = bI
	bJ = *I(p.Add(a, k[99]))
	*I(p.Add(a, k[100])) = bJ
	bK = *I(p.Add(a, k[101]))
	*I(p.Add(a, k[102])) = bK
	bL = *I(p.Add(a, k[103]))
	*I(p.Add(a, k[104])) = bL
	cD = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4152), 8)))))
	*U(p.Add(a, k[105])) = u(cD)
	cE = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4136), 8)))))
	*U(p.Add(a, k[106])) = u(cE)
	cF = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(4144), 8)))))
	*U(p.Add(a, k[107])) = u(cF)
	bM = i(*B(p.Add(a, k[108])))
	*B(p.Add(a, k[109])) = b(bM)
	y = *I(p.Add(a, k[110]))
	*I(p.Add(a, k[111])) = y
	bN = *I(p.Add(a, k[112]))
	*I(p.Add(a, k[113])) = bN
	cG = *J(p.Add(a, k[114]))
	aU = base.I64_div_s(cG, j(1000))
	*J(p.Add(a, k[115])) = aU
	if y == e {
		al = e
		goto k
	}
	cH = base.I64_div_s(aU, base.I64_extend_i32_u(y))
	al = base.I32_wrap_i64(cH)
k:
	bO = 0
	*I(p.Add(a, k[116])) = al
	bP = *I(p.Add(a, k[117]))
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(bP)), 98536, 8)))
	cJ = base.I64_div_s(cI, j(1000000))
	*U(p.Add(a, k[118])) = u(cJ)
	z = 2196
	am = e
l:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[119]))), 0, 4)))
	an = bQ + am
	ao = z + 64
	if ao != 6292 {
		z = ao
		am = an
		goto l
	}
	bR = 0
	*I(p.Add(a, k[120])) = an
	A = 14688
	ap = bR
m:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[119]))), 0, 4)))
	aq = bS + ap
	ar = A + 64
	if ar != 18784 {
		A = ar
		ap = aq
		goto m
	}
	bT = 0
	*I(p.Add(a, k[121])) = aq
	C = 6360
	as = bT
n:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[119]))), 0, 4)))
	at = bU + as
	au = C + 64
	if au != 10456 {
		C = au
		as = at
		goto n
	}
	bV = 0
	*I(p.Add(a, k[122])) = at
	D = 10524
	av = bV
o:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[119]))), 0, 4)))
	aw = bW + av
	ax = D + 64
	if ax != 14620 {
		D = ax
		av = aw
		goto o
	}
	bX = 0
	*I(p.Add(a, k[123])) = aw
	E = 18852
	ay = bX
p:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(k[119]))), 0, 4)))
	az = bY + ay
	aA = E + 64
	if aA != 22948 {
		E = aA
		ay = az
		goto p
	}
	bZ = 0
	*I(p.Add(a, k[124])) = az
	F = 31344
	aB = bZ
q:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(F+i(k[119]))), 0, 4)))
	aC = b0 + aB
	aD = F + 64
	if aD != 35440 {
		F = aD
		aB = aC
		goto q
	}
	b1 = 0
	*I(p.Add(a, k[125])) = aC
	G = 23016
	aE = b1
r:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[119]))), 0, 4)))
	aF = b2 + aE
	aG = G + 64
	if aG != 27112 {
		G = aG
		aE = aF
		goto r
	}
	b3 = 0
	*I(p.Add(a, k[126])) = aF
	H = 27180
	aH = b3
s:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[119]))), 0, 4)))
	aI = b4 + aH
	aJ = H + 64
	if aJ != 31276 {
		H = aJ
		aH = aI
		goto s
	}
	b5 = 0
	*I(p.Add(a, k[127])) = aI
	K = 35508
	aK = b5
t:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(k[119]))), 0, 4)))
	aL = b6 + aK
	aM = K + 64
	if aM != 39604 {
		K = aM
		aK = aL
		goto t
	}
	b7 = 0
	*I(p.Add(a, k[128])) = aL
	L = 39672
	aN = b7
u:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[119]))), 0, 4)))
	aO = b8 + aN
	aP = L + 64
	if aP != 43768 {
		L = aP
		aN = aO
		goto u
	}
	b9 = 0
	*I(p.Add(a, k[129])) = aO
	ca = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b9, i(18405944), 4)))))
	*I(p.Add(a, k[130])) = ca
	*I(p.Add(a, k[131])) = 2
	cb = *I(p.Add(a, k[132]))
	*I(p.Add(a, k[133])) = cb
	cc = *I(p.Add(a, base.MemoryEA(m, 0, 18516456, 4)))
	Fn52827(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 0
	N = *I(p.Add(a, k[134]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	P = *I(p.Add(a, u(N)))
	aQ = (O - P) >> 2
	*I(p.Add(a, k[135])) = aQ
	*I(p.Add(a, k[136])) = aQ + -2
	*I(p.Add(a, k[137])) = ce
	if O == P {
		aS = N
		goto v
	}
	Q = P
w:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	cg = Fn53145(m, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto x
	}
	ci = 0
	cj = *I(p.Add(a, k[137]))
	*I(p.Add(a, k[137])) = cj + 1
x:
	aR = Q + 4
	if aR != O {
		Q = aR
		goto w
	}
	ck = *I(p.Add(a, k[134]))
	aS = ck
v:
	Fn52836(m, aS)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	R = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, R, i(18459444), 4))), u(R))
	cm = base.AtomicLoad32_8u(m, R, i(18459472))
	if cm != 1 {
		goto y
	}
	aT = 0
	base.AtomicStore32_8(m, aT, i(18459472), aT)
	cn = *I(p.Add(a, k[138]))
	Fn57688(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 0
	cq = *I(p.Add(a, k[32]))
	*I(p.Add(a, k[32])) = cq + 1
y:
	m.G0 = c + 4240
	return
a:
	return
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var a5, aE, ad, a6, a7, K, dc, dd, a8, de, df, a9, aF, dg, ae, ba i
	var o, w, dh, di, dj, dk, dl, dm, dn, af, do, bb, x, bc, dp, dq i
	var dr, ds, aG, aH, aI, bd, aJ, be, dt, bf, du, dv, bg, bh, dw, q i
	var g, bi, f, dx, r, d, y, bj, bk, dy, dz, bl, bm, L, bn, z i
	var dA, dB, ag, dC, bo, dD, bp, bq, aK, br, bs, dE, aL, bt, bu, dF i
	var bv, dG, bw, bx, by, bz, N, c, O, e, dH, dI, bA, dJ, dK, dL i
	var dM, aM, aN, bB, A, dN, bC, dO, dP, bD, bE, bF, P, dQ, dR, dS i
	var bG, dT, ah, ai, bH, dU, bI, dV, dW, bJ, bK, dX, aj, dY, dZ, d0 i
	var d1, d2, d3, bL, d4, d5, d6, d7, aO, aP, bM, C, d8, bN, d9, ea i
	var bO, bP, bQ, Q, eb, ec, ed, bR, ee, ak, al, bS, ef, bT, eg, eh i
	var bU, bV, ei, am, ej, ek, bW, el, bX, bY, em, en, eo, ep, bZ, D i
	var eq, b0, er, es, b1, b2, b3, R, et, eu, ev, b4, ew, an, ao, b5 i
	var ex, b6, ey, ez, b7, b8, eA, ap, b9, S, ca, eB, eC, cb, cc, U i
	var eD, eE, eF, cd, eG, aq, ar, eH, eI, eJ, ce, eK, eL, V, aQ, cf i
	var cg, ch, E, eM, ci, eN, eO, cj, ck, cl, W, eP, eQ, eR, cm, eS i
	var as, at, cn, eT, co, eU, eV, cp, cq, eW, au, aR, cr, eX, eY, cs i
	var eZ, e0, ct, e1, e2, e3, e4, e5, cu, X, cv, av, e6, cw, e7, j i
	var s, cx, aw, Y, e8, e9, cy, cz, Z, fa, fb, ax, fc, cA, fd, cB i
	var cC, aS, cD, cE, fe, aT, cF, cG, ff, cH, fg, cI, fh, ay, aa, fi i
	var F, cJ, cK, fj, fk, fl, fm, cL, h, fn, fo, fp, az, ab, cM, fq i
	var fr, fs, G, cN, cO, ac, ft, fu, aA, fv, cP, fw, cQ, cR, aU, cS i
	var cT, fx, aV, cU, cV, fy, cW, fz, cX, cY, aW, fA, aX, aY, aZ, fB i
	var cZ, J, c0, fC, fD, fE, fF, a0, a1, c1, k, fG, fH, fI, fJ, fK i
	var fL, c2, a2, fM, fN, c3, c4, aB, c5, a3, a4, fO, fP, c6, c7, c8 i
	var fQ, fR, fS, c9, aC, l, n, aD, da, t, db, fT, fU i
	_, _, _ = dc, fK, fT
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 2))))
	if l2 != 0 {
		q = l1
		g = l2
		goto g
	}
	aE = 0
U:
	ad = aE + 2
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+aE)), 0, 2))))
	if a6 == 0 {
		goto V
	}
	if u(a6) < u(a5&65535) {
		aE = ad
		goto U
	}
V:
	a7 = l1 + ad
	K = a7 + -2
	if l4 == 0 {
		goto G
	}
	if ad == 2 {
		goto G
	}
	dc = Fn59639(m, l5, l1, K, l6)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
G:
	a8 = 0
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if a8 < de {
		t = a8
		goto d
	}
	df = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	if df == 0 {
		ae = K
		goto W
	}
	a9 = K
X:
	aF = a9 + 2
	dg = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	if dg != 0 {
		a9 = aF
		goto X
	}
	ae = aF
W:
	if ad == 2 {
		q = l1
		g = ae
		goto g
	}
	ba = a7 + -4
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 2))))
	if o&-1024 == 55296 {
		bb = 1
		goto Y
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if 65535 < u(o) {
		goto Z
	}
	di = *I(p.Add(a, u(w)))
	dj = i(*H(p.Add(a, base.MemoryEA(m, v(u(di+i(u(o)>>5)&134217726)), 0, 2))))
	af = o&63 + dj
h:
	do = i(*H(p.Add(a, base.MemoryEA(m, v(u(dh+af<<1)), 0, 2))))
	bb = do
Y:
	x = bb & 65535
	bc = 0
	if x&1 == bc {
		aG = bc
		goto i
	}
	if x != 1 {
		goto aa
	}
	aH = 1
H:
	if aH == 0 {
		goto ab
	}
	q = K
	g = ae
g:
	if q != g {
		goto ac
	}
	aD = q
I:
	da = 1
	if l4 == 0 {
		t = da
		goto d
	}
	if aD != g {
		db = aD
		goto J
	}
	t = da
d:
	return t
b:
	return 1
J:
	fT = Fn59639(m, l5, db, g, l6)
	a = m.M
	fU = m.ExcPending
	if fU == 0 {
		goto b
	}
a:
	return 0
ab:
	aI = 1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	aJ = *I(p.Add(a, v(u(l5))+8))
	if (bd-aJ)>>(uint(aI)%32) <= aI {
		goto ad
	}
	be = bd - 2
	*I(p.Add(a, v(u(l5))+16)) = be
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, v(u(l5))+20)) = dt + aI
	bh = be
ae:
	*I(p.Add(a, v(u(l5))+12)) = bh
	dw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 1))) = b(dw)
	q = ba
	g = ae
	goto g
Z:
	if 1114111 < u(o) {
		goto af
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if o < dk {
		goto ag
	}
	dl = *I(p.Add(a, v(u(w))+12))
	af = dl + -2
	goto h
af:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	af = dn + -1
	goto h
ag:
	dm = Fn60021(m, w, o)
	a = m.M
	af = dm
	goto h
i:
	aH = aG
	goto H
aa:
	if l3 == 0 {
		aG = 1
		goto i
	}
	dp = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if u(x) < u(dp) {
		goto ah
	}
	dq = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 2))))
	if !(u(dq&65535) <= u(x)) {
		aH = base.B2i32(u(x&6) < 3)
		goto H
	}
ah:
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	ds = i(*H(p.Add(a, base.MemoryEA(m, v(u(dr+x&65534)), 0, 2))))
	aG = base.B2i32(u(ds) < 512)
	goto i
ad:
	*I(p.Add(a, v(u(l5))+16)) = aJ
	bf = *I(p.Add(a, v(u(l5))+4))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 12, 4)))
	dv = i(*H(p.Add(a, v(u(bf))+4)))
	if dv&2 != 0 {
		goto ai
	}
	bg = du
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))) = bg
	bh = aJ
	goto ae
ai:
	bg = 29
	goto aj
ac:
	bi = q
	f = q
ak:
	dx = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 2))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = bi
al:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if u(y) < u(a5&65535) {
		goto am
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bk = 1
	dy = *I(p.Add(a, u(r)))
	dz = i(*H(p.Add(a, base.MemoryEA(m, v(u(dy+i(u(y)>>5)&2046)), 0, 2))))
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj+y&63<<(uint(bk)%32)+dz<<(uint(bk)%32))), 0, 2))))
	bm = dx & 65535
	if u(bm) <= u(bl) {
		goto an
	}
am:
	N = d + 2
j:
	if N != g {
		d = N
		goto al
	}
	aD = f
	goto I
ao:
	return 0
K:
	dH = i(*H(p.Add(a, v(u(l0))+26)))
	if u(dH) <= u(e) {
		goto ap
	}
	if l4 == 0 {
		goto f
	}
	dI = i(*H(p.Add(a, v(u(l0))+22)))
	if u(e) < u(dI) {
		goto aq
	}
	bA = 0
	if e&1 == bA {
		aM = bA
		goto k
	}
	if e != 1 {
		goto ar
	}
	aN = 1
L:
	if aN != 0 {
		goto as
	}
	bB = 1
	if c == g {
		aj = bB
		goto l
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	dN = i(*H(p.Add(a, v(u(l0))+6)))
	if u(A) < u(dN) {
		aj = bB
		goto l
	}
	if A&63488 == 55296 {
		goto at
	}
	bC = *I(p.Add(a, v(u(l0))+32))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	dP = i(*H(p.Add(a, base.MemoryEA(m, v(u(dO+i(u(A)>>5)&2046)), 0, 2))))
	ah = bC
	ai = A&63 + dP
m:
	bH = 1
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	bI = i(*H(p.Add(a, base.MemoryEA(m, v(u(dU+ai<<(uint(bH)%32))), 0, 2))))
	dV = i(*H(p.Add(a, v(u(l0))+18)))
	if u(bI) < u(dV) {
		aj = bH
		goto l
	}
	dW = i(*H(p.Add(a, v(u(l0))+22)))
	bJ = 65535
	bK = bI & bJ
	dX = i(*H(p.Add(a, v(u(l0))+26)))
	aj = base.B2i32(u(dW) <= u(bK)) & base.B2i32(u(bK) < u(dX&bJ))
l:
	if aj == 0 {
		h = c
		goto c
	}
as:
	if f == d {
		goto au
	}
	dY = Fn59639(m, l5, f, d, l6)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto b
	}
au:
	d0 = i(*H(p.Add(a, v(u(l0))+24)))
	d1 = Fn59637(m, l5, O+i(u(e)>>3)-d0, 0, l6)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		goto b
	}
	l = c
	n = c
e:
	if l == g {
		aD = n
		goto I
	}
	bi = l
	f = n
	goto ak
an:
	L = d + 2
	if y&64512 != 55296 {
		c = L
		O = y
		e = bl
		goto K
	}
	if L == g {
		N = L
		goto j
	}
	bn = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	if bn&64512 != 56320 {
		N = L
		goto j
	}
	z = y<<10 + bn + -56613888
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if z < dA {
		goto av
	}
	dB = *I(p.Add(a, v(u(r))+12))
	bx = dB + -2
aw:
	by = d + 4
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj+bx<<1)), 0, 2))))
	if u(bm) <= u(bz) {
		c = by
		O = z
		e = bz
		goto K
	}
	N = by
	goto j
av:
	ag = *I(p.Add(a, u(r)))
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 22, 1))))
	if dC != 0 {
		goto ax
	}
	bo = 2040
ay:
	dD = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag+z>>14<<1+bo)), 0, 2))))
	bp = i(*T(p.Add(a, base.MemoryEA(m, v(u(ag+i(u(z)>>8)&62+dD<<1)), 0, 2))))
	bq = bp & 65535
	aK = i(u(z) >> 4)
	br = aK & 31
	if bp < 0 {
		goto az
	}
	bs = 1
	dE = i(*H(p.Add(a, base.MemoryEA(m, v(u(ag+br<<(uint(bs)%32)+bq<<(uint(bs)%32))), 0, 2))))
	bw = dE
aA:
	bx = bw + z&15
	goto aw
ax:
	bo = 128
	goto ay
az:
	aL = 1
	bt = 2
	bu = ag + bq&32767<<(uint(aL)%32) + aK&24<<(uint(aL)%32) + i(u(br)>>(uint(bt)%32))&6
	dF = i(*H(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 2))))
	bv = aK & 7 << (uint(aL) % 32)
	dG = i(*H(p.Add(a, base.MemoryEA(m, v(u(bu+bv)), 2, 2))))
	bw = dF<<(uint(bv+bt)%32)&196608 | dG
	goto aA
f:
	goto ao
n:
	l = aC
	n = aC
	goto e
c:
	if f == d {
		k = d
		goto o
	}
	fn = i(*H(p.Add(a, v(u(l0))+18)))
	if u(e) < u(fn&65535) {
		k = d
		goto o
	}
	fo = i(*H(p.Add(a, v(u(l0))+22)))
	if u(e) < u(fo) {
		goto aB
	}
	fp = i(*H(p.Add(a, v(u(l0))+26)))
	if u(e) < u(fp&65535) {
		k = d
		goto o
	}
aB:
	az = d + -2
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))))
	if ab&63488 == 55296 {
		goto aC
	}
	cM = *I(p.Add(a, v(u(l0))+32))
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	fr = i(*H(p.Add(a, base.MemoryEA(m, v(u(fq+i(u(ab)>>5)&2046)), 0, 2))))
	aX = ab&63 + fr
	aY = cM
	aZ = az
M:
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	cZ = 1
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(fB+aX<<(uint(cZ)%32))), 0, 2))))
	c0 = 0
	if J&cZ == c0 {
		a0 = c0
		goto p
	}
	if J != 1 {
		goto aD
	}
	a1 = 1
N:
	if a1 != 0 {
		goto aE
	}
	c1 = aZ
aF:
	k = c1
o:
	if l4 == 0 {
		goto O
	}
	if f == k {
		goto O
	}
	fG = Fn59639(m, l5, f, k, l6)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		goto b
	}
O:
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	fK = Fn59654(m, l0, k, h, 0, l3, l5, l6)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	c2 = 1
	a2 = Fn59654(m, l0, h, g, c2, l3, l5, l6)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if 0 < fN {
		t = c2
		goto d
	}
	Fn59668(m, l0, l5, (fJ-fI)>>1, l3)
	a = m.M
	if l4 != 0 {
		aC = a2
		goto n
	}
	c3 = 0
	c4 = *I(p.Add(a, v(u(l5))+16))
	aB = *I(p.Add(a, v(u(l5))+8))
	c5 = c4 - aB
	if c5 != a2-k {
		t = c3
		goto d
	}
	if c5 < 1 {
		goto aG
	}
	a3 = aB
	a4 = k
aH:
	fO = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 2))))
	fP = i(*H(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 2))))
	if fO != fP {
		t = c3
		goto d
	}
	c6 = 2
	c7 = a3 + c6
	if u(c7) < u(c4) {
		a3 = c7
		a4 = a4 + c6
		goto aH
	}
aG:
	*I(p.Add(a, v(u(l5))+12)) = aB
	*I(p.Add(a, v(u(l5))+16)) = aB
	c8 = *I(p.Add(a, v(u(l5))+4))
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 12, 4)))
	fR = i(*H(p.Add(a, v(u(c8))+4)))
	fS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 24, 1))) = b(fS)
	if fR&2 != 0 {
		goto aI
	}
	c9 = fQ
aJ:
	*I(p.Add(a, v(u(l5))+20)) = c9
	aC = a2
	goto n
ap:
	if e != 65024 {
		goto P
	}
	if f == d {
		goto P
	}
	V = d + -2
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	if 4518 < u(O) {
		goto aK
	}
	cf = aQ + -4352
	if 18 < u(cf&65535) {
		h = c
		goto c
	}
	if l4 == 0 {
		goto f
	}
	if c == g {
		goto Q
	}
	cg = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if 26 < u((cg+-4520)&65535) {
		goto Q
	}
	aR = c + 2
	cr = cg + -4519
aL:
	if f == V {
		goto aM
	}
	eX = Fn59639(m, l5, f, V, l6)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if eX == 0 {
		goto b
	}
aM:
	cs = 65535
	eZ = Fn59638(m, l5, ((O+cf*21&cs)*28+cr+1754468)&cs, 0, l6)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		goto b
	}
	l = aR
	n = aR
	goto e
aq:
	d3 = i(*H(p.Add(a, v(u(l0))+16)))
	if u(d3) <= u(e) {
		goto aN
	}
	bL = 0
	if e&1 == bL {
		aO = bL
		goto q
	}
	if e != 1 {
		goto aO
	}
	aP = 1
R:
	if aP != 0 {
		goto aP
	}
	bM = 1
	if c == g {
		am = bM
		goto r
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	d8 = i(*H(p.Add(a, v(u(l0))+6)))
	if u(C) < u(d8) {
		am = bM
		goto r
	}
	if C&63488 == 55296 {
		goto aQ
	}
	bN = *I(p.Add(a, v(u(l0))+32))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	ea = i(*H(p.Add(a, base.MemoryEA(m, v(u(d9+i(u(C)>>5)&2046)), 0, 2))))
	ak = bN
	al = C&63 + ea
s:
	bS = 1
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	bT = i(*H(p.Add(a, base.MemoryEA(m, v(u(ef+al<<(uint(bS)%32))), 0, 2))))
	eg = i(*H(p.Add(a, v(u(l0))+18)))
	if u(bT) < u(eg) {
		am = bS
		goto r
	}
	eh = i(*H(p.Add(a, v(u(l0))+22)))
	bU = 65535
	bV = bT & bU
	ei = i(*H(p.Add(a, v(u(l0))+26)))
	am = base.B2i32(u(eh) <= u(bV)) & base.B2i32(u(bV) < u(ei&bU))
r:
	if am == 0 {
		h = c
		goto c
	}
aP:
	if f == d {
		goto aR
	}
	ej = Fn59639(m, l5, f, d, l6)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto b
	}
aR:
	bW = 1
	el = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	bX = el + e&65534
	bY = bX + 2
	em = i(*H(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 2))))
	en = Fn59639(m, l5, bY, bY+em&31<<(uint(bW)%32), l6)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en != 0 {
		l = c
		n = c
		goto e
	}
	t = bW
	goto d
k:
	aN = aM
	goto L
ar:
	if l3 == 0 {
		aM = 1
		goto k
	}
	dJ = i(*H(p.Add(a, v(u(l0))+22)))
	if u(e) < u(dJ) {
		goto aS
	}
	dK = i(*H(p.Add(a, v(u(l0))+26)))
	if !(u(dK&65535) <= u(e)) {
		aN = base.B2i32(u(e&6) < 3)
		goto L
	}
aS:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	dM = i(*H(p.Add(a, base.MemoryEA(m, v(u(dL+e&65534)), 0, 2))))
	aM = base.B2i32(u(dM) < 512)
	goto k
at:
	if A&1024 != 0 {
		goto t
	}
	bD = c + 2
	if bD == g {
		goto t
	}
	bE = i(*H(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 2))))
	if bE&64512 != 56320 {
		goto t
	}
	bF = A<<10 + bE + -56613888
	P = *I(p.Add(a, v(u(l0))+32))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	if bF < dQ {
		goto aT
	}
	dR = *I(p.Add(a, v(u(P))+12))
	ah = P
	ai = dR + -2
	goto m
t:
	bG = *I(p.Add(a, v(u(l0))+32))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 12, 4)))
	ah = bG
	ai = dT + -1
	goto m
aT:
	dS = Fn60021(m, P, bF)
	a = m.M
	ah = P
	ai = dS
	goto m
aN:
	ep = i(*H(p.Add(a, v(u(l0))+20)))
	if u(e) < u(ep) {
		h = c
		goto c
	}
	bZ = 1
	if c == g {
		ap = bZ
		goto u
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	eq = i(*H(p.Add(a, v(u(l0))+6)))
	if u(D) < u(eq) {
		ap = bZ
		goto u
	}
	if D&63488 == 55296 {
		goto aU
	}
	b0 = *I(p.Add(a, v(u(l0))+32))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	es = i(*H(p.Add(a, base.MemoryEA(m, v(u(er+i(u(D)>>5)&2046)), 0, 2))))
	an = b0
	ao = D&63 + es
v:
	b5 = 1
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	b6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ex+ao<<(uint(b5)%32))), 0, 2))))
	ey = i(*H(p.Add(a, v(u(l0))+18)))
	if u(b6) < u(ey) {
		ap = b5
		goto u
	}
	ez = i(*H(p.Add(a, v(u(l0))+22)))
	b7 = 65535
	b8 = b6 & b7
	eA = i(*H(p.Add(a, v(u(l0))+26)))
	ap = base.B2i32(u(ez) <= u(b8)) & base.B2i32(u(b8) < u(eA&b7))
u:
	if ap != 0 {
		goto aV
	}
	if f != d {
		goto aW
	}
	ce = 1
aX:
	if ce == 0 {
		h = c
		goto c
	}
aV:
	if f == d {
		aC = c
		goto n
	}
	eK = Fn59639(m, l5, f, d, l6)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		goto b
	}
	l = c
	n = c
	goto e
q:
	aP = aO
	goto R
aO:
	if l3 == 0 {
		aO = 1
		goto q
	}
	d4 = i(*H(p.Add(a, v(u(l0))+22)))
	if u(e) < u(d4) {
		goto aY
	}
	d5 = i(*H(p.Add(a, v(u(l0))+26)))
	if !(u(d5&65535) <= u(e)) {
		aP = base.B2i32(u(e&6) < 3)
		goto R
	}
aY:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d6+e&65534)), 0, 2))))
	aO = base.B2i32(u(d7) < 512)
	goto q
aQ:
	if C&1024 != 0 {
		goto w
	}
	bO = c + 2
	if bO == g {
		goto w
	}
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 2))))
	if bP&64512 != 56320 {
		goto w
	}
	bQ = C<<10 + bP + -56613888
	Q = *I(p.Add(a, v(u(l0))+32))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	if bQ < eb {
		goto aZ
	}
	ec = *I(p.Add(a, v(u(Q))+12))
	ak = Q
	al = ec + -2
	goto s
w:
	bR = *I(p.Add(a, v(u(l0))+32))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 12, 4)))
	ak = bR
	al = ee + -1
	goto s
aZ:
	ed = Fn60021(m, Q, bQ)
	a = m.M
	ak = Q
	al = ed
	goto s
aU:
	if D&1024 != 0 {
		goto x
	}
	b1 = c + 2
	if b1 == g {
		goto x
	}
	b2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 2))))
	if b2&64512 != 56320 {
		goto x
	}
	b3 = D<<10 + b2 + -56613888
	R = *I(p.Add(a, v(u(l0))+32))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	if b3 < et {
		goto a0
	}
	eu = *I(p.Add(a, v(u(R))+12))
	an = R
	ao = eu + -2
	goto v
x:
	b4 = *I(p.Add(a, v(u(l0))+32))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 12, 4)))
	an = b4
	ao = ew + -1
	goto v
a0:
	ev = Fn60021(m, R, b3)
	a = m.M
	an = R
	ao = ev
	goto v
aW:
	b9 = d + -2
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 2))))
	if S&63488 == 55296 {
		goto a1
	}
	ca = *I(p.Add(a, v(u(l0))+32))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	eC = i(*H(p.Add(a, base.MemoryEA(m, v(u(eB+i(u(S)>>5)&2046)), 0, 2))))
	aq = S&63 + eC
	ar = ca
y:
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	eI = i(*H(p.Add(a, base.MemoryEA(m, v(u(eH+aq<<1)), 0, 2))))
	eJ = Fn59655(m, l0, eI, l3)
	a = m.M
	ce = eJ
	goto aX
a1:
	if b9 == f {
		goto z
	}
	if S&1024 == 0 {
		goto z
	}
	cb = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if cb&64512 != 55296 {
		goto z
	}
	cc = S + cb<<10 + -56613888
	U = *I(p.Add(a, v(u(l0))+32))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	if cc < eD {
		goto a2
	}
	eE = *I(p.Add(a, v(u(U))+12))
	aq = eE + -2
	ar = U
	goto y
z:
	cd = *I(p.Add(a, v(u(l0))+32))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	aq = eG + -1
	ar = cd
	goto y
a2:
	eF = Fn60021(m, U, cc)
	a = m.M
	aq = eF
	ar = U
	goto y
P:
	if u(e) < 65025 {
		h = c
		goto c
	}
	cu = i(u(e) >> 1)
	if l3 == 0 {
		j = r
		goto a3
	}
	if f != d {
		goto a4
	}
	cw = 0
a5:
	if u(cu&255) < u(cw&255) {
		goto a6
	}
	e7 = *I(p.Add(a, v(u(l0))+32))
	j = e7
a3:
	s = c
	cx = cu
a7:
	if s != g {
		goto a8
	}
	if l4 == 0 {
		goto b
	}
	db = f
	goto J
aK:
	ct = aQ + -44032
	e1 = base.I32_rem_u_s(ct&65535, i(28))
	if 11171 < u(ct) {
		h = c
		goto c
	}
	if e1 != 0 {
		h = c
		goto c
	}
	if l4 == 0 {
		goto f
	}
	if f == V {
		goto a9
	}
	e2 = Fn59639(m, l5, f, V, l6)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		goto b
	}
a9:
	e4 = Fn59638(m, l5, (O+aQ+-4519)&65535, 0, l6)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 == 0 {
		goto b
	}
	l = c
	n = c
	goto e
Q:
	ch = 1
	if c == g {
		au = ch
		goto A
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	eM = i(*H(p.Add(a, v(u(l0))+6)))
	if u(E) < u(eM) {
		au = ch
		goto A
	}
	if E&63488 == 55296 {
		goto ba
	}
	ci = *I(p.Add(a, v(u(l0))+32))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	eO = i(*H(p.Add(a, base.MemoryEA(m, v(u(eN+i(u(E)>>5)&2046)), 0, 2))))
	as = ci
	at = E&63 + eO
B:
	cn = 1
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(eT+at<<(uint(cn)%32))), 0, 2))))
	eU = i(*H(p.Add(a, v(u(l0))+18)))
	if u(co) < u(eU) {
		au = cn
		goto A
	}
	eV = i(*H(p.Add(a, v(u(l0))+22)))
	cp = 65535
	cq = co & cp
	eW = i(*H(p.Add(a, v(u(l0))+26)))
	au = base.B2i32(u(eV) <= u(cq)) & base.B2i32(u(cq) < u(eW&cp))
A:
	if au == 0 {
		h = c
		goto c
	}
	aR = c
	cr = 0
	goto aL
ba:
	if E&1024 != 0 {
		goto C
	}
	cj = c + 2
	if cj == g {
		goto C
	}
	ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 2))))
	if ck&64512 != 56320 {
		goto C
	}
	cl = E<<10 + ck + -56613888
	W = *I(p.Add(a, v(u(l0))+32))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	if cl < eP {
		goto bb
	}
	eQ = *I(p.Add(a, v(u(W))+12))
	as = W
	at = eQ + -2
	goto B
C:
	cm = *I(p.Add(a, v(u(l0))+32))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 12, 4)))
	as = cm
	at = eS + -1
	goto B
bb:
	eR = Fn60021(m, W, cl)
	a = m.M
	as = W
	at = eR
	goto B
a6:
	if l4 == 0 {
		goto f
	}
	h = c
	goto c
a4:
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if d-f < 3 {
		av = X
		goto D
	}
	if X&64512 != 56320 {
		av = X
		goto D
	}
	cv = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if cv&64512 != 55296 {
		av = X
		goto D
	}
	av = X + cv<<10 + -56613888
D:
	e6 = Fn59645(m, l0, av)
	a = m.M
	cw = e6
	goto a5
S:
	fj = i(*H(p.Add(a, v(u(l0))+18)))
	if u(F) < u(fj) {
		goto bc
	}
	fk = i(*H(p.Add(a, v(u(l0))+22)))
	if u(F) < u(fk) {
		goto T
	}
	fl = i(*H(p.Add(a, v(u(l0))+26)))
	if u(fl&65535) <= u(F) {
		goto T
	}
bc:
	fm = i(*H(p.Add(a, v(u(l0))+14)))
	if u(F) < u(fm) {
		goto bd
	}
	cL = s
be:
	l = cL
	n = f
	goto e
bf:
	if l4 == 0 {
		goto f
	}
	goto S
a8:
	aw = s + 2
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if Y&63488 == 55296 {
		goto bg
	}
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e8+i(u(Y)>>5)&2046)), 0, 2))))
	ay = Y&63 + e9
	aa = aw
E:
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(fi+ay<<1)), 0, 2))))
	if u(F) < 65026 {
		goto S
	}
	cJ = 255
	cK = i(u(F) >> 1)
	if u(cx&cJ) <= u(cK&cJ) {
		s = aa
		cx = cK
		goto a7
	}
	goto bf
bg:
	if Y&1024 != 0 {
		goto F
	}
	if aw == g {
		goto F
	}
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))))
	if cy&64512 != 56320 {
		goto F
	}
	cz = s + 4
	Z = Y<<10 + cy + -56613888
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if Z < fa {
		goto bh
	}
	fb = *I(p.Add(a, v(u(j))+12))
	ay = fb + -2
	aa = cz
	goto E
F:
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	ay = fh + -1
	aa = aw
	goto E
bh:
	ax = *I(p.Add(a, u(j)))
	fc = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 22, 1))))
	if fc != 0 {
		goto bi
	}
	cA = 2040
bj:
	fd = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax+Z>>14<<1+cA)), 0, 2))))
	cB = i(*T(p.Add(a, base.MemoryEA(m, v(u(ax+i(u(Z)>>8)&62+fd<<1)), 0, 2))))
	cC = cB & 65535
	aS = i(u(Z) >> 4)
	cD = aS & 31
	if cB < 0 {
		goto bk
	}
	cE = 1
	fe = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax+cD<<(uint(cE)%32)+cC<<(uint(cE)%32))), 0, 2))))
	cI = fe
bl:
	ay = cI + Z&15
	aa = cz
	goto E
bi:
	cA = 128
	goto bj
bk:
	aT = 1
	cF = 2
	cG = ax + cC&32767<<(uint(aT)%32) + aS&24<<(uint(aT)%32) + i(u(cD)>>(uint(cF)%32))&6
	ff = i(*H(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 2))))
	cH = aS & 7 << (uint(aT) % 32)
	fg = i(*H(p.Add(a, base.MemoryEA(m, v(u(cG+cH)), 2, 2))))
	cI = ff<<(uint(cH+cF)%32)&196608 | fg
	goto bl
T:
	h = s
	goto c
bd:
	cL = aa
	goto be
aC:
	if az == f {
		goto bm
	}
	if ab&1024 != 0 {
		goto bn
	}
bm:
	fs = *I(p.Add(a, v(u(l0))+32))
	aW = fs
bo:
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 12, 4)))
	aX = fA + -1
	aY = aW
	aZ = az
	goto M
bn:
	G = *I(p.Add(a, v(u(l0))+32))
	cN = d + -4
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 2))))
	if cO&64512 != 55296 {
		aW = G
		goto bo
	}
	ac = ab + cO<<10 + -56613888
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	if ac < ft {
		goto bp
	}
	fu = *I(p.Add(a, v(u(G))+12))
	cY = fu + -2
bq:
	aX = cY
	aY = G
	aZ = cN
	goto M
bp:
	aA = *I(p.Add(a, u(G)))
	fv = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 22, 1))))
	if fv != 0 {
		goto br
	}
	cP = 2040
bs:
	fw = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA+ac>>14<<1+cP)), 0, 2))))
	cQ = i(*T(p.Add(a, base.MemoryEA(m, v(u(aA+i(u(ac)>>8)&62+fw<<1)), 0, 2))))
	cR = cQ & 65535
	aU = i(u(ac) >> 4)
	cS = aU & 31
	if cQ < 0 {
		goto bt
	}
	cT = 1
	fx = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA+cS<<(uint(cT)%32)+cR<<(uint(cT)%32))), 0, 2))))
	cX = fx
bu:
	cY = cX + ac&15
	goto bq
br:
	cP = 128
	goto bs
bt:
	aV = 1
	cU = 2
	cV = aA + cR&32767<<(uint(aV)%32) + aU&24<<(uint(aV)%32) + i(u(cS)>>(uint(cU)%32))&6
	fy = i(*H(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 2))))
	cW = aU & 7 << (uint(aV) % 32)
	fz = i(*H(p.Add(a, base.MemoryEA(m, v(u(cV+cW)), 2, 2))))
	cX = fy<<(uint(cW+cU)%32)&196608 | fz
	goto bu
p:
	a1 = a0
	goto N
aD:
	if l3 == 0 {
		a0 = 1
		goto p
	}
	fC = i(*H(p.Add(a, v(u(l0))+22)))
	if u(J) < u(fC) {
		goto bv
	}
	fD = i(*H(p.Add(a, v(u(l0))+26)))
	if !(u(fD&65535) <= u(J)) {
		a1 = base.B2i32(u(J&6) < 3)
		goto N
	}
bv:
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	fF = i(*H(p.Add(a, base.MemoryEA(m, v(u(fE+J&65534)), 0, 2))))
	a0 = base.B2i32(u(fF) < 512)
	goto p
aE:
	c1 = d
	goto aF
aI:
	c9 = 29
	goto aJ
}
func Fn63046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, q, r, c, k, aH, aI, aJ, l, aK, s, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, t, w, x, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi i
	var bj, y, z, A, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var C, D, E, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, F i
	var G, K, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, L, N i
	var O, bU, bV, bW, bX, bY, bZ, b0, b1, P, b2, b3, b4, b5, b6, b7 i
	var Q, R, S, b8, b9, ca, cb, cc, cd, ce, cf, T, cg, ch, ci, cj i
	var V, W, X, ck, cl, cm, cn, co, cp, cq, cr, Y, cs, ct, cu, cv i
	var cw, Z, aa, ab, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, f i
	var ac, ad, cI, cJ, cK, cL, cM, cN, ae, af, ag, cO, cP, cQ, cR, cS i
	var cT, cU, cV, cW, cX, ah, ai, aj, cY, cZ, c0, c1, c2, c3, c4, c5 i
	var c6, c7, c8, c9, da, db, dc, dd, de, ak, al, am, df, dg, dh, di i
	var dj, dk, dl, dm, an, dn, do, dp, dq, ao, ap, aq, dr, ds, dt, du i
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK i
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 i
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg i
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew i
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM i
	var ar, as, at, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, n, eY i
	var eZ, au, av, aw, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb i
	var fc, fd, fe, ff, ax, ay, az, fg, fh, fi, fj, fk, fl, fm, fn, fo i
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, o i
	var fE, fF, aA i
	var fG, fH, aB, aC, aD, fI, fJ, aE, fK, fL, fM, fN, fO, fP, fQ, fR j
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, aF, f3, e, f4, f5 j
	var f6, aG, f7, f8, f9, d, ga, gb j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aN, aR, aV, a9, be, bi, bu, bG, bS, b6, ci, cv, cM, c8, dd, dp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dB, dF, dJ, dN, dR, dV, dZ, d3, d7, eb, ef, ej, en, er, ev, ez
	_, _, _, _, _, _, _, _ = eD, eH, eL, fa, fe, fq, fu, fy
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(g)
	*H(p.Add(a, u(l2))) = h(g)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if q == g {
		goto e
	}
	r = l0 + 1596
	c = q
	k = l3
f:
	if l4 == 0 {
		goto g
	}
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	s = aH
h:
	switch s & 65535 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	case 18:
		goto A
	case 19:
		goto B
	case 20:
		goto C
	case 21:
		goto D
	case 22:
		goto E
	case 23:
		goto F
	case 24:
		goto G
	case 25:
		goto H
	case 26:
		goto I
	case 27:
		goto J
	case 28:
		goto K
	case 29:
		goto L
	case 30:
		goto M
	case 31:
		goto N
	case 32:
		goto O
	case 33:
		goto P
	case 34:
		goto Q
	case 35:
		goto R
	case 36:
		goto S
	case 37:
		goto T
	case 38:
		goto U
	case 39:
		goto V
	case 40:
		goto W
	case 41:
		goto X
	case 42:
		goto Y
	case 43:
		goto Z
	case 44:
		goto aa
	case 45:
		goto ab
	default:
	}
a:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if aA != 0 {
		c = aA
		k = k + 4
		goto f
	}
e:
	return 0
g:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+i(u(l)>>3))), 0, 1))))
	if i(u(aK)>>(uint(l&7)%32))&1 == 0 {
		goto a
	}
	s = l
	goto h
ab:
	fA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1776, 1))))
	if fA != 0 {
		goto ac
	}
	d = 1
ad:
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch fB + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	default:
	case 7:
		goto ai
	}
c:
	goto a
aa:
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1760, 8)))
	fw = *I(p.Add(a, u(c)))
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(fw)), 32, 4)))
	fy = m.T0[fx].(func(*base.Module, i, j, i) i)(m, c, f9, 1)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto b
	}
	goto a
Z:
	f8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1752, 8)))
	fs = *I(p.Add(a, u(c)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 32, 4)))
	fu = m.T0[ft].(func(*base.Module, i, j, i) i)(m, c, f8, 1)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto b
	}
	goto a
Y:
	f7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1744, 8)))
	fo = *I(p.Add(a, u(c)))
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(fo)), 32, 4)))
	fq = m.T0[fp].(func(*base.Module, i, j, i) i)(m, c, f7, 1)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
	goto a
X:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 8)))
	if aG == 0 {
		goto aj
	}
	fc = *I(p.Add(a, u(c)))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(fc)), 32, 4)))
	fe = m.T0[fd].(func(*base.Module, i, j, i) i)(m, c, aG, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto b
	}
	goto a
W:
	f6 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))))
	e8 = *I(p.Add(a, u(c)))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 32, 4)))
	fa = m.T0[e9].(func(*base.Module, i, j, i) i)(m, c, f6, 1)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto b
	}
	goto a
V:
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if f3 == 0 {
		goto ak
	}
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))))
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch eV + -1 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	default:
	case 7:
		goto ap
	}
d:
	goto a
U:
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if aF == 0 {
		goto aq
	}
	eJ = *I(p.Add(a, u(c)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 32, 4)))
	eL = m.T0[eK].(func(*base.Module, i, j, i) i)(m, c, aF, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto b
	}
	goto a
T:
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1736, 8)))
	eF = *I(p.Add(a, u(c)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 32, 4)))
	eH = m.T0[eG].(func(*base.Module, i, j, i) i)(m, c, f2, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto b
	}
	goto a
S:
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1728, 8)))
	eB = *I(p.Add(a, u(c)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(eB)), 32, 4)))
	eD = m.T0[eC].(func(*base.Module, i, j, i) i)(m, c, f1, 1)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	goto a
R:
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1720, 8)))
	ex = *I(p.Add(a, u(c)))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 32, 4)))
	ez = m.T0[ey].(func(*base.Module, i, j, i) i)(m, c, f0, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto b
	}
	goto a
Q:
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1712, 8)))
	et = *I(p.Add(a, u(c)))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 32, 4)))
	ev = m.T0[eu].(func(*base.Module, i, j, i) i)(m, c, fZ, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto b
	}
	goto a
P:
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1704, 8)))
	ep = *I(p.Add(a, u(c)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 32, 4)))
	er = m.T0[eq].(func(*base.Module, i, j, i) i)(m, c, fY, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto b
	}
	goto a
O:
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1696, 8)))
	el = *I(p.Add(a, u(c)))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 32, 4)))
	en = m.T0[em].(func(*base.Module, i, j, i) i)(m, c, fX, 1)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto b
	}
	goto a
N:
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1688, 8)))
	eh = *I(p.Add(a, u(c)))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 32, 4)))
	ej = m.T0[ei].(func(*base.Module, i, j, i) i)(m, c, fW, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto b
	}
	goto a
M:
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1680, 8)))
	ed = *I(p.Add(a, u(c)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 32, 4)))
	ef = m.T0[ee].(func(*base.Module, i, j, i) i)(m, c, fV, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto b
	}
	goto a
L:
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1672, 8)))
	d9 = *I(p.Add(a, u(c)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 32, 4)))
	eb = m.T0[ea].(func(*base.Module, i, j, i) i)(m, c, fU, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto b
	}
	goto a
K:
	fT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1664, 8)))
	d5 = *I(p.Add(a, u(c)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 32, 4)))
	d7 = m.T0[d6].(func(*base.Module, i, j, i) i)(m, c, fT, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	goto a
J:
	fS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1656, 8)))
	d1 = *I(p.Add(a, u(c)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 32, 4)))
	d3 = m.T0[d2].(func(*base.Module, i, j, i) i)(m, c, fS, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	goto a
I:
	fR = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1648, 8)))
	dX = *I(p.Add(a, u(c)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 32, 4)))
	dZ = m.T0[dY].(func(*base.Module, i, j, i) i)(m, c, fR, 1)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	goto a
H:
	fQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 8)))
	dT = *I(p.Add(a, u(c)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 32, 4)))
	dV = m.T0[dU].(func(*base.Module, i, j, i) i)(m, c, fQ, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	goto a
G:
	fP = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1632, 8)))
	dP = *I(p.Add(a, u(c)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 32, 4)))
	dR = m.T0[dQ].(func(*base.Module, i, j, i) i)(m, c, fP, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	goto a
F:
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1624, 8)))
	dL = *I(p.Add(a, u(c)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 32, 4)))
	dN = m.T0[dM].(func(*base.Module, i, j, i) i)(m, c, fO, 1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	goto a
E:
	fN = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1616, 8)))
	dH = *I(p.Add(a, u(c)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 32, 4)))
	dJ = m.T0[dI].(func(*base.Module, i, j, i) i)(m, c, fN, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	goto a
D:
	fM = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1608, 4))))
	dD = *I(p.Add(a, u(c)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 32, 4)))
	dF = m.T0[dE].(func(*base.Module, i, j, i) i)(m, c, fM, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	goto a
C:
	fL = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1604, 4))))
	dz = *I(p.Add(a, u(c)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 32, 4)))
	dB = m.T0[dA].(func(*base.Module, i, j, i) i)(m, c, fL, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	goto a
B:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1588, 4)))
	if an == 0 {
		goto ar
	}
	dn = *I(p.Add(a, u(c)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 24, 4)))
	dp = m.T0[do].(func(*base.Module, i, i, i, i) i)(m, c, l0+1072, an, 16044356)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	goto a
A:
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if da == 0 {
		goto as
	}
	db = *I(p.Add(a, u(c)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 24, 4)))
	dd = m.T0[dc].(func(*base.Module, i, i, i, i) i)(m, c, r, 5, 16044356)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	goto a
z:
	fK = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1592, 4))))
	c6 = *I(p.Add(a, u(c)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 32, 4)))
	c8 = m.T0[c7].(func(*base.Module, i, j, i) i)(m, c, fK, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	goto a
y:
	ah = 0
	ai = *I(p.Add(a, v(u(c))+12))
	if ai == ah {
		goto at
	}
	aj = ai + ah
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	c0 = cY | cZ
	*B(p.Add(a, u(aj))) = b(c0)
au:
	goto a
x:
	Fn63350(m, c, l0+876)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto a
w:
	Fn63348(m, c, l0+680)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	goto a
v:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1068, 4)))
	if cG == 0 {
		goto av
	}
	cH = i(*B(p.Add(a, v(u(l0))+676)))
	f = 11561752
aw:
	ac = f + 12
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 1))))
	if ad == 0 {
		goto ax
	}
	if ad != cH&255 {
		f = ac
		goto aw
	}
ax:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4)))
	cK = *I(p.Add(a, u(c)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 24, 4)))
	cM = m.T0[cL].(func(*base.Module, i, i, i, i) i)(m, c, cI, cJ, 16044356)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	goto a
u:
	Fn63348(m, c, l0+480)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	goto a
t:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	if Y == 0 {
		goto ay
	}
	cs = *I(p.Add(a, v(u(l0))+460))
	ct = *I(p.Add(a, u(c)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 24, 4)))
	cv = m.T0[cu].(func(*base.Module, i, i, i, i) i)(m, c, cs, Y, 16044356)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	goto a
s:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	if T == 0 {
		goto az
	}
	cg = *I(p.Add(a, u(c)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 24, 4)))
	ci = m.T0[ch].(func(*base.Module, i, i, i, i) i)(m, c, l0+388, T, 16044356)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	goto a
r:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if P == 0 {
		goto aA
	}
	b2 = *I(p.Add(a, v(u(l0))+172))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	b4 = *I(p.Add(a, u(c)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 24, 4)))
	b6 = m.T0[b5].(func(*base.Module, i, i, i, i) i)(m, c, b2, P, b3)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	goto a
q:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	if aE == 0 {
		goto aB
	}
	bQ = *I(p.Add(a, u(c)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 32, 4)))
	bS = m.T0[bR].(func(*base.Module, i, j, i) i)(m, c, aE, 1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto a
p:
	fI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if fI == 0 {
		goto aC
	}
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	bE = *I(p.Add(a, u(c)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 32, 4)))
	bG = m.T0[bF].(func(*base.Module, i, j, i) i)(m, c, fJ, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	goto a
o:
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	if aD == 0 {
		goto aD
	}
	bs = *I(p.Add(a, u(c)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 32, 4)))
	bu = m.T0[bt].(func(*base.Module, i, j, i) i)(m, c, aD, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	goto a
n:
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if aC == 0 {
		goto aE
	}
	bg = *I(p.Add(a, u(c)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 32, 4)))
	bi = m.T0[bh].(func(*base.Module, i, j, i) i)(m, c, aC, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto a
m:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	bc = *I(p.Add(a, u(c)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 24, 4)))
	be = m.T0[bd].(func(*base.Module, i, i, i, i) i)(m, c, l0+104, bb, 16044356)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	goto a
l:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	a7 = *I(p.Add(a, u(c)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 24, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i, i, i) i)(m, c, a5, a6, 16044356)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	goto a
k:
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if aB == 0 {
		goto aF
	}
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	aV = m.T0[aU].(func(*base.Module, i, j, i) i)(m, c, aB+-1, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
j:
	fH = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	aP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, j, i) i)(m, c, fH, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
i:
	fG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	aL = *I(p.Add(a, u(c)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 32, 4)))
	aN = m.T0[aM].(func(*base.Module, i, j, i) i)(m, c, fG, 1)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		goto a
	}
b:
	return 0
aF:
	t = 0
	w = *I(p.Add(a, v(u(c))+12))
	if w == t {
		goto aG
	}
	x = w + t
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	aZ = aX | aY
	*B(p.Add(a, u(x))) = b(aZ)
aH:
	goto a
aG:
	a0 = i(*B(p.Add(a, v(u(c))+16)))
	if a0 != 1 {
		goto aI
	}
	a1 = 1
	*B(p.Add(a, v(u(c))+17)) = b(a1)
	a2 = m.G1
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+384)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = a4
aI:
	goto aH
aE:
	y = 0
	z = *I(p.Add(a, v(u(c))+12))
	if z == y {
		goto aJ
	}
	A = z + y
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	bm = bk | bl
	*B(p.Add(a, u(A))) = b(bm)
aK:
	goto a
aJ:
	bn = i(*B(p.Add(a, v(u(c))+16)))
	if bn != 1 {
		goto aL
	}
	bo = 1
	*B(p.Add(a, v(u(c))+17)) = b(bo)
	bp = m.G1
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp+384)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = br
aL:
	goto aK
aD:
	C = 0
	D = *I(p.Add(a, v(u(c))+12))
	if D == C {
		goto aM
	}
	E = D + C
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	by = bw | bx
	*B(p.Add(a, u(E))) = b(by)
aN:
	goto a
aM:
	bz = i(*B(p.Add(a, v(u(c))+16)))
	if bz != 1 {
		goto aO
	}
	bA = 1
	*B(p.Add(a, v(u(c))+17)) = b(bA)
	bB = m.G1
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB+384)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = bD
aO:
	goto aN
aC:
	F = 0
	G = *I(p.Add(a, v(u(c))+12))
	if G == F {
		goto aP
	}
	K = G + F
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	bK = bI | bJ
	*B(p.Add(a, u(K))) = b(bK)
aQ:
	goto a
aP:
	bL = i(*B(p.Add(a, v(u(c))+16)))
	if bL != 1 {
		goto aR
	}
	bM = 1
	*B(p.Add(a, v(u(c))+17)) = b(bM)
	bN = m.G1
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN+384)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = bP
aR:
	goto aQ
aB:
	L = 0
	N = *I(p.Add(a, v(u(c))+12))
	if N == L {
		goto aS
	}
	O = N + L
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	bW = bU | bV
	*B(p.Add(a, u(O))) = b(bW)
aT:
	goto a
aS:
	bX = i(*B(p.Add(a, v(u(c))+16)))
	if bX != 1 {
		goto aU
	}
	bY = 1
	*B(p.Add(a, v(u(c))+17)) = b(bY)
	bZ = m.G1
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+384)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = b1
aU:
	goto aT
aA:
	Q = 0
	R = *I(p.Add(a, v(u(c))+12))
	if R == Q {
		goto aV
	}
	S = R + Q
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	ca = b8 | b9
	*B(p.Add(a, u(S))) = b(ca)
aW:
	goto a
aV:
	cb = i(*B(p.Add(a, v(u(c))+16)))
	if cb != 1 {
		goto aX
	}
	cc = 1
	*B(p.Add(a, v(u(c))+17)) = b(cc)
	cd = m.G1
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd+384)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = cf
aX:
	goto aW
az:
	V = 0
	W = *I(p.Add(a, v(u(c))+12))
	if W == V {
		goto aY
	}
	X = W + V
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	cm = ck | cl
	*B(p.Add(a, u(X))) = b(cm)
aZ:
	goto a
aY:
	cn = i(*B(p.Add(a, v(u(c))+16)))
	if cn != 1 {
		goto a0
	}
	co = 1
	*B(p.Add(a, v(u(c))+17)) = b(co)
	cp = m.G1
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp+384)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = cr
a0:
	goto aZ
ay:
	Z = 0
	aa = *I(p.Add(a, v(u(c))+12))
	if aa == Z {
		goto a1
	}
	ab = aa + Z
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	cz = cx | cy
	*B(p.Add(a, u(ab))) = b(cz)
a2:
	goto a
a1:
	cA = i(*B(p.Add(a, v(u(c))+16)))
	if cA != 1 {
		goto a3
	}
	cB = 1
	*B(p.Add(a, v(u(c))+17)) = b(cB)
	cC = m.G1
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC+384)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = cE
a3:
	goto a2
av:
	ae = 0
	af = *I(p.Add(a, v(u(c))+12))
	if af == ae {
		goto a4
	}
	ag = af + ae
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	cQ = cO | cP
	*B(p.Add(a, u(ag))) = b(cQ)
a5:
	goto a
a4:
	cR = i(*B(p.Add(a, v(u(c))+16)))
	if cR != 1 {
		goto a6
	}
	cS = 1
	*B(p.Add(a, v(u(c))+17)) = b(cS)
	cT = m.G1
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT+384)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = cV
a6:
	goto a5
at:
	c1 = i(*B(p.Add(a, v(u(c))+16)))
	if c1 != 1 {
		goto a7
	}
	c2 = 1
	*B(p.Add(a, v(u(c))+17)) = b(c2)
	c3 = m.G1
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3+384)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = c5
a7:
	goto au
as:
	ak = 0
	al = *I(p.Add(a, v(u(c))+12))
	if al == ak {
		goto a8
	}
	am = al + ak
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	dh = df | dg
	*B(p.Add(a, u(am))) = b(dh)
a9:
	goto a
a8:
	di = i(*B(p.Add(a, v(u(c))+16)))
	if di != 1 {
		goto ba
	}
	dj = 1
	*B(p.Add(a, v(u(c))+17)) = b(dj)
	dk = m.G1
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk+384)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = dm
ba:
	goto a9
ar:
	ao = 0
	ap = *I(p.Add(a, v(u(c))+12))
	if ap == ao {
		goto bb
	}
	aq = ap + ao
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	dt = dr | ds
	*B(p.Add(a, u(aq))) = b(dt)
bc:
	goto a
bb:
	du = i(*B(p.Add(a, v(u(c))+16)))
	if du != 1 {
		goto bd
	}
	dv = 1
	*B(p.Add(a, v(u(c))+17)) = b(dv)
	dw = m.G1
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw+384)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = dy
bd:
	goto bc
aq:
	ar = 0
	as = *I(p.Add(a, v(u(c))+12))
	if as == ar {
		goto be
	}
	at = as + ar
	eN = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	eP = eN | eO
	*B(p.Add(a, u(at))) = b(eP)
bf:
	goto a
be:
	eQ = i(*B(p.Add(a, v(u(c))+16)))
	if eQ != 1 {
		goto bg
	}
	eR = 1
	*B(p.Add(a, v(u(c))+17)) = b(eR)
	eS = m.G1
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(eS+384)), 0, 4)))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = eU
bg:
	goto bf
ak:
	au = 0
	av = *I(p.Add(a, v(u(c))+12))
	if av == au {
		goto bh
	}
	aw = av + au
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	e2 = e0 | e1
	*B(p.Add(a, u(aw))) = b(e2)
bi:
	goto a
ap:
	eZ = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(eZ)), 0, 8))) = e
	goto d
ao:
	eY = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(eY)), 0, 4))) = u(e)
	goto d
an:
	n = *I(p.Add(a, v(u(c))+4))
	f4 = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))) = b(f4)
	f5 = j(v(e) >> 8)
	*B(p.Add(a, v(u(n))+1)) = b(f5)
	*B(p.Add(a, u(n))) = b(e)
	goto d
am:
	eX = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 2))) = h(e)
	goto d
al:
	eW = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(eW)), 0, 1))) = b(e)
	goto d
bh:
	e3 = i(*B(p.Add(a, v(u(c))+16)))
	if e3 != 1 {
		goto bj
	}
	e4 = 1
	*B(p.Add(a, v(u(c))+17)) = b(e4)
	e5 = m.G1
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(e5+384)), 0, 4)))
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(e6)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = e7
bj:
	goto bi
aj:
	ax = 0
	ay = *I(p.Add(a, v(u(c))+12))
	if ay == ax {
		goto bk
	}
	az = ay + ax
	fg = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	fh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	fi = fg | fh
	*B(p.Add(a, u(az))) = b(fi)
bl:
	goto a
bk:
	fj = i(*B(p.Add(a, v(u(c))+16)))
	if fj != 1 {
		goto bm
	}
	fk = 1
	*B(p.Add(a, v(u(c))+17)) = b(fk)
	fl = m.G1
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl+384)), 0, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(fm)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = fn
bm:
	goto bl
ac:
	d = 2
	goto ad
ai:
	fF = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(fF)), 0, 8))) = d
	goto c
ah:
	fE = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(fE)), 0, 4))) = u(d)
	goto c
ag:
	o = *I(p.Add(a, v(u(c))+4))
	ga = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))) = b(ga)
	gb = j(v(d) >> 8)
	*B(p.Add(a, v(u(o))+1)) = b(gb)
	*B(p.Add(a, u(o))) = b(d)
	goto c
af:
	fD = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(fD)), 0, 2))) = h(d)
	goto c
ae:
	fC = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(fC)), 0, 1))) = b(d)
	goto c
}
func Fn65616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ca, g, d, aA, cb, aB, aC, Z, C, cc, cd, aD, aa, f, ce i
	var cf, aE, cg, ch, aF, ci, cj, aG, ck, cl, ab, aH, D, aI, aJ, aK i
	var ac, l, ad, s, aL, aM, aN, aO, E, F, aP, aQ, cm, aR, aS, cn i
	var co, aT, G, aU, ae, aV, J, aW, aX, af, n, ag, t, aY, aZ, a0 i
	var a1, K, L, a2, a3, cp, a4, cq, a5, ah, o, ai, w, a6, a7, a8 i
	var a9, N, O, ba, bb, cr, bc, cs, bd, aj, q, ak, x, be, bf, bg i
	var bh, P, Q, bi, bj, ct, bk, cu, bl, cv, bm, cw, bn, y, z, R i
	var bo, al, bp, cx, T, am, cy, bq, br, bs, an, bt, ao, bu, bv, U i
	var bw, cz, bx, by, ap, r, aq, bz, bA, ar, bB, cA, V, as, cB, bC i
	var bD, bE, at, bF, au, bG, bH, W, bI, cC, bJ, bK, bL, X, cD, cE i
	var bM, cF, bN, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS i
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 i
	var c9, da, db, dc, dd, de, df, dg, dh, bO, di, dj, bP, dk, av, bQ i
	var bR, bS, bT, aw, dl, dm, bU, bV, bW, dn, do, dp, dq, bX, dr, ds i
	var dt, du, bY, bZ, A, dv, j, b0, b1, dw, dx, b2, dy, dz, b3, b4 i
	var Y, dA, dB, b5, ax, dC, dD, b6, dE, b7, b8, ay, az, dF, dG, b9 i
	var c i
	_ = dn
	e = 0
	ca = m.G0
	g = ca - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	aA = *I(p.Add(a, v(u(l0))+272))
	cb = *I(p.Add(a, v(u(l0))+276))
	aB = cb - aA
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 16045348, 4)))
	if aC == e {
		goto j
	}
	Z = aC
	C = 16045344
q:
	cc = Fn9481(m, aA, Z, aB)
	a = m.M
	if cc != 0 {
		goto k
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+aB)), 0, 1))))
	if cd != 0 {
		goto k
	}
	aa = C
r:
	if aa == 0 {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if 300 < f {
		goto s
	}
	switch f + -2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2, 3, 6, 7:
		c = e
		goto a
	case 4:
		goto v
	case 5:
		goto w
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	case 15:
		goto E
	default:
	}
	switch f + -201 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	default:
	}
	switch f + -100 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	default:
		c = e
	}
a:
	m.G0 = g + 32
	return c
j:
	aa = 0
	goto r
k:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(C+12)), 0, 4)))
	if aD != 0 {
		Z = aD
		C = C + 8
		goto q
	}
	goto j
U:
	if l2 == 0 {
		goto c
	}
	A = l1 + l2
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2+i(k[139]))), 0, 4)))
	j = l1
V:
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if b0 != 92 {
		goto W
	}
	b1 = j + 2
	if u(A) <= u(b1) {
		goto d
	}
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if dw != 117 {
		goto d
	}
	dx = *I(p.Add(a, base.MemoryEA(m, 36, 16043876, 4)))
	b2 = dx + 1
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))))
	dz = i(*S(p.Add(a, base.MemoryEA(m, v(u(b2+dy)), 0, 1))))
	if -1 < dz {
		goto d
	}
	b3 = 3
	if u(A) <= u(j+b3) {
		ax = b3
		goto l
	}
	b4 = A - j
	Y = 3
X:
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+Y)), 0, 1))))
	dB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b2+dA)), 0, 1))))
	if -1 < dB {
		ax = Y
		goto l
	}
	b5 = Y + 1
	if b4 != b5 {
		Y = b5
		goto X
	}
	ax = b4
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = 0
	ay = ax
Y:
	if ay == 0 {
		goto c
	}
	az = ay
Z:
	dF = Fn65619(m, l0, dv, az, j)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	if dF == 0 {
		goto aa
	}
	c = 1
	goto a
ab:
	if 63 < u(l2) {
		c = e
		goto a
	}
	bY = d + 1680
	if l2 == 0 {
		goto ac
	}
	base.MemoryCopy(m, bY, l1, l2)
ac:
	bZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bY+l2)), 0, 1))) = b(bZ)
	c = bZ
	goto a
ad:
	bO = f + -322
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1680, 1))))
	if di == 0 {
		goto ae
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(bO<<2+i(k[140]))), 0, 4)))
	bP = *I(p.Add(a, v(u(d))+1668))
	dk = *I(p.Add(a, v(u(d))+1676))
	av = d + 1680
	bQ = Fn9478(m, av)
	a = m.M
	bR = *I(p.Add(a, v(u(d))+1672))
	bS = bQ + l2 + bR
	if u(bS+64) < u(dk) {
		bU = bP
		bV = bR
		goto m
	}
	bT = bS + 32832
	*I(p.Add(a, v(u(d))+1676)) = bT
	aw = Fn9061(m, bP, bT)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+1668)) = aw
	if aw != 0 {
		goto af
	}
	bX = 1
ag:
	dr = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))) = b(dr)
	c = bX
	goto a
ah:
	dg = Fn65619(m, l0, 172432, l2, l1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	c = dg
	goto a
ai:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2+i(k[141]))), 0, 4)))
	de = Fn65619(m, l0, dd, l2, l1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	c = de
	goto a
aj:
	db = Fn65619(m, l0, 172435, l2, l1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	c = db
	goto a
P:
	c9 = Fn65619(m, l0, 558108, l2, l1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	c = c9
	goto a
O:
	c7 = Fn65619(m, l0, 557932, l2, l1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	c = c7
	goto a
N:
	c5 = Fn65619(m, l0, 557973, l2, l1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	c = c5
	goto a
M:
	c3 = Fn65619(m, l0, 558153, l2, l1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	c = c3
	goto a
L:
	c1 = Fn65619(m, l0, 558168, l2, l1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	c = c1
	goto a
K:
	cZ = Fn65619(m, l0, 557886, l2, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	c = cZ
	goto a
J:
	cX = Fn65619(m, l0, 558028, l2, l1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	c = cX
	goto a
I:
	cV = Fn65619(m, l0, 557992, l2, l1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	c = cV
	goto a
H:
	cT = Fn65619(m, l0, 557956, l2, l1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	c = cT
	goto a
G:
	cR = Fn65619(m, l0, 558077, l2, l1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	c = cR
	goto a
F:
	cP = Fn65619(m, l0, 558045, l2, l1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	c = cP
	goto a
T:
	cN = Fn65619(m, l0, 558127, l2, l1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	c = cN
	goto a
S:
	cL = Fn65619(m, l0, 558061, l2, l1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	c = cL
	goto a
R:
	cJ = Fn65619(m, l0, 557903, l2, l1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	c = cJ
	goto a
Q:
	cH = Fn65619(m, l0, 558013, l2, l1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	c = cH
	goto a
B:
	bN = d + 64
	Fn65620(m, bN, 257, l1, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1780, 4))) = bN
	c = e
	goto a
A:
	bM = d + 833
	Fn65620(m, bM, 256, l1, l2)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1792, 4))) = bM
	c = e
	goto a
z:
	bn = d + 1090
	if l2 == 0 {
		goto e
	}
	y = l1 + l2
	z = l1
	R = 0
n:
	bo = 9359652
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	bp = 5
	cx = i(*B(p.Add(a, base.MemoryEA(m, 9359652, 0, 1))))
	if cx == al&255 {
		bt = bo
		ao = bp
		goto ak
	}
	T = bo
	am = bp
al:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bq = cy ^ al&255*16843009
	br = -2139062144
	if (16843008-bq|bq)&br != br {
		bu = T
		bv = am
		goto am
	}
	bs = T + 4
	an = am + -4
	if 3 < u(an) {
		T = bs
		am = an
		goto al
	}
	bt = bs
	ao = an
ak:
	if ao == 0 {
		goto o
	}
	bu = bt
	bv = ao
am:
	U = bu
	bw = bv
an:
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if cz != al&255 {
		goto ao
	}
	by = U
ap:
	if by == 0 {
		r = z
		goto aq
	}
	ap = z + 1
	if u(ap) < u(y) {
		z = ap
		goto n
	}
	r = ap
aq:
	if u(y) <= u(r) {
		goto e
	}
	aq = 0
ar:
	bz = 9359652
	bA = r + aq
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 1))))
	bB = 5
	cA = i(*B(p.Add(a, k[142])))
	if cA == ar&255 {
		bF = bz
		au = bB
		goto as
	}
	V = bz
	as = bB
at:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bC = cB ^ ar&255*16843009
	bD = -2139062144
	if (16843008-bC|bC)&bD != bD {
		bG = V
		bH = as
		goto au
	}
	bE = V + 4
	at = as + -4
	if 3 < u(at) {
		V = bE
		as = at
		goto at
	}
	bF = bE
	au = at
as:
	if au == 0 {
		goto p
	}
	bG = bF
	bH = au
au:
	W = bG
	bI = bH
av:
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if cC != ar&255 {
		goto aw
	}
	bK = W
ax:
	if bK != 0 {
		X = bA
		goto ay
	}
	bL = aq + 1
	if y-r != bL {
		aq = bL
		goto ar
	}
	X = y
ay:
	if X == r {
		goto e
	}
	if 256 < u(R) {
		goto e
	}
	cD = Fn9461(m, r, 0, 16)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(bn+R<<1)), 0, 2))) = h(cD)
	if u(X) < u(y) {
		z = X
		R = R + 1
		goto n
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1800, 4))) = bn
	c = e
	goto a
y:
	bm = d + 321
	Fn65620(m, bm, 256, l1, l2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1784, 4))) = bm
	c = e
	goto a
x:
	bl = d + 577
	Fn65620(m, bl, 256, l1, l2)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1788, 4))) = bl
	c = e
	goto a
w:
	if l2 != 0 {
		goto az
	}
	a4 = 0
aA:
	if a4 != 0 {
		goto aB
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1756, 4)))
	*I(p.Add(a, v(u(d))+1756)) = cq | 32
	c = e
	goto a
E:
	ae = d + 1602
	aV = 63
	if u(l2) < u(aV) {
		goto aC
	}
	J = aV
aD:
	if J == 0 {
		goto aE
	}
	base.MemoryCopy(m, ae, l1, J)
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1768, 4))) = ae
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+J)), 0, 1))) = b(aW)
	c = aW
	goto a
u:
	aJ = 1031983
	if l2 != 0 {
		goto aF
	}
	aR = 0
aG:
	if aR != 0 {
		goto aH
	}
	aS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))) = b(aS)
	cn = *I(p.Add(a, k[143]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 4))) = cn
	co = *I(p.Add(a, k[144]))
	*I(p.Add(a, u(d))) = co
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1760, 4))) = d
	c = aS
	goto a
v:
	ab = d + 32
	aH = 31
	if u(l2) < u(aH) {
		goto aI
	}
	D = aH
aJ:
	if D == 0 {
		goto aK
	}
	base.MemoryCopy(m, ab, l1, D)
aK:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = ab
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+D)), 0, 1))) = b(aI)
	c = aI
	goto a
C:
	aG = 0
	ck = Fn9461(m, l1, aG, 10)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1748, 4))) = ck
	c = aG
	goto a
D:
	aF = 0
	ci = Fn9461(m, l1, aF, 10)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1752, 4))) = ci
	c = aF
	goto a
t:
	aE = 0
	cg = Fn9461(m, l1, aE, 10)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1744, 4))) = cg
	c = aE
	goto a
s:
	if 350 < f {
		goto aL
	}
	switch f + -301 {
	case 0:
		goto aj
	case 1, 2, 3, 4, 5:
		goto ai
	default:
		c = e
		goto a
	case 20:
		goto ah
	case 21, 22, 23, 24, 25:
		goto ad
	}
aL:
	if u(f+-351) < 5 {
		goto U
	}
	if f == 370 {
		goto ab
	}
	if f != 380 {
		c = e
		goto a
	}
	ce = Fn65619(m, l0, 558094, l2, l1)
	a = m.M
	cf = m.ExcPending
	if cf == 0 {
		c = ce
		goto a
	}
b:
	return 0
aI:
	D = l2
	goto aJ
aH:
	aT = 31
	if u(l2) < u(aT) {
		goto aM
	}
	G = aT
aN:
	if G == 0 {
		goto aO
	}
	base.MemoryCopy(m, d, l1, G)
aO:
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+G)), 0, 1))) = b(aU)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1760, 4))) = d
	c = aU
	goto a
aF:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aK != 0 {
		goto aP
	}
	aP = aJ
	aQ = 0
aQ:
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	aR = aQ - cm
	goto aG
aP:
	ac = l1 + 1
	l = aJ
	ad = l2 + -1
	s = aK
aR:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if s&255 != aL {
		E = l
		F = s
		goto f
	}
	if aL == 0 {
		E = l
		F = s
		goto f
	}
	if ad == 0 {
		E = l
		F = s
		goto f
	}
	aM = 1
	aN = l + aM
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if aO != 0 {
		ac = ac + aM
		l = aN
		ad = ad + -1
		s = aO
		goto aR
	}
	E = aN
	F = 0
f:
	aP = E
	aQ = F & 255
	goto aQ
aM:
	G = l2
	goto aN
aC:
	J = l2
	goto aD
aB:
	if l2 != 0 {
		goto aS
	}
	bc = 0
aT:
	if bc != 0 {
		goto aU
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1756, 4)))
	*I(p.Add(a, v(u(d))+1756)) = cs | 16
	c = e
	goto a
az:
	aX = i(*B(p.Add(a, base.MemoryEA(m, 23156, 0, 1))))
	if aX != 0 {
		goto aV
	}
	a2 = l1
	a3 = 0
aW:
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	a4 = a3 - cp
	goto aA
aV:
	af = 23157
	n = l1
	ag = l2 + -1
	t = aX
aX:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if t&255 != aY {
		K = n
		L = t
		goto g
	}
	if aY == 0 {
		K = n
		L = t
		goto g
	}
	if ag == 0 {
		K = n
		L = t
		goto g
	}
	aZ = 1
	a0 = n + aZ
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if a1 != 0 {
		af = af + aZ
		n = a0
		ag = ag + -1
		t = a1
		goto aX
	}
	K = a0
	L = 0
g:
	a2 = K
	a3 = L & 255
	goto aW
aU:
	if l2 != 0 {
		goto aY
	}
	bk = 0
aZ:
	if bk != 0 {
		c = e
		goto a
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1756, 4)))
	*I(p.Add(a, v(u(d))+1756)) = cu | 1
	c = e
	goto a
aS:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, 22998, 0, 1))))
	if a5 != 0 {
		goto a0
	}
	ba = l1
	bb = 0
a1:
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	bc = bb - cr
	goto aT
a0:
	ah = 22999
	o = l1
	ai = l2 + -1
	w = a5
a2:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if w&255 != a6 {
		N = o
		O = w
		goto h
	}
	if a6 == 0 {
		N = o
		O = w
		goto h
	}
	if ai == 0 {
		N = o
		O = w
		goto h
	}
	a7 = 1
	a8 = o + a7
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if a9 != 0 {
		ah = ah + a7
		o = a8
		ai = ai + -1
		w = a9
		goto a2
	}
	N = a8
	O = 0
h:
	ba = N
	bb = O & 255
	goto a1
aY:
	bd = i(*B(p.Add(a, base.MemoryEA(m, 476288, 0, 1))))
	if bd != 0 {
		goto a3
	}
	bi = l1
	bj = 0
a4:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	bk = bj - ct
	goto aZ
a3:
	aj = 476289
	q = l1
	ak = l2 + -1
	x = bd
a5:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if x&255 != be {
		P = q
		Q = x
		goto i
	}
	if be == 0 {
		P = q
		Q = x
		goto i
	}
	if ak == 0 {
		P = q
		Q = x
		goto i
	}
	bf = 1
	bg = q + bf
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if bh != 0 {
		aj = aj + bf
		q = bg
		ak = ak + -1
		x = bh
		goto a5
	}
	P = bg
	Q = 0
i:
	bi = P
	bj = Q & 255
	goto a4
o:
	by = 0
	goto ap
ao:
	bx = bw + -1
	if bx != 0 {
		U = U + 1
		bw = bx
		goto an
	}
	goto o
p:
	bK = 0
	goto ax
aw:
	bJ = bI + -1
	if bJ != 0 {
		W = W + 1
		bI = bJ
		goto av
	}
	goto p
ae:
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(bO<<2+i(k[145]))), 0, 4)))
	dt = Fn65619(m, l0, ds, l2, l1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	c = dt
	goto a
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l1
	*I(p.Add(a, v(u(g))+8)) = l2
	*I(p.Add(a, v(u(g))+4)) = av
	*I(p.Add(a, u(g))) = bQ
	bW = bU + bV
	dn = Fn9424(m, bW, dj, g)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	dp = *I(p.Add(a, v(u(d))+1672))
	dq = Fn9478(m, bW)
	a = m.M
	*I(p.Add(a, v(u(d))+1672)) = dp + dq
	bX = 0
	goto ag
af:
	dm = *I(p.Add(a, v(u(d))+1672))
	bU = aw
	bV = dm
	goto m
c:
	c = 0
	goto a
a6:
	dC = *I(p.Add(a, base.MemoryEA(m, 108, 16043876, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 32, 4)))
	b6 = m.T0[dD].(func(*base.Module, i, i, i, i) i)(m, 16043876, g+28, j, A)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	b7 = 0
	if b7 < b6 {
		goto a7
	}
	b8 = b7
a8:
	ay = b8
	goto Y
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = 0
	az = 1
	goto Z
W:
	if b0 < 0 {
		goto a6
	}
	goto d
a7:
	b8 = b6
	goto a8
aa:
	b9 = j + az
	if u(b9) < u(A) {
		j = b9
		goto V
	}
	goto c
	goto c
}
func Fn65889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var es, f, b8, b9, r, d, e, br, V, et, ca, W, cb, c, D, cc i
	var cd, bs, ce, cf, aI, a7, cg, g, bt, aJ, k, ch, ci, cj, bu, X i
	var eu, a8, ev, ew, t, aK, bv, ck, a9, cl, cm, cn, Y, co, cp, cq i
	var cr, cs, aL, Z, ex, ey, ct, bw, aa, ez, eA, cu, E, ba, cv, cw i
	var cx, cy, cz, ab, cA, cB, cC, cD, cE, aM, ac, eB, eC, cF, bx, ad i
	var eD, eE, cG, by, cH, F, bz, eF, eG, eH, G, eI, bb, bA, eJ, bB i
	var K, aN, ae, af, w, ag, eK, bc, eL, eM, x, aO, bC, cI, bd, cJ i
	var cK, cL, ah, cM, cN, cO, cP, cQ, aP, ai, eN, eO, cR, bD, aj, eP i
	var eQ, cS, L, be, cT, cU, cV, cW, cX, ak, cY, cZ, c0, c1, c2, aQ i
	var al, eR, eS, c3, bE, am, eT, eU, c4, bF, bG, c5, c6, s, l, n i
	var eV, eW, eX, aR, c7, c8, N, an, eY, bf, eZ, e0, y, aS, bH, c9 i
	var bg, da, db, dc, ao, dd, de, df, dg, dh, aT, ap, e1, e2, di, bI i
	var aq, e3, e4, dj, O, bh, dk, dl, dm, dn, do, ar, dp, dq, dr, ds i
	var dt, aU, as, e5, e6, du, bJ, at, e7, e8, dv, bK, bL, dw, dx, au i
	var P, Q, e9, fa, fb, aV, dy, dz, aW, bM, bN, q, z, A, dA, bi i
	var fc, bO, bP, bj, av, bQ, fd, fe, dB, bk, bl, aw, bR, bS, bT, R i
	var S, dC, aX, ff, dD, ax, ay, dE, dF, dG, dH, dI, dJ, az, aA, dK i
	var dL, dM, bU, dN, bV, bW, fg, dO, dP, fh, bX, fi, T, dQ, fj, dR i
	var bm, fk, o, bY, dS, bZ, bn, b0, aY, b1, aZ, fl, dT, b2, fm, fn i
	var dU, C, a0, b3, dV, bo, dW, dX, dY, aB, dZ, d0, d1, d2, d3, a1 i
	var aC, fo, fp, d4, b4, aD, fq, fr, d5, U, bp, d6, d7, d8, d9, ea i
	var aE, eb, ec, ed, ee, ef, a2, aF, fs, ft, eg, b5, aG, fu, fv, eh i
	var b6, b7, ei, ej, fw, aH, ek, fx, el, fy, em, bq, en, a3, a4, a5 i
	var a6, eo, ep, eq, er i
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO j
	_, _, _, _, _, _ = eu, eI, eK, eY, fc, fl
	es = m.G0
	f = es - 16
	m.G0 = f
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b9 = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	r = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, v(u(l0))+12))
	e = r + d
	br = *I(p.Add(a, v(u(l0))+180))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 12, 4)))
	ca = V + et
	W = *I(p.Add(a, u(br)))
	cb = l3 + base.B2i32(l3-e == ca-W)
	c = l3 + l4
	D = c + -8
	if u(D) <= u(cb) {
		eo = l3
		ep = b8
		eq = b9
		goto H
	}
	cc = *I(p.Add(a, v(u(l0))+200))
	cd = 4
	if u(cd) < u(cc) {
		goto I
	}
	bs = cd
J:
	ce = 6
	if u(bs) < u(ce) {
		goto K
	}
	cf = ce
L:
	aI = c + -32
	a7 = V - W + d
	cg = V - a7
	g = l3
	bt = b8
	aJ = b9
	k = cb
M:
	ch = 1
	ci = k + ch
	cj = 0
	bu = aJ + r
	X = k - bu + ch
	if 4294967292 < u(X-d) {
		F = cj
		goto g
	}
	eu = base.B2i32(u(X) < u(d))
	if u(X) < u(d) {
		goto N
	}
	a8 = r + X
O:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	if ev != ew {
		F = cj
		goto g
	}
	t = k + 5
	aK = a8 + 4
	if u(X) < u(d) {
		goto P
	}
	bv = c
Q:
	ck = t + (bv - aK)
	if u(ck) < u(c) {
		goto R
	}
	a9 = c
S:
	cl = a9 + -3
	if u(cl) <= u(t) {
		aL = aK
		Z = t
		goto h
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if cm != cn {
		goto T
	}
	Y = 0
U:
	co = k + 9 + Y
	if u(cl) <= u(co) {
		goto V
	}
	cp = Y + 4
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(a8+8+Y)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	if cq == cr {
		Y = cp
		goto U
	}
	E = i(u(base.I32_ctz(cr^cq))>>3) + cp
i:
	if aK+E != bv {
		cH = E
		goto W
	}
	ba = t + E
	cv = c + -3
	if u(ba) < u(cv) {
		goto X
	}
	aM = e
	ac = ba
Y:
	if u(c+-1) <= u(ac) {
		bx = aM
		ad = ac
		goto j
	}
	eB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	eC = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	if eB != eC {
		bx = aM
		ad = ac
		goto j
	}
	cF = 2
	bx = aM + cF
	ad = ac + cF
j:
	if u(c) <= u(ad) {
		cG = ad
		goto Z
	}
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	cG = ad + base.B2i32(eD == eE)
Z:
	by = cG - ba
k:
	cH = by + E
W:
	F = cH + 4
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 999999999
	bz = cf + -4
	switch bz {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	}
	eF = Fn65845(m, l0, k, c, f+12)
	a = m.M
	G = eF
l:
	eI = base.B2i32(u(F) < u(G))
	if u(F) < u(G) {
		goto ac
	}
	bb = F
ad:
	if u(bb) < 4 {
		goto ae
	}
	if u(F) < u(G) {
		goto af
	}
	bA = ci
ag:
	eJ = *I(p.Add(a, v(u(f))+12))
	if u(F) < u(G) {
		goto ah
	}
	bB = 1
ai:
	if u(D) <= u(k) {
		q = bA
		z = bb
		A = bB
		goto a
	}
	K = k
	aN = bA
	ae = bb
	af = bB
aj:
	w = K + 1
	ag = w - bu
	if 4294967292 < u(ag-d) {
		s = aN
		l = ae
		n = af
		goto b
	}
	eK = base.B2i32(u(ag) < u(d))
	if u(ag) < u(d) {
		goto ak
	}
	bc = r + ag
al:
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if eL != eM {
		s = aN
		l = ae
		n = af
		goto b
	}
	x = K + 5
	aO = bc + 4
	if u(ag) < u(d) {
		goto am
	}
	bC = c
an:
	cI = x + (bC - aO)
	if u(cI) < u(c) {
		goto ao
	}
	bd = c
ap:
	cJ = bd + -3
	if u(cJ) <= u(x) {
		aP = aO
		ai = x
		goto m
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if cK != cL {
		goto aq
	}
	ah = 0
ar:
	cM = K + 9 + ah
	if u(cJ) <= u(cM) {
		goto as
	}
	cN = ah + 4
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bc+8+ah)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	if cO == cP {
		ah = cN
		goto ar
	}
	L = i(u(base.I32_ctz(cP^cO))>>3) + cN
n:
	if aO+L != bC {
		bG = L
		goto at
	}
	be = x + L
	cT = c + -3
	if u(be) < u(cT) {
		goto au
	}
	aQ = e
	al = be
av:
	if u(c+-1) <= u(al) {
		bE = aQ
		am = al
		goto o
	}
	eR = i(*H(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 2))))
	eS = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	if eR != eS {
		bE = aQ
		am = al
		goto o
	}
	c3 = 2
	bE = aQ + c3
	am = al + c3
o:
	if u(c) <= u(am) {
		c4 = am
		goto aw
	}
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))))
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	c4 = am + base.B2i32(eT == eU)
aw:
	bF = c4 - be
p:
	bG = bF + L
at:
	if 4294967291 < u(bG) {
		s = aN
		l = ae
		n = af
		goto b
	}
	c5 = bG + 4
	c6 = 3
	if c5*c6 <= ae*c6+base.I32_clz(af)+-30 {
		s = aN
		l = ae
		n = af
		goto b
	}
	s = w
	l = c5
	n = 1
b:
	*I(p.Add(a, v(u(f))+8)) = 999999999
	switch bz {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	}
	eV = Fn65845(m, l0, w, c, f+8)
	a = m.M
	aR = eV
q:
	if u(aR) < 4 {
		goto r
	}
	c7 = 2
	c8 = *I(p.Add(a, v(u(f))+8))
	if aR<<(uint(c7)%32)+base.I32_clz(c8)+-31 <= base.I32_clz(n)+l<<(uint(c7)%32)+-27 {
		goto r
	}
	aW = w
	bM = aR
	bN = c8
az:
	if u(aW) < u(D) {
		K = aW
		aN = aW
		ae = bM
		af = bN
		goto aj
	}
	q = aW
	z = bM
	A = bN
a:
	if 4 <= u(A) {
		goto aA
	}
	aw = q
	bR = aJ
	bS = z
	bT = bt
aB:
	R = aw - g
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(aI) < u(aw) {
		goto aC
	}
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	dC = 8
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(g+dC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S+dC)), 0, 8))) = fA
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = fz
	aX = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(R) {
		goto aD
	}
	*I(p.Add(a, v(u(l1))+12)) = aX + R
	ff = *I(p.Add(a, v(u(l1))+4))
	T = ff
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = A
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 2))) = h(R)
	dQ = bS + -3
	if u(dQ) < 65536 {
		goto aE
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	fj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (T - fj) >> 3
aE:
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 6, 2))) = h(dQ)
	dR = T + 8
	*I(p.Add(a, v(u(l1))+4)) = dR
	bm = aw + bS
	fk = *I(p.Add(a, v(u(l0))+220))
	if fk == 0 {
		goto aF
	}
	*I(p.Add(a, v(u(l0))+220)) = 0
aF:
	if u(bm) <= u(D) {
		goto aG
	}
	a3 = bm
	a4 = bT
	a5 = bR
	a6 = bm
e:
	if u(a6) < u(D) {
		g = a3
		bt = a4
		aJ = a5
		k = a6
		goto M
	}
	eo = a3
	ep = a4
	eq = a5
H:
	*I(p.Add(a, v(u(l2))+4)) = ep
	*I(p.Add(a, u(l2))) = eq
	m.G0 = f + 16
	return c - eo
I:
	bs = cc
	goto J
K:
	cf = bs
	goto L
N:
	a8 = V + (X - a7)
	goto O
P:
	bv = W
	goto Q
T:
	E = i(u(base.I32_ctz(cn^cm)) >> 3)
	goto i
h:
	if u(a9+-1) <= u(Z) {
		bw = aL
		aa = Z
		goto t
	}
	ex = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))))
	ey = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	if ex != ey {
		bw = aL
		aa = Z
		goto t
	}
	ct = 2
	bw = aL + ct
	aa = Z + ct
t:
	if u(a9) <= u(aa) {
		cu = aa
		goto aH
	}
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	cu = aa + base.B2i32(ez == eA)
aH:
	E = cu - t
	goto i
R:
	a9 = ck
	goto S
V:
	cs = 4
	aL = aK + Y + cs
	Z = t + Y + cs
	goto h
aI:
	by = i(u(base.I32_ctz(cx^cw)) >> 3)
	goto k
X:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if cw != cx {
		goto aI
	}
	cy = 4
	cz = t + E
	ab = 0
aJ:
	cA = cz + cy + ab
	if u(cv) <= u(cA) {
		goto aK
	}
	cB = ab + 4
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(e+cy+ab)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	if cC == cD {
		ab = cB
		goto aJ
	}
	by = i(u(base.I32_ctz(cD^cC))>>3) + cB
	goto k
aK:
	cE = 4
	aM = e + ab + cE
	ac = cz + ab + cE
	goto Y
ab:
	eH = Fn65847(m, l0, k, c, f+12)
	a = m.M
	G = eH
	goto l
aa:
	eG = Fn65846(m, l0, k, c, f+12)
	a = m.M
	G = eG
	goto l
u:
	a3 = o
	a4 = aY
	a5 = bn
	a6 = o
	goto e
ae:
	en = k - g
	*I(p.Add(a, v(u(l0))+220)) = base.B2i32(2047 < u(en))
	a3 = g
	a4 = bt
	a5 = aJ
	a6 = k + i(u(en)>>8) + 1
	goto e
ac:
	bb = G
	goto ad
af:
	bA = k
	goto ag
ah:
	bB = eJ
	goto ai
ak:
	bc = V + (ag - a7)
	goto al
am:
	bC = W
	goto an
aq:
	L = i(u(base.I32_ctz(cL^cK)) >> 3)
	goto n
m:
	if u(bd+-1) <= u(ai) {
		bD = aP
		aj = ai
		goto v
	}
	eN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 2))))
	eO = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if eN != eO {
		bD = aP
		aj = ai
		goto v
	}
	cR = 2
	bD = aP + cR
	aj = ai + cR
v:
	if u(bd) <= u(aj) {
		cS = aj
		goto aL
	}
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))))
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	cS = aj + base.B2i32(eP == eQ)
aL:
	L = cS - x
	goto n
ao:
	bd = cI
	goto ap
as:
	cQ = 4
	aP = aO + ah + cQ
	ai = x + ah + cQ
	goto m
aM:
	bF = i(u(base.I32_ctz(cV^cU)) >> 3)
	goto p
au:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	if cU != cV {
		goto aM
	}
	cW = 4
	cX = x + L
	ak = 0
aN:
	cY = cX + cW + ak
	if u(cT) <= u(cY) {
		goto aO
	}
	cZ = ak + 4
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(e+cW+ak)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 4)))
	if c0 == c1 {
		ak = cZ
		goto aN
	}
	bF = i(u(base.I32_ctz(c1^c0))>>3) + cZ
	goto p
aO:
	c2 = 4
	aQ = e + ak + c2
	al = cX + ak + c2
	goto av
ay:
	eX = Fn65847(m, l0, w, c, f+8)
	a = m.M
	aR = eX
	goto q
ax:
	eW = Fn65846(m, l0, w, c, f+8)
	a = m.M
	aR = eW
	goto q
r:
	if u(D) <= u(w) {
		q = s
		z = l
		A = n
		goto a
	}
	N = K + 2
	an = N - bu
	if 4294967292 < u(an-d) {
		au = s
		P = l
		Q = n
		goto c
	}
	eY = base.B2i32(u(an) < u(d))
	if u(an) < u(d) {
		goto aP
	}
	bf = r + an
aQ:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if eZ != e0 {
		au = s
		P = l
		Q = n
		goto c
	}
	y = K + 6
	aS = bf + 4
	if u(an) < u(d) {
		goto aR
	}
	bH = c
aS:
	c9 = y + (bH - aS)
	if u(c9) < u(c) {
		goto aT
	}
	bg = c
aU:
	da = bg + -3
	if u(da) <= u(y) {
		aT = aS
		ap = y
		goto w
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if db != dc {
		goto aV
	}
	ao = 0
aW:
	dd = K + 10 + ao
	if u(da) <= u(dd) {
		goto aX
	}
	de = ao + 4
	df = *I(p.Add(a, base.MemoryEA(m, v(u(bf+8+ao)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 4)))
	if df == dg {
		ao = de
		goto aW
	}
	O = i(u(base.I32_ctz(dg^df))>>3) + de
x:
	if aS+O != bH {
		bL = O
		goto aY
	}
	bh = y + O
	dk = c + -3
	if u(bh) < u(dk) {
		goto aZ
	}
	aU = e
	as = bh
a0:
	if u(c+-1) <= u(as) {
		bJ = aU
		at = as
		goto y
	}
	e5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 2))))
	e6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))))
	if e5 != e6 {
		bJ = aU
		at = as
		goto y
	}
	du = 2
	bJ = aU + du
	at = as + du
y:
	if u(c) <= u(at) {
		dv = at
		goto a1
	}
	e7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	e8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	dv = at + base.B2i32(e7 == e8)
a1:
	bK = dv - bh
z:
	bL = bK + O
aY:
	if 4294967291 < u(bL) {
		au = s
		P = l
		Q = n
		goto c
	}
	dw = bL + 4
	dx = 2
	if dw<<(uint(dx)%32) <= base.I32_clz(n)+l<<(uint(dx)%32)+-30 {
		au = s
		P = l
		Q = n
		goto c
	}
	au = N
	P = dw
	Q = 1
c:
	*I(p.Add(a, v(u(f))+4)) = 999999999
	switch bz {
	default:
	case 1:
		goto a2
	case 2:
		goto a3
	}
	e9 = Fn65845(m, l0, N, c, f+4)
	a = m.M
	aV = e9
A:
	if u(aV) < 4 {
		q = au
		z = P
		A = Q
		goto a
	}
	dy = 2
	dz = *I(p.Add(a, v(u(f))+4))
	if aV<<(uint(dy)%32)+base.I32_clz(dz)+-31 <= base.I32_clz(Q)+P<<(uint(dy)%32)+-24 {
		q = au
		z = P
		A = Q
		goto a
	}
	aW = N
	bM = aV
	bN = dz
	goto az
aP:
	bf = V + (an - a7)
	goto aQ
aR:
	bH = W
	goto aS
aV:
	O = i(u(base.I32_ctz(dc^db)) >> 3)
	goto x
w:
	if u(bg+-1) <= u(ap) {
		bI = aT
		aq = ap
		goto B
	}
	e1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))))
	e2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	if e1 != e2 {
		bI = aT
		aq = ap
		goto B
	}
	di = 2
	bI = aT + di
	aq = ap + di
B:
	if u(bg) <= u(aq) {
		dj = aq
		goto a4
	}
	e3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))))
	e4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	dj = aq + base.B2i32(e3 == e4)
a4:
	O = dj - y
	goto x
aT:
	bg = c9
	goto aU
aX:
	dh = 4
	aT = aS + ao + dh
	ap = y + ao + dh
	goto w
a5:
	bK = i(u(base.I32_ctz(dm^dl)) >> 3)
	goto z
aZ:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if dl != dm {
		goto a5
	}
	dn = 4
	do = y + O
	ar = 0
a6:
	dp = do + dn + ar
	if u(dk) <= u(dp) {
		goto a7
	}
	dq = ar + 4
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(e+dn+ar)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 4)))
	if dr == ds {
		ar = dq
		goto a6
	}
	bK = i(u(base.I32_ctz(ds^dr))>>3) + dq
	goto z
a7:
	dt = 4
	aU = e + ar + dt
	as = do + ar + dt
	goto a0
a3:
	fb = Fn65847(m, l0, N, c, f+4)
	a = m.M
	aV = fb
	goto A
a2:
	fa = Fn65846(m, l0, N, c, f+4)
	a = m.M
	aV = fa
	goto A
aA:
	if u(q) <= u(g) {
		bk = q
		bl = z
		goto f
	}
	dA = q - (A + r)
	bi = dA + 3
	fc = base.B2i32(u(bi) < u(d))
	if u(bi) < u(d) {
		goto a8
	}
	bO = r
a9:
	if u(bi) < u(d) {
		goto ba
	}
	bP = e
bb:
	if u(bO+bi) <= u(bP) {
		bk = q
		bl = z
		goto f
	}
	bj = bO + dA + 2
	av = q + -1
	bQ = z
bc:
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	fe = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	if fd != fe {
		goto bd
	}
	dB = bQ + 1
	if u(av) <= u(g) {
		goto be
	}
	if u(bP) < u(bj) {
		bj = bj + -1
		av = av + -1
		bQ = dB
		goto bc
	}
be:
	bk = av + 0
	bl = dB
f:
	aw = bk
	bR = A + -3
	bS = bl
	bT = aJ
	goto aB
a8:
	bO = cg
	goto a9
ba:
	bP = ca
	goto bb
bd:
	bk = av + 1
	bl = bQ
	goto f
d:
	fh = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = fh + R
	bX = *I(p.Add(a, v(u(l1))+4))
	if u(R) < 65536 {
		T = bX
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	fi = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (bX - fi) >> 3
	T = bX
	goto s
aC:
	if u(aI) < u(g) {
		bU = g
		dN = S
		goto bf
	}
	fH = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	dH = 8
	fI = *J(p.Add(a, base.MemoryEA(m, v(u(g+dH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S+dH)), 0, 8))) = fI
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = fH
	dI = aI - g
	dJ = S + dI
	if dI < 17 {
		goto bg
	}
	az = S + 16
	aA = g + 32
bh:
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(aA+-16)), 0, 8)))
	dK = 8
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(aA+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+dK)), 0, 8))) = fK
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = fJ
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	fM = *J(p.Add(a, base.MemoryEA(m, v(u(aA+dK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+24)), 0, 8))) = fM
	*J(p.Add(a, base.MemoryEA(m, v(u(az+16)), 0, 8))) = fL
	dL = 32
	dM = az + dL
	if u(dM) < u(dJ) {
		az = dM
		aA = aA + dL
		goto bh
	}
bg:
	bU = aI
	dN = dJ
bf:
	if u(aw) <= u(bU) {
		goto d
	}
	bV = bU
	bW = dN
bi:
	fg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))) = b(fg)
	dO = 1
	dP = bV + dO
	if dP != aw {
		bV = dP
		bW = bW + dO
		goto bi
	}
	goto d
aD:
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	dD = 24
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(g+dD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX+dD)), 0, 8))) = fC
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 8))) = fB
	if R < 33 {
		goto d
	}
	ax = aX + 32
	ay = g + 48
bj:
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(ay+-16)), 0, 8)))
	dE = 8
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(ay+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+dE)), 0, 8))) = fE
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = fD
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	fG = *J(p.Add(a, base.MemoryEA(m, v(u(ay+dE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+24)), 0, 8))) = fG
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+16)), 0, 8))) = fF
	dF = 32
	dG = ax + dF
	if u(dG) < u(aX+R) {
		ax = dG
		ay = ay + dF
		goto bj
	}
	goto d
aG:
	bY = bm
	bZ = dR
	b0 = bR
	b1 = bT
	o = bY
	dS = bZ
	bn = b0
	aY = b1
bk:
	aZ = o - (aY + r)
	if 4294967292 < u(aZ-d) {
		goto u
	}
	fl = base.B2i32(u(aZ) < u(d))
	if u(aZ) < u(d) {
		goto bl
	}
	dT = r
bm:
	b2 = dT + aZ
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if fm != fn {
		goto u
	}
	dU = 4
	C = o + dU
	a0 = b2 + dU
	if u(aZ) < u(d) {
		goto bn
	}
	b3 = c
bo:
	dV = C + (b3 - a0)
	if u(dV) < u(c) {
		goto bp
	}
	bo = c
bq:
	dW = bo + -3
	if u(dW) <= u(C) {
		a1 = a0
		aC = C
		goto C
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if dX != dY {
		goto br
	}
	er = 8
	aB = 0
bs:
	dZ = o + er + aB
	if u(dW) <= u(dZ) {
		goto bt
	}
	d0 = aB + 4
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+er+aB)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 4)))
	if d1 == d2 {
		aB = d0
		goto bs
	}
	U = i(u(base.I32_ctz(d2^d1))>>3) + d0
D:
	if a0+U != b3 {
		b7 = U
		goto bu
	}
	bp = C + U
	d6 = c + -3
	if u(bp) < u(d6) {
		goto bv
	}
	a2 = e
	aF = bp
bw:
	if u(c+-1) <= u(aF) {
		b5 = a2
		aG = aF
		goto E
	}
	fs = i(*H(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 2))))
	ft = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	if fs != ft {
		b5 = a2
		aG = aF
		goto E
	}
	eg = 2
	b5 = a2 + eg
	aG = aF + eg
E:
	if u(c) <= u(aG) {
		eh = aG
		goto bx
	}
	fu = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))))
	fv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	eh = aG + base.B2i32(fu == fv)
bx:
	b6 = eh - bp
F:
	b7 = b6 + U
bu:
	if u(aI) < u(o) {
		aH = dS
		goto by
	}
	fN = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	ei = *I(p.Add(a, v(u(l1))+12))
	ej = 8
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(o+ej)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ei+ej)), 0, 8))) = fO
	*J(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 8))) = fN
	fw = *I(p.Add(a, v(u(l1))+4))
	aH = fw
by:
	ek = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = ek
	fx = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 2))) = h(fx)
	el = b7 + ek
	if u(el) < 65536 {
		goto bz
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	fy = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (aH - fy) >> 3
bz:
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 6, 2))) = h(el)
	em = aH + 8
	*I(p.Add(a, v(u(l1))+4)) = em
	bq = o + b7 + 4
	if u(bq) <= u(D) {
		bY = bq
		bZ = em
		b0 = aY
		b1 = bn
		o = bY
		dS = bZ
		bn = b0
		aY = b1
		goto bk
	}
	a3 = bq
	a4 = bn
	a5 = aY
	a6 = bq
	goto e
bl:
	dT = cg
	goto bm
bn:
	b3 = W
	goto bo
br:
	U = i(u(base.I32_ctz(dY^dX)) >> 3)
	goto D
C:
	if u(bo+-1) <= u(aC) {
		b4 = a1
		aD = aC
		goto G
	}
	fo = i(*H(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 2))))
	fp = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	if fo != fp {
		b4 = a1
		aD = aC
		goto G
	}
	d4 = 2
	b4 = a1 + d4
	aD = aC + d4
G:
	if u(bo) <= u(aD) {
		d5 = aD
		goto bA
	}
	fq = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 1))))
	fr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	d5 = aD + base.B2i32(fq == fr)
bA:
	U = d5 - C
	goto D
bp:
	bo = dV
	goto bq
bt:
	d3 = 4
	a1 = a0 + aB + d3
	aC = C + aB + d3
	goto C
bB:
	b6 = i(u(base.I32_ctz(d8^d7)) >> 3)
	goto F
bv:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	if d7 != d8 {
		goto bB
	}
	d9 = 4
	ea = C + U
	aE = 0
bC:
	eb = ea + d9 + aE
	if u(d6) <= u(eb) {
		goto bD
	}
	ec = aE + 4
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(e+d9+aE)), 0, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 4)))
	if ed == ee {
		aE = ec
		goto bC
	}
	b6 = i(u(base.I32_ctz(ee^ed))>>3) + ec
	goto F
bD:
	ef = 4
	a2 = e + aE + ef
	aF = ea + aE + ef
	goto bw
}
func Fn65890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var es, f, b8, b9, r, d, e, br, V, et, ca, W, cb, c, D, cc i
	var cd, bs, ce, cf, aI, a7, cg, g, bt, aJ, k, ch, ci, cj, bu, X i
	var eu, a8, ev, ew, t, aK, bv, ck, a9, cl, cm, cn, Y, co, cp, cq i
	var cr, cs, aL, Z, ex, ey, ct, bw, aa, ez, eA, cu, E, ba, cv, cw i
	var cx, cy, cz, ab, cA, cB, cC, cD, cE, aM, ac, eB, eC, cF, bx, ad i
	var eD, eE, cG, by, cH, F, bz, eF, eG, eH, G, eI, bb, bA, eJ, bB i
	var K, aN, ae, af, w, ag, eK, bc, eL, eM, x, aO, bC, cI, bd, cJ i
	var cK, cL, ah, cM, cN, cO, cP, cQ, aP, ai, eN, eO, cR, bD, aj, eP i
	var eQ, cS, L, be, cT, cU, cV, cW, cX, ak, cY, cZ, c0, c1, c2, aQ i
	var al, eR, eS, c3, bE, am, eT, eU, c4, bF, bG, c5, c6, s, l, n i
	var eV, eW, eX, aR, c7, c8, N, an, eY, bf, eZ, e0, y, aS, bH, c9 i
	var bg, da, db, dc, ao, dd, de, df, dg, dh, aT, ap, e1, e2, di, bI i
	var aq, e3, e4, dj, O, bh, dk, dl, dm, dn, do, ar, dp, dq, dr, ds i
	var dt, aU, as, e5, e6, du, bJ, at, e7, e8, dv, bK, bL, dw, dx, au i
	var P, Q, e9, fa, fb, aV, dy, dz, aW, bM, bN, q, z, A, dA, bi i
	var fc, bO, bP, bj, av, bQ, fd, fe, dB, bk, bl, aw, bR, bS, bT, R i
	var S, dC, aX, ff, dD, ax, ay, dE, dF, dG, dH, dI, dJ, az, aA, dK i
	var dL, dM, bU, dN, bV, bW, fg, dO, dP, fh, bX, fi, T, dQ, fj, dR i
	var bm, fk, o, bY, dS, bZ, bn, b0, aY, b1, aZ, fl, dT, b2, fm, fn i
	var dU, C, a0, b3, dV, bo, dW, dX, dY, aB, dZ, d0, d1, d2, d3, a1 i
	var aC, fo, fp, d4, b4, aD, fq, fr, d5, U, bp, d6, d7, d8, d9, ea i
	var aE, eb, ec, ed, ee, ef, a2, aF, fs, ft, eg, b5, aG, fu, fv, eh i
	var b6, b7, ei, ej, fw, aH, ek, fx, el, fy, em, bq, en, a3, a4, a5 i
	var a6, eo, ep, eq, er i
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO j
	_, _, _, _, _, _ = eu, eI, eK, eY, fc, fl
	es = m.G0
	f = es - 16
	m.G0 = f
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b9 = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	r = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, v(u(l0))+12))
	e = r + d
	br = *I(p.Add(a, v(u(l0))+180))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 12, 4)))
	ca = V + et
	W = *I(p.Add(a, u(br)))
	cb = l3 + base.B2i32(l3-e == ca-W)
	c = l3 + l4
	D = c + -8
	if u(D) <= u(cb) {
		eo = l3
		ep = b8
		eq = b9
		goto H
	}
	cc = *I(p.Add(a, v(u(l0))+200))
	cd = 4
	if u(cd) < u(cc) {
		goto I
	}
	bs = cd
J:
	ce = 6
	if u(bs) < u(ce) {
		goto K
	}
	cf = ce
L:
	aI = c + -32
	a7 = V - W + d
	cg = V - a7
	g = l3
	bt = b8
	aJ = b9
	k = cb
M:
	ch = 1
	ci = k + ch
	cj = 0
	bu = aJ + r
	X = k - bu + ch
	if 4294967292 < u(X-d) {
		F = cj
		goto g
	}
	eu = base.B2i32(u(X) < u(d))
	if u(X) < u(d) {
		goto N
	}
	a8 = r + X
O:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	if ev != ew {
		F = cj
		goto g
	}
	t = k + 5
	aK = a8 + 4
	if u(X) < u(d) {
		goto P
	}
	bv = c
Q:
	ck = t + (bv - aK)
	if u(ck) < u(c) {
		goto R
	}
	a9 = c
S:
	cl = a9 + -3
	if u(cl) <= u(t) {
		aL = aK
		Z = t
		goto h
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if cm != cn {
		goto T
	}
	Y = 0
U:
	co = k + 9 + Y
	if u(cl) <= u(co) {
		goto V
	}
	cp = Y + 4
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(a8+8+Y)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	if cq == cr {
		Y = cp
		goto U
	}
	E = i(u(base.I32_ctz(cr^cq))>>3) + cp
i:
	if aK+E != bv {
		cH = E
		goto W
	}
	ba = t + E
	cv = c + -3
	if u(ba) < u(cv) {
		goto X
	}
	aM = e
	ac = ba
Y:
	if u(c+-1) <= u(ac) {
		bx = aM
		ad = ac
		goto j
	}
	eB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	eC = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	if eB != eC {
		bx = aM
		ad = ac
		goto j
	}
	cF = 2
	bx = aM + cF
	ad = ac + cF
j:
	if u(c) <= u(ad) {
		cG = ad
		goto Z
	}
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	cG = ad + base.B2i32(eD == eE)
Z:
	by = cG - ba
k:
	cH = by + E
W:
	F = cH + 4
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 999999999
	bz = cf + -4
	switch bz {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	}
	eF = Fn65849(m, l0, k, c, f+12)
	a = m.M
	G = eF
l:
	eI = base.B2i32(u(F) < u(G))
	if u(F) < u(G) {
		goto ac
	}
	bb = F
ad:
	if u(bb) < 4 {
		goto ae
	}
	if u(F) < u(G) {
		goto af
	}
	bA = ci
ag:
	eJ = *I(p.Add(a, v(u(f))+12))
	if u(F) < u(G) {
		goto ah
	}
	bB = 1
ai:
	if u(D) <= u(k) {
		q = bA
		z = bb
		A = bB
		goto a
	}
	K = k
	aN = bA
	ae = bb
	af = bB
aj:
	w = K + 1
	ag = w - bu
	if 4294967292 < u(ag-d) {
		s = aN
		l = ae
		n = af
		goto b
	}
	eK = base.B2i32(u(ag) < u(d))
	if u(ag) < u(d) {
		goto ak
	}
	bc = r + ag
al:
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if eL != eM {
		s = aN
		l = ae
		n = af
		goto b
	}
	x = K + 5
	aO = bc + 4
	if u(ag) < u(d) {
		goto am
	}
	bC = c
an:
	cI = x + (bC - aO)
	if u(cI) < u(c) {
		goto ao
	}
	bd = c
ap:
	cJ = bd + -3
	if u(cJ) <= u(x) {
		aP = aO
		ai = x
		goto m
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if cK != cL {
		goto aq
	}
	ah = 0
ar:
	cM = K + 9 + ah
	if u(cJ) <= u(cM) {
		goto as
	}
	cN = ah + 4
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bc+8+ah)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	if cO == cP {
		ah = cN
		goto ar
	}
	L = i(u(base.I32_ctz(cP^cO))>>3) + cN
n:
	if aO+L != bC {
		bG = L
		goto at
	}
	be = x + L
	cT = c + -3
	if u(be) < u(cT) {
		goto au
	}
	aQ = e
	al = be
av:
	if u(c+-1) <= u(al) {
		bE = aQ
		am = al
		goto o
	}
	eR = i(*H(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 2))))
	eS = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	if eR != eS {
		bE = aQ
		am = al
		goto o
	}
	c3 = 2
	bE = aQ + c3
	am = al + c3
o:
	if u(c) <= u(am) {
		c4 = am
		goto aw
	}
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))))
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	c4 = am + base.B2i32(eT == eU)
aw:
	bF = c4 - be
p:
	bG = bF + L
at:
	if 4294967291 < u(bG) {
		s = aN
		l = ae
		n = af
		goto b
	}
	c5 = bG + 4
	c6 = 3
	if c5*c6 <= ae*c6+base.I32_clz(af)+-30 {
		s = aN
		l = ae
		n = af
		goto b
	}
	s = w
	l = c5
	n = 1
b:
	*I(p.Add(a, v(u(f))+8)) = 999999999
	switch bz {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	}
	eV = Fn65849(m, l0, w, c, f+8)
	a = m.M
	aR = eV
q:
	if u(aR) < 4 {
		goto r
	}
	c7 = 2
	c8 = *I(p.Add(a, v(u(f))+8))
	if aR<<(uint(c7)%32)+base.I32_clz(c8)+-31 <= base.I32_clz(n)+l<<(uint(c7)%32)+-27 {
		goto r
	}
	aW = w
	bM = aR
	bN = c8
az:
	if u(aW) < u(D) {
		K = aW
		aN = aW
		ae = bM
		af = bN
		goto aj
	}
	q = aW
	z = bM
	A = bN
a:
	if 4 <= u(A) {
		goto aA
	}
	aw = q
	bR = aJ
	bS = z
	bT = bt
aB:
	R = aw - g
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(aI) < u(aw) {
		goto aC
	}
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	dC = 8
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(g+dC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S+dC)), 0, 8))) = fA
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = fz
	aX = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(R) {
		goto aD
	}
	*I(p.Add(a, v(u(l1))+12)) = aX + R
	ff = *I(p.Add(a, v(u(l1))+4))
	T = ff
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = A
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 2))) = h(R)
	dQ = bS + -3
	if u(dQ) < 65536 {
		goto aE
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	fj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (T - fj) >> 3
aE:
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 6, 2))) = h(dQ)
	dR = T + 8
	*I(p.Add(a, v(u(l1))+4)) = dR
	bm = aw + bS
	fk = *I(p.Add(a, v(u(l0))+220))
	if fk == 0 {
		goto aF
	}
	*I(p.Add(a, v(u(l0))+220)) = 0
aF:
	if u(bm) <= u(D) {
		goto aG
	}
	a3 = bm
	a4 = bT
	a5 = bR
	a6 = bm
e:
	if u(a6) < u(D) {
		g = a3
		bt = a4
		aJ = a5
		k = a6
		goto M
	}
	eo = a3
	ep = a4
	eq = a5
H:
	*I(p.Add(a, v(u(l2))+4)) = ep
	*I(p.Add(a, u(l2))) = eq
	m.G0 = f + 16
	return c - eo
I:
	bs = cc
	goto J
K:
	cf = bs
	goto L
N:
	a8 = V + (X - a7)
	goto O
P:
	bv = W
	goto Q
T:
	E = i(u(base.I32_ctz(cn^cm)) >> 3)
	goto i
h:
	if u(a9+-1) <= u(Z) {
		bw = aL
		aa = Z
		goto t
	}
	ex = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))))
	ey = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	if ex != ey {
		bw = aL
		aa = Z
		goto t
	}
	ct = 2
	bw = aL + ct
	aa = Z + ct
t:
	if u(a9) <= u(aa) {
		cu = aa
		goto aH
	}
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	cu = aa + base.B2i32(ez == eA)
aH:
	E = cu - t
	goto i
R:
	a9 = ck
	goto S
V:
	cs = 4
	aL = aK + Y + cs
	Z = t + Y + cs
	goto h
aI:
	by = i(u(base.I32_ctz(cx^cw)) >> 3)
	goto k
X:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if cw != cx {
		goto aI
	}
	cy = 4
	cz = t + E
	ab = 0
aJ:
	cA = cz + cy + ab
	if u(cv) <= u(cA) {
		goto aK
	}
	cB = ab + 4
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(e+cy+ab)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	if cC == cD {
		ab = cB
		goto aJ
	}
	by = i(u(base.I32_ctz(cD^cC))>>3) + cB
	goto k
aK:
	cE = 4
	aM = e + ab + cE
	ac = cz + ab + cE
	goto Y
ab:
	eH = Fn65851(m, l0, k, c, f+12)
	a = m.M
	G = eH
	goto l
aa:
	eG = Fn65850(m, l0, k, c, f+12)
	a = m.M
	G = eG
	goto l
u:
	a3 = o
	a4 = aY
	a5 = bn
	a6 = o
	goto e
ae:
	en = k - g
	*I(p.Add(a, v(u(l0))+220)) = base.B2i32(2047 < u(en))
	a3 = g
	a4 = bt
	a5 = aJ
	a6 = k + i(u(en)>>8) + 1
	goto e
ac:
	bb = G
	goto ad
af:
	bA = k
	goto ag
ah:
	bB = eJ
	goto ai
ak:
	bc = V + (ag - a7)
	goto al
am:
	bC = W
	goto an
aq:
	L = i(u(base.I32_ctz(cL^cK)) >> 3)
	goto n
m:
	if u(bd+-1) <= u(ai) {
		bD = aP
		aj = ai
		goto v
	}
	eN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 2))))
	eO = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if eN != eO {
		bD = aP
		aj = ai
		goto v
	}
	cR = 2
	bD = aP + cR
	aj = ai + cR
v:
	if u(bd) <= u(aj) {
		cS = aj
		goto aL
	}
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))))
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	cS = aj + base.B2i32(eP == eQ)
aL:
	L = cS - x
	goto n
ao:
	bd = cI
	goto ap
as:
	cQ = 4
	aP = aO + ah + cQ
	ai = x + ah + cQ
	goto m
aM:
	bF = i(u(base.I32_ctz(cV^cU)) >> 3)
	goto p
au:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	if cU != cV {
		goto aM
	}
	cW = 4
	cX = x + L
	ak = 0
aN:
	cY = cX + cW + ak
	if u(cT) <= u(cY) {
		goto aO
	}
	cZ = ak + 4
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(e+cW+ak)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 4)))
	if c0 == c1 {
		ak = cZ
		goto aN
	}
	bF = i(u(base.I32_ctz(c1^c0))>>3) + cZ
	goto p
aO:
	c2 = 4
	aQ = e + ak + c2
	al = cX + ak + c2
	goto av
ay:
	eX = Fn65851(m, l0, w, c, f+8)
	a = m.M
	aR = eX
	goto q
ax:
	eW = Fn65850(m, l0, w, c, f+8)
	a = m.M
	aR = eW
	goto q
r:
	if u(D) <= u(w) {
		q = s
		z = l
		A = n
		goto a
	}
	N = K + 2
	an = N - bu
	if 4294967292 < u(an-d) {
		au = s
		P = l
		Q = n
		goto c
	}
	eY = base.B2i32(u(an) < u(d))
	if u(an) < u(d) {
		goto aP
	}
	bf = r + an
aQ:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if eZ != e0 {
		au = s
		P = l
		Q = n
		goto c
	}
	y = K + 6
	aS = bf + 4
	if u(an) < u(d) {
		goto aR
	}
	bH = c
aS:
	c9 = y + (bH - aS)
	if u(c9) < u(c) {
		goto aT
	}
	bg = c
aU:
	da = bg + -3
	if u(da) <= u(y) {
		aT = aS
		ap = y
		goto w
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if db != dc {
		goto aV
	}
	ao = 0
aW:
	dd = K + 10 + ao
	if u(da) <= u(dd) {
		goto aX
	}
	de = ao + 4
	df = *I(p.Add(a, base.MemoryEA(m, v(u(bf+8+ao)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 4)))
	if df == dg {
		ao = de
		goto aW
	}
	O = i(u(base.I32_ctz(dg^df))>>3) + de
x:
	if aS+O != bH {
		bL = O
		goto aY
	}
	bh = y + O
	dk = c + -3
	if u(bh) < u(dk) {
		goto aZ
	}
	aU = e
	as = bh
a0:
	if u(c+-1) <= u(as) {
		bJ = aU
		at = as
		goto y
	}
	e5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 2))))
	e6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))))
	if e5 != e6 {
		bJ = aU
		at = as
		goto y
	}
	du = 2
	bJ = aU + du
	at = as + du
y:
	if u(c) <= u(at) {
		dv = at
		goto a1
	}
	e7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	e8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	dv = at + base.B2i32(e7 == e8)
a1:
	bK = dv - bh
z:
	bL = bK + O
aY:
	if 4294967291 < u(bL) {
		au = s
		P = l
		Q = n
		goto c
	}
	dw = bL + 4
	dx = 2
	if dw<<(uint(dx)%32) <= base.I32_clz(n)+l<<(uint(dx)%32)+-30 {
		au = s
		P = l
		Q = n
		goto c
	}
	au = N
	P = dw
	Q = 1
c:
	*I(p.Add(a, v(u(f))+4)) = 999999999
	switch bz {
	default:
	case 1:
		goto a2
	case 2:
		goto a3
	}
	e9 = Fn65849(m, l0, N, c, f+4)
	a = m.M
	aV = e9
A:
	if u(aV) < 4 {
		q = au
		z = P
		A = Q
		goto a
	}
	dy = 2
	dz = *I(p.Add(a, v(u(f))+4))
	if aV<<(uint(dy)%32)+base.I32_clz(dz)+-31 <= base.I32_clz(Q)+P<<(uint(dy)%32)+-24 {
		q = au
		z = P
		A = Q
		goto a
	}
	aW = N
	bM = aV
	bN = dz
	goto az
aP:
	bf = V + (an - a7)
	goto aQ
aR:
	bH = W
	goto aS
aV:
	O = i(u(base.I32_ctz(dc^db)) >> 3)
	goto x
w:
	if u(bg+-1) <= u(ap) {
		bI = aT
		aq = ap
		goto B
	}
	e1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))))
	e2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	if e1 != e2 {
		bI = aT
		aq = ap
		goto B
	}
	di = 2
	bI = aT + di
	aq = ap + di
B:
	if u(bg) <= u(aq) {
		dj = aq
		goto a4
	}
	e3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))))
	e4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	dj = aq + base.B2i32(e3 == e4)
a4:
	O = dj - y
	goto x
aT:
	bg = c9
	goto aU
aX:
	dh = 4
	aT = aS + ao + dh
	ap = y + ao + dh
	goto w
a5:
	bK = i(u(base.I32_ctz(dm^dl)) >> 3)
	goto z
aZ:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if dl != dm {
		goto a5
	}
	dn = 4
	do = y + O
	ar = 0
a6:
	dp = do + dn + ar
	if u(dk) <= u(dp) {
		goto a7
	}
	dq = ar + 4
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(e+dn+ar)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 4)))
	if dr == ds {
		ar = dq
		goto a6
	}
	bK = i(u(base.I32_ctz(ds^dr))>>3) + dq
	goto z
a7:
	dt = 4
	aU = e + ar + dt
	as = do + ar + dt
	goto a0
a3:
	fb = Fn65851(m, l0, N, c, f+4)
	a = m.M
	aV = fb
	goto A
a2:
	fa = Fn65850(m, l0, N, c, f+4)
	a = m.M
	aV = fa
	goto A
aA:
	if u(q) <= u(g) {
		bk = q
		bl = z
		goto f
	}
	dA = q - (A + r)
	bi = dA + 3
	fc = base.B2i32(u(bi) < u(d))
	if u(bi) < u(d) {
		goto a8
	}
	bO = r
a9:
	if u(bi) < u(d) {
		goto ba
	}
	bP = e
bb:
	if u(bO+bi) <= u(bP) {
		bk = q
		bl = z
		goto f
	}
	bj = bO + dA + 2
	av = q + -1
	bQ = z
bc:
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	fe = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	if fd != fe {
		goto bd
	}
	dB = bQ + 1
	if u(av) <= u(g) {
		goto be
	}
	if u(bP) < u(bj) {
		bj = bj + -1
		av = av + -1
		bQ = dB
		goto bc
	}
be:
	bk = av + 0
	bl = dB
f:
	aw = bk
	bR = A + -3
	bS = bl
	bT = aJ
	goto aB
a8:
	bO = cg
	goto a9
ba:
	bP = ca
	goto bb
bd:
	bk = av + 1
	bl = bQ
	goto f
d:
	fh = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = fh + R
	bX = *I(p.Add(a, v(u(l1))+4))
	if u(R) < 65536 {
		T = bX
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	fi = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (bX - fi) >> 3
	T = bX
	goto s
aC:
	if u(aI) < u(g) {
		bU = g
		dN = S
		goto bf
	}
	fH = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	dH = 8
	fI = *J(p.Add(a, base.MemoryEA(m, v(u(g+dH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S+dH)), 0, 8))) = fI
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = fH
	dI = aI - g
	dJ = S + dI
	if dI < 17 {
		goto bg
	}
	az = S + 16
	aA = g + 32
bh:
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(aA+-16)), 0, 8)))
	dK = 8
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(aA+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+dK)), 0, 8))) = fK
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = fJ
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	fM = *J(p.Add(a, base.MemoryEA(m, v(u(aA+dK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+24)), 0, 8))) = fM
	*J(p.Add(a, base.MemoryEA(m, v(u(az+16)), 0, 8))) = fL
	dL = 32
	dM = az + dL
	if u(dM) < u(dJ) {
		az = dM
		aA = aA + dL
		goto bh
	}
bg:
	bU = aI
	dN = dJ
bf:
	if u(aw) <= u(bU) {
		goto d
	}
	bV = bU
	bW = dN
bi:
	fg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))) = b(fg)
	dO = 1
	dP = bV + dO
	if dP != aw {
		bV = dP
		bW = bW + dO
		goto bi
	}
	goto d
aD:
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	dD = 24
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(g+dD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX+dD)), 0, 8))) = fC
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 8))) = fB
	if R < 33 {
		goto d
	}
	ax = aX + 32
	ay = g + 48
bj:
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(ay+-16)), 0, 8)))
	dE = 8
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(ay+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+dE)), 0, 8))) = fE
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = fD
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	fG = *J(p.Add(a, base.MemoryEA(m, v(u(ay+dE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+24)), 0, 8))) = fG
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+16)), 0, 8))) = fF
	dF = 32
	dG = ax + dF
	if u(dG) < u(aX+R) {
		ax = dG
		ay = ay + dF
		goto bj
	}
	goto d
aG:
	bY = bm
	bZ = dR
	b0 = bR
	b1 = bT
	o = bY
	dS = bZ
	bn = b0
	aY = b1
bk:
	aZ = o - (aY + r)
	if 4294967292 < u(aZ-d) {
		goto u
	}
	fl = base.B2i32(u(aZ) < u(d))
	if u(aZ) < u(d) {
		goto bl
	}
	dT = r
bm:
	b2 = dT + aZ
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if fm != fn {
		goto u
	}
	dU = 4
	C = o + dU
	a0 = b2 + dU
	if u(aZ) < u(d) {
		goto bn
	}
	b3 = c
bo:
	dV = C + (b3 - a0)
	if u(dV) < u(c) {
		goto bp
	}
	bo = c
bq:
	dW = bo + -3
	if u(dW) <= u(C) {
		a1 = a0
		aC = C
		goto C
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if dX != dY {
		goto br
	}
	er = 8
	aB = 0
bs:
	dZ = o + er + aB
	if u(dW) <= u(dZ) {
		goto bt
	}
	d0 = aB + 4
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(b2+er+aB)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 4)))
	if d1 == d2 {
		aB = d0
		goto bs
	}
	U = i(u(base.I32_ctz(d2^d1))>>3) + d0
D:
	if a0+U != b3 {
		b7 = U
		goto bu
	}
	bp = C + U
	d6 = c + -3
	if u(bp) < u(d6) {
		goto bv
	}
	a2 = e
	aF = bp
bw:
	if u(c+-1) <= u(aF) {
		b5 = a2
		aG = aF
		goto E
	}
	fs = i(*H(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 2))))
	ft = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	if fs != ft {
		b5 = a2
		aG = aF
		goto E
	}
	eg = 2
	b5 = a2 + eg
	aG = aF + eg
E:
	if u(c) <= u(aG) {
		eh = aG
		goto bx
	}
	fu = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))))
	fv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	eh = aG + base.B2i32(fu == fv)
bx:
	b6 = eh - bp
F:
	b7 = b6 + U
bu:
	if u(aI) < u(o) {
		aH = dS
		goto by
	}
	fN = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	ei = *I(p.Add(a, v(u(l1))+12))
	ej = 8
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(o+ej)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ei+ej)), 0, 8))) = fO
	*J(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 8))) = fN
	fw = *I(p.Add(a, v(u(l1))+4))
	aH = fw
by:
	ek = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = ek
	fx = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 2))) = h(fx)
	el = b7 + ek
	if u(el) < 65536 {
		goto bz
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	fy = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (aH - fy) >> 3
bz:
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 6, 2))) = h(el)
	em = aH + 8
	*I(p.Add(a, v(u(l1))+4)) = em
	bq = o + b7 + 4
	if u(bq) <= u(D) {
		bY = bq
		bZ = em
		b0 = aY
		b1 = bn
		o = bY
		dS = bZ
		bn = b0
		aY = b1
		goto bk
	}
	a3 = bq
	a4 = bn
	a5 = aY
	a6 = bq
	goto e
bl:
	dT = cg
	goto bm
bn:
	b3 = W
	goto bo
br:
	U = i(u(base.I32_ctz(dY^dX)) >> 3)
	goto D
C:
	if u(bo+-1) <= u(aC) {
		b4 = a1
		aD = aC
		goto G
	}
	fo = i(*H(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 2))))
	fp = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	if fo != fp {
		b4 = a1
		aD = aC
		goto G
	}
	d4 = 2
	b4 = a1 + d4
	aD = aC + d4
G:
	if u(bo) <= u(aD) {
		d5 = aD
		goto bA
	}
	fq = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 1))))
	fr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	d5 = aD + base.B2i32(fq == fr)
bA:
	U = d5 - C
	goto D
bp:
	bo = dV
	goto bq
bt:
	d3 = 4
	a1 = a0 + aB + d3
	aC = C + aB + d3
	goto C
bB:
	b6 = i(u(base.I32_ctz(d8^d7)) >> 3)
	goto F
bv:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	if d7 != d8 {
		goto bB
	}
	d9 = 4
	ea = C + U
	aE = 0
bC:
	eb = ea + d9 + aE
	if u(d6) <= u(eb) {
		goto bD
	}
	ec = aE + 4
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(e+d9+aE)), 0, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 4)))
	if ed == ee {
		aE = ec
		goto bC
	}
	b6 = i(u(base.I32_ctz(ee^ed))>>3) + ec
	goto F
bD:
	ef = 4
	a2 = e + aE + ef
	aF = ea + aE + ef
	goto bw
}
func Fn65898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var eK, g, b8, b9, t, d, f, br, V, eL, ca, W, cb, c, E, cc i
	var cd, bs, ce, cf, aI, a7, cg, k, bt, aJ, e, ch, ci, cj, bu, X i
	var eM, a8, eN, eO, x, aK, bv, ck, a9, cl, cm, cn, Y, co, cp, cq i
	var cr, cs, aL, Z, eP, eQ, ct, bw, aa, eR, eS, cu, F, ba, cv, cw i
	var cx, cy, cz, ab, cA, cB, cC, cD, cE, aM, ac, eT, eU, cF, bx, ad i
	var eV, eW, cG, by, cH, G, bz, eX, eY, cI, eZ, cJ, e0, e1, cK, e2 i
	var cL, e3, e4, cM, e5, cN, K, e6, bb, bA, e7, bB, L, aN, ae, af i
	var l, ag, e8, bc, e9, fa, y, aO, bC, cO, bd, cP, cQ, cR, ah, cS i
	var cT, cU, cV, cW, aP, ai, fb, fc, cX, bD, aj, fd, fe, cY, N, be i
	var cZ, c0, c1, c2, c3, ak, c4, c5, c6, c7, c8, aQ, al, ff, fg, c9 i
	var bE, am, fh, fi, da, bF, bG, db, dc, w, o, q, fj, fk, dd, fl i
	var de, fm, fn, df, fo, dg, fp, fq, dh, fr, di, aR, dj, dk, n, an i
	var fs, bf, ft, fu, z, aS, bH, dl, bg, dm, dn, do, ao, dp, dq, dr i
	var ds, dt, aT, ap, fv, fw, du, bI, aq, fx, fy, dv, O, bh, dw, dx i
	var dy, dz, dA, ar, dB, dC, dD, dE, dF, aU, as, fz, fA, dG, bJ, at i
	var fB, fC, dH, bK, bL, dI, dJ, au, P, Q, fD, fE, dK, fF, dL, fG i
	var fH, dM, fI, dN, fJ, fK, dO, fL, dP, aV, dQ, dR, aW, bM, bN, s i
	var A, C, dS, bi, fM, bO, bP, bj, av, bQ, fN, fO, dT, bk, bl, aw i
	var bR, bS, bT, R, S, dU, aX, fP, dV, ax, ay, dW, dX, dY, dZ, d0 i
	var d1, az, aA, d2, d3, d4, bU, d5, bV, bW, fQ, d6, d7, fR, bX, fS i
	var T, d8, fT, d9, bm, fU, r, bY, ea, bZ, bn, b0, aY, b1, aZ, fV i
	var eb, b2, fW, fX, ec, D, a0, b3, ed, bo, ee, ef, eg, aB, eh, ei i
	var ej, ek, el, a1, aC, fY, fZ, em, b4, aD, f0, f1, en, U, bp, eo i
	var ep, eq, er, es, aE, et, eu, ev, ew, ex, a2, aF, f2, f3, ey, b5 i
	var aG, f4, f5, ez, b6, b7, eA, eB, f6, aH, eC, f7, eD, f8, eE, bq i
	var eF, a3, a4, a5, a6, eG, eH, eI, eJ i
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp j
	_, _, _, _, _, _ = eM, e6, e8, fs, fM, fV
	eK = m.G0
	g = eK - 16
	m.G0 = g
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b9 = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	t = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, v(u(l0))+12))
	f = t + d
	br = *I(p.Add(a, v(u(l0))+180))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 12, 4)))
	ca = V + eL
	W = *I(p.Add(a, u(br)))
	cb = l3 + base.B2i32(l3-f == ca-W)
	c = l3 + l4
	E = c + -8
	if u(E) <= u(cb) {
		eG = l3
		eH = b8
		eI = b9
		goto H
	}
	cc = *I(p.Add(a, v(u(l0))+200))
	cd = 4
	if u(cd) < u(cc) {
		goto I
	}
	bs = cd
J:
	ce = 6
	if u(bs) < u(ce) {
		goto K
	}
	cf = ce
L:
	aI = c + -32
	a7 = V - W + d
	cg = V - a7
	k = l3
	bt = b8
	aJ = b9
	e = cb
M:
	ch = 1
	ci = e + ch
	cj = 0
	bu = aJ + t
	X = e - bu + ch
	if 4294967292 < u(X-d) {
		G = cj
		goto g
	}
	eM = base.B2i32(u(X) < u(d))
	if u(X) < u(d) {
		goto N
	}
	a8 = t + X
O:
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	if eN != eO {
		G = cj
		goto g
	}
	x = e + 5
	aK = a8 + 4
	if u(X) < u(d) {
		goto P
	}
	bv = c
Q:
	ck = x + (bv - aK)
	if u(ck) < u(c) {
		goto R
	}
	a9 = c
S:
	cl = a9 + -3
	if u(cl) <= u(x) {
		aL = aK
		Z = x
		goto h
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if cm != cn {
		goto T
	}
	Y = 0
U:
	co = e + 9 + Y
	if u(cl) <= u(co) {
		goto V
	}
	cp = Y + 4
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(a8+8+Y)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	if cq == cr {
		Y = cp
		goto U
	}
	F = i(u(base.I32_ctz(cr^cq))>>3) + cp
i:
	if aK+F != bv {
		cH = F
		goto W
	}
	ba = x + F
	cv = c + -3
	if u(ba) < u(cv) {
		goto X
	}
	aM = f
	ac = ba
Y:
	if u(c+-1) <= u(ac) {
		bx = aM
		ad = ac
		goto j
	}
	eT = i(*H(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 2))))
	eU = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	if eT != eU {
		bx = aM
		ad = ac
		goto j
	}
	cF = 2
	bx = aM + cF
	ad = ac + cF
j:
	if u(c) <= u(ad) {
		cG = ad
		goto Z
	}
	eV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	eW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	cG = ad + base.B2i32(eV == eW)
Z:
	by = cG - ba
k:
	cH = by + F
W:
	G = cH + 4
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 999999999
	bz = cf + -4
	switch bz {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	}
	eX = *I(p.Add(a, v(u(l0))+4))
	eY = *I(p.Add(a, v(u(l0))+28))
	if u(e) < u(eX+eY) {
		cJ = 0
		goto ac
	}
	cI = 4
	Fn65924(m, l0, e, cI)
	a = m.M
	eZ = Fn65925(m, l0, e, c, g+12, cI, 2)
	a = m.M
	cJ = eZ
ac:
	K = cJ
l:
	e6 = base.B2i32(u(G) < u(K))
	if u(G) < u(K) {
		goto ad
	}
	bb = G
ae:
	if u(bb) < 4 {
		goto af
	}
	if u(G) < u(K) {
		goto ag
	}
	bA = ci
ah:
	e7 = *I(p.Add(a, v(u(g))+12))
	if u(G) < u(K) {
		goto ai
	}
	bB = 1
aj:
	if u(E) <= u(e) {
		s = bA
		A = bb
		C = bB
		goto a
	}
	L = e
	aN = bA
	ae = bb
	af = bB
ak:
	l = L + 1
	ag = l - bu
	if 4294967292 < u(ag-d) {
		w = aN
		o = ae
		q = af
		goto b
	}
	e8 = base.B2i32(u(ag) < u(d))
	if u(ag) < u(d) {
		goto al
	}
	bc = t + ag
am:
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if e9 != fa {
		w = aN
		o = ae
		q = af
		goto b
	}
	y = L + 5
	aO = bc + 4
	if u(ag) < u(d) {
		goto an
	}
	bC = c
ao:
	cO = y + (bC - aO)
	if u(cO) < u(c) {
		goto ap
	}
	bd = c
aq:
	cP = bd + -3
	if u(cP) <= u(y) {
		aP = aO
		ai = y
		goto m
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if cQ != cR {
		goto ar
	}
	ah = 0
as:
	cS = L + 9 + ah
	if u(cP) <= u(cS) {
		goto at
	}
	cT = ah + 4
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bc+8+ah)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	if cU == cV {
		ah = cT
		goto as
	}
	N = i(u(base.I32_ctz(cV^cU))>>3) + cT
n:
	if aO+N != bC {
		bG = N
		goto au
	}
	be = y + N
	cZ = c + -3
	if u(be) < u(cZ) {
		goto av
	}
	aQ = f
	al = be
aw:
	if u(c+-1) <= u(al) {
		bE = aQ
		am = al
		goto o
	}
	ff = i(*H(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 2))))
	fg = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	if ff != fg {
		bE = aQ
		am = al
		goto o
	}
	c9 = 2
	bE = aQ + c9
	am = al + c9
o:
	if u(c) <= u(am) {
		da = am
		goto ax
	}
	fh = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))))
	fi = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	da = am + base.B2i32(fh == fi)
ax:
	bF = da - be
p:
	bG = bF + N
au:
	if 4294967291 < u(bG) {
		w = aN
		o = ae
		q = af
		goto b
	}
	db = bG + 4
	dc = 3
	if db*dc <= ae*dc+base.I32_clz(af)+-30 {
		w = aN
		o = ae
		q = af
		goto b
	}
	w = l
	o = db
	q = 1
b:
	*I(p.Add(a, v(u(g))+8)) = 999999999
	switch bz {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	}
	fj = *I(p.Add(a, v(u(l0))+4))
	fk = *I(p.Add(a, v(u(l0))+28))
	if u(l) < u(fj+fk) {
		de = 0
		goto aA
	}
	dd = 4
	Fn65924(m, l0, l, dd)
	a = m.M
	fl = Fn65925(m, l0, l, c, g+8, dd, 2)
	a = m.M
	de = fl
aA:
	aR = de
q:
	if u(aR) < 4 {
		goto r
	}
	dj = 2
	dk = *I(p.Add(a, v(u(g))+8))
	if aR<<(uint(dj)%32)+base.I32_clz(dk)+-31 <= base.I32_clz(q)+o<<(uint(dj)%32)+-27 {
		goto r
	}
	aW = l
	bM = aR
	bN = dk
aB:
	if u(aW) < u(E) {
		L = aW
		aN = aW
		ae = bM
		af = bN
		goto ak
	}
	s = aW
	A = bM
	C = bN
a:
	if 4 <= u(C) {
		goto aC
	}
	aw = s
	bR = aJ
	bS = A
	bT = bt
aD:
	R = aw - k
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(aI) < u(aw) {
		goto aE
	}
	f9 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	dU = 8
	ga = *J(p.Add(a, base.MemoryEA(m, v(u(k+dU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S+dU)), 0, 8))) = ga
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = f9
	aX = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(R) {
		goto aF
	}
	*I(p.Add(a, v(u(l1))+12)) = aX + R
	fP = *I(p.Add(a, v(u(l1))+4))
	T = fP
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = C
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 2))) = h(R)
	d8 = bS + -3
	if u(d8) < 65536 {
		goto aG
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	fT = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (T - fT) >> 3
aG:
	*H(p.Add(a, base.MemoryEA(m, v(u(T)), 6, 2))) = h(d8)
	d9 = T + 8
	*I(p.Add(a, v(u(l1))+4)) = d9
	bm = aw + bS
	fU = *I(p.Add(a, v(u(l0))+220))
	if fU == 0 {
		goto aH
	}
	*I(p.Add(a, v(u(l0))+220)) = 0
aH:
	if u(bm) <= u(E) {
		goto aI
	}
	a3 = bm
	a4 = bT
	a5 = bR
	a6 = bm
e:
	if u(a6) < u(E) {
		k = a3
		bt = a4
		aJ = a5
		e = a6
		goto M
	}
	eG = a3
	eH = a4
	eI = a5
H:
	*I(p.Add(a, v(u(l2))+4)) = eH
	*I(p.Add(a, u(l2))) = eI
	m.G0 = g + 16
	return c - eG
I:
	bs = cc
	goto J
K:
	cf = bs
	goto L
N:
	a8 = V + (X - a7)
	goto O
P:
	bv = W
	goto Q
T:
	F = i(u(base.I32_ctz(cn^cm)) >> 3)
	goto i
h:
	if u(a9+-1) <= u(Z) {
		bw = aL
		aa = Z
		goto t
	}
	eP = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))))
	eQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	if eP != eQ {
		bw = aL
		aa = Z
		goto t
	}
	ct = 2
	bw = aL + ct
	aa = Z + ct
t:
	if u(a9) <= u(aa) {
		cu = aa
		goto aJ
	}
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	cu = aa + base.B2i32(eR == eS)
aJ:
	F = cu - x
	goto i
R:
	a9 = ck
	goto S
V:
	cs = 4
	aL = aK + Y + cs
	Z = x + Y + cs
	goto h
aK:
	by = i(u(base.I32_ctz(cx^cw)) >> 3)
	goto k
X:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if cw != cx {
		goto aK
	}
	cy = 4
	cz = x + F
	ab = 0
aL:
	cA = cz + cy + ab
	if u(cv) <= u(cA) {
		goto aM
	}
	cB = ab + 4
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(f+cy+ab)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	if cC == cD {
		ab = cB
		goto aL
	}
	by = i(u(base.I32_ctz(cD^cC))>>3) + cB
	goto k
aM:
	cE = 4
	aM = f + ab + cE
	ac = cz + ab + cE
	goto Y
ab:
	e3 = *I(p.Add(a, v(u(l0))+4))
	e4 = *I(p.Add(a, v(u(l0))+28))
	if u(e) < u(e3+e4) {
		cN = 0
		goto aN
	}
	cM = 6
	Fn65924(m, l0, e, cM)
	a = m.M
	e5 = Fn65925(m, l0, e, c, g+12, cM, 2)
	a = m.M
	cN = e5
aN:
	K = cN
	goto l
aa:
	e0 = *I(p.Add(a, v(u(l0))+4))
	e1 = *I(p.Add(a, v(u(l0))+28))
	if u(e) < u(e0+e1) {
		cL = 0
		goto aO
	}
	cK = 5
	Fn65924(m, l0, e, cK)
	a = m.M
	e2 = Fn65925(m, l0, e, c, g+12, cK, 2)
	a = m.M
	cL = e2
aO:
	K = cL
	goto l
u:
	a3 = r
	a4 = aY
	a5 = bn
	a6 = r
	goto e
af:
	eF = e - k
	*I(p.Add(a, v(u(l0))+220)) = base.B2i32(2047 < u(eF))
	a3 = k
	a4 = bt
	a5 = aJ
	a6 = e + i(u(eF)>>8) + 1
	goto e
ad:
	bb = K
	goto ae
ag:
	bA = e
	goto ah
ai:
	bB = e7
	goto aj
al:
	bc = V + (ag - a7)
	goto am
an:
	bC = W
	goto ao
ar:
	N = i(u(base.I32_ctz(cR^cQ)) >> 3)
	goto n
m:
	if u(bd+-1) <= u(ai) {
		bD = aP
		aj = ai
		goto v
	}
	fb = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 2))))
	fc = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	if fb != fc {
		bD = aP
		aj = ai
		goto v
	}
	cX = 2
	bD = aP + cX
	aj = ai + cX
v:
	if u(bd) <= u(aj) {
		cY = aj
		goto aP
	}
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))))
	fe = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	cY = aj + base.B2i32(fd == fe)
aP:
	N = cY - y
	goto n
ap:
	bd = cO
	goto aq
at:
	cW = 4
	aP = aO + ah + cW
	ai = y + ah + cW
	goto m
aQ:
	bF = i(u(base.I32_ctz(c1^c0)) >> 3)
	goto p
av:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	if c0 != c1 {
		goto aQ
	}
	c2 = 4
	c3 = y + N
	ak = 0
aR:
	c4 = c3 + c2 + ak
	if u(cZ) <= u(c4) {
		goto aS
	}
	c5 = ak + 4
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(f+c2+ak)), 0, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4)))
	if c6 == c7 {
		ak = c5
		goto aR
	}
	bF = i(u(base.I32_ctz(c7^c6))>>3) + c5
	goto p
aS:
	c8 = 4
	aQ = f + ak + c8
	al = c3 + ak + c8
	goto aw
az:
	fp = *I(p.Add(a, v(u(l0))+4))
	fq = *I(p.Add(a, v(u(l0))+28))
	if u(l) < u(fp+fq) {
		di = 0
		goto aT
	}
	dh = 6
	Fn65924(m, l0, l, dh)
	a = m.M
	fr = Fn65925(m, l0, l, c, g+8, dh, 2)
	a = m.M
	di = fr
aT:
	aR = di
	goto q
ay:
	fm = *I(p.Add(a, v(u(l0))+4))
	fn = *I(p.Add(a, v(u(l0))+28))
	if u(l) < u(fm+fn) {
		dg = 0
		goto aU
	}
	df = 5
	Fn65924(m, l0, l, df)
	a = m.M
	fo = Fn65925(m, l0, l, c, g+8, df, 2)
	a = m.M
	dg = fo
aU:
	aR = dg
	goto q
r:
	if u(E) <= u(l) {
		s = w
		A = o
		C = q
		goto a
	}
	n = L + 2
	an = n - bu
	if 4294967292 < u(an-d) {
		au = w
		P = o
		Q = q
		goto c
	}
	fs = base.B2i32(u(an) < u(d))
	if u(an) < u(d) {
		goto aV
	}
	bf = t + an
aW:
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ft != fu {
		au = w
		P = o
		Q = q
		goto c
	}
	z = L + 6
	aS = bf + 4
	if u(an) < u(d) {
		goto aX
	}
	bH = c
aY:
	dl = z + (bH - aS)
	if u(dl) < u(c) {
		goto aZ
	}
	bg = c
a0:
	dm = bg + -3
	if u(dm) <= u(z) {
		aT = aS
		ap = z
		goto w
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if dn != do {
		goto a1
	}
	ao = 0
a2:
	dp = L + 10 + ao
	if u(dm) <= u(dp) {
		goto a3
	}
	dq = ao + 4
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(bf+8+ao)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 4)))
	if dr == ds {
		ao = dq
		goto a2
	}
	O = i(u(base.I32_ctz(ds^dr))>>3) + dq
x:
	if aS+O != bH {
		bL = O
		goto a4
	}
	bh = z + O
	dw = c + -3
	if u(bh) < u(dw) {
		goto a5
	}
	aU = f
	as = bh
a6:
	if u(c+-1) <= u(as) {
		bJ = aU
		at = as
		goto y
	}
	fz = i(*H(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 2))))
	fA = i(*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))))
	if fz != fA {
		bJ = aU
		at = as
		goto y
	}
	dG = 2
	bJ = aU + dG
	at = as + dG
y:
	if u(c) <= u(at) {
		dH = at
		goto a7
	}
	fB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	fC = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	dH = at + base.B2i32(fB == fC)
a7:
	bK = dH - bh
z:
	bL = bK + O
a4:
	if 4294967291 < u(bL) {
		au = w
		P = o
		Q = q
		goto c
	}
	dI = bL + 4
	dJ = 2
	if dI<<(uint(dJ)%32) <= base.I32_clz(q)+o<<(uint(dJ)%32)+-30 {
		au = w
		P = o
		Q = q
		goto c
	}
	au = n
	P = dI
	Q = 1
c:
	*I(p.Add(a, v(u(g))+4)) = 999999999
	switch bz {
	default:
	case 1:
		goto a8
	case 2:
		goto a9
	}
	fD = *I(p.Add(a, v(u(l0))+4))
	fE = *I(p.Add(a, v(u(l0))+28))
	if u(n) < u(fD+fE) {
		dL = 0
		goto ba
	}
	dK = 4
	Fn65924(m, l0, n, dK)
	a = m.M
	fF = Fn65925(m, l0, n, c, g+4, dK, 2)
	a = m.M
	dL = fF
ba:
	aV = dL
A:
	if u(aV) < 4 {
		s = au
		A = P
		C = Q
		goto a
	}
	dQ = 2
	dR = *I(p.Add(a, v(u(g))+4))
	if aV<<(uint(dQ)%32)+base.I32_clz(dR)+-31 <= base.I32_clz(Q)+P<<(uint(dQ)%32)+-24 {
		s = au
		A = P
		C = Q
		goto a
	}
	aW = n
	bM = aV
	bN = dR
	goto aB
aV:
	bf = V + (an - a7)
	goto aW
aX:
	bH = W
	goto aY
a1:
	O = i(u(base.I32_ctz(do^dn)) >> 3)
	goto x
w:
	if u(bg+-1) <= u(ap) {
		bI = aT
		aq = ap
		goto B
	}
	fv = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))))
	fw = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	if fv != fw {
		bI = aT
		aq = ap
		goto B
	}
	du = 2
	bI = aT + du
	aq = ap + du
B:
	if u(bg) <= u(aq) {
		dv = aq
		goto bb
	}
	fx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))))
	fy = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	dv = aq + base.B2i32(fx == fy)
bb:
	O = dv - z
	goto x
aZ:
	bg = dl
	goto a0
a3:
	dt = 4
	aT = aS + ao + dt
	ap = z + ao + dt
	goto w
bc:
	bK = i(u(base.I32_ctz(dy^dx)) >> 3)
	goto z
a5:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if dx != dy {
		goto bc
	}
	dz = 4
	dA = z + O
	ar = 0
bd:
	dB = dA + dz + ar
	if u(dw) <= u(dB) {
		goto be
	}
	dC = ar + 4
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(f+dz+ar)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 4)))
	if dD == dE {
		ar = dC
		goto bd
	}
	bK = i(u(base.I32_ctz(dE^dD))>>3) + dC
	goto z
be:
	dF = 4
	aU = f + ar + dF
	as = dA + ar + dF
	goto a6
a9:
	fJ = *I(p.Add(a, v(u(l0))+4))
	fK = *I(p.Add(a, v(u(l0))+28))
	if u(n) < u(fJ+fK) {
		dP = 0
		goto bf
	}
	dO = 6
	Fn65924(m, l0, n, dO)
	a = m.M
	fL = Fn65925(m, l0, n, c, g+4, dO, 2)
	a = m.M
	dP = fL
bf:
	aV = dP
	goto A
a8:
	fG = *I(p.Add(a, v(u(l0))+4))
	fH = *I(p.Add(a, v(u(l0))+28))
	if u(n) < u(fG+fH) {
		dN = 0
		goto bg
	}
	dM = 5
	Fn65924(m, l0, n, dM)
	a = m.M
	fI = Fn65925(m, l0, n, c, g+4, dM, 2)
	a = m.M
	dN = fI
bg:
	aV = dN
	goto A
aC:
	if u(s) <= u(k) {
		bk = s
		bl = A
		goto f
	}
	dS = s - (C + t)
	bi = dS + 3
	fM = base.B2i32(u(bi) < u(d))
	if u(bi) < u(d) {
		goto bh
	}
	bO = t
bi:
	if u(bi) < u(d) {
		goto bj
	}
	bP = f
bk:
	if u(bO+bi) <= u(bP) {
		bk = s
		bl = A
		goto f
	}
	bj = bO + dS + 2
	av = s + -1
	bQ = A
bl:
	fN = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	if fN != fO {
		goto bm
	}
	dT = bQ + 1
	if u(av) <= u(k) {
		goto bn
	}
	if u(bP) < u(bj) {
		bj = bj + -1
		av = av + -1
		bQ = dT
		goto bl
	}
bn:
	bk = av + 0
	bl = dT
f:
	aw = bk
	bR = C + -3
	bS = bl
	bT = aJ
	goto aD
bh:
	bO = cg
	goto bi
bj:
	bP = ca
	goto bk
bm:
	bk = av + 1
	bl = bQ
	goto f
d:
	fR = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = fR + R
	bX = *I(p.Add(a, v(u(l1))+4))
	if u(R) < 65536 {
		T = bX
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	fS = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (bX - fS) >> 3
	T = bX
	goto s
aE:
	if u(aI) < u(k) {
		bU = k
		d5 = S
		goto bo
	}
	gh = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	dZ = 8
	gi = *J(p.Add(a, base.MemoryEA(m, v(u(k+dZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(S+dZ)), 0, 8))) = gi
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = gh
	d0 = aI - k
	d1 = S + d0
	if d0 < 17 {
		goto bp
	}
	az = S + 16
	aA = k + 32
bq:
	gj = *J(p.Add(a, base.MemoryEA(m, v(u(aA+-16)), 0, 8)))
	d2 = 8
	gk = *J(p.Add(a, base.MemoryEA(m, v(u(aA+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+d2)), 0, 8))) = gk
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = gj
	gl = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	gm = *J(p.Add(a, base.MemoryEA(m, v(u(aA+d2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+24)), 0, 8))) = gm
	*J(p.Add(a, base.MemoryEA(m, v(u(az+16)), 0, 8))) = gl
	d3 = 32
	d4 = az + d3
	if u(d4) < u(d1) {
		az = d4
		aA = aA + d3
		goto bq
	}
bp:
	bU = aI
	d5 = d1
bo:
	if u(aw) <= u(bU) {
		goto d
	}
	bV = bU
	bW = d5
br:
	fQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))) = b(fQ)
	d6 = 1
	d7 = bV + d6
	if d7 != aw {
		bV = d7
		bW = bW + d6
		goto br
	}
	goto d
aF:
	gb = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	dV = 24
	gc = *J(p.Add(a, base.MemoryEA(m, v(u(k+dV)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX+dV)), 0, 8))) = gc
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 8))) = gb
	if R < 33 {
		goto d
	}
	ax = aX + 32
	ay = k + 48
bs:
	gd = *J(p.Add(a, base.MemoryEA(m, v(u(ay+-16)), 0, 8)))
	dW = 8
	ge = *J(p.Add(a, base.MemoryEA(m, v(u(ay+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+dW)), 0, 8))) = ge
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = gd
	gf = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	gg = *J(p.Add(a, base.MemoryEA(m, v(u(ay+dW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+24)), 0, 8))) = gg
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+16)), 0, 8))) = gf
	dX = 32
	dY = ax + dX
	if u(dY) < u(aX+R) {
		ax = dY
		ay = ay + dX
		goto bs
	}
	goto d
aI:
	bY = bm
	bZ = d9
	b0 = bR
	b1 = bT
	r = bY
	ea = bZ
	bn = b0
	aY = b1
bt:
	aZ = r - (aY + t)
	if 4294967292 < u(aZ-d) {
		goto u
	}
	fV = base.B2i32(u(aZ) < u(d))
	if u(aZ) < u(d) {
		goto bu
	}
	eb = t
bv:
	b2 = eb + aZ
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if fW != fX {
		goto u
	}
	ec = 4
	D = r + ec
	a0 = b2 + ec
	if u(aZ) < u(d) {
		goto bw
	}
	b3 = c
bx:
	ed = D + (b3 - a0)
	if u(ed) < u(c) {
		goto by
	}
	bo = c
bz:
	ee = bo + -3
	if u(ee) <= u(D) {
		a1 = a0
		aC = D
		goto C
	}
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if ef != eg {
		goto bA
	}
	eJ = 8
	aB = 0
bB:
	eh = r + eJ + aB
	if u(ee) <= u(eh) {
		goto bC
	}
	ei = aB + 4
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(b2+eJ+aB)), 0, 4)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 0, 4)))
	if ej == ek {
		aB = ei
		goto bB
	}
	U = i(u(base.I32_ctz(ek^ej))>>3) + ei
D:
	if a0+U != b3 {
		b7 = U
		goto bD
	}
	bp = D + U
	eo = c + -3
	if u(bp) < u(eo) {
		goto bE
	}
	a2 = f
	aF = bp
bF:
	if u(c+-1) <= u(aF) {
		b5 = a2
		aG = aF
		goto E
	}
	f2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 2))))
	f3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	if f2 != f3 {
		b5 = a2
		aG = aF
		goto E
	}
	ey = 2
	b5 = a2 + ey
	aG = aF + ey
E:
	if u(c) <= u(aG) {
		ez = aG
		goto bG
	}
	f4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))))
	f5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	ez = aG + base.B2i32(f4 == f5)
bG:
	b6 = ez - bp
F:
	b7 = b6 + U
bD:
	if u(aI) < u(r) {
		aH = ea
		goto bH
	}
	gn = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	eA = *I(p.Add(a, v(u(l1))+12))
	eB = 8
	gp = *J(p.Add(a, base.MemoryEA(m, v(u(r+eB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(eA+eB)), 0, 8))) = gp
	*J(p.Add(a, base.MemoryEA(m, v(u(eA)), 0, 8))) = gn
	f6 = *I(p.Add(a, v(u(l1))+4))
	aH = f6
bH:
	eC = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = eC
	f7 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 2))) = h(f7)
	eD = b7 + eC
	if u(eD) < 65536 {
		goto bI
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	f8 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (aH - f8) >> 3
bI:
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 6, 2))) = h(eD)
	eE = aH + 8
	*I(p.Add(a, v(u(l1))+4)) = eE
	bq = r + b7 + 4
	if u(bq) <= u(E) {
		bY = bq
		bZ = eE
		b0 = aY
		b1 = bn
		r = bY
		ea = bZ
		bn = b0
		aY = b1
		goto bt
	}
	a3 = bq
	a4 = bn
	a5 = aY
	a6 = bq
	goto e
bu:
	eb = cg
	goto bv
bw:
	b3 = W
	goto bx
bA:
	U = i(u(base.I32_ctz(eg^ef)) >> 3)
	goto D
C:
	if u(bo+-1) <= u(aC) {
		b4 = a1
		aD = aC
		goto G
	}
	fY = i(*H(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 2))))
	fZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	if fY != fZ {
		b4 = a1
		aD = aC
		goto G
	}
	em = 2
	b4 = a1 + em
	aD = aC + em
G:
	if u(bo) <= u(aD) {
		en = aD
		goto bJ
	}
	f0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 1))))
	f1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	en = aD + base.B2i32(f0 == f1)
bJ:
	U = en - D
	goto D
by:
	bo = ed
	goto bz
bC:
	el = 4
	a1 = a0 + aB + el
	aC = D + aB + el
	goto C
bK:
	b6 = i(u(base.I32_ctz(eq^ep)) >> 3)
	goto F
bE:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	if ep != eq {
		goto bK
	}
	er = 4
	es = D + U
	aE = 0
bL:
	et = es + er + aE
	if u(eo) <= u(et) {
		goto bM
	}
	eu = aE + 4
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(f+er+aE)), 0, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 0, 4)))
	if ev == ew {
		aE = eu
		goto bL
	}
	b6 = i(u(base.I32_ctz(ew^ev))>>3) + eu
	goto F
bM:
	ex = 4
	a2 = f + aE + ex
	aF = es + aE + ex
	goto bF
}
