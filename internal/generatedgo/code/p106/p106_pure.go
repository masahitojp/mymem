package p106

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p105"
	"sync/atomic"
	p "unsafe"
)

func Fn917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, ag, c, e, bb, bc, d, ah, bd, be, bf, N, O, P, bg, q i
	var ai, C, aj, ak, al, bh, bi, Q, R, S, bj, x, am, bk, an, bl i
	var ao, ap, bm, bn, bo, aq, ar, bp, bq, br, as, T, U, k, bs, at i
	var bt, bu, bv, au, av, bw, bx, by, V, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, aw, bO, bP, bQ, bR, ax, bS, D i
	var W, ay, y, az, bT, bU, bV, bW, aA, bX, bY, bZ, b0, b1, b2, b3 i
	var f, b4, b5, b6, b7, aB, b8, aC, l, r, X, aD, b9, ca, cb, aE i
	var cc, cd, aF, aG, s, aH, aI, aJ, Y, ce, aK, Z, cf, aa, cg, z i
	var aL, aM, ch, ci, cj, ck, cl, cm, cn, aN, aO, aP, aQ, n, co, aR i
	var cp, cq, cr, cs, ct, cu, o, cv, cw, aS, aT, t, ab, ac, ad, aU i
	var cx, ae, af, cy, cz, cA, cB, cC, cD, cE, cF, cG, aV, cH, cI, cJ i
	var cK, cL, aW, cM, cN, cO, cP, cQ, cR, cS, aX, aY, cT, cU, aZ, cV i
	var cW, cX, cY, a0, cZ, c0, a1, c1, c2, a2, c3, g, a3, a4, c4, c5 i
	var c6, c7, c8, E, a5, a6, c9, da, a7, a8, a9, db, dc, dd, de, df i
	var dg, w, dh, A, F i
	var G, K, di, dj, dk, dl, dm, dn, do, dp, L j
	_ = ce
	ba = m.G0
	ag = 320
	c = ba - ag
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 320, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e+344)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e+336)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e+328)), 0, 8))) = G
z:
	bb = *I(p.Add(a, v(u(l0))+32))
	bc = *I(p.Add(a, v(u(l0))+168))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	ah = 0
A:
	bd = *I(p.Add(a, v(u(l0))+924))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 272, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bf
B:
	N = c + 48
	O = 0
	if N == O {
		q = O
		goto n
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if P == 0 {
		q = O
		goto n
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	*I(p.Add(a, u(N))) = bg
	q = P
n:
	if q == 0 {
		goto i
	}
	ai = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aj = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 2))))
	ak = *I(p.Add(a, v(u(l0))+924))
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 268, 2))))
	if u(al) <= u(aj) {
		as = ai
		goto o
	}
	if al != 1 {
		goto f
	}
	if aj != 0 {
		goto f
	}
	bh = *I(p.Add(a, v(u(l0))+60))
	if bh == 0 {
		goto f
	}
	bi = *I(p.Add(a, v(u(l0))+116))
	if bi != 23 {
		goto f
	}
	Q = c + 48
	R = 0
	if Q == R {
		x = R
		goto p
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if S == 0 {
		x = R
		goto p
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	*I(p.Add(a, u(Q))) = bj
	x = S
p:
	if x == 0 {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 2))))
	an = *I(p.Add(a, v(u(l0))+924))
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 268, 2))))
	if bk != bl {
		goto q
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 272, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if ap == 0 {
		goto C
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	*I(p.Add(a, u(ao))) = bm
C:
	Fn915(m, C)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn125(m, q)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	T = ai
	U = x
	k = am
D:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	if bs != 0 {
		goto i
	}
	at = *I(p.Add(a, v(u(l0))+924))
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 268, 2))))
	bu = i(*H(p.Add(a, v(u(k))+8)))
	if (T^-1)&base.B2i32(bt != bu) != 0 {
		goto i
	}
	bv = *I(p.Add(a, v(u(k))+16))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 272, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if av == 0 {
		goto E
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	*I(p.Add(a, u(au))) = bw
E:
	bx = Fn918(m, l0, k)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto F
	}
	V = *I(p.Add(a, v(u(k))+16))
	if V == 0 {
		goto r
	}
	if V == 0 {
		goto r
	}
	bz = *I(p.Add(a, v(u(l0))+168))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	bB = *I(p.Add(a, v(u(k))+12))
	bC = *I(p.Add(a, v(u(k))+32))
	base.MemoryCopy(m, bA+bB+12, bC, V)
r:
	Fn915(m, k)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn125(m, U)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if T == 0 {
		goto G
	}
	bF = *I(p.Add(a, v(u(l0))+924))
	*I(p.Add(a, base.MemoryEA(m, v(u(bF)), 266, 4))) = 0
G:
	*I(p.Add(a, v(u(l0))+176)) = bv
s:
	a2 = *I(p.Add(a, v(u(l0))+600))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = a2
	c3 = *I(p.Add(a, v(u(l0))+168))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 4, 4)))
	if a2 != 257 {
		goto H
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 4)))
	if a3 != 0 {
		goto I
	}
	F = 1
j:
	m.G0 = c + 320
	return F
J:
	F = 0
	goto j
d:
	goto J
e:
	if u(A+3) < 2 {
		goto z
	}
	goto d
t:
	A = 0
	goto e
b:
	Fn915(m, w)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto t
k:
	w = n
	goto b
F:
	Fn915(m, k)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn125(m, U)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+176)) = 0
	goto d
K:
	*I(p.Add(a, v(u(l0))+600)) = 257
	c0 = *I(p.Add(a, v(u(c))+8))
	a1 = c0 + -1
	*I(p.Add(a, v(u(l0))+176)) = a1
	*I(p.Add(a, v(u(l0))+596)) = a1
	c1 = *I(p.Add(a, v(u(l0))+168))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+172)) = c2 + 1
	goto s
c:
	*I(p.Add(a, v(u(l0))+176)) = 0
	goto d
l:
	Fn2571(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn2573(m, 523650, 937, 426000)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a0 = 0
	Fn863(m, l0, 10, 244, a0, a0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto c
L:
	cK = Fn918(m, l0, c+12)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto c
	}
	if f == 0 {
		goto M
	}
	aW = 0
	cM = *I(p.Add(a, v(u(l0))+168))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 4, 4)))
	cO = *I(p.Add(a, v(u(l0))+12))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 72, 4)))
	cQ = m.T0[cP].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, 22, aW, cN+aC+12, f, aW, c+8)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ < 1 {
		goto N
	}
	cS = *I(p.Add(a, v(u(c))+8))
	aY = cS
O:
	if aY == f {
		goto P
	}
	Fn2571(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn2573(m, 523650, 972, 426000)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aZ = 0
	Fn863(m, l0, 47, 271, aZ, aZ)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto c
i:
	bG = *I(p.Add(a, v(u(l0))+12))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 72, 4)))
	bI = m.T0[bH].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, 22, c+47, d, 12, 0, c+8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 < bI {
		goto Q
	}
	*I(p.Add(a, v(u(l0))+52)) = 3
	goto d
o:
	T = as
	U = q
	k = C
	goto D
R:
	as = 1
	goto o
q:
	goto R
f:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 272, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if ar == 0 {
		goto S
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	*I(p.Add(a, u(aq))) = bp
S:
	Fn915(m, C)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn125(m, q)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		goto B
	}
a:
	return 0
Q:
	bK = i(*B(p.Add(a, v(u(c))+47)))
	if bK != 20 {
		goto T
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if bL == 1 {
		goto K
	}
	Fn2571(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn2573(m, 523650, 856, 426000)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aw = 0
	Fn863(m, l0, 10, 103, aw, aw)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
T:
	bP = *I(p.Add(a, v(u(c))+8))
	if bP == 12 {
		goto U
	}
	Fn2571(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn2573(m, 523650, 870, 426000)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ax = 0
	Fn863(m, l0, 10, 244, ax, ax)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto c
U:
	D = c + 12
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = K
	W = 16
	ay = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = K
	y = 8
	az = c + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = K
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, u(D))) = b(bT)
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bV = i(*B(p.Add(a, v(u(d))+1)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	*I(p.Add(a, v(u(D))+4)) = bU<<(uint(y)%32) | bV<<(uint(W)%32) | bW
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	bX = aA<<(uint(y)%32) | i(u(aA)>>(uint(y)%32))
	*H(p.Add(a, u(az))) = h(bX)
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	bZ = i(*B(p.Add(a, v(u(d))+6)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = bY<<(uint(y)%32) | bZ<<(uint(W)%32) | b0
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 10, 1))))
	b2 = i(*B(p.Add(a, v(u(d))+9)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	*I(p.Add(a, u(ay))) = b1<<(uint(y)%32) | b2<<(uint(W)%32) | b3
	f = *I(p.Add(a, v(u(c))+28))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2404, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+2428+b4*40)), 0, 4)))
	if u(f) <= u(b5) {
		goto V
	}
	Fn2571(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn2573(m, 523650, 886, 426000)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aB = 0
	Fn863(m, l0, 47, 271, aB, aB)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto c
V:
	aC = *I(p.Add(a, v(u(c))+24))
	l = *I(p.Add(a, v(u(c))+16))
	r = i(*H(p.Add(a, v(u(c))+20)))
	X = *I(p.Add(a, v(u(l0))+924))
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 268, 2))))
	if r == aD {
		af = ah
		goto u
	}
	if aD != 1 {
		goto g
	}
	if r != 0 {
		goto g
	}
	b9 = *I(p.Add(a, v(u(l0))+60))
	if b9 == 0 {
		goto g
	}
	ca = i(*B(p.Add(a, u(d))))
	if ca != 1 {
		goto g
	}
	cb = *I(p.Add(a, v(u(l0))+116))
	if cb == 23 {
		af = 1
		goto u
	}
g:
	aE = 0
	if u(l) < u(f+aC) {
		w = aE
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = 0
	*B(p.Add(a, v(u(c))+319)) = b(r)
	cc = i(u(r) >> 8)
	*B(p.Add(a, v(u(c))+318)) = b(cc)
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 272, 4)))
	aF = c + 312
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if aG != 0 {
		goto W
	}
	Y = 0
X:
	ce = base.B2i32(f == l)
	if f == l {
		goto Y
	}
	aK = 0
Z:
	if Y != 0 {
		goto aa
	}
	Z = 0
ab:
	cf = *I(p.Add(a, v(u(l0))+924))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(cf)), 268, 2))))
	if u(r) <= u(aa) {
		goto m
	}
	if Z != 0 {
		goto m
	}
	if u(aa+10) < u(r) {
		goto m
	}
	if aa != 0 {
		goto v
	}
	cg = i(*B(p.Add(a, v(u(c))+12)))
	if cg&255 != 20 {
		goto v
	}
m:
	z = f
ac:
	if z != 0 {
		goto ad
	}
	A = -3
	goto e
u:
	if f == 0 {
		goto w
	}
	if u(l) <= u(f) {
		goto w
	}
	cy = Fn920(m, l0, c+12)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	A = cy
	goto e
W:
	s = aG
ae:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if aH != 0 {
		goto af
	}
	aI = 0
ag:
	dk = *J(p.Add(a, u(s)))
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	if dk == dl {
		goto ah
	}
	aJ = aI
ai:
	Y = aJ
	goto X
aj:
	aI = s
	goto ag
af:
	di = *J(p.Add(a, u(s)))
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	if di != dj {
		s = aH
		goto ae
	}
	goto aj
ah:
	aJ = s
	goto ai
Y:
	aK = Y
	goto Z
aa:
	Z = aK
	goto ab
ak:
	if Z != 0 {
		goto t
	}
	w = 0
	goto b
v:
	if f == l {
		goto al
	}
	cm = Fn920(m, l0, c+12)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	A = cm
	goto e
ad:
	aL = 256
	if u(z) < u(aL) {
		goto am
	}
	aM = aL
an:
	ch = *I(p.Add(a, v(u(l0))+12))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 72, 4)))
	cj = m.T0[ci].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, 22, 0, c+48, aM, 0, c+308)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj < 1 {
		goto ak
	}
	cl = *I(p.Add(a, v(u(c))+308))
	z = z - cl
	goto ac
am:
	aM = z
	goto an
al:
	aN = *I(p.Add(a, v(u(l0))+2004))
	aO = 16716
	if u(aO) < u(aN) {
		goto ao
	}
	aP = aO
ap:
	if u(aP) < u(l) {
		w = aE
		goto b
	}
	aQ = 0
	n = Fn921(m, l, aQ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if n == 0 {
		w = aQ
		goto b
	}
	dm = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = dm
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 8))) = dn
	do = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = do
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = dp
	if l == 0 {
		goto aq
	}
	aR = 0
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	cq = *I(p.Add(a, v(u(l0))+12))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 72, 4)))
	cs = m.T0[cr].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, 22, aR, cp, l, aR, c+308)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs < 1 {
		goto k
	}
	cu = *I(p.Add(a, v(u(c))+308))
	if cu != l {
		goto k
	}
aq:
	o = Fn124(m, c+312, n)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	cw = *I(p.Add(a, v(u(l0))+924))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 272, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if aT == 0 {
		goto ar
	}
	ab = aT
	ad = 0
	t = ab
	ac = ad
as:
	if t == 0 {
		goto at
	}
	aU = Fn9463(m, t, o, 8)
	a = m.M
	if aU < 1 {
		goto au
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = t
	if ac != 0 {
		goto x
	}
ar:
	*I(p.Add(a, u(aS))) = o
	ae = o
y:
	if ae == 0 {
		w = n
		goto b
	}
	A = -3
	goto e
ao:
	aP = aN
	goto ap
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4))) = o
	ae = o
	goto y
at:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = 0
	goto x
au:
	if aU == 0 {
		ae = 0
		goto y
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	ab = cx
	ad = t
	t = ab
	ac = ad
	goto as
w:
	cA = *I(p.Add(a, v(u(l0))+60))
	if cA != 0 {
		goto h
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 332, 4)))
	if cB != 0 {
		goto h
	}
	cC = *I(p.Add(a, v(u(l0))+116))
	if cC == 1 {
		goto h
	}
	cD = i(*B(p.Add(a, u(d))))
	if cD != 0 {
		goto h
	}
	cE = i(*B(p.Add(a, v(u(d))+1)))
	if cE != 0 {
		goto l
	}
	cF = i(*B(p.Add(a, v(u(d))+2)))
	if cF != 0 {
		goto l
	}
	cG = i(*B(p.Add(a, v(u(d))+3)))
	if cG != 0 {
		goto l
	}
	aV = *I(p.Add(a, v(u(l0))+928))
	if aV == 0 {
		goto av
	}
	cH = *I(p.Add(a, v(u(l0))+36))
	cI = *I(p.Add(a, v(u(l0))+932))
	m.T0[aV].(func(*base.Module, i, i, i, i, i, i, i))(m, 0, cH, 22, d, 12, bb, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
av:
	*I(p.Add(a, v(u(l0))+176)) = 0
	ah = af
	goto A
h:
	goto L
M:
	aX = 0
	*I(p.Add(a, v(u(c))+8)) = aX
	aY = aX
	goto O
N:
	*I(p.Add(a, v(u(l0))+52)) = 3
	goto d
P:
	if af == 0 {
		goto aw
	}
	cW = *I(p.Add(a, v(u(l0))+924))
	*I(p.Add(a, base.MemoryEA(m, v(u(cW)), 266, 4))) = 0
aw:
	*I(p.Add(a, v(u(l0))+176)) = f
	goto s
H:
	c8 = i(*B(p.Add(a, v(u(e))+320)))
	E = *I(p.Add(a, v(u(e))+324))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(E)
	*B(p.Add(a, u(g))) = b(c8)
	a5 = i(u(E) >> 8)
	*B(p.Add(a, v(u(g))+2)) = b(a5)
	a6 = i(u(E) >> 16)
	*B(p.Add(a, v(u(g))+1)) = b(a6)
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 329, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))) = b(c9)
	da = i(*B(p.Add(a, v(u(e))+328)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))) = b(E)
	*B(p.Add(a, v(u(g))+10)) = b(a5)
	*B(p.Add(a, v(u(g))+9)) = b(a6)
	a7 = 0
	*B(p.Add(a, v(u(g))+8)) = b(a7)
	*H(p.Add(a, v(u(g))+6)) = h(a7)
	*B(p.Add(a, v(u(g))+5)) = b(da)
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+344)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(e+336)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(e+328)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ag)), 0, 8))) = L
	a8 = 1
	a9 = *I(p.Add(a, v(u(l0))+924))
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(a9)), 268, 2))))
	dc = db + a8
	*H(p.Add(a, v(u(a9))+268)) = h(dc)
	dd = *I(p.Add(a, v(u(l0))+168))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 4, 4)))
	*I(p.Add(a, v(u(l0))+172)) = de + 12
	F = a8
	goto j
I:
	a4 = 1
	c4 = *I(p.Add(a, v(u(l0))+36))
	c5 = *I(p.Add(a, v(u(l0))+32))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	m.T0[a3].(func(*base.Module, i, i, i, i, i, i, i))(m, 0, c4, 20, g, a4, c5, c6)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	F = a4
	goto j
}
func Fn9595(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var e1, b, bD, bE, bF, bG, bH, bI, bJ, e2, aI, Z, aJ, bK, e3, aK i
	var aa, aL, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY i
	var bZ, b0, b1, b2, b3, k, b4, b5, U, b6, ab, b7, b8, b9, ca, cb i
	var cc, l, n, q, cd, V, ce, r, cf, cg, ch, ci, cj, aM, aN, e4 j
	var e5, aO, aP, ck, cl, cm, aQ, aR, e6, e7, s, c, aS, ac, o, d j
	var cn, t, w, co, cp, ad, cq, cr, cs, ct, cu, aT, e8, aU, x, cv j
	var cw, ae, cx, cy, cz, cA, cB, e9, fa, y, cC, z, cD, cE, af, cF j
	var cG, cH, cI, cJ, aV, fb, aW, A, cK, cL, ag, cM, cN, cO, cP, cQ j
	var fc, fd, B, cR, C, cS, cT, ah, cU, cV, cW, cX, cY, aX, fe, aY j
	var D, cZ, c0, ai, c1, c2, c3, c4, c5, ff, fg, E, c6, F, c7, c8 j
	var aj, c9, da, db, dc, dd, aZ, fh, a0, G, de, df, ak, dg, dh, di j
	var dj, dk, dl, fi, fj, f, H, dm, dn, al, do, dp, dq, dr, ds, a1 j
	var dt, I, du, dv, am, dw, dx, dy, dz, dA, a2, fk, dB, fl, a3, a4 j
	var K, dC, dD, an, dE, dF, dG, dH, dI, a5, dJ, L, dK, dL, ao, dM j
	var dN, dO, dP, dQ, dR, N, dS, fm, ap, dT, a6, a7, e, aq, dU, dV j
	var ar, dW, a8, as, fn, dX, dY, at, a9, ba, au, dZ, av, bb, d0, bc j
	var bd, aw, d1, be, ax, bf, bg, d2, bh, bi, bj, bk, d3, bl, bm, bn j
	var bo, d4, d5, ay, O, d6, az, d7, P, d8, d9, aA, ea, eb, ec, ed j
	var ee, fo, ef, eg, eh, aB, ei, Q, ej, ek, aC, el, em, en, eo, ep j
	var fp, eq, er, bp, R, es, aD, bq, W, et, eu, br, bs, ev, bt, bu j
	var aE, ew, S, ex, ey, aF, ez, eA, eB, eC, eD, fq, fr, eE, eF, eG j
	var eH, eI, eJ, eK, aG, bv, bw, X, eL, bx, eM, eN, eO, eP, by, bz j
	var Y, eQ, bA, eR, eS, eT, eU, eV, aH, T, bB, eW, fs, eX, bC, eY j
	var ft, eZ, e0, g, h j
	_, _ = e2, e3
	e1 = m.G0
	b = e1 - 336
	m.G0 = b
	cc = 281474976710655
	l = l4 & cc
	n = l2 & cc
	q = (l4 ^ l2) & j(-9223372036854775807-1)
	cd = 48
	bD = 32767
	bE = base.I32_wrap_i64(j(v(l4)>>(uint(cd)%64))) & bD
	bF = base.I32_wrap_i64(j(v(l2)>>(uint(cd)%64))) & bD
	if u(bF+-32767) < 4294934530 {
		goto g
	}
	bG = -32767
	if u(bG) < u(bE+bG) {
		s = l1
		c = l3
		aS = l
		ac = n
		aL = 0
		goto b
	}
g:
	V = l2 & 9223372036854775807
	ce = 9223090561878065152
	if V == ce {
		goto h
	}
	bH = base.B2i32(v(V) < v(ce))
i:
	if bH != 0 {
		goto j
	}
	g = l1
	h = l2 | 140737488355328
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = h
	m.G0 = b + 336
	return
b:
	bL = b + 288
	o = aS | 281474976710656
	d = j(v(c)>>49) | o<<15
	cn = 0
	t = 8432131802713292800 - d
	w = 32
	co = j(v(t) >> (uint(w) % 64))
	cp = j(v(d) >> (uint(w) % 64))
	ad = 4294967295
	cq = t & ad
	cr = d & ad
	cs = cq * cr
	ct = j(v(cs)>>(uint(w)%64)) + cq*cp
	cu = ct&ad + co*cr
	*J(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 8))) = cn*d + cn*t + co*cp + j(v(ct)>>(uint(w)%64)) + j(v(cu)>>(uint(w)%64))
	*J(p.Add(a, u(bL))) = cu<<(uint(w)%64) | cs&ad
	bM = b + 272
	aT = 0
	e8 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8)))
	aU = aT - e8
	x = 32
	cv = j(v(t) >> (uint(x) % 64))
	cw = j(v(aU) >> (uint(x) % 64))
	ae = 4294967295
	cx = t & ae
	cy = aU & ae
	cz = cx * cy
	cA = j(v(cz)>>(uint(x)%64)) + cx*cw
	cB = cA&ae + cv*cy
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 8))) = aT*aU + aT*t + cv*cw + j(v(cA)>>(uint(x)%64)) + j(v(cB)>>(uint(x)%64))
	*J(p.Add(a, u(bM))) = cB<<(uint(x)%64) | cz&ae
	bN = b + 256
	e9 = *J(p.Add(a, v(u(b))+272))
	fa = *J(p.Add(a, v(u(b))+280))
	y = j(v(e9)>>63) | fa<<1
	cC = 0
	z = 32
	cD = j(v(d) >> (uint(z) % 64))
	cE = j(v(y) >> (uint(z) % 64))
	af = 4294967295
	cF = d & af
	cG = y & af
	cH = cF * cG
	cI = j(v(cH)>>(uint(z)%64)) + cF*cE
	cJ = cI&af + cD*cG
	*J(p.Add(a, base.MemoryEA(m, v(u(bN)), 8, 8))) = cC*y + cC*d + cD*cE + j(v(cI)>>(uint(z)%64)) + j(v(cJ)>>(uint(z)%64))
	*J(p.Add(a, u(bN))) = cJ<<(uint(z)%64) | cH&af
	bO = b + 240
	aV = 0
	fb = *J(p.Add(a, v(u(b))+264))
	aW = aV - fb
	A = 32
	cK = j(v(aW) >> (uint(A) % 64))
	cL = j(v(y) >> (uint(A) % 64))
	ag = 4294967295
	cM = aW & ag
	cN = y & ag
	cO = cM * cN
	cP = j(v(cO)>>(uint(A)%64)) + cM*cL
	cQ = cP&ag + cK*cN
	*J(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 8))) = aV*y + aV*aW + cK*cL + j(v(cP)>>(uint(A)%64)) + j(v(cQ)>>(uint(A)%64))
	*J(p.Add(a, u(bO))) = cQ<<(uint(A)%64) | cO&ag
	bP = b + 224
	fc = *J(p.Add(a, v(u(b))+240))
	fd = *J(p.Add(a, v(u(b))+248))
	B = j(v(fc)>>63) | fd<<1
	cR = 0
	C = 32
	cS = j(v(d) >> (uint(C) % 64))
	cT = j(v(B) >> (uint(C) % 64))
	ah = 4294967295
	cU = d & ah
	cV = B & ah
	cW = cU * cV
	cX = j(v(cW)>>(uint(C)%64)) + cU*cT
	cY = cX&ah + cS*cV
	*J(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 8))) = cR*B + cR*d + cS*cT + j(v(cX)>>(uint(C)%64)) + j(v(cY)>>(uint(C)%64))
	*J(p.Add(a, u(bP))) = cY<<(uint(C)%64) | cW&ah
	bQ = b + 208
	aX = 0
	fe = *J(p.Add(a, v(u(b))+232))
	aY = aX - fe
	D = 32
	cZ = j(v(aY) >> (uint(D) % 64))
	c0 = j(v(B) >> (uint(D) % 64))
	ai = 4294967295
	c1 = aY & ai
	c2 = B & ai
	c3 = c1 * c2
	c4 = j(v(c3)>>(uint(D)%64)) + c1*c0
	c5 = c4&ai + cZ*c2
	*J(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 8))) = aX*B + aX*aY + cZ*c0 + j(v(c4)>>(uint(D)%64)) + j(v(c5)>>(uint(D)%64))
	*J(p.Add(a, u(bQ))) = c5<<(uint(D)%64) | c3&ai
	bR = b + 192
	ff = *J(p.Add(a, v(u(b))+208))
	fg = *J(p.Add(a, v(u(b))+216))
	E = j(v(ff)>>63) | fg<<1
	c6 = 0
	F = 32
	c7 = j(v(d) >> (uint(F) % 64))
	c8 = j(v(E) >> (uint(F) % 64))
	aj = 4294967295
	c9 = d & aj
	da = E & aj
	db = c9 * da
	dc = j(v(db)>>(uint(F)%64)) + c9*c8
	dd = dc&aj + c7*da
	*J(p.Add(a, base.MemoryEA(m, v(u(bR)), 8, 8))) = c6*E + c6*d + c7*c8 + j(v(dc)>>(uint(F)%64)) + j(v(dd)>>(uint(F)%64))
	*J(p.Add(a, u(bR))) = dd<<(uint(F)%64) | db&aj
	bS = b + 176
	aZ = 0
	fh = *J(p.Add(a, v(u(b))+200))
	a0 = aZ - fh
	G = 32
	de = j(v(a0) >> (uint(G) % 64))
	df = j(v(E) >> (uint(G) % 64))
	ak = 4294967295
	dg = a0 & ak
	dh = E & ak
	di = dg * dh
	dj = j(v(di)>>(uint(G)%64)) + dg*df
	dk = dj&ak + de*dh
	*J(p.Add(a, base.MemoryEA(m, v(u(bS)), 8, 8))) = aZ*E + aZ*a0 + de*df + j(v(dj)>>(uint(G)%64)) + j(v(dk)>>(uint(G)%64))
	*J(p.Add(a, u(bS))) = dk<<(uint(G)%64) | di&ak
	bT = b + 160
	dl = 0
	fi = *J(p.Add(a, v(u(b))+176))
	fj = *J(p.Add(a, v(u(b))+184))
	f = j(v(fi)>>63) | fj<<1 + -1
	H = 32
	dm = j(v(f) >> (uint(H) % 64))
	dn = j(v(d) >> (uint(H) % 64))
	al = 4294967295
	do = f & al
	dp = d & al
	dq = do * dp
	dr = j(v(dq)>>(uint(H)%64)) + do*dn
	ds = dr&al + dm*dp
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 8))) = dl*d + dl*f + dm*dn + j(v(dr)>>(uint(H)%64)) + j(v(ds)>>(uint(H)%64))
	*J(p.Add(a, u(bT))) = ds<<(uint(H)%64) | dq&al
	bU = b + 144
	a1 = c << 15
	dt = 0
	I = 32
	du = j(v(f) >> (uint(I) % 64))
	dv = j(v(a1) >> (uint(I) % 64))
	am = 4294967295
	dw = f & am
	dx = a1 & am
	dy = dw * dx
	dz = j(v(dy)>>(uint(I)%64)) + dw*dv
	dA = dz&am + du*dx
	*J(p.Add(a, base.MemoryEA(m, v(u(bU)), 8, 8))) = dt*a1 + dt*f + du*dv + j(v(dz)>>(uint(I)%64)) + j(v(dA)>>(uint(I)%64))
	*J(p.Add(a, u(bU))) = dA<<(uint(I)%64) | dy&am
	bV = b + 112
	a2 = 0
	fk = *J(p.Add(a, v(u(b))+168))
	dB = *J(p.Add(a, v(u(b))+160))
	fl = *J(p.Add(a, v(u(b))+152))
	a3 = dB + fl
	a4 = a2 - (fk + base.I64_extend_i32_u(base.B2i32(v(a3) < v(dB))) + base.I64_extend_i32_u(base.B2i32(1 < v(a3))))
	K = 32
	dC = j(v(a4) >> (uint(K) % 64))
	dD = j(v(f) >> (uint(K) % 64))
	an = 4294967295
	dE = a4 & an
	dF = f & an
	dG = dE * dF
	dH = j(v(dG)>>(uint(K)%64)) + dE*dD
	dI = dH&an + dC*dF
	*J(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 8))) = a2*f + a2*a4 + dC*dD + j(v(dH)>>(uint(K)%64)) + j(v(dI)>>(uint(K)%64))
	*J(p.Add(a, u(bV))) = dI<<(uint(K)%64) | dG&an
	bW = b + 128
	a5 = 1 - a3
	dJ = 0
	L = 32
	dK = j(v(f) >> (uint(L) % 64))
	dL = j(v(a5) >> (uint(L) % 64))
	ao = 4294967295
	dM = f & ao
	dN = a5 & ao
	dO = dM * dN
	dP = j(v(dO)>>(uint(L)%64)) + dM*dL
	dQ = dP&ao + dK*dN
	*J(p.Add(a, base.MemoryEA(m, v(u(bW)), 8, 8))) = dJ*a5 + dJ*f + dK*dL + j(v(dP)>>(uint(L)%64)) + j(v(dQ)>>(uint(L)%64))
	*J(p.Add(a, u(bW))) = dQ<<(uint(L)%64) | dO&ao
	bX = aL + (bF - bE)
	bY = bX + 16383
	dR = *J(p.Add(a, v(u(b))+112))
	N = 1
	dS = dR << (uint(N) % 64)
	fm = *J(p.Add(a, v(u(b))+128))
	ap = 63
	dT = *J(p.Add(a, v(u(b))+136))
	a6 = dS + (j(v(fm)>>(uint(ap)%64)) | dT<<(uint(N)%64))
	a7 = a6 + -13927
	e = 32
	aq = j(v(a7) >> (uint(e) % 64))
	dU = ac | 281474976710656
	dV = dU << (uint(N) % 64)
	ar = j(v(dV) >> (uint(e) % 64))
	dW = aq * ar
	a8 = s << (uint(N) % 64)
	as = j(v(a8) >> (uint(e) % 64))
	fn = *J(p.Add(a, v(u(b))+120))
	dX = -1
	dY = fn<<(uint(N)%64) | j(v(dR)>>(uint(ap)%64)) + j(v(dT)>>(uint(ap)%64)) + base.I64_extend_i32_u(base.B2i32(v(a6) < v(dS))) + base.I64_extend_i32_u(base.B2i32(v(a7) < v(a6))) + dX
	at = j(v(dY) >> (uint(e) % 64))
	a9 = dW + as*at
	ba = 4294967295
	au = dY & ba
	dZ = j(v(s) >> (uint(ap) % 64))
	av = (dZ | ac<<(uint(N)%64)) & ba
	bb = a9 + au*av
	d0 = au * ar
	bc = d0 + av*at
	bd = bb + bc<<(uint(e)%64)
	aw = a7 & ba
	d1 = aw * av
	be = d1 + aq*as
	ax = a8 & 4294967294
	bf = be + au*ax
	bg = bd + (base.I64_extend_i32_u(base.B2i32(v(be) < v(d1))) + base.I64_extend_i32_u(base.B2i32(v(bf) < v(be))))
	d2 = aw * ar
	bh = d2 + ax*at
	bi = bh + aq*av
	bj = bi + au*as
	bk = bg + (j(v(bj)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(v(bh) < v(d2)))+base.I64_extend_i32_u(base.B2i32(v(bi) < v(bh)))+base.I64_extend_i32_u(base.B2i32(v(bj) < v(bi))))<<(uint(e)%64))
	d3 = aq * ax
	bl = d3 + aw*as
	bm = bf + (j(v(bl)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(v(bl) < v(d3)))<<(uint(e)%64))
	bn = bm + bj<<(uint(e)%64)
	bo = bk + (base.I64_extend_i32_u(base.B2i32(v(bm) < v(bf))) + base.I64_extend_i32_u(base.B2i32(v(bn) < v(bm))))
	d4 = bl << (uint(e) % 64)
	d5 = base.I64_extend_i32_u(base.B2i32(v(d4+aw*ax) < v(d4))) ^ dX
	if bn == d5 {
		goto k
	}
	bZ = base.B2i32(v(d5) < v(bn))
l:
	ay = bo + base.I64_extend_i32_u(bZ)
	O = base.I64_extend_i32_u(base.B2i32(v(a9) < v(dW))) + base.I64_extend_i32_u(base.B2i32(v(bb) < v(a9))) + at*ar + (base.I64_extend_i32_u(base.B2i32(v(bc) < v(d0)))<<(uint(e)%64) | j(v(bc)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(v(bd) < v(bb))) + base.I64_extend_i32_u(base.B2i32(v(bg) < v(bd))) + base.I64_extend_i32_u(base.B2i32(v(bk) < v(bg))) + base.I64_extend_i32_u(base.B2i32(v(bo) < v(bk))) + base.I64_extend_i32_u(base.B2i32(v(ay) < v(bo)))
	if 562949953421311 < v(O) {
		goto m
	}
	b0 = b + 80
	b1 = base.B2i32(v(O) < 281474976710656)
	d6 = base.I64_extend_i32_u(b1)
	az = ay << (uint(d6) % 64)
	d7 = O<<(uint(d6)%64) | j(v(j(v(ay)>>1))>>(uint(base.I64_extend_i32_u(b1^63))%64))
	P = 32
	d8 = j(v(c) >> (uint(P) % 64))
	d9 = j(v(az) >> (uint(P) % 64))
	aA = 4294967295
	ea = c & aA
	eb = az & aA
	ec = ea * eb
	ed = j(v(ec)>>(uint(P)%64)) + ea*d9
	ee = ed&aA + d8*eb
	*J(p.Add(a, base.MemoryEA(m, v(u(b0)), 8, 8))) = o*az + d7*c + d8*d9 + j(v(ed)>>(uint(P)%64)) + j(v(ee)>>(uint(P)%64))
	*J(p.Add(a, u(b0))) = ee<<(uint(P)%64) | ec&aA
	if v(O) < 281474976710656 {
		goto n
	}
	b2 = bY
o:
	fo = *J(p.Add(a, v(u(b))+88))
	ef = *J(p.Add(a, v(u(b))+80))
	eg = 0
	bp = eg - ef
	R = d7
	es = s<<49 - fo - base.I64_extend_i32_u(base.B2i32(ef != eg))
	aD = az
	k = b2 + -1
	bq = dV | dZ
	W = a8
p:
	if k < 32767 {
		goto q
	}
	g = 0
	h = q | 9223090561878065152
	goto a
j:
	r = l4 & 9223372036854775807
	cf = 9223090561878065152
	if r == cf {
		goto r
	}
	bI = base.B2i32(v(r) < v(cf))
s:
	if bI != 0 {
		goto t
	}
	g = l3
	h = l4 | 140737488355328
	goto a
h:
	bH = base.B2i32(l1 == 0)
	goto i
t:
	if l1|(V^9223090561878065152) != 0 {
		goto u
	}
	if base.B2i32(l3|(r^9223090561878065152) == 0) == 0 {
		goto v
	}
	g = 0
	h = 9223231299366420480
	goto a
r:
	bI = base.B2i32(l3 == 0)
	goto s
u:
	if l3|(r^9223090561878065152) != 0 {
		goto w
	}
	g = 0
	h = q
	goto a
v:
	g = 0
	h = q | 9223090561878065152
	goto a
w:
	if l1|V != 0 {
		goto x
	}
	if l3|r == 0 {
		goto y
	}
	cg = q
z:
	g = 0
	h = cg
	goto a
x:
	if l3|r != 0 {
		goto A
	}
	g = 0
	h = q | 9223090561878065152
	goto a
y:
	cg = 9223231299366420480
	goto z
A:
	if 281474976710655 < v(V) {
		aO = l1
		aP = n
		aJ = 0
		goto B
	}
	bJ = b + 320
	e2 = base.B2i32(n == 0)
	if n == 0 {
		goto C
	}
	ch = n
D:
	if n == 0 {
		goto E
	}
	ci = 0
F:
	aI = base.I32_wrap_i64(base.I64_clz(ch) + ci)
	Z = aI + -15
	if Z&64 == 0 {
		goto G
	}
	aM = 0
	aN = l1 << (uint(base.I64_extend_i32_u(aI+-79)) % 64)
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 8))) = aN
	e4 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8)))
	e5 = *J(p.Add(a, v(u(b))+320))
	aO = e5
	aP = e4
	aJ = 16 - aI
B:
	if 281474976710655 < v(r) {
		s = aO
		c = l3
		aS = l
		ac = aP
		aL = aJ
		goto b
	}
	bK = b + 304
	e3 = base.B2i32(l == 0)
	if l == 0 {
		goto H
	}
	ck = l
I:
	if l == 0 {
		goto J
	}
	cl = 0
K:
	aK = base.I32_wrap_i64(base.I64_clz(ck) + cl)
	aa = aK + -15
	if aa&64 == 0 {
		goto L
	}
	aQ = 0
	aR = l3 << (uint(base.I64_extend_i32_u(aK+-79)) % 64)
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = aQ
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 8))) = aR
	e6 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 312, 8)))
	e7 = *J(p.Add(a, v(u(b))+304))
	s = aO
	c = e7
	aS = e6
	ac = aP
	aL = aK + aJ + -16
	goto b
C:
	ch = l1
	goto D
E:
	ci = 64
	goto F
G:
	if Z == 0 {
		aM = l1
		aN = n
		goto c
	}
	cj = base.I64_extend_i32_u(Z)
	aM = l1 << (uint(cj) % 64)
	aN = j(v(l1)>>(uint(base.I64_extend_i32_u(64-Z))%64)) | n<<(uint(cj)%64)
	goto c
H:
	ck = l3
	goto I
J:
	cl = 64
	goto K
L:
	if aa == 0 {
		aQ = l3
		aR = l
		goto d
	}
	cm = base.I64_extend_i32_u(aa)
	aQ = l3 << (uint(cm) % 64)
	aR = j(v(l3)>>(uint(base.I64_extend_i32_u(64-aa))%64)) | l<<(uint(cm)%64)
	goto d
m:
	b3 = b + 96
	eh = 1
	aB = j(v(ay)>>(uint(eh)%64)) | O<<63
	ei = j(v(O) >> (uint(eh) % 64))
	Q = 32
	ej = j(v(c) >> (uint(Q) % 64))
	ek = j(v(aB) >> (uint(Q) % 64))
	aC = 4294967295
	el = c & aC
	em = aB & aC
	en = el * em
	eo = j(v(en)>>(uint(Q)%64)) + el*ek
	ep = eo&aC + ej*em
	*J(p.Add(a, base.MemoryEA(m, v(u(b3)), 8, 8))) = o*aB + ei*c + ej*ek + j(v(eo)>>(uint(Q)%64)) + j(v(ep)>>(uint(Q)%64))
	*J(p.Add(a, u(b3))) = ep<<(uint(Q)%64) | en&aC
	fp = *J(p.Add(a, v(u(b))+104))
	eq = *J(p.Add(a, v(u(b))+96))
	er = 0
	bp = er - eq
	R = ei
	es = s<<48 - fp - base.I64_extend_i32_u(base.B2i32(eq != er))
	aD = aB
	k = bY
	bq = dU
	W = s
	goto p
k:
	bZ = 0
	goto l
n:
	b2 = bX + 16382
	goto o
q:
	if k < 1 {
		goto M
	}
	et = 1
	eI = es<<(uint(et)%64) | j(v(bp)>>63)
	eJ = bp << (uint(et) % 64)
	eK = base.I64_extend_i32_u(k)<<48 | R&281474976710655
	aG = aD
N:
	b8 = b + 16
	bv = 3
	bw = 0
	X = 32
	eL = j(v(c) >> (uint(X) % 64))
	bx = 4294967295
	eM = c & bx
	eN = bv * eM
	eO = j(v(eN)>>(uint(X)%64)) + bv*eL
	eP = eO&bx + bw*eM
	*J(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 8))) = bw*c + o*bv + bw*eL + j(v(eO)>>(uint(X)%64)) + j(v(eP)>>(uint(X)%64))
	*J(p.Add(a, u(b8))) = eP<<(uint(X)%64) | eN&bx
	by = 5
	bz = 0
	Y = 32
	eQ = j(v(c) >> (uint(Y) % 64))
	bA = 4294967295
	eR = c & bA
	eS = by * eR
	eT = j(v(eS)>>(uint(Y)%64)) + by*eQ
	eU = eT&bA + bz*eR
	*J(p.Add(a, v(u(b))+8)) = bz*c + o*by + bz*eQ + j(v(eT)>>(uint(Y)%64)) + j(v(eU)>>(uint(Y)%64))
	*J(p.Add(a, u(b))) = eU<<(uint(Y)%64) | eS&bA
	eV = aG & 1
	aH = eV + eJ
	T = eI + base.I64_extend_i32_u(base.B2i32(v(aH) < v(eV)))
	if T == o {
		goto O
	}
	b9 = base.B2i32(v(o) < v(T))
P:
	bB = aG + base.I64_extend_i32_u(b9)
	eW = eK + base.I64_extend_i32_u(base.B2i32(v(bB) < v(aG)))
	fs = *J(p.Add(a, v(u(b))+16))
	eX = *J(p.Add(a, v(u(b))+24))
	if T == eX {
		goto Q
	}
	ca = base.B2i32(v(eX) < v(T))
R:
	bC = bB + base.I64_extend_i32_u(base.B2i32(v(eW) < 9223090561878065152)&ca)
	eY = eW + base.I64_extend_i32_u(base.B2i32(v(bC) < v(bB)))
	ft = *J(p.Add(a, u(b)))
	eZ = *J(p.Add(a, v(u(b))+8))
	if T == eZ {
		goto S
	}
	cb = base.B2i32(v(eZ) < v(T))
T:
	e0 = bC + base.I64_extend_i32_u(base.B2i32(v(eY) < 9223090561878065152)&cb)
	g = e0
	h = eY + base.I64_extend_i32_u(base.B2i32(v(e0) < v(bC))) | q
	goto a
M:
	if !(-113 < k) {
		g = 0
		h = q
		goto a
	}
	b4 = 64
	b5 = b + b4
	U = 1 - k
	if U&b4 == 0 {
		goto U
	}
	br = j(v(R) >> (uint(base.I64_extend_i32_u(U+-64)) % 64))
	bs = 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 8))) = br
	*J(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 8))) = bs
	b6 = b + 48
	ab = k + 112
	if ab&64 == 0 {
		goto V
	}
	bt = 0
	bu = W << (uint(base.I64_extend_i32_u(k+48)) % 64)
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 8))) = bt
	*J(p.Add(a, base.MemoryEA(m, v(u(b6)), 8, 8))) = bu
	b7 = b + 32
	aE = *J(p.Add(a, v(u(b))+64))
	ew = *J(p.Add(a, v(u(b))+72))
	S = 32
	ex = j(v(aE) >> (uint(S) % 64))
	ey = j(v(c) >> (uint(S) % 64))
	aF = 4294967295
	ez = aE & aF
	eA = c & aF
	eB = ez * eA
	eC = j(v(eB)>>(uint(S)%64)) + ez*ey
	eD = eC&aF + ex*eA
	*J(p.Add(a, base.MemoryEA(m, v(u(b7)), 8, 8))) = ew*c + o*aE + ex*ey + j(v(eC)>>(uint(S)%64)) + j(v(eD)>>(uint(S)%64))
	*J(p.Add(a, u(b7))) = eD<<(uint(S)%64) | eB&aF
	fq = *J(p.Add(a, v(u(b))+56))
	fr = *J(p.Add(a, v(u(b))+40))
	eE = 1
	eF = *J(p.Add(a, v(u(b))+32))
	eG = *J(p.Add(a, v(u(b))+48))
	eH = eF << (uint(eE) % 64)
	eI = fq - (fr<<(uint(eE)%64) | j(v(eF)>>63)) - base.I64_extend_i32_u(base.B2i32(v(eG) < v(eH)))
	eJ = eG - eH
	eK = ew
	aG = aE
	goto N
U:
	if U == 0 {
		br = aD
		bs = R
		goto e
	}
	eu = base.I64_extend_i32_u(U)
	br = R<<(uint(base.I64_extend_i32_u(64-U))%64) | j(v(aD)>>(uint(eu)%64))
	bs = j(v(R) >> (uint(eu) % 64))
	goto e
V:
	if ab == 0 {
		bt = W
		bu = bq
		goto f
	}
	ev = base.I64_extend_i32_u(ab)
	bt = W << (uint(ev) % 64)
	bu = j(v(W)>>(uint(base.I64_extend_i32_u(64-ab))%64)) | bq<<(uint(ev)%64)
	goto f
O:
	b9 = base.B2i32(v(c) < v(aH))
	goto P
Q:
	ca = base.B2i32(v(fs) < v(aH))
	goto R
S:
	cb = base.B2i32(v(ft) < v(aH))
	goto T
}
func Fn16033(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var a4, c, a5, G, ah, x, a6, ai, a7, a8, a9, ba, bb, aj, l, bc i
	var ak, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, al, bC, bD, am, bE, e i
	var bF, bG, K, an, bH, bI, bJ, bK, bL, bM, L, bN, bO, bP, N, bQ i
	var y, ao, z, ap, bR, O, aq, P, bS, bT, f, bU, bV, bW, bX, ar i
	var as, bY, Q, bZ, A, at, C, au, b0, R, av, S, b1, b2, n, b3 i
	var b4, T, b5, V, aw, g, ax, b6, W, ay, X, b7, b8, b9, az, aA i
	var ca, cb, aB, cc, cd, ce, cf, Y, aC, aD, aE, o, cg, ch, ci, cj i
	var ck, cl, Z, cm, q, E, aa, aF, aG, aH, aI, cn, aJ, r, co, cp i
	var cq, cr, cs, ab, aK, ct, cu, aL, cv, cw, cx, cy, ac, cz, cA, cB i
	var cC, cD, cE, cF, cG, cH, aM, cI, cJ, cK, aN i
	var cL, cM, aO, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ j
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df j
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv j
	var dw, dx, ad, s, aP, aQ, aR, ae, aS, aT, dy, dz, F, t, aU, aV j
	var aW, af, aX, aY, dA, w, aZ, a0, a1, ag, a2, a3 j
	_, _, _, _, _, _, _, _, _, _, _, _ = a8, ba, bj, bn, bp, bu, bx, bL, bN, bW, b3, cI
	a4 = m.G0
	c = a4 - 1008
	m.G0 = c
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1872, 1))))
	if a5 != 1 {
		aN = 0
		goto j
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 1))) = b(G)
	*I(p.Add(a, v(u(c))+216)) = 9970296
	*I(p.Add(a, v(u(c))+220)) = G
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if ah == G {
		goto k
	}
	*I(p.Add(a, v(u(c))+220)) = ah
k:
	*I(p.Add(a, v(u(l1))+v(k[0]))) = c + 216
	x = l0 + 948
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if a6&15 != 0 {
		goto l
	}
	ai = 0
	a7 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(4), 4))), base.Ui32(ai), base.Ui32(i(10))))
	if a7 == ai {
		goto m
	}
l:
	a8 = Fn9547(m, x, 0)
	a = m.M
m:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17704445, 1))))
	if a9&4 != 0 {
		goto n
	}
	ba = Fn64576(m, c+784, l2, -1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aj = l0 + 1688
	*I(p.Add(a, v(u(c))+208)) = c + 784
	l = Fn9423(m, c+896, 104, 1562298, c+208)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+1728))
	bd = *I(p.Add(a, v(u(l0))+1732))
	if u(bd) < u(l+ak) {
		goto o
	}
	if l == 0 {
		goto p
	}
	base.MemoryCopy(m, ak, c+896, l)
p:
	be = *I(p.Add(a, v(u(l0))+1728))
	*I(p.Add(a, v(u(l0))+1728)) = be + l
q:
	bi = *I(p.Add(a, v(u(l1))+v(k[1])))
	*I(p.Add(a, v(u(c))+192)) = bi
	bj = Fn9423(m, c+896, 32, 50463, c+192)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+176)) = l4
	*I(p.Add(a, v(u(c))+180)) = c + 896
	bl = Fn52075(m, aj, 1562738, c+176)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == -1 {
		goto b
	}
n:
	*D(p.Add(a, v(u(c))+160)) = base.F64_div(base.F64_convert_i64_u(l6), d(1e+06))
	bn = Fn9424(m, c+864, 359131, c+160)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+144)) = base.F64_div(base.F64_convert_i64_u(l7), d(1e+06))
	bp = Fn9424(m, c+832, 359131, c+144)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(l1))+3080))
	if br != 0 {
		goto r
	}
	cL = *J(p.Add(a, v(u(l1))+v(k[2])))
	cM = *J(p.Add(a, v(u(l1))+v(k[3])))
	*U(p.Add(a, v(u(c))+44)) = u(cM)
	*U(p.Add(a, v(u(c))+40)) = u(cL)
	*I(p.Add(a, v(u(c))+36)) = c + 832
	*I(p.Add(a, v(u(c))+32)) = c + 864
	bs = Fn52075(m, l0+1688, 1558180, c+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != -1 {
		goto d
	}
b:
	Fn16029(m, l0+944)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aM = 1
s:
	cI = Fn9550(m, x)
	a = m.M
	cJ = *I(p.Add(a, v(u(l1))+v(k[0])))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[0]))) = cK
	aN = aM
j:
	m.G0 = c + 1008
	return aN
a:
	return 0
o:
	bf = *I(p.Add(a, v(u(l0))+1780))
	bg = m.T0[bf].(func(*base.Module, i, i, i) i)(m, aj, c+896, l)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	goto q
d:
	K = *I(p.Add(a, v(u(l1))+1072))
	if K == 0 {
		goto e
	}
	an = l0 + 1492
	bH = Fn9471(m, K, an)
	a = m.M
	if bH == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+16)) = K
	bI = Fn52075(m, l0+1688, 1891642, c+16)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == -1 {
		goto b
	}
	bK = *I(p.Add(a, v(u(l1))+1072))
	bL = Fn9465(m, an, bK)
	a = m.M
e:
	bM = i(*B(p.Add(a, v(u(l1))+v(k[4]))))
	if bM != 1 {
		f = c + 896
		goto t
	}
	L = c + 912
	bN = 0
	bO = i(*B(p.Add(a, k[5])))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(bO)
	dw = *J(p.Add(a, k[6]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 904, 8))) = dw
	dx = *J(p.Add(a, k[7]))
	*J(p.Add(a, v(u(c))+896)) = dx
	ad = *J(p.Add(a, v(u(l1))+v(k[8])))
	bP = m.G0
	N = bP - 16
	m.G0 = N
	if -1 < ad {
		s = ad
		y = L
		goto u
	}
	bQ = 45
	*B(p.Add(a, u(L))) = b(bQ)
	s = 0 - ad
	y = c + 913
u:
	ao = Fn65655(m, N+15, s)
	a = m.M
	z = y + ao
	if ao&1 != 0 {
		goto v
	}
	O = z
	aR = s
w:
	if u(O) <= u(y) {
		goto x
	}
	aq = O
	ae = aR
y:
	P = aq + -2
	aS = 100
	aT = base.I64_div_u_s(ae, aS)
	bS = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ae-aT*aS)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))) = h(bS)
	if u(y) < u(P) {
		aq = P
		ae = aT
		goto y
	}
x:
	bT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(bT)
	m.G0 = N + 16
	f = z
t:
	bU = *I(p.Add(a, v(u(l1))+v(k[9])))
	if bU == 0 {
		n = f
		goto f
	}
	bV = i(*B(p.Add(a, k[10])))
	if bV&4 != 0 {
		n = f
		goto f
	}
	bW = 0
	bX = *I(p.Add(a, k[11]))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = bX
	dy = *J(p.Add(a, k[12]))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = dy
	ar = f + 11
	as = *I(p.Add(a, v(u(l1))+v(k[13])))
	if as != 0 {
		goto z
	}
	F = 0
A:
	bY = m.G0
	Q = bY - 16
	m.G0 = Q
	if -1 < F {
		t = F
		A = ar
		goto B
	}
	bZ = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(bZ)
	t = 0 - F
	A = f + 12
B:
	at = Fn65655(m, Q+15, t)
	a = m.M
	C = A + at
	if at&1 != 0 {
		goto C
	}
	R = C
	aW = t
D:
	if u(R) <= u(A) {
		goto E
	}
	av = R
	af = aW
F:
	S = av + -2
	aX = 100
	aY = base.I64_div_u_s(af, aX)
	b1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(af-aY*aX)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))) = h(b1)
	if u(A) < u(S) {
		av = S
		af = aY
		goto F
	}
E:
	b2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(b2)
	m.G0 = Q + 16
	n = C
f:
	b3 = 0
	b4 = *I(p.Add(a, k[14]))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4))) = b4
	dA = *J(p.Add(a, k[15]))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = dA
	w = base.I64_div_u_s(l3, j(1000000))
	T = n + 11
	b5 = m.G0
	V = b5 - 16
	m.G0 = V
	if !(-1 < w) {
	}
	aw = Fn65655(m, V+15, w)
	a = m.M
	g = T + aw
	if aw&1 != 0 {
		goto G
	}
	W = g
	a1 = w
H:
	if u(W) <= u(T) {
		goto I
	}
	ay = W
	ag = a1
J:
	X = ay + -2
	a2 = 100
	a3 = base.I64_div_u_s(ag, a2)
	b7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(ag-a3*a2)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))) = h(b7)
	if u(T) < u(X) {
		ay = X
		ag = a3
		goto J
	}
I:
	b8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(b8)
	m.G0 = V + 16
	if g == c+896 {
		goto g
	}
	b9 = 2619
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(b9)
	az = l0 + 1688
	aA = *I(p.Add(a, v(u(l0))+1728))
	ca = *I(p.Add(a, v(u(l0))+1732))
	if u(ca) < u(aA+4) {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = 542393683
	cb = *I(p.Add(a, v(u(l0))+1728))
	aB = cb + 4
	*I(p.Add(a, v(u(l0))+1728)) = aB
	Y = aB
L:
	aC = c + 896
	aD = 1
	aE = aC | aD
	o = g + aD - aC
	cg = *I(p.Add(a, v(u(l0))+1732))
	if u(cg) < u(Y+o) {
		goto M
	}
	if o == 0 {
		goto N
	}
	base.MemoryCopy(m, Y, aE, o)
N:
	ch = *I(p.Add(a, v(u(l0))+1728))
	*I(p.Add(a, v(u(l0))+1728)) = ch + o
g:
	if l8 == 0 {
		goto c
	}
	*I(p.Add(a, u(c))) = 0
	cl = m.G0
	Z = cl - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4))) = c
	cm = *I(p.Add(a, v(u(Z))+12))
	q = c + 896
	E = 1546152
	aa = cm
h:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aF)
	if aF == 0 {
		goto O
	}
	aG = 1
	q = q + aG
	E = E + aG
	goto h
r:
	if l3 == 0 {
		goto P
	}
	bu = Fn64576(m, c+784, l3, -1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aO = l6 + l3
Q:
	bx = Fn64576(m, c+736, aO, -1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, v(u(l1))+v(k[1])))
	bA = *I(p.Add(a, v(u(l1))+v(k[3])))
	bB = *I(p.Add(a, v(u(l1))+v(k[2])))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 72, 4)))
	if bC != 3 {
		am = 0
		goto R
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 600, 4)))
	am = bD
R:
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	cN = *J(p.Add(a, v(u(l1))+2360))
	e = *I(p.Add(a, v(u(l1))+3080))
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 336, 8)))
	cP = *J(p.Add(a, v(u(l1))+2368))
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 344, 8)))
	cR = *J(p.Add(a, v(u(l1))+2056))
	cS = *J(p.Add(a, v(u(e))+32))
	cT = *J(p.Add(a, v(u(l1))+2064))
	cU = *J(p.Add(a, v(u(e))+40))
	cV = *J(p.Add(a, v(u(l1))+2072))
	cW = *J(p.Add(a, v(u(e))+48))
	cX = *J(p.Add(a, v(u(l1))+2080))
	cY = *J(p.Add(a, v(u(e))+56))
	cZ = *J(p.Add(a, v(u(l1))+2088))
	c0 = *J(p.Add(a, v(u(e))+64))
	c1 = *J(p.Add(a, v(u(l1))+2096))
	c2 = *J(p.Add(a, v(u(e))+72))
	c3 = *J(p.Add(a, v(u(l1))+2104))
	c4 = *J(p.Add(a, v(u(e))+80))
	c5 = *J(p.Add(a, v(u(l1))+2272))
	c6 = *J(p.Add(a, v(u(e))+248))
	c7 = *J(p.Add(a, v(u(l1))+2280))
	c8 = *J(p.Add(a, v(u(e))+256))
	c9 = *J(p.Add(a, v(u(l1))+2288))
	da = *J(p.Add(a, v(u(e))+264))
	db = *J(p.Add(a, v(u(l1))+2296))
	dc = *J(p.Add(a, v(u(e))+272))
	dd = *J(p.Add(a, v(u(l1))+2024))
	de = *J(p.Add(a, u(e)))
	df = *J(p.Add(a, v(u(l1))+2032))
	dg = *J(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = bE
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = bz
	dh = df - dg
	*U(p.Add(a, base.MemoryEA(m, v(u(c+132)), 0, 4))) = u(dh)
	di = dd - de
	*U(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = u(di)
	dj = db - dc
	*U(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 4))) = u(dj)
	dk = c9 - da
	*U(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = u(dk)
	dl = c7 - c8
	*U(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 4))) = u(dl)
	dm = c5 - c6
	*U(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 4))) = u(dm)
	dn = c3 - c4
	*U(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = u(dn)
	do = c1 - c2
	*U(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = u(do)
	dp = cZ - c0
	*U(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 4))) = u(dp)
	dq = cX - cY
	*U(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = u(dq)
	dr = cV - cW
	*U(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 4))) = u(dr)
	ds = cT - cU
	*U(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = u(ds)
	dt = cR - cS
	*U(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = u(dt)
	du = cP - cQ
	*U(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = u(du)
	dv = cN - cO
	*U(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4))) = u(dv)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 4))) = c + 736
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = c + 784
	*I(p.Add(a, v(u(c))+60)) = bA
	*I(p.Add(a, v(u(c))+56)) = bB
	*I(p.Add(a, v(u(c))+52)) = c + 832
	*I(p.Add(a, v(u(c))+48)) = c + 864
	bF = Fn52075(m, l0+1688, 1562336, c+48)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == -1 {
		goto b
	}
	goto d
P:
	bw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 784, 1))) = b(bw)
	aO = l2
	goto Q
v:
	ap = z + -1
	aP = 10
	aQ = base.I64_div_u_s(s, aP)
	bR = base.I32_wrap_i64(s-aQ*aP) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(bR)
	O = ap
	aR = aQ
	goto w
z:
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	F = dz
	goto A
C:
	au = C + -1
	aU = 10
	aV = base.I64_div_u_s(t, aU)
	b0 = base.I32_wrap_i64(t-aV*aU) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))) = b(b0)
	R = au
	aW = aV
	goto D
G:
	ax = g + -1
	aZ = 10
	a0 = base.I64_div_u_s(w, aZ)
	b6 = base.I32_wrap_i64(w-a0*aZ) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(b6)
	W = ax
	a1 = a0
	goto H
K:
	cc = *I(p.Add(a, v(u(l0))+1780))
	cd = m.T0[cc].(func(*base.Module, i, i, i) i)(m, az, 1529792, 4)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		goto b
	}
	cf = *I(p.Add(a, v(u(l0))+1728))
	Y = cf
	goto L
M:
	ci = *I(p.Add(a, v(u(l0))+1780))
	cj = m.T0[ci].(func(*base.Module, i, i, i) i)(m, az, aE, o)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		goto b
	}
	goto g
c:
	ab = l0 + 1688
	aK = *I(p.Add(a, v(u(l0))+1728))
	ct = *I(p.Add(a, v(u(l0))+1732))
	if u(ct) < u(aK+l10) {
		goto S
	}
	if l10 == 0 {
		goto T
	}
	base.MemoryCopy(m, aK, l9, l10)
T:
	cu = *I(p.Add(a, v(u(l0))+1728))
	aL = cu + l10
	*I(p.Add(a, v(u(l0))+1728)) = aL
	ac = aL
U:
	cz = *I(p.Add(a, v(u(l0))+1732))
	if u(cz) < u(ac+2) {
		goto V
	}
	cA = 2619
	*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))) = h(cA)
	cB = *I(p.Add(a, v(u(l0))+1728))
	*I(p.Add(a, v(u(l0))+1728)) = cB + 2
i:
	cF = Fn52085(m, ab, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		goto b
	}
	aM = 0
	goto s
W:
	aJ = *I(p.Add(a, v(u(l0))+1728))
	r = q - (c + 896)
	co = *I(p.Add(a, v(u(l0))+1732))
	if u(co) < u(aJ+r) {
		goto X
	}
	if r == 0 {
		goto Y
	}
	base.MemoryCopy(m, aJ, c+896, r)
Y:
	cp = *I(p.Add(a, v(u(l0))+1728))
	*I(p.Add(a, v(u(l0))+1728)) = cp + r
	goto c
Z:
	cn = 0
	*B(p.Add(a, u(q))) = b(cn)
	goto W
O:
	aH = aa + 4
	*I(p.Add(a, v(u(Z))+12)) = aH
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if aI != 0 {
		E = aI
		aa = aH
		goto h
	}
	goto Z
X:
	cq = *I(p.Add(a, v(u(l0))+1780))
	cr = m.T0[cq].(func(*base.Module, i, i, i) i)(m, l0+1688, c+896, r)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != 0 {
		goto b
	}
	goto c
S:
	cv = *I(p.Add(a, v(u(l0))+1780))
	cw = m.T0[cv].(func(*base.Module, i, i, i) i)(m, ab, l9, l10)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto b
	}
	cy = *I(p.Add(a, v(u(l0))+1728))
	ac = cy
	goto U
V:
	cC = *I(p.Add(a, v(u(l0))+1780))
	cD = m.T0[cC].(func(*base.Module, i, i, i) i)(m, ab, 9324387, 2)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto b
	}
	goto i
	goto i
}
func Fn16056(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l1
	d = Fn16065(m, l1, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn16065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, bU, c, s, af, aK, e, aL, aM, H, ag, ah, g, K, ai, q i
	var r, bV, L, aN, aj, ak, aO, aP, aQ, aR, aS, o, aT, t, al, aU i
	var bW, am, an, bX, aV, aW, aX, aY, aZ, bY, y, z, f, a0, a1, a2 i
	var bZ, a3, b0, b1, a4, b2, b3, b4, N, a5, a6, a7, b5, a8, O, ao i
	var a9, b6, A, C, E, P, ba, bb, bc, b7, b8, ap, Q, bd, aq, be i
	var bf, bg, b9, bh, F, ca, ar, R, h, bi, cb, bj, bk, bl, cc, bm i
	var cd, S, as, T, V, at, au, bn, bo, ce, cf, cg, bp, ch, av, aw i
	var bq, br, ci, cj, w, x, bs, bt, bu, W, bv, ax, ck, bw, bx, ay i
	var by, az, G, aA, aB, aC, cl, cm, bz, bA, bB, X, Y, cn, co, cp i
	var cq, cr, bC, aD, aE, l, bD, cs, ct, bE, cu, cv, bF, Z, bG, bH i
	var bI, aa, ab, ac, bJ, cw, cx, aF, aG, cy, cz, cA, cB, cC, bK, n i
	var ad, bL, cD, cE, cF, cG, cH, cI, cJ, bM, cK, cL, bN, bO, cM, cN i
	var bP, bQ, bR i
	var ae, bS, cO, cP, cQ, cR, cS, cT, bT, aH, cU, cV, cW, cX, cY, aI j
	var cZ, c0, c1, c2, c3, c4, c5, c6 j
	var c7, c8 d
	_, _, _, _, _ = cy, cB, cF, cI, cM
	aJ = 0
	bU = m.G0
	c = bU - 10464
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 10460, 4))) = l1
	*J(p.Add(a, v(u(c))+144)) = 0
	*I(p.Add(a, v(u(c))+192)) = aJ
	s = c + 216
	af = c + 208
	aK = c + 204
	e = c + 200
	aL = aJ
s:
	aM = 5
	H = e + aL<<(uint(aM)%32)
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(H+24)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(H+16)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(H+8)), 0, 8))) = ae
	ag = *I(p.Add(a, v(u(c))+v(k[16])))
	ah = ag + 4
	*I(p.Add(a, v(u(c))+v(k[16]))) = ah
	g = *I(p.Add(a, v(u(c))+192))
	K = g << (uint(aM) % 32)
	ai = e + K
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = q
	if q == 0 {
		goto e
	}
	r = 0
t:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[17]))), 0, 4)))
	if bV == q {
		goto u
	}
	L = r + 16
	if L != 496 {
		r = L
		goto t
	}
	aN = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aK+K)), 0, 4))) = aN
	if q&1040187392 != 0 {
		aO = L
		aP = K
		aQ = aN
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af+K)), 0, 4))) = 1016441
	aF = L
	aG = 0
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = q
	*I(p.Add(a, v(u(c))+124)) = aG
	*I(p.Add(a, v(u(c))+120)) = aG
	*I(p.Add(a, v(u(c))+116)) = 495380
	*I(p.Add(a, v(u(c))+112)) = 524288
	cy = Fn16056(m, aF, c+112)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = 524288
	*I(p.Add(a, v(u(c))+100)) = 1421550
	c5 = *J(p.Add(a, v(u(c))+144))
	*U(p.Add(a, v(u(c))+104)) = u(c5)
	cA = *I(p.Add(a, v(u(c))+192))
	*I(p.Add(a, v(u(c))+108)) = cA
	cB = Fn16056(m, aF, c+96)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bK = *I(p.Add(a, v(u(c))+192))
	if bK < 1 {
		goto w
	}
	n = c + 208
	ad = bK
	bL = 0
x:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 4)))
	switch cD + -2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
f:
	bP = bL + 1
	bQ = *I(p.Add(a, v(u(c))+192))
	if bP < bQ {
		n = n + 32
		ad = bQ
		bL = bP
		goto x
	}
w:
	bR = -1
B:
	m.G0 = c + 10464
	return bR
e:
	cw = Fn64575(m, c+144)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bR = cw
	goto B
l:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af+t)), 0, 4))) = bW
	bS = *J(p.Add(a, v(u(c))+144))
	switch al + -1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		aF = aS
		aG = al
		goto v
	}
G:
	aS = r
	o = ah
	aT = r + 11578960
	t = aj
	al = ak
	aU = 0
	goto l
k:
	aR = ag + 8
	*I(p.Add(a, v(u(c))+v(k[16]))) = aR
	aS = aO
	o = aR
	aT = ah
	t = aP
	al = aQ
	aU = 1
	goto l
u:
	aj = g << 5
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[18]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK+aj)), 0, 4))) = ak
	if q&1040187392 == 0 {
		goto G
	}
	aO = r
	aP = aj
	aQ = ak
	goto k
b:
	bJ = *I(p.Add(a, v(u(c))+192))
	if 63 < bJ {
		goto e
	}
	c4 = *J(p.Add(a, v(u(c))+144))
	if c4&524288 == 0 {
		aL = bJ
		goto s
	}
	goto e
c:
	y = aU | base.B2i32(bS&base.I64_extend_i32_u(q) != 0)
	z = *I(p.Add(a, u(ai)))
	if z != 16 {
		goto H
	}
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 8)))
	if cP == 0 {
		goto b
	}
	if y != 0 {
		w = g
		goto d
	}
	aa = 16
	ab = g
g:
	c3 = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, v(u(c))+144)) = c3 | base.I64_extend_i32_u(aa)
	ac = ab
h:
	*I(p.Add(a, v(u(c))+192)) = ac + 1
	goto b
F:
	aY = e + t
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aY+16)), 0, 4))) = aZ
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aY+20)), 0, 4))) = bY
	*I(p.Add(a, v(u(c))+v(k[16]))) = o + 8
	if aZ == 0 {
		goto b
	}
	goto c
E:
	aX = (o + 7) & -8
	c7 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 8))) = c7
	*I(p.Add(a, v(u(c))+v(k[16]))) = aX + 8
	goto c
D:
	aW = (o + 7) & -8
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 8))) = cO
	*I(p.Add(a, v(u(c))+v(k[16]))) = aW + 8
	goto c
C:
	*I(p.Add(a, v(u(c))+v(k[16]))) = o + 4
	am = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if am == 0 {
		goto b
	}
	an = e + t
	*I(p.Add(a, base.MemoryEA(m, v(u(an+16)), 0, 4))) = am
	bX = Fn9478(m, am)
	a = m.M
	aV = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(an+aV)), 0, 4))) = aV
	*I(p.Add(a, base.MemoryEA(m, v(u(an+20)), 0, 4))) = bX
	goto c
d:
	if 1 <= w {
		goto I
	}
	aD = w
	aE = 0
J:
	if aD <= aE {
		ac = aD
		goto h
	}
	l = e + aE<<5
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if bD&1 == 0 {
		bE = bD
		goto K
	}
	cs = *I(p.Add(a, v(u(l))+8))
	Fn9058(m, cs)
	a = m.M
	ct = *I(p.Add(a, v(u(l))+24))
	bE = ct
K:
	if bE&2 == 0 {
		goto m
	}
	cu = *I(p.Add(a, v(u(l))+4))
	if cu&-2 != 4 {
		goto m
	}
	cv = *I(p.Add(a, v(u(l))+16))
	Fn9058(m, cv)
	a = m.M
m:
	*I(p.Add(a, v(u(l))+24)) = 0
	bF = *I(p.Add(a, v(u(c))+192))
	Z = e + bF<<5
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(l))) = cZ
	bG = 8
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(Z+bG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+bG)), 0, 8))) = c0
	bH = 16
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(Z+bH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+bH)), 0, 8))) = c1
	bI = 24
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(Z+bI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+bI)), 0, 8))) = c2
	ac = bF + -1
	goto h
H:
	if z&6 == 0 {
		A = z
		C = g
		E = y
		goto i
	}
	if g == 0 {
		A = z
		C = g
		E = y
		goto i
	}
	if bS&6 == 0 {
		A = z
		C = g
		E = y
		goto i
	}
	f = c + 168 + g<<5
	a0 = g
	a1 = g
	a2 = y
L:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if bZ&6 == 0 {
		O = a0
		ao = a2
		goto M
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if a3&1 == 0 {
		a4 = a3
		goto N
	}
	b0 = *I(p.Add(a, v(u(f))+8))
	Fn9058(m, b0)
	a = m.M
	b1 = *I(p.Add(a, v(u(f))+24))
	a4 = b1
N:
	if a4&2 == 0 {
		goto n
	}
	b2 = *I(p.Add(a, v(u(f))+4))
	if b2&-2 != 4 {
		goto n
	}
	b3 = *I(p.Add(a, v(u(f))+16))
	Fn9058(m, b3)
	a = m.M
n:
	*I(p.Add(a, v(u(f))+24)) = 0
	b4 = *I(p.Add(a, v(u(c))+192))
	N = e + b4<<5
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, u(f))) = cQ
	a5 = 24
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(N+a5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+a5)), 0, 8))) = cR
	a6 = 16
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(N+a6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+a6)), 0, 8))) = cS
	a7 = 8
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(N+a7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+a7)), 0, 8))) = cT
	b5 = *I(p.Add(a, v(u(c))+192))
	a8 = b5 + -1
	*I(p.Add(a, v(u(c))+192)) = a8
	O = a8
	ao = 0
M:
	a9 = a1 + -1
	if a9 != 0 {
		f = f + -32
		a0 = O
		a1 = a9
		a2 = ao
		goto L
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(e+O<<5)), 0, 4)))
	A = b6
	C = O
	E = ao
i:
	if A != 1048576 {
		T = A
		V = C
		at = E
		goto O
	}
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(s+C<<5)), 0, 8)))
	P = base.I32_wrap_i64(bT)
	ba = 0
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if bb == ba {
		goto o
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 52, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	if b7 == 0 {
		goto o
	}
	b8 = Fn11504(m, bc, P)
	a = m.M
	F = b8
p:
	if F == 0 {
		goto P
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ca != 0 {
		ar = F
		goto Q
	}
P:
	ar = 433682
Q:
	R = *I(p.Add(a, v(u(c))+192))
	h = e + R<<5
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 17180393472
	bi = h + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4))) = ar
	cb = Fn9478(m, ar)
	a = m.M
	bj = h + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4))) = 341574
	*I(p.Add(a, base.MemoryEA(m, v(u(h+20)), 0, 4))) = cb
	aH = *J(p.Add(a, v(u(c))+144))
	bk = 524288
	if 63 < R {
		S = bk
		as = R
		aI = aH
		goto q
	}
	if aH&6 != 0 {
		S = bk
		as = R
		aI = aH
		goto q
	}
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+56)), 0, 8))) = cU
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+48)), 0, 8))) = cV
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+40)), 0, 8))) = cW
	cX = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+32)), 0, 8))) = cX
	bl = 0
	cc = Fn64572(m, c+144, 2, bl, bl)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8))) = bT & 4294967295
	bm = *I(p.Add(a, v(u(c))+192))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(e+bm<<5)), 0, 4)))
	cY = *J(p.Add(a, v(u(c))+144))
	S = cd
	as = bm
	aI = cY
q:
	T = S
	V = as
	at = base.B2i32(aI&base.I64_extend_i32_u(S) != 0) | E
O:
	if T == 524288 {
		goto R
	}
	if T != 262144 {
		goto S
	}
	au = *I(p.Add(a, v(u(c))+192))
	bn = e + au<<5
	bo = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(bn+bo)), 0, 4))) = 341574
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = 17180393472
	ce = i(*B(p.Add(a, v(u(c))+146)))
	if ce&bo != 0 {
		w = au
		goto d
	}
	aa = 524288
	ab = au
	goto g
o:
	ap = ba
	Q = -40
T:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[19]))), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[20]))), 0, 4)))
	if P < aq {
		goto U
	}
	if P < bd+aq {
		goto V
	}
U:
	be = Q + 4
	if be != 0 {
		ap = bd + ap
		Q = be
		goto T
	}
	F = 0
	goto p
V:
	bf = 0
	bg = ap + P - aq
	if bg < bf {
		bh = bf
		goto W
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(bg*24+i(k[21]))), 0, 4)))
	bh = b9
W:
	F = bh
	goto p
S:
	if at&1 == 0 {
		aa = T
		ab = V
		goto g
	}
	w = V
	goto d
R:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(s+V<<5)), 0, 4)))
	cg = *I(p.Add(a, v(u(c))+v(k[16])))
	bp = Fn9444(m, c+2256, 8192, cf, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(c))+192))
	aw = e + av<<5
	bq = 8191
	if u(bp) < u(bq) {
		goto X
	}
	br = bq
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(aw+20)), 0, 4))) = br
	ci = 0
	*B(p.Add(a, v(u(c))+v(k[22]))) = b(ci)
	*I(p.Add(a, base.MemoryEA(m, v(u(aw+16)), 0, 4))) = c + 2256
	if at&1 != 0 {
		w = av
		goto d
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	aa = cj
	ab = av
	goto g
a:
	return 0
X:
	br = bp
	goto Y
I:
	x = *I(p.Add(a, v(u(c))+192))
	bs = 1
	if bs < x {
		goto Z
	}
	bt = bs
aa:
	bu = x << 5
	W = e
	bv = w
	ax = 0
ab:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+bv<<5)), 3, 1))))
	if ck&62 == 0 {
		goto ac
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(W+8)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(af+bu)), 0, 4)))
	ay = 0
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 1))))
	if by == ay {
		X = bx
		Y = ay
		goto j
	}
	az = bw + 1
	G = bx
	aA = by
ad:
	aB = aA & 255
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aC != 0 {
		goto ae
	}
	X = G
	Y = aB
j:
	cn = Fn9245(m, Y)
	a = m.M
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	cp = Fn9245(m, co)
	a = m.M
	if cn-cp != 0 {
		goto r
	}
af:
	aD = x
	aE = ax
	goto J
Z:
	bt = x
	goto aa
ag:
	ac = x
	goto h
r:
	bC = ax + 1
	if bt != bC {
		W = W + 32
		bv = x
		ax = bC
		goto ab
	}
	goto ag
ac:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(e+bu)), 0, 4)))
	if cq == cr {
		goto af
	}
	goto r
ah:
	X = bA
	Y = ay
	goto j
ae:
	if aA&255 == aC {
		goto ai
	}
	cl = Fn9245(m, aB)
	a = m.M
	cm = Fn9245(m, aC)
	a = m.M
	if cl != cm {
		X = G
		Y = aB
		goto j
	}
ai:
	bz = 1
	bA = G + bz
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if bB != 0 {
		az = az + bz
		G = bA
		aA = bB
		goto ad
	}
	goto ah
A:
	bM = e + ad<<5
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(bM+20)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+16)), 0, 4)))
	if bN != 0 {
		goto aj
	}
	bO = 9359917
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = bO
	*I(p.Add(a, v(u(c))+76)) = cK
	*I(p.Add(a, v(u(c))+72)) = cL
	*I(p.Add(a, v(u(c))+68)) = 1499324
	*I(p.Add(a, v(u(c))+64)) = 524288
	cM = Fn16056(m, n, c+64)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto f
z:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c8 = *D(p.Add(a, base.MemoryEA(m, v(u(s+ad<<5)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = c8
	*I(p.Add(a, v(u(c))+40)) = cH
	*I(p.Add(a, v(u(c))+36)) = 357797
	*I(p.Add(a, v(u(c))+32)) = 524288
	cI = Fn16056(m, n, c+32)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto f
y:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(s+ad<<5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = c6
	*I(p.Add(a, v(u(c))+8)) = cE
	*I(p.Add(a, v(u(c))+4)) = 448886
	*I(p.Add(a, u(c))) = 524288
	cF = Fn16056(m, n, c)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto f
aj:
	bO = bN
	goto ak
}
func Fn16150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, a3, c, Q, a4, ah, ai, a5, a6, a7, aj, a8, ak, a9, ba, w i
	var x, al, R, bb, bc, bd, am, be, bf, an, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, ao, ap, aq, ar, bs, bt, as, bu, bv, y i
	var l, S, at, f, bw, h, au, g, bx, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, bH, z, o, av, T, bI, aw, bJ, U, ax, bK, V, ay, bL i
	var az, bM, bN, bO, bP, bQ, A, q, aA, W, bR, aB, bS, X, aC, bT i
	var aD, aE, bU, aF, aG, bV, bW, bX, bY, Y, bZ, b0, C, b1, b2, b3 i
	var b4, b5, b6, b7, b8, b9, ca, cb, Z, r, cc, aH, cd, ce, cf, aa i
	var aI, cg, ch, aJ, ci, cj, D, aK, aL, E, ck, F, cl, aM, cm, cn i
	var co, cp, aN, aO, aP, cq, cr, aQ, aR, cs, ct, G, cu, cv, cw, cx i
	var cy, cz, cA, cB, cC, d, cD, e, s, aS, cE, cF, cG, cH, cI, H i
	var cJ, K, t, aT, ab, cK, aU, cL, ac, aV, cM, ad, cN, cO, cP, cQ i
	var cR, L, ae, aW, cS, cT, cU, cV, af, cW, cX, cY, cZ, c0, c1, aX i
	var c2, N, O, aY, c3, c4, c5, c6, c7, c8, ag, c9, aZ, da, a0, a1 i
	var a2 i
	var db, dc, n, dd, de, df, dg, dh j
	_, _, _, _, _, _, _, _, _ = a4, bA, ca, cd, ce, ci, cj, cs, cx
	P = 0
	a3 = m.G0
	c = a3 - 12096
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12088, 1))) = b(P)
	*I(p.Add(a, v(u(c))+v(k[23]))) = P
	*I(p.Add(a, v(u(c))+v(k[24]))) = 15060140
	*J(p.Add(a, v(u(c))+v(k[25]))) = 0
	Q = P
x:
	a4 = Fn12388(m, c+64+Q)
	a = m.M
	ah = Q + 1200
	if ah != 12000 {
		Q = ah
		goto x
	}
	ai = 0
	*I(p.Add(a, v(u(c))+60)) = ai
	*B(p.Add(a, v(u(c))+52)) = b(ai)
	*I(p.Add(a, v(u(c))+48)) = 1
	*I(p.Add(a, v(u(c))+44)) = l0
	a5 = Fn15792(m, c+44, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		goto l
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = a7
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(c))+40)) = aj
	a8 = *I(p.Add(a, v(u(l1))+4))
	if aj != 0 {
		goto y
	}
	ak = c + 32
z:
	*I(p.Add(a, v(u(c))+36)) = ak
	a9 = Fn15059(m, l0, c+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 0 {
		goto l
	}
	w = l1
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if al == 0 {
		goto A
	}
	R = Fn26123(m, l0, al)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if R == 0 {
		w = x
		goto g
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	bd = *I(p.Add(a, u(R)))
	am = Fn15790(m, bc, bd, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if am == 0 {
		w = x
		goto g
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 126, 1))))
	if bf != 1 {
		w = x
		goto g
	}
	an = 0
	Fn52178(m, 3532, an, an)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
l:
	c5 = i(*B(p.Add(a, v(u(c))+52)))
	if c5 != 1 {
		goto m
	}
	*I(p.Add(a, v(u(c))+20)) = 9969724
	c6 = *I(p.Add(a, v(u(c))+44))
	Fn15035(m, c6+776, c+20)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto B
	}
m:
	ag = 1
n:
	c9 = i(*B(p.Add(a, v(u(c))+v(k[26]))))
	if c9 != 1 {
		goto C
	}
	aZ = 0
	*I(p.Add(a, v(u(c))+v(k[23]))) = aZ
	*B(p.Add(a, v(u(c))+v(k[26]))) = b(aZ)
	da = *I(p.Add(a, v(u(c))+v(k[25])))
	Fn9058(m, da)
	a = m.M
C:
	m.G0 = c + 12096
	return ag
h:
	*I(p.Add(a, v(u(l0))+1640)) = aq
	if ao != 2 {
		goto D
	}
	*I(p.Add(a, v(u(l0))+v(k[27]))) = 2
D:
	aY = 0
	*I(p.Add(a, v(u(c))+60)) = aY
	if O == aY {
		ag = N
		goto n
	}
	c3 = Fn15630(m, O)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto o
	}
	Fn9018(m, c3, 876)
	a = m.M
	ag = N
	goto n
p:
	c0 = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12088, 1))))
	if c1 != 1 {
		goto E
	}
	aX = 0
	*I(p.Add(a, v(u(c))+v(k[23]))) = aX
	*B(p.Add(a, v(u(c))+v(k[26]))) = b(aX)
	c2 = *I(p.Add(a, v(u(c))+v(k[25])))
	Fn9058(m, c2)
	a = m.M
E:
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
o:
	return 0
F:
	N = af
	O = L
	goto h
c:
	cY = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn16151(m, c+60, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto p
	}
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto p
A:
	bm = i(*B(p.Add(a, v(u(c))+52)))
	if bm != 1 {
		goto G
	}
	*I(p.Add(a, v(u(c))+20)) = 9969724
	bn = *I(p.Add(a, v(u(c))+44))
	Fn15035(m, bn+776, c+20)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto H
	}
G:
	bq = Fn16144(m, l0, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if bq != 0 {
		goto m
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	ap = 1
	*I(p.Add(a, v(u(l0))+v(k[27]))) = ap
	aq = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = ap
	ar = Fn16234(m, l0, c+64, c+59)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	if ar == 0 {
		goto I
	}
	N = base.B2i32(ar != 1)
	O = 0
	goto h
b:
	bh = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
	if bi != 1 {
		goto J
	}
	*I(p.Add(a, v(u(c))+20)) = 9969724
	bj = *I(p.Add(a, v(u(c))+44))
	Fn15035(m, bj+776, c+20)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto K
	}
J:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto c
y:
	ak = a8
	goto z
K:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	goto F
d:
	cX = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = aq
	if ao != 2 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
M:
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto c
I:
	bt = 0
	*B(p.Add(a, v(u(c))+52)) = b(bt)
	*I(p.Add(a, v(u(c))+48)) = 2
	*I(p.Add(a, v(u(c))+44)) = l0
	as = Fn15792(m, c+44, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto i
	}
	if as != 0 {
		goto N
	}
	Fn16220(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto i
	}
	L = 0
	ae = 0
q:
	aW = 1
	cS = i(*B(p.Add(a, v(u(c))+52)))
	if cS != aW {
		goto O
	}
	*I(p.Add(a, v(u(c))+20)) = 9969724
	cT = *I(p.Add(a, v(u(c))+44))
	Fn15035(m, cT+776, c+20)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto P
	}
O:
	if ae|(as^1) != 0 {
		N = aW
		O = L
		goto h
	}
	af = 0
	Fn16222(m, l0, 86, l1, af, af)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto d
	}
	goto L
i:
	cN = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
	if cO != 1 {
		goto Q
	}
	*I(p.Add(a, v(u(c))+20)) = 9969724
	cP = *I(p.Add(a, v(u(c))+44))
	Fn15035(m, cP+776, c+20)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto R
	}
Q:
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto d
N:
	*I(p.Add(a, v(u(c))+28)) = 0
	*J(p.Add(a, v(u(c))+20)) = 0
	y = 1
	l = l1
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if at == 0 {
		C = y
		goto f
	}
	f = Fn26123(m, l0, at)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if f == 0 {
		ad = S
		goto j
	}
	h = *I(p.Add(a, u(S)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	g = Fn26123(m, l0, au)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if g == 0 {
		ad = h
		goto j
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	bz = *I(p.Add(a, u(f)))
	bA = Fn15843(m, by, bz, c+20)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if bC == 0 {
		goto S
	}
	bD = *I(p.Add(a, u(g)))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))))
	if bE != 0 {
		goto r
	}
S:
	*I(p.Add(a, v(u(c))+16)) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	Fn15091(m, f, c+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto s
	}
	bG = *I(p.Add(a, v(u(c))+8))
	bH = *I(p.Add(a, v(u(c))+12))
	if bG != bH {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12092, 4))) = c + 8
	a2 = c + i(k[28])
	z = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if o == 0 {
		goto r
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if o == av {
		U = o
		ax = z
		goto U
	}
	T = av + -40
V:
	bI = Fn15513(m, T)
	a = m.M
	if o != bI {
		T = T + -40
		goto V
	}
	aw = *I(p.Add(a, u(a2)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	U = bJ
	ax = aw
U:
	*I(p.Add(a, v(u(z))+4)) = o
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	Fn9018(m, U, bK-U)
	a = m.M
r:
	V = 0
	ay = Fn16145(m, l0, c+64, V, g, V, V)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if ay == 0 {
		goto W
	}
	az = 0
	if ay < az {
		C = az
		goto f
	}
	bM = *I(p.Add(a, v(u(c))+v(k[29])))
	Fn16127(m, l0, c+12072, f, base.B2i32(bM != 0))
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	y = 0
	l = h
	goto e
j:
	y = 0
	l = ad
	goto e
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12092, 4))) = c + 8
	a0 = c + i(k[28])
	K = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if t == 0 {
		goto Y
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if t == aT {
		ac = t
		aV = K
		goto Z
	}
	ab = aT + -40
aa:
	cK = Fn15513(m, ab)
	a = m.M
	if t != cK {
		ab = ab + -40
		goto aa
	}
	aU = *I(p.Add(a, u(a0)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	ac = cL
	aV = aU
Z:
	*I(p.Add(a, v(u(K))+4)) = t
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	Fn9018(m, ac, cM-ac)
	a = m.M
Y:
	ad = h
	goto j
a:
	cI = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if H == 0 {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = H
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	Fn9018(m, H, cJ-H)
	a = m.M
ab:
	{
		m.ExcTag = u(cI)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto i
ac:
	cv = *I(p.Add(a, v(u(c))+v(k[30])))
	cw = *I(p.Add(a, v(u(c))+v(k[31])))
	cx = Fn15099(m, l0, cv, cw, f, g)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *I(p.Add(a, v(u(l0))+v(k[32])))
	cA = Fn15296(m, cz, f)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		l = h
		goto e
	}
	cC = *I(p.Add(a, v(u(c))+60))
	if cC != 0 {
		goto t
	}
	d = Fn9012(m, 876)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 872, 4))) = e
	*I(p.Add(a, v(u(d))+864)) = e
	*I(p.Add(a, v(u(d))+860)) = 9968728
	*I(p.Add(a, v(u(d))+856)) = e
	*I(p.Add(a, v(u(d))+844)) = e
	n = 0
	*J(p.Add(a, v(u(d))+836)) = n
	*B(p.Add(a, v(u(d))+96)) = b(e)
	*I(p.Add(a, v(u(d))+92)) = e
	s = 15060140
	*I(p.Add(a, v(u(d))+88)) = s
	*J(p.Add(a, v(u(d))+80)) = n
	*B(p.Add(a, v(u(d))+76)) = b(e)
	*I(p.Add(a, v(u(d))+72)) = e
	*I(p.Add(a, v(u(d))+68)) = s
	*J(p.Add(a, v(u(d))+60)) = n
	*B(p.Add(a, v(u(d))+56)) = b(e)
	*I(p.Add(a, v(u(d))+52)) = e
	*I(p.Add(a, v(u(d))+48)) = s
	*J(p.Add(a, v(u(d))+40)) = n
	*B(p.Add(a, v(u(d))+36)) = b(e)
	*I(p.Add(a, v(u(d))+32)) = e
	*I(p.Add(a, v(u(d))+28)) = s
	*J(p.Add(a, v(u(d))+20)) = n
	*B(p.Add(a, v(u(d))+16)) = b(e)
	*I(p.Add(a, v(u(d))+12)) = e
	*I(p.Add(a, v(u(d))+8)) = s
	*J(p.Add(a, u(d))) = n
	Fn15629(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+60)) = d
	aS = *I(p.Add(a, v(u(l0))+v(k[32])))
	if d == aS {
		goto t
	}
	Fn15631(m, d)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn15635(m, d, aS)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
t:
	cG = *I(p.Add(a, v(u(l0))+v(k[32])))
	Fn15297(m, cG, au)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	l = h
	goto e
f:
	Fn15799(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn15782(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if C&1 != 0 {
		goto u
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 72, 4)))
	if b4 == 3 {
		goto u
	}
	b5 = Fn11009(m, c+12072)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = b5
	*I(p.Add(a, u(c))) = 827957
	Fn52178(m, 1396, 0, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
u:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 72, 4)))
	if b9 == 3 {
		goto ad
	}
	ca = Fn16264(m, l0, c+7264)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
ad:
	Z = *I(p.Add(a, v(u(l0))+v(k[32])))
	r = *I(p.Add(a, v(u(c))+60))
	if r == 0 {
		goto v
	}
	cc = *I(p.Add(a, v(u(l0))+v(k[32])))
	if r == cc {
		goto v
	}
	aH = l0 + 3240
	cd = Fn9546(m, aH)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[32]))) = r
	ce = Fn9550(m, aH)
	a = m.M
v:
	cf = i(*B(p.Add(a, v(u(c))+59)))
	aa = 0
	aI = Fn16223(m, l0, cf, aa, aa, aa, 1, c+20)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if Z == 0 {
		goto w
	}
	ch = *I(p.Add(a, v(u(l0))+v(k[32])))
	if Z == ch {
		goto w
	}
	aJ = l0 + 3240
	ci = Fn9546(m, aJ)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[32]))) = Z
	cj = Fn9550(m, aJ)
	a = m.M
w:
	D = l1
k:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	if aL == 0 {
		goto ae
	}
	E = *I(p.Add(a, u(aK)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = Fn26123(m, l0, aL)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if F == 0 {
		D = E
		goto k
	}
	aM = Fn26123(m, l0, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aM == 0 {
		D = E
		goto k
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	co = *I(p.Add(a, v(u(l0))+v(k[33])))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 72, 4)))
	aN = *I(p.Add(a, v(u(F))+8))
	aO = *I(p.Add(a, u(F)))
	aP = Fn15790(m, aN, aO, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if aP != 0 {
		goto af
	}
	aQ = 0
ag:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	cs = Fn29149(m, l0, 8, 931392, base.B2i32(cp == 3), aO, aN, cn, aQ&1, aR, aR)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	D = E
	goto k
W:
	aD = 0
	aE = Fn16145(m, l0, c+64, aD, f, g, aD)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if 0 < aE {
		goto ah
	}
	aF = 0
	if aE < aF {
		C = aF
		goto f
	}
	aG = 0
	bV = *I(p.Add(a, v(u(c))+v(k[29])))
	Fn16127(m, l0, c+12072, f, base.B2i32(bV != aG))
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	y = aG
	l = h
	goto e
s:
	bQ = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12092, 4))) = c + 8
	a1 = c + i(k[28])
	A = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if q == 0 {
		goto ai
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if q == aA {
		X = q
		aC = A
		goto aj
	}
	W = aA + -40
ak:
	bR = Fn15513(m, W)
	a = m.M
	if q != bR {
		W = W + -40
		goto ak
	}
	aB = *I(p.Add(a, u(a1)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	X = bS
	aC = aB
aj:
	*I(p.Add(a, v(u(A))+4)) = q
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	Fn9018(m, X, bT-X)
	a = m.M
ai:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto a
T:
	bO = *I(p.Add(a, v(u(c))+v(k[29])))
	Fn16127(m, l0, c+12072, f, base.B2i32(bO != 0))
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto s
	}
	goto X
ah:
	bX = 0
	*B(p.Add(a, v(u(c))+16)) = b(bX)
	bY = *I(p.Add(a, v(u(c))+v(k[34])))
	*I(p.Add(a, v(u(c))+12)) = bY
	*I(p.Add(a, v(u(c))+8)) = l0
	Y = 8
	bZ = Fn15272(m, f, f+Y, g, g+Y, c+Y)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto ac
	}
	C = 0
	goto f
ae:
	G = *I(p.Add(a, v(u(c))+20))
	if G == 0 {
		L = r
		ae = aI
		goto q
	}
	*I(p.Add(a, v(u(c))+24)) = G
	cu = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, G, cu-G)
	a = m.M
	L = r
	ae = aI
	goto q
af:
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 126, 1))))
	aQ = cr
	goto ag
R:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aL, c, f, aM, aN, af, aO, ag, aP, aQ, aR, aS, E, aT, aU i
	var q, ah, aV, aW, aX, aY, aZ, a0, h, a1, a2, F, a3, ai, a4, a5 i
	var a6, a7, a8, G, a9, ba, H, bb, bc, bd, be, bf, bg, e, aj, bh i
	var ak, bi, al, K, am, s, an, ao, t, ap, L, bj, N, aq, C, bk i
	var bl, bm, bn, ar, bo, as, k, bp, bq, O, br, bs, bt, at, bu, bv i
	var au, P, av, w, aw, ax, x, ay, Q, bw, R, bx, n, by, y, az i
	var bz, bA, bB, bC, aA, bD, bE, o, bF, bG, bH, bI, D, bJ, aB, aC i
	var g, bK, bL, bM, T, bN, bO, bP, bQ, U, bR, bS, bT, bU, V, bV i
	var bW, bX, bY, W, bZ, b0, b1, b2, b3, aD, b4, aE, b5, aF, b6, b7 i
	var b8, b9, ca, cb, cc, cd, ce, X, cf, r, cg, ch, ci, cj, ck, aG i
	var aH, cl, cm, cn, co, cp, cq, cr, cs, aI, Y, ct, cu, cv, cw, cx i
	var aJ, cy, aK, cz, cA, cB, cC, Z, cD, cE, cF, d, cG, cH, cI, aa i
	var cJ, cK, cL, cM, cN, cO, cP, cQ, ab, cR, cS, cT, ac, cU, cV, ad i
	var cW, cX, cY, cZ, c0, c1, z, c2, c3, ae, c4, c5, c6, A i
	var c7, c8, c9, da, db, dc, dd j
	_, _, _, _, _, _ = bs, bB, bJ, ca, cc, cr
	l = 0
	aL = m.G0
	c = aL - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 200, 4)))
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(af)
	*B(p.Add(a, v(u(c))+68)) = b(af)
	*I(p.Add(a, v(u(c))+64)) = l
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 200, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 168, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, ag)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		d = l
		goto a
	}
	if aR == 245 {
		goto w
	}
	E = 0
	Fn52178(m, 3982, E, E)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		d = E
		goto a
	}
l:
	z = 1
	c2 = i(*B(p.Add(a, v(u(c))+88)))
	if c2 != z {
		A = z
		goto c
	}
	c3 = i(*B(p.Add(a, v(u(c))+68)))
	if c3&1 != 0 {
		A = z
		goto c
	}
	ae = *I(p.Add(a, v(u(c))+64))
	if ae == 0 {
		A = z
		goto c
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 4, 4)))
	m.T0[c5].(func(*base.Module, i))(m, ae)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	A = z
c:
	m.G0 = c + 96
	return A
f:
	cU = i(*B(p.Add(a, v(u(c))+88)))
	if cU != 1 {
		goto g
	}
	cV = i(*B(p.Add(a, v(u(c))+68)))
	if cV&1 != 0 {
		goto g
	}
	ad = *I(p.Add(a, v(u(c))+64))
	if ad == 0 {
		goto g
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 4, 4)))
	m.T0[cX].(func(*base.Module, i))(m, ad)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
g:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 4, 4)))
	m.T0[c0].(func(*base.Module, i))(m, e)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	A = ac
	goto c
m:
	cP = i(*B(p.Add(a, v(u(c))+32)))
	if cP != 1 {
		goto h
	}
	cQ = i(*B(p.Add(a, v(u(c))+12)))
	if cQ&1 != 0 {
		goto h
	}
	ab = *I(p.Add(a, v(u(c))+8))
	if ab == 0 {
		goto h
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 4, 4)))
	m.T0[cS].(func(*base.Module, i))(m, ab)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
h:
	ac = base.B2i32(aJ != 0)
	goto f
a:
	cG = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))))
	if cH != 1 {
		goto i
	}
	cI = i(*B(p.Add(a, v(u(c))+68)))
	if cI&1 != 0 {
		goto i
	}
	aa = *I(p.Add(a, v(u(c))+64))
	if aa == 0 {
		goto i
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 4, 4)))
	m.T0[cK].(func(*base.Module, i))(m, aa)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
i:
	if d == 0 {
		goto x
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 4, 4)))
	m.T0[cN].(func(*base.Module, i))(m, d)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
x:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
b:
	return 0
w:
	aU = *I(p.Add(a, v(u(l1))+48))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 200, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if ah == 0 {
		goto y
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if aV&aW != 0 {
		goto j
	}
n:
	a5 = Fn11016(m, q, c+64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		d = l
		goto a
	}
	if a5 != 0 {
		goto l
	}
	a7 = Fn28892(m, c+64)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		d = l
		goto a
	}
	if a7 == 6 {
		goto z
	}
	G = 0
	Fn52178(m, 3982, G, G)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		d = G
		goto a
	}
	goto l
d:
	*I(p.Add(a, v(u(c))+60)) = 3
	aj = c + 60
	*I(p.Add(a, v(u(c))+44)) = aj
	Fn16183(m, c+8, aj, c+44)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		d = e
		goto a
	}
	ak = e + 8
	bi = *I(p.Add(a, v(u(c))+8))
	al = bi + 20
	K = e + 12
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if am == 0 {
		goto o
	}
	s = am
	an = K
A:
	ao = Fn28863(m, s, s+16, al)
	a = m.M
	if ao != 0 {
		goto B
	}
	t = s
C:
	if ao != 0 {
		goto D
	}
	ap = 0
E:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s+ap)), 0, 4)))
	if L != 0 {
		s = L
		an = t
		goto A
	}
	if t == K {
		goto o
	}
	bj = Fn28863(m, L, al, t+16)
	a = m.M
	if bj == 0 {
		N = t
		goto F
	}
o:
	N = K
F:
	aq = e + 12
	if N == aq {
		goto p
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	if C == 0 {
		goto p
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, C)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		d = e
		goto a
	}
	if bm == 6 {
		n = C
		goto q
	}
p:
	*I(p.Add(a, v(u(c))+60)) = 3
	ar = c + 60
	*I(p.Add(a, v(u(c))+44)) = ar
	Fn16183(m, c+8, ar, c+44)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		d = e
		goto a
	}
	as = *I(p.Add(a, v(u(c))+8))
	k = Fn52206(m, 24, 16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto G
	}
	if k == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10836904
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4))) = O
	*I(p.Add(a, v(u(k))+12)) = O
	br = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(k))+16)) = br
	*I(p.Add(a, v(u(k))+8)) = k + 12
H:
	bs = Fn28845(m, e, as+20, k)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = 3
	at = c + 60
	*I(p.Add(a, v(u(c))+44)) = at
	Fn16183(m, c+8, at, c+44)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		d = e
		goto a
	}
	bv = *I(p.Add(a, v(u(c))+8))
	au = bv + 20
	P = e + 12
	av = *I(p.Add(a, v(u(ak))+4))
	if av == 0 {
		goto r
	}
	w = av
	aw = P
I:
	ax = Fn28863(m, w, w+16, au)
	a = m.M
	if ax != 0 {
		goto J
	}
	x = w
K:
	if ax != 0 {
		goto L
	}
	ay = 0
M:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w+ay)), 0, 4)))
	if Q != 0 {
		w = Q
		aw = x
		goto I
	}
	if x == P {
		goto r
	}
	bw = Fn28863(m, Q, au, x+16)
	a = m.M
	if bw == 0 {
		R = x
		goto N
	}
r:
	R = P
N:
	if R != aq {
		goto O
	}
	n = 0
q:
	by = *I(p.Add(a, v(u(l1))+48))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 200, 4)))
	if aN != 1 {
		goto P
	}
	*I(p.Add(a, v(u(c))+60)) = 4
	az = c + 60
	*I(p.Add(a, v(u(c))+44)) = az
	Fn16183(m, c+8, az, c+44)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		d = e
		goto a
	}
	bA = *I(p.Add(a, v(u(c))+8))
	bB = Fn28858(m, n, bA+20)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		d = e
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = 4
	aA = c + 60
	*I(p.Add(a, v(u(c))+44)) = aA
	Fn16183(m, c+8, aA, c+44)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		d = e
		goto a
	}
	bE = *I(p.Add(a, v(u(c))+8))
	o = Fn52206(m, 20, 16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto Q
	}
	if o == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9823728
	aG = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aG
	aH = o + 8
	cl = i(*S(p.Add(a, v(u(f))+11)))
	if cl < aG {
		goto R
	}
	da = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = da
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 4))) = cm
s:
	cr = Fn28845(m, n, bE+20, o)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		d = e
		goto a
	}
S:
	aI = 1
	*B(p.Add(a, v(u(c))+32)) = b(aI)
	*B(p.Add(a, v(u(c))+12)) = b(aI)
	*I(p.Add(a, v(u(c))+8)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if Y == 0 {
		goto T
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))))
	cv = ct & (cu ^ -1)
	*B(p.Add(a, u(Y))) = b(cv)
t:
	aJ = Fn11014(m, y, c+8)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto u
	}
	if aJ == 0 {
		goto m
	}
	aK = 0
	Fn52178(m, 3982, aK, aK)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto u
	}
	goto m
j:
	h = Fn52206(m, 24, 16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto U
	}
	if h == 0 {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10836904
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = F
	*I(p.Add(a, v(u(h))+12)) = F
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(h))+16)) = a3
	*I(p.Add(a, v(u(h))+8)) = h + 12
V:
	ai = 0
	*I(p.Add(a, v(u(c))+8)) = ai
	Fn16182(m, c+8, ai)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		d = l
		goto a
	}
	e = h
	goto d
y:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if aX != 1 {
		goto W
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 17, 1))))
	if aY == 0 {
		goto n
	}
	goto j
W:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 1690, 1))))
	if a0 != 1 {
		goto n
	}
	goto j
U:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		d = l
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ba = i(*B(p.Add(a, v(u(c))+88)))
	if ba != 1 {
		goto X
	}
	H = *I(p.Add(a, v(u(c))+64))
	if H != 0 {
		goto Y
	}
	e = 0
	goto d
X:
	bf = Fn28850(m, c+64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		d = l
		goto a
	}
	e = bf
	goto d
Y:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 24, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, H)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		d = 0
		goto a
	}
	e = bd
	goto d
B:
	t = an
	goto C
D:
	ap = 4
	goto E
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		d = as
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	x = aw
	goto K
L:
	ay = 4
	goto M
O:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	n = bx
	goto q
P:
	bH = *I(p.Add(a, u(f)))
	bI = *I(p.Add(a, v(u(f))+4))
	D = i(*S(p.Add(a, v(u(f))+11)))
	*I(p.Add(a, v(u(c))+20)) = 9971500
	*I(p.Add(a, v(u(c))+16)) = 9013
	*I(p.Add(a, v(u(c))+56)) = 9971628
	*I(p.Add(a, v(u(c))+52)) = 9014
	bJ = base.B2i32(D < 0)
	if D < 0 {
		goto Z
	}
	aB = f
aa:
	if D < 0 {
		goto ab
	}
	aC = D
ac:
	g = Fn28847(m, aB, aC, c+8, c+44)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto ad
	}
	bU = *I(p.Add(a, v(u(c))+56))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	if V == 0 {
		goto ae
	}
	bV = *I(p.Add(a, v(u(c))+44))
	m.T0[V].(func(*base.Module, i))(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto af
	}
ae:
	bY = *I(p.Add(a, v(u(c))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	if W == 0 {
		goto ag
	}
	bZ = *I(p.Add(a, v(u(c))+8))
	m.T0[W].(func(*base.Module, i))(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto ah
	}
ag:
	if g == 0 {
		goto ai
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 8, 4)))
	aD = m.T0[b3].(func(*base.Module, i) i)(m, g)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		r = g
		goto e
	}
	if aD == 6 {
		goto aj
	}
ai:
	aE = 0
	Fn52178(m, 3982, aE, aE)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		r = g
		goto e
	}
	aF = 1
	if g == 0 {
		ac = aF
		goto f
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 4, 4)))
	m.T0[b7].(func(*base.Module, i))(m, g)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	ac = aF
	goto f
Q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		d = e
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bL = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 4, 4)))
	if T == 0 {
		goto ak
	}
	bN = *I(p.Add(a, v(u(c))+44))
	m.T0[T].(func(*base.Module, i))(m, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto al
	}
ak:
	bQ = *I(p.Add(a, v(u(c))+20))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 4, 4)))
	if U == 0 {
		goto am
	}
	bR = *I(p.Add(a, v(u(c))+8))
	m.T0[U].(func(*base.Module, i))(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto an
	}
am:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	d = e
	goto a
Z:
	aB = bH
	goto aa
ab:
	aC = bI
	goto ac
al:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		d = T
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		d = U
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		d = V
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		d = W
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn16182(m, c+8, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		d = aD
		goto a
	}
	goto S
e:
	cg = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if r == 0 {
		goto ao
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	m.T0[ci].(func(*base.Module, i))(m, r)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
ao:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	d = e
	goto a
aj:
	*I(p.Add(a, v(u(c))+8)) = 0
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if b9 != 0 {
		goto ap
	}
	ca = Fn28840(m, n, g)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		goto v
	}
aq:
	ce = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = 0
	Fn16182(m, c+8, X)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		r = X
		goto e
	}
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	r = X
	goto e
ap:
	cc = Fn28862(m, n, g)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto aq
	}
	goto v
R:
	cn = *I(p.Add(a, u(f)))
	co = *I(p.Add(a, v(u(f))+4))
	Fn7948(m, aH, cn, co)
	a = m.M
	cp = m.ExcPending
	if cp == 0 {
		goto s
	}
	cq = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, o)
	a = m.M
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	d = e
	goto a
T:
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 1))))
	if cw != 1 {
		goto t
	}
	cx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 17, 1))) = b(cx)
	goto t
u:
	cA = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if cB != 1 {
		goto k
	}
	cC = i(*B(p.Add(a, v(u(c))+12)))
	if cC&1 != 0 {
		goto k
	}
	Z = *I(p.Add(a, v(u(c))+8))
	if Z == 0 {
		goto k
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	m.T0[cE].(func(*base.Module, i))(m, Z)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
k:
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	d = e
	goto a
	goto b
}
func Fn18320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, aq, c, P, g, ar, d, as, at, au, av, aw, ax, ay, az, aA i
	var aB, Q, aC, aD, t, aE, aF, R, aG, aH, w, aI, aJ, aK, aL, o i
	var aM, e, aN, aO, aP, aQ, aR, aS, f, aT, aU, x, T, aV, y, U i
	var h, V, z, aW, aX, aY, W, l, aZ, A, C, a0, a1, D, X, r i
	var Y, E, Z, F, a2, G, H, a3, K, L, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, n, bg, bh, bi, bj, bk, bl, bm, bn, bo i
	var bp, s, bq, aa, br, ab, bs, bt, ac, bu, bv, bw, bx, ad, by, ae i
	var af, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN i
	var bO, bP, bQ, bR, bS, bT, bU, bV, N, bW, bX, bY, bZ, b0, b1, b2 i
	var b3, b4, ag, b5, b6, b7, b8, ah, b9, ai, aj, ca, cb, cc, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, ak i
	var cu, cv, al, cw, cx, cy, cz, cA, cB, cC, cD, O, am, cE, cF, cG i
	var cH, cI, cJ, cK, cL, cM, cN, an, cO, cP, ao, cQ i
	var ap, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 j
	_, _, _, _, _, _, _, _, _, _, _ = a6, a9, bn, bq, bs, bA, b3, cb, cq, cJ, cL
	q = 0
	aq = m.G0
	c = aq - 256
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 1))) = b(q)
	*I(p.Add(a, v(u(c))+244)) = q
	P = 15060140
	*I(p.Add(a, v(u(c))+240)) = P
	ap = 0
	*J(p.Add(a, v(u(c))+232)) = ap
	*B(p.Add(a, v(u(c))+228)) = b(q)
	*I(p.Add(a, v(u(c))+224)) = q
	*I(p.Add(a, v(u(c))+220)) = P
	*J(p.Add(a, v(u(c))+212)) = ap
	g = Fn9646(m, c+56, 9359917)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	d = Fn12430(m, c+72, g, 16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto o
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ax {
		goto p
	}
	ay = *I(p.Add(a, u(g)))
	az = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
p:
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(aA)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 144, 4)))
	t = m.T0[aD].(func(*base.Module, i, i) i)(m, Q, c+232)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 144, 4)))
	w = m.T0[aH].(func(*base.Module, i, i) i)(m, R, c+212)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if t == 0 {
		goto q
	}
	if w != 0 {
		goto r
	}
q:
	aJ = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aJ)
	O = 0
g:
	am = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = am
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(am+-12)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+cE)), 0, 4))) = cF
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < cG {
		goto s
	}
	cH = *I(p.Add(a, v(u(d))+36))
	cI = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, cH, cI&2147483647)
	a = m.M
s:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	cJ = Fn8423(m, d+8)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto c
	}
	cL = Fn8075(m, d+56)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	cN = i(*B(p.Add(a, v(u(c))+228)))
	if cN != 1 {
		goto t
	}
	an = 0
	*I(p.Add(a, v(u(c))+224)) = an
	*B(p.Add(a, v(u(c))+228)) = b(an)
	cO = *I(p.Add(a, v(u(c))+212))
	Fn9058(m, cO)
	a = m.M
t:
	cP = i(*B(p.Add(a, v(u(c))+248)))
	if cP != 1 {
		goto u
	}
	ao = 0
	*I(p.Add(a, v(u(c))+244)) = ao
	*B(p.Add(a, v(u(c))+248)) = b(ao)
	cQ = *I(p.Add(a, v(u(c))+232))
	Fn9058(m, cQ)
	a = m.M
u:
	m.G0 = c + 256
	return O
v:
	cx = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < cx {
		goto w
	}
	cy = *I(p.Add(a, v(u(c))+40))
	cz = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cy, cz&2147483647)
	a = m.M
w:
	cA = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < cA {
		goto x
	}
	cB = *I(p.Add(a, v(u(c))+56))
	cC = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
x:
	cD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(cD)
	O = l1
	goto g
e:
	cs = i(m.ExcTag)
	c1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 1))))
	if ct != 1 {
		goto y
	}
	ak = 0
	*I(p.Add(a, v(u(c))+224)) = ak
	*B(p.Add(a, v(u(c))+228)) = b(ak)
	cu = *I(p.Add(a, v(u(c))+212))
	Fn9058(m, cu)
	a = m.M
y:
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 1))))
	if cv != 1 {
		goto z
	}
	al = 0
	*I(p.Add(a, v(u(c))+244)) = al
	*B(p.Add(a, v(u(c))+248)) = b(al)
	cw = *I(p.Add(a, v(u(c))+232))
	Fn9058(m, cw)
	a = m.M
z:
	{
		m.ExcTag = u(cs)
		m.ExcVals[0] = v(c1)
		m.ExcPending = 1
	}
c:
	return 0
o:
	at = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < au {
		goto A
	}
	av = *I(p.Add(a, u(g)))
	aw = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto e
b:
	cp = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = Fn15421(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto e
	}
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto e
r:
	aK = Fn11009(m, t)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	o = Fn11138(m, c+56, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	e = Fn46546(m, o)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto B
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aR {
		goto C
	}
	aS = *I(p.Add(a, u(o)))
	Fn9058(m, aS)
	a = m.M
C:
	if e != 0 {
		goto D
	}
	f = Fn9626(m, c+56)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = 0
	T = Fn64572(m, aU, 65536, x, x)
	a = m.M
	if T == x {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 2
E:
	aV = *I(p.Add(a, u(f)))
	y = 0
	U = Fn64572(m, aV, 2, y, y)
	a = m.M
	if U == y {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = 13320
F:
	h = 0
G:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[35]))), 0, 1))))
	if V == 47 {
		goto h
	}
	if V == 92 {
		goto h
	}
	h = h + -1
	goto G
B:
	aO = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aP {
		goto H
	}
	aQ = *I(p.Add(a, u(o)))
	Fn9058(m, aQ)
	a = m.M
H:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto b
a:
	cl = i(m.ExcTag)
	cZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto I
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 64, 4)))
	m.T0[cn].(func(*base.Module, i))(m, e)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto c
	}
I:
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(cZ)
		m.ExcPending = 1
	}
	goto b
J:
	b3 = Fn9629(m, f)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ag = d + 4
	Fn15195(m, c+56, ag, c+40)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = i(*S(p.Add(a, v(u(c))+67)))
	b7 = *I(p.Add(a, v(u(c))+56))
	Fn15195(m, c+40, ag, c+28)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto i
	}
	if b6 < 0 {
		goto K
	}
	ah = c + 56
L:
	b9 = *I(p.Add(a, v(u(c))+44))
	ai = i(*S(p.Add(a, v(u(c))+51)))
	if ai < 0 {
		goto M
	}
	aj = ai
N:
	ca = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cb = Fn28756(m, l1, ah, aj, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto O
	}
	goto v
D:
	bb = Fn11009(m, w)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn11009(m, w)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn9478(m, bd)
	a = m.M
	n = Fn18321(m, c+56, bb, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+40)) = 0
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 40, 4)))
	bj = m.T0[bi].(func(*base.Module, i, i) i)(m, e, n)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	if bj == 0 {
		goto P
	}
	bl = *I(p.Add(a, u(e)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 52, 4)))
	bn = m.T0[bm].(func(*base.Module, i, i, i) i)(m, e, n, c+40)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto d
	}
	bp = *I(p.Add(a, v(u(c))+40))
	s = i(*S(p.Add(a, v(u(c))+51)))
	bq = base.B2i32(s < 0)
	if s < 0 {
		goto Q
	}
	aa = c + 40
R:
	br = *I(p.Add(a, v(u(c))+44))
	if s < 0 {
		goto S
	}
	ab = s
T:
	bs = Fn9639(m, d, aa, ab)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto d
	}
	ac = d + 4
	Fn15195(m, c+28, ac, c+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto d
	}
	bv = i(*S(p.Add(a, v(u(c))+39)))
	bw = *I(p.Add(a, v(u(c))+28))
	Fn15195(m, c+16, ac, c+255)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto j
	}
	if bv < 0 {
		goto U
	}
	ad = c + 28
V:
	by = *I(p.Add(a, v(u(c))+20))
	ae = i(*S(p.Add(a, v(u(c))+27)))
	if ae < 0 {
		goto W
	}
	af = ae
X:
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bA = Fn28756(m, l1, ad, af, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto Y
	}
	bQ = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bQ {
		goto Z
	}
	bR = *I(p.Add(a, v(u(c))+16))
	bS = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
Z:
	bT = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bT {
		N = l1
		goto k
	}
	bU = *I(p.Add(a, v(u(c))+28))
	bV = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
	N = l1
k:
	bW = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < bW {
		goto aa
	}
	bX = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, bX)
	a = m.M
aa:
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bY {
		goto ab
	}
	bZ = *I(p.Add(a, u(n)))
	Fn9058(m, bZ)
	a = m.M
ab:
	b0 = *I(p.Add(a, u(e)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 64, 4)))
	m.T0[b1].(func(*base.Module, i))(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	O = N
	goto g
h:
	z = 0
	if h != -9 {
		l = z
		goto f
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[36]))), 0, 1))))
	if aW != 112 {
		l = z
		goto f
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[37]))), 0, 1))))
	if aX != 108 {
		l = z
		goto f
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[38]))), 0, 1))))
	if aY == 95 {
		goto ac
	}
	W = 0
ad:
	l = W
f:
	if l == 0 {
		goto l
	}
	aZ = *I(p.Add(a, u(f)))
	A = 0
	C = Fn64572(m, aZ, 512, A, A)
	a = m.M
	if C == A {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = l
	a0 = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = a0
l:
	a1 = *I(p.Add(a, u(f)))
	D = 0
	X = Fn64572(m, a1, 128, D, D)
	a = m.M
	if X == D {
		goto ae
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 5198
ae:
	r = 32
af:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[39]))), 0, 1))))
	if Y == 47 {
		goto m
	}
	if Y == 92 {
		goto m
	}
	E = -1
	Z = r + E
	if Z != E {
		r = Z
		goto af
	}
	F = E
ag:
	a2 = *I(p.Add(a, u(f)))
	G = 0
	H = Fn64572(m, a2, 64, G, G)
	a = m.M
	if H == G {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 31 - F
	*I(p.Add(a, u(H))) = F + 517836
ah:
	a3 = *I(p.Add(a, u(f)))
	K = 0
	L = Fn64572(m, a3, 256, K, K)
	a = m.M
	if L == K {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 7
	*I(p.Add(a, u(L))) = 203116
ai:
	a4 = Fn11009(m, t)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto n
	}
	*I(p.Add(a, u(c))) = a4
	a6 = Fn9627(m, f, 13320, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto n
	}
	goto J
ac:
	W = 305676
	goto ad
n:
	a8 = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = Fn9629(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
m:
	F = r
	goto ag
P:
	bP = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bP)
	N = 0
	goto k
d:
	bK = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < bL {
		goto aj
	}
	bM = *I(p.Add(a, v(u(c))+40))
	Fn9058(m, bM)
	a = m.M
aj:
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bN {
		goto ak
	}
	bO = *I(p.Add(a, u(n)))
	Fn9058(m, bO)
	a = m.M
ak:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
Q:
	aa = bp
	goto R
S:
	ab = br
	goto T
j:
	bG = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < bH {
		goto al
	}
	bI = *I(p.Add(a, v(u(c))+28))
	bJ = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
al:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto d
Y:
	bC = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bD {
		goto am
	}
	bE = *I(p.Add(a, v(u(c))+16))
	bF = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto j
U:
	ad = bw
	goto V
W:
	af = by
	goto X
i:
	ch = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < ci {
		goto an
	}
	cj = *I(p.Add(a, v(u(c))+56))
	ck = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, cj, ck&2147483647)
	a = m.M
an:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto a
O:
	cd = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < ce {
		goto ao
	}
	cf = *I(p.Add(a, v(u(c))+40))
	cg = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto i
K:
	ah = b7
	goto L
M:
	aj = b9
	goto N
	goto c
}
func Fn22323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c0, c, d, c1, ag, c2, bj, c3, c4, c5, c6, bk, c7, c8, c9, da i
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq i
	var dr, bl, ds, dt, du, dv, b4, dw, dx, bm, bn, aj, b5, bo, dy, b6 i
	var dz, b7, b8, dA, b9, dB, bp, dC, dD, dE, dF, dG, dH, dI, dJ, dK i
	var dL, ak, dM, ca, dN, dO, E, dP, z, dQ, dR, dS, dT, dU, dV, dW i
	var dX, al, am, e, an, dY, H, cb, cc, dZ, K, cd, ao, d0, bq, ap i
	var d1, br, d2, bs, bt, aq, d3, ar, d4, bu, d5, F, d6, L, A, d7 i
	var d8, d9, ea, eb, ec, ed, ee, as, at, f, au, ef, N, ce, cf, eg i
	var O, cg, av, eh, bv, aw, ei, bw, ej, bx, by, ax, ek, ay, el, bz i
	var em, G, en, ah, C, eo, ep, eq, er, es, et, eu, ev, az, aA, g i
	var aB, ew, P, ch, ci, ex, Q, cj, aC, ey, bA, aD, ez, bB, eA, bC i
	var bD, aE, eB, aF, eC, bE, eD, ai, ck, h, eE, eF, cl, eG, cm, aG i
	var aH, l, aI, eH, R, cn, co, eI, T, cp, aJ, eJ, bF, aK, eK, bG i
	var eL, bH, bI, aL, eM, aM, eN, bJ, eO, cq, aN, n, eP, eQ, cr, eR i
	var cs, aO, aP, o, aQ, eS, V, ct, cu, eT, W, cv, aR, eU, bK, aS i
	var eV, bL, eW, bM, bN, aT, eX, aU, eY, bO, eZ, cw, aV, q, e0, e1 i
	var cx, e2, cy, aW, aX, r, aY, e3, X, cz, cA, e4, Y, cB, aZ, e5 i
	var bP, a0, e6, bQ, e7, bR, bS, a1, e8, a2, e9, bT, fa, cC, a3, s i
	var fb, fc, cD, fd, cE, a4, a5, t, a6, fe, Z, cF, cG, ff, aa, cH i
	var a7, fg, bU, a8, fh, bV, fi, bW, bX, a9, fj, ba, fk, bY, fl, cI i
	var bb, w, fm, fn, cJ, fo, cK, bc, bd, x, be, fp, ab, cL, cM, fq i
	var ac, cN, bf, fr, bZ, bg, fs, b0, ft, b1, b2, bh, fu, bi, fv, b3 i
	var fw, fx, cO, cP, fy, fz, fA, cQ, cR, fB, ad, fC, fD, fE, fF, fG i
	var fH, fI, fJ, fK, cS, fL, ae, fM, fN, fO, fP, fQ, fR, fS, fT, fU i
	var cT, fV, cU, cV, fW, fX, cW, fY, fZ, f0, f1, f2, f3, f4, cX, cY i
	var f5, f6, f7, f8, f9, ga, gb, D, gc, gd, ge, gf, gg, gh, gi, gj i
	var gk, gl, gm, gn, gp, gq, gr, y, gs, gt, gu, gv, gw, gx, gy, gz i
	var gA, gB, gC, gD, cZ, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO i
	var gP i
	var af, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = c5, c9, dI, dO, fC, fE, fG, fI, fM, fO, fQ, fS, gh, gq
	c0 = m.G0
	c = c0 - 112
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c1 = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 4)))
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = af
	c2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 6326, 1))) = b(c2)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = af
	gQ = *J(p.Add(a, v(u(ag))+v(k[40])))
	gR = *J(p.Add(a, v(u(ag))+v(k[41])))
	*J(p.Add(a, v(u(c))+56)) = gQ*1000000 + gR
	bj = c + 64
	c3 = *I(p.Add(a, v(u(ag))+v(k[32])))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 4)))
	c5 = Fn7951(m, bj, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto d
	}
	bk = c + 76
	c7 = *I(p.Add(a, v(u(ag))+v(k[32])))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 20, 4)))
	c9 = Fn7951(m, bk, c8)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto d
	}
	do = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(do)
	dp = *I(p.Add(a, v(u(l0))+4))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 4)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 28, 4)))
	bl = dr & 131072
	if bl == 0 {
		goto c
	}
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 276, 1))))
	if ds != 0 {
		goto c
	}
	dt = i(*B(p.Add(a, base.MemoryEA(m, 0, 14770599, 1))))
	if dt != 0 {
		goto ag
	}
	*I(p.Add(a, v(u(c))+16)) = l1
	Fn52178(m, 4097, 0, c+16)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	cZ = 1
ah:
	gE = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < gE {
		goto ai
	}
	gF = *I(p.Add(a, v(u(c))+76))
	gG = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, gF, gG&2147483647)
	a = m.M
ai:
	gH = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < gH {
		goto aj
	}
	gI = *I(p.Add(a, v(u(c))+64))
	gJ = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, gI, gJ&2147483647)
	a = m.M
aj:
	gK = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < gK {
		goto ak
	}
	gL = *I(p.Add(a, v(u(c))+44))
	gM = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, gL, gM&2147483647)
	a = m.M
ak:
	gN = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < gN {
		goto al
	}
	gO = *I(p.Add(a, v(u(c))+32))
	gP = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, gO, gP&2147483647)
	a = m.M
al:
	m.G0 = c + 112
	return cZ
d:
	db = i(m.ExcTag)
	gS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 87, 1))))
	if -1 < dc {
		goto am
	}
	dd = *I(p.Add(a, v(u(c))+76))
	de = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, dd, de&2147483647)
	a = m.M
am:
	df = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < df {
		goto an
	}
	dg = *I(p.Add(a, v(u(c))+64))
	dh = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, dg, dh&2147483647)
	a = m.M
an:
	di = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < di {
		goto ao
	}
	dj = *I(p.Add(a, v(u(c))+44))
	dk = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
ao:
	dl = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < dl {
		goto ap
	}
	dm = *I(p.Add(a, v(u(c))+32))
	dn = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, dm, dn&2147483647)
	a = m.M
ap:
	{
		m.ExcTag = u(db)
		m.ExcVals[0] = v(gS)
		m.ExcPending = 1
	}
aq:
	return 0
ar:
	cZ = 0
	goto ah
a:
	gr = i(m.ExcTag)
	gZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = c + 32
	gs = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 55, 1))))
	if -1 < gs {
		goto as
	}
	gt = *I(p.Add(a, v(u(y))+44))
	gu = *I(p.Add(a, v(u(y))+52))
	Fn9018(m, gt, gu&2147483647)
	a = m.M
as:
	gv = i(*S(p.Add(a, v(u(y))+43)))
	if -1 < gv {
		goto at
	}
	gw = *I(p.Add(a, v(u(y))+32))
	gx = *I(p.Add(a, v(u(y))+40))
	Fn9018(m, gw, gx&2147483647)
	a = m.M
at:
	gy = i(*S(p.Add(a, v(u(y))+23)))
	if -1 < gy {
		goto au
	}
	gz = *I(p.Add(a, v(u(y))+12))
	gA = *I(p.Add(a, v(u(y))+20))
	Fn9018(m, gz, gA&2147483647)
	a = m.M
au:
	gB = i(*S(p.Add(a, v(u(y))+11)))
	if -1 < gB {
		goto av
	}
	gC = *I(p.Add(a, u(y)))
	gD = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, gC, gD&2147483647)
	a = m.M
av:
	{
		m.ExcTag = u(gr)
		m.ExcVals[0] = v(gZ)
		m.ExcPending = 1
	}
	goto aq
c:
	b9 = Fn9646(m, c+100, l1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bp = c + 44
	dC = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < dC {
		goto aw
	}
	dD = *I(p.Add(a, v(u(c))+32))
	dE = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, dD, dE&2147483647)
	a = m.M
aw:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(b9+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = dF
	gT = *J(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = gT
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 4)))
	dI = Fn7951(m, bp, dH)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 1))))
	*B(p.Add(a, v(u(c))+88)) = b(dL)
	ak = d + 304
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if dM&15 != 0 {
		goto ax
	}
	ca = 0
	dN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ak, i(4), 4))), base.Ui32(ca), base.Ui32(i(10))))
	if dN == ca {
		goto ay
	}
ax:
	dO = Fn9547(m, ak, 0)
	a = m.M
ay:
	E = Fn9646(m, c+100, l1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	z = Fn22312(m, d, E)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto az
	}
	dV = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < dV {
		goto aA
	}
	dW = *I(p.Add(a, u(E)))
	dX = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, dW, dX&2147483647)
	a = m.M
aA:
	if z == 0 {
		goto aB
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	am = *I(p.Add(a, u(z)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	an = base.I32_popcnt(e)
	if 1 < u(an) {
		goto aC
	}
	H = (e + -1) & al
e:
	cb = *I(p.Add(a, u(d)))
	cc = cb + H<<2
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	K = dZ
aD:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if cd != z {
		K = cd
		goto aD
	}
	if K == d+12 {
		goto aE
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if 1 < u(an) {
		goto aF
	}
	bq = ao & (e + -1)
f:
	if bq == H {
		bs = am
		goto aG
	}
aE:
	if am == 0 {
		goto aH
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if 1 < u(an) {
		goto aI
	}
	br = ap & (e + -1)
g:
	if br == H {
		bt = am
		goto h
	}
aH:
	*I(p.Add(a, u(cc))) = 0
	d2 = *I(p.Add(a, u(z)))
	bs = d2
aG:
	if bs != 0 {
		bt = bs
		goto h
	}
	bu = 0
i:
	*I(p.Add(a, u(K))) = bu
	*I(p.Add(a, u(z))) = 0
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(d))+20)) = d5 + -1
	Fn9758(m, z+8)
	a = m.M
	Fn9058(m, z)
	a = m.M
aB:
	F = Fn9646(m, c+100, l1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	L = d + 28
	A = Fn22312(m, L, F)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto aJ
	}
	ec = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < ec {
		goto aK
	}
	ed = *I(p.Add(a, u(F)))
	ee = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, ed, ee&2147483647)
	a = m.M
aK:
	if A == 0 {
		goto aL
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	at = *I(p.Add(a, u(A)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	au = base.I32_popcnt(f)
	if 1 < u(au) {
		goto aM
	}
	N = (f + -1) & as
j:
	ce = *I(p.Add(a, u(L)))
	cf = ce + N<<2
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	O = eg
aN:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if cg != A {
		O = cg
		goto aN
	}
	if O == d+40 {
		goto aO
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if 1 < u(au) {
		goto aP
	}
	bv = av & (f + -1)
k:
	if bv == N {
		bx = at
		goto aQ
	}
aO:
	if at == 0 {
		goto aR
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if 1 < u(au) {
		goto aS
	}
	bw = aw & (f + -1)
l:
	if bw == N {
		by = at
		goto m
	}
aR:
	*I(p.Add(a, u(cf))) = 0
	ej = *I(p.Add(a, u(A)))
	bx = ej
aQ:
	if bx != 0 {
		by = bx
		goto m
	}
	bz = 0
n:
	*I(p.Add(a, u(O))) = bz
	*I(p.Add(a, u(A))) = 0
	em = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	*I(p.Add(a, v(u(L))+20)) = em + -1
	Fn9758(m, A+8)
	a = m.M
	Fn9058(m, A)
	a = m.M
aL:
	G = Fn9646(m, c+100, l1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ah = d + 56
	C = Fn22312(m, ah, G)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto aT
	}
	et = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < et {
		goto aU
	}
	eu = *I(p.Add(a, u(G)))
	ev = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, eu, ev&2147483647)
	a = m.M
aU:
	if C == 0 {
		goto aV
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aA = *I(p.Add(a, u(C)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	aB = base.I32_popcnt(g)
	if 1 < u(aB) {
		goto aW
	}
	P = (g + -1) & az
o:
	ch = *I(p.Add(a, u(ah)))
	ci = ch + P<<2
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	Q = ex
aX:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if cj != C {
		Q = cj
		goto aX
	}
	if Q == d+68 {
		goto aY
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if 1 < u(aB) {
		goto aZ
	}
	bA = aC & (g + -1)
p:
	if bA == P {
		bC = aA
		goto a0
	}
aY:
	if aA == 0 {
		goto a1
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if 1 < u(aB) {
		goto a2
	}
	bB = aD & (g + -1)
q:
	if bB == P {
		bD = aA
		goto r
	}
a1:
	*I(p.Add(a, u(ci))) = 0
	eA = *I(p.Add(a, u(C)))
	bC = eA
a0:
	if bC != 0 {
		bD = bC
		goto r
	}
	bE = 0
s:
	*I(p.Add(a, u(Q))) = bE
	*I(p.Add(a, u(C))) = 0
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	*I(p.Add(a, v(u(ah))+20)) = eD + -1
	Fn9758(m, C+8)
	a = m.M
	Fn9058(m, C)
	a = m.M
aV:
	ai = d + 84
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	if ck == 0 {
		goto t
	}
	h = ck
a3:
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	eF = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 19, 1))))
	if eF < 0 {
		goto a4
	}
	cl = h + 8
a5:
	eG = Fn9471(m, cl, l1)
	a = m.M
	if eG == 0 {
		goto a6
	}
	cm = *I(p.Add(a, u(h)))
	if cm != 0 {
		h = cm
		goto a3
	}
t:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4)))
	if cq == 0 {
		goto u
	}
	aN = d + 112
	n = cq
a7:
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	eQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 19, 1))))
	if eQ < 0 {
		goto a8
	}
	cr = n + 8
a9:
	eR = Fn9471(m, cr, l1)
	a = m.M
	if eR == 0 {
		goto ba
	}
	cs = *I(p.Add(a, u(n)))
	if cs != 0 {
		n = cs
		goto a7
	}
u:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 4)))
	if cw == 0 {
		goto v
	}
	aV = d + 140
	q = cw
bb:
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	e1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 19, 1))))
	if e1 < 0 {
		goto bc
	}
	cx = q + 8
bd:
	e2 = Fn9471(m, cx, l1)
	a = m.M
	if e2 == 0 {
		goto be
	}
	cy = *I(p.Add(a, u(q)))
	if cy != 0 {
		q = cy
		goto bb
	}
v:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 180, 4)))
	if cC == 0 {
		goto w
	}
	a3 = d + 168
	s = cC
bf:
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	fc = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 19, 1))))
	if fc < 0 {
		goto bg
	}
	cD = s + 8
bh:
	fd = Fn9471(m, cD, l1)
	a = m.M
	if fd == 0 {
		goto bi
	}
	cE = *I(p.Add(a, u(s)))
	if cE != 0 {
		s = cE
		goto bf
	}
w:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 4)))
	if cI == 0 {
		goto x
	}
	bb = d + 196
	w = cI
bj:
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	fn = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 19, 1))))
	if fn < 0 {
		goto bk
	}
	cJ = w + 8
bl:
	fo = Fn9471(m, cJ, l1)
	a = m.M
	if fo == 0 {
		goto bm
	}
	cK = *I(p.Add(a, u(w)))
	if cK != 0 {
		w = cK
		goto bj
	}
x:
	fx = *I(p.Add(a, v(u(l0))+4))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(fx)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 32, 4)))
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(fy)), 0, 4)))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(fz)), 8, 4)))
	cQ = *I(p.Add(a, v(u(cO))+28))
	if base.B2i32(fA != 4)|base.B2i32(cQ&1024 == 0) != 1 {
		goto bn
	}
	if cQ&65536 == 0 {
		goto bo
	}
bn:
	if cP != 1 {
		goto bp
	}
	cR = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = cR
	Fn22278(m, c+100, L, cR, c+96)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	fC = Fn9696(m, ad+24, c+32)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = Fn9696(m, ad+36, bp)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	gX = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 8))) = gX
	fG = Fn9696(m, ad+56, bj)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = Fn9696(m, ad+68, bk)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = i(*B(p.Add(a, v(u(c))+88)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 80, 1))) = b(fK)
b:
	f6 = *I(p.Add(a, v(u(l0))+20))
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(f6)), 0, 4)))
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(f7)), 8, 4)))
	if f8 == 4 {
		goto bq
	}
	f9 = *I(p.Add(a, u(l0)))
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(f9)), 0, 4)))
	gb = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(gb)), 0, 4)))
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(gc)), 52, 4)))
	m.T0[gd].(func(*base.Module, i, i))(m, D, 10)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = *I(p.Add(a, u(D)))
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(gf)), 56, 4)))
	gh = m.T0[gg].(func(*base.Module, i, i) i)(m, D, 9359917)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *I(p.Add(a, u(D)))
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(gj)), 80, 4)))
	m.T0[gk].(func(*base.Module, i, i))(m, D, ga)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = *I(p.Add(a, u(D)))
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(gm)), 84, 4)))
	m.T0[gn].(func(*base.Module, i))(m, D)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
bq:
	gq = Fn9550(m, ak)
	a = m.M
	goto ar
ag:
	dv = *I(p.Add(a, u(l0)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 1756, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 52, 4)))
	bm = 4098
	bn = 0
	aj = -40
br:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(k[19]))), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(k[20]))), 0, 4)))
	if bm < bo {
		goto y
	}
	if b5+bo <= bm {
		goto y
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 4, 4)))
	b6 = 2
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy+(bm-bo)<<(uint(b6)%32)+bn<<(uint(b6)%32))), 0, 4)))
	b8 = dz
bs:
	*I(p.Add(a, u(c))) = l1
	Fn25222(m, b4, 1, 4098, b8, c)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto c
bt:
	b8 = 433701
	goto bs
y:
	b7 = aj + 4
	if b7 != 0 {
		bn = b5 + bn
		aj = b7
		goto br
	}
	goto bt
az:
	dR = i(m.ExcTag)
	gU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dS = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < dS {
		goto bu
	}
	dT = *I(p.Add(a, u(E)))
	dU = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, dT, dU&2147483647)
	a = m.M
bu:
	{
		m.ExcTag = u(dR)
		m.ExcVals[0] = v(gU)
		m.ExcPending = 1
	}
	goto a
aC:
	if u(al) < u(e) {
		H = al
		goto e
	}
	dY = base.I32_rem_u_s(al, e)
	H = dY
	goto e
h:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 4)))
	if 1 < u(an) {
		goto bv
	}
	ar = aq & (e + -1)
z:
	if ar == H {
		bu = bt
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cb+ar<<2)), 0, 4))) = K
	d4 = *I(p.Add(a, u(z)))
	bu = d4
	goto i
aF:
	if u(ao) < u(e) {
		bq = ao
		goto f
	}
	d0 = base.I32_rem_u_s(ao, e)
	bq = d0
	goto f
aI:
	if u(ap) < u(e) {
		br = ap
		goto g
	}
	d1 = base.I32_rem_u_s(ap, e)
	br = d1
	goto g
bv:
	if u(aq) < u(e) {
		ar = aq
		goto z
	}
	d3 = base.I32_rem_u_s(aq, e)
	ar = d3
	goto z
aJ:
	d8 = i(m.ExcTag)
	gV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < d9 {
		goto bw
	}
	ea = *I(p.Add(a, u(F)))
	eb = *I(p.Add(a, v(u(F))+8))
	Fn9018(m, ea, eb&2147483647)
	a = m.M
bw:
	{
		m.ExcTag = u(d8)
		m.ExcVals[0] = v(gV)
		m.ExcPending = 1
	}
	goto a
aM:
	if u(as) < u(f) {
		N = as
		goto j
	}
	ef = base.I32_rem_u_s(as, f)
	N = ef
	goto j
m:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	if 1 < u(au) {
		goto bx
	}
	ay = ax & (f + -1)
A:
	if ay == N {
		bz = by
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ce+ay<<2)), 0, 4))) = O
	el = *I(p.Add(a, u(A)))
	bz = el
	goto n
aP:
	if u(av) < u(f) {
		bv = av
		goto k
	}
	eh = base.I32_rem_u_s(av, f)
	bv = eh
	goto k
aS:
	if u(aw) < u(f) {
		bw = aw
		goto l
	}
	ei = base.I32_rem_u_s(aw, f)
	bw = ei
	goto l
bx:
	if u(ax) < u(f) {
		ay = ax
		goto A
	}
	ek = base.I32_rem_u_s(ax, f)
	ay = ek
	goto A
aT:
	ep = i(m.ExcTag)
	gW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eq = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < eq {
		goto by
	}
	er = *I(p.Add(a, u(G)))
	es = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, er, es&2147483647)
	a = m.M
by:
	{
		m.ExcTag = u(ep)
		m.ExcVals[0] = v(gW)
		m.ExcPending = 1
	}
	goto a
aW:
	if u(az) < u(g) {
		P = az
		goto o
	}
	ew = base.I32_rem_u_s(az, g)
	P = ew
	goto o
r:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	if 1 < u(aB) {
		goto bz
	}
	aF = aE & (g + -1)
B:
	if aF == P {
		bE = bD
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ch+aF<<2)), 0, 4))) = Q
	eC = *I(p.Add(a, u(C)))
	bE = eC
	goto s
aZ:
	if u(aC) < u(g) {
		bA = aC
		goto p
	}
	ey = base.I32_rem_u_s(aC, g)
	bA = ey
	goto p
a2:
	if u(aD) < u(g) {
		bB = aD
		goto q
	}
	ez = base.I32_rem_u_s(aD, g)
	bB = ez
	goto q
bz:
	if u(aE) < u(g) {
		aF = aE
		goto B
	}
	eB = base.I32_rem_u_s(aE, g)
	aF = eB
	goto B
a6:
	aG = *I(p.Add(a, v(u(h))+4))
	aH = *I(p.Add(a, u(h)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	aI = base.I32_popcnt(l)
	if 1 < u(aI) {
		goto bA
	}
	R = (l + -1) & aG
C:
	cn = *I(p.Add(a, u(ai)))
	co = cn + R<<2
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	T = eI
bB:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if cp != h {
		T = cp
		goto bB
	}
	if T == d+96 {
		goto bC
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if 1 < u(aI) {
		goto bD
	}
	bF = aJ & (l + -1)
D:
	if bF == R {
		bH = aH
		goto bE
	}
bC:
	if aH == 0 {
		goto bF
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if 1 < u(aI) {
		goto bG
	}
	bG = aK & (l + -1)
E:
	if bG == R {
		bI = aH
		goto F
	}
bF:
	*I(p.Add(a, u(co))) = 0
	eL = *I(p.Add(a, u(h)))
	bH = eL
bE:
	if bH != 0 {
		bI = bH
		goto F
	}
	bJ = 0
G:
	*I(p.Add(a, u(T))) = bJ
	*I(p.Add(a, u(h))) = 0
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	*I(p.Add(a, v(u(ai))+20)) = eO + -1
	Fn9757(m, h+8)
	a = m.M
	Fn9058(m, h)
	a = m.M
	goto t
a4:
	cl = eE
	goto a5
bA:
	if u(aG) < u(l) {
		R = aG
		goto C
	}
	eH = base.I32_rem_u_s(aG, l)
	R = eH
	goto C
F:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 4, 4)))
	if 1 < u(aI) {
		goto bH
	}
	aM = aL & (l + -1)
H:
	if aM == R {
		bJ = bI
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cn+aM<<2)), 0, 4))) = T
	eN = *I(p.Add(a, u(h)))
	bJ = eN
	goto G
bD:
	if u(aJ) < u(l) {
		bF = aJ
		goto D
	}
	eJ = base.I32_rem_u_s(aJ, l)
	bF = eJ
	goto D
bG:
	if u(aK) < u(l) {
		bG = aK
		goto E
	}
	eK = base.I32_rem_u_s(aK, l)
	bG = eK
	goto E
bH:
	if u(aL) < u(l) {
		aM = aL
		goto H
	}
	eM = base.I32_rem_u_s(aL, l)
	aM = eM
	goto H
ba:
	aO = *I(p.Add(a, v(u(n))+4))
	aP = *I(p.Add(a, u(n)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	aQ = base.I32_popcnt(o)
	if 1 < u(aQ) {
		goto bI
	}
	V = (o + -1) & aO
I:
	ct = *I(p.Add(a, u(aN)))
	cu = ct + V<<2
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	W = eT
bJ:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if cv != n {
		W = cv
		goto bJ
	}
	if W == d+124 {
		goto bK
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if 1 < u(aQ) {
		goto bL
	}
	bK = aR & (o + -1)
J:
	if bK == V {
		bM = aP
		goto bM
	}
bK:
	if aP == 0 {
		goto bN
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	if 1 < u(aQ) {
		goto bO
	}
	bL = aS & (o + -1)
K:
	if bL == V {
		bN = aP
		goto L
	}
bN:
	*I(p.Add(a, u(cu))) = 0
	eW = *I(p.Add(a, u(n)))
	bM = eW
bM:
	if bM != 0 {
		bN = bM
		goto L
	}
	bO = 0
M:
	*I(p.Add(a, u(W))) = bO
	*I(p.Add(a, u(n))) = 0
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	*I(p.Add(a, v(u(aN))+20)) = eZ + -1
	Fn9757(m, n+8)
	a = m.M
	Fn9058(m, n)
	a = m.M
	goto u
a8:
	cr = eP
	goto a9
bI:
	if u(aO) < u(o) {
		V = aO
		goto I
	}
	eS = base.I32_rem_u_s(aO, o)
	V = eS
	goto I
L:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 4)))
	if 1 < u(aQ) {
		goto bP
	}
	aU = aT & (o + -1)
N:
	if aU == V {
		bO = bN
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ct+aU<<2)), 0, 4))) = W
	eY = *I(p.Add(a, u(n)))
	bO = eY
	goto M
bL:
	if u(aR) < u(o) {
		bK = aR
		goto J
	}
	eU = base.I32_rem_u_s(aR, o)
	bK = eU
	goto J
bO:
	if u(aS) < u(o) {
		bL = aS
		goto K
	}
	eV = base.I32_rem_u_s(aS, o)
	bL = eV
	goto K
bP:
	if u(aT) < u(o) {
		aU = aT
		goto N
	}
	eX = base.I32_rem_u_s(aT, o)
	aU = eX
	goto N
be:
	aW = *I(p.Add(a, v(u(q))+4))
	aX = *I(p.Add(a, u(q)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	aY = base.I32_popcnt(r)
	if 1 < u(aY) {
		goto bQ
	}
	X = (r + -1) & aW
O:
	cz = *I(p.Add(a, u(aV)))
	cA = cz + X<<2
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	Y = e4
bR:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if cB != q {
		Y = cB
		goto bR
	}
	if Y == d+152 {
		goto bS
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if 1 < u(aY) {
		goto bT
	}
	bP = aZ & (r + -1)
P:
	if bP == X {
		bR = aX
		goto bU
	}
bS:
	if aX == 0 {
		goto bV
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	if 1 < u(aY) {
		goto bW
	}
	bQ = a0 & (r + -1)
Q:
	if bQ == X {
		bS = aX
		goto R
	}
bV:
	*I(p.Add(a, u(cA))) = 0
	e7 = *I(p.Add(a, u(q)))
	bR = e7
bU:
	if bR != 0 {
		bS = bR
		goto R
	}
	bT = 0
S:
	*I(p.Add(a, u(Y))) = bT
	*I(p.Add(a, u(q))) = 0
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	*I(p.Add(a, v(u(aV))+20)) = fa + -1
	Fn9757(m, q+8)
	a = m.M
	Fn9058(m, q)
	a = m.M
	goto v
bc:
	cx = e0
	goto bd
bQ:
	if u(aW) < u(r) {
		X = aW
		goto O
	}
	e3 = base.I32_rem_u_s(aW, r)
	X = e3
	goto O
R:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 4)))
	if 1 < u(aY) {
		goto bX
	}
	a2 = a1 & (r + -1)
T:
	if a2 == X {
		bT = bS
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cz+a2<<2)), 0, 4))) = Y
	e9 = *I(p.Add(a, u(q)))
	bT = e9
	goto S
bT:
	if u(aZ) < u(r) {
		bP = aZ
		goto P
	}
	e5 = base.I32_rem_u_s(aZ, r)
	bP = e5
	goto P
bW:
	if u(a0) < u(r) {
		bQ = a0
		goto Q
	}
	e6 = base.I32_rem_u_s(a0, r)
	bQ = e6
	goto Q
bX:
	if u(a1) < u(r) {
		a2 = a1
		goto T
	}
	e8 = base.I32_rem_u_s(a1, r)
	a2 = e8
	goto T
bi:
	a4 = *I(p.Add(a, v(u(s))+4))
	a5 = *I(p.Add(a, u(s)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	a6 = base.I32_popcnt(t)
	if 1 < u(a6) {
		goto bY
	}
	Z = (t + -1) & a4
U:
	cF = *I(p.Add(a, u(a3)))
	cG = cF + Z<<2
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4)))
	aa = ff
bZ:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if cH != s {
		aa = cH
		goto bZ
	}
	if aa == d+180 {
		goto b0
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if 1 < u(a6) {
		goto b1
	}
	bU = a7 & (t + -1)
V:
	if bU == Z {
		bW = a5
		goto b2
	}
b0:
	if a5 == 0 {
		goto b3
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	if 1 < u(a6) {
		goto b4
	}
	bV = a8 & (t + -1)
W:
	if bV == Z {
		bX = a5
		goto X
	}
b3:
	*I(p.Add(a, u(cG))) = 0
	fi = *I(p.Add(a, u(s)))
	bW = fi
b2:
	if bW != 0 {
		bX = bW
		goto X
	}
	bY = 0
Y:
	*I(p.Add(a, u(aa))) = bY
	*I(p.Add(a, u(s))) = 0
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 20, 4)))
	*I(p.Add(a, v(u(a3))+20)) = fl + -1
	Fn9757(m, s+8)
	a = m.M
	Fn9058(m, s)
	a = m.M
	goto w
bg:
	cD = fb
	goto bh
bY:
	if u(a4) < u(t) {
		Z = a4
		goto U
	}
	fe = base.I32_rem_u_s(a4, t)
	Z = fe
	goto U
X:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 4, 4)))
	if 1 < u(a6) {
		goto b5
	}
	ba = a9 & (t + -1)
Z:
	if ba == Z {
		bY = bX
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cF+ba<<2)), 0, 4))) = aa
	fk = *I(p.Add(a, u(s)))
	bY = fk
	goto Y
b1:
	if u(a7) < u(t) {
		bU = a7
		goto V
	}
	fg = base.I32_rem_u_s(a7, t)
	bU = fg
	goto V
b4:
	if u(a8) < u(t) {
		bV = a8
		goto W
	}
	fh = base.I32_rem_u_s(a8, t)
	bV = fh
	goto W
b5:
	if u(a9) < u(t) {
		ba = a9
		goto Z
	}
	fj = base.I32_rem_u_s(a9, t)
	ba = fj
	goto Z
bm:
	bc = *I(p.Add(a, v(u(w))+4))
	bd = *I(p.Add(a, u(w)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	be = base.I32_popcnt(x)
	if 1 < u(be) {
		goto b6
	}
	ab = (x + -1) & bc
aa:
	cL = *I(p.Add(a, u(bb)))
	cM = cL + ab<<2
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	ac = fq
b7:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if cN != w {
		ac = cN
		goto b7
	}
	if ac == d+208 {
		goto b8
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if 1 < u(be) {
		goto b9
	}
	bZ = bf & (x + -1)
ab:
	if bZ == ab {
		b1 = bd
		goto ca
	}
b8:
	if bd == 0 {
		goto cb
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	if 1 < u(be) {
		goto cc
	}
	b0 = bg & (x + -1)
ac:
	if b0 == ab {
		b2 = bd
		goto ad
	}
cb:
	*I(p.Add(a, u(cM))) = 0
	ft = *I(p.Add(a, u(w)))
	b1 = ft
ca:
	if b1 != 0 {
		b2 = b1
		goto ad
	}
	b3 = 0
ae:
	*I(p.Add(a, u(ac))) = b3
	*I(p.Add(a, u(w))) = 0
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 20, 4)))
	*I(p.Add(a, v(u(bb))+20)) = fw + -1
	Fn9757(m, w+8)
	a = m.M
	Fn9058(m, w)
	a = m.M
	goto x
bk:
	cJ = fm
	goto bl
b6:
	if u(bc) < u(x) {
		ab = bc
		goto aa
	}
	fp = base.I32_rem_u_s(bc, x)
	ab = fp
	goto aa
ad:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 4, 4)))
	if 1 < u(be) {
		goto cd
	}
	bi = bh & (x + -1)
af:
	if bi == ab {
		b3 = b2
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cL+bi<<2)), 0, 4))) = ac
	fv = *I(p.Add(a, u(w)))
	b3 = fv
	goto ae
b9:
	if u(bf) < u(x) {
		bZ = bf
		goto ab
	}
	fr = base.I32_rem_u_s(bf, x)
	bZ = fr
	goto ab
cc:
	if u(bg) < u(x) {
		b0 = bg
		goto ac
	}
	fs = base.I32_rem_u_s(bg, x)
	b0 = fs
	goto ac
cd:
	if u(bh) < u(x) {
		bi = bh
		goto af
	}
	fu = base.I32_rem_u_s(bh, x)
	bi = fu
	goto af
bo:
	if cP != 1 {
		goto ce
	}
	cT = c + 32
	Fn22275(m, c+100, ai, cT, cT)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto b
bp:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = c + 32
	if bl != 0 {
		goto cf
	}
	cS = 56
cg:
	Fn22278(m, c+100, d+cS, c+32, c+96)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	fM = Fn9696(m, ae+24, c+32)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	fO = Fn9696(m, ae+36, bp)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	gY = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 8))) = gY
	fQ = Fn9696(m, ae+56, bj)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = Fn9696(m, ae+68, bk)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	fU = i(*B(p.Add(a, v(u(c))+88)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 80, 1))) = b(fU)
	goto b
cf:
	cS = 0
	goto cg
ce:
	if bl != 0 {
		goto ch
	}
	cU = 140
ci:
	cV = c + 32
	Fn22275(m, c+100, d+cU, cV, cV)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *I(p.Add(a, v(u(l0))+4))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 4)))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(fY)), 12, 4)))
	f0 = m.T0[fZ].(func(*base.Module, i) i)(m, cW)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 == 0 {
		goto b
	}
	f2 = *I(p.Add(a, v(u(l0))+4))
	f3 = *I(p.Add(a, base.MemoryEA(m, v(u(f2)), 0, 4)))
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(f3)), 28, 4)))
	if f4&131072 != 0 {
		goto cj
	}
	cX = 196
ck:
	cY = c + 32
	Fn22275(m, c+100, d+cX, cY, cY)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto b
ch:
	cU = 112
	goto ci
cj:
	cX = 168
	goto ck
}
func Fn25162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, bM, c, bN, e, bO, bP, az, bQ, aA, bR, aB, aC, bS, bT, bU i
	var bV, bW, bX, Q, bY, bZ, b0, b1, R, T, b2, b3, aD, A, C, b4 i
	var D, n, b5, aE, aF, b6, b7, b8, b9, ca, aG, cb, cc, cd, ce, cf i
	var E, o, cg, ch, aH, ci, cj, ck, cl, cm, aI, cn, co, cp, F, cq i
	var aJ, aK, G, cr, aL, U, aM, cs, V, W, X, Y, aN, aO, aP, aQ i
	var aR, Z, aS, aa, ct, cu, cv, cw, cx, aT, K, cy, cz, cA, cB, L i
	var cC, cD, aU, cE, cF, aV, cG, ab, cH, aW, cI, cJ, cK, aX, cL, ac i
	var cM, aY, cN, aZ, a0, a1, ad, q, a2, cO, cP, cQ, a3, a4, cR, cS i
	var cT, ae, a5, a6, cU, a7, cV, cW, cX, a8, a9, cY, cZ, c0, c1, c2 i
	var c3, c4, c5, c6, af, ba, bb, c7, ag, c8, c9, da, N, db, dc, dd i
	var ah, de, bc, df, bd, dg, dh, di, be, bf, dj, dk, dl, bg, dm, bh i
	var bi, bj, ai, bk, aj, ak, al, dn, r, do, dp, f, bl, dq, dr, ds i
	var dt, du, dv, am, s, dw, bm, bn, dx, dy, dz, dA, bo, O, dB, an i
	var ao, t, ap, aq, dC, w, dD, dE, g, bp, dF, dG, dH, dI, dJ, dK i
	var ar, x, dL, bq, br, dM, dN, dO, dP, bs, dQ, bt, dR, bu, dS, dT i
	var dU, bv, as, bw, at, bx, by, dV, au, av, bz, dW, bA, bB, bC, dX i
	var dY, dZ, d0, d1, d2, bD, d3, y, z, aw, d4, d5, d6, d7, P, d8 i
	var bE, d9, bF, ea, bG, eb, ec, ed, ee, bH, ef, ax, eg, eh, ei, d i
	var ej, ek, el, em, en, eo, ep, bI, eq, bJ, er, bK, es, bL, l i
	var et j
	_, _, _, _, _, _ = dt, dz, dA, dI, dO, dP
	ay = 0
	bM = m.G0
	c = bM - 272
	m.G0 = c
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 3, 1))))
	bO = Fn16390(m, l0, 60000, ay)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		l = -1
		goto c
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	if az == bQ {
		aB = ay
		goto w
	}
	aA = Fn25162(m, l0, l1, l2, az)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if aA == -1 {
		l = -1
		goto c
	}
	aB = aA
w:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = l3
	*I(p.Add(a, v(u(l1))+104)) = aC + 4
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	bT = *I(p.Add(a, v(u(l1))+88))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT+e)), 0, 1))))
	*I(p.Add(a, v(u(l1))+108)) = bS + bU
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	bW = *I(p.Add(a, v(u(l1))+92))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW+e)), 0, 1))))
	*I(p.Add(a, v(u(l1))+112)) = bV + bX
	if bN&1 == 0 {
		goto x
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	if Q == 0 {
		goto k
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	b0 = Fn25162(m, l0, l1, bY, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = b0
b:
	ej = *I(p.Add(a, v(u(l1))+104))
	*I(p.Add(a, v(u(l1))+104)) = ej + -4
	ek = *I(p.Add(a, v(u(l1))+108))
	el = *I(p.Add(a, v(u(l1))+88))
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(el+e)), 0, 1))))
	*I(p.Add(a, v(u(l1))+108)) = ek - em
	en = *I(p.Add(a, v(u(l1))+112))
	eo = *I(p.Add(a, v(u(l1))+92))
	ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(eo+e)), 0, 1))))
	*I(p.Add(a, v(u(l1))+112)) = en - ep
	bI = -1
	if d == bI {
		l = bI
		goto c
	}
	eq = 0
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	er = *I(p.Add(a, k[42]))
	if bJ == er {
		bL = eq
		goto y
	}
	bK = Fn25162(m, l0, l1, l2, bJ)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if bK == -1 {
		l = -1
		goto c
	}
	bL = bK
y:
	l = base.B2i32(aB|bL|d != 0)
c:
	m.G0 = c + 272
	return l
a:
	return 0
k:
	d = -1
	goto b
x:
	R = 0
	if l2 != 2 {
		goto l
	}
	T = *I(p.Add(a, v(u(l1))+56))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 172, 4)))
	if b2 == 0 {
		goto m
	}
	b3 = *I(p.Add(a, v(u(l1))+80))
	aD = i(*B(p.Add(a, v(u(l3))+3)))
	if b3 < aD {
		goto m
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7856, 4)))
	C = *I(p.Add(a, v(u(l1))+v(k[43])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4))) = C
	*I(p.Add(a, v(u(c))+264)) = A
	b4 = *I(p.Add(a, v(u(l1))+68))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(b4+aD*20)), 4, 2))))
	n = c + 268
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7860, 4)))
	aE = i(*S(p.Add(a, u(l3))))
	if aE < 0 {
		goto z
	}
	if b5&5 != 0 {
		goto n
	}
	if aE&1 != 0 {
		goto n
	}
z:
	aF = *I(p.Add(a, v(u(l3))+12))
	b6 = *I(p.Add(a, v(u(l3))+8))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 12, 4)))
	if b7 == 0 {
		goto o
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if b8 == 0 {
		goto o
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ca = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 1))) = b(ca)
	aG = D + -1
	if aG == 0 {
		goto h
	}
	cb = *I(p.Add(a, u(n)))
	base.MemoryFill(m, cb+1, i(0), aG)
h:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = cd + D
n:
	ce = *I(p.Add(a, v(u(l1))+68))
	cf = i(*B(p.Add(a, v(u(l3))+3)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(ce+cf*20)), 4, 2))))
	o = c + 264
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7864, 4)))
	if cg&10 != 0 {
		goto p
	}
	ch = i(*B(p.Add(a, v(u(l3))+1)))
	if ch&2 != 0 {
		goto p
	}
	aH = *I(p.Add(a, v(u(l3))+16))
	ci = *I(p.Add(a, v(u(l3))+8))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 12, 4)))
	if cj == 0 {
		goto q
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if ck == 0 {
		goto q
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 1))) = b(cm)
	aI = E + -1
	if aI == 0 {
		goto i
	}
	cn = *I(p.Add(a, u(o)))
	base.MemoryFill(m, cn+1, i(0), aI)
i:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = cp + E
p:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	if F == 0 {
		goto f
	}
	cq = i(*B(p.Add(a, v(u(l3))+3)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 3, 1))))
	if cq+1 != aK {
		goto f
	}
	G = *I(p.Add(a, v(u(l1))+80))
	if G < aK {
		goto f
	}
	cr = *I(p.Add(a, u(F)))
	if cr != 2 {
		goto f
	}
	aL = *I(p.Add(a, v(u(c))+268))
	U = aL - C
	aM = *I(p.Add(a, v(u(c))+264))
	if U == aM-A {
		goto A
	}
	cs = i(*B(p.Add(a, u(l3))))
	bi = cs
B:
	bj = bi & 255
	*I(p.Add(a, u(c))) = bj
	ai = i(*B(p.Add(a, v(u(l3))+1)))
	*I(p.Add(a, v(u(c))+260)) = ai
	if bj != 0 {
		O = ai
		goto r
	}
	bk = ai
C:
	aj = *I(p.Add(a, v(u(l1))+68))
	ak = c + 268
	al = 1
	dn = m.G0
	r = dn - 16
	m.G0 = r
	do = *I(p.Add(a, k[42]))
	dp = *I(p.Add(a, v(u(F))+4))
	f = dp
D:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if bl != do {
		f = bl
		goto D
	}
	dq = i(*B(p.Add(a, v(u(f))+3)))
	dr = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj+dq*20)), 4, 2))))
	ds = *I(p.Add(a, u(c)))
	dt = Fn22521(m, f, dr, ak, ds)
	a = m.M
	du = *I(p.Add(a, u(c)))
	dv = i(*B(p.Add(a, u(f))))
	am = du | dv
	*I(p.Add(a, u(c))) = am
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if s == 0 {
		goto d
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if dw != 2 {
		goto d
	}
	bm = i(*B(p.Add(a, v(u(f))+3)))
	if G == bm {
		goto d
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 3, 1))))
	if bm+1 != dx {
		goto d
	}
	if am&5 != 0 {
		goto d
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 48, 1))))
	if al != dy {
		goto E
	}
	dz = Fn22628(m, s, aj, ak, c, G, al)
	a = m.M
d:
	m.G0 = r + 16
	O = bk
r:
	if O != 0 {
		bt = O
		goto F
	}
	dB = *I(p.Add(a, v(u(l3))+40))
	an = *I(p.Add(a, v(u(l1))+68))
	ao = c + 264
	t = c + 260
	ap = *I(p.Add(a, v(u(l1))+80))
	aq = 0
	dC = m.G0
	w = dC - 16
	m.G0 = w
	dD = *I(p.Add(a, k[42]))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 4, 4)))
	g = dE
G:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if bp != dD {
		g = bp
		goto G
	}
	dF = i(*B(p.Add(a, v(u(g))+3)))
	dG = i(*H(p.Add(a, base.MemoryEA(m, v(u(an+dF*20)), 4, 2))))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	dI = Fn22522(m, g, dG, ao, dH)
	a = m.M
	dJ = *I(p.Add(a, u(t)))
	dK = i(*B(p.Add(a, v(u(g))+1)))
	ar = dJ | dK
	*I(p.Add(a, u(t))) = ar
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if x == 0 {
		goto e
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if dL != 2 {
		goto e
	}
	bq = i(*B(p.Add(a, v(u(g))+3)))
	if ap == bq {
		goto e
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(br)), 3, 1))))
	if bq+1 != dM {
		goto e
	}
	if ar&10 != 0 {
		goto e
	}
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(br)), 48, 1))))
	if aq == dN {
		goto H
	}
	dO = Fn22629(m, x, an, ao, t, ap, aq)
	a = m.M
e:
	m.G0 = w + 16
	dQ = *I(p.Add(a, v(u(c))+260))
	bt = dQ
F:
	dR = *I(p.Add(a, u(c)))
	bu = dR | bt
I:
	dS = *I(p.Add(a, v(u(l1))+100))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4)))
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(dT)), 3, 1))))
	if dU != 0 {
		goto s
	}
	bv = *I(p.Add(a, v(u(c))+268))
	as = l1 + 176
	bw = *I(p.Add(a, v(u(c))+264))
	at = l1 + 4014
	if bw == at {
		goto J
	}
	bx = 0
K:
	by = *I(p.Add(a, v(u(l1))+72))
	if by == 0 {
		goto L
	}
	dV = *I(p.Add(a, v(u(l1))+68))
	au = c
	av = dV + 4
	bz = by
M:
	dW = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = dW
	bA = bz + -1
	if bA != 0 {
		au = au + 4
		av = av + 20
		bz = bA
		goto M
	}
L:
	bB = 0
	bC = *I(p.Add(a, v(u(l1))+56))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 172, 4)))
	dY = m.T0[dX].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, bC, bB, c, as, at, bv-as, bw-at, bu&-4|base.B2i32(bv == as)|bx, l1+120)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	switch dY + 1 {
	case 0:
		goto s
	case 1:
		d = bB
		goto b
	default:
	}
N:
	bD = *I(p.Add(a, v(u(l1))+80))
	if bD <= e {
		goto O
	}
	d3 = 1
	*B(p.Add(a, v(u(l1))+96)) = b(d3)
O:
	y = 1
	z = base.B2i32(e < bD)
g:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	if aw != 0 {
		goto P
	}
	P = -1
Q:
	if z == 0 {
		goto R
	}
	d8 = 0
	*B(p.Add(a, v(u(l1))+96)) = b(d8)
R:
	if y == 0 {
		d = P
		goto b
	}
	if P != -1 {
		ax = P
		goto t
	}
	bE = l1 + 120
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	bF = m.T0[d9].(func(*base.Module, i) i)(m, bE)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if bF != -1 {
		goto S
	}
	ax = 0
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8))) = 0
	eg = 0
	*H(p.Add(a, v(u(l1))+124)) = h(eg)
	*I(p.Add(a, v(u(l1))+120)) = 14765
	eh = *I(p.Add(a, v(u(l1))+56))
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 260, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4))) = ei
	d = ax
	goto b
l:
	y = R
	z = 0
	goto g
m:
	cx = *I(p.Add(a, v(u(l1))+84))
	if cx != e {
		goto u
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 176, 4)))
	if aT == 0 {
		goto u
	}
	K = 0
	cy = *I(p.Add(a, v(u(l3))+12))
	cz = *I(p.Add(a, v(u(l3))+16))
	cA = i(*B(p.Add(a, v(u(l3))+1)))
	cB = i(*B(p.Add(a, u(l3))))
	L = m.T0[aT].(func(*base.Module, i, i, i, i, i, i, i, i, i) i)(m, T, 1, K, cy, cz, K, K, cA|cB, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	switch L + 1 {
	case 0:
		d = L
		goto b
	case 1:
		l = K
		goto c
	default:
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	aU = i(u(cD+31)>>3) & 536870908
	if aU == 0 {
		goto T
	}
	cE = *I(p.Add(a, v(u(l1))+160))
	base.MemoryFill(m, cE, i(0), aU)
T:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aV = m.T0[cF].(func(*base.Module, i) i)(m, c)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if aV == -1 {
		goto U
	}
	ab = aV
V:
	cH = *I(p.Add(a, v(u(l1))+160))
	aW = cH + i(u(ab)>>3)
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	cJ = i(j(cI) | j(i(1)<<(uint(ab&7)%32)))
	*B(p.Add(a, u(aW))) = b(cJ)
	cK = *I(p.Add(a, u(c)))
	aX = m.T0[cK].(func(*base.Module, i) i)(m, c)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if aX != -1 {
		ab = aX
		goto V
	}
U:
	ac = l1 + 120
	cM = *I(p.Add(a, v(u(l1))+120))
	aY = m.T0[cM].(func(*base.Module, i) i)(m, ac)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if aY == -1 {
		d = L
		goto b
	}
	aZ = aY
W:
	a0 = *I(p.Add(a, v(u(l1))+56))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 264, 4)))
	if a1 == 0 {
		goto X
	}
	ad = a0
	q = 0
	a2 = a1
Y:
	cO = *I(p.Add(a, v(u(l1))+160))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(cO+i(u(q)>>3))), 0, 1))))
	if i(u(cP)>>(uint(q&7)%32))&1 == 0 {
		ae = ad
		goto Z
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 132, 4)))
	a3 = q + a2*aZ
	a4 = cQ + i(u(a3)>>3)
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	cS = i(j(cR) | j(i(1)<<(uint(a3&7)%32)))
	*B(p.Add(a, u(a4))) = b(cS)
	cT = *I(p.Add(a, v(u(l1))+56))
	ae = cT
Z:
	a5 = q + 1
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 264, 4)))
	if u(a5) < u(a6) {
		ad = ae
		q = a5
		a2 = a6
		goto Y
	}
X:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a7 = m.T0[cU].(func(*base.Module, i) i)(m, ac)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if a7 == -1 {
		d = L
		goto b
	}
	aZ = a7
	goto W
o:
	if D == 0 {
		goto h
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	base.MemoryCopy(m, cc, aF, D)
	goto h
q:
	if E == 0 {
		goto i
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	base.MemoryCopy(m, co, aH, E)
	goto i
f:
	cv = i(*B(p.Add(a, v(u(l3))+1)))
	cw = i(*B(p.Add(a, u(l3))))
	bu = cv | cw
	goto I
A:
	V = i(*B(p.Add(a, u(l3))))
	W = 0
	if U == W {
		Z = W
		goto v
	}
	X = C
	Y = A
	aN = U
aa:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if aO != aP {
		goto ab
	}
	aQ = 1
	aR = aN + -1
	if aR != 0 {
		X = X + aQ
		Y = Y + aQ
		aN = aR
		goto aa
	}
	Z = W
v:
	if Z != 0 {
		bi = V
		goto B
	}
	if V == 0 {
		goto ac
	}
	*I(p.Add(a, u(c))) = V
	aS = i(*B(p.Add(a, v(u(l3))+1)))
	*I(p.Add(a, v(u(c))+260)) = aS
	O = aS
	goto r
ab:
	Z = aO - aP
	goto v
ac:
	aa = i(*B(p.Add(a, v(u(l3))+1)))
	if aa != 0 {
		*I(p.Add(a, u(c))) = 0
		*I(p.Add(a, v(u(c))+260)) = aa
		bk = aa
		goto C
	}
	*I(p.Add(a, v(u(l1))+v(k[44]))) = aM
	*I(p.Add(a, v(u(l1))+v(k[43]))) = aL
	et = *J(p.Add(a, v(u(l1))+v(k[45])))
	ct = Fn25162(m, l0, l1, 2, aJ)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+v(k[45]))) = et
	*I(p.Add(a, v(u(l1))+v(k[44]))) = A
	*I(p.Add(a, v(u(l1))+v(k[43]))) = C
	d = ct
	goto b
u:
	cW = Fn22563(m, l3)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(l1))+80))
	if cW == 0 {
		goto ad
	}
	if a8 != e {
		goto j
	}
	a9 = *I(p.Add(a, v(u(l1))+108))
	cY = *I(p.Add(a, v(u(l1))+72))
	if a9 != cY {
		goto j
	}
	cZ = *I(p.Add(a, v(u(l1))+56))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 172, 4)))
	if c0 != 0 {
		goto j
	}
	c1 = *I(p.Add(a, v(u(l1))+100))
	Fn25166(m, l1, c1, a9)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *I(p.Add(a, v(u(l1))+56))
	c4 = *I(p.Add(a, v(u(l1))+60))
	c5 = m.T0[c4].(func(*base.Module, i, i, i) i)(m, c3, c+268, c)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 != 0 {
		goto ae
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 268, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4))) = af
	*I(p.Add(a, v(u(l1))+128)) = af
	ba = 0
	*H(p.Add(a, v(u(l1))+124)) = h(ba)
	*I(p.Add(a, v(u(l1))+120)) = 14765
	bb = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4))) = af + bb
	y = bb
	z = ba
	goto g
af:
	l = 0
	goto c
ad:
	if a8 <= e {
		goto k
	}
	bh = 1
	*B(p.Add(a, v(u(l1))+96)) = b(bh)
	y = R
	z = bh
	goto g
j:
	c7 = *I(p.Add(a, v(u(l1))+84))
	if c7 != e {
		goto l
	}
	ag = *I(p.Add(a, v(u(l1))+112))
	c8 = *I(p.Add(a, v(u(l1))+76))
	if ag != c8 {
		y = R
		z = 0
		goto g
	}
	c9 = *I(p.Add(a, v(u(l1))+104))
	Fn25166(m, l1, c9-ag<<2, ag)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l1))+56))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 56, 4)))
	dc = m.T0[db].(func(*base.Module, i, i) i)(m, N, c)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto af
	}
	ah = l1 + 120
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	bc = m.T0[de].(func(*base.Module, i) i)(m, ah)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if bc == -1 {
		goto ag
	}
	bd = bc
ah:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 132, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 264, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	be = dh*bd + di
	bf = dg + i(u(be)>>3)
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	dk = i(j(dj) | j(i(1)<<(uint(be&7)%32)))
	*B(p.Add(a, u(bf))) = b(dk)
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bg = m.T0[dl].(func(*base.Module, i) i)(m, ah)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if bg != -1 {
		bd = bg
		goto ah
	}
ag:
	d = 1
	goto b
ae:
	d = 0
	goto b
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = am
	dA = Fn22629(m, s, aj, ak, r+12, G, al)
	a = m.M
	bo = *I(p.Add(a, v(u(r))+12))
	*I(p.Add(a, u(c))) = i(u(bo)>>1)&5 | bo&-11
	goto d
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = ar
	dP = Fn22628(m, x, an, ao, w+12, ap, aq)
	a = m.M
	bs = *I(p.Add(a, v(u(w))+12))
	*I(p.Add(a, u(t))) = bs<<1&10 | bs&-6
	goto e
s:
	*J(p.Add(a, v(u(l1))+128)) = 0
	d0 = 0
	*H(p.Add(a, v(u(l1))+124)) = h(d0)
	*I(p.Add(a, v(u(l1))+120)) = 14765
	d1 = *I(p.Add(a, v(u(l1))+56))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 260, 4)))
	*I(p.Add(a, v(u(l1))+136)) = d2
	goto N
J:
	bx = 2
	goto K
P:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	d6 = Fn25162(m, l0, l1, d4, d5)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	P = d6
	goto Q
S:
	bG = bF
ai:
	eb = *I(p.Add(a, v(u(l1))+56))
	ec = *I(p.Add(a, v(u(l1))+64))
	m.T0[ec].(func(*base.Module, i, i))(m, eb, bG)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = *I(p.Add(a, v(u(l1))+120))
	bH = m.T0[ee].(func(*base.Module, i) i)(m, bE)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if bH != -1 {
		bG = bH
		goto ai
	}
	ax = 1
	goto t
}
func Fn27214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, aL, c, aM, aN, Y, Z, aa, aO, aP, aQ, l, aR, ab, aS, A i
	var ac, aT, ad, aU, H, aV, aW, aX, aY, aZ, a0, ae, a1, a2, a3, h i
	var a4, a5, n, a6, a7, a8, a9, ba, bb, bc, o, bd, be, bf, bg, bh i
	var bi, K, bj, bk, bl, bm, g, bn, bo, bp, bq, br, af, bs, bt, bu i
	var bv, ag, ah, ai, bw, q, bx, aj, by, C, ak, bz, al, bA, L, bB i
	var bC, am, bD, an, bE, bF, ao, bG, r, bH, ap, bI, bJ, s, bK, bL i
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 i
	var N, b2, aq, b3, b4, b5, b6, ar, b7, as, b8, b9, ca, cb, t, cc i
	var at, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, d, O, cp i
	var cq, cr, cs, ct, cu, cv, au, cw, cx, cy, cz, cA, w, cB, cC, cD i
	var cE, e, cF, cG, av, aw, D, cH, cI, cJ, ax, cK, cL, ay, cM, cN i
	var az, cO, aA, cP, cQ, cR, cS, cT, aB, E, x, aC, aD, P, aE, cU i
	var Q, aF, cV, R, cW, cX, cY, cZ, c0, c1, c2, f, aG, F, y, aH i
	var aI, T, aJ, c3, U, aK, c4, V, c5, z, c6, c7, G, c8, c9 i
	var da, db, dc, W, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do j
	var dp, dq, dr, ds j
	_, _, _, _, _, _ = bN, cf, cY, c1, c6, c8
	X = 0
	aL = m.G0
	c = aL - 304
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = X
	*B(p.Add(a, v(u(c))+296)) = b(X)
	*I(p.Add(a, v(u(c))+292)) = l1
	aM = Fn15245(m, l1, 268435456)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	Y = 1
	if aM != 0 {
		G = Y
		goto g
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 88, 4)))
	if aa == 0 {
		goto e
	}
	aO = 0
	aP = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818752, 1))))
	if aP&1 == aO {
		goto e
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 92, 4)))
	l = Fn18321(m, c+64, aa, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	ab = 0
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if A < ab {
		goto r
	}
	ac = A
s:
	switch ac {
	case 0:
		H = ab
		goto l
	case 1:
		goto t
	default:
	}
	H = 1
l:
	if -1 < A {
		goto u
	}
	aV = *I(p.Add(a, u(l)))
	Fn9058(m, aV)
	a = m.M
u:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1944, 1))))
	if aW == H {
		goto e
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if aX != 0 {
		goto e
	}
	aY = *I(p.Add(a, v(u(l1))+v(k[32])))
	Fn15659(m, c+64, aY, 859316, 22)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	a0 = i(*B(p.Add(a, v(u(c))+64)))
	if a0 != 0 {
		goto e
	}
	ae = 0
	Fn52178(m, 3828, ae, ae)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	G = 1
g:
	c8 = Fn27209(m, c+292)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto h
	}
	m.G0 = c + 304
	return G
f:
	c6 = Fn46843(m, c+232)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto h
	}
	G = z
	goto g
d:
	*I(p.Add(a, v(u(c))+64)) = c + 196
	aG = c + 64
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if y == 0 {
		goto v
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if y == aH {
		U = y
		aK = F
		goto w
	}
	aI = aH
x:
	T = aI + -48
	Fn27253(m, T)
	a = m.M
	if T != y {
		aI = T
		goto x
	}
	aJ = *I(p.Add(a, u(aG)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	U = c3
	aK = aJ
w:
	*I(p.Add(a, v(u(F))+4)) = y
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	Fn9018(m, U, c4-U)
	a = m.M
v:
	V = *I(p.Add(a, v(u(c))+208))
	if V == 0 {
		z = f
		goto f
	}
	c5 = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, V, c5-V)
	a = m.M
	z = f
	goto f
i:
	f = 1
	goto d
c:
	c0 = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c1 = Fn27209(m, c+292)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto h
	}
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
h:
	return 0
e:
	da = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(c))+280)) = da
	db = *J(p.Add(a, v(u(c))+280))
	*J(p.Add(a, v(u(c))+48)) = db
	a2 = Fn27202(m, l1, c+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	if a2 != 0 {
		G = Y
		goto g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+232)) = h
	base.MemoryFill(m, c+236, i(0), i(40))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, v(u(c))+276)) = a4
	*I(p.Add(a, v(u(h))+184)) = c + 232
	a5 = *I(p.Add(a, v(u(l0))+16))
	n = Fn11138(m, c+64, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	Fn27206(m, c+224, h, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto y
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bb {
		goto z
	}
	bc = *I(p.Add(a, u(n)))
	Fn9058(m, bc)
	a = m.M
z:
	o = *I(p.Add(a, v(u(c))+224))
	if o != 0 {
		goto A
	}
	bd = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, u(c))) = bd
	Fn52178(m, 3510, 0, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	z = 1
	goto f
t:
	aT = *I(p.Add(a, u(l)))
	if A < 0 {
		goto B
	}
	ad = l
C:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	H = base.B2i32(aU&223 != 78)
	goto l
r:
	ac = aS
	goto s
B:
	ad = aT
	goto C
b:
	cX = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cY = Fn46843(m, c+232)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto c
	}
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto c
y:
	a8 = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a9 {
		goto D
	}
	ba = *I(p.Add(a, u(n)))
	Fn9058(m, ba)
	a = m.M
D:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto b
A:
	*I(p.Add(a, v(u(c))+220)) = 0
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 84, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, o)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	K = 1
	bj = *I(p.Add(a, v(u(l0))+24))
	bk = *I(p.Add(a, v(u(l0))+16))
	bl = Fn27212(m, l1, bh, bj+80, bk, 1017073, c+220, K)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		z = K
		goto f
	}
	g = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+300)) = g
	bn = Fn14661(m, g)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn == 0 {
		goto E
	}
	bp = 0
	bq = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	br = *I(p.Add(a, k[46]))
	if br < bp {
		goto F
	}
	af = 17821000
G:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(af+bs<<2)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = bu
	Fn52178(m, 3161, 0, c+16)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	z = K
	goto f
E:
	ag = 0
	*I(p.Add(a, v(u(c))+216)) = ag
	W = 0
	*J(p.Add(a, v(u(c))+208)) = W
	*I(p.Add(a, v(u(c))+204)) = ag
	*J(p.Add(a, v(u(c))+196)) = W
	*J(p.Add(a, v(u(c))+188)) = W
	ah = *I(p.Add(a, v(u(l0))+24))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 88, 4)))
	if ai == 0 {
		goto j
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 92, 4)))
	q = Fn18321(m, c+64, ai, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aj = 0
	by = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if C < aj {
		goto H
	}
	ak = C
I:
	switch ak {
	case 0:
		L = aj
		goto m
	case 1:
		goto J
	default:
	}
	L = 1
m:
	if -1 < C {
		goto K
	}
	bB = *I(p.Add(a, u(q)))
	Fn9058(m, bB)
	a = m.M
K:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 4)))
	am = bC & 65536
	if L == 0 {
		goto L
	}
	if am != 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+32)) = 845930
	Fn52178(m, 1178, 0, c+32)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto i
F:
	af = bq
	goto G
a:
	cT = i(m.ExcTag)
	dq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4))) = c + 196
	aB = c + 176
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if x == 0 {
		goto M
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if x == aC {
		Q = x
		aF = E
		goto N
	}
	aD = aC
O:
	P = aD + -48
	Fn27253(m, P)
	a = m.M
	if P != x {
		aD = P
		goto O
	}
	aE = *I(p.Add(a, u(aB)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	Q = cU
	aF = aE
N:
	*I(p.Add(a, v(u(E))+4)) = x
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	Fn9018(m, Q, cV-Q)
	a = m.M
M:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4)))
	if R == 0 {
		goto P
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4)))
	Fn9018(m, R, cW-R)
	a = m.M
P:
	{
		m.ExcTag = u(cT)
		m.ExcVals[0] = v(dq)
		m.ExcPending = 1
	}
	goto b
j:
	N = *I(p.Add(a, v(u(l0))+24))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 96, 4)))
	if b2 == 0 {
		ar = N
		goto Q
	}
	df = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 96, 8)))
	*J(p.Add(a, v(u(c))+168)) = df
	aq = *I(p.Add(a, v(u(c))+228))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 96, 4)))
	dg = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+24)) = dg
	m.T0[b4].(func(*base.Module, i, i))(m, aq, c+24)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, v(u(l0))+24))
	ar = b6
Q:
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 40, 1))))
	if b7 != 1 {
		goto k
	}
	as = *I(p.Add(a, v(u(c))+228))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 64, 4)))
	ca = m.T0[b9].(func(*base.Module, i) i)(m, as)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	t = Fn11138(m, c+64, 362799)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+24))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 1))))
	if cd != 0 {
		goto R
	}
	Fn10997(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bz = *I(p.Add(a, u(q)))
	if C < 0 {
		goto S
	}
	al = q
T:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	L = base.B2i32(bA&223 != 78)
	goto m
H:
	ak = by
	goto I
S:
	al = bz
	goto T
n:
	an = *I(p.Add(a, v(u(c))+228))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 64, 4)))
	ao = m.T0[bF].(func(*base.Module, i) i)(m, an)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	r = Fn11138(m, c+64, 263085)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(l0))+24))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 88, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 92, 4)))
	s = Fn18321(m, c+176, bI, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto p
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 56, 4)))
	bN = m.T0[bM].(func(*base.Module, i, i, i) i)(m, ao, r, s)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto U
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bV {
		goto V
	}
	bW = *I(p.Add(a, u(s)))
	Fn9058(m, bW)
	a = m.M
V:
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bX {
		goto W
	}
	bY = *I(p.Add(a, u(r)))
	Fn9058(m, bY)
	a = m.M
W:
	bZ = *I(p.Add(a, v(u(l0))+24))
	b0 = Fn27215(m, l1, o, c+196, c+208, bZ+88, c+188)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto i
	}
	goto j
L:
	if am == 0 {
		goto j
	}
	goto n
p:
	bS = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bT {
		goto X
	}
	bU = *I(p.Add(a, u(r)))
	Fn9058(m, bU)
	a = m.M
X:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto a
U:
	bP = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bQ {
		goto Y
	}
	bR = *I(p.Add(a, u(s)))
	Fn9058(m, bR)
	a = m.M
Y:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto p
k:
	cm = *I(p.Add(a, v(u(l0))+16))
	cn = Fn27198(m, 1, cm, g)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto i
	}
	d = *I(p.Add(a, v(u(l0))+24))
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	dk = *J(p.Add(a, v(u(d))+16))
	dl = *J(p.Add(a, v(u(d))+8))
	dm = *J(p.Add(a, u(d)))
	O = 0
	*B(p.Add(a, v(u(c))+120)) = b(O)
	*I(p.Add(a, v(u(c))+84)) = O
	*J(p.Add(a, v(u(c))+76)) = 4
	*J(p.Add(a, v(u(c))+68)) = 4294967296
	*B(p.Add(a, v(u(c))+128)) = b(O)
	cp = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(c))+64)) = cp
	*J(p.Add(a, v(u(c))+88)) = dm
	*J(p.Add(a, v(u(c))+96)) = dl
	*J(p.Add(a, v(u(c))+104)) = dk
	*J(p.Add(a, v(u(c))+112)) = dj
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	*J(p.Add(a, v(u(c))+136)) = dn
	do = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, v(u(c))+144)) = do
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	*I(p.Add(a, v(u(c))+152)) = cq
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 1))))
	*B(p.Add(a, v(u(c))+156)) = b(cr)
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	*I(p.Add(a, v(u(c))+160)) = cs
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	*I(p.Add(a, v(u(c))+164)) = ct
	cu = i(*B(p.Add(a, v(u(d))+40)))
	if cu != 1 {
		goto Z
	}
	dp = *J(p.Add(a, v(u(d))+32))
	cv = 1
	*B(p.Add(a, v(u(c))+128)) = b(cv)
	*J(p.Add(a, v(u(c))+120)) = dp
Z:
	au = *I(p.Add(a, v(u(c))+228))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 4)))
	cx = m.T0[cw].(func(*base.Module, i, i, i, i, i) i)(m, g, l1, c+64, o, au)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn27207(m, cx, 1017073, c+64)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	w = 1
	if cz != 0 {
		f = w
		goto d
	}
	cB = Fn27216(m, l1, c+188)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		f = w
		goto d
	}
	cD = *I(p.Add(a, v(u(c))+200))
	cE = *I(p.Add(a, v(u(c))+196))
	e = cE
aa:
	if e != cD {
		goto ab
	}
	cF = Fn46989(m, h, au)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		f = w
		goto d
	}
	av = *I(p.Add(a, v(u(c))+208))
	aw = *I(p.Add(a, v(u(c))+212))
	if av == aw {
		goto q
	}
	D = av
ac:
	if D == aw {
		goto q
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	cI = Fn46964(m, h, cH)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI == 0 {
		D = D + 8
		goto ac
	}
	f = w
	goto d
ad:
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < ck {
		goto k
	}
	cl = *I(p.Add(a, u(t)))
	Fn9058(m, cl)
	a = m.M
	goto k
o:
	ch = i(m.ExcTag)
	di = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < ci {
		goto ae
	}
	cj = *I(p.Add(a, u(t)))
	Fn9058(m, cj)
	a = m.M
ae:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(di)
		m.ExcPending = 1
	}
	goto a
R:
	dh = *J(p.Add(a, v(u(at))+32))
	cf = Fn27204(m, ca, t, dh)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto o
	}
	goto ad
q:
	aA = *I(p.Add(a, v(u(c))+220))
	cP = Fn27205(m, l1, aA)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		f = w
		goto d
	}
	*I(p.Add(a, v(u(c))+60)) = c + 292
	cR = Fn27217(m, l1, aA, c+60)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f = cR
	goto d
ab:
	ax = 0
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 43, 1))))
	if cL < ax {
		goto af
	}
	ay = e + 32
ag:
	cM = *I(p.Add(a, v(u(e))+8))
	cN = i(*S(p.Add(a, v(u(e))+19)))
	if cN < 0 {
		goto ah
	}
	az = e + 8
ai:
	Fn23896(m, l1, ax, ay, az, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e = e + 48
	goto aa
af:
	ay = cK
	goto ag
ah:
	az = cM
	goto ai
}
func Fn28486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, c, w, x, ah, bh, bi, y, L, bj, bk, ai, bl, aj, bm, bn i
	var z, ak, bo, bp, N, al, am, O, an, bq, ao, ap, aq, ar, P, as i
	var br, at, au, av, aw, bs, bt, l, bu, n, ax, ay, bv, A, s, az i
	var aA, aB, bw, bx, by, bz, aC, bA, bB, e, bC, bD, aD, aE, bE, bF i
	var aF, bG, C, bH, bI, bJ, bK, bL, aG, bM, bN, bO, bP, aH, bQ, bR i
	var bS, bT, bU, bV, aI, bW, D, bX, bY, aJ, bZ, Q, b0, b1, aK, b2 i
	var aL, b3, b4, b5, b6, b7, b8, b9, ca, cb, aM, cc, cd, R, ce, cf i
	var cg, ch, ci, aN, cj, E, aO, ck, cl, cm, F, cn, co, cp, cq, f i
	var cr, cs, S, aP, ct, T, aQ, o, aR, V, cu, cv, cw, aS, r, cx i
	var W, X, cy, cz, Y, aT, G, aU, Z, aV, aW, aX, aa, cA, ab, ac i
	var cB, aY, ad, cC, ae, cD, cE, cF, cG, cH, cI, cJ, cK, aZ, d, cL i
	var cM, q, a0, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ i
	var c0, a1, a2, af, a3, K, c1, a4, a5, c2, c3, c4, a6, c5, a7, a8 i
	var c6, c7, a9, c8, ba, c9, da, db, dc, dd, de, df, dg, dh, di, dj i
	var dk, dl, dm, bb, dn, do, bc, bd, be, dp, dq, dr, g, ds, ag, dt i
	var t i
	var du, dv, dw, dx, dy, dz, bf j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bC, bI, b5, b8, ca, cc, ce, cE, cH, cJ, cX, cZ, de, dj, dl
	bg = m.G0
	c = bg - 512
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 452, 4))) = l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	*I(p.Add(a, v(u(c))+448)) = w
	x = w + 40
	*I(p.Add(a, v(u(c))+444)) = x
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 204, 4)))
	if ah == 2 {
		goto v
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ah<<2)), 14841520, 4)))
	*I(p.Add(a, u(c))) = bh
	Fn52178(m, 1399, 0, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
e:
	t = 1
d:
	m.G0 = c + 512
	return t
v:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	L = 0
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if bj != bk {
		z = L
		goto f
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if ai != bl {
		z = L
		goto f
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if aj != bm {
		z = L
		goto f
	}
	bn = Fn9463(m, y+12, w+52, aj+ai)
	a = m.M
	z = base.B2i32(bn == 0)
f:
	if z != 0 {
		goto w
	}
	ak = 0
	Fn52178(m, 1397, ak, ak)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		goto e
	}
b:
	return 0
w:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if bp != 1 {
		goto j
	}
	N = 0
	al = *I(p.Add(a, v(u(l1))+v(k[47])))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+32)), 0, 4)))
	if am == N {
		aq = N
		goto x
	}
	O = am
	an = 0
y:
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 1))))
	ao = an + bq&1
	ap = *I(p.Add(a, u(O)))
	if ap != 0 {
		O = ap
		an = ao
		goto y
	}
	aq = ao
x:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	if ar == 0 {
		av = N
		goto z
	}
	P = ar
	as = 0
A:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 1))))
	at = as + br&1
	au = *I(p.Add(a, u(P)))
	if au != 0 {
		P = au
		as = at
		goto A
	}
	av = at
z:
	if base.B2i32(aq == 0-av) == 0 {
		goto j
	}
	aw = 0
	Fn52178(m, 3898, aw, aw)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto e
j:
	bt = 0
	*B(p.Add(a, v(u(c))+428)) = b(bt)
	*I(p.Add(a, v(u(c))+440)) = c + 448
	*I(p.Add(a, v(u(c))+436)) = c + 452
	*I(p.Add(a, v(u(c))+432)) = c + 444
	*J(p.Add(a, v(u(c))+420)) = 0
	base.MemoryFill(m, c+4, i(0), i(413))
	l = c + 24
	bu = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))) = b(bu)
	n = 0
B:
	ax = l + n
	if n == 192 {
		goto C
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[48]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+7)), 0, 1))) = b(ay)
	if ay != 0 {
		n = n + 1
		goto B
	}
D:
	*H(p.Add(a, v(u(l))+2)) = h(n)
	A = 0
	s = n + 8
E:
	az = l + s
	if A == 192 {
		goto F
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[48]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(aA)
	aB = 1
	if aA != 0 {
		A = A + aB
		s = s + aB
		goto E
	}
G:
	bx = s + -5
	*H(p.Add(a, u(l))) = h(bx)
	by = i(*H(p.Add(a, v(u(l))+2)))
	bz = s - by + -8
	*H(p.Add(a, v(u(l))+4)) = h(bz)
	*I(p.Add(a, v(u(c))+424)) = 170
	*I(p.Add(a, v(u(c))+420)) = 514712
	*I(p.Add(a, v(u(c))+20)) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	aC = *I(p.Add(a, v(u(c))+452))
	du = j(*U(p.Add(a, base.MemoryEA(m, v(u(aC)), 1500, 4))))
	bA = Fn15017(m, aC+776, c+4, du)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+452))
	if bA == 0 {
		goto H
	}
	bC = Fn14683(m, e, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
g:
	cZ = Fn28490(m, c+428)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto e
k:
	bb = *I(p.Add(a, v(u(l1))+1180))
	if bb == 0 {
		goto I
	}
	dn = i(*B(p.Add(a, v(u(l1))+1784)))
	if dn&1 != 0 {
		bd = bb
		goto J
	}
I:
	do = i(*B(p.Add(a, v(u(l1))+v(k[49]))))
	if do != 1 {
		goto h
	}
	bc = *I(p.Add(a, v(u(l1))+1184))
	if bc == 0 {
		goto h
	}
	bd = bc
J:
	be = 1
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 14232, 1))))
	if dp != be {
		goto h
	}
	dq = Fn28442(m, l1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	if dq != 0 {
		t = be
		goto d
	}
h:
	*J(p.Add(a, v(u(l1))+v(k[50]))) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if u(ds+-3) < 2 {
		t = 0
		goto d
	}
	bf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 608, 8))) = bf
	ag = 0
	*I(p.Add(a, v(u(g))+588)) = ag
	*B(p.Add(a, v(u(g))+76)) = b(ag)
	*I(p.Add(a, v(u(g))+72)) = 1
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 628, 4)))
	*I(p.Add(a, v(u(g))+624)) = dt
	*J(p.Add(a, base.MemoryEA(m, v(u(g+616)), 0, 8))) = bf
	t = ag
	goto d
K:
	dl = Fn28490(m, c+428)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto b
	}
	goto k
L:
	dg = 1
	*B(p.Add(a, v(u(c))+428)) = b(dg)
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 72, 4)))
	dj = Fn28490(m, c+428)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	if di == 3 {
		t = aZ
		goto d
	}
	goto k
a:
	dd = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	de = Fn28490(m, c+428)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	{
		m.ExcTag = u(dd)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	goto b
C:
	bv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+7)), 0, 1))) = b(bv)
	goto D
F:
	bw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bw)
	goto G
M:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(q+32)), 0, 4)))
	if a1 == 0 {
		goto N
	}
	a2 = d + 4604
	af = a1
O:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if c1 != 0 {
		goto P
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 268, 4)))
	if a4 == 0 {
		goto Q
	}
	a5 = 0
	m.T0[a4].(func(*base.Module, i, i, i))(m, d, a5, a5)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
Q:
	c3 = *I(p.Add(a, v(u(d))+v(k[51])))
	c4 = *I(p.Add(a, v(u(d))+v(k[52])))
	if c4 < 0 {
		goto R
	}
	a6 = a2
S:
	c5 = *I(p.Add(a, v(u(K))+8))
	a7 = a6 + c5*36
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 20, 8))) = 0
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a7+28)), 0, 1))) = b(a8)
	c6 = *I(p.Add(a, v(u(d))+v(k[51])))
	c7 = *I(p.Add(a, v(u(d))+v(k[52])))
	if c7 < a8 {
		goto T
	}
	a9 = a2
U:
	c8 = *I(p.Add(a, v(u(K))+8))
	ba = a9 + c8*36
	*J(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 8))) = 0
	c9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ba+16)), 0, 1))) = b(c9)
P:
	if a3 != 0 {
		af = a3
		goto O
	}
N:
	da = 1
	*B(p.Add(a, v(u(c))+428)) = b(da)
	db = *I(p.Add(a, v(u(c))+452))
	Fn28491(m, db)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto K
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4))) = e
	aD = 0
	*I(p.Add(a, v(u(c))+504)) = aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 5844, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aE+32)), 0, 4)))
	if bE == aD {
		E = aE
		aO = e
		goto V
	}
	Fn14681(m, c+476, e, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aF = i(*B(p.Add(a, v(u(c))+480)))
	*B(p.Add(a, v(u(c))+503)) = b(aF)
	bG = *I(p.Add(a, v(u(c))+476))
	*I(p.Add(a, v(u(c))+496)) = e
	C = 0
	*B(p.Add(a, v(u(c))+492)) = b(C)
	*B(p.Add(a, v(u(c))+476)) = b(C)
	*I(p.Add(a, v(u(c))+488)) = c + 503
	*I(p.Add(a, v(u(c))+484)) = c + 508
	*I(p.Add(a, v(u(c))+480)) = c + 504
	if bG == C {
		goto W
	}
	*I(p.Add(a, v(u(c))+504)) = 1
	R = C
l:
	ce = Fn28488(m, c+476)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn28456(m, e, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto X
	}
	if R == 0 {
		goto g
	}
	ci = *I(p.Add(a, v(u(c))+504))
	if ci != 0 {
		goto g
	}
	aN = *I(p.Add(a, v(u(c))+452))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 5844, 4)))
	E = cj
	aO = aN
V:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 204, 4)))
	if ck == 3 {
		F = aO
		goto Y
	}
	Fn28518(m, E)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*I(p.Add(a, v(u(E))+204)) = 3
	cm = *I(p.Add(a, v(u(c))+452))
	F = cm
Y:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 6608, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 20, 4)))
	cp = m.T0[co].(func(*base.Module, i, i) i)(m, F+6608, F)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto m
	}
	f = Fn9626(m, c+476)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = 0
	aP = Fn64572(m, cs, 65536, S, S)
	a = m.M
	if aP == S {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 2
Z:
	ct = *I(p.Add(a, u(f)))
	T = 0
	aQ = Fn64572(m, ct, 2, T, T)
	a = m.M
	if aQ == T {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = 10233
aa:
	o = 37
ab:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[53]))), 0, 1))))
	if aR == 47 {
		goto n
	}
	if aR == 92 {
		goto n
	}
	o = o + -1
	goto ab
W:
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	if bH != 0 {
		goto ac
	}
	if aF&1 == 0 {
		goto o
	}
ac:
	*I(p.Add(a, v(u(c))+472)) = 10833488
	*I(p.Add(a, v(u(c))+468)) = 15938
	*I(p.Add(a, v(u(c))+460)) = e
	bI = Fn28468(m, e+6912, c+460)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto ad
	}
	bP = *I(p.Add(a, v(u(c))+472))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 4, 4)))
	if aH == 0 {
		goto o
	}
	bQ = *I(p.Add(a, v(u(c))+460))
	m.T0[aH].(func(*base.Module, i))(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto ae
	}
o:
	bT = *I(p.Add(a, v(u(c))+508))
	bU = Fn45883(m, bT)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	if bU == 0 {
		goto af
	}
	aI = 0
	bW = *I(p.Add(a, v(u(c))+508))
	*I(p.Add(a, base.MemoryEA(m, v(u(bW)), 6280, 4))) = aI
	*I(p.Add(a, v(u(c))+504)) = 1
	R = aI
	goto l
p:
	cc = Fn23830(m, c+456)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	R = aM
	goto l
q:
	aM = 0
	goto p
r:
	aM = 1
	goto p
ag:
	*I(p.Add(a, v(u(c))+504)) = aL
	if aL != 0 {
		goto q
	}
	goto r
c:
	b7 = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = Fn28488(m, c+476)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn28489(m, c+492)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	goto a
ad:
	bK = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	if aG == 0 {
		goto ah
	}
	bM = *I(p.Add(a, v(u(c))+460))
	m.T0[aG].(func(*base.Module, i))(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto ai
	}
ah:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto c
ai:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	D = *I(p.Add(a, v(u(c))+508))
	*I(p.Add(a, v(u(c))+456)) = D
	Fn23829(m, D)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 6588, 4)))
	*I(p.Add(a, v(u(D))+v(k[54]))) = bY | 1
	aJ = *I(p.Add(a, v(u(c))+508))
	bZ = 0
	Q = *I(p.Add(a, k[55]))
	if Q == bZ {
		goto aj
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 24, 4)))
	aK = m.T0[b1].(func(*base.Module, i, i, i) i)(m, Q, aJ, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto s
	}
	*I(p.Add(a, v(u(c))+504)) = aK
	if aK == 0 {
		goto r
	}
	goto q
s:
	b4 = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = Fn23830(m, c+456)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto c
	}
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	goto c
aj:
	aL = Fn28285(m, aJ, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto s
	}
	goto ag
X:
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
m:
	aZ = 1
	d = *I(p.Add(a, v(u(c))+452))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1989, 1))))
	if cL != aZ {
		goto L
	}
	cM = *I(p.Add(a, base.MemoryEA(m, 0, 17827376, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 5844, 4)))
	a0 = q + 44
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	cP = Fn20474(m, cM, d+776, a0, cN+cO+8)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP != 0 {
		goto ak
	}
	cR = Fn28509(m, q)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto M
	}
	cT = *I(p.Add(a, k[56]))
	cU = *I(p.Add(a, v(u(q))+44))
	cV = *I(p.Add(a, v(u(q))+48))
	Fn20484(m, cT, a0, cU+cV+8)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
ak:
	cX = Fn14683(m, d, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto g
n:
	V = 0
	switch o + -27 {
	case 0, 4:
		goto al
	default:
		r = V
	}
i:
	if r == 0 {
		goto t
	}
	cx = *I(p.Add(a, u(f)))
	W = 0
	X = Fn64572(m, cx, 512, W, W)
	a = m.M
	if X == W {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = r
	cy = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = cy
t:
	cz = *I(p.Add(a, u(f)))
	Y = 0
	aT = Fn64572(m, cz, 128, Y, Y)
	a = m.M
	if aT == Y {
		goto am
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = 188
am:
	G = 37
an:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[53]))), 0, 1))))
	if aU == 47 {
		goto u
	}
	if aU == 92 {
		goto u
	}
	Z = -1
	aV = G + Z
	if aV != Z {
		G = aV
		goto an
	}
	aW = Z
ao:
	aX = aW + 514713
	aa = 0
	cA = *I(p.Add(a, u(f)))
	ab = Fn64572(m, cA, 64, aa, aa)
	a = m.M
	if ab == aa {
		goto ap
	}
	if aX != 0 {
		goto aq
	}
	ac = 9359917
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = ac
	cB = Fn9478(m, ac)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = cB
ap:
	aY = 387979
	ad = 0
	cC = *I(p.Add(a, u(f)))
	ae = Fn64572(m, cC, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = aY
	cD = Fn9478(m, aY)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = cD
as:
	cE = Fn9627(m, f, 10233, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto at
	}
	cJ = Fn9629(m, f)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto m
al:
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[57]))), 0, 1))))
	if cu != 112 {
		r = V
		goto i
	}
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[58]))), 0, 1))))
	if cv != 108 {
		r = V
		goto i
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[59]))), 0, 1))))
	if cw == 95 {
		goto au
	}
	aS = 0
av:
	r = aS
	goto i
au:
	aS = 305676
	goto av
at:
	cG = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = Fn9629(m, f)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto a
u:
	aW = G
	goto ao
aq:
	ac = aX
	goto ar
R:
	a6 = c3
	goto S
T:
	a9 = c6
	goto U
}
func Fn29355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, aK, aL, aM, aN, aO, aP, Q, aQ, e, aR, aS, aT, aU, R i
	var aV, aW, aX, aY, S, aZ, a0, a1, a2, T, a3, a4, a5, a6, U, a7 i
	var a8, a9, ba, V, bb, bc, bd, be, W, bf, bg, bh, bi, X, bj, bk i
	var bl, bm, Y, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, Z, aa, bx i
	var by, bz, bA, ab, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ac, ad i
	var bL, bM, bN, bO, ae, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var h, af, b0, b1, b2, k, ag, b3, b4, b5, l, ah, b6, b7, b8, n i
	var ai, b9, ca, cb, o, aj, cc, cd, ce, q, ak, cf, cg, ch, ci, cj i
	var ck, cl, r, cm, cn, co, cp, s, cq, al, am, an, ao, t, cr, cs i
	var ct, cu, ap, w, cv, cw, cx, cy, aq, cz, cA, cB, cC, cD, x, cE i
	var cF, cG, cH, ar, y, cI, cJ, cK, cL, as, cM, cN, cO, cP, cQ, at i
	var z, cR, cS, cT, cU, au, A, cV, cW, cX, cY, av, cZ, c0, c1, c2 i
	var c3, c4, B, aw, c5, c6, c7, C, ax, c8, c9, da, E, ay, db, dc i
	var dd, de, df, dg, dh, c, F, az, di, dj, dk, G, aA, dl, dm, dn i
	var H, aB, do, dp, dq, aC, g, J, aD, dr, ds, dt, K, aE, du, dv i
	var dw, L, aF, dx, dy, dz, N, aG, dA, dB, dC, O, aH, dD, dE, dF i
	var P, aI, dG, dH, dI, f i
	var dJ, dK, dL, dM, dN, dO d
	var dP, dQ j
	aJ = m.G0
	b = aJ - 32
	m.G0 = b
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	Q = m.T0[aP].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aM != 7 {
		goto g
	}
	if Q != 7 {
		goto h
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+12)) = e
	*I(p.Add(a, v(u(b))+8)) = e
	Fn30428(m, l1, b+28, b+24, b+20)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, dJ, dK, b+28, b+24, b+20)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	Fn30428(m, l2, b+16, b+12, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	dL = *D(p.Add(a, v(u(l0))+8))
	dM = *D(p.Add(a, v(u(l0))+16))
	Fn30431(m, dL, dM, b+16, b+12, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(b))+28))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, R)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	S = *I(p.Add(a, v(u(b))+16))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 40, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, S)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if aX != a1 {
		g = 0
		goto f
	}
	T = *I(p.Add(a, v(u(b))+24))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 40, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, T)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(b))+12))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 40, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, U)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a5 != a9 {
		g = 0
		goto f
	}
	V = *I(p.Add(a, v(u(b))+20))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 40, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, V)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(b))+8))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 40, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, W)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bd != bh {
		g = 0
		goto f
	}
	X = *I(p.Add(a, v(u(b))+28))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 40, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, X)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl == 0 {
		goto i
	}
	Y = *I(p.Add(a, v(u(b))+16))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 40, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp != 0 {
		Z = 1
		goto j
	}
i:
	br = *I(p.Add(a, v(u(b))+28))
	bs = *I(p.Add(a, v(u(b))+16))
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	bv = m.T0[bu].(func(*base.Module, i, i, i) i)(m, l0, br, bs)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	Z = bv
j:
	aa = *I(p.Add(a, v(u(b))+24))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 40, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz == 0 {
		goto k
	}
	ab = *I(p.Add(a, v(u(b))+12))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 40, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if bD != 0 {
		ac = 1
		goto l
	}
k:
	bF = *I(p.Add(a, v(u(b))+24))
	bG = *I(p.Add(a, v(u(b))+12))
	bH = *I(p.Add(a, u(l0)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i, i) i)(m, l0, bF, bG)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	ac = bJ
l:
	ad = *I(p.Add(a, v(u(b))+20))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 40, 4)))
	bN = m.T0[bM].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if bN == 0 {
		goto m
	}
	ae = *I(p.Add(a, v(u(b))+8))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 40, 4)))
	bR = m.T0[bQ].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR != 0 {
		aC = 1
		goto n
	}
m:
	bT = *I(p.Add(a, v(u(b))+20))
	bU = *I(p.Add(a, v(u(b))+8))
	bV = *I(p.Add(a, u(l0)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	bX = m.T0[bW].(func(*base.Module, i, i, i) i)(m, l0, bT, bU)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	aC = bX
n:
	g = Z & ac & aC
f:
	J = *I(p.Add(a, v(u(b))+8))
	aD = 0
	*I(p.Add(a, v(u(b))+8)) = aD
	if J == aD {
		goto o
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 4, 4)))
	m.T0[ds].(func(*base.Module, i))(m, J)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
o:
	K = *I(p.Add(a, v(u(b))+12))
	aE = 0
	*I(p.Add(a, v(u(b))+12)) = aE
	if K == aE {
		goto p
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 4, 4)))
	m.T0[dv].(func(*base.Module, i))(m, K)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
p:
	L = *I(p.Add(a, v(u(b))+16))
	aF = 0
	*I(p.Add(a, v(u(b))+16)) = aF
	if L == aF {
		goto q
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 4, 4)))
	m.T0[dy].(func(*base.Module, i))(m, L)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
q:
	N = *I(p.Add(a, v(u(b))+20))
	aG = 0
	*I(p.Add(a, v(u(b))+20)) = aG
	if N == aG {
		goto r
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 4, 4)))
	m.T0[dB].(func(*base.Module, i))(m, N)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
r:
	O = *I(p.Add(a, v(u(b))+24))
	aH = 0
	*I(p.Add(a, v(u(b))+24)) = aH
	if O == aH {
		goto s
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 4, 4)))
	m.T0[dE].(func(*base.Module, i))(m, O)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
s:
	P = *I(p.Add(a, v(u(b))+28))
	aI = 0
	*I(p.Add(a, v(u(b))+28)) = aI
	if P == aI {
		f = g
		goto e
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	m.T0[dH].(func(*base.Module, i))(m, P)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	f = g
e:
	m.G0 = b + 32
	return f
a:
	return 0
g:
	if Q != 7 {
		goto t
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = r
	*I(p.Add(a, v(u(b))+24)) = r
	*I(p.Add(a, v(u(b))+20)) = r
	Fn30428(m, l2, b+28, b+24, b+20)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	dN = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	dO = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, dN, dO, b+28, b+24, b+20)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	co = *I(p.Add(a, u(l1)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 12, 4)))
	s = m.T0[cp].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	if 6 < u(s) {
		c = 0
		goto d
	}
	al = 1
	am = al << (uint(s) % 32)
	if am&18 != 0 {
		goto u
	}
	if am&36 != 0 {
		goto v
	}
	an = 1
	ao = 0
	if an<<(uint(s)%32)&72 == ao {
		c = ao
		goto d
	}
	t = *I(p.Add(a, v(u(b))+28))
	if t == 0 {
		ap = an
		goto w
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 40, 4)))
	ct = m.T0[cs].(func(*base.Module, i) i)(m, t)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	ap = ct
w:
	w = *I(p.Add(a, v(u(b))+24))
	if w == 0 {
		aq = 1
		goto x
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 40, 4)))
	cx = m.T0[cw].(func(*base.Module, i) i)(m, w)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	aq = cx
x:
	if ap&aq != 1 {
		c = 0
		goto d
	}
	cz = *I(p.Add(a, v(u(b))+20))
	cA = *I(p.Add(a, u(l0)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	cC = m.T0[cB].(func(*base.Module, i, i, i) i)(m, l0, l1, cz)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	c = cC
d:
	F = *I(p.Add(a, v(u(b))+20))
	az = 0
	*I(p.Add(a, v(u(b))+20)) = az
	if F == az {
		goto y
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 4, 4)))
	m.T0[dj].(func(*base.Module, i))(m, F)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
y:
	G = *I(p.Add(a, v(u(b))+24))
	aA = 0
	*I(p.Add(a, v(u(b))+24)) = aA
	if G == aA {
		goto z
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 4)))
	m.T0[dm].(func(*base.Module, i))(m, G)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
z:
	H = *I(p.Add(a, v(u(b))+28))
	aB = 0
	*I(p.Add(a, v(u(b))+28)) = aB
	if H == aB {
		f = c
		goto e
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 4, 4)))
	m.T0[dp].(func(*base.Module, i))(m, H)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	f = c
	goto e
h:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	ck = m.T0[cj].(func(*base.Module, i, i, i) i)(m, l0, l2, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	f = ck
	goto e
b:
	bZ = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	af = 0
	*I(p.Add(a, v(u(b))+8)) = af
	if h == af {
		goto A
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	m.T0[b1].(func(*base.Module, i))(m, h)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
A:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ag = 0
	*I(p.Add(a, v(u(b))+12)) = ag
	if k == ag {
		goto B
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	m.T0[b4].(func(*base.Module, i))(m, k)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
B:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	ah = 0
	*I(p.Add(a, v(u(b))+16)) = ah
	if l == ah {
		goto C
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 4, 4)))
	m.T0[b7].(func(*base.Module, i))(m, l)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
C:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	ai = 0
	*I(p.Add(a, v(u(b))+20)) = ai
	if n == ai {
		goto D
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 4, 4)))
	m.T0[ca].(func(*base.Module, i))(m, n)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
D:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aj = 0
	*I(p.Add(a, v(u(b))+24)) = aj
	if o == aj {
		goto E
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	m.T0[cd].(func(*base.Module, i))(m, o)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
E:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ak = 0
	*I(p.Add(a, v(u(b))+28)) = ak
	if q == ak {
		goto F
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	m.T0[cg].(func(*base.Module, i))(m, q)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
F:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto a
t:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	f = dg
	goto e
c:
	c4 = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aw = 0
	*I(p.Add(a, v(u(b))+20)) = aw
	if B == aw {
		goto G
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 4, 4)))
	m.T0[c6].(func(*base.Module, i))(m, B)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
G:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	ax = 0
	*I(p.Add(a, v(u(b))+24)) = ax
	if C == ax {
		goto H
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 4, 4)))
	m.T0[c9].(func(*base.Module, i))(m, C)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
H:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ay = 0
	*I(p.Add(a, v(u(b))+28)) = ay
	if E == ay {
		goto I
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 4, 4)))
	m.T0[dc].(func(*base.Module, i))(m, E)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
I:
	{
		m.ExcTag = u(c4)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	goto a
v:
	at = 1
	z = *I(p.Add(a, v(u(b))+28))
	if z == 0 {
		au = at
		goto J
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 40, 4)))
	cT = m.T0[cS].(func(*base.Module, i) i)(m, z)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto c
	}
	au = cT
J:
	A = *I(p.Add(a, v(u(b))+20))
	if A == 0 {
		av = at
		goto K
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 40, 4)))
	cX = m.T0[cW].(func(*base.Module, i) i)(m, A)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto c
	}
	av = cX
K:
	if au&av != 1 {
		c = 0
		goto d
	}
	cZ = *I(p.Add(a, v(u(b))+24))
	c0 = *I(p.Add(a, u(l0)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	c2 = m.T0[c1].(func(*base.Module, i, i, i) i)(m, l0, l1, cZ)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	c = c2
	goto d
u:
	x = *I(p.Add(a, v(u(b))+24))
	if x == 0 {
		ar = al
		goto L
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 40, 4)))
	cG = m.T0[cF].(func(*base.Module, i) i)(m, x)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	ar = cG
L:
	y = *I(p.Add(a, v(u(b))+20))
	if y == 0 {
		as = 1
		goto M
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 40, 4)))
	cK = m.T0[cJ].(func(*base.Module, i) i)(m, y)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	as = cK
M:
	if ar&as != 1 {
		c = 0
		goto d
	}
	cM = *I(p.Add(a, v(u(b))+28))
	cN = *I(p.Add(a, u(l0)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	cP = m.T0[cO].(func(*base.Module, i, i, i) i)(m, l0, l1, cM)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto c
	}
	c = cP
	goto d
}
func Fn29401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, aK, aL, aM, aN, aO, aP, Q, aQ, e, aR, aS, aT, aU, R i
	var aV, aW, aX, aY, S, aZ, a0, a1, a2, T, a3, a4, a5, a6, U, a7 i
	var a8, a9, ba, V, bb, bc, bd, be, W, bf, bg, bh, bi, X, bj, bk i
	var bl, bm, Y, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, Z, aa, bx i
	var by, bz, bA, ab, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ac, ad i
	var bL, bM, bN, bO, ae, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ i
	var h, af, b0, b1, b2, k, ag, b3, b4, b5, l, ah, b6, b7, b8, n i
	var ai, b9, ca, cb, o, aj, cc, cd, ce, q, ak, cf, cg, ch, ci, cj i
	var ck, cl, r, cm, cn, co, cp, s, cq, al, am, an, ao, t, cr, cs i
	var ct, cu, ap, w, cv, cw, cx, cy, aq, cz, cA, cB, cC, cD, x, cE i
	var cF, cG, cH, ar, y, cI, cJ, cK, cL, as, cM, cN, cO, cP, cQ, at i
	var z, cR, cS, cT, cU, au, A, cV, cW, cX, cY, av, cZ, c0, c1, c2 i
	var c3, c4, B, aw, c5, c6, c7, C, ax, c8, c9, da, E, ay, db, dc i
	var dd, de, df, dg, dh, c, F, az, di, dj, dk, G, aA, dl, dm, dn i
	var H, aB, do, dp, dq, aC, g, J, aD, dr, ds, dt, K, aE, du, dv i
	var dw, L, aF, dx, dy, dz, N, aG, dA, dB, dC, O, aH, dD, dE, dF i
	var P, aI, dG, dH, dI, f i
	var dJ, dK, dL, dM, dN, dO d
	var dP, dQ j
	aJ = m.G0
	b = aJ - 32
	m.G0 = b
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	Q = m.T0[aP].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aM != 7 {
		goto g
	}
	if Q != 7 {
		goto h
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+12)) = e
	*I(p.Add(a, v(u(b))+8)) = e
	Fn30428(m, l1, b+28, b+24, b+20)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	dK = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, dJ, dK, b+28, b+24, b+20)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	Fn30428(m, l2, b+16, b+12, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	dL = *D(p.Add(a, v(u(l0))+8))
	dM = *D(p.Add(a, v(u(l0))+16))
	Fn30431(m, dL, dM, b+16, b+12, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(b))+28))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, R)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	S = *I(p.Add(a, v(u(b))+16))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 40, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, S)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if aX != a1 {
		g = 0
		goto f
	}
	T = *I(p.Add(a, v(u(b))+24))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 40, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, T)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(b))+12))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 40, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, U)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a5 != a9 {
		g = 0
		goto f
	}
	V = *I(p.Add(a, v(u(b))+20))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 40, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, V)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(b))+8))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 40, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, W)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bd != bh {
		g = 0
		goto f
	}
	X = *I(p.Add(a, v(u(b))+28))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 40, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, X)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl == 0 {
		goto i
	}
	Y = *I(p.Add(a, v(u(b))+16))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 40, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp != 0 {
		Z = 1
		goto j
	}
i:
	br = *I(p.Add(a, v(u(b))+28))
	bs = *I(p.Add(a, v(u(b))+16))
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	bv = m.T0[bu].(func(*base.Module, i, i, i) i)(m, l0, br, bs)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	Z = bv
j:
	aa = *I(p.Add(a, v(u(b))+24))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 40, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz == 0 {
		goto k
	}
	ab = *I(p.Add(a, v(u(b))+12))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 40, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if bD != 0 {
		ac = 1
		goto l
	}
k:
	bF = *I(p.Add(a, v(u(b))+24))
	bG = *I(p.Add(a, v(u(b))+12))
	bH = *I(p.Add(a, u(l0)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i, i) i)(m, l0, bF, bG)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	ac = bJ
l:
	ad = *I(p.Add(a, v(u(b))+20))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 40, 4)))
	bN = m.T0[bM].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if bN == 0 {
		goto m
	}
	ae = *I(p.Add(a, v(u(b))+8))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 40, 4)))
	bR = m.T0[bQ].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	if bR != 0 {
		aC = 1
		goto n
	}
m:
	bT = *I(p.Add(a, v(u(b))+20))
	bU = *I(p.Add(a, v(u(b))+8))
	bV = *I(p.Add(a, u(l0)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	bX = m.T0[bW].(func(*base.Module, i, i, i) i)(m, l0, bT, bU)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	aC = bX
n:
	g = Z & ac & aC
f:
	J = *I(p.Add(a, v(u(b))+8))
	aD = 0
	*I(p.Add(a, v(u(b))+8)) = aD
	if J == aD {
		goto o
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 4, 4)))
	m.T0[ds].(func(*base.Module, i))(m, J)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
o:
	K = *I(p.Add(a, v(u(b))+12))
	aE = 0
	*I(p.Add(a, v(u(b))+12)) = aE
	if K == aE {
		goto p
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 4, 4)))
	m.T0[dv].(func(*base.Module, i))(m, K)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
p:
	L = *I(p.Add(a, v(u(b))+16))
	aF = 0
	*I(p.Add(a, v(u(b))+16)) = aF
	if L == aF {
		goto q
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 4, 4)))
	m.T0[dy].(func(*base.Module, i))(m, L)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
q:
	N = *I(p.Add(a, v(u(b))+20))
	aG = 0
	*I(p.Add(a, v(u(b))+20)) = aG
	if N == aG {
		goto r
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 4, 4)))
	m.T0[dB].(func(*base.Module, i))(m, N)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
r:
	O = *I(p.Add(a, v(u(b))+24))
	aH = 0
	*I(p.Add(a, v(u(b))+24)) = aH
	if O == aH {
		goto s
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 4, 4)))
	m.T0[dE].(func(*base.Module, i))(m, O)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
s:
	P = *I(p.Add(a, v(u(b))+28))
	aI = 0
	*I(p.Add(a, v(u(b))+28)) = aI
	if P == aI {
		f = g
		goto e
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	m.T0[dH].(func(*base.Module, i))(m, P)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	f = g
e:
	m.G0 = b + 32
	return f
a:
	return 0
g:
	if Q != 7 {
		goto t
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = r
	*I(p.Add(a, v(u(b))+24)) = r
	*I(p.Add(a, v(u(b))+20)) = r
	Fn30428(m, l2, b+28, b+24, b+20)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	dN = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	dO = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, dN, dO, b+28, b+24, b+20)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	co = *I(p.Add(a, u(l1)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 12, 4)))
	s = m.T0[cp].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	if 6 < u(s) {
		c = 0
		goto d
	}
	al = 1
	am = al << (uint(s) % 32)
	if am&18 != 0 {
		goto u
	}
	if am&36 != 0 {
		goto v
	}
	an = 1
	ao = 0
	if an<<(uint(s)%32)&72 == ao {
		c = ao
		goto d
	}
	t = *I(p.Add(a, v(u(b))+28))
	if t == 0 {
		ap = an
		goto w
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 40, 4)))
	ct = m.T0[cs].(func(*base.Module, i) i)(m, t)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	ap = ct
w:
	w = *I(p.Add(a, v(u(b))+24))
	if w == 0 {
		aq = 1
		goto x
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 40, 4)))
	cx = m.T0[cw].(func(*base.Module, i) i)(m, w)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	aq = cx
x:
	if ap&aq != 1 {
		c = 0
		goto d
	}
	cz = *I(p.Add(a, v(u(b))+20))
	cA = *I(p.Add(a, u(l0)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4)))
	cC = m.T0[cB].(func(*base.Module, i, i, i) i)(m, l0, l1, cz)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	c = cC
d:
	F = *I(p.Add(a, v(u(b))+20))
	az = 0
	*I(p.Add(a, v(u(b))+20)) = az
	if F == az {
		goto y
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 4, 4)))
	m.T0[dj].(func(*base.Module, i))(m, F)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
y:
	G = *I(p.Add(a, v(u(b))+24))
	aA = 0
	*I(p.Add(a, v(u(b))+24)) = aA
	if G == aA {
		goto z
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 4)))
	m.T0[dm].(func(*base.Module, i))(m, G)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
z:
	H = *I(p.Add(a, v(u(b))+28))
	aB = 0
	*I(p.Add(a, v(u(b))+28)) = aB
	if H == aB {
		f = c
		goto e
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 4, 4)))
	m.T0[dp].(func(*base.Module, i))(m, H)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	f = c
	goto e
h:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	ck = m.T0[cj].(func(*base.Module, i, i, i) i)(m, l0, l2, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	f = ck
	goto e
b:
	bZ = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	af = 0
	*I(p.Add(a, v(u(b))+8)) = af
	if h == af {
		goto A
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	m.T0[b1].(func(*base.Module, i))(m, h)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
A:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ag = 0
	*I(p.Add(a, v(u(b))+12)) = ag
	if k == ag {
		goto B
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 4, 4)))
	m.T0[b4].(func(*base.Module, i))(m, k)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
B:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	ah = 0
	*I(p.Add(a, v(u(b))+16)) = ah
	if l == ah {
		goto C
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 4, 4)))
	m.T0[b7].(func(*base.Module, i))(m, l)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
C:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	ai = 0
	*I(p.Add(a, v(u(b))+20)) = ai
	if n == ai {
		goto D
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 4, 4)))
	m.T0[ca].(func(*base.Module, i))(m, n)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
D:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aj = 0
	*I(p.Add(a, v(u(b))+24)) = aj
	if o == aj {
		goto E
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 4, 4)))
	m.T0[cd].(func(*base.Module, i))(m, o)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
E:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ak = 0
	*I(p.Add(a, v(u(b))+28)) = ak
	if q == ak {
		goto F
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4)))
	m.T0[cg].(func(*base.Module, i))(m, q)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
F:
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto a
t:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 4)))
	dg = m.T0[df].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	f = dg
	goto e
c:
	c4 = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	aw = 0
	*I(p.Add(a, v(u(b))+20)) = aw
	if B == aw {
		goto G
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 4, 4)))
	m.T0[c6].(func(*base.Module, i))(m, B)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
G:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	ax = 0
	*I(p.Add(a, v(u(b))+24)) = ax
	if C == ax {
		goto H
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 4, 4)))
	m.T0[c9].(func(*base.Module, i))(m, C)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
H:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	ay = 0
	*I(p.Add(a, v(u(b))+28)) = ay
	if E == ay {
		goto I
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 4, 4)))
	m.T0[dc].(func(*base.Module, i))(m, E)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
I:
	{
		m.ExcTag = u(c4)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	goto a
v:
	at = 1
	z = *I(p.Add(a, v(u(b))+28))
	if z == 0 {
		au = at
		goto J
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 40, 4)))
	cT = m.T0[cS].(func(*base.Module, i) i)(m, z)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto c
	}
	au = cT
J:
	A = *I(p.Add(a, v(u(b))+20))
	if A == 0 {
		av = at
		goto K
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 40, 4)))
	cX = m.T0[cW].(func(*base.Module, i) i)(m, A)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto c
	}
	av = cX
K:
	if au&av != 1 {
		c = 0
		goto d
	}
	cZ = *I(p.Add(a, v(u(b))+24))
	c0 = *I(p.Add(a, u(l0)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	c2 = m.T0[c1].(func(*base.Module, i, i, i) i)(m, l0, l1, cZ)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	c = c2
	goto d
u:
	x = *I(p.Add(a, v(u(b))+24))
	if x == 0 {
		ar = al
		goto L
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 40, 4)))
	cG = m.T0[cF].(func(*base.Module, i) i)(m, x)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	ar = cG
L:
	y = *I(p.Add(a, v(u(b))+20))
	if y == 0 {
		as = 1
		goto M
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 40, 4)))
	cK = m.T0[cJ].(func(*base.Module, i) i)(m, y)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	as = cK
M:
	if ar&as != 1 {
		c = 0
		goto d
	}
	cM = *I(p.Add(a, v(u(b))+28))
	cN = *I(p.Add(a, u(l0)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	cP = m.T0[cO].(func(*base.Module, i, i, i) i)(m, l0, l1, cM)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto c
	}
	c = cP
	goto d
}
func Fn42388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, g, G, H, I, K, L, N, O, P, Q, R, S, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, c i
	var o, q, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba i
	var h, e, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, r, s d
	var bn, bo, bp, t, bq, br, bs, bt, bu, bv, w, bw, bx, b, x, by d
	var bz, y, bA, bB, z, A, bC, l, bD, B, bE, n, C, bF, bG, bH d
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX d
	var bY, bZ, b0, f d
	var E j
	F = m.G0
	g = F - 16
	m.G0 = g
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = e
	*D(p.Add(a, u(g))) = h
	G = base.AtomicLoad32_8u(m, i(0), i(18373600))
	if G&1 != 0 {
		goto g
	}
	H = Fn8947(m, 18373600)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	bb = Fn42379(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373592, 8))) = bb
	Fn8949(m, 18373600)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	N = base.AtomicLoad32_8u(m, i(0), i(18373616))
	if N&1 != 0 {
		goto h
	}
	O = Fn8947(m, 18373616)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto h
	}
	bc = Fn41901(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373608, 8))) = base.F64_mul(bc, d(10))
	Fn8949(m, 18373616)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	S = base.AtomicLoad32_8u(m, i(0), i(18373632))
	if S&1 != 0 {
		goto i
	}
	T = Fn8947(m, 18373632)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto i
	}
	bd = Fn42380(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373624, 8))) = bd
	Fn8949(m, 18373632)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	X = base.AtomicLoad32_8u(m, i(0), i(18373648))
	if X&1 != 0 {
		goto j
	}
	Y = Fn8947(m, 18373648)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto j
	}
	be = Fn42386(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373640, 8))) = be
	Fn8949(m, 18373648)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	ac = base.AtomicLoad32_8u(m, i(0), i(18373664))
	if ac&1 != 0 {
		goto k
	}
	ad = Fn8947(m, 18373664)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto k
	}
	bf = Fn41901(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373656, 8))) = base.F64_mul(bf, d(50))
	Fn8949(m, 18373664)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	ah = base.AtomicLoad32_8u(m, i(0), i(18373680))
	if ah&1 != 0 {
		goto l
	}
	ai = Fn8947(m, 18373680)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto l
	}
	bg = Fn42381(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373672, 8))) = bg
	Fn8949(m, 18373680)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
l:
	am = base.AtomicLoad32_8u(m, i(0), i(18373696))
	if am&1 != 0 {
		goto m
	}
	an = Fn8947(m, 18373696)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto m
	}
	bh = Fn42387(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373688, 8))) = bh
	Fn8949(m, 18373696)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
m:
	ar = base.AtomicLoad32_8u(m, i(0), i(18373712))
	if ar&1 != 0 {
		goto n
	}
	as = Fn8947(m, 18373712)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto n
	}
	bi = Fn41901(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373704, 8))) = base.F64_mul(bi, d(90))
	Fn8949(m, 18373712)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
n:
	aw = base.AtomicLoad32_8u(m, i(0), i(18373728))
	if aw&1 != 0 {
		goto o
	}
	ax = Fn8947(m, 18373728)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto o
	}
	bj = Fn42382(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373720, 8))) = bj
	Fn8949(m, 18373728)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
o:
	aB = base.AtomicLoad32_8u(m, i(0), i(18373744))
	if aB&1 != 0 {
		goto p
	}
	aC = Fn8947(m, 18373744)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto p
	}
	bk = Fn42383(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373736, 8))) = bk
	Fn8949(m, 18373744)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
p:
	aG = base.AtomicLoad32_8u(m, i(0), i(18373760))
	if aG&1 != 0 {
		goto q
	}
	aH = Fn8947(m, 18373760)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto q
	}
	bl = Fn41901(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373752, 8))) = base.F64_mul(bl, d(180))
	Fn8949(m, 18373760)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
q:
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 8)))
	r = base.F64_add(bm, d(1.4142135623730951))
	if base.F64_gt(h, base.F64_add(r, d(1e-10))) != 0 {
		goto b
	}
	if base.F64_lt(h, base.F64_sub(d(1e-10), r)) != 0 {
		goto b
	}
	aL = 0
	s = *D(p.Add(a, base.MemoryEA(m, 0, 18373592, 8)))
	if base.F64_ge(h, s) == aL {
		goto r
	}
	bn = *D(p.Add(a, base.MemoryEA(m, 0, 18373640, 8)))
	if base.F64_le(e, base.F64_neg(bn)) != 0 {
		goto s
	}
	c = 2
c:
	o = c*24 + l0
	q = o + 328
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*D(p.Add(a, v(u(g))+8)) = base.F64_sub(e, bu)
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(o+336)), 0, 8)))
	w = base.F64_sub(h, bv)
	*D(p.Add(a, u(g))) = w
	if 4294967289 < u(c+-9) {
		goto t
	}
	Fn42312(m, l0+296, g+8, g, l4, l5)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
u:
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	b = base.F64_add(bw, bx)
	*D(p.Add(a, u(l4))) = b
	switch c + -1 {
	default:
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
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	}
	aT = 0
	x = *D(p.Add(a, k[60]))
	by = *D(p.Add(a, base.MemoryEA(m, 0, 18373752, 8)))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), by)) == aT {
		goto G
	}
	if base.F64_le(b, base.F64_sub(d(1e-10), x)) != 0 {
		goto e
	}
G:
	if base.F64_ge(b, base.F64_sub(d(-1e-10), x)) == 0 {
		goto b
	}
	aU = 0
	bz = *D(p.Add(a, k[61]))
	if base.F64_le(b, base.F64_sub(d(1e-10), bz)) == aU {
		goto b
	}
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	aV = 0
	bA = *D(p.Add(a, k[62]))
	if base.F64_ge(y, base.F64_add(bA, d(-1e-10))) == aV {
		goto b
	}
	aW = 0
	bB = *D(p.Add(a, k[63]))
	if base.F64_le(y, base.F64_add(bB, d(1e-10))) == aW {
		goto b
	}
e:
	m.G0 = g + 16
	return
a:
	return
b:
	E = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = E
	goto e
s:
	c = 1
	goto c
r:
	if base.F64_ge(h, d(0)) == 0 {
		goto H
	}
	bo = *D(p.Add(a, base.MemoryEA(m, 0, 18373640, 8)))
	if base.F64_le(e, base.F64_neg(bo)) == 0 {
		c = 4
		goto c
	}
	c = 3
	goto c
H:
	aM = 0
	bp = *D(p.Add(a, base.MemoryEA(m, 0, 18373720, 8)))
	t = base.F64_neg(bp)
	if base.F64_ge(h, base.F64_neg(s)) == aM {
		goto I
	}
	if base.F64_le(e, t) == 0 {
		goto J
	}
	c = 5
	goto c
K:
	c = 8
	goto c
I:
	if base.F64_le(e, t) == 0 {
		goto L
	}
	c = 9
	goto c
J:
	aN = 0
	bq = *D(p.Add(a, k[64]))
	if base.F64_le(e, base.F64_neg(bq)) != aN {
		c = 6
		goto c
	}
	aO = 0
	br = *D(p.Add(a, k[65]))
	if base.F64_le(e, br) == aO {
		goto K
	}
	c = 7
	goto c
L:
	aP = 0
	bs = *D(p.Add(a, k[64]))
	if base.F64_le(e, base.F64_neg(bs)) != aP {
		c = 10
		goto c
	}
	aQ = 0
	bt = *D(p.Add(a, k[65]))
	if base.F64_le(e, bt) != aQ {
		c = 11
		goto c
	}
	c = 12
	goto c
t:
	Fn42268(m, l0+320, g+8, w, l4, l5)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto u
d:
	if base.F64_le(b, f) != 0 {
		goto e
	}
	goto b
F:
	ba = 0
	bZ = *D(p.Add(a, base.MemoryEA(m, 0, 18373688, 8)))
	if base.F64_ge(b, base.F64_add(bZ, d(-1e-10))) == ba {
		goto b
	}
	b0 = *D(p.Add(a, base.MemoryEA(m, 0, 18373752, 8)))
	f = base.F64_add(b0, d(1e-10))
	goto d
E:
	a9 = 0
	bX = *D(p.Add(a, k[64]))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), bX)) == a9 {
		goto b
	}
	bY = *D(p.Add(a, base.MemoryEA(m, 0, 18373688, 8)))
	f = base.F64_add(bY, d(1e-10))
	goto d
D:
	a8 = 0
	bV = *D(p.Add(a, base.MemoryEA(m, 0, 18373720, 8)))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), bV)) == a8 {
		goto b
	}
	bW = *D(p.Add(a, k[64]))
	f = base.F64_sub(d(1e-10), bW)
	goto d
C:
	a7 = 0
	bT = *D(p.Add(a, base.MemoryEA(m, 0, 18373752, 8)))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), bT)) == a7 {
		goto b
	}
	bU = *D(p.Add(a, k[66]))
	f = base.F64_sub(d(1e-10), bU)
	goto d
B:
	a6 = 0
	bR = *D(p.Add(a, base.MemoryEA(m, 0, 18373688, 8)))
	if base.F64_ge(b, base.F64_add(bR, d(-1e-10))) == a6 {
		goto b
	}
	bS = *D(p.Add(a, base.MemoryEA(m, 0, 18373752, 8)))
	f = base.F64_add(bS, d(1e-10))
	goto d
A:
	a5 = 0
	bP = *D(p.Add(a, k[64]))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), bP)) == a5 {
		goto b
	}
	bQ = *D(p.Add(a, base.MemoryEA(m, 0, 18373688, 8)))
	f = base.F64_add(bQ, d(1e-10))
	goto d
z:
	a4 = 0
	bN = *D(p.Add(a, base.MemoryEA(m, 0, 18373720, 8)))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), bN)) == a4 {
		goto b
	}
	bO = *D(p.Add(a, k[64]))
	f = base.F64_sub(d(1e-10), bO)
	goto d
y:
	a3 = 0
	bL = *D(p.Add(a, base.MemoryEA(m, 0, 18373752, 8)))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), bL)) == a3 {
		goto b
	}
	bM = *D(p.Add(a, k[66]))
	f = base.F64_sub(d(1e-10), bM)
	goto d
x:
	a2 = 0
	bJ = *D(p.Add(a, k[60]))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), bJ)) == a2 {
		goto b
	}
	bK = *D(p.Add(a, base.MemoryEA(m, 0, 18373752, 8)))
	f = base.F64_add(bK, d(1e-10))
	goto d
w:
	a1 = 0
	bH = *D(p.Add(a, base.MemoryEA(m, 0, 18373752, 8)))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), bH)) == a1 {
		goto b
	}
	bI = *D(p.Add(a, k[60]))
	f = base.F64_sub(d(1e-10), bI)
	goto d
v:
	aX = 0
	z = *D(p.Add(a, base.MemoryEA(m, 0, 18373752, 8)))
	A = *D(p.Add(a, k[60]))
	if base.F64_ge(b, base.F64_sub(d(-1e-10), A)) == aX {
		goto M
	}
	if base.F64_le(b, base.F64_add(z, d(1e-10))) != 0 {
		goto e
	}
M:
	if base.F64_ge(b, base.F64_sub(d(-1e-10), z)) != 0 {
		goto N
	}
	bC = *D(p.Add(a, k[67]))
	n = bC
f:
	if base.F64_le(b, base.F64_sub(d(1e-10), A)) == 0 {
		goto b
	}
	if base.F64_ge(b, base.F64_sub(d(-1e-10), n)) == 0 {
		goto b
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	aZ = 0
	bF = *D(p.Add(a, k[62]))
	if base.F64_ge(C, base.F64_add(bF, d(-1e-10))) == aZ {
		goto b
	}
	a0 = 0
	bG = *D(p.Add(a, k[63]))
	if base.F64_le(C, base.F64_add(bG, d(1e-10))) == a0 {
		goto b
	}
	goto e
N:
	aY = 0
	l = *D(p.Add(a, k[67]))
	bD = *D(p.Add(a, k[68]))
	if base.F64_le(b, base.F64_sub(d(1e-10), bD)) == aY {
		n = l
		goto f
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_ge(B, base.F64_add(l, d(-1e-10))) == 0 {
		n = l
		goto f
	}
	bE = *D(p.Add(a, k[63]))
	if base.F64_le(B, base.F64_add(bE, d(1e-10))) != 0 {
		goto e
	}
	n = l
	goto f
}
func Fn43706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b9, ca, c, cb, cc, cd, aX, x, aY, ce, aZ, cf, a0, a1, a2, a3 i
	var a4, O, P, a5, a6, Q, y, cg, z, R, r, ch, s, ci, cj, ck i
	var cl, T, a7, cm, cn, co, cp, a8, n, U, V, a9, W, o, X, t i
	var ba, bb, bc, bd, A, C, be, bf, cq, bg, bh, D, bi, bj, Y, bk i
	var cr, bl, bm, Z, aa, ab, bn, ac, cs, ad, bo, bp, bq, ct, br, bs i
	var w, ae, E, bt, bu, cu, bv, bw, bx, by, af, bz, bA, bB, bC, cv i
	var bD, ag, ah, bE, l, bF, cw, d, cx, cy, ai, bG, cz, aj, bH, cA i
	var ak, bI, F, bJ, al, bK, am, cB, an, ao, cC, ap, aq, cD, cE, cF i
	var cG, cH, cI, cJ, bL, q, cK, cL, cM, cN, bM, e, cO, cP, ar, bN i
	var cQ, as, bO, cR, at, bP, G, bQ, au, bR, av, cS, aw, ax, cT, ay i
	var az, bS, cU, cV, cW, cX, cY, cZ, c0, c1, f, c2, c3, aA, bT, c4 i
	var aB, bU, c5, aC, bV, K, bW, aD, bX, aE, c6, aF, aG, c7, aH, aI i
	var c8, c9, da, db, dc, dd, de, df, dg, dh, bY, di, dj, aJ, aK, L i
	var bZ, aL, dk, b0, dl, b1, b2, dm, g, dn, do, aM, b3, dp, aN, b4 i
	var aO, b5, dq, aP, b6, N, b7, aQ, b8, aR, dr, aS, aT, ds, aU, aV i
	var dt, du, dv, dw, dx, dy, dz, aW i
	var dA, dB, dC, dD j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cc, cj, cD, cG, cI, cV, cY, c8, db, dd, df, dt, dw, dy
	b9 = 0
	ca = m.G0
	c = ca - 1152
	m.G0 = c
	cb = *I(p.Add(a, base.MemoryEA(m, 0, 14770628, 4)))
	cc = Fn52070(m, l0, l1, cb, 9359917, 4)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aX = Fn9486(m, l1, 47)
	a = m.M
	if aX != 0 {
		goto n
	}
	x = l1
o:
	aY = Fn9486(m, x, 46)
	a = m.M
	if aY != 0 {
		aZ = aY
		goto p
	}
	ce = Fn9478(m, x)
	a = m.M
	aZ = x + ce
p:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	if cf != 0 {
		aW = b9
		goto c
	}
	a0 = c + 640
	a1 = 0
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if a2 == a1 {
		Q = a1
		goto q
	}
	a3 = 0
	a4 = a2
	O = l0
r:
	if a4&255 == 47 {
		goto s
	}
	P = a3
t:
	a5 = O + 1
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	if a6 != 0 {
		a3 = P
		a4 = a6
		O = a5
		goto r
	}
	Q = P
q:
	if Q != 0 {
		goto u
	}
	y = 0
v:
	cg = Fn52068(m, a0, l0, l0+y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 4))) = cg - a0
	z = l0 + y
	R = Fn9478(m, z)
	a = m.M
	r = z + R
	ch = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ch)
	s = Fn52201(m, c+640, 512)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if s != 0 {
		goto w
	}
	cj = 0
	ck = i(*B(p.Add(a, k[69])))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+2)), 0, 1))) = b(ck)
	cl = i(*H(p.Add(a, k[70])))
	*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))) = h(cl)
b:
	dh = m.G1
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(dh+384)), 0, 4)))
	if bY != 0 {
		goto x
	}
y:
	g = Fn9626(m, c+640)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aM = 0
	b3 = Fn64572(m, do, 65536, aM, aM)
	a = m.M
	if b3 == aM {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 8))) = 1
z:
	dp = *I(p.Add(a, u(g)))
	aN = 0
	b4 = Fn64572(m, dp, 2, aN, aN)
	a = m.M
	if b4 == aN {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 8))) = 10905
A:
	aO = 513253
B:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if b5 == 47 {
		goto f
	}
	if b5 == 92 {
		goto f
	}
	aO = aO + -1
	goto B
a:
	return 0
c:
	m.G0 = c + 1152
	return aW
n:
	x = aX
	goto o
s:
	P = O
	goto t
u:
	y = Q - l0 + 1
	goto v
w:
	T = R + 1
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if a7 != 0 {
		goto C
	}
	Fn52200(m, s)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bL = 0
D:
	if l2 != 0 {
		goto E
	}
	q = bL + 1
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = q
	cK = Fn9424(m, c+128, 47655, c+80)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK < 0 {
		goto b
	}
	cM = 46
	*B(p.Add(a, u(r))) = b(cM)
	cN = Fn9478(m, c+128)
	a = m.M
	bM = T + y
	if u(cN+bM) < 512 {
		goto G
	}
	e = Fn9626(m, c+108)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ar = 0
	bN = Fn64572(m, cP, 65536, ar, ar)
	a = m.M
	if bN == ar {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 8))) = 1
H:
	cQ = *I(p.Add(a, u(e)))
	as = 0
	bO = Fn64572(m, cQ, 2, as, as)
	a = m.M
	if bO == as {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 8))) = 10814
I:
	cR = *I(p.Add(a, u(e)))
	at = 0
	bP = Fn64572(m, cR, 128, at, at)
	a = m.M
	if bP == at {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 8))) = 3886
J:
	G = 26
K:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[71]))), 0, 1))))
	if bQ == 47 {
		goto g
	}
	if bQ == 92 {
		goto g
	}
	au = -1
	bR = G + au
	if bR != au {
		G = bR
		goto K
	}
	av = au
L:
	cS = *I(p.Add(a, u(e)))
	aw = 0
	ax = Fn64572(m, cS, 64, aw, aw)
	a = m.M
	if ax == aw {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4))) = 25 - av
	*I(p.Add(a, u(ax))) = av + 513228
M:
	cT = *I(p.Add(a, u(e)))
	ay = 0
	az = Fn64572(m, cT, 256, ay, ay)
	a = m.M
	if az == ay {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = 18
	*I(p.Add(a, u(az))) = 398935
N:
	bS = c + 128
	cU = Fn9478(m, bS)
	a = m.M
	*I(p.Add(a, v(u(c))+40)) = cU + bM
	*I(p.Add(a, v(u(c))+32)) = l0
	*I(p.Add(a, v(u(c))+36)) = bS
	cV = Fn9627(m, e, 10814, c+32)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto O
	}
	df = Fn9629(m, e)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
C:
	cn = 0
	co = *I(p.Add(a, base.MemoryEA(m, 0, 17709708, 4)))
	cp = *I(p.Add(a, u(s)))
	a8 = a7
	n = cn
	U = cp
P:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T != 0 {
		goto Q
	}
	bg = 0
R:
	if bg != 0 {
		l = n
		goto d
	}
	bh = V + T
	D = bh
S:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bj = D + 1
	if bi == 32 {
		D = bj
		goto S
	}
	switch bi + -43 {
	case 0, 2:
		Y = bj
		goto T
	default:
	}
	Y = D + 0
T:
	bk = 1
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 36, 4)))
	bl = cr + bk
	bm = Y + -1
	Z = Y + bk
	aa = 0
U:
	ab = 1
	bn = bm + ab
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))))
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl+ac)), 0, 1))))
	if cs&4 != 0 {
		bm = bn
		Z = Z + ab
		aa = ab
		goto U
	}
	if ac == 46 {
		goto V
	}
	br = ac
	bs = aa
W:
	if br != 0 {
		l = n
		goto d
	}
	if bs == 0 {
		l = n
		goto d
	}
	w = bh
h:
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	E = w + 1
	bt = ae & 255
	if bt == 32 {
		w = E
		goto h
	}
	if 4294967290 < u(ae+-14) {
		w = E
		goto h
	}
	switch bt + -43 {
	case 0:
		bu = 1
		goto i
	default:
	case 2:
		goto X
	}
	bv = ae
	bw = w + 0
	bx = 1
Y:
	by = bv + -48
	if 9 < u(by) {
		ag = 0
		goto Z
	}
	af = bw + 1
	bz = by
	bA = 0
aa:
	bB = 10
	bC = bA*bB - bz
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	bD = cv + -48
	if u(bD) < u(bB) {
		af = af + 1
		bz = bD
		bA = bC
		goto aa
	}
	ag = bC
Z:
	if bx != 0 {
		goto ab
	}
	ah = ag
ac:
	if u(ah) < u(n) {
		goto ad
	}
	bE = ah
ae:
	l = bE
d:
	bF = a8 + -1
	if bF != 0 {
		a8 = bF
		n = l
		U = U + 8
		goto P
	}
	Fn52200(m, s)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if u(l) < 2147483647 {
		bL = l
		goto D
	}
	d = Fn9626(m, c+108)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = 0
	bG = Fn64572(m, cy, 65536, ai, ai)
	a = m.M
	if bG == ai {
		goto af
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8))) = 1
af:
	cz = *I(p.Add(a, u(d)))
	aj = 0
	bH = Fn64572(m, cz, 2, aj, aj)
	a = m.M
	if bH == aj {
		goto ag
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 8))) = 10813
ag:
	cA = *I(p.Add(a, u(d)))
	ak = 0
	bI = Fn64572(m, cA, 128, ak, ak)
	a = m.M
	if bI == ak {
		goto ah
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 8))) = 3858
ah:
	F = 26
ai:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[71]))), 0, 1))))
	if bJ == 47 {
		goto j
	}
	if bJ == 92 {
		goto j
	}
	al = -1
	bK = F + al
	if bK != al {
		F = bK
		goto ai
	}
	am = al
aj:
	cB = *I(p.Add(a, u(d)))
	an = 0
	ao = Fn64572(m, cB, 64, an, an)
	a = m.M
	if ao == an {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = 25 - am
	*I(p.Add(a, u(ao))) = am + 513228
ak:
	cC = *I(p.Add(a, u(d)))
	ap = 0
	aq = Fn64572(m, cC, 256, ap, ap)
	a = m.M
	if aq == ap {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4))) = 18
	*I(p.Add(a, u(aq))) = 398935
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l
	cD = Fn9627(m, d, 10813, c+96)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto am
	}
	cI = Fn9629(m, d)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
Q:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if a9 != 0 {
		goto an
	}
	be = z
	bf = 0
ao:
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	bg = bf - cq
	goto R
an:
	W = V + 1
	o = z
	X = R + 0
	t = a9
ap:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if t&255 != ba {
		A = o
		C = t
		goto e
	}
	if ba == 0 {
		A = o
		C = t
		goto e
	}
	if X == 0 {
		A = o
		C = t
		goto e
	}
	bb = 1
	bc = o + bb
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if bd != 0 {
		W = W + bb
		o = bc
		X = X + -1
		t = bd
		goto ap
	}
	A = bc
	C = 0
e:
	be = A
	bf = C & 255
	goto ao
V:
	ad = Z
	bo = aa
aq:
	bp = 1
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl+bq)), 0, 1))))
	if ct&4 != 0 {
		ad = ad + bp
		bo = bp
		goto aq
	}
	br = bq
	bs = bo
	goto W
i:
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	bv = cu
	bw = E
	bx = bu
	goto Y
X:
	bu = 0
	goto i
ab:
	ah = 0 - ag
	goto ac
ad:
	bE = n
	goto ae
j:
	am = F
	goto aj
am:
	cF = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cG = Fn9629(m, d)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	{
		m.ExcTag = u(cF)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	goto a
E:
	q = l2
	goto F
G:
	*I(p.Add(a, v(u(c))+64)) = q
	c0 = Fn9424(m, r+1, 47655, c+64)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 < 0 {
		goto b
	}
	if u(q) < 2000000001 {
		goto ar
	}
	f = Fn9626(m, c+108)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aA = 0
	bT = Fn64572(m, c3, 65536, aA, aA)
	a = m.M
	if bT == aA {
		goto as
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8))) = 2
as:
	c4 = *I(p.Add(a, u(f)))
	aB = 0
	bU = Fn64572(m, c4, 2, aB, aB)
	a = m.M
	if bU == aB {
		goto at
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8))) = 10815
at:
	c5 = *I(p.Add(a, u(f)))
	aC = 0
	bV = Fn64572(m, c5, 128, aC, aC)
	a = m.M
	if bV == aC {
		goto au
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 8))) = 3899
au:
	K = 26
av:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+i(k[71]))), 0, 1))))
	if bW == 47 {
		goto k
	}
	if bW == 92 {
		goto k
	}
	aD = -1
	bX = K + aD
	if bX != aD {
		K = bX
		goto av
	}
	aE = aD
aw:
	c6 = *I(p.Add(a, u(f)))
	aF = 0
	aG = Fn64572(m, c6, 64, aF, aF)
	a = m.M
	if aG == aF {
		goto ax
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4))) = 25 - aE
	*I(p.Add(a, u(aG))) = aE + 513228
ax:
	c7 = *I(p.Add(a, u(f)))
	aH = 0
	aI = Fn64572(m, c7, 256, aH, aH)
	a = m.M
	if aI == aH {
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4))) = 18
	*I(p.Add(a, u(aI))) = 398935
ay:
	*I(p.Add(a, v(u(c))+48)) = q
	*I(p.Add(a, v(u(c))+52)) = q ^ 2147483647
	c8 = Fn9627(m, f, 10815, c+48)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto az
	}
	dd = Fn9629(m, f)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
ar:
	aW = 0
	goto c
g:
	av = G
	goto L
O:
	cX = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cY = Fn9629(m, e)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	goto a
k:
	aE = K
	goto aw
az:
	da = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	db = Fn9629(m, f)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	{
		m.ExcTag = u(da)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	goto a
x:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 1756, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 52, 4)))
	aJ = 1098
	aK = 0
	L = -40
aA:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[19]))), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[20]))), 0, 4)))
	if aJ < aL {
		goto l
	}
	if bZ+aL <= aJ {
		goto l
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 4, 4)))
	b0 = 2
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk+(aJ-aL)<<(uint(b0)%32)+aK<<(uint(b0)%32))), 0, 4)))
	b2 = dl
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	Fn52179(m, 1098, b2, 1024, c+16)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto y
aC:
	b2 = 433701
	goto aB
l:
	b1 = L + 4
	if b1 != 0 {
		aK = bZ + aK
		L = b1
		goto aA
	}
	goto aC
f:
	dq = *I(p.Add(a, u(g)))
	aP = 0
	b6 = Fn64572(m, dq, 128, aP, aP)
	a = m.M
	if b6 == aP {
		goto aD
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 8))) = 3914
aD:
	N = 26
aE:
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+i(k[71]))), 0, 1))))
	if b7 == 47 {
		goto m
	}
	if b7 == 92 {
		goto m
	}
	aQ = -1
	b8 = N + aQ
	if b8 != aQ {
		N = b8
		goto aE
	}
	aR = aQ
aF:
	dr = *I(p.Add(a, u(g)))
	aS = 0
	aT = Fn64572(m, dr, 64, aS, aS)
	a = m.M
	if aT == aS {
		goto aG
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4))) = 25 - aR
	*I(p.Add(a, u(aT))) = aR + 513228
aG:
	ds = *I(p.Add(a, u(g)))
	aU = 0
	aV = Fn64572(m, ds, 256, aU, aU)
	a = m.M
	if aV == aU {
		goto aH
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4))) = 17
	*I(p.Add(a, u(aV))) = 399443
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	dt = Fn9627(m, g, 10905, c)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto aI
	}
	dy = Fn9629(m, g)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aW = 1
	goto c
m:
	aR = N
	goto aF
aI:
	dv = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dw = Fn9629(m, g)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto a
}
func Fn46389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, w, aX, r, aY, s, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, q, Y, Z, bc, bd, x, be, aa, bf, ab, f, bg i
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, ac, bu, bv i
	var bw, bx, ad, by, bz, L, bA, bB, ae, af, g, ag, t, ah, bC, bD i
	var bE, bF, N, bG, bH, ai, aj, h, ak, al, bI, bJ, y, am, bK, an i
	var ao, bL, bM, O, bN, bO, ap, aq, k, ar, P, as, bP, bQ, bR, bS i
	var Q, bT, bU, at, au, l, av, aw, bV, bW, z, ax, bX, ay, az, A i
	var aA, bY, aB, aC, C, aD, bZ, aE, aF, aG, b0, b1, R, b2, aH, aI i
	var T, n, aJ, aK, c, b3, b4, b5, b6, b7, b8, b9, ca, cb, D, E i
	var cc, cd, ce, cf, cg, ch, o, ci, cj, ck, U, cl, aL, cm, cn, co i
	var cp, aM, cq, cr, cs, ct, cu, cv, d, cw, cx, cy, cz, cA, cB, cC i
	var cD, aN, cE, V, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ i
	var aO, cR, W, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 i
	var c5, c6, F, c7, G, aP, c8, aQ, H, c9, da, db, dc, dd, de, df i
	var dg, dh, di, dj, dk, X, dl, aR, aS, dm, K, aT, dn, aU, aV, do i
	var dp, dq, e, dr, ds i
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bK, bX, bY, bZ, b7, cm, cu, cA, cV, c5, dn, dp, dr
	aW = m.G0
	b = aW - 144
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = w
	base.MemoryFill(m, b+28, i(0), i(40))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = aX
	*I(p.Add(a, v(u(w))+184)) = b + 24
	*I(p.Add(a, v(u(b))+20)) = 0
	r = Fn11138(m, b+96, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	s = Fn11138(m, b+72, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto i
	}
	a0 = Fn46957(m, w, r, s, b+20)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto l
	}
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a8 {
		goto m
	}
	a9 = *I(p.Add(a, u(s)))
	Fn9058(m, a9)
	a = m.M
m:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < ba {
		goto n
	}
	bb = *I(p.Add(a, u(r)))
	Fn9058(m, bb)
	a = m.M
n:
	q = 1
	if a0 != 0 {
		e = q
		goto c
	}
	Y = *I(p.Add(a, v(u(b))+20))
	if Y != 0 {
		goto o
	}
	e = 0
c:
	dr = Fn46843(m, b+24)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto e
	}
	m.G0 = b + 144
	return e
a:
	do = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dp = Fn46843(m, b+24)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto e
	}
	{
		m.ExcTag = u(do)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
e:
	return 0
i:
	a5 = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a6 {
		goto p
	}
	a7 = *I(p.Add(a, u(r)))
	Fn9058(m, a7)
	a = m.M
p:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto a
l:
	a2 = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a3 {
		goto q
	}
	a4 = *I(p.Add(a, u(s)))
	Fn9058(m, a4)
	a = m.M
q:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto i
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = 0
	Z = Fn46388(m, l0, Y, b+96)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto g
	}
	if Z != 0 {
		goto h
	}
	bd = *I(p.Add(a, v(u(b))+100))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	be = base.B2i32(x < 0)
	if x < 0 {
		goto r
	}
	aa = x
s:
	if aa == 0 {
		goto h
	}
	bf = *I(p.Add(a, v(u(b))+96))
	if x < 0 {
		goto t
	}
	ab = b + 96
u:
	f = Fn9646(m, b+72, ab)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto g
	}
	Fn22158(m, b+88, l3, f, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto v
	}
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bp {
		goto h
	}
	bq = *I(p.Add(a, u(f)))
	br = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bq, br&2147483647)
	a = m.M
h:
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < bs {
		goto w
	}
	bt = *I(p.Add(a, v(u(b))+96))
	Fn9058(m, bt)
	a = m.M
w:
	if Z != 0 {
		e = q
		goto c
	}
	ac = *I(p.Add(a, v(u(b))+20))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 232, 4)))
	bw = m.T0[bv].(func(*base.Module, i) i)(m, ac)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto j
	}
	ad = *I(p.Add(a, v(u(b))+20))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 336, 4)))
	L = m.T0[bz].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	ae = *I(p.Add(a, u(L)))
	af = ae
	g = ae
x:
	if af == bB {
		goto j
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = ag + 32
	if ag != 0 {
		goto y
	}
	ah = 0
z:
	bC = Fn46390(m, l0, ah, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		e = q
		goto c
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 144, 4)))
	N = m.T0[bF].(func(*base.Module, i) i)(m, t)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	ai = *I(p.Add(a, u(N)))
	aj = ai
	h = ai
A:
	if aj == bH {
		goto B
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ak != 0 {
		goto C
	}
	al = 0
D:
	bI = Fn46391(m, l0, al, l3)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		e = q
		goto c
	}
	y = *I(p.Add(a, v(u(N))+4))
	am = h + 4
	bK = base.B2i32(h == y)
	if h == y {
		goto E
	}
	an = am
F:
	if h == y {
		goto G
	}
	ao = am
H:
	aj = an
	h = ao
	goto A
g:
	bm = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < bn {
		goto I
	}
	bo = *I(p.Add(a, v(u(b))+96))
	Fn9058(m, bo)
	a = m.M
I:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	goto a
r:
	aa = bd
	goto s
t:
	ab = bf
	goto u
v:
	bi = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bj {
		goto J
	}
	bk = *I(p.Add(a, u(f)))
	bl = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto g
j:
	aG = *I(p.Add(a, v(u(b))+20))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 304, 4)))
	R = m.T0[b1].(func(*base.Module, i) i)(m, aG)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	aI = *I(p.Add(a, u(R)))
	T = aI
	n = aI
K:
	aJ = base.B2i32(T != aH)
	if T == aH {
		e = aJ
		goto c
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+72)) = 0
	c = aK + 32
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 32, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 100, 4)))
	dx = m.T0[b4].(func(*base.Module, i) j)(m, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	if dx != 1 {
		goto L
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 14840756, 4)))
	b7 = Fn23156(m, b+72, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
f:
	F = 0
	c7 = *I(p.Add(a, v(u(b))+76))
	G = i(*S(p.Add(a, v(u(b))+83)))
	if G < F {
		goto M
	}
	aP = G
N:
	if aP == 0 {
		aR = G
		aS = F
		goto O
	}
	c8 = *I(p.Add(a, v(u(b))+72))
	if G < 0 {
		goto P
	}
	aQ = b + 72
Q:
	H = Fn9646(m, b+96, aQ)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	Fn22158(m, b+88, l3, H, H)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto R
	}
	di = i(*S(p.Add(a, v(u(b))+107)))
	if -1 < di {
		X = F
		goto k
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	dk = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, dj, dk&2147483647)
	a = m.M
	X = F
k:
	dl = i(*B(p.Add(a, v(u(b))+83)))
	aR = dl
	aS = X
O:
	if -1 < base.I32_extend8_s(aR) {
		goto S
	}
	dm = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, dm)
	a = m.M
S:
	if aS != 0 {
		e = aJ
		goto c
	}
	K = *I(p.Add(a, v(u(R))+4))
	aT = n + 4
	dn = base.B2i32(n == K)
	if n == K {
		goto T
	}
	aU = aT
U:
	if n == K {
		goto V
	}
	aV = aT
W:
	T = aU
	n = aV
	goto K
y:
	ah = t
	goto z
B:
	bL = *I(p.Add(a, u(t)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 156, 4)))
	O = m.T0[bM].(func(*base.Module, i) i)(m, t)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	ap = *I(p.Add(a, u(O)))
	aq = ap
	k = ap
X:
	if aq == bO {
		goto Y
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	P = ar + 32
	if ar != 0 {
		goto Z
	}
	as = 0
aa:
	bP = Fn46390(m, l0, as, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		e = q
		goto c
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 144, 4)))
	Q = m.T0[bS].(func(*base.Module, i) i)(m, P)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	at = *I(p.Add(a, u(Q)))
	au = at
	l = at
ab:
	if au == bU {
		goto ac
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if av != 0 {
		goto ad
	}
	aw = 0
ae:
	bV = Fn46391(m, l0, aw, l3)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		e = q
		goto c
	}
	z = *I(p.Add(a, v(u(Q))+4))
	ax = l + 4
	bX = base.B2i32(l == z)
	if l == z {
		goto af
	}
	ay = ax
ag:
	if l == z {
		goto ah
	}
	az = ax
ai:
	au = ay
	l = az
	goto ab
C:
	al = ak + 4
	goto D
E:
	an = y
	goto F
G:
	ao = h
	goto H
Y:
	C = *I(p.Add(a, v(u(L))+4))
	aD = g + 4
	bZ = base.B2i32(g == C)
	if g == C {
		goto aj
	}
	aE = aD
ak:
	if g == C {
		goto al
	}
	aF = aD
am:
	af = aE
	g = aF
	goto x
Z:
	as = P
	goto aa
ac:
	A = *I(p.Add(a, v(u(O))+4))
	aA = k + 4
	bY = base.B2i32(k == A)
	if k == A {
		goto an
	}
	aB = aA
ao:
	if k == A {
		goto ap
	}
	aC = aA
aq:
	aq = aB
	k = aC
	goto X
ad:
	aw = av + 4
	goto ae
af:
	ay = z
	goto ag
ah:
	az = l
	goto ai
an:
	aB = A
	goto ao
ap:
	aC = k
	goto aq
aj:
	aE = C
	goto ak
al:
	aF = g
	goto am
b:
	df = i(m.ExcTag)
	dF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dg = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < dg {
		goto ar
	}
	dh = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, dh)
	a = m.M
ar:
	{
		m.ExcTag = u(df)
		m.ExcVals[0] = v(dF)
		m.ExcPending = 1
	}
	goto a
L:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 100, 4)))
	dy = m.T0[ca].(func(*base.Module, i) j)(m, c)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if dy == -1 {
		goto as
	}
	D = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(b))+96)) = D
	E = 0
	base.MemoryFill(m, b+100, i(0), i(40))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	*I(p.Add(a, v(u(D))+184)) = b + 96
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = cc
	cd = *I(p.Add(a, u(c)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 100, 4)))
	dz = m.T0[ce].(func(*base.Module, i) j)(m, c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		d = E
		goto d
	}
	cg = Fn46966(m, D, dz, b+88)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		d = E
		goto d
	}
	if cg != 0 {
		aL = E
		goto at
	}
	o = *I(p.Add(a, v(u(b))+88))
	if o != 0 {
		goto au
	}
	ci = *I(p.Add(a, u(c)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 100, 4)))
	dA = m.T0[cj].(func(*base.Module, i) j)(m, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		d = E
		goto d
	}
	U = 0
	*J(p.Add(a, u(b))) = dA
	Fn52178(m, 3508, U, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		d = U
		goto d
	}
	aL = U
at:
	cm = Fn46843(m, b+96)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		d = aL
		goto d
	}
	X = 1
	goto k
av:
	c2 = *I(p.Add(a, u(o)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 8, 4)))
	m.T0[c3].(func(*base.Module, i))(m, o)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto e
	}
	c5 = Fn46843(m, b+96)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	goto f
as:
	cC = *I(p.Add(a, u(c)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 68, 4)))
	aN = m.T0[cD].(func(*base.Module, i) i)(m, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	V = Fn11138(m, b+96, 439765)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 40, 4)))
	cI = m.T0[cH].(func(*base.Module, i, i) i)(m, aN, V)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto aw
	}
	cN = i(*S(p.Add(a, v(u(b))+107)))
	if -1 < cN {
		goto ax
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Fn9058(m, cO)
	a = m.M
ax:
	if cI == 0 {
		goto f
	}
	cP = *I(p.Add(a, u(c)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 68, 4)))
	aO = m.T0[cQ].(func(*base.Module, i) i)(m, c)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	W = Fn11138(m, b+96, 439765)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 52, 4)))
	cV = m.T0[cU].(func(*base.Module, i, i, i) i)(m, aO, W, b+72)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto ay
	}
	c0 = i(*S(p.Add(a, v(u(b))+107)))
	if -1 < c0 {
		goto f
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9058(m, c1)
	a = m.M
	goto f
d:
	cw = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d == 0 {
		goto az
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 8, 4)))
	m.T0[cy].(func(*base.Module, i))(m, d)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto e
	}
az:
	cA = Fn46843(m, b+96)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	goto b
au:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co+-48)), 0, 4)))
	aM = o + cp
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 20, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, aM)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		d = o
		goto d
	}
	cu = Fn12400(m, b+72, cs)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		d = o
		goto d
	}
	goto av
aw:
	cK = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < cL {
		goto aA
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Fn9058(m, cM)
	a = m.M
aA:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	goto b
ay:
	cX = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < cY {
		goto aB
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9058(m, cZ)
	a = m.M
aB:
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto b
M:
	aP = c7
	goto N
P:
	aQ = c8
	goto Q
R:
	db = i(m.ExcTag)
	dE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dc = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 107, 1))))
	if -1 < dc {
		goto aC
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	de = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, dd, de&2147483647)
	a = m.M
aC:
	{
		m.ExcTag = u(db)
		m.ExcVals[0] = v(dE)
		m.ExcPending = 1
	}
	goto b
T:
	aU = K
	goto U
V:
	aV = n
	goto W
}
func Fn48326(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, b, c, Q, g, R, T, U, V, W, X, Y, Z, h, aa, k i
	var ab, d, e, f, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, l i
	var an, ao, n, ap, H, aq, N, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, o, aI, q, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, r, aV, s, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, a7, t, a8, w, a9, ba, bb, bc, bd, be, bf i
	var bg, bh, bi, bj, bk, x, bl, y, bm, bn, bo, bp, bq, br, bs, bt i
	var bu, bv, bw, bx, z, by, A, bz, K, L, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, B, bL, C, bM, bN, bO, bP, bQ, bR, bS, bT i
	var bU, bV, bW, bX, D, bY, E, bZ, b0, b1, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, F, cb, G, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var O, cm, cn, co, cp, cq, cr, cs, ct i
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ j
	var cK, cL, cM, cN, cO, cP, cQ, cR j
	_, _, _, _ = T, cl, co, cp
	P = m.G0
	b = P - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0, 11041696)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = 11041628
	*I(p.Add(a, u(c))) = 11041504
	g = Fn11138(m, b+100, 113376)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn12400(m, c+24, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto n
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Y {
		goto o
	}
	Z = *I(p.Add(a, u(g)))
	Fn9058(m, Z)
	a = m.M
o:
	h = Fn11138(m, b+100, 967009)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = Fn11138(m, b+88, 778036)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	d = c + 8
	e = c + 48
	f = c + 60
	Fn46625(m, d, 0, h, k, e, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto p
	}
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aj {
		goto q
	}
	ak = *I(p.Add(a, u(k)))
	Fn9058(m, ak)
	a = m.M
q:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < al {
		goto r
	}
	am = *I(p.Add(a, u(h)))
	Fn9058(m, am)
	a = m.M
r:
	l = Fn11138(m, b+100, 930682)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, 20, 16043876, 4)))
	n = Fn11138(m, b+60, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	H = Fn12957(m, n, 0, 1534093, 34)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	N = H + 8
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = ar
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = cx
	*J(p.Add(a, u(H))) = 0
	*I(p.Add(a, u(N))) = 0
	Fn46625(m, d, 1, l, b+72, e, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto s
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < aC {
		goto t
	}
	aD = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, aD)
	a = m.M
t:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aE {
		goto u
	}
	aF = *I(p.Add(a, u(n)))
	Fn9058(m, aF)
	a = m.M
u:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aG {
		goto v
	}
	aH = *I(p.Add(a, u(l)))
	Fn9058(m, aH)
	a = m.M
v:
	o = Fn11138(m, b+100, 965979)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = Fn11138(m, b+48, 872204)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	Fn46625(m, d, 2, o, q, e, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto w
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aR {
		goto x
	}
	aS = *I(p.Add(a, u(q)))
	Fn9058(m, aS)
	a = m.M
x:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aT {
		goto y
	}
	aU = *I(p.Add(a, u(o)))
	Fn9058(m, aU)
	a = m.M
y:
	r = Fn11138(m, b+100, 777348)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	s = Fn11138(m, b+36, 870516)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto g
	}
	Fn46625(m, d, 3, r, s, e, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto z
	}
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a4 {
		goto A
	}
	a5 = *I(p.Add(a, u(s)))
	Fn9058(m, a5)
	a = m.M
A:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a6 {
		goto B
	}
	a7 = *I(p.Add(a, u(r)))
	Fn9058(m, a7)
	a = m.M
B:
	t = Fn11138(m, b+100, 887458)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = Fn11138(m, b+24, 872737)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto h
	}
	Fn46625(m, d, 4, t, w, e, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto C
	}
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bh {
		goto D
	}
	bi = *I(p.Add(a, u(w)))
	Fn9058(m, bi)
	a = m.M
D:
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bj {
		goto E
	}
	bk = *I(p.Add(a, u(t)))
	Fn9058(m, bk)
	a = m.M
E:
	x = Fn11138(m, b+100, 798041)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	y = Fn11138(m, b+12, 766470)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto i
	}
	Fn46625(m, d, 5, x, y, e, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto F
	}
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bu {
		goto G
	}
	bv = *I(p.Add(a, u(y)))
	Fn9058(m, bv)
	a = m.M
G:
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bw {
		goto H
	}
	bx = *I(p.Add(a, u(x)))
	Fn9058(m, bx)
	a = m.M
H:
	z = Fn11138(m, b+100, 966515)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	A = Fn11138(m, b+60, 1439473)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto j
	}
	K = c + 72
	L = c + 84
	Fn46625(m, d, 0, z, A, K, L)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto I
	}
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bH {
		goto J
	}
	bI = *I(p.Add(a, u(A)))
	Fn9058(m, bI)
	a = m.M
J:
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bJ {
		goto K
	}
	bK = *I(p.Add(a, u(z)))
	Fn9058(m, bK)
	a = m.M
K:
	B = Fn11138(m, b+100, 929505)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	C = Fn11138(m, b+60, 1433302)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto k
	}
	Fn46625(m, d, 1, B, C, K, L)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto L
	}
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bU {
		goto M
	}
	bV = *I(p.Add(a, u(C)))
	Fn9058(m, bV)
	a = m.M
M:
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bW {
		goto N
	}
	bX = *I(p.Add(a, u(B)))
	Fn9058(m, bX)
	a = m.M
N:
	D = Fn11138(m, b+100, 965925)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	E = Fn11138(m, b+60, 1437186)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto l
	}
	Fn46625(m, d, 2, D, E, K, L)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto O
	}
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b7 {
		goto P
	}
	b8 = *I(p.Add(a, u(E)))
	Fn9058(m, b8)
	a = m.M
P:
	b9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b9 {
		goto Q
	}
	ca = *I(p.Add(a, u(D)))
	Fn9058(m, ca)
	a = m.M
Q:
	F = Fn11138(m, b+100, 965955)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	G = Fn11138(m, b+60, 1438423)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto m
	}
	Fn46625(m, d, 0, F, G, c+96, c+108)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto R
	}
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cq {
		goto S
	}
	cr = *I(p.Add(a, u(G)))
	Fn9058(m, cr)
	a = m.M
S:
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cs {
		goto T
	}
	ct = *I(p.Add(a, u(F)))
	Fn9058(m, ct)
	a = m.M
T:
	m.G0 = b + 112
	return c
b:
	return 0
a:
	ck = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cl = 11041692
	O = *I(p.Add(a, base.MemoryEA(m, 11041692, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = O
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(O+-60)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, 11041692, 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+cm)), 0, 4))) = cn
	co = Fn46627(m, c+160)
	a = m.M
	cp = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto b
n:
	V = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < W {
		goto U
	}
	X = *I(p.Add(a, u(g)))
	Fn9058(m, X)
	a = m.M
U:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
c:
	ag = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ah {
		goto V
	}
	ai = *I(p.Add(a, u(h)))
	Fn9058(m, ai)
	a = m.M
V:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
p:
	ad = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ae {
		goto W
	}
	af = *I(p.Add(a, u(k)))
	Fn9058(m, af)
	a = m.M
W:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto c
d:
	az = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aA {
		goto X
	}
	aB = *I(p.Add(a, u(l)))
	Fn9058(m, aB)
	a = m.M
X:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
e:
	aw = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ax {
		goto Y
	}
	ay = *I(p.Add(a, u(n)))
	Fn9058(m, ay)
	a = m.M
Y:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto d
s:
	at = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < au {
		goto Z
	}
	av = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, av)
	a = m.M
Z:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto e
f:
	aO = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aP {
		goto aa
	}
	aQ = *I(p.Add(a, u(o)))
	Fn9058(m, aQ)
	a = m.M
aa:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
w:
	aL = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aM {
		goto ab
	}
	aN = *I(p.Add(a, u(q)))
	Fn9058(m, aN)
	a = m.M
ab:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto f
g:
	a1 = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a2 {
		goto ac
	}
	a3 = *I(p.Add(a, u(r)))
	Fn9058(m, a3)
	a = m.M
ac:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto a
z:
	aY = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aZ {
		goto ad
	}
	a0 = *I(p.Add(a, u(s)))
	Fn9058(m, a0)
	a = m.M
ad:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto g
h:
	be = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bf {
		goto ae
	}
	bg = *I(p.Add(a, u(t)))
	Fn9058(m, bg)
	a = m.M
ae:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto a
C:
	bb = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bc {
		goto af
	}
	bd = *I(p.Add(a, u(w)))
	Fn9058(m, bd)
	a = m.M
af:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto h
i:
	br = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bs {
		goto ag
	}
	bt = *I(p.Add(a, u(x)))
	Fn9058(m, bt)
	a = m.M
ag:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
F:
	bo = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bp {
		goto ah
	}
	bq = *I(p.Add(a, u(y)))
	Fn9058(m, bq)
	a = m.M
ah:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto i
j:
	bE = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bF {
		goto ai
	}
	bG = *I(p.Add(a, u(z)))
	Fn9058(m, bG)
	a = m.M
ai:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
I:
	bB = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bC {
		goto aj
	}
	bD = *I(p.Add(a, u(A)))
	Fn9058(m, bD)
	a = m.M
aj:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto j
k:
	bR = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bS {
		goto ak
	}
	bT = *I(p.Add(a, u(B)))
	Fn9058(m, bT)
	a = m.M
ak:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto a
L:
	bO = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bP {
		goto al
	}
	bQ = *I(p.Add(a, u(C)))
	Fn9058(m, bQ)
	a = m.M
al:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto k
l:
	b4 = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b5 {
		goto am
	}
	b6 = *I(p.Add(a, u(D)))
	Fn9058(m, b6)
	a = m.M
am:
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
O:
	b1 = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b2 {
		goto an
	}
	b3 = *I(p.Add(a, u(E)))
	Fn9058(m, b3)
	a = m.M
an:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto l
m:
	ch = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < ci {
		goto ao
	}
	cj = *I(p.Add(a, u(F)))
	Fn9058(m, cj)
	a = m.M
ao:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
R:
	ce = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cf {
		goto ap
	}
	cg = *I(p.Add(a, u(G)))
	Fn9058(m, cg)
	a = m.M
ap:
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto m
}
func Fn48443(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, b, c, R, g, T, U, V, W, X, Y, Z, aa, h, ab, k i
	var ac, d, e, f, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, l i
	var ao, n, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, o, aB i
	var q, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, r, aO, s i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1, w, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, x, be, y, bf, bg i
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, z, br, A, bs, K, L i
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, B, bE, C, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, D, bR, E, bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, F, b4, G, b5, N, O, b6 i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, H, ch, J, ci, cj, ck i
	var cl, cm, cn, co, cp, cq, cr, P, cs, ct, cu, cv, cw, cx, cy, cz i
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP j
	var cQ, cR, cS, cT, cU, cV, cW, cX j
	_, _, _, _ = U, cr, cu, cv
	Q = m.G0
	b = Q - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0, 11047244)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11047184
	g = Fn11138(m, b+84, 425546)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn12400(m, c+24, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto n
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Z {
		goto o
	}
	aa = *I(p.Add(a, u(g)))
	Fn9058(m, aa)
	a = m.M
o:
	h = Fn11138(m, b+84, 964634)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = Fn11138(m, b+72, 871974)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	d = c + 8
	e = c + 48
	f = c + 60
	Fn46625(m, d, 0, h, k, e, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto p
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ak {
		goto q
	}
	al = *I(p.Add(a, u(k)))
	Fn9058(m, al)
	a = m.M
q:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < am {
		goto r
	}
	an = *I(p.Add(a, u(h)))
	Fn9058(m, an)
	a = m.M
r:
	l = Fn11138(m, b+84, 848135)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = Fn11138(m, b+60, 872698)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	Fn46625(m, d, 1, l, n, e, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto s
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ax {
		goto t
	}
	ay = *I(p.Add(a, u(n)))
	Fn9058(m, ay)
	a = m.M
t:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < az {
		goto u
	}
	aA = *I(p.Add(a, u(l)))
	Fn9058(m, aA)
	a = m.M
u:
	o = Fn11138(m, b+84, 966457)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	q = Fn11138(m, b+48, 872344)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	Fn46625(m, d, 2, o, q, e, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto v
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aK {
		goto w
	}
	aL = *I(p.Add(a, u(q)))
	Fn9058(m, aL)
	a = m.M
w:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aM {
		goto x
	}
	aN = *I(p.Add(a, u(o)))
	Fn9058(m, aN)
	a = m.M
x:
	r = Fn11138(m, b+84, 888146)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	s = Fn11138(m, b+36, 984171)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	Fn46625(m, d, 3, r, s, e, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto y
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aX {
		goto z
	}
	aY = *I(p.Add(a, u(s)))
	Fn9058(m, aY)
	a = m.M
z:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aZ {
		goto A
	}
	a0 = *I(p.Add(a, u(r)))
	Fn9058(m, a0)
	a = m.M
A:
	t = Fn11138(m, b+84, 831168)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	w = Fn11138(m, b+24, 874278)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto g
	}
	Fn46625(m, d, 4, t, w, e, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto B
	}
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < ba {
		goto C
	}
	bb = *I(p.Add(a, u(w)))
	Fn9058(m, bb)
	a = m.M
C:
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bc {
		goto D
	}
	bd = *I(p.Add(a, u(t)))
	Fn9058(m, bd)
	a = m.M
D:
	x = Fn11138(m, b+84, 862112)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	y = Fn11138(m, b+12, 871450)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto h
	}
	Fn46625(m, d, 5, x, y, e, f)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto E
	}
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bn {
		goto F
	}
	bo = *I(p.Add(a, u(y)))
	Fn9058(m, bo)
	a = m.M
F:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bp {
		goto G
	}
	bq = *I(p.Add(a, u(x)))
	Fn9058(m, bq)
	a = m.M
G:
	z = Fn11138(m, b+84, 848199)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	A = Fn11138(m, b, 1427221)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto i
	}
	K = c + 72
	L = c + 84
	Fn46625(m, d, 0, z, A, K, L)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto H
	}
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bA {
		goto I
	}
	bB = *I(p.Add(a, u(A)))
	Fn9058(m, bB)
	a = m.M
I:
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bC {
		goto J
	}
	bD = *I(p.Add(a, u(z)))
	Fn9058(m, bD)
	a = m.M
J:
	B = Fn11138(m, b+84, 862125)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	C = Fn11138(m, b, 1428514)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto j
	}
	Fn46625(m, d, 1, B, C, K, L)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto K
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bN {
		goto L
	}
	bO = *I(p.Add(a, u(C)))
	Fn9058(m, bO)
	a = m.M
L:
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bP {
		goto M
	}
	bQ = *I(p.Add(a, u(B)))
	Fn9058(m, bQ)
	a = m.M
M:
	D = Fn11138(m, b+84, 966426)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	E = Fn11138(m, b, 1437386)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto k
	}
	Fn46625(m, d, 2, D, E, K, L)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto N
	}
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < b0 {
		goto O
	}
	b1 = *I(p.Add(a, u(E)))
	Fn9058(m, b1)
	a = m.M
O:
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b2 {
		goto P
	}
	b3 = *I(p.Add(a, u(D)))
	Fn9058(m, b3)
	a = m.M
P:
	F = Fn11138(m, b+84, 964622)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	G = Fn11138(m, b, 1439099)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto l
	}
	N = c + 96
	O = c + 108
	Fn46625(m, d, 0, F, G, N, O)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto Q
	}
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < cd {
		goto R
	}
	ce = *I(p.Add(a, u(G)))
	Fn9058(m, ce)
	a = m.M
R:
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cf {
		goto S
	}
	cg = *I(p.Add(a, u(F)))
	Fn9058(m, cg)
	a = m.M
S:
	H = Fn11138(m, b+84, 966444)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	J = Fn11138(m, b, 1438823)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto m
	}
	Fn46625(m, d, 1, H, J, N, O)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto T
	}
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(J)), 11, 1))))
	if -1 < cw {
		goto U
	}
	cx = *I(p.Add(a, u(J)))
	Fn9058(m, cx)
	a = m.M
U:
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < cy {
		goto V
	}
	cz = *I(p.Add(a, u(H)))
	Fn9058(m, cz)
	a = m.M
V:
	m.G0 = b + 96
	return c
b:
	return 0
a:
	cq = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cr = 11047244
	P = *I(p.Add(a, base.MemoryEA(m, 11047244, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = P
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(P+-60)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, 11047244, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+cs)), 0, 4))) = ct
	cu = Fn46627(m, c+160)
	a = m.M
	cv = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto b
n:
	W = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < X {
		goto W
	}
	Y = *I(p.Add(a, u(g)))
	Fn9058(m, Y)
	a = m.M
W:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
c:
	ah = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ai {
		goto X
	}
	aj = *I(p.Add(a, u(h)))
	Fn9058(m, aj)
	a = m.M
X:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
p:
	ae = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < af {
		goto Y
	}
	ag = *I(p.Add(a, u(k)))
	Fn9058(m, ag)
	a = m.M
Y:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto c
d:
	au = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < av {
		goto Z
	}
	aw = *I(p.Add(a, u(l)))
	Fn9058(m, aw)
	a = m.M
Z:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto a
s:
	ar = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < as {
		goto aa
	}
	at = *I(p.Add(a, u(n)))
	Fn9058(m, at)
	a = m.M
aa:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto d
e:
	aH = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aI {
		goto ab
	}
	aJ = *I(p.Add(a, u(o)))
	Fn9058(m, aJ)
	a = m.M
ab:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto a
v:
	aE = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aF {
		goto ac
	}
	aG = *I(p.Add(a, u(q)))
	Fn9058(m, aG)
	a = m.M
ac:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto e
f:
	aU = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aV {
		goto ad
	}
	aW = *I(p.Add(a, u(r)))
	Fn9058(m, aW)
	a = m.M
ad:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
y:
	aR = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aS {
		goto ae
	}
	aT = *I(p.Add(a, u(s)))
	Fn9058(m, aT)
	a = m.M
ae:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto f
g:
	a7 = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a8 {
		goto af
	}
	a9 = *I(p.Add(a, u(t)))
	Fn9058(m, a9)
	a = m.M
af:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
B:
	a4 = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < a5 {
		goto ag
	}
	a6 = *I(p.Add(a, u(w)))
	Fn9058(m, a6)
	a = m.M
ag:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto g
h:
	bk = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bl {
		goto ah
	}
	bm = *I(p.Add(a, u(x)))
	Fn9058(m, bm)
	a = m.M
ah:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto a
E:
	bh = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bi {
		goto ai
	}
	bj = *I(p.Add(a, u(y)))
	Fn9058(m, bj)
	a = m.M
ai:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto h
i:
	bx = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < by {
		goto aj
	}
	bz = *I(p.Add(a, u(z)))
	Fn9058(m, bz)
	a = m.M
aj:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
H:
	bu = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bv {
		goto ak
	}
	bw = *I(p.Add(a, u(A)))
	Fn9058(m, bw)
	a = m.M
ak:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto i
j:
	bK = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if -1 < bL {
		goto al
	}
	bM = *I(p.Add(a, u(B)))
	Fn9058(m, bM)
	a = m.M
al:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
K:
	bH = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bI {
		goto am
	}
	bJ = *I(p.Add(a, u(C)))
	Fn9058(m, bJ)
	a = m.M
am:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto j
k:
	bX = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < bY {
		goto an
	}
	bZ = *I(p.Add(a, u(D)))
	Fn9058(m, bZ)
	a = m.M
an:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto a
N:
	bU = i(m.ExcTag)
	cR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < bV {
		goto ao
	}
	bW = *I(p.Add(a, u(E)))
	Fn9058(m, bW)
	a = m.M
ao:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cR)
		m.ExcPending = 1
	}
	goto k
l:
	ca = i(m.ExcTag)
	cU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if -1 < cb {
		goto ap
	}
	cc = *I(p.Add(a, u(F)))
	Fn9058(m, cc)
	a = m.M
ap:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cU)
		m.ExcPending = 1
	}
	goto a
Q:
	b7 = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < b8 {
		goto aq
	}
	b9 = *I(p.Add(a, u(G)))
	Fn9058(m, b9)
	a = m.M
aq:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto l
m:
	cn = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	if -1 < co {
		goto ar
	}
	cp = *I(p.Add(a, u(H)))
	Fn9058(m, cp)
	a = m.M
ar:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
T:
	ck = i(m.ExcTag)
	cV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(J)), 11, 1))))
	if -1 < cl {
		goto as
	}
	cm = *I(p.Add(a, u(J)))
	Fn9058(m, cm)
	a = m.M
as:
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(cV)
		m.ExcPending = 1
	}
	goto m
}
func Fn52933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, c, aY, r, aZ, L, a0, a1, a2, a3, ad, A, a4, a5, a6, ae i
	var af, a7, a8, d, N, a9, ba, ag, bb, bc, ah, ai, O, aj, ak, al i
	var bd, P, C, be, Q, am, s, an, D, ao, t, bf, ap, bg, bh, aq i
	var bi, bj, bk, bl, bm, g, bn, n, bo, bp, bq, ar, as, at, R, br i
	var bs, au, bt, bu, bv, w, av, aw, ax, bw, E, F, ay, bx, by, bz i
	var az, bA, aA, S, bB, bC, x, bD, bE, T, aB, aC, bF, aD, bG, bH i
	var bI, bJ, bK, bL, o, bM, bN, bO, bP, bQ, bR, aE, bS, V, bT, bU i
	var bV, bW, bX, bY, q, W, G, aF, bZ, b0, b1, aG, b2, aH, X, b3 i
	var b4, y, z, b5, b6, aI, b7, Y, b8, f, b9, ca, cb, cc, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, Z, aJ, aK, aL, cq i
	var aa, K, cr, ab, aM, aN, cs, e, ct, cu, cv, cw, cx i
	var aO, cy, l, aP, aQ, aR, aS, aT, aU, aV, cz, cA, ac, aW, cB, cC j
	_, _, _ = a2, bk, b8
	aX = m.G0
	c = aX - 48
	m.G0 = c
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	Fn52818(m, r, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto h
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(64), 4)))))
	if L == 0 {
		goto j
	}
	if L == 1 {
		goto n
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 1))))
	if a0&1 == 0 {
		goto j
	}
n:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	a2 = Fn52900(m, L, a1, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ad = 149
	A = *I(p.Add(a, v(u(l0))+508))
	if A == 0 {
		e = ad
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4584, 4)))
	if a4 == 0 {
		goto o
	}
	a5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 6325, 1))) = b(a5)
o:
	a6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 6324, 1))) = b(a6)
	e = ad
b:
	Fn52819(m, r)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto p
	}
	m.G0 = c + 48
	return e
h:
	return 0
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cv = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, r)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto q
	}
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto h
j:
	ae = *I(p.Add(a, v(u(l0))+284))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	a7 = *I(p.Add(a, v(u(l0))+504))
	if af == a7 {
		goto r
	}
	Fn58989(m, 84581, 518332, 11369)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto i
r:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if N != 0 {
		goto s
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if a9 != 0 {
		goto t
	}
	an = 0
u:
	D = an
v:
	ao = 137
	if D == 0 {
		e = ao
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+504))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 1))))
	if bf&8 == 0 {
		goto w
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 104, 8))) = aO
	ap = 0
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 198, 1))))
	if bg != 1 {
		e = ap
		goto b
	}
	bh = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 212, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 32, 4)))
	bk = m.T0[bj].(func(*base.Module, i, j, i) i)(m, aq, aO, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = ap
	goto b
e:
	*I(p.Add(a, u(d))) = s
	an = s
	goto u
s:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if aj != al {
		goto x
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	P = N
y:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	if C != bd {
		goto z
	}
	s = 0
	goto e
t:
	Fn55822(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = bc
	ai = 0
A:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if O != bb {
		ah = O
		ai = O
		goto A
	}
	s = ai
	goto e
x:
	Q = aj
B:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if am != al {
		Q = am
		goto B
	}
	s = Q
	goto e
z:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if P == be {
		P = C
		goto y
	}
	s = C
	goto e
C:
	*I(p.Add(a, u(d))) = 0
	e = ao
	goto b
w:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 96, 4)))
	if g != 0 {
		goto D
	}
	Fn58989(m, 205156, 518332, 11417)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto i
D:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 84, 4)))
	*I(p.Add(a, v(u(t))+8)) = g
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = cy
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if bo&8380416 == 8192 {
		goto E
	}
	Fn58989(m, 1076574, 518332, 11326)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto i
E:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	ar = 10
	as = 1023
	at = i(u(bq)>>(uint(ar)%32)) & as
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(at)
	*H(p.Add(a, v(u(n))+2)) = h(at)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	br = *I(p.Add(a, v(u(g))+40))
	Fn53946(m, n, g, i(u(br)>>(uint(ar)%32))&as)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4))) = 8
	au = 0
	*B(p.Add(a, v(u(R))+4)) = b(au)
	bt = 1
	*H(p.Add(a, v(u(n))+4)) = h(bt)
	*I(p.Add(a, u(R))) = c + 32
	l = *J(p.Add(a, v(u(c))+32))
	aP = 56
	aQ = 65280
	aR = 40
	aS = 16711680
	aT = 24
	aU = 4278190080
	aV = 8
	*J(p.Add(a, v(u(c))+32)) = l<<(uint(aP)%64) | l&aQ<<(uint(aR)%64) | (l&aS<<(uint(aT)%64) | l&aU<<(uint(aV)%64)) | (j(v(l)>>(uint(aV)%64))&aU | j(v(l)>>(uint(aT)%64))&aS | (j(v(l)>>(uint(aR)%64))&aQ | j(v(l)>>(uint(aP)%64))))
	bu = i(*H(p.Add(a, v(u(g))+41)))
	if bu&4088 == au {
		goto F
	}
	bv = *I(p.Add(a, v(u(n))+8))
	w = bv + 28
	av = 1
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = -1
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+-4)), 0, 1))) = b(aw)
	*I(p.Add(a, base.MemoryEA(m, v(u(w+-8)), 0, 4))) = aw
	ax = av + 1
	bw = *I(p.Add(a, v(u(g))+40))
	if u(ax) < u(i(u(bw)>>10)&1023) {
		w = w + 20
		av = ax
		goto G
	}
F:
	E = *I(p.Add(a, v(u(l0))+504))
	F = 1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 49, 1))))
	if bx&128 != 0 {
		x = F
		goto f
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 412, 1))))
	if by != 0 {
		x = F
		goto f
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 264, 4)))
	if az != 0 {
		S = az
		goto H
	}
	bA = m.G1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(bA+384)), 0, 4)))
	if aA == 0 {
		goto I
	}
	S = aA
H:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 5848, 4)))
	if bB != 0 {
		x = F
		goto f
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 6048, 1))))
	if bC != 0 {
		x = F
		goto f
	}
I:
	x = 0
f:
	if x != 0 {
		goto c
	}
	bD = 0
	bE = *I(p.Add(a, base.MemoryEA(m, 0, 18426996, 4)))
	if bE == bD {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 240, 4)))
	if aB == 0 {
		goto J
	}
	*I(p.Add(a, v(u(T))+240)) = aB + -1
c:
	V = *I(p.Add(a, v(u(l0))+504))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 49, 1))))
	if bU&128 != 0 {
		goto K
	}
	bV = Fn58354(m, l1, 2, V, 1, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	q = bV
L:
	W = *I(p.Add(a, v(u(l0))+504))
	G = 1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 49, 1))))
	if bZ&128 != 0 {
		y = G
		goto g
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 412, 1))))
	if b0 != 0 {
		y = G
		goto g
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 264, 4)))
	if aG != 0 {
		X = aG
		goto M
	}
	b2 = m.G1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b2+384)), 0, 4)))
	if aH == 0 {
		goto N
	}
	X = aH
M:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 5848, 4)))
	if b3 != 0 {
		y = G
		goto g
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 6048, 1))))
	if b4 != 0 {
		y = G
		goto g
	}
N:
	y = 0
g:
	if y != 0 {
		f = q
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 239, 1))))
	if b5 != 1 {
		f = q
		goto d
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 240, 4)))
	if b6 != 0 {
		f = q
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 264, 4)))
	if aI == 0 {
		goto O
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 6321, 1))))
	if b7 != 0 {
		f = q
		goto d
	}
O:
	Y = 0
	*B(p.Add(a, v(u(z))+239)) = b(Y)
	*I(p.Add(a, v(u(z))+240)) = Y
	b8 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, Y, i(18426988), 4))), base.Ui32(i(1))))
	f = q
d:
	if f == 1500 {
		goto P
	}
	switch f + -43 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if f == 10 {
		goto S
	}
	if f == 1502 {
		goto T
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	ca = Fn52799(m, f, 0, b9)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e = ca
	goto b
J:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 264, 4)))
	if aC == 0 {
		goto k
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 6321, 1))))
	if bF == 0 {
		goto k
	}
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18459620, 4)))
	cz = Fn7923(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	bI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bH, i(18426988), 4)))))
	bJ = *I(p.Add(a, k[72]))
	if bI < bJ {
		goto c
	}
U:
	cA = Fn7923(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aD == 0 {
		goto c
	}
	if base.I64_extend_i32_u(aD)*1000000 < cA-cz {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 2000000
	bL = m.G0
	o = bL - 16
	m.G0 = o
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	if ac < 1 {
		goto l
	}
	aW = base.I64_div_u_s(ac, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = aW
	cB = aW*3294967296 + ac
	*U(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = u(cB)
	bM = m.G1
V:
	bN = Fn9094(m, o, o)
	a = m.M
	if bN != -1 {
		goto l
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bM+28)), 0, 4)))
	if bO == 27 {
		goto V
	}
l:
	m.G0 = o + 16
	bP = 0
	bQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bP, i(18426988), 4)))))
	bR = *I(p.Add(a, k[72]))
	if bR <= bQ {
		goto U
	}
	goto c
k:
	aE = Fn58481(m, E)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if aE != 10 {
		f = aE
		goto d
	}
	goto c
K:
	bX = Fn58349(m, l1, 2, V, 1, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	q = bX
	goto L
P:
	Z = *I(p.Add(a, u(d)))
	if Z == 0 {
		goto m
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if aJ != aL {
		goto W
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	aa = Z
X:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	if K == cq {
		goto m
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if aa == cr {
		aa = K
		goto X
	}
	aN = K
Y:
	*I(p.Add(a, u(d))) = aN
	cs = *I(p.Add(a, u(d)))
	D = cs
	goto v
S:
	e = 0
	goto b
T:
	e = 137
	goto b
R:
	cj = *I(p.Add(a, v(u(l0))+504))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 12, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 264, 4)))
	cm = *I(p.Add(a, v(u(l0))+8))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 204, 4)))
	*I(p.Add(a, v(u(c))+16)) = co
	Fn52877(m, cl, 2, 1812, c+16)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	e = 197
	goto b
Q:
	cc = *I(p.Add(a, v(u(l0))+504))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 12, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 264, 4)))
	cf = *I(p.Add(a, v(u(l0))+8))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 204, 4)))
	*I(p.Add(a, u(c))) = ch
	Fn52877(m, ce, 2, 1814, c)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	e = 155
	goto b
m:
	goto C
W:
	ab = aJ
Z:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if aM != aL {
		ab = aM
		goto Z
	}
	aN = ab
	goto Y
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aZ, b, ac, a0, a1, a2, a3, D, k, a4, l, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, E, bo i
	var ad, ae, c, af, f, ag, d, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var F, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ah, bK, bL i
	var n, bM, bN, o, bO, ai, bP, aj, bQ, bR, bS, bT, bU, bV, bW, bX i
	var bY, bZ, b0, b1, b2, b3, ak, b4, b5, al, b6, b7, q, b8, b9, r i
	var ca, am, cb, an, G, H, ao, ap, aq, ar, as, at, cc, K, au, g i
	var cd, ce, av, cf, cg, s, ch, aw, t, ci, w, cj, ax, ck, cl, cm i
	var ay, L, N, O, az, aA, aB, aC, aD, P, cn, aE, e, aF, aG, co i
	var cp, cq, aH, cr, cs, Q, ct, cu, cv, aI, cw, cx, cy, cz, cA, cB i
	var aJ, cC, cD, R, cE, cF, cG, aK, cH, T, cI, cJ, cK, aL, cL, cM i
	var cN, cO, cP, cQ, cR, aM, cS, cT, x, cU, cV, y, cW, aN, cX, aO i
	var cY, cZ, c0, c1, c2, c3, c4, U, c5, c6, V, c7, W, c8, c9, da i
	var db, dc, dd, de, df, X, dg, dh, di, dj, dk, dl, dm, dn, do, dp i
	var dq, dr, ds, dt, du, dv, aP, Y, dw, dx, dy, dz, dA, dB, dC, dD i
	var dE, dF, Z, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS i
	var dT, dU, dV, dW, dX, z, aa, dY, dZ, d0, d1, d2, d3, d4, d5, ab i
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el i
	var A, aQ, C, em, aR, aS, aT, h i
	var aU, aV, en, eo, ep, eq, er, es, et, eu, ev, ew, aW, ex, ey, ez j
	var eA, eB, eC, eD, eE, eF, aX, aY, eG, eH, eI j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5, a7, a9, be, bh, bj, bz, bE, bG, bO, bQ, bS, bX, b0, b2, ca
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cj, cJ, cM, cO, cW, cY, c1, c3, c9, dh, dj, dl, dn, dp, ds, du
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dx, dH, dK, dM, dO, dR, dU, dW, dZ, d7, d9, eb, ed, ef, ei, ek
	_ = em
	aZ = m.G0
	b = aZ - 176
	m.G0 = b
	if l1 != 0 {
		goto p
	}
	h = 1
h:
	m.G0 = b + 176
	return h
q:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ac = 1
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if a0&ac != 0 {
		h = ac
		goto h
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 208, 4)))
	aU = m.T0[a2].(func(*base.Module, i) j)(m, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aV = *J(p.Add(a, v(u(l0))+8))
	D = base.B2i32(aU == aV)
	if aU == aV {
		goto r
	}
	k = Fn52838(m, b+24, 2, 11991)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150336
	l = k + 4
	a5 = Fn9639(m, l, 1513565, 22)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	en = *J(p.Add(a, v(u(l0))+8))
	a7 = Fn8127(m, l, en)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	a9 = Fn9639(m, l, 1513426, 30)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	bb = *I(p.Add(a, u(l1)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 208, 4)))
	eo = m.T0[bc].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	be = Fn8127(m, l, eo)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	bj = Fn59015(m, k)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
r:
	bl = i(*B(p.Add(a, v(u(l0))+49)))
	if bl&32 != 0 {
		h = D
		goto h
	}
	bm = *I(p.Add(a, u(l1)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 304, 4)))
	E = m.T0[bn].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if ad == ae {
		h = D
		goto h
	}
	c = b + 28
	af = D
	f = ad
s:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	d = ag + 32
	bp = *I(p.Add(a, u(l1)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 148, 4)))
	eq = m.T0[bq].(func(*base.Module, i) j)(m, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if eq != 2 {
		goto l
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 100, 4)))
	er = m.T0[bt].(func(*base.Module, i) j)(m, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, u(l1)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 148, 4)))
	es = m.T0[bw].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if er == es {
		goto l
	}
	F = Fn52838(m, b+24, 2, 11992)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 11150336
	bz = Fn9639(m, c, 1513265, 26)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	bB = *I(p.Add(a, u(l1)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 148, 4)))
	et = m.T0[bC].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	bE = Fn8127(m, c, et)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	bG = Fn9639(m, c, 1510674, 31)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = *I(p.Add(a, u(d)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI+-48)), 0, 4)))
	ah = d + bJ
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 20, 4)))
	n = m.T0[bL].(func(*base.Module, i) i)(m, ah)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	bO = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	ai = n
u:
	bP = *I(p.Add(a, v(u(n))+4))
	if o < 0 {
		goto v
	}
	aj = o
w:
	bQ = Fn9639(m, c, ai, aj)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = Fn9639(m, c, 1513583, 4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *I(p.Add(a, u(d)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 100, 4)))
	eu = m.T0[bV].(func(*base.Module, i) j)(m, d)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	bX = Fn8127(m, c, eu)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	b2 = Fn59015(m, F)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
l:
	if ag != 0 {
		goto x
	}
	ak = 0
y:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4+-48)), 0, 4)))
	al = ak + b5
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 20, 4)))
	q = m.T0[b7].(func(*base.Module, i) i)(m, al)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	ca = base.B2i32(r < 0)
	if r < 0 {
		goto z
	}
	am = r
A:
	if am != 7 {
		goto m
	}
	cb = *I(p.Add(a, u(q)))
	if r < 0 {
		goto B
	}
	an = q
C:
	G = an
	H = 752205
	ao = 7
D:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ap != aq {
		goto E
	}
	ar = 1
	as = ao + -1
	if as != 0 {
		G = G + ar
		H = H + ar
		ao = as
		goto D
	}
	at = 0
F:
	if at != 0 {
		goto m
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	e = cc
i:
	aF = 1
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	cp = *I(p.Add(a, u(d)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp+-48)), 0, 4)))
	aH = d + cq
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 20, 4)))
	Q = m.T0[cs].(func(*base.Module, i) i)(m, aH)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	if cv < 0 {
		goto G
	}
	aI = Q
H:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 112, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 32, 4)))
	cy = m.T0[cx].(func(*base.Module, i, i, i) i)(m, aG, co, aI)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		U = aF
		goto n
	}
	cA = *I(p.Add(a, u(d)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA+-48)), 0, 4)))
	aJ = d + cB
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 20, 4)))
	R = m.T0[cD].(func(*base.Module, i) i)(m, aJ)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cG = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if cG < 0 {
		goto I
	}
	aK = R
J:
	cH = Fn9471(m, aK, 752205)
	a = m.M
	if cH == 0 {
		U = aF
		goto n
	}
	T = Fn52838(m, b+24, 2, 11987)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 11150336
	cJ = Fn9639(m, c, 1513482, 24)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto d
	}
	aL = *I(p.Add(a, v(u(e))+12))
	cL = Fn9478(m, aL)
	a = m.M
	cM = Fn9639(m, c, aL, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto d
	}
	cO = Fn9639(m, c, 1513391, 34)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto d
	}
	cQ = *I(p.Add(a, u(d)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ+-48)), 0, 4)))
	aM = d + cR
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 20, 4)))
	x = m.T0[cT].(func(*base.Module, i) i)(m, aM)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto d
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	cW = base.B2i32(y < 0)
	if y < 0 {
		goto K
	}
	aN = x
L:
	cX = *I(p.Add(a, v(u(x))+4))
	if y < 0 {
		goto M
	}
	aO = y
N:
	cY = Fn9639(m, c, aN, aO)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto d
	}
	c3 = Fn59015(m, T)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	U = 0
n:
	c5 = *I(p.Add(a, u(d)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 84, 4)))
	V = m.T0[c6].(func(*base.Module, i) i)(m, d)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aW
	*I(p.Add(a, v(u(b))+12)) = 0
	*J(p.Add(a, u(b))) = aW
	W = Fn11138(m, b+24, 459957)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = Fn46407(m, V, W, b+16)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto O
	}
	de = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < de {
		goto P
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9058(m, df)
	a = m.M
P:
	ey = *J(p.Add(a, v(u(b))+16))
	ez = *J(p.Add(a, u(e)))
	if ey == ez {
		aP = U
		goto Q
	}
	X = Fn52838(m, b+24, 2, 11988)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 11150336
	dh = Fn9639(m, c, 1513507, 22)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto e
	}
	eA = *J(p.Add(a, u(e)))
	dj = Fn8127(m, c, eA)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto e
	}
	dl = Fn9639(m, c, 291903, 18)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto e
	}
	dn = Fn9639(m, c, 1513442, 14)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto e
	}
	eB = *J(p.Add(a, v(u(b))+16))
	dp = Fn8127(m, c, eB)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto e
	}
	du = Fn59015(m, X)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aP = 0
Q:
	Y = Fn11138(m, b+24, 71126)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = Fn46405(m, V, Y, b+12)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto R
	}
	dC = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < dC {
		goto S
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9058(m, dD)
	a = m.M
S:
	dE = *I(p.Add(a, v(u(b))+12))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if dE == dF {
		z = aP
		goto T
	}
	Z = Fn52838(m, b+24, 2, 11989)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 11150336
	dH = Fn9639(m, c, 1513457, 24)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto f
	}
	dJ = *I(p.Add(a, v(u(e))+28))
	dK = Fn8119(m, c, dJ)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto f
	}
	dM = Fn9639(m, c, 291786, 20)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto f
	}
	dO = Fn9639(m, c, 1513442, 14)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto f
	}
	dQ = *I(p.Add(a, v(u(b))+12))
	dR = Fn8119(m, c, dQ)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto f
	}
	dW = Fn59015(m, Z)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	z = 0
T:
	aa = Fn11138(m, b+24, 454064)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = Fn46407(m, V, aa, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto U
	}
	d4 = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < d4 {
		goto V
	}
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, d5)
	a = m.M
V:
	aX = *J(p.Add(a, u(b)))
	if aX == 0 {
		A = z
		goto j
	}
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 440, 8)))
	if aY == 0 {
		A = z
		goto j
	}
	if aX == aY {
		A = z
		goto j
	}
	ab = Fn52838(m, b+24, 2, 11990)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = 11150336
	d7 = Fn9639(m, c, 1513530, 34)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto g
	}
	eG = *J(p.Add(a, v(u(e))+440))
	d9 = Fn8127(m, c, eG)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto g
	}
	eb = Fn9639(m, c, 270824, 24)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto g
	}
	ed = Fn9639(m, c, 1513436, 20)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto g
	}
	eH = *J(p.Add(a, u(b)))
	ef = Fn8127(m, c, eH)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto g
	}
	ek = Fn59015(m, ab)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	A = 0
j:
	aQ = f + 4
	C = *I(p.Add(a, v(u(E))+4))
	em = base.B2i32(f == C)
	if f == C {
		goto W
	}
	aR = aQ
X:
	aS = A & af
	if f == C {
		goto Y
	}
	aT = aQ
Z:
	if aT != ae {
		af = aS
		f = aR
		goto s
	}
	h = aS
	goto h
a:
	return 0
c:
	bg = i(m.ExcTag)
	ep = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = Fn59015(m, k)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(ep)
		m.ExcPending = 1
	}
	goto a
b:
	bZ = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b0 = Fn59015(m, F)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bZ)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto a
t:
	ai = bN
	goto u
v:
	aj = bP
	goto w
m:
	K = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if au == K {
		e = K
		goto i
	}
	g = au
aa:
	cd = *I(p.Add(a, u(d)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd+-48)), 0, 4)))
	av = d + ce
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 20, 4)))
	s = m.T0[cg].(func(*base.Module, i) i)(m, av)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	t = Fn9478(m, aw)
	a = m.M
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	cj = base.B2i32(w < 0)
	if w < 0 {
		goto ab
	}
	ax = w
ac:
	if t != ax {
		goto k
	}
	if t != -1 {
		goto ad
	}
	Fn12959(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto ae
	}
	goto q
x:
	ak = d
	goto y
z:
	am = b9
	goto A
B:
	an = cb
	goto C
E:
	at = ap - aq
	goto F
af:
	e = K
	goto i
k:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 348, 4)))
	if aE != 0 {
		g = aE
		goto aa
	}
	goto af
ab:
	ax = ci
	goto ac
ad:
	cm = *I(p.Add(a, u(s)))
	if w < 0 {
		goto ag
	}
	ay = s
ah:
	L = 0
	if t == L {
		P = L
		goto o
	}
	N = ay
	O = aw
	az = t
ai:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aA != aB {
		goto aj
	}
	aC = 1
	aD = az + -1
	if aD != 0 {
		N = N + aC
		O = O + aC
		az = aD
		goto ai
	}
	P = L
o:
	if P != 0 {
		goto k
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 47, 1))))
	if cn&1 != 0 {
		goto k
	}
	e = g
	goto i
ae:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ay = cm
	goto ah
aj:
	P = aA - aB
	goto o
G:
	aI = cu
	goto H
I:
	aK = cF
	goto J
d:
	c0 = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c1 = Fn59015(m, T)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c0)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto a
K:
	aN = cV
	goto L
M:
	aO = cX
	goto N
O:
	db = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dc = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < dc {
		goto ak
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9058(m, dd)
	a = m.M
ak:
	{
		m.ExcTag = u(db)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	goto a
e:
	dr = i(m.ExcTag)
	eC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ds = Fn59015(m, X)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	{
		m.ExcTag = u(dr)
		m.ExcVals[0] = v(eC)
		m.ExcPending = 1
	}
	goto a
R:
	dz = i(m.ExcTag)
	eD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < dA {
		goto al
	}
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9058(m, dB)
	a = m.M
al:
	{
		m.ExcTag = u(dz)
		m.ExcVals[0] = v(eD)
		m.ExcPending = 1
	}
	goto a
f:
	dT = i(m.ExcTag)
	eE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dU = Fn59015(m, Z)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	{
		m.ExcTag = u(dT)
		m.ExcVals[0] = v(eE)
		m.ExcPending = 1
	}
	goto a
U:
	d1 = i(m.ExcTag)
	eF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < d2 {
		goto am
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, d3)
	a = m.M
am:
	{
		m.ExcTag = u(d1)
		m.ExcVals[0] = v(eF)
		m.ExcPending = 1
	}
	goto a
g:
	eh = i(m.ExcTag)
	eI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ei = Fn59015(m, ab)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	{
		m.ExcTag = u(eh)
		m.ExcVals[0] = v(eI)
		m.ExcPending = 1
	}
	goto a
W:
	aR = f
	goto X
Y:
	aT = C
	goto Z
}
func Fn54363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var D u
	a := m.M
	var by, bz, c, bA, ao, E, ap, g, bB, bC, bD, bE, aq, F, ar, as i
	var bF, bG, bH, at, au, bI, av, bJ, aw, bK, bL, bM, G, bN, ax, q i
	var K, bO, bP, bQ, bR, bS, L, N, O, ay, bT, az, aA, P, bU, bV i
	var bW, aB, bX, bY, bZ, aC, Q, b0, aD, b1, b2, b3, aE, aF, R, aG i
	var aH, aI, aJ, S, aK, aL, d, T, e, r, aM, aN, b4, aO, n, aP i
	var l, b5, s, b6, b7, t, b8, o, b9, ca, w, aQ, aR, x, cb, cc i
	var cd, aS, W, aT, X, ce, cf, cg, aU, aV, ch, ci, cj, ck, aW, aX i
	var cl, aY, y, z, cm, aZ, a0, a1, Y, Z, cn, co, cp, cq, cr, cs i
	var ct, cu, a2, a3, aa, ab, cv, cw, cx, a4, a5, cy, a6, cz, cA, cB i
	var cC, a7, ac, ad, ae, cD, cE, cF, a8, a9, f, af, ag, cG, ba, bb i
	var bc, bd, ah, ai, cH, be, bf, bg, bh, cI, cJ, cK, aj, bi, ak, al i
	var cL, bj, bk, bl, bm, am, an, cM, bn, bo, bp, bq, cN, cO, cP, br i
	var A, cQ, bs, cR, bt, C, bu, bv, bw, cS, cT i
	var cU, cV, cW, bx, cX, cY, cZ, c0, c1, c2 j
	_, _, _, _, _, _, _ = bC, bF, bN, bS, bX, cp, ct
	by = 0
	bz = m.G0
	c = bz - 1328
	m.G0 = c
	bA = *I(p.Add(a, base.MemoryEA32(m, 0, 14870640, 14870644)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 524, 528))) = by
	*I(p.Add(a, v(u(c))+112)) = 100
	ao = l1 & 98304
	if ao == 32768 {
		goto j
	}
	E = base.B2i32(ao != 65536)
k:
	ap = *I(p.Add(a, base.MemoryEA32(m, u(l5), 16, 20)))
	g = l1 & -98305
	if g != 33 {
		goto l
	}
	if E != 0 {
		goto b
	}
	bB = *I(p.Add(a, base.MemoryEA32(m, 0, 18516648, 18516652)))
	cU = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bB, i(112), 8)))))
	if v(cU) < 100001 {
		goto b
	}
	bC = base.AtomicFence(m)
	bD = 0
	bE = *I(p.Add(a, k[73]))
	if bE == bD {
		goto b
	}
	aq = 0
	F = 260
	ar = aq
	as = aq
m:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	bF = 0
	bG = *I(p.Add(a, k[74]))
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bG+F, i(0), 4)))))
	at = bH + ar
	au = as + 1
	bI = *I(p.Add(a, k[73]))
	if u(au) < u(bI) {
		F = F + 9120
		ar = at
		as = au
		goto m
	}
	if at == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 932, 936))) = 2295
	*I(p.Add(a, v(u(c))+928)) = 507200
	cV = *J(p.Add(a, v(u(c))+928))
	*J(p.Add(a, v(u(c))+40)) = cV
	av = l0 + 472
	Fn58611(m, av, 0, c+40)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	L = 128
	N = av
	O = 2
f:
	ay = Fn53755(m, l5, 8)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(ay), 0, 4))) = N
	*I(p.Add(a, base.MemoryEA32(m, u(ay), 4, 8))) = L
	az = O
n:
	aA = *I(p.Add(a, base.MemoryEA32(m, u(l0), 28, 32)))
	if aA == -1 {
		goto e
	}
	P = Fn54349(m, g)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4))) = l0
	cX = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(c))+104)) = cX
	bV = *I(p.Add(a, v(u(l0))+20))
	bW = *I(p.Add(a, base.MemoryEA32(m, u(bV), 48, 52)))
	aB = i(u(bW)>>1) & 15
	if aB != 0 {
		goto o
	}
	cY = *J(p.Add(a, base.MemoryEA32(m, 0, 18514668, 18514676)))
	*J(p.Add(a, v(u(c))+96)) = cY
p:
	if P == 2 {
		goto q
	}
	aE = i(u(bA) >> 1)
r:
	aF = l2 + 4
	R = E
	aG = az
	aH = c + 112
	aI = 0
s:
	aJ = 0
	S = aG
	aK = aH
	aL = aI
t:
	d = aJ
	T = aK
	e = aL
	r = -1
u:
	aM = e << 2
	aN = *I(p.Add(a, v(u(l5))+16))
	*I(p.Add(a, base.MemoryEA32(m, u(c+528+aM), 0, 4))) = aN
	*I(p.Add(a, v(u(c))+92)) = l4
	*I(p.Add(a, v(u(c))+88)) = l3
	b4 = *I(p.Add(a, base.MemoryEA32(m, u(l2), 84, 88)))
	cZ = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+24)) = cZ
	if r != 0 {
		goto v
	}
	aO = 8
w:
	if g != 33 {
		goto x
	}
	n = 8
y:
	aP = 0
	l = Fn53750(m, c+104, c+96, n, aP, b4, c+24, l5, aP)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c+928+aM), 0, 4))) = l
	s = *I(p.Add(a, base.MemoryEA32(m, u(l), 184, 188)))
	if r != -1 {
		o = r
		goto c
	}
	b6 = i(*B(p.Add(a, base.MemoryEA32(m, u(s), 64, 65))))
	b7 = i(*B(p.Add(a, base.MemoryEA32(m, u(s), 65, 66))))
	t = b6<<8 | b7
	if n == P {
		o = t
		goto c
	}
	if n == 8 {
		o = t
		goto c
	}
	if t != 0 {
		o = t
		goto c
	}
	Fn54350(m, l5, aN, l)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aJ = d
	S = P
	aK = T
	aL = e
	goto t
j:
	E = 2
	goto k
l:
	bL = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514676, 18514677))))
	if bL != 0 {
		az = 8
		goto n
	}
	bM = 472
	G = l0 + bM
	bN = base.AtomicFence(m)
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(472), 4)))))
	if ax < 1 {
		goto z
	}
	q = ax
A:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(q), base.Ui32(q+-1)))
	if K == q {
		goto B
	}
	if 0 < K {
		q = K
		goto A
	}
z:
	bx = base.I64_extend_i32_u(i(507200)) | 9934259355648
	*J(p.Add(a, v(u(c))+48)) = bx
	*J(p.Add(a, base.MemoryEA32(m, u(c), 928, 936))) = bx
	Fn58609(m, G, 0, c+48)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
C:
	L = 64
	N = G
	O = 1
	goto f
b:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 932, 936))) = 2297
	*I(p.Add(a, v(u(c))+928)) = 507200
	cW = *J(p.Add(a, v(u(c))+928))
	*J(p.Add(a, v(u(c))+32)) = cW
	aw = l0 + 472
	Fn58614(m, aw, 0, c+32)
	a = m.M
	bK = m.ExcPending
	if bK == 0 {
		L = 256
		N = aw
		O = 2
		goto f
	}
a:
	return 0
B:
	bP = 2313
	*H(p.Add(a, base.MemoryEA32(m, u(l0), 522, 524))) = h(bP)
	*I(p.Add(a, v(u(l0))+512)) = 507200
	bQ = m.G1
	bR = *I(p.Add(a, base.MemoryEA32(m, u(bQ+376), 0, 4)))
	bS = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(492), 4))), base.Ui32(bR)))
	goto C
e:
	m.G0 = c + 1328
	return base.B2i32(aA != -1)
o:
	*I(p.Add(a, v(u(c))+96)) = i(512) << (uint(aB) % 32) & 130048
	bX = 0
	bY = i(*H(p.Add(a, base.MemoryEA32(m, 0, 18514672, 18514674))))
	bZ = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514674, 18514675))))
	aC = (bY | bZ<<16) & 131071
	if aC != 0 {
		goto D
	}
	Q = 147456
E:
	*H(p.Add(a, v(u(c))+100)) = h(Q)
	b0 = i(*B(p.Add(a, v(u(c))+102)))
	aD = 16
	b1 = i(u(b0<<(uint(aD)%32)&16515072|Q) >> (uint(aD) % 32))
	*B(p.Add(a, v(u(c))+102)) = b(b1)
	goto p
D:
	Q = aC | 131072
	goto E
q:
	b2 = Fn53933(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aE = b2
	goto r
F:
	Fn58989(m, 759794, 500875, 122)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn58989(m, 759794, 500875, 97)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto G
v:
	aO = S
	goto w
x:
	n = aO
	goto y
c:
	if o == 0 {
		goto I
	}
	Fn57701(m, l, aF)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = 2430
	*I(p.Add(a, v(u(c))+56)) = 507200
	ca = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, v(u(l2))+8))
	c0 = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = c0
	aQ = -1
	aR = o + aQ
	x = Fn59087(m, w, ca, T, aQ, c+16, c+524)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if g != 33 {
		A = d
		goto d
	}
	cc = Fn54352(m, s, R, w)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto J
	}
	if u(e) < u(d) {
		goto K
	}
	aS = d << 2
	W = c + 528 + aS
	aT = d
	X = c + 928 + aS
L:
	ce = *I(p.Add(a, base.MemoryEA32(m, u(W), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA32(m, u(X), 0, 4)))
	Fn54350(m, l5, ce, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aU = 4
	aV = aT + 1
	if u(aV) <= u(e) {
		W = W + aU
		aT = aV
		X = X + aU
		goto L
	}
K:
	ch = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(c))+108)) = ch
	R = 1
	aG = S
	aH = x
	aI = 0
	goto s
d:
	cQ = *I(p.Add(a, base.MemoryEA32(m, u(x), 4, 8)))
	bs = cQ + -1
	if bs != 0 {
		goto M
	}
	bt = 0
N:
	C = *I(p.Add(a, base.MemoryEA32(m, u(w+bt), 0, 4)))
	bu = 24
	bv = 65280
	bw = 8
	*I(p.Add(a, v(u(c))+108)) = C<<(uint(bu)%32) | C&bv<<(uint(bw)%32) | (i(u(C)>>(uint(bw)%32))&bv | i(u(C)>>(uint(bu)%32)))
	d = A
	T = x
	e = e + 1
	r = aR
	goto u
J:
	cA = *I(p.Add(a, u(l2)))
	cB = Fn54358(m, cA, s, R, w, aE, c+96)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		f = d
		goto g
	}
	if u(e) <= u(d) {
		f = d
		goto g
	}
	a7 = d << 2
	ac = c + 928 + a7
	ad = d
	ae = c + 528 + a7
O:
	if ad == 0 {
		goto P
	}
	cD = *I(p.Add(a, base.MemoryEA32(m, u(ae), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA32(m, u(ac), 0, 4)))
	Fn54350(m, l5, cD, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
P:
	a8 = 4
	a9 = ad + 1
	if e != a9 {
		ac = ac + a8
		ad = a9
		ae = ae + a8
		goto O
	}
	f = e
g:
	if aR != 0 {
		A = f
		goto d
	}
	if f == 0 {
		goto Q
	}
	af = *I(p.Add(a, base.MemoryEA32(m, u(c), 528, 532)))
	ag = *I(p.Add(a, v(u(l5))+4))
	cG = *I(p.Add(a, base.MemoryEA32(m, u(ag), 520, 524)))
	ba = cG & -16777217
	if u(af) < u(ba) {
		bf = af
		bg = ag
		goto R
	}
	bb = af
	bc = ag
	bd = ba
S:
	ah = bb - bd
	ai = *I(p.Add(a, base.MemoryEA32(m, u(bc), 516, 520)))
	cH = *I(p.Add(a, base.MemoryEA32(m, u(ai), 520, 524)))
	be = cH & -16777217
	if u(be) <= u(ah) {
		bb = ah
		bc = ai
		bd = be
		goto S
	}
	bf = ah
	bg = ai
R:
	bh = bg + bf
	cI = *I(p.Add(a, base.MemoryEA32(m, u(bh), 4, 8)))
	if cI != 8 {
		goto H
	}
	cJ = *I(p.Add(a, base.MemoryEA32(m, u(c), 928, 932)))
	*I(p.Add(a, v(u(c))+68)) = 99
	*I(p.Add(a, v(u(c))+64)) = 500875
	c1 = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = c1
	Fn58614(m, cJ+112, 0, c+8)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*I(p.Add(a, v(u(bh))+4)) = 4
Q:
	if u(e) < u(f) {
		A = f
		goto d
	}
	aj = f
T:
	bi = aj << 2
	ak = *I(p.Add(a, base.MemoryEA32(m, u(c+528+bi), 0, 4)))
	al = *I(p.Add(a, v(u(l5))+4))
	cL = *I(p.Add(a, base.MemoryEA32(m, u(al), 520, 524)))
	bj = cL & -16777217
	if u(ak) < u(bj) {
		bo = ak
		bp = al
		goto U
	}
	bk = ak
	bl = al
	bm = bj
V:
	am = bk - bm
	an = *I(p.Add(a, base.MemoryEA32(m, u(bl), 516, 520)))
	cM = *I(p.Add(a, base.MemoryEA32(m, u(an), 520, 524)))
	bn = cM & -16777217
	if u(bn) <= u(am) {
		bk = am
		bl = an
		bm = bn
		goto V
	}
	bo = am
	bp = an
U:
	bq = bp + bo
	cN = *I(p.Add(a, base.MemoryEA32(m, u(bq), 4, 8)))
	if cN != 8 {
		goto F
	}
	cO = *I(p.Add(a, base.MemoryEA32(m, u(c+928+bi), 0, 4)))
	*I(p.Add(a, v(u(c))+68)) = 124
	*I(p.Add(a, v(u(c))+64)) = 500875
	c2 = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, u(c))) = c2
	Fn58611(m, cO+112, 0, c)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(bq))+4)) = 2
	br = aj + 1
	if u(br) <= u(e) {
		aj = br
		goto T
	}
	A = f
	goto d
I:
	if n == 8 {
		goto W
	}
	ci = 0
	cj = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514676, 18514677))))
	if cj&1 == ci {
		goto X
	}
W:
	Fn54345(m, c+64, l, c+104, c+96, g, l2, l5)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
X:
	aW = g + -33
	if 5 < u(aW) {
		goto Y
	}
	if i(1)<<(uint(aW)%32)&35 != 0 {
		goto h
	}
Y:
	aX = 0
	cl = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514676, 18514677))))
	if cl != 0 {
		goto Z
	}
	aY = *I(p.Add(a, v(u(l5))+4))
	if aY == 0 {
		Y = ap
		Z = aX
		goto i
	}
	y = aY
	z = ap
aa:
	cm = *I(p.Add(a, base.MemoryEA32(m, u(y), 520, 524)))
	aZ = cm & -16777217
	if u(aZ) <= u(z) {
		goto ab
	}
	Y = z
	Z = y
i:
	cn = m.G1
	co = *I(p.Add(a, base.MemoryEA32(m, u(cn+376), 0, 4)))
	cp = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(492), 4))), base.Ui32(co)))
	cq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(472), 4))), base.Ui32(i(1))))
	if cq|268435456 != -1 {
		goto ac
	}
	cr = *I(p.Add(a, base.MemoryEA32(m, u(l0), 500, 504)))
	Fn57688(m, cr)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = 0
	cu = *I(p.Add(a, base.MemoryEA32(m, 0, 18515152, 18515156)))
	*I(p.Add(a, k[75])) = cu + 1
ac:
	*I(p.Add(a, base.MemoryEA32(m, u(Z+Y), 0, 4))) = 0
Z:
	if u(e) <= u(d) {
		goto h
	}
	a2 = d << 2
	a3 = d
	aa = c + 528 + a2
	ab = c + 928 + a2
ad:
	cv = *I(p.Add(a, base.MemoryEA32(m, u(aa), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA32(m, u(ab), 0, 4)))
	Fn54350(m, l5, cv, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	a4 = 4
	a5 = a3 + 1
	if e != a5 {
		a3 = a5
		aa = aa + a4
		ab = ab + a4
		goto ad
	}
h:
	Fn57701(m, l, aF)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(c))+524))
	if a6 == 0 {
		goto e
	}
	Fn54355(m, a6)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto e
ae:
	Y = a0
	Z = aX
	goto i
ab:
	a0 = z - aZ
	a1 = *I(p.Add(a, v(u(y))+516))
	if a1 != 0 {
		y = a1
		z = a0
		goto aa
	}
	goto ae
M:
	cR = *I(p.Add(a, base.MemoryEA32(m, u(x+bs<<2), 8, 12)))
	bt = cR & 268435455
	goto N
}
func Fn54438(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	var aY u
	a := m.M
	var aZ, c, a0, a1, n, a2, a3, a4, a5, ap, a6, a7, a8, aq, ab, a9 i
	var ar, ba, A, as, g, C, bb, bc, x, bd, E, at, F, be, bf, bg i
	var e, bh, bi, bj, bk, bl, bm, bn, ac, bo, au, G, ad, bp, bq, br i
	var bs, bt, av, bu, aw, ae, bv, bw, af, ax, ay, az, bx, aA, o, by i
	var aB, ag, bz, bA, bB, aC, bC, aD, y, aE, aF, aG, aH, bD, K, L i
	var bE, t, N, O, P, Q, R, bF, bG, bH, bI, ah, bJ, bK, bL, aI i
	var q, aJ, ai, bM, aK, bN, aL, bO, aj, bP, ak, r, bQ, bR, aM, bS i
	var bT, bU, bV, bW, bX, bY, bZ, aN, b0, b1, b2, b3, aO, aP, aQ, aR i
	var b4, z, T, b5, w, V, W, X, Y, Z, b6, b7, b8, b9, aS, ca i
	var al, aT, cb, am, aU, cc, cd, ce, cf, cg, ch, ci i
	var aV, cj, ck, f, cl, cm, aW, cn, co, an, ao, cp j
	var cq, cr, cs, ct, cu, l, cv, cw, cx, cy, aa, aX, cz, cA, s d
	_, _, _, _, _, _, _, _, _, _, _ = a6, bb, be, bh, bk, bo, bt, bG, b7, ce, ch
	aZ = m.G0
	c = aZ - 1312
	m.G0 = c
	aV = -1
	if 4 < u(l2+-7) {
		ao = aV
		goto d
	}
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if a0&65535 == 0 {
		ao = aV
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 1304, 8))) = ct
	*D(p.Add(a, v(u(c))+1296)) = cs
	*D(p.Add(a, v(u(c))+1288)) = cr
	*D(p.Add(a, v(u(c))+1280)) = cq
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	cu = Fn35221(m, a2, c+1280, 2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	a4 = *I(p.Add(a, v(u(l0))+20))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 48, 4)))
	ap = i(u(a5)>>1) & 15
	if ap != 0 {
		goto j
	}
	cj = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1272)) = cj
k:
	ck = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(c))+1264)) = ck
	A = c + 136
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = f
	as = c + 144
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = g
	C = c + 148
	*I(p.Add(a, u(A))) = C
	*J(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+668)) = g
	*J(p.Add(a, v(u(c))+660)) = f
	*I(p.Add(a, v(u(c))+132)) = C
	bb = 140
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4)))))
	x = 1
	bd = bc + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(140), 4))), u(bd))
	E = c + 680
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = f
	at = c + 688
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = g
	F = c + 692
	*I(p.Add(a, u(E))) = F
	*J(p.Add(a, v(u(c))+672)) = f
	*I(p.Add(a, v(u(c))+1212)) = g
	*J(p.Add(a, v(u(c))+1204)) = f
	*I(p.Add(a, v(u(c))+676)) = F
	be = 684
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(684), 4)))))
	bg = bf + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(684), 4))), u(bg))
	*I(p.Add(a, v(u(c))+1220)) = g
	*B(p.Add(a, v(u(c))+1218)) = b(g)
	*I(p.Add(a, v(u(c))+1232)) = g
	e = c + 128
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = f
	*J(p.Add(a, u(E))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(e))+1084)) = g
	*J(p.Add(a, v(u(e))+1076)) = f
	*I(p.Add(a, v(u(e))+548)) = F
	*I(p.Add(a, u(at))) = g
	*I(p.Add(a, u(E))) = F
	bh = 556
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	bj = bi + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(bj))
	*J(p.Add(a, u(e))) = f
	*J(p.Add(a, u(A))) = f
	*I(p.Add(a, v(u(e))+540)) = g
	*J(p.Add(a, v(u(e))+532)) = f
	*I(p.Add(a, u(as))) = g
	*I(p.Add(a, v(u(e))+4)) = C
	*I(p.Add(a, u(A))) = C
	bk = 12
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	bm = bl + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(bm))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = f
	*H(p.Add(a, v(u(e))+1088)) = h(g)
	*B(p.Add(a, v(u(e))+1090)) = b(g)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	bn = 472
	ac = l0 + bn
	bo = base.AtomicFence(m)
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(472), 4)))))
	if au < 1 {
		goto l
	}
	G = au
m:
	aY++
	if aY&16383 == 0 {
		base.SpinRelax()
	}
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4))), base.Ui32(G), base.Ui32(G+-1)))
	if ad == G {
		goto n
	}
	if 0 < ad {
		G = ad
		goto m
	}
l:
	*J(p.Add(a, v(u(c))+80)) = base.I64_extend_i32_u(i(515972)) | 7331509174272
	cl = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+72)) = cl
	Fn58609(m, ac, 0, c+72)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
o:
	av = Fn53755(m, c+128, 8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = ac
	aw = 64
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = aw
	*I(p.Add(a, v(u(c))+84)) = 1709
	*I(p.Add(a, v(u(c))+80)) = 515972
	cm = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+64)) = cm
	ae = 0
	bv = Fn53750(m, c+1264, c+1272, 1, ae, ae, c+aw, c+128, ae)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 184, 4)))
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 54, 2))))
	ay = 8
	az = ax<<(uint(ay)%32) | i(u(ax)>>(uint(ay)%32))
	if az&65535 != 0 {
		goto p
	}
	Fn57561(m, c+128)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	an = -1
f:
	ce = Fn53157(m, c+128)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ao = an
d:
	m.G0 = c + 1312
	return ao
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cg = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = Fn53157(m, c+128)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto e
	}
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
e:
	return 0
j:
	*I(p.Add(a, v(u(c))+1272)) = i(512) << (uint(ap) % 32) & 130048
	a6 = 0
	a7 = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aq = (a7 | a8<<16) & 131071
	if aq != 0 {
		goto q
	}
	ab = 147456
r:
	*H(p.Add(a, v(u(c))+1276)) = h(ab)
	a9 = i(*B(p.Add(a, v(u(c))+1278)))
	ar = 16
	ba = i(u(a9<<(uint(ar)%32)&16515072|ab) >> (uint(ar) % 32))
	*B(p.Add(a, v(u(c))+1278)) = b(ba)
	goto k
q:
	ab = aq | 131072
	goto r
n:
	bq = 1707
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 522, 2))) = h(bq)
	*I(p.Add(a, v(u(l0))+512)) = 515972
	br = m.G1
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+376)), 0, 4)))
	bt = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(492), 4))), base.Ui32(bs)))
	goto o
p:
	aA = 0
	o = Fn59055(m, aA, 512, aA)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if o == 0 {
		goto s
	}
	aB = o + 16
	aW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = aW
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = aW
	ag = o + 24
	bz = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = bz
	*I(p.Add(a, u(aB))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = o
	bA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ag, i(0), 4)))))
	bB = bA + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ag, i(0), 4))), u(bB))
s:
	*I(p.Add(a, v(u(c))+124)) = o
	aC = 0
	bC = i(*S(p.Add(a, v(u(af))+42)))
	if bC < aC {
		goto t
	}
	aD = 101
u:
	y = af + aD
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+-2)), 0, 2))))
	aF = 8
	aG = aE<<(uint(aF)%32) | i(u(aE)>>(uint(aF)%32))
	aH = aG & 65535
	bD = 0
	K = *I(p.Add(a, k[76]))
	L = y & (bD - K)
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 42, 1))))
	if bE <= -1 {
		goto v
	}
	t = aH
g:
	if u(t) < u(K) {
		goto w
	}
	N = *I(p.Add(a, v(u(L))+34))
	O = *I(p.Add(a, v(u(L))+4))
	P = 24
	Q = 65280
	R = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = O<<(uint(P)%32) | O&Q<<(uint(R)%32) | (i(u(O)>>(uint(R)%32))&Q | i(u(O)>>(uint(P)%32)))
	*I(p.Add(a, v(u(c))+32)) = t
	*I(p.Add(a, v(u(c))+40)) = y
	*I(p.Add(a, v(u(c))+36)) = (K + -1) & y
	*I(p.Add(a, v(u(c))+44)) = N<<(uint(P)%32) | N&Q<<(uint(R)%32) | (i(u(N)>>(uint(R)%32))&Q | i(u(N)>>(uint(P)%32)))
	bF = *I(p.Add(a, k[77]))
	bG = Fn9386(m, bF, 1557723, c+32)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto c
t:
	aD = 99
	goto u
v:
	if aG&65535 == 0 {
		t = aC
		goto g
	}
	t = (K + -1) & (y + aH)
	goto g
w:
	*I(p.Add(a, v(u(c))+120)) = 1728
	*I(p.Add(a, v(u(c))+116)) = 515972
	cn = *J(p.Add(a, v(u(c))+116))
	*J(p.Add(a, v(u(c))+24)) = cn
	if t != 0 {
		goto x
	}
	ah = 0
y:
	bJ = Fn59087(m, ah, l0, 0, -1, c+24, c+124)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *I(p.Add(a, k[76]))
	aI = l2 + -7
	q = ah
	aJ = bL
	l = d(0)
z:
	if (aJ+-1)&q&-5 == 112 {
		goto A
	}
	ai = 0
	bM = i(*B(p.Add(a, v(u(l0))+47)))
	if bM&4 == ai {
		ak = ai
		goto h
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 16, 4)))
	bO = i(*H(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 2))))
	if bO&4095 != 0 {
		goto B
	}
	aj = aL & 32767
C:
	if aj == 0 {
		ak = ai
		goto h
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+8+aj<<2)), 0, 4)))
	ak = bP & 268435455
h:
	r = q + ak
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8)))
	*D(p.Add(a, v(u(c))+104)) = cy
	*D(p.Add(a, v(u(c))+96)) = cx
	*D(p.Add(a, v(u(c))+88)) = cw
	*D(p.Add(a, v(u(c))+80)) = cv
	bQ = *I(p.Add(a, v(u(l0))+56))
	aa = Fn35221(m, bQ, c+80, 2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if base.F64_ne(aa, d(0)) != 0 {
		goto D
	}
	switch aI {
	case 0, 1:
		goto E
	case 2, 4:
		goto F
	case 3:
		s = l
		goto b
	default:
	}
	Fn58989(m, 0, 515972, 1764)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
x:
	ah = L + t
	goto y
A:
	Fn57561(m, c+128)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(c))+124))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	Fn59059(m, al)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aT == 0 {
		goto G
	}
	am = aT
H:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	Fn59057(m, al, am)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aU != 0 {
		am = aU
		goto H
	}
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		an = -1
		goto f
	}
	cd = *I(p.Add(a, v(u(l0))+20))
	co = *J(p.Add(a, base.MemoryEA(m, v(u(cd)), 240, 8)))
	an = base.I64_trunc_sat_f64_s(base.F64_div(base.F64_mul(l, base.F64_convert_i64_u(co)), base.F64_convert_i32_u(az&65535)))
	goto f
B:
	aj = i(u(aL) >> 16)
	goto C
b:
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+-2)), 0, 2))))
	aP = 8
	aQ = aO<<(uint(aP)%32) | i(u(aO)>>(uint(aP)%32))
	aR = aQ & 65535
	b4 = 0
	z = *I(p.Add(a, k[76]))
	T = (b4 - z) & q
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 42, 1))))
	if -1 < b5 {
		w = aR
		goto i
	}
	if aQ&65535 != 0 {
		goto I
	}
	w = 0
i:
	if u(w) < u(z) {
		goto J
	}
	V = *I(p.Add(a, v(u(T))+34))
	W = *I(p.Add(a, v(u(T))+4))
	X = 24
	Y = 65280
	Z = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = W<<(uint(X)%32) | W&Y<<(uint(Z)%32) | (i(u(W)>>(uint(Z)%32))&Y | i(u(W)>>(uint(X)%32)))
	*I(p.Add(a, u(c))) = w
	*I(p.Add(a, v(u(c))+8)) = q
	*I(p.Add(a, v(u(c))+4)) = (z + -1) & q
	*I(p.Add(a, v(u(c))+12)) = V<<(uint(X)%32) | V&Y<<(uint(Z)%32) | (i(u(V)>>(uint(Z)%32))&Y | i(u(V)>>(uint(X)%32)))
	b6 = *I(p.Add(a, k[77]))
	b7 = Fn9386(m, b6, 1557723, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto c
E:
	s = base.F64_add(l, d(1))
	goto b
D:
	switch aI {
	case 0, 1:
		goto K
	case 2, 4:
		goto L
	case 3:
		goto M
	default:
	}
	Fn58989(m, 0, 515972, 1791)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto c
F:
	aM = 32
	bS = *I(p.Add(a, v(u(l0))+56))
	bT = Fn54508(m, 9, n, aM, r, aM, bS)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto N
	}
	aX = l
O:
	s = aX
	goto b
N:
	aX = base.F64_add(l, d(1))
	goto O
L:
	aN = 32
	b0 = *I(p.Add(a, v(u(l0))+56))
	b1 = Fn54508(m, 9, n, aN, r, aN, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		s = l
		goto b
	}
	s = base.F64_add(l, base.F64_div(cu, aa))
	goto b
M:
	bY = *I(p.Add(a, v(u(l0))+56))
	cA = Fn35225(m, bY, n, r, 32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	s = base.F64_sub(base.F64_add(l, d(1)), base.F64_div(cA, aa))
	goto b
K:
	bW = *I(p.Add(a, v(u(l0))+56))
	cz = Fn35225(m, bW, n, r, 32)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	s = base.F64_add(l, base.F64_div(cz, aa))
	goto b
I:
	w = (z + -1) & (q + aR)
	goto i
J:
	if w != 0 {
		goto P
	}
	aS = 0
Q:
	q = aS
	aJ = z
	l = s
	goto z
P:
	aS = T + w
	goto Q
}
func Fn54969(m *base.Module) {
	a := m.M
	var az, K, aA, d, aB, c, aC, aD, aE, n, f, aF, L, N, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, O i
	var y, aX, aY, P, aZ, a0, a1, a2, a3, Q, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, R, bd, z, be, bf, g, bg, bh, e, bi, A, bj, bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, C, bu, bv, bw, bx, by, S i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO i
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, o, b3 i
	var b4, q, b5, T, b6, b7, W, b8, b9, D, X, ca, cb, cc, cd, E i
	var Y, ce, cf, cg, ch, Z, ci, cj, aa, ck, cl, cm, cn, co, cp, cq i
	var r, F, G, ab, cr, ac, ad, cs, ae, af, ag, ah, ai, ct, cu, cv i
	var cw, aj, ak, w, cx, cy, cz, cA, cB, cC, al, am, cD, cE, cF, cG i
	var cH, cI i
	var cJ, cK, x, s, l, t, cL, H, an, ao, cM, cN, cO, ap, cP, cQ j
	var cR, cS, cT, h, aq, ar, as, at, au, av, aw, ax, ay, cU, cV, cW j
	var cX, cY, cZ, c0, c1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aV, a4, bb, bs, bz, bH, bT, b1, b6, b8, cg, cp, cv, cy, cB
	_, _ = cH, c1
	az = m.G0
	K = az - 224
	m.G0 = K
	Fn54970(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = K
d:
	aB = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aB, i(18515076), 4)))))
	if aC == 8 {
		n = 1
		goto e
	}
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if aD == 9 {
		n = 1
		goto e
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	n = base.B2i32(aE == 5)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = 1641
	*I(p.Add(a, v(u(d))+72)) = 339915
	cJ = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(d))+64)) = cJ
	f = c + 88
	Fn52839(m, f, d+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	switch L {
	case 0, 3:
		goto o
	default:
	}
	aG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(aG))
	aH = base.AtomicLoad32_8u(m, c, i(116))
	if aH != 1 {
		goto p
	}
	aI = 0
	base.AtomicStore32_8(m, c, i(116), aI)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	Fn57688(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = aM + 1
p:
	*I(p.Add(a, v(u(d))+76)) = 1641
	*I(p.Add(a, v(u(d))+72)) = 339915
	cK = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(d))+56)) = cK
	Fn52839(m, f, d+56)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8)))
	s = *J(p.Add(a, v(u(c))+208))
	l = *J(p.Add(a, v(u(c))+160))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4)))
	t = *J(p.Add(a, v(u(c))+224))
	aP = *I(p.Add(a, v(u(c))+200))
	cL = *J(p.Add(a, v(u(c))+192))
	aQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(aQ))
	aR = base.AtomicLoad32_8u(m, c, i(116))
	if aR != 1 {
		goto q
	}
	aS = 0
	base.AtomicStore32_8(m, c, i(116), aS)
	aT = *I(p.Add(a, v(u(c))+92))
	Fn57688(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = aW + 1
q:
	O = base.B2i32(t == l)
	if v(l) <= v(t) {
		goto r
	}
	y = base.I32_wrap_i64(t)
	H = t
s:
	aX = *I(p.Add(a, v(u(c))+124))
	aY = *I(p.Add(a, v(u(c))+148))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aX+(aY+-1)&y<<2)), 0, 4)))
	aZ = *I(p.Add(a, v(u(c))+120))
	a0 = Fn54971(m, P, aZ, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 10 {
		goto t
	}
	o = 1
b:
	*I(p.Add(a, v(u(d))+76)) = 1634
	*I(p.Add(a, v(u(d))+72)) = 339915
	cY = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(d))+8)) = cY
	Fn52839(m, c, d+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+76)) = 1641
	*I(p.Add(a, v(u(d))+72)) = 339915
	cZ = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, u(d))) = cZ
	Fn52839(m, f, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+120))
	b5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(b5)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	if T == -1 {
		goto u
	}
	b6 = Fn57604(m, T)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(q))+112)) = -1
u:
	W = *I(p.Add(a, v(u(q))+16))
	if W == -1 {
		goto v
	}
	b8 = Fn57604(m, W)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(q))+16)) = -1
v:
	D = c + 120
	if o != 0 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	if ca == 0 {
		goto f
	}
	cb = Fn54973(m, X)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn54970(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cb != 0 {
		E = 1
		goto w
	}
f:
	E = o
w:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	if ce|cf != 0 {
		goto g
	}
	cg = Fn54974(m, c+36, D)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(c))+120))
	if Z == 0 {
		goto g
	}
	ci = Fn54975(m, Z)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn9058(m, ci)
	a = m.M
g:
	*I(p.Add(a, v(u(c))+120)) = 0
	if E != 0 {
		goto x
	}
	aa = 3
y:
	*I(p.Add(a, v(u(c))+32)) = aa
	ck = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(ck))
	cl = base.AtomicLoad32_8u(m, c, i(116))
	if cl != 1 {
		goto z
	}
	cm = 0
	base.AtomicStore32_8(m, c, i(116), cm)
	cn = *I(p.Add(a, v(u(c))+92))
	Fn57688(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 0
	cq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = cq + 1
z:
	r = c
	F = O
	G = E
A:
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), u(ab))
	cr = base.AtomicLoad32_8u(m, r, i(28))
	if cr == ab {
		aj = F
		ak = G
		goto B
	}
	ae = r + 28
	af = r
	ag = F
	ah = G
C:
	ai = 0
	base.AtomicStore32_8(m, ae, ai, ai)
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	Fn57688(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = 0
	cw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = cw + 1
	aj = ag
	ak = ah
B:
	if ak == 0 {
		al = aj
		goto h
	}
	w = Fn52838(m, d+72, 3, 11839)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150376
	cy = Fn9639(m, w+4, 225305, 21)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto D
	}
	cH = Fn59015(m, w)
	a = m.M
	cI = m.ExcPending
	if cI == 0 {
		m.G0 = d + 224
		return
	}
a:
	return
i:
	cD = *I(p.Add(a, k[78]))
	Fn57679(m, cD, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *I(p.Add(a, k[78]))
	c1 = Fn57690(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d = am
	goto d
h:
	if al == 0 {
		goto d
	}
	am = d
	goto i
E:
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(ac))
	ad = 1
	cs = base.AtomicLoad32_8u(m, c, i(116))
	if cs != ad {
		am = d
		goto i
	}
	ae = c + 116
	af = f
	ag = ad
	ah = ac
	goto C
o:
	if n == 0 {
		goto E
	}
	*I(p.Add(a, v(u(c))+32)) = 5
	N = 1
	r = f
	F = N
	G = N
	goto A
c:
	if (base.B2i32(L == 2)|n)&1 == 0 {
		al = O
		goto h
	}
	o = n
	goto b
j:
	bd = base.B2i32(s == -1)
	if bd == 0 {
		goto F
	}
	z = 0
G:
	if (base.B2i32(cL == l)&base.B2i32(u(R) < u(aP))|z)&1 == 0 {
		goto k
	}
	be = *I(p.Add(a, v(u(c))+124))
	bf = *I(p.Add(a, v(u(c))+148))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(be+(bf+-1)&base.I32_wrap_i64(l)<<2)), 0, 4)))
	*I(p.Add(a, v(u(d))+76)) = 1641
	*I(p.Add(a, v(u(d))+72)) = 339915
	cP = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(d))+40)) = cP
	Fn52839(m, f, d+40)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if bh != 1 {
		goto H
	}
	e = *I(p.Add(a, v(u(c))+140))
	bi = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = bi
	A = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 1
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = cQ
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = bj
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = cR
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = cS
	cT = *J(p.Add(a, v(u(g))+40))
	*J(p.Add(a, v(u(e))+40)) = cT
	if A == 0 {
		goto I
	}
	bk = *I(p.Add(a, u(e)))
	bl = *I(p.Add(a, u(g)))
	base.MemoryCopy(m, bk, bl, A)
I:
	bm = *I(p.Add(a, u(e)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(bm)), 16, 8)))
	aq = 56
	ar = 65280
	as = 40
	at = 16711680
	au = 24
	av = 4278190080
	aw = 8
	*J(p.Add(a, v(u(e))+48)) = h<<(uint(aq)%64) | h&ar<<(uint(as)%64) | (h&at<<(uint(au)%64) | h&av<<(uint(aw)%64)) | (j(v(h)>>(uint(aw)%64))&av | j(v(h)>>(uint(au)%64))&at | (j(v(h)>>(uint(as)%64))&ar | j(v(h)>>(uint(aq)%64))))
	bn = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(bn))
	bo = base.AtomicLoad32_8u(m, c, i(116))
	if bo != 1 {
		goto J
	}
	bp = 0
	base.AtomicStore32_8(m, c, i(116), bp)
	bq = *I(p.Add(a, v(u(c))+92))
	Fn57688(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 0
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = bt + 1
J:
	C = 1
	bu = *I(p.Add(a, v(u(c))+120))
	bv = Fn54971(m, e, bu, C)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 10 {
		o = C
		goto b
	}
	bx = 0
	by = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427061, 1))))
	if by&1 == bx {
		goto l
	}
	S = 0
	bz = 18458584
	ax = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, S, i(18458584), 8)))))
	ay = ax + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, S, i(18458584), 8))), v(ay))
	cU = *J(p.Add(a, base.MemoryEA(m, 0, 18458592, 8)))
	if ax < cU {
		goto l
	}
	*J(p.Add(a, k[79])) = ay
l:
	if z == 0 {
		goto K
	}
	*I(p.Add(a, v(u(d))+76)) = 1641
	*I(p.Add(a, v(u(d))+72)) = 339915
	cV = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(d))+32)) = cV
	Fn52839(m, f, d+32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, v(u(c))+136))
	bC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(bC))
	bD = base.AtomicLoad32_8u(m, c, i(116))
	if bD != 1 {
		goto L
	}
	bE = 0
	base.AtomicStore32_8(m, c, i(116), bE)
	bF = *I(p.Add(a, v(u(c))+92))
	Fn57688(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = bI + 1
L:
	bJ = *I(p.Add(a, v(u(c))+120))
	bK = Fn54971(m, bB, bJ, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 10 {
		o = C
		goto b
	}
K:
	*I(p.Add(a, v(u(d))+76)) = 1641
	*I(p.Add(a, v(u(d))+72)) = 339915
	cW = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(d))+24)) = cW
	Fn52839(m, f, d+24)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(c))+232)) = bN + 32
H:
	bO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(bO))
	bP = base.AtomicLoad32_8u(m, c, i(116))
	if bP != 1 {
		goto k
	}
	bQ = 0
	base.AtomicStore32_8(m, c, i(116), bQ)
	bR = *I(p.Add(a, v(u(c))+92))
	Fn57688(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	bU = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = bU + 1
k:
	*I(p.Add(a, v(u(d))+76)) = 1641
	*I(p.Add(a, v(u(d))+72)) = 339915
	cX = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(d))+16)) = cX
	Fn52839(m, f, d+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if s == -1 {
		goto m
	}
	if x == -1 {
		goto M
	}
	if v(s) <= v(x) {
		goto m
	}
M:
	*J(p.Add(a, v(u(c))+216)) = s
m:
	bW = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(bW))
	bX = base.AtomicLoad32_8u(m, c, i(116))
	if bX != 1 {
		goto c
	}
	bY = 0
	base.AtomicStore32_8(m, c, i(116), bY)
	bZ = *I(p.Add(a, v(u(c))+92))
	Fn57688(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = 0
	b2 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = b2 + 1
	goto c
r:
	if t != l {
		goto c
	}
	R = aO
	goto j
N:
	R = 32
	goto j
t:
	a2 = 0
	a3 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427061, 1))))
	if a3&2 == a2 {
		goto n
	}
	Q = 0
	a4 = 18458680
	an = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18458680), 8)))))
	ao = an + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, Q, i(18458680), 8))), v(ao))
	cM = *J(p.Add(a, base.MemoryEA(m, 0, 18458688, 8)))
	if an < cM {
		goto n
	}
	*J(p.Add(a, k[80])) = ao
n:
	*I(p.Add(a, v(u(d))+76)) = 1641
	*I(p.Add(a, v(u(d))+72)) = 339915
	cN = *J(p.Add(a, v(u(d))+72))
	*J(p.Add(a, v(u(d))+48)) = cN
	Fn52839(m, f, d+48)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = 3
	*J(p.Add(a, v(u(c))+216)) = H
	*I(p.Add(a, v(u(c))+232)) = 32
	cO = *J(p.Add(a, v(u(c))+224))
	*J(p.Add(a, v(u(c))+224)) = cO + 1
	a6 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(a6))
	a7 = base.AtomicLoad32_8u(m, c, i(116))
	if a7 != 1 {
		goto O
	}
	a8 = 0
	base.AtomicStore32_8(m, c, i(116), a8)
	a9 = *I(p.Add(a, v(u(c))+92))
	Fn57688(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = bc + 1
O:
	ap = H + 1
	if l != ap {
		y = y + 1
		H = ap
		goto s
	}
	goto N
F:
	z = base.B2i32(x == -1) | base.B2i32(v(x) < v(s))
	goto G
x:
	aa = 5
	goto y
D:
	cA = i(m.ExcTag)
	c0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	cB = Fn59015(m, w)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(c0)
		m.ExcPending = 1
	}
	goto a
}
func Fn57733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bP, bQ, c, ap, r, n, aq, bR, O, d, bS, bT, bU, bV, s, P i
	var ar, as, at, o, au, Q, R, bW, bX, t, av, aw, bY, ax, bZ, b0 i
	var b1, b2, b3, ay, az, b4, T, b5, b6, aA, b7, aB, b8, w, b9, g i
	var aC, aD, ca, aE, aF, aG, aH, cb, aI, U, cc, cd, aJ, ce, aK, cf i
	var cg, ch, aL, ci, V, cj, ck, aM, W, cl, aN, aO, aP, aQ, f, x i
	var cm, aR, aS, aT, aU, cn, q, y, co, l, cp, cq, cr, X, Y, Z i
	var aV, cs, aa, ab, ac, ct, cu, aW, aX, cv, ad, aY, aZ, a0, a1, ae i
	var a2, a3, cw, a4, cx, a5, a6, a7, a8, z, a9, ba, bb, af, cy, bc i
	var A, C, D, bd, cz, cA, be, bf, cB, bg, ag, bh, bi, cC, bj, cD i
	var bk, cE, bl, bm, cF, cG, bn, cH, cI, ah, cJ, bo, ai, cK, bp, aj i
	var ak, cL, cM, cN, bq, br, cO, al, bs, am, cP, bt, an, e, ao, cQ i
	var bu, cR, cS, cT, bv, cU, cV, cW, bw, cX, E, bx, by, bz, F, bA i
	var bB, bC, cY, cZ, c0, c1, G, bD, bE, bF, K, bG, bH, bI, c2, c3 i
	var c4, c5, c6, L, bJ, bK, bL, N, bM, bN, bO, c7, c8, c9, da, db i
	var dc, dd, de j
	_, _, _ = cZ, c3, c8
	bP = 0
	bQ = m.G0
	c = bQ - 560
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = bP
	*I(p.Add(a, v(u(c))+144)) = 100
	n = r + -1
	aq = n & l0
	if aq&-5 == 112 {
		goto b
	}
	bR = 0
	O = bR - r
	d = O & l0
	bS = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if bS != 0 {
		goto e
	}
	switch aq + -99 {
	case 0, 2:
		goto c
	default:
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 54, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if l3 == bT<<8|bU {
		goto c
	}
	bV = i(*S(p.Add(a, v(u(d))+42)))
	if -1 < bV {
		goto i
	}
	s = d + 99
	P = s & O
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 97, 2))))
	as = 8
	at = (ar<<(uint(as)%32) | i(u(ar)>>(uint(as)%32))) & 65535
	if at != 0 {
		goto j
	}
	o = 0
k:
	if u(r) <= u(o) {
		goto l
	}
	if o != 0 {
		goto m
	}
	au = 0
n:
	if au == l0 {
		goto c
	}
e:
	aw = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 2))) = h(aw)
	if ap == aw {
		goto o
	}
	bY = *I(p.Add(a, v(u(l1))+64))
	ax = d + 48
	bZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(bY+n&ax)), 0, 2))) = h(bZ)
o:
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 232, 8)))
	*J(p.Add(a, v(u(l1))+232)) = dc + 1
	*I(p.Add(a, v(u(c))+128)) = 0
	b0 = Fn57547(m, l5, l0, l2, 75, 2, c+128)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto p
	}
	b2 = *I(p.Add(a, v(u(c))+128))
	b3 = *I(p.Add(a, k[76]))
	ay = (b3 + -1) & l0
	az = 8
	b4 = ay<<(uint(az)%32) | i(u(ay&65280)>>(uint(az)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 2))) = h(b4)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 552, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 520, 4)))
	b6 = *I(p.Add(a, v(u(c))+128))
	aA = b6 - T + 2
	*I(p.Add(a, v(u(T))+520)) = aA
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 560, 4)))
	aB = -16777217
	*I(p.Add(a, v(u(l5))+560)) = b7 - b5&aB + aA&aB
p:
	if ap == 0 {
		goto q
	}
	b8 = i(*S(p.Add(a, v(u(d))+42)))
	if 0 <= b8 {
		goto r
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 1100, 4)))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 14862257, 1))))
	if b9 != 1 {
		goto s
	}
	*I(p.Add(a, v(u(l5))+1100)) = 1
s:
	g = l0
	aC = c + 144
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+128)) = 0
	*I(p.Add(a, v(u(c))+124)) = 968
	*I(p.Add(a, v(u(c))+120)) = 515924
	*I(p.Add(a, v(u(c))+140)) = l1
	*I(p.Add(a, v(u(c))+132)) = g
	dd = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+40)) = dd
	aD = Fn59087(m, g, l2, aC, -1, c+40, c+556)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aE = 0
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-2)), 0, 2))))
	aG = 8
	aH = (aF<<(uint(aG)%32) | i(u(aF)>>(uint(aG)%32))) & 65535
	if aH == aE {
		U = aE
		goto u
	}
	cb = 0
	aI = *I(p.Add(a, k[76]))
	U = (cb-aI)&g + (aI+-1)&(g+aH)
u:
	Fn57713(m, c+128, l2, aD, l5)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, k[76]))
	if (cd+-1)&U != 112 {
		g = U
		aC = aD
		goto t
	}
	aJ = *I(p.Add(a, v(u(c))+556))
	if aJ == 0 {
		goto v
	}
	Fn57725(m, aJ)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
v:
	aK = *I(p.Add(a, v(u(l5))+1100))
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK<<2+w)), 14862256, 1))))
	if cf != 1 {
		goto w
	}
	*I(p.Add(a, v(u(l5))+1100)) = w
w:
	if w != 2 {
		goto b
	}
	if aK != 2 {
		goto b
	}
	cg = i(*B(p.Add(a, v(u(l5))+1090)))
	if cg != 1 {
		goto f
	}
	ch = *I(p.Add(a, v(u(l5))+1092))
	Fn57557(m, 18416520, ch)
	a = m.M
	aL = 0
	*I(p.Add(a, v(u(l5))+1092)) = aL
	*B(p.Add(a, v(u(l5))+1090)) = b(aL)
	ci = *I(p.Add(a, v(u(l5))+1100))
	if ci != 2 {
		goto f
	}
	*I(p.Add(a, v(u(l5))+1100)) = 0
f:
	*I(p.Add(a, v(u(l5))+1100)) = 2
b:
	m.G0 = c + 560
	return
c:
	Fn57723(m, l1, l2, l5)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto b
x:
	L = *I(p.Add(a, v(u(y))+34))
	bJ = 24
	bK = 65280
	bL = 8
	N = *I(p.Add(a, v(u(y))+4))
	bM = 24
	bN = 65280
	bO = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = N<<(uint(bM)%32) | N&bN<<(uint(bO)%32) | (i(u(N)>>(uint(bO)%32))&bN | i(u(N)>>(uint(bM)%32)))
	*I(p.Add(a, v(u(c))+12)) = L<<(uint(bJ)%32) | L&bK<<(uint(bL)%32) | (i(u(L)>>(uint(bL)%32))&bK | i(u(L)>>(uint(bJ)%32)))
	*I(p.Add(a, u(c))) = l
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = (q + -1) & f
	c7 = *I(p.Add(a, k[77]))
	c8 = Fn9386(m, c7, 1557723, c)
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
r:
	Fn58989(m, 1435340, 515924, 955)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 34, 4)))
	bD = 24
	bE = 65280
	bF = 8
	K = *I(p.Add(a, v(u(R))+4))
	bG = 24
	bH = 65280
	bI = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = K<<(uint(bG)%32) | K&bH<<(uint(bI)%32) | (i(u(K)>>(uint(bI)%32))&bH | i(u(K)>>(uint(bG)%32)))
	*I(p.Add(a, v(u(c))+92)) = G<<(uint(bD)%32) | G&bE<<(uint(bF)%32) | (i(u(G)>>(uint(bF)%32))&bE | i(u(G)>>(uint(bD)%32)))
	*I(p.Add(a, v(u(c))+80)) = t
	*I(p.Add(a, v(u(c))+88)) = Q
	*I(p.Add(a, v(u(c))+84)) = n & Q
	c2 = *I(p.Add(a, k[77]))
	c3 = Fn9386(m, c2, 1557723, c+80)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 34, 4)))
	bx = 24
	by = 65280
	bz = 8
	F = *I(p.Add(a, v(u(P))+4))
	bA = 24
	bB = 65280
	bC = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = F<<(uint(bA)%32) | F&bB<<(uint(bC)%32) | (i(u(F)>>(uint(bC)%32))&bB | i(u(F)>>(uint(bA)%32)))
	*I(p.Add(a, v(u(c))+60)) = E<<(uint(bx)%32) | E&by<<(uint(bz)%32) | (i(u(E)>>(uint(bz)%32))&by | i(u(E)>>(uint(bx)%32)))
	*I(p.Add(a, v(u(c))+48)) = o
	*I(p.Add(a, v(u(c))+56)) = s
	*I(p.Add(a, v(u(c))+52)) = n & s
	cY = *I(p.Add(a, k[77]))
	cZ = Fn9386(m, cY, 1557723, c+48)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Q = d + 101
	R = Q & O
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 1))))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 1))))
	t = bW<<8 | bX
	if u(r) <= u(t) {
		goto y
	}
	if t != 0 {
		goto z
	}
	av = 0
A:
	if av == l0 {
		goto c
	}
	goto e
j:
	o = n & (s + at)
	goto k
m:
	au = P + o
	goto n
z:
	av = R + t
	goto A
a:
	return
q:
	V = Fn57730(m, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = i(*S(p.Add(a, v(u(d))+42)))
	if ck < 0 {
		goto B
	}
	aM = 116
C:
	W = Fn57730(m, d+aM)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if l3 == -1 {
		goto D
	}
	if l4 != -1 {
		aa = l3
		ab = l4
		goto g
	}
D:
	aN = 0
	aO = aN
	aP = aN
	aQ = c + 144
	f = l0
E:
	*I(p.Add(a, v(u(c))+116)) = 1002
	*I(p.Add(a, v(u(c))+112)) = 515924
	de = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+32)) = de
	x = Fn59087(m, f, l2, aQ, -1, c+32, c+556)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 2))))
	aS = 8
	aT = aR<<(uint(aS)%32) | i(u(aR)>>(uint(aS)%32))
	aU = aT & 65535
	cn = 0
	q = *I(p.Add(a, k[76]))
	y = (cn - q) & f
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 42, 1))))
	if -1 < co {
		l = aU
		goto h
	}
	if aT&65535 != 0 {
		goto F
	}
	l = 0
h:
	if u(q) <= u(l) {
		goto x
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(x+8+cp<<2)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	X = cq + aP + cr
	Y = aO + 1
	if l != 0 {
		goto G
	}
	Z = 0
H:
	if (q+-1)&Z&-5 != 112 {
		aO = Y
		aP = X
		aQ = x
		f = Z
		goto E
	}
	aV = *I(p.Add(a, v(u(c))+556))
	if aV == 0 {
		aa = Y
		ab = X
		goto g
	}
	Fn57725(m, aV)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aa = Y
	ab = X
g:
	ac = 0
	ct = i(*S(p.Add(a, v(u(d))+42)))
	if ct < ac {
		goto I
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-6)), 0, 1))))
	aW = cu & 15
	if aW != 0 {
		A = ac
		C = l0
		D = aW
		goto d
	}
	aX = 0
	cv = *I(p.Add(a, k[76]))
	ad = l0
	aY = aX
J:
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad+-2)), 0, 2))))
	a0 = 8
	a1 = (aZ<<(uint(a0)%32) | i(u(aZ)>>(uint(a0)%32))) & 65535
	ae = ad&(aX-cv) + a1
	if a1 != 0 {
		goto K
	}
	a2 = 0
L:
	a3 = aY + 1
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+-6)), 0, 1))))
	a4 = cw & 15
	if a4 == 0 {
		ad = a2
		aY = a3
		goto J
	}
	A = a3
	C = ae
	D = a4
d:
	bd = Fn57716(m, C)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = 0
	be = *I(p.Add(a, k[76]))
	bf = d + (be - bd<<1) + -10
	cB = i(*S(p.Add(a, v(u(d))+42)))
	if cB < cA {
		goto M
	}
	bg = 116
N:
	ag = (be + -1) & (d + bg)
	bh = 8
	bi = ag & 65280
	cC = ag<<(uint(bh)%32) | i(u(bi)>>(uint(bh)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 2))) = h(cC)
	bj = 0
	cD = *I(p.Add(a, k[76]))
	bk = (bj - cD) & bf
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(bk)), 42, 1))))
	if cE < bj {
		goto O
	}
	bl = -6
P:
	bm = bk + bi + ag&255 + bl
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))))
	cG = cF&240 | (D - A)
	*B(p.Add(a, u(bm))) = b(cG)
	bn = bd + 1
	*B(p.Add(a, v(u(d))+39)) = b(bn)
	cH = i(u(bn) >> 8)
	*B(p.Add(a, v(u(d))+38)) = b(cH)
	cI = 0
	ah = *I(p.Add(a, k[76]))
	cJ = i(*S(p.Add(a, v(u(d))+42)))
	if cJ < cI {
		goto Q
	}
	bo = 116
R:
	ai = (ah + -1) & (d + bo)
	cK = i(*S(p.Add(a, base.MemoryEA(m, v(u((0-ah)&V)), 42, 1))))
	if -1 < cK {
		aj = ai
		goto S
	}
	if ai != 0 {
		goto T
	}
	bp = 0
U:
	aj = bp
S:
	ak = 8
	cL = aj<<(uint(ak)%32) | i(u(aj&65280)>>(uint(ak)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(V+-2)), 0, 2))) = h(cL)
	cM = i(*B(p.Add(a, v(u(d))+44)))
	cN = i(*B(p.Add(a, v(u(d))+45)))
	bq = cM<<(uint(ak)%32) | cN
	if bq != 0 {
		goto V
	}
	br = 0
W:
	cO = 0
	al = *I(p.Add(a, k[76]))
	bs = -1
	am = br & (al + bs)
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u((cO-al)&W)), 42, 1))))
	if bs < cP {
		an = am
		goto X
	}
	if am != 0 {
		goto Y
	}
	bt = 0
Z:
	an = bt
X:
	e = 8
	ao = 65280
	cQ = an<<(uint(e)%32) | i(u(an&ao)>>(uint(e)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(W+-2)), 0, 2))) = h(cQ)
	bu = l0 - d
	*B(p.Add(a, v(u(d))+45)) = b(bu)
	cR = i(u(bu) >> (uint(e) % 32))
	*B(p.Add(a, v(u(d))+44)) = b(cR)
	cS = i(*B(p.Add(a, v(u(d))+46)))
	cT = i(*B(p.Add(a, v(u(d))+47)))
	bv = cS<<(uint(e)%32) | cT + ab
	cU = bv<<(uint(e)%32) | i(u(bv&ao)>>(uint(e)%32))
	*H(p.Add(a, v(u(d))+46)) = h(cU)
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 54, 1))))
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	bw = cV<<(uint(e)%32) | cW - aa
	cX = bw<<(uint(e)%32) | i(u(bw&ao)>>(uint(e)%32))
	*H(p.Add(a, v(u(d))+54)) = h(cX)
	goto b
B:
	aM = 112
	goto C
F:
	l = (q + -1) & (f + aU)
	goto h
G:
	Z = y + l
	goto H
I:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	a5 = cx & 15
	if a5 != 0 {
		A = ac
		C = l0
		D = a5
		goto d
	}
	a6 = 0
	a7 = *I(p.Add(a, k[76]))
	a8 = a6
	z = l0
aa:
	a9 = a8 + 1
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+-2)), 0, 2))))
	bb = 8
	af = z&(a6-a7) + (a7+-1)&(z+(ba<<(uint(bb)%32)|i(u(ba)>>(uint(bb)%32)))&65535)
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-5)), 0, 1))))
	bc = cy & 15
	if bc == 0 {
		a8 = a9
		z = af
		goto aa
	}
	A = a9
	C = af
	D = bc
	goto d
K:
	a2 = ae
	goto L
M:
	bg = 112
	goto N
O:
	bl = -5
	goto P
Q:
	bo = 112
	goto R
T:
	bp = ai - (ah+65535)&V
	goto U
V:
	br = d + bq
	goto W
Y:
	bt = am - (al+65535)&W
	goto Z
}
func Fn58215(m *base.Module, l0 int32) {
	a := m.M
	var aW, c, aX, aY, g, aZ, s, ab, ac, ad, D, ae, af, ag, E, ah i
	var a0, F, a1, t, G, ai, H, K, a2, a3, a4, a5, a6, k, a7, aj i
	var a8, ak, a9, al, ba, w, L, am, an, l, bb, f, bc, ao, bd, be i
	var ap, x, aq, ar, as, N, bf, at, au, av, O, aw, bg, P, bh, y i
	var Q, ax, R, S, bi, bj, ay, az, bk, T, bl, V, W, bm, aA, bn i
	var aB, bo, bp, d, bq, aC, br, aD, bs, bt, bu, bv, bw, bx, by, bz i
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, n i
	var bP, bQ, bR, bS, bT, bU, bV, e, aE, bW, h, X, bX, Y, bY, aF i
	var aG, aH, o, aI, bZ, b0, aJ, b1, aK, b2, b3, b4, b5, b6, b7, b8 i
	var Z, z, b9, ca, aL, q, A, aM, aN, cb, aO, aP, C, cc, cd, ce i
	var cf, aQ, cg, aa, aR, aS, r, ch, ci, cj, ck, cl, cm, cn, co, cp i
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, aT, cz, cA i
	var aU, cB, cC, cD, cE, aV, cF, cG, cH, cI, cJ, cK, cL, cM, cN j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bl, bm, bC, bF, bH, bJ, bL, bN, bU, b5, b7, cc, cm, cr
	aW = m.G0
	c = aW - 48
	m.G0 = c
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if aX == 0 {
		goto i
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if aY != 1 {
		goto r
	}
	g = Fn9055(m, 20)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if g == 0 {
		goto s
	}
	aU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aU
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+5)), 0, 8))) = aU
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if u(ab) <= u(s) {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = g
	K = s + 4
j:
	*I(p.Add(a, v(u(l0))+148)) = K
	a2 = *I(p.Add(a, v(u(l0))+64))
	Fn57688(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(l0))+144))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	Fn58208(m, l0, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
i:
	m.G0 = c + 48
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aT = Fn9036(m, 4)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = 9706628
	Fn9040(m, aT, 9706744, 3542)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58217(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn58989(m, 1083143, 517356, 1463)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	k = *I(p.Add(a, v(u(l0))+4))
	if k == 0 {
		goto u
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	aj = *I(p.Add(a, v(u(l0))+144))
	if u(k) <= u((a7-aj)>>2) {
		goto l
	}
	if 1073741824 <= u(k) {
		goto k
	}
	a8 = *I(p.Add(a, v(u(l0))+148))
	ak = Fn58216(m, k)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	al = ak + (a8 - aj)
	ba = *I(p.Add(a, v(u(l0))+148))
	w = *I(p.Add(a, v(u(l0))+144))
	L = ba - w
	am = al - L
	if L == 0 {
		goto v
	}
	base.MemoryCopy(m, am, w, L)
v:
	*I(p.Add(a, v(u(l0))+152)) = ak + k<<2
	*I(p.Add(a, v(u(l0))+148)) = al
	*I(p.Add(a, v(u(l0))+144)) = am
	if w == 0 {
		goto l
	}
	Fn9058(m, w)
	a = m.M
l:
	an = c + 4
	l = 0
w:
	bb = *I(p.Add(a, v(u(l0))+4))
	if u(bb) <= u(l) {
		goto f
	}
	f = Fn9055(m, 20)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if f != 0 {
		goto x
	}
	ao = Fn9036(m, 4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 9706628
	Fn9040(m, ao, 9706744, 3542)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
b:
	return
t:
	ac = *I(p.Add(a, v(u(l0))+144))
	ad = s - ac
	D = ad>>2 + 1
	if 1073741824 <= u(D) {
		goto k
	}
	ae = ab - ac
	af = ae >> 1
	if u(D) < u(af) {
		goto y
	}
	ag = D
z:
	if u(ae) < 2147483644 {
		goto A
	}
	E = 1073741823
B:
	ah = Fn58216(m, E)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	F = ah + ad
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = g
	a1 = *I(p.Add(a, v(u(l0))+148))
	t = *I(p.Add(a, v(u(l0))+144))
	G = a1 - t
	ai = F - G
	if G == 0 {
		goto C
	}
	base.MemoryCopy(m, ai, t, G)
C:
	*I(p.Add(a, v(u(l0))+152)) = ah + E<<2
	H = F + 4
	*I(p.Add(a, v(u(l0))+148)) = H
	*I(p.Add(a, v(u(l0))+144)) = ai
	if t == 0 {
		K = H
		goto j
	}
	Fn9058(m, t)
	a = m.M
	K = H
	goto j
y:
	ag = af
	goto z
A:
	E = ag
	goto B
f:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Fn57688(m, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	goto i
a:
	cq = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	if cq == 0 {
		goto D
	}
	m.ExcPending = 1
	goto b
x:
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = ap
	*I(p.Add(a, u(f))) = l
	*J(p.Add(a, v(u(f))+4)) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 1))) = b(ap)
	x = *I(p.Add(a, v(u(l0))+148))
	aq = *I(p.Add(a, v(u(l0))+152))
	if u(aq) <= u(x) {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = f
	S = x + 4
m:
	*I(p.Add(a, v(u(l0))+148)) = S
	bi = *I(p.Add(a, v(u(l0))+144))
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 18426148, 4)))
	ay = l + 1
	az = Fn53168(m, c+16, bj, ay)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, u(c))) = T
	if T == 0 {
		goto F
	}
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, T, i(4), 4))), base.Ui32(i(1))))
F:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+4)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, v(u(c))+8)) = W
	if W == 0 {
		goto G
	}
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, W, i(4), 4))), base.Ui32(i(1))))
G:
	aA = Fn9012(m, 4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	aB = Fn8057(m, aA)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = aB
	d = Fn9012(m, 44)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto g
	}
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = cC
	*I(p.Add(a, u(d))) = aB
	cD = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = cD
	cE = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = cE
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = l0
	aC = 0
	*I(p.Add(a, v(u(d))+32)) = aC
	*I(p.Add(a, v(u(d))+28)) = 24110
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bi+l<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = br
	*I(p.Add(a, v(u(c))+44)) = aC
	aV = 0
	*J(p.Add(a, v(u(c))+24)) = aV
	*J(p.Add(a, v(u(c))+32)) = aV
	aD = Fn9533(m, c+12, 0, 24111, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto n
	}
	if aD == 0 {
		goto I
	}
	Fn8001(m, aD, 476932)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto n
	}
	goto c
E:
	ar = *I(p.Add(a, v(u(l0))+144))
	as = x - ar
	N = as>>2 + 1
	if u(N) < 1073741824 {
		goto J
	}
	Fn58217(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto c
J:
	at = aq - ar
	au = at >> 1
	if u(N) < u(au) {
		goto K
	}
	av = N
L:
	if u(at) < 2147483644 {
		goto M
	}
	O = 1073741823
N:
	aw = Fn58216(m, O)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	P = aw + as
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = f
	bh = *I(p.Add(a, v(u(l0))+148))
	y = *I(p.Add(a, v(u(l0))+144))
	Q = bh - y
	ax = P - Q
	if Q == 0 {
		goto O
	}
	base.MemoryCopy(m, ax, y, Q)
O:
	*I(p.Add(a, v(u(l0))+152)) = aw + O<<2
	R = P + 4
	*I(p.Add(a, v(u(l0))+148)) = R
	*I(p.Add(a, v(u(l0))+144)) = ax
	if y == 0 {
		S = R
		goto m
	}
	Fn9058(m, y)
	a = m.M
	S = R
	goto m
K:
	av = au
	goto L
M:
	O = av
	goto N
P:
	bL = Fn8048(m, c+12)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn8028(m, c+36)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+32))
	if n == 0 {
		goto o
	}
	bP = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(i(-1))))
	if bP != 0 {
		goto o
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	m.T0[bR].(func(*base.Module, i))(m, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	Fn7929(m, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
o:
	bU = Fn8033(m, c+24)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+132))
	aE = *I(p.Add(a, v(u(l0))+136))
	if u(aE) <= u(e) {
		goto Q
	}
	cJ = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = cJ
	bW = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = bW
	*I(p.Add(a, v(u(l0))+132)) = e + 12
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, v(u(c))+8)) = 0
h:
	cm = Fn8033(m, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, v(u(l0))+132))
	Fn59063(m, co+-12)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	l = ay
	goto w
d:
	bE = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bF = Fn53173(m, an)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn8033(m, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn53174(m, az)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
H:
	bp = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, aA, 4)
	a = m.M
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto d
I:
	Fn8050(m, c+12)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto p
	}
	if V == 0 {
		goto R
	}
	bz = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	if bz == 1 {
		goto P
	}
R:
	Fn58989(m, 975403, 340155, 312)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto p
	}
	goto c
g:
	bw = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn53170(m, c+44, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto d
n:
	bu = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn58219(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto g
	}
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto g
p:
	bB = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = Fn8048(m, c+12)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto d
	}
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto d
Q:
	h = *I(p.Add(a, v(u(l0))+128))
	X = e - h
	bX = base.I32_div_s(X, i(12))
	Y = bX + 1
	if u(Y) < 357913942 {
		goto S
	}
	Fn58220(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto e
	}
	goto c
q:
	z = Z + X
	b9 = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = b9
	cL = *J(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 8))) = cL
	*I(p.Add(a, u(c))) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	ca = base.I32_div_s(X, i(-12))
	aL = z + ca*12
	if h == e {
		aa = h
		goto T
	}
	q = h
	A = aL
U:
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = cM
	aM = 8
	aN = q + aM
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+aM)), 0, 4))) = cb
	*J(p.Add(a, u(q))) = 0
	*I(p.Add(a, u(aN))) = 0
	aO = 12
	aP = q + aO
	if aP != e {
		q = aP
		A = A + aO
		goto U
	}
	C = h
V:
	cc = Fn53173(m, C+4)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn8033(m, C)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aQ = 12
	if ce+aQ != e {
		C = C + aQ
		goto V
	}
	cg = *I(p.Add(a, v(u(l0))+128))
	aa = cg
T:
	*I(p.Add(a, v(u(l0))+128)) = aL
	aR = 12
	aS = z + aR
	*I(p.Add(a, v(u(l0))+132)) = aS
	*I(p.Add(a, v(u(l0))+136)) = Z + o*aR
	if aa == 0 {
		goto W
	}
	Fn9058(m, aa)
	a = m.M
W:
	*I(p.Add(a, v(u(l0))+132)) = aS
	r = *I(p.Add(a, v(u(c))+8))
	if r == 0 {
		goto h
	}
	ch = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(i(-1))))
	if ch != 0 {
		goto h
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 8, 4)))
	m.T0[cj].(func(*base.Module, i))(m, r)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	Fn7929(m, r)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto h
e:
	b4 = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = Fn53173(m, an)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn8033(m, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
S:
	aF = base.I32_div_s(aE-h, i(12))
	aG = aF << 1
	if u(Y) < u(aG) {
		goto X
	}
	aH = Y
Y:
	if u(aF) < 178956970 {
		goto Z
	}
	o = 357913941
aa:
	if o == 0 {
		Z = 0
		goto q
	}
	if u(o) < 357913942 {
		goto ab
	}
	aI = Fn9036(m, 4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = 9706648
	Fn9040(m, aI, 9706704, 3542)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto e
	}
	goto c
X:
	aH = aG
	goto Y
Z:
	o = aH
	goto aa
ab:
	aJ = Fn9055(m, o*12)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto e
	}
	if aJ != 0 {
		Z = aJ
		goto q
	}
	aK = Fn9036(m, 4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = 9706628
	Fn9040(m, aK, 9706744, 3542)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto e
	}
	goto c
D:
	m.G0 = c
	cr = Fn9042(m, i(cN))
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	ct = 121
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(124), 4))), u(ct))
	Fn9043(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn58881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aY, b, aZ, a0, af, a1, a2, a3, a4, ag, O, w, ah, ai, aj, ay i
	var a5, ak, al, P, az, am, an, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, aA, aB, bg, Q, bh, bi, bj, bk, bl, bm, bn, ao, d, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, bx, x, c, f, l, by, R, ap, aC i
	var aD, y, e, z, bz, aq, aE, S, bA, n, aF, bB, o, aG, T, bC i
	var ar, A, bD, as, bE, W, bF, C, aH, bG, X, bH, at, bI, bJ, q i
	var g, D, aI, bK, Y, bL, aJ, aK, E, F, bM, au, aL, r, s, h i
	var G, aM, bN, Z, bO, aN, aO, H, K, bP, av, aP, t, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, L i
	var co, aa, ab, cp, cq, cr, cs, ct, cu, ac, cv, cw, N, cx, cy, cz i
	var cA, cB, cC, cD, cE, cF i
	var cG, cH, ad, aw, aQ, cI, cJ, ae, cK, cL, aR, aS, cM, aT, aU, aV j
	var cN, aW, ax, cO, cP, cQ, cR, cS, aX j
	_, _, _, _, _, _, _, _ = a5, bl, bw, b3, ce, cg, cp, cC
	aY = m.G0
	b = aY - 128
	m.G0 = b
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if 3 <= u(aZ+-2) {
		goto y
	}
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if cG != 0 {
		af = 1
		goto z
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	af = base.B2i32(a0 == 3)
z:
	base.MemoryFill(m, b+48, i(0), i(72))
	if l1 == 0 {
		goto A
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	Fn55733(m, a1+80, l0, b+48)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto B
	}
A:
	if af == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = 599
	*I(p.Add(a, v(u(b))+120)) = 338297
	cH = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+40)) = cH
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, a3+440, b+40)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
C:
	ad = *J(p.Add(a, v(u(l0))+48))
	if ad == 0 {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 628, 4)))
	w = *I(p.Add(a, v(u(ag))+624))
	if O != w {
		goto D
	}
	P = w
	az = w
E:
	am = P + 8
	an = az - am
	if O == am {
		goto h
	}
	if an == 0 {
		goto h
	}
	base.MemoryCopy(m, P, am, an)
h:
	*I(p.Add(a, v(u(ag))+628)) = P + an
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 1))))
	if a6 != 0 {
		goto e
	}
	a7 = *I(p.Add(a, v(u(l0))+384))
	if a7 == 0 {
		goto e
	}
	a8 = *I(p.Add(a, k[81]))
	Fn58882(m, a8+536, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l0))+72))
	if ba == 0 {
		goto e
	}
	bb = *I(p.Add(a, k[81]))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 64, 4)))
	Fn57913(m, bc, l0+72, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
e:
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if be != 3 {
		goto F
	}
	bf = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 49856, 4)))
	if aB == bf {
		goto G
	}
	*I(p.Add(a, v(u(aA))+v(k[82]))) = aB + -1
F:
	if af == 0 {
		goto i
	}
	bg = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Q, i(440), 4))), u(bg))
	bh = base.AtomicLoad32_8u(m, Q, i(468))
	if bh != 1 {
		goto i
	}
	bi = 0
	base.AtomicStore32_8(m, Q, i(468), bi)
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 444, 4)))
	Fn57688(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 0
	bm = *I(p.Add(a, k[75]))
	*I(p.Add(a, k[75])) = bm + 1
i:
	aQ = *J(p.Add(a, v(u(l0))+48))
	if aQ == 0 {
		goto H
	}
	bn = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = 1927
	*I(p.Add(a, v(u(b))+120)) = 503479
	cI = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+32)) = cI
	ao = bn + base.I32_wrap_i64(aQ)&255*192
	d = ao + 704
	Fn52839(m, d, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+124)) = 1897
	*I(p.Add(a, v(u(b))+120)) = 503479
	cJ = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+24)) = cJ
	Fn52839(m, l0, b+24)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	bq = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(bq))
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(br))
	bs = base.AtomicLoad32_8u(m, l0, i(28))
	if bs != 1 {
		goto I
	}
	bt = 0
	base.AtomicStore32_8(m, l0, i(28), bt)
	bu = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto f
	}
	bw = 0
	bx = *I(p.Add(a, k[75]))
	*I(p.Add(a, k[75])) = bx + 1
I:
	x = ao + 800
	ae = *J(p.Add(a, v(u(l0))+48))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if c == 0 {
		goto b
	}
	f = base.I32_wrap_i64(j(v(ae) >> 8))
	l = base.I32_popcnt(c)
	if 1 < u(l) {
		goto J
	}
	R = (c + -1) & f
j:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ap+R<<2)), 0, 4)))
	if aC == 0 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if aD == 0 {
		goto b
	}
	y = c + -1
	e = aD
K:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if z == f {
		goto L
	}
	if 1 < u(l) {
		goto M
	}
	aq = z & y
k:
	if aq == R {
		goto l
	}
b:
	cL = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(120), 8)))))
	if cL != ae {
		goto N
	}
	aR = ae + 256
	*J(p.Add(a, v(u(b))+120)) = aR
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if bJ == 0 {
		ax = aR
		goto m
	}
	q = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if g == q {
		r = q
		goto c
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8)))
	D = base.I32_wrap_i64(j(v(aS) >> 8))
	aI = base.I32_popcnt(g)
	if 1 < u(aI) {
		goto O
	}
	Y = (g + -1) & D
n:
	bL = *I(p.Add(a, u(x)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bL+Y<<2)), 0, 4)))
	if aJ == 0 {
		r = q
		goto c
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if aK == 0 {
		r = q
		goto c
	}
	E = aK
P:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F == D {
		goto Q
	}
	if 1 < u(aI) {
		goto R
	}
	au = F & (g + -1)
o:
	if au != Y {
		r = q
		goto c
	}
S:
	aL = *I(p.Add(a, u(E)))
	if aL != 0 {
		E = aL
		goto P
	}
	r = q
c:
	aT = *J(p.Add(a, v(u(b))+120))
	if r != 0 {
		ax = aT
		goto m
	}
	aU = aT
T:
	*J(p.Add(a, v(u(b))+120)) = aU + 256
	s = 0
	h = *I(p.Add(a, v(u(x))+4))
	if h == s {
		t = s
		goto d
	}
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8)))
	G = base.I32_wrap_i64(j(v(aV) >> 8))
	aM = base.I32_popcnt(h)
	if 1 < u(aM) {
		goto U
	}
	Z = (h + -1) & G
p:
	bO = *I(p.Add(a, u(x)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(bO+Z<<2)), 0, 4)))
	if aN == 0 {
		t = s
		goto d
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if aO == 0 {
		t = s
		goto d
	}
	H = aO
V:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if K == G {
		goto W
	}
	if 1 < u(aM) {
		goto X
	}
	av = K & (h + -1)
q:
	if av != Z {
		t = s
		goto d
	}
Y:
	aP = *I(p.Add(a, u(H)))
	if aP != 0 {
		H = aP
		goto V
	}
	t = s
d:
	aW = *J(p.Add(a, v(u(b))+120))
	if t == 0 {
		aU = aW
		goto T
	}
	ax = aW
m:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(120), 8))), v(ax))
N:
	bQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(bQ))
	bR = base.AtomicLoad32_8u(m, d, i(28))
	if bR != 1 {
		goto g
	}
	bS = 0
	base.AtomicStore32_8(m, d, i(28), bS)
	bT = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto Z
	}
	cg = 0
	ch = *I(p.Add(a, k[75]))
	*I(p.Add(a, k[75])) = ch + 1
g:
	if l1 == 0 {
		goto r
	}
	*I(p.Add(a, v(u(b))+124)) = 617
	*I(p.Add(a, v(u(b))+120)) = 338297
	cQ = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+8)) = cQ
	ci = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, ci+256, b+8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = i(*B(p.Add(a, v(u(b))+48)))
	if ck != 1 {
		goto aa
	}
	cl = *I(p.Add(a, k[83]))
	Fn55719(m, cl+80, b+48)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
aa:
	cn = 0
	L = *I(p.Add(a, k[81]))
	co = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(296), 4)))))
	if co == cn {
		goto ab
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if ab == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 84, 4))) = aa
ad:
	if aa == 0 {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 88, 4))) = ab
af:
	*J(p.Add(a, v(u(l0))+84)) = 0
	cp = 296
	cq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(296), 4)))))
	cr = cq + -1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(296), 4))), u(cr))
	cs = 0
	ct = *I(p.Add(a, k[81]))
	cu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ct, i(296), 4)))))
	ac = *I(p.Add(a, k[81]))
	if cu == cs {
		goto ag
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 288, 4)))
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(cv)), 56, 8)))
	aX = cR
	N = ac
ah:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ac, i(368), 8))), v(aX))
	cx = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, N, i(256), 4))), u(cx))
	cy = base.AtomicLoad32_8u(m, N, i(284))
	if cy != 1 {
		goto r
	}
	cz = 0
	base.AtomicStore32_8(m, N, i(284), cz)
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 260, 4)))
	Fn57688(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = 0
	cD = *I(p.Add(a, k[75]))
	*I(p.Add(a, k[75])) = cD + 1
r:
	Fn57028(m, l0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	m.G0 = b + 128
	return
f:
	b7 = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b8 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(b8))
	b9 = base.AtomicLoad32_8u(m, d, i(28))
	if b9 != 1 {
		goto ai
	}
	ca = 0
	base.AtomicStore32_8(m, d, i(28), ca)
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto aj
	}
	ce = 0
	cf = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = cf + 1
ai:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
a:
	return
G:
	Fn58989(m, 1082382, 503479, 1888)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto a
D:
	ah = w
	ai = (O - w) >> 3
ak:
	aj = i(u(ai) >> 1)
	ay = ah + aj<<3
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
	a5 = base.B2i32(v(aw) < v(ad))
	if v(aw) < v(ad) {
		goto al
	}
	ak = ah
am:
	if v(aw) < v(ad) {
		goto an
	}
	al = aj
ao:
	if al != 0 {
		ah = ak
		ai = al
		goto ak
	}
	P = ak
	az = O
	goto E
al:
	ak = ay + 8
	goto am
an:
	al = ai + (aj ^ -1)
	goto ao
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = 1897
	*I(p.Add(a, v(u(b))+120)) = 503479
	cO = *J(p.Add(a, v(u(b))+120))
	*J(p.Add(a, v(u(b))+16)) = cO
	Fn52839(m, l0, b+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto ap
	}
	bX = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(bX))
	bY = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(bY))
	bZ = base.AtomicLoad32_8u(m, l0, i(28))
	if bZ != 1 {
		goto g
	}
	b0 = 0
	base.AtomicStore32_8(m, l0, i(28), b0)
	b1 = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = 0
	b4 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[75])) = b4 + 1
	goto g
J:
	if u(f) < u(c) {
		R = f
		goto j
	}
	by = base.I32_rem_u_s(f, c)
	R = by
	goto j
aq:
	S = *I(p.Add(a, u(e)))
	if 1 < u(l) {
		goto ar
	}
	n = y & f
s:
	aF = ap + n<<2
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	o = bB
as:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aG != e {
		o = aG
		goto as
	}
	if o == ao+808 {
		goto at
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if 1 < u(l) {
		goto au
	}
	ar = T & y
t:
	if ar == n {
		W = S
		goto av
	}
at:
	if S == 0 {
		goto aw
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if 1 < u(l) {
		goto ax
	}
	as = A & y
u:
	if as == n {
		C = A
		aH = S
		goto v
	}
aw:
	*I(p.Add(a, u(aF))) = 0
	bE = *I(p.Add(a, u(e)))
	W = bE
av:
	if W != 0 {
		goto ay
	}
	at = 0
w:
	*I(p.Add(a, u(o))) = at
	*I(p.Add(a, u(e))) = 0
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	*I(p.Add(a, v(u(d))+108)) = bI + -1
	Fn9018(m, e, 24)
	a = m.M
	goto b
l:
	aE = *I(p.Add(a, u(e)))
	if aE != 0 {
		e = aE
		goto K
	}
	goto b
L:
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if cK == ae {
		goto aq
	}
	goto l
M:
	if u(z) < u(c) {
		aq = z
		goto k
	}
	bz = base.I32_rem_u_s(z, c)
	aq = bz
	goto k
ar:
	if u(f) < u(c) {
		n = f
		goto s
	}
	bA = base.I32_rem_u_s(f, c)
	n = bA
	goto s
v:
	if 1 < u(l) {
		goto az
	}
	X = C & y
x:
	if X == n {
		at = aH
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+X<<2)), 0, 4))) = o
	bH = *I(p.Add(a, u(e)))
	at = bH
	goto w
au:
	if u(T) < u(c) {
		ar = T
		goto t
	}
	bC = base.I32_rem_u_s(T, c)
	ar = bC
	goto t
ax:
	if u(A) < u(c) {
		as = A
		goto u
	}
	bD = base.I32_rem_u_s(A, c)
	as = bD
	goto u
ay:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	C = bF
	aH = W
	goto v
az:
	if u(C) < u(c) {
		X = C
		goto x
	}
	bG = base.I32_rem_u_s(C, c)
	X = bG
	goto x
O:
	if u(D) < u(g) {
		Y = D
		goto n
	}
	bK = base.I32_rem_u_s(D, g)
	Y = bK
	goto n
Q:
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	if cM != aS {
		goto S
	}
	r = E
	goto c
R:
	if u(F) < u(g) {
		au = F
		goto o
	}
	bM = base.I32_rem_u_s(F, g)
	au = bM
	goto o
U:
	if u(G) < u(h) {
		Z = G
		goto p
	}
	bN = base.I32_rem_u_s(G, h)
	Z = bN
	goto p
W:
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	if cN != aV {
		goto Y
	}
	t = H
	goto d
X:
	if u(K) < u(h) {
		av = K
		goto q
	}
	bP = base.I32_rem_u_s(K, h)
	av = bP
	goto q
Z:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	goto a
aj:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn58989(m, 1084711, 337996, 398)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 292, 4))) = aa
	goto ad
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 288, 4))) = ab
	goto af
ag:
	cS = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ac, i(184), 8)))))
	cw = *I(p.Add(a, k[81]))
	aX = cS
	N = cw
	goto ah
}
func Fn59031(m *base.Module, l0 int32) int32 {
	a := m.M
	var aM, f, S, n, T, U, W, aN, aO, X, aP, aQ, Y, aR, aS, aT i
	var Z, r, s, aa, ab, ac, ad, aU, aV, t, aW, q, aX, aY, ae, aZ i
	var a0, a1, a2, a3, a4, a5, af, ag, ah, o, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, w, bo, O, bp i
	var bq, br, bs, ai, bt, bu, bv, bw, bx, by, bz, bA, g, bB, aj, bC i
	var bD, ak, bE, bF, h, P, x, y, z, A, e, C, c, bG, bH, bI i
	var bJ, bK, bL, bM, bN, D, bO, al, am, E, bP, bQ, bR, F, G, K i
	var L, N, an, bS, bT, bU, bV, bW, bX, ao, bY, bZ, b0, b1, b2, b3 i
	var ap, b4, b5, b6, aq, b7, b8, b9, ca, cb, cc, cd, ar, ce, cf, as i
	var cg, ch, ci, at, cj, ck, cl, cm, Q, cn, co, cp, cq, cr, cs, au i
	var ct, cu, cv, cw, cx, av, cy, cz, cA, aw, cB, cC, cD, ax, cE, cF i
	var cG, cH, ay, cI, cJ, az, cK, cL, cM, aA, cN, cO, cP, aB, cQ, cR i
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, d i
	var l, aC, aD, aE, aF, aG, aH, aI, aJ, aK, c4, R, c5, aL, c6, c7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aX, a0, a2, a4, a7, a9, bb, bd, bf, bh, bk, bm, bp, br, bu, bx
	_ = bz
	aM = m.G0
	f = aM - 160
	m.G0 = f
	S = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 2))))
	U = 8
	if u((T<<(uint(U)%32)|i(u(T)>>(uint(U)%32))+-15)&65535) < 3 {
		d = S
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 2))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+6)), 0, 1))))
	X = aN | aO<<16
	if X&131072 != 0 {
		goto p
	}
	aP = *I(p.Add(a, v(u(n))+20))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(n+X&131071+-4)), 0, 4)))
	if aP != aQ {
		d = S
		goto b
	}
p:
	Y = 0
	aR = i(*B(p.Add(a, v(u(l0))+4)))
	if aR != 1 {
		goto e
	}
	aS = 0
	aT = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416400, 1))))
	if aT&1 == aS {
		goto e
	}
	l = *J(p.Add(a, v(u(n))+16))
	aC = 56
	aD = 65280
	aE = 40
	aF = 16711680
	aG = 24
	aH = 4278190080
	aI = 8
	aJ = l<<(uint(aC)%64) | l&aD<<(uint(aE)%64) | (l&aF<<(uint(aG)%64) | l&aH<<(uint(aI)%64)) | (j(v(l)>>(uint(aI)%64))&aH | j(v(l)>>(uint(aG)%64))&aF | (j(v(l)>>(uint(aE)%64))&aD | j(v(l)>>(uint(aC)%64))))
	Z = *I(p.Add(a, k[84]))
	aK = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Z, i(64), 8)))))
	if -1 < aK {
		R = aK
		goto q
	}
	c4 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Z, i(72), 8)))))
	R = c4
q:
	c5 = base.I64_div_u_s(R, j(496))
	aL = R + c5<<4 + 12
	if v(aJ) <= v(aL) {
		goto e
	}
	r = *I(p.Add(a, v(u(n))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 34, 4)))
	aa = 24
	ab = 65280
	ac = 8
	ad = s<<(uint(aa)%32) | s&ab<<(uint(ac)%32) | (i(u(s)>>(uint(ac)%32))&ab | i(u(s)>>(uint(aa)%32)))
	aU = Fn53374(m, ad)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	t = Fn52838(m, f+8, 1, 11971)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150416
	q = t + 4
	aX = Fn9639(m, q, 1498039, 12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 16, 4)))
	aZ = Fn9478(m, ae)
	a = m.M
	a0 = Fn9639(m, q, ae, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	a2 = Fn9639(m, q, 1498852, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	a4 = Fn9639(m, q, 1526014, 6)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	af = 24
	ag = 65280
	ah = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = r<<(uint(af)%32) | r&ag<<(uint(ah)%32) | (i(u(r)>>(uint(ah)%32))&ag | i(u(r)>>(uint(af)%32)))
	*I(p.Add(a, u(f))) = ad
	o = Fn59032(m, q, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	a7 = Fn9639(m, o, 1515352, 21)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	a9 = Fn8127(m, o, aJ)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	bb = Fn9639(m, o, 302018, 33)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	bd = Fn9639(m, o, 1515352, 21)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	bf = Fn8127(m, o, aL)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	bh = Fn9639(m, o, 1409169, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	bm = Fn59015(m, t)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	w = Fn52838(m, f+8, 1, 11972)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150416
	O = w + 4
	bp = Fn9639(m, O, 1007599, 62)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto f
	}
	br = Fn9639(m, O, 1551163, 47)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto f
	}
	ai = *I(p.Add(a, k[85]))
	bt = Fn9478(m, ai)
	a = m.M
	bu = Fn9639(m, O, ai, bt)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto f
	}
	bz = Fn59015(m, w)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14887108, 4)))
	if g == 4 {
		d = Y
		goto b
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if bB&1 != 0 {
		d = Y
		goto b
	}
	aj = *I(p.Add(a, v(u(l0))+12))
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 2))))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+6)), 0, 1))))
	ak = bC | bD<<16
	if ak&131072 == 0 {
		goto r
	}
	bE = Fn59033(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d = bE ^ 1
b:
	m.G0 = f + 160
	return d
a:
	return 0
c:
	bj = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	bk = Fn59015(m, t)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
f:
	bw = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	bx = Fn59015(m, w)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	goto a
r:
	h = *I(p.Add(a, v(u(l0))+8))
	P = ak & 131071
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h+P+-8)), 0, 4)))
	y = 24
	z = 65280
	A = 8
	e = x<<(uint(y)%32) | x&z<<(uint(A)%32) | (i(u(x)>>(uint(A)%32))&z | i(u(x)>>(uint(y)%32)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	c = C<<(uint(y)%32) | C&z<<(uint(A)%32) | (i(u(C)>>(uint(A)%32))&z | i(u(C)>>(uint(y)%32)))
	if e|c != 0 {
		goto h
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))))
	bH = i(*B(p.Add(a, v(u(h))+16)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 18, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 19, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 21, 1))))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 22, 1))))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 23, 1))))
	if bG|bH|bI|bJ|bK|bL|bM|bN != 0 {
		goto h
	}
	if P == 0 {
		E = 1
		goto i
	}
	D = 0
s:
	if 4294967287 < u(D+-34) {
		goto j
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+D)), 0, 1))))
	if bO == 0 {
		goto j
	}
	E = 0
i:
	bP = *I(p.Add(a, u(l0)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	m.T0[bQ].(func(*base.Module, i, i))(m, l0, E)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d = E ^ 1
	goto b
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	G = 24
	K = 65280
	L = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = F<<(uint(G)%32) | F&K<<(uint(L)%32) | (i(u(F)>>(uint(L)%32))&K | i(u(F)>>(uint(G)%32)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 34, 4)))
	*I(p.Add(a, v(u(f))+8)) = N<<(uint(G)%32) | N&K<<(uint(L)%32) | (i(u(N)>>(uint(L)%32))&K | i(u(N)>>(uint(G)%32)))
	switch g {
	case 0, 1:
		goto t
	case 2, 3:
		goto u
	default:
	case 5:
		goto v
	}
	Fn58989(m, 0, 511289, 480)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	E = al
	goto i
j:
	al = 1
	am = D + al
	if P != am {
		D = am
		goto s
	}
	goto w
d:
	d = 1
	goto b
g:
	c1 = *I(p.Add(a, u(l0)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 36, 4)))
	m.T0[c2].(func(*base.Module, i))(m, l0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto d
k:
	cY = *I(p.Add(a, u(l0)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 28, 4)))
	m.T0[cZ].(func(*base.Module, i))(m, l0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto d
v:
	cF = *I(p.Add(a, u(l0)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 20, 4)))
	m.T0[cG].(func(*base.Module, i, i, i, i))(m, l0, c, e, 5)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	ay = 0
	if c != -559038737 {
		goto x
	}
	if e == -559038737 {
		d = ay
		goto b
	}
x:
	cI = Fn59030(m, l0, c, e, 5)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 0 {
		goto y
	}
	if c != e {
		goto l
	}
	az = *I(p.Add(a, v(u(l0))+8))
	cK = Fn59093(m, az+4, 22)
	a = m.M
	cL = *I(p.Add(a, k[76]))
	cM = Fn59093(m, az+38, cL+-46)
	a = m.M
	aA = cK ^ cM
	cN = *I(p.Add(a, u(l0)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 12, 4)))
	m.T0[cO].(func(*base.Module, i, i, i, i, i))(m, l0, c, c, aA, 5)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if c != aA {
		goto l
	}
y:
	aB = 0
	Fn59034(m, 5, aB, f+8)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	d = aB
	goto b
u:
	Q = 0
	cn = Fn59029(m, l0, c, e, g)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		d = Q
		goto b
	}
	cp = *I(p.Add(a, u(l0)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 20, 4)))
	m.T0[cq].(func(*base.Module, i, i, i, i))(m, l0, c, e, g)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if c != -559038737 {
		goto m
	}
	if e != -559038737 {
		goto m
	}
	if g != 3 {
		goto z
	}
	Fn59034(m, 3, 4, f+8)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
z:
	au = -559038737
	ct = *I(p.Add(a, u(l0)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 16, 4)))
	m.T0[cu].(func(*base.Module, i, i, i))(m, l0, au, au)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d = Q
	goto b
t:
	an = 0
	bS = Fn59030(m, l0, c, e, g)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		d = an
		goto b
	}
	bU = *I(p.Add(a, u(l0)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 20, 4)))
	m.T0[bV].(func(*base.Module, i, i, i, i))(m, l0, c, e, g)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if c != -559038737 {
		goto n
	}
	if e != -559038737 {
		goto n
	}
	if g != 1 {
		goto A
	}
	Fn59034(m, 1, 4, f+8)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
A:
	ao = -559038737
	bY = *I(p.Add(a, u(l0)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 32, 4)))
	m.T0[bZ].(func(*base.Module, i, i, i))(m, l0, ao, ao)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = an
	goto b
n:
	b1 = 0
	b2 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18517004, 1))))
	if b2 == b1 {
		goto B
	}
	if c != e {
		goto C
	}
	b3 = 0
	ap = *I(p.Add(a, v(u(l0))+8))
	b4 = Fn59093(m, ap+4, 22)
	a = m.M
	b5 = *I(p.Add(a, k[76]))
	b6 = Fn59093(m, ap+38, b5+-46)
	a = m.M
	aq = b4 ^ b6
	b7 = *I(p.Add(a, u(l0)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 12, 4)))
	m.T0[b8].(func(*base.Module, i, i, i, i, i))(m, l0, c, c, aq, g)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if c == aq {
		d = b3
		goto b
	}
C:
	ca = Fn59029(m, l0, c, e, g)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto o
	}
	goto g
D:
	if c != e {
		goto g
	}
	cf = 0
	as = *I(p.Add(a, v(u(l0))+8))
	cg = Fn59093(m, as+4, 22)
	a = m.M
	ch = *I(p.Add(a, k[76]))
	ci = Fn59093(m, as+38, ch+-46)
	a = m.M
	at = cg ^ ci
	cj = *I(p.Add(a, u(l0)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 12, 4)))
	m.T0[ck].(func(*base.Module, i, i, i, i, i))(m, l0, c, c, at, g)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if c != at {
		goto g
	}
	cm = 1
	*B(p.Add(a, k[86])) = b(cm)
	d = cf
	goto b
o:
	ar = 0
	if g != 1 {
		d = ar
		goto b
	}
	Fn59034(m, 1, 2, f+8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = ar
	goto b
B:
	cc = Fn59029(m, l0, c, e, g)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto D
	}
	goto o
m:
	cw = Fn59030(m, l0, c, e, g)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto E
	}
	if c != e {
		goto k
	}
	av = *I(p.Add(a, v(u(l0))+8))
	cy = Fn59093(m, av+4, 22)
	a = m.M
	cz = *I(p.Add(a, k[76]))
	cA = Fn59093(m, av+38, cz+-46)
	a = m.M
	aw = cy ^ cA
	cB = *I(p.Add(a, u(l0)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 12, 4)))
	m.T0[cC].(func(*base.Module, i, i, i, i, i))(m, l0, c, c, aw, g)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if c != aw {
		goto k
	}
E:
	if g != 3 {
		d = Q
		goto b
	}
	ax = 0
	Fn59034(m, 3, ax, f+8)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	d = ax
	goto b
l:
	cR = Fn59029(m, l0, c, e, 5)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR == 0 {
		goto F
	}
	Fn59034(m, 5, 2, f+8)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	d = ay
	goto b
F:
	cU = *I(p.Add(a, u(l0)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 40, 4)))
	m.T0[cV].(func(*base.Module, i))(m, l0)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn60675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aZ, c, ao, a0, ap, a1, a2, aq, a3, q, a4, ar, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, be, bf, o, y, as, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, e, d, bq, br, at, G, bs, bt, bu, bv, bw, bx i
	var au, by, bz, av, bA, bB, bC, bD, bE, bF, K, bG, aw, bH, ax, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, L, bR, ay, bS, az, bT, bU, s i
	var bV, r, aA, aB, aC, bW, bX, n, N, bY, O, bZ, P, aD, t, Q i
	var R, z, b0, ag, b1, b2, T, b3, aE, b4, aF, b5, V, b6, aG, b7 i
	var aH, b8, b9, ca, aI, aJ, ah, aK, ai, aL, A, l, C, W, cb, X i
	var cc, aM, aN, Y, cd, aj, ce, aO, Z, cf, aa, cg, ch, w, g, aP i
	var ci, cj, ab, ak, ck, ac, cl, ad, aQ, aR, D, cm, al, aS, cn, co i
	var cp, cq, cr, cs, am, ct, cu, cv, cw, ae, cx, cy, x, cz, cA, cB i
	var cC, aT, cD, E, cE, cF, cG, aU, aV, aW, af, cH, cI, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, an, cR, cS, cT, cU, cV, cW j
	var aX, aY f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2, bf, bg, bi, bk, bs, bv, by, bG, bR, b3, b6, ci, cj, ck, cu
	_, _, _, _ = cy, cA, cE, cU
	aZ = m.G0
	c = aZ - 768
	m.G0 = c
	ao = 18527524
	a0 = i(*B(p.Add(a, base.MemoryEA(m, 18527524, 0, 1))))
	if a0&15 != 0 {
		goto u
	}
	ap = 0
	a1 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ao, i(4), 4))), base.Ui32(ap), base.Ui32(i(10))))
	if a1 == ap {
		goto v
	}
u:
	a2 = Fn9547(m, ao, 0)
	a = m.M
v:
	aq = Fn9478(m, l1)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 18527552, 4)))
	q = Fn9646(m, c+704, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ar = Fn60676(m, a3, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto w
	}
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < ba {
		goto x
	}
	bb = *I(p.Add(a, u(q)))
	bc = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
x:
	if ar != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 696
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aq + 1
	*I(p.Add(a, v(u(c))+8)) = c + 28
	*I(p.Add(a, u(c))) = c + 700
	bd = Fn52147(m, 0, 48, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto z
	}
	bf = Fn9550(m, 18527524)
	a = m.M
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4))) = 0
B:
	af = 128
d:
	m.G0 = c + 768
	return af
w:
	a6 = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < a7 {
		goto C
	}
	a8 = *I(p.Add(a, u(q)))
	a9 = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
a:
	return 0
e:
	cH = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 704, 4))) = 0
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 1))))
	if cI != 1 {
		goto h
	}
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < cJ {
		goto h
	}
	cK = *I(p.Add(a, v(u(d))+8))
	cL = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, cK, cL&2147483647)
	a = m.M
h:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
D:
	if l3&32 != 0 {
		goto i
	}
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 676, 1))))
	if cz&1 == 0 {
		goto i
	}
	cA = Fn60679(m, x)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	af = 145
	goto d
f:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 520, 4)))
	*I(p.Add(a, v(u(ae))+520)) = cx + 1
	cy = Fn9550(m, 18527524)
	a = m.M
	x = *I(p.Add(a, v(u(c))+700))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4))) = x
	if x != 0 {
		goto D
	}
	goto B
E:
	cQ = *J(p.Add(a, v(u(c))+760))
	*U(p.Add(a, v(u(d))+4)) = u(cQ)
	*J(p.Add(a, v(u(c))+760)) = 1
	*J(p.Add(a, v(u(c))+752)) = 4
	bP = *I(p.Add(a, v(u(e))+24))
	bQ = *I(p.Add(a, v(u(d))+8))
	L = i(*S(p.Add(a, v(u(d))+19)))
	bR = base.B2i32(L < 0)
	if L < 0 {
		goto F
	}
	ay = G
G:
	bS = *I(p.Add(a, v(u(d))+12))
	if L < 0 {
		goto H
	}
	az = L
I:
	bT = *I(p.Add(a, v(u(e))+28))
	m.T0[bT].(func(*base.Module, i, i, i, i, i))(m, bP, ay, az, c+760, c+752)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	s = *I(p.Add(a, v(u(c))+760))
	*I(p.Add(a, v(u(d))+4)) = s
	aX = *F(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	bV = *I(p.Add(a, v(u(e))+20))
	aY = base.F32_convert_i32_u(bV + 1)
	r = *I(p.Add(a, v(u(e))+4))
	if r == 0 {
		goto J
	}
	if base.F32_lt(base.F32_mul(aX, base.F32_convert_i32_u(r)), aY) == 0 {
		n = r
		goto K
	}
J:
	aA = r<<1 | (base.B2i32(u(r) < 3) | base.B2i32(r&(r+-1) != 0))
	aB = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aY, aX)))
	if u(aB) < u(aA) {
		goto L
	}
	aC = aB
M:
	Fn60678(m, e, aC)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto e
	}
	bX = *I(p.Add(a, v(u(e))+4))
	n = bX
K:
	N = base.I32_popcnt(n)
	if 1 < u(N) {
		goto N
	}
	O = (n + -1) & s
j:
	bZ = *I(p.Add(a, u(e)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+O<<2)), 0, 4)))
	if P != 0 {
		goto O
	}
	A = N
	l = n
	C = 0
k:
	W = *I(p.Add(a, v(u(d))+4))
	if 1 < u(A) {
		goto P
	}
	X = W & (l + -1)
l:
	if C != 0 {
		goto Q
	}
	cc = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, u(d))) = cc
	*I(p.Add(a, v(u(e))+12)) = d
	aM = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+X<<2)), 0, 4))) = e + 12
	aN = *I(p.Add(a, u(d)))
	if aN == 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if 1 < u(A) {
		goto R
	}
	aj = Y & (l + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+aj<<2)), 0, 4))) = d
b:
	ch = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = ch + 1
	w = *I(p.Add(a, v(u(c))+700))
	g = w + 564
	base.MemoryFill(m, g, i(0), i(100))
	aP = 0
	ci = Fn9545(m, w+576, aP)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4))) = w + 628
	*I(p.Add(a, v(u(g))+60)) = w + 620
	*I(p.Add(a, v(u(g))+44)) = w + 604
	*I(p.Add(a, v(u(g))+52)) = w + 612
	cj = Fn9546(m, 18400844)
	a = m.M
	*I(p.Add(a, v(u(g))+8)) = g
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18400988, 4)))
	if ab == aP {
		goto S
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ak == 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = g
T:
	*I(p.Add(a, u(g))) = ak
	*I(p.Add(a, u(ab))) = g
U:
	*I(p.Add(a, k[87])) = g
	*I(p.Add(a, v(u(g))+4)) = ab
	ck = Fn9550(m, 18400844)
	a = m.M
	ac = *I(p.Add(a, v(u(c))+700))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 560, 4))) = 0
	cl = m.G0
	ad = cl - 32
	aQ = ad + 16
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = an
	aR = ad + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8))) = an
	cR = *J(p.Add(a, v(u(ad))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac+536)), 0, 8))) = cR
	cS = *J(p.Add(a, u(aQ)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac+544)), 0, 8))) = cS
	cT = *J(p.Add(a, u(aR)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac+552)), 0, 8))) = cT
	D = Fn52214(m, c+176, 335548416, 16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(c))+700))
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 668, 4))) = D
	if D == -1 {
		am = al
		goto V
	}
	aS = 0
	cU = Fn52220(m, D, 0, aS, aS)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn52218(m, D, c+704, 35, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 35 {
		goto n
	}
	cV = *J(p.Add(a, v(u(c))+706))
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 680, 8))) = cV
	cq = i(*B(p.Add(a, v(u(c))+704)))
	if cq != 254 {
		goto n
	}
	cr = i(*B(p.Add(a, v(u(c))+738)))
	if cr&255 == 0 {
		goto W
	}
n:
	cs = *I(p.Add(a, v(u(c))+700))
	am = cs
V:
	ct = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 676, 1))) = b(ct)
	ae = am
	goto f
c:
	bK = i(m.ExcTag)
	cP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 704, 4))) = 0
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 1))))
	if bL != 1 {
		goto o
	}
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < bM {
		goto o
	}
	bN = *I(p.Add(a, v(u(d))+8))
	bO = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
o:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(cP)
		m.ExcPending = 1
	}
	goto a
p:
	bD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 1))) = b(bD)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 760, 8))) = 1
	*J(p.Add(a, v(u(c))+752)) = 4
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	bG = base.B2i32(K < 0)
	if K < 0 {
		goto X
	}
	aw = G
Y:
	bH = *I(p.Add(a, v(u(d))+12))
	if K < 0 {
		goto Z
	}
	ax = K
aa:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	m.T0[bI].(func(*base.Module, i, i, i, i, i))(m, bE, aw, ax, c+760, c+752)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	goto E
ab:
	bC = *I(p.Add(a, v(u(c))+700))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = bC
	goto p
ac:
	av = Fn9036(m, 4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = 9706628
	Fn9040(m, av, 9706744, 3542)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	by = Fn9550(m, 18527524)
	a = m.M
	bz = *I(p.Add(a, v(u(c))+700))
	Fn9058(m, bz)
	a = m.M
	goto A
y:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 700, 4))) = au
	ae = au
	goto f
z:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 700, 4)))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 524, 1))) = b(y)
	*I(p.Add(a, v(u(o))+520)) = y
	*I(p.Add(a, v(u(o))+516)) = aq
	as = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, u(o))) = as
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 680, 8))) = 0
	*B(p.Add(a, v(u(o))+676)) = b(y)
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 688, 4))) = y
	*H(p.Add(a, v(u(o))+664)) = h(y)
	bg = Fn9465(m, as, l1)
	a = m.M
	bh = *I(p.Add(a, v(u(c))+700))
	bi = Fn52070(m, bh+4, l1, 9359917, 765135, 6)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto g
	}
	bk = Fn52070(m, c+176, l1, 9359917, 863370, 6)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto g
	}
	bm = *I(p.Add(a, v(u(c))+700))
	bn = Fn52202(m, bm+4, c+32, 16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto g
	}
	if bn == 0 {
		goto ad
	}
	bp = *I(p.Add(a, v(u(c))+700))
	cN = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, base.MemoryEA(m, v(u(bp)), 528, 8))) = cN
	e = *I(p.Add(a, k[88]))
	d = Fn52206(m, 24, 1040)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if d == 0 {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	br = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 1))) = b(br)
	*I(p.Add(a, v(u(c))+704)) = d
	*I(p.Add(a, v(u(c))+708)) = e + 16
	at = c + 708
	G = d + 8
	bs = Fn9646(m, G, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto ae
	}
	goto ab
g:
	goto a
ae:
	bu = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	if bu != 0 {
		m.ExcPending = 1
		goto c
	}
	m.G0 = c
	bv = Fn9042(m, i(cO))
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	goto p
q:
	goto a
X:
	aw = bF
	goto Y
Z:
	ax = bH
	goto aa
F:
	ay = bQ
	goto G
H:
	az = bS
	goto I
L:
	aC = aA
	goto M
N:
	if u(s) < u(n) {
		O = s
		goto j
	}
	bY = base.I32_rem_u_s(s, n)
	O = bY
	goto j
O:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if aD == 0 {
		A = N
		l = n
		C = P
		goto k
	}
	t = aD
	Q = 0
	R = P
af:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(N) {
		goto ag
	}
	ag = z & (n + -1)
r:
	if ag != O {
		ai = R
		goto s
	}
	if z != s {
		aI = 0
		goto ah
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 19, 1))))
	b3 = base.B2i32(T < 0)
	if T < 0 {
		goto ai
	}
	aE = t + 8
aj:
	b4 = *I(p.Add(a, v(u(t))+12))
	if T < 0 {
		goto ak
	}
	aF = T
al:
	b5 = *I(p.Add(a, v(u(d))+8))
	V = i(*S(p.Add(a, v(u(d))+19)))
	b6 = base.B2i32(V < 0)
	if V < 0 {
		goto am
	}
	aG = G
an:
	b7 = *I(p.Add(a, v(u(d))+12))
	if V < 0 {
		goto ao
	}
	aH = V
ap:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	b9 = m.T0[b8].(func(*base.Module, i, i, i, i, i) i)(m, b1, aE, aF, aG, aH)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto e
	}
	aI = base.B2i32(b9 == 0)
ah:
	aJ = base.B2i32(aI != Q&1)
	if Q&aJ != 0 {
		ai = R
		goto s
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if aK != 0 {
		t = aK
		Q = Q | aJ
		R = ah
		goto af
	}
	ai = ah
s:
	aL = *I(p.Add(a, v(u(e))+4))
	A = base.I32_popcnt(aL)
	l = aL
	C = ai
	goto k
ag:
	if u(z) < u(n) {
		ag = z
		goto r
	}
	b0 = base.I32_rem_u_s(z, n)
	ag = b0
	goto r
ai:
	aE = b2
	goto aj
ak:
	aF = b4
	goto al
am:
	aG = b5
	goto an
ao:
	aH = b7
	goto ap
P:
	if u(W) < u(l) {
		X = W
		goto l
	}
	cb = base.I32_rem_u_s(W, l)
	X = cb
	goto l
Q:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(d))) = ce
	*I(p.Add(a, u(C))) = d
	aO = *I(p.Add(a, u(d)))
	if aO == 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	if 1 < u(A) {
		goto aq
	}
	aa = Z & (l + -1)
t:
	if aa == X {
		goto b
	}
	cg = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cg+aa<<2)), 0, 4))) = d
	goto b
R:
	if u(Y) < u(l) {
		aj = Y
		goto m
	}
	cd = base.I32_rem_u_s(Y, l)
	aj = cd
	goto m
aq:
	if u(Z) < u(l) {
		aa = Z
		goto t
	}
	cf = base.I32_rem_u_s(Z, l)
	aa = cf
	goto t
S:
	*I(p.Add(a, u(g))) = 0
	goto U
W:
	cu = Fn52238(m, D, 16)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, v(u(c))+700))
	ae = cw
	goto f
i:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 688, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12880, 4))) = cC
	aT = Fn52214(m, x+4, 67108864, 16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[89]))) = aT
	E = *I(p.Add(a, v(u(l0))+508))
	if aT != -1 {
		goto ar
	}
	cE = Fn60679(m, E)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = m.G1
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(cG+496)), 0, 4)))
	if aU != 0 {
		goto as
	}
	aV = -1
at:
	af = aV
	goto d
ar:
	aW = 0
	*I(p.Add(a, v(u(l0))+472)) = aW
	*J(p.Add(a, v(u(l0))+488)) = 0
	*I(p.Add(a, v(u(l0))+280)) = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 660, 4))) = 25044
	*I(p.Add(a, v(u(E))+652)) = 25045
	*I(p.Add(a, v(u(E))+644)) = 25046
	*I(p.Add(a, v(u(l0))+484)) = E + 564
	*I(p.Add(a, v(u(l0))+496)) = l0
	af = aW
	goto d
as:
	aV = aU
	goto at
}
func Fn63476(m *base.Module, l0 int32) int32 {
	var aN u
	a := m.M
	var aO, c, aP, aa, aQ, aR, aS, aT, ab, aU, ac, aV, aW, F, d, w i
	var ad, ae, af, ag, aX, ah, aY, aZ, ai, G, x, h, e, H, a0, y i
	var a1, l, a2, aj, K, L, z, a3, f, a4, a5, r, a6, s, a7, ak i
	var a8, a9, ba, bb, A, al, bc, bd, be, bf, bg, n, am, bh, bi, bj i
	var bk, bl, an, ao, ap, bm, aq, C, bn, bo, ar, bp, bq, br, bs, bt i
	var as, at, au, D, av, aw, N, bu, bv, bw, ax, bx, ay, E, t, by i
	var az, O, aA, P, bz, bA, bB, aB, g, bC, bD, bE, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, bP, bQ, aC, bR, bS, bT, bU, bV, bW, bX i
	var bY, Q, bZ, b0, b1, aD, b2, b3, b4, b5, b6, b7, b8, b9, R, ca i
	var cb, cc, aE, cd, ce, o, cf, T, aF, cg, aG, V, aH, ch, ci, cj i
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, W, cw, cx, cy i
	var X, q, cz, Y, aI, cA, aJ, Z, aK, cB, cC, cD, cE, cF, cG, cH i
	var aL i
	var aM, cI, cJ, cK j
	_, _, _, _, _, _, _ = aW, aY, bA, bB, bV, b6, cs
	aO = m.G0
	c = aO - 208
	m.G0 = c
	aP = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aP+384)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4260, 4)))
	Fn15659(m, c+56, aQ, 859234, 12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if aS != 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+48)) = 859234
	Fn52178(m, 1227, 0, c+48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aL = 134
m:
	m.G0 = c + 208
	return aL
b:
	return 0
l:
	ab = 17696964
	aU = i(*B(p.Add(a, base.MemoryEA(m, 17696964, 0, 1))))
	if aU&15 != 0 {
		goto n
	}
	ac = 0
	aV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ab, i(4), 4))), base.Ui32(ac), base.Ui32(i(10))))
	if aV == ac {
		goto o
	}
n:
	aW = Fn9547(m, ab, 0)
	a = m.M
o:
	F = 10836904
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = F
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = d
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+200)) = w
	*I(p.Add(a, v(u(c))+196)) = d
	*I(p.Add(a, v(u(c))+192)) = c + 196
	*I(p.Add(a, v(u(c))+180)) = d
	*I(p.Add(a, v(u(c))+176)) = w
	*I(p.Add(a, v(u(c))+172)) = d
	*I(p.Add(a, v(u(c))+160)) = F
	*I(p.Add(a, v(u(c))+164)) = d
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, v(u(c))+156)) = w
	aM = 0
	*J(p.Add(a, v(u(c))+148)) = aM
	*I(p.Add(a, v(u(c))+136)) = 10836944
	*J(p.Add(a, v(u(c))+140)) = aM
	*I(p.Add(a, v(u(c))+132)) = d
	*I(p.Add(a, v(u(c))+128)) = w
	*I(p.Add(a, v(u(c))+124)) = d
	*I(p.Add(a, v(u(c))+112)) = F
	*I(p.Add(a, v(u(c))+116)) = d
	*I(p.Add(a, v(u(c))+120)) = c + 124
	ad = c + 120
	ae = c + 144
	af = c + 168
	ag = c + 192
	aX = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	aY = Fn9563(m, ah+4, aX)
	a = m.M
	aZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(aZ)
	ai = 0
	*I(p.Add(a, v(u(c))+108)) = ai
	G = c + 100
	*I(p.Add(a, v(u(c))+104)) = G
	*I(p.Add(a, v(u(c))+100)) = G
	x = ai
	h = d
	e = G
p:
	if 255 < u(x) {
		goto q
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x<<2)), 18381868, 4)))
	if H == 0 {
		K = h
		L = e
		goto g
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1710, 1))))
	if a0 == 0 {
		K = h
		L = e
		goto g
	}
	y = Fn9012(m, 12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = H
	*I(p.Add(a, u(y))) = 10212568
	*I(p.Add(a, v(u(y))+4)) = c + 136
	l = Fn9012(m, 12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = y
	*I(p.Add(a, u(l))) = e
	*I(p.Add(a, v(u(l))+4)) = c + 100
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l
	*I(p.Add(a, v(u(c))+100)) = l
	aj = h + 1
	*I(p.Add(a, v(u(c))+108)) = aj
	K = aj
	L = l
g:
	x = x + 1
	h = K
	e = L
	goto p
c:
	q = c + 100
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if cz == 0 {
		goto h
	}
	*I(p.Add(a, v(u(q))+8)) = 0
	Y = *I(p.Add(a, v(u(q))+4))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	cA = *I(p.Add(a, u(q)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4))) = aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))) = aI
	if Y == q {
		goto h
	}
	Z = Y
r:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	Fn9018(m, Z, 12)
	a = m.M
	if aK != q {
		Z = aK
		goto r
	}
h:
	cB = *I(p.Add(a, v(u(c))+124))
	Fn15689(m, ad, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+56)) = ae
	Fn12948(m, c+56)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	cE = *I(p.Add(a, v(u(c))+172))
	Fn15689(m, af, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	cG = *I(p.Add(a, v(u(c))+196))
	Fn15689(m, ag, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	aL = X
	goto m
s:
	cp = 1
	*B(p.Add(a, v(u(c))+80)) = b(cp)
	cq = 0
	*B(p.Add(a, v(u(c))+60)) = b(cq)
	*I(p.Add(a, v(u(c))+56)) = aE
	if aE != 0 {
		goto t
	}
	cr = 1
	*B(p.Add(a, v(u(c))+60)) = b(cr)
t:
	cs = Fn28887(m, l0+128, c+56)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	cu = i(*B(p.Add(a, v(u(c))+80)))
	if cu != 1 {
		goto d
	}
	cv = i(*B(p.Add(a, v(u(c))+60)))
	if cv&1 != 0 {
		goto d
	}
	W = *I(p.Add(a, v(u(c))+56))
	if W == 0 {
		goto d
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 4, 4)))
	m.T0[cx].(func(*base.Module, i))(m, W)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
d:
	X = 0
	goto c
u:
	ch = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	Fn15689(m, ad, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+112)) = ae
	Fn12948(m, c+112)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	Fn15689(m, af, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	Fn15689(m, ag, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto b
a:
	ce = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 100
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if cf == 0 {
		goto i
	}
	*I(p.Add(a, v(u(o))+8)) = 0
	T = *I(p.Add(a, v(u(o))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	cg = *I(p.Add(a, u(o)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4))) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = aF
	if T == o {
		goto i
	}
	V = T
v:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	Fn9018(m, V, 12)
	a = m.M
	if aH != o {
		V = aH
		goto v
	}
i:
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto u
q:
	z = Fn9012(m, 12)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = 18376512
	*I(p.Add(a, u(z))) = 10212660
	*I(p.Add(a, v(u(z))+4)) = c + 184
	f = Fn9012(m, 12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = z
	*I(p.Add(a, u(f))) = e
	*I(p.Add(a, v(u(f))+4)) = c + 100
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = f
	*I(p.Add(a, v(u(c))+100)) = f
	*I(p.Add(a, v(u(c))+108)) = h + 1
	a5 = *I(p.Add(a, k[90]))
	r = Fn9012(m, 16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = 18376512
	*I(p.Add(a, v(u(r))+8)) = a5
	*I(p.Add(a, u(r))) = 10212732
	*I(p.Add(a, v(u(r))+4)) = c + 184
	s = Fn9012(m, 12)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = r
	*I(p.Add(a, u(s))) = f
	*I(p.Add(a, v(u(f))+4)) = s
	ak = c + 100
	*I(p.Add(a, v(u(s))+4)) = ak
	*I(p.Add(a, v(u(c))+100)) = s
	*I(p.Add(a, v(u(c))+108)) = h + 2
	*I(p.Add(a, v(u(c))+96)) = c + 112
	*I(p.Add(a, v(u(c))+92)) = ak
	*I(p.Add(a, v(u(c))+60)) = 0
	*I(p.Add(a, v(u(c))+56)) = 26897
	a8 = Fn26360(m, aa, c+56, 1, 8, c+92)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto w
	}
	*I(p.Add(a, v(u(c))+20)) = 276851
	*I(p.Add(a, v(u(c))+16)) = 927018
	Fn52178(m, 3722, 0, c+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	as = 1
x:
	at = *I(p.Add(a, v(u(c))+108))
	if at == 0 {
		goto y
	}
	au = at
z:
	D = *I(p.Add(a, v(u(c))+100))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = av
	*I(p.Add(a, v(u(c))+108)) = au + -1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	Fn9018(m, D, 12)
	a = m.M
	if N == 0 {
		goto A
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	m.T0[bv].(func(*base.Module, i))(m, N)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
A:
	ax = *I(p.Add(a, v(u(c))+108))
	if ax != 0 {
		au = ax
		goto z
	}
y:
	bx = 0
	ay = *I(p.Add(a, k[91]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(bx)
	E = ay + 4
B:
	aN++
	if aN&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	az = 0
	O = t & 2147483647
	if O == 1 {
		goto C
	}
	aA = t + -1
D:
	if O == 2147483647 {
		goto E
	}
	P = aA
F:
	bz = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), base.Ui32(t), base.Ui32(P)))
	if t != bz {
		goto B
	}
	if P != 0 {
		goto j
	}
	if by != 0 {
		goto G
	}
	if -1 < t {
		goto j
	}
G:
	bA = Fn9368(m, E, O)
	a = m.M
j:
	bB = Fn9550(m, 17696964)
	a = m.M
	aB = 134
	if as != 0 {
		X = aB
		goto c
	}
	g = Fn9646(m, c+56, 136016)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(c))+136))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 24, 4)))
	bF = m.T0[bE].(func(*base.Module, i) i)(m, c+136)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto k
	}
	bH = Fn28845(m, c+160, g, bF)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto k
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bN {
		goto H
	}
	bO = *I(p.Add(a, u(g)))
	bP = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
H:
	if bH == 0 {
		goto I
	}
	*I(p.Add(a, v(u(c))+4)) = 276772
	*I(p.Add(a, u(c))) = 853751
	Fn52178(m, 3722, 0, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	X = aB
	goto c
w:
	bb = *I(p.Add(a, v(u(c))+104))
	A = bb
J:
	if A == c+100 {
		goto K
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 4)))
	m.T0[bd].(func(*base.Module, i))(m, al)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(A))+4))
	A = bf
	goto J
K:
	bg = *I(p.Add(a, v(u(c))+104))
	n = bg
L:
	if n == c+100 {
		goto M
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 16, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, am)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto N
	}
	bl = *I(p.Add(a, v(u(n))+8))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	*I(p.Add(a, v(u(c))+36)) = 276772
	if an == c+184 {
		goto O
	}
	ao = 853751
P:
	if an == c+112 {
		goto Q
	}
	ap = ao
R:
	*I(p.Add(a, v(u(c))+32)) = ap
	Fn52178(m, 3722, 0, c+32)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
M:
	aq = c + 100
	C = aq
S:
	bn = *I(p.Add(a, v(u(c))+104))
	if C == bn {
		as = base.B2i32(n != aq)
		goto x
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 12, 4)))
	m.T0[bq].(func(*base.Module, i))(m, ar)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, u(C)))
	C = bs
	goto S
N:
	bt = *I(p.Add(a, v(u(n))+4))
	n = bt
	goto L
O:
	ao = 883245
	goto P
Q:
	ap = 802864
	goto R
C:
	aA = az
	goto D
E:
	P = az
	goto F
k:
	bJ = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bK {
		goto T
	}
	bL = *I(p.Add(a, u(g)))
	bM = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
I:
	base.MemoryCopy(m, l0+24, i(17711136), i(36))
	aC = Fn28861(m, c+184)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = 1
	*B(p.Add(a, v(u(c))+80)) = b(bS)
	bT = 0
	*B(p.Add(a, v(u(c))+60)) = b(bT)
	*I(p.Add(a, v(u(c))+56)) = aC
	if aC != 0 {
		goto U
	}
	bU = 1
	*B(p.Add(a, v(u(c))+60)) = b(bU)
U:
	bV = Fn28887(m, l0+64, c+56)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = i(*B(p.Add(a, v(u(c))+80)))
	if bX != 1 {
		goto e
	}
	bY = i(*B(p.Add(a, v(u(c))+60)))
	if bY&1 != 0 {
		goto e
	}
	Q = *I(p.Add(a, v(u(c))+56))
	if Q == 0 {
		goto e
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	m.T0[b0].(func(*base.Module, i))(m, Q)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
e:
	aD = Fn28861(m, c+160)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = 1
	*B(p.Add(a, v(u(c))+80)) = b(b3)
	b4 = 0
	*B(p.Add(a, v(u(c))+60)) = b(b4)
	*I(p.Add(a, v(u(c))+56)) = aD
	if aD != 0 {
		goto V
	}
	b5 = 1
	*B(p.Add(a, v(u(c))+60)) = b(b5)
V:
	b6 = Fn28887(m, l0+96, c+56)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = i(*B(p.Add(a, v(u(c))+80)))
	if b8 != 1 {
		goto f
	}
	b9 = i(*B(p.Add(a, v(u(c))+60)))
	if b9&1 != 0 {
		goto f
	}
	R = *I(p.Add(a, v(u(c))+56))
	if R == 0 {
		goto f
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	m.T0[cb].(func(*base.Module, i))(m, R)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
f:
	aE = Fn28861(m, c+112)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto s
	goto b
}
func Fn65964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var dW, ay, az, a8, ae, a9, dX, bM, bN, s, b, dY, dZ, d0, bO, bP i
	var bQ, d1, t, af, d2, ba, d3, bR, bS, d4, ag, ah, bb, aA, aB, bT i
	var bU, bc, bV, bd, k, d5, d6, bW, bX, c, g, A, l, d7, d8, ai i
	var be, bY, d9, ea, bZ, b0, b1, b2, aC, b3, bf, b4, b5, b6, bg, eb i
	var ec, aj, b7, aD, b8, b9, ca, C, cb, cc, cd, ce, cf, ak, D, ed i
	var ee, cg, bh, E, ef, eg, ch, w, aE, ci, cj, ck, cl, cm, F, cn i
	var co, cp, cq, cr, al, G, eh, ei, cs, bi, K, ej, ek, ct, bj, cu i
	var L, am, el, em, cv, N, bk, en, eo, cw, aF, an, cx, cy, bl, n i
	var o, ao, O, cz, aG, ep, cA, eq, cB, cC, cD, bm, aH, er, cE, aI i
	var cF, cG, cH, cI, cJ, cK, cL, P, cM, cN, cO, cP, cQ, ap, Q, es i
	var et, cR, bn, R, eu, ev, cS, x, cT, S, T, cU, bo, bp, bq, cV i
	var cW, br, bs, cX, cY, aJ, e, aK, aq, bt, ar, aL, aM, aN, cZ, U i
	var c0, aO, c1, c2, aP, c3, bu, c4, c5, c6, as, V, ew, ex, c7, bv i
	var W, ey, ez, c8, bw, f, c9, bx, da, aQ, by, aR, bz, eA, eB, db i
	var dc, aS, aT, dd, de, aU, df, at, aV, aW, bA, bB, dg, dh, bC, eC i
	var eD, di, bD, bE, dj, eE, dk, aX, aY, y, aZ, bF, bG, a0, a1, h i
	var dl, X, dm, a2, dn, do, dp, dq, Y, dr, ds, dt, du, dv, au, Z i
	var eF, eG, dw, bH, aa, eH, eI, dx, z, a3, dy, dz, dA, dB, dC, ab i
	var dD, dE, dF, dG, dH, av, ac, eJ, eK, dI, bI, ad, eL, eM, dJ, bJ i
	var dK, d, dL, bK, a4, bL, aw, dM, ax, dN, a5, a6, eN, dO, dP, dQ i
	var dR, dS, q, r, dT, dU, a7, dV i
	_ = eN
	dW = m.G0
	ay = dW - 16
	m.G0 = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if u(l3) < u(az+a8) {
		a7 = 0
		goto d
	}
	ae = l3 - az
	if u(a8) < u(ae) {
		goto x
	}
	s = az
	b = ae
y:
	*I(p.Add(a, v(u(l1))+28)) = ae
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 92, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	bO = dY + i(u(dZ*-1640531535)>>(uint(32-d0)%32))<<2
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	bQ = *I(p.Add(a, v(u(l1))+100))
	d1 = *I(p.Add(a, v(u(l1))+188))
	t = *I(p.Add(a, v(u(l1))+180))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 188, 4)))
	ba = *I(p.Add(a, v(u(l1))+16))
	d3 = *I(p.Add(a, v(u(l1))+184))
	bR = i(1) << (uint(d3) % 32)
	if u(bR) < u(b-ba) {
		goto z
	}
	bS = ba
A:
	d4 = *I(p.Add(a, v(u(l1))+24))
	if d4 != 0 {
		goto B
	}
	ag = bS
C:
	ah = *I(p.Add(a, u(t)))
	bb = *I(p.Add(a, v(u(t))+4))
	aA = ah - bb
	aB = ag - aA
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	bU = 4095
	if u(bT) < u(bU) {
		goto D
	}
	bc = bU
E:
	bV = l7 + -1
	bd = *I(p.Add(a, v(u(l1))+12))
	k = s + bd
	d5 = *I(p.Add(a, v(u(l1))+196))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 192, 4)))
	if u(l6) <= 4294967292 {
		goto F
	}
	ao = 0
	O = bV
G:
	cz = 1
	if u(cz) < u(ag) {
		goto H
	}
	aG = cz
I:
	if 2 < u(O) {
		S = ao
		T = O
		goto c
	}
	ep = *I(p.Add(a, v(u(l1))+32))
	cA = 32 - ep
	eq = *I(p.Add(a, u(l3)))
	cB = *I(p.Add(a, v(u(l1))+96))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	cD = *I(p.Add(a, v(u(l1))+4))
	bm = l3 - cD
	if u(bm) <= u(cC) {
		goto J
	}
	aH = cC
K:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(cD+aH)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cB+i(u(er*900185344)>>(uint(cA)%32))<<2)), 0, 4))) = aH
	cE = aH + 1
	if u(cE) < u(bm) {
		aH = cE
		goto K
	}
J:
	*I(p.Add(a, u(l2))) = bm
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(cB+i(u(eq*900185344)>>(uint(cA)%32))<<2)), 0, 4)))
	if u(aI) < u(aG) {
		S = ao
		T = O
		goto c
	}
	cF = b - aI
	if 262143 < u(cF) {
		S = ao
		T = O
		goto c
	}
	cG = s + aI
	cH = l4 + -3
	if u(l3) < u(cH) {
		goto L
	}
	ap = cG
	Q = l3
M:
	if u(l4+-1) <= u(Q) {
		bn = ap
		R = Q
		goto g
	}
	es = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 2))))
	et = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	if es != et {
		bn = ap
		R = Q
		goto g
	}
	cR = 2
	bn = ap + cR
	R = Q + cR
g:
	if u(l4) <= u(R) {
		cS = R
		goto N
	}
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))))
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	cS = R + base.B2i32(eu == ev)
N:
	x = cS - l3
h:
	if u(x) < 3 {
		S = ao
		T = O
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = x
	*I(p.Add(a, u(l0))) = cF + 3
	if u(bc) < u(x) {
		goto O
	}
	if l3+x != l4 {
		S = 1
		T = x
		goto c
	}
O:
	cT = 1
	dT = cT
	dU = b + cT
P:
	*I(p.Add(a, v(u(l1))+28)) = dU
	a7 = dT
d:
	m.G0 = ay + 16
	return a7
x:
	a9 = a8
Q:
	dX = Fn65935(m, l1, az+a9, l4, ae, 3, 0)
	a = m.M
	bM = dX + a9
	if u(bM) < u(ae) {
		a9 = bM
		goto Q
	}
	bN = *I(p.Add(a, v(u(l1))+4))
	s = bN
	b = l3 - bN
	goto y
z:
	bS = b - bR
	goto A
B:
	ag = ba
	goto C
D:
	bc = bT
	goto E
F:
	bW = l3 + 7
	bX = l4 + -3
	c = l3 + 3
	g = 0
	A = l6
	l = bV
R:
	if A != 3 {
		goto S
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ai = d7 + -1
T:
	be = b - ai
	bY = ai + -1
	if u(b-bd) <= u(bY) {
		goto U
	}
	if u(be) < u(ag) {
		n = g
		o = l
		goto b
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(l3-ai)), 0, 4)))
	ea = *I(p.Add(a, u(l3)))
	if (d9^ea)&16777215 != 0 {
		n = g
		o = l
		goto b
	}
	bZ = 0 - ai
	b0 = c + bZ
	if u(c) < u(bX) {
		goto V
	}
	L = c
	am = b0
W:
	if u(l4+-1) <= u(L) {
		N = L
		bk = am
		goto i
	}
	el = i(*H(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 2))))
	em = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	if el != em {
		N = L
		bk = am
		goto i
	}
	cv = 2
	N = L + cv
	bk = am + cv
i:
	if u(l4) <= u(N) {
		cw = N
		goto X
	}
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	cw = N + base.B2i32(en == eo)
X:
	aF = cw - c
e:
	an = aF + 3
	if u(an) <= u(l) {
		n = g
		o = l
		goto b
	}
	cx = l0 + g<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4, 4))) = an
	cy = 1
	*I(p.Add(a, u(cx))) = A - l6 + cy
	bl = g + cy
	if u(bc) < u(an) {
		a7 = bl
		goto d
	}
	if l3+an == l4 {
		a7 = bl
		goto d
	}
	n = bl
	o = an
b:
	if A != l6+2 {
		g = n
		A = A + 1
		l = o
		goto R
	}
	ao = n
	O = o
	goto G
S:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l5+A<<2)), 0, 4)))
	ai = d8
	goto T
Y:
	aF = i(u(base.I32_ctz(b2^b1)) >> 3)
	goto e
U:
	if u(b-(af+aB)) <= u(bY) {
		n = g
		o = l
		goto b
	}
	if 4294967292 < u(be-bd) {
		n = g
		o = l
		goto b
	}
	bg = bb - aB + be
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	ec = *I(p.Add(a, u(l3)))
	if (eb^ec)&16777215 != 0 {
		n = g
		o = l
		goto b
	}
	aj = bg + 3
	b7 = c + (ah - aj)
	if u(b7) < u(l4) {
		goto Z
	}
	aD = l4
aa:
	b8 = aD + -3
	if u(b8) <= u(c) {
		ak = aj
		D = c
		goto j
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b9 != ca {
		goto ab
	}
	dV = 7
	C = 0
ac:
	cb = l3 + dV + C
	if u(b8) <= u(cb) {
		goto ad
	}
	cc = C + 4
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(bg+dV+C)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	if cd == ce {
		C = cc
		goto ac
	}
	w = i(u(base.I32_ctz(ce^cd))>>3) + cc
k:
	if aj+w != ah {
		cu = w
		goto ae
	}
	aE = c + w
	ci = l4 + -3
	if u(aE) < u(ci) {
		goto af
	}
	al = k
	G = aE
ag:
	if u(l4+-1) <= u(G) {
		bi = al
		K = G
		goto l
	}
	eh = i(*H(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 2))))
	ei = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if eh != ei {
		bi = al
		K = G
		goto l
	}
	cs = 2
	bi = al + cs
	K = G + cs
l:
	if u(l4) <= u(K) {
		ct = K
		goto ah
	}
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ct = K + base.B2i32(ej == ek)
ah:
	bj = ct - aE
m:
	cu = bj + w
ae:
	aF = cu
	goto e
V:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b1 != b2 {
		goto Y
	}
	aC = 0
ai:
	b3 = bW + bZ + aC
	bf = bW + aC
	if u(bX) <= u(bf) {
		L = bf
		am = b3
		goto W
	}
	b4 = aC + 4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	if b5 == b6 {
		aC = b4
		goto ai
	}
	aF = i(u(base.I32_ctz(b6^b5))>>3) + b4
	goto e
ab:
	w = i(u(base.I32_ctz(ca^b9)) >> 3)
	goto k
j:
	if u(aD+-1) <= u(D) {
		bh = ak
		E = D
		goto n
	}
	ed = i(*H(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	ee = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	if ed != ee {
		bh = ak
		E = D
		goto n
	}
	cg = 2
	bh = ak + cg
	E = D + cg
n:
	if u(aD) <= u(E) {
		ch = E
		goto aj
	}
	ef = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ch = E + base.B2i32(ef == eg)
aj:
	w = ch - c
	goto k
Z:
	aD = b7
	goto aa
ad:
	cf = 4
	ak = aj + C + cf
	D = c + C + cf
	goto j
ak:
	bj = i(u(base.I32_ctz(ck^cj)) >> 3)
	goto m
af:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if cj != ck {
		goto ak
	}
	cl = 4
	cm = c + w
	F = 0
al:
	cn = cm + cl + F
	if u(ci) <= u(cn) {
		goto am
	}
	co = F + 4
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(k+cl+F)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if cp == cq {
		F = co
		goto al
	}
	bj = i(u(base.I32_ctz(cq^cp))>>3) + co
	goto m
am:
	cr = 4
	al = k + F + cr
	G = cm + F + cr
	goto ag
H:
	aG = ag
	goto I
c:
	cU = b + 9
	bo = -1
	bp = i(j(bo<<(uint(d1+bo)%32)) ^ j(bo))
	bq = bQ + b&bp<<3
	cV = i(1) << (uint(d5) % 32)
	*I(p.Add(a, u(bO))) = b
	if u(aG) <= u(bP) {
		goto an
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 8))) = 0
	bB = S
	dg = cV
	dh = T
	bC = cU
ao:
	eC = *I(p.Add(a, v(u(t))+92))
	eD = *I(p.Add(a, u(l3)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(eC+i(u(eD*-1640531535)>>(uint(32-d6)%32))<<2)), 0, 4)))
	if u(di) <= u(af) {
		q = bB
		r = bC
		goto a
	}
	bD = -1
	bE = i(j(bD<<(uint(d2+bD)%32)) ^ j(bD))
	if u(bE) < u(aA-af) {
		goto ap
	}
	dj = af
aq:
	eE = *I(p.Add(a, v(u(t))+100))
	dk = 0
	aX = dk
	aY = bB
	y = di
	aZ = dk
	bF = dh
	bG = dg + -1
	a0 = bC
ar:
	if u(aX) < u(aZ) {
		goto as
	}
	a1 = aZ
at:
	h = l3 + a1
	dl = bb + y
	X = dl + a1
	dm = h + (ah - X)
	if u(dm) < u(l4) {
		goto au
	}
	a2 = l4
av:
	dn = a2 + -3
	if u(dn) <= u(h) {
		au = X
		Z = h
		goto o
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if do != dp {
		goto aw
	}
	dq = 4
	Y = 0
ax:
	dr = h + dq + Y
	if u(dn) <= u(dr) {
		goto ay
	}
	ds = Y + 4
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(X+dq+Y)), 0, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 4)))
	if dt == du {
		Y = ds
		goto ax
	}
	z = i(u(base.I32_ctz(du^dt))>>3) + ds
p:
	if X+z != ah {
		dK = z
		goto az
	}
	a3 = h + z
	dy = l4 + -3
	if u(a3) < u(dy) {
		goto aA
	}
	av = k
	ac = a3
aB:
	if u(l4+-1) <= u(ac) {
		bI = av
		ad = ac
		goto q
	}
	eJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))))
	eK = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 2))))
	if eJ != eK {
		bI = av
		ad = ac
		goto q
	}
	dI = 2
	bI = av + dI
	ad = ac + dI
q:
	if u(l4) <= u(ad) {
		dJ = ad
		goto aC
	}
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 1))))
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	dJ = ad + base.B2i32(eL == eM)
aC:
	bJ = dJ - a3
r:
	dK = bJ + z
az:
	d = dK + a1
	if u(d) <= u(bF) {
		aw = aY
		dM = bF
		ax = a0
		goto aD
	}
	dL = l0 + aY<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(dL)), 4, 4))) = d
	bK = y + aB
	*I(p.Add(a, u(dL))) = b + 3 - bK
	if u(a0-bK) < u(d) {
		goto aE
	}
	a4 = a0
aF:
	bL = aY + 1
	if 4096 < u(d) {
		q = bL
		r = a4
		goto a
	}
	if l3+d == l4 {
		q = bL
		r = a4
		goto a
	}
	aw = bL
	dM = d
	ax = a4
aD:
	if u(y) <= u(dj) {
		q = aw
		r = ax
		goto a
	}
	if bG == 0 {
		q = aw
		r = ax
		goto a
	}
	if u(d+y) < u(aA) {
		goto aG
	}
	dN = s + aB + y
aH:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dN+d)), 0, 1))))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+d)), 0, 1))))
	eN = base.B2i32(u(a5) < u(a6))
	if u(a5) < u(a6) {
		goto aI
	}
	dO = aX
aJ:
	if u(a5) < u(a6) {
		goto aK
	}
	dP = d
aL:
	if u(a5) < u(a6) {
		goto aM
	}
	dQ = 0
aN:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(eE+y&bE<<3+dQ)), 0, 4)))
	if u(af) < u(dR) {
		aX = dO
		aY = aw
		y = dR
		aZ = dP
		bF = dM
		bG = bG + -1
		a0 = ax
		goto ar
	}
	q = aw
	r = ax
a:
	dT = q
	dU = r + -8
	goto P
aO:
	x = i(u(base.I32_ctz(cJ^cI)) >> 3)
	goto h
L:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4)))
	cJ = *I(p.Add(a, u(l3)))
	if cI != cJ {
		goto aO
	}
	cK = 4
	cL = s + aI
	P = 0
aP:
	cM = l3 + cK + P
	if u(cH) <= u(cM) {
		goto aQ
	}
	cN = P + 4
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cL+cK+P)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 4)))
	if cO == cP {
		P = cN
		goto aP
	}
	x = i(u(base.I32_ctz(cP^cO))>>3) + cN
	goto h
aQ:
	cQ = 4
	ap = cL + P + cQ
	Q = l3 + P + cQ
	goto M
s:
	dS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = dS
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = dS
	q = da
	r = bx
	goto a
an:
	cW = b - bp
	if u(b) < u(cW) {
		goto aR
	}
	br = cW
aS:
	bs = 4
	cX = l4 + -3
	cY = 0
	aJ = S
	e = bP
	aK = cV
	aq = bq + bs
	bt = T
	ar = bq
	aL = cY
	aM = cY
	aN = cU
aT:
	cZ = s + e
	if u(aM) < u(aL) {
		goto aU
	}
	U = aL
aV:
	c0 = cZ + U
	aO = l3 + U
	if u(aO) < u(cX) {
		goto aW
	}
	as = c0
	V = aO
aX:
	if u(l4+-1) <= u(V) {
		bv = as
		W = V
		goto t
	}
	ew = i(*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))))
	ex = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	if ew != ex {
		bv = as
		W = V
		goto t
	}
	c7 = 2
	bv = as + c7
	W = V + c7
t:
	if u(l4) <= u(W) {
		c8 = W
		goto aY
	}
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 1))))
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	c8 = W + base.B2i32(ey == ez)
aY:
	bw = c8 - aO
u:
	f = bw + U
	if u(f) <= u(bt) {
		aQ = aJ
		by = bt
		aR = aN
		goto aZ
	}
	c9 = l0 + aJ<<3
	*I(p.Add(a, base.MemoryEA(m, v(u(c9)), 4, 4))) = f
	*I(p.Add(a, u(c9))) = b + 3 - e
	if u(aN-e) < u(f) {
		goto a0
	}
	bx = aN
a1:
	da = aJ + 1
	if 4096 < u(f) {
		goto s
	}
	if l3+f == l4 {
		goto s
	}
	aQ = da
	by = f
	aR = bx
aZ:
	bz = bQ + e&bp<<3
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(cZ+f)), 0, 1))))
	eB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+f)), 0, 1))))
	if u(eB) <= u(eA) {
		goto a2
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = e
	if u(br) < u(e) {
		goto a3
	}
	at = aK
	aV = aq
	aW = ay + 12
f:
	bA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = bA
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = bA
	if at == bA {
		q = aQ
		r = aR
		goto a
	}
	bB = aQ
	dg = at
	dh = by
	bC = aR
	goto ao
aR:
	br = 0
	goto aS
aU:
	U = aM
	goto aV
aW:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if c1 != c2 {
		goto a4
	}
	aP = 0
a5:
	c3 = s + bs + (e + U) + aP
	bu = l3 + bs + U + aP
	if u(cX) <= u(bu) {
		as = c3
		V = bu
		goto aX
	}
	c4 = aP + 4
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if c5 == c6 {
		aP = c4
		goto a5
	}
	bw = i(u(base.I32_ctz(c6^c5))>>3) + c4
	goto u
a4:
	bw = i(u(base.I32_ctz(c2^c1)) >> 3)
	goto u
a0:
	bx = f + e
	goto a1
v:
	aU = aK + -1
	if aU == 0 {
		at = aU
		aV = aS
		aW = aT
		goto f
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	if u(aG) <= u(df) {
		aJ = aQ
		e = df
		aK = aU
		aq = aS
		bt = by
		ar = aT
		aL = dd
		aM = de
		aN = aR
		goto aT
	}
	at = aU
	aV = aS
	aW = aT
	goto f
a3:
	db = bz + 4
	dc = db
	aS = aq
	aT = db
	dd = aL
	de = f
	goto v
a2:
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = e
	if !(u(e) <= u(br)) {
		dc = bz
		aS = bz
		aT = ar
		dd = f
		de = aM
		goto v
	}
	at = aK
	aV = ay + 12
	aW = ar
	goto f
ap:
	dj = aA - bE
	goto aq
as:
	a1 = aX
	goto at
aw:
	z = i(u(base.I32_ctz(dp^do)) >> 3)
	goto p
o:
	if u(a2+-1) <= u(Z) {
		bH = au
		aa = Z
		goto w
	}
	eF = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 2))))
	eG = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	if eF != eG {
		bH = au
		aa = Z
		goto w
	}
	dw = 2
	bH = au + dw
	aa = Z + dw
w:
	if u(a2) <= u(aa) {
		dx = aa
		goto a6
	}
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	dx = aa + base.B2i32(eH == eI)
a6:
	z = dx - h
	goto p
au:
	a2 = dm
	goto av
ay:
	dv = 4
	au = X + Y + dv
	Z = h + Y + dv
	goto o
a7:
	bJ = i(u(base.I32_ctz(dA^dz)) >> 3)
	goto r
aA:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if dz != dA {
		goto a7
	}
	dB = 4
	dC = h + z
	ab = 0
a8:
	dD = dC + dB + ab
	if u(dy) <= u(dD) {
		goto a9
	}
	dE = ab + 4
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(k+dB+ab)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 4)))
	if dF == dG {
		ab = dE
		goto a8
	}
	bJ = i(u(base.I32_ctz(dG^dF))>>3) + dE
	goto r
a9:
	dH = 4
	av = k + ab + dH
	ac = dC + ab + dH
	goto aB
aE:
	a4 = d + bK
	goto aF
aG:
	dN = dl
	goto aH
aI:
	dO = d
	goto aJ
aK:
	dP = aZ
	goto aL
aM:
	dQ = 4
	goto aN
}
