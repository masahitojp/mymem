package p113

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p112"
	"sync/atomic"
	p "unsafe"
)

func Fn1881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, b, ab, aQ, aR, aS, E, aT, c, o, F, x, aU, aV, aW, aX i
	var aY, ac, ad, aZ, a0, a1, G, a2, y, a3, a4, a5, H, a6, J, a7 i
	var a8, a9, ba, ae, bb, af, bc, bd, be, ag, bf, k, bg, bh, bi, K i
	var bj, bk, bl, bm, bn, ah, z, bo, ai, aj, A, bp, bq, L, br, ak i
	var bs, bt, bu, N, bv, bw, bx, O, by, bz, bA, bB, al, bC, bD, am i
	var bE, bF, bG, P, bH, bI, bJ, an, bK, bL, bM, bN, bO, bP, ao, bQ i
	var bR, bS, Q, bT, bU, bV, R, bW, S, bX, C, l, bY, bZ, T, B i
	var b0, f, b1, U, b2, b3, b4, b5, n, g, b6, h, b7, ap, aq, b8 i
	var ar, b9, as, D, at, ca, cb, cc, cd, ce, cf, V, cg, W, ch, X i
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, au, av, ct, aw, cu i
	var ax, Y, cv, cw, cx, ay, cy, cz, az, aA, aB, cA, aC, aD, aE, cB i
	var aF, aG, aH, aI, aJ, q, r, s, t, w, cC, cD, aK, cE, aL, aM i
	var aN, cF, cG, cH, cI, j, cJ, d, e, cK, cL, Z, cM, aO, cN, aa i
	aP = m.G0
	b = aP - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	if l1 != 0 {
		c = l1
		goto h
	}
	ab = Fn1870(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ab != 0 {
		c = ab
		goto h
	}
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 532309, 385, 119041)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 16, 524301, E, E)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aO = E
o:
	Fn1871(m, aO)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aa = 0
i:
	m.G0 = b + 16
	return aa
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 1
	o = 524304
	F = 396
	if l0 == 0 {
		d = o
		e = F
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if x == 0 {
		d = o
		e = F
		goto b
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn1109(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Fn1174(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	ad = Fn4136(m, ac)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, u(x))) = ad
	if ad != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 532309, 194, 453769)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 16, 524296, G, G)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	j = G
c:
	Fn1363(m, j)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	d = o
	e = F
b:
	Fn2571(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	Fn2573(m, 532309, e, 119041)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 16, d, Z, Z)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if l1 != 0 {
		aa = Z
		goto i
	}
	aO = c
	goto o
a:
	return 0
p:
	switch ac + -406 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	Fn2571(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn2573(m, 532309, 290, 453769)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 16, 131, R, R)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	j = R
	goto c
e:
	j = 0
	goto c
f:
	Fn1363(m, S)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	C = 402
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if l == 0 {
		d = o
		e = C
		goto b
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bY == 0 {
		d = o
		e = C
		goto b
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if bZ == 0 {
		d = o
		e = C
		goto b
	}
	T = 524291
	B = Fn1365(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	f = Fn1365(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	U = 0
	b2 = Fn2057(m, l0, U, B, f, U)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto s
	}
	aG = f
	aH = 524304
	aI = 318
	aJ = U
t:
	q = aG
	r = aH
	s = aI
	t = aJ
	w = 0
d:
	Fn2571(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn2573(m, 532309, s, 367688)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aK = 0
	Fn2574(m, 16, r, aK, aK)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aL = q
	aM = t
	aN = w
u:
	Fn3734(m, aM, 532309, 365)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn3734(m, aN, 532309, 366)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn1363(m, B)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn1363(m, aL)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	d = o
	e = C
	goto b
r:
	k = Fn1867(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(x))+4)) = k
	if k != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2573(m, 532309, 229, 453769)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 16, 524301, K, K)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	j = K
	goto c
q:
	y = Fn1365(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if y != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn2573(m, 532309, 200, 453769)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 16, 524291, H, H)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	j = H
	goto c
w:
	J = 0
	a7 = Fn2057(m, l0, y, J, J, J)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto x
	}
	Fn2571(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn2573(m, 532309, 205, 453769)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ae = 0
	Fn2574(m, 16, 524304, ae, ae)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	j = y
	goto c
x:
	af = Fn1025(m, y, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, v(u(x))+4)) = af
	if af != 0 {
		S = y
		goto f
	}
	Fn2571(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn2573(m, 532309, 211, 453769)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ag = 0
	Fn2574(m, 16, 524301, ag, ag)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = y
	goto c
v:
	bk = Fn2058(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bk
	bm = *I(p.Add(a, u(l0)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	if bn != 407 {
		A = 0
		goto g
	}
	ah = 0
	z = ah
y:
	if z == 24 {
		A = ah
		goto g
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0+44+z)), 0, 4)))
	if bo == 0 {
		goto z
	}
	z = z + 4
	goto y
A:
	ak = Fn4136(m, A)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = ak
	if ak != 0 {
		goto B
	}
	Fn2571(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn2573(m, 532309, 243, 453769)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 16, 524296, N, N)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	j = N
	goto c
C:
	if A != 0 {
		goto A
	}
	Fn2571(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn2573(m, 532309, 238, 453769)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 16, 524304, L, L)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	j = L
	goto c
g:
	goto C
z:
	if z == 8 {
		goto D
	}
	ai = 0
E:
	if z == 16 {
		goto F
	}
	aj = ai
G:
	A = aj
	goto g
D:
	ai = 682
	goto E
F:
	aj = 683
	goto G
B:
	switch A + -682 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	ao = Fn1167(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = ao
	if ao != 0 {
		S = 0
		goto f
	}
	Fn2571(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn2573(m, 532309, 283, 453769)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 16, 524301, Q, Q)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	j = Q
	goto c
k:
	S = 0
	goto f
I:
	bF = Fn2079(m, l0, b+12, b+8, b+4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto e
	}
	P = Fn1865(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = P
	if P != 0 {
		goto J
	}
	Fn2571(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn2573(m, 532309, 270, 453769)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	an = 0
	Fn2574(m, 16, 524301, an, an)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto e
H:
	bw = Fn2078(m, l0, b+12)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto e
	}
	O = Fn1150(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = O
	if O != 0 {
		goto K
	}
	al = 255
L:
	Fn2571(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn2573(m, 532309, al, 453769)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	am = 0
	Fn2574(m, 16, 524301, am, am)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto e
K:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	bA = Fn1023(m, O, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto k
	}
	al = 259
	goto L
J:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = bL
	bM = *I(p.Add(a, v(u(k))+8))
	bN = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bM)), 4, 4))) = bN
	bO = *I(p.Add(a, v(u(k))+8))
	bP = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4))) = bP
	goto k
j:
	aF = 0
	aG = aF
	aH = T
	aI = 312
	aJ = aF
	goto t
s:
	b4 = Fn2058(m, l0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	n = i(u(b4+7) >> 3)
	g = Fn3730(m, n, 532309, 328)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if g != 0 {
		goto M
	}
	ap = 0
N:
	aL = f
	aM = ap
	aN = 0
	goto u
O:
	aq = 333
	if 0 <= n {
		goto P
	}
	ar = -1
Q:
	if ar < 0 {
		q = f
		r = T
		s = aq
		t = g
		w = h
		goto d
	}
	if 0 <= n {
		goto R
	}
	as = -1
S:
	if as < 0 {
		q = f
		r = T
		s = aq
		t = g
		w = h
		goto d
	}
	D = 524301
	at = 340
	ca = *I(p.Add(a, u(l)))
	cb = Fn1864(m, ca, g, n)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		q = f
		r = D
		s = at
		t = g
		w = h
		goto d
	}
	cd = *I(p.Add(a, v(u(l))+4))
	ce = Fn1864(m, cd, h, n)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		q = f
		r = D
		s = at
		t = g
		w = h
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if cg == 0 {
		goto T
	}
	if V != 0 {
		X = V
		goto l
	}
	W = Fn1156(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l))+8)) = W
	if W != 0 {
		X = W
		goto l
	}
	q = f
	r = D
	s = 348
	t = g
	w = h
	goto d
M:
	h = Fn3730(m, n, 532309, 329)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if h != 0 {
		goto O
	}
	ap = g
	goto N
P:
	b8 = Fn1378(m, B, g, n, 0, 1)
	a = m.M
	ar = b8
	goto Q
R:
	b9 = Fn1378(m, f, h, n, 0, 1)
	a = m.M
	as = b9
	goto S
m:
	Fn3734(m, g, 532309, 365)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn3734(m, h, 532309, 366)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Fn1363(m, B)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn1363(m, f)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+4))
	if au != 0 {
		goto U
	}
	d = 113
	e = 408
	goto b
T:
	Fn1157(m, V)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l))+8)) = 0
	goto m
l:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	*I(p.Add(a, v(u(X))+12)) = 0 | ci&-16 | 8
	cj = *I(p.Add(a, v(u(l))+8))
	ck = *I(p.Add(a, v(u(l0))+32))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	cm = Fn1099(m, cj, ck, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto m
	}
	q = f
	r = D
	s = 354
	t = g
	w = h
	goto d
U:
	av = 524304
	ct = *I(p.Add(a, v(u(l0))+28))
	aw = Fn2093(m, l0, au, ct, b, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aw == 0 {
		d = av
		e = 416
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if ax != 0 {
		ay = ax
		goto n
	}
	Y = Fn1145(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = Y
	if Y != 0 {
		ay = Y
		goto n
	}
	cw = *I(p.Add(a, u(b)))
	Fn3734(m, cw, 532309, 420)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	d = 524301
	e = 421
	goto b
n:
	cy = *I(p.Add(a, u(b)))
	Fn1074(m, ay, cy, aw)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+8))
	if az == 0 {
		d = av
		e = 429
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aB = Fn1025(m, az, aA)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = aB
	if aB == 0 {
		*I(p.Add(a, v(u(c))+16)) = aA
		d = 524301
		e = 435
		goto b
	}
	aC = *I(p.Add(a, v(u(l0))+12))
	if aC == 0 {
		goto V
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	aE = Fn1025(m, aC, aD)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = aE
	if aE == 0 {
		*I(p.Add(a, v(u(c))+20)) = aD
		d = 524301
		e = 445
		goto b
	}
V:
	aa = c
	goto i
}
func Fn2721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, N, ax, ay, O, az, aA, P, V, aB, s, W, aC, t, w i
	var e, X, Y, f, Z, g, aa, ab, x, ac, y, ad, h, ae, k, aD i
	var aE, af, aF, z, aG, aH, aI, ag, aJ, aK, A, aL, aM, aN, aO, B i
	var Q, aP, R, aQ, aR, aS, aT, aU, aV, ah, ai, l, aW, aX, aj, C i
	var ak, aY, D, aZ, a0, al, a1, E, F, S, a2, a3, a4, a5, a6, a7 i
	var a8, a9, am, an, n, ba, bb, o, bc, bd, ao, G, H, be, K, bf i
	var bg, bh, ap, bi, L, bj, bk, bl, bm, bn, bo, bp, aq, ar, q, bq i
	var br, bs, bt, r, bu, bv, bw, bx, as, by, bz, T, bA, bB, bC, d i
	var bD, bE, U, bF, c i
	var bG, bH, bI, bJ, at, bK, bL, bM, bN, bO, bP, bQ, bR, au, bS, bT j
	var bU, bV, bW, bX, bY, bZ, av, b0, b1 j
	aw = m.G0
	b = aw - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l2
	base.MemoryFill(m, b+32, i(0), i(80))
	if l0 == 0 {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if N != 0 {
		goto k
	}
j:
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 530709, 1444, 305032)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 6, 131, O, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = O
b:
	m.G0 = b + 128
	return c
k:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 68, 4)))
	if aA == 0 {
		goto l
	}
	P = 1
	switch l1 {
	case 0:
		c = P
		goto b
	case 1:
		goto m
	default:
	case 4:
		goto n
	case 5:
		aa = P
		goto g
	case 6:
		goto o
	case 9:
		goto p
	case 16:
		goto q
	case 17:
		ad = P
		goto h
	case 18:
		goto r
	case 19:
		goto s
	case 20:
		goto t
	case 22:
		goto u
	case 23:
		goto v
	case 24:
		goto w
	case 25:
		goto x
	case 26:
		goto y
	case 28:
		goto z
	case 39:
		goto A
	}
B:
	Fn2571(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn2573(m, 530709, 1638, 305032)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 6, 133, U, U)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		c = U
		goto b
	}
a:
	return 0
e:
	c = 0
	goto b
d:
	if d != -1 {
		c = d
		goto b
	}
	goto B
l:
	as = *I(p.Add(a, v(u(N))+48))
	if as != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn2573(m, 530709, 1630, 305032)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 6, 132, T, T)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = T
	goto b
f:
	bu = *I(p.Add(a, u(l0)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	bw = Fn2909(m, bu, bv, b+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	d = bw
	goto d
o:
	r = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = -1
	*I(p.Add(a, v(u(r))+12)) = l2
	*I(p.Add(a, v(u(r))+8)) = l3
	*I(p.Add(a, v(u(r))+4)) = 5
	*I(p.Add(a, u(r))) = 26906
	goto f
c:
	bq = *I(p.Add(a, u(l0)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	bs = Fn2910(m, bq, br, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	d = bs
	goto d
v:
	if 0 <= l2 {
		goto D
	}
	c = -1
	goto b
y:
	n = b + 32
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = -1
	*I(p.Add(a, v(u(n))+12)) = bb
	*I(p.Add(a, v(u(n))+8)) = ba
	*I(p.Add(a, v(u(n))+4)) = 5
	*I(p.Add(a, u(n))) = 499404
	o = b + 12
	bc = *I(p.Add(a, v(u(l3))+4))
	bd = *I(p.Add(a, v(u(l3))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = -1
	*I(p.Add(a, v(u(o))+12)) = bd
	*I(p.Add(a, v(u(o))+8)) = bc
	*I(p.Add(a, v(u(o))+4)) = 5
	*I(p.Add(a, u(o))) = 289659
	ao = 12
	G = b + ao
	H = b + 28
	be = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = be
	K = b + 20
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = bU
	bV = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = bV
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(G))+8)) = l3 + ao
	*I(p.Add(a, v(u(G))+4)) = 2
	*I(p.Add(a, u(G))) = 369275
	bf = *I(p.Add(a, u(H)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = bf
	bW = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = bW
	bX = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+72)) = bX
	bg = *I(p.Add(a, u(l0)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	ap = Fn2910(m, bg, bh, b+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ap < 1 {
		c = ap
		goto b
	}
	L = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(L))+8)) = b + 124
	*I(p.Add(a, v(u(L))+4)) = 2
	*I(p.Add(a, u(L))) = 294396
	bj = *I(p.Add(a, u(H)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = bj
	bY = *J(p.Add(a, u(K)))
	*J(p.Add(a, v(u(b))+40)) = bY
	bZ = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+32)) = bZ
	av = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = av
	bk = *I(p.Add(a, u(H)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = bk
	b0 = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = b0
	b1 = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = b1
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, v(u(l0))+148))
	bn = Fn2909(m, bl, bm, b+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(b))+124))
	aq = 0
	if aq < bn {
		goto E
	}
	ar = aq
F:
	c = ar
	goto b
x:
	if l2 < 16 {
		goto e
	}
	l = b + 32
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = -1
	*I(p.Add(a, v(u(l))+12)) = aX
	*I(p.Add(a, v(u(l))+8)) = aW
	*I(p.Add(a, v(u(l))+4)) = 5
	*I(p.Add(a, u(l))) = 492705
	aj = 12
	C = b + aj
	ak = l3 + aj
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(C))+8)) = ak
	*I(p.Add(a, v(u(C))+4)) = 2
	*I(p.Add(a, u(C))) = 369275
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = aY
	D = b + 20
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = bM
	bN = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = bN
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	al = Fn2910(m, aZ, a0, b+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if al < 1 {
		c = al
		goto b
	}
	E = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(E))+8)) = b + 124
	*I(p.Add(a, v(u(E))+4)) = 2
	*I(p.Add(a, u(E))) = 294318
	F = b + 12
	S = b + 28
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = a2
	bO = *J(p.Add(a, u(D)))
	*J(p.Add(a, v(u(b))+40)) = bO
	bP = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+32)) = bP
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(F))+8)) = ak
	*I(p.Add(a, v(u(F))+4)) = 2
	*I(p.Add(a, u(F))) = 369275
	a3 = *I(p.Add(a, u(S)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = a3
	bQ = *J(p.Add(a, u(D)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = bQ
	bR = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = bR
	au = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = au
	a4 = *I(p.Add(a, u(S)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = a4
	bS = *J(p.Add(a, u(D)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = bS
	bT = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+72)) = bT
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, v(u(l0))+148))
	a7 = Fn2909(m, a5, a6, b+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(b))+124))
	am = 0
	if am < a7 {
		goto G
	}
	an = am
H:
	c = an
	goto b
z:
	A = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(A))+8)) = b + 124
	*I(p.Add(a, v(u(A))+4)) = 2
	*I(p.Add(a, u(A))) = 356103
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	aN = Fn2910(m, aL, aM, b+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 1 {
		goto e
	}
	B = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(B))+8)) = b + 124
	*I(p.Add(a, v(u(B))+4)) = 2
	*I(p.Add(a, u(B))) = 10725
	Q = b + 28
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = aP
	R = b + 20
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = bI
	bJ = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+32)) = bJ
	at = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = at
	*I(p.Add(a, u(Q))) = 0
	*J(p.Add(a, u(R))) = at
	aQ = *I(p.Add(a, u(Q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = aQ
	bK = *J(p.Add(a, u(R)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = bK
	bL = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = bL
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, v(u(l0))+148))
	aT = Fn2909(m, aR, aS, b+32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(b))+124))
	ah = 0
	if ah < aT {
		goto I
	}
	ai = ah
J:
	c = ai
	goto b
u:
	k = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = -1
	*I(p.Add(a, v(u(k))+12)) = l2
	*I(p.Add(a, v(u(k))+8)) = l3
	*I(p.Add(a, v(u(k))+4)) = 5
	*I(p.Add(a, u(k))) = 492698
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	af = Fn2910(m, aD, aE, b+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if af < 1 {
		d = af
		goto d
	}
	z = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(z))+8)) = b + 124
	*I(p.Add(a, v(u(z))+4)) = 2
	*I(p.Add(a, u(z))) = 487914
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = aG
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = bG
	bH = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+32)) = bH
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, v(u(l0))+148))
	ag = Fn2909(m, aH, aI, b+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if ag < 1 {
		d = ag
		goto d
	}
	aK = *I(p.Add(a, v(u(b))+124))
	c = aK
	goto b
i:
	if ae != 0 {
		goto c
	}
	goto f
h:
	h = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = -1
	*I(p.Add(a, v(u(h))+12)) = l2
	*I(p.Add(a, v(u(h))+8)) = l3
	*I(p.Add(a, v(u(h))+4)) = 5
	*I(p.Add(a, u(h))) = 356095
	ae = ad
	goto i
q:
	ad = 0
	goto h
A:
	ac = 0
	if l2 < ac {
		c = ac
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = l2
	y = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(y))+8)) = b + 12
	*I(p.Add(a, v(u(y))+4)) = 2
	*I(p.Add(a, u(y))) = 484680
	goto c
g:
	ab = 0
	if l2 < ab {
		c = ab
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = l2
	x = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(x))+8)) = b + 12
	*I(p.Add(a, v(u(x))+4)) = 2
	*I(p.Add(a, u(x))) = 163855
	ae = aa
	goto i
n:
	aa = 0
	goto g
w:
	Z = 0
	if l2 < Z {
		c = Z
		goto b
	}
	g = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = -1
	*I(p.Add(a, v(u(g))+12)) = l2
	*I(p.Add(a, v(u(g))+8)) = l3
	*I(p.Add(a, v(u(g))+4)) = 5
	*I(p.Add(a, u(g))) = 42610
	goto c
s:
	if -1 < l2 {
		Y = l2
		goto K
	}
	X = 0
	*I(p.Add(a, v(u(b))+124)) = X
	Y = X
K:
	f = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = -1
	*I(p.Add(a, v(u(f))+12)) = Y
	*I(p.Add(a, v(u(f))+8)) = l3
	*I(p.Add(a, v(u(f))+4)) = 5
	*I(p.Add(a, u(f))) = 295834
	goto f
r:
	e = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
	*I(p.Add(a, v(u(e))+12)) = l2
	*I(p.Add(a, v(u(e))+8)) = l3
	*I(p.Add(a, v(u(e))+4)) = 5
	*I(p.Add(a, u(e))) = 460606
	goto c
t:
	if u(l2+-9) < 4294967289 {
		goto e
	}
	*I(p.Add(a, v(u(b))+124)) = 15 - l2
	w = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(w))+8)) = b + 124
	*I(p.Add(a, v(u(w))+4)) = 2
	*I(p.Add(a, u(w))) = 294005
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = -1
	goto c
p:
	W = 0
	if l2 < W {
		c = W
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if aC == l2 {
		c = 1
		goto b
	}
	t = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(t))+8)) = b + 124
	*I(p.Add(a, v(u(t))+4)) = 2
	*I(p.Add(a, u(t))) = 294005
	*I(p.Add(a, v(u(l0))+92)) = -1
	goto c
m:
	V = 0
	if l2 < V {
		c = V
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if aB == l2 {
		c = 1
		goto b
	}
	s = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(s))+8)) = b + 124
	*I(p.Add(a, v(u(s))+4)) = 2
	*I(p.Add(a, u(s))) = 293991
	*I(p.Add(a, v(u(l0))+88)) = -1
	goto c
I:
	ai = aV
	goto J
G:
	an = a9
	goto H
E:
	ar = bp
	goto F
D:
	q = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = -1
	*I(p.Add(a, v(u(q))+12)) = l2
	*I(p.Add(a, v(u(q))+8)) = l3
	*I(p.Add(a, v(u(q))+4)) = 5
	*I(p.Add(a, u(q))) = 27001
	goto c
C:
	bB = m.T0[as].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = bB
	goto d
}
func Fn4670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, P, a8, b, a9, Q, ba, g, bb, e, bc, aG, bd, aH, be, Y i
	var r, bf, aI, d, bg, Z, bh, bi, bj, bk, bl, aa, bm, bn, bo, bp i
	var bq, z, ab, ac, br, bs, bt, G, ad, bu, bv, bw, bx, by, bz, bA i
	var aJ, bB, bC, H, ae, K, bD, aK, aL, aM, R, A, af, ag, aN, bE i
	var ah, bF, bG, bH, aO, aP, bI, bJ, bK, ai, L, aj, N, bL, aQ, aR i
	var aS, S, C, ak, al, aT, bM, am, bN, bO, bP, aU, aV, bQ, bR, bS i
	var an, T, bT, bU, bV, bW, bX, h, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, f, cy, cz, cA i
	var aW, cB, cC, cD, cE, o, cF, cG, ao, cH, cI, cJ, cK, cL, cM, cN i
	var cO, cP, cQ, cR, k, cS, cT, cU, cV, s, cW, ap, cX, cY, cZ, c0 i
	var c1, c2, c3, c4, c5, l, c6, n, c7, D, aq, ar, c8, as, at, c9 i
	var da, db, t, dc, dd, au, de, df, dg, dh, di, dj, dk, dl, dm, dn i
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, w, dA, dB, dC i
	var E, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, q, dQ i
	var F, av, aw, ax, dR, dS, dT, x, dU, dV, dW, dX, dY, dZ, d0, d1 i
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, aX, aY, ef i
	var eg, eh, ei, ej, U, ek, V, ay, el, az, aZ, em, en, eo, ep, eq i
	var er, es, et, eu, ev, O, ew, ex, ey, ez, eA, eB, eC, eD, y, eE i
	var aA, eF, eG, eH, eI, eJ, eK, eL, eM, eN, W, eO, X, aB, eP, aC i
	var a0, eQ, eR, eS, eT, eU, eV, c, a1, eW, a2, eX, aD, a3, a4, a5 i
	var aE, aF, eY, eZ, a6 i
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff j
	var fg, fh, fi, fj, fk, fl j
	_, _ = bE, bM
	a7 = m.G0
	P = a7 - 16
	m.G0 = P
	Fn1421(m, l3)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	b = Fn1423(m, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = Fn1423(m, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	g = Fn1423(m, l3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = Fn1423(m, l3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	aG = 1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if bd != aG {
		r = 0
		goto s
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	if aH != 0 {
		goto t
	}
	Y = -1
u:
	if u(Y+-4) < 4294967293 {
		goto c
	}
	r = Y
s:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if bf&4 == 0 {
		T = aG
		goto e
	}
	aI = 0
	d = Fn1365(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if d == 0 {
		c = aI
		goto b
	}
	Z = *I(p.Add(a, v(u(l2))+32))
	e0 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e0
	e1 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = e1
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = 4 | bh&1 | bi&-4 | 2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	bk = Fn1466(m, l2+100, bj, d, l3)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto n
	}
	aa = *I(p.Add(a, v(u(l2))+36))
	e2 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, u(d))) = e2
	e3 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = e3
	bm = *I(p.Add(a, v(u(d))+16))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = 4 | bm&1 | bn&-4 | 2
	bo = *I(p.Add(a, v(u(l2))+116))
	bp = Fn1466(m, l2+104, bo, d, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto n
	}
	z = 0
v:
	if r == z {
		goto w
	}
	ab = *I(p.Add(a, v(u(l2))+76))
	ac = 0
	if ab == ac {
		G = ac
		goto g
	}
	if z < 0 {
		G = ac
		goto g
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if br <= z {
		G = 0
		goto g
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+z<<2)), 0, 4)))
	G = bt
g:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	e4 = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, u(d))) = e4
	e5 = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = e5
	bu = *I(p.Add(a, v(u(d))+16))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = 4 | bu&1 | bv&-4 | 2
	bw = *I(p.Add(a, v(u(l2))+116))
	bx = Fn1466(m, G+16, bw, d, l3)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		z = z + 1
		goto v
	}
	Fn1363(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
c:
	c = 0
b:
	if l3 == 0 {
		goto o
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if a1 == 0 {
		goto x
	}
	*I(p.Add(a, v(u(l3))+36)) = a1 + -1
y:
	m.G0 = P + 16
	return c
a:
	return 0
t:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	Y = be
	goto u
h:
	Fn1363(m, n)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Fn1363(m, l)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto c
d:
	Fn1363(m, q)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto c
p:
	Fn1363(m, n)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	Fn1363(m, l)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	c = k
	goto b
n:
	Fn1363(m, d)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	c = aI
	goto b
e:
	bT = i(*B(p.Add(a, v(u(l2))+92)))
	if bT&2 == 0 {
		goto z
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	bV = *I(p.Add(a, v(u(l2))+20))
	bW = Fn1466(m, l2+96, bU, bV, l3)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto c
	}
z:
	if T != 0 {
		goto A
	}
	h = 0
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	bZ = Fn1459(m, g, l1, bY, l3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		c = h
		goto b
	}
	b1 = *I(p.Add(a, v(u(l2))+104))
	b2 = Fn1460(m, g, g, b1, l3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		c = h
		goto b
	}
	b4 = *I(p.Add(a, v(u(l2))+100))
	b5 = Fn1459(m, b, l1, b4, l3)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		c = h
		goto b
	}
	b7 = *I(p.Add(a, v(u(l2))+100))
	b8 = Fn1460(m, b, b, b7, l3)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		c = h
		goto b
	}
	ca = *I(p.Add(a, v(u(l2))+44))
	cb = *I(p.Add(a, v(u(l2))+36))
	cc = *I(p.Add(a, v(u(l2))+104))
	cd = *I(p.Add(a, v(u(l2))+40))
	ce = *I(p.Add(a, v(u(l2))+32))
	cf = *I(p.Add(a, v(u(l2))+100))
	cg = Fn1674(m, g, g, ca, cb, cc, b, b, cd, ce, cf, l3)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		c = h
		goto b
	}
	ci = *I(p.Add(a, v(u(l2))+32))
	cj = Fn1445(m, b, b, g, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		c = h
		goto b
	}
	cl = *I(p.Add(a, v(u(l2))+100))
	cm = Fn1460(m, b, b, cl, l3)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		c = h
		goto b
	}
	co = *I(p.Add(a, v(u(l2))+48))
	cp = *I(p.Add(a, v(u(l2))+100))
	cq = Fn1456(m, b, b, co, cp, l3)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		c = h
		goto b
	}
	cs = *I(p.Add(a, v(u(l2))+36))
	ct = Fn1472(m, l0, b, cs, l3)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		c = h
		goto b
	}
	cv = *I(p.Add(a, v(u(l2))+20))
	cw = Fn1442(m, l0, l0, g, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw != 0 {
		goto i
	}
	c = h
	goto b
w:
	Fn1363(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aJ = 1
	if r != 0 {
		T = aJ
		goto e
	}
	bB = *I(p.Add(a, v(u(l2))+12))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 24, 4)))
	if bC != 1348 {
		T = aJ
		goto e
	}
	H = *I(p.Add(a, v(u(l2))+36))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = ae + -1
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 1))))
	if bD&4 == 0 {
		goto B
	}
	aK = *I(p.Add(a, v(u(H))+8))
	aL = 0
	if aL < aK {
		goto C
	}
	aM = aL
D:
	R = 0
	A = R
	af = R
	ag = R
	aN = R
E:
	if aM == A {
		goto F
	}
	bE = base.B2i32(K == A)
	if K == A {
		goto G
	}
	ah = aN
H:
	bF = *I(p.Add(a, u(H)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+af)), 0, 4)))
	bH = Fn1357(m, bG)
	a = m.M
	if K == A {
		goto I
	}
	aO = 0
J:
	A = A + 1
	af = af + 4
	ag = (ah^-1)&32 + ag + aO
	aN = ah
	goto E
j:
	L = *I(p.Add(a, v(u(l2))+32))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = aj + -1
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 1))))
	if bL&4 == 0 {
		goto K
	}
	aQ = *I(p.Add(a, v(u(L))+8))
	aR = 0
	if aR < aQ {
		goto L
	}
	aS = aR
M:
	S = 0
	C = S
	ak = S
	al = S
	aT = S
N:
	if aS == C {
		goto O
	}
	bM = base.B2i32(N == C)
	if N == C {
		goto P
	}
	am = aT
Q:
	bN = *I(p.Add(a, u(L)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN+ak)), 0, 4)))
	bP = Fn1357(m, bO)
	a = m.M
	if N == C {
		goto R
	}
	aU = 0
S:
	C = C + 1
	ak = ak + 4
	al = (am^-1)&32 + al + aU
	aT = am
	goto N
B:
	if ae != 0 {
		goto T
	}
	ai = 0
	goto j
C:
	aM = aK
	goto D
F:
	if ae != 0 {
		goto U
	}
	aP = 0
V:
	ai = aP
	goto j
G:
	ah = -1
	goto H
I:
	aO = bH
	goto J
U:
	aP = ag
	goto V
T:
	bI = *I(p.Add(a, u(H)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI+K<<2)), 0, 4)))
	bK = Fn1357(m, bJ)
	a = m.M
	ai = bK + K<<5
	goto j
k:
	T = base.B2i32(ai != an)
	goto e
K:
	if aj != 0 {
		goto W
	}
	an = 0
	goto k
L:
	aS = aQ
	goto M
O:
	if aj != 0 {
		goto X
	}
	aV = 0
Y:
	an = aV
	goto k
P:
	am = -1
	goto Q
R:
	aU = bP
	goto S
X:
	aV = al
	goto Y
W:
	bQ = *I(p.Add(a, u(L)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+N<<2)), 0, 4)))
	bS = Fn1357(m, bR)
	a = m.M
	an = bS + N<<5
	goto k
i:
	aX = *I(p.Add(a, v(u(l2))+24))
	if aX == 0 {
		goto f
	}
	aY = *I(p.Add(a, v(u(l2))+20))
	if aY == 0 {
		goto f
	}
	ef = *I(p.Add(a, v(u(l2))+12))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 24, 4)))
	if eg != 1348 {
		goto Z
	}
	eh = *I(p.Add(a, v(u(l2))+96))
	ei = Fn1667(m, e, l0, aX, aY, l3, eh)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		goto c
	}
aa:
	et = Fn1439(m, e, e, l1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == 0 {
		goto c
	}
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ev == 0 {
		goto f
	}
	O = 0
	ew = *I(p.Add(a, v(u(l2))+20))
	ex = Fn1434(m, O, e, e, ew, l3)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		c = O
		goto b
	}
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if base.B2i32(ez != 0) == 0 {
		goto ab
	}
	eA = *I(p.Add(a, v(u(l2))+20))
	eB = Fn1436(m, e, e, eA)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		c = O
		goto b
	}
ab:
	eD = *I(p.Add(a, v(u(e))+4))
	if eD == 0 {
		goto f
	}
	y = Fn1365(m)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if y == 0 {
		c = O
		goto b
	}
	aA = *I(p.Add(a, v(u(l2))+28))
	fk = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = fk
	fl = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = fl
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	*I(p.Add(a, v(u(y))+16)) = 4 | eF&1 | eG&-4 | 2
	eH = *I(p.Add(a, v(u(l2))+20))
	eI = *I(p.Add(a, v(u(l2))+96))
	eJ = *I(p.Add(a, v(u(l2))+12))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 24, 4)))
	eL = m.T0[eK].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, y, eH, l3, eI)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn1363(m, y)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eL == 0 {
		c = O
		goto b
	}
f:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if W < 1 {
		a0 = W
		goto ac
	}
	eO = *I(p.Add(a, u(l0)))
	X = W
	aB = W<<2 + eO + -4
ad:
	if 1 <= X {
		goto ae
	}
	aC = 0
af:
	*I(p.Add(a, v(u(l0))+4)) = aC
	a0 = aC
ac:
	if a0 != 0 {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
ag:
	c = 1
	goto b
A:
	f = Fn1365(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	e6 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = e6
	e7 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = e7
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = 4 | cz&1 | cA&-4 | 2
	aW = 0
	cB = *I(p.Add(a, v(u(l2))+36))
	cC = Fn1434(m, aW, b, f, cB, l3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto ah
	}
	Fn1363(m, f)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	c = aW
	goto b
ah:
	o = Fn1365(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if o != 0 {
		goto ai
	}
	Fn1363(m, f)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto c
ai:
	ao = *I(p.Add(a, v(u(l2))+44))
	e8 = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = e8
	e9 = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = e9
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	*I(p.Add(a, v(u(o))+16)) = 4 | cH&1 | cI&-4 | 2
	cJ = *I(p.Add(a, v(u(l2))+36))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	cL = *I(p.Add(a, v(u(l2))+12))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 24, 4)))
	cN = m.T0[cM].(func(*base.Module, i, i, i, i, i, i) i)(m, g, b, o, cJ, l3, cK)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto aj
	}
	Fn1363(m, f)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn1363(m, o)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
aj:
	Fn1363(m, o)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	k = 0
	cS = *I(p.Add(a, v(u(l2))+32))
	cT = Fn1434(m, k, b, f, cS, l3)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn1363(m, f)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if cT == 0 {
		c = k
		goto b
	}
	s = Fn1365(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if s == 0 {
		c = k
		goto b
	}
	ap = *I(p.Add(a, v(u(l2))+40))
	fa = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = fa
	fb = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = fb
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4)))
	*I(p.Add(a, v(u(s))+16)) = 4 | cX&1 | cY&-4 | 2
	cZ = *I(p.Add(a, v(u(l2))+32))
	c0 = *I(p.Add(a, v(u(l2))+100))
	c1 = *I(p.Add(a, v(u(l2))+12))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 24, 4)))
	c3 = m.T0[c2].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, b, s, cZ, l3, c0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn1363(m, s)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c3 == 0 {
		c = k
		goto b
	}
	if r < 1 {
		goto q
	}
	l = Fn1365(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	n = Fn1365(m)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if n == 0 {
		goto p
	}
	if l == 0 {
		goto p
	}
	D = 0
	aq = P + 4
ak:
	if r == D {
		goto al
	}
	ar = Fn1423(m, l3)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = ar
	if ar == 0 {
		goto h
	}
	as = *I(p.Add(a, v(u(l2))+76))
	at = 0
	if as == at {
		t = at
		goto l
	}
	if D < 0 {
		t = at
		goto l
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if c9 <= D {
		t = 0
		goto l
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da+D<<2)), 0, 4)))
	t = db
l:
	fc = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = fc
	fd = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = fd
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	dd = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, v(u(n))+16)) = 4 | dc&1 | dd&-4 | 2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	fe = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = fe
	ff = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = ff
	de = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 4)))
	*I(p.Add(a, v(u(l))+16)) = 4 | de&1 | df&-4 | 2
	dg = *I(p.Add(a, u(t)))
	dh = Fn1434(m, 0, b, n, dg, l3)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		goto h
	}
	dj = *I(p.Add(a, u(t)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	dl = *I(p.Add(a, v(u(l2))+12))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 24, 4)))
	dn = m.T0[dm].(func(*base.Module, i, i, i, i, i, i) i)(m, ar, b, l, dj, l3, dk)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		D = D + 1
		aq = aq + 4
		goto ak
	}
	goto h
q:
	dr = Fn1439(m, l0, l0, g)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		c = k
		goto b
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if base.B2i32(dt != 0) == 0 {
		goto am
	}
	du = *I(p.Add(a, v(u(l2))+32))
	dv = Fn1436(m, l0, l0, du)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		c = k
		goto b
	}
am:
	dx = *I(p.Add(a, v(u(l2))+48))
	dy = Fn1471(m, b, l0, dx, l3)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		c = k
		goto b
	}
	w = Fn1365(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if w == 0 {
		c = k
		goto b
	}
	fg = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = fg
	fh = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = fh
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(w))+16)) = 4 | dB&1 | dC&-4 | 2
	E = 0
	dD = *I(p.Add(a, v(u(l2))+32))
	dE = Fn1434(m, E, l0, w, dD, l3)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn1363(m, w)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dE == 0 {
		c = E
		goto b
	}
	dH = *I(p.Add(a, v(u(l0))+12))
	if base.B2i32(dH != 0) == 0 {
		goto an
	}
	dI = *I(p.Add(a, v(u(l2))+32))
	dJ = Fn1436(m, l0, l0, dI)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ == 0 {
		c = E
		goto b
	}
an:
	dL = *I(p.Add(a, v(u(l2))+36))
	dM = Fn1471(m, b, l0, dL, l3)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		c = E
		goto b
	}
	dO = Fn1436(m, l0, b, g)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		c = E
		goto b
	}
	if r < 1 {
		goto i
	}
	q = Fn1365(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if q == 0 {
		c = E
		goto b
	}
	F = 0
	av = P + 4
ao:
	if r == F {
		goto ap
	}
	aw = *I(p.Add(a, v(u(l2))+76))
	ax = 0
	if aw == ax {
		x = ax
		goto m
	}
	if F < 0 {
		x = ax
		goto m
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if dR <= F {
		x = 0
		goto m
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS+F<<2)), 0, 4)))
	x = dT
m:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	dV = Fn1439(m, b, dU, l0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		goto d
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	dY = Fn1471(m, Q, b, dX, l3)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		goto d
	}
	fi = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = fi
	fj = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = fj
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	*I(p.Add(a, v(u(q))+16)) = 4 | d0&1 | d1&-4 | 2
	d2 = *I(p.Add(a, u(x)))
	d3 = Fn1434(m, 0, b, q, d2, l3)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 == 0 {
		goto d
	}
	d5 = *I(p.Add(a, v(u(b))+12))
	if base.B2i32(d5 != 0) == 0 {
		goto aq
	}
	d6 = *I(p.Add(a, u(x)))
	d7 = Fn1436(m, b, b, d6)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		goto d
	}
aq:
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	ea = Fn1471(m, b, b, d9, l3)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		goto d
	}
	ec = Fn1436(m, l0, l0, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec != 0 {
		F = F + 1
		av = av + 4
		goto ao
	}
	goto d
al:
	Fn1363(m, n)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn1363(m, l)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto q
ap:
	Fn1363(m, q)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto i
Z:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if U < 1 {
		aZ = U
		goto ar
	}
	ek = *I(p.Add(a, u(l0)))
	V = U
	ay = U<<2 + ek + -4
as:
	if 1 <= V {
		goto at
	}
	az = 0
au:
	*I(p.Add(a, v(u(l0))+4)) = az
	aZ = az
ar:
	if aZ != 0 {
		goto av
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
av:
	em = *I(p.Add(a, v(u(l2))+24))
	en = *I(p.Add(a, v(u(l2))+20))
	eo = *I(p.Add(a, v(u(l2))+96))
	ep = *I(p.Add(a, v(u(l2))+12))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 24, 4)))
	er = m.T0[eq].(func(*base.Module, i, i, i, i, i, i) i)(m, e, l0, em, en, l3, eo)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		goto c
	}
	goto aa
at:
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if el != 0 {
		az = V
		goto au
	}
	V = V + -1
	ay = ay + -4
	goto as
ae:
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if eP != 0 {
		aC = X
		goto af
	}
	X = X + -1
	aB = aB + -4
	goto ad
o:
	goto y
x:
	eW = *I(p.Add(a, v(u(l3))+24))
	a2 = eW + -1
	*I(p.Add(a, v(u(l3))+24)) = a2
	eX = *I(p.Add(a, v(u(l3))+20))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(eX+a2<<2)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l3))+32))
	if u(a3) <= u(aD) {
		goto r
	}
	a4 = *I(p.Add(a, v(u(l3))+12))
	a5 = aD - a3
	*I(p.Add(a, v(u(l3))+12)) = a4 + a5
	aE = a5
	aF = (a4 + -1) & 15
aw:
	if aE == 0 {
		goto r
	}
	if aF != 0 {
		goto ax
	}
	eY = *I(p.Add(a, v(u(l3))+4))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(eY)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = eZ
	a6 = 15
ay:
	aE = aE + 1
	aF = a6
	goto aw
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = aD
	goto o
ax:
	a6 = aF + -1
	goto ay
}
func Fn17355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, c, R, aq, r, ar, as, at, au, av, aw, ax, n, ay, az, aA i
	var S, aB, aC, aD, y, aE, aF, aG, z, aH, T, aI, U, aJ, aK, A i
	var aL, aM, C, aN, V, W, X, aO, aP, aQ, aR, s, aS, Y, aT, Z i
	var e, aa, aU, aV, aW, aX, aY, aZ, ab, a0, a1, f, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, ac, bb, h, bc, bd, be, bf, bg, bh, bi, bj i
	var bk, ad, D, bl, bm, bn, bo, E, ae, af, bp, bq, br, bs, bt, bu i
	var F, bv, bw, bx, by, ag, bz, bA, bB, o, bC, bD, l, bE, bF, bG i
	var bH, bI, bJ, bK, G, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, H i
	var bV, bW, bX, ah, ai, bY, t, bZ, b0, aj, b1, b2, b3, g, b4, b5 i
	var K, b6, b7, b8, w, b9, ak, al, ca, x, cb, cc, L, cd, ce, cf i
	var cg, ch, ci, N, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu i
	var cv, q, O, cw, cx, P, cy, cz, cA, am, cB, cC, Q, cD, cE, cF i
	var d i
	var an, ao, cG, cH, cI, cJ, cK, cL, cM j
	_, _, _, _ = aS, br, bR, cn
	ap = m.G0
	c = ap - 176
	m.G0 = c
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))) = b(R)
	*B(p.Add(a, v(u(c))+148)) = b(R)
	*I(p.Add(a, v(u(c))+144)) = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = Fn17311(m, aq, 0, l0+940, 446755, c+144)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	if r == 0 {
		goto r
	}
	as = i(*B(p.Add(a, v(u(l0))+105)))
	am = as
s:
	*B(p.Add(a, v(u(l0))+106)) = b(am)
	cB = i(*B(p.Add(a, v(u(c))+168)))
	if cB != 1 {
		d = r
		goto b
	}
	cC = i(*B(p.Add(a, v(u(c))+148)))
	if cC&1 != 0 {
		d = r
		goto b
	}
	Q = *I(p.Add(a, v(u(c))+144))
	if Q == 0 {
		d = r
		goto b
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	m.T0[cE].(func(*base.Module, i))(m, Q)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	d = r
b:
	m.G0 = c + 176
	return d
i:
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	cw = i(*B(p.Add(a, v(u(c))+168)))
	if cw != 1 {
		d = q
		goto b
	}
	cx = i(*B(p.Add(a, v(u(c))+148)))
	if cx&1 != 0 {
		d = q
		goto b
	}
	P = *I(p.Add(a, v(u(c))+144))
	if P == 0 {
		d = q
		goto b
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 4, 4)))
	m.T0[cz].(func(*base.Module, i))(m, P)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	d = q
	goto b
o:
	cv = i(*B(p.Add(a, v(u(l0))+105)))
	q = 1
	O = cv
	goto i
c:
	cg = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))))
	if ch != 1 {
		goto j
	}
	ci = i(*B(p.Add(a, v(u(c))+148)))
	if ci&1 != 0 {
		goto j
	}
	N = *I(p.Add(a, v(u(c))+144))
	if N == 0 {
		goto j
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 4, 4)))
	m.T0[ck].(func(*base.Module, i))(m, N)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
j:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	cm = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	if cm == 0 {
		goto t
	}
	m.ExcPending = 1
a:
	return 0
r:
	at = *I(p.Add(a, v(u(l0))+116))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 106, 1))))
	if av != 0 {
		am = 1
		goto s
	}
	aw = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	n = 1
u:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(ay) <= u(n) {
		goto v
	}
	az = i(*B(p.Add(a, v(u(c))+168)))
	if az != 1 {
		goto w
	}
	aA = *I(p.Add(a, v(u(c))+144))
	y = aA
x:
	if y == 0 {
		goto o
	}
	aE = *I(p.Add(a, v(u(l0))+116))
	aF = Fn17279(m, l0+220, ax, aE, n, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if aF != 0 {
		goto o
	}
	z = 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	T = aH + n<<3
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aI == z {
		goto y
	}
	q = 0
	O = z
	goto i
z:
	x = 1
	cb = i(*B(p.Add(a, v(u(c))+168)))
	if cb != x {
		d = x
		goto b
	}
	cc = i(*B(p.Add(a, v(u(c))+148)))
	if cc&1 != 0 {
		d = x
		goto b
	}
	L = *I(p.Add(a, v(u(c))+144))
	if L == 0 {
		d = x
		goto b
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 4, 4)))
	m.T0[ce].(func(*base.Module, i))(m, L)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	d = x
	goto b
p:
	if -1 < al {
		goto A
	}
	ca = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, ca)
	a = m.M
A:
	switch ak {
	case 0, 4:
		goto B
	default:
	}
	goto z
e:
	b9 = *I(p.Add(a, v(u(c))+76))
	ak = w
	al = b9
	goto p
d:
	b4 = i(*B(p.Add(a, v(u(c))+64)))
	if b4 != 1 {
		w = g
		goto e
	}
	b5 = i(*B(p.Add(a, v(u(c))+44)))
	if b5&1 != 0 {
		w = g
		goto e
	}
	K = *I(p.Add(a, v(u(c))+40))
	if K == 0 {
		w = g
		goto e
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 4, 4)))
	m.T0[b7].(func(*base.Module, i))(m, K)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	w = g
	goto e
k:
	bZ = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bZ)
	Fn12039(m, c+36, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	aj = 1
	if t == 0 {
		g = aj
		goto d
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 4, 4)))
	m.T0[b2].(func(*base.Module, i))(m, t)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	g = aj
	goto d
f:
	ai = 0
	Fn12039(m, c+36, ai)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	g = ai
	goto d
v:
	bR = Fn28887(m, l1, c+144)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	bT = i(*B(p.Add(a, v(u(c))+168)))
	if bT != 1 {
		goto l
	}
	bU = i(*B(p.Add(a, v(u(c))+148)))
	if bU&1 != 0 {
		goto l
	}
	H = *I(p.Add(a, v(u(c))+144))
	if H == 0 {
		goto l
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 4, 4)))
	m.T0[bW].(func(*base.Module, i))(m, H)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
l:
	ah = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ah)
	d = ah
	goto b
w:
	S = Fn28850(m, c+144)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	aC = 1
	*B(p.Add(a, v(u(c))+168)) = b(aC)
	*I(p.Add(a, v(u(c))+144)) = S
	aD = 0
	*B(p.Add(a, v(u(c))+148)) = b(aD)
	y = S
	goto x
y:
	U = 0
	aJ = *I(p.Add(a, v(u(l0))+248))
	aK = *I(p.Add(a, v(u(l0))+244))
	if aK < U {
		goto C
	}
	A = l0 + 248
D:
	if A == 0 {
		q = U
		O = z
		goto i
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 8))) = an
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+72)) = aM
	C = A + aL*84
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	V = *I(p.Add(a, v(u(C))+4))
	if V < 0 {
		goto E
	}
	W = V
F:
	X = 1
	aO = Fn28904(m, y, C, W, c+72, X, X)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto q
	}
	if aO == 0 {
		goto G
	}
	aQ = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aQ)
	w = 1
	goto e
C:
	A = aJ
	goto D
q:
	bO = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if -1 < bP {
		goto H
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	Fn9058(m, bQ)
	a = m.M
H:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto c
E:
	W = aN
	goto F
G:
	aR = *I(p.Add(a, v(u(c))+84))
	s = *I(p.Add(a, v(u(c))+76))
	aS = base.B2i32(s < 0)
	if s < 0 {
		goto I
	}
	Y = s
J:
	if Y == 0 {
		ak = 4
		al = s
		goto p
	}
	aT = *I(p.Add(a, v(u(c))+80))
	if s < 0 {
		goto K
	}
	Z = c + 80
L:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = 1
	*B(p.Add(a, v(u(c))+64)) = b(aa)
	*B(p.Add(a, v(u(c))+44)) = b(aa)
	*I(p.Add(a, v(u(c))+40)) = 0
	aU = *I(p.Add(a, v(u(l0))+116))
	aV = Fn17339(m, aU, n+1, 446755, l0+160, l0+180, c+40)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto m
	}
	if aV == 0 {
		goto M
	}
	aX = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aX)
	g = 1
	goto d
I:
	Y = aR
	goto J
K:
	Z = aT
	goto L
m:
	bI = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if bJ != 1 {
		goto n
	}
	bK = i(*B(p.Add(a, v(u(c))+44)))
	if bK&1 != 0 {
		goto n
	}
	G = *I(p.Add(a, v(u(c))+40))
	if G == 0 {
		goto n
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 4, 4)))
	m.T0[bM].(func(*base.Module, i))(m, G)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
n:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto q
M:
	aY = i(*B(p.Add(a, v(u(c))+64)))
	if aY != 1 {
		goto N
	}
	aZ = *I(p.Add(a, v(u(c))+40))
	f = aZ
O:
	a2 = 1
	*B(p.Add(a, v(u(c))+44)) = b(a2)
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		l = f
		goto g
	}
	if a5 != 7 {
		goto P
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	a8 = *I(p.Add(a, v(u(e))+8))
	a9 = Fn28843(m, e, (a7-a8)>>2, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		l = 0
		goto g
	}
	ac = 0
	if a9 == ac {
		g = ac
		goto d
	}
	bb = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bb)
	g = 1
	goto d
N:
	ab = Fn28850(m, c+40)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto m
	}
	a1 = 1
	*B(p.Add(a, v(u(c))+64)) = b(a1)
	*I(p.Add(a, v(u(c))+40)) = ab
	f = ab
	goto O
g:
	bE = i(m.ExcTag)
	cH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if l == 0 {
		goto Q
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	m.T0[bG].(func(*base.Module, i))(m, l)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
Q:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(cH)
		m.ExcPending = 1
	}
	goto m
P:
	h = Fn52206(m, 24, 16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto R
	}
	if h != 0 {
		goto S
	}
	*I(p.Add(a, v(u(c))+36)) = 0
	t = f
	goto k
R:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		l = f
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10836944
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 8))) = ao
	be = *I(p.Add(a, k[0]))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = be
	*I(p.Add(a, v(u(c))+36)) = h
	bf = *I(p.Add(a, u(e)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 24, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		o = f
		goto h
	}
	bj = Fn28843(m, h, 0, bh)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		o = f
		goto h
	}
	if bj != 0 {
		t = f
		goto k
	}
	ad = 0
	D = *I(p.Add(a, v(u(c))+36))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	bm = *I(p.Add(a, v(u(D))+8))
	bn = Fn28843(m, D, (bl-bm)>>2, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		o = ad
		goto h
	}
	if bn != 0 {
		t = 0
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if E != 0 {
		goto T
	}
	ae = *I(p.Add(a, v(u(c))+36))
	af = 0
	*I(p.Add(a, v(u(c))+36)) = af
	bp = 1
	*B(p.Add(a, v(u(c))+24)) = b(bp)
	*B(p.Add(a, v(u(c))+4)) = b(af)
	*I(p.Add(a, u(c))) = ae
	if ae != 0 {
		goto U
	}
	bq = 1
	*B(p.Add(a, v(u(c))+4)) = b(bq)
U:
	br = Fn28887(m, c+144, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		o = ad
		goto h
	}
	bt = i(*B(p.Add(a, v(u(c))+24)))
	if bt != 1 {
		goto f
	}
	bu = i(*B(p.Add(a, v(u(c))+4)))
	if bu&1 != 0 {
		goto f
	}
	F = *I(p.Add(a, u(c)))
	if F == 0 {
		goto f
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	m.T0[bw].(func(*base.Module, i))(m, F)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto f
h:
	bC = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn12039(m, c+36, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		l = o
		goto g
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	l = o
	goto g
T:
	by = *I(p.Add(a, v(u(c))+36))
	ag = 0
	*I(p.Add(a, v(u(c))+36)) = ag
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 28, 4)))
	m.T0[bA].(func(*base.Module, i, i, i))(m, E, e, by)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		o = ag
		goto h
	}
	goto f
B:
	n = n + 2
	goto u
t:
	m.G0 = c
	cn = Fn9042(m, i(cL))
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn25232(m, 446755)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto V
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(ct)
	Fn9043(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	d = 1
	goto b
V:
	cq = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	cr = m.ExcPending
	if cr == 0 {
		{
			m.ExcTag = u(cq)
			m.ExcVals[0] = v(cM)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aE, c, H, K, aF, aG, aH, aI, L, aJ, aK, aL, aM, q, aN, r i
	var s, aO, N, aP, aQ, aR, aS, O, aT, aU, aV, t, P, aW, aX, aY i
	var aZ, Q, a0, a1, a2, R, a3, a4, a5, S, T, a6, a7, a8, a9, w i
	var U, V, ba, bb, bc, W, X, bd, be, bf, bg, x, Y, bh, bi, bj i
	var bk, Z, bl, bm, bn, bo, bp, bq, e, f, br, bs, bt, aa, bu, bv i
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL i
	var bM, y, bN, bO, z, bP, ab, bQ, bR, bS, bT, A, bU, bV, bW, bX i
	var bY, bZ, b0, ac, b1, b2, b3, b4, ad, b5, b6, b7, b8, b9, ca, ae i
	var cb, cc, cd, C, E, ce, cf, cg, g, F, ch, ci, cj, ck, af, b i
	var cl, cm, cn, co, cp, cq, cr j
	var ag, ah, ai, cs, ct, aj, ak, cu, cv, al, am, an, cw, cx, ao, ap d
	var aq, cy, cz, ar, as, cA, at, cB, cC, cD, cE, au, av, aw, cF, ax d
	var cG, cH, ay, az, cI, cJ, h, cK, G, cL, aA, cM, cN, k, l, aB d
	var aC, cO, cP, cQ, n, o, aD d
	aE = m.G0
	c = aE - 16
	m.G0 = c
	switch l3 {
	case 0, 1, 2, 5, 6, 7:
		goto i
	case 3, 4:
		goto j
	case 8, 9:
		goto k
	case 10, 11:
		goto l
	default:
	}
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 156, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 172, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 247 {
		goto m
	}
	Z = *I(p.Add(a, v(u(x))+156))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 172, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 248 {
		e = 0
		goto n
	}
m:
	bp = *I(p.Add(a, v(u(x))+156))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 160, 4)))
	e = bq
n:
	f = 1
	switch l3 {
	case 0:
		goto o
	case 1, 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	default:
		b = f
	}
b:
	m.G0 = c + 16
	return b
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 116, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 1 {
		b = 1
		goto b
	}
	goto d
l:
	S = 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 116, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, T)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 1 {
		b = S
		goto b
	}
	if u(l2) < 2 {
		goto d
	}
	w = l1 + 4
	U = l2 + -1
z:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 188, 4)))
	cp = m.T0[bb].(func(*base.Module, i) j)(m, V)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if base.B2i32(cp == 0) == 0 {
		b = S
		goto b
	}
	W = U + -1
	if W == 0 {
		goto d
	}
	w = w + 4
	U = W
	goto z
k:
	t = 1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 116, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, P)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 1 {
		b = t
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 188, 4)))
	cn = m.T0[a1].(func(*base.Module, i) j)(m, Q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if cn != 0 {
		b = t
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 188, 4)))
	co = m.T0[a4].(func(*base.Module, i) j)(m, R)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if co == 0 {
		goto d
	}
	b = t
	goto b
i:
	H = 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 116, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, K)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 1 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 116, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 1 {
		goto g
	}
	q = l3 + -1
	if 5 < u(q) {
		r = l3
		goto h
	}
	if i(base.Ui32(i(51))>>(uint(q&255)%32))&1 == 0 {
		r = l3
		goto h
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 10109948, 4)))
	r = aN
h:
	cl = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.I64_rotl(cl, j(32))
	s = Fn18756(m, l0, c+8, l2, r, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if s != 0 {
		b = s
		goto b
	}
	ag = d(0.001)
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if base.F64_lt(ah, ag) != 0 {
		goto A
	}
	ai = ah
B:
	*D(p.Add(a, u(l4))) = ai
	b = s
	goto b
g:
	N = *I(p.Add(a, u(l1)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 116, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, N)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 1 {
		b = H
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 188, 4)))
	cm = m.T0[aU].(func(*base.Module, i) j)(m, O)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if cm == 0 {
		goto d
	}
	if l3 == 0 {
		goto d
	}
	if l3 == 7 {
		goto d
	}
	b = H
	goto b
a:
	return 0
A:
	ai = ag
	goto B
c:
	b = 0
	goto b
e:
	if base.F64_lt(o, n) != 0 {
		goto C
	}
	aD = n
D:
	*D(p.Add(a, u(l4))) = aD
	goto c
E:
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	n = d(0)
	o = base.F64_sub(d(1), cQ)
	goto e
r:
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_sub(d(1), cP)
	goto c
q:
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = cO
	goto c
y:
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	aA = base.F64_sub(d(1), cL)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aA
	if u(l2) < 2 {
		l = aA
		goto f
	}
	g = l1 + 4
	F = l2 + -2
F:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ci = Fn18754(m, l0, ch, 0, e, c+8)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto G
	}
	ck = *I(p.Add(a, u(g)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 106, 1))))
	if af != 1 {
		goto H
	}
	*J(p.Add(a, u(l4))) = 0
H:
	b = af ^ 1
	goto b
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	if u(l2) < 2 {
		goto E
	}
	C = l1 + 4
	E = l2 + -2
I:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	cf = Fn18754(m, l0, ce, 0, e, c+8)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		b = f
		goto b
	}
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	cJ = *D(p.Add(a, u(l4)))
	h = base.F64_add(cI, cJ)
	*D(p.Add(a, u(l4))) = h
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	G = base.F64_sub(d(1), cK)
	if base.F64_ge(h, G) != 0 {
		n = h
		o = G
		goto e
	}
	if E != 0 {
		C = C + 4
		E = E + -1
		goto I
	}
	n = h
	o = G
	goto e
w:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b9 = Fn18754(m, l0, b8, 2, e, c+8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		b = 1
		goto b
	}
	ae = 1
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	cc = Fn18754(m, l0, cb, ae, e, c)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		b = ae
		goto b
	}
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ax = base.F64_sub(d(1), cF)
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	cH = *D(p.Add(a, u(c)))
	ay = base.F64_add(cG, cH)
	if base.F64_lt(ax, ay) != 0 {
		goto J
	}
	az = ay
K:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = az
	goto c
v:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b3 = Fn18754(m, l0, b2, 2, e, c+8)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		b = 1
		goto b
	}
	ad = 1
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b6 = Fn18754(m, l0, b5, ad, e, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		b = ad
		goto b
	}
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	cE = *D(p.Add(a, u(c)))
	au = base.F64_sub(base.F64_sub(d(1), cC), base.F64_add(cD, cE))
	av = d(0)
	if base.F64_gt(au, av) != 0 {
		goto L
	}
	aw = av
M:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aw
	goto c
u:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 188, 4)))
	cr = m.T0[bR].(func(*base.Module, i) j)(m, ab)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if cr != 0 {
		goto N
	}
	bT = *I(p.Add(a, v(u(l1))+4))
	A = Fn18754(m, l0, bT, 0, e, c+8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if A != 0 {
		b = A
		goto b
	}
	aq = d(0)
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	ar = base.F64_sub(base.F64_sub(d(1), cy), cz)
	if base.F64_lt(ar, aq) != 0 {
		goto O
	}
	as = ar
P:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = as
	b = A
	goto b
t:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = Fn18754(m, l0, bO, 2, e, c+8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if z != 0 {
		b = z
		goto b
	}
	an = d(0)
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	ao = base.F64_sub(base.F64_sub(d(1), cw), cx)
	if base.F64_lt(ao, an) != 0 {
		goto Q
	}
	ap = ao
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = ap
	b = z
	goto b
s:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = Fn18754(m, l0, bM, 1, e, c+8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if y != 0 {
		b = y
		goto b
	}
	ak = d(0)
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	al = base.F64_sub(base.F64_sub(d(1), cu), cv)
	if base.F64_lt(al, ak) != 0 {
		goto S
	}
	am = al
T:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = am
	b = y
	goto b
o:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 188, 4)))
	cq = m.T0[bv].(func(*base.Module, i) j)(m, aa)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if cq != 0 {
		goto U
	}
	bx = *I(p.Add(a, v(u(l1))+4))
	by = Fn18754(m, l0, bx, 0, e, l4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	b = by
	goto b
p:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bs = Fn18754(m, l0, br, l3, e, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	b = bs
	goto b
U:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 20, 4)))
	bC = m.T0[bB].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto V
	}
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_eq(cs, d(0)) != 0 {
		b = f
		goto b
	}
V:
	bE = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto W
	}
	aj = d(0)
X:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aj
	goto c
W:
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	bI = *I(p.Add(a, u(l0)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 20, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aj = base.F64_div(base.F64_sub(d(1), ct), base.F64_convert_i32_u(bK))
	goto X
S:
	am = ak
	goto T
Q:
	ap = an
	goto R
N:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 20, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto Y
	}
	cA = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_eq(cA, d(0)) != 0 {
		b = f
		goto b
	}
Y:
	bZ = *I(p.Add(a, u(l0)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 20, 4)))
	ac = m.T0[b0].(func(*base.Module, i) i)(m, l0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	switch ac {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	at = base.F64_convert_i32_u(ac)
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(base.F64_add(at, d(-1)), base.F64_sub(d(1), cB)), at)
	goto c
O:
	as = aq
	goto P
aa:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 4596373779694328218
	goto c
Z:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	goto c
L:
	aw = au
	goto M
J:
	az = ax
	goto K
f:
	aB = d(0)
	if base.F64_lt(l, aB) != 0 {
		goto ab
	}
	aC = l
ac:
	*D(p.Add(a, u(l4))) = aC
	goto c
ad:
	l = k
	goto f
G:
	cM = *D(p.Add(a, u(l4)))
	cN = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	k = base.F64_sub(cM, cN)
	*D(p.Add(a, u(l4))) = k
	if base.F64_le(k, d(0)) != 0 {
		l = k
		goto f
	}
	if F != 0 {
		g = g + 4
		F = F + -1
		goto F
	}
	goto ad
ab:
	aC = aB
	goto ac
C:
	aD = o
	goto D
}
func Fn22137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a4, b, a5, a6, Q, a7, a8, a9, ba, bb, bc, R, bd, be, bf, bg i
	var T, bh, U, bi, bj, bk, bl, bm, V, bn, bo, W, bp, X, bq, Y i
	var br, bs, bt, bu, bv, bw, bx, Z, by, bz, aa, bA, ab, bB, ac, bC i
	var bD, bE, bF, bG, z, n, A, ad, C, ae, af, D, ag, E, ah, ai i
	var bH, bI, bJ, bK, bL, aj, ak, bM, F, al, bN, bO, bP, bQ, o, am i
	var bR, an, G, H, q, ao, r, bS, bT, bU, bV, bW, bX, bY, bZ, b0 i
	var b1, b2, ap, aq, ar, as, s, b3, b4, b5, b6, b7, b8, b9, ca, cb i
	var cc, t, at, f, au, cd, ce, cf, av, aw, cg, ch, ax, ay, g, az i
	var h, aA, d, ci, cj, aB, aC, aD, w, aE, k, ck, aF, cl, cm, cn i
	var aG, co, aH, cp, aI, K, aJ, L, c, aK, N, aL, aM, x, aN, cq i
	var cr, cs, aO, ct, cu, aP, aQ, cv, cw, cx, aR, cy, aS, cz, l, O i
	var aT, aU, aV, cA, cB, cC, aW, cD, aX, aY, cE, cF, cG, aZ, cH, cI i
	var cJ, y, a0, cK, a1, e i
	var a2, a3, P, cL, cM, cN, cO j
	a4 = m.G0
	b = a4 - 128
	m.G0 = b
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if l5 != 0 {
		goto f
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 302, 1))))
	if a6 != 0 {
		goto p
	}
	Q = *I(p.Add(a, v(u(l0))+120))
	a2 = 4294967748
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = a2
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 300, 4)))
	*J(p.Add(a, v(u(b))+48)) = a2
	a9 = m.T0[a8].(func(*base.Module, i, i, i, i) i)(m, Q, b+48, 2, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto q
	}
p:
	bb = *I(p.Add(a, v(u(l0))+248))
	if bb == 0 {
		goto g
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 303, 1))))
	if bc&1 != 0 {
		goto g
	}
	R = *I(p.Add(a, v(u(l0))+124))
	a3 = 4294967748
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = a3
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 300, 4)))
	*J(p.Add(a, v(u(b))+40)) = a3
	bf = m.T0[be].(func(*base.Module, i, i, i, i) i)(m, R, b+40, 2, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto g
	}
q:
	T = 0
	Fn52178(m, 1564, T, T)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
d:
	e = 1
c:
	m.G0 = b + 128
	return e
f:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if bm != 0 {
		goto r
	}
	V = 1
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 298, 1))))
	if bn != V {
		goto s
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 299, 1))))
	if bo&1 != 0 {
		goto i
	}
s:
	W = 0
	Fn52178(m, 1500, W, W)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	e = V
	goto c
g:
	U = 1
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	if bj != U {
		goto f
	}
	bk = Fn22138(m, l0, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		e = U
		goto c
	}
	goto f
a:
	return 0
i:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 624, 4)))
	bu = m.T0[bt].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn22126(m, l0, bu, l4, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto d
	}
	Z = 1
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	bz = *I(p.Add(a, v(u(l0))+248))
	if bz != 0 {
		goto t
	}
	aa = Z
u:
	bA = *I(p.Add(a, v(u(l0))+260))
	ab = aa * bA
	if ab != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 125809
	Fn52178(m, 1498, 0, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = Z
	goto c
r:
	X = 1
	bq = *I(p.Add(a, v(u(l0))+244))
	if bq&-3 == X {
		goto i
	}
	Y = 0
	Fn52178(m, 1500, Y, Y)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	e = X
	goto c
v:
	if u(ab) < 8193 {
		goto w
	}
	ac = 0
	Fn52178(m, 1499, ac, ac)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto d
t:
	aa = by
	goto u
w:
	if l4 == 0 {
		goto j
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 113, 1))))
	if bD&16 == 0 {
		goto j
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 144, 4)))
	z = bE
	n = 1
x:
	A = *I(p.Add(a, v(u(l0))+32))
	if A == 0 {
		goto k
	}
	ad = l0 + 24
	C = 0
	ae = ad
y:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ag = ad
	E = 0
z:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if u(E) <= u(C) {
		goto A
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 112, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 32, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, i, i) i)(m, ai, D, bH)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto B
	}
A:
	aj = E + 1
	if A != aj {
		ag = ah
		E = aj
		goto z
	}
	ak = C + 1
	if ak != A {
		C = ak
		ae = af
		goto y
	}
k:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 1065353216
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = bN
	*I(p.Add(a, v(u(b))+108)) = F
	*I(p.Add(a, v(u(b))+100)) = bO
	*I(p.Add(a, v(u(b))+96)) = F
	Fn22139(m, b+72, 10)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto C
	}
	G = l0
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if q != 0 {
		goto D
	}
	t = 0
m:
	at = *I(p.Add(a, v(u(b))+84))
	if at == 0 {
		goto E
	}
	f = at
F:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 19, 1))))
	if -1 < cd {
		goto G
	}
	ce = *I(p.Add(a, v(u(f))+8))
	cf = *I(p.Add(a, v(u(f))+16))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
G:
	Fn9058(m, f)
	a = m.M
	if au != 0 {
		f = au
		goto F
	}
E:
	av = *I(p.Add(a, v(u(b))+72))
	aw = 0
	*I(p.Add(a, v(u(b))+72)) = aw
	if av == aw {
		goto H
	}
	Fn9058(m, av)
	a = m.M
H:
	if t == 0 {
		goto I
	}
	*I(p.Add(a, v(u(b))+16)) = t
	Fn52178(m, 1517, 0, b+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
b:
	goto d
j:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	z = a5
	n = base.B2i32(bG != 1)
	goto x
B:
	if D == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = D
	Fn52178(m, 1652, 0, b+32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto d
C:
	bQ = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = b + 72
	am = 0
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	Fn22129(m, o, bR)
	a = m.M
	an = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(o))) = am
	if an == am {
		goto J
	}
	Fn9058(m, an)
	a = m.M
J:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto a
e:
	cJ = i(m.ExcTag)
	cO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = b + 72
	a0 = 0
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	Fn22129(m, y, cK)
	a = m.M
	a1 = *I(p.Add(a, u(y)))
	*I(p.Add(a, u(y))) = a0
	if a1 == a0 {
		goto K
	}
	Fn9058(m, a1)
	a = m.M
K:
	{
		m.ExcTag = u(cJ)
		m.ExcVals[0] = v(cO)
		m.ExcPending = 1
	}
	goto a
L:
	t = as
	goto m
D:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	r = Fn9646(m, b+60, ao)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto e
	}
	Fn22141(m, b+120, b+72, r, r)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto M
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 1))))
	bZ = i(*S(p.Add(a, v(u(b))+71)))
	if -1 < bZ {
		goto N
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	b1 = *I(p.Add(a, v(u(b))+68))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
N:
	if bY&1 == 0 {
		t = ao
		goto m
	}
	b2 = *I(p.Add(a, u(q)))
	if b2 == 14814388 {
		G = H
		goto l
	}
	ap = q
O:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if ar == 0 {
		G = H
		goto l
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 48, 4)))
	s = Fn9646(m, b+60, as)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto e
	}
	Fn22141(m, b+120, b+72, s, s)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto P
	}
	b9 = i(*B(p.Add(a, v(u(b))+124)))
	ca = i(*S(p.Add(a, v(u(b))+71)))
	if -1 < ca {
		goto Q
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cc = *I(p.Add(a, v(u(b))+68))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
Q:
	if b9&1 != 0 {
		ap = aq
		goto O
	}
	goto L
M:
	bU = i(m.ExcTag)
	cM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 71, 1))))
	if -1 < bV {
		goto R
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bX = *I(p.Add(a, v(u(b))+68))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
R:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cM)
		m.ExcPending = 1
	}
	goto e
P:
	b5 = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 71, 1))))
	if -1 < b6 {
		goto S
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	b8 = *I(p.Add(a, v(u(b))+68))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto e
I:
	ch = *I(p.Add(a, v(u(l0))+264))
	ax = 0
	ay = l0
	g = ax
	az = ax
	h = ch + 1
T:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	Fn22142(m, l1, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, v(u(l0))+248))
	if cj == 0 {
		goto U
	}
	aB = 0
	aC = d
	aD = aB
	w = aB
V:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	Fn22142(m, l1, k)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto W
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	cl = Fn9478(m, aF)
	a = m.M
	cm = Fn28109(m, aF, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	switch cm + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 68, 4)))
	if aI != 0 {
		L = aI
		c = w
		goto n
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if K == 0 {
		goto Z
	}
	*I(p.Add(a, v(u(k))+68)) = K
	L = K
	c = w
n:
	aK = aD + 1
	N = *I(p.Add(a, v(u(l0))+264))
	if u(aK) < u(N) {
		aC = aE
		aD = aK
		w = c
		goto V
	}
	if c == N {
		goto aa
	}
	aL = h
ab:
	if c != 0 {
		goto ac
	}
	aM = c
ad:
	if h == N+1 {
		goto ae
	}
	x = h
af:
	if n|base.B2i32(x == c) != 0 {
		goto ag
	}
	aN = 0
	Fn52178(m, 1497, aN, aN)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
ah:
	if n|(base.B2i32(l == 0)|base.B2i32(l == aU)) != 0 {
		goto ai
	}
	aV = 0
	Fn52178(m, 1497, aV, aV)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto b
h:
	aT = az + 1
	aU = *I(p.Add(a, v(u(l0))+260))
	if u(aT) < u(aU) {
		ay = aA
		g = l
		az = aT
		h = O
		goto T
	}
	goto ah
U:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if ct != 0 {
		aP = g
		goto aj
	}
	cu = *I(p.Add(a, v(u(l0))+240))
	*I(p.Add(a, v(u(d))+68)) = cu
	aP = g + 1
aj:
	aQ = *I(p.Add(a, v(u(d))+48))
	cv = Fn9478(m, aQ)
	a = m.M
	cw = Fn28109(m, aQ, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	switch cw + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		l = aP
		O = h
		goto h
	}
W:
	goto a
Y:
	aH = 0
	Fn52178(m, 1059, aH, aH)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
X:
	aG = 0
	Fn52178(m, 1567, aG, aG)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
Z:
	aJ = *I(p.Add(a, v(u(l0))+240))
	*I(p.Add(a, v(u(k))+68)) = aJ
	L = aJ
	c = w + 1
	goto n
ag:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if cr != 0 {
		l = g
		O = x
		goto h
	}
	cs = *I(p.Add(a, v(u(l0))+240))
	if c != 0 {
		goto am
	}
	aO = L
an:
	*I(p.Add(a, v(u(d))+68)) = aO
	l = g + base.B2i32(c != 0)
	O = x
	goto h
aa:
	aL = c
	goto ab
ac:
	aM = aL
	goto ad
ae:
	x = aM
	goto af
am:
	aO = cs
	goto an
al:
	aS = 0
	Fn52178(m, 1059, aS, aS)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
ak:
	aR = 0
	Fn52178(m, 1567, aR, aR)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
ai:
	cB = Fn22130(m, l0, z, n)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto ao
	}
	aW = 0
	Fn52178(m, 1497, aW, aW)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
ao:
	if l2 == 0 {
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = z
ap:
	if l5 == 0 {
		goto o
	}
	aX = 1
	aY = *I(p.Add(a, v(u(l0))+244))
	if aY != aX {
		aZ = aY
		goto aq
	}
	cE = Fn22131(m, l0, l1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		e = aX
		goto c
	}
	cG = *I(p.Add(a, v(u(l0))+244))
	aZ = cG
aq:
	if aZ != 3 {
		goto o
	}
	cH = Fn22134(m, l0, l1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto b
	}
o:
	e = 0
	goto c
	goto a
}
func Fn25385(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, b, c, h, j, k, l, d, e, n i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
	} else {
		b = g
		for {
			c = b + -12
			*I(p.Add(a, v(u(l0))+8)) = c
			h = -1
			j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 1))))
			if j <= h {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, k)
				a = m.M
				l = *I(p.Add(a, v(u(l0))+8))
				d = l
			} else {
				d = c
			}
			if f != d {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	if e == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, e, n-e)
		a = m.M
	}
	return l0
}
func Fn26857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, c, ax, ay, az, aA, l, aB, aC, aD, Z, aE, aa, ab, aF, x i
	var d, aG, y, aH, f, aI, aJ, ac, aK, aL, z, aM, aN, aO, aP, aQ i
	var A, aR, aS, aT, aU, aV, C, aW, aX, aY, aZ, a0, a1, a2, D, a3 i
	var a4, a5, a6, a7, E, a8, e, a9, ba, ad, bb, bc, bd, be, bf, bg i
	var F, bh, bi, bj, bk, bl, bm, bn, G, bo, bp, bq, br, bs, bt, bu i
	var bv, bw, bx, by, bz, bA, bB, bC, K, L, q, ae, N, bD, af, bE i
	var ag, ah, bF, O, bG, n, bH, bI, bJ, ai, bK, bL, bM, aj, P, ak i
	var bN, o, bO, r, bP, bQ, g, bR, bS, bT, bU, bV, bW, bX, Q, bY i
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, R, b8, b9, ca, cb, cc, cd i
	var ce, cf, cg, ch, T, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, W i
	var cs, ct, cu, cv, cw, cx, al, cy, am, an, ao, ap, s, cz, cA, t i
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ i
	var cR, cS, X, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, Y, c3, c4 i
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, aq, dj i
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, ar i
	var w, as, du, at, dv, dw, dx, dy, dz, au, dA, dB, dC, av, dD j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aK, aN, aP, aS, aU, aX, aZ, a4, a6, bd, bi, bk, bp, br, bz, bH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bO, bW, b2, b6, cc, cg, cm, cq, cw, cF, cJ, cN, cR, cX, c1
	_, _, _ = c7, db, dl
	aw = m.G0
	c = aw - 112
	m.G0 = c
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if ax != 1 {
		goto g
	}
	ay = Fn26694(m, l0, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	ar = ay
h:
	m.G0 = c + 112
	return ar
g:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	l = Fn9646(m, c+8, 9359917)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 825, 1))))
	if aC&1 != 0 {
		Z = 0
		goto i
	}
	aD = *I(p.Add(a, v(u(l1))+v(k[1])))
	Z = aD + 100
i:
	aE = i(*B(p.Add(a, v(u(l0))+32)))
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = w
	aa = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 2))) = h(aa)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = w
	ab = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = ab
	*I(p.Add(a, v(u(c))+52)) = aa
	*J(p.Add(a, v(u(c))+44)) = w
	*I(p.Add(a, v(u(c))+40)) = ab
	if aE != 1 {
		x = 100
		goto j
	}
	aF = *I(p.Add(a, v(u(l1))+1504))
	x = aF
j:
	d = Fn24176(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	y = Fn9798(m, 128)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if y == 0 {
		goto k
	}
	*I(p.Add(a, v(u(c))+24)) = 2
	*I(p.Add(a, v(u(c))+20)) = 492897
	as = 0
	f = Fn12990(m, y)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = as
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = as
	*I(p.Add(a, u(f))) = 9948728
	aI = 8
	*B(p.Add(a, v(u(f))+98)) = b(aI)
	*I(p.Add(a, v(u(f))+80)) = 21
	aJ = i(*B(p.Add(a, v(u(f))+107)))
	if aJ&1 != 0 {
		goto l
	}
	*I(p.Add(a, v(u(f))+80)) = 22
l:
	du = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	ac = 1
	*B(p.Add(a, v(u(f))+103)) = b(ac)
	*B(p.Add(a, v(u(f))+64)) = b(ac)
	*J(p.Add(a, v(u(f))+56)) = du
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = y
	aK = Fn12334(m, c+56, c+96)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	z = Fn9798(m, 128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	aN = Fn14813(m, z, 228628, 32, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
m:
	*I(p.Add(a, v(u(c))+20)) = z
	aP = Fn12334(m, c+56, c+20)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	A = Fn9798(m, 128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if A == 0 {
		goto n
	}
	aS = Fn14813(m, A, 61801, 255, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
n:
	*I(p.Add(a, v(u(c))+20)) = A
	aU = Fn12334(m, c+56, c+20)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	C = Fn9798(m, 128)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if C == 0 {
		goto o
	}
	aX = Fn14813(m, C, 535049, 64, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
o:
	*I(p.Add(a, v(u(c))+92)) = C
	aZ = Fn12335(m, c+56, c+92)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+92))
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 105, 1))) = b(a2)
	D = Fn9798(m, 128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if D == 0 {
		goto p
	}
	a4 = Fn14813(m, D, 447391, 16, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
p:
	*I(p.Add(a, v(u(c))+20)) = D
	a6 = Fn12334(m, c+56, c+20)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	E = Fn9798(m, 128)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if E == 0 {
		goto q
	}
	*I(p.Add(a, v(u(c))+24)) = 4
	*I(p.Add(a, v(u(c))+20)) = 397840
	at = 0
	e = Fn12990(m, E)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = at
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = at
	*I(p.Add(a, u(e))) = 9948728
	a9 = 8
	*B(p.Add(a, v(u(e))+98)) = b(a9)
	*I(p.Add(a, v(u(e))+80)) = 7
	ba = i(*B(p.Add(a, v(u(e))+107)))
	if ba&1 != 0 {
		goto r
	}
	*I(p.Add(a, v(u(e))+80)) = 8
r:
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	ad = 1
	*B(p.Add(a, v(u(e))+103)) = b(ad)
	*B(p.Add(a, v(u(e))+64)) = b(ad)
	*J(p.Add(a, v(u(e))+56)) = dv
	bb = 1
	*B(p.Add(a, v(u(e))+107)) = b(bb)
	bc = 3
	*B(p.Add(a, v(u(e))+98)) = b(bc)
	*I(p.Add(a, u(e))) = 10284176
q:
	*I(p.Add(a, v(u(c))+92)) = E
	bd = Fn12335(m, c+56, c+92)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(c))+92))
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 107, 1))) = b(bg)
	F = Fn9798(m, 128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if F == 0 {
		goto s
	}
	bi = Fn14813(m, F, 375359, 30, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
s:
	*I(p.Add(a, v(u(c))+92)) = F
	bk = Fn12335(m, c+56, c+92)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(c))+92))
	bn = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 105, 1))) = b(bn)
	G = Fn9798(m, 128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if G == 0 {
		goto t
	}
	bp = Fn14813(m, G, 257789, x, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
t:
	*I(p.Add(a, v(u(c))+92)) = G
	br = Fn12335(m, c+56, c+92)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(c))+92))
	bu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 105, 1))) = b(bu)
	bv = Fn24164(m, l1, c+56, 5)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto u
	}
	bx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if bx != 0 {
		goto v
	}
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17901392), 4)))))
	bz = Fn26858(m, c+40, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = x
	*I(p.Add(a, v(u(c))+32)) = l1
	*I(p.Add(a, v(u(c))+24)) = Z
	*I(p.Add(a, v(u(c))+20)) = 10816676
	*I(p.Add(a, v(u(c))+28)) = c + 40
	bB = *I(p.Add(a, v(u(l1))+1756))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 52, 4)))
	K = 1287
	L = 0
	q = -40
w:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[2]))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[3]))), 0, 4)))
	if K < N {
		goto c
	}
	if ae+N <= K {
		goto c
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	af = 2
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+(K-N)<<(uint(af)%32)+L<<(uint(af)%32))), 0, 4)))
	ah = bE
x:
	*I(p.Add(a, v(u(c))+4)) = 62586
	*I(p.Add(a, u(c))) = 769971
	Fn25222(m, l1, 1, 1287, ah, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	O = c + 96
	bG = m.G0
	n = bG - 16
	m.G0 = n
	if O == 0 {
		goto y
	}
	bH = Fn9092(m, 0, n)
	a = m.M
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = dw
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	bJ = base.I32_div_s(bI, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8))) = base.I64_extend_i32_s(bJ)
y:
	m.G0 = n + 16
	ai = 0
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	dz = dx*1000000 + dy
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ai, i(17906832), 8))), v(dz))
	bK = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ai, i(17906824), 4))), base.Ui32(i(1))))
	bL = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20556(m, bL, c+20)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
v:
	aj = *I(p.Add(a, v(u(c))+44))
	P = *I(p.Add(a, v(u(c))+48))
	if P != 0 {
		goto z
	}
	ak = 0
A:
	Fn26859(m, aj, aj+P<<2, ak, 1)
	a = m.M
	bN = m.G0
	o = bN - 16
	m.G0 = o
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = 0
	au = 1000000000
	bO = Fn9115(m, 0, au, o+8)
	a = m.M
	dA = *J(p.Add(a, v(u(o))+8))
	dB = base.I64_div_u_s(dA, au)
	m.G0 = o + 16
	r = 0
B:
	bP = *I(p.Add(a, v(u(c))+48))
	if u(bP) <= u(r) {
		goto C
	}
	bQ = *I(p.Add(a, v(u(c))+44))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+r<<2)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 88, 4)))
	m.T0[bS].(func(*base.Module, i))(m, d)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dC = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	bU = *I(p.Add(a, u(d)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 40, 4)))
	bW = m.T0[bV].(func(*base.Module, i, j, i, i) i)(m, d, dC, 1, 0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if Q == 0 {
		goto D
	}
	bY = Fn9478(m, Q)
	a = m.M
	bZ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	b0 = *I(p.Add(a, u(d)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 48, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, i, i, i) i)(m, d, Q, bY, bZ)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
E:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if R == 0 {
		goto F
	}
	b8 = Fn9478(m, R)
	a = m.M
	b9 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ca = *I(p.Add(a, u(d)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 48, 4)))
	cc = m.T0[cb].(func(*base.Module, i, i, i, i) i)(m, d, R, b8, b9)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
G:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if T == 0 {
		goto H
	}
	ci = Fn9478(m, T)
	a = m.M
	cj = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ck = *I(p.Add(a, u(d)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 48, 4)))
	cm = m.T0[cl].(func(*base.Module, i, i, i, i) i)(m, d, T, ci, cj)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
I:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if W == 0 {
		goto J
	}
	cs = Fn9478(m, W)
	a = m.M
	ct = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cu = *I(p.Add(a, u(d)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 48, 4)))
	cw = m.T0[cv].(func(*base.Module, i, i, i, i) i)(m, d, W, cs, ct)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
d:
	av = *J(p.Add(a, v(u(g))+8))
	if av == 0 {
		goto K
	}
	cL = *I(p.Add(a, u(d)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 36, 4)))
	cN = m.T0[cM].(func(*base.Module, i, j, i) i)(m, d, dB-av, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
L:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if X == 0 {
		goto M
	}
	cT = Fn9478(m, X)
	a = m.M
	cU = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cV = *I(p.Add(a, u(d)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 48, 4)))
	cX = m.T0[cW].(func(*base.Module, i, i, i, i) i)(m, d, X, cT, cU)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
N:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if Y == 0 {
		goto O
	}
	c3 = Fn9478(m, Y)
	a = m.M
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	c5 = *I(p.Add(a, u(d)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 48, 4)))
	c7 = m.T0[c6].(func(*base.Module, i, i, i, i) i)(m, d, Y, c3, c4)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
e:
	dd = *I(p.Add(a, u(d)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 92, 4)))
	df = m.T0[de].(func(*base.Module, i) i)(m, d)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		r = r + 1
		goto B
	}
C:
	dh = *I(p.Add(a, v(u(l1))+1024))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 64, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 28, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 44, 4)))
	dl = m.T0[dk].(func(*base.Module, i, i) i)(m, aq, l1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
u:
	dr = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < dr {
		goto P
	}
	ds = *I(p.Add(a, u(l)))
	dt = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, ds, dt&2147483647)
	a = m.M
P:
	ar = 0
	goto h
b:
	return 0
a:
	dn = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	do = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < do {
		goto Q
	}
	dp = *I(p.Add(a, u(l)))
	dq = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, dp, dq&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(dn)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto b
R:
	ah = 433701
	goto x
c:
	ag = q + 4
	if ag != 0 {
		L = ae + L
		q = ag
		goto w
	}
	goto R
z:
	ak = 62 - base.I32_clz(P)<<1
	goto A
D:
	b4 = *I(p.Add(a, u(d)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 24, 4)))
	b6 = m.T0[b5].(func(*base.Module, i) i)(m, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto E
F:
	ce = *I(p.Add(a, u(d)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 24, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, d)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto G
H:
	co = *I(p.Add(a, u(d)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 24, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto I
J:
	al = *I(p.Add(a, v(u(g))+16))
	if al != 21 {
		goto f
	}
	cy = m.G1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(cy+384)), 0, 4)))
	if am == 0 {
		goto f
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 1968, 4)))
	if an < 2 {
		goto S
	}
	ao = 17905004
T:
	if an != 0 {
		goto U
	}
	ap = 17905004
V:
	s = ap
W:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cA = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if cA < 0 {
		goto X
	}
	t = s
Y:
	if t == 0 {
		goto Z
	}
	cB = Fn9478(m, t)
	a = m.M
	cC = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cD = *I(p.Add(a, u(d)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 48, 4)))
	cF = m.T0[cE].(func(*base.Module, i, i, i, i) i)(m, d, t, cB, cC)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto d
f:
	s = al*12 + 17904752
	goto W
S:
	ao = 17905172
	goto T
U:
	ap = ao
	goto V
Z:
	cH = *I(p.Add(a, u(d)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 24, 4)))
	cJ = m.T0[cI].(func(*base.Module, i) i)(m, d)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto d
X:
	t = cz
	goto Y
K:
	cP = *I(p.Add(a, u(d)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 24, 4)))
	cR = m.T0[cQ].(func(*base.Module, i) i)(m, d)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto L
M:
	cZ = *I(p.Add(a, u(d)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 24, 4)))
	c1 = m.T0[c0].(func(*base.Module, i) i)(m, d)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto N
O:
	c9 = *I(p.Add(a, u(d)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 24, 4)))
	db = m.T0[da].(func(*base.Module, i) i)(m, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn27056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var O, aF, b, g, aG, P, Q, e, R, aH, aI, aJ, aK, aL, aM, aN i
	var aO, T, aP, aQ, aR, aS, aT, aU, U, V, aV, h, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, z, a6, a7, a8, l, a9, A, ba, bb, r i
	var bc, W, bd, c, be, bf, X, C, Y, bg, bh, Z, bi, bj, D, bk i
	var bl, bm, aa, bn, bo, bp, bq, s, ab, br, ac, t, E, bs, ad, ae i
	var F, bt, bu, bv, af, bw, bx, G, by, bz, bA, ag, ah, bB, ai, bC i
	var bD, bE, bF, bG, aj, bH, bI, bJ, bK, bL, bM, bN, bO, ak, bP, bQ i
	var bR, bS, bT, bU, al, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 i
	var b6, n, b7, b8, o, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, am, an, cm, cn, co, cp, cq, cr, cs, ao, f, ct, cu, ap i
	var aq, cv, cw, ar, cx, cy, q, cz, H, as, cA, cB, at, cC, cD, w i
	var cE, au, cF, d, cG, av, K, aw, cH, cI, ax, cJ, cK, L, cL, cM i
	var cN, ay, cO, cP, cQ, cR, x, az, cS, aA, y, N, cT, cU, aB, aC i
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aD, c8, c9 i
	var aE, da, db, dc, dd j
	_, _, _, _ = bd, br, cF, cS
	O = 0
	aF = m.G0
	b = aF - 144
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 4))) = O
	aE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8))) = aE
	g = O
m:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 4)))
	if u(aG) <= u(g) {
		goto n
	}
	P = l2 + 112
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = e
	if e == 0 {
		goto p
	}
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+g<<3)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 112, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 32, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i) i)(m, R, aI, aJ)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		P = Q
		goto o
	}
p:
	Fn27059(m, b+120, b+140)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 36, 4)))
	if T == 3 {
		goto q
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 40, 4)))
	if aP != 3 {
		goto f
	}
q:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if aQ&1 == 0 {
		goto f
	}
	aR = *I(p.Add(a, v(u(l8))+12))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+g<<3)), 0, 4)))
	aT = *I(p.Add(a, u(l8)))
	*I(p.Add(a, v(u(b))+20)) = aT
	*I(p.Add(a, v(u(b))+16)) = aS
	Fn52178(m, 1830, 0, b+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	aD = 1
r:
	c8 = *I(p.Add(a, v(u(b))+124))
	if -1 < c8 {
		goto s
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn9058(m, c9)
	a = m.M
s:
	m.G0 = b + 144
	return aD
c:
	aD = 0
	goto r
a:
	c5 = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	if -1 < c6 {
		goto t
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	Fn9058(m, c7)
	a = m.M
t:
	{
		m.ExcTag = u(c5)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	return 0
n:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	z = Fn27060(m, a5, l2, l5, l6, l8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if z != 0 {
		goto u
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 316, 4)))
	l = m.T0[a8].(func(*base.Module, i) i)(m, l7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ba = *I(p.Add(a, u(l7)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 316, 4)))
	r = m.T0[bb].(func(*base.Module, i) i)(m, l7)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bd = base.B2i32(l != r)
	if l != r {
		goto v
	}
	if A == W {
		E = A
		goto g
	}
v:
	c = A
h:
	be = *I(p.Add(a, u(l8)))
	bf = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if C != 0 {
		goto w
	}
	Y = bf
x:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+-48)), 0, 4)))
	Z = Y + bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 20, 4)))
	D = m.T0[bj].(func(*base.Module, i) i)(m, Z)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if bm < 0 {
		goto y
	}
	aa = D
z:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 112, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 32, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i) i)(m, X, be, aa)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		E = c
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ab = c + 4
	br = base.B2i32(c == s)
	if c == s {
		goto A
	}
	ac = ab
B:
	if c == s {
		goto C
	}
	t = ab
D:
	if l != r {
		c = t
		goto h
	}
	if ac != W {
		c = t
		goto h
	}
	E = t
g:
	bs = *I(p.Add(a, v(u(l1))+144))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ad != 0 {
		goto E
	}
	ae = 0
F:
	F = Fn27039(m, bs, l7, ae)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if F != 0 {
		goto G
	}
	ah = 1017475
H:
	*I(p.Add(a, v(u(b))+32)) = ah
	Fn52178(m, 1553, 0, b+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
f:
	switch T + -3 {
	case 0, 2:
		goto I
	default:
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 40, 4)))
	if 5 < u(U) {
		goto d
	}
	if i(1)<<(uint(U)%32)&44 == 0 {
		goto d
	}
I:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	h = V
J:
	if h == V+aV<<2 {
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aY = Fn27193(m, aW, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto K
	}
	a0 = *I(p.Add(a, v(u(e))+4))
	a1 = *I(p.Add(a, u(h)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a3 = *I(p.Add(a, u(l8)))
	*I(p.Add(a, v(u(b))+8)) = a3
	*I(p.Add(a, v(u(b))+4)) = a2
	*I(p.Add(a, u(b))) = a0
	Fn52178(m, 3823, 0, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
d:
	g = g + 1
	goto m
K:
	h = h + 4
	goto J
u:
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 20, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 112, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 32, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i, i) i)(m, ai, bC, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto i
	}
	aj = *I(p.Add(a, k[4]))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 28, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 112, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 32, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, i, i) i)(m, aj, bH, l4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto i
	}
	bM = Fn27061(m, l0, l1, l2, l5, l6, z, l7, l8, b+120)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto b
	}
	goto c
w:
	Y = C + 32
	goto x
y:
	aa = bl
	goto z
A:
	ac = s
	goto B
C:
	t = c
	goto D
E:
	ae = ad + 32
	goto F
G:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu+-48)), 0, 4)))
	af = F + bv
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 20, 4)))
	G = m.T0[bx].(func(*base.Module, i) i)(m, af)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if bA < 0 {
		goto L
	}
	ag = G
M:
	ah = ag
	goto H
L:
	ag = bz
	goto M
i:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 4)))
	if bO == 0 {
		goto e
	}
	ak = *I(p.Add(a, k[4]))
	bP = *I(p.Add(a, v(u(l8))+20))
	bQ = *I(p.Add(a, v(u(l2))+176))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 112, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 32, 4)))
	bT = m.T0[bS].(func(*base.Module, i, i, i) i)(m, ak, bP, bQ)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto e
	}
	al = *I(p.Add(a, k[4]))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 28, 4)))
	bW = *I(p.Add(a, v(u(l2))+184))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 112, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 32, 4)))
	bZ = m.T0[bY].(func(*base.Module, i, i, i) i)(m, al, bV, bW)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto e
	}
	b1 = Fn27061(m, l0, l1, l2, l5, l6, z, 0, l8, b+120)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto b
	}
	goto c
e:
	b3 = *I(p.Add(a, v(u(l1))+144))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 372, 4)))
	if b4 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+116)) = 0
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	b6 = *I(p.Add(a, v(u(l8))+20))
	n = Fn11138(m, b+88, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 28, 4)))
	o = Fn11138(m, b+64, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto j
	}
	ca = Fn46957(m, b5, n, o, b+116)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto N
	}
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ci {
		goto O
	}
	cj = *I(p.Add(a, u(o)))
	Fn9058(m, cj)
	a = m.M
O:
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ck {
		goto P
	}
	cl = *I(p.Add(a, u(n)))
	Fn9058(m, cl)
	a = m.M
P:
	if ca != 0 {
		goto b
	}
	am = 0
	*I(p.Add(a, v(u(b))+112)) = am
	an = *I(p.Add(a, v(u(b))+116))
	if an == am {
		goto c
	}
	cm = Fn46337(m, l0, an, b+112)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto b
	}
	co = *I(p.Add(a, v(u(b))+116))
	if co == 0 {
		goto c
	}
	cp = *I(p.Add(a, v(u(l1))+144))
	cq = *I(p.Add(a, v(u(b))+112))
	if cp != cq {
		goto c
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	cs = *I(p.Add(a, v(u(b))+124))
	if cs < 0 {
		goto Q
	}
	ao = b + 128
R:
	f = 0
S:
	ct = *I(p.Add(a, v(u(l8))+8))
	if u(ct) <= u(f) {
		goto c
	}
	cu = *I(p.Add(a, v(u(l8))+16))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(cu+f<<3)), 0, 4)))
	aq = *I(p.Add(a, v(u(b))+116))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv+-148)), 0, 4)))
	ar = aq + cw
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 112, 4)))
	q = m.T0[cy].(func(*base.Module, i) i)(m, ar)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	as = *I(p.Add(a, v(u(b))+116))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA+-148)), 0, 4)))
	at = as + cB
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 112, 4)))
	w = m.T0[cD].(func(*base.Module, i) i)(m, at)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	cF = base.B2i32(q != w)
	if q != w {
		goto T
	}
	if H == au {
		N = H
		goto k
	}
T:
	d = H
l:
	cG = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if K != 0 {
		goto U
	}
	aw = cG
V:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH+-48)), 0, 4)))
	ax = aw + cI
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 20, 4)))
	L = m.T0[cK].(func(*base.Module, i) i)(m, ax)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cN = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	if cN < 0 {
		goto W
	}
	ay = L
X:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 112, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 32, 4)))
	cQ = m.T0[cP].(func(*base.Module, i, i, i) i)(m, av, ay, ap)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		N = d
		goto k
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	az = d + 4
	cS = base.B2i32(d == x)
	if d == x {
		goto Y
	}
	aA = az
Z:
	if d == x {
		goto aa
	}
	y = az
ab:
	if q != w {
		d = y
		goto l
	}
	if aA != au {
		d = y
		goto l
	}
	N = y
k:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(ao+f<<2)), 0, 4)))
	Fn27062(m, b+88, cT)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if aB != 0 {
		goto ac
	}
	aC = 0
ad:
	cV = Fn27063(m, b+64, aC)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto b
	}
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	cX = *I(p.Add(a, v(u(l1))+144))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 372, 4)))
	cZ = m.T0[cY].(func(*base.Module, i, i, i) i)(m, b+88, b+64, base.B2i32(dc&67108864 == 0))
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		goto ae
	}
	c1 = *I(p.Add(a, v(u(l8))+12))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1+f<<3)), 0, 4)))
	c3 = *I(p.Add(a, u(l8)))
	*I(p.Add(a, v(u(b))+56)) = c3
	*I(p.Add(a, v(u(b))+52)) = ap
	*I(p.Add(a, v(u(b))+48)) = c2
	Fn52178(m, 3780, 0, b+48)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
j:
	cf = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cg {
		goto af
	}
	ch = *I(p.Add(a, u(n)))
	Fn9058(m, ch)
	a = m.M
af:
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto a
N:
	cc = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cd = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cd {
		goto ag
	}
	ce = *I(p.Add(a, u(o)))
	Fn9058(m, ce)
	a = m.M
ag:
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto j
Q:
	ao = cr
	goto R
U:
	aw = K + 32
	goto V
W:
	ay = cM
	goto X
Y:
	aA = x
	goto Z
aa:
	y = d
	goto ab
ac:
	aC = aB + 32
	goto ad
ae:
	f = f + 1
	goto S
}
func Fn35227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, J, K, L, c, N, O i
	var P, Q, R, S, T, U, d, V, W, X, Y, Z, aa, ab, ac, e i
	var ad, ae, af, ag, ah, ai, aj, ak, f, al, am, an, ao, ap, aq, ar i
	var as, g, at, au, av, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF i
	var aG, aH, aI, k, aJ, aK, aL, aM, l, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, n, aZ, a0, a1, a2, a3, a4, a5, a6, o, a7 i
	var a8, a9, ba, bb, bc, bd, be, q, bf, bg, bh, bi, bj, bk, bl, bm i
	var r, bn, bo, bp, bq, br, bs, bt, bu, s, bv, bw, bx, by, bz, bA i
	var bB, bC, t, bD, bE, bF, bG, bH, bI, bJ, bK, bL, w, bM, bN, bO i
	var bP, x, bQ, bR, bS, bT, y, bU, bV, bW, bX, bY, bZ, b0, b1, b2 i
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce i
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu j
	var cv j
	b = m.G0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	switch B {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	y = Fn9036(m, 20)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn29284(m, y, l1, l2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto e
	}
	Fn9040(m, y, 10755152, 16196)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9040(m, c, 10755152, 16196)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn9040(m, d, 10755152, 16196)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9040(m, e, 10755152, 16196)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9040(m, f, 10755152, 16196)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9040(m, g, 10755152, 16196)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn9040(m, h, 10755152, 16196)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn9040(m, k, 10755152, 16196)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn9040(m, l, 10755152, 16196)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9040(m, n, 10755152, 16196)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9040(m, o, 10755152, 16196)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn9040(m, q, 10755152, 16196)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn9040(m, r, 10755152, 16196)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn9040(m, s, 10755152, 16196)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn9040(m, t, 10755152, 16196)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn9040(m, w, 10755152, 16196)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn9040(m, x, 10755152, 16196)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	x = Fn9036(m, 20)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn29284(m, x, l1, l2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto w
	}
	goto u
x:
	w = Fn9036(m, 20)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn29284(m, w, l1, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto y
	}
	goto t
b:
	Fn35228(m, l1, l2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 12, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	switch aT + -1 {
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
	case 6:
		goto F
	default:
		goto v
	}
c:
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch F + -1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	default:
	}
	l = Fn9036(m, 20)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn29284(m, l, l1, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto N
	}
	goto m
a:
	return 0
L:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	switch aH + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	k = Fn9036(m, 20)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn29284(m, k, l1, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto O
	}
	goto l
K:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	switch az + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	h = Fn9036(m, 20)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn29284(m, h, l1, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto P
	}
	goto k
J:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	switch ar + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	g = Fn9036(m, 20)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn29284(m, g, l1, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto Q
	}
	goto j
M:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	switch aj + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	f = Fn9036(m, 20)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn29284(m, f, l1, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto R
	}
	goto i
I:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	switch ab + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	e = Fn9036(m, 20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn29284(m, e, l1, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto S
	}
	goto h
H:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	switch T + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	d = Fn9036(m, 20)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn29284(m, d, l1, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto T
	}
	goto g
G:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch K + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	c = Fn9036(m, 20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn29284(m, c, l1, l2)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto f
	}
	P = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
	goto a
T:
	X = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto a
S:
	af = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
R:
	an = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto a
Q:
	av = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto a
P:
	aD = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, h)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
O:
	aL = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, k)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
N:
	aP = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, l)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
E:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 12, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	switch bJ + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
		goto x
	}
D:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 12, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	switch bB + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	t = Fn9036(m, 20)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn29284(m, t, l1, l2)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto U
	}
	goto s
C:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 12, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	switch bt + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	s = Fn9036(m, 20)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn29284(m, s, l1, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto V
	}
	goto r
F:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	switch bl + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	r = Fn9036(m, 20)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn29284(m, r, l1, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto W
	}
	goto q
B:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 12, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	switch bd + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	q = Fn9036(m, 20)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn29284(m, q, l1, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto X
	}
	goto p
A:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 12, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	switch a5 + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	o = Fn9036(m, 20)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn29284(m, o, l1, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto Y
	}
	goto o
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	switch aX + -1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto b
	default:
	}
	n = Fn9036(m, 20)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn29284(m, n, l1, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		goto n
	}
	a1 = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, n)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
Y:
	a9 = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, o)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto a
X:
	bh = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, q)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
W:
	bp = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, r)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto a
V:
	bx = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, s)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
U:
	bF = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, t)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto a
y:
	bO = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, w)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
w:
	bS = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, x)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
e:
	bW = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, y)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn45351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, c, av, e, aw, ax, ay, az, O, P, Q, aA, aB, y, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, R i
	var T, aT, aU, V, W, o, X, aV, aW, aX, aY, aZ, Y, k, a0, a1 i
	var Z, aa, a2, a3, a4, ab, ac, z, a5, ad, a6, a7, a8, a9, q, w i
	var ba, bb, bc, bd, ae, l, be, bf, af, ag, bg, bh, bi, ah, ai, A i
	var bj, aj, bk, bl, bm, bn, bo, bp, bq, br, n, ak, bs, C, bt, bu i
	var D, al, r, x, bv, bw, am, an, s, E, F, d, bx, ao, by, G i
	var ap, bz, aq, bA, bB, bC, bD, bE, f, bF, bG, bH, bI, bJ, bK, bL i
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, g, t, bX, bY, bZ i
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf i
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, K, ct, cu i
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, ar, cJ i
	var cK, cL, cM, cN, cO, cP, cQ, cR, as, cS, cT, cU, L, cV, cW i
	var cX, cY, cZ, c0, c1, c2, at, c3, c4, N, c5, c6, c7, c8, c9, da j
	var db j
	_, _, _, _, _ = b3, cM, cQ, cS, cV
	au = m.G0
	c = au - 3408
	m.G0 = c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = Fn45978(m, c+3324, l0+8, l0+36, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+4))
	ay = Fn45984(m, e, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	O = 1
	if ay != 0 {
		L = O
		goto h
	}
	P = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if Q == P {
		y = P
		goto n
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q+aA*1200)), 100, 4)))
	y = aB
n:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if aE < 0 {
		goto o
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3320)), 0, 4))) = aF
	cX = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 3312, 8))) = cX
p:
	aJ = Fn45981(m, e, aD, c+3312, 15060140)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto q
	}
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 3323, 1))))
	if -1 < aP {
		goto r
	}
	aQ = *I(p.Add(a, v(u(c))+3312))
	aR = *I(p.Add(a, v(u(c))+3320))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
r:
	if aJ != 0 {
		L = O
		goto h
	}
	*I(p.Add(a, v(u(c))+3308)) = 1
	aS = 0
	*H(p.Add(a, v(u(c))+232)) = h(aS)
	*J(p.Add(a, v(u(c))+224)) = 4294967296
	R = 0
	T = 1
	aT = Fn45975(m, c+224, y, R, T, T, R)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT != 0 {
		goto s
	}
	V = c + 44
	W = c + 32
	o = c + 192
t:
	*I(p.Add(a, v(u(c))+192)) = 0
	base.MemoryFill(m, c+152, i(0), i(36))
	X = 1
	*B(p.Add(a, v(u(c))+216)) = b(X)
	*B(p.Add(a, v(u(c))+196)) = b(X)
	aV = *I(p.Add(a, v(u(e))+12))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV+aW*1200)), 100, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 48, 4)))
	*I(p.Add(a, v(u(c))+20)) = aY
	*I(p.Add(a, v(u(c))+64)) = e
	*I(p.Add(a, v(u(c))+68)) = c + 20
	cZ = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = cZ
	Fn45352(m, c+152, c+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto i
	}
	Y = 0
	*I(p.Add(a, v(u(c))+148)) = Y
	*I(p.Add(a, v(u(c))+144)) = Y
	k = c + 112
	a0 = 11015792
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 1))))
	if a1 != 1 {
		goto u
	}
	Z = *I(p.Add(a, u(o)))
	aa = Fn28902(m, Z+8, a0)
	a = m.M
	if aa != Z+12 {
		goto v
	}
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 1))) = b(a2)
	*I(p.Add(a, u(k))) = 0
	z = c + 116
w:
	a5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(a5)
	ad = z
x:
	a6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(a6)
y:
	q = *I(p.Add(a, v(u(c))+112))
	w = i(*B(p.Add(a, v(u(c))+136)))
	if w != 1 {
		goto j
	}
	if q != 0 {
		goto j
	}
	ba = Fn28892(m, c+112)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		g = 0
		t = 1
		goto c
	}
	if ba == 14 {
		goto k
	}
j:
	bc = Fn28892(m, c+112)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		g = q
		t = w
		goto c
	}
	if bc != 2 {
		goto k
	}
	if w != 0 {
		goto z
	}
	ae = c + 112
A:
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*U(p.Add(a, v(u(c))+148)) = u(c0)
k:
	l = c + 64
	be = 11015800
	bf = i(*B(p.Add(a, v(u(o))+24)))
	if bf != 1 {
		goto B
	}
	af = *I(p.Add(a, u(o)))
	ag = Fn28902(m, af+8, be)
	a = m.M
	if ag != af+12 {
		goto C
	}
	bg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 1))) = b(bg)
	*I(p.Add(a, u(l))) = 0
	A = c + 68
D:
	bj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bj)
	aj = A
E:
	bk = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(bk)
F:
	if w == 0 {
		goto e
	}
	bo = i(*B(p.Add(a, v(u(c))+116)))
	if bo&1 != 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i))(m, q)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
e:
	n = i(*B(p.Add(a, v(u(c))+88)))
	*B(p.Add(a, v(u(c))+136)) = b(n)
	if n != 0 {
		goto G
	}
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(c+78)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+126)), 0, 8))) = c1
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = c2
	at = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+112)) = at
	ak = base.I32_wrap_i64(at)
	r = ak
	x = base.B2i32(ak == 0)
l:
	bv = Fn28892(m, c+112)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		g = r
		t = n
		goto c
	}
	am = n ^ 1
	if bv != 2 {
		s = r
		E = x
		F = am
		goto m
	}
	if n != 0 {
		goto H
	}
	an = c + 112
I:
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*U(p.Add(a, v(u(c))+144)) = u(c3)
	s = r
	E = x
	F = am
m:
	d = Fn45353(m, c+20, c+152, c+164, c+176, c+148, c+144)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		g = s
		t = n
		goto c
	}
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	N = 0
	*J(p.Add(a, u(d))) = N
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(W))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 8))) = c5
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = c6
	*J(p.Add(a, u(V))) = N
	ao = d + 8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = by
	G = 0
	*I(p.Add(a, u(ao))) = G
	ap = c + 40
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = bz
	aq = c + 52
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = bA
	*I(p.Add(a, u(aq))) = G
	*J(p.Add(a, v(u(c))+64)) = c4
	bB = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+100)) = bB
	bC = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+104)) = bC
	Fn45354(m, l2, c+64)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto J
	}
	b5 = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < b5 {
		goto K
	}
	b6 = *I(p.Add(a, v(u(c))+88))
	b7 = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
K:
	b8 = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < b8 {
		goto L
	}
	b9 = *I(p.Add(a, v(u(c))+76))
	ca = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
L:
	cb = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < cb {
		goto M
	}
	cc = *I(p.Add(a, v(u(c))+64))
	cd = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
M:
	ce = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < ce {
		goto N
	}
	cf = *I(p.Add(a, v(u(c))+44))
	cg = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
N:
	ch = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ch {
		goto O
	}
	ci = *I(p.Add(a, v(u(c))+32))
	cj = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
O:
	ck = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < ck {
		goto P
	}
	cl = *I(p.Add(a, u(d)))
	cm = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, cl, cm&2147483647)
	a = m.M
P:
	cn = i(*B(p.Add(a, v(u(c))+116)))
	if (F|cn|E)&1 != 0 {
		goto Q
	}
	co = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 4, 4)))
	m.T0[cp].(func(*base.Module, i))(m, s)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
Q:
	cr = i(*B(p.Add(a, v(u(c))+216)))
	if cr != 1 {
		goto f
	}
	cs = i(*B(p.Add(a, v(u(c))+196)))
	if cs&1 != 0 {
		goto f
	}
	K = *I(p.Add(a, v(u(c))+192))
	if K == 0 {
		goto f
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 4, 4)))
	m.T0[cu].(func(*base.Module, i))(m, K)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
f:
	cw = i(*S(p.Add(a, v(u(c))+187)))
	if -1 < cw {
		goto R
	}
	cx = *I(p.Add(a, v(u(c))+176))
	cy = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
R:
	cz = i(*S(p.Add(a, v(u(c))+175)))
	if -1 < cz {
		goto S
	}
	cA = *I(p.Add(a, v(u(c))+164))
	cB = *I(p.Add(a, v(u(c))+172))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
S:
	cC = i(*S(p.Add(a, v(u(c))+163)))
	if -1 < cC {
		goto T
	}
	cD = *I(p.Add(a, v(u(c))+152))
	cE = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, cD, cE&2147483647)
	a = m.M
T:
	cF = Fn45977(m, c+224)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	if cF == 0 {
		goto t
	}
s:
	cH = Fn45976(m, c+224)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if cH != 0 {
		as = 1
		goto U
	}
	ar = 0
	cJ = Fn45980(m, e, ar, ar)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	as = cJ
U:
	cS = Fn45976(m, c+224)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto V
	}
	L = as
h:
	cV = Fn45979(m, e)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.G0 = c + 3408
	return L
d:
	cP = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cQ = Fn45979(m, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	{
		m.ExcTag = u(cP)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
a:
	return 0
o:
	aG = *I(p.Add(a, u(l1)))
	aH = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, c+3312, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	goto p
q:
	aL = i(m.ExcTag)
	cY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 3323, 1))))
	if -1 < aM {
		goto W
	}
	aN = *I(p.Add(a, v(u(c))+3312))
	aO = *I(p.Add(a, v(u(c))+3320))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
W:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(cY)
		m.ExcPending = 1
	}
	goto d
b:
	cL = i(m.ExcTag)
	da = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cM = Fn45976(m, c+224)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto X
	}
	{
		m.ExcTag = u(cL)
		m.ExcVals[0] = v(da)
		m.ExcPending = 1
	}
	goto d
i:
	b2 = i(m.ExcTag)
	c9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = Fn45312(m, c+152)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(c9)
		m.ExcPending = 1
	}
	goto b
u:
	a7 = *I(p.Add(a, base.MemoryEA(m, 11015792, 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, 11015792, 4, 4)))
	Fn28800(m, k, o, a7, a8)
	a = m.M
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 1))) = b(a9)
	goto y
v:
	a3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 1))) = b(a3)
	a4 = 0
	*B(p.Add(a, v(u(k))+4)) = b(a4)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	*I(p.Add(a, u(k))) = ab
	ac = c + 116
	if ab != 0 {
		ad = ac
		goto x
	}
	z = ac
	goto w
c:
	bX = i(m.ExcTag)
	c8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if t == 0 {
		goto g
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))))
	if bY&1 != 0 {
		goto g
	}
	if g == 0 {
		goto g
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	m.T0[b0].(func(*base.Module, i))(m, g)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
g:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(c8)
		m.ExcPending = 1
	}
	goto i
z:
	ae = q + 8
	goto A
B:
	bl = *I(p.Add(a, base.MemoryEA(m, 11015800, 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, 11015800, 4, 4)))
	Fn28800(m, l, o, bl, bm)
	a = m.M
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 1))) = b(bn)
	goto F
C:
	bh = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 1))) = b(bh)
	bi = 0
	*B(p.Add(a, v(u(l))+4)) = b(bi)
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 28, 4)))
	*I(p.Add(a, u(l))) = ah
	ai = c + 68
	if ah != 0 {
		aj = ai
		goto E
	}
	A = ai
	goto D
G:
	bs = i(*B(p.Add(a, v(u(c))+68)))
	*B(p.Add(a, v(u(c))+116)) = b(bs)
	C = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+112)) = C
	if C != 0 {
		r = C
		x = 0
		goto l
	}
	bt = Fn28892(m, c+112)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		g = 0
		t = 1
		goto c
	}
	D = 0
	al = 1
	if bt == 14 {
		s = D
		E = al
		F = D
		goto m
	}
	r = D
	x = al
	goto l
H:
	an = r + 8
	goto I
J:
	bE = i(m.ExcTag)
	c7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 64
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	if -1 < bF {
		goto Y
	}
	bG = *I(p.Add(a, v(u(f))+24))
	bH = *I(p.Add(a, v(u(f))+32))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
Y:
	bI = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < bI {
		goto Z
	}
	bJ = *I(p.Add(a, v(u(f))+12))
	bK = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
Z:
	bL = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < bL {
		goto aa
	}
	bM = *I(p.Add(a, u(f)))
	bN = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
aa:
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bO {
		goto ab
	}
	bP = *I(p.Add(a, v(u(d))+24))
	bQ = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
ab:
	bR = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bR {
		goto ac
	}
	bS = *I(p.Add(a, v(u(d))+12))
	bT = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
ac:
	bU = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bU {
		goto ad
	}
	bV = *I(p.Add(a, u(d)))
	bW = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(c7)
		m.ExcPending = 1
	}
	g = s
	t = n
	goto c
X:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, b, c, ax, ay, az, aA, aB, Y, aC, aD, aE, aF, aG, aH, n i
	var aI, Z, aJ, aa, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, o, aX, ab, aY, ac, aZ, a0, d, a1, a2, t, ad, a3, w, ae i
	var f, af, x, a4, a5, a6, ag, h, a7, y, z, a8, a9, A, ah, q i
	var ai, C, aj, D, ba, E, F, bb, G, H, bc, bd, be, ak, bf, bg i
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, e i
	var bw, bx, K, al, by, L, am, g, an, N, bz, bA, bB, ao, l, bC i
	var O, P, bD, bE, Q, ap, r, aq, R, ar, T, bF, U, V, bG, W i
	var X, bH, bI, bJ, as, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, at, au, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, ce, cf, s, av, cg, ch, ci, cj, ck, cl, cm i
	var cn, co, cp i
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aI, aO, aX, aZ, bf, bm, br, bK, bR, bW, cb, cm, co
	aw = m.G0
	b = aw - 208
	m.G0 = b
	c = Fn15194(m, b+56)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 50, 1))))
	if ay != 0 {
		goto o
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 157, 1))))
	if az != 1 {
		s = 0
		goto c
	}
	aA = Fn9639(m, c+8, 1520001, 11)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Y = l0 + 36
	aC = i(*S(p.Add(a, v(u(l0))+47)))
	if aC < 0 {
		goto p
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = aD
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = cq
q:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	aI = base.B2i32(n < 0)
	if n < 0 {
		goto r
	}
	Z = b + 40
s:
	aJ = *I(p.Add(a, v(u(b))+44))
	if n < 0 {
		goto t
	}
	aa = n
u:
	aK = Fn9639(m, aA, Z, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	aM = Fn9639(m, aK, 1540767, 18)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	cr = *J(p.Add(a, v(u(l0))+8))
	aO = Fn8127(m, aM, cr)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
	bt = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < bt {
		goto v
	}
	bu = *I(p.Add(a, v(u(b))+40))
	bv = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
v:
	e = Fn9626(m, b+40)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = 0
	al = Fn64572(m, bx, 65536, K, K)
	a = m.M
	if al == K {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 3
w:
	by = *I(p.Add(a, u(e)))
	L = 0
	am = Fn64572(m, by, 2, L, L)
	a = m.M
	if am == L {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 15128
x:
	g = 47
y:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[5]))), 0, 1))))
	if an == 47 {
		goto g
	}
	if an == 92 {
		goto g
	}
	g = g + -1
	goto y
b:
	return 0
c:
	av = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = av
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(av+-12)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+cg)), 0, 4))) = ch
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9686584
	ci = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = ci
	cj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < cj {
		goto z
	}
	ck = *I(p.Add(a, v(u(c))+44))
	cl = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
z:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	cm = Fn8423(m, c+16)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	co = Fn8075(m, c+64)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	m.G0 = b + 208
	return s
A:
	cd = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < cd {
		s = au
		goto c
	}
	ce = *I(p.Add(a, v(u(b))+40))
	cf = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
	s = au
	goto c
a:
	ca = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cb = Fn15197(m, c)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	{
		m.ExcTag = u(ca)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto b
o:
	aU = Fn9639(m, c+8, 1540106, 34)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 63, 1))))
	aX = base.B2i32(o < 0)
	if o < 0 {
		goto B
	}
	ab = l0 + 52
C:
	aY = *I(p.Add(a, v(u(l0))+56))
	if o < 0 {
		goto D
	}
	ac = o
E:
	aZ = Fn9639(m, aU, ab, ac)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	d = Fn9626(m, b+40)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	ad = Fn64572(m, a2, 65536, t, t)
	a = m.M
	if ad == t {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 3
F:
	a3 = *I(p.Add(a, u(d)))
	w = 0
	ae = Fn64572(m, a3, 2, w, w)
	a = m.M
	if ae == w {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 15128
G:
	f = 47
H:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[5]))), 0, 1))))
	if af == 47 {
		goto h
	}
	if af == 92 {
		goto h
	}
	f = f + -1
	goto H
p:
	aE = *I(p.Add(a, v(u(l0))+36))
	aF = *I(p.Add(a, v(u(l0))+40))
	Fn7948(m, b+40, aE, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto q
d:
	aQ = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < aR {
		goto I
	}
	aS = *I(p.Add(a, v(u(b))+40))
	aT = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto a
r:
	Z = aH
	goto s
t:
	aa = aJ
	goto u
B:
	ab = aW
	goto C
D:
	ac = aY
	goto E
h:
	x = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&549758042112 == 0 {
		h = x
		goto e
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[6]))), 0, 1))))
	if a4 != 112 {
		h = x
		goto e
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[7]))), 0, 1))))
	if a5 != 108 {
		h = x
		goto e
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 1))))
	if a6 == 95 {
		goto J
	}
	ag = 0
K:
	h = ag
e:
	if h == 0 {
		goto i
	}
	a7 = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, a7, 512, y, y)
	a = m.M
	if z == y {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = h
	a8 = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = a8
i:
	a9 = *I(p.Add(a, u(d)))
	A = 0
	ah = Fn64572(m, a9, 128, A, A)
	a = m.M
	if ah == A {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 49
L:
	q = 43
M:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[8]))), 0, 1))))
	if ai == 47 {
		goto j
	}
	if ai == 92 {
		goto j
	}
	C = -1
	aj = q + C
	if aj != C {
		q = aj
		goto M
	}
	D = C
N:
	ba = *I(p.Add(a, u(d)))
	E = 0
	F = Fn64572(m, ba, 64, E, E)
	a = m.M
	if F == E {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 42 - D
	*I(p.Add(a, u(F))) = D + 507772
O:
	bb = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, bb, 256, G, G)
	a = m.M
	if H == G {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 12
	*I(p.Add(a, u(H))) = 342551
P:
	Fn15195(m, b+28, c+12, b+207)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto k
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if be < 0 {
		goto Q
	}
	ak = b + 28
R:
	*I(p.Add(a, u(b))) = ak
	bf = Fn9627(m, d, 15128, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto S
	}
	bo = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < bo {
		goto T
	}
	bp = *I(p.Add(a, v(u(b))+28))
	bq = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
T:
	br = Fn9629(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	s = 0
	goto c
J:
	ag = 305676
	goto K
k:
	bl = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = Fn9629(m, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
j:
	D = q
	goto N
Q:
	ak = bd
	goto R
S:
	bh = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < bi {
		goto U
	}
	bj = *I(p.Add(a, v(u(b))+28))
	bk = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto k
g:
	N = 0
	if j(1)<<(uint(base.I64_extend_i32_u(g+-3))%64)&549758042112 == 0 {
		l = N
		goto f
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[6]))), 0, 1))))
	if bz != 112 {
		l = N
		goto f
	}
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 1))))
	if bA != 108 {
		l = N
		goto f
	}
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 1))))
	if bB == 95 {
		goto V
	}
	ao = 0
W:
	l = ao
f:
	if l == 0 {
		goto l
	}
	bC = *I(p.Add(a, u(e)))
	O = 0
	P = Fn64572(m, bC, 512, O, O)
	a = m.M
	if P == O {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = l
	bD = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = bD
l:
	bE = *I(p.Add(a, u(e)))
	Q = 0
	ap = Fn64572(m, bE, 128, Q, Q)
	a = m.M
	if ap == Q {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 43
X:
	r = 43
Y:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[8]))), 0, 1))))
	if aq == 47 {
		goto m
	}
	if aq == 92 {
		goto m
	}
	R = -1
	ar = r + R
	if ar != R {
		r = ar
		goto Y
	}
	T = R
Z:
	bF = *I(p.Add(a, u(e)))
	U = 0
	V = Fn64572(m, bF, 64, U, U)
	a = m.M
	if V == U {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 42 - T
	*I(p.Add(a, u(V))) = T + 507772
aa:
	bG = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, bG, 256, W, W)
	a = m.M
	if X == W {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 12
	*I(p.Add(a, u(X))) = 342551
ab:
	Fn15195(m, b+28, c+12, b+207)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto n
	}
	bI = *I(p.Add(a, v(u(b))+28))
	bJ = i(*S(p.Add(a, v(u(b))+39)))
	if bJ < 0 {
		goto ac
	}
	as = b + 28
ad:
	*I(p.Add(a, v(u(b))+16)) = as
	bK = Fn9627(m, e, 15128, b+16)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto ae
	}
	bT = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < bT {
		goto af
	}
	bU = *I(p.Add(a, v(u(b))+28))
	bV = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
af:
	bW = Fn9629(m, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = i(*S(p.Add(a, v(u(l0))+47)))
	if bY < 0 {
		goto ag
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = bZ
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = cx
ah:
	b3 = *I(p.Add(a, v(u(b))+40))
	b4 = i(*S(p.Add(a, v(u(b))+51)))
	if b4 < 0 {
		goto ai
	}
	at = b + 40
aj:
	cy = *J(p.Add(a, v(u(l0))+8))
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8)))
	au = Fn43736(m, l1, at, cy, cz, 0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto ak
	}
	goto A
V:
	ao = 305676
	goto W
n:
	bQ = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bR = Fn9629(m, e)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
m:
	T = r
	goto Z
ac:
	as = bI
	goto ad
ae:
	bM = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < bN {
		goto al
	}
	bO = *I(p.Add(a, v(u(b))+28))
	bP = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
al:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto n
ag:
	b0 = *I(p.Add(a, v(u(l0))+36))
	b1 = *I(p.Add(a, v(u(l0))+40))
	Fn7948(m, b+40, b0, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto ah
ak:
	b6 = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < b7 {
		goto am
	}
	b8 = *I(p.Add(a, v(u(b))+40))
	b9 = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
am:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
ai:
	at = b3
	goto aj
}
func Fn45818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var by, c, bz, bA, D, bB, bC, bD, bE, t, bF, aC, bG, bH, aD, bI i
	var bJ, aE, aF, aG, E, bK, q, bL, bM, l, bN, aH, bO, bP, aI, aJ i
	var bQ, bR, bS, bT, bU, bV, aK, bW, bX, bY, bZ, b0, b1, aL, b2, b3 i
	var b4, F, b5, b6, b7, b8, b9, aM, aN, ca, cb, cc, aO, cd, G, ce i
	var w, aP, K, aQ, cf, L, aR, N, cg, ch, aS, aT, ci, cj, ck, cl i
	var O, P, x, aU, Q, cm, aV, cn, aW, aX, co, cp, cq, cr, aY, cs i
	var d, ct, cu, R, aZ, cv, T, a0, f, a1, V, cw, cx, cy, a2, n i
	var cz, W, X, cA, cB, Y, a3, y, a4, Z, a5, aa, cC, ab, ac, cD i
	var ad, ae, cE, a6, cF, af, cG, z, a7, ag, a8, cH, ah, a9, ai, cI i
	var cJ, cK, cL, cM, cN, ba, cO, cP, cQ, cR, cS, cT, cU, bb, cV, cW i
	var cX, cY, cZ, c0, bc, c1, c2, c3, aj, c4, c5, c6, c7, c8, c9, e i
	var da, db, ak, bd, dc, al, be, g, bf, am, dd, de, df, bg, o, dg i
	var an, ao, dh, di, ap, bh, A, bi, aq, bj, ar, dj, as, at, dk, au i
	var av, dl, dm, dn, do, dp, dq, dr, bk i
	var ds, dt, aw, du, dv, dw, ax, C, bl, dx, dy, bm, bn, dz, dA, ay j
	var r, bo, bp, bq, az, br, bs, aA, s, bt, bu, bv, aB, bw, bx, dB j
	var dC, dD j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bH, bI, bL, bM, bP, bW, ci, cO, cR, cT, dl, do, dq
	by = m.G0
	c = by - 336
	m.G0 = c
	bz = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l2, i(1500), 4))), u(bz))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8))) = ds
	D = *I(p.Add(a, v(u(l0))+v(k[9])))
	if D == 0 {
		goto q
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 108, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, D)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(bD))
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = 0
	t = l0 + 3128
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if bF&15 != 0 {
		goto r
	}
	aC = 0
	bG = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(aC), base.Ui32(i(10))))
	if bG == aC {
		goto s
	}
r:
	bH = Fn9547(m, t, 0)
	a = m.M
s:
	aD = 0
	*I(p.Add(a, v(u(l0))+v(k[10]))) = aD
	*I(p.Add(a, v(u(l0))+v(k[11]))) = aD
	bI = Fn9550(m, t)
	a = m.M
	Fn28610(m, l1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aF = aE + 1
	*I(p.Add(a, u(l3))) = aF
	if aE == 0 {
		goto t
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8036, 4)))
	if aG == 0 {
		goto u
	}
	if u(aG) < u(aF) {
		goto c
	}
u:
	E = c + 48
	dt = j(*U(p.Add(a, v(u(l2))+v(k[12]))))
	aw = dt * 1000000000
	bK = m.G0
	q = bK - 16
	m.G0 = q
	if aw != -2 {
		goto v
	}
	bL = 0
	du = *J(p.Add(a, base.MemoryEA(m, 0, 14721224, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = du
	dv = *J(p.Add(a, k[13]))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = dv
w:
	m.G0 = q + 16
	l = l2 + 1196
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if bN&15 != 0 {
		goto x
	}
	aH = 0
	bO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(aH), base.Ui32(i(10))))
	if bO == aH {
		goto y
	}
x:
	bP = Fn9547(m, l, 0)
	a = m.M
y:
	aI = l2 + 1408
	aJ = 0
	bQ = *I(p.Add(a, u(l0)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	m.T0[bR].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l0, aI, l, aJ, aJ, 250875, 519066, 4110)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
z:
	bT = base.AtomicLoad32_8u(m, l2, i(1497))
	if bT != 0 {
		goto b
	}
	bU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if bU != 0 {
		goto b
	}
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if bV != 0 {
		goto b
	}
	aK = Fn9520(m, aI, l, c+48)
	a = m.M
	if aK == 218 {
		goto b
	}
	if aK != 73 {
		goto z
	}
b:
	bW = Fn9550(m, l)
	a = m.M
	bX = *I(p.Add(a, u(l0)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 12, 4)))
	m.T0[bY].(func(*base.Module, i, i, i, i, i))(m, l0, 0, 250875, 519066, 4118)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
t:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 15, 1))))
	if b1 < 0 {
		goto A
	}
	aL = l5 + 4
B:
	b2 = Fn45817(m, l0, l2, aL)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto c
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	dA = *J(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 8)))
	*J(p.Add(a, v(u(l0))+v(k[14]))) = dA
	F = *I(p.Add(a, v(u(l0))+v(k[9])))
	if F == 0 {
		goto C
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 108, 4)))
	b7 = m.T0[b6].(func(*base.Module, i) i)(m, F)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(b7))
C:
	*I(p.Add(a, v(u(l0))+v(k[15]))) = 0
	if l4 != 0 {
		goto g
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 36, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 43, 1))))
	if aM < 0 {
		goto D
	}
	aN = aM
E:
	if aN == 0 {
		goto F
	}
	ca = *I(p.Add(a, v(u(l5))+20))
	cb = i(*S(p.Add(a, v(u(l5))+31)))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9146, 1))))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	aO = c + 304
	cd = m.G0
	G = cd - 16
	m.G0 = G
	if -1 < ay {
		r = ay
		w = aO
		goto G
	}
	ce = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))) = b(ce)
	r = 0 - ay
	w = c + 305
G:
	aP = Fn65655(m, G+15, r)
	a = m.M
	K = w + aP
	if aP&1 != 0 {
		goto H
	}
	L = K
	bq = r
I:
	if u(L) <= u(w) {
		goto J
	}
	aR = L
	az = bq
K:
	N = aR + -2
	br = 100
	bs = base.I64_div_u_s(az, br)
	cg = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(az-bs*br)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 2))) = h(cg)
	if u(w) < u(N) {
		aR = N
		az = bs
		goto K
	}
J:
	ch = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ch)
	m.G0 = G + 16
	if cc != 0 {
		goto L
	}
	aS = 768086
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = aS
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = c + 304
	if cb < 0 {
		goto N
	}
	aT = l5 + 20
O:
	ci = Fn9423(m, c+48, 256, aT, c+32)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, v(u(l0))+1756))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 52, 4)))
	O = 13120
	P = 0
	x = -40
P:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[2]))), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[3]))), 0, 4)))
	if O < Q {
		goto h
	}
	if aU+Q <= O {
		goto h
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 4)))
	aV = 2
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm+(O-Q)<<(uint(aV)%32)+P<<(uint(aV)%32))), 0, 4)))
	aX = cn
Q:
	co = *I(p.Add(a, u(l2)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 4)))
	cq = *I(p.Add(a, v(u(l5))+32))
	cr = i(*S(p.Add(a, v(u(l5))+43)))
	if cr < 0 {
		goto R
	}
	aY = l5 + 32
S:
	*I(p.Add(a, v(u(c))+16)) = aY
	*I(p.Add(a, v(u(c))+20)) = c + 48
	m.T0[cp].(func(*base.Module, i, i, i, i, i))(m, l2, 2, 13120, aX, c+16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	bb = 1
	cV = Fn45815(m, l0, l1, l2, bb, bb, c+48)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto T
	}
	if cV != 0 {
		goto U
	}
	bc = 1
	c1 = base.AtomicLoad32_8u(m, l2, i(1497))
	if c1 != 0 {
		aj = bc
		goto i
	}
	c2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if c2 != 0 {
		aj = bc
		goto i
	}
	c3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	aj = base.B2i32(c3 != 0)
i:
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < c4 {
		goto V
	}
	c5 = *I(p.Add(a, v(u(c))+48))
	c6 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, c5, c6&2147483647)
	a = m.M
V:
	if aj != 0 {
		goto d
	}
	bk = 0
W:
	m.G0 = c + 336
	return bk
a:
	return 0
c:
	bk = 1
	goto W
v:
	bM = Fn9092(m, 0, q)
	a = m.M
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	ax = 10000000
	C = 100
	bl = base.I64_div_u_s(aw, C)
	dx = j(*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))))
	dy = base.I64_div_u_s(dx, C)
	bm = dw*ax + bl + dy
	bn = base.I64_div_u_s(bm, ax)
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = bn
	dz = (bm-bn*ax)*C + (aw - bl*C)
	*U(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))) = u(dz)
	goto w
A:
	aL = b0
	goto B
F:
	d = Fn9626(m, c+48)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = 0
	aZ = Fn64572(m, cu, 65536, R, R)
	a = m.M
	if aZ == R {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = 3
X:
	cv = *I(p.Add(a, u(d)))
	T = 0
	a0 = Fn64572(m, cv, 2, T, T)
	a = m.M
	if a0 == T {
		goto Y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8))) = 11027
Y:
	f = 35
Z:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[16]))), 0, 1))))
	if a1 == 47 {
		goto j
	}
	if a1 == 92 {
		goto j
	}
	f = f + -1
	goto Z
D:
	aN = b9
	goto E
H:
	aQ = K + -1
	bo = 10
	bp = base.I64_div_u_s(r, bo)
	cf = base.I32_wrap_i64(r-bp*bo) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))) = b(cf)
	L = aQ
	bq = bp
	goto I
L:
	aS = l2 + 9146
	goto M
N:
	aT = ca
	goto O
aa:
	aX = 433701
	goto Q
h:
	aW = x + 4
	if aW != 0 {
		P = aU + P
		x = aW
		goto P
	}
	goto aa
R:
	aY = cq
	goto S
j:
	V = 0
	if (f+-3)&-5 != 17 {
		n = V
		goto e
	}
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[17]))), 0, 1))))
	if cw != 112 {
		n = V
		goto e
	}
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[18]))), 0, 1))))
	if cx != 108 {
		n = V
		goto e
	}
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 1))))
	if cy == 95 {
		goto ab
	}
	a2 = 0
ac:
	n = a2
e:
	if n == 0 {
		goto k
	}
	cz = *I(p.Add(a, u(d)))
	W = 0
	X = Fn64572(m, cz, 512, W, W)
	a = m.M
	if X == W {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = n
	cA = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = cA
k:
	cB = *I(p.Add(a, u(d)))
	Y = 0
	a3 = Fn64572(m, cB, 128, Y, Y)
	a = m.M
	if a3 == Y {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = 5302
ad:
	y = 31
ae:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[19]))), 0, 1))))
	if a4 == 47 {
		goto l
	}
	if a4 == 92 {
		goto l
	}
	Z = -1
	a5 = y + Z
	if a5 != Z {
		y = a5
		goto ae
	}
	aa = Z
af:
	cC = *I(p.Add(a, u(d)))
	ab = 0
	ac = Fn64572(m, cC, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 30 - aa
	*I(p.Add(a, u(ac))) = aa + 519067
ag:
	cD = *I(p.Add(a, u(d)))
	ad = 0
	ae = Fn64572(m, cD, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 16
	*I(p.Add(a, u(ae))) = 97271
ah:
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9146, 1))))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	a6 = c + 304
	cF = m.G0
	af = cF - 16
	m.G0 = af
	if -1 < aA {
		s = aA
		z = a6
		goto ai
	}
	cG = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))) = b(cG)
	s = 0 - aA
	z = c + 305
ai:
	a7 = Fn65655(m, af+15, s)
	a = m.M
	ag = z + a7
	if a7&1 != 0 {
		goto aj
	}
	ah = ag
	bv = s
ak:
	if u(ah) <= u(z) {
		goto al
	}
	a9 = ah
	aB = bv
am:
	ai = a9 + -2
	bw = 100
	bx = base.I64_div_u_s(aB, bw)
	cI = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aB-bx*bw)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))) = h(cI)
	if u(z) < u(ai) {
		a9 = ai
		aB = bx
		goto am
	}
al:
	cJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(cJ)
	m.G0 = af + 16
	cK = *I(p.Add(a, u(l2)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 8, 4)))
	cM = m.T0[cL].(func(*base.Module, i, i) i)(m, l2, 0)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = cM
	if cE != 0 {
		goto an
	}
	ba = 768086
ao:
	*I(p.Add(a, u(c))) = ba
	*I(p.Add(a, v(u(c))+4)) = c + 304
	cO = Fn9627(m, d, 11027, c)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto m
	}
	cT = Fn9629(m, d)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto g
ab:
	a2 = 305676
	goto ac
m:
	cQ = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cR = Fn9629(m, d)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	{
		m.ExcTag = u(cQ)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	goto a
l:
	aa = y
	goto af
aj:
	a8 = ag + -1
	bt = 10
	bu = base.I64_div_u_s(s, bt)
	cH = base.I32_wrap_i64(s-bu*bt) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))) = b(cH)
	ah = a8
	bv = bu
	goto ak
an:
	ba = l2 + 9146
	goto ao
T:
	cX = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < cY {
		goto ap
	}
	cZ = *I(p.Add(a, v(u(c))+48))
	c0 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, cZ, c0&2147483647)
	a = m.M
ap:
	{
		m.ExcTag = u(cX)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	goto a
d:
	e = Fn9626(m, c+48)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ak = 0
	bd = Fn64572(m, db, 65536, ak, ak)
	a = m.M
	if bd == ak {
		goto aq
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8))) = 3
aq:
	dc = *I(p.Add(a, u(e)))
	al = 0
	be = Fn64572(m, dc, 2, al, al)
	a = m.M
	if be == al {
		goto ar
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 8))) = 11028
ar:
	g = 35
as:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[16]))), 0, 1))))
	if bf == 47 {
		goto n
	}
	if bf == 92 {
		goto n
	}
	g = g + -1
	goto as
U:
	c7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < c7 {
		goto d
	}
	c8 = *I(p.Add(a, v(u(c))+48))
	c9 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, c8, c9&2147483647)
	a = m.M
	goto d
n:
	am = 0
	if (g+-3)&-5 != 17 {
		o = am
		goto f
	}
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[17]))), 0, 1))))
	if dd != 112 {
		o = am
		goto f
	}
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[18]))), 0, 1))))
	if de != 108 {
		o = am
		goto f
	}
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[19]))), 0, 1))))
	if df == 95 {
		goto at
	}
	bg = 0
au:
	o = bg
f:
	if o == 0 {
		goto o
	}
	dg = *I(p.Add(a, u(e)))
	an = 0
	ao = Fn64572(m, dg, 512, an, an)
	a = m.M
	if ao == an {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = o
	dh = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4))) = dh
o:
	di = *I(p.Add(a, u(e)))
	ap = 0
	bh = Fn64572(m, di, 128, ap, ap)
	a = m.M
	if bh == ap {
		goto av
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 8))) = 5306
av:
	A = 31
aw:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[19]))), 0, 1))))
	if bi == 47 {
		goto p
	}
	if bi == 92 {
		goto p
	}
	aq = -1
	bj = A + aq
	if bj != aq {
		A = bj
		goto aw
	}
	ar = aq
ax:
	dj = *I(p.Add(a, u(e)))
	as = 0
	at = Fn64572(m, dj, 64, as, as)
	a = m.M
	if at == as {
		goto ay
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4))) = 30 - ar
	*I(p.Add(a, u(at))) = ar + 519067
ay:
	dk = *I(p.Add(a, u(e)))
	au = 0
	av = Fn64572(m, dk, 256, au, au)
	a = m.M
	if av == au {
		goto az
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = 16
	*I(p.Add(a, u(av))) = 97271
az:
	dl = Fn9627(m, e, 11028, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto aA
	}
	dq = Fn9629(m, e)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto c
at:
	bg = 305676
	goto au
aA:
	dn = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	do = Fn9629(m, e)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	{
		m.ExcTag = u(dn)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto a
p:
	ar = A
	goto ax
}
func Fn46375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, aO, b, aP, aQ, ab, aR, aS, aT, l, aU, aV, aW, aX, aY, aZ i
	var a0, w, a1, D, a2, ac, ad, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, ae, be, bf, E, bg, af, ag, f, F, ah, G, bh, bi, ai i
	var bj, bk, bl, bm, bn, bo, bp, aj, bq, br, bs, H, bt, bu, ak, al i
	var g, am, h, bv, bw, bx, by, bz, bA, c, bB, bC, bD, an, bE, bF i
	var n, bG, bH, bI, bJ, bK, bL, bM, bN, d, bO, bP, bQ, bR, bS, bT i
	var ao, bU, bV, ap, bW, bX, aq, bY, bZ, b0, b1, b2, b3, b4, b5, b6 i
	var b7, b8, ar, b9, as, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck i
	var cl, cm, cn, co, cp, cq, cr, at, e, cs, ct, K, au, cu, L, av i
	var cv, N, aw, x, ax, O, ay, P, cw, Q, R, cx, T, U, cy, cz i
	var V, cA, cB, cC, cD, cE, az, cF, cG, W, cH, cI, cJ, cK, cL, cM i
	var o, cN, cO, y, aA, cP, aB, aC, cQ, cR, cS, cT, aD, z, q, aE i
	var r, cU, cV, aF, cW, X, aG, cX, A, aH, cY, aI, aJ, cZ, c0, c1 i
	var c2, c3, c4, aK, C, s, aL, t, c5, c6, aM, c7, Y, aN, c8, Z i
	var c9, da, db, dc, dd, de, df, dg, dh j
	_, _, _, _, _, _ = a1, cA, cD, cL, cP, cY
	aa = 0
	aO = m.G0
	b = aO - 128
	m.G0 = b
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 232, 4)))
	ab = m.T0[aQ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto f
	}
	if 6 < u(ab) {
		Z = aa
		goto d
	}
	if i(1)<<(uint(ab)%32)&108 == 0 {
		Z = aa
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = 0
	*J(p.Add(a, v(u(b))+116)) = 0
	aS = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 248, 4)))
	l = m.T0[aT].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto e
	}
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if aV < 0 {
		goto l
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 4))) = aW
	c9 = *J(p.Add(a, u(l)))
	*J(p.Add(a, v(u(b))+104)) = c9
m:
	a0 = *I(p.Add(a, v(u(b))+104))
	w = i(*S(p.Add(a, v(u(b))+115)))
	a1 = base.B2i32(w < 0)
	if w < 0 {
		goto n
	}
	D = b + 104
o:
	*I(p.Add(a, v(u(b))+100)) = D
	a2 = *I(p.Add(a, v(u(b))+108))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+88)) = 0
	if w < 0 {
		goto p
	}
	ac = w
q:
	ad = D + ac
r:
	a3 = *I(p.Add(a, v(u(b))+100))
	if a3 == ad {
		goto g
	}
	a4 = Fn46671(m, b+88, b+100, ad, 59)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto g
	}
	Fn25388(m, b+116, b+88)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto r
d:
	m.G0 = b + 128
	return Z
f:
	return 0
s:
	Z = base.B2i32(F != af)
	goto d
e:
	c4 = i(m.ExcTag)
	dh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = b + 116
	aK = b + 104
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if s == 0 {
		goto t
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if s == aL {
		Y = s
		aN = C
		goto u
	}
	t = aL + -12
v:
	c5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t+11)), 0, 1))))
	if -1 < c5 {
		goto w
	}
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, c6)
	a = m.M
w:
	if t != s {
		t = t + -12
		goto v
	}
	aM = *I(p.Add(a, u(aK)))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	Y = c7
	aN = aM
u:
	*I(p.Add(a, v(u(C))+4)) = s
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	Fn9018(m, Y, c8-Y)
	a = m.M
t:
	{
		m.ExcTag = u(c4)
		m.ExcVals[0] = v(dh)
		m.ExcPending = 1
	}
	goto f
l:
	aX = *I(p.Add(a, u(l)))
	aY = *I(p.Add(a, v(u(l))+4))
	Fn16351(m, b+104, aX, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	goto m
n:
	D = a0
	goto o
p:
	ac = a2
	goto q
a:
	cZ = i(m.ExcTag)
	dg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 99, 1))))
	if -1 < c0 {
		goto x
	}
	c1 = *I(p.Add(a, v(u(b))+88))
	Fn9058(m, c1)
	a = m.M
x:
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 115, 1))))
	if -1 < c2 {
		goto y
	}
	c3 = *I(p.Add(a, v(u(b))+104))
	Fn9058(m, c3)
	a = m.M
y:
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(dg)
		m.ExcPending = 1
	}
	goto e
g:
	a7 = *I(p.Add(a, v(u(b))+120))
	a8 = *I(p.Add(a, v(u(b))+116))
	a9 = *I(p.Add(a, u(l2)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 336, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 144, 4)))
	E = m.T0[bf].(func(*base.Module, i) i)(m, ae+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	ag = *I(p.Add(a, u(E)))
	f = ag
	F = ag
z:
	if F == af {
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = ah + 4
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 20, 4)))
	ai = m.T0[bi].(func(*base.Module, i) i)(m, G)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 52, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, ai)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto i
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 20, 4)))
	aj = m.T0[bp].(func(*base.Module, i) i)(m, G)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 168, 4)))
	H = m.T0[bs].(func(*base.Module, i) i)(m, aj)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	ak = *I(p.Add(a, u(H)))
	al = ak
	g = ak
A:
	if al == bu {
		goto i
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = am + 4
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 56, 4)))
	bx = m.T0[bw].(func(*base.Module, i) i)(m, h)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		goto B
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 20, 4)))
	c = m.T0[bA].(func(*base.Module, i) i)(m, h)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC+-48)), 0, 4)))
	an = c + bD
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4)))
	n = m.T0[bF].(func(*base.Module, i) i)(m, an)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if bH < 0 {
		goto C
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = bI
	da = *J(p.Add(a, u(n)))
	*J(p.Add(a, v(u(b))+72)) = da
D:
	if a8 == a7 {
		goto j
	}
	bM = *I(p.Add(a, v(u(b))+120))
	bN = *I(p.Add(a, v(u(b))+116))
	d = bN
E:
	if d != bM {
		goto F
	}
	o = 1
c:
	cN = i(*S(p.Add(a, v(u(b))+83)))
	if -1 < cN {
		goto G
	}
	cO = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, cO)
	a = m.M
G:
	if o == 0 {
		goto h
	}
B:
	y = *I(p.Add(a, v(u(H))+4))
	aA = g + 4
	cP = base.B2i32(g == y)
	if g == y {
		goto H
	}
	aB = aA
I:
	if g == y {
		goto J
	}
	aC = aA
K:
	al = aB
	g = aC
	goto A
i:
	A = *I(p.Add(a, v(u(E))+4))
	aH = f + 4
	cY = base.B2i32(f == A)
	if f == A {
		goto L
	}
	aI = aH
M:
	if f == A {
		goto N
	}
	aJ = aH
O:
	f = aJ
	F = aI
	goto z
h:
	cQ = i(*S(p.Add(a, v(u(b))+99)))
	if -1 < cQ {
		goto P
	}
	cR = *I(p.Add(a, v(u(b))+88))
	Fn9058(m, cR)
	a = m.M
P:
	cS = i(*S(p.Add(a, v(u(b))+115)))
	if -1 < cS {
		goto Q
	}
	cT = *I(p.Add(a, v(u(b))+104))
	Fn9058(m, cT)
	a = m.M
Q:
	*I(p.Add(a, v(u(b))+56)) = b + 116
	aD = b + 56
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if q == 0 {
		goto R
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if q == aE {
		X = q
		aG = z
		goto S
	}
	r = aE + -12
T:
	cU = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+11)), 0, 1))))
	if -1 < cU {
		goto U
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, cV)
	a = m.M
U:
	if r != q {
		r = r + -12
		goto T
	}
	aF = *I(p.Add(a, u(aD)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	X = cW
	aG = aF
S:
	*I(p.Add(a, v(u(z))+4)) = q
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	Fn9018(m, X, cX-X)
	a = m.M
R:
	goto s
C:
	bJ = *I(p.Add(a, u(n)))
	bK = *I(p.Add(a, v(u(n))+4))
	Fn16351(m, b+72, bJ, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto D
V:
	cL = Fn9629(m, e)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	o = 0
	goto c
b:
	cI = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 83, 1))))
	if -1 < cJ {
		goto W
	}
	cK = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, cK)
	a = m.M
W:
	{
		m.ExcTag = u(cI)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
j:
	b7 = *I(p.Add(a, u(c)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 60, 4)))
	ar = m.T0[b8].(func(*base.Module, i) i)(m, c)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	as = 1
	if ar == 29 {
		goto X
	}
	if ar != 16 {
		o = as
		goto c
	}
X:
	ca = *I(p.Add(a, u(h)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 32, 4)))
	cc = m.T0[cb].(func(*base.Module, i) i)(m, h)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	ce = *I(p.Add(a, u(c)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 104, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if cc == cg {
		o = as
		goto c
	}
	ci = *I(p.Add(a, u(c)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 44, 4)))
	dd = m.T0[cj].(func(*base.Module, i) j)(m, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	cl = Fn52007(m, base.I32_wrap_i64(dd), 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	cn = *I(p.Add(a, u(h)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 32, 4)))
	cp = m.T0[co].(func(*base.Module, i) i)(m, h)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 88, 4)))
	at = base.I32_div_u_s(cp, cr)
	if l3 == 0 {
		goto Y
	}
	e = Fn9626(m, b+56)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = 0
	au = Fn64572(m, ct, 65536, K, K)
	a = m.M
	if au == K {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 1
Z:
	cu = *I(p.Add(a, u(e)))
	L = 0
	av = Fn64572(m, cu, 2, L, L)
	a = m.M
	if av == L {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 15132
aa:
	cv = *I(p.Add(a, u(e)))
	N = 0
	aw = Fn64572(m, cv, 128, N, N)
	a = m.M
	if aw == N {
		goto ab
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 3079
ab:
	x = 31
ac:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[20]))), 0, 1))))
	if ax == 47 {
		goto k
	}
	if ax == 92 {
		goto k
	}
	O = -1
	ay = x + O
	if ay != O {
		x = ay
		goto ac
	}
	P = O
ad:
	cw = *I(p.Add(a, u(e)))
	Q = 0
	R = Fn64572(m, cw, 64, Q, Q)
	a = m.M
	if R == Q {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 30 - P
	*I(p.Add(a, u(R))) = P + 515254
ae:
	cx = *I(p.Add(a, u(e)))
	T = 0
	U = Fn64572(m, cx, 256, T, T)
	a = m.M
	if U == T {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = 27
	*I(p.Add(a, u(U))) = 104457
af:
	cy = *I(p.Add(a, v(u(b))+72))
	cz = i(*S(p.Add(a, v(u(b))+83)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = at
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = l0
	if cz < 0 {
		goto ag
	}
	V = b + 72
ah:
	*I(p.Add(a, v(u(b))+12)) = V
	*I(p.Add(a, v(u(b))+8)) = V
	cA = Fn9627(m, e, 15132, b)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto ai
	}
	goto V
F:
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if bO < 0 {
		goto aj
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = bP
	db = *J(p.Add(a, u(d)))
	*J(p.Add(a, v(u(b))+56)) = db
ak:
	bT = 0
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bU = *I(p.Add(a, v(u(b))+72))
	bV = i(*S(p.Add(a, v(u(b))+83)))
	if bV < bT {
		goto al
	}
	ap = b + 72
am:
	bW = *I(p.Add(a, v(u(b))+56))
	bX = i(*S(p.Add(a, v(u(b))+67)))
	if bX < 0 {
		goto an
	}
	aq = b + 56
ao:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 112, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 32, 4)))
	b0 = m.T0[bZ].(func(*base.Module, i, i, i) i)(m, ao, ap, aq)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto ap
	}
	b5 = i(*S(p.Add(a, v(u(b))+67)))
	if -1 < b5 {
		goto aq
	}
	b6 = *I(p.Add(a, v(u(b))+56))
	Fn9058(m, b6)
	a = m.M
aq:
	if b0 != 0 {
		d = d + 12
		goto E
	}
	goto j
aj:
	bQ = *I(p.Add(a, u(d)))
	bR = *I(p.Add(a, v(u(d))+4))
	Fn16351(m, b+56, bQ, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	goto ak
ap:
	b2 = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 67, 1))))
	if -1 < b3 {
		goto ar
	}
	b4 = *I(p.Add(a, v(u(b))+56))
	Fn9058(m, b4)
	a = m.M
ar:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto b
al:
	ap = bU
	goto am
an:
	aq = bW
	goto ao
Y:
	az = 0
	cF = *I(p.Add(a, v(u(b))+72))
	cG = i(*S(p.Add(a, v(u(b))+83)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = at
	if cG < az {
		goto as
	}
	W = b + 72
at:
	*I(p.Add(a, v(u(b))+44)) = W
	*I(p.Add(a, v(u(b))+40)) = W
	*I(p.Add(a, v(u(b))+36)) = l1
	*I(p.Add(a, v(u(b))+32)) = l0
	Fn52178(m, 6123, 0, b+32)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	o = az
	goto c
k:
	P = x
	goto ad
ag:
	V = cy
	goto ah
ai:
	cC = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cD = Fn9629(m, e)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	{
		m.ExcTag = u(cC)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto b
as:
	W = cF
	goto at
H:
	aB = y
	goto I
J:
	aC = g
	goto K
L:
	aI = A
	goto M
N:
	aJ = f
	goto O
}
func Fn46738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, a8, c, ag, q, ah, ai, aj, O, P, ak, al, Q, am, a9, ba i
	var g, bb, d, bc, bd, e, be, an, bf, R, ao, ap, bg, T, r, bh i
	var C, bi, aq, U, n, V, s, ar, as, at, au, D, E, av, aw, bj i
	var ax, bk, bl, bm, bn, bo, bp, bq, ay, br, bs, bt, bu, az, aA, t i
	var bv, aB, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, aC, bG, aD, aE i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, bY, bZ, b0, b1, w, b2, b3, f, b4, aF, b5, b6, b7, b8, b9 i
	var ca, cb, aG, cc, cd, ce, cf, o, cg, h, ch, aH, ci, aI, cj, F i
	var W, X, aJ, aK, ck, cl, cm, cn, x, aL, co, aM, cp, cq, cr, G i
	var cs, y, ct, aN, aO, cu, aP, aQ, aR, z, cv, cw, Y, H, cx, Z i
	var cy, aS, cz, cA, cB, cC, cD, cE, cF, aT, cG, aa, aU, aV, cH, cI i
	var cJ, cK, aW, cL, aX, cM, cN, cO, cP, A, cQ, aY, K, ab, cR, aZ i
	var cS, cT, cU, cV, cW, a0, cX, a1, a2, cY, cZ, c0, c1, ac, a3, c2 i
	var c3, c4, c5, ad, l, c6, c7, a4, a5, ae, a6, a7, c8, c9, da, db i
	var dc, L, dd, de, df, dg, dh, di, af, dj, dk, dl, dm i
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy j
	_, _, _, _, _, _, _, _, _, _ = bn, bE, b6, b8, cl, cs, cx, cO, c0, c7
	N = 0
	a8 = m.G0
	c = a8 - 624
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = N
	ag = c + 112
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ah == N {
		Q = N
		goto r
	}
	ai = 0
	aj = ah
	O = q
s:
	if aj&255 == 47 {
		goto t
	}
	P = ai
u:
	ak = O + 1
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if al != 0 {
		ai = P
		aj = al
		O = ak
		goto s
	}
	Q = P
r:
	if Q != 0 {
		goto v
	}
	am = 0
w:
	a9 = Fn52068(m, ag, q, q+am)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = a9 - ag
	ba = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(c))+96))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn18321(m, c+100, ba+g, bb-g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto d
	}
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 14770840, 4)))
	e = Fn11138(m, c+84, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto i
	}
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	bf = *I(p.Add(a, u(l1)))
	R = bf
x:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if ao == 126 {
		goto y
	}
	if ao != 47 {
		goto e
	}
	ap = 0
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if T < ap {
		goto z
	}
	r = T
A:
	if u(g) < u(r) {
		aA = ap
		goto B
	}
	bh = *I(p.Add(a, u(e)))
	if T < 0 {
		goto C
	}
	C = e
D:
	bi = i(*B(p.Add(a, k[21])))
	if bi != 0 {
		goto E
	}
	if r != 0 {
		goto F
	}
	ax = 0
G:
	az = ax
H:
	aA = base.B2i32(az == 0)
B:
	t = Fn18321(m, c+56, c+112, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	aB = t + 12
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if bw < 0 {
		goto I
	}
	dn = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = dn
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 4))) = bx
J:
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 1))) = b(aA)
K:
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bW {
		goto L
	}
	bX = *I(p.Add(a, u(e)))
	Fn9058(m, bX)
	a = m.M
L:
	bY = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bY {
		goto M
	}
	bZ = *I(p.Add(a, u(d)))
	Fn9058(m, bZ)
	a = m.M
M:
	b0 = *I(p.Add(a, v(u(c))+56))
	b1 = i(*S(p.Add(a, v(u(c))+67)))
	if b1 < 0 {
		goto N
	}
	w = c + 56
O:
	b2 = Fn9750(m, w)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto P
	}
	f = Fn11138(m, c+112, 1493891)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aF = *I(p.Add(a, k[22]))
	b5 = Fn9478(m, aF)
	a = m.M
	b6 = Fn12956(m, f, aF, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto f
	}
	b8 = Fn12956(m, f, 1498852, 1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto f
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if cb < 0 {
		goto Q
	}
	aG = f
R:
	*I(p.Add(a, v(u(c))+48)) = aG
	Fn52178(m, 1290, 0, c+48)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto f
	}
	dh = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < dh {
		goto j
	}
	di = *I(p.Add(a, u(f)))
	Fn9058(m, di)
	a = m.M
j:
	af = 1
k:
	dj = i(*S(p.Add(a, v(u(c))+79)))
	if -1 < dj {
		goto S
	}
	dk = *I(p.Add(a, v(u(c))+68))
	Fn9058(m, dk)
	a = m.M
S:
	dl = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < dl {
		goto T
	}
	dm = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, dm)
	a = m.M
T:
	m.G0 = c + 624
	return af
t:
	P = O
	goto u
v:
	am = Q - q + 1
	goto w
d:
	return 0
l:
	bV = 1
	*B(p.Add(a, v(u(c))+80)) = b(bV)
	goto K
i:
	bS = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bT {
		goto U
	}
	bU = *I(p.Add(a, u(d)))
	Fn9058(m, bU)
	a = m.M
U:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto d
c:
	bP = i(m.ExcTag)
	ds = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bQ {
		goto V
	}
	bR = *I(p.Add(a, u(e)))
	Fn9058(m, bR)
	a = m.M
V:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(ds)
		m.ExcPending = 1
	}
	goto i
m:
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = 0
	aC = e + 8
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = bG
	aD = 0
	*I(p.Add(a, u(aC))) = aD
	*J(p.Add(a, v(u(c))+56)) = dp
	aE = c + 68
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if bH < aD {
		goto W
	}
	dq = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = dq
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4))) = bI
	goto l
X:
	bE = Fn12956(m, e, c+112, g)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	goto m
E:
	bq = 0
	ay = *I(p.Add(a, k[23]))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 112, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i, i, i, i, i) i)(m, ay, c+112, g, C, r, bq)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	az = bt
	goto H
e:
	if g != 0 {
		goto X
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1076, 4)))
	bn = Fn12956(m, e, bl, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	Fn23174(m, e, 47)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	goto m
y:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1, 1))))
	if bk != 47 {
		goto e
	}
	if an != 0 {
		R = an
		goto x
	}
	goto e
z:
	r = bg
	goto A
C:
	C = bh
	goto D
F:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 1))))
	if aq != 0 {
		goto Y
	}
	av = C
	aw = 0
Z:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	ax = aw - bj
	goto G
Y:
	U = c + 113
	n = C
	V = r + -1
	s = aq
aa:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if s&255 != ar {
		D = n
		E = s
		goto g
	}
	if ar == 0 {
		D = n
		E = s
		goto g
	}
	if V == 0 {
		D = n
		E = s
		goto g
	}
	as = 1
	at = n + as
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if au != 0 {
		U = U + as
		n = at
		V = V + -1
		s = au
		goto aa
	}
	D = at
	E = 0
g:
	av = D
	aw = E & 255
	goto Z
I:
	by = *I(p.Add(a, u(d)))
	bz = *I(p.Add(a, v(u(d))+4))
	Fn16351(m, aB, by, bz)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto J
	}
	bB = i(m.ExcTag)
	do = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bC {
		goto ab
	}
	bD = *I(p.Add(a, u(t)))
	Fn9058(m, bD)
	a = m.M
ab:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(do)
		m.ExcPending = 1
	}
	goto c
W:
	bJ = *I(p.Add(a, u(d)))
	bK = *I(p.Add(a, v(u(d))+4))
	Fn16351(m, aE, bJ, bK)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		goto l
	}
	bM = i(m.ExcTag)
	dr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < bN {
		goto ac
	}
	bO = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, bO)
	a = m.M
ac:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(dr)
		m.ExcPending = 1
	}
	goto c
a:
	dc = i(m.ExcTag)
	dy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = c + 56
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 23, 1))))
	if -1 < dd {
		goto ad
	}
	de = *I(p.Add(a, v(u(L))+12))
	Fn9058(m, de)
	a = m.M
ad:
	df = i(*S(p.Add(a, v(u(L))+11)))
	if -1 < df {
		goto ae
	}
	dg = *I(p.Add(a, u(L)))
	Fn9058(m, dg)
	a = m.M
ae:
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(dy)
		m.ExcPending = 1
	}
	goto d
N:
	w = b0
	goto O
P:
	o = Fn52201(m, w, 512)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if o != 0 {
		goto af
	}
	h = c + 112
	ch = m.G1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ch+496)), 0, 4)))
	ci = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(ci)
	aI = aH + -120
	if 89 < u(aI) {
		goto ag
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aI<<2)), 11141184, 4)))
	F = h
	W = cj
	X = 127
ah:
	if X == 0 {
		goto ai
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(aJ)
	aK = 1
	if aJ != 0 {
		F = F + aK
		W = W + aK
		X = X + -1
		goto ah
	}
n:
	cm = i(*B(p.Add(a, u(h))))
	if cm == 0 {
		goto aj
	}
	cn = Fn9471(m, h, 276951)
	a = m.M
	if cn != 0 {
		goto o
	}
aj:
	x = 0
ak:
	aL = h + x
	if 127 == x {
		goto al
	}
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[24]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(co)
	aM = x + 1
	if aM != 14 {
		x = aM
		goto ak
	}
o:
	*I(p.Add(a, v(u(c))+8)) = h
	*I(p.Add(a, v(u(c))+4)) = 19211
	*I(p.Add(a, u(c))) = w
	Fn52178(m, 1018, 0, c)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto j
f:
	cd = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ce {
		goto am
	}
	cf = *I(p.Add(a, u(f)))
	Fn9058(m, cf)
	a = m.M
am:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto a
Q:
	aG = ca
	goto R
af:
	*I(p.Add(a, v(u(c))+84)) = o
	cr = *I(p.Add(a, v(u(c))+68))
	G = i(*S(p.Add(a, v(u(c))+79)))
	cs = base.B2i32(G < 0)
	if G < 0 {
		goto an
	}
	y = c + 68
ao:
	ct = *I(p.Add(a, v(u(c))+72))
	if G < 0 {
		goto ap
	}
	aN = G
aq:
	aO = y + aN
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aP = *I(p.Add(a, v(u(l2))+4))
	if aP < 0 {
		goto ar
	}
	aQ = aP
as:
	aR = l2 + 8
	z = 0
at:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if u(cv) <= u(z) {
		goto au
	}
	cw = *I(p.Add(a, u(o)))
	Y = z << 3
	H = *I(p.Add(a, base.MemoryEA(m, v(u(cw+Y)), 0, 4)))
	cx = 0
	Z = *I(p.Add(a, k[23]))
	cy = Fn9478(m, H)
	a = m.M
	aS = H + cy
	cz = i(*B(p.Add(a, k[21])))
	if cz != 0 {
		goto av
	}
	cA = Fn65355(m, Z, H, aS, y, aO, 92, 63, 42, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	aT = cA
aw:
	if aT != 0 {
		goto h
	}
	cG = *I(p.Add(a, u(o)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(cG+Y)), 0, 4)))
	aU = Fn9478(m, aa)
	a = m.M
	if u(aU) < 4 {
		aX = aa
		goto ax
	}
	aV = *I(p.Add(a, k[23]))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 112, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 32, 4)))
	cJ = m.T0[cI].(func(*base.Module, i, i, i) i)(m, aV, aa+aU+-4, 323657)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	aW = *I(p.Add(a, u(o)))
	if cJ == 0 {
		goto ay
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(aW+z<<3)), 0, 4)))
	aX = cL
ax:
	*I(p.Add(a, v(u(c))+16)) = aX
	Fn52178(m, 3121, 0, c+16)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
az:
	ac = 1
aA:
	a3 = *I(p.Add(a, v(u(c))+84))
	if a3 == 0 {
		af = ac
		goto k
	}
	Fn52200(m, a3)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto aB
	}
	af = ac
	goto k
ag:
	cl = Fn9475(m, aH, h, 128)
	a = m.M
	goto n
ai:
	ck = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ck)
	goto n
al:
	cp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(cp)
	goto o
an:
	y = cr
	goto ao
ap:
	aN = ct
	goto aq
ar:
	aQ = cu
	goto as
h:
	z = z + 1
	goto at
p:
	da = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if -1 < da {
		goto h
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, db)
	a = m.M
	goto h
q:
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	c7 = base.B2i32(l < 0)
	if l < 0 {
		goto aC
	}
	a4 = aR
aD:
	if l < 0 {
		goto aE
	}
	a5 = l
aF:
	ae = a4 + a5<<4
	if l < 0 {
		goto aG
	}
	*I(p.Add(a, v(u(l2))+4)) = l + 1
aH:
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = dx
	a6 = 8
	a7 = A + a6
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+a6)), 0, 4))) = c8
	*J(p.Add(a, u(A))) = 0
	*I(p.Add(a, u(a7))) = 0
	c9 = i(*B(p.Add(a, v(u(c))+80)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 1))) = b(c9)
	goto p
aI:
	if cS != 0 {
		goto p
	}
	c4 = *I(p.Add(a, v(u(l2))+12))
	c5 = *I(p.Add(a, v(u(l2))+4))
	ad = c4
	l = c5
	goto q
b:
	cZ = i(m.ExcTag)
	dw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c0 = Fn46739(m, c+84)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(cZ)
		m.ExcVals[0] = v(dw)
		m.ExcPending = 1
	}
	goto a
au:
	a0 = 0
	cX = *I(p.Add(a, v(u(l2))+12))
	a1 = *I(p.Add(a, v(u(l2))+4))
	if a1 < a0 {
		goto aJ
	}
	a2 = a1
aK:
	if aQ != a2 {
		ac = a0
		goto aA
	}
	*I(p.Add(a, v(u(c))+32)) = y
	Fn52178(m, 3608, 0, c+32)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	goto az
av:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 112, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 28, 4)))
	cE = m.T0[cD].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, Z, H, aS, y, aO, 92, 63, 42)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	aT = cE
	goto aw
ay:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(aW+Y)), 0, 4)))
	cO = Fn52070(m, c+112, cN, w, 9359917, 68)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	A = Fn11138(m, c+100, c+112)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	aY = *I(p.Add(a, v(u(l2))+12))
	K = *I(p.Add(a, v(u(l2))+4))
	if K < 0 {
		goto aL
	}
	ab = K
aM:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if -1 < K {
		goto aN
	}
	aZ = cR
aO:
	if ab != aZ {
		ad = aY
		l = K
		goto q
	}
	cS = Fn25381(m, l2, ab<<1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto aP
	}
	goto aI
aL:
	ab = aY
	goto aM
aN:
	aZ = 3
	goto aO
aP:
	cU = i(m.ExcTag)
	dv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if -1 < cV {
		goto aQ
	}
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, cW)
	a = m.M
aQ:
	{
		m.ExcTag = u(cU)
		m.ExcVals[0] = v(dv)
		m.ExcPending = 1
	}
	goto b
aJ:
	a2 = cX
	goto aK
aB:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	a4 = c6
	goto aD
aE:
	a5 = ad
	goto aF
aG:
	*I(p.Add(a, v(u(l2))+12)) = ad + 1
	goto aH
}
func Fn48274(m *base.Module) {
	a := m.M
	var P, Q, c, g, R, G, T, U, V, d, W, E, e, X, Y, h i
	var Z, aa, H, l, ab, ac, K, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, n, at, au, L, o, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, q, aN i
	var aO, N, r, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, s, a7, t, a8, a9, ba, bb, bc, bd, be, bf i
	var bg, bh, bi, bj, w, bk, x, bl, bm, bn, bo, bp, bq, br, bs, bt i
	var bu, bv, bw, y, bx, by, bz, bA, bB, bC, bD, z, bE, bF, bG, bH i
	var bI, bJ, bK, A, bL, bM, bN, bO, bP, bQ, bR, C, bS, O, bT, bU i
	var bV, bW, bX, bY, D, bZ, b0, b1, b2, b3, b4, b5, f, b6, b7, b8 i
	var b9, ca, cb, cc, cd i
	var ce, cf, F, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs j
	var ct, cu, cv, cw, cx, cy j
	_, _ = U, X
	P = 0
	Q = m.G0
	c = Q - 48
	m.G0 = c
	g = Fn11139(m, 18389236, 24, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18389236, 4))) = g
	G = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18389240, 8))) = -9223371933775560687
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(G)
	ce = *J(p.Add(a, k[25]))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = ce
	T = i(*B(p.Add(a, k[26])))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 1))) = b(T)
	cf = *J(p.Add(a, k[27]))
	*J(p.Add(a, u(g))) = cf
	U = Fn9255(m, 19467, G, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = Fn9012(m, 84)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = F
	*I(p.Add(a, v(u(d))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 8))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(d))+20)) = d + 24
	*I(p.Add(a, v(u(d))+32)) = d + 36
	E = d + 44
	base.MemoryFill(m, E, i(0), i(38))
	*I(p.Add(a, u(d))) = 11040144
	e = d + 4
	X = Fn12400(m, d+8, 18389236)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = Fn11138(m, c+36, 895551)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, k[28]))
	if aa != 0 {
		goto k
	}
	H = 9359917
l:
	l = Fn11138(m, c+12, H)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	Fn48047(m, c+24, 405052, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	K = 0
	Fn48023(m, e, K, h, c+24, K)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto m
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < an {
		goto n
	}
	ao = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, ao)
	a = m.M
n:
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ap {
		goto o
	}
	aq = *I(p.Add(a, u(l)))
	Fn9058(m, aq)
	a = m.M
o:
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ar {
		goto p
	}
	as = *I(p.Add(a, u(h)))
	Fn9058(m, as)
	a = m.M
p:
	n = Fn11138(m, c+36, 1011877)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, k[28]))
	if au != 0 {
		goto q
	}
	L = 9359917
r:
	o = Fn11138(m, c+12, L)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	Fn48047(m, c+24, 405256, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto f
	}
	Fn48023(m, e, 1, n, c+24, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto s
	}
	aH = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aH {
		goto t
	}
	aI = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aI)
	a = m.M
t:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aJ {
		goto u
	}
	aK = *I(p.Add(a, u(o)))
	Fn9058(m, aK)
	a = m.M
u:
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aL {
		goto v
	}
	aM = *I(p.Add(a, u(n)))
	Fn9058(m, aM)
	a = m.M
v:
	q = Fn11138(m, c+36, 930565)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, k[28]))
	if aO != 0 {
		goto w
	}
	N = 9359917
x:
	r = Fn11138(m, c+12, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	Fn48047(m, c+24, 405247, r)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	Fn48023(m, e, 2, q, c+24, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto y
	}
	a1 = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < a1 {
		goto z
	}
	a2 = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, a2)
	a = m.M
z:
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a3 {
		goto A
	}
	a4 = *I(p.Add(a, u(r)))
	Fn9058(m, a4)
	a = m.M
A:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < a5 {
		goto B
	}
	a6 = *I(p.Add(a, u(q)))
	Fn9058(m, a6)
	a = m.M
B:
	s = Fn11138(m, c+36, 914071)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	t = Fn11138(m, c+24, 373098)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto i
	}
	Fn48023(m, e, 3, s, t, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto C
	}
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bg {
		goto D
	}
	bh = *I(p.Add(a, u(t)))
	Fn9058(m, bh)
	a = m.M
D:
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bi {
		goto E
	}
	bj = *I(p.Add(a, u(s)))
	Fn9058(m, bj)
	a = m.M
E:
	w = Fn11138(m, c+36, 914038)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	x = Fn11138(m, c+24, 373003)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto j
	}
	Fn48023(m, e, 4, w, x, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto F
	}
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bt {
		goto G
	}
	bu = *I(p.Add(a, u(x)))
	Fn9058(m, bu)
	a = m.M
G:
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bv {
		goto H
	}
	bw = *I(p.Add(a, u(w)))
	Fn9058(m, bw)
	a = m.M
H:
	y = Fn11138(m, c+36, 311907)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn25388(m, E, y)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto I
	}
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bC {
		goto J
	}
	bD = *I(p.Add(a, u(y)))
	Fn9058(m, bD)
	a = m.M
J:
	z = Fn11138(m, c+36, 458956)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn25388(m, E, z)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto K
	}
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bJ {
		goto L
	}
	bK = *I(p.Add(a, u(z)))
	Fn9058(m, bK)
	a = m.M
L:
	A = Fn11138(m, c+36, 455897)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn25388(m, E, A)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto M
	}
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bQ {
		goto N
	}
	bR = *I(p.Add(a, u(A)))
	Fn9058(m, bR)
	a = m.M
N:
	C = Fn11138(m, c+36, 1433145)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	O = d + 56
	Fn25388(m, O, C)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto O
	}
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bX {
		goto P
	}
	bY = *I(p.Add(a, u(C)))
	Fn9058(m, bY)
	a = m.M
P:
	D = Fn11138(m, c+36, 1428477)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn25388(m, O, D)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto Q
	}
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < cc {
		goto R
	}
	cd = *I(p.Add(a, u(D)))
	Fn9058(m, cd)
	a = m.M
R:
	*I(p.Add(a, base.MemoryEA(m, 0, 18389248, 4))) = d
	m.G0 = c + 48
	return
b:
	return
a:
	b4 = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11040192
	b5 = m.G0
	f = b5 - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11028624
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 75, 1))))
	if -1 < b6 {
		goto S
	}
	b7 = *I(p.Add(a, v(u(e))+64))
	Fn9058(m, b7)
	a = m.M
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = d + 56
	Fn23093(m, f+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = d + 44
	Fn23093(m, f+12)
	a = m.M
	b8 = *I(p.Add(a, v(u(e))+32))
	Fn46651(m, d+32, b8)
	a = m.M
	b9 = *I(p.Add(a, v(u(e))+20))
	Fn46652(m, d+20, b9)
	a = m.M
	*I(p.Add(a, u(e))) = 11028864
	ca = i(*S(p.Add(a, v(u(e))+15)))
	if -1 < ca {
		goto T
	}
	cb = *I(p.Add(a, v(u(e))+4))
	Fn9058(m, cb)
	a = m.M
T:
	m.G0 = f + 16
	Fn9018(m, d, 84)
	a = m.M
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto b
c:
	ak = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < al {
		goto U
	}
	am = *I(p.Add(a, u(h)))
	Fn9058(m, am)
	a = m.M
U:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto a
k:
	H = 323968
	goto l
d:
	ah = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ai {
		goto V
	}
	aj = *I(p.Add(a, u(l)))
	Fn9058(m, aj)
	a = m.M
V:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto c
m:
	ae = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < af {
		goto W
	}
	ag = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, ag)
	a = m.M
W:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto d
e:
	aE = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aF {
		goto X
	}
	aG = *I(p.Add(a, u(n)))
	Fn9058(m, aG)
	a = m.M
X:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
q:
	L = 323968
	goto r
f:
	aB = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aC {
		goto Y
	}
	aD = *I(p.Add(a, u(o)))
	Fn9058(m, aD)
	a = m.M
Y:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto e
s:
	ay = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < az {
		goto Z
	}
	aA = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aA)
	a = m.M
Z:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto f
g:
	aY = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aZ {
		goto aa
	}
	a0 = *I(p.Add(a, u(q)))
	Fn9058(m, a0)
	a = m.M
aa:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto a
w:
	N = 323968
	goto x
h:
	aV = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aW {
		goto ab
	}
	aX = *I(p.Add(a, u(r)))
	Fn9058(m, aX)
	a = m.M
ab:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto g
y:
	aS = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aT {
		goto ac
	}
	aU = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, aU)
	a = m.M
ac:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto h
i:
	bd = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < be {
		goto ad
	}
	bf = *I(p.Add(a, u(s)))
	Fn9058(m, bf)
	a = m.M
ad:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto a
C:
	ba = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bb {
		goto ae
	}
	bc = *I(p.Add(a, u(t)))
	Fn9058(m, bc)
	a = m.M
ae:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto i
j:
	bq = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < br {
		goto af
	}
	bs = *I(p.Add(a, u(w)))
	Fn9058(m, bs)
	a = m.M
af:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto a
F:
	bn = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bo {
		goto ag
	}
	bp = *I(p.Add(a, u(x)))
	Fn9058(m, bp)
	a = m.M
ag:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto j
I:
	bz = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bA {
		goto ah
	}
	bB = *I(p.Add(a, u(y)))
	Fn9058(m, bB)
	a = m.M
ah:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto a
K:
	bG = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bH {
		goto ai
	}
	bI = *I(p.Add(a, u(z)))
	Fn9058(m, bI)
	a = m.M
ai:
	{
		m.ExcTag = u(bG)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
M:
	bN = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < bO {
		goto aj
	}
	bP = *I(p.Add(a, u(A)))
	Fn9058(m, bP)
	a = m.M
aj:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
O:
	bU = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if -1 < bV {
		goto ak
	}
	bW = *I(p.Add(a, u(C)))
	Fn9058(m, bW)
	a = m.M
ak:
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
Q:
	b1 = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < b2 {
		goto al
	}
	b3 = *I(p.Add(a, u(D)))
	Fn9058(m, b3)
	a = m.M
al:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
}
func Fn48581(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, b, c, R, d, T, U, V, W, X, Y, Z, aa, ab, ac, e i
	var ad, f, ae, z, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, g, as, at, K, au, h, av, A, aw, L, ax, B, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, l i
	var aQ, aR, N, aS, n, aT, C, aU, O, aV, D, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, o, be, q i
	var bf, E, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, r i
	var bt, s, bu, F, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, t, bI, w, bJ, G, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT i
	var bU, bV, bW, x, bX, y, bY, H, bZ, b0, b1, b2, b3, b4, b5, b6 i
	var b7, P, b8, b9, ca, cb, cc, cd, ce, cf i
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv j
	var cw, cx, cy, cz j
	_, _, _, _ = U, b7, ca, cb
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11022072
	c = Fn49950(m, l0+4, 11058332)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = 11058148
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11058264
	d = Fn11138(m, b+68, 425565)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn12400(m, l0+28, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto l
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto m
	}
	aa = *I(p.Add(a, u(d)))
	Fn9058(m, aa)
	a = m.M
m:
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+-60)), 0, 4)))
	e = Fn11138(m, b+68, 964736)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = Fn11138(m, b+56, 872008)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	z = l0 + ac
	Fn46625(m, z+8, 0, e, f, z+48, z+60)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto n
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < am {
		goto o
	}
	an = *I(p.Add(a, u(f)))
	Fn9058(m, an)
	a = m.M
o:
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ao {
		goto p
	}
	ap = *I(p.Add(a, u(e)))
	Fn9058(m, ap)
	a = m.M
p:
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+-60)), 0, 4)))
	g = Fn11138(m, b+68, 895440)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if at != 0 {
		goto q
	}
	K = 16044116
r:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	h = Fn11138(m, b+28, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	A = Fn12957(m, h, 0, 1533883, 45)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	L = A + 8
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = ax
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = cj
	*J(p.Add(a, u(A))) = 0
	*I(p.Add(a, u(L))) = 0
	B = l0 + ar
	Fn46625(m, B+8, 1, g, b+40, B+48, B+60)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto s
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < aI {
		goto t
	}
	aJ = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aJ)
	a = m.M
t:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aK {
		goto u
	}
	aL = *I(p.Add(a, u(h)))
	Fn9058(m, aL)
	a = m.M
u:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aM {
		goto v
	}
	aN = *I(p.Add(a, u(g)))
	Fn9058(m, aN)
	a = m.M
v:
	aO = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+-60)), 0, 4)))
	l = Fn11138(m, b+68, 1011766)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, k[28]))
	if aR != 0 {
		goto w
	}
	N = 16044116
x:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	n = Fn11138(m, b+28, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	C = Fn12957(m, n, 0, 1534128, 44)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	O = C + 8
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = aV
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = cn
	*J(p.Add(a, u(C))) = 0
	*I(p.Add(a, u(O))) = 0
	D = l0 + aP
	Fn46625(m, D+8, 2, l, b+16, D+48, D+60)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto y
	}
	a6 = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < a6 {
		goto z
	}
	a7 = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, a7)
	a = m.M
z:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a8 {
		goto A
	}
	a9 = *I(p.Add(a, u(n)))
	Fn9058(m, a9)
	a = m.M
A:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ba {
		goto B
	}
	bb = *I(p.Add(a, u(l)))
	Fn9058(m, bb)
	a = m.M
B:
	bc = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+-60)), 0, 4)))
	o = Fn11138(m, b+68, 930037)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	q = Fn11138(m, b+4, 325553)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto h
	}
	E = l0 + bd
	Fn46625(m, E+8, 3, o, q, E+48, E+60)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto C
	}
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bn {
		goto D
	}
	bo = *I(p.Add(a, u(q)))
	Fn9058(m, bo)
	a = m.M
D:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bp {
		goto E
	}
	bq = *I(p.Add(a, u(o)))
	Fn9058(m, bq)
	a = m.M
E:
	br = *I(p.Add(a, u(l0)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+-60)), 0, 4)))
	r = Fn11138(m, b+68, 895462)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	s = Fn11138(m, b+28, 1432221)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto i
	}
	F = l0 + bs
	Fn46625(m, F+8, 0, r, s, F+72, F+84)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto F
	}
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bC {
		goto G
	}
	bD = *I(p.Add(a, u(s)))
	Fn9058(m, bD)
	a = m.M
G:
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bE {
		goto H
	}
	bF = *I(p.Add(a, u(r)))
	Fn9058(m, bF)
	a = m.M
H:
	bG = *I(p.Add(a, u(l0)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG+-60)), 0, 4)))
	t = Fn11138(m, b+68, 930056)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	w = Fn11138(m, b+28, 1432169)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto j
	}
	G = l0 + bH
	Fn46625(m, G+8, 1, t, w, G+72, G+84)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto I
	}
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bR {
		goto J
	}
	bS = *I(p.Add(a, u(w)))
	Fn9058(m, bS)
	a = m.M
J:
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bT {
		goto K
	}
	bU = *I(p.Add(a, u(t)))
	Fn9058(m, bU)
	a = m.M
K:
	bV = *I(p.Add(a, u(l0)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV+-60)), 0, 4)))
	x = Fn11138(m, b+68, 964725)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	y = Fn11138(m, b+28, 1439194)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto k
	}
	H = l0 + bW
	Fn46625(m, H+8, 0, x, y, H+96, H+108)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto L
	}
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < cc {
		goto M
	}
	cd = *I(p.Add(a, u(y)))
	Fn9058(m, cd)
	a = m.M
M:
	ce = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < ce {
		goto N
	}
	cf = *I(p.Add(a, u(x)))
	Fn9058(m, cf)
	a = m.M
N:
	m.G0 = b + 80
	return l0
b:
	return 0
a:
	b6 = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b7 = 11058332
	P = *I(p.Add(a, base.MemoryEA(m, 11058332, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = P
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(P+-60)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, 11058332, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+b8)), 0, 4))) = b9
	ca = Fn46627(m, c+160)
	a = m.M
	cb = Fn46627(m, c+8)
	a = m.M
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto b
l:
	W = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < X {
		goto O
	}
	Y = *I(p.Add(a, u(d)))
	Fn9058(m, Y)
	a = m.M
O:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto a
c:
	aj = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ak {
		goto P
	}
	al = *I(p.Add(a, u(e)))
	Fn9058(m, al)
	a = m.M
P:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto a
n:
	ag = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ah {
		goto Q
	}
	ai = *I(p.Add(a, u(f)))
	Fn9058(m, ai)
	a = m.M
Q:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto c
d:
	aF = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aG {
		goto R
	}
	aH = *I(p.Add(a, u(g)))
	Fn9058(m, aH)
	a = m.M
R:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
q:
	K = 16043996
	goto r
e:
	aC = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aD {
		goto S
	}
	aE = *I(p.Add(a, u(h)))
	Fn9058(m, aE)
	a = m.M
S:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto d
s:
	az = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < aA {
		goto T
	}
	aB = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aB)
	a = m.M
T:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto e
f:
	a3 = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a4 {
		goto U
	}
	a5 = *I(p.Add(a, u(l)))
	Fn9058(m, a5)
	a = m.M
U:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto a
w:
	N = 16043996
	goto x
g:
	a0 = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < a1 {
		goto V
	}
	a2 = *I(p.Add(a, u(n)))
	Fn9058(m, a2)
	a = m.M
V:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto f
y:
	aX = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aY {
		goto W
	}
	aZ = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, aZ)
	a = m.M
W:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto g
h:
	bk = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bl {
		goto X
	}
	bm = *I(p.Add(a, u(o)))
	Fn9058(m, bm)
	a = m.M
X:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
	goto a
C:
	bh = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bi {
		goto Y
	}
	bj = *I(p.Add(a, u(q)))
	Fn9058(m, bj)
	a = m.M
Y:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto h
i:
	bz = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < bA {
		goto Z
	}
	bB = *I(p.Add(a, u(r)))
	Fn9058(m, bB)
	a = m.M
Z:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
F:
	bw = i(m.ExcTag)
	ct = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < bx {
		goto aa
	}
	by = *I(p.Add(a, u(s)))
	Fn9058(m, by)
	a = m.M
aa:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(ct)
		m.ExcPending = 1
	}
	goto i
j:
	bO = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bP {
		goto ab
	}
	bQ = *I(p.Add(a, u(t)))
	Fn9058(m, bQ)
	a = m.M
ab:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
I:
	bL = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bM {
		goto ac
	}
	bN = *I(p.Add(a, u(w)))
	Fn9058(m, bN)
	a = m.M
ac:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto j
k:
	b3 = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < b4 {
		goto ad
	}
	b5 = *I(p.Add(a, u(x)))
	Fn9058(m, b5)
	a = m.M
ad:
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
L:
	b0 = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < b1 {
		goto ae
	}
	b2 = *I(p.Add(a, u(y)))
	Fn9058(m, b2)
	a = m.M
ae:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto k
}
func Fn51999(m *base.Module, l0 int32) int32 {
	a := m.M
	var aG, c, z, af, aH, ag, aI, ah, A, aJ, r, aK, ai, aL, C, aM i
	var aN, aO, aj, aP, aQ, aR, aS, aT, e, aU, aV, D, ak, aW, E, al i
	var aX, F, am, s, an, G, ao, H, aY, K, L, aZ, N, O, a0, a1 i
	var a2, a3, a4, a5, a6, f, a7, a8, P, ap, a9, Q, aq, ba, R, ar i
	var t, as, T, at, U, bb, V, W, bc, X, Y, bd, be, bf, bg, bh i
	var bi, bj, Z, au, bk, bl, bm, av, bn, bo, bp, bq, g, br, bs, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, h, w, l, aw, aa, n, bD i
	var bE, bF, ax, bG, bH, bI, bJ, bK, bL, bM, bN, x, bO, ay, bP, az i
	var bQ, bR, bS, bT, bU, bV, bW, o, y, q, aA, bX, bY, bZ, aB, aC i
	var ab, ac, aD, b0, b1, b2, b3, b4, aE, ad, b5, b6, b7, b8, b9, ca i
	var cb, cc, cd, ce, cf, cg, ch, aF, ci, cj, ck, cl, cm, cn, co, cp i
	var cq, cr, cs, d, ct, cu i
	var ae, cv, cw, cx, cy, cz, cA, cB j
	_, _, _, _, _, _, _, _, _, _, _, _ = a0, a3, bd, bg, bi, bs, bI, bO, bQ, cp, cr, ct
	aG = m.G0
	c = aG - 96
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = z
	af = 40
	base.MemoryFill(m, c+af, i(0), af)
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	*J(p.Add(a, v(u(l0))+1440)) = ae&-524545 | 524288
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = aH
	*I(p.Add(a, v(u(z))+184)) = c + 36
	*I(p.Add(a, v(u(c))+24)) = 7
	*I(p.Add(a, v(u(c))+20)) = 255581
	ag = Fn26321(m, l0, c+20, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if ag != 0 {
		goto k
	}
	d = 0
b:
	*J(p.Add(a, v(u(l0))+1440)) = ae
	ct = Fn46843(m, c+36)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto d
	}
	m.G0 = c + 96
	return d
l:
	cr = Fn9629(m, e)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto d
	}
	d = 0
	goto b
a:
	co = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8))) = ae
	cp = Fn46843(m, c+36)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto d
	}
	{
		m.ExcTag = u(co)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
d:
	return 0
k:
	ah = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 4)))
	if A == 0 {
		d = ah
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 156, 4)))
	if aJ == 0 {
		d = ah
		goto b
	}
	r = 0
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 17821160, 4)))
	ai = Fn14662(m, l0, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if ai == 0 {
		d = r
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	if C == 0 {
		d = r
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 84, 4)))
	if aM == 0 {
		d = r
		goto b
	}
	aN = *I(p.Add(a, u(C)))
	if aN != 0 {
		d = r
		goto b
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, 0, 18390040, 1))))
	if aO != 0 {
		goto g
	}
	aj = *I(p.Add(a, k[29]))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 52, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i) i)(m, aj, l0, c+20)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+20))
	if aR&base.B2i32(aT == 80413) != 1 {
		goto g
	}
	e = Fn9626(m, c+20)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = 0
	ak = Fn64572(m, aV, 65536, D, D)
	a = m.M
	if ak == D {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 3
m:
	aW = *I(p.Add(a, u(e)))
	E = 0
	al = Fn64572(m, aW, 2, E, E)
	a = m.M
	if al == E {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 13573
n:
	aX = *I(p.Add(a, u(e)))
	F = 0
	am = Fn64572(m, aX, 128, F, F)
	a = m.M
	if am == F {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 125
o:
	s = 42
p:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[30]))), 0, 1))))
	if an == 47 {
		goto h
	}
	if an == 92 {
		goto h
	}
	G = -1
	ao = s + G
	if ao != G {
		s = ao
		goto p
	}
	H = G
q:
	aY = *I(p.Add(a, u(e)))
	K = 0
	L = Fn64572(m, aY, 64, K, K)
	a = m.M
	if L == K {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 41 - H
	*I(p.Add(a, u(L))) = H + 505216
r:
	aZ = *I(p.Add(a, u(e)))
	N = 0
	O = Fn64572(m, aZ, 256, N, N)
	a = m.M
	if O == N {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 18
	*I(p.Add(a, u(O))) = 255570
s:
	a0 = Fn9627(m, e, 13573, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto t
	}
	goto l
g:
	a5 = Fn46401(m, l0, 255581)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		d = 1
		goto b
	}
	f = Fn9626(m, c+20)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = 0
	ap = Fn64572(m, a8, 65536, P, P)
	a = m.M
	if ap == P {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 3
u:
	a9 = *I(p.Add(a, u(f)))
	Q = 0
	aq = Fn64572(m, a9, 2, Q, Q)
	a = m.M
	if aq == Q {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 13572
v:
	ba = *I(p.Add(a, u(f)))
	R = 0
	ar = Fn64572(m, ba, 128, R, R)
	a = m.M
	if ar == R {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 134
w:
	t = 42
x:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[30]))), 0, 1))))
	if as == 47 {
		goto i
	}
	if as == 92 {
		goto i
	}
	T = -1
	at = t + T
	if at != T {
		t = at
		goto x
	}
	U = T
y:
	bb = *I(p.Add(a, u(f)))
	V = 0
	W = Fn64572(m, bb, 64, V, V)
	a = m.M
	if W == V {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 41 - U
	*I(p.Add(a, u(W))) = U + 505216
z:
	bc = *I(p.Add(a, u(f)))
	X = 0
	Y = Fn64572(m, bc, 256, X, X)
	a = m.M
	if Y == X {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 18
	*I(p.Add(a, u(Y))) = 255570
A:
	*I(p.Add(a, u(c))) = 1060156
	bd = Fn9627(m, f, 13572, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto B
	}
	bi = Fn9629(m, f)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = 14814388
	Z = 0
	*I(p.Add(a, v(u(c))+16)) = Z
	au = c + 8
	*I(p.Add(a, v(u(c))+12)) = au
	bk = *I(p.Add(a, v(u(A))+156))
	bl = m.T0[bk].(func(*base.Module, i, i, i, i) i)(m, Z, 80300, au, Z)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	av = 1
	if bl != 0 {
		d = av
		goto b
	}
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(bn)
	bo = Fn46333(m, l0, 255581, c+84)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		d = av
		goto b
	}
	bq = i(*B(p.Add(a, v(u(c))+84)))
	if bq == 1 {
		goto C
	}
	g = Fn11138(m, c+20, 1535609)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn12956(m, g, 255581, 7)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto j
	}
	bu = Fn46667(m, l0, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto j
	}
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bz {
		goto D
	}
	bA = *I(p.Add(a, u(g)))
	Fn9058(m, bA)
	a = m.M
D:
	if bu != 0 {
		d = 1
		goto b
	}
C:
	bB = *I(p.Add(a, v(u(c))+12))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	h = 0
	w = c + 8
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if l == bC {
		goto E
	}
	aw = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if h&aw != 0 {
		h = aw
		w = l
		goto e
	}
	n = Fn11138(m, c+20, 1531626)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 8, 4)))
	ax = m.T0[bF].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	bH = Fn9478(m, ax)
	a = m.M
	bI = Fn12956(m, n, ax, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	bK = Fn12956(m, n, 1529864, 11)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
	Fn52000(m, c+84, aa)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	bO = base.B2i32(x < 0)
	if x < 0 {
		goto F
	}
	ay = c + 84
G:
	bP = *I(p.Add(a, v(u(c))+88))
	if x < 0 {
		goto H
	}
	az = x
I:
	bQ = Fn12956(m, bK, ay, az)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto J
	}
	cg = i(*S(p.Add(a, v(u(c))+95)))
	if -1 < cg {
		goto K
	}
	ch = *I(p.Add(a, v(u(c))+84))
	Fn9058(m, ch)
	a = m.M
K:
	aF = Fn46667(m, l0, n)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	cm = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < cm {
		h = aF
		w = l
		goto e
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, cn)
	a = m.M
	h = aF
	w = l
	goto e
h:
	H = s
	goto q
t:
	a2 = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = Fn9629(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto a
i:
	U = t
	goto y
B:
	bf = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = Fn9629(m, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
j:
	bw = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bx {
		goto L
	}
	by = *I(p.Add(a, u(g)))
	Fn9058(m, by)
	a = m.M
L:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
c:
	cj = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ck = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < ck {
		goto M
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, cl)
	a = m.M
M:
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
E:
	bV = *I(p.Add(a, v(u(c))+12))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	o = h
	y = c + 8
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if q != bW {
		goto N
	}
	aA = 1
	if o&aA != 0 {
		aB = aA
		goto O
	}
	bX = *I(p.Add(a, k[29]))
	bY = Fn46524(m, bX, l0, 80413)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aB = bY
O:
	aC = *I(p.Add(a, v(u(c))+8))
	if aC == 14814388 {
		goto P
	}
	ab = aC
Q:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	aD = *I(p.Add(a, u(ab)))
	if ac == 0 {
		goto R
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4)))
	m.T0[b1].(func(*base.Module, i))(m, ac)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
R:
	if aD != 14814388 {
		ab = aD
		goto Q
	}
P:
	*I(p.Add(a, v(u(c))+8)) = 14814388
	*I(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, v(u(c))+12)) = c + 8
	b3 = Fn46675(m, l0, aB)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d = b3
	goto b
J:
	bS = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	if -1 < bT {
		goto S
	}
	bU = *I(p.Add(a, v(u(c))+84))
	Fn9058(m, bU)
	a = m.M
S:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto c
F:
	ay = bN
	goto G
H:
	az = bP
	goto I
N:
	aE = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if o&aE != 0 {
		o = aE
		y = q
		goto f
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	if b5 == 0 {
		goto T
	}
	b6 = *I(p.Add(a, u(ad)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 12, 4)))
	m.T0[b7].(func(*base.Module, i, i))(m, c+20, ad)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = Fn46667(m, l0, c+20)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto U
	}
	ce = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < ce {
		goto V
	}
	cf = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, cf)
	a = m.M
V:
	if b9 != 0 {
		o = 1
		y = q
		goto f
	}
T:
	o = 0
	y = q
	goto f
U:
	cb = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < cc {
		goto W
	}
	cd = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, cd)
	a = m.M
W:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn53298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var at, bX, c, V, bY, W, bZ, au, b0, l, av, b1, aw, ax, ay, az i
	var b2, aA, X, aB, b3, aC, Y, t, b4, Z, aD, aE, aF, aa, b5, ab i
	var w, b6, aG, b7, aH, x, ac, ad, aI, aJ, b8, aK, ae, aL, b9, ca i
	var y, cb, cc, d, aM, aN, cd, ce, cf, cg, ch, ci, z, A, C, D i
	var aO, o, E, aP, cj, aQ, aR, aS, aT, ck, aU, af, aV, cl, cm, cn i
	var aW, co, ag, cp, F, cq, ah, aX, aY, cr, aZ, cs, ct, cu, q, G i
	var a0, a1, a2, a3, cv, a4, a5, a6, a7, cw, a8, ai, a9, cx, cy, ba i
	var K, L, bb, bc, bd, be, cz, cA, bf, bg, aj, ak, al, cB, am, bh i
	var bi, cC, cD, r, bj, cE, an, bk, bl, cF, bm, bn, N, e, cG, cH i
	var cI, cJ, cK, cL, cM, cN, bo, O, ao, bp, bq, cO, br, n, s, bs i
	var cP, ap, bt, bu, cQ, bv, bw, P, f, cR, cS, cT, cU, cV, cW, cX i
	var cY, bx, by, bz, cZ, c0, c1, c2, c3, c4, c5, c6, c7, Q, bA, bB i
	var c8, aq, c9, bC, R, bD, bE, da, bF, bG, ar, db, dc, bH, dd, de i
	var S, bI, bJ, df, bK, dg, dh, T, bL, bM, bN, di, dj, as, dk, dl i
	var bO, dm, dn, do i
	var dp, dq, dr, ds, g, bP, bQ, bR, bS, bT, bU, bV, bW j
	at = 0
	bX = m.G0
	c = bX - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 52, 56))) = at
	V = Fn53374(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 76, 80))) = 2319
	*I(p.Add(a, v(u(c))+72)) = 509650
	dp = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+32)) = dp
	W = V + 128
	Fn58611(m, W, 0, c+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	au = Fn53755(m, l4, 8)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(au), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA32(m, u(au), 4, 8))) = 128
	l = c + 44
	av = *I(p.Add(a, base.MemoryEA32(m, u(V), 112, 116)))
	b1 = i(*B(p.Add(a, base.MemoryEA32(m, u(c+50), 0, 1))))
	aw = i(u(av)>>6) & 15
	if aw != 0 {
		goto k
	}
	ax = 16384
l:
	ay = ax & 130560
	az = b1<<16&-131072 | ay
	b2 = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	aA = i(u(av)>>1) & 15
	if aA != 0 {
		goto m
	}
	X = az & 16645632
	aB = ay
n:
	*H(p.Add(a, base.MemoryEA32(m, u(l), 4, 6))) = h(X)
	b3 = i(u(X) >> 16)
	*B(p.Add(a, base.MemoryEA32(m, u(c+50), 0, 1))) = b(b3)
	*I(p.Add(a, u(l))) = aB | b2&-131072
	aC = 0
	if l1 == aC {
		ab = at
		w = aC
		goto c
	}
	*I(p.Add(a, v(u(c))+64)) = l0
	*I(p.Add(a, v(u(c))+68)) = l1
	*I(p.Add(a, v(u(c))+76)) = 2325
	*I(p.Add(a, v(u(c))+72)) = 509650
	dq = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+24)) = dq
	Y = 0
	t = Fn53750(m, c+64, l, 4, Y, Y, c+24, l4, Y)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA32(m, u(t), 184, 188)))
	aD = Z + l2
	aE = i(*H(p.Add(a, base.MemoryEA32(m, u(Z), 24, 26))))
	aF = 8
	if base.B2i32(l0 == 0)&base.B2i32(l1 == 5) != 0 {
		goto o
	}
	aa = 6
p:
	if (aE<<(uint(aF)%32)|i(u(aE)>>(uint(aF)%32)))&65535 == aa {
		ab = aD
		w = t
		goto c
	}
	Fn53495(m, t, Z, aa, l4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ab = aD
	w = t
c:
	b6 = 0
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4)))))
	if aG == b6 {
		goto q
	}
	if aG != -268435456 {
		goto d
	}
q:
	if l0 != 0 {
		goto d
	}
	Fn56603(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
d:
	if l3 != 0 {
		goto r
	}
	if u(l0+50800016) < 50800000 {
		ae = 1
		goto e
	}
	aH = 0
	x = *I(p.Add(a, base.MemoryEA32(m, 0, 18516644, 18516648)))
	if x == aH {
		ae = aH
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA32(m, u(x), 4, 8)))
	ad = *I(p.Add(a, u(x)))
	if ac != ad {
		goto s
	}
	aK = 0
t:
	ae = aK
e:
	aL = 2
	b9 = Fn53299(m, c+52, l0, aL, ae, l4, aL)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		bO = 0
		goto f
	}
r:
	y = 0
	*I(p.Add(a, v(u(c))+68)) = y
	*I(p.Add(a, v(u(c))+64)) = l0
	*I(p.Add(a, v(u(c))+76)) = 204
	*I(p.Add(a, v(u(c))+72)) = 509650
	dr = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+16)) = dr
	cb = Fn53750(m, c+64, l, 4, y, y, c+16, l4, y)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA32(m, u(cb), 184, 188)))
	aM = d + 134
	aN = d + 38
	cd = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 135, 136))))
	ce = i(*B(p.Add(a, v(u(d))+134)))
	cf = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 136, 137))))
	cg = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 137, 138))))
	if cd|ce|cf|cg != 0 {
		goto g
	}
	ch = 0
	ci = *I(p.Add(a, base.MemoryEA32(m, 0, 14870640, 14870644)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u((ch-ci)&aN)), 34, 4)))
	A = 24
	C = 65280
	D = 8
	aO = z<<(uint(A)%32) | z&C<<(uint(D)%32) | (i(u(z)>>(uint(D)%32))&C | i(u(z)>>(uint(A)%32)))
	o = c + 64
	E = *I(p.Add(a, v(u(d))+54))
	aP = E<<(uint(A)%32) | E&C<<(uint(D)%32) | (i(u(E)>>(uint(D)%32))&C | i(u(E)>>(uint(A)%32)))
	cj = i(*B(p.Add(a, base.MemoryEA32(m, u(c+70), 0, 1))))
	aQ = i(u(aP)>>6) & 15
	if aQ != 0 {
		goto u
	}
	aR = 16384
v:
	aS = aR & 130560
	aT = cj<<16&-131072 | aS
	ck = *I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4)))
	aU = i(u(aP)>>1) & 15
	if aU != 0 {
		goto w
	}
	af = aT & 16645632
	aV = aS
x:
	*H(p.Add(a, base.MemoryEA32(m, u(o), 4, 6))) = h(af)
	cl = i(u(af) >> 16)
	*B(p.Add(a, base.MemoryEA32(m, u(c+70), 0, 1))) = b(cl)
	*I(p.Add(a, u(o))) = aV | ck&-131072
	cm = Fn53300(m, aO, o, 0, l4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+76)) = cm
	*I(p.Add(a, v(u(c))+72)) = aO
	aW = Fn53301(m, c+72, o, 4, l4, l4)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aW == 0 {
		as = w
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA32(m, u(aW), 184, 188)))
	Fn57541(m, ag+24, 3, 2, l4)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	F = 0
y:
	cq = *I(p.Add(a, u(o)))
	ah = *I(p.Add(a, k[31]))
	if u(ah) < 32769 {
		goto z
	}
	aX = 4194304
A:
	if u(ah) < 16385 {
		goto B
	}
	aY = aX
C:
	cr = base.I32_div_u_s(aY, ah)
	aZ = cr<<1&16777212 + 64
	cs = base.I32_div_u_s(cq&131071+-60, aZ)
	if u(cs) <= u(F) {
		goto D
	}
	Fn57542(m, ag+50+aZ*F, 0, l4)
	a = m.M
	ct = m.ExcPending
	if ct == 0 {
		F = F + 1
		goto y
	}
a:
	return 0
k:
	ax = i(512) << (uint(aw) % 32)
	goto l
m:
	X = az | 131072
	aB = i(512) << (uint(aA) % 32) & 130048
	goto n
o:
	aa = 7
	goto p
E:
	Fn58989(m, 869971, 509650, 2086)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 80
	return bO
s:
	aI = Fn9494(m, ad, l0, (ac-ad)>>2)
	a = m.M
	if aI != 0 {
		goto H
	}
	aJ = ac
I:
	b8 = *I(p.Add(a, v(u(x))+4))
	aK = base.B2i32(aJ != b8)
	goto t
H:
	aJ = aI
	goto I
b:
	if l3 != 0 {
		goto J
	}
	dk = *I(p.Add(a, v(u(c))+52))
	Fn53483(m, l0, dk)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
J:
	bO = as
	goto f
g:
	q = c + 64
	G = *I(p.Add(a, v(u(d))+54))
	a0 = 24
	a1 = 65280
	a2 = 8
	a3 = G<<(uint(a0)%32) | G&a1<<(uint(a2)%32) | (i(u(G)>>(uint(a2)%32))&a1 | i(u(G)>>(uint(a0)%32)))
	cv = i(*B(p.Add(a, base.MemoryEA32(m, u(c+70), 0, 1))))
	a4 = i(u(a3)>>6) & 15
	if a4 != 0 {
		goto K
	}
	a5 = 16384
L:
	a6 = a5 & 130560
	a7 = cv<<16&-131072 | a6
	cw = *I(p.Add(a, base.MemoryEA32(m, u(q), 0, 4)))
	a8 = i(u(a3)>>1) & 15
	if a8 != 0 {
		goto M
	}
	ai = a7 & 16645632
	a9 = a6
N:
	*H(p.Add(a, base.MemoryEA32(m, u(q), 4, 6))) = h(ai)
	cx = i(u(ai) >> 16)
	*B(p.Add(a, base.MemoryEA32(m, u(c+70), 0, 1))) = b(cx)
	*I(p.Add(a, u(q))) = a9 | cw&-131072
	cy = 0
	ba = *I(p.Add(a, base.MemoryEA32(m, 0, 14870640, 14870644)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aN&(cy-ba))), 34, 4)))
	L = *I(p.Add(a, base.MemoryEA32(m, u(d), 138, 142)))
	bb = 24
	bc = 65280
	bd = 8
	be = L<<(uint(bb)%32) | L&bc<<(uint(bd)%32) | (i(u(L)>>(uint(bd)%32))&bc | i(u(L)>>(uint(bb)%32)))
	if be == -1 {
		goto O
	}
	cz = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 142, 143))))
	cA = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 143, 144))))
	if u(cz<<8|cA) <= 37 {
		goto G
	}
O:
	if u((ba+-1)&(d+138)) <= 37 {
		goto F
	}
	*I(p.Add(a, v(u(c))+60)) = be
	bf = 24
	bg = 65280
	aj = 8
	*I(p.Add(a, v(u(c))+56)) = K<<(uint(bf)%32) | K&bg<<(uint(aj)%32) | (i(u(K)>>(uint(aj)%32))&bg | i(u(K)>>(uint(bf)%32)))
	*I(p.Add(a, v(u(c))+76)) = 2078
	*I(p.Add(a, v(u(c))+72)) = 509650
	ds = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+8)) = ds
	ak = 0
	al = Fn53750(m, c+56, q, 4, ak, ak, c+aj, l4, ak)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA32(m, u(al), 184, 188)))
	bh = i(*H(p.Add(a, base.MemoryEA32(m, u(am), 24, 26))))
	bi = 8
	if (bh<<(uint(bi)%32)|i(u(bh)>>(uint(bi)%32)))&65535 == 3 {
		r = am
		goto P
	}
	Fn53495(m, al, am, 3, l4)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, v(u(al))+184))
	r = cD
P:
	bj = 0
	cE = *I(p.Add(a, u(q)))
	an = *I(p.Add(a, k[31]))
	if u(an) < 32769 {
		goto Q
	}
	bk = 4194304
R:
	if u(an) < 16385 {
		goto S
	}
	bl = bk
T:
	cF = base.I32_div_u_s(bl, an)
	bm = cF<<1&16777212 + 64
	bn = base.I32_div_u_s(cE&131071+-60, bm)
	if u(bn) <= u(bj) {
		goto h
	}
	N = bj
U:
	e = r + 50 + N*bm
	cG = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1, 2))))
	cH = i(*B(p.Add(a, u(e))))
	cI = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 2, 3))))
	cJ = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 3, 4))))
	cK = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 4, 5))))
	cL = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 5, 6))))
	cM = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 6, 7))))
	cN = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 7, 8))))
	if cG|cH|cI|cJ|cK|cL|cM|cN != 0 {
		goto V
	}
	O = N
W:
	if O == -1 {
		goto E
	}
	ao = *I(p.Add(a, k[31]))
	if u(ao) < 32769 {
		goto X
	}
	bp = 4194304
Y:
	if u(ao) < 16385 {
		goto Z
	}
	bq = bp
aa:
	cO = base.I32_div_u_s(bq, ao)
	br = 1
	n = r + (cO<<(uint(br)%32)&16777212+64)*O
	s = n + 50
	bs = O + br
	cP = *I(p.Add(a, u(q)))
	ap = *I(p.Add(a, k[31]))
	if u(ap) < 32769 {
		goto ab
	}
	bt = 4194304
ac:
	if u(ap) < 16385 {
		goto ad
	}
	bu = bt
ae:
	cQ = base.I32_div_u_s(bu, ap)
	bv = cQ<<1&16777212 + 64
	bw = base.I32_div_u_s(cP&131071+-60, bv)
	if u(bw) <= u(bs) {
		goto i
	}
	P = bs
af:
	f = r + 50 + P*bv
	cR = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 1, 2))))
	cS = i(*B(p.Add(a, u(f))))
	cT = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 2, 3))))
	cU = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 3, 4))))
	cV = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 4, 5))))
	cW = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 5, 6))))
	cX = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 6, 7))))
	cY = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 7, 8))))
	if cR|cS|cT|cU|cV|cW|cX|cY != 0 {
		goto ag
	}
	by = P
ah:
	if by != -1 {
		goto ai
	}
	bz = r + 38
	Fn54504(m, aM, bz, l4)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn54500(m, d+118, bz, l4)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
ai:
	g = *J(p.Add(a, v(u(d))+110))
	bP = 56
	bQ = 65280
	bR = 40
	bS = 16711680
	bT = 24
	bU = 4278190080
	bV = 8
	bW = g<<(uint(bP)%64) | g&bQ<<(uint(bR)%64) | (g&bS<<(uint(bT)%64) | g&bU<<(uint(bV)%64)) | (j(v(g)>>(uint(bV)%64))&bU | j(v(g)>>(uint(bT)%64))&bS | (j(v(g)>>(uint(bR)%64))&bQ | j(v(g)>>(uint(bP)%64))))
	Fn57542(m, d+110, bW+1, l4)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn57542(m, s, bW, l4)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn57541(m, n+58, 0, 4, l4)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn53286(m, n+62, l4)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn53286(m, n+78, l4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn53286(m, n+94, l4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn57541(m, n+110, 97937874, 4, l4)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Q = *I(p.Add(a, k[31]))
	if u(Q) < 32769 {
		goto aj
	}
	bA = 4194304
ak:
	if u(Q) < 16385 {
		goto al
	}
	bB = bA
am:
	c8 = base.I32_div_u_s(bB, Q)
	if u(c8) < 2 {
		bF = Q
		goto an
	}
	aq = 0
ao:
	Fn57541(m, n+114+aq<<2, -1, 4, l4)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bC = aq + 1
	R = *I(p.Add(a, k[31]))
	if u(R) < 32769 {
		goto ap
	}
	bD = 4194304
aq:
	if u(R) < 16385 {
		goto ar
	}
	bE = bD
as:
	da = base.I32_div_u_s(bE, R)
	if u(bC) < u(i(u(da)>>1)) {
		aq = bC
		goto ao
	}
	bF = R
an:
	if l1 != 0 {
		S = ab
		bI = bF
		bJ = w
		goto j
	}
	bG = 0
	ar = Fn53303(m, V, l, s, bG, 111, 4, l4, l4)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if ar != 0 {
		goto at
	}
	Fn53304(m, l0, l, s, l4)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	as = bG
	goto b
u:
	aR = i(512) << (uint(aQ) % 32)
	goto v
w:
	af = aT | 131072
	aV = i(512) << (uint(aU) % 32) & 130048
	goto x
D:
	Fn54500(m, aM, ag+38, l4)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto g
z:
	aX = 2097152
	goto A
B:
	aY = 1048576
	goto C
K:
	a5 = i(512) << (uint(a4) % 32)
	goto L
M:
	ai = a7 | 131072
	a9 = i(512) << (uint(a8) % 32) & 130048
	goto N
h:
	O = -1
	goto W
Q:
	bk = 2097152
	goto R
S:
	bl = 1048576
	goto T
V:
	bo = N + 1
	if u(bo) < u(bn) {
		N = bo
		goto U
	}
	goto h
X:
	bp = 2097152
	goto Y
Z:
	bq = 1048576
	goto aa
i:
	by = -1
	goto ah
ab:
	bt = 2097152
	goto ac
ad:
	bu = 1048576
	goto ae
ag:
	bx = P + 1
	if u(bx) < u(bw) {
		P = bx
		goto af
	}
	goto i
aj:
	bA = 2097152
	goto ak
al:
	bB = 1048576
	goto am
ap:
	bD = 2097152
	goto aq
ar:
	bE = 1048576
	goto as
j:
	Fn57541(m, S+8, (bI+-1)&s, 2, l4)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bK = 4
	dg = 0
	dh = *I(p.Add(a, k[31]))
	T = *I(p.Add(a, base.MemoryEA(m, v(u((dg-dh)&s)), 4, 4)))
	bL = 24
	bM = 65280
	bN = 8
	Fn57541(m, S+bK, T<<(uint(bL)%32)|T&bM<<(uint(bN)%32)|(i(u(T)>>(uint(bN)%32))&bM|i(u(T)>>(uint(bL)%32))), bK, l4)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn57541(m, S, l0, 4, l4)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	as = bJ
	goto b
at:
	bH = *I(p.Add(a, base.MemoryEA32(m, u(ar), 184, 188)))
	Fn57541(m, bH+24, 6, 2, l4)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *I(p.Add(a, k[31]))
	S = bH + l2
	bI = de
	bJ = ar
	goto j
}
func Fn53432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, c, O, au, av, aw, ax, ay, y, az, P, aA, aB, z, aC, d i
	var A, Q, R, aD, aE, aF, C, D, T, aG, aH, aI, aJ, U, aK, aL i
	var aM, aN, aO, aP, aQ, g, aR, l, aS, aT, aU, n, aV, V, aW, W i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, X, be, bf, bg, bh, bi, Y, e, bj, E, bk, F, o, q, Z i
	var bl, bm, bn, bo, bp, bq, aa, br, bs, bt, ab, ac, ad, bu, bv, bw i
	var bx, ae, by, bz, bA, bB, bC, bD, af, ag, ah, bE, bF, bG, bH, bI i
	var bJ, r, bK, ai, bL, aj, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, G, b6, b7, s, b8, K i
	var ak, t, al, b9, ca, cb, am, cc, L, w, cd, x, ce, f, N, an i
	var cf, cg, ao, ch, ap, ci, cj, aq, ar, ck, cl, cm, cn, co, cp, cq i
	var cr, as, cs, ct, cu, cv, cw, cx, cy i
	var cz, cA, cB, cC, cD, cE, cF, cG, cH j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aA, aG, aM, aP, aS, aV, aX, aZ, a2, a5, bj, bm, bE, bG, bK, bM
	_, _, _, _ = b2, b4, b8, cd
	at = m.G0
	c = at - 4240
	m.G0 = c
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if O < 0 {
		goto m
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4))) = au
	cz = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = cz
	y = O
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = 0
	az = *I(p.Add(a, v(u(l1))+4))
	if base.I32_extend8_s(y) < 0 {
		goto o
	}
	P = y & 255
p:
	if P != 0 {
		goto q
	}
	aA = Fn9646(m, l0, 9359917)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < ct {
		goto r
	}
	cu = *I(p.Add(a, v(u(c))+192))
	cv = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
r:
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cw {
		goto s
	}
	cx = *I(p.Add(a, v(u(c))+208))
	cy = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
s:
	m.G0 = c + 4240
	return
m:
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, c+208, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		ay = i(*B(p.Add(a, v(u(l1))+11)))
		y = ay
		goto n
	}
t:
	return
d:
	cH = *J(p.Add(a, v(u(c))+192))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = cH
	as = c + 200
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = cs
	*I(p.Add(a, u(as))) = 0
	*J(p.Add(a, v(u(c))+192)) = 0
	goto j
a:
	cl = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < cm {
		goto u
	}
	cn = *I(p.Add(a, v(u(c))+192))
	co = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, cn, co&2147483647)
	a = m.M
u:
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cp {
		goto v
	}
	cq = *I(p.Add(a, v(u(c))+208))
	cr = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	goto t
q:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if d < 0 {
		goto w
	}
	A = d
x:
	if u(A) < 2 {
		C = d
		D = z
		goto k
	}
	if d < 0 {
		goto y
	}
	Q = c + 208
z:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+A+-1)), 0, 1))))
	if R == 92 {
		goto A
	}
	if R != 47 {
		C = d
		D = z
		goto k
	}
A:
	Fn53198(m, c+208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(c))+208))
	aF = i(*B(p.Add(a, v(u(c))+219)))
	C = aF
	D = aE
k:
	if base.I32_extend8_s(C) < 0 {
		goto B
	}
	T = c + 208
C:
	aG = Fn57587(m, T, c+4238, c+4232)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(c))+208))
	aJ = i(*S(p.Add(a, v(u(c))+219)))
	if aJ < 0 {
		goto D
	}
	U = c + 208
E:
	aK = Fn52236(m, c+224, U, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto F
	}
	aM = Fn7951(m, c+192, c+224)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
f:
	G = *I(p.Add(a, v(u(c))+192))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706336, 1))))
	if b6 != 1 {
		L = G
		goto l
	}
	b7 = *I(p.Add(a, v(u(c))+196))
	s = i(*S(p.Add(a, v(u(c))+203)))
	b8 = base.B2i32(s < 0)
	if s < 0 {
		goto G
	}
	K = s
H:
	if K == 0 {
		L = G
		goto l
	}
	if s < 0 {
		goto I
	}
	ak = c + 192
J:
	t = ak
	al = K
K:
	b9 = *I(p.Add(a, base.MemoryEA(m, 40, 16043552, 4)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(b9+ca)), 0, 1))))
	*B(p.Add(a, u(t))) = b(cb)
	am = al + -1
	if am != 0 {
		t = t + 1
		al = am
		goto K
	}
	cc = *I(p.Add(a, v(u(c))+192))
	L = cc
l:
	w = i(*S(p.Add(a, v(u(c))+203)))
	cd = base.B2i32(w < 0)
	if w < 0 {
		goto L
	}
	x = c + 192
M:
	ce = *I(p.Add(a, v(u(c))+196))
	if w < 0 {
		goto N
	}
	f = w
O:
	N = x + f
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+-1)), 0, 1))))
	if an == 47 {
		goto d
	}
	if an == 92 {
		goto d
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4232, 4)))
	switch cf {
	case 0, 1, 2, 3, 4:
		goto P
	case 5, 7:
		goto d
	default:
	}
b:
	Fn53433(m, c+192)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto d
o:
	P = az
	goto p
w:
	A = aC
	goto x
y:
	Q = z
	goto z
B:
	T = D
	goto C
D:
	U = aI
	goto E
F:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4238, 1))))
	if aO != 1 {
		goto Q
	}
	if l2 == 0 {
		goto R
	}
	aP = Fn9696(m, c+192, c+208)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto f
S:
	b2 = Fn59015(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn9646(m, l0, 9359917)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto j
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
	a7 = i(*S(p.Add(a, v(u(c))+219)))
	if a7 < 0 {
		goto T
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = a8
	cB = *J(p.Add(a, v(u(c))+208))
	*J(p.Add(a, v(u(c))+8)) = cB
g:
	bc = *I(p.Add(a, v(u(c))+8))
	bd = i(*S(p.Add(a, v(u(c))+19)))
	if bd < 0 {
		goto U
	}
	X = c + 8
V:
	be = Fn57620(m, X)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	if be == 0 {
		goto W
	}
	bg = *I(p.Add(a, v(u(c))+8))
	bh = i(*B(p.Add(a, v(u(c))+19)))
	af = bh
	ag = bg
X:
	if base.I32_extend8_s(af) < 0 {
		goto Y
	}
	ah = c + 8
Z:
	bE = Fn52236(m, c+224, ah, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto e
	}
	bG = Fn7951(m, c+192, c+224)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto e
	}
	Fn53433(m, c+192)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto e
	}
	bJ = *I(p.Add(a, v(u(c))+24))
	r = i(*S(p.Add(a, v(u(c))+35)))
	bK = base.B2i32(r < 0)
	if r < 0 {
		goto aa
	}
	ai = c + 24
ab:
	bL = *I(p.Add(a, v(u(c))+28))
	if r < 0 {
		goto ac
	}
	aj = r
ad:
	bM = Fn7953(m, c+192, ai, aj)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto e
	}
	bW = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bW {
		goto ae
	}
	bX = *I(p.Add(a, v(u(c))+8))
	bY = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bX, bY&2147483647)
	a = m.M
ae:
	bZ = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < bZ {
		goto f
	}
	b0 = *I(p.Add(a, v(u(c))+24))
	b1 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, b0, b1&2147483647)
	a = m.M
	goto f
R:
	g = Fn52838(m, c+40, 3, 12114)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	l = g + 4
	aS = Fn9639(m, l, 1494455, 13)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto h
	}
	aU = *I(p.Add(a, u(l1)))
	n = i(*S(p.Add(a, v(u(l1))+11)))
	aV = base.B2i32(n < 0)
	if n < 0 {
		goto af
	}
	V = l1
ag:
	aW = *I(p.Add(a, v(u(l1))+4))
	if n < 0 {
		goto ah
	}
	W = n
ai:
	aX = Fn9639(m, l, V, W)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto h
	}
	aZ = Fn9639(m, l, 1521966, 24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto h
	}
	a1 = *I(p.Add(a, v(u(c))+v(k[32])))
	a2 = Fn8117(m, l, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		goto S
	}
h:
	a4 = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn59015(m, g)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
af:
	V = aU
	goto ag
ah:
	W = aW
	goto ai
i:
	bS = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < bT {
		goto aj
	}
	bU = *I(p.Add(a, v(u(c))+24))
	bV = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
aj:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto a
T:
	a9 = *I(p.Add(a, v(u(c))+208))
	ba = *I(p.Add(a, v(u(c))+212))
	Fn7948(m, c+8, a9, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto i
	}
	goto g
c:
	bA = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bB {
		goto ak
	}
	bC = *I(p.Add(a, v(u(c))+8))
	bD = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto i
U:
	X = bc
	goto V
W:
	Fn53198(m, c+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	Y = *I(p.Add(a, v(u(c))+8))
	e = i(*S(p.Add(a, v(u(c))+19)))
	bj = base.B2i32(e < 0)
	if e < 0 {
		goto al
	}
	E = c + 8
am:
	bk = *I(p.Add(a, v(u(c))+12))
	if e < 0 {
		goto an
	}
	F = e
ao:
	o = F + 1
ap:
	if o == 1 {
		goto aq
	}
	q = o + -1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+o+-2)), 0, 1))))
	if Z == 92 {
		goto ar
	}
	if Z != 47 {
		o = q
		goto ap
	}
ar:
	if q != 0 {
		goto as
	}
aq:
	if F != 1 {
		goto at
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bl == 46 {
		af = e
		ag = Y
		goto X
	}
at:
	bm = Fn9696(m, c+24, c+208)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	bo = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bo {
		goto au
	}
	*I(p.Add(a, v(u(c))+12)) = 1
	bp = *I(p.Add(a, v(u(c))+8))
	aa = bp
av:
	br = 46
	*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))) = h(br)
	Fn7959(m, c+8, 47)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	goto g
al:
	E = Y
	goto am
an:
	F = bk
	goto ao
as:
	bt = *I(p.Add(a, v(u(c))+212))
	ab = i(*S(p.Add(a, v(u(c))+219)))
	if ab < 0 {
		goto aw
	}
	ac = ab
ax:
	ad = Fn7955(m, c+40, c+208, q, ac, c+4239)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	bv = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < bv {
		goto ay
	}
	bw = *I(p.Add(a, v(u(c))+24))
	bx = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bw, bx&2147483647)
	a = m.M
ay:
	ae = 8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = by
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = cC
	Fn7968(m, c+ae, q, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	goto g
au:
	bq = 1
	*B(p.Add(a, v(u(c))+19)) = b(bq)
	aa = c + 8
	goto av
aw:
	ac = bt
	goto ax
e:
	bO = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bP {
		goto az
	}
	bQ = *I(p.Add(a, v(u(c))+8))
	bR = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bQ, bR&2147483647)
	a = m.M
az:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto i
Y:
	ah = ag
	goto Z
aa:
	ai = bJ
	goto ab
ac:
	aj = bL
	goto ad
G:
	K = b7
	goto H
I:
	ak = G
	goto J
L:
	x = L
	goto M
N:
	f = ce
	goto O
P:
	if u(f) < 5 {
		goto b
	}
	cg = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+-4)), 0, 1))))
	if cg != 46 {
		goto b
	}
	ao = x + (f + -3)
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if ch == 46 {
		goto b
	}
	ap = x + (f + -2)
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if ci == 46 {
		goto b
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+-1)), 0, 1))))
	if cj == 46 {
		goto b
	}
	aq = i(*B(p.Add(a, u(ao))))
	if aq == 47 {
		goto b
	}
	if aq == 92 {
		goto b
	}
	ar = i(*B(p.Add(a, u(ap))))
	if ar == 92 {
		goto b
	}
	if ar != 47 {
		goto d
	}
	goto b
	goto b
}
func Fn53650(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, aK, c, aL, ad, aM, d, t, n, g, o, q, aN, aO, aP, ae i
	var aQ, aR, aS, aT, af, aU, e, aV, aW, w, ag, aX, x, ah, aY, y i
	var z, aZ, A, ai, r, aj, C, ak, D, a0, E, F, a1, G, H, a2 i
	var a3, a4, a5, a6, K, a7, a8, a9, ba, bb, bc, al, bd, f, be, bf i
	var L, am, bg, N, an, bh, O, P, bi, Q, ao, s, ap, R, aq, S i
	var bj, T, W, bk, X, Y, bl, bm, bn, bo, bp, bq, Z, br, bs, bt i
	var bu, bv, l, bw, ar, bx, by, bz, as, bA, bB, bC, at, bD, bE, bF i
	var bG, aa, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca i
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, au, av, cm, ab, cn i
	var co, cp, cq, cr, aw, cs, ct, h, cu, cv, cw, cx, cy, cz, cA, ax i
	var cB, ay, cC, cD, az, cE, cF, cG i
	var aA, aB, cH, cI, cJ, aC, aD, cK, cL, cM, cN, aE, aF, cO, ac, aG j
	var cP, aH, aI, cQ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM, aN, a2, a5, bl, bo, bs, bt, bv, bx, bA, bB, bE, bI, bK, bM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bO, bQ, bS, bU, bW, bY, b1, b3, b6, b8, cb, cd, cg, cj, ck, cm
	_, _, _, _ = cs, cB, cC, cE
	aJ = 0
	aK = m.G0
	c = aK - 176
	m.G0 = c
	aL = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427032, 1))))
	if aL&8 == aJ {
		goto g
	}
	ad = 0
	aM = 18436600
	aA = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ad, i(18436600), 8)))))
	aB = aA + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ad, i(18436600), 8))), v(aB))
	cH = *J(p.Add(a, base.MemoryEA(m, 0, 18436608, 8)))
	if aA < cH {
		goto g
	}
	*J(p.Add(a, k[33])) = aB
g:
	d = c + 28
	t = 0
	n = t
	g = t
	o = t
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	aN = 0
	aO = *I(p.Add(a, k[31]))
	aP = base.I32_div_u_s(i(1048576), aO)
	ae = base.I32_div_u_s(q, aP)
	aQ = i(*B(p.Add(a, k[34])))
	if aQ != 0 {
		K = q
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if q != aR {
		K = q
		goto e
	}
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8952), 4)))))
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9016), 4)))))
	af = *I(p.Add(a, v(u(l0))+240))
	aU = base.I32_div_u_s(af, i(20))
	if u(aU) <= u(aS+aT) {
		K = af
		goto e
	}
	e = Fn9626(m, c+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = 0
	ag = Fn64572(m, aW, 65536, w, w)
	a = m.M
	if ag == w {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 1
p:
	aX = *I(p.Add(a, u(e)))
	x = 0
	ah = Fn64572(m, aX, 2, x, x)
	a = m.M
	if ah == x {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 13962
q:
	aY = *I(p.Add(a, u(e)))
	y = 0
	z = Fn64572(m, aY, 512, y, y)
	a = m.M
	if z == y {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 6
	*I(p.Add(a, u(z))) = 1007706
r:
	aZ = *I(p.Add(a, u(e)))
	A = 0
	ai = Fn64572(m, aZ, 128, A, A)
	a = m.M
	if ai == A {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1264
s:
	r = 44
t:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[35]))), 0, 1))))
	if aj == 47 {
		goto i
	}
	if aj == 92 {
		goto i
	}
	C = -1
	ak = r + C
	if ak != C {
		r = ak
		goto t
	}
	D = C
u:
	a0 = *I(p.Add(a, u(e)))
	E = 0
	F = Fn64572(m, a0, 64, E, E)
	a = m.M
	if F == E {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 43 - D
	*I(p.Add(a, u(F))) = D + 504032
v:
	a1 = *I(p.Add(a, u(e)))
	G = 0
	H = Fn64572(m, a1, 256, G, G)
	a = m.M
	if H == G {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 38
	*I(p.Add(a, u(H))) = 114090
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = ae
	*I(p.Add(a, v(u(c))+16)) = 1466010
	a2 = Fn9627(m, e, 13962, c+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto x
	}
	cE = Fn9629(m, e)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn58989(m, 308477, 504031, 1265)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = i(*B(p.Add(a, k[34])))
	if a7 != 0 {
		goto f
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if K != a8 {
		goto f
	}
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8952), 4)))))
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(9016), 4)))))
	bb = *I(p.Add(a, v(u(l0))+240))
	bc = base.I32_div_u_s(bb, i(3))
	if u(bc) <= u(a9+ba) {
		goto f
	}
	al = 1
	bd = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, i(0), i(18406436), 1)), 255, base.Ui32(al)))
	if bd&al != 0 {
		goto c
	}
	f = Fn9626(m, c+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = 0
	am = Fn64572(m, bf, 65536, L, L)
	a = m.M
	if am == L {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 2
y:
	bg = *I(p.Add(a, u(f)))
	N = 0
	an = Fn64572(m, bg, 2, N, N)
	a = m.M
	if an == N {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 13961
z:
	bh = *I(p.Add(a, u(f)))
	O = 0
	P = Fn64572(m, bh, 512, O, O)
	a = m.M
	if P == O {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 6
	*I(p.Add(a, u(P))) = 1007706
A:
	bi = *I(p.Add(a, u(f)))
	Q = 0
	ao = Fn64572(m, bi, 128, Q, Q)
	a = m.M
	if ao == Q {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 1276
B:
	s = 44
C:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[35]))), 0, 1))))
	if ap == 47 {
		goto j
	}
	if ap == 92 {
		goto j
	}
	R = -1
	aq = s + R
	if aq != R {
		s = aq
		goto C
	}
	S = R
D:
	bj = *I(p.Add(a, u(f)))
	T = 0
	W = Fn64572(m, bj, 64, T, T)
	a = m.M
	if W == T {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 43 - S
	*I(p.Add(a, u(W))) = S + 504032
E:
	bk = *I(p.Add(a, u(f)))
	X = 0
	Y = Fn64572(m, bk, 256, X, X)
	a = m.M
	if Y == X {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 38
	*I(p.Add(a, u(Y))) = 114090
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ae
	*I(p.Add(a, u(c))) = 1466010
	bl = Fn9627(m, f, 13961, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto G
	}
	bt = Fn9629(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18514320), 4))), base.Ui32(i(1))))
c:
	l = Fn53648(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if l == 0 {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8))) = 0
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l+72)), 0, 4))) = ar
	if o&1 == ar {
		goto I
	}
	bx = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18514320), 4))), base.Ui32(i(1))))
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4))) = 0
	m.G0 = c + 176
	return l
a:
	return 0
i:
	D = r
	goto u
x:
	a4 = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn9629(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
f:
	bq = base.AtomicLoad32_8u(m, i(0), i(18406436))
	if bq != 1 {
		goto c
	}
	Z = 0
	br = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, Z, i(18406436), 1)), 255, base.Ui32(Z)))
	if br&1 == Z {
		goto c
	}
	bs = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18514320), 4))), base.Ui32(i(1))))
	goto c
j:
	S = s
	goto D
G:
	bn = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bo = Fn9629(m, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
H:
	by = 0
	bz = i(*B(p.Add(a, k[36])))
	if bz&64 == by {
		goto k
	}
	as = 0
	bA = 18433816
	aC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, as, i(18433816), 8)))))
	aD = aC + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, as, i(18433816), 8))), v(aD))
	cK = *J(p.Add(a, base.MemoryEA(m, 0, 18433824, 8)))
	if aC < cK {
		goto k
	}
	*J(p.Add(a, k[37])) = aD
k:
	bB = base.AtomicFence(m)
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8920, 1))))
	if bC != 0 {
		goto J
	}
	if g == 0 {
		goto d
	}
J:
	at = Fn53645(m, l0, base.B2i32(g != 0))
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if at != 0 {
		goto K
	}
	if g == 0 {
		goto L
	}
K:
	if at != 0 {
		goto h
	}
	if u(g) < 21 {
		goto d
	}
	bE = 0
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 18459572, 4)))
	bG = *I(p.Add(a, k[38]))
	if bF != bG {
		goto d
	}
	aa = Fn52838(m, c+24, 2, 11959)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 11150336
	bI = Fn9639(m, d, 1476501, 50)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = Fn8123(m, d, g)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	bM = Fn9639(m, d, 1555366, 21)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	bO = Fn8123(m, d, n)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = Fn9639(m, d, 1542426, 338)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	cL = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, i(0), i(18411776), 8)))))
	bS = Fn8127(m, d, cL)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = Fn9639(m, d, 1541393, 15)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	cM = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, i(0), i(18405936), 8)))))
	bW = Fn8127(m, d, cM)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	bY = Fn9639(m, d, 1553562, 2)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	b0 = *I(p.Add(a, k[39]))
	b1 = Fn8123(m, d, b0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = Fn9639(m, d, 1553819, 16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	b5 = *I(p.Add(a, k[40]))
	b6 = Fn8123(m, d, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	b8 = Fn9639(m, d, 1553722, 17)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ca = *I(p.Add(a, k[41]))
	cb = Fn8123(m, d, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	cd = Fn9639(m, d, 1115878, 88)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	ck = Fn59015(m, aa)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	au = 1
	if o&au != 0 {
		ab = au
		goto l
	}
	av = 1
	cm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18514320), 4))), base.Ui32(av)))
	ab = av
l:
	cn = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if cn != 0 {
		goto M
	}
	co = *I(p.Add(a, k[42]))
	Fn57688(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
M:
	if u(g) < 2 {
		goto N
	}
	cq = 0
	cr = i(*B(p.Add(a, k[36])))
	if cr&128 == cq {
		goto m
	}
	aw = 0
	cs = 18433912
	aE = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aw, i(18433912), 8)))))
	aF = aE + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aw, i(18433912), 8))), v(aF))
	cO = *J(p.Add(a, k[43]))
	if aE < cO {
		goto m
	}
	*J(p.Add(a, k[43])) = aF
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 10000000
	ct = m.G0
	h = ct - 16
	m.G0 = h
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	if ac < 1 {
		goto n
	}
	aG = base.I64_div_u_s(ac, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = aG
	cP = aG*3294967296 + ac
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = u(cP)
	cu = m.G1
O:
	cv = Fn9094(m, h, h)
	a = m.M
	if cv != -1 {
		goto n
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cu+28)), 0, 4)))
	if cw == 27 {
		goto O
	}
n:
	m.G0 = h + 16
N:
	cx = Fn54938(m, l0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		ay = n
		goto P
	}
	cz = 0
	cA = i(*B(p.Add(a, k[44])))
	if cA&4 == cz {
		goto o
	}
	ax = 0
	cB = 18436504
	aH = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ax, i(18436504), 8)))))
	aI = aH + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ax, i(18436504), 8))), v(aI))
	cQ = *J(p.Add(a, k[45]))
	if aH < cQ {
		goto o
	}
	*J(p.Add(a, k[45])) = aI
o:
	ay = n + 1
P:
	cC = 0
	cD = *I(p.Add(a, k[46]))
	az = 1
	*I(p.Add(a, k[46])) = cD + az
	n = ay
	g = g + az
	o = ab
	goto h
d:
	ab = o
	goto l
L:
	ci = 0
	*B(p.Add(a, v(u(l0))+v(k[47]))) = b(ci)
	cj = base.AtomicFence(m)
	goto d
b:
	cf = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cg = Fn59015(m, aa)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto a
}
func Fn54933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, aH, c, n, aI, aJ, aK, aL, aM, o, F, G, H, q, aN, K i
	var aO, r, s, aP, aQ, l, g, t, aR, L, aS, aT, w, N, x, aU i
	var O, aV, P, aW, Q, aX, aY, aZ, a0, a1, y, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, R, br, bs, S, bt, T, bu, bv, bw, bx, by, bz i
	var bA, W, X, Y, z, bB, bC, Z, bD, A, aa, bE, ab, bF, bG, bH i
	var bI, bJ, C, ac, bK, ad, bL, ae, bM, D, bN, af, ag, bO, bP, bQ i
	var bR, bS, bT, bU, bV, ah, ai, bW, bX, aj, bY, ak, bZ, b0, h, b1 i
	var b2 i
	var b3, b4, al, b5, am, e, an, ao, ap, aq, ar, as, at, b6, b7, b8 j
	var au, b9, av, aw, ax, ca, ay, az, cb, cc, E, cd, f, aA, aB, aC j
	var aD, aE, aF, aG, ce j
	_, _, _, _, _, _, _, _, _, _ = aM, bb, bi, bp, bF, bK, bL, bM, bZ, b6
	d = l2
	aH = m.G0
	c = aH - 64
	m.G0 = c
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if u(n+-1) < 2 {
		goto n
	}
	if n != 0 {
		goto o
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 976783, 504076, 1254)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn54927(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 64
	return h
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 2565
	*I(p.Add(a, v(u(c))+44)) = 340107
	b4 = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+24)) = b4
	Fn52839(m, l0+160, c+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	L = l0 + d
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 8884, 1))))
	if aS != 0 {
		w = 1
		goto r
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d<<2)), 8888, 4)))
	w = base.B2i32(aT != 0)
r:
	N = 2
	base.AtomicStore32_8(m, l1, i(20), N)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 1))) = b(d)
	x = l0 + d<<(uint(N)%32)
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8888, 4)))
	*I(p.Add(a, v(u(x))+v(k[48]))) = aU + 1
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8936, 8)))
	if v(al) <= v(b5) {
		goto s
	}
	*J(p.Add(a, v(u(l0))+v(k[49]))) = al
s:
	O = *I(p.Add(a, u(l1)))
	if u(O+51200015) < 399999 {
		goto g
	}
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if O == aV {
		goto g
	}
	am = *J(p.Add(a, v(u(l0))+v(k[50])))
	if am == 9223372036854775807 {
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if P != 0 {
		Q = P
		goto t
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	Q = aW
t:
	aX = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	an = 56
	ao = 65280
	ap = 40
	aq = 16711680
	ar = 24
	as = 4278190080
	at = 8
	Fn55010(m, aY, l1, am, e<<(uint(an)%64)|e&ao<<(uint(ap)%64)|(e&aq<<(uint(ar)%64)|e&as<<(uint(at)%64))|(j(v(e)>>(uint(at)%64))&as|j(v(e)>>(uint(ar)%64))&aq|(j(v(e)>>(uint(ap)%64))&ao|j(v(e)>>(uint(an)%64)))), aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+i(k[51]))), 0, 1))))
	if a0 != 0 {
		y = 0
		goto u
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[48]))), 0, 4)))
	y = base.B2i32(a1 == 0)
u:
	if w|y != 0 {
		goto v
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d<<2)), 8900, 4)))
	b6 = Fn57690(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	a6 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(160), 4))), u(a6))
	a7 = base.AtomicLoad32_8u(m, l0, i(188))
	if a7 != 1 {
		goto w
	}
	a8 = 0
	base.AtomicStore32_8(m, l0, i(188), a8)
	a9 = *I(p.Add(a, v(u(l0))+164))
	Fn57688(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = bc + 1
w:
	bd = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(bd))
	be = base.AtomicLoad32_8u(m, g, i(16))
	if be != 1 {
		goto x
	}
	bf = 0
	base.AtomicStore32_8(m, g, i(16), bf)
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = bj + 1
x:
	if d != 2 {
		goto y
	}
	bk = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), u(bk))
	bl = base.AtomicLoad32_8u(m, l0, i(60))
	if bl != 1 {
		goto d
	}
	bm = 0
	base.AtomicStore32_8(m, l0, i(60), bm)
	bn = *I(p.Add(a, v(u(l0))+36))
	Fn57688(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 0
	bq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = bq + 1
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if A == 0 {
		goto z
	}
	aa = *I(p.Add(a, v(u(l0))+212))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	ab = *I(p.Add(a, v(u(A))+12))
	if u((bE-ab)>>2) <= u(aa) {
		goto q
	}
	bF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ab+aa<<2, i(0), 4))), base.Ui32(i(1))))
z:
	bG = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if bG != 0 {
		goto b
	}
	au = *J(p.Add(a, v(u(l1))+40))
	bH = *I(p.Add(a, k[53]))
	b9 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bH, i(896), 8)))))
	if v(au) <= v(b9) {
		goto b
	}
	bI = *I(p.Add(a, k[53]))
	av = Fn57512(m, bI, au, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	C = *I(p.Add(a, k[54]))
	if av != 0 {
		goto A
	}
	if C&8192 == 0 {
		goto b
	}
	ac = 0
	bK = 18440632
	aw = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ac, i(18440632), 8)))))
	ax = aw + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ac, i(18440632), 8))), v(ax))
	ca = *J(p.Add(a, k[55]))
	if aw < ca {
		goto b
	}
	*J(p.Add(a, k[55])) = ax
b:
	D = i(*B(p.Add(a, v(u(l1))+21)))
	if 7 < u(D) {
		goto h
	}
	if D == 2 {
		goto B
	}
	if D == 5 {
		goto C
	}
	Fn58989(m, 0, 504076, 1224)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if d == 1 {
		goto E
	}
	if F != 0 {
		h = 0
		goto c
	}
E:
	if F == 0 {
		goto j
	}
	q = 0
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(18515076), 4)))))
	if 6 < aN {
		goto j
	}
	K = *I(p.Add(a, u(l1)))
	if u(K+51200015) < 399999 {
		h = q
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if K == aO {
		h = q
		goto c
	}
j:
	r = l1 + 112
	s = 1
	if d == s {
		l = r
		g = o
		t = s
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 1318
	*I(p.Add(a, v(u(c))+44)) = 504076
	b3 = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+32)) = b3
	aP = Fn58610(m, r, 2, c+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		h = 0
		goto c
	}
	l = r
	g = o
	t = s
	goto f
k:
	l = G
	g = H
	t = 0
	goto f
o:
	o = l1 + 240
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4)))))
	if n == 5 {
		goto D
	}
	G = 0
	H = o
	goto k
n:
	aJ = 0
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4)))))
	G = aJ
	H = aK + aL*9120 + 192
	goto k
a:
	return 0
v:
	if w&y != 1 {
		goto i
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d<<2)), 8900, 4)))
	Fn57688(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto i
y:
	R = 1
	if base.B2i32(d != R)|(t^R) != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+48)) = 1360
	*I(p.Add(a, v(u(c))+44)) = 504076
	b7 = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+16)) = b7
	br = Fn58610(m, l, 2, c+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto d
	}
	S = *I(p.Add(a, u(l1)))
	if u(S+51200015) < 399999 {
		goto e
	}
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if S == bt {
		goto e
	}
	T = *I(p.Add(a, k[56]))
	if 5 < u(T) {
		goto e
	}
	if i(1)<<(uint(T)%32)&46 == 0 {
		goto e
	}
	bu = *I(p.Add(a, k[57]))
	bv = base.I32_div_s(l0-bu, i(9120))
	Fn54601(m, 1, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
l:
	*I(p.Add(a, v(u(c))+48)) = 1367
	*I(p.Add(a, v(u(c))+44)) = 504076
	b8 = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(c))+8)) = b8
	Fn58614(m, l, 2, c+8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
e:
	Fn57643(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, 0, 18424752, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 64, 4)))
	Fn57679(m, bz, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	W = *I(p.Add(a, k[58]))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if X == Y {
		goto l
	}
	z = X
F:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn53388(m, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Z = z + 4
	if Z != Y {
		z = Z
		goto F
	}
	goto l
A:
	if C&16384 == 0 {
		goto m
	}
	ad = 0
	bL = 18440728
	ay = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ad, i(18440728), 8)))))
	az = ay + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ad, i(18440728), 8))), v(az))
	cb = *J(p.Add(a, k[59]))
	if ay < cb {
		goto m
	}
	*J(p.Add(a, k[59])) = az
m:
	if C&32768 == 0 {
		goto b
	}
	ae = 0
	bM = 18440824
	cc = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ae, i(18440824), 8)))))
	E = cc + av
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, ae, i(18440824), 8))), v(E))
	cd = *J(p.Add(a, k[60]))
	if E <= cd {
		goto b
	}
	*J(p.Add(a, k[60])) = E
	goto b
h:
	aj = Fn54582(m, d, l1, l3)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aj == 10 {
		goto G
	}
	if aj != 43 {
		goto p
	}
G:
	ak = 1
	bZ = 0
	b0 = *I(p.Add(a, k[61]))
	*I(p.Add(a, k[61])) = b0 + ak
	h = ak
	goto c
C:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	bV = *I(p.Add(a, v(u(l1))+64))
	if bV != 0 {
		goto H
	}
	ah = 0
I:
	ce = *J(p.Add(a, v(u(l1))+40))
	ai = *I(p.Add(a, u(l1)))
	bW = *I(p.Add(a, k[62]))
	Fn54931(m, l1, bU, ah, ce, base.B2i32(u(ai+51200015) < 399999)|base.B2i32(ai == bW), l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto h
B:
	af = *I(p.Add(a, v(u(l1))+64))
	ag = *I(p.Add(a, u(l1)))
	bO = 0
	*B(p.Add(a, v(u(c))+48)) = b(bO)
	bP = *I(p.Add(a, k[62]))
	bQ = base.B2i32(u(ag+51200015) < 399999) | base.B2i32(ag == bP)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(bQ)
	f = *J(p.Add(a, v(u(l1))+40))
	aA = 56
	aB = 65280
	aC = 40
	aD = 16711680
	aE = 24
	aF = 4278190080
	aG = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 8))) = f<<(uint(aA)%64) | f&aB<<(uint(aC)%64) | (f&aD<<(uint(aE)%64) | f&aF<<(uint(aG)%64)) | (j(v(f)>>(uint(aG)%64))&aF | j(v(f)>>(uint(aE)%64))&aD | (j(v(f)>>(uint(aC)%64))&aB | j(v(f)>>(uint(aA)%64))))
	*I(p.Add(a, v(u(c))+56)) = l1 + 8
	*I(p.Add(a, v(u(c))+52)) = af
	*I(p.Add(a, v(u(c))+44)) = 11152092
	bR = Fn59033(m, c+44)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto h
	}
	Fn58989(m, 1467728, 504076, 1234)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ah = l1 + 64
	goto I
}
func Fn55765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, c, aX, y, aY, af, aZ, a0, a1, a2, a3, f, a4, ag, a5, d i
	var N, a6, h, ah, a7, a8, a9, ai, aj, ba, ak, bb, r, bc, al, am i
	var bd, an, l, ao, ap, be, bf, aq, ar, as, bg, at, au, o, bh, bi i
	var bj, bk, bl, bm, bn, O, P, av, bo, bp, bq, br, bs, bt, z, bu i
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, t, bG, q, bH, aw i
	var bI, bJ, ax, bK, bL, A, bM, bN, bO, bP, bQ, bR, bS, bT, C, bU i
	var Q, bV, bW, bX, bY, ay, bZ, D, b0, E, b1, b2, b3, b4, b5, b6 i
	var b7, b8, az, b9, ca, cb, cc, cd, ce, cf, w, cg, aA, F, R, aB i
	var g, aC, ch, aD, ci, aE, S, T, n, cj, aF, ck, cl, aG, cm, aH i
	var cn, co, aI, aJ, cp, aK, s, e, cq, cr, cs, ct, aL, W, x, cu i
	var aM, cv, cw, cx, cy, cz, cA, X, aN, aO, cB, cC, cD, cE, aP, cF i
	var aQ, cG, cH, Y, cI, cJ, Z, cK, cL, aa, cM, aR, ab, aS, ac, ad i
	var cN, cO, G, K, cP, cQ, cR, cS, L, cT, cU, cV, cW, cX, cY, cZ i
	var c0, aT, c1, c2 i
	var aU, c3, ae, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg j
	var dh, aV, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bh, by, bG, b1, b4, b6, cb, ce, cv, cz, cD, cW, cY, c1
	aW = m.G0
	c = aW - 1952
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1948, 4))) = l2
	aX = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if aX != 0 {
		goto i
	}
	y = *I(p.Add(a, k[53]))
	aU = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(64), 8)))))
	if -1 < aU {
		ae = aU
		goto v
	}
	c3 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(72), 8)))))
	ae = c3
v:
	c4 = base.I64_div_u_s(ae, j(496))
	c5 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(2752), 8)))))
	if v(ae+c4<<4+12) <= v(c5) {
		goto i
	}
	Fn57126(m, y)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
i:
	af = 0
	*I(p.Add(a, v(u(c))+1944)) = af
	aZ = *I(p.Add(a, v(u(c))+1948))
	*B(p.Add(a, v(u(c))+1151)) = b(base.B2i32(aZ == af))
	*I(p.Add(a, v(u(c))+68)) = 600
	*I(p.Add(a, v(u(c))+64)) = 506096
	c6 = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+56)) = c6
	a0 = *I(p.Add(a, k[63]))
	Fn52839(m, a0, c+56)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn53886(m, l0, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 1))))
	if a3&1 == 0 {
		goto w
	}
	f = Fn55772(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto j
	}
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 216, 8))) = c7
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 248, 8))) = c8
	c9 = *J(p.Add(a, v(u(l0))+240))
	*J(p.Add(a, v(u(f))+240)) = c9
	da = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 264, 8))) = da
	ag = *I(p.Add(a, v(u(f))+100))
	if ag == 0 {
		goto x
	}
	a5 = *I(p.Add(a, v(u(l0))+100))
	d = ag
	N = a5
y:
	if N != 0 {
		goto z
	}
	h = 0
A:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if ah&7168 != 0 {
		goto B
	}
	a7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 46, 2))))
	if a7&288 == 0 {
		goto C
	}
B:
	if ah&2048 != 0 {
		P = h
		goto k
	}
	O = h
l:
	Fn55767(m, d)
	a = m.M
	P = O
k:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 4)))
	if av != 0 {
		d = av
		N = P
		goto y
	}
x:
	bo = i(*B(p.Add(a, v(u(f))+212)))
	bp = bo | 1
	*B(p.Add(a, v(u(f))+212)) = b(bp)
	dg = *J(p.Add(a, v(u(l0))+224))
	*J(p.Add(a, v(u(f))+224)) = dg
	bq = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(f))+232)) = bq
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 1))) = b(br)
	Fn53889(m, l0, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto j
	}
	bt = 0
	z = *I(p.Add(a, k[63]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(bt))
	bu = base.AtomicLoad32_8u(m, z, i(28))
	if bu != 1 {
		goto D
	}
	bv = 0
	base.AtomicStore32_8(m, z, i(28), bv)
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	Fn57688(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = 0
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = bz + 1
D:
	*I(p.Add(a, v(u(c))+1940)) = f
	bA = *I(p.Add(a, v(u(f))+20))
	Fn53983(m, bA, c+1744, 193, c+1152, 584)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	bC = 0
	bD = *I(p.Add(a, k[64]))
	*I(p.Add(a, v(u(c))+68)) = 2215
	*I(p.Add(a, v(u(c))+64)) = 506096
	dh = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+48)) = dh
	Fn58611(m, bD, bC, c+48)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = m.G0
	t = bF - 16
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = 0
	aV = 1000000000
	bG = Fn9115(m, 0, aV, t+8)
	a = m.M
	di = *J(p.Add(a, v(u(t))+8))
	dj = base.I64_div_u_s(di, aV)
	m.G0 = t + 16
	q = Fn57816(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	aw = c + 1744
	bI = Fn9478(m, aw)
	a = m.M
	Fn57818(m, q, 404334, aw, bI, 1, 4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	ax = c + 1152
	bK = Fn9478(m, ax)
	a = m.M
	Fn57818(m, q, 404565, ax, bK, 1, 4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	A = base.I32_wrap_i64(dj)
	Fn57824(m, q, 376756, A)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = *I(p.Add(a, v(u(c))+1940))
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(bN)), 240, 8)))
	Fn57827(m, q, 101609, dk)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	bP = *I(p.Add(a, v(u(c))+1940))
	dl = j(*U(p.Add(a, base.MemoryEA(m, v(u(bP)), 248, 4))))
	Fn57827(m, q, 359772, dl)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, v(u(c))+1940))
	dm = j(*U(p.Add(a, base.MemoryEA(m, v(u(bR)), 252, 4))))
	Fn57827(m, q, 141045, dm)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	bT = i(*B(p.Add(a, v(u(c))+1151)))
	if bT != 1 {
		goto E
	}
	C = Fn58867(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto m
	}
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 452, 1))) = b(Q)
	*I(p.Add(a, v(u(C))+428)) = Q
	*I(p.Add(a, v(u(c))+1948)) = C
	bV = i(*B(p.Add(a, k[65])))
	Fn58903(m, C, (bV^-1)&Q)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto m
	}
E:
	bX = 0
	*B(p.Add(a, v(u(c))+1128)) = b(bX)
	*I(p.Add(a, v(u(c))+1144)) = c + 1940
	*I(p.Add(a, v(u(c))+1140)) = c + 1948
	*I(p.Add(a, v(u(c))+1136)) = c + 1944
	*I(p.Add(a, v(u(c))+1132)) = c + 1151
	bY = *I(p.Add(a, v(u(c))+1948))
	ay = Fn55774(m, q, 1024816, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+1944)) = ay
	if ay == 10 {
		goto F
	}
	D = Fn52838(m, c+64, 1, 12048)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150416
	E = D + 4
	b1 = Fn9639(m, E, 1523482, 39)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	b3 = *I(p.Add(a, v(u(c))+1940))
	b4 = Fn54262(m, E, b3+20)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto d
	}
	b6 = Fn9639(m, E, 1550077, 2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	b8 = *I(p.Add(a, v(u(c))+1944))
	az = Fn59013(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	ca = Fn9478(m, az)
	a = m.M
	cb = Fn9639(m, E, az, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto d
	}
	cY = Fn59015(m, D)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *I(p.Add(a, v(u(c))+1944))
	aT = c0
H:
	c1 = Fn55777(m, c+1128)
	a = m.M
	c2 = m.ExcPending
	if c2 == 0 {
		m.G0 = c + 1952
		return aT
	}
a:
	return 0
e:
	cV = i(m.ExcTag)
	du = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cW = Fn55777(m, c+1128)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	{
		m.ExcTag = u(cV)
		m.ExcVals[0] = v(du)
		m.ExcPending = 1
	}
	goto a
c:
	cS = i(m.ExcTag)
	dt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4)))
	if L == 0 {
		goto I
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	Fn55776(m, cT)
	a = m.M
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Fn55776(m, cU)
	a = m.M
	Fn9058(m, L)
	a = m.M
I:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(dt)
		m.ExcPending = 1
	}
	goto e
w:
	Fn58989(m, 460176, 506096, 466)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto a
z:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 348, 4)))
	h = a6
	goto A
C:
	if h == 0 {
		goto g
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	a9 = *I(p.Add(a, v(u(d))+24))
	if a8 != a9 {
		goto g
	}
	db = *J(p.Add(a, u(h)))
	dc = *J(p.Add(a, u(d)))
	if db != dc {
		goto g
	}
	ai = *I(p.Add(a, v(u(h))+12))
	aj = *I(p.Add(a, v(u(d))+12))
	ba = Fn9471(m, ai, aj)
	a = m.M
	if ba == 0 {
		l = h
		ao = ai
		ap = aj
		goto n
	}
g:
	ak = *I(p.Add(a, v(u(l0))+100))
	if ak == 0 {
		goto J
	}
	bb = *I(p.Add(a, v(u(d))+24))
	r = ak
K:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	if bc != bb {
		goto o
	}
	dd = *J(p.Add(a, u(r)))
	de = *J(p.Add(a, u(d)))
	if dd != de {
		goto o
	}
	al = *I(p.Add(a, v(u(r))+12))
	am = *I(p.Add(a, v(u(d))+12))
	bd = Fn9471(m, al, am)
	a = m.M
	if bd == 0 {
		l = r
		ao = al
		ap = am
		goto n
	}
o:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 348, 4)))
	if an != 0 {
		r = an
		goto K
	}
J:
	O = 0
	goto l
n:
	be = Fn9471(m, ao, ap)
	a = m.M
	if be != 0 {
		O = l
		goto l
	}
	bf = *I(p.Add(a, v(u(d))+36))
	aq = 13
	ar = 1023
	as = i(u(bf)>>(uint(aq)%32)) & ar
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	at = i(u(bg)>>(uint(aq)%32)) & ar
	if u(as) <= u(at) {
		au = as
		goto L
	}
	Fn55767(m, d)
	a = m.M
	au = at
L:
	o = au << 3
	bh = base.B2i32(o == 0)
	if o == 0 {
		goto M
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 360, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 360, 4)))
	base.MemoryCopy(m, bi, bj, o)
M:
	if o == 0 {
		goto N
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 364, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 364, 4)))
	base.MemoryCopy(m, bk, bl, o)
N:
	if o == 0 {
		goto O
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 368, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 368, 4)))
	base.MemoryCopy(m, bm, bn, o)
O:
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 372, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 372, 8))) = df
	P = l
	goto k
b:
	goto a
m:
	goto a
F:
	*J(p.Add(a, v(u(c))+1120)) = 0
	w = c + 1120
	*I(p.Add(a, v(u(c))+1116)) = w
	cg = *I(p.Add(a, v(u(c))+1940))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 100, 4)))
	if aA == 0 {
		aK = w
		goto p
	}
	F = aA
P:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	aB = *I(p.Add(a, v(u(c))+1120))
	if aB == 0 {
		S = w
		T = w
		goto q
	}
	g = aB
r:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	ch = Fn9471(m, R, aC)
	a = m.M
	if -1 < ch {
		goto Q
	}
	aD = *I(p.Add(a, u(g)))
	if aD != 0 {
		g = aD
		goto r
	}
	S = g
	T = g
q:
	n = Fn9055(m, 24)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto c
	}
	if n != 0 {
		goto R
	}
	aF = Fn9036(m, 4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 9706628
	Fn9040(m, aF, 9706744, 3542)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	goto e
d:
	cd = i(m.ExcTag)
	dn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ce = Fn59015(m, D)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto c
	}
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(dn)
		m.ExcPending = 1
	}
	goto e
p:
	s = aK
s:
	if s == w {
		goto S
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	if l1 == 0 {
		goto t
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if cq == cr {
		goto t
	}
	do = *J(p.Add(a, u(e)))
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if do != dp {
		goto f
	}
t:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if cs&28 != 0 {
		goto f
	}
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 2))))
	if ct&288 != 0 {
		goto f
	}
	aL = 0
	W = aL
	x = aL
T:
	cu = *I(p.Add(a, v(u(e))+36))
	if u(i(u(cu)>>13)&1023) <= u(x) {
		goto U
	}
	aM = x + 1
	*I(p.Add(a, v(u(c))+32)) = aM
	cv = Fn9423(m, c+1088, 16, 47661, c+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4, 4)))
	*I(p.Add(a, v(u(c))+16)) = cy
	cz = Fn9423(m, c+64, 1024, 202486, c+16)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto c
	}
	if x == 0 {
		goto V
	}
	X = 0
W:
	aN = c + 64
	aO = Fn9478(m, aN)
	a = m.M
	cB = *I(p.Add(a, v(u(e))+60))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB+X+16)), 0, 4)))
	*I(p.Add(a, u(c))) = cC
	cD = Fn9423(m, aO+aN, 1024-aO, 176105, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto c
	}
	aP = X + 12
	if W != aP {
		X = aP
		goto W
	}
V:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 360, 4)))
	aQ = x << 3
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(cF+aQ)), 0, 8)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 364, 4)))
	cH = *I(p.Add(a, v(u(c))+1948))
	Y = Fn55775(m, e, A, c+1088, dq, cG+aQ, c+64, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+1944)) = Y
	if Y == 10 {
		W = W + 12
		x = aM
		goto T
	}
	G = Y
h:
	K = *I(p.Add(a, v(u(c))+1120))
	if K == 0 {
		goto X
	}
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn55776(m, cP)
	a = m.M
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Fn55776(m, cQ)
	a = m.M
	Fn9058(m, K)
	a = m.M
X:
	aT = G
	goto H
Y:
	cp = *I(p.Add(a, v(u(c))+1116))
	aK = cp
	goto p
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4))) = F
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 348, 4)))
	if aJ != 0 {
		F = aJ
		goto P
	}
	goto Y
Z:
	S = g
	T = g + 4
	goto q
Q:
	ci = Fn9471(m, aC, R)
	a = m.M
	if !(ci <= -1) {
		aI = g
		goto u
	}
	aE = *I(p.Add(a, v(u(g))+4))
	if aE != 0 {
		g = aE
		goto r
	}
	goto Z
R:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = n
	aG = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = aG
	*I(p.Add(a, v(u(n))+16)) = R
	*I(p.Add(a, v(u(n))+8)) = S
	cm = *I(p.Add(a, v(u(c))+1116))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 0, 4)))
	if aH == aG {
		goto aa
	}
	*I(p.Add(a, v(u(c))+1116)) = aH
aa:
	cn = *I(p.Add(a, v(u(c))+1120))
	Fn13373(m, cn, n)
	a = m.M
	co = *I(p.Add(a, v(u(c))+1124))
	*I(p.Add(a, v(u(c))+1124)) = co + 1
	aI = n
	goto u
S:
	cO = *I(p.Add(a, v(u(c))+1944))
	G = cO
	goto h
f:
	aR = *I(p.Add(a, v(u(s))+4))
	if aR == 0 {
		goto ab
	}
	ab = aR
ac:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aS != 0 {
		ab = aS
		goto ac
	}
	s = ab
	goto s
U:
	dr = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 376, 4))))
	cJ = *I(p.Add(a, v(u(c))+1948))
	Z = Fn55775(m, e, A, 159096, dr, 0, 36690, cJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+1944)) = Z
	if Z != 10 {
		G = Z
		goto h
	}
	ds = j(*U(p.Add(a, v(u(e))+372)))
	cL = *I(p.Add(a, v(u(c))+1948))
	aa = Fn55775(m, e, A, 366773, ds, 0, 36661, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+1944)) = aa
	if aa != 10 {
		G = aa
		goto h
	}
	goto f
ab:
	ac = s
ad:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if base.B2i32(ac == cN) == 0 {
		ac = ad
		goto ad
	}
	s = ad
	goto s
	goto a
}
func Fn55778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, c, ab, C, aT, D, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, ac, ad, bb, ae, bc, r, bd, be, bf i
	var af, bg, bh, ag, f, bi, bj, ah, bk, bl, bm, ai, L, N, O, P i
	var aj, bn, bo, bp, bq, br, bs, ak, bt, bu, bv, bw, bx, by, bz, al i
	var am, bA, bB, bC, bD, bE, bF, an, ao, bG, ap, w, e, bH, bI, n i
	var bJ, bK, Q, bL, bM, bN, bO, x, bP, aq, bQ, bR, bS, bT, bU, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, E, b4, ar, b5, d, R, b6, o i
	var as, b7, b8, b9, at, au, ca, av, cb, t, cc, aw, ax, cd, ay, q i
	var az, aA, ce, cf, aB, aC, aD, cg, aE, aF, s, ch, ci, cj, ck, cl i
	var cm, cn, S, T, aG, co, cp, cq, cr, cs, ct, cu, aH, cv, cw, aI i
	var cx, cy, F, cz, h, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK i
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, G, cW, y, cX, cY i
	var cZ, c0, c1, c2, aJ, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd i
	var de, df, dg, dh, di, dj, dk, dl, dm, aK, z, g, dn, do, aL, dp i
	var dq, dr, aM, U, W, X, Y, aN, ds, dt, du, dv, A, aO, Z, dw i
	var aP, dx, dy, dz, dA, K, dB, aa, dC, dD, dE, dF, dG, dH, dI, dJ i
	var dK, dL, dM, dN, dO, dP, dQ, dR, l i
	var dS, dT, dU, aQ, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 j
	var d7, aR, d8, d9, ea j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aU, aW, aY, a0, a3, bZ, ch, cA, cC, cE, cG, cI, cK, cM, cO, cQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cT, cX, cZ, c1, c5, c7, da, dh, dj, dC, dE, dG, dJ, dL, dP
	aS = m.G0
	c = aS - 800
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA32(m, u(l0), 48, 52)))
	if ab&1048576 == 0 {
		goto s
	}
	if ab&8192 != 0 {
		goto t
	}
	C = Fn52838(m, c, 2, 12049)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4))) = 11150336
	D = C + 4
	aU = Fn9639(m, D, 1523443, 38)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	aW = Fn54262(m, D, l0+20)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	aY = Fn9639(m, D, 1552370, 35)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	a0 = Fn9639(m, D, 1259976, 112)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	dP = Fn59015(m, C)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
t:
	Fn55779(m, l0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	l = 43
b:
	m.G0 = c + 800
	return l
s:
	a5 = *I(p.Add(a, base.MemoryEA32(m, 0, 18514680, 18514684)))
	if u(a5) < 4 {
		goto u
	}
	Fn55779(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
k:
	l = 10
	goto b
a:
	return 0
e:
	a2 = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = Fn59015(m, C)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
	goto a
u:
	switch l1 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	case 3:
		goto x
	}
f:
	Fn53886(m, l0, 2)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = i(*B(p.Add(a, v(u(l0))+49)))
	if dm&32 != 0 {
		goto l
	}
	aK = *I(p.Add(a, base.MemoryEA32(m, u(l0), 100, 104)))
	if aK == 0 {
		goto y
	}
	z = 0
	g = aK
z:
	dn = i(*B(p.Add(a, base.MemoryEA32(m, u(g), 33, 34))))
	if dn&24 != 0 {
		A = z
		goto g
	}
	do = *I(p.Add(a, base.MemoryEA32(m, u(g), 36, 40)))
	aL = i(u(do)>>13) & 1023
	if aL == 0 {
		goto A
	}
	dp = *I(p.Add(a, base.MemoryEA32(m, u(g), 368, 372)))
	dq = *I(p.Add(a, v(u(g))+364))
	dr = *I(p.Add(a, v(u(g))+360))
	aM = aL
	U = dp
	W = dq
	X = dr
B:
	aR = 0
	*J(p.Add(a, base.MemoryEA32(m, u(X), 0, 8))) = aR
	*J(p.Add(a, base.MemoryEA32(m, u(W), 0, 8))) = 1
	*J(p.Add(a, base.MemoryEA32(m, u(U), 0, 8))) = aR
	Y = 8
	aN = aM + -1
	if aN != 0 {
		aM = aN
		U = U + Y
		W = W + Y
		X = X + Y
		goto B
	}
A:
	*J(p.Add(a, base.MemoryEA32(m, u(g), 372, 380))) = 4294967297
	ds = i(*B(p.Add(a, v(u(g))+33)))
	if ds&28 != 0 {
		A = z
		goto g
	}
	dt = i(*H(p.Add(a, v(u(g))+46)))
	if dt&288 != 0 {
		A = z
		goto g
	}
	Fn55766(m, g)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *I(p.Add(a, v(u(g))+372))
	A = dv + z
g:
	aO = *I(p.Add(a, base.MemoryEA32(m, u(g), 348, 352)))
	if aO != 0 {
		z = A
		g = aO
		goto z
	}
	Z = *I(p.Add(a, v(u(l0))+100))
	dw = *I(p.Add(a, base.MemoryEA32(m, u(Z), 36, 40)))
	aP = *I(p.Add(a, base.MemoryEA32(m, u(Z), 372, 376)))
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 248, 252))) = aP
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 252, 256))) = A - aP
	dx = *I(p.Add(a, v(u(Z))+360))
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(dx+i(u(dw)>>10)&8184+-8)), 0, 8)))
	*J(p.Add(a, v(u(l0))+240)) = d8
	d9 = Fn7923(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 264, 272))) = 0
	*J(p.Add(a, v(u(l0))+216)) = d9
	dz = i(*B(p.Add(a, v(u(l0))+212)))
	dA = dz | 1
	*B(p.Add(a, v(u(l0))+212)) = b(dA)
C:
	Fn53889(m, l0, 2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto k
D:
	dj = Fn59015(m, F)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto f
E:
	dh = Fn59015(m, G)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto f
F:
	Fn58989(m, 207243, 506096, 2875)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn53889(m, l0, 2)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn55779(m, l0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	l = 39
	goto b
x:
	bE = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 212, 213))))
	if bE&1 != 0 {
		l = 10
		goto b
	}
	bF = *I(p.Add(a, v(u(l0))+20))
	an = 47
	ao = Fn9470(m, bF, an)
	a = m.M
	bG = i(*B(p.Add(a, base.MemoryEA32(m, u(ao), 0, 1))))
	if bG == an {
		goto G
	}
	ap = 0
H:
	if ap == 0 {
		goto I
	}
	w = l0 + 20
	e = Fn55772(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn55779(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	n = Fn58867(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	*I(p.Add(a, base.MemoryEA32(m, u(n), 220, 224))) = bK
	Q = 1
	*B(p.Add(a, base.MemoryEA32(m, u(n), 452, 453))) = b(Q)
	*I(p.Add(a, v(u(n))+428)) = Q
	bL = i(*B(p.Add(a, k[65])))
	Fn58903(m, n, (bL^-1)&Q)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, base.MemoryEA32(m, u(e), 20, 24)))
	Fn53983(m, bN, c+592, 193, c, 584)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	x = Fn57816(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aq = c + 592
	bQ = Fn9478(m, aq)
	a = m.M
	Fn57818(m, x, 404334, aq, bQ, 1, 4)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn9478(m, c)
	a = m.M
	Fn57818(m, x, 404565, c, bS, 1, 4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn57828(m, x, 250712, 23504, e)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 0
	*B(p.Add(a, base.MemoryEA32(m, u(c), 792, 793))) = b(bV)
	*I(p.Add(a, v(u(c))+788)) = e
	Fn57828(m, x, 250689, 23505, c+788)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn57894(m, x, 1023900, n)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn58906(m, n)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 796, 800))) = n
	Fn58874(m, n)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn58876(m, c+796)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = i(*B(p.Add(a, v(u(c))+792)))
	dW = *J(p.Add(a, base.MemoryEA32(m, u(l0), 216, 224)))
	*J(p.Add(a, base.MemoryEA32(m, u(e), 264, 272))) = 0
	*J(p.Add(a, v(u(e))+216)) = dW
	if b3 != 0 {
		goto J
	}
	E = 50
K:
	if E == 50 {
		goto L
	}
	if E != 10 {
		goto M
	}
	Fn53886(m, l0, 2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dX = *J(p.Add(a, v(u(e))+216))
	*J(p.Add(a, v(u(l0))+216)) = dX
	dY = *J(p.Add(a, v(u(e))+248))
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 248, 256))) = dY
	dZ = *J(p.Add(a, v(u(e))+240))
	*J(p.Add(a, v(u(l0))+240)) = dZ
	d0 = *J(p.Add(a, v(u(e))+264))
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 264, 272))) = d0
	ar = *I(p.Add(a, v(u(l0))+100))
	if ar == 0 {
		goto N
	}
	b5 = *I(p.Add(a, v(u(e))+100))
	d = ar
	R = b5
O:
	if R != 0 {
		goto P
	}
	o = 0
Q:
	as = *I(p.Add(a, base.MemoryEA32(m, u(d), 32, 36)))
	if as&7168 != 0 {
		goto R
	}
	b7 = i(*H(p.Add(a, base.MemoryEA32(m, u(d), 46, 48))))
	if b7&288 == 0 {
		goto S
	}
R:
	if as&2048 != 0 {
		T = o
		goto n
	}
	S = o
o:
	Fn55767(m, d)
	a = m.M
	T = S
n:
	aG = *I(p.Add(a, base.MemoryEA32(m, u(d), 348, 352)))
	if aG != 0 {
		d = aG
		R = T
		goto O
	}
N:
	co = i(*B(p.Add(a, v(u(l0))+212)))
	cp = co | 1
	*B(p.Add(a, v(u(l0))+212)) = b(cp)
	cq = i(*B(p.Add(a, v(u(l0))+212)))
	if cq&1 == 0 {
		goto T
	}
	Fn53889(m, l0, 2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn55782(m, e)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto k
w:
	Fn55779(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA32(m, u(l0), 224, 228)))
	if al&2 != 0 {
		goto U
	}
	am = 10
	if al&4 != 0 {
		l = am
		goto b
	}
	bA = 0
	bB = i(*B(p.Add(a, k[66])))
	if bB&1 == bA {
		l = am
		goto b
	}
U:
	bC = Fn55765(m, l0, 0, l2)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	l = bC
	goto b
v:
	a7 = i(*B(p.Add(a, k[65])))
	if a7 != 0 {
		goto f
	}
	a8 = *I(p.Add(a, base.MemoryEA32(m, 0, 18516648, 18516652)))
	dT = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, a8, i(112), 8)))))
	if dT == 0 {
		goto V
	}
	Fn58505(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
V:
	ba = *I(p.Add(a, v(u(l0))+20))
	ac = 47
	ad = Fn9470(m, ba, ac)
	a = m.M
	bb = i(*B(p.Add(a, base.MemoryEA32(m, u(ad), 0, 1))))
	if bb == ac {
		goto W
	}
	ae = 0
X:
	if ae == 0 {
		goto F
	}
	Fn53886(m, l0, 2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA32(m, u(l0), 100, 104)))
	if r == 0 {
		goto m
	}
	bd = *I(p.Add(a, base.MemoryEA32(m, u(r), 32, 36)))
	if bd&65344 != 64 {
		goto m
	}
	Fn55764(m, r)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, base.MemoryEA32(m, u(r), 36, 40)))
	af = 0
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 252, 256))) = af
	bg = *I(p.Add(a, base.MemoryEA32(m, u(r), 372, 376)))
	*I(p.Add(a, v(u(l0))+248)) = bg
	bh = *I(p.Add(a, v(u(r))+360))
	dU = *J(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(bf)>>10)&8184+-8)), 0, 8)))
	*J(p.Add(a, v(u(l0))+240)) = dU
	ag = *I(p.Add(a, v(u(r))+348))
	if ag == af {
		goto Y
	}
	f = ag
Z:
	bi = i(*B(p.Add(a, base.MemoryEA32(m, u(f), 33, 34))))
	if bi&24 != 0 {
		goto h
	}
	bj = *I(p.Add(a, base.MemoryEA32(m, u(f), 36, 40)))
	ah = i(u(bj)>>13) & 1023
	if ah == 0 {
		goto aa
	}
	bk = *I(p.Add(a, base.MemoryEA32(m, u(f), 368, 372)))
	bl = *I(p.Add(a, v(u(f))+364))
	bm = *I(p.Add(a, v(u(f))+360))
	ai = ah
	L = bk
	N = bl
	O = bm
ab:
	aQ = 0
	*J(p.Add(a, base.MemoryEA32(m, u(O), 0, 8))) = aQ
	*J(p.Add(a, base.MemoryEA32(m, u(N), 0, 8))) = 1
	*J(p.Add(a, base.MemoryEA32(m, u(L), 0, 8))) = aQ
	P = 8
	aj = ai + -1
	if aj != 0 {
		ai = aj
		L = L + P
		N = N + P
		O = O + P
		goto ab
	}
aa:
	*J(p.Add(a, base.MemoryEA32(m, u(f), 372, 380))) = 4294967297
	bn = i(*B(p.Add(a, v(u(f))+33)))
	if bn&28 != 0 {
		goto h
	}
	bo = i(*H(p.Add(a, v(u(f))+46)))
	if bo&288 != 0 {
		goto h
	}
	bp = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 272, 273))))
	if bp&2 != 0 {
		goto ac
	}
	Fn55764(m, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
ac:
	br = *I(p.Add(a, v(u(l0))+252))
	bs = *I(p.Add(a, v(u(f))+372))
	*I(p.Add(a, v(u(l0))+252)) = br + bs
h:
	ak = *I(p.Add(a, base.MemoryEA32(m, u(f), 348, 352)))
	if ak != 0 {
		f = ak
		goto Z
	}
Y:
	dV = Fn7923(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 264, 272))) = 0
	*J(p.Add(a, v(u(l0))+216)) = dV
	bu = i(*B(p.Add(a, v(u(l0))+212)))
	bv = bu | 1
	*B(p.Add(a, v(u(l0))+212)) = b(bv)
	Fn53889(m, l0, 2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn55765(m, l0, 0, l2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	l = bx
	goto b
W:
	ae = ad
	goto X
I:
	Fn58989(m, 207243, 506096, 2912)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ap = ao
	goto H
T:
	Fn58989(m, 460176, 506096, 466)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn55782(m, e)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	G = Fn52838(m, c, 1, 12051)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(G), 0, 4))) = 11150416
	y = G + 4
	cX = Fn9639(m, y, 1523395, 47)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto d
	}
	cZ = Fn54262(m, y, w)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto d
	}
	c1 = Fn9639(m, y, 1538126, 61)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto d
	}
	aJ = Fn59013(m, E)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto d
	}
	c4 = Fn9478(m, aJ)
	a = m.M
	c5 = Fn9639(m, y, aJ, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto d
	}
	c7 = Fn9639(m, y, 1339102, 39)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto d
	}
	goto E
L:
	Fn55782(m, e)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = i(*B(p.Add(a, k[65])))
	if cu != 0 {
		goto f
	}
	aH = *I(p.Add(a, base.MemoryEA32(m, u(l0), 228, 232)))
	if aH&2 != 0 {
		goto ad
	}
	if aH&4 != 0 {
		goto p
	}
	cv = 0
	cw = i(*B(p.Add(a, k[67])))
	if cw&1 == cv {
		goto p
	}
ad:
	aI = 0
	cx = Fn55778(m, l0, aI, aI)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	l = cx
	goto b
J:
	E = bX
	goto K
P:
	b6 = *I(p.Add(a, base.MemoryEA32(m, u(R), 348, 352)))
	o = b6
	goto Q
S:
	if o == 0 {
		goto i
	}
	b8 = *I(p.Add(a, base.MemoryEA32(m, u(o), 24, 28)))
	b9 = *I(p.Add(a, v(u(d))+24))
	if b8 != b9 {
		goto i
	}
	d1 = *J(p.Add(a, u(o)))
	d2 = *J(p.Add(a, u(d)))
	if d1 != d2 {
		goto i
	}
	at = *I(p.Add(a, v(u(o))+12))
	au = *I(p.Add(a, v(u(d))+12))
	ca = Fn9471(m, at, au)
	a = m.M
	if ca == 0 {
		q = o
		az = at
		aA = au
		goto q
	}
i:
	av = *I(p.Add(a, v(u(e))+100))
	if av == 0 {
		goto ae
	}
	cb = *I(p.Add(a, v(u(d))+24))
	t = av
af:
	cc = *I(p.Add(a, base.MemoryEA32(m, u(t), 24, 28)))
	if cc != cb {
		goto r
	}
	d3 = *J(p.Add(a, u(t)))
	d4 = *J(p.Add(a, u(d)))
	if d3 != d4 {
		goto r
	}
	aw = *I(p.Add(a, v(u(t))+12))
	ax = *I(p.Add(a, v(u(d))+12))
	cd = Fn9471(m, aw, ax)
	a = m.M
	if cd == 0 {
		q = t
		az = aw
		aA = ax
		goto q
	}
r:
	ay = *I(p.Add(a, base.MemoryEA32(m, u(t), 348, 352)))
	if ay != 0 {
		t = ay
		goto af
	}
ae:
	S = 0
	goto o
q:
	ce = Fn9471(m, az, aA)
	a = m.M
	if ce != 0 {
		S = q
		goto o
	}
	cf = *I(p.Add(a, v(u(d))+36))
	aB = 13
	aC = 1023
	aD = i(u(cf)>>(uint(aB)%32)) & aC
	cg = *I(p.Add(a, base.MemoryEA32(m, u(q), 36, 40)))
	aE = i(u(cg)>>(uint(aB)%32)) & aC
	if u(aD) <= u(aE) {
		aF = aD
		goto ag
	}
	Fn55767(m, d)
	a = m.M
	aF = aE
ag:
	s = aF << 3
	ch = base.B2i32(s == 0)
	if s == 0 {
		goto ah
	}
	ci = *I(p.Add(a, base.MemoryEA32(m, u(d), 360, 364)))
	cj = *I(p.Add(a, base.MemoryEA32(m, u(q), 360, 364)))
	base.MemoryCopy(m, ci, cj, s)
ah:
	if s == 0 {
		goto ai
	}
	ck = *I(p.Add(a, base.MemoryEA32(m, u(d), 364, 368)))
	cl = *I(p.Add(a, base.MemoryEA32(m, u(q), 364, 368)))
	base.MemoryCopy(m, ck, cl, s)
ai:
	if s == 0 {
		goto aj
	}
	cm = *I(p.Add(a, base.MemoryEA32(m, u(d), 368, 372)))
	cn = *I(p.Add(a, base.MemoryEA32(m, u(q), 368, 372)))
	base.MemoryCopy(m, cm, cn, s)
aj:
	d5 = *J(p.Add(a, base.MemoryEA32(m, u(q), 372, 380)))
	*J(p.Add(a, base.MemoryEA32(m, u(d), 372, 380))) = d5
	T = q
	goto n
p:
	F = Fn52838(m, c, 3, 12050)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4))) = 11150376
	h = F + 4
	cA = Fn9639(m, h, 1524497, 20)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto c
	}
	cC = Fn54262(m, h, w)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	cE = Fn9639(m, h, 1534744, 199)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	cG = Fn54262(m, h, w)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	cI = Fn9639(m, h, 1534613, 63)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto c
	}
	cK = Fn54262(m, h, w)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	cM = Fn9639(m, h, 1514386, 69)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto c
	}
	cO = Fn54262(m, h, w)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto c
	}
	cQ = Fn9639(m, h, 1409169, 1)
	a = m.M
	cR = m.ExcPending
	if cR == 0 {
		goto D
	}
c:
	cS = i(m.ExcTag)
	d6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = Fn59015(m, F)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(d6)
		m.ExcPending = 1
	}
	goto a
d:
	c9 = i(m.ExcTag)
	d7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	da = Fn59015(m, G)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	{
		m.ExcTag = u(c9)
		m.ExcVals[0] = v(d7)
		m.ExcPending = 1
	}
	goto a
l:
	Fn55779(m, l0)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto C
y:
	K = Fn52838(m, c, 2, 12046)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(K), 0, 4))) = 11150336
	aa = K + 4
	dC = Fn9639(m, aa, 1525203, 6)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto j
	}
	dE = Fn54262(m, aa, l0+20)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto j
	}
	dG = Fn9639(m, aa, 1168205, 45)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto j
	}
	dL = Fn59015(m, K)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto l
j:
	dI = i(m.ExcTag)
	ea = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dJ = Fn59015(m, K)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	{
		m.ExcTag = u(dI)
		m.ExcVals[0] = v(ea)
		m.ExcPending = 1
	}
	goto a
}
func Fn56500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, bA, g, bB, bC, bD, bE, F, ap, bF, q, e, bG, aq, W, bH i
	var bI, bJ, bK, bL, ar, bM, as, at, au, av, X, bN, aw, ax, bO, ay i
	var G, Y, Z, az, aA, K, t, aa, bP, bQ, ab, ac, L, aB, ad, ae i
	var af, ag, bR, aC, aD, N, aE, c, f, aF, aG, bS, bT, bU, bV, aH i
	var bW, bX, bY, bZ, aI, aJ, b0, b1, b2, b3, aK, b4, b5, b6, b7, b8 i
	var aL, b9, ca, cb, cc, aM, w, cd, ce, cf, cg, ch, aN, ci, cj, ck i
	var cl, cm, aO, cn, co, cp, cq, cr, aP, cs, ct, cu, cv, aQ, cw, cx i
	var cy, cz, aR, cA, cB, cC, cD, cE, x, aS, aT, aU, cF, cG, cH, cI i
	var cJ, cK, cL, cM, y, aV, aW, aX, cN, cO, cP, cQ, cR, cS, cT, cU i
	var aY, cV, cW, cX, O, cY, aZ, a0, cZ, ah, a1, z, c0, a2, a3, a4 i
	var c1, ai, a5, A, c2, a6, a7, C, a8, c3, c4, c5, a9, ba, c6, c7 i
	var c8, c9, da, P, aj, db, dc, dd, de, df, dg, dh, di, dj, dk, Q i
	var dl, dm, dn, do, dp, dq, bb, ak, dr, ds, dt, du, bc, dv, dw, dx i
	var dy, bd, dz, be, dA, dB, dC, dD, dE, dF, dG, r, l, s, bf, dH i
	var R, dI, bg, bh, D, E, dJ, al, dK, bi, n, dL, dM, bj, dN, dO i
	var dP, dQ, dR, dS, dT, dU, dV, dW, bk, dX, dY, bl, dZ, d0, d1, d2 i
	var d3, d4, bm, d5, d6, d7, d8, bn, d9, S, am, bo, o, ea, bp, eb i
	var h, ec, bq, ed, ee, ef, br, T, bs, eg, eh, bt, ei, ej, bu, bv i
	var ek, an, bw, el, em, bx, en, V i
	var by, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC j
	var bz, eD j
	_, _ = dp, dG
	ao = 0
	bA = m.G0
	g = bA - 688
	m.G0 = g
	bB = Fn15245(m, l0, 256)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		V = ao
		goto d
	}
	bD = 0
	bE = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if bE == bD {
		V = ao
		goto d
	}
	F = 0
r:
	ap = 0
	bF = *I(p.Add(a, k[57]))
	q = bF + F*9120
	e = Fn59055(m, ap, 100, ap)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if e == 0 {
		goto s
	}
	aq = e + 16
	by = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = by
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = by
	W = e + 24
	bH = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = bH
	*I(p.Add(a, u(aq))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	bI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4)))))
	bJ = bI + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), u(bJ))
s:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 228, 4)))
	bL = *I(p.Add(a, v(u(q))+224))
	if u(bK) < u(bL) {
		goto t
	}
	ar = 224
u:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(q+ar)), 0, 4)))
	if bM != 0 {
		goto v
	}
	bu = 1
w:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if bv == 0 {
		goto x
	}
	an = bv
y:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	Fn59057(m, e, an)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if bw != 0 {
		an = bw
		goto y
	}
x:
	if bu == 0 {
		goto g
	}
	em = 0
	bx = F + 1
	en = *I(p.Add(a, k[68]))
	if u(en) <= u(bx) {
		V = em
		goto d
	}
	F = bx
	goto r
d:
	m.G0 = g + 688
	return V
a:
	return 0
g:
	V = 1
	goto d
v:
	as = q + 228
	at = q + 224
	au = 0
	av = au
	X = au
z:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 232, 4)))
	aw = bN + X*12
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if ax == 0 {
		T = av
		goto h
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	ay = bO
	G = ax
	Y = 0
A:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	aA = 10000
	if u(G) < u(aA) {
		goto B
	}
	K = aA
C:
	t = K << 6
	eo = j(*U(p.Add(a, v(u(Z))+28)))
	if v(base.I64_extend_i32_u(az)+base.I64_extend_i32_u(t)) <= v(eo) {
		ab = Z
		ac = az
		goto i
	}
	aa = Fn59052(m, e, t)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if aa != 0 {
		goto D
	}
	L = 0
E:
	aB = 0
	if t == aB {
		goto F
	}
	base.MemoryFill(m, L, i(0), t)
F:
	ad = aB
	ae = L
	af = ay
	ag = 1
G:
	Fn56537(m, af, F, Y+ad, ae)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aC = 1
	aD = af + 264
	N = ad + aC
	if K != N {
		ad = N
		ae = ae + 64
		af = aD
		ag = ag + aC
		goto G
	}
	if N == 0 {
		goto j
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 48, 4)))
	f = L
	aF = ag
H:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ep = j(*B(p.Add(a, base.MemoryEA(m, v(u(f+58)), 0, 1))))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 32, 4)))
	bU = m.T0[bT].(func(*base.Module, i, j, i) i)(m, aG, ep, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	eq = j(*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 32, 4)))
	bY = m.T0[bX].(func(*base.Module, i, j, i) i)(m, aH, eq, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto b
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aJ = f + 4
	er = j(*U(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4))))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 32, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, j, i) i)(m, aI, er, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	es = j(*U(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 32, 4)))
	b6 = m.T0[b5].(func(*base.Module, i, j, i) i)(m, aK, es, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto b
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	aL = f + 60
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9<<3)), 11172688, 4)))
	cb = Fn56519(m, b8, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	w = f + 56
	cd = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 28, 4)))
	cg = m.T0[cf].(func(*base.Module, i, d) i)(m, aM, base.F64_convert_i32_u(cd&3))
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 28, 4)))
	cl = m.T0[ck].(func(*base.Module, i, d) i)(m, aN, base.F64_convert_i32_u(ci))
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	cn = i(*B(p.Add(a, u(w))))
	if cn&16 == 0 {
		goto I
	}
	co = Fn56519(m, aO, 801962)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto k
	}
b:
	T = 1
h:
	bs = X + 1
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if u(eg) < u(eh) {
		goto J
	}
	bt = at
K:
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	if u(ei) <= u(bs) {
		goto L
	}
	av = T
	X = bs
	goto z
t:
	ar = 228
	goto u
L:
	bu = base.B2i32(T == 0)
	goto w
M:
	Fn12960(m, 444521)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	T = 0
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4))) = ac + t
	L = ab + ac
	goto E
B:
	K = G
	goto C
D:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4)))
	ab = aa
	ac = bQ
	goto i
j:
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	S = e + d9
	am = 0
	bo = *I(p.Add(a, v(u(e))+20))
	if bo == am {
		h = am
		goto l
	}
	o = bo
O:
	if u(S) < u(o) {
		goto m
	}
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if u(o+ea) < u(S) {
		goto m
	}
	h = o
l:
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	if S == h+ec {
		goto e
	}
	bq = S - h
	*I(p.Add(a, v(u(h))+40)) = bq
	if e == h {
		goto e
	}
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if bq != ed {
		goto e
	}
	Fn59057(m, e, h)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
e:
	Fn59059(m, e)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	br = G - K
	if br != 0 {
		ay = aD
		G = br
		Y = Y + N
		goto A
	}
	goto N
k:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	et = *J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 32, 4)))
	cu = m.T0[ct].(func(*base.Module, i, j, i) i)(m, aP, et, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 32, 4)))
	cy = m.T0[cx].(func(*base.Module, i, j, i) i)(m, aQ, eu, 1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto b
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 28, 4)))
	cD = m.T0[cC].(func(*base.Module, i, d) i)(m, aR, base.F64_convert_i32_u(cA))
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if aT == aS {
		goto P
	}
	aU = aT + aS
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 106, 1))))
	cH = cF | cG
	*B(p.Add(a, u(aU))) = b(cH)
Q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if aW == aV {
		goto R
	}
	aX = aW + aV
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))))
	cP = cN | cO
	*B(p.Add(a, u(aX))) = b(cP)
S:
	aY = i(*B(p.Add(a, u(aL))))
	switch aY + -30 {
	case 0, 2:
		goto T
	case 1:
		goto f
	default:
	}
	if aY != 1 {
		goto f
	}
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 4375
	*I(p.Add(a, v(u(g))+8)) = 507062
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = ev
	cV = *I(p.Add(a, u(aJ)))
	*I(p.Add(a, v(u(g))+16)) = cV
	ew = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, u(g))) = ew
	cW = *I(p.Add(a, k[63]))
	Fn52839(m, cW, g)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	O = g + 16
	cY = 0
	aZ = *I(p.Add(a, k[63]))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 88, 4)))
	if a0 == cY {
		goto U
	}
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	cZ = *I(p.Add(a, u(O)))
	ah = a0
V:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 100, 4)))
	if a1 == 0 {
		goto W
	}
	z = a1
X:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	if c0 != cZ {
		goto Y
	}
	ey = *J(p.Add(a, u(z)))
	if ey == ex {
		C = z
		goto n
	}
Y:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 348, 4)))
	if a2 != 0 {
		z = a2
		goto X
	}
W:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 116, 4)))
	if a3 != 0 {
		ah = a3
		goto V
	}
U:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 100, 4)))
	if a4 == 0 {
		goto Z
	}
	ez = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	c1 = *I(p.Add(a, u(O)))
	ai = a4
aa:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 100, 4)))
	if a5 == 0 {
		goto ab
	}
	A = a5
ac:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	if c2 != c1 {
		goto ad
	}
	eA = *J(p.Add(a, u(A)))
	if eA == ez {
		C = A
		goto n
	}
ad:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 348, 4)))
	if a6 != 0 {
		A = a6
		goto ac
	}
ab:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 116, 4)))
	if a7 != 0 {
		ai = a7
		goto aa
	}
Z:
	C = 0
n:
	if C == 0 {
		goto ae
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	c3 = Fn9478(m, a8)
	a = m.M
	c4 = Fn52823(m, g+32, 655, a8, c3, l0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(c))+44))
	ba = g + 32
	c6 = *I(p.Add(a, k[69]))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 24, 4)))
	c9 = m.T0[c8].(func(*base.Module, i, i, i, i) i)(m, a9, ba, c4-ba, c6)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(c))+44))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	if aj == 0 {
		goto af
	}
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 106, 1))))
	dd = db & (dc ^ -1)
	*B(p.Add(a, u(aj))) = b(dd)
o:
	dg = *I(p.Add(a, v(u(c))+48))
	dh = *I(p.Add(a, v(u(C))+12))
	di = Fn56526(m, dg, dh)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		goto b
	}
ae:
	dk = 0
	Q = *I(p.Add(a, k[63]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4))), u(dk))
	dl = base.AtomicLoad32_8u(m, Q, i(28))
	if dl != 1 {
		goto f
	}
	dm = 0
	base.AtomicStore32_8(m, Q, i(28), dm)
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	Fn57688(m, dn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = 0
	dq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = dq + 1
f:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ak = f + 52
	eB = j(*U(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))))
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 32, 4)))
	dt = m.T0[ds].(func(*base.Module, i, j, i) i)(m, bb, eB&16383, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		goto b
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	eC = j(*U(p.Add(a, u(ak))))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 32, 4)))
	dx = m.T0[dw].(func(*base.Module, i, j, i) i)(m, bc, j(v(eC)>>14)&65535, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		goto b
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	dz = i(*H(p.Add(a, u(w))))
	be = i(u(dz)>>6) & 7
	if be != 0 {
		goto ag
	}
	bz = 0
ah:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 32, 4)))
	dC = m.T0[dB].(func(*base.Module, i, j, i) i)(m, bd, bz, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC != 0 {
		goto b
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+59)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))) = b(dF)
	dG = 18410512
	r = 0
	l = *I(p.Add(a, base.MemoryEA(m, 18410512, 4, 4)))
	if l == r {
		n = r
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 1))))
	bf = base.I32_popcnt(l)
	if 1 < u(bf) {
		goto ai
	}
	R = (l + -1) & s
p:
	dI = *I(p.Add(a, k[70]))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(dI+R<<2)), 0, 4)))
	if bg == 0 {
		n = r
		goto c
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	if bh == 0 {
		n = r
		goto c
	}
	D = bh
aj:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if E == s {
		goto ak
	}
	if 1 < u(bf) {
		goto al
	}
	al = E & (l + -1)
q:
	if al != R {
		n = r
		goto c
	}
am:
	bi = *I(p.Add(a, u(D)))
	if bi != 0 {
		D = bi
		goto aj
	}
	n = r
c:
	if n == 0 {
		goto M
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if dM != 0 {
		goto an
	}
	bj = 0
ao:
	dN = Fn56519(m, dE, bj)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto b
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	dQ = i(*B(p.Add(a, u(w))))
	dR = Fn56538(m, i(u(dQ)>>2)&3)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = Fn56519(m, dP, dR)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		goto b
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	dW = i(*H(p.Add(a, u(w))))
	if dW&32 != 0 {
		goto ap
	}
	bk = 838778
aq:
	dX = Fn56519(m, dV, bk)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != 0 {
		goto b
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	eD = j(*U(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4))))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 32, 4)))
	d1 = m.T0[d0].(func(*base.Module, i, j, i) i)(m, bl, eD, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != 0 {
		goto b
	}
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	d4 = *I(p.Add(a, u(ak)))
	if d4&1073741824 != 0 {
		goto ar
	}
	bm = 838778
as:
	d5 = Fn56519(m, d3, bm)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 != 0 {
		goto b
	}
	d7 = Fn26892(m, l0, aE)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 != 0 {
		goto b
	}
	bn = aF + -1
	if bn == 0 {
		goto j
	}
	f = f + 64
	aF = bn
	goto H
I:
	cq = Fn56519(m, aO, 838778)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto b
	}
	goto k
P:
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if cI != 1 {
		goto at
	}
	cJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 17, 1))) = b(cJ)
	cK = m.G1
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK+384)), 0, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4))) = cM
at:
	goto Q
R:
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 1))))
	if cQ != 1 {
		goto au
	}
	cR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 17, 1))) = b(cR)
	cS = m.G1
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cS+384)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4))) = cU
au:
	goto S
af:
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 1))))
	if de != 1 {
		goto o
	}
	df = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 17, 1))) = b(df)
	goto o
ag:
	bz = base.I64_extend_i32_u(i(512) << (uint(be) % 32))
	goto ah
ai:
	if u(s) < u(l) {
		R = s
		goto p
	}
	dH = base.I32_rem_u_s(s, l&255)
	R = dH
	goto p
ak:
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 1))))
	if dK != s {
		goto am
	}
	n = D
	goto c
al:
	if u(E) < u(l) {
		al = E
		goto q
	}
	dJ = base.I32_rem_u_s(E, l)
	al = dJ
	goto q
an:
	bj = dL
	goto ao
ap:
	bk = 801962
	goto aq
ar:
	bm = 801962
	goto as
av:
	h = am
	goto l
m:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn59057(m, e, o)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if bp != 0 {
		o = bp
		goto O
	}
	goto av
J:
	bt = as
	goto K
	goto g
}
func Fn57028(m *base.Module, l0 int32) {
	a := m.M
	var ag, c, ah, ai, aj, ak, n, al, am, an, ao, ap, aq, ar, as, at i
	var au, s, t, av, aw, w, ax, x, ay, y, az, o, aA, aB, z, A i
	var aC, aD, C, aE, D, aF, E, aG, aH, aI, F, G, aJ, aK, H, aL i
	var K, aM, L, aN, N, aO, aP, O, P, Q, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, d, e, a5, a6, a7, a8, a9 i
	var ba, bb, bc, R, bd, be, S, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, T, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, g, cb, l, q, V, h, cc, W, cd, f, ce, X, cf, cg i
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, Y i
	var cw, cx, cy i
	var cz, Z, cA, cB, aa, r, ab, cC, ac, ad, cD, cE, cF, cG, cH, cI j
	var cJ, ae, af, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU j
	_, _, _, _, _, _, _, _, _, _, _ = aq, aX, bb, bm, bu, bE, bL, bQ, bS, cn, cr
	ag = m.G0
	c = ag - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 5908
	*I(p.Add(a, v(u(c))+92)) = 512797
	cz = *J(p.Add(a, v(u(c))+92))
	*J(p.Add(a, v(u(c))+64)) = cz
	Fn52839(m, l0, c+64)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if 3 <= u(ai+-2) {
		goto l
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	if aj < 1 {
		goto m
	}
	ak = m.G1
	n = ak + 528
n:
	al = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(al))
	am = base.AtomicLoad32_8u(m, l0, i(28))
	if am != 1 {
		goto o
	}
	an = 0
	base.AtomicStore32_8(m, l0, i(28), an)
	ao = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = ar + 1
o:
	as = 0
	Z = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870656, 4))))
	if Z == 0 {
		N = as
		goto p
	}
	at = m.G1
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(at+536)), 0, 1))))
	if au != 0 {
		goto q
	}
	s = m.G1
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s+536)), 0, 1))) = b(t)
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+512)), 0, 1))))
	if av&t == 0 {
		goto r
	}
	aw = m.G1
	y = aw + 508
s:
	az = m.G1
	Fn53267(m)
	a = m.M
	cA = j(*U(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(az+528)), 0, 8))) = cA
q:
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aa = 0
	o = 14870720
	r = aa
	ab = aa
t:
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(cB)>>(uint(r)%64)))&255<<6)), 0, 8)))
	ac = cC ^ ab
	ad = r + 8
	if ad != 64 {
		o = o + 8
		r = ad
		ab = ac
		goto t
	}
	aA = m.G1
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+536)), 0, 1))))
	if aB != 0 {
		goto u
	}
	z = m.G1
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z+536)), 0, 1))) = b(A)
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+512)), 0, 1))))
	if aC&A == 0 {
		goto v
	}
	aD = m.G1
	E = aD + 508
w:
	aG = m.G1
	Fn53267(m)
	a = m.M
	cD = j(*U(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG+528)), 0, 8))) = cD
u:
	*J(p.Add(a, u(n))) = ac
	aH = m.G1
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+536)), 0, 1))))
	if aI != 0 {
		goto x
	}
	F = m.G1
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F+536)), 0, 1))) = b(G)
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+512)), 0, 1))))
	if aJ&G == 0 {
		goto y
	}
	aK = m.G1
	L = aK + 508
z:
	aN = m.G1
	Fn53267(m)
	a = m.M
	cE = j(*U(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aN+528)), 0, 8))) = cE
x:
	cF = *J(p.Add(a, u(n)))
	cG = base.I64_rem_u_s(cF, Z)
	N = base.I32_wrap_i64(cG)
p:
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	O = aP * N
	if O == aO {
		goto A
	}
	P = O
B:
	Q = P + -1
	if Q != 0 {
		P = Q
		goto B
	}
A:
	*I(p.Add(a, v(u(c))+88)) = 5924
	*I(p.Add(a, v(u(c))+84)) = 512797
	cH = *J(p.Add(a, v(u(c))+84))
	*J(p.Add(a, v(u(c))+56)) = cH
	Fn52839(m, l0, c+56)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(l0))+456))
	if 0 < aR {
		goto n
	}
m:
	aS = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(aS))
	aT = base.AtomicLoad32_8u(m, l0, i(28))
	if aT != 1 {
		goto C
	}
	aU = 0
	base.AtomicStore32_8(m, l0, i(28), aU)
	aV = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = aY + 1
C:
	aZ = m.G1
D:
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(184), 4)))))
	if a0 == 0 {
		goto g
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 4135
	*I(p.Add(a, v(u(c))+120)) = 512797
	cI = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+48)) = cI
	a2 = Fn56865(m, a1+64, c+48)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ+516)), 0, 4))) = a2
	*I(p.Add(a, v(u(c))+104)) = 4161
	*I(p.Add(a, v(u(c))+100)) = 512797
	cJ = *J(p.Add(a, v(u(c))+100))
	*J(p.Add(a, v(u(c))+40)) = cJ
	Fn52839(m, l0, c+40)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
E:
	d = *I(p.Add(a, v(u(l0))+180))
	if d == 0 {
		goto F
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 8)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if a5&240 != 32 {
		goto G
	}
	af = *J(p.Add(a, v(u(d))+20))
	a6 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(a6))
	a7 = base.AtomicLoad32_8u(m, e, i(28))
	if a7 != 1 {
		goto H
	}
	a8 = 0
	base.AtomicStore32_8(m, e, i(28), a8)
	a9 = *I(p.Add(a, v(u(e))+4))
	Fn57688(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = bc + 1
H:
	R = *I(p.Add(a, k[71]))
	bd = Fn56934(m, R+98376, af&4294967295*1048577+j(v(af)>>32)^1653893711)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+124)) = 1045
	*I(p.Add(a, v(u(c))+120)) = 337767
	S = R + bd&511*96 + 72
	*I(p.Add(a, v(u(c))+116)) = S
	cK = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+16)) = cK
	Fn52839(m, S, c+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+112)) = 1046
	*I(p.Add(a, v(u(c))+108)) = 337767
	cL = *J(p.Add(a, v(u(c))+108))
	*J(p.Add(a, v(u(c))+8)) = cL
	Fn52839(m, e, c+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	cM = *J(p.Add(a, v(u(e))+104))
	if ae != cM {
		goto h
	}
	bh = *I(p.Add(a, v(u(d))+48))
	if bh&240 != 32 {
		goto I
	}
	Fn56958(m, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	Fn57022(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
h:
	bS = Fn56864(m, c+116)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
J:
	bU = *I(p.Add(a, k[71]))
	bV = Fn56868(m, bU+64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto E
	}
	bX = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(bX))
	bY = base.AtomicLoad32_8u(m, l0, i(28))
	if bY != 1 {
		goto K
	}
	bZ = 0
	base.AtomicStore32_8(m, l0, i(28), bZ)
	b0 = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	cr = 0
	cs = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = cs + 1
K:
	ct = *I(p.Add(a, k[71]))
	Fn56866(m, ct+64)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto L
	}
	Y = Fn9143(m)
	a = m.M
	if Y != 0 {
		goto M
	}
N:
	goto D
b:
	return
l:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	w = m.G1
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w+512)), 0, 1))) = b(ax)
	x = w + 508
	ay = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = ay
	y = x
	goto s
v:
	C = m.G1
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C+512)), 0, 1))) = b(aE)
	D = C + 508
	aF = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = aF
	E = D
	goto w
y:
	H = m.G1
	aL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H+512)), 0, 1))) = b(aL)
	K = H + 508
	aM = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = aM
	L = K
	goto z
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, v(u(c))+80)) = 5947
	*I(p.Add(a, v(u(c))+76)) = 512797
	cU = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, u(c))) = cU
	Fn52839(m, l0, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto O
	}
	b7 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(192), 4))), u(b7))
	b8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(184), 4)))))
	if b8 != 0 {
		goto P
	}
	b9 = *I(p.Add(a, v(u(l0))+188))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 8, 4)))
	if ca != 0 {
		goto Q
	}
	g = *I(p.Add(a, v(u(l0))+172))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	l = g + cb
	q = 0
	V = *I(p.Add(a, v(u(g))+20))
	if V == q {
		f = q
		goto j
	}
	h = V
R:
	if u(l) < u(h) {
		goto k
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	if u(h+cc) < u(l) {
		goto k
	}
	f = h
j:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if l == f+ce {
		goto e
	}
	X = l - f
	*I(p.Add(a, v(u(f))+40)) = X
	if g == f {
		goto e
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if X != cf {
		goto e
	}
	Fn59057(m, g, f)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
e:
	Fn59059(m, g)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	ci = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(ci))
	cj = base.AtomicLoad32_8u(m, l0, i(28))
	if cj != 1 {
		goto S
	}
	ck = 0
	base.AtomicStore32_8(m, l0, i(28), ck)
	cl = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	cn = 0
	co = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = co + 1
S:
	m.G0 = c + 128
	return
a:
	b2 = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, b3+64)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto T
	}
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto b
f:
	bQ = Fn56864(m, c+116)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto J
F:
	bG = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(bG))
	bH = base.AtomicLoad32_8u(m, l0, i(28))
	if bH != 1 {
		goto U
	}
	bI = 0
	base.AtomicStore32_8(m, l0, i(28), bI)
	bJ = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = 0
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = bM + 1
U:
	bN = *I(p.Add(a, k[71]))
	Fn56866(m, bN+64)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto V
	}
	goto g
G:
	bo = *I(p.Add(a, v(u(d))+20))
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 8)))
	bp = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(bp))
	bq = base.AtomicLoad32_8u(m, e, i(28))
	if bq != 1 {
		goto W
	}
	br = 0
	base.AtomicStore32_8(m, e, i(28), br)
	bs = *I(p.Add(a, v(u(e))+4))
	Fn57688(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 0
	bv = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = bv + 1
W:
	bw = *I(p.Add(a, k[71]))
	*I(p.Add(a, v(u(c))+124)) = 1054
	*I(p.Add(a, v(u(c))+120)) = 337767
	T = bw + base.I32_wrap_i64(cO)&511*96 + 49224
	*I(p.Add(a, v(u(c))+116)) = T
	cP = *J(p.Add(a, v(u(c))+120))
	*J(p.Add(a, v(u(c))+32)) = cP
	Fn52839(m, T, c+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+112)) = 1055
	*I(p.Add(a, v(u(c))+108)) = 337767
	cQ = *J(p.Add(a, v(u(c))+108))
	*J(p.Add(a, v(u(c))+24)) = cQ
	Fn52839(m, e, c+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto d
	}
	cR = *J(p.Add(a, v(u(e))+104))
	if ae != cR {
		goto f
	}
	bz = *I(p.Add(a, v(u(d))+48))
	if bz&240 != 32 {
		goto X
	}
	Fn56958(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto d
	}
	Fn57022(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto d
	}
	goto f
c:
	bl = i(m.ExcTag)
	cN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = Fn56864(m, c+116)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(cN)
		m.ExcPending = 1
	}
	goto a
I:
	Fn57023(m, d)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto c
	}
	goto h
d:
	bD = i(m.ExcTag)
	cS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = Fn56864(m, c+116)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(cS)
		m.ExcPending = 1
	}
	goto a
X:
	Fn57023(m, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto d
	}
	goto f
V:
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
T:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	goto b
Q:
	Fn58989(m, 1418921, 512797, 5951)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn58989(m, 1087656, 512797, 5950)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	f = q
	goto j
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, g, h)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	if W != 0 {
		h = W
		goto R
	}
	goto Y
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cw = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cw+28)), 0, 4))) = Y
	goto N
}
func Fn57702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ai, b3, c, b4, A, b5, b6, b7, av, F, aw, b8, aj, ax, G, ay i
	var az, ak, b9, ca, V, cb, C, al, cc, cd, W, am, aA, D, an, aB i
	var aC, aD, T, ao, ce, aE, cf, cg, ch, ci, aF, aG, s, aH, aI, d i
	var x, K, aJ, aK, cj, aL, aM, ck, cl, aN, aO, cm, cn, co, aP, aQ i
	var X, aR, aS, aT, aU, aV, cp, aW, aX, cq, cr, aY, aZ, cs, ct, cu i
	var n, g, Y, cv, cw, cx, cy, ap, aq, a0, a1, cz, a2, a3, e, y i
	var L, a4, a5, cA, a6, a7, cB, cC, a8, a9, cD, cE, cF, ba, bb, Z i
	var bc, bd, be, bf, bg, cG, bh, bi, cH, cI, bj, bk, cJ, cK, cL, o i
	var h, cM, cN, cO, bl, bm, f, z, N, bn, bo, cP, bp, bq, cQ, cR i
	var br, bs, cS, cT, cU, bt, bu, aa, bv, bw, bx, by, bz, cV, bA, bB i
	var cW, cX, bC, bD, cY, cZ, c0, q, l, bE, c1, bF, ar, as, at, E i
	var ab, c2, au, U, c3, c4, c5, c6, c7, bG, c8, bH, c9, da, ac, t i
	var ad, O, bI, db, dc, P, dd, Q, de, r, df, dg, dh, di, dj, dk i
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA i
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, R, dP i
	var bJ, dQ, bK, dR, bL, dS, dT, bM, dU, dV, bN, dW, dX, dY, dZ, d0 i
	var d1, bO, bP, d2, d3, d4, ae, bQ, bR, bS, af, bT, bU, bV, d5, d6 i
	var d7, d8, ag, bW, bX, bY, ah, bZ, b0, b1, d9, ea, eb, ec, ed, ee i
	var ef, eg, eh, ei, ej, w i
	var b2, ek, el j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c2, df, dh, dj, dl, dn, dp, ds, du, dw, dy, dA, dC, dE, dG, dJ
	_, _, _, _ = dL, d6, ea, ei
	ai = 0
	b3 = m.G0
	c = b3 - 1728
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1724, 4))) = l1
	b2 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+680)), 0, 8))) = b2
	*J(p.Add(a, v(u(c))+672)) = b2
	*I(p.Add(a, v(u(c))+668)) = ai
	*I(p.Add(a, v(u(c))+256)) = 100
	if l3 == ai {
		A = ai
		goto m
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 184, 4)))
	A = b4
m:
	if l0 == 0 {
		goto n
	}
	b5 = 0
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 42, 1))))
	if b7 < b5 {
		goto o
	}
	av = 116
p:
	F = A + av
	aw = Fn57716(m, F)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aw == 0 {
		goto q
	}
	aj = 0
	ax = F & (aj - b6)
	G = *I(p.Add(a, k[31]))
	ay = ax + (G - aw<<1)
	az = ay + -8
	ak = aj - G
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+-7)), 0, 1))))
	V = az&ak + b9<<8 + ca
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(ax)), 42, 1))))
	if cb < aj {
		goto r
	}
	if F == V {
		goto g
	}
	C = V
s:
	al = C & ak
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+-2)), 0, 1))))
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+-1)), 0, 1))))
	W = cc<<8 | cd
	if u(G) <= u(W) {
		goto t
	}
	if W != 0 {
		goto u
	}
	am = 0
v:
	if F != am {
		C = am
		goto s
	}
	s = C
h:
	aH = c + 1724
	aI = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if u(l2) <= u(d) {
		n = aI
		g = aI
		goto b
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	K = x & 255
	if x < 0 {
		goto w
	}
	n = d + 1
	g = K
b:
	*I(p.Add(a, u(aH))) = n
	Y = *I(p.Add(a, v(u(c))+1724))
	if Y == 0 {
		goto i
	}
	cv = 0
	cw = *I(p.Add(a, k[31]))
	if u(g) < u(cw<<1) {
		goto x
	}
	cx = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	cy = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cx)), 152, 1))) = b(cy)
	w = cv
f:
	m.G0 = c + 1728
	return w
i:
	w = 0
	goto f
y:
	ei = Fn59017(m, Q)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn58989(m, 0, 507245, 1221)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn58989(m, 909657, 507245, 1146)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn58989(m, 909689, 507245, 1138)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ed = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	ee = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ed)), 152, 1))) = b(ee)
	w = cf
	goto f
t:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 34, 4)))
	bW = 24
	bX = 65280
	bY = 8
	ah = *I(p.Add(a, v(u(al))+4))
	bZ = 24
	b0 = 65280
	b1 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = ah<<(uint(bZ)%32) | ah&b0<<(uint(b1)%32) | (i(u(ah)>>(uint(b1)%32))&b0 | i(u(ah)>>(uint(bZ)%32)))
	*I(p.Add(a, v(u(c))+60)) = ag<<(uint(bW)%32) | ag&bX<<(uint(bY)%32) | (i(u(ag)>>(uint(bY)%32))&bX | i(u(ag)>>(uint(bW)%32)))
	*I(p.Add(a, v(u(c))+48)) = W
	*I(p.Add(a, v(u(c))+56)) = C
	*I(p.Add(a, v(u(c))+52)) = (G + -1) & C
	d9 = *I(p.Add(a, k[72]))
	ea = Fn9386(m, d9, 1557723, c+48)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 34, 4)))
	bQ = 24
	bR = 65280
	bS = 8
	af = *I(p.Add(a, v(u(an))+4))
	bT = 24
	bU = 65280
	bV = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = af<<(uint(bT)%32) | af&bU<<(uint(bV)%32) | (i(u(af)>>(uint(bV)%32))&bU | i(u(af)>>(uint(bT)%32)))
	*I(p.Add(a, v(u(c))+28)) = ae<<(uint(bQ)%32) | ae&bR<<(uint(bS)%32) | (i(u(ae)>>(uint(bS)%32))&bR | i(u(ae)>>(uint(bQ)%32)))
	*I(p.Add(a, v(u(c))+16)) = T
	*I(p.Add(a, v(u(c))+24)) = D
	*I(p.Add(a, v(u(c))+20)) = aA & D
	d5 = *I(p.Add(a, k[72]))
	d6 = Fn9386(m, d5, 1557723, c+16)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 1088700, 501520, 746)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aE = l1 + 2
	if u(l2) < u(aE) {
		goto i
	}
	*I(p.Add(a, v(u(c))+1724)) = aE
	cf = 0
	cg = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	aF = ch<<8 | ci
	if u(cg) <= u(aF) {
		goto C
	}
	if A != 0 {
		goto E
	}
	aG = 0
F:
	s = aG
	goto h
o:
	av = 112
	goto p
a:
	return 0
g:
	Fn58989(m, 502139, 501520, 764)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if F == V {
		goto g
	}
	aA = G + -1
	D = V
G:
	an = D & ak
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+-2)), 0, 2))))
	aC = 8
	aD = (aB<<(uint(aC)%32) | i(u(aB)>>(uint(aC)%32))) & 65535
	if aD != 0 {
		goto H
	}
	T = 0
I:
	if u(G) <= u(T) {
		goto D
	}
	if T != 0 {
		goto J
	}
	ao = 0
K:
	if F != ao {
		D = ao
		goto G
	}
	s = D
	goto h
u:
	am = al + W
	goto v
H:
	T = aA & (D + aD)
	goto I
J:
	ao = an + T
	goto K
E:
	aG = A + aF
	goto F
w:
	if 4294967231 < u(x) {
		goto L
	}
	aJ = 0
	aK = d + 2
	if u(l2) < u(aK) {
		n = aJ
		g = aJ
		goto b
	}
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	n = aK
	g = K<<8&16128 | cj
	goto b
L:
	if 4294967263 < u(x) {
		goto M
	}
	aL = 0
	aM = d + 3
	if u(l2) < u(aM) {
		n = aL
		g = aL
		goto b
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	n = aM
	g = ck<<8 | K<<16&2031616 | cl
	goto b
M:
	if 4294967279 < u(x) {
		goto N
	}
	aN = 0
	aO = d + 4
	if u(l2) < u(aO) {
		n = aN
		g = aN
		goto b
	}
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	n = aO
	g = cm<<16 | K<<24&251658240 | cn<<8 | co
	goto b
N:
	if 4294967287 < u(x) {
		goto O
	}
	aP = 0
	aQ = d + 5
	if u(l2) < u(aQ) {
		n = aP
		g = aP
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	aR = 24
	aS = 65280
	aT = 8
	n = aQ
	g = X<<(uint(aR)%32) | X&aS<<(uint(aT)%32) | (i(u(X)>>(uint(aT)%32))&aS | i(u(X)>>(uint(aR)%32)))
	goto b
O:
	if 4294967291 < u(x) {
		goto P
	}
	aU = 0
	aV = d + 2
	if u(l2) < u(aV) {
		n = aU
		g = aU
		goto b
	}
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	n = aV
	g = K<<8 | cp | -1024
	goto b
P:
	if 4294967293 < u(x) {
		goto Q
	}
	aW = 0
	aX = d + 3
	if u(l2) < u(aX) {
		n = aW
		g = aW
		goto b
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	n = aX
	g = K<<16 | cq<<8 | cr | -131072
	goto b
Q:
	aY = 0
	aZ = d + 4
	if u(l2) < u(aZ) {
		n = aY
		g = aY
		goto b
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	n = aZ
	g = cs<<16 | ct<<8 | cu | -16777216
	goto b
x:
	ap = g & 1
	if ap != 0 {
		goto R
	}
	aq = 0
	bF = Y
	ar = aq
	as = aq
	at = aq
S:
	E = i(u(g) >> 1)
	ab = bF + E
	c2 = base.B2i32(u(l2) < u(ab))
	if u(l2) < u(ab) {
		goto T
	}
	au = ab
U:
	if l3 == 0 {
		w = au
		goto f
	}
	if u(l2) < u(ab) {
		w = au
		goto f
	}
	if ap == 0 {
		goto j
	}
	if ar != 0 {
		goto j
	}
	ac = c + 256
	t = 0
	ad = as
	O = at
k:
	bI = t + E
	if u(bI) < 1024 {
		P = c + 688
		goto V
	}
	db = Fn9055(m, bI)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	P = db
V:
	dd = *I(p.Add(a, k[31]))
	if u(t) < u(dd) {
		goto W
	}
	Q = Fn52838(m, c+88, 1, 12684)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 156, 4))) = 1192
	*I(p.Add(a, v(u(Q))+152)) = 507245
	*I(p.Add(a, u(Q))) = 11200404
	r = Q + 4
	df = Fn9639(m, r, 1511535, 9)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	dh = Fn8113(m, r, l0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto c
	}
	dj = Fn9639(m, r, 1553880, 2)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	dl = Fn9639(m, r, 1512517, 21)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto c
	}
	dn = Fn8123(m, r, O)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto c
	}
	dp = Fn9639(m, r, 1512207, 9)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	dr = *I(p.Add(a, k[31]))
	ds = Fn8123(m, r, (dr+-1)&s)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	du = Fn9639(m, r, 1511953, 11)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto c
	}
	dw = Fn8123(m, r, ad)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto c
	}
	dy = Fn9639(m, r, 1510743, 17)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto c
	}
	dA = Fn8123(m, r, t)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto c
	}
	dC = Fn9639(m, r, 1517934, 14)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto c
	}
	dE = Fn8123(m, r, E)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto c
	}
	dG = Fn9639(m, r, 1517949, 12)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto c
	}
	dI = *I(p.Add(a, v(u(c))+1724))
	dJ = Fn8121(m, r, dI-l1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto c
	}
	goto y
R:
	a0 = 0
	a1 = Y + 1
	if u(l2) < u(a1) {
		w = a0
		goto f
	}
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	*I(p.Add(a, v(u(c))+1724)) = a1
	a2 = c + 1724
	a3 = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if u(l2) <= u(e) {
		o = a3
		h = a3
		goto d
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	L = y & 255
	if y < 0 {
		goto X
	}
	o = e + 1
	h = L
d:
	*I(p.Add(a, u(a2))) = o
	cM = *I(p.Add(a, v(u(c))+1724))
	if cM == 0 {
		w = a0
		goto f
	}
	cN = 0
	cO = *I(p.Add(a, k[31]))
	if u(cO) <= u(h) {
		goto B
	}
	bl = c + 1724
	bm = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if u(l2) <= u(f) {
		q = bm
		l = bm
		goto e
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	N = z & 255
	if z < 0 {
		goto Y
	}
	q = f + 1
	l = N
e:
	*I(p.Add(a, u(bl))) = q
	bE = *I(p.Add(a, v(u(c))+1724))
	if bE == 0 {
		w = cN
		goto f
	}
	c1 = *I(p.Add(a, k[31]))
	if u(c1) <= u(l) {
		goto A
	}
	bF = bE
	ar = l
	as = h
	at = cz
	goto S
X:
	if 4294967231 < u(y) {
		goto Z
	}
	a4 = 0
	a5 = e + 2
	if u(l2) < u(a5) {
		o = a4
		h = a4
		goto d
	}
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	o = a5
	h = L<<8&16128 | cA
	goto d
Z:
	if 4294967263 < u(y) {
		goto aa
	}
	a6 = 0
	a7 = e + 3
	if u(l2) < u(a7) {
		o = a6
		h = a6
		goto d
	}
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	o = a7
	h = cB<<8 | L<<16&2031616 | cC
	goto d
aa:
	if 4294967279 < u(y) {
		goto ab
	}
	a8 = 0
	a9 = e + 4
	if u(l2) < u(a9) {
		o = a8
		h = a8
		goto d
	}
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	o = a9
	h = cD<<16 | L<<24&251658240 | cE<<8 | cF
	goto d
ab:
	if 4294967287 < u(y) {
		goto ac
	}
	ba = 0
	bb = e + 5
	if u(l2) < u(bb) {
		o = ba
		h = ba
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
	bc = 24
	bd = 65280
	be = 8
	o = bb
	h = Z<<(uint(bc)%32) | Z&bd<<(uint(be)%32) | (i(u(Z)>>(uint(be)%32))&bd | i(u(Z)>>(uint(bc)%32)))
	goto d
ac:
	if 4294967291 < u(y) {
		goto ad
	}
	bf = 0
	bg = e + 2
	if u(l2) < u(bg) {
		o = bf
		h = bf
		goto d
	}
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	o = bg
	h = L<<8 | cG | -1024
	goto d
ad:
	if 4294967293 < u(y) {
		goto ae
	}
	bh = 0
	bi = e + 3
	if u(l2) < u(bi) {
		o = bh
		h = bh
		goto d
	}
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	o = bi
	h = L<<16 | cH<<8 | cI | -131072
	goto d
ae:
	bj = 0
	bk = e + 4
	if u(l2) < u(bk) {
		o = bj
		h = bj
		goto d
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	o = bk
	h = cJ<<16 | cK<<8 | cL | -16777216
	goto d
Y:
	if 4294967231 < u(z) {
		goto af
	}
	bn = 0
	bo = f + 2
	if u(l2) < u(bo) {
		q = bn
		l = bn
		goto e
	}
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	q = bo
	l = N<<8&16128 | cP
	goto e
af:
	if 4294967263 < u(z) {
		goto ag
	}
	bp = 0
	bq = f + 3
	if u(l2) < u(bq) {
		q = bp
		l = bp
		goto e
	}
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	q = bq
	l = cQ<<8 | N<<16&2031616 | cR
	goto e
ag:
	if 4294967279 < u(z) {
		goto ah
	}
	br = 0
	bs = f + 4
	if u(l2) < u(bs) {
		q = br
		l = br
		goto e
	}
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	q = bs
	l = cS<<16 | N<<24&251658240 | cT<<8 | cU
	goto e
ah:
	if 4294967287 < u(z) {
		goto ai
	}
	bt = 0
	bu = f + 5
	if u(l2) < u(bu) {
		q = bt
		l = bt
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 4)))
	bv = 24
	bw = 65280
	bx = 8
	q = bu
	l = aa<<(uint(bv)%32) | aa&bw<<(uint(bx)%32) | (i(u(aa)>>(uint(bx)%32))&bw | i(u(aa)>>(uint(bv)%32)))
	goto e
ai:
	if 4294967291 < u(z) {
		goto aj
	}
	by = 0
	bz = f + 2
	if u(l2) < u(bz) {
		q = by
		l = by
		goto e
	}
	cV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	q = bz
	l = N<<8 | cV | -1024
	goto e
aj:
	if 4294967293 < u(z) {
		goto ak
	}
	bA = 0
	bB = f + 3
	if u(l2) < u(bB) {
		q = bA
		l = bA
		goto e
	}
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	q = bB
	l = N<<16 | cW<<8 | cX | -131072
	goto e
ak:
	bC = 0
	bD = f + 4
	if u(l2) < u(bD) {
		q = bC
		l = bC
		goto e
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	cZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	c0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	q = bD
	l = cY<<16 | cZ<<8 | c0 | -16777216
	goto e
T:
	au = 0
	goto U
j:
	*I(p.Add(a, v(u(c))+252)) = 1170
	*I(p.Add(a, v(u(c))+248)) = 507245
	ek = *J(p.Add(a, v(u(c))+248))
	*J(p.Add(a, v(u(c))+8)) = ek
	U = Fn59087(m, s, l4, c+256, -1, c+8, c+668)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if ap != 0 {
		ac = U
		t = ar
		ad = as
		O = at
		goto k
	}
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 42, 1))))
	if -1 < c4 {
		goto al
	}
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-3)), 0, 1))))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-5)), 0, 1))))
	bG = c5&7 | c6&-16
am:
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	bH = c8 & 1073741823
	c9 = *I(p.Add(a, v(u(U))+4))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(U+8+c9<<2)), 0, 4)))
	ac = U
	t = bH - E + da&268435455
	ad = bH
	O = bG & 255
	goto k
al:
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-6)), 0, 1))))
	bG = c7 & -16
	goto am
W:
	if t == 0 {
		goto l
	}
	if t == 0 {
		goto l
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	base.MemoryCopy(m, P, s-dN&1073741823, t)
l:
	if E == 0 {
		goto an
	}
	dO = *I(p.Add(a, v(u(c))+1724))
	base.MemoryCopy(m, P+t, dO, E)
an:
	R = P + ad
	dP = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 42, 1))))
	if -1 < dP {
		goto ao
	}
	bJ = R + -3
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	bK = 248
	dR = dQ&bK | O&7
	*B(p.Add(a, u(bJ))) = b(dR)
	bL = R + -5
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 1))))
	dT = dS&15 | O&bK
	*B(p.Add(a, u(bL))) = b(dT)
ap:
	*I(p.Add(a, v(u(c))+84)) = 1216
	*I(p.Add(a, v(u(c))+80)) = 507245
	*I(p.Add(a, v(u(c))+676)) = s
	el = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, u(c))) = el
	*I(p.Add(a, v(u(c))+684)) = l3
	bN = Fn59087(m, R, l4, ac, -1, c, c+668)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 4)))
	if dX == 0 {
		goto aq
	}
	dY = Fn57703(m, c+672, l4, R, bN, l5)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bO = dY
ar:
	if bO == 0 {
		goto z
	}
	if P == c+688 {
		goto as
	}
	Fn9058(m, P)
	a = m.M
as:
	bP = *I(p.Add(a, v(u(c))+668))
	if bP == 0 {
		goto at
	}
	Fn57697(m, bP)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
at:
	d3 = *I(p.Add(a, v(u(c))+1724))
	w = d3 + E
	goto f
c:
	m.ExcPending = 0
	m.G0 = c
	dL = Fn59017(m, Q)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bM = R + -6
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 1))))
	dV = dU&15 | O
	*B(p.Add(a, u(bM))) = b(dV)
	goto ap
aq:
	d0 = Fn57704(m, s, l4, R, bN, l5)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bO = d0
	goto ar
}
func Fn57771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bH, c, F, bI, al, bJ, am, an, ao, ap, aq, d, ar, as, G, e i
	var K, bK, bL, at, au, bM, bN, L, bO, av, aw, bP, N, ax, ay, bQ i
	var bR, O, g, bS, bT, az, aA, bU, bV, aB, aC, aD, aE, bW, l, bX i
	var bY, aF, s, f, aG, bZ, aH, aI, b0, b1, b2, b3, P, aJ, Q, R i
	var aK, b4, b5, aL, b6, aM, b7, aN, S, b8, b9, n, aO, aP, T, aQ i
	var aR, aS, aT, U, ca, aU, aV, V, cb, aW, aX, t, W, aY, X, cc i
	var Y, cd, aZ, a0, a1, ce, a2, a3, Z, a4, a5, o, aa, cf, cg, a6 i
	var ch, a7, a8, ab, a9, ac, ba, ad, ci, cj, bb, ck, cl, bc, bd, ae i
	var cm, cn, be, co, bf, cp, bg, bh, cq, bi, cr, bj, af, cs, ct, bk i
	var cu, bl, cv, w, ag, cw, cx, bm, q, bn, bo, bp, ah, cy, cz, cA i
	var cB, bq, cC, br, cD, bs, x, cE, bt, bu, bv, cF, ai, bw, bx, r i
	var y, cG, cH, by, cI, bz, cJ, bA, z, cK, cL, cM, cN, bB, cO, bC i
	var cP, bD, A, cQ, aj, C, D, ak, bE, bF, cR, cS i
	var cT, E, cU, bG j
	bH = m.G0
	c = bH - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 54, 1))))
	al = bI << 9
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 55, 1))))
	am = bJ << 1
	an = 0 - (al | am)
	if -1 < an {
		goto l
	}
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aq = ap + -1
	d = (ao - ap) & l1
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if ar != 0 {
		goto m
	}
	as = ao
n:
	G = F + as
	e = G + an
	K = G - am - al
o:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	if aq&l1 == bK<<8&16128|bL {
		goto p
	}
	at = 2
	au = e + at
	if u(au) < u(G) {
		e = au
		K = K + at
		goto o
	}
l:
	Fn58989(m, 502160, 510303, 2347)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 54, 1))))
	L = 8
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	av = bN<<(uint(L)%32) | bO + -1
	aw = av<<(uint(L)%32) | i(u(av&65280)>>(uint(L)%32))
	*H(p.Add(a, v(u(d))+54)) = h(aw)
	bP = *I(p.Add(a, u(l0)))
	*H(p.Add(a, base.MemoryEA(m, v(u(bP+aq&(d+54))), 0, 2))) = h(aw)
	if l4 != 0 {
		goto q
	}
	N = *I(p.Add(a, u(l0)))
	ax = i(*B(p.Add(a, v(u(l0))+9)))
	if ax != 0 {
		goto r
	}
	ay = 0
s:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 42, 1))))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 43, 1))))
	f = N + ay - (bQ<<8&32512|bR)<<1 + 4
t:
	if u(e) <= u(f) {
		goto f
	}
	aG = K - f
	if aG == 0 {
		goto f
	}
	base.MemoryCopy(m, f+2, f, aG)
f:
	bZ = *I(p.Add(a, k[31]))
	aH = (bZ + -1) & l1
	aI = 8
	b0 = aH<<(uint(aI)%32) | i(u(aH&65280)>>(uint(aI)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(b0)
	b1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 2))))
	if b1 != 0 {
		goto a
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if b2&64 == 0 {
		goto a
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if b3&64 == 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l3))+4))
	if P == 0 {
		goto a
	}
	aJ = 12
	Q = P + -1
	R = P*aJ + -4
	aK = 0
u:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if b4&4 == 0 {
		S = Q
		goto v
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	aL = b5 + R
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aL+-8)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 16, 4)))
	b7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))))
	if b7&4095 != 0 {
		goto w
	}
	aN = aM & 32767
x:
	S = aN
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 156
	*I(p.Add(a, v(u(c))+24)) = 340804
	cT = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = cT
	Fn57954(m, l2, l3, S, c+16)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l3+aJ+S<<2)), 0, 4)))
	n = i(u(b9)>>30)&1 + aK
	aO = -1
	aP = Q + aO
	if aP != aO {
		Q = aP
		R = R + -12
		aK = n
		goto u
	}
	if n == 0 {
		goto a
	}
	T = 0
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 2))))
	aR = 8
	aS = i(u((aQ<<(uint(aR)%32)|i(u(aQ)>>(uint(aR)%32)))&65528) >> 3)
	aT = aS + -2
	if aT == T {
		o = T
		goto d
	}
	U = *I(p.Add(a, u(l0)))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 54, 1))))
	aU = ca << 8
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 55, 1))))
	if aU|aV == 0 {
		o = T
		goto d
	}
	V = 0
	cb = *I(p.Add(a, k[31]))
	aW = i(*B(p.Add(a, v(u(l0))+9)))
	if aW != 0 {
		goto y
	}
	aX = V
z:
	t = aX + U + -2
	W = V
	aY = aU + aV
	X = aT
A:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	Y = 8
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+1)), 0, 1))))
	aZ = (V-cb)&l1 + cc<<(uint(Y)%32)&16128 + cd
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aZ+-4)), 0, 2))))
	if u(aS) <= u(i(u((a0<<(uint(Y)%32)|i(u(a0)>>(uint(Y)%32)))&65528)>>3)) {
		Z = W
		a4 = X
		goto B
	}
	a1 = -1
	ce = Fn57931(m, aZ, l2, a1)
	a = m.M
	a2 = ce + W
	a3 = X + a1
	if a3 == 0 {
		o = a2
		goto d
	}
	Z = a2
	a4 = a3
B:
	a5 = aY + -1
	if a5 != 0 {
		t = t + -2
		W = Z
		aY = a5
		X = a4
		goto A
	}
	o = Z
d:
	aa = i(*H(p.Add(a, v(u(l0))+6)))
	if u(aa) < u(o+n) {
		goto C
	}
	cf = i(*B(p.Add(a, v(u(d))+43)))
	cg = i(*B(p.Add(a, v(u(d))+42)))
	a6 = aa - n
	*H(p.Add(a, v(u(l0))+6)) = h(a6)
	ch = *I(p.Add(a, u(l0)))
	a7 = i(*B(p.Add(a, v(u(l0))+9)))
	if a7 != 0 {
		goto D
	}
	a8 = 0
E:
	ab = ch + a8 + (cf|cg<<8&32512)*-15 + aa*-20 + 30
	a9 = 20
	ac = n * a9
	ba = (a6&65535 - o) * a9
	if ba == 0 {
		goto F
	}
	base.MemoryCopy(m, ab+ac, ab, ba)
F:
	if ac == 0 {
		goto a
	}
	base.MemoryFill(m, ab, i(0), ac)
a:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+-5)), 0, 1))) = b(ad)
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 1))))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-3)), 0, 1))))
	bb = i(u(ci<<8|cj) >> 3)
	ck = *I(p.Add(a, k[31]))
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u((ad-ck)&l1)), 64, 2))))
	if cl == ad {
		goto G
	}
	bc = i(*B(p.Add(a, v(u(l0))+9)))
	if bc != 0 {
		goto H
	}
	bd = 0
I:
	ae = *I(p.Add(a, u(l0)))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 43, 1))))
	cn = i(*B(p.Add(a, v(u(ae))+42)))
	be = 0
	co = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	bf = co + -1
	if bf == be {
		bg = be
		goto J
	}
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l3+bf<<2)), 8, 4)))
	bg = cp & 268435455
J:
	bh = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+bg)), 0, 4))) = bh
	*I(p.Add(a, base.MemoryEA(m, v(u(bd-(cm|cn<<8&32512)<<1+ae+4-bb<<2+4)), 0, 4))) = bh
c:
	m.G0 = c + 32
	return
m:
	as = i(512) << (uint(ar) % 32)
	goto n
b:
	return
C:
	Fn58989(m, 167782, 510303, 2387)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn58989(m, 502148, 510303, 2360)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	O = 0
	g = *I(p.Add(a, u(l0)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 43, 1))))
	az = 1
	aA = 4 - (bS<<8&32512|bT)<<(uint(az)%32)
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 54, 1))))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 55, 1))))
	aB = bU<<9 | bV<<(uint(az)%32)
	if O-aB <= aA {
		s = O
		goto g
	}
	aC = i(*B(p.Add(a, v(u(l0))+9)))
	if aC != 0 {
		goto L
	}
	aD = 0
M:
	aE = g + aD
	bW = *I(p.Add(a, k[31]))
	l = aE + aA
N:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+1)), 0, 1))))
	if (bW+-1)&l4 != bX<<8&16128|bY {
		goto O
	}
	s = l
g:
	if u(e) <= u(s) {
		goto K
	}
	f = s + 2
	goto t
r:
	ay = i(512) << (uint(ax) % 32)
	goto s
L:
	aD = i(512) << (uint(aC) % 32)
	goto M
P:
	s = O
	goto g
O:
	aF = l + 2
	if u(aF) < u(aE-aB) {
		l = aF
		goto N
	}
	goto P
w:
	aN = i(u(aM) >> 16)
	goto x
y:
	aX = i(512) << (uint(aW) % 32)
	goto z
D:
	a8 = i(512) << (uint(a7) % 32)
	goto E
G:
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if cq&64 == 0 {
		goto c
	}
	bi = -1
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	bj = cr & 1023
	if bj == 0 {
		q = bi
		goto h
	}
	af = *I(p.Add(a, v(u(l2))+20))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 64, 4)))
	ct = i(*B(p.Add(a, v(u(af))+49)))
	if ct&128 != 0 {
		goto Q
	}
	bk = -72
R:
	cu = *I(p.Add(a, v(u(af))+52))
	bl = 24
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	w = cv
	ag = 0
S:
	cw = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 2))))
	if cw&4095 != 0 {
		goto i
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if cx != cs+bk+i(u(cu)>>10)&1023*bl+bl {
		goto i
	}
	q = ag
h:
	bn = 0
	bo = i(*B(p.Add(a, v(u(l0))+9)))
	if bo != 0 {
		goto T
	}
	bp = bn
U:
	ah = *I(p.Add(a, u(l0)))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 43, 1))))
	cz = i(*B(p.Add(a, v(u(ah))+42)))
	if l2 == 0 {
		x = q
		goto j
	}
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if cA&4 == 0 {
		x = q
		goto j
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	bq = cB + q*12
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 16, 4)))
	cD = i(*H(p.Add(a, base.MemoryEA(m, v(u(bq)), 8, 2))))
	if cD&4095 != 0 {
		goto V
	}
	bs = br & 32767
W:
	x = bs
j:
	if x == 0 {
		bt = bn
		goto X
	}
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l3+x<<2)), 8, 4)))
	bt = cE & 268435455
X:
	bu = l1 + bt
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(bu+5)), 0, 8))) = E
	bv = bp - (cy|cz<<8&32512)<<1 + ah + 4 + bb*-13
	*J(p.Add(a, base.MemoryEA(m, v(u(bv+18)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(bv+13)), 0, 8))) = E
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if cF&64 == 0 {
		goto c
	}
	ai = *I(p.Add(a, v(u(l3))+4))
	if ai == 0 {
		goto c
	}
	bw = 12
	bx = l3 + bw
	r = ai + -1
	y = ai*bw + -4
Y:
	if l2 == 0 {
		z = r
		goto k
	}
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if cG&4 == 0 {
		z = r
		goto k
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	by = cH + y
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(by+-8)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 16, 4)))
	cJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 2))))
	if cJ&4095 != 0 {
		goto Z
	}
	bA = bz & 32767
aa:
	z = bA
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 156
	*I(p.Add(a, v(u(c))+24)) = 340804
	cU = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = cU
	Fn57954(m, l2, l3, z, c+8)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(bx+z<<2)), 0, 4)))
	if cL&1073741824 == 0 {
		goto ab
	}
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if cM&4 == 0 {
		A = r
		goto ac
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	bB = cN + y
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bB+-8)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 16, 4)))
	cP = i(*H(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 2))))
	if cP&4095 != 0 {
		goto ad
	}
	bD = bC & 32767
ae:
	A = bD
ac:
	if A != 0 {
		goto af
	}
	aj = 0
ag:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(bx+A<<2)), 0, 4)))
	if 0 <= C {
		goto ah
	}
	D = -1
e:
	ak = l1 + aj + D
	bG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ak+-20)), 0, 8))) = bG
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+-4)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ak+-12)), 0, 8))) = bG
ab:
	bE = -1
	bF = r + bE
	if bF != bE {
		r = bF
		y = y + -12
		goto Y
	}
	goto c
H:
	bd = i(512) << (uint(bc) % 32)
	goto I
Q:
	bk = -48
	goto R
ai:
	q = bi
	goto h
i:
	bm = ag + 1
	if bj != bm {
		w = w + 12
		ag = bm
		goto S
	}
	goto ai
T:
	bp = i(512) << (uint(bo) % 32)
	goto U
V:
	bs = i(u(br) >> 16)
	goto W
Z:
	bA = i(u(bz) >> 16)
	goto aa
ad:
	bD = i(u(bC) >> 16)
	goto ae
af:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8+A<<2)), 0, 4)))
	aj = cQ & 268435455
	goto ag
ah:
	if C&536870912 != 0 {
		D = -2
		goto e
	}
	if C&268435456 != 0 {
		D = -5
		goto e
	}
	D = C&268435455 - aj
	goto e
}
func Fn58343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var bk, c, bl, f, d, bm, bn, ab, bo, ac, bp, ad, s, bq, r, br i
	var bs, bt, ae, af, bu, ag, ah, g, bv, ai, A, bw, bx, by, aj, ak i
	var al, l, bz, am, C, bA, bB, bC, e, an, bD, bE, ao, bF, bG, bH i
	var ap, D, bI, aq, bJ, ar, bK, E, bL, bM, as, bN, F, at, bO, bP i
	var bQ, bR, bS, bT, bU, bV, au, bW, av, bX, aw, bY, ax, n, ay, bZ i
	var G, K, az, aA, b0, b1, aB, b2, b3, aC, b4, b5, aD, aE, L, t i
	var aF, aG, aH, aI, N, O, b6, w, aJ, aK, o, b7, aL, b8, b9, ca i
	var P, aM, aN, aO, cb, cc, cd, aP, ce, Q, aQ, cf, cg, aR, ch, aS i
	var ci, aT, cj, aU, q, ck, R, aV, x, S, cl, cm, aW, cn, co, T i
	var aX, cp, cq, aY, V, W, cr, cs, aZ, a0, X, ct, a1, cu, cv, cw i
	var a2, a3, cx, Y, y, a4, a5, a6, cy, a7, a8, k, cz, a9, Z, cA i
	var cB, cC, cD, ba, bb, aa, cE, cF, bc, bd, cG, cH, be, bf, cI, bg i
	var cJ, cK, z i
	var cL, bh, bi, cM, bj j
	_, _ = bl, bF
	bk = m.G0
	c = bk - 32
	m.G0 = c
	bl = base.B2i32(l8 == -1)
	if l8 == -1 {
		goto p
	}
	f = l8
q:
	if l8 == -1 {
		goto r
	}
	d = l4
s:
	if d == 0 {
		s = f
		goto f
	}
	bm = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 47, 48))))
	if bm&4 == 0 {
		s = f
		goto f
	}
	bn = *I(p.Add(a, base.MemoryEA32(m, u(d), 60, 64)))
	ab = bn + f*12
	bo = *I(p.Add(a, base.MemoryEA32(m, u(ab), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA32(m, u(bo), 16, 20)))
	bp = i(*H(p.Add(a, base.MemoryEA32(m, u(ab), 8, 10))))
	if bp&4095 != 0 {
		goto t
	}
	ad = ac & 32767
u:
	s = ad
f:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 28, 32))) = 156
	*I(p.Add(a, v(u(c))+24)) = 340804
	cL = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = cL
	Fn57954(m, d, l5, s, c+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	r = l5 + 8
	br = *I(p.Add(a, base.MemoryEA32(m, u(r+s<<2+4), 0, 4)))
	if br&1073741824 == 0 {
		goto v
	}
	bs = *I(p.Add(a, base.MemoryEA32(m, u(l1), 12, 16)))
	bt = i(*B(p.Add(a, base.MemoryEA32(m, u(bs), 229, 230))))
	if bt == 1 {
		goto w
	}
	ae = *I(p.Add(a, base.MemoryEA32(m, u(l7), 36, 40)))
	switch ae + -14 {
	case 0, 2:
		goto x
	case 1:
		goto g
	default:
	}
	if ae != 5 {
		goto g
	}
x:
	af = *I(p.Add(a, base.MemoryEA32(m, u(l10), 0, 4)))
	if af != 0 {
		e = af
		goto e
	}
	bu = 0
	ag = *I(p.Add(a, base.MemoryEA32(m, 0, 14870640, 14870644)))
	if ag != 0 {
		goto y
	}
	ah = 64
z:
	g = Fn59055(m, bu, ah, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if g == 0 {
		goto A
	}
	ai = g + 16
	bh = 0
	*J(p.Add(a, base.MemoryEA32(m, u(ai), 0, 8))) = bh
	*J(p.Add(a, base.MemoryEA32(m, u(g), 8, 16))) = bh
	A = g + 24
	bw = 0
	*I(p.Add(a, base.MemoryEA32(m, u(A), 0, 4))) = bw
	*I(p.Add(a, u(ai))) = g
	*I(p.Add(a, base.MemoryEA32(m, u(g), 20, 24))) = g
	bx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	by = bx + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), u(by))
A:
	*I(p.Add(a, u(l10))) = g
	e = g
e:
	an = *I(p.Add(a, base.MemoryEA32(m, u(l3), 20, 24)))
	bD = *I(p.Add(a, base.MemoryEA32(m, u(an), 100, 104)))
	bE = *I(p.Add(a, v(u(an))+48))
	ao = i(u(bE)>>1) & 15
	if ao != 0 {
		goto B
	}
	cM = *J(p.Add(a, base.MemoryEA32(m, 0, 18514668, 18514676)))
	*J(p.Add(a, v(u(c))+24)) = cM
C:
	ar = 0
	*I(p.Add(a, v(u(c))+16)) = ar
	bK = *I(p.Add(a, v(u(l1))+12))
	E = Fn56658(m, bK, bD, l2, l5, c+24, f, c+20, c+16, e, ar)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if E != 0 {
		goto D
	}
	bM = *I(p.Add(a, base.MemoryEA32(m, u(l10), 0, 4)))
	if e == bM {
		goto h
	}
	as = *I(p.Add(a, base.MemoryEA32(m, u(e), 20, 24)))
	Fn59059(m, e)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if as == 0 {
		goto h
	}
	F = as
E:
	at = *I(p.Add(a, base.MemoryEA32(m, u(F), 8, 12)))
	Fn59057(m, e, F)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if at != 0 {
		F = at
		goto E
	}
h:
	bP = i(*B(p.Add(a, base.MemoryEA32(m, u(l1), 228, 229))))
	if bP != 0 {
		goto F
	}
	bQ = *I(p.Add(a, base.MemoryEA32(m, u(l1), 292, 296)))
	bR = *I(p.Add(a, base.MemoryEA32(m, u(bQ), 260, 264)))
	if bR != 0 {
		goto i
	}
F:
	bS = *I(p.Add(a, v(u(l1))+12))
	bT = *I(p.Add(a, base.MemoryEA32(m, u(bS), 220, 224)))
	if bT == 0 {
		goto i
	}
	Fn58989(m, 1452215, 512284, 2802)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f = l6
	goto q
r:
	d = l3
	goto s
t:
	ad = i(u(ac) >> 16)
	goto u
a:
	return 0
c:
	m.G0 = c + 32
	return z
d:
	be = 1
	bf = *I(p.Add(a, v(u(l7))+32))
	if bf == 0 {
		z = be
		goto c
	}
	cI = *I(p.Add(a, v(u(l7))+28))
	bg = l0 + cI
	cJ = i(*B(p.Add(a, base.MemoryEA32(m, u(bg), 0, 1))))
	cK = cJ & (bf ^ -1)
	*B(p.Add(a, u(bg))) = b(cK)
	z = be
	goto c
j:
	a4 = *I(p.Add(a, base.MemoryEA32(m, u(l7), 36, 40)))
	a5 = a4 + -14
	switch a5 {
	case 0, 2:
		goto k
	case 1:
		goto G
	default:
	}
	if a4 == 5 {
		goto k
	}
G:
	if 2 < u(a5) {
		bc = Y
		bd = y
		goto H
	}
k:
	a6 = *I(p.Add(a, base.MemoryEA32(m, u(l10), 0, 4)))
	if a6 != 0 {
		bb = a6
		aa = y
		goto I
	}
	cy = 0
	a7 = *I(p.Add(a, base.MemoryEA32(m, 0, 14870640, 14870644)))
	if a7 != 0 {
		goto J
	}
	a8 = 64
K:
	k = Fn59055(m, cy, a8, 0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if k == 0 {
		ba = y
		goto L
	}
	a9 = k + 16
	bj = 0
	*J(p.Add(a, base.MemoryEA32(m, u(a9), 0, 8))) = bj
	*J(p.Add(a, base.MemoryEA32(m, u(k), 8, 16))) = bj
	Z = k + 24
	cA = 0
	*I(p.Add(a, base.MemoryEA32(m, u(Z), 0, 4))) = cA
	*I(p.Add(a, u(a9))) = k
	*I(p.Add(a, base.MemoryEA32(m, u(k), 20, 24))) = k
	cB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Z, i(0), 4)))))
	cC = cB + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Z, i(0), 4))), u(cC))
	cD = *I(p.Add(a, v(u(c))+20))
	ba = cD
L:
	*I(p.Add(a, u(l10))) = k
	bb = k
	aa = ba
I:
	cE = Fn59051(m, bb, Y, aa)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	bc = cE
	bd = aa
H:
	cG = *I(p.Add(a, v(u(l7))+16))
	Fn58338(m, l0+cG, l7, l3, bc, bd)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto d
l:
	if X != -1 {
		Y = a0
		y = X
		goto j
	}
	ct = *I(p.Add(a, base.MemoryEA32(m, u(l7), 28, 32)))
	a1 = l0 + ct
	cu = i(*B(p.Add(a, base.MemoryEA32(m, u(a1), 0, 1))))
	cv = i(*B(p.Add(a, base.MemoryEA32(m, u(l7), 32, 33))))
	cw = cu | cv
	*B(p.Add(a, u(a1))) = b(cw)
	a2 = *I(p.Add(a, v(u(l7))+20))
	if a2 == 0 {
		goto M
	}
	a3 = *I(p.Add(a, v(u(l7))+16))
	cx = *I(p.Add(a, base.MemoryEA32(m, u(l1), 44, 48)))
	base.MemoryCopy(m, l0+a3, cx+a3, a2)
M:
	z = 1
	goto c
m:
	a0 = l2 + R
	X = aZ
	goto l
N:
	Fn58989(m, 1428277, 512284, 2818)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn58989(m, 336278, 512284, 2754)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cg = *I(p.Add(a, base.MemoryEA32(m, u(d), 44, 48)))
	aR = cg & 67108864
	if aR == 0 {
		q = f
		goto O
	}
	ch = *I(p.Add(a, base.MemoryEA32(m, u(d), 60, 64)))
	aS = ch + f*12
	ci = *I(p.Add(a, base.MemoryEA32(m, u(aS), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA32(m, u(ci), 16, 20)))
	cj = i(*H(p.Add(a, base.MemoryEA32(m, u(aS), 8, 10))))
	if cj&4095 != 0 {
		goto P
	}
	aU = aT & 32767
Q:
	q = aU
O:
	if q != 0 {
		goto R
	}
	R = 0
S:
	aV = -1
	x = *I(p.Add(a, base.MemoryEA32(m, u(r+q<<2+4), 0, 4)))
	if aV < x {
		goto T
	}
	*I(p.Add(a, v(u(c))+20)) = -1
	aZ = aV
	goto m
g:
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA32(m, 0, 14870640, 14870644)))
	if ak != 0 {
		goto U
	}
	al = 64
V:
	l = Fn59055(m, aj, al, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if l == 0 {
		e = aj
		goto e
	}
	am = l + 16
	bi = 0
	*J(p.Add(a, base.MemoryEA32(m, u(am), 0, 8))) = bi
	*J(p.Add(a, base.MemoryEA32(m, u(l), 8, 16))) = bi
	C = l + 24
	bA = 0
	*I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4))) = bA
	*I(p.Add(a, u(am))) = l
	*I(p.Add(a, base.MemoryEA32(m, u(l), 20, 24))) = l
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	bC = bB + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), u(bC))
	e = l
	goto e
y:
	ah = ag
	goto z
U:
	al = ak
	goto V
B:
	*I(p.Add(a, v(u(c))+24)) = i(512) << (uint(ao) % 32) & 130048
	bF = 0
	bG = i(*H(p.Add(a, base.MemoryEA32(m, 0, 18514672, 18514674))))
	bH = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514674, 18514675))))
	ap = (bG | bH<<16) & 131071
	if ap != 0 {
		goto W
	}
	D = 147456
X:
	*H(p.Add(a, v(u(c))+28)) = h(D)
	bI = i(*B(p.Add(a, v(u(c))+30)))
	aq = 16
	bJ = i(u(bI<<(uint(aq)%32)&16515072|D) >> (uint(aq) % 32))
	*B(p.Add(a, v(u(c))+30)) = b(bJ)
	goto C
W:
	D = ap | 131072
	goto X
i:
	z = 0
	goto c
D:
	if l9 == 0 {
		goto b
	}
	bV = *I(p.Add(a, base.MemoryEA32(m, u(d), 44, 48)))
	au = bV & 67108864
	if au == 0 {
		n = f
		goto Y
	}
	bW = *I(p.Add(a, base.MemoryEA32(m, u(d), 60, 64)))
	av = bW + f*12
	bX = *I(p.Add(a, base.MemoryEA32(m, u(av), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA32(m, u(bX), 16, 20)))
	bY = i(*H(p.Add(a, base.MemoryEA32(m, u(av), 8, 10))))
	if bY&4095 != 0 {
		goto Z
	}
	ax = aw & 32767
aa:
	n = ax
Y:
	ay = 0
	if n == ay {
		G = ay
		goto ab
	}
	bZ = *I(p.Add(a, base.MemoryEA32(m, u(r+n<<2), 0, 4)))
	G = bZ & 268435455
ab:
	K = *I(p.Add(a, base.MemoryEA32(m, u(r+n<<2+4), 0, 4)))
	if 0 <= K {
		goto ac
	}
	aA = -1
ad:
	aD = aA
	aE = l2 + G
ae:
	L = *I(p.Add(a, base.MemoryEA32(m, u(l9), 0, 4)))
	if L == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA32(m, u(aE+aD+-16), 0, 4)))
	aF = 24
	aG = 65280
	aH = 8
	aI = L
af:
	N = *I(p.Add(a, base.MemoryEA32(m, u(aI), 4, 8)))
	if N == L {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA32(m, u(N), 8, 12)))
	b6 = *I(p.Add(a, base.MemoryEA32(m, u(O), 0, 4)))
	if b6 != f {
		aI = N
		goto af
	}
	w = *I(p.Add(a, base.MemoryEA32(m, u(O), 4, 8)))
	if w == 0 {
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA32(m, u(w), 4, 8)))
	if aJ == w {
		goto b
	}
	aK = w
	o = aJ
ag:
	b7 = *I(p.Add(a, base.MemoryEA32(m, u(o), 8, 12)))
	if t<<(uint(aF)%32)|t&aG<<(uint(aH)%32)|(i(u(t)>>(uint(aH)%32))&aG|i(u(t)>>(uint(aF)%32))) != b7 {
		P = aK
		goto ah
	}
	aL = *I(p.Add(a, base.MemoryEA32(m, u(o), 20, 24)))
	if aL == 0 {
		goto ai
	}
	b8 = *I(p.Add(a, v(u(o))+16))
	b9 = *I(p.Add(a, base.MemoryEA32(m, u(o), 24, 28)))
	base.MemoryCopy(m, E+b8, b9, aL)
ai:
	ca = *I(p.Add(a, v(u(O))+4))
	P = ca
ah:
	aM = *I(p.Add(a, v(u(o))+4))
	if aM != P {
		aK = P
		o = aM
		goto ag
	}
b:
	aN = *I(p.Add(a, v(u(c))+20))
	aO = aN + 5
	if 4 < u(aO) {
		goto aj
	}
	if i(1)<<(uint(aO)%32)&25 != 0 {
		goto N
	}
aj:
	cb = *I(p.Add(a, v(u(l7))+16))
	Fn58338(m, l0+cb, l7, l3, E, aN)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, base.MemoryEA32(m, u(l10), 0, 4)))
	if e == cd {
		goto d
	}
	aP = *I(p.Add(a, base.MemoryEA32(m, u(e), 20, 24)))
	Fn59059(m, e)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aP == 0 {
		goto d
	}
	Q = aP
ak:
	aQ = *I(p.Add(a, base.MemoryEA32(m, u(Q), 8, 12)))
	Fn59057(m, e, Q)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aQ != 0 {
		Q = aQ
		goto ak
	}
	goto d
Z:
	ax = i(u(aw) >> 16)
	goto aa
n:
	if au == 0 {
		aB = n
		goto al
	}
	b0 = *I(p.Add(a, base.MemoryEA32(m, u(d), 64, 68)))
	b1 = i(*H(p.Add(a, base.MemoryEA32(m, u(b0+n<<1), 0, 2))))
	aB = b1
al:
	b2 = *I(p.Add(a, base.MemoryEA32(m, u(d), 60, 64)))
	b3 = *I(p.Add(a, base.MemoryEA32(m, u(b2+aB*12), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA32(m, u(b3), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA32(m, u(aC), 4, 8)))
	b5 = *I(p.Add(a, base.MemoryEA32(m, u(aC), 8, 12)))
	aD = b5
	aE = b4
	goto ae
ac:
	if K&536870912 != 0 {
		goto n
	}
	az = K&268435455 - G
	if az == -2 {
		goto n
	}
	aA = az
	goto ad
P:
	aU = i(u(aT) >> 16)
	goto Q
R:
	ck = *I(p.Add(a, base.MemoryEA32(m, u(r+q<<2), 0, 4)))
	R = ck & 268435455
	goto S
T:
	if x&536870912 != 0 {
		goto o
	}
	if x&268435456 != 0 {
		goto am
	}
	S = x&268435455 - R
	*I(p.Add(a, v(u(c))+20)) = S
	switch S + 5 {
	case 0:
	default:
		aZ = S
		goto m
	case 3:
		goto o
	}
am:
	W = 0
	*I(p.Add(a, v(u(c))+20)) = W
	Y = W
	y = W
	goto j
o:
	if aR == 0 {
		aW = q
		goto an
	}
	cl = *I(p.Add(a, base.MemoryEA32(m, u(d), 64, 68)))
	cm = i(*H(p.Add(a, base.MemoryEA32(m, u(cl+q<<1), 0, 2))))
	aW = cm
an:
	cn = *I(p.Add(a, base.MemoryEA32(m, u(d), 60, 64)))
	co = *I(p.Add(a, base.MemoryEA32(m, u(cn+aW*12), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA32(m, u(co), 0, 4)))
	if T != 0 {
		goto ao
	}
	aX = 0
	aY = aX
	V = aX
ap:
	*I(p.Add(a, v(u(c))+20)) = V
	a0 = aY
	X = V
	goto l
ao:
	cp = *I(p.Add(a, base.MemoryEA32(m, u(T), 4, 8)))
	cq = *I(p.Add(a, base.MemoryEA32(m, u(T), 8, 12)))
	aY = cp
	V = cq
	goto ap
J:
	a8 = a7
	goto K
}
func Fn61224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cl, cm, cn, bI, eC, co, N, F, V, bJ, eD, cp, cq, k, eE, l i
	var G, cr, cs, ct, cu, W, h, cv, X, Y, Z, eF, aa, c, cw, f i
	var cx, eG, eH, eI, eJ, cy, cz, ab, cA, cB, ac, cC, eK, cD, eL, cE i
	var eM, eN, cF, cG, cH, cI, eO, eP, eQ, eR, cJ, eS, eT, cK, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, cL, cM, eU i
	var cN, cO, eV, eW, cP, cQ, bK, bL, as, eX, at, e, cR, g, cS, eY i
	var eZ, e0, e1, cT, cU, au, cV, cW, av, cX, e2, cY, e3, cZ, e4, e5 i
	var c0, c1, c2, c3, e6, e7, e8, e9, c4, fa, fb, c5, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, c6, c7, fc, c8, c9 i
	var bM, fd, fe, bN, ff, bO, n, fg, O, fh, da, aL, db, dc, dd, de i
	var bP, bQ, P, aM, fi, df, Q, dg, fj, dh, aN, aO, di, dj, dk, bR i
	var bS, bT, dl, bU, bV, bW, bX, aP, fk, fl, bY, fm, bZ, dm, b0, b1 i
	var dn, b2, do, dp, aQ, fn, dq, dr, R, b3, b4, fo, ds, aR, aS, dt i
	var du, dv, dw, dx, aT, aU, dy, dz, dA, dB, K, L, dC, dD, dE, T i
	var aV, dF, dG, dH, dI, aW, fp, dJ, dK, U, aX, dL, dM, dN, dO, dP i
	var dQ, fq, dR, b5, dS, b6, b7, aY, aZ, a0, fr, fs, ft, dT, fu, fv i
	var dU, b8, dV, dW, b9, ca, dX, dY, dZ, d0, d1, cb, d2, fw, d3, fx i
	var fy, fz, fA, cc i
	var o, q, a1, a2, a3, a4, a5, a6, a7, r, s, a8, a9, ba, bb, bc j
	var bd, be, t, w, bf, bg, bh, bi, bj, bk, bl, x, y, bm, bn, bo j
	var bp, bq, br, bs, z, A, bt, bu, bv, bw, bx, by, bz, C, E, bA j
	var bB, bC, bD, bE, bF, bG, cd j
	var d4, fB, fC, d5, ce, fD, cf, d6, d7, d8, d9, ea, eb, ec, cg, ed d
	var fE, ee, ch, ef, bH, eg, eh, ei, ej, ek, el, em, ci, en, eo, ep d
	var eq, er, es, et, cj, eu, ev, ew, ex, ck, fF, ey, fG, ez, fH, eA d
	var fI, eB d
	_, _ = fg, fk
	cl = m.G0
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if -1 < cm {
		goto j
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 300, 4)))
	if bI != 0 {
		co = bI
		N = 0
		F = bI
		goto k
	}
j:
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 296, 4)))
	co = eC
	N = 1
	F = 0
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	bJ = 1
	eD = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	cp = i(u(eD) >> (uint(bJ) % 32))
	cq = 4
	k = cp << (uint(cq) % 32)
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	l = co + l4
	G = base.I32_div_u_s(cm&255<<8&32512|eE+-2, l)
	cr = G + 5
	cs = 24
	ct = G * cs
	cu = ct + cs
	W = cl - (k*cr+cu+15)&-16
	h = W + cr*cp<<(uint(cq)%32)
	cv = l2 + F + 2
	m.G0 = W
	if bJ <= G {
		goto l
	}
	bL = h
	as = W
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 16, 4))) = as
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if 1 <= l4 {
		goto n
	}
o:
	*I(p.Add(a, v(u(bL))+12)) = l3
	bM = l + 2
	fd = i(*B(p.Add(a, v(u(l2))+1)))
	fe = i(*B(p.Add(a, u(l2))))
	bN = bM + fd + fe<<8&32512
	ff = i(*H(p.Add(a, v(u(l1))+10)))
	bO = base.I32_div_u_s(ff, i(3))
	if bN < bO<<1 {
		cc = bJ
		goto d
	}
	n = h + (G+1)*24
	fg = base.B2i32(u(n) <= u(h))
	if u(n) <= u(h) {
		goto p
	}
	O = h
q:
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	da = k
	aL = fh
	d4 = d(1)
r:
	fB = *D(p.Add(a, base.MemoryEA(m, v(u(aL+8)), 0, 8)))
	fC = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	d5 = base.F64_mul(d4, base.F64_sub(fB, fC))
	db = da + -16
	if db != 0 {
		da = db
		aL = aL + 16
		d4 = d5
		goto r
	}
	*I(p.Add(a, v(u(O))+8)) = 0
	*D(p.Add(a, u(O))) = d5
	dc = O + 24
	if u(dc) < u(n) {
		O = dc
		goto q
	}
p:
	dd = h + 24
	de = n + -24
	if u(h) < u(de) {
		goto s
	}
	bW = dd
	bX = h
t:
	aP = as + k
	*I(p.Add(a, base.MemoryEA(m, v(u(bX)), 8, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bW)), 8, 4))) = 2
	fk = base.B2i32(k == 0)
	if k == 0 {
		goto u
	}
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 16, 4)))
	base.MemoryCopy(m, aP, fl, k)
u:
	bY = aP + k
	if k == 0 {
		goto v
	}
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 16, 4)))
	base.MemoryCopy(m, bY, fm, k)
v:
	if G < 2 {
		goto c
	}
	bZ = h + cu
	dm = 0
	b0 = G
	b1 = bM
	dn = dm
	b2 = bM
	do = dm
w:
	dp = b1 + l
	if bO <= bN-dp {
		goto x
	}
	aQ = h
y:
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	if fn != 0 {
		goto z
	}
	*I(p.Add(a, v(u(aQ))+8)) = 1
z:
	dq = aQ + 24
	if u(dq) < u(bZ) {
		aQ = dq
		goto y
	}
c:
	fq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))) = b(fq)
	dR = 0
	if u(n) <= u(h) {
		dZ = dR
		d0 = dR
		goto A
	}
	b5 = 0
	dS = b5 - F
	b6 = b5
	b7 = b5
	aY = V + F + 2
	aZ = h
	a0 = cv
B:
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	if fr != 1 {
		goto C
	}
	if N == 0 {
		dT = F
		goto D
	}
	fs = *I(p.Add(a, u(l0)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 296, 4)))
	dT = ft
D:
	b8 = b6 + 1
	dV = aY
	dW = a0 + l4 + dT
	b9 = b7
	ca = a0
E:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 12, 4)))
	if ca == dX {
		goto e
	}
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, ca+dS, dX+dS, l)
e:
	dY = aZ + 24
	if u(dY) < u(n) {
		b6 = b8
		b7 = b9
		aY = dV
		aZ = dY
		a0 = dW
		goto B
	}
	dZ = b8
	d0 = b9
A:
	d1 = dZ*l + 2
	*B(p.Add(a, v(u(l2))+1)) = b(d1)
	if N != 0 {
		goto F
	}
	cb = 32768
G:
	d2 = 8
	fw = i(u(d1+cb) >> (uint(d2) % 32))
	*B(p.Add(a, u(l2))) = b(fw)
	d3 = d0*l + 2
	fx = i(u(d3+cb) >> (uint(d2) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(fx)
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1, 1))) = b(d3)
	cd = Fn61136(m, l0, l1, 3)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = cd
	if cd != -1 {
		goto H
	}
	cc = -1
d:
	m.G0 = cl
	return cc
l:
	X = cv
	Y = h
	Z = W
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4))) = Z
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if 1 <= l4 {
		goto J
	}
K:
	if N == 0 {
		cP = F
		goto L
	}
	eV = *I(p.Add(a, u(l0)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 296, 4)))
	cP = eW
L:
	cQ = Z + k
	bK = Y + 24
	if u(bK) < u(h+ct) {
		X = X + l4 + cP
		Y = bK
		Z = cQ
		goto I
	}
	bL = bK
	as = cQ
	goto m
J:
	aa = eF + 16
	c = X
	cw = l4
	f = Z
M:
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+4)), 0, 1))))
	switch cx {
	case 0:
		cL = f
		cM = cx
		goto g
	default:
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	case 8:
		goto S
	case 9:
		goto T
	case 10:
		goto U
	case 11:
		goto V
	case 12:
		goto W
	case 13:
		goto X
	case 14:
		goto Y
	}
Z:
	goto K
g:
	eU = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	cN = eU << 1
	cO = cM - cN
	if 0 < cO {
		aa = aa + 56
		c = c + cN
		cw = cO
		f = cL
		goto M
	}
	goto Z
a:
	cL = f + 16
	cM = cw
	goto g
R:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	w = *J(p.Add(a, u(c)))
	bf = 56
	bg = 65280
	bh = 40
	bi = 16711680
	bj = 24
	bk = 4278190080
	bl = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = w<<(uint(bf)%64) | w&bg<<(uint(bh)%64) | (w&bi<<(uint(bj)%64) | w&bk<<(uint(bl)%64)) | (j(v(w)>>(uint(bl)%64))&bk | j(v(w)>>(uint(bj)%64))&bi | (j(v(w)>>(uint(bh)%64))&bg | j(v(w)>>(uint(bf)%64))))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = t<<(uint(bf)%64) | t&bg<<(uint(bh)%64) | (t&bi<<(uint(bj)%64) | t&bk<<(uint(bl)%64)) | (j(v(t)>>(uint(bl)%64))&bk | j(v(t)>>(uint(bj)%64))&bi | (j(v(t)>>(uint(bh)%64))&bg | j(v(t)>>(uint(bf)%64))))
	goto a
Q:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ap = 24
	aq = 65280
	ar = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_promote_f32(base.F32_reinterpret_i32(ao<<(uint(ap)%32) | ao&aq<<(uint(ar)%32) | (i(u(ao)>>(uint(ar)%32))&aq | i(u(ao)>>(uint(ap)%32)))))
	*D(p.Add(a, u(f))) = base.F64_promote_f32(base.F32_reinterpret_i32(an<<(uint(ap)%32) | an&aq<<(uint(ar)%32) | (i(u(an)>>(uint(ar)%32))&aq | i(u(an)>>(uint(ap)%32)))))
	goto a
V:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	a8 = 56
	a9 = 65280
	ba = 40
	bb = 16711680
	bc = 24
	bd = 4278190080
	be = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i64_u(s<<(uint(a8)%64) | s&a9<<(uint(ba)%64) | (s&bb<<(uint(bc)%64) | s&bd<<(uint(be)%64)) | (j(v(s)>>(uint(be)%64))&bd | j(v(s)>>(uint(bc)%64))&bb | (j(v(s)>>(uint(ba)%64))&a9 | j(v(s)>>(uint(a8)%64)))))
	*D(p.Add(a, u(f))) = base.F64_convert_i64_u(r<<(uint(a8)%64) | r&a9<<(uint(ba)%64) | (r&bb<<(uint(bc)%64) | r&bd<<(uint(be)%64)) | (j(v(r)>>(uint(be)%64))&bd | j(v(r)>>(uint(bc)%64))&bb | (j(v(r)>>(uint(ba)%64))&a9 | j(v(r)>>(uint(a8)%64)))))
	goto a
U:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	a1 = 56
	a2 = 65280
	a3 = 40
	a4 = 16711680
	a5 = 24
	a6 = 4278190080
	a7 = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i64_s(q<<(uint(a1)%64) | q&a2<<(uint(a3)%64) | (q&a4<<(uint(a5)%64) | q&a6<<(uint(a7)%64)) | (j(v(q)>>(uint(a7)%64))&a6 | j(v(q)>>(uint(a5)%64))&a4 | (j(v(q)>>(uint(a3)%64))&a2 | j(v(q)>>(uint(a1)%64)))))
	*D(p.Add(a, u(f))) = base.F64_convert_i64_s(o<<(uint(a1)%64) | o&a2<<(uint(a3)%64) | (o&a4<<(uint(a5)%64) | o&a6<<(uint(a7)%64)) | (j(v(o)>>(uint(a7)%64))&a6 | j(v(o)>>(uint(a5)%64))&a4 | (j(v(o)>>(uint(a3)%64))&a2 | j(v(o)>>(uint(a1)%64)))))
	goto a
T:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ak = 24
	al = 65280
	am = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_u(aj<<(uint(ak)%32) | aj&al<<(uint(am)%32) | (i(u(aj)>>(uint(am)%32))&al | i(u(aj)>>(uint(ak)%32))))
	*D(p.Add(a, u(f))) = base.F64_convert_i32_u(ai<<(uint(ak)%32) | ai&al<<(uint(am)%32) | (i(u(ai)>>(uint(am)%32))&al | i(u(ai)>>(uint(ak)%32))))
	goto a
P:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	af = 24
	ag = 65280
	ah = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_s(ae<<(uint(af)%32) | ae&ag<<(uint(ah)%32) | (i(u(ae)>>(uint(ah)%32))&ag | i(u(ae)>>(uint(af)%32))))
	*D(p.Add(a, u(f))) = base.F64_convert_i32_s(ad<<(uint(af)%32) | ad&ag<<(uint(ah)%32) | (i(u(ad)>>(uint(ah)%32))&ag | i(u(ad)>>(uint(af)%32))))
	goto a
X:
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	eP = i(*B(p.Add(a, v(u(c))+1)))
	eQ = i(*B(p.Add(a, u(c))))
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	cJ = 8
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	eT = i(*B(p.Add(a, v(u(c))+3)))
	cK = 16
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_u(eR<<(uint(cJ)%32) | eS | eT<<(uint(cK)%32))
	*D(p.Add(a, u(f))) = base.F64_convert_i32_u(eO | eP<<(uint(cJ)%32) | eQ<<(uint(cK)%32))
	goto a
W:
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	cD = i(*S(p.Add(a, u(c))))
	eL = i(*B(p.Add(a, v(u(c))+1)))
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	eN = i(*B(p.Add(a, v(u(c))+4)))
	cF = cE&255<<16 | eM | eN<<8
	if cE < 0 {
		goto aa
	}
	cG = cF
ab:
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_s(cG)
	cH = eK | cD&255<<16 | eL<<8
	if cD < 0 {
		goto ac
	}
	cI = cH
ad:
	*D(p.Add(a, u(f))) = base.F64_convert_i32_s(cI)
	goto a
S:
	cA = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	ac = 8
	cC = 65535
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_u((cB<<(uint(ac)%32) | i(u(cB)>>(uint(ac)%32))) & cC)
	*D(p.Add(a, u(f))) = base.F64_convert_i32_u((cA<<(uint(ac)%32) | i(u(cA)>>(uint(ac)%32))) & cC)
	goto a
O:
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	cz = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	ab = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_s(base.I32_extend16_s(cz<<(uint(ab)%32) | i(u(cz)>>(uint(ab)%32))))
	*D(p.Add(a, u(f))) = base.F64_convert_i32_s(base.I32_extend16_s(cy<<(uint(ab)%32) | i(u(cy)>>(uint(ab)%32))))
	goto a
N:
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_u(eJ)
	*D(p.Add(a, u(f))) = base.F64_convert_i32_u(eI)
	goto a
Y:
	eG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	eH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_convert_i32_s(eH)
	*D(p.Add(a, u(f))) = base.F64_convert_i32_s(eG)
	goto a
aa:
	cG = cF | -16777216
	goto ab
ac:
	cI = cH | -16777216
	goto ad
n:
	at = eX + 16
	e = l3
	cR = l4
	g = as
ae:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(at+4)), 0, 1))))
	switch cS {
	case 0:
		c6 = g
		c7 = cS
		goto h
	default:
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	case 5:
		goto ai
	case 6:
		goto aj
	case 8:
		goto ak
	case 9:
		goto al
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 13:
		goto ap
	case 14:
		goto aq
	}
ar:
	goto o
h:
	fc = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 2))))
	c8 = fc << 1
	c9 = c7 - c8
	if 0 < c9 {
		at = at + 56
		e = e + c8
		cR = c9
		g = c6
		goto ae
	}
	goto ar
b:
	c6 = g + 16
	c7 = cR
	goto h
aj:
	C = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	E = *J(p.Add(a, u(e)))
	bA = 56
	bB = 65280
	bC = 40
	bD = 16711680
	bE = 24
	bF = 4278190080
	bG = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = E<<(uint(bA)%64) | E&bB<<(uint(bC)%64) | (E&bD<<(uint(bE)%64) | E&bF<<(uint(bG)%64)) | (j(v(E)>>(uint(bG)%64))&bF | j(v(E)>>(uint(bE)%64))&bD | (j(v(E)>>(uint(bC)%64))&bB | j(v(E)>>(uint(bA)%64))))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = C<<(uint(bA)%64) | C&bB<<(uint(bC)%64) | (C&bD<<(uint(bE)%64) | C&bF<<(uint(bG)%64)) | (j(v(C)>>(uint(bG)%64))&bF | j(v(C)>>(uint(bE)%64))&bD | (j(v(C)>>(uint(bC)%64))&bB | j(v(C)>>(uint(bA)%64))))
	goto b
ai:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aI = 24
	aJ = 65280
	aK = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_promote_f32(base.F32_reinterpret_i32(aH<<(uint(aI)%32) | aH&aJ<<(uint(aK)%32) | (i(u(aH)>>(uint(aK)%32))&aJ | i(u(aH)>>(uint(aI)%32)))))
	*D(p.Add(a, u(g))) = base.F64_promote_f32(base.F32_reinterpret_i32(aG<<(uint(aI)%32) | aG&aJ<<(uint(aK)%32) | (i(u(aG)>>(uint(aK)%32))&aJ | i(u(aG)>>(uint(aI)%32)))))
	goto b
an:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	bt = 56
	bu = 65280
	bv = 40
	bw = 16711680
	bx = 24
	by = 4278190080
	bz = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i64_u(A<<(uint(bt)%64) | A&bu<<(uint(bv)%64) | (A&bw<<(uint(bx)%64) | A&by<<(uint(bz)%64)) | (j(v(A)>>(uint(bz)%64))&by | j(v(A)>>(uint(bx)%64))&bw | (j(v(A)>>(uint(bv)%64))&bu | j(v(A)>>(uint(bt)%64)))))
	*D(p.Add(a, u(g))) = base.F64_convert_i64_u(z<<(uint(bt)%64) | z&bu<<(uint(bv)%64) | (z&bw<<(uint(bx)%64) | z&by<<(uint(bz)%64)) | (j(v(z)>>(uint(bz)%64))&by | j(v(z)>>(uint(bx)%64))&bw | (j(v(z)>>(uint(bv)%64))&bu | j(v(z)>>(uint(bt)%64)))))
	goto b
am:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	bm = 56
	bn = 65280
	bo = 40
	bp = 16711680
	bq = 24
	br = 4278190080
	bs = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i64_s(y<<(uint(bm)%64) | y&bn<<(uint(bo)%64) | (y&bp<<(uint(bq)%64) | y&br<<(uint(bs)%64)) | (j(v(y)>>(uint(bs)%64))&br | j(v(y)>>(uint(bq)%64))&bp | (j(v(y)>>(uint(bo)%64))&bn | j(v(y)>>(uint(bm)%64)))))
	*D(p.Add(a, u(g))) = base.F64_convert_i64_s(x<<(uint(bm)%64) | x&bn<<(uint(bo)%64) | (x&bp<<(uint(bq)%64) | x&br<<(uint(bs)%64)) | (j(v(x)>>(uint(bs)%64))&br | j(v(x)>>(uint(bq)%64))&bp | (j(v(x)>>(uint(bo)%64))&bn | j(v(x)>>(uint(bm)%64)))))
	goto b
al:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aD = 24
	aE = 65280
	aF = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_u(aC<<(uint(aD)%32) | aC&aE<<(uint(aF)%32) | (i(u(aC)>>(uint(aF)%32))&aE | i(u(aC)>>(uint(aD)%32))))
	*D(p.Add(a, u(g))) = base.F64_convert_i32_u(aB<<(uint(aD)%32) | aB&aE<<(uint(aF)%32) | (i(u(aB)>>(uint(aF)%32))&aE | i(u(aB)>>(uint(aD)%32))))
	goto b
ah:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ay = 24
	az = 65280
	aA = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_s(ax<<(uint(ay)%32) | ax&az<<(uint(aA)%32) | (i(u(ax)>>(uint(aA)%32))&az | i(u(ax)>>(uint(ay)%32))))
	*D(p.Add(a, u(g))) = base.F64_convert_i32_s(aw<<(uint(ay)%32) | aw&az<<(uint(aA)%32) | (i(u(aw)>>(uint(aA)%32))&az | i(u(aw)>>(uint(ay)%32))))
	goto b
ap:
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	e7 = i(*B(p.Add(a, v(u(e))+1)))
	e8 = i(*B(p.Add(a, u(e))))
	e9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	c4 = 8
	fa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	fb = i(*B(p.Add(a, v(u(e))+3)))
	c5 = 16
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_u(e9<<(uint(c4)%32) | fa | fb<<(uint(c5)%32))
	*D(p.Add(a, u(g))) = base.F64_convert_i32_u(e6 | e7<<(uint(c4)%32) | e8<<(uint(c5)%32))
	goto b
ao:
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cY = i(*S(p.Add(a, u(e))))
	e3 = i(*B(p.Add(a, v(u(e))+1)))
	cZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	e4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	e5 = i(*B(p.Add(a, v(u(e))+4)))
	c0 = cZ&255<<16 | e4 | e5<<8
	if cZ < 0 {
		goto as
	}
	c1 = c0
at:
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_s(c1)
	c2 = e2 | cY&255<<16 | e3<<8
	if cY < 0 {
		goto au
	}
	c3 = c2
av:
	*D(p.Add(a, u(g))) = base.F64_convert_i32_s(c3)
	goto b
ak:
	cV = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	cW = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	av = 8
	cX = 65535
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_u((cW<<(uint(av)%32) | i(u(cW)>>(uint(av)%32))) & cX)
	*D(p.Add(a, u(g))) = base.F64_convert_i32_u((cV<<(uint(av)%32) | i(u(cV)>>(uint(av)%32))) & cX)
	goto b
ag:
	cT = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	cU = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 2))))
	au = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_s(base.I32_extend16_s(cU<<(uint(au)%32) | i(u(cU)>>(uint(au)%32))))
	*D(p.Add(a, u(g))) = base.F64_convert_i32_s(base.I32_extend16_s(cT<<(uint(au)%32) | i(u(cT)>>(uint(au)%32))))
	goto b
af:
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_u(e1)
	*D(p.Add(a, u(g))) = base.F64_convert_i32_u(e0)
	goto b
aq:
	eY = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	eZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_s(eZ)
	*D(p.Add(a, u(g))) = base.F64_convert_i32_s(eY)
	goto b
as:
	c1 = c0 | -16777216
	goto at
au:
	c3 = c2 | -16777216
	goto av
s:
	bP = dd
	bQ = h
	ce = d(-1.7976931348623157e+308)
	P = h
aw:
	aM = P + 24
	if u(n) <= u(aM) {
		bU = bP
		bV = bQ
		ef = ce
		goto ax
	}
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	fD = *D(p.Add(a, u(P)))
	df = bP
	Q = aM
	dg = bQ
	cf = ce
ay:
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	dh = k
	aN = fi
	aO = fj
	d6 = d(1)
az:
	di = 8
	d7 = *D(p.Add(a, base.MemoryEA(m, v(u(aO+di)), 0, 8)))
	d8 = *D(p.Add(a, base.MemoryEA(m, v(u(aN+di)), 0, 8)))
	if base.F64_lt(d8, d7) != 0 {
		goto aA
	}
	d9 = d8
aB:
	ea = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	eb = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	if base.F64_gt(eb, ea) != 0 {
		goto aC
	}
	ec = eb
aD:
	cg = base.F64_mul(d6, base.F64_sub(d9, ec))
	dj = 16
	dk = dh + -16
	if dk != 0 {
		dh = dk
		aN = aN + dj
		aO = aO + dj
		d6 = cg
		goto az
	}
	if base.I64_reinterpret_f64(cg)&9223372036854775807 < 9218868437227405312 {
		goto aE
	}
	ed = d(1.7976931348623157e+308)
aF:
	fE = *D(p.Add(a, u(Q)))
	ee = base.F64_sub(base.F64_sub(ed, fD), fE)
	bR = base.F64_gt(ee, cf)
	if bR != 0 {
		goto aG
	}
	ch = cf
aH:
	if bR != 0 {
		goto aI
	}
	bS = df
aJ:
	if bR != 0 {
		goto aK
	}
	bT = dg
aL:
	dl = Q + 24
	if u(dl) < u(n) {
		df = bS
		Q = dl
		dg = bT
		cf = ch
		goto ay
	}
	bU = bS
	bV = bT
	ef = ch
ax:
	if u(aM) < u(de) {
		bP = bU
		bQ = bV
		ce = ef
		P = aM
		goto aw
	}
	bW = bU
	bX = bV
	goto t
aA:
	d9 = d7
	goto aB
aC:
	ec = ea
	goto aD
aE:
	ed = cg
	goto aF
aG:
	ch = ee
	goto aH
aI:
	bS = Q
	goto aJ
aK:
	bT = P
	goto aL
x:
	dr = b2 + l
	if bN-dr < bO {
		goto aM
	}
	R = h
	b3 = dn
	b4 = do
	bH = d(-1.7976931348623157e+308)
aN:
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if fo != 0 {
		K = b3
		L = b4
		ck = bH
		goto i
	}
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	aR = aP
	aS = ds
	dt = k
	eg = d(1)
aO:
	du = 8
	eh = *D(p.Add(a, base.MemoryEA(m, v(u(aS+du)), 0, 8)))
	ei = *D(p.Add(a, base.MemoryEA(m, v(u(aR+du)), 0, 8)))
	if base.F64_lt(ei, eh) != 0 {
		goto aP
	}
	ej = ei
aQ:
	ek = *D(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	el = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	if base.F64_gt(el, ek) != 0 {
		goto aR
	}
	em = el
aS:
	ci = base.F64_mul(eg, base.F64_sub(ej, em))
	dv = 16
	dw = dt + -16
	if dw != 0 {
		aR = aR + dv
		aS = aS + dv
		dt = dw
		eg = ci
		goto aO
	}
	dx = k
	aT = bY
	aU = ds
	en = d(1)
aT:
	dy = 8
	eo = *D(p.Add(a, base.MemoryEA(m, v(u(aU+dy)), 0, 8)))
	ep = *D(p.Add(a, base.MemoryEA(m, v(u(aT+dy)), 0, 8)))
	if base.F64_lt(ep, eo) != 0 {
		goto aU
	}
	eq = ep
aV:
	er = *D(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	es = *D(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	if base.F64_gt(es, er) != 0 {
		goto aW
	}
	et = es
aX:
	cj = base.F64_mul(en, base.F64_sub(eq, et))
	dz = 16
	dA = dx + -16
	if dA != 0 {
		dx = dA
		aT = aT + dz
		aU = aU + dz
		en = cj
		goto aT
	}
	if base.I64_reinterpret_f64(ci)&9223372036854775807 < 9218868437227405312 {
		goto aY
	}
	eu = d(1.7976931348623157e+308)
aZ:
	if base.I64_reinterpret_f64(cj)&9223372036854775807 < 9218868437227405312 {
		goto a0
	}
	ev = d(1.7976931348623157e+308)
a1:
	ew = base.F64_sub(eu, ev)
	ex = base.F64_abs(ew)
	if base.F64_gt(ex, bH) == 0 {
		K = b3
		L = b4
		ck = bH
		goto i
	}
	if base.F64_gt(ew, d(0)) != 0 {
		goto a2
	}
	dB = 1
a3:
	K = dB
	L = R
	ck = ex
i:
	dC = R + 24
	if u(dC) < u(bZ) {
		R = dC
		b3 = K
		b4 = L
		bH = ck
		goto aN
	}
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	if K == 1 {
		goto a4
	}
	dE = k
	T = bY
	aV = dD
a5:
	fF = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	ey = *D(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	if base.F64_gt(fF, ey) == 0 {
		goto a6
	}
	*D(p.Add(a, u(T))) = ey
a6:
	dF = 8
	dG = T + dF
	fG = *D(p.Add(a, base.MemoryEA(m, v(u(dG)), 0, 8)))
	ez = *D(p.Add(a, base.MemoryEA(m, v(u(aV+dF)), 0, 8)))
	if base.F64_lt(fG, ez) == 0 {
		goto a7
	}
	*D(p.Add(a, u(dG))) = ez
a7:
	dH = 16
	dI = dE + -16
	if dI != 0 {
		dE = dI
		T = T + dH
		aV = aV + dH
		goto a5
	}
	dP = dp
	dQ = b2
a8:
	*I(p.Add(a, v(u(L))+8)) = K
	if 2 < b0 {
		b0 = b0 + -1
		b1 = dP
		dn = K
		b2 = dQ
		do = L
		goto w
	}
	goto c
a4:
	dK = k
	U = aP
	aX = dD
a9:
	fH = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	eA = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_gt(fH, eA) == 0 {
		goto ba
	}
	*D(p.Add(a, u(U))) = eA
ba:
	dL = 8
	dM = U + dL
	fI = *D(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 8)))
	eB = *D(p.Add(a, base.MemoryEA(m, v(u(aX+dL)), 0, 8)))
	if base.F64_lt(fI, eB) == 0 {
		goto bb
	}
	*D(p.Add(a, u(dM))) = eB
bb:
	dN = 16
	dO = dK + -16
	if dO != 0 {
		dK = dO
		U = U + dN
		aX = aX + dN
		goto a9
	}
	dP = b1
	dQ = dr
	goto a8
aM:
	aW = h
bc:
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 4)))
	if fp != 0 {
		goto bd
	}
	*I(p.Add(a, v(u(aW))+8)) = 2
bd:
	dJ = aW + 24
	if u(dJ) < u(bZ) {
		aW = dJ
		goto bc
	}
	goto c
aP:
	ej = eh
	goto aQ
aR:
	em = ek
	goto aS
aU:
	eq = eo
	goto aV
aW:
	et = er
	goto aX
aY:
	eu = ci
	goto aZ
a0:
	ev = cj
	goto a1
a2:
	dB = 2
	goto a3
C:
	if N == 0 {
		dU = F
		goto be
	}
	fu = *I(p.Add(a, u(l0)))
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(fu)), 296, 4)))
	dU = fv
be:
	b8 = b6
	dV = aY + l4 + dU
	dW = a0
	b9 = b7 + 1
	ca = aY
	goto E
F:
	cb = 0
	goto G
f:
	return 0
H:
	fz = Fn61134(m, l0, l1, cd, 3, V)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto f
	}
	cc = fz
	goto d
}
func Fn65865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, g, d, c, cE, aR, ao, aS, cF, h, cG, cH, aT, cI, aU, aV i
	var aW, cJ, aX, aY, aZ, a0, ap, U, V, cK, W, A, X, a1, a2, a3 i
	var a4, cL, cM, a5, aq, a6, a7, a8, ar, a9, ba, cN, cO, as, at, k i
	var bb, bc, bd, be, bf, bg, au, cP, cQ, Y, bh, cR, bi, Z, av, aw i
	var cS, cT, C, bj, bk, bl, cU, cV, bm, ax, bn, bo, bp, ay, bq, br i
	var bs, cW, cX, D, bt, bu, aa, bv, cY, bw, ab, ac, az, cZ, bx, by i
	var bz, bA, E, ad, bB, bC, bD, bE, ae, F, G, K, bF, bG, aA, bH i
	var bI, bJ, bK, bL, aB, l, aC, aD, c0, c1, bM, bN, af, bO, aE, bP i
	var bQ, bR, n, L, c2, c3, bS, o, aF, c4, c5, bT, q, ag, bU, r i
	var aG, aH, bV, c6, aI, c7, bW, bX, bY, N, aJ, bZ, b0, b1, b2, ah i
	var aK, ai, e, c8, b3, aL, aj, b4, aM, c9, O, b5, ak, b6, b7, b8 i
	var s, b9, ca, cb, cc, cd, P, t, da, db, ce, aN, w, dc, dd, cf i
	var f, al, cg, ch, ci, cj, ck, x, cl, cm, cn, co, cp, Q, y, de i
	var df, cq, aO, z, dg, dh, cr, aP, cs, am, an, ct, R, cu i
	var cv, cw, aQ, S, cx, cy, cz, cA, cB, T, cC j
	cD = m.G0
	g = cD - 256
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aR = i(1) << (uint(cE) % 32)
	ao = *I(p.Add(a, v(u(l0))+16))
	if u(aR) < u(c-ao) {
		goto o
	}
	aS = ao
p:
	cF = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+180))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aT = cH * -1640531535
	cI = *I(p.Add(a, v(u(h))+36))
	aU = i(u(aT) >> (uint(24-cI) % 32))
	aV = 2
	aW = i(u(aU)>>(uint(aV)%32)) & 1073741760
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 92, 4)))
	aX = *I(p.Add(a, v(u(l0))+12))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aZ = 6
	if u(aY) < u(aZ) {
		goto q
	}
	a0 = aZ
r:
	cv = *J(p.Add(a, v(u(l0))+80))
	ap = *I(p.Add(a, v(u(l0))+36))
	U = *I(p.Add(a, v(u(l0))+40))
	V = *I(p.Add(a, v(u(l0))+92))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if cK != 0 {
		goto s
	}
	W = l0 + 44
	A = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-A) {
		goto t
	}
	Z = A
	av = U
	aw = V
c:
	if u(c) <= u(Z) {
		goto u
	}
	cS = *I(p.Add(a, v(u(l0))+4))
	cT = *I(p.Add(a, v(u(l0))+36))
	C = Z
v:
	bj = 2
	bk = W + C&7<<(uint(bj)%32)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cS+8+C)), 0, 4)))
	cV = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(bk))) = i(u(cU*-1640531535^cV) >> (uint(24-cT) % 32))
	bm = i(u(bl)>>(uint(bj)%32)) & 1073741760
	ax = av + bm
	bn = 63
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if bo&bn == 1 {
		goto w
	}
	bp = 0
x:
	ay = bp + (bo+-1)&63
	*B(p.Add(a, u(ax))) = b(ay)
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+ay)), 0, 1))) = b(bl)
	bq = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aw+bm<<(uint(bq)%32)+ay<<(uint(bq)%32))), 0, 4))) = C
	br = C + 1
	if u(br) < u(c) {
		C = br
		goto v
	}
u:
	*I(p.Add(a, v(u(l0))+28)) = c
	bs = W + c&7<<2
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 4)))
	*I(p.Add(a, u(bs))) = i(u(cX*-1640531535^base.I32_wrap_i64(cv)) >> (uint(24-ap) % 32))
	D = cW
y:
	if cF != 0 {
		goto z
	}
	bt = aS
A:
	bu = cG + aW
	aa = d + aX
	bv = i(1) << (uint(a0) % 32)
	cY = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = cY + D
	bw = i(u(D)>>2) & 1073741760
	ab = U + bw
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	az = 68
	cw = 0
B:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(ab+az+-8)), 0, 4)))
	bx = cZ ^ D&255*16843009
	by = -2139062144
	aQ = cw<<4 | base.I64_extend_i32_u(i(u((bx|by+-16843009|bx)&by*2113665)>>28))
	bz = az + -4
	if 7 < u(bz) {
		az = bz
		cw = aQ
		goto B
	}
	bA = V + bw<<2
	if aQ != -1 {
		goto C
	}
	G = 0
	K = bv
b:
	bF = 63
	if ac&bF == 1 {
		goto D
	}
	bG = 0
E:
	aA = bG + (ac+-1)&63
	*B(p.Add(a, u(ab))) = b(aA)
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+aA)), 0, 1))) = b(D)
	bH = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bH + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bA+aA<<2)), 0, 4))) = bH
	if G != 0 {
		goto F
	}
	r = 3
d:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))))
	aH = *I(p.Add(a, u(h)))
	bV = *I(p.Add(a, v(u(h))+4))
	c6 = *I(p.Add(a, v(u(h))+12))
	aI = 68
	cy = 0
G:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(bu+aI+-8)), 0, 4)))
	bW = c7 ^ aU&255*16843009
	bX = -2139062144
	cz = cy<<4 | base.I64_extend_i32_u(i(u((bW|bX+-16843009|bW)&bX*2113665)>>28))
	bY = aI + -4
	if 7 < u(bY) {
		aI = bY
		cy = cz
		goto G
	}
	cA = cz ^ -1
	cB = cA<<(uint(base.I64_extend_i32_u((0-aG)&63))%64) | j(v(cA)>>(uint(base.I64_extend_i32_u(aG))%64))
	if cB == 0 {
		R = r
		goto a
	}
	if K == 0 {
		R = r
		goto a
	}
	N = 0
	T = cB
	aJ = K
H:
	bZ = base.I32_wrap_i64(T)
	if bZ != 0 {
		goto I
	}
	b0 = base.I32_ctz(base.I32_wrap_i64(j(v(T)>>32))) ^ 32
J:
	b1 = (b0 + aG&63) & 63
	if b1 == 0 {
		ah = N
		aK = aJ
		goto K
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+aW<<(uint(aV)%32)+b1<<2)), 0, 4)))
	if u(b2) < u(c6) {
		ai = N
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+N<<2)), 0, 4))) = b2
	ah = N + 1
	aK = aJ + -1
K:
	cC = (T + -1) & T
	if cC == 0 {
		ai = ah
		goto e
	}
	if aK != 0 {
		N = ah
		T = cC
		aJ = aK
		goto H
	}
	ai = ah
e:
	if ai == 0 {
		R = r
		goto a
	}
	e = l1 + 4
	c8 = *I(p.Add(a, u(l1)))
	b3 = ai
	aL = g
	aj = r
L:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aM = bV + b4
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if c9 != c8 {
		an = aj
		goto f
	}
	O = aM + 4
	b5 = e + (aH - O)
	if u(b5) < u(l2) {
		goto M
	}
	ak = l2
N:
	b6 = ak + -3
	if u(b6) <= u(e) {
		P = O
		t = e
		goto g
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if b7 != b8 {
		goto O
	}
	cu = 8
	s = 0
P:
	b9 = l1 + cu + s
	if u(b6) <= u(b9) {
		goto Q
	}
	ca = s + 4
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aM+cu+s)), 0, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	if cb == cc {
		s = ca
		goto P
	}
	f = i(u(base.I32_ctz(cc^cb))>>3) + ca
h:
	if O+f != aH {
		cs = f
		goto R
	}
	al = e + f
	cg = l2 + -3
	if u(al) < u(cg) {
		goto S
	}
	Q = aa
	y = al
T:
	if u(l2+-1) <= u(y) {
		aO = Q
		z = y
		goto i
	}
	de = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 2))))
	df = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if de != df {
		aO = Q
		z = y
		goto i
	}
	cq = 2
	aO = Q + cq
	z = y + cq
i:
	if u(l2) <= u(z) {
		cr = z
		goto U
	}
	dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cr = z + base.B2i32(dg == dh)
U:
	aP = cr - al
j:
	cs = aP + f
R:
	am = cs + 4
	if u(am) <= u(aj) {
		an = aj
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + aH + 3 - (aX + bV + b4)
	if l1+am == l2 {
		R = am
		goto a
	}
	an = am
f:
	ct = b3 + -1
	if ct != 0 {
		b3 = ct
		aL = aL + 4
		aj = an
		goto L
	}
	R = an
a:
	m.G0 = g + 256
	return R
o:
	aS = c - aR
	goto p
q:
	a0 = aY
	goto r
s:
	*I(p.Add(a, v(u(l0))+28)) = c
	D = i(u(aT^base.I32_wrap_i64(cv)) >> (uint(24-ap) % 32))
	goto y
t:
	if 4294967199 < u(A) {
		as = U
		at = V
		goto V
	}
	X = 0
W:
	a1 = A + X
	a2 = 2
	a3 = W + a1&7<<(uint(a2)%32)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(d+8+A+X)), 0, 4)))
	cM = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(a3))) = i(u(cL*-1640531535^cM) >> (uint(24-ap) % 32))
	a5 = i(u(a4)>>(uint(a2)%32)) & 1073741760
	aq = U + a5
	a6 = 63
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	if a7&a6 == 1 {
		goto X
	}
	a8 = 0
Y:
	ar = a8 + (a7+-1)&63
	*B(p.Add(a, u(aq))) = b(ar)
	*B(p.Add(a, base.MemoryEA(m, v(u(aq+ar)), 0, 1))) = b(a4)
	a9 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(V+a5<<(uint(a9)%32)+ar<<(uint(a9)%32))), 0, 4))) = a1
	ba = X + 1
	if ba != 96 {
		X = ba
		goto W
	}
	cN = *I(p.Add(a, v(u(l0))+40))
	cO = *I(p.Add(a, v(u(l0))+92))
	as = cN
	at = cO
V:
	k = c + -32
	bb = 1
	bc = l1 + bb
	bd = d + k
	be = bc - bd + bb
	bf = 8
	if u(be) < u(bf) {
		goto Z
	}
	bg = bf
aa:
	if u(bc) < u(bd) {
		goto ab
	}
	au = bg
ac:
	if u(k+au) <= u(k) {
		Z = k
		av = as
		aw = at
		goto c
	}
	cP = *I(p.Add(a, v(u(l0))+36))
	cQ = *I(p.Add(a, v(u(l0))+80))
	Y = k
	bh = au
ad:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(d+Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W+Y&7<<2)), 0, 4))) = i(u(cR*-1640531535^cQ) >> (uint(24-cP) % 32))
	bi = bh + -1
	if bi != 0 {
		Y = Y + 1
		bh = bi
		goto ad
	}
	Z = k
	av = as
	aw = at
	goto c
X:
	a8 = a6
	goto Y
Z:
	bg = be
	goto aa
ab:
	au = 0
	goto ac
w:
	bp = bn
	goto x
z:
	bt = ao
	goto A
C:
	S = base.I64_rotr(aQ^-1, base.I64_extend_i32_u(ac))
	E = 0
	ad = bv
ae:
	bB = base.I32_wrap_i64(S)
	if bB != 0 {
		goto af
	}
	bC = base.I32_ctz(base.I32_wrap_i64(j(v(S)>>32))) ^ 32
ag:
	bD = (bC + ac) & 63
	if bD == 0 {
		ae = E
		F = ad
		goto ah
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bA+bD<<2)), 0, 4)))
	if u(bE) < u(bt) {
		G = E
		K = ad
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g+E<<2)), 0, 4))) = bE
	ae = E + 1
	F = ad + -1
ah:
	cx = (S + -1) & S
	if cx == 0 {
		G = ae
		K = F
		goto b
	}
	if F != 0 {
		S = cx
		E = ae
		ad = F
		goto ae
	}
	G = ae
	K = F
	goto b
af:
	bC = base.I32_ctz(bB)
	goto ag
D:
	bG = bF
	goto E
F:
	bI = -3
	bJ = 4
	bK = 3
	bL = l2 + bI
	aB = 0
	l = bK
ai:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(g+aB<<2)), 0, 4)))
	aD = d + aC
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aD+l+-3)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bI+l)), 0, 4)))
	if c0 != c1 {
		ag = l
		goto k
	}
	if u(l1) < u(bL) {
		goto aj
	}
	n = l1
	L = aD
ak:
	if u(l2+-1) <= u(n) {
		o = n
		aF = L
		goto l
	}
	c2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	c3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if c2 != c3 {
		o = n
		aF = L
		goto l
	}
	bS = 2
	o = n + bS
	aF = L + bS
l:
	if u(l2) <= u(o) {
		bT = o
		goto al
	}
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bT = o + base.B2i32(c4 == c5)
al:
	q = bT - l1
m:
	if u(q) <= u(l) {
		ag = l
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bK - aC
	if l1+q == l2 {
		r = q
		goto d
	}
	ag = q
k:
	bU = aB + 1
	if bU != G {
		aB = bU
		l = ag
		goto ai
	}
	r = ag
	goto d
aj:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	bN = *I(p.Add(a, u(l1)))
	if bM != bN {
		goto am
	}
	af = 0
an:
	bO = d + bJ + aC + af
	aE = l1 + bJ + af
	if u(bL) <= u(aE) {
		n = aE
		L = bO
		goto ak
	}
	bP = af + 4
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if bQ == bR {
		af = bP
		goto an
	}
	q = i(u(base.I32_ctz(bR^bQ))>>3) + bP
	goto m
am:
	q = i(u(base.I32_ctz(bN^bM)) >> 3)
	goto m
I:
	b0 = base.I32_ctz(bZ)
	goto J
O:
	f = i(u(base.I32_ctz(b8^b7)) >> 3)
	goto h
g:
	if u(ak+-1) <= u(t) {
		aN = P
		w = t
		goto n
	}
	da = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	db = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if da != db {
		aN = P
		w = t
		goto n
	}
	ce = 2
	aN = P + ce
	w = t + ce
n:
	if u(ak) <= u(w) {
		cf = w
		goto ao
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cf = w + base.B2i32(dc == dd)
ao:
	f = cf - e
	goto h
M:
	ak = b5
	goto N
Q:
	cd = 4
	P = O + s + cd
	t = e + s + cd
	goto g
ap:
	aP = i(u(base.I32_ctz(ci^ch)) >> 3)
	goto j
S:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if ch != ci {
		goto ap
	}
	cj = 4
	ck = e + f
	x = 0
aq:
	cl = ck + cj + x
	if u(cg) <= u(cl) {
		goto ar
	}
	cm = x + 4
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aa+cj+x)), 0, 4)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4)))
	if cn == co {
		x = cm
		goto aq
	}
	aP = i(u(base.I32_ctz(co^cn))>>3) + cm
	goto j
ar:
	cp = 4
	Q = aa + x + cp
	y = ck + x + cp
	goto T
}
func Fn65874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dg, ac, d, c, dh, bd, aE, be, di, ad, aF, dj, bf, K, dk, bg i
	var bh, aG, ae, af, dl, ag, L, ah, bi, bj, bk, dm, dn, bl, aH, bm i
	var bn, bo, aI, bp, bq, do, dp, aJ, aK, l, br, bs, bt, bu, bv, bw i
	var aL, dq, dr, ai, bx, ds, by, aj, aM, aN, dt, du, N, bz, bA, dv i
	var dw, bB, aO, bC, bD, bE, aP, bF, bG, bH, dx, dy, O, bI, bJ, e i
	var bK, dz, bL, ak, al, aQ, bM, dA, bN, bO, aR, bP, bQ, P, am, bR i
	var bS, bT, an, Q, R, ao, bU, bV, aS, bW, bX, bY, bZ, b0, aT, n i
	var aU, aV, dB, dC, b1, b2, ap, b3, aW, b4, b5, b6, o, S, dD, dE i
	var b7, q, aX, dF, dG, b8, r, aq, b9, ar, dH, ca, T, aY, cb, cc i
	var cd, ce, dI, as, f, aZ, a0, a1, U, cf, a2, a3, dJ, dK, V, cg i
	var at, ch, ci, cj, s, ck, cl, cm, cn, co, W, t, dL, dM, cp, a4 i
	var w, dN, dO, cq, h, au, cr, cs, ct, cu, cv, x, cw, cx, cy, cz i
	var cA, X, y, dP, dQ, cB, a5, z, dR, dS, cC, a6, cD, av, aw, cE i
	var cF, a7, cG, cH, ax, cI, cJ, g, dT, a8, cK, ay, cL, a9, dU, Y i
	var cM, az, cN, cO, cP, A, cQ, cR, cS, cT, cU, Z, C, dV, dW, cV i
	var ba, D, dX, dY, cW, k, aA, cX, cY, cZ, c0, c1, E, c2, c3, c4 i
	var c5, c6, aa, F, dZ, d0, c7, bb, G, d1, d2, c8, bc, c9, aB, aC i
	var da, db, aD, dc, dd i
	var de, ab, df j
	dg = m.G0
	ac = dg - 256
	m.G0 = ac
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	bd = i(1) << (uint(dh) % 32)
	aE = *I(p.Add(a, v(u(l0))+16))
	if u(bd) < u(c-aE) {
		goto u
	}
	be = aE
v:
	di = *I(p.Add(a, v(u(l0))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aF = 5
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bf = dj * -1640531535
	K = *I(p.Add(a, v(u(l0))+180))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	bg = *I(p.Add(a, v(u(l0))+12))
	if u(ad) < u(aF) {
		goto w
	}
	bh = aF
x:
	de = *J(p.Add(a, v(u(l0))+80))
	aG = *I(p.Add(a, v(u(l0))+36))
	ae = *I(p.Add(a, v(u(l0))+40))
	af = *I(p.Add(a, v(u(l0))+92))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if dl != 0 {
		goto y
	}
	ag = l0 + 44
	L = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-L) {
		goto z
	}
	aj = L
	aM = ae
	aN = af
c:
	if u(c) <= u(aj) {
		goto A
	}
	dt = *I(p.Add(a, v(u(l0))+4))
	du = *I(p.Add(a, v(u(l0))+36))
	N = aj
B:
	bz = ag + N&7<<2
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(dt+8+N)), 0, 4)))
	dw = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(bz))) = i(u(dv*-1640531535^dw) >> (uint(24-du) % 32))
	bB = i(u(bA)>>3) & 536870880
	aO = aM + bB
	bC = 31
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if bD&bC == 1 {
		goto C
	}
	bE = 0
D:
	aP = bE + (bD+-1)&31
	*B(p.Add(a, u(aO))) = b(aP)
	*B(p.Add(a, base.MemoryEA(m, v(u(aO+aP)), 0, 1))) = b(bA)
	bF = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+bB<<(uint(bF)%32)+aP<<(uint(bF)%32))), 0, 4))) = N
	bG = N + 1
	if u(bG) < u(c) {
		N = bG
		goto B
	}
A:
	*I(p.Add(a, v(u(l0))+28)) = c
	bH = ag + c&7<<2
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 4)))
	*I(p.Add(a, u(bH))) = i(u(dy*-1640531535^base.I32_wrap_i64(de)) >> (uint(24-aG) % 32))
	O = dx
E:
	if di != 0 {
		goto F
	}
	bI = be
G:
	if u(aF) < u(ad) {
		goto H
	}
	bJ = 0
I:
	e = d + bg
	bK = i(1) << (uint(bh) % 32)
	dz = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = dz + O
	bL = i(u(O)>>3) & 536870880
	ak = ae + bL
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	aQ = 36
	bM = 0
J:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(ak+aQ+-8)), 0, 4)))
	bN = dA ^ O&255*16843009
	bO = -2139062144
	aR = bM<<4 | i(u((bN|bO+-16843009|bN)&bO*2113665)>>28)
	bP = aQ + -4
	if 7 < u(bP) {
		aQ = bP
		bM = aR
		goto J
	}
	bQ = af + bL<<2
	if aR != -1 {
		goto K
	}
	R = 0
	ao = bK
a:
	bU = 31
	if al&bU == 1 {
		goto L
	}
	bV = 0
M:
	aS = bV + (al+-1)&31
	*B(p.Add(a, u(ak))) = b(aS)
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+aS)), 0, 1))) = b(O)
	bW = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bW + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ+aS<<2)), 0, 4))) = bW
	if R != 0 {
		goto N
	}
	ar = 3
d:
	dH = *I(p.Add(a, v(u(K))+92))
	ca = dH + i(u(bf)>>(uint(34-dk)%32))<<2<<2
	T = *I(p.Add(a, u(K)))
	aY = *I(p.Add(a, v(u(K))+4))
	cb = 0
O:
	cc = cb + 4
	if cc != 12 {
		cb = cc
		goto O
	}
	cd = T - (bg + aY)
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 12, 4)))
	dI = *I(p.Add(a, v(u(K))+100))
	as = ao + bJ
	if as != 0 {
		goto P
	}
	cF = 0
	a7 = ar
Q:
	cG = as - cF
	cH = ce & 255
	if u(cG) < u(cH) {
		goto R
	}
	ax = cH
S:
	if ax == 0 {
		db = a7
		goto e
	}
	cI = ax
T:
	cJ = cI + -1
	if cJ != 0 {
		cI = cJ
		goto T
	}
	g = l1 + 4
	dT = *I(p.Add(a, u(l1)))
	a8 = dI + i(u(ce)>>8)<<2
	cK = ax
	ay = a7
U:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	a9 = aY + cL
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	if dU != dT {
		aC = ay
		goto f
	}
	Y = a9 + 4
	cM = g + (T - Y)
	if u(cM) < u(l2) {
		goto V
	}
	az = l2
W:
	cN = az + -3
	if u(cN) <= u(g) {
		Z = Y
		C = g
		goto g
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cO != cP {
		goto X
	}
	dd = 8
	A = 0
Y:
	cQ = l1 + dd + A
	if u(cN) <= u(cQ) {
		goto Z
	}
	cR = A + 4
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(a9+dd+A)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	if cS == cT {
		A = cR
		goto Y
	}
	k = i(u(base.I32_ctz(cT^cS))>>3) + cR
h:
	if Y+k != T {
		c9 = k
		goto aa
	}
	aA = g + k
	cX = l2 + -3
	if u(aA) < u(cX) {
		goto ab
	}
	aa = e
	F = aA
ac:
	if u(l2+-1) <= u(F) {
		bb = aa
		G = F
		goto i
	}
	dZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	d0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if dZ != d0 {
		bb = aa
		G = F
		goto i
	}
	c7 = 2
	bb = aa + c7
	G = F + c7
i:
	if u(l2) <= u(G) {
		c8 = G
		goto ad
	}
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	c8 = G + base.B2i32(d1 == d2)
ad:
	bc = c8 - aA
j:
	c9 = bc + k
aa:
	aB = c9 + 4
	if u(aB) <= u(ay) {
		aC = ay
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cd + 3 - cL
	if l1+aB == l2 {
		aD = aB
		goto b
	}
	aC = aB
f:
	da = cK + -1
	if da != 0 {
		a8 = a8 + 4
		cK = da
		ay = aC
		goto U
	}
	aD = aC
b:
	m.G0 = ac + 256
	return aD
u:
	be = c - bd
	goto v
w:
	bh = ad
	goto x
y:
	*I(p.Add(a, v(u(l0))+28)) = c
	O = i(u(bf^base.I32_wrap_i64(de)) >> (uint(24-aG) % 32))
	goto E
z:
	if 4294967199 < u(L) {
		aJ = ae
		aK = af
		goto ae
	}
	ah = 0
af:
	bi = L + ah
	bj = ag + bi&7<<2
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(d+8+L+ah)), 0, 4)))
	dn = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(bj))) = i(u(dm*-1640531535^dn) >> (uint(24-aG) % 32))
	bl = i(u(bk)>>3) & 536870880
	aH = ae + bl
	bm = 31
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if bn&bm == 1 {
		goto ag
	}
	bo = 0
ah:
	aI = bo + (bn+-1)&31
	*B(p.Add(a, u(aH))) = b(aI)
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+aI)), 0, 1))) = b(bk)
	bp = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(af+bl<<(uint(bp)%32)+aI<<(uint(bp)%32))), 0, 4))) = bi
	bq = ah + 1
	if bq != 96 {
		ah = bq
		goto af
	}
	do = *I(p.Add(a, v(u(l0))+40))
	dp = *I(p.Add(a, v(u(l0))+92))
	aJ = do
	aK = dp
ae:
	l = c + -32
	br = 1
	bs = l1 + br
	bt = d + l
	bu = bs - bt + br
	bv = 8
	if u(bu) < u(bv) {
		goto ai
	}
	bw = bv
aj:
	if u(bs) < u(bt) {
		goto ak
	}
	aL = bw
al:
	if u(l+aL) <= u(l) {
		aj = l
		aM = aJ
		aN = aK
		goto c
	}
	dq = *I(p.Add(a, v(u(l0))+36))
	dr = *I(p.Add(a, v(u(l0))+80))
	ai = l
	bx = aL
am:
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(d+ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+ai&7<<2)), 0, 4))) = i(u(ds*-1640531535^dr) >> (uint(24-dq) % 32))
	by = bx + -1
	if by != 0 {
		ai = ai + 1
		bx = by
		goto am
	}
	aj = l
	aM = aJ
	aN = aK
	goto c
ag:
	bo = bm
	goto ah
ai:
	bw = bu
	goto aj
ak:
	aL = 0
	goto al
C:
	bE = bC
	goto D
F:
	bI = aE
	goto G
H:
	bJ = i(1) << (uint(ad+-5) % 32)
	goto I
K:
	ab = base.I64_extend_i32_u(base.I32_rotr(aR^-1, al))
	P = 0
	am = bK
an:
	if ab == 0 {
		goto ao
	}
	bR = base.I32_ctz(base.I32_wrap_i64(ab))
ap:
	bS = (bR + al) & 31
	if bS == 0 {
		an = P
		Q = am
		goto aq
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+bS<<2)), 0, 4)))
	if u(bT) < u(bI) {
		R = P
		ao = am
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+P<<2)), 0, 4))) = bT
	an = P + 1
	Q = am + -1
aq:
	df = (ab + -1) & ab
	if df == 0 {
		R = an
		ao = Q
		goto a
	}
	if Q != 0 {
		ab = df
		P = an
		am = Q
		goto an
	}
	R = an
	ao = Q
	goto a
ao:
	bR = 0
	goto ap
L:
	bV = bU
	goto M
N:
	bX = -3
	bY = 4
	bZ = 3
	b0 = l2 + bX
	aT = 0
	n = bZ
ar:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aT<<2)), 0, 4)))
	aV = d + aU
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(aV+n+-3)), 0, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(l1+bX+n)), 0, 4)))
	if dB != dC {
		aq = n
		goto k
	}
	if u(l1) < u(b0) {
		goto as
	}
	o = l1
	S = aV
at:
	if u(l2+-1) <= u(o) {
		q = o
		aX = S
		goto l
	}
	dD = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	dE = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if dD != dE {
		q = o
		aX = S
		goto l
	}
	b7 = 2
	q = o + b7
	aX = S + b7
l:
	if u(l2) <= u(q) {
		b8 = q
		goto au
	}
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	b8 = q + base.B2i32(dF == dG)
au:
	r = b8 - l1
m:
	if u(r) <= u(n) {
		aq = n
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + bZ - aU
	if l1+r == l2 {
		ar = r
		goto d
	}
	aq = r
k:
	b9 = aT + 1
	if b9 != R {
		aT = b9
		n = aq
		goto ar
	}
	ar = aq
	goto d
as:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	b2 = *I(p.Add(a, u(l1)))
	if b1 != b2 {
		goto av
	}
	ap = 0
aw:
	b3 = d + bY + aU + ap
	aW = l1 + bY + ap
	if u(b0) <= u(aW) {
		o = aW
		S = b3
		goto at
	}
	b4 = ap + 4
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if b5 == b6 {
		ap = b4
		goto aw
	}
	r = i(u(base.I32_ctz(b6^b5))>>3) + b4
	goto m
av:
	r = i(u(base.I32_ctz(b2^b1)) >> 3)
	goto m
e:
	aD = db
	goto b
P:
	f = l1 + 4
	aZ = 3
	if u(as) < u(aZ) {
		goto ax
	}
	a0 = aZ
ay:
	a1 = ca
	U = ar
	cf = a0
az:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	if a2 == 0 {
		db = U
		goto e
	}
	a3 = aY + a2
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	dK = *I(p.Add(a, u(l1)))
	if dJ != dK {
		aw = U
		goto n
	}
	V = a3 + 4
	cg = f + (T - V)
	if u(cg) < u(l2) {
		goto aA
	}
	at = l2
aB:
	ch = at + -3
	if u(ch) <= u(f) {
		W = V
		t = f
		goto o
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ci != cj {
		goto aC
	}
	dc = 8
	s = 0
aD:
	ck = l1 + dc + s
	if u(ch) <= u(ck) {
		goto aE
	}
	cl = s + 4
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(a3+dc+s)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	if cm == cn {
		s = cl
		goto aD
	}
	h = i(u(base.I32_ctz(cn^cm))>>3) + cl
p:
	if V+h != T {
		cD = h
		goto aF
	}
	au = f + h
	cr = l2 + -3
	if u(au) < u(cr) {
		goto aG
	}
	X = e
	y = au
aH:
	if u(l2+-1) <= u(y) {
		a5 = X
		z = y
		goto q
	}
	dP = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	dQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dP != dQ {
		a5 = X
		z = y
		goto q
	}
	cB = 2
	a5 = X + cB
	z = y + cB
q:
	if u(l2) <= u(z) {
		cC = z
		goto aI
	}
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cC = z + base.B2i32(dR == dS)
aI:
	a6 = cC - au
r:
	cD = a6 + h
aF:
	av = cD + 4
	if u(av) <= u(U) {
		aw = U
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cd + aZ - a2
	if l1+av == l2 {
		aD = av
		goto b
	}
	aw = av
n:
	cE = cf + -1
	if cE != 0 {
		a1 = a1 + 4
		U = aw
		cf = cE
		goto az
	}
	cF = a0
	a7 = aw
	goto Q
ax:
	a0 = as
	goto ay
aC:
	h = i(u(base.I32_ctz(cj^ci)) >> 3)
	goto p
o:
	if u(at+-1) <= u(t) {
		a4 = W
		w = t
		goto s
	}
	dL = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	dM = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dL != dM {
		a4 = W
		w = t
		goto s
	}
	cp = 2
	a4 = W + cp
	w = t + cp
s:
	if u(at) <= u(w) {
		cq = w
		goto aJ
	}
	dN = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	cq = w + base.B2i32(dN == dO)
aJ:
	h = cq - f
	goto p
aA:
	at = cg
	goto aB
aE:
	co = 4
	W = V + s + co
	t = f + s + co
	goto o
aK:
	a6 = i(u(base.I32_ctz(ct^cs)) >> 3)
	goto r
aG:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if cs != ct {
		goto aK
	}
	cu = 4
	cv = f + h
	x = 0
aL:
	cw = cv + cu + x
	if u(cr) <= u(cw) {
		goto aM
	}
	cx = x + 4
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(e+cu+x)), 0, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	if cy == cz {
		x = cx
		goto aL
	}
	a6 = i(u(base.I32_ctz(cz^cy))>>3) + cx
	goto r
aM:
	cA = 4
	X = e + x + cA
	y = cv + x + cA
	goto aH
R:
	ax = cG
	goto S
X:
	k = i(u(base.I32_ctz(cP^cO)) >> 3)
	goto h
g:
	if u(az+-1) <= u(C) {
		ba = Z
		D = C
		goto t
	}
	dV = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	dW = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if dV != dW {
		ba = Z
		D = C
		goto t
	}
	cV = 2
	ba = Z + cV
	D = C + cV
t:
	if u(az) <= u(D) {
		cW = D
		goto aN
	}
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	dY = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cW = D + base.B2i32(dX == dY)
aN:
	k = cW - g
	goto h
V:
	az = cM
	goto W
Z:
	cU = 4
	Z = Y + A + cU
	C = g + A + cU
	goto g
aO:
	bc = i(u(base.I32_ctz(cZ^cY)) >> 3)
	goto j
ab:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if cY != cZ {
		goto aO
	}
	c0 = 4
	c1 = g + k
	E = 0
aP:
	c2 = c1 + c0 + E
	if u(cX) <= u(c2) {
		goto aQ
	}
	c3 = E + 4
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(e+c0+E)), 0, 4)))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	if c4 == c5 {
		E = c3
		goto aP
	}
	bc = i(u(base.I32_ctz(c5^c4))>>3) + c3
	goto j
aQ:
	c6 = 4
	aa = e + E + c6
	F = c1 + E + c6
	goto ac
}
func Fn65875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, ac, d, c, dl, bd, aE, be, dm, ad, aF, dn, bf, K, do, bg i
	var bh, aG, ae, af, dp, ag, L, ah, bi, bj, bk, bl, dq, dr, bm, aH i
	var bn, bo, bp, aI, bq, br, ds, dt, aJ, aK, l, bs, bt, bu, bv, bw i
	var bx, aL, du, dv, ai, by, dw, bz, aj, aM, aN, dx, dy, N, bA, bB i
	var bC, dz, dA, bD, aO, bE, bF, bG, aP, bH, bI, bJ, dB, dC, O, bK i
	var bL, bM, e, bN, dD, bO, ak, al, aQ, dE, bP, bQ, bR, bS, P, am i
	var bT, bU, bV, bW, an, Q, R, ao, bX, bY, aR, bZ, b0, b1, b2, b3 i
	var aS, n, aT, aU, dF, dG, b4, b5, ap, b6, aV, b7, b8, b9, o, S i
	var dH, dI, ca, q, aW, dJ, dK, cb, r, aq, cc, ar, dL, cd, T, aX i
	var ce, cf, cg, ch, dM, as, f, aY, aZ, a0, U, ci, a1, a2, dN, dO i
	var V, cj, at, ck, cl, cm, s, cn, co, cp, cq, cr, W, t, dP, dQ i
	var cs, a3, w, dR, dS, ct, h, au, cu, cv, cw, cx, cy, x, cz, cA i
	var cB, cC, cD, X, y, dT, dU, cE, a4, z, dV, dW, cF, a5, cG, av i
	var aw, cH, cI, a6, cJ, cK, ax, cL, cM, g, dX, a7, cN, ay, cO, a8 i
	var dY, Y, cP, az, cQ, cR, cS, A, cT, cU, cV, cW, cX, Z, C, dZ i
	var d0, cY, a9, D, d1, d2, cZ, k, aA, c0, c1, c2, c3, c4, E, c5 i
	var c6, c7, c8, c9, aa, F, d3, d4, da, ba, G, d5, d6, db, bb, dc i
	var aB, aC, dd, de, aD, df, dg i
	var dh, di, bc, ab, dj j
	dk = m.G0
	ac = dk - 256
	m.G0 = ac
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - d
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	bd = i(1) << (uint(dl) % 32)
	aE = *I(p.Add(a, v(u(l0))+16))
	if u(bd) < u(c-aE) {
		goto u
	}
	be = aE
v:
	dm = *I(p.Add(a, v(u(l0))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aF = 6
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bf = dn * -1640531535
	K = *I(p.Add(a, v(u(l0))+180))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	bg = *I(p.Add(a, v(u(l0))+12))
	if u(ad) < u(aF) {
		goto w
	}
	bh = aF
x:
	dh = *J(p.Add(a, v(u(l0))+80))
	aG = *I(p.Add(a, v(u(l0))+36))
	ae = *I(p.Add(a, v(u(l0))+40))
	af = *I(p.Add(a, v(u(l0))+92))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if dp != 0 {
		goto y
	}
	ag = l0 + 44
	L = *I(p.Add(a, v(u(l0))+28))
	if 385 <= u(c-L) {
		goto z
	}
	aj = L
	aM = ae
	aN = af
c:
	if u(c) <= u(aj) {
		goto A
	}
	dx = *I(p.Add(a, v(u(l0))+4))
	dy = *I(p.Add(a, v(u(l0))+36))
	N = aj
B:
	bA = 2
	bB = ag + N&7<<(uint(bA)%32)
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dx+8+N)), 0, 4)))
	dA = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(bB))) = i(u(dz*-1640531535^dA) >> (uint(24-dy) % 32))
	bD = i(u(bC)>>(uint(bA)%32)) & 1073741760
	aO = aM + bD
	bE = 63
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))))
	if bF&bE == 1 {
		goto C
	}
	bG = 0
D:
	aP = bG + (bF+-1)&63
	*B(p.Add(a, u(aO))) = b(aP)
	*B(p.Add(a, base.MemoryEA(m, v(u(aO+aP)), 0, 1))) = b(bC)
	bH = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+bD<<(uint(bH)%32)+aP<<(uint(bH)%32))), 0, 4))) = N
	bI = N + 1
	if u(bI) < u(c) {
		N = bI
		goto B
	}
A:
	*I(p.Add(a, v(u(l0))+28)) = c
	bJ = ag + c&7<<2
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 8, 4)))
	*I(p.Add(a, u(bJ))) = i(u(dC*-1640531535^base.I32_wrap_i64(dh)) >> (uint(24-aG) % 32))
	O = dB
E:
	if dm != 0 {
		goto F
	}
	bK = be
G:
	if u(aF) < u(ad) {
		goto H
	}
	bL = 0
I:
	bM = 2
	e = d + bg
	bN = i(1) << (uint(bh) % 32)
	dD = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+88)) = dD + O
	bO = i(u(O)>>(uint(bM)%32)) & 1073741760
	ak = ae + bO
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	aQ = 68
	di = 0
J:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(ak+aQ+-8)), 0, 4)))
	bP = dE ^ O&255*16843009
	bQ = -2139062144
	bc = di<<4 | base.I64_extend_i32_u(i(u((bP|bQ+-16843009|bP)&bQ*2113665)>>28))
	bR = aQ + -4
	if 7 < u(bR) {
		aQ = bR
		di = bc
		goto J
	}
	bS = af + bO<<2
	if bc != -1 {
		goto K
	}
	R = 0
	ao = bN
a:
	bX = 63
	if al&bX == 1 {
		goto L
	}
	bY = 0
M:
	aR = bY + (al+-1)&63
	*B(p.Add(a, u(ak))) = b(aR)
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+aR)), 0, 1))) = b(O)
	bZ = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = bZ + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+aR<<2)), 0, 4))) = bZ
	if R != 0 {
		goto N
	}
	ar = 3
d:
	dL = *I(p.Add(a, v(u(K))+92))
	cd = dL + i(u(bf)>>(uint(34-do)%32))<<(uint(bM)%32)<<2
	T = *I(p.Add(a, u(K)))
	aX = *I(p.Add(a, v(u(K))+4))
	ce = 0
O:
	cf = ce + 4
	if cf != 12 {
		ce = cf
		goto O
	}
	cg = T - (bg + aX)
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 12, 4)))
	dM = *I(p.Add(a, v(u(K))+100))
	as = ao + bL
	if as != 0 {
		goto P
	}
	cI = 0
	a6 = ar
Q:
	cJ = as - cI
	cK = ch & 255
	if u(cJ) < u(cK) {
		goto R
	}
	ax = cK
S:
	if ax == 0 {
		de = a6
		goto e
	}
	cL = ax
T:
	cM = cL + -1
	if cM != 0 {
		cL = cM
		goto T
	}
	g = l1 + 4
	dX = *I(p.Add(a, u(l1)))
	a7 = dM + i(u(ch)>>8)<<2
	cN = ax
	ay = a6
U:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a8 = aX + cO
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	if dY != dX {
		aC = ay
		goto f
	}
	Y = a8 + 4
	cP = g + (T - Y)
	if u(cP) < u(l2) {
		goto V
	}
	az = l2
W:
	cQ = az + -3
	if u(cQ) <= u(g) {
		Z = Y
		C = g
		goto g
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if cR != cS {
		goto X
	}
	dg = 8
	A = 0
Y:
	cT = l1 + dg + A
	if u(cQ) <= u(cT) {
		goto Z
	}
	cU = A + 4
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(a8+dg+A)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	if cV == cW {
		A = cU
		goto Y
	}
	k = i(u(base.I32_ctz(cW^cV))>>3) + cU
h:
	if Y+k != T {
		dc = k
		goto aa
	}
	aA = g + k
	c0 = l2 + -3
	if u(aA) < u(c0) {
		goto ab
	}
	aa = e
	F = aA
ac:
	if u(l2+-1) <= u(F) {
		ba = aa
		G = F
		goto i
	}
	d3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 2))))
	d4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if d3 != d4 {
		ba = aa
		G = F
		goto i
	}
	da = 2
	ba = aa + da
	G = F + da
i:
	if u(l2) <= u(G) {
		db = G
		goto ad
	}
	d5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	d6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	db = G + base.B2i32(d5 == d6)
ad:
	bb = db - aA
j:
	dc = bb + k
aa:
	aB = dc + 4
	if u(aB) <= u(ay) {
		aC = ay
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + 3 - cO
	if l1+aB == l2 {
		aD = aB
		goto b
	}
	aC = aB
f:
	dd = cN + -1
	if dd != 0 {
		a7 = a7 + 4
		cN = dd
		ay = aC
		goto U
	}
	aD = aC
b:
	m.G0 = ac + 256
	return aD
u:
	be = c - bd
	goto v
w:
	bh = ad
	goto x
y:
	*I(p.Add(a, v(u(l0))+28)) = c
	O = i(u(bf^base.I32_wrap_i64(dh)) >> (uint(24-aG) % 32))
	goto E
z:
	if 4294967199 < u(L) {
		aJ = ae
		aK = af
		goto ae
	}
	ah = 0
af:
	bi = L + ah
	bj = 2
	bk = ag + bi&7<<(uint(bj)%32)
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(d+8+L+ah)), 0, 4)))
	dr = *I(p.Add(a, v(u(l0))+80))
	*I(p.Add(a, u(bk))) = i(u(dq*-1640531535^dr) >> (uint(24-aG) % 32))
	bm = i(u(bl)>>(uint(bj)%32)) & 1073741760
	aH = ae + bm
	bn = 63
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if bo&bn == 1 {
		goto ag
	}
	bp = 0
ah:
	aI = bp + (bo+-1)&63
	*B(p.Add(a, u(aH))) = b(aI)
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+aI)), 0, 1))) = b(bl)
	bq = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(af+bm<<(uint(bq)%32)+aI<<(uint(bq)%32))), 0, 4))) = bi
	br = ah + 1
	if br != 96 {
		ah = br
		goto af
	}
	ds = *I(p.Add(a, v(u(l0))+40))
	dt = *I(p.Add(a, v(u(l0))+92))
	aJ = ds
	aK = dt
ae:
	l = c + -32
	bs = 1
	bt = l1 + bs
	bu = d + l
	bv = bt - bu + bs
	bw = 8
	if u(bv) < u(bw) {
		goto ai
	}
	bx = bw
aj:
	if u(bt) < u(bu) {
		goto ak
	}
	aL = bx
al:
	if u(l+aL) <= u(l) {
		aj = l
		aM = aJ
		aN = aK
		goto c
	}
	du = *I(p.Add(a, v(u(l0))+36))
	dv = *I(p.Add(a, v(u(l0))+80))
	ai = l
	by = aL
am:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(d+ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+ai&7<<2)), 0, 4))) = i(u(dw*-1640531535^dv) >> (uint(24-du) % 32))
	bz = by + -1
	if bz != 0 {
		ai = ai + 1
		by = bz
		goto am
	}
	aj = l
	aM = aJ
	aN = aK
	goto c
ag:
	bp = bn
	goto ah
ai:
	bx = bv
	goto aj
ak:
	aL = 0
	goto al
C:
	bG = bE
	goto D
F:
	bK = aE
	goto G
H:
	bL = i(1) << (uint(ad+-6) % 32)
	goto I
K:
	ab = base.I64_rotr(bc^-1, base.I64_extend_i32_u(al))
	P = 0
	am = bN
an:
	bT = base.I32_wrap_i64(ab)
	if bT != 0 {
		goto ao
	}
	bU = base.I32_ctz(base.I32_wrap_i64(j(v(ab)>>32))) ^ 32
ap:
	bV = (bU + al) & 63
	if bV == 0 {
		an = P
		Q = am
		goto aq
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bS+bV<<2)), 0, 4)))
	if u(bW) < u(bK) {
		R = P
		ao = am
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+P<<2)), 0, 4))) = bW
	an = P + 1
	Q = am + -1
aq:
	dj = (ab + -1) & ab
	if dj == 0 {
		R = an
		ao = Q
		goto a
	}
	if Q != 0 {
		ab = dj
		P = an
		am = Q
		goto an
	}
	R = an
	ao = Q
	goto a
ao:
	bU = base.I32_ctz(bT)
	goto ap
L:
	bY = bX
	goto M
N:
	b0 = -3
	b1 = 4
	b2 = 3
	b3 = l2 + b0
	aS = 0
	n = b2
ar:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ac+aS<<2)), 0, 4)))
	aU = d + aT
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(aU+n+-3)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b0+n)), 0, 4)))
	if dF != dG {
		aq = n
		goto k
	}
	if u(l1) < u(b3) {
		goto as
	}
	o = l1
	S = aU
at:
	if u(l2+-1) <= u(o) {
		q = o
		aW = S
		goto l
	}
	dH = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	dI = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if dH != dI {
		q = o
		aW = S
		goto l
	}
	ca = 2
	q = o + ca
	aW = S + ca
l:
	if u(l2) <= u(q) {
		cb = q
		goto au
	}
	dJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	cb = q + base.B2i32(dJ == dK)
au:
	r = cb - l1
m:
	if u(r) <= u(n) {
		aq = n
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + b2 - aT
	if l1+r == l2 {
		ar = r
		goto d
	}
	aq = r
k:
	cc = aS + 1
	if cc != R {
		aS = cc
		n = aq
		goto ar
	}
	ar = aq
	goto d
as:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	b5 = *I(p.Add(a, u(l1)))
	if b4 != b5 {
		goto av
	}
	ap = 0
aw:
	b6 = d + b1 + aT + ap
	aV = l1 + b1 + ap
	if u(b3) <= u(aV) {
		o = aV
		S = b6
		goto at
	}
	b7 = ap + 4
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	if b8 == b9 {
		ap = b7
		goto aw
	}
	r = i(u(base.I32_ctz(b9^b8))>>3) + b7
	goto m
av:
	r = i(u(base.I32_ctz(b5^b4)) >> 3)
	goto m
e:
	aD = de
	goto b
P:
	f = l1 + 4
	aY = 3
	if u(as) < u(aY) {
		goto ax
	}
	aZ = aY
ay:
	a0 = cd
	U = ar
	ci = aZ
az:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if a1 == 0 {
		de = U
		goto e
	}
	a2 = aX + a1
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	dO = *I(p.Add(a, u(l1)))
	if dN != dO {
		aw = U
		goto n
	}
	V = a2 + 4
	cj = f + (T - V)
	if u(cj) < u(l2) {
		goto aA
	}
	at = l2
aB:
	ck = at + -3
	if u(ck) <= u(f) {
		W = V
		t = f
		goto o
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if cl != cm {
		goto aC
	}
	df = 8
	s = 0
aD:
	cn = l1 + df + s
	if u(ck) <= u(cn) {
		goto aE
	}
	co = s + 4
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(a2+df+s)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	if cp == cq {
		s = co
		goto aD
	}
	h = i(u(base.I32_ctz(cq^cp))>>3) + co
p:
	if V+h != T {
		cG = h
		goto aF
	}
	au = f + h
	cu = l2 + -3
	if u(au) < u(cu) {
		goto aG
	}
	X = e
	y = au
aH:
	if u(l2+-1) <= u(y) {
		a4 = X
		z = y
		goto q
	}
	dT = i(*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))))
	dU = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	if dT != dU {
		a4 = X
		z = y
		goto q
	}
	cE = 2
	a4 = X + cE
	z = y + cE
q:
	if u(l2) <= u(z) {
		cF = z
		goto aI
	}
	dV = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	dW = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	cF = z + base.B2i32(dV == dW)
aI:
	a5 = cF - au
r:
	cG = a5 + h
aF:
	av = cG + 4
	if u(av) <= u(U) {
		aw = U
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c + cg + aY - a1
	if l1+av == l2 {
		aD = av
		goto b
	}
	aw = av
n:
	cH = ci + -1
	if cH != 0 {
		a0 = a0 + 4
		U = aw
		ci = cH
		goto az
	}
	cI = aZ
	a6 = aw
	goto Q
ax:
	aZ = as
	goto ay
aC:
	h = i(u(base.I32_ctz(cm^cl)) >> 3)
	goto p
o:
	if u(at+-1) <= u(t) {
		a3 = W
		w = t
		goto s
	}
	dP = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	dQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if dP != dQ {
		a3 = W
		w = t
		goto s
	}
	cs = 2
	a3 = W + cs
	w = t + cs
s:
	if u(at) <= u(w) {
		ct = w
		goto aJ
	}
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	dS = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ct = w + base.B2i32(dR == dS)
aJ:
	h = ct - f
	goto p
aA:
	at = cj
	goto aB
aE:
	cr = 4
	W = V + s + cr
	t = f + s + cr
	goto o
aK:
	a5 = i(u(base.I32_ctz(cw^cv)) >> 3)
	goto r
aG:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if cv != cw {
		goto aK
	}
	cx = 4
	cy = f + h
	x = 0
aL:
	cz = cy + cx + x
	if u(cu) <= u(cz) {
		goto aM
	}
	cA = x + 4
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(e+cx+x)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	if cB == cC {
		x = cA
		goto aL
	}
	a5 = i(u(base.I32_ctz(cC^cB))>>3) + cA
	goto r
aM:
	cD = 4
	X = e + x + cD
	y = cy + x + cD
	goto aH
R:
	ax = cJ
	goto S
X:
	k = i(u(base.I32_ctz(cS^cR)) >> 3)
	goto h
g:
	if u(az+-1) <= u(C) {
		a9 = Z
		D = C
		goto t
	}
	dZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	d0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))))
	if dZ != d0 {
		a9 = Z
		D = C
		goto t
	}
	cY = 2
	a9 = Z + cY
	D = C + cY
t:
	if u(az) <= u(D) {
		cZ = D
		goto aN
	}
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	d2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cZ = D + base.B2i32(d1 == d2)
aN:
	k = cZ - g
	goto h
V:
	az = cP
	goto W
Z:
	cX = 4
	Z = Y + A + cX
	C = g + A + cX
	goto g
aO:
	bb = i(u(base.I32_ctz(c2^c1)) >> 3)
	goto j
ab:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if c1 != c2 {
		goto aO
	}
	c3 = 4
	c4 = g + k
	E = 0
aP:
	c5 = c4 + c3 + E
	if u(c0) <= u(c5) {
		goto aQ
	}
	c6 = E + 4
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(e+c3+E)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 4)))
	if c7 == c8 {
		E = c6
		goto aP
	}
	bb = i(u(base.I32_ctz(c8^c7))>>3) + c6
	goto j
aQ:
	c9 = 4
	aa = e + E + c9
	F = c4 + E + c9
	goto ac
}
func Fn66451(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bb, c, ad, bc, bd, aw, ax, be, ay, bf, bg, bh, r, T, ae, f i
	var H, s, az, bi, d, bj, aA, bk, bl, aB, n, af, ag, bm, aC, bn i
	var bo, aD, ah, aE, aF, bp, e, aG, aH, bq, br, bs, bt, bu, ai, K i
	var aI, bv, aJ, bw, bx, by, t, V, aK, bz, bA, bB, bC, w, aj, aL i
	var aM, bD, aN, bE, bF, bG, bH, aO, bI, bJ, aP, bK, bL, ak, L, o i
	var N, x, g, aQ, bM, W, aR, bN, bO, bP, bQ, bR, bS, bT, bU, bV i
	var bW, y, z, A, C, bX, X, aS, aT, al, O, am, aU, an, aV, ao i
	var Y, bY, bZ, b0, b1, b2, b3, b4, b5, ap, b6, aW, aX, D, aq, k i
	var h, l, b7, b8, aY, Z, aZ, b9, a0, E, ca, cb, cc, a1, aa, a2 i
	var P, ar, a3, as, a4, at, a5, au, ab, Q, F, R, ac, cd, ce, S i
	var cf, a6, a7, G, a8, cg, q, ch, a9, ci, av, ba, cj, ck, cl, cm i
	var cn, co i
	var cp, cq, cr j
	bb = m.G0
	c = bb - 144
	m.G0 = c
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	Fn66456(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn66453(m, ad, 317423)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ad&16 == 0 {
		goto x
	}
	aw = 8
	if ad&aw != 0 {
		goto y
	}
	ax = 9
z:
	Fn66452(m, l0, ax)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = 1
	if l1 == 0 {
		goto g
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 24, 4)))
	if bf == 0 {
		goto g
	}
	bg = i(*B(p.Add(a, v(u(ay))+12)))
	if bg != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+132)) = 433598
	*I(p.Add(a, v(u(c))+128)) = 118059
	Fn66502(m, 3, 503593, 2113, 195844, c+128)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
y:
	ax = aw
	goto z
g:
	r = 0
	T = r
	ae = r
	f = r
	H = r
	s = r
	az = r
h:
	bi = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if d&8 == bi {
		goto i
	}
	if l1 != 0 {
		goto i
	}
	if d&6 == 4 {
		goto i
	}
	bj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(d), base.Ui32(d&-41)))
	if bj == d {
		goto d
	}
j:
	cn = Fn66440(m, az, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	az = cn
	goto h
A:
	*I(p.Add(a, v(u(c))+20)) = 63948
	*I(p.Add(a, v(u(c))+16)) = 308685
	Fn66502(m, 3, 503593, 2352, 195844, c+16)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*I(p.Add(a, v(u(c))+36)) = 420155
	*I(p.Add(a, v(u(c))+32)) = 204099
	Fn66502(m, 3, 503593, 1050, 195844, c+32)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*I(p.Add(a, v(u(c))+68)) = 209628
	*I(p.Add(a, v(u(c))+64)) = 42260
	Fn66502(m, 3, 503593, 2329, 195844, c+64)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 144
	return
i:
	if l1 != 0 {
		goto n
	}
	if d&5 != 1 {
		goto n
	}
	if u(d) < 512 {
		goto D
	}
	aA = -256
E:
	bk = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(d), base.Ui32(aA+d)))
	if bk != d {
		goto j
	}
	goto d
n:
	if d&64 != 0 {
		goto j
	}
	bl = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(d), base.Ui32(d|64)))
	if bl != d {
		goto j
	}
	if d&4 != 0 {
		goto F
	}
	if l1 == 0 {
		goto G
	}
	aB = 1
H:
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if 255 < n {
		goto I
	}
	af = n
J:
	ag = 0
	if aB&1 == ag {
		aD = ag
		ah = ag
		goto K
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aC = 0
	bn = Fn66454(m, aC, l1, af, 2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aD = base.B2i32(bm == aC)
	ah = bn
K:
	if ah != 0 {
		goto L
	}
	aE = af & -256
M:
	if n&-504 != 0 {
		goto N
	}
	aF = -34
O:
	bp = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(n), base.Ui32(aE|n&aF&159)))
	if bp != n {
		aB = aD
		goto H
	}
P:
	a8 = *I(p.Add(a, v(u(c))+140))
	if a8 == 1 {
		goto d
	}
	cr = Fn7923(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	q = a8
Q:
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 10, 1))))
	if ch != 0 {
		goto R
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	ci = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 40, 1))) = b(ci)
	*J(p.Add(a, v(u(a9))+32)) = cr
R:
	av = *I(p.Add(a, u(q)))
	ba = 0
	*I(p.Add(a, u(q))) = ba
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(20), 4))), u(ba))
	Fn66461(m, q)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+140)) = av
	if av != 1 {
		q = av
		goto Q
	}
	goto d
D:
	aA = -257
	goto E
b:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(G))
	goto P
o:
	D = c + 140
	aq = 0
	k = e
	h = aX
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 9, 1))))
	if b7 != 1 {
		goto S
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if b8 != 0 {
		goto B
	}
	aY = *I(p.Add(a, u(h)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	*I(p.Add(a, u(h))) = Z
	if k != aY {
		goto T
	}
	if h == k {
		goto U
	}
	aZ = h
V:
	E = aZ
q:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(l))) = ca
	*I(p.Add(a, u(D))) = l
	if E != e {
		ac = E
		goto r
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	if cc != 14735700 {
		ab = l
		Q = aq
		F = E
		R = h
		goto k
	}
	ac = E
r:
	if l1 == 0 {
		S = ac
		goto W
	}
	cd = Fn66454(m, ac, l1, d, 2)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	S = cd
W:
	cf = *I(p.Add(a, v(u(c))+140))
	if cf == 1 {
		goto A
	}
	a6 = d & 16
	if S != 0 {
		goto X
	}
	G = a6 | 2
	goto b
s:
	if H != 0 {
		goto Y
	}
	ap = e
Z:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if b6 != s {
		goto C
	}
	aW = T
	aX = ap
	goto o
aa:
	b4 = Fn66454(m, e, l1, d, 2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	G = d&150 | b4
	goto b
G:
	*I(p.Add(a, v(u(c))+4)) = 469750
	*I(p.Add(a, u(c))) = 205862
	Fn66502(m, 3, 503593, 2142, 195844, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	e = d & -256
	if d&1 == 0 {
		goto t
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if aG&-256 < 257 {
		goto t
	}
	*I(p.Add(a, v(u(e))+28)) = aG + -256
	if l1 == 0 {
		G = d
		goto b
	}
	aH = Fn66454(m, e, l1, d, 2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if aH == 0 {
		goto ab
	}
	G = d&191 | aH
	goto b
I:
	af = n + -256
	goto J
L:
	aE = ah | 4
	goto M
N:
	aF = -41
	goto O
ab:
	*I(p.Add(a, v(u(c))+116)) = 1508664
	*I(p.Add(a, v(u(c))+112)) = 206269
	Fn66502(m, 3, 503593, 2186, 195844, c+112)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if f == 0 {
		goto e
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if br == 0 {
		goto ac
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))))
	if bs != 0 {
		goto e
	}
	bt = 1
	*B(p.Add(a, v(u(f))+8)) = b(bt)
	bu = *I(p.Add(a, v(u(f))+4))
	if bu != 0 {
		goto ad
	}
	if f == e {
		goto e
	}
	ai = *I(p.Add(a, u(f)))
	K = 0
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 24, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if bv != bw {
		w = K
		goto c
	}
	bx = *I(p.Add(a, v(u(f))+16))
	by = *I(p.Add(a, v(u(ai))+16))
	if bx != by {
		w = K
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if V == 0 {
		goto ae
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if aK != 0 {
		goto af
	}
ae:
	if t != 0 {
		goto ag
	}
	aj = 1
u:
	if aj == 0 {
		goto e
	}
	*I(p.Add(a, v(u(f))+4)) = ai
e:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 24, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if bD != 14735700 {
		goto v
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	if aN == 0 {
		goto ah
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	if bE != 0 {
		goto v
	}
ah:
	bF = 1
	*B(p.Add(a, v(u(aL))+9)) = b(bF)
	aW = 32
	aX = e
	goto o
ac:
	*I(p.Add(a, v(u(c))+100)) = 104141
	*I(p.Add(a, v(u(c))+96)) = 352373
	Fn66502(m, 3, 503593, 2198, 195844, c+96)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*I(p.Add(a, v(u(c))+84)) = 492658
	*I(p.Add(a, v(u(c))+80)) = 204119
	Fn66502(m, 3, 503593, 2204, 195844, c+80)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = w
	goto u
af:
	if t == 0 {
		w = K
		goto c
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if aK != bA {
		w = K
		goto c
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if bB != bC {
		w = K
		goto c
	}
	cp = *J(p.Add(a, u(V)))
	cq = *J(p.Add(a, u(t)))
	w = base.B2i32(cp == cq)
	goto c
ag:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	aj = base.B2i32(bz == 0)
	goto u
v:
	if s == 0 {
		goto ai
	}
	if f == e {
		goto s
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	if bH == 14735700 {
		goto s
	}
ai:
	if f != e {
		goto aj
	}
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(aO)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = aO
	if l1 != 0 {
		goto aa
	}
	G = d & -106
	goto b
aj:
	bI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(bI)
	bJ = *I(p.Add(a, v(u(e))+4))
	if bJ != 0 {
		goto ak
	}
	if f != 0 {
		goto al
	}
	aP = e
am:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	bL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(bL)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(d))
	ak = f
	L = T
	o = ae
	N = H
	x = s
	g = bK
an:
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(aQ)
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 4, 4)))
	if W == aQ {
		goto l
	}
	if W == o {
		y = L
		z = o
		A = N
		C = x
		goto f
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	if aR == 0 {
		goto l
	}
	bN = m.T0[aR].(func(*base.Module, i) i)(m, W)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto l
	}
	bP = *I(p.Add(a, v(u(g))+24))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 4, 4)))
	y = L
	z = bQ
	A = N
	C = x
f:
	bX = i(*B(p.Add(a, v(u(g))+9)))
	if bX != 0 {
		goto w
	}
	X = *I(p.Add(a, v(u(g))+4))
	if X == 0 {
		goto w
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if aS == 0 {
		ao = X
		goto ao
	}
	al = X
	am = aS
	an = g
	aT = al
	O = am
	aU = an
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4))) = O
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if aV != 0 {
		al = O
		am = aV
		an = aT
		aT = al
		O = am
		aU = an
		goto ap
	}
	ao = O
ao:
	*I(p.Add(a, v(u(g))+4)) = ao
	Y = ao
aq:
	if Y != e {
		goto ar
	}
	T = y
	ae = z
	f = e
	H = A
	s = C
	goto h
ak:
	*I(p.Add(a, v(u(c))+52)) = 492658
	*I(p.Add(a, v(u(c))+48)) = 204123
	Fn66502(m, 3, 503593, 2268, 195844, c+48)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aP = f
	goto am
l:
	if x != 0 {
		goto as
	}
	bR = 1
	*B(p.Add(a, v(u(g))+9)) = b(bR)
	bS = *I(p.Add(a, v(u(g))+24))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	if bT == 14735700 {
		goto at
	}
	y = L
	z = o
	A = ak
	C = g
	goto f
as:
	bU = *I(p.Add(a, v(u(g))+24))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	if bV == 14735720 {
		goto au
	}
	y = 32
	z = o
	A = N
	C = x
	goto f
at:
	T = 32
	ae = o
	f = e
	H = ak
	s = g
	goto h
au:
	bW = 1
	*B(p.Add(a, v(u(g))+9)) = b(bW)
	y = L
	z = o
	A = N
	C = x
	goto f
w:
	Y = g
	goto aq
ar:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ak = Y
	L = y
	o = z
	N = A
	x = C
	g = bY
	goto an
Y:
	ap = H
	goto Z
av:
	ac = F
	goto r
k:
	if R != F {
		D = ab
		aq = Q
		k = F
		h = R
		goto p
	}
	if Q&1 == 0 {
		D = ab
		aq = Q
		k = F
		h = R
		goto p
	}
	goto av
S:
	a1 = 1
	aa = *I(p.Add(a, v(u(l))+4))
	if aa != 0 {
		goto aw
	}
	ab = D
	Q = a1
	F = k
	R = l
	goto k
T:
	if h == k {
		goto m
	}
	b9 = Fn66446(m, h, Z)
	a = m.M
	if b9 == 0 {
		goto m
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if a0 == 0 {
		goto ax
	}
	*I(p.Add(a, v(u(h))+4)) = a0
	E = k
	goto q
U:
	aZ = 0
	goto V
m:
	E = k
	goto q
ax:
	*I(p.Add(a, v(u(h))+4)) = Z
	goto m
aw:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if a2 == 0 {
		au = aa
		goto ay
	}
	ar = a2
	as = aa
	at = l
	P = ar
	a3 = as
	a4 = at
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4))) = P
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if a5 != 0 {
		ar = a5
		as = P
		at = a3
		P = ar
		a3 = as
		a4 = at
		goto az
	}
	au = P
ay:
	*I(p.Add(a, v(u(l))+4)) = au
	ab = D
	Q = a1
	F = k
	R = au
	goto k
X:
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 11, 1))) = b(a7)
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 28, 4))) = a7
	G = aW | S | a6 | 6
	goto b
}
