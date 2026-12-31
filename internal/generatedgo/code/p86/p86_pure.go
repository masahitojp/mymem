package p86

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p85"
	"sync/atomic"
	p "unsafe"
)

func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var be, c, bf, bg, E, bh, as, bi, at, bj, bk, bl, bm, bn, F, bo i
	var e, bp, bq, G, br, bs, f, K, bt, au, bu, L, av, t, aw, bv i
	var ax, bw, bx, N, by, bz, bA, bB, bC, bD, O, bE, bF, bG, P, bH i
	var ay, bI, Q, bJ, g, bK, bL, R, bM, bN, S, bO, az, bP, bQ, T i
	var bR, w, l, q, n, o, bS, bT, U, bU, aA, bV, bW, bX, bY, V i
	var bZ, aB, aC, b0, b1, b2, b3, aD, x, b4, aE, y, b5, aF, b6, r i
	var b7, b8, b9, W, ca, aG, cb, X, cc, z, cd, ce, Y, cf, cg, aH i
	var A, aI, ch, ci, cj, ck, Z, aJ, aa, cl, ab, ac, ad, ae, cm, cn i
	var co, af, ag, ah, cp, cq, cr, cs, ct, cu, cv, ai, cw, cx, cy, aK i
	var cz, aL, cA, cB, cC, cD, aj, cE, cF, cG, aM, cH, cI, cJ, cK, cL i
	var cM, cN, cO, aN, cP, aO, cQ, cR, aP, cS, aQ, cT, ak, cU, cV, cW i
	var s, cX, cY, cZ, c0, c1, aR, c2, c3, c4, c5, C, c6, c7, al, c8 i
	var aS, aT, aU, aV, aW, k, D, am, an, c9, aX, ao, aY, da, aZ, db i
	var a0, dc, dd, a1, ap, a2, de, a3, df, a4, dg, aq, a5, a6, dh, a7 i
	var di, a8, dj, a9, dk, dl, ba, bb, dm, bc, dn, do, dp, dq, dr, ar i
	var ds, d i
	var dt, bd, du, dv j
	be = m.G0
	c = be - 752
	m.G0 = c
	if l2 != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn2573(m, 527710, 187, 232707)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	E = 0
	Fn654(m, l0, 80, 786691, E, E)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = E
b:
	m.G0 = c + 752
	return d
s:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2488, 4)))
	if as != 0 {
		goto t
	}
	at = 0
u:
	if at == 0 {
		goto j
	}
	bj = *I(p.Add(a, v(u(l0))+2488))
	bk = Fn2834(m, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if -1 < bk {
		goto j
	}
	Fn2571(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn2573(m, 527710, 195, 232707)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	F = 0
	Fn654(m, l0, 80, 786691, F, F)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		d = F
		goto b
	}
a:
	return 0
j:
	e = *I(p.Add(a, v(u(l0))+2476))
	if e != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn2573(m, 527710, 201, 232707)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	G = 0
	Fn654(m, l0, 80, 786691, G, G)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = G
	goto b
t:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	at = bi
	goto u
v:
	if e != 0 {
		goto w
	}
	f = 0
x:
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+12))
	if u(K+-770) < 2 {
		goto k
	}
	switch K + -65277 {
	case 0, 2:
		goto k
	case 1:
		goto c
	default:
	}
	if K != 256 {
		goto c
	}
k:
	if f != 0 {
		goto y
	}
	au = 0
z:
	if au != 2 {
		goto c
	}
	if f != 0 {
		goto A
	}
	L = 0
B:
	if L < 2 {
		goto c
	}
	av = l2 + 1
	t = l1 + 24
C:
	aw = av + -1
	if aw == 0 {
		goto c
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if bv == ax {
		goto D
	}
	Fn2571(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn2573(m, 527710, 219, 232707)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	N = 0
	Fn654(m, l0, 80, 786691, N, N)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	d = N
	goto b
w:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = bs
	goto x
c:
	if f != 0 {
		goto E
	}
	Fn2571(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn2573(m, 527710, 231, 232707)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	P = 0
	Fn654(m, l0, 80, 786691, P, P)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d = P
	goto b
y:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	au = bt & 983047
	goto z
A:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	L = bu
	goto B
F:
	Fn2571(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn2573(m, 527710, 224, 232707)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	O = 0
	Fn654(m, l0, 80, 786691, O, O)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d = O
	goto b
D:
	bz = *I(p.Add(a, u(l0)))
	bA = Fn4483(m, bz, ax, L, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if 0 < bA {
		av = aw
		t = t + 44
		goto C
	}
	goto F
E:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 68, 4)))
	if e != 0 {
		goto G
	}
	Q = 0
H:
	if Q != 0 {
		goto I
	}
	g = 0
J:
	if g != 0 {
		goto K
	}
	Fn2571(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn2573(m, 527710, 240, 232707)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	R = 0
	Fn654(m, l0, 80, 186, R, R)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d = R
	goto b
K:
	if l2 == 1 {
		goto l
	}
	if e != 0 {
		goto L
	}
	S = 0
M:
	if S != 0 {
		goto N
	}
	az = 0
O:
	if az&8388608 != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn2573(m, 527710, 252, 232707)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	T = 0
	Fn654(m, l0, 80, 406, T, T)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d = T
	goto b
G:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = bI
	goto H
I:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	g = bJ
	goto J
l:
	w = 0
	l = w
	q = w
P:
	if l == l2 {
		goto Q
	}
	n = c + 624 + l<<2
	o = l1 + l*44
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = bS
	if e != 0 {
		goto R
	}
	U = 0
S:
	if U != 0 {
		goto T
	}
	aA = 0
U:
	if aA&2097152 == 0 {
		goto V
	}
	if l3 != 0 {
		goto W
	}
	bV = *I(p.Add(a, u(n)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2612, 4)))
	bX = *I(p.Add(a, v(u(l0))+2484))
	if u(bV) < u(bW+bX) {
		goto d
	}
W:
	bY = *I(p.Add(a, v(u(l0))+8))
	if bY == 0 {
		goto X
	}
	V = c + 208 + l*13
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+2454)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 4))) = bZ
	aB = i(*H(p.Add(a, v(u(l0))+32)))
	aC = 8
	b0 = aB<<(uint(aC)%32) | i(u(aB)>>(uint(aC)%32))
	*H(p.Add(a, u(V))) = h(b0)
	b1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+2458)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(V+6)), 0, 2))) = h(b1)
Y:
	aD = 13
	x = c + 208 + l*aD
	b4 = *I(p.Add(a, v(u(o))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))) = b(b4)
	aE = i(*H(p.Add(a, v(u(l0))+12)))
	y = 8
	b5 = aE<<(uint(y)%32) | i(u(aE)>>(uint(y)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 9, 2))) = h(b5)
	aF = i(*H(p.Add(a, v(u(o))+8)))
	b6 = aF<<(uint(y)%32) | i(u(aF)>>(uint(y)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 2))) = h(b6)
	r = Fn2721(m, e, 22, aD, x)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if 0 < r {
		goto Z
	}
	Fn2571(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn2573(m, 527710, 296, 232707)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	W = 0
	Fn654(m, l0, 80, 786691, W, W)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d = W
	goto b
L:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	S = bN
	goto M
N:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	az = bO
	goto O
d:
	d = 0
	goto b
Q:
	if l2 == 1 {
		goto m
	}
	ac = l1 + 20
	ad = l2
	ae = c + 80
aa:
	if ad == 0 {
		goto ab
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = cm
	ac = ac + 44
	ad = ad + -1
	ae = ae + 4
	goto aa
g:
	l = l + 1
	q = ab
	goto P
n:
	aa = 0
	if Z == aa {
		d = aa
		goto b
	}
	cl = base.I32_rem_u_s(Z, g)
	if cl != 0 {
		d = aa
		goto b
	}
	ab = aJ
	goto g
V:
	if base.B2i32(l3 == w)|base.B2i32(g == 1)|base.B2i32(ay != w) != 0 {
		goto o
	}
	X = *I(p.Add(a, u(n)))
	cc = base.I32_rem_u_s(X, g)
	z = g - cc
	if u(z) < 257 {
		goto ac
	}
	Fn2571(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn2573(m, 527710, 314, 232707)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Y = 0
	Fn654(m, l0, 80, 786691, Y, Y)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d = Y
	goto b
R:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	U = bT
	goto S
T:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	aA = bU
	goto U
X:
	dt = *J(p.Add(a, v(u(l0))+2452))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208+l*13)), 0, 8))) = dt
	b2 = Fn700(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto d
	}
	goto Y
Z:
	aG = *I(p.Add(a, u(n)))
	if l3 == 0 {
		Z = aG
		aJ = r
		goto n
	}
	*I(p.Add(a, u(n))) = aG + r
	cb = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, v(u(o))+8)) = cb + r
	ab = r
	goto g
o:
	if l3 != 0 {
		ab = q
		goto g
	}
	ck = *I(p.Add(a, u(n)))
	Z = ck
	aJ = q
	goto n
ac:
	cg = z + -1
	aH = X
	A = X
ad:
	aI = aH + z
	if !(u(aI) <= u(A)) {
		ch = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(ch+A)), 0, 1))) = b(cg)
		ci = *I(p.Add(a, u(n)))
		aH = ci
		A = A + 1
		goto ad
	}
	*I(p.Add(a, u(n))) = aI
	cj = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, v(u(o))+8)) = cj + z
	goto o
ae:
	Fn2571(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn2573(m, 527710, 340, 232707)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ar = 0
	Fn654(m, l0, 80, 406, ar, ar)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	d = ar
	goto b
m:
	cx = *I(p.Add(a, v(u(l0))+8))
	if cx != 0 {
		goto h
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2592, 4)))
	if cy == 0 {
		goto h
	}
	aK = 0
	if l3 == aK {
		aL = aK
		goto af
	}
	cz = *I(p.Add(a, v(u(l0))+2584))
	aL = base.B2i32(cz == 0)
af:
	cA = Fn2721(m, e, 42, aL, l0+2452)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if 0 < cA {
		goto h
	}
	Fn2571(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn2573(m, 527710, 373, 232707)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aj = 0
	Fn654(m, l0, 80, 786691, aj, aj)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	d = aj
	goto b
ab:
	cn = Fn2721(m, e, 34, l2, c+80)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn < 1 {
		goto ae
	}
	af = l1 + 24
	ag = l2
	ah = c + 80
ag:
	if ag != 0 {
		cp = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = cp
		af = af + 44
		ag = ag + -1
		ah = ah + 4
		goto ag
	}
	cq = Fn2721(m, e, 35, l2, c+80)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq < 1 {
		goto ah
	}
	cs = Fn2721(m, e, 36, l2, c+624)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if 0 < cs {
		goto m
	}
ah:
	Fn2571(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn2573(m, 527710, 353, 232707)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ai = 0
	Fn654(m, l0, 80, 406, ai, ai)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	d = ai
	goto b
h:
	if ay == 0 {
		goto ai
	}
	if l2 == 1 {
		goto aj
	}
	Fn2571(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn2573(m, 527710, 383, 232707)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aM = 0
	Fn654(m, l0, 80, 786691, aM, aM)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
ai:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 4)))
	C = Fn2805(m, e, c3, c4, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if e != 0 {
		goto ak
	}
	al = 0
al:
	if al != 0 {
		goto am
	}
	aS = 0
an:
	if aS&1048576 == 0 {
		goto ao
	}
	aT = base.B2i32(-1 < C)
	if l3 != 0 {
		d = aT
		goto b
	}
	if -1 < C {
		goto p
	}
	d = aT
	goto b
aj:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 4)))
	cL = Fn2724(m, e, cI, c+76, cJ, cK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto d
	}
	cN = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(l1))+8)) = cN
	if l3 != 0 {
		goto i
	}
	if f != 0 {
		goto ap
	}
	aN = 0
aq:
	if aN != 6 {
		goto ar
	}
	cP = *I(p.Add(a, v(u(l1))+20))
	aO = 8
	*I(p.Add(a, v(u(l1))+20)) = cP + aO
	cQ = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l1))+24)) = cQ + aO
e:
	if l4 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = 0
	s = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = -1
	*I(p.Add(a, v(u(s))+12)) = l5
	*I(p.Add(a, v(u(s))+8)) = l4
	*I(p.Add(a, v(u(s))+4)) = 7
	*I(p.Add(a, u(s))) = 519982
	bd = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = bd
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = bd
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = cX
	du = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = du
	dv = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, v(u(c))+52)) = dv
	cY = Fn2742(m, e, c+32)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn2573(m, 527710, 425, 232707)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aR = 0
	Fn654(m, l0, 80, 786691, aR, aR)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto d
i:
	d = 1
	goto b
ar:
	if f != 0 {
		goto as
	}
	aP = 0
at:
	if aP != 7 {
		goto au
	}
	cS = *I(p.Add(a, v(u(l1))+20))
	aQ = 8
	*I(p.Add(a, v(u(l1))+20)) = cS + aQ
	cT = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l1))+24)) = cT + aQ
	goto e
ap:
	cO = *I(p.Add(a, v(u(f))+16))
	aN = cO & 983047
	goto aq
au:
	if g == 1 {
		goto e
	}
	ak = *I(p.Add(a, v(u(l0))+12))
	if u(ak+-770) < 2 {
		goto q
	}
	switch ak + -65277 {
	case 0, 2:
		goto q
	case 1:
		goto e
	default:
	}
	if ak != 256 {
		goto e
	}
q:
	cU = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = cU + g
	cV = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, v(u(l1))+24)) = cV + g
	cW = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = cW - g
	goto e
as:
	cR = *I(p.Add(a, v(u(f))+16))
	aP = cR & 983047
	goto at
p:
	if q != 0 {
		goto av
	}
	aV = l5
aw:
	aW = l2 + 1
	k = l1 + 12
	D = l4
ax:
	am = aW + -1
	an = base.B2i32(am == 0)
	if am == 0 {
		d = an
		goto b
	}
	if f != 0 {
		goto ay
	}
	aX = 0
az:
	if aX != 6 {
		goto aA
	}
	ao = 8
	aY = k + ao
	da = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	*I(p.Add(a, u(aY))) = da + ao
	aZ = k + 12
	db = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	*I(p.Add(a, u(aZ))) = db + ao
	a0 = k + -4
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	*I(p.Add(a, u(a0))) = dc + -8
f:
	a9 = 8
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(k+a9)), 0, 4)))
	if l4 != 0 {
		goto aB
	}
	ba = 0
aC:
	if l4 != 0 {
		goto aD
	}
	bb = 0
aE:
	if f != 0 {
		goto aF
	}
	bc = 0
aG:
	dn = *I(p.Add(a, u(l0)))
	do = Fn7881(m, k+-4, dk, dl, ba, bb, g, aV, i(u(bc)>>21)&1, dn)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do != 0 {
		aW = am
		k = k + 44
		D = D + a9
		goto ax
	}
	d = an
	goto b
ao:
	aU = base.B2i32(C != 0)
	if l3 != 0 {
		d = aU
		goto b
	}
	if C == 0 {
		d = aU
		goto b
	}
	goto p
ak:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	al = c7
	goto al
am:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	aS = c8
	goto an
av:
	aV = q
	goto aw
aA:
	if f != 0 {
		goto aH
	}
	a1 = 0
aI:
	if a1 != 7 {
		goto aJ
	}
	ap = 8
	a2 = k + ap
	de = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	*I(p.Add(a, u(a2))) = de + ap
	a3 = k + 12
	df = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	*I(p.Add(a, u(a3))) = df + ap
	a4 = k + -4
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	*I(p.Add(a, u(a4))) = dg + -8
	goto f
ay:
	c9 = *I(p.Add(a, v(u(f))+16))
	aX = c9 & 983047
	goto az
aJ:
	if g == 1 {
		goto f
	}
	aq = *I(p.Add(a, v(u(l0))+12))
	if u(aq+-770) < 2 {
		goto r
	}
	switch aq + -65277 {
	case 0, 2:
		goto r
	case 1:
		goto f
	default:
	}
	if aq != 256 {
		goto f
	}
r:
	a5 = k + -4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if u(a6) < u(g) {
		d = an
		goto b
	}
	*I(p.Add(a, u(a5))) = a6 - g
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = dh - g
	a7 = k + 8
	di = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	*I(p.Add(a, u(a7))) = di + g
	a8 = k + 12
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	*I(p.Add(a, u(a8))) = dj + g
	goto f
aH:
	dd = *I(p.Add(a, v(u(f))+16))
	a1 = dd & 983047
	goto aI
aB:
	ba = D
	goto aC
aD:
	bb = D + 4
	goto aE
aF:
	dm = *I(p.Add(a, v(u(f))+16))
	bc = dm
	goto aG
}
func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var cf, w, cg, ch, ci, cj, be, ck, cl, bf, bg, cm, cn, co, ad, cp i
	var cq, aA, cr, x, cs, ct, cu, cv, cw, bh, aB, U, cx, bi, bj, bk i
	var ae, N, aC, aD, bl, cy, aE, cz, cA, cB, bm, bn, cC, cD, cE, aF i
	var cF, cG, aG, cH, bo, bp, bq, br, bs, cI, cJ, aH, cK, aI, af, bt i
	var V, bu, bv, O, aJ, aK, r, aL, G, W, aM, aN, ag, ah, d, cL i
	var e, cM, b, cN, c, cO, X, aO, ai, H, P, y, aj, cP, cQ, Q i
	var aP, Y, cR, bw, bx, by, ak, R, aQ, aR, bz, cS, aS, cT, cU, cV i
	var bA, bB, cW, cX, cY, J, bC, K, bD, cZ, bE, bF, bG, c0, bH, bI i
	var c1, c2, aT, c3, c4, c5, bJ, c6, bK, z, c7, al, bL, aU, c8, bM i
	var bN, c9, da, db, bO, dc, dd, Z, bP, bQ, aV, de, aW, am, an, aa i
	var aX, ao, aY, bR, df, dg, bS, dh, di, bT, bU, bV, aZ, dj, dk, ap i
	var dl, dm, dn, bW, do, dp, bX, bY, dq, aq, ar, bZ, f, dr, b0, b1 i
	var as, at, b2, ds, au, a0, b3, dt, du, dv, a1, dw, g, dx, ab, a2 i
	var a3, b4, dy, dz, dA, dB, dC, b5, b6, dD, dE, dF, a4, a5, dG, b7 i
	var dH, dI, dJ, a6, dK, b8, dL, dM, av, b9, a7, aw, dN, dO, a8, S i
	var ac, L, dP, dQ, ax, dR, dS, a9, dT, ca, cb, dU, dV, dW, dX, dY i
	var dZ, ba, d0, cc, d1, d2, ay, az, d3, d4, d5, d6, T, h, k, l i
	var n, o, q, A, C, D, s, E, t, F, d7, d8, d9, bb, cd, ea i
	var eb, bc, ce, ec, ed, ee, bd i
	_, _, _ = cy, cP, cS
	cf = m.G0
	w = cf - 16
	m.G0 = w
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	if ch == 0 {
		goto g
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	if cj == 0 {
		goto g
	}
	be = *I(p.Add(a, v(u(l0))+8))
	if l3 != 0 {
		goto j
	}
	if l2 == 0 {
		goto j
	}
	if l2 == be {
		goto j
	}
	ck = Fn2084(m, l0, l1, l2, 0, l6)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	bd = ck
p:
	m.G0 = w + 16
	return bd
c:
	Fn2033(m, A)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn3734(m, D, 522829, 811)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn3734(m, E, 522829, 812)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if s == 0 {
		goto q
	}
	bb = s
y:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if cd == 0 {
		goto z
	}
	Fn3734(m, cd, 522829, 817)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bb = bb + 4
	goto y
b:
	A = h
	C = 0
	D = k
	s = l
	E = n
	t = o
	F = q
	goto c
k:
	ag = W + l3
	ah = ag << 2
	d = Fn3730(m, ah, 522829, 542)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e = Fn3730(m, ah, 522829, 543)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	b = Fn3730(m, ah+4, 522829, 545)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	c = Fn3730(m, ah, 522829, 546)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if b == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
A:
	X = 0
	if d == X {
		T = X
		goto e
	}
	if e == 0 {
		T = X
		goto e
	}
	if b == 0 {
		T = X
		goto e
	}
	if c == 0 {
		T = X
		goto e
	}
	aO = aK + l3
	ai = 0
	H = ai
	P = ai
	y = ai
	aj = ai
B:
	if aO == P {
		goto C
	}
	cP = base.B2i32(u(l3) <= u(P))
	if u(l3) <= u(P) {
		Q = l2
		goto D
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l5+H)), 0, 4)))
	Q = cQ
D:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	Y = aP + -1
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 1))))
	if cR&4 == 0 {
		goto E
	}
	bw = *I(p.Add(a, v(u(Q))+8))
	bx = 0
	if bx < bw {
		goto F
	}
	by = bx
G:
	ak = 0
	R = ak
	aQ = ak
	aR = ak
	bz = ak
H:
	if by == R {
		goto I
	}
	cS = base.B2i32(Y == R)
	if Y == R {
		goto J
	}
	aS = bz
K:
	cT = *I(p.Add(a, u(Q)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT+aQ)), 0, 4)))
	cV = Fn1357(m, cU)
	a = m.M
	if Y == R {
		goto L
	}
	bA = 0
M:
	R = R + 1
	aQ = aQ + 4
	aR = (aS^-1)&32 + aR + bA
	bz = aS
	goto H
r:
	O = 0
	aJ = bu
	aK = O
	r = bv
	aL = O
	G = O
	W = O
	aM = O
	aN = O
	goto k
g:
	if l2 != 0 {
		goto N
	}
	bu = 1
	bv = 0
	goto r
j:
	if l2 != 0 {
		goto g
	}
	bf = 1
	if l3 != bf {
		goto g
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if bg != be {
		goto O
	}
	bu = bf
	bv = 0
	goto r
a:
	return 0
O:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	cn = Fn2084(m, l0, l1, bg, cm, l6)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bd = cn
	goto p
N:
	ad = *I(p.Add(a, v(u(l0))+4))
	if ad != 0 {
		goto P
	}
	Fn2571(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn2573(m, 522829, 501, 304481)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aA = 0
	Fn2574(m, 16, 113, aA, aA)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bt = aA
Q:
	V = 0
	h = bt
	k = V
	l = V
	n = V
	o = V
	q = V
	goto b
P:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if x == 0 {
		goto l
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if cs == 0 {
		goto l
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4)))
	cv = Fn2061(m, l0, ad, cu, l6)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto l
	}
	bh = *I(p.Add(a, v(u(x))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	U = aB + -1
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if cx&4 == 0 {
		goto R
	}
	bi = *I(p.Add(a, v(u(l2))+8))
	bj = 0
	if bj < bi {
		goto S
	}
	bk = bj
T:
	ae = 0
	N = ae
	aC = ae
	aD = ae
	bl = ae
U:
	if bk == N {
		goto V
	}
	cy = base.B2i32(U == N)
	if U == N {
		goto W
	}
	aE = bl
X:
	cz = *I(p.Add(a, u(l2)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz+aC)), 0, 4)))
	cB = Fn1357(m, cA)
	a = m.M
	if U == N {
		goto Y
	}
	bm = 0
Z:
	N = N + 1
	aC = aC + 4
	aD = (aE^-1)&32 + aD + bm
	bl = aE
	goto U
l:
	aI = 1
	af = 0
	aJ = af
	aK = aI
	r = af
	aL = ad
	G = af
	W = aI
	aM = af
	aN = aI
	goto k
m:
	cF = base.I32_div_u_s(aF, bh)
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	aG = *I(p.Add(a, v(u(x))+8))
	cH = *I(p.Add(a, v(u(x))+12))
	bo = cH + -1
	if cG != aG<<(uint(bo)%32) {
		goto aa
	}
	bp = 1
	bq = cF + bp
	if u(bq) < u(aG) {
		goto ab
	}
	br = aG
ac:
	bs = 0
	aJ = bp
	aK = bs
	r = bh
	aL = ad
	G = x
	W = br
	aM = i(1) << (uint(bo) % 32)
	aN = bs
	goto k
R:
	if aB != 0 {
		goto ad
	}
	aF = 0
	goto m
S:
	bk = bi
	goto T
V:
	if aB != 0 {
		goto ae
	}
	bn = 0
af:
	aF = bn
	goto m
W:
	aE = -1
	goto X
Y:
	bm = cB
	goto Z
ae:
	bn = aD
	goto af
ad:
	cC = *I(p.Add(a, u(l2)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC+U<<2)), 0, 4)))
	cE = Fn1357(m, cD)
	a = m.M
	aF = cE + U<<5
	goto m
aa:
	Fn2571(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn2573(m, 522829, 528, 304481)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aH = 0
	Fn2574(m, 16, 786691, aH, aH)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bt = aH
	goto Q
ab:
	br = bq
	goto ac
e:
	h = T
	k = d
	l = b
	n = e
	o = 0
	q = c
	goto b
d:
	T = 0
	goto e
C:
	if W == 0 {
		aq = ag
		ar = y
		goto h
	}
	if G != 0 {
		goto ag
	}
	if aN != 0 {
		aq = ag
		ar = y
		goto h
	}
	Fn2571(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn2573(m, 522829, 580, 304481)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aT = 0
	Fn2574(m, 16, 786691, aT, aT)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	T = aT
	goto e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+H)), 0, 4))) = K
	bD = b + H
	*I(p.Add(a, base.MemoryEA(m, v(u(bD+4)), 0, 4))) = 0
	if u(l3) <= u(P) {
		bE = l2
		goto ah
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l5+H)), 0, 4)))
	bE = cZ
ah:
	bF = e + H
	bG = Fn1595(m, bE, K, bF)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4))) = bG
	if bG == 0 {
		goto d
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	if u(y) < u(bH) {
		goto ai
	}
	bI = y
aj:
	H = H + 4
	P = P + 1
	y = bI
	aj = i(j(i(1)<<(uint(K+-1)%32)) + j(aj))
	goto B
ak:
	if u(J) <= 799 {
		goto al
	}
	K = 5
	goto f
n:
	if u(J) <= 1999 {
		goto ak
	}
	K = 6
	goto f
E:
	if aP != 0 {
		goto am
	}
	J = 0
	goto n
F:
	by = bw
	goto G
I:
	if aP != 0 {
		goto an
	}
	bB = 0
ao:
	J = bB
	goto n
J:
	aS = -1
	goto K
L:
	bA = cV
	goto M
an:
	bB = aR
	goto ao
am:
	cW = *I(p.Add(a, u(Q)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW+Y<<2)), 0, 4)))
	cY = Fn1357(m, cX)
	a = m.M
	J = cY + Y<<5
	goto n
al:
	if !(u(J) <= 299) {
		K = 4
		goto f
	}
	if !(u(J) <= 69) {
		K = 3
		goto f
	}
	if 19 < u(J) {
		goto ap
	}
	bC = 1
aq:
	K = bC
	goto f
ap:
	bC = 2
	goto aq
ai:
	bI = bH
	goto aj
h:
	bZ = aj << 2
	f = Fn3730(m, bZ+4, 522829, 688)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	b0 = 0
	b1 = f + bZ
	*I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4))) = b0
	as = f
	at = b0
ar:
	if at == aO {
		goto as
	}
	b2 = at << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+b2)), 0, 4))) = as
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(d+b2)), 0, 4)))
	au = as
	a0 = 0
at:
	if i(u(a0)>>(uint(ds+-1)%32)) != 0 {
		goto au
	}
	b3 = Fn2036(m, l0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = b3
	if b3 == 0 {
		goto s
	}
	au = au + 4
	a0 = a0 + 1
	goto at
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = 0
	if aJ != 0 {
		goto av
	}
	Fn2571(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn2573(m, 522829, 589, 304481)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bJ = 0
	Fn2574(m, 16, 786691, bJ, bJ)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto d
av:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+l3<<2)), 0, 4))) = bK
	z = Fn1595(m, l2, bK, w+12)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	al = *I(p.Add(a, v(u(w))+12))
	if !(u(y) < u(al)) {
		bL = 2
		aU = l3 << (uint(bL) % 32)
		*I(p.Add(a, base.MemoryEA(m, v(u(b+aU)), 0, 4))) = z
		*I(p.Add(a, base.MemoryEA(m, v(u(e+aU)), 0, 4))) = al
		c8 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+aU)), 0, 4))) = c8
		bM = l3 + 1
		*I(p.Add(a, base.MemoryEA(m, v(u(b+bM<<(uint(bL)%32))), 0, 4))) = 0
		aq = bM
		ar = y
		goto h
	}
	if u(W*r) <= u(al) {
		Z = ag
		goto t
	}
	bN = base.I32_div_u_s(r+al+-1, r)
	c9 = *I(p.Add(a, v(u(G))+8))
	if u(bN) <= u(c9) {
		goto aw
	}
	Fn2571(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn2573(m, 522829, 632, 304481)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bO = 0
	Fn2574(m, 16, 786691, bO, bO)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn3734(m, z, 522829, 633)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto d
t:
	if u(l3) < u(Z) {
		goto ax
	}
	bP = l3
ay:
	bQ = 2
	aV = l3 << (uint(bQ) % 32)
	de = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	aW = c + aV
	am = l3
	an = de
	aa = e + aV
	aX = b + aV
	ao = y
	aY = z
az:
	if bP == am {
		goto aA
	}
	if u(Z+-1) <= u(am) {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = r
	bR = *I(p.Add(a, v(u(w))+12))
	if u(r) <= u(bR) {
		goto aC
	}
	Fn2571(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn2573(m, 522829, 647, 304481)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bS = 0
	Fn2574(m, 16, 786691, bS, bS)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn3734(m, z, 522829, 648)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto d
aw:
	Z = bN + l3
	goto t
ax:
	bP = Z
	goto ay
aA:
	Fn3734(m, z, 522829, 678)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aq = Z
	ar = ao
	goto h
u:
	bV = aX + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4))) = 0
	aZ = Fn3730(m, bU, 522829, 660)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = aZ
	if aZ != 0 {
		goto aD
	}
	Fn3734(m, z, 522829, 662)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto d
aB:
	bT = *I(p.Add(a, v(u(w))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = bT
	bU = bT
	goto u
aC:
	*I(p.Add(a, v(u(w))+12)) = bR - r
	bU = r
	goto u
aD:
	ap = *I(p.Add(a, u(aa)))
	if ap == 0 {
		goto aE
	}
	base.MemoryCopy(m, aZ, aY, ap)
aE:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if dl != 0 {
		goto aF
	}
	Fn2571(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	Fn2573(m, 522829, 670, 304481)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bW = 0
	Fn2574(m, 16, 786691, bW, bW)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	Fn3734(m, z, 522829, 671)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto d
aF:
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = an
	if u(ao) < u(ap) {
		goto aG
	}
	bX = ao
aH:
	bY = 4
	aW = aW + bY
	am = am + 1
	an = an + aM<<(uint(bQ)%32)
	aa = aa + bY
	aX = bV
	ao = bX
	aY = aY + r
	goto az
aG:
	bX = ap
	goto aH
s:
	h = 0
	k = d
	l = b
	n = e
	o = f
	q = c
	goto b
as:
	if as == b1 {
		goto aI
	}
	Fn2571(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn2573(m, 522829, 705, 304481)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	a1 = 0
	Fn2574(m, 16, 786691, a1, a1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	h = a1
	k = d
	l = b
	n = e
	o = f
	q = c
	goto b
au:
	as = au
	at = at + 1
	goto ar
aI:
	g = Fn2036(m, l0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	ab = 0
aJ:
	if ab == aO {
		goto aK
	}
	a2 = ab << 2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+a2)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if u(l3) <= u(ab) {
		goto aL
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l4+a2)), 0, 4)))
	dz = Fn2037(m, b4, dy)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		goto v
	}
	h = g
	k = d
	l = b
	n = e
	o = f
	q = c
	goto b
aK:
	a6 = 0
	dK = *I(p.Add(a, u(l0)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 112, 4)))
	if b8 == a6 {
		A = g
		C = a6
		D = d
		s = b
		E = e
		t = f
		F = c
		goto c
	}
	dL = m.T0[b8].(func(*base.Module, i, i, i, i) i)(m, l0, aj, f, l6)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		A = g
		C = a6
		D = d
		s = b
		E = e
		t = f
		F = c
		goto c
	}
	av = 1
	b9 = ar
	a7 = 0
aM:
	aw = b9 + -1
	if aw < 0 {
		goto aN
	}
	if av != 0 {
		goto aO
	}
	dN = Fn2071(m, l0, l1, l1, l6)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN == 0 {
		h = g
		k = d
		l = b
		n = e
		o = f
		q = c
		goto b
	}
aO:
	a8 = aq
	S = av
	ac = 0
	L = a7
aP:
	if a8 == 0 {
		av = S
		b9 = aw
		a7 = L
		goto aM
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(e+ac)), 0, 4)))
	if u(dP) <= u(aw) {
		ay = S
		az = L
		goto i
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(b+ac)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(dQ+aw)), 0, 1))))
	if ax == 0 {
		ay = S
		az = L
		goto i
	}
	if L == i(u(ax)>>7) {
		a9 = L
		goto aQ
	}
	if S != 0 {
		goto aR
	}
	dR = Fn2072(m, l0, l1, l6)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		h = g
		k = d
		l = b
		n = e
		o = f
		q = c
		goto b
	}
aR:
	a9 = base.B2i32(L == 0)
aQ:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(c+ac)), 0, 4)))
	ca = base.I32_extend8_s(ax) >> 7
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(dT+(ax^ca-ca)&254<<1)), 0, 4)))
	if S == 0 {
		goto aS
	}
	dU = Fn2037(m, l1, cb)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		h = g
		k = d
		l = b
		n = e
		o = f
		q = c
		goto b
	}
	dW = Fn2076(m, l0, l1, l6)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		ay = 0
		az = a9
		goto i
	}
	Fn2571(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn2573(m, 522829, 784, 304481)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ba = 0
	Fn2574(m, 16, 163, ba, ba)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	A = g
	C = ba
	D = d
	s = b
	E = e
	t = f
	F = c
	goto c
v:
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(d+a2)), 0, 4)))
	if u(b5) < 2 {
		goto w
	}
	b6 = 0
	dD = *I(p.Add(a, u(a3)))
	dE = Fn2071(m, l0, g, dD, l6)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE == 0 {
		A = g
		C = b6
		D = d
		s = b
		E = e
		t = f
		F = c
		goto c
	}
	a4 = 1
	a5 = a3
aT:
	if i(u(a4)>>(uint(b5+-1)%32)) != 0 {
		goto w
	}
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	b7 = a5 + 4
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	dI = Fn2070(m, l0, dH, dG, g, l6)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		a4 = a4 + 1
		a5 = b7
		goto aT
	}
	A = g
	C = b6
	D = d
	s = b
	E = e
	t = f
	F = c
	goto c
aL:
	dB = Fn2037(m, b4, aL)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == 0 {
		h = g
		k = d
		l = b
		n = e
		o = f
		q = c
		goto b
	}
	goto v
w:
	ab = ab + 1
	goto aJ
aN:
	if av == 0 {
		goto aU
	}
	d3 = Fn2064(m, l0, l1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		h = g
		k = d
		l = b
		n = e
		o = f
		q = c
		goto b
	}
x:
	A = g
	C = 1
	D = d
	s = b
	E = e
	t = f
	F = c
	goto c
i:
	a8 = a8 + -1
	S = ay
	ac = ac + 4
	L = az
	goto aP
aS:
	cc = 0
	d1 = Fn2070(m, l0, l1, l1, cb, l6)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		A = g
		C = cc
		D = d
		s = b
		E = e
		t = f
		F = c
		goto c
	}
	ay = cc
	az = a9
	goto i
aU:
	if a7 == 0 {
		goto x
	}
	d5 = Fn2072(m, l0, l1, l6)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		h = g
		k = d
		l = b
		n = e
		o = f
		q = c
		goto b
	}
	goto x
q:
	if t == 0 {
		goto o
	}
	bc = t
aV:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	if ce == 0 {
		goto aW
	}
	Fn2034(m, ce)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bc = bc + 4
	goto aV
z:
	Fn3734(m, s, 522829, 819)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto q
o:
	Fn3734(m, F, 522829, 827)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bd = C
	goto p
aW:
	Fn3734(m, t, 522829, 825)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn11111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, c, s, ad, ae, k, t, af, aT, aU, aV, ag, ah, ai, aW, aX i
	var aY, aZ, a0, a1, a2, a3, a4, a5, g, w, aj, a6, a7, a8, a9, ba i
	var ak, bb, bc, al, bd, be, am, bf, bg, bh, an, bi, bj, bk, bl, ao i
	var x, bm, bn, bo, bp, bq, l, br, bs, bt, bu, y, bv, bw, bx, by i
	var bz, bA, z, bB, bC, bD, ap, A, bE, bF, aq, C, bG, bH, bI, bJ i
	var bK, n, bL, bM, bN, bO, D, bP, bQ, bR, bS, ar, bT, bU, bV, as i
	var o, q, bW, bX, bY, bZ, b0, E, at, b1, b2, b3, b4, b5, b6, b7 i
	var F, b8, b9, ca, cb, cc, au, cd, ce, av, cf, cg, ch, aw, ci, cj i
	var ck, cl, cm, cn, co, cp, ax, cq, cr, cs, ct, cu, cv, cw, G, cx i
	var cy, cz, cA, cB, ay, az, cC, aA, H, aB, aC, aD, cD, cE, cF, aE i
	var aF, aG, K, aH, cG, cH, cI, cJ, cK, aI, L, aJ, cL, cM, cN, cO i
	var cP, aK, N, cQ, cR, cS, cT, cU, r, cV, cW, cX, cY, O, cZ, c0 i
	var c1, c2, c3, P, c4, c5, c6, aL, c7, c8, Q, c9, da, db, dc, dd i
	var de, R, df, dg, dh, di, S, aM, dj, dk, dl, dm, dn, do, dp, dq i
	var dr, ds, dt, du, dv, dw, h, dx, dy, T, dz, dA, dB, dC, dD, U i
	var dE, dF, dG, d, dH, dI, V, dJ, dK, dL, dM, dN, W, dO, dP, dQ i
	var f, dR, dS, X, dT, dU, dV, e i
	var dW, Y, aN, dX, dY, dZ, d0, Z, aO, d1, d2, aa, aP, d3, ab, aQ j
	var d4, d5, d6, ac, aR, d7, d8 j
	_ = dq
	aS = m.G0
	c = aS - 176
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if s == ad {
		goto v
	}
	ae = ad
w:
	k = ae + -4
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	af = 0
	*I(p.Add(a, u(k))) = af
	if t == af {
		goto x
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	m.T0[aU].(func(*base.Module, i))(m, t)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
x:
	if k != s {
		ae = k
		goto w
	}
v:
	*I(p.Add(a, v(u(l2))+12)) = s
	ag = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ah == ag {
		goto y
	}
	ai = ah + ag
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	aY = aW | aX
	*B(p.Add(a, u(ai))) = b(aY)
z:
	a4 = Fn28892(m, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto e
	}
	g = 7
	switch a4 {
	case 0:
		goto A
	case 1, 2, 3, 4, 5, 9, 10, 11, 12:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto E
	default:
		e = g
	case 14:
		goto F
	}
b:
	m.G0 = c + 176
	return e
a:
	return 0
y:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if aZ != 1 {
		goto G
	}
	a0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(a0)
	a1 = m.G1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+384)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = a3
G:
	goto z
g:
	dR = i(*B(p.Add(a, v(u(c))+168)))
	if dR != 1 {
		e = f
		goto b
	}
	dS = i(*B(p.Add(a, v(u(c))+148)))
	if dS&1 != 0 {
		e = f
		goto b
	}
	X = *I(p.Add(a, v(u(c))+144))
	if X == 0 {
		e = f
		goto b
	}
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 4, 4)))
	m.T0[dU].(func(*base.Module, i))(m, X)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	e = f
	goto b
H:
	dM = i(*B(p.Add(a, v(u(c))+136)))
	if dM != 1 {
		f = l
		goto g
	}
	dN = i(*B(p.Add(a, v(u(c))+116)))
	if dN&1 != 0 {
		f = l
		goto g
	}
	W = *I(p.Add(a, v(u(c))+112))
	if W == 0 {
		f = l
		goto g
	}
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 4, 4)))
	m.T0[dP].(func(*base.Module, i))(m, W)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	f = l
	goto g
c:
	dH = i(*B(p.Add(a, v(u(c))+168)))
	if dH != 1 {
		e = d
		goto b
	}
	dI = i(*B(p.Add(a, v(u(c))+148)))
	if dI&1 != 0 {
		e = d
		goto b
	}
	V = *I(p.Add(a, v(u(c))+144))
	if V == 0 {
		e = d
		goto b
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 4, 4)))
	m.T0[dK].(func(*base.Module, i))(m, V)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	e = d
	goto b
I:
	dC = i(*B(p.Add(a, v(u(c))+136)))
	if dC != 1 {
		d = n
		goto c
	}
	dD = i(*B(p.Add(a, v(u(c))+116)))
	if dD&1 != 0 {
		d = n
		goto c
	}
	U = *I(p.Add(a, v(u(c))+112))
	if U == 0 {
		d = n
		goto c
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 4, 4)))
	m.T0[dF].(func(*base.Module, i))(m, U)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	d = n
	goto c
h:
	d = 7
	goto c
q:
	dx = i(*B(p.Add(a, v(u(c))+136)))
	if dx != 1 {
		d = h
		goto c
	}
	dy = i(*B(p.Add(a, v(u(c))+116)))
	if dy&1 != 0 {
		d = h
		goto c
	}
	T = *I(p.Add(a, v(u(c))+112))
	if T == 0 {
		d = h
		goto c
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 4, 4)))
	m.T0[dA].(func(*base.Module, i))(m, T)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	d = h
	goto c
e:
	dp = i(m.ExcTag)
	d7 = j(m.ExcVals[0])
	m.ExcPending = 0
	if dp == 0 {
		goto J
	}
	m.ExcPending = 1
	goto a
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 32933
	Fn52178(m, 1235, 0, c+80)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto e
	}
	e = g
	goto b
F:
	d6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	S = 0
	ac = 0
K:
	if base.I32_wrap_i64(j(v(d6)>>(uint(ac)%64)))&1 != 0 {
		aM = S
		goto L
	}
	aR = ac + 1
	if aR != 64 {
		S = S + 1
		ac = aR
		goto K
	}
	aM = -1
L:
	dj = *I(p.Add(a, v(u(l0))+24))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 120, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl+aM*112)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = dm
	Fn52178(m, 3903, 0, c+96)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto e
	}
	e = g
	goto b
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 32968
	Fn52178(m, 1235, 0, c+64)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto e
	}
	e = g
	goto b
D:
	ap = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))) = b(ap)
	*B(p.Add(a, v(u(c))+148)) = b(ap)
	A = 0
	*I(p.Add(a, v(u(c))+144)) = A
	*I(p.Add(a, v(u(c))+108)) = A
	*I(p.Add(a, v(u(c))+104)) = A
	bE = Fn28893(m, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto d
	}
	if bE != 0 {
		goto M
	}
	aq = 1
	*B(p.Add(a, v(u(c))+136)) = b(aq)
	*B(p.Add(a, v(u(c))+116)) = b(aq)
	*I(p.Add(a, v(u(c))+112)) = l2
	C = *I(p.Add(a, v(u(l0))+12))
	if C == 0 {
		goto N
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	bI = bG & (bH ^ -1)
	*B(p.Add(a, u(C))) = b(bI)
r:
	n = Fn11014(m, l0, c+112)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto O
	}
	goto I
B:
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))) = b(ak)
	*B(p.Add(a, v(u(c))+148)) = b(ak)
	*I(p.Add(a, v(u(c))+144)) = 0
	bb = Fn17405(m, l0, l1, 0, c+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto i
	}
	if bb == 0 {
		goto P
	}
	f = 7
	goto g
A:
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	w = 0
	Y = 0
Q:
	if base.I32_wrap_i64(j(v(dW)>>(uint(Y)%64)))&1 != 0 {
		aj = w
		goto R
	}
	aN = Y + 1
	if aN != 64 {
		w = w + 1
		Y = aN
		goto Q
	}
	aj = -1
R:
	a6 = *I(p.Add(a, v(u(l0))+24))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 120, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+aj*112)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a9
	Fn52178(m, 3903, 0, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto e
	}
	e = g
	goto b
i:
	by = i(m.ExcTag)
	dY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))))
	if bz != 1 {
		goto j
	}
	bA = i(*B(p.Add(a, v(u(c))+148)))
	if bA&1 != 0 {
		goto j
	}
	z = *I(p.Add(a, v(u(c))+144))
	if z == 0 {
		goto j
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	m.T0[bC].(func(*base.Module, i))(m, z)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
j:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(dY)
		m.ExcPending = 1
	}
	goto e
P:
	al = 1
	*B(p.Add(a, v(u(c))+148)) = b(al)
	bd = i(*B(p.Add(a, v(u(c))+168)))
	if bd != al {
		goto S
	}
	be = *I(p.Add(a, v(u(c))+144))
	an = be
T:
	bi = *I(p.Add(a, v(u(l2))+12))
	bj = *I(p.Add(a, v(u(l2))+8))
	bk = Fn28843(m, l2, (bi-bj)>>2, an)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto i
	}
	if bk == 0 {
		goto U
	}
	f = 8
	goto g
S:
	am = Fn28850(m, c+144)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto i
	}
	bg = 1
	*B(p.Add(a, v(u(c))+168)) = b(bg)
	*I(p.Add(a, v(u(c))+144)) = am
	bh = 0
	*B(p.Add(a, v(u(c))+148)) = b(bh)
	an = am
	goto T
U:
	ao = 1
	*B(p.Add(a, v(u(c))+136)) = b(ao)
	*B(p.Add(a, v(u(c))+116)) = b(ao)
	*I(p.Add(a, v(u(c))+112)) = l2
	x = *I(p.Add(a, v(u(l0))+12))
	if x == 0 {
		goto V
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	bo = bm & (bn ^ -1)
	*B(p.Add(a, u(x))) = b(bo)
s:
	l = Fn11014(m, l0, c+112)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto W
	}
	goto H
V:
	bp = i(*B(p.Add(a, v(u(l0))+16)))
	if bp != 1 {
		goto s
	}
	bq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(bq)
	goto s
W:
	bs = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if bt != 1 {
		goto k
	}
	bu = i(*B(p.Add(a, v(u(c))+116)))
	if bu&1 != 0 {
		goto k
	}
	y = *I(p.Add(a, v(u(c))+112))
	if y == 0 {
		goto k
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	m.T0[bw].(func(*base.Module, i))(m, y)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
k:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
	goto i
d:
	dc = i(m.ExcTag)
	d5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))))
	if dd != 1 {
		goto l
	}
	de = i(*B(p.Add(a, v(u(c))+148)))
	if de&1 != 0 {
		goto l
	}
	R = *I(p.Add(a, v(u(c))+144))
	if R == 0 {
		goto l
	}
	df = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	m.T0[dg].(func(*base.Module, i))(m, R)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
l:
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(d5)
		m.ExcPending = 1
	}
	goto e
M:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 636, 4)))
	m.T0[bU].(func(*base.Module, i, i, i))(m, ar, c+108, c+104)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto d
	}
	as = 0
	o = as
	q = as
X:
	bW = Fn28893(m, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto d
	}
	if u(bW) <= u(q) {
		goto Y
	}
	Fn28896(m, c+112, l1, q)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto d
	}
	bZ = Fn28892(m, c+112)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto f
	}
	if bZ != 0 {
		goto Z
	}
	d0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	E = 0
	Z = 0
aa:
	if base.I32_wrap_i64(j(v(d0)>>(uint(Z)%64)))&1 != 0 {
		at = E
		goto ab
	}
	aO = Z + 1
	if aO != 64 {
		E = E + 1
		Z = aO
		goto aa
	}
	at = -1
ab:
	b1 = *I(p.Add(a, v(u(l0))+24))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 120, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3+at*112)), 56, 4)))
	*I(p.Add(a, v(u(c))+16)) = b4
	Fn52178(m, 3903, 0, c+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto f
	}
	b6 = i(*B(p.Add(a, v(u(c))+136)))
	if b6 != 1 {
		goto h
	}
	b7 = i(*B(p.Add(a, v(u(c))+116)))
	if b7&1 != 0 {
		goto h
	}
	F = *I(p.Add(a, v(u(c))+112))
	if F == 0 {
		goto h
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4)))
	m.T0[b9].(func(*base.Module, i))(m, F)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto h
N:
	bJ = i(*B(p.Add(a, v(u(l0))+16)))
	if bJ != 1 {
		goto r
	}
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(bK)
	goto r
O:
	bM = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if bN != 1 {
		goto m
	}
	bO = i(*B(p.Add(a, v(u(c))+116)))
	if bO&1 != 0 {
		goto m
	}
	D = *I(p.Add(a, v(u(c))+112))
	if D == 0 {
		goto m
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 4, 4)))
	m.T0[bQ].(func(*base.Module, i))(m, D)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
m:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
	goto d
t:
	c7 = i(*B(p.Add(a, v(u(c))+136)))
	if c7 != 1 {
		goto n
	}
	c8 = i(*B(p.Add(a, v(u(c))+116)))
	if c8&1 != 0 {
		goto n
	}
	Q = *I(p.Add(a, v(u(c))+112))
	if Q == 0 {
		goto n
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 4, 4)))
	m.T0[da].(func(*base.Module, i))(m, Q)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
n:
	o = aL + o
	q = q + 1
	goto X
Y:
	cA = *I(p.Add(a, v(u(l2))+12))
	cB = *I(p.Add(a, v(u(l2))+8))
	ay = cA - cB
	if u(ay) < 5 {
		aE = ay
		goto ac
	}
	az = 0
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	aA = *I(p.Add(a, v(u(l0))+228))
	if aA == 15 {
		goto ad
	}
	H = az
ae:
	aB = aA + -14
	if i(base.Ui32(i(57))>>(uint(aB&255)%32))&1 != 0 {
		goto af
	}
	aC = H
ag:
	if u(aB) < 6 {
		goto ah
	}
	aD = H
ai:
	Fn28874(m, l2, aD)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto d
	}
	cE = *I(p.Add(a, v(u(l2))+12))
	cF = *I(p.Add(a, v(u(l2))+8))
	aE = cE - cF
ac:
	aF = aE >> 2
	aG = *I(p.Add(a, v(u(c))+108))
	if u(aF) <= u(aG) {
		goto aj
	}
	d2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	K = 0
	aa = 0
ak:
	if base.I32_wrap_i64(j(v(d2)>>(uint(aa)%64)))&1 != 0 {
		aH = K
		goto al
	}
	aP = aa + 1
	if aP != 64 {
		K = K + 1
		aa = aP
		goto ak
	}
	aH = -1
al:
	cG = *I(p.Add(a, v(u(l0))+24))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 120, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI+aH*112)), 56, 4)))
	*I(p.Add(a, v(u(c))+36)) = aF - aG
	*I(p.Add(a, v(u(c))+32)) = cJ
	Fn52178(m, 3905, 0, c+32)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto d
	}
	goto h
f:
	cu = i(m.ExcTag)
	d1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if cv != 1 {
		goto o
	}
	cw = i(*B(p.Add(a, v(u(c))+116)))
	if cw&1 != 0 {
		goto o
	}
	G = *I(p.Add(a, v(u(c))+112))
	if G == 0 {
		goto o
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4, 4)))
	m.T0[cy].(func(*base.Module, i))(m, G)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
o:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(d1)
		m.ExcPending = 1
	}
	goto d
Z:
	cb = Fn17405(m, l0, c+112, 0, c+144)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto f
	}
	if cb != 0 {
		h = 7
		goto q
	}
	au = 1
	*B(p.Add(a, v(u(c))+148)) = b(au)
	cd = i(*B(p.Add(a, v(u(c))+168)))
	if cd != au {
		goto am
	}
	ce = *I(p.Add(a, v(u(c))+144))
	aw = ce
an:
	ci = *I(p.Add(a, v(u(l2))+12))
	cj = *I(p.Add(a, v(u(l2))+8))
	ck = Fn28843(m, l2, (ci-cj)>>2, aw)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto f
	}
	if ck == 0 {
		goto ao
	}
	h = 8
	goto q
am:
	av = Fn28850(m, c+144)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto f
	}
	cg = 1
	*B(p.Add(a, v(u(c))+168)) = b(cg)
	*I(p.Add(a, v(u(c))+144)) = av
	ch = 0
	*B(p.Add(a, v(u(c))+148)) = b(ch)
	aw = av
	goto an
ao:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if cm != 15 {
		goto ap
	}
	cn = Fn28898(m, c+144)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto f
	}
	aL = cn
	goto t
ap:
	cp = *I(p.Add(a, v(u(l0))+224))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 156, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 108, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, ax)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto f
	}
	aL = cs
	goto t
ad:
	H = cC
	goto ae
af:
	aC = az
	goto ag
ah:
	aD = aC
	goto ai
aj:
	aI = *I(p.Add(a, v(u(c))+104))
	if u(o) <= u(aI) {
		goto aq
	}
	d3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	L = 0
	ab = 0
ar:
	if base.I32_wrap_i64(j(v(d3)>>(uint(ab)%64)))&1 != 0 {
		aJ = L
		goto as
	}
	aQ = ab + 1
	if aQ != 64 {
		L = L + 1
		ab = aQ
		goto ar
	}
	aJ = -1
as:
	cL = *I(p.Add(a, v(u(l0))+24))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 120, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN+aJ*112)), 56, 4)))
	*I(p.Add(a, v(u(c))+52)) = o - aI
	*I(p.Add(a, v(u(c))+48)) = cO
	Fn52178(m, 3906, 0, c+48)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto d
	}
	goto h
aq:
	aK = 1
	*B(p.Add(a, v(u(c))+136)) = b(aK)
	*B(p.Add(a, v(u(c))+116)) = b(aK)
	*I(p.Add(a, v(u(c))+112)) = l2
	N = *I(p.Add(a, v(u(l0))+12))
	if N == 0 {
		goto at
	}
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	cS = cQ & (cR ^ -1)
	*B(p.Add(a, u(N))) = b(cS)
u:
	r = Fn11014(m, l0, c+112)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto au
	}
	c2 = i(*B(p.Add(a, v(u(c))+136)))
	if c2 != 1 {
		d = r
		goto c
	}
	c3 = i(*B(p.Add(a, v(u(c))+116)))
	if c3&1 != 0 {
		d = r
		goto c
	}
	P = *I(p.Add(a, v(u(c))+112))
	if P == 0 {
		d = r
		goto c
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 4, 4)))
	m.T0[c5].(func(*base.Module, i))(m, P)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	d = r
	goto c
at:
	cT = i(*B(p.Add(a, v(u(l0))+16)))
	if cT != 1 {
		goto u
	}
	cU = 0
	*B(p.Add(a, v(u(l0))+17)) = b(cU)
	goto u
au:
	cW = i(m.ExcTag)
	d4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if cX != 1 {
		goto p
	}
	cY = i(*B(p.Add(a, v(u(c))+116)))
	if cY&1 != 0 {
		goto p
	}
	O = *I(p.Add(a, v(u(c))+112))
	if O == 0 {
		goto p
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 4, 4)))
	m.T0[c0].(func(*base.Module, i))(m, O)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
p:
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(d4)
		m.ExcPending = 1
	}
	goto d
J:
	m.G0 = c
	dq = Fn9042(m, i(d7))
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn25232(m, 450073)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto av
	}
	Fn9043(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	e = 7
	goto b
av:
	dt = i(m.ExcTag)
	d8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	du = m.ExcPending
	if du == 0 {
		{
			m.ExcTag = u(dt)
			m.ExcVals[0] = v(d8)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn14576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, e, ax, x, bN, ab, h, bO, bP, L, bQ, l, o, ay, az, n i
	var ac, aA, ad, bR, c, aB, aC, y, N, g, aD, f, bS, bT, bU, O i
	var bV, bW, ae, bX, bY, bZ, b0, aE, aF, aG, b1, b2, af, aH, b3, b4 i
	var b5, b6, b7, b8, b9, ca, cb, aI, aJ, cc, cd, ce, ag, cf, cg, ch i
	var ci, cj, ck, cl, cm, cn, aK, co, cp, cq, aL, cr, aM, cs, ct, cu i
	var cv, cw, cx, cy, cz, cA, cB, aN, aO, ah, ai, cC, aP, cD, cE, aQ i
	var cF, cG, aR, cH, cI, cJ, cK, cL, cM, cN, cO, aS, cP, cQ, cR, aT i
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, w, aU, C, aV, aW i
	var c3, c4, D, aX, c5, aY, P, c6, E, aj, c7, aZ, c8, ak, a0, a1 i
	var c9, da, F, db, k, dc, Q, dd, al, de, a2, df, am, a3, a4, dg i
	var dh, a5, a6, a7, a8, di, a9, R, an, ba, dj, ao, G, bb, bc, dk i
	var dl, dm, bd, dn, do, be, bf, S, ap, aq, bg, ar, dp, H, K, bh i
	var q, dq, dr, bi, bj, ds, dt, du, dv, dw, bk, dx, dy, dz, dA, dB i
	var bl, dC, T, bm, as, dD, bn, dE, U, bo, at, z, dF, bp, bq, V i
	var dG, dH, br, W, bs, bt, dI, X, dJ, dK, bu, bv, bw, A, Y, bx i
	var by, dL, r, dM, dN, bz, bA, dO, dP, dQ, dR, dS, bB, dT, dU, dV i
	var dW, dX, dY, dZ, d0, bC, bD, Z, bE, bF, bG, bH, au i
	var d1, av, s, d2, d3, d4, d5, d6, d7, d8, aw, t, d9, ea, eb, ec j
	var ed, ee, ef, eg j
	var aa, bI, bJ, bK, bL d
	_, _, _ = cP, cS, dY
	bM = m.G0
	e = bM - 144
	m.G0 = e
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if bN < 1 {
		ab = x
		goto x
	}
	if u(ax) < 5 {
		goto a
	}
	ab = x + 4
x:
	h = x + ax
	bO = *I(p.Add(a, v(u(l0))+44))
	if bO == 0 {
		F = ab
		goto l
	}
	bP = m.G1
	L = bP + 384
	bQ = *I(p.Add(a, v(u(l0))+40))
	l = ab
	o = bQ
	ay = 0
y:
	if u(h) <= u(l) {
		goto a
	}
	az = 0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 17, 1))))
	if n != 0 {
		aA = az
		ad = ay
		goto z
	}
	ac = *I(p.Add(a, v(u(o))+4))
	if u(h-l) < u(ac) {
		goto a
	}
	aA = ac & 255
	ad = i(u(ac) >> 8)
z:
	bR = *I(p.Add(a, v(u(o))+8))
	c = *I(p.Add(a, u(o)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	if aB != 1 {
		y = az
		N = l
		goto A
	}
	if h-l < 1 {
		goto a
	}
	aC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(aC)
	y = l
	N = l + aC
A:
	g = ad<<8 | aA
	aD = h - N
	if n == 0 {
		goto B
	}
	if u(aD) < 4 {
		goto a
	}
	f = N + 4
C:
	switch bR {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	case 4:
		goto G
	}
	if n == 0 {
		w = g
		goto d
	}
e:
	Fn10997(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 144
	return au
a:
	au = -1
	goto g
l:
	db = i(*B(p.Add(a, v(u(l0))+32)))
	if db != 1 {
		k = F
		goto H
	}
	if h-F < 8 {
		goto a
	}
	eg = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = eg
	k = F + 8
H:
	dc = *I(p.Add(a, v(u(l0))+172))
	if dc < 1 {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = k - x
I:
	Q = *I(p.Add(a, v(u(l0))+48))
	if Q == 0 {
		goto J
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 1))))
	al = dd << 2 & 4
	de = *I(p.Add(a, v(u(Q))+4))
	if de != 0 {
		goto K
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if a2 != 0 {
		goto L
	}
	a7 = 0
M:
	a8 = a7 + al
	if u(h-k) < u(a8) {
		goto a
	}
	R = a8
N:
	if R == 0 {
		goto O
	}
	base.MemoryFill(m, k, i(0), R)
O:
	an = k + al
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if ba == 0 {
		goto P
	}
	dj = *I(p.Add(a, v(u(l2))+4))
	ao = dj
	G = 0
	bb = ba << 2
Q:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 1688, 1))))
	if dk != 1 {
		be = G
		goto R
	}
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 1690, 1))))
	if dl != 1 {
		goto S
	}
	dm = base.I32_div_s(G, i(8))
	bd = an + dm
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 1))))
	do = i(j(dn) | j(i(1)<<(uint(G&7)%32)))
	*B(p.Add(a, u(bd))) = b(do)
S:
	be = G + 1
R:
	bf = bb + -4
	if bf != 0 {
		ao = ao + 4
		G = be
		bb = bf
		goto Q
	}
P:
	S = k + R
	ap = *I(p.Add(a, v(u(l0))+48))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	bg = aq << 4
	ar = *I(p.Add(a, u(ap)))
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 1))))
	if dp == 0 {
		goto T
	}
	if aq == 0 {
		as = S
		goto U
	}
	H = ar
	K = S
	bh = bg
V:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(dq)), 1690, 1))))
	if dr != 0 {
		T = K
		goto m
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+12)), 0, 1))))
	if bi == 0 {
		goto h
	}
	bj = *I(p.Add(a, v(u(q))+12))
	if bj == 0 {
		goto W
	}
	ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	if ds&dt != 0 {
		goto n
	}
h:
	dz = *I(p.Add(a, v(u(q))+4))
	dA = *I(p.Add(a, u(q)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 280, 4)))
	bl = m.T0[dB].(func(*base.Module, i, i, i, i) i)(m, q, K, dz, h-K)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	if u(h) <= u(bl) {
		goto a
	}
	T = bl
m:
	bm = bh + -16
	if bm != 0 {
		H = H + 16
		K = T
		bh = bm
		goto V
	}
	as = T
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = as - k + -4
	Z = as
o:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bF = Z - k
	if u(bF) < u(bE) {
		goto X
	}
	bG = bF
Y:
	*I(p.Add(a, u(l3))) = bG
	bH = Z
Z:
	au = bH - x
	goto g
aa:
	F = ak
	goto l
B:
	if u(aD) < u(g) {
		goto a
	}
	f = N
	goto C
i:
	aV = 0
	if aB == aV {
		D = l
		aX = aV
		goto ab
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	c3 = i(*B(p.Add(a, v(u(o))+16)))
	if c3 != 1 {
		goto p
	}
	if aW != 0 {
		goto p
	}
	c4 = 255
	*B(p.Add(a, u(l))) = b(c4)
p:
	D = l + 1
	aX = base.B2i32(aW == 0)
ab:
	c5 = i(*B(p.Add(a, v(u(o))+17)))
	if c5 != 1 {
		P = D
		goto q
	}
	if aX != 0 {
		P = D
		goto q
	}
	aY = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = C + aY
	P = D + aY
q:
	c6 = i(*B(p.Add(a, v(u(o))+16)))
	if c6 != 1 {
		goto ac
	}
	E = P
	aj = C
ad:
	if aj == 0 {
		ak = E
		goto r
	}
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	aZ = -1
	c8 = c7 ^ aZ
	*B(p.Add(a, u(E))) = b(c8)
	E = E + 1
	aj = aj + aZ
	goto ad
d:
	aU = -1
	if w == aU {
		au = aU
		goto g
	}
	C = w
	goto i
c:
	w = g
	goto d
f:
	base.MemoryFill(m, f, i(0), g)
	goto c
E:
	cU = *I(p.Add(a, u(c)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 128, 4)))
	aa = m.T0[cV].(func(*base.Module, i) d)(m, c)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 8964, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 72, 4)))
	if cZ == 3 {
		goto a
	}
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if c0 != 1 {
		goto ae
	}
	c1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(c1)
	if n != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	goto c
G:
	aQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4))) = aQ
	*I(p.Add(a, v(u(e))+104)) = e + 108
	*I(p.Add(a, v(u(e))+96)) = 9
	*B(p.Add(a, v(u(e))+100)) = b(aQ)
	*J(p.Add(a, v(u(e))+88)) = 1
	cF = *I(p.Add(a, u(c)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 152, 4)))
	aR = m.T0[cG].(func(*base.Module, i, i) i)(m, c, e+88)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 8964, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 72, 4)))
	if cK == 3 {
		w = -1
		goto d
	}
	cL = i(*B(p.Add(a, v(u(c))+105)))
	if cL != 1 {
		goto s
	}
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if cM != 1 {
		goto s
	}
	cN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(cN)
	if n != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	goto c
F:
	cq = i(*B(p.Add(a, v(u(c))+98)))
	aL = (cq + -7) & 255
	if 11 < u(aL) {
		aM = 132
		goto af
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aL<<2)), 9957324, 4)))
	aM = cr
af:
	cs = *I(p.Add(a, u(c)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs+aM)), 0, 4)))
	d1 = m.T0[ct].(func(*base.Module, i) j)(m, c)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 8964, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 72, 4)))
	if cx == 3 {
		goto a
	}
	cy = i(*B(p.Add(a, v(u(c))+105)))
	if cy != 1 {
		goto t
	}
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	if cz != 1 {
		goto t
	}
	cA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(cA)
	if n != 0 {
		goto e
	}
	if g != 0 {
		goto f
	}
	goto c
D:
	bS = i(*B(p.Add(a, v(u(c))+98)))
	if bS != 245 {
		goto ag
	}
	bT = Fn14585(m, c, f, y, h-f, e+8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	w = bT
	goto d
ag:
	O = *I(p.Add(a, v(u(c))+44))
	bV = *I(p.Add(a, u(c)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 144, 4)))
	ae = m.T0[bW].(func(*base.Module, i, i) i)(m, c, l0+56)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 8964, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 72, 4)))
	if b0 == 3 {
		goto a
	}
	if ae != 0 {
		goto ah
	}
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aE)
	if n != 0 {
		C = aE
		goto i
	}
	if g == 0 {
		goto c
	}
	goto f
b:
	return 0
ah:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if n == 0 {
		goto ai
	}
	b1 = *I(p.Add(a, v(u(c))+80))
	b2 = i(*B(p.Add(a, v(u(c))+98)))
	if b2 == 5 {
		goto aj
	}
	af = b1
ak:
	aH = (h - f) & -2
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 16, 4)))
	b5 = *I(p.Add(a, u(c)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 84, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	if b7 != 0 {
		aI = af
		goto al
	}
	b9 = *I(p.Add(a, v(u(c))+44))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 88, 4)))
	cb = base.I32_div_u_s(af, ca)
	aI = cb
al:
	aJ = m.T0[b4].(func(*base.Module, i, i, i, i, i, i, i) i)(m, O, f, aH, aI, aF, aG, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	if aJ == aH {
		goto a
	}
	w = aJ
	goto d
ai:
	cd = *I(p.Add(a, v(u(c))+80))
	ce = i(*B(p.Add(a, v(u(c))+98)))
	if ce == 5 {
		goto am
	}
	ag = cd
an:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 16, 4)))
	ch = *I(p.Add(a, u(c)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 84, 4)))
	cj = m.T0[ci].(func(*base.Module, i) i)(m, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if cj != 0 {
		aK = ag
		goto ao
	}
	cl = *I(p.Add(a, v(u(c))+44))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 88, 4)))
	cn = base.I32_div_u_s(ag, cm)
	aK = cn
ao:
	co = m.T0[cg].(func(*base.Module, i, i, i, i, i, i, i) i)(m, O, f, g, aK, aF, aG, 128)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	w = co
	goto d
aj:
	af = 22
	goto ak
am:
	ag = 22
	goto an
t:
	if n != 0 {
		goto e
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = d1
	if g == 0 {
		goto c
	}
	aN = 8
	if u(g) < u(aN) {
		goto ap
	}
	aO = aN
aq:
	ah = 0
	ai = e + 16 | 7
ar:
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+ah)), 0, 1))) = b(cC)
	aP = ah + 1
	if aO != aP {
		ah = aP
		ai = ai + -1
		goto ar
	}
	if cB&1 != 0 {
		goto c
	}
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	cE = cD ^ 128
	*B(p.Add(a, u(f))) = b(cE)
	goto c
ap:
	aO = g
	goto aq
s:
	if n != 0 {
		goto e
	}
	if 64 < u(g) {
		goto as
	}
	cO = *I(p.Add(a, v(u(c))+80))
	aS = i(*B(p.Add(a, v(u(c))+104)))
	cP = Fn28814(m, 30, aR, e+16, cO-base.B2i32(aS != 0), aS)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, f, e+16, g)
	goto c
as:
	cR = *I(p.Add(a, v(u(c))+80))
	aT = i(*B(p.Add(a, v(u(c))+104)))
	cS = Fn28814(m, 30, aR, f, cR-base.B2i32(aT != 0), aT)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	goto c
ae:
	if n != 0 {
		goto e
	}
	if 7 < u(g) {
		goto at
	}
	bI = d(0)
	if base.F64_eq(aa, bI) != 0 {
		goto au
	}
	bJ = aa
av:
	av = base.I64_reinterpret_f64(bJ)
	s = av>>63 ^ av
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(s)
	d2 = j(v(s) >> 8)
	*B(p.Add(a, v(u(e))+22)) = b(d2)
	d3 = j(v(s) >> 48)
	*B(p.Add(a, v(u(e))+17)) = b(d3)
	d4 = j(v(s) >> 16)
	*B(p.Add(a, v(u(e))+21)) = b(d4)
	d5 = j(v(s) >> 40)
	*B(p.Add(a, v(u(e))+18)) = b(d5)
	d6 = j(v(s) >> 24)
	*B(p.Add(a, v(u(e))+20)) = b(d6)
	d7 = j(v(s) >> 32)
	*B(p.Add(a, v(u(e))+19)) = b(d7)
	d8 = j(v(s|(av^-1)&j(-9223372036854775807-1)) >> 56)
	*B(p.Add(a, v(u(e))+16)) = b(d8)
	if g == 0 {
		goto aw
	}
	base.MemoryCopy(m, f, e+16, g)
aw:
	C = g
	goto i
at:
	bK = d(0)
	if base.F64_eq(aa, bK) != 0 {
		goto ax
	}
	bL = aa
ay:
	aw = base.I64_reinterpret_f64(bL)
	t = aw>>63 ^ aw
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 7, 1))) = b(t)
	d9 = j(v(t) >> 8)
	*B(p.Add(a, v(u(f))+6)) = b(d9)
	ea = j(v(t) >> 48)
	*B(p.Add(a, v(u(f))+1)) = b(ea)
	eb = j(v(t) >> 16)
	*B(p.Add(a, v(u(f))+5)) = b(eb)
	ec = j(v(t) >> 40)
	*B(p.Add(a, v(u(f))+2)) = b(ec)
	ed = j(v(t) >> 24)
	*B(p.Add(a, v(u(f))+4)) = b(ed)
	ee = j(v(t) >> 32)
	*B(p.Add(a, v(u(f))+3)) = b(ee)
	ef = j(v(t|(aw^-1)&j(-9223372036854775807-1)) >> 56)
	*B(p.Add(a, u(f))) = b(ef)
	goto c
au:
	bJ = bI
	goto av
ax:
	bL = bK
	goto ay
r:
	a0 = 20
	a1 = o + a0
	c9 = *I(p.Add(a, v(u(l0))+40))
	da = *I(p.Add(a, v(u(l0))+44))
	if a1 != c9+da*a0 {
		l = ak
		o = a1
		ay = ad
		goto y
	}
	goto aa
ac:
	ak = P + C
	goto r
T:
	if aq == 0 {
		Z = S
		goto o
	}
	A = ar
	Y = S
az:
	bx = h - Y
	by = A + 8
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	if u(bx) < u(dL) {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(dM)), 1690, 1))))
	if dN != 0 {
		goto u
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+12)), 0, 1))))
	if bz == 0 {
		goto j
	}
	bA = *I(p.Add(a, v(u(r))+12))
	if bA == 0 {
		goto aA
	}
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
	dP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 1))))
	if dO&dP != 0 {
		goto v
	}
j:
	dV = *I(p.Add(a, v(u(r))+4))
	dW = *I(p.Add(a, u(r)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 280, 4)))
	dY = m.T0[dX].(func(*base.Module, i, i, i, i) i)(m, r, Y, dV, bx)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
u:
	d0 = *I(p.Add(a, u(by)))
	bC = Y + d0
	bD = A + 16
	if bD != ar+bg {
		A = bD
		Y = bC
		goto az
	}
	Z = bC
	goto o
J:
	dD = *I(p.Add(a, v(u(l0))+8))
	if u(h-k) < u(dD) {
		goto a
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if bn == 0 {
		bw = k
		goto aB
	}
	dE = *I(p.Add(a, v(u(l2))+4))
	U = k
	bo = bn << 2
	at = dE
aC:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1688, 1))))
	if dF != 1 {
		W = U
		goto w
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1690, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))) = b(bp)
	bq = 1
	V = U + bq
	dG = i(*B(p.Add(a, v(u(z))+1688)))
	if bp&dG&bq == 0 {
		W = V
		goto w
	}
	dH = *I(p.Add(a, v(u(z))+4))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 280, 4)))
	if br == 0 {
		X = V
		goto k
	}
	base.MemoryFill(m, V, i(0), br)
	X = V
k:
	dJ = *I(p.Add(a, v(u(z))+4))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 280, 4)))
	bu = X + dK
	bv = bo + -4
	if bv != 0 {
		U = bu
		bo = bv
		at = at + 4
		goto aC
	}
	bw = bu
aB:
	bH = bw
	goto Z
K:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	a9 = di + al
	if u(h-k) < u(a9) {
		goto a
	}
	R = a9
	goto N
L:
	df = *I(p.Add(a, v(u(l2))+4))
	am = df
	a3 = a2 << 2
	a4 = 0
aD:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(dg)), 1688, 1))))
	a5 = a4 + dh
	a6 = a3 + -4
	if a6 != 0 {
		am = am + 4
		a3 = a6
		a4 = a5
		goto aD
	}
	a7 = i(u(a5+7) >> 3)
	goto M
n:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(H+4)), 0, 4)))
	bk = an + dw
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	dy = dx | bi
	*B(p.Add(a, u(bk))) = b(dy)
	T = K
	goto m
W:
	du = i(*B(p.Add(a, v(u(q))+16)))
	if du != 1 {
		goto h
	}
	dv = i(*B(p.Add(a, v(u(q))+17)))
	if dv != 1 {
		goto h
	}
	goto n
w:
	bs = *I(p.Add(a, v(u(z))+4))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 280, 4)))
	if bt == 0 {
		X = W
		goto k
	}
	dI = *I(p.Add(a, v(u(bs))+36))
	base.MemoryCopy(m, W, dI, bt)
	X = W
	goto k
v:
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(A+4)), 0, 4)))
	bB = an + dS
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))))
	dU = dT | bz
	*B(p.Add(a, u(bB))) = b(dU)
	goto u
aA:
	dQ = i(*B(p.Add(a, v(u(r))+16)))
	if dQ != 1 {
		goto j
	}
	dR = i(*B(p.Add(a, v(u(r))+17)))
	if dR != 1 {
		goto j
	}
	goto v
X:
	bG = bE
	goto Y
}
func Fn16651(m *base.Module, l0 int32) int32 {
	a := m.M
	var bh, c, y, z, ai, bi, bj, aj, ak, bk, bl, A, bm, bn, bo, bp i
	var bq, r, al, am, br, bs, C, bt, an, ao, ap, bu, aq, bv, bw, bx i
	var by, D, bz, bA, bB, bC, s, ar, as, bD, bE, bF, E, bG, F, bH i
	var bI, bJ, bK, bL, t, bM, bN, bO, bP, bQ, bR, g, at, bS, bT, bU i
	var bV, au, G, n, bW, bX, bY, av, bZ, b0, aw, b1, e, ax, b2, b3 i
	var b4, b5, b6, b7, b8, b9, ca, ay, cb, cc, cd, ce, cf, cg, ch, ci i
	var H, h, cj, K, ck, cl, cm, cn, co, cp, cq, cr, q, az, cs, ct i
	var cu, cv, cw, cx, L, cy, cz, aA, cA, cB, cC, cD, cE, cF, N, cG i
	var aB, cH, cI, cJ, aC, aD, O, P, cK, cL, cM, aE, cN, cO, cP, Q i
	var cQ, cR, cS, R, cT, cU, cV, aF, T, cW, cX, aG, cY, aH, cZ, c0 i
	var c1, V, c2, aI, c3, c4, c5, aJ, aK, W, X, c6, c7, c8, aL, c9 i
	var da, db, Y, dc, dd, de, Z, df, dg, aM, dh, di, dj, dk, dl, dm i
	var dn, do, aN, aO, dp, dq, dr, ds, f, l, aP, aa, aQ, dt, aR, aS i
	var du, ab, dv, aT, dw, dx, ac, w, dy, dz, dA, dB, aU, dC, dD, aV i
	var dE, dF, dG, dH, dI, aW, aX, ad, ae, dJ, dK, dL, aY, dM, dN, dO i
	var aZ, dP, dQ, af, dR, a0, dS, a1, ag, a2, dT, dU, dV, dW, ah, dX i
	var dY, dZ, d0, d1, a3, a4, a5, d2, d3, d4, d5, d6, d7, d8, o, d9 i
	var a6, a7, a8, ea, d, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el i
	var em, en, eo, ep, eq, er, es, x, et, eu, ev, ew, ex, a9, ey, ez i
	var eA, eB, eC, eD, eE, eF, ba, eG, eH, eI, eJ, eK, eL, eM, eN, bb i
	var eO, eP, eQ, bc i
	var eR, bd, be, eS, bf, eT, bg, eU, eV, eW, eX j
	_, _, _, _, _, _, _, _, _ = bp, bI, bP, dm, eg, ej, em, ep, er
	bh = m.G0
	c = bh - 64
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	bc = y + i(k[0])
	z = y + 6936
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 6936, 4)))
	if ai == 0 {
		goto n
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if bi == 0 {
		goto n
	}
	Fn20658(m, c+48, z, 1, 0, 128)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	ak = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = ak
	*J(p.Add(a, v(u(c))+32)) = 0
	if aj == ak {
		goto j
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if bk == 0 {
		goto j
	}
	Fn20658(m, c+32, z, 1, 376475, 128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto k
	}
	A = l0 + 24
	bm = i(*B(p.Add(a, v(u(c))+32)))
	if bm&1 == 0 {
		r = A
		goto o
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	eR = j(*U(p.Add(a, base.MemoryEA(m, v(u(bo)), 372, 4))))
	bp = Fn20667(m, c+32, 1499119, eR)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto h
	}
	r = A
o:
	al = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = al
	*J(p.Add(a, v(u(c))+16)) = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	if am == al {
		goto p
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if br == 0 {
		goto p
	}
	Fn20658(m, c+16, z, 0, 123816, 128)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto h
	}
p:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 560, 4)))
	if bt == 3 {
		goto z
	}
	an = *I(p.Add(a, v(u(C))+556))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 24, 8)))
	ao = base.I32_wrap_i64(bd)
	if ao == 0 {
		goto q
	}
	ap = base.I32_wrap_i64(j(v(bd)>>30)) & -4
	if ap == 0 {
		goto q
	}
	bu = *I(p.Add(a, u(an)))
	base.MemoryCopy(m, bu, ao, ap)
q:
	*I(p.Add(a, v(u(C))+560)) = 3
z:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 4)))
	bx = m.T0[bw].(func(*base.Module, i) i)(m, aq)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	if bx != 0 {
		x = 1
		goto l
	}
	D = *I(p.Add(a, v(u(l0))+8))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1706, 1))))
	if bz != 0 {
		goto A
	}
	bA = *I(p.Add(a, v(u(l0))+4))
	bB = Fn27316(m, bA, D)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	if bB != 0 {
		x = 1
		goto l
	}
	s = *I(p.Add(a, v(u(l0))+8))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 304, 4)))
	if as == 0 {
		goto B
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
	bE = *I(p.Add(a, v(u(ar))+128))
	base.MemoryCopy(m, bD, bE, as)
B:
	bF = *I(p.Add(a, u(s)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 356, 4)))
	if E == 0 {
		goto m
	}
	if E == 0 {
		goto m
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 236, 4)))
	base.MemoryFill(m, bG, i(255), E)
m:
	bR = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 4, 4)))
	at = 0
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 468, 4)))
	bU = m.T0[bT].(func(*base.Module, i, i, i) i)(m, g, at, at)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	if bU == 0 {
		goto C
	}
	au = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = au
	*B(p.Add(a, v(u(g))+177)) = b(au)
	x = 1
l:
	et = i(*B(p.Add(a, v(u(c))+16)))
	if et&1 == 0 {
		goto D
	}
	eu = *I(p.Add(a, v(u(c))+20))
	ev = *I(p.Add(a, v(u(c))+24))
	ew = i(*B(p.Add(a, v(u(c))+18)))
	ex = i(*B(p.Add(a, v(u(c))+17)))
	if ex != 0 {
		goto E
	}
	a9 = 2
F:
	ey = i(*S(p.Add(a, base.MemoryEA(m, v(u(a9)), 10214465, 1))))
	Fn20663(m, eu, ev, ew, ey)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto G
	}
D:
	eB = i(*B(p.Add(a, v(u(c))+32)))
	if eB&1 == 0 {
		goto H
	}
	eC = *I(p.Add(a, v(u(c))+36))
	eD = *I(p.Add(a, v(u(c))+40))
	eE = i(*B(p.Add(a, v(u(c))+34)))
	eF = i(*B(p.Add(a, v(u(c))+33)))
	if eF != 0 {
		goto I
	}
	ba = 2
J:
	eG = i(*S(p.Add(a, base.MemoryEA(m, v(u(ba)), 10214465, 1))))
	Fn20663(m, eC, eD, eE, eG)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto K
	}
H:
	eJ = i(*B(p.Add(a, v(u(c))+48)))
	if eJ&1 == 0 {
		goto L
	}
	eK = *I(p.Add(a, v(u(c))+52))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	eM = i(*B(p.Add(a, v(u(c))+50)))
	eN = i(*B(p.Add(a, v(u(c))+49)))
	if eN != 0 {
		goto M
	}
	bb = 2
N:
	eO = i(*S(p.Add(a, base.MemoryEA(m, v(u(bb)), 10214465, 1))))
	Fn20663(m, eK, eL, eM, eO)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto O
	}
L:
	m.G0 = c + 64
	return x
P:
	er = Fn16653(m, c+8)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto d
	}
	x = d
	goto l
k:
	eo = i(m.ExcTag)
	eX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ep = Fn10058(m, c+48)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto d
	}
	{
		m.ExcTag = u(eo)
		m.ExcVals[0] = v(eX)
		m.ExcPending = 1
	}
d:
	return 0
h:
	el = i(m.ExcTag)
	eW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	em = Fn10058(m, c+32)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto k
	}
	{
		m.ExcTag = u(el)
		m.ExcVals[0] = v(eW)
		m.ExcPending = 1
	}
	goto k
j:
	r = l0 + 24
	goto o
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	goto j
c:
	ei = i(m.ExcTag)
	eV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ej = Fn10058(m, c+16)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto h
	}
	{
		m.ExcTag = u(ei)
		m.ExcVals[0] = v(eV)
		m.ExcPending = 1
	}
	goto h
A:
	F = *I(p.Add(a, v(u(D))+4))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 288, 4)))
	if bH == 0 {
		t = F
		goto Q
	}
	bI = Fn13846(m, F)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	bK = *I(p.Add(a, v(u(l0))+8))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	t = bL
Q:
	Fn14698(m, t)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 572, 4)))
	bP = m.T0[bO].(func(*base.Module, i) i)(m, t)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	goto m
C:
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 260, 4))) = G
	*B(p.Add(a, v(u(g))+177)) = b(G)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 4))) = 1
	*B(p.Add(a, v(u(c))+8)) = b(G)
	*I(p.Add(a, v(u(c))+12)) = l0
	n = *I(p.Add(a, v(u(l0))+12))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 32, 4)))
	m.T0[bX].(func(*base.Module, i))(m, n)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto i
	}
g:
	av = *I(p.Add(a, v(u(l0))+12))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 12, 4)))
	aw = m.T0[b0].(func(*base.Module, i) i)(m, av)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	e = 1
	if 0 < aw {
		d = e
		goto b
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8964, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 72, 4)))
	if b3 == 3 {
		d = e
		goto b
	}
	if aw < 0 {
		goto R
	}
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ax, i(6288), 4)))))
	if b4 == 0 {
		goto S
	}
	b5 = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d = e
b:
	eb = *I(p.Add(a, u(n)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 36, 4)))
	m.T0[ec].(func(*base.Module, i))(m, n)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto T
	}
	goto P
i:
	ef = i(m.ExcTag)
	eU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eg = Fn16653(m, c+8)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto c
	}
	{
		m.ExcTag = u(ef)
		m.ExcVals[0] = v(eU)
		m.ExcPending = 1
	}
	goto c
U:
	d = e
	goto b
e:
	d9 = *I(p.Add(a, v(u(f))+560))
	if d9 == l {
		goto V
	}
	a6 = *I(p.Add(a, v(u(f))+556))
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(a6+l<<3)), 0, 8)))
	a7 = base.I32_wrap_i64(bg)
	if a7 == 0 {
		goto r
	}
	a8 = base.I32_wrap_i64(j(v(bg)>>30)) & -4
	if a8 == 0 {
		goto r
	}
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	base.MemoryCopy(m, ea, a7, a8)
r:
	*I(p.Add(a, v(u(f))+560)) = l
V:
	if o != 0 {
		goto g
	}
	goto U
W:
	if dY == 0 {
		o = a0
		goto e
	}
	d8 = 1
	*B(p.Add(a, v(u(c))+8)) = b(d8)
	o = 0
	goto e
a:
	d3 = i(m.ExcTag)
	eT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 36, 4)))
	m.T0[d5].(func(*base.Module, i))(m, n)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto X
	}
	{
		m.ExcTag = u(d3)
		m.ExcVals[0] = v(eT)
		m.ExcPending = 1
	}
	goto i
s:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 560, 4)))
	aP = *I(p.Add(a, v(u(f))+556))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aQ = aP + aa<<3
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if dt == 0 {
		goto t
	}
	if l == aa {
		goto t
	}
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	aR = base.I32_wrap_i64(be)
	if aR == 0 {
		goto u
	}
	aS = base.I32_wrap_i64(j(v(be)>>30)) & -4
	if aS == 0 {
		goto u
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	base.MemoryCopy(m, du, aR, aS)
u:
	*I(p.Add(a, v(u(f))+560)) = aa
t:
	ab = *I(p.Add(a, v(u(l0))+8))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 184, 4)))
	if dv != 0 {
		goto Y
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 228, 4)))
	if aT == 0 {
		goto Z
	}
	dw = *I(p.Add(a, v(u(ab))+160))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 52, 4)))
	ac = aT
	w = dx + 21
aa:
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if dy == 0 {
		goto ab
	}
	dz = *I(p.Add(a, v(u(l0))+8))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 56, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(w+-17)), 0, 4)))
	aU = -1
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 36, 4)))
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(dC+aU)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(dA+dB+aU)), 0, 1))) = b(dD)
ab:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if aV != 0 {
		ac = aV
		w = w + 24
		goto aa
	}
Z:
	dE = *I(p.Add(a, v(u(l0))+20))
	dF = *I(p.Add(a, v(u(l0))+4))
	dG = Fn25240(m, dE, dF, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto f
	}
	if dG != 0 {
		o = 0
		goto e
	}
Y:
	dI = *I(p.Add(a, u(r)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 264, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if aX == 0 {
		goto ac
	}
	ad = aW
	ae = aX
ad:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 740, 4)))
	m.T0[dK].(func(*base.Module, i))(m, ae)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto f
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if aY != 0 {
		ad = ad + 4
		ae = aY
		goto ad
	}
ac:
	dM = *I(p.Add(a, v(u(l0))+4))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 8964, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 72, 4)))
	if dO == 3 {
		o = 0
		goto e
	}
	aZ = *I(p.Add(a, v(u(l0))+8))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 56, 4)))
	af = Fn14820(m, dP, dQ)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto f
	}
	a0 = 1
	if af == 0 {
		o = a0
		goto e
	}
	if af != 121 {
		goto v
	}
	dS = *I(p.Add(a, v(u(l0))+8))
	a1 = dS + 228
ae:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if ag == 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 168, 4)))
	dV = m.T0[dU].(func(*base.Module, i) i)(m, a2)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto f
	}
	if dV != 7 {
		a1 = ag
		goto ae
	}
	ah = 0
	Fn52178(m, 3912, ah, ah)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto f
	}
	o = ah
	goto e
R:
	dk = *I(p.Add(a, v(u(l0))+8))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 4, 4)))
	dm = Fn14703(m, dl)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *I(p.Add(a, v(u(l0))+8))
	aN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(do)), 1707, 1))) = b(aN)
	*B(p.Add(a, v(u(c))+8)) = b(aN)
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 8, 4)))
	dr = m.T0[dq].(func(*base.Module, i) i)(m, aO)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	d = dr
	goto b
S:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b8 = *I(p.Add(a, v(u(l0))+4))
	b9 = Fn25240(m, b7, b8, 8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		d = e
		goto b
	}
	ay = *I(p.Add(a, v(u(l0))+8))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 184, 4)))
	if cb == 0 {
		goto af
	}
	cc = *I(p.Add(a, v(u(l0))+20))
	cd = *I(p.Add(a, v(u(l0))+4))
	ce = Fn25240(m, cc, cd, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		d = e
		goto b
	}
	cg = *I(p.Add(a, v(u(l0))+8))
	ch = Fn25290(m, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto s
	}
ag:
	N = *I(p.Add(a, v(u(l0))+8))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 304, 4)))
	if aB == 0 {
		goto ah
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 56, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 60, 4)))
	base.MemoryCopy(m, cH, cI, aB)
ah:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 264, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if aD == 0 {
		goto ai
	}
	O = aC
	P = aD
aj:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 744, 4)))
	m.T0[cL].(func(*base.Module, i))(m, P)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if aE != 0 {
		O = O + 4
		P = aE
		goto aj
	}
ai:
	cN = *I(p.Add(a, v(u(l0))+4))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 8964, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 72, 4)))
	if cP == 3 {
		d = e
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+8))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 60, 4)))
	cS = *I(p.Add(a, v(u(Q))+56))
	R = Fn14821(m, cQ, cR, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
	if R == 169 {
		goto g
	}
	cU = Fn16652(m, l0, R, 0)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU == 0 {
		goto ak
	}
	aF = 1
	*B(p.Add(a, v(u(c))+8)) = b(aF)
	d = aF
	goto b
af:
	H = ay + 228
w:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if h == 0 {
		goto al
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 72, 4)))
	m.T0[cm].(func(*base.Module, i, i))(m, K, ck)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *I(p.Add(a, v(u(l0))+4))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 8964, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 72, 4)))
	if cq == 3 {
		d = e
		goto b
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 105, 1))))
	if cr != 1 {
		H = h
		goto w
	}
	q = *I(p.Add(a, v(u(h))+32))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if az == 0 {
		goto am
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	L = base.B2i32(cs&ct != 0)
x:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4)))
	cz = L & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cy+-1)), 0, 1))) = b(cz)
	H = h
	goto w
al:
	aA = *I(p.Add(a, v(u(l0))+8))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 60, 4)))
	cC = *I(p.Add(a, v(u(l0))+20))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 16, 4)))
	cE = Fn14719(m, cA, cB, cD, -1, 0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto s
	}
	goto ag
am:
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if cu == 1 {
		cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 17, 1))))
		L = cv
		goto x
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(cw)), 1690, 1))))
	L = cx
	goto x
ak:
	T = *I(p.Add(a, v(u(l0))+8))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 60, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 184, 4)))
	cY = *I(p.Add(a, v(u(l0))+20))
	if aG != 0 {
		goto an
	}
	aH = cY + 16
ao:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	c0 = Fn14719(m, cW, cX, cZ, -1, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 0 {
		d = e
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+8))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 304, 4)))
	if aI == 0 {
		goto ap
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 56, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 60, 4)))
	base.MemoryCopy(m, c3, c4, aI)
ap:
	c5 = *I(p.Add(a, v(u(l0))+24))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 264, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if aK == 0 {
		goto aq
	}
	W = aJ
	X = aK
ar:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 744, 4)))
	m.T0[c7].(func(*base.Module, i))(m, X)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if aL != 0 {
		W = W + 4
		X = aL
		goto ar
	}
aq:
	c9 = *I(p.Add(a, v(u(l0))+4))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 8964, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 72, 4)))
	if db == 3 {
		d = e
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+8))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 60, 4)))
	de = *I(p.Add(a, v(u(Y))+56))
	Z = Fn14821(m, dc, dd, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if Z == 0 {
		goto g
	}
	if Z == 169 {
		goto g
	}
	dg = *I(p.Add(a, v(u(l0))+8))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 4, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 48, 4)))
	m.T0[di].(func(*base.Module, i, i, i))(m, aM, Z, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	d = e
	goto b
an:
	aH = aG + 4
	goto ao
f:
	d0 = i(m.ExcTag)
	eS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 560, 4)))
	if d1 == l {
		goto as
	}
	a3 = *I(p.Add(a, v(u(f))+556))
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(a3+l<<3)), 0, 8)))
	a4 = base.I32_wrap_i64(bf)
	if a4 == 0 {
		goto y
	}
	a5 = base.I32_wrap_i64(j(v(bf)>>30)) & -4
	if a5 == 0 {
		goto y
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	base.MemoryCopy(m, d2, a4, a5)
y:
	*I(p.Add(a, v(u(f))+560)) = l
as:
	{
		m.ExcTag = u(d0)
		m.ExcVals[0] = v(eS)
		m.ExcPending = 1
	}
	goto a
v:
	dY = Fn16652(m, l0, af, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto f
	}
	goto W
X:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a9 = 3
	goto F
K:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ba = 3
	goto J
O:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bb = 3
	goto N
}
func Fn17373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bd, cD, c, cE, cF, be, cG, bf, bg, cH, cI, cJ, cK, cL, cM, cN i
	var cO, cP, cQ, cR, d, cS, cT, s, ab, cU, ac, cV, ad, D, E, ae i
	var af, f, cW, ag, cX, bh, cY, ah, cZ, bi, c0, F, c1, G, bj, bk i
	var bl, ai, bm, c2, aj, c3, bn, c4, ak, c5, bo, c6, H, c7, K, bp i
	var bq, br, al, bs, aD, aE, aF, bt, L, c8, am, c9, bu, da, an, db i
	var bv, dc, N, dd, O, bw, bx, by, h, t, de, aG, aH, ao, aI, df i
	var aJ, aK, aL, bz, P, dg, ap, dh, bA, di, aq, dj, bB, dk, Q, dl i
	var R, bC, bD, bE, k, w, dm, aM, aN, bF, aO, bG, aP, aQ, dn, l i
	var do, aR, bH, x, dp, bI, ar, dq, dr, aS, T, bJ, as, bK, ds, dt i
	var bL, aT, bM, bN, du, bO, dv, bP, dw, bQ, dx, U, dy, dz, at, dA i
	var dB, dC, au, dD, dE, dF, dG, aU, dH, dI, dJ, dK, dL, dM, dN, dO i
	var dP, aV, dQ, dR, dS, n, dT, dU, dV, dW, bR, bS, dX, av, aW, dY i
	var bT, dZ, d0, aX, bU, bV, bW, bX, d1, d2, e, d3, g, aY, V, d4 i
	var d5, aw, d6, bY, d7, bZ, b0, b1, d8, d9, b2, ea, aZ, eb, ec, ax i
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, a0, ep, eq, er i
	var es, et, eu, ev, ew, ex, ay, ey, b3, b4, b5, b6, b7, b8, a1, a2 i
	var az, a3, b9, ez, ca, cb, eA, cc, eB, a4, a5, eC, eD, a6, eE, eF i
	var eG, cd, ce, aA, eH, cf, eI, eJ, eK, eL, eM, eN, eO, eP, cg, W i
	var eQ, a7, ch, X, eR, ci, a8, y, cj, eS, ck, eT, cl, Y, a9, z i
	var Z, A, aa, cm, cn, co, eU, cp, eV, eW, cq, aB, ba, cr, eX, eY i
	var cs, ct, cu, C, cv, eZ, e0, e1, o, e2, e3, cw, cx, e4, e5, e6 i
	var e7, e8, e9, cy, aC, bb, fa, cz, cA, fb, fc, fd, fe, q, bc, ff i
	var fg, cB, cC, r i
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw j
	var fx, fy j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cL, cU, cX, cZ, c3, c5, c9, db, de, dh, dj, dm, do, d7, eQ, fg
	bd = 0
	cD = m.G0
	c = cD - 112
	m.G0 = c
	cE = Fn28892(m, l0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	switch cE + -5 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
c:
	r = 0
b:
	m.G0 = c + 112
	return r & 1
k:
	eZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < eZ {
		goto D
	}
	e0 = *I(p.Add(a, u(d)))
	e1 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, e0, e1&2147483647)
	a = m.M
D:
	if cv == 0 {
		goto c
	}
	o = Fn52206(m, 20, 16)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto E
	}
	if o != 0 {
		goto F
	}
	r = 1
	goto b
f:
	cg = *I(p.Add(a, v(u(l3))+8))
	W = *I(p.Add(a, v(u(l3))+4))
	eQ = base.B2i32(W < 0)
	if W < 0 {
		goto G
	}
	a7 = s
H:
	ch = aQ - aR
	X = a7 + ch
	eR = *I(p.Add(a, v(u(l3))+12))
	if W < 0 {
		goto I
	}
	ci = W
J:
	a8 = a7 + ci*12
	y = a8 + -12
	if X == y {
		cs = cg
		ct = W
		goto K
	}
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	ft = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(X))) = ft
	cj = X + 8
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 4)))
	ck = a8 + -4
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	*I(p.Add(a, u(cj))) = eT
	*J(p.Add(a, u(y))) = fs
	*I(p.Add(a, u(ck))) = eS
	cl = X + 12
	if cl == y {
		goto L
	}
	a9 = y
	Z = cl
	aa = y
	Y = a9
	z = Z
	A = aa
l:
	cm = 8
	cn = c + 48
	co = z + cm
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4))) = eU
	fu = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = fu
	cp = A + cm
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	*I(p.Add(a, u(co))) = eV
	fv = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(z))) = fv
	eW = *I(p.Add(a, u(cn)))
	*I(p.Add(a, u(cp))) = eW
	fw = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, u(A))) = fw
	cq = 12
	aB = z + cq
	ba = A + cq
	if ba != a8 {
		goto M
	}
	if aB != Y {
		Z = aB
		aa = Y
		z = Z
		A = aa
		goto l
	}
L:
	eX = *I(p.Add(a, v(u(l3))+8))
	eY = *I(p.Add(a, v(u(l3))+4))
	cs = eX
	ct = eY
K:
	if ct < 0 {
		goto N
	}
	cu = s
O:
	C = cu + ch
	cv = 1
	goto k
m:
	eM = i(m.ExcTag)
	fr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eN = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < eN {
		goto P
	}
	eO = *I(p.Add(a, u(d)))
	eP = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, eO, eP&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(eM)
		m.ExcVals[0] = v(fr)
		m.ExcPending = 1
	}
a:
	return 0
n:
	eH = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if eH < 0 {
		goto Q
	}
	fq = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = fq
	cf = 8
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(d+cf)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+cf)), 0, 4))) = eI
	goto f
o:
	*I(p.Add(a, v(u(l3))+12)) = ce + 1
	aA = cd
	goto n
B:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	av = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = av
	*B(p.Add(a, v(u(c))+80)) = b(av)
	aW = 1
	*B(p.Add(a, v(u(c))+72)) = b(aW)
	*B(p.Add(a, v(u(c))+52)) = b(aW)
	*I(p.Add(a, v(u(c))+48)) = av
	*J(p.Add(a, v(u(c))+40)) = 0
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if dY != aW {
		goto R
	}
	bT = *I(p.Add(a, u(l0)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 4)))
	*I(p.Add(a, v(u(c))+92)) = dZ
	aX = 0
	bU = bT + 12
	bV = bd
S:
	*I(p.Add(a, v(u(c))+84)) = aX
	bW = aX
	bX = bd
T:
	if bW != 0 {
		goto U
	}
	d1 = *I(p.Add(a, v(u(c))+92))
	if d1 != bU {
		goto p
	}
V:
	a4 = bX
	a5 = 1
q:
	eC = i(*B(p.Add(a, v(u(c))+72)))
	if eC != 1 {
		goto g
	}
	eD = i(*B(p.Add(a, v(u(c))+52)))
	if eD&1 != 0 {
		goto g
	}
	a6 = *I(p.Add(a, v(u(c))+48))
	if a6 == 0 {
		goto g
	}
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(eE)), 4, 4)))
	m.T0[eF].(func(*base.Module, i))(m, a6)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
g:
	if a5 == 0 {
		r = a4
		goto b
	}
	goto c
C:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	U = 0
W:
	dy = Fn28893(m, l0)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if u(dy) <= u(U) {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = 0
	at = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = at
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(at)
	*I(p.Add(a, v(u(c))+52)) = at
	*B(p.Add(a, v(u(c))+48)) = b(at)
	*I(p.Add(a, v(u(c))+44)) = U
	*I(p.Add(a, v(u(c))+40)) = 1
	dA = Fn28985(m, c+40, l1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto h
	}
	if dA != 0 {
		n = 1
		goto d
	}
	Fn28896(m, c+8, l0, U)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto h
	}
	au = Fn17373(m, c+8, l1, l2, l3, l4, l5, l6)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto X
	}
	dO = i(*B(p.Add(a, v(u(c))+32)))
	if dO != 1 {
		n = au
		goto d
	}
	dP = i(*B(p.Add(a, v(u(c))+12)))
	if dP&1 != 0 {
		n = au
		goto d
	}
	aV = *I(p.Add(a, v(u(c))+8))
	if aV == 0 {
		n = au
		goto d
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 4, 4)))
	m.T0[dR].(func(*base.Module, i))(m, aV)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	n = au
d:
	dT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))))
	if -1 < dT {
		goto Y
	}
	dU = *I(p.Add(a, v(u(c))+60))
	dV = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, dU, dV&2147483647)
	a = m.M
Y:
	if n != 0 {
		r = n
		goto b
	}
	*I(p.Add(a, v(u(l1))+4)) = dx
	if l4 == 0 {
		goto Z
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	bR = *I(p.Add(a, v(u(l2))+4))
	if bR < 0 {
		goto aa
	}
	bS = bR
ab:
	if bS != 0 {
		r = n
		goto b
	}
Z:
	U = U + 1
	goto W
A:
	if l4 == 0 {
		goto ac
	}
	be = 0
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	bf = *I(p.Add(a, v(u(l2))+4))
	if bf < be {
		goto ad
	}
	bg = bf
ae:
	if bg != 0 {
		r = be
		goto b
	}
ac:
	cH = Fn28897(m, l0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto e
	}
	cJ = Fn28898(m, l0)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto e
	}
	cL = Fn13174(m, l6, cH, cJ, 16044356)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto e
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 132, 4)))
	fh = m.T0[cO].(func(*base.Module, i) j)(m, l5)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto e
	}
	if fh == 0 {
		goto c
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn9782(m, c+8, cQ, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	s = l3 + 8
	ab = *I(p.Add(a, v(u(l3))+4))
	cU = base.B2i32(ab < 0)
	if ab < 0 {
		goto af
	}
	ac = s
ag:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if ab < 0 {
		goto ah
	}
	ad = ab
ai:
	if ad == 0 {
		aQ = ac
		goto r
	}
	D = ac
	E = ac + ad*12
	ae = ad
aj:
	af = i(u(ae) >> 1)
	f = D + af*12
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	cX = base.B2i32(ag < 0)
	if ag < 0 {
		goto ak
	}
	bh = f
al:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	cZ = base.B2i32(ah < 0)
	if ah < 0 {
		goto am
	}
	bi = d
an:
	c0 = *I(p.Add(a, v(u(d))+4))
	if ah < 0 {
		goto ao
	}
	F = ah
ap:
	c1 = *I(p.Add(a, v(u(f))+4))
	if ag < 0 {
		goto aq
	}
	G = ag
ar:
	if u(F) < u(G) {
		goto as
	}
	bj = G
at:
	bk = Fn9463(m, bh, bi, bj)
	a = m.M
	if bk != 0 {
		ai = bk
		goto s
	}
	if G == F {
		ai = 0
		goto s
	}
	if u(G) < u(F) {
		goto au
	}
	bl = 1
av:
	ai = bl
s:
	bm = 0
	if -1 < base.I32_extend8_s(base.B2i32(bm < ai)-base.B2i32(ai < bm)) {
		goto aw
	}
	aO = f + 12
	bG = E
	aP = ae + (af ^ -1)
ax:
	if aP != 0 {
		D = aO
		E = bG
		ae = aP
		goto aj
	}
	aQ = aO
r:
	dn = *I(p.Add(a, v(u(l3))+8))
	l = *I(p.Add(a, v(u(l3))+4))
	do = base.B2i32(l < 0)
	if l < 0 {
		goto ay
	}
	aR = s
az:
	bH = *I(p.Add(a, v(u(l3))+12))
	if l < 0 {
		goto aA
	}
	x = l
aB:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if -1 < l {
		goto aC
	}
	bI = dp
aD:
	if x != bI {
		goto t
	}
	if x < 1 {
		goto t
	}
	ar = Fn52206(m, x*24, 16)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto m
	}
	if ar == 0 {
		goto f
	}
	dr = *I(p.Add(a, v(u(l3))+12))
	aS = *I(p.Add(a, v(u(l3))+4))
	if aS < 0 {
		goto aE
	}
	T = aS
aF:
	if T == 0 {
		bP = aS
		goto aG
	}
	bJ = T
	as = 0
aH:
	bK = ar + as
	ds = *I(p.Add(a, v(u(l3))+8))
	dt = *I(p.Add(a, v(u(l3))+4))
	if dt < 0 {
		goto aI
	}
	bL = s
aJ:
	aT = bL + as
	fi = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8))) = fi
	bM = 8
	bN = aT + bM
	du = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bK+bM)), 0, 4))) = du
	*J(p.Add(a, u(aT))) = 0
	*I(p.Add(a, u(bN))) = 0
	bO = bJ + -1
	if bO != 0 {
		bJ = bO
		as = as + 12
		goto aH
	}
	dv = *I(p.Add(a, v(u(l3))+4))
	bP = dv
aG:
	if -1 < bP {
		goto aK
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, dw)
	a = m.M
aK:
	*I(p.Add(a, v(u(l3))+16)) = x << 1
	*I(p.Add(a, v(u(l3))+8)) = ar
	*I(p.Add(a, v(u(l3))+4)) = -1
	cd = ar + T*12
	ce = T
	goto o
ad:
	bg = cG
	goto ae
e:
	goto a
af:
	ac = cT
	goto ag
ah:
	ad = cV
	goto ai
aw:
	c2 = *I(p.Add(a, u(d)))
	aj = i(*S(p.Add(a, v(u(d))+11)))
	c3 = base.B2i32(aj < 0)
	if aj < 0 {
		goto aL
	}
	bn = d
aM:
	c4 = *I(p.Add(a, u(f)))
	ak = i(*S(p.Add(a, v(u(f))+11)))
	c5 = base.B2i32(ak < 0)
	if ak < 0 {
		goto aN
	}
	bo = f
aO:
	c6 = *I(p.Add(a, v(u(f))+4))
	if ak < 0 {
		goto aP
	}
	H = ak
aQ:
	c7 = *I(p.Add(a, v(u(d))+4))
	if aj < 0 {
		goto aR
	}
	K = aj
aS:
	if u(H) < u(K) {
		goto aT
	}
	bp = K
aU:
	bq = Fn9463(m, bn, bo, bp)
	a = m.M
	if bq != 0 {
		al = bq
		goto u
	}
	if K == H {
		al = 0
		goto u
	}
	if u(K) < u(H) {
		goto aV
	}
	br = 1
aW:
	al = br
u:
	bs = 0
	if 0 <= base.I32_extend8_s(base.B2i32(bs < al)-base.B2i32(al < bs)) {
		goto aX
	}
	aO = D
	bG = f
	aP = af
	goto ax
ak:
	bh = cW
	goto al
am:
	bi = cY
	goto an
ao:
	F = c0
	goto ap
aq:
	G = c1
	goto ar
as:
	bj = F
	goto at
au:
	bl = -1
	goto av
aX:
	if ae == 1 {
		ao = D
		goto aY
	}
	aD = D
	aE = af
aZ:
	aF = i(u(aE) >> 1)
	bt = 12
	L = aD + aF*bt
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	c9 = base.B2i32(am < 0)
	if am < 0 {
		goto a0
	}
	bu = L
a1:
	da = *I(p.Add(a, u(d)))
	an = i(*S(p.Add(a, v(u(d))+11)))
	db = base.B2i32(an < 0)
	if an < 0 {
		goto a2
	}
	bv = d
a3:
	dc = *I(p.Add(a, v(u(d))+4))
	if an < 0 {
		goto a4
	}
	N = an
a5:
	dd = *I(p.Add(a, v(u(L))+4))
	if am < 0 {
		goto a6
	}
	O = am
a7:
	if u(N) < u(O) {
		goto a8
	}
	bw = O
a9:
	bx = Fn9463(m, bu, bv, bw)
	a = m.M
	if bx != 0 {
		h = bx
		goto v
	}
	if O == N {
		h = 0
		goto v
	}
	if u(O) < u(N) {
		goto ba
	}
	by = 1
bb:
	h = by
v:
	t = 0
	de = base.B2i32(base.I32_extend8_s(base.B2i32(t < h)-base.B2i32(h < t)) < 0)
	if base.I32_extend8_s(base.B2i32(t < h)-base.B2i32(h < t)) < 0 {
		goto bc
	}
	aG = aD
bd:
	if base.I32_extend8_s(base.B2i32(t < h)-base.B2i32(h < t)) < 0 {
		goto be
	}
	aH = aF
bf:
	if aH != 0 {
		aD = aG
		aE = aH
		goto aZ
	}
	ao = aG
aY:
	aI = f + 12
	if E != aI {
		goto bg
	}
	bF = E
bh:
	if ao != bF {
		C = ao
		cv = 0
		goto k
	}
	aQ = ao
	goto r
aL:
	bn = c2
	goto aM
aN:
	bo = c4
	goto aO
aP:
	H = c6
	goto aQ
aR:
	K = c7
	goto aS
aT:
	bp = H
	goto aU
aV:
	br = -1
	goto aW
a0:
	bu = c8
	goto a1
a2:
	bv = da
	goto a3
a4:
	N = dc
	goto a5
a6:
	O = dd
	goto a7
a8:
	bw = N
	goto a9
ba:
	by = -1
	goto bb
bc:
	aG = L + bt
	goto bd
be:
	aH = aE + (aF ^ -1)
	goto bf
bg:
	df = base.I32_div_s(E-aI, i(12))
	aJ = df
	aK = aI
bi:
	aL = i(u(aJ) >> 1)
	bz = 12
	P = aK + aL*bz
	dg = *I(p.Add(a, u(d)))
	ap = i(*S(p.Add(a, v(u(d))+11)))
	dh = base.B2i32(ap < 0)
	if ap < 0 {
		goto bj
	}
	bA = d
bk:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	dj = base.B2i32(aq < 0)
	if aq < 0 {
		goto bl
	}
	bB = P
bm:
	dk = *I(p.Add(a, v(u(P))+4))
	if aq < 0 {
		goto bn
	}
	Q = aq
bo:
	dl = *I(p.Add(a, v(u(d))+4))
	if ap < 0 {
		goto bp
	}
	R = ap
bq:
	if u(Q) < u(R) {
		goto br
	}
	bC = R
bs:
	bD = Fn9463(m, bA, bB, bC)
	a = m.M
	if bD != 0 {
		k = bD
		goto w
	}
	if R == Q {
		k = 0
		goto w
	}
	if u(R) < u(Q) {
		goto bt
	}
	bE = 1
bu:
	k = bE
w:
	w = 0
	dm = base.B2i32(base.I32_extend8_s(base.B2i32(w < k)-base.B2i32(k < w)) < 0)
	if base.I32_extend8_s(base.B2i32(w < k)-base.B2i32(k < w)) < 0 {
		goto bv
	}
	aM = P + bz
bw:
	if base.I32_extend8_s(base.B2i32(w < k)-base.B2i32(k < w)) < 0 {
		goto bx
	}
	aN = aJ + (aL ^ -1)
by:
	if aN != 0 {
		aJ = aN
		aK = aM
		goto bi
	}
	bF = aM
	goto bh
bj:
	bA = dg
	goto bk
bl:
	bB = di
	goto bm
bn:
	Q = dk
	goto bo
bp:
	R = dl
	goto bq
br:
	bC = Q
	goto bs
bt:
	bE = -1
	goto bu
bv:
	aM = aK
	goto bw
bx:
	aN = aL
	goto by
ay:
	aR = dn
	goto az
t:
	bQ = aR + x*12
	if l < 0 {
		cd = bQ
		ce = bH
		goto o
	}
	*I(p.Add(a, v(u(l3))+4)) = l + 1
	aA = bQ
	goto n
aA:
	x = bH
	goto aB
aC:
	bI = 16
	goto aD
aE:
	T = dr
	goto aF
aI:
	bL = ds
	goto aJ
h:
	dK = i(m.ExcTag)
	fk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))))
	if -1 < dL {
		goto bz
	}
	dM = *I(p.Add(a, v(u(c))+60))
	dN = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, dM, dN&2147483647)
	a = m.M
bz:
	{
		m.ExcTag = u(dK)
		m.ExcVals[0] = v(fk)
		m.ExcPending = 1
	}
	goto a
X:
	dE = i(m.ExcTag)
	fj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if dF != 1 {
		goto i
	}
	dG = i(*B(p.Add(a, v(u(c))+12)))
	if dG&1 != 0 {
		goto i
	}
	aU = *I(p.Add(a, v(u(c))+8))
	if aU == 0 {
		goto i
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 4, 4)))
	m.T0[dI].(func(*base.Module, i))(m, aU)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
i:
	{
		m.ExcTag = u(dE)
		m.ExcVals[0] = v(fj)
		m.ExcPending = 1
	}
	goto h
aa:
	bS = dW
	goto ab
R:
	*I(p.Add(a, v(u(c))+88)) = 0
	d0 = *I(p.Add(a, v(u(l0))+8))
	aX = l0
	bU = av
	bV = d0
	goto S
p:
	e = c + 40
	d3 = m.G0
	g = d3 - 48
	m.G0 = g
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	if aY != 0 {
		goto bA
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 27, 1))))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	bY = 1
	*B(p.Add(a, v(u(e))+12)) = b(bY)
	*I(p.Add(a, v(u(e))+8)) = d6
	d7 = base.B2i32(aw < 0)
	if aw < 0 {
		goto bB
	}
	bZ = aw
bC:
	*I(p.Add(a, v(u(e))+4)) = bZ
	if aw < 0 {
		goto bD
	}
	b0 = V + 16
bE:
	*I(p.Add(a, u(e))) = b0
	b2 = bY
bF:
	ea = 1
	*B(p.Add(a, v(u(e))+40)) = b(ea)
	*B(p.Add(a, v(u(e))+32)) = b(b2)
	m.G0 = g + 48
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 1))) = b(aZ)
	*B(p.Add(a, v(u(c))+24)) = b(aZ)
	*I(p.Add(a, v(u(c))+20)) = aZ
	*J(p.Add(a, v(u(c))+8)) = 0
	eb = *I(p.Add(a, v(u(c))+40))
	ec = *I(p.Add(a, v(u(c))+44))
	ax = Fn9782(m, c+28, eb, ec)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto x
	}
	ee = Fn28985(m, c+8, l1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto y
	}
	if ee != 0 {
		goto bG
	}
	eg = Fn17373(m, c+48, l1, l2, l3, l4, l5, l6)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto y
	}
	ev = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < ev {
		goto bH
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ex = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, ew, ex&2147483647)
	a = m.M
bH:
	if eg == 0 {
		goto bI
	}
z:
	a4 = 1
	a5 = 0
	goto q
U:
	d2 = *I(p.Add(a, v(u(c))+88))
	if d2 == bV {
		goto V
	}
	goto p
bI:
	*I(p.Add(a, v(u(l1))+4)) = dX
	if l4 == 0 {
		b5 = ax
		goto bJ
	}
	ay = 0
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	b3 = *I(p.Add(a, v(u(l2))+4))
	if b3 < ay {
		goto bK
	}
	b4 = b3
bL:
	if b4 != 0 {
		a4 = ay
		a5 = ay
		goto q
	}
	b5 = ay
bJ:
	b6 = *I(p.Add(a, v(u(c))+84))
	if b6 != 0 {
		goto bM
	}
	b7 = *I(p.Add(a, v(u(c))+92))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 4, 4)))
	if b8 == 0 {
		goto bN
	}
	a1 = b8
bO:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a2 != 0 {
		a1 = a2
		goto bO
	}
	ca = a2
	cb = a1
bP:
	*I(p.Add(a, v(u(c))+92)) = cb
	cc = ca
bQ:
	eB = 0
	*B(p.Add(a, v(u(c))+80)) = b(eB)
	bW = b6
	bX = cc
	goto T
bG:
	es = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < es {
		goto z
	}
	et = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	eu = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, et, eu&2147483647)
	a = m.M
	goto z
x:
	em = i(m.ExcTag)
	fp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if en != 1 {
		goto j
	}
	eo = i(*B(p.Add(a, v(u(c))+52)))
	if eo&1 != 0 {
		goto j
	}
	a0 = *I(p.Add(a, v(u(c))+48))
	if a0 == 0 {
		goto j
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 4, 4)))
	m.T0[eq].(func(*base.Module, i))(m, a0)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
j:
	{
		m.ExcTag = u(em)
		m.ExcVals[0] = v(fp)
		m.ExcPending = 1
	}
	goto a
bA:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	Fn28797(m, g+24, aY, b1)
	a = m.M
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	*I(p.Add(a, v(u(e))+4)) = d8
	d9 = *I(p.Add(a, v(u(g))+24))
	*I(p.Add(a, u(e))) = d9
	Fn28794(m, g, aY, b1)
	a = m.M
	fl = *J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = fl
	fm = *J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = fm
	fn = *J(p.Add(a, u(g)))
	*J(p.Add(a, v(u(e))+8)) = fn
	b2 = 0
	goto bF
bB:
	bZ = d5
	goto bC
bD:
	b0 = d4
	goto bE
y:
	ei = i(m.ExcTag)
	fo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ej = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < ej {
		goto bR
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	el = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, ek, el&2147483647)
	a = m.M
bR:
	{
		m.ExcTag = u(ei)
		m.ExcVals[0] = v(fo)
		m.ExcPending = 1
	}
	goto x
bK:
	b4 = ey
	goto bL
bM:
	eA = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = eA + 1
	cc = b5
	goto bQ
bN:
	az = b7
bS:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	ez = base.B2i32(az != b9)
	if az != b9 {
		az = a3
		goto bS
	}
	ca = ez
	cb = a3
	goto bP
Q:
	eJ = *I(p.Add(a, u(d)))
	eK = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, aA, eJ, eK)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto m
	}
	goto f
G:
	a7 = cg
	goto H
I:
	ci = eR
	goto J
M:
	if aB == Y {
		goto bT
	}
	cr = Y
bU:
	a9 = cr
	Z = aB
	aa = ba
	Y = a9
	z = Z
	A = aa
	goto l
bT:
	cr = ba
	goto bU
N:
	cu = cs
	goto O
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9823728
	cw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = cw
	cx = o + 8
	e4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if e4 < cw {
		goto bV
	}
	fx = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 8))) = fx
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 4))) = e5
bW:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aC = *I(p.Add(a, v(u(l2))+4))
	if aC < 0 {
		goto bX
	}
	bb = aC
bY:
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if -1 < aC {
		goto bZ
	}
	cz = fa
b0:
	if bb != cz {
		q = aC
		bc = cy
		goto b1
	}
	cA = 1
	fb = Fn17375(m, l2, bb<<(uint(cA)%32))
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		r = cA
		goto b
	}
	fd = *I(p.Add(a, v(u(l2))+12))
	fe = *I(p.Add(a, v(u(l2))+4))
	q = fe
	bc = fd
b1:
	ff = *I(p.Add(a, v(u(l2))+8))
	fg = base.B2i32(q < 0)
	if q < 0 {
		goto b2
	}
	cB = l2 + 8
b3:
	if q < 0 {
		goto b4
	}
	cC = q
b5:
	if q < 0 {
		goto b6
	}
	*I(p.Add(a, v(u(l2))+4)) = q + 1
b7:
	*I(p.Add(a, base.MemoryEA(m, v(u(cB+cC<<2)), 0, 4))) = o
	goto c
bV:
	e6 = *I(p.Add(a, u(C)))
	e7 = *I(p.Add(a, v(u(C))+4))
	Fn7948(m, cx, e6, e7)
	a = m.M
	e8 = m.ExcPending
	if e8 == 0 {
		goto bW
	}
	e9 = i(m.ExcTag)
	fy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, o)
	a = m.M
	{
		m.ExcTag = u(e9)
		m.ExcVals[0] = v(fy)
		m.ExcPending = 1
	}
	goto a
bX:
	bb = cy
	goto bY
bZ:
	cz = 16
	goto b0
b2:
	cB = ff
	goto b3
b4:
	cC = bc
	goto b5
b6:
	*I(p.Add(a, v(u(l2))+12)) = bc + 1
	goto b7
}
func Fn22531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 float64, l8 int32, l9 int32) int32 {
	a := m.M
	var ad, aU, c, O, ae, aV, af, aW, ag, aX, aY, aZ, E, r, l, n i
	var o, g, f, a0, a1, ah, s, ai, a2, H, a3, a4, a5, a6, P, aj i
	var ak, a7, a8, a9, ba, al, bb, bc, bd, be, bf, bg, bh, am, bi, bj i
	var bk, bl, bm, bn, bo, bp, an, bq, br, bs, Q, bt, ao, bu, bv, bw i
	var bx, ap, by, aq, bz, ar, bA, bB, bC, bD, bE, bF, as, bG, bH, bI i
	var bJ, bK, bL, bM, bN, at, bO, bP, au, bQ, bR, bS, bT, av, bU, bV i
	var aw, bW, bX, bY, bZ, ax, b0, b1, ay, b2, b3, b4, az, b5, b6, aA i
	var b7, b8, b9, ca, cb, aB, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm, cn, aC, co, cp, cq, aD, cr, cs, ct, R, aE, cu, cv, aF, cw i
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, K, cH, T, cI, cJ, cK i
	var e, L, cL, cM, cN, cO, cP, aG, cQ, cR, cS, cT, cU, aH, aI, aJ i
	var cV, cW, cX, U, cY, cZ, c0, c1, c2, aK, c3, c4, c5, c6, aL, c7 i
	var c8, c9, da, db, dc, aM, dd, de, df, dg, dh, di, dj, dk, aN, dl i
	var dm, dn, do, dp, dq, aO, dr, ds, dt, du, dv, dw, dx, dy, dz, dA i
	var dB, t, w, x, y, z, dC, dD, dE, dF, dG, aP, dH, dI, dJ, V i
	var W, X, Y, Z, dK, dL, dM, aQ i
	var h, dN, dO, dP, dQ, dR, dS, dT, aR, dU, dV, dW, aS, A, aa d
	var q, N, dX, dY, F, dZ, d0, ab, G, aT, d1, d2, d3, C, ac, d4 j
	_, _, _, _, _, _, _, _, _, _, _ = bc, bj, br, bJ, cf, cs, dt, dv, dx, dA, dL
	ad = 0
	aU = m.G0
	c = aU - 160
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = 0
	aQ = l0 + i(k[0])
	O = l0 + 6936
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if ae == ad {
		goto k
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if aV == 0 {
		goto k
	}
	af = 128
	Fn20658(m, c+af, O, 0, 141935, af)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto h
	}
k:
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4))) = ag
	*J(p.Add(a, v(u(l2))+48)) = 0
	*B(p.Add(a, v(u(c))+127)) = b(ag)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aY = Fn20628(m, l0, aX, c+127)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	E = 0
	h = l7
	r = E
	l = 1
	n = E
	o = E
	q = 0
	g = E
	f = E
q:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(a0) <= u(r) {
		goto r
	}
	a1 = *I(p.Add(a, v(u(l2))+12))
	ah = r << 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(a1+ah)), 0, 4)))
	if s == 0 {
		aa = h
		V = l
		W = n
		X = o
		ac = q
		Y = g
		Z = f
		goto l
	}
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = N
	*J(p.Add(a, v(u(c))+88)) = N
	ai = 0
	*I(p.Add(a, v(u(c))+84)) = ai
	*I(p.Add(a, v(u(c))+80)) = ai
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(a2+ah)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if a3 == 1 {
		goto s
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 2, 1))))
	if a5 != 1 {
		goto t
	}
s:
	dX = *J(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 8)))
	*J(p.Add(a, u(l9))) = dX | j(1)<<(uint(base.I64_extend_i32_u(H))%64)
t:
	if l3 != 0 {
		P = 1
		goto u
	}
	a6 = *I(p.Add(a, u(l1)))
	dY = *J(p.Add(a, base.MemoryEA(m, v(u(a6)), 104, 8)))
	P = base.I32_wrap_i64(j(v(dY)>>(uint(base.I64_extend_i32_u(H))%64))) & 1
u:
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = aj
	*J(p.Add(a, v(u(c))+64)) = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if ak == aj {
		goto m
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if a7 == 0 {
		goto m
	}
	Fn20658(m, c+64, O, 1, 0, 128)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
m:
	a9 = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 160, 4)))
	al = H * 112
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+al)), 56, 4)))
	bc = Fn21535(m, c+64, 37170, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	F = Fn22523(m, l0, l1, r, P, s, l4, l5, l6, c+84, c+80, c+88, c+63, c+62)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if l8 == 0 {
		goto i
	}
	if F == -1 {
		goto i
	}
	bf = i(*B(p.Add(a, v(u(c))+63)))
	if bf&1 != 0 {
		goto i
	}
	bg = i(*B(p.Add(a, v(u(c))+64)))
	if bg&1 == 0 {
		goto v
	}
	bh = *I(p.Add(a, v(u(c))+68))
	am = 0
	Fn20661(m, bh, 293540, 383293, 5, am, am)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
v:
	bj = Fn14572(m, c+64, 381747, 472680)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	A = h
	t = l
	w = n
	x = o
	C = q
	y = g
	z = f
d:
	dC = i(*B(p.Add(a, v(u(c))+64)))
	if dC&1 == 0 {
		aa = A
		V = t
		W = w
		X = x
		ac = C
		Y = y
		Z = z
		goto l
	}
	dD = *I(p.Add(a, v(u(c))+68))
	dE = *I(p.Add(a, v(u(c))+72))
	dF = i(*B(p.Add(a, v(u(c))+66)))
	dG = i(*B(p.Add(a, v(u(c))+65)))
	if dG != 0 {
		goto w
	}
	aP = 2
x:
	dH = i(*S(p.Add(a, base.MemoryEA(m, v(u(aP)), 10214465, 1))))
	Fn20663(m, dD, dE, dF, dH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto y
	}
	aa = A
	V = t
	W = w
	X = x
	ac = C
	Y = y
	Z = z
l:
	h = aa
	r = r + 1
	l = V
	n = W
	o = X
	q = ac
	g = Y
	f = Z
	goto q
h:
	return 0
c:
	dK = i(m.ExcTag)
	d4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dL = Fn10058(m, c+128)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto h
	}
	{
		m.ExcTag = u(dK)
		m.ExcVals[0] = v(d4)
		m.ExcPending = 1
	}
	goto h
a:
	dz = i(m.ExcTag)
	d3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dA = Fn10058(m, c+64)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto c
	}
	{
		m.ExcTag = u(dz)
		m.ExcVals[0] = v(d3)
		m.ExcPending = 1
	}
	goto c
j:
	dp = i(*B(p.Add(a, v(u(c))+64)))
	if dp&1 == 0 {
		goto z
	}
	dq = *I(p.Add(a, v(u(c))+68))
	aO = 0
	Fn20661(m, dq, 293540, 383293, 5, aO, aO)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
z:
	if F != -1 {
		goto A
	}
	ds = *I(p.Add(a, u(s)))
	if ds != 1 {
		goto B
	}
	dt = Fn14572(m, c+64, 381747, 142053)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	A = h
	t = l
	w = n
	x = o
	C = q
	y = g
	z = f
	goto d
e:
	dg = i(*B(p.Add(a, v(u(c))+63)))
	if dg != 1 {
		goto C
	}
	dh = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(l2))+56)) = dh + 1
	d2 = *J(p.Add(a, v(u(l2))+48))
	*J(p.Add(a, v(u(l2))+48)) = d2 | j(1)<<(uint(base.I64_extend_i32_u(r))%64)
C:
	dR = *D(p.Add(a, v(u(c))+88))
	dS = *D(p.Add(a, v(u(c))+96))
	dT = *D(p.Add(a, v(u(c))+104))
	aR = base.F64_add(base.F64_add(dR, dS), dT)
	if base.F64_gt(h, aR) != 0 {
		goto n
	}
	if aY == 0 {
		goto j
	}
	di = i(*B(p.Add(a, v(u(c))+127)))
	if di != 1 {
		goto n
	}
	if g != 0 {
		goto j
	}
n:
	dj = i(*B(p.Add(a, v(u(c))+64)))
	if dj&1 == 0 {
		aS = aR
		goto D
	}
	dk = *I(p.Add(a, v(u(c))+68))
	aN = 0
	Fn20661(m, dk, 293540, 369366, 4, aN, aN)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dU = *D(p.Add(a, v(u(c))+88))
	dV = *D(p.Add(a, v(u(c))+96))
	dW = *D(p.Add(a, v(u(c))+104))
	aS = base.F64_add(base.F64_add(dU, dV), dW)
D:
	dm = i(*B(p.Add(a, v(u(c))+62)))
	dn = *I(p.Add(a, v(u(c))+80))
	do = *I(p.Add(a, v(u(c))+84))
	A = aS
	t = dm
	w = dn
	x = do
	C = F
	y = s
	z = r
	goto d
f:
	c6 = i(*B(p.Add(a, v(u(c))+44)))
	if c6 != 1 {
		goto E
	}
	aL = 0
	*I(p.Add(a, v(u(c))+40)) = aL
	*B(p.Add(a, v(u(c))+44)) = b(aL)
	c7 = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, c7)
	a = m.M
E:
	c8 = i(*B(p.Add(a, v(u(c))+48)))
	if c8&1 == 0 {
		goto e
	}
	c9 = *I(p.Add(a, v(u(c))+52))
	da = *I(p.Add(a, v(u(c))+56))
	db = i(*B(p.Add(a, v(u(c))+50)))
	dc = i(*B(p.Add(a, v(u(c))+49)))
	if dc != 0 {
		goto F
	}
	aM = 2
G:
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(aM)), 10214465, 1))))
	Fn20663(m, c9, da, db, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto H
	}
	goto e
r:
	R = 0
	if g == R {
		U = R
		goto o
	}
	*I(p.Add(a, v(u(c))+100)) = 0
	*J(p.Add(a, v(u(c))+92)) = 0
	aE = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(c))+88)) = aE
	cu = *I(p.Add(a, u(l1)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	aF = f << 2
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv+aF)), 0, 4)))
	cx = *I(p.Add(a, v(u(l1))+32))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx+aF)), 0, 4)))
	cz = Fn22528(m, aE, cu, cw, cy, g, 16, c+28, c+144, c+88)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto I
	}
	if cz != 0 {
		U = R
		goto o
	}
	cD = *I(p.Add(a, v(u(l1))+32))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD+f<<2)), 0, 4)))
	cF = *I(p.Add(a, u(l1)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 160, 4)))
	K = *I(p.Add(a, v(u(l1))+16))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	T = *I(p.Add(a, v(u(K))+4))
	if u(cH-T) < 136 {
		goto J
	}
	*I(p.Add(a, v(u(K))+4)) = T + 136
	e = T
K:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(L)
	ab = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = ab
	*J(p.Add(a, v(u(e))+24)) = ab
	*J(p.Add(a, v(u(e))+16)) = -4616189618054758400
	G = 0
	*J(p.Add(a, v(u(e))+4)) = G
	cL = 255
	*B(p.Add(a, v(u(e))+3)) = b(cL)
	cM = i(*B(p.Add(a, v(u(e))+2)))
	cN = cM & 252
	*B(p.Add(a, v(u(e))+2)) = b(cN)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4))) = L
	aT = -4436860832214679552
	*J(p.Add(a, v(u(e))+88)) = aT
	*J(p.Add(a, v(u(e))+80)) = G
	*J(p.Add(a, v(u(e))+72)) = aT
	*I(p.Add(a, v(u(e))+48)) = L
	*J(p.Add(a, v(u(e))+40)) = G
	*J(p.Add(a, v(u(e))+96)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(e+102)), 0, 8))) = G
	*D(p.Add(a, v(u(e))+64)) = h
	cO = 12
	*B(p.Add(a, u(e))) = b(cO)
	*D(p.Add(a, v(u(e))+56)) = base.F64_convert_i64_u(q)
	cP = *I(p.Add(a, v(u(l1))+32))
	aG = f << 2
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP+aG)), 0, 4)))
	*I(p.Add(a, v(u(e))+116)) = cQ
	cR = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(e))+120)) = cR
	cS = *I(p.Add(a, v(u(l1))+52))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS+aG)), 0, 4)))
	*I(p.Add(a, v(u(e))+96)) = cT
	cU = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(e))+100)) = cU
	*I(p.Add(a, v(u(e))+112)) = n
	d1 = *J(p.Add(a, v(u(l2))+48))
	aH = 1
	if l&aH != 0 {
		goto L
	}
	aI = L
M:
	aJ = base.I32_wrap_i64(j(v(d1)>>(uint(base.I64_extend_i32_u(f))%64)))&aH | aI
	*B(p.Add(a, v(u(e))+124)) = b(aJ)
	cV = *I(p.Add(a, v(u(c))+96))
	*I(p.Add(a, v(u(e))+108)) = o
	*I(p.Add(a, v(u(e))+104)) = cV
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cG+cE*112)), 4, 4)))
	cX = i(u(cW)>>6)&16 | aJ
	*B(p.Add(a, v(u(e))+124)) = b(cX)
	U = e
o:
	cY = i(*B(p.Add(a, v(u(c))+128)))
	if cY&1 == 0 {
		goto N
	}
	cZ = *I(p.Add(a, v(u(c))+132))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	c1 = i(*B(p.Add(a, v(u(c))+130)))
	c2 = i(*B(p.Add(a, v(u(c))+129)))
	if c2 != 0 {
		goto O
	}
	aK = 2
P:
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aK)), 10214465, 1))))
	Fn20663(m, cZ, c0, c1, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto Q
	}
N:
	m.G0 = c + 160
	return U
i:
	bl = *I(p.Add(a, u(l1)))
	bm = Fn20627(m, bl, H, 14)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto R
	}
	bo = i(*B(p.Add(a, v(u(c))+64)))
	if bo&1 == 0 {
		goto S
	}
	bp = *I(p.Add(a, v(u(c))+68))
	an = 0
	Fn20661(m, bp, 293540, 383293, 5, an, an)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
S:
	br = Fn14572(m, c+64, 381747, 76839)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	A = h
	t = l
	w = n
	x = o
	C = q
	y = g
	z = f
	goto d
R:
	if F == -1 {
		goto j
	}
	Q = *I(p.Add(a, u(aQ)))
	if Q == 0 {
		goto e
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if bt == 0 {
		goto e
	}
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ao
	*J(p.Add(a, v(u(c))+48)) = 0
	bu = *I(p.Add(a, u(Q)))
	if bu == ao {
		goto T
	}
	Fn20658(m, c+48, O, 0, 157819, 128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
T:
	bw = *I(p.Add(a, u(l1)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 160, 4)))
	ap = bx + al
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
	aq = 0
	*B(p.Add(a, v(u(c))+44)) = b(aq)
	*I(p.Add(a, v(u(c))+40)) = aq
	*J(p.Add(a, v(u(c))+28)) = 0
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+36)) = bz
	ar = 0
	Fn22562(m, c+48, ar, c+28, s, by, ar)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	bB = i(*B(p.Add(a, v(u(c))+48)))
	if bB&1 == 0 {
		goto U
	}
	bC = *I(p.Add(a, v(u(c))+52))
	bD = *I(p.Add(a, v(u(c))+56))
	bE = i(*B(p.Add(a, v(u(c))+50)))
	bF = i(*B(p.Add(a, v(u(c))+49)))
	if bF != 0 {
		goto V
	}
	as = 2
W:
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(as)), 10214465, 1))))
	Fn20663(m, bC, bD, bE, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = 0
	*B(p.Add(a, v(u(c))+48)) = b(bI)
U:
	if l6 == 0 {
		goto X
	}
	bJ = Fn14572(m, c+64, 116128, 36138)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
p:
	bR = i(*B(p.Add(a, v(u(c))+64)))
	if bR&1 == 0 {
		goto g
	}
	bS = *I(p.Add(a, v(u(c))+68))
	bT = i(*B(p.Add(a, v(u(c))+63)))
	av = bT << 3
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 10214256, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 10214260, 4)))
	aw = 0
	Fn20661(m, bS, 472684, bU, bV, aw, aw)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	bX = i(*B(p.Add(a, v(u(c))+64)))
	if bX&1 == 0 {
		goto g
	}
	bY = *I(p.Add(a, v(u(c))+68))
	bZ = *I(p.Add(a, v(u(c))+84))
	ax = i(u(bZ^-1)>>3) & 8
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 10214256, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 10214260, 4)))
	ay = 0
	Fn20661(m, bY, 207753, b0, b1, ay, ay)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = i(*B(p.Add(a, v(u(c))+64)))
	if b3&1 == 0 {
		goto g
	}
	b4 = *I(p.Add(a, v(u(c))+68))
	az = P << 3
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 10214256, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 10214260, 4)))
	aA = 0
	Fn20661(m, b4, 24303, b5, b6, aA, aA)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	b8 = i(*B(p.Add(a, v(u(c))+64)))
	if b8&1 == 0 {
		goto g
	}
	dN = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 80, 8)))
	*D(p.Add(a, v(u(c))+16)) = dN
	b9 = Fn9423(m, c+144, 14, 356818, c+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	cb = *I(p.Add(a, v(u(c))+68))
	aB = 0
	Fn20661(m, cb, 16183, c+144, b9, aB, aB)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
g:
	if l6 == 0 {
		goto Y
	}
	cd = Fn14572(m, c+64, 102480, 420257)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	cf = Fn14572(m, cd, 61765, 420257)
	a = m.M
	cg = m.ExcPending
	if cg == 0 {
		goto f
	}
b:
	cp = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if cq != 1 {
		goto Z
	}
	aD = 0
	*I(p.Add(a, v(u(c))+40)) = aD
	*B(p.Add(a, v(u(c))+44)) = b(aD)
	cr = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, cr)
	a = m.M
Z:
	cs = Fn10058(m, c+48)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
	goto a
V:
	as = 3
	goto W
X:
	bL = i(*B(p.Add(a, v(u(c))+64)))
	if bL&1 == 0 {
		goto p
	}
	bM = *I(p.Add(a, v(u(c))+68))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	at = (bN ^ 1) << 3
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 10214256, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 10214260, 4)))
	au = 0
	Fn20661(m, bM, 157763, bO, bP, au, au)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	goto p
Y:
	ch = i(*B(p.Add(a, v(u(c))+64)))
	if ch&1 == 0 {
		goto f
	}
	ci = Fn20667(m, c+64, 102480, F)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))))
	if ck != 1 {
		goto f
	}
	dO = *D(p.Add(a, v(u(c))+88))
	dP = *D(p.Add(a, v(u(c))+96))
	dQ = *D(p.Add(a, v(u(c))+104))
	*D(p.Add(a, u(c))) = base.F64_add(base.F64_add(dO, dP), dQ)
	cl = Fn9423(m, c+144, 14, 356818, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	cn = *I(p.Add(a, v(u(c))+68))
	aC = 0
	Fn20661(m, cn, 61765, c+144, cl, aC, aC)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	goto f
I:
	cB = i(m.ExcTag)
	d0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if cC == 0 {
		goto aa
	}
	*I(p.Add(a, v(u(c))+96)) = 0
aa:
	{
		m.ExcTag = u(cB)
		m.ExcVals[0] = v(d0)
		m.ExcPending = 1
	}
	goto c
J:
	cI = Fn52150(m, K, 136)
	a = m.M
	cJ = m.ExcPending
	if cJ == 0 {
		e = cI
		goto K
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aI = 4
	goto M
Q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aK = 3
	goto P
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aM = 3
	goto G
A:
	dx = Fn14572(m, c+64, 381747, 61765)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	A = h
	t = l
	w = n
	x = o
	C = q
	y = g
	z = f
	goto d
B:
	dv = Fn14572(m, c+64, 381747, 35258)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	A = h
	t = l
	w = n
	x = o
	C = q
	y = g
	z = f
	goto d
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aP = 3
	goto x
}
func Fn24140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, c, n, g, R, aV, q, aW, af, ag, ah, G, A, aX, T, aY i
	var ai, C, l, aZ, aj, a0, a1, V, a2, ak, al, am, a3, a4, a5, a6 i
	var a7, a8, a9, r, ba, w, H, W, an, X, bb, ao, K, ap, bc, Y i
	var bd, be, Z, aq, bf, d, bg, bh, bi, L, bj, ar, bk, as, bl, bm i
	var aa, o, h, at, bn, s, bo, au, av, x, D, bp, ab, bq, br, N i
	var bs, aw, bt, ax, bu, O, bv, ay, bw, az, bx, by, bz, aA, E, e i
	var bA, aB, bB, bC, ac, aC, bD, aD, bE, aE, aF, aG, bF, bG, bH, bI i
	var bJ, bK, bL, bM, bN, bO, t, bP, y, P, aH, aI, ad, bQ, aJ, Q i
	var aK, bR, ae, bS, bT, bU, bV, bW, aL, bX, aM, bY, bZ, b0, aN, b1 i
	var b2, b3, b4, b5, aO, b6, z, b7, b8, b9, ca, cb, cc, cd, ce, cf i
	var cg, ch, ci, cj, ck, aP i
	var aQ, aR, aS, aT f
	var cl, cm, cn, co, cp, cq j
	_, _, _, _, _, _, _, _ = bj, bs, bv, bZ, b2, b8, ce, cj
	aU = m.G0
	c = aU - 48
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 556, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 0 {
		goto w
	}
	C = 0
c:
	l = Fn52206(m, 16, 1040)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto d
	}
	if l != 0 {
		goto x
	}
	aj = Fn9036(m, 4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 9706628
	Fn9040(m, aj, 9706744, 3542)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 596, 4)))
	if aq == 0 {
		goto i
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 600, 4)))
	d = Fn9782(m, c+12, aq, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = 4
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	bj = base.B2i32(L < 0)
	if L < 0 {
		goto z
	}
	ar = d
A:
	bk = *I(p.Add(a, v(u(d))+4))
	if L < 0 {
		goto B
	}
	as = L
C:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	m.T0[bl].(func(*base.Module, i, i, i, i, i))(m, bh, ar, as, c+24, c+40)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	aa = l0 + 28
	o = *I(p.Add(a, v(u(c))+24))
	h = *I(p.Add(a, v(u(l0))+32))
	if h != 0 {
		goto D
	}
	E = Z
e:
	e = Fn52206(m, 24, 1040)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if e != 0 {
		goto E
	}
	aB = Fn9036(m, 4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = 9706628
	Fn9040(m, aB, 9706744, 3542)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	goto y
f:
	W = *I(p.Add(a, u(l0)))
	an = W + H<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if X != 0 {
		goto F
	}
	bb = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(l))) = bb
	*I(p.Add(a, v(u(l0))+12)) = l
	*I(p.Add(a, u(an))) = l0 + 12
	ao = *I(p.Add(a, u(l)))
	if ao == 0 {
		goto j
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	ap = w + -1
	if w&ap != 0 {
		goto G
	}
	Y = K & ap
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(W+Y<<2)), 0, 4))) = l
j:
	be = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = be + 1
	Z = W
	goto h
H:
	r = *I(p.Add(a, v(u(l0))+4))
	if r&(r+-1) != 0 {
		goto I
	}
	w = r
	H = (r + -1) & n
	goto f
J:
	if l1 == 0 {
		Z = ah
		goto h
	}
	a8 = Fn26453(m, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn9018(m, a8, 652)
	a = m.M
	Z = ah
	goto h
w:
	R = base.I32_popcnt(g)
	if 1 < u(R) {
		goto K
	}
	q = (g + -1) & n
l:
	aW = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aW+q<<2)), 0, 4)))
	if af == 0 {
		C = q
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ag == 0 {
		C = q
		goto c
	}
	ah = base.B2i32(1 < u(R))
	G = ag
L:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if A == n {
		goto M
	}
	if 1 < u(R) {
		goto N
	}
	T = A & (g + -1)
m:
	if T == q {
		goto n
	}
	C = q
	goto c
K:
	if u(n) < u(g) {
		q = n
		goto l
	}
	aV = base.I32_rem_u_s(n, g)
	q = aV
	goto l
O:
	C = q
	goto c
n:
	ai = *I(p.Add(a, u(G)))
	if ai != 0 {
		G = ai
		goto L
	}
	goto O
M:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if aY == n {
		goto J
	}
	goto n
N:
	if u(A) < u(g) {
		T = A
		goto m
	}
	aX = base.I32_rem_u_s(A, g)
	T = aX
	goto m
d:
	a6 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn24141(m, c+24, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
a:
	return 0
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = n
	*I(p.Add(a, v(u(l))+4)) = n
	V = 0
	*I(p.Add(a, u(l))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l1
	*I(p.Add(a, v(u(c))+24)) = V
	aQ = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	a2 = *I(p.Add(a, v(u(l0))+20))
	aR = base.F32_convert_i32_u(a2 + 1)
	if g == V {
		goto P
	}
	if base.F32_lt(base.F32_mul(aQ, base.F32_convert_i32_u(g)), aR) == 0 {
		w = g
		H = C
		goto f
	}
P:
	ak = g<<1 | (base.B2i32(u(g) < 3) | base.B2i32(g&(g+-1) != 0))
	al = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aR, aQ)))
	if u(al) < u(ak) {
		goto Q
	}
	am = al
R:
	Fn24077(m, l0, am)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		goto H
	}
	a4 = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn24141(m, l+12, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	Fn9058(m, l)
	a = m.M
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto d
Q:
	am = ak
	goto R
I:
	if !(u(r) <= u(n)) {
		w = r
		H = n
		goto f
	}
	ba = base.I32_rem_u_s(n, r)
	w = r
	H = ba
	goto f
F:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(l))) = bd
	*I(p.Add(a, u(X))) = l
	goto j
G:
	if u(K) < u(w) {
		Y = K
		goto k
	}
	bc = base.I32_rem_u_s(K, w)
	Y = bc
	goto k
i:
	aL = 17706348
	bX = i(*B(p.Add(a, base.MemoryEA(m, 17706348, 0, 1))))
	if bX&15 != 0 {
		goto S
	}
	aM = 0
	bY = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aL, i(4), 4))), base.Ui32(aM), base.Ui32(i(10))))
	if bY == aM {
		goto T
	}
S:
	bZ = Fn9547(m, aL, 0)
	a = m.M
T:
	b0 = 0
	aN = *I(p.Add(a, base.MemoryEA(m, 0, 17704336, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, 0, 17706376, 4)))
	if u(aN) < u(b1) {
		goto U
	}
	b2 = Fn9550(m, 17706348)
	a = m.M
	b3 = 0
	b4 = *I(p.Add(a, k[1]))
	*I(p.Add(a, u(c))) = b4
	Fn52178(m, 1461, b3, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(l1))+596))
	if aO == 0 {
		goto o
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 600, 4)))
	z = Fn9782(m, c+24, aO, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn24143(m, l0+28, z)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto V
	}
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < cf {
		goto o
	}
	cg = *I(p.Add(a, u(z)))
	ch = *I(p.Add(a, v(u(z))+8))
	Fn9018(m, cg, ch&2147483647)
	a = m.M
o:
	ci = *I(p.Add(a, v(u(l1))+556))
	*I(p.Add(a, v(u(c))+24)) = ci
	cj = Fn24144(m, l0, c+24)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aP = 1
W:
	m.G0 = c + 48
	return aP
p:
	bU = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bU {
		goto i
	}
	bV = *I(p.Add(a, u(d)))
	bW = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
	goto i
g:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aI = aH + P<<2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ad != 0 {
		goto X
	}
	bQ = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, u(e))) = bQ
	*I(p.Add(a, v(u(l0))+40)) = e
	*I(p.Add(a, u(aI))) = l0 + 40
	aJ = *I(p.Add(a, u(e)))
	if aJ == 0 {
		goto q
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	aK = y + -1
	if y&aK != 0 {
		goto Y
	}
	ae = Q & aK
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH+ae<<2)), 0, 4))) = e
q:
	bT = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+48)) = bT + 1
	goto p
Z:
	t = *I(p.Add(a, v(u(l0))+32))
	if t&(t+-1) != 0 {
		goto aa
	}
	y = t
	P = (t + -1) & o
	goto g
b:
	bL = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bM {
		goto ab
	}
	bN = *I(p.Add(a, u(d)))
	bO = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
z:
	ar = bi
	goto A
B:
	as = bk
	goto C
D:
	at = base.I32_popcnt(h)
	if 1 < u(at) {
		goto ac
	}
	s = (h + -1) & o
s:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bo+s<<2)), 0, 4)))
	if au == 0 {
		E = s
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if av == 0 {
		E = s
		goto e
	}
	x = av
ad:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if D == o {
		goto ae
	}
	if 1 < u(at) {
		goto af
	}
	ab = D & (h + -1)
t:
	if ab == s {
		goto u
	}
	E = s
	goto e
ac:
	if u(o) < u(h) {
		s = o
		goto s
	}
	bn = base.I32_rem_u_s(o, h)
	s = bn
	goto s
ag:
	E = s
	goto e
u:
	aA = *I(p.Add(a, u(x)))
	if aA != 0 {
		x = aA
		goto ad
	}
	goto ag
ae:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 19, 1))))
	bs = base.B2i32(N < 0)
	if N < 0 {
		goto ah
	}
	aw = x + 8
ai:
	bt = *I(p.Add(a, v(u(x))+12))
	if N < 0 {
		goto aj
	}
	ax = N
ak:
	bu = *I(p.Add(a, u(d)))
	O = i(*S(p.Add(a, v(u(d))+11)))
	bv = base.B2i32(O < 0)
	if O < 0 {
		goto al
	}
	ay = d
am:
	bw = *I(p.Add(a, v(u(d))+4))
	if O < 0 {
		goto an
	}
	az = O
ao:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i, i, i) i)(m, bq, aw, ax, ay, az)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by == 0 {
		goto p
	}
	goto u
af:
	if u(D) < u(h) {
		ab = D
		goto t
	}
	bp = base.I32_rem_u_s(D, h)
	ab = bp
	goto t
ah:
	aw = br
	goto ai
aj:
	ax = bt
	goto ak
al:
	ay = bu
	goto am
an:
	az = bw
	goto ao
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = o
	ac = 0
	*I(p.Add(a, u(e))) = ac
	cn = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = cn
	aC = d + 8
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = bD
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = l1
	*J(p.Add(a, u(d))) = 0
	*I(p.Add(a, u(aC))) = ac
	*I(p.Add(a, v(u(c))+28)) = l0 + 44
	aS = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	aD = 1
	*B(p.Add(a, v(u(c))+32)) = b(aD)
	bE = *I(p.Add(a, v(u(l0))+48))
	aT = base.F32_convert_i32_u(bE + aD)
	if h == ac {
		goto ap
	}
	if base.F32_lt(base.F32_mul(aS, base.F32_convert_i32_u(h)), aT) == 0 {
		y = h
		P = E
		goto g
	}
ap:
	aE = h<<1 | (base.B2i32(u(h) < 3) | base.B2i32(h&(h+-1) != 0))
	aF = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aT, aS)))
	if u(aF) < u(aE) {
		goto aq
	}
	aG = aF
ar:
	Fn24079(m, aa, aG)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		goto Z
	}
	bG = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+28)), 4, 1))))
	if bH != 1 {
		goto as
	}
	bI = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < bI {
		goto v
	}
	bJ = *I(p.Add(a, v(u(e))+8))
	bK = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
v:
	Fn9058(m, e)
	a = m.M
at:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto b
aq:
	aG = aE
	goto ar
as:
	if e == 0 {
		goto at
	}
	goto v
aa:
	if !(u(t) <= u(o)) {
		y = t
		P = o
		goto g
	}
	bP = base.I32_rem_u_s(o, t)
	y = t
	P = bP
	goto g
X:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(e))) = bS
	*I(p.Add(a, u(ad))) = e
	goto q
Y:
	if u(Q) < u(y) {
		ae = Q
		goto r
	}
	bR = base.I32_rem_u_s(Q, y)
	ae = bR
	goto r
U:
	*I(p.Add(a, k[2])) = aN + 1
	ce = Fn9550(m, 17706348)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = l1
	aP = b0
	goto W
V:
	ca = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < cb {
		goto au
	}
	cc = *I(p.Add(a, u(z)))
	cd = *I(p.Add(a, v(u(z))+8))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
au:
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn24829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, c, Q, k, as, R, n, at, au, av, aw, ax, ay, az, s, aA i
	var T, aB, U, q, V, o, g, aC, aD, x, W, aE, aF, aG, X, Y i
	var aH, aI, aJ, aK, aL, aM, aN, aO, Z, aa, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, f, aZ, a0, a1, ab, ac, a2, a3, ad, a4, a5, y i
	var ae, a6, a7, t, a8, a9, ba, af, bb, bc, bd, be, ag, bf, bg, bh i
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ah, bt, bu, bv, bw i
	var bx, ai, by, bz, bA, bB, bC, bD, bE, bF, bG, aj, bH, bI, ak, r i
	var bJ, al, bK, bL, bM, bN, bO, e, bP, bQ, bR, z, bS, bT, bU, bV i
	var bW, A, bX, bY, bZ, am, d, b0, b1, b2, C, b3, b4, b5, D, w i
	var b6, b7, E, b8, b9, an, ca, cb, cc, cd, ce, cf, cg, F, ch, ci i
	var ao, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx i
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN i
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 i
	var c4, c5, c6, c7, c8, c9, da, ap, db, dc, dd, de, df, dg, dh, di i
	var dj, dk, dl, dm, dn, do, dp i
	var dq, dr, ds, dt, du, dv, dw, dx, dy, aq, dz, dA, G, dB, K, l j
	var dC, dD, L, dE, dF, dG, dH, dI, dJ, dK, dL, N, dM, O, dN, P j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aM, bi, bm, bw, bA, bC, bH, cp, cr, cB, cE, c0, c2, c9, dd
	_ = df
	ar = m.G0
	c = ar - 736
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	Q = 0
	k = Fn17578(m, l0+16, Q, 1024, Q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto l
	}
	R = 0
	n = Fn17578(m, l0+80, R, 1024, R)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = 16842752
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if au < 0 {
		goto w
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4))) = av
	dq = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 8))) = dq
x:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 731, 1))))
	aA = base.B2i32(s < 0)
	if s < 0 {
		goto y
	}
	T = s
z:
	aB = *I(p.Add(a, v(u(c))+720))
	if s < 0 {
		goto A
	}
	U = c + 720
B:
	q = T
C:
	if q != 0 {
		goto D
	}
	o = 0
n:
	g = Fn7955(m, c+708, c+720, o, -1, c+504)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto o
	}
	aD = *I(p.Add(a, v(u(c))+724))
	x = i(*S(p.Add(a, v(u(c))+731)))
	if x < 0 {
		goto E
	}
	W = x
F:
	if u(o) <= u(W) {
		goto G
	}
	Fn15192(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 9687684, 4)))
	*I(p.Add(a, u(f))) = ap
	db = *I(p.Add(a, base.MemoryEA(m, v(u(ap+-12)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, 12, 9687684, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+db)), 0, 4))) = dc
	dd = Fn8158(m, f+8)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	df = Fn8075(m, f+108)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	dh = i(*S(p.Add(a, v(u(c))+707)))
	if -1 < dh {
		goto H
	}
	di = *I(p.Add(a, v(u(c))+696))
	dj = *I(p.Add(a, v(u(c))+704))
	Fn9018(m, di, dj&2147483647)
	a = m.M
H:
	dk = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < dk {
		goto I
	}
	dl = *I(p.Add(a, u(g)))
	dm = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, dl, dm&2147483647)
	a = m.M
I:
	dn = i(*S(p.Add(a, v(u(c))+731)))
	if -1 < dn {
		goto J
	}
	do = *I(p.Add(a, v(u(c))+720))
	dp = *I(p.Add(a, v(u(c))+728))
	Fn9018(m, do, dp&2147483647)
	a = m.M
J:
	m.G0 = c + 736
	return l0
f:
	c9 = Fn24846(m, c+496)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto c
	}
	goto p
q:
	c8 = 1
	*B(p.Add(a, v(u(l0))+145)) = b(c8)
	goto f
K:
	c0 = Fn24845(m, c+16)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto c
	}
	c2 = Fn17294(m, w)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if c4 == 0 {
		goto L
	}
	P = 0
	*J(p.Add(a, u(d))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = P
L:
	Fn17598(m, d)
	a = m.M
	Fn17563(m, d+32)
	a = m.M
	c5 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < c5 {
		goto M
	}
	c6 = *I(p.Add(a, u(e)))
	c7 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, c6, c7&2147483647)
	a = m.M
M:
	Fn9016(m, r)
	a = m.M
	if cm == 0 {
		goto f
	}
	goto q
l:
	cW = i(m.ExcTag)
	dN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < cX {
		goto N
	}
	cY = *I(p.Add(a, u(l0)))
	cZ = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, cY, cZ&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dN)
		m.ExcPending = 1
	}
c:
	return 0
m:
	cU = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	if cV == 0 {
		goto O
	}
	O = 0
	*J(p.Add(a, u(k))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = O
O:
	Fn17598(m, k)
	a = m.M
	Fn17563(m, k+32)
	a = m.M
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto l
r:
	cS = i(m.ExcTag)
	dL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	if cT == 0 {
		goto P
	}
	N = 0
	*J(p.Add(a, u(n))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = N
P:
	Fn17598(m, n)
	a = m.M
	Fn17563(m, n+32)
	a = m.M
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(dL)
		m.ExcPending = 1
	}
	goto m
w:
	aw = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, c+720, aw, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto r
	}
	goto x
y:
	T = az
	goto z
A:
	U = aB
	goto B
Q:
	o = q
	goto n
D:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+-1+q)), 0, 1))))
	if V == 92 {
		o = q
		goto n
	}
	if V != 47 {
		q = q + -1
		goto C
	}
	goto Q
o:
	cO = i(m.ExcTag)
	dK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 731, 1))))
	if -1 < cP {
		goto R
	}
	cQ = *I(p.Add(a, v(u(c))+720))
	cR = *I(p.Add(a, v(u(c))+728))
	Fn9018(m, cQ, cR&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(dK)
		m.ExcPending = 1
	}
	goto r
i:
	cK = i(m.ExcTag)
	dJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < cL {
		goto S
	}
	cM = *I(p.Add(a, u(g)))
	cN = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cM, cN&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(dJ)
		m.ExcPending = 1
	}
	goto o
G:
	if -1 < x {
		goto T
	}
	*I(p.Add(a, v(u(c))+724)) = o
	aF = *I(p.Add(a, v(u(c))+720))
	X = aF
U:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X+o)), 0, 1))) = b(Y)
	aH = i(*S(p.Add(a, v(u(c))+731)))
	if aH < Y {
		goto V
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c+728)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+704)), 0, 4))) = aI
	dr = *J(p.Add(a, v(u(c))+720))
	*J(p.Add(a, v(u(c))+696)) = dr
W:
	aM = Fn7953(m, g, 23660, 3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if Z < 0 {
		goto X
	}
	aa = Z
Y:
	if aa != 0 {
		goto Z
	}
	Fn21406(m, c+504, c+696, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < aQ {
		goto aa
	}
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
aa:
	ds = *J(p.Add(a, v(u(c))+504))
	*J(p.Add(a, u(l0))) = ds
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = aT
ab:
	f = Fn24841(m, c+504, l0, 14)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if a0 == 0 {
		goto p
	}
	a1 = 1
	*B(p.Add(a, v(u(l0))+144)) = b(a1)
	ab = 9687832
	*I(p.Add(a, v(u(c))+296)) = ab
	*I(p.Add(a, v(u(c))+324)) = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 4, 9687840, 4)))
	*I(p.Add(a, v(u(c))+192)) = ac
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac+-12)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, 8, 9687840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192+a2)), 0, 4))) = a3
	ad = c + 296
	a4 = *I(p.Add(a, v(u(c))+192))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+-12)), 0, 4)))
	y = c + 192 + a5
	ae = c + 196
	Fn8070(m, y, ae)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto s
	}
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 80, 1))) = b(a7)
	*J(p.Add(a, v(u(y))+72)) = -4294967296
	*I(p.Add(a, v(u(c))+296)) = ab
	*I(p.Add(a, v(u(c))+192)) = 9687812
	t = Fn8157(m, ae)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto j
	}
	a9 = *I(p.Add(a, u(l0)))
	ba = i(*S(p.Add(a, v(u(l0))+11)))
	if ba < 0 {
		goto ac
	}
	af = l0
ad:
	bb = Fn8152(m, t, af, 17)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto t
	}
	if bb != 0 {
		goto ae
	}
	bd = *I(p.Add(a, v(u(c))+192))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd+-12)), 0, 4)))
	ag = c + 192 + be
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	Fn8069(m, ag, bf|4)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto t
	}
ae:
	bo = *I(p.Add(a, v(u(c))+260))
	*B(p.Add(a, v(u(l0))+147)) = b(base.B2i32(bo == 0))
	bp = Fn8160(m, t)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto u
	}
	if bp != 0 {
		goto af
	}
	br = *I(p.Add(a, v(u(c))+192))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+-12)), 0, 4)))
	ah = c + 192 + bs
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	Fn8069(m, ah, bt|4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto u
	}
af:
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 9687840, 4)))
	*I(p.Add(a, v(u(c))+192)) = ai
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ai+-12)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, 12, 9687840, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+192+by)), 0, 4))) = bz
	bA = Fn8158(m, t)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn8075(m, ad)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+500)) = f
	bE = 0
	*B(p.Add(a, v(u(c))+496)) = b(bE)
	Fn8104(m, c+480, f)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto g
	}
	dy = *J(p.Add(a, v(u(c))+488))
	if dy < 1 {
		goto q
	}
	bG = 0
	*B(p.Add(a, v(u(l0))+146)) = b(bG)
	aj = c + 472
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = aq
	*J(p.Add(a, v(u(c))+464)) = aq
	dz = *J(p.Add(a, u(aj)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = dz
	dA = *J(p.Add(a, v(u(c))+464))
	*J(p.Add(a, u(c))) = dA
	bH = Fn8105(m, f, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto g
	}
	ak = *I(p.Add(a, v(u(c))+488))
	r = Fn9015(m, ak, 9685386)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto g
	}
	if r == 0 {
		goto f
	}
	al = Fn8103(m, f, r, ak)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto k
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL+-12)), 0, 4)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(al+bM)), 16, 1))))
	if bN&5 != 0 {
		goto d
	}
	bO = *I(p.Add(a, v(u(c))+488))
	e = Fn9782(m, c+452, r, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto k
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if bR < 0 {
		goto ag
	}
	z = e
ah:
	*I(p.Add(a, v(u(c))+196)) = z
	*I(p.Add(a, v(u(c))+192)) = z
	bS = Fn24843(m, n, c+192)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto h
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 56, 4)))
	if bU != 0 {
		goto v
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if bW < 0 {
		goto ai
	}
	A = l3
aj:
	*I(p.Add(a, v(u(c))+196)) = A
	*I(p.Add(a, v(u(c))+192)) = A
	bX = Fn24843(m, k, c+192)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto h
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 56, 4)))
	if bZ != 0 {
		goto v
	}
	am = 0
	d = Fn17578(m, c+384, am, 1024, am)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto h
	}
	b1 = *I(p.Add(a, u(e)))
	b2 = i(*S(p.Add(a, v(u(e))+11)))
	if b2 < 0 {
		goto ak
	}
	C = e
al:
	*I(p.Add(a, v(u(c))+196)) = C
	*I(p.Add(a, v(u(c))+192)) = C
	b3 = Fn24843(m, d, c+192)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto e
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 56, 4)))
	if b5 != 0 {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = G
	*J(p.Add(a, v(u(c))+16)) = G
	*J(p.Add(a, v(u(c))+184)) = 4
	D = 0
	w = Fn17599(m, c+192, k, D, 0, D, D, c+16, c+184)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto an
	}
	F = c + 16
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if ch == 0 {
		goto ao
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	Fn9058(m, ci)
	a = m.M
ao:
	ao = *I(p.Add(a, v(u(F))+4))
	if ao == 0 {
		goto ap
	}
	Fn9018(m, ao, 1)
	a = m.M
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 4))) = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = 4398046511104
	*J(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 8))) = 1099511627776
	*J(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 8))) = l
	*I(p.Add(a, v(u(c))+24)) = 10738252
	*I(p.Add(a, v(u(c))+20)) = 10738224
	*I(p.Add(a, v(u(c))+16)) = 10738008
	*J(p.Add(a, v(u(c))+36)) = l
	*J(p.Add(a, v(u(c))+68)) = l
	*J(p.Add(a, v(u(c))+92)) = l
	cj = 3
	*H(p.Add(a, v(u(c))+118)) = h(cj)
	*I(p.Add(a, v(u(c))+28)) = w
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	*I(p.Add(a, v(u(c))+32)) = ck
	base.MemoryFill(m, c+120, i(0), i(48))
	*J(p.Add(a, v(u(c))+172)) = 0
	cl = 1
	*B(p.Add(a, v(u(c))+168)) = b(cl)
	cm = Fn24844(m, d, c+16)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto aq
	}
	goto K
E:
	W = aD
	goto F
T:
	aG = o & 127
	*B(p.Add(a, v(u(c))+731)) = b(aG)
	X = c + 720
	goto U
V:
	aJ = *I(p.Add(a, v(u(c))+720))
	aK = *I(p.Add(a, v(u(c))+724))
	Fn7948(m, c+696, aJ, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto i
	}
	goto W
b:
	cG = i(m.ExcTag)
	dI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 707, 1))))
	if -1 < cH {
		goto ar
	}
	cI = *I(p.Add(a, v(u(c))+696))
	cJ = *I(p.Add(a, v(u(c))+704))
	Fn9018(m, cI, cJ&2147483647)
	a = m.M
ar:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(dI)
		m.ExcPending = 1
	}
	goto i
Z:
	Fn21406(m, c+504, l2, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < aV {
		goto as
	}
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
as:
	dt = *J(p.Add(a, v(u(c))+504))
	*J(p.Add(a, u(l0))) = dt
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = aY
	goto ab
X:
	aa = aO
	goto Y
a:
	cD = i(m.ExcTag)
	dH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cE = Fn24847(m, f)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(dH)
		m.ExcPending = 1
	}
	goto b
s:
	bl = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = Fn8075(m, ad)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	goto a
j:
	bk = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto s
t:
	bh = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = Fn8158(m, t)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto j
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto j
ac:
	af = a9
	goto ad
u:
	bv = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = Fn24842(m, c+192)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	goto a
g:
	cA = i(m.ExcTag)
	dG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cB = Fn24846(m, c+496)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	{
		m.ExcTag = u(cA)
		m.ExcVals[0] = v(dG)
		m.ExcPending = 1
	}
	goto a
k:
	cz = i(m.ExcTag)
	dF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, r)
	a = m.M
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(dF)
		m.ExcPending = 1
	}
	goto g
h:
	cv = i(m.ExcTag)
	dE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < cw {
		goto at
	}
	cx = *I(p.Add(a, u(e)))
	cy = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
at:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(dE)
		m.ExcPending = 1
	}
	goto k
e:
	ct = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if cu == 0 {
		goto au
	}
	L = 0
	*J(p.Add(a, u(d))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = L
au:
	Fn17598(m, d)
	a = m.M
	Fn17563(m, d+32)
	a = m.M
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto h
d:
	Fn9016(m, r)
	a = m.M
	goto f
ag:
	z = bQ
	goto ah
v:
	ce = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < ce {
		goto d
	}
	cf = *I(p.Add(a, u(e)))
	cg = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
	goto d
ai:
	A = bV
	goto aj
ak:
	C = b1
	goto al
am:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if ca == 0 {
		goto av
	}
	K = 0
	*J(p.Add(a, u(d))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = K
av:
	Fn17598(m, d)
	a = m.M
	Fn17563(m, d+32)
	a = m.M
	cb = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < cb {
		goto d
	}
	cc = *I(p.Add(a, u(e)))
	cd = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
	goto d
an:
	b7 = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = c + 16
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if b8 == 0 {
		goto aw
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	Fn9058(m, b9)
	a = m.M
aw:
	an = *I(p.Add(a, v(u(E))+4))
	if an == 0 {
		goto ax
	}
	Fn9018(m, an, 1)
	a = m.M
ax:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	goto e
aq:
	co = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cp = Fn24845(m, c+16)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto e
	}
	cr = Fn17294(m, w)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto e
	}
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	goto e
}
func Fn26343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cl, c, a6, a7, a8, cm, a9, cn, ba, R, S, T, co, bb, U, bc i
	var cp, C, cq, cr, V, A, cs, ct, e, h, cu, cv, W, bd, cw, X i
	var be, cx, Y, bf, D, bg, Z, bh, aa, cy, ab, ac, cz, ad, ae, cA i
	var cB, cC, cD, cE, cF, cG, cH, l, cI, cJ, af, bi, cK, ag, bj, cL i
	var ah, bk, E, bl, ai, bm, aj, cM, ak, al, cN, am, an, cO, cP, cQ i
	var cR, cS, cT, ao, bn, cU, cV, n, cW, cX, ap, bo, cY, aq, bp, cZ i
	var ar, bq, F, br, as, bs, at, c0, au, av, c1, aw, ax, c2, c3, c4 i
	var c5, c6, c7, c8, c9, bt, ay, x, o, da, db, az, bu, dc, aA, bv i
	var dd, aB, bw, G, bx, aC, by, aD, de, aE, aF, df, aG, aH, dg, dh i
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aI, H, dt, aJ, bz i
	var aK, d, bA, du, bB, dv, bC, dw, bD, dx, f, aL, bE, bF, bG, bH i
	var bI, dy, dz, t, y, dA, dB, dC, dD, aM, bJ, bK, aN, dE, dF, dG i
	var bL, q, bM, dH, aO, dI, K, L, aP, bN, bO, bP, bQ, bR, dJ, dK i
	var dL, dM, dN, N, dO, dP, bS, bT, dQ, dR, g, aQ, bU, bV, bW, bX i
	var bY, dS, dT, w, z, dU, dV, O, bZ, aR, b0, b1, b2, P, aS, b3 i
	var aT, aU, b4, b5, b6, b7, b8, b9, dW, ca, cb, dX, dY, dZ, d0, d1 i
	var cc, cd, ce, d2, d3, d4, r, d5, d6, aV, cf, d7, aW, cg, d8, aX i
	var ch, Q, ci, aY, cj, aZ, d9, a0, a1, ea, a2, a3, eb, ec, ed, ee i
	var ef, eg, eh, ei, ej, ek, el, ck, em, en, eo, a4, a5, ep, eq, er i
	var es, et, s i
	var eu, ev, ew, ex, ey j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cE, cP, cS, c3, c6, dh, dk, dC, dM, ec, ef, ei, ek, en, eq
	_ = es
	cl = m.G0
	c = cl - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = l3
	*J(p.Add(a, v(u(c))+112)) = 0
	a6 = 1
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 1))))
	if a7 != a6 {
		goto s
	}
	a8 = *I(p.Add(a, u(l4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ba = cm
	R = base.B2i32(u(a8+-4) < 4294967294)
	S = a8
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4))) = S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 44, 4)))
	if T == 0 {
		C = 3
		goto d
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if co == 0 {
		C = 3
		goto d
	}
	bb = 3
	U = T + 4
u:
	bc = bb + 2
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if cp != 0 {
		bb = bc
		U = U + 4
		goto u
	}
	C = bc
d:
	if R|base.B2i32(3 < u(C)) != 0 {
		goto v
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if cq < 2 {
		ay = S
		x = 0
		goto c
	}
v:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	V = *I(p.Add(a, v(u(l0))+4))
	A = C * 72
	if u(cr-V) < u(A) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+4)) = V + A
	e = V
x:
	if e != 0 {
		goto y
	}
	h = Fn9626(m, c+96)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	W = 0
	bd = Fn64572(m, cv, 65536, W, W)
	a = m.M
	if bd == W {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = 1
z:
	cw = *I(p.Add(a, u(h)))
	X = 0
	be = Fn64572(m, cw, 2, X, X)
	a = m.M
	if be == X {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8))) = 10744
A:
	cx = *I(p.Add(a, u(h)))
	Y = 0
	bf = Fn64572(m, cx, 128, Y, Y)
	a = m.M
	if bf == Y {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8))) = 3542
B:
	D = 30
C:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(k[3]))), 0, 1))))
	if bg == 47 {
		goto e
	}
	if bg == 92 {
		goto e
	}
	Z = -1
	bh = D + Z
	if bh != Z {
		D = bh
		goto C
	}
	aa = Z
D:
	cy = *I(p.Add(a, u(h)))
	ab = 0
	ac = Fn64572(m, cy, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 29 - aa
	*I(p.Add(a, u(ac))) = aa + 511114
E:
	cz = *I(p.Add(a, u(h)))
	ad = 0
	ae = Fn64572(m, cz, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 19
	*I(p.Add(a, u(ae))) = 124870
F:
	cA = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(c))) = cA
	cB = Fn9627(m, h, 10744, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto G
	}
	es = Fn9629(m, h)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	s = -1
b:
	m.G0 = c + 128
	return s
s:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 52, 4)))
	ba = a9
	R = a6
	S = i(u(cn^-1)>>3) & 1
	goto t
H:
	eq = Fn9629(m, l)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	s = -1
	goto b
f:
	if a5 == 0 {
		s = a4
		goto b
	}
	Fn52369(m, a5, 14949)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	s = a4
	goto b
I:
	en = Fn9629(m, n)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	a4 = bn
	a5 = e
	goto f
c:
	if ay != 0 {
		goto J
	}
	o = Fn9626(m, c+96)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	az = 0
	bu = Fn64572(m, db, 65536, az, az)
	a = m.M
	if bu == az {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8))) = 3
K:
	dc = *I(p.Add(a, u(o)))
	aA = 0
	bv = Fn64572(m, dc, 2, aA, aA)
	a = m.M
	if bv == aA {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = 10747
L:
	dd = *I(p.Add(a, u(o)))
	aB = 0
	bw = Fn64572(m, dd, 128, aB, aB)
	a = m.M
	if bw == aB {
		goto M
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8))) = 3590
M:
	G = 30
N:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+i(k[3]))), 0, 1))))
	if bx == 47 {
		goto g
	}
	if bx == 92 {
		goto g
	}
	aC = -1
	by = G + aC
	if by != aC {
		G = by
		goto N
	}
	aD = aC
O:
	de = *I(p.Add(a, u(o)))
	aE = 0
	aF = Fn64572(m, de, 64, aE, aE)
	a = m.M
	if aF == aE {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4))) = 29 - aD
	*I(p.Add(a, u(aF))) = aD + 511114
P:
	df = *I(p.Add(a, u(o)))
	aG = 0
	aH = Fn64572(m, df, 256, aG, aG)
	a = m.M
	if aH == aG {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4))) = 19
	*I(p.Add(a, u(aH))) = 124870
Q:
	dg = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+16)) = dg
	dh = Fn9627(m, o, 10747, c+16)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto R
	}
	ek = Fn9629(m, o)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ck = 1
	if x == 0 {
		s = ck
		goto b
	}
	Fn52369(m, x, 14949)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	s = ck
	goto b
w:
	cs = Fn52150(m, l0, A)
	a = m.M
	ct = m.ExcPending
	if ct == 0 {
		e = cs
		goto x
	}
a:
	return 0
y:
	if A == 0 {
		goto S
	}
	base.MemoryFill(m, e, i(0), A)
S:
	cG = Fn26345(m, l0, l1, e)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto T
	}
	l = Fn9626(m, c+96)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	af = 0
	bi = Fn64572(m, cJ, 65536, af, af)
	a = m.M
	if bi == af {
		goto U
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8))) = 1
U:
	cK = *I(p.Add(a, u(l)))
	ag = 0
	bj = Fn64572(m, cK, 2, ag, ag)
	a = m.M
	if bj == ag {
		goto V
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = 10745
V:
	cL = *I(p.Add(a, u(l)))
	ah = 0
	bk = Fn64572(m, cL, 128, ah, ah)
	a = m.M
	if bk == ah {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = 3548
W:
	E = 30
X:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(k[3]))), 0, 1))))
	if bl == 47 {
		goto h
	}
	if bl == 92 {
		goto h
	}
	ai = -1
	bm = E + ai
	if bm != ai {
		E = bm
		goto X
	}
	aj = ai
Y:
	cM = *I(p.Add(a, u(l)))
	ak = 0
	al = Fn64572(m, cM, 64, ak, ak)
	a = m.M
	if al == ak {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4))) = 29 - aj
	*I(p.Add(a, u(al))) = aj + 511114
Z:
	cN = *I(p.Add(a, u(l)))
	am = 0
	an = Fn64572(m, cN, 256, am, am)
	a = m.M
	if an == am {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = 19
	*I(p.Add(a, u(an))) = 124870
aa:
	cO = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+80)) = cO
	cP = Fn9627(m, l, 10745, c+80)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto ab
	}
	goto H
e:
	aa = D
	goto D
G:
	cD = i(m.ExcTag)
	eu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cE = Fn9629(m, h)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(eu)
		m.ExcPending = 1
	}
	goto a
T:
	ao = 0
	bn = Fn52367(m, l2, c+124, e, 14948, ao, ao, ao)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = cV + 1
	if bn == 0 {
		goto ac
	}
	n = Fn9626(m, c+96)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ap = 0
	bo = Fn64572(m, cX, 65536, ap, ap)
	a = m.M
	if bo == ap {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 8))) = 1
ad:
	cY = *I(p.Add(a, u(n)))
	aq = 0
	bp = Fn64572(m, cY, 2, aq, aq)
	a = m.M
	if bp == aq {
		goto ae
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 8))) = 10746
ae:
	cZ = *I(p.Add(a, u(n)))
	ar = 0
	bq = Fn64572(m, cZ, 128, ar, ar)
	a = m.M
	if bq == ar {
		goto af
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 8))) = 3556
af:
	F = 30
ag:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[3]))), 0, 1))))
	if br == 47 {
		goto i
	}
	if br == 92 {
		goto i
	}
	as = -1
	bs = F + as
	if bs != as {
		F = bs
		goto ag
	}
	at = as
ah:
	c0 = *I(p.Add(a, u(n)))
	au = 0
	av = Fn64572(m, c0, 64, au, au)
	a = m.M
	if av == au {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = 29 - at
	*I(p.Add(a, u(av))) = at + 511114
ai:
	c1 = *I(p.Add(a, u(n)))
	aw = 0
	ax = Fn64572(m, c1, 256, aw, aw)
	a = m.M
	if ax == aw {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4))) = 19
	*I(p.Add(a, u(ax))) = 124870
aj:
	c2 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+64)) = c2
	c3 = Fn9627(m, n, 10746, c+64)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto ak
	}
	goto I
h:
	aj = E
	goto Y
ab:
	cR = i(m.ExcTag)
	ev = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cS = Fn9629(m, l)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(ev)
		m.ExcPending = 1
	}
	goto a
ac:
	if a7 != 0 {
		goto al
	}
	if R^1 == 0 {
		goto am
	}
al:
	c8 = *I(p.Add(a, v(u(l1))+72))
	ay = c8
	x = e
	goto c
i:
	at = F
	goto ah
ak:
	c5 = i(m.ExcTag)
	ew = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c6 = Fn9629(m, n)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c5)
		m.ExcVals[0] = v(ew)
		m.ExcPending = 1
	}
	goto a
am:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 4)))
	*I(p.Add(a, v(u(l1))+72)) = bt
	ay = bt
	x = e
	goto c
J:
	dm = *I(p.Add(a, u(l1)))
	dn = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 32, 4)))
	dp = m.T0[do].(func(*base.Module, i, i, i) i)(m, 15078284, dm, 825880)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		goto an
	}
	aI = 3
	H = 534597
ao:
	dt = *I(p.Add(a, v(u(l1))+8))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 44, 4)))
	if aJ == 0 {
		goto j
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if bz == 0 {
		goto j
	}
	aK = aJ
	d = bz
ap:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if bA&1024 != 0 {
		goto k
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bB = Fn26422(m, H, du, bA)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if bB == 0 {
		goto aq
	}
	bC = Fn26347(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if bC == 0 {
		goto l
	}
	bD = bB + 13
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, u(d)))
	aL = 1
	bE = 2
	if f&256 != 0 {
		goto ar
	}
	bF = aL
as:
	bG = 0
	if f&8192 != 0 {
		goto at
	}
	bH = 2
au:
	if f&4096 != 0 {
		goto av
	}
	bI = bH
aw:
	dy = Fn26388(m, d)
	a = m.M
	dz = Fn26389(m, d)
	a = m.M
	t = 0
	y = Fn22953(m, bC, c+112, bD, dx, i(u(f)>>6)&4096|f<<(uint(aL)%32)&1024|i(u(f)>>(uint(aL)%32))&65536|i(u(f)>>(uint(bE)%32))&131072|bF, bG, f<<20>>31, bI, dy, base.I64_extend_i32_s(dz), t, t, f<<17>>31&14971, t, t, 2, t, t)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 968, 4))) = d
	*I(p.Add(a, v(u(y))+964)) = t
	*I(p.Add(a, u(y))) = 10809624
	dA = 1
	*B(p.Add(a, v(u(y))+960)) = b(dA)
	dB = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = bD
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 972, 4))) = dB
	O = y
m:
	*I(p.Add(a, v(u(c))+96)) = x
	bZ = *I(p.Add(a, v(u(d))+4))
	aR = Fn9478(m, bZ)
	a = m.M
	b0 = c + 96
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	if b2 == 0 {
		goto n
	}
	P = b1
	aS = b2
ax:
	if aR == 0 {
		goto ay
	}
	b3 = aR
	aT = aS
	aU = bZ
az:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	if b4 == 45 {
		goto aA
	}
	b5 = b4
aB:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if b6 == 45 {
		goto aC
	}
	b7 = b6
aD:
	if b5 != b7 {
		goto o
	}
	b8 = 1
	b9 = b3 + -1
	if b9 != 0 {
		b3 = b9
		aT = aT + b8
		aU = aU + b8
		goto az
	}
ay:
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS+aR)), 0, 1))))
	if dW != 0 {
		goto o
	}
	*I(p.Add(a, u(b0))) = P
	cb = 1
aE:
	if cb == 0 {
		goto k
	}
	dX = *I(p.Add(a, v(u(c))+96))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 56, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 36, 4)))
	m.T0[d0].(func(*base.Module, i, i))(m, O, dY)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
k:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	if cc != 0 {
		aK = aK + 4
		d = cc
		goto ap
	}
j:
	cd = *I(p.Add(a, v(u(c))+112))
	if cd != 0 {
		goto aF
	}
	s = 0
	goto b
g:
	aD = G
	goto O
R:
	dj = i(m.ExcTag)
	ex = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dk = Fn9629(m, o)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	{
		m.ExcTag = u(dj)
		m.ExcVals[0] = v(ex)
		m.ExcPending = 1
	}
	goto a
an:
	dr = *I(p.Add(a, v(u(l1))+4))
	ds = *I(p.Add(a, u(l1)))
	aI = dr
	H = ds
	goto ao
l:
	O = 0
	goto m
aq:
	dC = 0
	dD = *I(p.Add(a, base.MemoryEA(m, 0, 17906060, 4)))
	aM = *I(p.Add(a, k[4]))
	bJ = *I(p.Add(a, v(u(d))+4))
	bK = Fn9478(m, bJ)
	a = m.M
	aN = (aI + 9 + bK) & -8
	if u(dD-aM) < u(aN) {
		goto aG
	}
	*I(p.Add(a, k[4])) = aM + aN
	bL = bJ
	q = aM
aH:
	bM = 0
	*I(p.Add(a, v(u(c))+56)) = bM
	*I(p.Add(a, v(u(c))+52)) = bL
	*I(p.Add(a, v(u(c))+48)) = 1409390
	dH = m.G0
	aO = dH - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4))) = c + 48
	if H == bM {
		bR = q
		goto p
	}
	dI = *I(p.Add(a, v(u(aO))+12))
	K = q
	L = H
	aP = dI
q:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(bN)
	if bN == 0 {
		goto aI
	}
	bO = 1
	K = K + bO
	L = L + bO
	goto q
ar:
	bF = bE
	goto as
at:
	bH = 1
	goto au
av:
	bI = bG
	goto aw
aG:
	dE = Fn52150(m, 17906052, aN)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *I(p.Add(a, v(u(d))+4))
	bL = dG
	q = dE
	goto aH
aJ:
	dK = *I(p.Add(a, base.MemoryEA(m, 108, 15078284, 4)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 48, 4)))
	dM = m.T0[dL].(func(*base.Module, i, i) i)(m, 15078284, q)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	N = q
aK:
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if dO != 45 {
		goto aL
	}
	dP = 95
	*B(p.Add(a, u(N))) = b(dP)
aL:
	bS = N + 1
	if u(bS) <= u(q+bK+aI+1) {
		N = bS
		goto aK
	}
	bT = Fn26347(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bT == 0 {
		goto l
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, u(d)))
	aQ = 1
	bU = 2
	if g&256 != 0 {
		goto aM
	}
	bV = aQ
aN:
	bW = 0
	if g&8192 != 0 {
		goto aO
	}
	bX = 2
aP:
	if g&4096 != 0 {
		goto aQ
	}
	bY = bX
aR:
	dS = Fn26388(m, d)
	a = m.M
	dT = Fn26389(m, d)
	a = m.M
	w = 0
	z = Fn22953(m, bT, c+112, q, dR, i(u(g)>>6)&4096|g<<(uint(aQ)%32)&1024|i(u(g)>>(uint(aQ)%32))&65536|i(u(g)>>(uint(bU)%32))&131072|bV, bW, g<<20>>31, bY, dS, base.I64_extend_i32_s(dT), w, w, g<<17>>31&14971, w, w, 2, w, w)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 968, 4))) = d
	*I(p.Add(a, v(u(z))+964)) = w
	*I(p.Add(a, u(z))) = 10809624
	dU = 1
	*B(p.Add(a, v(u(z))+960)) = b(dU)
	dV = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 972, 4))) = dV
	O = z
	goto m
p:
	dJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 1))) = b(dJ)
	goto aJ
aS:
	bR = K
	goto p
aI:
	bP = aP + 4
	*I(p.Add(a, v(u(aO))+12)) = bP
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if bQ != 0 {
		L = bQ
		aP = bP
		goto q
	}
	goto aS
aM:
	bV = bU
	goto aN
aO:
	bX = 1
	goto aP
aQ:
	bY = bW
	goto aR
n:
	cb = 0
	goto aE
o:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	if ca != 0 {
		P = P + 72
		aS = ca
		goto ax
	}
	goto n
aA:
	b5 = 95
	goto aB
aC:
	b7 = 95
	goto aD
aF:
	ce = 0
	d2 = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(d2)), 4, 4))) = ce
	d3 = Fn22979(m, cd)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		goto aT
	}
	r = Fn9626(m, c+96)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aV = 0
	cf = Fn64572(m, d6, 65536, aV, aV)
	a = m.M
	if cf == aV {
		goto aU
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 8))) = 1
aU:
	d7 = *I(p.Add(a, u(r)))
	aW = 0
	cg = Fn64572(m, d7, 2, aW, aW)
	a = m.M
	if cg == aW {
		goto aV
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 8))) = 10748
aV:
	d8 = *I(p.Add(a, u(r)))
	aX = 0
	ch = Fn64572(m, d8, 128, aX, aX)
	a = m.M
	if ch == aX {
		goto aW
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8))) = 3625
aW:
	Q = 30
aX:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[3]))), 0, 1))))
	if ci == 47 {
		goto r
	}
	if ci == 92 {
		goto r
	}
	aY = -1
	cj = Q + aY
	if cj != aY {
		Q = cj
		goto aX
	}
	aZ = aY
aY:
	d9 = *I(p.Add(a, u(r)))
	a0 = 0
	a1 = Fn64572(m, d9, 64, a0, a0)
	a = m.M
	if a1 == a0 {
		goto aZ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4))) = 29 - aZ
	*I(p.Add(a, u(a1))) = aZ + 511114
aZ:
	ea = *I(p.Add(a, u(r)))
	a2 = 0
	a3 = Fn64572(m, ea, 256, a2, a2)
	a = m.M
	if a3 == a2 {
		goto a0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4))) = 19
	*I(p.Add(a, u(a3))) = 124870
a0:
	eb = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(c))+32)) = eb
	ec = Fn9627(m, r, 10748, c+32)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a1
	}
	ei = Fn9629(m, r)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	a4 = 1
	a5 = x
	goto f
aT:
	eh = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, v(u(l1))+68)) = eh
	s = ce
	goto b
r:
	aZ = Q
	goto aY
a1:
	ee = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ef = Fn9629(m, r)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	{
		m.ExcTag = u(ee)
		m.ExcVals[0] = v(ey)
		m.ExcPending = 1
	}
	goto a
}
func Fn26539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, bz, c, bA, ay, z, az, bB, bC, aA, bD, bE, bF, ab, aB, bG i
	var bH, A, aC, bI, bJ, bK, aD, aE, ac, bL, bM, aF, bN, bO, aG, aH i
	var bP, aI, bQ, bR, ad, bS, aJ, bT, bU, C, ae, af, bV, bW, aK, bX i
	var aL, bY, bZ, b0, D, b1, E, b2, w, b3, b4, b5, b6, b7, b8, b9 i
	var ca, aM, aN, F, cb, cc, G, cd, ce, K, cf, L, cg, l, ch, aO i
	var f, aP, ci, aQ, aR, cj, ck, aS, aT, N, O, cl, cm, ag, n, cn i
	var co, cp, P, g, cq, cr, cs, ct, cu, cv, cw, cx, ah, x, Q, o i
	var cy, cz, aU, aV, cA, cB, cC, q, aW, cD, cE, cF, ai, aX, cG, aY i
	var cH, aj, ak, cI, cJ, aZ, cK, a0, cL, cM, cN, cO, cP, al, a1, r i
	var cQ, cR, a2, cS, cT, cU, R, cV, cW, cX, cY, cZ, a3, am, c0, a4 i
	var c1, c2, c3, an, c4, c5, c6, c7, a5, ao, c8, a6, c9, da, db, ap i
	var a7, dc, dd, de, df, dg, a8, a9, ba, dh, di, dj, dk, dl, dm, bb i
	var bc, bd, dn, do, dp, dq, be, aq, bf, ar, dr, ds, dt, as, bg, du i
	var dv, dw, bh, dx, y, S, at, dy, dz, dA, bi, dB, dC, dD, dE, dF i
	var dG, dH, dI, dJ, dK, bj, au, dL, dM, dN, bk, dO, dP, dQ, dR, bl i
	var k, dS, dT, dU, bm, bn, T, dV, dW, dX, dY, dZ, d0, bo, d1, av i
	var aw, d, d2, d3, d4, bp, bq, ax, d5, d6, d7, d8, d9, U, ea, eb i
	var V, ec, W, ed, ee, br, ef, bs, eg, eh, s, X, ei, Y, Z, ej i
	var aa, ek, e i
	var bt, el, em, en, bu, bv, eo, ep, eq, er, es, bw, et, bx, eu, ev j
	var ew, by, ex, ey, ez, eA j
	_, _ = dv, dP
	t = 0
	bz = m.G0
	c = bz - 176
	m.G0 = c
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if bA&8 != 0 {
		e = t
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	if ay == 0 {
		goto u
	}
	z = ay
v:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	if az == 0 {
		goto k
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 172, 4)))
	if bB != 0 {
		goto k
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 56, 1))))
	if bC != 0 {
		e = t
		goto a
	}
k:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 212, 4)))
	if aA != 0 {
		z = aA
		goto v
	}
u:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	if bD != 0 {
		e = t
		goto a
	}
	bE = *I(p.Add(a, v(u(l0))+72))
	if bE != 0 {
		e = t
		goto a
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if bF == 1 {
		e = t
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+36))
	aB = *I(p.Add(a, v(u(l0))+40))
	if ab == aB {
		ac = 0
		goto w
	}
	bG = *I(p.Add(a, v(u(l0))+32))
	bH = *I(p.Add(a, v(u(l0))+52))
	A = ab
	aC = 0
x:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bG+bH<<2+i(u(A)>>6)&67108860)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI+A&255<<2)), 0, 4)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 109, 1))))
	aD = aC + bK
	aE = A + 1
	if aB != aE {
		A = aE
		aC = aD
		goto x
	}
	ac = aD
w:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 596, 1))))
	if bL != 1 {
		goto h
	}
	bM = *I(p.Add(a, v(u(l0))+156))
	if bM != 0 {
		goto h
	}
	bt = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bt
	aF = 0
	*I(p.Add(a, v(u(c))+152)) = aF
	*J(p.Add(a, v(u(c))+144)) = bt
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 2))) = h(aF)
	*I(p.Add(a, v(u(c))+156)) = c + 160
	*I(p.Add(a, v(u(c))+168)) = l0
	bN = *I(p.Add(a, v(u(l0))+32))
	bO = *I(p.Add(a, v(u(l0))+52))
	aG = 2
	aH = ac + ab
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bN+bO<<(uint(aG)%32)+i(u(aH)>>6)&67108860)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(bP+aH&255<<(uint(aG)%32))), 0, 4)))
	*J(p.Add(a, v(u(c))+112)) = 4294967720
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 300, 4)))
	el = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+32)) = el
	ad = m.T0[bR].(func(*base.Module, i, i, i, i) i)(m, aI, c+32, 1, c+144)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto i
	}
	if ad != 0 {
		goto l
	}
	aJ = 0
	bT = *I(p.Add(a, v(u(c))+148))
	bU = *I(p.Add(a, v(u(c))+144))
	C = bU
	ae = aJ
	af = aJ
y:
	if C != bT {
		goto z
	}
	if af&1 == 0 {
		goto A
	}
	bV = *I(p.Add(a, v(u(l0))+32))
	bW = *I(p.Add(a, v(u(l0))+52))
	aK = 2
	bX = *I(p.Add(a, v(u(l0))+36))
	aL = bX + ac
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bV+bW<<(uint(aK)%32)+i(u(aL)>>6)&67108860)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY+aL&255<<(uint(aK)%32))), 0, 4)))
	if bZ != ae {
		goto l
	}
	b0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 21, 1))) = b(b0)
A:
	D = c + 144
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	Fn26602(m, b1)
	a = m.M
	E = *I(p.Add(a, u(D)))
	if E == 0 {
		goto h
	}
	*I(p.Add(a, v(u(D))+4)) = E
	b2 = *I(p.Add(a, v(u(D))+8))
	Fn9018(m, E, b2-E)
	a = m.M
h:
	l = 0
	ch = m.G0
	aO = 32
	f = ch - aO
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = l0 + aO
	Fn13902(m, f+12, f+28)
	a = m.M
	aP = *I(p.Add(a, v(u(f))+16))
	ci = *I(p.Add(a, v(u(f))+28))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 8, 4)))
	if aP == aQ {
		g = l
		goto m
	}
	aR = *I(p.Add(a, v(u(f))+12))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 20, 4)))
	aS = cj + ck<<2
	aT = *I(p.Add(a, v(u(f))+24))
	N = aP
	O = 0
B:
	if O == 0 {
		goto C
	}
	g = 0
m:
	m.G0 = f + 32
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 111, 1))))
	if cq&1 != 0 {
		e = l
		goto a
	}
	cr = *I(p.Add(a, u(g)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 116, 4)))
	ct = m.T0[cs].(func(*base.Module, i) i)(m, g)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	if ct != 2 {
		goto D
	}
	cv = *I(p.Add(a, u(g)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 188, 4)))
	en = m.T0[cw].(func(*base.Module, i) j)(m, g)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	if en < 0 {
		e = l
		goto a
	}
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l0 + 32
	ah = c + 144
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	bu = 32
	bv = base.I64_extend_i32_u(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8))) = base.I64_extend_i32_u(Q)<<(uint(bu)%64) | bv
	o = *I(p.Add(a, v(u(x))+4))
	*J(p.Add(a, u(ah))) = base.I64_extend_i32_u(o)<<(uint(bu)%64) | bv
	if o == Q {
		goto n
	}
	cy = *I(p.Add(a, u(x)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	aU = 2
	aV = cy + cz<<(uint(aU)%32)
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(aV+i(u(o)>>6)&67108860)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA+o&255<<(uint(aU)%32))), 0, 4)))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB)), 109, 1))))
	if cC != 1 {
		ai = o
		goto j
	}
	q = o + 1
E:
	if Q == q {
		goto F
	}
	aW = 1
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aV+i(u(q)>>6)&67108860)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD+q&255<<2)), 0, 4)))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(cE)), 109, 1))))
	if cF != aW {
		goto G
	}
	q = q + aW
	goto E
a:
	m.G0 = c + 176
	return e
i:
	ce = i(m.ExcTag)
	em = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = c + 144
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	Fn26602(m, cf)
	a = m.M
	L = *I(p.Add(a, u(K)))
	if L == 0 {
		goto H
	}
	*I(p.Add(a, v(u(K))+4)) = L
	cg = *I(p.Add(a, v(u(K))+8))
	Fn9018(m, L, cg-L)
	a = m.M
H:
	{
		m.ExcTag = u(ce)
		m.ExcVals[0] = v(em)
		m.ExcPending = 1
	}
c:
	return 0
l:
	F = *I(p.Add(a, v(u(c))+160))
	if F == 0 {
		goto I
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn26602(m, cb)
	a = m.M
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	Fn26602(m, cc)
	a = m.M
	Fn9018(m, F, 20)
	a = m.M
I:
	G = *I(p.Add(a, v(u(c))+144))
	if G == 0 {
		e = ad
		goto a
	}
	*I(p.Add(a, v(u(c))+148)) = G
	cd = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, G, cd-G)
	a = m.M
	e = ad
	goto a
z:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 732, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, w)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto i
	}
	if b5 == 0 {
		goto J
	}
	b7 = *I(p.Add(a, u(w)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 732, 4)))
	b9 = m.T0[b8].(func(*base.Module, i) i)(m, w)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto i
	}
	if b9 != 1 {
		aM = ae
		aN = af
		goto K
	}
J:
	aM = w
	aN = 1
K:
	C = C + 4
	ae = aM
	af = aN
	goto y
L:
	g = ag
	goto m
C:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aS+i(u(N)>>6)&67108860)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl+N&255<<2)), 0, 4)))
	if O != 0 {
		goto M
	}
	ag = cm
N:
	n = N + 1
O:
	if aT != n {
		goto P
	}
	P = aT
Q:
	*I(p.Add(a, v(u(f))+16)) = P
	if P != aQ {
		N = P
		O = ag
		goto B
	}
	goto L
M:
	ag = O
	goto N
R:
	P = n + 0
	goto Q
P:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aS+i(u(n)>>6)&67108860)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn+n&255<<2)), 0, 4)))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(co)), 109, 1))))
	if cp != 0 {
		n = n + 1
		goto O
	}
	goto R
S:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	cG = *I(p.Add(a, v(u(c))+76))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 8, 4)))
	if aX == aY {
		goto o
	}
	cH = *I(p.Add(a, v(u(c))+144))
	aj = aX
	ak = cH
T:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	aZ = 2
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cI+cJ<<(uint(aZ)%32)+i(u(aj)>>6)&67108860)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(cK+aj&255<<(uint(aZ)%32))), 0, 4)))
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+112)) = 15031
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 300, 4)))
	eo = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+24)) = eo
	cN = m.T0[cM].(func(*base.Module, i, i, i, i) i)(m, a0, c+24, 1, c+48)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto c
	}
	if cN == 0 {
		goto U
	}
	e = 0
	goto a
n:
	goto S
j:
	*I(p.Add(a, v(u(ah))+4)) = ai
	goto n
G:
	ai = q + 0
	goto j
F:
	ai = Q
	goto j
o:
	cV = *I(p.Add(a, u(g)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 188, 4)))
	ep = m.T0[cW].(func(*base.Module, i) j)(m, g)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto c
	}
	if ep&4611686018427387904 != 0 {
		e = l
		goto a
	}
	cY = *I(p.Add(a, v(u(l0))+156))
	if cY != 0 {
		goto V
	}
	cZ = i(*B(p.Add(a, v(u(l0))+596)))
	if cZ&1 == 0 {
		goto p
	}
V:
	a3 = l0 + 160
W:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	if am == 0 {
		goto p
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 188, 4)))
	eq = m.T0[c2].(func(*base.Module, i) j)(m, a4)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto c
	}
	if eq&4611686018427387904 == 0 {
		a3 = am
		goto W
	}
	e = l
	goto a
U:
	cP = *I(p.Add(a, v(u(c))+148))
	al = *I(p.Add(a, v(u(c))+144))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	r = cP + 1
X:
	if a1 != r {
		goto Y
	}
	R = a1
Z:
	*I(p.Add(a, v(u(c))+148)) = R
	if R != aY {
		aj = R
		ak = al
		goto T
	}
	goto o
aa:
	R = r
	goto Z
Y:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	a2 = 2
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cQ+cR<<(uint(a2)%32)+i(u(r)>>6)&67108860)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS+r&255<<(uint(a2)%32))), 0, 4)))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(cT)), 109, 1))))
	if cU != 0 {
		r = r + 1
		goto X
	}
	goto aa
p:
	an = *I(p.Add(a, v(u(l0))+572))
	if an == 0 {
		goto ab
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 188, 4)))
	er = m.T0[c5].(func(*base.Module, i) j)(m, an)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
	if er&4611686018427387904 != 0 {
		e = l
		goto a
	}
ab:
	c7 = *I(p.Add(a, v(u(l0))+140))
	if c7 == 0 {
		goto q
	}
	a5 = l0 + 144
ac:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if ao == 0 {
		goto q
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 188, 4)))
	es = m.T0[da].(func(*base.Module, i) j)(m, a6)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto c
	}
	if es&4611686018427387904 == 0 {
		a5 = ao
		goto ac
	}
	e = l
	goto a
q:
	ap = *I(p.Add(a, v(u(l0))+568))
	if ap == 0 {
		e = l
		goto a
	}
	bw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = bw
	a7 = 0
	*I(p.Add(a, v(u(c))+152)) = a7
	*J(p.Add(a, v(u(c))+144)) = bw
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 2))) = h(a7)
	*I(p.Add(a, v(u(c))+168)) = l0
	*I(p.Add(a, v(u(c))+156)) = c + 160
	*J(p.Add(a, v(u(c))+112)) = 4294967720
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 300, 4)))
	et = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+16)) = et
	de = m.T0[dd].(func(*base.Module, i, i, i, i) i)(m, ap, c+16, 1, c+144)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto r
	}
	if de != 0 {
		Y = 1
		goto e
	}
	dg = i(*B(p.Add(a, v(u(c))+173)))
	if dg != 0 {
		Y = 0
		goto e
	}
	bx = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = bx
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 1))) = b(a8)
	*J(p.Add(a, v(u(c))+112)) = bx
	*I(p.Add(a, v(u(c))+132)) = a8
	a9 = 1
	*B(p.Add(a, v(u(c))+136)) = b(a9)
	ba = *I(p.Add(a, v(u(l0))+568))
	*J(p.Add(a, v(u(c))+76)) = 4294967716
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 300, 4)))
	eu = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, v(u(c))+8)) = eu
	dj = m.T0[di].(func(*base.Module, i, i, i, i) i)(m, ba, c+8, 1, c+112)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto f
	}
	if dj != 0 {
		s = a9
		goto d
	}
	dl = *I(p.Add(a, v(u(c))+120))
	dm = *I(p.Add(a, v(u(c))+116))
	if dl != dm {
		s = 0
		goto d
	}
	*I(p.Add(a, v(u(c))+100)) = 14814388
	bb = 0
	*I(p.Add(a, v(u(c))+108)) = bb
	bc = c + 100
	*I(p.Add(a, v(u(c))+104)) = bc
	*I(p.Add(a, v(u(c))+92)) = bb
	*I(p.Add(a, v(u(c))+96)) = bc
	bd = *I(p.Add(a, v(u(l0))+568))
	*J(p.Add(a, v(u(c))+76)) = 4294967620
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 300, 4)))
	ev = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, u(c))) = ev
	dp = m.T0[do].(func(*base.Module, i, i, i, i) i)(m, bd, c, 3, c+92)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto f
	}
	if dp != 0 {
		goto s
	}
	be = c + 100
	aq = 0
ad:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	if ar == 0 {
		goto ae
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 188, 4)))
	ew = m.T0[ds].(func(*base.Module, i) j)(m, ar)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto f
	}
	be = bf
	aq = base.I32_wrap_i64(j(v(ew)>>62))&1 + aq
	goto ad
e:
	Z = c + 144
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	Fn26602(m, ej)
	a = m.M
	aa = *I(p.Add(a, u(Z)))
	if aa == 0 {
		goto af
	}
	*I(p.Add(a, v(u(Z))+4)) = aa
	ek = *I(p.Add(a, v(u(Z))+8))
	Fn9018(m, aa, ek-aa)
	a = m.M
af:
	e = Y
	goto a
d:
	X = *I(p.Add(a, v(u(c))+116))
	if X == 0 {
		Y = s
		goto e
	}
	*I(p.Add(a, v(u(c))+120)) = X
	ei = *I(p.Add(a, v(u(c))+124))
	Fn9018(m, X, ei-X)
	a = m.M
	Y = s
	goto e
g:
	s = 0
	goto d
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	ee = i(*B(p.Add(a, v(u(l0))+488)))
	br = 254
	ef = ee & br
	*B(p.Add(a, v(u(l0))+488)) = b(ef)
	bs = *I(p.Add(a, v(u(l0))+524))
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 56, 1))))
	eh = eg & br
	*B(p.Add(a, v(u(bs))+56)) = b(eh)
	s = ax
	goto d
r:
	eb = i(m.ExcTag)
	eA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = c + 144
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	Fn26602(m, ec)
	a = m.M
	W = *I(p.Add(a, u(V)))
	if W == 0 {
		goto ah
	}
	*I(p.Add(a, v(u(V))+4)) = W
	ed = *I(p.Add(a, v(u(V))+8))
	Fn9018(m, W, ed-W)
	a = m.M
ah:
	{
		m.ExcTag = u(eb)
		m.ExcVals[0] = v(eA)
		m.ExcPending = 1
	}
	goto c
f:
	d9 = i(m.ExcTag)
	ez = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if U == 0 {
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = U
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	Fn9018(m, U, ea-U)
	a = m.M
ai:
	{
		m.ExcTag = u(d9)
		m.ExcVals[0] = v(ez)
		m.ExcPending = 1
	}
	goto r
b:
	d6 = i(m.ExcTag)
	ey = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if d7 == 0 {
		goto aj
	}
	*I(p.Add(a, v(u(c))+56)) = 0
aj:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if d8 == 0 {
		goto ak
	}
	*I(p.Add(a, v(u(c))+84)) = 0
ak:
	{
		m.ExcTag = u(d6)
		m.ExcVals[0] = v(ey)
		m.ExcPending = 1
	}
	goto f
al:
	av = c + 64
	aw = 0
	d = Fn10072(m, bo)
	a = m.M
	d2 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(d2)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(aw)
	*B(p.Add(a, v(u(d))+104)) = b(aw)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+80)) = 1
	*I(p.Add(a, u(d))) = 9762024
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4))) = d3
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(aw)
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	*I(p.Add(a, v(u(d))+172)) = bp
	if bp != 0 {
		goto am
	}
	bq = d + 164
an:
	*I(p.Add(a, v(u(d))+168)) = bq
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = ax
	*I(p.Add(a, u(d))) = 9761284
	*I(p.Add(a, v(u(d))+188)) = 14814388
	*I(p.Add(a, v(u(d))+184)) = ax
	*I(p.Add(a, v(u(d))+192)) = d + 188
	Fn10081(m, d)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto b
	}
	goto ag
s:
	s = 1
	goto d
ae:
	if aq == 0 {
		goto g
	}
	as = 0
	*I(p.Add(a, v(u(c))+88)) = as
	by = 0
	*J(p.Add(a, v(u(c))+80)) = by
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(c))+76)) = bg
	*I(p.Add(a, v(u(c))+64)) = 14814388
	*I(p.Add(a, v(u(c))+72)) = as
	*I(p.Add(a, v(u(c))+68)) = c + 64
	*I(p.Add(a, v(u(c))+60)) = as
	*J(p.Add(a, v(u(c))+52)) = by
	*I(p.Add(a, v(u(c))+48)) = bg
	du = *I(p.Add(a, v(u(l0))+568))
	dv = Fn25243(m, du, c+48)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	bh = *I(p.Add(a, v(u(c))+52))
	dx = *I(p.Add(a, v(u(c))+56))
	y = 0
	S = bh
ao:
	if S == bh+dx<<2 {
		goto ap
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, v(u(c))+44)) = at
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 188, 4)))
	ex = m.T0[dz].(func(*base.Module, i) j)(m, at)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	if ex&4611686018427387904 == 0 {
		bk = y
		goto aq
	}
	*I(p.Add(a, v(u(c))+40)) = 0
	bi = *I(p.Add(a, v(u(c))+44))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 116, 4)))
	dD = m.T0[dC].(func(*base.Module, i) i)(m, bi)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	if dD != 12 {
		goto ar
	}
	dF = Fn26609(m, l1, c+44, c+40)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	if dF != 0 {
		goto g
	}
	dH = *I(p.Add(a, v(u(c))+44))
	dI = *I(p.Add(a, v(u(l0))+568))
	dJ = *I(p.Add(a, v(u(c))+40))
	bj = base.B2i32(dH == dI) | y
	au = dJ
as:
	dL = Fn26606(m, au)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	if dL == 0 {
		goto g
	}
	Fn26605(m, c+64, au)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	bk = bj
aq:
	dO = *I(p.Add(a, v(u(c))+44))
	if dO == 0 {
		goto at
	}
	dP = Fn13954(m, c+76, c+44)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
at:
	y = bk
	S = S + 4
	goto ao
ap:
	dR = *I(p.Add(a, v(u(c))+72))
	if dR == 0 {
		goto g
	}
	bl = *I(p.Add(a, v(u(c))+84))
	if bl != 0 {
		goto au
	}
	*I(p.Add(a, v(u(l0))+568)) = 0
t:
	d0 = *I(p.Add(a, v(u(l1))+12))
	bo = Fn9693(m, 200, d0, 9685386)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto b
	}
	if bo != 0 {
		goto al
	}
	goto s
ar:
	dK = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+44)) = 0
	bj = y
	au = dK
	goto as
au:
	k = *I(p.Add(a, v(u(l0))+568))
	if y&1 == 0 {
		goto av
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 224, 4)))
	m.T0[dT].(func(*base.Module, i))(m, k)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	goto t
av:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 164, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 172, 4))) = 0
	bm = k + 164
	*I(p.Add(a, v(u(k))+168)) = bm
	bn = *I(p.Add(a, v(u(c))+80))
	T = bn
aw:
	if T != bn+bl<<2 {
		goto ax
	}
	*I(p.Add(a, v(u(l0))+568)) = k
	dV = *I(p.Add(a, u(k)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 224, 4)))
	m.T0[dW].(func(*base.Module, i))(m, k)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	goto t
ax:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn26605(m, bm, dY)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
	T = T + 4
	goto aw
am:
	bq = d4
	goto an
}
func Fn27444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, c, aa, aI, t, bV, bW, aJ, G, w, bX, bY, bZ, b0, b1, b2 i
	var ab, b3, b4, b5, b6, aK, aL, e, K, b7, ac, b8, b9, ca, d, aM i
	var cb, cc, aN, cd, aO, aP, ce, cf, aQ, aR, cg, aS, ad, q, aT, ch i
	var ci, cj, aU, aV, ck, cl, aW, cm, ae, cn, af, aX, ag, ah, aY, co i
	var aZ, ai, a0, a1, cp, L, cq, aj, a2, ak, al, a3, a4, N, cr, cs i
	var ct, x, cu, am, f, cv, cw, r, a5, a6, a7, cx, cy, a8, cz, cA i
	var cB, a9, cC, cD, ba, cE, cF, bb, bc, O, y, cG, an, cH, cI, cJ i
	var cK, ao, l, cL, cM, z, cN, cO, ap, cP, cQ, cR, n, cS, cT, cU i
	var bd, be, bf, cV, cW, P, bg, cX, aq, cY, Q, R, cZ, c0, A, bh i
	var bi, c1, bj, bk, c2, c3, c4, c5, c6, c7, c8, bl, c9, da, db, dc i
	var dd, de, df, bm, bn, dg, dh, di, dj, dk, ar, bo, dl, dm, bp, as i
	var at, bq, dn, do, br, au, bs, S, T, dp, av, bt, U, bu, V, dq i
	var dr, ds, C, aw, bv, ax, D, bw, bx, ay, E, dt, du, az, dv, dw i
	var dx, s, W, dy, aA, dz, dA, dB, g, aB, by, dC, dD, X, bz, bA i
	var dE, Y, aC, dF, dG, bB, bC, dH, dI, dJ, bD, aD, aE, dK, bE, dL i
	var dM, bF, bG, bH, dN, dO, Z, aF, dP, dQ, bI, bJ, bK, bL, dR, dS i
	var bM, F, bN i
	var bO, bP, dT, dU, bQ, bR, o, aG, aH, bS, bT, dV j
	_, _, _ = b5, da, de
	bU = m.G0
	c = bU - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = 0
	aa = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = aa
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 344, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	bO = Fn27441(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+28)) = aa
	*J(p.Add(a, v(u(c))+20)) = 0
	aJ = 0
	aZ = aJ
	ai = aJ
h:
	*I(p.Add(a, v(u(l0))+28)) = aZ
	*I(p.Add(a, v(u(l0))+24)) = ai
	a0 = l1 + 4
	a1 = Fn13441(m, a0, ai<<2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = a1
	if a1 == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aj = *I(p.Add(a, v(u(L))+4))
	a2 = 0
	ak = *I(p.Add(a, v(u(l0))+24))
	bR = base.I64_extend_i32_u(ak) * 104
	al = base.I32_wrap_i64(bR)
	a3 = al + 8
	if u(a3) < u(al) {
		goto i
	}
	a4 = a3
j:
	if base.I32_wrap_i64(j(v(bR)>>32)) != 0 {
		goto k
	}
	N = a4
l:
	if u(cq-aj) < u(N) {
		goto m
	}
	*I(p.Add(a, v(u(L))+4)) = aj + N
	x = aj
n:
	if x == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = ak
	if ak == 0 {
		goto p
	}
	cu = m.G1
	am = 0
q:
	f = x + am
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu+380)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = cw
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 8))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(f+56)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+64)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+84)), 0, 8))) = o
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+80)), 0, 1))) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+76)), 0, 4))) = r
	a5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f+72)), 0, 1))) = b(a5)
	*B(p.Add(a, base.MemoryEA(m, v(u(f+92)), 0, 1))) = b(r)
	a6 = 104
	*I(p.Add(a, base.MemoryEA(m, v(u(f+a6)), 0, 4))) = r
	*B(p.Add(a, base.MemoryEA(m, v(u(f+93)), 0, 1))) = b(a5)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+94)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(f+97)), 0, 4))) = r
	a7 = am + a6
	if al != a7 {
		am = a7
		goto q
	}
p:
	*I(p.Add(a, v(u(l0))+36)) = x + 8
	cx = *I(p.Add(a, v(u(l1))+12))
	cy = *I(p.Add(a, v(u(l0))+24))
	a8 = Fn27445(m, cx, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = a8
	if a8 == 0 {
		goto b
	}
	cA = *I(p.Add(a, v(u(l1))+12))
	cB = *I(p.Add(a, v(u(l0))+24))
	a9 = Fn27445(m, cA, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = a9
	if a9 == 0 {
		goto b
	}
	cD = *I(p.Add(a, v(u(l0))+24))
	ba = Fn13441(m, a0, cD<<2)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = ba
	if ba == 0 {
		goto b
	}
	cF = *I(p.Add(a, v(u(l0))+24))
	if cF != 0 {
		goto r
	}
	bf = 0
s:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 72, 4)))
	if cW == 3 {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+48))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if bg == cX {
		ar = bf
		goto t
	}
	aq = *I(p.Add(a, v(u(l0))+52))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	Q = cY
	R = bg
u:
	cZ = *I(p.Add(a, u(P)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	A = 2
	bh = 6
	bi = 67108860
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+c0<<(uint(A)%32)+i(u(R)>>(uint(bh)%32))&bi)), 0, 4)))
	bj = 255
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c1+R&bj<<(uint(A)%32))), 0, 4)))
	c2 = *I(p.Add(a, u(aq)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 20, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c2+c3<<(uint(A)%32)+i(u(Q)>>(uint(bh)%32))&bi)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4+Q&bj<<(uint(A)%32))), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = c5
	c6 = *I(p.Add(a, v(u(l0))+56))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 152, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 476, 4)))
	bl = c8 << (uint(A) % 32)
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c6+bl)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = bk
	da = Fn12334(m, c9, c+8)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *I(p.Add(a, v(u(l0))+60))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc+bl)), 0, 4)))
	de = Fn12335(m, dd, c+12)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bm = 1
	bn = R + bm
	dg = *I(p.Add(a, v(u(l0))+48))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 8, 4)))
	if bn != dh {
		Q = Q + bm
		R = bn
		goto u
	}
	di = *I(p.Add(a, v(u(l1))+v(k[5])))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 72, 4)))
	if dj == 3 {
		goto b
	}
	dk = *I(p.Add(a, v(u(l0))+24))
	ar = dk
t:
	bo = 0
	if ar == bo {
		S = bo
		goto v
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 456, 4)))
	dm = *I(p.Add(a, v(u(l0))+56))
	bp = ar
	as = 0
	at = dm
w:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 8, 4)))
	do = *I(p.Add(a, v(u(bq))+4))
	br = dn + dl - do
	if u(br) < u(as) {
		goto x
	}
	au = br
y:
	bs = bp + -1
	if bs != 0 {
		bp = bs
		as = au
		at = at + 4
		goto w
	}
	S = au
v:
	T = *I(p.Add(a, v(u(l1))+12))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	av = *I(p.Add(a, v(u(T))+4))
	bt = 0
	bS = base.I64_extend_i32_u(S) * 36
	U = base.I32_wrap_i64(bS)
	if u(U+4) < u(U) {
		goto z
	}
	bu = (U + 11) & -8
A:
	if base.I32_wrap_i64(j(v(bS)>>32)) != 0 {
		goto B
	}
	V = bu
C:
	if u(dp-av) < u(V) {
		goto D
	}
	*I(p.Add(a, v(u(T))+4)) = av + V
	C = av
E:
	aw = 0
	if C == aw {
		ay = aw
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = S
	bv = C + 4
	if S == 0 {
		ay = bv
		goto e
	}
	ax = 0
F:
	D = C + ax
	bT = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D+32)), 0, 8))) = bT
	bw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D+20)), 0, 1))) = b(bw)
	*I(p.Add(a, base.MemoryEA(m, v(u(D+16)), 0, 4))) = bw
	*I(p.Add(a, base.MemoryEA(m, v(u(D+12)), 0, 4))) = 15060140
	*J(p.Add(a, base.MemoryEA(m, v(u(D+4)), 0, 8))) = bT
	bx = ax + 36
	if U != bx {
		ax = bx
		goto F
	}
	ay = bv
e:
	*I(p.Add(a, v(u(l0))+76)) = ay
	if t == 0 {
		F = aw
		goto c
	}
	E = t
G:
	dV = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 8)))
	if dV&bO == 0 {
		goto f
	}
	dt = *I(p.Add(a, v(u(l0))+60))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 476, 4)))
	az = du << 2
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(dt+az)), 0, 4)))
	dw = *I(p.Add(a, v(u(l0))+56))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw+az)), 0, 4)))
	s = *I(p.Add(a, v(u(E))+100))
	W = *I(p.Add(a, v(u(l1))+12))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	aA = *I(p.Add(a, v(u(W))+4))
	if u(dy-aA) < 96 {
		goto H
	}
	*I(p.Add(a, v(u(W))+4)) = aA + 96
	g = aA
I:
	if g == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8))) = 0
	aB = 1
	*B(p.Add(a, v(u(g))+16)) = b(aB)
	*I(p.Add(a, v(u(g))+12)) = 0
	*I(p.Add(a, v(u(g))+8)) = dx
	*I(p.Add(a, v(u(g))+4)) = aB
	*I(p.Add(a, u(g))) = 10757760
	base.MemoryFill(m, g+32, i(0), i(56))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4))) = dv
	by = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 344, 4)))
	dC = Fn25103(m, g, s)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC != 0 {
		F = aB
		goto c
	}
	X = *I(p.Add(a, v(u(g))+20))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 12, 4)))
	if u(bA) < u(bz) {
		goto J
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = bz
	aC = dE
K:
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, u(Y))) = dF | dG
	bB = 4
	bC = Y + bB
	if u(bC) <= u(bA) {
		Y = bC
		aC = aC + bB
		goto K
	}
J:
	dH = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(dH+az)), 0, 4))) = g
	dI = *I(p.Add(a, v(u(s))+4))
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dI)), 16, 1))))
	if dJ&2 == 0 {
		goto d
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	if u(aD) <= u(bD) {
		goto L
	}
	aE = bD
M:
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if dK != 0 {
		goto N
	}
	bE = aE + 4
	if u(bE) < u(aD) {
		aE = bE
		goto M
	}
L:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	dM = *I(p.Add(a, v(u(X))+8))
	if dL&(dM^-1) == 0 {
		goto d
	}
N:
	bF = *I(p.Add(a, v(u(s))+340))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 12, 4)))
	if u(bH) < u(bG) {
		goto d
	}
	dN = *I(p.Add(a, v(u(s))+344))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 4)))
	Z = bG
	aF = dO
O:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*I(p.Add(a, u(Z))) = dP | dQ
	bI = 4
	bJ = Z + bI
	if u(bJ) <= u(bH) {
		Z = bJ
		aF = aF + bI
		goto O
	}
d:
	bK = *I(p.Add(a, v(u(s))+216))
	if bK == 0 {
		goto f
	}
	bL = 1
	dR = Fn28273(m, bK, bL)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		F = bL
		goto c
	}
f:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 212, 4)))
	if bM != 0 {
		E = bM
		goto G
	}
	F = 0
c:
	m.G0 = c + 32
	return F
a:
	return 0
b:
	F = 1
	goto c
g:
	G = t
P:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 220, 4)))
	if w == 0 {
		goto Q
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 103, 1))))
	if bX != 0 {
		ab = w
		goto R
	}
	bY = *I(p.Add(a, u(w)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 44, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i, i, i) i)(m, w, l1, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto b
	}
	b2 = *I(p.Add(a, v(u(G))+220))
	ab = b2
R:
	bP = 4294967768
	*J(p.Add(a, v(u(c))+12)) = bP
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 300, 4)))
	*J(p.Add(a, u(c))) = bP
	b5 = m.T0[b4].(func(*base.Module, i, i, i, i) i)(m, ab, c, 2, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
Q:
	aK = *I(p.Add(a, v(u(G))+212))
	if aK != 0 {
		G = aK
		goto P
	}
	*I(p.Add(a, v(u(c))+28)) = aa
	*J(p.Add(a, v(u(c))+20)) = 0
	aL = 0
	e = t
S:
	dT = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	if dT&bO == 0 {
		ah = aL
		goto T
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	ac = *I(p.Add(a, v(u(K))+4))
	if u(b7-ac) < 1200 {
		goto U
	}
	*I(p.Add(a, v(u(K))+4)) = ac + 1200
	d = ac
V:
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, d, e, i(252))
	aM = 252
	base.MemoryCopy(m, d+aM, e+aM, i(128))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 380, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 380, 4))) = cb
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 384, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 388, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 388, 4))) = aN
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 392, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 392, 1))) = b(cd)
	if aN != 0 {
		goto W
	}
	aO = d + 380
X:
	*I(p.Add(a, v(u(d))+384)) = aO
	aP = 400
	base.MemoryCopy(m, d+aP, e+aP, i(210))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 612, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 612, 4))) = ce
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 616, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 620, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 620, 4))) = aQ
	if aQ != 0 {
		goto Y
	}
	aR = d + 612
Z:
	*I(p.Add(a, v(u(d))+616)) = aR
	cg = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 624, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 624, 2))) = h(cg)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 644, 4))) = 0
	*J(p.Add(a, v(u(d))+636)) = 0
	dU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 8)))
	*J(p.Add(a, v(u(d))+628)) = dU
	aS = 648
	ad = d + aS
	q = e + aS
	base.MemoryFill(m, ad, i(0), i(393))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))))
	if u(aT+-5) < 4 {
		goto aa
	}
	if aT != 15 {
		goto ab
	}
aa:
	ch = i(*H(p.Add(a, u(q))))
	ci = i(*H(p.Add(a, v(u(q))+4)))
	aU = ch + ci + 1
ac:
	aV = aU & 65535
	if aV == 0 {
		goto ad
	}
	bN = 654
	base.MemoryCopy(m, d+bN, e+bN, aV)
ad:
	ck = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = ck
	cl = i(*H(p.Add(a, v(u(q))+4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 2))) = h(cl)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1044, 8))) = 0
	aW = 1052
	base.MemoryCopy(m, d+aW, e+aW, i(144))
	cm = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4))) = d
	ae = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(d))+476)) = ae
	cn = *I(p.Add(a, v(u(c))+20))
	af = 1
	aX = cn + af
	*I(p.Add(a, v(u(c))+20)) = aX
	bQ = 0
	*J(p.Add(a, u(d))) = bQ
	ag = *I(p.Add(a, v(u(e))+100))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 1698, 1))) = b(af)
	*J(p.Add(a, v(u(ag))+104)) = bQ
	*I(p.Add(a, v(u(l0))+24)) = ae + af
	*I(p.Add(a, v(u(e))+476)) = ae
	*I(p.Add(a, v(u(ag))+220)) = d
	*I(p.Add(a, v(u(c))+28)) = d
	ah = aX
T:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 212, 4)))
	if aY != 0 {
		aL = ah
		e = aY
		goto S
	}
	co = *I(p.Add(a, v(u(c))+24))
	aZ = co
	ai = ah
	goto h
U:
	b8 = Fn52150(m, K, 1200)
	a = m.M
	b9 = m.ExcPending
	if b9 == 0 {
		d = b8
		goto V
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aO = cc
	goto X
Y:
	aR = cf
	goto Z
ab:
	cj = i(*H(p.Add(a, u(q))))
	aU = cj
	goto ac
m:
	cr = Fn52150(m, L, N)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto ae
	}
	x = cr
	goto n
i:
	a4 = a2
	goto j
k:
	N = a2
	goto l
ae:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*I(p.Add(a, v(u(l0))+36)) = 0
	goto b
r:
	bb = 0
	bc = bb
	O = bb
af:
	y = *I(p.Add(a, v(u(l1))+12))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	an = *I(p.Add(a, v(u(y))+4))
	if u(cG-an) < 32 {
		goto ag
	}
	*I(p.Add(a, v(u(y))+4)) = an + 32
	ao = y
	l = an
ah:
	if l == 0 {
		z = ao
		goto ai
	}
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = aG
	cL = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l+24)), 0, 2))) = h(cL)
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4))) = ao
	cM = *I(p.Add(a, v(u(l1))+12))
	z = cM
ai:
	cN = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(cN+O)), 0, 4))) = l
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	ap = *I(p.Add(a, v(u(z))+4))
	if u(cO-ap) < 32 {
		goto aj
	}
	*I(p.Add(a, v(u(z))+4)) = ap + 32
	n = ap
ak:
	if n == 0 {
		goto al
	}
	cS = *I(p.Add(a, v(u(l1))+12))
	cT = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 2))) = h(cT)
	aH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4))) = cS
al:
	cU = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(cU+O)), 0, 4))) = n
	bd = bc + 1
	be = *I(p.Add(a, v(u(l0))+24))
	if u(be) <= u(bd) {
		bf = be
		goto s
	}
	bc = bd
	O = O + 4
	goto af
ag:
	cH = Fn52150(m, y, 32)
	a = m.M
	cI = m.ExcPending
	if cI == 0 {
		cK = *I(p.Add(a, v(u(l1))+12))
		ao = cK
		l = cH
		goto ah
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cP = Fn52150(m, z, 32)
	a = m.M
	cQ = m.ExcPending
	if cQ == 0 {
		n = cP
		goto ak
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	au = as
	goto y
D:
	dq = Fn52150(m, T, V)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto am
	}
	C = dq
	goto E
z:
	bu = bt
	goto A
B:
	V = bt
	goto C
am:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dz = Fn52150(m, W, 96)
	a = m.M
	dA = m.ExcPending
	if dA == 0 {
		g = dz
		goto I
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var al, c, z, am, an, ao, ap, aq, ar, q, as, at, au, av, aw, ax i
	var A, r, ay, az, C, aA, aB, E, aC, F, s, h, G, H, aD, aE i
	var K, aF, aG, L, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var N, t, O, P, Q, a9, ba, bb, R, bc, bd, be, bf, T, bg, bh i
	var bi, bj, V, bk, bl, bm, bn, bo, bp, bq, w, l, W, X, Y, Z i
	var x, br, aa, bs, bt, bu, ab, ac, bv, ad, bw, bx, by, bz, bA, f i
	var bB, bC, bD, bE, bF, bG, bH, bI, ae, bJ, bK, af, bL, bM, ag, bN i
	var bO, bP, bQ, bR, bS, bT, bU, ah, bV, bW, bX, bY, bZ, b0, e, g i
	var n, o, b1, b2, b3, ai, aj, ak, y, b4 j
	var b5 d
	al = m.G0
	c = al - 112
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	switch ao {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9, 10, 11, 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	default:
		e = 3
	}
b:
	g = e
d:
	m.G0 = c + 112
	return g
c:
	g = 3
	goto d
t:
	bY = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bY {
		e = ad
		goto b
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	b0 = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
	e = ad
	goto b
u:
	bV = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < bV {
		e = ag
		goto b
	}
	bW = *I(p.Add(a, v(u(c))+44))
	bX = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
	e = ag
	goto b
e:
	ah = 1
	if q == ah {
		g = ah
		goto d
	}
	e = q
	goto b
s:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 24, 4)))
	m.T0[bT].(func(*base.Module, i, i))(m, l4, 477435)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto c
q:
	f = l0 + 8
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	switch bB {
	case 0:
		goto v
	case 1, 3:
		goto w
	case 2:
		goto x
	default:
		ak = 0
	}
y:
	y = ak
f:
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = af
	bL = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))) = b(bL)
	*I(p.Add(a, v(u(c))+32)) = 10839004
	*B(p.Add(a, v(u(c))+52)) = b(af)
	*J(p.Add(a, v(u(c))+44)) = y
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(c))+40)) = bM
	ag = Fn28792(m, c+32, l1, l5)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto z
	}
	goto u
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))) = b(l)
	W = l + w
	*B(p.Add(a, v(u(c))+32)) = b(W)
	X = 9
	Y = base.I32_div_s(l, X)
	Z = -9
	x = 2
	br = *I(p.Add(a, base.MemoryEA(m, v(u((l+Y*Z)<<(uint(x)%32)+i(k[6]))), 0, 4)))
	aa = base.I32_div_s(w, X)
	bs = *I(p.Add(a, base.MemoryEA(m, v(u((w+aa*Z)<<(uint(x)%32)+i(k[6]))), 0, 4)))
	bt = Fn28814(m, 31, l0+8, c+32|x, W, l)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		e = 3
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = 10839004
	*J(p.Add(a, v(u(c))+12)) = 1056561954816
	ab = 2
	ac = Fn9782(m, c+20, c+32, bs+br+(Y+aa)<<(uint(ab)%32)+ab)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ad = Fn28792(m, c+8, l1, l5)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto A
	}
	goto t
r:
	bp = Fn28792(m, l0, l1, l5)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	e = bp
	goto b
p:
	V = 3
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	bl = Fn9813(m, l5, (2-bk)&V)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		g = V
		goto d
	}
	bn = *I(p.Add(a, u(l5)))
	bo = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(bn+l1)), 0, 1))) = b(bo)
	e = 0
	goto b
h:
	T = 0
	bg = Fn9813(m, l5, T)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto c
	}
	bi = *I(p.Add(a, u(l5)))
	bj = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(bi+l1)), 0, 1))) = b(bj)
	e = T
	goto b
l:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	t = *I(p.Add(a, v(u(l5))+4))
	if u(t+8) <= u(N) {
		R = t
		goto B
	}
	O = i(u(t) >> 1)
	P = 8
	if u(P) < u(O) {
		goto C
	}
	Q = P
D:
	a9 = Fn28751(m, l5, N+Q+-1, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto c
	}
	bb = *I(p.Add(a, v(u(l5))+4))
	R = bb
B:
	bc = *I(p.Add(a, u(l5)))
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(bc+R)), 0, 8))) = b5
	bd = *I(p.Add(a, v(u(l5))+4))
	*I(p.Add(a, v(u(l5))+4)) = bd + 8
	be = *I(p.Add(a, u(l5)))
	bf = 11
	*B(p.Add(a, base.MemoryEA(m, v(u(be+l1)), 0, 1))) = b(bf)
	e = 0
	goto b
k:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if 65535 < v(o) {
		goto E
	}
	aX = Fn28789(m, l5, base.I32_extend16_s(base.I32_wrap_i64(o)))
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto c
	}
	aZ = *I(p.Add(a, u(l5)))
	a0 = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(aZ+l1)), 0, 1))) = b(a0)
	e = 0
	goto b
j:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if 65535 < v(n+32768) {
		goto F
	}
	aL = Fn28789(m, l5, base.I32_wrap_i64(n))
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto c
	}
	aN = *I(p.Add(a, u(l5)))
	aO = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(aN+l1)), 0, 1))) = b(aO)
	e = 0
	goto b
m:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if F < 0 {
		goto G
	}
	s = F
H:
	h = s
I:
	G = 3
	if u(h) < 128 {
		goto J
	}
	H = -128
K:
	aD = Fn9813(m, l5, h&127|H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		g = G
		goto d
	}
	if 127 < u(h) {
		h = i(u(h) >> 7)
		goto I
	}
	K = 0
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = i(*S(p.Add(a, v(u(l0))+19)))
	if aG < K {
		goto L
	}
	L = l0 + 8
M:
	aH = Fn28764(m, l5, L, s)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		g = G
		goto d
	}
	aJ = *I(p.Add(a, u(l5)))
	aK = 12
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ+l1)), 0, 1))) = b(aK)
	e = K
	goto b
n:
	ax = *I(p.Add(a, u(l5)))
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+l1)), 0, 1))) = b(A)
	r = Fn28788(m, l0, A, l2, l4, l5)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if l3 != 0 {
		goto g
	}
	if r != 1 {
		goto g
	}
	*I(p.Add(a, v(u(l5))+4)) = z
	az = *I(p.Add(a, u(l5)))
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(az+l1)), 0, 1))) = b(C)
	aA = Fn28788(m, l0, C, l2, l4, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = aA
	goto b
o:
	aq = *I(p.Add(a, u(l5)))
	ar = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(aq+l1)), 0, 1))) = b(ar)
	q = Fn28787(m, l0, 0, l2, l4, l5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l3 != 0 {
		goto e
	}
	if q != 1 {
		goto e
	}
	*I(p.Add(a, v(u(l5))+4)) = z
	at = *I(p.Add(a, u(l5)))
	au = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(at+l1)), 0, 1))) = b(au)
	av = Fn28787(m, l0, 1, l2, l4, l5)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		e = av
		goto b
	}
a:
	return 0
g:
	E = 1
	if r != E {
		e = r
		goto b
	}
	g = E
	goto d
G:
	s = aC
	goto H
J:
	H = 0
	goto K
L:
	L = aF
	goto M
F:
	if 4294967295 < v(n+2147483648) {
		goto N
	}
	aP = Fn28790(m, l5, base.I32_wrap_i64(n))
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto c
	}
	aR = *I(p.Add(a, u(l5)))
	aS = 7
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+l1)), 0, 1))) = b(aS)
	e = 0
	goto b
N:
	aT = Fn28791(m, l5, n)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto c
	}
	aV = *I(p.Add(a, u(l5)))
	aW = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(aV+l1)), 0, 1))) = b(aW)
	e = 0
	goto b
E:
	if 4294967295 < v(o) {
		goto O
	}
	a1 = Fn28790(m, l5, base.I32_wrap_i64(o))
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto c
	}
	a3 = *I(p.Add(a, u(l5)))
	a4 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(a3+l1)), 0, 1))) = b(a4)
	e = 0
	goto b
O:
	a5 = Fn28791(m, l5, o)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto c
	}
	a7 = *I(p.Add(a, u(l5)))
	a8 = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(a7+l1)), 0, 1))) = b(a8)
	e = 0
	goto b
C:
	Q = O
	goto D
A:
	bx = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < by {
		goto P
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bA = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
x:
	bF = *I(p.Add(a, v(u(f))+20))
	bG = *I(p.Add(a, v(u(f))+16))
	bH = *I(p.Add(a, v(u(f))+8))
	bI = *I(p.Add(a, v(u(f))+4))
	if bI != 0 {
		goto Q
	}
	ae = bH * 24
R:
	bJ = *I(p.Add(a, v(u(f))+12))
	b3 = j(*U(p.Add(a, v(u(f))+24)))
	ai = base.I64_extend_i32_s(bF|bG<<6|(ae+bJ)<<12)<<24 + b3
	bK = i(*B(p.Add(a, v(u(f))+28)))
	if bK != 0 {
		goto S
	}
	aj = ai
T:
	ak = aj
	goto y
w:
	b2 = Fn65699(m, f)
	a = m.M
	y = b2
	goto f
v:
	bC = *I(p.Add(a, u(f)))
	bD = *I(p.Add(a, v(u(f))+4))
	bE = *I(p.Add(a, v(u(f))+8))
	y = base.I64_extend_i32_u((bC*13+bD)<<5|bE) << 41
	goto f
Q:
	ae = 0
	goto R
S:
	aj = 0 - ai
	goto T
z:
	bO = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < bP {
		goto U
	}
	bQ = *I(p.Add(a, v(u(c))+44))
	bR = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
}
func Fn28787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, B, C, D, E, l, F, G, J, K, L, e, n, N, O, P i
	var Q, R, S, T, U, o, V, W, q, f, r, X, Y, s, t, c i
	var g, w, Z, aa, ab, j, ac, x, y, ad, z, ae, k, af, A, b i
	d = 3
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 28, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		b = d
		goto b
	}
	l = l2 + 1
	if u(l) < 101 {
		goto e
	}
	F = *I(p.Add(a, u(l3)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	m.T0[G].(func(*base.Module, i))(m, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 3
c:
	return 1
b:
	return b
a:
	return 0
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	L = *I(p.Add(a, v(u(l0))+8))
	e = (K - L) >> 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if l1 != 0 {
		goto f
	}
	if 65535 < u(e) {
		goto c
	}
f:
	if l1 == 0 {
		goto g
	}
	N = Fn28790(m, l4, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		b = d
		goto b
	}
	P = *I(p.Add(a, v(u(l4))+4))
	Q = Fn28790(m, l4, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		q = P
		f = 5
		goto d
	}
	b = d
	goto b
d:
	r = *I(p.Add(a, v(u(l4))+4))
	X = Fn28762(m, l4, r+f*e, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		b = 3
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, v(u(l0))+12))
	if s == t {
		goto h
	}
	c = r
	g = s
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Z = Fn28793(m, w, l4, c, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto j
	}
	ab = *I(p.Add(a, v(u(l4))+4))
	j = ab - n
	if l1 != 0 {
		goto k
	}
	if 65535 < u(j) {
		goto c
	}
k:
	ac = *I(p.Add(a, u(l4)))
	x = ac + c
	if l1 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+1)), 0, 4))) = j
m:
	y = Fn28786(m, w, c, l, l1^1, l3, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if y != 0 {
		b = y
		goto b
	}
j:
	z = g + 4
	if z != t {
		c = c + f
		g = z
		goto i
	}
h:
	ae = *I(p.Add(a, v(u(l4))+4))
	k = ae - n
	if l1 != 0 {
		goto n
	}
	if 65535 < u(k) {
		b = 1
		goto b
	}
n:
	af = *I(p.Add(a, u(l4)))
	A = af + q
	if l1 == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = k
p:
	b = 0
	goto b
g:
	S = Fn28789(m, l4, base.I32_extend16_s(e))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		b = d
		goto b
	}
	U = *I(p.Add(a, v(u(l4))+4))
	o = 3
	V = Fn28789(m, l4, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		b = o
		goto b
	}
	q = U
	f = o
	goto d
l:
	*H(p.Add(a, base.MemoryEA(m, v(u(x+1)), 0, 2))) = h(j)
	goto m
o:
	*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))) = h(k)
	goto p
}
func Fn28788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, ah, ai, aj, N, ak, al, am, d, q, an, ao, ap, aq, ar, as i
	var at, au, av, aw, O, P, j, Q, R, c, e, f, ax, T, k, ay i
	var az, aA, aB, aC, aD, U, r, V, s, t, aE, w, aF, x, aG, aH i
	var y, b, aI, l, aJ, W, aK, X, aL, aM, Y, z, Z, A, B, aN i
	var C, aO, D, n, g, aa, aP, aQ, aR, E, aS, ab, ac, aT, ad, F i
	var ae, G, J, aU, K, aV, L, aW, af, o i
	_, _ = aG, aJ
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 28, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	N = l2 + 1
	if u(N) < 101 {
		goto f
	}
	ak = *I(p.Add(a, u(l3)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	m.T0[al].(func(*base.Module, i))(m, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	return 3
a:
	return 0
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if l1 != 0 {
		goto g
	}
	if 65535 < u(d) {
		goto d
	}
g:
	if l1 == 0 {
		goto h
	}
	an = Fn28790(m, l4, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto b
	}
	ap = *I(p.Add(a, v(u(l4))+4))
	aq = Fn28790(m, l4, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto b
	}
	O = ap
	P = 6
	j = 5
i:
	Q = *I(p.Add(a, v(u(l4))+4))
	R = *I(p.Add(a, v(u(l0))+8))
	c = l0 + 12
	if R == c {
		x = Q
		goto e
	}
	e = R
	f = Q - q + d*(P+j)
j:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if T < 0 {
		goto k
	}
	k = T
l:
	if u(k) <= 65535 {
		goto m
	}
	return 2
d:
	return 1
c:
	return o
h:
	as = Fn28789(m, l4, base.I32_extend16_s(d))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto b
	}
	au = *I(p.Add(a, v(u(l4))+4))
	av = Fn28789(m, l4, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		o = 3
		goto c
	}
	O = au
	P = 4
	j = 3
	goto i
e:
	aG = Fn28762(m, l4, x+d*j, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+8))
	if y == c {
		D = y
		goto n
	}
	b = y
o:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	aJ = base.B2i32(l < 0)
	if l < 0 {
		goto p
	}
	W = b + 16
q:
	aK = *I(p.Add(a, v(u(b))+20))
	if l < 0 {
		goto r
	}
	X = l
s:
	aL = Fn28764(m, l4, W, X)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(b))+4))
	if Y == 0 {
		goto t
	}
	z = Y
u:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Z != 0 {
		z = Z
		goto u
	}
	C = z
v:
	if C != c {
		b = C
		goto o
	}
	aO = *I(p.Add(a, v(u(l0))+8))
	D = aO
n:
	if D == c {
		goto w
	}
	n = D
	g = x
x:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	aP = Fn28793(m, aa, l4, g, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto y
	}
	aR = *I(p.Add(a, v(u(l4))+4))
	E = aR - q
	if l1 != 0 {
		goto z
	}
	if 65535 < u(E) {
		goto d
	}
z:
	aS = *I(p.Add(a, u(l4)))
	ab = aS + g
	if l1 == 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+1)), 0, 4))) = E
B:
	ac = Fn28786(m, aa, g, N, l1^1, l3, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ac != 0 {
		o = ac
		goto c
	}
y:
	ad = *I(p.Add(a, v(u(n))+4))
	if ad == 0 {
		goto C
	}
	F = ad
D:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ae != 0 {
		F = ae
		goto D
	}
	K = F
E:
	if K != c {
		n = K
		g = g + j
		goto x
	}
w:
	aV = *I(p.Add(a, v(u(l4))+4))
	L = aV - q
	if l1 != 0 {
		goto F
	}
	if 65535 < u(L) {
		o = 1
		goto c
	}
F:
	aW = *I(p.Add(a, u(l4)))
	af = aW + O
	if l1 == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = L
H:
	o = 0
	goto c
I:
	aF = *I(p.Add(a, v(u(l4))+4))
	x = aF
	goto e
m:
	if l1 != 0 {
		goto J
	}
	if 65535 < u(f) {
		goto d
	}
J:
	if l1 == 0 {
		goto K
	}
	ay = Fn28790(m, l4, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto b
	}
L:
	aC = Fn28789(m, l4, base.I32_extend16_s(k))
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(e))+4))
	if U == 0 {
		goto M
	}
	r = U
N:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if V != 0 {
		r = V
		goto N
	}
	w = r
O:
	if w != c {
		e = w
		f = k + f
		goto j
	}
	goto I
k:
	k = ax
	goto l
K:
	aA = Fn28789(m, l4, base.I32_extend16_s(f))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto b
	}
	goto L
M:
	s = e
P:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != aE {
		s = t
		goto P
	}
	w = t
	goto O
p:
	W = aI
	goto q
r:
	X = aK
	goto s
t:
	A = b
Q:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if A != aN {
		A = B
		goto Q
	}
	C = B
	goto v
A:
	*H(p.Add(a, base.MemoryEA(m, v(u(ab+1)), 0, 2))) = h(E)
	goto B
C:
	G = n
R:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if G != aU {
		G = J
		goto R
	}
	K = J
	goto E
G:
	*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))) = h(L)
	goto H
}
func Fn36644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, c, bo, ag, bp, bq, s, br, bs, bt, ah, bu, bv, bw, bx i
	var by, ai, bz, aj, bA, ak, bB, bC, al, bD, bE, bF, bG, bH, bI, bJ i
	var bK, am, bL, bM, an, bN, ao, bO, t, bP, bQ, bR, P, bS, Q, bT i
	var bU, bV, bW, ap, bX, aq, R, bY, ar, bZ, as, b0, b1, T, b2, at i
	var au, b3, b4, b5, b6, w, U, b7, V, b8, av, b9, ca, cb, cc, cd i
	var ce, aw, ax, W, cf, cg, ch, ci, ay, cj, az, ck, aA, aB, cl, x i
	var q, H, K, aC, e, cm, g, cn, h, co, cp, cq, X, cr, cs, ct i
	var cu, aD, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, aE, aF, cF, aG i
	var cG, aH, cH, cI, cJ, cK, cL, cM, aI, cN, aJ, cO, aK, cP, cQ, cR i
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, aL, y, z, A i
	var L, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, aM, dg, Y i
	var Z, dh, aN, di, aO, dj, dk, C, dl, aP, dm, aa, ab, ac, ad, aQ i
	var dn, aR, aS, aT, aU, E, do, aV, dp, aW, aX, dq, f, dr, aY, k i
	var ds, dt, du, dv, dw, dx, aZ, dy, a0, dz, dA, dB, dC, a1, r, dD i
	var n, o, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, a2, dO, a3, dP i
	var dQ, dR, dS, dT, dU, dV, dW, dX, a4, dY, a5, a6, dZ, d0, d1, d2 i
	var d3, d4, d5, d6, d7, d8, d9, ea, a7, eb, ec, ed, a8, ee, ef, eg i
	var eh, a9, ei, ba, ej, ek, el, em, en, bb, eo, ep, eq, bc, er, es i
	var et, eu, bd, ev, be, ew, ex, ey, ez, eA, bf, eB, bg, eC, eD, eE i
	var bh, eF, bi, eG, eH, eI, eJ, eK, eL, eM, bj, eN, eO, eP, eQ, eR i
	var eS, eT, F, eU, bk, eV, l, eW, bl, eX, N, eY, eZ, ae, e0, af i
	var G, e1, bm, e2 i
	var e3, e4, e5, e6, e7, e8, e9, fa, fb j
	var fc, fd, fe, ff, fg, fh, fi d
	_, _, _ = eJ, eP, eY
	O = 0
	bn = m.G0
	c = bn - 352
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 1))) = b(O)
	*I(p.Add(a, v(u(c))+312)) = O
	*I(p.Add(a, v(u(c))+308)) = 15060140
	*J(p.Add(a, v(u(c))+300)) = 0
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 148, 4)))
	s = m.T0[bq].(func(*base.Module, i, i) i)(m, ag, c+300)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto g
	}
	bs = *I(p.Add(a, v(u(l0))+116))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(ah)
	if ah != 0 {
		af = O
		goto n
	}
	if s != 0 {
		goto x
	}
	bu = *I(p.Add(a, u(l0)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 664, 4)))
	bw = m.T0[bv].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto g
	}
	*I(p.Add(a, u(c))) = bw
	Fn52178(m, 3037, 0, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto g
	}
	ai = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ai)
	if ai != 0 {
		aj = 0
		goto y
	}
	bz = Fn9923(m, l0)
	a = m.M
	aj = bz
y:
	af = aj
n:
	G = c + 300
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 1))))
	if e1 != 1 {
		goto z
	}
	bm = 0
	*I(p.Add(a, v(u(G))+12)) = bm
	*B(p.Add(a, v(u(G))+16)) = b(bm)
	e2 = *I(p.Add(a, u(G)))
	Fn9058(m, e2)
	a = m.M
	*J(p.Add(a, u(G))) = 0
z:
	m.G0 = c + 352
	return af
j:
	e0 = *I(p.Add(a, v(u(c))+288))
	Fn9058(m, e0)
	a = m.M
	af = ae
	goto n
h:
	eY = Fn35208(m, c+268)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto A
	}
	ae = N
	goto j
b:
	eW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if eW != 1 {
		goto B
	}
	bl = 0
	*I(p.Add(a, v(u(f))+12)) = bl
	*B(p.Add(a, v(u(f))+16)) = b(bl)
	eX = *I(p.Add(a, u(f)))
	Fn9058(m, eX)
	a = m.M
	*J(p.Add(a, u(f))) = 0
B:
	N = l
	goto h
g:
	eT = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = c + 300
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 1))))
	if eU != 1 {
		goto C
	}
	bk = 0
	*I(p.Add(a, v(u(F))+12)) = bk
	*B(p.Add(a, v(u(F))+16)) = b(bk)
	eV = *I(p.Add(a, u(F)))
	Fn9058(m, eV)
	a = m.M
	*J(p.Add(a, u(F))) = 0
C:
	{
		m.ExcTag = u(eT)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
A:
	return 0
x:
	bA = m.G1
	ak = 0
	*I(p.Add(a, v(u(c))+288)) = ak
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+296)) = bB
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, v(u(c))+292)) = bC
	al = *I(p.Add(a, u(s)))
	*I(p.Add(a, v(u(c))+280)) = al
	bD = *I(p.Add(a, v(u(s))+4))
	*I(p.Add(a, v(u(c))+284)) = al + bD
	*I(p.Add(a, v(u(c))+276)) = ak
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(bE) < 2 {
		goto o
	}
	bF = *I(p.Add(a, v(u(l0))+116))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	bH = *I(p.Add(a, u(l0)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 664, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto f
	}
	am = l0 + 106
	bL = Fn36646(m, bG, c+276, am, bJ)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto f
	}
	if bL == 0 {
		goto D
	}
	an = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(an)
	if an != 0 {
		ao = 0
		goto E
	}
	bN = Fn9923(m, l0)
	a = m.M
	ao = bN
E:
	ae = ao
	goto j
p:
	l = l1
	goto b
f:
	eR = i(m.ExcTag)
	fa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	Fn9058(m, eS)
	a = m.M
	{
		m.ExcTag = u(eR)
		m.ExcVals[0] = v(fa)
		m.ExcPending = 1
	}
	goto g
o:
	*I(p.Add(a, v(u(c))+272)) = 0
	t = Fn9012(m, 48)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto f
	}
	bQ = m.G1
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+384)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = P
	base.MemoryFill(m, t+4, i(0), i(40))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4))) = bS
	*I(p.Add(a, v(u(P))+184)) = t
	*I(p.Add(a, v(u(c))+268)) = t
	Q = *I(p.Add(a, v(u(c))+276))
	if Q == 0 {
		w = 0
		U = 0
		goto k
	}
	bT = m.G1
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+212)) = bU
	bV = Fn43026(m, c+212, Q, c+272)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto d
	}
	if bV == 0 {
		goto F
	}
	ap = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ap)
	if ap != 0 {
		aq = 0
		goto G
	}
	bX = Fn9923(m, l0)
	a = m.M
	aq = bX
G:
	N = aq
	goto h
D:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if bO != 0 {
		ae = 0
		goto j
	}
	goto o
d:
	eO = i(m.ExcTag)
	e9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eP = Fn35208(m, c+268)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto f
	}
	{
		m.ExcTag = u(eO)
		m.ExcVals[0] = v(e9)
		m.ExcPending = 1
	}
	goto f
k:
	b7 = *I(p.Add(a, v(u(l0))+128))
	if b7 == 3 {
		goto H
	}
	aW = 0
	aX = 1
I:
	dq = *I(p.Add(a, v(u(s))+4))
	f = Fn36648(m, c+212, dq)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto d
	}
	aY = 1
	k = Fn23492(m, c+320, c+280, f, aY, aY)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if k != 0 {
		goto J
	}
	dt = *I(p.Add(a, u(l0)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 664, 4)))
	dv = m.T0[du].(func(*base.Module, i) i)(m, l0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = dv
	Fn52178(m, 3037, 0, c+16)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	aZ = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aZ)
	if aZ != 0 {
		a0 = 0
		goto K
	}
	dy = Fn9923(m, l0)
	a = m.M
	a0 = dy
K:
	l = a0
	goto b
F:
	R = *I(p.Add(a, v(u(c))+272))
	if R != 0 {
		goto L
	}
	*I(p.Add(a, v(u(c))+176)) = Q
	Fn52178(m, 3548, 0, c+176)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto d
	}
	ar = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ar)
	if ar != 0 {
		as = 0
		goto M
	}
	bZ = Fn9923(m, l0)
	a = m.M
	as = bZ
M:
	N = as
	goto h
L:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 108, 4)))
	T = m.T0[b1].(func(*base.Module, i) i)(m, R)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	at = 0
	if T == at {
		w = T
		U = at
		goto k
	}
	au = *I(p.Add(a, v(u(c))+272))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 112, 4)))
	b5 = m.T0[b4].(func(*base.Module, i) i)(m, au)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto d
	}
	w = T
	U = b5
	goto k
H:
	V = 0
	*B(p.Add(a, v(u(c))+264)) = b(V)
	*I(p.Add(a, v(u(c))+260)) = V
	*I(p.Add(a, v(u(c))+256)) = 15060140
	*J(p.Add(a, v(u(c))+248)) = 0
	b8 = *I(p.Add(a, v(u(l0))+116))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 8, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 148, 4)))
	cb = m.T0[ca].(func(*base.Module, i, i) i)(m, av, c+248)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto q
	}
	cd = *I(p.Add(a, v(u(l0))+116))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 8, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ce)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(aw)
	if aw == 0 {
		goto N
	}
	ax = 0
	aR = ax
	aS = ax
	aT = 1
	aU = V
O:
	E = c + 248
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 1))))
	if do != 1 {
		goto P
	}
	aV = 0
	*I(p.Add(a, v(u(E))+12)) = aV
	*B(p.Add(a, v(u(E))+16)) = b(aV)
	dp = *I(p.Add(a, u(E)))
	Fn9058(m, dp)
	a = m.M
	*J(p.Add(a, u(E))) = 0
P:
	if aU == 0 {
		N = aR
		goto h
	}
	aW = aS
	aX = aT
	goto I
l:
	aQ = c + 236
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	Fn15228(m, aQ, dn)
	a = m.M
	aR = aa
	aS = ab
	aT = ac
	aU = ad
	goto O
q:
	dk = i(m.ExcTag)
	e7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = c + 248
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 1))))
	if dl != 1 {
		goto Q
	}
	aP = 0
	*I(p.Add(a, v(u(C))+12)) = aP
	*B(p.Add(a, v(u(C))+16)) = b(aP)
	dm = *I(p.Add(a, u(C)))
	Fn9058(m, dm)
	a = m.M
	*J(p.Add(a, u(C))) = 0
Q:
	{
		m.ExcTag = u(dk)
		m.ExcVals[0] = v(e7)
		m.ExcPending = 1
	}
	goto d
N:
	*J(p.Add(a, v(u(c))+240)) = 0
	W = c + 240
	*I(p.Add(a, v(u(c))+236)) = W
	cf = *I(p.Add(a, u(l0)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 664, 4)))
	ch = m.T0[cg].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto i
	}
	ay = Fn43548(m, cb, c+236, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto i
	}
	if ay == 0 {
		goto R
	}
	az = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(az)
	if az != 0 {
		aA = 0
		goto S
	}
	ck = Fn9923(m, l0)
	a = m.M
	aA = ck
S:
	aB = 0
	aa = aA
	ab = aB
	ac = 1
	ad = aB
	goto l
i:
	di = i(m.ExcTag)
	e6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = c + 236
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	Fn15228(m, aO, dj)
	a = m.M
	{
		m.ExcTag = u(di)
		m.ExcVals[0] = v(e6)
		m.ExcPending = 1
	}
	goto q
R:
	cl = *I(p.Add(a, v(u(c))+236))
	x = ay
	q = cl
	H = 0
	K = 1
T:
	aC = base.B2i32(q == W)
	if q == W {
		aa = x
		ab = H
		ac = K
		ad = aC
		goto l
	}
	e = Fn22287(m, c+212, q+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto i
	}
	g = Fn29655(m, c+200, e)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto r
	}
	h = Fn29655(m, c+188, c+224)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto s
	}
	cp = Fn18153(m, g, 234918)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	if cp == 0 {
		goto U
	}
	X = 1
	cr = Fn18153(m, h, 344966)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto c
	}
	if cr == 0 {
		goto V
	}
	y = x
	z = 1
	A = 0
	L = X
m:
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < c4 {
		goto W
	}
	c5 = *I(p.Add(a, u(h)))
	c6 = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, c5, c6&2147483647)
	a = m.M
W:
	c7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < c7 {
		goto X
	}
	c8 = *I(p.Add(a, u(g)))
	c9 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, c8, c9&2147483647)
	a = m.M
X:
	da = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < da {
		goto Y
	}
	db = *I(p.Add(a, v(u(e))+12))
	dc = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, db, dc&2147483647)
	a = m.M
Y:
	dd = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < dd {
		goto Z
	}
	de = *I(p.Add(a, u(e)))
	df = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, de, df&2147483647)
	a = m.M
Z:
	if L == 0 {
		aa = y
		ab = z
		ac = A
		ad = aC
		goto l
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if aM == 0 {
		goto aa
	}
	dg = Fn31424(m, aM)
	a = m.M
	aN = dg
ab:
	x = y
	q = aN
	H = z
	K = A
	goto T
t:
	y = aL
	z = H
	A = K
	L = 0
	goto m
r:
	cX = i(m.ExcTag)
	e5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < cY {
		goto ac
	}
	cZ = *I(p.Add(a, v(u(e))+12))
	c0 = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, cZ, c0&2147483647)
	a = m.M
ac:
	c1 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < c1 {
		goto ad
	}
	c2 = *I(p.Add(a, u(e)))
	c3 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, c2, c3&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(e5)
		m.ExcPending = 1
	}
	goto i
ae:
	aL = aK
	goto t
s:
	cT = i(m.ExcTag)
	e4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cU = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < cU {
		goto af
	}
	cV = *I(p.Add(a, u(g)))
	cW = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cV, cW&2147483647)
	a = m.M
af:
	{
		m.ExcTag = u(cT)
		m.ExcVals[0] = v(e4)
		m.ExcPending = 1
	}
	goto r
c:
	cP = i(m.ExcTag)
	e3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < cQ {
		goto ag
	}
	cR = *I(p.Add(a, u(h)))
	cS = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, cR, cS&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(e3)
		m.ExcPending = 1
	}
	goto s
U:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cI = i(*S(p.Add(a, v(u(c))+211)))
	cJ = *I(p.Add(a, u(l0)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 664, 4)))
	cL = m.T0[cK].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+164)) = cL
	if cI < 0 {
		goto ah
	}
	aI = g
ai:
	*I(p.Add(a, v(u(c))+160)) = aI
	Fn52178(m, 3558, 0, c+160)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	aJ = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aJ)
	if aJ != 0 {
		aK = 0
		goto aj
	}
	cO = Fn9923(m, l0)
	a = m.M
	aK = cO
aj:
	goto ae
V:
	ct = Fn18153(m, h, 100123)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	if ct != 0 {
		aD = 0
		y = x
		z = aD
		A = aD
		L = X
		goto m
	}
	cv = Fn18153(m, h, 474559)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	if cv != 0 {
		y = x
		z = H
		A = K
		L = X
		goto m
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cz = i(*S(p.Add(a, v(u(c))+211)))
	cA = i(*S(p.Add(a, v(u(c))+199)))
	cB = *I(p.Add(a, u(l0)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 664, 4)))
	cD = m.T0[cC].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+152)) = cD
	if cz < 0 {
		goto ak
	}
	aE = g
al:
	*I(p.Add(a, v(u(c))+148)) = aE
	if cA < 0 {
		goto am
	}
	aF = h
an:
	*I(p.Add(a, v(u(c))+144)) = aF
	Fn52178(m, 3559, 0, c+144)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	aG = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aG)
	if aG != 0 {
		aH = 0
		goto ao
	}
	cG = Fn9923(m, l0)
	a = m.M
	aH = cG
ao:
	aL = aH
	goto t
ak:
	aE = cx
	goto al
am:
	aF = cy
	goto an
ah:
	aI = cH
	goto ai
aa:
	Y = q
ap:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if Y != dh {
		Y = Z
		goto ap
	}
	aN = Z
	goto ab
a:
	eL = i(m.ExcTag)
	e8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if eM != 1 {
		goto aq
	}
	bj = 0
	*I(p.Add(a, v(u(f))+12)) = bj
	*B(p.Add(a, v(u(f))+16)) = b(bj)
	eN = *I(p.Add(a, u(f)))
	Fn9058(m, eN)
	a = m.M
	*J(p.Add(a, u(f))) = 0
aq:
	{
		m.ExcTag = u(eL)
		m.ExcVals[0] = v(e8)
		m.ExcPending = 1
	}
	goto d
J:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 8, 4)))
	dB = m.T0[dA].(func(*base.Module, i) i)(m, k)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 8, 4)))
	r = 0
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	switch dD {
	case 0, 1, 2:
		goto ar
	default:
	case 5, 6:
		goto as
	case 7, 10:
		goto at
	case 8, 11:
		goto au
	case 9, 12:
		goto av
	case 13:
		n = 1
		o = r
		goto e
	case 14, 15:
		goto aw
	}
u:
	if w&(w&(U&aX)|aW) != 1 {
		goto v
	}
	dP = *I(p.Add(a, u(k)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 96, 4)))
	dR = m.T0[dQ].(func(*base.Module, i) i)(m, k)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		goto v
	}
	dT = *I(p.Add(a, u(l0)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 664, 4)))
	dV = m.T0[dU].(func(*base.Module, i) i)(m, l0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = dV
	Fn52178(m, 3037, 0, c+32)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	a4 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a4)
	if a4 != 0 {
		a5 = 0
		goto ax
	}
	dY = Fn9923(m, l0)
	a = m.M
	a5 = dY
ax:
	l = a5
	goto b
e:
	if a1 == n {
		goto u
	}
	if base.B2i32(u(a1+-4) < 3)&o != 0 {
		goto u
	}
	dE = *I(p.Add(a, u(k)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 8, 4)))
	dG = m.T0[dF].(func(*base.Module, i) i)(m, k)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 4)))
	dJ = *I(p.Add(a, u(l0)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 664, 4)))
	dL = m.T0[dK].(func(*base.Module, i) i)(m, l0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+136)) = dL
	*I(p.Add(a, v(u(c))+132)) = dI
	*I(p.Add(a, v(u(c))+128)) = 780784
	Fn52178(m, 3516, 0, c+128)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	a2 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a2)
	if a2 != 0 {
		a3 = 0
		goto ay
	}
	dO = Fn9923(m, l0)
	a = m.M
	a3 = dO
ay:
	l = a3
	goto b
ar:
	n = 7
	o = 1
	goto e
av:
	n = 6
	o = r
	goto e
at:
	n = 5
	o = r
	goto e
au:
	n = 4
	o = r
	goto e
aw:
	n = 3
	o = r
	goto e
as:
	n = 2
	o = r
	goto e
v:
	if w == 0 {
		goto w
	}
	a6 = *I(p.Add(a, v(u(c))+272))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 128, 4)))
	fc = m.T0[d0].(func(*base.Module, i) d)(m, a6)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *I(p.Add(a, u(k)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(d2)), 100, 4)))
	d4 = m.T0[d3].(func(*base.Module, i, d, i, i, i) i)(m, k, fc, c+200, c+236, c+248)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 == 0 {
		goto w
	}
	d6 = i(*B(p.Add(a, v(u(c))+200)))
	if d6 != 1 {
		goto az
	}
	fd = *D(p.Add(a, v(u(c))+248))
	d7 = *I(p.Add(a, u(l0)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 664, 4)))
	d9 = m.T0[d8].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(c))+272))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 152, 4)))
	fe = m.T0[ec].(func(*base.Module, i, d) d)(m, a7, d(-3.141592653589793))
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(c))+272))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 152, 4)))
	ff = m.T0[ef].(func(*base.Module, i, d) d)(m, a8, d(3.141592653589793))
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ff
	*D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = fe
	*I(p.Add(a, v(u(c))+56)) = d9
	*D(p.Add(a, v(u(c))+48)) = fd
	Fn52178(m, 3616, 0, c+48)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	a9 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a9)
	if a9 != 0 {
		ba = 0
		goto aA
	}
	ei = Fn9923(m, l0)
	a = m.M
	ba = ei
aA:
	l = ba
	goto b
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15060140
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	eD = Fn36559(m, l1, eC+4)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto aB
	}
	bh = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bh)
	if bh != 0 {
		bi = 0
		goto aC
	}
	eF = Fn9923(m, l0)
	a = m.M
	bi = eF
aC:
	l = bi
	goto b
az:
	ej = i(*B(p.Add(a, v(u(c))+236)))
	if ej != 1 {
		goto aD
	}
	fg = *D(p.Add(a, v(u(c))+248))
	ek = *I(p.Add(a, u(l0)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 664, 4)))
	em = m.T0[el].(func(*base.Module, i) i)(m, l0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(c))+272))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 152, 4)))
	fh = m.T0[ep].(func(*base.Module, i, d) d)(m, bb, d(-1.5707963267948966))
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bc = *I(p.Add(a, v(u(c))+272))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 152, 4)))
	fi = m.T0[es].(func(*base.Module, i, d) d)(m, bc, d(1.5707963267948966))
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fi
	*D(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = fh
	*I(p.Add(a, v(u(c))+88)) = em
	*D(p.Add(a, v(u(c))+80)) = fg
	Fn52178(m, 3617, 0, c+80)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bd = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bd)
	if bd != 0 {
		be = 0
		goto aE
	}
	ev = Fn9923(m, l0)
	a = m.M
	be = ev
aE:
	l = be
	goto b
aD:
	ew = *I(p.Add(a, u(l0)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 664, 4)))
	ey = m.T0[ex].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+112)) = ey
	Fn52178(m, 3037, 0, c+112)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bf = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bf)
	if bf != 0 {
		bg = 0
		goto aF
	}
	eB = Fn9923(m, l0)
	a = m.M
	bg = eB
aF:
	l = bg
	goto b
aB:
	*I(p.Add(a, v(u(l1))+4)) = 0
	eG = *I(p.Add(a, u(l1)))
	eH = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, base.MemoryEA(m, v(u(eG)), 0, 4))) = eH
	eI = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = eI + 4
	eJ = Fn28763(m, l1, f)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn37749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bP, bQ, c, e, k, bR, bS, K, bT, bU, aA, aB, aC, bV, bW, bX i
	var bY, aD, bZ, aE, g, b0, b1, aF, aG, b2, b3, b4, b5, aH, L, b6 i
	var aI, N, aJ, O, b7, P, b8, b9, ca, cb, cc, cd, aK, Q, ce, aL i
	var R, cf, aM, S, cg, aN, T, ch, aO, U, ci, aP, V, cj, aQ, aR i
	var ck, cl, cm, cn, co, cp, aS, cq, cr, cs, ct, cu, cv, cw, cx, W i
	var X, cy, cz, cA, cB, cC, aT, cD, cE, Y, aU, aV, cF, cG, aW, Z i
	var cH, cI, cJ, n, o, aX, aY, aZ, a0, d, q, aa, f, a1, cK, cL i
	var r, a2, cM, s, ab, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, t i
	var a3, cX, a4, cY, cZ, w, ac, c0, c1, c2, c3, c4, c5, c6, c7, c8 i
	var c9, x, am, y, da, db, dc, dd, de, z, ad, df, dg, dh, di, dj i
	var dk, dl, dm, dn, do, A, dp, dq, C, ae, dr, ds, dt, du, dv, dw i
	var dx, dy, dz, dA, D, dB, a5, dC, dD, dE, a6, dF, dG, dH, an, dI i
	var dJ, dK, dL, dM, a7, a8, dN, a9, ba, dO, dP, dQ, dR, dS, dT, bb i
	var dU, dV, dW, dX, dY, bc, dZ, d0, d1, bd, be, d2, ao, d3, d4, ap i
	var bf, E, bg, aq, bh, af, bi, ar, d5, bj, d6, d7, d8, d9, ea, bk i
	var bl, eb, ec, ed, ee, ef, eg, eh, ei, bm, bn, ej, bo, ek, el, em i
	var en, bp, eo, bq, ep, eq, er, es, et, br, eu, ev, ew, bs, bt, ex i
	var as, ey, ez, at, bu, F, bv, au, bw, ag, bx, av, eA, by, eB, eC i
	var eD, eE, eF, bz, bA, eG, eH, eI, eJ, bB, bC, eK, eL, eM, eN, eO i
	var eP, G, eQ, eR, eS, bD, eT, eU, eV, eW, bE, ah, bF, bG, eX, eY i
	var eZ, e0, aw, e1, ax, ay, e2, e3, bH, ai, e4, bI, aj, bJ, e5, e6 i
	var ak, bK, bL, bM, l, e7, e8, bN, al i
	var az, bO, e9, fa, fb, fc j
	_, _, _ = b2, cX, eU
	bP = 0
	bQ = m.G0
	c = bQ - 192
	m.G0 = c
	e = Fn29445(m, c+6)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(bP)
	k = Fn29286(m, c+16, l0, l2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto v
	}
	bS = i(*B(p.Add(a, v(u(e))+9)))
	if bS != 0 {
		goto w
	}
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = K
	az = 0
	*J(p.Add(a, v(u(c))+88)) = az
	*B(p.Add(a, v(u(c))+84)) = b(K)
	*I(p.Add(a, v(u(c))+80)) = l1
	*I(p.Add(a, v(u(c))+76)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = K
	*J(p.Add(a, v(u(c))+156)) = az
	*I(p.Add(a, v(u(c))+152)) = K
	*J(p.Add(a, v(u(c))+144)) = az
	Fn29287(m, l0, c+103, c+156, l2, 0, 10)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto i
	}
	Fn35506(m, l1, c+103, c+144, l2, 1, 10)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+128)) = l2
	*I(p.Add(a, v(u(c))+124)) = l1
	*I(p.Add(a, v(u(c))+120)) = 1
	*I(p.Add(a, v(u(c))+116)) = l0
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+140)) = c + 76
	aA = 88
	*I(p.Add(a, v(u(c))+136)) = c + aA
	*I(p.Add(a, v(u(c))+132)) = c + 103
	*I(p.Add(a, v(u(c))+108)) = l2
	*I(p.Add(a, v(u(c))+104)) = l2
	aB = *I(p.Add(a, v(u(c))+160))
	aC = *I(p.Add(a, v(u(c))+156))
	bV = base.I32_div_s(aB-aC, aA)
	if u(bV) < 17 {
		goto x
	}
	bW = *I(p.Add(a, v(u(c))+148))
	bX = *I(p.Add(a, v(u(c))+144))
	bY = base.I32_div_s(bW-bX, i(88))
	if u(bY) < 17 {
		goto x
	}
	aD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = aD
	bO = 0
	*J(p.Add(a, v(u(c))+180)) = bO
	*I(p.Add(a, v(u(c))+176)) = aD
	*J(p.Add(a, v(u(c))+168)) = bO
	bZ = m.G0
	aE = 32
	g = bZ - aE
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(g))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = g
	*I(p.Add(a, v(u(g))+20)) = g + 8
	Fn29462(m, g+16)
	a = m.M
	m.G0 = g + aE
	Fn29289(m, c+156, c+24, c+180, c+108)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto q
	}
	Fn29289(m, c+144, c+24, c+168, c+108)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto q
	}
	aF = c + 108
	aG = c + 104
	b2 = Fn39139(m, c+24, c+180, c+168, 0, c+112, aF, aG, aF, aG)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto q
	}
	cf = m.G0
	aM = 16
	S = cf - aM
	m.G0 = S
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4))) = c + 168
	Fn29485(m, S+12)
	a = m.M
	m.G0 = S + aM
	cg = m.G0
	aN = 16
	T = cg - aN
	m.G0 = T
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4))) = c + 180
	Fn29485(m, T+12)
	a = m.M
	m.G0 = T + aN
y:
	ch = m.G0
	aO = 16
	U = ch - aO
	m.G0 = U
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4))) = c + 144
	Fn29451(m, U+12)
	a = m.M
	m.G0 = U + aO
	ci = m.G0
	aP = 16
	V = ci - aP
	m.G0 = V
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = c + 156
	Fn29451(m, V+12)
	a = m.M
	m.G0 = V + aP
	cj = i(*B(p.Add(a, v(u(e))+9)))
	if cj != 0 {
		goto e
	}
	aQ = *I(p.Add(a, v(u(c))+88))
	aR = *I(p.Add(a, v(u(c))+92))
	if aQ != aR {
		W = aQ
		X = aR
		goto K
	}
	ck = i(*B(p.Add(a, v(u(e))+3)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 44, 4)))
	cn = m.T0[cm].(func(*base.Module, i) i)(m, l0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if u(cn) < 2 {
		goto f
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aS = Fn30711(m, cp, l1, l2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if aS < 1 {
		goto L
	}
	cr = 1
	*B(p.Add(a, v(u(e))+9)) = b(cr)
L:
	if ck&255 != 70 {
		goto f
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if cs == 0 {
		goto f
	}
	if aS < 1 {
		goto f
	}
	ct = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((ct+-58)&255) {
		goto f
	}
	cu = 48
	*B(p.Add(a, v(u(e))+3)) = b(cu)
f:
	cv = i(*B(p.Add(a, v(u(e))+9)))
	if cv != 0 {
		goto e
	}
	cw = *I(p.Add(a, v(u(c))+92))
	cx = *I(p.Add(a, v(u(c))+88))
	W = cx
	X = cw
K:
	if W == X {
		n = W
		o = X
		goto z
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 44, 4)))
	cA = m.T0[cz].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	cC = 0
	*B(p.Add(a, v(u(c))+112)) = b(cC)
	aT = Fn13838(m, c+24, cA, c+112)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	Y = W
M:
	if Y == X {
		goto N
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Y+104)), 0, 4)))
	aV = cE + i(u(aU)>>3)&536870908
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	*I(p.Add(a, u(aV))) = i(j(i(1)<<(uint(aU)%32)) | j(cF))
	Y = Y + 168
	goto M
v:
	return 0
b:
	e7 = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e8 = m.G0
	bN = 16
	al = e8 - bN
	m.G0 = al
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4))) = c + 88
	Fn38668(m, al+12)
	a = m.M
	m.G0 = al + bN
	{
		m.ExcTag = u(e7)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	goto v
w:
	bJ = 0
	e5 = i(*B(p.Add(a, v(u(e))+9)))
	if e5 != 0 {
		l = bJ
		goto c
	}
	e6 = i(*B(p.Add(a, u(e))))
	if e6&255 != 70 {
		l = bJ
		goto c
	}
	ak = 1
	bK = i(*B(p.Add(a, v(u(e))+1)))
	if bK == 84 {
		l = ak
		goto c
	}
	if u((bK+-48)&255) < 10 {
		l = ak
		goto c
	}
	bL = i(*B(p.Add(a, v(u(e))+3)))
	if bL == 84 {
		l = ak
		goto c
	}
	if u((bL+-48)&255) < 10 {
		l = ak
		goto c
	}
	bM = i(*B(p.Add(a, v(u(e))+4)))
	l = base.B2i32(bM == 84) | base.B2i32(u((bM+-48)&255) < 10)
c:
	m.G0 = c + 192
	return l
i:
	cc = i(m.ExcTag)
	fa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cd = m.G0
	aK = 16
	Q = cd - aK
	m.G0 = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = c + 144
	Fn29451(m, Q+12)
	a = m.M
	m.G0 = Q + aK
	ce = m.G0
	aL = 16
	R = ce - aL
	m.G0 = R
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4))) = c + 156
	Fn29451(m, R+12)
	a = m.M
	m.G0 = R + aL
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(fa)
		m.ExcPending = 1
	}
	goto b
x:
	aJ = aB
	O = aC
O:
	if O == aJ {
		goto y
	}
	b7 = *I(p.Add(a, v(u(c))+144))
	P = b7
P:
	b8 = *I(p.Add(a, v(u(c))+148))
	if P == b8 {
		goto Q
	}
	b9 = Fn39140(m, c+112, O, P)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto i
	}
	if b9 != 0 {
		P = P + 88
		goto P
	}
	goto y
q:
	b4 = i(m.ExcTag)
	e9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = m.G0
	aH = 16
	L = b5 - aH
	m.G0 = L
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4))) = c + 168
	Fn29485(m, L+12)
	a = m.M
	m.G0 = L + aH
	b6 = m.G0
	aI = 16
	N = b6 - aI
	m.G0 = N
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4))) = c + 180
	Fn29485(m, N+12)
	a = m.M
	m.G0 = N + aI
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(e9)
		m.ExcPending = 1
	}
	goto i
Q:
	cb = *I(p.Add(a, v(u(c))+160))
	aJ = cb
	O = O + 88
	goto O
e:
	e4 = m.G0
	bI = 16
	aj = e4 - bI
	m.G0 = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4))) = c + 88
	Fn38668(m, aj+12)
	a = m.M
	m.G0 = aj + bI
	goto w
z:
	if n == o {
		goto e
	}
	Fn38661(m, n, o)
	a = m.M
	Fn38662(m, n, o)
	a = m.M
	Fn38663(m, n, o)
	a = m.M
	aX = 0
	*H(p.Add(a, v(u(c))+68)) = h(aX)
	*I(p.Add(a, v(u(c))+64)) = aX
	base.MemoryFill(m, c+24, i(0), i(37))
	aY = *I(p.Add(a, v(u(c))+88))
	aZ = *I(p.Add(a, v(u(c))+92))
	if aY == aZ {
		goto A
	}
	a0 = 0
	d = aY
	q = a0
	aa = a0
R:
	if d == aZ {
		goto S
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	if u(f+-5) < 4294967292 {
		ax = q
		ay = aa
		goto B
	}
	a1 = *I(p.Add(a, v(u(c))+44))
	if a1 != 0 {
		goto T
	}
	r = 1
U:
	*I(p.Add(a, v(u(c))+44)) = d + 36
	a2 = 0
	cM = *I(p.Add(a, v(u(c))+24))
	switch cM + -1 {
	case 0:
		goto V
	default:
		y = a2
	case 2:
		goto W
	}
j:
	da = i(*B(p.Add(a, v(u(c))+68)))
	if da != 1 {
		goto k
	}
	db = *I(p.Add(a, v(u(c))+52))
	switch db + -1 {
	case 0:
		goto X
	default:
	case 2:
		goto Y
	}
k:
	dq = i(*B(p.Add(a, v(u(c))+60)))
	if dq != 1 {
		goto g
	}
	C = *I(p.Add(a, v(u(c))+48))
	ae = 0
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if dr != ds {
		D = ae
		goto l
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if dt != du {
		D = ae
		goto l
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if dv == dw {
		goto Z
	}
	dx = Fn29699(m, d+56)
	a = m.M
	if dx == 0 {
		D = ae
		goto l
	}
	dy = *I(p.Add(a, v(u(C))+48))
	dz = *I(p.Add(a, v(u(d))+48))
	if dy+1 != dz {
		D = ae
		goto l
	}
Z:
	dA = Fn29651(m, C, d)
	a = m.M
	D = dA
l:
	if D != 0 {
		goto aa
	}
	dB = 1
	*B(p.Add(a, v(u(e))+9)) = b(dB)
	a5 = 0
	*B(p.Add(a, v(u(c))+60)) = b(a5)
	if r == a5 {
		goto C
	}
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if dC != 1 {
		goto r
	}
	dD = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((dD+-58)&255) {
		goto r
	}
	dE = 48
	*B(p.Add(a, v(u(e))+3)) = b(dE)
r:
	an = 0
	*I(p.Add(a, v(u(c))+24)) = an
	*H(p.Add(a, v(u(c))+68)) = h(an)
	*I(p.Add(a, v(u(c))+56)) = an
	dI = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+36)) = dI
C:
	switch f + -1 {
	default:
	case 1, 3:
		goto ab
	}
	eg = *I(p.Add(a, v(u(c))+32))
	eh = *I(p.Add(a, v(u(c))+36))
	ei = *I(p.Add(a, v(u(c))+24))
	bm = 0
	if f != 1 {
		bo = bm
		goto ac
	}
	bn = *I(p.Add(a, v(u(c))+56))
	if bn == 0 {
		goto D
	}
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 1))))
	if ej != 1 {
		goto D
	}
	bo = bn + -1
ac:
	*I(p.Add(a, v(u(c))+56)) = bo
D:
	if base.B2i32(eg == eh)&base.B2i32(ei == bm) != 0 {
		goto ad
	}
	if f != 3 {
		goto a
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 4)))
	if ek != 2 {
		goto a
	}
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if el&1 == 0 {
		goto a
	}
	em = i(*B(p.Add(a, v(u(e))+4)))
	if 245 < u((em+-58)&255) {
		goto a
	}
	en = 48
	*B(p.Add(a, v(u(e))+4)) = b(en)
a:
	eO = *I(p.Add(a, v(u(c))+56))
	if eO == 0 {
		goto ae
	}
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 1))))
	if eP != 1 {
		goto s
	}
ae:
	G = c + 24
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	bD = Fn29701(m, eR, eS, d+100)
	a = m.M
	eT = *I(p.Add(a, v(u(G))+12))
	if bD == eT {
		goto s
	}
	eU = Fn29702(m, c+32, bD)
	a = m.M
	*I(p.Add(a, v(u(G))+4)) = d
	*I(p.Add(a, u(G))) = eQ
s:
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, v(u(c))+48)) = d
	ax = f
	ay = d
B:
	e2 = i(*B(p.Add(a, v(u(e))+9)))
	if e2 == 0 {
		d = d + 168
		q = ax
		aa = ay
		goto R
	}
A:
	e3 = m.G0
	bH = 16
	ai = e3 - bH
	m.G0 = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4))) = c + 32
	Fn29697(m, ai+12)
	a = m.M
	m.G0 = ai + bH
	goto e
N:
	cG = m.G0
	aW = 16
	Z = cG - aW
	m.G0 = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4))) = aT
	Fn29780(m, Z+12)
	a = m.M
	m.G0 = Z + aW
	cH = i(*B(p.Add(a, v(u(e))+9)))
	if cH != 0 {
		goto e
	}
	cI = *I(p.Add(a, v(u(c))+92))
	cJ = *I(p.Add(a, v(u(c))+88))
	n = cJ
	o = cI
	goto z
S:
	bF = i(*B(p.Add(a, v(u(c))+60)))
	if q != 1 {
		goto af
	}
	if bF&1 == 0 {
		goto m
	}
af:
	if q == 2 {
		goto ag
	}
	if bF&1 == 0 {
		goto m
	}
ag:
	bG = 1
	*B(p.Add(a, v(u(e))+9)) = b(bG)
	eX = 0
	*B(p.Add(a, v(u(c))+60)) = b(eX)
	eY = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if eY != bG {
		goto m
	}
	eZ = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((eZ+-58)&255) {
		goto m
	}
	e0 = 48
	*B(p.Add(a, v(u(e))+3)) = b(e0)
m:
	aw = 0
	*I(p.Add(a, v(u(c))+24)) = aw
	*H(p.Add(a, v(u(c))+68)) = h(aw)
	*I(p.Add(a, v(u(c))+56)) = aw
	e1 = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+36)) = e1
	goto A
T:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	r = base.B2i32(cK != cL)
	goto U
E:
	eV = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eW = m.G0
	bE = 16
	ah = eW - bE
	m.G0 = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4))) = c + 32
	Fn29697(m, ah+12)
	a = m.M
	m.G0 = ah + bE
	{
		m.ExcTag = u(eV)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	goto b
W:
	a4 = 0
	switch f + -2 {
	case 0, 2:
		goto ah
	case 1:
		goto ai
	default:
		am = a4
	}
F:
	*I(p.Add(a, v(u(c))+24)) = 0
	y = am
	goto j
V:
	s = *I(p.Add(a, v(u(c))+28))
	ab = 0
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if cN != cO {
		t = ab
		goto n
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if cP != cQ {
		t = ab
		goto n
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if cR == cS {
		goto aj
	}
	cT = Fn29699(m, d+56)
	a = m.M
	if cT == 0 {
		t = ab
		goto n
	}
	cU = *I(p.Add(a, v(u(s))+48))
	cV = *I(p.Add(a, v(u(d))+48))
	if cU+1 != cV {
		t = ab
		goto n
	}
aj:
	cW = Fn29651(m, s, d)
	a = m.M
	t = cW
n:
	if t == 0 {
		a3 = 0
		*I(p.Add(a, v(u(c))+24)) = a3
		cX = *I(p.Add(a, v(u(c))+48))
		y = a3
		goto j
	}
	switch f + -2 {
	case 0, 2:
	default:
		y = a2
		goto j
	}
	*I(p.Add(a, v(u(c))+24)) = 0
	y = 1
	goto j
ah:
	w = *I(p.Add(a, v(u(c))+28))
	ac = 0
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if c0 != c1 {
		x = ac
		goto o
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if c2 != c3 {
		x = ac
		goto o
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if c4 == c5 {
		goto ak
	}
	c6 = Fn29699(m, d+56)
	a = m.M
	if c6 == 0 {
		x = ac
		goto o
	}
	c7 = *I(p.Add(a, v(u(w))+48))
	c8 = *I(p.Add(a, v(u(d))+48))
	if c7+1 != c8 {
		x = ac
		goto o
	}
ak:
	c9 = Fn29651(m, w, d)
	a = m.M
	x = c9
o:
	am = x
	goto F
ai:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4)))
	if cY != cZ {
		am = a4
		goto F
	}
	ax = q
	ay = aa
	goto B
t:
	dp = 0
	*H(p.Add(a, v(u(c))+68)) = h(dp)
	goto k
X:
	z = *I(p.Add(a, v(u(c))+48))
	ad = 0
	df = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if df != dg {
		A = ad
		goto p
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if dh != di {
		A = ad
		goto p
	}
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if dj == dk {
		goto al
	}
	dl = Fn29699(m, d+56)
	a = m.M
	if dl == 0 {
		A = ad
		goto p
	}
	dm = *I(p.Add(a, v(u(z))+48))
	dn = *I(p.Add(a, v(u(d))+48))
	if dm+1 != dn {
		A = ad
		goto p
	}
al:
	do = Fn29651(m, z, d)
	a = m.M
	A = do
p:
	if A != 0 {
		goto k
	}
	goto t
Y:
	if f != 3 {
		goto t
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	dd = *I(p.Add(a, v(u(c))+48))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 40, 4)))
	if dc != de {
		goto t
	}
	goto k
g:
	if r == 0 {
		goto C
	}
	goto r
aa:
	switch f + -1 {
	case 0:
		goto am
	default:
		goto g
	case 3:
	}
an:
	dH = 0
	*B(p.Add(a, v(u(c))+60)) = b(dH)
	goto g
am:
	a6 = *I(p.Add(a, v(u(c))+64))
	if a6 == 0 {
		goto g
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 4)))
	if dF != dG {
		goto g
	}
	goto an
ab:
	dJ = i(*B(p.Add(a, v(u(c))+68)))
	dK = *I(p.Add(a, v(u(c))+36))
	dL = *I(p.Add(a, v(u(c))+32))
	Fn38758(m, c+24, d)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto E
	}
	a7 = r | dJ
	if f != 2 {
		goto ao
	}
	a8 = *I(p.Add(a, v(u(c))+56))
	if a8 != 0 {
		goto ap
	}
	ba = 0
aq:
	if ba != 0 {
		goto h
	}
	dO = i(*B(p.Add(a, v(u(c))+60)))
	if dO&1 != 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+64)) = d + 100
	dP = 1
	*B(p.Add(a, v(u(c))+60)) = b(dP)
h:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 4)))
	if 1 < u(bb+-1) {
		goto G
	}
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if dU&1 == 0 {
		goto G
	}
	dV = i(*B(p.Add(a, v(u(e))+4)))
	if 245 < u((dV+-58)&255) {
		goto d
	}
	dW = 48
	*B(p.Add(a, v(u(e))+4)) = b(dW)
d:
	ef = 0
	*H(p.Add(a, v(u(c))+68)) = h(ef)
	goto s
ao:
	if a7&1 != 0 {
		goto ar
	}
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 1))))
	if dQ != 0 {
		goto as
	}
ar:
	dR = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+56)) = dR + 1
as:
	dS = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((dS+-58)&255) {
		goto h
	}
	dT = 49
	*B(p.Add(a, v(u(e))+1)) = b(dT)
	goto h
ap:
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 1))))
	if dN != 1 {
		goto h
	}
	a9 = a8 + -1
	*I(p.Add(a, v(u(c))+56)) = a9
	ba = base.B2i32(a9 != 0)
	goto aq
G:
	dX = i(*B(p.Add(a, v(u(e))+1)))
	if 245 < u((dX+-58)&255) {
		goto at
	}
	dY = 48
	*B(p.Add(a, v(u(e))+1)) = b(dY)
at:
	bc = 1
	if base.B2i32(bb != bc)&((y^-1)&base.B2i32(dL == dK))&a7 != bc {
		goto d
	}
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	if dZ == 1 {
		bk = 0
		goto H
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	bd = d0 + d1*44
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if -1 < be {
		goto au
	}
	ao = bd + 4
av:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d4 = *I(p.Add(a, v(u(d))+48))
	ap = 24
	bf = d3 + d4*ap
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	bg = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	bh = -24
	af = E + (bg-aq)*ap + bh
	bi = *I(p.Add(a, v(u(ao))+4))
	ar = E + (aq^-1)*ap + bh
	d5 = Fn38170(m, d, ar)
	a = m.M
	if d5 == bg {
		goto aw
	}
	bj = -24
	d6 = base.I32_div_s(bi-E, bj)
	d7 = base.I32_rem_u_s(aq+1, d6+-1)
	d8 = Fn38171(m, E, E+(0-d7)*24, bi, l2)
	a = m.M
	d9 = Fn38172(m, af, d, bf, af, ar, d8+bj, l2)
	a = m.M
	bl = d9
ax:
	if bl == 0 {
		goto d
	}
	eb = 1
	*B(p.Add(a, v(u(e))+9)) = b(eb)
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ec == 0 {
		goto d
	}
	ed = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((ed+-58)&255) {
		goto d
	}
	ee = 48
	*B(p.Add(a, v(u(e))+3)) = b(ee)
	goto d
H:
	bl = bk
	goto ax
au:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 28, 4)))
	ao = d2 + be*24
	goto av
aw:
	ea = Fn38173(m, af, d, bf, af, d, ar, l2)
	a = m.M
	bk = ea
	goto H
ad:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 4)))
	eo = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	bq = base.B2i32(u(bp+-1) < 2) & eo
	if bq != 1 {
		goto ay
	}
	ep = i(*B(p.Add(a, v(u(e))+4)))
	if 245 < u((ep+-58)&255) {
		goto u
	}
	eq = 48
	*B(p.Add(a, v(u(e))+4)) = b(eq)
u:
	if bp == 1 {
		goto a
	}
	et = i(*B(p.Add(a, v(u(c))+68)))
	br = r | et
	if br&1 == 0 {
		goto I
	}
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	if eu == 1 {
		bz = 0
		goto J
	}
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	bs = ev + ew*44
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if -1 < bt {
		goto az
	}
	as = bs + 4
aA:
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ez = *I(p.Add(a, v(u(d))+48))
	at = 24
	bu = ey + ez*at
	F = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	bv = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	bw = -24
	ag = F + (bv-au)*at + bw
	bx = *I(p.Add(a, v(u(as))+4))
	av = F + (au^-1)*at + bw
	eA = Fn38170(m, d, av)
	a = m.M
	if eA == bv {
		goto aB
	}
	by = -24
	eB = base.I32_div_s(bx-F, by)
	eC = base.I32_rem_u_s(au+1, eB+-1)
	eD = Fn38171(m, F, F+(0-eC)*24, bx, l2)
	a = m.M
	eE = Fn38172(m, ag, d, bu, ag, av, eD+by, l2)
	a = m.M
	bA = eE
aC:
	if bA == 0 {
		goto I
	}
	eG = 1
	*B(p.Add(a, v(u(e))+9)) = b(eG)
	Fn38758(m, c+24, d)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto E
	}
	eI = 0
	*H(p.Add(a, v(u(c))+68)) = h(eI)
	bB = 1
aD:
	bC = 1
	if (base.B2i32(f == 3)|(bq^bC))&br != bC {
		goto a
	}
	eK = i(*B(p.Add(a, u(k))))
	if eK != 1 {
		goto a
	}
	if bB == 0 {
		goto aE
	}
	eL = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((eL+-58)&255) {
		goto a
	}
	eM = 48
	*B(p.Add(a, v(u(e))+3)) = b(eM)
	goto a
ay:
	er = i(*B(p.Add(a, v(u(e))+1)))
	if 245 < u((er+-58)&255) {
		goto u
	}
	es = 48
	*B(p.Add(a, v(u(e))+1)) = b(es)
	goto u
I:
	eJ = 1
	*B(p.Add(a, v(u(c))+68)) = b(eJ)
	bB = 0
	goto aD
J:
	bA = bz
	goto aC
az:
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 28, 4)))
	as = ex + bt*24
	goto aA
aB:
	eF = Fn38173(m, ag, d, bu, ag, d, av, l2)
	a = m.M
	bz = eF
	goto J
aE:
	eN = 1
	*B(p.Add(a, v(u(c))+69)) = b(eN)
	goto a
}
func Fn37766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bH, bI, c, e, k, bJ, bK, K, bL, bM, aw, ax, ay, bN, bO, bP i
	var bQ, az, bR, aA, g, bS, bT, aB, aC, bU, bV, bW, bX, bY, aD, L i
	var bZ, N, b0, b1, b2, b3, b4, b5, aE, O, b6, aF, P, b7, b8, b9 i
	var aG, Q, ca, aH, R, cb, aI, aJ, cc, cd, ce, cf, cg, ch, aK, ci i
	var cj, ck, cl, cm, cn, co, cp, S, T, cq, cr, cs, ct, cu, aL, cv i
	var cw, U, aM, aN, cx, cy, aO, V, cz, cA, cB, n, o, aP, aQ, aR i
	var aS, d, q, W, f, aT, cC, cD, r, aU, cE, s, X, cF, cG, cH i
	var cI, cJ, cK, cL, cM, cN, cO, t, aV, cP, aW, cQ, cR, w, Y, cS i
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, x, ai, y, c2, c3, c4, c5 i
	var c6, z, Z, c7, c8, c9, da, db, dc, dd, de, df, dg, A, dh, di i
	var C, aa, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, D, dt, aX, du i
	var dv, dw, aY, dx, dy, dz, aj, dA, dB, dC, dD, dE, aZ, a0, dF, a1 i
	var a2, dG, dH, dI, dJ, dK, dL, a3, dM, dN, dO, dP, dQ, a4, dR, dS i
	var dT, a5, a6, dU, ak, dV, dW, al, a7, E, a8, am, a9, ab, ba, an i
	var dX, bb, dY, dZ, d0, d1, d2, bc, bd, d3, d4, d5, d6, d7, d8, d9 i
	var ea, be, bf, eb, bg, ec, ed, ee, ef, bh, eg, bi, eh, ei, ej, ek i
	var el, bj, em, en, eo, bk, bl, ep, ao, eq, er, ap, bm, F, bn, aq i
	var bo, ac, bp, ar, es, bq, et, eu, ev, ew, ex, br, bs, ey, ez, eA i
	var eB, bt, bu, eC, eD, eE, eF, eG, eH, G, eI, eJ, eK, bv, eL, eM i
	var eN, eO, bw, ad, bx, by, eP, eQ, eR, eS, as, eT, at, au, eU, eV i
	var bz, ae, eW, bA, af, bB, eX, eY, ag, bC, bD, bE, l, eZ, e0, bF i
	var ah i
	var av, bG, e1, e2, e3, e4 j
	_, _, _, _, _, _, _ = bU, bX, bY, b7, b8, cP, eM
	bH = 0
	bI = m.G0
	c = bI - 192
	m.G0 = c
	e = Fn29445(m, c+6)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(bH)
	k = Fn29298(m, c+16, l0, l2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto v
	}
	bK = i(*B(p.Add(a, v(u(e))+9)))
	if bK != 0 {
		goto w
	}
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = K
	av = 0
	*J(p.Add(a, v(u(c))+88)) = av
	*B(p.Add(a, v(u(c))+84)) = b(K)
	*I(p.Add(a, v(u(c))+80)) = l1
	*I(p.Add(a, v(u(c))+76)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = K
	*J(p.Add(a, v(u(c))+156)) = av
	*I(p.Add(a, v(u(c))+152)) = K
	*J(p.Add(a, v(u(c))+144)) = av
	Fn29299(m, l0, c+103, c+156, l2, 0, 10)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto i
	}
	Fn29307(m, l1, c+103, c+144, l2, 1, 10)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+128)) = l2
	*I(p.Add(a, v(u(c))+124)) = l1
	*I(p.Add(a, v(u(c))+120)) = 1
	*I(p.Add(a, v(u(c))+116)) = l0
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+140)) = c + 76
	aw = 88
	*I(p.Add(a, v(u(c))+136)) = c + aw
	*I(p.Add(a, v(u(c))+132)) = c + 103
	*I(p.Add(a, v(u(c))+108)) = l2
	*I(p.Add(a, v(u(c))+104)) = l2
	ax = *I(p.Add(a, v(u(c))+160))
	ay = *I(p.Add(a, v(u(c))+156))
	bN = base.I32_div_s(ax-ay, aw)
	if u(bN) < 17 {
		goto x
	}
	bO = *I(p.Add(a, v(u(c))+148))
	bP = *I(p.Add(a, v(u(c))+144))
	bQ = base.I32_div_s(bO-bP, i(88))
	if u(bQ) < 17 {
		goto x
	}
	az = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = az
	bG = 0
	*J(p.Add(a, v(u(c))+180)) = bG
	*I(p.Add(a, v(u(c))+176)) = az
	*J(p.Add(a, v(u(c))+168)) = bG
	bR = m.G0
	aA = 32
	g = bR - aA
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(g))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = g
	*I(p.Add(a, v(u(g))+20)) = g + 8
	Fn29865(m, g+16)
	a = m.M
	m.G0 = g + aA
	Fn29301(m, c+156, c+24, c+180, c+108)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto q
	}
	Fn29301(m, c+144, c+24, c+168, c+108)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto q
	}
	aB = c + 108
	aC = c + 104
	bU = Fn39198(m, c+24, c+180, c+168, 0, c+112, aB, aC, aB, aC)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto q
	}
	b7 = Fn29303(m, c+168)
	a = m.M
	b8 = Fn29303(m, c+180)
	a = m.M
y:
	b9 = m.G0
	aG = 16
	Q = b9 - aG
	m.G0 = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = c + 144
	Fn29851(m, Q+12)
	a = m.M
	m.G0 = Q + aG
	ca = m.G0
	aH = 16
	R = ca - aH
	m.G0 = R
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4))) = c + 156
	Fn29851(m, R+12)
	a = m.M
	m.G0 = R + aH
	cb = i(*B(p.Add(a, v(u(e))+9)))
	if cb != 0 {
		goto e
	}
	aI = *I(p.Add(a, v(u(c))+88))
	aJ = *I(p.Add(a, v(u(c))+92))
	if aI != aJ {
		S = aI
		T = aJ
		goto K
	}
	cc = i(*B(p.Add(a, v(u(e))+3)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 44, 4)))
	cf = m.T0[ce].(func(*base.Module, i) i)(m, l0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	if u(cf) < 2 {
		goto f
	}
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aK = Fn30373(m, ch, l1, l2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if aK < 1 {
		goto L
	}
	cj = 1
	*B(p.Add(a, v(u(e))+9)) = b(cj)
L:
	if cc&255 != 70 {
		goto f
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ck == 0 {
		goto f
	}
	if aK < 1 {
		goto f
	}
	cl = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((cl+-58)&255) {
		goto f
	}
	cm = 48
	*B(p.Add(a, v(u(e))+3)) = b(cm)
f:
	cn = i(*B(p.Add(a, v(u(e))+9)))
	if cn != 0 {
		goto e
	}
	co = *I(p.Add(a, v(u(c))+92))
	cp = *I(p.Add(a, v(u(c))+88))
	S = cp
	T = co
K:
	if S == T {
		n = S
		o = T
		goto z
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 44, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	cu = 0
	*B(p.Add(a, v(u(c))+112)) = b(cu)
	aL = Fn13838(m, c+24, cs, c+112)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	U = S
M:
	if U == T {
		goto N
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(U+104)), 0, 4)))
	aN = cw + i(u(aM)>>3)&536870908
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	*I(p.Add(a, u(aN))) = i(j(i(1)<<(uint(aM)%32)) | j(cx))
	U = U + 168
	goto M
v:
	return 0
b:
	eZ = i(m.ExcTag)
	e4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e0 = m.G0
	bF = 16
	ah = e0 - bF
	m.G0 = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4))) = c + 88
	Fn38911(m, ah+12)
	a = m.M
	m.G0 = ah + bF
	{
		m.ExcTag = u(eZ)
		m.ExcVals[0] = v(e4)
		m.ExcPending = 1
	}
	goto v
w:
	bB = 0
	eX = i(*B(p.Add(a, v(u(e))+9)))
	if eX != 0 {
		l = bB
		goto c
	}
	eY = i(*B(p.Add(a, u(e))))
	if eY&255 != 70 {
		l = bB
		goto c
	}
	ag = 1
	bC = i(*B(p.Add(a, v(u(e))+1)))
	if bC == 84 {
		l = ag
		goto c
	}
	if u((bC+-48)&255) < 10 {
		l = ag
		goto c
	}
	bD = i(*B(p.Add(a, v(u(e))+3)))
	if bD == 84 {
		l = ag
		goto c
	}
	if u((bD+-48)&255) < 10 {
		l = ag
		goto c
	}
	bE = i(*B(p.Add(a, v(u(e))+4)))
	l = base.B2i32(bE == 84) | base.B2i32(u((bE+-48)&255) < 10)
c:
	m.G0 = c + 192
	return l
i:
	b4 = i(m.ExcTag)
	e2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = m.G0
	aE = 16
	O = b5 - aE
	m.G0 = O
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = c + 144
	Fn29851(m, O+12)
	a = m.M
	m.G0 = O + aE
	b6 = m.G0
	aF = 16
	P = b6 - aF
	m.G0 = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4))) = c + 156
	Fn29851(m, P+12)
	a = m.M
	m.G0 = P + aF
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(e2)
		m.ExcPending = 1
	}
	goto b
x:
	aD = ax
	L = ay
O:
	if L == aD {
		goto y
	}
	bZ = *I(p.Add(a, v(u(c))+144))
	N = bZ
P:
	b0 = *I(p.Add(a, v(u(c))+148))
	if N == b0 {
		goto Q
	}
	b1 = Fn39199(m, c+112, L, N)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto i
	}
	if b1 != 0 {
		N = N + 88
		goto P
	}
	goto y
q:
	bW = i(m.ExcTag)
	e1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = Fn29303(m, c+168)
	a = m.M
	bY = Fn29303(m, c+180)
	a = m.M
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(e1)
		m.ExcPending = 1
	}
	goto i
Q:
	b3 = *I(p.Add(a, v(u(c))+160))
	aD = b3
	L = L + 88
	goto O
e:
	eW = m.G0
	bA = 16
	af = eW - bA
	m.G0 = af
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4))) = c + 88
	Fn38911(m, af+12)
	a = m.M
	m.G0 = af + bA
	goto w
z:
	if n == o {
		goto e
	}
	Fn38904(m, n, o)
	a = m.M
	Fn38905(m, n, o)
	a = m.M
	Fn38906(m, n, o)
	a = m.M
	aP = 0
	*H(p.Add(a, v(u(c))+68)) = h(aP)
	*I(p.Add(a, v(u(c))+64)) = aP
	base.MemoryFill(m, c+24, i(0), i(37))
	aQ = *I(p.Add(a, v(u(c))+88))
	aR = *I(p.Add(a, v(u(c))+92))
	if aQ == aR {
		goto A
	}
	aS = 0
	d = aQ
	q = aS
	W = aS
R:
	if d == aR {
		goto S
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	if u(f+-5) < 4294967292 {
		at = q
		au = W
		goto B
	}
	aT = *I(p.Add(a, v(u(c))+44))
	if aT != 0 {
		goto T
	}
	r = 1
U:
	*I(p.Add(a, v(u(c))+44)) = d + 36
	aU = 0
	cE = *I(p.Add(a, v(u(c))+24))
	switch cE + -1 {
	case 0:
		goto V
	default:
		y = aU
	case 2:
		goto W
	}
j:
	c2 = i(*B(p.Add(a, v(u(c))+68)))
	if c2 != 1 {
		goto k
	}
	c3 = *I(p.Add(a, v(u(c))+52))
	switch c3 + -1 {
	case 0:
		goto X
	default:
	case 2:
		goto Y
	}
k:
	di = i(*B(p.Add(a, v(u(c))+60)))
	if di != 1 {
		goto g
	}
	C = *I(p.Add(a, v(u(c))+48))
	aa = 0
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if dj != dk {
		D = aa
		goto l
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if dl != dm {
		D = aa
		goto l
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if dn == do {
		goto Z
	}
	dp = Fn29699(m, d+56)
	a = m.M
	if dp == 0 {
		D = aa
		goto l
	}
	dq = *I(p.Add(a, v(u(C))+48))
	dr = *I(p.Add(a, v(u(d))+48))
	if dq+1 != dr {
		D = aa
		goto l
	}
Z:
	ds = Fn30112(m, C, d)
	a = m.M
	D = ds
l:
	if D != 0 {
		goto aa
	}
	dt = 1
	*B(p.Add(a, v(u(e))+9)) = b(dt)
	aX = 0
	*B(p.Add(a, v(u(c))+60)) = b(aX)
	if r == aX {
		goto C
	}
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if du != 1 {
		goto r
	}
	dv = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((dv+-58)&255) {
		goto r
	}
	dw = 48
	*B(p.Add(a, v(u(e))+3)) = b(dw)
r:
	aj = 0
	*I(p.Add(a, v(u(c))+24)) = aj
	*H(p.Add(a, v(u(c))+68)) = h(aj)
	*I(p.Add(a, v(u(c))+56)) = aj
	dA = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+36)) = dA
C:
	switch f + -1 {
	default:
	case 1, 3:
		goto ab
	}
	d8 = *I(p.Add(a, v(u(c))+32))
	d9 = *I(p.Add(a, v(u(c))+36))
	ea = *I(p.Add(a, v(u(c))+24))
	be = 0
	if f != 1 {
		bg = be
		goto ac
	}
	bf = *I(p.Add(a, v(u(c))+56))
	if bf == 0 {
		goto D
	}
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 1))))
	if eb != 1 {
		goto D
	}
	bg = bf + -1
ac:
	*I(p.Add(a, v(u(c))+56)) = bg
D:
	if base.B2i32(d8 == d9)&base.B2i32(ea == be) != 0 {
		goto ad
	}
	if f != 3 {
		goto a
	}
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 4)))
	if ec != 2 {
		goto a
	}
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ed&1 == 0 {
		goto a
	}
	ee = i(*B(p.Add(a, v(u(e))+4)))
	if 245 < u((ee+-58)&255) {
		goto a
	}
	ef = 48
	*B(p.Add(a, v(u(e))+4)) = b(ef)
a:
	eG = *I(p.Add(a, v(u(c))+56))
	if eG == 0 {
		goto ae
	}
	eH = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 1))))
	if eH != 1 {
		goto s
	}
ae:
	G = c + 24
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	bv = Fn30139(m, eJ, eK, d+100)
	a = m.M
	eL = *I(p.Add(a, v(u(G))+12))
	if bv == eL {
		goto s
	}
	eM = Fn30140(m, c+32, bv)
	a = m.M
	*I(p.Add(a, v(u(G))+4)) = d
	*I(p.Add(a, u(G))) = eI
s:
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, v(u(c))+48)) = d
	at = f
	au = d
B:
	eU = i(*B(p.Add(a, v(u(e))+9)))
	if eU == 0 {
		d = d + 168
		q = at
		W = au
		goto R
	}
A:
	eV = m.G0
	bz = 16
	ae = eV - bz
	m.G0 = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4))) = c + 32
	Fn30136(m, ae+12)
	a = m.M
	m.G0 = ae + bz
	goto e
N:
	cy = m.G0
	aO = 16
	V = cy - aO
	m.G0 = V
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = aL
	Fn29780(m, V+12)
	a = m.M
	m.G0 = V + aO
	cz = i(*B(p.Add(a, v(u(e))+9)))
	if cz != 0 {
		goto e
	}
	cA = *I(p.Add(a, v(u(c))+92))
	cB = *I(p.Add(a, v(u(c))+88))
	n = cB
	o = cA
	goto z
S:
	bx = i(*B(p.Add(a, v(u(c))+60)))
	if q != 1 {
		goto af
	}
	if bx&1 == 0 {
		goto m
	}
af:
	if q == 2 {
		goto ag
	}
	if bx&1 == 0 {
		goto m
	}
ag:
	by = 1
	*B(p.Add(a, v(u(e))+9)) = b(by)
	eP = 0
	*B(p.Add(a, v(u(c))+60)) = b(eP)
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if eQ != by {
		goto m
	}
	eR = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((eR+-58)&255) {
		goto m
	}
	eS = 48
	*B(p.Add(a, v(u(e))+3)) = b(eS)
m:
	as = 0
	*I(p.Add(a, v(u(c))+24)) = as
	*H(p.Add(a, v(u(c))+68)) = h(as)
	*I(p.Add(a, v(u(c))+56)) = as
	eT = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+36)) = eT
	goto A
T:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	r = base.B2i32(cC != cD)
	goto U
E:
	eN = i(m.ExcTag)
	e3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eO = m.G0
	bw = 16
	ad = eO - bw
	m.G0 = ad
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4))) = c + 32
	Fn30136(m, ad+12)
	a = m.M
	m.G0 = ad + bw
	{
		m.ExcTag = u(eN)
		m.ExcVals[0] = v(e3)
		m.ExcPending = 1
	}
	goto b
W:
	aW = 0
	switch f + -2 {
	case 0, 2:
		goto ah
	case 1:
		goto ai
	default:
		ai = aW
	}
F:
	*I(p.Add(a, v(u(c))+24)) = 0
	y = ai
	goto j
V:
	s = *I(p.Add(a, v(u(c))+28))
	X = 0
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if cF != cG {
		t = X
		goto n
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if cH != cI {
		t = X
		goto n
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if cJ == cK {
		goto aj
	}
	cL = Fn29699(m, d+56)
	a = m.M
	if cL == 0 {
		t = X
		goto n
	}
	cM = *I(p.Add(a, v(u(s))+48))
	cN = *I(p.Add(a, v(u(d))+48))
	if cM+1 != cN {
		t = X
		goto n
	}
aj:
	cO = Fn30112(m, s, d)
	a = m.M
	t = cO
n:
	if t == 0 {
		aV = 0
		*I(p.Add(a, v(u(c))+24)) = aV
		cP = *I(p.Add(a, v(u(c))+48))
		y = aV
		goto j
	}
	switch f + -2 {
	case 0, 2:
	default:
		y = aU
		goto j
	}
	*I(p.Add(a, v(u(c))+24)) = 0
	y = 1
	goto j
ah:
	w = *I(p.Add(a, v(u(c))+28))
	Y = 0
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if cS != cT {
		x = Y
		goto o
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if cU != cV {
		x = Y
		goto o
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if cW == cX {
		goto ak
	}
	cY = Fn29699(m, d+56)
	a = m.M
	if cY == 0 {
		x = Y
		goto o
	}
	cZ = *I(p.Add(a, v(u(w))+48))
	c0 = *I(p.Add(a, v(u(d))+48))
	if cZ+1 != c0 {
		x = Y
		goto o
	}
ak:
	c1 = Fn30112(m, w, d)
	a = m.M
	x = c1
o:
	ai = x
	goto F
ai:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	if cQ != cR {
		ai = aW
		goto F
	}
	at = q
	au = W
	goto B
t:
	dh = 0
	*H(p.Add(a, v(u(c))+68)) = h(dh)
	goto k
X:
	z = *I(p.Add(a, v(u(c))+48))
	Z = 0
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if c7 != c8 {
		A = Z
		goto p
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if c9 != da {
		A = Z
		goto p
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if db == dc {
		goto al
	}
	dd = Fn29699(m, d+56)
	a = m.M
	if dd == 0 {
		A = Z
		goto p
	}
	de = *I(p.Add(a, v(u(z))+48))
	df = *I(p.Add(a, v(u(d))+48))
	if de+1 != df {
		A = Z
		goto p
	}
al:
	dg = Fn30112(m, z, d)
	a = m.M
	A = dg
p:
	if A != 0 {
		goto k
	}
	goto t
Y:
	if f != 3 {
		goto t
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	c5 = *I(p.Add(a, v(u(c))+48))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 40, 4)))
	if c4 != c6 {
		goto t
	}
	goto k
g:
	if r == 0 {
		goto C
	}
	goto r
aa:
	switch f + -1 {
	case 0:
		goto am
	default:
		goto g
	case 3:
	}
an:
	dz = 0
	*B(p.Add(a, v(u(c))+60)) = b(dz)
	goto g
am:
	aY = *I(p.Add(a, v(u(c))+64))
	if aY == 0 {
		goto g
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 4)))
	if dx != dy {
		goto g
	}
	goto an
ab:
	dB = i(*B(p.Add(a, v(u(c))+68)))
	dC = *I(p.Add(a, v(u(c))+36))
	dD = *I(p.Add(a, v(u(c))+32))
	Fn39001(m, c+24, d)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto E
	}
	aZ = r | dB
	if f != 2 {
		goto ao
	}
	a0 = *I(p.Add(a, v(u(c))+56))
	if a0 != 0 {
		goto ap
	}
	a2 = 0
aq:
	if a2 != 0 {
		goto h
	}
	dG = i(*B(p.Add(a, v(u(c))+60)))
	if dG&1 != 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+64)) = d + 100
	dH = 1
	*B(p.Add(a, v(u(c))+60)) = b(dH)
h:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 4)))
	if 1 < u(a3+-1) {
		goto G
	}
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if dM&1 == 0 {
		goto G
	}
	dN = i(*B(p.Add(a, v(u(e))+4)))
	if 245 < u((dN+-58)&255) {
		goto d
	}
	dO = 48
	*B(p.Add(a, v(u(e))+4)) = b(dO)
d:
	d7 = 0
	*H(p.Add(a, v(u(c))+68)) = h(d7)
	goto s
ao:
	if aZ&1 != 0 {
		goto ar
	}
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 1))))
	if dI != 0 {
		goto as
	}
ar:
	dJ = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+56)) = dJ + 1
as:
	dK = i(*B(p.Add(a, v(u(e))+1)))
	if 246 < u((dK+-58)&255) {
		goto h
	}
	dL = 49
	*B(p.Add(a, v(u(e))+1)) = b(dL)
	goto h
ap:
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 1))))
	if dF != 1 {
		goto h
	}
	a1 = a0 + -1
	*I(p.Add(a, v(u(c))+56)) = a1
	a2 = base.B2i32(a1 != 0)
	goto aq
G:
	dP = i(*B(p.Add(a, v(u(e))+1)))
	if 245 < u((dP+-58)&255) {
		goto at
	}
	dQ = 48
	*B(p.Add(a, v(u(e))+1)) = b(dQ)
at:
	a4 = 1
	if base.B2i32(a3 != a4)&((y^-1)&base.B2i32(dD == dC))&aZ != a4 {
		goto d
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	if dR == 1 {
		bc = 0
		goto H
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	a5 = dS + dT*44
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if -1 < a6 {
		goto au
	}
	ak = a5 + 4
av:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	dW = *I(p.Add(a, v(u(d))+48))
	al = 24
	a7 = dV + dW*al
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	a8 = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	a9 = -24
	ab = E + (a8-am)*al + a9
	ba = *I(p.Add(a, v(u(ak))+4))
	an = E + (am^-1)*al + a9
	dX = Fn30294(m, d, an)
	a = m.M
	if dX == a8 {
		goto aw
	}
	bb = -24
	dY = base.I32_div_s(ba-E, bb)
	dZ = base.I32_rem_u_s(am+1, dY+-1)
	d0 = Fn38477(m, E, E+(0-dZ)*24, ba, l2)
	a = m.M
	d1 = Fn38478(m, ab, d, a7, ab, an, d0+bb, l2)
	a = m.M
	bd = d1
ax:
	if bd == 0 {
		goto d
	}
	d3 = 1
	*B(p.Add(a, v(u(e))+9)) = b(d3)
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if d4 == 0 {
		goto d
	}
	d5 = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((d5+-58)&255) {
		goto d
	}
	d6 = 48
	*B(p.Add(a, v(u(e))+3)) = b(d6)
	goto d
H:
	bd = bc
	goto ax
au:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 28, 4)))
	ak = dU + a6*24
	goto av
aw:
	d2 = Fn38479(m, ab, d, a7, ab, d, an, l2)
	a = m.M
	bc = d2
	goto H
ad:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 4)))
	eg = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	bi = base.B2i32(u(bh+-1) < 2) & eg
	if bi != 1 {
		goto ay
	}
	eh = i(*B(p.Add(a, v(u(e))+4)))
	if 245 < u((eh+-58)&255) {
		goto u
	}
	ei = 48
	*B(p.Add(a, v(u(e))+4)) = b(ei)
u:
	if bh == 1 {
		goto a
	}
	el = i(*B(p.Add(a, v(u(c))+68)))
	bj = r | el
	if bj&1 == 0 {
		goto I
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	if em == 1 {
		br = 0
		goto J
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	bk = en + eo*44
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	if -1 < bl {
		goto az
	}
	ao = bk + 4
aA:
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	er = *I(p.Add(a, v(u(d))+48))
	ap = 24
	bm = eq + er*ap
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	bn = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	bo = -24
	ac = F + (bn-aq)*ap + bo
	bp = *I(p.Add(a, v(u(ao))+4))
	ar = F + (aq^-1)*ap + bo
	es = Fn30294(m, d, ar)
	a = m.M
	if es == bn {
		goto aB
	}
	bq = -24
	et = base.I32_div_s(bp-F, bq)
	eu = base.I32_rem_u_s(aq+1, et+-1)
	ev = Fn38477(m, F, F+(0-eu)*24, bp, l2)
	a = m.M
	ew = Fn38478(m, ac, d, bm, ac, ar, ev+bq, l2)
	a = m.M
	bs = ew
aC:
	if bs == 0 {
		goto I
	}
	ey = 1
	*B(p.Add(a, v(u(e))+9)) = b(ey)
	Fn39001(m, c+24, d)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto E
	}
	eA = 0
	*H(p.Add(a, v(u(c))+68)) = h(eA)
	bt = 1
aD:
	bu = 1
	if (base.B2i32(f == 3)|(bi^bu))&bj != bu {
		goto a
	}
	eC = i(*B(p.Add(a, u(k))))
	if eC != 1 {
		goto a
	}
	if bt == 0 {
		goto aE
	}
	eD = i(*B(p.Add(a, v(u(e))+3)))
	if 245 < u((eD+-58)&255) {
		goto a
	}
	eE = 48
	*B(p.Add(a, v(u(e))+3)) = b(eE)
	goto a
ay:
	ej = i(*B(p.Add(a, v(u(e))+1)))
	if 245 < u((ej+-58)&255) {
		goto u
	}
	ek = 48
	*B(p.Add(a, v(u(e))+1)) = b(ek)
	goto u
I:
	eB = 1
	*B(p.Add(a, v(u(c))+68)) = b(eB)
	bt = 0
	goto aD
J:
	bs = br
	goto aC
az:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 28, 4)))
	ao = ep + bl*24
	goto aA
aB:
	ex = Fn38479(m, ac, d, bm, ac, d, ar, l2)
	a = m.M
	br = ex
	goto J
aE:
	eF = 1
	*B(p.Add(a, v(u(c))+69)) = b(eF)
	goto a
}
func Fn41482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var e, aa, a, g, ab, ac, H, K, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, L, N, au, av, aw, ax, O i
	var P, ay, Q, c, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, A, h, aR, B, k, aS, C, l, aT, aU i
	var R, n, aV, S, o, aW, T, q, E, r, aX, F, s, aY, G, t i
	var aZ, a0, U, w, a1, V, x, a2, W, y i
	var f, X, Y, a3, a4, z, a5 j
	var a6, a7, Z d
	e = 0
	f = 0
	aa = m.G0
	a = aa - 224
	m.G0 = a
	g = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = g
	*I(p.Add(b, v(u(a))+176)) = g
	X = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = X
	Y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = Y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = X
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = Y
	*I(p.Add(b, v(u(a))+152)) = g
	*I(p.Add(b, v(u(a))+128)) = g
	a3 = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = a3
	a4 = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = a4
	a6 = *D(p.Add(b, v(u(l0))+8))
	a7 = *D(p.Add(b, v(u(l0))+32))
	Z = base.F64_mul(base.F64_add(a6, a7), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = Z
	*D(p.Add(b, v(u(a))+136)) = Z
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
	Fn41486(m, a+176, a+128, l1, a+116, a+104, a+92)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn41487(m, a+176, a+128, l2, a+80, a+68, a+56, l6)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = *I(p.Add(b, v(u(a))+92))
	K = *I(p.Add(b, v(u(a))+96))
	if H == K {
		goto g
	}
	if u(K-H) < 64 {
		goto d
	}
	if 99 < u(l3) {
		goto d
	}
	ad = *I(p.Add(b, v(u(a))+60))
	ae = *I(p.Add(b, v(u(a))+56))
	if u(ad-ae) < 241 {
		goto d
	}
	Fn41488(m, a+8, a+92)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn41489(m, a+8, a+56, l5)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn41490(m, a+8, a+92, a+56, l3, l4, l5, l6)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	aj = *I(p.Add(b, v(u(a))+84))
	ak = *I(p.Add(b, v(u(a))+80))
	if u(aj-ak) < 256 {
		goto b
	}
	al = *I(p.Add(b, v(u(a))+72))
	am = *I(p.Add(b, v(u(a))+68))
	if u(al-am) < 256 {
		goto b
	}
	if 99 < u(l3) {
		goto b
	}
	an = *I(p.Add(b, v(u(a))+96))
	ao = *I(p.Add(b, v(u(a))+92))
	if u(an-ao) < 61 {
		goto b
	}
	Fn41488(m, a+8, a+92)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn41490(m, a+8, a+92, a+80, l3, l4, l5, l6)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn41490(m, a+8, a+92, a+68, l3, l4, l5, l6)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	L = *I(p.Add(b, v(u(a))+56))
	N = *I(p.Add(b, v(u(a))+60))
	if L == N {
		goto h
	}
	au = *I(p.Add(b, v(u(a))+120))
	av = *I(p.Add(b, v(u(a))+116))
	if u(au-av) < 64 {
		goto c
	}
	aw = *I(p.Add(b, v(u(a))+108))
	ax = *I(p.Add(b, v(u(a))+104))
	if u(aw-ax) < 64 {
		goto c
	}
	if 99 < u(l3) {
		goto c
	}
	if u(N-L) < 241 {
		goto c
	}
	z = 9221120237041090560
	*J(p.Add(b, v(u(a))+24)) = z
	*J(p.Add(b, v(u(a))+16)) = z
	*J(p.Add(b, v(u(a))+48)) = z
	*J(p.Add(b, v(u(a))+40)) = z
	O = 10841392
	*I(p.Add(b, v(u(a))+8)) = O
	*I(p.Add(b, v(u(a))+32)) = O
	P = 8
	ay = m.G0
	Q = 32
	c = ay - Q
	m.G0 = c
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(c))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 4))) = a + P
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(b, v(u(c))+20)) = c + P
	Fn32855(m, c+16)
	b = m.M
	m.G0 = c + Q
	Fn41489(m, a+8, a+56, l5)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn41490(m, a+8, a+116, a+56, l3, l4, l5, l6)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn41490(m, a+8, a+104, a+56, l3, l4, l5, l6)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	aE = *I(p.Add(b, v(u(a))+120))
	aF = *I(p.Add(b, v(u(a))+116))
	if u(aE-aF) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	aG = *I(p.Add(b, v(u(a))+84))
	aH = *I(p.Add(b, v(u(a))+80))
	if u(aG-aH) < 241 {
		goto e
	}
	Fn41490(m, a+176, a+116, a+80, l3, l4, l5, l6)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
k:
	aK = *I(p.Add(b, v(u(a))+108))
	aL = *I(p.Add(b, v(u(a))+104))
	if u(aK-aL) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+72))
	aN = *I(p.Add(b, v(u(a))+68))
	if u(aM-aN) < 241 {
		goto f
	}
	Fn41490(m, a+128, a+104, a+68, l3, l4, l5, l6)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
i:
	E = a + 56
	r = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 0, 4)))
	if r == 0 {
		goto l
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4))) = r
	aX = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 8, 4)))
	Fn9018(m, r, aX-r)
	b = m.M
l:
	F = a + 68
	s = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 0, 4)))
	if s == 0 {
		goto m
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4))) = s
	aY = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 8, 4)))
	Fn9018(m, s, aY-s)
	b = m.M
m:
	G = a + 80
	t = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 4)))
	if t == 0 {
		goto n
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4))) = t
	aZ = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9018(m, t, aZ-t)
	b = m.M
n:
	a0 = m.G0
	U = 16
	w = a0 - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn34110(m, w+12)
	b = m.M
	m.G0 = w + U
	a1 = m.G0
	V = 16
	x = a1 - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn34110(m, x+12)
	b = m.M
	m.G0 = x + V
	a2 = m.G0
	W = 16
	y = a2 - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn34110(m, y+12)
	b = m.M
	m.G0 = y + W
	m.G0 = a + 224
	return
a:
	aQ = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	A = a + 56
	h = *I(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 4)))
	if h == 0 {
		goto o
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 4, 4))) = h
	aR = *I(p.Add(b, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn9018(m, h, aR-h)
	b = m.M
o:
	B = a + 68
	k = *I(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 4)))
	if k == 0 {
		goto p
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(B)), 4, 4))) = k
	aS = *I(p.Add(b, base.MemoryEA(m, v(u(B)), 8, 4)))
	Fn9018(m, k, aS-k)
	b = m.M
p:
	C = a + 80
	l = *I(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 4)))
	if l == 0 {
		goto q
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(C)), 4, 4))) = l
	aT = *I(p.Add(b, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn9018(m, l, aT-l)
	b = m.M
q:
	aU = m.G0
	R = 16
	n = aU - R
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn34110(m, n+12)
	b = m.M
	m.G0 = n + R
	aV = m.G0
	S = 16
	o = aV - S
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn34110(m, o+12)
	b = m.M
	m.G0 = o + S
	aW = m.G0
	T = 16
	q = aW - T
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn34110(m, q+12)
	b = m.M
	m.G0 = q + T
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	return
d:
	Fn41491(m, a+92, a+56, l4)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto j
b:
	Fn41491(m, a+92, a+80, l4)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn41491(m, a+92, a+68, l4)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto g
c:
	Fn41491(m, a+116, a+56, l4)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn41491(m, a+104, a+56, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto h
e:
	Fn41491(m, a+116, a+80, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto k
f:
	Fn41491(m, a+104, a+68, l4)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn41490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var f, ad, a, h, K, L, ae, af, c, N, O, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, P, Q, ax, ay i
	var az, aA, R, S, aB, T, e, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, B, k, aU, C, l, aV, E i
	var n, aW, aX, U, o, aY, V, q, aZ, W, r, F, s, a0, G, t i
	var a1, H, w, a2, a3, X, x, a4, Y, y, a5, Z, z i
	var g, a6, a7, aa, ab, A, a8 j
	var a9, ba, ac d
	f = 0
	g = 0
	ad = m.G0
	a = ad - 224
	m.G0 = a
	h = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = h
	*I(p.Add(b, v(u(a))+176)) = h
	K = l0 + 16
	a6 = *J(p.Add(b, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = a6
	L = l0 + 40
	a7 = *J(p.Add(b, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = a7
	*I(p.Add(b, v(u(a))+152)) = h
	*I(p.Add(b, v(u(a))+128)) = h
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ab
	*J(p.Add(b, v(u(a))+136)) = aa
	*J(p.Add(b, v(u(a))+160)) = ab
	a9 = *D(p.Add(b, u(K)))
	ba = *D(p.Add(b, u(L)))
	ac = base.F64_mul(base.F64_add(a9, ba), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ac
	*D(p.Add(b, v(u(a))+144)) = ac
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = g
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = g
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = g
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = g
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = g
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = g
	Fn41486(m, a+176, a+128, l1, a+116, a+104, a+92)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn41487(m, a+176, a+128, l2, a+80, a+68, a+56, l6)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = l3 + 1
	N = *I(p.Add(b, v(u(a))+92))
	O = *I(p.Add(b, v(u(a))+96))
	if N == O {
		goto g
	}
	if u(O-N) < 64 {
		goto d
	}
	if 99 < u(c) {
		goto d
	}
	ag = *I(p.Add(b, v(u(a))+60))
	ah = *I(p.Add(b, v(u(a))+56))
	if u(ag-ah) < 241 {
		goto d
	}
	Fn41494(m, a+8, a+92)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn41489(m, a+8, a+56, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn41495(m, a+8, a+92, a+56, c, l4, l5, l6)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
j:
	am = *I(p.Add(b, v(u(a))+84))
	an = *I(p.Add(b, v(u(a))+80))
	if u(am-an) < 256 {
		goto b
	}
	ao = *I(p.Add(b, v(u(a))+72))
	ap = *I(p.Add(b, v(u(a))+68))
	if u(ao-ap) < 256 {
		goto b
	}
	if 99 < u(c) {
		goto b
	}
	aq = *I(p.Add(b, v(u(a))+96))
	ar = *I(p.Add(b, v(u(a))+92))
	if u(aq-ar) < 61 {
		goto b
	}
	Fn41494(m, a+8, a+92)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn41495(m, a+8, a+92, a+80, c, l4, l5, l6)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn41495(m, a+8, a+92, a+68, c, l4, l5, l6)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
g:
	P = *I(p.Add(b, v(u(a))+56))
	Q = *I(p.Add(b, v(u(a))+60))
	if P == Q {
		goto h
	}
	ax = *I(p.Add(b, v(u(a))+120))
	ay = *I(p.Add(b, v(u(a))+116))
	if u(ax-ay) < 64 {
		goto c
	}
	az = *I(p.Add(b, v(u(a))+108))
	aA = *I(p.Add(b, v(u(a))+104))
	if u(az-aA) < 64 {
		goto c
	}
	if 99 < u(c) {
		goto c
	}
	if u(Q-P) < 241 {
		goto c
	}
	A = 9221120237041090560
	*J(p.Add(b, v(u(a))+24)) = A
	*J(p.Add(b, v(u(a))+16)) = A
	*J(p.Add(b, v(u(a))+48)) = A
	*J(p.Add(b, v(u(a))+40)) = A
	R = 10841392
	*I(p.Add(b, v(u(a))+8)) = R
	*I(p.Add(b, v(u(a))+32)) = R
	S = 8
	aB = m.G0
	T = 32
	e = aB - T
	m.G0 = e
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(e))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 4))) = a + S
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 24, 4))) = e
	*I(p.Add(b, v(u(e))+20)) = e + S
	Fn32855(m, e+16)
	b = m.M
	m.G0 = e + T
	Fn41489(m, a+8, a+56, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn41495(m, a+8, a+116, a+56, c, l4, l5, l6)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn41495(m, a+8, a+104, a+56, c, l4, l5, l6)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	aH = *I(p.Add(b, v(u(a))+120))
	aI = *I(p.Add(b, v(u(a))+116))
	if u(aH-aI) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	aJ = *I(p.Add(b, v(u(a))+84))
	aK = *I(p.Add(b, v(u(a))+80))
	if u(aJ-aK) < 241 {
		goto e
	}
	Fn41495(m, a+176, a+116, a+80, c, l4, l5, l6)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
k:
	aN = *I(p.Add(b, v(u(a))+108))
	aO = *I(p.Add(b, v(u(a))+104))
	if u(aN-aO) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aP = *I(p.Add(b, v(u(a))+72))
	aQ = *I(p.Add(b, v(u(a))+68))
	if u(aP-aQ) < 241 {
		goto f
	}
	Fn41495(m, a+128, a+104, a+68, c, l4, l5, l6)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
i:
	F = a + 56
	s = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 0, 4)))
	if s == 0 {
		goto l
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4))) = s
	a0 = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 8, 4)))
	Fn9018(m, s, a0-s)
	b = m.M
l:
	G = a + 68
	t = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 4)))
	if t == 0 {
		goto m
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4))) = t
	a1 = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 8, 4)))
	Fn9018(m, t, a1-t)
	b = m.M
m:
	H = a + 80
	w = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 4)))
	if w == 0 {
		goto n
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4))) = w
	a2 = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 8, 4)))
	Fn9018(m, w, a2-w)
	b = m.M
n:
	a3 = m.G0
	X = 16
	x = a3 - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 92
	Fn34110(m, x+12)
	b = m.M
	m.G0 = x + X
	a4 = m.G0
	Y = 16
	y = a4 - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 104
	Fn34110(m, y+12)
	b = m.M
	m.G0 = y + Y
	a5 = m.G0
	Z = 16
	z = a5 - Z
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 116
	Fn34110(m, z+12)
	b = m.M
	m.G0 = z + Z
	m.G0 = a + 224
	return
a:
	aT = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	B = a + 56
	k = *I(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 4)))
	if k == 0 {
		goto o
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(B)), 4, 4))) = k
	aU = *I(p.Add(b, base.MemoryEA(m, v(u(B)), 8, 4)))
	Fn9018(m, k, aU-k)
	b = m.M
o:
	C = a + 68
	l = *I(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 4)))
	if l == 0 {
		goto p
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(C)), 4, 4))) = l
	aV = *I(p.Add(b, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn9018(m, l, aV-l)
	b = m.M
p:
	E = a + 80
	n = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 0, 4)))
	if n == 0 {
		goto q
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4))) = n
	aW = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 8, 4)))
	Fn9018(m, n, aW-n)
	b = m.M
q:
	aX = m.G0
	U = 16
	o = aX - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 92
	Fn34110(m, o+12)
	b = m.M
	m.G0 = o + U
	aY = m.G0
	V = 16
	q = aY - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 104
	Fn34110(m, q+12)
	b = m.M
	m.G0 = q + V
	aZ = m.G0
	W = 16
	r = aZ - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 116
	Fn34110(m, r+12)
	b = m.M
	m.G0 = r + W
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	return
d:
	Fn41491(m, a+92, a+56, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto j
b:
	Fn41491(m, a+92, a+80, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn41491(m, a+92, a+68, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
c:
	Fn41491(m, a+116, a+56, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn41491(m, a+104, a+56, l4)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto h
e:
	Fn41491(m, a+116, a+80, l4)
	b = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
f:
	Fn41491(m, a+104, a+68, l4)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn41495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var a i
	Fn41482(m, l0, l1, l2, l3+1, l4, l5, l6)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn53702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cF, e, F, cG, W, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR i
	var cS, aA, cT, cU, cV, cW, cX, G, cY, c, cZ, c0, aB, aC, c1, c2 i
	var c3, c4, K, aD, aE, aF, c5, c6, c7, c8, c9, da, db, dc, dd, de i
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du i
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK i
	var dL, dM, dN, dO, dP, L, aG, aH, aI, dQ, dR, dS, dT, N, aJ, aK i
	var aL, dU, dV, dW, dX, dY, X, aM, dZ, d0, E, d1, d2, d3, d4, d5 i
	var d6, O, d7, b, d8, d9, P, aN, aO, aP, ea, eb, ec, ed, ee, ef i
	var eg, eh, aQ, ei, ej, ek, el, aR, em, en, eo, ep, eq, er, es, et i
	var d, Y, aS, n, s, t, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, f, o, a7, Z, aa, a8, ab, ac, a9, ad, ae, ba i
	var af, ag, bb, ah, ai, bc, bd, aj, be, bf, eu, bg, bh, g, ak, bi i
	var q, w, x, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var bw, bx, al, r, h, by, am, an, bz, ao, ap, bA, aq, ar, bB, as i
	var at, bC, au, av, bD, bE, aw, bF, bG, ev, ew, ex, ey, ez, eA, eB i
	var eC, eD, eE, eF, eG, eH, eI, Q, bH, bI, bJ, eJ, eK, eL, eM, eN i
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, ax i
	var ay, y, l, bK, z, A, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, bX, bY, az, bZ, b0, b1, b2, b3, b4, b5, e3, e4, e5, e6 i
	var e7, e8, e9, fa, fb, fc, fd, fe, R, b6, b7, b8, ff, fg, fh, fi i
	var S, b9, ca, cb, fj, fk, fl, fm, fn, fo, T, cc, cd, ce, fp, fq i
	var fr, fs, U, cf, cg, ch, ft, fu, fv, fw, V, ci, cj, ck, fx, fy i
	var fz, fA, fB, fC, fD, fE, fF, cl, cm, cn, fG, fH, fI, co, cp, cq i
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY i
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge i
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp i
	var gq, C, cr, cs, ct, cu, cv, cw, cx, gr, gs, D, cy, cz, cA, cB j
	var cC, cD, cE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cH, cK, cM, cP, cR, cV, cZ, c1, c3, c5, c7, c9, db, dn, dp, dr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dt, dy, dA, dC, dE, dG, dI, dK, dM, dO, dQ, dS, dU, dX, d8, ea
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ec, ee, eg, ei, ek, em, eo, eq, es, ev, ex, ez, eB, eD, eF, eJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eL, eN, eP, eR, eT, eV, eX, eZ, e1, e3, e5, e7, e9, fb, fd, ff
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fh, fj, fl, fp, fr, ft, fv, fx, fA, fC, fE, fH, fK, fN, fQ, fT
	_, _, _, _, _, _, _, _, _, _ = fW, fZ, f2, f5, f8, gb, ge, gh, gk, gn
	cF = m.G0
	e = cF - 160
	m.G0 = e
	if l2&2 != 0 {
		goto s
	}
	F = Fn52838(m, e+8, 3, 11876)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 11150376
	W = F + 4
	cH = Fn9639(m, W, 1476319, 28)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto e
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cK = Fn8123(m, W, cJ&131071)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto e
	}
	cM = Fn9639(m, W, 1028592, 8)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto e
	}
	cR = Fn59015(m, F)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	cT = *I(p.Add(a, u(l1)))
	Fn59095(m, aA, l0, cT&131071)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	cV = Fn9391(m, 1562926, aA)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
s:
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if cX&2 == 0 {
		goto t
	}
	G = Fn52838(m, e+8, 3, 11877)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 11150376
	c = G + 4
	cZ = Fn9639(m, c, 1476705, 22)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto c
	}
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 2))))
	aC = 8
	c1 = Fn8115(m, c, (aB<<(uint(aC)%32)|i(u(aB)>>(uint(aC)%32)))&65535)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto c
	}
	c3 = Fn9639(m, c, 1550206, 29)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto c
	}
	K = *I(p.Add(a, u(l0)))
	aD = 24
	aE = 65280
	aF = 8
	c5 = Fn8119(m, c, K<<(uint(aD)%32)|K&aE<<(uint(aF)%32)|(i(u(K)>>(uint(aF)%32))&aE|i(u(K)>>(uint(aD)%32))))
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
	c7 = Fn9639(m, c, 1548585, 35)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
	c9 = Fn9639(m, c, 1065906, 5)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto c
	}
	db = Fn9639(m, c, 1555618, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto c
	}
	dd = *I(p.Add(a, u(l1)))
	de = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	df = m.T0[de].(func(*base.Module, i, i) i)(m, l0+4, 12)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	dh = *I(p.Add(a, k[8]))
	di = m.T0[dh].(func(*base.Module, i, i) i)(m, l0+24, 2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto c
	}
	dk = *I(p.Add(a, k[8]))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, l0+34, dd&131071+-34)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto c
	}
	dn = Fn8119(m, c, di^df^dl)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto c
	}
	dp = Fn9639(m, c, 1553880, 2)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	dr = Fn9639(m, c, 534583, 6)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	dt = Fn9639(m, c, 1555618, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	dv = *I(p.Add(a, u(l1)))
	dw = Fn59035(m, c, l0, dv&131071, 2)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	dy = Fn8119(m, c, dw)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto c
	}
	dA = Fn9639(m, c, 1553880, 2)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto c
	}
	dC = Fn9639(m, c, 393115, 4)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto c
	}
	dE = Fn9639(m, c, 1555618, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto c
	}
	dG = Fn8119(m, c, -559038737)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto c
	}
	dI = Fn9639(m, c, 1531711, 11)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto c
	}
	C = *J(p.Add(a, v(u(l0))+16))
	cr = 56
	cs = 65280
	ct = 40
	cu = 16711680
	cv = 24
	cw = 4278190080
	cx = 8
	dK = Fn8127(m, c, C<<(uint(cr)%64)|C&cs<<(uint(ct)%64)|(C&cu<<(uint(cv)%64)|C&cw<<(uint(cx)%64))|(j(v(C)>>(uint(cx)%64))&cw|j(v(C)>>(uint(cv)%64))&cu|(j(v(C)>>(uint(ct)%64))&cs|j(v(C)>>(uint(cr)%64)))))
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto c
	}
	dM = Fn9639(m, c, 426752, 32)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto c
	}
	dO = Fn9639(m, c, 1554038, 10)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l0))+4))
	aG = 24
	aH = 65280
	aI = 8
	dQ = Fn8119(m, c, L<<(uint(aG)%32)|L&aH<<(uint(aI)%32)|(i(u(L)>>(uint(aI)%32))&aH|i(u(L)>>(uint(aG)%32))))
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto c
	}
	dS = Fn9639(m, c, 1553945, 39)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 4)))
	aJ = 24
	aK = 65280
	aL = 8
	dU = Fn8119(m, c, N<<(uint(aJ)%32)|N&aK<<(uint(aL)%32)|(i(u(N)>>(uint(aL)%32))&aK|i(u(N)>>(uint(aJ)%32))))
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto c
	}
	fE = Fn59015(m, G)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto b
	}
u:
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 2))))
	cm = 8
	switch (cl<<(uint(cm)%32)|i(u(cl)>>(uint(cm)%32)))&65535 + -1 {
	case 0:
		cn = 1571921
		goto f
	case 1:
		goto v
	default:
	}
w:
	co = i(*H(p.Add(a, v(u(l0))+24)))
	cp = 8
	cq = (co<<(uint(cp)%32) | i(u(co)>>(uint(cp)%32))) & 65535
	switch cq {
	case 0:
		goto x
	case 1, 2, 13, 14, 15, 16, 17, 20:
		goto d
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 10:
		goto F
	case 11, 12:
		goto G
	case 18:
		goto H
	case 19:
		goto I
	case 21:
		goto J
	default:
	}
	if 2 <= u(cq+-17854) {
		goto d
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 66, 8)))
	cy = 56
	cz = 65280
	cA = 40
	cB = 16711680
	cC = 24
	cD = 4278190080
	cE = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = D<<(uint(cy)%64) | D&cz<<(uint(cA)%64) | (D&cB<<(uint(cC)%64) | D&cD<<(uint(cE)%64)) | (j(v(D)>>(uint(cE)%64))&cD | j(v(D)>>(uint(cC)%64))&cB | (j(v(D)>>(uint(cA)%64))&cz | j(v(D)>>(uint(cy)%64))))
	fJ = *I(p.Add(a, k[9]))
	fK = Fn9386(m, fJ, 1556609, e)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto b
	}
d:
	m.G0 = e + 160
	return
b:
	return
e:
	cO = i(m.ExcTag)
	gq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	cP = Fn59015(m, F)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(gq)
		m.ExcPending = 1
	}
	goto b
t:
	X = l0 + 4
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	dZ = m.T0[aM].(func(*base.Module, i, i) i)(m, X, 22)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	E = l0 + 38
	d1 = *I(p.Add(a, k[7]))
	d2 = m.T0[aM].(func(*base.Module, i, i) i)(m, E, d1+-46)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	d4 = Fn59093(m, X, 22)
	a = m.M
	d5 = *I(p.Add(a, k[7]))
	d6 = Fn59093(m, E, d5+-46)
	a = m.M
	O = Fn52838(m, e+8, 3, 11878)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 11150376
	b = O + 4
	d8 = Fn9639(m, b, 1550236, 45)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aN = 24
	aO = 65280
	aP = 8
	ea = Fn8119(m, b, P<<(uint(aN)%32)|P&aO<<(uint(aP)%32)|(i(u(P)>>(uint(aP)%32))&aO|i(u(P)>>(uint(aN)%32))))
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = Fn9639(m, b, 1548621, 35)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ee = Fn9639(m, b, 1065906, 5)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = Fn9639(m, b, 1555618, 1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	aQ = d2 ^ dZ
	ei = Fn8119(m, b, aQ)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = Fn9639(m, b, 1089853, 1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aR = d6 ^ d4
	em = Fn8119(m, b, aR)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = Fn9639(m, b, 1553880, 2)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = Fn9639(m, b, 534583, 6)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = Fn9639(m, b, 1555618, 1)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	d = X
	Y = 0
K:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = 8
	s = -1804972288
	t = 1463735687
	aT = (Y^aS)<<(uint(n)%32) ^ s + Y ^ t + aS
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	aV = (aT^aU)<<(uint(n)%32) ^ s + aT ^ t + aU
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	aX = (aV^aW)<<(uint(n)%32) ^ s + aV ^ t + aW
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	aZ = (aX^aY)<<(uint(n)%32) ^ s + aX ^ t + aY
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	a1 = (aZ^a0)<<(uint(n)%32) ^ s + aZ ^ t + a0
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))))
	a3 = (a1^a2)<<(uint(n)%32) ^ s + a1 ^ t + a2
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+6)), 0, 1))))
	a5 = (a3^a4)<<(uint(n)%32) ^ s + a3 ^ t + a4
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+7)), 0, 1))))
	f = (a5^a6)<<(uint(n)%32) ^ s + a5 ^ t + a6
	o = d + n
	if u(o) < u(l0+20) {
		d = o
		Y = f
		goto K
	}
	switch i(6) {
	default:
		bf = f
	case 1:
		bd = o
		aj = f
		goto g
	case 2:
		ah = o
		ai = f
		goto h
	case 3:
		af = o
		ag = f
		goto i
	case 4:
		ad = o
		ae = f
		goto j
	case 5:
		ab = o
		ac = f
		goto k
	case 6:
		Z = o
		aa = f
		goto l
	case 7:
		goto L
	}
M:
	eu = *I(p.Add(a, k[7]))
	bg = eu + -46
	bh = bg & -8
	if bh != 0 {
		goto N
	}
	r = E
	h = 0
O:
	switch bg & 7 {
	default:
		bG = h
	case 1:
		bE = r
		aw = h
		goto m
	case 2:
		au = r
		av = h
		goto n
	case 3:
		as = r
		at = h
		goto o
	case 4:
		aq = r
		ar = h
		goto p
	case 5:
		ao = r
		ap = h
		goto q
	case 6:
		am = r
		an = h
		goto r
	case 7:
		goto P
	}
Q:
	ev = Fn8119(m, b, bf+bG)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = Fn9639(m, b, 1553880, 2)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = Fn9639(m, b, 393115, 4)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = Fn9639(m, b, 1555618, 1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = Fn8119(m, b, -559038737)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = Fn9639(m, b, 1550171, 28)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = i(*H(p.Add(a, v(u(l1))+4)))
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+6)), 0, 1))))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+(eH|eI<<16)&131071+-8)), 0, 4)))
	bH = 24
	bI = 65280
	bJ = 8
	eJ = Fn8119(m, b, Q<<(uint(bH)%32)|Q&bI<<(uint(bJ)%32)|(i(u(Q)>>(uint(bJ)%32))&bI|i(u(Q)>>(uint(bH)%32))))
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	eL = Fn9639(m, b, 1548539, 35)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	eN = Fn9639(m, b, 1065906, 5)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = Fn9639(m, b, 1555618, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = Fn8119(m, b, aQ)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = Fn9639(m, b, 1089853, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = Fn8119(m, b, aR)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn9639(m, b, 1553880, 2)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = Fn9639(m, b, 534583, 6)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = Fn9639(m, b, 1555618, 1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	ax = 0
	ay = -8
R:
	y = l0 + ay
	l = 8
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+l)), 0, 1))))
	z = -1804972288
	A = 1463735687
	bL = (ax^bK)<<(uint(l)%32) ^ z + ax ^ A + bK
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+9)), 0, 1))))
	bN = (bL^bM)<<(uint(l)%32) ^ z + bL ^ A + bM
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+10)), 0, 1))))
	bP = (bN^bO)<<(uint(l)%32) ^ z + bN ^ A + bO
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+11)), 0, 1))))
	bR = (bP^bQ)<<(uint(l)%32) ^ z + bP ^ A + bQ
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 1))))
	bT = (bR^bS)<<(uint(l)%32) ^ z + bR ^ A + bS
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+13)), 0, 1))))
	bV = (bT^bU)<<(uint(l)%32) ^ z + bT ^ A + bU
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+14)), 0, 1))))
	bX = (bV^bW)<<(uint(l)%32) ^ z + bV ^ A + bW
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+15)), 0, 1))))
	az = (bX^bY)<<(uint(l)%32) ^ z + bX ^ A + bY
	bZ = ay + l
	if u(bZ) < 16 {
		ax = az
		ay = bZ
		goto R
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	b1 = 8
	b2 = -1804972288
	b3 = 1463735687
	b4 = (az^b0)<<(uint(b1)%32) ^ b2 + az ^ b3 + b0
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 25, 1))))
	e3 = Fn8119(m, b, (b4^b5)<<(uint(b1)%32)^b2+b4^b3+b5)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = Fn9639(m, b, 1553880, 2)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = Fn9639(m, b, 393115, 4)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = Fn9639(m, b, 1555618, 1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = Fn8119(m, b, -559038737)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = Fn9639(m, b, 1531723, 12)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+16))
	b6 = 24
	b7 = 65280
	b8 = 8
	ff = Fn8119(m, b, R<<(uint(b6)%32)|R&b7<<(uint(b8)%32)|(i(u(R)>>(uint(b8)%32))&b7|i(u(R)>>(uint(b6)%32))))
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = Fn9639(m, b, 1555618, 1)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+20))
	b9 = 24
	ca = 65280
	cb = 8
	fj = Fn8119(m, b, S<<(uint(b9)%32)|S&ca<<(uint(cb)%32)|(i(u(S)>>(uint(cb)%32))&ca|i(u(S)>>(uint(b9)%32))))
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = Fn9639(m, b, 1527286, 33)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = i(*H(p.Add(a, v(u(l1))+4)))
	fo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+6)), 0, 1))))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0+(fn|fo<<16)&131071+-4)), 0, 4)))
	cc = 24
	cd = 65280
	ce = 8
	fp = Fn8119(m, b, T<<(uint(cc)%32)|T&cd<<(uint(ce)%32)|(i(u(T)>>(uint(ce)%32))&cd|i(u(T)>>(uint(cc)%32))))
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	fr = Fn9639(m, b, 1553902, 42)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+4))
	cf = 24
	cg = 65280
	ch = 8
	ft = Fn8119(m, b, U<<(uint(cf)%32)|U&cg<<(uint(ch)%32)|(i(u(U)>>(uint(ch)%32))&cg|i(u(U)>>(uint(cf)%32))))
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = Fn9639(m, b, 1553985, 63)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 34, 4)))
	ci = 24
	cj = 65280
	ck = 8
	fx = Fn8119(m, b, V<<(uint(ci)%32)|V&cj<<(uint(ck)%32)|(i(u(V)>>(uint(ck)%32))&cj|i(u(V)>>(uint(ci)%32))))
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fC = Fn59015(m, O)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto b
	}
	goto u
c:
	dW = i(m.ExcTag)
	gr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	dX = Fn59015(m, G)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	{
		m.ExcTag = u(dW)
		m.ExcVals[0] = v(gr)
		m.ExcPending = 1
	}
	goto b
a:
	fz = i(m.ExcTag)
	gs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	fA = Fn59015(m, O)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto b
	}
	{
		m.ExcTag = u(fz)
		m.ExcVals[0] = v(gs)
		m.ExcPending = 1
	}
	goto b
g:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 1))))
	bf = (aj^be)<<8 ^ -1804972288 + aj ^ 1463735687 + be
	goto M
h:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bd = ah + 1
	aj = (ai^bc)<<8 ^ -1804972288 + ai ^ 1463735687 + bc
	goto g
i:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	ah = af + 1
	ai = (ag^bb)<<8 ^ -1804972288 + ag ^ 1463735687 + bb
	goto h
j:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	af = ad + 1
	ag = (ae^ba)<<8 ^ -1804972288 + ae ^ 1463735687 + ba
	goto i
k:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	ad = ab + 1
	ae = (ac^a9)<<8 ^ -1804972288 + ac ^ 1463735687 + a9
	goto j
l:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	ab = Z + 1
	ac = (aa^a8)<<8 ^ -1804972288 + aa ^ 1463735687 + a8
	goto k
L:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	Z = d + 9
	aa = (f^a7)<<8 ^ -1804972288 + f ^ 1463735687 + a7
	goto l
N:
	g = E
	ak = 0
S:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	q = 8
	w = -1804972288
	x = 1463735687
	bj = (ak^bi)<<(uint(q)%32) ^ w + ak ^ x + bi
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 1))))
	bl = (bj^bk)<<(uint(q)%32) ^ w + bj ^ x + bk
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+2)), 0, 1))))
	bn = (bl^bm)<<(uint(q)%32) ^ w + bl ^ x + bm
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+3)), 0, 1))))
	bp = (bn^bo)<<(uint(q)%32) ^ w + bn ^ x + bo
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 1))))
	br = (bp^bq)<<(uint(q)%32) ^ w + bp ^ x + bq
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+5)), 0, 1))))
	bt = (br^bs)<<(uint(q)%32) ^ w + br ^ x + bs
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+6)), 0, 1))))
	bv = (bt^bu)<<(uint(q)%32) ^ w + bt ^ x + bu
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+7)), 0, 1))))
	bx = (bv^bw)<<(uint(q)%32) ^ w + bv ^ x + bw
	al = g + q
	if u(al) < u(E+bh) {
		g = al
		ak = bx
		goto S
	}
	r = al
	h = bx
	goto O
m:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))))
	bG = (aw^bF)<<8 ^ -1804972288 + aw ^ 1463735687 + bF
	goto Q
n:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	bE = au + 1
	aw = (av^bD)<<8 ^ -1804972288 + av ^ 1463735687 + bD
	goto m
o:
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	au = as + 1
	av = (at^bC)<<8 ^ -1804972288 + at ^ 1463735687 + bC
	goto n
p:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	as = aq + 1
	at = (ar^bB)<<8 ^ -1804972288 + ar ^ 1463735687 + bB
	goto o
q:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	aq = ao + 1
	ar = (ap^bA)<<8 ^ -1804972288 + ap ^ 1463735687 + bA
	goto p
r:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	ao = am + 1
	ap = (an^bz)<<8 ^ -1804972288 + an ^ 1463735687 + bz
	goto q
P:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	am = r + 1
	an = (h^by)<<8 ^ -1804972288 + h ^ 1463735687 + by
	goto r
f:
	fG = *I(p.Add(a, k[9]))
	fH = Fn9405(m, cn, 44, 1, fG)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto b
	}
	goto w
v:
	cn = 1571966
	goto f
J:
	gm = *I(p.Add(a, k[9]))
	gn = Fn9391(m, 1571592, gm)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto b
	}
	goto d
I:
	gj = *I(p.Add(a, k[9]))
	gk = Fn9391(m, 1572134, gj)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto b
	}
	goto d
G:
	gg = *I(p.Add(a, k[9]))
	gh = Fn9391(m, 1572057, gg)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto b
	}
	goto d
H:
	gd = *I(p.Add(a, k[9]))
	ge = Fn9391(m, 1572182, gd)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto b
	}
	goto d
F:
	ga = *I(p.Add(a, k[9]))
	gb = Fn9391(m, 1572101, ga)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto b
	}
	goto d
E:
	f7 = *I(p.Add(a, k[9]))
	f8 = Fn9391(m, 1571696, f7)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto b
	}
	goto d
D:
	f4 = *I(p.Add(a, k[9]))
	f5 = Fn9391(m, 1571743, f4)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto b
	}
	goto d
C:
	f1 = *I(p.Add(a, k[9]))
	f2 = Fn9391(m, 1571839, f1)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto b
	}
	goto d
B:
	fY = *I(p.Add(a, k[9]))
	fZ = Fn9391(m, 1571886, fY)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto b
	}
	goto d
A:
	fV = *I(p.Add(a, k[9]))
	fW = Fn9391(m, 1571789, fV)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto b
	}
	goto d
x:
	fS = *I(p.Add(a, k[9]))
	fT = Fn9391(m, 1572011, fS)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto b
	}
	goto d
z:
	fP = *I(p.Add(a, k[9]))
	fQ = Fn9391(m, 1571643, fP)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto b
	}
	goto d
y:
	fM = *I(p.Add(a, k[9]))
	fN = Fn9391(m, 1572219, fM)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn54112(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var af, N, ag, bn, e, ah, bo, O, ai, g, aj, ak, o, al, am, an j
	var ao, ap, P, bp, aq, ar, bq, as, at, br, bs, bt, bu, au, av, bv j
	var bw, aw, bx, by, bz, bA, Q, ax, h, ay, az, q, aA, aB, aC, aD j
	var aE, R, bB, aF, aG, bC, aH, aI, bD, bE, bF, bG j
	var bH, c, T, bI, bJ, bK, aJ, bL, aK, bM, aL, r, aM, s, t, w i
	var x, aN, bN, aO, y, bO, aP, bP, bQ, bR, bS, aQ, bT, bU, aR, bV i
	var bW, z, bX, bY, bZ, b0, b1, b2, b3, A, b4, b5, b6, b7, b8, b9 i
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, aS, ck, cl, C, cm, cn i
	var co, cp, cq, cr, aT, aU, cs, W, ct, cu, cv, cw, cx, cy, cz, cA i
	var cB, X, cC, cD, cE, D, cF, cG, cH, cI, cJ, cK, cL, E, cM, aV i
	var cN, F, cO, aW, aX, cP, cQ, cR, G, cS, H, cT, Y, aY, cU, aZ i
	var cV, cW, cX, cY, Z, a0, cZ, a1, c0, c1, c2, c3, a2, a3, c4, c5 i
	var c6, a4, c7, c8, c9, da, db, a5, dc, a6, dd, a7, l, a8, a9, aa i
	var de, ab, ac, ad, ba, bb, bc, bd, be, ae, bf, df, dg, dh, di, f i
	var dj, dk, dl, bg, dm, bh, dn, do, dp, bi, dq, K, dr, ds, dt, du i
	var dv, dw, dx, dy, L, bj, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI i
	var dJ, dK, dL, d, dM, dN, dO, dP, dQ, dR, dS, dT, bk, dU, bl, dV i
	var bm, dW, dX, dY, dZ, n i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bw, bE, bR, bV, b1, b8, ck, cq, cD, cJ, cM, cO, cX, c2, dq
	_, _ = dw, dK
	af = 0
	bH = m.G0
	c = bH - 1520
	m.G0 = c
	N = af
	T = 14870720
	ag = af
p:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(T+base.I32_wrap_i64(j(v(l0)>>(uint(N)%64)))&255<<6)), 0, 8)))
	e = bn ^ ag
	ah = N + 8
	if ah != 64 {
		N = ah
		T = T + 8
		ag = e
		goto p
	}
	if l3 != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 707
	*I(p.Add(a, v(u(c))+168)) = 517148
	bo = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+88)) = bo
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, bI, c+88)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
q:
	bK = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 44, 4)))
	Fn52871(m, c+176, aJ+16, c+1184)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	aK = c + 64
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8)))
	ai = 0
	g = 32
	aj = j(v(e) >> (uint(g) % 64))
	ak = j(v(O) >> (uint(g) % 64))
	o = 4294967295
	al = e & o
	am = O & o
	an = al * am
	ao = j(v(an)>>(uint(g)%64)) + al*ak
	ap = ao&o + aj*am
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 8))) = ai*O + ai*e + aj*ak + j(v(ao)>>(uint(g)%64)) + j(v(ap)>>(uint(g)%64))
	*J(p.Add(a, u(aK))) = ap<<(uint(g)%64) | an&o
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 40, 4)))
	P = *J(p.Add(a, v(u(c))+176))
	bp = *J(p.Add(a, v(u(c))+72))
	aq = e - P*bp
	if v(aq) < v(P) {
		goto r
	}
	ar = P
s:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(bM+base.I32_wrap_i64(aq-ar)<<2)), 0, 4)))
	if aL == 0 {
		s = 0
		goto h
	}
	r = aL
t:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if bq != l0 {
		goto u
	}
	s = r
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 844, 4))) = s
	t = l1 + 776
	w = s
v:
	if w != 0 {
		goto w
	}
	if v(l0) < 18446744069414584320 {
		goto x
	}
	x = 0
	aN = Fn54086(m, base.I32_wrap_i64(l0), x, x, x)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	if aN != 0 {
		goto y
	}
	if l3 != 0 {
		n = x
		goto e
	}
	aO = 0
	y = *I(p.Add(a, k[10]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(aO))
	bO = base.AtomicLoad32_8u(m, y, i(28))
	if bO != 1 {
		n = aO
		goto e
	}
	aP = 0
	base.AtomicStore32_8(m, y, i(28), aP)
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn57688(m, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = 0
	bS = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = bS + 1
	n = aP
e:
	m.G0 = c + 1520
	return n
b:
	return 0
r:
	ar = 0
	goto s
z:
	s = 0
	goto h
u:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 92, 4)))
	if aM != 0 {
		r = aM
		goto t
	}
	goto z
A:
	n = 0
	goto e
c:
	dZ = *I(p.Add(a, v(u(c))+844))
	n = dZ
	goto e
B:
	dT = *I(p.Add(a, v(u(c))+844))
	if dT != 0 {
		goto f
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if bk == 0 {
		goto C
	}
	Fn15025(m, t, 2, bk)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 0
C:
	bl = Fn54113(m, l1, l2, l0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+844)) = bl
	if bl != 0 {
		goto f
	}
	bm = *I(p.Add(a, u(l2)))
	if bm == 0 {
		goto f
	}
	Fn15025(m, t, 2, bm)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = 0
f:
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+100)) = 857
	*I(p.Add(a, v(u(c))+96)) = 517148
	bG = *J(p.Add(a, v(u(c))+96))
	*J(p.Add(a, v(u(c))+8)) = bG
	dX = *I(p.Add(a, k[10]))
	Fn52839(m, dX, c+8)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	goto c
w:
	if l2 == 0 {
		goto i
	}
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 49, 1))))
	if ce&1 != 0 {
		goto i
	}
	bu = *J(p.Add(a, v(u(w))+8))
	if v(bu) <= 18446744069414584319 {
		goto j
	}
i:
	cf = Fn54114(m, c+844)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	if cf != 0 {
		goto D
	}
	ch = *I(p.Add(a, v(u(c))+844))
	ci = 0
	cj = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if cj&16 == ci {
		goto k
	}
	aS = 0
	ck = 18427480
	au = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aS, i(18427480), 8)))))
	av = au + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aS, i(18427480), 8))), v(av))
	bv = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if au < bv {
		goto k
	}
	*J(p.Add(a, k[12])) = av
k:
	bw = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, ch, i(336), 8))), base.Ui64(j(1))))
D:
	if l3 != 0 {
		goto c
	}
	cl = 0
	C = *I(p.Add(a, k[10]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), u(cl))
	cm = base.AtomicLoad32_8u(m, C, i(28))
	if cm != 1 {
		goto c
	}
	cn = 0
	base.AtomicStore32_8(m, C, i(28), cn)
	co = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	Fn57688(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = 0
	cr = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = cr + 1
	goto c
x:
	b3 = 0
	A = *I(p.Add(a, k[10]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), u(b3))
	b4 = base.AtomicLoad32_8u(m, A, i(28))
	if b4 != 1 {
		goto E
	}
	b5 = 0
	base.AtomicStore32_8(m, A, i(28), b5)
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	Fn57688(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	b8 = 0
	b9 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = b9 + 1
E:
	ca = Fn54113(m, l1, l2, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+844)) = ca
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+164)) = 745
	*I(p.Add(a, v(u(c))+160)) = 517148
	bt = *J(p.Add(a, v(u(c))+160))
	*J(p.Add(a, u(c))) = bt
	cc = *I(p.Add(a, k[10]))
	Fn52839(m, cc, c)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	goto c
y:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	*I(p.Add(a, v(u(c))+844)) = aQ
	bT = 0
	bU = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if bU&16 == bT {
		goto l
	}
	aR = 0
	bV = 18427480
	as = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aR, i(18427480), 8)))))
	at = as + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aR, i(18427480), 8))), v(at))
	br = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if as < br {
		goto l
	}
	*J(p.Add(a, k[12])) = at
l:
	bs = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aQ, i(336), 8))), base.Ui64(j(1))))
	if l3 != 0 {
		goto c
	}
	bW = 0
	z = *I(p.Add(a, k[10]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(bW))
	bX = base.AtomicLoad32_8u(m, z, i(28))
	if bX != 1 {
		goto c
	}
	bY = 0
	base.AtomicStore32_8(m, z, i(28), bY)
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Fn57688(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	b1 = 0
	b2 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = b2 + 1
	goto c
j:
	aT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 4))) = aT
	aw = 0
	*J(p.Add(a, v(u(c))+144)) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = aT
	*J(p.Add(a, v(u(c))+128)) = aw
	aU = *I(p.Add(a, v(u(c))+844))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	W = Fn9646(m, c+1184, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn54115(m, W, c+144, c+128)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto F
	}
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1195, 1))))
	if -1 < cz {
		goto G
	}
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cB = *I(p.Add(a, v(u(c))+1192))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
G:
	base.MemoryFill(m, c+176, i(0), i(655))
	X = c + 176
	cC = *I(p.Add(a, v(u(aU))+20))
	cD = Fn9465(m, X, cC)
	a = m.M
	cE = 0
	D = *I(p.Add(a, k[10]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4))), u(cE))
	cF = base.AtomicLoad32_8u(m, D, i(28))
	if cF != 1 {
		goto H
	}
	cG = 0
	base.AtomicStore32_8(m, D, i(28), cG)
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn57688(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = 0
	cK = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = cK + 1
H:
	cL = *I(p.Add(a, v(u(c))+148))
	E = i(*S(p.Add(a, v(u(c))+155)))
	cM = base.B2i32(E < 0)
	if E < 0 {
		goto I
	}
	aV = E
J:
	if aV == 0 {
		goto K
	}
	cN = *I(p.Add(a, v(u(c))+132))
	F = i(*S(p.Add(a, v(u(c))+139)))
	cO = base.B2i32(F < 0)
	if F < 0 {
		goto L
	}
	aW = F
M:
	if aW != 0 {
		goto N
	}
K:
	aX = 1
	if l3 == 0 {
		d = aX
		goto d
	}
	*I(p.Add(a, v(u(c))+124)) = 783
	*I(p.Add(a, v(u(c))+120)) = 517148
	cP = *I(p.Add(a, k[10]))
	by = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+16)) = by
	Fn52839(m, cP, c+16)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	d = aX
d:
	dM = i(*S(p.Add(a, v(u(c))+139)))
	if -1 < dM {
		goto O
	}
	dN = *I(p.Add(a, v(u(c))+128))
	dO = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, dN, dO&2147483647)
	a = m.M
O:
	dP = i(*S(p.Add(a, v(u(c))+155)))
	if -1 < dP {
		goto P
	}
	dQ = *I(p.Add(a, v(u(c))+144))
	dR = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, dQ, dR&2147483647)
	a = m.M
P:
	if d == 10 {
		goto j
	}
	switch d + -8 {
	case 0:
		goto Q
	case 1:
		goto B
	default:
		goto A
	}
R:
	dK = 0
	dL = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = dL + 1
	d = bj
	goto d
a:
	dD = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 139, 1))))
	if -1 < dE {
		goto S
	}
	dF = *I(p.Add(a, v(u(c))+128))
	dG = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, dF, dG&2147483647)
	a = m.M
S:
	dH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if -1 < dH {
		goto T
	}
	dI = *I(p.Add(a, v(u(c))+144))
	dJ = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, dI, dJ&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(dD)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto b
F:
	cv = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1195, 1))))
	if -1 < cw {
		goto U
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cy = *I(p.Add(a, v(u(c))+1192))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(cv)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
N:
	cR = *I(p.Add(a, v(u(c))+128))
	if F < 0 {
		goto V
	}
	G = c + 128
W:
	cS = *I(p.Add(a, v(u(c))+144))
	if E < 0 {
		goto X
	}
	H = c + 144
Y:
	cT = *I(p.Add(a, k[13]))
	if 1 < u(cT+-1) {
		a2 = H
		a3 = G
		goto Z
	}
	Y = Fn9478(m, G)
	a = m.M
	if Y == 0 {
		goto aa
	}
	base.MemoryCopy(m, c+1184, G, Y)
aa:
	aY = c + 1184
	cU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aY+Y)), 0, 1))) = b(cU)
	aZ = *I(p.Add(a, k[14]))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 108, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 48, 4)))
	cX = m.T0[cW].(func(*base.Module, i, i) i)(m, aZ, aY)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Z = Fn9478(m, H)
	a = m.M
	if Z == 0 {
		goto ab
	}
	base.MemoryCopy(m, c+848, H, Z)
ab:
	a0 = c + 848
	cZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a0+Z)), 0, 1))) = b(cZ)
	a1 = *I(p.Add(a, k[14]))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 108, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 48, 4)))
	c2 = m.T0[c1].(func(*base.Module, i, i) i)(m, a1, a0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a2 = c + 848
	a3 = c + 1184
Z:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4)))
	c5 = Fn46533(m, l1, 4, a2, a3, 0, c4, 2, l2)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 0 {
		goto ac
	}
	a4 = 1
	if l3 == 0 {
		d = a4
		goto d
	}
	*I(p.Add(a, v(u(c))+116)) = 790
	*I(p.Add(a, v(u(c))+112)) = 517148
	c7 = *I(p.Add(a, k[10]))
	bz = *J(p.Add(a, v(u(c))+112))
	*J(p.Add(a, v(u(c))+24)) = bz
	Fn52839(m, c7, c+24)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	d = a4
	goto d
I:
	aV = cL
	goto J
L:
	aW = cN
	goto M
V:
	G = cR
	goto W
X:
	H = cS
	goto Y
ac:
	*I(p.Add(a, v(u(c))+108)) = 797
	*I(p.Add(a, v(u(c))+104)) = 517148
	c9 = *I(p.Add(a, k[10]))
	bA = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, v(u(c))+56)) = bA
	Fn52839(m, c9, c+56)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *I(p.Add(a, k[10]))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 44, 4)))
	Fn52871(m, c+1184, a5+16, c+848)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	a6 = c + 32
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1192, 8)))
	ax = 0
	h = 32
	ay = j(v(e) >> (uint(h) % 64))
	az = j(v(Q) >> (uint(h) % 64))
	q = 4294967295
	aA = e & q
	aB = Q & q
	aC = aA * aB
	aD = j(v(aC)>>(uint(h)%64)) + aA*az
	aE = aD&q + ay*aB
	*J(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 8))) = ax*Q + ax*e + ay*az + j(v(aD)>>(uint(h)%64)) + j(v(aE)>>(uint(h)%64))
	*J(p.Add(a, u(a6))) = aE<<(uint(h)%64) | aC&q
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 4)))
	R = *J(p.Add(a, v(u(c))+1184))
	bB = *J(p.Add(a, v(u(c))+40))
	aF = e - R*bB
	if v(aF) < v(R) {
		goto ad
	}
	aG = R
ae:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(dd+base.I32_wrap_i64(aF-aG)<<2)), 0, 4)))
	if a7 == 0 {
		goto af
	}
	l = a7
ag:
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if bC == l0 {
		goto ah
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 4)))
	if a8 != 0 {
		l = a8
		goto ag
	}
af:
	*I(p.Add(a, v(u(c))+844)) = 0
g:
	dy = 0
	L = *I(p.Add(a, k[10]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), u(dy))
	bj = 9
	dz = base.AtomicLoad32_8u(m, L, i(28))
	if dz != 1 {
		d = bj
		goto d
	}
	dA = 0
	base.AtomicStore32_8(m, L, i(28), dA)
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Fn57688(m, dB)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto R
ah:
	*I(p.Add(a, v(u(c))+844)) = l
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	aa = Fn9478(m, a9)
	a = m.M
	de = Fn9478(m, X)
	a = m.M
	if aa != de {
		goto ai
	}
	ab = 0
	if aa == ab {
		ae = ab
		goto m
	}
	ac = a9
	ad = X
	ba = aa
aj:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if bb != bc {
		goto ak
	}
	bd = 1
	be = ba + -1
	if be != 0 {
		ac = ac + bd
		ad = ad + bd
		ba = be
		goto aj
	}
	ae = ab
m:
	if ae == 0 {
		goto al
	}
ai:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if bf != 0 {
		goto am
	}
	d = 10
	goto d
ad:
	aG = 0
	goto ae
an:
	Fn52872(m, f)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = 0
	dp = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if dp&16 == do {
		goto n
	}
	bi = 0
	dq = 18427480
	aH = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bi, i(18427480), 8)))))
	aI = aH + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bi, i(18427480), 8))), v(aI))
	bD = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if aH < bD {
		goto n
	}
	*J(p.Add(a, k[12])) = aI
n:
	bE = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, f, i(336), 8))), base.Ui64(j(1))))
	K = *I(p.Add(a, u(f)))
	dr = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(dr))
	ds = base.AtomicLoad32_8u(m, K, i(28))
	if ds != 1 {
		goto g
	}
	dt = 0
	base.AtomicStore32_8(m, K, i(28), dt)
	du = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Fn57688(m, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = 0
	dx = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = dx + 1
	goto g
o:
	*I(p.Add(a, u(l2))) = 0
	d = bh
	goto d
al:
	if l4 == 0 {
		f = l
		goto ao
	}
	dg = Fn54114(m, c+844)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto g
	}
	di = *I(p.Add(a, v(u(c))+844))
	f = di
ao:
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 404, 1))))
	if dj != 1 {
		goto an
	}
	Fn53842(m, f)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn53918(m, f, 0)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+844)) = 0
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if bg != 0 {
		goto ap
	}
	d = 8
	goto d
ak:
	ae = bb - bc
	goto m
am:
	Fn15025(m, t, 2, bf)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bh = 10
	goto o
ap:
	Fn15025(m, t, 2, bg)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bh = 8
	goto o
Q:
	dS = *I(p.Add(a, v(u(c))+844))
	w = dS
	goto v
}
func Fn54159(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var aK, b, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, h, aW, aX i
	var aY, aZ, a0, a1, a2, a3, a4, a5, y, a6, ac, ad, e, q, z, ae i
	var k, a7, a8, a9, ba, bb, bc, l, bd, A, be, bf, bg, bh, bi, bj i
	var bk, bl, C, bm, bn, bo, bp, bq, br, bs, bt, bu, D, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, E, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var F, bN, bO, bP, bQ, bR, bS, bT, bU, af, r, bV, ag, ah, bW, bX i
	var bY, bZ, b0, b1, b2, ai, b3, b4, b5, b6, b7, b8, b9, ca, cb, aj i
	var cc, cd, G, ce, cf, ak, f, al, am, n, cg, ch, an, ci, cj, ck i
	var cl, s, ao, cm, cn, ap, co, cp, H, c, K, cq, cr, cs, ct, L i
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, aq, cI i
	var cJ, N, cK, cL, cM, ar, cN, as, cO, cP, t, at, au, O, cQ, P i
	var cR, av, d, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aw, c2, Q i
	var c3, c4, c5, ax, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh i
	var di, R, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, T, du, dv i
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, U, dK i
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, V, dY, dZ i
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, W, d9, ea, eb, ec, X, ed i
	var ee, ay, ef, eg, Y, eh, az, aA, g, aB, Z, ei, ej, ek, el, em i
	var en, aC, eo, aa, ep, eq, er, aD, es, et, eu, ev, aE, w, ew, aF i
	var aG, ex, ey, o, ez, eA, eB, eC, eD, eE, eF, x, aH, eG, aI, aJ i
	var eH, ab, eI i
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY j
	var eZ, e0, e1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aX, bf, bo, bx, bG, bO, bV, cv, dl, dw, dM, d0, ew, eG
	aK = m.G0
	b = aK - 32
	m.G0 = b
	if l0 != 2 {
		goto n
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 152, 4)))
	m.T0[aM].(func(*base.Module, i, j))(m, l1, 2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
n:
	eJ = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 212, 4)))
	m.T0[aP].(func(*base.Module, i, j))(m, l1, eJ)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 1))))
	if aR&64 == 0 {
		goto f
	}
	aS = *I(p.Add(a, u(l1)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 196, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto g
	}
	h = Fn11138(m, b+20, 15562)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto g
	}
	aX = Fn27109(m, aU, h, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto o
	}
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a2 {
		goto f
	}
	a3 = *I(p.Add(a, u(h)))
	Fn9058(m, a3)
	a = m.M
f:
	a4 = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 308, 4)))
	y = m.T0[a5].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if ac == ad {
		goto p
	}
	e = ac
q:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = q + 32
	if q != 0 {
		goto r
	}
	ae = 0
s:
	k = Fn54120(m, l2, ae)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 104, 4)))
	m.T0[a9].(func(*base.Module, i, j))(m, z, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = *I(p.Add(a, v(u(q))+32))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 88, 4)))
	l = m.T0[bc].(func(*base.Module, i) i)(m, z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto h
	}
	A = Fn11138(m, b+20, 459957)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto h
	}
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	bf = Fn27204(m, l, A, eL)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto t
	}
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bk {
		goto u
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, bl)
	a = m.M
u:
	C = Fn11138(m, b+20, 456897)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	bo = Fn46345(m, l, C, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto v
	}
	bt = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < bt {
		goto w
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, bu)
	a = m.M
w:
	D = Fn11138(m, b+20, 456402)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	bw = *I(p.Add(a, v(u(k))+20))
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(bw)), 8, 8)))
	bx = Fn27204(m, l, D, eO)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto x
	}
	bC = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < bC {
		goto y
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, bD)
	a = m.M
y:
	E = Fn11138(m, b+20, 71126)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	bG = Fn46345(m, l, E, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto z
	}
	bL = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < bL {
		goto A
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, bM)
	a = m.M
A:
	F = Fn11138(m, b+20, 454064)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	eR = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 440, 8)))
	bO = Fn27204(m, l, F, eR)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto B
	}
	bT = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < bT {
		goto C
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, bU)
	a = m.M
C:
	af = e + 4
	r = *I(p.Add(a, v(u(y))+4))
	bV = base.B2i32(e == r)
	if e == r {
		goto D
	}
	ag = af
E:
	if e == r {
		goto F
	}
	ah = af
G:
	if ah != ad {
		e = ag
		goto q
	}
p:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 4)))
	bX = *I(p.Add(a, u(l1)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 232, 4)))
	bZ = m.T0[bY].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if bZ == 0 {
		goto H
	}
	b1 = *I(p.Add(a, u(l1)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 36, 4)))
	ai = m.T0[b2].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 344, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, ai)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	if l1 != b9 {
		goto i
	}
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	*J(p.Add(a, v(u(b))+8)) = 0
	ca = *I(p.Add(a, u(l1)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca+-148)), 0, 4)))
	aj = l1 + cb
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 116, 4)))
	G = m.T0[cd].(func(*base.Module, i) i)(m, aj)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	ak = *I(p.Add(a, u(G)))
	f = ak
	al = ak
I:
	if al != cf {
		goto J
	}
	am = *I(p.Add(a, v(u(b))+12))
	n = *I(p.Add(a, v(u(b))+8))
	if am == n {
		goto j
	}
	cg = *I(p.Add(a, u(l1)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg+-148)), 0, 4)))
	an = l1 + ch
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 116, 4)))
	ck = m.T0[cj].(func(*base.Module, i) i)(m, an)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	s = n
K:
	if s == am {
		goto j
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ao != 0 {
		goto L
	}
	ap = 0
M:
	Fn46170(m, ck, ap)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	s = s + 4
	goto K
b:
	return
o:
	aZ = i(m.ExcTag)
	eK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a0 {
		goto N
	}
	a1 = *I(p.Add(a, u(h)))
	Fn9058(m, a1)
	a = m.M
N:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(eK)
		m.ExcPending = 1
	}
	goto b
g:
	goto b
r:
	ae = z
	goto s
t:
	bh = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bi {
		goto O
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, bj)
	a = m.M
O:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto b
h:
	goto b
v:
	bq = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < br {
		goto P
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, bs)
	a = m.M
P:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	goto b
x:
	bz = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bA {
		goto Q
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, bB)
	a = m.M
Q:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto b
z:
	bI = i(m.ExcTag)
	eQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bJ {
		goto R
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, bK)
	a = m.M
R:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(eQ)
		m.ExcPending = 1
	}
	goto b
B:
	bQ = i(m.ExcTag)
	eS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < bR {
		goto S
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, bS)
	a = m.M
S:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(eS)
		m.ExcPending = 1
	}
	goto b
D:
	ag = e
	goto E
F:
	ah = r
	goto G
e:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 32
	return
k:
	goto i
a:
	eH = i(m.ExcTag)
	e1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if ab == 0 {
		goto T
	}
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn9018(m, ab, eI-ab)
	a = m.M
T:
	{
		m.ExcTag = u(eH)
		m.ExcVals[0] = v(e1)
		m.ExcPending = 1
	}
	goto b
J:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = H + 32
	if H != 0 {
		goto U
	}
	K = 0
V:
	*I(p.Add(a, v(u(b))+4)) = K
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 280, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	L = Fn11138(m, b+20, 456402)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	eT = *J(p.Add(a, v(u(l2))+8))
	cv = Fn27204(m, cs, L, eT)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto W
	}
	cA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < cA {
		goto X
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, cB)
	a = m.M
X:
	if bW == 0 {
		goto c
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 200, 4)))
	cE = m.T0[cD].(func(*base.Module, i) i)(m, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto c
	}
	cG = *I(p.Add(a, u(c)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG+-48)), 0, 4)))
	aq = c + cH
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 20, 4)))
	N = m.T0[cJ].(func(*base.Module, i) i)(m, aq)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	cM = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if cM < 0 {
		goto Y
	}
	ar = N
Z:
	cN = *I(p.Add(a, v(u(l2))+52))
	as = cN & 1023
	if as != 0 {
		goto aa
	}
	d = 0
ab:
	if d != 0 {
		goto ac
	}
	cS = *I(p.Add(a, u(l1)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 132, 4)))
	cU = m.T0[cT].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cU != 0 {
		goto ad
	}
	cW = *I(p.Add(a, u(l1)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 132, 4)))
	cY = m.T0[cX].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		W = 0
		goto l
	}
	c0 = *I(p.Add(a, u(l1)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 192, 4)))
	aw = m.T0[c1].(func(*base.Module, i) i)(m, l1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Q = Fn11138(m, b+20, 307376)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 40, 4)))
	ax = m.T0[c5].(func(*base.Module, i, i) i)(m, aw, Q)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto ae
	}
	d7 = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < d7 {
		W = ax
		goto l
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, d8)
	a = m.M
	W = ax
l:
	d9 = *I(p.Add(a, u(l1)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 132, 4)))
	eb = m.T0[ea].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	X = 0
	if eb != 0 {
		o = X
		goto d
	}
	ed = *I(p.Add(a, u(l1)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ed+-148)), 0, 4)))
	ay = l1 + ee
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 112, 4)))
	Y = m.T0[eg].(func(*base.Module, i) i)(m, ay)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if az == aA {
		o = X
		goto d
	}
	g = az
af:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Z = aB + 32
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 4)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 200, 4)))
	ek = m.T0[ej].(func(*base.Module, i) i)(m, Z)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 0 {
		goto ag
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 276, 4)))
	aC = m.T0[en].(func(*base.Module, i) i)(m, Z)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	aa = Fn11138(m, b+20, 124234)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 40, 4)))
	aD = m.T0[er].(func(*base.Module, i, i) i)(m, aC, aa)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto ah
	}
	ex = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < ex {
		o = aD
		goto d
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, ey)
	a = m.M
	o = aD
d:
	if W|o != 0 {
		goto ai
	}
ad:
	Fn58989(m, 1463558, 517148, 2668)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto e
j:
	if n == 0 {
		goto k
	}
	cp = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, n, cp-n)
	a = m.M
	goto k
L:
	cm = Fn8999(m, ao, 11065004, 11065124, 32)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ap = cm
	goto M
U:
	K = c
	goto V
W:
	cx = i(m.ExcTag)
	eU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cy = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < cy {
		goto aj
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn9058(m, cz)
	a = m.M
aj:
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(eU)
		m.ExcPending = 1
	}
	goto a
c:
	x = *I(p.Add(a, v(u(G))+4))
	aH = f + 4
	eG = base.B2i32(f == x)
	if f == x {
		goto ak
	}
	aI = aH
al:
	if f == x {
		goto am
	}
	aJ = aH
an:
	f = aJ
	al = aI
	goto I
Y:
	ar = cL
	goto Z
aa:
	cO = *I(p.Add(a, v(u(l2))+64))
	cP = *I(p.Add(a, v(u(l2))+76))
	t = cP
	at = as
	au = 0
	O = cO
ao:
	cQ = Fn9471(m, t, ar)
	a = m.M
	if cQ != 0 {
		goto ap
	}
	P = O
aq:
	cR = Fn9478(m, t)
	a = m.M
	av = at + -1
	if av != 0 {
		t = t + cR + 1
		at = av
		au = P
		O = O + 24
		goto ao
	}
	d = P
	goto ab
ap:
	P = au
	goto aq
ai:
	eA = *I(p.Add(a, v(u(l2))+128))
	if eA == 0 {
		goto ar
	}
	Fn58989(m, 1085448, 517148, 2669)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto e
ac:
	da = *I(p.Add(a, v(u(l2))+128))
	if da == 0 {
		goto as
	}
	db = *I(p.Add(a, u(l1)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 232, 4)))
	dd = m.T0[dc].(func(*base.Module, i) i)(m, l1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		goto c
	}
	df = *I(p.Add(a, u(c)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 280, 4)))
	dh = m.T0[dg].(func(*base.Module, i) i)(m, c)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	R = Fn11138(m, b+20, 124234)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	dl = Fn46345(m, dh, R, dk)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto at
	}
	dD = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < dD {
		goto au
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, dE)
	a = m.M
au:
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))))
	if 253 < u((dF+-1)&255) {
		goto m
	}
	dG = *I(p.Add(a, u(c)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 280, 4)))
	dI = m.T0[dH].(func(*base.Module, i) i)(m, c)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	U = Fn11138(m, b+20, 486622)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = i(*B(p.Add(a, v(u(d))+20)))
	dM = Fn46345(m, dI, U, dL)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto av
	}
	dR = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < dR {
		goto m
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Fn9058(m, dS)
	a = m.M
m:
	dT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if 253 < u((dT+-1)&255) {
		goto c
	}
	dU = *I(p.Add(a, u(c)))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 280, 4)))
	dW = m.T0[dV].(func(*base.Module, i) i)(m, c)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	V = Fn11138(m, b+20, 473157)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = i(*B(p.Add(a, v(u(d))+21)))
	d0 = Fn46345(m, dW, V, dZ)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto aw
	}
	d5 = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < d5 {
		goto c
	}
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Fn9058(m, d6)
	a = m.M
	goto c
ae:
	c7 = i(m.ExcTag)
	eV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < c8 {
		goto ax
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, c9)
	a = m.M
ax:
	{
		m.ExcTag = u(c7)
		m.ExcVals[0] = v(eV)
		m.ExcPending = 1
	}
	goto a
as:
	dq = *I(p.Add(a, u(c)))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 280, 4)))
	ds = m.T0[dr].(func(*base.Module, i) i)(m, c)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	T = Fn11138(m, b+20, 124234)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	dw = Fn46345(m, ds, T, dv)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto ay
	}
	dB = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < dB {
		goto c
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, dC)
	a = m.M
	goto c
at:
	dn = i(m.ExcTag)
	eW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	do = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < do {
		goto az
	}
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, dp)
	a = m.M
az:
	{
		m.ExcTag = u(dn)
		m.ExcVals[0] = v(eW)
		m.ExcPending = 1
	}
	goto a
ay:
	dy = i(m.ExcTag)
	eX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dz = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < dz {
		goto aA
	}
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, dA)
	a = m.M
aA:
	{
		m.ExcTag = u(dy)
		m.ExcVals[0] = v(eX)
		m.ExcPending = 1
	}
	goto a
av:
	dO = i(m.ExcTag)
	eY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dP = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < dP {
		goto aB
	}
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Fn9058(m, dQ)
	a = m.M
aB:
	{
		m.ExcTag = u(dO)
		m.ExcVals[0] = v(eY)
		m.ExcPending = 1
	}
	goto a
aw:
	d2 = i(m.ExcTag)
	eZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < d3 {
		goto aC
	}
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Fn9058(m, d4)
	a = m.M
aC:
	{
		m.ExcTag = u(d2)
		m.ExcVals[0] = v(eZ)
		m.ExcPending = 1
	}
	goto a
ag:
	aE = g + 4
	w = *I(p.Add(a, v(u(Y))+4))
	ew = base.B2i32(g == w)
	if g == w {
		goto aD
	}
	aF = aE
aE:
	if g == w {
		goto aF
	}
	aG = aE
aG:
	if aG != aA {
		g = aF
		goto af
	}
	o = X
	goto d
ah:
	et = i(m.ExcTag)
	e0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eu = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < eu {
		goto aH
	}
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn9058(m, ev)
	a = m.M
aH:
	{
		m.ExcTag = u(et)
		m.ExcVals[0] = v(e0)
		m.ExcPending = 1
	}
	goto a
aD:
	aF = g
	goto aE
aF:
	aG = w
	goto aG
ar:
	eC = Fn54099(m, K)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != 0 {
		goto aI
	}
	Fn58989(m, 1427700, 517148, 2670)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto e
aI:
	Fn54160(m, b+8, b+4)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto c
ak:
	aI = x
	goto al
am:
	aJ = f
	goto an
}
func Fn56429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bj, c, f, bk, z, as, bl, bm, at, bn, bo, bp, bq, au, ad, av i
	var br, aw, bs, bt, bu, g, bv, d, l, ae, ax, ay, bw, bx, A, by i
	var az, r, af, bz, bA, bB, bC, aA, aB, ag, aC, bD, bE, bF, aD, bG i
	var bH, bI, ah, aE, aF, aG, aH, bJ, bK, bL, bM, bN, aI, aJ, bO, aK i
	var bP, bQ, bR, bS, bT, aL, bU, aM, s, aN, aO, aP, aQ, bV, t, C i
	var bW, n, D, E, F, G, K, bX, bY, bZ, b0, b1, ai, aR, b2, b3 i
	var b4, L, b5, b6, aS, aT, b7, aj, e, b8, N, aU, b9, ca, cb, ak i
	var aV, cc, cd, O, al, ce, cf, cg, ch, am, ci, cj, ck, aW, cl, cm i
	var cn, an, co, cp, aX, cq, aY, w, aZ, a0, a1, a2, cr, x, P, cs i
	var o, Q, R, T, U, V, ct, cu, cv, cw, ao, a3, cx, cy, cz, cA i
	var cB, cC, a4, a5, cD, a6, cE, cF, a7, cG, cH, cI, y, a8, a9, ba i
	var bb, bc, W, X, cJ, q, Y, Z, aa, ab, ac, cK, cL, cM, cN, bd i
	var cO, be, cP, cQ, cR, cS, ap, cT, cU, bf, bg, cV, cW, cX, aq, bh i
	var cY, cZ, ar, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da i
	var db, dc, dd, de, bi, df j
	_, _, _, _ = bo, bY, cu, cL
	bj = m.G0
	c = bj - 208
	m.G0 = c
	if l2 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = 3202
	*I(p.Add(a, v(u(c))+188)) = 518209
	db = *J(p.Add(a, v(u(c))+188))
	*J(p.Add(a, v(u(c))+112)) = db
	f = Fn54391(m, c+196, 2048, c+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	z = c + 180
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 48, 4)))
	at = i(u(bm)>>1) & 15
	if at != 0 {
		goto n
	}
	dc = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = dc
o:
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	bu = bt & 65519
	*H(p.Add(a, u(l3))) = h(bu)
	g = Fn54450(m, as, 0, 113, l2, l4, l4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	ae = g + 64
	ax = *I(p.Add(a, v(u(g))+64))
	if ax != 0 {
		goto p
	}
	ay = 0
q:
	bw = *I(p.Add(a, v(u(l0))+80))
	Fn54448(m, g, ay, bw, l2, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	A = l + 12
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	r = *I(p.Add(a, v(u(l1))+4))
	if ax == 0 {
		goto r
	}
	af = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = af
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bA = 0
	bB = *I(p.Add(a, k[7]))
	*I(p.Add(a, base.MemoryEA(m, v(u(bz+(bB+af)&A)), 0, 4))) = af
	if l4 == bA {
		goto s
	}
	Fn57774(m, A, 4, l4)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
s:
	aA = 24
	aB = 65280
	ag = 8
	aC = r<<(uint(aA)%32) | r&aB<<(uint(ag)%32) | (i(u(r)>>(uint(ag)%32))&aB | i(u(r)>>(uint(aA)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = aC
	bD = *I(p.Add(a, u(ae)))
	bE = 0
	bF = *I(p.Add(a, k[7]))
	aD = l + ag
	*I(p.Add(a, base.MemoryEA(m, v(u(bD+(bF+-1)&aD)), 0, 4))) = aC
	if l4 == bE {
		goto e
	}
	Fn57774(m, aD, 4, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
e:
	ah = az + 12
	if by == 0 {
		goto t
	}
	aE = 24
	aF = 65280
	aG = 8
	aH = d<<(uint(aE)%32) | d&aF<<(uint(aG)%32) | (i(u(d)>>(uint(aG)%32))&aF | i(u(d)>>(uint(aE)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4))) = aH
	bJ = *I(p.Add(a, v(u(l1))+64))
	bK = 0
	bL = *I(p.Add(a, k[7]))
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ+(bL+-1)&ah)), 0, 4))) = aH
	if l4 == bK {
		goto f
	}
	Fn57774(m, ah, 4, l4)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
f:
	aI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = aI
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, v(u(c))+172)) = g
	aJ = *I(p.Add(a, v(u(g))+184))
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(aJ)), 42, 1))))
	if bO < aI {
		goto u
	}
	aK = 101
v:
	*I(p.Add(a, v(u(c))+164)) = aJ + aK
	*I(p.Add(a, v(u(c))+156)) = 0
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(c))+152)) = bP
	bQ = *I(p.Add(a, v(u(l0))+80))
	bR = Fn56427(m, c+160, l3, bQ, c+156, c+152, l4)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto w
	}
	Fn58989(m, 207035, 518209, 3226)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c9 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c9+l2<<2)), 0, 4))) = d
	Fn54065(m, f, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto c
	}
	m.G0 = c + 208
	return
m:
	Fn58989(m, 1083543, 518209, 3201)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
n:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = bn&-131072 | i(512)<<(uint(at)%32)&130048
	bo = 0
	bp = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bq = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	au = (bp | bq<<16) & 131071
	if au != 0 {
		goto x
	}
	ad = 147456
y:
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 2))) = h(ad)
	av = c + 186
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	aw = 16
	bs = i(u(br<<(uint(aw)%32)&16515072|ad) >> (uint(aw) % 32))
	*B(p.Add(a, u(av))) = b(bs)
	goto o
x:
	ad = au | 131072
	goto y
a:
	c6 = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn54065(m, f, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(c6)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto c
p:
	ay = ae
	goto q
r:
	Fn57541(m, A, -1, 4, l4)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn57541(m, l+8, r, 4, l4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto e
t:
	Fn57541(m, ah, d, 4, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto f
u:
	aK = 99
	goto v
w:
	aL = 0
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	if bU < aL {
		goto z
	}
	aM = 101
A:
	s = l + aM
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+-2)), 0, 2))))
	aO = 8
	aP = aN<<(uint(aO)%32) | i(u(aN)>>(uint(aO)%32))
	aQ = aP & 65535
	bV = 0
	t = *I(p.Add(a, k[7]))
	C = s & (bV - t)
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 42, 1))))
	if bW <= -1 {
		goto B
	}
	n = aQ
g:
	if u(n) < u(t) {
		goto C
	}
	D = *I(p.Add(a, v(u(C))+34))
	E = *I(p.Add(a, v(u(C))+4))
	F = 24
	G = 65280
	K = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = E<<(uint(F)%32) | E&G<<(uint(K)%32) | (i(u(E)>>(uint(K)%32))&G | i(u(E)>>(uint(F)%32)))
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, v(u(c))+88)) = s
	*I(p.Add(a, v(u(c))+84)) = (t + -1) & s
	*I(p.Add(a, v(u(c))+92)) = D<<(uint(F)%32) | D&G<<(uint(K)%32) | (i(u(D)>>(uint(K)%32))&G | i(u(D)>>(uint(F)%32)))
	bX = *I(p.Add(a, k[9]))
	bY = Fn9386(m, bX, 1557723, c+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
z:
	aM = 99
	goto A
B:
	if aP&65535 == 0 {
		n = aL
		goto g
	}
	n = (t + -1) & (s + aQ)
	goto g
C:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if n != 0 {
		goto D
	}
	ai = 0
E:
	aR = (t + -1) & ai
	switch aR + -99 {
	case 0, 2:
		goto h
	case 1:
		goto F
	default:
	}
	switch aR + -112 {
	case 0, 4:
		goto h
	default:
	}
F:
	b3 = *I(p.Add(a, v(u(l0))+80))
	b4 = *I(p.Add(a, u(f)))
	L = Fn53958(m, b3, ai, d, b4, l2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if l2 != b1 {
		goto G
	}
	b6 = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b6+l2<<2)), 0, 4)))
	*I(p.Add(a, v(u(c))+148)) = aS
	aT = *I(p.Add(a, v(u(l0))+80))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 24, 4)))
	*I(p.Add(a, v(u(c))+144)) = b7
	aj = l2 + 1
	e = Fn54450(m, aT, 0, 113, aj, l4, l4)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	aU = *I(p.Add(a, v(u(e))+64))
	b9 = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = b9
	Fn53491(m, l0, c+204)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn53491(m, l0+12, c+204)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ak = e + 64
	if aU != 0 {
		goto H
	}
	aV = 0
I:
	cc = *I(p.Add(a, v(u(l0))+80))
	Fn54448(m, e, aV, cc, aj, l4)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	O = N + 12
	if aU == 0 {
		goto J
	}
	al = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = al
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	cf = 0
	cg = *I(p.Add(a, k[7]))
	*I(p.Add(a, base.MemoryEA(m, v(u(ce+(cg+al)&O)), 0, 4))) = al
	if l4 == cf {
		goto K
	}
	Fn57774(m, O, 4, l4)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
K:
	am = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4))) = am
	ci = *I(p.Add(a, u(ak)))
	cj = 0
	ck = *I(p.Add(a, k[7]))
	aW = N + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(ci+(ck+am)&aW)), 0, 4))) = am
	if l4 == cj {
		goto i
	}
	Fn57774(m, aW, 4, l4)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
i:
	*I(p.Add(a, v(u(c))+132)) = 3250
	*I(p.Add(a, v(u(c))+128)) = 518209
	dd = *J(p.Add(a, v(u(c))+128))
	*J(p.Add(a, v(u(c))+64)) = dd
	an = 0
	co = Fn53750(m, c+144, c+180, 2, an, an, c+64, l4, an)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 184, 4)))
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(aX)), 42, 1))))
	if cq < 0 {
		goto L
	}
	aY = 101
M:
	w = aX + aY
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+-2)), 0, 2))))
	a0 = 8
	a1 = aZ<<(uint(a0)%32) | i(u(aZ)>>(uint(a0)%32))
	a2 = a1 & 65535
	cr = 0
	x = *I(p.Add(a, k[7]))
	P = w & (cr - x)
	cs = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 42, 1))))
	if -1 < cs {
		o = a2
		goto j
	}
	if a1&65535 != 0 {
		goto N
	}
	o = 0
j:
	if u(o) < u(x) {
		goto O
	}
	Q = *I(p.Add(a, v(u(P))+34))
	R = *I(p.Add(a, v(u(P))+4))
	T = 24
	U = 65280
	V = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = R<<(uint(T)%32) | R&U<<(uint(V)%32) | (i(u(R)>>(uint(V)%32))&U | i(u(R)>>(uint(T)%32)))
	*I(p.Add(a, v(u(c))+32)) = o
	*I(p.Add(a, v(u(c))+40)) = w
	*I(p.Add(a, v(u(c))+36)) = (x + -1) & w
	*I(p.Add(a, v(u(c))+44)) = Q<<(uint(T)%32) | Q&U<<(uint(V)%32) | (i(u(Q)>>(uint(V)%32))&U | i(u(Q)>>(uint(T)%32)))
	ct = *I(p.Add(a, k[9]))
	cu = Fn9386(m, ct, 1557723, c+32)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
h:
	Fn58989(m, 1444256, 518209, 3230)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
D:
	ai = C + n
	goto E
G:
	cU = *I(p.Add(a, u(l0)))
	bf = l2 + 1
	bg = 2
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU+bf<<(uint(bg)%32))), 0, 4)))
	*I(p.Add(a, v(u(c))+148)) = cV
	cW = *I(p.Add(a, v(u(l0))+80))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 24, 4)))
	*I(p.Add(a, v(u(c))+144)) = cX
	*I(p.Add(a, v(u(c))+132)) = 3280
	*I(p.Add(a, v(u(c))+128)) = 518209
	de = *J(p.Add(a, v(u(c))+128))
	*J(p.Add(a, v(u(c))+72)) = de
	aq = 0
	bh = Fn53750(m, c+144, c+180, bg, aq, aq, c+72, l4, aq)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bi = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = bi
	*J(p.Add(a, v(u(c))+128)) = bi
	cZ = *I(p.Add(a, v(u(l0))+80))
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = ar
	*I(p.Add(a, v(u(c))+200)) = ar
	Fn57696(m, bh, cZ, L, 4, c+200, c+204, c+128, ar)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+204)) = 0
	c1 = *I(p.Add(a, u(f)))
	*I(p.Add(a, v(u(c))+200)) = c1
	c2 = *I(p.Add(a, v(u(l0))+80))
	c3 = Fn56427(m, c+128, L, c2, c+204, c+200, l4)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 != 0 {
		goto d
	}
	Fn56429(m, l0, bh, bf, L, l4, l5)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto d
H:
	aV = ak
	goto I
J:
	Fn57541(m, O, -1, 4, l4)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn57541(m, N+8, -1, 4, l4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto i
L:
	aY = 99
	goto M
N:
	o = (x + -1) & (w + a2)
	goto j
O:
	if o != 0 {
		goto P
	}
	ao = 0
Q:
	a3 = (x + -1) & ao
	switch a3 + -99 {
	case 0, 2:
		goto k
	case 1:
		goto R
	default:
	}
	switch a3 + -112 {
	case 0, 4:
		goto k
	default:
	}
R:
	cy = *I(p.Add(a, v(u(l0))+80))
	cz = *I(p.Add(a, u(f)))
	cA = Fn53958(m, cy, ao, aS, cz, aj)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cC+l2<<2)), 0, 4))) = d
	a4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = a4
	*J(p.Add(a, v(u(c))+128)) = 0
	*I(p.Add(a, v(u(c))+140)) = e
	a5 = *I(p.Add(a, v(u(e))+184))
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(a5)), 42, 1))))
	if cD < a4 {
		goto S
	}
	a6 = 101
T:
	*I(p.Add(a, v(u(c))+132)) = a5 + a6
	*I(p.Add(a, v(u(c))+200)) = 0
	cE = *I(p.Add(a, u(f)))
	*I(p.Add(a, v(u(c))+124)) = cE
	cF = *I(p.Add(a, v(u(l0))+80))
	a7 = Fn56427(m, c+128, cA, cF, c+200, c+124, l4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn54480(m, a7, l4)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if a7 != 0 {
		goto U
	}
	Fn58989(m, 207035, 518209, 3265)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
k:
	Fn58989(m, 1444147, 518209, 3253)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
P:
	ao = P + o
	goto Q
S:
	a6 = 99
	goto T
U:
	y = *I(p.Add(a, v(u(c))+132))
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+-2)), 0, 2))))
	a9 = 8
	ba = a8<<(uint(a9)%32) | i(u(a8)>>(uint(a9)%32))
	bb = ba & 65535
	bc = 0
	W = *I(p.Add(a, k[7]))
	X = (bc - W) & y
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 42, 1))))
	if cJ <= -1 {
		goto V
	}
	q = bb
l:
	if u(q) < u(W) {
		goto W
	}
	Y = *I(p.Add(a, v(u(X))+34))
	Z = *I(p.Add(a, v(u(X))+4))
	aa = 24
	ab = 65280
	ac = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = Z<<(uint(aa)%32) | Z&ab<<(uint(ac)%32) | (i(u(Z)>>(uint(ac)%32))&ab | i(u(Z)>>(uint(aa)%32)))
	*I(p.Add(a, u(c))) = q
	*I(p.Add(a, v(u(c))+8)) = y
	*I(p.Add(a, v(u(c))+4)) = (W + -1) & y
	*I(p.Add(a, v(u(c))+12)) = Y<<(uint(aa)%32) | Y&ab<<(uint(ac)%32) | (i(u(Y)>>(uint(ac)%32))&ab | i(u(Y)>>(uint(aa)%32)))
	cK = *I(p.Add(a, k[9]))
	cL = Fn9386(m, cK, 1557723, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
V:
	if ba&65535 == 0 {
		q = bc
		goto l
	}
	q = (W + -1) & (y + bb)
	goto l
W:
	if q != 0 {
		goto X
	}
	bd = 0
Y:
	*I(p.Add(a, v(u(c))+132)) = bd
	cO = *I(p.Add(a, v(u(l0))+80))
	be = Fn56427(m, c+128, L, cO, c+200, c+124, l4)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn54482(m, e, be, l4)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if be != 0 {
		goto Z
	}
	Fn58989(m, 207035, 518209, 3270)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
X:
	bd = X + q
	goto Y
Z:
	cS = *I(p.Add(a, v(u(l0))+92))
	ap = cS + 1
	*I(p.Add(a, v(u(l0))+92)) = ap
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if u(ap) <= u(cT) {
		goto d
	}
	*I(p.Add(a, u(l5))) = ap
	goto d
}
func Fn58714(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, bb, c, ah, ai, bc, bd, aj, be, ak, al, bf, bg, bh, bi, am i
	var d, R, t, an, ao, bj, bk, bl, ap, aq, bm, bn, bo, K, ar, bp i
	var bq, br, A, bs, as, S, bt, C, T, bu, bv, D, bw, W, bx, at i
	var L, au, av, aw, by, bz, ax, ay, az, N, E, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, X, bJ, bK, Y, Z, g, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, bY, aA, bZ, aB, b0, aa, b1, b2, b3 i
	var aC, b4, b5, b6, aD, aE, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg i
	var aF, s, ch, ci, aG, cj, ck, cl, cm, aH, e, ab, w, aI, aJ, cn i
	var co, cp, aK, aL, cq, cr, cs, aM, ct, cu, cv, F, cw, aN, cx, ac i
	var cy, cz, ad, cA, ae, cB, cC, O, cD, aO, cE, cF, cG, cH, cI, cJ i
	var cK, cL, cM, cN, P, cO, aP, aQ, aR, aS, cP, cQ, cR, Q, aT, aU i
	var aV, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 i
	var c7, c8, c9, da, db, dc, dd, de, df, dg, f, af, x, aW, aX, dh i
	var di, dj, aY, aZ, dk, dl, dm, a0, dn, do, dp, G, dq, a1, dr, ag i
	var ds, dt, du, dv, dw, dx, dy i
	var y, l, dz, dA, dB, dC, dD, dE, dF, dG, dH, n, a2, a3, a4, a5 j
	var a6, a7, a8, a9, ba, dI, z, o, dJ, dK, dL, dM, dN, dO, dP, dQ j
	var dR, dS, dT, dU, q, dV, dW, dX, dY, dZ, d0, d1, d2, d3 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bc, bf, bj, bm, bF, bT, bW, ce, ch, ck, cn, cq, cL, cZ, c3, dc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = df, dh, dk, dx, dz, dA, dB, dC, dD, dJ, dK, dL, dM, dN, dS, dU
	_, _, _, _, _ = dV, dW, dX, dY, dZ
	r = 0
	y = 0
	bb = m.G0
	c = bb - 2352
	m.G0 = c
	ah = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = r
	ai = c + 84
	*I(p.Add(a, u(ah))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4))) = r
	*J(p.Add(a, v(u(c))+596)) = y
	*I(p.Add(a, v(u(c))+68)) = ai
	bc = 76
	bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4)))))
	aj = 1
	be = bd + aj
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(be))
	ak = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = r
	al = c + 628
	*I(p.Add(a, u(ak))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = r
	*J(p.Add(a, v(u(c))+1140)) = y
	*I(p.Add(a, v(u(c))+612)) = al
	bf = 620
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4)))))
	bh = bg + aj
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4))), u(bh))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = r
	*B(p.Add(a, v(u(c))+1154)) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 4))) = r
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = c + 64
	R = 1
	t = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = l
	an = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(R)
	*I(p.Add(a, v(u(d))+1084)) = t
	*J(p.Add(a, v(u(d))+1076)) = l
	ao = c + 628
	*I(p.Add(a, v(u(d))+548)) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = t
	*I(p.Add(a, u(an))) = ao
	bj = 556
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bl = bk + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bl))
	*J(p.Add(a, u(d))) = l
	ap = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = l
	*I(p.Add(a, v(u(d))+540)) = t
	*J(p.Add(a, v(u(d))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = t
	aq = c + 84
	*I(p.Add(a, v(u(d))+4)) = aq
	*I(p.Add(a, u(ap))) = aq
	bm = 12
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bo = bn + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bo))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = l
	*H(p.Add(a, v(u(d))+1088)) = h(t)
	*B(p.Add(a, v(u(d))+1090)) = b(t)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	K = base.B2i32(u(am+51200015) < 399999) | base.B2i32(am == bi)
	if K == 0 {
		goto g
	}
	ar = *I(p.Add(a, v(u(c))+1164))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar<<2)), 14862258, 1))))
	if bp != 1 {
		goto o
	}
	*I(p.Add(a, v(u(c))+1164)) = 2
o:
	if ar != 2 {
		goto g
	}
	bq = i(*B(p.Add(a, v(u(c))+1154)))
	if bq != 1 {
		goto p
	}
	br = *I(p.Add(a, v(u(c))+1156))
	A = br<<6&8128 + 18416584
	bs = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch bs + -1 {
	case 0, 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	default:
	}
	dz = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
c:
	as = 0
	*I(p.Add(a, v(u(c))+1156)) = as
	*B(p.Add(a, v(u(c))+1154)) = b(as)
p:
	*I(p.Add(a, v(u(c))+1164)) = 2
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1204, 4))) = 224
	*I(p.Add(a, v(u(c))+1200)) = 338445
	dE = *J(p.Add(a, v(u(c))+1200))
	*J(p.Add(a, v(u(c))+56)) = dE
	S = l0 + 4
	Fn52839(m, S, c+56)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	dF = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2344, 8))) = dF
	*I(p.Add(a, v(u(c))+1204)) = 52
	*I(p.Add(a, v(u(c))+1200)) = 501370
	dG = *J(p.Add(a, v(u(c))+1200))
	*J(p.Add(a, v(u(c))+48)) = dG
	C = l0 + 44
	T = 0
	bu = Fn53750(m, c+2344, C, 2, T, T, c+48, c+64, T)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 184, 4)))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 60, 1))))
	W = 8
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 61, 1))))
	at = bw<<(uint(W)%32) | bx
	L = *I(p.Add(a, v(u(D))+56))
	au = 24
	av = 65280
	aw = L<<(uint(au)%32) | L&av<<(uint(W)%32) | (i(u(L)>>(uint(W)%32))&av | i(u(L)>>(uint(au)%32)))
	if aw == -1 {
		goto h
	}
	if 37 < u(at) {
		goto h
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dw = i(m.ExcTag)
	d3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dx = Fn53157(m, c+64)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto u
	}
	{
		m.ExcTag = u(dw)
		m.ExcVals[0] = v(d3)
		m.ExcPending = 1
	}
u:
	return
t:
	dD = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
	goto c
s:
	dC = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
	goto c
r:
	dB = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
	goto c
q:
	dA = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), base.Ui64(j(1))))
	goto c
h:
	bz = *I(p.Add(a, k[7]))
	if u((bz+-1)&(D+56)) < 38 {
		goto v
	}
	ax = c + 1764
	ay = c + 1220
	az = D
	N = at
	E = aw
w:
	if E != -1 {
		goto x
	}
	bA = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(bA))
	bB = base.AtomicLoad32_8u(m, l0, i(32))
	if bB != 1 {
		goto y
	}
	bC = 0
	base.AtomicStore32_8(m, l0, i(32), bC)
	bD = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = 0
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = bG + 1
y:
	Fn57561(m, c+64)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
z:
	bW = Fn53157(m, c+64)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.G0 = c + 2352
	return
v:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto f
A:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 38, 1))))
	aA = 8
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 39, 1))))
	aB = bY<<(uint(aA)%32) | bZ
	b0 = i(*B(p.Add(a, v(u(g))+35)))
	aa = Y + N
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	b2 = i(*B(p.Add(a, v(u(g))+36)))
	b3 = i(*B(p.Add(a, v(u(g))+37)))
	aC = b0<<16 | b1<<24 | b2<<(uint(aA)%32) | b3
	if aC == -1 {
		goto i
	}
	if 37 < u(aB) {
		goto i
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto f
x:
	*I(p.Add(a, v(u(c))+2348)) = E
	bI = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(c))+2344)) = bI
	*I(p.Add(a, v(u(c))+1204)) = 127
	*I(p.Add(a, v(u(c))+1200)) = 501171
	dH = *J(p.Add(a, v(u(c))+1200))
	*J(p.Add(a, v(u(c))+40)) = dH
	X = 0
	bJ = Fn53750(m, c+2344, C, 2, X, X, c+40, c+64, X)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 184, 4)))
	Z = N + -34
	g = Y + Z
	n = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	a9 = n<<(uint(a2)%64) | n&a3<<(uint(a4)%64) | (n&a5<<(uint(a6)%64) | n&a7<<(uint(a8)%64)) | (j(v(n)>>(uint(a8)%64))&a7 | j(v(n)>>(uint(a6)%64))&a5 | (j(v(n)>>(uint(a4)%64))&a3 | j(v(n)>>(uint(a2)%64))))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if v(a9) < v(ba) {
		goto A
	}
	if a9 != ba {
		goto j
	}
	bL = *I(p.Add(a, v(u(l0))+36))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if bL != bM {
		goto j
	}
	dI = *J(p.Add(a, v(u(l1))+8))
	Fn58974(m, l0, E, Z, dI)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
j:
	bO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(bO))
	bP = base.AtomicLoad32_8u(m, l0, i(32))
	if bP != 1 {
		goto B
	}
	bQ = 0
	base.AtomicStore32_8(m, l0, i(32), bQ)
	bR = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 0
	bU = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = bU + 1
B:
	Fn57561(m, c+64)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto z
i:
	b5 = *I(p.Add(a, k[7]))
	if 37 < u((b5+-1)&aa) {
		goto C
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto f
C:
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 2))))
	aE = 8
	if (aD<<(uint(aE)%32)|i(u(aD)>>(uint(aE)%32)))&65535 != 4 {
		goto k
	}
	b7 = i(*B(p.Add(a, v(u(g))+31)))
	b8 = i(*B(p.Add(a, v(u(g))+30)))
	if b7|b8 != 0 {
		goto k
	}
	b9 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(b9))
	ca = base.AtomicLoad32_8u(m, l0, i(32))
	if ca != 1 {
		goto D
	}
	cb = 0
	base.AtomicStore32_8(m, l0, i(32), cb)
	cc = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 0
	cf = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = cf + 1
D:
	Fn57561(m, c+64)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aF = c + 1208
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = z
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1216)), 0, 4))) = s
	*I(p.Add(a, u(aF))) = ay
	*J(p.Add(a, v(u(c))+1200)) = z
	*I(p.Add(a, v(u(c))+1740)) = s
	*J(p.Add(a, v(u(c))+1732)) = z
	*I(p.Add(a, v(u(c))+1204)) = ay
	ch = 1212
	ci = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1212), 4)))))
	aG = 1
	cj = ci + aG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1212), 4))), u(cj))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1760)), 0, 4))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1752)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1744)), 0, 8))) = z
	*I(p.Add(a, v(u(c))+2284)) = s
	*J(p.Add(a, v(u(c))+2276)) = z
	*I(p.Add(a, v(u(c))+1752)) = ax
	*I(p.Add(a, v(u(c))+1748)) = ax
	ck = 1756
	cl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1756), 4)))))
	cm = cl + aG
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1756), 4))), u(cm))
	*I(p.Add(a, v(u(c))+2292)) = s
	*B(p.Add(a, v(u(c))+2290)) = b(s)
	*I(p.Add(a, v(u(c))+2304)) = s
	aH = K
E:
	e = c + 1200
	ab = 1
	w = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = o
	aI = c + 1752
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(ab)
	*I(p.Add(a, v(u(e))+1084)) = w
	*J(p.Add(a, v(u(e))+1076)) = o
	aJ = c + 1764
	*I(p.Add(a, v(u(e))+548)) = aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1760)), 0, 4))) = w
	*I(p.Add(a, u(aI))) = aJ
	cn = 556
	co = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	cp = co + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(cp))
	*J(p.Add(a, u(e))) = o
	aK = c + 1208
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = o
	*I(p.Add(a, v(u(e))+540)) = w
	*J(p.Add(a, v(u(e))+532)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1216)), 0, 4))) = w
	aL = c + 1220
	*I(p.Add(a, v(u(e))+4)) = aL
	*I(p.Add(a, u(aK))) = aL
	cq = 12
	cr = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	cs = cr + ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(cs))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = o
	*H(p.Add(a, v(u(e))+1088)) = h(w)
	*B(p.Add(a, v(u(e))+1090)) = b(w)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	if K == 0 {
		goto l
	}
	aM = *I(p.Add(a, v(u(c))+2300))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM<<2)), 14862258, 1))))
	if ct != 1 {
		goto F
	}
	*I(p.Add(a, v(u(c))+2300)) = 2
F:
	if aM != 2 {
		goto l
	}
	cu = i(*B(p.Add(a, v(u(c))+2290)))
	if cu != 1 {
		goto G
	}
	cv = *I(p.Add(a, v(u(c))+2292))
	F = cv<<6&8128 + 18416584
	cw = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch cw + -1 {
	case 0, 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	default:
	}
	dJ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, F, i(0), 8))), base.Ui64(j(1))))
d:
	aN = 0
	*I(p.Add(a, v(u(c))+2292)) = aN
	*B(p.Add(a, v(u(c))+2290)) = b(aN)
G:
	*I(p.Add(a, v(u(c))+2300)) = 2
l:
	*I(p.Add(a, v(u(c))+2348)) = 224
	*I(p.Add(a, v(u(c))+2344)) = 338445
	dO = *J(p.Add(a, v(u(c))+2344))
	*J(p.Add(a, v(u(c))+32)) = dO
	Fn52839(m, S, c+32)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	dP = *J(p.Add(a, v(u(l0))+36))
	*J(p.Add(a, v(u(c))+2336)) = dP
	*I(p.Add(a, v(u(c))+2348)) = 52
	*I(p.Add(a, v(u(c))+2344)) = 501370
	dQ = *J(p.Add(a, v(u(c))+2344))
	*J(p.Add(a, v(u(c))+24)) = dQ
	ac = 0
	cy = Fn53750(m, c+2336, C, 2, ac, ac, c+24, c+1200, ac)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 184, 4)))
	*I(p.Add(a, v(u(c))+2340)) = E
	cA = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(c))+2336)) = cA
	*I(p.Add(a, v(u(c))+2348)) = 127
	*I(p.Add(a, v(u(c))+2344)) = 501171
	dR = *J(p.Add(a, v(u(c))+2344))
	*J(p.Add(a, v(u(c))+16)) = dR
	ae = 0
	cB = Fn53750(m, c+2336, C, 2, ae, ae, c+16, c+1200, ae)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 184, 4)))
	if aH&1 != 0 {
		goto L
	}
	Fn57541(m, O+Z+16, 0, 2, c+1200)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
L:
	aO = O + 60
	cE = Fn53328(m, aO, 0, c+1200)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	if cE != 0 {
		goto M
	}
	cG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(cG))
	cH = base.AtomicLoad32_8u(m, l0, i(32))
	if cH != 1 {
		goto N
	}
	cI = 0
	base.AtomicStore32_8(m, l0, i(32), cI)
	cJ = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, cJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = 0
	cM = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[11])) = cM + 1
N:
	Fn57561(m, c+1200)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	aH = 1
	goto E
m:
	f = c + 64
	af = 1
	x = 0
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = q
	aW = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(af)
	*I(p.Add(a, v(u(f))+1084)) = x
	*J(p.Add(a, v(u(f))+1076)) = q
	aX = c + 628
	*I(p.Add(a, v(u(f))+548)) = aX
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = x
	*I(p.Add(a, u(aW))) = aX
	dh = 556
	di = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	dj = di + af
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(dj))
	*J(p.Add(a, u(f))) = q
	aY = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = q
	*I(p.Add(a, v(u(f))+540)) = x
	*J(p.Add(a, v(u(f))+532)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = x
	aZ = c + 84
	*I(p.Add(a, v(u(f))+4)) = aZ
	*I(p.Add(a, u(aY))) = aZ
	dk = 12
	dl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	dm = dl + af
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(dm))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = q
	*H(p.Add(a, v(u(f))+1088)) = h(x)
	*B(p.Add(a, v(u(f))+1090)) = b(x)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	if K == 0 {
		goto n
	}
	a0 = *I(p.Add(a, v(u(c))+1164))
	dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0<<2)), 14862258, 1))))
	if dn != 1 {
		goto O
	}
	*I(p.Add(a, v(u(c))+1164)) = 2
O:
	if a0 != 2 {
		goto n
	}
	do = i(*B(p.Add(a, v(u(c))+1154)))
	if do != 1 {
		goto P
	}
	dp = *I(p.Add(a, v(u(c))+1156))
	G = dp<<6&8128 + 18416584
	dq = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch dq + -1 {
	case 0, 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	default:
	}
	dV = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
e:
	a1 = 0
	*I(p.Add(a, v(u(c))+1156)) = a1
	*B(p.Add(a, v(u(c))+1154)) = b(a1)
P:
	*I(p.Add(a, v(u(c))+1164)) = 2
n:
	*I(p.Add(a, v(u(c))+1204)) = 224
	*I(p.Add(a, v(u(c))+1200)) = 338445
	d0 = *J(p.Add(a, v(u(c))+1200))
	*J(p.Add(a, v(u(c))+8)) = d0
	Fn52839(m, S, c+8)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	d1 = *J(p.Add(a, v(u(l0))+36))
	*J(p.Add(a, v(u(c))+2344)) = d1
	*I(p.Add(a, v(u(c))+1204)) = 52
	*I(p.Add(a, v(u(c))+1200)) = 501370
	d2 = *J(p.Add(a, v(u(c))+1200))
	*J(p.Add(a, u(c))) = d2
	ag = 0
	ds = Fn53750(m, c+2344, C, 2, ag, ag, c, c+64, ag)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 184, 4)))
	az = du
	N = aB
	E = aC
	goto w
U:
	df = Fn53157(m, c+1200)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto m
k:
	Fn54504(m, az+46, aa, c+64)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = 0
	c7 = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	dU = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, c7, i(112), 8))), base.Ui64(j(1))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(c6))
	c8 = base.AtomicLoad32_8u(m, l0, i(32))
	if c8 != 1 {
		goto V
	}
	c9 = 0
	base.AtomicStore32_8(m, l0, i(32), c9)
	da = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, da)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = 0
	dd = *I(p.Add(a, k[11]))
	*I(p.Add(a, k[11])) = dd + 1
V:
	Fn57561(m, c+64)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto m
b:
	c2 = i(m.ExcTag)
	dT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c3 = Fn53157(m, c+1200)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(dT)
		m.ExcPending = 1
	}
	goto a
M:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 70, 4)))
	Fn54504(m, ad+46, O+N, c+1200)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	aP = 24
	aQ = 65280
	aR = 8
	aS = P<<(uint(aP)%32) | P&aQ<<(uint(aR)%32) | (i(u(P)>>(uint(aR)%32))&aQ | i(u(P)>>(uint(aP)%32)))
	cP = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	dS = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, cP, i(112), 8))), base.Ui64(j(1))))
W:
	cQ = Fn53324(m, aO, 0, c+1200)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	if cQ == 0 {
		goto W
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 42, 4)))
	aT = 24
	aU = 65280
	aV = 8
	Fn57541(m, ad+42, Q<<(uint(aT)%32)|Q&aU<<(uint(aV)%32)|(i(u(Q)>>(uint(aV)%32))&aU|i(u(Q)>>(uint(aT)%32)))-aS, 4, c+1200)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = cT - aS
	cU = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), u(cU))
	cV = base.AtomicLoad32_8u(m, l0, i(32))
	if cV != 1 {
		goto X
	}
	cW = 0
	base.AtomicStore32_8(m, l0, i(32), cW)
	cX = *I(p.Add(a, v(u(l0))+8))
	Fn57688(m, cX)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	cZ = 0
	c0 = *I(p.Add(a, k[11]))
	*I(p.Add(a, k[11])) = c0 + 1
X:
	Fn57561(m, c+1200)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	goto U
K:
	dN = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, F, i(0), 8))), base.Ui64(j(1))))
	goto d
J:
	dM = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, F, i(0), 8))), base.Ui64(j(1))))
	goto d
I:
	dL = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, F, i(0), 8))), base.Ui64(j(1))))
	goto d
H:
	dK = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, F, i(0), 8))), base.Ui64(j(1))))
	goto d
T:
	dZ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
	goto e
S:
	dY = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
	goto e
R:
	dX = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
	goto e
Q:
	dW = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, G, i(0), 8))), base.Ui64(j(1))))
	goto e
}
func Fn64372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, c, d, az, aA, aB, x, N, O, y, aC, z, P, Q, R, T i
	var U, V, W, X, aD, aE, r, f, aF, n, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, Y, Z, aa, g i
	var aY, aZ, a0, ab, a1, a2, a3, a4, ac, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, ad, bk, bl, bm, bn, ae, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, af, bB, A, ag, ah i
	var C, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, bV, bW, bX, e, bY, bZ, D, b0, ai, b1, b2, b3 i
	var b4, k, b5, l, b6, aj, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg i
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, ak, cu, cv i
	var cw, cx, al, cy, cz, cA, cB, am, cC, cD, cE, cF, s, cG, cH, cI i
	var cJ, cK, cL, cM, cN, E, cO, h, cP, cQ, cR, cS, cT, cU, cV, cW i
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, F, c8, c9, da, db i
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr i
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH i
	var dI, an, t, o, ao, ap, G, aq, dJ, H, ar, dK, dL, dM, dN, dO i
	var dP, dQ, dR, dS, dT, as, at, w, q, au, av, K, aw, dU, L, ax i
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 i
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej j
	_, _, _, _, _, _, _, _ = aR, bL, bN, b3, cE, cU, dv, dx
	ay = m.G0
	c = ay - 368
	m.G0 = c
	d = Fn45321(m, c+316, 2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4))) = 0
	*J(p.Add(a, v(u(c))+304)) = 0
	aA = Fn45369(m, d, c+304)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	if aA == 0 {
		goto m
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 788, 4)))
	if x == N {
		goto n
	}
	O = N
o:
	y = O + -72
	Fn45324(m, y)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	if y != x {
		O = y
		goto o
	}
n:
	*J(p.Add(a, base.MemoryEA(m, 0, 18744776, 8))) = 0
	*I(p.Add(a, v(u(l0))+788)) = x
j:
	as = 122
p:
	*I(p.Add(a, v(u(c))+112)) = c + 304
	at = c + 112
	w = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if q == 0 {
		goto q
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if q == au {
		L = q
		ax = w
		goto r
	}
	av = au
s:
	K = av + -44
	Fn45372(m, K)
	a = m.M
	if K != q {
		av = K
		goto s
	}
	aw = *I(p.Add(a, u(at)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	L = dU
	ax = aw
r:
	*I(p.Add(a, v(u(w))+4)) = q
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	Fn9018(m, L, dV-L)
	a = m.M
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	dW = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < dW {
		goto t
	}
	dX = *I(p.Add(a, v(u(d))+36))
	dY = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, dX, dY&2147483647)
	a = m.M
t:
	dZ = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < dZ {
		goto u
	}
	d0 = *I(p.Add(a, v(u(d))+20))
	d1 = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, d0, d1&2147483647)
	a = m.M
u:
	d2 = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < d2 {
		goto v
	}
	d3 = *I(p.Add(a, v(u(d))+8))
	d4 = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, d3, d4&2147483647)
	a = m.M
v:
	m.G0 = c + 368
	return as
a:
	return 0
d:
	dI = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = c + 304
	an = c + 112
	t = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if o == 0 {
		goto w
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if o == ao {
		H = o
		ar = t
		goto x
	}
	ap = ao
y:
	G = ap + -44
	Fn45372(m, G)
	a = m.M
	if G != o {
		ap = G
		goto y
	}
	aq = *I(p.Add(a, u(an)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	H = dJ
	ar = aq
x:
	*I(p.Add(a, v(u(t))+4)) = o
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	Fn9018(m, H, dK-H)
	a = m.M
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11015732
	dL = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < dL {
		goto z
	}
	dM = *I(p.Add(a, v(u(d))+36))
	dN = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, dM, dN&2147483647)
	a = m.M
z:
	dO = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < dO {
		goto A
	}
	dP = *I(p.Add(a, v(u(d))+20))
	dQ = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, dP, dQ&2147483647)
	a = m.M
A:
	dR = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < dR {
		goto B
	}
	dS = *I(p.Add(a, v(u(d))+8))
	dT = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, dS, dT&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(dI)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
	goto a
m:
	z = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	P = z + -12
	Q = c + 176
	R = c + 128
	T = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	V = c + 12
	W = c + 24
	X = c + 124
	aD = *I(p.Add(a, v(u(c))+308))
	aE = *I(p.Add(a, v(u(c))+304))
	r = aE
C:
	if r == aD {
		goto D
	}
	f = Fn45538(m, c+260, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	n = Fn15194(m, c+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto g
	}
	aH = Fn9639(m, c+120, 1548850, 19)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = *I(p.Add(a, v(u(c))+296))
	aK = Fn8119(m, aH, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = Fn9639(m, aK, 1548870, 22)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = *I(p.Add(a, v(u(c))+300))
	aP = Fn8119(m, aM, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = Fn9639(m, aP, 10485, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	Fn15195(m, c+100, X, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = i(*S(p.Add(a, v(u(c))+111)))
	aV = *I(p.Add(a, v(u(c))+100))
	Fn15195(m, c+88, X, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	aX = *I(p.Add(a, v(u(c))+92))
	Y = i(*S(p.Add(a, v(u(c))+99)))
	*I(p.Add(a, v(u(c))+12)) = 11577024
	*I(p.Add(a, v(u(c))+8)) = 27727
	*I(p.Add(a, v(u(c))+84)) = 11577112
	*I(p.Add(a, v(u(c))+80)) = 27728
	if aU < 0 {
		goto E
	}
	Z = c + 100
F:
	if Y < 0 {
		goto G
	}
	aa = Y
H:
	g = Fn28847(m, Z, aa, c, c+72)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto I
	}
	bj = *I(p.Add(a, v(u(c))+84))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	if ad == 0 {
		goto J
	}
	bk = *I(p.Add(a, v(u(c))+72))
	m.T0[ad].(func(*base.Module, i))(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto K
	}
J:
	bn = *I(p.Add(a, v(u(c))+12))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4)))
	if ae == 0 {
		goto L
	}
	bo = *I(p.Add(a, u(c)))
	m.T0[ae].(func(*base.Module, i))(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto M
	}
L:
	br = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < br {
		goto N
	}
	bs = *I(p.Add(a, v(u(c))+88))
	bt = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
N:
	bu = i(*S(p.Add(a, v(u(c))+111)))
	if -1 < bu {
		goto O
	}
	bv = *I(p.Add(a, v(u(c))+100))
	bw = *I(p.Add(a, v(u(c))+108))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
O:
	if g == 0 {
		goto P
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 4)))
	bz = m.T0[by].(func(*base.Module, i) i)(m, g)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		h = g
		goto c
	}
	if bz == 6 {
		goto Q
	}
P:
	af = 0
	Fn52178(m, 3982, af, af)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		h = g
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 784, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 788, 4)))
	if A == ag {
		goto R
	}
	ah = ag
S:
	C = ah + -72
	Fn45324(m, C)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		h = g
		goto c
	}
	if C != A {
		ah = C
		goto S
	}
R:
	bD = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18744776, 8))) = 0
	*I(p.Add(a, v(u(l0))+788)) = A
	if g == bD {
		goto T
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 4, 4)))
	m.T0[bF].(func(*base.Module, i))(m, g)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = z
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+bH)), 0, 4))) = U
	*I(p.Add(a, v(u(c))+124)) = 9686584
	*I(p.Add(a, v(u(c))+120)) = T
	bI = i(*S(p.Add(a, v(u(c))+167)))
	if -1 < bI {
		goto U
	}
	bJ = *I(p.Add(a, v(u(c))+156))
	bK = *I(p.Add(a, v(u(c))+164))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
U:
	*I(p.Add(a, v(u(c))+124)) = 9686480
	bL = Fn8423(m, R)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		h = g
		goto c
	}
	bN = Fn8075(m, Q)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		h = g
		goto c
	}
	bP = i(*S(p.Add(a, v(u(c))+295)))
	if -1 < bP {
		goto V
	}
	bQ = *I(p.Add(a, v(u(c))+284))
	bR = *I(p.Add(a, v(u(c))+292))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
V:
	bS = i(*S(p.Add(a, v(u(c))+283)))
	if -1 < bS {
		goto W
	}
	bT = *I(p.Add(a, v(u(c))+272))
	bU = *I(p.Add(a, v(u(c))+280))
	Fn9018(m, bT, bU&2147483647)
	a = m.M
W:
	bV = i(*S(p.Add(a, v(u(c))+271)))
	if -1 < bV {
		goto j
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bX = *I(p.Add(a, v(u(c))+268))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
	goto j
X:
	c6 = i(*B(p.Add(a, v(u(c))+64)))
	if c6 != 1 {
		goto h
	}
	c7 = i(*B(p.Add(a, v(u(c))+44)))
	if c7&1 != 0 {
		goto h
	}
	F = *I(p.Add(a, v(u(c))+40))
	if F == 0 {
		goto h
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 4, 4)))
	m.T0[c9].(func(*base.Module, i))(m, F)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
h:
	db = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < db {
		goto Y
	}
	dc = *I(p.Add(a, v(u(c))+24))
	dd = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, dc, dd&2147483647)
	a = m.M
Y:
	de = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < de {
		goto Z
	}
	df = *I(p.Add(a, v(u(c))+12))
	dg = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, df, dg&2147483647)
	a = m.M
Z:
	dh = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < dh {
		goto aa
	}
	di = *I(p.Add(a, u(c)))
	dj = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, di, dj&2147483647)
	a = m.M
aa:
	if k == 0 {
		goto ab
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 4, 4)))
	m.T0[dl].(func(*base.Module, i))(m, k)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
ab:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 4, 4)))
	m.T0[do].(func(*base.Module, i))(m, e)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn16182(m, c+72, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = z
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+dr)), 0, 4))) = U
	*I(p.Add(a, v(u(c))+124)) = 9686584
	*I(p.Add(a, v(u(c))+120)) = T
	ds = i(*S(p.Add(a, v(u(c))+167)))
	if -1 < ds {
		goto ac
	}
	dt = *I(p.Add(a, v(u(c))+156))
	du = *I(p.Add(a, v(u(c))+164))
	Fn9018(m, dt, du&2147483647)
	a = m.M
ac:
	*I(p.Add(a, v(u(c))+124)) = 9686480
	dv = Fn8423(m, R)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto d
	}
	dx = Fn8075(m, Q)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto d
	}
	dz = i(*S(p.Add(a, v(u(c))+295)))
	if -1 < dz {
		goto ad
	}
	dA = *I(p.Add(a, v(u(c))+284))
	dB = *I(p.Add(a, v(u(c))+292))
	Fn9018(m, dA, dB&2147483647)
	a = m.M
ad:
	dC = i(*S(p.Add(a, v(u(c))+283)))
	if -1 < dC {
		goto ae
	}
	dD = *I(p.Add(a, v(u(c))+272))
	dE = *I(p.Add(a, v(u(c))+280))
	Fn9018(m, dD, dE&2147483647)
	a = m.M
ae:
	dF = i(*S(p.Add(a, v(u(c))+271)))
	if -1 < dF {
		goto af
	}
	dG = *I(p.Add(a, u(f)))
	dH = *I(p.Add(a, v(u(c))+268))
	Fn9018(m, dG, dH&2147483647)
	a = m.M
af:
	r = r + 44
	goto C
g:
	cW = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < cX {
		goto ag
	}
	cY = *I(p.Add(a, v(u(f))+24))
	cZ = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, cY, cZ&2147483647)
	a = m.M
ag:
	c0 = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < c0 {
		goto ah
	}
	c1 = *I(p.Add(a, v(u(f))+12))
	c2 = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, c1, c2&2147483647)
	a = m.M
ah:
	c3 = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < c3 {
		goto ai
	}
	c4 = *I(p.Add(a, u(f)))
	c5 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, c4, c5&2147483647)
	a = m.M
ai:
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(ei)
		m.ExcPending = 1
	}
	goto d
b:
	cT = i(m.ExcTag)
	eh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cU = Fn15197(m, n)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto g
	}
	{
		m.ExcTag = u(cT)
		m.ExcVals[0] = v(eh)
		m.ExcPending = 1
	}
	goto g
D:
	bf = 0
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 788, 4)))
	bh = *I(p.Add(a, v(u(l0))+784))
	bi = base.I32_div_s(bg-bh, i(72))
	*J(p.Add(a, base.MemoryEA(m, 0, 18744776, 8))) = base.I64_extend_i32_u(bi)
	as = bf
	goto p
e:
	bb = i(m.ExcTag)
	d6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if -1 < bc {
		goto aj
	}
	bd = *I(p.Add(a, v(u(c))+100))
	be = *I(p.Add(a, v(u(c))+108))
	Fn9018(m, bd, be&2147483647)
	a = m.M
aj:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(d6)
		m.ExcPending = 1
	}
	goto b
I:
	aZ = i(m.ExcTag)
	d5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	if ab == 0 {
		goto ak
	}
	a1 = *I(p.Add(a, v(u(c))+72))
	m.T0[ab].(func(*base.Module, i))(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto al
	}
ak:
	a4 = *I(p.Add(a, v(u(c))+12))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	if ac == 0 {
		goto am
	}
	a5 = *I(p.Add(a, u(c)))
	m.T0[ac].(func(*base.Module, i))(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto an
	}
am:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	if -1 < a8 {
		goto ao
	}
	a9 = *I(p.Add(a, v(u(c))+88))
	ba = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(d5)
		m.ExcPending = 1
	}
	goto e
E:
	Z = aV
	goto F
G:
	aa = aX
	goto H
al:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	goto X
c:
	cP = i(m.ExcTag)
	eg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if h == 0 {
		goto aq
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 4, 4)))
	m.T0[cR].(func(*base.Module, i))(m, h)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
aq:
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(eg)
		m.ExcPending = 1
	}
	goto b
Q:
	*I(p.Add(a, v(u(c))+72)) = g
	e = Fn52206(m, 24, 16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto ar
	}
	if e == 0 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10836904
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = D
	*I(p.Add(a, v(u(e))+12)) = D
	b0 = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(e))+16)) = b0
	*I(p.Add(a, v(u(e))+8)) = e + 12
as:
	ai = 0
	*I(p.Add(a, u(c))) = ai
	Fn16182(m, c, ai)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		h = e
		goto c
	}
	b2 = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+72)) = 0
	b3 = Fn28862(m, e, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto i
	}
	k = Fn28861(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto i
	}
	l = base.B2i32(k == 0)
	b6 = i(*S(p.Add(a, v(u(c))+271)))
	if b6 < 0 {
		goto at
	}
	aj = 8
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f+aj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aj)), 0, 4))) = b7
	d7 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(c))) = d7
au:
	cb = i(*S(p.Add(a, v(u(c))+283)))
	if cb < 0 {
		goto av
	}
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = d8
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = cc
aw:
	cg = i(*S(p.Add(a, v(u(c))+295)))
	if cg < 0 {
		goto ax
	}
	d9 = *J(p.Add(a, base.MemoryEA(m, v(u(c+284)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = d9
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(c+292)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = ch
ay:
	*B(p.Add(a, v(u(c))+44)) = b(l)
	cl = 1
	*B(p.Add(a, v(u(c))+64)) = b(cl)
	if k != 0 {
		goto az
	}
	am = 0
aA:
	*I(p.Add(a, v(u(c))+40)) = am
	Fn45367(m, l0+784, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto aB
	}
	goto ap
ar:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		h = g
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cK = i(m.ExcTag)
	ef = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 4, 4)))
	m.T0[cM].(func(*base.Module, i))(m, e)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	E = 0
	Fn16182(m, c+72, E)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		h = E
		goto c
	}
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(ef)
		m.ExcPending = 1
	}
	h = E
	goto c
f:
	cG = i(m.ExcTag)
	ee = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if s != 0 {
		goto aC
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 4, 4)))
	m.T0[cI].(func(*base.Module, i))(m, k)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
aC:
	{
		m.ExcTag = u(cG)
		m.ExcVals[0] = v(ee)
		m.ExcPending = 1
	}
	goto i
at:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b9 = *I(p.Add(a, v(u(c))+264))
	Fn7948(m, c, b8, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		s = l
		goto f
	}
	goto au
k:
	cy = i(m.ExcTag)
	ec = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cz = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < cz {
		goto aD
	}
	cA = *I(p.Add(a, u(c)))
	cB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
aD:
	{
		m.ExcTag = u(cy)
		m.ExcVals[0] = v(ec)
		m.ExcPending = 1
	}
	s = al
	goto f
av:
	cd = *I(p.Add(a, v(u(c))+272))
	ce = *I(p.Add(a, v(u(c))+276))
	Fn7948(m, V, cd, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		al = l
		goto k
	}
	goto aw
aE:
	am = co
	goto aA
l:
	cu = i(m.ExcTag)
	eb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < cv {
		goto aF
	}
	cw = *I(p.Add(a, v(u(c))+12))
	cx = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, cw, cx&2147483647)
	a = m.M
aF:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(eb)
		m.ExcPending = 1
	}
	al = ak
	goto k
ax:
	ci = *I(p.Add(a, v(u(c))+284))
	cj = *I(p.Add(a, v(u(c))+288))
	Fn7948(m, W, ci, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		ak = l
		goto l
	}
	goto ay
az:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 24, 4)))
	co = m.T0[cn].(func(*base.Module, i) i)(m, k)
	a = m.M
	cp = m.ExcPending
	if cp == 0 {
		goto aE
	}
	cq = i(m.ExcTag)
	ea = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < cr {
		goto aG
	}
	cs = *I(p.Add(a, v(u(c))+24))
	ct = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
aG:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(ea)
		m.ExcPending = 1
	}
	ak = 0
	goto l
aB:
	cD = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cE = Fn45312(m, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		s = l
		goto f
	}
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	s = l
	goto f
	goto a
}
func Fn64895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, c, bh, r, e, at, ae, au, av, aw, s, bi, G, ax, ay, bj i
	var az, bk, bl, aA, af, aB, aC, aD, aE, bm, aF, aG, bn, aH, bo, bp i
	var P, bq, br, bs, t, bt, Q, aI, bu, bv, bw, bx, by, w, bz, R i
	var aJ, bA, bB, bC, bD, bE, x, bF, U, aK, bG, bH, bI, bJ, bK, y i
	var bL, V, aL, bM, bN, bO, bP, bQ, z, bR, ag, aM, bS, bT, bU, bV i
	var A, bW, ah, aN, bX, bY, bZ, aO, b0, b1, aP, C, b2, b3, aQ, b4 i
	var b5, b6, aR, b7, aS, h, b8, W, ai, b9, ca, cb, cc, cd, aT, aj i
	var H, ce, X, aU, cf, aV, cg, ch, ak, ci, cj, ck, k, cl, Y, al i
	var cm, cn, co, cp, cq, aW, am, K, cr, Z, aX, cs, aY, E, aZ, q i
	var ct, cu, cv, cw, cx, cy, a0, a1, cz, cA, l, cB, aa, an, cC, cD i
	var cE, cF, cG, a2, ao, L, cH, ab, a3, cI, a4, n, cJ, ap, a5, a6 i
	var cK, cL, cM, cN, a7, aq, N, cO, ac, a8, cP, a9, o, cQ, ar, ba i
	var cR, cS, cT, cU, cV, bb, as, O, cW, ad, bc, cX, bd, g i
	var be, cY, cZ, c0, c1, bf j
	var c2 f
	var c3 d
	_, _, _, _, _, _, _ = bv, bB, bH, bN, bS, bX, b0
	bg = m.G0
	c = bg - 64
	m.G0 = c
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 1736, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	switch at {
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
	case 6, 9, 13, 14:
		g = 0
		goto b
	case 7, 12:
		goto o
	case 8:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 15:
		goto f
	default:
	}
	ae = at + -245
	if 9 < u(ae) {
		g = 0
		goto b
	}
	au = i(1) << (uint(ae) % 32)
	if au&240 != 0 {
		goto s
	}
	if au&769 != 0 {
		goto f
	}
	if ae != 1 {
		g = 0
		goto b
	}
i:
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if aw == av {
		g = av
		goto b
	}
	s = Fn9014(m, 24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 1))) = b(G)
	*I(p.Add(a, v(u(s))+16)) = G
	*I(p.Add(a, v(u(s))+12)) = 15060140
	*I(p.Add(a, v(u(s))+8)) = G
	be = 1
	*J(p.Add(a, u(s))) = be
	ax = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = ax + aw
	*I(p.Add(a, v(u(c))+24)) = G
	*I(p.Add(a, v(u(c))+20)) = c + 24
	*I(p.Add(a, v(u(c))+12)) = 9
	*B(p.Add(a, v(u(c))+16)) = b(G)
	*J(p.Add(a, v(u(c))+4)) = be
	ay = c + 4
	bj = Fn52023(m, ax, ay, c+60)
	a = m.M
	az = Fn28811(m, ay, 30, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = i(*B(p.Add(a, v(u(c))+16)))
	if az&2 == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+4)) = 65
	aA = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = 99
	af = 4
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+af)), 0, 4))) = 999999999
	aB = af + 4
	if aB != 32 {
		af = aB
		goto u
	}
	*I(p.Add(a, v(u(c))+8)) = 0
t:
	aC = 4
	aD = s + aC
	if az == aC {
		goto d
	}
	if bl&1 == 0 {
		goto d
	}
	aE = *I(p.Add(a, v(u(c))+20))
	bm = *I(p.Add(a, v(u(c))+4))
	aF = 8
	aG = 9
	bn = base.I32_div_s(bm+aF, aG)
	aH = 2
	bo = *I(p.Add(a, v(u(c))+8))
	bp = base.I32_div_s(bo+aF, aG)
	P = aE
v:
	if u(aE+bn<<(uint(aH)%32)+bp<<(uint(aH)%32)) <= u(P) {
		goto w
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if bq == 0 {
		P = P + 4
		goto v
	}
d:
	aO = 0
	b0 = Fn28812(m, 30, c+4, aO, aO, aD)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	g = aD
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	m.G0 = c + 64
	return 0
c:
	g = 0
	goto b
x:
	if cT == 0 {
		g = ba
		goto b
	}
	bb = *I(p.Add(a, u(o)))
	if bb == 0 {
		goto y
	}
	as = bb * 20
z:
	O = o + as
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if cW != 1 {
		goto A
	}
	ad = 0
	*B(p.Add(a, u(O))) = b(ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(O+-4)), 0, 4))) = ad
	bc = O + -16
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	Fn9058(m, cX)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(O+-12)), 0, 4))) = ad
	*I(p.Add(a, u(bc))) = ad
A:
	bd = as + -20
	if bd != 0 {
		as = bd
		goto z
	}
y:
	Fn9019(m, o)
	a = m.M
	goto c
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = Fn9014(m, 24)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = 1
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 1))) = b(ar)
	*I(p.Add(a, v(u(o))+16)) = ar
	*I(p.Add(a, v(u(o))+12)) = 15060140
	*I(p.Add(a, v(u(o))+8)) = ar
	ba = o + 4
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	cT = Fn28756(m, ba, cR, cS, r)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto x
s:
	n = Fn9014(m, 24)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = 1
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 1))) = b(ap)
	*I(p.Add(a, v(u(n))+16)) = ap
	a5 = 15060140
	*I(p.Add(a, v(u(n))+12)) = a5
	*I(p.Add(a, v(u(n))+8)) = ap
	a6 = n + 4
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	cM = Fn28756(m, a6, cK, cL, a5)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		g = a6
		goto b
	}
	a7 = *I(p.Add(a, u(n)))
	if a7 == 0 {
		goto C
	}
	aq = a7 * 20
D:
	N = n + aq
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if cO != 1 {
		goto E
	}
	ac = 0
	*B(p.Add(a, u(N))) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(N+-4)), 0, 4))) = ac
	a8 = N + -16
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	Fn9058(m, cP)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N+-12)), 0, 4))) = ac
	*I(p.Add(a, u(a8))) = ac
E:
	a9 = aq + -20
	if a9 != 0 {
		aq = a9
		goto D
	}
C:
	Fn9019(m, n)
	a = m.M
	goto c
o:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if 13 < u(E) {
		goto g
	}
	if i(1)<<(uint(E)%32)&10384 == 0 {
		goto g
	}
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(aZ)
	q = *I(p.Add(a, v(u(e))+12))
	ct = i(*T(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))))
	*I(p.Add(a, v(u(c))+4)) = ct
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	*I(p.Add(a, v(u(c))+8)) = cu
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))))
	*I(p.Add(a, v(u(c))+12)) = cv
	if 13 < u(E) {
		goto h
	}
	if i(1)<<(uint(E)%32)&10368 == 0 {
		goto h
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 1))))
	*I(p.Add(a, v(u(c))+16)) = cw
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 5, 1))))
	*I(p.Add(a, v(u(c))+20)) = cx
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))))
	a0 = c + 24
	a1 = cy
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = a1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 1
	switch E + -11 {
	case 0, 2:
		goto G
	default:
	}
	*I(p.Add(a, v(u(c))+28)) = 0
e:
	l = Fn9014(m, 24)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 1))) = b(aa)
	*I(p.Add(a, v(u(l))+16)) = aa
	*I(p.Add(a, v(u(l))+12)) = 15060140
	*I(p.Add(a, v(u(l))+8)) = aa
	*J(p.Add(a, u(l))) = 1
	an = l + 4
	cC = Fn28751(m, an, 36, aa)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto H
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	cF = Fn65686(m, c+4, cE, 6)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l))+8)) = cF
	g = an
	goto b
q:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if cg != 4 {
		goto I
	}
	bf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bf
	ch = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))) = b(ch)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bf
	ak = *I(p.Add(a, v(u(e))+12))
	ci = i(*T(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 2))))
	*I(p.Add(a, v(u(c))+4)) = ci
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 2, 1))))
	*I(p.Add(a, v(u(c))+8)) = cj
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 3, 1))))
	*I(p.Add(a, v(u(c))+12)) = ck
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 0
	k = Fn9014(m, 24)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(Y)
	*I(p.Add(a, v(u(k))+16)) = Y
	*I(p.Add(a, v(u(k))+12)) = 15060140
	*I(p.Add(a, v(u(k))+8)) = Y
	*J(p.Add(a, u(k))) = 1
	al = k + 4
	cm = Fn28751(m, al, 36, Y)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto K
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cp = Fn65686(m, c+4, co, 6)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(k))+8)) = cp
	g = al
	goto b
r:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	switch aP + -8 {
	case 0, 4:
		goto L
	default:
	}
	base.MemoryFill(m, c+4, i(0), i(40))
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 2
	h = Fn9014(m, 24)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(W)
	*I(p.Add(a, v(u(h))+16)) = W
	*I(p.Add(a, v(u(h))+12)) = 15060140
	*I(p.Add(a, v(u(h))+8)) = W
	*J(p.Add(a, u(h))) = 1
	ai = h + 4
	b9 = Fn28751(m, ai, 36, W)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto N
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cc = Fn65686(m, c+4, cb, 6)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*I(p.Add(a, v(u(h))+8)) = cc
	g = ai
	goto b
w:
	bZ = 0
	*B(p.Add(a, v(u(c))+16)) = b(bZ)
	goto d
n:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if bU != 8 {
		g = 0
		goto b
	}
	bV = *I(p.Add(a, v(u(e))+12))
	c3 = *D(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 8)))
	A = Fn9014(m, 24)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 1))) = b(ah)
	*I(p.Add(a, v(u(A))+16)) = ah
	*I(p.Add(a, v(u(A))+12)) = 15060140
	*I(p.Add(a, v(u(A))+8)) = ah
	*J(p.Add(a, u(A))) = 1
	aN = A + 4
	bX = Fn28754(m, aN, c3, 31, r)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	g = aN
	goto b
m:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if bP != 4 {
		g = 0
		goto b
	}
	bQ = *I(p.Add(a, v(u(e))+12))
	c2 = *F(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	z = Fn9014(m, 24)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 1))) = b(ag)
	*I(p.Add(a, v(u(z))+16)) = ag
	*I(p.Add(a, v(u(z))+12)) = 15060140
	*I(p.Add(a, v(u(z))+8)) = ag
	*J(p.Add(a, u(z))) = 1
	aM = z + 4
	bS = Fn28754(m, aM, base.F64_promote_f32(c2), 31, r)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	g = aM
	goto b
p:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if bJ != 8 {
		g = 0
		goto b
	}
	bK = *I(p.Add(a, v(u(e))+12))
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8)))
	y = Fn9014(m, 24)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 1
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 1))) = b(V)
	*I(p.Add(a, v(u(y))+16)) = V
	*I(p.Add(a, v(u(y))+12)) = 15060140
	*I(p.Add(a, v(u(y))+8)) = V
	aL = y + 4
	bM = i(*B(p.Add(a, v(u(e))+8)))
	bN = Fn28753(m, aL, c1, base.B2i32(bM != V), r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	g = aL
	goto b
l:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if bD != 4 {
		g = 0
		goto b
	}
	bE = *I(p.Add(a, v(u(e))+12))
	c0 = j(*I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4))))
	x = Fn9014(m, 24)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 1
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 1))) = b(U)
	*I(p.Add(a, v(u(x))+16)) = U
	*I(p.Add(a, v(u(x))+12)) = 15060140
	*I(p.Add(a, v(u(x))+8)) = U
	aK = x + 4
	bG = i(*B(p.Add(a, v(u(e))+8)))
	bH = Fn28753(m, aK, c0, base.B2i32(bG != U), r)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	g = aK
	goto b
k:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if bx != 2 {
		g = 0
		goto b
	}
	by = *I(p.Add(a, v(u(e))+12))
	cZ = j(*T(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 2))))
	w = Fn9014(m, 24)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 1
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 1))) = b(R)
	*I(p.Add(a, v(u(w))+16)) = R
	*I(p.Add(a, v(u(w))+12)) = 15060140
	*I(p.Add(a, v(u(w))+8)) = R
	aJ = w + 4
	bA = i(*B(p.Add(a, v(u(e))+8)))
	bB = Fn28753(m, aJ, cZ, base.B2i32(bA != R), r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = aJ
	goto b
j:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if br != 1 {
		g = 0
		goto b
	}
	bs = *I(p.Add(a, v(u(e))+12))
	cY = j(*S(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	t = Fn9014(m, 24)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = 1
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 1))) = b(Q)
	*I(p.Add(a, v(u(t))+16)) = Q
	*I(p.Add(a, v(u(t))+12)) = 15060140
	*I(p.Add(a, v(u(t))+8)) = Q
	aI = t + 4
	bu = i(*B(p.Add(a, v(u(e))+8)))
	bv = Fn28753(m, aI, cY, base.B2i32(bu != Q), r)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	g = aI
	goto b
L:
	C = *I(p.Add(a, v(u(e))+12))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 6, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = b2
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 7, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = b3
	aQ = 0
	b4 = i(*B(p.Add(a, u(C))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(base.B2i32(b4 != aQ))
	b5 = *I(p.Add(a, v(u(C))+1))
	b6 = i(*B(p.Add(a, v(u(C))+5)))
	aR = b5*24 + b6
	*I(p.Add(a, v(u(c))+16)) = aR
	if aP != 12 {
		aS = aQ
		goto O
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aS = b7
O:
	*I(p.Add(a, v(u(c))+28)) = aS
	if u(aR) < 839 {
		goto P
	}
	*I(p.Add(a, v(u(c))+24)) = 59
	*J(p.Add(a, v(u(c))+16)) = 253403071302
P:
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	goto M
N:
	aT = *I(p.Add(a, u(h)))
	if aT == 0 {
		goto Q
	}
	aj = aT * 20
R:
	H = h + aj
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ce != 1 {
		goto S
	}
	X = 0
	*B(p.Add(a, u(H))) = b(X)
	*I(p.Add(a, base.MemoryEA(m, v(u(H+-4)), 0, 4))) = X
	aU = H + -16
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	Fn9058(m, cf)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(H+-12)), 0, 4))) = X
	*I(p.Add(a, u(aU))) = X
S:
	aV = aj + -20
	if aV != 0 {
		aj = aV
		goto R
	}
Q:
	Fn9019(m, h)
	a = m.M
	goto c
I:
	base.MemoryFill(m, c+4, i(0), i(40))
	goto J
K:
	aW = *I(p.Add(a, u(k)))
	if aW == 0 {
		goto T
	}
	am = aW * 20
U:
	K = k + am
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if cr != 1 {
		goto V
	}
	Z = 0
	*B(p.Add(a, u(K))) = b(Z)
	*I(p.Add(a, base.MemoryEA(m, v(u(K+-4)), 0, 4))) = Z
	aX = K + -16
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	Fn9058(m, cs)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(K+-12)), 0, 4))) = Z
	*I(p.Add(a, u(aX))) = Z
V:
	aY = am + -20
	if aY != 0 {
		am = aY
		goto U
	}
T:
	Fn9019(m, k)
	a = m.M
	goto c
g:
	base.MemoryFill(m, c+4, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 1
	goto e
h:
	*J(p.Add(a, v(u(c))+20)) = 0
	a0 = c + 16
	a1 = aZ
	goto F
G:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 7, 4)))
	*I(p.Add(a, v(u(c))+28)) = cz
	if E != 13 {
		goto e
	}
	*I(p.Add(a, v(u(c))+36)) = 3
	cA = i(*T(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = cA * 60
	goto e
H:
	a2 = *I(p.Add(a, u(l)))
	if a2 == 0 {
		goto W
	}
	ao = a2 * 20
X:
	L = l + ao
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if cH != 1 {
		goto Y
	}
	ab = 0
	*B(p.Add(a, u(L))) = b(ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(L+-4)), 0, 4))) = ab
	a3 = L + -16
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	Fn9058(m, cI)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(L+-12)), 0, 4))) = ab
	*I(p.Add(a, u(a3))) = ab
Y:
	a4 = ao + -20
	if a4 != 0 {
		ao = a4
		goto X
	}
W:
	Fn9019(m, l)
	a = m.M
	goto c
B:
	return 0
}
